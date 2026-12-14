# Plan — refonte de la section Ascension, du coach et des objectifs d'escouade

- Date : 2026-12-13. Version cible : **8.4.0**. Effort : **lourd**.
- Branche : `feat/ascension-refonte`, dossier de travail `Downloads/Scripts/LevelUp-ascension`, créée depuis
  `release/v8.3.0` ; le chantier part avec la 8.3.0 (utilisateur, 2026-12-14) : fusion vers `release/v8.3.0`.
- Maquette de référence (validée par l'utilisateur le 2026-12-13, valeurs inventées) :
  https://claude.ai/artifact/HdVj87M4oKULJEhA4rFnLF — source : à copier dans `.ai/annexes/ascension/maquette.html` à l'étape 0.
- Contrat d'exécution : skill `plan-execution` + complément `levelup-plan`.

## 0. Objectif et critère de succès

Remplacer les quatre onglets Profil / Objectifs / Entraînement / Réalisations par trois onglets qui répondent chacun à une
question (comment je joue, sur quoi je travaille, ce que j'ai accompli), appuyés sur les mesures du film et comparés aux
autres joueurs des mêmes matchs ; réparer le coach ; rendre le bloc d'objectifs de la page Escouade toujours visible.

Succès observable :
1. `/ascension` affiche les onglets Profil, Progresser, Parcours, Tactique ; les anciennes adresses redirigent.
2. Le profil d'un joueur de 30 matchs ou plus sur la fenêtre montre six dimensions, chacune avec ses mesures, sa position
   parmi les joueurs des mêmes matchs et le nombre de matchs mesurés.
3. Toute suggestion du coach affichée porte une mesure que le serveur sait compter et la preuve qu'elle est à portée.
4. Une notification d'objectif réussi ouvre sa ligne dans le journal du Parcours.
5. Aucun modèle d'objectif du catalogue n'est sans mesure serveur (test).

## 1. Décisions

Décisions de l'utilisateur (messages du 2026-12-13) :

| # | Décision |
|---|---|
| D-1 | Trois onglets : **Profil**, **Progresser** (fusion Objectifs + Entraînement), **Parcours** (ex-Réalisations). Tactique inchangé. |
| D-2 | Six dimensions : Tir, Survie, Duels, Jeu d'équipe, Objectif, Ressources. Composition : §3.2. |
| D-3 | Pas de mesure « morts vengées par un coéquipier ». |
| D-4 | Les formules du LUSR et du score de performance ne changent pas. Le CSR est lu tel quel. Tout le reste est exploitable. |
| D-5 | Les mesures nouvelles de survie sont tentées, sous garde-fou de validité (D-14). |
| D-6 | Les mesures du film ne remontent pas au-delà de 12 mois. |
| D-7 | Les objectifs d'escouade entrent dans ce plan : bloc toujours visible, compact. |
| D-8 | Une suggestion du coach est un objectif **mesurable et atteignable**. |
| D-9 | Présentation compacte et peu verbeuse : un bon graphique ne reçoit pas de phrase. Le « Profil en bref » est un bloc de faits chiffrés, pas un paragraphe. |
| D-10 | Le prestige (niveau, points, bonus, amis) fait partie d'Ascension : points par objectif dans Progresser, bloc Prestige dans Parcours. |
| D-11 | Zones touchées : produites par un autre chantier en cours de fusion ; ce plan les lit, ne les calcule pas. |

Décisions de conception (pilote, tranchées ici pour que personne ne les prenne en route) :

| # | Décision |
|---|---|
| D-12 | **Position d'une mesure** = pour chaque match, rang du joueur en pourcentage parmi les joueurs humains du même match qui ont la mesure ; moyenne sur les matchs de la fenêtre. 50 = médiane. Une mesure où « moins est mieux » est inversée. Ex aequo au rang moyen (étape 0, E-6). Position d'une dimension = moyenne des positions de ses mesures présentes. Calcul à la lecture, aucune table nouvelle. |
| D-13 | **Fenêtres** : 30 jours, 90 jours (défaut), saison, 12 mois. Moins de 30 matchs dans la fenêtre : élargissement aux 50 derniers matchs, sans dépasser 12 mois. Sous 30 matchs au total : état « profil en construction ». |
| D-14 | **Garde-fou de validité** d'une mesure nouvelle (§6, N) : corrélation de la valeur du joueur entre matchs pairs et impairs de la fenêtre ≥ 0,4 sur les joueurs suivis de la base locale, ET écart de moyenne victoires/défaites de signe constant. Échec = mesure retirée avant tout affichage, item statué `[!]`. |
| D-15 | **Point fort** : position de la mesure ≥ 65. **À travailler** : ≤ 35. **En progression / en baisse** : écart de 10 points ou plus avec la fenêtre précédente de même durée. Minimum 20 matchs mesurés pour la mesure. Trois au plus de chaque côté, les plus éloignés de 50 ; zéro est un résultat valide. Constantes nommées dans le paquet d'analyse. |
| D-16 | **Profil type** = libellé de la dimension la plus haute (six libellés par langue). Égalité : ordre de D-2. |
| D-17 | **Palier suivant** : sur les playlists classées, écart en points de CSR ; ailleurs, écart en points de LUSR et contribution des 8 composantes. La lecture des composantes est bornée à la fenêtre (elle ne l'est pas aujourd'hui). |
| D-18 | **Mesurable** : un modèle d'objectif n'existe au catalogue que si le fournisseur de mesures sait le compter. Chaque modèle aujourd'hui sans mesure est branché s'il lit une colonne existante, retiré sinon. Liste fermée : annexe `etape0.md` § 0.3 (13 modèles branchés, 3 retirés ; grammaire : 9 métriques branchées, 2 retirées). |
| D-19 | **Atteignable** : une suggestion n'est proposée que si sa cible a été atteinte entre 3 et 12 fois sur les 20 dernières unités du joueur (match, session ou tranche selon le modèle). La preuve « k sur 20 » est servie avec la suggestion. |
| D-20 | **Cap du moment** = la campagne d'amélioration existante, renommée à l'écran. Les blocs « Pistes de progression », « Leviers prioritaires » et « Leviers calibrés » disparaissent de l'interface ; le moteur de patterns reste (cartes et modes, niveau au fil d'une session). |
| D-21 | **Journal du parcours** = union en lecture des objectifs terminés, arcs, records, jalons, séries, paliers gagnés. Aucune table nouvelle. |
| D-22 | L'ancienne route `/profile` et le paquet `progression/profile` sont supprimés quand leur dernier lecteur a migré (coach, orientation d'escouade, accueil) ; liste des lecteurs à l'étape 0. Zéro code mort. |
| D-23 | Bloc Escouade : la progression par membre est calculée en lecture seule au chargement ; l'évaluation qui écrit (réussite, points) tourne après chaque synchronisation d'un membre ; le bouton « Réévaluer » et sa route disparaissent. |
| D-28 | (utilisateur, 2026-12-13) Les défis officiels du jeu entrent dans Parcours : type « Défis du jeu » du journal (une ligne par défi terminé, date et XP) et graphique des défis terminés et de l'XP par semaine. Source : `challenge_snapshots` de la base du joueur (`status`, `xp_reward`, `snapshot_at`). Les notifications « défi terminé » et « défi ajouté » ouvrent `…/ascension/parcours?evenement=defi`. |
| D-29 | (utilisateur, 2026-12-13) La notification « objectif terminé » (compteur de récompenses de score de match) n'est plus émise. |
| D-30 | (utilisateur, 2026-12-13) La réussite d'un objectif d'escouade crédite des points de prestige à chaque membre (un événement par membre, une seule fois par objectif). |
| D-31 | (utilisateur, 2026-12-13) Les étapes d'arcs prédéfinis qui pointent vers un modèle inexistant sont rattachées au modèle existant équivalent ; aucun modèle créé. |
| D-32 | (utilisateur, 2026-12-13) L'atteignabilité d'un objectif d'escouade cumulatif se juge par session jouée ensemble, pas par match ni par durée calendaire (on ne joue pas toutes les semaines). |
| D-33 | (utilisateur, 2026-12-13) Les neuf mesures du profil sans modèle d'objectif (meilleur joueur, drapeaux, armes lourdes prises et rentabilisées, bonus pris et rentabilisés, équipement, temps près d'un coéquipier, distance au coéquipier) reçoivent un modèle au catalogue. |
| D-34 | (utilisateur, 2026-12-13) Suivi des propositions du coach dans un nouvel onglet d'administration « Coach » : entonnoir, découpage par mesure, part écartée par la règle d'atteignabilité ; même calcul que l'outil de réglage. |
| D-35 | (utilisateur, 2026-12-13) L'unité des cibles des modèles fabriqués par le coach est prouvée par un test puis corrigée dans ce chantier si le défaut est confirmé. |
| D-36 | (utilisateur, 2026-12-13) Les fonctions sorties de l'écran par la refonte reviennent, en actions discrètes dans leur bloc : changer de cap et pause, choisir ou créer un arc, « Rejoindre » un objectif d'escouade, mode pilote (gardé). |
| D-37 | (utilisateur, 2026-12-13) Le journal écrit « Cible atteinte : N » pour un objectif réussi ; la valeur réellement atteinte n'est pas conservée dans cette version. |
| D-38 | (utilisateur, 2026-12-13) Bouclier au début d'un duel perdu et isolement au frag restent dans le code, non servis, et sont jugés par le garde-fou après la régénération du parc des rejeux (geste de la release). |
| D-39 | (utilisateur, 2026-12-13) Un objectif d'escouade est réussi quand tous les membres inscrits ont atteint la cible ; un membre non inscrit ne bloque pas et n'est pas crédité. |
| D-40 | (utilisateur, 2026-12-13) Complément de périmètre, à faire dans ce chantier : aide en ligne mise à jour ; mode démo alimenté pour les pages nouvelles ; filtre « Tout / Classé / Hors classé » sur le Profil ; évolution des six dimensions dans le temps ; orientation et suggestions d'escouade exprimées dans les six dimensions ; distance des frags par arme dans la dimension Tir. |
| D-41 | (utilisateur, 2026-12-13) Le bonus de série est réellement appliqué : à la réussite d'un objectif, d'un arc ou d'un objectif d'escouade, le joueur reçoit en plus la part du multiplicateur de sa série en cours la plus longue, dans un événement de prestige séparé, une seule fois par réussite. Les points annoncés avant la réussite restent les montants de base. |
| D-42 | (utilisateur, 2026-12-14) Un arc actif reçoit des objectifs : action « Ajouter un objectif à l'arc » sur l'onglet Progresser, formulaire de création existant. Le serveur refuse un arc inconnu, clos ou d'un autre joueur. |
| D-43 | (utilisateur, 2026-12-14) Le cap se choisit parmi les six dimensions du Profil, libellés du catalogue. Un cap ouvert sur un ancien axe est abandonné au démarrage (échelles non convertibles) ; les caps clos gardent leur libellé au Parcours. |
| D-44 | (utilisateur, 2026-12-14) La case « Cible » du cap montre l'objectif accepté du coach sur la dimension du cap, dérivé à la lecture ; `LinkChallenge` supprimé. |
| D-45 | (utilisateur, 2026-12-14) Plafond de notifications : trois au plus par synchronisation, par ordre d'importance ; le reste est rangé déjà lu sous une ligne « N autres nouveautés » qui ouvre le Parcours, sans envoi natif ni externe. Pannes, nouvelle version, amis et médias hors plafond. Aucun émetteur de fin de session n'existe : pas de bilan séparé. |
| D-46 | (utilisateur, 2026-12-14) Le chantier part avec la 8.3.0 ; `release/v8.4.0`, créée puis supprimée le même jour, n'est plus la cible. |
| D-27 | Trois notifications nouvelles : objectif LevelUp réussi, arc terminé, niveau de prestige gagné. Elles portent l'identifiant de l'événement et ouvrent sa ligne du journal. |
| D-24 | Multi-titre : une mesure s'affiche si la capacité du titre existe ; une dimension sans aucune mesure est retirée. Aucun branchement sur le slug. |
| D-25 | Le bandeau d'astuces défilant, les widgets de l'accueil et le classement de prestige de Communauté ne changent pas. |
| D-26 | Un ADR neuf (anglais) décrit le profil par dimensions et la comparaison au match ; amendements des ADR 0014, 0015, 0020. |

Réservé à l'utilisateur : fusion vers `main`, retrait de la clé `coach_proactive_mode` de son `app_settings.json`
local (le défaut du code est déjà « activé »), vérifications à l'écran, vérification de la couverture du film en production.

## 2. Orchestration, modèles, coût

- Étape 0 : Fable, lecture seule. Revue finale : Fable.
- Pistes en parallèle après la fixation des contrats (§3), un dossier de travail par agent qui écrit, branches
  `feat/ascension-refonte-<piste>` fusionnées dans `feat/ascension-refonte` par le pilote.
- **Chemin critique** : §3 (contrats) → A1-A3 (profil) → C4 (coach lit le profil) → F2. Les pistes P, E et F1 ne
  dépendent que des contrats.
- Modèles : Sonnet pour A, C, N, P, E, F ; Haiku pour F7 (suppression du code débranché) et les manifests i18n.
- Coût annoncé avant lancement : environ 9 agents Sonnet + 2 Haiku + 1 revue. **Demander l'accord de l'utilisateur avant
  de lancer** (règle de quota).
- Gates lourds regroupés à la clôture (§9) : suite Go complète, `-tags=integration`, vitest complet, CI.

## 3. Contrats fixés avant de coder

### 3.1 Routes (toutes sous `/api/v1/players/{player_slug}/`)

| Route | Réponse |
|---|---|
| `GET ascension/profile?window=30d\|90d\|season\|12m` | `window{from,to,matches,film_matches,widened}`, `enough_data`, `type{key,label}`, `dimensions[{key,label,position,previous_position,measures[{key,label,value,reference,unit,higher_is_better,position,matches,source:"all"\|"film"}]}]`, `strengths[]` et `to_improve[]` (`{measure_key,label,value,reference,kind:"level"\|"trend"}`), `next_tier{scale:"csr"\|"lusr",current,next,gap,components[{key,label,gain}]}`, `contexts[{kind:"map"\|"mode",key,label,matches,win_rate_gap}]`, `session_curve[{rank,fda}]` |
| `GET ascension/progress` | `focus` (campagne active : axe, départ, actuel, cible, série lissée), `objectives[{id,label,source,tier,points,value,target,pace,expires_at}]`, `proposals[{id,label,why,measure,reach{hits,of},tier,points}]`, `arc{label,steps[{label,status,progress}]}` |
| `GET ascension/journey?kinds=&limit=` | `rating_year[{date,value}]`, `events[{id,kind,date,label,detail}]`, `prestige{level,points,next_threshold,bonus,weekly[{week,objectives,arcs,streak_bonus}],friends[{gamertag,points}]}`, `records[{metric,label,recent_best,career_best}]`, `calendar[{date,count}]`, `streaks[{from,to,status}]`, `next_milestones[{label,value,threshold}]` |
| `GET squads/{id}/challenges` (existant, étendu) | ajoute `members[{gamertag,value,target,reached}]` et `proposals[{template_id,label,why,points}]` |

Libellés résolus dans la langue de la requête (ADR 0040) ; clés stables séparées des libellés. Types de contrat web
réexportés de `generated.ts` après `make generate-types`.

### 3.2 Composition des dimensions (source : inventaire du 2026-12-13, à revérifier à l'étape 0)

| Dimension | Mesures (source « all » = `match_participants`, « film » = vues `_latest`) |
|---|---|
| Tir | précision générale (all) ; précision de l'arme la plus utilisée et part des têtes (film, `match_weapon_accuracy_latest`, filtre `sufficient`) ; dégâts par frag (all) ; frags parfaits par match (all) ; zones touchées (D-11, si fusionné) |
| Survie | durée de vie (all) ; dégâts encaissés par mort (all) ; recharges complètes de bouclier (film, `match_usage_players_latest`) ; part des morts isolées (film, `analysis/coordination`) ; N1, N2 |
| Duels | premiers frags pour une première mort (all) ; distance médiane des frags et des morts (film, `analysis/weapon_range`) ; frags bouclier à zéro, vengeances (film, `match_usage_players_latest`) |
| Jeu d'équipe | assistances par match (all) ; frags préparés, part des appuis (film, `coordination/bloc_appui`) ; vies près d'un coéquipier, distance médiane au coéquipier (film, `match_life_placement_latest`) ; part du temps meilleur joueur (film, `match_role_timeline_latest`) ; N3 |
| Objectif | parts prendre / défendre / tenir, éliminations liées à l'objectif (all, `narrative/objective_*`) ; prises de drapeau nettes (film) |
| Ressources | armes lourdes prises et frags par arme lourde prise, bonus pris et frags sous bonus, part de l'équipement utilisé (film, `match_pad_pickups_by_tier_latest`, `match_usage_players_latest`) |

Hors dimensions : niveau au fil d'une session et cartes/modes (moteur `analysis/patterns`), palier suivant (D-17).

## 4. Spécification de l'interface

La maquette fait foi pour la structure et l'ordre des blocs. Règles : titre neutre sans possessif + (i) + graphique +
légende en bas ; pas de phrase sous un graphique (D-9) ; quatre tailles de texte de l'app ; pas de bordure colorée à
gauche ; « FDA », jamais « KDA » ; états vides en pointillé ; couleurs par jetons ; graphiques sous `components/charts/`.

- **Profil** : Profil en bref (profil type, points forts, à travailler) · Six dimensions (positions, variante radar non
  retenue) · Détail d'une dimension (tableau TanStack, une dimension à la fois) · cartes de preuve des points forts et à
  travailler (une par entrée de `strengths` / `to_improve`) · Palier suivant · Cartes et modes.
- **Progresser** : Cap du moment · Objectifs en cours · Suggestions du coach (pourquoi, mesure et portée, Accepter /
  Ignorer) · Arc en cours.
- **Parcours** : Note et événements sur 12 mois · Prestige · Prestige des amis · Défis du jeu par semaine · Journal (filtres par type dont « Défis du jeu », ligne ciblée
  par `?evenement=<kind>:<id>`) · Records · Activité et séries · Prochains jalons.
- **Escouade** : bloc « Objectifs d'escouade » sous le bandeau de chiffres, deux états (objectif en cours avec une barre
  par membre ; sans objectif avec propositions et bouton « Lancer »).

## 5. Étape 0 — instruction sur pièces (Fable, lecture seule)

Sortie : `.ai/annexes/ascension/etape0.md`. Chaque item se clôt par un fait vérifié et sa référence de fichier.

- [x] 0.1 Copier la source de la maquette en annexe.
- [x] 0.2 Rouvrir chaque source de §3.2 : table ou fonction, colonnes, couverture « tous les joueurs du match », seuils.
      Corriger §3.2 en place.
- [x] 0.3 Dresser la liste fermée des modèles de `config/titles/halo_infinite/challenges/templates.toml` et des métriques
      de `config/coach_advisor/synthesis_grammar.toml` : mesuré / branchable (colonne) / à retirer. Référence :
      `platform/duckdb/prestige/prestige_baseline_provider.go` (`mapMetricToColumn`).
- [x] 0.4 Lister les lecteurs de `GET /profile` et de `progression/profile` (web et Go) : D-22.
- [x] 0.5 Lister les signaux du coach sans effet (`progression/coach_advisor/signals.go`, `progression/coach/generator.go`,
      `api/wire/post_sync_progression.go`) et, pour chacun, la correction retenue parmi : réparer, retirer.
- [x] 0.6 Vérifier comment les notifications d'objectif sont émises (`api/wire/post_sync_deltas.go`) : lesquelles portent
      un objectif LevelUp, lesquelles un défi du jeu.
- [x] 0.7 Vérifier le coût de la progression par membre d'un objectif d'escouade (D-23) : ce que fait l'évaluation
      aujourd'hui, ce qu'elle écrit.
- [x] 0.8 État du chantier des zones touchées : fusionné ou non, table et vue à lire.
- [x] 0.9 Mesurer D-12 sur une copie de la base partagée : durée de la requête de positions sur 90 jours et 12 mois pour
      un joueur suivi. Seuil : 500 ms sur 12 mois ; au-delà, l'étape 0 propose le cache serveur invalidé au sync.
- [x] 0.10 Appliquer la grille `plan-review` + `levelup-plan` à ce plan corrigé ; écarts listés en tête de l'annexe.

Gate : annexe écrite, §3 corrigé, accord de l'utilisateur sur les écarts qui changent une décision.

**Étape 0 close le 2026-12-13** : annexe `.ai/annexes/ascension/etape0.md`, neuf écarts E-1 à E-9 reportés dans ce plan. Reste à l'utilisateur : la destination des deux notifications du jeu (E-3).

## 6. Pistes Go

### Piste A — profil (chemin critique)

- [x] A1 Paquet pur `internal/analysis/playerdims` : types des mesures, position (D-12), dimension, points forts et à
      travailler (D-15), profil type (D-16). Tests unitaires par règle, dont « zéro point faible ».
- [x] A2 Lectures sous `platform/duckdb/profilerepo` derrière un port de `port/` : valeurs par match du joueur et des
      autres joueurs des mêmes matchs, bornées par la fenêtre, vues `_latest`, fuseau canonique. Tests `:memory:`.
- [x] A3 Service `internal/service/ascension` (fenêtres D-13, capacités D-24, palier D-17, contextes, courbe de session)
      et handler `GET ascension/profile`. Tests avec ports simulés et `httptest`. Catalogue i18n des libellés.
- [x] A4 Lecture des composantes LUSR bornée à la fenêtre ; test qui échoue sur une lecture sans borne.
- [x] A5 Compléments : frags préparés, morts isolées, distance des frags et des morts servis avec position (ou retirés du
      catalogue avec la raison) ; contextes et courbe de session bornés par la fenêtre, sans plafond de 500 matchs ; écart de
      CSR de la playlist classée la plus jouée (D-17) ; clés de capacité vérifiées dans `capabilities.toml`.

Gate A : `cd apps/go-api && go test ./internal/analysis/playerdims/... ./internal/service/ascension/... ./internal/platform/duckdb/profilerepo/... ./internal/archlint/...` ; mesure 0.9 rejouée sur la route.

### Piste N — mesures nouvelles (après A1)

- [x] N1 Part des morts en infériorité numérique : coéquipiers vivants de `match_death_context_latest` contre adversaires
      vivants au même instant, lus dans `match_lives_latest` (E-5) : lecture seule, aucune table. Fait : famille `outnumbered` (`profilerepo/dims_outnumbered.go`), mesure gardée D-14, servie seulement avec un verdict favorable (`playerdims/validity.go`).
- [x] N2 Bouclier du joueur au début d'un duel perdu : dérivation depuis l'artefact de rejeu, rangée par la recette des
      tables dérivées du film (append-only, vue `_latest`, `BatchBuilder`), commande de rattrapage sur les matchs déjà lus. Fait avec N3 : deux colonnes de `match_usage_players` (écart au recette `perfect_kills`, pas de table neuve), `analysis/duelfacts`, rattrapage `levelup backfill-usage-summary` (révision `lu4`).
- [x] N3 Isolement au moment d'un frag : même recette que N2, même passe.
- [x] N4 Garde-fou D-14 sur N1, N2, N3 : rapport chiffré en annexe ; chaque mesure est gardée ou retirée. Outil fait : `levelup ascension-validity --base <copie>` ; verdicts à consigner dans `playerdims/validity.go` après mesure sur copie (aucune mesure servie sans verdict). Mesuré le 13/12 sur copie : N1 écartée (corrélation pairs/impairs -0,93), N2 et N3 non mesurables (artefacts de schéma 128, régénération du parc requise) ; rapport : `.ai/annexes/ascension/n4_validite.md`.

Gate N : `go test -tags=integration ./internal/persist/... ./internal/sync/...` ; rapport N4 ; aucune régénération de rejeu.

### Piste C — coach et catalogue

- [x] C1 Catalogue mesurable (D-18) selon la liste 0.3, dont le modèle « dégâts par minute » ramené à un taux (E-8) ; test qui parcourt le catalogue et la grammaire et échoue sur
      un modèle sans mesure.
- [x] C2 Règle d'atteignabilité (D-19) dans `coach_advisor`, preuve servie dans la proposition ; tests des bornes 3 et 12.
- [x] C3 Signaux selon la liste 0.5 : baisse alimentée, signaux sans effet réparés ou retirés avec leurs tests.
- [x] C4 Le coach lit `to_improve` du nouveau profil au lieu des axes du radar ; `why` = la mesure et sa référence.
- [x] C5 `GET ascension/progress` (cap = campagne, objectifs avec rythme et points, propositions, arc).
- [x] C6 Notifications (D-27) : trois catégories nouvelles émises à la réussite d'un objectif, à la fin d'un arc et au
      gain d'un niveau de prestige, `target_route` vers `…/ascension/parcours` avec `evenement=<kind>:<id>`, textes
      dans chaque langue. Les deux notifications de compteurs du jeu : destination selon la décision de l'utilisateur (E-3).
- [x] C9 Notifications du jeu (D-28, D-29) : émission de « objectif terminé » supprimée avec ses textes et un test qui
      interdit sa réémission ; « défi terminé » et « défi ajouté » routées vers `ascension/parcours` avec
      `evenement=defi`.
- [x] C10 Arcs prédéfinis (D-31) : les trois étapes orphelines (arme de puissance, FDA, précision « sur une session ») rattachées aux modèles existants ; test qui refuse une étape d'arc sans modèle au catalogue.
- [x] C11 Neuf modèles d'objectifs pour les mesures du profil sans modèle (D-33), mesurables (D-18) et soumis à la portée (D-19) ; le coach les propose depuis les points à travailler du profil.
- [x] C12 Unité des cibles des modèles fabriqués par le coach (D-35) : test d'acceptation, correction à la source si le test échoue.
- [x] C13 Route d'administration du suivi des propositions du coach (D-34), calcul partagé avec l'outil de réglage.
- [x] C14 Plafond des cibles fabriquées par le coach à l'échelle de leur métrique ; pas de proposition quand la cible bornée n'est plus un effort.
- [x] C7 Textes : aide du réglage du coach (défaut activé) ; « Interrompue le » partout.
- [x] C8 Suppression de `progression/profile` et de l'ancienne route une fois les lecteurs de 0.4 migrés (D-22).
      Témoin avant/après : sortie de `GET squads/{id}/orientation` et liste des propositions du coach sur un jeu de
      matchs fixe, capturées avant, comparées après.

Gate C : `go test ./internal/progression/... ./internal/prestige/... ./internal/api/...` ; test C1 vert ; recherche
`grep -rn "progression/profile" apps/go-api` vide.

### Piste P — parcours et prestige

- [x] P1 `GET ascension/journey` : journal (D-21), note sur 12 mois, records, calendrier, séries, prochains jalons.
- [x] P2 Prestige : points par semaine et par source depuis `prestige_events` (premier lecteur de ce registre), bonus de
      série en cours, total des amis.

- [x] P3 Défis du jeu (D-28) : genre `defi` dans `events` (date = première capture à l'état terminé, XP, titre dans la
      langue de la requête), et `game_challenges[{week,completed,xp}]` sur 12 semaines dans `ascension/journey`.

Gate P : `go test ./internal/service/... ./internal/api/handlers/...` ; `make generate-types` sans diff résiduel.

### Piste E — objectifs d'escouade (serveur)

- [x] E1 Progression par membre calculée en lecture seule par `GET squads/{id}/challenges` ; évaluation avec écriture
      branchée après synchronisation ; route `POST squad-challenges/{id}/evaluate` supprimée (D-23).
- [x] E2 Propositions d'escouade avec leur motif, soumises à D-18 et D-19.
- [x] E3 Points de prestige à la réussite d'un objectif d'escouade (D-30), crédit unique par membre et par objectif ; règle de portée D-19 appliquée aux propositions d'escouade (non faite en E2).
- [x] E4 Portée des objectifs d'escouade cumulatifs jugée par session commune (D-32).
- [x] E5 Champs attendus par les pages : règle du modèle sur une proposition d'escouade, points d'un objectif d'escouade, seuils de niveaux, date d'interruption d'une série, ligne de journal du niveau de prestige, détail chiffré des lignes d'objectif.

Gate E : `go test ./internal/prestige/... ./internal/api/handlers/...`.

## 7. Piste F — front

- [x] F1 Routes et navigation : onglets D-1, redirections de `ascension/objectifs`, `ascension/coaching`,
      `ascension/realisations` (paramètres de recherche conservés), `validateSearch` sur `parcours`, titres de page.
- [x] F2 Onglet Profil (dépend de A3).
- [x] F3 Onglet Progresser (dépend de C5).
- [x] F4 Onglet Parcours (dépend de P1, P2).
- [x] F5 Bloc Escouade (dépend de E1, E2) ; l'ancien bandeau repliable est supprimé.
- [x] F8 Onglet d'administration « Coach » (D-34, dépend de C13).
- [x] F9 Fonctions remises à l'écran (D-36) : changer de cap et pause, choisir ou créer un arc, mode pilote, « Rejoindre ».
- [x] F6 i18n : chaque langue de `config/locales.toml`, anglais américain.
- [x] F7 Suppression des composants, hooks, clés de requête et textes débranchés par F1 à F5, avec leurs tests.
      Témoin avant/après : `npx vitest run --maxWorkers=4` (nombre de fichiers et de tests) et `tsc -b` propres des deux côtés.

Chaque item front démarre sur une fixture conforme à §3.1, puis se branche sur la route. Gate F par item :
`npx vitest run src/features/ascension src/features/squad --maxWorkers=2`, `make check-types`,
`node tools/lint-cross-feature-imports.mjs`.

## 7 bis. Complément de périmètre (D-40)

- [x] G1 Aide en ligne : entrées Ascension, Objectifs, Arcs, Prestige, Coach, mode pilote réécrites pour les onglets Profil, Progresser, Parcours (fr et en-US).
- [x] G2 Mode démo : le jeu de démonstration alimente profil par dimensions, progression, parcours (dont défis du jeu), objectifs d'escouade et suivi du coach ; test qui échoue si une page nouvelle est vide en démo.
- [x] G3 Profil : paramètre de périmètre `scope` (all, ranked, social) sur `ascension/profile`, positions et contextes recalculés sur les seuls matchs du périmètre ; sélecteur sur l'onglet, porté par l'adresse.
- [x] G4 Profil : évolution des six dimensions (`dimension_history`, une valeur par dimension et par tranche de la fenêtre, tranche absente si trop peu de matchs) ; six petites courbes sur l'onglet.
- [x] G5 Escouade : orientation d'escouade et biais des suggestions calculés sur les six dimensions (plus sur les composantes de la note) ; l'écran d'orientation parle le même vocabulaire que le Profil.
- [x] G6 Profil, dimension Tir : distance des frags par arme (`weapon_ranges`, armes les plus utilisées, médiane et intervalle interquartile, nombre de frags), affichée dans le détail de la dimension.

## 8. Vérifications à l'écran (utilisateur, groupées à la fin)

Ajoutées à l'artefact de la collection `verifs` sous le préfixe `asc-` : un item par bloc de §4, plus la notification
qui ouvre sa ligne et les deux états du bloc Escouade.

## 9. Clôture (pilote)

- [x] Z1 Revue adversariale du diff cumulé (skill `adversarial-review` + `levelup-revue`), une ronde ; P0 et P1 corrigés.
- [x] Z2 Gates complets : `cd apps/go-api && go test ./...`, `go test -tags=integration ./...`, `make go-api-lint`,
      `npx vitest run --maxWorkers=4`, `make check-types`.
- [x] Z3 ADR (D-26), `CLAUDE.md` si une règle change, `.ai/project_map.md`, entrée de `.ai/thought_log.md`,
      `.ai/REGISTRE_REPORTS.md`, backlog purgé des entrées traitées.
- [ ] Z4 Skill `delivery-checklist` + `levelup-livraison`, puis PR vers `release/v8.3.0` (D-46), CI verte.

## 10. Règles d'exécution

Ordre strict dans une piste ; une étape est close quand son gate est passé et ses items statués `[x]`, `[~]` (référence)
ou `[!]` (justification écrite) ; aucune case vide à la clôture ; aucun correctif hors périmètre (§12) ; vérifier sur
pièces avant de coder et avant de cocher ; le fichier du plan est mis à jour dans le commit de l'étape.

## 11. Blocages connus

| Blocage | Contournement |
|---|---|
| Cible de fusion | `release/v8.3.0` (D-46) ; release fusionnée dans la branche le 2026-12-14. |
| Zones touchées non fusionnées au début de F2 | La ligne « zones » est omise ; item statué `[~]` avec renvoi au chantier. |
| La couverture du film en production n'est pas mesurée (98 à 100 % sur 12 mois sur le poste de développement) | Vérification par l'utilisateur avant la mise en ligne ; la fenêtre affiche toujours le nombre de matchs mesurés. |
| Films de plus de 12 mois lus à moins de 50 % | D-6 et D-13. |

## 12. Découvertes

- 2026-12-13 — l'évaluation d'un objectif d'escouade ne tourne qu'au clic : traité par E1 (dans le périmètre).
- 2026-12-13 — le modèle « dégâts par minute » mesure un total : traité par C1 (dans le périmètre).

## 13. Reprise de session

Lire §14 puis les cases de §5 à §9 ; `git log --oneline -15` sur `feat/ascension-refonte` ; reprendre au premier item
non statué de la piste en cours.

## 14. Journal d'exécution

- 2026-12-13 — plan écrit après cadrage avec l'utilisateur (maquette validée, D-1 à D-11). 
- 2026-12-13 — étape 0 close (annexe `etape0.md`). Calcul des positions mesuré à 0,24 s sur 12 mois : pas de cache. Neuf écarts reportés ; D-23 précisée, D-27 ajoutée. Suite : accord de l'utilisateur sur E-3 et sur le lancement des agents (coût §2).
- 2026-12-13 — l'utilisateur confirme le retrait des trois modèles (E-1) et autorise les agents. E-3 sans réponse : les
  notifications de compteurs du jeu pointent vers la page Carrière (proposition du pilote, à confirmer). Zones touchées :
  toujours absentes de `release/v8.3.0` locale et distante à 15 h ; ligne « zones » omise par la piste A. Première vague
  lancée : piste A (`feat/ascension-refonte-a`), piste C sans C4, C5, C8 (`-c`), pistes P et E (`-pe`).
- 2026-12-13 — l'utilisateur valide D-28 et D-29 (P3 et C9 ajoutés). XP et état terminé des défis du jeu vérifiés en
  base du joueur (`challenge_snapshots.xp_reward`, `status`). Zones touchées : sans décision, restent hors de ce plan.
- 2026-12-13 — piste A rendue et vérifiée (tests rejoués par le pilote), fusionnée. A1 à A4 faits ; manquent au contrat :
  quatre mesures non lues (frags préparés, morts isolées, distance des frags, distance des morts), contextes et courbe de
  session plafonnés à 500 matchs, CSR non servi, clés de capacité du placement déduites. Item A5 ouvert pour ces quatre
  points, confié au même agent. Piste F lancée sur F1 et F2 (`feat/ascension-refonte-f`).

- 2026-12-13 — pistes C (C1, C2, C3, C6, C7, C9) et P+E (P1 à P3, E1, E2) fusionnées ; deux raccords à la fusion (filtre des suggestions d'escouade sur la table des expressions, crochet après sync) ; rejeu du pilote : un garde-fou de mention corrigé. A5 commité par le pilote (le commit de l'agent avait été refusé par gofmt). L'utilisateur valide D-30 et D-31 (E3 et C10 ajoutés).
- 2026-12-13 — A5, F1+F2, C4+C5+C10 et E3 fusionnés. Rejeux du pilote sur la branche intégrée : tests Go ciblés, archlint et intégration (persist, sync, prestige) verts avant C4/C5/E3 ; typage web vert, vitest ciblé 5997 verts et 1 échec (garde des titres de section sur une carte de F2, F2 reste ouvert). Lancés : piste N (worktree a), F3+F4+F5 et correctif F2 (worktree f). Découverte : neuf mesures du profil sans modèle d'objectif au catalogue.
- 2026-12-13 — piste N fusionnée (mesures non servies tant que le garde-fou n'a pas de verdict ; mesure sur copie relancée chez l'agent, la copie n'étant pas migrée). E4 fusionné. Régression vue après la fusion de N : test de liste fermée du coach, confiée à C11. L'utilisateur valide D-32 à D-35 (C11, C12, C13, E4, F8).
- 2026-12-13 — N4 mesuré sur copie : morts en infériorité numérique écartée (pairs/impairs -0,93 sur 3 joueurs), bouclier au duel perdu et isolement au frag non mesurables (parc de rejeux au schéma 128), rapport en annexe. F2 à F5 fusionnés ; la suite web complète reste à rejouer par le pilote (Z2). Écarts de F : le changement de cap, la création d'arc et les arcs prédéfinis, le mode pilote, la pause de campagne et « Rejoindre » ne sont plus à l'écran (hors maquette) : décision de l'utilisateur demandée. E5 lancé.
- 2026-12-13 — C11 à C13 fusionnés, tests ciblés du pilote verts (dont la liste fermée du coach). C11 : huit modèles ; la distance au coéquipier reste sans modèle (« moins est mieux » non jugeable par l'évaluateur). C12 : défaut confirmé par test puis corrigé. C13 : l'état « vue » n'est enregistré nulle part, absent du suivi. Découvertes : cibles des huit modèles estimées, non calibrées ; cible fabriquée non plafonnée pour une part. F8 lancé.
- 2026-12-13 — E5 et F8 fusionnés, tests ciblés du pilote verts. Limite E5 : le journal écrit « Cible atteinte : N » (valeur finale non conservée, unité non fiable). Lancés : raccord web des champs, part web de C8 et F7 (worktree f) ; C14 puis part serveur de C8 avec témoins avant/après (worktree c). En attente de l'utilisateur : fonctions retirées de l'écran par F3 à F5, sort de N2 et N3.
- 2026-12-13 — C14 et C8 (serveur) fusionnés, témoins avant/après tenus par l'agent. Revue adversariale du serveur (Fable, une ronde) : P0 aucun ; P1 double crédit d'escouade (verrou par instance), armes lourdes prises sans zéro, suggestions du coach recréées à chaque sync, deux règles de réussite d'escouade (tranchée : D-39) ; P2 niveau de prestige non annoncé, lecture des matchs communs par modèle, révision du résumé d'usage. Corrections lancées (worktree c), un test qui reproduit par constat. Suite Go complète du pilote : un échec (xuid de test hors registre, corrigé, rapport N4 anonymisé) ; intégration sync hors délai à 10 min sous charge, à rejouer.
- 2026-12-13 — Corrections de la revue du serveur fusionnées (double crédit par écriture conditionnelle du dépôt, armes lourdes à zéro, suggestions non recréées, niveau annoncé, lecture unique des matchs communs, révision du résumé d'usage, règle unique des inscrits D-39) et C15 (cap en pause servi). Puis, sur demande de l'utilisateur de traiter les découvertes au lieu de les noter : annonce de niveau aux membres par xuid, suggestion et arc acceptés non reproposés tant qu'ils sont en cours, zéros des mesures d'usage quand le film est lu. Recharges de bouclier : une ligne absente reste « non mesuré » (tranché par l'utilisateur : un match entier sans recharge n'existe pratiquement pas).
- 2026-12-13 — D-41 : bonus de série crédité (événement séparé de genre série, une fois par réussite, objectifs, arcs et objectifs d'escouade) et montant annoncé = base + bonus. F9, G1 à G6 fusionnés, écrans compris (pause, reprise et clôture du cap ; membres inscrits ; périmètre ; évolution à tranches adaptatives ; distance des frags par arme ; orientation d'escouade en six dimensions). Constats nés du chantier traités : cibles « au plus » et deux modèles, calibrage des dix modèles (annexe calibrage_modeles.md ; échantillons minces sur trois modèles), titre du suivi après synchronisation, garde des arcs, prochain palier en un exemplaire, unité des distances, palier classé lu en CSR. Fusions vérifiées par build, vet et tests ciblés du pilote ; suite complète et intégration à rejouer en Z2.
- 2026-12-13 — Échange avec la session « précision par arme » : son contrat change dans la 8.3.0 (zones du corps) ; aucun code de ce chantier n'en dépend ; au rebase, reprendre la version de la release et régénérer le contrat. En cours : mesure d'équipement (rapport présenté comme une part), revue adversariale du web (Z1, seconde moitié), compléments de l'ADR 0053.
- 2026-12-14 — Z1 clos : revue adversariale du web (Fable, une ronde), P0 aucun, 7 P1 et 10 P2 tous corrigés et fusionnés (objectif d'escouade réussi encore « en cours », notification d'étape d'arc, journal filtré sur une liste tronquée, arc libre invisible, abandon d'arc disparu puis remis avec « garder les objectifs », caps clos au journal, textes faux, changement de cap atomique côté serveur, erreurs avalées, invalidations, code mort, doublons avec garde). Mesure d'équipement : rapport « utilisations par équipement pris », unité ratio. Z3 clos : ADR 0053, amendements 0014, 0015, 0020, cartographie, commandes, skills, thought_log. 18 vérifications à l'écran ajoutées à l'artefact verifs (préfixe asc-).
- 2026-12-14 — Z2 sur la branche intégrée : suite Go entière verte (d9afd01deb), intégration entière verte après abaissement d'un plafond archlint (437fd1602b), suite web entière verte chez l'agent (18 550 tests, tsc, eslint 0 erreur, knip), lint Go à 0 après correction des 42 constats du chantier (e369530b58, paquet coach_advisor renommé coachadvisor) ; build, vet et tests ciblés du pilote verts après ce dernier commit. À rejouer une fois après le dernier lot : suite Go entière et intégration.
- 2026-12-14 — Décisions utilisateur attendues : arc créé à la main (ajouter un objectif à l'arc, ou retirer « Créer un arc ») ; case « Cible » du cap (LinkChallenge sans appelant : brancher ou supprimer) ; vocabulaire du cap (six dimensions du Profil ou axes de l'ancien radar). Z4 bloqué tant que release/v8.4.0 n'existe pas.
- 2026-12-14 — D-42 à D-46. `release/v8.3.0` fusionnée dans la branche (355f044572) : éliminations parfaites du film retirées comme dans la release, mesures de duel gardées, révision du calcul d'usage passée à lu5 (lu4 désignait deux calculs). D-42 fusionné (084a518cc0), D-43 et D-44 fusionnés (7aa6df7b8b, une assertion de test corrigée par le pilote). Vérifié par le pilote : build, vet, tests Go ciblés, tsc, vitest ciblé (287 fichiers, 3124 tests). D-45 chez son agent (correction de la perte du lot sur bail saturé demandée). Restent : fusion de D-45, revue du lot D-42 à D-45, Z2 rejoué, Z4.
- 2026-12-14 — D-45 fusionné (plafond, lot retenu sur échec d'écriture). Revue adversariale des lots du jour (Fable, une ronde) : P0 et P1 aucun, 6 P2 et 7 P3, tous corrigés et fusionnés sauf la portée du plafond par joueur et non par titre (préexistant, Halo 5 inactif). Choix du pilote : cap refusé sans match comparé, série absente avec log sur lecture en échec, ancien vocabulaire du radar gardé côté coach (lecteurs : modèles et arcs). Z2 sur la branche complète (7ed9a430bd) : lint Go 0 constat, suite Go entière verte, intégration entière verte après correction d'une assertion périmée (017d54750c), suite web entière 18 747 verts et 2 échecs d'environnement rejoués verts (dépendances en retard, délai sous charge), tsc et eslint 0 erreur. Trois commits de la release repris ensuite (web du rejeu 3D, hygiène du disque), build vert. Découverte hors chantier : le cycle de synchronisation automatique n'émet pas les notifications d'après-match (session à part préparée).
