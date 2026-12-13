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
- D-9 (pilote) Les versions des briques (décodeur, lecteur de fichiers) se taguent par le user seul (ADR 0043). Le fork
  de la scène 3D suit sa propre suite de tags `-levelup.N` sur `integration/levelup`. La montée du décodeur dans la release
  attend son tag ; la régénération du parc se fait une fois, à la publication de la 8.3.0 (règle 19).

## 3. Pistes

Les pistes A, B, C, D et E sont indépendantes et avancent en parallèle. F suit les tags.

### Piste A — LevelUp, serveur (worktree `LevelUp-wt-bl1213-a`, branche `feat/backlog-2026-12-13-a`)

- [ ] A1 Éliminations parfaites depuis l'API seule (D-1) : retirer la lecture du film (`sync/replayartifacts/perfect_film.go`,
  CTE `perfectKillsFilmFirst*` de `platform/duckdb/perfect_kills_sql.go`, projection des rôles), revenir à `medals_earned` dans
  toutes les lectures ; colonnes `perfect_kills` / `perfect_read` sans écrivain ni lecteur retirées par migration (règle 18),
  vues `_latest` recréées ; révisions `UsageLevelUpRev` et `roletimeline.Rev` montées ; docs (`db-schema`, `COMMANDS` EN+FR) à
  jour. Gate : tests ciblés + `-tags=integration` des paquets touchés.
- [ ] A2 Rôles MVP / LVP : un film devenu illisible retombe sur l'ancien compte en base. Vérifier si A1 l'éteint (`[~]`),
  sinon corriger.
- [ ] A3 Limite de lecture d'un morceau de film (`DownloadBlobLimite`) : mesurer la marge sur l'archive des films, puis borner
  les téléchargements de films à taille annoncée + marge.
- [ ] A4 `readbudget.Detach` : un travail de fond qui rencontre une seconde bascule échoue aussitôt ; budget réarmé par tour.
- [ ] A5 Après-import : notes de performance et citations tiennent le verrou du joueur toute l'étape ; passer par rafales.
- [ ] A6 Rejeu 3D : la mesure du dossier 3D tient son verrou pendant le parcours ; libérer pendant le parcours.
- [ ] A7 Suivi de présence : accord retiré = jetons du suivi effacés tout de suite ; mesurer le choix du compte à l'ouverture
  de la session de jeu (corriger seulement si la mesure le montre).
- [ ] A8 Notes à rejouer : arriéré majorant (rejeu retenu à tort jusqu'à `StallLimit`) ; mesurer le coût de la marque des
  coéquipiers, corriger seulement sur mesure.
- [ ] A9 Halo 5 post-score (D-8) : mesurer ; réseau des ratings sous un registre en lecture, refus du verrou sans perte.
- [ ] A10 Temps forts : moment à clip vivant masqué par la fenêtre d'un autre rejet ; révision qui a retiré l'identifiant.
- [ ] A11 Suite d'intégration de `cmd/server` > 40 min : trouver pourquoi `TestDifficile_Interruption_ArretPendantPersistance`
  prend 526 s et la ramener.

### Piste B — LevelUp, web (worktree `LevelUp-wt-bl1213-b`, branche `feat/backlog-2026-12-13-b`)

- [ ] B1 `app/serverStartup.ts` : « serveur en démarrage » seulement sur `NetworkFailure`, plus sur tout `TypeError`.
- [ ] B2 Appels réseau directs hors du client (`features/feedback-drawer/queries.ts`, `match-replay/sound/replayAudio*.ts`,
  `layers/useVehicleSprites.ts`) : marquer leurs échecs réseau comme passagers.

### Piste C — décodeur de film (worktree `halo-infinite-film-decoder-wt-bl1213`, branche depuis `v1.12.0`)

- [ ] C1 Portage du crâne coupé trop tôt quand le porteur lâche, reprend en moins de 3 s puis perd le crâne : test à deux
  lâchers, règle corrigée, vérifiée sur un film Oddball.
- [ ] C2 Restes de la v1.8.0 : (1) deux fenêtres de la cause de fin de vie en millisecondes au lieu d'images ; (2) morts sans vie
  à confirmer à zéro sur les deux témoins ; (3) vitesse mesurée appariée au repos contre la v1.11.2 ; (4) film à 0 victime
  sur 120 : cause ; (5) deux fins de vie inconnues : investigation rapide (D-4).
- [ ] C3 Lancers et tirs : mesurer la fréquence des trois cas sur le parc, puis refuser une naissance de clé différente du
  handle, borner la recherche par le lancer suivant de la même clé, compter le choix ambigu du corps.
- [ ] C4 Portages du drapeau : deux films où le sync et le document divergent (28 s, 198 ms) : cause dans la grammaire.
- [ ] C5 Règle « unité vers piste » à 13 % d'écart sur un film de Grand combat : instruire.
- [ ] C6 Pose d'un projectile collé : chercher la plage dans la définition du projectile (fichiers du jeu) ou un film à cible
  immobile ; sinon `[!]` faute de donnée.
- [ ] C7 Version du décodeur prête à taguer (CHANGELOG, golden, gate du dépôt), PR ouverte ; tag = user (D-9).

### Piste D — brique lecteur de fichiers (worktree `halo-infinite-files-reader-wt-bl1213`)

- [ ] D1 Gardes de `himodule.Open` (nombre d'entrées contre la taille) et profondeur bornée de `mapvar/cb2.go`, avec tests,
  repris du fork ; v1.5.2 prête à taguer, PR ouverte ; tag = user.

### Piste E — fork de la scène 3D (worktree `installation-08-wt-bl1213`, depuis `integration/levelup`)

- [ ] E1 Préparation des revêtements annulée par `Host.Close` et attendue avant son retour.
- [ ] E2 Chemins GameCMS (`gamecmsPath`, `emblemThemeName`) : refuser `..`, `\` et les chemins absolus.
- [ ] E3 PUT des index de rayons : plafond global de mémoire (sémaphore) en plus du plafond par requête.
- [ ] E4 Ancien dossier `variant-textures/` : nettoyé à la mise à jour du dossier 3D.
- [ ] E5 Tag `v0.2.10-levelup.5` sur `integration/levelup` (D-9).

### Piste F — montées dans LevelUp (après les tags)

- [ ] F1 Monter le décodeur, la brique des fichiers (si LevelUp en dépend directement) et la scène 3D dans
  `feat/backlog-2026-12-13`.
- [ ] F2 Fusion des branches A et B dans `feat/backlog-2026-12-13`, suite complète Go + `-tags=integration` des paquets
  persist/sync touchés + `make check-types` + `npx vitest run`, revue finale (Fable), fusion dans `release/v8.3.0`, CI verte.

## 4. Gates par piste

- A : `go build ./...`, `go vet` des paquets touchés, `go test` ciblés, `-tags=integration` pour persist / sync / migration ;
  `GOCACHE=%LOCALAPPDATA%\go-build-bl1213a`.
- B : `npx tsc -p apps/web --noEmit`, `npx vitest run <dossiers> --maxWorkers=2`.
- C, D, E : gate du dépôt concerné (README / CONTRIBUTING du dépôt), tests ciblés, golden à jour.

## 5. Backlog

Entrées retirées le 2026-12-13 avant exécution : fonds Satellite, zones du corps côté décodeur, six lancers de bots (D-3),
défauts du module 3D du contributeur (D-2). À la clôture : chaque item `[x]` retire son entrée ou sa ligne du backlog.

## 6. Découvertes

(vide)

## 7. Journal

- 2026-12-13 — Plan ouvert, décisions D-1 à D-9 écrites.
