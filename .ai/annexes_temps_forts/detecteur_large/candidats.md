# Détecteur large : moments candidats

Sortie jetable de l'item 0.1. 30 matchs, aucun seuil de qualité : chaque signal se déclenche sur un critère large et sa valeur brute est rangée dans `candidats.json`.

## Sélection des matchs

Les identifiants des matchs sont dans `ids.local.json`, fichier LOCAL qui ne doit pas être versionné (un `.gitignore` du dossier l exclut).

Sélection : les plus recents par date de modification du manifeste de film (approximation : le rejeu ne porte pas la date du match). Écartés : joueur actif présent moins d une minute. La date du match n'existe pas dans le rejeu : les dates ci-dessous sont celles du **film téléchargé**, approximatives, et plusieurs films ont le même jour (téléchargement groupé).

## Mesures de la passe

- Durée totale : 3.6 s pour 30 matchs (lecture moyenne 90 ms, détection moyenne 10 ms, maximum 23 ms).
- Pic de mémoire du processus : 280 Mo.

## Candidats par match

- Tous les joueurs du film : minimum 49, médiane 63.5, maximum 192.
- Joueur actif seul : minimum 3, médiane 7, maximum 22.

## Signaux : nombre de candidats où chacun s'est déclenché (30 matchs)

| Signal | Tous les joueurs | Joueur actif |
|---|---:|---:|
| medaille | 907 | 108 |
| vie_basse | 932 | 97 |
| rapport_de_force | 59 | 7 |
| serie | 268 | 26 |
| distance | 445 | 37 |
| arme | 312 | 44 |
| objectif | 430 | 57 |
| moment_du_match | 624 | 78 |
| point_decisif | 47 | 4 |
| equipement | 210 | 35 |
| vehicule | 17 | 3 |
| densite | 554 | 73 |

## Les matchs, du plus riche au plus pauvre en candidats du joueur actif

| Rang | Match | Joueur actif | Tous | medaille | vie_basse | rapport_de_force | serie | distance | arme | objectif | moment_du_match | point_decisif | equipement | vehicule | densite |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| 1 | Match 04 : terrain 103 x 110 m, Bases, film du 2026-11-16 19:31 (8 joueurs, 12:56) | 22 | 192 | 4 | 5 | 1 | 3 | 1 | 0 | 12 | 9 | 0 | 4 | 0 | 3 |
| 2 | Match 30 : terrain 74 x 88 m, Bases, film du 2026-11-16 19:27 (10 joueurs, 10:58) | 18 | 151 | 4 | 8 | 0 | 3 | 0 | 0 | 11 | 9 | 0 | 0 | 0 | 2 |
| 3 | Match 24 : terrain 140 x 91 m, Capture du drapeau, film du 2026-11-16 19:28 (9 joueurs, 12:45) | 15 | 107 | 6 | 7 | 1 | 2 | 1 | 0 | 7 | 3 | 0 | 1 | 0 | 3 |
| 4 | Match 03 : terrain 157 x 81 m, Capture du drapeau, film du 2026-11-16 19:31 (12 joueurs, 13:19) | 14 | 105 | 5 | 6 | 0 | 1 | 0 | 0 | 9 | 5 | 0 | 0 | 0 | 4 |
| 5 | Match 17 : terrain 148 x 93 m, Capture du drapeau, film du 2026-11-16 19:29 (9 joueurs, 11:13) | 14 | 92 | 7 | 5 | 0 | 0 | 1 | 6 | 4 | 0 | 0 | 0 | 1 | 3 |
| 6 | Match 18 : terrain 111 x 141 m, Assassin, film du 2026-11-16 19:29 (8 joueurs, 11:05) | 14 | 68 | 8 | 2 | 1 | 1 | 5 | 10 | 0 | 0 | 0 | 6 | 0 | 3 |
| 7 | Match 20 : terrain 134 x 161 m, Capture du drapeau, film du 2026-11-16 19:28 (8 joueurs, 13:49) | 10 | 89 | 6 | 3 | 0 | 1 | 0 | 0 | 3 | 3 | 1 | 0 | 0 | 2 |
| 8 | Match 19 : terrain 135 x 162 m, Assassin, film du 2026-11-16 19:29 (9 joueurs, 8:54) | 10 | 79 | 7 | 3 | 0 | 0 | 0 | 5 | 0 | 6 | 0 | 4 | 0 | 1 |
| 9 | Match 08 : terrain 111 x 100 m, Assassin, film du 2026-11-16 19:30 (12 joueurs, 8:45) | 10 | 52 | 4 | 4 | 0 | 1 | 2 | 3 | 0 | 1 | 1 | 1 | 0 | 2 |
| 10 | Match 16 : terrain 106 x 113 m, Capture du drapeau, film du 2026-11-16 19:29 (10 joueurs, 12:51) | 9 | 118 | 1 | 3 | 0 | 1 | 0 | 4 | 3 | 2 | 0 | 0 | 0 | 4 |
| 11 | Match 12 : terrain 154 x 82 m, Assassin, film du 2026-11-16 19:30 (9 joueurs, 6:45) | 9 | 65 | 4 | 1 | 0 | 1 | 0 | 1 | 0 | 3 | 0 | 6 | 0 | 2 |
| 12 | Match 05 : terrain 96 x 149 m, Capture du drapeau, film du 2026-11-16 19:31 (8 joueurs, 7:42) | 9 | 58 | 3 | 4 | 0 | 0 | 0 | 1 | 4 | 0 | 0 | 3 | 0 | 4 |
| 13 | Match 25 : terrain 130 x 159 m, Assassin, film du 2026-11-16 19:28 (12 joueurs, 9:22) | 8 | 55 | 4 | 4 | 0 | 0 | 1 | 0 | 0 | 3 | 1 | 1 | 0 | 3 |
| 14 | Match 09 : terrain 147 x 95 m, Assassin, film du 2026-11-16 19:30 (11 joueurs, 9:48) | 7 | 69 | 2 | 5 | 0 | 2 | 0 | 0 | 0 | 6 | 0 | 0 | 2 | 3 |
| 15 | Match 01 : terrain 94 x 102 m, Assassin, film du 2026-11-16 19:31 (8 joueurs, 9:06) | 7 | 65 | 4 | 4 | 0 | 1 | 1 | 0 | 0 | 5 | 0 | 1 | 0 | 2 |
| 16 | Match 10 : terrain 154 x 169 m, Assassin, film du 2026-11-16 19:30 (8 joueurs, 7:47) | 7 | 64 | 4 | 2 | 0 | 1 | 1 | 4 | 0 | 0 | 0 | 2 | 0 | 2 |
| 17 | Match 14 : terrain 65 x 214 m, Assassin, film du 2026-11-16 19:29 (8 joueurs, 8:46) | 7 | 61 | 4 | 3 | 0 | 1 | 5 | 0 | 0 | 0 | 0 | 0 | 0 | 3 |
| 18 | Match 15 : terrain 129 x 93 m, Assassin, film du 2026-11-16 19:29 (11 joueurs, 8:40) | 7 | 60 | 4 | 4 | 0 | 1 | 0 | 0 | 0 | 1 | 0 | 0 | 0 | 2 |
| 19 | Match 02 : terrain 146 x 95 m, Assassin, film du 2026-11-16 19:31 (10 joueurs, 9:35) | 6 | 69 | 3 | 2 | 1 | 0 | 1 | 1 | 0 | 2 | 0 | 0 | 0 | 3 |
| 20 | Match 06 : terrain 109 x 109 m, Assassin, film du 2026-11-16 19:30 (8 joueurs, 8:24) | 6 | 65 | 2 | 2 | 0 | 0 | 4 | 1 | 0 | 0 | 0 | 0 | 0 | 2 |
| 21 | Match 26 : terrain 96 x 118 m, Assassin, film du 2026-11-16 19:28 (9 joueurs, 9:59) | 6 | 63 | 1 | 4 | 0 | 0 | 1 | 0 | 0 | 3 | 0 | 1 | 0 | 1 |
| 22 | Match 11 : terrain 93 x 137 m, Assassin, film du 2026-11-16 19:30 (8 joueurs, 8:09) | 6 | 62 | 3 | 0 | 2 | 1 | 1 | 3 | 0 | 4 | 0 | 2 | 0 | 1 |
| 23 | Match 13 : terrain 162 x 169 m, Assassin, film du 2026-11-16 19:29 (9 joueurs, 7:06) | 6 | 60 | 4 | 4 | 0 | 3 | 2 | 4 | 0 | 2 | 0 | 1 | 0 | 1 |
| 24 | Match 07 : terrain 111 x 100 m, Assassin, film du 2026-11-16 19:30 (8 joueurs, 10:33) | 6 | 58 | 2 | 5 | 1 | 1 | 1 | 0 | 0 | 1 | 0 | 1 | 0 | 2 |
| 25 | Match 23 : terrain 85 x 137 m, Bases, film du 2026-11-16 19:28 (10 joueurs, 5:36) | 6 | 56 | 2 | 0 | 0 | 0 | 2 | 0 | 4 | 2 | 0 | 0 | 0 | 3 |
| 26 | Match 21 : terrain 154 x 168 m, Assassin, film du 2026-11-16 19:28 (9 joueurs, 9:02) | 5 | 52 | 1 | 1 | 0 | 0 | 2 | 0 | 0 | 3 | 1 | 0 | 0 | 3 |
| 27 | Match 27 : terrain 96 x 178 m, Assassin, film du 2026-11-16 19:27 (10 joueurs, 8:09) | 5 | 49 | 4 | 1 | 0 | 0 | 1 | 0 | 0 | 3 | 0 | 0 | 0 | 5 |
| 28 | Match 29 : terrain 107 x 104 m, Assassin, film du 2026-11-16 19:27 (10 joueurs, 7:08) | 4 | 52 | 2 | 2 | 0 | 0 | 2 | 0 | 0 | 0 | 0 | 1 | 0 | 1 |
| 29 | Match 22 : terrain 109 x 122 m, Assassin, film du 2026-11-16 19:28 (8 joueurs, 7:57) | 3 | 58 | 1 | 2 | 0 | 1 | 2 | 1 | 0 | 0 | 0 | 0 | 0 | 1 |
| 30 | Match 28 : terrain 113 x 78 m, Assassin, film du 2026-11-16 19:27 (8 joueurs, 9:47) | 3 | 56 | 2 | 1 | 0 | 0 | 0 | 0 | 0 | 2 | 0 | 0 | 0 | 2 |

Les colonnes de signaux comptent les candidats du joueur actif.

## Détail par match

### Match 01 : terrain 94 x 102 m, Assassin, film du 2026-11-16 19:31

8 joueurs, 9:06, 65 candidats dont 7 pour le joueur actif. Mode : deduit (aucune option nommee, aucun point d'objectif).

Par signal (tous joueurs) : medaille 31, vie_basse 37, rapport_de_force 4, serie 12, distance 14, arme 6, moment_du_match 32, point_decisif 3, equipement 7, densite 15.

Joueur actif :

- M01-C06 0:52 à 0:57 (5 s) [vie_basse] Élimination, bouclier à 0 %.
- M01-C15 2:09 à 2:15 (6.3 s) [medaille, vie_basse, densite] Élimination, bouclier à 0 %, médaille « Harpoon ».
- M01-C37 5:20 à 5:23 (3 s) [vie_basse, moment_du_match] Élimination, bouclier à 0 % (score serré).
- M01-C50 6:58 à 7:03 (5 s) [vie_basse, distance, moment_du_match] Élimination, bouclier à 0 %, à 31.1 m (score serré).
- M01-C51 7:06 à 7:11 (5 s) [medaille, moment_du_match] Médaille « Back Smack » (score serré).
- M01-C54 7:23 à 7:28 (5 s) [equipement, medaille, moment_du_match, densite] Élimination, après une projection de la victime, médaille « Marksman » (score serré, fin de partie).
- M01-C57 7:47 à 7:58 (10.6 s) [serie, medaille, moment_du_match] Série de 2 éliminations en 5.5 s, médaille « Killing Spree » (score serré, fin de partie).

### Match 02 : terrain 146 x 95 m, Assassin, film du 2026-11-16 19:31

10 joueurs, 9:35, 69 candidats dont 6 pour le joueur actif. Mode : deduit (aucune option nommee, aucun point d'objectif).

Par signal (tous joueurs) : medaille 19, vie_basse 29, rapport_de_force 3, serie 8, distance 29, arme 14, moment_du_match 33, point_decisif 2, vehicule 4, densite 31.

Joueur actif :

- M02-C04 1:00 à 1:05 (5 s) [distance, medaille] Élimination, à 36.2 m, médaille « Shot Caller ».
- M02-C11 1:41 à 1:46 (5 s) [vie_basse, densite] Élimination, bouclier à 12 %.
- M02-C14 2:08 à 2:13 (5 s) [vie_basse] Élimination, bouclier à 9 %.
- M02-C31 4:37 à 4:42 (5 s) [medaille, densite] Médaille « From the Grave ».
- M02-C45 6:16 à 6:19 (3.2 s) [rapport_de_force, arme, moment_du_match] Élimination, 1 contre 2 à proximité, à l'arme « M41 SPNKr » (score serré).
- M02-C54 7:01 à 7:06 (5 s) [medaille, moment_du_match, densite] Médaille « Perfect » (score serré).

### Match 03 : terrain 157 x 81 m, Capture du drapeau, film du 2026-11-16 19:31

12 joueurs, 13:19, 105 candidats dont 14 pour le joueur actif. Mode : options.

Par signal (tous joueurs) : medaille 37, vie_basse 57, rapport_de_force 1, serie 10, distance 5, arme 5, objectif 36, moment_du_match 21, point_decisif 1, equipement 6, densite 20.

Joueur actif :

- M03-C08 1:05 à 1:10 (5 s) [objectif] Retour de drapeau.
- M03-C16 2:21 à 2:26 (5 s) [vie_basse] Élimination, bouclier à 0 %.
- M03-C20 2:44 à 2:49 (5 s) [vie_basse, densite] Élimination, bouclier à 0 %.
- M03-C26 3:29 à 3:34 (5 s) [vie_basse] Élimination, bouclier à 18 %.
- M03-C34 4:05 à 4:10 (5 s) [objectif] Élimination du porteur du drapeau.
- M03-C38 4:13 à 4:18 (5 s) [objectif] Retour de drapeau.
- M03-C41 4:47 à 4:51 (4 s) [objectif] Vol de drapeau.
- M03-C47 5:27 à 5:32 (5 s) [objectif, densite] Vol de drapeau.
- M03-C67 7:38 à 7:45 (7.1 s) [vie_basse, serie, medaille, densite] Série de 2 éliminations en 2.1 s, bouclier à 17 %, médailles « Double Kill », « Gunslinger ».
- M03-C78 9:25 à 12:08 (163.5 s) [objectif, moment_du_match] Long portage de drapeau sans capture (portage de 160.2 s) (dernière minute, prolongation).
- M03-C95 12:21 à 12:26 (5 s) [vie_basse, medaille, moment_du_match] Élimination, bouclier à 0 %, médaille « Boxer » (dernière minute, prolongation).
- M03-C99 12:34 à 12:39 (5 s) [medaille, objectif, moment_du_match] Élimination du porteur du drapeau, médaille « Stopped Short » (dernière minute, prolongation).
- M03-C102 12:40 à 12:45 (5 s) [vie_basse, medaille, objectif, moment_du_match, densite] Élimination avec élimination du porteur du drapeau, bouclier à 0 %, médaille « Stopped Short » (dernière minute, prolongation).
- M03-C103 12:47 à 12:52 (5 s) [medaille, objectif, moment_du_match] Retour de drapeau, médaille « Goal Line Stand » (dernière minute, prolongation).

### Match 04 : terrain 103 x 110 m, Bases, film du 2026-11-16 19:31

8 joueurs, 12:56, 192 candidats dont 22 pour le joueur actif. Mode : options.

Par signal (tous joueurs) : medaille 50, vie_basse 66, rapport_de_force 1, serie 15, distance 10, objectif 115, moment_du_match 76, equipement 10, densite 23.

Joueur actif :

- M04-C07 0:37 à 0:46 (9.1 s) [vie_basse, objectif, moment_du_match] Élimination avec prise de zone, bouclier à 15 % (dernière minute).
- M04-C10 0:53 à 1:03 (9.5 s) [serie, medaille, densite] Série de 2 éliminations en 4.5 s, médaille « Double Kill ».
- M04-C19 1:23 à 1:28 (5 s) [objectif] Prise de zone.
- M04-C29 2:00 à 2:05 (5 s) [objectif] Prise de zone.
- M04-C31 2:09 à 2:16 (7.5 s) [serie, medaille, densite] Série de 2 éliminations en 2.5 s, médailles « Gunslinger », « Double Kill », « Sneak King ».
- M04-C49 3:00 à 3:05 (5 s) [objectif] Prise de zone.
- M04-C53 3:07 à 3:17 (9.5 s) [serie, medaille, densite] Série de 2 éliminations en 4.8 s, médailles « Double Kill », « Killjoy ».
- M04-C62 3:46 à 3:51 (5 s) [objectif] Prise de zone.
- M04-C69 4:15 à 4:20 (5 s) [vie_basse] Élimination, bouclier à 239 %.
- M04-C76 4:38 à 4:43 (5 s) [objectif] Prise de zone.
- M04-C85 5:05 à 5:10 (5 s) [objectif] Zone sécurisée.
- M04-C93 5:35 à 5:40 (5.3 s) [vie_basse, medaille] Élimination, bouclier à 0 %, médailles « Boxer », « Bulltrue ».
- M04-C100 6:15 à 6:20 (5 s) [objectif] Prise de zone.
- M04-C114 7:23 à 7:28 (5 s) [distance, moment_du_match] Élimination, à 46.7 m (score serré).
- M04-C129 8:22 à 8:27 (5 s) [objectif, moment_du_match] Prise de zone (score serré).
- M04-C147 9:45 à 9:49 (4 s) [vie_basse, rapport_de_force, moment_du_match] Élimination, bouclier à 7 %, 1 contre 2 à proximité (score serré).
- M04-C156 10:09 à 10:14 (5 s) [equipement] Élimination, avec un équipement actif.
- M04-C162 10:32 à 10:37 (5 s) [equipement, moment_du_match] Élimination, avec un équipement actif (score serré).
- M04-C164 10:39 à 10:44 (5 s) [objectif, moment_du_match] Prise de zone (score serré).
- M04-C167 10:45 à 10:50 (5 s) [equipement, moment_du_match] Élimination, avec un équipement actif (score serré).
- M04-C170 10:53 à 11:03 (9.9 s) [objectif, vie_basse, equipement, moment_du_match] Élimination avec prise de zone, bouclier à 0 %, avec un équipement actif (score serré, fin de partie).
- M04-C183 11:44 à 11:49 (5 s) [objectif, moment_du_match] Prise de zone (score serré, fin de partie).

### Match 05 : terrain 96 x 149 m, Capture du drapeau, film du 2026-11-16 19:31

8 joueurs, 7:42, 58 candidats dont 9 pour le joueur actif. Mode : options.

Par signal (tous joueurs) : medaille 13, vie_basse 30, serie 4, distance 8, arme 8, objectif 18, moment_du_match 1, point_decisif 1, equipement 5, densite 17.

Joueur actif :

- M05-C09 1:20 à 1:25 (5 s) [vie_basse, medaille, densite] Élimination, bouclier à 0 %, médaille « Reversal ».
- M05-C17 2:19 à 2:24 (4.3 s) [vie_basse, objectif, densite] Élimination avec élimination du porteur du drapeau, bouclier à 21 %.
- M05-C22 2:44 à 2:50 (5.5 s) [arme, objectif, densite] Élimination avec retour de drapeau, à l'arme « M41 SPNKr ».
- M05-C35 4:02 à 4:07 (5 s) [equipement, medaille, densite] Élimination, avec un équipement actif, médailles « Gunslinger », « Perfect ».
- M05-C36 4:08 à 4:17 (8.6 s) [objectif, vie_basse, medaille] Élimination avec retour de drapeau, bouclier à 4 %, médailles « Reversal », « Last Shot ».
- M05-C48 5:54 à 5:59 (5 s) [vie_basse] Élimination, bouclier à 0 %.
- M05-C49 6:05 à 6:10 (5 s) [equipement] Élimination, avec un équipement actif.
- M05-C50 6:14 à 6:19 (5 s) [equipement] Élimination, avec un équipement actif.
- M05-C54 6:44 à 6:49 (5 s) [objectif] Retour de drapeau.

### Match 06 : terrain 109 x 109 m, Assassin, film du 2026-11-16 19:30

8 joueurs, 8:24, 65 candidats dont 6 pour le joueur actif. Mode : deduit (aucune option nommee, aucun point d'objectif).

Par signal (tous joueurs) : medaille 34, vie_basse 27, rapport_de_force 1, serie 9, distance 23, arme 10, moment_du_match 35, point_decisif 6, densite 10.

Joueur actif :

- M06-C04 0:37 à 0:42 (5 s) [vie_basse, arme] Élimination, bouclier à 0 %, à l'arme « M41 SPNKr ».
- M06-C10 1:07 à 1:12 (4.9 s) [distance, medaille, densite] Élimination, à 30.1 m, médaille « Shot Caller ».
- M06-C17 2:11 à 2:15 (3.5 s) [vie_basse, densite] Élimination, bouclier à 18 %.
- M06-C20 2:36 à 2:41 (5 s) [distance] Élimination, à 84.7 m.
- M06-C22 2:45 à 2:50 (5 s) [distance] Élimination, à 31.1 m.
- M06-C29 3:26 à 3:31 (5 s) [distance, medaille] Élimination, à 41.6 m, médaille « Marksman ».

### Match 07 : terrain 111 x 100 m, Assassin, film du 2026-11-16 19:30

8 joueurs, 10:33, 58 candidats dont 6 pour le joueur actif. Mode : options.

Par signal (tous joueurs) : medaille 20, vie_basse 36, rapport_de_force 3, serie 7, distance 8, arme 15, moment_du_match 15, point_decisif 1, equipement 7, densite 14.

Joueur actif :

- M07-C08 1:18 à 1:23 (5 s) [vie_basse] Élimination, bouclier à 0 %.
- M07-C35 6:37 à 6:42 (5 s) [vie_basse] Élimination, bouclier à 0 %.
- M07-C36 6:51 à 6:56 (5 s) [vie_basse, distance] Élimination, bouclier à 17 %, à 33.7 m.
- M07-C39 7:29 à 7:35 (6.1 s) [vie_basse, serie, medaille, densite] Série de 2 éliminations en 1.8 s, bouclier à 15 %, médaille « Double Kill ».
- M07-C43 8:07 à 8:10 (3 s) [vie_basse, rapport_de_force, equipement] Élimination, bouclier à 0 %, 1 contre 2 à proximité, avec un équipement actif.
- M07-C53 9:08 à 9:13 (5 s) [medaille, moment_du_match, densite] Médaille « Last Shot » (fin de partie).

### Match 08 : terrain 111 x 100 m, Assassin, film du 2026-11-16 19:30

12 joueurs, 8:45, 52 candidats dont 10 pour le joueur actif. Mode : deduit (aucune option nommee, aucun point d'objectif).

Par signal (tous joueurs) : medaille 27, vie_basse 20, rapport_de_force 1, serie 8, distance 14, arme 14, moment_du_match 7, point_decisif 1, equipement 3, densite 15.

Joueur actif :

- M08-C02 0:22 à 0:27 (5 s) [vie_basse, medaille] Élimination, bouclier à 0 %, médaille « Perfect ».
- M08-C07 1:49 à 1:54 (5 s) [distance] Élimination, à 30.1 m.
- M08-C10 2:13 à 2:18 (5 s) [vie_basse, equipement] Élimination, bouclier à 0 %, au grappin.
- M08-C14 2:45 à 2:50 (4.9 s) [vie_basse] Élimination, bouclier à 17 %.
- M08-C32 4:58 à 5:03 (5 s) [distance] Élimination, à 75.8 m.
- M08-C33 5:07 à 5:12 (5 s) [medaille] Médaille « Back Smack ».
- M08-C38 6:06 à 6:11 (5 s) [arme, medaille] Élimination, à l'arme « M41 SPNKr », médailles « From the Grave », « Off the Rack ».
- M08-C43 7:04 à 7:09 (5 s) [arme] Élimination, à l'arme « M41 SPNKr ».
- M08-C45 7:10 à 7:15 (5 s) [vie_basse, arme, densite] Élimination, bouclier à 0 %, à l'arme « M41 SPNKr ».
- M08-C49 8:08 à 8:17 (9 s) [serie, medaille, point_decisif, moment_du_match, densite] Série de 2 éliminations en 4 s qui est le dernier point du vainqueur, médailles « Double Kill », « Steaktacular », « Marksman » (fin de partie).

### Match 09 : terrain 147 x 95 m, Assassin, film du 2026-11-16 19:30

11 joueurs, 9:48, 69 candidats dont 7 pour le joueur actif. Mode : options.

Par signal (tous joueurs) : medaille 25, vie_basse 39, rapport_de_force 2, serie 10, distance 17, arme 14, moment_du_match 20, point_decisif 1, vehicule 8, densite 12.

Joueur actif :

- M09-C39 5:32 à 5:41 (8.5 s) [vehicule, serie, medaille] Série de 2 éliminations en 3.5 s, depuis un véhicule, médaille « Double Kill ».
- M09-C41 5:45 à 5:54 (9.8 s) [vehicule, serie, vie_basse, moment_du_match] Série de 2 éliminations en 5.1 s, bouclier à 7 %, depuis un véhicule (score serré).
- M09-C49 6:49 à 6:52 (3.1 s) [vie_basse, moment_du_match, densite] Élimination, bouclier à 0 % (score serré).
- M09-C56 7:45 à 7:50 (5 s) [vie_basse, moment_du_match, densite] Élimination, bouclier à 24 % (score serré).
- M09-C58 8:10 à 8:15 (5 s) [vie_basse, moment_du_match] Élimination, bouclier à 0 % (score serré, fin de partie).
- M09-C62 8:21 à 8:26 (5 s) [medaille, moment_du_match, densite] Médailles « Killjoy », « Gunslinger » (score serré, fin de partie).
- M09-C69 9:14 à 9:17 (3 s) [vie_basse, moment_du_match] Élimination, bouclier à 0 % (score serré, fin de partie).

### Match 10 : terrain 154 x 169 m, Assassin, film du 2026-11-16 19:30

8 joueurs, 7:47, 64 candidats dont 7 pour le joueur actif. Mode : options.

Par signal (tous joueurs) : medaille 33, vie_basse 14, serie 11, distance 22, arme 26, moment_du_match 11, point_decisif 1, equipement 13, densite 14.

Joueur actif :

- M10-C08 0:48 à 0:53 (5 s) [medaille] Médaille « Odin's Raven ».
- M10-C22 2:47 à 2:52 (5 s) [distance, arme] Élimination, à 32.4 m, à l'arme « M41 SPNKr ».
- M10-C24 2:57 à 3:08 (10.3 s) [arme, serie, medaille] Série de 2 éliminations en 5.3 s, à l'arme « M41 SPNKr », médaille « Yard Sale ».
- M10-C34 4:25 à 4:30 (5 s) [medaille, arme, equipement, densite] Élimination, à l'arme « Crémateur », avec un équipement actif, médaille « Yard Sale ».
- M10-C36 4:35 à 4:40 (5 s) [arme, equipement, medaille, densite] Élimination, à l'arme « S7 Sniper », avec un équipement actif, médaille « No Scope ».
- M10-C42 4:55 à 5:00 (5 s) [vie_basse] Élimination, bouclier à 0 %.
- M10-C51 6:22 à 6:27 (5 s) [vie_basse] Élimination, bouclier à 0 %.

### Match 11 : terrain 93 x 137 m, Assassin, film du 2026-11-16 19:30

8 joueurs, 8:09, 62 candidats dont 6 pour le joueur actif. Mode : options.

Par signal (tous joueurs) : medaille 31, vie_basse 16, rapport_de_force 11, serie 12, distance 15, arme 20, moment_du_match 33, point_decisif 1, equipement 21, densite 13.

Joueur actif :

- M11-C06 0:30 à 0:35 (5 s) [arme, medaille] Élimination, à l'arme « S7 Sniper », médailles « Snipe », « Guardian Angel ».
- M11-C13 1:25 à 1:30 (5 s) [distance, arme, medaille] Élimination, à 100 m, à l'arme « S7 Sniper », médaille « Counter-snipe ».
- M11-C36 5:08 à 5:12 (4 s) [rapport_de_force, arme, moment_du_match] Élimination, 2 contre 2 à proximité, à l'arme « Ravageur » (score serré).
- M11-C41 5:48 à 5:53 (5 s) [equipement, moment_du_match] Élimination, avec un équipement actif (score serré).
- M11-C50 6:32 à 6:37 (5 s) [rapport_de_force, moment_du_match] Élimination, 1 contre 3 à proximité (score serré).
- M11-C56 7:15 à 7:22 (7 s) [equipement, serie, medaille, moment_du_match, densite] Série de 2 éliminations en 2 s, avec un équipement actif, médailles « Double Kill », « Tag & Bag » (score serré, fin de partie).

### Match 12 : terrain 154 x 82 m, Assassin, film du 2026-11-16 19:30

9 joueurs, 6:45, 65 candidats dont 9 pour le joueur actif. Mode : options.

Par signal (tous joueurs) : medaille 27, vie_basse 18, rapport_de_force 4, serie 5, distance 14, arme 22, moment_du_match 25, point_decisif 4, equipement 15, densite 12.

Joueur actif :

- M12-C02 0:35 à 0:40 (5 s) [medaille] Médaille « Whiplash ».
- M12-C12 1:37 à 1:42 (5 s) [equipement, medaille] Élimination, avec un équipement actif, médaille « Killjoy ».
- M12-C28 2:45 à 2:50 (5 s) [arme] Élimination, à l'arme « Ravageur ».
- M12-C29 2:59 à 3:04 (5 s) [equipement] Élimination, avec un équipement actif.
- M12-C35 3:21 à 3:27 (6.1 s) [serie, medaille, densite] Série de 2 éliminations en 2.1 s, médaille « Double Kill ».
- M12-C54 5:16 à 5:21 (5 s) [equipement, moment_du_match] Élimination, avec un équipement actif (score serré).
- M12-C56 5:41 à 5:46 (5 s) [equipement] Élimination, avec un équipement actif.
- M12-C58 5:51 à 5:56 (5 s) [equipement, moment_du_match] Élimination, avec un équipement actif (fin de partie).
- M12-C61 6:02 à 6:07 (5 s) [vie_basse, equipement, medaille, moment_du_match, densite] Élimination, bouclier à 0 %, avec un équipement actif, médailles « Reversal », « Perfect » (fin de partie).

### Match 13 : terrain 162 x 169 m, Assassin, film du 2026-11-16 19:29

9 joueurs, 7:06, 60 candidats dont 6 pour le joueur actif. Mode : options.

Par signal (tous joueurs) : medaille 32, vie_basse 21, serie 10, distance 21, arme 19, moment_du_match 8, point_decisif 1, equipement 12, densite 11.

Joueur actif :

- M13-C10 1:01 à 1:06 (5 s) [arme, equipement] Élimination, à l'arme « Ravageur », avec un équipement actif.
- M13-C24 2:28 à 2:33 (5 s) [distance, arme, medaille] Élimination, à 38.5 m, à l'arme « S7 Sniper », médaille « No Scope ».
- M13-C26 2:41 à 2:51 (10.8 s) [distance, arme, serie, medaille, vie_basse] Série de 2 éliminations en 5.7 s, bouclier à 15 %, à 45 m, à l'arme « S7 Sniper », médailles « No Scope ».
- M13-C49 5:26 à 5:36 (10.1 s) [serie, vie_basse, arme] Série de 2 éliminations en 5 s, bouclier à 9 %, à l'arme « M41 SPNKr ».
- M13-C53 5:55 à 6:00 (5 s) [vie_basse, medaille, moment_du_match] Élimination, bouclier à 10 %, médaille « Killjoy » (fin de partie).
- M13-C55 6:10 à 6:21 (10.8 s) [serie, vie_basse, medaille, moment_du_match, densite] Série de 2 éliminations en 5.7 s, bouclier à 0 %, médaille « Reversal » (fin de partie).

### Match 14 : terrain 65 x 214 m, Assassin, film du 2026-11-16 19:29

8 joueurs, 8:46, 61 candidats dont 7 pour le joueur actif. Mode : options.

Par signal (tous joueurs) : medaille 29, vie_basse 31, rapport_de_force 2, serie 8, distance 21, arme 7, equipement 3, densite 16.

Joueur actif :

- M14-C12 1:39 à 1:44 (5 s) [distance] Élimination, à 31.7 m.
- M14-C19 2:44 à 2:48 (3.9 s) [distance, medaille, densite] Élimination, à 53.9 m, médaille « Yard Sale ».
- M14-C46 5:56 à 6:01 (5 s) [vie_basse] Élimination, bouclier à 0 %.
- M14-C50 6:48 à 6:56 (7.9 s) [serie, vie_basse, distance, medaille, densite] Série de 2 éliminations en 2.8 s, bouclier à 0 %, à 45.9 m, médaille « Double Kill ».
- M14-C57 7:47 à 7:52 (5 s) [distance, medaille, densite] Élimination, à 38.6 m, médaille « Killing Spree ».
- M14-C59 8:03 à 8:08 (5 s) [distance] Élimination, à 47.2 m.
- M14-C61 8:13 à 8:18 (5 s) [vie_basse, medaille] Élimination, bouclier à 7 %, médaille « Rifleman ».

### Match 15 : terrain 129 x 93 m, Assassin, film du 2026-11-16 19:29

11 joueurs, 8:40, 60 candidats dont 7 pour le joueur actif. Mode : options.

Par signal (tous joueurs) : medaille 28, vie_basse 30, serie 10, distance 14, arme 7, moment_du_match 16, point_decisif 1, equipement 8, densite 18.

Joueur actif :

- M15-C05 1:15 à 1:20 (5 s) [vie_basse] Élimination, bouclier à 9 %.
- M15-C07 1:31 à 1:36 (5 s) [vie_basse] Élimination, bouclier à 24 %.
- M15-C20 3:27 à 3:32 (5 s) [medaille, densite] Médaille « Killjoy ».
- M15-C23 3:40 à 3:45 (5 s) [medaille] Médaille « Killjoy ».
- M15-C28 4:24 à 4:29 (5 s) [vie_basse, medaille] Élimination, bouclier à 0 %, médailles « Reversal », « Perfect ».
- M15-C42 6:09 à 6:12 (3.3 s) [vie_basse] Élimination, bouclier à 4 %.
- M15-C54 7:18 à 7:29 (10.3 s) [serie, medaille, moment_du_match, densite] Série de 2 éliminations en 5.3 s, médailles « Gunslinger », « Perfect » (fin de partie).

### Match 16 : terrain 106 x 113 m, Capture du drapeau, film du 2026-11-16 19:29

10 joueurs, 12:51, 118 candidats dont 9 pour le joueur actif. Mode : options.

Par signal (tous joueurs) : medaille 38, vie_basse 45, rapport_de_force 3, serie 14, distance 7, arme 7, objectif 51, moment_du_match 13, point_decisif 1, equipement 7, densite 46.

Joueur actif :

- M16-C04 0:33 à 0:38 (5 s) [vie_basse] Élimination, bouclier à 0 %.
- M16-C15 1:52 à 1:57 (5 s) [objectif] Élimination du porteur du drapeau.
- M16-C23 2:31 à 2:36 (5 s) [arme] Élimination, à l'arme « SPNKr à combustible ».
- M16-C25 2:41 à 2:46 (5 s) [arme, objectif] Élimination avec élimination du porteur du drapeau, à l'arme « SPNKr à combustible ».
- M16-C53 6:24 à 6:31 (6.8 s) [objectif, arme, densite] Élimination avec retour de drapeau, à l'arme « SPNKr à combustible ».
- M16-C60 6:48 à 6:53 (5 s) [vie_basse, densite] Élimination, bouclier à 0 %.
- M16-C76 8:15 à 8:20 (5 s) [arme, densite] Élimination, à l'arme « SPNKr à combustible ».
- M16-C110 11:27 à 11:32 (5 s) [medaille, moment_du_match] Médaille « Gunslinger » (dernière minute).
- M16-C115 12:11 à 12:18 (7.3 s) [vie_basse, serie, moment_du_match, densite] Série de 2 éliminations en 2.3 s, bouclier à 0 % (dernière minute, prolongation).

### Match 17 : terrain 148 x 93 m, Capture du drapeau, film du 2026-11-16 19:29

9 joueurs, 11:13, 92 candidats dont 14 pour le joueur actif. Mode : options.

Par signal (tous joueurs) : medaille 40, vie_basse 39, rapport_de_force 2, serie 6, distance 10, arme 13, objectif 24, equipement 1, vehicule 5, densite 30.

Joueur actif :

- M17-C05 0:41 à 0:46 (5 s) [arme, objectif] Élimination avec élimination du porteur du drapeau, à l'arme « M41 SPNKr ».
- M17-C16 2:11 à 2:16 (5 s) [vie_basse, medaille] Élimination, bouclier à 7 %, médailles « Stick », « Reversal ».
- M17-C21 3:02 à 3:07 (5 s) [vie_basse, medaille, densite] Élimination, bouclier à 35 %, médaille « Reversal ».
- M17-C30 4:43 à 4:48 (5 s) [vie_basse, arme] Élimination, bouclier à 0 %, à l'arme « M41 SPNKr ».
- M17-C34 4:58 à 5:09 (10.5 s) [medaille, objectif] Capture de drapeau (portage de 0.7 s), médaille « Stick ».
- M17-C49 6:17 à 6:22 (5 s) [arme, vehicule] Élimination et destruction d'un véhicule (1 occupant éliminé), à l'arme « M41 SPNKr ».
- M17-C50 6:26 à 6:31 (5 s) [arme] Élimination, à l'arme « M41 SPNKr ».
- M17-C59 7:14 à 7:19 (5 s) [objectif] Retour de drapeau.
- M17-C61 7:30 à 7:35 (5 s) [vie_basse, medaille] Élimination, bouclier à 0 %, médaille « Reversal ».
- M17-C69 8:13 à 8:18 (5 s) [arme, medaille] Élimination, à l'arme « M41 SPNKr », médaille « Bomber ».
- M17-C75 9:12 à 9:16 (3.8 s) [vie_basse, medaille, densite] Élimination, bouclier à 0 %, médaille « Last Shot ».
- M17-C81 9:51 à 9:56 (5 s) [objectif] Retour de drapeau.
- M17-C85 10:23 à 10:28 (5 s) [distance, arme] Élimination, à 37.5 m, à l'arme « M41 SPNKr ».
- M17-C92 10:39 à 10:44 (5 s) [medaille, densite] Médaille « Steaktacular ».

### Match 18 : terrain 111 x 141 m, Assassin, film du 2026-11-16 19:29

8 joueurs, 11:05, 68 candidats dont 14 pour le joueur actif. Mode : options.

Par signal (tous joueurs) : medaille 30, vie_basse 11, rapport_de_force 2, serie 8, distance 31, arme 24, moment_du_match 11, point_decisif 1, equipement 21, densite 17.

Joueur actif :

- M18-C06 0:55 à 1:00 (5 s) [distance, arme, medaille] Élimination, à 51.8 m, à l'arme « S7 Sniper », médaille « Snipe ».
- M18-C11 1:34 à 1:39 (5 s) [arme, equipement, medaille] Élimination, à l'arme « S7 Sniper », avec un équipement actif, médaille « No Scope ».
- M18-C13 1:49 à 1:54 (5 s) [distance, arme, equipement, medaille] Élimination, à 54.8 m, à l'arme « S7 Sniper », avec un équipement actif, médaille « Snipe ».
- M18-C17 2:29 à 2:32 (3.4 s) [vie_basse, arme, medaille] Élimination, bouclier à 0 %, à l'arme « Ravageur », médaille « Reversal ».
- M18-C21 2:55 à 3:00 (5 s) [equipement] Élimination, avec un équipement actif.
- M18-C24 3:20 à 3:25 (5 s) [equipement] Élimination, avec un équipement actif.
- M18-C26 3:36 à 3:41 (5 s) [distance, arme] Élimination, à 53.4 m, à l'arme « M41 SPNKr ».
- M18-C27 3:50 à 3:55 (5 s) [arme, serie, medaille] Série de 2 éliminations en 0 s, à l'arme « M41 SPNKr », médailles « Double Kill », « Killing Spree ».
- M18-C32 4:28 à 4:33 (5 s) [arme] Élimination, à l'arme « M41 SPNKr ».
- M18-C38 4:57 à 5:02 (5 s) [distance, arme, medaille, densite] Élimination, à 60.7 m, à l'arme « S7 Sniper », médaille « Snipe ».
- M18-C41 5:22 à 5:27 (5 s) [distance, arme, medaille, densite] Élimination, à 42.2 m, à l'arme « S7 Sniper », médailles « Sharpshooter », « No Scope ».
- M18-C46 6:14 à 6:19 (5 s) [equipement] Élimination, avec un équipement actif.
- M18-C48 6:27 à 6:32 (5 s) [vie_basse, arme, equipement, medaille] Élimination, bouclier à 12 %, à l'arme « S7 Sniper », avec un équipement actif, médaille « No Scope ».
- M18-C53 7:41 à 7:46 (5 s) [rapport_de_force, densite] Élimination, 1 contre 2 à proximité.

### Match 19 : terrain 135 x 162 m, Assassin, film du 2026-11-16 19:29

9 joueurs, 8:54, 79 candidats dont 10 pour le joueur actif. Mode : options.

Par signal (tous joueurs) : medaille 39, vie_basse 22, serie 10, distance 13, arme 24, moment_du_match 40, point_decisif 4, equipement 28, densite 14.

Joueur actif :

- M19-C15 1:43 à 1:48 (5 s) [vie_basse, arme] Élimination, bouclier à 0 %, à l'arme « M41 SPNKr ».
- M19-C17 1:58 à 2:03 (5 s) [vie_basse, arme, medaille] Élimination, bouclier à 0 %, à l'arme « M41 SPNKr », médaille « Yard Sale ».
- M19-C19 2:04 à 2:09 (5 s) [vie_basse, arme] Élimination, bouclier à 0 %, à l'arme « M41 SPNKr ».
- M19-C27 2:50 à 2:56 (5 s) [medaille] Médaille « Yard Sale ».
- M19-C40 4:01 à 4:06 (5 s) [equipement, medaille, moment_du_match, densite] Élimination, avec un équipement actif, médaille « Yard Sale » (score serré).
- M19-C55 5:23 à 5:28 (5 s) [medaille, moment_du_match] Médailles « Killjoy », « Yard Sale » (score serré).
- M19-C64 6:28 à 6:33 (5 s) [medaille, moment_du_match] Médaille « Whiplash » (score serré).
- M19-C70 7:16 à 7:21 (5 s) [equipement, moment_du_match] Élimination, avec un équipement actif (score serré, fin de partie).
- M19-C76 7:48 à 7:53 (5 s) [arme, equipement, medaille, moment_du_match] Élimination, à l'arme « S7 Sniper », avec un équipement actif, médaille « No Scope » (score serré, fin de partie).
- M19-C78 8:02 à 8:07 (5 s) [arme, equipement, medaille, moment_du_match] Élimination, à l'arme « S7 Sniper », avec un équipement actif, médaille « No Scope » (score serré, fin de partie).

### Match 20 : terrain 134 x 161 m, Capture du drapeau, film du 2026-11-16 19:28

8 joueurs, 13:49, 89 candidats dont 10 pour le joueur actif. Mode : options.

Par signal (tous joueurs) : medaille 43, vie_basse 38, rapport_de_force 2, serie 16, distance 19, arme 11, objectif 22, moment_du_match 16, point_decisif 1, equipement 9, densite 17.

Joueur actif :

- M20-C09 1:01 à 1:06 (5 s) [objectif] Retour de drapeau.
- M20-C16 2:05 à 2:10 (5 s) [medaille, densite] Médaille « Off the Rack ».
- M20-C24 2:47 à 2:52 (5 s) [vie_basse] Élimination, bouclier à 0 %.
- M20-C30 3:19 à 3:24 (5 s) [vie_basse] Élimination, bouclier à 0 %.
- M20-C39 4:19 à 5:31 (72.2 s) [medaille, objectif] Long portage de drapeau sans capture (portage de 62.3 s), médaille « Sneak King ».
- M20-C55 7:56 à 8:01 (5 s) [medaille, densite] Médaille « Last Shot ».
- M20-C68 9:53 à 9:58 (5 s) [vie_basse, medaille] Élimination, bouclier à 0 %, médaille « Reversal ».
- M20-C80 11:48 à 11:53 (5 s) [medaille, moment_du_match] Médaille « Wingman » (dernière minute).
- M20-C85 12:50 à 13:00 (9.4 s) [serie, medaille, moment_du_match] Série de 2 éliminations en 4.4 s, médailles « Double Kill », « Gunslinger » (prolongation).
- M20-C89 13:16 à 13:21 (5 s) [objectif, point_decisif, moment_du_match] Capture de drapeau qui est le dernier point du vainqueur (prolongation).

### Match 21 : terrain 154 x 168 m, Assassin, film du 2026-11-16 19:28

9 joueurs, 9:02, 52 candidats dont 5 pour le joueur actif. Mode : options.

Par signal (tous joueurs) : medaille 20, vie_basse 37, rapport_de_force 2, serie 5, distance 8, arme 8, moment_du_match 28, point_decisif 2, densite 22.

Joueur actif :

- M21-C08 1:14 à 1:18 (4.9 s) [distance, densite] Élimination, à 30.9 m.
- M21-C22 4:00 à 4:05 (5 s) [distance] Élimination, à 32.8 m.
- M21-C31 5:37 à 5:42 (5 s) [medaille, moment_du_match, densite] Médaille « From the Grave » (score serré).
- M21-C35 6:20 à 6:25 (5 s) [point_decisif, moment_du_match, densite] Point celui qui change le meneur du score (score serré).
- M21-C38 6:52 à 6:57 (5 s) [vie_basse, moment_du_match] Élimination, bouclier à 0 % (score serré).

### Match 22 : terrain 109 x 122 m, Assassin, film du 2026-11-16 19:28

8 joueurs, 7:57, 58 candidats dont 3 pour le joueur actif. Mode : deduit (aucune option nommee, aucun point d'objectif).

Par signal (tous joueurs) : medaille 31, vie_basse 29, rapport_de_force 1, serie 13, distance 16, arme 11, moment_du_match 9, point_decisif 1, equipement 1, densite 17.

Joueur actif :

- M22-C20 3:04 à 3:09 (5 s) [vie_basse] Élimination, bouclier à 0 %.
- M22-C35 5:10 à 5:23 (12.5 s) [arme, serie, distance, medaille, vie_basse, densite] Série de 3 éliminations en 7.5 s, bouclier à 0 %, à 48 m, à l'arme « M41 SPNKr », médailles « Double Kill », « Triple Kill ».
- M22-C38 5:41 à 5:46 (5 s) [distance] Élimination, à 52.5 m.

### Match 23 : terrain 85 x 137 m, Bases, film du 2026-11-16 19:28

10 joueurs, 5:36, 56 candidats dont 6 pour le joueur actif. Mode : options.

Par signal (tous joueurs) : medaille 14, vie_basse 12, serie 3, distance 3, arme 3, objectif 36, moment_du_match 18, equipement 4, densite 10.

Joueur actif :

- M23-C17 1:06 à 1:11 (5 s) [objectif, densite] Prise de zone.
- M23-C20 1:14 à 1:19 (5 s) [distance, densite] Élimination, à 30 m.
- M23-C33 2:04 à 2:09 (5 s) [objectif] Prise de zone.
- M23-C44 3:40 à 3:45 (5 s) [objectif] Prise de zone.
- M23-C51 4:26 à 4:31 (5 s) [medaille, moment_du_match] Médaille « Perfect » (fin de partie).
- M23-C54 4:48 à 4:58 (9.9 s) [distance, medaille, objectif, moment_du_match, densite] Élimination avec prise de zone, à 52.6 m, médaille « Killing Spree » (fin de partie).

### Match 24 : terrain 140 x 91 m, Capture du drapeau, film du 2026-11-16 19:28

9 joueurs, 12:45, 107 candidats dont 15 pour le joueur actif. Mode : options.

Par signal (tous joueurs) : medaille 35, vie_basse 49, rapport_de_force 7, serie 14, distance 7, objectif 44, moment_du_match 15, point_decisif 1, equipement 9, densite 32.

Joueur actif :

- M24-C08 0:57 à 1:07 (10.7 s) [distance, serie, vie_basse] Série de 2 éliminations en 5.7 s, bouclier à 24 %, à 39.2 m.
- M24-C13 1:50 à 1:55 (5 s) [vie_basse] Élimination, bouclier à 0 %.
- M24-C33 3:42 à 3:47 (5 s) [objectif] Retour de drapeau.
- M24-C56 6:31 à 6:36 (5 s) [objectif, densite] Retour de drapeau.
- M24-C61 7:07 à 7:11 (4.4 s) [objectif, vie_basse] Élimination avec retour de drapeau, bouclier à 0 %.
- M24-C63 7:38 à 7:43 (5 s) [medaille] Médaille « Gunslinger ».
- M24-C69 8:02 à 8:07 (5 s) [vie_basse] Élimination, bouclier à 0 %.
- M24-C71 8:10 à 8:16 (6.8 s) [rapport_de_force, serie, medaille, objectif, vie_basse, densite] Série de 2 éliminations en 3.2 s avec élimination du porteur du drapeau, bouclier à 0 %, 1 contre 2 à proximité, médailles « Stopped Short », « Double Kill ».
- M24-C77 8:45 à 8:50 (5 s) [objectif] Vol de drapeau.
- M24-C85 9:37 à 9:42 (4.3 s) [vie_basse, medaille] Élimination, bouclier à 0 %, médaille « Boxer ».
- M24-C89 10:12 à 10:17 (5 s) [equipement, medaille, densite] Élimination, avec un équipement actif, médaille « Back Smack ».
- M24-C93 10:39 à 10:44 (5 s) [vie_basse] Élimination, bouclier à 24 %.
- M24-C96 11:20 à 11:25 (5 s) [medaille, moment_du_match] Médaille « Killjoy » (dernière minute).
- M24-C101 11:52 à 11:57 (5 s) [medaille, objectif, moment_du_match] Élimination du porteur du drapeau, médaille « Stopped Short » (dernière minute).
- M24-C107 12:32 à 12:37 (5 s) [objectif, moment_du_match] Retour de drapeau (dernière minute, prolongation).

### Match 25 : terrain 130 x 159 m, Assassin, film du 2026-11-16 19:28

12 joueurs, 9:22, 55 candidats dont 8 pour le joueur actif. Mode : options.

Par signal (tous joueurs) : medaille 31, vie_basse 21, serie 5, distance 22, arme 10, moment_du_match 10, point_decisif 1, equipement 2, densite 18.

Joueur actif :

- M25-C04 0:37 à 0:42 (5 s) [medaille] Médaille « Back Smack ».
- M25-C11 2:22 à 2:27 (5 s) [vie_basse, equipement] Élimination, bouclier à 0 %, avec un équipement actif.
- M25-C27 5:09 à 5:14 (5 s) [distance, densite] Élimination, à 54.5 m.
- M25-C35 6:28 à 6:33 (5 s) [vie_basse] Élimination, bouclier à 17 %.
- M25-C36 6:39 à 6:44 (5 s) [medaille] Médaille « Gunslinger ».
- M25-C46 8:07 à 8:12 (5 s) [medaille, moment_du_match] Médaille « Killing Spree » (fin de partie).
- M25-C49 8:25 à 8:29 (4 s) [vie_basse, moment_du_match, densite] Élimination, bouclier à 0 % (fin de partie).
- M25-C55 8:49 à 8:54 (5 s) [vie_basse, medaille, point_decisif, moment_du_match, densite] Élimination qui est le dernier point du vainqueur, bouclier à 0 %, médaille « Steaktacular » (fin de partie).

### Match 26 : terrain 96 x 118 m, Assassin, film du 2026-11-16 19:28

9 joueurs, 9:59, 63 candidats dont 6 pour le joueur actif. Mode : deduit (aucune option nommee, aucun point d'objectif).

Par signal (tous joueurs) : medaille 25, vie_basse 32, rapport_de_force 1, serie 8, distance 17, arme 3, moment_du_match 24, point_decisif 1, equipement 4, densite 12.

Joueur actif :

- M26-C03 0:16 à 0:19 (3.1 s) [vie_basse, distance] Élimination, bouclier à 0 %, à 44.5 m.
- M26-C23 2:55 à 3:00 (5 s) [vie_basse] Élimination, bouclier à 18 %.
- M26-C25 3:11 à 3:16 (5 s) [vie_basse] Élimination, bouclier à 0 %.
- M26-C30 4:05 à 4:10 (5 s) [medaille, moment_du_match] Médaille « Marksman » (score serré).
- M26-C53 7:42 à 7:47 (5 s) [vie_basse, moment_du_match] Élimination, bouclier à 0 % (fin de partie).
- M26-C56 8:15 à 8:20 (5 s) [equipement, moment_du_match, densite] Élimination, avec un équipement actif (fin de partie).

### Match 27 : terrain 96 x 178 m, Assassin, film du 2026-11-16 19:27

10 joueurs, 8:09, 49 candidats dont 5 pour le joueur actif. Mode : deduit (aucune option nommee, aucun point d'objectif).

Par signal (tous joueurs) : medaille 32, vie_basse 13, rapport_de_force 1, serie 3, distance 18, arme 7, moment_du_match 11, point_decisif 1, equipement 4, densite 17.

Joueur actif :

- M27-C11 2:04 à 2:09 (5 s) [medaille, densite] Médaille « Back Smack ».
- M27-C29 5:29 à 5:34 (5 s) [distance, medaille, densite] Élimination, à 93.3 m, médaille « Shot Caller ».
- M27-C39 6:53 à 6:58 (5 s) [medaille, moment_du_match, densite] Médaille « Marksman » (fin de partie).
- M27-C42 7:16 à 7:21 (5 s) [vie_basse, moment_du_match, densite] Élimination, bouclier à 0 % (fin de partie).
- M27-C49 7:35 à 7:40 (5 s) [medaille, moment_du_match, densite] Médaille « Steaktacular » (fin de partie).

### Match 28 : terrain 113 x 78 m, Assassin, film du 2026-11-16 19:27

8 joueurs, 9:47, 56 candidats dont 3 pour le joueur actif. Mode : options.

Par signal (tous joueurs) : medaille 27, vie_basse 37, rapport_de_force 1, serie 10, distance 11, arme 3, moment_du_match 33, point_decisif 8, densite 16.

Joueur actif :

- M28-C23 4:20 à 4:25 (5 s) [vie_basse, densite] Élimination, bouclier à 0 %.
- M28-C25 5:04 à 5:09 (5 s) [medaille, moment_du_match, densite] Médaille « Killjoy » (score serré).
- M28-C28 5:48 à 5:53 (5 s) [medaille, moment_du_match] Médaille « Gunslinger » (score serré).

### Match 29 : terrain 107 x 104 m, Assassin, film du 2026-11-16 19:27

10 joueurs, 7:08, 52 candidats dont 4 pour le joueur actif. Mode : deduit (aucune option nommee, aucun point d'objectif).

Par signal (tous joueurs) : medaille 26, vie_basse 17, rapport_de_force 3, serie 5, distance 17, moment_du_match 10, point_decisif 1, equipement 4, densite 7.

Joueur actif :

- M29-C04 0:27 à 0:32 (5 s) [vie_basse, equipement] Élimination, bouclier à 0 %, avec un équipement actif.
- M29-C17 2:49 à 2:54 (5 s) [distance] Élimination, à 34.3 m.
- M29-C23 3:51 à 3:56 (5 s) [distance, medaille] Élimination, à 30.6 m, médaille « Shot Caller ».
- M29-C39 5:35 à 5:38 (3 s) [vie_basse, medaille, densite] Élimination, bouclier à 0 %, médailles « Marksman », « Perfect ».

### Match 30 : terrain 74 x 88 m, Bases, film du 2026-11-16 19:27

10 joueurs, 10:58, 151 candidats dont 18 pour le joueur actif. Mode : options.

Par signal (tous joueurs) : medaille 40, vie_basse 59, rapport_de_force 1, serie 9, distance 11, arme 1, objectif 84, moment_du_match 53, equipement 6, densite 38.

Joueur actif :

- M30-C01 0:08 à 0:13 (5 s) [vie_basse, moment_du_match] Élimination, bouclier à 0 % (dernière minute).
- M30-C14 0:51 à 0:56 (5 s) [objectif, moment_du_match] Prise de zone (dernière minute).
- M30-C22 1:20 à 1:30 (10.2 s) [vie_basse, serie, medaille] Série de 2 éliminations en 5.1 s, bouclier à 0 %, médaille « Reversal ».
- M30-C31 1:59 à 2:04 (5 s) [objectif] Prise de zone.
- M30-C41 2:44 à 2:49 (5 s) [objectif] Prise de zone.
- M30-C52 3:24 à 3:29 (5 s) [objectif] Prise de zone.
- M30-C65 4:07 à 4:18 (11.7 s) [objectif, vie_basse, serie, medaille, densite] Série de 2 éliminations en 3.1 s avec prise de zone, bouclier à 0 %, médailles « Double Kill », « Perfect ».
- M30-C72 4:40 à 4:45 (5 s) [objectif] Prise de zone.
- M30-C79 5:19 à 5:24 (5 s) [objectif] Zone sécurisée.
- M30-C86 5:41 à 5:46 (5 s) [vie_basse, medaille] Élimination, bouclier à 17 %, médaille « Gunslinger ».
- M30-C97 6:37 à 6:41 (3.9 s) [vie_basse, serie, medaille, densite] Série de 2 éliminations en 0.2 s, bouclier à 0 %, médaille « Double Kill ».
- M30-C120 8:05 à 8:10 (5 s) [objectif, moment_du_match] Prise de zone (fin de partie).
- M30-C121 8:11 à 8:16 (5 s) [vie_basse, moment_du_match] Élimination, bouclier à 0 % (fin de partie).
- M30-C126 8:29 à 8:34 (5 s) [objectif, moment_du_match] Zone sécurisée (fin de partie).
- M30-C129 8:41 à 8:46 (5 s) [objectif, moment_du_match] Zone sécurisée (fin de partie).
- M30-C138 9:27 à 9:32 (5 s) [objectif, moment_du_match] Prise de zone (fin de partie).
- M30-C141 9:41 à 9:46 (5 s) [vie_basse, moment_du_match] Élimination, bouclier à 0 % (score serré, fin de partie).
- M30-C151 10:21 à 10:26 (5 s) [vie_basse, moment_du_match] Élimination, bouclier à 0 % (fin de partie).

