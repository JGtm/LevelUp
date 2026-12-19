# Temps forts : propositions à juger

Rédigé le 2026-11-30, en lecture seule. Synthèse des trois analyses de `axes/` et d'une simulation refaite
sur les 139 votes. Données de la page à juger : `propositions_page.json`. Matchs désignés par `Mxx`.
« vérifié » = chiffre relu dans un rapport ou recalculé ; « déduit » = raisonné, sans preuve.

## 1. Ce qui est supposé, et les limites

- Base : 57 « bon » sur 139 votes, soit 41 %. Tout taux se compare à ce chiffre. (vérifié)
- Petit échantillon : 12 matchs, un joueur. Les chiffres orientent, ils ne prouvent pas.
- Les 139 votes ne couvrent que 94 moments distincts : 42 moments ont été vus deux fois (page 1 et page 2).
  Sur ces 42, **14 ont reçu deux votes différents**, soit un sur trois. Le vote lui-même porte donc
  ce bruit, et aucune règle ne peut faire mieux. (vérifié, recalculé)
- Les moments votés viennent du détecteur v2, qui les a choisis en partie pour leurs médailles et leur
  distance. L'effet de ces deux signaux est donc gonflé. (déduit ; se vérifie en votant des moments tirés
  sans ces bonus)
- Seuils réglés sur ces mêmes votes, donc optimistes : la liste des 4 médailles « de réaction » écartées,
  les distances 30 m et 50 m, l'écart de score de 4 %, la montée d'action de 0,2, la rafale à 3 fois les
  dégâts moyens. Environ 40 signaux ont été essayés côté rythme : aucun ne tient seul une fois ce nombre
  d'essais pris en compte.

## 2. Propositions, classées

Effet = « N bon sur M » sur les votes. « Par match » = pour le joueur actif, mesuré sur les 30 matchs.

| Id | Proposition | Genre | Effet (base 41 %) | Par match | Exemple | Confiance |
|---|---|---|---|---|---|---|
| P1 | **Série** : au moins 2 éliminations rapprochées | type de moment (déjà lu) | 19 sur 20 (95 %) | 0,5 (avec médaille Double Kill) | M11 7:13 | solide |
| P2 | **Geste d'adresse** : médaille de style ou d'adresse, hors 4 médailles de réaction | type de moment | 21 sur 24 (88 %) | 1,6 | M10 4:22 | indicatif |
| P3 | **Tir lointain** : élimination à 50 m ou plus | type de moment (déjà lu) | 8 sur 8 | 0,4 | M27 5:27 | solide |
| P4 | **Tir de précision** : élimination au sniper, ou médaille de tir précis | type de moment | 11 sur 12 (92 %) | 0,8 | M11 1:24 | indicatif |
| P5 | **Geste d'objectif** : médaille de mode (porteur de drapeau arrêté, etc.) | type de moment | 6 sur 8 (75 %) ; « Interception » seule 4 sur 4 | 0,4 | M24 8:07 | indicatif |
| P6 | **Tir à 30 m ou plus** (seuil plus large que P3) | type de moment | 13 sur 17 (76 %) | 1,3 | M29 2:47 | indicatif |
| P7 | **Fin de temps en capture du drapeau** : acte dans la dernière minute de l'horloge ou en prolongation | type de moment | 3 sur 3, un seul match | 0,5 sur 4 matchs sur 30 | M24 11:51 | indicatif |
| P8 | **Clutch** : dans les 30 ou 60 dernières secondes d'une partie serrée, le joueur égalise, prend l'avantage ou marque le point de la victoire | type de moment | aucun vote (0 cas voté) | 0,07 (2 sur 30 matchs) | M19 8:05 | non mesurable |
| P9 | **Fin serrée marquée** : dernière minute, écart de 10 % ou moins, le joueur marque | étiquette | 3 bon, 4 moyen (43 %) | 0,4 (13 actes, 7 matchs) | M11 7:20 | indicatif |
| P10 | **Plafond du frag simple** : 1 élimination sans médaille, à moins de 30 m, sans sniper, ne fait jamais un moment seule | filtre | 9 sur 59 (15 %) | écarte la majorité des candidats | M30 10:21 | solide |
| P11 | **Médaille de cumul ou de réaction seule** ne fait pas un moment | filtre | 6 sur 25 (24 %) | 2,0 écartées | M08 6:04 | indicatif |
| P12 | **Écart très serré** : 2 points ou moins sur 50 au moment du coup | bonus de classement | 19 sur 34 (56 %) ; sans autre signal : 5 sur 14 moments | 3 | M12 5:16 | indicatif |
| P13 | **Rafale de dégâts** : 3 fois les dégâts d'une tranche moyenne, en 30 s | bonus de classement | 12 sur 14 (86 %), mais 10 sont des séries | 0,8 | M11 7:13 | indicatif |
| P14 | **Montée d'action** : le salon s'anime dans les 30 s d'avant | bonus de classement faible | 21 sur 41 (51 %) | 3 | M29 5:35 | indicatif |
| P15 | **Bouclier à zéro seul** | à écarter comme signal | 16 sur 40 (40 %) | 29 % des éliminations | - | solide |

Pourquoi ces niveaux de confiance :

- P1 et P3 : effet net, déjà lus par le détecteur ; le jeu confirme la série par sa médaille (13 sur 13).
- P2 : sans la liste des 4 réactions écartées (Back Smack, Reversal, From the Grave, Off the Rack), la
  règle tombe à 22 sur 31 (71 %). Cette liste a été écrite après lecture des votes.
- P4, P5, P7 : 12, 8 et 3 cas ; P5 et P7 reposent surtout sur le seul match M24. Indices, pas preuves.
- P8 : c'est la définition du user, mais elle ne tombe que 2 fois sur 30 matchs. Il faudrait environ 225
  matchs pour en voter 15. D'où la proposition de voter tout de suite les actes de P9 (section 6).
- P9 : n'améliore pas le taux de « bon ». À garder comme étiquette affichée (« fin serrée »), pas comme tri.
- P10 : effectif large (59), sens attendu. C'est la règle qui retire le plus de « moyen » et de « nul ».
- P12 à P14 : ne servent qu'à départager deux moments déjà retenus.

## 3. Combinaisons entre axes

Celles qui marchent :

- Série, ou geste, ou 50 m, ou sniper : 38 bon sur 42 (90 %), 67 % des « bon » trouvés. (vérifié)
- La même, plus 30 m, médaille de mode et fin de temps en capture du drapeau : 45 sur 53 (85 %), 79 % des
  « bon ». En moments distincts : 27 sur 31 (87 %). (vérifié, recalculé) C'est le socle du détecteur v3.
- Élimination isolée, écart de 3 éliminations ou moins, avec une médaille : 9 sur 12 (75 %), contre 36 %
  sans médaille. Le score serré renforce une médaille, pas un frag nu. (vérifié ; 12 cas)
- Sans médaille ni distance, l'écart très serré double le taux : 44 % contre 23 %. (vérifié ; 18 cas)
- Geste ET (30 m ou tir à la tête) : 12 sur 13, mais 21 % des « bon » seulement. (vérifié)

Celles qui n'ajoutent rien :

- Intensité locale ajoutée aux mêmes : 10 sur 10 avec, 22 sur 23 sans.
- Rafale de dégâts « après un creux » : 11 sur 11, mais ce sont 6 moments, dont 5 séries.
- Modèle qui additionne 5 signaux de rythme : ne tient pas sur un match laissé de côté.

## 4. Ce qui ne marche pas

- **Performance du joueur** : FDA à l'instant, rang dans le salon, cadence, part des frags de l'équipe, âge
  de la vie. Aucun ne sépare les votes une fois les séries retirées. (vérifié)
- **Note de performance du match** : elle va à l'envers (plus le match est mauvais, plus il a de « bon »).
- **Fin de partie seule** : 30 dernières secondes, 29 % de « bon » ; 60 dernières secondes, 31 %. Sous la base.
- **Sommet d'engagement ou d'intensité** : va à l'envers. Les « nul » sont dans les zones les plus chargées
  (8 des 14 « nul » sont dans le match de Bases M30, surtout des prises de zone).
- **Arme de pouvoir seule** : 2 sur 8. **Équipement actif** : 35 % contre 34 %. **Tir à la tête seul**,
  **arme rare**, **rareté chiffrée de la médaille** : écarts faibles.
- **Réponse à une série adverse, remontée, changement de meneur** : trop rares (3 à 16 cas). **Véhicules,
  grappin, poussée, destruction, épée, marteau** : non testables (moins de 5 cas, ou non lus).

## 5. Votes à rejuger

`propositions_page.json` liste 28 moments, une ligne chacun : les désaccords des trois rapports, sans
doublon, plus 4 moments votés deux fois avec deux avis différents que les rapports ne citaient pas.
Les plus nets : M26 2:55 et 3:11 (deux éliminations à 16 s d'écart, votées « nul » une par une, fortes
ensemble) ; M12 6:00 (médaille « Parfait », votée « moyen » puis « bon ») ; M24 0:57 (série avec un tir à
39 m, « moyen » puis « bon ») ; M30 0:51 (prise de zone votée « nul », plus forte montée d'action des 139).

## 6. Clutch à voter

13 actes de « fin serrée marquée » sur les 30 matchs, dont les deux clutchs stricts (M19 8:05 et M20
13:19). Le rapport de rythme en annonçait 14 : le recalcul sur ses sorties en trouve 13. (vérifié) Cinq
sont déjà couverts par un vote (M09 8:24 et 9:17, M11 7:18 et 7:20, M28 8:45) : ils restent dans la
liste pour être jugés comme clutch. Ce vote dira si P8 et P9 valent un type de moment.

## 7. Détecteur v3 proposé

**Ce qui fait un moment.** Un enchaînement du joueur devient un moment s'il porte au moins un de ces
signaux : série (P1), geste d'adresse (P2), tir à 30 m ou plus (P3, P6), tir de précision (P4), geste
d'objectif (P5), acte en fin de temps de capture du drapeau (P7), clutch (P8). Un frag simple, une
médaille de cumul, un bouclier à zéro ou une arme de pouvoir ne suffisent pas (P10, P11, P15).

**Comment les moments sont classés.** D'abord par signal : clutch, série, geste d'adresse et tir à 50 m,
puis geste d'objectif et fin de temps, puis tir à 30 m et sniper. Deux signaux s'additionnent. Les
égalités se départagent par l'écart très serré (P12), la rafale de dégâts (P13), la montée d'action (P14).
L'étiquette « fin serrée » (P9) s'affiche sans changer le rang.

**Combien par match.** Tous les moments qui passent la règle, 5 au plus, et aucun remplissage : un match
sans moment notable n'en affiche aucun. Sur les 12 matchs votés : de 0 à 5 moments, 2,6 en moyenne.
(vérifié sur les moments votés ; déduit pour les 30 matchs : 3 à 4, à mesurer en codant la règle)

**Taux attendus sur les votes.** (vérifié, recalculé)

| Mesure | v2 actuel | v3 sans remplissage | v3 complété à 3 par match |
|---|---|---|---|
| Part de « bon » parmi les moments retenus | 21 sur 36 (58 %) dans ses 3 premiers | 45 sur 53 votes (85 %) ; 27 sur 31 moments (87 %) | 26 sur 36 (72 %) |
| « Bon » retrouvés | - | 45 sur 57 votes (79 %) ; 27 sur 38 moments (71 %) | 26 sur 38 moments (68 %) |

- Seuil du plan (décision D-2) : 70 % de « bon » dans les 3 premiers, tenu (72 % à 87 %). 80 % des « bon »
  retrouvés : non tenu (71 % à 79 %).
- Les 11 moments « bon » manqués sont des éliminations simples sans signal. 7 d'entre eux ont reçu « moyen »
  ou « nul » à leur second vote. Ce manque tient donc surtout au bruit du vote. (vérifié)
- Ces taux sont un plafond : la règle a été écrite sur ces votes. Sur des matchs neufs, attendre moins
  (déduit : 70 à 80 % de « bon »). La preuve passe par un vote sur des matchs non vus.
- Un bon moment que ni la page 1 ni la page 2 n'a montré n'est compté nulle part.

## 8. Découverte pour l'app, hors périmètre

La prolongation de M24 n'est pas reconnue par LevelUp. `apps/go-api/internal/analysis/overtime.go:25` fixe
la marge à 40 s (`OvertimeMarginSeconds = 40`), et la ligne 46 ne déclare une prolongation qu'au-delà de
temps réglementaire + 40 s. (vérifié, code relu) Dans M24, capture du drapeau, le temps réglementaire
finit à 12:00 sur 1-1 et le match finit à 12:37 : 37 s de prolongation, sous la marge. (vérifié sur les
sorties de l'axe rythme ; l'effet à l'écran reste déduit, à vérifier sur la page du match) Le commentaire
du code assume déjà de manquer deux prolongations courtes (19 s et 24 s) pour éviter tout faux positif.
À noter au backlog, non traité ici.

## En bref

- Trois signaux portent presque tout : série, médaille de geste, tir lointain ou au sniper. La performance,
  l'intensité et la fin de partie seule ne séparent pas les votes.
- Détecteur v3 proposé : 85 % de « bon » sur les votes (v2 : 58 %), 79 % des « bon » retrouvés, 0 à 5
  moments par match. Chiffres optimistes : règle écrite sur ces mêmes 12 matchs.
- Un moment sur trois vu deux fois a reçu deux votes différents.

Décisions attendues :

- **Juger les propositions P1 à P15** : dire lesquelles deviennent des types de moment.
- **Rejuger les 28 moments** et **voter les 13 fins serrées** : cela tranche le clutch et mesure le bruit.
- **Choisir le nombre par match** : « 0 à 5 sans remplissage » (85 % de bon) ou « toujours 3 » (72 %).
- **Dire si le seuil de 80 % de « bon » retrouvés (D-2) se mesure après le nouveau vote.**

Attention : aucun vote sur des matchs neufs n'existe ; sans lui, les taux du v3 restent non confirmés.
