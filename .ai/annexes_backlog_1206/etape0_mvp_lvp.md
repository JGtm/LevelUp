# Étape 0, item 0.3 : plan de code « MVP et LVP dans le temps »

Date : 2026-12-06. Branche lue : `feat/backlog-2026-12-06` (worktree d'intégration), lecture seule.
Chaque affirmation qui compte est marquée « vérifié » (lu dans le fichier ou mesuré) ou « déduit » (raisonné, avec ce qui
permettrait de le vérifier).

## 0. Ce qui est supposé, et ce qui manque

- Supposé : le calcul de référence reste `analysis.ComputeMVPLVP` tel qu'il est aujourd'hui (poids, seuil de 2, cas
  MVP = LVP). Le plan ne le modifie pas.
- Supposé : la régénération du parc des rejeux prévue en G.3 a bien lieu dans ce plan (D-7). Le remplissage du parc
  existant s'appuie dessus (section 3).
- Manque : on ne sait pas si le film porte, en direct, les compteurs de tirs, de touches et de dégâts. Le décodeur
  v1.7.1 ne les lit qu'en fin de manche. La réponse demande une lecture de film, interdite dans cette instruction : elle
  devient un item du décodeur (section 7, item F11).
- Précision de vocabulaire : le calcul compte onze colonnes, pas neuf. Neuf sont « plus c'est haut, mieux c'est », deux
  sont inversées (morts, dégâts subis). Vérifié : `apps/go-api/internal/analysis/scoreboard_extremes.go`, lignes 172 à 184.

## 1. Source : que porte le document de rejeu pour chaque colonne

### 1.1 Tableau colonne par colonne

Document lu : schéma 128, décodeur v1.7.1 (paquet `replay`, `FORMAT.md` section 5, « Scoreboard rows » et « Frozen round
values »). Poids lus dans `scoreboardColumns`.

| Colonne du calcul | Poids | Champ du document à l'instant t | Verdict |
|---|---|---|---|
| Frags (moins assassinat, charge, coup au sol : nuls hors Halo 5) | 2 | `scoreTimeline.players[].kills.total` | exact |
| Morts (inversée) | 2 | `scoreTimeline.players[].deaths.total` | exact |
| Assistances | 1 | `scoreTimeline.players[].assists.total` | exact |
| FDA du match | 3 | calculé : frags + assistances / 3 − morts | exact |
| Score personnel | 3 | `scoreTimeline.players[].score.total` | exact |
| Tirs à la tête | 1 | `scoreTimeline.players[].stats.headshots.total` ; courbe absente = compteur resté à zéro | exact |
| Plus longue série | 1 | `scoreTimeline.players[].stats.maxSpree.rounds[]` (maximum courant sur les manches) ; absente = zéro | exact |
| Éliminations parfaites | 1 | `medals[]` du joueur dont `name` vaut `Perfect`, comptées jusqu'à t | lu, mais diffère de la base (1.3) |
| Précision | 1 | absent en direct. `frozenRounds[].values.shotsFired / shotsHit / accuracy` : fins de manche terminée seulement. Estimation possible : `hits[]` et `shots[]` | absent (estimation) |
| Dégâts infligés | 2 | absent en direct. `frozenRounds[].values.damageDealt` : fins de manche. Estimation : lignes `damage[]` (auteur) | absent (estimation) |
| Dégâts subis (inversée) | 2 | absent en direct. `frozenRounds[].values.damageTaken`. Estimation : lignes `damage[]` (victime) | absent (estimation) |

Huit colonnes sur onze (14 points de poids sur 19) se cumulent exactement. Trois (5 points) n'ont pas de cumul exact
avant la fin du match.

### 1.2 Mesure sur des documents réels

Méthode : 80 documents de rejeu du parc (schéma 128) tirés au hasard, comparés aux lignes de `match_participants` et de
`medals_earned` d'une copie de la base partagée (copie lue en lecture seule, supprimée ensuite). 769 lignes de joueurs
humains, fantômes écartés comme le fait la requête du tableau des scores. Modes : Arène 31, Super Fiesta 25, Communauté
15, Grande bataille 6, autres 3.

| Colonne | Cumul de fin de film égal au tableau des scores |
|---|---|
| Frags, morts, assistances, score personnel | 769 / 769 (vérifié) |
| FDA (formule, à 0,01 près) | 769 / 769 (vérifié) |
| Tirs à la tête | 515 / 515 quand la courbe existe ; 254 courbes absentes, 254 fois le tableau dit zéro (vérifié) |
| Plus longue série | 746 / 746 quand la courbe existe ; 23 absentes ; sur un second tirage de 40 matchs, 11 absentes, 11 fois zéro au tableau (vérifié) |
| Éliminations parfaites | 739 / 769 ; les 30 écarts vont tous dans le même sens : le film en compte, la base zéro (vérifié, cause en 1.3) |
| Dégâts infligés (estimation du film) | à 5 % près : 405 / 767 ; à 1 point près : 14 / 767 (vérifié) |
| Dégâts subis (estimation du film) | à 5 % près : 308 / 767 ; à 1 point près : 1 / 767 (vérifié) |
| Précision (touches / tirs estimés) | à 2 points près : 334 / 764 (vérifié) |

Accord du MVP et du LVP de fin de film avec le badge (calcul complet sur la base), sur les mêmes 80 matchs (vérifié) :

| Règle appliquée aux valeurs de fin de film | MVP et LVP tous deux égaux au badge |
|---|---|
| Huit colonnes exactes seules | 66 / 80 |
| Onze colonnes, dégâts et précision en estimation brute | 70 / 80 |
| Huit colonnes du film, plus dégâts et précision du tableau final | 76 / 80 |

Les quatre matchs qui restent en écart dans la dernière ligne viennent des éliminations parfaites (1.3).

Conclusion : aucune règle fondée sur le film seul ne garantit « dernière tranche = badge ». La garantie ne tient que si
la dernière tranche est calculée sur le tableau final lui-même.

### 1.3 Découverte, hors périmètre

Le badge de fin de match lit ses éliminations parfaites dans `medals_earned`, qui ne porte pas les médailles de tous les
joueurs d'un match. Vérifié sur trois matchs : 30 participants dont 11 avec des médailles, 24 dont 14, 12 dont 8. La
colonne « éliminations parfaites » du badge vaut donc zéro pour une partie des adversaires. Le film, lui, les compte.
À noter en section 13 du plan, non traité ici.

### 1.4 Règle proposée pour les trois colonnes sans cumul exact

Trois règles ont été mesurées.

- **A, estimation recalée (recommandée).** La courbe estimée par le film donne la forme, le tableau final donne le
  niveau : valeur(t) = total final du tableau × estimation(t) / estimation(fin). Pour la précision :
  précision finale × (touches(t) / tirs(t)) / (touches(fin) / tirs(fin)). À la fin, la valeur est exactement celle du
  tableau.
- **B, colonnes ignorées avant la dernière tranche.** Les huit colonnes exactes seules jusqu'à l'avant-dernière tranche.
- **C, compteurs exacts du décodeur v1.8.0**, si le film les porte en direct (item F11). Les emplacements existent dans le
  tableau du film (6B tirs, 7A touches, 9B dégâts infligés, 10A dégâts subis) : vérifié dans `FORMAT.md`, qui ne les lit
  aujourd'hui que figés en fin de manche. Qu'ils changent en cours de manche est à vérifier sur un film.

Mesure de A contre B, là où la vérité existe en cours de match : aux fins de manche des matchs à plusieurs manches, où
le film fige les dégâts et les tirs exacts. 450 documents parcourus, 6 matchs exploitables, 9 fins de manche (vérifié,
échantillon petit) : A donne le même MVP et le même LVP que le calcul exact 8 fois sur 9, B 6 fois sur 9, l'estimation
brute 6 fois sur 9.

Simulation de A sur 40 matchs, 747 tranches de 30 s (7 à 32 par match, médiane 18) (vérifié) : chaque tranche a un MVP et
un LVP ; le MVP change à 24 % des passages d'une tranche à la suivante ; au passage vers la dernière tranche (celle du
tableau final), il change dans 4 matchs sur 40 et le LVP dans aucun. Le calage final ne crée donc pas de saut visible :
il change moins souvent que le jeu lui-même. Avec B, la dernière tranche change de titulaire pour la seule raison des
colonnes ajoutées dans 14 matchs sur 80.

Effet sur la garantie : avec A comme avec B, la dernière tranche est calculée par `ComputeMVPLVP` sur le tableau final.
Elle est égale au badge par construction (section 2.4).

## 2. Calcul

### 2.1 Existant vérifié (skill `go-features`)

- `analysis.ComputeMVPLVP(scoreboard []domain.ScoreboardRaw) ScoreboardExtremes` : un seul appelant de production,
  `service/match_view_builders_team.go` (vérifié par recherche). Il ignore déjà une colonne dont toutes les valeurs sont
  absentes (pointeur nul rendu en NaN) : le calcul par tranche peut donc lui passer des lignes partielles sans le
  modifier.
- `analysis/leadshare` : fenêtre jouée (`PlayedWindow`), raisons de refus stables, calcul pur testé par cas. C'est le
  modèle à suivre : même source (le calque de score du rejeu), même forme (temps passé dans un état, par match).
- Aucun calcul de rôle dans le temps n'existe (vérifié : aucune autre occurrence de `ComputeMVPLVP`, `is_mvp` hors du
  tableau des scores).

### 2.2 Paquet et signature

Nouveau paquet pur `apps/go-api/internal/analysis/roletimeline/`. Il importe `analysis` (pour `ComputeMVPLVP`),
`analysis/leadshare` (pour la fenêtre) et `domain`. Il n'importe ni le décodeur, ni un paquet de titre, ni le stockage
(gardes `TestAnalysisSansStockage`, `TestAnalysisImporteAucunPaquetDeTitre`).

```go
// Rev : révision du calcul des rôles par tranche. Monte quand une règle de ce paquet change,
// ou quand la table des colonnes de ComputeMVPLVP change.
const Rev = 1

// SliceMS : largeur d'une tranche.
const SliceMS = 30_000

type Tick struct{ Frame, Value int }          // cumul croissant, daté en images du document
type Event struct{ Frame int; Amount float64 } // quantité estimée, datée

type Player struct {
    Final      domain.ScoreboardRaw // ligne du tableau final (xuid, valeurs de fin)
    JoinFrame  int                  // première présence dans le film ; 0 = présent au coup d'envoi
    Named      bool                 // le film publie ses courbes
    Kills, Deaths, Assists, Score, Headshots []Tick
    MaxSpree     []Tick   // maximum courant, manches confondues
    PerfectKills []int    // images des médailles
    DamageDealt, DamageTaken, ShotsFired, ShotsHit []Event // estimations du film
    HeadshotsKnown, SpreeKnown bool // faux : compteur retenu par le décodeur, colonne absente
}

type Input struct {
    Players         []Player         // humains du tableau final, fantômes et bots exclus par l'appelant
    FrameIntervalMS int
    Window          leadshare.Window // partie jouée, sur l'axe du film
}

type Slice struct {
    Index            int
    StartMS, EndMS   int64  // sur l'axe du match, depuis le coup d'envoi
    MVPXUID, LVPXUID string // vide = aucun
}

type PlayerTime struct {
    XUID                   string
    MVPMS, LVPMS, RankedMS int64 // RankedMS : temps passé dans le classement
    JoinedMS               int64 // entrée dans le classement, depuis le coup d'envoi
}

type Result struct {
    Slices     []Slice
    Players    []PlayerTime
    MeasuredMS int64
    Estimated  bool // dégâts et précision estimés avant la dernière tranche
}

func Compute(in Input) (Result, Reason)
```

Les types de résultat vivent dans le paquet d'analyse (comme `leadshare.PlayerShare`). Les structures de réponse vivent
dans `domain` (section 4). Rien dans `canonical` : ce n'est pas une donnée servie par un adaptateur de titre.

### 2.3 Règles

1. **Fenêtre.** `leadshare.PlayedWindow` : début au coup d'envoi lu dans le film, fin à la durée du match bornée par la
   dernière image. Un refus de fenêtre est un refus de mesure.
2. **Tranches.** Tranche i = [début + 30 s × i, début + 30 s × (i + 1)[. La dernière tranche est partielle : elle
   s'arrête à la fin de la fenêtre et garde sa durée réelle. Les temps par rôle sont des sommes de durées réelles, pas
   des comptes de tranches.
3. **Rôle d'une tranche.** Les cumuls sont lus à la fin de la tranche. Pour chaque joueur du classement, une
   `domain.ScoreboardRaw` est construite (FDA par la formule, colonnes inconnues laissées nulles), puis
   `analysis.ComputeMVPLVP` est appelé. Aucune règle de classement n'est écrite dans le paquet.
4. **Dernière tranche.** `analysis.ComputeMVPLVP` est appelé sur les lignes `Final` telles quelles.
5. **Colonnes estimées.** Règle A de la section 1.4. Une estimation dont le total de fin est nul vaut zéro avant la fin.
   Une précision sans tir à l'instant t est absente pour ce joueur.
6. **Joueur arrivé en cours.** Il entre dans le classement à la première tranche dont la fin suit son arrivée. Avant, il
   n'a pas de rôle et ses cases sont vides.
7. **Joueur parti.** Il reste dans le classement avec ses cumuls figés, comme le tableau final qui le garde. Le film
   garde ses courbes (`HoldOnClear` du décodeur, vérifié dans `scoreboard_stats.go` de la brique).
8. **Manches.** Les courbes `total` du document cumulent les manches (vérifié : `ScoreSeries.Total`). Le calcul n'a pas
   de cas par manche. La plus longue série est le maximum courant sur les manches. Les pauses entre manches sont des
   tranches comme les autres : le rôle tenu y persiste.
9. **Bots.** Exclus par l'appelant, par le même prédicat que le badge.
10. **Refus** (valeurs stables, écrites en base) : `score_missing`, `score_truncated`, `clock_origin_missing`,
    `clock_step_missing`, `kickoff_unmeasured`, `duration_unknown`, `window_incoherent` (reprises de `leadshare`),
    `players_unnamed` (un humain du tableau final n'a pas de courbe ; 0 cas sur les 80 matchs mesurés),
    `too_few_players` (moins de deux humains).

### 2.4 Garantie « dernière tranche = badge »

Deux verrous.

- Dans le calcul : la dernière tranche vient du même appel que le badge, sur les mêmes lignes.
- À la lecture de la page du match : le service qui sert le tableau des scores tient déjà le résultat du badge
  (`extremes` dans `buildTeamTabFull`). Il pose ce résultat sur la dernière tranche servie. Si la base a changé depuis
  l'écriture (médailles rattrapées, statistiques corrigées par une nouvelle synchronisation), la page reste cohérente,
  et un compteur dit l'écart.

## 3. Persistance

### 3.1 Recommandation : une table de la base partagée, pas un fichier

Table append-only `match_role_timeline` et vue `match_role_timeline_latest`, écrites par la chaîne des dérivations du
rejeu (`sync/replayartifacts`), au patron exact de la part de menée (`match_lead_share`).

Motifs.

- Quatre surfaces lisent un agrégat sur beaucoup de matchs (Sessions, Séries temporelles, Escouade, Tendances). Un
  fichier par match obligerait à ouvrir des centaines de fichiers par requête. La part de menée, qui a les mêmes quatre
  lecteurs, a fait ce choix : une lecture SQL bornée par la liste des matchs (ADR 0036), un seul port (vérifié :
  `port.LeadShareRepository` est lu par la page du match, Sessions, Séries temporelles et Escouade).
- La projection a besoin du tableau final, donc d'une lecture de la base. La chaîne des dérivations a déjà le segment de
  lecture court avant écriture (`DerivationsDeps.WithRead`), le segment d'écriture unique et les marques.
- Le rattrapage existe déjà : marque de dérivation par artefact, rejeu automatique borné par cycle
  (`derivations_backlog.go`), jauge de retard.
- Volume faible : une passe compte 1 ligne de match, au plus 24 lignes de joueur et de 7 à 32 lignes de tranche (60
  environ pour une Grande bataille longue).

Le calcul à la demande est écarté : il relirait un document de 5 à 60 Mo par match et par requête.
Le patron des temps forts (un fichier par match) est écarté pour les agrégats ; il reste valable pour une donnée lue un
match à la fois. Une seule source vaut mieux que deux : les tranches vont dans la même table.

### 3.2 Forme de la table

Trois natures de ligne dans une passe (`row_kind`), comme la part de menée en a deux.

| `row_kind` | Une ligne par | Colonnes propres |
|---|---|---|
| `match` | passe, toujours écrite, même refusée | `measured`, `unmeasured_reason`, `doc_schema`, `calc_rev`, `slice_ms`, `measured_ms`, `estimated` |
| `player` | joueur classé | `xuid`, `mvp_ms`, `lvp_ms`, `ranked_ms`, `joined_ms` |
| `slice` | tranche | `slice_index`, `start_ms`, `end_ms`, `mvp_xuid`, `lvp_xuid` |

Colonnes communes : `id` (clé, séquence), `match_id`, `decode_pass`, `written_at`. La vue rend la dernière passe entière
par match. Invariant d'une passe mesurée : pour chaque joueur, `mvp_ms + lvp_ms <= ranked_ms <= measured_ms`.

### 3.3 Règles anti-corruption à respecter (CLAUDE.md, ADR 0019, 0026, 0030)

- INSERT purs dans une transaction par passe, `persist.RoleTimelinePersister` (méthodes `Persist` par le
  `BatchBuilder` et `PersistPass` pour le rattrapage), sous le bail d'écriture de la base partagée.
- Lecture par la vue `_latest` seulement.
- Inscriptions obligatoires, relevées sur la part de menée (vérifié par recherche de `match_lead_share`) :
  `sync/no_art_patterns_test.go` (tables protégées), `sync/append_only_state_guard_test.go`, l'expression régulière de
  `platform/duckdb/no_raw_rating_reads_test.go`, `migration/compaction_registry.go` (dernière passe),
  `migration/order.go`, `ops/seed_demo_shared_tables.go`, `persist/batch.go` et `persist/combined_persister.go`.
- Migration au nom neuf `shared_match_role_timeline_v1`, sans commentaire SQL dans le script.
- Skill `db-schema` mis à jour dans le même commit.

### 3.4 Projection, rattrapage, révision, purge

- **Fil de l'eau.** `sync/replayartifacts/roles.go` : `ProjeterRoles(matchID, doc, tableauFinal)` convertit le document
  en `roletimeline.Input` et rend toujours une passe. Lecture du tableau final (participants et médailles parfaites) dans
  le segment de lecture, avant toute écriture, à la place où la part de menée lit le registre. Écriture après la part de
  menée dans `Deriver`.
- **Capacité.** Clé fine `film.role_timeline` (`games.CapFilmRoleTimeline`), `supported` pour Halo Infinite, déclarée
  pour chaque titre de `config/titles/` (y compris le titre synthétique de test). Jamais un test sur le slug.
- **Parc existant.** La régénération du parc (G.3) change la taille de chaque artefact, ce qui invalide sa marque et
  rejoue toutes les dérivations, celle-ci comprise (vérifié : `DerivationsUpToDate` compare révision et taille). Pour les
  autres installations, monter `DerivationsRev` dans le commit de la projection : le rattrapage automatique rejoue alors
  les artefacts de l'horizon, par lots. À confirmer par le pilote : la part de menée avait évité cette montée pour ne pas
  rejouer tout le parc ; ici le parc est rejoué de toute façon.
- **Commande.** `levelup backfill-role-timeline [--dry-run] [--limit N] [--match ...] [--force]`, calquée sur
  `backfill-lead-share` : serveur arrêté, un artefact à la fois, aucune lecture de film. Clé de reprise : la ligne
  `match` de la vue porte `calc_rev` égal à `roletimeline.Rev` (plus fine que la présence en base de la part de menée).
  `--dry-run` imprime, par match, les rôles par tranche et la comparaison de la dernière tranche au badge (section 8).
- **Révision.** Un changement de règle monte `roletimeline.Rev` ; un test tient `Rev` lié à la table des colonnes de
  `ComputeMVPLVP` (empreinte des poids et des sens, modèle de l'ADR 0047) pour qu'un changement de poids sans montée
  échoue.
- **Purge.** Rien à purger sur disque. Les passes remplacées sont retirées par la compaction existante.
- **Démo.** La table entre dans la liste des tables semées de la démo.

## 4. Contrat par surface

Aucune route neuve. Chaque surface étend la réponse qui porte déjà la part de menée ou le tableau des scores.
Un seul port de lecture : `port.RoleTimelineRepository`, implémenté par `platform/duckdb/role_timeline_repo.go`.

```go
type RoleTimelineRepository interface {
    // Temps par rôle des joueurs demandés, sur un lot de matchs borné. Un match absent du résultat n'est pas mesuré.
    LoadRoleTime(ctx context.Context, matchIDs []string, xuids []string) (map[string]map[string]roletimeline.PlayerTime, error)
    // Tranches et temps par joueur d'UN match. port.ErrNotFound : aucune passe.
    LoadMatchRoles(ctx context.Context, matchID string) (roletimeline.MatchRoles, error)
}
```

Chargement commun `service/roletimeload` (modèle `service/leadshareload`) : une capacité absente dégrade en silence, une
lecture en échec est journalisée puis dégrade ; l'appelant ne pose alors rien, jamais un zéro.

| Surface | Route existante | Champs ajoutés | Sans film |
|---|---|---|---|
| Page du match | `GET /players/{player_slug}/matches/{match_id}` | sur l'onglet du tableau des scores : `role_timeline` = `{status, slice_ms, estimated, slices[{start_ms, end_ms, mvp_xuid, lvp_xuid}], players[{xuid, mvp_ms, lvp_ms, ranked_ms, joined_ms}]}` ; `status` vaut `measured`, `no_film` ou `unmeasured` | `status` seul, bloc en pointillé |
| Sessions | `GET /players/{player_slug}/pages/sessions/detail` | sur `SessionCompareEntry` (session affichée et session comparée) : `role_time` = `{mvp_ms, lvp_ms, ranked_ms, matches}` | champ absent, bloc en pointillé de même taille |
| Séries temporelles | `GET /players/{player_slug}/pages/timeseries` | `roles_over_time` = `{granularity, points[{period_label, mvp_ms, lvp_ms, ranked_ms, matches}]}`, mêmes périodes que `outcomes_over_time` | période sans match mesuré : absente ; aucune période : bloc en pointillé |
| Escouade | `GET /players/{player_slug}/pages/teammates` | `role_time_by_member[{xuid, gamertag, mvp_ms, lvp_ms, ranked_ms, matches}]`, le joueur de la page et les membres choisis, sur les matchs du périmètre | liste vide, bloc en pointillé |
| Tendances | `GET /players/{player_slug}/pages/trends` | deux indicateurs dans le registre existant : `role_mvp_share` (plus haut = mieux) et `role_lvp_share` (plus bas = mieux), unité ratio 0..1 | cellule sans valeur, comme tout indicateur sans donnée |
| Explorateur | `POST /players/{player_slug}/pages/match-history/query` (et `pages/explorer/matches-query` si elle rend les mêmes lignes, à vérifier à l'item) | sur la ligne : `lobby_rank`, `lobby_size`, `final_role` (`mvp`, `lvp` ou absent) | sans objet : c'est le badge de fin de match |

Règles communes.

- **Unité.** Les réponses portent des durées en millisecondes. La part se calcule à l'affichage, en fraction 0..1 (ADR
  0006) : `mvp_ms / ranked_ms`. Sur plusieurs matchs, les durées s'additionnent (part du temps de jeu, comme le dit la
  maquette), ce n'est pas une moyenne de parts par match.
- **Matchs non mesurés.** Ils n'entrent ni au numérateur ni au dénominateur. `matches` dit combien sont mesurés.
- **Règle 18.** Chaque champ a son lecteur : `status` choisit le texte du bloc en pointillé, `estimated` ajoute une
  phrase à l'info-bulle, `joined_ms` vide les cases d'avant l'arrivée, `matches` s'affiche dans l'info-bulle des graphes
  multi-matchs.
- **Explorateur.** `final_role` ne dépend pas du film. Il se calcule par page de résultats : une lecture groupée des
  lignes de tableau des matchs de la page (bornée par la pagination, ADR 0036), puis `ComputeMVPLVP` par match. Les noms
  `lobby_rank` et `lobby_size` évitent la collision avec `placement_done` et `placement_total`, qui parlent du classement
  en cours de placement. La ligne de session porte déjà `placement` et la taille du lobby (vérifié :
  `domain/session_page.go`), à reprendre pour la même définition.
- **Langue.** Aucun libellé composé par le serveur : pas de locale à ajouter aux clés.
- **Clés de requête web.** Aucune clé neuve : `matchView`, la clé de la page de session, `timeseries`, `teammates`,
  `trends` et celle de l'historique des matchs portent déjà ces réponses.
- **Contrat.** `make generate-types` une seule fois, par l'item du contrat ; diff de `generated.ts` relu.

## 5. Web par surface

### 5.1 Socle commun (à poser avant les surfaces)

- **Jetons de couleur** (skill `color-tokens`).
  - MVP : `outcome-win`. LVP : `outcome-loss`. Ce sont déjà les jetons du badge du tableau des scores (vérifié :
    `MatchScoreboard.tsx`), et leurs valeurs dans la palette par défaut sont exactement les hex de la maquette,
    `#10B981` et `#EF4444` (vérifié : `palettes/default.ts`).
  - « Aucun des deux » : nouveau jeton `role-none`, gris, une valeur par palette, la même dans les deux thèmes (la
    maquette a un gris par thème, ce que le système de jetons ne fait plus). Valeur de départ : celle de `zone-neutral`
    de chaque palette (`#9CA3AF` par défaut). Test de contraste et d'écart avec les deux autres, par palette et par
    vision, sur le modèle de `combatStatTokens.test.ts`. Ne pas emprunter `zone-neutral` : il nomme un autre rôle.
- **Légende partagée** : `components/charts/RoleLegend.tsx` (MVP, Aucun des deux, LVP), pour que les cinq graphes aient
  la même. Rien d'autre sous un graphe.
- **Logique partagée** : `lib/charts/roles/model.ts` (parts à partir des durées, format des durées, ordre des rôles),
  sur le modèle de `lib/charts/leadShare/`.
- **Bloc en pointillé** : l'état vide canonique des cartes (`ChartCard`, garde `chartEmptyStateCanonical`), de la taille
  du graphe.
- **Clés i18n** (toutes les langues de `config/locales.toml`), dans `common.toml` :

| Clé | fr | en |
|---|---|---|
| `common.roles.mvp` | MVP | MVP |
| `common.roles.lvp` | LVP | LVP |
| `common.roles.none` | Aucun des deux | Neither |
| `common.roles.share_mvp` | Part MVP | MVP share |
| `common.roles.share_lvp` | Part LVP | LVP share |
| `common.roles.measured_matches` | {n} matchs avec film | {n} matches with a film |
| `common.roles.estimated_note` | Dégâts et précision sont estimés avant la fin du match. | Damage and accuracy are estimated before the end of the match. |

### 5.2 Page du match

- Fichiers : `features/match-view/MatchRoleTimeline.tsx`, `matchRoleTimeline.logic.ts` (cases par joueur, temps par
  rôle, tiers de match), test de logique ; montage dans `MatchViewTabPlayers.tsx`, sous le tableau des scores.
- Graphe : nouveau composant `components/charts/RoleTimelineGrid.tsx`, en DOM et CSS, pas en ECharts. Motif : une ligne
  par joueur avec ses totaux alignés à droite, un nom accessible par case, les séparations Début, Milieu, Fin, et un
  ordre vérifiable en test. `Heatmap2DChart` (seul graphe en grille ECharts admis, garde `heatmapSingleImpl`) ne porte ni
  colonne de totaux par ligne ni séparateurs. Précédent : `StackedTrack.tsx`, même choix, même dossier. La garde n'est
  pas concernée : elle cherche le type de série ECharts. Déduit ; se vérifie en lançant la garde après l'ajout.
- Couleur binaire, sans dégradé. Case d'avant l'arrivée d'un joueur : vide (fond de la carte).
- Clés (`match_view.toml`) : `match_view.roles.title` « MVP / LVP au fil du match » / « MVP / LVP over the match » ;
  `match_view.roles.help` « À la fin de chaque tranche de 30 secondes, MVP et LVP sont recalculés sur les statistiques
  cumulées depuis le début du match ; la tranche prend ce rôle. » / « At the end of each 30-second slice, MVP and LVP are
  recomputed on the stats accumulated since the start of the match; the slice takes that role. » ;
  `match_view.roles.phase_start`, `phase_middle`, `phase_end` « Début », « Milieu », « Fin » / « Start », « Middle »,
  « End » ; `match_view.roles.totals` « MVP · LVP · aucun » / « MVP · LVP · neither » ;
  `match_view.roles.empty_no_film` « Pas de rôles à montrer : ce match n'a pas de film. » / « No roles to show: this match
  has no film. » ; `match_view.roles.empty_unmeasured` « Pas de rôles à montrer : le film de ce match ne permet pas la
  mesure. » / « No roles to show: this match's film does not allow the measurement. » ; `match_view.roles.cell`
  « {joueur}, {debut} à {fin} : {role} » / « {joueur}, {debut} to {fin}: {role} ».

### 5.3 Sessions

- Fichiers : `features/session-detail/SessionRolesDonut.tsx`, `sessionRoles.logic.ts`, test ; inscription dans
  `_sections.ts` et `_chartSections.tsx` pour la session affichée et pour le tiroir de comparaison (même carte, même
  taille).
- Graphe : `DonutChart` existant, `sliceColors` par jeton, `centerValue` (part MVP) et `centerLabel`.
- Clés (`session.toml`) : `session.roles.title` « MVP / LVP sur la session » / « MVP / LVP over the session » ;
  `session.roles.help` « Part du temps de jeu passé MVP, LVP ou aucun des deux, sur les matchs de la session. » / « Share
  of play time spent as MVP, LVP or neither, over the session's matches. » ; `session.roles.center` « en MVP » / « as
  MVP » ; `session.roles.empty` « Pas de rôles à montrer : les matchs de cette session n'ont pas de film. » / « No roles
  to show: this session's matches have no film. ».

### 5.4 Séries temporelles

- Fichiers : `features/timeseries/TimeseriesRoles.tsx`, `timeseriesRoles.logic.ts`, test ; montage dans la page qui
  porte déjà `TimeseriesLeadShare` (`TimeseriesPage.summary.tsx`, à confirmer à l'item).
- Graphe : `BarStackedChart` existant, composantes en parts (somme 100 %), `componentColors` par jeton,
  `componentOrder` LVP, aucun, MVP. Pas de ligne « attendu ».
- Clés (`timeseries.toml`) : `timeseries.roles.title` « MVP / LVP par période » / « MVP / LVP by period » ;
  `timeseries.roles.help` « Part du temps de jeu passé dans chaque rôle, par période. » / « Share of play time spent in
  each role, by period. » ; `timeseries.roles.empty` (même texte que la session, au pluriel de la période).

### 5.5 Escouade

- Fichiers : `features/squad/SquadRolesCard.tsx`, `squadRoles.logic.ts`, test ; montage à côté de
  `SquadLeadShareCard` (`SquadDynamiquePage.tsx`).
- Graphe : `BarStackedChart` en `orientation: 'horizontal'`, une barre par membre, ou `StackedTrack` par membre si
  l'écriture dans le segment est voulue. Recommandé : `BarStackedChart`, pour rester sur le même composant que les
  Séries temporelles.
- Clés (`squad.toml`) : `squad.roles.title` « MVP / LVP par membre » / « MVP / LVP by member » ; `squad.roles.help`
  « Part du temps de jeu de chaque membre passée dans chaque rôle, sur les matchs de la période. » / « Share of each
  member's play time spent in each role, over the period's matches. » ; `squad.roles.empty`.

### 5.6 Tendances

- Go : deux entrées dans le registre de `analysis/trends` (`indicators.go`), évaluées par somme des durées sur les
  matchs mesurés ; `trends.Match` reçoit les trois durées du match. `role_lvp_share` porte `better = betterLow` : la
  baisse se lit comme un mieux, sans code web propre.
- Web : libellés des deux lignes dans `tendances.toml` et `features/tendances/labels.ts` (« Part MVP », « Part LVP »).
  Aucun composant neuf : la matrice « Indicateurs par mois et par horizon » rend les lignes du registre.

### 5.7 Garde-fous web à passer

`node tools/lint-cross-feature-imports.mjs`, `tools/lint-no-hardcoded-colors.mjs`, les gardes `*.guard.test.ts`
(`featureTsxNoQuery` : aucun `useQuery` dans un `.tsx` de feature ; `chartsImportBoundary` ; `rawFetch`), parité des
langues au build des manifests.

## 6. Explorateur

### 6.1 État actuel (vérifié)

- `features/explorer/ExplorerMatchesTable.tsx` : 1 213 lignes, pour un seuil de 500. Les colonnes sont déclarées dans le
  composant (identifiants `open`, `waypoint`, `replay`, `start_time`, `map_ui`, `playlist_label`, `mode_ui`,
  `is_with_friends`, `outcome_code`, `dominance_flag`, `kills`, `deaths`, `assists`, `kda`, `score_label`,
  `personal_score`, `duration_seconds`, `perf_score`, `delta_perf`, `rating_type`, `skill_tier_label`, puis trois
  colonnes de niveau d'équipe). L'item E0.3 le découpe avant (colonnes, cellules, logique).
- Colonne « Contexte » actuelle : identifiant `is_with_friends`, une pastille de texte « Solo » ou « Escouade », avec
  deux couleurs en dur excusées par `color-allow` (bleu et violet), plus une pastille « bot » ambre.
- Aucune colonne de place : la ligne ne porte ni rang ni taille de lobby ni titre de fin de match. Le mot
  « placement » y désigne déjà autre chose : le classement en cours de placement (`ExplorerMatchesTable.placement.tsx`,
  badge « En placement »).

### 6.2 Ce que demande « Placement »

- Serveur : `lobby_rank`, `lobby_size`, `final_role` sur la ligne (section 4).
- Web : une colonne à largeur fixe, deux cases : la place (« 1/8 », chiffres à chasse fixe, alignés à droite) et une case
  réservée au badge, vide quand il n'y a pas de titre, pour que les places restent alignées. Badge aux jetons du tableau
  des scores. Tri sur la place.
- Fichiers, après E0.3 : la cellule dans un fichier propre (`ExplorerMatchesTable.place.tsx`), la colonne dans le fichier
  de colonnes issu du découpage ; `SessionMatchesTable.toExplorerRow` recopie `placement` de la ligne de session.
- Clés (`explorer.toml`) : `explorer.matches.col_place` « Placement » / « Placement » ;
  `explorer.matches.col_place_tooltip` « Place au tableau des scores du match, et titre de fin de match (MVP ou LVP). » /
  « Place on the match scoreboard, and end-of-match title (MVP or LVP). ».

### 6.3 Ce que demande « Contexte en symbole »

- La pastille de texte devient un symbole : une silhouette pour Solo, trois pour Escouade, dans un rond teinté. Le texte
  passe en nom accessible et en info-bulle (clés existantes `explorer.matches.squad_solo` et `squad_party`).
- Couleurs : jeton `info` pour Escouade, texte atténué du thème pour Solo. Les deux exceptions `color-allow` de la
  cellule disparaissent.
- Le dépôt n'a pas de bibliothèque d'icônes (vérifié : pas de `lucide-react` dans `package.json`) : deux petits
  composants SVG sous `components/`, après recherche d'un symbole existant.
- En-tête court « Contexte », colonne étroite, tri inchangé. La pastille « bot » reste.

## 7. Découpage en items

Modèle : S = Sonnet, O = Opus, H = Haiku. Tests écrits d'abord dans chaque item.

| Item | Modèle | Contenu | Fichiers | Tests d'abord | Gate | Dépend de |
|---|---|---|---|---|---|---|
| **F11** (décodeur) | S | Dire, sur un film, si les emplacements 6B, 7A, 9B, 10A changent en cours de manche. Si oui, les publier dans `scoreTimeline.players[].stats` (`shotsFired`, `shotsHit`, `damageDealt`, `damageTaken`) ; sinon `[!]` avec la mesure | dépôt du décodeur, `internal/facts/objectives/scoreboard_stats.go`, `FORMAT.md` | égalité au tableau de fin et aux valeurs figées de fin de manche | gates de la brique | rien |
| **M.1a** | O (algorithme commun aux six surfaces) | Paquet pur `analysis/roletimeline` : `Compute`, raisons, `Rev`, lien de `Rev` à la table des colonnes | `internal/analysis/roletimeline/*`, une fonction d'empreinte exportée dans `analysis/scoreboard_extremes.go` | cas par table : dernière tranche = `ComputeMVPLVP(finals)` ; tranche partielle ; arrivée en cours ; départ ; deux manches ; colonne absente ; estimation à total nul ; moins de deux humains ; chaque refus | `go test ./internal/analysis/...`, `go test ./internal/archlint/...`, `make go-api-lint` | réponse du user à la question 1 |
| **M.1b** | S, revue adversariale du lot (écriture) | Table, vue, migration, persister, inscriptions aux garde-rails, compaction, démo | `internal/migration/steps_shared_role_timeline.go`, `order.go`, `compaction_registry.go`, `internal/persist/role_timeline_persister.go`, `batch.go`, `combined_persister.go`, les trois tests de garde, `ops/seed_demo_shared_tables.go`, skill `db-schema` | passe mesurée, passe refusée, deux passes puis lecture de la vue (dernière passe entière), validation du lot | `go test -tags=integration ./internal/persist/... ./internal/sync/... ./internal/migration/... ./internal/platform/duckdb/...`, archlint, lint | forme des types de M.1a (signatures seulement) |
| **M.1c** | S | Capacité `film.role_timeline` ; projection dans la chaîne des dérivations ; lecture du tableau final ; commande de rattrapage avec `--dry-run` ; montée de `DerivationsRev` | `internal/games/adapter.go`, `capabilities.go`, `config/titles/*/mappings/capabilities.toml`, `internal/sync/replayartifacts/roles.go`, `derivations.go`, `cmd/levelup/cmd_backfill_role_timeline.go`, `main.go`, `docs/COMMANDS.md` (et sa version française) | projection sur un document de test : passe mesurée ; document sans score : refus écrit ; titre sans capacité : rien ; reprise par `calc_rev` | mêmes commandes que M.1b, plus la preuve de la section 8 | M.1a, M.1b |
| **M.2** | O (contrat des six surfaces) | Port, dépôt de lecture, chargeur commun, champs des six réponses, alignement de la dernière tranche sur le badge, indicateurs des Tendances, `final_role` de l'Explorateur, `make generate-types` | `internal/port/role_timeline.go`, `internal/platform/duckdb/role_timeline_repo.go`, `internal/service/roletimeload/`, `service/match_view_*`, `session_page_*`, `timeseries_service_*`, `service/teammates/*`, `analysis/trends/*`, service de l'historique des matchs, `domain/*`, `api/wire/*`, `openapi.yaml`, `generated.ts` | par surface : champ posé quand mesuré, absent sinon, jamais zéro ; somme de durées sur plusieurs matchs ; dernière tranche alignée quand la base diffère ; tests de contrat | `go test ./internal/service/... ./internal/analysis/... ./internal/platform/duckdb/... ./internal/contracttest/... ./internal/archlint/...`, lint, diff de `generated.ts` relu | M.1b (table), M.1a (types) ; E0.1 et E0.2 clos |
| **M.2w** | S | Socle web : jeton `role-none` dans les palettes et son test, `RoleLegend`, `lib/charts/roles/model.ts`, clés communes et clés de toutes les surfaces dans les manifests | `lib/accessibility/*`, `components/charts/RoleLegend.tsx`, `lib/charts/roles/*`, `lib/i18n/manifests/*.toml` et fichiers générés | test du jeton par palette ; test du modèle (parts, durées) | `npx vitest run src/lib src/components/charts --maxWorkers=2`, `make check-types`, lint des couleurs | rien (peut partir avec M.1a) |
| **M.3** | S | Page du match : `RoleTimelineGrid` et la carte | section 5.2 | logique des cases et des totaux ; rendu : ordre, noms accessibles, bloc en pointillé pour les deux états sans rôle | `npx vitest run src/features/match-view src/components/charts --maxWorkers=2`, `make check-types`, lint des imports | M.2, M.2w |
| **M.4** | S | Sessions : anneau, aussi dans le tiroir | section 5.3 | logique ; session sans film : bloc de même taille | idem, dossier `session-detail` | M.2, M.2w |
| **M.5** | S | Séries temporelles : barres empilées à 100 % | section 5.4 | logique : somme à 100 %, période sans mesure absente | idem, dossier `timeseries` | M.2, M.2w |
| **M.6** | S | Escouade : part par membre | section 5.5 | logique ; membre sans match mesuré | idem, dossier `squad` | M.2, M.2w |
| **M.7** | H | Tendances : libellés des deux lignes | section 5.6 | test du manifest des Tendances | idem, dossier `tendances` | M.2, M.2w |
| **M.8** | S | Explorateur : « Placement » et « Contexte » en symbole | section 6 | cellule de place (avec et sans badge, largeur fixe) ; symbole et nom accessible ; instantanés du tableau | idem, dossier `explorer` | M.2, M.2w, E0.3 |
| **M.9** | H | Lignes de l'artefact des vérifications (une par surface), entrée du backlog retirée, « Récemment complété », registre des reports, journal | `.ai/*` | sans objet | relecture du pilote | M.3 à M.8 |
| **G.2b** | S | Si F11 a publié les compteurs : la projection lit les courbes exactes ; l'estimation reste en repli nommé et compté pour un document qui ne les porte pas ; `roletimeline.Rev` monte | `sync/replayartifacts/roles.go`, `analysis/roletimeline` | document avec compteurs : aucune estimation ; document sans : repli compté | commandes de M.1c | F11, montée du décodeur (G.1) |

Parallélisme (quatre agents au plus) : M.1a, M.1b et M.2w peuvent partir ensemble (M.1b ne prend de M.1a que les
signatures, fixées dans ce rapport). Puis M.1c et M.2. Puis M.3, M.4, M.5 et M.6 ensemble, M.7 et M.8 à la suite. Les
items web ne touchent ni aux manifests ni à `generated.ts` : M.2 et M.2w les ont écrits, c'est ce qui permet le
parallèle sans conflit.

### Ce qu'il faut corriger dans la liste M.1 à M.9 du plan

1. **M.1** dit « fichier dérivé par match » : c'est une table de la base partagée, écrite par la chaîne des
   dérivations. L'item se coupe en trois (calcul, écriture, projection), et l'écriture reçoit une revue adversariale du
   lot, comme A.4, S.1, S.2 et T.1 (ajouter M.1b à la liste de la section 3 du plan).
2. **M.2** dit « route » : aucune route neuve. L'item porte le contrat des six surfaces en une fois, pour qu'un seul
   agent touche `openapi.yaml` et `generated.ts`.
3. **M.8** n'est pas que du web : la ligne de l'Explorateur n'a ni place ni titre de fin de match. Les trois champs
   entrent en M.2.
4. **M.9** met les textes à la fin : impossible, une langue incomplète est refusée au build. Les clés se posent en
   M.2w, avant les surfaces. M.9 devient la clôture seule.
5. **Jeton de couleur** : absent de la liste. Il entre en M.2w.
6. **Dépendances** : ajouter « réponse du user à la question 1 » avant M.1a, et le gate `-tags=integration` pour M.1b,
   M.1c et M.2 (la piste touche `persist`, `sync` et `migration`).
7. **Décodeur** : ajouter F11 en section 6 du plan, et G.2b en section 8.
8. **G.3** : la passe dérivée « MVP et LVP » ne demande aucun geste propre ; elle suit la régénération. Ajouter une
   vérification : la jauge de retard des dérivations à zéro, et le compte des matchs mesurés.

## 8. Preuves

### 8.1 « Dernière tranche = badge sur 30 matchs »

Trois niveaux, du plus fort au plus parlant.

1. **Par construction, en test unitaire (M.1a).** Pour chaque cas de la table de tests, le rôle de la dernière tranche
   est comparé à `analysis.ComputeMVPLVP` appelé sur les mêmes lignes finales.
2. **Sur 30 matchs réels, par deux chemins de lecture indépendants (M.1c puis M.2).**
   - `levelup backfill-role-timeline --dry-run --limit 30` sur une copie des données : une ligne par match avec les rôles
     de la dernière tranche et ceux du tableau des scores (`is_mvp`, `is_lvp` de la requête du tableau). Attendu : 30
     sur 30, sinon l'item ne se coche pas.
   - Après écriture réelle sur la copie : la réponse de la page du match, pour les 30 mêmes matchs, porte le même xuid
     dans la dernière tranche de `role_timeline` et dans la ligne `is_mvp` du tableau ; même contrôle pour le LVP.
   - Choix des 30 : au moins 5 modes, 3 matchs à plusieurs manches, 3 avec un joueur parti, 3 avec un joueur arrivé en
     cours, 2 Grandes batailles, 2 avec des bots.
3. **Mesures informatives, versées en témoin, non bloquantes** : part des matchs où le titulaire change à la dernière
   tranche (référence mesurée ici : MVP 4 sur 40, LVP 0 sur 40, avec la règle A) ; nombre de matchs refusés, par raison.

### 8.2 Témoins

Dossier `.ai/annexes_backlog_1206/temoins/M/`.

- Avant et après M.2 : réponses de la page du match, de Sessions, des Séries temporelles, de l'Escouade, des Tendances
  et de l'Explorateur pour un joueur et un périmètre fixes. Attendu : identiques, aux champs ajoutés près ; `is_mvp` et
  `is_lvp` inchangés.
- Sortie du `--dry-run` des 30 matchs.
- Avant et après M.8 : instantanés du tableau de l'Explorateur, colonnes non touchées identiques.
- Les mesures de ce rapport se rejouent avec quatre scripts jetables gardés dans le dossier temporaire de la session
  (sous-dossier `mvp`) ; ils ne sont pas versionnés.

## 9. Risques, et questions pour le user

### 9.1 Risques

- **Estimation des dégâts.** Le film qualifie lui-même ses dégâts d'estimation. La règle A ne les affiche jamais ; elle
  s'en sert pour dater une montée dont le total final est exact. Sa justesse en cours de match n'est mesurée que sur 9
  fins de manche. F11 peut la remplacer par des compteurs exacts.
- **Base modifiée après l'écriture.** Un rattrapage de médailles ou une statistique corrigée change le badge sans
  réécrire la passe. La page du match reste juste (alignement à la lecture, section 2.4). Les agrégats gardent au plus
  30 s d'écart par match concerné.
- **Joueur parti désigné LVP ou MVP.** Conséquence de la règle 7 : un absent peut tenir un rôle. C'est déjà vrai du
  badge de fin de match.
- **Vocabulaire.** « Placement » désigne deux choses dans le même tableau (question 3).
- **Coût de `DerivationsRev`.** Sa montée rejoue toutes les familles de dérivations des artefacts de l'horizon sur
  chaque installation, par lots bornés par cycle.
- **Découvertes à porter en section 13 du plan, non traitées.** Les éliminations parfaites du badge (1.3). L'en-tête de
  `scoreboard_extremes.go` décrit encore un portage Python et un seuil en « cellules », alors que le calcul est pondéré
  (règle 17 : à corriger quand M.1a touche le fichier). La ligne du MVP et du LVP dans le tableau des scores porte une
  bordure colorée à gauche (`MatchScoreboard.tsx`).

### 9.2 Questions ouvertes (décisions de produit)

1. **Dégâts infligés, dégâts subis et précision avant la fin du match.** Le film ne les donne pas en cumul exact.
   - A (recommandé) : estimation du film recalée sur le total final, signalée par une phrase dans l'info-bulle. Les onze
     colonnes comptent à chaque tranche.
   - B : ces trois colonnes ne comptent qu'à la dernière tranche. Plus simple, mais le titulaire change à la dernière
     tranche, pour cette seule raison, dans 14 matchs sur 80.
   - Dans les deux cas : item F11 au décodeur, pour passer aux compteurs exacts s'ils existent.
2. **Joueur parti en cours de match.** Recommandé : il reste classé avec ses statistiques figées, comme dans le badge de
   fin. L'autre choix (le sortir du classement à son départ) ferait contredire la dernière tranche par le badge chaque
   fois que le badge désigne un joueur parti.
3. **Nom de la colonne de l'Explorateur.** Recommandé : garder « Placement », validé sur la maquette, avec une
   info-bulle qui dit « place au tableau des scores ». À savoir : le même tableau affiche déjà « En placement » pour le
   classement.

**En bref**
Huit colonnes sur onze se lisent exactement dans le film à tout instant ; dégâts et précision n'ont qu'une estimation.
La dernière tranche se calcule sur le tableau final, donc elle est égale au badge par construction.
Les rôles se rangent dans une table de la base partagée, au patron de la part de menée, sans route neuve.

Décisions attendues :
- **Trancher la question 1** : estimation recalée (recommandée) ou colonnes ignorées avant la fin ; le calcul ne démarre pas sans elle.
- **Trancher la question 2** : un joueur parti reste classé (recommandé), pour que le badge et la dernière tranche concordent.
- **Confirmer la question 3** : la colonne garde le nom « Placement » malgré le badge « En placement » voisin.
