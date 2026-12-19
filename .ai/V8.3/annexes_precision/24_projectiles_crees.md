# 2.4 (mesure) — Les projectiles créés, comptés par l'API comme des tirs (2026-12-06)

Agent Fable, lecture seule, 462 matchs Fiesta HI_1_13_0 relus un à un avec une copie instrumentée du décodeur v1.7.1 (rien
publié). Tables relues par le pilote : `24_regression_modeles.tsv`, `24_projectiles_par_arme.tsv`.

## Le film (vérifié)

- Chaque projectile physique créé est écrit comme une entité, avec son type (tag `proj`) et son créateur : lecture
  `internal/grammar/canal_des_projectiles_colles_naissance.go` (`lecteurDeNaissance.lire`).
- Le décodeur ne publie aujourd'hui cette création que pour les projectiles qui se collent ; les faits persistés
  (`ProjectileTrack`) n'ont ni type ni créateur.
- Le créateur d'un projectile secondaire est le porteur de l'arme (98 % au Marteau, 94 % au Crémateur).
- Non écrits : les projectiles des armes à balle et du Calcineur (0 création de `c0ca4bb3` sur 462 matchs).

## Ce que l'API compte (vérifié par la mesure, moitié test, 1 847 joueurs)

- Marteau : un tir par projectile secondaire (`7d4f5d49`, `3ada37b4`, `f412c759`, `35e3733d`), coefficient 0,99 [0,97 ;
  1,00] ; une fois les secondaires lus, la batterie n'explique plus rien. Deux familles de coups : 15 ou 28 secondaires,
  21 en moyenne. Les têtes ne semblent pas comptées (déduit).
- Crémateur de Fiesta : un tir par projectile créé, primaire (`218acc87` ; `83314c19` hors Fiesta) ou secondaire
  (`95c04ef6`, une toutes les 0,25 s de vol), 0,97 [0,88 ; 1,11]. Le type du primaire donne la variante.
- Déchiqueteur de Fiesta : 3 projectiles par tir écrit (94 % des tirs), 1,14 [0,99 ; 1,29] : origine du 3,91 de 0.2.
- Calcineur : non lisible dans le film ; la table des canons (6 par tir) le remplace.
- Pistolet à plasma : 8 projectiles sur 12 % des tirs, 0 sinon ; non tranché.

| Règle des tirs, sans coefficient | À 10 % des tirs API | Résidu médian |
|---|---|---|
| Actuelle (numérotés + Rayon + 6 × Calcineur + Marteau à la batterie) | 42,3 % | 32,5 |
| Projectiles (numérotés ordinaires + Rayon + 6 × Calcineur + secondaires du Marteau + projectiles du Crémateur et du Déchiqueteur) | 80,3 % | 9,0 |

## Touches du Crémateur

0,55 touche API par secondaire [0,39 ; 0,70] ; gain faible (70,6 % -> 72,2 % des joueurs au Crémateur à 3 points). Le film
ne dit pas quel secondaire touche.
