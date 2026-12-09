# Mesure : trames arrêtées sur le genre 30 (décodeur v1.9.4)

## Méthode (vérifié)
- Décodeur `v1.9.4` (worktree détaché, retiré à la fin). Test de recherche non commité `internal/grammar/genre30_research_test.go` (tag `research`), qui rejoue la marche de production (`NewFilmContextForMap` + `FilmContext.Trames`) film par film, séquentiellement, sans parallélisme.
- Une trame est « arrêtée » quand `p.VueA.Etat == VueArretee`. Elle est « arrêtée sur le genre G » quand G est le dernier genre lu de sa vue A. Aucune trame arrêtée par fin de payload n'a été rencontrée (compteur à 0), donc le dernier genre lu est bien celui qui a arrêté la lecture.
- Archive lue en lecture seule : l archive des films du poste. Catalogue de cartes : `data/titles/halo_infinite/reference/map_quant_bounds.json` de LevelUp.
- La carte de chaque film vient de `match_registry.map_name` d une sauvegarde de la base partagée du 2026-12-07 (la base vivante est verrouillée par le serveur, non copiée).

## Périmètre mesuré (vérifié)
- Archive : 1605 films. Mesurés : **1465** (91,3 %).
- Non mesurés : 135 films absents de la sauvegarde de la base (carte inconnue), 3 films dont la carte n'est pas au catalogue, 2 films dont le dossier ne contient aucun `chunk_NN.bin`. Leur build n'est pas connu : l'effet sur les totaux est inconnu (déduit : au plus quelques pour cent en plus).
- Sans carte, les genres 5 et 6 arrêtent la lecture : lancer ces films sans carte aurait faussé la mesure, ils sont donc écartés.

## 1. Films, trames, trames arrêtées (vérifié)

| Build | Films | Trames | Trames arrêtées (toutes causes) | Arrêtées sur le genre 30 | Films touchés par le genre 30 |
|---|---|---|---|---|---|
| (build inconnu) | 5 | 106 011 | 55 842 | 0 | 0 |
| HI_1_4_1 | 1 | 11 130 | 4 956 | 0 | 0 |
| HI_1_5_1 | 1 | 18 034 | 8 514 | 0 | 0 |
| HI_1_8_0 | 13 | 372 667 | 97 273 | 0 | 0 |
| HI_1_9_0 | 3 | 68 000 | 980 | **23** | **3** |
| HI_1_10_0 | 32 | 854 808 | 16 511 | **172** | **32** |
| HI_1_11_0 | 57 | 1 275 251 | 0 | 0 | 0 |
| HI_1_12_0 | 146 | 4 256 122 | 743 | 0 | 0 |
| HI_1_13_0 | 1207 | 38 728 301 | 1 | 0 | 0 |
| **Total** | **1465** | **45 690 324** | **184 820** | **195** | **35** |

## 2. Films touchés (vérifié)
- **35 films sur 1465** (2,4 %) ont au moins une trame arrêtée sur le genre 30 : les 32 films HI_1_10_0 (tous) et les 3 films HI_1_9_0 (tous).
- Aucun film de HI_1_11_0, HI_1_12_0 ni HI_1_13_0 n'a de trame arrêtée sur le genre 30 (0 sur 1410 films).
- Ordre de grandeur : 195 trames sur 45,7 millions (0,0004 %) ; 0,1 % des trames arrêtées ; au plus 19 trames par film (maximum observé : 19, puis 14, 13, 11...).
- Déduit : zéro arrêt sur les builds récents veut dire que le message de genre 30 n'y apparaît pas dans la partie de la vue A que le décodeur atteint. Un genre 30 situé derrière un autre message qui arrête déjà la trame n'est pas visible (voir point 3).

## 3. Ce qui est perdu derrière (partiellement mesurable)
Pour chacune des 195 trames, on a mesuré l'écart R en bits entre la fin du genre lu (le décodeur s'arrête juste après le champ de genre) et le début de la vue B tel que la localisation de la trame l'a trouvé. R contient la charge du genre 30 elle-même, les messages suivants de la vue A et le terminateur : ce n'est donc PAS un nombre de messages perdus. La largeur de la charge du genre 30 n'est pas connue, on ne peut pas isoler le reste sans la lire.

- Trames fermées au bit (verdict « fermé », 132 trames) : R de 107 à 5162 bits, médiane 262 bits ; 67 de ces trames n'avaient lu qu'un message avant le genre 30, 35 en avaient lu deux, 15 trois. Valeurs de R les plus répétées : 107 (8 fois), 245 (7), 177 (6), 224 (4), 175 (4). Un R répété indique une charge de genre 30 de largeur voisine, suivie de peu de chose, mais la largeur exacte n'est pas déduite de cette mesure. (Un cas à R = -554, trois négatifs en tout : localisation et arrêt discordants.)
- Trames refusées par la fermeture (14) : R de 51 à 5746 bits, non interprétable.
- Trames « queue opaque » (49) : début de vue B non localisé, R négatif sans signification. Le reste de la trame, vue B et suivante, est perdu aussi pour ces trames (le compte des trames arrêtées ne dit pas ce que contenait le reste).
- Pas mesurable sans lire le genre 30 : le nombre et les genres des messages qui suivent dans la même trame. Aucune supposition faite.
- Pas mesurable non plus : les genres 30 cachés derrière un message qui arrête déjà la trame avant eux.

## 4. Les trois genres qui arrêtent le plus de trames (vérifié)
Sur l'ensemble des 1465 films, genre : trames arrêtées (films concernés) :
1. genre 36 : 47 800 (20 films)
2. genre 15 : 22 947 (20 films)
3. genre 0 : 18 326 (20 films)
(suivent : 82 avec 14 663, 21 avec 12 835, 38 avec 9 024.) Ces trois-là viennent presque tout entiers de 20 films de builds anciens (HI_1_8_0 et plus anciens, ou build inconnu).

Par build, les trois premiers :
- HI_1_10_0 (16 511 arrêtées) : genre 102 (727, 28 films), genre 17 (403, 32 films), genre 14 (400, 32 films), genre 20 (400, 32 films) ; le genre 30 compte 172.
- HI_1_12_0 (743 arrêtées) : genre 102 (597, un seul film), genre 78 (121, un film), genre 27 (25, 4 films).
- HI_1_13_0 (1 arrêtée) : genre 13 (1, un film).
- HI_1_11_0 : aucune trame arrêtée.
- HI_1_9_0 (980 arrêtées) : genres 14, 10, 77, 72 (36 à 31 chacun, 3 films) ; le genre 30 compte 23.
- HI_1_8_0 (97 273 arrêtées) : genre 36 (27 897), genre 82 (14 651), genre 15 (11 100).

## Conclusion
Sur notre parc mesuré, le manque du genre 30 touche seulement 35 films des builds HI_1_9_0 et HI_1_10_0 (195 trames), et n'a aucun effet sur HI_1_11_0, HI_1_12_0 ni HI_1_13_0. Il est très petit devant les arrêts dus à d'autres genres sur ces mêmes builds (genre 102, 17, 14, 20 en HI_1_10_0).

## Nettoyage
Worktree `halo-infinite-film-decoder-wt-genre30` retiré (le fichier de test non commité est parti avec), cache Go `go-build-genre30` supprimé. Le worktree `wt-v192` n'a pas été touché. Aucun commit, push ni fetch.
