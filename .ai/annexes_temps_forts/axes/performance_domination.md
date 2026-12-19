# Temps forts : axe performance et domination

Rédigé le 2026-11-30, en lecture seule. Scripts et sorties : `.ai/annexes_temps_forts/axes/performance/`
(`lib_perf.js`, `analyse_performance.js`, `complement.js`, `combinaisons.js`, `signaux_votes.json`,
`population_frags.json`, `resultats*.json`, `perf_par_match.json`). Les matchs sont désignés par leur clé `Mxx`.

## Conclusion en cinq lignes

- Presque rien de cet axe ne sépare les votes une fois qu'on retire l'effet « série de frags ». Sur les 139 votes, les 19
  séries (2 frags) sont 18 fois « bon » ; les 120 autres moments sont « bon » 39 fois sur 120 (33 %). (vérifié)
- Ce qui paraît fort (dégâts en 30 s, FDA sur 30 s) est la série vue autrement : sur les frags isolés, l'AUC tombe à 0,49 et 0,47. (vérifié)
- Un seul signal de l'axe tient sur les frags isolés : « match serré » (écart d'équipe de 3 frags ou moins), 49 % de « bon » contre 33 %. Fragile. (vérifié)
- Les votes ne sont pas pris pour vrais (consigne du 2026-11-30) : section « Désaccords » plus bas.
- Aucune proposition de cet axe n'est un nouveau genre de moment. Ce sont des bonus de classement.

## 1. Méthode

- Joueur actif = le seul xuid présent dans les 30 rosters. Instant T d'un moment = dernier frag du joueur dans la fenêtre du
  candidat (sinon la fin de fenêtre) ; début = début du candidat. Les 139 votes visent tous le joueur actif (vérifié : 79 v1 « Joueur actif »).
- FDA à l'instant = frags + assistances/3 − morts, comptés du coup d'envoi à T (même formule que `analysis/indicators.go:38`
  `AggregateKDA`, pour un match). Assistances : actions de score `assistPersonalScore`, égales au compte de l'API sur M24 et M30 (75 et 55, vérifié).
  Morts : éliminations où le joueur est la victime, plus morts neutres. Vies = morts + 1 sur 30 matchs sur 30 (vérifié).
- Avance d'équipe = frags de mon équipe − frags adverses (`analysis/comeback.go:79` `BuildScoreSnapshots`, `:258` `playerLead` ;
  pas de 30 s de `analysis/tug_of_war.go:13`). Cadence par minute : somme sur somme des minutes (`analysis/pooled_per_minute.go:15`).
- Dégâts infligés = bouclier + corps des événements `damage` du joueur (identique à `shotStats.damageDealt` sur 15 matchs sur 30, écart de 1 à 13 % sur les autres).
- Note de performance : elle existe, mais par MATCH seulement (0 à 100, rang percentile sur les 50 derniers matchs de la même chaîne,
  `sync/performance.go:194,213` ; stockée dans `player_match_enrichment_latest`). Lue en lecture seule pour les 30 matchs
  (serveur arrêté, vérifié). Pas de note par instant. L'indicateur de dominance de LevelUp (`comeback.go:116`) est aussi par match.
- Statistiques : AUC « bon contre le reste » (0,5 = aucun pouvoir), intervalle à 90 % par rééchantillonnage des 12 matchs,
  seuil qui maximise (taux de « bon » capté − taux des autres), puis tir sur 330 frags du joueur actif dans 30 matchs
  (11 par match) : un frag = un instant, instants à moins de 10 s fondus.
- « Frag isolé » = moment sans série : 0 ou 1 frag du joueur dans la fenêtre (120 votes, dont 15 sans frag : prises de zone, retours de drapeau, médailles).
- Limites : 12 matchs, 14 « nul » dont 8 dans M30, 60 votes v1/v2 de version incertaine, et les 139 votes ne sont que 95 moments distincts
  (la v1 et la v2 proposent souvent le même). Les conclusions sont les mêmes sur les 95 moments fondus. (vérifié)

## 2. Signal par signal (médianes bon / moyen / nul ; AUC bon contre reste)

| Signal | Médianes | AUC [IC 90 %] | Frags isolés (AUC) | Lecture |
|---|---|---|---|---|
| FDA courant avant le moment | -1,0 / -0,3 / +0,2 | 0,41 [0,33 ; 0,51] | 0,49 | ne sépare pas |
| FDA courant à T (avec le moment) | 0,3 / 0,3 / 0,7 | 0,46 | 0,50 | ne sépare pas |
| Rang FDA dans le salon, avant | 6 / 5 / 5 | 0,57 | 0,48 | ne sépare pas |
| Variation FDA sur 30 s (avec le moment) | 1,0 / 1,0 / 0,7 | 0,59 [0,51 ; 0,68] | 0,47 | reflet des séries |
| Variation FDA sur 60 s, avant le moment | 0 / 0,2 / 0,2 | 0,44 | 0,43 | ne sépare pas |
| Avance d'équipe en frags, avant | -1 / -1 / +7 | 0,44 | 0,46 | voir § 4 (valeur absolue) |
| Part des frags d'équipe sur 60 s | 0,33 / 0,33 / 0,26 | 0,50 | 0,42 | ne sépare pas |
| Cadence de frags 60 s / moyenne du match, avant | 0,91 / 0,93 / 1,07 | 0,42 | 0,38 | voir § 3 |
| Dégâts 60 s / moyenne, avant | 0,79 / 1,02 / 0,65 | 0,41 | 0,30 | voir § 3 |
| Score par minute 60 s / moyenne, avant | 0,78 / 0,92 / 1,03 | 0,41 | 0,37 | voir § 3 |
| Dégâts infligés sur 30 s (avec le moment) | 329 / 280 / 233 | 0,62 [0,52 ; 0,71] | 0,49 | reflet des séries |
| Dégâts 30 s / tranche moyenne du match | 1,58 / 1,63 / 1,25 | 0,56 | 0,45 | seuil haut seulement |
| Âge de la vie au début du moment (s) | 17 / 27 / 17 | 0,45 | 0,46 | ne sépare pas |
| Âge de la vie / durée moyenne des vies | 0,54 / 0,64 / 0,56 | 0,50 | 0,49 | ne sépare pas |
| Arme puissante ramassée dans la vie | 0 / 0 / 0 | 0,47 | 0,48 | trop rare (10 votes, 2 « bon ») |
| Part du temps tenu en objectif, 60 s | 0,45 / 0,24 / 0,54 | 0,48 [0,20 ; 0,64] | 0,67 (n=20) | 29 votes, 2 matchs |
| Note de performance du match | 50 / 59 / 67 | 0,38 | 0,39 | mauvais sens, voir § 5 |

Tout est vérifié (calculé sur les 139 votes). Durée moyenne d'une vie : 19 à 98 s selon le match.

## 3. Ce qui ne sépare pas, dit nettement

- FDA : monter ou descendre avant le moment ne dit rien. Le détecteur ne gagne rien à « être en réussite » : au seuil FDA avant >= +2, 6 « bon » sur 28 (21 %). (vérifié)
- Vie longue ou vie fraîche : vie >= 60 s, 11 « bon » sur 31 (35 %) ; vie < 8 s, 15 sur 33 (45 %). Base 41 %. (vérifié)
- Armes puissantes : 35 ramassages par le joueur sur 30 matchs, 1,2 par match. Dans la vie du moment : 10 votes, 2 « bon ». Trop rare pour régler quoi que ce soit. (vérifié)
- Objectif (drapeau et zones) : seuls 9 matchs sur 30 en ont ; dans les votes, M24 et M30 seulement (29 votes). Aucun résultat. (vérifié)
- « Creux de dégâts avant » sur frag isolé : AUC 0,30 (donc 0,70 à l'envers), précision 18 « bon » sur 24 ; mais ce n'est que la distance :
  avec une distance >= 30 m, 9 « bon » sur 12 ; la distance seule donne 13 sur 17 (76 %). Un tir de précision inflige peu de dégâts avant. (vérifié) Pas une règle nouvelle.
- Dégâts >= 460 sur 30 s : 15 « bon » sur 22 (68 %) mais seulement 2 sur 9 si le moment n'est pas une série. (vérifié)

## 4. Propositions (6 au plus). Aucune ne remplace la série.

**P1. Rafale de dégâts** : « le joueur inflige au moins 3 fois les dégâts d'une tranche de 30 s moyenne du match, dans les 30 s qui finissent au frag ».
- Séparation : 12 « bon » sur 14 (86 %), 0 « nul ». Rappel 21 % des « bon ». Mais 10 de ces 14 sont des séries déjà détectées ; frag isolé : 2 sur 4. (vérifié)
- Volume : 0,80 moment par match, dans 17 matchs sur 30. (vérifié)
- Exemple : M11, 7:13 à 7:24, double frag en 2 s, 653 dégâts en 30 s (x3,4). Utilité : bonus de classement d'une série, pas un genre.

**P2. Série après un creux** : « rafale de dégâts (P1) alors que le FDA courant est de -1 ou moins ». Le retour du joueur qui était en difficulté.
- Séparation : 11 « bon » sur 11, 0 « nul », mais ce sont 6 moments distincts (v1 et v2 doublés), dont 5 séries. (vérifié) Le creux n'ajoute pas de preuve au-delà de P1, mais ne la dément pas.
- Volume : 0,37 moment par match, dans 8 matchs sur 30. (vérifié)
- Exemple : M10, 2:55 à 3:09, double frag en 5,3 s, médaille « Déstockage », 625 dégâts en 30 s, FDA courant de -5,0 juste avant.

**P3. Match serré** : « au début du moment, l'équipe du joueur est à 3 frags ou moins de l'équipe adverse (dans un sens ou l'autre) ». Bonus de classement.
- Séparation, frags isolés : 18 « bon » sur 37 (49 %) contre 33 % en moyenne ; écart de taux de « bon » entre serré et non serré : +5 à +37 points (IC 90 % par match). (vérifié)
- Mais : écart de 4 à 6 frags = 1 « bon » sur 21 (5 %) ; écart de 7 ou plus = 20 sur 62 (32 %). Ce n'est pas une pente régulière. M11 pèse 7 « bon » sur 9. (vérifié)
- Volume si appliqué à tous les frags : 3,8 instants par match, dans 26 matchs sur 30. Beaucoup trop pour un moment seul. (vérifié)
- Exemple : M11, 5:06 à 5:15, frag isolé à l'arme « Ravageur », 2 contre 2 autour, score serré.

**P4. Serré avec médaille** (croisement avec l'axe médailles) : frag isolé, écart d'équipe de 3 ou moins, au moins une médaille.
- Séparation : 9 « bon » sur 12 (75 %), contre 48 % pour la même chose en match non serré (13 sur 27) et 36 % pour serré sans médaille (9 sur 25). (vérifié ; n petit)
- Volume : non mesuré sur la population (la médaille n'y est pas lue) ; déduit environ 0,5 par match.
- Exemple : M12, 0:33 à 0:41, élimination avec la médaille « Élan brisé ».

**P5. Intensité locale + dégâts** (croisement avec l'axe intensité, moments v2 seulement) : intensité locale >= 0,73 ET dégâts sur 30 s >= 300.
- Séparation : 12 « bon » sur 19 (63 %), contre 15 sur 36 (42 %) pour l'intensité seule. Sur les 11 frags isolés : 4 « bon ». (vérifié ; 60 moments v2)
- Volume : non mesurable sur la population (l'intensité vient du détecteur v2). Exemple : à retrouver dans M11 ou M24 parmi les moments v2.

**P6. Fin de match serrée** (écart <= 3 et au-delà de 85 % du temps) : 4 « bon » sur 6, 0,50 moment par match sur 10 matchs. (vérifié ; n=6) Trop petit pour trancher.
- À noter : « fin de match » seule fait pire que la base : 10 « bon » sur 36 (28 %), et 8 sur 34 pour les frags isolés. (vérifié)

## 5. Ce qui n'a pas marché, et pourquoi

- Note de performance du match : corrélation -0,52 avec la part de « bon » du match (12 matchs). Les matchs où le joueur joue mal ont plus de
  « bon » : M11 (note 31) = 9 « bon » sur 11, M25 (note 81) = 4 sur 12. Hypothèse, déduite : dans un mauvais match les bons moments contrastent ; ou les votes sont relatifs. Non exploitable.
- Écarter les matchs déjà joués (avance >= 7) : 8 des 14 « nul » y sont, mais 8 « nul » sont dans M30 (« prise de zone », « zone sécurisée », sans frag). Hors M30, 2 « nul » sur 60. (vérifié)
- Note composite (rang moyen de dégâts 30 s, variation FDA 30 s, cadence 60 s, creux de FDA avant), par tiers de 45 à 49 votes : tiers bas = 20 bon / 17 moyen / 8 nul ;
  milieu = 13 / 29 / 3 ; tiers haut = 24 / 22 / 3. Les « nul » se concentrent en bas, mais le « bon » ne monte pas franchement (44 %, 29 %, 49 %). (vérifié)
- Le quintile bas de la note contient 8 des 14 « nul » (AUC 0,70) ; hors M30 : 0,53. Rien de plus que l'effet M30. (vérifié)

## 6. Désaccords entre les stats et les votes (à rejuger par l'utilisateur)

Les stats de cet axe sont faibles : un désaccord n'est qu'une invitation à relire, pas une preuve.
Note de performance composite sur 0 à 1 (rang moyen, 0,5 = milieu) ; les 14 « nul » vont de 0,15 à 0,76.

Votes « nul » que les stats placent haut :
- M26, 3:11 : frag avec bouclier à 0 %, 445 dégâts en 30 s (3,0 fois la tranche moyenne), +2 de FDA en 30 s. Note 0,76, la plus haute des 14 « nul ». Le moment suit un frag à 2:55 (voté « nul » aussi, note 0,56, 325 dégâts).
  Deux frags à 16 s d'écart, jugés séparément. À rejuger ensemble : une série plus lâche que la fenêtre de 6 s du détecteur. (déduit ; vérifiable en regardant le film)
- M30, 8:29 : zone sécurisée en fin de partie, 354 dégâts en 30 s, FDA +2. Note 0,56. Moment d'objectif qui n'est pas un frag ; les stats de combat disent peu ici.

Votes « bon » que les stats placent bas (note de 0,16 à 0,42) :
- M25, 5:06 / 5:09 (le même moment, v2 et v1) : tir à 55 m, 33 dégâts en 30 s (0,2 fois la tranche), note 0,22. Un tir unique inflige peu, ce qui est normal. Stats peu fiables pour les tirs de précision.
- M24, 12:32 : retour de drapeau en prolongation, aucun frag, note 0,16. Moment d'objectif ; les stats de combat ne le décrivent pas.
- M24, 11:51 : élimination du porteur du drapeau, 367 dégâts, FDA avant +5,3, note 0,34. Même cas.
- M12, 1:37 : frag avec équipement actif, médaille « Killjoy », 249 dégâts (1,3 fois), FDA courant 0. Note 0,25. Moment moyen sur le papier ; à rejuger.
- M08, 4:56 / 4:58 : tir à 76 m, 178 dégâts, note 0,27 ; M26, 0:14 : tir à 45 m, bouclier à zéro, note 0,31.

Aucun vote « moyen » n'a une note de 0,85 ou plus : les stats ne désignent pas de « moyen » à remonter.
Lecture : les désaccords sont surtout des tirs précis et des moments d'objectif, où les stats de combat sont aveugles par construction, et non des erreurs de vote.
À rejuger en priorité : M26 3:11 et 2:55 ; M12 1:37.

## 7. Combinaisons essayées (séparation mesurée)

| Combinaison | Votes | « bon » | Lecture |
|---|---|---|---|
| Rafale (>= 3 x tranche) ET FDA avant <= -1 | 11 | 11 | redondant avec la série (10 séries) |
| Rafale seule | 14 | 12 | idem |
| Dégâts >= 460 ET vie < 20 s | 11 | 7 (64 %) | frag isolé : 0 « bon » sur 4 |
| Creux de dégâts ET distance >= 30 m | 12 | 9 (75 %) | pas mieux que la distance seule (76 %) |
| Frag isolé ET écart d'équipe <= 3 | 37 | 18 (49 %) | seul signal de l'axe qui tient (P3) |
| Frag isolé ET écart <= 3 ET médaille | 12 | 9 (75 %) | croisement avec médailles (P4) |
| Frag isolé ET médaille ET dégâts 30 s >= 300 | 19 | 9 (47 %) | pire que la médaille seule (22 sur 39, 56 %) |
| Frag isolé ET FDA avant <= -2 ET médaille | 9 | 6 (67 %) | n trop petit |
| Intensité locale >= 0,73 ET dégâts >= 300 (v2) | 19 | 12 (63 %) | mieux que l'intensité seule (42 %), croisement intensité |
| Fin de match ET écart <= 3 | 6 | 4 (67 %) | n trop petit |

## 8. Où ça se branche

- Tout se lit dans le document de rejeu (éliminations, actions de score, dégâts, ramassages, pistes) : aucun film ni base à lire
  pour les signaux d'instant. La note par match, elle, vient de la base (`performance_score`) et ne se lit pas par instant.
- P3 et P4 se calculent avec des types déjà là : `comeback.BuildScoreSnapshots` et `playerLead` (écart de frags).
  P1 : dégâts du joueur par tranche de 30 s, aucune fonction existante.
- Les signaux proches des séries (dégâts, FDA 30 s) ne sont à garder que comme tiebreak d'un moment déjà retenu.
