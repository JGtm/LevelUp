# ADR 0051 — 3D replay: how the contributor's scene is integrated

Status: accepted (2026-11-30), first integration code (plan lot 1) written on the same date.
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
  set by the session as for the briques. The scene requires newer versions of two briques (`halo-infinite-map-images`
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
package at all; with the tag, `ooz` only through `internal/scene3d`). The decoder and its upstream source are listed
in `apps/desktop/THIRD_PARTY_NOTICES.md`, which the desktop package ships.

## Consequences

- The hosted server and every test run without the tag compile no C++ from the scene and carry no import of it
  (checked by `go list -deps ./cmd/server`: no package of the scene without the tag).
- A change in the scene's façade is a new pseudo-version (then a tag) of the fork and a bump of the `require` and the
  `replace` together; the web package of the scene and the Go module must designate the same commit.
- Opening the host, the registration of matches and the routes of the scene are wired in later lots of the plan; this
  ADR carries the rules they follow.
