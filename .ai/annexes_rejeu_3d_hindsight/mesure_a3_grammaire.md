# Mesure du lot A.3 (grammaire) sur le parc

Date : 2026-12-09. Avant = v1.9.4 (ed2b8b0). Apres = branche `feat/reprises-hindsight` (commits c023896 et edb1b3b). Archive des films lue en
lecture seule, un film a la fois, une seule lecture a la fois. Aucun identifiant de joueur : identifiants de match courts seulement.

## Films
- 35 films de HI_1_9_0 (3) et HI_1_10_0 (32) : tous les films de ces deux builds mesures par la mesure du genre 30 (liste rejouee depuis
  la sortie de cette mesure, cartes du catalogue). Tous decodes.
- 20 films recents (10 HI_1_12_0, 10 HI_1_13_0), un sur onze de la liste triee. Tous decodes.

## 1. Genre 30 (reprise 4) : verdict, aucun build ouvert (verifie)
Methode : instrument de recherche non versionne qui rejoue la marche de production (`NewFilmContextForMap` puis `FilmContext.Trames`), avec la
charge du genre 30 ouverte provisoirement sur HI_1_9_0 et HI_1_10_0, puis fermee (etat livre). Une trame est « fermee » quand son verdict de
fermeture est `VerdictFerme`.

| Build | Films | Trames arretees sur le genre 30, charge fermee | Trames arretees sur le genre 30, charge ouverte | Trames qui portent le message (lu) | Fermees au bit | Terminees sans se fermer | Arretees sur un genre suivant |
|---|---|---|---|---|---|---|---|
| HI_1_9_0 | 3 | 43 | **0** | 43 (43 messages) | **0** | 37 | 6 |
| HI_1_10_0 | 32 | 500 | **0** | 500 (502 messages) | **3** | 399 | 98 |

- Arrets toutes causes, 35 films : 40 473 charge fermee, 40 034 charge ouverte (439 de moins : les 543 trames du genre 30 ne s arretent plus
  sur lui, 104 s arretent plus loin).
- La regle D-17 (au moins cinq occurrences, toutes dans une trame fermee au bit) n est tenue sur AUCUN build : 3 trames fermees sur 543. Les deux
  largeurs supposees ne sont pas prouvees. Decision : charge portee, ouverte sur aucun build, `[!]`.
- Ecart a signaler (verifie) : la mesure du 2026-12-09 (`mesure_genre30.md`) comptait 195 trames arretees sur le genre 30 (172 + 23) ; cette
  mesure-ci en compte 543 (500 + 43) sur les memes 35 films. Le compte ici est celui du dernier genre de `VueA.Genres` d une trame arretee ; la
  cause de l ecart (methode de la premiere mesure) n est pas elucidee. Il ne change pas le verdict.
- Aucun film de HI_1_11_0 a HI_1_13_0 ne s arrete sur le genre 30 (mesure precedente, non refaite).

## 2. Sections du document, avant et apres (verifie)
Comptes de chaque champ liste du document (tous les champs a liste ou a table, plus les compteurs entiers de `coverage`), 55 films, avant (ed2b8b0)
contre apres : **aucune difference, aucune section ne baisse** (0 champ different sur 55 films). Normal : le genre 30 reste ferme sur tous les
builds, et la categorie est un champ de plus sur des lignes deja publiees.

## 3. Tir tronque (reprise 8)
`FireEvent.Truncated` : 0 evenement tronque sur 190 698 evenements de tir des 55 films (verifie). Aucun effet mesurable sur le bilan des tirs
du parc ; l effet n existe que pour un film coupe par un telechargement partiel.

## 4. Categorie de degat (reprise 5)
Repartition des categories publiees (lignes `damage[]` puis touches `hits[]`) :

| Groupe | Lignes `damage[]` | dont avec categorie | Touches `hits[]` | dont avec categorie |
|---|---|---|---|---|
| 35 films (HI_1_9_0, HI_1_10_0) | 78 343 | 12 044 (15,4 %) | 30 212 | 3 676 (12,2 %) |
| 20 films recents | 27 751 | 1 139 (4,1 %) | 16 404 | 824 (5,0 %) |

Par categorie, 35 films, `damage[]` : VehicleTransferDamage 10 101, HeadshotMultiplier 718, ChainedProjectile 404, CollisionDamage 335,
SilentMelee 132, Headshot 237, AttachedDamage 117 ; `hits[]` : VehicleTransferDamage 2 536, HeadshotMultiplier 682, Headshot 237,
ChainedProjectile 163, AttachedDamage 58.
Par categorie, 20 films recents, `damage[]` : Headshot 536, VehicleTransferDamage 362, HeadshotMultiplier 109, AttachedDamage 49,
ChainedProjectile 45, SilentMelee 27, CollisionDamage 11 ; `hits[]` : Headshot 535, HeadshotMultiplier 87, VehicleTransferDamage 145,
AttachedDamage 36, ChainedProjectile 21.
Les categories SweetHeat et WeakSpot n apparaissent sur aucun des 55 films.

Concordance avec la categorie de la mort sur les touches fatales (verifie) : pour chaque mort du fil dont le tueur et la victime ont un xuid et
dont la source est lue, la derniere ligne de degat a points du meme couple, entre 2 s avant et 0,5 s apres l instant de la mort (horloge du rejeu :
instant du fil moins l origine), est comparee a la categorie de la mort.

| Groupe | Morts | Sans ligne de degat appariee | Categories egales | Categories differentes | Concordance |
|---|---|---|---|---|---|
| 35 films | 7 601 | 3 511 | 3 774 | 316 | 92,3 % des 4 090 appariees |
| 20 films recents | 1 689 | 50 | 1 623 | 16 | 99,0 % des 1 639 appariees |

Divergences, 35 films : mort « Headshot » sans categorie sur le degat 185 ; « AttachedDamage » sans categorie 32 ; « HeadshotMultiplier » sans
categorie 30 ; « CollisionDamage » 17 ; « VehicleTransferDamage » 11 ; degat « HeadshotMultiplier » pour une mort sans categorie 18 ; le reste 23.
20 films recents : « Headshot » sans categorie 10 ; degat « HeadshotMultiplier » pour une mort sans categorie 2 ; le reste 4.
Les morts sans ligne de degat apparaissent surtout sur les films de HI_1_10_0 (trames de degat arretees avant la fin de la vue A, deduit).
Un degat pose sur la ligne fatale sans categorie alors que la mort en porte une est attendu quand le coup fatal tient dans un message de
degat distinct de celui qui porte la categorie (deduit, non verifie).
