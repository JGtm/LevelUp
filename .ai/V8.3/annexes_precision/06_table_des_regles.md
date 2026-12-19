# 0.6 — Table des règles par arme, Fiesta HI_1_13_0 (projet soumis au user le 2026-12-06)

Tirée de 0.2 à 0.5 et 0.7. Statut des lignes : « vérifié » = mesuré sur le parc ; « déduit » = régression ou raisonnement ;
« ouvert » = décision du user ou mesure 0.8 en cours. Le mode classique garde la numérotation pour le total des tirs (84,5 %
aujourd'hui) ; seules les règles des touches et de la fin de manche s'y appliquent aussi.

## A. Tirs

| Arme | Règle | Preuve | Statut |
|---|---|---|---|
| Armes à chargeur : MA40, BR75, Needler, Sidekick, Commando, Sniper S7, Bulldog, Disrupteur, Fusil électrique, Hydra, Déchiqueteur, Crémateur, SPNKr, Empaleur | Un tir écrit = un tir, rangé sous l'arme du tir ; un trou de numérotation de la même unité va à l'arme tenue | Écrits / cartouches 1,00 à 1,11 (05) | vérifié |
| Calcineur | Tirs écrits × projectiles par tir du canon (6) | Canon 6 (07) ; API 6,63 par tir (02) | vérifié (canon), déduit (API) |
| Pistolet à plasma, Carabine à impulsion, Fusil traqueur, Ravageur | Tirs écrits ; tir chargé non distingué | Groupes de 5 de la Carabine tous écrits (05) | partiel |
| Rayon de Sentinelle | Baisses du chargeur lues dans le canal des munitions ; repli sur sauts du numéro et rafales quand le canal est refusé (12 matchs sur 462) | 59,6 tirs API par seconde de rafale (02) ; 96,1 % d'accord cartouches / saut (05) | vérifié |
| Marteau antigravité | Coups lus sur la batterie (une hausse de 0,10 = un coup) × 21 tirs | Un coup consomme 10 % de la batterie (73 % des lectures valent 0,10 pile) ; 21,4 tirs API par coup [20,3 ; 22,5], stable de 1 à 12 coups et plus (05b) | vérifié (batterie), déduit (21 : régression) ; **règle à valider par le user** |
| Épée à énergie | Aucun tir | Rien à lire ; poids API négligeable (05) | déduit |
| Tout tir après la fin de manche | Exclu | Coefficient −1,09 en Slayer (02) ; CTF et KOTH : fin du match, à vérifier à l'étape 5 | vérifié en Slayer |

## B. Touches

| Effet ou arme | Règle | Preuve | Statut |
|---|---|---|---|
| Cas général | Une touche par message de dégât (aujourd'hui : une par auteur, victime et trame) | Biais médian −12 → −2,8 en Fiesta, −1 → 0 en classique (02) | vérifié |
| Bulldog | Une touche par tir, pas par plomb | h 1,19 par trame contre 5,3 messages par trame (02) | vérifié |
| Disrupteur, dégât continu (7e6a7461) ; Ravageur, flaque (1ed34604) | Non comptées | h 0 et 0,03 (02) | vérifié |
| Épée, grenades | Non comptées | (02) | vérifié |
| Disrupteur zone (eea85c26), Fusil électrique (0ff7b934, 1,34), Crémateur (0e7eac6d, 1,33), Needler (4a555df8) | À trancher par 0.8 | Intervalles larges (02) | ouvert |
| Arme d'une touche | Table du décodeur, puis propriétaire libfilmshell, puis arme du dernier tir ; Bandit départagé par l'arme du tir | 99,2 % des touches Fiesta (04) | vérifié |

## C. Suffisance

- La couverture actuelle compte les cartouches du rayon au dénominateur alors qu'il n'écrit aucun tir. Elle écarte 84 % des
  joueurs qui ont tiré au rayon (05).
- Règle proposée : couverture calculée hors rayon et hors coutures entre armes, seuil recalibré à l'étape 5 sur le classique.

## D. Plafond connu (vérifié, `02_controle.tsv`)

| Combinaison, matchs de test | Fiesta | Classique |
|---|---|---|
| Aujourd'hui | 27,4 % | 75,4 % |
| Tirs de l'API + règle des touches B | 64,1 % | 85,4 % |
| Touches de l'API + tirs ajustés | 55,9 % | 79,0 % |

Même avec des tirs exacts, les touches plafonnent la Fiesta à 64 % : la cible de 84,5 % demande aussi de régler les touches
(mesure 0.8 lancée le 2026-12-06).
