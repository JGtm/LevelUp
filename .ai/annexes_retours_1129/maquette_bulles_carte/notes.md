# Bulles et étiquettes sur la carte : notes de la maquette

Fichier : `index.html` (autonome, aucun réseau). Les trois fonds (Plan, Rendu, Relief) sont les images de la maquette des réglages v2. Le bandeau violet n'appartient pas à la page simulée.

Deux directions, la recommandée d'abord :
- **A, Plaques** : les écrits qui racontent un événement (réplique, tueur, victime) sont posés sur une plaque pleine, à coins arrondis, sans dégradé. Les noms des pions restent du texte sur contour sombre.
- **B, Annotations** : aucune plaque. Texte blanc sur contour sombre, filet de couleur d'équipe sous le texte, trait de rappel toujours tracé. Le tueur est souligné, la victime est écrite à la couleur de son camp avec une croix. Plus léger, mais moins lisible sur le fond Rendu.

## Règle de placement

1. Chaque écrit essaie huit places autour de son pion : dessous, dessus, droite, gauche, puis les quatre diagonales. L'ordre change selon l'écrit : une réplique préfère le dessus, un nom le dessous.
2. Ordre de pose : étiquettes du frag, noms de ceux qui parlent, bulles, autres noms. Un écrit ne se pose jamais sur un autre écrit, un pion ou une équerre.
3. Frag : chacun part du côté opposé à l'autre acteur. En mêlée, tueur et victime partent chacun de leur côté. Pions superposés : tueur au-dessus, victime en dessous.
4. Toutes les places proches prises : mêmes huit positions un cran plus loin, puis deux crans. Un écrit écarté de son pion reçoit un trait de rappel.
5. Bord du cadre : une place qui dépasse est écartée au profit d'une place entière ; à défaut l'écrit est repoussé de 6 px et le trait de rappel fait le lien.
6. Un nom sans place est abrégé (quatre lettres, ellipse, trois lettres : « Joue…eur »), puis masqué. Il revient avec le zoom.
7. Une place libre est gardée d'une image à l'autre : rien ne saute pendant la lecture.

## Cotes (pixels d'écran, multipliés par la densité de la toile comme aujourd'hui)

| Élément | Cote |
|---|---|
| Police | celle de la toile (système) ; nom 9 px / 600 (avant 8,5) ; bulle 12 px / 500 ; frag 12 px / 700 (avant 13 px / 900) |
| Centrage | horizontal sur l'encre mesurée (`actualBoundingBox`), vertical sur la hauteur des capitales ; jamais `textBaseline` haut ni milieu |
| Plaque | rayon 6 partout (avant 5, et un coin coupé sur les étiquettes de frag) ; une ligne = 22 px ; bulle = 15 px par ligne + 7 |
| Marges | 9 px de chaque côté ; icône ou pastille 12 px + 6 px d'écart, posée dans la première ligne et centrée avec elle |
| Fond de bulle | couleur de carte à 97 %, filet 1 px à l'encre du thème à 34 % ; identité d'équipe par l'icône ou le point |
| Queue de bulle | base 9 px, longueur 5 à 12 px (jusqu'à 2 px du pion), pointe arrondie, jamais dans un coin ; au-delà, trait de rappel 1,4 px et point sur le pion |
| Distances au pion | nom 8 px ; bulle 13 px ; frag = demi-côté d'équerre + 5 (27 px comme aujourd'hui) |
| Jeux | cadre 6 px (noms 2) ; entre deux écrits 3 px (noms 1) |
| Équerres | 22 px de demi-côté comme aujourd'hui ; en mêlée : distance entre les deux acteurs / 2 − 2, bornée de 11 à 22 px |

## Ce qui change par rapport au dessin actuel

- Texte centré (mesure réelle) dans les bulles et les étiquettes ; fin du texte calé en haut et du blanc à droite de l'étiquette découpée.
- Une seule famille de plaques ; le coin coupé disparaît ; l'étiquette du tueur reste pleine, celle de la victime en creux avec croix.
- Un seul moteur de placement pour noms, bulles et frag (aujourd'hui trois dessins qui ne se voient pas : les deux étiquettes d'un frag sont posées à 27 px sous le pion sans aucun évitement).
- La queue de bulle est un vrai triangle fondu dans la plaque, au lieu d'un trait de 1 px.
- Les lignes d'une bulle sont équilibrées (pas une longue ligne puis un mot).
- Équerres réduites en mêlée.
- **Découverte hors périmètre, non traitée dans le code** : le voile du frag perce ses deux trous par la règle `evenodd` ; quand les deux acteurs sont proches, la zone commune aux deux trous est de nouveau voilée. La maquette (Après) utilise l'union des trous ; l'Avant reproduit le défaut. À noter au backlog.

## Ce que la maquette a mesuré

Avant, à la vue d'ouverture de chaque scénario (toile de 900 px) : chevauchements de 1 (réplique seule), 2 (deux répliques), 0 (frag à distance), 4 (mêlée), 2 (bord), 8 (mêlée + réplique), 33 (grande bataille). Après, A et B : 0 partout. Balayage automatique de la logique, avec la mesure réelle du texte : 7 scénarios × 4 zooms (0,5 à 4) × 4 rotations × 2 tailles de toile (900 et 368 px) × 4 instants = 896 images par direction (1 792 pour A et B), 0 chevauchement, 0 écrit hors cadre. Le prix : à 900 px, la grande bataille masque 7 noms sur 24 (A comme B) ; à 368 px, 12.

## Fichiers réels concernés et coût (déduit, non chiffré en lignes)

- Nouveau, pur et testable : moteur de placement (positions candidates, collisions, trait de rappel, mémoire de place) et mesure de texte (centrage). Environ 300 lignes avec leurs tests.
- `layers/chatterLayer.ts` : dessin de la bulle refait (plaque, queue, centrage) ; `placeBubbles` de `model/chatterBubbles.ts` est remplacé par le moteur commun.
- `layers/killFocusLayer.ts` : `drawLabel` et `labelShape` refaits (plus de coin coupé), équerres adaptatives, voile par union.
- Les noms : `layers/replayLabels.ts` centre par la mesure ; mais ils sont posés aujourd'hui par trois appelants (`replayMarkers.ts`, `occupantTitles.ts`, `vehiclesPaint.ts`). Pour les placer avec le reste, chaque appelant dépose une demande de nom et un passage « écrits » les pose après les pions (`replayCompose.ts`, `replayRenderer.ts`). C'est la partie la plus chère.
- Possible en deux temps : d'abord frag et bulles (les noms servent d'obstacles, sans bouger), puis les noms.
- Tests existants à adapter : `chatterLayer.test.ts`, `killFocusLayer.test.ts`, `chatterBubbles` (placement), gardes de couleur (aucune couleur nouvelle : tokens existants).

## À trancher

1. **A ou B ?** A est recommandée (lisible sur les trois fonds, cohérente avec les aplats des fiches de joueur) ; B laisse plus voir la carte.
2. **Noms masqués faute de place** : dans une grande bataille, accepter qu'un nom disparaisse plutôt que de se superposer ? Sinon il faut renoncer à « aucun chevauchement » pour les noms.
3. **Bulle à vitesse rapide** : à 4× elle ne reste que 0,65 s. La case du bandeau montre la proposition (au moins 1,4 s à l'écran, durée réelle). À retenir, ou on garde la durée du film ?
