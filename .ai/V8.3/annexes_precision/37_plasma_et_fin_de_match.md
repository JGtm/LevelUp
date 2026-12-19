# 3.1 et 3.7 (mesures) — Fin du match par mode, Pistolet à plasma (2026-12-06)

Agent Sonnet, lecture seule ; tables relues par le pilote (`37_B_fin_par_famille.tsv`, `37_A_regression_modeles.tsv`).

## Fin du match (vérifié)

- L'API exclut les tirs écrits après la fin du film moins 229 images (7,6 s) : 1 170 matchs sur 1 362 ont une queue de
  229 ± 3 images.
- Part exclue (−b/a) avec cette fin : Slayer 0,98, CTF 1,07, KOTH 0,95, Bases 1,06, autres modes classiques 1,04.
- La dernière sortie de l'état « en jeu » est fausse en CTF (0,07) et en KOTH (0,16) : prolongations et manches comptées
  par l'API. Les Bases n'ont pas de sortie (horloge en état 19). Le dernier point de score ne convient pas non plus.
- Fiesta : 0,63 [0,35 ; 0,91], signal plus faible (modèle bruité) ; la même règle s'applique, sans annoncer une exclusion
  prouvée à 100 %.
- Non tranchés faute d'effectif : Oddball, Total Control ; builds 1.10 à 1.12 non testés.

## Pistolet à plasma (vérifié en Fiesta)

- Un tir isolé (aucun autre tir de l'arme à moins de 250 ms) crée 8 projectiles `8940e23c` dans 97,7 % des cas ; un tir en
  rafale n'en crée aucun.
- L'API compte un tir par projectile créé : isolé 8,09 [7,39 ; 8,90], rafale 0,99 [0,92 ; 1,07].
- Moitié test, joueurs avec du Pistolet à plasma : erreur médiane 16 -> 7, à 10 % de l'API 72 % -> 85 %.
- Hors Fiesta, la règle de temps échoue (31 tirs isolés sur 153 créent 8 projectiles, 85 en créent un `38f12438`) : la
  règle se lit sur les projectiles créés, pas sur le temps.
