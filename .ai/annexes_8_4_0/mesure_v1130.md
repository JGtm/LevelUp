# Mesure finale du decodeur v1.13.0 contre v1.12.2 (2026-12-29)

63 films, un document par film, cuits par `replay-build` du worktree LevelUp 8.4.0 (v1.13.0 branchee par un
`-modfile` hors depot). Oracle : `match_participants` et `match_objective_stats_latest` d'une copie de la base
partagee. Outils et documents : dossier temporaire de session, `scratchpad/d7` (non durable).

## Frags, morts, aides (somme des ecarts absolus avec l'API ; plafonds 700, 606, 271)

| | v1.12.2 | v1.13.0 |
|---|---|---|
| Frags | 700 | 700 |
| Morts | 606 | 606 |
| Aides | 271 | 271 |

Aucun film ne change.

## Drapeau (evenements manquants par joueur ; aucun en trop, avant comme apres)

| Statistique | API | manquants v1.12.2 | manquants v1.13.0 |
|---|---|---|---|
| captures | 99 | 40 | 2 |
| vols | 342 | 113 | 9 |
| prises | 734 | 295 | 31 |
| retours | 302 | 100 | 5 |
| mises en surete | 452 | 148 | 12 |
| aides a la capture | 86 | 45 | 2 |
| porteurs tues | 220 | 94 | 2 |
| retourneurs tues | 93 | 32 | 2 |

## Tirs, touches, precision (`shotStats`)

| | v1.12.2 | v1.13.0 |
|---|---|---|
| Tirs publies | 197 825 | 204 892 |
| Touches publiees | 67 365 | 86 862 |
| Messages de degat | 112 124 | 141 893 |
| Lignes joueur de `shotStats` | 681 | 708 |
| Joueurs au verdict `sufficient` | 322 | 414 |

- `shotStats` ne change que sur 15 films, tous des builds HI_1_4_1, HI_1_8_0, HI_1_9_0, HI_1_10_0 (listes de
  messages enfin lues). Aucun film HI_1_11_0 a HI_1_13_0 ne change.
- Les 322 joueurs `sufficient` des deux cotes : memes ecarts avec l'API (2 023 tirs, 1 145 touches).
- Les 92 joueurs devenus `sufficient` : ecart de 2 632 tirs sur 26 038 (10,1 %) et 379 touches sur 11 124 (3,4 %).
  Aucun joueur ne perd le verdict.

## Autres comptes

| | v1.12.2 | v1.13.0 | cause |
|---|---|---|---|
| Pings | 795 | 2 421 | listes anciennes, lignes de ping nommees |
| Occupations de socle publiees | 6 039 | 5 217 | 821 apercus holographiques ecartes |
| Vies | 9 353 | 9 350 | vies gardees a travers un silence sans mort |
| Projectiles | 22 174 | 22 419 | builds 1.8 et 1.10 (listes anciennes) |
| Liens projectile vers tir | 4 427 | 4 411 | 2 816 par le createur ; refus : createur 111, visee 38, type 467 |
| Liens ambigus | 335 | 23 | createur lu |
| Points sous lunette | 646 403 | 586 078 | sorties non ecrites par le film |
| Intervalles de posture | 257 665 | 253 593 | `moveCommand` seul baisse (HI_1_8_0 a 1.10) : moins de trous de lecture (deduit) |
| Canaux neufs | 0 | 830 changements de grenade, 796 commandes d'arme, 1 527 releves de prolongation | |

## Duree de decodage (six films, deux tours alternes, seuls sur le poste)

Films : bcb6d393, fb1a1a72, 111fa685, a521164d, d3c26804, e0c325d9.

| | tour 1 | tour 2 |
|---|---|---|
| v1.12.2 | 38,4 s | 38,4 s |
| v1.13.0 | 27,8 s | 27,8 s |

Soit -28 % (limite : +10 %).

## Taille des documents (63 films)

| | gzip | brut |
|---|---|---|
| v1.12.2 | 199,4 Mo | 1 019,6 Mo |
| v1.13.0 sans `VitessesDesCorps` | 201,2 Mo (+0,9 %) | 1 036,6 Mo |
| v1.13.0 avec `VitessesDesCorps` | 259,7 Mo (+29,1 % sur v1.13.0 sans) | 1 203,6 Mo (+16,1 %) |

L'option ne sortait aucune colonne avant le correctif `3724211` (jamais posee sur la decoupe des traces).

## Fidelite des faits

Les 63 documents republies depuis les faits ecrits par le passage de cuisson sont identiques a ceux cuits
depuis le film.

## Frags rattrapes (HI_1_4_1 et builds anciens, 62 films ; 8c12fd58 ecarte, sans chunk de temps forts)

2 157 enregistrements rattrapes, 116 avec une part de degats au-dela de 100. Sur le seul film HI_1_5_1
(58e6f72a) : 37 rattrapes, 32 avec une part de tueur au-dela de 100 (le plan disait 38), aucune fausse part
rattachee a une mort. Sur l'ensemble, aucune part au-dela de 1 000 n'est rattachee ; les parts rattachees sont
continues jusqu'a 1 000, donc pas de trou net : aucun filtre. Une fausse lecture n'ajoute aucun frag : les
frags viennent du fil des morts.
