# Ouverture, mémoire et clips du rejeu 3D : 8.4.0 contre 8.3.5

Mesuré dans la nuit du 29 au 30/12/2026, poste au repos (processeur 2 à 11 %), sur deux copies isolées de l'application de bureau :
données, bibliothèques 3D et films copiés, sans aucun jeton Xbox. Même coquille de test, même profil d'affichage, mêmes deux matchs
Bazaar. L'enregistrement des deux matchs auprès de la scène demande un jeton : il a été repris des fichiers déjà enregistrés.

## Ouverture

| Cas | 8.4.0 | 8.3.5, même nuit | Référence du 14/12 | Écart avec la 8.3.5 |
|---|---|---|---|---|
| Premier match après le lancement | 18,2 à 19,6 s (4 passes) | 21,3 et 21,6 s (25,6 s à la passe précédente) | 21,7 à 23,7 s | environ -13 % |
| Autre match, même carte | 11,1 à 11,5 s | 10,4 à 10,9 s | 11,8 s | environ +5 % |
| Retour sur un match déjà vu | 9,3 à 9,8 s | 7,5 à 7,8 s | 9,5 à 15,6 s | environ +2 s (+25 %) |
| Toute première ouverture, caches graphiques vides | 48,8 s | 54 s | 57 s (12/12) | -10 % |

Le retour plus lent vient de la mise en chauffe (4,2 s contre 3,4 s) et du chargement des ressources (1,1 s contre 0,5 s, 59 Mo contre
35 Mo). La passe de la 8.3.5 avec lecture entre les matchs donne 10,9 s au retour, valeur écartée de la fourchette.
Poids téléchargé au premier match : 1 151 Mo contre 852 Mo.

Aucune perte du contexte graphique : 6 ouvertures d'affilée, puis 3 passes, sur les deux versions.

## Mémoire (mémoire vive privée du processus de la page ; mémoire dédiée de la carte graphique)

| | 8.4.0 | 8.3.5 |
|---|---|---|
| Page, 6 ouvertures d'affilée | 4,6 à 5,3 Go | 3,9 à 4,8 Go |
| Carte graphique | 3,6 à 3,9 Go | 3,4 à 3,7 Go |
| Rendu d'un clip, pic de tous les processus | 11,7 Gio | 10,8 à 11,0 Gio |

La page de la 8.4.0 monte de 4,6 à 5,3 Go sur six ouvertures. Fuite ni établie ni écartée : il faudrait plus d'ouvertures pour trancher.

## Lecture et clips

- Lecture 20 s : 98 à 120 images par seconde (8.4.0) contre 67 à 77 (8.3.5). Pire image : 161 ms contre 88 ms.
- Clip de 10 s en 1080p à 60 images par seconde : 35,5 s contre 40,5 et 41,0 s.

## Construction

- Rejeux 2D au schéma 177 : 2 s par match (37 et 29 morceaux de film).
- Première préparation 3D : 114 s, dont environ 60 s de bibliothèques communes à remettre au nouveau format, 44 s de carte et 8 s de
  couche du match. Second match sur la même carte : 2 s.

## Caches graphiques et relance (C1)

- Relance immédiate, ancien moteur d'affichage encore vivant, arguments différents : page ouverte 3 fois sur 3, en 6,4 à 6,6 s, avec les
  arguments neufs.
- Cache annoncé à 700 Mio (en-tête modifié dans le profil d'essai) : la coquille demande 636 Mio, comme prévu. Le rognage par Chromium
  d'un vrai cache de plus de 512 Mio n'est pas mesuré ; le cache du poste fait 55 Mio.
- Les trois arguments contre le ralentissement en arrière-plan ne sont pas repris : fenêtre réduite ou cachée par Windows, le clip se rend
  sans eux aussi vite qu'avec (38 à 39 s et 36 s). Seule une réduction par le protocole de débogage bloque le rendu sans eux ; ce n'est pas
  un cas de l'application.

## Essai officiel de la vue 3D

`smoke-3d.ps1` réussi sur les deux matchs : 8 joueurs et leurs armures, armes sans repli, aucune exception, arrêt propre. Les 404 des images
du HUD (`hudbody-*`, `hudfill-*`, `hudline-*`) existent déjà dans le paquet de la 8.3.5.

## Complément du 31/12/2026 : dix matchs, huit cartes, version d'essai 8.4.0 contre 8.3.4

Mesuré de 3 h à 5 h 10, poste au repos, scène `v0.2.11-levelup.3` (effets d'élimination coupés). Huit matchs communs aux deux copies, ouverts
à la file dans la même fenêtre, deux tours ; deux séries par version, alternées. Les deux séries d'une même version se tiennent à 7 % près.

| Moyenne par ouverture | 8.4.0 | 8.3.4 | Écart |
|---|---|---|---|
| Premier passage, carte différente à chaque fois | 22,8 s | 25,4 s | -10 % |
| Second passage, carte différente à chaque fois | 21,8 s | 19,0 s | +2,7 s (+14 %) |
| Mémoire privée de la page, second passage | 8,3 Go (8,9 au plus) | 6,0 Go (6,9 au plus) | +2,2 Go |

**Mémoire : un palier, pas de fuite visible.** La page 8.4.0 atteint environ 8 Go dès le troisième match et y reste. Sur une série de 20
ouvertures (dix matchs, deux tours), elle va de 7,2 à 9,4 Go au second tour, sans hausse régulière ; aucun contexte graphique perdu.

**Deux ralentissements de plusieurs secondes, répétés dans toutes les séries :**

- Ravin Parasite (24 joueurs, véhicules) : l'étape `lit-models` prend 5,9 à 6,5 s contre 0,9 à 1,0 s. L'ouverture reste à égalité au premier
  passage (33 s contre 36 s) parce que d'autres étapes ont gagné du temps.
- Retour sur Bazaar et Aquarius : le décodage de la carte passe de 2,7 s au premier passage à 5,7 à 9,3 s au second (2,5 s en 8.3.4). Le
  chronomètre `map:plants` (végétation), 1,3 s puis 5,5 s sur Bazaar, porte presque tout l'écart. Cause non cherchée.

**Corrections de l'explication du 30/12.** `lit-models` ne suit pas les drapeaux : 0,5 à 0,9 s sur Behemoth, Aquarius et Bazaar en Super
Fiesta, 1,0 s sur Origine (drapeau) et sur Treillis (Oddball), 1,6 à 1,8 s sur Nomade (Bases, sans drapeau) comme sur Tribord (drapeau). Couper les effets
d'élimination ne change pas l'étape `effect-pools` (0,3 à 0,5 s sur les deux matchs Bazaar, comme avant) : elle prépare surtout les effets
des armes.

**Défaut trouvé et corrigé :** deux matchs sur dix restaient sur « version précédente » alors que leur rejeu 3D était prêt (état lu en deux
temps). Après la correction, ils s'ouvrent six fois sur six.

**Vu et déjà présent en 8.3.4 :** ciel noir sur Behemoth, texte « rank 10 » pour un équipement sans nom sur Ravin Parasite.

## Complément du 01/01/2027 : les deux ralentissements, cause et correction

Mesuré de 3 h à 5 h 20, poste au repos (12 Go libres sur 31), huit matchs à la file, deux tours par série, séries alternées. « Avant » = scène
`v0.2.11-levelup.3`, « après » = le contenu de `v0.2.11-levelup.4`. La colonne 8.3.4 vient de la nuit du 31/12.

| | 8.3.4 | 8.4 avant | 8.4 après |
|---|---|---|---|
| Premier passage, moyenne | 25,4 s | 22,3 s | 21,2 s |
| Second passage, moyenne | 19,0 s | 22,4 s | 18,8 s |
| Ravin Parasite, premier puis second passage | 36 s au premier | 33,9 puis 33,7 s | 27,5 puis 26,8 s |
| Bazaar, second passage | | 31,5 s | 23,8 s |
| Aquarius, second passage | | 25,2 s | 21,1 s |
| Étape `lit-models` sur Ravin Parasite | 0,9 à 1,0 s | 6,1 à 6,6 s | 1,3 à 1,6 s |
| Étape `map:plants` au second passage, Bazaar / Aquarius | 0,2 à 0,45 s | 6,6 / 5,0 s | 1,3 / 2,9 s |
| Mémoire privée de la page, second passage | 6,0 Go | 8,1 Go | 7,8 Go |
| Mémoire encore utile après un nettoyage forcé (cinq ouvertures) | non mesuré | 4,5 Go | 3,0 Go |

**Ravin Parasite, deux causes.** Chaque arme au sol (920) déclenchait deux dessins cachés de la scène (depuis le 20/12) ; les objets liés dans
la même tâche partagent maintenant un seul dessin. Et la hauteur de pose relisait tous les sommets du modèle pour chaque arme ; elle est
gardée par modèle.

**Retour sur Bazaar et Aquarius : le ramasse-miettes.** Trace du navigateur : 2,7 à 8,1 s de nettoyages complets pendant l'étape des plantes au second
passage, contre 15 ms au premier. Le match fermé restait entier en mémoire : trois listes de travail de la scène, vidées seulement à l'image
suivante, le retenaient pendant tout le chargement du match suivant (photo de la mémoire : 1,6 Go retenus après fermeture et libération).
Elles sont vidées à la fermeture, et l'étape des plantes réutilise ses tables.

**Essayé sans effet mesurable :** nettoyage avant l'ouverture, cache des cartes à 512 Mio au lieu de 2 Gio, libération du cache entre deux
matchs, nettoyage demandé 2,5 s après la fermeture. Aucun n'est gardé.

**Reste :** la page occupe toujours environ 8 Go. Le navigateur garde longtemps la mémoire déjà libérable ; sur les 7,8 Go, environ 3 Go servent.
Aquarius garde 1 à 2 s de nettoyage au retour.

**Même image :** sur Ravin Parasite et Bazaar, à deux instants, les 174 lots de géométrie et les 2 574 et 910 objets posés sont identiques avant et après,
captures comprises. Suite complète de la scène verte (7 455 tests), relecture indépendante sans défaut bloquant.
