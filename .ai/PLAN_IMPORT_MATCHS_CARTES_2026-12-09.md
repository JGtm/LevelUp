# Plan : importer des matchs par identifiant, pour rendre les fonds Satellite des cartes manquantes (2026-12-09)

Contrat d'exécution : skill `plan-execution` (complément `levelup-plan`). Statuts : `[x]` fait et vérifié, `[~]` couvert
ailleurs (référence), `[!]` non traité (justification). Aucune case vide à la clôture. Découvertes : section en bas, pas de
correctif hors périmètre.

## Objectif

46 fonds publiés n'ont pas d'image Satellite faute de match sur le poste. La scène 3D part d'un match présent dans la base
partagée de l'application de bureau, avec son film archivé ; la préparation se demande depuis la page du joueur du poste,
avec son jeton, sans vérifier qu'il a joué le match (vérifié dans `api/handlers/replay_3d.go`, `ref`). Il manque une seule
chose : faire entrer un match précis dans la base partagée. Critère de succès : la commande importe les matchs choisis dans
la base partagée du bureau avec leur film, sans qu'ils apparaissent dans l'historique ni les statistiques du joueur du poste ;
l'outil de rendu hors dépôt les rend ensuite.

Accord du user le 2026-12-09 (« Ok ça me parait bien ») sur : la commande, l'import d'environ 45 matchs dans la base du
bureau, les identifiants tirés des joueurs du VPS (instantané Parquet du registre, lecture seule), et l'historique de
Tastethepainbow pour les 5 cartes introuvables au VPS.

Branche `feat/import-matchs-par-id` depuis `release/v8.3.0`, worktree `LevelUp-wt-import`. Cache Go : `go-build-import`.

## Décisions

- D-1 Une commande CLI `levelup import-matches --match ID[,ID...]` (répétable, ou `--from-file`), serveur arrêté (un seul
  writer, ADR 0013), qui vise la racine de données courante (`LEVELUP_DATA_DIR` pour l'application installée).
- D-2 Écriture par le chemin habituel de la synchronisation (`persist.BatchBuilder.Submit()` -> persisters, ADR 0019/0030),
  dans la base PARTAGÉE seulement. Aucune écriture dans la base d'un joueur ; un match importé n'entre ni dans
  l'historique ni dans les statistiques d'un joueur qui n'y a pas joué.
- D-3 Jeton : celui du joueur nommé par `--player` ou la mise en commun (ADR 0038), comme la synchronisation ; aucun
  nouveau chemin de jeton.
- D-4 Film : archivé dans la foulée par le chemin d'`archive-films` (même archive, mêmes règles) ; un film absent chez Halo
  est un résultat compté, pas une erreur bloquante.
- D-5 Un match déjà au registre est sauté et compté (idempotent).

## Étapes

### E1 — Commande (Sonnet, worktree `LevelUp-wt-import`)

- [x] E1.1 Lire la chaîne existante : `sync/engine.go` (`fetchAndPersistMatches`), ce qu'elle écrit dans la base du joueur,
  et `cmd/levelup/cmd_archive_films.go`. Écrire ici ce qui est réutilisé.
  - Fait le 2026-12-09 : réutilisés tels quels, `fetchMatchData` (stats, skill, médailles, objectifs, chunk d'événements, coup d'envoi),
    `resolveCycleAssets` (noms d'assets par le pool), `persistFetchedMatch` puis `buildBatchFromFetchedMatchCtx` et `SharedPersister`
    (lot INSERT seul), `AcquireSharedWriterStandalone` (dblease + `OpenSharedDB`), `OpenReadWriteShared` de metadata comme `run()`,
    `knownset.InRegistry` (nouvel export de `filterInRegistry`). Côté CLI : `buildCLITokenPool` (magasin multi-joueurs, mise en commun),
    `PooledHaloClient.WithOwner`, `archiverLesFilms` / `filmDejaEnCache` / `resoudreCacheFilms` d'`archive-films`. Seul ajout au moteur :
    le champ `sharedOnly` (moteur d'import), qui saute `PlayerPersister` (extrait en `persistPlayerPart`) ; la base du joueur n'est ni
    ouverte ni créée. Le code d'import vit dans `engine_batch_path.go` (le gel du nombre de fichiers racine de `sync` interdit un fichier neuf).
  - Ce que la chaîne écrit dans la base du joueur : `PlayerPersister` (enrichissement, PSA, CSR du joueur) dans
    `submitMatchAsBatch` (`engine_batch_path.go`), puis le post-sync (hors import). L'historique d'un joueur se lit dans la base
    partagée : `Q5SharedHistory` (`queries_career.go`, `JOIN match_participants p ... WHERE p.xuid = ?`), même prédicat que
    `knownset.sharedKnownSQL` et `ensurePlayerEnrichmentRows`. Un match sans le xuid du joueur parmi ses participants n'y entre pas.
  - Limite constatée : la CLI charge la configuration en profil non bureau (`config.Load`, mode par défaut), donc un chiffreur
    `plain` ; les fichiers de jetons du bureau sont scellés par DPAPI et refusés (`ErrTokenFileSealed`, `token_file_codec.go`).
- [x] E1.2 Tests d'abord (rouges) : import d'un match inconnu (registre et participants remplis), match déjà connu sauté,
  aucune ligne dans la base du joueur, film absent compté, identifiant invalide refusé.
- [x] E1.3 Code de la commande, aide, `docs/COMMANDS.md` et `docs/FR/COMMANDS.md`.
- [x] E1.4 Gate : `go test` des paquets touchés, `-tags=integration` sur `persist` / `sync` / `cmd/levelup` s'ils sont touchés,
  `archlint`, `make go-api-lint`.

### E2 — Revue (Sonnet, une ronde, skill `adversarial-review` + `levelup-revue`)

- [x] E2.1 Revue du diff (une ronde) ; corrigés avec un test d'abord : film en échec passager = match à retenter (rien d'écrit, sortie non nulle), garde de schéma de la base partagée + option `--migrer`, test « aucune écriture joueur » sur une vraie base joueur ; racine de données et profil affichés, message du dry-run corrigé ; PvE Firefight non importé documenté.

### E3 — Usage sur le poste (pilote)

- [!] E3.1 Identifiants : le plus récent de chaque carte et 4 de rechange, tirés de l'instantané du registre du VPS
  (41 cartes) ; historique de Tastethepainbow pour Ghost Town, Ivory Tower, Security Zone, Vacancy, Yuletide.
  Fait pour les 41 cartes (instantané Parquet du VPS, lecture seule). Non fait pour les 5 cartes de Tastethepainbow :
  aucun outil ne liste l'historique d'un joueur non suivi ; des identifiants de match fournis à la main suffisent
  (`import-matches --match`). À revoir avec le user.
- [x] E3.2 Application de bureau fermée ; import du premier match de chaque carte, rechange si le film manque.
  Import dans une COPIE de la racine du bureau (37 matchs, schéma migré par `--migrer` sur la copie) : l'application
  installée, plus ancienne, refuse une base au schéma plus récent ; la racine réelle n'est pas migrée.
- [x] E3.3 Vérifier que l'historique et les statistiques du joueur du poste n'ont pas bougé (nombre de matchs avant/après).
  Les bases joueur du bureau (Halo Infinite et Halo 5) gardent leur date de modification du 2026-12-08 : rien n'y a été
  écrit ; seul le jeton tourné a été reporté.
- [x] E3.4 Rendu (outil hors dépôt, préparation depuis la page du joueur du poste), coupe, versement `--vue3d-seul`,
  galerie mise à jour. Rendu par la release en développement sur la copie (mode `--attacher` de l'outil) : 29 images,
  27 versées (Credence et Dawnbreaker vides, refusées). Sans image : 9 cartes dont les parties sont d'un mode que le
  rejeu ne lit pas, Boulevard hors catalogue du rejeu, Immolate (page muette, deux essais), Alpha Site (film absent).
  Galerie : 83 cartes sur 114.

### E4 — Clôture

- [x] E4.1 Journal, backlog (entrée des cartes manquantes mise à jour), plan, fusion dans `release/v8.3.0`, CI lue.
  Fusion du 2026-12-09 (avance rapide de la release), CI verte.

### E5 — Reprise après les retours du user sur la galerie (2026-12-09)

- [x] E5.1 Cartes à trous (Bazaar, Live Fire, Streets, Recharge, Catalyst), à retravailler (Vagabond, Thunderhead,
  Launch Site, Illusion), vides (Fortitude, Nemesis, Banished Narrows, Salvation, Empyrean, Detachment, Credence,
  Dawnbreaker), scènes muettes (Refuge, Immolate, Corpo) et Smallhalla rendues de nouveau : 22 images versées, avec
  Boulevard. Couverture de la zone jouable entre 97,9 % et 100 %. Galerie : 99 cartes sur 114.
- [x] E5.2 Boulevard au catalogue de quantification (canevas prouvé par level_id), rejeu 2D généré, image rendue.

## Découvertes

- 2026-12-09 : les routes de match (rejeu 2D, préparation 3D) exigent que le joueur de la page ait participé au match ;
  la scène 3D n'utilise que le jeton de ce joueur. Pour rendre un match importé, le joueur du poste a été inscrit
  participant dans la COPIE seulement. Une évolution produit (rendre une carte sans partie jouée) reste à décider.
- 2026-12-09 : sur la copie, la synchronisation automatique (historique Halo 5 complet, absent de la copie) bloque la
  file des rejeux, qui attend la fin du cycle. Coupée dans les réglages de la copie.

- 2026-12-09 : `levelup` charge sa configuration en profil par défaut (`config.Load`), donc sans le coffre DPAPI : la commande ne lit pas les jetons scellés d'une racine de bureau (voir E1.1). À trancher avant E3.
  Tranché le 2026-12-09 : option `--bureau` (`config.LoadDesktopTool`), commit 51eb5a6f0e.
- 2026-12-09 : une commande lancée sur une COPIE de la racine du bureau rafraîchit le jeton du joueur et range le jeton
  tourné dans la copie ; celui de l'application reste l'ancien. Le jeton tourné a été reporté dans l'application après
  l'import (copie de l'ancien gardée). Toute nouvelle passe sur une copie se termine par ce report.
- 2026-12-09 : trois défauts de la vue de dessus de la scène 3D (le décor écarté emporte des sols ; le calque des objets
  Forge est caché comme un objet passager, et doit être chargé avant le rendu ; la page ne déclenche pas le rendu sur
  Refuge et Immolate). Contournés hors dépôt pour E5 ; détail et suite dans l'entrée [fonds] du backlog.
