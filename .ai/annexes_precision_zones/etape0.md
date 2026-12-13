# Étape 0 — instruction sur pièces du plan « zones touchées »

Date : 2026-12-13. Worktree `LevelUp-wt-zones`, branche `feat/precision-zones` (tête `8291b7778d`, tirée de
`release/v8.3.0`). Plan : `.ai/PLAN_PRECISION_ZONES_2026-12-13.md`.

Chaque constat est marqué **vérifié** (fichier relu, commande rejouée, mesure faite) ou **déduit** (raisonné, avec ce
qui le vérifierait). Aucun code applicatif n'a été écrit. Aucune base n'a été ouverte en écriture. Aucun rejeu du parc
n'a été régénéré.

## 1. Ce que publie le décodeur

- **Version (vérifié)** : `apps/go-api/go.mod:14` exige `github.com/JGtm/halo-infinite-film-decoder v1.12.2`. Dans ce
  module, `replay/document_schema.go:24` dit `SchemaVersion = 157`, pas 156. Le schéma 156 est celui de la v1.12.0 (les
  zones) ; le 157 (v1.12.1) corrige quatre valeurs sans champ neuf (`replay/document_chronicle.go`, entrées v156 et
  v157). Les zones existent donc à partir du schéma 156.
- **Zone par touche (vérifié, chronique v156 et `grammar-2026-12-12` de `internal/grammar/rev_chronique.go:461`)** :
  `damage[].zone`, `hits[].zone`, sept noms (`head`, `chest`, `pelvis`, `leftArm`, `rightArm`, `leftLeg`, `rightLeg`),
  valeurs du film 3, 2, 1, 5, 9, 7, 11. La zone 0 et toute autre valeur ne sont pas publiées. `bone` : nom de l'os,
  hors périmètre de LevelUp (backlog, puce « Morphologie »).
- **Zones par arme (vérifié, `replay/bilan_tirs.go:84-89`)** : `WeaponStat.Zones map[string]float64` (clé JSON
  `zones`, absente si vide) et `ZoneUnknown float64` (clé `zoneUnknown`, absente si nulle). Chaque touche comptée dans
  `hits` ajoute son poids à la zone de son message, mêmes règles, poids et arrondi que `hits`. Invariant écrit par le
  décodeur : somme de `zones` + `zoneUnknown` = `hits`, au centième de chaque terme. Les touches des projectiles créés
  (Crémateur) vont dans `zoneUnknown`.
- **Conséquence (déduit)** : les zones du bilan ont le même dénominateur que la précision (les touches du bilan). Les
  compter dans `hits[]` referait l'erreur relevée par l'étape 0 du plan précédent (« les deux comptes de touches ne sont
  pas le même compte »). La projection doit lire `shotStats[].weapons[].zones`, pas `hits[].zone`.
- **Façade (déduit)** : `sync/replayartifacts/weaponaccuracy.go` lit déjà `replay.WeaponStat` ; lire deux champs de
  plus du même type ne devrait pas ajouter d'identifiant au compte de `archlint/film_facade_surface_test.go`. À
  vérifier par ce test au gate de B1.

## 2. Où sont les rejeux à zones sur le poste

- **Le parc n'est pas dans `data/cache/replays` (vérifié)** : `app_settings.json` du clone principal porte
  `replay_artifacts_dir = D:\LevelUp\rejeux` et `film_archive_dir = D:\LevelUp\films`. Le dossier partagé range par
  empreinte : `couches-e74c24efa2a3` (schéma 130), `couches-629f91be4244` (schéma 154, 1 463 rejeux et 1 463 en-têtes
  `.meta`), `couches-90fa8e5b8fb5` (schéma 156, **10 rejeux**, écrits le 2026-12-13 entre 10 h 50 et 10 h 52).
- **Dix rejeux portent déjà des zones (vérifié)** : les dix de `couches-90fa8e5b8fb5`. La base partagée du clone
  principal les connaît : `match_weapon_accuracy_latest` a 373 lignes au `doc_schema` 156 (10 matchs) et 83 896 au
  schéma 154 (1 447 matchs), toutes à la révision `2026-12-12.1` (CLI duckdb 1.5.6, `-readonly`, aucun serveur de dev
  ne tournait ; le serveur du bureau tourne sur ses propres données). Table brute : 425 272 lignes.
- **Le binaire courant lit ce dossier-là (déduit)** : l'empreinte ignore la famille « publication »
  (`internal/replayshare/fingerprint.go:33`) et la v1.12.2 ne change ni `grammar.Rev` ni les révisions de faits
  (chronique v157). L'empreinte du binaire au schéma 157 serait donc encore `couches-90fa8e5b8fb5`. À vérifier :
  `replayshare.Fingerprint()` imprimé par un test jetable, ou le journal de démarrage du serveur.
- **Conséquence (déduit)** : sur ce poste, le serveur de la release ne voit que 10 rejeux ; les 1 447 autres matchs
  sont « sans artefact » jusqu'à la régénération du parc à la publication de la 8.3.0 (règle 19).

## 3. Mesure de couverture des zones

Scripts jetables (Node, hors dépôt) dans le scratchpad de la session ; lecture seule des rejeux.

### 3.1 Les dix rejeux récents au schéma 156 (`couches-90fa8e5b8fb5`)

Touches de `hits[]` dont l'auteur est un joueur humain (**vérifié**) :

| Mesure | Valeur |
|---|---|
| Touches | 9 615 |
| Touches avec zone | 8 792 (91,4 %) |
| Catégorie `Headshot` | 245 |
| `Headshot` en zone `head` | 245 sur 245 |
| `Headshot` dans une autre zone, ou sans zone | 0 |
| Zone `head` | 2 038 |
| Zone `head` sans catégorie `Headshot` | 1 793 |
| `HeadshotMultiplier` | 33, toutes en zone `head` |

La zone tête vaut **8,3 fois** la catégorie `Headshot` (2 038 contre 245). La catégorie ne marque que la touche qui
tue ; la zone marque aussi la tête sur bouclier actif.

Bilan par arme (`shotStats[].weapons[]`, joueurs humains suffisants, **vérifié**) : 259 lignes, 20 383 tirs,
8 333,8 touches.

- Invariant somme des zones + `zoneUnknown` = `hits` : tenu sur les 259 lignes, écart maximal 0,000.
- Touches sans zone : 9,0 % du total. Par match : 5,0 % à 10,3 %, sauf un match à 37,0 % (`89377a9f`, beaucoup d'armes
  à projectiles).
- Lignes dont les touches dépassent les tirs : 6 sur 259, excès cumulé 23 touches (0,28 % des touches).
- 18 joueurs insuffisants écartés (la lecture ne sert pas, comme aujourd'hui).
- Tête par la catégorie (règle actuelle, bornée par les touches) : 210. Tête par la zone : 1 788,7. Rapport **8,5**.

| Arme | Tirs | Touches | Sans zone | Tête | Torse | Bassin | Bras g. | Bras d. | Jambe g. | Jambe d. | Têtes `Headshot` |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| MA40 AR | 7 851 | 3 249,8 | 6,8 % | 15,4 % | 21,5 % | 8,4 % | 17,0 % | 6,1 % | 13,3 % | 11,4 % | 0 |
| BR75 | 4 824 | 2 067,2 | 6,9 % | 34,0 % | 21,3 % | 5,8 % | 14,7 % | 3,3 % | 7,4 % | 6,5 % | 87 |
| MK50 Sidekick | 3 309 | 1 449,0 | 8,8 % | 19,2 % | 27,5 % | 6,7 % | 17,7 % | 6,6 % | 7,5 % | 6,1 % | 69 |
| `0xA0955E9E42C9679F` (sans libellé) | 1 510 | 449,2 | 7,0 % | 23,1 % | 24,2 % | 9,0 % | 14,1 % | 5,8 % | 9,3 % | 7,6 % | 0 |
| Needler | 697 | 293,0 | 4,4 % | 8,9 % | 28,3 % | 4,8 % | 18,1 % | 5,5 % | 12,6 % | 17,4 % | 0 |
| Bandit EVO (deux identifiants) | 423 | 229,0 | 6,6 % | 33,2 % | 20,1 % | 9,2 % | 12,2 % | 7,0 % | 6,1 % | 5,7 % | 17 |
| Déchiqueteur | 156 | 86,7 | 13,5 % | 20,8 % | 23,1 % | 10,4 % | 8,1 % | 5,8 % | 10,4 % | 8,1 % | 5 |
| Carabine Vestige | 147 | 71,0 | 9,9 % | 26,8 % | 28,2 % | 4,2 % | 23,9 % | 1,4 % | 5,6 % | 0 % | 5 |
| S7 Sniper | 164 | 68,0 | 5,9 % | 32,4 % | 29,4 % | 4,4 % | 20,6 % | 1,5 % | 4,4 % | 1,5 % | 20 |
| Calcineur | 222 | 59,0 | 5,1 % | 6,8 % | 25,4 % | 5,1 % | 13,6 % | 10,2 % | 13,6 % | 20,3 % | 0 |
| Crémateur | 119 | 58,2 | 100 % | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| Ravageur | 58 | 44,0 | 90,9 % | 0 | 0 | 0 | 2,3 % | 0 | 4,5 % | 2,3 % | 0 |
| Fusil électrique | 93 | 43,0 | 9,3 % | 39,5 % | 27,9 % | 2,3 % | 11,6 % | 7,0 % | 0 | 2,3 % | 4 |
| M41 SPNKr | 39 | 30,0 | 100 % | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| Hydra | 38 | 16,9 | 94,7 % | 5,3 % | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| Disrupteur | 43 | 17,0 | 47,1 % | 11,8 % | 11,8 % | 11,8 % | 0 | 0 | 0 | 17,6 % | 0 |
| **Total (26 armes)** | 20 383 | 8 333,8 | 9,0 % | 21,5 % | 22,6 % | 7,1 % | 15,8 % | 5,3 % | 9,8 % | 8,8 % | 210 |

Armes à moins de 25 touches non reprises ici (Avenger, Pistolet à plasma, Fusil traqueur, Commando, Mutilateur,
Empaleur, Carabine à impulsion, Bulldog, `0x841AC5E542C9679F`) ; elles sont dans le total.

Ce que la mesure dit (**vérifié sur ces dix matchs, déduit pour le parc**) :

1. Les armes de la liste figée `[weapons_without_head]` ne sont pas à zéro en zone tête : Needler 8,9 %, Calcineur
   6,8 %, Disrupteur 11,8 %. La maquette supposait 0 (son point « À trancher » n° 4 le disait).
2. Les armes à projectiles explosifs n'ont presque aucune zone : Crémateur et M41 100 % sans zone, Hydra 95 %, Ravageur
   91 %. Les données les rangent seules dans « sans zone ».
3. Le MA40 passe de 0,06 % de têtes (catégorie) à 15,4 % (zone) ; le BR75 de 4,6 % à 34,0 %. Les deux sources ne
   peuvent pas être additionnées dans un même total.
4. Le bras gauche de la cible reçoit environ trois fois plus de touches que le droit (15,8 % contre 5,3 %). Non
   expliqué ; à ne pas « corriger » côté LevelUp.

### 3.2 Quatre films anciens décodés un par un (schéma 157)

Outil existant : `cmd/replay-build`, lancé depuis `apps/go-api` du worktree avec
`LEVELUP_REPO_ROOT=<worktree> CGO_ENABLED=0 go run ./cmd/replay-build --map "<carte>" <matchId> D:/LevelUp/films/film_chunks/<8 premiers caractères>`.
Sans `app_settings.json` dans le worktree, la sortie va dans `data/cache/replays/halo_infinite/` **du worktree**
(ignoré par git), jamais dans le parc. Les films sont lus sur `D:\LevelUp\films`, sans écriture. Un film à la fois
(**vérifié**) : 4,5 s à 40 s par film, pic mémoire 0,53 à 0,73 Gio. Les quatre sorties ont été déplacées dans le
scratchpad, puis `data/cache/replays`, `data/cache/film_facts` et `data/cache/film_decode.lock` du worktree supprimés ;
`git status` propre. Carte et date tirées de `match_registry` (lecture seule).

| Match | Date | Carte | Touches humaines dans `hits[]` | Avec zone | Lecture |
|---|---|---|---:|---:|---|
| `58e6f72a` | 2023-12-29 | Deadlock | 0 | — | aucune touche lue |
| `60ae07c4` | 2024-10-14 | Live Fire - Ranked | 0 | — | aucune touche lue |
| `b1b62f38` | 2024-11-12 | Command | 451 | 83,1 % | joueurs insuffisants, aucune ligne servie |
| `b429a7d3` | 2025-01-07 | Insolence | 545 | 56,3 % | 5 lignes d'armes suffisantes, 12,3 % sans zone |

Sur les deux films qui ont des touches : 9 `Headshot`, toutes en zone `head` ; 154 touches en zone `head`.

Ce que la mesure dit :

- **Vérifié sur deux films, déduit pour le parc** : un film ancien qui porte des catégories porte aussi des zones
  (même message `damage_aftermath`). Les matchs dont les têtes sont connues aujourd'hui (tous à partir de 2025-01,
  2 sur 4 en 2024-11, annexe du plan précédent) auront donc des zones après la régénération. Vérification complète :
  après la régénération de la 8.3.0, requête « matchs à têtes connues avant, zones inconnues après » = 0 ligne
  (contrôle écrit en clôture du plan).
- **Vérifié** : les films d'avant novembre 2024 n'ont aucune touche lue ; ils restent « zones inconnues », comme ils
  étaient « têtes inconnues ».

## 4. Code actuel de la précision par arme (Go)

Tous **vérifiés** par lecture dans le worktree.

- Projection : `internal/sync/replayartifacts/weaponaccuracy.go` (277 lignes). `ProjeterPrecision` lit
  `DocumentPrecision{SchemaVersion, Hits, ShotStats}` ; `compterTetes` compte les `Headshot` de `hits[]` ;
  `attribuerTetes` borne par les touches du bilan et par les tirs ; `armesDuBilan` somme deux entrées de même arme.
  La capacité `film.weapon_head_hits` (`games.CapFilmWeaponHeadHits`) décide si les têtes s'écrivent.
- `killscope.IsHeadshotCategory` garde d'autres lecteurs (`match_view_repo_extras.go:60`) : il ne se retire pas.
- Révision : `internal/analysis/weaponprecision/revision.go`, `ProjectionRev = "2026-12-12.1"`, clé `sync_meta`
  `weapon_accuracy_revision`.
- Table : `match_weapon_accuracy` (14 colonnes, dont `head_hits INTEGER` et `projection_rev VARCHAR` nullables), vue
  `match_weapon_accuracy_latest` en `SELECT *` recréée après chaque `ALTER`
  (`internal/migration/steps_shared_weapon_accuracy_head_hits.go`). Ordre : `internal/migration/order.go:366-369`.
  L'ajout de colonne sur cette table passe sous DuckDB 1.5.6 (variante A du plan précédent, vérifiée alors). DuckDB
  1.5.6 refuse `DROP COLUMN` sur une table à index (journal du 2026-12-13, « Éliminations parfaites ») : une colonne
  retirée de la lecture reste en base.
- Compaction : `internal/migration/compaction_registry.go:116` (`dernierePasse("match_weapon_accuracy", "decode_pass")`).
- Rattrapage : `internal/sync/weaponprecision/backfill.go` et `store.go`. Un match dont la dernière passe porte la
  révision courante est sauté ; la révision du `sync_meta` se range après une passe complète sans échec ni artefact
  illisible ; un artefact absent ne la retient pas. Lecture réduite : `replayartifacts.LireDocumentPrecision`
  (`document.go:89`).
- La génération d'un rejeu projette déjà sa précision : `replayartifacts.Deriver` (`derivations.go:123`, appel de
  `persisterPrecisionParArme` ligne 168), aussi pour la file de génération
  (`api/wire/registry_build_queue_derivations.go:60`). Preuve sur le poste : les dix rejeux au schéma 156 ont leur
  passe en base. **Conséquence (déduit)** : la régénération du parc écrit seule les zones de chaque match ; le
  rattrapage au démarrage ne sert qu'aux rejeux déjà rangés au bon schéma.
- Calcul pur : `internal/analysis/weaponprecision/` (`input.go`, `block.go`, `series.go`, `trends.go`). Le plafond
  des touches aux tirs est dans `addRow` (`input.go:113`) ; les têtes y sont bornées par les touches plafonnées.
  `headKnown` par match, `Headless` (liste des armes sans tête), `HeadsAvailable` (capacité du titre).
- Domaine : `internal/domain/weapon_precision.go` (167 lignes) : `PrecisionLine`, `PrecisionHead` (quatre états),
  `PrecisionBlock`, `PrecisionSeries*`, `TrendsWeapon*`.
- Port et dépôt : `internal/port/weapon_accuracy.go` (`WeaponAccuracyMatchRow`, `WeaponHeadPolicy`),
  `internal/platform/duckdb/weapon_accuracy_bymatch_repo.go` (291 lignes ; `foldMatchWeaponRows` réunit les
  identifiants d'une même arme).
- Chargement unique : `internal/service/weaponprecisionload/` (garde-rail
  `archlint/weapon_precision_chargement_unique_test.go`).
- Liste figée des armes sans tête : `config/titles/halo_infinite/mappings/weapon_names.toml:119`
  (`[weapons_without_head]`), chargée par `internal/games/mappings/loader_weapon_names.go`, injectée par
  `internal/api/wire/registry_weapon_heads.go`. Dix-neuf fichiers Go citent la liste ou son état (`Headless`,
  `PrecisionHeadNone`, `WeaponHeadPolicy`).
- Compte des fichiers touchés par un retrait (grep, **vérifié**) : `HeadHits|head_hits` 33 fichiers Go et 16 web ;
  `weapon_head_hits` et ses constantes 15 fichiers Go et 2 web ; `no_head|noHead` 2 fichiers Go et 17 web.

## 5. Code actuel du bloc (web)

Tous **vérifiés** par lecture.

- `apps/web/src/components/precision/` : `PrecisionBlock.tsx` (129 lignes), `PrecisionRow.tsx` (135),
  `precisionBlock.logic.ts` (314), `PrecisionSortControl.tsx`, textes `i18n/fr.ts` et `i18n/en.ts`. La barre est une
  suite de segments `{kind, widthPct}` colorés par `PRECISION_SEGMENT_TOKEN` ; l'infobulle porte sur la ligne entière.
- Pages : `features/match-view/MatchPrecisionCard.tsx`, `features/session-detail/SessionPrecisionCard.tsx` et
  `precisionCompare.logic.ts`, `features/synthesis/SynthesisPrecisionCard.tsx`, `features/squad/SquadPrecisionBlock.tsx`,
  `features/timeseries/` (carte et `queries.ts`, paramètre `precision_weapon`),
  `features/tendances/TendancesWeaponPrecision.tsx`.
- Jetons : `precision-head`, `precision-body`, `precision-unknown`, une valeur par palette dans
  `lib/accessibility/palettes/{default,okabe-ito,cividis,tol-bright}.ts` ; garde `precisionTokens.test.ts`. Les valeurs
  sont celles de la maquette des zones (`PAL` : tête, corps, inconnu).
- **Aucun jeton ne dépend du thème** (skill `color-tokens`, « Jetons dépendants du thème : aucun »). La rampe de la
  silhouette de la maquette a cinq paliers **par thème** (elle fonce en clair, s'éclaircit en sombre) : il faut un
  mécanisme. Précédent : `lib/accessibility/reliefRamp.ts` calcule une rampe depuis un jeton, gardée par
  `mapReliefTokens.test.ts`.
- Clés de requête : `lib/query/keys.ts:456` (`timeseriesPrecision`, avec l'arme) et `:463` (`trends`, sans arme).
- Capacités web : `lib/capabilities/capabilities.ts:30` (`weapon_accuracy`) et `:55` (`weapon_head_hits`).

## 6. La maquette validée (`.ai/annexes_precision_affichage/maquette_zones/index.html`, 616 lignes)

Lue en entier (**vérifié**). Ce qu'elle fixe :

- Sept zones (`head`, `torso`, `pelvis`, `armL`, `armR`, `legL`, `legR`) et « sans zone ». Gauche et droite sont celles
  de la cible ; la vue est de face.
- Carte « Zones touchées » : silhouette (sept tracés `SHAPE`, visière non cliquable), cinq paliers fixes de teinte
  (moins de 10 %, 10 à 20, 20 à 30, 30 à 40, 40 % et plus), une rampe par palette et par thème (`PAL.light`,
  `PAL.dark`), libellés à filets pour la tête, les bras et les jambes, libellés posés sur le torse et le bassin (noir
  ou blanc selon le palier), ligne « Sans zone 7 % (263) », légende « Part des touches », zone épinglée au clic avec
  son détail sous la figure, liste « Arme ». Cadre de taille fixe (476 px au plus, rapport 500/402). Variante compacte
  (170 px, rapport 308/402) : pas de libellés sur la figure, liste des sept zones dessous, pas de légende ni de liste
  « Arme ».
- Zones inconnues : silhouette au fond de carte, contour gris en pointillé, valeurs « — », message « Zones inconnues
  pour ces matchs : film sans zone », pas de légende.
- Sections 1 et 2 (Synthèse et match) : le bloc Précision y est dessiné avec la barre tête / corps ; ses lignes sont
  cliquables et choisissent l'arme de la silhouette (fond teinté sur la ligne choisie). La section 3 dessine la barre
  décomposée « sans silhouette ».
- Barre décomposée : tête (jeton de tête), torse (palier 4), bassin (palier 2), bras gauche (palier 0), bras droit
  (palier 0 hachuré à 45 % de fond), jambe gauche (palier 3), jambe droite (palier 3 hachuré), sans zone (jeton
  inconnu), manqué (piste). Barre de 16 px, trait de 2 px de la couleur de la carte entre deux segments. Infobulle par
  segment.
- Tendances : grille « Zones touchées », huit lignes (sept zones et « Sans zone »), mêmes colonnes que « Précision par
  arme », liste « Arme », clic sur une ligne de la première carte.
- Halo 5 : pas de carte « Zones touchées », le bloc prend toute la largeur. La phrase d'explication est hors de la
  zone de démonstration (`<p class="note" id="h5note">` avant `.demo`) : c'est un commentaire de la maquette.
- Ses cinq points « À trancher » (`dec1` à `dec5`) : rampe unique par palette tête comprise ; « Toutes armes » de la
  silhouette compte les armes sans tête, pas le bloc ; cinq paliers fixes ; Needler supposé à 0 % en tête ; couleur des
  Tendances = écart à la moyenne de la ligne.

**Deux écarts entre la maquette et les données ou les décisions** (traités dans le plan, questions Q1 et Q3) :

1. La maquette suppose la tête à 0 % pour une arme sans tête. Mesuré : 8,9 % au Needler.
2. La décision du journal (2026-12-12) dit « barres décomposées par zone sur toutes les pages du bloc » ; la maquette
   dessine la barre simple à côté de la silhouette (sections 1 et 2).

## 7. Témoins relevés avant tout changement

- **Vérifié** : sha256 de `apps/go-api/api/openapi.yaml` = `f1f3de12f00f400575679b585ba936b10ec1d1e2ac6d48e320357ee1e904568c`.
- **Vérifié** : sha256 de `apps/web/src/lib/api/generated.ts` = `1282c316e084228dee006053bde26fb217cfe9df30177b078e40908545d5b310`.
- **Vérifié** : base partagée du poste, vue `_latest` : 84 269 lignes, 1 457 matchs, une seule révision
  `2026-12-12.1`, 83 213 lignes à têtes connues.
- Blocs gardés tels quels par le plan précédent (D-4) : la liste et ses tests sont dans l'annexe précédente, point 0.8.

## 8. Commandes rejouables

```bash
# module du décodeur
cd apps/go-api && go list -m -f '{{.Dir}}' github.com/JGtm/halo-infinite-film-decoder

# état de la table (lecture seule, serveur de dev arrêté)
duckdb -readonly data/titles/halo_infinite/warehouse/shared_matches_v2.duckdb \
  -c "SELECT doc_schema, projection_rev, count(*), count(DISTINCT match_id), count(head_hits) FROM match_weapon_accuracy_latest GROUP BY ALL"

# un film vers le worktree, un seul à la fois (jamais en boucle parallèle)
cd apps/go-api && LEVELUP_REPO_ROOT=<worktree> CGO_ENABLED=0 \
  go run ./cmd/replay-build --map "Insolence" b429a7d3-5ba5-4342-8206-c3a9d862cf6f D:/LevelUp/films/film_chunks/b429a7d3
```

## En bref

- Le décodeur exigé (v1.12.2) est au schéma 157 ; les zones existent depuis le 156. Dix rejeux du poste en portent
  déjà, dans `D:\LevelUp\rejeux\halo_infinite\couches-90fa8e5b8fb5`.
- Mesure sur ces dix matchs : 91 % des touches ont une zone ; la zone tête vaut 8,5 fois la catégorie `Headshot` ;
  toutes les `Headshot` sont en zone tête ; l'invariant du décodeur tient ; 6 lignes sur 259 dépassent leurs tirs.
- Les armes « sans tête » ont une part de tête mesurée (Needler 8,9 %) ; les armes explosives sont presque à 100 %
  « sans zone ».
- Un film ancien qui a des catégories a aussi des zones (deux films) ; avant novembre 2024, aucune touche lue.
