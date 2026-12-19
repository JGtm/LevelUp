# ADR 0050 — Match kickoff: one source order, one write, one catch-up

Status: accepted (2026-11-18), write side and readers implemented on the same date.
Relates to: ADR 0019 and ADR 0030 (writes go through `internal/persist`), ADR 0013 and ADR 0016 (single writer per
database, short writer bursts), ADR 0026 (ART-safe write forms), ADR 0047 (revision replayed at startup), ADR 0006
(per-minute rates read the time played).

## Problem

The kickoff of a match (`match_registry.real_start_time`, the instant the game clock of the first round starts) was
written by five writers: an estimate at sync time (computed twice, once for the registry and once for the time played),
a report from the replay document on the local cooking path only, and three offline commands with direct `UPDATE`s
(`cmd/backfill_t0`, `cmd/backfill_t0_film`, `cmd/backfill_time_played`). A seven-value `t0_quality` column decided
between them, without any reader. The time played of every player (`match_participants.time_played_seconds`) was
computed once, at sync, on the estimate, and never again when the replay brought a better kickoff.

## Decision

- **D-1 — One source order, decided in one place.** `timeline.ResolveKickoff` (`internal/analysis/timeline/kickoff.go`)
  is the only function that decides a kickoff: `film` (the `t0FilmMs` the replay document publishes, taken as given,
  no detector replayed), else `api` (the existing estimate from the arrivals of the players present at the start, one
  call to `ComputeT0`, refused when negative or above its 120 s threshold; its thresholds stay private to it), else
  unknown. Halo 5 has neither a replay nor arrivals: its kickoff is unknown, with no title branch. The replay value is
  checked against the match window itself (no invented threshold): a value below zero, or beyond the match duration
  when it is known, is refused like a replay that publishes none, logged and counted (`kickoff_film_hors_bornes_total`).
- **D-1b — What the replay says, in three states** (`sync/kickoff.Film`). PRESENT and publishing a kickoff: source
  `film`, the document's value. PRESENT and publishing none (or an out-of-window one): the film says there is none, the
  next source decides. ABSENT (never generated, purged by retention) or UNREADABLE (locked, being replaced, damaged):
  nothing new is known; a match whose stored source is `film` keeps its stored kickoff and source (the registry is not
  rewritten) and its players' time played is still computed on that stored kickoff, so a formula change reaches it;
  any other match resolves normally. An UNREADABLE replay on a match stored `film` or unknown also counts as a failed
  match for the revision (not stored, retried); an ABSENT one does not. During a catch-up the stored state is read under
  the writer of the batch, so a publication that wrote `film` between the file read and the burst is seen and kept.
- **D-2 — The source is stored next to the value.** New column `match_registry.real_start_source` (`film`, `api`, NULL =
  unknown), added by migration `shared_registry_real_start_source_v1` (column added, table not rebuilt). The column is
  born right: the same step sets `film` on the rows already reported from a replay (`t0_quality = 'film_movement'`), one
  parameterised `UPDATE` per match, so that the first catch-up keeps them when their replay is gone; it then recreates
  `v_match_full`, whose `SELECT mr.*` is frozen at creation. The estimate outcome (single arrival, spread arrivals,
  rejection) is a log line and a counter (`kickoff_source_*_total`, `kickoff_estimation_*_total`), never stored. These
  counters are WRITE flows: they move on a sync insertion or a plan the persister wrote, never on a dry run nor on a
  catch-up that finds the database already right.
- **D-3 — The time played follows the stored kickoff.** `sync/kickoff.Resolve` resolves the kickoff, then computes each
  player's time played with the unchanged formula (`timeline.ComputeTimePlayedFor`, truncation included) on that
  kickoff (`timeline.GameplayTimeline`: unknown kickoff = the window starts at the match start). A player whose arrival
  is unknown, or whose window is empty, keeps its last stored value (for an unknown arrival, the API value, never
  recomputed).
- **D-4 — One write.** Outside the sync insertions, only `persist.KickoffPersister` writes the kickoff, its source and
  the time played: one match per transaction, one `UPDATE … WHERE match_id = ?` for the registry and one per changed
  player, under the shared writer the caller holds, and only for values that differ from the database (a second pass
  writes nothing). The callers are:
  - the sync, which sets the values on the rows BEFORE their insertion (`kickoff.ApplyToRows`, no `UPDATE`), and the
    OpenSpartan import through the same function;
  - every replay publication through `replayartifacts.Deriver` (local cooking, worker deposit, desktop regeneration
    queue, on-demand generation and the admin "build the replay" action, which go through the worker deposit entry, and
    the derivations catch-up): the match state is read in the read segment, and the writer is acquired only when
    something changes. The offline `levelup backfill-replay` pass does not derive: `levelup backfill-kickoff` follows it.
- **D-5 — One catch-up, gated by a revision of the shared database.** `kickoff.Backfill` recomputes every match of a
  shared database in batches, each batch in one short writer burst; it is idempotent, so an interrupted pass resumes by
  running again. At startup, `kickoff.ApplyRevision` runs it when the value stored under `kickoff_revision` in the
  shared `sync_meta` differs from `timeline.KickoffRev`, and stores the new value only after a complete pass without
  failure. It runs inside the startup scoring task (`service/scoringrevision`), before the player notes, for each
  title that task walks (titles with the LUSR capability). A PARTIAL catch-up (some matches failed,
  `port.ErrSharedRevisionPartial`) leaves the revision unstored, logs an error with the count and one example match,
  counts it (`scoring_revision_base_partagee_partielle_total`), and the player notes still run: one failed match does not
  hold a whole title. Only a catch-up that could not run (database or writer unavailable, a batch that could not be read)
  holds the player notes of that title for that startup. A replay whose match is not in the registry, or a match that
  vanished between the list and its batch, is not a failure (logged, counted, the derivation is marked). The command
  `levelup backfill-kickoff` runs the same function, with a `--dry-run` that lists the gaps without writing.
  Amendment (2026-11-23): an unreadable replay no longer holds the revision. It is resolved as an absent replay (a match
  stored as `film` keeps its value, the others fall through the fixed order to the estimate, then unknown), counted
  (`kickoff_artefacts_illisibles_total`, the report) and logged once per pass with the counts, so a damaged file does not
  rerun the catch-up at every startup; only a failed WRITE keeps the revision unstored. The resolution order and the
  parameters are unchanged, so `KickoffRev` does not move. The catch-up reads the kickoff from the artifact's header file
  (`<short8>.meta`, which the artifact writer keeps; `t0FilmMs` follows the tracks in the document, so the first bytes of the
  file never reach it) and falls back to one full read when the header is missing, stale or older than the field, completing
  the header on the way (not in `--dry-run`); same value either way.
- **D-6 — The notes replay once, and the revisions are bound.** `PerformanceScoreRev` and `LUSRRev` move to
  `2026-11-18`: on the first startup, the kickoff catch-up runs, then every player's notes are replayed once. Both
  scoring fingerprints hash `timeline.KickoffRev` (`TestScoringParametersMatchRevision`): changing the kickoff revision
  without moving the two scoring revisions fails.
  Amendment (2026-11-22): the kickoff the replay publishes is read on the game clock (film decoder v1.5.0), so the
  stored value of a replayed match changes. `KickoffRev` moves to `kickoff-2026-11-22`, `PerformanceScoreRev` to
  `perf-2026-11-22` and `LUSRRev` to `lusr-2026-11-22` (same two-fingerprint rule, no parameter of their own changes):
  the first startup runs the kickoff catch-up, then replays every player's notes once.
  Amendment (2026-11-24): the match window that accepts or refuses a kickoff published by the replay is bounded by the
  longer of the registry duration and the longest time played of the match's HUMAN players (`timeline.MatchWindowSeconds`,
  `DurationUnreliable`): the registry duration is sometimes plainly wrong (21 s for a 7-minute match) and refused a correct
  kickoff. "Plainly wrong" means the time played exceeds the duration by more than `DurationMismatchMarginSeconds` (10 s; the
  smallest excess of a real case on the reference base is 30 s): a bot, or a player one second over, does not make a correct
  duration wrong. On such a match the stored time played (the API's) is
  kept, not recomputed on a window that short. A stored `film` kickoff kept because the replay is absent or unreadable is
  checked against the same window (outside it: refused, counted, the match falls through to the estimate). The
  publication of a replay re-resolves the matches it writes under the write segment (the read segment only decides
  whether to take the writer), so a catch-up that wrote in between is not overwritten by a stale plan. The kickoff
  counters of the sync and import paths count when `persist.SharedPersister` actually inserts the match registry row
  (`persist.OnMatchInserted`, installed at boot by `kickoff.InstallCounters`): the batch carries the resolved kickoff
  (`domain.KickoffObservation`, part of the write journal), so a resubmitted match, a re-import or a failed write is not
  counted twice or at all, and a batch replayed from the journal is counted. `KickoffRev` moves to `kickoff-2026-11-24b`, `PerformanceScoreRev` to
  `perf-2026-11-24b` and `LUSRRev` to `lusr-2026-11-24b` (same rule: no parameter of the scores changes).

- **D-7 — One reading, for every reader.** `timeline.ForMatch` (`internal/analysis/timeline/build.go`) is the only rule
  that reads a stored kickoff: a known kickoff = the chronology starts from it; an unknown one (`nil`: Halo 5, a refused
  estimate, missing data) = the chronology starts at the match start and the gameplay duration equals the match duration.
  The write side (`GameplayTimeline`), the builders of per-match timelines (`BuildTimelinesFromPlayerMatches`,
  `BuildTimelinesFromSquadRows`), the match page (`service.matchViewTimeline`: header, event realignment, Dominance
  binning, "Overtime" flag), the squad history rows and the match events source all go through it. On the SQL side two
  fragments in `platform/duckdb/sqlfrag` carry the same rule: `SQLT0Ms` (the kickoff, NULL = unknown) and
  `SQLGameplayDurationMs` (match duration minus kickoff, floored at 0), read by the squad query, the "Overtime" flag of
  the history and the LUSR loader. No reader replaces an absent kickoff by `0`, no reader chooses between two durations:
  the four competing durations of the audit (registry duration, API playable duration, "duration minus kickoff"
  recomputed on the spot, the median of the players' time played) are one gameplay duration, truncated to the second
  like `MatchTimeline.GameplayDurationSeconds` (so a header can differ by one second from the value it served before, which
  subtracted a truncated kickoff). A time played that is absent stays absent (no fall-back to the match duration in the
  per-minute rates, no fall-back to the API playable duration on the home page).
  The match header serves it as `gameplay_duration_seconds` (it was `playable_duration_seconds`, a misleading name: the
  value already was the duration minus the kickoff). The web reads the header only (`header.t0_ms`, one reading of an
  absent value: `matchKickoffMs`): the replay window no longer prefers the document's kickoff to the match's, since the
  match's already is the replay's when the match has one. The replay publication of the lead-share window refuses a
  document kickoff outside the match window like the resolution does (`timeline.FilmWithinMatch`).
- **D-8 — The API playable duration has no reader and no writer.** `match_registry.playable_duration_seconds` is no
  longer inserted by the sync, the OpenSpartan import or the demo corpus, no longer read, and its backfill scope
  (`--playable-duration`) is gone. The column stays in the table (see the known limits).
- **D-9 — A published time played that moves a note marks the player; the notes replay once at the next sync.**
  Measured on a copy of the workstation database (1 457 matches whose kickoff comes from a replay): the replay
  kickoff differs from the arrival-based estimate by a median 5.1 s, a 5th percentile of -12.7 s, a 95th percentile of
  39.5 s and a maximum of 154.9 s (907 matches by 5 s or more, 461 by 10 s or more). Performance and LUSR were then
  replayed with the estimate-based time played on the 20 matches of one player with the largest gaps (47 to 76 s):
  the displayed performance (rounded to the point) changes on 12 of 20 matches, by up to 4.6 points, and the displayed
  LUSR on 5 of 20, by up to 2.5; on 40 matches with gaps under 3 s it changes on 2 of 40, by 0.9 point at most. So the
  limit is not harmless. The kickoff persister, in the transaction that writes a changed time played, sets one mark per
  tracked human player whose time played moved by 5 s or more, and, when the stored duration of the match is corrected,
  one per tracked human player of the match whatever their own time played did (the caller supplies the tracked players,
  `kickoff.Suivi`; a mark for a player without a profile would be a `sync_meta` row that nothing reads) (a player's weight in the notes is time played over
  duration, so the duration moves every player's notes) (`sync_meta` of the shared database, key
  `scoring_replay_pending:<xuid>`; value = the instant it was set plus a set counter, different at every set, empty once cleared; `persist.ScoringReplayMarkKey`).
  The replay publication, the truncated-duration repair and the `levelup backfill-kickoff` command set marks
  (`kickoff.PersistMarked`, `Options.MarkReplay`; the command is followed by no scoring revision, so each marked
  player's next post-sync replays the notes). The startup revision catch-up (`ApplyRevision`) does not, since the scoring
  revision that follows it replays every player. Post-sync step 1.585
  (`scoring_replay`, after the replay publication of the same cycle) reads the player's mark, replays performance and
  LUSR in full (the pass of a match exclusion), then clears the mark only if it still holds the value it read, so a
  publication that lands during the replay keeps its mark. A failed or partial replay keeps the mark. A mark for a player nobody follows is never read: it costs one `sync_meta` row for that player. A player with a
  mark gets the full post-sync even when no match was inserted. A regeneration of the whole fleet marks each affected
  player once, and each is replayed once. The 5 s threshold is the measured sensitivity (about 0.08 performance point
  per second of gap), not a derived constant: changing it is a new measurement.

## Guard rails

- `archlint/kickoff_write_guard_test.go`: no `UPDATE` of `real_start_time`, `real_start_source` or `time_played_seconds`
  outside `internal/persist/kickoff_persister.go`; no insertion of these columns outside the sync insertion
  (`persist/shared_persister.go`) and a dated exemption list (demo corpus, Halo 5 roster rebuild); the names
  `t0_quality` and `film_match_start_ms` appear nowhere outside the migrations; the same persister alone updates
  `match_registry.duration_seconds`, `end_time` and `end_time_utc` (the truncated-duration repair,
  `levelup backfill-durations`: the match is re-read from the API, and nothing is written when the re-read duration is
  still shorter than the game).
- `archlint/kickoff_read_guard_test.go`: `real_start_time`, `playable_duration_seconds`, `t0_quality` and
  `film_match_start_ms` are named only by the two fragments, the resolution (`sync/kickoff`), the persister and the
  migrations, plus a dated exemption list (the table definition of a fresh database and its test fixture);
  `archlint/no_raw_real_start_offset_test.go` keeps the kickoff expression in `SQLT0Ms` alone. Web:
  `lib/replay/matchKickoff.guard.test.ts` (one replacement of an absent kickoff by zero, `matchKickoffMs`).
- `timeline.TestKickoffParametersMatchRevision`: the estimate thresholds, the source order and the replay window rule
  are fingerprinted per `KickoffRev`; changing one without a new revision fails.
- Unchanged and still green: `archlint/no_raw_real_start_offset_test.go`, the anti-ART guards of
  `internal/sync/no_art_patterns_test.go`, `TestScoringParametersMatchRevision`, the dated `OpenReadWrite` allowlist (the
  three removed commands leave it, the new command enters it).

## Known limits

- `t0_quality`, `film_match_start_ms` and `playable_duration_seconds` were left in the table at first: DuckDB refuses
  `ALTER TABLE … DROP COLUMN` on `match_registry` (primary key, indexes, dependent views) and a rebuild was not taken
  for a column name. They are dropped by `shared_registry_drop_kickoff_dead_columns_v1`, which reuses the table-swap
  rebuild of the integrity columns (no UPDATE or DELETE, one transaction, cardinality, column, constraint, index, view
  and content fingerprint guards before the COMMIT); it runs after `shared_registry_real_start_source_v1`, which reads
  `t0_quality` to seed the kickoff source, and the canonical `mv_player_matches` no longer cites the playable duration.
  The values of the three columns are erased with them; nothing read them.
- A match without a replay keeps the estimate, which on old matches can sit in the first seconds of a countdown of about
  twenty: their per-minute rates stay slightly low. No typical value is invented.
- The time played keeps its truncation to the second, and a player whose presence is known but whose window is empty
  keeps the stored value: both are the formula of the sync, unchanged.
- A replay publication that changes a time played after the notes were computed makes them stale; they are replayed
  once, at the end of the player's next sync (D-9), not at the publication itself.
  Amendment (2026-11-30): the post-sync that reads this mark now also stores the scoring revision, and the startup pass
  defers its own notes step when a cycle of the player is in flight, so a startup that changes both a formula and a
  time played runs one full recomputation instead of two (ADR 0047, amendment 2026-11-30).
- A WAL batch written by an older binary and replayed after the upgrade inserts a kickoff without its source; the next
  revision change or `levelup backfill-kickoff` fills it.
