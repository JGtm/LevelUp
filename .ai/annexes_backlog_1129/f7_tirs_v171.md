# F7.1 : part des joueurs à lecture suffisante et causes des écarts de tirs, parc v1.7.1

Date : 2026-11-30. Mesure en lecture seule, aucune règle de tir changée. Aucun identifiant de joueur ni de match dans ce
fichier : des populations seulement (builds, modes). Les mentions « vérifié » (relu dans le fichier, le code ou la base,
chiffre rejoué) et « déduit » (raisonné, avec ce qui permettrait de le vérifier) sont posées à chaque affirmation qui compte.

## 0. Ce qui a été mesuré, et comment

- Parc : les 1 457 rejeux régénérés au schéma 128 par le décodeur v1.7.1 (vérifié : 1 457 fichiers, tous au schéma 128). La
  mesure précédente portait sur 1 455 rejeux au schéma 127 (v1.6.1) : deux films de plus au parc.
- Vérité de l'API : les colonnes `shots_fired`, `shots_hit` et `damage_dealt` de la table des participants, lues dans une COPIE
  de la base partagée, ouverte en lecture seule par un petit programme Go jetable hors dépôt (l'outil `duckdb` n'est pas
  installé ; aucun Python). Copie et programmes supprimés à la fin.
- Jointure : une ligne du bilan de tirs d'un rejeu (`shotStats[]`, un joueur) avec la ligne de l'API du même match et du même
  joueur. 14 069 joueurs au bilan ; 14 068 se joignent (un joueur sans tirs dans l'API est écarté). Mesure précédente : 14 018.
- « Lecture suffisante » = le champ `sufficient` du bilan, tel que le décodeur le décide. Vérifié dans le code
  (`replay/document_hits.go`, fonction `arreterLesBilans`) : lecture pleine du film (trames arrêtées plus trames aux vitalités
  illisibles, au plus 0,5 % des trames) ET au moins un tir ET au moins une touche ET couverture `shotEvents / shots` d'au
  moins 0,7 ET doublons `messages / hits` sous 1,2. Même définition que la mesure précédente.
- « À 10 % de l'API » : l'écart absolu au chiffre de l'API est d'au plus 10 % de ce chiffre ; si l'API vaut 0, le film doit
  valoir 0. Même définition que la mesure précédente.
- Correction d'une hypothèse de la pièce de départ. Le plan écrit que le bilan « estime par la couverture des messages ».
  Vérifié dans l'en-tête de `document_hits.go` : `shots` vient de la numérotation des tirs du jeu (somme des sauts du numéro,
  modulo 256) ; `shotEvents` compte les événements de tir que le film écrit ; la couverture est leur rapport. Les messages
  de dégât ne servent qu'aux touches et aux doublons.
- Limite : la vérité de l'API par arme n'existe pas dans la copie (la table de précision par arme est vide, vérifié :
  0 ligne). Toute cause attribuée à une arme est donc lue côté film seulement.

## 1. Part des joueurs à lecture suffisante

| Mesure (joueurs joints à l'API) | Parc v1.6.1 (mesure du 24/11) | Parc v1.7.1 (cette mesure) |
|---|---|---|
| Rejeux | 1 455 | 1 457 |
| Joueurs joints | 14 018 | 14 068 |
| Joueurs « suffisants » | 8 078 (57,63 %) | 8 094 (57,53 %) |
| Tirs à 10 % de l'API, tous | 63,02 % | 62,99 % |
| Touches à 10 %, tous | 61,93 % | 61,87 % |
| Dégâts à 10 %, tous | 68,44 % | 68,23 % |
| Tirs / touches / dégâts à 10 %, suffisants | 79,76 / 80,30 / 78,45 % | 79,66 / 80,23 / 78,22 % |
| Tirs / touches / dégâts à 10 %, non suffisants | 40,25 / 36,94 / 54,83 % | 40,39 / 36,99 / 54,69 % |
| Somme des tirs du bilan (API sur les mêmes joueurs) | 4 045 551 (4 634 054) | 4 049 214 (4 639 763) |
| Tirs lus par la couche `shots` (attribués) | 3 256 907 (3 190 246) | 3 258 671 (3 194 074) |

Lecture (vérifié pour les chiffres, déduit pour la raison) : la part reste à 57,5 %, à 0,1 point de la mesure précédente. Rien
ne bouge, ni la part, ni la précision, ni les sommes. C'est le résultat attendu : l'entrée de la v128 dans la chronique du
décodeur ne mentionne ni tir, ni touche, ni bilan (vérifié par recherche dans le texte de l'entrée). Le seul effet plausible
de la v1.7.0 sur cette mesure est la fermeture des 37 trames du genre 117 de douze films HI_1_11_0, que l'entrée annonce ;
aucun film HI_1_11_0 ne dépasse le seuil de 0,5 % de trames arrêtées dans le parc actuel (vérifié, section 2.2). Les deux films en plus et
cette fermeture suffisent à expliquer +16 joueurs suffisants sur +50 joueurs joints (déduit : la comparaison film par film est
impossible, l'ancien parc a été écrasé par la régénération).

Dix films cités par la mesure précédente comme les plus éloignés de l'API (identifiants non reproduits ici) : leur somme de
tirs du bilan est identique à la valeur « après » de la mesure du 24/11 pour les dix (vérifié : 17 999, 15 614, 12 417,
2 057, 14 157, 8 487, 1 844, 3 302, 10 216 et 11 474).

Autres lectures de la même part (vérifié) :

| Dénominateur | Part suffisante |
|---|---|
| Joueurs joints (la mesure du plan) | 57,53 % (8 094 / 14 068) |
| Tous les participants de l'API des 1 457 films, tirs renseignés (15 459 lignes) | 52,36 % (8 094 / 15 459) |
| Joueurs des films à lecture pleine seulement (13 027) | 62,13 % |

Sur les 15 459 lignes de l'API aux tirs renseignés, 1 391 ne sont pas au bilan (vérifié). Parmi elles, 1 140 ne figurent pas
au roster du film (626 avec des tirs dans l'API, c'est-à-dire de vrais joueurs que le film ne liste pas ; déduit : arrivés
ou partis hors de ce que le film enregistre, à vérifier film par film) ; 251 sont au roster sans aucun tir ni dégât lu, dont 27
avec des tirs dans l'API (4 658 tirs). Ces 1 391 absents pèsent 98 077 tirs sur 4,74 millions (2,1 %), mais ils ne sont jamais
comptés « insuffisants » : ils sont hors de la mesure.

## 2. Causes des écarts restants

### 2.1 Classement exclusif (premier critère qui échoue, dans l'ordre de la déclaration)

Population : 14 068 joueurs joints. Le tableau donne aussi la précision à 10 % de ceux qui tombent dans chaque cause.

| Cause (premier critère en échec) | Joueurs | Part | Tirs à 10 % | Touches à 10 % | Dégâts à 10 % |
|---|---|---|---|---|---|
| Suffisant | 8 094 | 57,53 % | 79,66 % | 80,23 % | 78,22 % |
| Lecture du film arrêtée (builds anciens) | 1 041 | 7,40 % | 57,64 % | 7,40 % | 3,65 % |
| Aucun tir compté | 91 | 0,65 % | 86,81 % | 64,84 % | 74,73 % |
| Aucune touche lue (au moins un tir) | 26 | 0,18 % | 65,38 % | 84,62 % | 92,31 % |
| Couverture sous 0,7 | 2 895 | 20,58 % | 33,54 % | 44,32 % | 62,56 % |
| Doublons à 1,2 ou plus (couverture bonne) | 1 921 | 13,66 % | 38,83 % | 40,03 % | 69,03 % |

Vérifié (somme : 14 068). Deux lectures sur les chiffres :

- Environ quatre cinquièmes de ce qui manque à 100 % (4 816 joueurs sur 5 974) tiennent à deux critères, la couverture (20,6 %) et les doublons (13,7 %) ; leur
  recouvrement est le suivant : sur les 13 027 joueurs des films à lecture pleine, 2 895 ont une couverture sous 0,7, 2 936 des
  doublons à 1,2 ou plus, 1 011 les deux, 4 820 au moins l'un (37,0 %).
- Les causes ne se valent pas côté justesse. Un joueur de lecture arrêtée a ses tirs justes à 10 % dans 57,6 % des cas, mais
  ses touches et ses dégâts presque jamais (7,4 % et 3,7 %) : ce sont les touches qui se perdent derrière l'arrêt de la
  lecture, pas la numérotation des tirs.

### 2.2 Lecture arrêtée : 52 films, tous de builds anciens (établi)

Vérifié : 52 films dépassent 0,5 % de trames arrêtées ou illisibles. 31 sur 31 en HI_1_10_0, 13 sur 13 en HI_1_8_0, 2 sur 3
en HI_1_9_0, plus les 5 films sans build et le film HI_1_4_1 (ces 6-là n'ont aucun joueur au bilan). Les 46 films qui portent
des joueurs en ont 1 041, aucun suffisant (HI_1_8_0 : 0 sur 229 ; HI_1_10_0 : 0 sur 760 ; HI_1_9_0 : 4 sur 67, dont les 4 sont
du film qui n'est pas arrêté). La part arrêtée médiane de ces films est de 3,4 %, le 90e centile de 47 %, le maximum de 70,7 %.
Aucun film HI_1_11_0, HI_1_12_0 ni HI_1_13_0 ne dépasse le seuil (vérifié) : 1 397 films sur 1 457 ont une part arrêtée nulle. Cette cause
ne bougera plus par une règle de tir : elle suit la lecture des builds 1.8 à 1.10.

### 2.3 Aucun tir ou aucune touche : 117 joueurs, surtout justes (établi)

91 joueurs n'ont aucun tir compté et 26 de plus aucune touche (au moins un tir) ; 62 joueurs cumulent les deux zéros. Dans
l'API, 12 de ces 91 ont des tirs et 7 des 88 sans touche ont des touches : pour 79 des 91 le film a raison (zéro, comme
l'API ; tirs à 10 % : 86,8 %). Ils sont comptés « insuffisants » parce que la définition exige un tir et une touche, pas parce
que le film se trompe (vérifié). Deux films portent le drapeau `tirsIndexNonPlace` (index de tireur qui n'est pas la place),
qui retire tous les tirs d'un film ; aucun joueur mesuré ne lui est imputable (ces deux films sont le film sans build et le film HI_1_4_1, sans aucun joueur au bilan : vérifié, 0 joueur).

### 2.4 Couverture sous 0,7 : le film n'écrit pas tous les tirs (établi), la numérotation en manque aussi (établi)

Population : 2 895 joueurs de films à lecture pleine, au moins un tir et une touche, couverture sous 0,7.

| Mesure | Valeur |
|---|---|
| Couverture médiane (10e / 90e centile) | 0,456 (0,236 / 0,643) |
| Répartition de la couverture : moins de 0,1 / 0,1 à 0,3 / 0,3 à 0,5 / 0,5 à 0,6 / 0,6 à 0,7 | 35 / 544 / 1 109 / 648 / 559 joueurs |
| Événements de tir écrits, rapportés aux tirs de l'API : médiane (10e / 90e centile) | 0,347 (0,150 / 0,604) |
| Événements à 10 % de l'API | 1,97 % (57 joueurs) ; 2 837 sont en dessous |
| Tirs du bilan (numérotation) à 10 % de l'API | 33,54 % (971) ; 1 707 en dessous, 217 au-dessus |
| Tirs du bilan sur API : médiane (10e / 90e centile) | 0,835 (0,475 / 1,045) |

Lecture (vérifié) : une couverture sous 0,7 dit juste. Le film n'écrit pas les tirs de ces joueurs (le rapport aux tirs de
l'API est d'un tiers en médiane, presque jamais proche de 1). Mais le dénominateur de la couverture, `shots`, est lui-même sous
l'API pour 59 % de ces joueurs : la couverture lue (0,456 en médiane) est donc plus flatteuse que la couverture réelle
(0,347). La numérotation compte les tirs que le jeu numérote, pas tous les tirs que l'API compte.

Où cela se concentre (vérifié sur le film seul, car la vérité par arme n'existe pas) : parmi ces 2 895 joueurs, 2 181
(75 %) n'ont aucune arme à 60 % de leurs tirs écrits (joueurs aux armes mélangées), 564 (19 %) ont une arme dominante, 150
(5 %) ont moins de 30 tirs écrits. Pour les joueurs à arme dominante (au moins 30 tirs écrits, arme à 60 % au moins) :

| Arme dominante | Joueurs | Suffisants | Couverture sous 0,7 | Couverture médiane | Doublons à 1,2 ou plus (couverture bonne) |
|---|---|---|---|---|---|
| MA40 AR | 2 510 | 85,54 % | 8,33 % | 0,96 | 6,65 % |
| BR75 | 1 927 | 86,14 % | 7,16 % | 0,99 | 7,21 % |
| Mk51 Sidekick | 952 | 88,34 % | 5,46 % | 0,99 | 6,56 % |
| Needler | 217 | 42,40 % | 33,64 % | 0,95 | 36,11 % |
| M392 Bandit | 60 | 56,67 % | 36,67 % | 0,84 | 10,53 % |
| VK78 Commando | 26 | 26,92 % | 50,00 % | 0,76 | |
| Plasma Pistol | 20 | 15,00 % | 55,00 % | 0,67 | |
| Pulse Carbine | 19 | 42,11 % | 21,05 % | 0,99 | 46,67 % |
| MA5K Avenger | 16 | 18,75 % | 62,50 % | 0,64 | |

Les trois armes standard (fusil d'assaut, fusil de combat à trois coups, pistolet) échouent peu ; le Needler, le Pulse
Carbine, le Plasma Pistol et le MA5K Avenger échouent beaucoup (déduit : tirs continus, chargés ou à plusieurs projectiles ;
à vérifier par la vérité de l'API par arme, absente de la copie). En nombre de joueurs, cependant, ces armes pèsent peu : les
armes mélangées des modes à armes aléatoires font l'essentiel du compte.

### 2.5 Doublons à 1,2 ou plus : plusieurs messages par touche (établi pour le compte, déduit pour l'arme)

2 932 joueurs (films à lecture pleine, au moins un tir et une touche) ont des doublons à 1,2 ou plus ; le rapport médian est
de 1,37, le 90e centile de 1,82. Pour 1 921 d'entre eux la couverture est bonne : c'est le seul critère en échec (vérifié).
Côté film, les armes dominantes standard ont 6,6 à 7,2 % de joueurs en doublons, le Needler 36,1 % et le Pulse Carbine 46,7 %
(vérifié ; déduit : armes à plusieurs effets de dégât par trame, comme la déclaration le dit pour le fusil à pompe).
Pour ces joueurs en doublons seuls, la numérotation des tirs est sous l'API pour 1 132 sur 1 921 : le critère de doublons attrape des joueurs
dont les tirs sont aussi mal comptés, ce qui fait que le critère sert aussi de garde indirecte sur les tirs (déduit).

### 2.6 Par mode : la cause dominante (établi sur 13 027 joueurs de films à lecture pleine)

| Mode (registre) | Joueurs | Suffisants | Couverture seule | Doublons seuls | Les deux | Zéro tir ou touche | Tirs à 10 % |
|---|---|---|---|---|---|---|---|
| Assassin | 7 047 | 87,41 % | 4,38 % | 7,34 % | 0,31 % | 0,55 % | 89,78 % |
| Super Fiesta | 3 759 | 28,68 % | 30,14 % | 25,94 % | 14,53 % | 0,72 % | 16,79 % |
| Grande bataille (BTB) | 1 969 | 36,41 % | 20,77 % | 19,50 % | 22,14 % | 1,17 % | 59,47 % |
| Husky Raid | 122 | 40,98 % | 21,31 % | 31,15 % | 5,74 % | 0,82 % | 22,13 % |
| Classé | 64 | 100 % | 0 | 0 | 0 | 0 | 95,31 % |
| Fiesta | 45 | 13,33 % | 13,33 % | 13,33 % | 0 | 60,00 % | 57,78 % |
| Autre | 21 | 90,48 % | 4,76 % | 4,76 % | 0 | 0 | 85,71 % |

Sur les 4 933 joueurs de films à lecture pleine qui ne sont pas suffisants (vérifié) : Super Fiesta 2 681 (54,4 %), Grande
bataille 1 252 (25,4 %), Assassin 887 (18,0 %), Husky Raid 72, Fiesta 39, Autre 2. Le mode explique plus que le build : en
HI_1_13_0, Assassin est à 87,3 % de suffisants (5 316 / 6 088) et Super Fiesta à 28,7 % (1 077 / 3 751) ; la Grande bataille est
à 35,9 % en HI_1_11_0, 36,3 % en HI_1_12_0 et 41,8 % en HI_1_13_0 (vérifié). Presque tous les joueurs de Super Fiesta (3 751 sur 3 759) sont en
HI_1_13_0 et tous les joueurs HI_1_11_0 sont en Grande bataille : le croisement mode et build ne permet pas de les
séparer pour ces deux cases (déduit : le mode, parce qu'Assassin et Super Fiesta cohabitent en HI_1_13_0 et ne donnent pas la
même part).

Par build, à lecture pleine (vérifié) : HI_1_11_0 35,89 % (1 474 joueurs), HI_1_12_0 73,19 % (1 425), HI_1_13_0 64,45 % (10 113),
HI_1_9_0 26,67 % (15).

Par film, à lecture pleine (vérifié, 1 405 films) : 29 films n'ont aucun joueur suffisant (255 joueurs), 443 en ont moins de la
moitié, 547 la moitié ou plus sans que tous le soient, 386 en ont tous. La suffisance suit donc le film (son mode, ses armes)
autant que le joueur.

### 2.7 Les joueurs suffisants ne sont pas tous justes : surtout en Super Fiesta (établi)

Parmi les 8 094 suffisants, 1 646 (20,34 %) ont des tirs à plus de 10 % de l'API (1 340 en dessous, 306 au-dessus) et 1 600
(19,77 %) des touches à plus de 10 %. Écart relatif des tirs (film moins API, sur API) : médiane +0,7 %, 10e centile -31,8 %,
90e centile +5,4 % (vérifié) : le défaut est un sous-comptage, pas un bruit symétrique.

| Mode | Suffisants | Tirs à 10 % | Touches à 10 % | Dégâts à 10 % | Tirs du bilan sur API (médiane) |
|---|---|---|---|---|---|
| Assassin | 6 160 | 92,03 % | 90,47 % | 82,06 % | 1,010 |
| Grande bataille | 717 | 71,13 % | 49,93 % | 34,31 % | 1,000 |
| Super Fiesta | 1 078 | 16,51 % | 43,97 % | 84,97 % | 0,644 |
| Husky Raid | 50 | 28,00 % | 20,00 % | 72,00 % | 0,747 |
| Classé | 64 | 95,31 % | 90,62 % | 87,50 % | 1,009 |

En Super Fiesta, un joueur « suffisant » a ses tirs à 10 % de l'API une fois sur six (894 des 1 078 sont en dessous) : la
couverture (événements sur numérotation) est bonne, mais les deux sont sous l'API d'un tiers (déduit : des tirs que ni le
film n'écrit ni le numéro du jeu ne compte, par exemple des armes, équipements ou unités dont le tir n'est pas numéroté ; à
vérifier en comparant, sur un film Super Fiesta, les tirs par arme du film aux tirs par arme de l'API). Le critère de
suffisance garantit que les touches sont comparables aux tirs écrits, pas que les tirs écrits sont ceux de l'API.

### 2.8 Sommes de tirs, film contre API, par build et par mode (vérifié, joueurs joints)

| Population | Tirs du bilan sur API | Événements écrits sur API |
|---|---|---|
| Assassin | 0,992 | 0,926 |
| Grande bataille | 0,875 | 0,512 |
| Super Fiesta | 0,631 | 0,385 |
| Husky Raid | 0,644 | 0,477 |
| HI_1_10_0 | 0,973 | 0,530 |
| HI_1_11_0 | 0,854 | 0,516 |
| HI_1_12_0 | 0,920 | 0,804 |
| HI_1_13_0 | 0,861 | 0,729 |

Hypothèse de la pièce de départ (« trop haut en HI_1_10_0, trop bas en HI_1_11_0 et en Super Fiesta ») : vérifiée pour le
signe, pas pour le mécanisme. Sur les dix films de la mesure précédente : les trois HI_1_10_0 sont au-dessus de l'API de 13 à 18 %
et ont une lecture arrêtée (2,7 % à 3,5 % des trames) ; les quatre HI_1_11_0 sont dessous de 14 à 18 % ; les deux Super Fiesta et le
Fiesta sont dessous de 29 à 48 %. Mais sur tout le parc, HI_1_10_0 ne surestime pas (0,973 au total : 178 joueurs au-dessus, 263 en
dessous parmi les joueurs de lecture arrêtée) : le dépassement est propre à certains films de lecture arrêtée. Et ce n'est pas une
couverture de messages : c'est la numérotation (au-dessus) et le manque d'événements écrits (en dessous).

## 3. Ce qui changerait la mesure (sans proposer de règle)

1. Le dénominateur. La même part vaut 57,53 % sur les joueurs joints, 52,36 % sur tous les participants de l'API des films, 62,13 % sur
   les joueurs de films à lecture pleine. Les 1 041 joueurs de builds anciens et les 1 140 participants hors roster pèsent 14,1 %
   des lignes de l'API.
2. Le mélange des modes. La part globale est une moyenne entre Assassin (50 % des joueurs joints, 87 % de suffisants) et Super
   Fiesta et Grande bataille (48 % des joueurs, de 24 à 29 %). Elle monterait ou baisserait avec la part de ces modes dans le parc,
   sans que le décodeur change ; une part par mode est stable et se lit mieux.
3. Les seuils, à titre de sensibilité (mesures, pas de proposition) : le nombre de suffisants et la précision de ceux qu'on
   ajouterait, sur les 14 068 joueurs joints.

| Seuil (couverture au moins, doublons sous) | Suffisants | Part | Tirs / touches / dégâts à 10 % des suffisants |
|---|---|---|---|
| 0,7 et 1,2 (actuel) | 8 094 | 57,53 % | 79,66 / 80,23 / 78,22 % |
| 0,6 et 1,2 | 8 457 | 60,12 % | 77,85 / 79,17 / 77,73 % |
| 0,5 et 1,2 | 8 893 | 63,21 % | 76,06 / 78,10 / 77,33 % |
| 0,4 et 1,2 | 9 262 | 65,84 % | 74,28 / 77,07 / 77,15 % |
| 0,7 et 1,3 | 8 742 | 62,14 % | 76,96 / 77,79 / 77,58 % |
| 0,7 et 1,5 | 9 374 | 66,63 % | 74,34 / 75,21 / 76,94 % |
| 0,5 et 1,5 | 10 483 | 74,52 % | 70,44 / 72,44 / 75,67 % |
| aucun seuil (un tir et une touche, lecture pleine) | 12 910 | 91,77 % | 63,25 / 66,20 / 73,34 % |

   Chaque point de part gagné se paie de précision : la précision à 10 % des suffisants baisse de 79,7 à 63,3 % pour les tirs quand
   on retire tous les seuils (vérifié).
4. La lecture arrêtée des builds 1.8 à 1.10 : 7,4 % des joueurs, jamais suffisants. Tant que ces films ne se lisent pas en
   entier, ils bornent la part à 92,6 % (vérifié).
5. Les 117 joueurs à zéro tir ou zéro touche (0,8 %), dont les 91 sans tir sont justes à 87 % pour les tirs : comptés insuffisants par définition
   (section 2.3).
6. Une vérité par arme. Elle n'est pas dans la copie. Sans elle, les causes par arme (section 2.4) et le sous-comptage de la Super
   Fiesta (section 2.7) restent des déductions. Pour les vérifier : relever, sur un ou deux films Super Fiesta et un film de Grande
   bataille, les tirs par arme dans l'API et les confronter aux tirs écrits par arme du film (même jointure, par arme).
7. Le sens de `shots_fired` dans l'API. Si l'API compte un tir par projectile ou par pastille pour certaines armes, et le jeu un tir
   par détente, l'écart serait structurel et non un défaut de lecture (déduit ; à vérifier sur un film où un joueur n'a tiré qu'avec
   le Needler, arme à plusieurs projectiles : comparer les tirs de l'API au nombre de détentes du film).

## 4. Récapitulatif établi / déduit

| Affirmation | Statut |
|---|---|
| Part suffisante 57,53 % (8 094 / 14 068), contre 57,63 % ; rien ne bouge entre v1.6.1 et v1.7.1 | vérifié (chiffres) ; déduit (raison : la v128 ne touche pas les tirs) |
| La lecture arrêtée (52 films, builds 1.8 à 1.10) retire 7,4 % des joueurs | vérifié |
| La couverture sous 0,7 est un vrai manque d'événements de tir écrits (rapport à l'API d'un tiers en médiane) | vérifié |
| La numérotation `shots` est elle-même sous l'API pour 59 % des joueurs en couverture faible | vérifié |
| Le mode (Super Fiesta, Grande bataille) porte 80 % des insuffisants de lecture pleine | vérifié |
| Les armes mélangées expliquent 75 % des couvertures faibles | vérifié (film seul) |
| Les armes à tir continu, chargé ou à plusieurs projectiles échouent plus | déduit |
| Les suffisants de Super Fiesta sous-comptent d'un tiers | vérifié (chiffre) ; déduit (cause : tirs non numérotés) |
| Le bilan n'estime pas par la couverture des messages (correction de la pièce de départ) | vérifié (code) |
