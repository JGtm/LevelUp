# Mesure des pistes son des clips multipistes (B2, 2026-12-01)

Lecture seule. Outil : `go run ./cmd/migrate-hls-audio --analyze <source>` (depuis `apps/go-api`), lancé sur les 27 sources
multipistes encore présentes sur le poste. Les clips sont désignés par un numéro et la date de capture. Les 27 ont dans leur
master HLS les renditions `game`, `voices` et `full` ; aucun n'a de titre de piste « jeu » sauf les clips 2 à 5 (titres
`full` / `game` / `voices`, le titre fait alors foi et l'élection est inchangée).

Colonnes, par composante (0:a:1 est la première piste après le mix complet 0:a:0) :

- Gain et Part : résultat de la régression de puissance de `decideFullMix` ; la part est la fraction de la puissance moyenne
  du mix complet attribuée à la composante.
- Niveau : 90e centile de l'enveloppe RMS par trame de 100 ms, en dB. Active = niveau au-dessus de -70 dB.
- Silence : part de trames plus de 25 dB sous le niveau fort de la composante elle-même (relative à sa propre piste).
- Jeu avant : composante élue par la règle d'avant (la plus continue d'après Silence). Jeu après : règle de D-6 (candidates =
  Active, Part >= 0,05 et niveau à au plus 30 dB sous la composante la plus forte du clip ; parmi elles la plus continue ;
  titre de piste prioritaire). « - » : le mix complet n'est pas
  détecté, l'élection ne sert pas.

## Tableau

| Clip | Pistes | Mix complet | R2 | Composante | Gain | Part | Niveau (p90, dB) | Active | Silence | Jeu avant | Jeu apres |
|---|---|---|---|---|---|---|---|---|---|---|---|
| clip 1 (2026-07-03) | 4 | oui | 0.946 | 0:a:1 | 5.569 | 0.166 | -30.4 | oui | 0.01 | 1 | 1 |
|  |  |  |  | 0:a:2 | 0.003 | 0.001 | -23.7 | oui | 0.79 |  |  |
|  |  |  |  | 0:a:3 | 21.860 | 0.715 | -30.3 | oui | 0.79 |  |  |
| clip 2 (2026-07-07) | 3 | oui | 0.927 | 0:a:1 | 0.894 | 0.810 | -7.1 | oui | 0.37 | 1 | 1 |
|  |  |  |  | 0:a:2 | 0.546 | 0.131 | -18.1 | oui | 0.30 |  |  |
| clip 3 (2026-07-14) | 3 | oui | 0.957 | 0:a:1 | 0.995 | 0.993 | -14.4 | oui | 0.08 | 1 | 1 |
|  |  |  |  | 0:a:2 | 0.000 | 0.000 | -91.0 | non | 0.00 |  |  |
| clip 4 (2026-07-15) | 3 | oui | 0.960 | 0:a:1 | 0.980 | 0.981 | -14.5 | oui | 0.29 | 1 | 1 |
|  |  |  |  | 0:a:2 | 0.000 | 0.000 | -91.0 | non | 0.00 |  |  |
| clip 5 (2026-07-16) | 3 | oui | 0.972 | 0:a:1 | 0.993 | 0.993 | -13.6 | oui | 0.12 | 1 | 1 |
|  |  |  |  | 0:a:2 | 0.000 | 0.000 | -91.0 | non | 0.00 |  |  |
| clip 6 (2026-07-16) | 4 | oui | 0.950 | 0:a:1 | 0.995 | 0.992 | -15.1 | oui | 0.15 | 1 | 1 |
|  |  |  |  | 0:a:2 | 0.000 | 0.000 | -91.0 | non | 0.00 |  |  |
|  |  |  |  | 0:a:3 | 0.000 | 0.000 | -91.0 | non | 0.00 |  |  |
| clip 7 (2026-07-17) | 4 | oui | 0.894 | 0:a:1 | 0.969 | 0.967 | -11.9 | oui | 0.15 | 1 | 1 |
|  |  |  |  | 0:a:2 | 0.000 | 0.000 | -91.0 | non | 0.00 |  |  |
|  |  |  |  | 0:a:3 | 0.000 | 0.000 | -91.0 | non | 0.00 |  |  |
| clip 8 (2026-07-18) | 4 | oui | 0.974 | 0:a:1 | 0.988 | 0.986 | -16.7 | oui | 0.13 | 1 | 1 |
|  |  |  |  | 0:a:2 | 0.000 | 0.000 | -91.0 | non | 0.00 |  |  |
|  |  |  |  | 0:a:3 | 0.000 | 0.000 | -91.0 | non | 0.00 |  |  |
| clip 9 (2026-07-19) | 4 | oui | 0.996 | 0:a:1 | 0.999 | 0.998 | -10.4 | oui | 0.03 | 1 | 1 |
|  |  |  |  | 0:a:2 | 0.000 | 0.000 | -91.0 | non | 0.00 |  |  |
|  |  |  |  | 0:a:3 | 0.000 | 0.000 | -91.0 | non | 0.00 |  |  |
| clip 10 (2026-07-23) | 4 | oui | 0.942 | 0:a:1 | 0.961 | 0.963 | -12.2 | oui | 0.08 | 1 | 1 |
|  |  |  |  | 0:a:2 | 0.000 | 0.000 | -91.0 | non | 0.00 |  |  |
|  |  |  |  | 0:a:3 | 0.000 | 0.000 | -91.0 | non | 0.00 |  |  |
| clip 11 (2026-07-23) | 4 | oui | 0.830 | 0:a:1 | 12.326 | 0.150 | -31.3 | oui | 0.11 | 1 | 1 |
|  |  |  |  | 0:a:2 | 0.000 | 0.000 | -48.1 | oui | 0.86 |  |  |
|  |  |  |  | 0:a:3 | 20.690 | 0.774 | -26.5 | oui | 0.55 |  |  |
| clip 12 (2026-07-23) | 4 | non | 0.737 | 0:a:1 | 8.560 | 0.730 | -31.8 | oui | 0.24 | - | - |
|  |  |  |  | 0:a:2 | 0.009 | 0.006 | -44.0 | oui | 0.80 |  |  |
|  |  |  |  | 0:a:3 | 20.399 | 0.044 | -91.0 | non | 0.00 |  |  |
| clip 13 (2026-07-23) | 4 | oui | 0.974 | 0:a:1 | 10.169 | 0.445 | -32.7 | oui | 0.04 | 1 | 1 |
|  |  |  |  | 0:a:2 | 0.001 | 0.000 | -33.3 | oui | 0.86 |  |  |
|  |  |  |  | 0:a:3 | 22.254 | 0.575 | -89.2 | non | 0.00 |  |  |
| clip 14 (2026-07-24) | 4 | non | 0.751 | 0:a:1 | 11.918 | 0.533 | -31.4 | oui | 0.09 | - | - |
|  |  |  |  | 0:a:2 | 0.000 | 0.000 | -14.8 | oui | 0.50 |  |  |
|  |  |  |  | 0:a:3 | 16.591 | 0.306 | -91.0 | non | 0.00 |  |  |
| clip 15 (2026-07-24) | 4 | non | 0.714 | 0:a:1 | 9.117 | 0.818 | -27.3 | oui | 0.03 | - | - |
|  |  |  |  | 0:a:2 | 0.001 | 0.001 | -24.2 | oui | 0.70 |  |  |
|  |  |  |  | 0:a:3 | 14.392 | 0.058 | -77.2 | non | 0.00 |  |  |
| clip 16 (2026-07-24) | 4 | oui | 0.905 | 0:a:1 | 8.662 | 0.162 | -35.8 | oui | 0.06 | 3 | 1 |
|  |  |  |  | 0:a:2 | 0.000 | 0.000 | -38.2 | oui | 0.86 |  |  |
|  |  |  |  | 0:a:3 | 23.478 | 0.782 | -91.0 | non | 0.00 |  |  |
| clip 17 (2026-07-28) | 4 | non | 0.942 | 0:a:1 | 3.338 | 0.043 | -32.5 | oui | 0.02 | - | - |
|  |  |  |  | 0:a:2 | 0.020 | 0.002 | -23.7 | oui | 0.83 |  |  |
|  |  |  |  | 0:a:3 | 21.534 | 0.904 | -24.1 | oui | 0.68 |  |  |
| clip 18 (2026-07-28) | 4 | oui | 0.910 | 0:a:1 | 7.669 | 0.533 | -31.4 | oui | 0.00 | 1 | 1 |
|  |  |  |  | 0:a:2 | 0.000 | 0.000 | -22.8 | oui | 0.80 |  |  |
|  |  |  |  | 0:a:3 | 21.343 | 0.436 | -91.0 | non | 0.00 |  |  |
| clip 19 (2026-07-29) | 4 | oui | 0.966 | 0:a:1 | 0.975 | 0.981 | -14.9 | oui | 0.03 | 1 | 1 |
|  |  |  |  | 0:a:2 | 0.000 | 0.000 | -91.0 | non | 0.00 |  |  |
|  |  |  |  | 0:a:3 | 0.000 | 0.000 | -91.0 | non | 0.00 |  |  |
| clip 20 (2026-07-29) | 4 | oui | 0.913 | 0:a:1 | 0.967 | 0.970 | -15.7 | oui | 0.09 | 1 | 1 |
|  |  |  |  | 0:a:2 | 0.000 | 0.000 | -91.0 | non | 0.00 |  |  |
|  |  |  |  | 0:a:3 | 0.000 | 0.000 | -91.0 | non | 0.00 |  |  |
| clip 21 (2026-07-31) | 4 | non | 0.737 | 0:a:1 | 11.007 | 0.142 | -33.1 | oui | 0.06 | - | - |
|  |  |  |  | 0:a:2 | 0.000 | 0.000 | -63.7 | oui | 0.81 |  |  |
|  |  |  |  | 0:a:3 | 18.101 | 0.719 | -26.5 | oui | 0.75 |  |  |
| clip 22 (2026-07-31) | 4 | non | 0.631 | 0:a:1 | 4.198 | 0.291 | -31.6 | oui | 0.19 | - | - |
|  |  |  |  | 0:a:2 | 0.007 | 0.000 | -48.0 | oui | 0.84 |  |  |
|  |  |  |  | 0:a:3 | 19.653 | 0.442 | -88.4 | non | 0.00 |  |  |
| clip 23 (2026-07-31) | 4 | non | 0.561 | 0:a:1 | 9.795 | 0.157 | -33.8 | oui | 0.01 | - | - |
|  |  |  |  | 0:a:2 | 0.008 | 0.013 | -14.9 | oui | 0.75 |  |  |
|  |  |  |  | 0:a:3 | 16.352 | 0.614 | -30.1 | oui | 0.34 |  |  |
| clip 24 (2026-07-31) | 4 | oui | 0.919 | 0:a:1 | 9.003 | 0.522 | -27.5 | oui | 0.12 | 1 | 1 |
|  |  |  |  | 0:a:2 | 0.000 | 0.000 | -22.4 | oui | 0.74 |  |  |
|  |  |  |  | 0:a:3 | 21.056 | 0.440 | -32.9 | oui | 0.81 |  |  |
| clip 25 (2026-08-27) | 4 | oui | 0.977 | 0:a:1 | 10.176 | 0.138 | -33.6 | oui | 0.12 | 1 | 1 |
|  |  |  |  | 0:a:2 | 0.003 | 0.004 | -12.9 | oui | 0.65 |  |  |
|  |  |  |  | 0:a:3 | 21.942 | 0.831 | -30.0 | oui | 0.77 |  |  |
| clip 26 (2026-09-01) | 4 | oui | 0.898 | 0:a:1 | 11.224 | 0.112 | -33.9 | oui | 0.02 | 1 | 1 |
|  |  |  |  | 0:a:2 | 0.007 | 0.004 | -18.5 | oui | 0.77 |  |  |
|  |  |  |  | 0:a:3 | 20.476 | 0.847 | -24.9 | oui | 0.74 |  |  |
| clip 27 (2026-09-01) | 4 | oui | 0.848 | 0:a:1 | 10.232 | 0.715 | -28.6 | oui | 0.18 | 3 | 1 |
|  |  |  |  | 0:a:2 | 0.005 | 0.005 | -19.5 | oui | 0.65 |  |  |
|  |  |  |  | 0:a:3 | 22.176 | 0.175 | -71.0 | non | 0.00 |  |  |


## Lecture

- Élection qui change : clip 16 (2026-07-24) et clip 27 (2026-09-01), toutes deux de la composante 3 vers la composante 1.
  Dans les deux, la composante 3 est une piste muette (niveau -91 dB et -71 dB) dont le Silence vaut 0,00, donc
  « parfaitement continue » pour l'ancienne règle, alors que la composante 1 est le jeu (part 0,16 et 0,72).
- Clip 27 : moyenne de volume mesurée par ffmpeg (`volumedetect`, 600 premières secondes) : 0:a:1 -35,9 dB, 0:a:2 -24,9 dB,
  0:a:3 -45,5 dB. La piste 3, élue « jeu » avant, est donc la plus faible ; sa moyenne est tirée par de rares salves alors
  que son niveau fort (90e centile) est à -71 dB.
- Part du jeu réel sur les clips où le mix complet est détecté : de 0,11 à 1,0. Part des composantes hors du mix (voix non
  routée, micro brut) : au plus 0,013 parmi celles qui sont actives. Une borne à 0,05 sépare les deux avec marge.
- Une composante presque muette peut recevoir une part élevée de la régression (clips 13, 14, 16, 18, 22 et 27 : 0,17 à 0,78 pour des pistes à -91 dB ou presque), car
  une série quasi constante absorbe le niveau moyen du mix : la part seule ne suffit pas, d'où le filtre Active.
- Point fragile : la piste 3 du clip 27 est à -71,0 dB contre un seuil d'activité à -70 dB (1 dB de marge). Le seuil n'a pas été
  touché (il décide aussi de la détection du mix complet).
- Garde de niveau relatif (ajout) : écart entre le niveau fort de chaque composante et celui de la plus forte du clip, sur les
  clips où le mix complet est détecté. Composantes retenues comme jeu : de 0 à 20,7 dB sous la plus forte (clip 25 : 20,7 dB ;
  clip 26 : 15,4 dB). Pistes muettes ou quasi muettes : de 51,5 dB (clip 27) à 80 dB. La borne est à 30 dB. Relancé sur les 27
  sources après l'ajout : la liste des clips dont l'élection change reste les clips 16 et 27.
