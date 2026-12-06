# 0.2 — Comment l'API compte tirs et touches, arme par arme (2026-12-06)

Agent Fable, lecture seule, sur la sortie de `diag-precision-film` (1 457 rejeux) et les documents bruts. Ajustement sur la
moitié des matchs, test sur l'autre moitié, intervalles par 200 rééchantillonnages des matchs. Tables :
`02_tirs_k_par_arme.tsv` (k par arme, sept variantes), `02_touches_h_par_effet.tsv`, `02_controle.tsv`,
`02_fin_de_manche.txt`, `02_marteau_fiesta.txt`, `02_marteau_classique.txt`. Fin de manche et Marteau relus par le pilote.

## Tirs (vérifié par la mesure)

- **L'API compte par projectile sorti du canon**, jamais par pression : Calcineur k = 6,63 (canon : 6 projectiles par tir),
  BR75 1,17 et Carabine à impulsion 1,15 (rafales de 3 et 5 coups écrits un par un).
- **Rayon de Sentinelle** : aucun tir écrit ; l'API compte 59,6 tirs par seconde de rafale (canon : 60/s ; 2 170 joueurs).
  358 joueurs l'ont tenu sans rafale lue. La numérotation `shots` compte déjà le Rayon (~48/s).
- **Marteau antigravité** : l'API lui compte beaucoup de tirs (excès de 25 à 30 par baisse de jauge en Fiesta, ~12 en
  classique), le document n'en écrit aucun ; 3 323 des 3 828 joueurs Fiesta l'ont eu en main. Inexpliqué.
- **Fin de manche** (Slayer classique, une manche) : coefficient des tirs écrits après la fin −1,09 (−1,26 à −0,91) ;
  l'API ne les compte pas. En CTF et KOTH, la dernière sortie de l'état « en jeu » n'est pas la fin du match (déduit).
- Sans raison physique établie : Déchiqueteur 3,91, Crémateur 2,32, Disrupteur 1,40, Fusil électrique 1,40, deux armes
  sans libellé (`11725dc4`, `0042678e`) vers 10. Déduit : variantes Fiesta à plusieurs projectiles, que le document ne
  distingue pas (il écrit toutes les armes en variante « default »).

## Touches (vérifié par la mesure)

- **L'API compte un message de dégât par touche**, pas une touche par (auteur, victime, trame) : sans coefficient, le biais
  médian passe de −12 à −2,8 touches en Fiesta et de −1 à 0 en classique (deux balles dans la même trame).
- Exceptions : Bulldog une touche par tir (pas par plomb) ; dégât continu du Disrupteur (`7e6a7461`) non compté ; flaque du
  Ravageur (`1ed34604`) probablement pas ; Épée et grenades non comptées ; Marteau compté (0,83).
- Non tranché : zone du Disrupteur (`eea85c26`, arrive avec le coup direct), Needler (0,92 par message, 1,02 par tir),
  Fusil électrique (1,34, inexpliqué), Crémateur (1,33).

## Contrôle sur les matchs de test (joueurs à 3 points ou moins de l'API)

| Modèle | Fiesta (1 900) | Classique (3 238) |
|---|---|---|
| Aujourd'hui | 27,4 % | 75,4 % |
| k et h ajustés | 47,2 % | 73,3 % |
| Tirs de l'API + règle de touches proposée | 64,1 % | 85,4 % |

En classique, les k par arme dégradent le résultat : y garder la numérotation et ne changer que la règle des touches. En
Fiesta, le plafond tient au Marteau, aux rafales de Rayon non lues et aux variantes non distinguées.
