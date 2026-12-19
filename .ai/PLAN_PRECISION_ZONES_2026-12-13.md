# Plan : zones touchées (silhouette, barre décomposée, tête lue dans les zones)

Date : 2026-12-13. Étape 0 faite le même jour (annexe `.ai/annexes_precision_zones/etape0.md`). Plan accepté par le user le
2026-12-13 (« vas y go », réponses à Q1 et Q3 en section 1.3).
Contrat d'exécution : skill `plan-execution` (avec `levelup-plan`). Ce plan fait foi sur la maquette pour tout ce
qu'il écrit ; pour le reste, la maquette fait foi.

- Maquette validée par le user (2026-12-12, version finale le 2026-12-13), à ne pas rouvrir :
  `.ai/annexes_precision_affichage/maquette_zones/index.html`.
- Plan précédent, clos et fusionné : `.ai/PLAN_PRECISION_AFFICHAGE_2026-12-11.md`. Ses décisions D-1 à D-20 restent
  vraies sauf celles que ce plan amende (D-2, D-9, D-10, D-11, D-12 : section 1.2).
- Entrée du backlog : `.ai/BACKLOG.md`, section « précision », puce « Morphologie des touches dans LevelUp ».

## 0. Objectif et critère de succès

Montrer où les tirs atterrissent sur le corps de la cible : une silhouette « Zones touchées » sur la Synthèse et dans
l'onglet Arsenal du match, une barre de précision découpée par zone sur les pages du bloc « Précision », une grille
« Zones touchées » sur Tendances. La part des têtes vient désormais de la zone tête (elle compte la tête sur bouclier
actif), plus de la catégorie `Headshot`.

Critère de succès observable :

1. Chaque page de la section 4 montre ses états, conformes ligne à ligne au tableau de conformité (4.8), vérifiés par
   le pilote sur des données réelles au schéma 156 ou 157, puis par le user à l'écran.
2. Pour un match dont le rejeu porte des zones, la somme des zones et de « sans zone » égale les touches de chaque
   arme, et la part des têtes du bloc égale celle de la silhouette.
3. Un match sans zone (rejeu d'avant le schéma 156, film sans touche lue, Halo 5) ne montre aucun chiffre de zone ni de
   tête : silhouette grise en pointillé, barre grise, jamais 0.
4. La catégorie `Headshot` n'alimente plus aucun chiffre du bloc ; son code de comptage, la liste figée des armes sans
   tête et leurs tests n'existent plus (sous réserve de Q1).
5. Les chiffres qui ne dépendent pas des zones (tirs, touches, précision, « ≈ ») n'ont pas bougé.

Branche d'intégration : `feat/precision-zones` (worktree `LevelUp-wt-zones`), tirée de `release/v8.3.0`. Fusion dans
`release/v8.3.0` à la clôture.

## 1. Décisions

### 1.1 Décisions du user (2026-12-12 et 2026-12-13), à ne pas rouvrir

- **U-1** Silhouette « Zones touchées » sur la Synthèse, à côté du bloc Précision, liée au choix de l'arme (« Toutes
  armes » par défaut) ; en petit dans l'onglet Arsenal du match.
- **U-2** Barres décomposées par zone sur les pages du bloc (portée exacte : Q3).
- **U-3** Pas de silhouette sur Sessions, Escouade, Séries temporelles ni Tendances.
- **U-4** Matchs sans zone : silhouette grise en pointillé.
- **U-5** Halo 5 : pas de silhouette.
- **U-6** Tendances : grille « Zones touchées » (zones × 12 mois puis horizons, liste « Arme ») sous la carte
  « Précision par arme ».
- **U-7** La tête vient des zones, par une nouvelle `ProjectionRev` ; le rattrapage relit le parc seul.
- **U-8** « On décompose autant qu'on peut » : chaque zone publiée par le décodeur a sa part, plus « sans zone ».
- **U-9** Aucune régénération du parc pour ce chantier : elle se fait une fois, à la publication de la 8.3.0 (règle 19).

### 1.2 Décisions prises par ce plan (réversibles par le user avant le lancement ; sans contre-ordre, elles s'appliquent)

- **D-1 Source** : les zones se lisent dans le bilan par arme du rejeu, `shotStats[].weapons[].zones` et
  `zoneUnknown`, pas dans `hits[]`. Motif : le bilan est le dénominateur de la précision (touches au centième, avec
  coefficients) ; `hits[]` est un autre compte (annexe, 1). La projection ne lit plus `hits[]`. Amende D-9 du plan
  précédent.
- **D-2 Stockage** : huit colonnes `DOUBLE` nullables ajoutées à `match_weapon_accuracy` : `zone_head`, `zone_chest`,
  `zone_pelvis`, `zone_left_arm`, `zone_right_arm`, `zone_left_leg`, `zone_right_leg`, `zone_unknown`. Valeurs brutes
  du décodeur, non plafonnées (comme `hits`). `NULL` sur les huit = zones inconnues, jamais 0. Recette ADR 0026 :
  `ALTER ADD COLUMN` seul, aucun `UPDATE`, vue `_latest` recréée dans la même migration. Une table voisine (une ligne
  par zone) est écartée : sept fois plus de lignes pour la même lecture.
- **D-3 Zones connues** : la passe d'un match écrit des zones si le rejeu est au schéma 156 ou plus (constante
  nommée) **et** si au moins une arme d'un joueur du rejeu a une zone nommée. Sinon les huit colonnes sont `NULL` pour
  tout le match. Motif : un film ancien sans touche lue, ou un build dont le champ ne se lit pas, ne doit pas produire
  « 100 % sans zone ». Remplace D-10 du plan précédent.
- **D-4 Pas de repli sur `Headshot`** : un match sans zone a une tête inconnue, même si l'ancienne colonne `head_hits`
  porte une valeur. Motif mesuré : la zone tête vaut 8,5 fois la catégorie (annexe, 3.1) ; mêler les deux dans un total
  le fausserait. La colonne `head_hits` n'a plus d'écrivain ni de lecteur ; elle reste en base (DuckDB 1.5.6 refuse
  `DROP COLUMN` sur une table à index), documentée comme retirée dans le skill `db-schema`.
- **D-5 Plafond aux tirs** : quand les touches d'une ligne dépassent ses tirs, le calcul plafonne les touches (règle
  inchangée) et réduit chaque zone et « sans zone » du même facteur `touches plafonnées / touches`. Les proportions
  entre zones ne changent pas ; la somme des zones égale toujours les touches plafonnées. Fait à la lecture
  (`analysis/weaponprecision`), jamais à l'écriture. Mesuré : 6 lignes sur 259, 0,28 % des touches.
- **D-6 Liste figée des armes sans tête : retirée** (réponse par défaut à Q1). Avec les zones, la liste n'a plus de
  raison de donnée : le Needler a 8,9 % de touches en zone tête, les armes explosives sont à 90-100 % « sans zone » et
  se rangent seules. Retirés : la table `[weapons_without_head]`, son chargement, le port `WeaponHeadPolicy`, l'état
  `no_head`, les textes « sans tête » et « Arme sans tir à la tête ». Amende D-11 du plan précédent.
- **D-7 Part des têtes** : touches en zone tête / touches, sur les matchs aux zones connues, pour une arme comme pour
  « Toutes armes » (toutes les armes à libellé). Le bloc et la silhouette affichent donc le même chiffre. La phrase de
  l'aide de la maquette sur l'écart entre les deux disparaît. Amende D-2 et D-12 du plan précédent (lié à Q1).
- **D-8 Périmètre mêlé** : sur un périmètre qui mêle des matchs avec et sans zones, les parts des zones se calculent
  sur les seuls matchs aux zones connues ; la barre applique ces parts à la précision du périmètre entier (règle déjà
  en place pour la part rose). L'aide (i) le dit. Aucun match du périmètre aux zones connues = état « zones
  inconnues ».
- **D-9 Révision** : `weaponprecision.ProjectionRev` prend une valeur datée du jour de B1 (`AAAA-MM-JJ.1`). Le
  rattrapage au démarrage relit les rejeux rangés ; un rejeu d'un schéma inférieur à 156 est compté « schéma ancien »
  et n'écrit aucune passe (ses lignes en place se lisent déjà « zones inconnues »). Un rejeu régénéré écrit ses zones
  par la chaîne existante (`replayartifacts.Deriver`). La révision du `sync_meta` se range comme aujourd'hui.
- **D-10 Capacité** : la clé fine `film.weapon_head_hits` et son pendant de titre `weapon_head_hits` sont renommés
  `film.weapon_hit_zones` et `weapon_hit_zones` (une seule capacité : la tête est une zone). Halo Infinite la déclare,
  Halo 5 non. Le champ `head_capable` du bloc devient `zones_capable`. Aucun branchement sur le slug.
- **D-11 Contrat d'API** : section 3. La grille de Tendances est servie pour une arme à la fois (paramètre de requête
  `zones_weapon`, modèle : `precision_weapon` des Séries), avec la liste des armes.
- **D-12 Barre décomposée partout où le bloc a une barre** (réponse par défaut à Q3) : match, Sessions (pleine page et
  comparaison), Synthèse, Escouade. La barre tête / corps du plan précédent disparaît ; restent la barre grise (zones
  inconnues) et la barre bleue (titre sans zones).
- **D-13 Arme sans aucune zone** (toutes ses touches sont « sans zone », par exemple le M41) : barre grise de la
  largeur de la précision, petit texte « sans zone » à la place de « têtes 0 % des touches ». Décidé par les données de
  la ligne, sans liste.
- **D-14 Rampe de la silhouette** : cinq paliers par palette et par thème, valeurs de la maquette (`PAL.light` et
  `PAL.dark`). Les jetons `--ac-*` ne dépendent pas du thème : la rampe vit dans `lib/accessibility/` (fichier dédié,
  modèle `reliefRamp.ts`), choisie par le thème résolu, gardée par un test (4.7). Les paliers sont fixes : moins de
  10 %, 10 à 20, 20 à 30, 30 à 40, 40 % et plus.
- **D-15 Séries temporelles** : rien de neuf à l'écran. La courbe « Part des têtes » lit la zone tête. Pas de courbe
  par zone (la maquette n'en a pas).
- **D-16 Tendances** : la grille « Têtes, en part des touches » de la carte « Précision par arme » reste, lue dans la
  zone tête. La carte « Zones touchées » vient dessous. Mêmes matchs, mêmes seuils (5 matchs par mois, 10 de part et
  d'autre pour comparer un horizon), même rampe divergente. Absente en vue Escouade et sous Halo 5.
- **D-17 Halo 5** : aucune carte « Zones touchées », aucune phrase d'explication dans l'application (celle de la
  maquette est un commentaire hors démonstration). Le bloc garde sa barre bleue et prend la largeur.
- **D-18 Données d'essai** : tests sur documents construits en code (aucun xuid réel versionné). Mesures et contrôles
  du pilote sur une **copie** dans le worktree : les dix rejeux au schéma 156 du poste, plus au besoin un à trois films
  décodés un par un par `cmd/replay-build` (commande exacte dans l'annexe, 3.2). Jamais de boucle, jamais deux
  décodages à la fois, jamais d'écriture dans `data/` du clone principal ni dans `D:\LevelUp`.
- **D-19 Documentation** : pas d'ADR neuf ni amendé (la recette de stockage est celle de l'ADR 0026, le rattrapage
  celui du plan précédent). Skill `db-schema`, `docs/COMMANDS.md` et `docs/FR/COMMANDS.md` (aide de
  `backfill-weapon-accuracy`), `.ai/thought_log.md`, `.ai/BACKLOG.md`, `.ai/gestes_prod_8_3_0.md`.
- **D-20 Modèles** : aucun Opus. La silhouette a ses tracés et ses mesures dans la maquette ; le reste suit des
  modèles en place.

### 1.3 Questions au user

**Réponses du user (2026-12-13)** : Q1 = liste retirée (« on cherche juste à dire où vont les touches, bonus ou non. Si ça touche la tête ça touche la tête ») ; Q3 = barre découpée partout. Q2 : réponse par défaut. D-6, D-7 et D-12 sont donc tranchées.

Aucune ne bloque le lancement : la réponse par défaut s'applique. Une réponse contraire avant B2 et F2 ne coûte rien ;
après, elle coûte la reprise indiquée.

- **Q1 — La liste des armes sans tête garde-t-elle un rôle ?** Défaut : **non, retirée** (D-6, D-7). Le Needler
  affiche sa part mesurée (environ 9 %), le bloc et la silhouette donnent le même chiffre, « Toutes armes » divise par
  toutes les touches. Autre choix : la garder comme fait de jeu (« pas de bonus de tête ») : la ligne du Needler dit
  « sans tête », l'infobulle de sa tête ajoute « Pas de tir à la tête avec cette arme », le bloc « Toutes armes »
  écarte ces armes (chiffre un peu plus haut que la silhouette, comme dans la maquette) ; la zone tête mesurée reste
  dessinée. Reprise si le user choisit ce second choix après coup : B2.2, B3.5, F2.3 et F5 (retraits annulés).
- **Q2 — Vérifications à l'écran avant la régénération du parc ?** Sur le poste, seuls dix matchs (du 13 décembre) ont
  des zones ; tout le reste s'affichera « zones inconnues » et « têtes — » jusqu'à la régénération de la 8.3.0.
  Défaut : **le pilote contrôle sur ces dix matchs, le user vérifie Synthèse, match, Sessions et Escouade sur eux ;
  Tendances et les périodes longues se vérifient après la régénération.** Autre choix : le user régénère lui-même
  quelques matchs choisis avant ses vérifications (geste du user, un par un).
- **Q3 — Barre décomposée aussi à côté de la silhouette ?** La décision du journal dit « sur toutes les pages du
  bloc » ; la maquette dessine la barre simple tête / corps à côté de la silhouette (Synthèse, match) et la barre
  décomposée « sans silhouette ». Défaut : **décomposée partout** (D-12), d'après « on décompose autant qu'on peut ».
  Autre choix : barre simple sur Synthèse et match. Reprise : une propriété du bloc sur deux pages (F3.1, F3.2), et la
  barre tête / corps à garder dans F2.

## 2. Orchestration, modèles, coût

| Étape | Modèle | Effort | Motif |
|---|---|---|---|
| 0 — instruction sur pièces | Fable | moyen | étape 0 (règle) ; faite |
| B1 données (migration, persistance, projection, rattrapage, capacité) | Sonnet | moyen | recette écrite ; revue adversariale du lot (persist, sync) |
| B2 calcul pur (`analysis/weaponprecision`, domaine) | Sonnet | moyen | |
| B3 dépôt, services, API, types générés | Sonnet | lourd | six pages touchées |
| F1 rampe et silhouette (`components/hitzones/`) | Sonnet | lourd | composant neuf, tracés fournis |
| F2 barre décomposée et sélection de ligne (`components/precision/`) | Sonnet | lourd | composant partagé par cinq pages |
| F3 pages : Synthèse, match, Sessions, Escouade | Sonnet | moyen | |
| F4 Tendances : grille « Zones touchées » | Sonnet | moyen | |
| F5 retraits | Haiku | rapide | liste fermée par recherche |
| Revue adversariale B1 ; revue adversariale du front | Sonnet | moyen | une ronde chacune |
| Revue finale | Fable | moyen | règle |

Chemin critique : 0 → B1 → B3 → F3 et F4 → F5 → clôture. En parallèle dès maintenant : B1, B2, F1 (ils ne dépendent
que des contrats de la section 3). F2 démarre quand F1.1 (la rampe) est intégrée. B3 attend B1 et B2. F3 attend B3, F1
et F2. F4 attend B3 et F1.1.

Pistes et worktrees, dans le dossier parent du clone (jamais `C:\t`), une branche `feat/precision-zones-<piste>`
chacune, supprimée dès son intégration :

| Piste | Worktree | Étapes |
|---|---|---|
| données | `LevelUp-wt-zones-donnees` | B1 |
| calcul | `LevelUp-wt-zones-calcul` | B2 |
| api | `LevelUp-wt-zones-api` | B3 |
| silhouette | `LevelUp-wt-zones-silhouette` | F1 |
| barre | `LevelUp-wt-zones-barre` | F2 |
| pages | `LevelUp-wt-zones-pages` | F3 |
| tendances | `LevelUp-wt-zones-tendances` | F4 |

F5, les intégrations et la clôture se font dans `LevelUp-wt-zones`. Caches Go dédiés
`%LOCALAPPDATA%\go-build-zones-<piste>` et `golangci-zones-<piste>`, supprimés par
`powershell -File scripts/disk-hygiene.ps1 -Lot zones-<piste> -Apply` à la clôture de la piste. Avant de retirer un
worktree : vérifier qu'il ne contient aucune jonction (règle de la mémoire du projet), dans un tour à part.

Coût annoncé : 7 agents Sonnet, 1 Haiku, 2 relecteurs Sonnet, 1 Fable (revue finale). Aucun workflow multi-agents.
Accord du user donné le 2026-12-13.

## 3. Contrats fixés avant de coder

Les noms sont figés. Un écart se signale au pilote, il ne se corrige pas en silence.

### 3.1 Zones

Huit clés, dans cet ordre partout (colonnes, JSON, légende, grille) : `head`, `chest`, `pelvis`, `left_arm`,
`right_arm`, `left_leg`, `right_leg`, `none`. Constantes nommées dans `internal/domain`. Correspondance avec le
décodeur, écrite une seule fois (dans la projection) : `head`, `chest`, `pelvis`, `leftArm`, `rightArm`, `leftLeg`,
`rightLeg`, et `zoneUnknown` pour `none`. Un nom de zone inconnu du décodeur s'ajoute à `none` et se journalise.
Libellés (web seulement) : Tête, Torse, Bassin, Bras gauche, Bras droit, Jambe gauche, Jambe droite, Sans zone ;
Head, Torso, Pelvis, Left arm, Right arm, Left leg, Right leg, No zone.

### 3.2 Base partagée

Migration `shared_match_weapon_accuracy_zones_v1`, placée après `shared_match_weapon_accuracy_head_hits_v1` dans
`internal/migration/order.go` : huit `addColumnIfMissing` (D-2), puis
`execScript(db, MatchWeaponAccuracyLatestViewSQL("match_weapon_accuracy"))`. Idempotente. Les lignes anciennes restent
à `NULL`.

### 3.3 Persistance et projection

```go
// persist : nil = zones inconnues.
type WeaponZones struct {
    Head, Chest, Pelvis, LeftArm, RightArm, LeftLeg, RightLeg, Unknown float64
}
// WeaponAccuracyWeapon : le champ HeadHits est retiré ; Zones *WeaponZones le remplace.
```

Validation du persister : chaque terme ≥ 0 ; somme des huit ≤ touches + 0,05 ; sinon la passe est refusée. La
projection met les zones d'une ligne à `nil` (avec un avertissement journalisé et un compteur) quand la somme s'écarte
des touches de plus de 0,05 ; deux entrées de même arme se somment, zones comprises.

### 3.4 Domaine et API

```go
// "known" | "unknown" (aucun match du périmètre aux zones connues) | "unavailable" (titre sans zones).
type PrecisionZoneState string

// Touches par zone d'une ligne, sur les matchs aux zones connues, après le plafond D-5.
// Hits = somme des huit termes. Les parts se calculent côté web (terme / Hits).
type PrecisionZones struct {
    State    PrecisionZoneState `json:"state"`
    Hits     float64 `json:"hits,omitempty"`
    Head     float64 `json:"head,omitempty"`
    Chest    float64 `json:"chest,omitempty"`
    Pelvis   float64 `json:"pelvis,omitempty"`
    LeftArm  float64 `json:"left_arm,omitempty"`
    RightArm float64 `json:"right_arm,omitempty"`
    LeftLeg  float64 `json:"left_leg,omitempty"`
    RightLeg float64 `json:"right_leg,omitempty"`
    None     float64 `json:"none,omitempty"`
}
```

- `PrecisionLine` gagne `zones PrecisionZones`. Son champ `head` reste, calculé depuis les zones : `state` vaut
  `known`, `unknown` ou `unavailable` (plus de `no_head`, sous réserve de Q1) ; `share` = `zones.head / zones.hits` ;
  `bar_share` identique à `share` ; `head_hits` = zone tête arrondie.
- `PrecisionBlock.head_capable` devient `zones_capable`.
- `WeaponPrecisionRow.HeadHits` est remplacé par `Zones *WeaponZoneHits` (huit `float64`, `nil` = inconnues).
- Séries : forme inchangée ; `head_hits` et `base_hits` des points viennent des zones (`base_hits` = touches du match
  aux zones connues).
- Tendances, réponse `weapon_zones` (absente en vue Escouade et quand le titre n'a pas la capacité) :
  `{ weapons: [{weapon_id, label}], selected_weapon_id, state, rows: [{ zone, cells TrendsWeaponCells }] }`, huit
  lignes dans l'ordre de 3.1, `weapon_id` vide = « Toutes armes ». Une case porte la part de la zone dans les touches
  des matchs aux zones connues de la période ; `matches`, `shots`, `hits` comme dans `TrendsWeaponCells` (ici `hits` =
  touches de la zone). `state` vaut `unknown` quand aucune case n'a de valeur faute de zones. Paramètre de requête
  `zones_weapon` (clé de l'arme, vide = « Toutes armes »).
- Règle 18 : chaque champ ci-dessus a son lecteur (silhouette, barre, grille). Un champ sans lecteur à la revue finale
  se retire.

### 3.5 Web

- Types : réexports de `lib/api/types.ts` après B3 ; avant, F1 et F2 déclarent des interfaces provisoires de même
  forme dans leur dossier, que F3 supprime (garde `response-types`).
- Rampe : `lib/accessibility/zoneRamp.ts` exporte `zoneStepOf(part)` (0 à 4), `zoneRampColor(palette, thème, palier)`
  et `zoneRampInk(palette, thème, palier)` (noir ou blanc). Ces trois noms sont le contrat entre F1 et F2.
- Clé de requête : `trends` gagne le segment `zonesWeapon` (dans `lib/query/keys.ts`, jamais inline).
- Capacité web : `weapon_hit_zones` (remplace `weapon_head_hits`).

## 4. Spécification de l'interface (référence de conformité)

### 4.1 Carte « Zones touchées » (composant neuf `components/hitzones/`)

- En-tête : titre « Zones touchées », aide (i), liste « Arme » (« Toutes armes » puis les armes du bloc), contexte gris
  à droite « 11 208 touches » (« — » si zones inconnues).
- Figure : les sept tracés et la visière de la maquette (`SHAPE`, `VISOR`, ordre de dessin `ORDER`), recopiés tels
  quels dans un fichier de données. Vue de face : la droite de la cible est à gauche de l'écran. Cadre fixe : largeur
  `min(100 %, 476 px)`, rapport 500/402, jamais réduit par la mise en page.
- Teinte d'une zone : palier de sa part des touches (D-14). Contour de 2 px de la couleur de la carte ; au survol, au
  focus et quand la zone est épinglée, contour de la couleur du texte.
- Libellés : tête, bras et jambes par un filet, un point et deux lignes (nom, part en gras) ; torse et bassin posés
  sur la zone, en noir ou blanc selon le palier.
- Sous la figure : « Sans zone 7 % (263) », avec son infobulle ; la légende de sens « Vue de face : la droite de la
  cible est à gauche de l'écran. » ; la ligne de la zone épinglée (annoncée aux lecteurs d'écran).
- Clic, Entrée ou Espace sur une zone ou son libellé : l'épingle ; un second clic la retire. Le focus reste sur la
  zone. Changer d'arme retire l'épingle.
- Légende en bas : « Part des touches » puis les cinq paliers (« < 10 % », « 10–20 % », « 20–30 % », « 30–40 % »,
  « ≥ 40 % »).
- Aide (i) : « Part des touches reçue par chaque zone du corps de la cible, d'après le film. Gauche et droite sont
  celles de la cible. Les touches dont le film ne donne pas la zone sont comptées à part. » (la dernière phrase de la
  maquette, sur l'écart avec le bloc, n'est pas reprise : D-7).
- Apparition : zones en fondu décalé de 45 ms (0,55 s), fondu court au changement d'arme ; aucune animation sous
  `prefers-reduced-motion`.
- Zones inconnues : zones au fond de carte, contour gris en pointillé, visière en pointillé, valeurs « — », message
  encadré en pointillé « Zones inconnues pour ces matchs : film sans zone », pas de légende, pas de ligne « Sans
  zone ».
- Variante compacte (match) : figure de 170 px (rapport 308/402), sans libellés ; contexte « <gamertag> · <arme> » ;
  « Sans zone » puis la liste des sept zones avec leur part, sur deux colonnes (quatre sous 560 px de conteneur) ; pas
  de liste « Arme », pas de légende.

### 4.2 Barre décomposée (bloc « Précision »)

- Segments, de gauche à droite : tête, torse, bassin, bras gauche, bras droit, jambe gauche, jambe droite, sans zone ;
  le reste de la piste est le manqué. Largeur d'un segment = précision × part de la zone (D-8).
- Couleurs : tête = jeton `precision-head` ; torse palier 4 ; bassin palier 2 ; bras gauche palier 0 ; bras droit
  palier 0 hachuré (bandes à 135°, 45 % de fond de carte) ; jambe gauche palier 3 ; jambe droite palier 3 hachurée ;
  sans zone = jeton `precision-unknown`.
- Barre de 16 px (20 px pour « Toutes armes »), trait net de 2 px de la couleur de la carte entre deux segments.
- Zones inconnues : un seul segment gris de la largeur de la précision. Titre sans zones : un seul segment bleu.
  Arme sans aucune zone : un seul segment gris, petit texte « sans zone » (D-13).
- Petit texte sous la valeur : carré de la couleur de tête puis « têtes 34 % des touches » ; « têtes — » si zones
  inconnues ; « sans zone » (D-13) ; rien sous un titre sans zones.
- Légende : Tête, Torse, Bassin, Bras gauche, Bras droit, Jambe gauche, Jambe droite, Sans zone, Manqué ; plus
  « ≈ estimé » si une ligne est approximative. Titre sans zones : « Touché », « Manqué ». Les entrées « Corps » et
  « Tête ou corps inconnu » disparaissent (le gris a un seul nom : « Sans zone »).
- Aide (i) : « Précision : touches sur tirs, toutes armes d'après le compteur du jeu. Zones : part des touches par zone
  du corps de la cible, d'après le film, sur les matchs dont le film donne les zones. »
- Sélection (pages à silhouette) : chaque ligne est un bouton (`aria-pressed`), fond teinté sur la ligne choisie,
  libellé en gras ; « Toutes armes » choisie par défaut.
- Tri, grille, ligne grisée, animation de la barre : inchangés.

### 4.3 Pages

- **Synthèse** : bloc Précision et carte « Zones touchées » côte à côte (grille à colonnes d'au moins 380 px, l'une
  sous l'autre en dessous). Choisir une ligne du bloc ou une arme de la liste change la silhouette ; l'état vit dans la
  page. Titre sans zones : bloc seul, pleine largeur.
- **Match, onglet Arsenal** : bloc Précision et, à sa droite, la carte compacte (colonne de 200 à 240 px ; dessous
  sous 560 px de conteneur) pour le joueur de la page. Film incomplet ou non lu : pas de carte compacte (le bloc garde
  ses deux messages).
- **Sessions** (pleine page et comparaison) et **Escouade** : barre décomposée, pas de silhouette, pas de sélection de
  ligne.
- **Séries temporelles** : inchangée à l'écran (D-15).

### 4.4 Tendances : carte « Zones touchées »

Sous la carte « Précision par arme », contexte « 12 derniers mois », liste « Arme » dans l'en-tête. Huit lignes (3.1).
Colonnes : les 12 mois, un espace, 365 j, 90 j, 30 j, 7 j. Case : part en pourcentage entier ; couleur = écart à la
moyenne des mois de la ligne (rampe divergente en place). Case vide hachurée « — ». Cliquer le nom d'une arme dans la
carte « Précision par arme » choisit aussi l'arme (ligne marquée d'un fond teinté). Légende : « Au-dessus de
l'habitude », « En dessous », « Case vide : pas de donnée ». Aucune case renseignée faute de zones : le message « Zones
inconnues pour ces matchs : film sans zone » sous la grille. Aide (i) : texte `hmZonesInfo` de la maquette.

### 4.5 Infobulles

| Cas | Français | Anglais |
|---|---|---|
| Zone de la silhouette | `Tête · 34 % des touches (703)` | `Head · 34% of hits (703)` |
| Zone, zones inconnues | `Tête · zone inconnue, film sans zone` | `Head · zone unknown, film without zone data` |
| « Sans zone » | `Sans zone · 7 % des touches (143)` / `Le film ne dit pas quelle zone a été touchée` | `No zone · 7% of hits (143)` / `The film does not say which zone was hit` |
| Segment de barre | `BR75 · Tête` / `703 touches : 34 % des touches, 14,6 % des tirs` | `BR75 · Head` / `703 hits: 34% of hits, 14.6% of shots` |
| Piste (manqué) | `BR75` / `2 757 tirs manqués : 57,1 % des tirs` | `BR75` / `2,757 missed shots: 57.1% of shots` |
| Case de Tendances | `Tête · déc. 2026` / `34 % des touches (412)` | `Head · Dec 2026` / `34% of hits (412)` |
| Horizon comparé | ligne de plus `Avant : 31 %` | `Before: 31%` |
| Case vide | `Arme non utilisée`, ou `Pas assez de matchs (3 sur 5)`, ou `Zones inconnues : film sans zone` | `Weapon not used`, `Not enough matches (3 of 5)`, `Zones unknown: film without zone data` |

Le libellé et la valeur d'une ligne du bloc gardent l'infobulle de ligne du plan précédent, dont la ligne des têtes
devient `Têtes 34 % des touches (703)` pour toute arme. Anglais américain (formats `en-US`).

### 4.6 Textes

Tous les textes de 4.1 à 4.5 existent dans chaque langue de `config/locales.toml` (fr et en), dans les dictionnaires
typés des composants (`components/hitzones/i18n/`, `components/precision/i18n/`). Aucun texte composé par le serveur
n'est ajouté.

### 4.7 Couleurs

Aucune valeur hexadécimale ni classe de couleur Tailwind dans `features/` ni `components/`. La rampe (40 valeurs : 4
palettes × 2 thèmes × 5 paliers) vit dans `lib/accessibility/`. Garde-fou neuf, par palette et par thème : chaque
palier à 3:1 au moins contre la carte et la piste ; deux paliers voisins séparés (ΔE OKLab ≥ 8,5), aussi sous
protanopie et deutéranopie ; encre posée sur un palier à 4,5:1 au moins. Si une valeur de la maquette échoue au test,
l'agent l'ajuste au plus près et le note en Découvertes.

### 4.8 Tableau de conformité (gate de F1 à F4 et de la clôture)

Chaque ligne se coche dans le compte rendu de l'agent avec sa preuve (test, ou capture du DOM par jsdom). Aucune ligne
cochée sans preuve.

| # | Élément | Où | Preuve attendue |
|---|---|---|---|
| Z1 | Sept tracés et visière identiques à la maquette, ordre de dessin | F1 | test d'égalité des chaînes de tracé **[x] fait (F1, spartanShape.test.ts)** |
| Z2 | Cadre fixe 476 px / 500:402 ; compact 170 px / 308:402 | F1 | test de classes et d'attributs **[x] fait (F1, HitZonesCard.test.tsx)** |
| Z3 | Cinq paliers fixes, bornes à 10, 20, 30, 40 % | F1 | test de `zoneStepOf` (9,9 / 10 / 39,9 / 40 %) **[x] fait (F1, zoneRamp.test.ts + data-step de HitZonesCard.test.tsx)** |
| Z4 | Rampe : 40 valeurs, contraste et séparation | F1 | garde-fou 4.7 **[x] fait (F1, zoneRamp.test.ts)** |
| Z5 | Libellés à filet (5) et posés (2), encre selon le palier | F1 | test **[x] fait (F1, HitZonesCard.test.tsx)** |
| Z6 | « Sans zone » sous la figure, infobulle exacte | F1 | test **[x] fait (F1, HitZonesCard.test.tsx + hitZones.logic.test.ts)** |
| Z7 | Épingle : clic, clavier, second clic, focus gardé, annonce | F1 | test **[x] fait (F1, HitZonesCard.test.tsx)** |
| Z8 | Légende des paliers ; absente en compact et en inconnu | F1 | test **[x] fait (F1, HitZonesCard.test.tsx)** |
| Z9 | Zones inconnues : pointillé gris, « — », message, pas de légende | F1 | test **[x] fait (F1, HitZonesCard.test.tsx)** |
| Z10 | Compact : pas de libellés, liste des sept zones, contexte « joueur · arme » | F1 | test **[x] fait (F1, HitZonesCard.test.tsx)** |
| Z11 | Animations et `prefers-reduced-motion` | F1 | test de classe **[x] fait (F1, HitZonesCard.test.tsx)** |
| Z12 | Aide (i) et infobulles de zone, fr et en | F1 | tests de chaînes **[x] fait (F1, HitZonesCard.test.tsx + hitZones.logic.test.ts)** |
| Z13 | Barre : huit segments dans l'ordre, largeurs sur les tirs | F2 | test des largeurs (BR75 de l'annexe : 4 824 tirs) **[x] fait (F2, precisionBar.logic.test.ts + PrecisionBlock.test.tsx)** |
| Z14 | Barre : couleurs par palier, hachures à droite, trait de 2 px, 16 px et 20 px | F2 | test **[x] fait (F2, les deux mêmes fichiers)** |
| Z15 | Barre grise (inconnu), bleue (titre sans zones), grise « sans zone » (D-13) | F2 | test **[x] fait (F2)** |
| Z16 | Petit texte : têtes, « têtes — », « sans zone », rien | F2 | test **[x] fait (F2)** |
| Z17 | Légende à neuf entrées ; deux entrées sans zones ; « ≈ estimé » si besoin | F2 | test **[x] fait (F2)** |
| Z18 | Infobulles de segment et de piste, fr et en | F2 | tests de chaînes **[x] fait (F2)** |
| Z19 | Sélection de ligne : bouton, `aria-pressed`, fond teinté, défaut « Toutes armes » | F2 | test **[x] fait (F2, PrecisionBlock.test.tsx)** |
| Z20 | Synthèse : deux cartes liées, liste et clic synchrones, épingle retirée au changement | F3 | test **[x] fait (F3, SynthesisPrecisionCard.zones.test.tsx + precisionZoneLink.logic.test.ts)** |
| Z21 | Match : carte compacte à droite, absente si film incomplet ou non lu | F3 | test **[x] fait (F3, MatchPrecisionCard.zones.test.tsx)** |
| Z22 | Sessions, comparaison, Escouade : barre décomposée, pas de silhouette | F3 | test par page **[x] fait (F3, SessionPrecisionCard.test.tsx + SquadPrecisionBlock.test.tsx)** |
| Z23 | Titre sans zones sur chaque page : pas de carte, bloc pleine largeur, barre bleue | F3, F4 | test par page **[x] fait (F3 : Synthèse, match, Sessions, Escouade ; F4 : TendancesZones.test.tsx)** |
| Z24 | Tendances : huit lignes, colonnes, liste « Arme », clic sur la première carte | F4 | test **[x] fait (F4, tendancesZones.logic.test.ts + TendancesZones.test.tsx + TendancesTab.zones.test.tsx)** |
| Z25 | Tendances : cases vides et leurs trois raisons, message « zones inconnues », légende | F4 | test **[x] fait (F4, mêmes fichiers)** |
| Z26 | Tendances : absente en vue Escouade | F4 | test **[x] fait (F4, TendancesZones.test.tsx, corps de page en vue Escouade)** |
| Z27 | Couleurs par jetons ou rampe, aucune valeur hexadécimale hors `lib/accessibility` | F1 à F4 | `npm run lint:colors` |
| Z28 | Largeur étroite (conteneur de 520 px) : cartes l une sous l autre, grille de Tendances défilante à colonne des noms fixe | F3, F4 | test de classes **[~] F3 fait (Synthèse et match, classes) ; Tendances : grille défilante faite (F4), colonne des noms NON fixe (canevas ECharts) : voir Découvertes F4, à juger à l écran** |

## 5. Étape 0 — instruction sur pièces (Fable) — faite

- [x] 0.1 Forme exacte des zones dans le décodeur v1.12.2 (annexe, 1).
- [x] 0.2 Source à zones sans toucher le parc : dix rejeux au schéma 156 déjà sur le poste ; quatre films anciens
  décodés un par un (annexe, 2 et 3).
- [x] 0.3 Mesure de couverture (annexe, 3).
- [x] 0.4 Code actuel, Go et web (annexe, 4 et 5).
- [x] 0.5 Maquette lue en entier, écarts relevés (annexe, 6).
- [x] 0.6 Témoins (annexe, 7).

## 6. Piste B — données et API (Go)

Gates communs Go (dans le worktree de la piste, cache dédié) :
`cd apps/go-api && go test ./internal/<paquets touchés>/...` ; `go test -tags=integration` des mêmes paquets dès que
`persist`, `sync`, `migration` ou `platform/duckdb` sont touchés ; `go test ./internal/archlint/...` ;
`make go-api-lint`. Compte rendu = sorties lues en entier. Skills à invoquer : `arch-rules`, `db-schema`,
`go-features`.

### B1 — migration, persistance, projection, rattrapage, capacité (Sonnet ; piste données)

- [x] B1.1 Migration 3.2, inscrite dans `order.go` ; test sur DuckDB : huit colonnes, vue recréée (les colonnes y
  sont), lignes anciennes à `NULL`, seconde application sans effet.
- [x] B1.2 Persister : `WeaponZones` (3.3), `INSERT` des huit colonnes, validation ; `HeadHits` retiré du type et de
  l'`INSERT` (la colonne reçoit `NULL`). Tests unitaires et d'intégration : zones écrites, zones `nil`, zones
  incohérentes refusées.
- [x] B1.3 Projection (`sync/replayartifacts/weaponaccuracy.go`) : zones lues dans le bilan, correspondance 3.1,
  règle D-3, somme de deux entrées de même arme, mise à `nil` d'une ligne incohérente (journal et compteur).
  `DocumentPrecision` perd `Hits` ; `compterTetes` et `attribuerTetes` sont supprimés avec leurs tests.
  `killscope.IsHeadshotCategory` reste (autres lecteurs). Tests sur documents construits : zones connues ; schéma 155 ;
  schéma 156 sans aucune zone dans le match ; arme à 100 % `zoneUnknown` dans un match à zones ; bot ; touches sans
  arme ; nom de zone inconnu.
- [x] B1.4 `ProjectionRev` à la date du jour ; commentaire du contrat réécrit (ce que la projection lit, règle D-3).
- [x] B1.5 Rattrapage (`sync/weaponprecision`) : un rejeu au schéma inférieur à 156 est compté (`Report.OldSchema`) et
  n'écrit rien ; il ne retient pas la révision. Tests d'intégration : rejeu ancien = aucune passe, révision rangée ;
  rejeu à zones = passe écrite ; reprise sans refaire.
- [x] B1.6 Capacité renommée (D-10) : `capabilities.toml`, `games/capabilities.go`, pendant de titre, test miroir,
  projection, rattrapage, commande, démarrage. Recherche de l'ancien nom = 0 résultat hors `.ai/`.
- [x] B1.7 Aide de `levelup backfill-weapon-accuracy` (zones), `docs/COMMANDS.md` et `docs/FR/COMMANDS.md`.
- [x] B1.8 Skill `db-schema` : huit colonnes, `head_hits` marquée « sans écrivain ni lecteur depuis le 2026-12 ».
- [x] B1.9 `archlint/film_facade_surface_test.go` vert sans monter de plafond (sinon : Découverte, décision du pilote).

Gate B1 : gates communs. Puis contrôle du pilote sur une copie (D-18), dans le worktree de la piste, serveur de dev
arrêté :
1. Copier dans le worktree la base partagée et `metadata.duckdb` du clone principal, et les dix rejeux de
   `D:\LevelUp\rejeux\halo_infinite\couches-90fa8e5b8fb5` (fichiers `.json.gz` et `.meta`) dans
   `data/cache/replays/halo_infinite/`. Pas d'`app_settings.json` dans le worktree (les chemins par défaut restent
   dans le worktree).
2. `LEVELUP_REPO_ROOT=<worktree> go run ./cmd/levelup backfill-weapon-accuracy` : 10 matchs écrits, 0 échec.
3. Requêtes (CLI duckdb 1.5.6, `-readonly`) sur la copie : pour les dix matchs, somme des huit colonnes = `hits` à
   0,05 près sur chaque ligne ; `zone_head` ≥ ancien `head_hits` de la passe précédente sur chaque ligne ; parts par
   arme égales au tableau de l'annexe 3.1 (BR75 34,0 % en tête, MA40 15,4 %, Needler 8,9 %) ; aucune ligne des 1 447
   autres matchs n'a de zone ; 0 doublon dans la vue `_latest`.
Écart = Découverte ; pas de retouche de règle sans le pilote.

Revue adversariale de B1 (Sonnet, une ronde, skills `adversarial-review` et `levelup-revue`, lentilles anti-ART et
écrivain unique). P0 et P1 corrigés avant B3.

### B2 — calcul pur (Sonnet ; piste calcul ; démarre tout de suite)

`internal/analysis/weaponprecision/` et `internal/domain/weapon_precision.go`.

- [x] B2.1 Types 3.4 ; constantes des zones ; `WeaponPrecisionRow.Zones`.
- [x] B2.2 `prepare` et `addRow` : `zonesKnown` par match (au moins une ligne suffisante à zones non nulles), plafond
  et réduction D-5, cumul par arme. `Headless`, `headKnown`, `PrecisionHeadNone` et `headBase` retirés (Q1).
- [x] B2.3 `BuildBlock` : `zones` de chaque ligne et de « Toutes armes » (D-7, D-8), `head` dérivé, `zones_capable`.
- [x] B2.4 `BuildSeries` : têtes et base lues dans les zones.
- [x] B2.5 `BuildTrendsRows` : têtes lues dans les zones. `BuildTrendsZoneRows(in, weaponID)` : huit lignes, cadre de
  `analysis/trends` réutilisé (mois, horizons, z, seuils), jamais recopié.
- [x] B2.6 Tests de table : cas BR75 de l'annexe (2 067,2 touches, 34,0 % en tête) ; ligne aux touches supérieures aux
  tirs (somme des zones = touches plafonnées, proportions gardées) ; périmètre mêlé (parts sur les matchs connus
  seulement) ; aucun match connu ; arme à 100 % sans zone ; titre sans zones ; mois sous 5 matchs ; horizon sous 10.

Gate B2 : gates communs (pas d'intégration : aucun accès à une base).

### B3 — dépôt, services, API (Sonnet ; piste api ; après B1 et B2)

- [x] B3.1 Dépôt `platform/duckdb/weapon_accuracy_bymatch_repo.go` : lecture des huit colonnes par la vue `_latest`
  seule ; réunion des identifiants d'une même arme (zones sommées) ; la source native (Halo 5) rend des zones `nil`.
  Tests sur DuckDB.
- [x] B3.2 `service/weaponprecisionload` : `HeadsAvailable` devient la capacité des zones ; nouvelle sortie
  `Data.TrendsZoneRows(weaponID)`. Le garde-rail de chargement unique reste vert sans exception.
- [x] B3.3 Six pages : `zones` servi dans les blocs (match, Sessions, Synthèse, Escouade) ; Séries inchangées de
  forme ; Tendances : `weapon_zones` et paramètre `zones_weapon` (3.4), absents en vue Escouade.
- [x] B3.4 Tests de service (ports simulés) par page, dont titre sans capacité ; tests `httptest` des handlers touchés.
- [x] B3.5 Retraits Go (Q1) : `WeaponHeadPolicy`, `api/wire/registry_weapon_heads.go` et son test, chargement de
  `[weapons_without_head]` (`games/mappings/loader_weapon_names.go` et son test), la table du fichier
  `weapon_names.toml`, leurs faux dans les tests de service. Recherche de `WeaponsWithoutHead`, `Headless`,
  `weapons_without_head`, `PrecisionHeadNone` = 0 résultat hors `.ai/`.
- [x] B3.6 `openapi.yaml` régénéré, `make generate-types`, `lib/api/types.ts` réexporte `PrecisionZones` et les types
  de `weapon_zones`. Le web compile (`make check-types`) : les lectures de `head_capable` et de `no_head` cassées par
  le contrat sont corrigées au plus court ici, le reste appartient à F2 à F5.
- [x] B3.7 Mesure : durée de la page Tendances avec `zones_weapon` sur le plus gros profil de la copie ; au-delà de
  300 ms de plus qu'avant, Découverte et décision du pilote avant F4. **Fait en test de bench** (`BenchmarkTrends`,
  `analysis/weaponprecision/trends_zones_bench_test.go`, 2 000 matchs sur 730 jours, 12 armes) : calcul de la carte
  « Précision par arme » 113 ms, avec la carte « Zones touchées » 127 ms, soit +14 ms (+80 Mo alloués), très sous les 300 ms. Le
  chargement (lecture SQL) est partagé : un seul appel du dépôt. Mesure sur le plus gros profil réel de la copie : au pilote
  si voulu (serveur lancé sur la copie, `POST /pages/trends` avec et sans `zones_weapon`) ; non nécessaire au gate.

Gate B3 : gates communs, test de contrat. Témoin : le diff d'`openapi.yaml` (hash de départ dans l'annexe, 7) ne
contient que : `PrecisionZones` ajouté, `PrecisionLine` et `PrecisionBlock` modifiés, les schémas de `weapon_zones`
ajoutés, `TrendsPageResponse` modifié, et l'énumération de l'état de tête réduite.

## 7. Piste F — front

Gates communs web (dans le worktree de la piste) : `npx vitest run <dossiers touchés> --maxWorkers=2` (aucun vitest
qui survit) ; `make check-types` ; `node tools/lint-cross-feature-imports.mjs` ; gardes `*.guard.test.ts` des dossiers
touchés ; `npm run lint:colors` ; `npm run lint:fields`. Vérification visuelle par l'agent : jsdom seulement, jamais
de navigateur. Skills à invoquer : `frontend-patterns`, `color-tokens`, `foundations-usage`.

### F1 — rampe et silhouette (Sonnet ; piste silhouette ; démarre tout de suite)

- [x] F1.1 `lib/accessibility/zoneRamp.ts` (contrat 3.5), valeurs de la maquette, garde-fou 4.7. **Livré et intégré en
  premier** (F2 et F4 en dépendent).
- [x] F1.2 `components/hitzones/spartanShape.ts` : tracés, visière, ancres des libellés (`LB`, `ONZ`), boîtes de vue,
  recopiés de la maquette.
- [x] F1.3 `components/hitzones/SpartanFigure.tsx` et `HitZonesCard.tsx` (pleine et compacte), `hitZones.logic.ts`
  (parts, paliers, textes d'infobulle, contexte) ; 4.1, lignes Z1 à Z12.
- [x] F1.4 Dictionnaires `components/hitzones/i18n/{fr,en}.ts`.
- [x] F1.5 Aucune page de démonstration : les états sont prouvés par les tests.

### F2 — barre décomposée et sélection (Sonnet ; piste barre ; après F1.1)

- [x] F2.1 Segments par zone (4.2), largeurs, petit texte, légende, infobulles de segment et de piste, dans le fichier neuf
  `precisionBar.logic.ts` (`precisionBlock.logic.ts` gardait 314 lignes et dépassait 500 avec la barre) ; la barre tête / corps et
  ses fonctions sont supprimées avec leurs tests (Q3).
- [x] F2.2 `PrecisionRow.tsx` : segments colorés par la rampe, hachures, trait de 2 px, hauteurs ; infobulle par
  segment sans perdre celle de la ligne.
- [x] F2.3 États : inconnu, titre sans zones, arme sans aucune zone (D-13) ; l'état `no_head` et ses textes sont
  supprimés (Q1).
- [x] F2.4 Sélection de ligne : propriétés `selectedKey` et `onSelect` du bloc (absentes = lignes non cliquables).
- [x] F2.5 Dictionnaires `components/precision/i18n/{fr,en}.ts` ; jeton `precision-body` gardé seulement s'il a encore
  un lecteur (barre bleue du titre sans zones).
- [x] Lignes Z13 à Z19 (preuves ci-dessous, tableau 4.8).

### F3 — pages (Sonnet ; piste pages ; après B3, F1 et F2)

- [x] F3.1 Synthèse : grille à deux cartes, état de l'arme choisie dans la page (`usePrecisionZoneLink`), liste et clic synchrones (Z20, Z23).
- [x] F3.2 Match : carte compacte à droite du bloc (Z21, Z23).
- [x] F3.3 Sessions (pleine page et comparaison) et Escouade : barre décomposée (Z22), déjà portée par le bloc ; ordre commun et lignes grisées de la comparaison inchangés (test) ; propriété `headCapable` renommée `zonesCapable`.
- [x] F3.4 Interfaces provisoires remplacées par les réexports de `lib/api/types.ts` : alias `PrecisionZonedLine` retiré, repli mort de `precisionZoneView` retiré. Aucune entrée datée de zones dans `response-types.guard.test.ts` (recherche : 0), donc rien à y retirer.
- [x] F3.5 Capacité web `weapon_hit_zones` : déjà en place dans `capabilities.ts` et `FeatureUnavailable.tsx` (aucune lecture de `weapon_head_hits` dans le web) ; tests Go de parité verts (`TestWeaponHitZonesCoarseFineMirror`, `TestCapabilitiesGoTSMirror`, `TestCapabilityLiteralsInFrontAreDeclaredInGo`).
- [x] Ligne Z28 pour ces pages (test de classes, Synthèse et match).

### F4 — Tendances (Sonnet ; piste tendances ; après B3 et F1.1)

- [x] F4.1 Carte « Zones touchées » (4.4) : `Heatmap2DChart` réutilisé, logique dans un fichier `*.logic.ts`, liste
  « Arme », clic sur une ligne de « Précision par arme », clé `trends` étendue (3.5), requête avec `zones_weapon`.
- [x] F4.2 Carte « Précision par arme » : la grille des têtes n'a plus de ligne absente pour « arme sans tête » (Q1).
- [x] Lignes Z23 à Z26 et Z28 (Tendances) : voir le tableau 4.8 et les Découvertes F4.

### F5 — retraits (Haiku ; worktree d'intégration ; après F3 et F4)

- [x] F5 : retraits faits (état `no_head`, textes « Pas de part des têtes » et « sans tir à la tête », note des Séries, `headCapable` renommé ; garde-rails et concepts vivants gardés, voir Journal).

Liste fermée par recherche, chaque motif à 0 résultat hors `.ai/` à la fin : `no_head`, `noHead`, `head_capable`,
`weapon_head_hits`, `HeadHits` (hors la colonne documentée et les champs `head_hits` du contrat des Séries et de
`PrecisionHead`), « sans tête », « Arme sans tir à la tête », « Tête ou corps inconnu », « Pas de part des têtes avec
cette arme ». Clés de traduction sans lecteur retirées dans chaque langue. Gate : gates communs web, `go build ./...`,
`go test ./internal/archlint/... ./internal/domain/title/...`.

Revue adversariale du diff cumulé du front (Sonnet, une ronde), avec le tableau 4.8 en contrat.

## 8. Clôture (pilote)

- [x] 8.1 Intégration des pistes dans `feat/precision-zones` (avant chaque fusion : tête du worktree = la branche ;
  gardes du front, contrat Go).
- [x] 8.2 Gates du pilote, en série, journaux lus en entier : `go test ./...` ; `-tags=integration` des paquets
  touchés ; `make go-api-lint` ; `npx vitest run` complet une fois ; `make check-types` ; imports entre features ;
  `lint:colors` ; `lint:fields`. `make gate-push` n'est pas lancé ici (seulement avant `main`).
- [x] 8.3 Témoins avant / après (section 9).
- [x] 8.4 Contrôle sur la copie (D-18) : serveur lancé sur le worktree (chemins des réglages neutralisés d'abord,
  aucun dossier réel du user touché), révision neuve rangée au démarrage ; réponses réelles contrôlées pour : un match
  à zones, une session du 13 décembre, la Synthèse sur 7 jours, l'Escouade, un match sans zone, un profil Halo 5.
  « Bon » seulement sur preuve complète ; sinon laissé au user.
- [x] 8.5 Lignes de vérification à l'écran ajoutées à l'artefact des vérifications du user (collection `verifs`,
  préfixe `zones-`), une par page et par état de 4.1 à 4.4 ; celles qui exigent le parc régénéré (Tendances, périodes
  longues) sont marquées « après la régénération de la 8.3.0 ».
- [x] 8.6 Revue finale (Fable) sur le diff cumulé contre `release/v8.3.0` ; chaque champ servi a son lecteur.
- [x] 8.7 Fusion dans `release/v8.3.0`, CI verte, branches des pistes supprimées, caches dédiés nettoyés.
- [x] 8.8 `.ai/thought_log.md` (entrée de clôture), `.ai/BACKLOG.md` (puce « Morphologie » retirée, ligne dans
  « Récemment complété »), `.ai/REGISTRE_REPORTS.md`, `.ai/project_map.md` (dossier `components/hitzones/`).
- [x] 8.9 `.ai/gestes_prod_8_3_0.md` : les zones et les têtes n'apparaissent qu'après la régénération du parc ; après
  elle, rejouer la requête « matchs à têtes connues avant, zones inconnues après » (attendu : 0 ligne, ou des films
  sans touche lue).

- [x] 8.10 Aide (ajout du user, 2026-12-13 : « Ajoute l'aide, Comparer et coach on fait pas ») : entrées « Précision par arme »
  et « Zones touchées » du glossaire, section « Métriques de performance », fr et en. Comparer et coach sur les zones :
  écartés par le user le même jour, ni codés ni notés au backlog.

## 9. Témoins avant / après

Capturés avant B1 sur la copie (D-18), comparés en 8.3 :

1. Réponses de l'API de trois périmètres (un match du 13 décembre, sa session, la Synthèse sur 7 jours) : `shots`,
   `hits`, `accuracy`, `approximate`, `detail`, `match_count` de chaque ligne identiques avant et après. Seuls `head`
   et `zones` changent.
2. Pour un match sans zone : `head.state` passe de `known` à `unknown`, rien d'autre.
3. Diff d'`openapi.yaml` limité à la liste du gate de B3 ; `generated.ts` régénéré depuis lui.
4. Fichiers des blocs gardés par le plan précédent (sa décision D-4) et leurs tests : `git diff --stat` vide.
5. Base de la copie : nombre de lignes de la vue `_latest` des 1 447 matchs sans zone inchangé (83 896).

## 10. Règles d'exécution

- Ordre : section 2. Une étape n'est close que gate passé et compte rendu relu par le pilote sur pièces.
- Statuts : `[x]` fait, `[~]` couvert ailleurs (référence), `[!]` non traité (justification écrite). Aucune case vide
  à la clôture.
- Hors périmètre (ne pas toucher) : le décodeur ; les os (`bone`) ; la fiche des tirs du rejeu ; le rejeu 2D et 3D ;
  la matrice et la comparaison victoire / défaite de Tendances ; tout ce que le plan précédent garde (sa D-4) ; la
  régénération du parc.
- Aucun commit sur `release/v8.3.0` ni `main` par un agent ; agents sans poussée ; jamais `git stash` ; `git add` par
  chemin.
- Un agent ne lance ni serveur ni décodage de film : le pilote seul le fait, selon D-18.

## 11. Blocages connus

- Données : dix matchs à zones sur le poste jusqu'à la régénération de la 8.3.0 (Q2). Les états « période longue » et
  Tendances ne se contrôlent sur données réelles qu'après elle.
- Q1 et Q3 changent des contrats : une réponse contraire après B2 ou F2 coûte la reprise indiquée en 1.3.
- Empreinte du dossier des rejeux du binaire courant : déduite (annexe, 2). Si le serveur ne voit pas les dix rejeux,
  le pilote les copie dans le dossier par défaut de la copie (étape 1 du gate de B1), ce qui suffit.

## 12. Découvertes

(Une ligne par découverte : date, constat, preuve, décision. Aucun correctif hors périmètre.)

- 2026-12-13 (F1) Valeurs de la maquette : les 40 valeurs de la rampe passent le garde-fou 4.7 sans ajustement. Dégradé de la visière (3 hex dorés) déplacé dans `lib/accessibility/zoneRamp.ts` (`ZONE_VISOR_STOPS`), pour ne pas mettre de hex dans `components/`. Décision : gardé.
- 2026-12-13 (F1) La liste de sept zones de la carte compacte passe à quatre colonnes par la classe `@max-[35rem]/page:grid-cols-4` : elle exige que la page de jonction (F3) soit dans le conteneur nommé `page` de la coquille. À vérifier en F3 (ligne Z28).
- 2026-12-13 (F1) La carte lit le palier et le thème dans `useSettingsDraftStore` (`localUiPrefs.colorPalette`, `.theme`), comme `Heatmap2DChart`. Les tests de gardes qui parcourent `src/` (`colorDistance.guard`, `fragClass.colorSource.guard`) dépassent 5 s quand la machine est chargée par les autres pistes ; verts seuls et avec `--testTimeout=60000`. Aucune correction.
- 2026-12-13 (F1) Z3 : la preuve est dans `zoneRamp.test.ts` (9,9 / 10 / 39,9 / 40 %). Z27 : `lint:colors` propre pour F1 ; ligne laissée ouverte (F2 à F4).
- 2026-12-13 (F2) Types provisoires du bloc : `components/precision/precisionZones.types.ts` (`PrecisionZonedLine` = `PrecisionLine` + `zones?`, `PrecisionZoneKey`) ; le type `PrecisionZones` vient de `hitzones/hitZones.types.ts`. F3 les remplace par les réexports de `lib/api/types.ts` et retire les deux fichiers. Sans `zones` dans la ligne, la barre lit `head.state` : `unavailable` = barre bleue, sinon gris (états `no_head` et `known` sans zones tombent en gris).
- 2026-12-13 (F2) La propriété `headCapable` du bloc est gardée (les quatre pages la passent depuis `head_capable`) : F3 la renomme `zonesCapable` avec le contrat `zones_capable`. `precisionTooltipLines` et `precisionInfoText` (lues par Séries temporelles) restent dans `precisionBlock.logic.ts` ; la ligne des têtes de l'infobulle lit toujours `head` (Séries ne sert que `head`). `precisionSeries.logic.ts` passe encore l'état `no_head` : sans effet visible (aucune ligne de tête), F5 le retire.
- 2026-12-13 (F2) Sélection : propriétés `selectedKey` (défaut `PRECISION_TOTAL_KEY` = `total`, clé de la ligne « Toutes armes ») et `onSelect(key)`. Les infobulles du libellé et de la valeur (ligne), d'un segment et de la piste (manqué) sont trois infobulles distinctes ; la barre garde le nom accessible de la ligne. Hachures et trait net lisent `var(--card)` (jeton de thème, aucune couleur en dur). Entrée « Tête ou corps inconnu » et « Corps » retirées de la légende.
- 2026-12-13 (F2) `src/lib/functionSize.guard.test.ts` échoue sur cette base : 234 fonctions de plus de 80 lignes pour un plafond de 232 ; les deux en trop sont `HitZonesCardBody` et `SpartanFigure` (F1, `components/hitzones/`), aucune du bloc Précision. Non corrigé (hors périmètre F2) : à traiter par la piste silhouette ou à la clôture.
- 2026-12-13 (F2) Conséquence de Q1 sur Séries : trois tests de `features/timeseries/precisionSeries.logic.test.ts` attendaient la ligne « Arme sans tir à la tête » et « des touches d’armes à tête » ; mis à jour au plus court (deux lignes d’infobulle, texte des têtes sans « armes à tête »).
- 2026-12-13 (B2) : `BuildTrendsZoneRows` prend un 3e paramètre `TrendsOptions` (instant, fuseau), absent du contrat
  3.4 mais nécessaire au cadre de Tendances. Ajout de `BuildTrendsZones(in, weaponID, opts)` qui assemble l'objet
  `domain.TrendsWeaponZones` (liste des armes, sélection, état, huit lignes) pour B3.3. Les noms de types ajoutés
  (`TrendsZonesWeapon`, `TrendsZoneRow`, `TrendsWeaponZones`) ne figuraient pas en 3.4 : à confirmer par B3.
- 2026-12-13 (B2) : `Input.HeadsAvailable` est renommé `ZonesAvailable` (B3.2 : « la capacité des zones »). Dans
  une case de Tendances, rien ne distingue « arme non utilisée » de « zones inconnues » : le web les sépare par
  `weapon_zones.state` et `matches` (contrat 4.5, F4).
- 2026-12-13 (B2) : hors périmètre, corrigés au plus court pour que le build et les tests compilent :
  `platform/duckdb/weapon_accuracy_bymatch_repo.go` (+ test) ne lit plus `head_hits` ; `service/weaponprecisionload/load.go`
  (champs de l'entrée) ; trois tests de service (`load_test.go`, `weapon_precision_pages_test.go`,
  `teammates_weapon_accuracy_test.go`) fabriquent des zones à la place de `HeadHits`. B3.1 lira les huit colonnes ;
  B3.5 retire la liste des armes sans tête (le chargement `WeaponsWithoutHead` reste lu mais n'alimente plus rien).
- 2026-12-13, B1 : le web lit encore la capacité de titre `weapon_head_hits` (`apps/web/src/lib/capabilities/capabilities.ts`, `FeatureUnavailable.tsx`) ; le bootstrap sert désormais `weapon_hit_zones` : le web ne verra plus la capacité avant F3.5. Non touché (hors périmètre B1).
- 2026-12-13, B1 : la phrase de B1.5 « il ne retient pas la révision » et le test « révision rangée » se contredisent ; appliqué : un rejeu de schéma ancien ne retient PAS la révision en arrière (comme `NoBreakdown`), la révision se range donc après la passe.
- 2026-12-13, B1 : les constantes de zones « dans `internal/domain` » (3.1) ne sont pas créées par B1 (le persister a des champs nommés, la correspondance avec le décodeur est dans `weaponaccuracy_zones.go`) : elles appartiennent à B2.1, qui possède `domain/weapon_precision.go`.
- 2026-12-13, B1 : `internal/platform/duckdb/weapon_accuracy_bymatch_repo.go` lit encore `head_hits` (B3.1) ; la colonne n'a plus d'écrivain, donc les passes neuves la servent `NULL`. Entre B1 et B3 le dépôt ne sert plus aucune tête pour un match écrit après B1.
- 2026-12-13, B1 : `ProjeterPrecision` et `ProjeterPrecisionParArme` prennent un `ctx` en premier paramètre (journal et compteur d'incohérence) ; compteur neuf `postsync_replay_weapon_accuracy_zones_incoherentes_total`.
- 2026-12-13 (B3) Types de B2 validés tels quels : `TrendsZonesWeapon`, `TrendsZoneRow`, `TrendsWeaponZones` (schémas OpenAPI `TrendsZonesWeapon`, `TrendsZoneRow`, `TrendsWeaponZones`). `BuildTrendsZones` est l'entrée du service ; la liste « Arme » reçoit « Toutes armes » en tête dans `weaponprecisionload.Data.TrendsZones` (comme les Séries). Le contrat 3.4 parle de `Data.TrendsZoneRows(weaponID)` : remplacé par `Data.TrendsZones(ctx, xuid, matches, weaponID, opts)`, qui sert la carte entière.
- 2026-12-13 (B3) `zones_weapon` est un champ du CORPS de `POST /pages/trends` (`TrendsQueryRequest.ZonesWeapon`, borné à 64 caractères), pas un paramètre d'URL : la route est un POST à corps brut (comme `precision_weapon` des Séries). Le corps n'est pas dans `openapi.yaml` (corps optionnel) : le miroir TypeScript `TrendsQueryRequest` de `lib/api/types.ts` gagne `zones_weapon?: string`. Le segment `zonesWeapon` de la clé de requête reste à F4.
- 2026-12-13 (B3) `weapon_zones` est absent (nil) sous un titre sans la capacité des zones (Halo 5), et en vue Escouade ; il est présent avec `state: unknown` quand le titre a la capacité mais qu'aucune case n'a de valeur. Les valeurs `omitempty` de `PrecisionZones` (hits, huit termes) sont absentes du JSON quand elles valent 0 : le web lit absent = 0.
- 2026-12-13 (B3) Témoin de gate : le diff d'`openapi.yaml` ne contient que `PrecisionZones` (neuf), `PrecisionLine` (+ `zones`, requis) et `PrecisionBlock` (`head_capable` -> `zones_capable`, requis) modifiés, `TrendsWeaponZones`, `TrendsZoneRow`, `TrendsZonesWeapon` neufs, `TrendsPageResponse` (+ `weapon_zones`, facultatif). « L'énumération de l'état de tête réduite » : aucune énumération n'existe dans le contrat (`PrecisionHead.state` est une chaîne libre) ; pas de ligne de diff. Le web n'a donc aucun type à réduire ; l'état `no_head` n'est plus servi (retrait F5 des lectures).
- 2026-12-13 (B3) Retraits Go faits : `port.WeaponHeadPolicy` (et sa méthode dans `WeaponAccuracyRepository`), `api/wire/registry_weapon_heads.go` et son test (le registre appelle `duckdb.NewWeaponAccuracyRepo(pdb)` directement), `WithWeaponsWithoutHead`, la table du titre dans `titleMappingTables`, `WeaponNameSet.WithoutHead*` et `validateWithoutHead`, `loader_weapon_heads_test.go`, la table `[weapons_without_head]` de `weapon_names.toml`, les faux des tests de service. Recherche de `WeaponsWithoutHead`, `Headless`, `weapons_without_head`, `PrecisionHeadNone`.
- 2026-12-13 (B3) Web, correctifs au plus court pour que `npx tsc -b` passe : `head_capable` -> `zones_capable` dans les quatre lectures (`MatchPrecisionCard`, `SessionPrecisionCard`, `SynthesisPrecisionCard`, `squadPrecision.logic`) ; `hitZones.types.ts` ne déclare plus `PrecisionZones` (réexport de `lib/api/types.ts`) ; `PrecisionZonedLine` = `PrecisionLine` ; `precisionSeries.logic.ts` donne `zones` au point de tooltip ; fixtures de test des dix fichiers de Précision (`zones` requis, `zones_capable`). Le repli de `precisionZoneView` pour une ligne sans `zones` (`precisionBar.logic.ts`) devient du code mort (le contrat rend `zones` obligatoire) : à retirer par F3 ou F5 avec le test qui le couvrait (le test existant a été réécrit pour l'état `unknown` / `unavailable`). La propriété `headCapable` du bloc garde son nom (F3 la renomme). Les fichiers `precisionZones.types.ts` (provisoire) restent, avec `PRECISION_ZONE_ORDER` (F3.4 retire seulement les déclarations provisoires).
- 2026-12-13 (B3) La capacité web `weapon_head_hits` (`lib/capabilities`) n'est toujours pas renommée (F3.5) : le web ne voit pas `weapon_hit_zones` du bootstrap avant F3.5. Non touché (hors périmètre B3).
- 2026-12-13 (F4) Écarts à la maquette. (1) La liste « Arme » est posée en tête du corps de la carte, à droite, et non dans le titre (`h3` de `SectionCard`) : un `select` dans un titre ajoute toutes ses options au nom accessible du titre. (2) Z28, grille défilante : la colonne des noms ne reste pas fixe, la grille est un canevas ECharts (les noms de lignes sont dessinés avec elle) ; elle défile d'un bloc à partir de 40 rem. Le test de classes porte sur le défilement seul. Décision : gardé, à voir à l'écran.
- 2026-12-13 (F4) Clic sur une ligne de « Précision par arme » : `Heatmap2DChart` gagne `onRowClick` (clic sur une étiquette de l'axe Y, option `triggerEvent`) et `axisTuning.yLabelSelected` (fond teinté `splitAreaB` et gras, `components/charts/heatmapRowLabels.ts`, extrait de `heatmap2DOption.ts` pour rester à 500 lignes). Seules les étiquettes de l'axe sont cliquables (pas les cases) ; au clavier, la liste « Arme » est le chemin. Les lignes ne sont cliquables que si la carte « Zones touchées » est affichée (Solo, titre à zones).
- 2026-12-13 (F4) Choix de l'arme = état de `TendancesTab` (`zonesWeapon`), envoyé dans le corps (`zones_weapon`, absent pour « Toutes armes » et en vue Escouade) et dans la clé (`queryKeys.trends`, 9e segment `zonesWeapon`). Changer d'arme relit toute la page (réponse unique, B3) ; la réponse précédente reste affichée pendant la relecture (même joueur, titre, vue, composition). Le parcours « 12 mois + espace + horizons » est partagé par les deux cartes dans `tendancesGridPoints.logic.ts` (3e copie évitée).
- 2026-12-13 (F4) Texte de l'aide de « Précision par arme » : « Les têtes sont comptées sur les touches des armes qui peuvent toucher la tête » devenait faux (D-7) ; remplacé par « des matchs dont le film donne les zones » (fr et en). `tip_no_head` (« Arme sans tir à la tête ») et `weaponsTipNoHead` retirés avec la raison de case vide `no_head` (F4.2) ; fixture : le Disrupteur a sa part de têtes. Le champ `head_state` du contrat n'est plus lu par Tendances.

- 2026-12-13 (F3) Le conteneur nommé `page` n'existait que dans le rejeu : l'onglet Arsenal le pose lui-même (`@container/page` sur `match-precision`), la rangée passe à deux colonnes dès 35 rem de conteneur et la liste des sept zones à quatre colonnes en dessous (classes testées, pas de mesure de largeur en jsdom).
- 2026-12-13 (F3) La capacité web `weapon_hit_zones` était déjà renommée dans le web au démarrage de F3 (les deux découvertes de B1 et B3 sont donc closes) ; F3.5 s'est réduit à la preuve par le test de parité Go.
- 2026-12-13 (F3) `response-types.guard.test.ts` ne portait aucune entrée datée pour les types provisoires (ils étaient des alias de `lib/api/types.ts` depuis B3) : rien à retirer. `precisionZones.types.ts` reste pour `PrecisionZoneKey` et `PRECISION_ZONE_ORDER` (clés, pas types d'API).
- 2026-12-13 (F3) Nom du joueur de la carte compacte : ligne `is_me` du tableau des scores, sinon l'identifiant de page (`matchPrecisionPlayerName`). Un gate du dossier complet `features/match-view` dépasse 5 minutes sous la charge des autres pistes ; vérifié par les fichiers touchés et liés (266 tests).

- 2026-12-13 (F3) `src/lib/functionSize.guard.test.ts` : 233 fonctions de plus de 80 lignes pour un plafond de 232 ; la première listée est `stores/createFilterStore.ts:273`, aucune des fichiers de F3 (la découverte de F2 sur `HitZonesCardBody` et `SpartanFigure` reste à traiter à la clôture). Non corrigé (hors périmètre). Autres gardes de `src/lib/api` et `src/lib/capabilities` : verts (16 fichiers).

- 2026-12-13 (clôture, 8.3) : l'ordre des médailles de même compte change d'un appel à l'autre (tableau des scores et résumé d'un match : mêmes médailles, ordre différent) ; antérieur au chantier, non traité.

## 13. Reprise de session

Lire ce fichier (statuts), puis `git log --oneline -10` de `feat/precision-zones` et de chaque branche de piste, puis
`ListAgents`. Reprendre au premier item non coché du chemin critique.

## 14. Journal d'exécution

(Une ligne par étape close : date, étape, commit, gate.)

- 2026-12-13 — Témoins avant (section 9) capturés par le pilote sur la copie (`data/` du worktree d intégration ; serveur bâti sur 604d4c7e1e, sans réglages, auth coupée) , rangés hors dépôt dans `C:\Users\Guillaume\Downloads\Scripts\zones-temoins-avant` : match à zones `03e99543` (Toutes armes : 211 tirs, 108 touches, tête connue 4), session courante (7 armes), Synthèse `{"period":"7d"}` (20 armes), match sans zone `521c5c38` (tête connue 20, 3 armes), hash d `openapi.yaml` `f1f3de12…`, vue `_latest` : 83 896 lignes au schéma 154 (1 447 matchs) et 373 au 156 (10 matchs).
- 2026-12-13 F1 (silhouette) : F1.1 `4dbd7fb260` (rampe), F1.2 à F1.5 dans le commit suivant de `feat/precision-zones-silhouette` ; gates : vitest hitzones + lib/accessibility (664 tests des dossiers touchés et des gardes liés, verts), `npx tsc -b`, eslint, `lint:colors`, `lint:fields`, `lint-cross-feature-imports` verts.
- 2026-12-13 F2 (barre décomposée) : `feat/precision-zones-barre`, commit `feat(zones/F2)` ; gates : vitest precision + hitzones (142 tests) et pages du bloc, `npx tsc -b`, eslint, `lint:colors`, `lint:fields`, `lint-cross-feature-imports` verts.
- 2026-12-13 — B2 (calcul pur) : commit voir `git log feat/precision-zones-calcul` ; gates : `go build ./...`, tests de
  `analysis/weaponprecision`, `domain`, services et dépôt touchés, `archlint`, golangci-lint sur les paquets touchés.
- 2026-12-13, B1 (piste données, branche `feat/precision-zones-donnees`) : items B1.1 à B1.9 faits, voir le commit de la piste. Gates : `go test` des paquets touchés, `-tags=integration` (persist, migration, sync/weaponprecision, sync/replayartifacts, cmd/levelup, platform/duckdb), `archlint`, golangci-lint ; contrôle sur la copie par le pilote (gate de B1) restant.
- 2026-12-13 — Gate de B1 sur la copie (pilote, intégration e73d0f84d5 + 3b4e757c0a) : migration appliquée au démarrage ; `backfill-weapon-accuracy` : 10 écrits, 2 040 sans artefact, 0 schéma sans zone, 0 illisible, 0 échec. Requêtes (`-readonly`) : 373 lignes à zones (10 matchs), 0 ligne dont la somme des huit zones s écarte des touches de plus de 0,05, 0 ligne où la zone tête est sous l ancienne tête (245 anciennes têtes, 2 054,7 en zone tête), parts égales à l annexe 3.1 (BR75 34,0 %, MA40 15,4 %, Needler 8,9 %, M41 et Crémateur 100 % sans zone), 0 zone sur les 83 896 lignes du schéma 154, 0 doublon dans `_latest`, révision `2026-12-13.1`. Correctif du pilote 3b4e757c0a : `head_hits` restait dans le SELECT du dépôt par match après B2 (test d intégration rouge). Écart d ordre : B3 lancé en même temps que la revue de B1 (fichiers disjoints : B3 ne touche ni `persist` ni `sync`).
- 2026-12-13 — Revue adversariale de B1 (Sonnet, une ronde) : aucun P0 ni P1, verdict fusionnable ; noms de zone vérifiés dans le décodeur v1.12.2. P2-1 (têtes non servies entre B1 et B3) : couvert, B1 ne part pas dans la release sans B3. P3-1 (une zone négative compensée passe la projection puis fait refuser la passe par le persister ; aucun cas réel, le décodeur n en émet pas) : noté, non traité.
- 2026-12-13 — B3 (dépôt, services, API, types générés) : `feat/precision-zones-api`, commit `feat(zones/B3)` ; gates : `go build ./...`, `go test` des paquets `service`, `analysis/weaponprecision`, `domain`, `games/mappings`, `api`, `port` (TestOpenAPIYAMLIsUpToDate vert après `openapi-gen`), `-tags=integration` `platform/duckdb` (WeaponAccuracy|Precision|Zone), archlint, golangci-lint, `npx tsc -b`, vitest des dossiers touchés.
- 2026-12-13 F4 (Tendances) : `feat/precision-zones-tendances`, commit `feat(zones/F4)` ; gates : vitest `features/tendances` + `components/charts` + `lib/query`, `npx tsc -b`, `lint-cross-feature-imports`, vitest `src/lib` (gardes), `lint:colors`, `lint:fields` (résultats dans le compte rendu de la piste).
- 2026-12-13 F3 (pages) : `feat/precision-zones-pages`, commit `feat(zones/F3)` ; gates : vitest des fichiers de Précision (synthèse, match, sessions, escouade, `components/precision`, `components/hitzones` : 22 fichiers, 266 tests), `npx tsc -b`, `lint-cross-feature-imports`, `lint:colors`, `lint:fields`, gardes de `src/lib` (voir compte rendu), tests Go de parité des capacités.
- 2026-12-13 F5 (retraits) : `feat/precision-zones-retraits`, commit `chore(zones/F5)` ; retraits web : état `no_head` et textes `noHeadShare` (fr, en) supprimés, note des Séries retirée (`view.note`, `precision-series-note`), `headCapable` renommé `zonesCapable` ; base nulle des Séries rendue `unavailable` (infobulle identique, aucune ligne de tête) ; test « arme sans tête » et test de carte C18 retirés (couverts par le test « base_hits = 0 ») ; fixtures `no_head` remplacées par `unavailable` dans sept fichiers (sans effet sur le rendu, `tooltip` ne rend rien pour ces deux états) ; commentaires de `precisionSeriesOption.ts`, `semantic-tokens.ts` et `precisionSeries.logic.ts` corrigés. Gardés, hors motif retiré : garde-rail `block_test.go` (clés `head_capable`, `no_head` absentes du JSON), fixture `weaponRowsNoHeads` (titre Halo 5), tests dont le titre nomme « sans tête » (titre sans tête, ADR 0039), `HeadHits` des contrats et du calcul par zone, `head_hits` des migrations et de la documentation, `load_test.go` (assertions valides, messages historiques). Gates : `npx tsc -b` vert ; vitest des dossiers touchés (components/charts, components/precision, features/session-detail, features/synthesis, features/timeseries, lib/accessibility, features/tendances) : 218 fichiers, 2211 tests verts, 14 ignorés ; `npm run lint:fields` vert ; `go build ./...` et `go test ./internal/domain/title/... ./internal/games/...` verts. Recherches rejouées : `no_head` 1 (garde-rail), `head_capable` 1 (garde-rail), reste 0 pour `headCapable`, `weapon_head_hits`, `WeaponsWithoutHead`, `PrecisionHeadNone`, « Arme sans tir à la tête », « Tête ou corps inconnu », « Pas de part des têtes avec cette arme », `noHeadShare`, `tip_no_head`. Conclusion : F5 clos ; revue adversariale du diff cumulé reste à la 8.6.
- 2026-12-13 — Correctifs de revue du front (`feat/precision-zones-revue`) : P1-1 infobulle et nom accessible d une ligne toute « sans zone » disent « Têtes : sans zone » au lieu de « 0 % » (D-13) ; P1-2 Tendances : `zonesWeaponOf` retombe sur « Toutes armes », l arme se remet à vide au changement de vue ou de type de partie et quand la réponse la recopie sans la lister (une requête de plus, pas de boucle) ; P2 Séries : base nulle avec zones = « Têtes inconnues », titre sans zones sans ligne de tête (ajuste F5 : base nulle n est plus `unavailable`) ; P3 indentation de `MatchViewTabArsenal`. Gates : voir le compte rendu.
- 2026-12-13 — Correctifs de revue vérifiés sur pièces et fusionnés en avance rapide (`8c32bd6c0a`). Aide : deux entrées du glossaire (8.10) ; vitest `features/help` rejoué avec la suite complète (8.2), le worktree d'intégration n'a pas de `node_modules`.
- 2026-12-13 — 8.1 : toutes les pistes fusionnées dans `feat/precision-zones` (tête `6539cf07ee` avant la revue finale).
- 2026-12-13 — 8.2 : `go test ./...` vert (257 paquets, avant F5 et correctifs : seul du web a changé depuis, plus `go build` vert) ; `-tags=integration` des paquets touchés vert ; golangci-lint 0 issue (relancé avec un délai de 40 min, le premier passage avait dépassé 15 min sous la charge de vitest) ; vitest complet 1 703 fichiers, 18 558 tests verts ; `tsc -b`, `lint:colors`, `lint:fields`, imports entre features verts.
- 2026-12-13 — 8.3 : témoins comparés (`Downloads/Scripts/zones-temoins-apres`). Hors bloc précision, réponses identiques (ordre des médailles et 9e décimale mis à part). Dans le bloc, seuls `head`, `zones` et le renommage `head_capable` -> `zones_capable` changent ; match à zones : têtes 4 -> 26 sur 107 touches ; match sans zone : `head` known -> unknown. `openapi.yaml` : diff limité aux schémas des zones. Blocs D-4 du plan précédent intacts. Base : 83 896 lignes au schéma 154 sans zone, 373 au schéma 156 toutes à zones.
- 2026-12-13 — 8.4 : serveur sur la copie (aucun réglage ni jeton copié) ; révision `2026-12-13.1` rangée au démarrage, `illisibles` 0. Match à zones, session du 10/11 (les 10 matchs à zones de la copie sont du 10/11, pas du 13/12), Synthèse 7 jours (périmètre mêlé : parts sur les seuls matchs à zones), Escouade avec Madina97294 (deux joueurs à zones, sommes justes), match sans zone (unknown), Halo 5 (unavailable) : bons. Tendances solo : grille « zones inconnues », attendu car les 10 matchs à zones sont joués en groupe (vue solo = matchs sans amis) ; à vérifier après la régénération.
- 2026-12-13 — 8.5 : cinq lignes `zones-*` ajoutées à l'artefact des vérifications ; quatre lignes `prec-*` mises à jour (barre tête/corps et « arme sans tête » remplacées).
- 2026-12-13 — 8.9 : section « Zones touchées » ajoutée à `.ai/gestes_prod_8_3_0.md` (commit `6539cf07ee`).
- 2026-12-13 — Revue finale, correctifs (branche `feat/precision-zones-revue`). (1) Infobulle d'un segment : « % des tirs » = précision de la ligne x part de la zone dans les touches, la grandeur de la largeur ; formule de l'aide corrigée en fr et en, « chest » devient « torso ». (2) Rattrapage : un rejeu sous le schéma 156 dont le match n'a AUCUNE ligne est projeté sans zone (NULL, règle D-3 tenue par `ProjeterPrecision`), il garde un bilan par arme ; avec des lignes déjà en place il reste sauté et compté `OldSchema`, même avec `--force`. (3) D-13 : tête d'un point des Séries et case de têtes de Tendances sans valeur quand aucune zone nommée n'a de touche (`base_hits` sans `head_hits` ; case vide) ; Séries dit « Têtes : sans zone ». (4) Case vide de « Zones touchées » : « Zones inconnues : film sans zone » quand la carte de précision de la même arme a des matchs dans la case, « Arme non utilisée » sinon. (5) Champs sans lecteur retirés (`PrecisionHead.bar_share`, `TrendsWeaponRow.head_state` ; `PrecisionSeriesWeapon.head_state` gardé, il est lu) ; `openapi.yaml` et `generated.ts` régénérés. (6) Nom accessible de la barre : liste des zones touchées avec leur part. (7) Code mort retiré : `BuildTrendsZoneRows`, type web `PrecisionZoneState`. (8) Branche `unavailable` de `BuildTrendsZones` retirée (le service rend nil avant) ; test du service. (9) Carte compacte du match : l'épingle montre le détail de la zone. (10) Tendances : liste et grille gardent l'arme de la réponse affichée pendant la relecture. (11) Clic sur une ligne de « Précision par arme » : libellés d'ordonnée uniques par identifiant d'arme en cas de libellé partagé. (12) Entrées de même arme sommées : contrôle par entrée, écart d'arrondi cumulé absorbé au prorata, zones conservées. (13) Aide de Tendances sans nom de couleur. Gates : voir le compte rendu du commit.
- 2026-12-13 — 8.6 : revue finale Fable, aucun P0, 2 P1, 4 P2, 8 P3 ; tous corrigés dans le chantier (commit `5cc7cdd957`, vérifié sur pièces : rattrapage et contrôle des sommes relus, `go test` des paquets de la précision et `-tags=integration` de `sync/weaponprecision`, `sync/replayartifacts`, `persist` rejoués verts par le pilote). Consigne du user : rien au backlog pour son propre chantier.
- 2026-12-13 — 8.8 : `thought_log` (entrée de clôture), `BACKLOG` (puce « Morphologie » retirée, ligne dans « Récemment complété »), `REGISTRE_REPORTS` (contrôles sur le parc régénéré) ; `project_map` : `[~]` fichier gelé, ne fait plus foi (en-tête du fichier).
- 2026-12-14 — 8.7 : release poussée à `b487c3d938`, CI 49172742322 verte à la relance (premier passage rouge sur `TestSoak_V2_CycleStability`, test de durée instable, sans lien avec les zones) ; worktrees `LevelUp-wt-zones`, `-pages`, `-barre` supprimés (aucune jonction), branches locales `feat/precision-zones*` supprimées (aucune sur origin), caches `go-build-zones-*` et `golangci-zones-*` nettoyés (9 Go).
- 2026-12-14 — Régénération du parc sur le poste (accord du user du 13/12), binaire compilé depuis `b487c3d938`, sauvegarde des bases dans `D:\LevelUp\sauvegardes\avant-regen-8.3.0-zones-2026-12-13` : 1 463 rejeux construits en 2 h 34 (pic 2,47 Gio, 0 mort mémoire), 3 cartes hors catalogue, 2 films vides dans l'archive (aucun bloc de données, déjà sans rejeu avant), 161 hors registre, 2 Firefight. Passes dérivées et rattrapages, serveur arrêté, tous à code 0 : usage 1 463, socles 1 458, source des dégâts 1 462 (146 068 morts), véhicules 1 463, drapeaux 236, rasters 1 463, coup d'envoi 0 changement, précision par arme 1 457, rôles 1 462. Piège rencontré : la configuration lue par l'outil venait du dossier principal, en retard sur la release (clé `film.weapon_head_hits`) ; relancé avec la configuration de la release (`LEVELUP_RESOURCES_DIR`) et les données du dossier principal (`LEVELUP_DATA_DIR`, `LEVELUP_APP_SETTINGS`, `LEVELUP_DB_PROFILES`). Les rejeux ne dépendent pas des deux fichiers en écart.
- 2026-12-14 — Contrôles sur le parc régénéré : 1 441 matchs à zones dans la vue `_latest`, 16 sans zone (15 sans aucune touche, 1 aux touches toutes estimées) ; 83 209 lignes à zones sur 84 269, les 1 060 autres sans touche sauf 4 estimées ; « têtes connues avant, zones inconnues après » : 0 ; `backfill-weapon-accuracy --dry-run` : 0 de schéma sans zone, 587 sans artefact (matchs sans film). Tendances solo : vérification à l'écran du user (ligne `zones-tendances`). Plan clos.
