# ADR 0047 — Scoring revision and replay at startup

Status: accepted (2026-11-08); implemented in the KPI revision work of the same date (steps K1 and K2, reviewed in K3).
Source: decisions D14 and D15 of the KPI revision plan.
Relates to: ADR 0024 (LUSR v2), ADR 0026 (append-only tables and `_latest` views), ADR 0013 and ADR 0016 (single writer
per player database), ADR 0009 (expvar counters).

## Problem

The performance score and the LUSR are computed from formulas and parameters held in code. When a release changes one of
them, the stored history of every player was computed with the old formula and stays that way until someone reruns the
computation by hand. Before this ADR, that rerun was a manual tool.

## Decision

- **D14 — One stored revision per player.** Two constants name the revisions of the two formulas
  (`PerformanceScoreRev`, `LUSRRev` in `internal/sync/skill/scoring_revision.go`). `skill.ScoringRevision()` composes them
  into one value. Each player database stores the last value whose full recomputation succeeded in `sync_meta`, under
  `skill.SyncMetaScoringRevision`. A stored value different from the binary's value triggers a full recomputation. Nothing
  is noted until that recomputation has succeeded.
- **D15 — No on-screen indicator, one release-note line.** The recomputation runs in seconds and shows nothing in the
  interface. Each release that changes a formula adds one line to its release notes. No compaction is added.

## Mechanism

- `MatchRecomputer.ApplyScoringRevision(ctx, rev)` in `internal/sync/match_recomputer.go`:
  1. reads the stored revision through a read connection (`OpenReadForQuery`); equal means no work;
  2. runs the full recomputation through `exclusionRecomputes.Do`, which guarantees that a recomputation requested
     after the call has finished, even when another request absorbed it;
  3. only on success, takes the player writer lease and stores the new revision with `SetSyncMeta`;
  4. invalidates the player read caches.
- `internal/service/scoringrevision` runs one pass at startup, player by player, for each title that declares the LUSR
  capability. A player whose recomputation fails keeps its old revision and is retried at the next startup; the other
  players are not held back. Counters: `scoring_revision_appliquee_total`, `scoring_revision_a_jour_total`,
  `scoring_revision_erreurs_total`. The task is a background task of the server, excluded in demo mode.
- A player profile with no player database file is skipped with an Info log. The database is not created.

## Partial failure

`batchComputePerformanceScores` returns its write error after the cleanup and the summary, instead of `nil`. A match that
fails during the LUSR replay (state load, computation, score write, state persist) is counted, and the replay returns
`ErrPartialRecompute`. A match whose solver does not converge is not such a failure: the outcome depends on the match
inputs, so a retry would fail the same way and the revision would never be stored. Before reaching that classification the
computation falls back once on the same match without the kills and deaths observations (ADR 0024, amendment 2026-11-09);
only a second non-convergence is logged, counted apart (`skipped_not_converged`) and gets no new score. `ApplyScoringRevision` stores nothing on any error, partial included. In the interactive path
(`RecomputeAfterExclusion`), a partial replay is logged as a warning and the user action still succeeds, as before this ADR;
the pending flag stays set, so a repeated request recomputes.

## Known limits

- The fingerprint test (`TestScoringParametersMatchRevision`, package `sync`) hashes the numeric constants and weight tables
  of the skill configuration and of the performance score, and the default parameters of the TrueSkill 2 engine that are
  exported. Literals inline in other files are not hashed (the victory-score table of the composite rating, the team weight
  floor of the solver, unexported constants of the shadow and shared-access files). **A change of logic without a change of
  number is not detected: the maintainer must bump `PerformanceScoreRev` or `LUSRRev` by hand.**
- A profile that has a player database but no xuid is skipped and counted as an error: the recomputation joins on the xuid, would find no match and would clear every score. Its revision is not stored, so it is reported again at each start.

## Consequences

- The first startup after the release that changes a formula recomputes every player with a database once. Desktop
  users see a few seconds of background work.
- A later startup with the same binary does nothing for a player whose revision matches.
- Changing a formula or a parameter without bumping the revision is a review failure, enforced by the fingerprint test
  for the hashed parameters and by the delivery checklist for the rest.

## Amendment 2026-11-15 — performance score of the objective chains and Spartan life at 229 (release v8.2.0)

**Relates to** — the Decision above (one composed revision, one recomputation) and the fingerprint test.

Both revisions rise in the same release: `PerformanceScoreRev` = `perf-2026-11-15b` and `LUSRRev` = `lusr-2026-11-15`. This is
one recomputation, not two: `ApplyScoringRevision` compares the single composed value `skill.ScoringRevision()` with the one
stored per player, and one `recompute` replays the performance scores and the LUSR together. Test
`TestMatchRecomputer_ApplyScoringRevision_DeuxMonteesUnSeulRecalcul` proves it (two components change, the notes are written
once more, not twice).

**What changed.**
- The performance score of the `arena_objectif` and `ranked_objectif` chains. The `objective_participation` metric (award
  points per minute) leaves their weight profile, which keeps the 13 combat metrics (sum 0.92). The objective and the team's
  support graft onto the combat score through the pure package `internal/sync/objectiveblend` (symmetric weighted mean, mid-rank
  percentiles against the player's own history in the same mode family, `α_obj` = 0.12 + 0.38 × share of the team objective,
  `α_sout` = 0.38 × share of the team support, sum capped at 0.50). Rows come from one query per player over both teams
  (`LoadObjectiveTeamRowsForPlayer`), which also serves the full replay; Halo 5 and a match without `match_objective_stats`
  have no facts, the metric is absent and the score is the combat score. When the same-family reference is under `MinFamilyMatches` and the window of all objective matches serves instead, `O_sout` keeps only the rank of the support share: the support rate per minute is not comparable across families. `PerformanceScoreRev` went to `perf-2026-11-15b` for this rule (same fingerprint: logic only), so a database that stored `perf-2026-11-15` recomputes once.
- `games.DefaultEffectiveHpToKill` 225 → 229 (and `effective_hp_to_kill` of the Halo Infinite title), measured on the
  "damage taken" counter of 1 614 films: 229 in 99.6 % of the lives without shield recharge, stable from October 2024 to
  November 2026 and across the playlists. The relative performance score is unchanged by it (its percentiles are scale
  invariant: 2 matches out of 684 differ, by rounding); the LUSR composite is unchanged beyond a player's first matches, where
  its reference is the absolute P80; the displayed Efficiency and Resistance shift by about 2 %. The value is written once, in
  `config/titles/halo_infinite/constants.toml` [damage_model]: the web reads it from `/bootstrap` (nothing is shown before it
  loads), Go through `games.EffectiveHpToKill(slug)`, the LUSR and the diagnostic tool through the same resolver. The Go
  constant `games.DefaultEffectiveHpToKill` survives only as the fallback of an unwired resolver (commands outside the
  server, tests of other packages) and a test equals it to the TOML; an archlint guard forbids any other numeric literal
  225 or 229 in untested Go and TypeScript code, and in any displayed text (feature dictionaries, i18n manifests, `fields.toml`,
  server messages): those carry the `{{HP}}` token, substituted from the title value (web `substituteHpToken`, Go
  `games.SubstituteHPToken`), except mentions qualified "Halo Infinite".

**Hashed parameters.** The fingerprints hash the value LOADED from the title TOML (`TestScoringParameters_LEmpreinteSuitLaValeurDuTOML`), not the Go constant. The performance fingerprint now covers the objective blend settings (`AlphaMin`, `AlphaMax`,
`SupportSlope`, `MinFamilyMatches`) and `narrative.ObjectiveSupportFragWeight`. The fingerprint does not see a change of logic
without a change of number (the rank rule, the choice of the reference series, the support columns table): the maintainer bumps
the revision by hand.

**Measured effect** (copy of the local parc, 684 objective matches of tracked players): median change +0.6 point, 90th
percentile of the absolute gap 11.8, 32 % of the matches change tier (35 / 50 / 65 / 80); the other chains do not move.

## Amendment 2026-11-30 — one full recomputation at startup, the post-sync stores the revision (release v8.3.0)

**Relates to** — the Mechanism above (one stored revision, one recomputation) and ADR 0050 D-9.

At the first startup of a version that changes a formula and a time played, the startup pass replayed the notes
while the cycle of the same player was already running, then the post-sync of that cycle replayed them again
because the publication of the replays had changed the time played: two full recomputations (about 2 minutes of
write bursts each, on 2026-11-30).

- **The post-sync replay also replays the revision.** Step 1.585 of the post-sync (`runPendingScoringReplay`,
  `internal/sync/lusr_full_recompute.go`) fires when the replay mark is set OR when the revision stored in the
  player `sync_meta` differs from `skill.ScoringRevision()` (titles that carry the LUSR only, like the startup
  pass). After a complete replay it stores the revision (`writeScoringRevision`, the same write as the startup
  pass) and then clears the mark if it read one. A failed or partial replay stores nothing and keeps the mark.
  The check that decides between the light and the full post-sync (`runConditionalPostSync`) also counts a
  different revision (`hasStaleScoringRevision`); without it a player with no new match would skip the step.
- **The startup pass defers its notes step when a cycle of the player is in flight.** The port
  `ScoringRevisionPlayers` gains `SyncInFlight(titleSlug, player)`, wired on the sync gate (watcher and HTTP
  cycles) and on `AutoSyncScheduler.CycleEnVol` (auto-sync cycles, seen even without a watcher). In flight, the
  notes step is neither applied nor an error: outcome `Deferred`, an Info log, the counter
  `scoring_revision_differee_total`, the stored revision untouched. The campaigns step runs as before. If the
  cycle fails before step 1.585, the revision stays different and the next post-sync, or the next startup, replays.
  Without a cycle in flight nothing changes.

**Known limit.** The check is a reading at an instant. A cycle that has not yet opened its list of players (or
that starts just after the check) is not seen, and the notes are then replayed twice, as before this amendment.
What verifies it: `scoring_revision_differee_total` at 1 and a single complete burst series in the log of the
next startup that changes a revision.

## Amendment 2026-12-06 — the replay yields the player lease between its bursts

The full replay (startup pass, exclusion, post-sync step 1.585) and the incremental LUSR step of the post-sync yield
the player writer lease between their write bursts and resume it before the next one (`skill.WithBetweenBursts`, ADR
0013 amendment S.1b), so that the persistence of a cycle is not blocked for minutes. The long-work turn of the player
(`playerhold.Hold`) stays held for the whole replay, so two replays of the same player that take the turn never
interleave (limit: the Halo 5 live sync post-score hook does not take it, ADR 0013 amendment S.1b). A refused
resume stops the replay as a partial one: no revision and no mark move. The writes of a complete replay are unchanged.
