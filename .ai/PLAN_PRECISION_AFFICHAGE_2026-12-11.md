# Plan : affichage de la précision (générale, par arme, tête ou corps)

Date : 2026-12-11. Plan accepté par le user le 2026-12-11 ; implémentation lancée plus tard, à sa demande.
Contrat d'exécution : skill `plan-execution` (avec `levelup-plan`). Ce plan fait foi sur la
maquette pour tout ce qu'il écrit ; pour le reste, la maquette fait foi.

- Maquette validée par le user le 2026-12-11 : `.ai/annexes_precision_affichage/maquette/index.html`
  (artefact publié, même contenu). Les états à reproduire sont dans la section 4 ; tout écart non listé là est un défaut.
- Mesure de concordance de la catégorie par touche : `.ai/annexes_rejeu_3d_hindsight/concordance_categorie.md`
  (93 % des têtes retrouvées, 0,05 % de fausses têtes ; décision du user : suffisant).
- Entrée du backlog : `.ai/BACKLOG.md`, section « précision », « Affichage de la précision générale, par arme et par
  zone de touche ».

## 0. Objectif et critère de succès

Remplacer les blocs de précision actuels par un seul bloc « Précision » (barre des tirs : tête, corps, manqué), le
poser sur la vue du match, et décliner sur Sessions (comparaison comprise), Escouade, Séries temporelles, Synthèse
et Tendances (carte de chaleur par arme). Halo Infinite a les trois lectures ; Halo 5 a le même bloc sans la tête.

Critère de succès observable :
1. Chaque page de la section 4 montre le bloc dans tous les états listés, conforme ligne à ligne au tableau de
   conformité (section 4.9), vérifié par le pilote sur les données du poste puis par le user à l'écran.
2. La part des têtes est servie pour les matchs anciens comme pour les nouveaux, sans geste du user (rattrapage au
   démarrage, D-9), et vaut 0 pour les armes sans tir à la tête.
3. Les blocs remplacés n'existent plus (code, tests, champs d'API, clés de traduction) ; les chiffres isolés gardés
   (D-4) n'ont pas bougé.

Branche d'intégration : `feat/precision-affichage`, tirée de `release/v8.3.0` (D-14). Une branche et un worktree par
piste, dans le dossier parent du clone (jamais `C:\t`).

## 1. Décisions

Décisions du user (2026-12-11), à ne pas rouvrir :

- **D-1** Forme : la barre des tirs (variante A de la maquette). Les variantes « barre et losange » et « nuage » ne sont
  pas construites.
- **D-2** Part des têtes = touches à la tête / touches **des armes qui peuvent toucher la tête**, affichée « têtes
  29 % des touches ». Le calcul sur les tirs est écarté.
- **D-3** Remplacer cinq blocs : `WeaponAccuracyChart` dans Synthèse, dans le résumé de Séries temporelles et dans la
  carte des frags de Sessions ; « Précision par rôle » d'Escouade (`SquadWeaponAccuracyBarsChart`) ; la carte
  « Précision » des graphes de performance d'Escouade (`SquadPerformanceCharts`).
- **D-4** Garder sans changement : la colonne du tableau des scores, les tuiles de l'Explorateur, l'Accueil, Comparer,
  le record de Synthèse, les distributions de Séries temporelles, la matrice et la comparaison victoire / défaite de
  Tendances.
- **D-5** Sessions : une ligne par arme. En comparaison (vue compacte et tiroir), les mêmes armes dans le même ordre
  des deux côtés ; une arme absente d'une session reste à sa place, grisée.
- **D-6** Tri dans l'en-tête du bloc : liste « Nombre de tirs » / « Précision » et bouton croissant / décroissant. Aucune
  liste déroulante hors du bloc.
- **D-7** Tendances : une carte « Précision par arme » en carte de chaleur, armes × 12 mois puis horizons, groupes
  « Précision » et « Têtes, en part des touches », sur le modèle de la matrice du haut.
- **D-8** Halo 5 : le même bloc, précision seule (pas de tête ni de corps).
- **D-15** Infobulle concise et factuelle (texte exact en 4.8).

Décisions prises par ce plan (réversibles par le user avant le lancement ; sans contre-ordre, elles s'appliquent) :

- **D-9** Données : le nombre de touches à la tête par joueur et par arme est compté dans `hits[]` du document de
  rejeu (catégorie `Headshot` seule ; `HeadshotMultiplier` n'est pas une tête), écrit dans la même passe que la
  précision par arme, et rattrapé **au démarrage** du serveur par une révision rangée dans le `sync_meta` partagé
  (modèle : `sync/kickoff.Backfill` et `api/wire/registry_kickoff_revision.go`, ADR 0050). La commande
  `levelup backfill-weapon-accuracy` appelle la même fonction. Motif : le bureau des autres joueurs n'aurait jamais
  les têtes des matchs anciens avec une commande à lancer à la main.
- **D-10** Têtes connues pour un match si le document porte au moins une touche catégorisée (n'importe quelle
  catégorie) ; sinon têtes inconnues (NULL), jamais 0. Les builds 1.8 et antérieurs n'ont aucune catégorie : têtes
  inconnues. Les builds 1.10 et 1.11 voient moins de têtes (62 à 81 %) : montrés quand même, l'aide (i) dit « un peu
  sous-estimée ». Si l'étape 0 trouve dans le document un indicateur explicite de lecture des catégories, il remplace
  cette règle.
- **D-11** Arme « sans tir à la tête » : déduite des données, sur toute la base partagée du titre. Une arme est « à
  tête » si ses touches à la tête valent au moins 0,5 % de ses touches et au moins 1 ; sinon « sans tête ». Le seuil
  absorbe les fausses têtes isolées (0,05 %). Il est contrôlé au gate de B1 sur le parc (liste écrite dans l'annexe).
  **Amendé le 2026-12-13, décision du user (« on a assez de données pour la figer à ce stade ») : la déduction par la base est retirée.** La liste des armes SANS tête est figée dans `config/titles/halo_infinite/mappings/weapon_names.toml` (table `[weapons_without_head]`), mesurée sur le parc du poste avec la règle E-2 (annexe, « Liste figée des armes sans tête »). Une arme absente de la liste est à tête : une arme neuve, ou une petite base (bureau neuf, démo), montre le rose dès le premier match (constat P2-1 de la revue finale). Halo 5 n'a pas de liste (pas de têtes). Retirés avec le code mort : `HeadCapableWeapons` et ses seuils, `LoadWeaponHeadTotals`, son cache et son invalidation par `PersistPass`. B3.2 et B4.1 se lisent avec cet amendement.
- **D-12** « Toutes armes » : précision tirée du compteur du jeu (tirs et touches de la feuille du match), sur tous
  les matchs du périmètre ; à défaut de compteur (Halo 5), somme des armes. Jamais « ≈ » quand elle vient du compteur.
  Part des têtes : têtes / touches des armes à tête, sur les seuls matchs où les têtes sont connues. Largeur rose de
  la barre = précision × (têtes / touches de toutes les armes, mêmes matchs).
- **D-13** Lignes d'armes : une arme apparaît si elle a au moins 5 tirs dans le périmètre. Synthèse garde sa limite
  de 20 armes (`synthesisWeaponChartTopN`). Tendances : au plus 12 armes, triées par tirs sur 365 jours ; une ligne
  sans aucune valeur est omise (règle de la matrice). Escouade et Séries : la liste « Arme » propose « Toutes armes »
  puis les armes du périmètre triées par tirs.
- **D-14** Branche : intégration dans `release/v8.3.0` à la clôture (fusion par le pilote, gates passés). Si le user
  veut ce chantier dans une version suivante, la branche attend.
- **D-16** Tendances : la carte suit exactement les matchs de la matrice du haut (vue Solo, filtre de type de partie).
  En vue Escouade, la carte n'est pas montrée. Une valeur de mois existe dès 5 matchs avec l'arme (règle
  `minMatchesMonth`), un horizon dès 1 match, sa comparaison dès 10 matchs de part et d'autre ; couleur = écart à la
  moyenne des mois de la ligne (z borné à ± 2,5), rampe divergente de la matrice existante (pas les verts et rouges
  de la maquette).
- **D-17** Le survol lié par classe d'arme de l'ancien graphe (`hoveredClass` / `onClassHover` avec la carte des
  frags) disparaît : la maquette n'en a pas.
- **D-18** Contexte d'en-tête (texte gris à droite du titre) : rendu comme dans la maquette, texte fixé par page en 4.
- **D-19** Vue du match : le bloc va dans l'onglet Arsenal, section « Frags et armes », juste après la carte des frags,
  pour le joueur de la page. Pas de liste de tri sur le match (la maquette n'en a pas) : armes triées par tirs,
  décroissant.
- **D-20** Message « film absent » (aucune ligne de précision par arme pour le match, film non lu) distinct de « film
  incomplet » (lecture insuffisante). Texte en 4.2.

## 2. Orchestration, modèles, coût

| Étape | Modèle | Effort | Motif |
|---|---|---|---|
| 0 — instruction sur pièces | Fable | moyen | étape 0 (règle) |
| B1 données (migration, projection, persistance) | Sonnet | moyen | recette écrite ; revue adversariale par lot (persist) |
| B2 rattrapage au démarrage | Sonnet | moyen | modèle à copier ; revue adversariale par lot (sync) |
| B3 calcul pur (`analysis/weaponprecision`) | Sonnet | moyen | |
| B4 port et dépôt | Sonnet | moyen | |
| B5 services et contrats des pages | Sonnet | lourd | |
| F1 composant partagé | **Opus** | lourd | composant central, onze états, toute dérive se propage à six pages |
| F2 Match, Sessions (comparaison comprise), Synthèse | Sonnet | lourd | |
| F3 Séries temporelles | Sonnet | moyen | |
| F4 Escouade | Sonnet | moyen | |
| F5 Tendances | Sonnet | moyen | |
| F6 retraits | Haiku | rapide | liste fermée |
| Revues adversariales (B1+B2, puis diff cumulé du front) | Sonnet | moyen | une ronde chacune |
| Revue finale | Fable | moyen | règle |

Chemin critique : 0 → B1 → B4 → B5 → F2..F5 → F6 → clôture. En parallèle : B3 et F1 dès la fin de l'étape 0 (ils ne
dépendent que des contrats de la section 3) ; B2 après B1 ; F2 à F5 en parallèle entre eux.

Pistes et worktrees (une branche `feat/precision-affichage-<piste>` chacune, supprimée dès son intégration) :
`LevelUp-wt-prec-donnees` (B1, B2), `LevelUp-wt-prec-calcul` (B3), `LevelUp-wt-prec-api` (B4, B5),
`LevelUp-wt-prec-bloc` (F1), `LevelUp-wt-prec-pages` (F2), `LevelUp-wt-prec-series` (F3), `LevelUp-wt-prec-escouade`
(F4), `LevelUp-wt-prec-tendances` (F5). F6 dans le worktree d'intégration. Caches Go dédiés :
`%LOCALAPPDATA%\go-build-prec-<piste>` et `golangci-prec-<piste>`, supprimés par
`scripts/disk-hygiene.ps1 -Lot prec-<piste> -Apply` à la clôture de la piste.

Coût annoncé : 9 agents Sonnet, 1 Opus, 1 Haiku, 2 Fable, 2 relecteurs Sonnet. Aucun workflow multi-agents.

## 3. Contrats fixés avant de coder

Ces contrats permettent à B3 et F1 de démarrer sans attendre l'API. Les noms de champs JSON sont figés ; un écart
se signale au pilote, il ne se corrige pas en silence.

### 3.1 Base partagée (Halo Infinite)

Variante A (retenue si le test 0.1 passe) : colonne `head_hits INTEGER` (NULL = têtes inconnues) ajoutée à
`match_weapon_accuracy` par `addColumnIfMissing`, puis `CREATE OR REPLACE VIEW match_weapon_accuracy_latest` dans la
même migration (précédent : `steps_shared_h5_weapon_kill_kind.go`). Variante B (si DuckDB 1.5.6 refuse l'ajout de
colonne à cause de l'index) : table append-only `match_weapon_head_hits` (`id`, `match_id`, `decode_pass`, `xuid`,
`weapon_id`, `head_hits`, `written_at`), écrite dans la même transaction et la même passe, vue `_latest` jointe par
(`match_id`, `decode_pass`, `xuid`, `weapon_id`). Recette ADR 0026 dans les deux cas ; aucun UPDATE, aucun DELETE.

Révision : `weaponprecision.ProjectionRev` (chaîne datée), rangée dans le `sync_meta` partagé sous la clé
`weapon_accuracy_revision`.

### 3.2 Types de domaine (`internal/domain/weapon_precision.go`)

```go
// Une ligne du bloc. WeaponID vide = « Toutes armes ».
type PrecisionLine struct {
    WeaponID    string        `json:"weapon_id,omitempty"`
    Label       string        `json:"label"`          // libellé résolu dans la langue de la requête
    Shots       int64         `json:"shots"`
    Hits        float64       `json:"hits"`           // peut être fractionnaire (parts estimées du décodeur)
    Accuracy    float64       `json:"accuracy"`       // 0..1 (ADR 0006)
    Approximate bool          `json:"approximate,omitempty"`
    Head        PrecisionHead `json:"head"`
}

type PrecisionHead struct {
    State    PrecisionHeadState `json:"state"`
    HeadHits int64              `json:"head_hits,omitempty"`
    BaseHits float64            `json:"base_hits,omitempty"` // touches des armes à tête (dénominateur)
    Share    *float64           `json:"share,omitempty"`     // HeadHits / BaseHits, 0..1
    BarShare *float64           `json:"bar_share,omitempty"` // part rose de la partie touchée de la barre, 0..1
}

// "known" | "unknown" (film incomplet ou sans catégorie) | "no_head" (arme sans tir à la tête)
// | "unavailable" (le titre ne fournit pas la tête : Halo 5). Constantes nommées, jamais de littéral.
type PrecisionHeadState string

type PrecisionBlock struct {
    Total             PrecisionLine       `json:"total"`
    Weapons           []PrecisionLine     `json:"weapons"`
    HeadCapable       bool                `json:"head_capable"`  // capacité du titre
    Detail            PrecisionDetail     `json:"detail"`        // "available" | "incomplete" | "unread"
    MatchCount        int                 `json:"match_count"`
    IncompleteMatches []PrecisionMatchRef `json:"incomplete_matches,omitempty"`
}

type PrecisionMatchRef struct {
    MatchID  string `json:"match_id"`
    MapLabel string `json:"map_label"`
}
```

Par page :
- Match : `PrecisionBlock` dans la réponse de l'onglet Arsenal (endpoint confirmé en 0.5).
- Sessions : `precision PrecisionBlock` dans l'entrée de session (remplace `weapon_accuracy`).
- Synthèse : `precision PrecisionBlock` (remplace `weapon_accuracy`).
- Escouade : `precision { weapons: [{weapon_id,label}], players: [{gamertag, match_count, block PrecisionBlock}] }`
  (remplace `weapon_accuracy` de l'escouade et la série `accuracy` des graphes de performance si 0.9 confirme qu'elle
  n'a pas d'autre lecteur).
- Séries temporelles : `precision_series { weapons: [{weapon_id,label,head_state}], points: [{match_id, start_time,
  map_label, total PrecisionLine, weapons []PrecisionLine}] }` (remplace `weapon_accuracy`). Le libellé n'est pas
  répété dans les lignes des points (`label` vide), il est dans `weapons`.
- Tendances : `weapon_precision { rows: [TrendsWeaponRow] }`, nul en vue Escouade, avec
  `TrendsWeaponRow { weapon_id, label, head_state, accuracy TrendsWeaponCells, heads TrendsWeaponCells }` et
  `TrendsWeaponCells { months: [{value?, z?, matches, shots, hits}], horizons: [{days, value?, z?, prev_value?,
  matches, prev_matches, shots, hits}] }` ; `heads` absent si `head_state` vaut `no_head` ou `unavailable`.

### 3.3 Vue du composant (F1)

F1 consomme ces types à travers `lib/api/types.ts` dès que B5 les a générés. Avant, F1 déclare dans
`components/precision/precision.types.ts` des interfaces de même forme, que F2 supprime au profit des réexports
(garde `response-types`).

## 4. Spécification de l'interface (référence de conformité)

### 4.1 Le bloc

- Carte de l'application (`SectionCard` ou équivalent relevé en 0.7). En-tête sur une ligne qui passe à la ligne si
  besoin : titre « Précision », icône (i) avec l'aide, outils (listes et bouton), contexte gris aligné à droite.
- Grille d'une ligne : colonne libellé `minmax(0,10em)`, barre `minmax(0,1fr)`, valeur `9.5em`, écart 12 px,
  marge verticale 6 px. Sous 560 px : `6.5em` / `1fr` / `8.6em`, écart 8 px. En comparaison : `7.5em` / `1fr` / `8.8em`,
  écart 8 px.
- Ligne « Toutes armes » en tête quand la page en a une (pas Escouade) : barre de 20 px, valeur en 20 px, libellé en
  gras, filet sous la ligne, 12 px d'air dessous.
- Libellé : nom sur une ligne (coupé par « … », nom entier au survol), dessous en petit gris « 212 tirs » ; pour
  « Toutes armes » d'une session ou d'Escouade : « 6 matchs · 3 720 tirs ».
- Barre : 14 px, coins de 4 px ; fond = manqué ; de gauche à droite tête (rose) puis corps (bleu), largeurs
  rapportées aux tirs (tête = précision × part rose ; corps = précision − tête). Têtes inconnues : un seul segment gris
  de largeur = précision. Arme sans tête et Halo 5 : un seul segment bleu. Animation d'apparition de gauche à droite
  0,7 s, aucune sous `prefers-reduced-motion`.
- Valeur : en gras 16 px « 42,9 % » (une décimale), précédé de « ≈ » si approximative. Dessous en petit gris : carré
  rose de 8 px puis « têtes 29 % des touches » (entier) ; « sans tête » ; « têtes — » si inconnues ; rien sous Halo 5.
- Légende en bas, centrée, sous un filet : « Tête », « Corps », « Manqué » ; plus « Tête ou corps inconnu » si une
  ligne a des têtes inconnues ; plus « ≈ estimé » si une ligne est approximative. Halo 5 : « Touché », « Manqué ».
- Aide (i), Infinite : « Précision : touches sur tirs, toutes armes d'après le compteur du jeu. Part des têtes :
  touches à la tête sur touches des armes qui peuvent toucher la tête ; un peu sous-estimée (environ 7 % des têtes ne
  sont pas vues), jamais gonflée. » Halo 5 : « Précision : touches sur tirs, d'après le compteur du jeu. »
- Tri (où la page l'a) : liste « Nombre de tirs » / « Précision », bouton « ↓ » / « ↑ » à côté. Défaut : nombre de
  tirs, décroissant. Libellés accessibles du bouton : « Décroissant, passer en croissant » / « Croissant, passer en
  décroissant » ; titre « Décroissant » / « Croissant ». Le tri ne range que les armes ; « Toutes armes » reste en tête.
  Le focus reste sur la commande après un changement.

### 4.2 Vue du match (onglet Arsenal)

- Contexte : « <carte> · <mode> ». Pas de tri (D-19).
- Film lu : « Toutes armes » puis une ligne par arme.
- Film incomplet (`detail = incomplete`) : « Toutes armes » seule (barre grise si têtes inconnues), puis un cadre en
  pointillé : « Le film de ce match est incomplet : ni détail par arme, ni part des têtes. La précision vient du
  compteur du jeu. »
- Film absent (`detail = unread`, D-20) : même forme, texte « Le film de ce match n'est pas lu : ni détail par arme, ni
  part des têtes. La précision vient du compteur du jeu. »
- Fiesta : armes approximatives marquées « ≈ » ; « Toutes armes » sans « ≈ » (D-12, écart voulu avec l'état
  « Fiesta » de la maquette, où le total portait « ≈ »).

### 4.3 Sessions

- Pleine page : contexte « session du <jour mois> » ; outils = tri. Sous les lignes, si des matchs n'ont pas de film
  complet : « Streets, Live Fire : film incomplet, compté dans « Toutes armes » seulement. » (jusqu'à 3 noms de carte ;
  au-delà : « 4 matchs au film incomplet, comptés dans « Toutes armes » seulement. »).
- Comparaison (vue compacte et tiroir) : une carte par colonne, rangée partagée existante. Ordre commun calculé sur
  les deux sessions réunies (tirs ou précision des deux sessions additionnés), par une fonction pure de
  `precisionCompare.logic.ts`. Une arme absente d'un côté : libellé et texte à 45 % d'opacité, petit texte « — », à la
  place de la barre un cadre pointillé « non utilisée dans cette session », pas d'infobulle. Le tri n'apparaît que dans
  la colonne principale et range les deux colonnes ; son état vit au niveau de la page.

### 4.4 Synthèse (et recherche d'un joueur, qui monte la même page)

Contexte : libellé de la période choisie. Outils = tri. Au plus 20 armes.

### 4.5 Escouade

Une ligne par joueur de l'escouade, dans l'ordre de l'escouade (joueur principal d'abord), pas de ligne « Toutes
armes » ; libellé = gamertag, dessous « 14 matchs ». Outils = liste « Arme » (« Toutes armes » puis les armes). Un
joueur sans l'arme : ligne grisée « arme non utilisée » ; un joueur sans film complet : ligne grisée « film
incomplet ». Contexte : libellé de la période des filtres. Pas de tri.

### 4.6 Séries temporelles

- Carte « Précision » à la place de l'ancien graphe ; contexte « <N> matchs » ; outils = liste « Arme ».
- Graphique ECharts (wrapper sous `components/charts/`) : un point par match ; précision à gauche (bleu), part des
  têtes à droite (rose, axe secondaire) ; points de 4 px, lignes coupées où la valeur manque (pas de jonction) ;
  graduations de 5 points de pourcentage à gauche, l'axe droit aligné sur le même nombre de graduations ; une date
  « 14 oct. » environ tous les 8 points.
- Arme jamais utilisée sur le périmètre : pas de courbe, texte « Arme non utilisée sur la période. » Arme sans tête ou
  Halo 5 : pas d'axe droit ni de courbe rose, texte sous le graphique « Pas de part des têtes avec cette arme. »
  (Halo 5 : pas de texte).
- Légende en bas : « Précision » (trait bleu), « Part des têtes » (trait rose).

### 4.7 Tendances

Carte « Précision par arme », contexte « 12 derniers mois », placée juste après la matrice. Deux grilles
(`Heatmap2DChart`, même mise en page que la matrice) : « Précision » puis « Têtes, en part des touches » (absente sous
Halo 5). Lignes : « Toutes armes » (en gras) puis les armes (D-13). Colonnes : les 12 mois (nom court), un espace, les
horizons de la matrice (365 j, 90 j, 30 j, 7 j). Case : valeur en pourcentage entier ; case vide « — » à bord
pointillé. Légende : « Au-dessus de l'habitude », « En dessous », « Arme non utilisée ».

### 4.8 Infobulles (D-15)

Français :

| Cas | Texte |
|---|---|
| Arme, têtes connues | `BR75 · 212 tirs` / `Précision 42,9 % (91 touches)` / `Têtes 29 % des touches (26)` |
| Toutes armes | `Toutes armes · 1 840 tirs` / `Précision 41,2 % (758 touches)` / `Têtes 17 % des touches d'armes à tête (98)` |
| Approximative | deuxième ligne `Précision ≈ 46,4 % (390 touches)` |
| Arme sans tête | troisième ligne `Arme sans tir à la tête` |
| Têtes inconnues | troisième ligne `Têtes inconnues : film incomplet` |
| Halo 5 | deux premières lignes seulement |
| Point de Séries | `14 oct. · Houseki · 212 tirs` / ligne Précision / ligne Têtes |
| Case de Tendances, Précision | `BR75 · déc. 2026` / `Précision 42,9 % · 212 tirs` |
| Case de Tendances, Têtes | `BR75 · déc. 2026` / `Têtes 29 % des touches · 91 touches` |
| Horizon comparé | ligne de plus : `Avant : 40,1 %` |
| Case vide | `BR75 · déc. 2026` / `Arme non utilisée`, ou `Arme sans tir à la tête`, ou `Pas assez de matchs (3 sur 5)` |
| Ligne grisée | aucune infobulle |

Anglais (mêmes cas) : `BR75 · 212 shots` / `Accuracy 42.9% (91 hits)` / `Heads 29% of hits (26)` ; `Heads 17% of
hits from headshot weapons (98)` ; `Weapon cannot headshot` ; `Heads unknown: incomplete film` ; `Weapon not used` ;
`Not enough matches (3 of 5)` ; `Before: 40.1%`. Tous les autres textes de la section 4 ont leur traduction anglaise
dans le même lot (règle 1 de `CLAUDE.md`).

### 4.9 Tableau de conformité (gate de F1 à F5 et de la clôture)

Chaque ligne se coche dans le compte rendu de l'agent avec la preuve (test qui l'affirme ou capture du DOM par
jsdom). Aucune ligne cochée sans preuve.

| # | Élément | Où | Preuve attendue |
|---|---|---|---|
| C1 | Grille 10em / 1fr / 9.5em, 6.5em sous 560 px, 7.5em / 8.8em en comparaison | F1 | test de classes |
| C2 | Ligne totale : barre 20 px, valeur 20 px, libellé gras, filet | F1 | test |
| C3 | Barre tête puis corps, largeurs sur les tirs, fond = manqué | F1 | test des largeurs (cas 212 / 91 / 26) |
| C4 | Segment gris unique si têtes inconnues | F1 | test |
| C5 | Segment bleu unique pour arme sans tête et Halo 5 | F1 | test |
| C6 | Valeur une décimale, « ≈ », petit texte des trois états | F1 | test |
| C7 | Légende : trois entrées, plus inconnu et estimé seulement si besoin ; Halo 5 deux entrées | F1 | test |
| C8 | Aide (i) Infinite et Halo 5, textes exacts | F1 | test |
| C9 | Tri : liste + bouton, défaut tirs décroissant, total fixe, libellés accessibles, focus gardé | F1 | test |
| C10 | Infobulles exactes (4.8) | F1, F3, F5 | tests de chaînes fr et en |
| C11 | Animation et `prefers-reduced-motion` | F1 | test de classe |
| C12 | Ligne grisée « non utilisée dans cette session », sans infobulle | F1, F2 | test |
| C13 | Match : incomplet et absent, deux textes | F2 | test |
| C14 | Session : note des films incomplets (3 noms, puis compte) | F2 | test |
| C15 | Comparaison : même ordre des deux côtés, tri commun, tri seulement à gauche | F2 | test de `precisionCompare.logic.ts` et du rendu |
| C16 | Synthèse : 20 armes au plus, tri | F2 | test |
| C17 | Escouade : une ligne par joueur, liste « Arme », lignes grisées | F4 | test |
| C18 | Séries : deux axes, trous, textes d'absence, légende | F3 | test des options du graphique |
| C19 | Tendances : deux grilles, « Toutes armes » en gras, cases vides, légende, absente en vue Escouade | F5 | test |
| C20 | Halo 5 sur chaque page : pas de tête, légende Touché / Manqué | F2 à F5 | test par page |
| C21 | Couleurs par jetons, aucune valeur hexadécimale | F1 à F5 | garde des couleurs |
| C22 | Contexte d'en-tête par page (4.2 à 4.7) | F2 à F5 | test |

## 5. Étape 0 — instruction sur pièces (Fable, lecture seule)

Résultats dans `.ai/annexes_precision_affichage/etape0.md`, un paragraphe par point, chacun marqué vérifié ou déduit.
Si un résultat contredit une décision ou un contrat, le pilote corrige le plan avant de lancer les pistes.

- [x] **0.1** DuckDB 1.5.6 : l'ajout de colonne sur `match_weapon_accuracy` (avec son index) passe-t-il ? Essai sur
  une base `:memory:` par un test Go jetable non versionné, ou sur une copie, jamais sur la base vivante. Verdict :
  variante A ou B (3.1).
- [x] **0.2** Sur 20 artefacts du parc (`couches-629f91be4244`) : même forme d'identifiant d'arme dans `hits[].w` et
  `shotStats[].weapons[].w` ; par (joueur, arme), têtes comptées contre touches du bilan (cas où têtes > touches :
  nombre ; règle : borner à la valeur des touches) ; présence d'un indicateur de lecture des catégories (D-10).
- [x] **0.3** Surface de la façade du décodeur : lire `doc.Hits` et `Category` dans `sync/replayartifacts`
  ajoute-t-il un identifiant compté par `archlint/film_facade_surface_test.go` ? Si oui, plafond à monter avec motif
  ou lecture par `decfilm`.
- [x] **0.4** Compteur du jeu : champs de tirs et touches par joueur et par match (canonique, `match_participants`)
  pour Infinite et Halo 5 ; repli D-12.
- [x] **0.5** Endpoints : réponse de l'onglet Arsenal du match (`match_emprise` ?), entrée de session, Synthèse,
  Séries, Escouade, Tendances ; où vivent `weapon_accuracy` et la série `accuracy` d'Escouade, et leurs lecteurs.
  Taille estimée de `precision_series` sur le plus gros profil du poste (requête SQL : matchs × armes). Au-delà de
  300 ko, le pilote décide avant B5 (Découverte).
- [x] **0.6** Les quatre chargements de la précision par arme des services (`synthesis_service.go`,
  `timeseries_service.go`, `session_page_frag_distribution.go`, `teammates_squad_charts_weapons_accuracy.go`) : même
  forme, prêts pour le helper unique de B5 (règle 6).
- [x] **0.7** Front : carte et en-tête (titre, (i), outils, contexte), primitive d'infobulle HTML, liste déroulante,
  icônes de tri, jetons de couleur existants proches (skill `color-tokens`), API de `Heatmap2DChart` (formateur
  d'infobulle, ligne en gras, case vide), wrapper ECharts à deux axes pour Séries.
- [x] **0.8** Témoins : hash de `openapi.yaml` et de `generated.ts` ; liste des fichiers des blocs gardés (D-4) et de
  leurs tests ; disposition actuelle du résumé de Séries (l'ancien graphe est apparié à la tendance FDA) et de la
  section des frags d'Escouade.
- [x] **0.9** Escouade : le service sert-il déjà la précision du film pour Infinite ? La série `accuracy` des points
  de performance a-t-elle un autre lecteur (règle 18) ?
- [x] **0.10** Libellés de contexte existants : période de Synthèse, période des filtres d'Escouade, date de session.
- [x] **0.11** Libellés d'armes : résolus dans la langue de la requête (ADR 0040) par `attachWeaponLabels` ?
- [x] **0.12** Modèle du rattrapage au démarrage : `sync/kickoff/backfill.go`, `api/wire/registry_kickoff_revision.go`
  (écrivain partagé par rafales, révision rangée seulement après succès complet). Coût de lecture d'un artefact
  (temps et mémoire pour un artefact, extrapolé au parc).

Gate de 0 : l'annexe existe, chaque point a un verdict, le plan est corrigé (section « Résultats de l'étape 0 »
ajoutée ici).

### Résultats de l'étape 0 (2026-12-12, close)

Annexe : `.ai/annexes_precision_affichage/etape0.md`, un paragraphe par point (0.1 à 0.12, vérifié ou déduit), puis
« Écarts avec le plan » (E-1 à E-19). Les sections « Étape 0 ter » et « Corrections du plan après la décision E-1 » de
l'annexe sont **obsolètes** (piste abandonnée) : ne pas les appliquer.

- Stockage : **variante A** (ajout de colonne accepté par DuckDB 1.5.6, vérifié).
- E-1 : tranché par le user, plan inchangé (section 10).
- **Corrections retenues par le pilote, qui font foi sur le texte du plan** (texte exact dans l'annexe, « Écarts avec le
  plan ») : E-2 (seuil D-11 : au moins 0,05 % des touches et au moins 50 têtes ; MA40 « à tête »), E-3, E-4, E-5, E-6,
  E-7, E-8 (Séries : « Toutes armes » et liste des armes dans la réponse, série d'une arme chargée à la sélection, points
  compacts), E-9, E-10, E-11 (rattrapage = tâche de fond à part, reprenable par `projection_rev`, lecture réduite,
  lancée après la tâche des révisions de notes ; la migration ajoute `head_hits` et `projection_rev`), E-12, E-13
  (contrôles par mois de match), E-14, E-16, E-17, E-18, E-19.
- E-15 : découverte (section 11), F3.2 garde la disposition actuelle.
- Coût du rattrapage (0.12) : 7 min 49 s pour 1 463 rejeux en lecture complète, tas maximal 294 Mo ; lecture réduite
  environ trois fois plus rapide (vérifié sur disque déjà lu).

## 6. Piste B — données et API (Go)

Gates communs Go (dans le worktree, cache dédié) :
`cd apps/go-api && go test ./internal/<paquets touchés>/...`, puis `go test -tags=integration` des mêmes paquets dès
que persist, sync, migration ou `platform/duckdb` sont touchés ; `go test ./internal/archlint/...` ;
`make go-api-lint` (cliquet). Compte rendu = sorties lues en entier.

### B1 — migration, projection, persistance (Sonnet ; worktree `prec-donnees`)

- [x] B1.1 Migration (variante de 0.1), nom `shared_match_weapon_accuracy_head_hits_v1`, ordre après
  `shared_match_weapon_accuracy_v1`, idempotente ; instantané de schéma à jour (`schema_snapshot_test.go`).
  Faite : `head_hits INTEGER` ET `projection_rev VARCHAR` (E-11), vue recréée ; preuve `internal/migration/steps_shared_weapon_accuracy_head_hits_test.go`
  (colonnes, vue, anciennes lignes NULL, idempotence). Aucun instantané de schéma versionné : `schema_snapshot_test.go` est un test de
  l'outil, le plancher `canonicalOrderFloor` passe à 254. Le nom de la migration est `shared_match_weapon_accuracy_head_hits_v1`.
- [x] B1.2 `persist.WeaponAccuracyWeapon.HeadHits *int64` ; validation (≥ 0, ≤ arrondi supérieur des touches) ;
  INSERT de la colonne ; tests unitaires et d'intégration du persister (NULL et valeur).
  Faite, avec `WeaponAccuracyBatch.ProjectionRev` ; preuve `weapon_accuracy_persister_test.go` (`EcritLesTetesEtLaRevision`,
  `SansRevisionLaColonneResteNull`, `RefuseDesTetesIncoherentes`).
- [x] B1.3 `ProjeterPrecisionParArme` compte les têtes depuis `doc.Hits` (auteur = joueur, catégorie `Headshot`,
  arme par `identifiantDArme`), règle D-10, bornage de 0.2 ; bots exclus comme aujourd'hui. Tests sur document
  construit : têtes connues, inconnues, arme sans tête, touche sans arme, touche d'un bot.
  Faite dans `sync/replayartifacts/weaponaccuracy.go` (`ProjeterPrecision` sur trois champs, `ProjeterPrecisionParArme` en enveloppe) ; bornage = arrondi
  supérieur des touches du bilan et tirs (E-5) ; preuve `weaponaccuracy_test.go` (têtes par arme, inconnues, une catégorie suffit, bornage).
- [x] B1.4 `analysis/weaponprecision.ProjectionRev` déclarée (valeur datée) ; aucun lecteur avant B2.
  Faite (`revision.go`, `2026-12-12.1`, plus la clé `SyncMetaKey`) ; lue par la projection, qui la range sur chaque passe.
- [x] B1.5 Commande `backfill-weapon-accuracy` : aide mise à jour (têtes), comportement inchangé sinon.
  Faite : texte d'aide de `cmd/levelup/main.go` (`TestAideBackfillChaqueEntreePorteSonTexte` passe).
- [x] B1.6 Skill `db-schema` : colonne (ou table) documentée.
  Faite : section `match_weapon_accuracy` de `.claude/skills/db-schema/SKILL.md`.

Gate B1 : gates communs ; puis, sur le poste, serveur arrêté, `go run ./cmd/levelup backfill-weapon-accuracy --force`
(lit les artefacts un par un, ne cuit rien) ; requête DuckDB (CLI 1.5.6, lecture seule) : part des lignes à têtes
connues par build ; par arme, têtes / touches sur la base ; la liste « sans tête » qui sort du seuil D-11 est écrite
dans l'annexe et comparée à la mesure de concordance (Needler, Bulldog, Rayon de Sentinelle, M41, Ravageur, Hydra,
Marteau doivent y être ; BR75, MA40, Sidekick, S7, Bandit, Commando ne doivent pas y être). Écart = Découverte, pas de
retouche du seuil sans le pilote.

### B2 — rattrapage au démarrage (Sonnet ; même worktree, après B1)

- [x] B2.1 `sync/weaponprecision.Backfill` (ou nom relevé en 0.12) : une fonction, appelée au démarrage quand
  `weapon_accuracy_revision` du `sync_meta` partagé diffère de `ProjectionRev`, et par la commande. Artefact par
  artefact, écritures par rafales courtes sous l'écrivain partagé, jamais de cuisson ; révision rangée seulement si
  toute la passe a réussi ; un échec se journalise (`slog.ErrorContext`) et laisse la révision.
  Fait, version E-11 : `internal/sync/weaponprecision` (`Backfill`, `ApplyRevision`), lecture réduite `replayartifacts.LireDocumentPrecision`
  (trois champs), reprise par `projection_rev`, rafales de 100 sous l'écrivain partagé, attente de la fin d'une partie (`HeavyAllowed`), révision rangée
  seulement sans échec d'écriture, segment refusé ni artefact illisible (relu une fois, puis `ErrUnreadable` : le passage suivant ne relit que les matchs en retard) ; un artefact absent ne retient pas la révision ; la passe attend aussi la fin d'une partie avant chaque rafale d'écriture.
  La commande `backfill-weapon-accuracy` appelle `Backfill` (reprise par révision au lieu de la présence dans la vue ; options inchangées).
  Preuves : `sync/weaponprecision/backfill_integration_test.go`, `cmd/levelup/cmd_backfill_weapon_accuracy_integration_test.go`.
- [x] B2.2 Câblage dans `api/wire` à côté de la révision du coup d'envoi ; ordre au démarrage relevé en 0.12.
  Fait (E-11) : tâche `taskWeaponPrecision` (`exceptDemo`, suivie), lancée après `scoringRevisionTask` dans `cmd/server/boot_crons.go`, câblage
  `api/wire/registry_weapon_precision.go` ; pas d'étape de `scoringrevision`.
- [x] B2.3 Profils : actif sur `hosted`, `desktop` et `dev` ; capacité du titre (`CapFilmWeaponAccuracy`) ; jamais en
  `demo`.
  Fait (E-12) : titres filtrés par `CapFilmWeaponAccuracy` (`weaponPrecisionSlugs`, test `TestWeaponPrecisionSlugs_SeulsLesTitresAvecLaCapacite`) ;
  profils par `taskPolicies` (`TestBackgroundTasks_DeclarationParProfil` et le test de démo).
- [x] B2.4 Tests : révision égale = rien ; différente = passe puis révision rangée ; échec partiel = révision non
  rangée ; titre sans capacité = rien. Test d'intégration DuckDB.
  Faits : `TestApplyRevision_RevisionEgale_NeFaitRien`, `..._RevisionDifferente_PasseEnsuiteRevisionRangee`, `TestBackfill_ReprendSansRefaire...`,
  `..._EchecPartiel_LaRevisionNEstPasRangee`, `..._ArtefactIllisible_RetientLaRevisionEtSeuleLaReprendreLeRetard`, `..._ArtefactAbsent_NeRetientPasLaRevision`, `TestBackfill_AttendLaFinDeLaPartie` et `...AvantDEcrire` (DuckDB sur fichier temporaire).

Revue adversariale B1 + B2 (Sonnet, une ronde, skill `adversarial-review` + `levelup-revue`, lentilles anti-ART et
écrivain unique) ; P0 et P1 corrigés avant B4.

### B3 — calcul pur (Sonnet ; worktree `prec-calcul` ; démarre après l'étape 0)

`internal/analysis/weaponprecision/` (vérifier d'abord l'existant : skill `go-features`). Entrées : lignes par match,
joueur et arme (`port` de B4, forme fixée ici : match_id, xuid, weapon_id, shots, hits, approx, head_hits *int64,
sufficient) et compteur du jeu par match ; ensemble des armes à tête.

- [x] B3.1 `BuildBlock` : bloc d'un périmètre (D-12, D-13), états de tête, `BarShare`, matchs incomplets, `Detail`.
- [x] B3.2 `HeadCapableWeapons` : seuil D-11 sur des totaux par arme.
- [x] B3.3 `BuildSeries` : points par match pour Séries (3.2).
- [x] B3.4 `BuildTrendsRows` : lignes de Tendances (D-13, D-16) en réutilisant le cadre de `analysis/trends`
  (mois, horizons, z) sans le dupliquer : exposer ce qui manque dans `analysis/trends` plutôt que recopier.
- [x] B3.5 Tests de table : cas de la maquette (BR75 212 / 91 / 26 ; Fiesta ; film incomplet ; arme sans tête ; Halo 5) ;
  sommes de touches fractionnaires ; mois sous 5 matchs ; horizon sous 10 matchs.

### B4 — port et dépôt (Sonnet ; worktree `prec-api` ; après B1)

- [x] B4.1 `port.WeaponAccuracyRow` gagne `HeadHits *int64` et `HeadKnownHits float64` ; nouvelle méthode
  `LoadWeaponAccuracyByMatch` (lignes par match, même filtre) ; `LoadWeaponHeadTotals` (totaux par arme sur la base,
  pour D-11).
  Fait, avec `LoadMatchShotCounters` (E-7) et la réunion des identifiants (E-3). `LoadWeaponAccuracyByMatch` rend des
  `port.WeaponAccuracyMatchRow` (la `domain.WeaponPrecisionRow` de B3, plus libellé et classe), clé d'arme en chaîne
  (E-4), lignes insuffisantes transmises, touches au centième non plafonnées ; `LoadWeaponHeadTotals` rend des
  `weaponprecision.WeaponHeadTotal` (lignes suffisantes aux têtes connues seulement). Code : `platform/duckdb/weapon_accuracy_bymatch_repo.go`.
- [x] B4.2 Dépôt `platform/duckdb` : lecture par `match_weapon_accuracy_latest` seule ; Halo 5 rend `HeadHits` nul ;
  `ErrCapabilityNotSupported` inchangé. Tests sur DuckDB `:memory:`.
  Fait ; preuves `weapon_accuracy_bymatch_repo_test.go` (réunion Bandit, têtes nil, ligne native, aucune source, totaux, compteur,
  agrégé avec têtes).
- [x] B4.3 Capacité fine `film.weapon_head_hits` dans `config/titles/halo_infinite/mappings/capabilities.toml` et
  `games/capabilities.go` ; servie au front par le bootstrap.
  Faite : clé fine `film.weapon_head_hits` et pendant de titre `weapon_head_hits` (`title.CapWeaponHeadHits`, déclaré pour Halo
  Infinite, listé par le bootstrap dans `available_titles[].capabilities`), égalité tenue par `TestWeaponHeadHitsCoarseFineMirror`.

### B5 — services et contrats des pages (Sonnet ; worktree `prec-api` ; après B3 et B4)

- [x] B5.1 Helper unique de chargement (best-effort, journalisation actuelle conservée) appelé par les quatre services ;
  garde-rail : test qui refuse tout autre appel à `LoadWeaponAccuracyAggregated` ou `LoadWeaponAccuracyByMatch` hors
  du helper (règle 6).
  Fait : `service/weaponprecisionload` (`Load`, `LoadBlock`, `Data.Block/Series/TrendsRows`) appelé par les six pages ;
  garde-rail `archlint/weapon_precision_chargement_unique_test.go` (quatre méthodes de lecture, AST, avec preuve que le garde mord).
- [x] B5.2 Match (endpoint de 0.5), Sessions, Synthèse, Escouade, Séries, Tendances : champs de 3.2 ; anciens champs
  retirés (`weapon_accuracy` partout, `SynthesisWeaponAccuracyEntry`, `SquadWeaponAccuracy`, série `accuracy`
  d'Escouade selon 0.9).
  Fait : `combat_tab.precision` (Match), `precision` des deux entrées de session, `precision` (Synthèse), `precision`
  `{weapons, players}` (Escouade), `precision_series` (Séries, paramètre de requête `precision_weapon`), `weapon_precision`
  (Tendances). Libellés de contexte 4.2 à 4.7 : composés par le front, pas par le serveur. « Toutes armes » et les noms d'armes
  suivent la langue de la requête (catalogue `i18n/messages/precision.toml`). Escouade des Tendances : `weapon_precision` absent
  (service d'équipe non touché, D-16).
- [x] B5.3 Locale de la requête dans les clés de cache serveur touchées (ADR 0040).
  Sans objet pour le cache : aucune de ces pages n'a de cache serveur de réponse. Preuve de la langue : test de service
  `TestWeaponPrecisionPages_LibellesDeLaLangueDeLaRequete` sur toutes les langues de `i18n.Locales()`.
- [x] B5.4 Tests de service (ports simulés) par page, dont Halo 5 et capacité absente ; tests `httptest` des handlers
  touchés.
  Faits : `service/weapon_precision_pages_test.go`, `service/teammates/teammates_weapon_accuracy_test.go`,
  `service/weaponprecisionload/load_test.go`, `api/handlers/weapon_precision_contract_test.go`.
- [x] B5.5 `openapi.yaml` régénéré, `make generate-types`, `lib/api/types.ts` réexporte les nouveaux types et retire
  les anciens.
  Fait ; diff de `openapi.yaml` : aucun chemin ne change ; schémas ajoutés `PrecisionBlock`, `PrecisionHead`, `PrecisionLine`,
  `PrecisionMatchRef`, `PrecisionSeries`, `PrecisionSeriesPoint`, `PrecisionSeriesWeapon`, `SquadPrecision`, `SquadPrecisionPlayer`,
  `SquadPrecisionWeapon`, `TrendsWeaponCells`, `TrendsWeaponHorizonCell`, `TrendsWeaponMonthCell`, `TrendsWeaponPrecision`,
  `TrendsWeaponRow` ; retirés `SquadWeaponAccuracy`, `SquadWeaponAccuracyBar`, `SynthesisWeaponAccuracyEntry` ; modifiés
  `MatchCombatTab`, `SessionCompareEntry`, `SquadPerformanceSeriesPoint`, `SynthesisPageV2Response`, `TeammatesPageResponse`,
  `TimeseriesPageResponse`, `TrendsPageResponse`. Avant : openapi sha256 `d8dc028a...3ca07`, generated.ts sha256 `02315871...3142a7e`
  (égaux à l'annexe 0.8). Retraits côté web : lectures des anciens champs et fichiers devenus sans lecteur (voir le journal) ; aucun
  bloc neuf branché (F2 à F5).

Gate B5 : gates communs + test de contrat ; témoin : le diff de `openapi.yaml` ne contient que les ajouts et retraits
listés en B5.2 (comparé au hash de 0.8).

## 7. Piste F — front

Gates communs web (dans le worktree) : `npx vitest run <dossiers touchés> --maxWorkers=2` (aucun vitest qui survit),
`make check-types`, `node tools/lint-cross-feature-imports.mjs`, gardes `*.guard.test.ts` des dossiers touchés,
`node apps/web/scripts/build_i18n_manifests.mjs` si un manifeste change. Vérification visuelle par l'agent : jsdom
seulement, jamais de navigateur.

### F1 — composant partagé (Opus ; worktree `prec-bloc` ; démarre après l'étape 0)

- [x] F1.1 `components/precision/PrecisionBlock.tsx` (+ sous-fichiers sous 500 lignes) : section 4.1, états C1 à C12.
  Sous-fichier `PrecisionRow.tsx` (ligne à barre, ligne grisée) ; variante étroite sur la largeur du bloc (conteneur
  `precision`, 35rem), pas de la fenêtre (garde `grillesSurConteneur`).
- [x] F1.2 `precisionBlock.logic.ts` : largeurs, formats, tri, choix de légende, textes d'infobulle (4.8) ; tests.
- [x] F1.3 `PrecisionSortControl` (liste + bouton) contrôlé de l'extérieur (pour la comparaison).
- [x] F1.4 Jetons `--ac-precision-head`, `--ac-precision-body`, `--ac-precision-unknown` (valeurs clair et sombre de
  la maquette : `#c0267e` / `#f472b6`, `#2f6fe0` / `#5b9cff`, `#9aa3b5` / `#6b7280`), déclarés selon le skill
  `color-tokens` ; fond de piste = jeton de piste existant.
  Fait selon E-9, sur les QUATRE palettes de jetons (`spartan` n'en est pas une) ; valeurs ajustées par le test
  `precisionTokens.test.ts` (3:1 sur carte et piste des deux thèmes, séparation sous daltonisme) : défaut `#EA299B`,
  `#2F6FE0`, `#6E7069` ; Okabe-Ito tête vermillon, Cividis tête ocre, Tol Bright tête rouge vif.
- [x] F1.5 Dictionnaire typé `Record<Locale, T>` du composant, fr et en complets.
- [x] F1.6 Page de démonstration absente : les états sont prouvés par les tests (C1 à C12).

### F2 — Match, Sessions, Synthèse (Sonnet ; worktree `prec-pages` ; après B5 et F1)

- [x] F2.1 Arsenal du match (D-19, 4.2).
  Fait : `MatchPrecisionCard` après `MatchFragCard` dans « Frags et armes » (contexte « carte · mode », armes par tirs, cadres
  « film incomplet » et « film absent ») ; preuves `match-view/matchPrecision.logic.test.ts`, `MatchViewTabArsenal.precision.test.tsx` (C13, C20, C22).
- [x] F2.2 Sessions pleine page : la clé `weapon_accuracy` de `_sections.ts` rend le bloc (renommer la clé si son nom
  ne dit plus vrai, dans les deux tables) ; note des films incomplets.
  Fait : clé renommée `precision` (ordre et groupe de `_sections.ts`, présence `hasPrecisionBlock`), carte `SessionPrecisionCard`, note C14
  (`sessionPrecision.logic.ts`) ; preuves `sessionPrecision.logic.test.ts`, `SessionPrecisionCard.test.tsx`, `SessionPrecisionPage.test.tsx`.
- [x] F2.3 Comparaison : `precisionCompare.logic.ts` (union, ordre commun, lignes grisées), état de tri au niveau de
  `SessionDetailPage`, transmis aux deux colonnes ; tri dans la colonne principale seulement.
  Fait : état tenu par `useSessionPrecisionBindings` (appelé par la page), commande dans la colonne principale seulement ; preuves
  `precisionCompare.logic.test.ts` (C12, C15), `SessionPrecisionCard.test.tsx`, `SessionPrecisionPage.test.tsx` (page, deux colonnes).
- [x] F2.4 Synthèse (4.4).
  Fait : `SynthesisPrecisionCard` en rangée 3 de la vue d'ensemble, vingt armes au plus (`synthesisPrecision.logic.ts`), contexte par
  `periodContextLabel` (`components/shell/_filter_pills/periodLabel.ts`, clés `common.period.*`) ; porte rebranchée sur la capacité web
  `weapon_accuracy` ; preuves `synthesisPrecision.logic.test.ts`, `SynthesisPage.precision.test.tsx`, `periodLabel.test.ts` (C16, C20, C22).
- [x] F2.5 Remplacement des interfaces provisoires de F1 par les réexports de `lib/api/types.ts`.
  Fait : `precision.types.ts` supprimé, le composant lit `PrecisionBlock` / `PrecisionLine` de `lib/api/types.ts` ; les quatre entrées datées de
  `response-types.guard.test.ts` retirées.
- [x] F2.6 Query keys : aucune neuve si les données arrivent par les réponses existantes ; sinon `lib/query/keys.ts`.
  Aucune clé neuve : les blocs arrivent par les réponses du match, des Sessions et de la Synthèse.

### F3 — Séries temporelles (Sonnet ; worktree `prec-series` ; après B5 et F1)

- [x] F3.1 Wrapper ECharts sous `components/charts/` (ou extension de l'existant relevé en 0.7) ; 4.6.
- [x] F3.2 Carte dans `TimeseriesPage.summary.tsx` à la place de l'ancien graphe ; disposition relevée en 0.8 tenue
  (appariement avec la tendance FDA).

### F4 — Escouade (Sonnet ; worktree `prec-escouade` ; après B5 et F1)

- [x] F4.1 Bloc par joueur à la place de « Précision par rôle » dans `SquadFragSection` ; liste « Arme » ; 4.5. Disposition d'avant rétablie : [Répartition | Précision] en deux colonnes quand la réponse porte des joueurs, Répartition seule sinon. Contexte de la période composé dans `squadPrecision.logic.ts` (pas de helper commun avant F2).
- [x] F4.2 Carte « Précision » retirée de `SquadPerformanceCharts` (et libellés) : carte déjà absente (B5) ; `accuracyTitle` et `weaponAccuracy` retirés du dictionnaire fr et en.

### F5 — Tendances (Sonnet ; worktree `prec-tendances` ; après B5)

- [x] F5.1 `TendancesWeaponPrecision.tsx` + logique (réutiliser `tendancesMatrix.logic.ts`, ne pas le recopier) ;
  4.7 ; masquée en vue Escouade. Fait avec E-10 (infobulle de case vide, graisse par ligne, case d'espacement ; le mode `hatched` existait déjà, c'est le défaut du wrapper).

### F6 — retraits (Haiku ; worktree d'intégration ; après F2 à F5)

Liste fermée : `components/charts/WeaponAccuracyChart.tsx` et son test ; `features/squad/SquadWeaponAccuracyBarsChart.tsx`,
`features/squad/charts/squadWeaponAccuracyBarsChart.ts` et leurs tests ; clés de traduction devenues sans lecteur
(squad, synthesis, session, timeseries) ; `weapon_accuracy` de `lib/capabilities/capabilities.ts` si plus lu ;
prédicats `weapon_accuracy` de `sessionEmprise.logic.ts` remplacés ; `components/charts/ApproximateLegend.tsx` et son
test s'il n'a plus de lecteur (ajout du pilote, 2026-12-12, découverte de F1). Ajouts du pilote (2026-12-12, retour de B5) :
`port.WeaponAccuracyRow` et `LoadWeaponAccuracyAggregated` s’ils n’ont plus d’appelant de production (règle 7) ; retrait
de l’exception datée `weapon_accuracy` de `orphanCapabilityAllowlist` et des quatre entrées datées de
`response-types.guard.test.ts` (types provisoires de F1, retirés en F2.5). Gate : recherche des anciens noms = 0 résultat
hors `.ai/` ; vitest des dossiers touchés ; `make check-types`.

Ajouts du pilote (2026-12-12, après l'intégration de F2 à F5) :
- `features/squad/squadPrecision.logic.ts` importe encore `components/precision/precision.types`, que F2 a supprimé :
  passer aux types de `@/lib/api/types` et retirer le cast ; vérifier de même l'appel de `precisionTooltipLines` de F3 ;
- libellé de période : F4 a écrit le sien dans `squadPrecision.logic.ts`, F2 a posé `periodContextLabel`
  (`components/shell/_filter_pills/periodLabel.ts`) : une seule fonction (règle 6), étendue aux sessions si Escouade l'exige ;
- `lint:fields` (gate de la CI) signale quatre littéraux « Précision » / « Accuracy » dans
  `components/precision/precisionBlock.text.ts` : les faire porter par la source de libellés attendue par ce linter ;
- `TestOrphanCapabilityAllowlistIsCurrent` est rouge depuis F2 (la capacité est relue) : l'exception datée se retire ici.
Modèle : Sonnet au lieu de Haiku (motif : corrections d'intégration Go et front, pas seulement des retraits).
Gate ajouté : `go test ./internal/domain/title/... ./internal/archlint/...`, `go build ./...`, `npm run lint:fields`,
`npm run lint:colors`, imports entre features.


- [x] F6.1 Retraits : `WeaponAccuracyChart`, `ApproximateLegend`, `SquadWeaponAccuracyBars*` déjà retirés par B5 ; la ligne 12 du catalogue des graphes (README) est retirée ; clés `synthesis.charts.weapon_accuracy_title` et `weapon_accuracy_shots_unit` retirées (sans lecteur). `weapon_accuracy` de `capabilities.ts` gardée (lue par la Synthèse). Anciens noms : 0 résultat hors `.ai/`.
- [x] F6.2 Import cassé de `squadPrecision.logic.ts` : types de `@/lib/api/types`, casts retirés ; l'appel de `precisionTooltipLines` de Séries corrigé (`share` non nul).
- [x] F6.3 Un seul libellé de période : `periodContextLabel` étendu (sessions, dates d'une période bornée) ; `squadPrecisionContext` s'y appuie ; trois clés `common.period.context_*` ; textes rendus inchangés.
- [x] F6.4 `lint:fields` : textes du bloc Précision en un fichier par langue (`components/precision/i18n/{fr,en}.ts`, forme admise par le linter) ; aucune exception ajoutée.
- [x] F6.5 Exception `weapon_accuracy` de `orphanCapabilityAllowlist` retirée ; `port.WeaponAccuracyRow`, `LoadWeaponAccuracyAggregated`, leurs requêtes et le fichier `weapon_accuracy_film_repo.go` retirés avec leurs tests (aucun appelant de production, vérifié par grep).

Revue adversariale du diff cumulé du front (Sonnet, une ronde), avec le tableau 4.9 en contrat.

## 8. Clôture (pilote)

- [x] 8.1 Intégration des pistes dans `feat/precision-affichage` (avant chaque fusion : tête du worktree = la branche ;
  tous les gardes du front, contrat Go, tests supprimés comparés à la référence).
- [x] 8.2 Gates du pilote, en série, journaux lus en entier : `go test ./...` ; `-tags=integration` des paquets
  touchés ; `make go-api-lint` ; `npx vitest run` complet une fois ; `make check-types` ; imports entre features.
  `make gate-push` n'est pas lancé ici (seulement avant `main`).
- [x] 8.3 Témoins : diff d'`openapi.yaml` conforme à B5 ; fichiers des blocs gardés (D-4) et leurs tests sans diff
  (`git diff --stat` vide sur la liste de 0.8).
- [x] 8.4 Données du poste : démarrage du serveur de dev, rattrapage au démarrage observé dans le journal, révision
  rangée ; requêtes de contrôle de B1 rejouées ; un profil Halo 5 contrôlé par l'API (pas de tête, précision servie).
- [x] 8.5 Contrôle des états par le pilote sur les réponses réelles (match classique, Fiesta, film incomplet, session
  avec film incomplet, comparaison, Escouade, Séries, Tendances) : « bon » seulement sur preuve complète, sinon
  laissé au user.
- [x] 8.6 Lignes de vérification à l'écran ajoutées à l'artefact des vérifications du user (collection `verifs`), une
  par page et par état de 4.2 à 4.7.
- [x] 8.7 Revue finale (Fable) sur le diff cumulé contre `release/v8.3.0`.
- [x] 8.8 Fusion dans `release/v8.3.0` (D-14), branches des pistes supprimées, caches dédiés nettoyés.
- [x] 8.9 `.ai/thought_log.md` (entrée de clôture), `.ai/BACKLOG.md` (entrée retirée, ligne dans « Récemment
  complété »), `.ai/REGISTRE_REPORTS.md` (reports éventuels), `.ai/project_map.md` si un paquet neuf.
- [x] 8.10 Gestes de production : aucun propre à ce chantier (rattrapage automatique au démarrage) ; à noter dans
  `.ai/gestes_prod_8_3_0.md` que le premier démarrage en production relit les artefacts de rejeu (durée mesurée en
  0.12).

## 9. Règles d'exécution

- Ordre : 0, puis les pistes selon le chemin critique (section 2). Une étape n'est close que gate passé et compte
  rendu relu par le pilote sur pièces.
- Statuts : `[x]` fait, `[~]` couvert ailleurs (référence), `[!]` non traité (justification écrite). Aucune case vide
  à la clôture.
- Hors périmètre (ne pas toucher) : la fiche des tirs du rejeu, le décodeur, les variantes B et C de la maquette, la
  matrice et la comparaison victoire / défaite de Tendances, tout ce que liste D-4.
- Aucun commit sur `release/v8.3.0` ni `main` par un agent ; agents sans poussée.

## 10. Blocages connus

- **2026-12-12, E-1 tranché par le user : le plan s'applique tel qu'écrit.** Constat de l'étape 0 (annexe, 0.2,
  « Étape 0 bis » et « Étude du décodeur ») : aujourd'hui le film ne marque à la tête que la touche mortelle ; une
  touche à la tête sur bouclier actif n'est portée par aucun champ. Décision du user : la part des têtes compte toutes
  les touches marquées tête, frag ou non (D-9 inchangée) ; d'autres chantiers, hors de ce plan, comblent les touches à
  la tête sur bouclier actif. Rien ne change dans les sections 1, 3 et 4 à ce titre.

- Variante de stockage tranchée par 0.1 seulement.
- Taille de `precision_series` (0.5) : si elle dépasse 300 ko, décision du pilote avant B5.
- Le rattrapage relit tout le parc au premier démarrage : durée et mémoire mesurées en 0.12 avant B2.

## 11. Découvertes

(Une ligne par découverte : date, constat, preuve, décision. Aucun correctif hors périmètre.)

- 2026-12-12 — Séries temporelles : quand la précision existe, le graphe « Écart au FDA attendu » n'est déjà plus monté
  sur Infinite (annexe, E-15). Décision du pilote : F3.2 garde la disposition actuelle ; pas de correctif.
- 2026-12-12 — `HeadshotMultiplier` tombe sur des touches qui atteignent la vie une fois le bouclier percé (étude du
  décodeur, 36 films ; déduit : tête non mortelle), contre la lecture « pas une tête » de la mesure de concordance.
  Non tranché ; D-9 inchangée (`Headshot` seule). Pour les chantiers de la tête sur bouclier actif.
- 2026-12-12 — F1 : E-9 cite cinq palettes ; `palettes/spartan.ts` est la palette de personnalisation Halo 5, pas une
  palette de jetons (`pickPalette` en sert quatre). Jetons posés sur les quatre. Pas de correctif.
- 2026-12-12 — F1 : `components/charts/ApproximateLegend.tsx` n'a que deux lecteurs, `WeaponAccuracyChart` et
  `SquadWeaponAccuracyBarsChart`, tous deux retirés en F6 ; il deviendra du code mort (règle 7) et n'est pas dans la
  liste fermée de F6. À ajouter à F6 par le pilote.
- 2026-12-12 — Le build du jeu n'est rangé nulle part (ni document, ni manifeste, ni base) ; les contrôles se font par
  mois de match (E-13).
- 2026-12-12 — B3 : le libellé de « Toutes armes » (`Total.Label`, `TrendsWeaponRow.Label` vide) est laissé à B5 (message i18n) ; `HeadCapableWeapons` somme les identifiants d une même arme par `Key` (clé de registre) mais B4 doit déjà réunir les lignes par match (E-3). Décision du pilote : aucune.

- 2026-12-12 — Revue B1+B2, P2-1 : un échec d’acquisition de l’écrivain arrête la passe du rattrapage jusqu’au
  prochain démarrage (révision non rangée, conforme à B2.1). Pas de nouvel essai dans la passe : à reprendre hors de ce plan.
- 2026-12-12 — Revue B1+B2, P3-1 : les matchs sans bilan par arme sont relus à chaque passe reprise (aucune ligne, donc
  jamais « à jour »). Coût borné à un démarrage par révision ; accepté.
- 2026-12-12 — B5 : `LoadWeaponAccuracyAggregated` n'a plus d'appelant de production (les quatre services passent par
  `LoadWeaponAccuracyByMatch`) ; gardé par B4.1, à retirer (code mort, règle 7) avec `port.WeaponAccuracyRow` si plus lu. Non traité.
- 2026-12-12 — B5 : `precision_weapon` (Séries) ne figure pas dans le schéma de requête de `openapi.yaml` : le corps est lu en
  `RawBody`. Le type écrit à la main `TimeseriesQueryRequest` de `lib/api/types.ts` porte le champ. Pas de correctif.
- 2026-12-12 — B4 avait omis `weapon_head_hits` dans `FEATURE_LABEL` (`lib/capabilities/FeatureUnavailable.tsx`, erreur `tsc`) ;
  corrigé dans le commit de B5.
- 2026-12-12 — B5 a déjà retiré `WeaponAccuracyChart`, `ApproximateLegend`, `SquadWeaponAccuracyBarsChart`,
  `squadWeaponAccuracyBarsChart` et leurs tests (sans lecteur après le retrait des anciens champs) : la liste de F6 rétrécit
  d'autant. Restent pour F2 à F6 : clés de traduction sans lecteur, clé `weapon_accuracy` de `capabilities.ts` et de `_sections.ts`,
  libellé `accuracyTitle` de `SquadPerformanceCharts`. La capacité `weapon_accuracy` n'a plus de lecteur web : exception datée
  dans `orphanCapabilityAllowlist` (test de parité des capacités), à retirer dès que F2 à F5 la relisent.
- 2026-12-12 — Tendances : les libellés d'armes suivent la langue de l'en-tête de la requête (contexte), pas le champ `locale` du corps.
- 2026-12-12 — Gate de B1 : le MA40 passe le seuil D-11 de justesse (0,059 %, 242 têtes, lignes suffisantes). Seuil inchangé.
- 2026-12-13 — F6 : clés de manifeste sans lecteur littéral, hors précision par arme, laissées (hors périmètre) : `squad.kpi.avg_accuracy`, `squad.contrib.accuracy_title`, `session.compare.radar_axis_accuracy`, `timeseries.distributions.accuracy_title`, `match_view.team.scoreboard_col_accuracy`, `synthesis.kpi.raw_accuracy`, `synthesis.kpi.top_accuracy` (lecteur dynamique possible, non vérifié). Les tests des fakes de `LoadWeaponAccuracyAggregated` ont été retirés avec la méthode.

- 2026-12-12 — Zone du corps dans le film (session du décodeur, non revérifié par le pilote) : la tête sur bouclier
  actif est lisible (zone 3) ; le décodeur publiera `zone` par touche et `zones` par arme. Décision du user (relayée) : ce
  plan ne se rouvre pas ; après publication, la source de `head_hits` passe aux zones dans un chantier suivant, par une
  nouvelle `ProjectionRev` (le rattrapage B2 relit alors le parc seul). Silhouette par zones sur Synthèse : backlog.

- 2026-12-12 — Décision du user pour la suite (après publication des zones par le décodeur) : les graphes de précision
  décomposent autant que possible : chaque zone publiée par le décodeur a sa part (tête, torse, bassin, bras gauche,
  bras droit, jambe gauche, jambe droite, plus « sans zone »). Ce plan livre tête / corps / manqué ; le découpage vient
  avec le passage aux zones.

- 2026-12-12 — Décision du user pour la suite (zones) : silhouette « Zones touchées » sur Synthèse à côté du bloc
  Précision (liée au choix de l’arme, « Toutes armes » par défaut) et en petit dans l’onglet Arsenal du match ; barres
  décomposées par zone sur toutes les pages du bloc ; pas de silhouette sur Sessions, Escouade, Séries ni Tendances ;
  matchs sans zone = silhouette grise en pointillé ; Halo 5 sans silhouette ; Tendances : grille « Zones touchées »
  (zones × 12 mois puis horizons, liste « Arme ») sous la carte « Précision par arme » (accord du user). Maquette :
  `.ai/annexes_precision_affichage/maquette_zones/index.html` (artefact publié le 2026-12-12, VALIDÉE par le user le 2026-12-12 : silhouette tirée du dessin du user (Mark VII de face, bras en A, visière à encoche), teintes par palette, taille fixe ; version finale validée le 2026-12-13).
- 2026-12-12 — F2 : la Synthèse relit la capacité web `weapon_accuracy` (`SynthesisPage.tsx`) : l'exception datée de
  `orphanCapabilityAllowlist` (`capabilities_parity_test.go`) devient périmée pour `TestOrphanCapabilityAllowlistIsCurrent`
  (capacité accordée ET lue). Non retirée par F2 (fichier Go, hors périmètre) : F6 la retire, le test Go reste rouge d'ici là.
- 2026-12-12 — F2 : ordre commun de la comparaison de sessions, précision « additionnée » lue comme touches réunies sur tirs
  réunis (et non somme des deux pourcentages, qui classerait une arme utilisée deux fois au-dessus d'une meilleure).
- 2026-12-12 — F2 : le contexte « Période : 30 jours » de la Synthèse vient de `periodContextLabel` (`components/shell/_filter_pills/periodLabel.ts`),
  que F4 (Escouade, même libellé de période) doit réutiliser au lieu d'en écrire une seconde copie (règle 6).

- 2026-12-13 — Revue adversariale du front (une ronde, Sonnet) : aucun P0 ; 20 lignes sur 22 tenues, C10 et C18 partielles. Corrigés (41146fed8e) : carte des Séries grisée après retour sur « Toutes armes », ligne grisée « film incomplet » dans la comparaison, infobulle des Séries quand `base_hits` vaut 0, nombres de l aide de Tendances, clé `approximate_hint` sans lecteur. Notés sans traitement (cas que le serveur ne sert pas, ou sans effet visible) : `RangeError` sur une date de match invalide (`precisionSeries.logic.ts`), carte des Séries vide pendant le premier chargement d une arme, capacité web `weapon_head_hits` sans `useCapability` (le bloc lit `head_capable`), « têtes 0 % » si `known` arrive sans `share`.
- 2026-12-13 — Contrôle 8.5 sur les réponses réelles : les tirs par arme (film) additionnés dépassent le compteur du jeu sur 349 matchs « détail disponible » sur 944 (médiane 1 %, pire 14 %, ex. CTF `8b512df2`), et `base_hits` peut dépasser les touches du compteur. Conforme à D-12 (total = compteur, lignes d armes = film estimé, part et barre en rapports du film), aucune somme affichée : pas de correctif dans ce plan ; écart du décodeur à étudier hors plan. Vu aussi : `incomplete_matches[].map_label` vide dans la vue du match (non exigé) ; 29 sessions de la liste rendent 404 au détail (hors précision, non étudié).
- 2026-12-13 — Revue finale (Fable) : aucun P0 ; P1-1 (lecture de toute la table à chaque page) et P1-2 (plafond de 20 armes en Sessions) corrigés avec P2-3, P2-4 et P2-5 (8c9f0482e9). Notés sans traitement : P2-1 seuil de 50 têtes, une arme peu jouée d'une petite base (bureau neuf, démo) s'affiche « sans tête » puis bascule quand la base grossit (décision du user demandée le 13/12 : liste figée dans la configuration ou calcul gardé) ; P2-2 les Séries recalculent toute la page au choix d'une arme (perf non mesurée) ; P2-6 seule la Synthèse lit `useCapability('weapon_accuracy')`, `MIN_WEAPON_MONTH_MATCHES` recopie le seuil Go ; P3 passe ancienne écrite après une neuve si un rejeu est régénéré pendant une rafale du rattrapage, Halo 5 sans ligne d'arme dirait « film non lu », case de Tendances identifiée par le libellé, films incomplets décidés par la capacité des têtes.
## 12. Reprise de session

Lire ce fichier (statuts), puis `git log --oneline -10` de `feat/precision-affichage` et de chaque branche de piste,
puis `ListAgents`. Reprendre au premier item non coché du chemin critique.

## 13. Journal d'exécution

(Une ligne par étape close : date, étape, commit, gate.)

- 2026-12-12 — F1 intégrée dans `feat/precision-affichage` (67321e83d2) ; gate relu par le pilote (vitest du composant
  71/71). Couleurs : valeurs de départ refusées par le test de contraste (E-9 l'autorise) ; retenues par palette, tête
  `#EA299B` dans la palette par défaut ; quatre palettes d'interface (`spartan` n'en est pas une).
- 2026-12-12 — étape 0 close (annexe `etape0.md`) ; E-1 tranché par le user (plan tel qu'écrit) ; corrections E-2 à E-19 retenues.
- 2026-12-12 — F1 close (composant partagé « Précision », branche `feat/precision-affichage-bloc`) ; gates : vitest
  `src/components/precision` + `src/lib` (263 fichiers, 2 907 tests), gardes de `components/` et des grilles, `tsc -b`,
  imports entre features et couleurs propres ; C1 à C12 prouvés par tests.
- 2026-12-12 — B3 close (branche `feat/precision-affichage-calcul`) : paquet `analysis/weaponprecision`, types dans `domain/weapon_precision.go`, cadre de `analysis/trends` exporté (`trends.Frame`, seuils `MinMatchesMonth` et `MinMatchesCompare`) ; gates : tests `analysis` et `domain`, `archlint`, lint.
- 2026-12-12 — B1 close en code (migration, persister, projection, aide, skill), gates Go lus ; reste le gate sur les données du poste, fait par le pilote (`backfill-weapon-accuracy --force`, requêtes de contrôle, liste D-11).
- 2026-12-12 — B2 close en code (rattrapage en tâche de fond, commande sur la même fonction), gates Go lus ; durée sur disque froid à mesurer par le pilote au gate de B2.
- 2026-12-12 — Gate de B1 sur les données du poste (pilote) : 1 457 matchs écrits, 0 échec, 3 min 18 s ; contrôles propres
  (annexe, « Gate de B1 sur les données du poste »). Revue adversariale B1+B2 : aucun P0 ni P1 ; P2-2 et P3-2 corrigés
  dans la piste, P2-1 et P3-1 notés en section 11.
- 2026-12-12 — correctifs de la revue de B1+B2 : révision retenue par un artefact illisible (relu une fois), attente d'une partie avant chaque rafale d'écriture.
- 2026-12-12 — B4 close (branche `feat/precision-affichage-api`) : port, dépôt par match, totaux de têtes, compteur du jeu,
  capacité `film.weapon_head_hits` ; gates : tests `platform/duckdb`, `port`, `games`, `domain`, `service` (unitaires et `-tags=integration`), `archlint`, lint.
- 2026-12-12 — B5 close (branche `feat/precision-affichage-api`) : services des six pages, helper unique de chargement et son
  garde-rail, anciens champs retirés, `openapi.yaml` et `generated.ts` régénérés ; gates : tests unitaires et `-tags=integration`
  de `domain`, `port`, `analysis`, `service`, `api`, `games`, `platform/duckdb`, `contracttest`, `archlint` seul, lint, `tsc`,
  vitest des dossiers touchés et de `src/lib`.
- 2026-12-12 — F4 close (branche `feat/precision-affichage-escouade`) : bloc par joueur dans `SquadFragSection`, liste « Arme », lignes grisées ; gates : vitest `src/features/squad` + `src/components/precision` (117 fichiers, 1 129 tests), `tsc -b`, eslint, imports entre features ; C17, C20, C22 prouvés par `SquadPrecisionBlock.test.tsx` et `squadPrecision.logic.test.ts`.
- 2026-12-12 — F3 close (branche `feat/precision-affichage-series`) : `components/charts/precisionSeriesOption.ts` et `PrecisionSeriesChart.tsx`, carte `TimeseriesPrecisionCard.tsx` et `precisionSeries.logic.ts` (E-8), clé `timeseriesPrecision`, disposition [Précision | FDA] gardée (E-15) ; gates : vitest `features/timeseries`, `components/charts`, `components/precision`, `lib/query`, `lib/accessibility`, `tsc -b`, eslint des fichiers touchés, imports entre features et couleurs propres ; C10, C18, C20 et C22 prouvés par tests.
- 2026-12-12 — F5 close (branche `feat/precision-affichage-tendances`) : carte « Précision par arme » de Tendances, `Heatmap2DChart` étendu (E-10) ; C10 (Tendances), C19, C20 et C22 prouvés par tests ; gates : vitest `src/lib`, `src/components`, `src/features/tendances`, `tsc -b`, eslint, imports entre features.
- 2026-12-12 — Maquette des zones touchées validée par le user (silhouette Mark VII, quatre palettes, taille fixe) ; elle servira au chantier des zones, hors de ce plan.
- 2026-12-12 — F2 close (branche `feat/precision-affichage-pages`) : bloc « Précision » branché sur l'onglet Arsenal du match, Sessions
  (pleine page et comparaison) et Synthèse ; types provisoires remplacés par les réexports ; C12 à C16, C20, C22 prouvés par tests.
- 2026-12-13 — F6 close (worktree d'intégration) : retraits, import de l'Escouade, libellé de période unique, textes par langue, exception de capacité et code mort Go retirés ; gates : vitest (598 fichiers, 6 012 tests), `tsc -b`, `lint:fields`, `lint:colors`, imports entre features, Go `domain`/`port`/`service`/`platform/duckdb` (unitaires et `-tags=integration`), `archlint`, `make go-api-lint` (0 issue).
- 2026-12-13 — correctifs de la revue du front (5 constats retenus) : carte des Séries plus grisée au retour sur « Toutes armes », comparaison de sessions « film incomplet » quand l'autre session n'a pas de détail, clé `synthesis.charts.approximate_hint` retirée, infobulle des Séries « Arme sans tir à la tête » quand la base de touches est nulle, nombres de l'aide Tendances tirés des constantes ; chacun avec un test écrit d'abord en échec.
- 2026-12-13 — Clôture 8.1 à 8.6 (pilote) : release/v8.3.0 intégrée (8d435c6b66, sans conflit) ; `go test ./...` (257 paquets), `-tags=integration` des 20 paquets touchés, vitest complet (1 692 fichiers, 18 389 tests), `tsc -b`, imports entre features : verts ; témoins conformes (schémas d'`openapi.yaml` de B5, blocs gardés sans diff hors trois `export` de `tendancesMatrix.logic.ts`) ; serveur de dev sur le parc : révision `2026-12-12.1` rangée au démarrage (2 050 matchs, 1 457 à jour, 593 sans artefact, 0 illisible) ; états de 8.5 bons sauf rendu de la comparaison et Tendances Halo 5 (aucune donnée dans l'année), laissés au user ; 8 lignes `prec-*` dans l'artefact des vérifications.
- 2026-12-13 — correctifs de la revue finale (5 constats retenus) : totaux de têtes par arme gardés en mémoire par base partagée, vidés à l'écriture d'une passe (`PersistPass`, ADR 0036 I3, garde `TestWeaponHeadTotalsInvalidatedByPersistPass`) ; Sessions sans plafond d'armes (D-5) ; champs sans lecteur retirés ou réduits (`total.label` lu par le web, `head.base_hits` du bloc, `incomplete_matches[].match_id` et `prev_matches` des horizons retirés, `incomplete_matches` servi en Sessions seulement par `BlockOptions`), `openapi.yaml` et `generated.ts` régénérés ; capacité fine `film.weapon_head_hits` lue par la projection (`ProjeterPrecision(..., tetes)`, `Options.Heads` du rattrapage, de la commande et du démarrage) ; `docs/COMMANDS.md`, `docs/FR/COMMANDS.md` et skill `db-schema` à jour. Hors mission, inchangés : seuil de 50 têtes, Séries qui recalculent la page, `useCapability` de la Synthèse, recopie de `MIN_WEAPON_MONTH_MATCHES`, quatre P3.
- 2026-12-13 — 8.8 : fusion dans `release/v8.3.0` (c6a2151bf6), CI verte (run 49100564452) ; worktrees, branches des pistes et caches dédiés supprimés (12 Go libérés). Plan clos ; restent les vérifications à l'écran du user et sa décision sur le seuil des armes « à tête ».
- 2026-12-13 — Liste des armes sans tête figée (branche `fix/precision-armes-sans-tete`, D-11 amendé) : mesure sur le parc du poste (annexe), 11 armes à tête et 15 clés sans tête, 0 écart de verdict sur les armes nommées ; liste portée par `weapon_names.toml`, chargée par le registre des mappings et injectée par `api/wire` (port `WeaponHeadPolicy`) ; code de déduction, cache et garde-rail d'invalidation retirés ; test de base presque vide (échoue sur l'ancien code, passe sur le nouveau).
