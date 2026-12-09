# Ventilation des sources de victime par tag (revue de A.2, P2-1)

Date : 2026-12-09. Branche `fix/revue-a2` (4493305), test `TestVentilationSourceVictimeParTag` (etiquette research), archive des films du poste en lecture seule, un film a la fois, 5 811 s. Lignes publiees des origines `source-victime` et `source-autre-joueur`, par tag de la source retenue et classe de `damagetag/data/labels.tsv` (verifie).

```
films decodes 1462, sans carte (saut) 168, refuses 1

origine source-victime : 2356 lignes
tag		zone		classe			lignes	films
00403594	fort	DEGAT_GLOBAL		660	390
acd1cff4	fort	ARME		271	213
d468178e	fort	ARME		244	176
da3b5ba4	fort	GRENADE		223	196
00404748	fort	GRENADE		143	132
5eaa815c	fort	ARME		105	66
fca02b3c	fort	GRENADE		88	83
ba5ac78e	fort	ARME		82	76
eea85c26	fort	ARME		77	71
0e7eac6d	fort	ARME		56	52
0d203522	fort	OBJET_EXPLOSIF		41	37
ee2d686d	fort	GRENADE		34	34
e1f38ea2	fort	ARME		32	29
0000005f	sous 0x10000	INCONNU		29	27
d60cb047	fort	ARME		27	26
000162eb	fort	GRENADE		23	23
003ce738	fort	ARME		19	19
366522a6	fort	VEHICULE		18	17
13ff7bdf	fort	ARME		16	15
3b3b3d40	fort	VEHICULE		16	15
5e389b5d	fort	OBJET_EXPLOSIF		16	15
15cdba9d	fort	OBJET_EXPLOSIF		15	14
c14e9cea	fort	OBJET_EXPLOSIF		15	14
c8681ecf	fort	GRENADE		15	14
0000d627	sous 0x10000	GRENADE		12	12
feac2551	fort	OBJET_EXPLOSIF		12	12
0000d57e	sous 0x10000	ARME		10	10
00426796	fort	VEHICULE		6	6
64498648	fort	INCONNU		6	6
e9941862	fort	ARME		6	6
dc02c252	fort	OBJET_EXPLOSIF		5	4
1fc1a4e6	fort	ARME		4	4
d2ffec3f	fort	VEHICULE		4	4
4785ef5e	fort	ARME		3	3
557a2b6c	fort	DEGAT_GLOBAL		3	3
f712c64a	fort	VEHICULE		3	3
00000027	sous 0x10000	DEGAT_GLOBAL		2	1
28907150	fort	VEHICULE		2	2
5dd828f2	fort	ARME		2	2
60c0da7c	fort	ARME		2	2
c278a727	fort	INCONNU		2	2
1ed34604	fort	ARME		1	1
3584ae71	fort	ARME		1	1
59255106	fort	GRENADE		1	1
5a4450e4	fort	VEHICULE		1	1
7d012346	fort	ARME		1	1
a21bf18a	fort	VEHICULE		1	1
a6e597d1	fort	INCONNU		1	1

origine source-autre-joueur : 73 lignes
tag		zone		classe			lignes	films
0000005f	sous 0x10000	INCONNU		55	45
da3b5ba4	fort	GRENADE		6	5
557a2b6c	fort	DEGAT_GLOBAL		4	4
f3c1f9a8	fort	ARME		3	3
00403594	fort	DEGAT_GLOBAL		2	2
0000b2a5	sous 0x10000	INCONNU		1	1
0000d627	sous 0x10000	GRENADE		1	1
d1e01803	fort	ARME		1	1

```

## Lecture

- Tags faibles (sous 0x10000) retenus : `0000005f` (84 lignes, justifie), `0000d627` (13, justifie), `0000d57e` (ARME, 10), `00000027` (DEGAT_GLOBAL, 2 lignes, 1 film), `0000b2a5` (INCONNU, 1 ligne).
- Decision du pilote : sous 0x10000, n admettre que `0000005f`, `0000d627` et les classes ARME ou GRENADE ; au plus 3 lignes du parc perdent ce repli.
- 168 films sautes faute de faits cuits (carte inconnue) : la ventilation couvre 1 462 films sur 1 631 de l archive.
