# Refonte Ascension — étape 0, instruction sur pièces (2026-12-13)

Lecture seule. Chaque fait est « vérifié » (fichier relu ou requête rejouée) sauf mention « déduit ».
Les requêtes ont tourné sur une copie de `shared_matches_v2.duckdb` du poste de développement, supprimée ensuite.

## Écarts avec le plan écrit (0.10)

| # | Écart | Effet sur le plan |
|---|---|---|
| E-1 | 16 modèles du catalogue sur 28 n'ont pas de mesure serveur (le plan disait 15) ; 13 se branchent par une expression sur la base partagée, 3 lisent une autre base | D-18 complétée par la liste fermée de 0.3 ; 3 modèles retirés |
| E-2 | 11 métriques de la grammaire du coach sur 13 n'ont pas de mesure ; 9 se branchent, 2 lisent la base du joueur | C1 : 2 métriques retirées de la grammaire |
| E-3 | Aucune notification n'existe pour un objectif, un arc ou un niveau de prestige LevelUp ; les notifications « objectif terminé » comptent des récompenses du jeu | C6 réécrit : trois notifications à créer ; destination des deux notifications du jeu = décision de l'utilisateur |
| E-4 | La progression et la réussite d'un objectif d'escouade ne sont calculées qu'au clic sur « Réévaluer » ; l'évaluation écrit en base | E1 réécrit : lecture seule au chargement, évaluation avec écriture après chaque synchronisation |
| E-5 | `match_death_context` ne porte pas le nombre d'adversaires vivants | N1 se calcule en croisant `match_lives_latest` ; toujours sans table nouvelle |
| E-6 | Les ex aequo faussent un rang en pourcentage (un joueur à zéro prise parmi beaucoup de zéros tombe à 0) | D-12 : ex aequo au rang moyen |
| E-7 | Zones touchées non fusionnées dans `release/v8.3.0` à cette date | blocage connu, inchangé |
| E-8 | Le modèle « dégâts par minute » lit le total de dégâts du match, pas un taux | corrigé dans C1 |
| E-9 | Grille `plan-review` : les suppressions C8 et F7 n'avaient pas de témoin avant/après | témoins ajoutés aux deux items |

## 0.2 Sources des mesures

Colonnes relues sur la copie : `match_participants` (précision, durée de vie, dégâts, assistances, frags à la tête,
attendus), `match_usage_players_latest` (`shield_recharges`, `shieldless_kills`, `revenge_kills`, `camo_kills`,
`overshield_kills`, `pad_pickups`, `spent_json`, `kept_json`), `match_life_placement_latest` (`median_m`, `beyond_ms`,
`kills`), `match_role_timeline_latest` (`mvp_ms`, `ranked_ms`), `match_pad_pickups_by_tier_latest` (`tier`, `pickups`),
`match_death_context_latest` (coéquipiers visibles, en attente, hors de vue, partis), `match_lives_latest`,
`match_weapon_accuracy_latest` (`sufficient`, `head_hits`). Toutes portent un `xuid` par joueur du match, sauf
`match_death_context` (`victim_xuid`). 14,2 lignes par match en moyenne dans `match_participants` (2 050 matchs).

Non relu ici, à rouvrir par l'agent de A2 avant de coder : fonctions de `analysis/coordination` (morts isolées, appui),
`analysis/weapon_range` (distances), `narrative/objective_*` (parts d'objectif), prises de drapeau nettes.

Couverture du film pour les trois joueurs suivis : 98 à 100 % des matchs de moins de 12 mois (84 à 86 % pour la
précision par arme), 36 à 48 % au-delà.

## 0.3 Catalogue et grammaire

Référence : `platform/duckdb/prestige/prestige_baseline_provider.go`, `mapMetricToColumn` (lignes 310-345) ; une
métrique absente rend zéro match, sans erreur.

Modèles mesurés (12) : `accuracy_30d`, `accuracy_3sessions`, `personal_score_session`, `score_per_session`,
`kdr_session`, `melee_kills`, `grenade_kills`, `killing_spree`, `kda_3sessions`, `damage_per_min` (voir E-8),
`headshots_3sessions`, `power_weapons_3sessions`.

Modèles à brancher par une expression sur la base partagée (13) : `monthly.deaths_vs_expected`,
`weekly.deaths_vs_expected`, `monthly.kve_30d`, `weekly.kills_vs_expected` (frags et morts face aux attendus de
`match_participants`), `monthly.dmg_taken_per_death`, `weekly.win_rate_3sessions`, `monthly.ranked_wins`,
`monthly.matches_played`, `monthly.maps_explored`, `monthly.modes_played`, `monthly.killtaculars`,
`monthly.overkills`, `monthly.killtrocity` (médailles par `v_medals_earned`).

Modèles à retirer (3, autre base) : `weekly.csr_floor`, `monthly.firefight_waves`, `monthly.boss_kills`.

Grammaire (`config/coach_advisor/synthesis_grammar.toml`) : mesurées `accuracy`, `kda` ; à brancher
`kills_vs_expected`, `deaths_vs_expected`, `assists_per_kill`, `win_rate`, `headshots_total`, `kills_total`,
`avg_damage_dealt`, `kills_per_min`, `offensive_conversion` ; à retirer `performance_score`, `accuracy_delta`.

## 0.4 Lecteurs de l'ancien profil

Go : `api/server_apiv1_players_progression.go` (route), `api/wire/post_sync_progression.go` (entrée du coach),
`api/wire/prestige_squad_profile.go` (axe à renforcer d'une escouade), plus `handlers/player_profile.go` et
`port/player_profile.go`.
Web : 11 fichiers de `features/ascension/` (onglets Profil et Entraînement, campagne, historique),
`features/match-history/queries.ts` (invalidation de cache), `features/prestige/hooks.ts` (réexport), `lib/query/keys.ts`.

## 0.5 Signaux du coach

| Signal | Constat | Correction |
|---|---|---|
| Baisse (« soft negative ») | la tendance n'est transmise que si elle est positive (`post_sync_progression.go:313`) | réparer : transmettre la tendance dans les deux sens ; seuil exprimé en points de note |
| Tendance positive | composante `"mu"` sans axe ni métrique de grammaire | retirer comme source de suggestion (reste une notification) |
| Retour après une pause, palier proche | signaux sans métrique ni axe (`signals.go:181`, `:191`) | retirer comme sources de suggestion (restent des notifications) |
| Jalon proche | force = `progress / threshold` alors que `progress` vient déjà de `generator.go:264` | réparer en C3 après relecture de l'unité de `r.Progress` |
| Table composante → axe | noms sans rapport avec les 8 composantes (`signals.go:209`) | remplacée par la lecture des mesures du nouveau profil (C4) |

## 0.6 Notifications

`post_sync_deltas.go:88-94` : `objective_completed` (compteur `PersonalAwardCount`), `challenge_completed`,
`challenge_added` sont des compteurs du jeu, routés vers `…/ascension`. Aucune des 31 catégories de
`notifications/types.go` ne concerne un objectif, un arc ou un niveau de prestige LevelUp.

## 0.7 Objectifs d'escouade

`prestige/service_squads.go:240` : l'évaluation lit les matchs du roster, agrège, puis écrit la progression. Seul
appelant : `POST /squad-challenges/{id}/evaluate`. Aucune évaluation après synchronisation.

## 0.8 Zones touchées

Aucune table ni migration de zones dans la branche ; chantier en cours sur les branches `feat/backlog-2026-12-13*`.

## 0.9 Durée du calcul des positions

Une requête, 13 mesures (5 du tableau des scores, 8 du film), 12 mois, 1 054 matchs d'un joueur suivi :
**0,24 s**. Seuil du plan : 0,5 s. Pas de cache nécessaire.

Positions obtenues pour ce joueur, à titre de contrôle de vraisemblance (rang en pourcentage, ex aequo au plus bas) :
précision 69, précision par arme 68, part des têtes 63, proximité des coéquipiers 61, dégâts par frag 50,
assistances 46, durée de vie 43, recharges de bouclier 39, vengeances 40, prises d'arme au socle 13.
