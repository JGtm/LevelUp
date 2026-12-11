# LevelUp for Windows - third-party notices

LevelUp is free software (GNU Affero General Public License, version 3 only). The full text is in
the `LICENSE` file installed next to this one; the licence terms and what they do not cover are in
`NOTICE`. Source code: https://github.com/JGtm/LevelUp

(C) JGtm - LevelUp - https://github.com/JGtm/LevelUp

## Halo content (Microsoft)

Halo Infinite © Microsoft Corporation. LevelUp was created under Microsoft's "Game Content Usage Rules" using assets from Halo Infinite, and it is not endorsed by or affiliated with Microsoft.

Game Content Usage Rules: https://www.xbox.com/en-US/developers/rules

Halo, Halo Infinite, Halo 5: Guardians and Xbox, and every image, sound and piece of data taken from
the games or their services, belong to Microsoft Corporation and its licensors. LevelUp is a free
application without advertising.

Game sound effects (the replay sounds) are the property of Microsoft and its licensors, and are
removed on simple request: open an issue at https://github.com/JGtm/LevelUp/issues.

## ffmpeg and ffprobe (LGPL)

LevelUp installs the programs `ffmpeg.exe` and `ffprobe.exe` and their libraries (`avcodec`,
`avdevice`, `avfilter`, `avformat`, `avutil`, `swresample`, `swscale`, `.dll`) next to the
application. They are used for thumbnails, video encoding and stream conversion.

- Project: FFmpeg, https://ffmpeg.org - Copyright (c) the FFmpeg developers.
- Licence: GNU Lesser General Public License, version 3 (file `LICENSE.LGPL` installed next to the
  application). This build was configured without any GPL component (`--enable-version3`,
  without `--enable-gpl`; no libx264, no libx265).
- Build: BtbN/FFmpeg-Builds, release `autobuild-2026-10-31-12-59`, archive
  `ffmpeg-n8.1.3-27-g8dca1586f4-win64-lgpl-shared-8.1.zip`
  (SHA-256 `5cef7bc48e513f3cee7c881e8b2999d835541edb1846c3e89443a67f8f8556ab`).
  https://github.com/BtbN/FFmpeg-Builds/releases/tag/autobuild-2026-10-31-12-59
- Corresponding source: FFmpeg release 8.1.3, https://ffmpeg.org/releases/ffmpeg-8.1.3.tar.xz
  (the build is made from tag `n8.1.3` plus commits up to `g8dca1586f4`); the build scripts and
  the patches applied are in https://github.com/BtbN/FFmpeg-Builds
- The libraries are dynamic: you may replace the `.dll` files and the executables by another
  build of the same FFmpeg version; LevelUp looks for them first in its own folder.

## Oodle decoder (GPLv3)

The server of this application reads the game's module files with a decoder for the Oodle compression
(Kraken, Mermaid, Selkie, Leviathan blocks), used to build the 3D replay from the player's own installation of the
game. It is C++ code derived from ooz by Powzix, under the GNU General Public License, version 3, and it is linked
into the server of this application (the hosted instance of LevelUp does not carry it). LevelUp itself is under the
GNU Affero General Public License, version 3, which section 13 of the GPLv3 allows to combine with it.

- Upstream project: ooz, https://github.com/powzix/ooz (GPLv3).
- Local modifications and the binding code: package `ooz` of https://github.com/JGtm/halo-infinite-files-reader
  (file `ooz/NOTICE.md` lists them).
- Corresponding source of the whole application, decoder included: https://github.com/JGtm/LevelUp and the
  module versions named in `apps/go-api/go.mod`.

## 3D replay scene (AGPL-3.0, with an additional term)

The 3D replay of this application is the scene of the project Installation 08 (formerly Infinite Theater 3D), built into
the server (Go module `github.com/JGtm/installation-08`, fork of the project of the same author) and into the
interface (npm package `@jgtm/infinite-theater-3d-scene`). It is distributed under the GNU Affero General Public License,
version 3, with the additional term of section 7(b) below. Source code of the scene:
https://github.com/JGtm/installation-08 (the exact commit is the one named in `apps/go-api/go.mod` and
`apps/web/package.json`).

Copyright (C) 2026 Jordan Hewitt (https://github.com/llampwall).

Additional term under section 7(b) of the GNU AGPL v3, for the material copyrighted by Jordan Hewitt, as written in the
`NOTICE.md` of the scene: every copy or modified version must preserve the copyright line above and the author
attributions in this file and in the Credits section of the README of the scene, and a modified version that displays
Appropriate Legal Notices must include that author attribution in them.

Author attributions of the scene (its README, Credits section):

- JGtm: LevelUp and its published modules (halo-infinite-map-images, halo-infinite-files-reader, halo-infinite-film-decoder,
  halo-api), on which the scene builds; the replay sound set was hand-produced by LevelUp.
- TheHaloArchive: Ekur (Copyright (c) 2026 The Halo Archive, GPL-3.0-or-later), the coating reference; see below.
- Den Delimarsky: OpenSpartan's libfilmshell (MIT), whose vocabulary the film decoder maps to (no code included).
- Gravemind2401: Reclaimer (GPL-3.0), whose sources informed some tag layouts (no code included).
- Andy Curtis: SPNKr, whose reading of the highlight and medal events the film decoder builds on (no code included).
- hcs: ww2ogg, the basis of the Go port that repacks the game's voice lines into Ogg.

### Ekur (GPL-3.0-or-later)

Parts of the scene are translated from Ekur 1.3.1 by TheHaloArchive (https://github.com/TheHaloArchive/ekur,
Copyright (c) 2026 The Halo Archive, GPL-3.0-or-later): the coating reference (armor, weapon and first-person coatings),
the choice of the sections of a Forge object's model to draw, and the resolution of a layered material through the game's
style tables. The translated files keep Ekur's copyright line in their header; the scene does not vendor a separate copy of
Ekur's licence file. GPL-3.0-or-later code can be combined with the AGPL-3.0 of this application (section 13 of both
licences). The coating reference is built from the player's own installation of the game, on the player's computer.

### Basis Universal (Apache-2.0)

The scene compresses the textures of the maps with Basis Universal, and the interface ships its transcoder
(`basis_transcoder.js` and `basis_transcoder.wasm`, copied unmodified from the `three` package).
Basis Universal, Copyright (c) 2016-2026 Binomial LLC. All rights reserved except as granted under the Apache License,
Version 2.0 (https://github.com/BinomialLLC/basis_universal/blob/master/LICENSE). "Basis Universal" is a trademark of
Binomial LLC. Its bundled Zstandard is Copyright (c) 2016-present, Facebook, Inc., BSD license.
Redistributions or derivative works must include a readable copy of the attribution notices of this notice (Apache
License 2.0, section 4(d)); the software is provided "as is", without warranty of any kind (sections 7 and 8).
Source: https://github.com/BinomialLLC/basis_universal

### meshoptimizer (MIT)

The scene compresses the geometry of the maps with meshoptimizer (https://github.com/zeux/meshoptimizer, v1.3), and the
interface decodes it with the decoder that three.js ships (same author and licence).

MIT License

Copyright (c) 2016-2026 Arseny Kapoulkine

Permission is hereby granted, free of charge, to any person obtaining a copy of this software and associated
documentation files (the "Software"), to deal in the Software without restriction, including without limitation the
rights to use, copy, modify, merge, publish, distribute, sublicense, and/or sell copies of the Software, and to permit
persons to whom the Software is furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all copies or substantial portions of the
Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO THE
WARRANTIES OF MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE AUTHORS OR
COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR
OTHERWISE, ARISING FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.

## Font

Roboto, Copyright 2011 The Roboto Project Authors (https://github.com/googlefonts/roboto-classic),
SIL Open Font License, Version 1.1 (https://openfontlicense.org). Served by the application.

## Interface icons (Lucide, ISC)

The navigation and footer icons of the application (sidebar, About, settings and others) are copied
from Lucide, https://lucide.dev, as SVG (no library is installed): `layout-dashboard`, `crosshair`,
`swords`, `award`, `flame`, `globe`, `film`, `search`, `book-open`, `bug`, `book-open-text`,
`settings`, `sun-moon`, `info`, `panel-left-close`, `panel-left-open`, `ellipsis`, `pin`, `pin-off`,
`shield-check` (lucide-static 0.552.0).

ISC License

Copyright (c) for portions of Lucide are held by Cole Bemis 2013-2022 as part of Feather (MIT).
All other copyright (c) for Lucide are held by Lucide Contributors 2022.

Permission to use, copy, modify, and/or distribute this software for any purpose with or without
fee is hereby granted, provided that the above copyright notice and this permission notice appear
in all copies.

THE SOFTWARE IS PROVIDED "AS IS" AND THE AUTHOR DISCLAIMS ALL WARRANTIES WITH REGARD TO THIS
SOFTWARE INCLUDING ALL IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS. IN NO EVENT SHALL THE
AUTHOR BE LIABLE FOR ANY SPECIAL, DIRECT, INDIRECT, OR CONSEQUENTIAL DAMAGES OR ANY DAMAGES
WHATSOEVER RESULTING FROM LOSS OF USE, DATA OR PROFITS, WHETHER IN AN ACTION OF CONTRACT,
NEGLIGENCE OR OTHER TORTIOUS ACTION, ARISING OUT OF OR IN CONNECTION WITH THE USE OR PERFORMANCE
OF THIS SOFTWARE.


## Libraries

Third-party libraries keep their own licences:

- Rust dependencies of the application shell: the list with versions and licences is
  `THIRD_PARTY_CARGO.md`, installed next to this file.
- Go dependencies of the server (DuckDB, chi, Huma and others): `apps/go-api/go.mod` and
  the `go.mod` of the four bricks it requires (dedicated repositories under github.com/JGtm),
  and, in the desktop build, the `go.mod` of the 3D replay scene module (github.com/JGtm/installation-08),
  which brings among others the Zstandard decoder (klauspost/compress, BSD-3-Clause and MIT) and
  the BCn texture decoder (woozymasta/bcn, MIT).
- JavaScript dependencies of the interface (React, TanStack, ECharts and others):
  `apps/web/package-lock.json` in the source repository.
- Microsoft Edge WebView2 runtime, installed if missing, under Microsoft's licence terms
  (https://developer.microsoft.com/microsoft-edge/webview2).
