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
