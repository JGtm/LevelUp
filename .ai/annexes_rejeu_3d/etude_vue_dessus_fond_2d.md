# Étude : garder le rendu de la vue « Dessus » du rejeu 3D comme fond du rejeu 2D

Date : 2026-12-02. Étude en lecture seule : aucun code modifié, aucune application lancée, aucun rendu produit.

Sources lues :

- LevelUp, branche `feat/rejeu-3d`, commit `db238befd2` (chemins relatifs à la racine du dépôt).
- Scène 3D du contributeur, branche `integration/levelup` du fork, commit `fa4d5b77` (chemins préfixés `scène:`,
  relatifs à la racine de ce dépôt ; `S/` abrège `web/src/features/match-replay/scene3d/`).

Chaque affirmation qui compte est marquée **vérifié** (relue dans le fichier cité) ou **déduit** (raisonnée, avec ce
qui la vérifierait).

## Ce qui est supposé

- « Fond au choix » veut dire : une quatrième entrée dans le sélecteur Plan / Rendu / Relief des trois vues 2D
  (rejeu, Tactique, Occupation du terrain), posée au même calage que les trois autres.
- Le rendu que l'utilisateur aime est la carte elle-même (matières, lumière à plat, teinte par hauteur), pas les
  marqueurs de joueurs de la scène : le rejeu 2D garde ses propres marqueurs et calques.
- Aucune mesure n'a été faite pour cette étude. Les chiffres de taille et de temps viennent de fichiers du dépôt ou
  de l'audit du 2026-11-30 (`.ai/annexes_rejeu_3d/audit_traitement_taille_memoire.md`), ou sont des calculs marqués
  « déduit ».

## 1. Ce qu'est la vue « Dessus » aujourd'hui

**Caméra.** Orthographique, à la verticale. Vérifié : `scène:S/topDownView3d.ts:77` (`OrthographicCamera`), haut de
l'écran sur l'axe -Z de la scène (`:231`). Pas de perspective, donc pas de parallaxe : un mur vertical se réduit à un
trait, un point du sol tombe toujours au même pixel.

**Cadrage.** La zone parcourue par les joueurs du match, plus 3 unités de marge (`topDownView3d.ts:40` et `:101`),
ajustée entre les barres de la page, puis zoomée et déplacée par le spectateur (`S/topDownNavLogic.ts`, `frameOf`).
Le cadrage dépend donc du match et de la taille de la fenêtre. Vérifié.

**Coupe en hauteur.** Le plan proche de la caméra est posé une hauteur de Spartan au-dessus du plus haut point
parcouru du match ; le plan lointain 0,5 unité sous le plus bas (`S/topDownLogic.ts:198-208`, `topDownView3d.ts:99-100`
et `:233-234`). Les toits au-dessus de la zone jouée disparaissent, le terrain sous la carte aussi. Vérifié. Cette
coupe est fixe pendant tout le match mais elle vient **des hauteurs parcourues de ce match**, pas de la carte.

**Ce qui est dessiné.** Vérifié, `S/topDownLogic.ts:147` (`hiddenFromTop`) et `S/topDownStage3d.ts:95-116` :

- gardé : la structure, le terrain, les objets pleins posés (calque Forge compris) ;
- retiré : le ciel, les touffes d'herbe et de feuillage, le décor grossier, tout ce qui est transparent (décalques,
  vitres, cartes de lumière), les feuillages découpés ;
- pas de brouillard, fond à la couleur de la page ou transparent ;
- par-dessus, les marqueurs des joueurs (un disque par joueur) et les étiquettes de nom.

**Éclairage.** Une lumière plate, sans soleil, sans ombre portée, sans les lampes du jeu ni les reflets : un sol
prend la lumière entière, un mur 60 %, et les niveaux se lisent par une teinte selon la hauteur (le plus bas à 60 %,
légèrement bleuté). Vérifié : `S/topDownShade3d.ts:32-36` et `:116`, `topDownStage3d.ts:161`. L'image de la carte ne
dépend d'aucun joueur et ne change pas pendant la lecture. Comme la lumière n'a pas de direction, l'image peut tourner
par quarts de tour sans s'inverser à l'œil (contrairement au Relief, ADR 0049 D-14). Déduit de la formule
(`topDownShade3d.ts`, bloc `TOP_SHADE_APPLY` : seul l'angle avec la verticale compte).

**Couleurs finales.** La vue passe par la chaîne de couleur de la 3D (courbe de tons, étalonnage, lissage des bords),
sans l'éblouissement ni l'occlusion ambiante (`topDownView3d.ts:45`). Vérifié.

**Peut-on la caler exactement sur le repère de la 2D ? Oui, par construction.**

- Les deux vues lisent les mêmes positions du document de rejeu. La scène convertit `(x, y, z)` du document en
  `(x, z, -y)` (`scène:S/tracks3d.ts:33`), sans autre décalage horizontal. Vu de dessus, droite de l'écran = X du
  monde, haut de l'écran = Y du monde. C'est la convention du sidecar : `xMonde = originX + (px + 0,5) × échelle`,
  `yMonde = originY - (py + 0,5) × échelle` (`apps/web/src/features/match-replay/layers/mapBackground.ts:10-11`).
  Aucun miroir, aucune rotation. Vérifié pour les deux conventions ; **déduit** pour l'égalité des repères entre la
  carte 3D et le fond 2D (les joueurs marchent sur les deux avec les mêmes coordonnées). Ce qui le vérifierait :
  l'essai du § 5, en superposant l'image produite et l'image Plan de la même carte.
- Les unités sont les mêmes : l'unité du jeu, environ 3 m. Le champ `metersPerPixel` du sidecar est en unités du jeu
  (ADR 0049, vocabulaire) ; la scène compte 3,048 m par unité (`tracks3d.ts:26`). Vérifié.
- Une caméra orthographique dont le rectangle est exactement l'emprise du calage (`originX`, `originY`, largeur et
  hauteur en pixels × échelle) rend une image qui se superpose pixel pour pixel au fond publié. La documentation du
  contributeur le dit : « les bornes de la caméra sont connues, donc la position monde vers pixel est exacte, sans
  calage par carte » (`scène:docs/UI-DESIGN.md:281`). Vérifié pour la citation ; déduit pour le résultat.

**Trois écarts à combler pour en faire un fond.**

1. Le cadre : imposer le rectangle du calage publié au lieu de la zone parcourue. La scène sait déjà rendre « la
   carte seule, vue de dessus, dans un cadre donné, sans joueur, fond transparent » : c'est l'image mise en cache de
   sa mini-carte (`scène:S/topDownImage3d.ts:34` et `:44`, appelée par `S/topDownMinimap3d.ts:171-179`). Mais ce cadre
   est un carré centré sur la zone parcourue (`topDownImage3d.ts:14`), à 12,8 pixels par unité et 2 048 pixels au plus
   (`S/minimapLogic.ts:23-26`). Les fonds publiés vont de 13,6 à 37 pixels par unité (échelle de 0,027 à 0,074 unité par
   pixel, mesurée sur les 114 sidecars publiés) et jusqu'à 2 634 × 2 464 pixels. Il faut donc un cadre rectangulaire à
   la taille du calage. Vérifié.
2. La coupe : la prendre de la carte et non du match. Les données du relief de chaque carte portent déjà les bornes
   des sols praticables (`floors.min`, `floors.max`, lu dans `ctf_aquarius.relief.json.gz` : 0,4 et 4,72) ; 114 fonds
   sur 114 ont un relief (ADR 0049, état courant). Vérifié pour la présence des bornes ; déduit pour leur bonne tenue
   comme coupe (à juger à l'écran sur une carte à étages).
3. La sortie : il n'existe aucune fonction de la façade qui rende une image de cette vue. La façade expose le montage
   de la scène et le rendu image par image pour la vidéo (`scène:web/src/embed/mountScene.tsx:110-117`), et ce rendu
   vidéo force la vue en perspective (`scène:S/replayExportScene3d.ts:189-192`). Vérifié. Il faut ajouter une fonction
   à la façade du fork.

Limite à connaître : un toit situé sous le plus haut sol praticable cache ce qu'il couvre. C'est déjà vrai de la vue
« Dessus » actuelle et du fond Plan (ADR 0049, conséquences). La coupe par étage des vues 2D s'applique aux fonds par
un masque d'opacité (ADR 0049 D-3) ; elle s'appliquerait à ce fond comme au Rendu. Déduit ; à voir à l'essai.

## 2. Les façons d'obtenir un fond 2D tiré de la scène

Point commun à toutes : le rendu est fait par la scène, donc dans un navigateur avec carte graphique (la fenêtre de
l'application de bureau), sur une carte déjà construite depuis les fichiers du jeu. L'outil de cuisson des fonds
(`mapfond-build`) est un programme Go sans carte graphique : il ne peut pas produire cette image. Vérifié : ADR 0051
(contexte et D-4), `scène:S/topDownImage3d.ts` (rendu WebGL).

### (b) Image produite sur le poste, à l'ouverture d'une carte en 3D — recommandée

Quand la scène finit de charger une carte et qu'aucune image fraîche n'existe pour ce fond, la page demande à la scène
une image au calage publié, puis la remet au serveur du bureau, qui la range et la sert comme quatrième variante.

- **Travail.** Côté fork : une fonction de façade (par exemple « image de dessus pour ce cadre et ces deux hauteurs »),
  bâtie sur ce qui existe : la mise en scène « carte seule » (`topDownStage3d.ts:95`), la caméra verticale
  (`topDownImage3d.ts:34`, à rendre rectangulaire), la conversion en couleurs d'écran déjà écrite pour la mini-carte
  (`topDownMinimap3d.ts:64-75`), une relecture des pixels. Ordre de grandeur : une centaine de lignes et leurs tests.
  Côté LevelUp : une route d'écriture et une variante de lecture sur le serveur du bureau, la quatrième entrée du
  sélecteur, la règle de fraîcheur. Déduit.
- **Temps.** Un rendu de la carte seule (la scène le fait déjà pour sa mini-carte et le décrit comme « un dessin de
  la carte entière », `minimapLogic.ts:8-10`), plus la relecture et la compression : de l'ordre de la seconde, une fois
  par carte. Déduit ; l'essai le mesure.
- **Mémoire.** Passagère, sur la carte graphique : au plus 52 Mo pour le plus grand fond rendu à sa taille
  (2 634 × 2 464 pixels × 8 octets), 208 Mo si l'on rend au double pour lisser les bords ; un rendu par tuiles évite ce
  pic. Calculé, donc déduit.
- **Disque.** Une image par carte ouverte en 3D, à comparer aux 505 Mo d'une carte native en qualité Standard (audit
  du 2026-11-30). Le poids exact d'une image texturée n'est pas connu : les Rendus actuels, en aplats, pèsent 236 Ko en
  moyenne (26,9 Mo pour 114, mesuré) ; une image texturée pèsera plus. L'essai le mesure.
- **Justesse du calage.** Exacte par construction (§ 1), à confirmer sur une carte.
- **Entretien.** Faible : l'image se refait seule quand elle est périmée (§ 3). Dépend d'une fonction de plus dans la
  façade du fork, à faire suivre comme le reste de la façade.
- **Dépendances.** Bureau seul, jeu installé, carte construite, et la carte doit avoir été ouverte une fois en 3D : la
  file de préparation en Go construit les fichiers mais ne peut pas rendre l'image. Une carte jamais ouverte en 3D n'a
  pas ce fond ; le sélecteur ne le propose alors pas, comme pour une carte sans plan.
- **Cartes Forge.** La carte y est le canevas plus le calque d'objets du match (`mountScene.tsx:151`, `useVariantSource`).
  L'image est donc celle du premier match ouvert sur cette carte. Si deux matchs d'un même fond ont des calques
  différents (objets propres à un mode, `scène:internal/mapexport/filtres_mode.go`), l'image garde ceux du premier.
  Déduit ; à regarder sur une carte Forge jouée dans deux modes.

### (a) Image cuite une fois par carte et rangée avec les fonds publiés

C'est la piste (b) suivie d'une publication : les images produites sur le poste sont copiées dans le dossier des fonds
versionné, nommées dans le sidecar par `internal/mapfondsidecar` (un champ de plus, comme `reliefImage`), converties
par `mapfond-webp`, et servies partout, site hébergé compris.

- **Coût en plus de (b).** Construire en 3D puis ouvrir chacune des 114 cartes : environ 216 s et 505 Mo par carte
  native en Standard (audit du 2026-11-30) ; les 92 fonds Forge partagent leurs canevas et ne coûtent chacun qu'un
  calque (environ trente secondes, ADR 0051, amendement du 2026-12-02). Plusieurs heures de poste au total. Déduit.
- **Poids au dépôt.** Inconnu avant l'essai ; à rapprocher des 26,9 Mo des Rendus et des 51 Mo du relief.
- **Entretien.** Une recuisson complète d'un fond peut changer ses dimensions (Recharge, ADR 0049 D-5) : l'image
  « Dessus » serait alors périmée et `mapfond-build` ne peut pas la refaire. Il devrait la retirer, et l'utilisateur la
  reproduire depuis le bureau.
- **Question de droits, à trancher par l'utilisateur.** Les fonds publiés aujourd'hui sont des silhouettes en aplats
  tirées de la géométrie. Une image « Dessus » montre les textures du jeu. L'ADR 0051 D-8 écrit : « aucun élément du
  jeu n'est distribué : tout ce que la scène sert est construit sur la machine du joueur ». Publier ces images dans un
  dépôt public contredit cette phrase à la lettre. Vérifié pour le texte ; la décision n'appartient pas à cette étude.

### (c) La scène montée sous la toile 2D, en vue orthographique synchronisée

Non recommandée.

- La façade ne permet pas d'imposer un cadre à la vue « Dessus » ni d'en retirer les marqueurs : le cadrage, le zoom et
  les gestes sont internes (`topDownView3d.ts:106-110`). Il faudrait ouvrir tout cela, et le synchroniser avec le zoom,
  le déplacement et les quarts de tour de la toile 2D. Vérifié pour l'absence ; déduit pour le coût.
- Le rejeu 2D exigerait alors la carte chargée sur la carte graphique (plusieurs centaines de Mo) pour afficher un fond
  qui ne bouge pas. Une seule scène par page (`mountScene.tsx:208`).
- Ne sert ni la Tactique ni « Occupation du terrain », qui n'ont pas de match 3D ouvert.
- Aucun gain de justesse sur (b) : c'est la même image, recalculée à chaque trame.

### (d) Autres pistes vues dans le code

- **L'image en cache de la mini-carte de la scène** : c'est déjà « la carte seule vue de dessus ». Elle sert de base à
  (b) ; telle quelle, elle n'est ni au bon cadre ni à la bonne finesse (§ 1, écart 1).
- **Un rendu texturé écrit en Go** dans la chaîne des fonds, sans carte graphique : il faudrait réécrire les matières
  de la scène (couches, émissifs, teintes Forge). L'ADR 0051 pose que la version du contributeur fait foi et que
  LevelUp ne la réécrit pas ; et le résultat ne serait pas le rendu que l'utilisateur aime. Écartée.
- **Un outil hors application qui pilote un navigateur** pour rendre toutes les cartes : une dépendance neuve et une
  carte graphique en mode sans écran. À ne considérer que si (a) est retenue pour les 114 cartes.

## 3. Où le fond vit, et la règle du fond périmé

**Bureau d'abord.** Avec (b), l'image est un fichier dérivé du jeu, produit sur le poste. Elle se range hors du dépôt,
à côté des autres fichiers 3D ou sous la racine de données résolue par `PathResolver`, et n'est servie que par le
serveur du bureau. Le site hébergé ne la voit pas : son sélecteur garde trois fonds. Le client ne doit pas se brancher
sur le profil de déploiement : il propose le fond quand le serveur dit qu'il existe pour cette carte (même logique que
`planImage` absent, `apps/web/src/lib/replay/mapBackgroundVariant.ts:82-89`).

**Partage avec le site : seulement par (a)**, donc après la décision sur les droits et la mesure du poids.

**Règle « un fond périmé est un fond absent » (ADR 0049 D-15).** Elle se reprend telle quelle :

- L'image est enregistrée avec une copie du calage auquel elle a été rendue (origine, échelle, dimensions), comme le
  font les données du relief (`apps/go-api/internal/service/replay_map_background_relief.go:45-57`).
- À la lecture, le service compare cette copie au sidecar. Différente, illisible ou absente : réponse « absent »,
  journalisée ; le client pose le Plan. L'ouverture suivante de la carte en 3D refait l'image.
- Deuxième cause de péremption, propre à ce fond : la carte 3D reconstruite dans un format plus récent. Noter le
  format de construction avec l'image et la refaire quand il change (le dossier 3D porte déjà un tampon de format,
  ADR 0051, amendement du 2026-11-30).
- Piège de nommage : dans le dossier des fonds publiés, tout fichier `.json` est pris pour un sidecar par l'index du
  décodeur (ADR 0049 D-6). La copie du calage ne doit donc pas y être un `.json` ; rangée hors de ce dossier, la
  question ne se pose pas.
- Le client refuse une image dont les dimensions ne sont pas celles du calage, comme pour le relief.

## 4. Retirer la vue « Dessus » de la 3D allégerait-il quelque chose ?

Presque rien, et la piste recommandée a besoin de son code.

| Poste | Effet d'un retrait | Statut |
|---|---|---|
| Construction d'une carte (temps, disque) | Aucun. La construction en Go ne produit rien pour cette vue : les seules mentions de « vu du dessus » y sont des commentaires sur le Rendu 2D (`scène:internal/mapexport/maillage_monde.go:5-24`, `maillage_variante.go:13-36`). Les familles de surfaces que la vue lit servent aussi au regroupement des dessins et aux corps (`S/layerBatch3d.ts:198`, `S/ragdollPatch3d.ts:422`). | vérifié |
| Taille du paquet web | Au plus 3 % : 74 Ko de source (vue, mini-carte, marqueurs, sans commentaires) pour un paquet de 2 281 Ko. | déduit d'un comptage ; un build sans ces fichiers le mesurerait |
| Mémoire au chargement | Négligeable : une caméra, quelques maillages de marqueurs. L'image en cache de la mini-carte (jusqu'à 34 Mo sur la carte graphique) n'est créée que si la mini-carte de la scène est allumée ; LevelUp l'éteint (`apps/web/src/features/match-replay/scene3d/useReplay3dLayer.ts:141`). | vérifié pour l'extinction, déduit pour le poids |
| Coût par image en vue 3D | Un test d'interrupteur par pixel de carte dans le calcul de lumière (`topDownShade3d.ts:56`), rien d'autre. | déduit ; un profil avant et après le mesurerait |
| Premier passage en vue « Dessus » | Un parcours de la carte pour trier les surfaces (`topDownStage3d.ts:124`), une fois. | vérifié |

Ce qui peut être retiré sans rien perdre, plus tard : le **bouton** « Dessus » de la barre de la 3D dans LevelUp
(`apps/web/src/features/match-replay/scene3d/Replay3dToolbar.tsx:57-67`). C'est un changement de LevelUp seul. Le gain
est une interface plus simple, pas de la vitesse : le rejeu 2D, avec ce fond, rendrait le même service avec tous ses
calques, et la mini-carte de la vue 3D, qui est déjà la toile 2D de LevelUp (décision D-34 du plan), montrerait la même
carte texturée.

## 5. Recommandation

Retenir la piste (b) : une image de la carte seule, rendue par la scène au calage publié, produite sur le poste à
l'ouverture en 3D, servie par le serveur du bureau comme quatrième fond, périmée selon la règle du relief. Garder (a)
en option ultérieure, après décision sur les droits. Écarter (c). Ne pas retirer le code de la vue « Dessus » : il
produit l'image ; seul son bouton pourra partir.

**Plus petite étape suivante : un essai sur une carte.**

- Quoi : ajouter la fonction d'image à la façade, sur une branche d'essai du fork, et un déclencheur réservé au mode
  développement dans LevelUp qui enregistre l'image en fichier. Rien n'est servi ni rangé avec les fonds à ce stade.
- Carte : Aquarius (native, fond de 2 169 × 1 582 pixels, échelle 0,027), puis une carte Forge à étages.
- Jugement, en trois points : (1) calage, en superposant l'image produite et l'image Plan de la même carte, de mêmes
  dimensions : les murs doivent coïncider ; (2) rendu, à l'œil, à la taille du fond et au zoom maximal de la 2D (la
  finesse des textures en qualité Standard n'est pas connue à cette échelle) ; (3) poids du fichier et temps de
  production.
- Ce qu'il faut pour le lancer : l'accord de l'utilisateur, le bureau en mode développement avec le jeu installé, une
  carte déjà construite en 3D, un paquet web de la scène refait depuis la branche d'essai.
- Coût : une demi-journée à une journée d'agent, sans recuisson ni reconstruction de carte. Déduit.

**Décisions à prendre après l'essai** : nom du fond dans le sélecteur ; coupe prise des bornes du relief ou réglée par
carte ; publication au dépôt (piste a) ou bureau seul ; retrait du bouton « Dessus » de la 3D.

## Résumé

1. Recommandation : produire sur le poste, à l'ouverture d'une carte en 3D, une image de la carte seule au calage
   publié, et l'offrir comme quatrième fond du rejeu 2D sur le bureau.
2. La vue « Dessus » est orthographique et à lumière plate : elle se cale exactement sur le fond 2D, sans réglage par
   carte (déduit, à confirmer par superposition avec le Plan).
3. Manque aujourd'hui : une fonction de la façade qui rende cette image dans un cadre imposé ; les briques existent
   dans le code de la mini-carte de la scène.
4. Coût : une centaine de lignes côté fork, une variante de fond côté LevelUp ; une seconde environ et un fichier par
   carte ; un essai d'une demi-journée à une journée d'abord.
5. Retirer la vue « Dessus » de la 3D ne gagne rien en génération, au plus 3 % du paquet web et presque rien en
   mémoire ; son code sert à produire l'image. Seul le bouton peut partir.
6. Risque : droits, si l'on publie des images texturées du jeu dans le dépôt public (contraire à la lettre de
   l'ADR 0051 D-8) ; bureau seul en attendant.
7. Risque : la coupe en hauteur vient aujourd'hui du match ; la prendre du relief de la carte reste à juger à l'écran.
8. Risque : sur une carte Forge, l'image porte les objets du premier match ouvert.
9. Risque : finesse des textures en qualité Standard à l'échelle des fonds, et poids des images, inconnus avant l'essai.
10. Limite : une carte jamais ouverte en 3D n'a pas ce fond ; le site hébergé non plus.
