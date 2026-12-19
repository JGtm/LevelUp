# 0.8 — L'erreur des touches en Fiesta (2026-12-06)

Agent Fable, lecture seule ; contrôle relu par le pilote (`08_q3_controle.tsv`, `08_q4_ou_reste_l_erreur.tsv`). Périmètre :
HI_1_13_0, joueurs à 20 tirs API ou plus, même découpage ajustement / test par match qu'en 0.2 (Fiesta 3 828 joueurs dont
1 900 en test ; classique 6 133 dont 3 238). Les tirs de l'API servent de dénominateur pour isoler l'erreur des touches.

## Source nouvelle

Le rejeu ne publie pas les messages de dégât sur une cible qui n'est ni un joueur ni un bot (objet, véhicule). Ils ont été
relus dans les faits du film. Contrôle : 1 977 225 messages sur joueur ou bot réattribués, contre 1 970 772 dans les rejeux.

## Ce que l'API compte (vérifié, intervalles par rééchantillonnage des matchs, `08_q2_decomposition_type_cible.tsv`)

- Comptés : coup direct sur joueur, coéquipier, bot, victime déjà morte, doublons de coups directs du même instant.
- Une par victime et par instant : explosions (zone) et plombs (Bulldog, Mutilateur).
- Non comptés : dégâts sur soi, mêlée, épée, grenades, collisions, après la fin du match, dégât continu du Disrupteur,
  impact direct de roquette ou d'Hydra (la zone le compte déjà), explosions sur objet ou véhicule.
- Comptés en partie, selon la cible : tirs d'arme à main sur objet (0,73) ou véhicule (0,79), Rayon sur objet ou véhicule
  (0,79), arme de véhicule sur objet ou véhicule (0,56). Hétérogène d'un joueur à l'autre.
- Pas d'effet par match ni par joueur dans le résidu.

## Contrôle sur la moitié test (vérifié, `08_q3_controle.tsv`)

| Règle des touches | Fiesta | Classique | Slayer classique |
|---|---|---|---|
| Aujourd'hui (une par auteur, victime, trame) | 36,1 % | 77,3 % | 77,8 % |
| Règle de 0.2 | 64,1 % | 85,6 % | 88,2 % |
| Règle physique seule (comptée ou non, sans coefficient) | 63,9 % | 88,9 % | 91,9 % |
| Avec coefficients ajustés sur la moitié ajustement | 75,2 à 75,7 % | 91,8 à 92,2 % | 94,2 à 94,5 % |

- Chiffre prudent en Fiesta : 75,2 à 75,7 %. Le 76,2 % de l'agent a été arrondi en voyant aussi la moitié test.
- Le classique gagne avec la seule règle physique ; la Fiesta ne gagne qu'avec les coefficients ajustés.

## Coefficients ajustés (déduit, `08_q3_regle_coefficients.tsv`)

Rayon de Sentinelle de Fiesta 1,08 ; Fusil électrique 1,25 ; Needler 0,9 ; Disrupteur direct 1,4 et zone 0,7 (fragile) ;
Crémateur de Fiesta 1 par message + 0,8 par tir écrit ; flaque du Ravageur 0,4 ; Marteau sur joueur 0,8 ; objets et véhicules
de 0,5 à 0,9.

## Plafond (vérifié)

- Un modèle à 197 coefficients (un par effet et par cible) plafonne à 70 à 74 % en Fiesta sur le test.
- Les joueurs Fiesta dont peu de touches dépendent d'un coefficient sont à 83 % (part ajustée sous 10 %, 90 joueurs).
- Les plus mal servis sont ceux qui ont tiré au Disrupteur (66 à 68 %) et ceux qui ont tiré sur des objets ou des véhicules
  (64 à 68 %).
- Crémateur de Fiesta : l'API compte environ 2,3 tirs par tir écrit et 0,8 touche par tir écrit même sans message de dégât
  (déduit : projectiles secondaires absents du rejeu).

## Ce qui permettrait d'aller plus loin

- Publier dans le rejeu les messages hors joueur avec le type de la cible.
- Lire les projectiles secondaires du Crémateur et la variante d'arme de Fiesta.
- Un match de test contrôlé par arme (un joueur, une arme, une cible connue), comparé à l'API.
