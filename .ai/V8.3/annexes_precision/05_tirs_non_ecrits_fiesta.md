# 0.5 — Pourquoi le film compte moins de tirs que l'API en Fiesta (2026-12-06)

Agent Fable, lecture seule : 462 matchs Fiesta HI_1_13_0, 150 matchs classiques témoins. Le numéro de tir est lu dans les faits
du film (`<id8>.filmfacts.bin`), le document de rejeu ne le publie pas. Pièces relues par le pilote : `replay/document_hits.go`
(`compterLesTirs`, une numérotation par joueur) et `replay/document_numerotation.go` (`saut`) du décodeur v1.7.1, plus les
tables `05_*.txt`. L'API ne donne pas de tirs par arme : tout facteur « tirs API par unité » est une régression, donc déduit.
Exclus : 12 matchs Fiesta dont le film refuse le canal des munitions, 72 joueurs sur 5 123 dont le recalcul diffère du document.

## Le numéro de tir (vérifié)

- C'est un compteur par joueur sur 8 bits, qui continue d'une arme et d'une vie à l'autre.
- Il ne repart pas à chaque ramassage. L'écart avec l'API ne croît pas avec le nombre d'armes (`05_nb_armes.txt`).
- Les trous de lecture sont négligeables : 1 trame arrêtée sur 14,3 millions.
- Le Rayon de Sentinelle est numéroté, une unité par cartouche (96,1 % des intervalles), mais n'écrit aucun tir.
- 1,5 % de ses intervalles perdent un tour de 256 (`05_rayon.txt`).
- Le Marteau antigravité et l'Épée à énergie ne sont pas numérotés : 4 154 intervalles sur 4 420 contenant un coup de
  marteau ont un saut de 1.

## Bilan des tirs Fiesta (3 635 joueurs, 1 107 193 tirs à l'API)

| Poste | Part de l'API | Statut |
|---|---|---|
| Compte publié aujourd'hui (numérotation) | 62,7 % | vérifié |
| dont tirs écrits | 38,6 % | vérifié |
| Rayon perdu (avant le premier tir, après le dernier, tours de 256) | ≈ 5 % | vérifié |
| Marteau : ≈ 126 tirs API par jauge pleine, un coup consomme 0,107 de jauge, soit ≈ 13 par coup | ≈ 20 % | déduit (régression) |
| Calcineur : 6 projectiles par tir, le film en compte 1 | 3 à 5 % | déduit, cohérent avec le canon |
| Reste | 7 à 9 % | inexpliqué |

- La régression Fiesta a un R² de 0,77 et une constante de 48 tirs par joueur : le modèle n'est pas complet.
- Le témoin classique donne R² 0,93, une constante de 5, et 0,95 à 0,98 tir API par tir numéroté (MA40, BR75, Needler).
- Le classique donne un facteur marteau du même ordre (166 par jauge, 36 joueurs), sur un échantillon indépendant (déduit).
- Le marteau n'a pas de canon dans les tags (`07_canons_armes.tsv`, `nobarrel`).
- Reprise sur la piste du user (batterie), `05b_marteau_jauge.txt` : un coup consomme 10 % de la batterie (10 985 hausses lues
  sur 15 085 valent 0,10 pile ; les autres sont des lectures groupées ou des ramassages d'un marteau entamé). En ne gardant
  que ces coups propres, l'API compte 21,4 tirs par coup [20,3 ; 22,5], de 20,0 à 22,5 quel que soit le nombre de coups
  (744 joueurs à coups propres seulement). Le « 13 par coup » venait de la jauge totale, polluée par les ramassages.

## Ce que le film écrit, par arme (vérifié, `05_armes.txt`)

- Armes à chargeur : tirs écrits / cartouches consommées entre 1,00 et 1,02 (Needler, Sidekick, MA40, BR75, Commando, Sniper,
  Bulldog, Déchiqueteur). Disrupteur 1,11, Hydra 1,10, Crémateur 1,09, Fusil électrique 1,06, Calcineur 1,05.
- Les coups intermédiaires d'une pression sont tous écrits : BR75 96 % de groupes de 3, Carabine à impulsion 87 % de
  groupes de 5, Fusil électrique 89 % de groupes de 5 à 30 ms.
- Écart avec le canon : le Fusil électrique `9387A8B9` écrit 5 tirs par pression, son canon en donne 3.
- Le Ravageur écrit un tir par pression (99 %), son canon en donne 3. Ce que l'API compte n'est pas tranché.
- SPNKr : le canal des munitions sous-compte (chargeur de 2), pas de recoupement possible.
- En classique, le MA5K n'écrit que 69 % de ses tirs numérotés : c'est la numérotation qui le rattrape.

## La couverture basse est un artefact du rayon (vérifié)

- Parmi les 1 800 joueurs Fiesta à 50 cartouches de rayon ou plus, 84 % sont sous le seuil de 0,7.
- Leur couverture recalculée sans les sauts entre armes vaut 1,000 en médiane.
- Sans rayon (1 518 joueurs), la couverture médiane est 0,992 et 2 % sont sous 0,7.

## Le Needler est exact (vérifié)

- Tirs écrits = cartouches (1,003), cadence 83 ms (12/s du canon), 0,4 % de sauts différents de 1.
- Le rapport de 0,56 venait des mêmes joueurs : leur rayon et leur marteau n'écrivent aucun tir, et l'arme dominante se
  calcule sur les tirs écrits.

## Sources possibles du compte par arme

| Arme | Source dans le film | Statut |
|---|---|---|
| Armes à chargeur | Tirs écrits, par l'identifiant d'arme du tir | vérifié |
| Rayon de Sentinelle | Baisses du chargeur (canal des munitions) ; à défaut, sauts du numéro et rafales | vérifié |
| Calcineur | Tirs écrits × 6 (canon) | déduit |
| Marteau | Lectures de jauge = coups ; facteur API par coup inconnu | déduit |
| Armes à jauge (Pistolet à plasma, Carabine à impulsion, Fusil traqueur, Ravageur) | Tirs écrits ; tir chargé non distingué | partiel |
| Épée | Rien : la jauge ne baisse que sur une touche | effet API faible, mesuré |
