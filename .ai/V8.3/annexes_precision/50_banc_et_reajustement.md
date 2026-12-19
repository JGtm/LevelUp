# 5.0, 4.2, 4.3 — Mesure du banc et réajustement des touches (2026-12-06 et 07)

Banc : 762 matchs HI_1_13_0 (462 Fiesta, 300 classiques, graine 20261206) décodés un à un par la branche d'intégration du
décodeur, comparés à l'API par `diag-precision-film`. Réajustement : agent Sonnet, lecture seule ; tables relues par le pilote
(`refit/coefficients_proposes.tsv` du banc, dossier temporaire non versionné).

## Mesure de bout en bout (vérifié, joueurs à 30 tirs API ou plus)

| Joueurs à 3 points ou moins de l'API | Fiesta | Classique | Slayer classique |
|---|---|---|---|
| Avant le plan (parc entier, 20 tirs API ou plus) | 20,0 % | 82,3 % | 84,5 % |
| Bout en bout, banc | 70,5 % (3 804) | 89,3 % (2 441) | 90,7 % (841) |
| Erreur des touches seule (tirs API) | 75,9 % | 91,7 % | 93,5 % |
| Erreur des tirs seule (touches API) | 88,6 % | 94,5 % | 95,1 % |

Tirs film / API médians : Fiesta 0,99 [q10 0,93 ; q90 1,03] ; classique 1,01.

## Réajustement (découpage par match, ajustement / test)

- Méthode : moindres carrés non négatifs pondérés par 1/(tirs API)², intervalles par rééchantillonnage des matchs (300 tirages) ;
  un changement n'est retenu que si son intervalle exclut la valeur actuelle, sur au moins 100 joueurs, et si la validation
  croisée à 5 plis sur la moitié ajustement gagne au moins 0,3 point. L'agent a vu la moitié test dans ses premiers essais
  (règles fixées d'avance) ; le choix final s'est fait par validation croisée sur la moitié ajustement.
- Fiesta : tous les coefficients actuels sont dans leur intervalle (Rayon 1,082 ; Needler 0,901 ; Disrupteur direct 1,403 ;
  Marteau 0,784 ; secondaires du Crémateur 0,505). L'impact direct de roquette ajusté à 0,52 dégrade la validation croisée :
  rejeté.
- Objets de famille « other » : 0 [0 ; 0,03] au lieu de 1. Retenu. Les autres cibles (arme au sol, véhicule, Rayon, arme de
  véhicule, Calcineur) restent. Les caisses posées ne se distinguent pas dans le document.
- Tirs : une régression par arme ne généralise pas (-5,4 points sur le test). Seuls le Disrupteur (× 1,25) et le Fusil
  électrique (× 1,27) gagnent en validation croisée (+1,0 point) ; non retenus (D-15), gardés comme piste.

## Moitié test, objets « other » à 0 (vérifié)

| Mesure | Avant | Après |
|---|---|---|
| Fiesta, touches seules | 75,8 % | 76,6 % |
| Fiesta, bout en bout | 71,6 % | 71,9 % |
| Classique, touches seules | 90,9 % | 93,1 % |
| Classique, bout en bout | 88,2 % | 89,5 % |

## Où reste l'erreur en Fiesta

- Plafond avec des tirs exacts : 76,6 %. L'erreur des touches est une dispersion par joueur (q10 -2,9 points, médiane +0,3,
  q90 +3,7), pas un biais : un coefficient ne la corrige pas.
- Les joueurs sans arme à 50 % de leurs tirs (2 626) sont à 68,5 % et forment 73,6 % des joueurs hors tolérance.
- Le Disrupteur, les objets et véhicules et le Crémateur élèvent le taux hors tolérance (33 % contre 26 %).
- Décision du user (D-15) : la Fiesta s'affiche marquée approximative ; la cible reste ouverte.
