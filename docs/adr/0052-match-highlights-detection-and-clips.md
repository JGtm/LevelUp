# ADR 0052 — Match highlights: detection, per-match files, and rendered clips

Status: accepted (2026-12-06), implemented on `release/v8.3.0`.
Relates to: ADR 0036 (reads by scope), ADR 0046 (media identity is the content hash), ADR 0047 (a revision, replayed at
startup), ADR 0044 (deployment profile and capabilities), ADR 0045 (desktop shell), ADR 0051 (the 3D replay scene),
ADR 0019, ADR 0022 and ADR 0026 (INSERT-only writes, `_latest` views).

## Problem

A match replay holds every kill, medal, score action, position and shield value of every player, but nothing says which
minutes are worth watching. Medals alone miss most of it (a close finish, a 1-versus-3 recovery, a long shot with no medal),
and a list of moments is only worth opening if it leads to something watchable: a video clip, rendered by the 3D replay
scene, in the first-person view of the player who made the play.

## Credit

The idea comes from **csstat**, a private CS2 statistics project (no licence file; its `docs/highlights-pipeline.md`
describes the pipeline): find the best moments of a match, score them, bound the clip, merge neighbouring moments, render
the clip. Only the idea and the approach are used; no code was copied. The grouping rule follows its principle: the delay
tolerated before the next act is stretched by the value of the previous act (`ActValues` in
`internal/analysis/highlights/params.go`). Three further ideas were adopted on 2026-12-06: the render queue grouped by
match, the animated clip thumbnail built like the capture thumbnails, and a longer lead-in before a clutch or an objective.
Everything is written again in Go and React, for Halo.

## Decision

### Detection

- **D-1 — A pure detector, one file per match.** `internal/analysis/highlights` has no I/O, no SQL, no film decoder and no
  title package import. `internal/service/highlights` translates the replay document into its `Input` (medals and score
  actions become classes) and writes **one gzip JSON file per match**, under the `highlights/` sub-folder of the replay
  artifacts directory (`PathResolver.HighlightsPath`, short match id). Nothing is written to a database, so the ART bug does
  not apply. The detector runs for **every named player of the film**, not only the followed ones; a player with nothing
  notable gets an empty list; bots get none.
- **D-2 — What makes a moment.** A chain of one player's acts (kills, objective acts) becomes a moment when it carries at
  least one signal. Signals, strongest first, with their weight in `DefaultParams`: clutch (100); series of 2 or more kills
  (50, plus 15 per extra kill up to 3 extra); skill or style medal, reactions excluded (50); kill at 50 m or more (50);
  mode medal (30); an act that scores or a notable objective act in the last minute of regulation or in overtime (30);
  scoring act in the last minute of a close game, not a clutch (30); precision weapon kill or precision medal (20); kill at
  30 m or more (20). A shield at zero (10, only with a series or a securing objective act) and a very tight gap (5, breaks
  ties, creates nothing) only add to a moment that already exists. A lone kill with no signal is not a moment. Weights
  only order four tiers: their gaps carry no other meaning. Distance comes from the two positions, the weapon from the last
  shot of the killer on the victim in the 2 seconds before the kill; a distance that cannot be measured is never read as
  a close shot.
- **D-3 — Chains, merging, ranking.** The value of an act (kill 10, headshot +3, long shot +8, +15 or +22 at 30, 50 and
  60 m, low shield +4 or +10, flag capture 40, flag return 12, carrier stopped 15, flag steal 6, zone take 5, zone secure 8,
  vehicle destroy 12, vehicle hijack 8) only stretches the delay to the next act: 6 s, times 1.25 from value 30, times 1.5
  from value 50, capped at 12 s. A chain also ends when the player dies or a round opens. The window of a chain is 3 s before
  its first act and 2 s after its last, cut at the player's death. Two moments of a player whose starts are less than 12 s
  apart, or whose windows overlap, merge into one while the merged window stays within 20 s (strongest nature, signals
  united, best score plus 5). A player keeps at most 5 moments, best score first, oldest first on a tie, with no filling
  below. A moment identity is stable from one recomputation to the next as long as its anchor act does not move.
- **D-4 — A score that cannot be trusted reads as no score.** When the replay has no resolved origin
  (`Coverage.OriginResolved` false and no `OriginMs`), the score layer is dated on an unadjusted clock and its steps are
  shifted by an unknown amount. `Input.ScoreUntrusted` then turns off every score reading: clutch, tight finish, very
  tight gap, the scoring part of the end-of-time signal, and the score and counters shown at the moment. Signals that do
  not read the score are kept. (`TestScoreNonFiable_*`.)
- **D-5 — A revision, recomputed by catch-up.** `highlights.Revision` (4 on 2026-12-06) is stored at the head of every
  file with the file form version (3). A file is stale when it is missing, has another form or revision, or is older than
  its replay artifact. The revision rises with every change of a value of `DefaultParams`, of a rule of the package, or
  of a class table of the caller; `TestRevisionTientLesParametres` freezes the parameter table by fingerprint and fails
  when a value changes without a new revision. It does not see a change of rule with no change of number: the revision is
  then raised by hand. A file is written when a replay artifact is stored (`Set.Project`), and a startup task catches up the
  stale ones, one artifact at a time (a replay weighs 5 to 60 MB unpacked), newest first, waiting while a heavy job is
  advised against. Without the `highlights` title capability nothing is read or written (Halo 5: a clean refusal).
- **D-6 — Calibration on the owner's own votes.** A signal enters the model only if it improved the result on a ground truth:
  139 votes ("good", "so-so", "none") given by the project owner on candidate moments of 12 of their own matches. The bar
  (decided 2026-11-15) is: among the top 3 moments of each match, at least 70 % voted good; among the moments voted good, at
  least 80 % found. The recorded results of 2026-11-30 are 89 % and 77 %, then 80.3 % after the merge rule. The votes are in
  `internal/service/highlights/testdata/verite_terrain.json`; `TestVeriteTerrain` replays them on local replays and skips
  without them (CI). Calibration is on one player's taste and on a small sample: it ranks, it does not prove.

### Clips

- **D-7 — The clip window.** Rules of `clipWindow.ts`, in order: a moment longer than 20 s keeps the 20 s that hold the most
  acts (earliest on a tie); the clip stops at most 1.5 s after the first death of the followed player that follows the last
  act; a clutch or an objective starts 3 s earlier, without exceeding 20 s or the start of the film; a clip lasts at least
  8 s, the missing time shared before and after, a side that the film refuses passing its share to the other. The columns
  and totals of the tables use the same bounds (`clipDuration.ts`). The scene renders in first person, 1080p, at 30 or 60
  images per second, in high definition.
- **D-8 — The queue renders one clip at a time, grouped by match.** Requests are persisted (`clip_queue.json`) and survive a
  restart; asking twice for the same moment has no effect; there is no cap of clips per match. A new clip is inserted behind
  the last clip of its match, so the scene of a match opens once. The queue waits, in this order, for: a game running,
  replays being regenerated, a synchronisation, a 3D preparation, the scene starting, then a free disk below 2 GB. A game or
  a 3D preparation that starts during a render abandons it: the clip goes back to the head of the queue and does not count as
  a failure. A render that stalls three times fails; so do a moment that no longer exists in the highlights and a failed
  3D preparation. Nothing is ever deleted automatically; a warning shows above 10 GB of clips (adjustable).
- **D-9 — A clip is a library media.** The MP4 is stored as a media of the library (ADR 0046: identity is the content hash,
  one media per content), origin `replay_3d_clip`, attached by hand to the match, carrying the moment id and the player whose
  view it shows. It is dated at its moment in the match. The thumbnail is built by the same pass as the captures; the served
  view of a ready clip carries its address, and the Highlights tab shows it with the capture thumbnail component (still at
  rest, animated on hover and focus). A moment already in the library is adopted as ready, with no render.
- **D-10 — Dismissing a moment is a vote.** Deleting a clip from the library writes a "none" vote of the owner on its moment
  (`highlight_moment_votes_history`, INSERT-only, read through `highlight_moment_votes_latest`, written through the social
  persister with a CHECKPOINT: ADR 0022, ADR 0026). The Highlights list stops showing that moment, unless a live clip of the
  same moment, player and match exists: making the clip again brings the moment back, without a contrary vote. The filter
  runs after the scope cache, so dismissing a moment rebuilds nothing. A failed read of the votes leaves the list whole.
  The vote also stores the window of the dismissed moment (`window_start_ms`, `window_end_ms`, replay axis, read from the
  highlights file when the clip is deleted). A moment whose anchor act (`anchor_frame` in the file) falls inside that window
  stays dismissed even if a detector revision gave it another identity; a vote stored without a window (earlier votes, or a
  moment already gone from the file) keeps the exact-identity rule. Amended 2026-12-13: a rendered clip stores its moment's window
  in the library (`media_files.clip_window_start_ms` / `clip_window_end_ms`, shared_social), so a dismissal whose moment a
  revision removed from the file still gets a window from the clip; the file window wins when both exist. A moment carried by a
  live clip stays listed even when another dismissal's window covers it.
  The dismissals feed the calibration (`levelup calibrate-highlights`): each current one (view `_latest`, no live clip of the
  moment) is poured into `testdata/verite_terrain.json` as a **negative** (`negatifs`: anonymous match and player keys, window
  on the match clock when the vote has one). The key table (`M31` to the real match, `J02` to the real player) is a local
  file under `data/titles/<slug>/highlights_calibration/` (`PathResolver.HighlightsCalibrationTablePath`), never versioned;
  the command is idempotent and prints no real identifier. `TestVeriteTerrain` counts a moment the detector still proposes on a
  dismissed window as an error.
- **D-11 — Where it exists.** The title capability `highlights` (`halo_infinite`) gates detection and the list. Clips need,
  on top, the deployment capability `RenderClips`, held by the `desktop` profile only, and the 3D replay enabled in the
  settings; the web reads `can_render_clips`, never the profile. On the `demo` profile and on the hosted site no clip route
  is mounted (404), the queue is not bound, and no web element for clips is shown (`TestMountClips_*`); the highlight
  computation task is cut in the demo too. The demo's nginx `X-Frame-Options: DENY` only matters to the same-origin
  frame that the rendering page uses, which the demo never opens: it stays as is.

## Known limits

- **Bomb**: no signal. The film layers (`bombEvents`, `bombArmings`, `bombCarries`) are read by no code of the detector, and
  they carry no score action, so the score action table cannot reach them. On the author's machine only 9 of 1,457 replays
  hold them: too little to set weights on real data.
- **Skull**: only the carrier stopped counts as an act (like at flag). The ball control action falls every second of a
  carry and the pick-up is not a standout fact; neither is an act. 7 of 1,457 replays hold the skull layer.
- **Vehicles**: only the two Ghost actions are acts; the replays carry the same actions for other vehicles.
- **Medal classes**: the medal category table is frozen (read on 2026-11-30, never read from the database at run time) so
  that a revision always gives the same file. A comment of that table names a fingerprint test of it that does not exist:
  a recategorised medal is not caught, the revision must be raised by hand.
- **Calibration**: one player's votes, 12 matches; the signal table is not tuned per film, and a long shot is kept even for
  a sniper (the votes did not support dropping it).
- **A clip is the view of one player** and exists only on the desktop, where the game is installed.

## Guards

`params_test.go` (`TestRevisionTientLesParametres`, weights in tiers), `detect_untrusted_test.go`, `detect_merge_test.go`,
`truth_test.go` (local), `clipWindow.test.ts`, `service/clips` queue tests (`TestRequest_GroupeParMatch`,
`TestRequest_AucunPlafondParMatch`), `service/highlights/scope_rejected_test.go`, `service/media_delete_clip_test.go`,
`api/clips_mount_test.go` (routes absent outside the desktop, including from the loaded `demo` profile),
`service/bootstrap_capabilities_profile_test.go` (`TestClipsOffered`).
