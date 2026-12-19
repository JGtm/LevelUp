# Temps forts, axe rythme, engagement, intensité et clutch

Rédigé le 2026-11-30, lecture seule. Scripts et sorties : `axes/rythme/` (Node, `extraire.js` puis
`separation.js`, `complements.js`, `combinaisons.js`). Aucun identifiant de joueur ni de match : clés `Mxx`.
« vérifié » = mesuré par ces scripts ; « déduit » = raisonné, avec ce qui le vérifierait.

## 1. Base de la mesure

- 139 candidats votés (57 bon, 68 moyen, 14 nul ; taux de « bon » de base : 41 %), 12 matchs sur 30. (vérifié)
- 30 matchs : 21 Assassin, 6 Capture du drapeau (CTF), 3 Bases ; 329 enchaînements du joueur actif. (vérifié)
- Courbe d'engagement et intensité par tranches : celles de `detecteur_v2.js`, chargé en mémoire sans modification.
  Elles portent LevelUp : `temporal/engagement_curve.go:43` (fenêtre 90 s centrée, `engagement_score.go:32`, pas de
  10 s, `:36`), poids `engagement_calibration.go:32`, `narrative/intensity.go:43` et `:117`. (vérifié, lignes relues)
- Fin du match = le plus tardif entre la dernière horloge et le dernier point de score. Un acte « marque » si le
  score de l'équipe monte dans la demi-seconde. En Bases, une élimination ne marque pas (score par zones) ; en CTF
  seules les captures marquent. (vérifié)
- Aucune manche dans ces 30 matchs : une seule horloge, remise à zéro une fois (prolongation de M20). « Dernière
  minute d'une manche » se ramène donc à la dernière minute de la limite de temps, qui ne finit un match qu'en CTF
  (M03, M16, M20, M24). (vérifié)
- Biais à connaître. Les candidats viennent du détecteur v2, dont le score contient déjà fin serrée, intensité
  locale (15 points) et multiplicateur de moment. L'axe est donc partiellement pré-filtré : la séparation mesurée ici
  est plutôt un plancher. (déduit ; vérifiable en votant des moments tirés sans ces bonus)
- Marge d'erreur : avec 57 contre 82, une AUC entre 0,40 et 0,60 ne se distingue pas du hasard. Environ 40 signaux
  et seuils ont été essayés : un seuil « choisi au meilleur » est optimiste. (vérifié pour l'IC, déduit pour le biais)

## 2. Verdict clutch

Définition du user : dans les 30 dernières secondes ou la dernière minute, partie intense et serrée, l'actif marque
pour gagner ou pour retourner. Serré = écart d'au plus 10 % de l'objectif (5 sur 50 ; 1 sur 3 en CTF).

| Mesure sur les 30 matchs | 30 s | 60 s |
|---|---|---|
| Actes marquants de l'actif dans la fenêtre | 14 actes, 10 matchs | 33 actes, 16 matchs |
| ... et partie serrée avant l'acte | 6 actes, 5 matchs | 14 actes, 7 matchs |
| ... et l'acte égalise, prend l'avantage ou donne la victoire | **2 actes, 2 matchs** | **2 actes, 2 matchs** |

Les deux : M19 8:05 (48-49 devient 49-49, victoire 50-49 à 8:24) et M20 13:19 (prolongation CTF, 1-1 devient 2-1,
fin du match). (vérifié)

- **Trop rare pour juger.** Le clutch strict tombe à 2 sur 30 matchs (7 %, intervalle à 95 % : 2 % à 21 %).
  Aucun des 139 candidats votés n'en est un : la séparation sur les votes est donc impossible, pas nulle. (vérifié)
- Pour 15 clutchs stricts à voter, il faut environ 225 matchs ; pour 30 (marge d'environ 18 points sur le taux de
  « bon »), environ 450. (déduit : 15 ou 30 divisé par 0,067)
- Moins cher : voter tout de suite les 14 actes de « fin serrée marquée » (§5, proposition 2), dont les deux clutchs.
- Les moments des 30 dernières secondes sont notés plus bas que la moyenne : 4 bon, 9 moyen, 1 nul (29 % de bon) ;
  60 dernières secondes : 10, 19, 3 (31 %). Dernier tiers du match : 30 % de bon, tiers médian : 57 %. (vérifié)
- Prolongation : 3 matchs sur 30, tous CTF (M03, M20, M24). M24 (1-1 à 12:00, 2-1 à 12:37) n'est pas reconnu par
  `overtime.go:25` (marge de 40 s, ici 37 s). (vérifié sur les données, déduit pour l'effet en production)

## 3. Séparation des votes, signal par signal

AUC = chance qu'un « bon » ait une valeur plus haute qu'un autre vote (0,50 = aucune séparation). « Intra » = AUC
calculée dans chaque match seulement (retire l'effet du match). Médianes : bon / moyen / nul.

| Signal | Médianes | AUC [IC 95 %] | Intra | Seuil et touchés (bon/moyen/nul) |
|---|---|---|---|---|
| Montée d'action : action du lobby 30 s avant, moins les 60 s d'avant, sur le maximum | 0,02 / -0,10 / -0,02 | 0,61 [0,52-0,70] | 0,62 | >= 0,2 : 21/17/3 = 51 % |
| Saut de la courbe d'engagement vs minute précédente | 0,06 / -0,01 / 0,03 | 0,58 [0,48-0,68] | 0,60 | >= 0,04 : 33/26/7 = 50 % |
| Saut de densité sur 30 s (contient l'action du joueur) | 0,16 / 0,09 / 0,04 | 0,58 [0,48-0,69] | 0,57 | >= 0,5 : 17/9/2 = 61 % (n 28) |
| Intensité du match (évts par joueur et minute) | 2,38 / 2,05 / 3,05 | 0,58 [0,49-0,68] | 0,50 | match intense : 34/24/10 = 50 % |
| Engagement local (valeur de la courbe) | 1,94 / 1,85 / 2,55 | 0,54 | 0,47 | >= 2,5 : 21/15/7 = 49 % |
| Rang dans le match / part du maximum | 0,63 / 0,71 / 0,70 | 0,44 / 0,46 | 0,47 | >= 0,9 : 11/14/0 = 44 % |
| Écart de score (part de l'objectif), plus petit = mieux | 0,14 / 0,14 / 0,10 | 0,47 [0,37-0,57] | 0,52 | <= 4 % : 19/12/3 = 56 % (n 34) |
| Dernières 30 s / 60 s / 120 s | - | 0,47 / 0,45 / 0,45 | 0,49 | 4/9/1 ; 10/19/3 ; 16/28/4 : sous la base |
| Réponse de l'actif après une série adverse (60 s) | - | 0,46 | 0,46 | 4/10/2 = 25 % (inverse) |
| Série adverse seule >= 10 % de l'objectif | - | - | - | 6/3/1 = 60 % (n 10) |
| Retournement dans le moment (égalise, prend l'avantage) | - | 0,52 | 0,51 | 3/1/0 (4 candidats) |
| Remontée d'au moins 10 % de l'objectif | - | 0,50 | 0,49 | 2/3/0 (5 candidats) |
| Changement de meneur dans la fenêtre | - | 0,50 | 0,49 | 1/1/1 (3 candidats) |
| Au moins 3 changements de meneur dans le match | 2 / 0 / 3 | 0,53 | 0,50 | 22/15/9 = 48 % (9 matchs) |
| Prolongation | - | - | - | 1/0/0 |
| Dernière minute chronométrée (CTF) | - | - | - | 3/0/0, tous M24 |
| Durée de la fenêtre (contrôle) | 7,5 / 5,0 / 5,0 s | 0,61 | 0,63 | >= 5 s : 39 bon sur 73 touchés = 53 % |

Colonne de droite : « bon » / « moyen » / « nul » touchés. Probabilité unilatérale d'un tel taux de « bon » si le
seuil était sans effet (base 41 %) : écart <= 4 % : 0,06 ; saut de densité >= 0,5 : 0,03 ; montée >= 0,2 : 0,12 ;
match intense : 0,08 ; tiers médian du match (28 bon sur 49) : 0,02 ; les trois moments de M24 : 0,07. Avec une
quarantaine d'essais, aucun ne tient une fois corrigé ; ils restent des pistes. (vérifié)
Contrôle de durée : la montée garde 0,68 sur les fenêtres courtes mais 0,53 sur les longues. (vérifié)

## 4. Combinaisons essayées

Bon / moyen / nul, part de « bon », et part hors règle.

| Combinaison | Résultat |
|---|---|
| A. écart <= 10 % ET montée >= 0,1 | 12/11/4 = 44 % contre 40 % (n 27) : rien |
| B. écart <= 4 % ET montée >= 0 | 11/5/1 = 65 % contre 38 % (n 17) |
| C. tiers médian ET écart <= 10 % | 5/7/2 = 36 % (n 14) : pire |
| D. montée >= 0,2 ET saut de densité >= 0,2 | 13/9/2 = 54 % contre 38 % (n 24) |
| F. tiers médian ET montée >= 0,1 | 10/5/1 = 63 % contre 38 % (n 16) |
| Modèle linéaire sur 5 signaux de rythme, un match laissé de côté | AUC 0,46 : ne généralise pas |
| Même modèle + durée + intensité du match | AUC 0,57 : un peu, par la durée |
| Autre axe : distance seule | 9/4/0 = 69 % (n 13) |
| Autre axe : médaille rare ou de style seule | 33/15/1 = 67 % contre 27 % (n 49) |
| Autre axe : distance OU médaille | 38/18/1 = 67 % (n 57) |
| ... et montée >= 0,1 / sinon | 18/6/1 = 72 % (n 25) / 20/12/0 = 63 % (n 32) |
| ... et tiers médian / hors tiers médian | 18/6/0 = 75 % (n 24) / 61 % (n 33) |
| Sans distance ni médaille (base : 19/50/13 = 23 %) | écart <= 4 % : 8/8/2 = 44 % (n 18) ; tiers médian : 40 % ; montée >= 0,1 : 31 % |
| Vie basse (bouclier à 0) seule | 16/17/7 = 40 % : ne sépare pas |

Lecture. Distance et médaille dominent (67 % contre 23 %) ; le rythme n'y ajoute qu'environ 5 à 10 points (AUC de la
montée dans ce sous-ensemble : 0,57). Sa place utile est là où il n'y a ni médaille ni distance : un écart très
serré y passe de 23 % à 44 %. L'effet « médaille » est en partie circulaire (le détecteur a retenu ces moments à cause
d'elle). (vérifié pour les nombres, déduit pour la circularité)

## 5. Propositions (6 au plus)

1. **Retournement final.** Dans les 30 dernières secondes (60 s en variante), partie à 10 % d'écart ou moins,
   l'actif égalise, prend l'avantage ou marque le point de la victoire. Séparation : non mesurable (0 candidat voté).
   Attendu : 0,07 par match (2 sur 30). Exemples : M19 8:05, élimination qui fait 49-49 ; M20 13:19, capture en
   prolongation (1-1 devient 2-1). Valeur : déduite, c'est la définition du user.
2. **Fin serrée marquée.** Dernière minute, écart de 10 % ou moins, l'actif marque. Votes : 3 bon, 4 moyen (43 %
   contre 41 % : aucune séparation), donc à garder comme étiquette voulue, pas comme filtre. Attendu : 0,5 par match,
   concentré sur 7 matchs. Exemple : M11 7:18 et 7:20 (43-39 devient 44-39, puis 44-40 devient 45-40 ; le candidat
   7:13 à 7:24 est noté « bon »). Partie très serrée en fin, déjà bien notée : 6 bon, 4 moyen, 0 nul sur 10.
3. **Fin de temps réglementaire en CTF.** Dernière minute de l'horloge ou prolongation. 3 candidats, 3 « bon », tous
   M24 (p = 0,07, un seul match) : indice, pas preuve. Attendu : 0,5 enchaînement par match, sur 4 matchs sur 30.
   Exemple : M24 11:51, élimination du porteur du drapeau à 5 s de la fin, partie à 1-1 ; M24 12:32, retour de
   drapeau en prolongation.
4. **Écart très serré.** Écart de 4 % de l'objectif ou moins (2 points sur 50) au moment du coup : 19 bon, 12 moyen,
   3 nul = 56 % (n 34), p = 0,06 ; hors médaille et distance : 44 % contre 23 %. Attendu : 3 par match, sur 23 matchs.
   Exemple : M12 5:16, élimination à 4 % d'écart.
5. **Montée d'action.** Le lobby s'est animé dans les 30 s avant (montée >= 0,2) : 21 bon, 17 moyen, 3 nul = 51 %,
   AUC 0,61 et 0,62 en intra-match ; 63 % dans le tiers médian avec montée >= 0,1 (n 16). Attendu : 3 par match.
   Exemple : M29 5:35, élimination avec bouclier à 0 % et deux médailles (montée 0,76), notée « bon ».
6. **Poids de match intense** (pas une règle). Intensité du match au-dessus de la médiane : 50 % contre 41 %, mais
   0,50 en intra-match : cela trie les matchs, pas les instants. Attendu : 15 matchs sur 30.

## 6. Ce qui ne sépare pas

- Être dans les 30 ou 60 dernières secondes, seul : moins bien noté que la base (29 % et 31 %).
- Le sommet d'engagement : rang, part du maximum, valeur absolue vont à l'inverse (AUC 0,44 à 0,46) ; les « nul »
  sont dans les zones plus chargées (engagement médian 2,55 contre 1,94). Huit « nul » sur 14 sont dans le match de
  Bases M30, dont six prises ou sécurisations de zone, où l'action est dense. (vérifié)
- Réponse à une série adverse (25 %, inverse), remontée, changement de meneur, prolongation : trop rares ou nuls.
- Intensité par tranche (0,49), vie basse seule (40 %), modèle linéaire de rythme (0,46 hors match).

## 7. Désaccords avec les votes, à rejuger

Les stats de rythme sont faibles : elles ne désignent « nettement » qu'un cas parmi les 14 « nul ». Rang stat =
position de 0 à 100 % sur le modèle de rythme, un match laissé de côté (100 % = le mieux noté).

**Notés « nul » que la stat place haut**
- M30-C14, 0:51, prise de zone : rang 100 %, la plus forte montée des 139 (0,74), saut d'engagement 0,52. Le plus net.
- M10-C08, 0:48, médaille « Odin's Raven » : rang 88 %, écart 2 %, montée 0,26.
- M26-C23, 2:55, élimination bouclier à 18 % : rang 86 %, écart 8 %, montée 0,31.
- M28-C23, 4:20 (rang 67 %, écart 2 %), M08-C14, 2:45 (66 %), M26-C25, 3:11 (64 %) : plus faibles.
- Cohérents avec le « nul » : M30-C151, 10:21, élimination à 1 s de la fin en Bases (rang 15 %) ; M30-C31 (17 %).

**Notés « bon » que la stat place bas**
- M08-C49, 8:08, dernier point du vainqueur, 2 éliminations et 3 médailles : rang 1 %, partie déjà jouée (écart 46 %).
- M30-C97 et M30-C04, 6:37, double élimination en 0,2 s : rangs 1 % et 2 % (écart 28 à 30 %, action en baisse).
- M11-C01 et M11-C56, 7:13 à 7:24, partie à 8 % d'écart à 37 s de la fin : rang 4 %. Le rythme baisse, mais ce sont
  des clutchs probables ; la règle « fin serrée » les retrouve, pas le rythme.
- M12-C54, 5:16, équipement actif à 4 % d'écart : rang 9 %.

Les cinq quintiles du modèle sont plats (bon : 14, 7, 14, 14, 8 sur 27 à 28 chacun), donc ces écarts ne prouvent
rien. Pour trancher : refaire voter ces 5 « nul » et ces 6 « bon » sans les descriptions du détecteur. (déduit)

## 8. Suite proposée

1. Voter les 14 actes de fin serrée marquée (dont M19 8:05 et M20 13:19), puis les moments de M24 en fin de partie.
2. Garder les propositions 1 à 3 comme types voulus par le user, et 4 à 5 comme poids de score : seuil écart <= 4 %
   et montée >= 0,2, à revalider sur des matchs neufs (les seuils ont été choisis sur ces votes).
3. Revoir la marge de prolongation de 40 s (`overtime.go:25`) : une vraie prolongation CTF de 37 s passe sous le seuil.
