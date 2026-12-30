## What's new

**v8.3.6 — Easier-to-read pages, and coach objectives that show up**

- **Coach objectives appear** — an accepted objective shows right away in the current objectives; those accepted earlier come back at the next sync. Autopilot no longer suggests an impossible target.
- **Full labels** — Accuracy, Trends, Time series, a four-player Squad, Media and the match page no longer cut off their labels in a narrow window, and the session comparison fits in the window.
- **Better charts** — axis numbers follow your language, axis names are readable in the dark theme too, and charts that count things no longer show half steps.
- **Times in your device's time zone** — sessions and matches show the same time everywhere as in the match history.
- **A correct accuracy record in Halo 5** — a match the game miscounted no longer sets a record above 100%.

**v8.3.5 — Player colors in Squad objectives**

- **One color per player** — in the "Squad orientation" chart, each member's dot now uses the color that player has on the rest of the page, and the legend names each player.

**v8.3.4 — Every teammate in Squad, clear messages and plainer words**

- **Every teammate in Squad** — a teammate LevelUp does not sync yet now appears in every block, with their matches with the squad. Only their performance rating and rank wait until all their matches are synced; an administrator (the desktop user is one) syncs all their matches in one click, choosing how far back the history goes.
- **Clear messages** — the list of "not loaded" items is gone. While the app is busy, for example recomputing ratings after a friend is added, the page says the data is updating and tries again on its own; a real failure shows one sentence.
- **No made-up rating** — a player without a performance rating no longer gets one guessed from their K/D, and the squad score counts rated players only.
- **Pages wait instead of coming back empty** — while ratings are recomputed, a page waits for the current write to end, 10 seconds at most.
- **"Synced" instead of "tracked"** — every screen now says a player, a friend, a teammate or a game is synced: LevelUp keeps their matches up to date.
- **Default player of the desktop app** — the profile of the account signed in on the computer.

**v8.3.3 — Under-the-hood maintenance**

- **Updated foundations** — the server, the web pages and the Windows app move to recent versions of their libraries, one of them to close a known security flaw that did not affect the Windows app. Nothing changes on screen.

**v8.3.2 — The 2D replays of the longest matches arrive**

- **No more missing replay on long matches** — on the hosted site, the 2D replay of the longest matches was too heavy to be received, and the match stayed without a replay. It now arrives compressed. The matches already refused should get their replay back over the next synchronisations, while their film is still available.
- **Security updates** — the tools that build the web pages are updated to versions without known flaws. Nothing changes on screen.

**v8.3.1 — The replay in 3D, highlights and their clips, a new replay page and a rebuilt Ascension**

First published version of the 8.3 series: no 8.3.0 was released.

- **The replay in 3D** — in the Windows app, a match can also be watched in 3D, with the map, armour and weapons of the game installed on the computer: first-person, third-person, free or top-down camera, a 16:9 picture in all three frames, a square minimap and LevelUp's kill feed. A map's 3D is prepared the first time it is opened; matches from the last 30 days played on a map that is already prepared then get ready on their own (setting in Settings > Games > 3D replay). Leaving the replay page frees all the 3D memory
- **A "Satellite" background for the 2D map** — the top-down view of the map, drawn by the 3D scene and aligned with the plan. It is published with the app for the maps it covers, and replaces "Render" in the choice of backgrounds when it exists. It is offered in the 2D replay, in "Ground occupation" and in Tactical; on the desktop, a map opened in 3D can also make its own
- **Highlights** — each replay marks its standout moments (kill streaks, long shots, skill and objective plays, close finishes, final seconds) for the player and their friends. They show in a new "Highlights" tab of Media, in the Explorer layout, and in a folded section of the match page, each with the score, the gap, the lead, the players alive, the time left, K, D, A, KDA and the streak at that moment; a click opens the replay at the right time, following the right player. The idea of scoring, grouping and bounding a match's best moments comes from csstat, a CS2 statistics project; no code was reused
- **Highlight clips** — in the Windows app, tick moments then "Generate clips" to render each one as an 8 to 20 s 1080p video, with sound and the game's display (radar, feed, timer, ammo). Clips join the Gallery, dated to their match; the queue is followed in Administration > Tasks, which now opens in the desktop app
- **Ascension, rebuilt** — four tabs: Profile, Progress, Journey and Tactics. The Profile ranks you among the human players of your own matches in six dimensions (shooting, survival, duels, teamplay, objective, resources), over 30 days, 90 days, the season or 12 months, in all, ranked or unranked matches. It shows your strengths, the kill distance of each weapon and the gap to the next tier
- **What to work on first** — the Profile names the part of your rating that would raise it the most, with the measures that feed it. The formulas of the rating do not change
- **A coach with reachable targets** — a suggestion is only made if you reached its target 3 to 12 times in your last 20 matches, and a dismissed one stays away for 14 days
- **Squad objectives** — an objective is won when every enrolled member reaches its target; each of them is credited once, and progress updates after each member's sync
- **The streak bonus is really paid** — a running streak adds its bonus to the prestige points of an objective, an arc or a squad objective
- **A Journey tab** — your rating over 12 months, prestige, records, streaks, finished objectives and next milestones, in one journal
- **At most three notifications per sync** — the most important ones first; the rest goes under one "other news" line that opens the Journey. Notifications after a match also arrive with the automatic sync
- **Accuracy by weapon, on six pages** — one Accuracy block (head, body, missed) on the match page, Sessions and their comparison, Squad, Time series, Summary and Trends, with weapons grouped by role. Halo 5 has the same block, without the head
- **Where your shots land** — on Halo Infinite, a silhouette shows the body zones hit: head, torso, pelvis, arms and legs. A match whose replay predates this version shows its zones once its replay is generated again
- **MVP and LVP over time** — Time series shows them per session over your whole history, then per week or month when there are many
- **A new match header** — the header of the match page sits on the map's large picture, under a dark veil, and keeps all its information; when you scroll, it folds into a one-line bar with the tabs held just below it. The tabs of the settings, time series, help, administration and Squad pages also stay in view, and the map picture now backs its cell in the Explorer table and the Squad history
- **Pages that use your screen** — on a wide screen, pages no longer stop at a fixed width: the replay and Tactics come first, tables scroll rather than drop a column, and background pictures are never stretched. The same on the site and in the Windows app
- **A first launch that sets you up** — the language can be chosen from the first screen; the history depth (and, in the Windows app, the film folder) is chosen before the first sync; a new "Personalisation" screen offers theme, palette and team colours while the first matches arrive, and, on the hosted site, the choice to share your sign-in
- **Generate the replay of a match that has none** — in the desktop app, a match with no replay offers a "Generate replay" button, on the replay page and in the match page header. The film is downloaded then analysed on the machine, one film at a time; the page shows the place in the queue and the progress. When the film is no longer available, the page says so and no longer offers the button
- **Escape and outside click, the same everywhere** — a dozen screens and menus (media, drawers, Spartan customizer, battle pass, campaign, header menus, gamertag search, notifications) close the same way: Escape closes one layer at a time, a click outside closes the screen. Dialogs, tooltips, the help button, the player switcher and the filters join in, and the experience and view menus are announced as open to screen readers
- **Squad: a teammate with incomplete figures no longer skews the rates** — a match where a teammate's kills, deaths or assists are unknown no longer counts as zero in their per-minute rate
- **Where the opposition respawns, by held zone** — a new "Opposing respawns" reading in Tactics: pick a zone the team holds and every zone is tinted by the share of opposing respawns that fall there, with the gap from the overall split
- **Where a dead player is likely to respawn** — on the replay map, while a dead player's countdown runs, the zones where they were most likely to come back are tinted, the three likeliest are labelled with their share, and a ring around the cross empties down to the respawn; then the real spot is locked in with the zone and its rank, and everything fades after about 3 seconds. Weighted respawn points are drawn over the tint (choice Zones and points / Zones / Points). Switch and legend in the "View" panel, "Lives" group ("Respawn probability", on by default); it follows Solo and Hide
- **Zones cut at the edge of the plan** — the named zones, in Tactics and on the replay map, and the respawn probability tint stop at the edge of the map's plan instead of spilling past it; a map without a plan view keeps its zones whole
- **Plan view by default** — the map thumbnails in Tactics show the plan view, and the replay opens on the "Plan" background; the rendered background stays one click away in the "View" panel
- **A lighter replay to load** — the heaviest replays now arrive about four times smaller (8.5 MB down to 2.1 MB for the largest one), so the replay page opens faster, especially on a slow connection.
- **Hits and damage read from the film** — the film now gives each hit and the damage it dealt, to the shield and to the body, and the countdown before a dropped flag returns. They are shown only for players whose film is complete enough to count them reliably
- **Each player in the right seat** — the seat of each player in the film is read from the game's own lists
- **Why a respawn cannot be estimated** — when the respawn probability on the replay map, or the "Opposing respawns" reading in Tactics, cannot be computed, it now says why (no model, unknown map, not enough matches on the map, no zone, no respawn) instead of staying empty
- **Respawns rely on the film alone** — a match whose film could not be read has no respawn reading, rather than one guessed from the gap between a death and the next life
- **Old uncompressed replays are no longer read** — a replay stored as a plain `.json` file by an old version counts as missing, and nothing is deleted from your disk. Only the 64 most recent matches get their replay rebuilt on their own (a few at each synchronisation, while the film is still available); for an older match the replay page says there is no 2D replay, and the app offers no button to generate it. The compress step and the `levelup replay compress` command are gone, and so is the `LEVELUP_SYNC_RESOLVE_ASSETS` setting (names are always resolved)
- **Squad: a truer pace** — kills, deaths and assists per minute in the Squad no longer count matches that have no recorded duration, which used to push these rates up
- **Three ways to watch a replay** — icons at the right of the playback bar switch between Standard, Cinema (T key) and Full frame (F key). Changing layout does not reload the map or the feed. Cinema uses the whole width of the app; Full frame covers the browser window, without the app around it, and Esc brings you back. The browser's full-screen button stays its own button, and the F key now opens Full frame instead of the browser's full screen. Each new match opens in Standard
- **A new Standard layout** — the page keeps a comfortable width, with the score at the centre of the header, the map on the left and a column on the right: the teams as rows (name, shield and health bars, weapon, grenades, equipment, kills / deaths / assists), then the feed. The row of the player you are watching unfolds to show their ammo, grenades and equipment charges. The playback bar and the zoom stay where they were
- **Player cards above the map in Cinema and Full frame** — a row of cards on each side of the score runs above the map, across the whole window: shield and health in two bars, weapon, grenades and equipment, with the player you are watching highlighted. The last five eliminations sit over the bottom left of the map (switch "Elimination feed" in the "View" panel), and the playback bar fits on one line, with a compact timeline showing the eliminations and which team was ahead. When the window is too narrow for the row, the teams move to the right-hand column, as in Standard
- **Big matches stay readable** — with 12 players per side, the cards become compact, two players per slot, showing the name, shield and health; the weapon, grenades, equipment and kills are one click away, in the player's card
- **A tidier feed** — one line per elimination: time, place, killer, weapon, victim, then medals. The place is now where the victim was, not the killer. The assist and the flag carrier appear when you hover a line. Medals now come from the replay itself; a replay that does not carry its medals shows none until it is regenerated
- **A much fuller player card** — click a player to open their card. In Standard it replaces the right-hand column (a selector switches player, "Teams" goes back); in Cinema and Full frame it opens in a window under the card you clicked, without pausing the replay, and the player's dot is ringed on the map. It shows the state at the moment you are watching (shield, health, weapons, grenades, equipment), then what the player has done since the start of the match: KDA, streaks, headshots, perfect kills, respawns, life length, shields lost, score and rank. Below: kills by weapon, with a bar in the colours of the weapon classes, shots and damage, grenades thrown, pickups, equipment by family (taken, used, lost), medals, match totals and moves (sprint time, jumps). Values marked "estimate" are estimated from the film, not official totals, and a value the replay cannot establish is left out rather than shown as zero
- **A camera menu in the playback bar** — in Cinema and Full frame, the "Camera" menu follows a player (or "None") and picks the viewpoint. Follow no longer stops when you close the player's card
- **The map turns by itself** — when no orientation is saved for a map, it turns a quarter turn on its own when that gives it more room on screen. "Auto" joins the "Orientation" choices in the "View" panel, and a "Rotated map" button in the playback bar puts the map back upright. A saved choice is kept. Tactics and Terrain occupation turn the map by themselves the same way, on their own area
- **Equipment dropped on death counted properly** — on the match page, the "Equipment use, by player" grid undercounted the equipment players dropped when they died: it is now credited to the player who died, so the "Dropped" parts of the grid grow and the "Kept without use" parts shrink accordingly
- **A Relief background for the maps** — a third background, beside "Plan" and "Rendu", shows the terrain from above: lighter when higher, shaded, cut to the playable area, with optional relief lines (height breaks, contour lines). Inspired by OpenSpartan Cartographer, by Den (MIT licence).
- **One floor at a time** — in the replay, Tactics and Terrain occupation, pick a floor (or "All", or a height) and the others fade; in the replay, "Follow the open player" moves the cut with them.
- **Markers readable on every background** — each marker gets a dark band edged with a light rim, so it stands out on Plan, Rendu and Relief, in the four colour palettes.
- **Live Fire, complete** — its background is redone from the game's navigation mesh: it gains its wall plan, its Relief and the walkable areas that were missing.
- **Reloads and movement time in the player card** — the "Gestures" section gains "Movement, total time" and "Reloads", shown only when the film has read them, with "estimate" or "minimum" when it did not show everything
- **Headshot and perfect icons in the feed** — an elimination line shows a headshot icon and a perfect-kill icon, read from the game's own counters
- **Eight more objective events in the feed** — kills of a flag returner, kills while returning or carrying the flag, kills of a stronghold defender or attacker, kills of the enemy VIP, VIP assists and kills as the VIP; the feed filter covers them and the hover tip of a line lists them
- **Objective rings only for objective actions** — on the map, rings open for captures, secures, grabs, returns, steals and detonations, no longer for an objective kill
- **Turrets follow their vehicle, more shots read** — a mounted turret is attached to its vehicle, and the shots are read in greater number
- **Truer scores** — when the film shows more points than can be explained, the card shows neither a score nor a rank at the instant; scores are right in Big Team Battle on an older game build, and a false flag carrier in Big Team Battle is gone
- **Kickoff read on the game clock** — the start of a match falls 0.3 to 0.9 s earlier than before, and the time played follows
- **Replays generated two to three times faster** — the film decoder moves to v1.6.1: reading a film takes half the time on one thread and about a third on four (13 reference films in 71.6 s before, 35.8 s on one thread and 27.8 s on four). The desktop app and the development machine use four threads, a hosted server one. Replays now carry more of what the film holds (speech lines, gestures, health and shield by life, weapon in hand, ammunition, projectiles that stick, equipment pads, a penalty for a suicide or a betrayal in the personal score curve); the speech lines and the gestures are shown (see below), the rest is not shown yet. A replay weighs about 45 % more, so every replay is regenerated once.
- **Update, for the operator** — on the first start of the version, two schema steps run (the highlights written twice are removed, the shield-medal view is rebuilt), the kickoff of every match is caught up, then the ratings of every player are recomputed; the replays are regenerated with decoder v1.12.2 (schema 157) before that first start. Then, with the server stopped, `levelup backfill-usage-summary` is run again, followed by the recompute of the citations (`levelup backfill --gamertag <player> --citations-recompute-all`), `levelup backfill-lead-share --force --match <ids>` for the matches whose registered duration is wrong, and `levelup backfill-killsource`, which recomputes the share of lives "off radar" and needs the films in the archive. Before deploying, check the "archive films" setting of the hosted site (see "The hosted site no longer archives films by default")
- **Per-film weapon accuracy removed** — the old computation, never shown on screen, is gone
- **A player who leaves is no longer shown dead** — in the replay, a player who quits the game no longer gets a "death" line in the feed; their card and tile say "left the game" from their departure to the end of the match. A player who died and then left keeps the death line
- **Pickup icons** — a pickup line of the feed shows an arrow rising from the ground for a weapon, the same with a star for a special weapon, a crate for equipment, and a crate with a star for equipment that changes the game (overshield, active camo)
- **"Solo" and "Follow" no longer contradict each other** — choosing "Solo" on a player stops following another one, and following another player lifts "Solo". The viewpoint starts from zero on each match, and leaving Full frame also leaves the browser's full screen
- **A card row that no longer flickers** — near the window width where the row stops fitting, it no longer flips back and forth between two layouts, and the Auto orientation no longer depends on the previous match nor changes during a video export
- **A thin playback bar at Full frame** — the bar sits over the bottom of the map, thin and translucent while playing, and grows back on pause, on hover, with the keyboard and right after a key press. When the window is too narrow, the bar goes on two lines instead of squeezing the timeline
- **Replay corrections** — square playback buttons, capture and export without their capsule, the card window under the top of the map, the Standard laid out as one block, tighter margins at Full frame, the feed lines of the followed player lightly tinted, the Cinema bar under the map, and Follow / Solo / Hide in one segment
- **Headshots from the game's own counter** — the "Headshots" line of the player card shows the game's counter, with no "out of N measured"; the line is left out when the film does not give it
- **A more accurate player card** — a life that ended before the kickoff no longer counts as a respawn, "Shots and damage" shows one line per weapon, a grenade's fallback name is translated, and the tile tooltip and the card show the same score
- **One kickoff per match** — each match has a single kickoff, the same on every page: play time, per-minute rates, Dominance and replay agree. The first start of this version brings the matches already stored up to date and recalculates the ratings, so some play times and ratings may shift slightly (median 8 seconds)
- **Background downloads respect token sharing** — the catalogue and the films downloaded in the background use only the sign-in of players who accepted sharing; with none, nothing is downloaded
- **A more reliable on-demand replay** — the "Generate replay" button is no longer offered when it would fail (sign-in to renew), a request interrupted by a restart is checked again, and a match that has just ended, whose film is not published yet, says "film not yet available" instead of "film gone"
- **Squad: a gap rather than a zero** — a teammate with no known figures leaves a gap in the per-minute chart instead of a zero
- **The Spartans' spoken lines** — in the replay, a text bubble appears over the Spartan who speaks, with a voice icon; the lines also join the feed (a "Voice lines" filter) and the voice plays when the replay sound is on. Only spoken lines are shown, not cries, grouped in five families (enemy spotted, shields, squadmate down, praise, others) and filterable by how often they occur (all, without the most frequent, rare only). The text follows the language of the interface: French in French, English everywhere else. The voices are French for now: the English lines show without a voice, and the English voices are still to come. Only matches played on recent game versions carry these lines
- **A rebuilt "View" panel** — five sections (Players, Map, Objects, Feed, Sound). The presets (Full, Combat, Movement, Objective) are starting points, not closed modes: change a setting and the preset reads "modified", "Back to…" restores it, and "Save as my view" keeps your settings under a name (three views at most). You choose which view opens with each replay, or tie a view to a type of game (with flags, a skull, a VIP, a bomb, zones, or without objectives). Up to five settings can be pinned to a quick-access row. A preset never changes what Tactics and Terrain occupation show, and the preferences you had saved are carried over. On a player's card, "Take the point of view" watches from that player; the menu now says "Camera: follow" and "Point of view"
- **Distances in real meters** — a game unit is 3.048 m, and the distances read from the film were shown as if they were meters. Weapon range, kill distances and records, range roles, Tactics and the replay's off-screen arrow now show real meters: every distance is about three times larger than before. In Tactics, the radar range is now compared in the same unit as the distances: the radius that was applied was about 55 m and is now about 18 m, so more deaths count as "isolated" and the figures "within the radar" change
- **Map control: the share of lives off radar corrected** — it was underestimated. It is recomputed on the next pass over the matches, which needs their films; until then, and for a match with no film, the previous value stays shown
- **Hills in order, in King of the Hill** — a tag on the replay map writes the hills played so far (Hills A › B › C), and the next one once the sequence has shown a full cycle
- **More gestures in the player card** — melee strikes, primed throws, crouches and jumps join the "Gestures" group, as minimums when the film does not show everything
- **Bots count as antagonists** — in the replay, the nemesis and the bully target can be a bot: its eliminations and score actions are now read from the film
- **Kills tied to the objective, on the match page** — the Objectives section gains columns: flag carriers and returners killed, attacking and defending kills on zones, skull carriers killed, VIP assists
- **A tidier "Teammates impact" table** — the per-session block no longer appears when the player's allied team could not be read, and each match column keeps a minimum width, the table scrolling instead of squeezing them
- **A stable order for encounters** — in the team tab of the match page, matches in common are no longer reordered between two visits
- **Highlights no longer written twice** — eliminations, deaths and medals written twice on 172 matches are removed at the first start, and the "Forced annexation" citation counts a zone capture once per player and instant (in Strongholds only)
- **"Film absent" no longer wrong** — matches marked "film absent" although their film is archived (34 on the development machine) are taken up again
- **Right kickoff and Lead share on matches with a wrong registered duration** — a match registered at 21 s for 7 minutes played refused its true kickoff; the window now follows the longest time played, and Lead share is measured on the same window. The play time of about 35 matches (some 550 players) that an earlier calculation had already shortened is NOT repaired by this version: those matches need their statistics fetched again
- **Shield medals, three corrections** — two kills at the same instant no longer swap places in the feed, a match whose feed or teams were not read no longer gets its Revenge and shield revision, and an inherited Revenge medal no longer comes back on a match where none was found
- **A server that starts faster** — it no longer waits for the Xbox accounts to be resolved before opening: they resolve in the background and join the sign-in pool as they are ready
- **The hosted site no longer archives films by default** — the frag calculation now follows the "archive films" setting, off by default on the hosted site; the desktop app archives as before. A value saved in the settings always wins
- **Quieter alerts** — the "no match arrived for a while" alert rings once at its threshold then every 48 cycles, and no longer when a match came in another way; the warning that no account has accepted token sharing goes out once per episode
- **Administration: replays by schema version** — the overview counts, per game, the replays stored at the current schema, at an older one, and unreadable

**v8.2.3 — New matches keep arriving when Halo is rate-limited**

- **New matches no longer wait for the older history** — on the hosted site, a "too many requests" answer from Halo while an older history was being read stopped the automatic sync of that player. New matches now arrive first, and the older history resumes on the next cycle.

**v8.2.2 — Older matches come back on automatic sync**

- **The older history is caught up** — the automatic sync fetches older matches too, up to 200 per pass and one pass every 10 minutes, back to the first match, for Halo Infinite and Halo 5. After that only new matches are fetched. Custom games are not synced.
- **Sync now, and see where it stands** — Settings › Data & Media has a "Sync now" button and, per game, the history state: complete or catching up, recorded matches, oldest match, last and next pass.
- **No more skipped matches** — a match played just before one a teammate already synced is no longer skipped.
- **Windows app: films follow** — the films of caught-up matches are processed pass after pass ("Analysis in progress"); the history shows as complete only once they are up to date.
- **Closing the app mid-sync no longer blocks anything** — sync resumes on the next launch, with nothing lost or duplicated.

**v8.2.1 — The film read more completely: medals, scoreboard, presence and bots**

- **Every medal named** — the 157 medals of the game are read from the film with their real names. The replay does not show them yet
- **A right scoreboard for every player** — each line of the end-of-match scoreboard is tied to the right player, on matches with several rounds too, and the counters of every seat are read (more than eight players). The replay does not show these counters yet
- **Exact presence of players** — who was in the match, and when they arrived and left, is read from the game's own lists: a player who joined late is no longer shown before they arrived
- **The right place for late arrivals, and named bots** — when bots fill a match, a player who joins takes the seat they really had, and the bots keep their names
- **A death with no known cause is now marked** — on the replay map, the "Deaths" layer now puts a cross wherever the film shows a player dying, even when it does not say from what: the player lets go of their body, or their respawn countdown starts. An end of round, which closes every life without a death, is still not marked. A replay generated before this version keeps its crosses as they were.
- **Respawns read from the film** — the Tactics view now knows a respawn from what the film says (the player lets go of their body, or their respawn countdown starts), no longer from the gap between two lives. A round start is no longer counted as a respawn. A replay generated before this version keeps the estimate from the gap.
- **A see-through "Plan" background** — the "Plan" background no longer sits on a white rectangle: around the playable floor and in its holes (rocks, pillars), the page shows through, as with the rendered background
- **Challenges with no measured start** — a challenge whose starting window has no measured match shows a dash instead of "0.00", and Halo 5 challenges on the Objective axis are no longer reset when the scores are recomputed

**v8.2 — A fuller replay, truer map backgrounds, Lead share, new match charts and compressed replays**

**The replay**
- **A feed you can filter** — the feed title opens a menu: All, Kills, Objectives, Weapons and power-ups, Vehicles, Medals, Assists. Objective actions appear as banners, weapons picked up from the ground join the feed, and a filter with no line in the match says so instead of staying empty. Your choice is remembered
- **Click a kill** — playback pauses at that moment, and the killer and the victim are highlighted on the map with their names and the weapon
- **The zone of the kill** — each kill in the feed shows the map zone the killer stood in, when the map names one
- **A "View" button** — in the corner of the map, four layer presets (Full, Combat, Movement, Objective) and a panel gathering effects, heat, dot colour and sound. The Settings button leaves the playback bar
- **A player card in a panel** — a click on a card replaces the feed with their end-of-match totals (accuracy, damage, score breakdown, objective, weapons), with Follow, Solo and Hide. Esc closes the panel
- **Solo and Hide on the whole map** — Solo and Hide on a player card now apply to everything that belongs to that player on the replay map (death effects, placed objects, dropped weapons, vehicles, carried objectives, the heat map). A kill belongs to the killer and to the victim alike, except the death cross, which follows the victim alone. The scenery stays shown, and so does anything whose owner is unknown. No replay to regenerate
- **The film read more faithfully** — positions are read at the right widths on maps with several regions, and object types and the Spartan's abilities are recognised more rigorously: a regenerated replay gains in precision
- **Fixed turrets, bots and places of death** — a fixed turret is recognised as such, stray tracks are no longer shown, the bots of a film without a kill feed keep their names, and kills that had no location get one
- **Game icons for grenades and abilities** — the replay thumbnails come from the game's own interface sheets, in line art for grenades
- **Destroyed vehicles** — the feed and its "Vehicles" filter list every vehicle destruction ("Ghost destroyed", or "destroyed: Ghost" when the destroyer is known), with the player aboard in brackets, or their number when there are several. Players who died with their vehicle are read from the film; a player ejected then killed, or killed just before the vehicle, is not counted. Destructions appear in a regenerated replay
- **Postures and ground weapons read more accurately** — a sprint or a climb no longer stays open after the player's death, and a ground weapon is more often tied to the player who picks it up
- **Map backgrounds held by the navigation mesh** — the backgrounds are cut to the outline of the area that is really playable, native and Forge maps alike: decor out of reach, the Forge canvas floor and water outside the map disappear. The reference floor comes from the game's mesh, and a new "Wall plan" layer draws the walls as vectors between the background and the zones (switch in the "View" panel, on by default, available for 111 backgrounds out of 114). Live Fire has no mesh: its background stays as before
- **A "Plan" background** — in the "View" panel, "Background: Render / Plan" swaps the rendered map for a clean plan of the playable floor, tinted by height (dark and cool at the bottom, light and warm at the top, readable with colour blindness), with a shadow on each step and dashed edges where an upper level covers a lower one. The choice applies to the replay, Tactics and "Terrain occupation"
- **A map you can turn** — an "Orientation" setting in the "View" panel turns the map by quarter turns, clockwise, and remembers it for each map. Tactics and "Terrain occupation" read the same orientation and the same wall plan
- **Replays at 30 frames per second** — movement is smoother, position, aim and shield included. A replay generated at 10 frames per second is recognised as "to redo" ("stale cadence"): in the Windows app, a banner offers to regenerate it, and nothing starts on its own
- **Vehicle destructions, completed** — the "destroyed" feed line carries the icon of the weapon that destroyed the vehicle, and the brackets say "(N killed with the vehicle)" when players died with it
- **Spawns, deaths and killers on the map** — three new layers, grouped under "Lives" in the "View" panel: where each life began (a hollow drop pointing where the player looked), where each player died (a cross), and where the killer stood (a hollow triangle with a line to the victim). Show everyone, your team or the followed player, over the whole match or up to the current moment, older marks fading. "Combat" turns on deaths and killers, "Movement" the spawns. Nothing to regenerate. Deaths with no killer are marked only when the film says what caused them: a death without a known cause is not marked, because at the end of a round the film closes every life without a death and nothing tells the two apart.
- **What was taken, at a glance** — in the replay feed, a weapon or power-up pickup carries an icon for what was taken: a rack weapon, a power weapon (marked with a star) or equipment (a shield), like the colours of the pads on the map.
- **The objective game, in the replay feed** — a frag on the flag carrier is marked "Carrier" instead of taking a second line, and a capture names the players who helped. The feed now also tells the end of each round with its score, who picks up and loses the skull in Oddball, and when the hill changes team in King of the Hill. All of it is under the Objectives filter.
- **Cleaner player cards** — the small "sel. ?" text, cut off on the card when the player carries two kinds of grenade and the film does not say which one is in hand, is gone; the information moves to the tooltip of the grenade cell ("Grenade in hand: unknown").
- **The direction of shots** — the direction of each shot follows the shooter's real aim; it was wrong on most shots
- **Vehicles and on-board aim read more accurately** — vehicle tracks are denser, and the on-board aim no longer has outlier readings
- **Faster regeneration** — regenerating replays is faster on big matches (about 15 to 25% less time), with no change to what is displayed

**Tactics**
- **Respawns: "Start" or "All lives"** — a new switch next to the respawn filter. "Start" (the default) is what Tactics always showed: where you begin the match. "All lives" counts every time you appear, at the start and after each death, and groups those places into respawn spots. Choose one of those spots and the "Routes after respawn" reading only shows the way out of the lives that started from it; the list of a clicked zone also follows the respawn spot chosen under "Start"

**The match view and Lead share**
- **Two charts in the Timeline tab** — "Score gap" and "Numerical advantage" (players alive, bots included), drawn as areas around zero in the team colours. With more than two teams the comparison is against the best opposing team; without a replay, the card says so
- **Lead share** — the share of the match time spent alone in the lead of the score, with the number of lead changes. On the match view, in Sessions, Time series (by match, by month, by map) and Squad, for Halo Infinite. A dash replaces the figure when it cannot be worked out, for example in a mode where the score moves too rarely (flag, hill, bomb)

**Compressed replays**
- **Five times less space** — replays are stored compressed, with identical content: on a local collection, 3.6 GB become 0.75 GB. Older replays stay readable with nothing to do
- **Compression from the Windows app** — the replay update launched from the app writes them compressed, and also offers to compress the ones that can no longer be rebuilt

**Scores and statistics**
- **Per-minute stats in Trends** — a "Pace" group in the matrix (kills, deaths, assists, damage dealt and taken per minute, over the time actually played, so a long Big Team Battle and a short arena compare fairly) and two per-minute charts in Evolution, in the solo view
- **Damage per minute on Sessions, Time series and Squad** — damage dealt and taken per minute join the per-minute chart of Sessions (right-hand axis, also in the side-by-side comparison, on a shared scale), the per-minute chart of Time series (two curves on the right-hand axis) and the per-minute chart of Squad (two more categories on the right-hand axis); a match whose damage is unknown leaves a gap, never a zero
- **Scores are recalculated on their own at the first start** — nothing to do. Performance scores (0 to 100) of the objective modes move the most: measured on 684 objective matches (Flag, Strongholds, King of the Hill, Oddball, VIP) of tracked players, the median change is +0.6 point, nine matches in ten move by less than 12 points and 32 % change tier (35 / 50 / 65 / 80) — Flag 36 %, Strongholds 32 %, King of the Hill 23 %. The performance scores of the other modes do not move. LUSR scores are recalculated too: a match the calculation could not resolve finally gets a score, and as each score depends on the previous ones, most of those in your history move. The Efficiency and Resistance figures (a Spartan's life is now counted at 229 points instead of 225, the value measured on 1 614 replays) shift by about 2 %
- **A new performance score on objective modes** — in Flag, Strongholds, King of the Hill, Oddball and the other objective modes, the score now weighs your share of your team's objective (captures, zones, skull) and of its support (returns, secures, carriers and returners downed), compared with your own habits in the same mode, the more so as you do a lot of it. A player who carries the objective with few kills is no longer marked down for it; a player who only fights, with nothing for the objective, can lose a few points. Scores in the other modes keep their calculation
- **The Objective axis of radars and profiles, aligned** — on the match view, the Objective axis of the radar now reads that match alone: your share of your team's objective, taking and support included (escorting, returning, downing carriers), from 0 to 100 (50 for a fair share), with no comparison to your history. The participation profiles (Ascension, Sessions, Squad) count support the same way and average that score over the matches, and campaign goals on the Objective axis can now progress. A match you did not finish does not count in the average, and on the Squad radar the axis is shown only when every selected player has a measured score (otherwise it is hidden for all, never shown as 0). Challenges already started on the Objective axis restart from a starting point measured the same way as the follow-up.
- **Net FDA in Solo versus Squad and in behaviour alerts** — FDA is read as kills plus a third of assists minus deaths, per match, rather than as a quotient; the formula in Help is corrected in every language, and the losing-streak alert is judged on a drop in FDA points
- **Behaviour alerts in your language** — eleven sentences written in French by the server now go through the language catalogue
- **Win probability removed** — an abandoned statistic, removed from the Synergies and Progression tables and from the match detail

**The Squad**
- **Grouped or isolated, as a heat map** — each life lands in a cell (distance to the nearest teammate × kills in the life), with the four quarters, the radar range and one dot per player; the section is renamed "Grouped or isolated"
- **Range roles as a ribbon** — one row per player, one column per match, coloured by role (Front line, All-rounder, Sharpshooter), read over the last five matches: a column reads as the squad composition of that match. A cell stays empty for the first four matches of a player (the five-match window is not complete yet) and for a match with too few kills to count; hovering it says which
- **Rank in bands** — one band per player at the same scale, the curve in the player's colour only, a filled triangle when the rank holds or goes up, a hollow one when it goes down (a plain dot when the change is not available), and the rank at the end of the session with its gain on the left. A rank is only compared within its own chain: when the session mixes several (ranked CSR, one LUSR chain per playlist group), a row of buttons above the graph picks one, with its number of matches, the most played by default; the gain and the scale are computed on that chain alone. Close ranks no longer overlap
- **Assists as a flow** — "Assister: sets up the kill → Finisher: completes the kill", on the Squad and on the match view, with sentences that always name the assister first

**The interface and the Windows app**
- **Accuracy records are recorded again** — a match's accuracy was read as a percentage where a ratio was expected, so no new accuracy record could be set; existing records are converted at the first start
- **No more lost career snapshot during the score recalculation** — the career save now waits for the recalculation instead of giving up
- **A clearer sign-in failure** — when Halo's services do not answer during a sign-in with a code, the message says so and asks to try again later, instead of showing the message given to an account Halo refuses
- **Sign-in through the browser says what went wrong** — on the website as in the Windows app, the sign-in now says when Halo's services do not answer (try again later) and when Halo refuses the chosen account, instead of a single "try again" message
- **A home page that says where the sync stands** — a player with no match yet no longer reads "Sync in progress" by default: the page asks the server and says whether a sync is running (including an automatic one, and after a page reload), waiting for the sign-in, paused, failed (with the cause) or finished without any match. It offers to start or retry the sync only when that is possible: not during the five minutes that follow a manual sync (the remaining time is shown), and never on the profile of another player. The sign-in invitation only appears on the profile of the signed-in account, a job of one game no longer shows on the other, and when the server cannot answer the page says so with a "Try again" button instead of staying empty
- **The app version in feedback reports** — feedback sent from the Windows app now carries its version
- **The Windows app tidies its database at start-up** — when replay data has piled up, it is compacted before the app opens (about ten seconds, once in a while); a copy is made first
- **A much shorter start-up log** — repeated warnings during a recalculation are summed up in one line, Halo service outages (leaderboard, catalog) in one line per pass, and rate limits lowered to an information line
- **A more compact sidebar** — the foot becomes a row of icons, folded it keeps a "More" menu, and a tooltip opens on focus only when the focus comes from the keyboard
- **Tooltips visible when you share your screen** — the tooltips of buttons, icons and markers are now drawn by the app itself: a listener on Discord or Teams sees them when you share the window, which the system tooltips did not allow
- **A sliding references pane** — maps, weapons and medals open from the side, with a pinned mode
- **A "Browse" button** in the Windows app settings to choose a folder
- **Cleaner updates** — the old interface files are removed on update and on uninstall
- **Link previews in your language** — a link copied from the app carries your language, a bare link shows in English
- **One sort rule in the tables** — the administration tables, the crossed players of the Career and the Leaderboard sort by the same rule: first click in the column's own direction, then toggling between ascending and descending, missing values always last
- **Two charts that follow the accessibility palette** — the cumulative frag gap (Honours, Explorer) and the sequence tape change colour as soon as the palette changes, without reloading the page

**v8.1.3 — Signing in from your browser works on the Windows app**

- **Sign in from your browser** — on the Windows app, the return from Microsoft was refused ("Host not allowed") and the sign-in never finished. It now completes, and the app opens on your profile.
- **The code screen matches the website** — if you sign in with a code instead, the first-run screen now shows the "Copy the code" button and the same layout as the website; the "Saved" notice no longer lands on the explanation text when you change the film setting.

**v8.1.2 — Every match gets synced, and the Windows app starts syncing on its own**

- **Your whole history is fetched** — a first sync that stopped early (the app closed, a page lost on the way) left the older matches behind for good. The app now keeps going back through your history until it reaches the end, then returns to quick syncs.
- **The Windows app syncs right after you sign in** — a player who signed in after the app had started was never synced until the next start, and the home page kept saying "Sync in progress". The first sync now starts within the minute.
- **Squad performance per session** — the bar now reads the squad's performance of each match (the average of the members who have a score), as the match history table does, instead of your own score only; a session without any score has no bar instead of a zero.
- **Power-ups out of the rack weapons** — an overshield no longer appears under its technical name among the rack weapons of "Resource control, match by match".
- **Two charts set aside** — "Cumulative engagement gap" and "Cumulative damage balance" are hidden on Squad, Sessions and Time series while their format is reconsidered.
- **Shorter texts** — the note under a short objective evening no longer counts the previous ones, and the Microsoft notice in the footer stands alone.

**v8.1.1 — Scores settle after an update, and a shorter download page**

- **Scores are no longer recalculated at every start** — after an update changes a score formula, a match the rating cannot resolve could restart the recalculation at each start. It now completes once. That match gets no new score.
- **A shorter download page** — it now lists the installer and the server files. The files used by in-app updates are published separately.

**v8.1 — LevelUp for Windows, performance by map and by mode, map variants counted together**

**LevelUp for Windows**
- **An application you install** — Windows 10 or 11, 64-bit, no administrator rights. Your data, your sign-in and your films stay on your computer; updates are offered, never forced. The installer is not signed with a paid certificate, so Windows SmartScreen warns once at installation ("More info", then "Run anyway"); the download page explains it
- **Sign in with Microsoft in your browser** — one click, no code to copy; the app moves on by itself
- **A sidebar you can fold to icons** (`Ctrl+B`), an "About" window with the version, the licences and a button to check for updates, and the maps, weapons and medals open in a pane beside the page
- **Game mode** — while Halo Infinite is running, nothing heavy runs in the background; your matches are synced when you close the game
- **Windows notifications, a notification-area icon, start with Windows and a task that keeps your sign-in alive** — in Settings, Application tab, all off by default
- **An automatic backup to a folder you choose, the move from the site to the app, and a diagnostic report** in one click, with no token or password inside
- **Your language and your time zone** are taken from Windows at the first start
- **The same header on every section but the home**, on the site as in the app, a "Download LevelUp for Windows" page and the Microsoft notice in the footer

**Also in this version**
- **Performance score by map and by mode** — on the Summary, the "By map" and "By mode" charts carry a curve of your average performance score (0 to 100, right-hand axis) over the result bars; each point takes the colour of its tier
- **Map variants counted with their base map** — "- Ranked" and "Heavies" variants now count under their base map in every per-map statistic: Tactics, Explorer, Summary, Squad, Time series and the home page. The replay and the match view keep the name of the variant actually played
- **The map filter brings back the variants** — on the Summary, the Squad and Teammates, as it already did in the Explorer
- **The Explorer briefing keeps its cards** — a filter too narrow to compare now shows the card with the reason instead of dropping it; under 10 matches everything stays, with a warning on the Matches tile; on smaller screens the tiles split into even rows
- **Halo 5 modes everywhere** — the Summary's "By mode" chart, empty for Halo 5 until now, lists your modes (Slayer, Capture the Flag, Strongholds...)
- **Names in your language, everywhere** — map, mode, playlist, weapon and medal names and the texts written by the server follow the language of the interface on every page; switching language reloads all data in the new language, and the CSV export is written in the language of the page
- **Halo 5 names** — in French, some names that used to stay in English now appear in French; in English, the maps and playlists that showed no name now display it
- **Rank names in your language** — "Gold VI" rather than "Or VI" in English, "Diamant IV" rather than "Diamond 4" in French, on every page; challenges created in English follow the interface language too
- **Threat sensor, seeker, shroud screen and repair field back on the replay map** — drawn where they land, for as long as the film says they last
- **Drop wall and shroud screen last as long as the film says** — their end is read from the match instead of a flat duration
- **Translations in administration** — the form offers one field per language; the application is ready for more languages
- **"Exclude BTB from the career ranking" removed** — the option had no effect
- **The media library follows the disk** — renaming, moving or deleting a capture in the file explorer no longer breaks the gallery, and deleting from the app sends the original to the Recycle Bin
- **Equipment received at respawn shows on the replay** — effects, sounds and counters, and players who stand still stay visible until they die
- **An excluded match leaves the career graph right away**, and new citations arrive on their own at startup
- **Smaller Windows updates** — the app and its resources update separately, so a new version usually downloads about 30 MB

**v8.0 — 2D replay, the Theater film decoded & a Tactics tab**

The biggest release so far. Halo records a film of every match; until now the app never opened it. It does now — and a match can be watched again from above, second by second, with everything the film knows written around it: who killed whom with what, at what range, who held the flag, who took the power weapon, who wasted the equipment they were carrying when they died.

**Watch your match again, in 2D**
- **A replay page for every match** — all the players move on the real map background, under their own names, from kickoff to the final whistle; play, pause, jump 10 seconds back or forward, and pick a speed
- **A playback bar with tracks** — You, Allies, Dominance and Media on one timeline, with round pills and the score of the round in progress above the field
- **The kill feed follows the cursor** — killer, weapon, victim, medal, and the assist with its damage share whenever the film measures it; a death nobody is credited for says so instead of inventing a killer
- **One card per player** — weapons carried, grenades, shield, active camo and overshield, grappling hook, time spent dead, and a watermark while the player is carrying an objective
- **Layers you switch on and off** — aim cone, trail, shot and kill effects, heat map (time spent or eliminations), weapon spots, weapons left on the ground, deployed equipment, dropped objects, vehicles, named zones, and the live objectives: flag, skull, hill, strongholds A/B/C, bomb, VIP crown
- **The game's own sound** — 177 sounds taken from the game, muted by default, filtered by category
- **Zoom and framing** — wheel, keyboard or a directional pad; the canvas takes the whole block and zooming never crops the map
- **Capture and record** — a PNG in one click, or a video of the replay with its soundtrack, encoded away from real time so the file is clean whatever your machine was doing
- **You get in from everywhere** — the match view, the home tiles, the Explorer and the Tactics tab
- **The Spartan's movement, at the instant** — the player card says when a Spartan is crouched, sliding, clambering or sprinting, read from the film itself; the jump, which the film does not write, is shown as derived and labelled so
- **Vehicles, seat by seat** — who sits where is read from the film, a vehicle points where it is actually heading, a turret shot goes where its gunner aims, and the map shows when a vehicle comes back at its spot
- **Captures in the right colour** — a zone fills with the colour of the side actually pushing, neutral bases included, and a flag on the ground shows its return gauge ("Return N %")
- **Busy matches read more completely** — on the densest matches the replay now follows far more of the film, so movement that used to be lost shows up
- **A clearer field** — mode objectives stand on their floor like the players, with a "Mode objectives" switch and its help; vehicles are larger, with redrawn sprites and weapon flashes of their own; markers keep a readable size at every zoom level; base sounds follow the action, and the score tick keeps time with the game clock
- **Video export in standard formats** — 1080p or 720p, with the framing of your choice when the map is zoomed

**What the film knows, and the API never said**
- **The weapon behind every elimination** — read from the damage source in the film instead of being guessed from the scoreboard, including the deaths with no firearm at all: repulsor, fall, the environment
- **Where people die** — kill and death positions on the map, and "Where it plays out" on the match view
- **Engagement range** — low range (p10), median and high range (p90) per weapon, plus the signed height difference: the gun you win with up close is not the one you win with across the map
- **Weapon levels** — pad pickups split into starting weapons, map weapons, power weapons and power-up pads. What a spot is worth comes from the map, never from the weapon's name: the same Hydra is a map weapon on one map and a power weapon on another
- **Net flag grabs** — juggling folded into a 1.5-second window, so picking your own flag back up twice in a second counts once
- **Assault** — bomb plants, defuses, carriers killed and the rest of the mode's statistics
- **Rounds are counted as rounds** — on modes decided by rounds, the score shown is the number of rounds won and lost; the API's point score is kept alongside because on those modes it can hand the advantage to the side that lost
- **Support** — the assists between teammates, on the Squad, on the Sessions and over time on the Timeseries
- **Range against your lobby** — your kill range, read against the whole lobby of each match rather than against the playlist: range roles
- **Distance records by weapon** — your longest measured kill with each weapon, on the Synthesis
- **Starting weapons read right** — a weapon picked up in the first seconds of a life no longer counts as a starting weapon

**Equipment: used, kept or wasted**
- **The three outcomes of every piece of equipment** — used, kept without ever using it, or dropped when you died, family by family
- **On the Sessions and the Timeseries** — your items against the rest of your side, family by family
- **Charges are visible** — a deployable shows how much of it is left before the first use

**A Tactics tab**
- **One screen** — the maps you play on the left, the map plan in the centre, the zone you pick on the right; the map you play most opens on its own
- **Seven readings on the map plan** — where you die, where you kill, your kills − deaths balance, where the wins and the losses part ways, where you spend your time, the routes you take after respawning, and where you die alone
- **Zones with their in-game names** — the hottest one is picked for you, and its mini-tiles say what happened, with which weapon, alone or near a teammate, and how the match ended
- **Straight to the replay** — every mini-tile opens the replay at the exact second, and the match view's "Ground occupancy" opens the tab on that match's map

**Squad, sessions and progression**
- **The shapes you keep** — the objective cards: the balance of power by mode family, and each player's share of their side's objective
- **Per-match cadence** — every usage number is now a number per measured match, not per minute
- **The exchange in six cards** — assists as stacked bars, player-by-map with a single legend, medals last
- **First kill / first death, ranges and usages** on the Timeseries page, objectives trimmed down to what the mode actually offered
- **New badges** — "Thief" (the most kills stolen from a friend) in the Squad impact matrix, "Scuttled" and "Selfless" on objective modes when the score and the kills tell opposite stories, and "Lackey / Boss" roles on the assist charts
- **Assists exchanged with each relation** — a column in Relations, a "Duo partner" card and an "Inner circle" card
- **The Timeseries "Usage" tab becomes your Map control** — the Squad's Map control read over your solo matches: what your side took (power-ups, special weapons, rack weapons), how it moved over the period, map by map, your share of the pickups, what they were worth against the opponent, whether you die near a teammate or alone, your share of the objective, and what you did with the equipment you picked up; the Payback card and the engagement height leave the page, and the cumulative damage balance is on the Timeseries Summary
- **A "Map control" tab on the Squad** — who took what on the map, camp against camp: the camouflage and overshield bonuses, the special weapons of the power pads and the rack weapons. You see the balance of the evening and how it moved over the session, who in the squad took what, match by match, what your kills owe to those resources, how well you fare against the opponent with them, and how tonight compares with your usual evenings. It replaces the old Squad "Usage" tab (old links land on it), and the cards it used to hold moved to Contributions and Dynamics.
- **"Grouped or isolated"** — in the Map control tab, one dot per life: how far you were from the nearest living teammate (in radar ranges) and how many kills that life brought, split into four quarters so that the isolated lives that cost you are easy to spot, plus the share of your lives by placement. Measured for each match as it is synced. The "Unanswered kills" cloud leaves the Synergies tab; the Payback card stays.
- **Sessions in four sections**, and a side-by-side comparison in shared rows that stays readable when the drawer opens
- **The Sessions page becomes the Map control of your evening** — your kills and tools, what your side took and how it moved over the session, match by match, what those resources were worth against the opponent, whether you die near a teammate or alone, your share of the objective and what you did with your equipment; in the comparison drawer every card sits on the same row on both sides, in a compact view in percentages. The Payback card leaves the page; on Halo 5, Support received is now shown
- **Squad intensity against your real team and the lobby**, and a filter bar that no longer replays every chart's animation on each click
- **Explorer and Head-to-head** — the briefing shows the favourite weapon of the selection and the kill range of the player you scout; the Head-to-head gets a weapon profile: kill share by weapon class, range by role, top 3 weapons
- **The home match tile** shows how many of your kills a teammate assisted
- **Much shorter loading times** — the first opening of the Squad page drops from 194 seconds to 2.6; the Synthesis, Sessions, Timeseries, Career and Home pages load faster too, and a long request is no longer cut off and replayed

**Match view**
- **One card template for the whole page** — the three tables that were hard to compare became charts
- **Score over time, per mode** — a round-based mode no longer draws a points curve that contradicts its own result
- **Distance per weapon** (melee left out) and frag distribution in two levels, next to the tools you killed with
- **A "Weapons and terrain" tab that reads the Map control of the match** — what your team took and what the opponent took, item by item, who in your team took what, what those resources were worth in kills and against the opponent (and why a line is not measured when it is not), what each player did with the equipment, whether each teammate died near someone or alone, and a larger field occupation map you can zoom

**Maps, medals and media**
- **109 map backgrounds**, converted losslessly and served whatever the format, with Forge zones named 100 %
- **Named zones** — the official callouts of the map under the replay
- **The VIP medal "Clash of Kings" has a name and an image again**, and medal images are refreshed from the game's own catalog
- **Likes are per viewer** — your like is yours, not the account's
- **Media in the replay** — your screenshots and clips sit on their own track, at the second they were captured
- **Mode names read right** — playlists whose internal name is written the other way round now show their real mode
- **Clips play one after another** — opening the next clip in the viewer no longer breaks its neighbours

**A faster debrief, and an "Analysis in progress" that says what is missing**
- **The match you just played is analysed first** — it goes ahead of the history in the queue
- **"Analysis in progress" names the part** — on the home tiles and the match view, a match still being analysed says so, and says which part is being worked on or is waiting: the weapon behind each kill, the commendations or the replay
- **Commendations updated when the film arrives** — no more waiting for the next sync
- **Empty blocks say why** — when no match of your selection concerns a block, it stays on the page with its title and a sentence instead of vanishing; a block that cannot exist on a title is still left out
- **Numbers and tooltips in your language**, and tooltips that never leave the window

**Four new commendations, three of them read from the film**
- **"Tick Tick Boom"** — win Assault matches
- **"First Strike"** — earn the first kill of a match
- **"Wonderful Toys"** — pick up three or more weapons from weapon pads in a single Slayer match
- **"Almost Doesn't Count"** — kill an enemy Spartan with no shield left, and survive; the film tells the shield state at the instant of the kill, and the tiers run from 50 to 500. It is measured on the matches played since September 2025 whose film has been read
- **Recomputed when the film arrives** — a match whose film is read later gets its commendations updated automatically
- **Visuals in their place** — "Flag Secures" now uses Halo 5's "Defender of the Flag" emblem, "Skull Carrier Takedown" a skull in a ring, and the new commendations have their white version
- **The Commendations page follows the title** — Halo Infinite shows the commendations computed by LevelUp, Halo 5 the game's own

**Your tokens, your choice**
- **Token pooling is now a choice, player by player** — your sign-in is shared with the other players of the instance only if you say yes; without an answer it serves only you, and you can withdraw at any time in Settings > Synchronization
- **Terms of use** — a bilingual page, and a corrected privacy text
- **A free licence** — the code is now under the GNU AGPL-3.0 and the documentation under CC BY 4.0; versions published before 16 October 2026 remain under MIT
- **A security audit** — 29 findings closed: who can see or change what, sessions and sign-in, limits on uploads and costly requests, files and paths

**The replay, the Tactics tab and the demo**
- **Carried equipment, further** — a rift appears when it is laid, with its remaining uses and its sounds; the repair field plays its end sound again
- **The VIPs from the first second** — the first VIP of each team is shown from the start with a redrawn crown in the colours of its side, and the "Watch the Throne" medal has its name and image
- **Starting weapons dropped on the ground are hidden** — an option in the drawer shows them again
- **Named zones on 78 more maps**, Harvest included
- **Tactics: put the zone aside** — click it again, click on an empty spot or press Escape to clear the selection; every death shows its state and its sequence plays by itself; the tab opens with far fewer requests (96 down to 5)
- **No replay for Firefight** — the mode is not handled, so no replay is built or served for it
- **A richer demo** — a replay for every mode, plus a 4v4 match with several vehicles; what is added to the demo is kept from one release to the next

**Repairs**
- **The World ranking page works again** (shipped as v7.3.1) — the source pages it reads had moved, and the page was serving a stale ranking instead of saying so; it can no longer degrade in silence, and an empty ranking and a failed fetch are no longer shown the same way
- **LUSR** — a corrupted Halo 5 arena rating is fixed at the source, the reader corrected, and a purge tool added
- **The match view no longer dies for everybody** when a snapshot lags behind the query
- **A replay that cannot be read says so** — a film that has expired on Microsoft's side is filed as missing instead of being retried forever
- **Halo 5 and Halo Infinite no longer block each other's writes** — a write on one title could leave the other unwritable until the next restart, and writes stalled for minutes after a start while the catalogue refreshed
- **The sessions recompute says when it failed** — a Halo 5 profile was never recomputed; a failing player now makes the job fail, by name
- **Your first kills and first deaths on the profile** read 0 for everyone; they now count
- **Halo 5 figures no longer count the Campaign** — engagement, performance score, assists model, rating and sessions
- **A failed read is said on the match view** instead of being shown as "no data"
- **The Xbox sign-in asks for its code once**
- **A more complete replay** — the position of nearly every kill is found (killers without a position 1 476 down to 78), lives without a name go from 449 to 15, the King of the Hill score on Lattice is right, and arena matches are no longer "vehicles not measured"
- **A single rating path** — the old LUSR version is gone, and excluding a match no longer pushes the rating back

**The project**
- **A project footer** — the source, the licence, the feedback issues and a support button, with the non-affiliation notice
- **A bilingual privacy page**
- **The public demo carries no credential at all** — the seed switched from excluding known secrets to publishing only an explicit list of harmless fields
- **Friends belong to a player**, invitations work without a group, and an admin can close the instance and see every identity in one place
- **Copy the Xbox sign-in code in one click**
- **An empty block says why** — every chart card and usage block names the reason when it has nothing to show
- **Backups include the friend lists and Xbox aliases**

**Halo 5** — everything read from a film is Halo Infinite only: Halo 5 keeps its own pages and never borrows another title's data. Where a feature cannot exist there, the app says so instead of showing an empty tab.

**v7.3 — Overtime, first kill / first death & a repaired Achievements page**

**Overtime on your matches**
- **A badge in the match header** — a match that went past its regulation time is now flagged "Overtime", with the extra time played shown on hover
- **A pill in the Explorer** — the same flag appears next to the result in your match list, so overtime matches can be spotted without opening them
- **Your whole history, straight away** — the flag is worked out as the page is read, so it covers every match you have ever played; nothing to re-sync and nothing to wait for
- **Measured, not guessed** — the game gives no overtime signal, so the flag compares the time actually played against the regulation time of the variant played, with a safety margin
- **Halo 5 deliberately left out** — no regulation times are declared for it yet, and an undeclared variant is never flagged rather than wrongly flagged

**First kill / first death — a new chart**
- **One lane per player** — the first kills of each match are plotted above the line and the first deaths below, so a fast starter and a fast dier are told apart at a glance
- **Medians and advance window** — each lane carries its median first kill, its median first death and the bar between the two: the head start you usually have
- **Sorted by how early you open** — lanes are ordered by median first kill
- **On three pages** — Squad ("Dynamics" tab, after Intensity), Timeseries ("Progression" tab) and session detail, where it also appears in the session comparison panel
- **Replaces the old histograms** — the 10-second and 15-second bucket charts were unreadable and disagreed with each other; both are gone
- **A scale that holds** — one endless match no longer flattens everybody else's lane

**Halo 5 — Achievements page repaired**
- **The page opens again** — it answered with an error instead of showing your milestones
- **Section title always present** — the Achievements grid keeps its title whether it is loading, empty or in error

**Reading in your language**
- **Commendations follow the language switch** — their labels came from the server in the language of the moment and stayed there until you reloaded the page
- **"Headshots" is translated** — the metric showed up under its raw field name in several places
- **A faster start** — the field reference is no longer fetched twice when the app boots

**Match view**
- **A missing objective statistic no longer breaks the scoreboard** — a match whose objective data could not be read was shown as incomplete in full; now only the Objectives section stays empty and everything else is served

**Demo**
- **Improvement campaigns visible** — the demo profile showed no campaign at all
- **Objective statistics included** — the demo now carries the objective data the real app has
- **Anonymization reinforced** — player identifiers are anonymized along with the rest

**Also shipped ahead**
- **Match view rearranged** — the Media block moves last, alone and full width, and the frag, chart and medal rows no longer strand a lonely card on a third of the width
- **Objectives participation reworked** — the Objectives axis of your profile is now an index of what you actually did against what the modes you played had to offer, instead of a raw score diluted by every match you ever played

**v7.2.1 — Objective modes, title isolation & instant player search**

**Three more objective modes — Stockpile, Extraction and VIP**
- **Stockpile** — power seeds deposited and stolen, enemy carriers killed, and your time carrying a seed
- **Extraction** — successful extractions, initiations completed, enemy beacons converted and conversions denied
- **VIP** — VIPs killed, times you were selected as VIP, kills while being the VIP, total VIP time and your longest run as VIP
- **Where you read them** — the "Objectives" section of the match view, exactly like Capture the Flag, Strongholds, King of the Hill and Oddball: one column per stat of the mode played, with a "Team total" line

**Eight new objective citations**
- **Flag play** — Flag Captures, Flag Secures, Unstoppable Carrier and Aggressive Return
- **Zones and Oddball** — Zone Defense, Untouchable Carrier, Skull Carrier Takedown and Skull Grabs
- **Tiers set on real play** — every ladder is calibrated on actual match data instead of a generic scale, so the rare feats (killing while carrying the flag or the skull) stay within reach

**Explorer — every season, not just some**
- **"Matches by season" is complete** — the breakdown only covered the seasons the game happened to return; it now covers every season of the catalog
- **Nothing silently missing** — a season you never played and a season that could not be retrieved are no longer shown the same way

**Squad objectives & Prestige**
- **"Propose challenges" works again** — the button could fail for good until the server was restarted
- **No more challenges whose rule does not match** — challenges whose stated rule did not correspond to the way they were actually scored are no longer offered
- **Prestige without points** — opening your prestige before earning a single point returned an error instead of an empty summary

**Charts that read straight**
- **Real average lifespan** — the average-life chart uses the value measured in game instead of an estimate derived from time played and deaths, and the correlation cloud now tells the same story as the histogram
- **Win rate and MMR on their own axes** — the win-rate curve is no longer flattened against the bottom by the MMR scale it used to share
- **Dominance on the results tape** — a marker flags the matches your team dominated
- **Synergy radar** — the tooltip shows the raw value next to the normalized score

**Objective modes — Capture the Flag, Strongholds, King of the Hill, Oddball**
- **Objective stats collected for every match** — flag captures, returns, steals and time as flag carrier; zone captures, secures and time in zones; skull grabs, time and longest time as skull carrier
- **In the match view** — a new "Objectives" section per team, one column per stat of the mode played, with a "Team total" line
- **In your totals** — aggregated objective figures on Synthesis, Squad and Timeseries, shown only where the title provides them
- **Objective citations** — "Storm the Walls", "Got You!", "Head in the Game" and "Carrier Takedown" now progress on the real objective counters instead of medal awards

**No more Halo 5 data leaking into Halo Infinite**
- **Strict title gate** — the Spartan banner (nameplate, emblem, backdrop, service tag) no longer shows another title's assets while a page is loading or while you switch games
- **Title switch without crossed data** — every server response now states which title it was resolved for, and the app refuses anything that does not match the title you are on
- **Appearance per player and per title** — Halo 5 nameplates and emblems are no longer shared between players, and emblem and banner colours are kept separately

**Explorer — instant search and honest live data**
- **Instant player search** — gamertag suggestions come from your local data in about 200 ms; an explicit "Search on Xbox" button looks the player up on Xbox when you need it
- **Any player readable again** — career, identity, medals and seasons of a searched player are fetched through the pool of healthy credentials, so a target whose own credentials are dead is no longer a dead end
- **No more silent degradation** — when live data cannot be fetched, a discreet badge says so ("Live data unavailable (authentication)", "(error)", "Partial live data") instead of leaving an empty card
- **Smoother navigation** — selecting a player no longer stacks one history entry per click, the "Cumulative frag gap" chart gets its X axis back, and an explicit message replaces it when you have no match in common

**Halo 5 — medal categories**
- **215 medals in 11 categories** — Halo 5 medals are now grouped the way Halo Infinite's are (Strongholds, Warzone, Objective, Capture the Flag, Oddball, sprees, multikills, weapons, vehicles, infection, style) under the four usual super-sections
- **Ghost medals hidden** — three medals earned in game but absent from the official catalog no longer pollute the Medals page (their data is kept)

**Readability**
- **Column tooltips everywhere** — hover any table header to get the definition of the column
- **Legends at the foot of the block** — chart legends move out of the drawing area, which also restores the bar thickness of "Tools of destruction"
- **Grenades split by type** — the frag sunburst breaks grenades down into frag / plasma / dynamo / splinter, and a Halo 5 double count (melee kills while holding a weapon) is gone
- **One weapon name per title** — weapon names come from a single per-title reference: "Fuel Rod SPNKr", "Fragmentation grenade" or "Light Rifle" now read the same everywhere
- **"In placement" instead of a blank** — a performance score still being calibrated shows "In placement (8/10)" on the tables and the home tiles rather than a bare dash
- **Clearer labels** — the "OC / DR" axes become "Yield / Resistance", playlists and modes in the squad picker are localized, the French wording of the cumulative net-score chart and of the Meganaut medal description is repaired, and the Career blocks are height-aligned

**Notifications & alerts**
- **New-medal notification** — you are notified the first time you ever earn a medal
- **Discord alerts that behave** — disk alerts no longer burst after every restart, a return to normal is announced once, the release notification carries the real version, and the automatic sync cycle reports its new matches
- **Readable notifications** — career rank names are localized and figures are rounded

**Admin & sync**
- **Initial sync for a single player** — a new admin card re-imports one player's full history, with a legend explaining the scope of each of the four sync actions

**Quality of life**
- **"Dynamics" in the Squad menu** — the tab existed but was missing from the navigation
- **"See synergies"** — a shortcut from a squad session to the Synergies view
- **Career XP on Sessions** — the cumulative XP curve and XP per match, already on Timeseries, now also cover a single session
- **Match not synced yet** — opening a match absent from your data shows a dedicated screen instead of a generic error

**v7.1 — Squad reliability, Halo 5 combat data & career XP**

**Squad — more reliable**
- **Exact-composition history** — "Squad performance per session", "Map performance — session vs history" and "Win rate — session vs history" now compare each session against your history with that *exact* lineup, instead of a blurred all-teammates average
- **Fixed saved compositions** — a saved squad now shows the same members for everyone; no more duplicates or a teammate missing from another player's view
- **Chronological squad charts** — the map and win-rate comparison charts now read left-to-right in the order the maps first appeared, matching the intensity view
- **Clearer win-rate axis** — the "(n)" match count on the axis is now explained by a hover tooltip
- **New "Dynamics" tab** — intensity, yield/resistance and engagement charts are grouped in a dedicated Squad tab
- **Intensity as a median profile** — the match × phase heatmap is replaced by a median frag-share profile per phase, with an interquartile band that makes irregular play visible
- **Yield & Resistance** — split into two multi-player charts, one colour per player
- **Damage balance in lives** — cumulative damage dealt minus taken, expressed in the title's lives, on Sessions and Dynamics
- **Cumulative engagement gap** — a new cumulative engagement-gap curve on Timeseries, Dynamics and Sessions

**Squad objectives**
- **Squad challenge loop** — localized challenge labels, join feedback, live per-member progress, and full lifecycle (abandon, delete, expiration)
- **Renamed** — "Squad focus" becomes "Squad objectives"
- **No more silent failure** — the "Propose challenges" button now shows an explicit error instead of doing nothing

**Halo 5 — repaired combat data**
- **Vehicles destroyed & hijacks** — vehicle-destroyed and hijack counters on the Synthesis "Tools of destruction" card
- **Combat mechanics restored** — assassinations, ground pound and shoulder bash counts repaired for matches whose values had been stored as zeros
- **Cleaner scoreboard** — Halo 5 team names de-duplicated, and MVP/LVP is no longer decided by mechanic kills
- **Mechanic columns hidden off Halo 5** — the assassination / ground-pound / shoulder-bash columns no longer show zeros on Halo Infinite

**Citations repaired**
- **Firefight** — "Firefight eliminations" now counts your Firefight victories
- **Remaps & fixes** — grenade citations restored, "road trip" remapped to the Splatter medal, and "flag defender" cleanly disabled (no data source for it yet)

**Career**
- **Estimated career XP** — a cumulative XP curve and XP-per-match on Timeseries, calibrated on real data
- **Multi-title Path to Hero** — progression toward the title's own maximum rank (fixes Halo 5 aiming at the wrong ceiling)
- **Medals page** — a new Career sub-page listing the title's full medal catalog, including medals you have never earned, grouped by section, with all / earned / not-earned filters and sorting

**Home & Synthesis**
- **Peak date on rank cards** — your best LUSR / CSR cards now show the date the peak was reached
- **Longest loss streak** — a new KPI card next to your win streak

**Explorer**
- **Head-to-head panel** — the "Over XX matches together" section adds win-rate donuts (together / head-to-head) and a cumulative frag-gap-vs-target chart
- **Collapsible briefing** — the Matches-mode synthesis can be folded away, and the choice is remembered

**Expected FDA**
- **Gap-to-expected curves** — new "gap to expected FDA" charts on Timeseries and Sessions, plus a per-member cumulative gap on Squad Synergies, with an average-gap-per-match KPI
- **Expected-FDA overlay** — a thin per-match expected-FDA line added on the FDA-gap chart, sharing the same axis

**Media**
- **Per-player audio-track roles** — declare the voice / game / other role of each audio track of your clips, per player, from a gear modal in the gallery (manual, or automatic)

**Quality of life**
- **Language in the URL** — the active language is now part of the address, so shared links keep their language
- **Halo Waypoint column** — an optional column to open any match on Halo Waypoint
- **Every table sortable** — click any column header to sort, across all tables in the app
- **Stable browser-tab titles** — page- and language-aware tab titles instead of a bare "LevelUp"
- **Scoreboard identity** — per-team identity colours and team logos, plus a consistent player-column width
- **French wording** — a sweep of anglicisms replaced with proper French terms
- **Chart legends & percentages** — the "Tools of destruction" legend is centered below the chart, with percentage labels on segments and legends and aligned chart heights across Synthesis, Sessions and Squad

**Admin**
- **Spartan appearance diagnostic** — a per-player panel in the admin Data tab explains why a nameplate, emblem, backdrop or service tag failed to load, with a re-authentication shortcut

**v7.0 — New React app, Mission Control & multi-title support**

Major overhaul. LevelUp leaves Streamlit behind for a **React 19 + Go API** app with a **fully redesigned UX/UI** and **fully automated synchronization**. Close to 400 commits of work — here's what it changes for you:

**A completely rebuilt app — new UX/UI**
- **React 19 + Tailwind frontend** — instant navigation between pages, shareable URLs for every match/session/player, dark/light theme, full FR/EN i18n
- **Unified design system** — palette, typography, spacing and components (cards, buttons, modals, tooltips, carousels, lightbox) harmonized across the whole app; no more patchwork Streamlit pages
- **Two-level navigation** — L1 bar (Home / Synthesis / Explorer / Squad / Communauté / Ascension / Media / Help / Settings) plus contextual L2 tabs; everything is one click away, no more scrolling sidebar
- **Modern interactions** — page transitions, deep links (`?session=`, prev/next match), hovers, side drawers, visual feedback on every action, responsive UI
- **Go API backend** — Python → Go switch for a lighter server, faster startup, smaller memory footprint
- **Multi-title support** — the app now handles multiple Halo games (Infinite and beyond) via a **TitleSwitcher** in the nav bar; `levelup add-title` CLI command to register a new title
- **Built-in Help page** — release notes (in-app changelog) plus a glossary of Halo terms, with a local 24 h cache for offline reading
- **Multi-player demo mode** — a public read-only demo with an anonymized multi-player corpus (a Spartan and two teammates), real HLS clips and prestige fixtures, with client-side language switching

**Home "Mission Control" — fully redesigned**
- **Multi-title hero banner** — dynamic per-game banner with dedicated artwork
- **Live Battle Pass panel** — dedicated card with operation artwork, tier progression and upcoming reward, refreshed on every visit
- **Active challenges restored** — Mission Control challenge cards with real deck expiry, badge, localized title/description and your actual `x/y` progress in real time
- **Multi-language challenge catalog** — titles and descriptions stored in **26 languages** (BCP-47), with `en-US` fallback when the requested locale is missing
- **Clean historization** — your challenges are snapshotted into your player DB (`challenge_snapshots`), shared definitions live in `metadata.duckdb`
- **Live-first, failsafe** — if the metadata DB is locked, the Home still renders challenges live and simply skips persistence (no blocking)
- **Enriched match tiles** — KDA, squad, rank, headshots, citations, perf score and both team scores right on each tile
- **Sessions carousel** — color-coded FDA, dominant playlist/mode, hover tooltip
- **Liked-media tab** + recent matches carousel on the Home

**Synthèse — career analytics hub**
- **Overview dashboard** — KDA, accuracy, damage dealt/taken, headshots, perfect kills and kill streaks in one card grid, each color-coded against your all-time average; local filters for experience (ranked / unranked), period, season, playlist and mode
- **Per-weapon kills** — full kill breakdown by weapon with count and percentage share
- **Solo vs squad** — bipolar chart comparing your key metrics when playing solo vs with your squad
- **Top performing weeks** — identify your peak play periods at a glance
- **Per-map & per-mode outcomes** — win / loss / tie breakdown for every map and mode you have played
- **Activity heatmap** — session frequency and kill density by day of week and time slot
- **Combat profile** — Offensive Conversion (OC) and Defensive Resistance (DR) evolution over time
- **Relations preview** — top teammates and most frequent opponents surfaced from your match history
- **Combat Yield band** — Offensive Conversion / Defensive Resistance shown as a unified band across Synthesis, Sessions and Squad
- **Real gameplay time** — durations now subtract the pre-match countdown, so time-played and per-minute stats reflect actual combat time

**Media V2 — likes, Discord notifications, upload**
- **Persistent likes** — like your screenshots and clips directly from the grid, state kept across reloads
- **Smart grouping** — by favorites, session, or solo/squad context
- **Lighter grid** — native thumbnails, shared lightbox, heart icons for liked / unliked
- **Drag-and-drop upload** — add your manual captures straight from the Media page
- **Non-destructive scanning** — automatic background re-indexing with a dedicated `--captures-dir` option
- **Discord notifications for new media** — embed with a GIF or screenshot thumbnail whenever a new capture is indexed; anti-spam (each file notified once); toggle `discord_notify_new_media` in Settings
- **Manual reassociation with match suggestions** — built-in modal listing your matches in a ±15 / ±60 / ±180 min window around the capture, with map thumbnail, map · mode · playlist, local time + delta, outcome badge and full lobby per team; one click + confirm to fix any media linked to the wrong match
- **HLS video player** — in-browser clip playback with an audio-track selector (game / voice / full mix) and multi-track transcoding at ingestion (HEVC clips remuxed automatically)

**Dedicated Match page & richer visualizations**
- **Clean URL per match** — `/players/{gamertag}/matches/{id}`, shareable, with prev/next match navigation
- **Tug-of-War timeline** — dynamic curve of team score swings
- **KD Timeline** — kills/deaths evolution by phase with a moving average
- **Impact Badges** — narrative badges (Top Killer, Silent Hero, False Brother, Comeback Champion…) computed per match
- **Encounters panel** — list of players you've crossed paths with in earlier matches
- **Combat Yield & Perfect Kills** — new metrics in the match view
- **V7 scoreboard** — higher info density: expected stats, skill rank, linked media, citations
- **Session comparison** — dedicated A/B page: pick any two sessions and compare KDA, performance score, Offensive Conversion / Defensive Resistance, outcome distribution and dominant playlist side by side
- **Exclude a match** — drop a match from your stats with a full cascade recompute (sessions, performance score, citations) and a guard for ranked matches
- **Rank badge always visible** — LUSR/CSR tier shown on the scoreboard, including shared CSRs for untracked players

**Rebuilt authentication**
- **SISU/PoP provider** — new Xbox authentication with Proof-of-Possession for more stable sessions and fewer reconnects
- **OAuth redirect flow** — browser-based Xbox login (`/auth/xbox/login` → Microsoft → callback) as an alternative to Device Code; configurable via `LEVELUP_OAUTH_REDIRECT_URI`
- **Local auth** — username/password mode for single-user / LAN deployments
- **Invitation-based registration** — new `/register` page; account creation requires a server-issued invitation code (`?code=` query param); invalid or expired codes are rejected before the account is written
- **SISU by default & instance lockdown** — the SISU provider is now the default Xbox auth; the instance can be sealed and per-player ownership checks isolate each player's data (no cross-account access)
- **Opt-in password for fast re-login** — set a password to re-open your SSO session quickly without going through the full Xbox flow every time
- **Reconnection banner & dead-token detection** — an in-app banner detects a dead Xbox refresh token and walks you through re-linking before sync breaks; the token store is the single source of truth for credentials

**Xbox achievements & match events**
- **Xbox achievements sync** — your Xbox achievements are pulled automatically from the Halo API on every sync
- **Achievement tracker** — browse your full achievement list on the Career page: filter by unlocked / in-progress / not-started, track your Gamerscore (earned vs total), and filter by game for multi-title support
- **Highlight events** — binary parser of match films to extract all major events (medals, clutches, spawns)
- **Weapon kills backfill** — weapon used per frag reconstructed from the film (POV ~87 %)
- **Comeback badges for teammates** — Remontada / Collapse / Counter-Remontada computed for squad members synced alongside you
- **Achievement category filter** — filter your Xbox achievements by Multiplayer / Campaign / Other, with Multiplayer shown by default

**Communauté — Hall of Fame, Relations & Face-à-face**
- **Multilingual Season Pass** — Battle Pass translations in 26 languages, tier images from GameCMS
- **Relations** — track all players you have crossed paths with: per-player stats, shared match history, alliance and rivalry patterns, career micro-leaderboard
- **Face-à-face** — dedicated 1v1 (or 1v1v1 mirror) comparison page: pit any two or three players head-to-head across Combat, Precision and Bilan metrics; encounter badges mark alliances and rivals from your shared match history

**Objectives & Prestige**
- **Objectives** — individual and squad challenge system: set personal goals or create squad challenges (collective or competitive) on any Halo metric with configurable windows, tiers, and narrative arcs; earn Prestige Points (PP) on completion; two evaluation modes (threshold / cumulative) and two creation modes (free / guided)
- **Prestige leaderboard** — PP ranking in Palmares comparing your score against your squad and relations; four tiers: Normal / Heroic / Legendary / Mythic
- **Narrative arcs** — group challenges into arcs with free creation, ready-made presets and deletion; an arc-completion bonus is credited and shown on the final step
- **Coach-driven challenges** — guided mode proposes challenges auto-calibrated on your weaker performance axes

**Ascension — progression tracking & game profile**
- **Streak dashboard** — win streaks, loss streaks and kill streaks tracked over time, with your all-time personal records highlighted
- **Records & milestones** — all-time personal bests (best KDA, most kills in a match, longest win streak…) plus a milestone grid showing how close you are to the next target
- **6-axis game profile radar** — strengths and weaknesses mapped across Lethality, Precision, Resilience, Team Impact, Survivability and Consistency
- **Style badge** — computed play-style classification (Fragger, Support, Sniper…) derived from your match history
- **LUSR component breakdown** — each component of your rating visualized and explained so you know exactly what to improve to climb
- **Behavioral pattern detection** — automatic detection of tilt, fatigue, engagement plateaus and skill ceilings from your recent matches
- **Contextual patterns** — how your stats shift by mode, map and squad composition
- **Solo vs squad card** — side-by-side comparison of your playstyle when playing alone vs with teammates
- **Proactive coach** — a background engine analyses your progress after every sync and fires positive-only alerts in the notification center: new personal records, near-misses, LUSR tier approaching, milestone unlocks, sustained stat improvements and contextual strengths by map, mode and squad type
- **Campaign tracker** — start an improvement campaign on a chosen goal and follow your progress toward it over time, with a dedicated tracker and start modal

**In-app notifications**
- **Notification center** — per-player feed with unread badge in the nav bar, category filters, day-grouped timeline, bulk actions, and 60-second live refresh; preferences configurable per player in Settings

**Automated sync & real-time presence**
- **100 % automatic sync** — no more manual `python scripts/sync.py`: the app syncs your matches on its own, continuously in the background, as soon as a new game is played
- **Immediate end-of-match trigger** — as soon as a player finishes a match, the watcher fetches the stats without waiting for the next tick
- **Xbox RTA presence + Steam polling** — real-time online detection to know who's playing and sync at the right moment
- **Smart scheduler** — sync cadence adapts to player activity; no useless requests when nobody's playing
- **Autonomous token refresh** — no more interruptions: Halo tokens renew themselves in the background
- **Proactive reconnection** — status=3 handling with on-demand XSTS refresh, automatic reconnect on startup
- **Convergent sync** — asset names (maps, modes, playlists) resolve themselves during sync, with a weekly catalog-refresh safety net for stragglers
- **Cross-source dedup** — concurrent syncs of the same match are de-duplicated so nothing is fetched or written twice

**Settings & admin**
- **Settings auto-save** — settings persist immediately with an ephemeral visual indicator
- **Admin page** — supervision UI (auth provider, job status, privacy)
- **Browser preferences** — selected player, language and filters remembered across sessions
- **Configurable API endpoints** — Halo Stats, SPNKr, CMS… all configurable from Settings
- **Automatic backup & restore** — restic-based snapshots of every database, with a dedicated Settings tab (manual trigger, per-database status, informational integrity check) and point-in-time restore
- **Monitoring dashboard** — full admin supervision: sync cycles and trend sparklines, convergence, data-integrity invariants, token health (MSAL/XSTS/Refresh), per-player Halo API-call attribution, recurring-error collector, logs and performance

**Assets & maps**
- **Cache-aside map images** — map artwork downloaded and cached locally, no more repeated external requests
- **`populate-assets` CLI** — Go command to pre-download every asset (maps, medals, Battle Pass tiers) ahead of offline use

**Colour accessibility**
- **Colour-blind safe palette** — a new Okabe-Ito palette (designed in 2008, universally recommended) is available in Settings → Accessibility; it replaces every colour in the app — charts, performance indicators, match outcomes, K/D ratings — with tones that remain distinguishable under deuteranopia, protanopia and tritanopia
- **Live preview** — the palette switches instantly across the whole app without a page reload; a swatch preview lets you compare before committing
- **Persistent preference** — your choice is saved in the browser and restored automatically on every visit

**Sessions — rebuilt page**
- **Richer charts** — F/D/A per match and per minute, performance score by tier, F/D/A radar, OC/DR cloud and per-match engagement, with explicit axes and skill-tier bands
- **A/B compare drawer** — pick two sessions and compare them side by side, with shared scales across all charts
- **Single-session metrics** — Win %, KDR, kills/match, average precision and rank delta surfaced directly in the single view
- **Rank delta per match** — LUSR/CSR movement shown match by match, with an adaptive session window

**Explorer — combat profiles & rivalries**
- **Live combat profile of any player** — read a non-tracked player's recent combat profile live (read-only, short-lived cache), with career rank and Spartan grade
- **Dominance & encounters** — dominance metrics plus shared-history encounters (ally / rival / opponent) surfaced per player
- **CSV export** — export the filtered match table in one click
- **Cascade-aware filters** — five filter dimensions whose available options update as you narrow the others down
- **Matches by season** — per-season match bars with a CSR rank badge
- **Search briefing** — a compact recap sits above the results: matches, win rate, FDA and performance (shown as lowest · average · highest), total time and peak stats; per-map / mode / selection / context breakdowns; ranking progression per playlist; best streaks and standout moments — each block with a legend tooltip
- **Sortable table & extremes highlighting** — click any numeric column header to sort the whole result set; the top and bottom 10% of each key column are highlighted so your best and worst matches stand out at a glance

**Ranked (CSR)**
- **Per-match & per-playlist CSR** — CSR captured for every ranked match and for each active ranked playlist
- **CSR season selector** — switch between available CSR seasons; past seasons can be backfilled
- **Dynamic placement thresholds** — the placement-match count is resolved per season
- **Automatic teammate CSR** — every registered co-player's CSR is pulled and distributed on a ranked sync
- **Authoritative ranked-playlist reference** — ranked status is read from a stable reference instead of being guessed from matches

**World leaderboard**
- **Global CSR ranking** — a world CSR leaderboard scraped from Halo Waypoint, enriched with native per-player stats (KDA, accuracy, damage) across multiple seasons
- **Cross-season trend** — a colored indicator shows each player's movement versus the previous season
- **Local players first** — your tracked players are always surfaced at the top

**Squad coach**
- **Squad orientation** — the coach surfaces the squad's current focus and biases the challenge pool toward your weaker performance axes
- **"Focus of the moment" card** — a CoachFocusCard highlights the single most useful thing to work on next, with a soft-negative signal that stays encouraging

**Rating accuracy (LUSR v2)**
- **Reworked rating engine** — a new TrueSkill2 model (factor graph + expectation propagation) with time-played weighting, quit handling, pre-match win probability and anti-volatility display safeguards, so your rating moves for the right reasons

**v6.5 — Squad heatmap & hardened settings**
- **Per-player intensity heatmap** (Teammates) — new visualization: match × phase (early/mid/late) heatmap for every squad member. See who strikes early, who ramps up late. Toggle between "all together" and "player by player"
- **Separate Discord notifications** — sync and backfill alerts now have their own toggle each; disabling one doesn't affect the other
- **More robust settings** — preferences are written safely (atomic write + automatic backup); the file can no longer be corrupted on crash or forced shutdown
- **Fixes** — records (best performance) no longer appear by default when they had been disabled

**v6.4 — Media filters, squad CSR & reading aids**
- **Media library filters** — filter your clips and screenshots by owner (my captures / teammates / no linked match), map, mode, outcome (win / loss…) and solo vs squad context. Sort by date, map, mode or outcome in one click
- **Reading aids** — a sidebar checkbox shows or hides the ~45 explanatory callouts across the pages; disable it for a cleaner UI
- **Redesigned career summary** — 8 compact cards side by side: Matches, Total time, Frags, Deaths, Assists, Accuracy, Time alive, Outcomes. Each card compares your value to your all-time average (green/gold/red color code at ±8 %)
- **Win/Loss folded into Timeseries** — the Win/Loss page becomes a tab inside Timeseries; tabs renamed: Summary · Maps & Modes · Progression · Advanced
- **Automatic teammate CSR** — when syncing a ranked match, the rank of every registered co-player is pulled and distributed automatically — no need for each one to sync their own account anymore
- **Remontada/Collapse badges for teammates** — computed for squad members synced alongside you
- **Sticky legend panel** (Teammates) — a floating panel displays each squad member's color for the whole scroll through the squad section
- **Cross-session preferences** — selected player and language are remembered in the browser; filters survive updates

**v6.3 — Localized names, squad records & medal details**
- **Maps and modes in your language** — map, playlist and game mode names in French (or English) across every page: filters, tables, charts and winrate histogram
- **Medal descriptions on hover** — hover a medal in the scoreboard or the Citations section to read its description
- **All-time squad records** — the Teammates page shows career bests for each member (K/D, kills, streaks…) with per-player colored annotations and a per-map detail view
- **Top Killer badge** — shown on the Impact timeline for the first player to reach 10 kills in a match
- **Reworked first-kill/first-death histogram** — mirrored butterfly chart with 15-second buckets and real in-game time (pre-match countdown subtracted)
- **Improved Last Match view** — map and mode merged; MMR, Kills and Deaths cards also display the opposing team score with a color-coded gap; the performance score appears right next to the rating
- **Medals and citations in a 4-column grid** — clearer scoreboard; weapons in a 2-column grid with well-proportioned thumbnails
- **Partial match ID search** (Explorer) — type 3+ characters of a match ID to instantly filter the list
- **Kill cadence histogram** — new chart (Combat tab): kills by 15-second buckets for you and the enemy team, with per-team moving average
- **Match intensity heatmap** — visualize kill density per phase across all your matches
- **Auto-indexing media library** — your clips are re-scanned automatically in the background after each sync
- **Fixes** — Spartan Carnage citation corrected; correct names in Discord notifications; filter calendar with free navigation across years

**v6.2 — Comeback badges & unified squad view**
- **Remontada / Collapse / Counter-Remontada badges** — the app detects comeback scenarios in your history: *Remontada* (you were losing at mid-match and won), *Collapse* (you were winning and lost), *Counter-Remontada* (you stopped the enemy comeback)
- **Unified squad view** — 1-vs-1 and squad views merge; you get the same rich charts for 1, 2 or 3 friends
- **Kills ↑ / Deaths ↓ chart** — kills and deaths merged into a single mirrored chart per member, to compare K/D arcs at a glance
- **Consistent mode names** — game mode labels are now homogeneous across every page and every chart

**v6.1 — Faster sync, bugs fixed**
- **Sync ~30–40 % faster** — every synchronization completes noticeably faster
- **Correct rank names** — the displayed rank now matches the actual tier (e.g. "Lance Corporal Diamond 1")
- Fixes: performance scores and materialized views always up to date after sync
