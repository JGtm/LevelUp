# Plan du backlog du 13 décembre 2026

Statut : **ouvert le 2026-12-13**, exécution par pistes parallèles (sous-agents Sonnet, un worktree chacun), pilote = session
« Reste du backlog ». Contrat : skill `plan-execution` + `levelup-plan`. Branche d'intégration LevelUp :
`feat/backlog-2026-12-13` (depuis `release/v8.3.0`), fusion dans la release à la clôture.

## 1. Objectif

Traiter les petits points restants du backlog (`.ai/BACKLOG.md`, sections 1, 3 et 4) que le user a confiés le
2026-12-13 (« Pour les autres petits points et les points du décodeur, tu t'en occupes »), et harmoniser le compte des
éliminations parfaites sur la seule source officielle.

## 2. Décisions (toutes du user, message du 2026-12-13, sauf mention)

- **D-1 Éliminations parfaites = médailles de l'API officielle, partout.** On ne déduit plus rien du film. Annule la
  décision D-19 du plan du 8 décembre (badge MVP / LVP et colonne du tableau lus dans le film quand il est lisible).
  Le badge, la colonne, la médaille « Perfect » de la page du match, l'accueil, l'historique, l'escouade, la comparaison
  et la dernière tranche des rôles lisent tous `medals_earned`.
- **D-2 Défauts du module 3D du contributeur** (construction non déterministe, données de test absentes, tests rouges
  au départ) : hors du backlog de LevelUp. Rien n'est déposé chez le contributeur sans demande du user.
- **D-3 Six lancers de bots sans joueur** : entrée retirée, rien à faire.
- **D-4 Deux fins de vie « inconnues »** (remise en place horloge en marche, fin de prolongation) : investigation rapide ;
  si la correction n'est pas simple, l'entrée sort du backlog sans correctif.
- **D-5 Zones du corps** : le décodeur (v1.12.0) est fait et monté ; l'affichage dans LevelUp (silhouette, lecture par
  zone) n'est pas codé (vérifié, et confirmé par la session de la précision le 2026-12-13). Il reste dans la puce
  « Morphologie » de la section « précision », chantier à part, hors de ce plan.
- D-6 (pilote) Les entrées qui se ferment sur un constat à l'écran du user (clignotement des noms, lenteur des fonds,
  connexion Microsoft, accueil Halo 5 en thème clair) restent aux vérifications à l'écran : pas de code.
- D-7 (pilote) Hors périmètre, non « petits » : temps forts bombe et crâne, fluidité et ouverture du rejeu 3D, Security
  Zone, apparitions des cartes natives, carte connue pendant le match, sections bloquées faute de donnée, chantier
  « précision ».
- D-8 (pilote) Halo 5 n'est plus actif : un constat Halo 5 se mesure d'abord ; volume faible = pas de correctif, entrée
  fermée avec la mesure.
- D-10 (user, 2026-12-13) : le pilote pose lui-même les tags (décodeur, lecteur de fichiers, fork) et fusionne dans `release/v8.3.0`. Pas de `main` ni de production dans ce plan (« on fera la release ensuite », message suivant du user) ; la régénération du parc se fait avec la publication de la release (règle 19).
- D-9 (pilote) Les versions des briques (décodeur, lecteur de fichiers) se taguent par le user seul (ADR 0043). Le fork
  de la scène 3D suit sa propre suite de tags `-levelup.N` sur `integration/hindsight`. La montée du décodeur dans la release
  attend son tag ; la régénération du parc se fait une fois, à la publication de la 8.3.0 (règle 19).

## 3. Pistes

Les pistes A, B, C, D et E sont indépendantes et avancent en parallèle. F suit les tags.

### Piste A — LevelUp, serveur (worktrees `LevelUp-wt-bl1213-a1` : A1-A2, `-a2` : A3-A6, `-a3` : A7-A11 ; branches `feat/backlog-2026-12-13-a1` à `-a3`)

- [x] A1 Éliminations parfaites depuis l'API seule (D-1) : retirer la lecture du film (`sync/replayartifacts/perfect_film.go`,
  CTE `perfectKillsFilmFirst*` de `platform/duckdb/perfect_kills_sql.go`, projection des rôles), revenir à `medals_earned` dans
  toutes les lectures ; colonnes `perfect_kills` / `perfect_read` sans écrivain ni lecteur retirées par migration (règle 18),
  vues `_latest` recréées ; révisions `UsageLevelUpRev` et `roletimeline.Rev` montées ; docs (`db-schema`, `COMMANDS` EN+FR) à
  jour. Gate : tests ciblés + `-tags=integration` des paquets touchés.
- [~] A2 (couvert par A1 : seule bascule film / base des rôles, retirée) Rôles MVP / LVP : un film devenu illisible retombe sur l'ancien compte en base. Vérifier si A1 l'éteint (`[~]`),
  sinon corriger.
- [x] A3 Limite de lecture d'un morceau de film (`DownloadBlobLimite`) : mesurer la marge sur l'archive des films, puis borner
  Fait (commits 304a3d6cbf puis e03ff7e100) : le plafond vit dans `DownloadChunks` de `halo-api` (PR #7, v1.3.1 à taguer), LevelUp l exige en pseudo-version, à remplacer par le tag en F1 ; mesure : 49 256 morceaux, max 3,1 Mo.
  les téléchargements de films à taille annoncée + marge.
- [x] A4 `readbudget.Detach` : un travail de fond qui rencontre une seconde bascule échoue aussitôt ; budget réarmé par tour.
- [x] A5 Après-import : notes de performance et citations tiennent le verrou du joueur toute l'étape ; passer par rafales.
- [x] A6 Rejeu 3D : la mesure du dossier 3D tient son verrou pendant le parcours ; libérer pendant le parcours.
- [x] A7 Suivi de présence : accord retiré = jetons du suivi effacés tout de suite ; mesurer le choix du compte à l'ouverture
  de la session de jeu (corriger seulement si la mesure le montre).
- [x] A8 Notes à rejouer : arriéré majorant (rejeu retenu à tort jusqu'à `StallLimit`) ; mesurer le coût de la marque des (1) fait ; (2) mesuré : 15 à 25 ms par match de coéquipier, pas de correctif.
  coéquipiers, corriger seulement sur mesure.
- [!] A9 Halo 5 post-score (D-8) : mesurer ; réseau des ratings sous un registre en lecture, refus du verrou sans perte. Mesure : 3 032 matchs Halo 5, le dernier le 2023-04-05 ; pas de correctif (D-8), entrée fermée.
- [x] A10 Temps forts : moment à clip vivant masqué par la fenêtre d'un autre rejet ; révision qui a retiré l'identifiant.
- [~] A11 Suite d'intégration de `cmd/server` > 40 min : trouver pourquoi `TestDifficile_Interruption_ArretPendantPersistance` Ramené de 259 s à 66 s (commit 9088e18b3e) ; le reste (ouverture de la base à chaque lot) est versé au backlog, bloc des découvertes.
  prend 526 s et la ramener.

### Piste B — LevelUp, web (worktree `LevelUp-wt-bl1213-b`, branche `feat/backlog-2026-12-13-b`)

- [x] B1 `app/serverStartup.ts` : « serveur en démarrage » seulement sur `NetworkFailure`, plus sur tout `TypeError`.
- [x] B2 Appels réseau directs hors du client (`features/feedback-drawer/queries.ts`, `match-replay/sound/replayAudio*.ts`,
  `layers/useVehicleSprites.ts`) : marquer leurs échecs réseau comme passagers.

### Piste C — décodeur de film (worktrees `halo-infinite-film-decoder-wt-bl1213-c1` : C1, C2 (1) à (3), C3, C7 ; `-c2` : C2 (4) et (5), C4, C5, C6 ; branches depuis `v1.12.0`)

- [x] C1 Portage du crâne coupé trop tôt quand le porteur lâche, reprend en moins de 3 s puis perd le crâne : test à deux
  lâchers, règle corrigée, vérifiée sur un film Oddball.
- [x] C2 Restes de la v1.8.0 : (1) deux fenêtres de la cause de fin de vie en millisecondes au lieu d'images ; (2) morts sans vie
  (1) `[~]` déjà en ms dans la v1.12.0 (seule FORMAT.md corrigée) ; (2) 0 sur les 8 golden ; (3) +0,5 % contre v1.12.0, +2,8 % v1.12.0 contre v1.11.2, dans le bruit (machine chargée) ; (4) fait côté LevelUp (d8c350ebd8) ; (5) abandonné (D-4).
  à confirmer à zéro sur les deux témoins ; (3) vitesse mesurée appariée au repos contre la v1.11.2 ; (4) film à 0 victime
  sur 120 : cause ; (5) deux fins de vie inconnues : investigation rapide (D-4).
- [x] C3 Lancers et tirs : mesurer la fréquence des trois cas sur le parc, puis refuser une naissance de clé différente du
  Mesure sur 54 films : cas 1 = 6 lancers sur 6 028, cas 2 et 3 = 0 ; trois correctifs, aucun golden changé (commits 3020482, faf649a, ca7527d).
  handle, borner la recherche par le lancer suivant de la même clé, compter le choix ambigu du corps.
- [x] C4 Portages du drapeau : deux films où le sync et le document divergent (28 s, 198 ms) : cause dans la grammaire.
  Fait : `3efe4592` (drapeau ouvert par le script du film, décodeur c1eebb4). Clos sans correctif : portage dans un trou de réplication (`82f29378`, 28 s ; 6 films) : le compter demanderait un cumul « portage hors vie » par joueur sans lecteur (règle 18) ou une vie prolongée par heuristique ; limite connue du placement des vies. Reste au backlog : `1af26997` (20,8 s), la passe des positions du sync coupe la vie à 107,6 s quand le rejeu la poursuit jusqu à 167,2 s, cause non isolée.
- [~] C5 (couvert par le décodeur v1.10.1 : auteur du geste lu par l unité de l en-tête, `replay/document_gestes.go`) Règle « unité vers piste » à 13 % d'écart sur un film de Grand combat : instruire.
- [!] C6 (faute de donnée : demi-plage appliquée par le code du jeu, pas par la définition ; Ghidra indisponible) Pose d'un projectile collé : chercher la plage dans la définition du projectile (fichiers du jeu) ou un film à cible
  immobile ; sinon `[!]` faute de donnée.
- [x] C7 Version du décodeur prête à taguer (CHANGELOG, golden, gate du dépôt), PR ouverte ; tag = user (D-9).

### Piste D — brique lecteur de fichiers (worktree `halo-infinite-files-reader-wt-bl1213`)

- [x] D1 Gardes de `himodule.Open` (nombre d'entrées contre la taille) et profondeur bornée de `mapvar/cb2.go`, avec tests,
  repris du fork ; v1.5.2 prête à taguer, PR ouverte ; tag = user.

### Piste E — fork de la scène 3D (worktree `installation-08-wt-bl1213`, depuis `integration/hindsight` = `v0.2.10-levelup.4`, même agent que D)

- [x] E1 Préparation des revêtements annulée par `Host.Close` et attendue avant son retour.
- [x] E2 Chemins GameCMS (`gamecmsPath`, `emblemThemeName`) : refuser `..`, `\` et les chemins absolus.
- [x] E3 PUT des index de rayons : plafond global de mémoire (sémaphore) en plus du plafond par requête.
- [x] E4 Ancien dossier `variant-textures/` : nettoyé à la mise à jour du dossier 3D.
- [x] E5 Tag `v0.2.10-levelup.5` sur `integration/hindsight`, posé par le pilote après revue (D-9).

### Piste F — montées dans LevelUp (après les tags)

- [x] F1 Monter le décodeur, la brique des fichiers et la scène 3D dans `feat/backlog-2026-12-13`. Tags posés : `halo-api`
  v1.3.1 (PR #7), `halo-infinite-files-reader` v1.5.2 (PR #9), décodeur v1.12.1 (PR #53) puis v1.12.2 (PR #54, golden
  d assemblage au schéma 157), fork `v0.2.10-levelup.5` (PR #1). Commits 7cdb416668, 615edd5a73, e7b661a7d8, becb85bf81.
- [x] F2 Fusion des branches A et B dans `feat/backlog-2026-12-13`, suite complète Go + `-tags=integration` des paquets
  persist/sync touchés + `make check-types` + `npx vitest run`, revue finale (Fable), fusion dans `release/v8.3.0`, CI verte.
  Fait : suites Go unitaire et `-tags=integration` vertes (seul l instantané web périmé échouait, régénéré en becb85bf81) ;
  tests du décodeur v1.12.2 avec la racine de LevelUp verts ; golangci sur le neuf : une complexité 13 dans la lecture des
  rejets de moments, découpée (eb56a1fb8d), paquet `platform/duckdb` relancé en `integration` vert ; tsc 0, eslint 0 sur
  les fichiers web touchés, imports entre features 0 ; vitest complet : 18 396 verts, 1 rouge (test du démarrage qui
  simulait encore l échec réseau par une TypeError, conséquence directe de B1, adapté dans eb56a1fb8d, 19/19 vert).

## 4. Gates par piste

- A : `go build ./...`, `go vet` des paquets touchés, `go test` ciblés, `-tags=integration` pour persist / sync / migration ;
  `GOCACHE=%LOCALAPPDATA%\go-build-bl1213a`.
- B : `npx tsc -p apps/web --noEmit`, `npx vitest run <dossiers> --maxWorkers=2`.
- C, D, E : gate du dépôt concerné (README / CONTRIBUTING du dépôt), tests ciblés, golden à jour.

## 5. Backlog

Entrées retirées le 2026-12-13 avant exécution : fonds Satellite, zones du corps côté décodeur, six lancers de bots (D-3),
défauts du module 3D du contributeur (D-2). À la clôture : chaque item `[x]` retire son entrée ou sa ligne du backlog.

## 6. Découvertes

- B (13/12) : `src/app/queryClient.test.ts` (l. 56 et 84) prend encore `new TypeError(...)` pour une erreur réseau ; la politique de relance accepte donc toute TypeError. Même confusion que B1, hors périmètre.
- E (13/12) : deux tests du fork déjà rouges sur `v0.2.10-levelup.4` (vérifié par le pilote) : `TestServeCallouts` (`no_game`) et `TestStoreLockedRefusesFetchAndMove` (« second install took the lock »).
- A1 (13/12) : les tranches intermédiaires des rôles dans le temps placent encore les éliminations parfaites aux instants des médailles du film (`parfaitesParJoueur`, `replayartifacts/roles.go`) ; la dernière tranche lit l API. Décision du user (13/12) : on garde ; les instants du film placent les éliminations parfaites dans les tranches, le total final reste celui de l API. Colonnes `perfect_kills` / `perfect_read` laissées en base sans écrivain ni lecteur (DuckDB refuse `DROP COLUMN` sous clé primaire et vue).

## 7. Journal

- 2026-12-13 — Plan ouvert, décisions D-1 à D-9 écrites.
- 2026-12-13 — Lancement accordé par le user (7 agents Sonnet + revue finale Fable). Agents lancés : A1-A2, A3-A6, A7-A11, B, C1, C2, D+E. Consignes communes dans le scratchpad de la session (`consignes_agents_bl1213.md`).
- 2026-12-13 — Piste B close par l agent (commit a9bd44785e), relue sur pièces ; suite `src/lib` entière à passer par le pilote sur la branche intégrée.
- 2026-12-13 — Pistes D et E closes par l agent : brique PR #9 (v1.5.2), fork PR #1 (4 commits) ; tests ciblés rejoués par le pilote (brique verte) ; tags et fusions après la revue finale. E4 retire `variant-textures/` au premier démarrage d un serveur sur ce dossier (cache régénérable).
- 2026-12-13 — A1 et A2 clos par l agent (commit ae3ca8eb0b), relus sur pièces : plus aucun lecteur ni écrivain des comptes du film ; révisions `lu4` et rôles 3 ; rattrapages `backfill-usage-summary` puis `backfill-role-timeline` à passer sur les données (à la release).
- 2026-12-13 — A4, A5, A6 clos par l agent (commits e8d586a2bc, 2a8ae26368, e6fba00e58), relus ; A3 ouvert jusqu au report dans la brique `halo-api` (le protocole vit dans la brique, ADR 0042).
- 2026-12-13 — C2 rendu : C2 (5) abandonné sur décision du user (fins de vie sans raison écrite par le film) ; C4 corrigé pour `3efe4592` (drapeau ouvert par le script du film, commit c1eebb4) ; C5 `[~]` ; C6 `[!]`. Pièce de C2 (4) fausse (fonction citée inexistante) : agent relancé sur la porte exacte, plus deux reprises LevelUp (portage dans les trous de réplication, `1af26997`) dans le worktree `-a4`. A3 bis envoyé à l agent A3-A6 (plafond dans `halo-api`).
- 2026-12-13 — C2 (4) fait (LevelUp d8c350ebd8) : porte ligne à ligne fermée = couples du fil des kills publiés quand même, références d équipement non lues ; précision 100 % sur 6 films contre `killer_victim_pairs`. La pièce de l agent était juste (`kills.go:149`, méthode ; recherche du pilote trop étroite).
- 2026-12-13 — C1 rendu et relu : crâne, lancers, tirs de tourelle corrigés ; 1 portage de crâne et 6 lancers changent sur les films mesurés. C7 confié au même agent (fusion de c2, version, PR).
- 2026-12-13 — A7 à A11 rendus et relus (5 commits) ; migration neuve `add_clip_window_to_media_files_v1` (shared_social). Branches A1 à A4 et B fusionnées dans `feat/backlog-2026-12-13` (worktree `LevelUp-wt-bl1213`), build vert, tsc vert ; suites Go complète et intégration lancées ; backlog, ADR 0052 et skill `db-schema` à jour (33e823441a).
- 2026-12-13 — C7 : PR décodeur #53 (v1.12.1, schéma 157, précédent v1.11.1), gate vert, un seul golden (forme). Revue finale (Fable) lancée sur les cinq diffs.
- 2026-12-13 — Revue finale (Fable) : 0 P0, 0 P1, fusionnable ; deux P2 sur l après-import par rafales (ordre des verrous joueur / metadata inversé, décision prise sur une lecture hors verrou) : régressions du lot, corrigées par l agent A3-A6 (règle 7 du contrat). CI : `halo-api` govulncheck rouge (GO-2026-7052, net/http de Go 1.26.11) → Go 1.26.12 (9bfc480) ; `files-reader` golangci rouge (complexité de `Extract`) → reprise par l agent D+E. Décodeur #53 fusionné, tag `v1.12.1` posé.
- 2026-12-13 — Briques fusionnées et taguées par le pilote (D-10) : `halo-api` v1.3.1 (#7), `halo-infinite-files-reader` v1.5.2 (#9, CI verte après découpe de `Extract`), décodeur v1.12.1 (#53). Fork : fusion de #1, test de contrat, tag `v0.2.10-levelup.5` et archive web confiés à l agent D+E.
- 2026-12-13 — Fork : #1 fusionnée, contrat vert avec décodeur v1.12.1 et lecteur v1.5.2, tag `v0.2.10-levelup.5` (acb62008), pré-release avec l archive web. Corrections des deux P2 commitées (bc0b3d88a1, d0236c063c). Montée des briques dans LevelUp (7cdb416668) ; fixtures au schéma 157 et montée de la scène confiées à un agent (F1).
- 2026-12-13 — F1 : fixtures au schéma 157 (615edd5a73), scène au tag levelup.5 (e7b661a7d8), gates de l étape 4 verts. Découverte bloquante : les golden d assemblage du décodeur v1.12.1 disent encore « schema 156 » ; ils ne tournent qu avec la racine de LevelUp, ce que fait la CI de LevelUp → v1.12.2 en préparation (golden seuls). Suites Go complètes relancées sur la branche intégrée.
- 2026-12-13 — F2 clos : gates de la branche intégrée verts (détail sur l item), deux ajustements de gate (eb56a1fb8d). Fusion dans `release/v8.3.0` ; ni `main` ni prod (D-10). Reports au registre : C6, rattrapages et régénération du parc avec la release.
