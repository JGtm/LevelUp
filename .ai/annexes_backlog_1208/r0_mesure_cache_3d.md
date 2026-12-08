# R.0 - Mesure du cache de la carte 3D (n° 15)

Lecture seule, rien lance (ni serveur, ni navigateur, ni rendu). Fork lu dans
`C:\Users\Guillaume\go\pkg\mod\github.com\!j!gtm\installation-08@v0.1.2-levelup.1\` (note F ci-dessous : `web/src/`).
Mesures sur `D:\LevelUp\replay3d\maps\` (lecture seule).

## 1. Le plafond de 512 Mio

- Definition (verifie) : `F/features/match-replay/scene3d/sessionCache3d.ts:46`, `HOST_PAGE_CACHE_CAP_BYTES = 512 * 1024 ** 2`.
  Pose par `F/embed/mountScene.tsx:223` (`sessionAssetCache.setCap(...)`, a chaque `mountScene`). Hors page hote, le defaut est 3 Gio (l. 30).
- Ce qui est compte (verifie) : une ESTIMATION d'octets, pas la taille du fichier. `sessionAssetCache3d.ts:51-56` (`mapModelBytes`) =
  geometrie (tableaux d'attributs + index, dedoublonnes) + textures (largeur x hauteur x octets, blocs pour les formats compresses, x1,33 de mips)
  + atlas de lumiere cuite + texture du ciel (`sessionResourceBytes3d.ts:29-70`). Une seule copie : la copie GPU vient en plus
  (commentaire l. 38-41 : un test a mesure 2,5 Go de tas pour 3 cartes sous un plafond de 1 Gio).
- Le meme budget est partage par tous les types d'entree (`map:`, `layer:`, `armor-lib:`, `weapon-lib:`, `weapon-coat-lib:`) : `sessionAssetCache3d.ts:23-30`.
  Les bibliotheques pesent environ 284 Mo et le calque de variante 30 a 130 Mo (commentaire `sessionCache3d.ts:19-29`, mesure de l'auteur du fork).
- Quand une carte depasse (verifie, `sessionCache3d.ts:136-154, 183-192, 163-169`) :
  - `set` la met quand meme en cache (avertissement console l. 149), l'entree neuve est protegee de l'eviction ;
  - tant que la scene est ouverte l'entree est epinglee (`acquire`, `Replay3DView.tsx:334`), jamais evincee, meme au-dessus du plafond ;
  - a la fermeture (`release`, `Replay3DView.tsx:369`) `evictOverCap` retire les entrees non epinglees, la plus ancienne d'abord, jusqu'a repasser sous 512 Mio.
    La carte, chargee la premiere, est la plus ancienne : elle part avant les bibliotheques.
  - Le commentaire l. 41-43 le dit : « a heavier map is let go once its scene closes and loaded again at the next opening ».

## 2. Poids reel des cartes (verifie, commandes `ls -l maps`, `stat -c %s`)

Ce que la page charge = le `.glb` (+ le `.bvh` de l'index de rayons, lu a cote : `Replay3DView.tsx:93`). Estimation de cache = proche du `.glb`
(deduit : textures en blocs compresses, voir `sessionResourceBytes3d.ts:14-26` ; l'auteur du fork mesure 400 Mo a 1,2 Go par carte lourde).

| Lot | Nombre | min | mediane | max |
|---|---|---|---|---|
| Cartes natives (nom lisible, qualite standard) | 16 | 188 Mio | 482 Mio | 1 046 Mio |
| Cartes Forge (nom = identifiant, standard) | 51 | 0,09 Mio | 10,3 Mio | 46 Mio |
| Qualite `high` | 2 fichiers seulement (27 Mio et 0,1 Mio) | - | - | - |

Qualite `high` : aucune carte native construite en `high` sur le poste, donc pas de distribution a donner (verifie). Les `.glb` de la qualite haute
pesent plus par construction (deduit).

Natives, `.glb` + `.bvh` en Mio : blueprint 198+46, chasm 188+92, launchsite 397+126, behemoth 346+200, bazaar 460+126, streets 481+136,
crystalcaves 641+0, interlock 481+160, catalyst 417+248, aquarius 481+231, fragmentation 758+0, forest 553+234, ridgeline 841+0, drydock 848+0,
forbidden 1046+0, illusion 816+247.

Tiennent sous 512 Mio (verifie sur le `.glb` seul) :
- Forge : 51 sur 51 ; natives : 9 sur 16 (blueprint, chasm, behemoth, launchsite, catalyst, bazaar, interlock, aquarius, streets ; limite : 481 Mio).
- Mais le plafond est partage avec les bibliotheques (~284 Mo) et le calque (30-130 Mo) : la place nette d'une carte est d'environ 100 a 230 Mio
  (deduit du commentaire `sessionCache3d.ts:19-29` ; a confirmer avec `window.__it3dCacheDebug`, qui exige un navigateur). Dans ce cas seules
  blueprint et chasm (natives) et les 51 cartes Forge restent chaudes ; les 14 autres natives sont evincees a la fermeture.
- Au-dessus du plafond meme seul : 7 natives sur 16 (crystalcaves, fragmentation, forest, ridgeline, drydock, forbidden, illusion).

## 3. Gain attendu d'une cle par carte (deduit du chemin de chargement)

- Aujourd'hui (verifie) : `mapModelKey(meshPath)` = `map:` + `/api/matches/{matchId}/mesh.glb[?quality=high]` (`sessionAssetCache3d.ts:23`,
  `lib/api/standalone.ts:163`, `embed/mountScene.tsx:185`) ; un second match de la meme carte rate le cache, et le gardien de LevelUp libere
  TOUT (carte, bibliotheques, moteur) quand la cle `matchId|quality` change (`sceneSessionKeeper.ts:22, 57-59` dans LevelUp).
- Avec une cle par carte, un second match trouve `cachedMapModel` (`Replay3DView.tsx:303-310`) : plus de telechargement du `.glb` ni du `.bvh`,
  plus de decodage des textures, plus de construction de l'index ; la progression saute a « fait ». Reste a refaire : joueurs, calques d'action, calque de variante.
- Economie : octets du `.glb` (+ `.bvh`) non retransferes + temps de decodage/index. Cartes Forge : <= 46 Mio, gain faible (quelques secondes au plus, deduit).
  Natives chaudes (blueprint, chasm) : 190 a 280 Mio epargnes. Natives lourdes : zero tant que le plafond reste 512 Mio.
- Non mesurable sans navigateur : les secondes gagnees. A mesurer avec `window.__it3dCacheDebug` et les marques `mark('cache-hit:map')` si le user le veut.
- Gain secondaire du gardien : en gardant les bibliotheques (~284 Mo, 140+127+17) d'un match a l'autre sur la meme carte, on evite aussi leur rechargement (deduit) ;
  c'est un gain independant de la taille de la carte.

## 4. Verdict

1. La cle par carte apporte un gain reel sur les cartes Forge (51 sur 51) et sur 2 natives sur 16 ; sur les 14 autres natives, avec le plafond de 512 Mio le gain est nul
   (la carte est evincee a la fermeture du rejeu, deduit du code l. 183-192).
2. Pour couvrir les natives il faut relever le plafond : 1,5 Gio couvre la moitie haute (jusqu'a ~850 Mio avec les bibliotheques) ; 3 Gio (defaut hors page hote) couvre
   toutes les cartes y compris 1 Gio + libs. Cout : l'estimation compte une copie, la copie GPU s'ajoute (mesure de l'auteur : 2,5 Go de tas pour 3 cartes sous 1 Gio) ;
   donc un plafond N donne une memoire reelle de l'ordre de 2 a 2,5 x N dans le processus de rendu (deduit). Un plafond de 1 Gio pose deja ~2,5 Go reels ; 3 Gio
   risque 6 Go+. Le pilote doit decider de la valeur : proposition prudente = 1,5 Gio (une carte lourde chaude + bibliotheques) apres mesure sur le bureau.
3. Alternative sans toucher au plafond : n'accorder la cle par carte qu'aux cartes qui tiennent (la logique d'eviction le fait deja de fait). Meilleur rapport gain/risque.

## Fichiers a toucher

Fork (`JGtm/installation-08`, tag + archive `.tgz` a republier, puis monter `apps/go-api/go.mod` ligne 23/73 et `apps/web/package.json:26` + verrou) :
- `web/src/embed/mountScene.tsx` : champ `SceneHost.mapKey?` (l. 46-90) transmis a la vue (l. 185) ; plafond l. 223 si relevement par l'hote.
- `web/src/features/match-replay/ui/Replay3DView.tsx` : prop de cle de cache ; l. 300, 303, 331, 334, 369 utilisent la cle au lieu de `meshPath` (le telechargement garde `meshPath`) ; l'effet depend de `[meshPath, doc, progress]` (l. 371).
- `web/src/features/match-replay/scene3d/sessionAssetCache3d.ts` : `cachedMapModel`/`storeMapModel`/`mapModelKey` prennent la cle ; tests `sessionAssetCache3d.test.ts`.
- `web/src/features/match-replay/scene3d/sessionCache3d.ts:46` : valeur du plafond (si change) ; test `embed/sceneMemory.test.tsx:209`.
- Le calque de variante (`layerModelKey`) reste par match (variante par match).
- Serveur du fork : aucun changement (`internal/server/serve_mapmesh.go` sert deja le meme fichier par carte via `meshKeyOf`).

LevelUp :
- `apps/go-api/internal/scene3d/host_on.go` (+ `service/replay3d`, `space.go:96` `mapKeyOf`) et le contrat HTTP : servir la cle de carte d'un match (elle existe : `MapKey` de la mesure du dossier). Verifier le bouchon `host_off.go` (a lire, non lu ici).
- `apps/web/src/features/match-replay/scene3d/sceneSessionKeeper.ts:22, 57-59` : la cle du gardien devient carte|qualite (sinon tout est libere au changement de match et la cle par carte ne sert a rien) ; test `sceneSessionKeeper.test.ts`.
- `apps/web/src/features/match-replay/scene3d/SceneMount.tsx:95, 113` : passer la cle de carte ; fabrique de l'hote (`ReplayPage.tsx`, `useReplay3dPreparation.ts`) ; `sceneFreshness.test.ts`.
- `docs` / ADR 0051 : mention du plafond et de la cle.

## Preuves de commandes
- `ls -l maps | awk` (tailles), `stat -c %s` (glb et bvh), `ls maps | sed` (suffixes : 59 bvh, 67 glb dont 3 `high`) ; aucune ecriture dans `D:\LevelUp`.
- Lecture de `sessionCache3d.ts`, `sessionAssetCache3d.ts`, `sessionResourceBytes3d.ts`, `Replay3DView.tsx:296-372`, `mountScene.tsx:185, 210-300` du fork.
