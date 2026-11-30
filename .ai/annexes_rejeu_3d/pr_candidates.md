# PR candidates vers le dépôt du contributeur de la 3D

Date : 2026-11-29. Inventaire par un agent Sonnet, lecture seule, HEAD `2b783f4a` du 2026-11-23
(`llampwall/installation-08`). Fork public de l'utilisateur : `JGtm/installation-08` (créé le 2026-11-29).
Chemins relatifs à son dépôt, web sous `web/src/features/match-replay/`.

## Constat qui précède tout

La branche `origin/feat/levelup-host` porte `docs/design/levelup-host.md` (2026-11-19, vérifié) :
« agreed in outline with JGtm (Discord) ; nothing built yet ». Modèle : LevelUp lance
`installation-08.exe serve --embed`, l'affiche dans une vue web, pilote par `postMessage`
(`seek/play/pause/speed/follow`, retours `loading/ready/time/state`) et interroge
`POST /api/levelup/availability`. C'est le modèle de l'exécutable piloté, écarté par D-15 le 2026-11-22
(paquet web et module Go publiés). Rien n'en est codé. Son « je sépare les couches » du 23/11 peut
viser l'un ou l'autre modèle.

Règles de son dépôt (`CLAUDE.md`) : anglais, en-tête SPDX sur tout fichier neuf, Go et TS seulement,
tests ciblés seulement (`-run`, vitest sur les fichiers touchés, `--maxWorkers=2`), aucun asset du jeu,
`third_party/` modifié au minimum et listé, pas de mesure avant / après. `docs/sys/lookup.json`, cité par
ce fichier, n'existe pas.

## État des besoins

| Besoin | État | Preuve |
|---|---|---|
| Matchs qui ont une 3D | Absent (pièces internes) | `readyStandard/readyHigh` dans `serve_matchlist.go:42` (carte construite, pas construisible) ; `meshbuild.ResolveTarget` (`internal/meshbuild/target.go:43`) sans route |
| Pilotage par l'hôte | Présent par composition | `Replay3DViewProps` (`ui/Replay3DView.tsx:95`) : `frameRef` (horloge de l'hôte), `viewpoint`, `cameraMode`, `onLoadState` ; pas de retour d'état de pose |
| Seul / Masquer | Absent | Boucle unique `placeAvatars` (`scene3d/replayScene3d.ts:1128`) ; contours, mini-carte, marqueurs, tirs dans des chemins séparés |
| Mise en évidence de joueurs | Absent | Contours par équipe seulement (`outline3d.ts`) |
| Supports d'armes puissantes | Présent en 3D | `scene3d/padNavpointMarkers3d.ts:124` ; rien sur la mini-carte |
| Joueur qui porte une arme puissante ou un équipement | Absent | Rôles connus côté client (`layers/useReplayWeaponPads.ts:219`) |
| Contours à travers les murs | Présent, écart avec D-9 | Tous les joueurs vivants tracés, la profondeur n'est pas lue (`outlineShaders3d.ts:5-6`) |
| Mini-carte au nord | Présente, non paramétrable | `scene3d/minimapLogic.ts:34`, en haut à droite |
| Rendu image par image | Partiel | `exportFrame` (`export/replay3dExportStore.ts:85`), encodage WebCodecs dans la page, pas de ffmpeg ; le lien `?autoexport=` ne rend qu'un script de caméra libre (`export/autoExport.ts:70`) |
| Stockage | Absent | Ni éviction, ni seuil, ni favori (`internal/store/store.go`) |
| Découpage paquet web + module Go | Absent | `web/package.json` privé, 38 adresses `/api` en dur ; 36 paquets sous `internal/` ; constructeurs déjà de bonne forme (`internal/mapmesh/mapmesh.go:160`) ; `internal/armor/assemble.go:31` importe `internal/haloapi` |
| Décodeur | Copie vendue | `go.mod` : `replace` vers `third_party/`, base v1.3.6 portée localement, schéma 130 (`third_party/film-decoder/replay/document_schema.go:24`) ; LevelUp est en v1.6.1 (schéma 127) |

## Classement

A. Faisables maintenant, conflit faible :
- A1 : `?autoexport=` en vue subjective d'un joueur sur une plage (`export/autoExport.ts`,
  `export/useAutoExport.ts`) ; sert les temps forts (D-17). S à M.
- A2 : marque « porte une arme puissante / un équipement », fichier neuf `scene3d/carriedMark3d.ts`. M.
- A3 : docs périmées (`third_party/README.md` schéma 127, `docs/PARITY.md:61`). XS.
- Plus les PR d'accélération P1, P2, P3 de `audit_optimisations.md`.

B. Après son découpage (structure ou contrat de props) : point d'entrée public du paquet ; Seul /
Masquer sur tous les calques ; mise en évidence ; mini-carte pilotable ; rendu image par image public ;
retours d'état ; module Go des constructeurs (`Buildable`, version de format par sortie) ; passage au
décodeur publié (prérequis : ses canaux des schémas 128 à 130 comparés à la v1.6.1).

C. À ne pas proposer : stockage dans son application (exploitation LevelUp, D-11 et D-12) ; contour
réservé aux joueurs cachés (sa version fait foi, D-14) ; fond de mini-carte fourni par l'hôte ; pont
`postMessage` / `--embed` (contraire à D-15) ; route HTTP de disponibilité.
