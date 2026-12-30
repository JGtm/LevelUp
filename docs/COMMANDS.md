# Common commands — LevelUp

French version: [FR/COMMANDS.md](FR/COMMANDS.md)

> Cheat-sheet for the current stack: Go backend (`apps/go-api`) + React/Vite frontend (`apps/web`).
> Operational tooling is the `levelup` CLI (`apps/go-api/cmd/levelup`). Make targets live in the
> root `Makefile`. DuckDB access requires CGO (see [Tests](#tests)).

---

## Run the app

```bash
make dev          # Go API (air, :8000) + Vite frontend (:5173) — Ctrl+C stops both
make go-api-dev   # Go API only (air hot-reload)
make web          # Frontend only (Vite, :5173)
make stop         # Stop dev servers (kills by port, API + 5173)
make restart      # stop + dev
```

Open http://localhost:5173 once `make dev` is running.

Startup: the Go server listens as soon as its configuration is loaded, before opening its
databases. Until it is ready, `/health` and `/api/*` answer `503` with code `server_starting`
(the current step is in `details.step`) and the page shows "Server starting…" and polls every
second. `make dev` and `make go-api-dev` treat a starting server as already running.

Slow requests: an API request taking at least `LEVELUP_SLOW_REQUEST_MS` milliseconds (default `1000`,
read once at server start) is logged in `logs/http.log` with `slow: true`, at least at INFO. If it timed
sections (Squad, Synthesis, Sessions and Timeseries pages, filters), an `http_timings` line follows,
showing where the time went (`total_ms`, `sections` = up to 15 `name=ms`, slowest first, `calls`); with
DEBUG enabled (`LEVELUP_LOGS_FILE_LEVEL=debug`), every request that timed sections gets one.

---

## Build

```bash
make go-api-build   # CGO_ENABLED=1 go build -> apps/go-api/bin/server
make install-web    # npm install in apps/web
make generate-types # TypeScript types from apps/go-api/api/openapi.yaml
make check-types    # tsc -b (typecheck only)
```

---

## `levelup` CLI

Built from `apps/go-api/cmd/levelup`. Run via `go run` (CGO required) or build a binary.
Use `LEVELUP_REPO_ROOT` to point at the data repo (auto-detected if omitted).

```bash
cd apps/go-api
CGO_ENABLED=1 go run ./cmd/levelup <command> [flags]
# Per-command help:
CGO_ENABLED=1 go run ./cmd/levelup <command> --help
```

### Sync (Halo API)

```bash
# Delta sync — new matches only
go run ./cmd/levelup sync-delta --gamertag YourGamertag
go run ./cmd/levelup sync-delta --all --max-matches 25
# flags: --match-type all|matchmaking|custom|local  --rps N  --token-pool-size N

# Full sync — walk last N API matches, insert what's missing (fills gaps)
go run ./cmd/levelup sync-full --gamertag YourGamertag --max-matches 500

# Backfill Xbox achievements (admin one-shot)
go run ./cmd/levelup sync-achievements --all [--dry-run]
```

**No player needs their own token.** Every sync path — `--gamertag` as well as `--all` — goes
through the token pool: match history, match stats, films and CSR are PUBLIC endpoints that any
token in the fleet can serve (`PolicyAnyPublic`). A followed profile that never signed in via
Xbox SSO is synced like any other. The pool must simply hold at least one healthy token.

The career rank is NOT part of the sync at all: it is served by the separate live career flow
(`service.CareerLiveService`), and `career_synced` is always `false` in the sync summary, token
or no token. `/careerranks` itself is PUBLIC: measured on 2026-09-16 with three different lender
tokens on a third-party xuid, it returns the same rank and XP as the owner own call, so the
pooled client acquires it in `PolicyAnyPublic` like everything else (D4, sync robustness plan).
The Spartan customization cron (every 8 h, first pass at server start) prefers the player s own
token, which opens the private view `/customization/appearance` (403 for a third party,
measured). When that token is unusable (refresh token refused, unhealthy slot), the player is
read with the token of the instance user only: the account whose xuid is linked to an account
with the `admin` role in the instance accounts (`data/auth/users.json`, read through the account
store). No other user s token ever carries the read. If that token is unusable too, or the
accounts cannot be read, nothing is read or written (logged, counted in
`spartan_cron_no_bearer_total`). With the admin token, the client falls back to the public view
`/customization?view=public`, which carries the same emblem, backdrop and service tag for any
player. The row is written to the player s own database; no token is captured or refreshed
outside the pool.

The `backfill --csr` / `--shared-csr` passes and the film commands (`archive-films`,
`backfill-killsource --online`, `replay-events`) follow the same doctrine: `--gamertag` names the
player being processed, not a token lender.

**Operational note.** A sync CLI pass holds the shared database in WRITE mode and applies the
shared migrations of the title before its first insert: run it with the **server stopped**
(single writer, ADR 0013). It also refreshes the refresh tokens of the WHOLE fleet through the
pool — never rotate the fleet tokens while a server is running, or that server keeps the old
tokens in memory and ends up in `reauth_required` on N accounts.

`--token-pool-size N` caps the number of HEALTHY slots, not the number of sources tried: the
scan is walked in full, in alphabetical gamertag order, and a source whose refresh token fails
to resolve does not consume the quota. `0` takes every healthy token of the fleet. Before
2026-09-16 the cap truncated the scan BEFORE resolving, so `--token-pool-size 1` could pick a
single revoked account and fail with "aucun slot cree".

### Backfill (mostly local, Go-only; CSR/weapons need Halo tokens)

```bash
go run ./cmd/levelup backfill --gamertag X --citations        [--force]
go run ./cmd/levelup backfill --all          --lusr           [--force]
go run ./cmd/levelup backfill --gamertag X --perf             [--force]
go run ./cmd/levelup backfill --gamertag X --engagement-scores
go run ./cmd/levelup backfill --gamertag X --csr             [--force]   # Halo tokens
go run ./cmd/levelup backfill --all          --shared-csr     [--dry-run] # Halo tokens
go run ./cmd/levelup backfill --all          --weapons        [--force]   # film CDN
go run ./cmd/levelup backfill --gamertag X --citations-recompute-all
```

`--title <slug>` (default: the default title) picks the title of every local pass above
(`--engagement-scores`, `--citations`, `--citations-recompute-all`, `--composite-only`, `--lusr`,
`--perf`, `--assists-model`, `--compare-formulas`); `--all` then takes the profiles of THAT title.
`--csr` / `--shared-csr` stay on the default title and refuse any other. A pass whose title does not
declare the capability (citations on Halo 5: no `citations.engine`, native commendations instead)
answers "non supporte pour le titre" and runs nothing. Selected passes all run, in the order
`--engagement-scores`, `--citations`, `--lusr`, `--perf`, `--assists-model`, `--composite-only`,
`--citations-recompute-all`. The HTTP job takes the same choice in the `title` field of
`POST /backfill/start`.

```bash
go run ./cmd/levelup backfill --all --title halo_5 --engagement-scores --force
go run ./cmd/levelup backfill --all --title halo_5 --perf --force
go run ./cmd/levelup backfill --all --title halo_5 --assists-model --force
go run ./cmd/levelup backfill --all --title halo_5 --lusr
```

A match is ranked iff the `RankRecap.PostMatchCsr.InitialMeasurementMatches` of its skill payload is
> 0 (the OpenSpartan Workshop rule; one decision point, `internal/sync/csr_writes.go`).
`backfill-is-ranked` repairs `match_registry.is_ranked` from the per-match CSR already written
(false/NULL to true only, never un-ranks, idempotent). **Server stopped**, `--dry-run` included;
run it in this order, because LUSR excludes ranked matches and engagement skips matches already
computed and derives its mode from `is_ranked`:
```bash
go run ./cmd/levelup backfill --all --shared-csr
go run ./cmd/levelup backfill --all --csr
go run ./cmd/levelup backfill-is-ranked --dry-run
go run ./cmd/levelup backfill-is-ranked
go run ./cmd/levelup backfill --all --lusr                       # canonical LUSR v2 recompute
go run ./cmd/levelup backfill --all --engagement-scores --force  # engagement mode follows is_ranked
```

Rounds of round-decided modes (ADR 0032) — a column only the API can fill, so a re-sync
never repairs it. **Server stopped** for `--apply` (single writer, ADR 0013):

```bash
# dry run: no write, no write lock taken
go run ./cmd/backfill-team-rounds --gamertag X

# apply — restricted BY DEFAULT to the variants declared in regulation.toml
# [rounds_decide] (26 matches, ~7 s). --all covers the whole corpus (~1 900 API calls).
go run ./cmd/backfill-team-rounds --gamertag X --apply [--all] [--limit N] [--match ID]
```

#### Filling `match_kill_events` / `match_weapon_shots` from films — `backfill-killsource`

**100 % offline** (films from the local cache: no network, no tokens, no CDN), **server
stopped** (it holds the shared database in write mode — single writer, ADR 0013). It runs two
passes in this order: FILMS (decoding), then CREDIT (a SQL → SQL transform, a few minutes).
A run that decodes (neither `--dry-run` nor `--credit-only`) takes the solo decode lock of its data root
in immediate refusal, before opening the database: when another decode holds that root (a server
cooking a replay, the replay regeneration queue, another pass), it names the holder and exits with
code **3** (2 stays the code of a refused command line). The lock is the file
`<data root>/cache/film_decode.lock`, so it is per data root, not per machine: a command run from the
repository (`data/` of the checkout) and the installed application (`%LOCALAPPDATA%\LevelUp`, or
`LEVELUP_DATA_DIR`) hold two different locks and do not see each other; point `LEVELUP_DATA_DIR` at the same root to share one.

```bash
go run ./cmd/levelup backfill-killsource --dry-run      # summary: total, already fresh, chunks, ETA
go run ./cmd/levelup backfill-killsource                # everything: films then credit, 3 workers
go run ./cmd/levelup backfill-killsource --workers 1    # the serial loop from before lot 5.24
go run ./cmd/levelup backfill-killsource --limit 20     # the 20 cheapest films
go run ./cmd/levelup backfill-killsource --credit-only  # the SQL → SQL pass alone
go run ./cmd/levelup backfill-killsource --force        # re-decode even what is already fresh
go run ./cmd/levelup backfill-killsource --match 1c4c63c2,ee90570b --dry-run   # only these matches (8+ char prefixes, unambiguous)
go run ./cmd/levelup backfill-killsource --status       # IN ANOTHER TERMINAL: where it stands
```

**`--match ID[,ID...]` — bound the offline pass to named matches.** Comma-separated match ids;
a short prefix (8 characters or more) is accepted when it designates ONE match of the registry,
and refused with a clear error when it is ambiguous (the candidates are listed) or unknown. The
freshness rule is unchanged: a named match that is already fresh is skipped unless `--force`;
`--limit` applies after the filter; `--dry-run` lists every retained film. Refused with
`--online` (that pass picks its films from the player's history, not from the registry) and with
`--credit-only` (the SQL → SQL pass does not read this selection).

**Tables written by the isolation pass.** Besides the kill source, the films pass writes, per
match and in ONE transaction sharing a single `decode_pass`: `match_lives`, `match_death_context`
and `match_death_mates` (the state and position of each teammate of the victim at the instant of
each death; INSERT-only, read through `match_death_mates_latest`). A match is stale until its
`IsolationDecoderRev` reaches `isolement-2026-10-17-positions` (the 2026-10-17 bump also rewrites `kill_positions`: renamed players, posthumous killers, and a side the film shows no sample for at the instant, held at its last sample outside a vehicle or placed at the seat of the vehicle it occupies; the victim of `match_death_context` is placed by the same reading): the first run after that bump
re-decodes the whole park (about 1 600 films, resumable by `decoder_rev`). The pass is atomic per
match: if the teammate rows of a match fail validation, nothing of that match is published for
the pass (`match_lives` and `match_death_context` included).

**Life placement recomputed (`placement-2026-11-24`).** The range of the radar (18 m, 24 m) used to be handed to the
decoder in real meters although it compares game units: `beyond_ms` (time beyond the radar) was under-estimated by a
radius three times too wide. `killcollector.PlacementRev` moved to `placement-2026-11-24`, so `backfill-killsource`
selects every match whose placement carries an older revision (about 1 450 matches on the developer's copy). It needs the
film in the local cache: a match without a cached film keeps its previous value and is counted apart.
Nothing runs by itself: neither the post-sync backlog nor the server start read this revision. `radar_m` is
unchanged (real meters); the old rows are told apart by their `decoder_rev`, no reader filters on it.

**`--workers` (default 3) — N films decoded in parallel, only ONE touching the database.** The
cost breakdown (lot 5.24.1) measures **93 to 99 % of a film's time as CPU outside the
database**: that is the only reason parallelism helps here. Writes and both per-match reads go
through a single token (`PorteDeLaBase`), so at any instant at most one goroutine talks to the
database. The ceiling is a MEASUREMENT, not a knob: the worst film of the corpus peaks at
**422 MiB**, the pass caps itself at 4 GiB, hence **9 workers at most** — beyond that the
command refuses at startup, quoting the figure. Measured gain with 3 workers over 9 films:
**9.7 s → 3.5 s (×2.7)**, with identical rows written
(`TestOuvriers_MemesLignesQuUnSeulOuvrier`).

**`--status` — "where does it stand?", from another terminal.** It READS the state file and
prints it once, **without opening any database** (the only way to query a process that holds the
shared database in write mode). The file is rewritten **after every film**, at
`data/global/admin_state/backfill_killsource_{slug}.json`:

```
backfill-killsource [halo_infinite] — phase films, PID 11480
  demarree     2026-09-22T13:19:13+02:00 (il y a 0s)
  mise a jour  2026-09-22T13:19:14+02:00 (il y a 0s)
  revisions    morts killsource-2026-09-22.2 | isolement isolement-2026-09-15-decoupage-du-catalogue
  films        1 / 3 traites — 5 chunks / 100
               1 ecrits (42 morts), 0 sans film, 0 sans kill-feed, 0 cle inconnue, 0 abandons sur delai, 0 erreurs
               1500 deja a jour au demarrage (sautes : c est la REPRISE, et elle se decide en base)
               3 ouvrier(s), 0.00 films/min, 0.400 s/chunk mesure — reste ~13s
               fin estimee vers 2026-09-22T13:19:26+02:00
  dernier fini petit (5 chunks) en 2.00 s — ecrit
  EN COURS     gros (65 chunks) depuis 12.0 s
```

The **ETA counts CHUNKS, not films**, and is divided by the worker count: the big films run
last, so a remainder counted in films would announce a near finish right before the most
expensive tail. The per-chunk cost is the one **measured since the pass started**, not a
constant. A state not updated for more than 10 minutes is flagged as such. The pass's own
terminal gets a progress line **every 25 films OR every 60 s**, carrying the same figures.

**Resume — the key is `decoder_rev`, IN THE DATABASE.** A match whose current passes (the
`_latest` views) all carry the current decoder revision is skipped: interrupting and re-running
**the same command** picks up where it left off. The state file is **not** a source of truth for
resume: deleting it only loses a display. `Ctrl-C` (or `SIGTERM`) stops DISPATCHING films; the
ones in flight run to completion and are written, the state is closed with its cause, and the
command exits with code **130** (distinct from 0 for a finished pass and 1 for a failure). A
**second** `Ctrl-C` kills the process immediately.

#### Projecting replay artifacts into the database — RELEASE ORDER MATTERS

Two passes read the already-cooked replay artifacts (`data/cache/replays/{slug}/{short8}.json.gz`, or `.json` in a parc not yet converted)
and project them into shared tables. **Neither decodes a film.** Both are RELEASE tasks, and
both need the **server stopped**: they take `OpenReadWrite` on the shared DB and run the shared
migrations themselves — including under `--dry-run`.

```bash
# 1. RE-COOK the artifacts first — schema 39 makes every earlier artifact stale, and this is
#    the pass that makes `bombStats` exist in them at all. An artifact is up to date when its
#    schema is current AND its step (`frameIntervalMs`, absent = 100 ms) is LevelUp's current
#    cooking step (`replaybuild.CookFrameIntervalMS`): a replay baked on another grid is stale too.
go run ./cmd/levelup backfill-replay [--dry-run] [--force] [--limit N] [--only-existing]

# 2. Equipment and pad usage -> match_usage_players + match_usage_films.
go run ./cmd/levelup backfill-usage-summary [--dry-run] [--force] [--match ID] [--limit N] [--title S]
#    On a COPY of the shared DB (refused when it is the live one): add `--base <COPY> --artifacts-dir <DIR> [--months N]`;
#    the copy is migrated, the artifacts of DIR are read-only, nothing else is written.
#    The LevelUp measures of this table (shield breaks and recharges, revenge, shield at the
#    start of a lost duel, share of isolated kills) carry a revision (`UsageLevelUpRev`): changing it makes
#    this pass re-project every match, still without decoding a film.

# 2 bis. Validity guard (D-14) of the new Ascension profile measures. READ-ONLY, on a COPY of the shared DB
#    (refused when it is the live one): for each guarded measure, split-half correlation between players
#    and constant sign of the win-minus-loss gap; prints the figures and the verdict line to record in
#    `playerdims/validity.go`. A guarded measure with no recorded verdict is never served.
go run ./cmd/levelup ascension-validity --base <shared DB COPY> [--title S] [--months 12] [--measures K[,K]] [--players XUID[,XUID]] [--batch N]

# 3. Assault statistics -> match_bomb_stats (append-only) + dated facts in
#    match_objective_events. Dry run FIRST: it prints per-match counters and writes nothing.
go run ./cmd/levelup backfill-bomb-stats --dry-run
go run ./cmd/levelup backfill-bomb-stats [--force] [--match ID] [--limit N] [--title S]

# 4. Net flag grabs -> match_flag_grabs_net (append-only). It reads the artifacts AS THEY
#    ARE: no decoding, NO RE-COOK — every artifact from schema 14 onwards already carries
#    the flag carry timeline. Independent of pass (1), and it may run before it.
#    The juggling window comes from regulation.toml; CHANGING IT REQUIRES --force, since
#    rows already written carry the previous window and resume would never revisit them.
go run ./cmd/levelup backfill-flag-grabs-net --dry-run
go run ./cmd/levelup backfill-flag-grabs-net [--force] [--match ID] [--limit N] [--title S]

# 4 ter. Per-weapon ACCURACY (shots, hits, approximate share, HEADSHOT HITS) -> match_weapon_accuracy
#    (append-only, read through match_weapon_accuracy_latest). Same motif as (4): it reads the
#    artifacts AS THEY ARE (schema 130 onwards carries shotStats[].weapons[]), no decoding, NO
#    RE-COOK. An older artifact is counted "no per-weapon breakdown", never written as zero.
#    Gated on the film.weapon_accuracy capability; the hits per body zone (zone_* columns, head included) are
#    written only when the title also has film.weapon_hit_zones, otherwise they stay NULL ("unknown", never 0).
#    Zones come from the per-weapon breakdown (schema 156 onwards): an artifact of an older schema writes
#    nothing when its match already has rows (counted "old schema"; they already read as "zones unknown"), and
#    is written WITHOUT zones when the match has none yet (so a match without a film keeps its per-weapon
#    breakdown); a regenerated replay writes its zones through the generation chain. The old head_hits column has no writer and no reader.
#    Resume is by PROJECTION REVISION: every row carries the revision that wrote it (projection_rev), a match
#    whose latest pass already carries the current revision is skipped, and a full pass stores the revision
#    in the shared sync_meta (key weapon_accuracy_revision). The same catch-up runs by itself when the server
#    starts and the stored revision differs from the binary's (background task, off in demo mode, waits for a
#    running game): the command is for a server that is stopped, or to force a pass.
#    --force rewrites the matches already at the current revision too (after a regeneration of the replay
#    fleet, or to redo the zones).
go run ./cmd/levelup backfill-weapon-accuracy --dry-run
go run ./cmd/levelup backfill-weapon-accuracy [--force] [--match ID] [--limit N] [--title S]

# 4 bis. Weapon TIERS of pad pickups -> match_pad_pickups_by_tier (append-only). Same motif
#    as (4): it reads the artifacts AS THEY ARE, no decoding, NO RE-COOK. The tier comes
#    from the MAP (the Forge spot confirming the match pad, reference map_weapon_pads.json)
#    and from the film spawn loadouts; never from the weapon name. ADDING A MAP TO THE
#    REFERENCE REQUIRES --force: rows already written carry the previous join (pickups left
#    as `non_classe` that would become `terrain` or `puissance`), and resume would never
#    revisit them.
go run ./cmd/levelup backfill-pad-tiers --dry-run
go run ./cmd/levelup backfill-pad-tiers [--force] [--match ID] [--limit N] [--title S]

# 4 ter. Emprise VEHICLES resource (takes, time aboard, frags matched to the killer's ride
#    episodes) -> match_vehicle_takes (append-only). Same motif as (4): it reads the
#    artifacts AS THEY ARE, no decoding, NO RE-COOK; the only database read is the match's
#    frags in match_kill_events_latest. An artifact older than schema 67 (no occupation read)
#    is written as "not measured", never as zero: this is the state of the whole corpus until
#    it is re-baked. RESUME KEYS ON PRESENCE, so AFTER A RE-BAKE (or once death events have
#    landed) --force IS REQUIRED: the row in the database would keep saying "not measured".
#    SERVER STOPPED, including for --dry-run (it plays the migrations).
go run ./cmd/levelup backfill-vehicle-takes --dry-run
go run ./cmd/levelup backfill-vehicle-takes [--force] [--match ID[,ID...]] [--limit N] [--title S]
#    --match: comma-separated match ids or unambiguous prefixes of 8+ characters, resolved
#    against the registry like backfill-killsource; unknown / ambiguous / too short = refused,
#    nothing written.

# 4 ter bis. LEAD SHARE ("Mainmise": the share of the played time a side is alone in the lead of
#    the score, and the number of lead changes) -> match_lead_share (append-only). Same motif as
#    (4 ter): it reads the artifacts AS THEY ARE, no decoding, NO RE-COOK, one artifact at a
#    time; the only database read is the match's mode and duration in the registry. A match the
#    measure refuses (few-points mode such as flag/hill/bomb, score not covered, clock without
#    origin, ...) is written as "not measured" with its reason, never as zero. RESUME KEYS ON
#    PRESENCE, so AFTER A RE-BAKE (or a rule change) --force IS REQUIRED. SERVER STOPPED.
#    --dry-run opens the shared database READ-ONLY (nothing written, no migration, the table
#    need not exist): one line per match and a tally with the measured rate and refusals by reason.
go run ./cmd/levelup backfill-lead-share --dry-run [--limit N]
go run ./cmd/levelup backfill-lead-share [--force] [--match ID[,ID...]] [--limit N] [--title S]

# 4 ter bis b. MVP AND LVP OVER TIME -> match_role_timeline (append-only). For every 30 s slice of
#    the played time, the end-of-match badge rule (`analysis.ComputeMVPLVP`, unchanged) applied to the
#    totals since kickoff; the last slice reads the final scoreboard and equals the badge. Reads the
#    stored artifacts AS THEY ARE (no decoding) and the final scoreboard in the shared database, one
#    artifact at a time, one transaction per match. A match without artifact gets no row; a refused
#    measure is written as "not measured" with its reason. RESUME KEYS ON THE CALCULATION REVISION
#    (`calc_rev` = `roletimeline.Rev`): a pass of another revision, or no pass, is (re)projected;
#    --force rewrites the rest. --dry-run opens the database READ-ONLY (no migration; coexists with a
#    running server): one line per match, including whether the last slice matches the badge, then a
#    tally by reason. Without --dry-run: SERVER STOPPED. --db and --replays-dir point at a copy.
go run ./cmd/levelup backfill-role-timeline --dry-run [--limit N] [--match ID[,ID...]]
go run ./cmd/levelup backfill-role-timeline [--force] [--match ID[,ID...]] [--limit N] [--title S] [--db PATH] [--replays-dir DIR]

# 4 ter ter. MATCH KICKOFF (ADR 0050): recomputes, for every match of the shared database, the
#    kickoff (`real_start_time`), its source (`real_start_source`: `film` when the replay artifact
#    publishes `t0FilmMs`, otherwise `api`, the estimate from the arrivals of the players present at
#    the start, refused when negative or beyond 120 s; empty = unknown) and the time played of every
#    player (`match_participants.time_played_seconds`, same formula, computed on that kickoff; a
#    player whose arrival is unknown keeps the API value). It is the SAME function as the startup
#    catch-up, which runs when the revision stored in the shared `sync_meta` (`kickoff_revision`)
#    differs from the binary's. NO decoding: the replay kickoff is read from the stored artifacts as
#    they are. Batches of --lot matches, one short writer burst each; a second run writes nothing.
#    --dry-run opens the database READ-ONLY (no migration; coexists with a running server) and prints
#    the gaps: matches per source, matches whose kickoff value or source changes, players whose time
#    played changes and the distribution of the gap. An unreadable replay does not fail the run: it is
#    counted (kept film / resolved without the replay) and treated as absent. Without --dry-run: SERVER STOPPED, migrations
#    played, then the revision is stored after a complete run without failure. --db and
#    --replays-dir point at a copy of the database and another artifact folder.
go run ./cmd/levelup backfill-kickoff --dry-run [--db PATH] [--replays-dir DIR] [--title S]
go run ./cmd/levelup backfill-kickoff [--lot N] [--db PATH] [--replays-dir DIR] [--title S]

# 4 ter-ter. Highlights calibration: pours the moments players dismissed (deleting a clip stores a "none"
#    vote, ADR 0052 D-10) into the detector's ground truth (`internal/service/highlights/testdata/
#    verite_terrain.json`, key `negatifs`) as ANONYMISED negatives: "a moment the detector must not propose".
#    The ground truth is versioned and public, so it holds only anonymous keys (`M31` match, `J02` player).
#    The table key -> real match / real player lives OUTSIDE the repository, in
#    data/titles/<slug>/highlights_calibration/correspondance.json (`PathResolver.HighlightsCalibrationTablePath`;
#    back it up: without it the keys already poured cannot be read back). The command never prints a real
#    identifier. Reads the dismissals through the `_latest` view with `OpenReadForQuery` (coexists with a running
#    server). The window (replay axis) is put on the match clock with the replay artifact of the match; with no
#    artifact the dismissal is left for a later run, a dismissal stored without a window is poured without one
#    (not judgeable). Idempotent: a dismissal already poured is not duplicated. It also takes over the keys of the
#    tests' `testdata/ids.local.json` so new keys never collide. --dry-run prints the count and writes nothing
#    (neither the table nor the ground truth). `TestVeriteTerrain` reads the negatives: a moment the detector
#    proposes on a dismissed window is an error.
go run ./cmd/levelup calibrate-highlights --dry-run [--db PATH] [--replays-dir DIR] [--title S]
go run ./cmd/levelup calibrate-highlights [--truth FILE] [--table FILE] [--ids-locaux FILE] [--db PATH] [--replays-dir DIR] [--title S]

# 4 ter-bis. Truncated durations: matches whose registry duration is shorter than the game (last
#    highlight event more than 60 s after the duration, OR stored replay longer than the duration by
#    more than 30 s). --liste prints that measured list WITHOUT any API call. Otherwise the matches
#    are re-read from the Halo API (tokens of --gamertag, token store, no re-capture) and their
#    duration, end time and players' time played are rewritten by the single kickoff persister; a match
#    whose re-read duration is still shorter than the game is refused and left untouched. A second run
#    writes nothing. --dry-run re-reads and resolves without writing (read-only database). Without it:
#    SERVER STOPPED. The matches written are followed by the line to replay their lead share.
go run ./cmd/levelup backfill-durations --liste [--db PATH] [--replays-dir DIR] [--title S]
go run ./cmd/levelup backfill-durations --gamertag X [--dry-run] [--match ID,ID] [--rps N] [--db PATH] [--replays-dir DIR]

# 4 quater. Named zones (callouts) of the Forge maps played that have none -> the GENERATED
#    catalogue reference/generated/map_callouts.json (git-ignored; the committed
#    map_callouts.json is never written). Each map's variant (.mvar) is read from the cache
#    (data/cache/mvar/<map_id>/), otherwise downloaded ONCE through the CLI token pool and
#    stored in the cache. NO RE-COOK: zones are resolved by the service at read time.
#    Idempotent (covered maps skipped, append-only). Prints one line per map and a tally,
#    with the place string_ids missing from the lexicon. The sync does the same for every
#    new map (post-sync step, after the weapon-pad catch-up). Capability map.forge_callouts.
#    SERVER STOPPED (registry read + token pool).
go run ./cmd/levelup backfill-map-callouts --dry-run
go run ./cmd/levelup backfill-map-callouts [--hors-ligne] [--carte ID[,ID...]] [--rps N] [--cache-dir D] [--title S]

# 5. Tactical occupation rasters -> compressed (gzip) JSON sidecar files, `{short8}.json.gz`, under
#    data/cache/replays/{slug}/rasters/. NO database is opened, not even read-only: the
#    sidecar is per-match and anonymous, so nothing has to be asked of DuckDB.
#    Schema 7 adds the team, the height and, per respawn, the death point and the snapshot of the
#    other living players: sidecars of an older schema are rewritten from their artifact (no film
#    read). Schema 8 drops the decision source and the per-source counts: a respawn is only what the
#    film reading decides, and a match without any film reading has none.
#    Sidecars are written compressed, like the replay artifacts; a raw `{short8}.json` left by an older
#    version is never read and is removed when its `.json.gz` is written or its replay is purged.
#    Check: zgrep -l '"schema_version":8' <data>/cache/replays/halo_infinite/rasters/*.json.gz | wc -l
go run ./cmd/levelup tactical-rasters --backfill [--dry-run] [--limit N] [--title S]

# 6. Respawn forecast model (capability film.spawn_forecast). Reads the replay ARTIFACTS one at a
#    time and the match registry read-only (OpenReadForQuery; if another process holds the base
#    for writing, it says so and stops). Nothing is written except, for `fit`, the versioned
#    weights file data/titles/{slug}/reference/spawn_model.json. The mode families come from
#    config/titles/{slug}/mappings/spawn_families.toml (a title without the file has no measure).
#    --matchs-min-carte defaults to 8 for `evaluate` (the starting measure) and 3 for `fit`.
#    `fit` only rewrites the reference file on the whole fleet and every family: with --famille or
#    --limit it refuses, unless --sortie <file> writes elsewhere.
#    The command that reproduces the shipped weights file (run from the repo root, LEVELUP_DATA_DIR
#    pointing at the data folder that holds the replay artifacts):
#      levelup spawn-model fit --matchs-min-carte 3
go run ./cmd/levelup spawn-model evaluate [--sections m3,m4|poids] [--famille F] [--matchs-min-carte N] [--variantes] [--limit N] [--title S]
go run ./cmd/levelup spawn-model fit [[--matchs-min-carte N] [--famille F --sortie FILE] [--limit N --sortie FILE] [--title S]
```

`backfill-replay` never cooks matches of a mode the replay does not handle (PvE Firefight —
decision of 2026-10-15; the verdict is the registry flag `match_registry.is_firefight`, read
through `analysis.SQLModeNonGere`, never a mode name or a slug). They are counted as
`mode non gere` in the summary, under every form of the pass (`--force`, `--only-existing`,
`--repair-impoverished`); `--one <id>` on such a match is refused with an explicit error. The
post-sync step, the admin build/enqueue actions and the demo replay picks apply the same
exclusion, and the replay service answers "no replay" (404 `replay_not_available`) for these
matches even if an artifact is still in the cache. To remove artifacts cooked before that
decision (artifact, derivation mark and raster sidecar; the film cache is never touched):

```bash
go run ./cmd/levelup backfill-replay --purge-non-geres --dry-run   # lists, deletes nothing
go run ./cmd/levelup backfill-replay --purge-non-geres             # deletes
```

Pass (5) is idempotent: a sidecar is only rewritten when it is missing, when its own
`schema_version` is no longer current, or when its `artifact_schema_version` no longer
matches the artifact it was projected from (so, after a re-bake). A second immediate pass
writes zero files. **Sidecar schema 3** adds deaths (with the distance to every other named
player alive at that instant), spawn-exit routes and the starting-spawn flag: every v2
sidecar is stale and this pass rewrites it.

Running (3) before (1) is a **silent no-op**: artifacts older than schema 39 carry no
`bombStats`, so nothing is written and every match lands in the `sans calque` counter. Both
passes are resumable — a match already present in the `_latest` view is skipped unless
`--force`. `backfill-usage-summary` additionally re-summarises when the projection revision or
the artifact schema has moved.

**Per-match summaries of the kill feed** (`match_kill_heads`, `match_kill_pairs`,
`match_assist_pairs`, ADR 0039). Every pass written by the sync carries its summaries; this command
writes them for the passes that have none (written before the summaries existed) or whose head
comes from an older revision of the rule. It decodes no film: it re-reads the current pass of each
match from `match_kill_events_latest`. **Server stopped** (it takes `OpenReadWrite` on the shared
database and plays the shared migrations, `--dry-run` included; if another process holds the
database it refuses and says so). Resumable: the list is an anti-join "current pass without a head
at the current revision", so a second run finds nothing. It logs one progress line per batch and
ends on the number of matches still to do, which must be 0 (the data health check reports the same
gauge, `levelup.kill_summaries_pending`).

```bash
go run ./cmd/levelup backfill-match-summaries --title halo_infinite --dry-run   # counts, writes nothing
go run ./cmd/levelup backfill-match-summaries --title halo_infinite [--batch N]  # default batch: 250 matches
go run ./cmd/levelup backfill-match-summaries --title halo_5
```

### Backup / restore

```bash
go run ./cmd/levelup backup  --gamertag X [--output-dir D] [--compression-level 9]
go run ./cmd/levelup restore --gamertag X --backup-dir D [--replace] [--dry-run] [--tables T1,T2]
go run ./cmd/levelup restore-csr --gamertag X --backup PATH [--dry-run]
go run ./cmd/levelup backup restore --from D:\Backups\levelup-20261103-0930 --to D:\LevelUpData [--dry-run] [--force]
levelup-server.exe -mode restore --from D:\Backups\levelup-20261103-0930 --to "%LOCALAPPDATA%\LevelUp" [--dry-run] [--force]
```

`backup restore` restores a set written by the desktop application's periodic Parquet backup (Settings > Application, `backup_dir`;
see `docs/RUNBOOK_DESKTOP.md`). **`levelup-server.exe -mode restore` is the same command** (same flags, same function): the installer ships
`levelup-server.exe` and not `levelup.exe`, so a new PC restores with the server it already has (no configuration is loaded, no port is bound,
no database is opened beyond the restore); `levelup backup restore` is the alias for a checkout. **Server stopped**: the command takes the
instance lock of the target data root (`--to`, the folder that holds `titles/` and `auth/`) and refuses while it is held; **every server profile
holds that lock while it runs, and `--force` never bypasses it** (it only allows replacing databases that exist). A leftover `<base>.wal` in the target
is refused without `--force` (start the application once for a clean stop, or delete the WAL if losing the last writes is acceptable); a set whose
`db/` folder holds a file the manifest does not list is refused. It first checks every SHA-256 sum of the manifest, recreates each database from its
Parquet files in the state of its epoch (the next start applies the missing migrations), then puts the configuration and authentication
files back. A target that already holds one of the set's databases is refused without `--force`; `--dry-run` checks the set and lists what
would be restored, writing nothing. The archived films are not part of a set.

```bash
levelup-server.exe -mode uninstall-cleanup      # called by the uninstaller; no flag
```

`-mode uninstall-cleanup` removes what the application put OUTSIDE its folder, then exits: the per-user startup entry (the `LevelUp` value of
`HKCU\...\Run` and its `StartupApproved` value, only when its command points into the folder of the program being uninstalled) and the scheduled
task `LevelUp\Refresh-<8 hex>` of the data root in `LEVELUP_DATA_DIR` (only when its action runs the server of that same folder: two installations of
one user share the default data root, hence the task name, and the other one's task is left, `tache=foreign`). It opens no database, binds no port, takes
no lock, and never touches the data root. It also removes the installed resource pack and the engine's `web` and `config` folders (the latter only when
`web/index.html` exists, and whole: the front's files are named by a content hash, so after an update the uninstaller no longer lists the old ones; a file at
the root of the program folder stays). Exit 0 when nothing existed or was foreign, 1 when a read or a deletion failed (the NSIS hook ignores the code:
uninstalling never depends on it); the report goes to stderr (`demarrage=… tache=… ressources=… moteur=… ok=… exit=…`). Set `LEVELUP_UNINSTALL_WITNESS` to a path to also get
the report line in a file (what `e2e-install.ps1` checks, exit code included). The installer's `NSIS_HOOK_PREUNINSTALL` first checks that the application
is not running (Cancel at "LevelUp is running" removes nothing), then runs it before the files are deleted. It does not run in the updater's flow
(`/UPDATE`: the updater never calls the old uninstaller), but a MANUAL update (installer launched by hand, "uninstall before" ticked by default) or a
passive reinstall (`/P`) calls the old uninstaller without `/UPDATE`: the entry and the task are then removed, and put back at the next launch if the
setting is on. After the cleanup the template of Tauri deletes the `Run` value of the product without looking at it; the hook reads it first and writes
it back when it did not point into the uninstalled folder.

### Player identities (directory and purge — ADR 0035)

Four registries describe a player: the account (`data/auth/users.json`), the credentials
(`data/auth/watcher_tokens/{xuid}.json`), the tracking profile (`db_profiles.json`) and the
watcher daemon's live tracking. The only key that joins them is the **xuid**. `identity list`
reads them together and flags what does not line up; `identity purge` removes an identity from
all of them.

```bash
go run ./cmd/levelup identity list                          # directory, anomalies included
go run ./cmd/levelup identity purge <xuid>                  # DRY RUN: prints the report, deletes nothing
go run ./cmd/levelup identity purge <xuid> --yes            # executes
```

- **The shared match warehouse is never touched.** Matches already persisted in
  `shared_matches_v2.duckdb` also carry the data of the purged player's opponents and
  teammates, and the warehouse is append-only by design (ADR 0026). The purge never even
  opens it.
- **Dry run is the default.** Without `--yes`, the command prints the complete report of what
  it would do and exits 0.
- **Order** (ADR 0035 D6): live tracking, then profile entries and their player directories,
  orphan directories, credentials, group memberships, and finally the account. A failing step
  never stops the following ones — the report is always complete and names each failure.
- **An administrator account is refused.** Removing the last admin would lock administration
  out of the instance; do it deliberately, by hand.
- **Precondition: the server must not be holding the player DB.** The purge deletes the
  player's directory along with its DuckDB file. It evicts the cached handles of the *current
  process* only: if the server holds the file, the deletion fails (Windows lock) and the step
  is reported as failed. Stop the server, or purge a player who is not being tracked.

### Token pooling (consent — ADR 0038)

A player's token joins the shared pool that serves everyone's sync only if that player decided
so (Settings, Sync tab; asked at first Xbox sign-in). No recorded decision means no pooling.
`pool-sharing list` shows where each player stands; `pool-sharing grandfather` records the
agreement of players who gave it outside the application, before the setting existed.

```bash
go run ./cmd/levelup pool-sharing list                      # state per player: granted / declined / undecided
go run ./cmd/levelup pool-sharing grandfather --players GT1,GT2        # DRY RUN: lists who would be marked
go run ./cmd/levelup pool-sharing grandfather --players GT1,GT2 --yes  # records the agreement (basis grandfathered_explicit)
go run ./cmd/levelup pool-sharing grandfather --all [--yes]            # every player with no decision: only if ALL agreed
```

- **Only run `grandfather` for agreements actually collected**: it writes a consent on the
  players' behalf. It never overwrites an existing decision, including a refusal.
- The running server applies a decision made in the app at once; a decision written by the CLI
  is picked up at the next pool scan (or at restart).
- **In production** the CLI ships in the image: run it inside the server container, e.g.
  `docker compose exec -T -u appuser levelup levelup pool-sharing list` (from `/opt/levelup`). It only reads
  and writes `data/auth/watcher_tokens/`, never a DuckDB file, so the server can stay up. Run it as
  `appuser` (`-u appuser`): the hardened container drops the capabilities that let root write files
  owned by the app, and the command fails with `permission denied` otherwise.

### Film archive (recompression and relocation — ADR 0045 D-12, decision D-18)

The archive holds every downloaded film (`film_chunks/` and `film_manifests/`, under
`film_archive_dir` or `<data>/cache` by default). A film expires on the Halo side and can never be
downloaded again, so both operations below are **yours to launch, with the server stopped**: nothing
runs them on its own (no cron, no startup task).

New chunks are written in zstd level 3 (about 75 % smaller). Existing raw and zlib chunks are
recompressed by `film recompress`, one film at a time: each chunk is compressed, decoded back and
compared to the original before the file is replaced atomically. A chunk already in zstd is skipped,
so an interrupted run resumes by running it again. Readers accept raw, zlib and zstd chunks by their
header, and a film's decoded facts do not depend on the storage form.

```bash
go run ./cmd/levelup film recompress --dry-run               # reads and compresses in memory, prints the gain, writes nothing
go run ./cmd/levelup film recompress                         # converts the whole archive
go run ./cmd/levelup film recompress --films 000d5950,01e1f945   # only these films (short ids)
go run ./cmd/levelup film archive-move --to D:\Films          # moves the archive to an empty folder, then records film_archive_dir
go run ./cmd/levelup film archive-move --default             # brings it back under <data>/cache
go run ./cmd/levelup film archive-move --to D:\Films --resume   # resumes an interrupted move
```

- The settings screen (Settings, Data tab) shows the archive size and free space, and the first-launch
  wizard offers to keep films or not. Changing the folder there is refused while the archive holds
  films or the target is not empty; `archive-move` does the move (run with the server stopped; the saved
  folder applies at the next start). On an empty archive (first-launch wizard) the new folder applies at once.
- Without an archive (`archive_films` off) replays are still built and facts persisted, the chunks
  are removed once cooked, and the replay retention must stay unlimited (the purge assumes a rebuild
  from the archive).
- The default of `archive_films` comes from the deployment profile (capability `ArchiveFilmsByDefault`): on
  for the desktop application, development and the demo; off on a hosted server, which does not keep films.
  A value saved in `app_settings.json` always wins. The frag source (post-sync) reads the setting for each
  film it downloads: off, the film is decoded from memory and not written, in every profile (the replay pass
  downloads the film again anyway: the server's Halo client has no film cache). The counter `killsource_films_non_archives` counts the films not written.
- To measure the gain on your machine: `du -sh data/cache/film_chunks` before and after `film recompress`.

### Import matches by id (`levelup import-matches`)

Brings matches named by id into the SHARED database, then archives their film. Use it to give the 3D
scene a map the machine never played, from a match played by someone else. Run it with the **server
stopped** (single writer, ADR 0013), `--dry-run` included. The data root is the process one:
`LEVELUP_DATA_DIR` aims at the installed desktop application, otherwise `data/` of the repository.

```bash
go run ./cmd/levelup import-matches --match ID[,ID...] --dry-run            # what would enter, no request, no write
go run ./cmd/levelup import-matches --match ID --match ID --player GAMERTAG   # repeatable
go run ./cmd/levelup import-matches --from-file ids.txt --player GAMERTAG     # one id per line (# comments)
go run ./cmd/levelup import-matches --bureau --from-file ids.txt --player GAMERTAG   # the installed desktop app (closed)
```

- `--bureau` loads the configuration under the desktop deployment profile (`config.LoadDesktopTool`): the data root is the
  application's (`LEVELUP_DATA_DIR` if set, otherwise the `LevelUp` folder under `%LOCALAPPDATA%`) and the token files are read
  through its DPAPI vault. **Close the application first** (single writer, ADR 0013). Side effects of the desktop profile: the
  session secret file of the data root is read, and created if missing; the system time zone and language are read; the
  `.env.local` of the data root is loaded without overriding a variable already set. Without `--bureau`, the CLI keeps its
  default profile and cannot open the sealed token files of a desktop data root.

- Written by the sync path (`persist.BatchBuilder`, INSERT only, ADR 0019/0030) into the shared database
  ONLY. No player database is opened or written: a player sees a match in their history and statistics
  only as a participant of the shared database, so an imported match played by others does not enter them.
  `match_registry.first_sync_by` reads `import-matches`.
- Tokens are the sync ones (multi-user store, pool sharing ADR 0038); `--player` names the player whose
  token or pool sharing serves, like `--gamertag` of `archive-films`. Required outside `--dry-run`.
- A match already in the registry is skipped and counted (replaying writes nothing). An invalid id
  (`title.IsValidMatchID`) refuses the whole command before any access. A match Halo no longer serves
  (404/410) is counted "not found" and the run goes on.
- Films go through the `archive-films` path (same archive, `--cache` to aim elsewhere): imported matches
  and already-known matches without a complete film in the cache. A film missing on the Halo side is
  counted, not an error. The final log line gives imported, already known, not found, films archived,
  films missing and failures; failures (not 404) make the exit code non-zero.
- The post-sync scoring of a player (performance, sessions, ratings) does not run: nothing is player-owned.
- Firefight PvE statistics are not imported: only the shared match tables are written.
- Schema guard: before any write the command reads the schema state of the shared database (`title_schema_version` and
  `schema_migrations`, read-only). A database with pending steps (an installed application older than this binary) or newer
  than it is refused with a clear message, nothing written. `--migrer` first runs the server's shared migration path (backup
  copy of the closed database, then the runner) and goes on; it is never done by default and is refused with `--dry-run`. Only
  the shared database is checked. The start of a run prints the data root in use and the profile; `--dry-run` reports the
  schema state and writes no match or film (with `--bureau` it can still create the session secret file).

### Shared 2D replays (cleanup — `levelup replay prune`)

Two servers (the installed application and the development server) can share one folder of generated 2D
replays: the setting `replay_artifacts_dir` (absolute path, empty = `<data>/cache/replays`, read at start).
Replays are filed as `<folder>/<title>/couches-<fingerprint>/`. The fingerprint comes from the decoder's layer
revisions (source, profile, grammar, kill facts, objective facts; the publication layer is left out, so a schema
bump still republishes in place). Two decoder versions therefore live side by side without overwriting each other,
and a server finds the replays of its own version. Setting the folder moves nothing: replays already built stay
where they are, and the server builds what is missing in the new folder.

`replay prune` removes fingerprint folders other than this server's. **Yours to launch**: nothing runs it on its own.
It is a **simulation by default**: it lists each other fingerprint folder with its last write date and file count,
from the oldest to the newest, and the space returned. Only `--apply` deletes, and this server's fingerprint is never
deleted. A folder written more recently than the last file of this server's fingerprint is flagged ("newer than this
server's: another server may be using it") and is **kept** by `--apply`; `--include-newer` deletes it too. Only folders
named `couches-<12 hex>` are touched.

```bash
go run ./cmd/levelup replay prune                          # simulation: lists the other fingerprints (date, files) and the space returned
go run ./cmd/levelup replay prune --apply                  # deletes those older than this server's
go run ./cmd/levelup replay prune --apply --include-newer  # also deletes the newer ones (another server may use them)
```

- A server still on an older version builds its replays in its own fingerprint folder, and run from that server the
  command sees the newer fingerprint as foreign: prune from the most recent server, after every server has moved to
  the new version.
- One regeneration of the replay park per decoder version (CLAUDE.md rule 19) still holds, and it now serves
  every server that shares the folder: the first one to build a match fills the folder for the others.

### 3D replay files (relocation — `levelup replay3d move`)

The 3D scene keeps its files (maps, matches, weapon and armour libraries) in one folder: `replay_3d.dossier`,
or `<data>/cache/replay3d` by default. Two servers (the installed application and `make desktop-dev`) can share
one folder. Changing the setting moves nothing; `replay3d move` is the gesture that moves the folder, or joins
an existing one. **Yours to launch, with the server stopped**: nothing runs it on its own.

```bash
go run ./cmd/levelup replay3d move --to D:\LevelUp\replay3d            # copies to an absent or empty folder, then records the setting, then removes the origin
go run ./cmd/levelup replay3d move --default                           # brings the folder back to <data>/cache/replay3d
go run ./cmd/levelup replay3d move --adopt D:\LevelUp\replay3d         # joins an existing 3D folder without copying (second server)
go run ./cmd/levelup replay3d move --to D:\LevelUp\replay3d --resume   # resumes an interrupted move
```

- **Scene closed everywhere.** A scene holds a presence lock in the folder it uses (`.verrous/`); the command
  refuses if one is held, in this server or in another, on the origin or on the target. Close the application or the
  server that uses the folder first. `--adopt` only checks the origin (the folder this server leaves): the shared
  folder may be open in the other server while it is adopted, since nothing is written there (the build locks and
  the shared eviction protect that case).
- **Target absent or empty** (a leftover `.verrous/` folder is ignored); a target inside the origin, containing it,
  or inside the server's state folder is refused. `--adopt` needs an existing folder recognised as a 3D folder
  (a readable `levelup-format.json` stamp, or one of the scene's folders such as `maps/` or `matches/`).
- **Verified copy.** Each entry at the root of the folder is renamed in one step when both folders are on the same
  volume, otherwise copied file by file (temporary name, fsync, size check, modification date kept). No link is
  followed: a link in the tree refuses the move before anything is written. Before the setting is written, every
  file of the origin must be at the target with the same size, and the target must hold the same number of files.
- **Order and resume.** A marker file in the target (`.deplacement-3d-en-cours`, holding the origin) lasts from the
  first write to the removal of the origin. The setting is written last, then the origin is removed, then the
  marker. After an interruption, rerun the same command with `--resume`: files already there are skipped; if the
  setting was already written, only the removal of the origin is finished. Without the marker, `--resume` changes
  nothing and the target is checked as usual.
- **Not copied.** The `.verrous/` folder (the scene recreates it) and any old `levelup-queue.json` /
  `levelup-index.json` left at the root by earlier versions: the queue and the index belong to one server and live in
  its state folder (`<data>/replay3d-state/`), never in the 3D folder. The command lists such files; they stay at the
  origin.
- **Travels with the folder.** `levelup-format.json` (the format stamp) and `levelup-opened/` (one empty file per map,
  dated at its last opening by either server: the shared eviction orders maps on it and spares any map opened less
  than 15 minutes ago) are ordinary entries of the folder and are moved with it.
- **Lock cleaning.** `.verrous/` also holds one build lock file per map, match and library. A running server purges,
  at each cap eviction pass, the build lock files that no map, match or library calls any more and that nobody
  holds; nothing to do by hand.
- **After a move,** any other server that used the old folder must join the new one with `--adopt`; the saved folder
  applies at the next start.
- `--adopt` only writes the setting: nothing is copied, nothing is removed, the previous folder is left as is.

### Replay artifacts (compression)

A replay artifact is stored as `data/cache/replays/<title>/<short8>.json.gz` (gzip, level 6 of the Go
standard library). Its decompressed content is the replay document, unchanged byte for byte: reading and
writing the bytes of an artifact goes through one gate (`internal/replayartifact`). `.json.gz` is the only
form it knows: a raw `<short8>.json` left by an older version is neither read nor listed nor counted, and
that match counts as having no replay until `levelup backfill-replay` rebuilds it (the post-sync catch-up does so by itself only for the 64 most recent eligible matches).
Nothing deletes such a file; it can be removed by hand. The `.meta` header and the `.derived.json` mark keep
the same names, and their `bytes` is the stored size (the size of the file on disk).

### Metadata / seed / migration

```bash
go run ./cmd/levelup seed career-ranks | citation-mappings | medals | rank-translations
go run ./cmd/levelup seed-demo            # generate anonymized demo data (data/demo/), frozen replays included
go run ./cmd/levelup seed-demo --emit-replay-picks   # pick one replay per game mode into config/demo/<gt>/<slug>.json (review, then commit)
go run ./cmd/levelup migrate              # migrate data into the multi-title namespace
go run ./cmd/levelup add-title --name "Halo MCC" [--slug s] [--capabilities matchmaking,media] [--xbox-id X] [--steam-id S]
```

#### Medal icon reference (`static/medals/{slug}/{medal_id}.png`)

The medals page serves one PNG per medal id. `refresh-metadata medal-images` compares the
official GameCMS catalogue (`hi/Waypoint/file/medals/metadata.json`) with the versioned
icons and cuts the missing ones out of the official sprite sheet
(`hi/Waypoint/file/medals/images/medal_sheet_xl.png`, 4096×4096, 256 px tiles, 16 columns).
Tokens come from the watcher store (ADR 0023 — never re-capture one); **no DuckDB file is
opened**, so it is safe to run while the server holds the databases.

```bash
cd apps/go-api
# report only (default): counts and both gap lists
go run ./cmd/refresh-metadata medal-images --player JGtm
# cut every catalogued medal whose icon is missing
go run ./cmd/refresh-metadata medal-images --player JGtm --download
# the sheet runs AHEAD of the catalogue: audit it tile by tile, then pin an id by hand
go run ./cmd/refresh-metadata medal-images --player JGtm --audit-sheet
go run ./cmd/refresh-metadata medal-images --player JGtm --extract-tiles 55,56 --extract-dir /tmp/tiles
go run ./cmd/refresh-metadata medal-images --player JGtm --pin 1053114074:55
# flags: --title-id  --out-dir  --dump-raw FILE  --metadata-path  --sprite-sheet-path  --tile PX
```

Reference for the endpoints and the sprite-index layout: den.dev, *Halo Infinite Medal API:
Infection, VIP, Extraction* (2023-10-11) — <https://den.dev/blog/halo-infinite-medals-api/>.
The sheet holds tiles that the JSON does not list: the JSON is the reference, `--pin` is the
escape hatch, and the guard-rail
`internal/games/halo_infinite/medal_icons_test.go` fails when a medal of the taxonomy has no
icon.

### Languages and translations (ADR 0040)

The languages of the application are listed in `config/locales.toml` (single source). Adding one, step by
step: [Foundations Guide § 3.5](FOUNDATIONS_GUIDE.md).

```bash
# regenerate apps/web/src/lib/i18n/generated/locales.ts, apps/go-api/internal/i18n/locales_gen.go and the
# manifest modules from config/locales.toml; stops at the first manifest leaf that lacks a listed language
node apps/web/scripts/build_i18n_manifests.mjs
# proof language: fabricates `xx` from `en` (text between ⟦ and ⟧) into --out (a temporary folder when
# omitted); touches neither config/locales.toml nor any committed file
node apps/web/scripts/build_i18n_manifests.mjs --pseudo xx [--out DIR]
# generated TypeScript types AND generated locale lists are fresh (also run by the web test suite)
node tools/check-generated-types-fresh.mjs
# Halo names of maps, playlists, pairs and game variants into asset_translations (Discovery UGC API)
cd apps/go-api
go run ./cmd/levelup populate-assets [--types map,playlist,pair,game_variant] [--langs es-ES,es-MX] \
    [--dry-run] [--force] [--concurrency N] [--freshness DAYS] [--title-id halo_infinite]
```

`populate-assets` defaults: all four types, the 14 tags of `domain.TargetLanguages`, concurrency 10,
freshness 30 days; `--langs` ignores (with a warning) a tag outside that list.

### Asset production chains (versioned outputs)

Eleven offline chains, all under `apps/go-api/cmd/`, produce files committed to the repo
(`data/titles/{slug}/reference/`, `static/`, or a generated Go file). None is wired into
`cmd/server` — game decoding and GPLv3 code (the `himap` package of `halo-infinite-map-images`, the `ooz` package of `halo-infinite-files-reader`, Kraken/Oodle)
stay isolated to these binaries. Run from `apps/go-api` unless noted. `--title`/`-title`
defaults to `halo_infinite` throughout.

#### weapon-icons (build + table)

```bash
go run ./cmd/weapon-icons-build                      # game root auto-detected
go run ./cmd/weapon-icons-build -deploy "D:/SteamLibrary/.../Halo Infinite/deploy"
# flags: -out DIR  -max N (images per atlas)  -probe N (descriptor→resource re-sync depth)
go run ./cmd/weapon-icons-table                      # derives the Go table from index.json
```

- Output: `static/weapons-assets/halo_infinite/jeu/` — 168 PNG (weapon icons in outline and
  silhouette, plus the kill-feed atlas) + `index.json` (build) ;
  `internal/games/halo_infinite/weapon_icons_table.go`, generated — DO NOT EDIT (table).
- Prereq: game installed + cgo (Kraken) for `weapon-icons-build`. `weapon-icons-table` needs
  neither — it only reads the versioned `index.json`, so it runs anywhere, including CI.
- Replay when: a game content update grows the icon set (build) ; after every
  `weapon-icons-build` run, so the table stays in sync (table).
- Full chain, correspondence tables and refuted leads:
  `.ai/archive/V7.5/icones/ETAT_DE_L_ART_ICONES.md`.

#### mapquant-build

```bash
CGO_ENABLED=1 go run ./cmd/mapquant-build [--levels DIR] [--title slug] [--out FILE]
```

- Output: `data/titles/{slug}/reference/map_quant_bounds.json` — per-map world-bounds used to
  turn the film's quantized coordinates into world coordinates.
- Prereq: game installed (unless `--levels` points elsewhere) + cgo. The display-name → module
  link is a hardcoded table in the tool: a map missing from it is absent from the catalog by
  design (refuses to publish a guessed coordinate).
- Replay when: a new map's module link is established, or the game changes its modules/BSP.

#### film-profiles-build

```bash
go run ./cmd/film-profiles-build [--title slug] [--check] [--out FILE] [--bounds FILE]
```

- Output: `data/titles/{slug}/reference/film_profiles.json` — the film profiles catalogue
  (what the repository knows about a film's grammar, indexed by the three keys the film
  *writes*). The tool produces the `derived` block **only** — the fingerprint of
  `map_quant_bounds.json`, so the profile says which game-file derivation it is tied to. The
  entered blocks — `entries` and `registryFingerprints` (one ECS registry fingerprint per
  written key: the build, or the major version for films with no identification section) — are
  written by hand, with provenance, and are copied through untouched.
- Prereq: no game install, no network, no cgo. `--check` writes nothing and exits 1 if the
  committed file is not the one the tool would produce. From a worktree, export
  `LEVELUP_REPO_ROOT=<the worktree>` or pass `--out`/`--bounds` (`db_profiles.json` is
  gitignored and only exists in the main checkout).
- Replay when: after `mapquant-build` (a game update, a new map), or after adding a profile
  entry. Procedure for adding a build: `docs/RUNBOOK_FILM_PROFILES.md`.
- Gate with the game installed:
  `CGO_ENABLED=1 go test -tags=gamefiles ./cmd/film-profiles-build/ -count=1` — replays the
  whole chain (bounds regenerated from the `.module` files, then committed catalogue byte-for-byte
  equal to what the chain produces). Skips where Halo Infinite is not installed.

#### mapcallouts-build

```bash
CGO_ENABLED=1 go run ./cmd/mapcallouts-build                          # native pass only
CGO_ENABLED=1 go run ./cmd/mapcallouts-build --forge-only --forge-fetch  # Forge pass only
CGO_ENABLED=1 go run ./cmd/mapcallouts-build --lexique --forge-only      # + string lexicon
```

- Output: `data/titles/{slug}/reference/map_callouts.json` (native + Forge callout zones) ;
  `--lexique` also writes `callouts_lexique.csv` next to it. Reads the versioned
  `callouts_i18n.csv` (816 labels) as an input.
- Prereq: game installed for the native pass and for `--lexique` ; cgo always (to build) ;
  network only with `--forge-fetch` (anonymous UGC blob fetch, no token). A loss guard blocks
  writing a map that would lose vertices vs. the committed file (`--accepte-perte` overrides).
- Replay when: game update (native pass, or `--lexique`, which "only replays on a game
  update" per its own header) ; a reviewed Forge map is to be promoted into the committed
  catalogue (`--forge-fetch`). A NEW Forge map no longer needs it: the sync and
  `levelup backfill-map-callouts` store its callouts in the generated catalogue.

#### mapfond-build

Six gestures, and only these (every option belongs to one of them; `go run ./cmd/mapfond-build -h`
lists them grouped):

1. **Cook maps** — the background image and the sidecar of each selected map.
2. **Redo the plan without recooking** (`--plan-seul`) — the wall plan and the plan image of sidecars already
   published.
3. **Add the relief without recooking** (`--relief-seul`) — the relief image and data of backgrounds already
   published, and two sidecar fields. Excludes `--plan-seul`.
4. **Add the player spawn points without recooking** (`--apparitions-seul`, native maps with `--variantes-natives`) —
   the `spawns` field of sidecars already published. Excludes `--plan-seul` and `--relief-seul`.
5. **Produce the before / after table** (`--rapport-tsv`, with `--avant-dir`) — one TSV line per map processed, next to
   a cooking or to one of the three "only" gestures.
6. **Add the published "Satellite" images** (`--vue3d-seul`, with `--vue3d-depuis`) — the top-down 3D images and the
   sidecar field `vue3d`. Excludes the other three "only" gestures.

Common to gestures 1 to 4 (selection and output; gesture 6 takes only `--maps`, `--title` and `--out-dir`): `--maps` (native map: its installed folder, e.g. `ridgeline`;
Forge map: its `map_id`; empty = every catalogue map installed locally), `--title slug`, `--out-dir DIR` (default
`PathResolver.MapBackgroundDir`), `--natives=false`, `--forge=false`, `--avis FILE[,FILE...]` (the user's verdict, map
by map, on the background / navigation-mesh crossing: the first file gives the rule, the next ones `ignorer` /
`reprendre`). Cooking only: `--style` (default `jeu`), `--mpp` (metres per pixel, default 0.0920). A combination that a
gesture would silently ignore is refused before anything is read: `--style` or `--mpp` with `--plan-seul` or
`--relief-seul` or `--apparitions-seul`, two of the three "only" gestures together, `--avant-dir` without `--rapport-tsv`,
`--natives=false --forge=false`.

##### 1. Cook maps

```bash
CGO_ENABLED=1 go run ./cmd/mapfond-build --maps "ridgeline,catalyst"
CGO_ENABLED=1 go run ./cmd/mapfond-build --natives=false          # every Forge map
```

- Output: `data/titles/{slug}/reference/map_backgrounds/{key}.png` (the background), `{key}.plan.png` (the plan image,
  only when the map has a mesh) and `{key}.json` (the sidecar). Then run `go run ./cmd/mapfond-webp -convertir`: it
  converts the images to WebP and rewrites each sidecar through `internal/mapfondsidecar`, which keeps the `plan` (the
  film decoder's `replay.MapBackground` does not know it). 339 published files today: 114 sidecars, 114 backgrounds and
  111 plan images (ADR 0048).
- Relief: a complete cooking also redoes the relief in the same gesture (see gesture 3), so that it never outlives its
  background; if the relief cannot be computed, the sidecar is published without `reliefImage` and `reliefData` and the
  stale relief files are removed.
- Navigation mesh: a native map is cooked with the mesh of its `any` module (`himap.ChargeMaillageNatifGeometriePartagee`,
  which reads the module's own mesh first and, for a map whose geometry lives in a shared module such as Live Fire's
  `moduleGeometrie`, the mesh of the arena in the homonymous `any/globals` module): the matter
  outside the mesh, dilated by 0.5 m (`himap.MargeNavmesh`), is erased, and the sidecar publishes a `plan` (the boundary
  edges of the mesh, in world metres, to the millimetre) and its `planImage`. A map without a mesh (the
  Academy tutorial, a Forge map whose `navmesh.blob` is absent from the repository) is cooked as before, carries a named
  degradation in `degradations` and no `plan`. Per-map levers in `map_fond_reglages.json` (each entry carries its
  `raison` and `gateLe`; a field the tool does not know is refused): `rogneAuNavmesh` (native map: on by default,
  `false` keeps the mesh as the reference surface without clipping; Forge map: off by default), `margeNavmesh`,
  `toleranceNavmesh`, `maillageNiveauHaut`, `navmeshMode`; `sansNavmesh: true` (native maps) cooks without the mesh
  but still publishes its `plan`. A Forge map also takes `navmeshReference`.
- Prereq: game installed — **always**, no flag bypasses it, even a Forge-only run; cgo/GPLv3 chain
  (`halo-infinite-map-images/himap` → `halo-infinite-files-reader/himodule` → `halo-infinite-files-reader/ooz`, never
  linked into `cmd/server`); requires `map_objectives.json` already built (hard dependency, fails without it); a Forge
  map also needs its `.mvar` variant and, for a plan, its `navmesh.blob` under `.ai/re_dump/` (`mapnav-fetch`); uses
  `map_quant_bounds.json` / `map_callouts.json` / `map_positions_jouees.json` / `map_fond_reglages.json` when present,
  degrades with a warning otherwise.
- Replay when: a new native or Forge map needs its background cooked, or a per-map lever changes.

##### 2. Redo the plan without recooking

```bash
CGO_ENABLED=1 go run ./cmd/mapfond-build --plan-seul --maps "ridgeline"
CGO_ENABLED=1 go run ./cmd/mapfond-build --plan-seul --forge=false     # every native map
```

- Cooks nothing: for each selected map whose mesh is readable (a native module that carries one, a Forge map whose
  `navmesh.blob` is in the repository) and whose sidecar is published in `--out-dir`, it rewrites the `plan` AND the
  plan image (`{key}.plan.png`), and leaves the background image, the calibration, the statistics, the degradations and
  `generatedAt` as they were. A map without a mesh or without a sidecar is left untouched. It is how a map whose `.mvar`
  variant is not at hand gets its plan.
- Run `go run ./cmd/mapfond-webp -convertir` afterwards, as after a cooking.

##### 3. Add the relief without recooking

```bash
CGO_ENABLED=1 go run ./cmd/mapfond-build --relief-seul --maps "sgh_blueprint"
CGO_ENABLED=1 go run ./cmd/mapfond-build --relief-seul --maps "sgh_blueprint" --out-dir /tmp/relief   # sidecars to complete
```

- For each selected map whose sidecar and background are published in `--out-dir`: the map is cooked in memory (same
  levers as a cooking, except the scale: the pixel size of the published sidecar, whatever the default, a lever or
  `--mpp` would pick), the relief is projected into the calibration of the **published** sidecar (a recooking can come
  out smaller or shifted: Recharge recooks 35 rows shorter), and the tool writes `{key}.relief.png` (height of the top
  per pixel: `q = R + 256 G` in steps of 1/256 game unit, flags in `B`, `A` is 0 or 255), `{key}.relief.json.gz`
  (gzip-compressed JSON, because a `.json` would be read as a sidecar: calibration, height range, floors, mesh floors, vector lines) and the sidecar fields `reliefImage` and `reliefData`,
  through `internal/mapfondsidecar` only. The background image, the plan image, the wall plan, the calibration and every
  other sidecar field stay identical to the byte. A map without a sidecar or background is left untouched and is not
  cooked.
- A map without a mesh gets a degraded relief (`sans-maillage` in the data). The guard stays: a cooking whose scale differs from the
  published frame's fails that map by name (`echelle du fond publie differente de la cuisson, recuire le fond`) and
  writes nothing.
- One journal line per map (`relief ecrit`): bytes written, share of the relief taken from the mesh (`part_maillage`),
  background pixels without a height (`fond_sans_hauteur` over `fond_matiere`), storeys, degradations, duration.
- Run `go run ./cmd/mapfond-webp -convertir` afterwards: it converts `{key}.relief.png` too.

##### 4. Add the player spawn points without recooking

```bash
CGO_ENABLED=1 go run ./cmd/mapfond-build --apparitions-seul --maps "<map_id>" --out-dir /tmp/spawns   # sidecars to complete
# native maps: fetch the variants of their assets first (anonymous call), then point the gesture at them
go run ./cmd/mapnav-fetch -fichier map.mvar -depuis-fichier ids.txt -out-dir /tmp/variantes-natives     # <map_id>.mvar
CGO_ENABLED=1 go run ./cmd/mapfond-build --apparitions-seul --forge=false --maps "ctf_bazaar" --variantes-natives /tmp/variantes-natives --out-dir /tmp/spawns
```

- Cooks nothing, needs no background image: for each selected map whose sidecar is published in `--out-dir`, it writes
  the sidecar field `spawns` (the objects of the variant whose type, `Object.Flags`, is 7, as `{x, y, z, h}`: metres in
  the world frame, with no projection, `h` the heading of the forward axis in degrees in [0, 360[) through
  `internal/mapfondsidecar`, and leaves every other field identical to the byte. A complete cooking writes the same
  field. A Forge map reads its `.mvar` variant of the variants depot; a native map reads the variants of its catalog
  assets in `--variantes-natives` (`<map_id>.mvar`: the depot files of native maps are empty, 0 bytes). Several variants
  of one native map (ranked, unranked, mode variants): the variant with the most mode-tagged closers is the base (the
  one of the per-mode plan), completed by the points of the other variants that are not within 2 m of a point already
  kept (rule measured on the replays, ADR 0048). A map without a sidecar, or whose assets publish no variant, is left
  untouched and the log names each asset and its reason (7 of the 35 native assets publish no `map.mvar`, so the
  map `btb_engine` has no point); `forest` is refused (its points were measured wrong). A variant without a spawn
  point removes the field.
- Credit: the type and the axis are read as libfilmshell (Den Delimarsky, OpenSpartan, MIT) does (ADR 0048).
- Run `go run ./cmd/mapfond-webp -convertir` afterwards only if images were cooked; this gesture changes no image.

##### 5. Produce the before / after table

```bash
CGO_ENABLED=1 go run ./cmd/mapfond-build --maps "ridgeline" --out-dir /tmp/apres \
  --rapport-tsv /tmp/rapport.tsv --avant-dir data/titles/halo_infinite/reference/map_backgrounds
```

- Writes one line per map processed (action, rounding mode and margin, retained components, share of matter clipped,
  anchors on the ground before / after, edges of the plan, maps to review). `--avant-dir` holds the sidecars from before
  the run; without it the "before" columns stay empty. Works with a cooking, with `--plan-seul`, with `--relief-seul` and with `--apparitions-seul`.

##### 6. Add the published "Satellite" (top-down 3D) images

```bash
CGO_ENABLED=1 go run ./cmd/mapfond-build --vue3d-seul --vue3d-depuis "<folder of the machine>"
CGO_ENABLED=1 go run ./cmd/mapfond-build --vue3d-seul --vue3d-depuis "<folder>" --maps "<key>"
```

- Cooks nothing and reads no game file. The folder holds, per map, an image rendered by the 3D scene and a
  `<key>.calage.json` that copies the calibration of the background it was rendered to (the files the desktop app keeps
  in `<Data>/titles/{slug}/map_vue3d/`, or those of the maintainer's rendering tool). Each image is added to `--out-dir`
  as `{key}.vue3d.webp`, and the sidecar gets the field `vue3d` (`image`, `calibration`) through `internal/mapfondsidecar`.
- An image enters only if its background is published, it is a WebP, its calibration copy equals the sidecar's and it
  decodes at the calibration's size. The report lists the keys added and those set aside with the reason, and counts the
  keys already identical (for instance an image still in PNG, or a calibration that no longer matches). The source folder is
  never modified. An image whose calibration differs from the published one counts as absent for the server too.
- The images arrive already cut (the maintainer's rendering tool cuts them): only the silhouette of the default background
  (the alpha of the plan image, else of the rendered image), widened by 1 metre, may be opaque. The gesture checks it and
  adds the bytes as they are. It refuses an image that is not cut (an opaque pixel, alpha above 127, outside the widened
  silhouette) and an empty one (silhouette covered under 5 %), and a background without a readable silhouette (missing,
  unreadable, or without alpha).
- Excludes the three other "only" gestures. Takes `--maps`, `--title` and `--out-dir`; the options about cooking, the
  game and the report (`--natives`, `--forge`, `--avis`, `--rapport-tsv`, `--avant-dir`) are refused.
- A later complete cooking keeps the field while the calibration is unchanged and removes it (with the image) when it
  changes (the log says so): the images are then made again and added again. The cooking reads the previous sidecar in
  `--out-dir` only: a cooking into another folder (a preview later copied over the published one) writes sidecars
  without the field. After such a copy, run `--vue3d-seul` again.

#### mapfond-webp

```bash
go run ./cmd/mapfond-webp -verifier [-echantillon N] [-dir DIR] [-title slug]    # measures, writes nothing
go run ./cmd/mapfond-webp -convertir [-echantillon N] [-dir DIR] [-title slug]   # writes
```

- `-convertir` turns every PNG of the backgrounds folder into lossless WebP (VP8L) and removes the PNG: the
  background `{key}.png`, the plan image `{key}.plan.png` and the relief image `{key}.relief.png`. Each file is
  checked first, and refused if the round trip is not identical to the bit; the relief image, whose pixels carry a height
  (`R`, `G`), flags (`B`) and an alpha of 0 or 255, must come back identical on its four channels. The sidecar
  `{key}.json` is rewritten through `internal/mapfondsidecar` with the field that names the converted image (`image`,
  `planImage` or `reliefImage`) and nothing else.
- Run it after `mapfond-build` (cooking, `--plan-seul` or `--relief-seul`) on the same `--out-dir`.

#### mapobj-build

```bash
go run ./cmd/mapobj-build --player <Gamertag> --map-id <uuid> [--map-id <uuid>...]
go run ./cmd/mapobj-build --player <Gamertag> --all                    # whole match_registry
go run ./cmd/mapobj-build --from-file <path.mvar> --map-id <uuid>      # offline
go run ./cmd/mapobj-build --refresh-from <dir of .mvar>                # offline, whole catalog
```

- Output: `data/titles/{slug}/reference/map_objectives.json`, written atomically
  (temp file + rename). `map_objects.csv` and `forge_object_types.csv`
  (`data/titles/{slug}/reference/map_geometry/`) are **not** produced by this or any other
  tool — verified zero producer in `cmd/`; they were imported manually and have no replay
  command.
- Prereq: game install **not** required ; network required unless `--from-file`/
  `--refresh-from` (Xbox Live/Halo auth per ADR 0023 — never re-capture a token) ; `--all`
  additionally opens `shared_matches_v2.duckdb` read-only ; cgo needed to build (DuckDB driver).
- Replay when: a new map is played in matchmaking (one `--map-id`) ; `--all` to resync the
  whole registry ; `--refresh-from` after a local `.mvar` dump, fully offline.

#### mapopads-build

```bash
go run ./cmd/mapopads-build --from <dir of .mvar> [--title slug] [--dry-run]
go run ./cmd/mapopads-build --from <dir> --refresh-drifted   # re-validate against fresh .mvar
```

- Output: `data/titles/{slug}/reference/map_weapon_pads.json` (weapon/power-up spawn pads),
  written atomically via the same `mapcatalog.WriteAtomic` helper used by the sync runtime's
  own Forge catch-up path into this file (`.ai/archive/V7.5/v2/PLAN_V2_REJEU_FILM_2026-09-05.md` item A.3 —
  tracked separately, not part of this chain).
- Prereq: no game install, no network, no cgo ; requires `map_objectives.json` (map_id →
  filename link) and a local dump of `.mvar` files (`--from`).
- Replay when: `--refresh-drifted` — a UGC map's `.mvar` no longer matches the committed
  catalog (measured drift; this is the normal re-validation path since the 2026-09-01 decision).

#### mapstruct-build

```bash
CGO_ENABLED=1 go run ./cmd/mapstruct-build [--levels DIR] [--maps "Cliffhanger,Streets"] \
  [--title slug] [--out-dir DIR]
```

- Output: `data/titles/{slug}/reference/map_structure/{module}.json` (2 files today — the
  default `--maps` list covers only the two maps with 100% measured coverage, not "all").
- Prereq: game installed (deploy variant `pc`, not `ds`) unless `--levels` ; cgo ; requires
  `map_quant_bounds.json` (module ↔ display-name link).
- Replay when: another map's mesh-instance decoding reaches full coverage. **Caveat**: the
  artifact's `structure` field is under a deferred-removal decision
  (`.ai/REGISTRE_REPORTS.md`) — still read by two web files — check that entry before
  assuming this tool is safe to drop.

#### mappos-build

```bash
go run ./cmd/mappos-build --cle <mapId> [--carte NAME] [--title slug] [--pas M] \
  [--min-matchs N] [--min-occurrences N] <replay.json>...
```

- Output: `data/titles/{slug}/reference/map_positions_jouees.json` (merges into the existing
  catalog, one map key at a time).
- Prereq: no game install, no cgo — pure post-processing over already-decoded replay
  artifacts (`data/cache/replays/{title}/{matchId}.json.gz` or `.json`), passed as positional arguments.
- Replay when: more or newer matches should refine a map's played-positions mask.

#### mapnav-fetch

```bash
go run ./cmd/mapnav-fetch -toutes [-out-dir DIR] [-rate-ms N] [-refaire]
go run ./cmd/mapnav-fetch -map-id <uuid> [-map-id <uuid>...] [-dry-run]
go run ./cmd/mapnav-fetch -fichier map.mvar -nom-cuisson -out-dir .ai/re_dump/mapvar -map-id <uuid> [...]
```

- Output: `<out-dir, default .ai/re_dump/navmesh>/<mapID>.blob` — **not itself a versioned
  asset**: `.ai/re_dump/` is gitignored. It's the local working cache that `mapfond-build`'s
  Forge pass reads (`cuisson.go`) ; listed here because it feeds a versioned chain.
- Prereq: **not** the game install — an anonymous HTTP fetch from halowaypoint.com's public
  UGC pages (two requests, no auth) ; resumable (skips existing blobs) and rate-limited.
- Replay when: a new Forge map needs its navmesh before `mapfond-build` can cook its
  background ; `-refaire` forces a re-fetch.
- Variant (`.mvar`): `-fichier map.mvar` fetches the map variant through the same anonymous path ;
  `-suffixe` sets the extension written ; `-nom-cuisson` writes it under the exact name the baking
  reads (`FichierMvar` of `himap.CartesForge`, e.g. `absolution_map.mvar`) instead of `<mapID><ext>`,
  and counts a map missing from that catalog as a failure without any request. Use with
  `-out-dir .ai/re_dump/mapvar` (`himap.DepotVariantesCarte`). `-v` logs the resolved storage prefix
  (it carries the published version id).

#### vehicle-sprite

Multi-subcommand CLI (`inventaire`/`render`/`variantes`/`diag`/`assemble`/`compose2d`), not a
single fixed invocation. Verified fragment of the recipe behind the current set (covers 13 of
the 18 vehicles ; later passes added the rest — check `.ai/archive/V7.5/film_re/*.md` for the current
state before re-running):

```bash
go build -o v4tool.exe ./cmd/vehicle-sprite
v4tool.exe render -variant=any -cote=256 -out=<dir> \
  -modules="pc:globals-rtx-new.module,globals-rtx-new.module,common-rtx-new.module,multiplayer-rtx-new.module" \
  -curate="0x00002705:warthog,0x000025aa:mongoose,0x0000d3db:scorpion,0xb65b3b4a:wasp"
```

- Output: `static/vehicles-assets/halo_infinite/replay/` — 38 files (18 sprites + 18 `*_outline.png` + `index.json` +
  `files_list.txt`), consumed by `useReplayVehicles.ts`. None of it goes through
  `PathResolver` — paths are plain `-out`/`-curate` flags.
- Prereq: game installed, cgo/GPLv3 (never linked into `cmd/server`) ; no network.
- Replay when: a new pilotable vehicle ships. Full recipe: `.ai/archive/V7.5/film_re/V4_RAPPORT_SPRITES_2026-08-31.md`
  §9 and later notes in the same directory.

#### weapon-sounds (mode `livrer`, final step of a larger recipe)

```bash
go run ./cmd/weapon-sounds -mode livrer -donnees <chantier>/_donnees [-sons <chantier>] [-depot <repo>]
```

- Output: `static/sounds/halo_infinite/hinf_*.ogg` (26 files, Opus 96 kbit/s in Ogg, encoded at delivery by
  the same code as `sounds-encode`; mixing and truncation stay in PCM) +
  `apps/web/src/features/match-replay/weaponSoundVariations.ts`.
- Prereq: the recipe's earlier, still-external steps (extraction, banks analysis, human vote)
  must already have produced `_donnees/*.json` and the per-weapon source/rendered `.wav`
  tree. No game install is needed for this final step (the mode opens no game module), but
  cgo IS required to BUILD the binary: `cmd/weapon-sounds` imports `halo-infinite-map-images/himap` ->
  `halo-infinite-files-reader/himodule` -> `halo-infinite-files-reader/ooz` (Kraken decompression) for its other modes.
- Replay when: a weapon vote is finalized, or the full recipe is redone (game update, new
  weapon). Full recipe: `.ai/archive/V7.5/RECETTE_SONS_ARMES.md`.

#### chatter-build (the Spartans' spoken lines: table, texts, voices)

```bash
CGO_ENABLED=1 go run ./cmd/chatter-build rejeux  -rejeux <replay documents> -travail <work dir>
CGO_ENABLED=1 go run -tags=gamefiles ./cmd/chatter-build textes  -travail <work dir>
CGO_ENABLED=1 go run -tags=gamefiles ./cmd/chatter-build banques -travail <work dir>
CGO_ENABLED=1 go run ./cmd/chatter-build choix   -travail <work dir>
CGO_ENABLED=1 go run -tags=gamefiles ./cmd/chatter-build medias  -travail <work dir>
CGO_ENABLED=1 go run ./cmd/chatter-build voix    -src <work>/wem/fr -out <work>/wav/fr -vgmstream <vgmstream-cli>
go run ./cmd/sounds-encode -src <work>/wav/fr -dst <work>/ogg/fr -check
CGO_ENABLED=1 go run ./cmd/chatter-build livrer  -travail <work dir> -voix fr=<work>/ogg/fr[,en=<work>/ogg/en]
```

- Builds `static/sounds/halo_infinite/repliques/repliques.json` (sound id -> text in every language of
  `config/locales.toml`, voices available) and the voices `repliques/<language>/<sound>.ogg` (Opus, same format as
  the other replay sounds). One variant per sound: text and voice come from the same variant (the film does not say
  which one played). Only spoken lines are kept (a text in each required language); cries have none.
- The steps marked `gamefiles` read the installed game (modules of tags and banks, voice packs) and stop with a clear
  message when built without the tag. Steps are separate processes because the banks module weighs 7 GB. The decoder
  is `vgmstream-cli` (the one of the weapon sounds); the Opus encoding is `sounds-encode`.
- The list of sounds comes from the stored replay documents (`chatter[].sound`), not from the whole game (1,950
  voice sounds, 73 MB). A sound of a build the parc has not played is absent until the step is replayed.
- English voices are not installed (welcome screen only): `medias` says how many are missing. When a contributor
  sends the English voice packs, put them in the game's `Sound/win/English(US)` folder and replay `banques`, `choix`,
  `medias`, `voix`, `sounds-encode` and `livrer` (with `-voix fr=...,en=...`): the table then announces the English
  voice and the client plays it. Bare media named `<media id>.wem` go in `<work>/wem/en`; replay from `voix`.
- Credit: method and text table by Den (libfilmshell, MIT), in `docs/ACKNOWLEDGMENTS.md`.

#### sounds-encode (replay sounds, WAV -> Opus)

```bash
go run ./cmd/sounds-encode [-src static/sounds] [-dst <src>] [-check] [-remove-sources]
```

- Converts every `.wav` under `-src` to Opus 96 kbit/s in an Ogg container (`.ogg`, same tree; channel count kept).
  ffmpeg and ffprobe are required (resolved by `internal/media`: `LEVELUP_FFMPEG_DIR`, then the executable's
  folder, then PATH). Idempotent: an `.ogg` at least as recent as its `.wav` is skipped. Reproducible output.
- `-check` verifies, for every sound (up-to-date ones included), that the `.ogg` decodes to exactly the number of
  samples of the `.wav`; `-remove-sources` deletes each `.wav` whose `.ogg` is in place (and checked with `-check`).
  Exit code 1 if any sound failed (each failure is logged).
- Use when: a sound is dropped by hand (vehicles, end of match...). The tree never keeps a `.wav`
  (`replaySoundAssets.guard.test.ts`): run `-check -remove-sources`.

### Media

```bash
go run ./cmd/levelup index-media --gamertag X [--force-rescan] [--buffer-min N]
go run ./cmd/levelup media-capture-times --dry-run [--title slug] [--db PATH]
go run ./cmd/levelup media-capture-times [--title slug] [--db PATH]
```

The capture time read for a media (file name, else file date) is the START or the END of the
capture depending on its source (table `captureTimeSources`, `internal/ops/media_capture_source.go`):
an OBS "Replay", a Game Bar or Xbox console "record that", a ShadowPlay Instant Replay and a
file date are END times; an OBS or ShadowPlay manual recording name is a START time. Media
indexed before this rule are recalculated by the server itself at each indexing (upload,
post-sync scan, Settings "Scan" button). `media-capture-times` simulates that recalculation
(`--dry-run`: counts per source, on a COPY of `shared_social.duckdb` while the server runs) or
writes it with the server stopped. Idempotent.

### Diagnostics & ops

```bash
go run ./cmd/levelup healthcheck [--verbose]
go run ./cmd/levelup diagnose --db PATH [--verbose]
go run ./cmd/levelup check-env
go run ./cmd/levelup gate-check [--gamertag X] [--json]
go run ./cmd/levelup compare-db --go-db PATH --python-db PATH [--json]
go run ./cmd/diag_q DB_PATH "SQL"                       # read-only SQL, TSV output; run it on a COPY of a database the server holds
go run ./cmd/diag-precision-film -replays DIR -shared COPY.duckdb -out DIR   # film vs API shot accuracy per player and per weapon (TSV + summary); read-only, run the DuckDB on a COPY
go run ./cmd/admin create-admin --username U --password P   # emergency account tool, no web API needed
go run ./cmd/admin reset-password --username U --password P
go run ./cmd/admin list-users
```

### Prestige — coach grammar tuning analyzer

Read-only analyzer (never opens DBs RW). Produces **recommendations** to adjust the
coach synthesis grammar (`config/coach_advisor/synthesis_grammar.toml`) from Prestige
telemetry (completion rate per grammar metric). Application stays **manual**: a human
reads the report and edits the TOML — no auto-PR, no runtime override.

```bash
# All players of a title (default halo_infinite), text report:
go run ./cmd/prestige-tuning-analyze
# Single player, JSON output:
go run ./cmd/prestige-tuning-analyze --player JGtm --format json
# Custom thresholds (rule: completion < min-completion over >= min-sample accepted coach challenges):
go run ./cmd/prestige-tuning-analyze --min-completion 0.30 --min-sample 50 --source coach
# flags: --format text|json  --player SLUG|GAMERTAG  --title SLUG
#        --min-completion 0..1  --min-sample N  --source coach|user|pilot_mode  --grammar PATH
#        --tracking-period 30d|90d|12m   adds the follow-up of the coach proposals (funnel, one row per
#        measure, share set aside by the reach rule) to the report; same count as the admin route
#        `GET /admin/monitoring/coach-tracking`; empty = no follow-up; any other value is refused
```

Below `--min-sample`: "insufficient data" (no recommendation on noise). A telemetry
metric absent from the grammar is flagged as an orphan (naming drift / legacy challenge).

### Maintenance (server stopped for ART/alias rebuilds)

```bash
go run ./cmd/levelup rebuild-pme-art --all | --gamertag X   # rebuild player_match_enrichment ART index
go run ./cmd/levelup consolidate-aliases                    # merge xbox_aliases into shared.xuid_aliases
go run ./cmd/levelup recompute-friends [--dry-run]          # recompute is_with_friends, each player with THEIR own friends list
go run ./cmd/levelup replay-events --gamertag X             # re-parse highlight events
go run ./cmd/levelup reset-bitmasks                         # reset skill/participants/PVE backfill bits
go run ./cmd/levelup engagement-coefs [--with-scores]      # recompute engagement coefficients
```

#### Compacting superseded decode passes (`compact-passes`)

Every re-decode of a film APPENDS a full pass to the film tables of the shared match DB
(`match_kill_events`, `match_lives`, `match_death_context`, `match_death_mates`, `kill_openings`, `kill_positions`,
`match_weapon_shots`, `match_player_positions`, the usage summary, pad tiers, flag grabs,
Assault stats — INSERT-only, ADR 0019 / 0026). The `_latest` views serve only the last pass, but
every read that evaluates them walks all passes: on the local DB of 2026-09-26, 90 % of those
rows were dead passes. `compact-passes` rebuilds each table with only the rows its view keeps —
never a `DELETE` (DuckDB ART #23645): a transactional swap that checks, before COMMIT, the row
count, the table DDL and indexes, and that the view returns exactly the same result. Sequences
are untouched (no `id` is ever reused). Idempotent: a second run reports `deja-compacte`.

When: **automatically every night in production** when a table is above the threshold (below),
and by hand to compact right away, typically after a re-decode campaign (re-bake,
`backfill-killsource`). Never at boot, after a sync, or inside the server process. **Server
stopped**: the command refuses a DB another process holds.

**Nightly automatic compaction (VPS).** The server's data health check (at boot, then every 24 h)
measures, for every registry table and every title, raw rows / kept rows (a compacted table is 1)
and writes it to `data/global/admin_state/passes_par_match.txt` (also in expvar:
`levelup.compaction.passes_par_match`, `levelup.compaction.tables_au_dessus_du_seuil`). At 03:30 UTC
the systemd timer `levelup-compact-passes.timer` runs `scripts/compact-passes-nuit.sh`: if no table
of any title is above 1.5 (`migration.SeuilPassesParMatch`) it exits without touching anything;
otherwise it checks free disk space, stops `levelup`, runs
`levelup compact-passes --backup-dir /app/data/compaction-backups`, starts `levelup` again (even if
the compaction fails, up to 3 attempts) and waits for `/health`. Log: `data/logs/compact-passes-nuit.log`. Backups
older than 24 h in `data/compaction-backups/` are deleted only after a successful run. Installing
the units (once, as root): `scripts/systemd/README.md`; decision and measurements: ADR 0026,
amendment "Automatic compaction".

```bash
go run ./cmd/levelup compact-passes --dry-run                # read-only: raw / _latest / gain per table
go run ./cmd/levelup compact-passes                          # backup, then compaction, every title
go run ./cmd/levelup compact-passes --title halo_5           # one title
go run ./cmd/levelup compact-passes --rewrite-file           # + rewrite the file to give the space back
go run ./cmd/levelup compact-passes --backup-dir D:\backups  # where the backups go (default: next to the DB)
```

- **Backup (mandatory)**: a byte-for-byte copy of the DB file, taken after a `CHECKPOINT` with
  the file closed, printed as `sauvegarde : <path>` (`<name>.<slug>.avant-compaction-<UTC>.duckdb`).
  Restore = put that file back in place, server stopped. The Parquet backup tooling (`backup`)
  is not used: it drops sequences, views and indexes.
- **`--rewrite-file`**: DuckDB reuses freed blocks but never shrinks a file. The option copies
  the DB into a new file (`COPY FROM DATABASE`), re-reads BOTH files alone and swaps them only if
  the catalog (tables, views, indexes, sequences with their next value, macros, types), every
  table's row count and every compacted view's fingerprint are identical. The command holds the
  DuckDB lock of the DB from start to finish (no other process can open it meanwhile): one
  connection runs the `CHECKPOINT`, the copy into the new file and the backup of the old one
  (`<name>.<slug>.avant-reecriture-<UTC>.duckdb`, written by `COPY FROM DATABASE` into `--backup-dir`,
  any volume — the bytes of a file DuckDB holds cannot be read on Windows), and both copies are
  checked under that lock. Then ONE rename puts the new file in place — the DB path always holds a
  complete database, whatever the moment the command stops. On Linux the rename happens while the
  connection is still open; on Windows, which refuses to replace a held file, the connection is
  closed and the rename follows at once: a process that opened the DB in between still holds it,
  the rename fails and the command refuses, DB untouched. The only theoretical loss is a process
  that would open, write, checkpoint and close ENTIRELY within those few microseconds. A `.wal`
  left at launch by a process killed before its checkpoint is replayed by the command's first
  opening (normal DuckDB recovery, nothing lost) and is in the backup and the compaction; the
  rewrite step itself refuses a non-empty `.wal` that would appear between the compaction and
  the rewrite. Backups carry the title slug (`<name>.<slug>.avant-…`) and an existing file is
  never overwritten nor removed. On any error the temporary file and the backup are removed. Measured on a
  copy: 1 264 MiB -> 351 MiB.
- Delete the backups by hand once the app has been checked.

#### Repairing doubled highlight events (`repair-highlight-phantoms`)

Before `grammar-2026-10-16`, the highlight-events reader could decode one 60-byte block TWICE under
two XUIDs (a false XUID pattern inside a player's record, thousands of bits before the real one).
Both rows sit in `highlight_events` (86 matches on the 2026-10-15 local copy, one player touched),
pair up wrongly in `killer_victim_pairs` ("X kills X") and reach the served deaths. Since the fix,
no new row is doubled; the existing ones are repaired by this exact sequence (**server stopped**,
announce before running on production):

```bash
cd apps/go-api
go run ./cmd/levelup repair-highlight-phantoms --dry-run     # read-only: phantom rows and matches touched
go run ./cmd/levelup repair-highlight-phantoms               # backup, purge, recompute every pair that differs
go run ./cmd/levelup backfill-killsource --credit-only      # rebuild the credit base (names from the directory)
go run ./cmd/levelup backfill-killsource                    # then the film pass over it
go run ./cmd/levelup compact-passes                          # optional: drop the superseded passes
```

- A phantom row is a `highlight_events` row whose XUID is NOT a participant of the match and whose
  twin (same match, type, instant, type hint, raw JSON) is carried by a participant. A match without
  loaded participants yields none: nothing is removed when in doubt.
- `highlight_events` carries ART indexes (ADR 0019): no `DELETE`. The table is rebuilt next to
  itself without the phantom rows and swapped in one transaction (same core as `compact-passes`,
  ADR 0026); ids and sequence are untouched. The pairs of every match whose stored pairs differ from
  the current pairing (5 ms window, total event order) are recomputed and written by swapping
  `killer_victim_pairs` in one transaction, without `DELETE`. Names come from the reading directory
  (`v_gamertag_lookup`), then the match's existing pairs, never the XUID. An interrupted run resumes
  by itself: the purged matches still carry pairs that differ. The shared migration
  `shared_killer_victim_pairs_drop_legacy_indexes_v1` drops the three ART indexes old databases
  carry on `killer_victim_pairs` (`idx_kv_match`, `idx_kv_killer`, `idx_kv_victim`).
- **Backup (mandatory)**: byte-for-byte copy before any write
  (`<name>.<slug>.avant-fantomes-<UTC>.duckdb`), restore = put it back in place, server stopped.
- **Idempotent**: with no phantom row left, a second run writes nothing.
- The merge also refuses, since `killsource-2026-10-16`, to add a second death at an instant the
  API's kill-feed counts only once, and checks every player's served deaths against the official
  `match_participants.deaths` (counter `killsource_fusion_joueurs_au_dela_officiel_residuel`, WARN
  log with `match_id`, player, official, served). The check never removes a line: dropping one to
  fit the count would be choosing, without proof, which death is wrong. The phantom deaths of the other cases (e.g. a player served 10 times for 7
  official deaths) are outside the 86 matches: they disappear when `backfill-killsource` (no
  `--match`, every film stale under the new `killsource` revision) re-merges them, to be announced
  and run as a campaign.

#### Deaths served twice: pairing, bot seats, kill sheets, API death events

Since `killsource-2026-10-16`, four causes of a death served twice are closed:

- **Credit pairing** (`analysis.ComputeKillerVictimPairs`): kills and deaths are paired by increasing
  gap (the exact instant first), one kill and one death at most once each, never a player with
  himself. The old greedy pairing in kill order let a kill on a bot (no death in the API's
  kill-feed) take a human death 1 to 4 ms later; 34 "X kills X" pairs sat on the 2026-10-15 copy.
  The window is `analysis.KillDeathPairToleranceMS` (5 ms), the only one in the repository
  (ratchet `archlint/kill_death_tolerance_test.go`).
- **Bot seat taken over by a human** (decoder): a bot holds its player index only during its
  `BOT_METADATA` declarations; after the last one, the XUID-pattern reading names its successor.
- **Kill sheet** (decoder): a kill-event goes to the nearest kill of its killer, and to the kill
  whose victim's death is next to it in the feed.
- **Merge** (`persist.MergeCreditAndFilm`): every served human death leans on ONE API `death` event
  (same XUID, within 5 ms), credit deaths first; a film orphan with a human victim and no free event
  is refused and counted (`killsource_fusion_orphelins_sans_mort_api`). The official-deaths check
  compares each player to the larger of his official deaths and his API `death` events: a player who
  left and rejoined has official deaths on part of the match only.

The pairs already stored in `killer_victim_pairs` and the credit base keep the old pairing until
this sequence runs (**server stopped**, announce before running on production; the last two steps
re-decode every stale film, a campaign of several hours):

```bash
cd apps/go-api
go run ./cmd/levelup repair-highlight-phantoms --dry-run   # read-only: phantoms, matches whose pairs differ
go run ./cmd/levelup repair-highlight-phantoms             # backup, phantoms, then those matches' pairs
go run ./cmd/levelup backfill-killsource --credit-only               # credit base of every match, new pairing
go run ./cmd/levelup backfill-killsource                             # film pass over it (every film stale)
go run ./cmd/levelup compact-passes                                  # optional: drop the superseded passes
```

The repair rewrites only the matches whose stored pairs differ from the current pairing (477 of
4 010 on the 2026-10-15 copy) and is idempotent.

### Halo 5 history backfills and past-season ranks (standalone tools, server stopped)

Standalone binaries (`apps/go-api/cmd/<name>`), run from the repository root; they need the CGO
build (gcc) like the server. Each opens the database it writes directly, so the **server must be
stopped** (one writer process per database). The Halo 5 tools read `db_profiles.json` and the
token store (`data/auth/watcher_tokens/`); when the target's refresh token is dead, borrow a
healthy account's token with `LEVELUP_H5_AUTH_AS=<Gamertag>` (Halo 5 history, events and service
records are served for any gamertag to any valid token). The positional gamertag defaults to `JGtm`.

```bash
go run ./apps/go-api/cmd/h5-backfill [Gamertag] [pageSize]                 # pageSize default 25
go run ./apps/go-api/cmd/h5-events-backfill [auth-Gamertag] [maxMatches]   # 0 or omitted = every match
go run ./apps/go-api/cmd/h5-kill-kind-backfill [auth-Gamertag] [maxMatches] [force]
go run ./apps/go-api/cmd/h5-csr-backfill [Gamertag]
go run ./apps/go-api/cmd/h5-roster-refetch [--commit] [--match ID] [--limit N] [--title halo_5] [--resolver]
go run ./apps/go-api/cmd/backfill-csr-history -xuid XUID -player-db PATH [-season CsrSeason12-1] [-dry-run]
```

- `h5-backfill` — full live Halo 5 history of one player (2016 to today), complementing the delta
  sync. Every page is persisted as soon as it is read and known matches are skipped, so running it
  again after an interruption resumes without duplicates (INSERT-only). Prints the row counts of the
  Halo 5 shared database at the end.
- `h5-events-backfill` — re-fetches the per-match events of Halo 5 matches collected before the
  derived surfaces existed and rewrites only those surfaces (weapon accuracy, assist and objective
  highlight events). Idempotent. The auth account is the first argument (or `LEVELUP_H5_AUTH_AS`).
- `h5-kill-kind-backfill` — re-fetches the events and re-derives `weapon_kills` with the kill
  mechanic (`kill_kind`), written as a new generation (INSERT-only, `v_weapon_kills` reads the last
  one). Without `force` only matches whose `kill_kind` is empty are processed; `force` (third
  argument `force`, `1` or `true`, or `LEVELUP_KK_FORCE=1`) re-derives every match, required to pick
  up a newly introduced `kill_kind` value.
- `h5-csr-backfill` — writes the career arena CSR snapshots of one player, per ranked playlist,
  into `player_csr_snapshots` of their Halo 5 player database (the target must be declared in
  `db_profiles.json`).
- `h5-roster-refetch` — Halo 5 matches whose roster is incomplete and cannot be rebuilt offline
  (8v8 BTB, matches with substitutions): re-fetches the match and adds the MISSING participants with
  full stats (INSERT-only, `NOT EXISTS` guard on `(match_id, xuid)`, `match_registry` untouched).
  **Dry run by default**: nothing is written without `--commit`. Identities come from the match's
  local kill feed first; `--resolver` adds the universal resolver as a fallback (off by default).
- `backfill-csr-history` — rank (CSR) snapshots of the PAST seasons of one Halo Infinite player,
  which feed the season menu of the Career page: the sync only writes the current season. Seasons
  come from `csr_season_calendars` of `-metadata-db` (all of them unless `-season` is given); a
  season never played ranked has no real tier and writes nothing. `-dry-run` lists the targeted
  seasons without calling the API or writing. Other flags: `-metadata-db`, `-watcher-tokens-dir`,
  `-title` (default `halo_infinite`), `-gamertag` (logs only), `-env-file` (default `.env.local`),
  `-rate-limit` (requests per minute, default 60). The player's own refresh token must be in the
  token store.

### LUSR calibration (standalone tools, server stopped)

Offline estimates that feed the LUSR v2 rating from the match history of the shared Halo Infinite
database. Run them from the repository root (the default `--db` is the relative path
`data/titles/halo_infinite/warehouse/shared_matches_v2.duckdb`) with the **server stopped**: they
open the database directly. Use `--dry-run` first where it exists.

```bash
go run ./apps/go-api/cmd/lusr_v2_ttt_batch [--dry-run] [--db PATH] [--smooth [--write-smoothed]]
go run ./apps/go-api/cmd/lusr_v2_squad_estimate [--dry-run] [--db PATH] [--weeks 4] [--min-matches 10] [--gain 6.0]
go run ./apps/go-api/cmd/lusr_v2_replay [--db PATH] [--reset] [Gamertag ...]
```

- `lusr_v2_ttt_batch` — empirical hyperparameters per playlist group (draw probability, mean and
  standard deviation of kills and deaths, match count) and the cross-mode coupling matrix, appended
  to `lusr_hyperparams_v2` under a dated source `batch_YYYY_MM_DD`; the shadow runner reads them
  back through the `_latest` views. Idempotent (a rerun appends a row, the view deduplicates).
  `--smooth` also estimates a per-player, per-group tau and writes `ttt_tau_empirical`;
  `--write-smoothed` (with `--smooth`) additionally writes the smoothed terminal mu into
  `player_skill_state_v2`. A first-pass estimate, not the full Through-Time smoothing.
- `lusr_v2_squad_estimate` — squad synergy offset (`player_squad_offset`) of every pair of
  teammates with at least `--min-matches` matches together over the last `--weeks` weeks, per
  playlist group: mean of (actual outcome - win probability predicted by the SOLO ratings), converted
  to mu with `--gain`. A conservative first pass (the current solo ratings already include these
  matches, so the offset is under-estimated). The rating reads the offsets as soon as they
  exist (no switch on the server).
- `lusr_v2_replay` — replays the LUSR v2 over the full history of the named players (default: four
  fixed gamertags, so pass your own) and prints a markdown report on stdout to compare with the
  validated target levels. The replay itself writes the rating state (`player_skill_state_v2`).
  **`--reset` deletes every row of `player_skill_state_v2`**, for all players, before the replay
  (fresh state from the priors).

### Data repairs (standalone tools, server stopped)

One repair tool for existing data, never run by the server. It opens the databases it writes
directly, so the **server must be stopped**. The sync already produces correct data for new matches;
this tool only concerns rows written before.

```bash
cd apps/go-api
go run -tags cgo ./cmd/purge_corrupt_records [--data-root PATH] [--apply]
```

- `purge_corrupt_records`: removes implausible personal-best records: values outside the plausibility
  bounds (an accuracy of "7333 %", a `best_kda` of 107) or metrics outside the tracked catalogue.
  It covers `player_records_history` (and its `player_records_latest` view) in
  `warehouse/shared_social.duckdb`, and `record_history` in the `stats.duckdb` of every player folder
  under `players/`, all under `--data-root` (default `../../data/titles/halo_infinite`, relative to
  `apps/go-api`; pass `data/titles/{slug}` for another title). Never a raw `DELETE`: each table is
  rebuilt with only the plausible rows and swapped in one transaction (ADR 0026 recipe), with a
  row-count check before COMMIT and a full rollback on any error; primary key, index and view are
  recreated. **Dry run by default**: without `--apply` it only prints, per table, the rows to remove
  grouped by (metric, value). It opens each database read-write in both modes, so the server must be
  stopped even for the dry run. It takes no backup of its own.
- The time played of the players (`time_played_seconds`) is recomputed by `levelup backfill-kickoff`
  (section above), together with the kickoff it depends on.

### Media paths migration (one-shot, standalone binary)

Converts legacy **absolute** media paths to portable relative `{owner_slug}/{rel}` paths in
`shared_social.duckdb` (`media_files.file_path` / `thumbnail_path`, propagated to the
`media_likes.media_path` PK). Idempotent — already-relative paths are skipped, a broken
thumbnail is nulled out so the next `BackfillThumbnailPaths` repoints it. Run with the
**server stopped** (opens `shared_social.duckdb` RW). Already executed in prod for the
existing titles; kept for future legacy imports that could reintroduce absolute paths.

```bash
go run ./cmd/migrate-media-paths --db data/titles/{slug}/warehouse/shared_social.duckdb [--dry-run]
# flags: --db PATH (required)  --captures-base DIR  --settings app_settings.json  --dry-run
# --captures-base defaults to app_settings.json media_captures_base_dir
```

### HLS media maintenance (standalone tools)

Two binaries for the HLS version of the media (clips served in segments). The server already does
the routine work itself: it transcodes the media without an HLS version after every media scan or
sync. These tools serve large catch-ups and the repair of existing trees. Both need `ffmpeg` and
`ffprobe` (except where noted).

```bash
cd apps/go-api
go run ./cmd/backfill-media-hls --db PATH [--captures-base DIR] [--settings app_settings.json] [--slug GT] [--limit N] [--dry-run] [--retry-failed] [--delete-source=false]
go run ./cmd/migrate-hls-audio --root DIR [--slug GT] [--limit N] [--dry-run] [--collapse-redundant]
go run ./cmd/migrate-hls-audio --collapse-dir DIR [--dry-run]
go run ./cmd/migrate-hls-audio --analyze FILE
```

- `backfill-media-hls`: converts to HLS the video media that still have no HLS version, and resumes
  the transcodes left as `processing` without an `hls_path` after a crash. It is a thin wrapper around
  the routine the server runs after each scan. **Server stopped**: it writes `shared_social.duckdb`
  (`--db`, required) read-write. `--captures-base` defaults to `media_captures_base_dir` of the file
  given by `--settings`. `--slug` restricts to one player, `--limit` bounds the number of clips
  transcoded. `--dry-run` lists without transcoding. `--retry-failed` first re-arms the transcodes in
  failure (`transcode_status` `failed` back to NULL, within `--slug`), then sweeps; failures are no
  longer retried automatically, so this is an explicit operator gesture (ignored with `--dry-run`).
  **`--delete-source` defaults to true here**: after a successful HLS transcode the source file is
  DELETED; pass `--delete-source=false` to keep the originals.
- `migrate-hls-audio`: in-place maintenance of EXISTING multi-track HLS trees. It touches only files
  under the media root (no database). Modes are exclusive; the write modes replace served files, so
  run with the **server stopped** (or low traffic: a clip read during the swap could stutter). All
  are idempotent and rerunnable, and all but `--analyze` accept `--dry-run`.
  - default (`--root`; `--slug`, `--limit`): makes the audio group of trees whose renditions mix codecs
    (game in Opus, voices and full in AAC) single-codec AAC, so that the track switch works on Firefox
    and Safari. Neither the video nor the master is touched.
  - `--collapse-redundant` (`--root`): on clips whose `game` and `voices` renditions carry the SAME
    sound (no isolated voice, for example solo OBS sessions), rewrites the master to expose `game`
    only. Guarded by the envelope correlation: a real game + voice clip is not touched.
  - `--collapse-dir DIR`: FORCED collapse of ONE tree (folder holding `master.m3u8`) without the
    correlation criterion, for legacy clips whose redundancy is structural but whose correlation falls
    under the threshold because of the voice, and whose sources are deleted. Only for a tree known to be
    redundant. Needs no `ffmpeg`.
  - `--analyze FILE`: read-only inspection of the audio layout of a SOURCE file (full-mix track
    detection, game component, metrics); prints the decision and writes nothing.
  - Exit code 1 if any tree failed; `--root` or one of the two other modes is required.

### 2D replay — where an artifact gets built (`replay_build_location`)

Setting in `app_settings.json`, re-read on **every** sync cycle (a `PATCH /api/v1/settings`
takes effect without a restart). It arbitrates the *service* paths — the post-sync step and
the admin action — never the operator CLI below.

| Value | What the server does | When it applies |
|---|---|---|
| `local` | This process decodes the film itself, in a **bounded child process** (hard memory cap, low CPU priority). | Default in development. **Refused in production**: a film decode takes ~50 s and peaks at hundreds of times the film's own size; the web VPS never decodes. A `PATCH` asking for it in production is rejected with `400 invalid_replay_build_location`. |
| `worker` | This process **queues** the match and never decodes. A remote `cmd/replay-worker` pulls the job, downloads the chunks from pre-signed URLs, decodes, and pushes the artifact back. | Default in production. Requires `LEVELUP_BUILD_WORKER_TOKEN` on the web instance; **without it the placement degrades to `off`** (queueing when nobody empties the queue would resolve one Halo manifest per match, every cycle, for nothing). |
| `off` | Nothing is built. The replay page falls back to whatever artifacts already exist. | Explicit opt-out. It is the only *silent* placement — the two degradations above each log a `WARN`. |

Empty value = the instance default (`worker` in production, `local` in development). The
decision has a single home: `replaybuild.DecidePlacement`.

The post-sync step (1.58) takes the cycle's **inserted** matches first, then catches up on the
most recent matches of the retention window that have no artifact yet — a Theater film is
published *after* the match, so a single attempt at insertion time would never catch a
late-arriving film. Caps: the catch-up tier never adds more than 5 matches per cycle, a local
build never exceeds 5 matches, and either path stops between two matches once the cycle has
spent 5 minutes. The remaining backlog is published as `postsync_replay_backlog_restant` on
`/debug/vars`, together with `postsync_replay_cycles_total` (zero here while syncs run = the
step is off or unwired).

`replay_retention_months` bounds the same window: the step never builds — and the recurring
purge deletes — artifacts older than it. `0` = unlimited.

The operator CLI ignores this setting on purpose (see `cmd/levelup backfill-replay`): whoever
types it has already decided where they build, on their own machine, with their own cached
films.

### 2D replay — build tooling (facts, equivalence, profiling)

Operator tools of the artifact build chain ("cuisson" in `.ai/archive/V7.5/PLAN_CUISSON_PERF.md`). They read
the local film cache; the two offline ones need no DB and decode one film per bounded child process
(hard memory cap, low CPU priority, solo lock).

```bash
cd apps/go-api
go run ./cmd/levelup replay-facts-export --out <film-decoder clone>/replay/testdata/equivalence \
  [--title slug] [--oracle] <short8|match_id>...
```

Writes one `<short8>.facts.json` per match — match rows, both team scores, variant, candidate map
names — in the shape `replay-build --facts` already reads. Without those facts, zones, objective
actions, VIP/skull/bomb, pads and spawn points are short-circuited and an equivalence run would be
vacuous. Read-only (`OpenReadForQuery`); it fails outright rather than writing empty facts, so stop
a server that holds the shared DB in write. `--oracle` also writes `<short8>.oracle.json`: the
official truths the build never reads (personal score, shots, kills by category, boolean presence,
objective stats from `match_objective_stats_latest`), the oracle of the truth bench
(`cmd/replay-verite`). It is a SEPARATE file on purpose: build inputs stay byte-identical. An empty
oracle is refused like empty facts.

```bash
make replay-equiv                                    # same, from the root; also played by `make gate-push` (needs the local film park, ~12 min, exit 1 = divergence)
go run ./cmd/replay-equiv                            # whole corpus (CORPUS.txt), compare only
go run ./cmd/replay-equiv -films 000d5950 -update    # (re-)freeze the references of one film
# flags: -corpus F  -films a,b (replaces the corpus)  -update  -mem-gib N (default 3, 0 = off)
#        -title slug  -out-dir D (keep the child TSVs instead of a wiped temp dir)
# -update writes into the decoder brick: run it on a clone of its repository linked by the local workspace,
# wherever the clone sits on disk:
#   bash scripts/briques-workspace.sh ../halo-infinite-film-decoder
#   export GOWORK="$PWD/levelup-briques.work"   # PowerShell: $env:GOWORK = "$PWD\levelup-briques.work"
# Without GOWORK the brick resolves to the module cache (read-only): -update refuses and names the script.
```

The equivalence harness of the build chain: it hashes the output of **every** scan, not just the
final artifact, so a divergence is located down to the scan. **Since 2026-09-17 it names EVERY
divergent scan of a film, not just the first** (D2), with the expected and obtained count and sha
per scan and a header line `ECART sur N etape(s) sur M`: three divergent scans used to mean three
full film decodes (one to three minutes each) to discover them one at a time, and a single
divergence could not be told apart from a general one. `-out-dir D` keeps the child TSVs instead
of wiping a temp dir, so the obtained digests can be diffed against the references without
re-decoding. `-update` and the TSV reference format are unchanged. Parent and child share one binary —
the parent plans and decodes nothing, each film is born in a bounded child (solo lock with bounded
wait, sentinel) and dies with its RAM. References live in
`replay/testdata/equivalence/<short8>.tsv` of the film decoder (`halo-infinite-film-decoder`, taken at the version `go.mod` requires), each opening with its
`# digest-grammar: N` marker: a reference frozen under another grammar is an infrastructure failure
("re-freeze with `-update`"), never a decoding difference. `-update` rewrites those references
instead of comparing them — for a declared correction only. The `-walkers` mode (divergence of the
packet-splitting grammars over the whole film cache) was **removed** in 2026-09: it carried a copy
of three historical packet walkers whose originals no longer exist, so it only compared against
itself. Its measurement stays frozen in `.ai/archive/V7.5/MESURES_CUISSON_PERF.md` §2 and is replayed in CI
by the mini-reel test of `internal/analysis/filmsource`.

The harness is **hermetic for the weapon-pad catalogue**: the build it cooks reads the versioned
catalogue plus the fixture `cmd/replay-equiv/testdata/map_weapon_pads_overlay.json` (the one map the
references were frozen with), never the unversioned overlay a workstation's runtime fills in, so
the verdict no longer depends on the machine. A missing fixture is an error, not a silent fallback.

```bash
levelup replay-parc-vies --faits <facts dir> --cache <repo>/data/cache --sortie <work root> \
  [--ids <file>] [--garder-documents] [--title slug]
levelup replay-parc-vies --comparer <work root before> <work root after>
```

Lives without identity across the film park. For every film named by a facts file
(`replay-facts-export`), it builds the replay in a bounded child (`internal/replaychild`: solo
lock with a 10 min wait on the film cache, memory sentinel, low priority), one film at a time,
with **no DB opened and nothing written under the repo** (the artifact goes through the child's
temp file, film facts are not stored). It writes `films.tsv` (one line per film: match, build,
outcome, variant, tracks, tracks without identity, bridge counters, `slot:start-end` of each
nameless track) and `identites/<id>.tsv` (slot, bounds, team, identity and link provenance of every
published track); `--garder-documents` also keeps `documents/<id>.json.gz`, written through the replay gate (`internal/replayartifact`) so `internal/replaydiff` and `cmd/replay-verite` can reopen the root. A film already in
`films.tsv` is skipped: re-run to resume. `--comparer` reads two such roots and reports lives named,
named lives lost, names changed, teams changed and re-cut tracks — the proof a naming fix must
give on the whole park. Give the work root a `parc*` name in the scratchpad (disk hygiene).

```bash
levelup diag-portages --base <shared DB COPY> --rejeux <replay documents dir> --films <film cache root> \
  --matchs <id[,id...]> | --fichier <list> [--metadata <metadata DB COPY>] [--seuil-ms 1000] [--title slug]
```

Objective carries, sync against replay document. For each named match it decodes the film from the
cache by the production chain (`KillSourceCollector.PortagesPourDiagnostic`: `replay.PortagesAuSync`
and the life placement, nothing written), reads the `carried` intervals of the stored document, and
reports per player (neutral label, last four digits of the xuid) the two totals, the pieces present
on one side only (start, end, duration, share inside or outside a named life, upper bound of the
"unplaced" time) and a cause: `decodeur` (intervals differ), `placement` (intervals agree, `carrier_ms`
does not) or `accord`. It reads a COPY of the DB (never a live server's) and takes the solo decode lock.

```bash
LEVELUP_LOG_LEVEL=debug go run ./cmd/replay-build --map "<map name>" --facts <f>.facts.json \
  --cpuprofile tmp/<f>.cpu.prof --memprofile tmp/<f>.heap.prof <short8> [filmDir]
```

Measurement of a single build (protocol §6 of the plan): `LEVELUP_LOG_LEVEL=debug` brings out the
per-scan durations (the binary installs an slog handler), `--cpuprofile` and `--memprofile` write
pprof files (`go tool pprof`), the heap one after the build. All three are inert by default, and
the options must precede `<matchId>` — the flag package stops at the first positional argument.


#### Decoder time budget — benchmarks and `benchstat` (lot 0.A.5)

`replay-equiv` already prints a duration **per film** (its own column), which is the end-to-end
budget. It does not say **where** the time went. Three benchmarks isolate the layers that the
structural revision (M2) is going to move, so a slowdown is located instead of merely noticed:
`BenchmarkBitReaderReadBits` (the primitive, no grammar), `BenchmarkTraverseEntity` (the component
loop over real keyframe records) and `BenchmarkKeyframeClosure` (the hot sweep over a whole reel).

They run on the per-build mini-reel `minifilm_bcb6d393`, never on `data/`: a benchmark that needed
the film cache would not run in CI. (`ScanBipedPositions`, which the plan named, cannot run on a
mini-reel — it derives its biped slot band from keyframes and refuses a reel whose keyframes are
concatenated out of continuity.)

```bash
cd <film-decoder clone>   # the decoder lives in its own repository (halo-infinite-film-decoder)
# the committed baseline (regenerate only on a declared change)
go test -bench . -run '^$' -count 10 ./internal/grammar/ \
  > internal/grammar/testdata/bench_baseline.txt

# compare after a change, on the MEDIAN (what benchstat reports)
go test -bench . -run '^$' -count 10 ./internal/grammar/ > /tmp/apres.txt
benchstat internal/grammar/testdata/bench_baseline.txt /tmp/apres.txt
# benchstat is not vendored: go install golang.org/x/perf/cmd/benchstat@latest
```

**The +10 % budget applies to `BitReaderReadBits` and `TraverseEntity` ONLY.** Those two are
tight: median within 0.5 % of the minimum for the first (an isolated outlier can push its max to
+56 %, which is why the median is the reading), +7 % spread for the second.

`BenchmarkKeyframeClosure` is **informative, not a gate**. Measured on unchanged code: 71 % spread
within a single pass, and a +21 % median shift from one pass to the next on the same commit; two
passes here gave +62 % and +5 % spread. The variation tracks machine load, not the decoder.
Ruling a +10 % budget on it would redden innocent lots and let real slowdowns through — it is there
to show an order of magnitude moving (a factor of 2), nothing finer.

`-count 10` gives `benchstat` a distribution rather than a single point; `-run '^$'` keeps the
tests out of the timing.
### Notifications

```bash
go run ./cmd/levelup notify-version --version v1.2.3
go run ./cmd/levelup notify-sync --gamertag X --op sync_delta --duration 120s [--matches N]
```

Full list: `go run ./cmd/levelup help`.

---

## Desktop shell (Tauri 2, Rust)

The Windows application lives in `apps/desktop` (ADR 0045). It is a window around the same Go server,
launched as a child process with `-mode desktop -arret-sur-stdin`; Rust is allowed there and nowhere
else, with no business logic (D-18). Prerequisites: `cargo` and `rustc` (stable, 1.92 or later), Node 24,
Go with CGO (gcc from msys64) for the real server.

```bash
make desktop-build   # real server (scripts/desktop-dev.ps1) -> src-tauri/binaries/, then cargo build
make desktop-test    # cargo test + clippy -D warnings + fmt --check, then vet and tests of the fake server
make desktop-dev     # build the server, then `npx tauri dev` on the repository root and a development data root
make desktop-installer  # NSIS installer (front, server, LGPL ffmpeg, resources), no signing key needed
make desktop-installer-quick  # test installer: engine only, zlib compression, never shipped
make desktop-refresh    # replace the server and front of the INSTALLED application, no installer (application closed)
make desktop-e2e        # install, launch, close, relaunch and uninstall that installer on a throwaway data root
```

CI: the `desktop-test` job (Windows) plays the shell tests, clippy and the format; the `desktop-audit` job (Linux) runs `cargo audit` on
`apps/desktop/src-tauri/Cargo.lock` with a pinned `cargo-audit`: a known **vulnerability** fails it, the unmaintained / unsound / yanked advisories of
the transitive tree stay warnings. Both follow the `desktop` path filter.

`desktop-dev` uses `%LOCALAPPDATA%\LevelUp-dev` as data root (`-DataDir` to change it), never the root of
the installed application. The shell reads three optional overrides from its own environment,
`LEVELUP_RESOURCES_DIR`, `LEVELUP_DATA_DIR` and `LEVELUP_WEB_DIST` (absolute paths; the last one is the
compiled front the server serves, `scripts/desktop-dev.ps1 -BuildWeb` builds it); every other `LEVELUP_*` and `SPNKR_*`
variable is dropped before the server starts. The shell journal is `<data root>\logs\desktop.log` (5 MB,
one `.1` file): the server stderr relayed line by line, and the shell's own lines.

`cargo test` runs without a window. Its contract tests (`src-tauri/tests/contract.rs`) compile the fake
server `apps/desktop/testdata/fake-sidecar` (its own module, `GOWORK=off`, no import of `levelup/go-api`) with
`go build` in a temporary folder and play every case of the contract against it: `FAKE_VARIANT`
(`never_ready`, `failed`, `failed_no_port`, `late_stopped`, `crash`, `crash_after_ready`),
`FAKE_CHATTY_BYTES`, `FAKE_*_DELAY_MS`. `cargo audit` (`cargo install cargo-audit --locked`) checks the
dependencies of `Cargo.lock`. A release build (`--release`) refuses an empty updater public key and a missing
server binary.

### Installer, updater and end-to-end test (L17)

`apps/desktop/scripts/` (PowerShell and bash, the same scripts as the `desktop-build` and `desktop-e2e` jobs of
`.github/workflows/release.yml`):

```powershell
powershell -File apps/desktop/scripts/build-installer.ps1 [-SkipWeb] [-Quick] [-SigningKey <file> [-SigningPassword <pw>]] [-OutDir <dir>]
powershell -File apps/desktop/scripts/build-server.ps1 -Out <server.exe> [-Version <text>] [-Fingerprint <hex>] [-Strip]
powershell -File apps/desktop/scripts/refresh-install.ps1 [-InstallDir <dir>] [-SkipWeb]
powershell -File apps/desktop/scripts/stage-bundle.ps1 -WebDist <apps/web/dist> (-FfmpegDir <dir> [-ArchiveDir <dir>] | -EngineOnly) [-Version <X.Y.Z>]
powershell -File apps/desktop/scripts/e2e-install.ps1 -Installer <LevelUp_X.Y.Z_x64-setup.exe> [-EngineInstaller <LevelUp_X.Y.Z_x64-engine-setup.exe>]
powershell -File apps/desktop/scripts/smoke-3d.ps1 -Player <player> -MatchId <match> [-Title halo_infinite] [-Lang fr] [-TimeoutSec 180] [-Port 9333] [-PlaySec 15] [-ShotEverySec 3] [-OutDir <folder>] [-App <levelup-desktop.exe>] [-StrictNetwork]
powershell -File apps/desktop/scripts/measure-clip.ps1 -Player <player> -MatchId <match> [-StartSec 60] [-DurationSec 15] [-Fps 60] [-Res 1080] [-Pov <xuid>] [-Rules exact|moment] [-Window normal|minimized|offscreen] [-Port 9333] [-OutDir <folder>] [-Ffprobe <ffprobe.exe>] [-App <levelup-desktop.exe>]
bash apps/desktop/scripts/check-version.sh <X.Y.Z> [<server.exe> [<pack fingerprint>]]
cd apps/go-api && go run ./cmd/resources-manifest -dir <pack dir> [-version <X.Y.Z>] [-zip <archive.zip>]
```

- The installation is two units (ADR 0045 D-30): the **engine** (shell, server, compiled front without `web/titles`, `config/`) and the **resource
  pack** (`static/`, `web/titles/`, replay reference, ffmpeg, `resources.manifest.json`), identified by its **fingerprint** (SHA-256 of the sorted manifest, computed at
  build, no version to bump). `stage-bundle.ps1` assembles both (`src-tauri/bundle-staging` and `src-tauri/pack-staging`, git-ignored), runs
  `cmd/resources-manifest` (the only manifest generator, also used by the Dockerfile), writes the fingerprint to `pack-staging.fingerprint` and, with
  `-ArchiveDir`, the archive `levelup-resources-<fingerprint>.zip`. With `-EngineOnly` it assembles the engine alone (no pack, manifest, fingerprint, archive or
  ffmpeg, so no `-FfmpegDir`).
- `build-server.ps1` is the single place where the desktop server is compiled (CGO, `-tags=scene3d`, `-ldflags` with the version and, when given, the pack
  fingerprint; `-Strip` adds `-s -w`). `build-installer.ps1`, `refresh-install.ps1` and `scripts/desktop-dev.ps1` all call it; an archlint test refuses
  `go build` with `scene3d` anywhere else in the scripts, workflows and Makefile. The msys64 gcc is put on the `PATH` only when no `gcc` is already there.
- `build-installer.ps1` builds the front, downloads the pinned LGPL ffmpeg build (`fetch-ffmpeg.ps1`: URL and SHA-256 are constants of the script, a different sum
  stops everything), stages engine and pack, builds the server (`build-server.ps1 -Strip` with the Cargo.toml version and the fingerprint of ITS pack: no
  symbol table nor DWARF, panic traces kept), compiles the shell ONCE (`npx tauri build --no-bundle`, base configuration: at run time the shell reads only
  the updater public key, which is there) and then runs `npx tauri bundle --config ...` once per installer: `tauri.bundle.conf.json` (engine + pack) and
  `tauri.engine.conf.json` (engine only). Three files come out under `-OutDir` (default `src-tauri/target/release/installers`):
  `LevelUp_<version>_x64-setup.exe` (**full** installer: first installation and download page), `LevelUp_<version>_x64-engine-setup.exe` (**engine only**: the one
  `latest.json` points the updater at) and `levelup-resources-<fingerprint>.zip`. Without a key no secret is needed (`createUpdaterArtifacts` stays
  false); signing is switched on by `-SigningKey` or by an already set `TAURI_SIGNING_PRIVATE_KEY` (the CI path, on a tag), and then the engine installer and the pack are also signed (`.sig` files, same key). The installer is per user: program under `%LOCALAPPDATA%ProgramsLevelUp`, data under `%LOCALAPPDATA%LevelUp`, never
  removed by the uninstaller.
- `build-installer.ps1 -Quick` (`make desktop-installer-quick`) is the test installer: only the engine-only installer, compressed with `zlib`
  (`tauri.quick.conf.json`: faster to build, larger), no pack archive and no signature (`-Quick` with a signing key is an error), under
  `src-tauri/target/release/installers-quick` (by default; the `installers` folder is then left untouched). It prints the command that installs it over the existing
  installation (`<installer> /S /UPDATE`, application closed) and warns when the installed resource pack fingerprint differs from the one just built: the
  pack changed, use the full installer. It installs nothing itself.
- `refresh-install.ps1` (`make desktop-refresh`) replaces, in an existing installation (`-InstallDir`, default `%LOCALAPPDATA%\Programs\LevelUp`), the server
  (rebuilt with the Cargo.toml version and the fingerprint of the INSTALLED pack), `web\` (without `web\titles`, which belongs to the pack; `web\assets` is emptied first,
  like the installer does), `config\` and `docs\` (mirrored from the engine) and the notice files at the root. It touches neither the shell, nor the pack, nor the data,
  and refuses when the installation is absent or when the shell or the server runs from that folder.
- `e2e-install.ps1` refuses to run if LevelUp is already installed. It installs silently (`/S`), checks the installed pack against its manifest, starts the
  application with a throwaway `LEVELUP_DATA_DIR`, waits for `<data>desktopport` and `GET /health` = 200, closes it
  with `WM_CLOSE`, checks the log line `arrêt: terminé` with `clean=true` and no `*.wal` file, relaunches (same port),
  closes again. With `-EngineInstaller` it then plays an **engine-only update** (`/S /UPDATE`) after deleting one engine file and one pack file (the engine one comes back,
  the pack one must not, every other pack file keeps its SHA-256) and starts the application a third time; it finally uninstalls silently, checks that the program
  folder disappears entirely (the shipped server removes the pack, which the rewritten uninstaller no longer knows) and that the data root is still there. Exit code 0 or 1; the logs are copied
  under `-ArtifactsDir` on failure.
- `check-version.sh` refuses any difference between the expected version (the git tag without `v`), `Cargo.toml`,
  `tauri.conf.json` and the `-ldflags` embedded in the server binary (`go version -m`); with a third argument it also refuses a server that does not embed
  `-X main.resourcesFingerprint=<that fingerprint>`.
- Release workflow: a `vX.Y.Z` tag builds and signs the installer (secrets `TAURI_SIGNING_PRIVATE_KEY` and, if the key
  has a password, `TAURI_SIGNING_PRIVATE_KEY_PASSWORD`; without the key the job fails before compiling), plays the
  end-to-end test, then publishes the engine installer, the pack (`levelup-resources-<fingerprint>.zip`) with its signature and `latest.json` (the file
  the updater reads: it points at the engine installer and carries a `resources` block with the fingerprint, URL, SHA-256, size and signature of the pack) to the single `updates` release. The version page carries the full installer and the servers. A push on `release/**` builds the installer unsigned and plays the end-to-end test only.

#### 3D view smoke test (`smoke-3d.ps1`)

Two failures of the 3D replay were only ever seen on a screen. This test opens a real replay in 3D inside the desktop window and fails if the scene does
not load. Play it **before handing over a test installer**, with the application **closed** (the script refuses to start if `levelup-desktop` or
`levelup-server` is running, notification area included).

```powershell
powershell -File apps/desktop/scripts/smoke-3d.ps1 -Player <player> -MatchId <match>
```

- It starts the installed application (`-App`, default `%LOCALAPPDATA%\Programs\LevelUp\levelup-desktop.exe`) with WebView2's debugging port open (`-Port`,
  default 9333; set for that process only, the calling shell is left untouched), then `smoke-3d.mjs` (Node 22 or later, no dependency) opens
  `/<Lang>/t/<Title>/players/<player>/matches/<match>/replay?view=3d` and follows the `data-it3d-scene-load` attribute of the document root until
  `ready`, `error*` or `-TimeoutSec`. The report gives the time of each loading phase, the exceptions with their stack, the warnings and the verdict.
- **It watches the replay play before any verdict.** Once `ready`, it clicks the player's play button as the user would (CDP mouse click on the button found by its accessible
  name, `Lecture` / `Play`; no click if autoplay already started it), at the current speed, for `-PlaySec` seconds (default 15; 0 skips this step). It captures the window
  (`Page.captureScreenshot`, PNG) at the start then every `-ShotEverySec` seconds (default 3) into `-OutDir` (default: a dated folder under `%TEMP%/levelup-smoke-3d/`) as
  `t00.png`, `t03.png`, ...; the folder is printed at the end. Before each capture the scene (the largest `canvas`) is scrolled back into view and checked to be entirely inside
  the window (scrolling again if not), because the click on play scrolls the page. The player's clock (`0:03 / 7:44`) is read throughout.
- **It checks the scene's data**, once `ready`, from inside the page (a `fetch` through CDP: the session is there). `GET /api/v1/scene3d/api/matches/<match>/spartans` must list at
  least one player (an empty `players: []` means grey armours and weapons: the roster is missing from the recorded match). Per player (`status: "armor"|"default"`, optional `reason`):
  `armor` is good; `reason: bot` is ignored, and so is `unknown_player` with an empty or non-numeric xuid (a bot seen as `bid(...)`); `private` and `no_armor` are **warnings**
  (the player hides their look or has none); anything else fails (`api_error`, `no_token`, `capability_missing`, `unknown_player` with a real xuid, no known reason).
  Players are listed by the last 4 digits of their xuid only (the full identifier never reaches the output) with the reason. The scene's `console.info` lines
  `3D replay: weapon map (<id>): N materials painted, M fallbacks` are collected too: an `M > 0` is only a **warning**, listed.
- **It checks the scene's box** (`[data-testid="scene3d-mount"]`): from `ready` it measures the box about every 200 ms for 3 s before the play click, then once per capture, and fails if its size changes more than once (the "bounce", 1 px tolerance) or if it is not 16:9 within 2 % (a box lower than 16:9 while it fills the offered width is only a warning); the report has a `Boite de la scene` section.
- It **fails** when the final state is not `ready` (error, stall, timeout), when the scene data check fails, when the replay clock does not advance (under 1 s of replay over the whole run, or frozen for the last
  6 s before the end of the film) or the scene image is frozen (the scene area is byte-identical on every capture), when an exception (`Runtime.exceptionThrown`) or a
  `console.error` occurred (loading or playback), or when the application does not shut down cleanly. HTTP responses of 400 or more and network failures are only **warnings** (known ones: HUD fonts missing);
  `-StrictNetwork` makes them blocking.
- Clean shutdown: whatever the outcome, the shell process `levelup-desktop` is stopped (closing the window would only hide it), the server stops on the end of its
  standard input; the script waits for it (60 s) then requires a new `arrêt: terminé` line with `clean=true` in the server logs under `<data>/logs` and no `*.wal`
  file under `<data>/titles`. The data folder is `LEVELUP_DATA_DIR` if set, else `%LOCALAPPDATA%/LevelUp`: it is the real one (the replay must exist there), the script
  itself writes nothing in it. Exit code 0 or 1.
- The pure part of the probe (message classification, verdict, phase times) is tested without the application:
  `node --test apps/desktop/scripts/smoke-3d.test.mjs`.

#### Clip render measurement (`measure-clip.ps1`)

Measures the render of a clip from the 3D scene (plan "Temps forts", item C.1) inside the desktop window, with the application **closed** (same
precondition as the 3D smoke test). The match must have its 3D replay ready (map built).

```powershell
powershell -File apps/desktop/scripts/measure-clip.ps1 -Player <player> -MatchId <match> [-StartSec 60] [-DurationSec 15] [-Fps 60] [-Res 1080] [-Pov <xuid>] [-Rules exact|moment] [-Acts <s,s,...>] [-Window normal|minimized|offscreen] [-TimeoutSec 1200] [-Port 9333] [-OutDir <folder>] [-Ffprobe <ffprobe.exe>] [-App <levelup-desktop.exe>]
```

- It starts the installed application with WebView2's debugging port open (as `smoke-3d.ps1`), then `measure-clip.mjs` opens the match's replay page with
  `?clip=render&clipStart=<ms>&clipEnd=<ms>&clipFps=&clipRes=&clipRules=[&clipPov=][&clipActs=]` (hidden mode, only where the 3D view is offered, i.e. the desktop
  application; elsewhere the parameters are ignored). The page mounts the replay canvas off-screen and renders the clip frame by frame
  (`features/match-replay/export/clip3dRender.ts`: `beginExport`, `exportFrame`, `endExport`, WebCodecs H.264 and AAC in an MP4). The document root carries
  `data-clip-render` = `loading`, `rendering:<n>/<total>`, `done` or `error:<reason>`; `window.__clipRenderResult` carries the measures and `window.__clipRenderBlob` the file.
- `-Rules exact` (default) renders `[start, start + duration)` as given; `moment` applies the duration rules of a highlight (8 to 20 s, stop 1.5 s after the followed
  player's death, best 20 s of a longer moment; `-Acts` gives the moment's acts).
- The report (`rapport.txt` next to the MP4 in `-OutDir`, default a dated folder under `%TEMP%/levelup-measure-clip/`) gives: render time and ratio to real time, frames per
  second of computation, file size, **peak memory of the WebView2 processes** (sampled every 2 s), presence of WebCodecs H.264 and AAC (`canExportVideo`, `canExportAudio`), and, with the
  `ffprobe` shipped with the application (server folder, then application folder; if absent the report says so), the real duration (must equal the bounds within one frame), frame rate,
  frame count, and the video and audio tracks. It also projects the time of a 15 s clip against the C.0 rule (60 fps if under one minute).
- It **fails** when the render fails (`error:<reason>`), when H.264 or AAC is refused, when the file duration is off the bounds by more than one frame, when the codec, frame rate or frame
  count differ, when mixed sound is missing from the file, on an exception or a `console.error`, or when the application does not shut down cleanly (same check as `smoke-3d.ps1`).
- `-Window minimized|offscreen` applies the window state through the debugging protocol (hidden and off-screen comparison of C.1); the report says if it was refused.
- The pure part (state parsing, memory, ffprobe, verdict, report) is tested without the application: `node --test apps/desktop/scripts/measure-clip.test.mjs`.

---

## Tests

### Go (see [testing.md](testing.md))

```bash
# Fast, no DuckDB (CGO off)
make go-api-test
# or directly:
cd apps/go-api && CGO_ENABLED=0 go test ./internal/domain/... ./internal/analysis/... ./contracttest/... -count=1

# Full suite with DuckDB (CGO on — needs a C toolchain / MinGW on Windows)
cd apps/go-api && CGO_ENABLED=1 LEVELUP_DEMO_MODE=true go test ./... -timeout 5m -count=1

make go-api-coverage   # coverage report
make go-api-lint       # golangci-lint ratchet on apps/go-api ; go vet in fallback
```

#### Go bricks: published modules, developed in their own repositories (ADR 0041, 0043)

Four bricks are Go modules published from their own repositories, and `apps/go-api/go.mod` requires
them at a published version (v1.0.1 at the 8.1.2 switch; this repository no longer holds `libs/` nor any
`go.work`): "game files", `github.com/JGtm/halo-infinite-files-reader` (packages `himodule`, `ooz`,
`hinavmesh`, `mapvar`), "map images", `github.com/JGtm/halo-infinite-map-images` (package `himap`, which
imports the game-files brick only), the "film decoder", `github.com/JGtm/halo-infinite-film-decoder` (the
facade `decfilm`, the publication layer `replay`, the closed layers under `internal/`, its catalogues;
imports the two bricks above only, ADR 0034), and the "Halo API", `github.com/JGtm/halo-api` (packages
`xblauth`, `infinite`, `halo5`, `xboxlive`; imports no other brick, ADR 0042). Three consequences for every
command:

- `./...` of `apps/go-api` covers LevelUp only: a brick's own tests run in its repository (its CI
  plays them). LevelUp keeps the tests that need its data (`internal/gamefilescorpus/`,
  `internal/filmcorpus/`, `cmd/replay-equiv`, `cmd/replay-corpus-gate`).
- A brick is bumped like any dependency: a new tag on its repository, then the `require` line of
  `apps/go-api/go.mod` (see "Developing a brick" below). `make tidy` in `apps/go-api` runs
  `go mod tidy` with `GOWORK=off`, never against a local workspace.
- A brick's package is named by its import path: `cd apps/go-api && go test
  github.com/JGtm/halo-infinite-map-images/himap/ -run ...` runs a package of the version `go.mod`
  requires (the Makefile does so for `BRIQUE_FILM` and for the `gamefiles` corpus). `make gate-push` sets
  `GOWORK=off`: the safety net judges the published versions, never a local workspace.

##### Developing a brick

The code of a brick changes in its dedicated repository, never in LevelUp:

```bash
# 1. clone the dedicated repository beside LevelUp
git clone https://github.com/JGtm/halo-infinite-film-decoder ../halo-infinite-film-decoder

# 2. see the change in LevelUp before publishing: generate the LOCAL workspace
#    (levelup-briques.work, git-ignored; a guard, archlint/no_go_work_versionne_test.go, forbids
#    committing a go.work), then point Go at it
bash scripts/briques-workspace.sh ../halo-infinite-film-decoder [../halo-api ...]
export GOWORK="$PWD/levelup-briques.work"      # PowerShell: $env:GOWORK = "$PWD\levelup-briques.work"

# 3. test in the brick's repository (its own gates), then in LevelUp
cd ../halo-infinite-film-decoder && go test ./... -count=1
cd ../LevelUp/apps/go-api && go test ./internal/... -count=1

# 4. back to the published versions
unset GOWORK                                   # or delete levelup-briques.work
```

Only `GOWORK` designates the workspace: without the variable every Go tool judges the published
versions. Publishing is two steps: (1) the maintainer pushes the brick's change to its repository and
tags it there (`vX.Y.Z`, one number per repository; the tag is never moved), (2) a LevelUp branch bumps the
`require` (`cd apps/go-api && go get github.com/JGtm/<brick>@vX.Y.Z && make tidy`) and plays
`make gate-push`. A pseudo-version (`@<sha>`) is allowed on a working branch, a tag is required before
`main` (ADR 0043, amendment of 2026-11-12). The tags of the old `libs/<brick>/vX.Y.Z` path are deprecated and never receive
a new version; `github.com/JGtm/halo-api` retracts v0.1.0 and v1.0.0.

A brick has no database and no LevelUp data: its tests read only its own `testdata/` and the installed
game. A film test that needs the host repository's versioned data takes its root from `DECODEUR_FILM_RACINE_DONNEES`
(a LevelUp checkout) and skips without it; a value that points nowhere fails the test.

#### Updating the 3D scene (ADR 0051)

The 3D replay scene comes from the public fork `JGtm/installation-08` (module
`github.com/llampwall/infinite-theater-3d`) in two halves that must come from the SAME commit of the fork: the
Go module (`apps/go-api/go.mod`, compiled only with the `scene3d` build tag) and the web package
(`@jgtm/infinite-theater-3d-scene`, an archive installed by URL). `<short>` is the first 8 characters of the
fork version to take: a tag `vX.Y.Z-levelup.N` of its `integration/hindsight` branch (the fork is permanent, ADR 0051, amendment of 2026-12-10; its release carries the web archive).

1. **On the fork.** `go test ./theater -run TestContract -count=1`; then, in `web/`,
   `npm run test:run -- src/embed` and `npm run build:embed` (output in `web/dist-embed/`). Pack a `package/`
   folder holding `scene3d.js`, `scene3d.css`, `scene3d.d.ts` (the types, one file with no import, named by the
   `types` field of `package.json`), `assets/basis_transcoder.js`, `assets/basis_transcoder.wasm`,
   `README.md`, `LICENSE` and a `package.json` whose `version` is `0.0.0-integration.<short>` and whose
   `sourceCommit` is the full commit, with `tar czf infinite-theater-3d-scene-0.0.0-integration.<short>.tgz
   package`. Publish a GitHub release for the tag `vX.Y.Z-levelup.N` on `JGtm/installation-08` with that file as its
   asset, then read the archive's integrity: `sha512-` followed by
   `openssl dgst -sha512 -binary <file> | openssl base64 -A`.
2. **In LevelUp.** In `apps/go-api`: write the tag in BOTH the `require` of
   `github.com/llampwall/infinite-theater-3d` and its `replace` (same value), then `make tidy` with `GOWORK=off`. In `apps/web`:
   point `@jgtm/infinite-theater-3d-scene` in `package.json` at the new pre-release asset and run
   `npm install`; the `integrity` written in `package-lock.json` must equal the one read in step 1. Until both
   halves name the same commit, `npx vitest run src/features/match-replay/scene3d/sceneFreshness.test.ts` stays red.
3. **When LevelUp bumps the film decoder or another brick**, play the fork's contract test against the new
   version FIRST, in a throwaway copy of the fork (`go get github.com/JGtm/<brick>@vX.Y.Z` there, then
   `go test ./theater -run TestContract -count=1`). A failure goes back to the maintainer before the bump.
4. **Gates.** From `apps/go-api`: `go build ./cmd/server` and `go build -tags=scene3d ./cmd/server`
   (`go list -deps ./cmd/server | grep -c infinite-theater-3d` is 0 without the tag), then
   `go test -tags=scene3d ./internal/scene3d/... ./internal/service/replay3d/...`, `make go-api-test` and
   `make go-api-lint`. From `apps/web`: `npx tsc -b` (the compiler checks LevelUp's adaptation of the scene's inputs
   against the types the package ships) and `npx vitest run src/features/match-replay`. Then one screen-check line
   (`verifs`) named "scene after bump".
5. **The fork stays the source** (ADR 0051, amendment of 2026-12-10). Once per LevelUp version, merge the
   contributor's new versions into the fork (never the other way round), read `tools/upstream-watch` for what changed
   in his decoder code and carry it into OUR decoder with credit, then replay steps 2 and 4.

#### `gamefiles` build-tag corpus (map reverse engineering **and** committed catalogues)

Two families of tests read the **installed game**, and both sit behind `//go:build gamefiles`:

- the `*_gamefiles_test.go` files of the `himap` package of `halo-infinite-map-images` (34 on 2026-10-28, after lot 2c) decode the game's
  modules, and those of `internal/gamefilescorpus/` (25, a package of tests only: since the D1
  decoupling plan the `himap` tests that read LevelUp data live there and call `himap` through
  its exported API) sweep the 26 catalogue maps. They are long by nature — measured 2026-09-05, `TestBalayageCoquille`
  alone takes **203 s** for 26 maps (1 246 s before the module reader switched to memory
  mapping the same day). The tag keeps a plain `go test ./himap/` (from the `halo-infinite-map-images` repository) usable (2.8 s);
- three `cmd/` catalogue builders re-derive their **committed** catalogue from the installed
  game and compare it byte for byte: `cmd/film-profiles-build/`, `cmd/mapfond-build/`,
  `cmd/mapstruct-build/` (9.0 s for the three, measured 2026-09-17).

`make go-api-test-gamefiles` runs **all six packages** (the `himap` package of the map-images brick and the `hinavmesh` package of the game-files brick, by import path; the four others from
`apps/go-api`). Until 2026-09-17 it only ran the brick, so the three `cmd/` tests were run by no command in the repository
(discovery D1 (3.1.2), the oldest of them tagged since 2026-09-05). The package list is
explicit rather than `./cmd/...`: under the tag, a package with no `gamefiles` file only adds
compile time. `archlint.TestCibleMakefileGamefilesCouvreLeCorpus` fails if a package joins the
corpus without joining the target.

```bash
make go-api-test-gamefiles                       # whole corpus (~6 min, needs the game)
cd apps/go-api && CGO_ENABLED=1 go test -tags=gamefiles -count=1 -timeout 3600s github.com/JGtm/halo-infinite-map-images/himap/ -v
cd apps/go-api && CGO_ENABLED=1 go test -tags=gamefiles -count=1 -timeout 3600s \
  ./internal/gamefilescorpus/ \
  ./cmd/film-profiles-build/ ./cmd/mapfond-build/ ./cmd/mapstruct-build/ -v

# Committed catalogues only (seconds, not minutes):
cd apps/go-api && CGO_ENABLED=1 go test -tags=gamefiles -count=1 \
  ./cmd/film-profiles-build/ ./cmd/mapfond-build/ ./cmd/mapstruct-build/ -v

# One map only (much faster):
BALAYAGE_CARTES=aquarius_map go test -tags=gamefiles -timeout 300s \
  ./internal/gamefilescorpus/ -run TestBalayageCoquille -v

# Game installed somewhere else:
cd apps/go-api && LEVELUP_HALO_DEPLOY=/path/to/Halo Infinite/deploy go test -tags=gamefiles github.com/JGtm/halo-infinite-map-images/himap/
```

The native tests of `hinavmesh` do not look for the installation themselves: they need
`LEVELUP_HALO_DEPLOY` (the game's `deploy` folder), which the target passes through from the
environment (it prints a warning when it is unset), and take their `t.Skip` otherwise.

Without the game installed every test takes its `t.Skip` and the corpus is empty in a
second — which is exactly what happens in CI. CI therefore only **compiles** it
(`go vet -tags=gamefiles` of the `himap` package and of `./internal/gamefilescorpus/`, from `apps/go-api`, job `go-build`; the brick's own CI compiles the rest); it never runs it. The tag
itself is enforced workspace-wide by `internal/archlint/gamefiles_tag_test.go`, which runs in the
default build.

**Known red test** (now a research instrument since D1 lot 2c: `sddt_research_test.go`, run with `-tags=gamefiles,research`): `TestBancCliffhanger` fails (accord 64.4 % against a 64.7 % re-based
reference). It is *pre-existing*, not a regression — verified 2026-09-05 by replaying it on
the previous commit, which yields bit-identical numbers. Nobody could see it before: the
corpus never ran to completion, and CI does not execute it. Tracked in
`.ai/REGISTRE_REPORTS.md`.

**Brick research instruments (D1 lot 2c, 2026-10-28).** The reverse-engineering probes of the
`himap`, `hinavmesh` and `mapvar` bricks that read `.ai/re_dump` (the unversioned reverse-engineering dump) or
data of the host repository (`data/...`) are *kept* as research instruments, outside both the default build
and the `gamefiles` suite above. They are `*_research_test.go` files; those that also open the game carry
`//go:build gamefiles && research` (the others `//go:build research`). They run on demand and need the game
installed and, for some, `.ai/re_dump`:

```bash
cd <map-images clone> && CGO_ENABLED=1 go test -tags=gamefiles,research -count=1 ./himap/ -run <Sonde>   # one instrument; without -run, the whole gamefiles suite plus the instruments
cd <game-files clone> && go test -tags=research -count=1 ./hinavmesh/ ./mapvar/
```

Each brick's own CI compiles them (`go vet -tags=gamefiles,research ./...` in its repository);
the module-wide `go vet -tags=research ./...` leaves out the `gamefiles && research` ones on purpose (both
tags are required). The rule is held by `internal/archlint/gamefiles_tag_test.go` ("an instrument that opens the
game declares `gamefiles`") and `research_tag_test.go`.

#### Replay non-regression gate on a witness corpus (`cmd/replay-corpus-gate`)

Three data regressions (2026-08-28, 08-30, 09-02 — identity bridge per round, unattributed
flag actions, "one track = one life") sailed through green SYNTHETIC goldens for nineteen
schema bumps, because nothing diffed real films. `cmd/replay-diff` (used for the one-off
parc sweep, `.ai/archive/V7.5/v2/BALAYAGE_PARC_2026-09-06.md`) turns that manual method into a repeatable
gate: `config/replay_corpus.toml` freezes one witness match per mode family (CTF single- and
multi-round, Oddball, Assault, Slayer, a two-round match, a vehicle-heavy match), each chosen
because it already carries a measured layer or defect (skull carries, the multi-round identity
bridge, dense vehicle occupancy...). Every axis `cmd/replay-diff` knows is compared (including
the "summed duration per layer" axis, which catches a trimmed interval that a plain element
count misses).

**Two reference modes** (decided 2026-09-06, after a first version that compared HEAD to the
dev parc rendered LOSS on all 7 witnesses at the best known state — a gate that always fails
gates nothing):

- `--reference=base` (**default**): bakes each witness TWICE — once with HEAD's code, once
  with a **base revision**'s code (default: `origin/main` if HEAD differs from it,
  otherwise `HEAD^` — a detached temporary worktree is created for the base revision and
  removed afterwards, even on failure) — then diffs the two fresh artifacts. Any loss exits 1.
  This is the gate to run before merging: the signal is binary, a loss can only come from the
  diff under review, never from the parc's age.
- `--reference=parc`: diffs HEAD against the artifact already baked in the local parc (the
  original, historical method — a release-time sweep). **Informative by default** (prints the
  table, exits 0) — pass `--strict` to make it exit 1 on loss or change too.

In both modes the working root is disposable (copied inputs only, config/catalogs from the
checked-out branch or the base worktree, film chunks from the dev parc — **never writes into
the parc**), and the gate never bumps a schema — it only compares. Config and catalogs are
copied **as Git sees them** (tracked files, plus untracked files that are not ignored, so an
uncommitted catalog change can be tried): a git-ignored reference file (the runtime overlays
under `data/titles/{slug}/reference/generated/`) is given to NEITHER root. The base root is
extracted from a revision and never has it; giving it to HEAD alone made a map caught up by the
overlay show a difference unrelated to the diff (`pickups.mapCatalogPoints` 0 -> 54). A source
root outside a Git repository is refused.

```bash
make replay-corpus-gate                                      # default: base mode, whole manifest
cd apps/go-api && go run ./cmd/replay-corpus-gate             # same, with all flags available
cd apps/go-api && go run ./cmd/replay-corpus-gate \
  --reference=parc                                            # informative sweep against the parc
cd apps/go-api && go run ./cmd/replay-corpus-gate \
  --base=HEAD~3                                               # explicit base revision
```

**Coverage floor (2026-09-07, CORPUS-R1 C3)**: by default, **every** witness in the manifest
must be baked and compared — a purged or partial film cache used to leave every witness
ABSENT, and the gate silently exited 0 having compared nothing (`codeSortie` skips ABSENT
lines). One or more ABSENT witnesses now exit 4 when nothing else is wrong, naming which ones
and why (see the priority rule below); pass
`--allow-missing` to restore the old behavior (a `slog` warning only, never a failure) for a
deliberate partial run.

**Per-witness status, and its priority rule (2026-09-17)**: each witness carries exactly one
status, in the rightmost table column and in the JSON `statut` field. The first rule that
applies wins:

| Status | Meaning |
|---|---|
| `ABSENT` / `ERREUR` | nothing was measured: film, facts or reference artifact missing (`ABSENT`, with its cause), or the bake/diff failed (`ERREUR`, with its cause). Mutually exclusive by construction. |
| `PERTE` | at least one measure went down or vanished. **Wins over `CHANGEMENT`**: a witness carrying both is a witness in loss, and the loss is what gets investigated. |
| `CHANGEMENT` | no loss, but at least one published value MOVED (a re-attribution, a naming path yielding to another — `replaydiff/polarite.go`). A status of its own since 2026-09-17: until then a change printed `PERTE`, which sent people hunting a regression where a value had only changed hands. Still **blocking** — a change is either justified (proven divergence) or fixed, never silent. |
| `ok` | neither loss nor change. GAINS may be present: a gain is never a failure. |

**Exit codes (named constants, 2026-09-17)**: each says exactly one thing. Before that date
`2` meant both "invalid manifest" and "a witness is missing", so a caller could not tell "this
gate never started" from "this gate started but did not compare everything"; and a bake error
was indistinguishable from a loss under `1`.

| Code | Constant | Meaning |
|---|---|---|
| 0 | `codeOK` | the whole manifest was compared, no blocking witness |
| 1 | `codePerte` | at least one compared witness carries a blocking `PERTE` or `CHANGEMENT` — the gate's verdict |
| 2 | `codeUsage` | the gate never started (invalid flag, unreadable manifest, missing root or capability, base worktree impossible); nothing was measured of the diff under review |
| 3 | `codeErreurCuisson` | the gate started, but a BAKED witness failed to bake or to diff — distinct from 1: the question could not be put, the answer is not "it lost" |
| 4 | `codeCouvertureIncomplete` | at least one ABSENT witness without `--allow-missing` (CORPUS-R1 C3), **and nothing else to report** — distinct from both 1 and 2: the manifest is valid, every witness that WAS compared is at zero, some are missing |

**The verdict of the present witnesses wins over coverage (2026-09-16)**: coverage used to be
checked BEFORE the verdict, so a single ABSENT witness — the facts-export race below, a partial
film cache — made the gate exit 4 and MASKED a loss, a change or a bake error on all the
others. The gate now settles the witnesses it did compare first: a loss or a change exits 1 and
is printed in the table and the JSON, with the coverage warning logged on top; a bake error
exits 3 the same way. Code 4 is left for the one case where "some are missing" is all there is
to say. The JSON report carries both facts — `couverture_incomplete` at the root, next to the
per-witness counters under `temoins` — so an automatic reader never mistakes "everything is at
zero" for "everything that was compared is at zero". `--allow-missing` is unchanged: it turns
the coverage check off, never the verdict.

**Robust facts export (2026-09-17, D2)**: `levelup replay-facts-export` opens the shared DB
read-only, and fails when the local server happens to hold it for writing at that exact second
("`… serveur en ecriture ? reessayer`"). On the lot 2.1 gate that cost two witnesses out of
fourteen — `2/14 absent(s)` for a few seconds of bad luck, with the run replayed by hand from a
manifest cut down to those two. The gate now **retries a held-DB failure 3 times, 2 s apart**,
and never retries a permanent failure (id unknown to the registry, empty facts): re-asking a
question whose answer cannot change only lengthens a 25-minute gate. A witness still missing
afterwards is `ABSENT` and exits 4 when the compared witnesses are clean, distinct from a
loss; `--temoins a,b` replays just those.

**Named changes in the JSON report (2026-09-17, D5)**: the JSON now carries
`changementsDetail` (axis, metric, old, new) symmetric to `pertesDetail`, plus a `statut` and
an `absentCause` on every line, and the printed table gains a `DETAIL DES CHANGEMENTS` section
next to `DETAIL DES PERTES`. Until then the report said "2 changes" without ever saying WHICH,
and the M1 closure had to re-run `replay-diff` by hand on the kept artifacts to name them —
while a witness in ERROR was written as `{"gains":0,"pertes":0,"changements":0}`, i.e. read
from the JSON alone, as a clean witness.

**Telemetry and rejection counters are not losses (2026-09-17, lot 3.3.3)**: the verdict used to
count two families it should not. **Telemetry** — `coverage.decoder.{sourceRev, profileRev,
grammarRev, killsourceRev, objectivesRev}` (`factsRev` up to schema 71), `coverage.decoder.build`, `coverage.decoder.registry.fingerprint` — says
which VERSION of the decoder baked the artifact, not what the match contains. Those leaves were
NEW at lot 2.6, hence counted as gains; since schema 61 they are shared, so any lot that raises a
revision made them "move" on every witness and the gate exited 1 with nothing else wrong (lot
3.3.2: 51 of 59 changes were those three strings). They are now printed in their own `TELEMETRIE`
section and counted nowhere. **Rejection counters** — `noSlot`, `unread`, `truncated`,
`unnamedLives`… — are already read backwards by `replaydiff/polarite.go` (down is a gain); what
that layer cannot see is their DENOMINATOR. A rise is a `PERTE` only when the RATIO to its
denominator degrades, with a non-zero denominator on both sides; a counter rising from zero
because the denominator went from 0 to N is a `CHANGEMENT` — printed, investigated by the pilot,
still blocking. The table of counters and their denominators is
`cmd/replay-corpus-gate/verdict_metriques.go`, one line per coverage block, each citing where the
denominator was read. Everything else is unchanged: a real loss and a non-telemetry change both
exit 1.

**All flags** (`cd apps/go-api && go run ./cmd/replay-corpus-gate -h` for the live list):

| Flag | Default | Meaning |
|---|---|---|
| `--reference` | `base` | `base` (fresh bake vs. a base revision) or `parc` (vs. the already-baked parc artifact) |
| `--base` | auto (see above) | explicit base revision in `--reference=base` mode |
| `--strict` | `false` | in `--reference=parc` mode, a loss or a change also exits 1 (no effect in base mode, already blocking) |
| `--allow-missing` | `false` | tolerate an ABSENT witness (warning only) instead of exiting 4 |
| `--manifest` | `<source-root>/config/replay_corpus.toml` | manifest path |
| `--temoins` | (none) | replay ONLY the named witnesses (comma-separated ids) — the versioned manifest stays the corpus, no reduced manifest to write. An unknown id is an error (exit 2), never a silently truncated run. |
| `--mem-gib` | `4` | soft memory ceiling (GiB) armed on EVERY child bake, HEAD and base alike (`0` disarms). The gate default sits ABOVE production's `memguard.DefaultLimitGiB` = 3 on purpose (D6): two BTB witnesses were measured at 3.779 and 3.807 GiB on the base side, i.e. just over the 3.75 GiB hard limit, and were failing at random from one run to the next. |
| `--source-root` | `git rev-parse --show-toplevel` | repo whose HEAD code/config is under test — **not** `db_profiles.json`-based: works from any worktree, including one without a local copy of that file |
| `--parc-root` | `source-root` if it already carries the title's shared DB, else auto-detected via the common `.git` | the dev parc (film chunks, `--reference=parc` artifacts) |
| `--lock-root` | `CacheRootDir()` of the parc | where the shared decode lock lives |
| `--work-root` | a disposable temp dir | working root for the fresh bake(s) |
| `--keep-work` | `false` | keep the working root after the run (debugging) |
| `--json` | (none) | path to also write the full report as JSON |

**Run it before merging anything that touches** `replaybuild`, the decoder's `replay` or `internal/grammar` (through a new decoder version), or
that bumps `SchemaVersion`. **Requires**: the local dev parc (film chunks; + already-baked
artifacts under `data/cache/replays` in `--reference=parc` mode) and read access to the title's
shared DB (for match facts, via `levelup replay-facts-export` run as a subprocess, per witness —
the only step that needs CGO/gcc; one witness unknown to the registry only skips that witness,
never the whole batch). **Does NOT require the installed game**: baking itself (a
`cmd/replay-build` binary, compiled on the fly for HEAD and, in base mode, for the base
revision) only reads versioned catalogs (`data/titles/{slug}/reference`), unlike the
`gamefiles` corpus above — the gate only shares its *spirit* (a large local resource, absent in
CI, degrades cleanly instead of failing). Measured 2026-09-06/07 on the 7-witness manifest,
both modes: **cf. `.ai/archive/V7.5/v2/CORPUS_TEMOIN_2026-09-06.md`** for the exact runs and durations.

If the local parc is older than HEAD, `--reference=parc` diffs are expected to show GAINS (new
layers, documented fixes); any LOSS is a fact to report, never to hide by narrowing the
manifest or filtering the report.


#### Truth bench (`cmd/replay-verite`, 2026-09-30)

Judges a replay artifact AFTER against an artifact BEFORE of the same witness, against ORACLES
(official match truths) and VIOLATION COUNTS (what no real match can contain), instead of
attributing hundreds of coverage metrics by hand. Design:
`.ai/archive/V7.5/film_re/BANC_DE_VERITE_CONCEPTION_2026-09-30.md`; library: `internal/replayverite`. It
bakes nothing, decodes no film and opens no DB.

```bash
cd apps/go-api
go run ./cmd/replay-verite -avant <before.json> -apres <after.json> -faits <short8>.facts.json \
  [-temoin id] [-registre-avant registre.json]
go run ./cmd/replay-verite -registre > registre.json   # fallback registry of THIS revision
```

Verdict (exit 1 when not `ok`): `FAUX` when an oracle false positive or a violation class goes
up, or a NEW fallback fires (unless the before-registry says its counter was not wired yet);
`MANQUE` when an oracle false negative goes up or an internal proof degrades; `ok` otherwise. Only
the delta decides: absolute values are printed for information. Units matched ON the oracle itself
(`triplet_feuille` statborg slots, teams resolved by `teamIdentity` `a`/`a0`) are excluded, never
counted as true positives. `-oracle <short8>.oracle.json` adds O-S3 (personal score).

Every time tolerance of the bench is a DURATION in milliseconds, converted to frames with the
artifact's own `frameIntervalMs` (rounded down), so one verdict holds on the 100 ms grid and on the
33 ms grid (30.3 images/s). Measured on 12 witnesses on both grids: life tolerance 650 ms (V-3, V-5),
death tolerance 250 ms (V-8). V-2 counts one instance per vehicle PASS outside the envelope
(consecutive samples of a vehicle form one instance), not one per sample: a per-sample count follows
the grid density. V-6 counts one instance per PASS of a passenger far from the vehicle in a ride
(consecutive evaluated samples over the radius form one instance, dated by the first; a sample with no
passenger point in range is not judged and does not end the pass, a sample evaluated within the radius
does): when a passenger boards, its body stops replicating and its last point stays the only match, so
a per-sample count tripled between 100 and 33 ms for the same pass.

**Inside `replay-corpus-gate` (2026-09-30), the bench IS the verdict.** Every compared witness is
judged by the bench (reference and HEAD, same facts, same oracle — the gate now exports
`<short8>.oracle.json` next to the facts with `replay-facts-export --oracle`). The witness status is
`FAUX` / `MANQUE` (bench), then `PERTE` for two safety nets only: a `replaydiff` loss in a block no
bench measure covers, or a top-level layer that vanishes. Every other `replaydiff` difference
(covered losses, changes, gains) stays in the report for information; `CHANGEMENT` is no longer a
status. The text report prints a `BANC DE VERITE` section per witness BEFORE the `replaydiff`
details; the JSON carries a `verite` object per witness. Rule R-1 needs the base's fallback
registry: the gate builds `cmd/replay-verite` in the base worktree and runs `-registre` (once per
run, not cached: it depends only on the base SHA). A base older than the bench has no such tool —
the registry is then unknown and every new fallback is `FAUX`, as the report says.

### Frontend (`apps/web`)

```bash
make test-web        # vitest run
make test-e2e        # Playwright (needs `make dev` running)
make test-e2e-ui     # Playwright UI mode
# or via npm in apps/web:
npm run test:run
npm run test:coverage
npm run lint
```

Halo 5 images (`apps/web/public/titles/halo_5`) are WebP. To add or refresh one from a PNG
(ffmpeg with `libwebp` on the `PATH`, or `LEVELUP_FFMPEG_DIR`):

```bash
node scripts/convert-halo5-images.mjs [--keep] [--dir <root>] [--jobs <n>]
```

The script converts by family (plates and the wallpaper: lossy quality 85; emblems and thumbnails: lossless, because
the Spartan customizer reads their R/G/B channels as colour zones and lossy chroma subsampling bleeds one zone into
the next), removes each converted PNG (`--keep` keeps them), is idempotent, and prints the weight before and after.
`teams/` and everything under `halo_infinite/` stay PNG. A vitest guard
(`halo5Images.guard.test.ts`) fails if a PNG comes back.

### Local gate before `main` (`gate-push`)

```bash
make gate-push               # golangci-lint ratchet + replay-equiv harness + web typecheck/lint + test baseline, film and DuckDB lanes in parallel (~25 min + ~12 min)
```

Run it ONCE, on the release branch, before the release is merged into `main`. Never before merging a work
branch into `release/vX.Y.Z`: there, the touched packages, one full `vitest` run and the CI are the gate. From
a worktree, `replay-equiv` reads the film park and the originals list of the main repository by itself.

Exception: a display-only change (the diff touches only `apps/web/`, without `lib/api/generated.ts`, plus the release
notes, the journal and the version number) skips `gate-push`. One full local web run (types, lint, `vitest`) is enough
before merging into `main`.

`make gate-push` plays `make replay-equiv` (the replay equivalence harness): the references under
`replay/testdata/equivalence` of the film decoder (read at the version `go.mod` requires) drifted unnoticed
from v8.0.0 until the 2026-10-30 re-freeze because no gate played them. It needs the local film park; to
re-freeze after a proof of equivalence, run `go run ./cmd/replay-equiv -update` from `apps/go-api` with
`GOWORK` pointing at a clone of the decoder (see "Developing a brick"; the clone may sit anywhere on disk, only the
module cache is refused), then publish the decoder's new
version and bump the `require`.

The test baseline plays two lanes in parallel (ADR 0041): the bricks lane (the packages of the published
`halo-infinite-film-decoder` and `halo-api` bricks, played from `apps/go-api` by import path, no DuckDB
dependency — guarded by `internal/archlint/film_lane_duckdb_free_test.go` — checked against
`.ai/baselines/tests_halo-infinite-film-decoder.jsonl` and `.ai/baselines/tests_halo-api.jsonl`) and the DuckDB
lane (all of `apps/go-api`, `-p 1`, checked against `.ai/baselines/tests_pre_migration.jsonl`). The DuckDB lane
sets the duration; `scripts/gate-push.ps1` below runs the two suites one after the other.

On some Windows dev machines, git-bash's linker fails to resolve DuckDB's
`libduckdb_static` when building CGO test binaries (`undefined reference
__emutls_v._ZSt11__once_call`), which breaks the test-baseline step of
`make gate-push` even though the code itself is fine — native PowerShell links
correctly. Validated workaround (documented in
`.ai/HANDOFF_POST_LOT2_V73.md`): run `scripts/gate-push.ps1` instead. It
reproduces the same 4 links (Go lint, Go integration tests, web typecheck, web
lint) but produces the `go test -json` output from native PowerShell, then
hands it to `scripts/check_test_baseline.sh tests --from-jsonl <file>` (consumer
mode — parses the JSONL, does not re-run the suite). CI remains the authority;
this is a local-only fallback for that specific environment quirk.

```powershell
powershell -File scripts/gate-push.ps1
```

### Windows CGO CI lane (`go-test-windows-cgo`)

The CI job `go-test-windows-cgo` (`.github/workflows/ci.yml`) runs on `windows-latest` with `CGO_ENABLED=1` (the
runner provides gcc, no MinGW action). It builds `./cmd/server` (DuckDB linked), then plays `./cmd/server/...`,
`./internal/platform/diskfree/...`, `./internal/platform/filelock/...`, `./internal/filmrun/...` and `./cmd/levelup/...` from `apps/go-api`,
and, still from `apps/go-api` by import path, `internal/decodelock/` and `internal/filelock/` of the film decoder and `himodule/` of the game-files brick: the packages that carry the
`*_windows.go` / `*_win.go` files (clean shutdown, file locks, free disk space, process priority, memory-mapped
module projection). No test behind the `gamefiles` or `research` tags is played: the game is not installed on the
runner. It triggers on `release/**` pushes, on pull requests to `main` (the only pull requests this workflow receives). Windows runners are expensive:
working branches and `main` pushes skip it. The budget is 15 minutes. It is the authoritative gate for
Windows-only behaviour; the Linux jobs never compile these files. To replay it locally (PowerShell, from
`apps/go-api`, gcc on the `PATH`): `go build ./cmd/server`, then the three `go test -count=1` calls above.

### Disk hygiene (`disk-hygiene.ps1`)

Go only trims entries unused for 5 days, and only when a command reuses that same cache: a
dedicated `GOCACHE` left behind when a lot closes never shrinks, and neither do the gate work roots
kept in session scratchpads or the temporary folders an interrupted `go` command leaves in `%TEMP%`.
`scripts/disk-hygiene.ps1` gives that space back. It **simulates by
default**; nothing is deleted without `-Apply`.

```powershell
powershell -File scripts/disk-hygiene.ps1                    # simulation: what would be freed, worktree report
powershell -File scripts/disk-hygiene.ps1 -Apply             # real pass (what the scheduled task runs)
powershell -File scripts/disk-hygiene.ps1 -Lot <lot> -Apply  # lot closure: deletes go-build-<lot> and golangci-<lot>
```

- Scope: `%LOCALAPPDATA%\go-build-*` and `golangci-*` (not the default `golangci-lint`),
  `%USERPROFILE%\gocache-*`, `C:\*-gocache`, session folders under `%TEMP%\claude` (a UUID under a
  project folder, or a 12-digit id under `%TEMP%\claude\s`), Go temporary folders directly under
  `%TEMP%` (`go-build<n>`, `go-build-<name>`, `go-link-<n>`, `b<n>-build`), `C:\t\*`. Never `data\`, a
  worktree, `.git` or the module cache.
- Thresholds: dedicated cache idle 48 h; shared cache emptied by `go clean -cache` above 25 GB;
  session folder whose transcript and content are idle for 72 h (a 12-digit session has no
  transcript under its name: only its content counts); inside an active session, `gate_work*` /
  `gocache*` / `golangci*` / `parc*` idle for 24 h; Go temporary folder in `%TEMP%` idle for 72 h;
  `C:\t\*` idle for 72 h. Age = the most recent write anywhere in the tree.
- Safety: no deletion while a `go`, `compile`, `link`, `*.test`, `golangci-lint`, `gate`,
  `replay-*` or `levelup*` process runs (report only). `-Lot` refuses a cache written in the last
  10 minutes. A tree containing a junction or link is never deleted, only reported. A folder that is,
  or contains up to 3 levels down, a git repository or worktree (a `.git` folder or file) is never
  deleted, even under `C:\t`: it is listed as "git repository or worktree: kept", in simulation and
  with `-Apply`. Registered worktrees are reported, never removed.
- `-TmpRoot <folder>` replaces `C:\t` as the swept root (default unchanged); meant for trials on a
  throwaway tree, with `-Scope Tmp`. `-GoTempRoot <folder>` does the same for `%TEMP%` with
  `-Scope GoTemp` (Go temporary folders only).
- Log: `%LOCALAPPDATA%\levelup-disk-hygiene\disk-hygiene.log` (free space before and after, every
  deletion and refusal; `ALERTE` below 60 GB free).
- Scheduled task `LevelUp-disk-hygiene`: daily at 04:00, current user, not elevated, `-Apply`.

---

## Environment variables

| Variable | Purpose |
|----------|---------|
| `LEVELUP_REPO_ROOT` | Data repo root (auto-detected if absent) |
| `LEVELUP_API_PORT` | Go API port (default `8000`) |
| `LEVELUP_DEMO_MODE` | Demo mode (used by the test targets) |
| `LEVELUP_NOTIFY_VERSIONS` | Set to `1` to enable version notifications in prod |
| `DISCORD_WEBHOOK_URL` | Discord webhook (overrides `app_settings.json`) |
| `CGO_ENABLED` | Must be `1` for any DuckDB-touching build/test |

---

## Data paths

```
data/
  warehouse/metadata.duckdb         # referentials (maps, playlists, medals)
  warehouse/shared_matches_v2.duckdb # shared matches/medals/events/aliases
  warehouse/shared_pve.duckdb       # Firefight stats
  players/{gamertag}/stats.duckdb   # per-player enrichment
  players/{gamertag}/archive/       # Parquet archives
db_profiles.json                    # player profiles (multi-title)
app_settings.json                   # app settings
.env.local                          # Azure tokens / secrets
```

See [ARCHITECTURE_V6.md](ARCHITECTURE_V6.md) for the full data model.
