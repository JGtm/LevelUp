# Revue adversariale — onglet « Tâches » et dossier 3D commun

Le 2026-12-01. Diff relu : `1c647e3cf0..6dfe83f5e0` (`apps/`, `cmd/`) de `feat/rejeu-3d`, et
`0430c965..d242116b` du fork. Lecture seule. Les numéros de ligne sont ceux du commit `6dfe83f5e0`
(chemins sous `apps/go-api/internal/` sauf mention). « Vérifié » : relu dans le fichier ou commande
rejouée. « Déduit » : raisonné, avec ce qui le prouverait.

## Constats

### 1. Les corrections de la revue de l'onglet « Tâches » ne sont pas dans la branche — P1, vérifié

- Où : fusion `fbb7187262` (parents `daf5ec60f8` et `bcec2de915`). Les commits `e764fe8e44` et
  `8dbefce5ad` ne sont ancêtres ni de `6dfe83f5e0` ni d'aucune branche : ils vivent sur une tête
  détachée du worktree `LevelUp-wt-3d-travaux` (`git merge-base --is-ancestor`, `git branch --contains`).
- Condition : la fusion a pris la branche `feat/rejeu-3d-travaux` restée à `bcec2de915`, 36 secondes
  après le commit des corrections.
- Conséquence : les 7 défauts que le plan dit corrigés sont présents dans le code relu. Relus :
  - `service/replay3d/jobs.go:281` : un réessai sert le jeton du dernier joueur noté sur le match
    (`r.match.XUID`), pas celui de la demande en échec (ADR 0038) ;
  - `service/replay3d/commands.go:175` : une annulation qui ne trouve rien écrase un état « prêt » ;
  - `apps/web/src/features/admin/tasks/replay3dJobsLogic.ts:29` : compteur « Prêts » borné à 20,
    « Échecs » à 50 ;
  - `replay3dJobsLogic.ts:44` : bibliothèques additionnées aux cartes face au plafond des cartes ;
  - `jobs.go:124` : « attend le film » affiché après l'heure de la tentative ; carte et mode bruts.
- Risque annexe : retirer ce worktree rend ces deux commits inatteignables.

### 2. La garde de format ne joue qu'à l'ouverture — P1, vérifié (code), déduit (effet)

- Où : `service/replay3d/service.go:241` (retour immédiat quand l'hôte est déjà ouvert sur le dossier
  choisi) ; `folder.go:152` n'est appelé qu'ensuite.
- Condition : l'application installée (format ancien) est déjà ouverte sur le dossier commun ; le
  serveur `make desktop-dev` (format plus récent) démarre, passe la garde et porte le tampon. C'est
  l'ordre de lancement le plus courant.
- Conséquence : le serveur ancien ne relit jamais le tampon et reste sur le dossier commun jusqu'à
  son redémarrage. Chaque serveur lit les cartes de l'autre « périmées » (comparaison par égalité,
  `theater/gate.go` du fork) et les reconstruit sur place à chaque alternance : le risque 3 de la
  conception reste ouvert dans ce sens. Preuve : deux services à formats différents sur un dossier
  temporaire, le plus ancien ouvert d'abord.

### 3. Carte affichée retirable après 15 minutes quand la file ne s'arrête pas — P2, vérifié (code), déduit (durée)

- Où : `service/replay3d/feed.go:93` : la date commune n'est redatée que dans `idle`. La page du
  rejeu ne relit plus l'état une fois prêt (`replay3dQueries.ts:84`).
- Condition : serveur A affiche un rejeu sur la carte K et enchaîne plus de 15 minutes de
  préparations sans repos (file automatique après une session) ; serveur B dépasse son plafond.
- Conséquence : K sort de la fenêtre de protection, B la retire pendant que A l'affiche (invariant
  « ni effacé pendant qu'un serveur l'affiche »). A la reconstruit au rechargement.

### 4. Un serveur seul ne se comporte plus comme avant sur le plafond — P2, vérifié

- Où : `service/replay3d/space.go:126` (chaque carte construite est datée « ouverte maintenant ») et
  `analysis/replay3dcache/eviction.go` (`protected`), appliqués aussi à l'index du serveur seul ;
  `space.go:273` pour « Libérer l'espace ».
- Condition : sans partage, plusieurs cartes construites ou ouvertes en moins de 15 minutes, plafond
  serré.
- Conséquence : aucune n'est retirable, le cache dépasse le plafond jusqu'à la construction suivante
  hors fenêtre (avant : tenu à chaque construction). « Libérer l'espace » sans précision ne retire
  rien pendant ces 15 minutes alors que la garde d'espace refuse la demande.

### 5. Deux serveurs peuvent adopter la même ancienne file — P2, déduit

- Où : `service/replay3d/service.go:257` puis `folder.go:91-100` : présence lue, fichiers copiés,
  hôte ouvert ensuite, sans verrou autour.
- Condition : les deux serveurs ouvrent au même instant un dossier commun qui porte encore
  `levelup-queue.json` à sa racine, dossiers d'état vides tous les deux.
- Conséquence : chacun lit « aucun hôte présent » et copie la file : les deux exécutent les mêmes
  demandes (invariant « aucun serveur n'exécute la file de l'autre »). Fenêtre de quelques
  millisecondes. Preuve : test à deux services avec une présence simulée qui répond faux aux deux.

### 6. Reprise du retrait de l'origine bloquée si la cible a changé — P2, déduit

- Où : `replay3dmove/deplacement.go:156`.
- Condition : arrêt après la pose du réglage, pendant le retrait de l'origine ; le serveur est lancé
  sur la cible et retire ou reconstruit une carte ; puis `--resume`.
- Conséquence : la vérification exige chaque fichier restant de l'origine à la même taille dans la
  cible : `ErrCopieIncomplete` à chaque reprise, l'origine (plusieurs Go) n'est plus retirée par la
  commande. Aucune perte de données.

### 7. L'onglet au repos ne voit pas une préparation qui démarre seule — P2, vérifié

- Où : `apps/web/src/features/_shared/replay3d/desktop.ts:149` (relecture seulement tant que la file
  travaille).
- Condition : onglet ouvert, file vide ; une préparation automatique entre en file après une
  synchronisation.
- Conséquence : l'onglet affiche « 0 en file, 0 en cours » pendant la construction, jusqu'au retour
  du focus sur la fenêtre ou à un geste.

## Conditions vérifiées qui tiennent : 11

1. Serveur hébergé sans la scène : `go list -deps ./cmd/server` sans étiquette, 0 paquet du fork
   (41 avec l'étiquette). Commande rejouée.
2. Purge des verrous : `os.OpenFile` de Go 1.26.11 sous Windows n'ouvre pas en partage de
   suppression (`syscall_windows.go:395`), un fichier de verrou ouvert ailleurs ne se supprime pas.
3. Présence : la course création, verrou, suppression est couverte (contrôle `Stat` et nouveaux
   essais) ; un hôte tué rend son verrou.
4. Verrou de construction : exclusion dans le processus et entre processus, pas d'interblocage
   (clé du travail puis dépôt de textures ; retraits sans attente).
5. Fork : recontrôle « déjà prêt » une fois la clé prise ; retraits rendus `ErrBuilding` si une clé
   est tenue ; temporaires de réalignement uniques.
6. File et index : lus et écrits sous le dossier d'état seulement ; `move` ne les copie pas.
7. Tampon de format : écrit sous verrou, atomique, jamais descendu ; illisible vaut absent.
8. `move` : marqueur avant la première écriture, copie puis renommage, réglage après vérification,
   second contrôle de présence, origine ne perdant que les fichiers inventoriés.
9. Arrêt après la pose du réglage : repris par `--resume` (hors constat 6).
10. Boucle d'éviction : chaque tour retire ou écarte une carte, elle s'arrête ; refus comptés.
11. Dates d'ouverture communes : un fichier par carte, aucun document partagé, lecture tolérante à
    une suppression concurrente.

Non couvert : aucun test exécuté ; routes des tâches lues au niveau du handler seulement (la garde
de capacité au point de montage n'a pas été rouverte) ; constat connu du fork
(`serve_startup.go:198-212`) non remonté.
