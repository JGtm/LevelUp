# Temps forts : axe médailles, armes, équipement

Mesuré le 2026-11-30, en lecture seule. Scripts jetables et sorties dans `axes/medailles/` (Node, aucun
Python). Chaque affirmation porte « vérifié » (chiffre recalculé par un script) ou « déduit ».

## 1. Ce qui est supposé

- Les 139 votes sont ceux du joueur actif seul (vérifié : les 139 fenêtres rattachées au joueur actif).
- Une médaille compte si elle tombe dans la fenêtre du moment, plus 1 s. Une arme se lit sur le dernier tir
  de l'auteur dans les 2 s avant le frag, comme le détecteur large. 21 % des frags du parc n'ont pas d'arme
  lue (victime absente ou aucun tir lu : 25 484 sur 122 252, vérifié).
- Rareté : mesurée sur les 1 457 artefacts du poste (part des matchs où un joueur gagne la médaille), et sur
  les 1 206 matchs du joueur actif (rareté « perso »). Difficulté et type de médaille : table des
  définitions de médailles de la base des référentiels (lecture seule). Les 123 noms de médailles du film se
  retrouvent tous dans cette table (vérifié).
- Les votes sont à l'instinct du user et peuvent être faux : la section 6 liste les désaccords.
- Faible effectif : 139 votes, 12 matchs, et des doublons (un même instant vu par les pages 1 et 2). Ces
  chiffres orientent, ils ne prouvent pas. Les listes de médailles de la section 4 ont été écrites après
  lecture des votes : elles sont sur-ajustées (déduit ; il faudrait de nouveaux votes pour les confirmer).

Base : 57 bon sur 139, soit 41 %. Un moment « 1 frag » est la norme : 109 candidats sur 139, dont 34 % bon.

## 2. Médailles

Médailles les plus fréquentes dans les moments (bon / moyen / nul) : Double Kill 13/0/0, Perfect 6/1/0,
Killjoy 1/5/0, Marksman 3/2/0, Back Smack 0/4/0, Gunslinger 0/4/0, Steaktacular 2/2/0, Yard Sale 4/0/0,
Stopped Short 4/0/0, Shot Caller 3/1/0, Reversal 2/1/0, From the Grave 0/2/0, Off the Rack 0/2/0,
Snipe 2/0/0, Counter-snipe 2/0/0, Tag & Bag 2/0/0, Guardian Angel 2/0/0. (vérifié)

- Une seule médaille figure dans un moment « nul » : Odin's Raven (M10, 0:48). Sur 80 moments sans médaille,
  13 sont « nul » ; sur 59 avec médaille, 1. (vérifié)
- Présence d'une médaille : bon 65 %, moyen 31 %, nul 7 %. P(bon) = 0,63 avec médaille, 0,25 sans. (vérifié)
- Difficulté du jeu (Héroïque ou plus) : P(bon) 0,81 sur 37 moments, mais c'est surtout Double Kill
  (difficulté Héroïque). Hors médailles de multi-frag, 1 frag : 0,71 sur 21. La difficulté seule n'apporte
  rien de plus que la médaille. Légendaire ou plus : 4 moments, 0,50 (non concluant). (vérifié)
- Rareté : la médiane de la médaille la plus rare est identique en bon et en moyen (9 % globale, 12 %
  perso, vérifié). Avec la seule règle « médaille perso sous 5 % » : P(bon) 0,71 sur 14 moments à 1 frag,
  contre 0,41 pour les autres moments à 1 frag avec médaille. Séparation faible. (vérifié)
- Ce qui sépare, c'est le TYPE de médaille (vérifié, 139 moments) :
  - style ou skill : 0,71 (31 moments) ; multi-frag : 1,00 (13) ; mode : 0,75 (8) ;
  - proficiency (cumul d'une partie : Gunslinger, Marksman, Boxer) : 0,36 (11) ;
  - série sans mort (Killjoy, Killing Spree) : 0,25 (8).
- Médailles de cumul ou de réaction seules (sans geste, sans série) : 6 bon, 19 moyen (0,24 sur 25).
  Une médaille de cumul tombe au 5e frag de la partie : elle ne désigne pas un geste (déduit).
- Combos de médailles (2 distinctes ou plus dans la fenêtre) : 0,71 sur 17, 21 % des bons. Pas mieux que
  la médaille seule. (vérifié)

## 3. Armes, distance, équipement, véhicules

Sur les moments à 1 frag (109) : (vérifié)
- Arme de pouvoir (SPNKr, Hydra, Cindershot, Skewer) : 2 bon / 6 moyen sur 8 : P(bon) 0,25, sous la base.
  Sans médaille : 0 bon sur 4. Les deux bons portent la médaille Yard Sale. L'arme seule ne fait pas le moment.
- Sniper (S7, fusil électrique) : 5 sur 5 bon, tous avec une médaille de tir (Snipe, No Scope, Counter-snipe).
- Distance : 50 m ou plus, 8 sur 8 bon ; 30 m ou plus, 12 bon sur 15 (0,80). Sur les 79 candidats de la page 1,
  moins triés : 50 m, 4 sur 4 ; 30 m, 5 sur 9 (0,56).
- Tête : 0,44 contre 0,27 sans tête. Faible. Les « nul » ont autant de têtes que les autres (29 %).
- Arme rare (moins de 3 % des frags) : 0,44 contre 0,32. Ne sépare pas.
- Arme non lue : 5 bon / 18 moyen : 0,22 (le détecteur a moins à dire, le user aussi, déduit).
- Équipement actif (camo, bouclier de surcharge : 258 usages dans les 30 matchs) : 0,35 contre 0,34. Aucune
  séparation. Grappin : 1 moment voté (moyen). Poussée : 0 moment, 5 frags dans les 30 matchs. Répulseur et
  capteur de menace : aucun épisode lu dans les artefacts (déduit : `equipmentEpisodes` ne porte que camo et
  bouclier de surcharge ici).
- Véhicules : 4 moments, tous des séries de 2 avec Double Kill (bon). Aucun à 1 frag. Aucun moment voté
  autour d'une destruction (1 destruction par le joueur actif sur 30 matchs). Non testable.
- Mêlée (Back Smack, Boxer, Ninja) : 1 bon pour 7 moyens : 0,29. Épée et marteau : jamais lus dans l'arme
  des artefacts (aucun frag à l'épée sur 1 457 matchs, vérifié), donc invisibles hors médaille.

## 4. Fréquence sur les 30 matchs (événements, pas moments ; actif / tous joueurs, par match)

(vérifié, `cadence.js`)

| Règle | Actif | Tous |
|---|---|---|
| Médaille de geste (style ou skill, sans Back Smack, Reversal, From the Grave, Off the Rack) | 1,63 | 12,4 |
| Médaille de précision (Snipe, No Scope, Counter-snipe, Perfect, Sharpshooter) | 0,80 | 4,97 |
| Double Kill | 0,53 | 6,7 |
| Stopped Short, Tag & Bag, Yard Sale | 0,40 | 1,77 |
| Médaille rare perso (< 5 % des matchs du joueur) | 0,90 | 9,6 |
| Frag à 30 m ou plus / 50 m ou plus / 75 m ou plus | 1,27 / 0,40 / 0,13 | 15,6 / 5,4 / 1,27 |
| Frag au sniper | 0,47 | 3,8 |
| Frag à l'arme de pouvoir (non retenu) | 1,00 | 6,6 |
| Frag avec équipement actif (non retenu) | 1,37 | 9,8 |
| Médailles de cumul ou de réaction | 2,00 | 17,5 |

## 5. Propositions (6 au plus)

1. **Geste d'adresse.** Un moment qui porte une médaille de geste (style ou skill, hors réactions).
   Séparation : 21 bon, 2 moyen, 1 nul sur 24 (P(bon) 0,88, contre 0,31 hors règle) ; page 1 : 0,83 ; page 2 :
   0,92. Sans l'exclusion des 4 réactions (règle purement objective, type de la base) : 0,71 sur 31. Environ
   1,6 par match pour le joueur actif. Exemple : M10, 4:22, frag au Cindershot, médaille Déstockage. (vérifié ;
   l'exclusion des 4 réactions est ajustée aux votes, déduit)
2. **Tir de précision.** Frag au sniper, ou médaille Snipe, No Scope, Counter-snipe, Perfect, Sharpshooter.
   11 bon / 1 moyen sur 12 (0,92 ; page 1 : 6 sur 6). Environ 0,8 par match. Exemple : M11, 1:24, frag à 100 m,
   médaille Sniper snipé. (vérifié ; 1 des 12 est le Perfect de M12, voté moyen)
3. **Tir lointain.** Frag à 50 m ou plus : 8 bon sur 8, 14 % des bons, 0,4 par match (30 m : 0,76 sur 17, 1,3 par
   match). Déjà dans le détecteur v2 sous « distance » : la mesure confirme son poids, elle n'est pas neuve.
   Exemple : M27, 5:27, frag à 93 m, médaille Décisionnaire. (vérifié)
4. **Médaille de défense d'objectif ou de coup précis rare** (Stopped Short, Tag & Bag, Shot Caller, Yard Sale) :
   13 bon sur 14 (0,93), 23 % des bons, 0,4 par match. Stopped Short seule : 4 sur 4, la plus rare (0,7 % des
   matchs). Yard Sale : 4 sur 4 mais sur un seul match (2 instants distincts). Exemple : M24, 11:51, élimination du
   porteur du drapeau, médaille Interception. (vérifié ; effectif très faible)
5. **Double Kill comme confirmation de série.** 13 bon sur 13, mais 19 bon sur 20 pour toute série de 2 frags
   ou plus : la médaille n'apporte rien de plus que la série que le détecteur sait déjà lire. À garder comme
   garde-fou (le jeu confirme), pas comme signal neuf. (vérifié)
6. **Règle négative : ne pas promouvoir un frag simple de cumul.** Un moment à 1 frag sans médaille, à moins de
   30 m et sans sniper : 9 bon, 42 moyen, 8 nul sur 59 (0,15 ; hors règle 0,60). Une médaille de cumul seule
   (Gunslinger, Marksman, Boxer, Killjoy, Killing Spree) : 0,24 sur 25. Utile comme plafond de note, pas
   comme moment. (vérifié)

Idées qui ne séparent pas : arme de pouvoir seule (0,25 à 1 frag) ; équipement actif (0,35 contre 0,34) ;
arme rare seule (0,44 contre 0,32) ; tête seule (0,44 contre 0,27) ; difficulté du jeu au-delà de Double Kill ;
rareté chiffrée (médianes identiques entre bon et moyen) ; combos de médailles seuls ; véhicules, grappin,
poussée, destruction (trop peu d'exemples).

## 6. Combinaisons mesurées (vérifié, `combos.js`)

Dans l'axe :
- Série ou geste : 34 bon / 3 moyen / 1 nul sur 38 (0,89 ; hors règle 0,23 sur 101). Rappel : 60 % des bons.
- Série, geste, 50 m ou plus, ou sniper : 38 bon sur 42 (0,90 ; hors règle 0,20). Rappel 67 % des bons.
- Geste ET (30 m ou plus, ou tête) : 12 bon / 1 moyen sur 13 (0,92), mais 21 % des bons seulement.
- Médaille ET 30 m ou plus : 5 sur 6. Trop petit.
- Pouvoir sans médaille, ou équipement sans médaille : 0 sur 4 et 1 sur 9 (négatif).

Croisées avec un autre axe :
- Fin de partie (dernier quart du match, déduit de l'horloge) seule : 0,34, sous la base. Ne sépare pas.
- Dernier quart ET (geste, série ou 50 m) : 6 bon / 1 moyen sur 7 (0,86). Pas mieux que sans la fin de partie.
- 1 frag sans médaille en dernier quart : 5 bon sur 28 (0,18) : la fin de partie ne sauve pas un frag simple.
- Page 2 seule (60 votes, intensité locale connue) : intensité à la médiane ou plus : 0,43 contre 0,50, ne
  sépare pas ; intensité haute ET (geste, série ou 30 m) : 10 bon sur 10, contre 22 sur 23 sans l'intensité :
  elle n'ajoute rien. 1 frag sans médaille : 0,20 en intensité haute, 0,35 en basse.
- Lecture : les médailles de geste, les séries et la distance portent seules la séparation ; la fin de partie
  et l'intensité locale ne la renforcent pas ici.

## 7. Désaccords entre les votes et les stats, à rejuger

Moments voté « moyen » ou « nul » alors que les stats de l'axe sont fortes :
- M12, 6:00 (moyen) : frag avec la médaille Parfait (6 bon sur 7 moments Parfait) ; il y a aussi Revirement.
- M29, 3:51 (moyen) : frag à 30,6 m avec la médaille Décisionnaire (3 bon sur 4 avec cette médaille).
- M24, 0:57 (moyen) : série de 2 frags dont un à 39 m (la série de 2 est bon dans 19 cas sur 20).
- M10, 0:48 (nul) : médaille Corbeau d'Odin seule (3 ennemis détectés au capteur). Les stats sont neutres
  (médaille à 5,8 % de ses matchs, sans frag) : le « nul » est plausible, désaccord faible.
- M08, 6:04 (moyen) : frag avec la médaille Rodage, rare à 2,8 % des matchs du joueur, mais c'est une médaille
  de réaction (arme ramassée) : désaccord faible.

Moments voté « bon » alors que les stats de l'axe sont faibles : 10 sur 57 (1 frag, ni médaille, ni 30 m, ni
sniper). Les plus nets : M09, 9:13 (frag à 0,9 m au Sidekick) ; M28, 5:30 (22 m au Sidekick) ; M26, 7:39 (15 m au
BR75) ; M30, 8:26 (10 m au Sidekick avec une zone sécurisée). Les autres portent un enjeu d'objectif ou de
score que l'axe ne voit pas (retour de drapeau en prolongation M24 12:32, score serré M11 6:32). Aucun « nul »
ne porte une stat forte de cet axe, sauf M10 0:48 ci-dessus. Les 8 « nul » de M30 sont des prises de zone ou des
frags au Sidekick à moins de 12 m : cohérents avec les stats.

## 8. Limites

- 21 % de frags sans arme lue, et 8 identifiants d'arme sans nom (environ 0,6 % des frags).
- Aucune arme de mêlée, épée ou marteau lue dans les artefacts.
- Répulseur, capteur de menace, drapeau-grappin : non lisibles ici (déduit : à ouvrir dans le décodeur).
- Les listes de médailles de geste et de réaction sont ajustées aux votes : à refaire sur de nouveaux votes
  avant de les figer dans le code.
