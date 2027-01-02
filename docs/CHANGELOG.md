# Changelog

All notable changes to this project are documented here.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

> French version: [FR/CHANGELOG.md](FR/CHANGELOG.md)

## [Unreleased]

## [8.4.1] - 2027-01-02

### Fixed
- **Match page without a captures folder** — on a new installation where no captures folder had been scanned yet, every match page showed "Part of this match could not be read". The online demo was affected too.

## [8.4.0] - 2027-01-02

### Changed
- **3D replay** — scene taken from the current branch of Hindsight (llampwall). Over eight maps, a first opening takes 21 s on average, against 25 s with 8.3.4, and going back to a match already seen takes as long as before.
- **Film decoder v1.13.1** (replay schema 177) — decoding 28% faster, films from old versions of the game read, overtime, damage amounts, creator of each projectile. An older replay still plays; it is upgraded when generated again.
- **Cosmetic kill effects in 3D** — off by default.
- **Graphics caches of the Windows app** — 512 MiB for each of the two caches, reduced in steps so that they are never emptied at once.

### Added
- **"Solo" and "Hide" mute sounds** — those of hidden players, in 2D, in 3D and in exports.
- **Halo Infinite still downloading** — the 3D says so and holds the matches until it is done, instead of failing.

### Fixed
- **Excluded matches** — a match removed from the statistics no longer counts anywhere: Home, Synthesis, Time series, Squad, Career, medals, citations, Tactical, Ascension and comparison leave it out right away, and it comes back everywhere when restored. Its own page stays available, and a teammate's exclusion changes nothing on your pages.
- **Excluding or restoring a match** — takes effect right away instead of blocking for up to two minutes. The performance score and the level rating are recalculated in the background, about seven times faster, and the page updates when they are ready.
- **Match page** — "Encounters" and the comparison averages count every match, including the latest ones, which could be missing for up to 60 days.
- **Objects missing from the 3D replay** — opening several matches within a minute went over the server's request limit, and the refused objects were not asked for again.
- **Page frozen by a sortable table** — ticking a highlight to make a clip froze the match page. The fix covers the twelve tables that share the same sorting code: highlights, leaderboard, career encounters, Ascension profile and administration.
- **Flag actions** — grabs, captures, returns and assists are almost all in the replay (over 26 matches, 40 of 99 captures missing before, 2 now).
- **Scoped aim** — it ends when a hit taken or a weapon switch interrupts it.
- **Weapon pads** — a mere preview no longer counts as an available weapon.
- **Numbers in the interface language** — every number outside the charts uses the decimal separator of the chosen language ("1,50" in French), on all pages, in the replay, in tooltips and in notifications.

### Security
- **Windows shell** — zbus 5.19.3 and 6.12.0 (RUSTSEC-2026-0752; Linux-only code, never compiled in the Windows application).

## [8.3.6] - 2026-12-30

### Fixed
- **Coach objectives** — an accepted objective now shows in the current objectives; those accepted earlier come back at the next sync.
- **Autopilot** — no longer suggests an objective with an impossible target.
- **Session and match times** — shown in the device's time zone everywhere, as in the match history.
- **Accuracy, Trends and Time series** — no more cut-off or overlapping labels, numbers or axis names when space is tight; in Trends, the unit is in the row name and the background checkerboard is gone.
- **Tactical** — the outlines of named zones stop at the edge of the plan.
- **Match page** — the rank stays in the collapsed bar on a narrower window.
- **Charts** — axis numbers follow the interface language, axis names are no longer cut off at the top or unreadable in the dark theme, and charts that count things no longer show half steps.
- **Session comparison** — the compared session no longer runs past the right edge of the window, and the support gauges stay readable.
- **Squad** — with four players, accuracy role names and session names are shown in full, the player-by-map grid stays readable, and the FDA marker is back in place; when no objective is proposed, the message gives the real reason.
- **Career** — the XP chart legend shows the player's gamertag instead of "You".
- **Media** — the toolbar menus show their full text.
- **French interface** — one tone everywhere: the app addresses the user as "tu".
- **Battle pass on Home** — the reason for missing data is given in the interface language.
- **Halo 5 best accuracy** — a match with more hits than shots counted no longer sets a record above 100%.

### Security
- **Windows shell** — zbus 5.19.2 and 6.11.1, zvariant 5.15.2 (RUSTSEC-2026-0724, 0740 and 0741; Linux-only code, never compiled in the Windows application).

## [8.3.5] - 2026-12-21

### Fixed
- **Player colors in "Squad orientation"** — in the Squad objectives block, each member's dot now uses the color that player has on the rest of the page, and the legend names each player. The squad's own dot uses the text color.

## [8.3.4] - 2026-12-21

### Added
- **Teammates without a profile appear across Squad** — every block shows their matches with the squad. Only the performance rating and the rank stay empty ("—", with a tip) until all their matches are synced. An administrator (the desktop user is one) syncs all their matches in one click, choosing how far back the history goes; new matches then sync automatically, and the session stays on its own player.

### Changed
- **"Synced" instead of "tracked"** — every screen now says a player, a friend, a teammate or a game is synced, the word that tells what LevelUp does: it keeps their matches up to date.
- **Clear messages on Squad** — the list of "not loaded" messages is gone. While the app is busy, for example recomputing ratings after a player is added, the page says the data is updating and retries every 5 seconds; a real failure shows one sentence asking to reload the page.
- **No made-up rating** — a player without a performance rating no longer gets one derived from their K/D; the squad score uses rated players only.

### Fixed
- **Empty blocks while ratings are recomputed** — a page waits for the current write burst instead of failing, at most 10 seconds in total.
- **Default player of the desktop app** — the profile of the account signed in on the computer, no longer the first one in alphabetical order.
- **Gamertags containing "_" or "%"** — no longer matched to another player.

## [8.3.3] - 2026-12-20

> Maintenance release: build tools and libraries. No feature changes.

### Changed
- **Go 1.27.5** — `go.mod`, the build image and the linter (golangci-lint 2.16.0) move together.
- **Web and Go libraries** — React 19.3.1, TanStack, mediabunny 1.66.8, huma 2.41.0, `golang.org/x/*`; DuckDB stays at 1.5.6.
- **Web tests** — vitest 5.1.2 and jsdom 30.1.3: a file sent by a test now carries its real content (it used to be the text "undefined").
- **Dead web code removed** — about forty declarations and eleven files without a reader; knip 6.57 replaces versions that reported nothing, and a deliberately unused export now proves the check works.

### Security
- **Windows shell** — tauri 2.13.1, which brings `glib` 0.22.11 (GHSA-wrw7-89jp-8q8g; Linux-only code, never compiled in the Windows application).

## [8.3.2] - 2026-12-20

> Fix to the replays of the longest matches on the hosted site, and security updates of the web build tools.

### Fixed
- **2D replays of the longest matches** — the remote worker now sends the replay gzip-compressed: replays over 16 MiB of JSON were refused (HTTP 413) and the match stayed without a replay. The server caps both the bytes received (16 MiB) and the decompressed size (80 MiB), processes one upload at a time, and still accepts an uncompressed upload from an older worker. A replay refused for its size ends the job with its reason (`artifact_too_large`), without automatic retry.

### Security
- **Web build tools** — vite 8.4.4, cross-spawn 7.1.2, minimatch 11.0.19, semver 6.3.2 and 7.8.6; `npm audit` reports nothing more for `apps/web`.

## [8.3.1] - 2026-12-19

> First published version of the 8.3 series: no 8.3.0 was released.

> The film decoder moves to v1.6.1 (`SchemaVersion` 127, replays generated two to three times faster, about 45 % heavier), after v1.5.0 (`SchemaVersion` 126): reloads, the time spent moving, headshot and perfect marks, eight more objective kills, kickoff read on the game clock and truer scores are read and the web side types them (earlier in the release, v1.4.1, `SchemaVersion` 125: hits, damage in points, the flag return gauge and the seats of the film's table); on screen, the replay page is rebuilt around three layouts (Standard, Cinema, Full frame) with a richer player card, Tactics gains the "Opposing respawns" reading and the plan view in the map thumbnails, the "Plan" background becomes the default, and the named zones are cut to the plan.

### Added
- **Ascension rebuilt (ADR 0053)** — tabs Profile, Progress, Journey and Tactics; a profile in six dimensions, each measure ranked in percent among the human players of the same matches, computed at read time; levers taken from the weights of the LUSR; `progression/profile` and `GET .../profile` are removed.
- **Measurable coach and squad objectives (ADR 0053)** — a suggestion is emitted only if its target was reached 3 to 12 times over the last 20 units; a squad objective is won when every enrolled member reached it, credited once per member; the streak bonus is a separate `streak` event.
- **Notifications** — at most three per sync, the rest filed under one line; the automatic sync (V2) now emits the after-match notifications.
- **Accuracy block and body zones** — accuracy, headshot share and body zones per weapon, stored with the per-weapon accuracy, caught up at startup by revision (`levelup backfill-weapon-accuracy`); zones need a replay at schema 156 or later.
- **Replay in 3D (ADR 0051) and highlights with clips (ADR 0052)** — in the Windows app; the "Satellite" map images are published with the map backgrounds.
- **`levelup import-matches`** — imports matches into the shared database by identifier.
- **Film decoder v1.12.2 (`SchemaVersion` 157)** — replays of an earlier schema stay readable, without the newer layers.
- **Windows installer builds** — `make desktop-installer-quick` and `make desktop-refresh` to test without a full installer; the shell is compiled once for both installers.
- **Replay: the Spartans' spoken lines** — a text bubble on the player who speaks (2.6 s, fading in and out), a voice icon, the lines in the feed (a "Voice lines" filter), and the voice itself when the replay sound is on (a "Voice of the lines" setting, in the Sound section). Only spoken lines are shown (the cries are not), grouped in five families (enemy spotted, shields, squadmate down, praise, others) and filterable by frequency (all, without the most frequent, rare only); text and voice follow the interface language (French in French, English elsewhere). The settings sit in the Players, Feed and Sound sections of the View panel, the presets cover them, and the bubbles can be pinned to quick access. 519 lines with a French voice (7.6 MB); the English voices are to be received, until then the English lines show without a voice and without a voice icon. Command: `chatter-build` (`docs/COMMANDS.md`). Replays generated before the builds that name the lines have none.
- **Replay: reloads and movement in the player card** — the "Gestures" section gains two lines, "Movement, total time" and "Reloads", shown only when the film has read them; "estimate" (movement time) or "minimum" (reload count) is said when the film did not show everything.
- **Replay: headshot and perfect marks in the feed** — an elimination line carries a headshot icon and a perfect-kill icon, read from the game's own counters (paired in the order of time).
- **Replay: eight more objective events in the feed** — kills of a flag returner, kills while returning or carrying the flag, kills of a stronghold defender or attacker, kills of the enemy VIP, VIP assists and kills as the VIP. The kills fold into the elimination line of the same killer and the hover tip lists them; the feed filter covers them.
- **Replay: objective rings reserved for objective actions** — rings on the map open only for captures, secures, grabs, returns, steals and detonations; an objective kill no longer opens one. A new decoder action does not open a ring until it is named.
- **Replay: turrets follow their vehicle, more shots read** — a mounted turret is attached to its carrier vehicle, and the shots read at any rank of a frame show more shots.
- **Replay: generate a missing replay on demand** — on a match with no replay, a "Generate replay" button on the replay page and in the match page header, for the desktop app and the development machine (bootstrap capability `can_generate_replays`, false on the hosted instance). `POST /players/{player_slug}/matches/{match_id}/replay/generate` (202) puts the match in the regeneration queue (one film at a time, ten requests at most, resumed after a restart); `GET /players/{player_slug}/matches/{match_id}/replay/generation` returns its state. The film is downloaded with the token of the page's player, never someone else's; an expired film marks the match as "film gone".
- **Tactics: opposing respawns** — a new "Opposing respawns" reading on the Tactics plan: each named zone is tinted by the share of the opposing respawns that fall in it when the team holds the chosen zone, with the gap in points from the unconditional split, and bars compare the two (route `POST /players/{slug}/tactical/{map_id}/reapparitions-adverses`); below 3 matches or 20 respawns a dotted block shows the two gauges. The "Maps played" thumbnails show the plan view (the rendered thumbnail when a map has none), and the named zones are cut to the plan image's alpha on the Tactics plan and on the replay's named-zones layer, whichever background is shown (`lib/replay/planMask`). The "Background" (Plan / Render) pill is back on the Tactics plan and shares the replay's preference; the default is Plan.
- **Replay: respawn probability layer** — `GET /matches/{match_id}/replay/reapparitions` drawn in the canvas of the 2D replay (shared by every frame of the page): while a dead player's countdown runs, the named zones tint by probability, the first three carry their share, a ring around the death cross empties to the respawn, then the actual spot is locked by brackets with `X respawned in Zone, Nth choice` and everything fades after about 3 s; a legend sits on the plan. One switch in "View" › "Players" ("Respawn probability", on by default, loaded only when on), following Solo and Hide (the probability belongs to the dead player). `unavailable` is an absent layer, never an action offered for nothing. Zones come joined by `volume_index` to `/replay/callouts`; the tint is cut to the map's plan image like the named zones, whichever background is shown, and left whole on a map without a plan view (`clipMask`, wired to `clipToMapPlan`). The route also serves the candidate points once (`points[{x, y, zone_index}]`) and, per sample, their probabilities (`samples[].points_p`, a zone's probability being the sum of its points): weighted discs drawn over a light tint, with a "Drawing" choice in "Lives" (Zones and points by default, Zones, Points).
- **Replay: three layouts** — the replay page is split into Standard, Cinema (key `T`) and Full frame (key `F`), chosen by icons at the right of the playback bar (`ui/ReplayFrameButtons.tsx`; the page header no longer carries a layout selector). One canvas mount (`ui/frames/ReplayStage.tsx`) serves the three, so switching reloads neither the map nor the feed; the layout returns to Standard on every match change and nothing is stored. Cinema takes the width of the app body; Full frame covers the browser window without the app navigation and without native full screen, and Esc returns to the layout it came from (a menu, the card window or the drawer closes first). No switch is accepted during a video export. The browser full-screen button stays a separate gesture that combines with any layout (from Standard it first enters Full frame, which closes with it).
- **Replay: Standard layout** — a page of bounded width (1200 px of content, centred): header with back, match title, the score banner in the centre and the link to the match page; the map on the left and a 360 px column on the right holding the teams as rows (name, shield and health in two bars, weapon, grenades, equipment, K / D / A, a respawn countdown instead of the bars when dead), then the kill feed. The row of the watched player unfolds (weapons with ammo, grenades, equipment charges). The playback bar and the zoom control are unchanged apart from the layout icons.
- **Replay: card row in Cinema and Full frame** — `ui/ReplayTeamsRow.tsx` lays `[cards of one side] [score] [cards of the other side]` above the map, across the window width, the watched player's side on the left; each card shows shield and health in two bars, weapon, grenades and equipment, and the watched player's card is outlined. The row is used when the match has two sides and the body is wide enough for the minimum card width (`model/rowLayout.ts`); otherwise the layout falls back to the Standard column and the score moves to the header. Big teams (more than 5 per side, up to 12) get compact cards, two per slot, with name, shield and health only (no K / D / A, weapon, grenades or equipment), in the row and in pairs in the column.
- **Replay: elimination feed over the map** — `ui/ReplayFeedOverlay.tsx`: in Cinema and Full frame, when the card row is placed, the last five eliminations at the instant read sit over the bottom left of the map, most recent at the bottom, without header, background or medals; the pointer goes through them, they are drawn under the end-of-match overlays, and the two oldest lines fade. Option "Elimination feed" in the "View" panel (`replay-show-plan-feed`, on by default, listed only where the feed can be placed); when it is off, these layouts show no elimination feed, since the column is hidden while the row is placed.
- **Replay: one-line playback bar** — `ui/ReplayTransportCompact.tsx`, in Cinema and Full frame: camera, sound, play, restart, ±10 s, time, auto-play switch, compact timeline (`ui/ReplayTimelineCompact.tsx`: elimination marks of every player coloured by the killer's side, media marks, band of the side leading on kills), speed, "Rotated map", zoom − / +, capture, export, layout icons; same shortcuts as the full bar.
- **Replay: camera menu** — `ui/ReplayCameraMenu.tsx` in the one-line bar: "Follow" (a player, or "None") and "Viewpoint" (the list of the first timeline track). The followed player no longer depends on the open card: Follow survives closing or changing the card.
- **Replay: player card in place of the column, or in a window** — in Standard the card replaces the whole column (teams and feed stay mounted, hidden), with a player selector, a "Teams" back button and the last two feed lines under "Kills" with a "Full feed" link; in Cinema and Full frame it opens in a non-blocking window under the clicked card (`ui/ReplayPlayerPopover.tsx`), closed by its cross, Esc or a second click on the same card, while playback, the map, the feed and the bar stay usable. The open player's dot is ringed on the map (also painted in video exports). Esc closes the card before it leaves a layout.
- **Replay: player card read at the instant** — computed from the replay document up to the instant read, bots included, with no new request: state at that instant (shield, health, weapons, grenades, equipment); "Since the start of the match" (KDA by the game's formula, current and best streak, headshots, perfect kills, respawns, current and average life, shields lost, score and rank); "Kills by weapon" (a stacked bar, then a table by weapon class and weapon with instant, share and match columns, in the application's class tokens and labels); "Shots and damage"; "Grenades thrown"; "Pickups"; "Equipment" (taken, used, lost per family, the definitions of the match page grid); "Medals"; "Match totals" (official end-of-match figures); "Moves" (sprint time, jumps). Shots, accuracy, hits, damage, pickups (a lower bound: the film does not show every pickup) and jumps carry an "estimate" mark; shots and damage appear only for a player whose shot reading the document judges sufficient, and score and rank only when the per-action score is complete, the film clock is trusted and, at the end of the match, the sum equals the board score. A value the replay cannot establish has no row: no zero, no placeholder.
- **Replay document: `medalLabels`** — the served replay document carries `medalLabels`, keyed by the film's medal name (`medals[].name`): label per language, description per language, `img` or `sprite` (cut of a sheet) and `difficulty` (rarity) of each medal of the document. It is resolved at read time from the title's reference data (`service/replay_medal_labels.go`, the pattern of the vehicle labels), never written to the stored replay, so no replay is regenerated; a medal the reference does not know has no entry and the reader keeps the film's name. OpenAPI (`MedalLabel`, `MedalDescription`, `MedalSprite`) and the web types are regenerated.
- **Match view: `weapon_class` on frag events** — the frag events of the match context (`MatchHighlightEvent.weapon_class`) carry the class of the frag breakdown (`shoulder`, `sidearm`, `heavy`, `melee`, `grenade`...), the same as the Summary for the same weapon, melee and grenades without a named weapon included. Empty when the class cannot be established: the reader then files the frag as unclassified, never in a guessed class. `openapi.yaml` and the web types are regenerated.
- **Maps: Relief background and relief lines** — `{key}.relief.webp` and `{key}.relief.json.gz` next to each background, `reliefImage` and `reliefData` in the sidecar, `?variante=relief` and `background.relief.json` on the background routes, `mapfond-build --relief-seul`; brick `halo-infinite-map-images` v1.4.0, after OpenSpartan Cartographer (Den, MIT).
- **Replay, Tactics, Terrain occupation: floor cut** — "All", one pill per floor, a height slider; in the replay, "Follow the open player".
- **Replay: two-tone marker outline** — tokens `marker-outline-band` and `marker-outline-rim`, contrast of at least 3:1 guarded under the four visions (4.4:1 measured).
- **Maps: Live Fire rebuilt** — mesh read from the shared module `any/globals/common-rtx-new.module`, wall plan and relief published.
- **Replay: Follow and Hide on the player cards** — each card and row of the team column (compact cards included) shows a Follow target and an eye on hover or focus, always visible when active. Several players can be hidden at once, independently of the open card, until "Show all" (at the head of the team column) or a change of match; the card keeps only "Solo", which hides every other player.
- **Replay: antagonists at the instant** — the nemesis (the opponent who eliminated the watched player most) and the bully target (the opponent the watched player eliminated most), read at the instant from the replay's eliminations: the icons of the match page sit before the two players' names on the 2D map (12 px, team colour, with the count), a pulse marks a change of holder during playback (1.4 s, none on a seek or with reduced motion), and the off-screen arrow carries the icon. A tie leaves the title with its holder; bots count like any player, their eliminations coming from the film since the database feed carries none. The timeline of the Standard layout shows one icon per change of title above the watched player's row, with a tooltip and a click that seeks to that instant, and every player card gets an "Antagonists" section for its own player. One pure function (`lib/antagonists`) serves the replay and the match page cards, which now break ties the same way and ignore duplicated eliminations.
- **Replay: thin playback bar at Full frame** — at Full frame the one-line bar sits over the bottom of the map, thin and translucent while playing, back to full size on pause, on hover, with keyboard focus and right after a gesture; there is no setting for it. Standard keeps its fixed bar. The decisions are pure and tested (`model/transportBarLogic.ts`).
- **Replay: playback bar on two lines** — when the one-line bar no longer leaves the timeline its minimum width, the timeline takes the first line alone and the commands the second, with a switch margin against flicker.
- **Replay: pickup icons** — a pickup line of the feed carries one of four marks, none of them a weapon silhouette: an arrow rising from the ground (rack weapon), the same with a star (special weapon), a crate (equipment) and a crate with a star (equipment that changes the game: the overshield and active camo pads); the "Weapons and power-ups" filter entry takes the arrow. The feed and the medal badges also draw a medal from a sheet cut (`components/ui/MedalIcon.tsx`), like the card; a single-image medal is unchanged.
- **Replay: the "View" panel rebuilt around soft presets** — five tabbed sections (Players, Map, Objects, Feed, Sound) replace the single list. A preset (Full, Combat, Movement, Objective) is a starting point, not a closed mode: as soon as a setting differs from it the preset reads "modified", "Back to <preset>" restores it, and "Save as my view" keeps the current settings under a name (My views: three at most, renamable, deletable). The "When a replay opens" choice applies the last view used, a preset or one of My views; a view can also be tied to one game type read from the film (with flags, a skull, a VIP, a bomb, zones, or without objectives) and then wins over the opening view for that type only. Up to five settings can be pinned to a quick access row (the same switches, with the reason when one does not apply to the match). A preset or a saved view never writes a setting shared with another page (background, relief lines, wall plan, orientation): Tactics and "Terrain occupation" show what they showed before (guard `sharedSettings.guard.test.tsx`, 29 shared settings); the relief lines stay kept per background (on by default on Relief only). "Reset" asks for confirmation and keeps My views, the opening view, the pins and the relief lines. The preferences already saved are migrated once (mark `replay-prefs-version` 2), no existing value being overwritten. Vocabulary: "Camera: follow" and "Point of view" (the list of the timeline, and the "Who" choice of the lives layers, which said "Followed player"). A player card gains "Take the point of view" (absent for the player already watched, greyed with the reason for a player with no scoreboard row).
- **Replay: the hills played, in King of the Hill** — a tag at the top left of the map writes the hills started at the instant read ("Hills A › B › C", the current one in bold), and the next one only once the sequence played shows a full cycle repeated; with no hill yet, nothing is shown.
- **Replay: more gestures in the player card** — the "Gestures" group gains melee strikes, primed throws, crouches and the jumps read from the jump button (fields published by decoder v1.6; the contract serves `gestures`). Same "minimum" mark as the other counts the film does not show in full.
- **Match page: kills tied to the objective** — the Objectives section gains columns by mode: flag carriers killed and flag returners killed, attacking kills and defending kills on zones, skull carriers killed, VIP assists (fields already served).
- **Administration: replays by schema version** — a panel "Replays by schema version" in the overview counts, per title, the replays stored at the current schema, at an earlier one and unreadable (`GET /admin/monitoring/replay-schema`, reading only their small header files); a title with no stored replay shows a dotted block.
- **`levelup backfill-kickoff [--dry-run]`** — catches up the kickoff, its source and every player's play time on the matches already stored (same function as the start-up catch-up); `--dry-run` lists the gaps and writes nothing, `--db` points at a copy of the database. Run it with the server stopped.

### Changed
- **Hit zones: arms together, legs together** — the silhouette, the bar of the Accuracy block, its legends and the Hit zones card of Trends show five body zones (head, torso, pelvis, arms, legs) instead of seven. Left and right were the target's: they depended on its orientation when the shot landed, not on aim. The hatching of the right side and the "Front view" caption are gone. Accuracy responses keep their seven zones; `weapon_zones` of Trends serves six rows (`head`, `chest`, `pelvis`, `arms`, `legs`, `none`).
- **Accuracy: weapons grouped by role** — each weapon of the Accuracy block carries the color chip of its class. Synthesis, Sessions and their comparison: one row per role, expandable to all its weapons (no more cap at twenty on Synthesis); on Synthesis, the "Hit zones" figure follows the selected role or weapon. Squad: one sheet per player, roles and weapons aligned across sheets, grayed out when the player did not use them; the "Weapon" list is gone. Time series: the Accuracy card is picked by role or by weapon. Trends, "Accuracy by weapon": eight weapons then "Other weapons", expandable (no more cap at twelve). Weapon rows serve `weapon_class` and `weapon_role`; the accuracy series accepts `precision_role`.
- **Film decoder v1.6.1 (`SchemaVersion` 127, facts file 31)** — the schema constants move and every replay is regenerated once. Speed: the decoder reads a film on several threads (`replay.Options.Vitesse`); the 13 reference films take 71.6 s with v1.5.0, 35.8 s on one thread and 27.8 s on four. LevelUp sets the thread count once, in the configuration, from the deployment profile (`DeploymentCapabilities.DecoderThreads`: 1 on a hosted server or the demo, 4 on the desktop app and in development) and hands it to every replay generation (the post-sync build child, the administration action, `levelup backfill-replay`, `levelup replay-parc-vies`; `replay-build` and `replay-worker` take `-fils`, one by default); the output does not depend on it. What changes on the served side: nothing is added (the new layers, health and shield by life, ammunition, sticking projectiles, pad candidates and appearance stay in the decoder until a reader needs them; the speech lines and the gestures are served, see Added); the eliminations and score actions of a bot are served, attached to their player by `place` through the roster alone, and `xuid` becomes optional on both types; the equipment forms the title manifest marks `kind = "deployed"` are passed to the decoder so that a deployed wall does not become a pad; an equipment pad (wall, sensor, grappleshot, repulsor, thruster...) is named in the replay tooltip instead of showing its key, and plays the equipment appearance sound with the equipment ink instead of those of a weapon rack. The personal score curve can go down (a penalty for a suicide or a betrayal) and a total can be negative: the truth bulletin counts a negative score without removing correct readings from the other players. A replay weighs about 45 % more (the largest one of the reference films: 7.8 to 11.4 MB compressed); the build worker deposit ceiling stays 16 MiB. Credits: `docs/ACKNOWLEDGMENTS.md`.
- **Film decoder v1.5.0 (`SchemaVersion` 126)** — mirrored into the served document, the OpenAPI contract and the web types: `reloads[]` (one reload per player, a minimum when a frame of the film is stopped), `eliminations[]` (one per author and frame, with the headshot and perfect marks read from the game's dated counters: true, false or unknown), the held movement command (`stances[]` of kind `moveCommand`), the verdict of the score check against the film's scoreboard (`coverage.scoreActions.complete` turns false when the scoreboard shows more points than the published actions), the turret's carrier vehicle read at creation, and eight named mode counters (flag returner kills, kills while returning and while carrying, offensive and defensive stronghold kills, VIP kills, VIP assists, kills as the VIP). The kickoff (`t0FilmMs`) is the start of the first round's clock, 0.3 to 0.9 s earlier than the first detected movement; shots are read at any rank of a frame (about 30% more shots); the action tree of build `HI_1_11_0` in Big Team Battle is realigned; a counter emission out of range is dropped whole (a false 94 s flag carry disappears). Coverage counters that nothing reads are left out of the served mirrors.
- **Update to 8.3.0: schema steps, kickoff catch-up, then scores recomputed** — the kickoff now comes from the game clock (ADR 0050), so the three revisions `kickoff-2026-11-24b`, `perf-2026-11-24b` and `lusr-2026-11-24b` move together (the derivations revision too). On the first start of the version, two schema steps run (`shared_highlight_events_dedupe_v1`, Halo Infinite only, which rebuilds the highlights table without the doubles, and `shared_medals_earned_view_v2`), the kickoff of every match is caught up (it reads the stored replays, as `levelup backfill-kickoff` does), then the ratings of every player are recomputed, player by player. At the first film pass of each title, the "film absent" mark is removed from the matches whose film is complete in the archive (journal line "marques retirées"). The replays must therefore be regenerated with decoder v1.6.1 BEFORE that first start. After the regeneration, with the server stopped, run `levelup backfill-usage-summary` again (once: revision `lu2`), then the recompute of the citations, `levelup backfill-lead-share` and `levelup backfill-killsource`, each described under Fixed. `backfill-killsource` needs the films in the archive: on the hosted site, whose archive was emptied, it recomputes nothing.
- **Distances shown in real meters** — a game unit is 10 feet, 3.048 m, and every distance read from the film was shown as if it were meters. They now all go through one helper (`lib/formatters/distance`, Go twin `gameunits`, the factor being forbidden elsewhere by a web guard and an `archlint` guard, with a parity test): weapon range (Summary, Compare, Explorer, Time series), kill distances and distance records of the match page, range roles (Squad, Session), Tactics (death cards, tiles, grid, medians; the coordinates of a grid cell lose their unit) and the off-screen arrow of the replay. Every displayed distance is therefore about three times larger than before. The 22 distance fields of the API are not renamed: their contract description says game units (1 unit = 3.048 m), and `rayon_m` and `rayons_radar_m` real meters. Tactics: the radar range (18 m in arena, 24 m in Big Team Battle, real meters) was compared to distances in game units, so the radius applied was about 55 m; it is now compared in one unit (about 18 m), so more deaths are counted "isolated" and the counts "within the radius" change. Thresholds tuned on game units but labelled meters have their label corrected, behaviour unchanged.
- **Start-up no longer waits for the resolution of the accounts** — the server resolved every Xbox account (up to 20 s each, six at a time) before opening. The token pool is now created empty, the accounts resolve in the background and each enters the pool as soon as it is resolved; the port opens at once. An acquisition waits, within its delay, for the account it asks for (or the first shareable one); an account with no pooling consent is neither served to others nor open to borrowing, and a consent withdrawn during the resolution is kept; every failed resolution is logged; the catalogue, the asset-name sweep and the Spartan customisation wait for the end of the resolution before their first pass; shutdown cancels it. Two journal lines to read: `pool: créé vide…`, then the balance with `resolve_ms`. Measured on a simulated bench of twelve accounts: 665 ms before, under 1 ms after; the real time to "server ready" is not measured.
- **Film archive: off by default on the hosted site** — the frag calculation wrote every film it downloaded to the archive without reading the "archive films" setting. It reads it for each film now: off, the film is decoded from memory and not written, except when the server builds the replay itself in the same cycle (it reads the film back, then removes it). The default comes from a deployment-profile capability (`ArchiveFilmsByDefault`): on for the desktop app, development and the demo, off for the hosted site; a stored value always wins. Operator: before deploying, read `archive_films` and `replay_retention_months` in the server's `app_settings.json`. With `archive_films` absent and a retention above 0, the retention falls back to 0 (unlimited) with one warning; with `archive_films: true`, the site keeps archiving until it is set to `false` (`PATCH /settings`, refused while the retention is above 0). Once the archive stops growing (counter `killsource_films_non_archives` rises), the hourly film purge timer of the server can be removed.
- **Compressed tactical files** — the tactical file of a replay is written and read as `rasters/{short8}.json.gz`. A `{short8}.json` left by an older version is no longer read; it is deleted when its replay is rewritten and by the purges. Reading the respawns of the other matches of the map goes through a per-file cache (re-read when the date or size changes). Check: `zgrep -l '"schema_version":8' <data>/cache/replays/<title>/rasters/*.json.gz`.
- **Closing with Escape and outside click** — twelve screens (media audio settings and viewer, authors list, asset and feedback drawers, Spartan customizer, battle pass viewer, campaign start, experience and view menus, gamertag search, notifications) share one mechanism: Escape closes one layer per key press; on the button menus (audio settings, authors list, experience and view menus, notifications), it returns focus to that button. The experience and view menus, which only closed on an outside click, now close with Escape too. Thirteen more components of the navigation bar, the dialogs and the filters (alert dialog, info tooltip, help button, about dialog, player switcher, multi-selects, rail popover, mobile menus, gamertag combobox, analysis-pending badge) take the same mechanism: Escape also closes the five that did not listen, and stacked layers close one by one; the media picker dialog listens to Escape the same way, and the experience and view menus announce their open state to screen readers. The layers guard now sweeps `components/`, `lib/` and the `.ts` files of `features/`, with seven dated exemptions.
- **Hardcoded colour check** — gradients and shadows in a named colour (`from-`, `via-`, `to-`, `shadow-`) are refused, and so is a `color-allow` marker on a line with no colour.
- **Pre-commit `go vet` hook** — it vets the CI targets and blocks on a fault instead of always passing.
- **Replay: a lighter document to load** — the replay page asks for the document in a column form (`?encoding=columns` on `GET /players/{slug}/matches/{id}/replay`, a transport encoding of the same document, generic over every field): the heaviest replay goes from 8.54 to 2.11 MB compressed, the median one from 1.09 to 0.30 MB. Without the parameter the response is unchanged; the web side undoes the columns before the contract check.
- **Published bricks** — `halo-infinite-film-decoder` v1.6.1 (v1.3.9 in 8.2.1); the other bricks are unchanged.
- **Replay: elements of hidden players** — an element shared by several players (death effect, dropped weapon, push) is drawn as soon as one of its players is shown; an element without a player stays drawn.
- **Replay timeline** — on the watched player's row, eliminations sit in the upper half and deaths in the lower half; the teammates' row is unchanged.
- **Film decoder v1.4.1 (`SchemaVersion` 125)** — mirrored into the served document, the OpenAPI contract and the web types: `hits[]` (one entry per hit, marked as an estimate), `damage[]` (one entry per hit with its shield and body points, `measured`), per-player `shotStats[]` (shots, written shots, hits, coverage, `sufficient`, `damageDealt`, `damageTaken`) with its thresholds in `coverage.hits`, the flag return gauge read frame by frame, `rules.flagReturnS`. `flagReturnZone.resetSeconds` becomes optional: published only from the variant, absent otherwise; without it the replay draws neither the return zone nor its gauge, and the title manifest's `reset_seconds` default (30 s), no longer read by the decoder, is removed with its loader field. The seat of each occupant of the film's table is read from the session lists. Hits and damage are estimates: a player's shots, hits and damage are shown only under `shotStats[].sufficient` (measured on 193 films against the official statistics: 591 players out of 2 560 sufficient; for them, hits within 10% for 81%, shots for 86%, damage dealt / taken for 76% / 75%). The damage-effect table, the amounts table and the shield and body split come from libfilmshell (Den), credited in the decoder. Contract fixtures and `film-source` snapshot regenerated at 125. A replay generated before this version is recognised as "to redo"; regeneration stays a user decision.
- **Replays: one storage form, `.json.gz`** — the server reads and writes `{short8}.json.gz` only. A raw `{short8}.json` replay left by an old version is no longer read, listed or counted: it counts as "no replay", and nothing is deleted from the disk. It is rebuilt by itself only when its match is among the 64 most recent eligible matches of the registry (the post-sync catch-up, at most five per cycle, while the film is still available); the regeneration queue never rebuilds it (it lists `.json.gz` replays only), and on the hosted site no screen offers to generate a missing replay (the desktop app does, with its "Generate replay" button): there an older match shows "No 2D replay available for this match" until `levelup backfill-replay` (command line, not shipped with the Windows app) or the admin action `POST /api/v1/admin/actions/replay-build/run` (API only, one match) rebuilds it. `--garder-documents` of `levelup replay-parc-vies` now writes `documents/<id>.json.gz` through the replay gate, the form `internal/replaydiff` and `cmd/replay-verite` can open.
- **`replay-corpus-gate`: base cache to rebuild** — the cached base replays are now stored as `<witness>-<fingerprint>.artefact.json.gz`; entries written before (`.artefact.json`) are ignored with a warning and the base is cooked again on the next run.
- **Tactical file at format 8, `spawn_model.json` at revision 2** — `TacticalRasterSchemaVersion` goes from 7 to 8 and the respawn model file to revision 2. A tactical file at format 7 is no longer read: its match leaves Tactics until the file is rewritten. `DerivationsRev` goes to `derivations-2026-11-17`, so the derivations catch-up that follows each sync cycle rewrites the file at format 8 from the replay already stored, without reading any film: five replays per cycle among the 64 most recent eligible matches of the registry, never in one batch at startup (every derivation family is replayed with it). The other matches are rewritten by the replays regeneration (the schema 125 regeneration, a user decision) when their film is still in the archive, or by `levelup tactical-rasters --backfill`. Once the film has expired, the desktop regeneration queue rewrites the stale tactical file from the stored replay, without the film (the format check now reads the file header only: 0.25 s instead of 27 s for 1 455 files).
- **Respawns: line of sight and the 4 to 15 s gap fallback removed** — the respawn model no longer reads the line of sight (key `ennemis_a_vue_40m` of `spawn_model.json`, option `--ligne-de-vue` of `spawn-model fit`), and a match with no film reading has no respawns instead of one decided from the gap between a death and the next life: a named, logged degradation, with the empty states of Tactics and of the replay layer.
- **Respawn routes: diagnostic fields removed** — `GET /matches/{match_id}/replay/reapparitions` no longer returns `family`, `model`, `model_date`, `matches_on_map`, `candidates`, `discarded_deaths`, `sample_step_ms`, the death and respawn `z` and the per-sample `outside_zone`; `POST /players/{slug}/tactical/{map_id}/reapparitions-adverses` no longer returns `map_id`, `matchs_filtres`, `matchs_retenus`, `matchs_sans_equipe`, `zone.volume_index`, `sans_zone` nor a `raison` per split (the reason stays on the response). The server journal keeps the counts.
- **Time series: lead share per match removed** — `match_rows[].lead_share` and `lead_changes` are no longer in the response; the monthly aggregate is unchanged.
- **Respawn probability: the reason for a refusal is shown** — when the probability cannot be computed (no model, unknown map, not enough matches, no zone, no respawn), the replay "View" panel and the empty state of Tactics "Opposing respawns" say why, in French and English.
- **`mapfond-build`: smaller surface** — options `-rogne-publie` and `-rapport` removed (the before/after table stays: `--rapport-tsv` with `--avant-dir`), 14 per-map settings with no use removed from `map_fond_reglages.json`, and an unknown setting is refused when the file is loaded.
- **Replay: kill feed line** — one line per elimination with fixed columns, in the order time, place, killer, weapon, victim, then the medals (the Standard column keeps them; the feed over the map does not). The place is now the VICTIM's, where it was the killer's: `model/feedZone.ts` and `hooks/useFeedZones.ts` replace `killerZone.ts` and `useKillerZones.ts` (naming rule and shared case file unchanged). The assist and the flag-carrier badge move to the line's tooltip.
- **Replay: medals read from the replay document** — the feed and the player card read `medals[]` and `medalLabels` of the document (`model/matchMedals.ts`), no longer the match's events. A document without `medals` shows no medal, with no fallback to the other source.
- **Replay: map orientation defaults to Auto** — with no choice saved for the map, the map turns a quarter turn by itself when it gains at least 25% of surface in the box the screen offers (it returns upright only below 20%), re-evaluated after each stabilised resize and never written to the preferences. The "View" panel gains an "Auto" position before 0° / 90° / 180° / 270°; the "Rotated map" button of the one-line bar saves 0° for the map; a saved choice is kept. Tactics and "Terrain occupation" apply the same rule on their own display area (a choice saved for the map always wins). The rule has one caller (`lib/replay/useAutoTurned.ts`, guarded); its state is kept with its scope (one match, one map), never carried over from the previous match, and frozen while an export runs.
- **Match kickoff: one definition, one resolution, one write (ADR 0050)** — the kickoff is the instant the game clock starts. `timeline.ResolveKickoff` is the only point of decision, in a fixed order: the kickoff published by the replay as it is, then the API estimate (one call), else unknown; the source is stored with the value (`match_registry.real_start_source`), and a kickoff taken from the film never goes back down for want of a readable replay. A replay kickoff outside the match window is refused and counted. `timeline.ForMatch` is the only reader (unknown kickoff: the timeline starts at the beginning of the match, the scattered "kickoff = 0" fallbacks are gone), two SQL fragments (kickoff, play time) replace the variants, and two guards forbid reading or writing the columns elsewhere (`archlint/kickoff_read_guard_test.go`, `archlint/kickoff_write_guard_test.go`). `persist.KickoffPersister` writes the kickoff, its source and every player's play time in one transaction, from the sync and from the replay publication. At start-up, when `kickoff_revision` of the shared `sync_meta` differs from `timeline.KickoffRev`, the catch-up runs before the ratings replay; `KickoffRev` enters the ratings revision fingerprint, so the ratings replay on the first start of the version. Measured on a copy of the database: 2 045 matches, 1 447 from the film, 587 estimated, 11 unknown; 13 kickoffs change and 9 873 play times change (median -8 s); a second pass writes nothing. The three dead columns (`t0_quality`, `film_match_start_ms`, `playable_duration_seconds`) stay in the table until its next rebuild, DuckDB refusing `DROP COLUMN` on a table with a key and indexes.
- **Match header: `gameplay_duration_seconds`** — it replaces `playable_duration_seconds` on `MatchViewHeader` and `SquadMatchHistoryRow`: the registry duration minus the kickoff, the one the Dominance cut also uses. The API's playable duration (wrong in ranked Arena) is no longer read or written. Measured on 33 matches before and after: the header duration loses 1 s on 22 of them (truncation); the Dominance, the card, the home page and the rating are unchanged. `openapi.yaml` and the web types are regenerated.
- **Replay: corrections decided on screen** — one-line bar commands are 30 px squares (radius 8 px) with no border or fill at rest, play stays a round 36 px button; capture, export and recording are ordinary buttons without the capsule; the card window sits 8 px under the top of the map block, whichever card is clicked; the Standard is one rounded block holding the map and the column; the Cinema bar sits under the map block, on the page background; Full frame margins are 16 px at the sides and 6 px at the bottom (`model/cotesCorps.ts`, one value per layout, which the row-fit rule also reads); feed lines that concern the followed player get a lightly tinted background (token, no side rule; `model/feedFollowed.ts`); Follow / Solo / Hide are one segment of three equal columns. Kept as they were, by decision: the card window scrolls at the bottom only, the "Rotated map" tooltip has no gain, and the volume slider stays visible.
- **Replay: headshots read from the game's counter** — the "Headshots" line of the card shows the dated counter of the game's scoreboard at the instant read (value alone, no "out of N measured"); the line is absent when the film does not give the counter for the player. The estimate from fatal blows and its note are removed.
- **Replay: player card, one line per weapon and one score** — "Shots and damage" shows one line per weapon name (two variants of one weapon add up), and the tile tooltip and the card read the score at the instant from one guarded function (`model/playerInstantScore.ts`, guard `scoreSingleSource.guard.test.ts`; when the guard refuses, the tooltip shows no score).
- **Squad: per-minute rates are optional** — `kills_per_minute`, `deaths_per_minute` and `assists_per_minute` leave the required fields of the squad response: with no match retained for a teammate the value is unknown (a gap in the chart), not zero. A squad whose counts are measured at zero still gets rates of 0.
- **Replay context: the query key carries the language** — the response holds translated labels (map, mode, playlist, rank, team), so `queryKeys.matchReplayContext` now includes the locale.

### Removed
- **Per-film weapon accuracy** — the computation that rebuilt a weapon's accuracy and hit distances from the film (`weapon_accuracy_film`, the hit-distance persister and the hit reading of the kill collector) is removed with its tests: it was never shown on screen. The decoder's own `hits[]` and `shotStats[]` stay the reading source.
- **Match view: `team_tab.nemesis`** — no longer served (Go builder, OpenAPI, web types): the match page cards compute the nemesis and the bully target from `combat_tab.highlight_events`; the unmounted `KdIndicatorCard` is removed with it.
- **Environment variable `LEVELUP_SYNC_RESOLVE_ASSETS`** — asset name resolution during sync is always active; the variable is no longer read.
- **Replay compression** — the `levelup replay compress` command and the compression step at the end of the replay regeneration queue, with their counters (`replay_regen_compressed_total`, `replay_regen_compress_failed_total`, the gauge `replay_regen_raw`, `replay_artifact_duplicate_files_total`, `replay_artifact_link_fallback_total`, `replay_artifact_link_error_total`). `GET /desktop/replay-regen` no longer returns `raw`, `compressing`, `compressed` and `compress_failed`, and the Replays card no longer offers to compress.
- **Rating history query** — `StatsRepository.LoadLUSRHistory` and the SQL `Q24LUSRHistory`, which had no production caller, are removed with their interface, fakes, tests and allowlist entry.
- **Replay: the old card column** — `ui/ReplayTeams.tsx`, `ui/ReplayTeamHeader.tsx` and `model/cardDensity.ts` (the 235 px card and its density choice) are removed with their tests and the `replayTeams.4v4.html` / `replayTeams.6v6.html` snapshots; the rows and the card row replace them.
- **Replay: the card that took the place of the feed** — the card with its "Back to the feed" button is gone (the Standard card replaces the column and returns to "Teams"; Cinema and Full frame open a window), as are the old lists of totals of the card (`ui/ReplayPlayerPanelList.tsx`, `model/playerPanelFormat.ts`).
- **Replay: the three layout buttons of the page header** — replaced by the layout icons of the playback bar.
- **Replay: key `F` as the browser full-screen shortcut** — it opens Full frame; the full-screen button of the playback bar is the only in-app gesture for the browser's full screen.
- **Commands `backfill_t0`, `backfill_t0_film`, `backfill_time_played` and `investigate_matches`** — replaced by `levelup backfill-kickoff`; `analysis/spawn_detection.go` and the tests and baseline pairs of the removed code go with them. The `GABARIT_NORMAL` card dimensions of the old card and the dead branches of `ReplayCountersBadge.tsx` are removed too (a ratchet forbids their return).
- **Match context: medal fields without a reader** — the medal events of `MatchHighlightEvent` no longer carry `medal_label`, `medal_description`, `medal_image_url` or `medal_name_id`, and `MedalImageURL` leaves the three title adapters (the replay document is the only source of medal labels). `medal_name` was kept at that point and goes with the next entry. `openapi.yaml` and the web types are regenerated.
- **Fields served without a reader, and code without a caller** — `combat_tab.nemesis_duels` (and `MatchNemesisRow`), `medal_name` of the match events (and its SQL read), the `team_tab.nemesis` block of the golden file, `ComputeAntagonistCounts`, `ComputeModeCategoryAverages` (and its types), `TitleDataAdapter.LoadMatchSummaries` with its three implementations and the Halo 5 history source that served only it, with their tests and wiring. The contract and the web types are regenerated.

### Fixed
- **Shield medals** — three defects. Two kills at the same instant no longer reorder between two reads of the kill feed (the order is by instant, then killer, then victim). A match whose kill feed or teams were not read no longer gets its Revenge/shield revision: the usage-summary catch-up takes it again (`levelup backfill-usage-summary` recomputes every match once: revision `lu2`). The Revenge medal inherited from the old computation no longer comes back on a match whose LevelUp pass found zero Revenge but wrote no player row (new view step `shared_medals_earned_view_v2`).
- **Kickoff, three points** — a catch-up that wrote between the read and the write of a replay publication is no longer overwritten by a stale plan (the plans are resolved again under the write segment); a stored `film` kickoff kept because the replay is unreadable is checked against the match window; the kickoff counters of the sync say they count a resolution (before the insertion), and the OpenSpartan import counts after its insertion.
- **Highlights written twice** — 172 matches carried every kill, death and medal twice (an old write form without a code, then the coded form; or a whole match re-inserted by a replay). The event replay no longer re-inserts rows already there, and a migration step (`shared_highlight_events_dedupe_v1`, Halo Infinite only, at the first start) rebuilds the table without the doubles (15,186 kills removed on the reference base). The "Forced annexation" citation counts a zone capture only in Strongholds, once per player and instant. After the migration, recompute the citations of the touched matches (`levelup backfill --gamertag <joueur> --citations-recompute-all`).
- **Matches marked "film absent" whose film is archived** — 34 of the 616 matches carrying the terminal mark had their film complete in the archive. At the first film pass of each start, the mark is removed from every match whose film is complete, and the pass no longer sets it on such a match.
- **A correct kickoff refused for a wrong registry duration** — a match rated 21 s (7 minutes played) refused the kickoff published by its replay. The window is now bounded by the longest time played when the registry duration is shorter than it (ADR 0050). Revisions `kickoff-2026-11-24b`, `perf-2026-11-24b` and `lusr-2026-11-24b`: the catch-up and the notes replay on the first start of the version. The same window bounds the share-of-lead ("Mainmise") measure; to recompute the stored measures of the affected matches, run `levelup backfill-lead-share --force --match <ids>` (server stopped). The registry duration itself is not corrected, and the time played ALREADY clipped by an earlier kickoff revision on such matches (35 matches on the reference base, about 550 players without a recorded departure) is NOT repaired by this version: the API value is not kept locally, so those matches need a re-fetch of their stats.
- **A false flag carrier in Big Team Battle** — a flag carry of about 94 s, produced by a counter emission out of range, no longer appears (decoder v1.5.0).
- **Scores in Big Team Battle on an older game build** — the action tree of build `HI_1_11_0` was shifted by one rank, then two: vehicle actions had a wrong name and wrong points, two lost actions come back (decoder v1.5.0).
- **A player's score and rank at the instant** — when the film shows more points than can be explained, the card shows neither a score nor a rank at the instant, instead of a wrong one.
- **Match kickoff** — read on the game clock instead of the first movement: it falls 0.3 to 0.9 s earlier, and the time played follows.
- **Squad: an unknown count no longer drags a per-minute rate to zero** — a match where a teammate's kills, deaths or assists are unknown leaves the matching rate (numerator and denominator), as it already did for damage.
- **Interlock map background: machine path removed** — two degradations of the published file carried an absolute path; `mapfond-build` keeps only the module name in a degradation, and a guard refuses drive-letter paths and home-directory paths in published backgrounds (it sees neither a network share nor other Unix paths).
- **Squad: kills, deaths and assists per minute ignore matches with no played time** — such a match added its counts without its minutes, which inflated the rate. The three values now follow the rule of the other per-minute values (`analysis.PooledPerMinute`: sum of counts over sum of minutes played, matches without played time excluded).
- **Equipment dropped on death was undercounted** — in the "Equipment use, by player" grid of the match page, a drop is dated just after the death, when the slot often has no owner any more, and was lost. `gestureOwner` (`model/equipmentGestures.ts`) now gives it to the player who held the slot on the previous frame, else to its last known owner, never to the player who takes the slot over. The "Dropped" counts rise and the "Kept without use" part of each pile shrinks accordingly.
- **Replay: a player who leaves is no longer shown dead** — a last life closed by the removal of the body, with no respawn countdown, followed by the closing of the player's presence before the end of the match, is a departure, not a death: no "death" line in the feed (`model/departureLogic.ts`), and the card and tile say "left the game" from that moment to the end. A player who died then left keeps the death line and moves to that state when their presence closes. A document with no presence data is read as before. On the 1 455 replays of the development machine, 884 departures are recognised.
- **Replay: respawns before the kickoff** — a life that ended before the start of the match no longer counts as a respawn in the card.
- **Replay: the grenade fallback name is translated** — the "rank N" fallback name of a grenade goes through the dictionaries, in French and English.
- **Replay: Solo and Follow no longer contradict** — "Solo" on a player stops following another one, and following another player lifts "Solo". The viewpoint is kept with its match and starts from zero on each match, and leaving a Full frame born of the gesture also leaves the browser's full screen, by every path (key `F`, "Standard" icon, "Quit"); a refused or absent full screen no longer blocks the next gesture.
- **Replay: card row stable at the width threshold** — a 24 px margin separates "the row fits" from "it no longer fits", for the row and for the score position, so the row no longer flips between two layouts near the threshold.
- **Replay on demand: hardening** — a request resumed after a restart is checked again against the match probe before any download; a retry after a failure runs the state checks first; the downloaded film is removed from the disk after a final failure when the archive is off; the capability is limited to the desktop and the unexposed development machine (`config/deployment.go`); the button is not offered when the player's token asks for a reconnection, and "Retry" is removed for an unavailable token; a token refused while the film is resolved is retried with a fresh token; a remembered token failure expires when the token comes back; and a film not found within 5 minutes of the end of the match is not "film gone": the request fails as "film not yet available", which can be retried. Only `tokencache.ResolveFreshPlayerTokens` is admitted by the generation token guard.
- **Background downloads no longer use another player's token** — the catalogue, the playlist configuration and the film manifest took the token of the first refreshable profile, without a pooling consent (ADR 0038). The token now comes from the public read source of the pool; with no consenting account nothing is downloaded and the typed error `wire.ErrNoPublicReadToken` is logged, with no re-capture advice. A guard forbids a token refresh combined with a walk over the profiles in `internal/api/wire`.
- **Map control: the share of lives "off radar"** — the radar range (real meters) was handed to the decoder as if it were in game units, so the share of lives off radar (`beyond_ms`, table `match_life_placement`) was underestimated; on the reference base, 304,576 lives over 1,454 matches carry the low value. The range is now converted once before it is passed (`radar_m` stays in real meters) and the median-over-range ratio compares in a single unit. The placement revision rises (`placement-2026-11-24`); the next `levelup backfill-killsource` pass over the matches recomputes the stored lives (it decodes the films: it needs them in the archive, a match without film keeps its previous, underestimated value; no pass is launched on its own, so the old values stay displayed until it runs).
- **Match page: stable order of the encounters** — ties between matches in common in the team tab's "encounters" section are split by player identifier, so the order no longer changes between two reads.
- **"Teammates impact" table: no block without an allied team read** — the per-session block is no longer published when the allied team of the main player was not read (reason logged); each match column keeps at least 44 px and the matrix scrolls; seven type re-exports without a reader are removed.
- **"Prolonged zero-insert" alert, and the pooling warning** — the alert only saw the matches stored by the cycle, so a match stored by the end-of-game trigger made it ring wrongly. The counter now also reads the player's last known match, and the alert rings only when no match arrived by any route over the window, then once at the threshold and every 48 cycles instead of every cycle. The "no account has consented to pooling" warning (public read token) goes out once per episode instead of at every queueing; the return of a token ends the episode.
- **Medal rarity read in a fixed order** — `medalLabelOf` walks the languages in the order of `i18n.Locales()`, where it walked a table with no order. An unreadable tactical file has its own counter and message in `replayartifact/gate.go`.

## [8.2.3] - 2026-11-23

> Fix to automatic sync on the hosted site: a rate-limited Halo no longer stops new matches from arriving.

### Fixed
- **New matches kept while the history catches up** — when Halo answered "too many requests" (HTTP 429) while a player's older history was being read, the whole automatic sync of that player failed and their new matches did not arrive. The new matches are now read and stored first; a failure reading the older history only postpones that catch-up to the next cycle. Every page of the match list is retried a few times before giving up, and the catch-ups of several players are read one after the other instead of all at once.

## [8.2.2] - 2026-11-23

> Fix to automatic sync: the older history of each player comes back, not only the new matches.

### Fixed
- **Older matches back on automatic sync** — in 8.2.1, automatic syncs only fetched new matches, so the older history of a player stayed out of reach (issue #213). Each automatic sync now catches up to 200 older matches per pass, one pass every 10 minutes until the whole history is stored, for Halo Infinite and Halo 5; then only new matches are fetched. Custom games are not synced. A single engine catches the history up (the scheduler cycle); each pass resumes where the previous one stopped; at most 200 matches per cycle, shared among the players catching up; the 10-minute cadence holds only while the cycle makes progress and survives a restart.
- **Matches hidden behind a teammate's match** — fetching new matches stopped at the first known match; a match stored first by a teammate hid the matches played just before it. It now stops after 25 known matches in a row.
- **Unavailable matches and lasting failures** — a match Halo no longer serves is not requested again nor counted as added; a match that fails three passes in a row is set aside and retried after 24 hours; an API outage no longer sets any match aside.
- **Resuming after a shutdown** — a cycle started right after a restart no longer hangs; storing a large batch waits according to its size; a failed read of the history state is no longer taken for a complete history.
- **Notifications** — the end-of-cycle notification announces new matches only, not caught-up ones.
- **Halo 5** — the Xbox identity lookup waits and retries when rate-limited instead of dropping players from the match.

### Added
- **"Sync now" and history state** in Settings › Data & Media (every player): runs the same sync as the automatic one, with a 2-minute gap between two runs explained on screen; per game, the history complete or catching up, recorded matches, oldest match, last and next pass.
- **Windows app: films during catch-up** — film processing is no longer capped at 8 films and 5 replays per cycle but by a time budget, and the 10-minute cadence holds while films remain to process. The hosted site keeps the previous pace.

### Documentation
- The help describes the catch-up, the "Sync now" button and the real automatic sync frequency (6 hours by default).
- **Help on sync** — the help describes this behaviour and no longer mentions a full sync in Settings.

## [8.2.1] - 2026-11-16

> The film decoder moves to v1.3.9 (`SchemaVersion` 124): medals, scoreboard, presence, clocks and ends of life are read; the web side types and normalises them; the only new thing on screen is the cross of deaths with no cause, in the replay.

### Added
- **Respawns read from the film** — with the film decoder v1.3.9, the tactical sidecar decides a respawn from what the film writes: the end of each life (`endReason`, `releaseFrame`) and the respawn countdowns (`respawnCountdowns`, joined to a xuid through `identity.players[].filmIndex`); a body deleted while still controlled is a round start, neither a respawn nor a model input. A document without these readings keeps the named 4 to 15 s gap fallback. `levelup spawn-model` prints the agreement of the two definitions (film against fallback) and the countdowns with no player. Measured on five films cooked at v1.3.9 (Slayer, CTF, Oddball over two rounds, ranked Oddball, Big Team Battle): 645 respawns read from the film, the fallback agrees on 641 and adds 7 false ones, all round starts.

### Changed
- **Published bricks** — `halo-infinite-film-decoder` v1.3.9 (v1.3.7 in 8.2.0), `halo-infinite-map-images` v1.3.1 (v1.3.0 in 8.2.0); the other bricks are unchanged.
- **Film decoder v1.3.9 (`SchemaVersion` 124)** — mirrored into the served document, the OpenAPI contract and the web types: `medals[]` (157 medals of the game named, 117), the scoreboard of every seat with named counters (`scoreTimeline.players[].stats`, 118, withheld on multi-round films), exact presence from the session lists (`coverage.seats.presencesListees`, 119), `roundClock[]`, `respawnCountdowns[]` and `rules` (120), `scoreActions[]` (121), `coverage.score.roundsUnplayed` (122), the end of each life (`tracks[].endReason`, `releaseFrame`, `coverage.tracks.lifeEnds`, 123); a scoreboard is named by its entries only when the film proves its layout (124). Named bots whose seat falls among the humans' are handed to the identity registry, which decides from the session lists (`killsource_bots_non_epingles_passes` and `_refuses` counters); the arrivals' seats are corrected. `replay-equiv` references and corpus gate re-frozen, 25 `[[decision]]` entries (prefix patterns `/*` for the leaf measures).
- **Replay: a death with no cause now carries its cross** — a life closed by no frag is a proven death when the film shows its player releasing the control of the body (`tracks[].endReason` = `released`, `releaseFrame`) or the countdown to respawn starting (`respawnCountdowns[]`), each within -2 to +6 frames of the end of the track; an end of round, which deletes the body still controlled with no countdown, gets none. `lifeEndProof` (`model/lifeEndProof.ts`) carries the rule, `ReplayDeath.proven` and `deathFacts` apply it; a document without these fields behaves as before.

### Fixed
- **Plan image of the map backgrounds** — `himap.PlanPNG` (map-images v1.3.1) leaves the void and the mesh holes at alpha 0 instead of an opaque paper (240, 241, 236); the 111 `*.plan.webp` are redrawn: every former paper pixel is transparent, every other pixel identical (110 maps; Vallaheim Firefight, still in an older flat style, is redrawn as a height plan like the others).
- **Campaigns: Objective axis challenges at recalibration** — a start window with no measured match is "start not measured" (`snapshot_sample = 0`, a dash on the tracker, no progress figure) instead of a 0 mean; a title without `match.objective.stats` (Halo 5) is skipped by capability instead of being rewritten to 0/0; the scores and campaigns steps of the scoring revision are independent, and the read error of the samples is logged.

## [8.2.0] - 2026-11-14

> The replay, the map backgrounds and Lead share on the player side; on the code side, LevelUp consumes the four published bricks from their repositories, `libs/` leaves the repository and the HTTP, storage, multi-title and web layers are separated by guard rails at ceiling 0.

### Added
- **Trends "Pace" group** — five per-minute indicators (`analysis/trends/indicators_pace.go`): sum of counts over sum of minutes played, matches without played time excluded, damage per minute absent when no damage is known (Halo 5 damage taken); two per-minute charts in Evolution; solo view only (squad members carry neither played time nor damage).
- **Damage per minute on Sessions, Time series and Squad** — `SquadPerMinuteEntry.damage_dealt_per_minute` / `damage_taken_per_minute` (optional, absent without known damage; taken only when the title provides it), computed by `analysis.PerMinute` over the matches whose damage is known; Sessions "Per-minute stats" chart with a right-hand axis for damage (zero line shared with the left axis, `perMinuteDomains` for the compared sessions), Time series chart with two curves on the right-hand axis (`TimeseriesPerMinuteTrend`), Squad "Per-minute stats" chart with two more categories on a right-hand axis (one pile per player, `squadPerMinuteChart.ts`); web helpers `lib/charts/perMinute` and `lib/charts/alignedZeroAxes`.
- **Lead share (`film.lead_share`)** — persisted per-match derived value: share of the played time spent alone in the lead of the score, and number of lead changes. Migration `shared_match_lead_share_v1` (append-only table `match_lead_share`, view `match_lead_share_latest`), `persist.LeadSharePersister`, pure computation `internal/analysis/leadshare` with a case set shared by the Go and web tests, command `levelup backfill-lead-share` (`--dry-run` read-only, no migration). Fields served on the match view, Sessions, Time series and Squad; absent, never zero, when the match is not measured (few-points mode, score not covered, kick-off not measured).
- **Replay page** — filterable feed (All, Kills, Objectives, Weapons and power-ups, Vehicles, Medals, Assists; filter remembered in `replayPreferences`), click on a kill (pause and highlight of the killer and the victim), weapons picked up from the ground in the feed, "View" button and four layer presets (`viewPresetLogic`), player card in a panel with Follow, Solo and Hide, killer's zone in the feed (port of `NommerZone`, no new field and no re-bake).
- **Replay: Solo and Hide on every layer** — one rule, `ownershipShown` (`model/playerPanelLogic.ts`), applied by `model/focusFilter.ts`: an element belongs to every player who appears in it. A kill (death effect, heat map of kills), a repulsor push, a sensor reveal mark and a vehicle destruction belong to their author or their victim: Solo keeps them when the player is either, Hide removes them when the player is either. The death cross of the track is the one exception and follows the victim alone. Also covered: equipment placements and rifts, dropped weapons (dropper and picker), vehicles (occupants; Hide removes a shared vehicle only when the hidden player is alone aboard), carried flag, crown, skull and bomb (a bomb drawn free for lack of a carrier position stays the carrier's), capture, explosion and objective pulses, grapple cable, and the heat map (rebuilt from the kept lives and deaths). What belongs to nobody (empty vehicle, flag at its base or dropped, zones, pads) stays shown, and so does anything whose owner is unknown (a projectile with no known author, a Lives mark with no life found, a highlighted kill actor with no life), under Solo as under Hide. Read from the existing document only (no new field, no re-bake).
- **Replay "Lives" layers** — `spawns`, `deaths`, `killers` (16 layers), shared refinements who / when, presets Combat and Movement, painter `layers/livesLayer.ts` (hollow traces under the pawns), read from the existing document only (no new field, no re-bake).
- **Replay feed: one icon per kind of pickup** — `PickupEventLine.nature` (`padFamilyOf`, the rule that tints the map pads) picks `PICKUP_NATURE_GLYPH`: rack weapon (the weapon), power weapon (the weapon and a star), equipment (a shield); the filter menu keeps one entry.
- **Replay feed: objective lines folded and completed** — `flag_carriers_killed` becomes a "Carrier" badge on the frag of the same killer (`carrierKillFold.ts`, 500 ms, one frag used once) and `flag_capture_assists` names its credited players on the capture of the same team (500 ms); an action with no match keeps its line. New lines in the Objectives family: end of round with each team's round score (`roundEndFeedLogic.ts`, two rounds or more), skull taken and lost (`skullFeedLogic.ts`, a loss only for a closed carry), hill taken when the holder changes team (`hillFeedLogic.ts`, `zoneStates` intervals of the hills; a neutral spell or the same team retaking does not make a line). The Objectives filter keeps the badged frag.
- **Player card: unknown grenade in hand moves to the tooltip** — the visible `grenadeSelUnknown` text of the grenade box (full card) is removed; it opens the box tooltip, as on the compact tile; label "Grenade in hand: unknown"; 4v4 and 6v6 DOM fixtures regenerated (only that text and that `title` change).
- **Match view charts** — "Score gap" (`_scoreDelta.ts`) and "Numerical advantage" (`lib/replay/aliveBalanceLogic.ts`) in the Timeline tab, shared ECharts option `_divergentStepOption.ts`.
- **Compressed replays** — artefacts are stored as `{short8}.json.gz` (gzip level 6) behind a single gate, `internal/replayartifact` (form detected by the magic bytes, mixed collection read, the compressed one wins); `levelup replay compress [--dry-run]` (in-place, atomic, identical read-back before deletion, never automatic); on the desktop, the regeneration queue compresses at its end the raw files it could not rebuild and the update offer proposes compression alone (`raw`). Fallback without a hard link for exFAT and FAT32. Decompressed content unchanged.
- **Replay thresholds in milliseconds** — every threshold expressed in frames becomes a duration, converted with the document's step (`frameIntervalMs` on the web side, `framesOfMS` in the decoder, `HistoricalFrameIntervalMS` = 100); at 100 ms no value changes.
- **Film reading (decoder)** — positions read at the widths of the region the stream designates (per-region-index table in `map_quant_bounds.json`, `profile.MapQuantEntry.Regions`), entity type bound to its full identifier, Spartan ability (tag 3). Decoder v1.3.7 at the end of the release: `SchemaVersion` 116, `UsageSummaryRev` `us7` unchanged (the per-region width reading landed in v1.3.4, schema 113).
- **Vehicle destructions** — the replay document carries `vehicles[].destruction` (human destroyer by xuid or bot by roster entry, players aboard, occupants killed with the vehicle read from the film: the biped's dead-state written in the destruction packet or after, and a parent reading that ties it to the vehicle; ejected then killed, killed just before, and end-of-round clean-up deaths are not counted) and the coverage block `coverage.vehicles.destructions` (`killedNoIdentity`, `killedCleanup`); the page reads these fields (`vehicleDestructionsOf`, "destroyed" line of the feed and of its "Vehicles" filter, "aboard" bracket in the language's plural). `destruction.causeKey` is set at request time by `service/replay_destruction_causes.go` (weapon key of the title registry, empty when the cause has neither key nor image), never written into the artefact. On 266 films with vehicles (1,687 named occupants): 1,554 killed read, agreement on 1,529 with the former proximity rule (1,589).
- **Map backgrounds held by the navigation mesh** (ADR 0048, amendment to ADR 0043) — native maps are baked with their mesh (read in the `any` module by `halo-infinite-files-reader` and `halo-infinite-map-images`): the rich background stays the base, the mesh serves as floor reference and crop mask (0.5 m by default, per-map settings in `map_fond_reglages.json`, levers `rogneAuNavmesh` and `sansNavmesh`); 20 native backgrounds re-baked, Live Fire without a mesh (named degradation). Wall plan (`MapBackground.plan`, boundary edges in world metres) in the sidecar for 111 backgrounds out of 114, native and Forge (`mapfond-build -plan-seul` adds it without re-baking); package `internal/mapfondsidecar`, the only reader and writer of the sidecar on LevelUp's side.
- **Map backgrounds cut to the outline of the mesh, height plan** (`halo-infinite-files-reader` v1.2.0, `halo-infinite-map-images` v1.3.0) — the components of the mesh that form the arena are chosen per map (an objective anchor within 2 m vertically, or at least 4 m2 with 90 % of the area on the render's matter; the largest otherwise): on fifteen Forge maps the largest component was the canvas floor. Silhouette mode (outline of the kept components, inner holes filled, 0.5 m margin), which takes precedence over the named-zones crop, and a final cut after the water (Deadlock: water outside the plan removed). User's verdict per map versioned in `map_fond_avis_2026-11-13.json` and `map_fond_avis_lot2_2026-11-14.json`, read by `mapfond-build -avis`; `-plan-seul -rogne-publie` cuts a published background without re-baking. 67 backgrounds re-baked and 41 Forge backgrounds cut without re-baking (variant not cached); Cliffhanger is cut too, by the user's decision, which the named-zones oracle records (`iouMedianAccepteRidgeline`: its reference counted the unplayable rocks), Yuletide and Recharge keep theirs, Vallaheim Firefight is left untouched, Live Fire and both Thunderhead have no mesh. Height plan image `<key>.plan.webp` (sidecar field `planImage`, same frame as the background): faces tinted by altitude on a six-step ramp checked by colour-blindness simulation, drop shadow on steps, covered edges dashed. Route `?variante=plan` on both background image routes (400 for an unknown value, 404 without a plan image).
- **Web: "Background: Render / Plan"** — global preference `replay-background-style` (`rendu` by default, `plan`), set in the replay's "View" panel when the background has a `planImage` and read by Tactics and "Terrain occupation" (`useMapViewPreferences`, `lib/replay/mapBackgroundVariant.ts`); one cache key per variant, a plan image that fails falls back to the render; the "Wall plan" layer is not drawn on the plan background, which already carries the walls.
- **Web: wall plan and orientation** — static "Wall plan" layer (switch `replay-show-wall-plan`, on by default) and orientation by clockwise quarter turns (`replay-orientation.<map_id>`, per map) in the replay's single projection; Tactics and "Terrain occupation" read the same preferences (`useMapViewPreferences`).
- **Replay: fixed turret, bots, place of death** — fixed turret chassis recognised, stray tracks dropped, bots named on a film without a kill feed (roster read in `BOT_METADATA`), place of death read per body (`IsolationDecoderRev` raised).
- **Desktop** — `pick_folder` IPC command ("Browse" button, a single permission, limited to `127.0.0.1`) and capability `can_pick_folder` true for the `desktop` profile only; ADR 0045 amended. The old interface files are removed on update (`hooks.nsh`) and on uninstall (`uninstall_cleanup_engine.go`).
- **Web** — compact sidebar foot and "More" menu, sliding references pane with pinned mode, tooltips opened on focus only when the focus comes from the keyboard (`lib/dom/focusVisible.ts`), `--scrim` token in place of absolute blacks and whites (guard rail extended to `bg-black` and `text-white`).
- **Web** — global tooltip layer (`components/ui/TitleTooltipLayer.tsx`): native `title` attributes are shown as app tooltips (visible in a shared window), opened on hover after 150 ms and on keyboard focus (a focus that does not come from the keyboard opens nothing), `aria-describedby` while shown; `InfoTooltip` opens on focus only when the focus comes from the keyboard (hover and click are unchanged); colour lint extended to `ring-offset`, `outline`, `decoration`, `accent`, `caret`, and `color-allow(<kind>)` now excuses only the named kind.
- **Game icons for grenades and abilities** — thumbnails extracted from the game's interface atlases, at the same paths; the resource pack changes (a single download for the desktop application); the unused `static/abilities-assets` folder is removed.
- **Respawn forecast model (`film.spawn_forecast`)** — tactical sidecar schema 7 (`analysis/tactical/reapparitions*.go`): each spawn carries its height, whether it is a respawn after a death, the source of that decision (film reading, or the named and counted 4 to 15 s gap fallback), the place of the previous death and the position and team of every other living player at that frame. Conditional logit over six variables (nearest enemy, enemies within 20 m, nearest teammate, distance to the death, frequency of the point, distance to the enemy centroid), weights per mode family in `data/titles/halo_infinite/reference/spawn_model.json`; `levelup spawn-model` refits and measures them (sections m1 to m4). Measured on the local fleet, each match being predicted without its own spawn points: the right named zone is in the top three 67 to 76 % of the time on Slayer, Fiesta, CTF, Strongholds and King of the Hill, and on Slayer a spawn point within 8 m of the real one is in the top three 62.8 % of the time (36.2 % by chance, 38.3 % by frequency alone); Oddball is not covered (too few matches). Line of sight was measured and left out (gain under 3 points). `tactical-rasters --backfill` rewrites v6 sidecars without `--force`. Nothing on screen yet.
- **Tactics: "Start / All lives"** — new `vies` parameter (`depart` by default, `toutes`) on the Tactics `raster` and `cellule` reads (body field, unknown value = 400 `tactical_lives_unknown`). Under `toutes` the respawn clusters gather every appearance of the player (first life, respawns after a death, round starts; a track that is none of these, a life cut by a replication gap, is not an appearance), and under a cluster filter the "routes" reading and its cell detail only count the routes of the lives that left from that cluster (the list of a clicked zone also follows the respawn spot chosen under Start: the cell detail used to ignore the cluster filter) (join `Route.DebutFrame` = `Spawn.Frame`, held by a test of `analysis/tactical`); the other readings keep their rule (matches with at least one life from the cluster). `depart` is the previous behaviour, byte for byte. Helper `reapparitionsDuJoueur` next to `spawnsDeDepart`, guard rail `archlint/no_local_spawn_depart_test.go` extended to the three flags; web toggle in the plan bar (`TacticalPlanVies.tsx`, `vies.logic.ts`), the cluster filter goes back to "All" when the value changes.

### Changed
- **Per-minute rates, one definition** — the seventeen inline per-minute computations of `internal/analysis`, `internal/service` and `internal/sync` go through four helpers of `analysis/indicators.go`: `PerMinute` (`x / (s / 60)`, eleven sites: kpi stats, explorer cadence, home highlight tile, squad synthesis KPIs, accuracy and intensity tabs, score-per-minute distribution, squad synergy, performance metrics), `PerMinuteOfCount` (`count * 60 / s`, one rounding: the two squad radar profiles, which would otherwise shift displayed values such as 0.23 to 0.22 for 3 kills in 800 s), `SecondsToMinutes` (per-match sum of minutes of the squad per-minute contributions) and `MillisecondsToMinutes` (squad emprise production, engagement curve and match intensity). Served values are identical bit for bit (characterization tests written before the change and asserted after; 109,800 profile cases compared). The only behaviour change: a negative played time is now excluded from the score-per-minute distribution buckets (it fell in a negative bucket before). AST guard rail `internal/archlint/no_inline_per_minute_test.go` (packages `analysis`, `service`, `sync`; literals 60 and 60000; allowlist empty) refuses a new inline per-minute division.
- **Squad charts** — placement as a heat map (`emprise/placementCharts.ts`, custom series), range roles as a ribbon (`charts/squadRangeRolesRibbon.ts`, tokens `range-role-front/mid/far`), rank strips at a shared amplitude (`charts/squadRankStripsChart.ts`, `hexComplement` no longer used there), assists as a sankey shared by Squad and match view (`features/_shared/assists/`); vocabulary guard extended (no « larbin » / « patron »).
- **Published bricks** — LevelUp consumes `halo-infinite-files-reader`, `halo-infinite-map-images`, `halo-api` and `halo-infinite-film-decoder` from their dedicated repositories (at the end of the release: `halo-api` v1.0.1, `halo-infinite-files-reader` v1.2.0, `halo-infinite-map-images` v1.3.0, `halo-infinite-film-decoder` v1.3.7); `libs/`, `go.work` and `go.work.sum` are removed, module paths renamed (`github.com/JGtm/...`). `halo-api` carries `retract [v0.1.0, v1.0.0]` (the ranking capture in its `v1.0.0` was not pseudonymised). Single resolver `internal/briques` (`go list -m -f {{.Dir}}`), script `scripts/briques-workspace.sh` to develop a brick in a clone (`levelup-briques.work`, never a `go.work`), `replay-equiv -update` accepted on a clone outside the repository and refused on the module cache. Docker, CI, Makefile, lefthook, Dependabot and baselines rewritten; the bricks' tests run by module path from `apps/go-api`, their lint lives in their own repository. File-size and function-length ratchets reduced to LevelUp's own tree.
- **Environment switches removed** — `LEVELUP_USE_SHARED_PROVIDER`, `LEVELUP_POSTSYNC_BURST`, `LEVELUP_SYNC_V2_DRYRUN`, `LEVELUP_PERSIST_NO_FETCH_CACHE`, `LEVELUP_LUSR_V2_MODE_COUPLING`, `LEVELUP_LUSR_V2_SQUAD_OFFSET`, `LEVELUP_WATCHER_BROADCAST`, `PRESTIGE_ENABLED` and `LEVELUP_LOG_JSON`; the image sets `LEVELUP_LOG_FORMAT=json`. Six variables are read once by `internal/config`; `os.Getenv` and `os.LookupEnv` are forbidden outside `internal/config` and `cmd` (`archlint` guard rail). Two compatibility branches remain, dated 2026-12-31. Automatic repair of rating gaps is removed.
- **Net FDA** — Solo versus Squad reads the match's native FDA (fallback on the canonical calculation), the losing-streak alert is judged on a drop in points (`TiltFDADropPoints` 2.5, high severity 4.5), the Help formula and `Assistances/2` in both `fields.toml` are corrected.
- **LUSR** — solver fallback without the kill and death counts when it does not converge (`LUSRRev` = `lusr-2026-11-09`): full replay at the first start (ADR 0047), non-converging matches receive a score.
- **Performance score on objective modes** (ADR 0047, `PerformanceScoreRev` = `perf-2026-11-15b`) — the `objective_participation` metric (award points) leaves the profile of the `arena_objectif` and `ranked_objectif` chains, which keep the combat profile (13 metrics, sum 0.92); the objective and the team's support graft onto it through the pure package `internal/sync/objectiveblend`: `note = (1 − α_obj − α_sout) × C + α_obj × O_obj + α_sout × O_sout`, `O_obj` the mean of the mid-rank percentile of the raw index (`narrative.RawIndex`, no 1.25 clip) and of the player's share of the team objective, `O_sout` the same on the support points per minute (`narrative.ObjectiveSupportPoints`, kills at weight 0.5, `analysis.PerMinute`) and the team support share, each against the player's own history in the same mode family (fallback on the objective matches of the window under 10, where `O_sout` keeps only the support share rank); `α_obj` = 0.12 + 0.38 × share, `α_sout` = 0.38 × support share, sum capped at 0.50. Symmetric: no floor, the objective can lower a score. Rows come from `duckdb.LoadObjectiveTeamRowsForPlayer` (one query per player, both teams, Campaign excluded); Halo 5 or a match without `match_objective_stats`: metric absent, combat only. Measured on 684 matches: median +0.6, 90th percentile of the absolute gap 11.8, 32 % of matches change tier.
- **Objective axis of radars and participation profiles** — one measure, `narrative.ObjectiveScoreOf` (`analysis/narrative/objective_match_score.go`), on the core of the performance score (`ComputeObjectiveTeamShare`, same weights, support kills at 0.5): `100 × min(1, S × N / 2)`, `S` = the higher of the player's objective share and support share in their team, `N` = players of the team (a fair share is 50, double or more is 100). Match view: that match alone, from the scoreboard (both teams already loaded), no history; axis absent without objective data (Halo 5, Slayer), never 0; the axis tooltip says "in this match". Ascension, Sessions and Squad synergy radar: mean of the match scores over the measured matches, team rows read in one query per scope (`ObjectiveStatsRepo.LoadObjectiveTeamRows`, `port.ObjectiveTeamRepository`), same `ObjectiveScoreMax` threshold. A match the measured player did not finish (outcome DNF, `ObjectiveTeamRow.Outcome` read from `match_participants`) is left out of the mean, like the performance score, in the single place that decides (`ObjectiveScoresByMatch`); its rows and those of teammates who did not finish stay in the team (size and totals). Squad radar: the axis is kept only when every player is measured (`allPlayersMeasured`), otherwise removed from all series, never 0: an ECharts radar has one indicator set and draws a missing value at the centre; the web radars derive their indicators from the axes common to all series (`radarAxes.ts`). Campaign challenges: the `objective` axis samples the same per-match score instead of the constant 0.0 placeholder. Removed (dead code): the aggregated index (`ComputeObjectiveIndex`, `ObjectiveIndexRepository`, `LoadObjectiveIndexInputs*`), the Squad V2 radar (`BuildRadarSeries`, `charts.radar` of the contract, its `squad.radar.*` strings), `BuildMatchRadar` and `MatchNarrativeSection`. Campaigns already started on the `objective` axis: at the first start after the update, the starting point of each active or paused one (`snapshot_value`, `snapshot_sample`) and its match count are recomputed on the current measure and its evaluation is emptied (current values, Mann-Whitney test, closure suggestion) ; completed and abandoned campaigns stay as they were. The revision `campaign.ObjectiveAxisRev` is stored per player in `sync_meta` (`campaign_objective_axis_rev`) once every campaign is recalibrated, in the same start-up pass as the scoring revision (`scoringrevision`, ADR 0047).
- **Spartan life at 229 points** (ADR 0047, `LUSRRev` = `lusr-2026-11-15`) — `games.DefaultEffectiveHpToKill` 225 → 229, `effective_hp_to_kill` of `config/titles/halo_infinite/constants.toml` and `/bootstrap`: measured on the "damage taken" counter of 1 614 replays (229 in 99.6 % of the lives without shield recharge; the game files say 90 + 140 = 230). The relative performance score does not move (percentiles are scale-invariant); the Efficiency and Resistance figures shift by about 2 %. Both revisions rise together: one recalculation at the first start (`ApplyScoringRevision` compares the composed value, test `…DeuxMonteesUnSeulRecalcul`).
- **Behaviour alerts localised** — eleven sentences move to the `internal/i18n/messages/patterns.toml` catalogue.
- **Writes** — awards and the `psa_checked_at` marker written after the alias, match intensities not written are logged and counted, unreadable rows are logged, the `duckdb.OpenReadWrite` surface frozen by a dated list of 43 files, exception lists dated from git.
- **Architecture, steps 4 to 8 (architecture plan, closed)** — HTTP: handlers hold port interfaces and no longer import the `service` package or a sync engine, `api/wire` carries neither SQL nor `database/sql`, static files and the web page live in `api/handlers`, the classification of a read failure goes through `platform/dbfault`, session purge is a background task declared in the four profiles. Storage: all SQL and all `database/sql` leave `service/`, `analysis/`, `progression/`, `scheduler/`, `prestige/` and `port/` for repositories behind ports (`importstore`, `cronstore`, `profilerepo`, `worldrepo`, `sqlfrag`, `playerresolve`); the "not found" error is a domain error; four guard rails at ceiling 0. Multi-title: `service/` imports no title package any more (16 imports brought to 0), a title with no replay gets `ErrCapabilityNotSupported`. Web: feature boundaries checked with no per-file exception, `echarts` imported from a single folder, network calls through the common client (`api.getText`, `api.getStatic`), eleven hand-sorted tables moved to TanStack Table (`useColumnSort`), chart statistics in `lib/charts/stats`, single read of the bootstrap, the 2D Replay page becomes a feature page, hand-written API types replaced by the generated contract (the `GET /settings` contract is completed: 56 fields instead of 30). Closure: identical witnesses before and after on 90 routes (12 of them for Halo 5). Dated remainders, not held at zero: `os.Getenv` outside `internal/config` (13 in a dated list), `fetch` outside the client (4), API types sharing a name with a contract schema (11).
- **Link previews** — language of the link (`?lang=`), then the crawler's, then the fallback language; the "Copy link" button carries the sharer's language.
- **Licences** — origin of the bricks' data written down, `coupe.png` removed, `sbsp.xml` credited to Infinite Runtime Tag Viewer, `halo-api` ranking capture pseudonymised, real identities replaced in the `apps/` fixtures (registry `IDENTITES_APPS.tsv`, guard rail extended).
- **Baking at 30 frames per second** (`internal/replaybuild/cadence.go`, 33 ms step, single source of the baking step and of the freshness criterion) — a replay is up to date when its schema AND its step are the current ones: "stale cadence" server side (header `X-Replay-Cadence-Stale`) and admin badge, a 100 ms replay stays readable and nothing is rebuilt on its own. The truth bench (`internal/replayverite`) states its time tolerances as durations (life 650 ms, death 250 ms) and counts a vehicle outside the envelope once per pass, so one verdict holds on both grids; `cmd/zone-attribution` takes `-max-gap-ms` in place of `-max-gap`. Route `GET /assets/{title_id}/kill-sources` for the icons, icon and killed count on the "destroyed" line. Two FALSE results of the corpus gate, entirely due to the grid, are accepted by the user.
- **Film decoder v1.3.6 then v1.3.7 (`SchemaVersion` 116)** — v1.3.6 (115): match facts independent of the grid step, bit-by-bit passes behind the frame walk, vehicle positions and occupant aim corrected. v1.3.7 (116): the direction of a shot comes from the shooter's aim (measured: 1.3 degrees median of the heading towards the nearest enemy); `shots[].p` and `coverage.shots.aim` are mirrored into the served document, the OpenAPI contract and the web types; the frame walk is shared between the damage source and the baking (`decodeKillSource` opens the film context and hands it to the baking, which no longer walks the frames again: no output changes, baking big matches is 15 to 25% faster); the `[[decision]]` section of `config/replay_corpus.toml` classes a FALSE result or a net accepted by the user as "accepted", read strictly by the corpus gate, and a decision with no effect is reported on a full run.

### Security
- **Dependencies** — `undici` 8.12.4 (via `jsdom`), `vitest` and `@vitest/mocker` 4.1.12 (`npm update`, ranges unchanged) and `minimatch` 11 (three targeted overrides: `eslint`, `@eslint/config-array`, `@typescript-eslint/typescript-estree`); `npm audit` at 0 vulnerabilities. These are development dependencies: nothing of them ships in the application. The `glib` alert (Rust, 0.18.5, pulled by `gtk` for Tauri's Linux targets) is not compiled on Windows (ADR 0045) and is only fixed by moving Tauri to gtk-rs 0.20: close it as not applicable or follow it with the next Tauri upgrade.

### Removed
- **Win probability** — capability, fields of five OpenAPI schemas and of `SkillSnapshot`, `platform/duckdb` readers, Synergies and Progression columns; the calculation and the stored column do not change.
- **Commands with no user** and the callerless code they held: 96 commands removed, 17 restored after comparing unreachable code (the only callers of 63 functions), four more removed with their code (world leaderboard, Halo 5 read trial); `docs/COMMANDS.md` documents the maintenance commands kept.
- Coach pattern alerts that were never fed (`PatternReport`).

### Fixed
- **Logs and boot** — writer and long-read holds journaled once per episode, plus a line that is always written past 30 s, and the silenced count written at close (`sharedprovider/hold_journal.go`), LUSR solver fallback summed up per replay, legacy `streak` table dropped (`drop_streak_legacy_v1`), accuracy read as a ratio for records (`records_accuracy_to_ratio_v1`), career snapshot write on its own bounded context, Halo 5xx outages of the world leaderboard and of the catalog expansion summed up in one line per pass, 429 responses lowered from WARN to INFO and counted (still one line each; WARN only for a pause longer than 30 s), desktop compaction of superseded passes at boot (`CompactPassesAtStartup`, its own per-title backup outside the migration backups, 75 s budget, non fatal).
- **Regeneration banner during compression** — the pause or game wait of a queue that only compresses read "Regeneration paused: 0 of 0"; two dedicated sentences (fr, en) only say that compression is paused or waiting for the game to end.
- **Device-code sign-in** — a Halo exchange that fails because the services do not answer (timeout, network, 5xx, 429, 408) carries the new code `halo_unreachable`, distinct from `halo_exchange_error` (account refused); both have their own message in every language (`platform/auth/xbl_exchange_failure.go`).
- **Browser sign-in** — the Halo exchange of the hosted callback (`/login?oauth_error=`) and of the desktop browser sign-in (attempt, polling, return page) picks its code through the single helper `haloExchangeFailureCode` (`handlers/auth_halo_exchange_code.go`): `halo_unreachable` when the services do not answer (timeout, network, 5xx, 429, 408), otherwise the existing refusal code (`halo_exchange_failed`, unchanged; the device code keeps `halo_exchange_error`). The logged error carries `error_code`. The web maps `halo_exchange_failed` and `halo_unreachable` onto the device-code messages (`common.device_code.err_halo`, `err_halo_unreachable`) instead of the "try again" message. Guard rail `archlint/halo_exchange_failure_code_unique_test.go`: `HaloServicesUnreachable(` is only called from the helper in `internal/api`. `XboxOAuthHandler.WithCodeExchange` replaces the code exchange in tests.
- **Home without a match** — the state shown is the real state of the sync, read from the server (`GET /players/{player_slug}/sync/status`: in flight from any source, the player's own job, remaining delay of the manual sync) instead of "Sync in progress" whenever the match total is zero; the sign-in state follows `reauth_required` and the player's write access, not the session's `auth_state`; no action is offered during the manual-sync delay (`features/home/HomeFirstSync.tsx`, `service/sync_jobs_status.go`). The sync jobs now carry their game (`Metadata.TitleSlug`, `jobs.Store.LatestSyncJob(player, title)`); the bootstrap serves `own_halo_xuid` (the account `reauth_required` is about) so the sign-in state only shows on that account's own profile; a failed status read shows an error block with a retry action.
- **Feedback reports** — the app version comes from `/bootstrap` (`app_info`, Windows app) instead of always reading `unknown`.
- **Replay corpus gate** — `replay-build` recompiles without cgo, the log level is read in `logging`.
- **Decoder (v1.3.1)** — record creation for builds HI_1_11_0 to HI_1_13_0 (the game skips the mask under a gate at 0 and writes no gate for ten archetypes with an empty creation mask: 35 packets lost since v1.0.1 are read again) and view A loads (genres 12, 14, 106) limited to the builds where they are proven. On HI_1_9_0 and HI_1_10_0 their real layout remains unestablished.
- **Corpus gate** — two bounded requalifications (counters moved to the frame walk, the new destructions block); the truth-bench false positive on the smoke-bubble fallback of one film is accepted as investigated.
- **Comparison** — the privacy banner and the "partial data" warning, which the server never emitted, are removed from the page.
- **Decoder** — validation of a map with an invalid region, index bits of a local module with more than two regions, a region index with no row reads zero bits as the game does.

## [8.1.3] - 2026-11-11

### Fixed
- **Browser sign-in never completed on the Windows application** — the startup gate (`StrictHost`), which stays in front of the router for the life of the server, refused the Microsoft return (`GET http://localhost:<port>/auth/xbox/callback`) with `421 desktop_host_refused` before the router guard that allows it. `StrictHost` is now a method of `DesktopGate` and applies the same exemption (`isBrowserCallback`); end-to-end test in `-mode desktop` (`TestE2ERetourConnexionNavigateur`), red on the installed 8.1.2 binary.
- **First-run assistant** — the device-code step shows the same block as the Xbox sign-in screen (label, selectable code, "Copy the code" button); the "Saved" badge sits on the toggle row instead of floating over the introduction text.

## [8.1.2] - 2026-11-11

### Fixed
- **Interrupted first sync no longer leaves a permanent gap** — a delta sync stops at the first known match, so a first sync cut short (shutdown, lost page, cap) left the older history unreachable. The engine now records the end of history per player (`sync_meta.history_complete_at`, written when a full-mode pass receives an empty page with no error); until it is recorded, every delta runs in full mode, skipping known matches and fetching the older ones, bounded by `MaxMatches` per pass.
- **Auto-sync dead until restart when no token resolved at boot** — the token pool was `nil` without a credential (or when every exchange failed, as during a Halo services outage), so the scheduler skipped every player until the next start. The pool is now created empty (`PoolOptions.AllowEmpty`) and filled by the periodic re-scan; a successful sign-in (device code or browser) re-scans the store at once and runs a sync cycle (`AuthCompletion.WithOnCredentialsWritten`).
- **Player without a database skipped forever by the scheduler** — a missing player database was a skip reason ("initial sync never run"); the desktop application never called the initial sync, so a player who signed in after boot stayed on "Sync in progress" (issue #192). The scheduler now runs the first sync itself; the engine creates the database.
- **Squad performance per session read the main player's score only** — `session_timeline[].squad_perf` is now the per-session average of each match's squad performance (members with a score, same rule as `attachSquadPerformance`), and is omitted instead of `0` when no score exists.
- **Power-up pad counted as a rack weapon** — a bonus pad tiered as a ground pad entered the `rack` resource under its family key; `tallyTiers` now skips power-up families (`equipmentusage.IsPowerupFamily`).

### Changed
- **"Cumulative engagement gap" and "Cumulative damage balance" hidden** on Squad, Sessions and Time series behind one constant (`CUMULATIVE_GAP_CHARTS_SHOWN`), components and tests kept, pending a redesign.
- **Objective evenings note** no longer appends the frequency sentence; **Microsoft notice** in the footer drops its introduction (`common.footer.microsoft_notice_intro` removed).

### Security
- **Go 1.26.11** — standard library fix for `net/http` (GO-2026-6859, reachable according to `govulncheck`); `go.mod`, `go.work`, the bricks and the build image move together.

## [8.1.1] - 2026-11-09

### Fixed
- **Scoring revision stored despite a non-converging match** (ADR 0047) — a match whose TrueSkill solver does not converge no longer makes a player's full recalculation partial, so the revision is stored instead of being retried at every start. The match is counted apart (`skipped_not_converged`) and gets no new score; other failures still make the recalculation partial.
- **Version shown by the site** — the deployment now reads the version from the repository instead of the latest tag reachable from `main`. The site and its notification announced v8.0.7 after the 8.1.0 deployment, because that release's tag was not in `main`'s history.

### Changed
- **Update files out of the version page** — the engine installer, the resource pack with its signature and `latest.json` move to a single `updates` release that is never marked latest. Applications from 8.1.1 read `releases/download/updates/latest.json`; an installed 8.1.0 is not offered this update and takes the full installer once. The engine installer's separate `.sig` is no longer published, its signature being in `latest.json`.
- **Version page in English**, with a link to the French release notes.
- **Four dedicated repositories published** for the file readers, map images, film decoder and Halo API (ADR 0043); LevelUp still builds from `libs/`.

### Security
- **Identity headers removed on cross-host redirects** — the guarded HTTP client strips them when a redirect leaves the original host.

## [8.1.0] - 2026-11-09

> The Windows application. LevelUp now also ships as an installable per-user Windows application: a Tauri 2 shell that runs **the same Go server** as a child process and shows **the same web interface** in WebView2. On the server side it rests on one new concept, the **deployment profile** (ADR 0044), and on a written shell-to-server contract (ADR 0045). The release also carries the N-language application (ADR 0040), the Go bricks under `libs/` (ADR 0041 to 0043), the Explorer and Summary work, and replay fixes.

### Added
- **Media library follows the disk** (ADR 0046) — renaming or moving a capture in the file explorer keeps its card, likes and match link; a file that is gone is listed under "Missing files", comes back by itself when it returns, and can be merged into another card or forgotten. A converted video stays playable when its original is deleted. If a whole folder is unavailable or half of it vanishes at once, nothing is hidden without confirmation. Indexing no longer re-reads unchanged files in full.
- **Recycle Bin on the desktop application** — deleting a media from the app sends its original to the Windows Recycle Bin, with an explicit message; a drive without a Recycle Bin deletes permanently, and says so. New "Show in Explorer" action.
- **Automatic recalculation of custom scores** (ADR 0047) — when an update changes the LUSR or performance score formula, every player's history is recomputed at startup. The first start after this version recomputes each player once.
- **LevelUp for Windows (desktop application)** — Windows 10 or 11, 64-bit, per-user NSIS installer with no administrator rights: the program goes to `%LOCALAPPDATA%\Programs\LevelUp`, the data to `%LOCALAPPDATA%\LevelUp`, which an uninstall never deletes (a reinstall finds it again). The shell (`apps/desktop`, Tauri 2; Rust is allowed under `apps/desktop/src-tauri` only, with no business logic) launches the server binary as a sidecar with `-mode desktop -arret-sur-stdin`, owns the window, the tray and the updater, and stops the server cleanly before closing. The WebView2 runtime is installed by the Evergreen bootstrapper when missing. One version number runs through the git tag, `Cargo.toml`, `tauri.conf.json` and the server's `-ldflags`, and `release.yml` refuses any difference. Single-user, autonomous, Windows only (macOS and "connect to a remote server" are not part of this release). Operator notes: `docs/RUNBOOK_DESKTOP.md`.
- **Installer not code-signed, updater signed by its own key** — Windows SmartScreen warns at each installation (the download page walks through "More info", then "Run anyway"). The updater is signed by a Tauri key pair independent of any certificate; `latest.json` is signed and published on GitHub Releases; the update is offered, never imposed, and the installer runs only after a clean stop of the server (an installer cannot replace a running executable). The release fails before compiling when the signing secret is missing. Rotation and backup of the key are written in ADR 0045 (D-16).
- **Updates download the engine only** — the Windows installation is two units: the engine (application, server, compiled front) and a resource pack (images, sounds, reference data, ffmpeg) identified by the fingerprint of its manifest. The first installation is complete and works offline; an ordinary update downloads about 30 MB instead of 152, and the pack is downloaded again only when it changed (in the background, never during a match, checked by signature and SHA-256, and ready **before** the engine that requires it is installed). The hosted image embeds the pack and refuses to start when its pack is not the engine's. Settings > Application > Resources shows the state. ADR 0045 D-30, runbook `docs/RUNBOOK_DESKTOP.md`.
- **Update notes in the language of the dialog** — `latest.json` carries `notes` (French) and `notes_en`, taken from the first section of `docs/FR/RELEASE_NOTES.md` and `docs/RELEASE_NOTES.md`; the workflow fails before compiling when that section does not carry the version of the tag. The shell picks the language from `config/locales.toml`. A download watchdog stops an update that receives no byte for 60 s or lasts more than 60 min and releases the check lock.
- **ffmpeg shipped** — the official LGPL build (about 80 MB, `--enable-version3` without GPL components, pinned by URL and SHA-256) is installed next to the server with the LGPL text, the source link and `apps/desktop/THIRD_PARTY_NOTICES.md`. A single resolver (`internal/media/binpath.go`: `LEVELUP_FFMPEG_DIR`, then the executable's folder, then `PATH`) replaces the scattered literals, with an archlint ratchet.
- **H.264 encoder chosen by capability** — the shipped ffmpeg has no libx264: the server lists the encoders once (`ffmpeg -encoders`, cached per binary path), tries `libx264`, then `h264_mf` (Media Foundation), then `libopenh264`, with a real one-frame trial per candidate and a logged fallback; HLS transcoding is refused before any launch with a typed error (`ErrNoH264Encoder`) when none works. The Media page shows an explanatory block on a Windows N or KN edition (no Media Foundation) with a link to Microsoft's Media Feature Pack; the verdict is published by `/admin/health` and `/bootstrap` (`media_h264_missing`).
- **Deployment profile (ADR 0044)** — one `Deployment` concept (`hosted`, `desktop`, `demo`, `dev`) resolved **once** in `internal/config` from `LEVELUP_ENV`, `LEVELUP_DEMO_MODE`, `LEVELUP_AUTH_MODE` and the launch mode; `AuthMode` (a derived `desktop` value that is not an accepted `LEVELUP_AUTH_MODE`), the listening host (forced to loopback in `desktop`) and the fine-grained capabilities are derived, never set by hand. `/bootstrap` publishes the capabilities (`can_use_compact_chrome`, `can_login_via_browser`, `can_compare_accounts`, `can_watch_game_process`, `can_integrate_shell`, `can_schedule_refresh`, `can_backup_to_folder`, `can_import_from_site`, `can_export_for_desktop`, `can_report_diagnostic`, `can_limit_memory`, `can_offer_windows_download`, `can_update_app`, ...) and the web branches on them, never on the profile name. Background tasks are declared per profile; an archlint ratchet forbids any new read of `.DemoMode`, `.AuthMode` or `LEVELUP_ENV` outside the resolver. `-mode desktop` together with `LEVELUP_DEMO_MODE=true` is refused at startup.
- **Shell-to-server contract (ADR 0045)** — the server announces `listening`, `ready`, `failed{state}`, `stopping` and `stopped` on stdout (a single writer; `notification` and `shell_settings` events join them); it stops on stdin EOF or on `POST /api/v1/internal/shutdown` (loopback only, constant-time secret header), and a clean stop is the log line `arrêt: terminé clean=true` with no remaining `*.wal`. `/desktop/enter?secret=` (single use) sets the shell cookie suffixed by the port; `/health` is the only open route; the `Host` is checked strictly. The shell's strings come from `GET /api/v1/desktop/strings` (`internal/i18n/messages/desktop.toml`) with a fallback catalogue generated at build time in every language of `config/locales.toml` for the states where the server does not answer. Both sides are tested against a fake of the other (a Go fake sidecar under `apps/desktop/testdata`, a fake launcher in the tests of `cmd/server`).
- **Stable port and one server per data root** — the port is stored in `<DataRoot>/desktop/port` (the browser origin includes the port: a random port would empty `localStorage` and IndexedDB at each launch); if it is taken, a free one is chosen, written, and a warning is logged. A kernel lock `<DataRoot>/levelup.lock` (`internal/platform/instancelock`) makes a second holder fail (`ErrInstanceDejaLancee`, `failed{state:"locked"}`). In `desktop` the session secret is generated at the first launch and written `0600` to `<DataRoot>/auth/session_secret`; the public default secret is never used.
- **Tokens sealed by the Windows vault (ADR 0023 amended)** — a `TokenCipher` port in `platform/auth` with two implementations chosen by the profile (capability `TokenVault`), `plain` (hosted: files byte-identical to before) and `dpapi` (`CryptProtectData`, current-user scope): the sensitive fields of `watcher_tokens/{xuid}.json` and of the watcher state file are sealed field by field, a `cipher` field says how, a `plain` file is rewritten sealed at the next write, and a sealed file copied to another account or machine is unreadable on purpose (typed refusal `ErrTokenFileSealed`, logged once per file and per process, counted). `token-import` and `token-capture` write through the same port. The single-source rule and its sentinels are unchanged.
- **Pooling granted to the local user (ADR 0038 exception)** — in `desktop` the pooling decision is recorded `granted` with the basis `desktop_single_user` for the only token of the machine (capability `PoolGrantedToLocalUser`); an existing decision is never overwritten and the consent banner stays hidden.
- **Sign in through the default browser** — authorization code flow with PKCE S256 and a loopback return address `http://localhost:<port>/auth/xbox/callback` served by the local server; `GET /api/v1/auth/xbox/login` returns the `authorize_url` and opens an attempt bound to the shell session (`state` of 32 bytes, single use, 10 minutes, strict loopback `Host`). It ends at the same arrival point as the device code (`AuthCompletion`: tracked profile, sealed tokens, profile gate of ADR 0035), a return page in every language says "Signed in, you can close this tab", and the setup assistant moves on by itself. The device code stays as a fallback, and no sign-in page ever opens inside the application window. The shared public Azure application must list `http://localhost/auth/xbox/callback` as a redirect URI (a port is accepted on `localhost`). The `code` and the `state` never reach the logs.
- **Wake-up sequence and `refresh-only` mode** — under the `WakeSequence` capability (desktop only): an immediate sync tick when the last cycle is older than the interval, a token check at boot for each tracked profile (dead token: `reauth_required` and the banner; no network: nothing marked, retry with a growing delay), and the same sequence when the wall clock and the monotonic clock differ by more than 2 minutes (Go's monotonic clock does not count the Windows sleep). `-mode refresh-only` is a mode of the same binary: it takes the instance lock, opens no database and binds no port, rotates the tokens and exits 0, and does nothing when the application is open. The setting `scheduled_refresh` (off) creates the per-user scheduled task `LevelUp\Refresh-<8 hex>` (every 6 hours, no elevation, definition imported as XML so that `StartWhenAvailable` resumes after a sleep); the suffix fingerprints the data folder so a test or another installation never touches yours; the task is rewritten at each start with the setting on.
- **Game mode** — `internal/platform/gameproc` lists the Windows processes (ToolHelp32, names only, never the game's memory) every 15 s under the `GameProcessWatch` capability, with the executable names declared per title (`process_names` in `title.toml`; `HaloInfinite.exe` for the built-in title). While the game runs, the heavy-work gate (`HeavyWorkAllowed`, `scheduler.runHeavy`) holds replay cooking, data-health audits, asset-name sweeps, the catalog refresh and the world leaderboard, and the post-sync film decoding waits for the match; when the game closes, a sync is requested (60 s debounce) if automatic sync is on, which it is by default in the desktop application. Setting `game_process_watch` (on). Journal: `game_mode: enter` / `leave`.
- **Notifications, tray icon and startup with Windows** — all off by default, under `ShellIntegration`: `native_notifications` relays the bell notifications (sync done, sync error, challenge, streak, record, rank) as Windows notifications when the window is hidden or not in the foreground, only for the signed-in account, with the text of the catalogue in the player's language; `close_to_tray` makes the cross hide the application in the notification area (menu Open / Sync now / Quit; "Sync now" is a `sync` command written on the server's stdin; the icon exists only while the setting is on, and if it cannot be created the cross quits instead of hiding); `start_with_windows` adds a per-user `HKCU\...\Run` entry that starts the application minimized (`--minimized`) and respects an entry the user disabled in the Windows task manager.
- **Parquet backup, restore and import from the site** — `backup_dir`, `backup_interval` (whole hours, 1 to 168, default 24) and `backup_keep` (1 to 60, default 7): a set `levelup-<YYYYMMDD-HHMM>/` holds one zstd Parquet per table of every database, the schema, the configuration, account and token files, and `manifest.json` with the SHA-256 of each file (the archived films are excluded). A set is built in a `.partial-*` folder renamed at the end; databases are read through the held-read door with a bounded lease wait per table, a busy database makes the set `partial`, rotation deletes only `levelup-*` folders and always keeps the latest complete set, and no set starts during a game. The folder is validated by the server (absolute, existing, writable, not under the data folder). Restore: `levelup-server.exe -mode restore --from <set> --to <data root> [--dry-run] [--force]` (alias `levelup backup restore`), which verifies every checksum and refuses while any server holds the instance lock. On the hosted side `POST /export/desktop/token` (one-shot 256-bit token, 15 minutes, only its fingerprint kept) and `GET /export/desktop` (one export per hour and per player) deliver a zip of the player's matches (match registry, participants, medals, highlight events, enrichments; never a token, an account or another player's data); in the application `POST` / `GET /import/site` downloads it (https only, no redirect, bounded size and time, entries checked against the closed list and the sums) and adds the matches it does not have through a dedicated INSERT-only persister (`persist.ImportPersister`). Default title only for now.
- **Diagnostic report and memory ceiling** — `POST /api/v1/desktop/diagnostic` writes `<DataRoot>/diagnostics/levelup-diag-<YYYYMMDD-HHMM>.zip` (the last 5 MB of each log, `app_info`, redacted settings, scheduled task state, schema diagnosis of each database); forbidden keys are removed from the documents and a `Scrub` pass clears the log text (headers, JWT, Microsoft tokens, `key=value` pairs, URL parameters, exact values of the process secrets), checked by a test. The setting `memory_limit_mb` (0, or 1024 to 32768) sets the DuckDB `memory_limit` of each open database, live and at every connection open (0 = server default, 512 MB); the process resident memory is published as `levelup.process.rss_mb` and shown in Settings.
- **Periodic CHECKPOINT in the desktop profile** — `desktop_checkpoint_interval` (default 5 minutes, 30 s to 1 h) checkpoints every database held read-write by the process, under the write lease (a database in a write batch is skipped and counted), logged with its duration, failures counted (`levelup.checkpoint.periodic`); an archlint ratchet pins the single CHECKPOINT site.
- **Film archive: movable folder, zstd chunks** — the archive root (`film_chunks/`, `film_manifests/`) is the setting `film_archive_dir` (default `data/cache`), with its occupancy shown, a disk alert per volume, and the choice not to archive offered in the first-launch assistant (never in the installer). Chunks are stored in zstd level 3 at reception when that shortens them (`filmcache.Write`, the single write point; raw, zlib and zstd are recognised by header); `levelup film recompress` converts existing chunks one film at a time (decoded back and compared before an atomic replacement) and `levelup film archive-move` relocates the archive, both launched by the user, never automatically. The `source` layer stays the only importer of the zstd library (ratchet `no_raw_film_bytes_outside_source`) and the decoder's layer revisions are unchanged.
- **System language and time zone at first launch** — under the `AdoptSystemLocale` capability: `internal/platform/syslocale` reads the Windows registry and the preferred UI languages and maps 139 Windows zone keys to IANA; a value already written in `app_settings.json` always wins and nothing is rewritten; a system language absent from `config/locales.toml` gives `en`; an invalid zone falls back, logged, to `Europe/Paris`. The server now embeds the time-zone database (`time/tzdata`): it used to fail to load any zone on a PC without Go installed.
- **Desktop interface** — a sidebar (the mobile layout's) replaces the top bar and the footer under `can_use_compact_chrome`: brand, title selector, player and bell, sections, then Help, Report a problem, Settings, theme, About and version; foldable to a 56 px icon rail (button and `Ctrl+B`, state remembered, automatic fold under 1,100 px without overriding a manual choice, tooltips, flyout menu of a section's tabs, 16 Lucide glyphs copied under ISC). The "About" window (modal, focus trap) shows the version, the update block with a working "Check for updates", licences, third-party notices at the release tag, the Microsoft notice, the data folder with a "Copy" button, privacy, terms and the diagnostic report. The home keeps its identity banner and indicators without the cover image; the References (maps, weapons, medals) open in a docked pane to the right of the page (`Ctrl+Shift+L`, 280 to 640 px, width remembered); links that open a new tab go to the default browser and the window never opens a second one; the "Rankings" tab is hidden by `can_compare_accounts` (the application follows one account) with an honest empty state on its address.
- **"Download LevelUp for Windows" page and Microsoft notice** — an anonymous route offered only by the hosted instance (`can_offer_windows_download`), in French and English, with the requirements, the data location and the SmartScreen walk-through, and a link to the latest release in the footer; the notice imposed by Microsoft's Game Content Usage Rules ("Halo Infinite © Microsoft Corporation. LevelUp was created under Microsoft's ...") is in the web footer and the About window, its text kept in English in every language.
- **Windows build and release pipeline** — the `go-test-windows-cgo` lane of `ci.yml` (CGO, the server build, `cmd/server`, `diskfree`, the `_win.go` file, the Windows-only packages of the bricks) on `release/**` and pull requests to `main`; `release.yml` builds the installer (unsigned on `release/**`), and on a `vX.Y.Z` tag signs it, checks the single version number, plays `apps/desktop/scripts/e2e-install.ps1` (silent install, two launches, close by `WM_CLOSE`, clean stop with no `*.wal`, silent uninstall, data kept; job `desktop-e2e`) and publishes the release with `latest.json`. The grammar CI job is split in three batches.
- **Go bricks under `libs/` (ADR 0041 to 0043)** — `libs/gamefiles` (game file readers), `libs/himap` (map images), `libs/film` (film decoder, façade `libs/film/decfilm`, its layer fingerprints kept by a historical frame) and `libs/haloapi` (`xblauth`, `infinite` including the UGC map and GameCMS services, `halo5`, `xboxlive`, and the public recorder `haloapitest`) are separate Go modules linked to `apps/go-api` by `go.work`, with no `replace` and no `require`; the import table is `archlint/briques_imports_test.go` and `make libs-test` replaces `./...` across module boundaries. `haloapi` is stateless and policy-free (the `Doer`, `Retry`, `Endpoints`, `ClientAzure`, `Descriptor`, tokens and language are all passed in; film bytes stay compressed, `filmfetch` decompresses); the operation stays in `platform/auth`, `games/halo_infinite/haloadapter`, `games/halo_5` and `sync/filmfetch`. Four bricks are publishable from the single repository (`gamefiles` GPL-3.0 because of `ooz`; `himap`, `film` and `haloapi` AGPL-3.0), with one README per brick whose example is compiled by `example_test.go`; version tags `libs/<brick>/vX.Y.Z` are set by the maintainer alone, `v0.x` without a stability promise.
- **Summary: performance score by map and by mode** — the "By map" and "By mode" charts now carry a curve of the average performance score (0 to 100, right-hand axis) over the result bars. Each point takes the colour of its tier; the curve breaks on a column with no scored match (unfinished matches have no score).
- **Administration: translations form with one input per language** — the form that edits map, mode and weapon names offers one field for each language of the application, instead of a fixed French and English pair.
- **Ready for more languages** — the list of the application's languages is declared once; every text of the pages, of the server and of the exports reads it, so adding a language no longer means going through each page.

### Changed
- **Three path roots (ADR 0008 amended)** — `title.Roots` separates `ResourcesRoot` (program resources: replay reference data, `metadata-prebuilt.zip`, static files), `DataRoot` (databases, tokens, caches, generated overlays) and `LogsRoot`, resolved once in `internal/config` (`LEVELUP_RESOURCES_DIR` or `LEVELUP_REPO_ROOT` or detection, `LEVELUP_DATA_DIR`, `LEVELUP_LOGS_DIR`; a `.env.local` sets none of them); the replay children receive the three roots; the default layout is unchanged. An archlint ratchet forbids reading `RepoRoot` outside `internal/config` and `PathResolver` (frozen allowlist, only shrinks). The Dockerfile and `docker-compose.yml` drop `LEVELUP_ROOT` and `LEVELUP_DATA`, which nothing read, and set the three roots.
- **One server per data root, on every profile** — every server profile (hosted, dev, demo, desktop) now takes the instance lock `<DataRoot>/levelup.lock` at boot, before the port: a second server on the same root is refused (`locked`), and `-mode restore` can find the lock held by whatever server runs on the root it would replace databases in.
- **A failed migration stops the boot, with a copy beforehand** — a migration error, a lock still held after the bounded retry (a forced stop on Windows, an antivirus, a backup tool) or a database written by a newer binary (`title_schema_version` read through a short read-only connection, `ErrSchemaNewerThanBinary`) no longer lets the server limp on: it stays on the start-up gate with a **non-retryable** 503 state (`locked`, `migration_failed`, `schema_newer`), logs the error and exits non-zero. When steps are pending, the closed database and its WAL are first copied to `MigrationBackupsDir` (`<base>.v<version>.<date>.duckdb[.wal]`, two kept, refused when the free space is insufficient). The web start-up screen tells these states apart and waits longer while the server answers `migrating`.
- **Clean stop on Windows** — a single shutdown request (`requestShutdown`, under `sync.Once`) serves the signals, the `-arret-sur-stdin` EOF and the secret shutdown route; the dev launcher `cmd/devlaunch` holds the server's stdin so that `air` stops it the same way. `main.go` is split into `boot_*` files (configuration and migrations, providers, auth and persist, background tasks, router and shutdown) by pure moves.
- **Expirations on the wall clock** — a cached token's deadline drops its monotonic reading (`time.Now().Round(0)`): Go's monotonic clock on Windows does not count the sleep, so a laptop woke up with a token it thought alive.
- **A device-code sign-in persists the refresh token in every authentication mode** — including `none`, where it used to be lost; the tracked profile, the replay at profile creation and the in-memory replay of tokens if the directory has not created the profile yet follow (`AuthCompletion`, formerly `DeviceCodeCompletion`). A single-user installation therefore keeps syncing after the first hour.
- **Replay sounds in Opus** — the 184 WAV files become Ogg Opus 96 kbit/s (84 MB down to 4.9 MB), loops rendered to the sample, after a listening test; the shipped weapon sounds are Opus too. Accepted risk: Safari on iOS on the hosted site.
- **Uniform page headers** — `PageHeader` (one `h1` of 20 px, a 13 px lead, a fixed-height title zone and a tab row that is reserved even when a section has no tab, sticky when it has some) on the seven sections of `L1_SECTIONS` other than the home, with a lead per section in every language, tabs filtered by capability, identical on the site and in the application; the home keeps its identity banner and the Squad renders its header in its own layout. A guard test pins one row per section and the lead's wording.
- **Fonts self-hosted** — Roboto (variable 100 to 900, latin and latin-ext subsets, SIL OFL 1.1) replaces the Google Fonts links; a Vitest guard keeps `fonts.googleapis` out of `index.html`.
- **Replay: the shroud screen redrawn** — dark-blue core, electric edge and three bolts on the curve of `replay-zone-bolt`, shared with the player card, held still under reduced motion; the opaque bubble and the pieces above it are unchanged.
- **Replay: a vehicle's engine sounds only while it moves** — speed above 1 (measured on 500 replays); a stop under 1.5 s is merged, a longer stop fades the loop out (0.6 s) and back in (0.3 s) without replaying enter and exit; the slow-motion clip is gone (Scorpion included).
- **Home: a single "Recent sessions" tile** takes the whole width.
- **Republished maps counted as one** — two identifiers with the same name and the same module key (a built-in map) form one group with no variant; Forge versions of the same name group together too (Shogun, Houseki), unless several different module keys share the name.
- **Comments no longer cite internal documents** — 1,074 citations of `.ai/` documents are gone from the comments of `apps/` and `libs/` (the contract stays, the history goes, an ADR is cited when one covers the subject); the ratchet `doc_chemins_ai_test.go` is replaced by `commentaires_references_test.go` (ceiling 0 in Go comments and every web source). The size ceilings of the decoder are lowered.
- **Map variants counted with their base map** — "- Ranked" and "Heavies" variants (e.g. "Solitude - Ranked", "Fragmentation Heavies") now count under their base map in every per-map statistic: Tactical map grid and placement reads, map win rate and briefing in the Explorer, most played maps in the Summary, Squad and Teammates, Time series and the home page's favourite map. A variant with no base map (Lattice, Vacancy) stays on its own. The replay and the match view keep the name of the variant actually played.
- **Explorer briefing: cards no longer vanish under a filter** — "By map", "By mode" and "By playlist" take a map, mode or playlist from 5 matches (was 10) and need two of them to compare; below that, the card stays in place with a dotted notice saying why. "By context" needs 5 matches solo and 5 in a squad, and gives both counts when one side falls short. A card is left out only when the filter leaves a single value (the map you filtered on, for instance).
- **Explorer briefing under 10 matches** — nothing is hidden any more: comparisons with your usual level, "By…" cards, rank, favourite weapon and highlights all show, and a warning triangle on the Matches tile says the sample is small. It used to show four tiles and a "Small sample" line.
- **Explorer briefing tiles in even rows** — when the tiles do not fit on one line, they split into two rows of equal width (4+4, 4+3, 3+3, 3+2) instead of leaving the last one alone on its line. The "Notable streaks" tile is now "Streaks"; its tooltip keeps the full name.
- **Names follow the interface language everywhere** — map, mode, playlist, weapon and medal names, and the texts written by the server, now come in the language chosen for the interface on every page.
- **Switching language reloads every datum in the new language** — no name stays in the previous language until the next refresh.
- **CSV export in the page language** — the exported file is written in the language of the page it comes from.

### Removed
- **"Exclude BTB from the career ranking" option** — it had no effect on the ranking; it is gone.
- **Dead environment variables `LEVELUP_ROOT` and `LEVELUP_DATA`** — in the Dockerfile and `docker-compose.yml`; nothing read them.
- **Google Fonts links** — in `index.html`, replaced by the self-hosted font.

### Fixed
- **2D replay: a life ends at the death the film writes** — the film can stop writing a player's position seconds before their death, so the player was shown as dead too early and the kill feed had a line without an icon. A player the match results list as present at the end stays on the map until the end, even without a position.
- **2D replay: equipment from a respawn or from the match start is shown** — the family of a carried object is now read on the object itself, however the player got it. These objects had no drawing, no sound and no use count before.
- **2D replay: one active threat sensor per player** — throwing a second sensor ends the first, including after a death, and the duration read from the film is capped.
- **2D replay: counts on the thumbnails** — equipment uses and grenade stock sit on the corner of their thumbnail and are no longer cut off next to long weapon icons; the equipped grenade is marked by its color only.
- **Replay: the flag taken by our team rings once, as in the game** — the event declares its repeated alert layer three times 850 ms apart and the sound played it three times (4.59 s); it is rebuilt from the CTF bank with a single pass of that layer (2.89 s). The opposing side is unchanged.
- **Home: "See all" of the commendations close to completion** goes straight to the final route instead of through a redirect.
- **Report a problem: the form no longer takes the "window blocked" branch by mistake** — `window.open(..., 'noopener')` always returns `null`, so the form copied the URL and stayed open even when GitHub had opened, on the site too; the form now clicks a `target="_blank"` link.
- **Web dependency** — `seroval` 1.7.3 in the npm lock (high-severity advisory).
- **Map filter in the Summary, Squad and Teammates** — picking a map now also brings back the matches played on its variants, as the Explorer filter already did.
- **Halo 5: "By mode" in the Summary was empty** — Halo 5 matches now carry their mode (Slayer, Capture the Flag, Strongholds...) on every page, from one rule declared per game; the Summary's "By mode" chart lists them with their performance curve.
- **Halo 5 in English: maps and playlists without a name** — they showed nothing when the interface was in English; they now display their name.
- **Halo 5 in French: names left in English** — some names (maps, modes...) that used to show in English now appear in French.
- **Rank names in the interface language** — tier names were shown as recorded at match time: in French on Halo Infinite even with the interface in English, in English with Arabic numerals on Halo 5 even in French ("Diamond 4"). They now follow the interface language, with Roman numerals ("Diamant IV", "Diamond IV"), in the Explorer, the home page, Career, the leaderboard, sessions and the match view.
- **Challenges created in English** — a challenge taken from a template while the interface was in English stayed in English afterwards; it now follows the interface language, like one created in French. A renamed challenge keeps its text.
- **2D replay: threat sensor, threat seeker, shroud screen and repair field missing from the map** — since mid-September these four pieces of equipment were no longer drawn (their sounds still played). They are drawn again where they land, read from the film: the sensor marks the opponents it detects and, like the repair field, disappears when the film says it does; the seeker shows its pulse where it arrives. They also count again in zone presence, the hover tooltip and the "deployed" count of the replay usages. The drop wall and the translocator rift are unchanged.
- **2D replay: the drop wall and the shroud screen last as long as the film says** — the wall used to disappear after a flat 10 s and the screen after a flat 7.5 s. The film writes when the wall's panel is removed (12.4 s typically, 16.7 s in one longer-duration match) and when the screen's bubble is created and removed (7.5 s, drawn where the bubble forms, including screens whose grenade has no trajectory). Without that reading the replay keeps a fallback duration (12.5 s for the wall, 7.5 s for the screen). Where the wall starts and its drawing, the rift and every sound are unchanged.
- **Excluded matches leave the career graph** — an excluded match no longer appears on the rating chart or weighs in the performance components, and the chart updates as soon as the exclusion is done. A full rating replay that could not write a match now reports the failure instead of announcing success.
- **Commendations** — a rule-loading failure shows the page's error state instead of an empty page, names wrap on two lines, the filter bar that had no effect is gone, and commendations added by an update reach an existing installation at the next start.
- **Multi-title and sign-in** — sync engines always receive the shared database of their own title, session recalculation no longer creates databases for token-only profiles, a late 404 no longer restarts a successful Xbox sign-in, and token refresh starts with the client that succeeded last, without the refused call at every cycle.

## [8.0.7] - 2026-10-26

### Added
- **Replay: sixteen more Forge maps** — Arrival, Beaver Canyon, Canopy, Cold Storage, Exiled, Formation, Foundry, Gondolas, Guardian, Immolate, Kusini Bay, Narrows, Perdition, Skyblocks, Thunderbowl and Timberland Evolved were refused by the replay ("map not in catalogue"). Their Forge canvas is proven from the game files (level id), so their matches now get a 2D replay.
- **Replay: five new map backgrounds** — Arrival, Beaver Canyon, Exiled, Perdition and Timberland Evolved, each reviewed one by one. Formation, Gondolas, Kusini Bay, Skyblocks and Thunderbowl replay on a neutral background for now.
- **Commendations: new visuals** — "Rapatriement agressif", "Défense de zone", "Crâne intouchable", "Chasse au porteur" and "Prise du crâne" get white, shadowed artwork.

### Fixed
- **Map thumbnails for ranked variants** — "Vacancy - Ranked", "Argyle - Ranked", "Empyrean - Ranked", "Catalyst - Ranked", "Fortress - Ranked" and any other "- Ranked" map without its own image now show their base map's thumbnail. Arrival, Exiled, Kusini Bay and Vallaheim get their official thumbnail.
- **Match view: no more false "Medals and commendations are unavailable" notice** — a match where the player earned no medal is complete data; the notice now only shows when the player's match stats are missing too.
- **Commendations: Bulldozer is filed under Multiplayer.**
- **Commendations page tab title in English** reads "Commendations", like the navigation tab.

## [8.0.6] - 2026-10-26

### Fixed
- **The selected player is kept** — after picking a player in the selector, changing the language (or anything that reloads the app's context) could switch back to the default profile. Requests from the previous page, still in flight when the player was picked, rewrote the old session on completion; a request that did not change the session now only refreshes its last-seen time.
- **Career: LUSR / CSR evolution chart reads one scale at a time** — a LUSR | CSR toggle in the title when both exist, so a CSR value is no longer read against LUSR ranks; placement matches are no longer drawn (the CSR curve no longer drops to 0 each season); rank labels are centred in their band and fall back to the whole tier when a sub-tier is too thin. The Timeseries rank chart benefits too.
- **Home: placement labels of the Best CSR/LUSR card are translated** (French and English).

## [8.0.5] - 2026-10-25

### Added
- **Replay: explosions at the impact of explosive projectiles** — the Wraith mortar, rockets (M41 SPNKr, Rockethog), Cindershot, Hydra, Fuel Rod, the Banshee bomb and the Wasp missiles now explode where their projectile detonates, like grenades. Each projectile is linked to the shot that fired it (same frame, same spot, a single candidate weapon); plasma weapons do not explode. The Wraith mortar and the Banshee bomb play their in-game detonation sound, extracted from the game and chosen by ear.
- **Squad: "Team performance" column** in the match history table — the average performance score (0-100, 50 = usual level) of the squad members present in the match; it replaces the squad KDA column.

### Fixed
- **Replay: vehicles no longer vanish mid-match** — the film reader could skip the whole block of vehicles in some full snapshots of the film, and the replay then took that gap as the vehicle being gone: a Wraith and its driver disappeared 22 s before their destruction. The reader now only anchors on a record the film itself confirms; across a 400-film sample, snapshots where every vehicle drops to zero are halved.
- **Kill feed: splatters show the splatter icon** instead of a plain dot.
- **"Loading LevelUp…" in the right language** — the waiting screen picks the URL language, then the last session's language, then the browser's, before the server answers.
- **Squad: match history table uses the Explorer's font size.**
- **Media visibility limited to the player's groups** — galleries (Home, Media page), author list, file serving and the Media tab of the match and replay only show media from the page's player and the members of their groups, within the viewer's reach; without a group, the player's own media only.

### Ops
- **Replay schema 104 and film grammar revision** — every replay must be re-decoded from its film to get the vehicle fix and the impact explosions; older replays keep working as before until then.

## [8.0.4] - 2026-10-23

### Added
- **Map variants grouped under their base map in filters** — a Forge variant (Heavies, -Ranked) keeps its own map id, but filters (Explorer, filter pipeline) now show it under its base map's name; per-map aggregates (Tactics tiles, win rate by map) stay split by variant id.

### Changed
- **README screenshots refreshed for v8.0** — the 2D replay, Tactics, equipment usage and other v8.0 features were missing from the gallery; 33 new captures replace the pre-v8.0 set, in parity across the English and French README.

### Fixed
- **Sessions: charts no longer overflow their cards when the comparison view opens** — echarts-for-react freezes the width it measures right after mount and misses the first resize notification; charts remounted during the grid transition kept their full-page width. `LazyECharts` is now the only mount point (auto-resize disabled, replaced by a container-size watcher).
- **Timeseries: the objective tile row moved to the Usage tab**, where it belongs with the rest of the objective breakdown, and no longer shows an empty frame on a filter with no objective action.
- **Timeseries: no more hollow bars for low-sample evenings** on the "Frags assisted by a teammate" chart.
- **Match view: a weapon's distance line needs at least two kills** — a single kill doesn't say anything about range, so it no longer draws a line (or keeps the weapon in the chart) by itself.
- **Squad: the "Evening" column removed from the match history table** — never requested.

## [8.0.3] - 2026-10-22

### Ops
- **Dependencies** — Go: duckdb-go 2.10506.0 (DuckDB 1.5.6), kin-openapi 0.151.0, chi 5.5.0, httprate 0.16.1, x/crypto 0.58.0, x/image 0.47.0, x/sync 0.24.0, x/sys 0.49.0, modernc sqlite 1.60.1; web: Vite 8.3.5, smol-toml 1.9.1, source-map-js 1.2.2. DuckDB integration tests (persistence, DuckDB layer, migrations) replayed locally on the new driver.
- **CI follows the short integration branches** — `feat/v75` is gone: the path filter compares to `main`, `release/**` branches trigger CI and keep every run (no cancellation), `replay-corpus-gate` defaults to `origin/main`.
- **Git history rewritten** — professional e-mail addresses removed from commit metadata, memory captures of the game purged from every commit (content of `main` unchanged).

## [8.0.2] - 2026-10-22

### Fixed
- **Replay: a grenade's explosion now lands where and when it really happened** — the film writes the detonation, with its position; the replay used to show it at the grenade's last tracked position instead, up to about a second before the real blast for a fragmentation grenade. Checked on five matches across different maps and modes: the detonation is found for every linked throw, within a hair's width and tens of milliseconds of the previous approximation, which is now used only on the rare throw it cannot cover.
- **Replay: a power-up pad goes empty the instant it is taken, not up to twenty seconds later** — a weapon pad already read the exact pickup moment from the film; a power-up pad (camouflage, overshield) now does too, instead of staying "uncertain" until the next scheduled check, roughly every twenty seconds.

### Removed
- **Memory captures of the running game and unused game extracts** — `.ai/archive/V7.5/dumps/` and the `tools/ce/*.bin` captures leave the tree (copy kept outside the repository); the four files read by CI tests (three Forge maps, one zone file) and one image read by the `gamefiles` tests stay, declared as test fixtures in `NOTICE`.

### Ops
- **Third-party gamertags anonymised in the film test fixtures** — same-length pseudonyms in the film bytes and their derived files, decoding unchanged apart from names (checked on 11 films); a reusable gate `cmd/anonymise-gamertags` rewrites any fixture regenerated from the film cache (the correspondence table is not versioned).
- **The nightly Docker clean-up also removes tagged images unused for 30 days** — build base images live in the BuildKit cache, so a tagged image left in the store comes from a manual pull and was never removed (about 3.9 GB on the VPS).
- **A GitHub release body now carries its version's changelog section** — `release.yml` built only the installation notes; a version missing from the changelog now fails the publication.

## [8.0.1] - 2026-10-20

### Added
- **Tactics: a "Named zones" toggle** — the plan shows or hides the named zones of the map; the button sits centred, on the same template as the pills.

### Removed
- **The `cmd/prestige-seed` development tool** — excluded from every build (`//go:build ignore`), cited by no document, script or Makefile target, it wrote Prestige test data with `ON CONFLICT` writes that failed on a player database without keys, after a first half of the data had already been written. It is gone, with its allowlist entries.

### Fixed
- **Home loads a window of match tiles, not the whole history** — the page sent every match of the player at once (1 182 to 7 242 tiles, 3 to 18 MB) and the carousel mounted them all, which froze phones; it now sends 30 tiles and fetches the next ones as the carousel nears its end (cursor on the canonical instant then the match id), favourites come from their own request, and previous / next on a match opened from Home comes from the neighbours API over the whole history with the true total. Measured on a copy of production: response 94-101 KB, server time 0.14-0.39 s.
- **Replay: no more "No replay available" on a match that has one** — building a read snapshot version now runs in the background with its own deadline, and the participation check re-checks a snapshot refusal against the live base: built inside the request, it made every request of the page fail in 503 (match view at 9 to 22 s).
- **Replay page shown in one go, and faster** — the map, players, cards and timeline appear together once the match is known, instead of a lone map for several seconds; the page reads a light match context (new route `GET /api/v1/players/{slug}/matches/{id}/replay/context`, about 90 ms locally against 1.3 to 1.5 s for the full match view).
- **Commendations: the progress shown on a match is the one of that match** — on a match tile and in the match view, a commendation total is the sum of the matches played up to that match, no longer today's total; a commendation shows as mastered only on the match that crosses its last tier.
- **Round-based modes always show rounds won** — on modes decided by rounds, the score shows each team's rounds won whatever the result, draws included; points stay secondary (ADR 0032 amended).
- **`/en/` and `/fr/` no longer lead to the not-found page** — the home page now lives under the optional language segment.
- **Creating a player profile works again in production** — `db_profiles.json` is bind-mounted as a file in the container, where `rename(2)` answers `EBUSY`: every profile creation (admin onboarding, Xbox sign-up of a new player) failed with `device or resource busy`. The profile store now writes through `atomicfile.WriteFile`, atomic when possible and in place otherwise, like `app_settings.json`.
- **A player can withdraw token pooling consent again** — the consent card only lived in the Sync settings, which moved to Admin long ago: a non-admin player answered the banner once and could never change their mind, although the privacy policy and the terms promise it. The card now sits in Settings, Account tab, for every account linked to Xbox; both legal pages point there (updated 20 October 2026).
- **Replay: the weapon pickup sound is 20 % quieter**, and the player card no longer shows "drawn?" text when the weapon selector has a gap: a dash is shown, the label moves to the tooltip.
- **Home: the assisted-frags bar is back on the match tiles** — since v8.0.0 its read timed out (10 s) on every Home load: one of its two reads of the kill feed was not limited to the tiles' matches and scanned the whole feed, grown by the re-cook. Both reads are now bound to the requested matches (ADR 0036 I2, with a guard test).
- **A database restored from a backup comes back whole** — `cmd/restore` and `cmd/restore_one_player` recreated every table from its Parquet file with `CREATE TABLE AS`, which keeps the rows but drops primary keys, UNIQUE constraints, defaults, sequences, indexes and views: on a restored database, every write that relies on a key (`ON CONFLICT`, `INSERT OR IGNORE`) failed, the synchronisation of matches included. Backups now also save the database schema at the same instant as the rows; restoring such a backup replays it, so the database comes back in the state of its time with nothing dropped, and the next start applies the migrations it lacks. A backup taken before this version carries no schema: it restores as before, tables and rows only, without keys, defaults, sequences or views, and nothing recreates them afterwards — take a backup right after upgrading.
- **A table that lost its keys gets them back at startup** — `CREATE TABLE IF NOT EXISTS` never adds a key to an existing table, so a table copied without its constraints (old restore, repair tool fallback) stayed without them for good. At the end of each migration cycle, a table with no key at all whose canonical schema declares some (the schema the same migration set builds on an empty database) is rebuilt with them, its rows kept; duplicates on a key are dropped deterministically (most recent first) and logged. Append-only tables (with a `_latest` view), tables with a row whose primary key column is NULL (no row is ever deleted at startup) and tables above 5 million rows are not rebuilt: they are logged for a decision. On the local databases this restores 13 tables of one player database (the migration ledger included) and the `challenge_template` table of the metadata (the Prestige seed writes it with `ON CONFLICT`).
- **The anti-ART guard now covers migrations for protected tables** — `no_art_patterns_test.go` skips every migration file (a step runs once, at startup), so an `ON CONFLICT … DO UPDATE` on `playlists_catalog` (a protected table: such a write invalidates the metadata handle) in the ranked playlists seed went unseen. A new statement-level guard forbids `ON CONFLICT … DO UPDATE` and `INSERT OR REPLACE` on protected tables in migrations too (other tables stay allowed there); the seed now writes by select-then-write, through the single implementation of that pattern, moved to `pkg/duckdbkeys` so title migrations can call it.

### Ops
- **Go 1.26.10** — standard library fix for `crypto/x509` (GO-2026-6809, reachable according to `govulncheck`); `go.mod` and the build image move together.
- **Home and match view time each of their steps** — on a slow request, the `http_timings` log line now lists the duration of every step of the Home page (`home_*`, the per-tile enrichments once per list) and of every match view loader (`mv_<source>`), to measure in production where their time goes (ADR 0036 I6).
- **Deployment cannot fail on the served-version check any more** — `deploy.sh` checks after `/health` that the container serves the deployed version; this check is warn-only, but its `docker inspect | sed | head` pipeline ran under `set -euo pipefail` and could end the script with exit 1 (seen once on the v8.0.0 deployment, which then skipped the demo regeneration and the worker deployment). The pipeline now ends in `|| true`.
- **The `LEVELUP_REPLAY_PUBLIC` variable is gone** — the replay is served like any other player route since 8.0.0; the "local only" guard it lifted and its tests are removed. Player ownership and match participation checks are unchanged; the demo still serves only its frozen matches. The variable can be removed from the production `.env.local` (it is ignored).
- **CLI in the hardened container runs as `appuser`** — `docker compose exec -T -u appuser levelup levelup …`: as root the command lacks the capabilities to write files owned by the app (`permission denied` on `data/auth/watcher_tokens/`). Commands reference and deployment runbook updated.
- **Worker protocol restricted to csstat in the versioned nginx configuration** — `location /api/v1/internal/` carries `allow <csstat>; deny all;`, as applied in production on the v8.0.0 release day.
- **Per-match summaries of the kill feed, and the command that backfills them** — every pass of `match_kill_events` now writes, in its own transaction, a head (`match_kill_heads`), the frags per killer/victim/weapon source (`match_kill_pairs`) and the assists per pair (`match_assist_pairs`), the building block for pages that stop recounting the feed on every load (ADR 0039; no page reads them yet). `levelup backfill-match-summaries --title <slug> [--dry-run] [--batch N]` (server stopped) writes them for the passes that have none or whose head is from an older rule revision, without decoding any film; it is resumable and ends on a gauge. The data health check reports the same gauge (`levelup.kill_summaries_pending` in `/debug/vars`, a WARN per title when not zero), outside its warnings total.
- **Superseded decode passes are compacted automatically at night** — every re-cook appends a full pass to the film tables and every read scans all of them: the production databases had never been compacted (26.6 M rows for 3.7 M served; compaction alone makes most pages 2 to 10 times faster). The data health check now measures, per title and per table, raw rows / kept rows (file `data/global/admin_state/passes_par_match.txt`, expvar `levelup.compaction.*`, warning above 1.5); a systemd timer runs `scripts/compact-passes-nuit.sh` every night at 03:30 UTC, which does nothing below the threshold and otherwise stops the server for about a minute and a half, runs `levelup compact-passes` (file backup first), starts it again and waits for `/health`. The units must be installed once on the VPS (`scripts/systemd/README.md`); `compact-passes` remains the manual tool (ADR 0026, amendment).

## [8.0.0] - 2026-10-20

> The release of the Theater film. 6 182 commits and 980 merges since `v7.3.0` (tag `a2719a68c`, 2026-08-04), 11 555 files touched — by far the largest release of the project. Halo writes a film of every match and the app had never opened it; it now decodes it end to end and turns it into a **2D top-down replay**, a **Tactics tab**, and a set of measurements no API field carries: the weapon behind every kill, engagement range, weapon levels on the pads, net flag grabs, Assault statistics, support between teammates, and equipment read as used / kept / dropped. Everything film-derived is gated behind fine-grained `film.*` capabilities and exists on Halo Infinite only. Seven ADRs were written along the way: **0032** (round-decided modes), **0033** (squad session population), **0034** (film decoder — five layers, a single gate to the bytes, amended at each milestone up to persisted film facts), **0035** (player directory — the xuid as the single identity key), **0036** (page reads are scoped — a page read pays for its scope, not for the player's history, and it pays once), **0037** (film intermediate representation — the production walk becomes the single reading of the grammar), **0038** (token pooling is opt-in, per player). **Post-deploy actions are required — see *Ops*.**

### Added

**The film decoder and the replay artifact**

- **A versioned ECS grammar for the Theater film** — the film's record table became a versioned 1 081-line table held by three guard-rails, instead of constants scattered across readers. The decoder reads bits in one place (`internal/games/halo_infinite/film/`, moved under the title-scoped package per ADR 0012 in a 981-rename pure move), and everything downstream reads facts, never bytes. ADR 0034 fixes the five layers — `source` → `profile` → `grammar` → `facts` → `replay` — and the rule that an **unknown build is a typed error and the film is set aside**, never decoded on a guess.
- **The build is the decryption key, not the major version** — measured across every layer: `HI_1_x_0`, read in `chunk_00`, is what decides how a film is read. A contract fixture per build (8 fixtures, 2.01 MiB, one live set per schema) and a per-build equivalence corpus (20 films) freeze the decoder's output in CI.
- **`ReplayDocument`, schema 54 (100 at release, see below)** — the replay artifact carries the match's whole trajectory: positions, lives, inventories, shields, camo and overshield episodes, grapple lines, aim elevation, shots and kills, grenade flights, vehicles and their dead state, equipment placements, pickups and consumptions, ground weapons with their exact ammunition, weapon and power-up pads, the live objectives (flag carries, skull, hill ownership, strongholds, Assault bomb, VIP crown), zone states, per-round scores and the score curve. The **served** document is a pure projection of the **stored** one (`internal/domain/replaydoc`, 99 types, archlint ratchet), so an artifact on disk and the public contract can move independently.
- **Eight fine-grained capabilities** — `film.kill_source`, `film.weapon_shots`, `film.kill_positions`, `film.usage_summary`, `film.bomb_stats`, `film.flag_grabs_net`, `film.weapon_tiers` and `film.replay_artifact`, plus the title-level `replay` that gates the page itself. A title that does not declare one gets a clean partial answer or a real 503 — never another title's data, never a panic, never a dead tab (`registry_pages_film.go`, `replay_capability_gate_test.go`).
- **A bounded cooking pipeline** — one film = one child process (`filmproc`, soft memory ceiling plus a +25 % sentinel and a solo lock), a durable build queue, a post-sync step, an admin `replay_build` job, a recurrent purge, a `backfill-replay` CLI with `--repair-impoverished`, and a grouped Discord notification when replays are ready. A remote worker deployment to the compute VPS exists (`deploy-worker` job, `main` only) but **nothing is activated**.
- **Map reference data** — 109 map backgrounds rendered from the game files and converted losslessly to WebP (−37.2 %), read whatever the format; a weapon-pad catalog of **1 549 spots across 76 maps** measured centimetre-accurate in the `.mvar`; an objective catalog covering **128 maps** (regenerated in full, 73/73 network maps, hills 133 → 273, Total Control and Firefight included); official callouts, with Forge zones named 100 %.
- **177 game sounds** wired to the replay — weapons, grenades, melee, equipment, objectives, announcer and end-of-match fanfare — equalised to −16 LUFS / −1 dBTP, muted by default and filtered by category. Sound banks are named by hash (`hsc*` tags are plain Lua), which is what unlocked the objective, reel and equipment banks.
- **Replay schema 54 → 100, one climb per published change** — 55 `coverage.tracks` (a life refused for publication is counted instead of vanishing); 56 the identity registry takes the film's own 32-slot player table (`chunk_00`) as its direct link, and a one-sample life is published; 57 each player's team is read from the film (`Track.Team`, `roster[].team`) instead of being joined from the database; 58 `coverage.fallbacks` names and counts every fallback fired during a bake; 59 the origin of an equipment placement is read (`deployed` = what a type-103 event designates, `dropped` = what leaves its carrier, the rest stays `unknown`); 60 a life ends at a written death (a replication gap becomes a counted gap), a vehicle life ends at its written dead-state (`vehicles[].end`), Wraith, Scorpion and the banned auto-turret are named, and the round designator is published as written; 61 `coverage.decoder` carries the layer revisions the artifact was baked under; 62 `layers` (one revision per layer) and `coverage.deathsPaths`; 63 the flag return gauge (`flagCarries[].spans[].returnProgress`) and per-spot vehicle respawn cycles (`vehicleCycles`); 64 the side pushing a capture (`zoneStates[].gaugeRamps[].capturingTeam`); 65 `stances[]` (crouch, slide, mobility action); 66 sprint read from the film, and `jumpDerived`, computed from vertical speed and named as such; 67 `rides[].src` = `film` or `proximity`, with `coverage.vehicles.ridesRead` / `ridesProximity`; 68 `mobility` renamed `clamber` after a 9/9 Theater verdict; 69 to 76 the replay-feedback waves (mounted vehicle parts, weapons at the instant, one fact revision per consumer, identity per life, named and counted fallbacks, determinism); 77 a dead field leaves the shape; 78 two anonymous bot lives named; 79 the base and camp of each flag read from the film; 80 and 81 every roster entry takes the team the film writes, and a team has exactly its places; 82, 84 and 86 a zone held from kickoff is published held, its ownership channel, its pusher and its hill designated by the name of the gauge; 87 to 89 view A read beyond the kill messages, bare hands mean "nothing in hand", positions and world objects read first by the frame walk; 90 and 91 a weapon pad outside the map lifted where its weapons are taken, one pad pickup per weapon respawn; 92 the hill at its true place and its capture seen; 93 the complete state of the biped read from the keyframes; 94 repulsor pushes read; 95 carried equipment read and the rift laid at its pose; 96 the objects carried equipment spawns, and their end; 97 keyframes read as an entry table (ADR 0037); 98 the grouped integration of the 15 October film lots; 99 lives without identity named by three general rules; 100 an empty vehicle band on read keyframes is a measured zero, not "not measured" (persisted film facts at revision 17). The reasons for each climb are written in `film/replay/document_chronicle.go`.
- **The decoder in five compiler-enforced layers, with persisted film facts (ADR 0034, amended at M2, M3 and M4)** — `source`, `profile`, `grammar` and `facts` live under `film/internal/` behind the `film/decfilm` facade (186 symbols, surface ratchet `archlint/film_facade_surface_test.go`), `film/replay` is the publication layer; a single gate to the bytes (`film.Source`); no package-level variable is written any more, so two films of different builds decode in parallel without sharing state (the `film-race` CI job runs that test under `-race`); one revision per layer, chained by value and recorded in the artifact. The profile is data (`film_profiles.json`, with register fingerprints; procedure in `docs/RUNBOOK_FILM_PROFILES.md`), and a film with an unknown key is set aside, counted and logged. A film's facts are persisted (`data/cache/film_facts/{slug}/<short8>.filmfacts.bin`, five sections, a 110-byte header carrying the four revisions) and publication replays from them when they are fresh — byte-identical to a decode on 10 films, 95× to 442× faster; "needs re-cooking" becomes a three-way verdict (up to date / republish / re-decode), and the admin page shows what the facts occupy.
- **The frame grammar read further (post-milestone series 5)** — each view rank is decoded under the grammar of its own class (three view classes: the false `DEL`s of the frame footer no longer unbind live entities), the view rank is read from the two top bits of a keyframe id, the keyframe reader is read in full, the type-1 block is the chunk's datum table, the type-8 packet is the player list (same body as the `chunk_00` table, factored), the per-component corruption check is read from the film, and an anticipated archetype table is a named, counted fallback. On the densest witness film (`bfecd02b`), closed packets go from 888 to 3 919 and movement-state intervals from 616 to 841. Measured and written down rather than hidden (lot 5.25): the movement-state layer still loses 35.4 % of player biped ticks on that film. Revisions `grammar-2026-09-22.12` and `killsource-2026-09-22.2`.
- **Player and vehicle states read at the instant** — crouch, slide, clamber and sprint are read from the film per life and to the millisecond (the jump has no replicated field: it stays derived and says so); a vehicle occupant's seat is read (`i10 object-parent-state`), proximity is only a fallback that yields to the reading; a vehicle's heading is read from the film (velocity is the fallback), a turret shot takes the aim of its gunner, matched by slot; the side pushing a zone is read from a second `ti=13` channel, the deduction survives as a named fallback; the flag return gauge is `ti=13 i1` tag 3.
- **`levelup backfill-killsource` — parallel, observable, resumable** — `--workers N` (default 3, at most 9 against a measured 422 MiB peak per film; ×2.7 with identical rows written), a state file rewritten after every film at `data/global/admin_state/backfill_killsource_<slug>.json` and read by `--status` without opening any database, resume keyed on `decoder_rev` in the database, `Ctrl-C` stops dispatching, lets the films in flight finish and exits with code 130. The credit pass is no longer quadratic (the identity view is read once per pass, progress every 500 matches). Documented in `docs/COMMANDS.md`.
- **Decoder gates** — `replay-corpus-gate` grows to 19 witnesses (two of them with zones) and names changes apart from gains and losses; `replay-equiv` names every divergent stage and gains a two-pass mode (`-deux-passes`) proving that a replay from facts equals a decode, and it cannot re-freeze a reference; the heavy research instruments move behind the `research` build tag (`filmdec` unit run 89.9 s → 15.0 s), with `go vet -tags=research` in CI.

**Pages and blocks**

- **The 2D replay page** (`features/match-replay`) — canvas with zoom (steps, wheel, keyboard, directional pad) and drag panning at zero memory cost, a playback bar with four tracks (You / Allies / Dominance / Media), round pills and inter-round messages, a score band carrying the victory target, 25 composable layers declared as data, player cards driven by the current life of each slot, a kill feed synced to the cursor with medals, weapon icons, assists and their damage share, a settings drawer, PNG capture, and an **out-of-real-time video export** (WebCodecs encoder, overlays repainted into the canvas, audio track mixed offline, MP4 muxing via `mediabunny`).
- **Tactics tab** (`features/tactical`, 5th Ascension tab, gated on the `replay` capability) — a single cockpit screen. On the left, the maps played with their record, a search and a sample floor (the most played map opens by default); in the centre, the map plan answering seven readings — deaths, kills, kills − deaths, wins − losses, time on map, routes after respawn, deaths alone (radius read per match from the variant reference) — with an adaptive grid step, a vertical scale, its settings (reading, players, respawn) in pills and what qualifies the reading in the (i) help; on the right, the selected zone, named from the in-game callouts, with its replay mini-tiles (fact, weapon or damage source, alone / near placement, date, result and score) that **open the replay at the exact instant**. The hottest zone is preselected. The match view links its "Ground occupancy" block to the tab, on the match's map. The four KPI tiles and the team coordination card of the first version were removed before release, with the exchange, coordination and isolation-rate fields they read.
- **Tactics tab: killers, victims and teammates at the moment of death** — clicking a zone draws the killers and victims of its deaths and kills with their lines; a replay tile is selectable and opens the death on the plan; the replay link now opens 5 s before and shows the instant on the replay clock (it was converted from the wrong origin). For the deaths of a zone, the teammates of the victim at the instant of the death: the zone summary (four statuses within the radar radius, median distance to the nearest teammate, direction of the killers as a thin-line rose), the instant (who was where, with distances to the death and to the killer) and the sequence (−4 to +3 s, one step per second, trails), the latter behind the same switch as the replay. The right column is now a compact zone header, a scrolling list of tiles and, at the bottom, a separate fixed-height block holding the zone summary or, once a tile is selected, the detail of the death. No exchange figure is shown ("killer downed", "downed in return"): decision of 2026-10-15. New table `match_death_mates` (append-only, `_latest` view), filled by `backfill-killsource` (see Ops).
- **Engagement range** (`features/synthesis`, capability `weapon_range`) — low (p10) / median / high (p90) range per weapon plus the signed height difference, built from a validated engagement-opening proxy (1.24 m median gap).
- **Weapon levels** — pad pickups split into starting / map / power weapons, power-up pads and unclassified. The nature of a spot comes from the **map**, never from the weapon's name (measured 2026-09-14: judging by name would produce 10 % wrong levels). `BaseShareMin = 0.05` in `internal/analysis/weapontier` (Go), the single place where levels are resolved since the match view reads its pickups from the match's Map control. Stored in an append-only table per decode pass, with a catch-up pass.
- **Net flag grabs** (capability `film.flag_grabs_net`) — juggling folded into a 1.5-second window measured on 13 CTF films; append-only table per pass, "take" role, published on Squad and Sessions.
- **Assault statistics** — bomb plants, defuses, carriers killed and two more measures, computed at cooking time, persisted at sync and shown in the match view; `bomb_carriers_killed` goes from NULL to measured.
- **Equipment used / kept / wasted** — the three outcomes per family, with charges, read in the "Equipment use" card of the Timeseries "Usage" tab and of the Sessions page (used / kept / dropped, for the player and the rest of the team).
- **"The shapes you keep"** (`formes_retenues` Go block) — the objective sheet of each match, both sides, read by the objective cards of the Squad (Contributions) and of the Timeseries ("Usage" tab).
- **Non-firearm kills** — repulsor, explosive, fall and out-of-map deaths get their own source, their own aggregates and their own match-view rows; the kill feed says **what** you died of when nobody killed you.
- **"Where it plays out"** — kill and death positions on the match view, as a plan when the map has no frozen image.
- **A project footer** — source, licence, feedback issues, Sponsors and PayPal support, and the non-affiliation notice, all from a single link source; plus a bilingual privacy page.
- **Coordination: Support** (`internal/analysis/coordination`) — a support is an assist between teammates. On the Squad, the "Support" card of the "Support and range" section (Synergies tab); on the Sessions, Support received (both sides of the comparison drawer, against the usual reference) and on Timeseries (per evening, as a gap to the reference). The payback (a death avenged on its killer within 5 seconds) has left every page and the contract (see "Changed").
- **Range against the lobby** — the frag range of every player of the lobby, per match (`WeaponRangeFilters.AllPlayers`, bounded by `MatchIDs`), so a player's median is read against the lobby's instead of against the playlist; "Range roles" cards on the Squad and Timeseries, and a period range reference on the Sessions with the session highlighted. The height readings ("Elevation roles", "Engagement height") have left every page and the contract (see "Changed").
- **Distance records by weapon** on the Synthesis — the longest measured kill of each weapon, with the excluded weapons named in the (i).
- **Weapon profile in the Head-to-head** — frag share by weapon class, range by role (P10 / median / P90, min / max in the tooltip, sample floor of 8) and the top 3 weapons with icons; Halo 5 reads its native mechanics.
- **Explorer** — the briefing shows the favourite weapon of the selection (one or two weapons; film on Halo Infinite, native data on Halo 5), a "Frag range" block for the scouted player, assists exchanged with the target in the encounter stats, the assist share and the outcome split as horizontal tracks, and the "matches played together" section on three rows.
- **Assists exchanged per relation** — a column in the Relations tables and the match view, a "Duo partner" butterfly card and an "Inner circle" card; "Lackey / Boss" roles on the assist charts of the Squad and the match view.
- **New badges** — "Thief" in the Squad impact matrix (most kills stolen from a friend: assisted by that friend, 10 % of the damage or less, friend alive within ±500 ms), and "Scuttled" / "Selfless" on objective modes (the team that loses on score dominated the kills, and its mirror), with their own colour in the four palettes.
- **Home match tile** — the share of kills assisted by a teammate, by tier (bounds 25 / 50 %).
- **Squad intensity** — two reference curves, the real allied team and the lobby (the former "Team" curve was the lobby).
- **Match view reorganised** — a "Weapons and terrain" tab (kills and weapons, distance per weapon, then the match's equipment and terrain — see the match-view Map control entry below), the field occupation map 20 % larger and zoomable.
- **The Timeseries get a "Usage" tab** (range, then the solo Map control — see below); the cumulative **damage balance** lands on the Timeseries Summary; Impact and Medals join Contributions on the Squad; the Sessions page gets four sections (Overview, Match by match, Kills and usage, Match details) and a side-by-side comparison in shared rows, with a placeholder when a section has no equivalent.
- **Squad "Map control" tab** (`features/squad/SquadEmprisePage`, replaces the Squad "Usage" tab; `squad/usages` redirects to `squad/emprise`, removal target 2027-01-01) — a camp-against-camp account of the resources of the map (camouflage and overshield bonuses, special weapons of the power pads, rack weapons): resource control and its course over the session, pickups within the squad, match by match, kills obtained with the resources, yield against the opponent, session by session. Gated on `film.usage_summary`, Halo Infinite only. Cards moved out of the old tab: "Frag distribution" and "Destruction tools" plus the four objective cards to Contributions, "Cumulative gap to the expected FDA" to Dynamics; the dead squad cards of `formes/` and the `squad` mode of `EquipmentUsageSection` are deleted.
- **"Grouped or isolated" block of the Map control tab** — "Placement and yield of each life" (one point per life: median distance to the nearest living teammate in radar ranges, kills of the life, four quarters of which only "isolated and costly" is tinted, a large dot per player) and "Share of lives by placement". Measured **at sync** by the kill collector (`match_life_placement`, append-only, read through `match_life_placement_latest`, revision `PlacementRev` in `decoder_rev`; `IsolationDecoderRev` does not move): 100 ms grid over each named life of the film registry, instants left out of the measure when the player carries the objective, the whole team is down, or the player or a teammate is not located; the radar range comes from `regulation.toml [radar_range_m]` and is stored per row. Gated on `film.kill_positions`, Halo Infinite only. The "Unanswered kills" cloud leaves the Synergies tab (the Payback card stays).
- **The Timeseries "Usage" tab is the Map control of the solo matches of the scope** (`features/timeseries/usages/`, plan `PLAN_TIMESERIES_USAGES_EMPRISE_2026-10-05`) — the Squad's Map control cards applied to the page's solo matches, worded "My side": resource control and its course over the period (the date of each month's first match under the axis), map by map (the 12 most played maps, then "Other maps"), my pickups within my side, kills obtained with the resources and yield against the opponent, "My lives: near a teammate or alone" (distance to the nearest teammate at the moment of death against the match's radar range, read from `match_death_context_latest`, `match_lives_latest` and `match_kill_events_latest`; lives without a located teammate or on a map without a known radar range are left out and counted), the balance of power by mode family and "My share of the objective", and "Equipment picked up, and what I did with it" (used / kept / dropped for me and for the rest of my side; grappleshot and thruster shown as not measured, with my drops). Go: `TimeseriesPageResponse.emprise` (`SoloEmpriseBlock`: the Squad block plus `maps` and `equipment`), `lives_near_teammate`, `player_emblem_url`; the radar range per match is resolved once by `mappings.PorteesDuRadarParMatch`. Without a film (Halo 5) only the special-weapon kills of the match sheet remain.
- **The Sessions page reads the Map control of its own matches** (`features/session-detail/`, plan `PLAN_SESSIONS_EMPRISE_2026-10-06`) — under "Kills and usage", one card per question, for the player of the page only (no per-teammate bar, in squad as in solo): frag distribution and destruction tools (one bar, the six deadliest tools in the comparison view; Halo 5 keeps its per-weapon accuracy), then "Resources" (resource control, cumulative by match — score band and dominance notch from the match rows —, by match, pickup contribution), "Resource efficiency" (kills by resource, efficiency by resource), "Isolation", the objective (balance of power, player's share of the objective) and equipment use. Texts are factual and person-free (the player by gamertag, "Team", "Opponent", "Rest of the team"). In the comparison drawer each card has its own row on both sides, in a normalised compact view (shares in the segments, counts on hover, one bar per resource or per role), with the existing placeholder when a card has no equivalent. Go: `SessionPageResponse.{emprise, compare_emprise, lives_near_teammate, compare_lives_near_teammate, formes_retenues, compare_formes_retenues, player_emblem_url}`, `SessionCompareEntry.weapon_tools`, `SessionDetailMatchRow.{score_label, dominance_flag}`; the usage summary is read once per session and shared (ADR 0036). Removed: the former Sessions usage block (`usage` / `compare_usage`, its cards, its whole Go chain), the Sessions frag card, and the Payback card with its part of the `coordination` contract (`riposte`, `fenetre_ms`).
- **The match view reads the Map control of its match** (`features/match-view/`, plan `PLAN_MATCHVIEW_EMPRISE_2026-10-06`) — the "Weapons and terrain" tab is rebuilt on the cards of the sister pages: "Kills and weapons" (frag distribution ring and destruction tools side by side, distance per weapon with melee left out), then "Equipment and terrain" under its coverage line (film decoded, players present at the end): resource control by match (each resource, then each item taken, rack weapons folded, pickups on an unidentified spot counted under the tracks), pickups by player (the page player, the followed profiles, then the rest of the team in scoreboard order; bots and leavers counted without a sheet), equipment use by player (one grid: used / kept without use / dropped, grapple pulls), kills and efficiency by resource with the reason of every line that is not measured, isolation by player (one row per teammate, in the order of the sheets), then the film positions. Texts are factual and person-free, held by the same guard as the Timeseries and Sessions texts, now extended to the match view (texts, manifest and phrase literals). Go: `MatchViewResponse.{emprise, lives_near_teammate}`, `MatchCombatTab.weapon_tools`, `SquadEmpriseMatch.unclassified_pickups`; the lives of the whole team are read in one query (ADR 0036). Removed: the match-view Payback card and its Go chain (`combat_tab.riposte`), engagement height on the match view (`combat_tab.elevation`, `LoadMatchElevation`), the special-weapon control table (`model/weaponTier.ts` with it), each team's share, the per-weapon frag detail; the assist chart axis reads "assisted…".
- **Halo 5: Support received available on Sessions** — the coordination player now comes from the page's own wiring, no longer from the usage summary that Halo 5 does not publish; the card reads the kill log (`match.killfeed.per_kill`), without parity since there is no side headcount.
- **`levelup backfill-killsource --match`** — restricts the offline pass to named matches (comma-separated identifiers, unambiguous 8-character prefixes accepted), `--force` and `--dry-run` combine with it; refused with `--online` and `--credit-only`. Documented in `docs/COMMANDS.md`.
- **Vehicles in the Map control tab** — a "Vehicles" line in the seven cards of the tab: takes (a vehicle life passing to a side: the first ride of a player of that side, any seat), time aboard, share of vehicle-class kills (the same classes as the Frag breakdown), yield in kills per minute aboard counting only the kills that fall during a published ride of their killer (the matched share is shown), a match-by-match grid per vehicle family, no loss line (pips stay full). Derived from the replay artifact's vehicle layer (schema >= 67; older artifacts are "vehicles not measured", never zero) into `match_vehicle_takes` (append-only, read through `match_vehicle_takes_latest`), new `Deriver` family, fine capability `film.vehicle_usage` (Halo Infinite only), command `levelup backfill-vehicle-takes` (`--dry-run`, `--match`, `--force` after a re-bake). The decoder is not touched.
- **Replay** — mode objectives carry their floor like players, with a "Mode objectives" toggle and its help; the flag return gauge ("Return N %") and the vehicle respawn cycle shown on the map; the movement state (crouch, slide, clamber, sprint, derived jump) on the player card; vehicle weapons get their own flash style and tint, vehicles are drawn 20 % larger with redrawn sprites, markers are sized in screen space (real size when the scale allows, a guaranteed minimum otherwise); the capture fill takes the colour of the side pushing; the video export renders to standard 1080p / 720p formats, with the framing chosen when the map is zoomed.
- **Friends per player and invitations without a group** — the friend list belongs to a player (`GET`/`PUT` endpoints, boot migration), a "Friends and groups" page, an admin invitation section and a generic "Join" page, with a single-use provisioning right pinned to the bearer's identity.
- **Player directory (ADR 0035)** — the xuid as the single identity key across profiles, accounts, tokens and live tracking; `GET /admin/identities` and an "Identities" section with an "Instance closed" switch on the Management page; `Onboard` is the only path that creates a profile (ratchet); `levelup identity purge` removes an identity without touching the shared database.
- **A copy button for the Xbox device code**, confirmed on click.
- **Shared UI primitives** — a dedicated colour family for combat stats (kills, deaths, assists, assist given / received) in the four palettes, frameless charts inside section cards (no more double frames), a shared section title (`DetailSection`) and title-with-info helper, and a canonical empty state (`EmptyStateNotice`) naming its cause on the usage blocks, "the shapes you keep" and every chart card.

**The debrief delay and the "Analysis in progress" indicator**

- **The debrief delay, measured end to end per match** — every step of a match's path (end, watcher detection, stats written, deaths read, replay queued or started locally, picked up by the worker, stored, derivations, commendations per player) is captured at the instant it happens by a bounded in-memory collector, written by the monitoring flush loop to `match_step_events` (append-only, no secondary index, 50 000-row retention); `analysis.DebriefDelay` chains the instants of a match and the report is joined to `GET /admin/monitoring/build-queue`. Proven on two real 4v4 matches on 2026-10-19: everything available 2 min 49 s after the end in local mode and 2 min 45 s in worker mode, against an objective of 5 min.
- **The fresh match goes before the history** — three priorities in the worker's build queue (inserted by the cycle 100, recently synced 50, catch-up 0), set by the post-sync selection; a job asked for again higher is raised (append-only event, queue date kept), never lowered, never touched while running. In local mode a cycle that inserts a match no longer bakes catch-up films behind it.
- **Film-reading commendations recomputed on delivery** — `internal/service/citationsrelance` (bounded queue of 256, deduplicated, one goroutine, off in the demo) recomputes a match's commendations for each followed participant as soon as its derivations are written, only for players who already have commendations and only if the film was derived after them; they used to wait for the player's next cycle.
- **"Analysis in progress" on the home tiles and the match view** — `analysis_pending` (on `RecentMatchItem` and `MatchViewHeader`) is true when the match was synced less than 24 hours ago and its kill source, its commendations or its replay is still missing; `analysis_pending_parts` names which (`kill_source`, `citations`, `replay`) so that each slot of the tile looks at its own cause, and `analysis_state` says `in_progress` (the machine decode lock is held by this match's live process) or `queued`. One copy of the rule (`analysis.AnalysisPendingParts`, `AnalysisStateOf`); Halo 5, which has no film, never carries it.
- **One message area on the match view, and empty states that say why** — a block whose scope holds no matching match is displayed with its subheading and a finding (`ScopeEmptyState`, `ScopeEmptyCard`, `ScopeEmptySection`) on the Squad, Sessions, Timeseries, Synthesis and match view, where it used to vanish; a block the title cannot produce (absent capability) is still absent. A failed objective read is displayed with its finding instead of an empty placeholder (`objectiveGap`), and the film-derived sections say "Film analysis pending" rather than "in progress" while the analysis has not started.
- **Tooltips in the application's language** — numbers written in the language of the app (`tipNumber`, `tipNumberAuto`, `tipNumberUpTo`), tooltips that leave the chart frame but never the window (`placeTooltip`), one line per series that has a value, with a ratchet against raw `${p.value}` interpolation.

**Four commendations read from the film**

- **"Tick Tick Boom", "First Strike", "Wonderful Toys", "Almost Doesn't Count"** — win Assault matches (`compute_wins_assault`, on the variant alone); the first kill of a match (the "first blood" rule extracted to `analysis.FirstBlood`); three or more weapon-pad pickups in one Slayer match (the existing `pad_pickups` column); a kill on an enemy with no shield left, the killer surviving the next second (`shieldless_kills`, a nullable column of the usage summary, revision `us7`, where NULL means not measured). The shield is read at the instant of the frag: a life with no shield measure is a life whose shield was never touched (the film replicates only changes), so the state is known for 96.2 % of frags. The tiers of "Almost Doesn't Count" are raised to 50-500. Mode predicates are single (guard-rail `TestCitationsCustom_ModesParPredicat`), the reference counts 110 commendations, and white visuals ship for "Tick Tick Boom", "First Strike" and "Almost Doesn't Count". A film derived after the commendations triggers their recomputation (`citationsfilm.SelectMatchesFilmPlusRecent`: no marker, the generation date against the last derivation, one cycle of latency); after the local re-cook "Almost Doesn't Count" is measured on 98 % of the matches played since 2025-09-01, earlier matches stay not measured.
- **Commendation images** — a native image is never overwritten: "Flag Secures" serves the native Halo 5 "Defender of the Flag", a reworked image lives under `halo_infinite/` (the skull of "Skull Carrier Takedown"), and the skull logo replaces the image of "Skull Grabs".

**Token pooling by consent, terms of use and licence**

- **Token pooling is opt-in per player (ADR 0038)** — a refresh token enters the public round-robin (`PolicyAnyPublic`) only on a consent recorded in its token file (`UserTokens.PoolSharing`, preserved by `Upsert` like the refresh token); without a decision it serves only its owner (`PolicyPinnedPlayer`). The withdrawal applies to the next request (`Pool.IsWithheld`, `Pool.SetShared`, keyed by xuid), reciprocity is enforced (a player who withholds their token does not borrow the pool: `PooledHaloClient.WithOwner`, Halo 5 live sync), and an owner's cooldown surfaces as `pool.ErrNoHealthySlot` so that the history retry waits instead of abandoning the pass. The bootstrap exposes `pool_sharing`, `PUT /me/pool-sharing` records the choice, a banner (two equal buttons, none preselected) and a card in Settings > Synchronization offer it, and `levelup pool-sharing list|grandfather` records the consent of existing players (`--players` or `--all`, dry run first). A followed profile with no connected account and no shared token is no longer synced (assumed choice, written in the terms).
- **Terms of use page (`/terms`) and a corrected privacy text** — bilingual; "only in your name" had been false since the pool existed.
- **Licence** — the code moves from MIT to **GNU AGPL-3.0-only**, the documentation and the reverse-engineering write-ups to **CC BY 4.0** (`LICENSE-DOCS`), with a `NOTICE` (attribution terms and what the licence does not cover), a `CITATION.cff` and an audit of third-party content; Ghidra decompilation outputs are removed from the tree. Versions published before 2026-10-16 stay under MIT for those who received them.

**Replay, Tactics and the demo**

- **Carried equipment read further** — the placement of a rift ("faille") is read at its pose, remaining uses and use sounds are published, and the objects a piece of carried equipment spawns are read with their end (the repair field's end sound is wired again); repulsor pushes are read from the film (schemas 94 to 96).
- **VIP** — the first VIPs of each team are designated during the intro, before the first position packet: a holding period open before frame 0 now starts at frame 0 instead of being counted outside the window (no shape change, no schema climb); the map crown is redrawn (band, three points, pearls, 18 px, outline in the ink of the background, shape shared with the player card watermark) and takes the colours of the camp; the "Watch the Throne" VIP medal gets its name and image from a seeded row, on fresh and inherited databases.
- **Starting weapons dropped on the ground are hidden by default** — a `dropped` weapon whose model is in the `birth` loadout of the document is hidden, an option (`replay-show-ground-weapons-starting`, off by default, daughter of the ground-weapons layer) brings them back; a `spawned` weapon is always shown.
- **Harvest and the Forge callouts** — Harvest enters the bounds and objectives catalogue; official callouts for **78 more maps** (2 925 zones, 2 924 named), 36 Forge maps retired from Waypoint staying without.
- **Tactics: a selected zone can be dismissed, each death shows its state** — the user's choice gains a "dismissed" value (`ZONE_ECARTEE`): re-clicking the displayed zone (preselected included), clicking away from any served cell, or Escape when no death is chosen dismisses it, and it only comes back on a change of map, reading, players or respawn; the sequence route (`POST /tactical/{map}/sequence`) now says why a sequence is missing (`sequence_analysis_pending`, `sequence_film_not_analysed`, `sequence_film_clock_missing`, `sequence_map_unmeasured`, `sequence_no_death_position`) while refusals keep the indistinguishable 404 `replay_not_available` (ADR 0029), every death shows a state, and its sequence plays by itself as an animated mini replay; the plan follows the replay canvas height rule and the cockpit height is counted from the content under the Ascension tab bar.
- **Demo** — a replay for every mode present in the films plus a **4v4 match with several mounted vehicle types** (the `vehicles` family, frozen replay `4898d586` on Behemoth), all cooked locally; the demo now extracts the 14 tables derived from the film, the objective score, the squad synergies and the assist model, anonymised and filtered on the demo corpus. The replays added to the demo **survive the following releases** (additive emission, persistent `data/demo_films/` store outside the `git clean`), and the demo films are cooked locally at each replay schema climb, never on the VPS except as a fallback.
- **`levelup backfill-replay` options** — `--since` (canonical match date, union with `--demo`), `--match` (shared resolver, prefixes accepted), `--demo` (frozen replays of the manifests), `--purge-non-geres` (removes the artifact, the `.derived.json` mark and the other files of the matches of an unhandled mode, `--dry-run` first), and `levelup replay-parc-vies` (lives without identity, film by film).

### Changed

- **Rounds decide the score (ADR 0032)** — a measured table (`config/titles/{slug}/mappings/regulation.toml`, `[rounds_decide]`) plus `analysis.ReadTeamScore`: on those modes the point score can hand the advantage to the side that lost, so the rounds won and lost are what is shown, with the API point score kept alongside. Halo has rounds and overtime, never halves.
- **Squad session population, one account (ADR 0033)** — a match belongs to a composition's session independently of who was there at the end: leaving a match is not leaving the session. `composition_sessions[].match_count` becomes the single source of a session count, `/filters/resolve` a load fallback only, with two ratchets.
- **Per-match cadence, not per-minute** — every usage number is a count per **measured match**. User decision of 2026-09-13, applied across Sessions, Squad, Synthesis and Timeseries.
- **Match view rebuilt** — one card template for the page, the three hard-to-compare tables become charts, the score curve follows the mode, distance per weapon lands in sections, frag distribution goes to two levels, special weapon control is broken down by weapon level, and the equipment and weapons that changed nothing fold away behind the game changers.
- **Timeseries and Synthesis** — objectives trimmed to what the mode actually offered, range moved onto Timeseries, activity heatmap restored to its previous shape with a coloured `visualMap` and invisible empty cells, first blood centred.
- **Timeseries pruned around the solo Map control** — the "Payback" card leaves Progression ("Support received" stays, half width) and "Engagement height" leaves the range section; the period "used or wasted" block (`equipment_usage`) and the elevation cloud (`elevation`) leave the code and the contract, the cards of "the shapes you keep" are deleted, and `formes_retenues` keeps only what the objective cards read (12 schemas removed from the contract, objective unchanged byte for byte under a golden test).
- **Squad Synergies without payback or height** (plan `PLAN_ESCOUADE_SYNERGIES_TEXTES_2026-10-07`) — the coordination section of the Synergies tab becomes "Support and range": "Support", then "Range roles" alone. The payback cards (deaths paid back, payback time, timeline and who-for-whom matrix) and "Elevation roles" leave the page; the `echange` block, `coordination.Echanges` / `Ripostes` and the elevation fields of the range profile leave the Go code and the contract (five `SquadEchange*` schemas removed). The Squad's texts, the empty messages of Sessions and Timeseries and the match view's "not synced yet" message are rewritten without personal pronouns or second-person imperatives, and the text guard now reads the whole Squad text set and `squad.toml`.
- **Squad page** — assists as stacked bars, player-by-map with shared axes and a single legend, medals last, and "the shapes you keep" ported in full.
- **`filmdec` and `replay` moved under `internal/games/halo_infinite/film/`** (ADR 0012) — a pure move of 981 renames; `internal/analysis/` no longer holds Halo-only decoding.
- **Chart legends** — ECharts' own palette had crept into 12 legends; semantic tokens only, everywhere.
- **The replay's bounds ignore outlier samples** — one aberrant sample no longer defines the frame; 7 artifacts re-cooked.
- **`X-Replay-Latest-Schema-Version`** exposed under CORS, with an admin badge saying whether an artifact is up to date or needs re-cooking.
- **`expected_win_prob` withdrawn from the UI** — the measure is not reliable enough to be shown.
- **Media likes are per viewer**, with 401 enforced on the 41 mutating player routes.
- **ADR 0023 Phase 5** — the legacy auth fallbacks are gone: `MultiUserTokenStore` is the only source of a refresh token. No `SPNKR_*` env, no `sync_meta.oauth_refresh_token`, no single-user store. Sentinel allowlists are empty ratchets.
- **Dependencies** — js-yaml 4.3.1 (CVE-2026-59870, high), 20 npm minor/patch bumps, kin-openapi 0.147.0, chi 5.3.2, x/crypto 0.55.0; the react-table major and TypeScript 7 are deliberately deferred, with the reason written down.
- **`GET /admin/monitoring/errors` removed** — soak settled, 0 hits in the retained logs since 2026-06-13 and UI-orphaned.
- **Two objective citations disabled, two visuals fixed** — `flag_steals` (user decision 2026-09-10) and `returner_takedown` (user decision 2026-09-19: an in-house commendation — name and definition invented on 2026-07-25, only the `flag_returners_killed` column is native — judged confusing and not worth tracking) ship with `Enabled: false`, no `image_path`, still listed for inventory and EN parity, ignored by the engine; 8 of the 10 v7.2.1 objective citations remain active. The `flag_captures` PNG had a transparency checkerboard baked into its pixels (it rendered on a white square): background stripped, real alpha. `untouchable_carrier` pointed by mistake at a Halo 5 **weapon** visual (`Éradicateur`); Halo 5 has no Oddball commendation, so it now serves a user-supplied skull silhouette, squared to 100x100 with a 2.5 px black outline (`HI_citation_Crane_intouchable.png`). The three `*_Disabled` tests fold into one `TestDisabledCitations` table.
- **Sync through the pool for any followed profile** — a followed profile without a token of its own is synced by the token pool; the title-owned seams are wired into every CLI; `--token-pool-size` caps the number of healthy slots, not the sources tried; the history retry is bounded to one page with a faithful pass verdict; the career rank endpoint is treated as public (the pooled client is no longer pinned); shared migrations run before every CLI sync.
- **Nothing runs for an account without a followed profile (ADR 0035)** — `domain.ProfileGate` on the sync coordinator, the watcher daemon and the SSO; the instance lock is decided in a single place (`authz.InstanceLocked`) with safe defaults in enforced mode.
- **Mode names from inverted `pair_name`s** — "Slayer:Arena", "CTF:Arena Neutral Flag" and their kin give a mode, not a container (a single list of container tokens in `analysis/modelabel`); French seeds "Assassin en duo" and "Assassin tactique".
- **Labels** — weapon names follow the request locale (match view, per-weapon accuracy, highlight weapons, Home favourite weapon); the Synthesis hijack card carries one label for every title ("Dépositaire" was the name of the Reclaimer medal); French vocabulary: "hauteur d'engagement" instead of "dénivelé", "appui" for an assist between teammates, "usages" instead of "gestes", with guard-rails against the old words.
- **Weapon levels on display** — bonus pads (camouflage, overshield) are equipment and leave the weapon sections, "unclassified" no longer has a row, and the display order of the tiers is decoupled from the tie-break.
- **One heat-map grid** — Synthesis, Relations, Explorer and Squad share a single categorical grid renderer, without a gradient bar.
- **Squad filter bar outside the layout** — its transient state lives in the bar, so a click no longer replays the chart animations (9 → 0 renders of the page content, boundary guard-rail).
- **Head-to-head clean-up** — the never-filled `filters` field of `CompareRequest` is removed, and so is the "cross sample" fallback, which was serving Halo 5 campaign co-op stats as a matchmade sample.
- **CI budgets** — the Coverage job goes from 45 to 60 minutes (cancelled at 45 twice in a row on `feat/v75`, 35 to 41 minutes when it passes, return criterion written in the workflow); the decoder unit job gets 300 s on the Windows runner.
- **Loading performance** — measured on the local development server, same protocol in the morning and the evening of 2026-09-23 (one player, 1,160 matches, DuckDB at the production defaults of 2 threads / 512 MB): Squad first visit 194 s, with 4 responses cut to 502 and replayed → 2.6 s; Squad reload / rail click 26.3 s / 8.2 s empty + 26.8 s → 1.6 s / 0.24 s; Synthesis 6.2 s → 2.4 s; Sessions / Timeseries 6.1 s / 9.5 s → 0.7 s / 0.9 s; Career encounters and rivals 10.7 s and 10.1 s → 1.6 to 4.5 s and 2.1 to 6.5 s (three passes); Home 4.2 s + 2.6 s → 2.1 s; `/filters/resolve`, field mappings and `/bootstrap` 0.2 to 0.6 s, two to three times per page → 1 to 8 ms after the first call; the LUSR post-sync step 1,243 read/write swaps in 75 s → 11 per cycle. Gamertags come from the read's own directory instead of the whole-history name view `v_gamertag_lookup`. Reads of `_latest` views bind their match scope under the window instead of computing it over the whole table. The Squad page loads its data once per request instead of N times, and a light sessions read anchors the session before the single heavy request. Data re-read from one request to the next (season catalog, field mappings, filters, history, profile snapshot) goes through caches invalidated at sync, never filled by a degraded load. The LUSR post-sync step reads its watermark before taking any writer, so a sync with nothing new takes none. The server write timeout goes from 30 to 120 s, a cancelled request ends as 499 and a busy database as 503, and the client passes its abort signal and no longer replays on 502 / 504. Every page read declares its duration sections (`http_timings`, `LEVELUP_SLOW_REQUEST_MS`), and the DuckDB bounds are read when each connection opens, so `.env.local` is honoured. These rules are frozen by ADR 0036. The match view and the Relations page no longer read the name view either (2026-09-26, measured on a copy of the database, 2 threads / 512 MB, player `JGtm`, machine under load): each match-view read (scoreboard, events, encounters, event names) 3.3 to 3.6 s → 5 to 89 ms median; Relations heatmap 5.0 to 20.4 s → 78 to 94 ms; Relations list 8.2 to 14.1 s → about 2 s, the rest being the kill-feed window over the whole history. No displayed name changes. Then (same copy and conditions) the superseded decode passes are compacted — about 90 % of the film-table rows, 11.27 M → 1.12 M, the file 1,264 → 351 MiB with `--rewrite-file`, every `_latest` view unchanged — and the Career, Relations and Tactical reads are bound to the player's own matches: Career encounters 1.83-1.87 s → 164-187 ms, rivals 3.07-3.81 s → 133-247 ms (read once instead of twice), Relations list 1.92-2.43 s → 233-272 ms, match-view encounters 1.9-2.5 s → 236-296 ms, Tactical deaths per map 2.70-2.93 s → 227-383 ms (27-53 ms on a 30-match filter).

- **Security audit and hardening** — an adversarial audit of the exposed surface (9 axes, every P0/P1 checked by an opposing read) then a plan L0 to L11: 12 P0 and 17 P1 of the register closed, each with a red-then-green test and a class guard-rail, two review rounds and a control read (3 P1 in round 1, 1 in round 2, all fixed). The client IP can no longer be forged and failed logins are rate-limited; inputs are bounded (default 1 MiB body, shape of `/session/context`, ranking and size parameters); one access decision per profile (`middleware.PlayerAccess`: read by the owner, a group co-member or an admin, write by the owner or an admin, the family reading in read-only), a media like attributed to the visitor's own profile, notifications reserved to their owner; a Microsoft sign-in writes nothing into the session until the post-flow strategy has succeeded, a session ends server-side (`Store.Revoke`), renews its identifier at every sign-in and is revoked on a password change; costly work is bounded (device flow 20 pending attempts and 3 per IP, asset identifiers validated against the local catalogue before any outbound call, one match-exclusion recompute at a time per player, a single ffmpeg launcher with two named pools); files and paths are guarded (media, slug, hexadecimal `match_id` at the replay boundary, `/static/`, upload content) along with a CSRF check; the Go toolchain moves to 1.26.9, the CI is blocking and its actions are pinned. Production hardening done on the VPS along the way: nginx no longer trusts a forgeable IP header, bodies are bounded, rate limits are set, the version is hidden, TLS 1.2+ is explicit, and the `v` parameter of images is filtered against the reading of arbitrary `.png` files.
- **Post-sync order** — squad, LUSR, CSR and aggregates now run before the slow film steps, commendations after the replay; `is_with_friends` is set at the very first write with the predicate of the recompute, in V1 and V2, so a squad match is no longer "Solo" without LUSR for minutes. The V2 post-sync takes the player lease like V1.
- **LUSR v1 removed (decision D-6)** — v2 is the only path, with no environment switch: it skips excluded matches, a match exclusion replays the v2 chain of the player (reset sentinel, then replay) taking the shared writer in short bursts (50 matches or 2 s) and never continuously, and the 8 components are written by v2 again (they had not been since 2026-07-18).
- **The replay no longer handles Firefight** (decision of 2026-10-15: PvE is not handled) — one predicate, `analysis.SQLModeNonGere`, used by the post-sync queue, `backfill-replay`, the admin actions, the replay map repository and the demo's choice of replays: no baking, and the service answers `replay_not_available` for such a match even if an artifact is left on disk.
- **The Commendations page follows the title capability** — a `citations` title capability (Infinite only, mirror of `citations.engine`) replaces the slug comparisons (Infinite serves the commendations computed by LevelUp, Halo 5 the game's native ones): `POST /pages/citations` sits under `RequireCapability` (Halo 5: 503), the web route is guarded twice, navigation and home read the capability, and a vitest ratchet forbids comparing slugs in the web (one dated exception, `waypointUrl.ts`). The Halo 5 passes of the local `backfill` take their title from `--title`; the commendations pass is guarded by `citations.engine`.
- **Tactics loading goes from 96 requests to 5** (outside images) — `/tactical/maps` carries each map's `calage_fond` (frame of the frozen background) instead of one request per card, and a thumbnail asks for its image only once it enters the viewport.
- **Registry integrity columns** — `participants_loaded` and `player_count` leave `match_registry`, and the participants bit (512) is repaired by rebuilding the registry; the Halo 5 Campaign is excluded from the readers that counted it (see *Ops*).
- **Participation cache** — `RequireMatchParticipation` caches confirmed participations (4 096 entries, oldest evicted, neither `false` nor an error remembered).
- **Server shutdown bounded under Docker's delay** — a global 40 s budget counted from the stop request, 5 s of it kept for closing the databases; every wait receives the smaller of its bound and the remaining budget, an overrunning phase is named in a WARN, and `docker-compose.yml` sets `stop_grace_period: 45s` on both services.
- **CI in parallel batches, 49 → 16 minutes** — Go coverage in 6 batches (one machine each, `-p 1`) merged in a single job, Vitest in 3 batches, a run-own `concurrency` group on `main` and `feat/v75`, path filters, a two-lane `gate-push`.
- **Dependencies (October)** — Go 1.26.9, x/crypto 0.57.0, x/sync 0.23.0, x/sys 0.48.0, x/time 0.16.0, x/image 0.45.0 (GO-2026-6222), modernc sqlite 1.59.0, npm lockfile; `govulncheck` goes from 19 reachable findings to 0.
- **Licence** — see *Added* (AGPL-3.0-only for the code, CC BY 4.0 for the documentation).

### Fixed

- **The shared database of one title stays writable while another title writes (D-15)** — the `pool_swap_hook` re-opened, at every return to read of the Infinite provider, the shared database of EVERY player of the pool, Halo 5 included, so the Halo 5 provider could no longer switch to write ("different configuration"), a sticky state until restart. The hook and `Provider.Subscribe` are removed (archlint guard-rail), a refused read-write opening is logged and counted (`open_rw`), the post-sync commendations are read by segments, the asset-name sweep releases the database before the network, and the sessions recompute job ends `failed` when a player fails instead of reporting success (ADR 0016 amended).
- **The catalogue cron no longer blocks the writes at startup (D-17)** — for about four minutes after a start, the weekly catalogue cron (`ExpandPlaylistChildren`, then the UGC drain) held the shared database through its network calls, so every write that asks for the switch (sessions recompute, potentially the sync) timed out in "drain timeout". The database is now released before the tokens and the network, and the provider names its readers: a WARN "reader held for a long time" (over 2 s, caller and duration), the `shared_provider_reader_slow_total` counter, and the in-flight readers listed in the drain WARN. Verified on the real databases: 49 consecutive sessions recomputes, all `succeeded`.
- **The sessions recompute reports its failures** — a Halo 5 profile was never recomputed (the session path carried no title), and the job now ends `failed`, with the players in error named, when any player fails.
- **Kill positions and lives without a name** — the fatal-blow positions read the merged journal by xuid, hold the last position inside the life, read the vehicle seat and place an already dead killer at the place of their death (a named and counted fallback): killers without a position 1 476 → 78 and victims 1 028 → 85 on 233 films (22 535 frags); lives without a name 449 → 15 on 36 films, none lost on the 2 660 films compared, by three general rules (the index the chunks read outside the table, the chain of contradictions, a bot body that arrives before its first declaration).
- **KOTH Lattice score** — the channel B of a team slot is not a score: an emission outside the domain is dropped at the source (matches `7de0b91d` and `26602661`); six films change series, the others are unchanged.
- **Vehicles on arena maps are a measured zero** — an empty `ti=40` band on read keyframes (an arena match has no vehicle) was reported "not measured" for 201 of 248 matches (`vehicles_not_scanned`); it now counts as a measured zero take (schema 100).
- **The profile's first kills and first deaths** — `computeFKFD` read columns that `highlight_events` does not have (`killer_xuid`, `victim_xuid`) and swallowed the binding error: the profile showed 0 / 0 for every title. It now reads the `kill` / `death` events of the player's matches (Campaign excluded) through the unified loader, with a fallback on the frag journal for Halo 5, and the error is raised.
- **Halo 5 derived values no longer count the Campaign** — the readers of engagement, performance score, assists model, LUSR and sessions exclude Campaign matches; `POST /backfill/start` (empty title resolved to the default title before the player search) and `backfill --csr` / `--shared-csr` (refusal decided on the `match.skill.snapshot` capability, not on the slug) are aligned; the CSR catch-up only takes the candidates of the player instead of calling the skill service for the whole registry.
- **The match view says when a read failed** — a loader failure is no longer shown as "no data", every loader outage is named, and the swallowed read errors of the match-view repository are logged and raised (archlint guard-rail).
- **Xbox sign-in asks for the device code once** — the recovery effect no longer restarts the attempt once it is authorised, and the shared polling stops at success (the server rotates the session at success, which made the old attempt a 404 that the front took for a lost attempt).
- **LUSR chaining and cycles** — the predecessor of the chaining ignores excluded matches and reads the `_latest_by_type` view, the `medal_exploit` option applies to every replay (`MedalExploitOption`), and a cycle whose writer is unavailable or whose context is cancelled between two bursts raises the error.
- **LUSR — the `h5_arena` corruption closed at the source** — the ART index of `match_skill_rank` lies too; the cause is fixed, the reader corrected to the right `_latest` view, a diagnosis and repair tool added, and the purge swap no longer restores only one view out of two.
- **A life is never anonymous** — every life in the film is named by slot occupancy in the frame; the readers that treated "one slot = one named track" as an assumption are fixed, and `match_lives` accepts the identity registry's naming paths. A split life no longer loses flag carries or equipment episodes.
- **The kill feed no longer breaks on bots** — bot rows are named, aggregates stay human-only, and the `[bot]` suffix is not rendered.
- **The match view no longer dies for every match** when a snapshot lags behind its query, and an absent match and a broken one no longer share the same 404.
- **The scoreboard, the identity bridge and the objective layers** — flag assignment walks dated events and takes the flag where the object fell ("never your own flag" is an invariant), the skull gets the same identity bridge as the flag, KOTH hill ownership is designated by the film, and the blind spot of strongholds (a drop at the foot of a support is not a return) is closed.
- **A film that has expired on Microsoft's side is filed as missing** (`IsFilmGoneErr`) instead of being retried forever; the Windows file lock is recognised in English too.
- **The "Clash of Kings" VIP medal has a name and an image again** — seeds without `ON CONFLICT` (inherited table with no primary key), unconditional repair of the stub, and the stub translation purged; medal images are refreshed from the game's `metadata.json` and sprite sheet.
- **The tactical plan layer sits on the map background** — signed indices, background frame, inverted Y; and clicking no longer reloads the page.
- **Grenade throws are credited to their thrower**, projectile flight is cut at the impossible step, and Forge props are attributed per map.
- **Memory** — four separate RAM incidents closed: the leak was the operator, not the process; batch artifact cooking is now forbidden without an explicit go, and `filmproc.AcquireSolo` enforces it.
- **`personal_score_awards` loses its last three ART indexes** — a recurrence of DuckDB #23645 on ordinary inserts; no reader used them (the `_latest` view scans anyway); the `data_health` PSA probe and `cmd/repair_psa_index` are removed, the existing ratchet extended.
- **Provisioning an additional title processes all of its databases** and joins the errors — Halo 5 had been left without its shared and social databases from 12 to 20 September.
- **Boot anomalies** — the `weapon_families` label purge now belongs to the Halo 5 migration set (a provisioning ERROR since 12 September); the shared provider drains its readers with a counter and a channel instead of a WaitGroup (two crashes on 16 September); the `RpsTicket` provenance is measured at the XBL chokepoint and persisted (no more 401 at every boot); the configuration security WARN only fires when the instance is exposed.
- **A starting weapon is read before the first pickup of the life** — the `loadouts` channel is published on a global 20-second keyframe grid, not at spawn; the Impaler left the starting weapons of `b1ad85eb` (6.85 % → 4.25 %) and 34 matches of the corpus changed their set of starting weapons, in the right direction (Go and the TypeScript twin).
- **Replay** — a substitute bot joins the right team (never two "Cobra" teams again), an unknown chassis is no longer scenery (its occupant and shots come back), vehicle shot effects are visible, the base sounds follow the gesture (capture ramp, deduplicated captures, hill by movement, score tick on the game clock), and floor rings (players and objectives) are no longer drawn on flat terrain.
- **`match_registry` team scores back to `INTEGER`** — a schema drift repaired.
- **Media lightbox** — opening the next clip no longer aborts the manifest of its neighbours (HLS `stopLoad` reserved to started instances, thumbnail as poster).
- **Backups** — `data/global` enters the restic scope: per-player friends and Xbox aliases were not backed up.
- **Citation passes read `metadata` through `OpenReadForQuery`** — the admin backfill runs under a read-write handle.
- **Sessions** — the left column shrinks when the comparison drawer opens (one column when the drawer is open, transverse ratchet).

### Ops

- **(1) Re-cook the replay artifacts** — passes (1) to (4) run in this order, **server stopped** (single writer on the shared database). `ReplayDocument.SchemaVersion` is 100 (persisted film facts at revision 17); artifacts cooked at an older schema are served with a "needs re-cooking" badge and some layers stay empty. Run `levelup backfill-replay --only-existing`: it re-cooks only the artifacts already on disk, republishing from the persisted film facts when they are fresh, re-decoding otherwise and writing the facts on the way (one film = one child process; **never** cook in batch on matches without an artifact, never without an explicit go).
- **(2) Re-project equipment and pad usage** — `levelup backfill-usage-summary`, after the re-cook: it re-summarises when the projection revision or the artifact schema has moved.
- **(3) Re-project the weapon tiers of pad pickups** — `levelup backfill-pad-tiers --force`, after the re-cook as well: it reads the replay artifacts, so running it earlier would compute tiers on schema-62 artifacts. `--force` because a starting weapon is now read before the first pickup of the life, and rows already written carry the previous rule, which resume would never revisit. It is also what feeds the Squad "Map control" tab: matches derived while the tiers were broken carry their mark and are never picked up again on their own, so without this pass the tab shows them "unranked". No film is decoded; `--dry-run` first to read the list.
- **(4) Recompute the kill source** — `levelup backfill-killsource` (100 % offline, from the local film cache, independent of the three passes above): revision `killsource-2026-09-22.2` changed the facts, so every match decoded under an older revision is decoded again. 3 workers by default, `--status` from another terminal, resumable by re-running the same command. The isolation revision `isolement-2026-10-14-coequipiers` also makes every match stale once more, to fill `match_death_mates`: the Tactics tab shows the teammates only for matches decoded under it.
- **(4b) Compute the life placement** — the "Grouped or isolated" block of the Map control tab reads `match_life_placement_latest`, which only exists for matches synced after the deployment. Same command as (4): `levelup backfill-killsource --films-only`, **server stopped**, `--dry-run` first. A match counts as up to date only once a placement pass at `PlacementRev` is written after its current lives pass, so the pass decodes again every film that has lives and no such pass — **one film decoded per eligible match, about a minute per film and per worker** (measured locally: 12 films in 1 min 14 s with 3 workers). `--match id1,id2,...` bounds the run to named matches. Running (4) once covers both; deployment starts no re-decoding on its own.
- **(4c) Derive the vehicle takes** — after the artifacts are re-baked at schema >= 67, `levelup backfill-vehicle-takes --force` (server stopped, `--dry-run` first, `--match` to bound). Without it every existing match shows "vehicles not measured".
- **(5) Compact the superseded decode passes** — `levelup compact-passes`, **after (1) to (4)** (each of them APPENDS passes), server stopped; `--dry-run` first to read the gain per table. It rebuilds the film tables with the rows their `_latest` views serve (no `DELETE`, view output, DDL, indexes and sequences checked before each COMMIT), after a mandatory byte-for-byte backup of the file (path printed). Measured on a copy of the local database of 2026-09-26: 11.27 M raw rows down to 1.12 M (90 %), the Career encounters and rivals, the Relations list, the match-view encounters and the Tactics deaths-per-map read 2 to 11 times faster depending on the read and the player; `--rewrite-file` then gives the space back (1 264 MiB down to 351 MiB). Documented in `docs/COMMANDS.md`.
- **Refresh the metadata catalogs** — `refresh-metadata medal-images` for the medal sprite sheet, and the objective / weapon-pad / callout catalogs ship with the release under `data/titles/halo_infinite/reference/`.
- **Re-seed the citation mappings** — `levelup seed citation-mappings` (server stopped: single writer on `metadata.duckdb`) so that the four film commendations ("Tick Tick Boom", "First Strike", "Wonderful Toys", "Almost Doesn't Count", tiers 50-500 for the last) exist, `flag_steals` and `returner_takedown` read `enabled = false` and `untouchable_carrier` / `flag_captures` serve their new visuals. No recompute needed: stored progress is ignored for a disabled citation.
- **Post-deploy recomputes** — the deploy ships code and recomputes nothing: the ordered operator gesture R1 to R10 lives in `docs/RUNBOOK_DEPLOY_CHECKLIST.md` (section *Post-deploy recomputes*): the skill bit of 157 Infinite matches (`levelup reset-bitmasks --apply`), the Halo 5 derived values that counted Campaign matches (engagement, performance score, assists model, milestone dates through `backfill_milestone_dates`, LUSR, sessions), the LUSR v2 replay of every tracked player (v1 rows are still served until overwritten), the film sequence of (1) to (4), the sessions recompute and the demo re-seed, last (it copies the recomputed production data). `levelup backfill --title <slug>` selects the title of every local pass.
- **Token pooling consents** — existing players keep their token in the pool only if their consent is recorded: `levelup pool-sharing list`, then `levelup pool-sharing grandfather --players GT1,GT2` (or `--all`; dry run first, `--yes` to apply) for the players who agreed (step R9 of the runbook, server up). Without a decision a token serves only its owner.
- **Replay cooked locally, then copied** — the artifacts of the matches played since 2025-09-01 and all the demo films are cooked on the development machine (`levelup backfill-replay --since 2025-09-01 --demo`, one film = one child process, never two cooking passes at once) and copied; a re-cook on the VPS remains the fallback, and the demo films are cooked locally at each schema climb.
- **Unhandled-mode replays** — `levelup backfill-replay --purge-non-geres --dry-run`, then without `--dry-run`, on the machine that holds `data/` (Firefight artifacts left on disk).
- **The replay is public in production from 8.0.0** (user decision of 2026-10-17) — `LEVELUP_REPLAY_PUBLIC=1` is already in the production `.env.local`; without it the replay answers 404 to every visitor while the worker still builds the artifacts. The criterion of the replay-local gate (87.39 % shot coverage against 88 % required on the last measure) was knowingly not reached: availability was weighed against precision.
- **The remote replay worker is deployed but not activated** — the `deploy-worker` job runs on `main` only and requires its secrets; nothing changes until it is switched on.
- **`gamefiles` tests stay out of CI** — the `internal/himap` corpus requires a local Halo install; the tag is enforced module-wide by `internal/archlint/gamefiles_tag_test.go`. `go vet` on `himap` / `himodule` needs `CGO_ENABLED=1` (`ooz` is a CGO package).
- **Setting, not a required action: `LEVELUP_SLOW_REQUEST_MS`** — default `1000` (`internal/api/middleware/slog_logger.go`), read once at server start: a request at least that long is logged in `logs/http.log` with `slow: true`, followed by an `http_timings` line when it timed sections.
- **Setting, not a required action: `LEVELUP_DUCKDB_THREADS`** — default `2` (`internal/platform/duckdb/db.go`), the calibration of the production VPS; now read when each connection opens, so `.env.local` is honoured (the process environment still wins). A development machine may raise it: with 8 threads and 4 GB, the Career encounters and rivals took 0.8 to 2.0 s.
- **Setting, not a required action: `LEVELUP_DUCKDB_MEMORY_LIMIT`** — default `512MB` (same file), same reading rule; beyond the limit DuckDB spills to disk instead of failing, so on the VPS it stays below the RAM left free by the container.

## [7.3.2] - 2026-09-05

> Patch release on `main`: the Rankings page's collections can no longer serialise as `null`.

### Fixed

- **Rankings — collections never serialise as `null` again** — the guarantee is raised from the repositories to the service (`GetPage` + `GetCatalog`), with the ratchet extended to the 4 outputs of `GetPage` and the 2 of `GetCatalog`. A title that is active but declares no `world.leaderboard` (`halo_5`) and a database with no snapshot both return `[]`. Adversarial review: 0 findings.

## [7.3.1] - 2026-09-03

> Patch release on `main`: the World ranking page repaired, the public demo stripped of every credential, and a wave of dependency bumps.

### Fixed

- **World ranking — the page repairs itself and can no longer degrade in silence** — the source pages it scrapes had moved, and the page was serving a stale ranking instead of reporting the failure. A ranking that could not be retrieved is now reported as such; an empty ranking and a failed fetch are no longer rendered the same way.
- **The public demo carries no credential at all** — `sync_meta` moves from an exclusion list with a single entry to a deny-by-default **inclusion** list, so a field added upstream can never leak into the demo seed by omission.

### Changed

- **Dependencies** — js-yaml 4.3.1 (CVE-2026-59870, high alert), 20 minor/patch bumps on `apps/web` (PR #77), kin-openapi 0.147.0 / chi 5.3.2 / x/crypto 0.55.0 / modernc.org/sqlite 1.57.0 (PR #76). The react-table major and TypeScript 7 are deferred with their reasons recorded (a `tsconfig` without `baseUrl` is valid under TS 6).

## [7.3.0] - 2026-07-26

> Point release built on the "v7.3 Notion backlog" (branch `feat/v7.3-notion-batch`): an overtime flag measured against a declarative regulation table, a first kill / first death chart replacing two histograms that disagreed with each other, size-based log rotation, and a sweep of fixes on Prestige objectives, the demo, the Halo 5 Achievements page, the language switch and the DuckDB write path. It also folds in the quick-win batch **deployed ahead of the release on 2026-07-26** (`1b18ae609`: `public/` assets in the prod image, objective view in the snapshot, match-view layout, Objectives participation axis), which never carried a version number of its own. **Post-deploy actions are required — see *Ops*.**

### Added

- **Overtime flag (`is_overtime` / `overtime_seconds`)** — no API field carries it (checked on 56 real payloads), so the rule is measured: `elapsed` = median `time_played` over the players present from start to finish (fallback `MAX`), overtime when `elapsed > T_reg(variant) + 40 s`. Calibrated over 1,793 matches (proof of concept on `bc918a5a`: 990 s played against 720 s of regulation time), it yields **0 false positives on 724 control Slayer matches** and flags 761 matches. Regulation times are declarative — `config/titles/{slug}/mappings/regulation.toml`, 9 Arena variants at 720 s on Halo Infinite, **empty on Halo 5** — so an undeclared variant is never flagged (safe degradation, zero slug comparison). `internal/analysis/overtime.go` holds the pure helper and the documented `OvertimeMarginSeconds = 40`, with a guard-rail against redefining the margin elsewhere; `platform/duckdb/elapsed_seconds.go` is the best-effort estimator (structured WARN before any degradation). Computed at read time: **no migration, no backfill, retroactive over the whole history**. Front: `lib/narrative/overtime.ts` as the single source, `narrative.overtime.*` FR/EN, header badge plus an Explorer pill through a `NarrativePill` extracted for the purpose (coexists with the dominance marker).
- **`FirstBloodLanes` chart** — one lane per player: cloud of first kills above, first deaths below, median markers, and a window bar stretched between the two medians (linear interpolation, nulls excluded), with rich labels on the left (player, `med. X → Y`, signed advance) and lanes sorted by median first kill. Outcome tokens only, zero hex; a custom series for the window bar (stretched between two X values, height in pixels) and scatters for the clouds and the medians. Pure builder tested without a locale, shared `first_blood.toml` manifest (FR/EN), showcased on `/lab/charts`.
- **Size-based log rotation** — there was nothing to extend: the `app.log.1-3` files in production are leftovers of the Python `RotatingFileHandler` deleted at the cutover, and the package README assumed as much. Home-grown `rotatingWriter` (~200 lines, zero dependency — `lumberjack` is not multi-process safe) plugged onto the category writer of `MultiModuleHandler`: **100 MB × 3 archives per category** by default, tunable without a redeployment through `LEVELUP_LOGS_MAX_SIZE_MB` / `LEVELUP_LOGS_MAX_BACKUPS`. Multi-process hardening: close before rename (Windows), `SameFile` detection for the loser of a race (re-open instead of a double shift), one-minute cooldown after a failure, and a guard against rotating on every line. The `.log.N` archives are invisible to the admin viewer and to `logtail` by construction (existing `.log` filter).
- **429 responses are observable at last** — `rate_limit_429_total` expvar counter plus a WARN sampled every 30 s through `WithLimitHandler`; `httprate` logged nothing at all, which is the class of the 2026-05-06 image incident.
- **`/docs` (Stoplight) on the root router** — gated on `IsProduction` **or** `DemoMode` (the public demo does not set `LEVELUP_ENV`), alongside `securitySchemes.sessionCookie` declared in the contract with its name read from its source (`session_platform.CookieName`). No `security` requirement is posted: the `bare_routes` ratchet remains the authority on which route is guarded.
- **Objectives participation axis** *(deployed ahead of the release)* — an opportunity index computed on `match_objective_stats_latest`, replacing a PSA sum diluted by the total number of matches against thresholds (350×N) that had never been calibrated. 7 families (`ctf`, `zones_koth`, `zones_strongholds`, `oddball`, `stockpile`, `extraction`, `vip`), weights aligned 1:1 on `awards.toml`, `r = min(1.25, 0.65 × actions/P80 + 0.35 × hold/P80)`, aggregation weighted by `n_f`. Injected into Session Compare/Detail, the squad synergy radar, the Match View radar and the Ascension profile; the axis is dropped when no objective match is in scope or the capability is absent (Halo 5), and untracked teammates are covered (shared source). The `ObjectiveScores` (PSA) reader, now dead, is removed.
- **Two title-scoped asset packs** — Spartan abilities (11 × 2 variants plus an FR/EN index, `static/abilities-assets/halo_infinite/`) and grenades (4 types × 2 variants plus an index, `static/grenades-assets/halo_infinite/`), same convention as `weapons-assets`. No page consumes them yet.

### Changed

- **First kill / first death — one core, no server-side bucketing** — the delay was computed **twice** (squad in 15-second bins, timeseries in 10-second bins) over the same `highlight_events` → T0 correction → min per (player, match, type) chain, and the two charts told different stories. Single core (`firstEventsAcc` + `ComputeFirstEventsByActor`), **per-match values** exposed in the page responses (`first_blood` and `compare_first_blood`), and no bucketing left on the server. Squad: the chart leaves Contributions for the **Dynamics** tab (after Intensity). Timeseries: replaces the 10-second histogram in the same slot (**Progression** tab). Sessions: new block under Intensity, present in the comparison drawer too. Shared adapter `_shared/firstBlood.ts`; `maxSec` = p99 rounded up to the minute with a 300-second floor, so one endless match no longer crushes the scale. Old code **deleted** (2 Go builders, 4 types, 2 web components, orphaned i18n); the T0-shift and skip-countdown tests are rewritten on the new builder.
- **Static assets are no longer starved by the rate limiter** — the extension list is centralised in `middleware.IsStaticAssetPath` (single source, archlint guard-rail against a second list, detector self-tested); static paths are exempt from the rate limit (never `/api/*`, except `/api/v1/assets`); `Cache-Control: public, max-age=3600` on the non-hashed files of the dist, `index.html` excluded — a new build is always served.
- **Runtime settings written atomically** — new `atomicfile` package (temp + rename, in-place fallback bounded to `EBUSY` and to an impossible temp file — a single `Write` plus `fsync`, limitation documented) applied to the 3 runtime writes of `app_settings.json` (`Save`, `SaveTitleOverlay`, `last_notified_version`). Only the last one was actually broken inside the container; the admin toggles gain the atomicity they never had. Archlint guard-rail against a bare write.
- **Fine-grained writer telemetry no longer overwritten** — the `sync_v2_postsync/{weapons,events,psa_aliases}` breakdown existed, but `acquireSharedRW` (`sync_v2_wiring`) overwrote the fine label right before `AcquireWriter`, so **100 % of the production WARNs landed under the coarse label**. `ctxkeys.WithDBWriterLabelIfAbsent` applied at the single faulty site, with tests on the property. Chunk size, watchdog and threshold are deliberately untouched — they will be tightened after reading the telemetry in production.
- **Release notification — quieter startup** — `app_release: emit` filters `auth_only` accounts declaratively **before** resolution (5 WARN per restart → 1 grouped `DebugContext`) and deduplicates per player; each player used to be resolved once per title, a latent bug.
- **`ApiError.details`** — `oneOf[object, array]` restored through the `SchemaTransformer` with an explicit `additionalProperties`: a bare `{type: object}` generates `Record<string, never>` on the `openapi-typescript` side.
- **Match view layout** *(deployed ahead of the release)* — the Media block moves last, alone and full width; the frag grid is carried by `MatchFragCard` with a predicate mirroring `FragSunburst` (no more orphaned "Tools of destruction" at one third width); the chart row and the medals/citations row become fluid auto-fit grids with no orphan; media thumbnails switch to `auto-fill minmax(200px)` instead of 5 viewport columns (~65 px each).
- **`echarts` 5.6.0 → 6.1.0 deferred again** — the v7.2.1 entry announced the bump for v7.3; the decision taken on 2026-07-26 keeps it deferred and `.ai/BACKLOG.md` records it as such. Stated here so the previous entry does not stand as an unmet promise.

### Fixed

- **Prestige — cumulative objectives could never be completed** — the gauge (`computeCurrentValue`) and the persistence (`evaluateOne`) each measured progress their own way, so a cumulative objective displayed an average and never reached its target. Single measurement point `evaluateChallengeNow` for both, with a non-divergence test that makes the drift inexpressible. `CumulativeSince` is an uncapped SQL sum bounded at `created_at`: the `WindowMatches = 20` cap would have truncated a "220 in total" objective. `MedalEvent` removed — no writer, dead code.
- **Demo — improvement campaigns invisible** — the `improvement_campaign` insert used the player slug while the read filters on the XUID, so the demo profile showed no campaign at all; `plan.XUID` is now written. The `'closed'` status, outside the enum, becomes `StatusCompleted`, and `CampaignStatus.Valid()` guards the seed write: the column is a free `VARCHAR`, so an invalid value produced silent invisibility rather than an SQL error.
- **Demo — objective statistics absent, and XUIDs published in the clear** — `match_objective_stats` is now extracted into the demo **without** the `appendOnly` marker (the table is born in append-only form; flipping the flag produces a proven Binder Error). The `xuid` column is added to the universal anonymisation of the demo corpus — without it the extraction published real XUIDs on the public demo.
- **Scoreboard broken by a missing objective view** — the `LEFT JOIN match_objective_stats_latest` leaves Q12 for an isolated query (Q12b) loaded best-effort with a `slog.WarnContext` before degradation: a missing view now yields a served scoreboard and an empty Objectives section instead of a total failure. No duplication (the 41-column SQL and the Go scan were moved, not copied). Local diagnosis: the A/B desync hypothesis is **disproved** (B-swap operates on a single file); the real cause is a v65 snapshot without the objective parquet, its handwritten DDL never migrated. The live fallback is correct and rearms at the next snapshot cut.
- **Halo 5 — Achievements page returned 500** — `milestone_catalog` for `halo_5` lacked `condition_fr` / `condition_en`, and `CREATE TABLE IF NOT EXISTS` never adds a column to an existing table. Columns added to the `CREATE` plus an idempotent `ALTER` step for existing databases (a recorded step is never replayed), seed aligned with Halo Infinite, and a misleading comment corrected. Front: the 3 states of the Achievements grid keep their section title (FR/EN).
- **Commendation labels did not follow the language switch** — `queryKeys.citations` and `commendationTotals` now carry the locale (same pattern as medals), so the labels baked by the backend follow a language switch made during the session.
- **`headshot_kills` never translated** — the contract's snake_case form fell through to `humanizeMetricKey`; the canonical key is added FR/EN in `metricLabel` and the `FieldHeadshotKills` alias is realigned.
- **Field mappings fetched twice at boot** — `useFieldMappings` is gated on `isBootstrapped`, closing the hydration window in which slug and locale still held their default values.
- **DuckDB reference leak at shutdown** — `MonitoringStore` is closed by `ServiceRegistry.Close`: end of the `shutdown_db_leak rw:monitoring.duckdb refCount 1` reported at every stop, and the WAL is finally checkpointed. `SetCronRunSink(nil)` as a belt, `DumpCachedLeaks` test added.
- **A panic could hold the RW writer until the next restart** — the 4 non-`defer` releases of the shared write path (event, weapon and `psa_aliases` bursts, plus `combined_persister`) move under a closure `defer`. A film-parsing panic caught by the global recover used to leave the writer held. The nominal release moment is strictly unchanged.
- **Production images stripped of the `public/` assets** *(deployed ahead of the release)* — `.dockerignore` re-includes `apps/web/public/`; every PNG/WebP was being stripped from the production image (the Waypoint logo of the match tables, `logo.png`, `og-default.png`, the Halo 5 emblems). An asset with a known extension now returns a plain 404 instead of the silent SPA `index.html` 200, a `verify-public-in-dist.mjs` guard-rail runs at the `web-builder` stage of the Dockerfile, and the `useMemo` dependencies on `currentTitleSlug` are fixed in `ExplorerMatchesTable` and `SquadSynergyHistoryTable`.
- **"Incomplete match" banner on every snapshot match** *(deployed ahead of the release)* — a v7.2 regression: Q12 joined `match_objective_stats_latest`, absent from the shared snapshot → Catalog Error → `scoreboard_empty` → the banner shown over perfectly healthy data. The table is now exported in the cut and the `_latest` view recreated at read time, its DDL centralised (`internal/migration/objective_stats_view.go`, 5 sites migrated) with an archlint guard-rail against copies and a snapshot schema contract test (16 relations); an older snapshot self-heals through `ErrSnapshotIncomplete` and a clean live fallback.

### Ops

**Post-deploy actions (required)**

- **Objective backfill to replay** — the server-side backfill was cut short before this branch was merged, and the P80 references of the Objectives participation axis are measured for `ctf`, `strongholds` and `koth` but **provisional** for `oddball`, `stockpile`, `extraction` and `vip`. Sequence: reset of the `MBitObjectiveStats` bit (exact SQL in the doc comment of `cmd/backfill_objective_stats/main.go`), backfill, then re-measure the provisional P80 values.
- **Demo regeneration required** — the objective statistics and the XUID anonymisation only reach the public demo through a fresh cut, and the improvement campaigns need the same regeneration to appear.
- **Existing production log stock to purge** — rotation applies only from its own writes onwards. The historical `app.log.1-3` files (leftovers of the Python handler) are truncated **in place**, never removed: an open file descriptor survives an `rm`.
- **`milestone_catalog` ALTER runs at boot** — one idempotent DDL step on the existing `halo_5` databases at the first start following the deployment. No data is lost.

**Other**

- **No migration and no backfill for the overtime flag** — it is computed at read time and therefore applies retroactively to the whole history as soon as the version is deployed.
- **Log rotation is tunable without a redeployment** — `LEVELUP_LOGS_MAX_SIZE_MB` (default 100) and `LEVELUP_LOGS_MAX_BACKUPS` (default 3), per category.
- **`/docs` is exposed neither in production nor on the public demo** — the gate covers both, the demo included, which does not set `LEVELUP_ENV`.

## [7.2.5] - 2026-07-26

> Patch release closing the operational tail of v7.2.1: the demo deployment pipeline, the Waypoint logo that rendered on Chrome but not on Firefox, and two inverted documentation comments. No schema change, no migration, no post-deploy action.

### Fixed

- **Waypoint logo invisible in the match tables** — three distinct causes, only one of which was browser-specific. (1) The link was a flex container with no size of its own inside an auto-width table cell; Chrome and Firefox do not resolve intrinsic size identically in that configuration and Firefox collapsed the image to zero. The link now carries a fixed size, so nothing is negotiated. (2) The HTML `width`/`height` attributes were missing, leaving the engine without a size before CSS resolution — the point that mattered to Firefox. (3) The asset is a 360×160 logotype forced into a 16×16 square with no `object-fit`: the default `fill` crushed it into sub-pixel strokes on **every** browser, including the ones where it appeared, so this part was never reported. `object-contain` restored, box set to 20×16, and width reserved per icon column (`w-9`) rather than widening the shared cell padding, which would have detached the whole table from its borders. Applied identically to `ExplorerMatchesTable.tsx` and its twin `SquadSynergyHistoryTable.tsx` — the two feed the Session, Timeseries and Career pages as well.
- **Demo milestones stuck at 0 (deploy pipeline)** — `insertDemoMilestonesEarned` attaches the demo metadata read-only to derive milestones from the real catalog, but the regen job only stopped the prod service; the demo container kept the file locked and the step failed best-effort (`Conflicting lock is held in PID 0`). The job now stops `levelup-demo` as well, with an `EXIT/INT/TERM/HUP` trap that brings both services back whatever happens — a regen that fails mid-way can no longer leave the demo down. Milestones go from 0 to 6 on both titles. Demo DuckDB files are now published atomically (inode swap) with WAL handling, so a reader never observes a half-written database.
- **Inverted documentation** — `discovery_client.go` claimed the UGC discovery API needs no Spartan authentication; it returns 401 today (measured anonymously on 2026-07-25). The comment described a bygone state of the API and misled anyone writing a new call. Alongside it, the anonymous route that does work is now documented: the map-variant blob path, which is what allowed 120 of 123 maps to be retrieved without authentication. The Waypoint capability comment claiming Halo 5 does not declare `waypoint_match_url` is corrected too — it has since 2026-07-24, which is what produced a false diagnosis — and the now-stale mention of Halo 5 is removed from the column hint in both locales.

### Added

- **Capability parity guard-rail** — `capabilities_parity_test.go` and `capabilities_parity_scan_test.go`: the capability list existed in three places (the Go descriptor, a validation set, and a front-side list) with nothing tying them together, which is exactly what let the comments drift. Bite proven by mutation: removing `CapWaypointMatchURL` from `knownCapabilities` made the whole Halo 5 title disappear from the registry. The real gap was `knownCapabilities` — the Go↔TS mirror already existed since v7.2.
- **Demo seed integration tests** — atomic publication, WAL recovery and inode swap covered (`seed_demo_integration_test.go`, `seed_demo_wal_test.go`).

## [7.2.1] - 2026-07-25

> Patch release consolidating the "v7.2.1 Notion backlog" (items V721-01 to V721-15, branch `feat/v7.2.1-notion-batch`): three more objective modes collected end to end, ten new objective citations, the Explorer season breakdown completed, the squad-challenge pool repaired, 35 routes added to the published contract, removal of the `arc_titles` structure, and the application version taken out of the build. Per-domain summary. **Post-deploy actions are required — see *Ops*.**

### Added (Go API)

- **Objective stats — Stockpile, Extraction and VIP (V721-02)** — mapping frozen on 10 real `GetMatchStats` payloads: `StockpileStats` (6 fields, 2 ISO 8601 durations), `ExtractionStats` (5 fields, no duration) and `VipStats` (7 fields, 2 durations) — the last one was **real but undeclared in `StatsBundle`** (`internal/openspartan/halo_api_payload.go`) and has been added. Separate migration step `shared_objective_stats_add_stockpile_extraction` (`TargetShared`): 18 nullable `ALTER TABLE match_objective_stats ADD COLUMN IF NOT EXISTS` **plus `CREATE OR REPLACE VIEW match_objective_stats_latest` in the same step** — DuckDB freezes a view's column list at creation time, so without it the 18 columns would be invisible to every reader. The existing `CREATE` is untouched (migrations are name-keyed: already-migrated DBs would never replay it). `ObjectiveStatsInsert` gains 18 pointer fields, `buildObjectiveRow` gains the 3 blocks, and `persistObjectiveStats` goes to 43 columns / 43 placeholders / 43 arguments — still a **pure INSERT**, no `ON CONFLICT`, no `INSERT OR REPLACE`; the 4 durations go through `objectiveDurationSeconds` (fractions preserved). Read chain extended in parallel (`ObjectiveRaw`, Q12, scoreboard scan, `buildScoreboardObjective`, `MatchScoreboardObjective`). Anonymized fixtures under `internal/sync/objective/testdata/objective_stats/`. `ALTER ADD COLUMN` is pure DDL, outside the ART #23645 perimeter; no ART guard-rail touched, no new capability (`CapMatchObjectiveStats` / `CapObjectiveStats` are already table-generic; Halo 5 stays `not_exposed`, the table simply stays empty for that title).
- **Elimination and Infection deliberately NOT specified (V721-02)** — no payload in the corpus carries those blocks: the two Arena:Attrition matches (`GameVariantCategory` 7) expose `CoreStats` only at both player and team level, and the only Infection candidate is a Firefight UGC (`GameVariantCategory` 41). No schema was inferred by analogy. Resumption condition: a matchmade match of either mode played and synced, then the same pattern replicated (1 ALTER migration, 1 block in `buildObjectiveRow`, 1 UI column set).
- **Ten objective citations (V721-03)** — `flag_captures`, `flag_secures`, `flag_steals`, `returner_takedown`, `unstoppable_carrier`, `aggressive_return`, `zone_defense`, `untouchable_carrier`, `skull_carrier_takedown` and `skull_grabs` seeded in `defaultCitationMappings()` (`seed_citation_data.go`) with 8 tier constants calibrated on `match_objective_stats_latest` (reference player: 304 objective matches) rather than on the generic ladder, which would have made four of them literally unreachable. Full EN parity (`citationDisplayEN` **and** `citationDescriptionEN`, 98/98, zero orphan) and four guard-rails: norm uniqueness, on-disk existence of every `image_path`, EN coverage of the display name, and a fixture pinning the 10 source columns and their tiers. The registry now holds **98** citations.
- **Explorer — complete season breakdown (V721-06)** — `deterministicSeasonPath` (catalog id `^season(\d+)$` → `Seasons/Season{N}.json`, `extra.matchmade_path` override for the intra-season operation) and `seasonCMSPaths` (deduplicated union, deterministic path first) in `explorer_target_seasons.go`. `computeSeasonBreakdown` no longer tries only the seasons present in `rec.SeasonIDs` — the cause of the "5 out of 14" diagnosed earlier. `domain.SeasonMatchCount.Unresolved` (optional, `omitempty`) plus a section status (`ok` / `local_partial` on partial resolution / `failed` when nothing resolves) separate "season not played" from "season not retrieved". The concurrency cap (`seasonBreakdownConcurrency = 6`) is unchanged and the CSR fan-out — the expensive one, one call per engaged ranked playlist — is now requested only for seasons with `matches > 0`, so the CSR budget is identical to before.
- **Guard-rails** — `no_cross_title_aggregation_test.go` (AST scan, 4 detectors, dated allowlist, bite proven against the exact code removed below); `bare_db_recovery_routing_test.go` (forbids flat access on a bare `db *duckdb.DB` field inside `platform/duckdb/prestige/` — the hole both recovery incidents went through, invisible to `player_db_recovery_routing_test.go` which only sees `pdb.Player.Query(` forms); `default_status_ratchet_test.go`; `TestSharedObjectiveStatsStockpileExtractionColumns` (18 columns, nullability, type family, round-trip **through the `_latest` view**).

### Added (React / TypeScript)

- **Three objective column sets** — `ObjectiveMode` gains `stockpile` | `extraction` | `vip`; `detectObjectiveMode` and `objectiveColsFor` extended in `MatchScoreboard.logic.ts`: 4 Stockpile columns, 4 Extraction, 5 VIP out of the 18 exposed fields (the remaining 5 stay in the DTO without a dedicated column, same ratio as CTF, which exposes 11 and displays 4). `longest_time_as_vip_seconds` aggregates with `max`, never a sum (same rule as Oddball). 13 label/tooltip keys added in **both** locales in `match-view/i18n.ts`.
- **`lib/charts/avgLife.ts`** — the single front-side average-lifespan helper (real value, proxy fallback), and `lib/narrative/dominance.ts` as the single source of the dominance tokens.
- **Review tooling** — `ReviewBadge` + `lib/review`, inert outside a review pass, wired through a `reviewKey` prop on the charts under review.

### Changed

- **Published contract completed (V721-04)** — the four gates of the render harness (`BuildDemoRouter`) were loosened so Prestige, catalog, auto-sync diagnostics and assets metadata mount: **+38 operations, −3, i.e. 35 routes newly published** in `api/openapi.yaml`. `EmptyCatalogRepo` (demo fallback, same stance as `EmptyAssetMetadataHandler`) is injected into the **same** `CatalogHandler`, so the 3 catalog routes are declared once and there is no twin handler to keep in sync; it is never used outside demo mode. A **single harness** was kept on purpose — a second one would reopen the drift channel closed in v7.2.
- **Nominal response statuses (V721-04)** — `humacore.DefaultStatus` posted on **23 routes** (11 × 201 Created, 12 × 202 Accepted). The status is declared once at mount time and is the single source for both the runtime and the document; `default_status_ratchet_test.go` locks it. `api/openapi_manual_fragment.yaml` shrinks accordingly.
- **Application version leaves the build (V721-15)** — `ARG VERSION` and `-X main.version` dropped from the `Dockerfile`, `build.args` removed from both `docker-compose.yml` services. The version now travels **only** through the runtime environment (`LEVELUP_APP_VERSION`), which `scripts/deploy.sh` persists into `.env` so compose reads it for every service and every command (`up`, `--force-recreate`, reboot, manual ssh session) — that is what covers the case which motivated baking it in originally (env lost when the demo-regen recreates the container). Two consequences: tagging a release no longer invalidates the CGO build layer, and the prod and demo images can no longer diverge — the cause of the two parallel CGO compilations that exhausted the VPS during the v7.2.0 deployment. Divergence is now impossible by construction instead of avoided by keeping two values aligned by hand. The demo service reports the real version instead of `dev`. `main.version` remains a fallback for a local `go build` with ldflags.
- **Dependabot (V721-01)** — `js-yaml` override raised to `^4.3.0`, `brace-expansion` overrides added (`^5.0.7`, and `^2.1.2` scoped under `@redocly/openapi-core` → `minimatch`): the three `high` alerts are closed. All three are DoS issues in build tooling never loaded by the browser, and all three fixes are patch bumps. **`echarts` 5.6.0 → 6.1.0 deliberately deferred to v7.3** (dated backlog entry, criterion: chart suite green + visual pass) — a major bump on the engine behind every chart in the app is not a patch-release change.
- **Prestige reads routed through recovery** — `prestige_metadata_repo.go` and the five flat single-row reads of `prestige_social_repo.go` (`GetUserPrestige`, `GetUserPrestigeCrossTitle`, `SquadRepo.Get`, `SquadChallengeRepo.Get`, `CountActiveParticipants`) moved to the `*Recovered` variants; file contention is translated into `dblease.ErrDBLocked` by `translateSocialLockErr` (`prestige_social_recovery.go`, second copy of the pattern — centralisation plus guard-rail at the third).
- **Squad challenge pool** — `squadEligibleTemplates` discards `eval_type=threshold` templates, whose displayed rule does not match the evaluation actually performed (cumulative for everyone in V1). An empty eligible set degrades to `200 []` with a structured log separating an empty catalog from a fully filtered one; no slug comparison introduced.
- **Average lifespan** — `avg_life_seconds` (native API value) exposed and preferred over the `time_played/(deaths+1)` proxy. `buildCorrelationPoints` was a **third** consumer computing its own inline proxy — the histogram and the scatter told two stories about the same metric — and is rebased on the shared `matchAvgLifeSeconds` helper with the same Debug telemetry (fallbacks / used / total). It is extracted into `timeseries_service_correlation.go` (adding the telemetry pushed `timeseries_service_tabs.go` to 517 lines, above the 500-line threshold); the `LifeBuckets` doc comment in `domain/timeseries.go` is corrected accordingly.
- **Win rate and MMR on separate axes** — Y2 becomes the win rate bounded to [0,100] with a `%` formatter, Y3 carries the MMR (`offset: 48`, added only when the title provides it, so no ghost axis on Halo 5); the grid right margin widens only when the MMR axis is present. The two shared an auto-scaled Y2 on which the MMR crushed the win-rate curve onto the bottom line. The squad chart was already correct and is untouched.
- **Synergy radar** — the raw value is shown next to the normalized 0-100 score in the tooltip (`SquadSynergyRadarAxis.raw` was already carried by the DTO), with precision adapted per axis magnitude rather than a single rounding that would flatten the ratio axes.
- **Dominance on the outcome tape** — `dominance_flag` added to the two DTOs concerned (`omitempty`, 0 disappears from the JSON) and rendered as a marker on `OutcomeSequenceTape`.
- **Documentation** — ADR 0014 §6.1 amended: the soft-negative coach signal shipped while the ADR still stated "positive alerts only" (inverted doc), with its guard-rails now written down (−0.10 threshold over ≥ 14 days, neutral category, never `outcome-loss`). `docs/COMMENDATIONS_REFERENCE.md` and its FR pointer updated (88 → 98 citations, "PvP — Game mode" table 11 → 21 rows, 4 of them corrected from `award` to `objective_stat`). `internal/openspartan/doc.go` now points at `docs/ARCHITECTURE_V6.md`, where the OpenSpartan import feature is documented for the first time outside the code — the actual cause of the recurring "why is there an openspartan package?" question (743 occurrences, zero dead code, `RequireAuth`-protected, 73 % covered). `CoachFocusCard.tsx` string object migrated to the `profile.coach.*` i18n manifest (ADR 0003), the last coach component with a hardcoded `STR` object.
- **Plans closed and archived** — `PLAN_COACH_V3_GENERATION.md` (delivered at ~95 % on 2026-06-09, still labelled "Proposed", with stale line references) and `PLAN_CROSS_TITLE_ARCS_2026-07.md` moved to `.ai/archive/` with a corrected execution record; `.ai/BACKLOG.md` triaged (4 delivered entries removed, the `seedWeapons` entry corrected — `weapon_labels.name_fr` is a **live third link** in the resolver `COALESCE`, not vestigial plumbing — and a dated `echarts` 5→6 entry added).

### Fixed

- **Security — three catalog routes mounted without an auth guard** — `/titles/{slug}/catalog/{playlists,pairs,maps}` sat outside any guard while accepting `?xuid=` and `only_played`, leaking one player's activity without authentication. `RequireAuth` applied on **both** branches (nominal and demo fallback); no front caller was affected, verified. The ratchet had never seen them because the demo harness did not mount them — mounting them for V721-04 is what exposed the hole.
- **`GET /prestige/me` without `title_slug` returned 500** — `GetUserPrestigeCrossTitle` scanned `MAX(updated_at)` (an aggregate, therefore NULL over an empty set) straight into `prestige.UserPrestige.UpdatedAt` (`time.Time`); no sentinel was recognised by `serviceError`, so the default branch answered 500. Now scanned through `sql.NullTime` then converted: a player with no PP gets an empty prestige, same contract as `GetUserPrestige`. Audit of the file's other aggregates (`COALESCE(SUM(...), 0)`, `COUNT(*)`) found no second site at risk.
- **Squad challenge pool returned a permanent 500** — `prestige_metadata_repo.go` used a flat `r.db.Query`, so `dblease.ErrDBLocked` was never raised and the handler's 503 mapping never fired; a single concurrent invalidation left `POST /squads/{id}/challenges/pool/refresh` failing until the next restart.
- **Joining or abandoning a squad challenge answered 400 instead of 503** — the error chain was re-wrapped into `ErrInvalidInput`; the cause is now preserved through a second `%w`.
- **`stats_canonical.go` comment** — claimed `OffensiveConversion` / `DefensiveResistance` "stay nil" while they are computed by `ComputeCombatYield`; only `MedalExploitScore` is actually left nil in that converter.
- **Misplaced doc block in `seed.go`** — it documented `defaultCitationMappings` while sitting above `SeedMedalDefinitions`, whose `//nolint` it covered by accident; moved above the function it describes, in `seed_citation_data.go`.

### Ops

**Post-deploy actions (required)**

- **Objective backfill, preceded by a targeted reset** — `markObjectiveDone` sets the `MBitObjectiveStats` bit for every fetched match, including those that produced no row — which was the case of every Stockpile / Extraction / VIP match under v7.2 — so `listCandidateMatchIDs` now excludes them. The exact reset SQL is in the doc comment of `cmd/backfill_objective_stats/main.go`. Matches synced after the deployment need no reset: the native sync never sets that bit.
- **Citation re-seed and full recompute** — `levelup seed citation-mappings` (expected: 10 inserted, 88 updated) then `levelup backfill --all --citations-recompute-all`. The incremental `--citations` path is **not** enough: already-processed matches carry a sentinel row and would not be replayed, leaving the ten new citations at zero across the whole history. Both write to DuckDB — stop the server first (one writer process per DB, ADR 0013/0016).
- **`drop_arc_titles` runs at boot on every player DB** — no data is lost (the table mirrored `arc.title_slug` 1:1), but the DDL executes on the first start after the deployment.

**Other**

- **Two of the ten new citations ship with provisional in-house artwork** — `flag_captures` and `flag_steals` point at placeholder SVGs. Replacing them means dropping the final PNGs into `static/commendations/halo_infinite/`, switching `.svg` → `.png` in the two `ImagePath` values and re-seeding; `TestCitationImagePaths_ExistOnDisk` fails if the extension is switched before the files land.
- **The application version now comes from the runtime environment only** — see *Changed*; `scripts/deploy.sh` writes it to `.env`.

### Removed

- **`arc_titles` (V721-09)** — the multi-title arc capability is dropped: `drop_arc_titles` migration step (the historical `create_arc_titles_join` entry is kept — it is a `schema_migrations` record, not executable dead code — with a declared creator → dropper dependency and its `ApplyBackfill` removed), `ArcTitlesRepo` and its implementation, the `Create` invariant, `creditTitlesFor` (callers fall back to `[challenge.TitleSlug]`), `internal/prestige/cross_title.go` and the three dedicated test files. `order_audit_test.go` now asserts the table is **absent**, and a Phase-2 ratchet forbids reintroducing cross-title aggregation. Rationale and the rule itself are recorded in the `arch-rules` skill.
- **`PrestigeRepo.GetLeaderboard(titleSlug=nil)`** — the cross-title branch had no production caller (the "PP leaderboard" front page is a placeholder that fetches nothing) and was forbidden by the ratchet anyway. The parameter goes from `*string` to `string`, so the cross-title path is no longer expressible at compile time, and an empty slug is rejected with `prestige.ErrInvalidInput` instead of being degraded into "all titles".
- **`CountActiveParticipants`** — no production caller: one interface declaration, one implementation, two test stubs and one reopen-test step removed.
- **`weapons.name_fr` column (V721-05)** — dropped from the registry `CREATE` back in V72-06 and read by nothing since, the column nonetheless survived on already-migrated `metadata.duckdb` files: DuckDB refuses `ALTER … DROP COLUMN` while the ART primary key (`title_slug` + `weapon_key`) exists. New `purge_weapons_name_fr_column` step (CTAS-swap rebuild, `TargetMetadata`), ordered after `add_weapon_registry` with the dependency declared in `order_dependency_test.go`. Idempotent (no-op when the column is already gone, when the table is absent, and on a second run), loss-guarded (row counts compared inside the transaction before any `DROP`), composite primary key recreated after the rename. The non-DROP comment in `weapon_registry.go` now points at the migration instead of the backlog. **Not to be confused with `weapon_labels.name_fr`**, which is very much alive — it is the third link of the display-name `COALESCE` and the safety net for weapon ids that have no `weapon_key` in the registry yet.

## [7.2.0] - 2026-07-25

> Point release consolidating the "v7.2 Notion backlog" (items V72-01 to V72-34, branch `feat/v7.2-notion-batch`): objective-mode statistics end to end, `api/openapi.yaml` now **generated** by Huma, eradication of the cross-title leaks, Explorer live reads through the token pool, Discord alert hardening, and roughly twenty UI/i18n fixes. Per-domain summary. **Post-deploy actions are required — see *Ops*.**

### Added (React / TypeScript)

- **Objective stats — 4 surfaces** — `MatchObjectivesSection` (per-team scoreboard section, one column per stat of the mode played, "Team total" row aggregated at read time), Synthesis `objective_stats` block, `SquadObjectiveStatsPanel` (squad cumulative) and `TimeseriesObjectiveCard` (scope KPI, deliberately preferred over per-match `omitempty` fields). All double-gated (title capability `objective_stats` + data-driven), zero dead code; Halo 5 does not declare the capability, so the sections stay hidden.
- **Explorer — live status badges** — `ExplorerLiveStatus` (`ok` / `failed` / `no_auth` / `local_partial`) surfaced on the 5 live fetches, with a discreet per-section badge (end of the silent degradation, plan A3).
- **Gamertag search — explicit Xbox lookup** — `useGamertagSuggestions` gains `liveResults` / `isLiveLoading` / `liveAttempted` / `triggerLiveSearch`; "Search on Xbox" button in `GamertagSearchInput` (Explorer) and `GamertagCombobox` (generic), i18n in `common.toml`; stale live results dropped and an explicit "no Xbox result" state.
- **Admin — initial sync for a single player** — card on `AdminSyncPage` (`GamertagCombobox` max=1, optional cap, inline `AdminActionButton`, `useRunInitialSync`, active-title pill) plus a `SyncActionsHelp` legend documenting the scope of the four sync actions (forced cycle / global manual / convergence / initial).
- **Table-header tooltips** — `SortableTh.tooltip` + `ColumnMeta.headerTooltip`, both table families covered, FR/EN content aligned on ADR 0006.
- **Chart legends at the foot of the block** — `ChartCard.legend` + new `ChartLegend` component; informative blocks migrated (interactive legends documented as staying on the canvas).
- **"In placement" badge** — `PlacementPendingCell` variant `perf` on Perf / ΔPerf in the tables and on the home tiles, fed by the new `perf_placement_done/total` fields; the Note column keeps `placement_*`, and no zero is ever fabricated.
- **Sessions** — `SessionCareerXP` chart (XP per match + cumulative XP, mirror of Timeseries, data-driven gate) and a "View synergies" button in the L3 header of a squad session.
- **Squad menu** — the missing "Dynamics" L1 entry (`navL1Sections.tsx` + `common.nav.tab_dynamique`); the page, route and i18n already existed.
- **Match not synced** — dedicated `PageUnavailable` screen on `match_not_found` (FR/EN), replacing the generic error screen.
- **Contract guard-rails** — `contract-surface.guard` (static snapshot of `generated.ts`: 176 paths / 522 schemas / 30 enums, disappearance = red, bite proven by mutation), hardened `response-types.guard` (274 citations resolved, 20 critical responses re-exported), and a vitest guard locking `generated.ts` to `openapi.yaml` in CI.

### Added (Go API)

- **Objective stats (V72-03)** — mapping frozen on 8 real `GetMatchStats` payloads (CTF 11 fields, Zones 6 shared by Strongholds/KOTH, Oddball 6; KOTH = `ZonesStats` confirmed, hill discriminated by `StrongholdScoringTicks > 0`); table `match_objective_stats` created **directly append-only** (sequence + `written_at` + `_latest` view + `match_id` index, ART guard-rails extended); pure `ExtractObjectiveStats` + INSERT-only `persistObjectiveStats` inside the shared transaction, populated by `engine_fetch` and `engine_v2bridge`; extractor isolated in the `sync/objective` sub-package (god-package ratchet). Anonymized fixtures under `internal/sync/testdata/objective_stats/`.
- **Objective capabilities — two axes** — `CapMatchObjectiveStats = "match.objective.stats"` (server axis, governs the data path; `halo_infinite = supported`, `halo_5 = not_exposed`) and `CapObjectiveStats = "objective_stats"` (title axis, governs the UI, mirrored in TS `TITLE_CAPABILITIES` with its parity guard-rail).
- **Objective backfill CLI** — `cmd/backfill_objective_stats`, append-only via `persist.InsertObjectiveStats`; candidates = matches without the `MBitObjectiveStats` bit (1<<23) and without a `_latest` row, bit always set. Local run: 5,656 rows.
- **Objective citations** — new `objective_stat` citation mapping type + `loadObjectiveStats` loader reading `match_objective_stats_latest` (23 columns mapped, integral best-effort); four citations switched from awards to counters: `charge`→`zone_captures`, `got_you`→`flag_returns`, `stakeholder`→`zone_secures`, `flag_carrier_hunter`→`flag_carriers_killed`.
- **Explorer live through the token pool** — resolution order strict fresh session → profile → **pool** (`PolicyAnyPublic`), structured WARN + expvar counters; validated end to end on a target whose own refresh token is dead (career, identity, medals and seasons served identically to a healthy token).
- **Admin initial sync** — `POST /admin/actions/initial-sync/run {player_slug, title_slug?, max_matches?}` → `RunPlayerInitialSync` (RunFull mirror of `RunPlayerConvergence`, distinct `JobTypeAdminInitialSync` going through the ADR 0023 token pool, `resolveInitialMaxMatches` clamped 1..2000), same 400/409/503 contract as convergence.
- **New-medal notification** — `medal_first_earned` category: post-sync diff of medal totals, silent cold-start seed, recap beyond 3 medals, FR/EN medal names, Discord dedup per aggregation.
- **Halo 5 medal categories** — read-time resolver mirroring Halo Infinite: 215 medals in 11 categories under the 4 super-sections (0 uncategorized), no re-seed and no backfill; completeness guard-rail plus a category→super-section allowlist.
- **Per-title weapon names** — `weapon_names.toml` per title (29 Infinite / 55 Halo 5), validated loader, boot seed of `weapon_name_labels`, resolver `weapon_id` → `weapon_key` → `{en, fr}`; two guard-rails (registry↔TOML completeness, old sources forbidden inside the resolver).
- **Perf placement signal** — `perf_placement_done/total` (nullable, `omitempty`) computed by the single shared `computePerfPlacements` (chain via `GetPerformanceChain`, eligibility mirroring the perf batch, filled only when `1 ≤ chain size ≤ threshold` and the match has no `perf_score`), independent of the LUSR/CSR state.
- **Career XP on Sessions** — `CareerXPEstimated` on `SessionDetailMatchRow`, exact mirror of the Timeseries computation, gated by `games.ProvidesCareerXPEstimate` / `CareerXPErasFor`.
- **Discord sync-cycle notification** — `scheduler/auto_sync_notify.go`: `notifyDiscordSyncCycle` wired on the scheduler's periodic tick (existing `discord_notify_sync` toggle, no-op without a webhook or with zero new matches), `mergeCycleNewMatchPlayers` merging V2-engine players and live/safety-net players, deduplicated by gamertag; coach forwarding guard-rail untouched.

### Changed

- **`api/openapi.yaml` is now GENERATED (V72-01)** — `make openapi-gen` renders the shared Huma document in three passes (server paths, opaque-wrapper removal, JSON Merge Patch of the manual fragment) with deterministic serialization and true OpenAPI 3.1. `api/openapi_manual_fragment.yaml` is versioned (9 raw-chi routes, 15 `RawBody`, operation errors and descriptions, 55 non-derivable schemas; the fragment takes precedence). Golden tests `TestOpenAPIYAMLIsUpToDate` and `TestManualFragmentPathsSurviveGeneration` replace the deleted drift test. Semantic diff against the H0 baseline: 597 additions, 16 losses all inventoried (stale yaml), 530 schema names unchanged. **Never edit `openapi.yaml` by hand** — edit the Go handler/DTO, or the fragment.
- **Shared OpenAPI document across the 74 Huma mount points** — `NewAPI` variadic + `WithSharedDoc(cfg, docPrefix)` (legacy unchanged without the option), absolute prefixes at the composition point, `MarkRequestBodyOptional` resolving local→absolute, `OnOperationRegistered` anti-collision hook, fidelity test `TestSharedOpenAPIDocCoversAllHumaRoutes`.
- **Operation metadata on the 204 Huma routes** — `humacore.Op` helper (operationID / summary / tags), verbatim parity with the previous yaml (159 exact, 45 documented supplements), gate `openapi_operation_metadata_test`.
- **Portable DTO semantics as Huma tags** — 19 descriptions, 11 enums and 5 defaults carried by 10 domain types; gate `openapi_schema_semantics_test` (35 semantics verified, 0 loss outside the closed inventory).
- **Unified error model** — a single Go type behind `humacore.apiError`, enriched with `Details any` + `FieldErrors []FieldError` (both `omitempty`) → runtime contract `{code, message, retryable}` unchanged across 458 call sites; `ApiErrorSchema` / `FieldErrorSchema` dropped in favour of `ApiError` / `FieldError`.
- **`groups` routes migrated to typed Huma** — the 7 routes leave manual `writeJSON` / raw chi for the shared document (`RawBody` + in-house decoding preserving the 400 `invalid_body`), identical runtime JSON contract, zero test assertion changed; `Group` / `GroupMember` derived faithfully (`Role` enum, `members` never nil at the source).
- **Cross-title sealing (V72-29)** — `useCapabilityStrict` (fail-closed) on the banner synthesis gates; `titleSlug` added as the 2nd segment of every per-player query-key factory (48 keys, 27 call-site files, prefix invalidations preserved) with a key-completeness guard-rail and an anti-fail-open `spartan_customizer` guard-rail; server caches keyed by title (`HomeMatchesCache`, `CachedRecentMatchesProvider`, `seasonEntries`); `CareerLiveCache` keyed `(xuid, titleSlug)`; appearance store re-keyed `title::player` (v3 migration resets it), emblem and banner colours stored separately.
- **Title-switch race (V72-29bis)** — the Go middleware echoes `X-LevelUp-Title-Resolved` on every response (exposed in CORS); the client rejects any response whose echo diverges from the active title (`title_mismatch`, restricted to GET/HEAD — mutations only warn, as an anti-double-submit); `applyActiveTitle` cancels **before** `POST /session/context`, commits the slug after confirmation, then clears and re-bootstraps, with the bootstrap focus refetch neutralized during the switch.
- **Gamertag search** — new `live` parameter on the endpoint (`ctxkeys.WithGamertagLiveSearch` gating `LiveFallbackGamertagSearch`); **every caller defaults to `live=0`** (local only, ~200 ms) with the Xbox lookup as an explicit action — no surprise latency anywhere, a single arming point.
- **Frag sunburst** — grenades broken down by family (frag / plasma / dynamo / splinter) reconciled against the native total; `mechanic_kills` subtracted from the weapon classes, ending the Halo 5 double count (a melee kill while holding a weapon counted twice). Arc sum now equals the total on Halo 5; the "Frags per weapon" list is unchanged.
- **Match view** — the LIVE fallback is gone: `GetMatchView` returns a typed `match_not_found` 404 as soon as the match is absent from the local substrate (see *Removed*); the pre-existing openapi contract is unchanged.
- **`mode_name_tr` centralized** — 6 copies converged on `duckdb/mode_name_tr.go` with an empty-allowlist guard-rail; two previously swallowed errors are now logged. Squad-composition subtitles get their FR modes from the API (`ModeTranslatorFR` injected into the provider, `analysis.NormalizeModeLabel` for composed labels) and their FR playlists resolved by `playlist_id` (id > `name_fr` > EN).
- **French wording** — "Lobby" → "Partie", the "OC / DR" axes → "Rendement / Résistance" (EN "Yield / Resistance"), "Net score cumulé" → "Solde frags − morts cumulé", and the Meganaut FR description fixed by an idempotent migration (Waypoint's official localization is broken).
- **LeaderboardBlock sorting** — migrated to the shared `SortableTh` (13 headers, `aria-sort` gained), dated exemption removed; bidirectional AST guard-rail on Go `registry.go` ↔ TS `TITLE_CAPABILITIES` parity (dated `weapon_kills` allowlist).

### Fixed

- **Objective stats on live matches** — the watcher derives its options from `DefaultSyncOptions` plus a reflection guard-rail, so extraction flags can no longer be forgotten; without it the feature would have stayed empty on freshly synced matches.
- **Home cache invalidation** — keyed on the player DB's real `(xuid, title)`; it was a no-op keyed on the player slug.
- **Bot XUIDs** — `cleanXUID` handles the canonical `bid(x.y)` form on the objective **and** PvE paths (the bare-digit contract is preserved).
- **Medal snapshot** — `rows.Err` checked; an invalid set now seeds silently instead of emitting false notifications.
- **Explorer** — `navigate(..., { replace: true })` on mode/target selection (no more history stacking on every click); X axis restored on the "Cumulative frag gap" chart (Relations untouched) plus an explicit "no match in common" state; the briefing banner toggle no longer breaks the layout with the long label, and its aria wording matches the visible label.
- **Notifications** — career rank names localized by id (`RankLabelResolver`), `gap` / `current_mu` / `next_tier_mu` parameters rounded defensively.
- **Career page** — Rankings and LUSR/CSR evolution blocks height-aligned (`h-full` + fluid).
- **Squad dropdown** — popover minimum width and two-line subtitle; composite React keys on the player lists (empty, duplicated Halo 5 XUIDs).
- **Halo 5 ghost medals** — 3 `medal_name_id` earned in game but absent from both the official catalog and halopedia (cut/beta content) excluded from the Medals page by a dated list; the underlying data is kept.
- **Perf placement eligibility** — aligned with the batch (`start_time`); top-2 playlists resolved by id.
- **Front-side error reading** — the front was reading a `status.error.message` that does not exist server-side; switched to `error_detail` / `error_code`, with nullability guards. Bodies are now declared on the 7 201/202 responses and 4 missing `requestBody` entries.
- **Squad sorting** — `scoreSquad` compares both sides normalized; residual composed labels no longer break the sort silently.

### Ops

**Post-deploy actions (required)**

- **Objective backfill** — run `cmd/backfill_objective_stats` on prod with the server stopped. Without it, objective statistics only cover matches synced after the deployment.
- **Citation re-seed and recompute** — `levelup seed citation-mappings` then `levelup backfill --all --citations-recompute-all`. The four objective citations are recomputed from `match_objective_stats`: nothing is lost, but their values are revised (source: awards → counters).
- **Contributors** — `api/openapi.yaml` is generated: run `make openapi-gen` then `make generate-types`; `make openapi-check` fails on drift.

**Other**

- **Disk alerts — persistent anti-burst** — `DiskWatchState` persisted outside DuckDB (atomic JSON, `PathResolver.DiskWatchStatePath()` = `data/global/admin_state/disk_watch_state.json`, surviving container recreation thanks to the `data/` bind mount). Entering an alert, worsening, and the single recovery notification now survive restarts; the periodic reminder on a stable overshoot was removed.
- **App version baked into the binary** — `docker-compose.yml` `build.args.VERSION` + `scripts/deploy.sh` computing and exporting `LEVELUP_APP_VERSION` **before** the build. Releases no longer depend on the runtime environment — root cause of the missed v7.0.0 / v7.1.0 release notifications, which returned early on `AppVersion == "dev"`.
- **Dependabot** — #65 (postcss 8.5.16 → 8.5.23, dev dependency) merged, #51 (actions/checkout) closed.

### Removed

- **Match-view LIVE fallback** — the whole chain deleted together with its tests and imports: `tryCanonicalMatchView`, the `dataAdapter` / `viewerGamertag` fields and their `With*` setters, `LoadMatchDetail` on `games.TitleDataAdapter` and its 3 implementations, the Halo 5 `mapping_carnage_detail.go` file, `enrichCommendations` (lifetime totals kept), `ctxkeys.WithViewerGamertag`, the canonical `MatchDetail` / `Commendation` types, plus the orphaned `WithRankedClassifier` and the `ranked_hoppers.toml` boot load.
- **Dead code** — `queryKeys.player()` (0 callers), package `weaponregistry` (0 imports), `CareerPage` and `CareerTopMatchesTable` with their tests (not routed), the weapon registry's invented `name_fr` fallback, and the OpenAPI drift test with its helpers (superseded by the golden tests).

## [7.1.0] - 2026-07-24

> Point release consolidating the "v7.1 backlog" work plus the chantiers merged to `main` since the v7.0.0 tag (median-profile Intensity, Career Medals, Squad Dynamics, Expected-FDA differential, home/scoreboard quick wins, admin appearance diagnostic). Per-domain summary.

### Added (React / TypeScript)

- **Squad — Dynamics tab** — new `/squad/dynamique` tab regrouping the intensity, yield/resistance and engagement sections. Intensity reworked from a match × phase heatmap into a median frag-share profile per phase with a P25–P75 interquartile envelope (`lib/charts/phaseProfile`); Yield and Resistance split into two per-player multi-series charts (`buildSquadEfficiencyMultiOption`); damage-balance in title-lives (`netLives`, 225 Infinite / 115 H5) on Sessions and Dynamics via the generic `lib/charts/cumulativeSeries`; cumulative engagement-gap charts (`TimeseriesEngagementGapTrend`, `SquadEngagementGapChart`, `SessionEngagementCumulative`).
- **Squad objectives (challenges)** — full UI loop: localized labels, join feedback, per-member `SquadProgressList`, abandon/delete (2-click confirm), lifecycle (expiration from template cadence). "Cap d'escouade" renamed "Objectifs d'escouade"; ~40 labels migrated to the `squad.toml` manifest (`[squad.focus.*]`, ICU interpolation, ADR 0003).
- **Career — Medals page** — new `/career/medals` sub-page modeled on Citations: full per-title medal catalog including never-earned medals, grouped super-section → category (SpartanRecord taxonomy), all/earned/not-earned filter and three client-side sorts; multi-title (Halo Infinite rarity pill, generic grouping elsewhere).
- **Career — estimated XP** — cumulative XP curve + XP-per-match on Timeseries, capability-gated (`analytics.career_xp_estimate`), methodology tooltip.
- **Explorer — head-to-head panel** — "Over XX matches together" adds win-rate donuts (together / head-to-head, reusing the Relations donuts) and a cumulative frag-gap-vs-target chart; collapsible, persisted synthesis toggle (`explorerPrefsStore`).
- **Expected-FDA charts** — `TimeseriesFdaGapTrend`, `SessionFdaGapCumulative`, per-member `SquadFdaGapCumulativeCard`; a thin per-match expected-FDA line added on the FDA-gap chart (shared axis); canonical `divergentZeroGradient` helper (two inline copies migrated + guard-rail).
- **Home / Synthesis** — peak-achieved date on best LUSR/CSR cards; longest-loss-streak KPI card.
- **Scoreboard** — per-team identity colours + team logos (data-driven, `/titles/{slug}/teams/{team_id}.png`), shared player-column width.
- **Halo Waypoint column** — optional second action column on match lists (theme-aware logo).
- **Media — per-player audio-track roles** — gear modal in the player gallery to declare voice/game/other roles per track (manual > auto NNLS), FR/EN.
- **Sortable tables** — 16 tables made sortable (TanStack activation on the 4 `ExplorerMatchesTable` consumers, shared `SortableTh` on 8 Career/Admin tables with an anti-redefinition guard-rail, match-view clickable headers, generic `SortingFn<T>`).
- **Admin — Spartan appearance diagnostic** — per-player panel (Data tab) with pure `appearanceDiagDisplay` logic (verdict → status badge + i18n keys), on-click mutation and a re-authentication CTA to the existing SSO.

### Added (Go API)

- **Career XP estimate** — pure `analysis.xp_estimate` (era multiplier × personal_score, TOML-versioned eras: ×1 before 2025-11-18, ×2 after), additive `career_xp_estimated` on `TimeseriesMatchRow`, opt-in capability `analytics.career_xp_estimate` (Halo Infinite); calibrated to ~98.9 % on real data.
- **Path to Hero title-agnostic** — max-rank label resolved server-side (title source → rank-catalog top → generic fallback), carried in `HeroProgress` (`max_rank_name_fr/en`); fixes the Halo 5 XP reference line (9.3M → 50M / SR152).
- **Expected FDA** — `analysis.ExpectedFDA` / `FDADiff` (NaN/Inf guards), `CapExpectedStats` (Halo Infinite only), canonical `MatchParticipant.KillsExpected/DeathsExpected`, per-mode expected-assists batch + per-member resolver; `no_inline_expected_fda` arch-lint guard-rail.
- **Halo 5 vehicles & hijacks** — scoped read of `match_commendations` (natural PK, `INSERT OR IGNORE` → exact `SUM`), bilingual name resolution of the 9 "Destructeur" + "Grand Theft" commendations, `commendations.native` capability; per-title hijack label ("Dépositaire" Infinite / "Vol à la tire" H5).
- **Squad exact-composition** — centralized exact-composition predicate (`filterExactComposition`, pool = friends + top-teammates) across the three intersection sites (`GetPage`, briefing header, Q42 anti-join); `no_raw_squad_intersection` grep guard-rail. Compositions resolved by the current player's absolute XUID (`SquadContext`, `findSquadByRoster` xuid-keyed); append-only `levelup backfill-squad-creators` for legacy squads without a persisted creator.
- **Squad chart chronological order** — `computeMapBreakdown` computes first-appearance order server-side (heatmap pattern, deterministic `mapUI` tie-break); the front no longer re-sorts.
- **Squad challenges lifecycle (Go)** — `SquadChallengeView` (label + participants), `DELETE /squad-challenges/{id}` → `AbandonSquadChallenge` (nullable `archived_at`, non-indexed UPDATE, ART-safe), cascade archive on squad delete, template-cadence expiry.
- **Season pass** — raw `premium_owned` signal (`state.IsOwned`, undiluted) exposed for a reliable Premium badge; server-side locale for Challenges and Battle Pass (`challenge_snapshots` locale column + locale in the dedup key, append-only migration; `preferEN` threaded through the Battle Pass builders).

### Changed

- **URL locale segment** — the active language is now a `{-$lang}` route segment (mechanism was already shipped but dormant), so shared links keep their language.
- **Browser-tab titles** — single locale-aware `resolvePageTitle` mechanism, replacing the concurrent `__root` vs local-effect approach.
- **French wording** — anglicism sweep with an i18n guard-rail (grep backstop) forbidding the old literals.
- **Chart legends** — "Tools of destruction" legend centered below the chart; percentage labels on segments and legends; aligned chart heights across Synthesis, Sessions and Squad.
- **Scoreboard** — Halo 5 team names de-duplicated (`labelHasTeamWord`); MVP/LVP tie-break excludes mechanic kills (assassination / shoulder bash / ground pound) on both server and client.
- **Match view** — assassination/ground-pound/shoulder-bash columns gated by `useCapability('native_kill_mechanics')` (absent on Infinite, where they are stored as `0`, not `null`).

### Fixed

- **Citations (data)** — Firefight "eliminations" now count Firefight victories (`compute_wins_firefight`, tiers 5/10/15/25/50); grenade kills restored; "road trip" remapped to the Splatter medal (`221693153`); "flag defender" disabled (no measuring award); PvE stats query fixed (`total_enemy_kills`, not the non-existent `total_kills`); recompute-force now recreates `match_citations` via the append-only path (`EnsureMatchCitationsAppendOnly`, ADR 0026), no longer the legacy 3-column schema.
- **Halo 5 combat mechanics (data)** — targeted one-shot backfill (`backfill-h5-kill-mechanics`) of `match_participants` rows written as zeros before the mapper activation (2,742 carnages, 4,990 rows across 1,883 matches).
- **Squad** — the "Propose challenges" button no longer swallows its error (error toast front-side, `slog.ErrorContext` on the previously masked 500 branch across the prestige routes).

### Ops

- **Deploy — real Docker purge** — root cause of the 2026-07-23 VPS saturation: deprecated `--keep-storage` (Docker 29) silently remapped to a floor → no-op prunes. Fix: `--max-used-space` real ceiling, failures logged (no masking/abort after cutover), `image prune --filter until=24h` (keeps N-1 for same-day rollback), pre-build < 10 GB guard, versioned daily systemd units (manual VPS install, no cron daemon).

### Removed

- **Dead code** — `winRateVsHistoryChart` builder (0 callers) removed with its orphan i18n key; the 1-player squad-efficiency builder + its toggle/footer legend removed (superseded by the multi-player charts).

## [7.0.0] - 2026-07-23

> Consolidated entry grouping the work delivered since 2026-05-02 — previously labeled "Unreleased" pending the tag; shipped to prod as git `v7.0.0` on 2026-07-23. Per-domain summary, not commit-by-commit. *Version-number note: an unrelated, older `[7.0.0]` entry from the pre-migration Python/Streamlit app (2026-04-12) already exists further below in this file — kept as-is for historical continuity; the two `7.0.0` labels denote different products (Python vs. the current Go/React stack), not a re-release.*

### Added (React / TypeScript)

- **Sessions page — rebuilt** — full UX overhaul: F/D/A per match and per minute, performance score by tier, F/D/A radar, OC/DR cloud and per-match engagement charts with explicit axes and skill-tier bands; A/B compare drawer with shared scales; single-session metrics (Win %, KDR, kills/match, rank delta); adaptive session window; sessions with a single match are no longer listed.
- **Explorer — combat profiles & rivalries** — live read-only combat profile of any non-tracked player (career rank + Spartan grade, cadence charts, short-lived cache); dominance metrics and shared-history encounters; CSV export; cascade-aware filters across five dimensions; per-season match bars with CSR rank badge; partial match-ID search.
- **Explorer — briefing V2** — retrospective briefing refinements (Matches mode): the ranking card is split **per rating type** (CSR / LUSR), each shown as a known-tier progression (e.g. `Or II → Or VI`) plus average points per match — never a raw cumulative delta; new **Streaks** (best win / worst loss streak over the whole filtered scope) and **Highlights** (dominance-flag counters) cards; a **conditional solo/squad** context card (shown only when both sub-groups are relevant); `vs usual` deltas are hidden when the scope is the full history (they reappear as soon as a filter narrows it), with full-history dimensions ordered by win rate; unified section-card headers; date ranges now include the year; the playlist dimension is relabeled `Par sélection` (FR). This replaces the earlier `expected vs actual` win-probability block, removed as unreliable.
- **Explorer — briefing V3 (compaction)** — the Matches-mode briefing banner is compacted so the results table rises above the fold: **Ranking** and **Streaks** become socle KPI tiles, the win-rate trend becomes a bare micro-sparkline inside the **Win rate** tile, the solo/squad split is merged into the `By context` card of the `By…` grid, **Highlights** become a bare pill band, and the outcome-sequence tape is removed; legend `(i)` tooltips on the tiles, the `By…` cards and the band; net KDA is color-coded on every briefing surface.
- **Explorer — briefing V4** — post-review rework of the Matches-mode banner: the **Ranking** module is recomputed **per playlist chain** (one line per `(type, playlist_group)` chain, never a cross-chain arrow) and moves out of the tile socle into a split 4th column under `By context`; the socle tiles are rebuilt around the hero **Win rate** tile (`OutcomeBar` + W-D-T + 4-outcome tooltip) with **colored Perf**, **Total time**, **Peak FDA**, and a priority **cascade** of conditional tiles (Best streak > Peak rank > Peak MMR, at most two of three, never more than eight tiles); the trend sparkline is removed; `(i)` tooltips now render through a **portal** so they are no longer clipped by tile `overflow-hidden`; the results table highlights the **best/worst per key column** (MVP/LVP, reusing the scoreboard style) and uses tighter cell padding.
- **Explorer — briefing V5** — post-review finish of the Matches-mode banner: the **FDA** and **Perf** tiles become **min · average · max** triptychs (server-computed bounds, the highlighted average colored by net-KDA / perf tier), absorbing and removing the standalone **Peak FDA** tile; the conditional cascade now shows all **three** tiles when present (Notable streaks, Peak rank, Peak MMR — Peak MMR visible again, capped at eight); **Ranking** joins `By…` / `By context` as a sibling on a single auto-fit row (no more stacked 4th column); the results table now highlights the **top / bottom decile** (p90/p10 over the whole loaded scope) per key column with a softer tint instead of a single best/worst, and **numeric columns are right-aligned** (header and cells; text stays left); every KPI tile carries an **accent** (neutral token when sentiment-free), first-row values are **centered**, the redundant "N matches" counter is removed and **CSV export moved below the table**; **Streaks** is renamed **Notable streaks**, and dimension/context counters drop the word "matches" (kept as a hover title).
- **Explorer — briefing V6** — post-review finish of the Matches-mode banner: the results-table decile highlight (MVP/LVP) now covers **team MMR** (higher = better) instead of the score column (only its highlight is dropped; the Score column still renders); the **FDA** and **Perf** triptych min/max bounds become more legible (`text-foreground` full contrast, slightly larger) while the colored average stays dominant; every briefing tooltip is rewritten in a **factual, impersonal** register (no second person; the triptych reads "lowest · average · highest"); the **Notable streaks** tile is rendered ~10 % wider and **Peak MMR** ~10 % narrower (flex socle, no gap when conditional tiles are absent).
- **Compare / Face-à-face** — dedicated page with 3-player mirror mode (B vs A vs C), readable career rank + all-time CSR for non-local players, encounter stats and badges.
- **Citations** — dedicated page with composite score, LUSR/CSR badges and `CitationProgressRing`.
- **Ascension** — V3 player profile (radar, style badge, LUSR components, leverage panel), behavioral pattern detection (tilt / fatigue / plateau / ceiling), context grid (by mode/map/squad), campaign tracker with start modal, two-tab layout.
- **Objectives / Prestige** — challenges + squad challenges (collective / competitive), narrative arcs (free creation, presets, deletion, completion bonus), guided/coach-driven mode, PP leaderboard.
- **Squad coach** — squad orientation strip, challenge-pool bias by performance axes, `CoachFocusCard` ("focus of the moment") with soft-negative signal.
- **World leaderboard** — global CSR ranking enriched with native per-player stats, multi-season with cross-season trend indicator, local players surfaced first.
- **Media — HLS player** — in-browser clip playback (`hls.js`) with audio-track selector (game / voice / full mix); manual reassociation modal `MediaMatchPicker` (±15 / ±60 / ±180 min window, map thumbnail, per-team lobby, outcome badge) calling `POST /players/{slug}/media/associate`.
- **Admin dashboard** — full monitoring UI (sync cycles + trend sparklines, convergence, data-integrity invariants, token health, per-player Halo API-call attribution, recurring-error collector, logs, perf).
- **Settings — Backup tab** — restic snapshot status, manual trigger, per-database integrity check.
- **CSR / seasons** — CSR season selector + available seasons, dynamic placement thresholds, ranked badges, season pills with cascade-aware folding.

### Added (Go API)

- **CSR per match & per playlist** — `GetPlaylistCsr`, RankRecap per-match CSR, `season_id` + `is_ranked` at write time, dynamic per-season placement thresholds, authoritative ranked-playlist reference, automatic teammate CSR distribution, CLI `backfill-csr-history`.
- **LUSR v2 (TrueSkill2)** — `internal/analysis/skill_v2/` factor graph + expectation propagation, time-played weighting, quit ordering, pre-match win probability, tier calibration, anti-volatility safeguards; shadow mode then canonical, with offline replay and batch hyperparameter tooling.
- **World CSR leaderboard** — Halo Waypoint scraper, `world_player_season_stats` (append-only) enrichment, multi-token aggregator, dedicated cron + header provider, CLI backfill.
- **Coach advisor & squad coach** — proposal generation/accept orchestration (ADR 0020/0028), post-sync hook, HTTP endpoints, squad orientation + challenge-pool bias.
- **Backup / restore** — `pkg/duckdbbackup` generic restic scheduler + LevelUp adapter, `cmd/restore` point-in-time restore, structured logging.
- **Convergent sync** — autonomous asset-name resolution at primary write, weekly safety-net for stragglers, in-cycle catalog refresh cron, cross-source sync dedup gate, data-quality invariants gate.
- **Match timeline / T0** — `MatchTimeline` + `ComputeT0`, real gameplay duration (pre-match countdown subtracted), `CorrectEvents`/`CorrectImpactEvents` wiring, timezone re-normalization of `first_joined_time`/`last_leave_time`.
- **Achievements (Xbox)** — `sync-achievements` CLI + `RunAchievementsOnly`, cross-DB merge service, HTTP handler, category filter.
- **Access control** — multi-user player ownership + `RequirePlayerOwnership` middleware (ADR 0029), instance lockdown, "page unavailable" gating with `apiErrorCode`.
- **Observability** — `event_id` propagated across sync/auth/watcher flows, expvar concurrency metrics, data-integrity invariants, admin diagnostics endpoints.
- **Explorer briefing DTO — per-type ranking & new sections** — `ExplorerBriefingRanked` reworked to emit one `ExplorerBriefingRankedKind` per rating type (tier start/end labels, placement flags, points-per-match) instead of a raw cumulative delta; additive `KPIStats.RankDeltas []RankDelta` exposing the existing per-`RatingType` buckets; new `ExplorerBriefingContextSplit` (solo/squad), `ExplorerBriefingStreaks` and `ExplorerBriefingDominance` blocks; full-history dimension re-sort by win rate. The `expected_win_prob` computation and its DTO fields were removed. The `outcome_sequence` field and its `ExplorerBriefingOutcome` type were dropped from the briefing DTO (the front-end tape was retired in V3).
- **Explorer briefing DTO — per-chain ranking & socle aggregates (V4)** — `ExplorerBriefingRankedKind` gains `playlist_group`; the ranking is recomputed per `(rating_type, playlist_group)` chain via the pure `analysis.ComputeRankProgressionByChain` (net rating variation per chain, co-signed with the tier progression), replacing the cross-chain `KPIStats.RankDeltas` bucket (now removed). The `trend` sub-DTO (`ExplorerBriefingTrend`/`...TrendPoint`) is dropped; `ExplorerBriefingScope` gains `total_duration_seconds`, `peak_kda`, `peak_team_mmr` and `peak_ranks` (best tier reached per rating system, via `analysis.CSRTierOrdinal`).
- **Explorer briefing DTO — Min/Max scope aggregates (V5)** — `ExplorerBriefingScope` gains `min_kda`, `min_perf` and `max_perf` (`*float64`, `omitempty`), computed in-memory by the symmetric `minScopeFloat`/`maxScopeFloat` service helpers over the already-scanned per-match `KDA`/`PerformanceScore` (no new SQL, no migration); they feed the front-end FDA and Perf min·avg·max triptychs alongside the existing `kda`/`avg_perf`/`peak_kda`.
- **Explorer briefing — relevant ranking chains (V6)** — the ranking module no longer lists every chain: the service keeps only chains with at least `MinRankedChainMatches` (= `MinDimensionGroupMatches`, 10) matches, capped at the `RankedChainMaxCount` (3) most-played (`selectTopByMatches`, restored in canonical order), with a **fallback** that keeps the principal chain (majority rating type) when none reaches the threshold — mirroring the dimensions top/flop policy. In-memory filtering over the unchanged pure `analysis.ComputeRankProgressionByChain`; the `ExplorerBriefingRanked` DTO shape is unchanged (it simply emits fewer entries).

### Changed

- **Auth** — SISU provider by default (MSAL removed from UI); `MultiUserTokenStore` is the single source of truth for credentials (ADR 0023), with dead-refresh-token detection, reconnection banner and opt-in password for fast SSO re-login.
- **DuckDB write safety** — critical tables migrated to append-only / INSERT-only to avoid the ART corruption bug (`match_skill_rank`, `match_csrs`, `player_csr_snapshots`, `pve_match_stats`); shared DB provider (B-swap) enabled by default.
- **Token pool** — honors `Retry-After` (429/503) with exponential backoff, singleflight on the resolver to avoid `invalid_grant` bursts, periodic re-scan to hot-add tokens without reboot.

### Fixed

- **Gamertag display** — single-source lookup view, masked names resolved via `killer_victim_pairs`.
- **Timezone** — `first_joined_time` re-normalization (fixes T0 + quit-ordering offsets).
- **LUSR v2** — watermark-vs-row desync (skipped matches), delta ordered by `start_time`.
- **Media** — HLS audio-track selection on Chrome, HEVC remux on scan, `data/media` fallback when the captures base dir is invalid.
- **Squad** — empty charts with 2+ teammates (deduplicated intersection), displayed session = exact composition.

## [Go-API Phase 14] - 2026-04-29

### Added (Go API)

- **Prestige module — Objectives, Arcs & Squad Challenges** — two migrations: `create_prestige_player_schema` (player `stats.duckdb`) adds tables `arc`, `challenge`, `moment_card`, `prestige_telemetry`, `baseline_state`; `create_prestige_shared_social_schema` (`shared_social.duckdb`) adds `prestige_events`, `user_prestige`, `squad`, `squad_member`, `squad_challenge`, `squad_challenge_participant`. Squad challenges support two modes — **collective** (shared target, each member's contribution counted individually) and **competitive** (members race on the same metric). Repos: `PrestigeMetadataRepo`, `PrestigePlayerRepo`, `PrestigeSocialRepo`, `PrestigeBaselineProvider` in `platform/duckdb`. Lazy service wiring via `prestige_lazy_service.go` + `prestige_setup.go`. REST endpoints: `GET/POST /prestige/challenges`, `PATCH /prestige/challenges/{id}`, `POST /prestige/challenges/{id}/abandon`, `GET /prestige/arcs`, `POST /prestige/arcs`, `GET /prestige/profile`, `GET /prestige/social/leaderboard`.

- **In-app notifications** — migration `steps_player_notifications.go` adds `notifications` table per player `stats.duckdb`. `NotificationsRepo` + helpers in `platform/duckdb`. Handler (`notifications.go`) exposes 9 endpoints: `GET /notifications`, `GET /notifications/unread-count`, `POST /notifications/mark-read`, `POST /notifications/mark-all-read`, `PATCH /notifications/{id}/unread`, `DELETE /notifications/{id}`, `GET /notifications/preferences`, `PATCH /notifications/preferences`, `POST /notifications/test`. Boot wiring via `notifications_boot.go`; routes registered in `registry_notifications.go`.

### Added (React / TypeScript)

- **Objectives page** (`/players/$playerSlug/objectifs`) — two tabs: **Challenges** (active list + `CreateChallengeForm` + guided-mode toggle) and **My Journey** (arc retrospective + Prestige progress). Hooks: `useChallenges`, `useArcs`, `useMyPrestige`, `useAbandonChallenge`. Components: `ChallengeCard`, `CreateChallengeForm`. `lib/prestige.ts` defines contracts: `Challenge`, `Arc`, `UserPrestige`, `Tier`, `Cadence`, `EvalType`, `WindowType`, `ChallengeMode`; `TIER_COLORS` and `TIER_LABELS_FR`.

- **PP Leaderboard page** (`/players/$playerSlug/palmares/prestige`) — community PP ranking across squad and relations; period selector (week / month / all); raw/bonus/total PP breakdown; tier badges. Component: `LeaderboardPP`.

- **Notification center** — `NotificationsBell` in nav bar with unread-count badge, 60 s auto-refresh. Page `/players/$playerSlug/notifications`: cursor-paginated list, category + unread-only filters, day-grouped timeline, multi-select bulk actions (mark read/unread, dismiss, mark all read). Mutations: `useDismiss`, `useMarkAllRead`, `useMarkRead`, `useMarkUnread`. `NotificationsSettingsTab` in Settings.

---

## [Go-API Phase 13] - 2026-05-01 — Sprint 54

### Added (Go API)

- **Volet A — Season Calendars** — `MetadataRepository` interface + DuckDB implementation (`metadata_repo.go`). Tables `season_calendars`, `csr_season_calendars` with ETag/content-hash deduplication. `FetchSeasonCalendar` and `FetchCSRSeasonCalendar` in `platform/halo`. CLI `cmd/refresh-metadata` with subcommands `seasons`, `csr-seasons`, `staging`, `all`. Discord notification on hash change.

- **Volet A — Current Season** — `resolveCurrentSeason` in `CareerService` and `StatsService` via `WithMetadataRepo` optional builder. `syntheticSeasonResult` fallback returns `Synthetic.IsFallback=true` when metadata DB unavailable. `CurrentSeason` field added to `CareerPageResponse` and `StatsPageResponse`.

- **Volet B — Match Privacy** — `MatchPrivacyInfo` + `MatchPrivacyWarning` domain types. `privacy_provider.go` in `platform/halo` calls Waypoint privacy endpoint. `WithPrivacyProvider` optional builder on `BootstrapService`; `fetchPrivacyNonBlocking` with 2s timeout. `Privacy` field in `BootstrapResponse`; `PrivacyWarning` in `MatchHistoryPageResponse` and `MatchViewResponse`.

- **Volet C — Compare joueur vs joueur** — `CompareService` with parallel load via `errgroup` (player A from DuckDB, player B from Waypoint or local fallback). 12 KPIs via `buildMetrics`. `CompareRepository`, `PlayerStatsProvider` interfaces. Handler `POST /players/{slug}/pages/compare`.

- **Volet D — Multi-titre staging** — `EnsureStagingTables` in `metadata_repo.go` creates `waypoint_medals_raw` and `waypoint_assets_raw` tables. CLI `refresh-metadata staging` subcommand.

- **Volet E — CSR Leaderboard** — `LeaderboardService` + `LeaderboardRepository`. Local players (`IsLocal=true`) always ranked first. Handler `GET /players/{slug}/pages/leaderboard`.

- **Volet F — Tests** — `compare_service_test.go` (2 tests), `leaderboard_service_test.go` (2 tests). All pass.

### Added (React / TypeScript)

- `PrivacyBanner` component — shows yellow/red alert for partial/full privacy; integrated in `MatchHistoryPage` and `MatchViewPage`.
- `useCompare` hook (`useMutation`) + `CompareDrawer` with form and 12-KPI table.
- `useLeaderboard` hook (`useQuery`) + `LeaderboardBlock` with season/playlist filters.
- New types: `NormalizedPlayerStats`, `CompareMetricRow`, `CompareRequest/Response`, `MatchPrivacyInfo/Warning`, `LeaderboardEntry/Request/Response`.
- `privacy_warning` field added to `MatchHistoryPageResponse` and `MatchViewResponse` types.

### Changed (OpenAPI)

- New schemas: `MatchPrivacyInfo`, `MatchPrivacyWarning`, `NormalizedPlayerStats`, `CompareMetricRow`, `CompareRequest/Response`, `LeaderboardEntry/Response`, `CurrentSeasonResult`, `SeasonSynthetic`.
- `BootstrapResponse`: added `privacy` field.
- `MatchHistoryPageResponse`: added `privacy_warning` field.
- `MatchViewResponse`: added `privacy_warning` field.



### Added (Go API)

- **HaloClient interface** — `internal/sync.HaloClient` interface extracted from the concrete client. `SyncEngine`, `backfill_weapons`, and `syncCareerRank` now depend on the interface, making all Halo API calls mockable without network access.

- **`mockHaloClient`** — deterministic test double in `internal/sync` (same package). Supports controlled history, stats, film, and career responses, plus call-count assertions. Compile-time check via `var _ HaloClient = (*mockHaloClient)(nil)`.

- **Mock-based unit tests** — `engine_mock_test.go`: 15 new tests covering validation and mock behavior; no `//go:build integration` tag needed — runs on every CI pass.

- **Explorer KDA** — `CommonMatchRaw`, `CommonMatchRow` and the Q19 SQL query now include `kills`, `deaths`, and `kda` columns pulled from `match_participants`. `convertCommonMatches` maps them directly; zero-KDA entries no longer appear.

- **Input validation** — new `Validate()` methods on `FilterContextInput`, `MatchHistoryQueryRequest`, and `SyncOptions`; `xuid` length/digit validation in `syncCareerRank`; both HTTP handlers call Validate() before service dispatch and return 400 on invalid input.

- **Table-driven validation tests** — `internal/domain/validate_test.go`: 27 cases for all three Validate() methods; pure Go, zero CGO.

- **POST /backfill/start** — new endpoint and `BackfillStartRequest` domain type; route registered in `server.go`.

- **`DirMediaIndexer`** — `service.MediaIndexer` interface + concrete `DirMediaIndexer.ResetAndReindex` implementation replaces the old stub; job progress reported via `jobs.Store.Update`.

- **`NewSettingsHandlerWithIndexer`** — additional constructor for `SettingsHandler` that accepts an explicit `MediaIndexer`; original `NewSettingsHandler` delegates to it using `DirMediaIndexer`.

- **Media reset integration test** — `settings_media_test.go`: `TestPostMediaResetIndex_Stub_Replaced` verifies that a POST to `/settings/media/reset-index` reaches `JobStatusSucceeded` with `ProgressPct=100` and no "stub" text in `CurrentStep`.

- **ExplorerMatchRow OpenAPI schema** — `ExplorerMatchRow` in `api/openapi.yaml` now declares `kills`, `deaths`, and `kda` fields.

- **Golden test for KDA** — `TestExplorerService_GetCommonMatches_WithStats` asserts that non-zero kills/deaths/kda from `CommonMatchRaw` are preserved end-to-end through `convertCommonMatches`.

### Changed (Go API)

- **`extractKillsFromLabel` removed** — placeholder function (always returned 0) and its test deleted; KDA data now originates in the service layer.

- **Coverage baseline raised** — `coverage_baseline.txt`: `76.0` → `79.2` (per-package mean after filter); `internal/sync` went from 0% to 13.1%.

---

## [7.0.0] - 2026-04-12

### Added

- **Home V7 — active challenges restored from HaloStats `/decks`** — the Mission Control home now displays the active challenge card again, with deck completion counts, real expiry, localized title/description, Waypoint badge lookup, and the player's actual progress ratio (`x/y`).

- **V7 Synthesis page** — the new top-level section after Squad now works on the full match history by default, with its own local period selector, existing overview charts regrouped in one place, a self-contained solo-vs-squad duel chart, and cleaner long-range top-vs-total bucketing for sparse multi-year histories.

- **Media V2 — persistent likes and richer grouping** — screenshots and videos can now be liked directly from the Media V2 grid, grouped by liked state, session, or solo/squad context, and rendered with the user-provided local heart assets.

- **Challenge persistence layer** — new domain module `src/data/challenges.py` with internal split between `src/data/_challenge_catalog.py` and `src/data/_challenge_snapshots.py`:
  - `challenge_definitions` + `challenge_translations` added to `metadata.duckdb`
  - `challenge_snapshots` added to each player `stats.duckdb`
  - definitions are versioned by `content_hash`
  - player snapshots are append-only and deduplicated on state change via `state_hash`

- **Multi-language challenge catalog** — all challenge title/description translations exposed by the CMS are now persisted locally, normalized to BCP-47, with `en-US` fallback if the requested locale is unavailable.

- **Discord notifications for new indexed media** — a new failsafe module `src/utils/_discord_media.py` sends a rich embed (with GIF/image thumbnail attached) to the Discord webhook whenever new media files are indexed. Anti-spam via a `discord_notified_at` column in `media_files` — each file is notified exactly once regardless of re-scans. New `discord_notify_new_media` toggle in Settings (independent of sync/backfill notifs). Thumbnail is sent as a `multipart/form-data` attachment (≤ 8 MB); graceful JSON fallback if the file exceeds the limit or is unreadable.

- **Invitation-based authentication & registration** — new `/register` route backed by a dedicated `AuthRegisterPage` component; account creation requires a server-issued invitation code passed as a `?code=` query parameter. The Go API validates the code before writing the account (expired and already-used codes return explicit 400 errors). Route integrated in the React routing tree alongside `/login`; `AuthGuard` redirects unauthenticated visitors to the correct entry point based on context.

### Changed

- **Migration loading** — migration steps are now loaded dynamically, so new step modules such as `add_challenge_metadata` and `add_challenge_snapshots` do not depend on a hand-maintained import list.

- **Media V2 rendering path** — the media grid now uses native Streamlit thumbnails instead of a per-card iframe lightbox, plus a shared dialog lightbox with optional auto-advance for videos.

### Fixed

- **Home challenges are now live-first and failsafe** — if `metadata.duckdb` is temporarily locked by another Python process, the Home V7 challenge card still renders from live API data and simply skips persistence for that refresh instead of returning `None`.

- **Media likes survive reruns and reloads** — `data/ui_prefs.json` now preserves structured `media_likes` values during preference merges, auto-repairs legacy stringified likes, and avoids the double-toggle edge case on the heart control.

### Tests

- Added targeted coverage for challenge persistence and Home V7 enrichment in `tests/test_challenges_data.py`, `tests/test_home_mission_control_challenges.py`, and `tests/test_home_mission_control.py`.

- Added targeted coverage for Media V2 thumbnail rendering, like persistence, and button callback fallback behavior in `tests/test_media_components_sprint4.py`, `tests/test_media_v2_grid_interactions.py`, and `tests/test_ui_persistence_v64.py`.

## [6.5.0] - 2026-04-10

### Added

- **Teammates — per-player intensity heatmap** — a new section after "Squad complementarity" renders a match × phase (early/mid/late) heatmap for each squad member's kill profile. A segmented-control toggle (All / per player) switches views without re-querying the DB — data is loaded in a single pass. Reuses `compute_match_intensity_profiles` + `plot_match_intensity_heatmap`.

- **Discord — separate sync/backfill notifications** — a new independent toggle `discord_notify_backfill` is distinct from `discord_notify_sync`. Both checkboxes are now laid out vertically (one per line). `notify_operation_done` routes to the correct flag based on `operation.startswith("backfill")`. The Backfill section in Settings has been moved to last position, under a `st.subheader` with a warning caption and collapsed expander by default.

- **Shared info-layer component** — `_render_note` extracted into a public `render_info_note(key, lang)` function in `src/ui/components/info_note.py`, shared by Teammates and Timeseries pages.
  - 6 new i18n keys in `teammates.py`: `tm_no_data`, `tm_impact_caption`, `tm_weapons_chart_caption`, `tm_metrics_caption`, `tm_note_radar`, `tm_note_cadence`.
  - Captions added: impact heatmap, weapons bar chart, metric bar charts.
  - Post-chart notes added after the synergy radar and cadence map charts.
  - All conditional captions wrapped in `hints_visible()` across Teammates and Timeseries.
  - `EXCLUDED_WEAPON_IDS` import unified from `_weapon_data.py` (replaces the local `_FILM_EXCLUDED_IDS` constant).

### Changed

- **Settings V3 — `frozen=True`, `patch_settings`, atomic write** — major internal overhaul of the settings layer:
  - `AppSettings` is now `frozen=True` — no silent in-memory mutation.
  - `patch_settings(key, value)` replaces direct `save_settings()` calls across the codebase (`streamlit_app.py`, `sidebar.py`, all page sections).
  - `_WRITE_LOCK` ensures thread-safe writes; `_PROCESS_CACHE` deduplicates content to skip needless I/O.
  - Settings UI pages fully migrated to `on_change` callbacks — `_auto_save_show_*` and `_build_settings_from_ui` removed.
  - `_render_backfill_checkboxes` extracted; `_check_settings_consistency` made non-blocking.
  - `save_settings()` kept as a CLI-only wrapper.
  - `path_picker.directory_input` now supports `on_change` / `args`.
  - `__init__.py` exports `patch_settings`.

### Fixed

- **Settings — atomic write + cross-platform recovery cascade** — settings are now written atomically via `os.replace()` after writing to a temporary file. Recovery cascade: valid backup restore → factory reset → empty file protection. Prevents corrupted `app_settings.json` on crash or forced kill.
  - `_atomic_write`: retry `os.replace()` up to 4 attempts (50/100/200/500 ms) for Windows file locking.
  - `save_settings()`: full traceback logged (5 levels) to trace any future accidental overwrite.

- **Settings — `show_records` silently reset to `True`** — default fallback corrected from `True` → `False` in 3 files; `app_settings.json` and its backup updated in place.

- **`plot_map_outcome_timeline` removed** — the chart was disabled via `if False:` in all call sites (`teammates_map_charts.py` ×2, `win_loss.py`). The function and its source file (`_maps_outcome_timeline.py`) have been deleted; orphan i18n keys `tm_map_timeline_title/caption` and `wl_map_timeline_title/caption` also removed. Note: the chart was re-evaluated as option B and remains active in `win_loss.py` via its own implementation.

- **`app_settings.json.bak` excluded from version control** — contains the same sensitive data as `app_settings.json` (Discord webhook, local paths); added to `.gitignore`.

### Tests

- **Settings V3 + atomic write** — 76 new tests (31 + 45); settings coverage: 77.5 % → 87.7 %.
  - `TestGetSettingsPath` (5 cases): `LEVELUP_SETTINGS_PATH` override.
  - `TestApplyLegacyMigrations` (6 cases): `screens/videos` → `captures_base_dir` migration.
  - `TestPatchSettings*` (13 cases): persistence, session_state, no-op dedup, fallback, rollback.
  - `TestOnChangeSetting` / `TestOnChangeShowHints` (5 cases): toast, browser prefs.
  - Recovery cascade: valid backup, factory reset, retry Windows, empty file protection.
- `TestRenderInfoNote` — 10 new cases: `hints_visible`, lists, bold text, paragraphs, empty input.

---

## [6.4.0] - 2026-04-07

### Added

- **Media library — filters & sort** — the Media page now offers a full filter panel:
  - **Owner** — multiselect to show/hide sections (My captures / Teammate(s) / Unmatched)
  - **Map** — filter by map name (from match data)
  - **Mode** — filter by normalized mode label
  - **Outcome** — multiselect (Victory / Defeat / Tie / DNF) derived from match outcome codes
  - **Context** — radio selector to restrict to Solo or Squad matches
  - **Sort** — sort by capture date (default), map, mode, outcome, or owner; ascending or descending toggle
  - Type (image/video) and filename filters preserved from the previous panel
  - Unmatched media (no associated match) are unaffected by match-specific filters and always appear in their own section when selected

- **CSR fanout for squadmates** — when syncing a ranked match, the CSR ranking data for all registered co-players is now automatically collected from the `skill_json` API payload and distributed to each player's DB. Previously required each player to sync their own account to obtain CSR history for shared matches.

- **Comeback badges fanout** — Remontada / Collapse / Contre-Remontada badges are now computed for registered co-players during the sync fanout, in parallel with PSA and CSR distribution.

### Added (continued)

- **Teammates — fixed player legend panel** — a floating panel (bottom-right, `position: fixed`) now shows each squad member's color throughout the entire squad section. It appears from the squad header onwards and stays visible while scrolling. Legends have been removed from all individual charts on the page (kills/deaths, per-minute stats, metrics, killing sprees, HS+PK, first events, weapon kills) since they are fully replaced by the panel. Switch strategy by changing `_PANEL_MODE` in `teammates_legend.py` (`"fixed"` / `"sidebar"` / `"hidden"`).

### Added (continued)

- **DB healthcheck** — a new module (`src/utils/healthcheck_db.py`) verifies the state of all DuckDB databases at every app startup and after deploys:
  - Checks presence of tables, v6 views (`v_gamertag_lookup`, `v_match_full`, `v_killer_victim_full`, `v_weapon_kills`), and critical columns per DB
  - Verifies that `metadata.duckdb` is attachable from `shared_matches`
  - Detects pending migrations
  - Auto-repairs missing or broken v6 views via `ensure_resolution_views()`
  - `--deep` mode adds referential integrity checks (orphan participants/medals, duplicates)
  - CLI: `python scripts/healthcheck_db.py [--verbose] [--deep] [--player GT] [--json]`
  - Integrated into `launcher.py` — runs automatically after migrations at boot, prints ✅/⚠️/❌ to console
  - Integrated into `deploy.sh` — post-deploy smoke test, results appended to `data/logs/healthcheck_deploy.log` (persisted across deploys via the Docker volume)

- **UI state persistence across sessions** — selected player and language are now persisted in the browser via a lightweight `localStorage` component (`levelup.prefs`). On next visit the app automatically restores the last active player without any server-side session.
  - Filter preferences (map/mode/outcome/context) moved from `.streamlit/filter_preferences/` to `data/players/{gamertag}/ui_prefs.json` — inside the Docker data volume, so they survive container rebuilds and image updates
  - Silent migration: existing `.streamlit/` prefs are copied to the new location on first load, then the legacy file is left in place as a fallback
  - `_resolve_db_path` extended with a third priority level (localStorage slug → `data/players/<slug>/stats.duckdb`) between deep-link and SPNKr auto-detect
  - New custom Streamlit component: `src/ui/components/browser_storage/` (`persist_browser_prefs`, `restore_browser_prefs`, `clear_browser_prefs`)

### Added (continued)

- **Reading aids toggle** — a new sidebar checkbox ("Aides à la lecture") lets users show or hide the ~45 contextual help banners scattered across every page. The setting is stored in `ui_prefs.json` (key `show_hints`) and defaults to on. `hints_visible()` is the project-wide predicate used in all page modules.
  - Several `st.expander` help blocks converted to `st.popover` for a lighter inline experience (legend/badge sections in `match_view_players`, `match_view_encounters`, `career_top_matches_render`, `career_encounters_render`, `teammates_impact`)
  - `restore_hints_from_prefs()` restores the persisted value from `ui_prefs.json` on restart

- **Career KPI cards redesigned** — the summary row above the career charts is now a compact 8-card row:
  - **Matches played**, **Total duration**, **Frags**, **Deaths**, **Assists**, **Accuracy**, **Time alive**, **Results**
  - Frags, Deaths, Assists: main value with an inline per-minute sub-value in small type
  - Color coding (green / gold / red) vs. all-time average (threshold ±8%)
  - Results card: segmented bar with W/L/T/DNF raw counts and color legend
  - `render_top_summary()` removed as redundant; `_build_kpi_cards()` extracted to respect 80L limit

- **Win/Loss page merged into Timeseries** — the standalone Win/Loss page has been absorbed into the Timeseries page as a new tab. The `win_loss` route has been removed from `page_router.py`. Timeseries tabs renamed: Résumé · Cartes & Modes · Progression · Avancé.

### Changed

- **Docker image** — `ffmpeg` is now installed in the image, enabling video thumbnail generation in containerized deployments without a manual post-install step.

## [6.3.0] - 2026-04-03

### Added

- **Map & mode names localized in the UI language** — all map names, playlists, game modes, and pairs now display in French or English across every page: sidebar filters, match tables, charts, and the win-rate histogram. Powered by a new `asset_translations` table in `metadata.duckdb` storing 9 674 localized names across 14 BCP-47 languages.
  - New schema: `asset_translations (asset_id, asset_type, lang, name, fetched_at, PK)` and `medal_translations (name_key, lang, name, description, PK)` in `metadata.duckdb`
  - `v_match_full` v6 i18n overhaul: four legacy table JOINs (`meta.maps`, `meta.playlists`, `meta.playlist_map_mode_pairs`, `meta.game_variants`) removed; replaced by 8 `LEFT JOIN meta.asset_translations` (en-US + fr-FR × 4 asset types). New columns: `map_name_fr`, `playlist_name_fr`, `pair_name_fr`, `game_variant_name_fr`
  - `resolve_asset_name()` / `resolve_medal_name()` use the pivot tables for deterministic per-language lookups
  - `MetadataResolver.resolve()` now accepts a `lang` parameter
  - Populate with: `python scripts/populate_asset_translations.py` (supports `--dry-run`, `--force`, `--types map playlist pair game_variant`)

- **Medal description tooltips** — hovering a medal in the Last Match grid or the Citations section shows its description. Fallback to medal name when description is unavailable.

- **Squad all-time records** (Teammates page) — per-player career-best records surfaced on the Escouade page with colored rectangle annotations and per-map breakdowns. Records are fetched from each player's full match history (not only shared sessions).
  - `compute_squad_records()` — pure analysis function returning best all-time value per metric per player
  - Colored per-player rectangle overlays + record-by-map charts
  - Integrated into `render_trio_charts` and `render_metric_bar_charts`

- **Top Killer badge** 🔫 — new badge on the Impact timeline for the first player on the team to reach 10 kills. Added to `_EVENT_TO_EMOJI`. Explicitly excluded from *Héros silencieux* and *Faux-frère* badge detection to prevent conflation. Badge legend added to the expander below the grid.

- **Butterfly histogram — Time to First Kill/Death** (Teammates page) — the first-kill / first-death distribution is now a mirrored butterfly histogram with 15-second bins, vertical bin separators, and tick labels at every boundary. The pre-game countdown is subtracted so the timer reflects actual in-game time; `NULL` preserved when no kill/death occurred.

- **`playable_duration_seconds` + `real_start_time`** in `match_registry` (v6.3 migration) — `playable_duration_seconds` is the match length minus the pre-game countdown; `real_start_time` is the absolute UTC start of gameplay. Backfill: `python scripts/backfill_data.py --playable-duration`.

- **PSA fanout for teammates** — Personal Score Awards earned by squad members are now distributed to all relevant player DBs during post-sync.

- **Win rate histogram enriched** — bar tooltip now shows total match count per map; the map column uses the translated `map_ui` name.

- **Settings page V2** — reorganized into fixed sections (General, Sync, Performance, Display) with a simplified internal function signature. No behavioral changes.

- **VPS Ionos deployment package** — `packaging/nginx/` configuration files, `deploy.sh`, step-by-step guide (`docs/DEPLOY_GUIDE_ETAPES.md`), and Ionos-specific VPS guide (`docs/DEPLOY_VPS_IONOS.md`).

- **Scoreboard — medal & citation grid** — medals and citations in the Last Match scoreboard now display in a centered 4-column grid instead of a flat list, for a cleaner at-a-glance overview.

- **Scoreboard — weapons grid** — weapons are displayed in a centered 2-column grid with corrected 54×18 px thumbnail ratio.

- **Explorer — partial Match ID search** — new text input lets you type 3+ characters of a match ID to filter results; a live counter shows the number of matches found, with clear feedback when no result is found.

- **Sidebar — compact language selector** — the language switcher now uses flag emojis in a compact inline format; the app version is always visible below the logo.

- **Sidebar — inline sync indicator** — the sync status indicator is displayed inline with the player heading, without a match counter.

- **Last Match — performance score placement** — the player's performance score is now shown directly to the left of the LUSR/CSR rating for easier comparison.

- **Kill cadence histogram** (Combat tab, match timeline) — bicolor histogram showing kills-per-segment for your team (blue) vs enemies (vermillion) at 15/30/60s granularity. Two moving-average traces overlay the bars (one per team). Default granularity changed from 30s to 15s.

- **Match intensity heatmap** (Progression / Timeseries tab) — heatmap showing kill intensity by match × game phase (early/mid/late). Colorscale Plasma for high contrast.

- **Squad cadence chart** (Teammates page) — grouped-bar chart synchronizing each squad member's kill tempo across a shared match, with per-player color mapping.

- **Media library — periodic auto-indexing** — the media indexer now runs automatically every N hours (configurable via `media_indexing_interval_hours`, default 4 h; 0 = single-run only) and triggers a one-shot re-index after each successful sync (`media_reindex_after_sync` setting).

### Changed

- **`shared_matches.duckdb` → `shared_matches_v2.duckdb`** — the shared match database file has been renamed. `get_shared_matches_path()` helper introduced; all hardcoded paths updated project-wide; `compute_sessions.py` updated.

- **Radar squad** — complementarity axis thresholds recalibrated to p90 (was p80) for better per-mode distribution; all-time view removed, radar filtered by session only.

- **LUSR incremental seed** — seed cascade bug corrected: `seed_ratings` was being mutated before `existing_states` read it in incremental mode.

- **Sidebar i18n** — `_filters_cascade()` uses `playlist_name_fr` / `map_name_fr` when the UI language is French.

- **`_try_attach_meta_for_views()`** — now checks for `meta.asset_translations` (exists in v6) instead of `meta.maps` (removed in v6).

- **Last Match KPI row redesigned** — map and mode fused into a single card; date format restored; rendered via `render_compact_html_cards`; dominance legend added. MMR, Frags, and Deaths cards enriched with the opponent team's score and a colored gap indicator. `os_card` height unified; impact badges enlarged by +30 %; all KPI borders applied on all 4 sides.

- **i18n — `add_i18n_display_columns()`** — `map_ui`, `mode_ui`, and `playlist_ui` columns now injected at DataFrame load time, propagated into `session_compare` and timeseries pages; missing `match_view` translation keys added (medals, scoreboard detail).

- **Viz (Teammates) — Phase 7 ChartData** — the 5 squad chart functions migrated to the `ChartData` pattern for consistent rendering and reduced boilerplate.

- **Internal refactoring (V1 Phases 1-4 + V2 Axe C)** — `is_uuid_like` unified project-wide; `normalize_mode_label` decoupled; dead code removed; `normalize_mode` / `map_label_fn` callbacks eliminated from 49 call sites.

- **Viz refactoring — Axe G** — Plotly `title=` parameter removed from ~55 viz function signatures across 25 files; chart titles now rendered via `st.subheader()`. `margin_top` reduced from 30→10 in `config.py`. Eliminates Plotly deprecation warnings at runtime.

- **Viz refactoring — Axe H** — `PlotOptions` adopted in 10 viz functions (formerly `lang` + `height` positional args); 4 stale `# noqa: PLR0913` annotations removed. Three silent `title=` bugs fixed in `win_loss.py`, `match_view_players_nemesis.py`, `session_compare.py`.

- **UI refactoring — Plan V3 (axes K/I/L)** — session_state keys migrated to typed `SK` constants in 4 modules; `render_chart_or_info` adopted in 7 pages/components replacing ad-hoc `safe_chart_render` wrapping; 8 C901 complexity violations resolved via sub-function extraction (`match_view_players`, `match_view_players_nemesis`, `match_view_charts`, and others).

- **Sessions — schema fix + performance** — `mv_session_stats.session_id` corrected to `VARCHAR` (was silently stored as `INTEGER`); session row upsert migrated to bulk `conn.register()` (one INSERT instead of N round-trips); `_add_friends_columns` extracted as a vectorized Polars helper; `_refresh_session_stats` now incremental (recalculates only the 3 most recent sessions; full rebuild only when `new_ids=None`).

### Fixed

- `v_match_full` was silently created without i18n — `map_name_fr` was always `NULL` in production because `_try_attach_meta_for_views()` fell back to the no-metadata code path after failing to find `meta.maps` (removed in v6).
- `map_name_fr` / `playlist_name_fr` / `pair_name_fr` propagated in all Polars data paths via `COLUMNS_COMMON`; mismatch between sidebar filter values and DataFrame columns corrected.
- Map/mode names now display in French in: sidebar, bullet + perf charts, heatmaps, match history, Escouade charts, and Records page.
- Timeseries: match countdown subtracted from first-kill and first-death timestamps in `load_first_event_times()`; `NULL` preserved after subtraction.
- Apostrophes escaped in `title=` attributes of medal / citation tooltips (prevented broken HTML).
- `_build_map_id_index` reads `asset_translations` instead of the removed `maps` table.
- Map thumbnail lookup via `map_id` (asset_id) independent of displayed language.
- Squad radar: `shared_match_ids` intersection no longer collapses when a squad member has no matches.
- Squad radar: `compute_participation_profile` called with `ProfileOptions` (fixes `TypeError`).
- Records page: ghost hatched bars removed; `offsetgroup` corrected on bar data layers.
- Records overlay: correctly colored line, exact width, `duration_seconds` fallback.
- `playlist_name_fr` falls back to the EN name in `v_match_full` when FR translation is absent.
- Performance page: team score chart shows bonus or base score according to context.
- Squad stats-per-minute visible for all squad members (not only the focal player).
- Weapon aliases `Mutilator` / `Mutilateur` added to `_scoreboard_asset_urls`.
- `top_killer` added to `_EVENT_TO_EMOJI` (missing entry caused emoji display fallback).

- Last Match: font and background style of KPI cards harmonized across all card types.
- Scoreboard: row hover background removed for a cleaner scoreboard; citation descriptions now displayed inside the tooltip.
- Scoreboard: citations expandable filter correctly aligned with the Citations tab.
- Discord notifications: now use `v_match_full` + `COALESCE(playlist_name_fr, ...)` / `map_name_fr` so correct localized names appear in alerts.
- Citations: `spartan_carnage` score type corrected from `stat` → `medal` (now correctly sums killing-spree medals).
- Hero page: stale adornment cache cleared; hero backdrop no longer overflows onto KPI cards.
- i18n: French agreement corrected — label reads "Recherche par ID de Match"; `mode_ui` removed from `add_i18n_display_columns` to avoid unnormalized `pair_name_fr` values leaking into filters.

- Squad records invisible on Teammates charts — three distinct bugs fixed: `_resolve_record` returned `None` instead of falling back to the global record when `per_map_records` was empty (caused all record shapes to be skipped by Plotly); `map_ui` column was absent from the `d_self` pipeline in `trio_helpers`; import of `xuid` in `match_view_players_nemesis` pointed to wrong module.

- Date filter calendar: lower and upper bounds now span full calendar years, allowing free backward/forward navigation without hitting artificial day-level boundaries.
- Teammates legend panel: visibility now conditioned to the squad section only — panel starts as `display:none`, appears when the `#llp-squad-start` sentinel enters the viewport, and hides again when the Impact section sentinel (`#llp-impact-end`) reaches the top of the screen.
- Native Streamlit chrome hidden — header, toolbar, menu, and decoration bars suppressed via `.streamlit/config.toml` and CSS overrides.
- Explorer deep links: `open_match_button` now uses `session_state` instead of `query_params` to avoid triggering a DB switch on navigation; `_scroll_into_view` scrolls the matched row into view via a same-origin JS `scrollIntoView` call; gamertag deep links also benefit from the auto-scroll.
- KDA/efficiency ratio: value read directly from the API's `mean(ratio)` field instead of being recomputed as `(K + A/3) / D`, fixing systematic divergence for players with many assists.
- Media watcher: process-level guard (`_PERIODIC_LOCK` / `_PERIODIC_STARTED`) moved before the Linux/Windows branching to prevent duplicate `watchdog.Observer` instances on Streamlit rerun; active mode (inotify vs. polling) now logged on startup.
- Sync migrations: DB marked as migrated only after `ensure_resolution_views()` succeeds (success-based guard); bare `duckdb.connect()` calls in `_engine_connections.py` and `launcher.py` replaced by context managers.
- Healthcheck: `'repaired'` status treated as warning-level (was silently ignored); `recompute_status()` added to recalculate the overall result after in-place mutation of individual checks; `deploy.sh` updated to match.
- Migration runner: `metadata` DB processed before `shared` so the v6 i18n views can attach `metadata.duckdb` at creation time; a `logger.warning()` is now emitted when views fall back to NULL-column mode (degraded path made visible).

### Tests

- `test(ui_persistence)`: 9 new tests for `hints_visible()` / `restore_hints_from_prefs()`; 5 930 tests pass total
- `test(remediation)`: non-regression tests for P0.2 (`browser_storage` dead code removal), P0.3 (localStorage comment fixes), P1.2 (4 extra test cases)

- `test(i18n)`: `resolve_map_display_names()` coverage + `map_ui` / `mode_ui` column assertions
- `test(radar)`: `f1_vide` edge case + `shared_match_ids` collapse regression
- Test suite updated for Settings V2 signature, i18n propagation, medal/playlist refactoring
- Size baseline updated (`scripts/size_baseline.txt`)
- Missing coverage for Phases 1-4 refactor added; missing `map_ui` fixtures and orphan tests after Phase 4 corrected
- `test_teammates_helpers` adapted to use the new public `normalize_mode_label`
- `test(cadence)`: 17 unit tests for cadence histogram (97% coverage); `my_kills`/`enemy_kills` field variants; 4-trace output validation (bars × 2 + MA × 2)
- `test(sessions)`: `_add_friends_columns`, `_upsert_session_rows` bulk path, `_refresh_session_stats` incremental, PME/mv_varchar schema migrations

---

## [6.2.1] - 2026-03-29

### Added

- **Badges "Héros silencieux" & "Faux-frère"** (`src/analysis/impact_analysis.py`) — two narrative impact badges detected from `match_participants` + `medals_earned`:
  - *Héros silencieux*: top assists but not top kills on the team (formula B: assists ≥ threshold × medal boost)
  - *Faux-frère*: high kills on a losing team where the rest of the squad underperformed
  - Single-match and multi-match variants; both surface on the Impact timeline and Teammates pages
  - Legend exposed in an expander below the badge grid
- **Impact ranking table** — HTML table (`os-impact-table` CSS class) replaces the previous heatmap; shows ranked impact score per player per match with color-coded rows
- **Combined Headshots + Perfect Kills chart** (teammates page) — `plot_headshots_perfect_kills()` renders a single grouped-bar chart per teammate instead of two separate charts
- **Top Matches — BTB exclusion** — `career_top_exclude_btb` setting in `AppSettings`; when enabled, Big Team Battle matches are filtered out of the career top-matches list for fairer Arena/BTB comparison
- **`--btb-only` / `--arena-only`** backfill options in `scripts/backfill_data.py` — targeted repair of corrupted CTF/TC/KOTH/Assault team scores for BTB or 4v4 matches respectively
- **`monitor_uptime.sh`** — shell bash equivalent of `monitor_uptime.py` for environments without Python

### Changed

- **KDA → Efficiency rename** — all local aggregate variables named `kda` in `src/analysis/` renamed to `efficiency`; public API unchanged, only internal naming
- **Impact scoring** — *Héros silencieux* weight raised to +1.5; missing constants (`SILENT_HERO_MEDAL_BOOST`, `FALSE_BROTHER_LOSS_PENALTY`) centralized
- **Impact page** — heatmap replaced by the HTML ranking table; layout reorganized with impact badges first, teammates section last
- **Teammates page** — medals section moved to last position; individual Headshots and Perfect Kills bar charts replaced by the combined chart
- **Mode label normalization (phase 1 + 2)** — `resolve_display_mode()` added as a unified resolver; `translate_pair_name()` delegates to it; `mode_pair_overrides` expanded with 29 FR/EN overrides; sidebar filter and match tables use normalized labels
- **Top matches score normalization** — score delta divided by the match max for Arena/BTB equity; sorted by `performance_score` (not raw `score_diff`)
- **`waypoint_player` propagated** in top-match Explorer links so deep links open the correct player profile
- **Docker** — `.env.local` mount is now mandatory (removed `required: false`)

### Fixed

- **Corrupt team scores** — `team_score` set to `NULL` when contaminated by `ps_score` (CASTLE WARS, Sentry Defense, and all objective modes); `backfill_fix_score_inversions` extended to Slayer, KOTH, and Assault
- **Score inversions** — Blue/Red team score swap corrected for Slayer + KOTH/Assault; comeback threshold made proportional to match duration
- **Dominance flag** — `WHERE dominance_flag IS NULL` corrected to `WHERE dominance_flag NOT IN (1, 2)` so rows with default value `0` are no longer skipped during backfill
- **Comeback badge order** — `CONTRE_REMONTADA` now evaluated before `REMONTADA`; the previous code path was dead
- **Comeback threshold** — symmetric formula via `_resolve_threshold()`; avoids asymmetric detection between winning and losing teams
- **Navigation deep link** — player DB correctly restored when navigating directly to a match via `gamertag + match_id` URL params
- **`run.sh`** — spurious `nul` file created by Git Bash on Windows cleaned up at startup
- Impact badge display: emoji 🗡️ applied consistently for Faux-frère; "assists" label corrected to French in the badge tooltip

### Tests

- `identify_silent_hero_multi` + `identify_false_brother_multi`: 16 new tests
- `infer_mode_category` + inverted sidebar format: covered
- Top-matches: cases E/F/G — BTB filter, NULL score exclusion, badge priority sort
- `test(analysis)`: logging + cumulative efficiency coverage (v6.2.1 rename)
- **Total: previous suite + ~25 new tests, 0 failures**

---

## [6.2.0] - 2026-03-28

### Added

- **`src/analysis/comeback_analysis.py`** — pure analysis module for comeback badge detection from highlight kill-events (`event_type='kill'`, `time_ms`). Exposes `build_score_snapshot()` and `detect_comeback_badge()`. No DB access.
- **`src/data/comeback_backfill.py`** — service layer that loads events/participants from `shared_matches.duckdb`, calls `comeback_analysis`, and writes the result into `player_match_enrichment.dominance_flag`. Pattern mirrors `dominance_backfill.py`.
- **`DominanceFlag.REMONTADA = 3`**, **`DominanceFlag.DEBANDADE = 4`**, **`DominanceFlag.CONTRE_REMONTADA = 5`** — new enum values in `src/analysis/_medal_verdicts.py`. Stored in the existing `dominance_flag` TINYINT column (no migration required). Exclusive with DOMINATION/HUMILIATION by design.
- **Comeback badge threshold constants** in `src/analysis/_medal_verdicts.py`: `COMEBACK_DEFICIT_THRESHOLD`, `COMEBACK_COUNTER_GAP`, `COMEBACK_EARLY_CUTOFF`, `COMEBACK_COLLAPSE_CUTOFF`. Centralized for easy tuning.
- **`SyncScope.comeback_badges`** + **`SyncScope.force_comeback_badges`** — new fields; `comeback_badges` added to `_ALL_DATA_FIELDS` so `--all-data` activates it.
- **`--comeback-badges` / `--force-comeback-badges`** CLI arguments in `scripts/backfill/cli.py`.
- **Unified squad view** (`src/ui/pages/_teammates_trio.py`) — `f2_xuid` is now optional; `render_trio_view` handles squads of 2, 3, or 4 players. The 1-vs-1 single-teammate view (`render_single_teammate_view`) has been deleted entirely.
- **Combined Kills ↑ / Deaths ↓ chart** (`src/visualization/trio.py`) — `plot_trio_kills_deaths()` renders a mirrored bar+line chart per squad member using `barmode="group"` and symmetric Y-axis ticks via `build_symmetric_abs_ticks()`. Replaces separate kills and deaths charts.

### Changed

- `render_trio_view` now supports 1 friend (duo) without a code path change — `f2_xuid` is `None` when only one friend is selected.
- `_merge_trio_dataframes` returns a two-player join when `f2_df` is absent; downstream code detects the schema (`has_f2_cols`) instead of checking the DataFrame reference.
- `render_trio_synergy_radar`, `_render_per_minute_stats`, `_render_trio_performance_charts`, `_render_trio_medals` all accept `f2_name/f2_df = None`.
- `_TRIO_METRIC_SPECS` no longer includes kills/deaths entries (replaced by combined chart).
- **Game mode label normalization (phase 1+2)** — display names now go through a unified resolver (`resolve_display_mode`), `translate_pair_name` delegates to this resolver, and `mode_pair_overrides` was expanded with 29 FR/EN overrides to keep mode naming consistent across UI filters, tables, and charts.
- Size baseline updated after `render_trio_view` growth (added f2-optional branches).

### Removed

- `render_single_teammate_view()`, `_render_single_teammate_details()`, `_render_single_teammate_weapon_and_map()` from `src/ui/pages/teammates_views.py`.
- `render_comparison_charts()` (dead code) from `src/ui/pages/teammates_charts.py`.
- `render_single_teammate_view` import and routing branch in `src/ui/pages/teammates.py`.
- Test class `TestRenderSingleTeammateView` from `tests/ui/test_teammates_views_page.py`.
- Test class `TestRenderSingleMapSection` from `tests/ui/test_teammates_map_charts.py`.
- `test_render_comparison_charts_exists` from `tests/test_phase6_refactoring.py`.

### Tests

- **5 178 tests total, 0 failures** (4 skipped)

---

## [6.1.0] - 2026-03-21

### Performance

- **Sync 7-axis optimization** — full rework of the sync pipeline throughput:
  - **Axe 1 — Partial parallel post-sync** — citation backfill runs in a background thread while player DB writes are serialized; eliminates citation/write contention
  - **Axe 2 — shared_matches R/O direct** — shared DB opened read-only without ATTACH on the player connection; removes cross-DB locking; total sync time reduced ~30–40 %
  - **Axe 3 — parallel_fetch pipelining** — match history fetch and individual match detail requests overlapped via asyncio semaphore (`fetch_slots` tuned to 15)
  - **Axe 4 — Citations bulk SQL** — citation computation collapsed from N individual queries to 6 bulk SQL statements + `executemany`; sub-second for 50-match batches
  - **Axe 5 — CPU-bound transforms via `run_in_executor`** — match parsing offloaded from the event loop; no longer blocks async I/O
  - **Axe 6 — LUSR batch UPSERT vectorized** — `executemany` batch replaces individual per-match inserts; ~10× faster for large LUSR backlogs
  - **Axe 7 — Adaptive `batch_commit_size`** — commit interval auto-tuned to `max_matches / 10` (floor 20, cap 100) to reduce WAL pressure on large syncs
- **Timing logs** — `post_sync` now logs elapsed time and per-task counts (perf/sessions/citations) at INFO level

### Fixed

- **`refresh_materialized_views` Binder Error** — `GROUP BY mode_category` (alias) replaced by `GROUP BY 1`; DuckDB 1.4.4 couldn't resolve the alias when the CASE expression references a joined column (`mr.pair_name`)
- **shared_matches handle conflict in post-sync** — `batch_compute_performance_scores` now falls back to the player connection (`shared.*` prefix) when `shared_conn` is unavailable due to a file handle conflict; eliminates the "0 performance scores batch" warning; logic split into `_load_matches_for_perf()` + `_compute_perf_updates()` helpers (≤ 80 L each)
- **Career rank name stored incorrectly** — `parse_career_rank()` now reads `rank_name` and `rank_tier` from `metadata.duckdb` (via `career_ranks`) instead of the approximate formula; fixes wrong display (e.g. "Silver 3 (VI)" instead of "Lance Corporal Diamond 1") in logs and `career_progression` table

### Tests

- 6 new tests covering timing log format and post-sync parallel execution (`tests/perf/test_post_sync_parallel.py`, `tests/perf/test_dual_semaphore.py`)
- **4 799 tests total, 0 failures**

---

## [6.0.0] - 2026-03-15

> ⚠️ **Weapon extraction still in beta** — attribution accuracy not guaranteed in all cases (estimated coverage 70–100 % depending on matches); weapon catalog in progress.

### Added

- **ID resolution layer** — three SQL views in `shared_matches.duckdb` replacing all ad-hoc 5-source gamertag cascades:
  - `v_gamertag_lookup` — FULL OUTER JOIN `xuid_aliases` + `match_participants` with deduplication and priority
  - `v_match_full` — `match_registry` enriched with i18n metadata (maps, playlists, game variants)
  - `v_killer_victim_full` — killer/victim pairs with resolved gamertags
  - `ensure_metadata_attached(conn)` helper added to `src/utils/db.py`

- **`weapon_labels` table** in `metadata.duckdb` (`src/data/migration/steps/add_weapon_labels.py`)
  - Schema: `weapon_labels(weapon_id UBIGINT PK, name_en VARCHAR, name_fr VARCHAR)`
  - DB-first resolution: `_resolve_weapon_from_db()` with `@lru_cache` + Python dict fallback
  - Automatic migration `add_weapon_labels` (`target_db="metadata"`) registered in the migration system
  - `src/ui/i18n/weapons.py` cleaned up: `get_all_weapon_ids`, `get_weapon_ids_by_faction`, `translate_weapon_name` removed

- **`src/auth/` package** — new auth layer replacing all manual Azure/env configuration:
  - `LEVELUP_CLIENT_ID` hardcoded — no Azure portal setup required for end users
  - `_msal.py`: `SerializableTokenCache` persisted in DuckDB (`sync_meta`) via MSAL
  - `provider.py`: single entry point — process cache (4 h TTL), MSAL silent refresh, `AuthRequiredError`, `start/complete_device_flow`
  - `_halo_exchange.py`: stateless `access_token → (spartan, clearance)` exchange via spnkr.auth

- **Launcher — SSO auto-detection** (`launcher.py`)
  - Gamertag automatically resolved from Microsoft login via Halo API (no manual entry required)
  - New first-launch flow: Device Code → DuckDB MSAL → sync → Streamlit (zero manual configuration)
  - Recovery menu simplified to Device Code Flow only

- **`resolve_medal_name` helper** (`src/analysis/`) — medal name resolution from `metadata.duckdb`, no hardcoded dicts

- **Last Match — previous/next navigation** — `◀ Previous` / `Next ▶` buttons to navigate between all filtered matches without reloading data

- **`populate_metadata_from_discovery.py` rewritten** for v5.1+
  - Reads `match_registry` from `shared_matches.duckdb` (replaces deprecated `match_stats`)
  - Extended DDL with i18n columns (`name_en`, `name_fr`, `mode_name`, `playlist_canonical_*`)
  - Logic extracted into `scripts/_metadata_db.py` (DDL + i18n enrichment)

- **`WeaponKillsMixin.load_grenade_melee_kills(xuid, match_ids)`** — new repo method querying
  `shared.match_participants` for grenade/melee totals. Replaces all direct `_get_connection()`
  calls in UI code (`_timeseries_weapons.py`, `match_view_weapon_kills.py`, `teammates_weapons.py`).

- **Custom medal: Avenger** — detects revenge kills (you kill the opponent who last killed you) via `killer_victim_pairs`
  - Custom ID `9 000 000 001` (beyond official Halo medal range)
  - Global backfill via correlated subquery on `killer_victim_pairs`: for each kill, checks if the victim is the killer from the player's previous death
  - CLI: `python scripts/backfill_data.py --avenger` (or `--force-avenger` for full recompute)
  - Names (`medals_fr/en.json`) and descriptions (`medals_descriptions_fr/en.json`) in static JSON files
  - `resolve_medal_description()` enhanced with JSON fallback when `metadata.duckdb` has no `medals` table
  - 18 tests (12 backfill + 6 description)

- **Top Gun label** 🔫 — badge on the Impact timeline for the first player on your team to reach 10 kills in a match
  - Constant `TOP_GUN_KILL_THRESHOLD = 10`; `_find_top_gun_event()` scans `highlight_events` chronologically
  - Integrated into the existing impact events pipeline (no UI caller changes needed)
  - Bilingual labels: "As de la gâchette" (FR) / "Top Gun" (EN)

### Changed

- **Gamertag resolver** (`src/data/sync/_gamertag_resolver.py`) — 5-source cascade replaced by a single `v_gamertag_lookup` JOIN; `load_match_player_gamertags()` reduced from 4 sequential queries to 1
- **`match_registry` consumers** migrated to `v_match_full` (asset loader, career encounters, etc.)
- **`killer_victim_repo`** and `career_encounters_data` migrate to `v_killer_victim_full`
- **i18n DuckDB migration** — `modes_fr/en.json` migrated to `metadata.duckdb`; playlist and game_variant JSON dicts removed from source code
- **`get_tokens_from_env()`** (sync) — deprecated wrapper delegating to `src.auth`; internal callers updated
- **Weapon parser — global correlation** — fire_event match rate corrected from 15 % to 95 % after fixing `b2_dispatch` routing; compact COMPLETE logs with sentinel / no_weapon distinction and `b2_dispatch` drop rate exposed
- **Backfill `--weapons --all`** — match_ids deduplicated across all players so each film is downloaded only once
- **`v_weapon_kills` view enforced app-wide** — all read queries now use `shared.v_weapon_kills`
  (exposes `effective_weapon_id = COALESCE(reconciled_as, weapon_id)`) instead of the raw
  `weapon_kills` table. Affected: `match_view_weapon_kills.py`, `citations/_data_loader.py`,
  `_roster_loader.py` (scoreboard top-weapon subquery).
- **`load_weapon_kills_for_player` replaces `load_weapon_kills_for_match`** in
  `match_view_weapon_kills.py` — SQL-level filter by `xuid` instead of Python post-filter.
- **`v_gamertag_lookup` enforced app-wide** — all remaining `LEFT JOIN xuid_aliases` patterns
  replaced; guards `_has_shared_view` / `_has_shared_table` removed (view guaranteed present
  in v6). Affected: `_encounter_loader.py`, `_career_encounters_repo.py`, `_roster_loader.py`,
  `_events_repo.py`, `_discord_queries.py`.
- **`load_match_roster()` simplified** — two redundant Python gamertag enrichment passes
  (inline `xuid_aliases` + `v_gamertag_lookup` queries with dead guards) removed; enrichment
  delegated exclusively to `resolve_gamertags_batch()`. ~45 lines removed.

### Removed

- **`highlight_events.gamertag` column** — migration `drop_highlight_events_gamertag`; gamertag resolved via `v_gamertag_lookup` instead
- **`resolve_xuid_from_input` wrapper** — dead code removed
- **`get_outcome_name_fr`** and `_refdata_outcomes` — replaced by metadata.duckdb lookup
- **14 Azure/OAuth functions** in `launcher.py` (−652 lines net): Azure wizard, `has_client_id`, `config-az`/`paste-id` recovery options, environment variable `SPNKR_AZURE_CLIENT_ID` no longer required
- **`_has_gamertag_column()`** helper in `_weapon_kills_repo.py` — dead code since `drop_highlight_events_gamertag`
- **Dead guards** `_has_shared_view("v_gamertag_lookup")` in `teammates_impact.py` and `_events_repo.py` — `else` branches returning `NULL AS gamertag` removed
- **`_append_grenade_melee()`** helper in `teammates_weapons.py` — replaced by `load_grenade_melee_kills()`

### Tests

- `tests/test_resolution_views.py` — 11 tests: view priority, alias/participant fallback, NULL filter, deduplication, EN columns always populated, FR columns NULL without metadata, idempotence, gamertag resolution for killer/victim
- `tests/test_global_correlation.py` — 19 tests: **100 % coverage** on `_global_correlation.py` (38/38 stmts, 12/12 branches)
- `_parser_logging.py` — **100 % coverage** (57/57 stmts, 10/10 branches)
- **4 719 tests total, 0 failures**

---

## [5.7.0] - 2026-03-13

### Added

- **Traductions FR des rangs Halo** (`src/ui/i18n/ranks.py`)
  - 17 rangs de carrière (Recruit→Recrue, General→Général, Hero→Héros…) + 6 tiers CSR (Silver→Argent, Gold→Or…)
  - Helper `translate_rank()` avec fallback sur le nom anglais original
  - Intégré dans le script de migration metadata (`migrate_metadata_to_duckdb.py`)

- **Launchers bilingues FR/EN** (`LevelUp.sh`, `LevelUp.bat`)
  - Détection automatique de la langue système (POSIX `LC_ALL`/`LANG`, Windows Registry `LocaleName`)
  - ~30 messages localisés dans chaque launcher (premier lancement, erreurs, winget, etc.)

### Changed

- **Pandas→Polars** : suppression de 7 appels `.to_pandas()` dans les modules UI/viz
  - `participation_charts.py` (pie, bars, stacked) : Polars natif bout en bout
  - `participation_charts_extra.py` (sunburst) : `.to_pandas()` conservé uniquement à la frontière `px.sunburst`
  - `objective_analysis.py` (3 tables assist/awards) : `st.dataframe` Polars natif
  - `duckdb_analytics.py` (KDA trend) : `st.line_chart` avec `x=`/`y=` Polars natif

- **CSS-only map thumbnails** : remplacement du script JS sandboxé (non fonctionnel) par un système hover CSS pur
  - Suppression de `_MAP_TOOLTIP_SCRIPT` dans `styles.py` (38 lignes JS)
  - Classes `.map-hover` + `.map-popup` dans `static/styles.css`
  - `match_table_html.py` et `win_loss_table_style.py` mis à jour
  - `_build_map_url_index()` amélioré : `lru_cache(maxsize=None)`, normalisation Unicode

### Removed

- Guard `was_pandas` dans `_performance_relative.py` : `compute_performance_series()` accepte désormais uniquement `pl.DataFrame`

### Tests

- `TestHighlightEventsSequenceIdempotent` ajouté dans `test_migrations.py` (couverture A.4)
- 45/45 tests migrations passants

## [5.6.0-beta] - 2026-03-10

> ⚠️ **Beta** — weapon attribution accuracy not yet guaranteed in all cases (estimated coverage 70–100 % depending on matches); weapon catalog in progress.

### Added

- **Weapon extraction from SPNKr films** (`src/analysis/weapon_parser.py`, `src/data/services/weapon_extraction_service.py`)
  - Parses `REPLICATION_DATA` chunks from match films to identify the weapon used for each POV kill (player_index=1, universal invariant)
  - kill→last fire event correlation within a 2 000 ms window; melee/grenade/vehicle kills detected via medals (`MELEE_API_ID=1`, `GRENADE_API_ID=0`)
  - POV coverage: ~87.5 % of kills
  - Hexagonal architecture: `weapon_parser.py` (pure domain, zero IO), extended `HaloAPIPort`, `WeaponExtractionService` (orchestration), enriched `WeaponKillsMixin` (upsert, backfill bit, queries)
  - Table `weapon_kills (match_id, xuid, weapon_id, kills)` in `shared_matches.duckdb` (PRIMARY KEY `match_id, xuid, weapon_id`) + index `idx_wk_match_xuid`
  - Migration `add_weapon_kills` (`target_db="shared"`) registered in the automatic migrations system
  - Local cache of downloaded chunks in `data/investigation/chunks/<match_id>/`

- **Sync integration** (`src/data/sync/_engine_weapon_kills.py`)
  - Automatic weapon extraction on new matches via `WeaponKillsEngineMixin`
  - Controlled by `SyncOptions.with_weapons`; configurable via `spnkr_refresh_backfill_weapons` in `app_settings.json` and the Settings page checkbox

- **Backfill weapon_kills** (`scripts/backfill_data.py --weapons`)
  - `--weapons [--force-weapons] [--gamertag <GT>]` via the unified backfill CLI
  - Bit `MatchBits.WEAPON_KILLS` (1 << 21) set on `match_registry.backfill_completed` after processing

- **Weapon kills section in Match View** (`src/ui/pages/match_view_weapon_kills.py`)
  - Summary tab: kills-by-weapon table for the POV player

- **Teammates Weapons tab** (`src/ui/pages/teammates_weapons.py`)
  - Per-weapon kill breakdown for all teammates on shared matches

- **MSAL Device Code Flow** (`src/utils/msal_device_flow.py`, `src/ui/xbox_oauth_ui.py`)
  - Replaces the OAuth redirect flow: user enters a short code on xbox.com/activate (no redirect URI or client secret required)
  - Pure MSAL wrapper: `initiate_device_flow()`, `acquire_token_blocking()`, `DeviceCodeResult`, `DeviceFlowError`
  - Streamlit UI component: start / polling / reset (integrated in Setup Wizard step 2 and Settings)
  - `setup_wizard_xbox.py` extracted from `setup_wizard.py` to stay within the 500-line module limit
  - `--device-code` flag added to `scripts/spnkr_get_refresh_token.py` for CLI token acquisition
  - `msal>=1.28.0` added as optional dependency
  - Azure configuration simplified: only `client_id` required (no `client_secret`, no `redirect_uri`)

- **Friends Impact matrix** (`src/visualization/friends_impact_heatmap.py`)
  - Vertical separators (Plotly shapes) between each match column for improved readability
  - Renamed from "Impact Heatmap" to "Impact Matrix" (FR i18n update)

- **Documentation** (`docs/CONFIGURATION.md`)
  - Azure guide simplified for Device Code Flow — `client_secret` and `redirect_uri` steps removed

### Fixed

- **Discord notifier** (`src/utils/discord_notifier.py`) — Lightweight embed restored when all players are idle (was accidentally suppressed in a previous commit)

### Tests

- **51 unit tests** (`tests/test_weapon_parser.py`, `tests/test_weapon_service.py`): constants, `find_frame_positions`, `build_frame_estimator`, `correlate_kills_to_weapons`, `count_kills_by_api_weapon`, `WeaponExtractionService` mocks (no kills, no film, dry-run, upsert, caching, errors), `WeaponKillsMixin` repo (upsert/conflict, bit marking, missing matches, gamertag lookup)
- **28 tests added/rewritten** for Device Code Flow (`tests/test_msal_device_flow.py`, `tests/test_auth.py`, `tests/test_xbox_oauth.py`, `tests/test_setup_wizard_logic.py`, `tests/test_setup_wizard_page.py`): `authorization_pending`, `slow_down`, DC Flow no-secret pattern, `get_spartan_tokens`, `resolve_player_identity`, `complete_device_code_flow`
- **4 041 tests total, 0 failures**

### Removed

- **Xbox OAuth redirect flow** — `build_xbox_auth_url()`, `generate_oauth_state()`, `exchange_code_for_refresh_token()`, `run_xbox_oauth_callback()`, `_handle_xbox_oauth_callback()` removed; replaced by Device Code Flow
- **`client_secret` / `redirect_uri`** — No longer required for token acquisition; `SPNKR_AZURE_CLIENT_SECRET` and `SPNKR_AZURE_REDIRECT_URI` environment variables are deprecated
- **`scripts/backfill/backfill_weapon_kills.py`** — Standalone backfill script removed (violated CLAUDE.md: all backfill must go through `scripts/backfill_data.py`)

---
## [5.5.0] - 2026-03-07

### Added

- **Session Comparison page revamped** (`src/ui/pages/session_compare.py` and related modules)
  - Outcomes distribution: W/L/T/DNF donut charts per session with win-rate in center
  - Match highlights: best/worst match per session (F/D ratio, mode name)
  - F/D + accuracy progression: K/D curve renamed F/D (FR), accuracy on secondary Y-axis (dashed), avg lifespan in hover
  - Modes breakdown: grouped horizontal bar chart of modes played per session
  - Map stats table: wins/losses per map for both sessions
  - Cumulative net score: per-match performance score coloring (green ≥70 / orange ≥45 / red <45) + LUSR or CSR overlay on secondary Y-axis (auto-detected from `match_skill_rank`)
  - Participation profile: replaced opaque stacked radar with grouped horizontal bars; thresholds scaled by number of matches

- **Setup Wizard — Guided initial configuration** (`src/ui/pages/setup_wizard.py` + `setup_wizard_logic.py`)
  - Two flows: **Xbox Express** (recommended, 2 steps) and **Azure manual** (advanced, 3 steps)
  - Custom CSS cards with icons, animated progress bar, numbered steps
  - Logic separated from UI (`SetupStatus`, `validate_azure_credentials()`, `validate_gamertag()`, `create_player_profile()`, `save_azure_credentials()`)
  - Guard in `main()`: the wizard displays automatically when credentials or player are missing
  - FR/EN i18n (~49 keys) in `src/ui/i18n/setup.py`

- **Xbox OAuth — One-click Xbox login** (`src/ui/xbox_oauth.py` + `xbox_oauth_ui.py`)
  - Full flow: Microsoft URL → callback `?code=XXX&state=YYY` → code exchange → refresh_token → spartan/clearance tokens → gamertag+XUID resolution → automatic provisioning
  - `xbox_oauth.py` (436L): pure OAuth logic without Streamlit dependency
  - `xbox_oauth_ui.py` (163L): Streamlit component integrated in Settings (login button, status, logout)
  - CSRF protection with random `state` validated on callback return
  - FR/EN i18n in `src/ui/i18n/pages/xbox.py`

- **Player Provisioning** (`src/app/player_provisioning.py`)
  - `provision_player()`: creates `data/players/{gamertag}/stats.duckdb` + `sync_meta` table + registers in `db_profiles.json` — idempotent

- **Auth Status** (`src/utils/auth.py`)
  - `AuthStatus` dataclass + `get_auth_status()`, `check_credentials()`, `write_env_local()` (writes/updates `.env.local` while preserving comments)

- **macOS / Linux compatibility** — `LevelUp.sh` (new): first-launch launcher equivalent to `LevelUp.bat` for macOS/Linux, written in POSIX sh (no bashisms — compatible with macOS bash 3.2, dash, zsh). Detects Python 3.10+ via versioned binaries (`python3.12` → Homebrew), Homebrew Intel/Apple Silicon paths (`/opt/homebrew`, `/usr/local`), then generic. Distribution-targeted help messages. `run.sh` fixed to detect `.venv/bin/python` (macOS/Linux) or `.venv/Scripts/python.exe` (Windows Git Bash). `launcher.py`: `_find_system_python()` enriched with versioned candidates and Homebrew paths; `_cmd_doctor()` now uses `_preferred_python_executable()` cross-platform.

- **`launcher.py setup`** — Interactive installation command: detects Python (py launcher → PATH → standard locations → installation via winget), creates `.venv`, installs dependencies (`pip install -e ".[spnkr]"`). Supports `--update` to update an existing environment.

- **`launcher.py doctor`** — Full environment diagnostic: OS, Python, venv, critical vs expected package versions, number of configured players, presence of `metadata.duckdb`

- **Portable packaging** (`packaging/build_release.py`)
  - Generates a self-contained zip `LevelUp-v{version}-win64-portable.zip` containing Python Embeddable 3.12 (~15 MB) + the full project
  - First launch: automatic dependency installation via pip

- **GitHub Actions Release** (`.github/workflows/release.yml`)
  - Triggered on push of tag `v*.*.*`
  - Portable zip build + automatic publication as a GitHub Release

- **Portable `%APPDATA%` mode** (`src/utils/paths.py`, `auth.py`, `env.py`)
  - Data stored in `%APPDATA%/LevelUp/` (Windows) or `$XDG_DATA_HOME/levelup/` (Linux) when no `.venv` at the root
  - Developer mode: `./data/` if `.venv` exists
  - Override possible via `LEVELUP_DATA` environment variable
  - `.env.local` looked up in `DATA_DIR` first, then at the repo root

- **Token fallback DB** (`src/ui/profile_api_tokens.py`)
  - Fallback 3: reads the refresh_token from the player DB `sync_meta` if absent from environment variables

- **Documentation**
  - `docs/CONFIGURATION.md`: complete rewrite with TOC, step-by-step Azure guide with 11 annotated screenshots, sections Player Profiles, Environment Variables, App Settings, Security, Troubleshooting
  - `docs/FR/CONFIGURATION.md`: FR version updated
  - `docs/SYNC_GUIDE.md`: rewrite with v5.1 sync architecture, ASCII diagram, detailed commands
  - `docs/FR/SYNC_GUIDE.md`: updated

- **Automatic schema migrations** (`src/data/migration/`) — versioned runner applied automatically at startup (`launcher.py → _run_migrations()`). Each DB (`player`, `shared`, `shared_pve`) tracks migrations in a `schema_migrations` table. 11 initial migrations registered. To add a schema change: create an idempotent `ensure_xxx` function in `src/data/sync/migrations.py`, create the corresponding step in `src/data/migration/steps/` and import it in `steps/__init__.py`.

### Fixed

- **CSRF** (`streamlit_app.py`) — Fixes comparison `_xbox_state != _xbox_state` (self-comparison, always False) → `_xbox_state != _expected_state`
- **`_repo_root` undefined** (`src/ui/profile_api_tokens.py`) — `_repo_root()` was never imported → replaced with `REPO_ROOT` from `src.utils.paths`
- **Expanded DuckDB retry** (`src/data/sync/_engine_connections.py`) — `except duckdb.IOException` → `except duckdb.Error` + retry delay `0.15s → 0.5s`
- **GC sync mode** (`src/ui/_sync_duckdb_ops.py`) — `gc.collect()` + `time.sleep(0.3)` to release DuckDB file handles on Windows
- **OAuth consumed guard** (`streamlit_app.py`) — `_xbox_oauth_consumed` flag to prevent double-processing of the callback on Streamlit rerun
- **Test isolation webhook** (`tests/test_monitor_uptime.py`) — Patches `get_secret` instead of mutating `os.environ` to avoid reloading `.env.local`
- **Deprecated Streamlit API** (`src/ui/pages/setup_wizard.py`) — Replaces the three `use_container_width=True` occurrences with `width="stretch"`: Xbox Express button, Azure manual button, and OAuth `st.link_button`.
- **Missing UI smoke test** (`src/ui/pages/setup_smoke_test.py`) — UI module recreated: 3 phases with progress bars, verification table, and continue/retry buttons.
- **Incorrect `SPNKrAPIClient` test patch** (`tests/test_player_tokens.py`) — Mock target corrected to `src.data.sync._career.create_api_client` to match the API abstraction.

### Tests

- **75 tests added** (1,482 lines) covering all new modules:
  - `test_auth.py` (13 tests): `AuthStatus`, `get_auth_status()`, `write_env_local()`
  - `test_setup_wizard_logic.py` (20+ tests): `SetupStatus`, validation, profile creation, edge cases
  - `test_xbox_oauth.py` (18 tests): OAuth URL, code exchange, store/load token, provisioning
  - `test_xbox_oauth_callback_e2e.py` (9 tests): full code→player flow, errors, CSRF, token cycle
  - `test_setup_wizard_page.py` (15 tests): mocked UI (MockStreamlit), Xbox/Azure modes, progression; `width="stretch"` assertions on widgets
- **3,831 tests, 0 failures**

### Architecture

- **API Abstraction — Ports & Adapters**: decouples the codebase from the SPNKr library to make a future API backend switch easier
  - `api_port.py`: `HaloAPIPort` Protocol — structural contract (`runtime_checkable`) defining the methods every Halo API client must implement
  - `api_factory.py`: `create_api_client(backend="spnkr")` factory — centralized instantiation, extensible to other backends
  - `_auth.py`: authentication facade — UI modules call `refresh_halo_tokens()` without importing SPNKr directly
  - Consumer migration: `engine.py`, `orchestrator.py`, `strategies.py`, `_career.py`, `populate_metadata_from_discovery.py`, `profile_api_tokens.py`, `player_assets.py`, `xbox_oauth.py` — all now use the factory or the auth facade
  - 14 dedicated tests (`test_api_abstraction.py`): Protocol compliance, factory behavior, auth facade, and verification that migrated UI modules no longer import SPNKr

### Removed

- **`scripts/_archive/`** — 89 dead code files deleted (legacy weapon analysis scripts, diagnostics, i18n patches, obsolete utilities)
- **`requirements.txt`** — Removed, replaced by `pyproject.toml` (single source of truth for dependencies)
- **`setup.bat`** — Replaced by `LevelUp.bat` (improved Python detection, installation via winget, use of `pip install -e .`)
- **`scripts/install_dependencies.py`** — MSYS2 SSL workaround, used `requirements.txt`
- **`scripts/setup_env.ps1`**, **`scripts/setup_env.sh`**, **`scripts/activate_env.sh`** — Replaced by `launcher.py setup`
- **`tests/test_spnkr_refactoring.py`** — Tests for deleted archived code

### Chore

- Root cleanup: `ACKNOWLEDGMENTS.md`, `CHANGELOG.md`, and `CONTRIBUTING.md` moved to `docs/`
- Scripts moved: `activate_env.sh`, `run_monitor_hidden.vbs` → `scripts/`
- `LevelUp.bat` replaces `setup.bat` as the Windows entry point
- `Dockerfile` and `e2e-browser-optional.yml` updated to use `pyproject.toml` instead of `requirements.txt`
- `run.sh` now redirects to `launcher.py setup` instead of `activate_env.sh`

### Additional updates (8 March 2026)

- **XP & Hero rank multi-player comparison** — Career page now overlays XP curves and Hero projections for every player with a refresh token:
  - Real XP curve (lines + markers, distinct colour per player)
  - Pre-sync estimated XP curve (dotted, same colour) — linear interpolation over matches played before the first sync
  - "At this pace" → Hero projection (dashed) and optimistic projection (challenges + boost ×2, dash-dot)
  - All secondary curves hidden by default — click the legend to show them
  - **Variable precision** depending on available data: real XP delta between snapshots when enough syncs exist, otherwise falls back to a global average rate (total XP / days since earliest known match, or since Career Rank launch on 20 June 2023). Precision improves automatically with each new sync.

### Additional updates (7 March 2026)

- **Timezone selector** — Choose the display timezone directly in Settings (Europe/Paris by default, ~40 timezones available). Match timestamps adapt automatically throughout the app.
- **Improved Career page** — Better readability of the LUSR ranking section, smoother navigation.
- **Bot xuid migration** — Automatic correction of matches containing misidentified bots in the shared database.
- **Stability** — Fixes on adversary data loading, match queries, UI cache, and synchronisation. Improved reliability on Windows during concurrent DuckDB access.

## [5.4.0] - 2026-03-04

### Added

- **Explorer page — unified match search and navigation** (`src/ui/pages/explorer.py`)
  - Replaces the legacy "Match" page with a 6-module architecture (`explorer`, `explorer_results`, `explorer_enrich`, `explorer_data`, `explorer_logic`, `match_table_html`)
  - **Cascading filters**: date, squad (solo/squad), experience type (ranked/unranked/PvE), playlist, game mode, map
  - **Fuzzy gamertag search** with dynamic suggestions and XUID resolution
  - **OS-style HTML table** (`match_table_html.py`): KDA, kills, deaths, accuracy, score, MMR delta, performance, headshots, spree, average life; cross-page deep links
  - **Deep linking**: `?page=Explorer&gamertag=XXX` or `&match_id=XXX` for direct navigation
  - **Encounter badges**: rival, mentor, prey — computed from cross-player history
  - **Enrichment** (`explorer_enrich.py`): team score, MMR delta, performance, average lifetime, Waypoint URL
  - **Complete FR/EN i18n** (`src/ui/i18n/pages/explorer.py`)
  - **Structured logging**: info (deep links), warning (player not found, missing DB), error (DB exceptions with `exc_info`)
  - **40 unit tests** (`tests/test_explorer_logic.py`) covering logic, enrichment, data access, and HTML rendering

### Tests — previous skips fixed

The following tests were marked `@pytest.mark.skip` or `skipif(True)` and now run normally:

| File | Test(s) | Fix reason |
|------|---------|------------|
| `tests/test_rag.py` | `TestHaloKnowledgeBase` (3 tests) + `test_chunk_overlap` | Removed `skipif(True)` guards and false skip |
| `tests/test_season_archive.py` | `test_get_archive_info_with_archives` | Removed skip + `>= 0` assertion (tiny Parquet file) |
| `tests/test_i18n_refactoring.py` | `test_no_duplicate_keys_in_module[pages]` | Added package support (`pages/` folder instead of `pages.py`) |
| `tests/e2e/test_streamlit_browser_e2e.py` | `test_e2e_004_deeplink_match_query_params` | Regex `exception(?!nel)` excludes "exceptionnel" (French word) |
| `tests/test_cache_integrity.py` | 11 SQLite legacy tests | File **removed** (v3 dead code) |
| `tests/conftest.py` | all `e2e_browser` tests | Removed auto-skip guard + installed Chromium |

To rerun only these tests:

```bash
# RAG
python -m pytest tests/test_rag.py::TestHaloKnowledgeBase tests/test_rag.py::TestTextChunker::test_chunk_overlap -v

# Season archive
python -m pytest tests/test_season_archive.py::TestDuckDBRepositoryArchives::test_get_archive_info_with_archives -v

# i18n (package pages/)
python -m pytest tests/test_i18n_refactoring.py::TestNoInternalDuplicates -v

# E2E deeplink
python -m pytest tests/e2e/test_streamlit_browser_e2e.py::test_e2e_004_deeplink_match_query_params -v

# Full suite without integration
python -m pytest -q --ignore=tests/integration
```

### Added

- **Encounter history — section below the scoreboard** (`src/ui/pages/match_view_encounters.py`)
  - New HTML table displayed directly below the scoreboard on the Match View page
  - For each non-friend player in the match: encounter frequency, ally/enemy split, ally win rate, enemy win rate, cross K/D (from `killer_victim_pairs`), and last encounter date
  - Sorting: enemies first, then allies; within each group by `total_encounters DESC`
  - Compact grey row for first encounters (`total = 1`), full row with metrics beyond that
  - Automatic inline badges: **Hard to Kill** (deaths/kills > 2 and at least 3 deaths), **Ally+** (ally WR ≥ 65% over at least 2 matches), **Tough** (enemy WR ≤ 35% over at least 3 matches)
  - Color coding reuses scoreboard CSS classes (`os-sb-td--best`, `os-sb-td--worst`, amber)
  - Scope: all non-squad, non-friend players

- **Dedicated SQL loader** (`src/data/repositories/_encounter_loader.py`)
  - `load_encounter_stats(self_xuid, target_xuids, db_path)` — 3 CTEs on `shared_matches.duckdb` (`match_participants`, `killer_victim_pairs`, `match_registry`, `xuid_aliases`)
  - Automatically derives the `shared_matches.duckdb` path from `stats.duckdb`
  - Uses a direct `duckdb_read_only()` connection on shared (no ATTACH conflict)

- **Pure testable logic** (`src/ui/pages/match_view_encounters_logic.py`)
  - `EncounterStats` (Pydantic v2), `Badge` (dataclass), `ordinal_fr()`, `build_friends_set()`, `filter_encounter_xuids()`, `compute_encounter_badges()`
  - `build_friends_set`: dual source `player_match_enrichment.friends_xuids` → fallback `friends_defaults.json`
  - 28 unit tests in `tests/test_match_view_encounters.py` (without importing Streamlit)

- **i18n keys** (`src/ui/i18n/pages.py`): `mv_encounter_history`, `col_role`, `col_encounters`, `col_wr_ally`, `col_wr_enemy`, `col_kd_cross`, `col_last_seen`

### Technical

- `match_view.py`: calls `render_encounter_section()` after `render_match_scoreboard()` (+10 lines, zero business logic added to the file)
- SRP architecture preserved: 3 new files under 350 lines each, functions under 50 lines, UI and data logic separated

### Refactoring & Architecture (branch `refactor/cleanup-all`)

> **Massive 6-phase refactor** — 331 files modified, about 30,000 lines rewritten, 72 new submodules, 3,693 passing tests (including 79 dedicated tests added). No user-facing functional changes.

#### Phase 0-4: Infrastructure & initial splits

- **Split `transformers.py` (2,095L → package)** — `src/data/sync/transformers/` split into 7 submodules (`_helpers`, `_match`, `_skill`, `_events`, `_medals`, `_personal_scores`, `_pve`) + `__init__.py` re-exporting everything; no breaking change
- **Split `filters_render.py` (1,460L → 4 modules)** — extracted `_filters_period.py`, `_filters_session.py`, `_filters_cascade.py`; `filters_render.py` reduced to orchestration
- **Split `engine.py` (1,500L → 8 mixins)** — `_shared_writes.py`, `_performance.py`, `_skill_rating.py`, `_career.py`, `_aggregates.py`, `_tokens.py`, `_engine_connections.py`, `_engine_schema.py`
- **Split `duckdb_repo.py` (1,200L → 8 mixins)** — `_match_queries_helpers.py`, `_match_queries_polars.py`, `_archives_repo.py`, `_awards_repo.py`, `_diagnostic_repo.py`, `_events_repo.py`, `_medals_repo.py`, `_schema_introspection.py`
- **Split utility modules** — `media_indexer.py`, `api_client.py`, `batch_insert.py`, `discord_notifier.py`, `cache_loaders.py`, `radar_chart.py`, `teammates_views.py`, `sync.py`, `timeseries_combat.py`
- **`_SyncProtocol`** (`src/data/sync/_protocol.py`) — explicit `Protocol` contract for the 8 `DuckDBSyncEngine` mixins; removes 70+ `# type: ignore[attr-defined]`
- **`PageContext` + `MatchViewParams`** (`src/app/_page_context.py`) — real types instead of 5 `Any` fields in the `NamedTuple`
- **`SessionKeys` / `SK`** (`src/app/session_keys.py`) — 20+ centralized `st.session_state` keys, IDE completion, no more silent typos
- **`_sql_fragments.py`** (`src/data/query/_sql_fragments.py`) — single source of truth for `WIN_RATE_EXPR` (WIN+LOSS denominator, `NULLIF` division), `IS_WIN`, `IS_LOSS`; 7 duplicated occurrences removed from `analytics.py` and `trends.py`
- **v4→v5 technical debt removed**: `_PERF_SCORE_AVAILABLE` guard (always true), dead method `_ensure_performance_score_column()`, magic number `outcome == 4` → `Outcome.DID_NOT_FINISH`

#### Phase 5: Analysis & visualization splits

- **Split `performance_score.py` (950L → 3 modules)** — `_performance_relative.py` (relative match score), `_performance_session.py` (session score v1/v2, `ScoreComponent`); public facade unchanged
- **Split `antagonist_charts.py` (570L → 3 modules)** — `_antagonist_kv.py` (stacked bars, time series, heatmap), `_antagonist_duels.py` (duel history, nemesis summary, indicators); public facade unchanged
- **Split `rag.py` (750L → 4 modules)** — `_rag_models.py` (RAGConfig, Document, SearchResult), `_rag_github.py` (GitHubIndexer), `_rag_chunker.py` (TextChunker); public facade unchanged

#### Phase 6: UI & data splits

- **Split `refdata.py` (880L → 2 modules)** — `_refdata_personal_scores.py` (68-member `PersonalScoreNameId` enum, score/name/ID dictionaries); public facade unchanged
- **Split `_roster_loader.py` (520L → 2 mixins)** — `_gamertag_resolver.py` (`GamertagResolverMixin`, 5-source XUID→gamertag cascade); `_roster_loader.py` now inherits from the mixin
- **Split `cache_filters.py` (740L → 3 modules)** — `_cache_loading.py` (recent matches, pagination, match count), `_cache_sessions.py` (session DB computation); public facade unchanged
- **Split `filters_render.py`** — `_filters_apply.py` (`apply_filters` in 190L, empty-state diagnostic); public facade unchanged
- **Split `session_compare_charts.py` (480L → 2 modules)** — `_session_compare_history.py` (HTML history table); public facade unchanged

#### Quality & coverage

- **79 dedicated unit tests** — `test_submodules_phase5.py` (37 tests) + `test_submodules_phase6.py` (42 tests), covering the 13 submodules directly and verifying public re-exports
- **Logger added to 3 previously silent modules** — `_cache_loading.py` (6 `except` blocks → `logger.debug` with `exc_info`), `_performance_relative.py` (1 catch-all), `_rag_github.py` (1 network error); all submodule `except Exception` blocks are now traced
- **Centralized logging system** (`src/utils/log_config.py`) — `setup_app_logging()`: file-only logs (`data/logs/app.log` 5 MB×3, `data/logs/sync.log` 10 MB×5), no console output; `setup_script_logging()` for CLI scripts; `log_duration()` context manager with configurable millisecond threshold. Wired into app launch, player loading, session selection, filter changes, DataFrame loading, KPIs, match navigation (last match / carnage / previous match buttons), sync UI, backfill CLI, tailscale, and RAG. `data/logs/` is excluded from the repository.
- **`.gitattributes`** — enforces `eol=lf` across the repo; resolves pre-commit mixed line-ending conflicts on Windows (`core.autocrlf=true`)
- **`pyproject.toml`** — `per-file-ignores` for `scripts/*` and `launcher.py` (C901/PLR0912/PLR0913/PLR0915 complexity tolerated in utility scripts)
- **Quality enforcement** — `scripts/check_code_size.py` (ratchet), `tests/test_code_quality.py` (3 structural quality tests), CLAUDE.md rules 13-17 (max file/function size, max args, complexity, SRP)

### Bug fixes (backported from `main`)

- **Post-sync filter auto-invalidation** (`src/app/filters_render.py`) — `_filters_db_key_{player}` replaces the write-once `_filters_loaded_*` boolean; filters now reset automatically when the DB changes (sync, CLI, backfill, profile change)
- **Post-sync citation computation** (`src/data/citations_backfill.py`) — incremental module called by `DuckDBSyncEngine` after each sync; newly inserted matches get their citations immediately
- **SyncLock wired into the UI** (`src/ui/sync.py`) — `SyncLock(timeout=0)` protects against concurrent inter-process syncs; `SyncAlreadyRunning` is surfaced cleanly to the user, and DuckDB WAL is flushed before `end_sync_mode()`
- **Process-level Tailscale guard** (`src/utils/tailscale.py`) — module-level `threading.Event` replaces per-session `st.session_state`; `ensure_funnel_started_once()` guarantees only one startup and one Discord notification per Python process
- **False Discord webhook alert** (`src/utils/startup_check.py`) — skips the check when Doppler is active; loads `.env.local` before validation
- **Missing `_PERF_SCORE_AVAILABLE`** (`src/data/sync/_performance.py`) — module-level variable missing after the `engine.py` split into mixins; added `try/except ImportError` guard with `_PERF_SCORE_AVAILABLE = True/False`; fixes `F821 Undefined name` and runtime `NameError`
- **Fragile NaN check** (`src/ui/pages/match_view.py`) — replaces floating-point NaN idiom `x == x` with `x is not None`
- **i18n** (`src/ui/translations.py`, `src/ui/i18n/widgets.py`) — restored 2 truncated `PAIR_FR` keys, removed duplicate `tm_session_trend`, cleaned 343 redundant entries (399 → 56 useful entries)
- **Per-player backfill detection** (`scripts/backfill/detection.py`) — the 6 per-player flags (`medals`, `personal_scores`, `performance_scores`, `accuracy`, `shots`, `enemy_mmr`) now check the current player's real data instead of the global `backfill_completed` bitmask; fixes a bug where the first synced player masked matches for other players; new `_player_done_guard()` function; 15 new multi-player tests + 9 adapted tests

---

## [5.3.0] - 2026-02-28

### Added

- **LUSR (LevelUp Skill Rank) — TrueSkill 2 per-group rating system** (`src/analysis/`)
  - `skill_rating_config.py`: TrueSkill 2 constants, Bronze→Onyx I-VI tiers, 5-component composite score
  - `playlist_groups.py`: 6 isolated Halo Infinite groups (ranked 1.00, arena 0.80, tactical 0.70, btb 0.60, social 0.40, fun 0.15) with detection by `pair_name` prefix or `playlist_name`
  - `skill_rating.py`: full algorithm — `PlayerState` per group, `compute_composite_score()`, `trueskill_update()`, `compute_enemy_strength()`, per-group inactivity, sequential `compute_skill_ratings_batch()`
  - `skill_rating_calibration.py`: COMPOSITE_WEIGHTS calibration module by comparison with `team_mmr` API (random grid search, MAE or Pearson correlation metric)
  - 68 unit tests covering the algorithm, groups, inactivity, tiers, and calibration

- **Per-group LUSR: independent TrueSkill state per context**
  - `existing_states: dict[str, PlayerState]` replaces `existing_state: PlayerState` — a ranked match no longer affects the arena rating
  - `states.setdefault(group, PlayerState())` creates a state on the first match of each group
  - Inactivity, accuracy history, and σ decay are now per-group

- **LUSR/CSR Backfill** (`scripts/backfill_data.py`, `scripts/backfill/`)
  - `--lusr` / `--force-lusr`: local LUSR computation from `shared.match_participants` (sequential, incremental)
  - `--csr` / `--force-csr`: CSR retrieval from the Halo API for ranked matches
  - `compute_lusr_for_player()` in `strategies.py`: UPSERT into `match_skill_rank` with `rating_delta`, tier, and tier_label
  - `match_skill_rank` table auto-created by `ensure_match_skill_rank_table()` in `migrations.py`
  - Backfill bits: `lusr = 1 << 16` (65536), `csr = 1 << 17` (131072) in `BACKFILL_FLAGS`

- **SyncScope flags**: `lusr`, `force_lusr`, `csr`, `force_csr` in `src/data/sync/scope.py`

- **CSR data model** (`src/data/sync/models.py`, `src/data/sync/transformers.py`)
  - `SkillParticipantUpdate` extended: `pre_match_csr`, `post_match_csr`, `csr_tier`, `csr_sub_tier`
  - `RankRecap.PreMatchCsr` / `PostMatchCsr` extraction in `transform_all_skill_stats()`

- **LUSR visualization** (`src/visualization/timeseries_combat.py`)
  - `plot_lusr_timeseries()`: semi-transparent tier zones, `rating ± deviation` confidence band, 20-match smoothed trend

- **UI — Career page and Match View** (`src/ui/pages/`)
  - `career.py`: visual cards per group (90px centered rank image, LUSR/CSR badge, ▲/▼ delta) + group selector (`st.selectbox`) for the progression graph — replaces the expander table and tabs
  - `match_view.py`: ��� Rank tab with rank badge, colored progress bar, green/red delta

- **Calibration CLI**
  - `python -m src.analysis.skill_rating_calibration --player <GT> [--n-samples 300] [--metric corr]`
  - Grid search over the weight simplex (uniform Dirichlet distribution, reproducible seed)
  - Displays optimal weights ready to copy into `skill_rating_config.py`

- **Post-sync/backfill Discord notifications** (`src/utils/discord_notifier.py`)
  - New failsafe module — no external dependencies (stdlib `urllib.request` only)
  - Sends a Rich Embed to Discord at the end of each `sync.py` and `backfill_data.py` run
  - Embed content: operation, start/end time, total duration, number of players and matches processed
  - Per player: synced matches (or backfill-processed), data completeness (medals + events), last match (map, mode, KDA, result, playlist)
  - Bar color: green ✅ (all OK), yellow ⚠️ (incomplete data), red ❌ (error)
  - `--no-discord` flag on `sync.py` and `backfill_data.py` to disable on demand
  - `notify_operation_done()`: public entrypoint — `disabled=True` short-circuits immediately
  - `fetch_last_match_info(xuid)`: SQL on `shared_matches.duckdb` (JOIN `match_registry` + `match_participants`)
  - `count_new_matches(xuid, gamertag, since)`: counts matches with `first_sync_at >= since`
  - `count_matches_missing_data(xuid)`: counts matches with `medals_loaded=FALSE OR events_loaded=FALSE`

- **Secure Discord webhook configuration**
  - `discord_notifications_enabled: false` toggle in `app_settings.json` (no secrets in this file)
  - Webhook URL read from `DISCORD_WEBHOOK_URL` in `.env.local` (gitignored) via `_load_dotenv_if_present()`
  - Backwards-compatible fallback on the `discord_webhook_url` key in `app_settings.json`
  - Documented section in `.env.local.example`

- **Full FR/EN internationalization (i18n)** (`src/ui/i18n/`)
  - Dedicated i18n package with specialized modules: `common.py`, `pages.py`, `widgets.py`, `viz.py`, `cli.py`
  - Functions: `t(key, lang=None)` (Streamlit UI), `viz_t(key, lang)` (Plotly), `discord_t(key, **kwargs)` (Discord), `ct(key, **kwargs)` (CLI/scripts)
  - Language stored in `st.session_state["lang"]` (Streamlit) or `LEVELUP_LANG` env variable (scripts)
  - ������/������ language selector in the sidebar (`_render_lang_selector()` in `src/app/sidebar.py`)
  - Three fields in `AppSettings`: `lang`, `discord_lang`, `cli_lang` (default `"fr"`)
  - `src/ui/translations.py` bilingual: `translate_playlist_name(name, lang)` and `translate_pair_name(name, lang)` — preserves `" on Map"` grouping and Halo prefixes (Arena, BTB, Ranked)
  - `src/analysis/mode_categories.py`: bilingual `normalize_pair_name_to_mode_ui(pair_name, lang)`
  - `src/utils/discord_notifier.py` fully bilingual: `_format_player_field`, `build_embed_payload`, outcomes (���/���/⚖️/���), KDA (`{k}K / {d}D / {a}A` vs `{k}F / {d}D / {a}A`), operation labels, footer
  - `src/visualization/distributions_outcomes.py` bilingual: Wins/Losses/Ties/Unfinished traces, time buckets (match/hour/day/week/month), win rate heatmap (EN/FR days), `plot_matches_at_top_by_week` (Others/Top Rate)
  - `src/visualization/antagonist_charts.py` bilingual: `plot_duel_history` translates Win/Loss/Tie in duel annotation
  - `src/ui/pages/win_loss.py`: all viz calls pass `lang=get_lang()`

### Changed

- **Sessions filter — Solo / Squad redesign** (`src/app/filters_render.py`, `src/ui/cache_filters.py`, `src/ui/filter_state.py`, `src/ui/pages/teammates.py`)
  - Sidebar Sessions section split into two mutually exclusive subsections: **"En solo"** (sessions where no selected friend was present) and **"Mon escouade"** (sessions where at least one friend was present)
  - Replaces the "Dernière session en trio" single button with two full subsections, each with Last/Previous buttons and a selectbox
  - Classification is dynamic: friend XUIDs come from the Teammates multiselect (max 3), matched against `teammates_signature` via vectorized Polars `str.contains` — O(k×N) in C/SIMD, no Python loops on match rows
  - Friend selection persisted in `FilterPreferences` (`friends_selected_labels`, `picked_solo_session_label`, `picked_squad_session_label`)
  - Shadow keys added for Streamlit 1.54+ widget-state persistence across navigation
  - `teammates_signature` propagated through all return paths of `cached_compute_sessions_db`
  - 7 new i18n keys in `widgets.py` (`filter_solo_title`, `filter_squad_title`, `filter_last_carnage`, `filter_prev_carnage`, `filter_solo_session_label`, `filter_squad_session_label`, `filter_squad_no_friends`)
  - `apply_filters` now uses `filter_state.base_s_ui` directly (single source of truth) instead of re-calling `cached_compute_sessions_db`, with an empty-intersection guard

- **LUSR algorithm — Elo-style update (`K_ELO = 32`)** replaces TrueSkill draw zone
  - Root cause of divergence: `v_draw(t > 0)` gave positive deltas even at composite=0.5, creating infinite drift when `state.mu > INITIAL_MU` or when the player over-fragged their `kills_expected`
  - New mu formula: `delta_mu = K_ELO × (composite − 0.5) × weight_factor` → exact ZERO at composite=0.5, independent of `mu_opp`
  - Sigma retains TrueSkill reduction evaluated at t=0 (symmetric, `mu_opp` only influences `c²`)
  - Result: stabilized ratings — SpartanA (Diamond V) → Platinum IV BTB / Platinum VI Arena / Diamond IV Ranked, SpartanB/SpartanC → Gold II-IV depending on mode
- **Composite score calibrated on 1765 matches** (SpartanA, SpartanC, SpartanB — Silver → Diamond)
  - Target signal: `individual_mmr = team_mmr × (kills_expected / ke_avg_match)`
  - Weighting by `nb_matches × MAE_improvement`: SpartanA 36.7%, SpartanC 40.0%, SpartanB 13.3%
  - New weights: kills_vs_expected=31%, deaths_vs_expected=28%, damage_efficiency=23%, accuracy_delta=13%, win_factor=5%
- **damage_efficiency bias elimination**: `PlayerState.damage_eff_history` per-group — the damage component now uses a delta vs personal history (like accuracy_delta) instead of the raw value
- **mu_opp anchored on `state.mu`**: `compute_enemy_strength` uses `player_mu=state.mu` as the base estimate for opponents (matchmaking pairs players of similar level)
- **Reduced inactivity params**: `INACTIVITY_SIGMA_PER_DAY` 3.5→1.0, `MAX_INACTIVITY_DAYS` 30→14 — avoids ±200 pt swings after a long break
- **Reduced CSR seed sigma**: `PlayerState.from_csr()` starts at `sigma=MIN_SIGMA` (60) instead of `INITIAL_SIGMA × 0.6` (210) — CSR is a strong anchor; starting in a stable state avoids initial volatility

- **Career page — Estimated pre-sync XP curve** (`src/ui/pages/career.py`)
  - Dotted purple trace retroactively estimating XP for the ~561 matches played before the first sync
  - Average XP/match = `first_xp / n_pre_sync_matches` — curve starts near 0 at the oldest match and connects seamlessly to the first real snapshot
  - Visually distinct from the real XP trace (purple `#CE93D8` dotted line)

- **Career page — Projection curves to Hero rank** (`src/ui/pages/career.py`)
  - **Standard projection** (orange dashed): extrapolates from the current active XP/day rate, excluding inactivity gaps > 14 days
  - **Optimistic projection** (green dash-dot): adds weekly challenge XP (950 XP/week = 4×50 + 3×100 + 3×150) plus daily challenge XP (500 XP/day), all with ×2 XP boost — total +4 450 XP/week from challenges
  - Both curves hidden by default — click the legend to reveal them
  - Gold horizontal line at the Hero threshold (9,319,350 XP)
  - Projection capped at 10 years to avoid infinite charts
  - Legend moved to the bottom of the chart (centered)
  - 23 unit tests in `tests/test_career_xp_projection.py`

### Fixed

- **20 pre-existing tests fixed** following the v5.1 migration (shared architecture)
  - Group A (assertions/fixtures): `test_backfill_bitmask`, `test_backfill_detection`, `test_xuid_resolution_regression` (×2), `test_post_refactor_perf_contracts`, `test_data_services_contracts`, `test_media_components_sprint4` (×2), `test_media_improvements`, `test_legacy_free_global`
  - Group B (v4→v5 mocks): `test_lazy_loading` (×5 — `_get_match_source` v5.1), `test_data_contract_sessions` (v5 shared + player_match_enrichment fixture rewrite)
  - Group C (source + mocks): `test_sessions_integration` (production DB fallback hidden by `__file__` patch), `test_duckdb_repository_schema_contract` (`xuid/gamertag` schema in shared fixture), `test_teammates_impact_tab` (×2 — mock `_ensure_shared_attached` + `_load_highlight_events`)

---

## [5.2.0] - 2026-02-20

### Added

- **v5.2 Filters — Intent-based persistence** (`src/ui/filter_state.py`)
  - `FilterPreferences`: dataclass saved as JSON per player
  - Persisted modes: `playlist_mode`, `mode_mode`, `map_mode` (`"exclude"` / `"include"`)
  - Exclusion lists: `excluded_playlists`, `excluded_modes`, `excluded_maps`
  - `_detect_filter_mode()`: 70/30 heuristic — if > 70% of options are checked, use "exclude" mode; otherwise "include"
  - `reconcile_filter_prefs()`: auto-reconciliation when new options appear — new playlists/modes/maps included by default without resetting existing preferences
  - 45 unit tests in `tests/test_filter_state.py`

- **v5.2 Filters — "Experience Type" selector** (`src/app/filters_render.py`)
  - Static pre-filter: "Unranked PVP", "Ranked PVP", "PVE (Firefight)" enabling the `is_firefight` filter
  - Correct cascade deletion: modes/maps computed from full `dropdown_base` (before playlist filter)
  - `FilterPreferences` integrated into cascade filter rendering

- **PvE / Firefight v5.2 stats — Dedicated `shared_pve.duckdb` database**
  - New `data/warehouse/shared_pve.duckdb` database separate from `shared_matches.duckdb` (avoids NULL columns on 90%+ of PvP matches)
  - `pve_match_stats` table: per-player per-match Firefight stats — waves, boss kills, kills by enemy type (Banished: Grunt, Elite, Jackal, Brute, Hunter, Skimmer; Forerunner: Crawler, Soldier, Knight, Warden)
  - `ensure_pve_schema()` in `src/data/sync/migrations.py` — idempotent schema creation
  - `PVE_SCHEMA_DDL`: full DDL + `idx_pve_xuid` + `idx_pve_match_id` indexes

- **PvE stats — Python models** (`src/data/sync/models.py`)
  - `PveMatchStatsRow`: dataclass with 20 columns (waves, boss, enemy by type, pve_bits)

- **PvE stats — Transformer** (`src/data/sync/transformers.py`)
  - `extract_pve_stats(match_json)`: extraction for all players of a Firefight match
  - `_find_pve_stats_dict(player)`: recursive search for the PvE block (EliminationStats / PveStats / FirefightStats / key detection)
  - `_extract_enemy_kills_by_type(pve_dict)`: dual-structure support (direct `GruntKills` fields + `EnemyKillsByType` sub-dict)
  - `_is_firefight_match()` enhanced: 3 criteria — `GameVariantCategory` (IDs 41, 42 validated on real API JSON), `UgcGameVariant.PublicName`, `Playlist.PublicName` (firefight/baptême/survive)

- **PvE stats — Insert pipeline** (`src/data/sync/batch_insert.py`)
  - `batch_insert_pve_stats(conn, rows)`: batch insert with `INSERT OR REPLACE`

- **PvE stats — Bitmask** (`src/data/sync/constants.py`)
  - `PveBits(IntFlag)`: granular bitmask for `pve_match_stats.pve_bits` — TOTAL_KILLS, BOSS_KILLS, GRUNT, ELITE, JACKAL, BRUTE, HUNTER, SKIMMER, SENTINEL, MARINE + ALL_ENEMIES, FULL_PVE combinations
  - `MatchBits.PVE_STATS = 1 << 20`: global guard in `match_registry.backfill_completed` — set for every processed match (Firefight or not) to avoid infinite re-detection

- **PvE stats — Sync Engine** (`src/data/sync/engine.py`)
  - `_pve_connection`: lazy-init connection to `shared_pve.duckdb`
  - `_pve_db_lock`: dedicated asyncio lock
  - `_get_pve_connection()`: lazy init + `ensure_pve_schema` on first access
  - `_try_insert_pve_stats(stats_json, match_id, shared_conn)`: extraction + insert + set `MatchBits.PVE_STATS` bit — called in `_process_new_match` and `_process_known_match`

- **PvE stats — SyncScope** (`src/data/sync/scope.py`)
  - `pve_stats: bool` and `force_pve_stats: bool` fields in `SyncScope`
  - Registered in `_FORCE_MAP` and `_ALL_DATA_FIELDS`

- **PvE stats — Backfill detection** (`scripts/backfill/detection.py`)
  - Double guard: `mr.is_firefight = TRUE AND (COALESCE(mr.backfill_completed, 0) & PVE_STATS) = 0`
  - `force_pve_stats`: ignores the guard, returns all Firefight matches
  - `MatchBits.PVE_STATS` added to `compute_bits_needed_from_scope`

- **PvE stats — Backfill CLI** (`scripts/backfill/cli.py`)
  - `--pve-stats` and `--force-pve-stats` arguments

- **PvE stats — Backfill orchestrator** (`scripts/backfill/orchestrator.py`)
  - `_backfill_pve_for_match()`: opens `shared_pve.duckdb`, `ensure_pve_schema`, `batch_insert_pve_stats`, sets guard bit in `match_registry`
  - `pve_stats_inserted` counter in `_empty_result()`

- **PvE citations** (`src/analysis/citations/engine.py`)
  - `load_match_pve_stats(match_id)`: reads from `shared_pve.duckdb`
  - PvE stats merged into `match_stats` before citation computation
  - `pve_stat` recognized as `mapping_type` (handled identically to `stat`)

- **81 new tests**:
  - `tests/test_filter_state.py`: 45 tests — `FilterPreferences`, `_detect_filter_mode()`, `reconcile_filter_prefs()`, save/load
  - `tests/test_pve_transformers.py`: 36 tests — `_is_firefight_match()`, `_extract_enemy_kills_by_type()`, `extract_pve_stats()`, DuckDB schema, batch insert, `PveMatchStatsRow`, `PveBits`, `SyncScope.pve_stats`

- **"Last match" scoreboard** (`src/ui/pages/match_view_players.py`, `src/data/repositories/_roster_loader.py`)
  - `load_match_scoreboard(match_id)`: DuckDB query joining `match_participants` + `xuid_aliases` + `medals_earned` sub-query (Perfect Kill, ID 1512363953). 20 fields per player, sorted by `(team_id, rank)`.
  - `render_match_scoreboard()`: per-team HTML table with 18 columns — Gamertag, Rank, Score, Kills, Deaths, Assists, KDA, Killing Spree, Headshots, Perfect Kills, Shots, Shots Hit, Accuracy, Melee, Power Weapons, Damage Dealt, Damage Taken, Avg Lifetime
  - Handles N teams + players without `team_id` (NULL → separate group at the end)
  - Okabe-Ito color headers: blue `#0072B2` for the player's team, vermillion `#D55E00` for opponents
  - Player row highlighted (cyan `#00e5ff`)
  - Gamertag resolution via `load_match_gamertags_fn` (same pipeline as the former roster)
  - CSS `.os-scoreboard` / `.os-sb-*` with column wrapping (`max-width: 80px`, `word-break`)
  - Replaces the removed "Players" (roster) section

- **Per-player tokens for player-gated endpoints** (`src/data/sync/api_client.py`, `src/ui/profile_api_tokens.py`)
  - `SPNKR_OAUTH_REFRESH_TOKEN_<NORMALIZED_GT>` in `.env.local` per player (e.g.: `_SPARTANC`, `_MON_GT_2`)
  - Normalization: `re.sub(r"[^A-Za-z0-9]", "_", gt.strip()).upper()`
  - `get_tokens_for_player(gamertag)`: async, returns `Tokens | None` — skip + warning if absent (no global fallback on restricted endpoint)
  - `get_player_token_env_key(gamertag)`: returns the normalized env key
  - `profile_api_tokens.get_tokens()` extended: optional `gamertag` param — priority player token > global token (natural fallback for public endpoints)
  - `profile_api.py`, `get_profile_appearance()`: `gamertag` param propagated to SPNKr fetch
  - `load_profile_api()`: derives the gamertag from the DB and passes it to `get_profile_appearance()` — fixes adornment/career rank for players who do not own the global token

- **Player-gated Career Rank sync** (`src/data/sync/engine.py`)
  - `sync_career_rank()` uses `get_tokens_for_player()` — silent skip + warning if absent
  - Persists `spartan_id` in `career_progression` (column added via `add_spartan_id_to_career_progression()` migration)
  - `CareerRankRow.spartan_id` in `src/data/sync/models.py`

- **Spartan ID in the hero banner** (`src/ui/styles.py`, `src/app/main_helpers.py`)
  - `get_hero_html()`: new `spartan_id` parameter — displayed in the career-rank section under the rank label (`.career-rank__spartan-id`)
  - `render_profile_hero()`: loads `spartan_id` from `career_progression` (DB, source of truth) and passes it to the hero HTML
  - CSS `.career-rank__spartan-id`: compact, semi-transparent, letter-spaced style

- **32 new tests** (`tests/test_player_tokens.py`)

### Changed

- **Colorblind accessibility — Okabe-Ito palette migration** (`src/visualization/`)
  - 7 visualization files updated: `antagonist_charts.py`, `performance.py`, `objective_charts.py`, `participation_charts.py`, `team_dominance_timeline.py`, `match_impact_timeline.py`, `friends_impact_heatmap.py`
  - Replaced saturated neon red/green pairs (incompatible with deuteranopia and protanopia) with the **Okabe-Ito** palette (Wong 2011), the international reference for accessible charts
  - Main mappings: neon green `#00ff00` → blue-green `#009E73` · red `#ff4444` → vermillion `#D55E00` · magenta `#ff66ff` → mauve pink `#CC79A7` · team colors `#3DFFB5`/`#FF4D6D` → blue `#0072B2`/vermillion `#D55E00`
  - Each palette documented with previous hex values and justification in a comment block

- **`_is_firefight_match()`** — Merging of the two duplicated definitions into a single unified function covering all 3 criteria (GameVariantCategory + UgcGameVariant.PublicName + Playlist.PublicName)

### Deprecated

- **`display_name_from_xuid()` and `get_xuid_aliases()`** (`src/ui/aliases.py`) — Marked `.. deprecated::`. Use `load_match_gamertags_fn` for match context. Kept for scripts/migration/export.

### Removed

- **"Players" (roster) section** from the Last Match page — Replaced by the scoreboard. `render_roster_section` is no longer called from `match_view.py`.

### Fixed

- **`_is_firefight_match()` duplication** — Two definitions coexisted in `transformers.py`. The second silently overrode the first, making detection via `UgcGameVariant` inoperative. Merged into a single complete definition.

---

## [5.1.0] - 2026-02-17

### Added

- **`src/data/sync/scope.py` module** — **SyncScope** dataclass centralizing flags
  - Replaces 30+ boolean kwargs copied across 6 files (cli → backfill_data → orchestrator → detection → API)
  - `SyncScope.from_cli_args(args)`: construction from argparse
  - `SyncScope.make_all()`: factory for `--all-data`
  - `resolve()`: automatic implications (`all_data` → fields, `force_X` → X)
  - Properties: `has_any_option()`, `needs_api`, `needs_local_only`, `requested_types`
  - Registries: `_ALL_DATA_FIELDS`, `_FORCE_MAP`, `_REQUESTED_TYPE_MAP`
  - 98 unit tests in `tests/test_sync_scope.py`
  - **Add a new type**: 1 field in SyncScope + 1 CLI arg + business logic implementation
- **`src/ui/streamlit_modern.py` module** — Modern Streamlit compatibility wrappers
  - `fragment_if_available`: graceful-degradation decorator for `@st.fragment`
  - `PLOTLY_CLEAN_CONFIG`: Plotly config without toolbar
  - `plotly_chart`: wrapper with clean config by default
  - `HAS_FRAGMENT`, `HAS_NAVIGATION`: version detection
- **`src/ui/vectorize_helpers.py` module** — Vectorized replacement for `map_elements()`
  - `build_mapping()`: pre-computed dict mapping on distinct values
  - `vectorized_apply()`: vectorized apply via `replace_strict()`
  - `safe_int_format()`, `format_score_pair()`: reusable Polars expressions
- **`get_shared_matches_path()` helpers** — Centralized functions in `src/utils/paths.py`
  - `get_shared_matches_path()`: absolute path to `shared_matches.duckdb`
  - `get_shared_matches_path_from_player()`: deduction from player path
- **`cleanup_legacy_tables.py` script** — Obsolete table removal
  - 9 tables removed: `match_stats`, `medals_earned`, `highlight_events`, `player_stats`, `xuid_aliases`, + 4 `mv_*` views
  - Options: `--dry-run`, `--backup`, `--all`
  - Automatic backups in `backups/pre_cleanup/`
- **`mv_player_matches` materialized view** — v5.1 performance optimization
  - Pre-computed joins on match_participants + match_registry + metadata
  - SQL parsing reduced from 170→10 lines per query
  - Performance gain: -70% SQL parsing
- **Streamlit Repository Cache** — `get_cached_repository_st()` with `@st.cache_resource(ttl=3600)`
  - Persistent DB connection between UI pages
  - Gain: 80ms→<20ms connection
- **DuckDB Performance Indexes** — 16+ indexes created on 9 tables
  - Composite indexes `(xuid, match_id)`, `(match_id, xuid)`
  - Sorted indexes on `start_time`
- **Metadata schema cache** — `_has_column()` and `_has_shared_mp_column()` cached
  - Avoids repeated `information_schema` queries
- **LEGACY banner migration scripts** — 5 scripts flagged + README.md
  - Clear "OUT OF SERVICE POST-V5.1" banner
  - Documentation in `scripts/migration/README.md`

### Changed

- **`backfill_data.py` refactored** — `main()` uses `SyncScope.from_cli_args()` (−90 lines)
  - No longer need to copy 30+ `args.X` twice for `--all` and `--player`
- **`orchestrator.py` refactored** — `backfill_player_data`, `backfill_all_players`, `_backfill_with_api` accept `scope=SyncScope`
  - Old kwargs preserved (marked `LEGACY`) for backward compatibility
  - `requested_types` built via `scope.requested_types` instead of 16 `if/append`
- **`detection.py` refactored** — `find_matches_missing_data` accepts `scope=SyncScope`
  - Old kwargs preserved (marked `LEGACY`) for backward compatibility
- **Bumped Streamlit ≥1.37.0** — Required for `@st.fragment` and future `st.navigation` migration
- **Plotly `config={"displayModeBar": False}`** — Applied to 69 `st.plotly_chart` calls (15 files)
  - Removes Plotly toolbar for a cleaner UI
- **`@fragment_if_available`** — Decorator applied to 5 multi-chart pages
  - timeseries, session_compare, win_loss, objective_analysis, career
  - Reduces re-renders to the fragment only on filter interactions
- **`match_history.py` modernized** — Replaced custom HTML with `st.dataframe` + `column_config`
  - Dead code removed: `_format_score_label`, `_fmt`, `_fmt_mmr_int`
  - Native Streamlit virtualization for wide tables
- **`st.navigation` lazy loading** — 11 page closures in `streamlit_app.py`
  - `build_navigation()` + `render_page_selector_nav()` in `page_router.py`
  - Legacy fallback `dispatch_page()` for Streamlit < 1.36
  - Only visited pages are imported → -60% initial memory
- **Centralized `duckdb_read_only()`** — Context manager in `src/utils/db.py`
  - 7 files migrated (career, cache_loaders, cache_filters, media_library, multiplayer, data_loader)
  - Direct `duckdb.connect` calls: 14 → 4 (remaining: sync engine, legitimate writes)
- **Reduced `st.rerun()`** — 32 → 14 in `src/`
  - `checkbox_filter.py`: 16 reruns → 0 via `on_click`/`on_change` callbacks
  - Trio button filters: `on_click=_apply_trio_filter`
- **`unsafe_allow_html` hardening** — `html.escape()` on dynamic data
  - `kpi.py` and `performance.py`: XSS protection
  - `sidebar.py` brand: HTML → `st.header()` + `st.divider()`
- **Modernization regression tests** — 30 tests in `test_8ter_modernisation.py`
  - Coverage: staticPlot, fragments, st.navigation, duckdb_read_only, st.rerun, html.escape
- **Complete `map_elements()` eradication** — 28 occurrences replaced in 15 files
  - Replaced with `build_mapping()` + `replace_strict()` or native Polars expressions
  - Files: filters.py, filters_render.py, win_loss.py, last_match.py, stats.py,
    match_view_charts.py, media_library.py, teammates_helpers.py, session_compare.py,
    session_compare_charts.py, duckdb_analytics.py, match_view.py, citations.py,
    teammates_service.py, media_indexer.py
- **`xuid_aliases` migration → `shared_matches.duckdb`** — Single centralized source
  - 9 files migrated to read from `shared.xuid_aliases` (13,955 rows)
  - Local `stats.duckdb` fallbacks removed
  - Files: `aliases.py`, `xuid.py`, `multiplayer.py`, `cache_loaders.py`, `engine.py`, `_roster_loader.py`, `sessions_backfill.py`, `sync.py`, `resolve_missing_gamertags.py`
- **`_get_match_source()`** now returns a 3-tuple `(source_sql, params, uses_mv)`
  - Enables skipping redundant joins in v5.1 mode
- **8+ cache_loaders functions** migrated to `get_cached_repository_st()`
  - Redundant new connections removed
- **metadata/MMR joins** skipped in v5.1 mode when `uses_mv=True`
  - RC3/RC4: -3 LEFT JOINs on the critical path

### Fixed

- **Citations tab showed 159 citations instead of 45** — Filtering by `citation_mappings.enabled` re-enabled
  - The `halo5_commendations_fr.json` JSON contains 159 citations (weapons, Spartan Companies, etc.)
  - Filtering had been removed, displaying all citations including those without mapping
  - Fix: JSON items are now filtered by normalized names of enabled citations via `CitationEngine.load_mappings()`
  - File: `src/ui/commendations.py`

### Removed

- **Legacy player DB tables** — 9 tables per player, data centralized
  - `match_stats`, `medals_earned`, `highlight_events`, `player_stats`, `xuid_aliases`
  - Obsolete views: `mv_match_stats_with_context`, `mv_recent_matches`, `mv_team_stats`, `mv_opponent_stats`
  - 38,528 rows freed across 4 players
- **SQLite runtime references** — 0 `import sqlite3` in `src/`
- **`metadata.db` references** — Everything migrated to `metadata.duckdb`
- **Deprecated `attach_sqlite` method** — Removed from duckdb_engine.py

### Performance

| Metric | v5.0 | v5.1 | Gain |
|--------|------|------|------|
| DB connection | 80ms | <20ms | **-75%** |
| load_matches(100) | 200ms | <80ms | **-60%** |
| First UI page | 1500ms | <800ms | **-47%** |
| SQL parsing/query | 170 lines | 10 lines | **-94%** |

---

## [5.0.0] - 2026-02-15

### Added

- **shared_matches.duckdb architecture** — Shared database centralizing matches for all players
  - 6 tables: `match_registry`, `match_participants`, `highlight_events`, `medals_earned`, `xuid_aliases`, `highlight_events_id_seq` sequence
  - 14 optimized indexes (match_id, xuid, start_time, composites)
  - Full DDL schema: `scripts/migration/schema_v5.sql`
  - Documentation: `docs/SHARED_MATCHES_SCHEMA.md`
- **v4 → v5 Migration** — Incremental per-player migration scripts
  - `scripts/migration/create_shared_matches_db.py`: shared DB creation
  - `scripts/migration/migrate_player_to_shared.py`: per-player migration
  - Result: 1289 matches migrated, 285 shared (22.1%), 0 orphans
- **Shared match detection in Sync Engine** — Lightweight sync for already-known matches
  - `_process_known_match()`: personal enrichment only (saves 1-2 API calls/match)
  - `_process_new_match()`: full sync to shared (registry + participants + events + medals)
  - `extract_all_medals()`: medal extraction for ALL players in the match
  - `extract_match_registry_data()`: common match data extraction
- **Multi-DB ATTACH in DuckDBRepository** — Transparent reads from `shared_matches.duckdb`
  - `shared_db_path` auto-detected or configurable
  - Native queries on `shared.match_participants`, `shared.match_registry`, `shared.medals_earned`
  - Propagation in the repository factory
- **`_get_match_source()` sub-query** — Abstraction allowing all UI pages to read from shared without modification
- **v5 Sync API optimizations**
  - Parallelized skill + events API calls (`asyncio.gather`)
  - DB insert batching (commit every 10 matches)
  - Performance scores computed in batch post-sync
  - Optimized rate limit (10 req/s, parallel_matches=5)
- **DuckDB-first citations** — New per-match stored citations system
  - `CitationEngine`: computation and SQL aggregation engine
  - `citation_mappings` table in `metadata.duckdb`: 14 rules (8 existing + 6 reintegrated)
  - `match_citations` table in each player's `stats.duckdb`
  - Backfill CLI: `--citations` / `--force-citations` in `scripts/backfill_data.py`
  - 6 reintegrated objective citations: Flag Defender, Got Your Back!, Flag Stalker, Stake a Claim, Charge!, Forced Annexation
  - `enabled` column in `citation_mappings` for disabling without deletion
  - V5 (shared_matches) support in `CitationEngine` with V4 fallback
  - Documentation: `docs/CITATIONS.md`
- **MockStreamlit test framework** — `MockStreamlit` fixture in `conftest.py` for headless UI page testing
- **+946 tests** added (S1→S7ter) — total 2768 passed, 0 failed, 38 skipped
- **Post-migration cleanup script** — `scripts/cleanup_player_dbs_v5.py`
  - Removes redundant tables from player DBs after v5 migration (match_stats, match_participants, highlight_events, medals_earned)
  - `--dry-run` mode for simulation without modification
  - Optional backup before cleanup
  - Automatic `shared_matches.duckdb` existence validation
  - Automatic VACUUM for disk space recovery (-85% average size reduction)
  - Documentation: `docs/CLEANUP_V5.md`
- **Documentation**: `docs/SHARED_MATCHES_SCHEMA.md`, `docs/SYNC_OPTIMIZATIONS_V5.md`, `docs/TESTING_V5.md`, `docs/ARCHITECTURE_V5.md`, `docs/MIGRATION_V4_TO_V5.md`, `docs/CLEANUP_V5.md`

### Changed

- **`DuckDBSyncEngine`** refactored to write to `shared_matches.duckdb` (matches, participants, events, medals)
- **`DuckDBRepository`** refactored with ATTACH `shared_matches.duckdb` in read-only
  - `load_match_participants()` → reads from `shared.match_participants`
  - `load_highlight_events()` → reads from `shared.highlight_events`
  - `load_medals_for_match()` → reads from `shared.medals_earned`
  - `load_matches()` → JOIN `shared.match_participants` + `shared.match_registry` + `player_match_enrichment`
- **All UI pages** use `_get_match_source()` instead of `match_stats` directly
- **`render_h5g_commendations_section()`** uses `CitationEngine` (SQL aggregation, ~90% faster)
- **`render_citations_page()`** simplified — no longer pre-aggregates medals/stats for citations
- **Citation filtering** driven by `citation_mappings.enabled` (no longer needs the exclusion JSON)
- **`pyproject.toml` version** bumped from 3.0.0 to 5.0.0
- **Project status**: Development Status 4-Beta → 5-Production/Stable

### Removed

- **v4 compatibility VIEWs** removed (`scripts/migration/remove_compat_views.py`)
- **Duplicated data** in player DBs: `match_participants`, `highlight_events`, `medals_earned` centralized in shared
- **`src/db/migrations.py` shim** — deprecated, removed in favor of `src.data.sync.migrations`
- `CUSTOM_CITATION_RULES` dict (old `commendations.py`)
- `_compute_custom_citation_value()` (slow iterations, replaced by SQL)
- `load_h5g_commendations_tracking_rules()` (replaced by `citation_mappings` DuckDB)
- `DEFAULT_H5G_TRACKING_ASSUMED_PATH` / `DEFAULT_H5G_TRACKING_UNMATCHED_PATH` constants
- Dependency on commendation tracking JSON files
- JSON exclusion logic in `render_h5g_commendations_section()`

### Fixed

- **Flaky Windows tests**: `tmp_dir` → `tmp_path` to avoid DuckDB `WinError 32` (file locking)
- **`lazy_loading` tests**: v4 mode forced for compatibility

### Performance

| Metric | v4 | v5 | Gain |
|--------|----|----|------|
| Storage (4 players) | 800 MB | 250 MB | **-69%** |
| DB size per player | 200 MB | 30 MB | **-85%** |
| API calls (sync 4 players) | 12,000 | 3,300 | **-72%** |
| Sync time (100 matches) | 45 min | 12 min | **-73%** |
| Time/match (shared) | 16s | 0.5s | **-97%** |
| Time/match (new) | 16s | 2-3s | **-81%** |
