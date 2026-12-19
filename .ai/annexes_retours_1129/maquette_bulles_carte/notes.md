# Bulles et plaques de frag sur la carte : maquette figée (version 3)

Fichier : `index.html` (autonome, aucun réseau). Les trois fonds sont les images de la maquette des réglages v2. Le bandeau violet n'appartient pas à la page simulée.

## Décisions du user prises en compte

1. Bulles de réplique : direction A (plaques) validée, inchangée.
2. Frag : habillage 1 (deux plaques neutres) retenu ; les habillages 2 et 3 et le sélecteur sont retirés.
3. Pas d'anneau autour du tueur et de la victime : dans l'app, les cercles autour d'un pion disent l'étage. Le frag se marque par des **équerres fines** (quatre coins d'un pixel, couleur du camp).
4. Bulle et plaque de frag doivent se distinguer au premier coup d'oeil, avec le même langage (police, fond sombre).
5. Durée d'une bulle : au moins 1 s à l'écran ; à 4×, aucune bulle (comme les voix). Une bulle par joueur. Nom masqué faute de place en grande bataille : accepté.

## Les deux familles d'écrits

| | Bulle de réplique | Plaque de frag |
|---|---|---|
| Place | au-dessus du pion | sous le pion, sur le côté si la place manque |
| Forme | coins arrondis (rayon 6), queue vers le joueur | coins presque droits (rayon 2), aucune queue |
| Hauteur | 22 px pour une ligne, 15 px par ligne en plus | 18 px |
| Texte | phrase, 12 px / 500, plusieurs lignes possibles | nom, 11 px / 600, une ligne |
| Contenu | icône de son (ou point) + phrase | tueur : pastille de camp + arme monochrome + nom ; victime : croix fine + nom atténué |
| Lien au pion | la queue (trait de rappel si écartée) | les équerres du pion (fil fin de 1 px seulement si la plaque est écartée) |
| Pendant un frag mis en valeur | en retrait : 55 % et sous le voile | par-dessus le voile, pleine (la victime à 80 %) |

Même langage : même police, plaque à fond de carte (97 %), filet de 1 px à l'encre du thème, texte centré par la mesure réelle.

## Équerres et anneaux d'étage (vérifié dans le code)

Dans l'app, un pion à l'étage `fl` porte `fl` anneaux concentriques (`layers/floorRings.ts`, `layers/markerOutline.ts`) : noyau de 3,4 px + 0,7 px par étage, cerne de 1,7 px, premier anneau à 1,2 px du cerne, pas de 2,8 px entre anneaux, trait de 1 px à 90 % puis moins 18 % par anneau. `markerOuterEdge(fl)` donne le bord extérieur du dernier anneau (5,1 px au sol, 7,5 px à 1 étage, 11 px à 2, 14,5 px à 3). Le joueur de la page a en plus un double contour au-delà (`markerEdge` dans `replayMarkers.ts`).

Pour ne pas se confondre ni se gêner : les anneaux sont des cercles, les équerres sont des coins carrés ; les équerres se posent à 3,5 px AU-DELÀ du dernier anneau, jamais dessus. Demi-côté = max(11, bord extérieur + 3,5) ; bras de 5 px, trait de 1 px sur un filet sombre de 2,6 px à 40 %. En mêlée il se resserre jusqu'à distance / 2 − 1,5, sans descendre sous bord extérieur + 2,5. La maquette montre des pions à 1 et 2 étages portant leurs anneaux ET les équerres (frag à distance : tueur à 2 étages ; mêlée, bord, mêlée + réplique, deux frags : victimes à 1 et 2 étages).

Animation d'arrivée : celle du verrouillage actuel (`lockPose`, 340 ms : échelle puis pose) ; au mouvement réduit, la pose d'arrivée directement.

## Règle de placement

1. Chaque écrit essaie huit places autour de son pion, puis les mêmes un cran plus loin, puis deux crans. Ordre d'essai : plaque de frag dessous, côtés, diagonales basses, puis dessus ; bulle dessus d'abord ; nom dessous d'abord.
2. Ordre de pose : plaques de frag, noms de ceux qui parlent, bulles (la plus récente d'abord), autres noms.
3. Un écrit ne recouvre jamais un autre écrit, un pion (anneaux d'étage compris) ni une équerre ; tous les calculs sont faits sur ces boîtes.
4. Frag : chacun part du côté opposé à l'autre acteur ; pions superposés : tueur dessus, victime dessous.
5. Bord du cadre : une place qui dépasse est écartée au profit d'une place entière ; à défaut l'écrit est repoussé de 6 px.
6. Un nom sans place s'abrège (« Joue…eur »), puis disparaît. Une bulle sans place disparaît : la plus ancienne d'abord, puisque les plus récentes sont posées en premier.
7. Une place libre est gardée d'une image à l'autre.

## Bulles : durée, vitesse, une par joueur

- Vie : 2,6 s de film, fondus de 150 ms et 500 ms de film (inchangés).
- Plancher : jamais moins de 1 s à l'écran (vie = max(2,6 s, 1 s × vitesse)). De 0,5× à 2× il ne joue pas (5,2 s, 2,6 s, 1,3 s à l'écran) ; il protège toute vitesse intermédiaire.
- Au-delà de 2× (4×) : aucune bulle sur la carte, comme les voix (`soundPlaysAtSpeed`, `SOUND_MAX_SPEED = 2`, `sound/replaySoundCursor.ts`). Les répliques restent listées dans le fil. Un texte d'état sous la carte le dit en une phrase.
- Jamais deux bulles pour un joueur : la nouvelle remplace l'ancienne (déjà le cas dans `liveChatter`).
- Quand des bulles se croisent faute de place, les plus anciennes s'effacent d'abord.

## Ce que la maquette a mesuré

Avant, vue d'ouverture de chaque scénario (toile de 900 px, boîtes des équerres comprises) : 1 chevauchement (réplique seule), 2 (deux répliques), 0 (frag à distance), 8 (mêlée), 5 (bord), 11 (mêlée + réplique), 18 (deux frags + deux répliques), 44 (grande bataille). Après : 0 partout.

Balayage automatique avec la mesure réelle du texte : 8 scénarios × 4 zooms (0,5 à 4) × 4 rotations × 2 tailles de toile (900 et 368 px) × choix du frag (un seul, ou les deux ensemble) × 4 instants = 1 280 images « après » : 0 chevauchement, 0 écrit hors cadre. Une bulle a dû être effacée faute de place dans 4 images (deux frags + deux répliques, toile de 368 px, zoom 1). Grande bataille à 900 px : 7 noms masqués sur 24 (15 à 368 px).

## Pour le codage

### Cotes (pixels d'écran, multipliés par la densité de la toile `k` comme aujourd'hui)

| Élément | Cote |
|---|---|
| Plaque de frag | hauteur 18, rayon 2, marge 7 de chaque côté, écarts 5 ; texte 11 px / 600 ; pastille 6, arme 17 x 8 (échelle 0,85 du gabarit 20 x 9), croix 7 en trait de 1,2 ; fond de carte 97 %, filet 1 px à l'encre du thème à 34 % ; victime à 80 %, texte à 62 % |
| Distance plaque / pion | demi-côté des équerres + 4 ; diagonales : demi-côté + 2 au minimum |
| Équerres | demi-côté max(11, bord extérieur du pion + 3,5), minimum bord + 2,5 en mêlée ; bras 5 ; trait 1 ; filet sombre 2,6 à 40 % ; couleur du camp |
| Bulle | police 12 / 500, hauteur 22 + 15 par ligne en plus, marge 9, icône 12 + écart 6 dans la première ligne, rayon 6, queue base 9 et longueur 5 à 12 (jusqu'à 2 px du pion), distance au pion = bord extérieur + 7,9 ; retrait pendant un frag : 55 % |
| Nom de pion | 9 px / 600, contour 2,6 px, distance = bord extérieur + 2,9 (comme aujourd'hui) |
| Jeux | cadre 6 (noms 2) ; entre deux écrits 3 (noms 1) |
| Voile | inchangé (10 %, trous de 34 px), mais par union des trous |
| Texte | centré sur l'encre mesurée (`actualBoundingBox`), verticalement sur la hauteur des capitales |

### Paramètres

`MIN_REAL_MS = 1000` ; `LIFE = 2600`, `FADE_IN = 150`, `FADE_OUT = 500` ; vitesse max des bulles = `SOUND_MAX_SPEED` (2) ; retrait des bulles = 0,55 ; équerres : `min 11`, `over 3.5`, `minOver 2.5`, `arm 5` ; plaque : `h 18`, `radius 2`, `gap 4`.

### Fichiers réels concernés

- **Nouveau, pur et testable** (`layers/`, avec tests) : moteur de placement (positions candidates, boîtes à ne pas recouvrir, mémoire de place, crans, trait de rappel) et mesure de texte (centrage). Environ 350 lignes avec leurs tests.
- `layers/killFocusLayer.ts` : supprimer `labelShape`, `drawLabel`, les plaques pleines et en creux, `BRACKET_*` et les équerres de 3 px ; ajouter la plaque de frag, les équerres fines, le voile par union des trous (`evenodd` actuel : zone commune revoilée en mêlée).
- `layers/useReplayKillFocus.ts` : l'icône d'arme est teintée aujourd'hui à l'encre sombre pour la plaque pleine ; elle passe à l'encre claire du thème. L'icône de la maquette est un dessin de remplacement.
- `layers/chatterLayer.ts` et `model/chatterBubbles.ts` : dessin de la bulle (plaque, queue longue de 5 à 12 px, centrage, icône dans la première ligne) ; `placeBubbles` remplacé par le moteur commun ; plancher de 1 s ; plus de bulle au-delà de `SOUND_MAX_SPEED` ; retrait pendant un frag.
- `layers/replayRenderer.ts` (liste des calques) : aujourd'hui l'ordre est `killFocus.veil`, `killFocus.labels`, puis `chatter.layers` ; les bulles doivent passer AVANT le voile pour être sous lui. L'ordre est tenu par `replayCompose.ts`, à revoir avec ses tests.
- `layers/useReplayChatter.ts` : doit recevoir la vitesse de lecture et l'état « un frag est mis en valeur ».
- Les noms de pions : `layers/replayLabels.ts` (centrage par la mesure) ; trois appelants les posent aujourd'hui (`replayMarkers.ts`, `occupantTitles.ts`, `vehiclesPaint.ts`). Pour les placer avec le reste, chacun dépose une demande de nom et un passage « écrits » les pose après les pions. C'est la partie la plus chère ; possible en deux temps (plaques et bulles d'abord, les noms servant d'obstacles).
- Le bord extérieur d'un pion vient de `markerOuterEdge(fl)` (`markerOutline.ts`), augmenté du double contour du joueur de la page (`markerEdge`, `replayMarkers.ts`).
- Tests à adapter : `killFocusLayer.test.ts`, `chatterLayer.test.ts`, placement des bulles, `replayCompose.test.ts`. Aucune couleur nouvelle (jetons existants), aucun texte nouveau.

### Hors périmètre, non traité

Le voile actuel perce ses trous par `evenodd` : quand les deux acteurs sont proches, la zone commune aux deux trous est de nouveau voilée. La maquette (Après) utilise l'union ; l'Avant reproduit le défaut. À noter au backlog.

## À savoir

- « Les deux frags ensemble » (scénario « Deux frags rapprochés + deux répliques ») est un essai de contrainte : l'app met en valeur un frag à la fois. Les lignes du fil permettent de voir chaque frag seul.
- Le dessin de l'arme est un gabarit de remplacement ; l'app a ses icônes par arme.
