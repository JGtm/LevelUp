# Étude : faire entrer la branche du contributeur (4a2f260e) dans notre fork

Date : 2026-12-29. Étape 0 du plan 8.4.0. Auteur : agent d'étude (aucun code laissé).

Objet : savoir comment fusionner la branche actuelle, non publiée, de la scène 3D du contributeur
(Hindsight, commit `4a2f260e`) dans notre fork permanent (`integration/hindsight`, tag
`v0.2.10-levelup.5`, commit `acb62008`), et ce que cela casse dans nos ajouts pour une page hôte.

## Ce qui est supposé

- Le but de la 8.4.0 est de prendre SON travail récent, pas seulement sa dernière version publiée
  (v0.2.11 du 15/12). Si la version publiée suffit, le plan devient dix fois plus petit (voir 6).
- Le décodeur publié reste le seul décodeur (décision D-3) et sa scène reste appelée de l'intérieur
  du serveur de bureau (D-24). Rien ici ne remet ces deux décisions en cause.
- L'inventaire du décodeur est fait par un autre agent : cette étude donne seulement ce que la scène
  demande.

## Ce qui a été fait pour l'établir

Vérifié = relu dans le fichier ou obtenu en rejouant une commande. Déduit = raisonné sans preuve.

- Fusion d'essai réelle dans une branche jetable du fork, puis annulée. Les deux worktrees sont
  rendus propres (`installation-08-wt-840` sur `feat/amont-2026-12-29` = `acb62008`, 0 fichier modifié ;
  `installation-08-wt-amont` sur `4a2f260e`, 0 fichier modifié). Vérifié.
- Dans cette fusion d'essai : version du contributeur prise pour tous les fichiers en conflit,
  serveur hôte régénéré, puis liste complète des erreurs de types Go (outil `go/packages`) et web
  (`tsc -b`), et nos gardes lancées (`vitest`).
- Serveur du contributeur seul compilé contre le décodeur publié v1.12.2 (par `-modfile`, sans
  toucher son dépôt) : donne la demande exacte côté Go.
- Comparaison des deux fichiers de forme du document de rejeu (`document_shape.golden`) : le sien
  (schéma 176) contre le publié v1.12.2 (schéma 157).
- Contributeur seul : `tsc -b` sans erreur, 19 fichiers de tests (97 tests) verts sur la vue de la
  page, le fil de dessin et le cache de session.

## Volume (vérifié)

| Mesure | Valeur |
|---|---|
| Commits de `v0.2.10` à `4a2f260e` | 1 882 (1 493 hors fusions), dont 1 792 après sa v0.2.11 |
| Fichiers changés hors copie du décodeur | 1 524 (+144 593 / -17 745 lignes) ; web seul : 786 fichiers |
| Rythme | 414 commits le 24/12, 204 le 21/12 : travail d'agents, non publié, sans entrée de changelog |
| Conflits de contenu hors décodeur | 71 fichiers, environ 120 blocs (35 fichiers Go, 36 web et docs) |
| Copie du décodeur | 116 « supprimé / modifié » (attendus) + 21 fichiers neufs que git propose de ranger dans `cmd/infinite-theater-3d/` (à supprimer : ils appartiennent au décodeur) |
| Après « prendre sa version partout » | 25 erreurs de types Go distinctes, 62 erreurs web (dont 31 dans notre test de contrat) |

La fusion est donc faisable : ce qui reste après résolution mécanique tient en deux listes courtes
(sections 1 et 5). Le risque n'est pas dans le volume des conflits mais dans la jeunesse de son code
(section 6).

---

## 1. Nos ajouts : gardé, remplacé, à réécrire

Références de ligne : notre fork à `acb62008`, sauf mention « amont » (son code à `4a2f260e`).

### 1.1 Décodeur publié et copies rangées

| Notre ajout | Verdict | Preuve et travail |
|---|---|---|
| Décodeur publié au lieu de sa copie (`e3c2f861`, `34f865df`, `15cad875`) | Encore nécessaire | Sa copie a continué (60 commits, schéma 152 -> 176). Conflit `go.mod` : il exige `v1.3.6` + `replace ./third_party/film-decoder`. Garder notre `go.mod`. |
| Images de carte et lecteur de fichiers rangés dans son module (`a2a5a7bf`) | Encore nécessaire, coût mécanique | Vérifié : 66 fichiers de son côté importent de nouveau `github.com/JGtm/halo-infinite-map-images/...` ou `.../files-reader/...`. Une réécriture par `sed` suffit (rejouée dans l'essai). Seul vrai conflit dans les copies : `third_party/map-images/himap/glb_plantes.go` (imports seulement). |
| Lecture du document publié à la frontière (`web/src/lib/replay/publishedDocument.ts`, `b278cbb8`, `b651ba2e`) | Encore nécessaire, à étendre | Voir section 5 : sept demandes neuves, dont une collision de nom (`roundClock`). |
| Test de contrat (`internal/build/publishedcontract/contract_test.go`, `web/src/lib/replay/publishedReads.json`) | Encore nécessaire | C'est le gate de la piste décodeur. Rouge tant que le décodeur n'a pas repris ses canaux. |
| Accroupi et projectiles collés (`0057ae83`), vies partagées (`6dc4df71`, `83ab21b5`) | À relire contre son travail | Déduit : il publie maintenant `controlSpans` et une couverture `ControlStanceCoverage`. À trancher avec l'inventaire du décodeur. |

### 1.2 Serveur pour un hôte (`internal/hostserver`, `theater/`, `tools/genhostserver`)

| Notre ajout | Verdict | Preuve et travail |
|---|---|---|
| Copie générée de son serveur (`tools/genhostserver/genhostserver.mjs`) | Encore nécessaire, fonctionne | Vérifié : régénération faite dans l'essai, « 160 files generated, 98 written ; 35 of 108 routes bound ». |
| Liste des routes (`tools/genhostserver/routes.txt`) | À compléter : 7 routes neuves | Voir section 4. Le générateur refuse de tourner tant qu'elles ne sont pas classées. |
| `host.go` écrit à la main (ouverture, `Register`, bibliothèques, fermeture) | À réparer : 4 erreurs | `host.go:312` et `:327` (`mapIdentityInput`, `matchOfIdentity`, perdus dans le conflit de `cmd/infinite-theater-3d/import.go`), `host.go:471` (`coatingsSetup.stop`), `host_remove.go:118` (`jobs.Exclusive`). |
| Champs de `serverHandlers` que `host.go:174-178` remplit à la main | Sans casse, à compléter par choix | Vérifié : il a ajouté `labelRev` et `weaponModels` (amont `serve.go:319-350`), tous deux sûrs à nil (`serve_weapon_model_batch.go:316`, commentaire de `labelRev`). Une fusion ne signale PAS un champ oublié : relire sa fonction de construction (amont `remote_routes.go`, lignes qui posent `h.labelRev` et `h.weaponModels`) à chaque fusion. |
| Arrêt propre de la préparation des motifs (`cmd/infinite-theater-3d/serve_coatings_setup.go:69`, `a2ade642`) | À refaire sur son code | Conflit : il a ajouté une table `rebuild` et changé `requeueAfterBuild(module)`. Les deux se combinent. |
| Construction lancée d'avance (`internal/meshjobs/runner.go:390` `EnqueueSpeculative`, `fdca6899`, `9396ca40`) et section exclusive (`runner.go:665` `Exclusive`) | À refaire sur son code | 4 blocs en conflit : il a ajouté `waited` et `took`. Rien chez lui ne remplace la construction d'avance. |
| Dossier du jeu choisi par l'hôte (`5359740f`) | À refaire en 2 endroits | `replayWithEnrichments` a perdu son paramètre `game` (amont `serve_objectives.go:162`), `openForgeWeapons` aussi. |
| Refus de jetons typé (`internal/haloapi/client.go` `ErrAuthRejected`, `387a9bdd`) | À combiner | Conflit : il ajoute `ErrUnreachable` et `StatusOf`. Garder les deux. `theater/theater.go:132` en dépend. |
| Réseau prêté par l'hôte, garde `netguard` (`7923e834`, `5284854b`, `host.go` `bindBackfills`) | Encore nécessaire, intact | Vérifié par recherche sur toutes ses lignes ajoutées : aucun nouveau `http.Client{`, `http.Get`, `DefaultClient`. Rejouer `host_netguard_test.go`. |
| Armures basiques des inconnus (`internal/hostserver/host_basic_armor.go:42`, `b6296275`) | Encore nécessaire | Nouveau chez lui : un modèle d'arme par joueur (`weapon_coatings[].weapon_model`) et un lot de construction lancé quand la liste des joueurs est servie. Déduit : laisser `weaponModels` à nil dans l'hôte évite de construire les modèles d'armes d'inconnus que notre filtre retire ensuite. |
| Couche de variante gardée par son fichier partagé (`host_variant_identity.go:22`, `448533ae`) | Encore nécessaire | Vérifié : chez lui la couche reste rangée par son adresse servie, donc par match (amont `ui/useVariantLayer.ts:77-82`). |
| Mesure du dossier, suppression d'un match ou d'une carte (`host_usage.go`, `host_remove.go`) | À relire, compile sans erreur | Déduit : les bibliothèques vivent maintenant sous `<data>\<nom>\r<révision>` (amont `internal/librev/librev.go`) et leurs images dans un dépôt par empreinte (`internal/texdepot`). Un parcours écrit pour l'ancien rangement peut mal attribuer ou oublier des fichiers. |
| Durcissements : module tronqué et panique de construction (`141a004a`) | REPRIS PAR LUI | Vérifié : son commit `58d696c8` du 28/12 (auteur JGtm) est notre correctif. Prendre sa version dans `internal/ekurport/write.go`. |
| Autres durcissements : fin de film bornée (`12dc8d74`), profondeur d'un `map.mvar` (`45759d27`), nom de fichier de variante (`d2e7d387`), chemin GameCMS (`1eb2f867`), budget mémoire des index de rayons (`ae61f672`), ancien dépôt de textures retiré (`internal/store/legacy.go:22`, `85be3b47`), LOD de plantes non finis (`44bdace7`) | Encore nécessaires | Vérifié : absents chez lui (`gamecms_path_test.go`, `serve_bvh_budget_test.go`, `internal/store/legacy.go` n'existent pas dans son arbre). Fusionnent sans conflit. |

Liste complète des erreurs Go restantes après résolution mécanique (vérifié, hors décodeur) :
`fetch_player.go:271` (signature de `fetchChunks`), `fetch_prefetch.go:117,137,140,143`,
`serve.go:565`, `serve_objectives.go:43,89,98,274` (types `mapvar` de la brique publiée contre ceux de
la copie), `host.go:312,327,471`, `host_remove.go:118`, `theater/theater.go:132`.

### 1.3 Entrée web pour une page hôte (`web/src/embed`)

| Notre ajout | Verdict | Preuve et travail |
|---|---|---|
| `mountScene` (`web/src/embed/mountScene.tsx:299`) | Encore nécessaire, marche sans le fil séparé | Il monte `Replay3DView` (`mountScene.tsx:264`). Voir section 2. |
| Adresse du serveur en un réglage (`web/src/lib/api/client.ts:32` `setServerBase`, `77c15c07`) | Encore nécessaire, à refaire sur 38 endroits | Vérifié par notre garde `serverAddress.guard.test.ts` : 26 adresses en dur revenues (`meshFetchBatcher.ts:20,46,196`, `freezeWatch3d.ts:126,127,239,356`, `objectiveNavpoints3d.ts:94`, `padNavpointMarkers3d.ts:165,460`, `pingMarkers3d.ts:44`, `pingFeedLine.ts:32`, `weaponModelBuilds3d.ts:53`, `intro/useMapIntro.ts:145`, `lib/api/standalone.ts:148`, écrans). Et 12 constantes d'adresse lues au chargement du module (`SHIELD_QUAD_URL`, `DAMAGE_ARC_URL`, `HUD_WIRES_URL`, `HEALTH_BAR_URL`, `API_BASE_URL`, `resolve`) : c'est le défaut déjà corrigé une fois (`5ed72749`, réticule absent). |
| Seul / Masquer / Mettre en évidence, mini-carte, fil des éliminations, barre de score, marques des porteurs (`90d7946d`, `e3366637`, `9dfe5829` ; `scene3d/playerVisibility3d.ts:52`, `scene3d/carriers3d.ts:51`) | Encore nécessaires, à rebrancher | Les fichiers à nous fusionnent sans conflit. Les branchements sont dans des fichiers en conflit : `ui/Replay3DView.tsx` (13 blocs), `scene3d/replayScene3d.ts` (6), `ui/ReplayHud3d.tsx` (4), `scene3d/outline3d.ts` (4). Notre test `embed/contract.test.tsx` les nomme un par un (31 erreurs : `players` 18, `killFeed` 4, `scoreBar` 3, `minimap` 3, `carriers` 3). |
| HUD et mini-carte dans les images exportées (`84f42458`, option `own` de `export/exportHud.ts`) | À rebrancher | 4 blocs. Son `exportHud.ts` a beaucoup bougé (horloge de manche, plaques des pings, équipe de gauche de l'observateur). |
| Vue de dessus rendue en image, « Satellite » (`mountScene.tsx:161,322`, `scene3d/topDownImageExport3d.ts`, `d6eb7273`) | Encore nécessaire | Un bloc additif dans `replayScene3d.ts` (notre `renderTopDownImage`, son `framePlayers`). |
| Couleurs d'équipe de l'hôte (`settings/hostTeamColors.ts:42`) | Encore nécessaire | Fusionne sans conflit. |
| Français (`i18n/fr.ts`) | Encore nécessaire | Vérifié : 2 libellés manquent (`lookKillEffects`, `lookKillEffectsHint`). |
| Libération de la session (`mountScene.tsx:357` `releaseSceneSession`, `scene3d/sharedResources3d.ts:41`, la série `7896895c` à `c1655889`) | Encore nécessaire sur la page, à étendre | Vérifié par notre garde `sharedResources3d.guard.test.ts` : 21 ressources graphiques au niveau du module sont revenues dans 7 fichiers (`ui/shieldSurfaceGpu.ts` 10, `scopeLens3d.ts` 4, `activeCamo3d.ts` 2, `itemOutline3d.ts` 2, `compileReady3d.ts`, `dof3d.ts`, `mapCensus3d.ts`). Lui a renoncé à libérer un par un : il ferme le fil à chaque match (amont `drawThread/drawSession.ts:3-9`) et écrit que « le côté de la page n'est pas couvert » (amont `docs/TODO.md:485`). |
| Carte gardée par carte et qualité, clé `mapKey` donnée par l'hôte (`4510cb1b`) | REMPLACÉ par son travail | Son commit `01d699f4` range la carte sous l'adresse de son fichier, la même pour tous les matchs de la carte, avec une étiquette qui change à la reconstruction (amont `scene3d/mapFileAddress3d.ts`, `cmd/.../serve_mapfile.go`). Retirer `mapKey` de `SceneHost` et de LevelUp ; ouvrir ses deux routes dans l'hôte. |
| Réservation de la carte et de la couche dès qu'elles sont tenues (`dc33d72d`) | À refaire sur son code | Il tient une clé `mapPinned` mais ne réserve pas avant l'attache. Le défaut d'origine (carte jetée pendant la compilation sous un plafond bas) reviendrait. Notre test rouge puis vert existe. |
| Plafond du cache réglable (`mountScene.tsx:140,303`, `50fe7606`) | Encore nécessaire | Sans conflit. |
| Scène montée avant le document (`scene3d/preload3d.ts:58`, `mapDownload3d.ts:46`, `66c550e3`) | Encore nécessaire, à re-clé | Le bloc de `Replay3DView.tsx` qui reprend le travail lancé est en conflit avec son nouveau `downloadMapModel(meshPath, mapFile, ...)`. La clé du préchargement doit devenir son adresse de fichier de carte. |
| Workers livrés par le paquet (`web/scripts/pack-embed.ts:36-54`, `9a0f56b7`) | À étendre | Voir section 3. |
| Paquet, déclaration de types, feuille de style (`vite.embed.config.ts`, `vite.dts.ts`, `embed.css`) | Encore nécessaires | `embed.css.test.ts` vert dans l'essai ; `declaration.test.ts` rouge tant que `mountScene.tsx` ne compile pas. |

---

## 2. Le point dur : le dessin dans un fil à part

### Ce qu'il a fait (vérifié)

- Depuis le 22/12, toute la scène (`ReplayScene3d`) tourne dans un worker qui dessine sur le canevas
  de la page (amont `scene3d/drawThread/`, 3 711 lignes ; `drawWorker.ts:1-9`). La page garde
  l'horloge du film, les commandes, le HUD et les étiquettes.
- Le choix se fait dans SON écran, pas dans la vue : amont `screens/MatchViewScreen.tsx:351`
  (`drawThreadOn() ? DrawThread3DView : Replay3DView`). Le réglage `it3d.drawThread = '0'` garde la
  scène sur la page (amont `ui/DrawThread3DView.tsx:312-319`).
- Depuis le 27/12, un fil PAR MATCH, fermé avec lui, canevas compris (amont `drawSession.ts:1-11`).

### Conséquence pour nous

`mountScene` monte `Replay3DView`. Après la fusion, la page hôte reste donc sur le mode « sur la
page », sans rien activer. Vérifié dans l'essai : `mountScene.tsx` ne référence rien du fil séparé.

### Le mode sans fil séparé marche-t-il encore, est-il entretenu ?

- Vérifié : oui, il compile et ses tests passent (97 tests verts chez lui, dont `Replay3DView`).
  C'est aussi son repli quand le navigateur ne sait pas passer un canevas à un worker.
- Vérifié : il reçoit encore des changements (5 commits sur `Replay3DView.tsx` depuis le 22/12, le
  dernier le 26/12), et la classe de la scène est la même dans les deux modes.
- Vérifié : il n'est plus son chemin par défaut. Tout ce qu'il regarde dans son application depuis
  le 22/12 passe par le fil séparé. Deux défauts ouverts touchent précisément le chemin que nous
  utilisons, une carte gardée d'un match à l'autre : « carte en cache rouverte avec des images
  vides », corrigé mais « pas encore vu dans l'application », avec un cas restant (amont
  `docs/TODO.md:454`) ; faces arrière d'une couche Forge perdues, correctif « pas encore vu »
  (`docs/TODO.md:448`).
- Vérifié : ses diagnostics de chargement et de blocage ne marchent QUE sur la page
  (`docs/TODO.md:316`), et la surveillance d'un processus graphique bloqué n'est armée que sur la
  page (`docs/TODO.md:477`). La page est donc le mode le mieux observé, le fil le mode le plus joué.

### Ce que deviendrait chacun de nos ajouts sur le fil séparé

| Ajout | Sur la page (après fusion) | Sur le fil séparé |
|---|---|---|
| `mountScene` | Inchangé | À réécrire autour de `DrawClient` (amont `drawThread/drawClient.ts`) |
| Adresse du serveur | Marche | CASSÉ : le worker a sa propre copie du module `lib/api/client`, et rien ne lui transmet la base (vérifié : aucun `setServerBase` sous `drawThread/`). Ses requêtes partiraient vers `/api/...` nu. |
| Seul / Masquer / Mettre en évidence, porteurs | À rebrancher (section 1.3) | À réécrire : le filtre doit entrer dans le protocole (`protocol.ts` `ViewState`, `actionInputsWire.ts`) |
| Mini-carte | À rebrancher | Existe : message `setMinimap` (amont `DrawThread3DView.tsx`, `hudSceneOf`) |
| HUD, fil des éliminations, barre de score | À rebrancher | Reste sur la page : même travail |
| Couleurs d'équipe | Marche | Déduit : cassé pour ce que la scène dessine (contours, marqueurs). Le worker ne reçoit que le stockage et les variables de thème de la page (`prefsWire.ts`, `themeWire.ts`), pas notre état `hostTeamColors`. |
| Export vidéo et capture | À rebrancher (`own`) | Existe chez lui (`drawExportSource.ts`, commit `61eab405`) ; notre composition HUD et mini-carte à réécrire dessus |
| Vue de dessus « Satellite » en image | À rebrancher | À réécrire : aucun message ne rend une image à la demande de l'hôte |
| `releaseSceneSession` | Nécessaire, 21 ressources à reprendre | Sans objet : le fil meurt avec le match |
| Session gardée d'un match à l'autre | Marche (c'est le gain de la 8.3) | PERDU. Vérifié dans ses mesures : « une réouverture prend autant qu'avant (Live Fire 93 s et 93 s, Streets 107 et 105) », fenêtre à 5,4 à 6 Go (`docs/TODO.md:485`). Notre mesure du 14/12 : 22 s puis 12 s. |
| Scène montée avant le document | Marche, à re-clé | PERDU : le fil s'ouvre seulement avec le document (`MatchSource.doc` obligatoire), et une carte décodée sur la page ne se passe pas à un worker. |

Autres faits sur le fil séparé (vérifiés dans `docs/TODO.md`) : un fil qui meurt après son premier
message n'est pas signalé (ligne 577) ; « cette version a rendu mon ordinateur très difficile à
utiliser », cause NON trouvée (ligne 472) ; le gain mesuré est de 47 à 55 images par seconde sur un
PC, de 40 à 42 sur un autre (ligne 472).

### Recommandation

**Monter d'abord sans le fil séparé, et ne pas l'activer dans la 8.4.0.**

1. C'est ce que la fusion donne sans rien écrire, et tous nos ajouts y tiennent par rebranchement.
2. Le fil séparé nous ferait perdre les deux gains d'ouverture de la 8.3 (carte gardée, scène montée
   avant le document) contre un gain de cadence mesuré de 5 à 17 %.
3. Il a une semaine, un défaut d'usage de la machine non expliqué, et il casse l'adresse du serveur
   d'une page hôte.
4. Pas d'option livrée « éteinte pour plus tard » (règle 11) : le fil séparé devient une entrée de
   backlog, à rouvrir quand il aura publié une version avec, et sur mesure.

Contrepartie à accepter : nous serons sur le chemin qu'il regarde le moins. Le gate d'ouverture et
de mémoire de l'étape L2 est là pour ça.

---

## 3. Workers, construction du paquet, WebView2

| Sujet | Constat | Statut |
|---|---|---|
| Nombre de workers | Quatre : `ragdollWorker3d`, `surfaceCasterWorker3d` (déjà là), `cullAnswerWorker3d` (amont `scene3d/cullAnswer3d.ts:48`), `drawWorker` (amont `drawThread/drawSession.ts:42`). Plus un module audio (`sound/masterBus.ts:240`). | Vérifié |
| `cullAnswerWorker3d` | 29 lignes, deux imports, aucun import dynamique. Utilisé dans les deux modes. Repli intégré : s'il échoue une fois, la scène relit le tampon elle-même. | Vérifié |
| `drawWorker` | N'entre dans le paquet que si `DrawThread3DView` est importé. En mode page il ne doit PAS y être. | Vérifié (graphe d'imports de `mountScene.tsx`) |
| `pack-embed.ts` | Sa règle (`assets/...Worker....js`) attrape le troisième worker. Si le fil séparé était un jour livré : il exige `worker: { format: 'es' }` et produit des morceaux sans « Worker » dans le nom, que la règle n'attrape pas. | Déduit |
| Correctif de three à la construction | NOUVEAU et important : son `vite.config.ts` applique `threeInternals()` (amont `web/threeInternals.ts`), qui réécrit `three.module.js` (r170) pour son propre chemin de dessin, côté page ET côté workers. Notre `vite.embed.config.ts` ne l'a pas. Sans lui, « three dessine tout » : c'est ce que font son serveur de développement et ses tests. Avec lui, c'est ce que voit son application. | Vérifié (lecture) ; effet dans le paquet : déduit |
| Dépendance neuve | `@napi-rs/canvas` (outil de test). `npm ci` passe. | Vérifié |
| Plugin Vite de LevelUp (`apps/web/vite.scene3d.ts`) | Copie tout le dossier `assets/` du paquet, à plat : un worker de plus passe sans changement. | Vérifié (lecture) |
| CSP | Aucune directive de chargement côté serveur (`middleware/security_headers.go` : `object-src`, `base-uri`, `frame-ancestors` seulement) ; `csp: null` dans `tauri.conf.json`. Aucun obstacle aux workers. | Vérifié |
| Isolation, mémoire partagée | Il n'utilise ni `SharedArrayBuffer` ni `Atomics`. Notre `Cross-Origin-Opener-Policy` ne gêne pas. | Vérifié |
| Polices et DOM hors fil | Sans objet en mode page : « tout reste en HTML tant que la scène tourne sur la page » (amont `docs/FRAME-RATE.md:1951`). Sur le fil séparé, il rejoue un faux DOM (`mirrorDom.ts`, `workerPage.ts`) et recharge les polices dans le worker. | Vérifié |
| Arguments WebView2 de la coquille | À CORRIGER DANS LEVELUP, indépendamment de la fusion. Notre coquille passe 1 Gio de cache disque et 256 Mio en mémoire (`apps/desktop/src-tauri/src/webview_args.rs:20`). Il a mesuré le 25/12 que cette paire exacte fait recompiler presque tous les programmes à chaque démarrage (ouvertures de 205 et 244 s) et il est passé à 512 Mio pour les deux, tailles égales exprès (amont `cmd/.../window_windows.go:60-77`). Piège : Chromium jette le cache ENTIER s'il dépasse sa limite de plus de 80 Mo ; il descend donc de 64 Mo par démarrage (`window_windows.go:79-85`). | Vérifié (lecture des deux fichiers) |
| Autres arguments qu'il passe | `--enable-webgl-draft-extensions` (dessin des pièces de carte en un appel, repli sans), trois arguments contre le ralentissement en arrière-plan, `--use-adapter-luid` (carte graphique dédiée sur un portable : 3 images par seconde sans, sur un portable à deux cartes). | Vérifié (lecture) |

---

## 4. Côté Go

### Routes neuves à classer dans `routes.txt` (vérifié)

| Route | Lue par | Proposition |
|---|---|---|
| `GET /api/matches/{id}/mesh/file` | `ui/Replay3DView.tsx` par `scene3d/mapFileAddress3d.ts` | allow |
| `GET /api/maps/{key}/mesh.glb` | la même vue (carte partagée entre matchs) | allow |
| `GET /api/matches/{id}/weapon-model-builds` | `ui/Replay3DView.tsx:63`, `scene3d/weaponModelBuilds3d.ts:53` | allow (répond « connu » sans rien construire quand le lot est à nil) |
| `GET /api/matches/{id}/intro-cameras` | son écran seulement (`screens/MatchViewScreen.tsx:85`) | deny |
| `GET /api/matches/{id}/decode` | ses outils | deny |
| `GET /api/matches/details` | sa liste de matchs | deny |
| `GET /api/find` | sa recherche | deny |

LevelUp relaie ces routes sous son propre préfixe : vérifier que le relais ne filtre pas par liste.

### Ce qui change sur le disque à la première ouverture (vérifié sur les constantes)

| Objet | Changement | Effet |
|---|---|---|
| Cartes | `BuildFormat` 156 -> 160 (`internal/mapmesh/mapmesh.go`) | Chaque carte se reconstruit une fois |
| Couches de variante | `VariantRevision` 17 -> 19 | Chaque couche se reconstruit une fois |
| Armes, bras, armures | Rangées par révision sous `<data>\<nom>\r<révision>` (`internal/librev`), images dans un dépôt par empreinte, blocs de texture du jeu compressés en Zstandard (`internal/texdepot`) | Reconstruction au premier lancement ; l'ancienne version est gardée et servie en attendant |
| Sons | Manifestes annonceur 7 -> 9, pas 29 -> 31, rechargements 12 -> 13, interface 2 -> 3 | Reconstruction |
| Réticules | `ReticleScreensVersion` 9 -> 23 | Reconstruction |
| Document de rejeu | Schéma 152 -> 176 chez lui | Sans objet : notre décodeur décide |

Durées et place, d'après SES mesures (`docs/KNOWN-ISSUES.md`, `docs/TODO.md`) : première construction
d'une grosse carte « des minutes » (Streets : 2 min en Standard, 8 min en Haute) ; bibliothèques
« jusqu'à quelques minutes » ; carte jusqu'à 850 Mo en Standard et 1,6 Go en Haute ; textures des
armes, bras et armures 1,7 Go ramenées à 0,77 Go sur le disque, pour 25 s d'un cœur ; l'ancienne
version des bibliothèques gardée jusqu'à 1,5 Go. Première ouverture d'une carte : compilation des
programmes graphiques pendant des minutes (548 s de compilation cumulée sur Live Fire, 99 s
d'ouverture à cache vide contre 60 s à cache plein, `docs/TODO.md:475`).

Déduit : le dossier 3D commun à nos deux serveurs (développement et bureau, ADR 0051) passe au
nouveau format dès que l'un des deux est monté. L'autre doit suivre avant d'y écrire.

### Verrous, configuration, magasin

- Verrous de construction (`internal/buildlock`) : aucun changement. Vérifié (diff vide).
- Magasin (`internal/store`) : ajout de `DiskFull`, `OtherRevision` et des documents lus par
  révision. Pas de changement de signature utilisé par `host.go`. Vérifié (compile).
- `theater.Config` et `hostserver.Options` sont à nous : rien à changer, sauf le retrait de la clé de
  carte côté web.

### Processus, priorités, machine de l'utilisateur

| Sujet | Constat | Atteint l'hôte ? |
|---|---|---|
| Priorité basse et nombre de cœurs pendant une construction | `internal/jobpriority` : baisse la classe de priorité du PROCESSUS et `GOMAXPROCS` pendant une construction (`internal/meshjobs/runner.go:558`). Existait déjà à v0.2.10. Neuf : « toute la machine » quand le joueur attend (`Waited`, `runner.go:488`). | Oui, depuis toujours : c'est le serveur de bureau de LevelUp entier qui passe en priorité basse. À savoir, pas à corriger ici. |
| Garder la vitesse quand personne n'est au PC | `internal/awayspeed` : demande à Windows de ne pas ralentir l'application et ses enfants. | Non : appelé seulement de `runServe` (`serve.go:243`), que l'hôte n'appelle pas. Vérifié. |
| Priorité au lancement, choix de la carte graphique, registre | `priority_flag*.go`, `gpu_adapter*.go` (lecture du registre des cartes). | Non : lancement et fenêtre. |
| Fichier d'environnement | `env_file.go` lit `%LOCALAPPDATA%\infinite-theater-3d\env.txt`. | Non : appelé de `main.go:145`, exclu du générateur. |
| Variables d'environnement neuves | `IT3D_CPUPROFILE`, carte graphique, arguments du navigateur. | Non pour l'hôte ; `IT3D_EKUR_DIR` reste la seule lue par la scène en production. Déduit : à confirmer par le garde de l'ADR 0051. |
| Programmes lancés | `sqlite3` en ligne de commande par ses commandes `pro-index` et `pro-decode`. | Non à l'exécution, mais le code est COPIÉ dans `internal/hostserver` (`pro_*.go`). |

### À refuser ou à exclure dans l'hôte

- Déjà refusé et à garder : mise à jour (`/api/update*`), connexion (`/api/auth/*`), bibliothèque de
  matchs, export.
- À ajouter à la liste d'exclusion du générateur, si la compilation le permet (ce sont des commandes
  ou du lancement, pas le serveur) : `pro_*.go` (archive de films de joueurs pro, appelle `sqlite3` :
  SQLite est interdit chez nous), `fetch_player.go`, `gamecms_file.go`, `gpu_adapter*.go`,
  `gpu_counters_windows.go`, `priority_flag*.go`, `update_signer*.go`, `cpuprofile.go`,
  `env_file.go`, `startup_failure.go`. Gate : `go build` après exclusion ; sinon les garder et le
  noter dans l'ADR.
- Installateur, signature, fenêtre : hors du paquet importé, rien à faire.

---

## 5. Ce que sa scène lit et que le décodeur v1.12.2 ne publie pas

Demande côté scène seulement. Sources : compilation de son serveur contre v1.12.2 (Go) et comparaison
des fichiers de forme (web).

### Demandes NEUVES depuis v0.2.10

| Canal ou champ | Lu où (amont) | Si absent |
|---|---|---|
| `controlSpans[]` (kind, slot, t0, t1, ms0, ms1) | `model/weaponCharge.ts:49,83` ; `model/aimHud.ts:196` | Charge d'arme : repli sur l'ancienne règle de jauge (`weaponCharge.ts:83-88`). Mode de tir alterné du réticule : non dessiné. |
| `grenadeSwaps[]` (slot, t, ms, gs) | `model/inventoryReading.ts:229` | Grenade sélectionnée du HUD : reste sur les lectures d'inventaire. |
| `roundClock` (objet : `points[]`, `overtime[]` de `t`, `limitS`, `rate`, `remainingS`) | `model/hud3d_logic.ts:84` ; `export/exportHud.ts:287` ; `export/exportOverlayPanels.ts:67,72` ; Go `serve_ledger_rounds.go:54,97` | COLLISION : v1.12.2 publie déjà `roundClock`, mais comme liste de `ClockSample` (`t`, `left`, `limit`, `state`). Sans adaptation à la frontière, sa scène lit `.points` sur une liste : horloge fausse ou erreur. Absent : horloge calculée depuis la limite de temps. Côté Go : erreur de compilation (`replay.RoundClock` inconnu). |
| `shots[].secondBarrel` | `model/shotFx.ts:210` ; `model/weaponCharge.ts:106` ; `scene3d/gameShotEffects3d.ts:747` ; Go `serve_ledger.go:552` | Second canon (Heatwave, Hydra) dessiné comme le premier. Go : erreur de compilation. |
| `fullRate.vx`, `vy`, `vz`, `velT` | `lib/replay/replayFullRate.ts:83` (pour `scene3d/recordedMotion3d.ts`) | Vitesse recalculée depuis les positions. |
| `damages[].region`, `damages[].amt` | Go `serve_ledger.go:573` (`region`) | Le publié a `zone`, `shield`, `body` : même donnée sous un autre nom, à adapter (D-15). |
| `equipmentActivations[]` | Go `serve_ledger_more.go:450` | Erreur de compilation ; fonction touchée : son registre d'événements. |
| `Ping.EnemyCount` | Go `serve_ledger_places.go:332` | Erreur de compilation. |
| `LabelCatalog.LaunchSpeeds` | Go `internal/refdata/labels.go:261` | Erreur de compilation. |
| `PontParManche.WithSeats`, `EntreeDuDrapeau` à 4 arguments | Go `internal/build/options.go:55,59` | Erreur de compilation. Le quatrième argument était déjà refusé en D-15. |
| `projectileAttach.pose` en trois réels | `scene3d/flights3d.ts:736` | Le publié a trois entiers : à adapter. |
| `weaponPads[].previews[]`, `equipmentEpisodes[].q`, `zoomReads[]` | Écrits par son décodeur, PAS lus par la scène à ce commit (`lib/api/types.ts:2981` : « not yet drawn ») | Rien. |

### Demandes déjà connues, adaptées dans notre fork (D-15)

`damages` / `damage`, `actions` / `gestures` et `reloads`, `entityDamages` / `offUnitDamage`,
`damage.by` et `src` en pointeur, axes des socles en tableau (`serve_placed_weapons.go:88,90`,
`serve_weapons_doc.go:207`), colonnes `fullRate` de visée et de vitalité. Elles reviennent en conflit
à chaque fusion : c'est attendu.

Les quatre clés de premier niveau typées par sa scène et absentes du publié sont `actions`,
`damages`, `controlSpans`, `grenadeSwaps` (vérifié sur `web/src/lib/api/generated.ts` : 76 clés
contre 94 publiées).

---

## 6. Risque de stabilité

### Ce que disent ses propres documents (vérifié, `docs/TODO.md` et `docs/KNOWN-ISSUES.md`)

- 21 mentions « pas vu dans l'application » dans son TODO. Les plus proches de nous : carte en cache
  rouverte (ligne 454), faces arrière Forge (448), HUD préchauffé (425), détecteurs de blocage sur
  une construction minifiée (435).
- Vue 3D toute noire à la première ouverture d'un lancement, avec un pilote graphique donné (453).
- Ouvertures de plus en plus lentes en fin de longue session, 212 à 379 s au lieu de 30 à 90 ;
  cause non établie (478).
- Machine difficile à utiliser pendant que l'application tourne, cause non trouvée (472).
- Les derniers commits sont du décodeur et du TODO (pads, échanges de grenades, annonceur), pas des
  corrections de stabilité.
- Rien de ce qui suit sa v0.2.11 n'a été publié ni vu par ses utilisateurs.

### Trois points de fusion possibles (vérifié par simulation)

| Point | Commits | Conflits de contenu hors décodeur | Schéma de sa copie | Ce qu'il contient |
|---|---|---|---|---|
| `v0.2.11` (`0a04345d`, 15/12) | 90 | 6 | 155 | Sa dernière version PUBLIÉE. Notre décodeur v1.12.2 (schéma 157) a déjà repris l'essentiel. |
| Veille du fil séparé (`29925030`, 21/12) | 910 | 27 | 159 | Carte partagée entre matchs, horloge de manche, second canon. Ni fil séparé, ni correctif de three, ni bibliothèques par révision. Jamais publié. |
| `4a2f260e` (29/12) | 1 882 | 71 | 176 | Tout, dont une semaine de refonte du dessin. |

### Recommandation

**Fusionner en deux marches : `v0.2.11` d'abord, `4a2f260e` ensuite.**

- `v0.2.11` coûte une demi-journée d'agent, respecte la règle « on fusionne SES versions » (D-22) et
  donne un tag du fork livrable : c'est le filet si la seconde marche échoue à ses gates.
- `4a2f260e` reste la cible, en mode page. Fusionner un commit non publié est un écart à D-22 : à
  faire valider.
- Ne pas viser un commit intermédiaire « plus sûr » : aucun n'a été publié ni testé comme un tout,
  et le 21/12 n'apporte pas la stabilité d'une version.
- Si le gate d'ouverture et de mémoire (L2) échoue sur `4a2f260e` : livrer la 8.4.0 sur `v0.2.11`.

---

## Plan de fusion

Règles communes : un worktree par agent qui écrit ; `GOWORK=off` ; cache de compilation dédié ;
aucun navigateur pour un agent ; vérifications à l'écran groupées à la fin, pour l'utilisateur.

### Pistes

- Piste F (fork), sur le chemin critique : F0 à F6.
- Piste D (décodeur, autre agent) : parallèle à F0 à F3. F2 et F4 l'attendent.
- Piste C (coquille de bureau) : indépendante, parallèle à tout.
- Piste L (LevelUp) : après le tag de F6.

### Étapes fermées et gates

| Étape | Contenu | Gate vérifiable | Modèle |
|---|---|---|---|
| F0 | Fusion de `v0.2.11` dans une branche du fork ; mêmes règles mécaniques que F1 ; CI du fork ; tag `v0.2.11-levelup.1` | 0 marqueur de conflit ; `go build ./... && go vet ./...` ; `tsc -b` ; vitest complet (`--maxWorkers=2`) ; CI verte | Sonnet |
| F1 | Fusion de `4a2f260e`, résolutions MÉCANIQUES seulement : copie du décodeur supprimée ; les 21 fichiers du décodeur rangés à tort dans `cmd/` supprimés ; notre `go.mod` ; imports des deux briques réécrits ; `internal/firstperson/library_test.go` supprimé comme chez lui | `ls third_party/film-decoder` échoue ; aucun `zoom_*.go`, `control_spans*.go`, `grenade_swaps*.go` sous `cmd/` ; `grep` des imports `JGtm/halo-infinite-(map-images\|files-reader)` = les 3 lignes d'avant | Haiku ou Sonnet |
| F2 | Go : 35 fichiers en conflit ; les 8 reprises de la section 1.2 ; 7 routes ; liste d'exclusion ; régénération ; relecture de `host.go` contre sa fonction de construction ; relecture de `host_usage.go` et `host_remove.go` contre le rangement par révision | `go build ./... && go vet ./...` ; `genhostserver.mjs --check` ; `go test ./internal/hostserver/... ./theater/... ./internal/meshjobs/... ./cmd/...` verts, dont `host_netguard_test`, `host_revision_test`, `host_store_test` | Sonnet |
| F3 | Web, mode page : 36 fichiers en conflit ; rebranchements de 1.3 ; 26 adresses et 12 constantes ; 21 ressources partagées ; 2 libellés ; retrait de `mapKey` ; préchargement re-clé | `tsc -b` : 0 erreur ; verts : `embed/contract.test.tsx`, `sceneMemory.test.tsx`, `sceneBitmaps.test.tsx`, `serverAddress.guard`, `serverBaseSites`, `sharedResources3d.guard` (liste vide), `locales.test`, `declaration.test` ; vitest complet vert | Sonnet ; Opus pour `Replay3DView.tsx`, `replayScene3d.ts` et `exportHud.ts` (motif : fusion de sens dans des fichiers de 1 000 à 4 000 lignes, où un branchement perdu ne casse pas la compilation) |
| F4 | Frontière du document : `roundClock`, `damage`, `pose`, clés neuves ; `publishedReads.json` | `go test ./internal/build/publishedcontract/` vert contre la version du décodeur exigée ; `publishedReads.test.ts` vert | Sonnet ; dépend de D |
| F5 | Paquet : `threeInternals()` dans `vite.embed.config.ts` (page et workers) ; `pack-embed.ts` livre tout `assets/` | `npm run build:embed` ; `pack.test.ts` vert ; l'archive contient `cullAnswerWorker3d-*.js` et ne contient pas `drawWorker-*.js` ; aucune adresse `/assets/` absolue | Sonnet |
| F6 | Revue par un contexte neuf, CI du fork, tag | CI verte sur le commit tagué ; constats P0 et P1 corrigés | Fable (revue) |
| C1 | Coquille : caches graphiques à tailles égales de 512 Mio avec descente par paliers, arguments d'arrière-plan, extensions WebGL en projet | `make desktop-test` ; test de `webview_args.rs` mis à jour | Sonnet |
| L1 | LevelUp : montée du `replace` et du paquet web ; retrait de la clé de carte ; relais des 3 routes ouvertes ; amendement de l'ADR 0051 | `go build -tags=scene3d ./...` ; tests `scene3d`, `service/replay3d`, `archlint` ; vitest des fichiers de la scène et de `vite.scene3d*.test.ts` ; `tsc` | Sonnet |
| L2 | Mesure sur l'application installée de test, avec l'outil du 14/12 : premier match, second match de la même carte, mémoire après 6 matchs | Premier match et second match pas plus lents que la référence du 14/12 (22 s et 12 s) de plus de 20 % ; pas de perte du contexte graphique en 6 ouvertures. Sinon : repli sur `v0.2.11-levelup.1` | Sonnet + utilisateur |
| L3 | Vérifications à l'écran, groupées, par l'utilisateur ; journal des décisions ; registre des reports | Lignes versées dans la collection des vérifications | Haiku (saisie) |

Chemin critique : D (première version du décodeur, même en pseudo-version) -> F2 et F4 -> F6 -> L1
-> L2. F3 et F5 n'attendent pas le décodeur. C1 n'attend rien.

Deux fusions de F0 et F1 dans la même branche : une tâche, une branche, deux commits de fusion.

### Pièges à écrire dans le plan

1. Git propose de déplacer les fichiers neufs de sa copie du décodeur vers `cmd/infinite-theater-3d/`.
   Les supprimer, ne jamais les « déplacer ».
2. Un champ neuf de `serverHandlers` non rempli par `host.go` ne casse rien à la compilation.
3. Une adresse lue au chargement d'un module passe tous les tests de types et casse à l'écran :
   seules nos deux gardes la voient.
4. `git merge --abort` échoue dès qu'un fichier fusionné a été retouché : travailler sur une branche
   jetable.
5. La reconstruction du dossier 3D commun touche les deux serveurs du poste.

---

## Questions ouvertes, avec recommandation

| # | Question | Recommandation |
|---|---|---|
| 1 | Fusionner un commit non publié (écart à D-22) ? | Oui, en deux marches, avec `v0.2.11` comme filet. |
| 2 | Fil de dessin séparé dans la 8.4.0 ? | Non. Entrée de backlog, à rouvrir quand il l'aura publié. |
| 3 | Correctif de three dans notre paquet ? | Oui : c'est ce que son application exécute. Si L2 échoue, essayer sans avant de replier. |
| 4 | Lot de modèles d'armes par match dans l'hôte (`weaponModels`) ? | Non au départ (nil) : il construirait les armes d'inconnus que nous n'affichons pas. |
| 5 | Introduction de carte (survol avant le match) ? | Refuser la route ; fonction de son écran, hors périmètre. |
| 6 | Nom du tag du fork après la seconde marche ? | `v0.2.11-levelup.2`, commit amont noté dans `go.mod` comme aujourd'hui. |
| 7 | Exclure ses commandes « pro » du serveur copié ? | Oui si la compilation le permet : code mort et appel à `sqlite3`. |
| 8 | Caches graphiques de la coquille à 512 Mio ? | Oui, tout de suite, hors fusion (C1). |
| 9 | Reprendre dans le décodeur toutes ses demandes neuves, ou adapter dans le fork ? | À trancher avec l'inventaire du décodeur. Côté scène : `roundClock` est le seul cas qui casse sans adaptation. |

## En bref

- La fusion de `4a2f260e` est faisable : après résolution mécanique il reste 25 erreurs Go et 62 erreurs
  web, toutes listées, et nos gardes désignent précisément ce qui est à reprendre.
- Notre entrée pour une page hôte reste sur le dessin « dans la page » sans rien activer ; le fil séparé
  ferait perdre la carte gardée entre deux matchs et casse l'adresse du serveur.
- Son code a une semaine de refonte non publiée : fusionner d'abord sa v0.2.11 comme filet, puis la
  cible, avec un gate d'ouverture et de mémoire.

Décisions attendues : **valider la fusion en deux marches** (question 1), **confirmer « pas de fil
séparé en 8.4.0 »** (question 2), **autoriser le correctif des caches graphiques de la coquille**
(question 8).

Attention : la première ouverture après la montée reconstruit cartes, couches, bibliothèques et sons,
dans le dossier 3D commun aux deux serveurs du poste.
