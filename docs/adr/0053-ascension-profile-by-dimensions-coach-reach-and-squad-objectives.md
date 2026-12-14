# ADR 0053 — Ascension: a profile by dimensions, a coach with reachable targets, squad objectives

Status: accepted (2026-12-13), implemented on `feat/ascension-refonte` (release 8.4.0).
Amends: ADR 0014 (progression V2), ADR 0015 (player profile V1), ADR 0020 (coach and the Prestige bridge).
Relates to: ADR 0006 (derived indicators), ADR 0019 and ADR 0026 (INSERT-only writes, `_latest` views), ADR 0024
(LUSR v2), ADR 0040 (labels resolved in the language of the request).

## Problem

The Ascension section had four tabs (Profile, Objectives, Training, Achievements) and judged a player against his own
past: a six-axis radar built from the components of the rating, with no reference to the people he actually plays
against. The coach read that radar, and many of its suggestions could not be followed: the objective model had no
measure the server could count, or the target was out of reach, or its unit was wrong. The squad objectives were
evaluated only when a button was pressed, and the block that showed them was folded away. The film measures
(accuracy per weapon, isolation, equipment, distances) were not used by any of it.

## Decision

### The profile

- **D-1 — Six dimensions, a catalogue of measures.** `internal/analysis/playerdims` is pure (no read, no language, no
  title). `Catalog()` lists every measure with its key, dimension, direction (`HigherIsBetter`), unit and source (`all` =
  the match sheet, `film` = the derived film tables). The dimensions, in presentation and tie-break order, are
  `shooting`, `survival`, `duels`, `teamplay`, `objective`, `resources` (`AllDimensions`). A title serves the measures
  its capabilities cover (`service/ascension.definitions` and the family gates `families`: a capability key, never a
  slug); a dimension with no measure is not served.
- **D-2 — A position is a rank among the humans of the same match.** For each match of the window, the player's value is
  ranked in percent among the human players of that match who have the measure (`RankPosition`: 100 = best, 0 = last,
  50 = median, ties at the mean rank, a "less is better" measure inverted, no rank under `MinPopulation` = 2 players);
  the position of a measure is the mean over the window, and the position of a dimension is the mean of the positions of
  its measures. Bots never enter a population. The reference served with a measure is the mean of the other humans over
  the same matches. Computed at read time: no table, no cache.
- **D-3 — Absence is not zero.** A match where a measure could not be read has no observation. The one counted zero is
  the film usage family: a human with no usage event in a match whose film is read counts zero for the bonus, equipment, shieldless-kill and revenge measures (shared fragment `sqlfrag.SQLFilmUsage`), so a
  pick-up count is not biased upward (`TestDims_UsageSansLigneDeJoueurCompteZero`, `TestDims_ArmesDePuissanceZeroMesure`).
  The shield recharges and the two duel measures are read on the usage rows themselves: a missing row stays "not
  measured", because a player with no shield track cannot be told from a player with zero recharges.
- **D-4 — Windows and scope.** Windows: 30 days, 90 days (default), season, 12 months; the measures never reach back
  further than `MaxLookbackMonths` (12). Under `MinMatchesForProfile` (30) matches in the window, the selection widens to
  the last `WidenedMatchCount` (50) matches within 12 months, and says so (`Widened`); under 30 matches in all, the profile
  is "under construction". A scope (`all`, `ranked`, `social`) restricts every part of the profile to the matches of that
  kind; the kind is decided by storage with the project's playlist predicate. The next-tier block reads the matches of the
  window in every scope: it describes the rating, not the scope.
- **D-5 — Strengths, work-ons, type.** A measure needs `MinMatchesPerMeasure` (20) measured matches to have a position.
  Strength: position >= 65; to work on: position <= 35; otherwise a trend of 10 points or more against the previous window
  of the same length (inside the 12 months) makes it "improving" or "declining"; the level wins over the trend; at most 3
  of each side, the farthest from 50 first; an empty list is a valid result. The profile type is the label of the highest
  dimension, ties broken by the order of D-1. A `Style` measure (the distance of kills and of deaths) has its own position
  but enters neither its dimension, nor the strengths, nor the work-ons: being closer or farther than the others is
  neither good nor bad. Constants are named in `playerdims/types.go`.
- **D-6 — Evolution, weapon distances, next tier.** The six dimensions are also served as a history of slices of the
  window (`HistorySliceCount`: at most 6 slices on 30 and 90 days, 12 on season and 12 months, each slice holding at least
  20 matches on average, none under two slices). The Shooting detail serves the kill distance per weapon (median,
  interquartile range, kill count; `analysis.WeaponKillQuartiles`). The next tier is, on the ranked playlist the player
  played most, the gap in CSR points to the next sub-tier (`nextRankedTier`; nothing at the top, nothing when the value
  contradicts the announced tier) and, for the rating, the gap to the next LUSR sub-tier with the components where the
  player would gain most, read on the matches of the window only (`progression/lusrread`; the components read are bounded
  by the window: `TestDims_ComposantesLUSRBorneesALaFenetre`). One rule decides the next LUSR tier (`skill.NextSubTier`).
- **D-7 — The formulas of the rating do not change.** The LUSR and the performance score keep their formulas; the CSR is
  read as stored (ADR 0006, ADR 0024). The profile reads them, it never recomputes them.

### The validity guard

- **D-8 — A new measure is served only with a favourable verdict.** A measure marked `Guarded` in the catalogue is read
  but served only when `playerdims.Served` finds a verdict with `Kept` (`validity.go`, one dated entry per measure). The
  test of a verdict (`CheckValidity`, run by `levelup ascension-validity` on a COPY of the shared database, read-only) has
  two parts on the population of one title: the correlation between each player's mean over even matches and over odd
  matches must be at least `ParityCorrelationMin` (0.4) over at least `MinPlayersForValidity` (3) players; and the sign of
  the win-minus-loss gap must be the same for every player who has at least `MinMatchesPerOutcome` (5) wins and losses. A
  measure with no entry is dropped like one with an unfavourable verdict.
- **D-9 — Verdicts recorded.** The share of deaths while outnumbered (`outnumbered_death_share`) failed (parity
  correlation -0.934) and is not served. The shield at the start of a lost duel (`lost_duel_shield`) and the share of
  isolated kills (`isolated_kill_share`), written next to the usage summary by `analysis/duelfacts` (columns of
  `match_usage_players`, revision `UsageLevelUpRev`, catch-up `levelup backfill-usage-summary`), have no verdict: the
  replay park is at an older schema, so they are not measurable yet and are not served (`TestProfile_MesureNouvelleEcarteeSansVerdict`).

### The coach

- **D-10 — Measurable objectives only.** An objective model exists in the catalogue, and a metric in the synthesis
  grammar, only if the measure provider can count it. A closed list ties each profile measure to the component and the
  metric of its objective (`coach_advisor.measureTargets`); a measure absent from it keeps its place in the profile and gets
  no proposal (`ProfileMeasureSupported`). The catalogue and the grammar are walked by a test
  (`TestCatalogueEtGrammaireSontMesurables`); every step of a predefined arc must point to a model of the catalogue
  (`TestArcsPredefinis_ChaqueEtapeADesModeleAuCatalogue`).
- **D-11 — The coach reads the profile.** Each measure of `to_improve` becomes a signal (`SignalsFromProfile`); two
  measures that command the same component and metric give one signal, the strongest. The reason served is the measure and
  its reference. The column `coach_proposal.radar_axis` now holds the dimension key.
- **D-12 — Reachable: 3 to 12 hits out of 20.** A proposal is emitted only if its target was reached by the player at
  least `ReachMinHits` (3) and at most `ReachMaxHits` (12) times in his last `ReachUnits` (20) units
  (`prestige.Reach.Acceptable`, shared with the squad coach). Below 3 the target is out of reach, above 12 it pushes to
  nothing; with fewer than 20 units the maximum keeps the same proportion. The unit is a match for a threshold model over a
  window of matches or of sessions, and a slice of the model's window in days (7 by default) otherwise; a unit with no match
  counts as a miss. The proof (hits, out of) is stored with the proposal and served with it. The test follows the direction of the metric (D-26).
- **D-13 — A made-up target is a value, bounded.** A model fabricated by the coach carries stretch ratios; they are turned
  into values in the unit of the metric (the player's mean over his measured units times the ratio), bounded by the
  scale of the metric: the maximum (`prestige.MetricCeiling`) for an "at least" target, the minimum
  (`prestige.MetricFloor`: 1 percentage point for a fraction, half a metre for a distance) for an "at most" target, whose
  stretch ratios are the inverses of the configured ones (`stretchRatios`); a bounded target that is no harder than the
  mean is not emitted (`TestSynthesized_*`, `synth_target_at_most_test.go`).
- **D-14 — A proposal is not repeated.** A dismissed proposal does not come back for `DismissedCooldown` (14 days); a
  suggestion or an arc that was accepted is not proposed again while its objective or arc is running (draft or active; an
  arc counts while it is not finished); once the objective is over (reached, expired, abandoned) or unreadable, it can come
  back (`repeat.go`, `service_generate_repeat_test.go`). Two consecutive steps of a predefined arc never repeat the same
  model at the same target (`TestArcsPredefinis_EtapesConsecutivesDistinctes`).
- **D-15 — Follow-up.** An admin tab reads the fate of the proposals (funnel, one row per measure, share set aside by the
  reach rule, `GET /admin/monitoring/coach-tracking?title=&period=30d|90d|12m`); the tuning tool reports the same count
  (`prestige-tuning-analyze --tracking-period`). The judgement of the reach filter is stored only when it differs from the
  last one stored for the player and the model.

### Direction of a target and calibration

- **D-26 — "At most" targets.** The direction of a target belongs to the METRIC, not to the objective: it is read from the
  measure catalogue (`prestige.MetricDirection`: a measure with `HigherIsBetter` false is "at most"; any metric that is not
  a profile measure is "at least"), so the profile and the objectives cannot contradict each other and no column is added to
  stored objectives. Everything that reads a target follows it: the evaluation of a threshold (`thresholdReached`; an "at
  most" target is never reached on an empty window), the reach proof (`Direction.Reached`), the stretch of a target
  (`StretchFor`: baseline over target), the percentile that caps the tier (`targetPercentile`), the progress served and drawn
  (`Direction.Progress`, `direction` in the objectives of `ascension/progress`) and the journal line ("Target reached: N",
  with its own wording for "at most"). A cumulative "at most" target is refused: a sum never goes down, so it would hold from
  the start (`validateCreateRequest`, `validateTemplateTargets`). The catalogue file may declare `direction`; it is checked at
  load against the direction of the metric, and the four tiers must be strictly increasing for "at least", strictly
  decreasing for "at most" (`TestValidateTemplateEntry_Sens`). Two models use it: the distance to the nearest teammate and the
  damage per kill (the metric `damage_per_kill` is also allowed in the synthesis grammar).
- **D-27 — Calibrated tiers.** The targets of the models added for film measures were set on a read-only copy of the shared
  database: the heroic tier must be reached 3 to 12 times out of 20 by the median player, the other tiers follow a strictly
  monotone scale. The measurement, per model, and its limits are kept in an annex of the work (the median is taken on
  players with at least 10 measured matches, per match as an approximation of the mean over 3 sessions).

### Squad objectives

- **D-16 — Read does not write.** `GET /squads/{id}/challenges` computes the progress of every member from the common
  matches and writes nothing. The evaluation that writes (success, points) runs after each member's synchronisation
  (`prestige.RunPostSyncHook`, `EvaluateSquadChallengesForUser`). The evaluation route and its button are gone.
- **D-17 — Success is decided by the enrolled members.** An objective is reached when every participant ENROLLED in it has
  reached the target, with at least one enrolled (`squadSucceeded`, `squad_success.go`: the single rule read by the credit,
  the running view, the evaluation and the screen). A roster member who did not enroll keeps an indicative progress, blocks
  nothing and is not credited.
- **D-18 — One credit per member and objective.** Success credits each enrolled participant one `squad_challenge` event of
  the tier chosen at enrolment (heroic by default) with the squad multiplier, through the conditional write
  `PrestigeRepo.EmitEventOnce`, so that two members' synchronisations running at the same time, each with its own service,
  credit once (`TestSquadCredit_TwoServiceInstancesCreditOnce`, `TestSquadCredit_NoDoubleCredit`). A failed write is retried
  by the next evaluation; unreadable participants credit nothing. A prestige level gained through squad points is announced
  to each credited member: the credit carries the member's xuid and the notifier is resolved by it, so a level gained by one
  member is never announced to another (`TestDeferredNotifier_NiveauDUnAutreMembre`, `TestPrestigeBundle_MemberNotifierResoutParXuid`).
- **D-19 — Reach by session.** The reach rule (D-12) applies to squad suggestions. For a CUMULATIVE model the unit is the
  common session (the matches of the whole roster grouped by `analysis.ComputeSessions` with the project's session gap),
  with a per-session target equal to the per-member target divided by the number of sessions the squad typically plays over
  the objective's duration (`squad_reach_session.go`); a hit is a session where every member reaches it. Other models stay
  per match. The proof served carries its unit (`match` or `session`).
- **D-20 — Squad orientation in the same six dimensions.** The orientation and the bias of the suggestions read the
  dimensions of each tracked member through the profile service (`SquadProfileProvider`), not a second computation; the
  work-on dimension is the lowest at or under 35, the strong one the highest at or over 65.

### Streak bonus, journey, notifications

- **D-28 — The title of a synchronisation.** A synchronisation started from the interface runs under a context without
  title; the follow-up after it (progression, coach proposals, objectives) takes the title of the request or, failing that,
  of the synchronised profile (`syncTitle`, set on the context of the job), never the default title, which would read and
  write another title's database (`TestStartDeltaSync_PostSyncPorteLeTitreDuProfil`).

- **D-21 — The streak bonus is credited, in its own event.** On success of an objective, an arc or a squad objective, the
  player receives in addition round(base x (multiplier - 1)) points, the multiplier being the largest of his unbroken
  streaks, in a separate `streak` prestige event, once per success: the source id carries a prefix (`challenge:`, `arc:`,
  `squad_challenge:`) under the uniqueness of `EmitEventOnce`. The base event keeps its amount; the amount announced before
  success is the base. A failed streak read or write is logged and leaves the base credit intact (`streak_bonus.go`,
  `TestStreakBonus_*`).
- **D-22 — The journey is read-only.** `GET ascension/journey` is a union at read time of streaks, records, milestones,
  finished objectives and arcs, tiers earned, prestige levels and the finished game challenges; it adds the 12-month rating,
  the weekly prestige split by source, the calendar and the next milestones. No table is added; a source that fails removes
  its block after a warning, the page is served partial (`TestJourney_SourceEnPanneRetireSonBloc`). The journal writes
  "Target reached: N" for a finished objective; the value actually reached is not kept.
- **D-23 — Notifications open their journal line.** Three categories are emitted after a synchronisation: an objective
  reached, an arc finished, a prestige level gained, each with the search parameter `evenement=<kind>:<id>` towards
  `ascension/parcours` (`api/wire/prestige_notifier.go`, de-duplicated). The counters of the game's own challenges open the
  game-challenge section (`evenement=defi`). The "objective completed" notification is no longer emitted
  (`TestPostSyncNeverEmitsObjectiveCompleted`).

### What is removed

- **D-24 — The old profile.** The package `progression/profile`, the route `GET .../profile`, its handler, port and type
  are deleted. Its readers moved: `progression/lusrread` (the rating, its next sub-tier and trend for the coach, and the
  performance per component for campaigns and the squad orientation) and `service/ascension` (the activity calendar). The
  improvement campaign remains, shown as the "current focus".
- **D-25 — The tabs.** `/ascension` serves Profile, Progress, Journey and Tactics; the old addresses redirect with their
  search parameters.

## Known limits

- **Two film measures are not served** (D-9) until the replay park is regenerated and the guard gives a verdict.
- **Calibration rests on small samples** (D-27): the models on flag grabs (4 players), power-weapon kills per pick-up (5) and
  equipment use (11) are still estimates; the power-weapon tiers above the second are out of range for the median player;
  bonus and power-weapon values are whole numbers, so two near targets give the same hits; the equipment-use measure can
  exceed 1 although its label says "share". The reach of the coach (20 last units) is checked in production on real profiles.
- **No cumulative "at most" model exists** (D-26): a sum cannot go down.
- **Film coverage**: measures from the film reach back 12 months and are served only for matches whose film is read; the
  window shows the number of matches measured. Coverage in production is not measured by this work.
- **Demo**: the demo has no film; its profile is built on the match sheet, the statistics and the objectives.
- **The reached value of an objective is not stored** (D-22): the journal cannot say how far a finished objective went.
- **Positions are among the humans of the matches the player played**, not among all players of the title.

## Guards

`playerdims`: `TestCatalog_MesuresNouvellesGardees`, `TestServed_MesureGardeeSansVerdictEcartee`, `validity_check_test.go`,
`window_test.go`, `scope_test.go`, `history_test.go`, `rank_test.go`. `service/ascension`: `TestProfile_MesureNouvelleEcarteeSansVerdict`,
`scope_test.go`, `journey_service_test.go`. `profilerepo`: `TestDims_ComposantesLUSRBorneesALaFenetre`, `dims_validity_test.go`.
`coach_advisor`: `TestGenerateProposals_Reach_Bornes`, `TestProfileMeasureSupported_ListeFermee`, `profile_signals_test.go`,
`synth_target_test.go`, `synth_target_at_most_test.go`, `service_generate_repeat_test.go`. `prestige`: `TestArcsPredefinis_ChaqueEtapeADesModeleAuCatalogue`, `TestArcsPredefinis_EtapesConsecutivesDistinctes`,
`TestMetricDirection_SuitLeCatalogueDesMesures`, `TestValidateTemplateEntry_Sens`, `evaluator_direction_test.go`, `service_direction_test.go`,
`service_squad_success_test.go`, `service_squad_credit_test.go`, `service_squad_credit_concurrent_test.go`,
`squad_reach_session_test.go`, `streak_bonus_test.go`. `platform/duckdb/prestige`: `TestCatalogueEtGrammaireSontMesurables`.
`api/wire`: `prestige_notifier_test.go`, `TestPostSyncNeverEmitsObjectiveCompleted`. `api`: `TestDemoFeedsEveryAscensionPage`
(tag `integration`). `cmd/levelup`: `cmd_ascension_validity_test.go`.
