# Calibrage des modeles weekly.* de la refonte Ascension

Mesure du 2026-12-13 sur une copie de la base partagee Halo Infinite (lecture seule, aucun identifiant
de joueur dans ce document ; les joueurs sont comptes, jamais nommes).

## Regle

Pour chaque modele, la cible du palier "heroique" doit tomber dans la zone de portee D-19 pour le joueur
median de la copie : atteinte 3 a 12 fois sur ses 20 dernieres mesures. Les autres paliers suivent une
echelle strictement monotone (croissante pour "au moins", decroissante pour "au plus").

## Methode

- Par mesure : joueurs ayant au moins 10 matchs mesures (repli a 5 si moins de 3 joueurs), leurs 20
  derniers matchs mesures.
- "Atteintes sur 20" d'un joueur = part des matchs ou la valeur du match atteint la cible, ramenee a 20.
  Joueur median = mediane de cette valeur sur les joueurs.
- Les mesures du film n'existent que pour les matchs dont le film est lu ; un match sans film ne compte pas.
- Les cibles du catalogue portent sur la moyenne de 3 sessions ; la mesure par match sert ici d'approximation
  de cette moyenne (la moyenne lisse les valeurs : la portee reelle est plus resserree autour de la mediane).

## Resultats (atteintes sur 20 pour le joueur median, par palier normal / heroique / legendaire / mythique)

| Modele | Joueurs | Cibles avant | Atteintes avant | Cibles apres | Atteintes apres |
|---|---|---|---|---|---|
| mvp_share | 25 | 0.15 / 0.25 / 0.35 / 0.50 | 7.1 / 5.7 / 4.7 / 3.5 | 0.05 / 0.12 / 0.25 / 0.40 | 10 / 8 / 5.7 / 4.7 |
| flag_grabs_net | 4 | 1 / 2 / 3 / 5 | 18.5 / 14.8 / 10.5 / 6.6 | 2 / 3 / 4 / 5 | 14.8 / 10.5 / 7.1 / 6.6 |
| power_weapons_taken | 25 | 1.5 / 2.5 / 4 / 6 | 1.4 / 0 / 0 / 0 | 0.5 / 1 / 1.5 / 2 | 6 / 6 / 1.4 / 1.4 |
| power_kills_per_pickup | 5 | 0.8 / 1.2 / 1.8 / 2.5 | 13 / 6 / 6 / 5 | 0.75 / 1.25 / 2 / 3 | 13 / 6 / 6 / 4 |
| bonus_taken | 25 | 0.5 / 1 / 1.5 / 2.5 | 12 / 12 / 8 / 5.7 | 1 / 2 / 3 / 5 | 12 / 8 / 5.7 / 2.9 |
| bonus_kills | 25 | 1 / 2 / 3.5 / 5 | 9 / 6 / 2 / 1.4 | 1 / 2 / 3 / 4 | 9 / 6 / 4 / 2 |
| equipment_used_share | 11 | 0.50 / 0.65 / 0.80 / 0.90 | 13 / ~10 / 9.1 / 9 | 0.6 / 0.8 / 1.0 / 1.25 | 11 / 9.1 / 9 / 3.6 |
| near_teammate_time | 25 | 0.30 / 0.45 / 0.60 / 0.75 | 12 / 1.8 / 0 / 0 | 0.30 / 0.34 / 0.38 / 0.42 | 12 / 9.3 / 6 / 3 |
| teammate_distance (au plus, m) | 25 | 25 / 20 / 16 / 12 | 8 / 1.8 / 0 / 0 | 27 / 25 / 23 / 21 | 12.7 / 8 / 4 / 2.7 |
| damage_per_kill (au plus) | 54 | 320 / 290 / 260 / 230 | 8.9 / 5.5 / 2.8 / 1 | 340 / 320 / 300 / 280 | 11 / 8.9 / 6.1 / 4.3 |

Les valeurs "avant" des deux derniers modeles sont celles du premier jet (estimees), posees avec la
direction "au plus" ; les huit autres sont celles de la livraison des modeles du film.

## Distributions utiles

- teammate_distance : quantiles des matchs (m) p10 17.6, p25 21.2, p50 25.1, p75 29.2, p90 34.0.
- damage_per_kill : mediane des matchs 329 ; moyennes par joueur p10 / p50 / p90 = 286 / 373 / 543.

## Limites

- Echantillons petits : flag_grabs_net (4 joueurs) et power_kills_per_pickup (5) restent des estimations
  tenues par une mesure mince ; equipment_used_share (11 joueurs). A revoir quand la copie grossit.
- power_weapons_taken : valeurs entieres, la plupart des matchs a 0 ; l'echelle ne peut pas etre plus fine,
  et les paliers legendaire et mythique restent hors zone (1.4 sur 20) pour le joueur median : ils ne
  concernent que les joueurs qui prennent des armes de puissance.
- bonus_taken et bonus_kills : la valeur est discrete, deux cibles voisines donnent les memes atteintes ;
  l'echelle retenue prend un entier par palier.
- equipment_used_share : un rapport, pas une part. Il compte les charges consommees (ou poses de mur, ou
  activations de bonus) divisees par les equipements pris ; un equipement a plusieurs charges ou un depart
  avec equipement non compte comme prise fait depasser 1 (quantiles jusqu'a 4.77). Depuis le 2026-12-13 l'unite
  est `ratio` (affichage sans pourcentage), le libelle est « utilisations par equipement pris » et le plafond
  de 1 ne s'applique plus ; les cibles 0.6 / 0.8 / 1.0 / 1.25 restent calibrees sur ce rapport.
- La portee mesuree ici est par match ; la portee reelle du coach (D-19) se calcule sur les 20 dernieres
  unites du joueur et se verifie en production sur les vrais profils.
