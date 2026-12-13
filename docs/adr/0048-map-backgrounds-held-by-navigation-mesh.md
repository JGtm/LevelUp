# ADR 0048 — Map backgrounds held by the navigation mesh, wall plan and orientation

Status: accepted (2026-11-13); implemented on the `feat/fonds-navmesh-natif` work of the same date.
Source: the navigation-mesh work on native and Forge map backgrounds, validated on screen on 2026-11-13 (twenty native
backgrounds recooked and reviewed).
Relates to: ADR 0043 (the bricks are published; the mesh decoder and the cooking options live in them), ADR 0041
(brick boundaries), ADR 0034 (the film decoder owns `replay.MapBackground`), ADR 0011 (adapters), ADR 0044 (the web
client reads capabilities, not profiles).
Amended by: ADR 0049 (2026-11-18): a third background (Relief), the "Terrain occupation" background control, Live Fire
with a mesh, two sidecar fields (D-3, D-4, D-5, D-8).

## Vocabulary

- **Navigation mesh**: the Havok `hkaiNavMesh` of a map, a set of walkable faces over shared vertices. It is the game's
  own description of where a player can stand.
- **Rich background**: the top-down image cooked from the map geometry (`himap`), with its calibration. It is what the
  player sees.
- **Wall plan**: the boundary edges of the mesh, the edges that exactly one face carries (walls, voids, platform
  edges), in world metres. It exists in two forms drawn from the same mesh, the same retained components and the same
  calibration: an image and a vector (D-3).
- **Sidecar**: the `{key}.json` file next to each background image, `replay.MapBackground` plus, since this ADR, `plan`
  (the vector) and `planImage` (the name of the plan image).

## Problem

The rich background keeps matter that is not playable (roofs, skybox, props above the play level), and on some maps
the surface it draws is not the one players run on. The roster of fixes was a per-map tuning of masks and thresholds,
each judged by eye. The game already ships the answer: the mesh of every native map is inside its module, and the
Forge maps have one in the repository (`navmesh.blob`). A second need appeared with it: a 2D view of positions is
unreadable without the walls, and a map is often easier to read turned.

## Decision

- **D-1 — One decoder, two sources.** A native map takes its mesh from a resource of its `any` module (signature
  `ucsh`, contiguous Havok tag files found by the `TAG0` signature); a Forge map takes it from `navmesh.blob`. Both go
  through `hinavmesh` of `halo-infinite-files-reader` and the one `OptionsNavmesh` of `halo-infinite-map-images`
  (`himap`); the two cooking chains do not carry their own mesh code.
- **D-2 — The rich background stays the base; the mesh frames and arbitrates.** The mesh never replaces the image. It
  clips (matter outside the mesh, dilated by a margin, is erased; 0.5 m by default, `himap.MargeNavmesh`, the margin of both chains; the clipping is on by default on a native
  map and off by default on a Forge map) and it supplies the ground reference that a high surface is projected onto. Per-map levers in
  `map_fond_reglages.json`: `rogneAuNavmesh`, `margeNavmesh`, `toleranceNavmesh`, `maillageNiveauHaut`, `navmeshMode`, `sansNavmesh`,
  each with its `raison` and `gateLe`.
- **D-3 — The wall plan has two forms drawn from the same mesh: an image and a vector.** The image,
  `<key>.plan.webp` (`MapBackground.planImage`), has the dimensions and the calibration of the background; it is the
  "Plan" background, the client's default. The vector, `MapBackground.plan`
  (`MapBackgroundPlan { source, vertices, faces, edges [[x1,y1,x2,y2]] }`), holds the boundary edges in world metres,
  rounded to the millimetre, in the frame of the calibration; the web client draws it as a static layer between the
  background and the zones, over the "Rendu" background only (the "Plan" image already carries the walls). A map whose
  sidecar has no `plan` has no `planImage`, and the client serves the "Rendu" background.
- **D-4 — Orientation is part of the single projection, per map, shared by every 2D view.** The map turns by quarter
  turns, clockwise on screen, in the world before projection (`CanvasView.orient`, `projectTo`), so only the terrain
  turns and pixel-space text stays upright. The choice is stored per map in the browser
  (`replay-orientation.<mapId>`) with the wall-plan switch (`replay-show-wall-plan`). The replay, the Tactical tab and
  "Terrain occupation" read the same two preferences through `useMapViewPreferences`; only the replay holds the control.
- **D-5 — A map without a mesh is a named degradation.** Either its module carries no mesh (Live Fire,
  `sgh_interlock`) or, for a Forge map, the repository holds no `navmesh.blob`: the map is cooked by the historical
  chain, the sidecar lists the degradation in `degradations` (`aucun maillage de navigation dans le module any`,
  `aucun maillage de navigation au depot (navmesh.blob absent)`) and carries no `plan` and no `planImage`. The web client
  treats a missing plan as normal, not as an error. A read that fails while the mesh exists splits by source (amendment
  of 2026-11-17): on a native map it is an error of that map's cooking, which is reported and not published; on a Forge
  map whose `navmesh.blob` is present but unreadable, the cooking logs a warning, publishes the background without a
  plan, and lists no degradation in the sidecar.
- **D-6 — A secondary mesh is ignored and counted.** A module may carry several meshes; the largest readable one is
  used, the others are reported (`secondaires`) and the unreadable candidates too (`illisibles`).
- **D-7 — `--plan-seul` redoes the plan without recooking.** For each map whose mesh is readable (a Forge map whose
  blob is present, a native map whose module carries a mesh) and whose sidecar is published, `mapfond-build --plan-seul`
  rewrites the vector (`plan`) AND the plan image (`planImage`), and leaves the background image, the calibration, the
  statistics, the degradations and `generatedAt` as they were. A map without a mesh or without a sidecar is left
  untouched.
- **D-8 — One reader and writer of the sidecar in LevelUp.** `internal/mapfondsidecar` reads and writes the complete
  sidecar. The film decoder's `replay.MapBackground` ignores `plan` on reading and would drop it on writing, so any tool
  that rewrites a sidecar (`mapfond-webp -convertir`, the build) goes through that package.

## Current state

Counted on the published directory `data/titles/halo_infinite/reference/map_backgrounds/` (339 files):

- 114 sidecars (`*.json`), 114 background images, 111 plan images (`*.plan.webp`, 7.3 MB), 111 sidecars that carry a
  `plan` and a `planImage`: 19 from a native module (`navmesh module any`), 92 from a Forge `navmesh.blob`.
- Three sidecars carry neither: Live Fire (`sgh_interlock`; no mesh in its module) and the two Thunderhead variants
  (`28a3ac28-...`, `37bc3df6-...`; no blob in the repository). The cooking names the Forge degradation since
  2026-11-16; the two published Thunderhead sidecars do not list it yet and get it at their next cooking.
- Of the 18 catalogue maps whose module is installed on the measuring machine, 17 hold a readable mesh. Secondary meshes
  are not decoded on Chasm (5), Launch Site (5) and Cliffhanger (1); 13 candidate resources on 9 of these maps are
  unreadable (`bloc N hors borne`, flags `0x6402`).
- Bazaar: 2 312 vertices, 670 faces, 1 110 edges in the published plan. On Bazaar the reference substitution is not
  exercised; the gain is the clipping.

## Consequences

- The decoder and the cooking options are changed in the two brick repositories and adopted by a `require` bump in
  `apps/go-api/go.mod`; a pseudo-version is allowed on a working branch, the tags are required before `main` (ADR 0043,
  amendments of 2026-11-12 and 2026-11-13).
- A new native or Forge map needs no code: cook it with `mapfond-build --maps`, then convert the sidecar with
  `mapfond-webp -convertir`. A Forge map needs its blob first (`mapnav-fetch`). Levers are added to
  `map_fond_reglages.json` only where a map was judged.
- The sidecar grows by the vector (up to a few thousand edges, 11 MB for the 114 sidecars) and the directory by the
  plan images (7.3 MB). Both are served with the calibration (`planImage` is read through the background route,
  `?variante=plan`).
- Unreadable and secondary meshes are a known, counted gap, not a silent one: widening the decoder to them is a change
  of the brick, judged map by map.
- The vector stays sharp at every zoom and under rotation, which is why it is the form drawn over the "Rendu"
  background; the image is the form that reads at a glance and is the default. The two are redone together by
  `--plan-seul` and by a cooking, so they cannot drift apart.

## Guard-rails

- `internal/mapfondsidecar` tests: a rewrite keeps `plan`; a sidecar without `plan` serializes as `replay.MapBackground`.
- `cmd/mapfond-build` tests: the per-map levers (`reglages_test.go`, where every declared lever has an entry in the
  published file or a dated exemption); `--plan-seul` leaves a map without a blob untouched; the set of published
  backgrounds without a plan is fixed at three, and a Forge map without a blob returns the named degradation
  (`sans_plan_test.go`).
- Web: `lib/replay/orientation.test.ts` fixes the quarter-turn direction, `wallPlan.test.ts` the normalization of the
  nullable transport, `useMapViewPreferences.test.ts` the sharing of the two preferences.

## Amendment of 2026-11-16 — the wall plan is an image and a vector

The 2026-11-13 text of D-3 said the wall plan was "a vector in the sidecar, never a second image". That was never the
state of the code: from the first cooking the plan was also written as an image (`<key>.plan.webp`), which the client
shows as the "Plan" background and uses by default, and the vector is drawn over the "Rendu" background. The image was
validated on screen on 2026-11-13. This amendment brings the text to the code:

- D-3 describes the two forms and their roles.
- D-7 says that `--plan-seul` redoes both.
- "Current state" counts the published files.
- The "Consequences" no longer claim that no image is duplicated.

No code, no published file and no served output changes with this amendment.

## Amendment of 2026-11-17 — the clipping margin is 0.5 m

D-2 gave the default clipping margin as 1.5 m. The margin is `himap.MargeNavmesh`, 0.5 m, for the native and the Forge chains alike
(`OptionsNavmesh.Marge` at zero takes it; the per-map lever `margeNavmesh` overrides it). The text of D-2 states that value.

## Amendment of 2026-11-17 — an unreadable Forge mesh warns and publishes without a plan

D-5 said that a read that fails while the mesh exists is an error of the build. That holds for a native map
(`maillageNatif` returns the error, `cuitNative` reports it and publishes nothing for the map). It does not hold for a
Forge map: `maillageForge` logs a warning (`maillage de navigation illisible, fond publie sans plan`), cooks the map
without a plan (or, when the map takes its ground reference from the mesh, leaves the reference to the anchors), and
returns no degradation, so the sidecar says nothing about the missing plan. `TestMaillageForgeBlobIllisibleNeDitPasSansMaillage`
fixes that no degradation is returned.

Decision: the warning stays. A background without a plan is worth more than no background. The cause of the unreadable
blobs is still to be investigated; until it is, the only trace of such a map is the warning in the cooking log. The text
of D-5 states the behaviour above. No code changes with this amendment.

## Amendment of 2026-11-29 — the wall plan vector is no longer drawn by the client

Each map background keeps only what is its own: the "Plan" image carries its walls, the "Relief" its relief lines, the
"Rendu" nothing more. The web client no longer draws the vector `plan` of the sidecar over the "Rendu" or the "Relief"
background, in the replay, in the Tactical tab or in "Terrain occupation". The text of D-3 and its 2026-11-16 amendment
state the drawing of the vector over the "Rendu" background as it was; the amendment of ADR 0049 to D-3 (the vector
also drawn over the "Relief") is superseded in the same way. The cooking tool still publishes `MapBackground.plan` and
the API still serves it; the field has no reader on the web side.

## Amendment of 2026-12-06 — the wall plan vector is no longer served

The vector `plan` had no reader left after the amendment of 2026-11-29. The API no longer serves it:
`replaydoc.MapBackground` has no `plan` field, the OpenAPI contract and the generated web types lose `MapBackgroundPlan`,
and `replayview` stops projecting it. The sidecar file keeps `plan` (the cooking tool still writes it, `--plan-seul`
still redoes it, D-7); its type, `MapBackgroundPlan`, now lives in `internal/mapfondsidecar` with the sidecar that
stores it. D-3 reads accordingly: the vector exists in the sidecar, not in the served document; `planImage` stays served.

## Amendment of 2026-12-06 — the sidecar carries the player spawn points

The sidecar gains one field, `spawns`: the player spawn points of the map's variant, `{x, y, z, h}` in world metres
(the frame of `calibration`) with `h` the heading of the point's forward axis in degrees in [0, 360[ (same origin and
direction as `Point.H` of the replay document). It is written by `mapfond-build`, in a complete cooking and by a fifth
gesture, `--apparitions-seul`, which adds the field to a published sidecar without recooking and without touching the
image, the calibration, the plan or the relief (the pattern of `--plan-seul` and `--relief-seul`; the three exclude each
other). `internal/mapfondsidecar` stays the only reader and writer of the sidecar; `replaydoc.MapBackground.spawns`
serves the field and `replayview` projects it. A sidecar without the field reads as before.

- Native maps (amendment of 2026-12-13): the points come from the variants of the map's catalog assets, fetched by
  `mapnav-fetch -fichier map.mvar` and read from `--variantes-natives` (`<map_id>.mvar`), with the same type and axis and
  no projection. Rule for several variants, chosen on the replays of the workstation (729 matches, 78 153 lives; a life
  is attached to a point within 2 m, its first read heading compared with the axis): base = the variant with the most
  mode-tagged closers, completed by the points of the other variants not within 2 m of a kept point. Measured against
  the most-furnished variant alone (89.6 % of lives attached, 1.5 % further than 45 degrees from the read heading), the
  union (89.9 %, 1.5 %) and the base-plus-completion rule (89.9 %, 1.4 %, median 0.17 degrees): the last is kept (it
  fixes `sgh_interlock`, where the most-furnished variant leaves 2.9 % of the lives read further than 45 degrees, against 1.5 %). `forest`
  is served despite its measure (12 points, 4 % of lives attached, median 64 degrees: its variant does not hold the
  spawns played), on the user's decision of 2026-12-13.
  `btb_engine` has no readable variant (its only asset publishes no `map.mvar`).
- Source: the objects of the variant whose type (`Object.Flags`, the `m_type` of libfilmshell) is 7, with their
  `Object.Forward`; both are already read by the files-reader brick, so no brick changes. Credit: Den Delimarsky,
  libfilmshell (OpenSpartan, MIT), for the type and the axis.
- Measure: 7 208 such objects in the 94 readable variants of the variants depot; the axis of the nearest point agrees
  with the first aim heading read within 2 s of an appearance to 0.1 degrees (median over 681 lives).
- Scope: Forge maps only. The variants of the native maps (20 of the 114 files of the depot, named
  `<map>_<module folder>.mvar`) are empty files of 0 bytes, so `mapvar.Parse` fails on them ("end of buffer"); the real files are still to be downloaded; a native map is left without points, and the web
  client falls back to the aim heading, then to the plain ring.
- Reader (rule 18): the spawn-drop of the replay (`livesMarks`) attaches a life to the point within 2 m of its start and
  takes its axis (decision D-4 of the backlog plan of 2026-12-06).

## Amendment of 2026-12-06 — the wall plan depends on the mode played

Doors, gates and player blockers are not all active in every mode: a closed zone is part of the wall plan in one mode
and not in another. The sidecar gains one field, `planModes`: per family of modes, what the closers of the map's
variant remove from the common plan, with the reasons (object, name, kind, tags, position of each removing closer).
It is computed by `himap.CalculePlanParMode` (principle of OpenSpartan Cartographer, Den Delimarsky, MIT) and written
by `mapfond-build`, in a complete cooking and by `--plan-seul` (no new gesture, no recooking, the Forge Rendu
backgrounds are untouched). `internal/mapfondsidecar` stays the only reader and writer of the sidecar.

- Families: a family named by a tag of a closer (`infection`...) or `other_modes` (every mode no tag names). Status:
  `differente`, `identique`, `refusee` (guard-rail: a family removing more than 25 % of the common plan, adjustable per
  map by the lever `partRetraitMax` of the settings file) or `sans_apparition`; a map without a tagged closer carries the
  named degradation of the brick. The image of each family that differs is `<key>.plan.<family>.webp` next to
  `<key>.plan.webp`: no `.json` suffix (the decoder's background index would take it for a sidecar), converted like the
  other images by `mapfond-webp`.
- Variants of the native maps: the file `<map_id>.mvar` of each asset (`mapnav-fetch -fichier map.mvar`), read from the
  variants depot or from `-variantes-natives`. A map groups a ranked and an unranked asset sharing one background; the
  variant kept is the one with the most tagged closers (ties: the smallest asset id). A map without a readable variant
  keeps its published plan by mode as it is.
- Mode to family: the table `mappings/plan_families.toml` of the title (same format and reader as
  `spawn_families.toml`) turns the variant played into a tag. The service reads it at the match route only
  (`replay_map_background_plan_mode.go`): the image served for a match is that of its family when it differs, the common
  plan otherwise. A mode absent from the table gets the common plan and is counted (`replay_plan_mode_non_mappe`). The
  route by map (Tactique, several modes on one map) always serves the common plan. This is the single decision point;
  clients choose nothing.
- Measure: Live Fire, `other_modes` removes 38.7 m2 (4.2 %) in 2 regions, `infection` is identical to the common plan;
  Streets, 55.0 m2 (6.0 %) in 2 regions.
- Not done: the guard by played positions (a position seen inside a removed region would refuse the family). The file
  `map_positions_jouees.json` aggregates positions per map, with neither the mode nor the match of a position; the guard
  needs a new aggregation.
