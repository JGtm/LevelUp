# Étape 0 — instruction sur pièces du plan « affichage de la précision »

Date : 2026-12-11. Base lue : worktree `LevelUp-wt-prec`, branche `feat/precision-affichage`, commit `43a98fabf4`.
Données lues (lecture seule) : bases du clone principal, rejeux de `D:\LevelUp\rejeux\halo_infinite\couches-629f91be4244`
(réglage `replay_artifacts_dir` d'`app_settings.json`, ligne 51). Décodeur exigé : v1.11.2. DuckDB embarquée : v1.5.6.

Chaque point porte « vérifié » (fichier relu, requête ou test rejoué) ou « déduit » (raisonné, avec ce qui le vérifierait).

**À lire d'abord : le point 0.2 contredit la décision D-2.** La catégorie `Headshot` d'une touche ne marque presque que la
touche qui tue à la tête, pas chaque balle reçue à la tête. La part affichée serait de 4 à 5 % pour le BR75, pas 29 %.
Voir « Écarts avec le plan », E-1.

## 0.1 Ajout de colonne sur `match_weapon_accuracy` — variante A retenue (vérifié)

L'ajout de colonne passe. Test Go jetable dans le paquet `internal/migration`, supprimé ensuite, sur DuckDB v1.5.6, en
mémoire puis sur fichier avec `CHECKPOINT`, fermeture et réouverture :

1. Table, séquence, index et vue créés par `applyMatchWeaponAccuracy` (le DDL exact de `shared_match_weapon_accuracy_v1`).
   La table porte une clé primaire sur `id` et l'index `idx_match_weapon_accuracy_match` (non unique).
2. 20 000 lignes insérées.
3. `addColumnIfMissing(db, "match_weapon_accuracy", "head_hits", "INTEGER")` : aucune erreur. Rejoué : sans effet.
4. `CREATE OR REPLACE VIEW` par `MatchWeaponAccuracyLatestViewSQL` : aucune erreur.
5. 500 INSERT avec `head_hits` (250 valeurs, 250 NULL) dans une transaction : aucune erreur.
6. Lecture par la vue : 500 lignes de la dernière passe, 250 NULL, somme 6 500. Accès par l'index : 41 lignes, attendu 41.

La recette du précédent `steps_shared_h5_weapon_kill_kind.go` s'applique telle quelle. Sur 1.5.6, la vue `SELECT *` voyait
déjà la colonne avant sa recréation ; la recréation reste à faire, le précédent la justifie.
À ne pas oublier dans B1 : `ops/seed_demo_shared_tables.go` et l'instantané de schéma citent la table.

## 0.2 Forme des identifiants, têtes contre touches, indicateur de catégorie

Mesure sur les 1 463 artefacts du parc, lus un par un (pas seulement 20), par un test Go jetable supprimé ensuite.

- **Forme des identifiants (vérifié)** : `hits[].w` et `shotStats[].weapons[].w` ont la même forme `0x` + 16 chiffres
  hexadécimaux majuscules. Aucune exception sur 1 468 653 touches d'auteur humain. `identifiantDArme`
  (`sync/replayartifacts/weaponaccuracy.go:117`) lit les deux. 37 516 touches (2,6 %) n'ont pas d'arme.
- **Têtes contre touches du bilan (vérifié)** : sur 67 903 paires (joueur, arme), 16 ont plus de têtes que de touches au
  bilan (excès cumulé 16,1 touches) et 23 ont des têtes sans ligne de bilan. Le bornage prévu suffit. Les 23 paires sans
  ligne de bilan n'ont pas de ligne où écrire : elles se perdent, c'est négligeable.
- **Les deux comptes de touches ne sont pas le même compte (vérifié)** : `hits[]` compte une touche par auteur, victime et
  trame ; le bilan compte au centième avec des coefficients. Le nombre de `hits[]` dépasse le bilan pour 5 320 paires.
  La part des têtes doit donc diviser par les touches du bilan (celles de la précision), pas par le nombre de `hits[]`.
- **Indicateur de lecture des catégories (vérifié)** : il n'y en a pas. `replay.Hit.Category` est « absent quand il vaut
  `None`, est hors de l'enum ou n'a pas été lu » (`replay/document_hits.go:89` du décodeur). `coverage.hits` n'a aucun
  compteur de catégories. La règle D-10 reste. Sur le parc : 20 documents sans aucune touche, 1 document avec des touches
  et aucune catégorie, 6 sans bilan par arme.
- **Le build du jeu n'est rangé nulle part (vérifié)** : ni dans le document, ni dans son en-tête `.meta`, ni dans le
  manifeste du film, ni dans une colonne de la base partagée (aucune colonne `%build%`).
- **Ce que `Headshot` mesure (vérifié sur 40 documents)** : 832 touches `Headshot` ; 800 (96 %) sont suivies de la mort de
  la victime par le même auteur dans les 16 images ; 32 ne le sont pas. Les mêmes documents portent 868 éliminations
  marquées « tête ». Sur le parc entier, les touches `Headshot` par arme égalent presque les frags à la tête de la mesure
  de concordance : BR75 14 848 contre 14 702 ; Sidekick 8 938 contre 8 798 ; S7 3 592 contre 3 433 ; MA40 328 contre 366.
  La catégorie marque donc la touche qui tue à la tête, presque jamais une balle à la tête sur un joueur qui survit.
- **Part des têtes par arme sur le parc (vérifié)**, têtes / touches du bilan :

| Arme | Tirs | Touches (bilan) | Têtes | Part |
|---|---|---|---|---|
| MA40 AR | 1 261 078 | 498 030 | 328 | 0,07 % |
| BR75 | 852 081 | 334 605 | 14 848 | 4,44 % |
| MK50 Sidekick | 426 297 | 174 310 | 8 938 | 5,13 % |
| Bandit EVO (deux identifiants) | 141 201 | 36 501 | 2 211 | 6,06 % |
| VK78 Commando | 79 843 | 23 722 | 821 | 3,46 % |
| S7 Sniper | 50 520 | 18 844 | 3 592 | 19,06 % |
| Fusil électrique (deux identifiants) | 48 717 | 17 318 | 512 | 2,96 % |
| Carabine Vestige | 28 939 | 13 409 | 690 | 5,15 % |
| Déchiqueteur | 30 857 | 12 538 | 386 | 3,08 % |
| Fusil traqueur | 27 066 | 10 127 | 280 | 2,76 % |
| Empaleur | 11 029 | 4 397 | 120 | 2,73 % |
| Disrupteur | 49 420 | 30 852 | 7 | 0,02 % |
| Pistolet à plasma | 46 007 | 15 720 | 1 | 0,01 % |
| Needler, Bulldog, M41, Ravageur, Hydra, Mutilateur, Calcineur, Crémateur, SPNKr à combustible, Carabine à impulsion, MA5K Avenger, `0xA0955E9E42C9679F` (sans libellé dans le document, 524 094 tirs) | | | 0 | 0 % |

  Avec le seuil D-11 (0,5 %), le MA40 sort « sans tête ». Le gate de B1 exige l'inverse.

## 0.3 Surface de la façade du décodeur — aucun plafond à monter (vérifié)

`sync/replayartifacts` importe `replay` directement, pas `decfilm` : `plafondSurfaceFacade` (182) n'est pas touché.
Le plafond compagnon (`plafondSurfaceReplay = 344`, `archlint/film_facade_surface_test.go:497`) compte les identifiants
`replay.X` distincts. `replay.Hit` est déjà cité (`sync/replayartifacts/roles_test.go`, `service/replayview/convert_hits.go`,
`domain/replaydoc/hits.go`, deux tests de `service/highlights`). Lire `doc.Hits`, `h.Category`, `h.Shooter`, `h.Weapon`
n'ajoute aucun identifiant. Un test qui construit `replay.Hit{...}` non plus.

## 0.4 Compteur du jeu — présent sur les deux titres (vérifié)

- Colonnes `shots_fired` et `shots_hit` de `match_participants` ; champs canoniques `FieldShotsFired`, `FieldShotsHit`
  (`games/canonical/fields.go:34`) ; `canonical.PlayerMatchRow.Self.ShotsFired` / `ShotsHit` (`canonical/match.go:124`).
- Infinite : 29 149 lignes, 153 sans compteur, 1 266 à zéro tir. Sur les 9 227 paires (match, joueur) au film suffisant, le
  compteur et le film concordent : 3 000 381 tirs contre 3 004 682 ; 1 156 191 touches contre 1 148 835.
- **Halo 5 a le compteur** : 21 277 lignes sur 24 208 portent `shots_fired` et `shots_hit`. Il égale la somme des armes
  pour 20 477 paires sur 23 427. La colonne `accuracy` de Halo 5 est vide (0 ligne) : la précision se calcule sur les
  deux compteurs. La prémisse de D-12 (« à défaut de compteur (Halo 5) ») est fausse.
- Les lignes des services ne portent pas toutes le compteur : `legacymatch.StatsMatchRow` (Sessions, Séries) a `ShotsHit`
  sans `ShotsFired` ; `domain.SquadMatchRow` (Escouade) n'a que `Accuracy` en 0..100.

## 0.5 Endpoints, lecteurs, taille de `precision_series`

- **Match (vérifié)** : `GET /matches/{match_id}` (`api/handlers/match_view.go:165`), réponse `domain.MatchView`. L'onglet
  Arsenal (`features/match-view/MatchViewTabArsenal.tsx`) lit `combat_tab` (`frag_distribution`, `weapon_tools`,
  `kill_distance_by_weapon`) et `emprise`. Le bloc va dans `MatchCombatTab`. `NewMatchViewService`
  (`api/wire/registry_pages.go:93`) n'a pas le dépôt de précision : câblage à ajouter.
- **Sessions (vérifié)** : `SessionCompareEntry.WeaponAccuracy` (`domain/session_compare.go:100`). Lecteurs web :
  `session-detail/_sections.ts` (clé `weapon_accuracy`, deux tables), `sessionEmprise.logic.ts:177,289`,
  `useSessionEmpriseCards.tsx:151`. C'est une carte à part, pas un morceau de la carte des frags.
- **Synthèse (vérifié)** : `domain/synthesis.go:147`, lecteur `SynthesisPage.tsx:796`, capacité web `weapon_accuracy` lue
  ligne 173.
- **Séries (vérifié)** : `domain/timeseries.go:373`, lecteur `TimeseriesPage.summary.tsx:128,292`.
- **Escouade (vérifié)** : `domain/teammates.go:568` (`SquadWeaponAccuracy`), lecteurs `SquadContributionsPage.tsx:141`,
  `SquadFragSection.tsx`. Série `accuracy` : `SquadPerformanceSeriesPoint.Accuracy` (`teammates.go:194`).
- **Tendances (vérifié)** : `NewTrendsService` (`api/wire/registry_trends.go:58`) n'a pas le dépôt de précision. Il lit
  ses données par match dans `trends_service_sources.go` (`readSources`, dégradation par `degrade`).
- Les quatre câblages actuels du dépôt : `registry_pages.go:277` (Sessions), `:349` (Séries),
  `registry_pages_home.go:228` (Escouade), `:414` (Synthèse).
- Les entrées servies aujourd'hui n'ont pas d'identifiant d'arme (`SynthesisWeaponAccuracyEntry` : libellé seul).
  `port.WeaponAccuracyRow.WeaponID` est un `int64`, et le dépôt réunit les identifiants d'une même arme du registre
  (`foldWeaponAccuracyByKey`, Bandit et Fusil électrique en ont deux).
- **Taille de `precision_series` (vérifié par requête, forme de 3.2)** : plus gros profil = JGtm, 1 230 matchs, 944 avec
  film suffisant, 4 405 lignes (match, arme). JSON estimé par `to_json` de DuckDB sur la forme exacte de `PrecisionLine` :
  908 ko pour les lignes d'armes, 384 ko pour les points, **1 262 ko au total**. Le seuil de 300 ko est dépassé quatre
  fois. La réponse est compressée (`chimiddleware.Compress(5)`, `api/server.go:623`) ; le poids compressé n'est pas mesuré.

## 0.6 Les quatre chargements — trois identiques, un différent (vérifié)

- `synthesis_service.go:469`, `timeseries_service.go:432`, `session_page_frag_distribution.go:141` : même garde (dépôt
  nul, gamertag vide, périmètre vide), même filtre (`MatchIDs` + `Gamertag`), même journal (capacité absente en Debug,
  autre erreur en Warn). Prêts pour un helper unique.
- `teammates/teammates_squad_charts_weapons_accuracy.go:47` : filtre `MatchIDs` + `XUIDs`, clés de journal différentes,
  et le paquet `service/teammates` ne peut pas importer son parent `service`. Le helper doit vivre dans un paquet que
  les deux importent, et accepter un gamertag ou des xuids.
- Tendances sera un cinquième appelant, par match.
- Filtres d'aujourd'hui à garder : arme sans libellé écartée, classes sans précision écartées
  (`domain.WeaponClassHasAccuracy` : grenade, mêlée, capacité, véhicule, tourelle), touches plafonnées aux tirs ligne
  par ligne (`LEAST(a.hits, a.shots)`, 2 761 lignes sur 84 269 dépassent), joueurs `sufficient` seulement.

## 0.7 Front : primitives

- **Carte et en-tête (vérifié)** : `components/ui/section-card.tsx` (`SectionCard`, `titleAdornment`, `footer`) et
  `components/ui/title-with-info.tsx` (`titleWithInfo(content, { trailing })`) : titre, (i), contenu à droite. Le garde
  `title-with-info.guard.test.ts` interdit de recopier le motif. `trailing` porte un seul nœud : outils et contexte y
  vont ensemble.
- **Infobulle HTML (vérifié)** : `components/ui/tooltip.tsx` (`Tooltip`, contenu `ReactNode`, survol et focus clavier,
  rendu en portail). Aide (i) : `InfoTooltip`.
- **Liste déroulante (vérifié)** : `components/ui/select.tsx` (`Select`, un `<select>` natif).
- **Icônes de tri (déduit)** : `sortable-th.tsx` n'importe aucune icône ; le bouton « ↓ / ↑ » de la maquette est du
  texte. À vérifier par F1 en lisant `sortable-th.tsx` en entier.
- **Barre (vérifié)** : `role="progressbar"` est interdit hors de `components/ui/progress-bar.tsx`
  (`progress-bar.guard.test.ts`). La barre des tirs se fait en segments sans ce rôle, sur le modèle de
  `components/charts/StackedTrack.tsx`. Fond de piste : classe `bg-muted` (celle de `ProgressBar` et `StackedTrack`).
- **Jetons de couleur (vérifié)** : aucun jeton « tête » ou « corps » n'existe. Les jetons `--ac-*` ont une valeur par
  palette, **la même dans les deux thèmes** (skill `color-tokens`, « Jetons dépendants du thème : aucun »). Cinq
  palettes : `default`, `okabe-ito`, `cividis`, `tol-bright`, `spartan`. Les paires clair / sombre de F1.4 ne se posent
  pas ainsi.
- **`Heatmap2DChart` (vérifié)** : `formatTooltip(point)` existe ; il n'est pas appelé pour une case vide
  (`heatmap2DOption.ts:372`, « Case vide : rien à dire »). Cases vides : `hatched` (hachure et tiret), `hidden`, `blank`
  (ni tiret ni hachure : limite d'ECharts écrite dans le composant). Aucun bord pointillé. `HeatmapAxisTuning` n'a aucun
  réglage de graisse par ligne. La matrice existante (`TendancesMatrix.tsx`) utilise `blank`, `paletteMode="divergent"`,
  `valueRange` ± `Z_LIMIT`, le libellé de case dans `detail.count`.
- **Graphe à deux axes (vérifié)** : `TimeseriesLineChart` n'a qu'un axe. Les graphes à deux axes existants construisent
  leur option eux-mêmes (`features/timeseries/TimeseriesPerMinuteTrend.tsx`, `TimeseriesFormCharts.tsx`). F3 écrit un
  wrapper neuf sous `components/charts/`.

## 0.8 Témoins

- `apps/go-api/api/openapi.yaml` : sha256 `d8dc028a1a85ccafff8895249327a7cbd283447963122efbc2805ae239f3ca07`.
- `apps/web/src/lib/api/generated.ts` : sha256 `0231587167edaf1a534ef483feb7e0388d1c052a098e1f83b425a43d63142a7e`.
- Commit de base : `43a98fabf48294f2e9750164772378d0060b217d`. (vérifié)
- **Fichiers des blocs gardés (D-4), sous `apps/web/src/` (vérifié par recherche de `accuracy`)** :
  tableau des scores `features/match-view/MatchScoreboard.tsx` (+ `.test.tsx`) ; Explorateur
  `features/explorer/ExplorerTargetCareerStats.tsx`, `ExplorerTargetSampleStats.tsx`
  (+ `ExplorerTargetProfileCard.test.tsx`) ; Accueil `features/home/HomePage.tsx`, `HomeHeroKPIGrid.tsx` (+ tests) ;
  Comparer `features/compare/ComparePage.tsx` ; Synthèse `features/synthesis/SynthesisBipolaireChart.tsx` et le record
  dans `SynthesisPage.tsx` (fichier que F2 modifie : le témoin porte sur le bloc, pas sur le fichier) ; distributions
  `features/timeseries/TimeseriesPage.distributions.tsx` ; Tendances `features/tendances/TendancesMatrix.tsx`,
  `tendancesMatrix.logic.ts` (+ test), `tendancesWinLoss.logic.ts`, `tendancesCharts.logic.ts` (+ test),
  `tendancesDumbbell.logic.ts` (+ test). Aussi hors périmètre : `components/ui/match-card.tsx`,
  `features/_shared/SessionBriefing/KpiGrid.tsx`, `features/leaderboard/`, `features/squad/metrics.ts`.
- **Résumé de Séries (vérifié, `TimeseriesPage.summary.tsx:290-310`)** : trois cas. Précision présente : grille à deux
  colonnes [ancien graphe | tendance FDA]. Sinon, avec FDA attendu : [tendance FDA | écart au FDA attendu]. Sinon :
  tendance FDA seule. Conséquence : dès que la précision existe, le graphe « Écart au FDA attendu » n'est pas monté. Le
  commentaire dit « Halo 5 seulement », mais Infinite sert la précision du film : le graphe d'écart y disparaît déjà.
- **Section des frags d'Escouade (vérifié, `SquadFragSection.tsx:88-103`)** : avec précision, grille à deux colonnes
  [répartition des frags | précision par rôle] ; sans, répartition seule ; puis `SquadWeaponKillsChart`.

## 0.9 Escouade

- **Le service sert déjà la précision du film pour Infinite (vérifié)** : `LoadWeaponAccuracyAggregated` réunit la table
  native et la vue du film pour tout appelant (`weapon_accuracy_repo.go:60-76`). L'en-tête du fichier du service
  (« omise sur Halo Infinite ») est périmé.
- **La série `accuracy` n'a pas d'autre lecteur (vérifié)** : deux lecteurs web, `squad/charts/squadPerformanceLineCharts.ts:100`
  et `SquadPerformanceCharts.tsx:136`, tous deux pour la carte « Précision ». Les autres fichiers qui lisent le point
  (`squadEfficiencyChart`, `squadFdaGapChart`, `squadNetLivesChart`, `squadRankStrips`, `SquadDynamiquePage`) ne lisent
  pas `accuracy`. Le champ se retire avec la carte (règle 18). Le KPI `accuracy` de `squad/metrics.ts` est un autre type
  et reste.

## 0.10 Libellés de contexte

- **Période (vérifié)** : pas de helper « libellé de la période active ». Les libellés existent en clés
  `common.period.{all,2y,1y,1m,1w}` et `common.period.custom_label` (`lib/i18n/manifests/common.toml`), lus par
  `components/filters/PeriodFilter.tsx` (`Period`, `ALL_PERIODS`). Synthèse et Escouade doivent composer leur contexte
  à partir de ces clés ; une fonction commune est à écrire (deux appelants).
- **Session (vérifié)** : l'entrée porte `session_label` et `start_time` (`domain/session_compare.go:21-22`). Le texte
  « session du <jour mois> » est à écrire dans le dictionnaire de la feature.
- **Match (déduit)** : carte et mode sont dans l'en-tête de `MatchView`. À vérifier par F2 sur le type généré.

## 0.11 Libellés d'armes — résolus dans la langue de la requête (vérifié)

`applyWeaponMeta` (`platform/duckdb/weapon_accuracy_repo.go:198`) lit `ctxkeys.Locale(ctx)` et pose
`m.displayLabel(locale)`. `LoadWeaponAccuracyAggregated` l'appelle toujours. Une arme sans entrée de registre garde un
libellé vide, et les services l'écartent.

## 0.12 Rattrapage au démarrage et coût de lecture

- **Modèle (vérifié)** : `sync/kickoff.ApplyRevision` lit la révision rangée, compare à `timeline.KickoffRev`, lance
  `Backfill` par lots de 100 (`DefaultLotSize`), lit les fichiers avant d'ouvrir l'écrivain, écrit par rafales
  (`syncpkg.NewSharedWriterAcquirer`), range la révision seulement si tout a réussi (`ErrPartial` sinon).
- **Où il se branche (vérifié)** : `kickoffRevisionStep` est l'unique `port.SharedRevisionStep` de
  `service/scoringrevision`. `Service.Run` joue, par titre portant la capacité LUSR, l'étape partagée puis les joueurs
  (notes, puis campagnes). La tâche `taskScoringRevision` est lancée par `cmd/server/boot_crons.go:79`, politique
  `exceptDemo` (`background_tasks.go:140`). Une erreur non partielle de l'étape partagée retient les notes de tous les
  joueurs du titre à ce démarrage.
- **Autre précédent, plus proche (vérifié)** : `service/highlights.Backfill` (`backfill.go:37`) relit le dossier des
  rejeux au démarrage, un fichier à la fois, du plus récent au plus ancien. Il est reprenable (révision rangée par
  fichier) et attend qu'aucune partie ne soit en cours (`waitTurn`, `heavyAllowed`). Tâche `taskHighlights`, `exceptDemo`.
- **Le coup d'envoi ne lit pas l'artefact** : il lit l'en-tête `.meta` voisin (`replaybuild/artifact_kickoff.go:38`).
  Les têtes demandent le document. Le coût n'est donc pas comparable.
- **Coût mesuré (vérifié)**, lecture par `replayartifact.Read` puis `json.Unmarshal` vers `replay.ReplayDocument`, comme
  `LireArtefactRange` :

| Artefact | Compressé | JSON | Décompression | Décodage | Alloué | Tas après |
|---|---|---|---|---|---|---|
| Le plus gros (`1c4c63c2`) | 11,9 Mo | 65,7 Mo | 0,21 s | 1,33 s | 473 Mo | 295 Mo |
| Moyen (`66aa5f0b`) | 1,75 Mo | 9,6 Mo | 0,02 s | 0,16 s | 63 Mo | 39 Mo |

- **Parc entier, mesuré et non extrapolé (vérifié)** : 1 463 artefacts, 2,9 Go compressés, 16,2 Go de JSON, lus un par
  un en **7 min 49 s** (décompression 1 min 13 s, décodage 6 min 28 s ; pire décodage 4,2 s). Tas maximal après un
  document : 294 Mo ; allocation maximale pour un document : 472 Mo. Le dossier venait d'être lu : sur disque froid, la
  durée sera plus longue (déduit ; à mesurer au gate de B2 après un redémarrage du poste).
- **Décodage partiel (vérifié)** : vers une structure qui ne garde que `schemaVersion`, `hits` et `shotStats`, le décodage
  tombe à 0,43 s pour le plus gros (182 Mo alloués) et 0,07 s pour le moyen (27 Mo). Environ trois fois moins de temps
  et 2,6 fois moins de mémoire. Extrapolé au parc : 3 à 4 minutes (déduit).
- **Écritures (vérifié)** : la table brute a 340 395 lignes pour 84 269 dans la vue (quatre passes empilées). Chaque
  rattrapage complet ajoute environ 84 000 lignes. `match_weapon_accuracy` est dans le registre de compaction
  (`migration/compaction_registry.go:116`).
- 593 matchs du registre sur 2 050 n'ont aucune ligne de précision par arme : ce sont les matchs « film non lu » de D-20.

## Étape 0 bis : têtes, film contre API

Demande : le user conteste E-1. Contrôle sur tout le parc, 1 463 rejeux lus un par un (2 min 19 s), joints à la base
partagée en lecture seule. E-1 tient, et il se précise : le film ne porte la tête que là où le jeu applique le bonus de
tête, c'est-à-dire sur une cible dont le bouclier ne couvre plus le coup.

### 1. Film contre API, par (match, joueur)

- **Le compteur de l'API (vérifié).** Colonne `match_participants.headshot_kills`, remplie par
  `sync/transforms.go:247` depuis le champ `CoreStats.HeadshotKills` du match. Le nom dit « frags à la tête ». Les ordres
  de grandeur le confirment : 71 642 pour 262 656 frags (27,3 %), jamais supérieur aux frags du joueur (0 ligne sur
  29 149), et 71 642 pour 3 619 184 touches. Un compteur de touches à la tête dépasserait les frags chez les bons tireurs.
- **Preuve par le film lui-même (vérifié).** Le film porte aussi le compteur du tableau des scores. Les éliminations
  marquées tête (`eliminations[].headshot`) valent le compteur de l'API sur 13 973 paires sur 13 977 (36 909 contre
  36 915). Le film sait donc déjà les frags à la tête, exactement.
- **Touches `Headshot` contre compteur de l'API (vérifié).** 13 977 paires, 1 456 matchs : 32 738 touches pour 36 915
  frags à la tête.

| Périmètre | Paires | Égal | Écart de 1 | Plus grand |
|---|---|---|---|---|
| Tout le parc, `Headshot` | 13 977 | 85,4 % | 9,2 % | 5,3 % |
| Depuis octobre 2025, `Headshot` | 11 406 | 91,6 % | 7,3 % | 1,1 % |
| Tout le parc, `Headshot + HeadshotMultiplier` | 13 977 | 62,3 % | 16,6 % | 21,1 % |
| Depuis octobre 2025, somme des deux | 11 406 | 66,6 % | 15,2 % | 18,2 % |

  Quand il y a un écart, le film est presque toujours en dessous (1 781 paires contre 254 au-dessus, et jamais plus de 2
  au-dessus). Les touches `Headshot` sont donc un sous-ensemble des frags à la tête, pas un autre compte.
- **Par mois (vérifié ; pas de build par match en base).** Avant mai 2025 le film ne porte presque aucune catégorie
  (octobre 2024 : 0 touche pour 730 frags à la tête ; mars 2025 : 119 pour 985). De mai à août 2025 : 67 à 71 % d'égalité.
  Depuis octobre 2025 : 87 à 94 % d'égalité chaque mois, 98,2 à 99,7 % à un près. (Déduit : la catégorie dépend de la
  version du jeu ; à vérifier en rangeant les films par build.)
- **La somme des deux catégories (vérifié)** dépasse l'API (39 458 pour 30 499 depuis octobre 2025) et s'en éloigne :
  `HeadshotMultiplier` n'est pas un complément du compteur.

### 2. Ce que marque `HeadshotMultiplier` (vérifié)

Ce n'est pas « une touche à la tête d'une arme sans mort instantanée ». La catégorie tombe sur des armes qui n'ont pas de
bonus de tête, et le plus souvent sur le coup qui tue :

| Arme | Touches marquées | Suivies de la mort sous 16 images | Même part, touches sans catégorie |
|---|---|---|---|
| `0xA0955E9E42C9679F` (sans libellé) | 3 474 | 88,1 % | 47,3 % |
| Needler | 944 | 60,9 % | 49,7 % |
| Fusil traqueur | 905 | 62,0 % | 15,7 % |
| Pistolet à plasma | 827 | 72,3 % | 18,5 % |
| MA5K Avenger | 739 | 66,8 % | 22,3 % |
| Fusil électrique | 654 | 46,6 % | 16,5 % |
| Carabine à impulsion | 647 | 47,9 % | 10,3 % |
| Bulldog | 643 | 70,3 % | 24,3 % |
| Disrupteur | 342 | 71,3 % | 14,9 % |
| M41 SPNKr | 45 | 100 % | 57,6 % |

Sur les lignes de dégât dont les points sont mesurés, aucune des 1 219 lignes `HeadshotMultiplier` ne touche le bouclier
seul : 735 entament bouclier et corps, 476 le corps seul. (Déduit : le moteur pose cette valeur quand un coup atteint le
corps d'une cible, pour des armes dont le multiplicateur de tête vaut 1 ; le sens exact n'est pas prouvé, et il ne sert pas
à compter des têtes.)

### 3. Autre signal d'une tête sur cible qui survit : aucun trouvé

- **`Headshot` ne tombe jamais sur un bouclier qui tient (vérifié).** Sur les 149 lignes `Headshot` aux points mesurés,
  0 touche le bouclier seul (75 bouclier et corps, 74 corps seul). Au S7 : 27 lignes, 0 sur bouclier seul. Par arme, la
  touche `Headshot` est suivie de la mort dans 94,3 % des cas au BR75, 95,2 % au Sidekick, 93,9 % au S7.
  (Déduit : c'est la règle de Halo, le bonus de tête ne s'applique que bouclier tombé ; une balle dans la tête d'une cible
  protégée est pour le jeu une balle ordinaire. Le film n'a donc rien à écrire.)
- **Points de dégât du BR75 (vérifié, peu concluant).** 1 919 lignes mesurées sur bouclier seul, toutes sans catégorie ;
  les valeurs s'étalent (1, 2, 20, 22, 35, 38, 40, 42) sans deux groupes « tête » et « corps ». La mesure est à 2 points
  près et mélange les balles d'une rafale : elle ne peut pas trancher seule, mais elle ne montre aucun second mode.
- **Champs lus puis sautés du message de dégât (vérifié dans `vue_a_charges.go:118-160` du décodeur v1.11.2).** Deux
  directions (19 bits, et 19 + 12 sous condition), deux petits champs (5 et 6 bits), quinze drapeaux d'un bit, un champ de
  3 bits, deux de 5 bits, un de 4 bits, un de 10 bits sous garde, et le champ de 4 bits `[+0x58]`. Aucun n'est identifié
  comme région, os ou matériau ; les notes de rétro-ingénierie (`LOT_LN.md` ligne 151) n'en donnent que les largeurs.
  Le composant de régions du bipède (i6) existe mais ne décrit pas un coup reçu.
  (Déduit : un de ces champs pourrait porter la zone touchée. Le vérifier demande une étude à part : croiser chaque champ
  avec les 30 000 touches `Headshot` connues. Rien ne dit qu'elle aboutira.)

### 4. Piste géométrique : possible à étudier, pas à promettre

- **Ce que le film porte (vérifié).** Visée du tireur sur 3 265 381 tirs sur 3 265 570 : cap sur 12 bits (0,09°),
  élévation sur 11 bits (0,18°), instant du tir à la milliseconde. Position de la cible (`x, y, z`) toutes les 33 ms.
- **Ce qui manque (vérifié).** Aucune posture publiée (accroupi, glissade, saut), aucune hauteur de tête, aucun point
  d'impact, pas de dispersion de l'arme.
- **Verdict (déduit).** À 20 m, 0,18° fait 6 cm pour une tête d'environ 25 cm de large : la visée suffit de près, elle
  devient juste au-delà de 40 m. Le vrai obstacle est la cible : 33 ms entre deux positions font jusqu'à 20 cm pour un
  joueur qui court, et la hauteur de la tête change avec une posture que le film ne donne pas. Une vérité existe pour
  calibrer (les touches `Headshot` sur cible sans bouclier), donc la piste peut se mesurer, mais c'est un chantier de
  recherche du décodeur, au résultat incertain, hors de ce plan.

### Ce que cela change aux trois issues de E-1

- **Frags à la tête : issue la plus solide.** La donnée est exacte et déjà là par deux voies : le compteur de l'API par
  joueur et par match, et `eliminations[].headshot` du film (100 % d'accord). Par arme, les touches `Headshot` en donnent
  la ventilation, fiable depuis octobre 2025 (91,6 % exact, 98,9 % à un près), lacunaire avant mai 2025. Le bon
  dénominateur est alors le nombre de frags de l'arme, pas ses touches : on retrouve l'ordre de grandeur attendu
  (27 % tous joueurs confondus).
- **Renommer en gardant « têtes / touches » : à écarter.** Le rapport resterait à 4 ou 5 % au BR75 et ne mesurerait pas
  l'adresse : il compte un coup fatal sur toutes les balles.
- **Retirer la tête : inutile.** La donnée « frags à la tête » est juste ; seule la « part des touches à la tête » n'existe
  pas dans le film.
- Une vraie « précision à la tête » (toutes les balles) n'est pas lisible aujourd'hui : ni catégorie, ni points de dégât.
  Elle dépend d'une étude (champs sautés ou géométrie) à inscrire au backlog si le user la veut.
- Dans tous les cas, `HeadshotMultiplier` ne doit entrer dans aucun compte de têtes.

## Écarts avec le plan

Corrections prêtes à recopier. Les décisions marquées « user » sont à lui soumettre avant de lancer les pistes.

**E-1 (bloquant, décision du user) — D-2, D-9, 4.1, 4.8, maquette : la « part des têtes » n'est pas ce que le plan croit.**
`hits[].category = Headshot` marque la touche qui tue à la tête (0.2 : 96 % sont suivies de la mort ; le total par arme
égale les frags à la tête). La valeur affichée serait « têtes 4 % des touches » pour le BR75, 5 % pour le Sidekick,
19 % pour le S7, 0,07 % pour le MA40. La maquette montre 29 %. La mesure de concordance ne le voyait pas : elle ne
regardait que la touche fatale. Trois issues, au choix du user :
1. Garder la donnée et changer le libellé : « frags à la tête : 4 % des touches » (en : « headshot kills: 4% of hits »),
   aide (i) réécrite, D-2 reformulée.
2. Changer le dénominateur : têtes / frags de l'arme (« 79 % des frags à la tête »). Cela demande les frags par arme
   (`weapon_kills`) dans le calcul et réécrit D-2, D-12 et la largeur rose de la barre.
3. Retirer la tête du chantier (le bloc devient « touché / manqué » sur les deux titres) et instruire au décodeur une
   vraie zone de touche.
Correction du plan tant que le user n'a pas tranché : ajouter en tête de la section 10 « La part des têtes mesure les
touches fatales à la tête (étape 0, point 0.2) : décision du user requise avant B1, B3 et F1. »

**E-2 — D-11 et gate de B1 : le MA40 tombe « sans tête ».** Sa part est 0,07 % (328 têtes), sous le seuil de 0,5 %. Le
gate de B1 exige qu'il soit « à tête ». Le Disrupteur (7 têtes) et le Pistolet à plasma (1 tête) tombent aussi « sans
tête », ce qui est attendu. Correction proposée pour D-11 : « Une arme est « à tête » si ses touches à la tête valent au
moins 0,05 % de ses touches et au moins 50 sur la base ; sinon « sans tête ». » Sur le parc, cela classe « à tête » :
MA40, BR75, Sidekick, Bandit, Commando, S7, Fusil électrique, Vestige, Déchiqueteur, Fusil traqueur, Empaleur ; et
« sans tête » tout le reste. À revoir selon l'issue de E-1.

**E-3 — D-11, B3.2, B4.1 : une arme a parfois plusieurs identifiants.** Le dépôt réunit les identifiants d'une même arme
du registre (`foldWeaponAccuracyByKey`). Ajouter à D-11 : « Le seuil s'applique après réunion des identifiants d'une
même arme du registre. » Ajouter à B4.1 : « `LoadWeaponAccuracyByMatch` et `LoadWeaponHeadTotals` réunissent les
identifiants comme `LoadWeaponAccuracyAggregated`. »

**E-4 — 3.2, `weapon_id` : préciser sa valeur.** Le port porte un `int64` (les identifiants dépassent 2^53, illisibles
tels quels en JavaScript), et les entrées servies n'ont aucun identifiant. Remplacer le commentaire de
`PrecisionLine.WeaponID` par : « clé de l'arme : la clé du registre d'armes quand elle existe, sinon l'identifiant du
film en `0x` + 16 chiffres. Chaîne, jamais un nombre. Vide = « Toutes armes ». »

**E-5 — 3.2, `Hits float64` et B3 : garder les règles de lecture d'aujourd'hui.** Ajouter à B3.1 : « Les règles du dépôt
actuel restent : touches plafonnées aux tirs ligne par ligne (une ligne plafonnée rend l'arme approximative), joueurs
`sufficient` seulement, arme sans libellé écartée, classes sans précision écartées (`domain.WeaponClassHasAccuracy`).
Les têtes d'une ligne sont bornées par ses touches plafonnées. Le dénominateur de la part des têtes est la somme des
touches du bilan, jamais le nombre de `hits[]`. »

**E-6 — D-12 : Halo 5 a le compteur du jeu.** Remplacer « à défaut de compteur (Halo 5), somme des armes » par :
« à défaut de compteur pour un match (ligne sans `shots_fired`), somme des armes de ce match. Halo 5 a le compteur ;
sa colonne `accuracy` est vide, la précision se calcule sur `shots_fired` et `shots_hit`. »

**E-7 — B4.1 : le compteur du jeu doit venir du port.** Les lignes des services ne le portent pas toutes
(`StatsMatchRow` sans `ShotsFired`, `SquadMatchRow` sans tirs ni touches). Ajouter à B4.1 : « `LoadMatchShotCounters`
(tirs et touches de `match_participants` par match et xuid, même filtre) : source unique de « Toutes armes » pour les
six pages. »

**E-8 — 0.5 et section 10 : `precision_series` pèse 1 262 ko sur le plus gros profil.** Décision du pilote avant B5.
Proposition : la réponse des Séries ne porte que la série « Toutes armes » et la liste des armes ; la série d'une arme se
charge à la sélection (paramètre `precision_weapon`, clé de requête dans `lib/query/keys.ts`). Un point compact
(`match_id`, `start_time`, `map_label`, tirs, touches, têtes, touches de base) pèse environ 120 octets : 150 ko pour
1 230 points. Correction de 3.2 : « Séries : `precision_series { weapons: [...], selected_weapon_id, points: [{match_id,
start_time, map_label, shots, hits, head_hits?, base_hits?}] }` ; précision et parts calculées par
`precisionSeries.logic.ts`. » F2.6 et F3 : une clé de requête neuve.

**E-9 — F1.4 : pas de paire clair / sombre pour un jeton.** Remplacer par : « Jetons `precision-head`,
`precision-body`, `precision-unknown` ajoutés à `semantic-tokens.ts` et aux cinq palettes
(`default`, `okabe-ito`, `cividis`, `tol-bright`, `spartan`), une valeur par palette, la même dans les deux thèmes,
contraste contrôlé sur la carte claire et la carte sombre par un test sur le modèle de `combatStatTokens.test.ts`.
Valeurs de départ de la palette par défaut : `#c0267e`, `#2f6fe0`, `#9aa3b5`, à ajuster si le test de contraste les
refuse. Fond de piste : classe `bg-muted`. »

**E-10 — 4.7 et F5 : `Heatmap2DChart` ne sait pas faire trois choses demandées.** Pas d'infobulle sur une case vide,
pas de tiret ni de bord pointillé en mode `blank`, pas de ligne en gras. Ajouter à F5 : « Étendre `Heatmap2DChart`
(dans `components/charts/`) : infobulle de case vide confiée à `formatTooltip` quand la case porte un `detail` ;
réglage de graisse par ligne dans `HeatmapAxisTuning`. Case vide : mode `hatched` (hachure et tiret), pas de bord
pointillé. » Corriger 4.7 : « case vide hachurée avec un tiret ». La matrice du haut ne change pas (D-4).

**E-11 — B2 et 0.12 : le rattrapage des têtes ne se branche pas comme le coup d'envoi.** Trois raisons : il lit
16 Go de JSON (8 minutes), une erreur d'étape partagée retiendrait les notes des joueurs, et les notes n'en dépendent
pas. Remplacer B2.1 et B2.2 par :
- « B2.1 `sync/weaponprecision.Backfill` : tâche de fond à part (`taskWeaponPrecision`, politique `exceptDemo`,
  `cmd/server/background_tasks.go`), lancée après la tâche des révisions de notes. Lecture des artefacts un par un,
  hors de l'écrivain ; écritures par rafales de 100 matchs sous `syncpkg.NewSharedWriterAcquirer` ; attente quand une
  partie est en cours (même porte `heavyAllowed` que `service/highlights`). »
- « B2.1 bis Reprise : la migration ajoute aussi `projection_rev VARCHAR` ; chaque passe l'écrit ; un match dont la
  dernière passe porte la révision du binaire est sauté. Un arrêt en cours de route (application de bureau fermée)
  ne refait pas les matchs déjà traités et n'empile pas de passes. La révision du `sync_meta` se range quand plus aucun
  match à artefact n'est en retard. »
- « B2.1 ter Lecture réduite : un lecteur du paquet `replayartifacts` qui ne décode que `schemaVersion`, `hits` et
  `shotStats` (trois fois plus rapide, mesure de l'étape 0). `ProjeterPrecisionParArme` reçoit ces trois champs. »
- « B2.2 Câblage dans `cmd/server/boot_crons.go`, après `scoringRevisionTask`. »
Corriger B1.1 : la migration ajoute `head_hits INTEGER` et `projection_rev VARCHAR`. Corriger 8.10 : durée mesurée
7 min 49 s pour 1 463 rejeux en lecture complète, sur disque déjà lu.

**E-12 — B2.3 : les titres parcourus.** `scoringrevision` ne parcourt que les titres à capacité LUSR. La tâche neuve
parcourt les titres qui portent `CapFilmWeaponAccuracy`. À écrire dans B2.3.

**E-13 — gate de B1 : « par build » est impossible.** Le build du jeu n'est rangé nulle part. Remplacer « part des
lignes à têtes connues par build » par « part des matchs à têtes connues par mois de match ». D-10 : la phrase sur les
builds reste une explication, elle ne se contrôle pas en base.

**E-14 — B5.1 : le helper unique a cinq appelants, dans deux paquets.** `service/teammates` ne peut pas importer
`service`. Écrire dans B5.1 : « helper dans un paquet neuf `internal/service/weaponprecisionload` (ou équivalent), filtre
par gamertag ou par xuids, importé par `service` et `service/teammates` ; Tendances l'appelle depuis
`trends_service_sources.go` avec sa dégradation `degrade`. » Ajouter à B5.2 : câblage du dépôt sur
`NewMatchViewService` (`registry_pages.go:93`) et `NewTrendsService` (`registry_trends.go:58`).

**E-15 — F3.2 : l'appariement avec la tendance FDA cache déjà un graphe.** Quand la précision existe, « Écart au FDA
attendu » n'est pas monté ; c'est le cas d'Infinite depuis que le film sert la précision. Décision du pilote : garder
la disposition telle quelle (F3.2 actuel), ou poser la carte « Précision » en pleine largeur et rendre la paire
[FDA | écart]. À inscrire en section 11 (Découvertes) ; aucun correctif sans décision.

**E-16 — D-3 : précision de vocabulaire.** Dans Sessions, l'ancien graphe est une carte à part (clé `weapon_accuracy` de
`_sections.ts`), pas un élément de la carte des frags. F2.2 le dit déjà ; D-3 peut dire « la carte de précision des
Sessions ».

**E-17 — B3.4 : les seuils des Tendances ne sont pas exportés.** `minMatchesMonth` et `minMatchesCompare` sont privés
(`analysis/trends/frame.go:12-14`). Écrire dans B3.4 : « `BuildTrendsRows` vit dans le paquet `analysis/trends`, ou
`trends` exporte le cadre (mois, horizons, z) par une fonction ; pas de copie des seuils. »

**E-18 — F6 : la capacité web `weapon_accuracy` a un lecteur.** `SynthesisPage.tsx:173` la lit. Elle reste tant que F2
garde cette porte ; F6 ne la retire que si F2 l'a remplacée.

**E-19 — F4 et 4.5 : la ligne « Toutes armes » d'un joueur d'Escouade demande le compteur.** Couvert par E-7 ; sans E-7,
la liste « Arme » sur « Toutes armes » n'a pas de source pour Escouade.

## Étape 0 ter : source des frags à la tête

> **Obsolète (décision du user du 2026-12-12)** : cette section, la suivante (« Corrections du plan après la décision
> E-1 ») et le bloc « En bref » qui les suit portaient sur des « frags à la tête », piste abandonnée. Le plan s'applique
> tel qu'écrit : la tête = toutes les touches marquées tête dans `hits[]` (D-9). Ne pas appliquer ces sections.

Date : 2026-12-12. Décision du user du même jour (E-1) : le bloc montre, par arme et pour « Toutes armes », les frags à
la tête rapportés aux frags ; la barre devient touché / manqué. Question : d'où viennent ces deux nombres par arme.
Mesures sur la base partagée d'Halo Infinite du poste (CLI DuckDB 1.5.6, lecture seule), 1 467 matchs au journal des
morts, et un test Go jetable supprimé ensuite (traduction des 157 sources de dégât en clé d'arme).

**Verdict : le journal des morts déjà en base suffit, et il est meilleur que `hits[]`.** Chaque mort y porte l'arme
(`source_tag`) et la catégorie du coup fatal (`source_category`). Aucun rejeu n'est à relire.

### 1. Les trois sources comparées

| | (a) Journal des morts en base | (b) `hits[]` du rejeu (plan B1/B2) | (c) `eliminations[]` du rejeu |
|---|---|---|---|
| Frags à la tête, total contre l'API | 37 357 pour 37 443 (99,8 %) | 32 738 pour 36 915 (88,7 %) | 36 909 pour 36 915 |
| Paires (match, joueur) égales à l'API | 99,5 % sur 15 584 ; 99,98 % sur les 9 227 à précision suffisante | 85,4 % sur 13 977 | 13 973 sur 13 977 |
| Couverture dans le temps | 99 à 100 % chaque mois, d'avril 2023 à novembre 2026 | presque rien avant mai 2025, 67 à 71 % de mai à août 2025, 87 à 94 % ensuite | tous les mois |
| Arme du frag | oui (`source_tag`, traduit en clé du registre) | oui (`hits[].w`) | **non** : la ligne n'a pas d'arme |
| Frags par arme (dénominateur) | oui, déjà servi (`match_kill_pairs_latest`) | non : il faut le journal de toute façon | non |
| Coût | une colonne sur un résumé existant, rattrapage en base seule | colonne neuve, relecture de 16 Go de rejeux (7 min 49 s) | relecture des rejeux, et pas d'arme |

- **(a) concordance (vérifié).** Par (match, joueur), morts du journal à catégorie `Headshot` créditées au joueur
  (`feed_killer_xuid`) contre `match_participants.headshot_kills` : 15 584 paires, 99,5 % égales, 0,4 % à un près,
  0,1 % au-delà ; 70 paires en dessous, 1 au-dessus. Le filtre strict est déjà la règle du dépôt
  (`killscope.IsHeadshotCategory`, qui exclut `HeadshotMultiplier`).
- **(a) par mois (vérifié).** 28 mois de matchs : le rapport journal / API va de 97,5 % (avril 2023, 2 matchs) à 100 % ;
  il vaut 100 % d'octobre 2024 à août 2025, là où `hits[]` ne porte presque aucune catégorie, et 99,5 à 99,9 % depuis
  octobre 2025. La catégorie du coup fatal ne dépend donc pas de la version du jeu comme celle de `hits[]`.
- **(a) couverture (vérifié).** 2 050 matchs au registre, 1 467 au journal, 1 465 avec des sources mesurées. Les 1 457
  matchs qui ont des lignes de précision par arme ont tous des sources mesurées (0 exception). 8 matchs ont des sources
  sans précision. Frags : 145 968 morts à source mesurée créditées à un joueur, pour 146 511 frags à l'API (99,6 %).
- **(c) (vérifié dans `replay/document_eliminations.go` du décodeur v1.11.2).** `Elimination` porte l'instant, le
  tueur, la victime, `headshot` et `perfect` ; pas d'arme. Exact pour un total par joueur, inutilisable par arme. Le
  document porte aussi `killCauses[]` (arme et catégorie) : ce sont les faits que le journal range déjà en base.
- **(b) reste en dessous (vérifié, étape 0 bis)** : les touches `Headshot` sont un sous-ensemble des frags à la tête.
  Par arme, le journal en compte plus : BR75 16 191 contre 14 848, Sidekick 9 074 contre 8 938, S7 4 544 contre 3 592,
  Bandit 3 634 contre 2 211, Commando 975 contre 821.

### 2. La même arme au numérateur, au dénominateur et dans la précision

- **Deux identifiants, une clé (vérifié).** La précision range l'identifiant d'arme du film sur 64 bits
  (`match_weapon_accuracy.weapon_id`) ; le journal range la source de dégât sur 32 bits (`source_tag`). Les deux se
  traduisent en clé du registre d'armes : la précision par `metadata.weapon_ids` (`resolveWeaponMeta`, puis
  `foldWeaponAccuracyByKey`), le journal par `KillSourceRegistryKey` (`games/halo_infinite/killsource_registry.go`,
  en Go, jamais en SQL). La clé du registre est donc le seul point de jointure.
- **Les 25 armes qui ont une précision ont toutes des frags sous la même clé (vérifié).** Aucune clé de précision sans
  source de dégât. Une clé réunit 1 à 7 sources (Marteau et Ravageur : 7) et 1 ou 2 identifiants de film (Bandit, Fusil
  électrique, Fusil traqueur : 2).
- **Ce qui n'a pas de clé (vérifié).** Précision : 15 identifiants, 21 144 tirs sur 3 004 682 (0,7 %). Journal : 17 214
  frags sur 145 968, dont 15 419 de mêlée (servis par le compteur de l'API), 992 de source inconnue, 420 de véhicule,
  283 d'arme (12 frags à la tête sans clé sur 37 357). Une arme sans clé n'a pas de frags à la tête : état
  « inconnus ».
- **Le résumé S1 ne porte pas la catégorie (vérifié).** `match_kill_pairs` a le grain (tueur, victime, source) et la
  colonne `kills` ; la catégorie n'est que dans le journal brut, que l'ADR 0039 interdit aux lecteurs de page (garde
  `TestJournalDesMortsLuSeulementParLesLecteursDeLignes`). Les frags par arme viennent donc déjà de S1 ; les frags à la
  tête demandent une colonne de plus sur S1. Le grain ne change pas : 117 786 groupes, dont 3 367 mêlent frags à la
  tête et autres frags, ce qu'un compte par groupe porte sans rien perdre.
- **Somme de S1 = journal (vérifié).** 145 968 des deux côtés. Une seule révision de résumé en base (`ks1`).

### 3. Coût de (a)

- **Lecture (vérifié).** Regrouper tout le journal par (match, tueur, victime, source) avec le compte des têtes prend
  0,5 s sur le poste (146 887 morts).
- **Rattrapage (déduit).** Monter la révision des résumés (`killsummary.Rev`, `ks1` vers `ks2`) rend toutes les têtes
  de résumé périmées ; `persist.PersistLatestKillPassSummaries` les réécrit depuis la base, une transaction par match,
  sans ouvrir un rejeu. Environ 1 467 têtes et 118 000 lignes de paires pour Infinite ; Halo 5 est réécrit aussi (la
  révision est commune), avec une colonne vide. À mesurer au gate de B2 ; l'ordre de grandeur attendu est la minute,
  contre 7 min 49 s et 16 Go de JSON pour (b).
- **Le rattrapage des résumés n'existe qu'en commande, serveur arrêté (vérifié,
  `cmd/levelup/cmd_backfill_match_summaries.go`).** Aucun lancement au démarrage. La révision n'a jamais monté depuis
  `ks1`. Pour que le bureau des autres joueurs soit servi sans geste, il faut une tâche de fond au démarrage qui appelle
  la même fonction.
- **Ajout de colonne sur `match_kill_pairs` (déduit).** Même forme que `match_weapon_accuracy` (clé primaire sur `id`,
  index `(match_id, written_at)`), dont l'ajout passe (0.1). L'ADR 0039 prévoit le cas : la vue se recrée après tout
  `ADD COLUMN`. Se vérifie par le test d'intégration de la migration, en B1.
- **Une lecture directe du journal brut, sans colonne ni rattrapage, est écartée (déduit).** Elle coûterait zéro
  migration, mais c'est un agrégat décomposable par match : l'ADR 0039 (décision 1) le range dans un résumé, et la
  garde refuse le lecteur.

### 4. « Toutes armes »

- **Règle proposée (vérifié cohérent avec D-12).** Frags à la tête = Σ `headshot_kills` / Σ `kills` de
  `match_participants`, sur tous les matchs du périmètre dont le compteur est présent (28 996 lignes sur 29 149). Même
  source et mêmes matchs que la précision « Toutes armes » (compteur du jeu) : aucune restriction aux matchs à film,
  jamais d'état « inconnu » sur Infinite. Sur le parc : 71 642 pour 262 656 frags (27,3 %).
- **Écart avec la somme des armes (vérifié).** Sur les matchs à film, le journal donne 37 357 frags à la tête pour
  37 443 au compteur : le total et les lignes d'armes racontent la même chose à 0,2 % près.
- **Le dénominateur compte tous les frags** (mêlée, grenades, véhicules compris), comme l'indicateur existant de
  l'Explorateur (`analysis/explorer_target_stats.go:86`, « headshots / kills »). C'est ce que dit le libellé.
- **Halo 5 a aussi le compteur (vérifié)** : 21 277 lignes sur 24 208, 79 139 frags à la tête pour 288 048 frags. D-8
  (décision du user : pas de tête sous Halo 5) reste ; la donnée existe s'il change d'avis. Le journal d'Halo 5 n'a
  aucune source mesurée (268 337 lignes, catégorie vide) : pas de frags à la tête par arme.

### 5. Armes « sans tête »

Règle proposée : sur toute la base partagée du titre, après réunion par clé du registre, une arme est « à tête » si ses
frags à la tête valent au moins 0,5 % de ses frags et au moins 5 ; sinon « sans tête ». Résultat sur le parc (vérifié) :

| Arme | Frags | À la tête | Part | Classement |
|---|---|---|---|---|
| BR75 | 18 020 | 16 191 | 89,9 % | à tête |
| Carabine Vestige | 908 | 702 | 77,3 % | à tête |
| Bandit | 4 991 | 3 634 | 72,8 % | à tête |
| VK78 Commando | 1 424 | 975 | 68,5 % | à tête |
| Fusil électrique | 1 322 | 901 | 68,2 % | à tête |
| S7 Sniper | 6 932 | 4 544 | 65,6 % | à tête |
| MK50 Sidekick | 14 292 | 9 074 | 63,5 % | à tête |
| Fusil traqueur | 1 518 | 421 | 27,7 % | à tête |
| Déchiqueteur | 1 884 | 420 | 22,3 % | à tête |
| Empaleur | 1 980 | 147 | 7,4 % | à tête |
| MA40 AR | 15 458 | 334 | 2,16 % | à tête |
| Pistolet à plasma | 662 | 2 | 0,30 % | sans tête |
| Needler, Bulldog, Rayon de Sentinelle, M41 SPNKr, Ravageur, Hydra, Marteau, Calcineur, Crémateur, Carabine à impulsion, Disrupteur, SPNKr à combustible, Mutilateur, MA5K Avenger | 265 à 8 841 | 0 | 0 % | sans tête |

Les deux listes attendues sont respectées : Needler, Bulldog, Rayon de Sentinelle, M41, Ravageur, Hydra et Marteau sont
« sans tête » ; BR75, MA40, Sidekick, S7, Bandit et Commando sont « à tête ». La marge est large : la plus basse des
armes à tête est à 2,16 %, la plus haute des autres à 0,30 % (2 frags). Le MA40, qui tombait « sans tête » avec les
touches (E-2), est classé juste. Sur une petite base (bureau neuf), une arme reste « sans tête » tant qu'elle n'a pas
5 frags à la tête : elle bascule d'elle-même (déduit).

### 6. Constats hors périmètre (à inscrire en section 11 du plan, aucun correctif)

- L'identifiant de film du MA5K Avenger lu dans la précision (`0xF5C335DFE7232C0B`, 8 211 tirs) n'est pas celui du
  registre (`0xF5C335DFE7232C0F`) : l'arme n'a ni clé ni ligne de précision aujourd'hui (vérifié).
- 14 identifiants de précision ont les 32 bits bas à zéro et aucune clé (12 933 tirs) (vérifié).

## Corrections du plan après la décision E-1

Texte de remplacement prêt à recopier. Cette section remplace E-1, E-2, E-11, E-12 et E-13 ; elle reprend E-3 à E-10,
E-14, E-16 à E-19 réécrits pour la nouvelle mesure. E-15 est déjà tranché dans le plan (section 11).

### Section 0 (objectif)

Remplacer la première phrase et le critère 2 :

> Remplacer les blocs de précision actuels par un seul bloc « Précision » (barre des tirs : touché, manqué ; sous la
> valeur, les frags à la tête en part des frags de l'arme), le poser sur la vue du match, et décliner sur Sessions
> (comparaison comprise), Escouade, Séries temporelles, Synthèse et Tendances (carte de chaleur par arme). Halo
> Infinite a la précision et les frags à la tête ; Halo 5 a le même bloc sans les frags à la tête.

> 2. Les frags à la tête par arme sont servis pour les matchs anciens comme pour les nouveaux, sans geste du user
>    (résumés du journal des morts rattrapés au démarrage, D-9) ; une arme sans tir à la tête le dit (« sans tête »).

### Section 1 (décisions)

> - **D-2** (décision du user du 2026-12-12, remplace celle du 2026-12-11) Frags à la tête = frags à la tête de l'arme
>   / frags de l'arme, affichés « frags à la tête 79 % ». Le jeu ne marque pas une balle à la tête sur un bouclier qui
>   tient : la « part des touches à la tête » n'est pas calculable (annexe, 0.2 et étape 0 bis). La barre est touché /
>   manqué, sans segment de tête. Si l'étude du décodeur trouve une vraie touche à la tête, la barre tête / corps
>   revient dans un chantier suivant.

> - **D-3** : « la carte des frags de Sessions » devient « la carte de précision des Sessions (clé `weapon_accuracy` de
>   `_sections.ts`) ». Le reste est inchangé (E-16).

> - **D-7** Tendances : une carte « Précision par arme » en carte de chaleur, armes × 12 mois puis horizons, groupes
>   « Précision » et « Frags à la tête, en part des frags », sur le modèle de la matrice du haut.

> - **D-8** Halo 5 : le même bloc, précision seule (pas de frags à la tête).

> - **D-9** Données : les frags et les frags à la tête par joueur et par arme viennent du journal des morts déjà en
>   base, par son résumé par match S1 (`match_kill_pairs`, ADR 0039). S1 gagne la colonne `head_kills` : nombre de
>   morts du groupe dont la catégorie du coup fatal est `Headshot` (`killscope.IsHeadshotCategory` ;
>   `HeadshotMultiplier` n'est pas une tête). La révision des résumés monte (`killsummary.Rev`, `ks1` vers `ks2`) ; les
>   résumés périmés sont réécrits **au démarrage** par une tâche de fond, depuis la base seule, et par la commande
>   existante `levelup backfill-match-summaries` (même fonction). Aucun rejeu n'est relu, `match_weapon_accuracy` ne
>   change pas. Motif : le journal égale le compteur de l'API sur 99,5 % des paires (match, joueur) et sur tous les mois
>   depuis 2023, contre 85,4 % et rien avant mai 2025 pour `hits[]` (annexe, étape 0 ter).

> - **D-10** Frags à la tête connus pour une arme si au moins un match du périmètre porte, pour le joueur, des lignes
>   de S1 dont `head_kills` n'est pas NULL (source mesurée, résumé à la révision `ks2`). Sinon inconnus, jamais 0 :
>   c'est le cas d'un match dont le journal n'a pas de source mesurée, d'un résumé pas encore rattrapé, et d'une arme
>   sans clé du registre. Une arme connue sans aucun frag sur le périmètre affiche « aucun frag », pas de part.

> - **D-11** Arme « sans tir à la tête » : déduite des données, sur toute la base partagée du titre, après réunion des
>   sources de dégât d'une même clé du registre d'armes. Une arme est « à tête » si ses frags à la tête valent au moins
>   0,5 % de ses frags et au moins 5 ; sinon « sans tête ». Contrôlé au gate de B1 sur le parc (liste de l'annexe,
>   étape 0 ter, point 5).

> - **D-12** « Toutes armes » : précision tirée du compteur du jeu (`shots_fired` et `shots_hit` de la feuille du
>   match), sur tous les matchs du périmètre ; à défaut de compteur pour un match, somme des armes de ce match. Halo 5
>   a le compteur ; sa colonne `accuracy` est vide, la précision se calcule sur les deux compteurs. Jamais « ≈ » quand
>   elle vient du compteur. Frags à la tête : Σ `headshot_kills` / Σ `kills` du compteur du jeu, sur les matchs du
>   périmètre où `headshot_kills` est présent ; tous les frags comptent au dénominateur (mêlée et grenades comprises).
>   Les matchs sans film y entrent comme les autres.

> - **D-13**, phrase ajoutée à la fin : « Une ligne d'arme porte les frags et les frags à la tête de tous les matchs du
>   périmètre où le journal est mesuré, pas seulement de ceux où ses tirs sont comptés. »

### Section 2 (orchestration)

Lignes du tableau à remplacer :

> | B1 données (colonne `head_kills` du résumé S1, fonction pure, persistance) | Sonnet | moyen | recette de l'ADR 0039 ; revue adversariale par lot (persist) |
> | B2 rattrapage des résumés au démarrage | Sonnet | rapide | la fonction existe (commande) ; revue adversariale par lot (sync) |
> | F1 composant partagé | **Opus** | lourd | composant central, toute dérive se propage à six pages |

Ce qui disparaît : la colonne `head_hits` de `match_weapon_accuracy`, le comptage de `hits[]` dans
`ProjeterPrecisionParArme`, la révision `weaponprecision.ProjectionRev` et la clé `weapon_accuracy_revision`, la
relecture des rejeux au démarrage (7 min 49 s, 16 Go), la colonne `projection_rev` et le lecteur réduit proposés en
E-11, le segment de tête et le segment gris de la barre, le jeton de couleur « inconnu ». Ce qui ne change pas : les
pistes, les worktrees, le chemin critique, le nombre d'agents (9 Sonnet, 1 Opus, 1 Haiku, 2 Fable, 2 relecteurs
Sonnet). La piste `prec-donnees` travaille sur `analysis/killsummary`, `persist`, `migration` et `cmd/server`, plus
sur `sync/replayartifacts`.

### 3.1 Base partagée

> Colonne `head_kills INTEGER` ajoutée à `match_kill_pairs` (S1) par `addColumnIfMissing`, puis
> `CREATE OR REPLACE VIEW match_kill_pairs_latest` dans la même migration (une vue `SELECT *` fige ses colonnes,
> ADR 0039, décision 3). Valeur : nombre de morts du groupe (tueur, victime, source) dont la catégorie est
> `Headshot` ; NULL quand la source du groupe n'est pas mesurée (`source_tag` NULL) et sur les lignes écrites avant la
> révision `ks2`. Aucun UPDATE, aucun DELETE : une génération neuve remplace l'ancienne (ADR 0026, ADR 0039). Halo 5
> reçoit la colonne, toujours NULL.
>
> Révision : `killsummary.Rev = "ks2"` (test d'empreinte du paquet). Pas de clé neuve dans `sync_meta` : un match est
> à rattraper selon `persist.PendingKillSummaryMatches`, définition unique de la commande, de la jauge et de la tâche
> de démarrage. `match_weapon_accuracy` n'est pas modifiée.

### 3.2 Types de domaine

```go
// Une ligne du bloc. WeaponID vide = « Toutes armes ».
type PrecisionLine struct {
    // Clé de l'arme : la clé du registre d'armes quand elle existe, sinon l'identifiant du film en
    // 0x + 16 chiffres. Chaîne, jamais un nombre. Vide = « Toutes armes ».
    WeaponID    string        `json:"weapon_id,omitempty"`
    Label       string        `json:"label"`          // libellé résolu dans la langue de la requête
    Shots       int64         `json:"shots"`
    Hits        float64       `json:"hits"`           // peut être fractionnaire (parts estimées du décodeur)
    Accuracy    float64       `json:"accuracy"`       // 0..1 (ADR 0006)
    Approximate bool          `json:"approximate,omitempty"`
    Head        PrecisionHead `json:"head"`
}

// Frags à la tête de la ligne. Kills et HeadKills ne se lisent que sous l'état "known".
type PrecisionHead struct {
    State     PrecisionHeadState `json:"state"`
    Kills     int64              `json:"kills,omitempty"`      // frags de l'arme ; « Toutes armes » : frags du compteur du jeu
    HeadKills int64              `json:"head_kills,omitempty"` // frags à la tête
    Share     *float64           `json:"share,omitempty"`      // HeadKills / Kills, 0..1 ; absent si Kills vaut 0
}

// "known" | "unknown" (journal sans source mesurée, résumé non rattrapé, arme sans clé du registre)
// | "no_head" (arme sans tir à la tête) | "unavailable" (le titre ne fournit pas les frags à la tête : Halo 5).
// Constantes nommées, jamais de littéral.
type PrecisionHeadState string
```

`PrecisionBlock` et `PrecisionMatchRef` : inchangés. `BarShare`, `HeadHits` et `BaseHits` n'existent plus.

Par page (remplace la liste) :

> - Match : `precision PrecisionBlock` dans `MatchCombatTab` de `GET /matches/{match_id}` (`domain.MatchView`).
> - Sessions : `precision PrecisionBlock` dans l'entrée de session (remplace `weapon_accuracy`).
> - Synthèse : `precision PrecisionBlock` (remplace `weapon_accuracy`).
> - Escouade : `precision { weapons: [{weapon_id,label}], players: [{gamertag, match_count, block PrecisionBlock}] }`
>   (remplace `weapon_accuracy` de l'escouade et la série `accuracy` des graphes de performance, sans autre lecteur).
> - Séries temporelles : `precision_series { weapons: [{weapon_id,label,head_state}], selected_weapon_id, points:
>   [{match_id, start_time, map_label, shots, hits, kills?, head_kills?}] }` (remplace `weapon_accuracy`). La réponse
>   porte la série de l'arme choisie seulement (« Toutes armes » par défaut ; paramètre `precision_weapon`, clé de
>   requête dans `lib/query/keys.ts`) : la forme complète pèse 1 262 ko sur le plus gros profil. Précision et part
>   calculées par `precisionSeries.logic.ts`.
> - Tendances : `weapon_precision { rows: [TrendsWeaponRow] }`, nul en vue Escouade, avec
>   `TrendsWeaponRow { weapon_id, label, head_state, accuracy TrendsAccuracyCells, heads TrendsHeadCells }`,
>   `TrendsAccuracyCells { months: [{value?, z?, matches, shots, hits}], horizons: [{days, value?, z?, prev_value?,
>   matches, prev_matches, shots, hits}] }` et `TrendsHeadCells` de même forme avec `kills` et `head_kills` à la place
>   de `shots` et `hits` ; `heads` absent si `head_state` vaut `no_head` ou `unavailable`.

### 4.1 Le bloc (alinéas remplacés ; grille, ligne « Toutes armes », libellé et tri inchangés)

> - Barre : 14 px, coins de 4 px ; fond = manqué ; un seul segment « touché » (bleu) de largeur = précision, rapportée
>   aux tirs. La barre est la même pour toutes les lignes, sur les deux titres ; elle ne dépend pas des frags à la
>   tête. Animation d'apparition de gauche à droite 0,7 s, aucune sous `prefers-reduced-motion`.
> - Valeur : en gras 16 px « 42,9 % » (une décimale), précédé de « ≈ » si approximative. Dessous en petit gris :
>   « frags à la tête 79 % » (entier) ; « sans tête » pour une arme sans tir à la tête ; « frags à la tête — » s'ils
>   sont inconnus ; « aucun frag » si l'arme n'a aucun frag sur le périmètre ; rien sous Halo 5. Pas de carré de
>   couleur.
> - Légende en bas, centrée, sous un filet : « Touché », « Manqué » ; plus « ≈ estimé » si une ligne est
>   approximative. La même sur les deux titres.
> - Aide (i), Infinite : « Précision : touches sur tirs ; « Toutes armes » d'après le compteur du jeu. Frags à la
>   tête : part des frags de l'arme obtenus par un tir à la tête. Le jeu ne compte pas une balle à la tête sur un
>   bouclier intact. » Halo 5 : « Précision : touches sur tirs, d'après le compteur du jeu. »
>   Anglais : « Accuracy: hits over shots; "All weapons" comes from the game's counter. Headshot kills: share of the
>   weapon's kills scored with a headshot. The game does not count a headshot on an intact shield. » Halo 5 :
>   « Accuracy: hits over shots, from the game's counter. »

Anglais du petit texte : « headshot kills 79% », « no headshots », « headshot kills — », « no kills ». Légende :
« Hit », « Missed », « ≈ estimated ».

### 4.2 Vue du match

> - Film incomplet (`detail = incomplete`) : « Toutes armes » seule, puis un cadre en pointillé : « Le film de ce match
>   est incomplet : pas de détail par arme. La précision et les frags à la tête viennent du compteur du jeu. »
>   (en : « This match's film is incomplete: no per-weapon detail. Accuracy and headshot kills come from the game's
>   counter. »)
> - Film absent (`detail = unread`, D-20) : même forme, texte « Le film de ce match n'est pas lu : pas de détail par
>   arme. La précision et les frags à la tête viennent du compteur du jeu. » (en : « This match's film has not been
>   read: no per-weapon detail. Accuracy and headshot kills come from the game's counter. »)

Le reste de 4.2 est inchangé. « Toutes armes » porte ses frags à la tête dans les deux cas (D-12).

### 4.3 Sessions

Inchangé, avec ce rappel : la ligne « Toutes armes » d'une session compte tous ses matchs, film lu ou non, pour la
précision et pour les frags à la tête. Textes anglais : « Streets, Live Fire: incomplete film, counted in "All
weapons" only. » ; « 4 matches with an incomplete film, counted in "All weapons" only. » ; ligne grisée : « not used
in this session ».

### 4.4 Synthèse

Inchangé.

### 4.5 Escouade

Inchangé, avec cette précision : sur « Toutes armes », précision et frags à la tête de chaque joueur viennent du
compteur du jeu (`LoadMatchCounters`, B4.1 ter). Anglais : « weapon not used », « incomplete film », « 14 matches ».

### 4.6 Séries temporelles

> - Graphique ECharts (wrapper sous `components/charts/`) : un point par match ; précision à gauche (bleu), frags à la
>   tête en part des frags à droite (rose, axe secondaire) ; points de 4 px, lignes coupées où la valeur manque (pas
>   de jonction ; un match sans frag avec l'arme n'a pas de point à droite) ; graduations de 5 points de pourcentage à
>   gauche, l'axe droit aligné sur le même nombre de graduations ; une date « 14 oct. » environ tous les 8 points.
> - Arme jamais utilisée sur le périmètre : pas de courbe, texte « Arme non utilisée sur la période. » Arme sans tête
>   ou Halo 5 : pas d'axe droit ni de courbe rose, texte sous le graphique « Pas de frags à la tête avec cette arme. »
>   (Halo 5 : pas de texte).
> - Légende en bas : « Précision » (trait bleu), « Frags à la tête » (trait rose).

Anglais : « Weapon not used over the period. », « No headshot kills with this weapon. », « Accuracy », « Headshot
kills ».

### 4.7 Tendances

> Carte « Précision par arme », contexte « 12 derniers mois », placée juste après la matrice. Deux grilles
> (`Heatmap2DChart`, même mise en page que la matrice) : « Précision » puis « Frags à la tête, en part des frags »
> (absente sous Halo 5). Lignes : « Toutes armes » (en gras) puis les armes (D-13) ; une arme « sans tête » n'a pas de
> ligne dans la seconde grille. Colonnes : les 12 mois (nom court), un espace, les horizons de la matrice (365 j, 90 j,
> 30 j, 7 j). Case : valeur en pourcentage entier ; case vide hachurée avec un tiret. Légende : « Au-dessus de
> l'habitude », « En dessous », « Arme non utilisée ».

Anglais : « Accuracy by weapon », « Last 12 months », « Accuracy », « Headshot kills, as a share of kills », « Above
usual », « Below », « Weapon not used ».

### 4.8 Infobulles

| Cas | Texte |
|---|---|
| Arme, frags à la tête connus | `BR75 · 212 tirs` / `Précision 42,9 % (91 touches)` / `Frags à la tête 79 % (26 sur 33)` |
| Toutes armes | `Toutes armes · 1 840 tirs` / `Précision 41,2 % (758 touches)` / `Frags à la tête 27 % (31 sur 115)` |
| Approximative | deuxième ligne `Précision ≈ 46,4 % (390 touches)` |
| Arme sans tête | troisième ligne `Arme sans tir à la tête` |
| Aucun frag | troisième ligne `Aucun frag avec cette arme` |
| Frags à la tête inconnus | troisième ligne `Frags à la tête inconnus : film non lu` |
| Halo 5 | deux premières lignes seulement |
| Point de Séries | `14 oct. · Houseki · 212 tirs` / ligne Précision / ligne Frags à la tête |
| Case de Tendances, Précision | `BR75 · déc. 2026` / `Précision 42,9 % · 212 tirs` |
| Case de Tendances, Frags à la tête | `BR75 · déc. 2026` / `Frags à la tête 79 % · 33 frags` |
| Horizon comparé | ligne de plus : `Avant : 40,1 %` |
| Case vide | `BR75 · déc. 2026` / `Arme non utilisée`, ou `Aucun frag avec cette arme`, ou `Pas assez de matchs (3 sur 5)` |
| Ligne grisée | aucune infobulle |

Anglais (mêmes cas) : `BR75 · 212 shots` / `Accuracy 42.9% (91 hits)` / `Headshot kills 79% (26 of 33)` ;
`All weapons · 1,840 shots` / `Accuracy 41.2% (758 hits)` / `Headshot kills 27% (31 of 115)` ;
`Accuracy ≈ 46.4% (390 hits)` ; `Weapon cannot headshot` ; `No kills with this weapon` ;
`Headshot kills unknown: film not read` ; `Oct 14 · Houseki · 212 shots` ; `BR75 · Dec 2026` /
`Accuracy 42.9% · 212 shots` ; `Headshot kills 79% · 33 kills` ; `Before: 40.1%` ; `Weapon not used` ;
`Not enough matches (3 of 5)`. Tous les autres textes de la section 4 ont leur traduction anglaise dans le même lot
(règle 1 de `CLAUDE.md`), en orthographe américaine.

### 4.9 Tableau de conformité (lignes remplacées)

| # | Élément | Où | Preuve attendue |
|---|---|---|---|
| C3 | Barre : un segment touché de largeur = précision, fond = manqué | F1 | test des largeurs (cas 212 / 91) |
| C4 | Frags à la tête inconnus : petit texte « frags à la tête — », barre inchangée | F1 | test |
| C5 | Même barre pour une arme sans tête et sous Halo 5 ; petit texte « sans tête », rien sous Halo 5 | F1 | test |
| C6 | Valeur une décimale, « ≈ », petit texte des quatre états (part, sans tête, inconnus, aucun frag) | F1 | test |
| C7 | Légende : Touché, Manqué ; « ≈ estimé » seulement si besoin ; la même sous Halo 5 | F1 | test |
| C10 | Infobulles exactes (4.8), dont « 26 sur 33 » et « aucun frag » | F1, F3, F5 | tests de chaînes fr et en |

C20 devient : « Halo 5 sur chaque page : pas de frags à la tête, même légende Touché / Manqué ». Les autres lignes
(C1, C2, C8, C9, C11 à C19, C21, C22) sont inchangées ; C8 vérifie les textes d'aide de 4.1 ci-dessus.

### B1 — colonne `head_kills` du résumé S1 (Sonnet ; worktree `prec-donnees`)

> - [ ] B1.1 Migration `shared_match_kill_pairs_head_kills_v1`, ordre après la migration des résumés
>   (`steps_shared_kill_events_summaries.go`), sur les bases partagées de tous les titres : `addColumnIfMissing` de
>   `head_kills INTEGER` sur `match_kill_pairs`, puis recréation de `match_kill_pairs_latest` ; idempotente ;
>   instantané de schéma à jour (`schema_snapshot_test.go`) ; signature de vue du registre de compaction inchangée.
> - [ ] B1.2 `analysis/killsummary` : `Row.Headshot bool`, `Pair.HeadKills int` (compte des morts du groupe à
>   `Headshot` vrai) ; `Rev = "ks2"` ; test d'empreinte à jour. Les deux adaptateurs posent `Headshot` par
>   `killscope.IsHeadshotCategory` : les morts en mémoire (`killSummaryRowsOf`, champ `SourceCategory`) et la passe
>   relue en base (`kill_summaries_relecture.go`, colonne `source_category`) ; test de parité des deux adaptateurs.
> - [ ] B1.3 `insertKillPairRows` écrit `head_kills` : NULL quand la source du groupe n'est pas mesurée, le compte
>   sinon. Tests unitaires et d'intégration (NULL, 0, valeur, groupe qui mêle tête et corps) ; test d'injection
>   d'erreur de chaque écrivain tenu.
> - [ ] B1.4 Semis de démonstration (`ops/seed_demo_synthetic_shared.go`, `seed_demo_shared_tables.go`) : passe par
>   `insertKillSummaryRows`, colonne servie.
> - [ ] B1.5 ADR 0039 amendée (en anglais) : S1 porte `head_kills`, révision `ks2`, rattrapage au démarrage (B2).
>   Skill `db-schema` : colonne documentée.
>
> Gate B1 : gates communs (dont `-tags=integration` de `persist`, `migration`, `ops`) ; puis, sur une **copie** de la
> base partagée du poste, `go run ./cmd/levelup backfill-match-summaries --title halo_infinite` ; requêtes DuckDB (CLI
> 1.5.6, lecture seule) : jauge des résumés à rattraper = 0 ; Σ `head_kills` de `match_kill_pairs_latest` = nombre de
> morts `Headshot` de `match_kill_events_latest` (37 454 sur le parc du 2026-12-12) ; par (match, joueur), frags à la
> tête de S1 égaux à `match_participants.headshot_kills` sur au moins 99 % des paires, par mois de match ; la liste
> « sans tête » du seuil D-11 est écrite dans l'annexe (Needler, Bulldog, Rayon de Sentinelle, M41, Ravageur, Hydra,
> Marteau doivent y être ; BR75, MA40, Sidekick, S7, Bandit, Commando ne doivent pas y être). Écart = Découverte, pas
> de retouche du seuil sans le pilote.

### B2 — rattrapage des résumés au démarrage (Sonnet ; même worktree, après B1)

> - [ ] B2.1 La boucle de rattrapage de `cmd/levelup/cmd_backfill_match_summaries.go` (`rattraperResumes`) passe dans
>   un paquet que la commande et le serveur appellent (`sync/killsummaries.Catchup`, ou nom voisin relevé sur place) :
>   liste par `persist.PendingKillSummaryMatches`, écriture par `persist.PersistLatestKillPassSummaries`, par rafales
>   de 100 matchs sous `syncpkg.NewSharedWriterAcquirer`, jamais en continu. Reprenable par nature : un match réécrit
>   sort de la liste. Un échec se journalise (`slog.ErrorContext`) et laisse le match dans la liste.
> - [ ] B2.2 Tâche de fond `taskKillSummaries` (`cmd/server/background_tasks.go`, politique `exceptDemo`), lancée
>   depuis `cmd/server/boot_crons.go` après la tâche des révisions de notes. Elle ne bloque pas le démarrage et ne lit
>   aucun rejeu.
> - [ ] B2.3 Titres : tous ceux dont la base partagée porte le journal des morts (la révision est commune : Halo 5
>   est réécrit aussi). Profils `hosted`, `desktop` et `dev` ; jamais en `demo`.
> - [ ] B2.4 Tests : rien à rattraper = aucune écriture ; révision périmée = réécriture puis liste vide ; échec d'un
>   match = les autres passent, celui-là reste ; base sans journal = rien. Test d'intégration DuckDB.
> - [ ] B2.5 Durée du rattrapage mesurée sur la copie du poste (Infinite et Halo 5) et notée dans l'annexe.
>
> Revue adversariale B1 + B2 : inchangée (lentilles anti-ART et écrivain unique).

### B3 — calcul pur

> Entrées : lignes de précision par match, joueur et arme (match_id, xuid, weapon_key, shots, hits, approx,
> sufficient) ; frags par match, joueur et arme (match_id, xuid, weapon_key, kills, head_kills *int) ; compteurs du
> jeu par match et joueur (shots_fired, shots_hit, kills, headshot_kills) ; ensemble des armes à tête.
>
> - [ ] B3.1 `BuildBlock` : bloc d'un périmètre (D-12, D-13), états des frags à la tête (D-10), matchs incomplets,
>   `Detail`. Les règles du dépôt actuel restent : touches plafonnées aux tirs ligne par ligne (une ligne plafonnée
>   rend l'arme approximative), joueurs `sufficient` seulement pour les tirs, arme sans libellé écartée, classes sans
>   précision écartées (`domain.WeaponClassHasAccuracy`). Frags à la tête bornés par les frags, ligne par ligne. Le
>   quotient frags à la tête / frags existe déjà pour l'Explorateur (`analysis/explorer_target_stats.go`) : le
>   réutiliser ou l'extraire, pas de copie.
> - [ ] B3.2 `HeadCapableWeapons` : seuil D-11 sur des totaux (frags, frags à la tête) par clé du registre.
> - [ ] B3.3 `BuildSeries` : points par match pour Séries (3.2), arme choisie seulement.
> - [ ] B3.4 `BuildTrendsRows` : lignes de Tendances (D-13, D-16). La fonction vit dans `analysis/trends`, ou `trends`
>   exporte son cadre (mois, horizons, z) par une fonction ; pas de copie des seuils `minMatchesMonth` et
>   `minMatchesCompare`. Une case de frags à la tête sans aucun frag est vide.
> - [ ] B3.5 Tests de table : cas de la maquette revus (BR75 212 tirs / 91 touches, 33 frags dont 26 à la tête ;
>   Fiesta ; film incomplet ; arme sans tête ; arme sans frag ; frags à la tête inconnus ; Halo 5) ; sommes de touches
>   fractionnaires ; mois sous 5 matchs ; horizon sous 10 matchs.

### B4 — port et dépôt

> - [ ] B4.1 `port.WeaponAccuracyRow` gagne `WeaponKey string` (clé du registre, posée par `applyWeaponMeta`) ;
>   nouvelle méthode `LoadWeaponAccuracyByMatch` (lignes par match, même filtre, identifiants d'une même arme réunis
>   comme `LoadWeaponAccuracyAggregated`).
> - [ ] B4.1 bis Port neuf `port.WeaponHeadKillsRepository` : `LoadWeaponHeadKillsByMatch` (frags et frags à la tête
>   par match, joueur et clé du registre, filtre par matchs et par gamertag ou xuids) et `LoadWeaponHeadTotals` (totaux
>   par clé sur toute la base, pour D-11). Implémenté par `KillSourceWeaponKillsRepo` : lecture de
>   `match_kill_pairs_latest` seule, jamais du journal brut (aucune entrée ajoutée à l'allowlist de l'ADR 0039) ;
>   traduction de la source en clé en Go (`port.KillSourceClassifier`), jamais en SQL ; source sans clé écartée et
>   journalisée comme aujourd'hui. `LoadWeaponHeadTotals` lit toute la base : résultat mis en cache et invalidé au
>   sync, lecture inscrite aux exceptions I2 de l'ADR 0036.
> - [ ] B4.1 ter `LoadMatchCounters` : `shots_fired`, `shots_hit`, `kills`, `headshot_kills` de `match_participants`
>   par match et xuid, même filtre : source unique de « Toutes armes » pour les six pages (les lignes des services ne
>   portent pas toutes ces compteurs).
> - [ ] B4.2 Dépôts `platform/duckdb` : précision par `match_weapon_accuracy_latest` seule ; titre sans classificateur
>   de source ou sans source mesurée (Halo 5) : `ErrCapabilityNotSupported`, état `unavailable`. Tests sur DuckDB
>   `:memory:`.
> - [ ] B4.3 Capacité fine `film.weapon_head_kills` dans `config/titles/halo_infinite/mappings/capabilities.toml` et
>   `games/capabilities.go`. Elle décide `head_capable` du bloc côté Go ; le front lit `head_capable`, pas la capacité
>   (elle n'entre au bootstrap que si une page la lit).

### B5 (ajouts)

> - B5.1 Helper unique dans un paquet neuf `internal/service/weaponprecisionload` (ou équivalent), filtre par gamertag
>   ou par xuids, importé par `service` et `service/teammates` ; il charge précision, frags par arme et compteurs.
>   Tendances l'appelle depuis `trends_service_sources.go` avec sa dégradation `degrade`. Cinq appelants.
> - B5.2 Câblage du dépôt de précision, du dépôt des frags à la tête et du classificateur sur `NewMatchViewService`
>   (`registry_pages.go:93`) et `NewTrendsService` (`registry_trends.go:58`).

### Piste F (ajouts)

> - F1.4 Jetons `precision-hit` (segment touché, courbe de précision) et `precision-head` (courbe des frags à la tête
>   de Séries), ajoutés à `semantic-tokens.ts` et aux cinq palettes (`default`, `okabe-ito`, `cividis`, `tol-bright`,
>   `spartan`), une valeur par palette, la même dans les deux thèmes, contraste contrôlé sur carte claire et carte
>   sombre par un test sur le modèle de `combatStatTokens.test.ts`. Valeurs de départ de la palette par défaut :
>   `#2f6fe0` et `#c0267e`. Pas de jeton « inconnu ». Fond de piste : classe `bg-muted`.
> - F1.1 : « états C1 à C12 » inchangé ; le composant n'a plus de segment de tête ni de segment gris.
> - F3 : une clé de requête neuve (arme choisie) dans `lib/query/keys.ts`.
> - F5 : étendre `Heatmap2DChart` (infobulle de case vide confiée à `formatTooltip` quand la case porte un `detail` ;
>   graisse par ligne dans `HeatmapAxisTuning`) ; case vide en mode `hatched`. La matrice du haut ne change pas (D-4).
> - F6 : la capacité web `weapon_accuracy` ne se retire que si F2 a remplacé sa lecture (`SynthesisPage.tsx:173`).

### Sections 8 et 10

> - 8.4 Données du poste : démarrage du serveur de dev, rattrapage des résumés observé dans le journal, jauge des
>   résumés à rattraper à 0 ; requêtes de contrôle de B1 rejouées ; un profil Halo 5 contrôlé par l'API (pas de frags
>   à la tête, précision servie).
> - 8.10 Gestes de production : `levelup backfill-match-summaries --title <slug>` pour chaque titre, serveur arrêté,
>   au déploiement (séquence de l'ADR 0039 : la jauge doit valoir 0 avant de servir) ; à noter dans
>   `.ai/gestes_prod_8_3_0.md` avec la durée mesurée en B2.5. Sur le bureau, la tâche de démarrage le fait seule.

> Section 10, à la place des trois puces d'origine :
> - Taille de `precision_series` : tranchée, série de l'arme choisie seulement (3.2).
> - Le rattrapage réécrit les résumés de tous les titres au premier démarrage : durée mesurée en B2.5.
> - Avant le rattrapage, les frags à la tête par arme sont « inconnus » (jamais 0) ; « Toutes armes » est servi.

Section 11, découvertes à ajouter : identifiant du MA5K Avenger absent du registre (8 211 tirs sans ligne) ; Halo 5
porte `headshot_kills` au compteur (D-8 inchangée, décision du user).

## En bref

- Les frags à la tête par arme viennent du journal des morts déjà en base : 99,5 % d'accord avec l'API par (match, joueur), sur tous les mois depuis 2023, contre 85,4 % et rien avant mai 2025 pour `hits[]`.
- Coût : une colonne `head_kills` sur le résumé par match existant et un rattrapage en base seule ; la relecture des rejeux (7 min 49 s, 16 Go) et la colonne de `match_weapon_accuracy` disparaissent du plan.
- « Toutes armes » : frags à la tête et frags du compteur du jeu, sur tous les matchs, film lu ou non.
- La règle « sans tête » (au moins 0,5 % des frags et 5 frags à la tête) classe juste les treize armes des deux listes attendues, MA40 compris.

Décisions attendues :
- **Pilote : recopier la section « Corrections du plan après la décision E-1 » dans le plan** ; elle remplace les sections 1, 3 et 4, les items B1 à B4, et complète les sections 2, 8, 10, B5 et F.
- **Pilote : valider la colonne sur le résumé S1 et la montée de sa révision** (ADR 0039 amendée) plutôt qu'un lecteur du journal brut, que la garde interdit.
- **User : confirmer « Toutes armes » = frags à la tête sur tous les frags** (mêlée et grenades comprises), comme l'indicateur de l'Explorateur.
- **User : garder ou non Halo 5 sans frags à la tête** ; le compteur du jeu les porte, la décision D-8 les écarte.

## Étude du décodeur : touche à la tête sur bouclier plein (2026-12-12, close)

Faite dans une copie jetable du décodeur v1.11.2 (branche locale `etude/touche-tete`, jamais poussée, retirée ensuite),
comparée au décodeur de Jordan (`installation-08`, `origin/main` 8e9c2289, copie `third_party/film-decoder`).

- Vérifié : le modificateur de dégât (dix valeurs, dont `Headshot` et `HeadshotMultiplier`) est lu et publié des deux
  côtés ; notre code vient de la modification de Jordan. Aucun oubli de portage. Les quinze drapeaux d'un bit et les
  petits champs du message de dégât sont sautés des deux côtés, sans nom ; aucune trace de passthrough, région, os ou
  matériau chez Jordan. Sa scène 3D ne lit que `Headshot` sur les morts.
- Vérifié (36 films, 90 834 messages de dégât, champs sautés exposés) : `Headshot` est mortel à 99,9 % (1 157 sur
  1 158). Aucun champ ne sépare une touche à la tête sur bouclier plein ; le champ de 3 bits en `[+0x5c]` double la
  catégorie (1 158 sur 1 165), les autres sont au taux de base.
- Vérifié : `HeadshotMultiplier` (370 touches ; MA40, Fusil à choc, Bulldog, Needler) tombe sur des touches qui
  atteignent la vie (234 sur 234 bouclier tombé font baisser la vie ; 29 % tuent). Déduit : tête non mortelle une fois
  le bouclier percé ; contredit la lecture « pas une tête » de `concordance_categorie.md`, non tranché (hors de ce
  chantier).
- Conclusion : une touche à la tête sur bouclier plein n'est portée par aucun champ du film. Recherche close.
## Gate de B1 sur les données du poste (2026-12-12, pilote)

- Base sauvegardée avant (copie dans le scratchpad). CLI construite depuis `feat/precision-affichage-donnees` (e471ed9064),
  lancée depuis le clone principal, serveur de dev arrêté (le serveur du bureau tourne sur ses propres données).
- `backfill-weapon-accuracy --force` : 1 457 matchs écrits, 587 sans artefact, 6 sans bilan, 0 illisible, 0 échec, 3 min 18 s
  (vérifié). Migration 254 appliquée.
- Contrôles (vérifié, CLI 1.5.6 en lecture seule) : 84 269 lignes, 83 213 à têtes connues ; 0 ligne où les têtes dépassent
  les touches ; 0 doublon dans la vue `_latest` ; une seule révision `2026-12-12.1`.
- Têtes connues par mois de match : aucune avant novembre 2024 (2023-09, 2023-12, 2024-10 : 0) ; 2 sur 4 en 2024-11 ;
  toutes à partir de 2025-01 (D-10 tenue).
- Seuil D-11 corrigé (E-2 : au moins 0,05 % des touches et au moins 50 têtes), lignes suffisantes :
  à tête : BR75 (4,63 %), Sidekick (5,13 %), S7 (21,1 %), MA40 (0,059 %, 242 têtes, de justesse), et les armes à balle
  3,3 à 7,9 % (Bandit, Commando, Vestige, Déchiqueteur, Fusil traqueur, Empaleur, Fusil électrique) ;
  sans tête : Disrupteur (5 têtes, sous 50), et toutes les armes à 0 tête (Needler, Bulldog, Rayon de Sentinelle, M41,
  Ravageur, Hydra, Marteau, etc.). Conforme aux listes attendues (noms déduits : identifiants seuls en base, rapprochés de la table de l étape 0 par tirs et têtes). MA40 au ras du seuil : découverte, seuil inchangé.

> **Dépassé le 2026-12-12 (session « Headshot sur bouclier intact », non revérifié par le pilote)** : le message de dégât
> porte une zone du corps sur 4 bits que le décodeur v1.11.2 saute ; zone 3 = tête, concordante avec les frags à la tête
> (4 528 sur 4 529) et lisible sur bouclier actif (BR75 : 33 % des touches à la tête). La conclusion « recherche close »
> ci-dessus est caduque. Le décodeur publiera `hits[].zone`, `damage[].zone` et `shotStats[].weapons[].zones`.

## Liste figée des armes sans tête : mesure sur le parc du poste (2026-12-13)

Décision de l'utilisateur du 2026-12-13 : « on a assez de données pour la figer à ce stade ». La liste des armes sans tête ne se
calcule plus sur la base de chaque machine : elle est écrite dans `config/titles/halo_infinite/mappings/weapon_names.toml`, table
`[weapons_without_head]`. Une arme absente de la liste est à tête.

**Mesure (vérifié, CLI duckdb 1.5.6 en lecture seule, aucun serveur ne tenait la base)** : base
`data/titles/halo_infinite/warehouse/shared_matches_v2.duckdb`, vue `match_weapon_accuracy_latest`, lignes suffisantes aux têtes connues
(`sufficient` et `head_hits` non NULL, comme le faisait `LoadWeaponHeadTotals`), touches du bilan plafonnées aux tirs, identifiants d'une
même arme réunis par clé du registre (`weapon_ids` de `metadata.duckdb`). 84 269 lignes, 83 213 à têtes connues (même compte que le gate de B1).
Règle appliquée : à tête si au moins 50 têtes ET au moins 0,05 % de têtes dans les touches (règle E-2, retirée du code).

| Rang | Arme (clé du registre) | Touches | Têtes | Part | Verdict |
|---:|---|---:|---:|---:|---|
| 1 | BR75 (`hinf_br75`) | 273 487,8 | 12 658 | 4,628 % | à tête |
| 2 | Sidekick (`hinf_sidekick`) | 148 610,2 | 7 622 | 5,129 % | à tête |
| 3 | S7 Sniper (`hinf_s7_sniper`) | 12 262,9 | 2 587 | 21,096 % | à tête |
| 4 | Bandit (`hinf_bandit`) | 19 337,3 | 1 346 | 6,961 % | à tête |
| 5 | Carabine Vestige (`hinf_vestige_carbine`) | 10 085,9 | 552 | 5,473 % | à tête |
| 6 | VK78 Commando (`hinf_vk78_commando`) | 14 810,9 | 544 | 3,673 % | à tête |
| 7 | Fusil électrique (`hinf_shock_rifle`) | 8 965,0 | 326 | 3,636 % | à tête |
| 8 | Déchiqueteur (`hinf_mangler`) | 8 775,2 | 287 | 3,271 % | à tête |
| 9 | MA40 AR (`hinf_ma40_ar`) | 407 482,5 | 242 | 0,059 % | à tête, de justesse (seuil 0,05 %) |
| 10 | Fusil traqueur (`hinf_stalker_rifle`) | 5 980,0 | 127 | 2,124 % | à tête |
| 11 | Empaleur (`hinf_skewer`) | 1 791,3 | 74 | 4,131 % | à tête |
| 12 | Disrupteur (`hinf_disruptor`) | 16 642,0 | 5 | 0,030 % | sans tête (5 têtes, sous 50) |
| 13 | Rayon de Sentinelle (`hinf_sentinel_beam`) | 99 873,0 | 0 | 0 % | sans tête |
| 14 | Needler (`hinf_needler`) | 36 272,0 | 0 | 0 % | sans tête |
| 15 | Crémateur (`hinf_cindershot`) | 17 634,2 | 0 | 0 % | sans tête |
| 16 | Calcineur (`hinf_heatwave`) | 14 848,0 | 0 | 0 % | sans tête |
| 17 | Pistolet à plasma (`hinf_plasma_pistol`) | 11 416,9 | 0 | 0 % | sans tête |
| 18 | Ravageur (`hinf_ravager`) | 8 495,0 | 0 | 0 % | sans tête |
| 19 | M41 SPNKr (`hinf_m41_spnkr`) | 7 913,7 | 0 | 0 % | sans tête |
| 20 | Carabine à impulsion (`hinf_pulse_carbine`) | 6 746,7 | 0 | 0 % | sans tête |
| 21 | Marteau antigravité (`hinf_gravity_hammer`) | 6 448,6 | 0 | 0 % | sans tête |
| 22 | MA5K Avenger (identifiant de film `0xF5C335DFE7232C0B`, non rattaché au registre) | 3 095,3 | 0 | 0 % | à tête par décision du 2026-12-13 (voir plus bas) |
| 23 | CQS48 Bulldog (`hinf_cqs48_bulldog`) | 2 513,0 | 0 | 0 % | sans tête |
| 24 | Hydra (`hinf_hydra`) | 2 277,9 | 0 | 0 % | sans tête |
| 25 | SPNKr à combustible (`hinf_fuel_rod_spnkr`) | 1 947,9 | 0 | 0 % | sans tête |
| 26 | Mutilateur (`hinf_mutilator`) | 753,0 | 0 | 0 % | sans tête |

Autres identifiants vus, sans nom ni rattachement au registre, 0 tête chacun (138,5 à 0 touche ; 18 identifiants) : jamais affichés
(un libellé est requis), non listés. L'Avenger a aussi une ligne sous sa clé de registre `hinf_ma5k_avenger` (une seule ligne, insuffisante) :
elle est dans la liste pour que l'arme reste « sans tête » quel que soit l'identifiant que le film lui donne.

**Écart à la liste de la section « Gate de B1 sur les données du poste »** : aucun sur le verdict. Mêmes 11 armes à tête (BR75, Sidekick,
S7, MA40 de justesse, Bandit, Commando, Vestige, Déchiqueteur, Fusil traqueur, Empaleur, Fusil électrique) ; mêmes sans tête cités
(Disrupteur à 5 têtes, Needler, Bulldog, Rayon de Sentinelle, M41, Ravageur, Hydra, Marteau). Trois précisions : la fourchette « 3,3 à 7,9 % »
des armes à balle de B1 est en réalité 2,1 à 7,0 % (Fusil traqueur 2,1 %, Empaleur 4,1 %, Bandit 7,0 %) ; l'« etc. » de B1 couvre
Crémateur, Calcineur, Pistolet à plasma, Carabine à impulsion, SPNKr à combustible, Mutilateur et l'Avenger, tous sans tête ; le Pistolet à
plasma a 0 tête, non 1. La section « 5. Armes sans tête » plus haut, sur les frags à la tête, reste obsolète.

**Contrôle de non-régression (vérifié, même base)** : pour chaque clé vue sur le parc, verdict de l'ancienne règle comparé à « absente de la
liste figée » : 0 écart sur les 26 armes ci-dessus ; 18 écarts, tous sur des identifiants de film sans nom (jamais affichés), qui entrent
désormais dans la base du total des armes à tête (369 touches sur 910 000 environ : la part du total ne bouge pas à l'arrondi).

**Faiblesse de la mesure, à rouvrir avec un parc plus grand** : l'Avenger (3 095 touches, 0 tête) et le Mutilateur (753 touches) sont
sans tête faute de têtes vues, non par preuve ; le MA40, du même type que l'Avenger, a 242 têtes sur 407 000 touches. Si l'Avenger prend
des têtes sur un parc plus grand, le retirer de la liste.

**Avenger retiré de la liste (2026-12-13)** : l'utilisateur confirme que c'est une mitraillette, donc que des têtes sont possibles
(mécanique de jeu). Les données sont compatibles : au taux du MA40 (0,059 %), 1,8 tête est attendue sur 3 095 touches, et en voir 0 est
banal (probabilité environ 16 %). Ses deux clés (`hinf_ma5k_avenger` et `0xF5C335DFE7232C0B`) quittent `[weapons_without_head]` : sa
part de tête s'affiche (0 % aujourd'hui) et ses touches entrent dans la base du total des armes à tête. Le Mutilateur reste sans tête :
arme à projectiles explosifs, comme le M41, le Crémateur et l'Hydra, tous à 0 tête sur des milliers de touches.
