# Audit : temps de traitement, taille sur disque et mémoire d'une carte du rejeu 3D

Date : 2026-11-30. Lecture seule : aucun code modifié, aucun build, aucun encodage de texture lancé.
Code lu : dépôt `infinite-theater-3d` du contributeur, branche d'intégration (HEAD `51c26f17`),
briques `halo-infinite-map-images` v1.5.0 et `halo-infinite-files-reader` v1.3.0. Chemins relatifs au
dépôt du contributeur, sauf mention.
Suite de `audit_optimisations.md` et de `generation_et_file.md` : ce qu'ils ont tranché n'est pas repris.

Unité : 1 Mo = 1 000 000 octets partout ici. Le fichier Standard de Streets pèse 505 Mo (les « 482 Mo »
de la mesure sont la même taille comptée en Mio), le fichier High 1 084 Mo (« 1 034 Mo »).

## En bref

- La moitié du temps d'un build part dans l'écriture du fichier intermédiaire, sur un seul cœur.
  C'est la première chose à corriger.
- Le pic de mémoire ne vient pas de la compression des textures. Il vient de ce que toutes les
  textures décodées et tout le fichier intermédiaire restent en mémoire en même temps.
- Un dépôt de textures commun aux cartes natives rapporte peu en disque (au moins 10 % d'un fichier
  Standard). Son vrai intérêt : il permet de faire de High un complément de Standard.
- « High seul » ne se justifie pas : 2,1 fois le disque, 2,45 fois le temps, 2,1 fois la mémoire
  de Standard.

## 1. Où part le temps (vérifié, journaux de la mesure de Streets)

| Étape | Standard | Part | High | Part |
|---|---|---|---|---|
| Lecture du jeu, textures décodées comprises | 19 s | 9 % | 24 s | 5 % |
| Écriture du fichier intermédiaire (un cœur) | 114 s | 53 % | 262 s | 49 % |
| Compression des textures (8 fils) | 79 s | 36 % | 237 s | 45 % |
| Compression de la géométrie | 3 s | 1 % | 6 s | 1 % |
| Total | 216 s | | 530 s | |

- Vérifié. L'écriture se déduit des horodatages : de « build step writing » à « textures compressed »,
  moins la durée de la passe textures (193,1 − 78,8 s ; 499,3 − 236,8 s).
- Vérifié. La lecture du jeu décode déjà les 1 632 textures de couches (ligne « world mesh collected »).
  Décoder depuis le jeu coûte donc au plus 7 s en Standard et 15 s en High. Ce n'est pas le problème.
- Vérifié. Pendant l'écriture, chaque image est encodée en PNG ou en JPEG 85, l'une après l'autre,
  dans `internal/mapexport/glb_couches.go:275-326`. La passe suivante les redécode puis les encode
  en KTX2 (`internal/texcompress/texcompress.go:645-658`).
- Déduit. Entre Standard et High, l'écriture prend 148 s de plus pour 2,5 Go de pixels bruts de plus,
  soit environ 59 s par Go. La part qui dépend des pixels vaut donc environ 57 s en Standard et 205 s
  en High. Le reste, environ 57 s, ne dépend pas des pixels (géométrie, document, disque).
  Deux points seulement : à vérifier par un profil CPU de `build-mesh`, ou une ligne de journal par
  sous-étape de l'écriture.
- Vérifié. La passe textures lance un fil par moitié des cœurs logiques, soit 8 sur ce poste
  (`texcompress.go:577-580`). L'encodeur tourne en C avec un fil par image
  (`internal/basisu/basisu.go:107`).
- Biais de la mesure. Elle tournait avec 4 processeurs Go sur une machine occupée. Le code Go de la
  passe (décodage PNG) était donc limité à 4 fils. L'encodeur en C ne l'était pas.

Changement depuis le premier audit : sa proposition P4 plaçait l'écriture des images dans notre brique.
Vérifié : ce code vit maintenant dans le dépôt du contributeur (`internal/mapexport/`). La brique
ne garde que la lecture des bitmaps (`himap/bitmap.go`).

## 2. D'où vient le pic de mémoire

Pic mesuré : 4,1 Go en Standard, 8,6 Go en High. Trois blocs vivent en même temps à la fin de l'écriture.

| Bloc tenu en mémoire | Standard | High | Preuve |
|---|---|---|---|
| Toutes les textures décodées (RGBA, niveau de base) | 0,97 Go | 3,49 Go | Vérifié : table remplie à la collecte (`textures_monde.go:69-85`) ; taille tirée de `gpuRGBA8` du journal, sans les mips |
| Tout le fichier intermédiaire, avant le premier octet écrit | 0,90 Go | 1,68 Go | Vérifié : tampon en mémoire par blocs de 64 Mo (`glb_tampon.go:16-36`), vidé à la fin (`glb.go:519-535`) |
| Géométrie à plat dans le maillage collecté | au moins 0,61 Go | au moins 0,61 Go | Vérifié pour la taille écrite (journal) ; la taille en mémoire est déduite |
| Somme | 2,5 Go | 5,8 Go | |

- Déduit. L'écart avec le pic (1,6 et 2,8 Go) vient de la marge du ramasse-miettes et des pages des
  archives du jeu projetées en mémoire. Aucun plafond mémoire n'est posé (vérifié : aucun
  `SetMemoryLimit` ni `SetGCPercent` dans `cmd/` et `internal/`).
- Vérifié. La passe textures ne charge pas le fichier : elle lit chaque image par sa position
  (`texcompress.go:596-600`) et range les KTX2 dans un fichier à côté (`texcompress.go:158-166`).
- Déduit. Un fil de la passe tient une image source, son image décodée et les tampons de l'encodeur :
  quelques dizaines de Mo pour une image de 1 024 pixels de côté. Huit fils restent sous 0,3 Go.
- Ce qui le vérifierait : garder la courbe de mémoire horodatée de la mesure (elle ne garde que le
  maximum) et la poser sur les étapes du journal.

Plus petit changement qui borne le pic, par ordre de coût :

1. Poser un plafond mémoire pour un build (une ligne). Gain déduit : la marge seule, 1 à 2 Go en High.
   Coût : un peu de CPU.
2. Décoder une texture au moment où son image est écrite, puis la lâcher, au lieu de tout décoder à la
   collecte. Gain : 0,97 Go en Standard, 3,49 Go en High. Coût en temps : presque nul, le décodage
   entier prend 7 à 15 s. Obstacle : l'index des archives est fermé à la fin de la collecte
   (`maillage_monde.go:167`), il faut le garder ouvert pendant l'écriture.
3. Écrire les images dans le fichier au fil de l'eau au lieu du tampon. Gain : 0,28 Go en Standard,
   1,07 Go en High (la part des images dans le fichier intermédiaire).

Avec 2 et 3, un build High tiendrait sous environ 3 Go (déduit).

## 3. Partage entre cartes

### Ce qui a été mesuré

Deux mesures, sans build ni encodage.

Mesure A : empreinte des images KTX2 des fichiers déjà construits (les deux fichiers de Streets, et
18 fichiers Forge du poste : canevas et couches d'objets).

| Constat (vérifié) | Chiffre |
|---|---|
| Textures dans le fichier Standard de Streets | 224 Mo sur 505 (44 %) ; géométrie et document : 281 Mo (56 %) |
| Textures dans le fichier High | 804 Mo sur 1 084 (74 %) ; géométrie et document : 281 Mo, identiques |
| Doublons à l'intérieur de Streets | 56 images sur 1 676, 0,2 Mo |
| Images identiques entre Standard et High | 701 sur 1 676, mais 23 Mo seulement (les petites, lues à la même taille) |
| Images de Streets Standard déjà présentes dans un fichier Forge du poste | 230 sur 1 620, 52 Mo, 23 % des octets de texture |
| Images de Streets High déjà présentes dans un fichier Forge High | 139, 111 Mo, 14 % (peu de fichiers High sur le poste) |

Ces chiffres sont des minimums. Les fichiers Forge du poste sont à un format plus ancien (3 et 6
contre 7), et seuls cinq matchs Forge sont construits.

Mesure B : identifiants du jeu, lus dans les archives par les lecteurs des briques (14 s, programme
jetable hors dépôt). Départ : les 2 053 matériaux nommés dans le fichier de Streets. Résultat : les
bitmaps que ces matériaux référencent.

| Constat (vérifié) | Chiffre |
|---|---|
| Bitmaps référencés par les matériaux de Streets | 2 008 (le build en exporte 1 632) |
| Rangés dans l'archive propre à Streets | 997 (50 %) : aucune autre carte ne les porte |
| Rangés dans les archives communes | 1 011 (50 %) : `common` 354, `multiplayer_r1` 218, objets Forge 178, `multiplayer` 136, `globals` 121, `levels` 4 |
| Référencés aussi par au moins une autre carte native installée | 572 (28 %) ; 319 par au moins deux |
| Sur les 31 cartes installées : références de bitmaps, puis bitmaps distincts | 21 593, puis 17 494 : 19 % de doublons |

Limite de la mesure B. Pour les autres cartes, seuls les matériaux de leur archive propre sont lus,
pas ceux qu'elles prennent dans les archives communes. Le partage réel est donc entre 28 % et 50 %
des bitmaps de Streets. Ce qui le fixerait : la liste des matériaux exportés de chaque carte, donc
un build par carte. Je me suis arrêté là.

### Ce que rapporterait un dépôt commun aux cartes natives

Le mécanisme existe pour les couches Forge : les images sortent du fichier, nommées par empreinte,
dans `variant-textures/`. Vérifié : un build de carte passe `nil` à la place du dépôt
(`internal/mapmesh/mapmesh.go:213`), et la vue charge une carte sans dossier de textures
(`web/src/features/match-replay/scene3d/mapModel.ts:295`, dernier argument vide).

- Disque, par carte comme Streets : au moins 52 Mo en Standard (10 % du fichier), au moins 111 Mo en
  High (10 %). Déduit pour le plafond : entre 28 % et 50 % des textures en nombre.
- Disque, sur tout le parc natif : au moins 19 % des textures en nombre (mesure B). Déduit : de l'ordre
  de 10 % de la taille totale des fichiers Standard.
- Temps : une image déjà au dépôt n'est pas encodée. Gain au moins proportionnel : 18 s sur les 79 s de
  la passe en Standard (déduit, 23 %).
- Temps, cas le plus rentable : après un changement de format qui ne touche que la géométrie, toute la
  passe textures saute (79 s et 237 s). Le format est passé de 3 à 7 en deux semaines.
- Limite. Le nom au dépôt est l'empreinte de l'image PNG ou JPEG déjà écrite
  (`internal/texcompress/depot.go:46-51`). Le dépôt n'évite donc pas l'écriture (114 s et 262 s). Pour
  l'éviter aussi, il faut nommer l'image avant de l'encoder : bitmap, rôle, taille, révision.

Verdict : seul, ce dépôt rapporte peu. Il vaut par ce qu'il rend possible, voir la section 4.

### Piste à mesurer : la géométrie est écrite à plat

- Vérifié. Le fichier de Streets a 3 maillages pour 5 975 instances. Chaque instance recopie ses
  sommets transformés (`internal/mapexport/maillage_monde.go:304-320`).
- Vérifié. La géométrie pèse 609 Mo avant compression, 271 Mo après : plus que les textures en Standard.
- Non mesuré : le nombre de modèles distincts parmi ces 5 975 instances. Sans lui, pas de gain chiffré.
  Ce qui le donnerait : compter les modèles distincts pendant la collecte (une ligne de journal).
- Risque. La vue fusionne par matériau et s'appuie sur ces maillages à plat. Coût élevé. Ne pas
  l'engager avant le comptage.

## 4. High comme complément de Standard

Fait de départ (vérifié) : la géométrie est identique dans les deux fichiers (même nombre de
triangles, mêmes 281 Mo). Seules 975 images sur 1 676 changent de taille.

| Scénario | Disque | Temps de build | Pic mémoire |
|---|---|---|---|
| Standard seul (aujourd'hui) | 505 Mo | 3 min 36 | 4,1 Go |
| High seul (aujourd'hui) | 1 084 Mo | 8 min 50 | 8,6 Go |
| Les deux, fichiers séparés (aujourd'hui) | 1 590 Mo | 12 min 26 | 8,6 Go |
| Les deux, High en complément | 1 286 Mo (−19 %) | Standard, puis 4 min 30 à 7 min 45 (déduit) | Voir section 2 |

Comment : le dépôt commun de la section 3 suffit presque. Le fichier de carte ne garde que la
géométrie et le document. Le build High relit les textures à la taille double, encode celles qui
manquent au dépôt, puis écrit un second document qui nomme les images High. La géométrie n'est ni
recollectée à l'écriture, ni recompressée, ni stockée deux fois.

- Gain disque : 304 Mo pour un joueur qui a les deux (281 Mo de géométrie, 23 Mo de petites textures).
- Gain temps (déduit) : 7 min 45 si les images passent encore par PNG, 4 min 30 avec la piste 1 de
  la section 5. Ce qui le vérifierait : un build High mesuré après le changement.
- Côté vue : passer le dossier de textures à `loadMapModel` (`mapModel.ts:295`), et charger le
  document High quand le réglage le demande. La vue sait déjà remplacer une couche sans recharger
  (premier audit, seconde passe). Passer de Standard à High sans recharger la géométrie demande en plus
  de remplacer les textures sur les matériaux en place : coût moyen, fichier très remanié.
- Côté serveur : compter le dépôt dans l'occupation du disque par carte, et ne pas purger une image
  encore nommée par un fichier. Le contrôle de présence existe pour les couches
  (`internal/server/serve_variant_textures.go:35-47`).

Variante écartée : un seul jeu de fichiers KTX2 High, dont la vue ne lirait que le début pour
Standard (dans un KTX2, les petits niveaux sont rangés en premier). Elle impose le coût de High
à tout le monde (disque, temps, mémoire de build) et demande un chargeur maison côté vue. Elle ne
sert que si l'on décide « High seul ».

Réponse à « High seul ? » : non. High seul coûte 1 084 Mo, 8 min 50 et 8,6 Go, contre 505 Mo,
3 min 36 et 4,1 Go. Avec High en complément, avoir les deux coûte 1 286 Mo, soit 19 % de plus que
High seul, et Standard reste disponible en 3 min 36.

## 5. Pistes classées par gain sur coût

| # | Piste | Gain | Coût | Où |
|---|---|---|---|---|
| 1 | Encoder les images du fichier intermédiaire sur tous les cœurs, sortie identique | Environ 45 s sur 216 en Standard, 170 s sur 530 en High (déduit : part des pixels divisée par 4 à 8) | S | Contributeur : `internal/mapexport/glb_couches.go` |
| 2 | Décoder chaque texture à l'écriture, images écrites au fil de l'eau, plafond mémoire | Pic High de 8,6 Go à environ 3 Go ; Standard de 4,1 à environ 2 Go (déduit) | S à M | Contributeur : `textures_monde.go`, `glb_couches.go`, `glb_tampon.go`, `maillage_monde.go` |
| 3 | Dépôt commun pour les cartes natives, puis High en complément | −304 Mo pour les deux qualités ; au moins 10 % par carte ; passe textures évitée après un changement de format (79 s, 237 s) | M | Contributeur : `mapmesh.go:213`, serveur, `mapModel.ts` |
| 4 | Sauter PNG et JPEG : pixels bruts vers l'encodeur KTX2, image nommée avant encodage | Remplace 1 ; ajoute l'écriture évitée pour une image déjà au dépôt ; couleurs plus fidèles (plus de JPEG 85 avant KTX2) | M, tout se reconstruit | Contributeur : `glb_couches.go`, `texcompress.go`, `depot.go` |
| 5 | Journal : une ligne par sous-étape de l'écriture, modèles distincts à la collecte, mémoire par étape | Aucun gain direct ; chiffre les 57 s fixes et la piste géométrie | S | Contributeur : `mapmesh.go`, `maillage_monde.go` |
| 6 | Géométrie instanciée au lieu d'être à plat | Non chiffré, jusqu'à une part des 271 Mo | L | Contributeur, vue comprise |

Ordre proposé : 5 et 1 ensemble, puis 2, puis 3. La piste 4 seulement si 1 ne suffit pas.

Toutes les pistes sont des PR sur le fork du contributeur. Dans nos briques : rien d'obligatoire.
`himap.LitBitmap` lit déjà un bitmap à la fois, ce que demande la piste 2. Aide possible pour la
piste 4 : exposer une empreinte du bitmap source sans le décoder (brique `halo-infinite-map-images`).

## 6. Conflits possibles avec la publication annoncée du contributeur

Contenu inconnu. Fichiers à risque, parce que les pistes les touchent et qu'ils bougent beaucoup
(vérifié par l'historique depuis le 15/11) :

- `internal/mapmesh/mapmesh.go` : 26 commits. Il porte le numéro de format : les pistes 3 et 4 le montent.
- `web/src/features/match-replay/scene3d/mapModel.ts` : 31 commits. Pistes 3 et 6.
- `internal/texcompress/texcompress.go` et `ktx2Textures3d.ts` : 9 commits chacun. Pistes 3 et 4.
- `internal/mapexport/glb_couches.go`, `glb.go`, `textures_monde.go` : 2 commits chacun. Pistes 1, 2, 4.

Les pistes 1, 2 et 5 ne changent ni le format ni la sortie : ce sont les moins exposées.
Les pistes 3 et 4 changent le format des fichiers : à proposer après sa publication, sur sa base.
Les scripts jetables de la mesure sont dans le dossier temporaire de la session ; rien n'est versionné.
