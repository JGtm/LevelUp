# LevelUp - Halo Dashboard

> **Analyze your Halo 5: Guardians and Halo Infinite stats match by match, track your progress over time, and compare your performance with your squad.**

[![Version](https://img.shields.io/github/v/release/JGtm/LevelUp.svg?label=Version&color=blue)](https://github.com/JGtm/LevelUp/releases/latest)
[![Go](https://img.shields.io/badge/Go-1.26%2B-00ADD8.svg)](https://go.dev/)
[![React](https://img.shields.io/badge/React-19-61DAFB.svg)](https://react.dev/)
[![DuckDB](https://img.shields.io/badge/DuckDB-1.5%2B-FEE14E.svg)](https://duckdb.org/)
[![ECharts](https://img.shields.io/badge/ECharts-5-AA344D.svg)](https://echarts.apache.org/)
[![License: AGPL-3.0](https://img.shields.io/badge/License-AGPL--3.0-blue.svg)](LICENSE)
[![Feedback issues](https://img.shields.io/github/issues-search/JGtm/LevelUp?query=label%3Afeedback%20is%3Aopen&label=feedback&color=0e8a16)](https://github.com/JGtm/LevelUp/issues?q=is%3Aissue+is%3Aopen+label%3Afeedback)

---

## What's new

**v8.3 — The replay in 3D, highlights and their clips, a new replay page and a rebuilt Ascension**

The Windows app plays matches in 3D and turns their highlights into clips, the replay is rebuilt around three ways of watching, Ascension shows you what to work on, and accuracy is read weapon by weapon.

- **The replay in 3D** — in the Windows app, a match can also be watched in 3D, with the map, armour and weapons of the installed game: first- or third-person, free or top-down camera.
- **Highlights and their clips** — each match's standout moments, for you and your friends, in a Media tab and on the match page; in the Windows app, one click turns them into video clips with the game's sound and display.
- **Three ways to watch a replay** — Standard, Cinema (T key) and Full frame (F key), with player cards above the map, the last eliminations over it and a playback bar on one line.
- **A much fuller player card** — click a player: shield, health, weapons and equipment at the moment you watch, then everything they have done since the start of the match (kills by weapon, shots and damage, pickups, medals, moves).
- **Generate a missing replay** — in the Windows app, a match without a replay offers a "Generate replay" button; the page shows the place in the queue and the progress.
- **Where players respawn** — while a dead player waits, the map tints the zones where they are most likely to come back; Tactics shows where the opposition respawns while your team holds a zone.
- **The Spartans speak** — their spoken lines appear as bubbles on the map and in the feed, with the voice when the replay sound is on (French voices for now).
- **Ascension, rebuilt** — your profile ranks you against the players of your own matches in six dimensions (shooting, survival, duels, teamplay, objective, resources) and names what would raise your rating the most; the Journey tab tells your last twelve months.
- **A coach with reachable targets, and squad objectives** — a suggestion is only made if you have already hit its target in some of your recent matches; a squad objective is won when every enrolled member reaches it, and pays each of them once.
- **Accuracy by weapon, and where your shots land** — one Accuracy block on the match, Sessions, Squad, Time series, Summary and Trends pages, with weapons grouped by role and, on Halo Infinite, the body zones hit (head, torso, pelvis, arms, legs).
- **Satellite and Relief backgrounds, one floor at a time** — two more map backgrounds show the terrain from above, and a floor picker fades the other floors, in the replay, Tactics and Terrain occupation.
- **Your own views** — the "View" panel is rebuilt in five sections; save your settings as a view and tie it to a type of game.
- **A new match header** — the map's large picture behind the header, a one-line bar when you scroll, and tabs that stay in view.
- **Pages that use your screen** — on a wide screen, the replay, Tactics and the tables take the room they need instead of a fixed width, on the site and in the app.
- **A first launch that sets you up** — your language from the first screen, the history depth (and, in the Windows app, the film folder) before the first sync, then theme and colours while your matches arrive.

**Also**: replays generated two to three times faster, the heaviest ones about four times lighter to load, distances in real meters (about three times larger than before), one kickoff per match on every page, at most three notifications per sync, and Escape or a click outside closes screens and menus the same way everywhere.

**Good to know**: the Windows app (since v8.1) needs Windows 10 or 11 (64-bit). The installer isn't signed with a paid certificate, so Windows shows a warning when you install ("More info", then "Run anyway"); the download page explains it.

Full details in the [changelog](docs/CHANGELOG.md).

## Features

> Everything read from the Theater film — the 2D replay, the Tactics tab, weapon per kill, engagement range, weapon levels, equipment usage, net flag grabs, Assault statistics — is **Halo Infinite only**, gated behind fine-grained capabilities. Halo 5 keeps its own pages and never borrows another title's data.

### 2D replay — Watch your match again
- **The whole match, from above** — every player moves on the real map background, under their own name, from kickoff to the final whistle, decoded from the Theater film the game records
- **Playback bar with four tracks** — You, Allies, Dominance and Media on one timeline, with round pills, inter-round messages, a play/pause, 10-second jumps, a speed menu and keyboard shortcuts
- **Kill feed synced to the cursor** — killer, weapon icon, victim, medal, and the assist with its damage share; a death nobody is credited for says so instead of inventing a killer, and says *what* you died of
- **One card per player** — weapons carried, grenades, shield, active camo and overshield, grappling hook, time spent dead, and a watermark while the player is carrying an objective
- **25 layers you switch on and off** — aim cone, trails, muzzle flashes, shot and kill effects, grenade flights and explosions, melee stars, heat map (time spent or eliminations), weapon spots and power-up pads, weapons left on the ground with their exact ammunition, deployed equipment (wall, rift, sensor, translocator…), dropped objects, vehicles, named zones, off-screen chevrons
- **Live objectives** — flag carries and the return zone, Oddball skull, King of the Hill ownership gauge, Strongholds A/B/C, the Assault bomb with its fuse countdown, the VIP crown
- **Score band** — the score of the round in progress, the victory target, and the score curve of the mode
- **The game's own sound** — 177 sounds taken from the game (weapons, grenades, melee, equipment, objectives, announcer, end-of-match fanfare) and 519 French voice lines of the Spartans (text bubbles, feed lines and voice, filtered by family and frequency), muted by default, filtered by category
- **Zoom, pan and framing** — steps, wheel, keyboard or a directional pad; the canvas takes the whole block and zooming never crops the map
- **Capture and record** — a PNG in one click, or a full video export of the replay with its mixed soundtrack, encoded away from real time

### Read a match
- **Full scoreboard** — K/D, medals, weapons, performance score, impact badges, and an encounter history panel for recurring opponents
- **Weapon behind every elimination** — read from the film's damage source instead of guessed from the scoreboard, including the deaths with no firearm at all: repulsor, explosion, fall, out of map
- **"Where it plays out"** — kill and death positions on the map, drawn as a plan when the map has no frozen image
- **Distance per weapon**, frag distribution in two levels, and special weapon control broken down by weapon level (starting / map / power weapons, power-up pads)
- **Objectives section** — one column per statistic of the mode played, with a team total, for Capture the Flag, Strongholds, King of the Hill, Oddball, Stockpile, Extraction, VIP and Assault
- **Rounds counted as rounds** — on modes decided by rounds the score shown is the rounds won and lost, with the API point score kept alongside because it can hand the advantage to the side that lost
- **Kill cadence** — kills by 15-second intervals for you and the enemy team with a moving-average overlay, plus a tug-of-war curve and cumulative K/D
- **Comeback badges** — *Remontada*, *Collapse* and *Contre-Remontada*
- **Chronology and media tabs** — the match's events in order, and the clips and screenshots attached to it

### Track your career
- **Rank history** — LUSR and CSR rating per playlist over time, with your rank name at each step
- **Path to Hero** — projection chart showing how close you are to the Hero rank
- **Commendations** — monitor your Halo commendations with medal grids and per-medal distributions
- **Medals** — the full medal catalog with your counts, images served from the game's own catalog
- **Season pass** — tier progression with the reward carousel and a content summary
- **XP progression** — XP curve with multi-player comparison overlay
- **Rivals and encounters** — who you meet, who you beat, and who beats you
- **Highlight matches** — your standout matches, filterable by ranked / unranked

### Analyze your matches
- **Explorer** — browse all your matches with cascade filters (map, mode, playlist, outcome, date, session), partial match ID search, encounter badges, a briefing strip and a combat profile; also works on **another player** to scout them before a match
- **Time series** — KDA trend, density and bars, distribution histograms, skill progression, engagement gap, and first kill / first death on one lane per player
- **Sessions** — per-session detail with frags, damage, intensity profile, mode breakdown, placement, net lives, participation, MMR dumbbell, career XP, and the equipment usage block
- **Session comparison** — side-by-side analysis of two play sessions
- **Activity heatmap** — win rate and activity by day of week and time slot

### Equipment, weapons and objectives — used, kept or wasted
- **The three outcomes of every piece of equipment** — used, kept without ever using it, or dropped when you died, family by family, with the remaining charges
- **On three pages** — Summary, Squad and Sessions, from one shared block: counts and shares variants, parity line, match-by-match regularity band and a lobby track showing who actually picks up the power weapons
- **Weapon levels** — pad pickups split into starting weapons, map weapons, power weapons and power-up pads; what a spot is worth comes from the map, never from the weapon's name
- **Net flag grabs** — juggling folded into a 1.5-second window, so picking your own flag back up twice in a second counts once
- **Objectives by role and family** — take, defend, hold, across Flag, King of the Hill, Strongholds and Oddball

### Squad & Teammates
- **Unified squad view** — same rich charts for 1, 2, or 3 friends; works for all party sizes
- **"The shapes you keep"** — six ways of reading a squad across nineteen cards and three blocks (equipment, special weapons, objectives), solo against squad, your share against the parity of your team
- **The exchange in six cards** — who gives and who receives, the delay, the matrix, the session rate and the count, with assists as stacked bars
- **Per-player intensity heatmap** — each squad member's kill profile by game phase across shared matches
- **Squad records** — career bests for each member (K/D, kills, streaks…) with per-map breakdown
- **Synergy radar** — per-minute stats and complementarity across your squad
- **Isolation cloud** — where and how often a member dies away from the group
- **Kill cadence per player** — synchronized kill tempo across shared matches
- **Impact timeline** — narrative badges (Top Killer, Silent Hero, False Brother…) per match
- **Objective panels** — the squad's objective statistics, per mode and per role

### Ascension — profile, progress, journey, tactics
- **Profile** — your position among the players of your own matches in six dimensions (shooting, survival, duels, teamplay, objective, resources), over 30 days, 90 days, the season or 12 months, with your strengths, what to work on first and the gap to the next tier
- **Objectives** — create individual or squad challenges (collective or competitive) on any Halo metric with configurable windows, tiers (Normal / Heroic / Legendary / Mythic), and narrative arcs; earn Prestige Points (PP) on completion
- **Coaching** — proposals built from your own measures, with targets you have already reached in some of your recent matches
- **Journey** — your rating over 12 months, prestige, records, streaks, finished objectives and next milestones in one journal
- **Tactics** — one cockpit screen: the maps you play with their record, a search and a sample floor; the map plan answering seven readings (deaths, kills, kills − deaths, wins − losses, time on map, routes after respawn, deaths alone, the latter with a radius read per match from the variant reference), its settings in pills and a vertical scale; and the selected zone, named from the in-game callouts, whose mini-tiles (what happened, weapon, alone or near, result and score) open the replay at the exact instant. The match view's "Ground occupancy" opens the tab on the match's map

### Community
- **Leaderboards** — the world ranking alongside the local one, with an honest empty state when a ranking could not be retrieved
- **Prestige** — PP leaderboard ranking you against your squad and relations; four tiers with color-coded badges
- **Relations** — who you play with and against, win rate donuts, rivalry cards, split bars and a moments heat map
- **Head-to-head** — a mirror comparison of two players, stat by stat

### Clips & Media
- **Media library** — browse screenshots and video clips linked to their match; filter by owner, map, mode, outcome, or solo/squad context
- **Auto-indexing** — clips re-scanned automatically every few hours and after each sync
- **Media manageemnt** — fix a wrongly linked clip in one click: a built-in picker suggests matches around the capture timestamp (±15 / ±60 / ±180 min) with map thumbnails, outcome and full lobby or simply delete a media directly from the app
- **Likes per viewer** — your like is yours, not the account's
- **In the replay** — your captures sit on their own timeline track, at the second they were taken

### Notifications & Setup
- **In-app notification center** — per-player feed with unread badge, category filters, day-grouped timeline, and bulk actions; 60-second live refresh; preferences per player
- **Discord alerts** — configurable notifications after sync, after backfill and when replays are ready, independently
- **One-click setup** — Xbox Device Code login (`xbox.com/activate`) with automatic player provisioning; no Azure account required
- **Token pooling by consent** — a followed player's sign-in joins the shared pool of the instance only if they agreed (banner and card in Settings > Synchronization, withdrawal at any time); without an answer it serves only its owner. Terms of use at `/terms`
- **Halo 5 Spartan customizer** — your armour and colours, recoloured live
- **Multi-title** — Halo Infinite and Halo 5: Guardians side by side, each with its own storage, its own catalogs and its own capabilities

---

## Screenshots

### Overview

![Home dashboard](docs/screenshots/home-dashboard.png)

*Home: weapon mastery tiles closest to completion and your most recent matches, searchable and favoritable.*

---

### 2D replay

![2D replay](docs/screenshots/replay-2d.png)

*A match watched again from above — real map background, four timeline tracks, a kill feed, per-player cards and the live scoreboard, second by second.*

---

### Match view

| Header & match flow | Scoreboard & encounter history |
|:-:|:-:|
| ![Header & match flow](docs/screenshots/match-header-flow.png) | ![Scoreboard & encounter history](docs/screenshots/match-scoreboard.png) |
| Dominance, cadence & engagement | Antagonists, assists & cumulative frags |
| ![Dominance, cadence & engagement](docs/screenshots/match-dominance-cadence.png) | ![Antagonists, assists & cumulative frags](docs/screenshots/match-antagonists-assists.png) |

*Who did what and when — first blood, finisher and silent-hero badges in the timeline, dominance and kill cadence, cumulative frags against your nemesis and bully target, the full scoreboard with per-player efficiency and resistance, and recurring opponents in the encounter history.*

![Weapon pickups & equipment usage](docs/screenshots/match-equipment-usage.png)

*Power weapon and power-up pickups by player, and equipment read as used, kept without being used, or dropped on death.*

---

### Tactics — one cockpit screen

![Tactics](docs/screenshots/tactics.png)

*The map plan for where you die, colour-scaled by deaths per match, with the selected zone's recent deaths opening the replay at the exact second.*

---

### Track your career

| Season pass | Commendations |
|:-:|:-:|
| ![Season pass](docs/screenshots/season-pass.png) | ![Commendations](docs/screenshots/commendations.png) |
| XP history & Path to Hero | Rivals & encounters |
| ![XP history & Path to Hero](docs/screenshots/career-xp-history.png) | ![Rivals & encounters](docs/screenshots/career-rivalries.png) |

*Tier progression with the reward carousel, commendation grids by game mode and weapon, XP curve against Hero and your real competitors, and your most frequent rivals with their win rate and K/D.*

---

### Explorer

![Explorer matches](docs/screenshots/explorer-matches.png)

*Cascade filters (map, mode, playlist, outcome, date, session), career highlights, win rate by map/playlist/mode and the full match history with per-match rating deltas.*

| Combat profile | Kill types & win rate |
|:-:|:-:|
| ![Combat profile](docs/screenshots/explorer-combat-profile.png) | ![Kill types & win rate](docs/screenshots/explorer-kill-types.png) |

*The briefing strip (win rate, support given/received, engagement range per weapon) and the combat profile (KDA trend, damage dealt/taken) also work when scouting another player; kill type distribution and top weapons alongside the cumulative frag gap against a rival.*

---

### Time series

![Solo performance per month, Win rate & Performance per map — Session vs History](docs/screenshots/timeseries-summary.png)

*Performance score and win rate per month against your team's MMR, then your current session held up against your history, win rate and performance per map.*

| Progression | Distributions |
|:-:|:-:|
| ![Progression](docs/screenshots/timeseries-progression.png) | ![Distributions](docs/screenshots/timeseries-distributions.png) |

*Kills/deaths and assists per match, average lifespan, and KDA distribution — then distribution histograms for accuracy, kills, average life, personal score, performance score and killing spree, each with its median marked.*

---

### Squad & Teammates — "the shapes you keep"

| Resource control & balance of power | Performance — frags, assists, accuracy |
|:-:|:-:|
| ![Resource control & balance of power](docs/screenshots/squad-session-resources.png) | ![Performance](docs/screenshots/squad-performance.png) |
| Intensity & first kill / first death | Impact timeline & medals summary |
| ![Intensity & first kill / first death](docs/screenshots/squad-intensity.png) | ![Impact timeline & medals summary](docs/screenshots/squad-impact-medals.png) |
| Objectives, by role | Per-minute stats & synergy radar |
| ![Objectives, by role](docs/screenshots/squad-objectives.png) | ![Per-minute stats & synergy radar](docs/screenshots/squad-synergy-radar.png) |

*Six ways of reading a squad: who controls the map session by session, frags/assists/accuracy per match, kill intensity by phase of the match, narrative impact badges and the squad's medal catalogue, objective statistics by role, and a per-minute synergy radar across Combat, Survival, Impact, Objective, Score and Support.*

---

### Player synthesis & Trends

| Summary | Activity by day & week |
|:-:|:-:|
| ![Summary](docs/screenshots/player-synthesis.png) | ![Activity by day & week](docs/screenshots/synthesis-activity.png) |

*Career highs, frag distribution by weapon family, win rate, KDA, incidents (betrayals/suicides) and the weapons you kill with most — plus activity by day and hour, and wins against other matches per week.*

| Trends grid | Evolution against opponent MMR |
|:-:|:-:|
| ![Trends grid](docs/screenshots/trends-grid.png) | ![Evolution against opponent MMR](docs/screenshots/trends-evolution.png) |

*Month-by-month level, results and combat indicators at a glance, and your KDA/kills/deaths/win rate plotted against the strength of the opponents you actually faced.*

---

### Community

| Leaderboards | Head-to-head |
|:-:|:-:|
| ![Leaderboards](docs/screenshots/leaderboards.png) | ![Head-to-head](docs/screenshots/head-to-head.png) |

*The world CSR ranking by playlist and season (source: Halo Waypoint), and a mirror comparison of two players across combat, precision/survival, stats/rank and weapon profile.*

![Relations](docs/screenshots/relations.png)

*Your duo partner and nemesis with head-to-head win rates, your inner circle's recent form, and the full list of players you've crossed paths with.*

---

### Clips & Media

| Media library | Lightbox |
|:-:|:-:|
| ![Media library](docs/screenshots/media-library.png) | ![Lightbox](docs/screenshots/media-lightbox.png) |

*Browse and filter your clips and screenshots linked to their matches, and review a capture full-screen with its match context.*

---

## Quick start

[![Download for Windows](https://img.shields.io/github/v/release/JGtm/LevelUp.svg?label=Download%20for%20Windows&color=blue)](https://github.com/JGtm/LevelUp/releases/latest)

**Windows app**: download the installer (`LevelUp_X.Y.Z_x64-setup.exe`) from the badge above or from the "Download LevelUp for Windows" page of the hosted site, then run it. The installer is not code-signed, so Windows SmartScreen warns once ("More info", then "Run anyway"). Your data lives in `%LOCALAPPDATA%\LevelUp` and stays there after an uninstall. Details: [docs/RUNBOOK_DESKTOP.md](docs/RUNBOOK_DESKTOP.md). The rest of this section is for running LevelUp from the source.

**Prerequisites**: Go 1.26+, Node.js + npm, GNU Make, Air for Go hot reload, and a **C toolchain** — the DuckDB driver is CGO, and on Windows a `gcc` missing from the `PATH` makes Air silently serve a stale binary (MinGW/UCRT64; see [docs/INSTALL.md](docs/INSTALL.md)).

```bash
git clone https://github.com/JGtm/LevelUp.git
cd LevelUp
cd apps/web && npm install && cd ../..
go install github.com/air-verse/air@latest
make dev
```

Open http://localhost:5173 in your browser, then follow the in-app wizard.

Useful variants:

```bash
make go-api-dev
make web
```

**Detailed docs**: [docs/INSTALL.md](docs/INSTALL.md)

**French README**: [docs/FR/README.md](docs/FR/README.md)

---

## Configuration

**Zero configuration.** LevelUp bundles its own Azure client ID.
Just launch the app, enter your gamertag, and authenticate via Device Code Flow
(`https://xbox.com/activate`). No `.env.local` file or Azure account required.

### Refresh token (advanced / headless)

If you cannot use the interactive wizard (e.g. server/headless setup), open the login page
at `http://localhost:5173/auth/xbox/login` from any browser on the same network and follow the
Device Code Flow. Alternatively, configure a redirect URI via `LEVELUP_OAUTH_REDIRECT_URI`
for a fully browser-based flow.

### Note for forks / developers

The bundled `LEVELUP_CLIENT_ID` is an Azure App Registration tied to this project.
**If you fork LevelUp**, please create your own free Azure App Registration
(see [docs/CONFIGURATION.md](docs/CONFIGURATION.md)) and set:

```env
# .env.local
SPNKR_AZURE_CLIENT_ID=your_own_client_id
```

This env var takes precedence over the bundled ID.

**Full configuration reference**: [docs/CONFIGURATION.md](docs/CONFIGURATION.md)

---

## Documentation

| Document | Content |
|----------|---------|
| [INSTALL.md](docs/INSTALL.md) | Detailed installation guide (including the C toolchain for CGO) |
| [CONFIGURATION.md](docs/CONFIGURATION.md) | Tokens and profiles configuration |
| [COMMANDS.md](docs/COMMANDS.md) | Common commands cheat sheet |
| [FAQ.md](docs/FAQ.md) | Frequently asked questions |
| [ARCHITECTURE_V6.md](docs/ARCHITECTURE_V6.md) | Current architecture (shared matches, per-title isolation, i18n assets) |
| [FOUNDATIONS_GUIDE.md](docs/FOUNDATIONS_GUIDE.md) | Frontend foundations: layout, charts, tokens |
| [adr/](docs/adr/) | 34 architecture decision records — the *why* behind the structural choices |
| [SYNC_GUIDE.md](docs/SYNC_GUIDE.md) | Sync guide |
| [ADD_TITLE.md](docs/ADD_TITLE.md) | Adding a new Halo title |
| [BACKUP_RESTORE.md](docs/BACKUP_RESTORE.md) | Backup and restore |
| [RUNBOOK_*.md](docs/) | Operations runbooks: deploy checklist, replay worker, restore test, DuckDB CLI tools |
| [testing.md](docs/testing.md) | Go testing strategy (CGO, coverage ratchet, `gamefiles` tag) |
| [WEAPONS.md](docs/WEAPONS.md) | Weapon reference (keys, families, icons) |
| [CITATIONS.md](docs/CITATIONS.md) · [reference](docs/CITATIONS_REFERENCE.md) | Citations system and full reference |
| [COMMENDATIONS.md](docs/COMMENDATIONS.md) · [reference](docs/COMMENDATIONS_REFERENCE.md) | Commendations system and full reference |
| [CHANGELOG.md](docs/CHANGELOG.md) · [RELEASE_NOTES.md](docs/RELEASE_NOTES.md) | Technical changelog · user-facing release notes |
| [ACKNOWLEDGMENTS.md](docs/ACKNOWLEDGMENTS.md) | Credits and third-party work |

French docs: [docs/FR/](docs/FR/)

Archived docs (not translated): [docs/archive/](docs/archive/)

---

## Contributing

Contributions are welcome! See [CONTRIBUTING.md](docs/CONTRIBUTING.md) for guidelines.

---

## Tech stack

| Technology | Usage |
|------------|-------|
| **Go 1.26+** | API backend |
| **React 19 + Vite** | Frontend UI |
| **TanStack Query / Router / Table** | Data fetching, routing, tables |
| **ECharts 5** | Interactive charts |
| **DuckDB 1.5+** (embedded 1.5.5) | OLAP query engine |
| **In-house Go client** | Halo services: sync, catalogs, film download — no third-party Halo API library |
| **In-house film decoder** (Go) | Theater film → facts → replay artifact |
| **WebCodecs + mediabunny** | Out-of-real-time video export of the replay |

---

## Known limitations

- **Halo services**: the endpoints are undocumented and can change or rate-limit without notice; the client is ours, the ground under it is not.
- **The Theater film is the source of everything measured beyond the stats API** — the weapon behind a kill, positions, engagement range, weapon levels, equipment usage, live objectives and the 2D replay all come from the film, not from a stats field.
- **Films expire on Microsoft's side** — a match old enough to have lost its film keeps its API statistics but gets no replay and no film-derived measurement; the app files it as missing instead of retrying forever.
- **An unknown game build is a refusal, not a guess** — the decryption key of a film is its build; a film from a build the decoder has never seen is set aside with a typed error rather than decoded on an assumption.
- **Film-derived features are Halo Infinite only** — Halo 5 exposes no equivalent, and the app says so rather than showing an empty page.

---

## License

The code is licensed under the **GNU AGPL-3.0** ([LICENSE](LICENSE)), with attribution terms
and a list of what the licence does not cover in [NOTICE](NOTICE). The documentation and the
reverse-engineering write-ups are under **CC BY 4.0** ([LICENSE-DOCS](LICENSE-DOCS)): reuse them
with credit. To cite the project, see [CITATION.cff](CITATION.cff).

Halo and everything extracted from the game belong to Microsoft and are not covered. Versions
published before 2026-10-16 were released under MIT and remain so for those who received them.

---

## Acknowledgements

LevelUp talks to the Halo services through its own Go client — no third-party Halo API library.

- **Jordan Hewitt** ([llampwall](https://github.com/llampwall)) for [Installation 08](https://github.com/llampwall/installation-08) — the 3D replay scene of the desktop app, built in through our public fork [Hindsight](https://github.com/JGtm/installation-08) (AGPL-3.0)

The work below is prior art we learned from, not code we ship:

- **Den Delimarsky** ([dend](https://github.com/dend)) for [Grunt](https://github.com/dend/grunt) and [OpenSpartan](https://github.com/OpenSpartan) — community documentation and the OpenSpartan import path
- **Gravemind2401** ([Gravemind2401](https://github.com/Gravemind2401)) for [Reclaimer](https://github.com/Gravemind2401/Reclaimer) — Halo map file formats, the reference behind our geometry decoder

See also [ACKNOWLEDGMENTS.md](docs/ACKNOWLEDGMENTS.md).

---

**Made with passion for the Halo community**
