# ADR 0051 — 3D replay: how the contributor's scene is integrated

Status: accepted (2026-11-30), first integration code (plan lot 1) written on the same date. Amended: 2026-11-30 (Tasks tab, 3D folder shared by two servers), 2026-12-02 (3D view, a fourth 2D background), 2026-12-08 ("Satellite" images published; one cached map per map and quality), 2026-12-10 (permanent fork "Hindsight", host entry, network lent by LevelUp), 2026-12-29 (unpublished upstream commit, drawing on the page, map key replaced, encode cache cap).
Relates to: ADR 0043 (briques are published modules; the scene is not one), ADR 0045 (desktop shell and server
sidecar), ADR 0044 (deployment profile, capabilities), ADR 0041 (module boundaries), ADR 0034 (the replay document the
scene reads).

## Context

The 3D replay is drawn by a scene written by an outside contributor (GitHub account `llampwall`, repository
`installation-08`, AGPL-3.0). The contributor's version of everything that is 3D is the reference; LevelUp does not
rewrite or reinterpret it. The scene has two halves: a Go module that builds the maps, weapons, armor, arms and
coatings from the player's own game installation and serves them to the page, and a web package that draws them from
the replay document LevelUp already produces.

The Go half compiles C++ (Basis Universal and meshoptimizer, through cgo), reads the game files, and only makes sense
with a game installed and a graphics card to look at the result. The hosted server has neither.

## Decision

- **D-1 — A dependency on the fork, by `replace`, until the contributor merges.** The module is declared
  `github.com/llampwall/infinite-theater-3d`. `apps/go-api/go.mod` requires it at the pseudo-version of a commit of the
  `integration/levelup` branch of the public fork `github.com/JGtm/installation-08`, and a `replace` points the same
  module path to the fork at the same pseudo-version. The scene is not a brique in the sense of ADR 0043: it has no
  dedicated repository of ours and no tag of ours. Removal rule: when the contributor merges the façade into his
  repository and tags it, the `replace` is deleted and the `require` moves to his tag; if he does not merge, the fork
  becomes the source and keeps the credit. Before `main`, the pseudo-version is replaced by a numbered tag of the fork,
  set by the session as for the briques (done on 2026-12-07: tag `v0.1.2-levelup.1` of the fork, same commit; `require`
  and `replace` both carry it). The scene requires newer versions of two briques (`halo-infinite-map-images`
  v1.5.0, `halo-infinite-files-reader` v1.3.0); LevelUp's `go.mod` follows.
- **D-2 — Build tag `scene3d`.** The scene is compiled only with `-tags=scene3d`. The desktop server build passes it
  (installer script, development script, release workflow); the hosted build, the Linux CI jobs and the usual tests do
  not. Without the tag, the adapter package is a stub whose `Open` returns `ErrUnavailable`. The Windows CI job builds
  the desktop server with the tag and plays `go test -tags=scene3d ./internal/scene3d/... ./internal/archlint/...`;
  without it no tagged file would ever be compiled in CI. The toolchain is the one cgo already uses (MinGW ucrt64,
  gcc and g++).
- **D-3 — One adapter package, held by a guard.** `internal/scene3d` is the only package that imports the scene. Its
  files that import it carry `//go:build scene3d`; the tests of the adapter that need the scene carry it too. The
  guard `archlint.TestSceneImporteSeulementParSonAdaptateur` reads every Go file of `apps/go-api`, tests included, and
  refuses an import of the scene outside that directory (a sub-package does not count), or in a file whose build
  constraint does not exclude it when the tag is absent. The exception list is empty, and the guard fails when no
  file imports the scene any more, so that it leaves with the dependency. The rest of LevelUp sees only the adapter's
  own types, which keeps the scene's types out of `service`, `api` and `port`.
- **D-4 — First read of the game by LevelUp's production server.** Until now the game installation was read by
  research tools and by tests under the `gamefiles` tag. The desktop server now reads it in production, to build maps
  and libraries on demand. The path of the installation comes from a setting the player chose in the Games tab
  (`app_settings.json`), validated before it is stored, and is passed to the adapter as a parameter. It never comes
  from the environment: the shell removes `LEVELUP_*` from the server's environment, and `os.Getenv` stays confined to
  `internal/config`. Nothing is built unless a replay is opened in 3D, and not when the free space left would fall under
  the guard of the plan; the 2D replay stays available in every case.
- **D-5 — Folder of the 3D files.** The scene writes its files (registered matches, built maps and object layers,
  weapon, armor, first-person and coating libraries) under one data folder that the adapter receives. It is chosen by
  the player, defaults to a folder under the data root resolved by `PathResolver` (never a hand-built `data` path), is
  created by the scene when missing, and holds game-derived files that never enter the repository. Its size cap and
  its cleaning are the server's rules, not the scene's.
- **D-6 — Environment variable read by the scene.** The scene reads `IT3D_EKUR_DIR` (an existing export of the
  community coating reference; when unset it builds its own under the data folder). LevelUp does not set it and does
  not read it: the variable belongs to the scene, and the adapter documents it. This is not an exception to the rule
  that LevelUp reads the environment once, in `internal/config`: LevelUp reads nothing here.
- **D-7 — One host per process.** The scene allows a single open host per process; the adapter returns
  `ErrAlreadyOpen` for a second one and the host is closed with the server.
- **D-8 — Provenance and credit.** The scene is distributed under the GNU AGPL v3 with an additional term (section 7(b)):
  the contributor's copyright line and author attributions are kept in every copy or modified version, including in
  LevelUp's notices. The scene carries code ported from Ekur (GPL-3.0-or-later, headers kept in the files that carry
  it), Basis Universal (Apache-2.0), meshoptimizer (MIT), and others listed in its `NOTICE.md` and
  `third_party/README.md`. LevelUp's `NOTICE` and the credits of the release take them over at the closing of the plan.
  No game asset is distributed: everything the scene serves is built on the player's machine from the player's own
  installation. The dependency is declared by LevelUp, itself AGPL-3.0, with the contributor's credit unchanged.

## Licensing

Decision of the user, 2026-11-30. The desktop server built with the `scene3d` tag links GPLv3 code: the Oodle
decoder (`ooz`, derived from powzix/ooz) of the files-reader brick, reached through the scene module and through the
map-images brick (`himap -> himodule -> ooz`), and through the adapter's own reading of the game installation
(`internal/scene3d`). This is allowed because LevelUp is AGPL-3.0 and section 13 of the GPLv3 permits combining a
GPLv3 work with an AGPLv3 one. The hosted server never links it: it is built without the tag, and
`cmd/server/licence_gplv3_test.go` enforces it on two walks of the import graph (without the tag, no forbidden
package at all; with the tag, `ooz` only through `internal/scene3d`). Since 2026-12-10 the scene module also carries its own copy of the same decoder (package `third_party/files-reader/ooz` of the module, GPLv3, symbols kept in a namespace so that it links next to the brick copy); it is reached only through the scene module, hence only through `internal/scene3d`. The decoder and its upstream source are listed
in `apps/desktop/THIRD_PARTY_NOTICES.md`, which the desktop package ships.

## Consequences

- The hosted server and every test run without the tag compile no C++ from the scene and carry no import of it
  (checked by `go list -deps ./cmd/server`: no package of the scene without the tag).
- A change in the scene's façade is a new pseudo-version (then a tag) of the fork and a bump of the `require` and the
  `replace` together; the web package of the scene and the Go module must designate the same commit.
- Opening the host, the registration of matches and the routes of the scene are wired in later lots of the plan; this
  ADR carries the rules they follow.

## Amendment of 2026-11-30 — Tasks tab, and a 3D folder shared by two servers

Current state, short. The server remains the only place that decides; the shell and the web page only show it.

**Tasks tab (`/admin/tasks`).** The administration area has a "Tasks" tab that follows and manages the 3D preparation
queue of the computer, one section per type of job (the 3D replay preparation today; the highlight clips join it
later as a second section). It is offered only when the deployment gives the capability `can_use_game_install`
(server side `UseGameInstall`, desktop profile); without it the tab says that no background task is followed here.
The routes are mounted under the same capability, next to `GET /api/v1/desktop/replay-3d/state` (the overall state:
queue, space used, cap, free space, libraries, recent failures and ready replays) and `POST .../purge`:
`POST /api/v1/desktop/replay-3d/jobs/promote` (move a request to the front), `.../jobs/cancel` (remove a queued
request or stop its build), `.../jobs/retry` (retry one failure, or every retryable failure) and
`.../jobs/clear-failures` (empty the list of recent failures). The preparation loop takes one job at a time, so a
single job works on the graphics card by default; a setting for more is planned with the clips.

**One 3D folder for the installed application and `make desktop-dev`.** Two servers may open the same folder
(`replay_3d.dossier`). What belongs to the folder is shared; what belongs to a server is not.

- **Build gate.** The scene exposes `theater.BuildGate`, a hook added by commit `d242116b` of `integration/levelup`
  (the pseudo-version of D-1). `internal/scene3d/gate.go` implements it with kernel file locks, one per build key,
  under `<3D folder>/.verrous/`: two servers never build the same unit at once. `presence.go` adds one presence lock
  per open host in the same folder (`HostPresent` answers "is a host open there, in any process", and removes the
  leftover file of a dead host).
- **Per-server state.** The queue and the index carry the tokens and matches of one server, so they live under
  `<Data>/replay3d-state/` (`PathResolver.Replay3DStateDir()`), not in the 3D folder. The old location, at the root
  of the 3D folder, is adopted once, only when the state folder holds neither file and no other host is present on
  the 3D folder.
- **Ready replays removed by another server.** The index of a server marks a match ready until it sees its files go; a
  removal made by ANOTHER server on a shared 3D folder, or by hand, leaves no trace in it. Two re-reads correct it, both
  written to this server's own index only: when a match is opened and the scene answers "absent" for a quality the index
  holds ready, that quality goes back to not ready; when the preparation loop starts, before it builds anything, every
  ready match whose map shows no built file in the folder measure (or that the scene no longer registers) goes back to
  not ready. The list markers of the match tables read the index only, so they follow these two corrections.
- **Format stamp.** `<3D folder>/levelup-format.json` holds the newest build format and variant revision any server
  put there. It is never lowered: a server writes it only when newer than itself. A server whose format is older
  opens the scene on its own default folder instead, logs it and says it in the Games tab (`format_notice` of the
  overall state), so that it does not rebuild the newer files on every alternation. The stamp is read again on every
  pass of the preparation loop, before any build it launches: a server already open on the shared folder when another
  one stamps a newer format closes its host and reopens the scene on its default folder, leaving its queue intact.
- **Common last opening and cleaning.** Each opening of a map touches one empty file under
  `<3D folder>/levelup-opened/`; its modification date is the common last opening. The cap eviction orders maps on it,
  falls back on the server's own index when it is missing, and, while ANOTHER host holds a presence on the folder,
  never removes a map opened less than 15 minutes ago (`replay3dcache.ProtectedWindow`), by any server; a server alone
  on its folder applies no window and keeps the cap as before. The date of the map on display is touched again every
  10 minutes by a loop of its own, whatever the queue is doing. A removal the scene refuses because another process builds the map
  is counted (`replay3d_evict_refused_total`), left in place, and the plan goes on with the next map. In the same pass,
  the build lock files that no map, match or library calls any more and that nobody holds are purged
  (`Shared.PurgeBuildLocks`).
- **One cap per server.** The size cap is the setting of each server; two servers on one folder each hold it, the
  eviction seeing the whole folder.
- **Relocation.** `levelup replay3d move --to <folder> | --default | --adopt <folder> [--resume]`
  (`internal/replay3dmove`, a gesture of the user, never run by the program) moves the folder, brings it back to
  the default, or joins an existing one. It refuses while a scene is open on the origin or the target; `--adopt`
  checks the presence on the origin only, since nothing is written to the shared folder. `--resume` applies to
  `--to` and `--default`. See `docs/COMMANDS.md`.

## Amendment of 2026-12-01 — The web contract is the package's, not a copy of it

Current state, short. LevelUp writes no adapter of the scene's web contract by hand.

- **Types.** The web package ships its own declaration (`scene3d.d.ts`, the `types` field of its `package.json`).
  LevelUp declares no module for it: a local declaration would hide the package's and the gaps between the two
  would stop being visible to the compiler. The guard `scene3d/sceneContract.guard.test.ts` refuses a
  `declare module '@jgtm/infinite-theater-3d-scene'` anywhere in `apps/web`.
- **Document.** The page hands the scene the document EXACTLY as `GET .../replay/3d/document` serves it
  (`host.document`, type `ServedReplayDocument` of the package, which LevelUp imports and does not copy). The scene
  prepares it itself, once per document object. LevelUp keeps no copy of that preparation (the same guard refuses its
  names) and does not pass the document through the 2D boundary (`normalizeReplayDocument`) for the scene.
- **What LevelUp still adapts.** Only what belongs to LevelUp: the action the 2D already computed
  (`scene3d/scene3dAction.ts`). It gives the scene the inks only the 3D reads (the overshield carried by the body,
  the cell edge of the shroud bubble, the `plasma_green` tint that LevelUp's server never publishes), dates each shot
  at the fractional frame from the `o` offset of the raw document, and renames the vehicle shot source and its mount
  to the scene's names. The compiler checks all of it against the package's types.

## Amendment of 2026-12-02 — The other matches of a built map prepare themselves

Current state, short. A map built for one match serves every match played on it; a match adds only its own layer
(on a Forge map, a variant layer of tens of megabytes and about thirty seconds; on a native map, to be measured). Once a
match is ready in Standard, LevelUp queues the other matches of the same map without a click (`service/replay3d/same_map.go`).

- **Setting.** `replay_3d.meme_carte_auto`, a boolean, on by default; shown in Settings > Games, section 3D replay,
  when the 3D replay is on. Turning it off removes the not-yet-started background jobs from the queue; turning it on
  again makes one catch-up pass.
- **Trigger.** At the end of every Standard job that ends ready, and once when the scene opens (catch-up), for every map
  the index holds as built (a match ready in Standard), the map of the job that just ended first. Matches are those of the last 30 days (`port.Replay3DSameMapWindow`, on the canonical start time; older ones prepare when opened) of
  followed players with a 2D replay and a mode the replay handles, read through `port.Replay3DSameMapSource` (reads only,
  `platform/duckdb/replay_same_map_repo.go`, bounded by one map and the followed players). Not queued again: a match
  that is ready, queued or running, that failed, that the player cancelled or freed, or that was already tried in the
  background in this process.
- **Link between a match and its map.** The scene keys a map by the module of the map, or by the map's asset id for a Forge
  canvas, read from the first chunk of the film at registration. LevelUp cannot compute that key for a match the scene has
  not registered, so it links a match to a map by `match_registry.map_id`, the asset id of the map. The map version
  (`map_version_id`) is not part of the scene's key: the variants of a Forge map are told apart by each match's layer.
- **Priority and bounds.** Below every player request and every automatic job the synchronisation queues
  (`replay3dqueue.Order`, `Background`), by recency among themselves. At most `replay3dqueue.DefaultMaxBackground` (20)
  waiting at a time, refilled at each job end until the map has no match left; the bound keeps the queue file (rewritten
  whole at each change) and the Tasks tab readable. One job at a time, none starts during a game, free-space guard: all
  unchanged. A background job is queued, and started, only when a Standard build still fits under the cache cap and the
  free-space guard: background work never evicts a map the player opened.

## Amendment of 2026-12-02 — The map seen from above is a fourth 2D background, "3D view"

Current state, short. The 2D replay offers a fourth background next to Plan, Render and Relief: the map alone seen from
above by the 3D scene, with the game's materials. Desktop only.

- **Where it comes from.** The scene renders it in the player's browser (`SceneHandle.renderTopDownImage`: an
  orthographic camera straight down whose rectangle is exactly the published calibration of the map's background, same
  origin, same step, same pixel size), cut by the heights of the walkable floors of the map's relief (`floors.min`,
  `floors.max`). Nothing renders on the server: it has no graphics card and no installed game.
- **When it is made.** The first time a map is opened in 3D, once the scene has loaded the map, in the background, at
  rest: never during an export, a recording or playback, and once per map and calibration per session (`useVue3dBackground`,
  rule in `vue3dBackgroundLogic`). The page then sends the image to the desktop server and reads the background's
  calibration again, which now announces it (`vue3dImage`).
- **Where it is stored.** `PUT /players/{slug}/matches/{id}/replay/background.vue3d`, mounted only under the deployment
  capability `UseGameInstall` (read on `/bootstrap` as `can_use_game_install`, never from the profile). The body is the
  image (PNG or WebP, 24 MiB at most); the page sends the calibration it rendered with, which must equal the background's
  exactly (409 otherwise), and the server checks that the body decodes as the declared type at the calibration's size
  (422 otherwise). The image and a copy of the calibration go to `<Data>/titles/{title}/map_vue3d/` (`PathResolver.MapVue3DDir`):
  never in the published backgrounds tree (ADR 0049 D-6 would take a `.json` there for a sidecar) and never in the repository.
  It is served by `background.png?variante=vue3d` on the replay route only (the Tactical route refuses the variant),
  revalidated at each read since it is rewritten under the same address.
- **A stale background is an absent background (ADR 0049 D-15).** At every read the stored calibration is compared with
  the published sidecar's. Different, unreadable, unknown version or missing image: the route answers as for an absent
  background, `vue3dImage` leaves the served calibration, the 2D falls back on the Plan, and the next opening of the map in
  3D makes the image again. A recooked background that moves its origin or size therefore retires the image by itself.
- **The 2D.** "3D view" joins the choice of backgrounds only when the served calibration announces the image. It is laid
  like the Render (same calibration, same opacity mask of the floor cut, ADR 0049 D-3), has no lines and no relief of its own,
  and is the last of the choices. The other 2D views (Tactical, "Ground occupation") never offer it and lay the Plan in
  its place when it is the retained preference.
- **No game element is distributed (D-8 unchanged).** The image is built on the player's machine from the player's own
  installation and stays there; it is not published, not copied to the repository and not served by the hosted server. Publishing
  such images (a Tactical or hosted use) would be a separate decision, since it contradicts D-8 to the letter.

## Amendment of 2026-12-08 — The "3D view" images are published, and the view is called "Satellite"

Decision of the maintainer, 2026-12-08. It amends D-8 and the last two bullets of the amendment of 2026-12-02 (the image
"stays on the player's machine", and the Tactical route "refuses the variant"). The history above stays as written.

- **D-8, amended.** The top-down images of the maps are now published in the repository, next to the map backgrounds. They
  are renders, made by the scene, of the map elements of Halo Infinite; they are not game files, but they remain content
  of the game's owners and fall under section 4 of `NOTICE`, on the same footing as the other map images. The other
  clauses of D-8 are unchanged: no game file is distributed, and the scene's credit is kept.
- **Where and how.** `data/titles/{slug}/reference/map_backgrounds/<key>.vue3d.webp`, WebP only, as the page produced it. The map's
  sidecar `<key>.json` declares it in a field `vue3d` that holds `image` (the file name) and `calibration` (a copy of the
  calibration of the background at the time of the render). Only `internal/mapfondsidecar` reads and writes the field.
- **A stale image is an absent image (ADR 0049 D-15, unchanged in its rule).** An image is used only when its copy of the
  calibration equals the published calibration of the sidecar. Otherwise it is as if it did not exist. A cooking that keeps
  the calibration keeps the field; a cooking that changes it removes the field and the image.
- **Order of the sources.** The published image is served first, by every deployment (hosted, desktop, demo). Failing
  that, and on the desktop only, the local image of the amendment of 2026-12-02 is served, from
  `<Data>/titles/{title}/map_vue3d/` (`<key>.webp` and `<key>.calage.json`). The local image keeps its own stale rule.
- **The route.** `background.png?variante=vue3d` is now accepted by the replay route and by the Tactical route. An unknown
  or stale image answers as an absent background.
- **Three views, one name.** The image is offered in the 2D replay, in "Ground occupation" and in Tactical, under the label
  "Satellite" (French and English). When it is offered, "Satellite" replaces "Render" in the choice of backgrounds.
  Where it is not offered, the choice is unchanged.
- **Made once, outside the repository.** The images are produced by the maintainer, on a machine that has the game, with a
  tool kept outside the repository that drives the scene. They are then added to the repository by one gesture,
  `mapfond-build --vue3d-seul --vue3d-depuis <folder>`. It checks each image (published sidecar, WebP, calibration copy
  equal to the sidecar's, decoded size equal to the calibration's) and reports the images added, those already identical,
  and those set aside with the reason. The folder it reads is never modified. The server still renders nothing.
- **Images arrive cut, the gesture checks it.** The maintainer's rendering tool cuts each image to the silhouette of the
  default background (the alpha of the plan image, else of the rendered image), widened by 1 metre (a square dilation,
  rounded up to whole pixels), everything else being fully transparent. The gesture adds the bytes as they are and
  refuses an image that keeps an opaque pixel (alpha above 127) outside that zone, or whose silhouette is covered under
  5 % (empty). The calibration does not change, so positions stay exact.

## Amendment of 2026-12-08 — The scene keeps a map once for all the matches played on it

- **Key = map and quality.** The scene's session cache used to key a loaded map by the served path, which carries the
  match id: a second match on the same map downloaded and decoded it again. The server now serves the map's key in the
  state of a built match (`map_key`, the key the scene gives the map in its folder), the web page hands it to the scene
  (`SceneHost.mapKey`), and the scene keys its cached map by that key and the quality. The session keeper of the page
  keys by the same pair, so opening another match on the same map frees nothing. Without a key (match not built yet),
  both fall back to one map per match, as before. The variant layer stays per match.
- **The cache cap does not change** (512 MiB, shared with the libraries). A map whose counted size does not fit under it
  is still evicted when its scene closes and loaded again at the next opening; the key helps the maps that fit (the
  Forge maps and the lighter native ones). Raising the cap would cost 2 to 2.5 times its value in memory (the GPU copy).

## Amendment of 2026-12-10 — A permanent fork, a scene called inside the server, a network LevelUp lends

This amendment replaces what the decisions above say about the dependency on the fork (D-1), the build gate, the
revision of the scene's cache, the scene's source of game and Halo data, and the map key of the 2026-12-08 amendment.

- **The fork is permanent (D-22 of the plan).** Since the base LevelUp had taken, the contributor published
  versions 0.2.2 to 0.2.8 (182 commits) without answering our pull requests; merged on our side, they only collided
  with his own copy of the film decoder. The fork `github.com/JGtm/installation-08`, called Hindsight in our
  credits, is therefore the source of the scene, not a stopgap. The `replace` in `apps/go-api/go.mod` points at a
  numbered tag of the fork (`v0.2.8-levelup.N`, branch `integration/hindsight`; the exact tag is the one `go.mod` names) and is no longer removed "when the
  contributor merges". We merge HIS versions into the fork, never the other way round, once per LevelUp version.
  The pull requests stay open on his side, with nothing waited for. The module path stays
  `github.com/llampwall/infinite-theater-3d`, so that a later return to his repository only changes the `replace`.
- **Two tools keep the fork honest.** `tools/upstream-watch` (in the fork) lists what his new versions change in his
  decoder code, so that each change is carried into OUR decoder by hand, with credit. A contract test of the fork
  (`internal/build/publishedcontract`) fails when the scene reads a channel our replay document does not publish
  (renamed field, missing channel). The host entry `mountScene` adapts the document exactly as LevelUp serves it, with
  the same `fromPublishedDocument` as the standalone fetch, and its test feeds the published shape (fixed on 2026-12-11
  after the final review: the entry had read the application's shape, so a host lost damage, gestures, reloads, vitals
  and crouch). The fork's workflow `levelup-guards` runs these guards, `genhostserver --check` and the embed tests on
  every push to `integration/hindsight` and `pr/**`.
- **The scene is called from inside the desktop server.** The scene's own server layer (134 files) is generated into
  the fork's `internal/hostserver` by `tools/genhostserver`, which leaves the contributor's files intact; its
  `routes.txt` sorts every route of his application (served, or refused), and an unsorted route stops the generation.
  The package `theater` opens that layer in the process of the desktop server: LevelUp calls it, it does not start a
  program next to it. The build tag `scene3d` and the stub `ErrUnavailable` do not change.
- **The film decoder is the published one.** The scene no longer carries its own reading of the film: it reads the
  document of the published decoder (v1.11.1 here), and the copies of the briques it still needs live inside its own
  module. LevelUp reads one decoder only.
- **The network is LevelUp's.** The scene takes no source and no token of its own. `theater.Config` receives an
  `HTTPClient` and a `Credentials` function. LevelUp lends a client whose transport carries the network guard
  (`netguard`, surface `scene3d.halo_api`): the scene copies the client and calls `client.Do`, so a guard placed in a
  `haloapi.Doer` would never be consulted; it lives in the `Transport`, where redirections pass too, and a test fails
  if it leaves it. The scene removes the Spartan and Clearance headers from redirections itself. Tokens come from the
  canonical helper (`tokencache`, ADR 0023): the player of the call is set in the context, and a 401 or 403 refusal
  replays the registration once with fresh tokens of the same player. Without a client, the scene has no network
  (`ErrNoNetwork`).
- **Locks and revisions belong to the scene.** The scene takes its own build locks (`<data>\locks`, its own
  `buildlock`), so LevelUp's `Gate`, `BuildGate`, `BuildRevision` and the purge of orphan locks are gone; so is
  `Usage.Textures`, which the scene stopped producing. Nothing in the scene's cache depends on the executable's
  revision (`TestNoCacheKeyReadsTheExecutable`), so nothing of LevelUp's revision is passed. The 3D folder shared by two
  servers keeps its presence and last-opening files under `.verrous/` and its state under `<Data>/replay3d-state/`.
  Old `.verrous/build-*.lock` files of earlier versions stay on disk; nothing reads them.
- **A missing game is a typed error.** `theater.ErrGameNotFound` is mapped to `domain.ErrReplay3DGameNotFound`, and the
  state of the libraries says so in each language (`replay3d.libraries.game_not_found`) instead of a generic failure.
- **The map key is the scene's.** The 2026-12-08 amendment had the page hand the map key to the scene
  (`SceneHost.mapKey`). The scene now derives the key of a loaded map itself; the page keeps the key only for its own
  session keeper, so that opening another match on the same map still frees nothing.
- **The page.** The scene mounts on `SceneHost.document`, and the page releases the scene's session (`releaseSceneSession`)
  when it is left.
- **Credit.** The acknowledgments name Hindsight (the maintained fork of the scene) next to the contributor.

## Amendment of 2026-12-29 — An unpublished upstream commit, drawn on the page

- **Two merges into the fork.** The contributor's published `v0.2.11` first (tag `v0.2.11-levelup.1`), then his
  unpublished commit `4a2f260e`. This is an exception to "we merge HIS versions" (amendment of 2026-12-10). The first
  tag is the fallback if the second merge is too slow or too heavy on memory; going back to it also brings back the
  map key below, which that tag still needs.
- **Published versions.** The second merge is tag `v0.2.11-levelup.2` of the fork (commit `eee8d479`), whose Go module and web
  package LevelUp requires together. It reads the film decoder `v1.13.1` (document schema 177), the version LevelUp requires.
- **Kill effects off by default.** Tag `v0.2.11-levelup.3` (commit `a1c5e703`) only changes that default: the players' cosmetic
  kill effects are not prepared at the open nor drawn. LevelUp shows no switch for them. To check at each upstream merge.
- **Faster opens, same picture.** Tag `v0.2.11-levelup.4` (commit `f405d900`): late objects linked in the same task share one
  hidden draw, a weapon model lying on the ground is measured once, a map's plants are compacted with kept tables, and a closed
  match is no longer held by the last frame's module lists. Ours, to keep at each upstream merge.
- **Drawn on the page.** The host entry keeps the scene on the page. Upstream's separate drawing thread is not used: it
  would lose the map kept between two matches and the work started before the document arrives, and it does not receive
  the server base of a host page.
- **The map key is replaced by the address of the map file.** This replaces the map key of the amendments of 2026-12-08
  and 2026-12-10. The host hands nothing: the scene asks `GET .../matches/{id}/mesh/file`, gets
  `/api/maps/{key}/mesh.glb` (the same for every match of the map, another one after a rebuild) and keeps the decoded
  map under it. LevelUp relays both under `/scene3d`, behind the same session and capability as the rest, and no longer
  serves `map_key` in the state of a match.
- **A game still downloading is a typed error.** `theater.ErrGameDownloading` is mapped to
  `domain.ErrReplay3DGameDownloading`. The Games tab says it, a match not built yet stays queued and says it too
  (`waiting_for_download`), and a match already built opens. The shared libraries are asked for again every two minutes, and
  the queue resumes by itself.
- **Texture encode cache.** The scene caps it at 2 GiB (`<3D folder>/cache/ktx2`, least recently used removed). It is
  part of the scene's `Other` bytes: neither LevelUp's map cap nor the sizes of the Games tab count it.
- **Formats.** Map build 160 and layer revision 19: the format stamp of a shared 3D folder rises, and a server still on
  the older scene falls back to its default folder and says so; nothing is removed. Libraries are now built per
  revision (`<name>/r<revision>`), and a vehicle library is added.
