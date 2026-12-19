# Mesure des trois retouches de la copie du contributeur (brique des cartes)

Date : 2026-11-29. Suite de `remontees_briques.md`, section B.2. Aucun dépôt modifié, aucun fond cuit ni écrit.
Légende : (V) vérifié, mesure rejouée ce jour sur le jeu installé ou fichier:ligne relu ; (D) déduit, avec ce qui le vérifierait.
`cartes` = `halo-infinite-map-images` v1.4.0 ; `copie` = `third_party/map-images` de l'application 3D. Lecture A = sortie
publiée, lecture B = sortie de la copie. Méthode : copie jetable de la v1.4.0 avec le lecteur de fichiers v1.3.0, chaque
retouche rejouée seule derrière un interrupteur, les deux lectures comparées dans le même processus, une carte par
processus, `GOMAXPROCS=4` ; mémoire relevée 0,2 à 1,3 Go par carte (V). Unités : celles du monde du jeu (mètres des sidecars).
Cartes natives mesurées, 7 sur 20 publiées : Cliffhanger, Streets, Aquarius, Bazaar, Live Fire, Recharge, Fragmentation.
Cartes Forge : les 94 du catalogue pour les comptes (lecture des `.mvar` seuls), 6 pour la géométrie.

## 0. Constat de départ : le lecteur v1.3.0 seul (V)

- `TestEmpreinteLecteurDeModules` de la v1.4.0 : 3 empreintes conformes avec le lecteur v1.2.0 ; avec le v1.3.0,
  `academy_weapon_drills` et `fo05_desert` changent, `chasm` non, rien d'autre. Les deux nouvelles valeurs
  (`aee95b2b...`, `310c4e43...`) sont celles que la copie a figées (`copie/himap/empreinte_himodule_gamefiles_test.go:70-71`).
- Géométrie des cartes : mêmes `rtgo`, mêmes instances, mêmes grandeurs à la décimale près avec les deux lecteurs sur
  Cliffhanger, Streets et Aquarius. Aucune instance illisible ne devient lisible. La montée du lecteur ne change donc
  pas ces fonds ; il reste à mettre à jour les deux empreintes, avec la raison (compagnon lu).

## 1. Bornes de déquantification des `rtgo`

**Ce qui change (V).** A : `cartes/himap/geometry.go:214-235`, un maillage est déquantifié entre SES bornes (bloc
`Per Mesh Data`). B : `copie/himap/geometry.go:254-268` et `copie/himap/rtgo.go:146`, tous les maillages d'un `rtgo`
le sont entre la boîte unique du tag (premier `BoundingBoxBlock`, champ racine 104) ; les bornes par maillage
deviennent `BornesRendu`. `Mesh()` emploie ces bornes (A l.344, B l.389).

**Verdict : B est JUSTE, A est fausse (V, deux preuves indépendantes).**
Preuve 1, interne au tag. Quantifié entre ses propres bornes, un maillage remplirait toute la plage de 16 bits. Il ne
la remplit pas (médiane 92 % sur Cliffhanger). Décodé entre la boîte du tag, il retombe sur les bornes
`Per Mesh Data`, que B n'emploie pas pour décoder : deux champs indépendants s'accordent.

| Carte | Maillages uniques | Bornes différentes de la boîte | B retombe sur ses bornes (à 1 % de la diagonale) | A | Preuve 2 : instances | écart > 0,25 diagonale, A | B |
|---|---|---|---|---|---|---|---|
| Cliffhanger | 725 | 385 | 375 | 195 | 9 715 | 1,33 % | 0,13 % |
| Streets | 1 662 | 913 | 894 | 425 | 5 985 | 6,03 % | 0,18 % |
| Aquarius | 782 | 359 | 350 | 187 | 15 002 | 0,52 % | 0,08 % |
| Bazaar | 1 252 | 423 | 419 | 223 | 8 755 | 2,35 % | 0,11 % |
| Live Fire | 1 397 | 587 | 573 | 332 | 19 443 | 1,39 % | 0,24 % |
| Recharge | 506 | 241 | 236 | 141 | 2 539 | 1,42 % | 0,00 % |
| Fragmentation | 279 | 154 | 141 | 68 | 4 437 | 1,62 % | 0,09 % |
| Total | 6 603 | 3 062 (46 %) | 2 988 (97,6 %) | 1 571 (51,3 %) | 65 876 | | |

Écart médian de B aux bornes par maillage : 0,0002 à 0,003 unité ; écart de A : jusqu'à 21 unités. Les 74 maillages où
B ne retombe pas à 1 % ne sont pas expliqués (D : niveau de détail retenu autre que celui des bornes ; se vérifie LOD par LOD).
Preuve 2, externe au tag (trois dernières colonnes) : le témoin de `TestGlobauxBienResolus`
(`copie/himap/carte_globaux_gamefiles_test.go:30`) rejoué sur les deux lectures. Il compare l'emprise monde des sommets
décodés à la boîte déclarée par l'instance dans le `sbsp` (AABB à 0x7C), que ni A ni B ne lit pour décoder. B gagne sur
les 7 cartes. Un `rtgo` sans boîte, qui deviendrait illisible sous B : 0 cas sur 5 521 `rtgo` ouverts (V).

**Ampleur (V).** Toutes les cartes natives mesurées : A rétrécit le maillage et le décale vers un coin de sa boîte. Par module :
10 à 54 % des instances déplacées de plus de 0,01 unité, médiane 0,01 à 0,76, 99e centile 0,4 à 42. Objets Forge à modèle `rtgo`
touchés aussi, plus faiblement : Guardian 3 469 sur 5 009, Outlook 1 246 sur 5 220, Megapolis 296 sur 2 147 (médiane 0,02 à 0,07, max 1,0).

**Effet sur les fonds de LevelUp.** Dans le cadre PUBLIÉ de chaque carte, tranche de jeu, bsp retenu par la production (V).
« Bascules décor » : instances qui changent de côté au filtre `EstDecorGrossier`, donc dessinées ou non.

| Carte | Instances du cadre | Dessinées déplacées d'au moins 1 px | Médiane | 90e centile | Max | Z médian / max | Bascules décor |
|---|---|---|---|---|---|---|---|
| Cliffhanger | 5 302 | 1 702 (32,1 %) | 11,3 px | 30,7 px | 217 px | 0,89 / 12,9 | 108 |
| Fragmentation | 4 180 | 743 (17,8 %) | 14,5 px | 27,6 px | 168 px | 0,57 / 9,0 | 99 |
| Streets | 5 873 | 602 (10,3 %) | 2,3 px | 17,7 px | 136 px | 0,07 / 1,7 | 15 |
| Live Fire | 5 399 | 355 (6,6 %) | 1,9 px | 4,7 px | 34 px | 0,06 / 0,9 | 3 |
| Recharge | 2 437 | 159 (6,5 %) | 2,6 px | 30,5 px | 168 px | 0,07 / 1,4 | 3 |
| Bazaar | 8 163 | 511 (6,3 %) | 2,0 px | 7,5 px | 89 px | 0,01 / 1,0 | 1 |
| Aquarius | 14 782 | 307 (2,1 %) | 3,4 px | 12,6 px | 71 px | 0,02 / 1,0 | 8 |

- Fond « Rendu » : change sur toute carte native ; les grandes cartes extérieures bougent le plus (un tiers des
  instances de Cliffhanger, d'environ 0,5 m en médiane). Le fond actuel dessine ces éléments trop petits et décalés.
- Fond « Relief » : calculé sur le même rendu (`cmd/mapfond-build/relief_fond.go`), il change aussi, hauteurs comprises.
- Fond « Plan » et vecteur `plan` du sidecar : tirés du maillage de navigation seul, inchangés (D : lecture du code).
- Calage publié : le cadre de grille vient des ancres (`cartes/himap/cuisson.go:276`) et ne bouge pas (V). Le cadre
  publié est ensuite rogné sur la matière dessinée (`cmd/mapfond-build/cuisson.go:176`, `CadreUtile`, marge de 6 m) :
  il peut bouger de quelques pixels si un élément déplacé tient un bord (D ; non mesuré, aucune cuisson permise ; se vérifie
  par une cuisson en mémoire de Cliffhanger et de Fragmentation). S'il bouge, `-relief-seul` refuse l'ancien relief (ADR 0049).
- Statistiques du sidecar (`instancesDrawn`, `instancesScenery`) : changent par les bascules décor (V pour la cause).
- **Recommandation : PRENDRE, sans option.** Garder deux lectures laisserait vivre celle qui est fausse. Conséquence :
une recuisson du Rendu et du Relief des cartes natives et Forge à la montée de la v1.5.0 dans LevelUp. Garder
`RuntimeGeoAsset.Bounds` (sa suppression est cassante) et ajouter `BornesRendu`.

## 2. Échelle des objets Forge

**Ce qui change (V).** A : `cartes/himap/cuisson_forge.go:676-691`, `InstanceForge` pose `Scale: {1,1,1}`. B : `copie/himap/cuisson_forge.go:717-729`,
l'échelle par axe du `.mvar` (`Object.Scale`, `#8/23[0]/0`, lue par le lecteur v1.3.0) est appliquée telle quelle aux sommets.

**Verdict : INDÉCIDABLE telle quelle. L'échelle est réelle, la retouche isolée ne suffit pas (V).**
- Le champ pèse : 383 091 objets sur 462 949 (83 %) ont une échelle non unitaire, sur les 94 cartes ; écart à 1
  médian 0,97, 90e centile 8,0. Modes Forge de ces objets : statique 374 624, télescopique 8 398, dynamique 69.
- Témoin : part des triangles du maillage de navigation de la carte qui ont une surface de géométrie à moins de
  0,3 unité (surface la plus proche dans la colonne ; objets seuls, sans le canevas).

| Carte Forge | Triangles du maillage | A, sans échelle | B, avec échelle | Sens |
|---|---|---|---|---|
| Outlook | 661 | 41,9 % | 72,3 % | B meilleur |
| Urban Raid | 1 041 | 53,0 % | 62,3 % | B meilleur |
| Guardian | 1 327 | 83,6 % | 91,3 % | B meilleur |
| Corpo | 364 | 78,0 % | 77,5 % | à peu près égal |
| Dynasty | 1 819 | 93,6 % | 84,1 % | A meilleur |
| Megapolis | 219 | 77,2 % | 62,1 % | A meilleur |

  Écarter les seuls objets télescopiques ne change presque rien (Outlook 70,7 %, les autres identiques). Diminished
  est écartée : son maillage au dépôt est à 37 unités de toute géométrie sous les deux lectures.
- Explication, écrite par le contributeur : sa vraie chaîne de pose (`copie/himap/maillage_variante.go:340-448`)
  n'applique jamais l'échelle seule. Elle choisit la représentation de l'objet, recale l'origine du modèle
  (`origine_forge.go` : le pivot est souvent un coin de la boîte) et traite à part les télescopiques
  (`telescopage_forge.go:8-17` : l'échelle multiplie les dimensions de référence du type, pas le modèle). La ligne de `cuisson_forge.go`
  n'en est qu'un morceau (V pour le code ; D pour la cause des reculs de Dynasty et Megapolis : rejouer le témoin avec le recalage).

**Ampleur (V).** Toutes les cartes Forge. Par objet mis à l'échelle, déplacement maximal de ses sommets en plan :
médiane 0,4 à 1,3 unité selon la carte, 90e centile 1,5 à 4,4, 99e centile 11 à 45, maximum 58 à 356.
**Effet sur les fonds de LevelUp (D, d'après ces grandeurs).** À 0,042 à 0,044 m par pixel, 0,5 unité vaut une
douzaine de pixels, sur 83 % des objets : tous les fonds Forge changeraient en entier (Rendu et Relief), et le calage
publié bougerait, la matière s'étendant. Les réglages par carte de `map_fond_reglages.json` (comblements, rognages,
types exclus) ont été posés sur la lecture A : ils seraient à revoir carte par carte.

**Recommandation : NE PAS PRENDRE dans `InstanceForge` ; prendre derrière une option, défaut inchangé** (un champ
d'`OptionsCuissonForge` faux par défaut, ou une seconde fonction). Le contributeur garde sa lecture sans dupliquer la
pose, et la v1.5.0 ne change aucun fond Forge par cette voie. La chaîne complète (représentation, origine,
télescopage, échelle) est un chantier à part pour LevelUp, avec le témoin du maillage de navigation en porte par carte.

## 3. Références typées des définitions Forge

**Ce qui change (V).** A : `cartes/himap/cuisson_forge.go:589` et `:618`, `refsInlineDuGroupe` retient tout mot de
4 octets du `food` dont la valeur est le GlobalID d'un tag du groupe cherché. B : `copie/himap/cuisson_forge.go:625`
et `:657`, `refsTypeesDuGroupe` (`copie/himap/refs_typees.go:22-36`) exige en plus le fourCC du groupe 12 octets plus
loin. Les maillons suivants (`hlmt`, `rtgo`, `mode`) restent en balayage dans les deux.

**Verdict : B est JUSTE (V).**
- Sur les 4 235 `food` du module Forge : 4 116 résolvent le même modèle sous A et B, 115 n'en résolvent aucun, 4
  résolvent sous A seulement, aucun ne change de modèle. Les chiffres de l'en-tête de la copie sont confirmés à l'unité.
- Les 4 types (`5f379533`, `6253cfc0`, `adeee6d8`, `e42158df`) tiennent leur modèle d'un mot de valeur `0x79` (121)
  suivi de quatre octets nuls et non du fourCC `scen` : un entier de propriété, pas une référence. Les 4 116 vraies
  références portent le fourCC, puisque B les retrouve. Sous A ce mot mène au `scen` `0x79` des globaux, puis au
  `mode` `00004833` : une boîte de 114 triangles, 0,27 x 0,18 x 0,18 unité. Sous B ces types n'ont plus de modèle.

**Ampleur (V).** 82 cartes Forge sur 94 ; 2 629 objets sur 462 949 (0,57 %) ; au plus 104 par carte (Thunderhead
Heavies). Par type : 1 355, 498, 438 et 338 objets (générateurs : socles d'arme, de grenade, d'équipement).

**Effet sur les fonds de LevelUp.** Chaque objet touché cesse de dessiner une boîte d'environ 6 x 4 pixels (D :
taille mesurée, visibilité au z-buffer non mesurée). Au plus une centaine de petites taches en moins par carte.
Calage : inchangé, sauf si une de ces boîtes tient seule un bord de la matière (D, improbable : elles sont dans l'aire
de jeu). Bilan de cuisson : `ObjetsDessines` baisse et `ObjetsSansModele` monte d'autant
(V pour le code, `cartes/himap/cuisson_forge.go:495`).

**Recommandation : PRENDRE.** Correction sûre et de faible portée ; la recuisson que la retouche 1 impose l'absorbe.
Reprendre `refs_typees.go` (35 lignes) et son test.

**Limites.** Géométrie mesurée sur 7 cartes natives sur 20 et 6 cartes Forge sur 94 ; aucun fond cuit, donc ni compte de
pixels changés ni calage comparé ; l'effet sur l'image est chiffré par instance. Programmes et sorties brutes : dossier
de travail jetable de la session (`mesure_retouches/pub/himap/zz_mesure_*.go`, `mesure_retouches/out/*.txt`), hors dépôt.
