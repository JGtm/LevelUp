# Mesure : notre décodeur v1.12.2 contre la copie du contributeur (Hindsight)

Date : 2026-12-29. Lecture seule. 63 films décodés avec les deux, aucun échec d'un côté ni de l'autre.
« vérifié » = chiffre sorti d'une commande de cette mesure. « déduit » = raisonné sans preuve.

## 1. En bref

Trois sujets prioritaires :

| Sujet | Résultat | Sens |
|---|---|---|
| Vieux films 1.8 et 1.4 | nous ne lisons AUCUN message de la vue A, lui 94,2 % (1.8) et 84,3 % (1.4.1) des listes jusqu'au bout | lui meilleur (vérifié) |
| Vieux films 1.9 et 1.10 | 88,9-89,4 % chez nous, 89,2-89,8 % chez lui ; même nombre de tirs et de dégâts lus | écart négligeable sur ce sujet (vérifié) |
| CTF, événements par joueur | il manque moins d'événements chez lui, surtout en grande bataille (BTB) ; aucun événement en trop des deux côtés | lui meilleur (vérifié) |
| CTF, portages dessinés | il en perd beaucoup : temps porteur faux de 1 429 s contre 565 s chez nous | lui nettement moins bon (vérifié) |
| Socles d'armes | 969 aperçus holographiques qu'il écarte et que nous montrons comme arme présente | lui meilleur (déduit, forte présomption) |

Autres régressions de sa version : lignes de score absentes en BTB et pour les partants, statistiques et couches non publiées, décodage deux
fois plus lent.

## 2. Méthode

- Nous : `cmd/replay-build` de LevelUp (worktree 8.4.0), décodeur `v1.12.2`, faits du match exportés par `levelup replay-facts-export`
  depuis une copie de la base, catalogues de LevelUp.
- Lui : un petit programme qui appelle son `internal/build` (même chemin que sa sous-commande `decode`), compilé depuis son commit
  `4a2f260e` par surcouche (aucun fichier de son dépôt modifié). Mêmes faits, même catalogue de cartes, zones et socles de drapeau tirés
  de notre catalogue d'objectifs comme son import le fait depuis la variante de carte. La catégorie de mode est déduite du nom de
  variante (son produit la reçoit de l'API).
- Deux décodages au plus à la fois, priorité « inférieure à la normale » pour les deux. Durée et pic mémoire mesurés de l'extérieur, une
  seule passe par film. Les durées citées viennent de la première passe, les contenus de son côté d'une seconde passe (avec zones et socles).
- Vue A : passe des têtes de paquet ajoutée dans des COPIES des deux décodeurs (bac à sable) ; « portée » = lue jusqu'à son terminateur,
  rapportée aux paquets qui annoncent une liste. Sur 99 films (tous les 1.8 à 1.10 présents en base, plus l'échantillon).
- Oracle : chiffres de l'API dans une copie des bases. Vies : morts publiées par NOTRE document, les mêmes pour les deux côtés.
- Programmes et tableaux gardés : `C:/Users/Guillaume/AppData/Local/Temp/claude/s/928362192579/scratchpad/mesure-decodeurs`.

## 3. Parc par build (1 631 films, vérifié)

| Build | 1.4.1 | 1.5.1 | 1.8 | 1.9 | 1.10 | 1.11 | 1.12 | 1.13 | sans build (v31, v33) | illisible |
|---|---|---|---|---|---|---|---|---|---|---|
| Films | 1 | 1 | 13 | 5 | 41 | 57 | 147 | 1 359 | 5 | 2 |

Les builds 1.8 à 1.10 font 59 films, soit 3,6 % du parc.

## 4. Vieux films : vue A, tirs, touches

### 4.1 Vue A (vérifié)

| Build | Films | Listes annoncées | Portées nous | Portées lui | Messages lus nous / lui | Tirs lus (genre 36) | Dégâts lus (genre 0) | Morts lues (genre 85) |
|---|---|---|---|---|---|---|---|---|
| 1.4.1 | 1 | 4 956 | 0 % | 84,3 % | 0 / 9 011 | 0 / 1 723 | 0 / 1 534 | 0 / 2 |
| 1.8 | 13 | 97 273 | 0 % | 94,2 % | 0 / 291 671 | 0 / 35 153 | 0 / 23 917 | 0 / 1 007 |
| 1.9 | 3 | 21 763 | 89,4 % | 89,8 % | 59 108 / 60 503 | 9 055 / 9 056 | 7 660 / 7 663 | 295 / 295 |
| 1.10 | 34 | 378 111 | 88,9 % | 89,2 % | 1 106 812 / 1 151 429 | 157 903 / 157 963 | 122 507 / 122 520 | 4 740 / 4 749 |
| 1.11 | 2 | 25 883 | 86,6 % | 86,7 % | 76 106 / 78 608 | 12 665 / 12 670 | 7 996 / 7 999 | 385 / 385 |
| 1.12 | 4 | 13 721 | 94,5 % | 94,7 % | 41 695 / 42 319 | 5 196 / 5 196 | 1 479 / 1 479 | 184 / 185 |
| 1.13 | 40 | 244 017 | 89,2 % | 89,3 % | 552 176 / 574 886 | 110 323 / 110 263 | 49 004 / 49 026 | 2 542 / 2 545 |
| sans build | 2 | 22 271 | 0 % | 0 % | 0 / 0 | 0 / 0 | 0 / 0 | 0 / 0 |

- En 1.9 et 1.10, le gain de messages (+2 à +4 %) est du même ordre qu'en 1.13 (+4 %) : il vient d'autres genres ouverts chez lui, pas
  des vieux films (déduit). Le défaut annoncé sur le message de tir n'y fait presque rien sur les tirs et les dégâts (vérifié).
- En 1.8, l'écart est total. Il mêle ses deux corrections (queue du tir et table des versions lue genre par genre) ; la mesure ne les
  sépare pas. Le refus de toute la vue A pour une seule version différente chez nous est la cause probable (déduit, voir l'inventaire E13).
- 1.13 : 30 films où il porte plus de vues, 7 où nous en portons plus. Ces 7 ne sont pas analysés.

### 4.2 Tirs et touches contre l'API (échantillon, vérifié)

Tirs = événements de tir du document attribués au joueur. Touches = messages de dégât du document attribués à l'auteur. Ce ne sont pas
les mêmes unités que l'API (armes à plombs, mêlée, grenades) : comparer les deux côtés, pas la valeur absolue.

| Build | Films | Tirs API | Tirs nous / lui | Somme des écarts par joueur, tirs (nous / lui) | Touches API | Dégâts attribués nous / lui |
|---|---|---|---|---|---|---|
| 1.8 | 7 | 30 336 | 14 256 / 18 861 | 16 080 / 11 641 | 11 249 | 0 / 13 022 |
| 1.9 | 1 | 6 390 | 3 128 / 3 191 | 3 280 / 3 223 | 1 902 | 1 824 / 2 587 |
| 1.10 | 6 | 59 039 | 34 525 / 36 024 | 24 584 / 23 115 | 21 704 | 8 770 / 19 384 |
| 1.11 à 1.13 | 46 | 166 158 | 136 637 / 136 646 | 31 873 / 31 810 | 66 004 | 74 365 / 74 892 |
| 1.4.1 et sans build | 3 | 30 104 | 1 428 / 1 671 | 28 676 / 28 433 | 8 553 | 0 / 402 |

- 1.8 : il récupère 4 605 tirs et des dégâts que nous n'avons pas du tout.
- 1.9 et 1.10 : sa couche `damages` et notre couche `damage` n'ont pas la même définition (la nôtre est calculée et filtrée). L'écart de
  dégâts attribués n'est donc PAS une preuve ; les messages lus sont identiques (4.1). Différent, non tranché.
- La précision par joueur (`shotStats`) n'est marquée « suffisante » chez nous sur aucun des vieux films de l'échantillon. Il ne publie
  pas cette couche du tout.

## 5. CTF

### 5.1 Événements manquants par rapport à l'API (26 films CTF, plus zones ; vérifié ; aucun excès nulle part)

| Statistique | Total API | Manquants nous | Manquants lui |
|---|---|---|---|
| Captures | 99 | 40 | 24 |
| Vols | 342 | 113 | 94 |
| Prises | 734 | 295 | 229 |
| Retours | 302 | 100 | 61 |
| Sécurisations | 452 | 148 | 108 |
| Aides à la capture | 86 | 45 | 31 |
| Porteurs tués | 220 | 94 | 65 |
| Rapporteurs tués | 93 | 32 | 93 (non publié) |
| Zones capturées / sécurisées | 385 / 91 | 110 / 21 | 110 / 21 |

- Événements d'objectif sans joueur : 203 chez nous, 126 chez lui (tous films). L'essentiel vient d'un CTF d'arène (`ade271ff`, 144
  contre 44). À l'inverse `58d09c44` en a 0 chez nous et 24 chez lui.
- Aucun film où il manque plus d'événements que nous, hors « rapporteurs tués ».
- Gains concentrés en BTB : `d3c26804` (1.8), `a8d61ba2` (1.11), `084a804d`, `e0c325d9`, `3274c610` (1.10), `58d09c44`, `4f77afc1` (1.13).
- En arène 4 contre 4 : les gains se limitent à `de6fba16` (1 prise, 1 retour) et `846044ba` (1 capture, 1 vol). Départs de joueur et
  prolongations de l'échantillon : mêmes manques des deux côtés.
- Compteur d'équipe (fausses lectures de vol) : aucun vol en trop chez nous sur cet échantillon, sa correction n'a rien à montrer ici.
- Même chez lui il reste beaucoup de manques en BTB (229 prises sur 734).

### 5.2 Portages de drapeau : régression chez lui (vérifié)

| Film | Portages nous / lui | Temps porteur nous / lui / API (s) |
|---|---|---|
| `a8d61ba2` | 43 / 14 | 210 / 56 / 201 |
| `084a804d` | 41 / 23 | 207 / 41 / 198 |
| `ade271ff` | 25 / 3 | 72 / 24 / 161 |

Somme des écarts par joueur au temps porteur de l'API (6 106 s) : 565 s chez nous, 1 429 s chez lui. Cause lue dans le journal de
`ade271ff` : 22 prises sur 25 sans joueur chez lui (`noBridge=22`), que nous nommons par l'entrée du tableau des scores
(`namedByEntry=22`). Sa copie n'a pas cette lecture.

## 6. Socles d'armes

Sur les 63 films, mêmes 1 117 socles des deux côtés. Occupations : 6 539 chez nous, 5 567 chez lui.

- Il publie 969 aperçus (`previews`). Leur durée jusqu'à la vraie arme : 482 à environ 30 s, 345 entre 30,5 et 40 s, 112 sous 30 s,
  30 au-delà (vérifié ; sa chaîne d'aperçus successifs explique une partie des longues, déduit).
- 1 100 de nos occupations n'ont pas d'équivalent chez lui : 858 sont dans sa liste d'aperçus ; 480 sont suivies chez lui, 30 s plus
  tard, d'une occupation que nous avons aussi (signature de l'aperçu). Chez nous 461 paires d'occupations sont espacées de 30,0 à
  30,45 s, contre 5 chez lui.
- Contre-épreuve : sur les 969 fenêtres d'aperçu, nous ne nommons une prise AVANT la vraie arme que 13 fois (10 films). Sur les 129
  aperçus de 30 s auxquels nous attachons une prise, 127 la datent après l'apparition de la vraie arme.
- Effet visible chez nous : l'arme est montrée présente environ 30 s trop tôt, et le compte à rebours s'arrête 30 s trop tôt (déduit du
  mode de calcul, non regardé à l'écran).
- Prises de socle : 6 039 contre 5 071, mais les prises avec un joueur nommé sont stables (3 143 contre 3 157). La baisse porte sur des
  prises anonymes.
- À vérifier avant reprise : 202 occupations retirées hors aperçus, dont 64 portent chez nous une prise nommée. Possible perte de vraies
  armes de son côté, non tranché.

## 7. Le reste

### 7.1 Temps et mémoire (vérifié, 63 films)

| | Nous | Lui |
|---|---|---|
| Durée totale | 324 s | 658 s |
| Durée médiane / maximale | 3,1 s / 22 s | 5,3 s / 93 s |
| Pic mémoire médian / maximal | 465 Mo / 2 540 Mo | 448 Mo / 2 342 Mo |

Notre chaîne fait pourtant plus de travail (catalogues, couches en plus). Les plus gros écarts sont sur les trois plus vieux films
(`a349fea8` 22 contre 93 s, `50247b26` 12 contre 56 s).

### 7.2 Frags, morts, aides et score (782 joueurs, lignes de score du document)

| Somme des écarts à l'API | Nous | Lui |
|---|---|---|
| Frags / morts / aides | 700 / 606 / 271 | 2 950 / 2 953 / 1 149 |
| Joueurs actifs sans ligne | 85 | 301 |
| Films dont le score final est juste | 43 sur 61 | 41 sur 61 |

Régression nette chez lui (vérifié) : en BTB il ne publie que 8 lignes de joueur sur 24 à 28 et ne rattache pas les camps (score final
vide sur `4f77afc1` et `a8d61ba2`) ; en arène il perd souvent les partants et remplaçants. Nos écarts viennent presque tous des 3 plus
vieux films et des modes chacun pour soi ou Baptême du feu, identiques des deux côtés. Les manches sont identiques.

### 7.3 Vies

| | Nous | Lui |
|---|---|---|
| Vies en plus / en moins par rapport à morts + 1 | 162 / 680 | 158 / 694 |
| Disparitions de plus de 5 s sans mort | 50 (901 s) | 48 (724 s) |
| Joueurs sans nom (pistes) | 658 | 657 |

Équivalent, léger mieux chez lui (`58d09c44`, `1a37bcc8`, `8e9fca5f`). Le cas précis du joueur seul immobile n'est pas dans
l'échantillon.

### 7.4 Crâne, lunette, équipement

- Portages du crâne : 197 des deux côtés ; écart au temps API 78 s chez nous, 72 s chez lui. Équivalent.
- Lunette, mêmes touches (les nôtres) pour les deux : lunette encore active après la touche 4 909 fois sur 6 741 chez nous, 3 218 sur
  5 311 chez lui ; temps total à la lunette 21 547 s contre 19 951 s. Différent dans le sens attendu de sa règle, non tranché : certaines
  armes gardent la lunette et je n'ai pas d'oracle.
- Équipement posé, épisodes, ramassages, changements d'arme, grenades : écarts inférieurs à 0,5 %. Projectiles : +1 % chez lui.

### 7.5 Forme du document (pas des défauts en soi)

- Schéma 157 chez nous, 176 chez lui. `damage` / `damages` ; `roundClock` présent chez les deux sous deux formes différentes.
- Chez lui seulement : `grenadeSwaps`, `controlSpans`, `killCauses` (chez nous dans un fichier à côté), `entityDamages`, `zoomReads`,
  `actions`, `equipmentActivations`.
- Chez nous seulement, donc PERDU si l'on prenait sa copie telle quelle : géométrie et structure de carte, `medals`, `scoreActions`,
  `hits`, `offUnitDamage`, `shotStats`, `reloads`, `chatter`, `announcements`, `gestures`, `attachments`, `projectileCreations`,
  `vitals`, `eliminations`, `respawnCountdowns`, `rules`, `zoneMarkers`. La géométrie vient des catalogues, pas du décodage.

## 8. Limites

- Échantillon de 63 films, pas le parc. Les CTF « en écart » ont été choisis d'après NOS rejeux existants : ils montrent bien nos
  manques et peu les siens.
- Une seule mesure de durée par film.
- Son programme hôte fait des enrichissements au moment de servir le document, non exécutés ici : seul le document du décodage est comparé.
- La mesure de la vue A ne passe que par les têtes de paquet ; elle dit ce que la grammaire sait lire, pas ce que chaque couche publie.
- Huit films 1.10 ou 1.9 du parc absents de la base ou sans carte connue ne sont pas tous dans la mesure de vue A (34 films 1.10 sur 41,
  3 films 1.9 sur 5) ; 2 films 1.10 passés sans carte.
- Rien n'a été regardé à l'écran.

## 9. Liste des films et résultats par film

Écart frags/morts/aides = somme des écarts à l'API sur le film. Drapeau = événements manquants.

| Film | Choisi comme | Mode | Build | Durée s (nous / lui) | Pic Mo (nous / lui) | Écart frags/morts/aides (nous ; lui) | Drapeau manquant cap/vol/prise/retour (nous ; lui) |
|---|---|---|---|---|---|---|---|
| bcb6d393 | temoin | CTF:Arena | HI_1_12_0 | 2.2 / 3.3 | 258 / 310 | 0/0/0 ; 10/12/2 | 0/1/0/0 ; 0/1/0/0 |
| fb1a1a72 | temoin | CTF:Arena | HI_1_13_0 | 5.0 / 9.1 | 568 / 483 | 0/0/0 ; 0/0/0 | 0/0/0/0 ; 0/0/0/0 |
| d9781168 | temoin | Oddball:Arena | HI_1_13_0 | 3.4 / 5.9 | 566 / 448 | 0/0/0 ; 0/0/0 | - |
| c75f33b8 | temoin | Assault:One Bomb | HI_1_13_0 | 2.6 / 3.9 | 305 / 301 | 0/0/0 ; 22/13/7 | - |
| bf15f7ab | temoin | Slayer:Arena | HI_1_13_0 | 2.8 / 4.2 | 400 / 352 | 0/0/0 ; 0/0/0 | - |
| 51ebbc0f | temoin | Oddball:Arena | HI_1_13_0 | 2.3 / 4.2 | 393 / 373 | 0/0/0 ; 0/0/0 | - |
| 084a804d | temoin | BTB Heavies:CTF | HI_1_10_0 | 13.4 / 25.2 | 1189 / 1266 | 0/0/0 ; 230/239/72 | 5/10/31/6 ; 4/7/11/3 |
| 0797ce72 | temoin | Slayer:Arena Super Fiesta | HI_1_13_0 | 1.9 / 3.4 | 333 / 341 | 0/0/0 ; 0/0/0 | - |
| 111fa685 | temoin | BTB:Fiesta Slayer | HI_1_10_0 | 7.0 / 13.8 | 596 / 624 | 0/0/0 ; 113/126/34 | - |
| e5adf7b2 | temoin | BTB:Fiesta Slayer | HI_1_11_0 | 7.2 / 13.9 | 588 / 659 | 0/0/0 ; 145/135/29 | - |
| 60ae07c4 | temoin | Ranked:Oddball | HI_1_8_0 | 5.1 / 7.7 | 580 / 591 | 0/0/0 ; 0/0/0 | - |
| a349fea8 | temoin | BTB Heavies:Total Control | sans build, v33) | 22.0 / 93.4 | 2540 / 2342 | 290/293/119 ; 290/293/119 | - |
| a521164d | temoin | BTB Heavies:Total Control | HI_1_4_1 | 5.5 / 22.9 | 457 / 405 | 101/106/41 ; 101/106/41 | - |
| 11de8353 | temoin | BTB:Fiesta Slayer | HI_1_9_0 | 5.3 / 9.0 | 559 / 544 | 0/0/0 ; 117/120/32 | - |
| 50247b26 | temoin | BTB:Slayer | sans build, v31) | 11.8 / 56.4 | 993 / 1092 | 150/154/91 ; 150/154/91 | - |
| bfecd02b | temoin | Team Slayer:Arena | HI_1_13_0 | 3.6 / 6.2 | 432 / 442 | 0/0/0 ; 0/0/0 | - |
| 4f77afc1 | temoin | BTB:CTF | HI_1_13_0 | 15.4 / 24.2 | 1182 / 1363 | 0/0/0 ; 154/199/82 | 2/13/4/6 ; 1/11/3/4 |
| 396cfc92 | temoin | Strongholds:Arena | HI_1_13_0 | 4.3 / 5.9 | 447 / 382 | 0/0/0 ; 0/0/0 | - |
| 0a247154 | temoin | Ranked:King of the Hill | HI_1_8_0 | 5.6 / 8.1 | 570 / 528 | 0/0/0 ; 0/0/0 | - |
| ade271ff | ctf-ecart-arena | CTF:Arena | HI_1_13_0 | 2.6 / 4.6 | 337 / 305 | 0/0/0 ; 16/15/6 | 3/8/37/7 ; 3/8/37/7 |
| 60320538 | ctf-ecart-arena | CTF:Arena | HI_1_13_0 | 1.6 / 2.8 | 200 / 200 | 0/0/0 ; 11/9/4 | 2/4/7/1 ; 2/4/7/1 |
| bc918a5a | ctf-ecart-arena | CTF:Arena | HI_1_13_0 | 5.6 / 10.4 | 816 / 728 | 0/0/0 ; 0/0/0 | 0/1/5/1 ; 0/1/5/1 |
| 3fa60771 | ctf-ecart-arena | CTF:Arena | HI_1_13_0 | 3.1 / 5.3 | 476 / 452 | 0/0/0 ; 3/1/0 | 0/1/6/0 ; 0/1/6/0 |
| 1a37bcc8 | ctf-ecart-arena | CTF:Arena Neutral Flag | HI_1_13_0 | 0.8 / 1.2 | 109 / 103 | 0/0/0 ; 2/4/0 | 2/2/2/0 ; 2/2/2/0 |
| 50f16538 | ctf-ecart-arena | CTF:Arena | HI_1_13_0 | 4.7 / 6.4 | 479 / 429 | 0/0/0 ; 6/8/2 | 1/2/1/0 ; 1/2/1/0 |
| 19ef6b04 | ctf-ecart-arena | CTF:Arena | HI_1_13_0 | 5.7 / 7.9 | 754 / 684 | 0/0/0 ; 6/2/2 | 1/1/0/1 ; 1/1/0/1 |
| cfb85a58 | ctf-ecart-arena | CTF:Arena | HI_1_13_0 | 3.0 / 4.9 | 402 / 333 | 0/0/0 ; 0/1/0 | 0/1/1/0 ; 0/1/1/0 |
| 846044ba | ctf-ecart-arena | CTF:Arena Neutral Flag | HI_1_13_0 | 1.5 / 2.2 | 163 / 178 | 0/0/0 ; 0/0/0 | 1/1/0/0 ; 0/0/0/0 |
| d3c26804 | ctf-ecart-btb | BTB:CTF | HI_1_8_0 | 15.7 / 31.1 | 1408 / 1343 | 0/0/0 ; 275/269/99 | 5/20/35/23 ; 1/14/28/12 |
| a8d61ba2 | ctf-ecart-btb | BTB Heavies:CTF | HI_1_11_0 | 12.1 / 26.7 | 1201 / 1219 | 0/0/0 ; 197/274/78 | 4/19/26/24 ; 2/16/15/13 |
| 3274c610 | ctf-ecart-btb | BTB:CTF | HI_1_10_0 | 11.9 / 20.5 | 910 / 966 | 0/0/0 ; 204/173/63 | 5/6/57/4 ; 2/6/49/2 |
| e0c325d9 | ctf-ecart-btb | BTB:CTF | HI_1_10_0 | 14.0 / 25.4 | 1139 / 1131 | 0/0/0 ; 244/258/104 | 5/12/37/15 ; 2/10/30/9 |
| 58d09c44 | ctf-ecart-btb | BTB:One Flag CTF | HI_1_13_0 | 17.9 / 29.7 | 2185 / 2337 | 0/0/0 ; 340/318/189 | 4/10/43/10 ; 3/8/32/7 |
| 400bb628 | ctf-depart | CTF:Arena | HI_1_13_0 | 3.6 / 6.1 | 437 / 495 | 0/4/2 ; 16/17/7 | 0/1/0/1 ; 0/1/0/1 |
| de6fba16 | ctf-depart | CTF:Arena | HI_1_13_0 | 1.4 / 2.2 | 214 / 217 | 0/0/0 ; 0/0/0 | 0/0/1/1 ; 0/0/0/0 |
| e6e4ba0b | ctf-depart | CTF:Arena | HI_1_13_0 | 4.2 / 7.4 | 538 / 515 | 0/0/0 ; 0/0/0 | 0/0/2/0 ; 0/0/2/0 |
| eb665a8f | ctf-long | CTF:Arena | HI_1_13_0 | 6.0 / 9.8 | 673 / 720 | 0/0/0 ; 0/5/0 | 0/0/0/0 ; 0/0/0/0 |
| 4a93f0e2 | ctf-long | CTF:Arena | HI_1_13_0 | 6.1 / 9.1 | 823 / 688 | 0/0/0 ; 0/0/0 | 0/0/0/0 ; 0/0/0/0 |
| 521c5c38 | ctf-long | CTF:Arena | HI_1_13_0 | 6.4 / 9.9 | 745 / 666 | 0/0/0 ; 0/0/0 | 0/0/0/0 ; 0/0/0/0 |
| 53ce4390 | ctf-sans-ecart | CTF:Arena | HI_1_13_0 | 4.6 / 7.1 | 597 / 578 | 0/0/0 ; 0/0/0 | 0/0/0/0 ; 0/0/0/0 |
| 008e1bba | ctf-sans-ecart | CTF:Arena | HI_1_13_0 | 0.9 / 1.4 | 138 / 130 | 0/0/0 ; 0/0/0 | 0/0/0/0 ; 0/0/0/0 |
| 43716616 | oddball | Oddball:Arena | HI_1_13_0 | 1.6 / 2.8 | 248 / 222 | 0/0/0 ; 0/0/0 | - |
| c88ec007 | oddball | Oddball:Arena | HI_1_13_0 | 2.9 / 5.3 | 465 / 494 | 0/0/0 ; 0/0/0 | - |
| 92f18088 | oddball | Ranked:Oddball | HI_1_12_0 | 2.4 / 4.3 | 395 / 436 | 0/0/0 ; 0/0/0 | - |
| 24dbb67d | oddball | Ranked:Oddball | HI_1_12_0 | 2.0 / 3.6 | 392 / 386 | 0/0/0 ; 0/0/0 | - |
| 75f1188f | koth | KOTH:Arena | HI_1_13_0 | 2.3 / 3.0 | 303 / 310 | 0/0/0 ; 0/0/0 | - |
| da2fd554 | koth | KOTH:Arena | HI_1_13_0 | 2.2 / 3.1 | 327 / 299 | 0/0/0 ; 0/0/0 | - |
| 5156838d | koth | KOTH:Arena | HI_1_13_0 | 2.2 / 3.0 | 306 / 335 | 0/0/0 ; 0/0/0 | - |
| 8076f97f | koth | KOTH:Arena | HI_1_12_0 | 2.0 / 2.6 | 250 / 235 | 0/0/0 ; 0/0/0 | - |
| 83fe35b3 | bases | Strongholds:Arena | HI_1_13_0 | 2.0 / 2.6 | 247 / 254 | 0/0/0 ; 0/0/0 | - |
| 9c94aeab | bases | Strongholds:Arena | HI_1_13_0 | 1.7 / 2.3 | 242 / 221 | 0/0/0 ; 0/0/0 | - |
| 305a6b15 | bases | Strongholds:Arena | HI_1_13_0 | 2.1 / 2.7 | 265 / 287 | 0/0/0 ; 10/8/1 | - |
| 8e9fca5f | bases | Strongholds:Arena | HI_1_13_0 | 2.7 / 3.5 | 341 / 358 | 0/0/0 ; 6/6/3 | - |
| 8e376cb1 | slayer | Team Slayer:Arena | HI_1_13_0 | 2.1 / 3.6 | 424 / 368 | 0/0/0 ; 0/0/0 | - |
| 67c5503d | slayer | Team Slayer:Arena | HI_1_13_0 | 2.8 / 5.1 | 558 / 506 | 0/0/0 ; 9/16/8 | - |
| 59b9f8ac | slayer | Slayer:Arena | HI_1_13_0 | 2.0 / 3.5 | 374 / 349 | 0/0/0 ; 0/0/0 | - |
| 9c55e275 | slayer | Slayer:Arena Super Fiesta | HI_1_13_0 | 2.4 / 4.1 | 491 / 452 | 0/0/0 ; 5/6/1 | - |
| 1950c59b | vieux | Arena:FFA Slayer | HI_1_8_0 | 2.0 / 3.5 | 314 / 338 | 26/26/9 ; 26/26/9 | - |
| 34bb3bc8 | vieux | Assault:Neutral Bomb Squad | HI_1_10_0 | 9.3 / 15.4 | 1056 / 1022 | 0/0/0 ; 109/117/55 | - |
| b6336eeb | vieux | Ranked:Slayer | HI_1_8_0 | 2.6 / 5.2 | 507 / 458 | 0/0/0 ; 0/0/0 | - |
| 610363ee | vieux | Community:Shotty Snipe Slayer FFA | HI_1_8_0 | 2.3 / 4.3 | 437 / 417 | 26/18/3 ; 26/18/3 | - |
| 2ce58582 | vieux | Ranked:Strongholds | HI_1_8_0 | 3.8 / 5.5 | 490 / 489 | 0/0/0 ; 0/0/0 | - |
| 8c12fd58 | vieux | Gruntpocalypse:Heroic KOTH | HI_1_10_0 | 8.9 / 16.2 | 1111 / 1451 | 107/5/6 ; 107/5/6 | - |
