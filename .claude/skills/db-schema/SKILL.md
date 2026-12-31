---
name: db-schema
description: Schéma DuckDB de LevelUp (bases par titre, tables et colonnes, tables append-only et vues `_latest`, règles de connexion mono-process). À invoquer avant d'écrire ou de modifier une requête, une migration ou un persister DuckDB, ou de lire une table d'une base partagée, joueur ou metadata.
---

# Skill : db-schema — Schéma DuckDB LevelUp

## Structure des chemins — multi-titres

Tous les chemins passent par `PathResolver` (`internal/domain/title/registry.go`).
**Ne jamais construire de chemin manuellement** avec `filepath.Join(repoRoot, "data", ...)`.

```go
// Correct
paths.SharedDBPath(titleSlug)         // data/titles/halo_infinite/warehouse/shared_matches_v2.duckdb
paths.MetadataDBPath(titleSlug)       // data/titles/halo_infinite/warehouse/metadata.duckdb
paths.PlayerDBPath(titleSlug, gt)     // data/titles/halo_infinite/players/Chocoboflor/stats.duckdb
paths.GlobalXuidAliasesDBPath()       // data/global/xbox_aliases.duckdb (P5, ADR 0008 — global Microsoft)

// Interdit
filepath.Join(repoRoot, "data", "warehouse", "shared_matches_v2.duckdb")
```

## Quelle DB contient quoi ?

| DB | Chemin résolu | Contenu |
|---|---|---|
| `shared_matches_v2.duckdb` | `data/titles/{slug}/warehouse/` | Stats matchs de TOUS les joueurs, journal des morts, tables dérivées du film |
| `metadata.duckdb` | `data/titles/{slug}/warehouse/` | Référentiels (modes, armes, rangs, médailles) et tous les noms par langue |
| `shared_pve.duckdb` | `data/titles/{slug}/warehouse/` | Stats Firefight (Halo Infinite seul) |
| `shared_social.duckdb` | `data/titles/{slug}/warehouse/` | Médias, likes, favoris, notifications, records, escouades, prestige |
| `stats.duckdb` | `data/titles/{slug}/players/{gamertag}/` | Enrichissements individuels uniquement |
| `xbox_aliases.duckdb` | `data/global/` | **Global** — mapping xuid→gamertag Xbox Services (P5, ADR 0008) |

## shared_matches_v2.duckdb

Une ligne par table. Les colonnes listées sont les colonnes clés, pas le DDL complet
(le DDL fait foi : `internal/games/halo_infinite/migrations/steps_shared_*.go` et
`internal/migration/steps_shared_*.go`).

| Table | Colonnes clés | Lecture |
|---|---|---|
| `match_registry` | `match_id`, `start_time`, `end_time`, `start_time_utc`, `map_id`, `pair_name`, `playlist_id`, `mode_category`, `is_ranked`, `team_0_score`, `team_1_score`, `team_0_rounds_won`, `team_1_rounds_won`, `rounds_total` | 1 ligne par match unique ; voir les deux sections ci-dessous |
| `match_participants` | `match_id`, `xuid`, `gamertag`, `outcome` (1=Tie, 2=Win, 3=Loss, 4=DNF), `kills`, `deaths`, `assists`, `shots_fired`, `shots_hit`, `damage_dealt`, `damage_taken`, `team_mmr`, `enemy_mmr`, `team_id`, `rank` | PK `(match_id, xuid)` ; ne pas citer de nombre de colonnes (il bouge) |
| `medals_earned` | `match_id`, `xuid`, `medal_name_id`, `count`, `created_at` | |
| `highlight_events` | `id`, `match_id`, `event_type`, `time_ms`, `xuid`, `type_hint`, `raw_json` | |
| `killer_victim_pairs` | `match_id`, `killer_xuid`, `killer_gamertag`, `victim_xuid`, `victim_gamertag`, `kill_count`, `time_ms`, `is_validated`, `created_at` | pas d'arme ici : elle est dans `weapon_kills` |
| `xuid_aliases` | `xuid`, `gamertag`, `last_seen`, `source`, `updated_at` | |
| `weapon_kills` | un frag par ligne, `weapon_id` (UBIGINT) | append-only ; lecture par la vue `v_weapon_kills` (exception : pas de suffixe `_latest`) |
| `match_kill_events` | `match_id`, `decode_pass`, `decoder_rev`, `written_at`, `publishable`, `time_ms`, `victim_xuid`/`victim_gamertag`, `feed_killer_xuid`/`feed_killer_gamertag`, `assist_xuid`/`assist_gamertag`, `assist_known`, `source_tag`, `source_category` | append-only ; `match_kill_events_latest` |
| `kill_positions` | `match_id`, `decode_pass`, `killer_xuid`, `time_ms`, `killer_x/y/z`, `victim_x/y/z` | append-only ; `kill_positions_latest` |
| `kill_openings` | `match_id`, `decode_pass`, `killer_xuid`, `time_ms`, `killer_x`, `victim_x`, `written_at` | append-only ; `kill_openings_latest` |
| `match_lives` | `match_id`, `decode_pass`, `decoder_rev`, `written_at`, `xuid`, `start_ms`, `end_ms`, `end_cause`, `named_by` | une ligne par vie nommée ; `match_lives_latest` |
| `match_death_context` | `match_id`, `decode_pass`, `victim_xuid`, `time_ms`, `nearest_teammate_m`, `teammates_visible`, `teammates_waiting`, `teammates_out_of_sight`, `teammates_left`, `teammates_total` | une ligne par mort ; `match_death_context_latest` |
| `match_life_placement`, `match_death_mates`, `match_vehicle_takes`, `match_lead_share`, `match_role_timeline` | voir les sections dédiées plus bas | `<table>_latest` |
| `match_kill_heads`, `match_kill_pairs`, `match_assist_pairs` | voir la section ADR 0039 plus bas | `<table>_latest` |
| `match_objective_stats`, `match_usage_films`, `match_usage_players`, `match_weapon_shots`, `match_player_positions`, `match_bomb_stats`, `match_flag_grabs_net`, `match_pad_pickups_by_tier` | tables dérivées (objectifs, usages, tirs, positions) | `<table>_latest` |

Vues : `v_match_full` (`SELECT mr.*`, voir le piège ci-dessous), `mv_player_matches` (registre x
participants), `v_gamertag_lookup` (ne jamais l'employer dans une lecture de page, ADR 0036 ;
fragment de définition dans `platform/duckdb/sqlfrag/identity.go`).

**Lectures de page (ADR 0036)** : ni `v_gamertag_lookup` ni fenêtre `_latest` non bornée dans une
lecture de page. Tout filtre ou tri temporel passe par le fragment partagé de
`platform/duckdb/sqlfrag` (`COALESCE(x.start_time_utc, x.start_time AT TIME ZONE 'UTC')`), jamais
par `start_time` brut.

### match_registry — score et manches, catégorie de mode, piège des vues

**Score et manches** : `team_0_score` / `team_1_score` = score du mode AFFICHÉ par le jeu
(`CoreStats.Score`). `team_0_rounds_won` / `team_1_rounds_won` / `rounds_total` = les MANCHES
(ADR 0032, 2026-08-29). Sur un mode qui se décide aux manches, le score est un CUMUL DE POINTS
qui peut donner la victoire au camp qui en a le moins : lire les manches, via
`analysis.ReadTeamScore` (jamais une comparaison de score à la main). `rounds_total` est le MAX
des deux camps. NULL = inconnu (ligne antérieure au backfill, FFA, titre sans la donnée) → on
retombe sur les points. Rattrapage : `cmd/backfill-team-rounds`.

**Catégorie de mode** : `mode_category` se déduit de `pair_name` par UNE règle,
`modelabel.InferCategory` (`internal/analysis/modelabel/category.go`) ; elle est écrite à
l'insertion (`sync.ExtractRegistry` puis `EnrichRegistryFromMetadata`) et réécrite avec le nom
de paire quand celui-ci se résout plus tard (`persist.RegistryNamesPersister`). La colonne n'est
PAS indexée (migration `shared_recompute_mode_category_v1`) : ne jamais lui reposer d'index. Une
valeur vide/NULL = titre qui ne la renseigne pas, jamais réécrite. Les filtres de l'interface
filtrent sur `pair_name` (préfixes), pas sur la colonne.

**Piège des vues** : `v_match_full` est un `SELECT mr.*` — DuckDB FIGE l'étoile à la création.
Toute colonne ajoutée à `match_registry` ET lue par cette vue exige un second step de migration
qui recrée la vue (modèle : `refresh_views_after_team_rounds`).

### match_life_placement — placement et rendement de chaque vie (append-only, 2026-09-29)
Écrite AU SYNC par le collecteur de kills (`sync/killcollector/placement_des_vies.go`, persister
`persist/life_placement_persister.go`), après `match_lives`, une ligne par vie nommée — clé de
la vie `(match_id, xuid, start_ms)`, la même que `match_lives`, horloge du MATCH.
Colonnes : `id`, `match_id`, `decode_pass`, `decoder_rev` (= `killcollector.PlacementRev`),
`written_at`, `xuid`, `start_ms`, `end_ms`, `duration_ms`, `measured_ms`, `median_m` (NULL = vie
non mesurée, moins de 2 000 ms mesurées), `beyond_ms` et `radar_m` (NULL ensemble = variante
sans portée de radar connue), `carrier_ms`, `team_down_ms`, `unplaced_ms`,
`teammate_unplaced_ms` (cumuls des causes d'exclusion, grille de 100 ms bornes incluses),
`kills` (frags publiables contre l'autre camp rattachés à la vie).
**Lecture : vue `match_life_placement_latest` UNIQUEMENT** (dernière passe ENTIÈRE par match,
`decode_pass`). Plan : `.ai/archive/V7.5/PLAN_EMPRISE_VIES_2026-09-28.md`.

### match_death_mates — état et position de chaque coéquipier à l'instant d'une mort (append-only, 2026-10-14)
Écrite AU REJEU DES FILMS par la passe d'isolement (`sync/killcollector/isolation_facts.go`,
persister `persist/lives_mates_persister.go`), dans la MÊME transaction et sous la MÊME
`decode_pass` que `match_lives` et `match_death_context` ; migration `shared_match_death_mates_v1`.
Une ligne par (mort, coéquipier de la victime) : `id`, `match_id`, `decode_pass`, `decoder_rev`
(= `IsolationDecoderRev`), `written_at`, `victim_xuid`, `time_ms` (clé de la mort dans
`match_kill_events`), `mate_xuid`, `state` (`visible` | `waiting` | `out_of_sight`), `x`, `y`,
`distance_m` (NULL ensemble hors de l'état `visible`). Index
`(match_id, victim_xuid, time_ms, written_at)`.
Invariants validés avant écriture (`validateMates`) : somme des lignes d'une mort =
`teammates_total`, comptes par état = colonnes de `match_death_context`, état visible <=> x/y/
distance, `nearest_teammate_m` = min des distances visibles. UN refus fait perdre au match la
passe entière (`match_lives` et `match_death_context` compris) : choix assumé.
**Lecture : vue `match_death_mates_latest` UNIQUEMENT** (dernière passe ENTIÈRE par match). Les
bots n'y figurent pas (équipes indexées par xuid). Le nom vient de `match_participants`, sinon de
`xuid_aliases` (92 % des participants n'ont pas de gamertag). Plan :
`.ai/archive/V7.5/PLAN_TACTIQUE_COEQUIPIERS_2026-10-14.md`.

### match_vehicle_takes — ressource véhicules de l'Emprise (append-only, 2026-09-30)
Écrite par la dérivation post-rangement `sync/replayartifacts/vehicletakes.go` (famille de
`Deriver`, gate `film.vehicle_usage`) et par `levelup backfill-vehicle-takes`, depuis le calque
véhicules de l'artefact (`vehicles[].rides[]`, schéma >= 67, projection pure
`replay.ProjectVehicleTakes`). Persister `persist/vehicle_takes_persister.go` (INSERT-only, une
transaction par passe). Plan : `.ai/archive/V7.5/PLAN_EMPRISE_VEHICULES_2026-09-28.md`.
Deux natures de ligne (`row_kind`) dans UNE passe (`decode_pass`) :
- `take` : une ligne par `(camp, xuid, family)` — `takes`, `aboard_ms`, `episodes`, dont
  `proximity_episodes`, `frags` = frags de classe engin (véhicule/tourelle) tombés PENDANT un
  épisode de ce joueur sur cette famille (numérateur du rendement). `family` = clé de châssis
  ou `unknown`.
- `match` : UNE ligne par passe (`camp` -1, `xuid` et `family` vides), écrite MÊME sans prise : elle
  fait retenir la passe entière par la vue et sépare « zéro mesuré » de « non mesuré ».
Colonnes de COUVERTURE, recopiées sur chaque ligne de la passe : `measured` / `unmeasured_reason` /
`doc_schema` (artefact sans occupation lue, raisons `schema_before_67`,
`vehicles_not_scanned`, `frame_interval_missing`), `episodes_read` / `episodes_unnamed` (épisodes
sans xuid) / `episodes_no_camp`, `frags_read` / `frags_reason` (`no_kill_source`,
`no_classifier`, `origin_missing`, `takes_not_measured`), `frags_total` / `frags_unmatched`.
Les frags viennent de `match_kill_events_latest` (source mesurée, tueur du kill-feed), classés par
`KillSourceClassifier` + `weapons.ClassesByKey` + `domain.IsEngineFragClass` (une seule définition),
puis joints aux épisodes par `replay.PairVehicleFrags` (brique décodeur).
**Lecture : vue `match_vehicle_takes_latest` UNIQUEMENT** (dernière passe ENTIÈRE par match).

### match_lead_share — Mainmise : temps en tête du score (append-only, 2026-11-11)
Écrite par la dérivation post-rangement `sync/replayartifacts/leadshare.go` (famille de `Deriver`,
gate `film.lead_share`) et par `levelup backfill-lead-share`, depuis la courbe de score de
l'artefact (`scoreTimeline.teams[].total`), calcul pur `analysis/leadshare` (une seule définition du
meneur, partagée avec le web par `testdata/meneur_cas.json`). Persister `persist/lead_share_persister.go`
(INSERT-only, une transaction par passe). Deux natures de ligne (`row_kind`) dans UNE passe
(`decode_pass`) :
- `camp` : une ligne par camp publié, `camp` = identifiant d'équipe du registre, `lead_ms` = temps
  passé SEUL en tête (partie jouée) ;
- `match` : UNE ligne par passe (`camp` -1), écrite MÊME refusée : elle porte « non mesuré » et sa
  raison (`unmeasured_reason` : `mode_events`, `score_missing`, `score_not_covered`, `score_truncated`,
  `clock_origin_missing`, `clock_step_missing`, `kickoff_unmeasured`, `duration_unknown`,
  `window_incoherent`, `team_unresolved`, `single_camp`).
Colonnes du match recopiées sur chaque ligne : `measured`, `unmeasured_reason`, `doc_schema`,
`measured_ms` (durée jouée), `tie_ms` (sans meneur), `lead_changes`, `silent_camps` (camps du roster
sans série de score : ils concourent à zéro, ne mènent jamais). Invariant d'une passe mesurée :
`tie_ms + somme(lead_ms) = measured_ms`. La part = `lead_ms / measured_ms` (fraction 0..1, ADR 0006) ;
un camp muet que le roster désigne porte sa propre ligne de camp à `lead_ms = 0` (part nulle mesurée), et un camp SANS ligne ne se lit pas : le compte `silent_camps` seul ne prouve pas qu'un identifiant est au match. `lead_changes` = retournements de la fenêtre jouée. Un match non mesuré n'entre ni au
numérateur ni au dénominateur d'une moyenne. **Lecture : vue `match_lead_share_latest` UNIQUEMENT.**

### match_role_timeline — rôles MVP et LVP dans le temps (append-only, 2026-12-06)
Écrite par la dérivation post-rangement `sync/replayartifacts/roles.go` (famille de `Deriver`, gate
`film.role_timeline`) et par `levelup backfill-role-timeline` (reprise quand `calc_rev` diffère de
`roletimeline.Rev`). Un match sans artefact n'a aucune ligne.
Calcul pur `analysis/roletimeline` : par tranche de 30 s de la partie jouée (fenêtre de la Mainmise), le
calcul du badge de fin de match (`analysis.ComputeMVPLVP`, inchangé) appliqué aux cumuls depuis le coup
d'envoi ; la dernière tranche lit le tableau final et égale le badge. Dégâts et précision sont estimés par
les événements du film puis recalés sur le tableau final. Persister `persist/role_timeline_persister.go`
(INSERT-only, une transaction par passe, `ValidateRoleTimelineBatch` avant). Trois natures de ligne
(`row_kind`) dans UNE passe (`decode_pass`) :
- `match` : UNE ligne par passe, écrite MÊME refusée (`unmeasured_reason` : raisons de la Mainmise pour la
  fenêtre, plus `players_unnamed`, `too_few_players`) ;
- `player` : une ligne par joueur classé, `xuid`, `mvp_ms`, `lvp_ms`, `ranked_ms` (temps classé),
  `joined_ms` (entrée au classement) ;
- `slice` : une ligne par tranche, `slice_index`, `start_ms`, `end_ms` (axe du match depuis le coup
  d'envoi), `mvp_xuid`, `lvp_xuid` (NULL = aucun titulaire).
Colonnes de la passe recopiées sur chaque ligne : `measured`, `unmeasured_reason`, `doc_schema`,
`calc_rev` (`roletimeline.Rev`, clé du rattrapage), `slice_ms`, `measured_ms`, `estimated`. Invariant :
`mvp_ms + lvp_ms <= ranked_ms <= measured_ms`, temps de rôle = somme des tranches. Part = `mvp_ms /
ranked_ms` (fraction 0..1, ADR 0006 ; sur plusieurs matchs, somme des durées sur somme des `ranked_ms`) ;
`measured_ms` n'est jamais un dénominateur de part. Un match non mesuré n'entre dans aucune part. Lecteur :
`platform/duckdb.RoleTimelineRepo` derrière `port.RoleTimelineRepository`. **Lecture : vue
`match_role_timeline_latest` UNIQUEMENT.**

### match_weapon_accuracy — précision par arme lue du film, avec les zones touchées (append-only, 2026-12-12 ; zones 2026-12-13)
Écrite par la dérivation post-rangement `sync/replayartifacts/weaponaccuracy.go` (+ `weaponaccuracy_zones.go`) et par `levelup backfill-weapon-accuracy`,
depuis le bilan `shotStats[].weapons[]` du document de rejeu (`hits[]` n'est plus lu). Une ligne par (match, joueur humain, arme) et par passe
(`decode_pass`) : `shots`, `hits` (au centième), `shots_approx`, `hits_approx`, `sufficient`, `doc_schema`, `projection_rev`, puis huit colonnes
`DOUBLE` NULLABLES de zones (migration `shared_match_weapon_accuracy_zones_v1`) :
- `zone_head`, `zone_chest`, `zone_pelvis`, `zone_left_arm`, `zone_right_arm`, `zone_left_leg`, `zone_right_leg`, `zone_unknown` : touches de la
  ligne par zone du corps de la cible (gauche et droite = celles de la cible), valeurs brutes du bilan du décodeur, non plafonnées comme `hits` ;
  `zone_unknown` = touches sans zone. **NULL sur les huit = zones inconnues**, jamais 0 : document d'un schéma < 156 (`replayartifacts.SchemaZonesMin`),
  film sans aucune zone nommée dans le match, ligne dont la somme s'écarte de `hits` de plus de 0,05, titre sans la capability fine
  `film.weapon_hit_zones`, ou ligne d'avant les colonnes. Connues, la somme des huit = `hits` à 0,05 près (le persister refuse une passe dont une
  ligne dépasse). Un match est aux zones connues pour toutes ses lignes ou pour aucune. Une part de zone se divise par les touches du BILAN.
- `projection_rev VARCHAR` : révision de la projection (`analysis/weaponprecision.ProjectionRev`) ; NULL = passe d'avant la colonne.
  Le rattrapage au démarrage saute un match dont la dernière passe la porte ; la révision de la dernière passe complète est rangée dans
  le `sync_meta` partagé sous la clé `weapon_accuracy_revision` (`weaponprecision.SyncMetaKey`), comparée par « différent » au démarrage.
  Un rejeu d'un schéma < 156 n'écrit aucune passe au rattrapage (compté `OldSchema`) : ses lignes restent « zones inconnues » jusqu'à sa régénération.
- **`head_hits INTEGER` : SANS ÉCRIVAIN NI LECTEUR depuis 2026-12** (ancienne catégorie `Headshot` ; la tête est désormais `zone_head`, qui vaut environ
  8,5 fois la catégorie). La colonne reste en base (DuckDB 1.5.6 refuse `DROP COLUMN` sur une table à index) : ne pas la lire, ne pas l'écrire, ne
  jamais la mêler aux zones.
La liste figée des armes sans tête de `weapon_names.toml` est retirée : chaque arme montre la part mesurée de ses zones.
**Lecture : vue `match_weapon_accuracy_latest` UNIQUEMENT** (dernière passe ENTIÈRE par match ; la vue est recréée par chaque migration qui ajoute
des colonnes, DuckDB fige son `SELECT *`). Le lecteur filtre `sufficient`.

### match_usage_players / match_usage_films — mesures de LevelUp sur le film et vue `v_medals_earned`
Trois colonnes NULLABLES de `match_usage_players` (NULL = non mesuré, distinct de zéro) : `shield_breaks`,
`shield_recharges` (cycles de bouclier, `analysis/shieldcycle`) et `revenge_kills` (vengeances,
`analysis/revenge`). La révision de leur calcul est `match_usage_films.levelup_rev`
(`replayartifacts.UsageLevelUpRev`, comparée par `levelup backfill-usage-summary` en plus de `summary_rev`).
Un calcul unique, `replayartifacts.AttacherMesuresLevelUp`, sert le fil de l'eau et le rattrapage ; le persister
les range avec la passe (`persist.UsageLevelUp`). Lecture : `match_usage_players_latest` / `match_usage_films_latest`.
Deux colonnes NULLABLES SANS ÉCRIVAIN NI LECTEUR (`shared_match_usage_perfect_v1`) : `match_usage_players.perfect_kills` et
`match_usage_films.perfect_read`. Elles ont porté des éliminations parfaites tirées du film ; la règle est désormais que les
éliminations parfaites viennent de `medals_earned` seul (badge MVP / LVP, tableau final, dernière tranche des rôles : tout lit la
même source, `perfectKillMedalInClause`). Les colonnes restent en base (DuckDB refuse `DROP COLUMN` avec clé primaire et index) :
ne pas les lire, ne pas les écrire (précédent : `t0_quality`, `film_match_start_ms`, ADR 0050).

Deux colonnes NULLABLES de plus (profil Ascension, mesures sous garde-fou de validité, `shared_match_usage_duel_v1`) : `match_usage_players.lost_duel_shield` (bouclier moyen au début des duels perdus du match, `analysis/duelfacts`) et `isolated_kill_share` (part des frags faits sans coéquipier visible à portée de radar). NULL = non mesuré ; révision du calcul `UsageLevelUpRev` (lu4), rattrapage `levelup backfill-usage-summary`. Lues par la famille `usage` de `platform/duckdb/profilerepo`.

Les médailles custom dérivées du film (Vengeur `9000000001`, Cible difficile `9000000002`) ne s'écrivent PAS dans
`medals_earned`. **Les lecteurs d'affichage des médailles lisent la vue `v_medals_earned`** (match_id, xuid,
medal_name_id, count), qui fusionne `medals_earned` et ces colonnes : Vengeur dérivé remplace les lignes héritées
dès que le match porte une valeur dérivée, Cible difficile = `shield_recharges` > 0. La table brute reste réservée à
la liste fermée et datée de `archlint/medals_earned_lecture_brute_test.go` (ingestion, validation, transfert,
éliminations parfaites, notification « première médaille », valeur d'exploit).

### match_kill_heads / match_kill_pairs / match_assist_pairs — résumés par match du journal des morts (append-only, ADR 0039, 2026-10-21)
Écrits DANS LA TRANSACTION de chaque passe de `match_kill_events`, au même horodatage, par
`persist.insertKillSummaryRows` (appelée par `insertKillEventRows` ; passes relues en base :
`persist.PersistLatestKillPassSummaries`), calcul pur `analysis/killsummary` (révision
`killsummary.Rev`, empreinte figée par son `rev_test.go`). Colonnes communes : `id`, `match_id`,
`summary_pass` (génération), `summary_rev`, `src_decode_pass`, `written_at`.
- S0 `match_kill_heads` (une ligne par match et génération) : `publishable`, `n_rows`,
  `n_assist_known`, `n_killer_xuid`, `n_src_killer`.
- S1 `match_kill_pairs` (`feed_killer_xuid`, `victim_xuid`, `source_tag`, NULL gardés) : `kills`.
- S2 `match_assist_pairs` (passe publiable, assistant connu ; `assist_xuid`, `assist_gamertag`,
  `feed_killer_xuid`, `feed_killer_gamertag`, `victim_xuid` seulement si assistant et tueur sans
  xuid) : `n`, `n_stolen`, `sum_assist_pct`, `n_assist_pct`, `n_low`, `n_mid`, `n_high`.
**Lecture : vues `_latest` UNIQUEMENT.** La tête décide la génération ; S1/S2 s'y joignent et
exposent son `publishable`. Lecteurs de production : `platform/duckdb/home_repo_assisted_frags.go`
(frags assistés), `coordination_repo.go`, `killsource_*_repo.go`.

## metadata.duckdb

**Textes par langue (ADR 0040 D-5, D-13, D-15)** : un nom ou une description affichable n'est JAMAIS une
colonne `_fr` / `_en` neuve : c'est une ligne par (identifiant, langue). Lecture = charger TOUTES les
langues (`LoadAssetNames` / `LoadAssetTexts`, `assetNameTexts`) puis choisir par `i18n.Text.Pick(loc)`
(langue demandée, sinon `en`), jamais un `COALESCE` croisé fr/en en SQL. Écriture = `UpsertAssetTexts`
(admin, seeds) ; une langue de plus est un jeu de lignes de plus.

| Table | Clé | Description |
|---|---|---|
| `asset_translations` | `(asset_id, asset_type, lang)` | `name`, `description` par langue ; `lang` = étiquette Halo (`fr-FR`, `en-US`, …, `i18n.HaloTags`). `asset_type` : `map`, `playlist`, `pair`, `game_variant` (API Discovery, `levelup populate-assets`) ; `achievement`, `achievement_locked` (texte verrouillé dans `name`), `milestone` (nom = titre, description = condition), `citation` (clé `citation_name_norm`), `challenge_template`, `preset_arc` ; Halo 5 : `commendation`, `team_color` |
| `medal_translations` | `(medal_name_id, lang)` | Nom et description de médaille |
| `career_ranks` | `rank_id` | Paliers ; `title_en` / `subtitle_en` = source anglaise unique (clé technique) ; noms par langue : `career_rank_translations` `(rank_id, lang, title, subtitle, tier)` |
| `citation_mappings` | `citation_name_norm` | Mapping médaille→citation, sans colonne de texte |
| `challenge_template`, `preset_arc` (+ `preset_arc_step`) | `id` | Modèles de défi et arcs préréglés, sans colonne de texte |
| `medal_definitions`, `milestone_catalog`, `xbox_achievement_definitions` (Halo 5 : `commendation_definitions`, `team_colors`) | id | Définitions sans colonne de texte (les noms sont dans `medal_translations` / `asset_translations`) |
| `mode_name_tr` | `(mode_en, lang, name)` | Traductions des noms de modes (`mode_en` = nom anglais du mode, la clé) |
| `weapon_name_labels` | `(title_slug, weapon_key, lang, name)` | Noms d'armes curés (`config/titles/{slug}/mappings/weapon_names.toml`) ; `lang` = code de langue de `config/locales.toml` |
| `weapon_label_names` | `(weapon_id, lang, name)` | Noms par weapon_id filmshell (ids sans `weapon_key`) ; le nom `en` pilote l'URL d'image |
| `weapon_labels` | `weapon_id` (UBIGINT) | Colonnes non textuelles seulement |

Registre de la base PARTAGÉE : `match_registry` garde `map_name`, `pair_name`, `playlist_name`,
`game_variant_name` et les colonnes `map_name_fr`, `pair_name_fr`, `playlist_name_fr` (décision : non
migrées) ; elles se lisent comme la valeur de registre de la langue par défaut, jamais comme « le français ».
Un titre dont le registre ne nomme rien (Halo 5) est complété depuis `asset_translations`, langue de repli
comprise.

## shared_pve.duckdb

| Table | Colonnes clés | Lecture |
|---|---|---|
| `pve_match_stats` | `match_id`, `xuid`, `waves_completed`, `boss_kills`, `grunt_kills`, `elite_kills`, `jackal_kills`, `brute_kills`, `hunter_kills`, `skimmer_kills`, `crawler_kills`, `soldier_kills`, `knight_kills`, `warden_kills`, `total_kills`, `deaths` | append-only ; vue `pve_match_stats_latest` |

## shared_social.duckdb

Écritures via `SharedSocialPersister` + `CHECKPOINT` (ADR 0022 : sans CHECKPOINT le WAL peut être
perdu). Une ligne par table :

| Table | Rôle | Lecture |
|---|---|---|
| `media_files` | Fichiers médias indexés (voir la section ADR 0046 ci-dessous) | table (identité = `file_hash`) |
| `media_likes_history` | Likes par viewer, un événement par ligne (INSERT seul) | `media_likes_latest` |
| `media_match_associations` | Associations médias↔matchs (`media_file_id`, `match_id`, `delta_seconds`) | `media_match_associations_latest` |
| `match_favorites` | Matchs favoris | `match_favorites_latest` |
| `player_notifications`, `notification_preferences` | Notifications et préférences | `player_notifications_latest`, `notification_preferences_latest` |
| `player_records` | Records personnels | `player_records_latest` |
| `squad`, `squad_member`, `squad_challenge`, `squad_challenge_participant` | Escouades et défis d'escouade | `squad_member_latest`, `squad_challenge_participant_latest` |
| `user_prestige`, `prestige_events` | Prestige des comptes. `prestige_events.source_type` : `match`, `challenge`, `squad_challenge` (un événement par membre inscrit, `source_id` = identifiant de l'objectif d'escouade), `arc`, `streak` (bonus de série d'une réussite, `source_id` préfixé `challenge:`, `arc:` ou `squad_challenge:`), `medal` ; les crédits de réussite s'écrivent par `EmitEventOnce` (écriture conditionnelle, un seul événement par joueur, titre, type et source) | `user_prestige_latest` |

### media_files — identité et état (ADR 0046)

- Identité = `file_hash` ; `file_path` est l'emplacement courant (change au renommage). Les likes (`media_likes_history`) suivent `file_path` : toute reprise de chemin les transfère par INSERT.
- `source_path VARCHAR`, `source_size BIGINT`, `source_mtime_ns BIGINT` : chemin stocké de l'original, taille et date de modification au dernier relevé. `source_path` NULL = aucun original attendu. Colonnes non indexées.
- `status` : NULL = présent ; `'missing'` = fichier absent du disque à la dernière passe (réversible, retour du fichier = NULL) ; `'deleted'` = masqué par l'app (retiré de la galerie). Lire uniquement via `MediaVisiblePredicate` ou `MediaNotDeletedPredicate`.
- `origin VARCHAR`, `clip_moment_id VARCHAR`, `clip_xuid VARCHAR` : NULL = fichier déposé par l'utilisateur ; `origin = 'replay_3d_clip'` = clip rendu depuis le rejeu 3D (moment des temps forts, joueur dont il montre la vue). Colonnes non indexées, posées à l'insertion par `ops.IngestRenderedClip` (rattachement MANUEL au match dans la même transaction), jamais mises à jour. Migration `add_origin_to_media_files_v1`.
- `clip_window_start_ms BIGINT`, `clip_window_end_ms BIGINT` : fenêtre du moment d un clip rendu (axe du rejeu), posée à l insertion avec les colonnes d origine, jamais mise à jour ; NULL pour un fichier déposé et pour les clips rendus avant la migration `add_clip_window_to_media_files_v1`. Lue au rejet d un moment quand le fichier des temps forts ne porte plus ce moment (ADR 0052 D-10).
- `file_stem` est figé à l'insertion : jamais d'`UPDATE`, ni sur `file_stem`, `player_slug`, `created_at`. Aucune suppression physique de ligne ; `media_likes_history` en INSERT seul.

## stats.duckdb (par joueur — data/titles/{slug}/players/{gamertag}/)

**Enrichissements uniquement** — les stats de matchs sont dans shared. Les médias n'y sont plus :
ils vivent dans `shared_social`.

| Table | Description | Lecture |
|---|---|---|
| `player_match_enrichment` | `performance_score`, `session_id`, `is_with_friends`, `is_excluded` (match retiré des statistiques par le joueur : toute lecture de ses statistiques passe par `PlayerDB.masquage*` ou `SQLWithoutExcluded`, garde `archlint/match_exclusion_guard_test.go`) | append-only ; `player_match_enrichment_latest` |
| `personal_score_awards` | Awards objectifs (PersonalScores API) | append-only ; `personal_score_awards_latest` |
| `match_citations` | Citations calculées par match | append-only ; `match_citations_latest` |
| `match_skill_rank` | Rating LUSR ou CSR par match | append-only : `match_skill_rank_latest` (une ligne par match, priorité CSR > LUSR, `start_time` avant `written_at`) ou `match_skill_rank_latest_by_type` (une par match ET type, `written_at` : graphe d'évolution). Le LUSR n'est écrit que par la v2 (ADR 0024) : lignes `LUSR` + `LUSR_V2` (audit) dans la même transaction. `tier_fr` est inerte : ni lue ni écrite (le libellé de rang se dérive du code de rang et du TOML), la table n'est pas reconstruite pour une colonne inutilisée (ADR 0026, ADR 0040 D-5) |
| `lusr_component_history` | 8 composantes de performance par match (Prestige, profil, escouade), écrites par le LUSR v2 seul | append-only ; `lusr_component_history_latest` |
| `career_progression` | Historique rangs | table |
| `sessions` | Sessions groupées | table |
| `mv_player_matches` | Table recréée à chaque sync (`match_id`, `performance_score`, `session_id`, `session_label`, `is_with_friends`) ; `sync/aggregates.go`. `mv_map_stats` a été retirée le 2026-07-03 | table |

## Requête type — stats coéquipier

```sql
-- Stats d'un coéquipier sur matchs communs (depuis shared, pas sa DB)
SELECT mp.*
FROM shared.match_participants mp
WHERE mp.xuid = '{coequipier_xuid}'
  AND mp.match_id IN (
    SELECT match_id FROM shared.match_participants WHERE xuid = '{mon_xuid}'
  )
```

## Tables append-only + vues `_latest` (ADR 0026 — règle critique)

Ces tables sont append-only (PK technique `id` + `written_at`). Leur lecture passe par la vue
`<table>_latest` :

- Joueur : `match_skill_rank`, `lusr_component_history`, `player_match_enrichment`,
  `personal_score_awards`, `match_citations`, `player_csr_snapshots`.
- Partagée : `match_csrs`, `match_objective_stats`, `match_usage_films`, `match_usage_players`,
  `match_weapon_shots`, `match_player_positions`.
- PvE : `pve_match_stats`.
- Social : `media_likes`, `media_match_associations`, `match_favorites`, `player_records`,
  `player_notifications`.
- Tables produites par une passe de décodage de film (`match_kill_events`, `kill_positions`,
  `kill_openings`, `match_lives`, `match_death_context`, `match_life_placement`,
  `match_death_mates`, …) : arbitrées par `decode_pass` ; leur vue `_latest` retient la dernière
  passe ENTIÈRE par match.

**Toute lecture applicative passe par la vue `<table>_latest`** (exception : `weapon_kills` se lit
par `v_weapon_kills`) — une lecture de la table brute peut servir plusieurs versions d'une même
ligne (rating non déterministe). Écriture = INSERT pur via la couche `internal/persist/` (jamais
d'UPSERT).

Piège associé : `start_time` NULL dans `_latest` — joindre `match_registry` avec le
COALESCE timezone canonique (fragment `platform/duckdb/sqlfrag`) si un tri temporel est nécessaire.

## Règle connexions (Go — modèle mono-process, ADR 0013/0016)

- Lecture shared : via `SharedProvider` / `SharedReader` (B-swap RO↔RW) — jamais
  `sql.Open` direct sur le fichier.
- Lecture d'une DB potentiellement tenue RW par le process : `OpenReadForQuery`
  (jamais `OpenReadOnly` forcé — erreurs « different configuration »).
- Écriture player : sous lease `AcquirePlayerWriterTimeout` (dblease).
- Requête ad hoc en dev : CLI `duckdb` (READ_ONLY) ou `go run apps/go-api/cmd/inspect_bp/main.go`
  — jamais en RW pendant que le serveur tourne.
