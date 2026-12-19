# 0.3 — Les armes spéciales dans le rejeu 3D (2026-12-06)

Source : dépôt public `llampwall/hindsight`, branche `main` au commit 8946b88, et la PR 10 (`refs/pull/10/head`, 1b9bd9e).
Lu par un agent Fable en lecture seule ; constat central revérifié par le pilote (`internal/weapons/shot_effects.go`, filtre
`shotProjectiles`). Chemins relatifs au dépôt hindsight.

## Constats transverses (vérifiés)

- **Le canon de l'arme n'est lu que pour le Fusil électrique.** `internal/weaponicons/shot.go` (`ReadBarrelShot`) lit n'importe
  quel tag `weap`, mais `internal/weapons/shot_effects.go` ne garde que les projectiles 96555d72 et e9536695 (`shotProjectiles`).
  Aucune autre arme n'a de valeur de canon dans le dépôt.
- **La PR 10 ne change aucun traitement de tir** (deux retouches sans effet sur le compte) ; elle exige le décodeur v1.6.1.
- **Lien touche-tir générique** (`web/src/features/match-replay/scene3d/shieldImpacts3d.ts`, `pairShot`) : un dégât se
  rattache au tir de son auteur sur la même image, sinon l'image d'avant. Mesuré par eux : 80 % sur la même image. Jamais par
  numéro de tir.
- **Le point touché n'est pas dans le film** ; la scène le place (tête si élimination par tir à la tête, corps sinon).
- **Contradiction dans leurs commentaires** : `shieldImpacts3d.ts` dit qu'un tir n'est écrit que s'il inflige un dégât
  (repris du décodeur v1.3.6 embarqué) ; `shockBurst3d.ts` et son test traitent une balle écrite sans dégât comme manquée. Nos
  mesures du 2026-12-06 tranchent pour la seconde : en mode classique le film écrit ~93 % des tirs de l'API pour ~42 % de
  précision.
- **Noms français** (`internal/weapons/tables/weapon_names.toml`) : Heatwave = Calcineur, Cindershot = Crémateur,
  Mangler = Déchiqueteur, Skewer = Empaleur.

## Armes à traitement propre

| Arme | Ce que le film écrit (mesuré par eux) | Ce que la scène complète | Canon |
|---|---|---|---|
| Fusil électrique | Un enregistrement par balle ; 3 balles par pression, espacées de 14 à 20 ms ; balles non écrites (12 pressions : 6 à trois enregistrements, 5 à deux, 1 à un) | Regroupe en pressions de 3 rangs, place la balle manquante à son rang, rattache chaque dégât à une balle | Lu : 3 tirs par pression à 60/s, 1 projectile, reprise 1 s, 12 au chargeur ; variante 9ee5ff15 : 5 coups à 30/s |
| Calcineur (Heatwave) | Un événement par pression ; ni le nombre de traits, ni le mode | Éventail de 7 traits réglé à l'œil ; vitesse 43 u/s mesurée sur les dégâts | Aucun |
| Rayon de Sentinelle | Gâchette tenue, au tick, avec des passages non lus | Coups à la cadence du tag (60/s), aucun dans les trous | 60/s, tiré de notre décodeur embarqué |

## Armes sans traitement propre

Needler, Empaleur, Disrupteur, Hydra, Crémateur, Bulldog, Ravageur, Déchiqueteur, Fusil traqueur, Pistolet à plasma,
Carabine à impulsion, Commando, Sniper, SPNKr : un enregistrement donne un projectile dessiné, rendu par famille
(`internal/weapons/tables/shot_tables.toml`), sans valeur de canon ni mesure de ce que vaut un enregistrement. Notes : le
Ravageur et le Pistolet à plasma ont un mode chargé que le film ne dit pas ; le Bulldog est dessiné en un seul traceur, sans
plombs.

## Conséquences pour la table des règles (0.6)

- Le Fusil électrique est la seule arme dont l'unité est établie (balle) et dont des balles manquent au film : à compléter
  par le canon.
- Calcineur et Bulldog : un événement par pression ; si l'API compte par projectile, le film sous-compte d'un facteur égal
  au nombre de projectiles, à lire dans le tag (déduit).
- Needler : rien dans le rejeu 3D n'explique le rapport de 0,56 ; la réponse viendra de 0.2 et du canon lu (0.7).
- Le canon de toutes les armes manque : item 0.7.
