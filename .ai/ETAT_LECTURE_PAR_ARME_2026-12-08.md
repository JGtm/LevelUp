# Lecture par arme — étape 0 : mesure et diagnostic (2026-12-08)

Lecture seule. Aucun correctif, aucun fichier écrit dans un dépôt, aucun film ni rejeu modifié.
Chaque affirmation est marquée **vérifié** (relu, mesuré ou rejoué) ou **déduit** (avec ce qui la vérifierait).
Les joueurs sont numérotés (`J<n>` = ligne n de `joueurs.tsv`), jamais nommés.

## 0. Suppositions et limites

- L'API ne donne que deux nombres par joueur et par match (tirs, touches), jamais par arme. Toute attribution d'un écart à une arme est donc **déduite**, sauf quand le joueur n'a tiré qu'avec cette arme.
- « Faux » = joueur à 20 tirs API ou plus dont la précision du film s'écarte de plus de 3 points de celle de l'API. Je recalcule 71,0 % de justes en Fiesta 1.13 (l'outil du dépôt dit 70,7 %, 12 joueurs d'écart sur 3 868, cause non cherchée) et 90,6 % en classique 1.13 (identique).
- « Reste de l'API » pour une arme = tirs (ou touches) de l'API moins le bilan des autres armes du joueur. Ce reste porte le bruit des autres armes : environ ±5 tirs et 0 à 5 touches par joueur (vérifié sur les joueurs au Crémateur de base, section 2.3). Il ne tranche donc rien sur une arme peu utilisée.
- Le parc mesuré est celui du poste : 1 463 rejeux v1.9.2, 13 826 joueurs à 20 tirs API ou plus.

## 1. Classement des armes par erreur causée

### 1.1 Méthode (déduite)

Trois lectures, qui se recoupent :

1. **Modèle linéaire** : la probabilité d'être faux est expliquée par le poids de chaque arme chez le joueur (moyenne de sa part des tirs et de sa part des touches du bilan), sans constante, coefficients positifs. Le coefficient d'une arme est le taux de faux d'un joueur qui n'aurait qu'elle. Gain = somme sur les joueurs de (coefficient − 0,03) × poids ; 0,03 est le taux d'une arme bien lue (MA40 et Sidekick en classique 1.13). Stabilité contrôlée sur deux moitiés de matchs.
2. **Exposition** : taux de faux des joueurs dont l'arme pèse 15 % ou plus, contre ceux qui ne l'ont pas ; cause du faux (juste si l'on remplace les tirs par ceux de l'API, ou les touches) ; sens médian de l'écart.
3. **Simulation**, quand une lecture de remplacement existe dans le rejeu (Rayon de Sentinelle seulement) : on recalcule la précision du joueur avec cette lecture et on recompte les faux. C'est la seule estimation mesurée.

Le gain du modèle est une **attribution**, donc un plafond : un joueur faux par deux armes est partagé entre elles.

### 1.2 Vue d'ensemble (vérifié)

| Groupe | Joueurs | Faux | Cause : tirs seuls | touches seules | les deux | l'un ou l'autre suffit |
|---|---|---|---|---|---|---|
| Fiesta 1.13 | 3 868 | 1 123 | 241 | 638 | 108 | 136 |
| Classique 1.13 | 6 132 | 577 | 252 | 244 | 41 | 40 |
| Versions anciennes (tous modes) | 3 826 | 2 083 | 420 | 937 | 676 | 50 |

En Fiesta, l'erreur vient d'abord des touches. En classique, tirs et touches pèsent autant.

### 1.3 Tableau des armes, version 1.13 (gain = joueurs faux attribués ; déduit)

| Rang | Arme | Gain 1.13 | dont Fiesta | dont classique | Versions anciennes | Sens de l'écart (vérifié sur les joueurs exposés) |
|---|---|---|---|---|---|---|
| 1 | Disrupteur `0x84bd29ed` | 251 | 235 | 16 | 35 | Fiesta : touches en trop (+7,9 % médian chez les faux), tirs manquants (−4,2 %) ; 47 % de faux chez les exposés contre 25 % sans l'arme |
| 2 | Rayon de Sentinelle `0xa0955e9e` | 224 (simulé : 195) | 141 (simulé : 103) | 83 (simulé : 92) | 164 | Classique : tirs manquants (−34,7 % médian), touches justes ; 45 % de faux chez les exposés contre 8 % |
| 3 | Crémateur `0x230447b1` | 161 | 153 | 8 | 19 | Fiesta : touches en trop (+12,9 %), tirs justes ; 39 % de faux contre 26 % |
| 4 | Armes de véhicule (touches publiées sans arme) | 140 | 38 | 102 | 333 | Tirs manquants (−47 % en classique) ; 81 % de faux chez les exposés contre 6 % |
| 5 | Needler `0xb533957e` | 90 | 63 | 27 | 43 | Fiesta : touches en trop (+7,1 %) |
| 6 | Ravageur `0xc30d87c7` | 87 | 53 | 34 | 35 | Classique : touches manquantes (−12,6 %) |
| 7 | M41 SPNKr `0x71ab0a2c` | 73 | 51 | 22 | 39 | Fiesta : touches manquantes (−13,2 %) |
| 8 | Fusil électrique `0x9387a8b9` | 63 | 53 | 10 | 67 | Fiesta : touches en trop (+11,5 %), tirs manquants (−2,7 %) |
| 9 | Empaleur `0x0d20c469` | 48 | 44 | 4 | 20 | non établi (peu de joueurs exposés) |
| 10 | Fusil traqueur `0xdaf193c7` | 43 | 43 | 0 | 21 | Fiesta : 44 % de faux contre 28 % |
| 11 | Déchiqueteur `0x80977ba5` | 39 | 39 | 0 | 11 | Fiesta : touches en trop (+7,1 %) |
| 12 | Hydra `0x767db96d` | 37 | 18 | 19 | 60 | non établi |
| 13 | SPNKr à combustible `0x9d6aaed2` | 32 | 1 | 31 | 27 | Classique : touches manquantes (−9,0 %) |
| 14 | Mutilateur `0xd7915565` | 28 | 2 | 26 | 0 | non établi |
| 15 | Variante du Bandit `0x2fb21c87` | 21 | 3 | 18 | 155 | Classique 1.13 : 35 % de faux contre 8 % ; surtout versions anciennes |

Armes bien lues en 1.13 (gain inférieur à 15) : MA40, BR75, Sidekick, Commando, S7 Sniper, Bandit `0x6acdc44d`, Carabine à impulsion, Pistolet à plasma, Calcineur, Bulldog, Marteau antigravité.

Table complète : `classement/analyse.txt` et `classement/classement_113.tsv`.

### 1.4 Ce que le classement ne dit pas

- **Versions anciennes** : les « armes » en tête y sont le MA40 et le BR75 (164 et 155 joueurs). Ce n'est pas un défaut d'arme : la lecture y est arrêtée (versions 1.8 et 1.10 : 0 joueur suffisant sur 962 ; 1.9 : 8 sur 67 ; vérifié) ou partielle (1.11). C'est un chantier à part, pas un item par arme.
- **Modes à armes aléatoires rangés « classique »** (vérifié) : `Husky Raid` et `Super Husky Raid` ne contiennent pas « fiesta » dans leur nom ; l'outil les compte en classique (49 joueurs, 23 faux).
- Les modes à véhicules portent l'essentiel du rang 4 (vérifié) : `BTB Heavies:Slayer` 50 % de faux, `Total Control` 62 %, `One Flag CTF` 46 %.

## 2. Diagnostic des trois premières armes

### 2.1 Rayon de Sentinelle — deux causes trouvées, toutes deux dans le décodeur (vérifié)

**Ce que le film écrit.** Aucun message de tir. Chaque cartouche tirée baisse le chargeur d'une unité, et le canal des munitions des trames delta écrit une lecture par cartouche (deux par image, soit 60 par seconde). Les rafales (`bursts[]`) disent quand la gâchette est tenue. Les touches arrivent par paires de messages et sont justes (k = 1,00).

**Cause 1 : le canal des munitions est refusé pour tout le film dès qu'un Rayon plein y est tiré.**

- `internal/grammar/inventory_delta_ammo.go` du décodeur : `invDeltaMagEnvelope = 120`. Un film dont 1 % des chargeurs lus dépassent 120 est jugé « contaminé » et son canal delta est refusé en bloc (`refuseAmmoIfContaminated`). Vérifié par lecture du code.
- Le Rayon de Sentinelle a un chargeur de 250 en mode classique (lectures d'image-clé du film `f447bb2d` : chargeur 250, réserve 475 ; rechargement par pas de 50). Vérifié.
- En classique 1.13, 145 matchs sur 739 ont le canal refusé. 139 de ces 145 contiennent des rafales de Rayon ; parmi les 594 matchs non refusés, 5 seulement en contiennent. Vérifié (`brut.tsv`). Le refus est donc causé par le Rayon, pas par une dérive de lecture.
- En Fiesta, le Rayon naît avec peu de cartouches (38 + 25 sur `000d5950`), reste sous 120, et le canal passe : 12 refus sur 467 matchs. Vérifié.
- Quand le canal est refusé, le bilan retombe sur le repli (sauts du numéro de tir recouverts par une rafale), qui perd l'essentiel : sur 231 joueurs classiques au Rayon, 49,8 % seulement sont à 10 % du reste de l'API. Vérifié.

**Preuve sur film** (copie du décodeur v1.9.2, enveloppe levée à 255, instrument `instrument/zz_lecture_par_arme_test.go.txt`, lecture seule des chunks) :

| Film | Constat (vérifié) |
|---|---|
| `f447bb2d` (Slayer, 1.13) | 4 245 chargeurs lus. 2 295 dépassent 120 : tous sur un emplacement qui tient le Rayon (7 au moment d'un échange d'arme, imprécision de mon calage). Les autres armes restent dans leur chargeur réel (36, 12, 15, 8). Le film n'est pas contaminé. |
| `f447bb2d`, trois joueurs | Baisses du chargeur du Rayon : 807, 1 320, 55. Reste de l'API : 807, 1 331, 57. Bilan actuel : 559, 349, 56. Le deuxième joueur tire 220 cartouches après la fin de la manche (image 15182), que l'API ne compte pas. |
| `ed8adf67` (Slayer, 1.13) | Baisses : 543, 154, environ 359. Reste de l'API : 543, 147, 399. Bilan actuel : 543, 0, 145. |

Instants : `f447bb2d`, vie 599 du joueur J13524, rafale des images 13647 à 13702 ; à l'image 13686, le chargeur lu vaut 172 pour une réserve de 250.

**Cause 2 : la première vie du match n'a pas de dotation de naissance, donc ses munitions ne sont rattachées à aucune arme.**

- `replay/bilan_munitions.go` (`armesDesEmplacements`) ne connaît l'arme d'un emplacement que par une dotation `src == "birth"` ou un changement d'arme. Vérifié par lecture.
- Film `31d5e7e7` (Fiesta 1.13) : les 9 premières vies (slots 512 à 520) n'ont pas de dotation de naissance. Le joueur J2725 naît avec un Rayon (dotation d'image-clé à l'image 91 : Rayon en premier), tire 154 images de rafale entre les images 1149 et 2610, et le canal delta écrit bien ses baisses (80, 79, 78…). Le bilan lui donne 159 tirs de Rayon pour un reste de l'API de 452. Vérifié.
- Sur le parc : 149 joueurs Fiesta 1.13 ont des rafales de Rayon sur une vie sans arme connue ; 118 sont faux. Vérifié (`orphelines.tsv`).

**Référence.** Le rejeu 3D place les coups du Rayon à la cadence du tag (60 par seconde) pendant que la gâchette est tenue (annexe `03_armes_speciales_rejeu_3d.md` du plan précédent). Mesuré ici : 1,82 tir API par image de rafale, soit 86,6 % des 231 joueurs classiques à 10 % du reste de l'API. La rafale est donc un bon repli, meilleur que l'actuel.

**Gain simulé (vérifié par recalcul avec les chiffres de l'API, version 1.13).**

| Correctif simulé | Joueurs rendus justes |
|---|---|
| Classique, matchs refusés : Rayon = 1,82 × images de rafale | 92 sur 114 faux ayant du Rayon |
| Fiesta, matchs refusés : même règle | 18 sur 33 |
| Fiesta, première vie : + 1,9 tir par image de rafale orpheline | 85 sur 118 |

Soit environ 195 joueurs : classique 90,6 % → 92,1 %, Fiesta 71,0 % → 73,6 % (déduit de ces comptes ; les deux lignes Fiesta peuvent se recouper de quelques joueurs). Versions 1.11 et 1.12 : 87 joueurs de plus par la première règle. La lecture exacte des baisses du chargeur fera au moins aussi bien que la rafale (déduit ; se vérifie par la mesure après correctif).

**Ce qui reste incertain.** Un joueur de `ed8adf67` reste 10 % sous l'API avec les baisses (359 contre 399), cause non cherchée. Les 25 films qui ont servi à régler la porte comptaient « 9 films contaminés, maximum 134 à 250 » : il faut vérifier qu'ils tenaient tous un Rayon avant de lever l'enveloppe. Les refus des versions anciennes peuvent être de vraies dérives.

### 2.2 Disrupteur — le film écrit tout, la règle de compte de l'API n'est pas établie

**Ce que le film écrit (vérifié, film `c0a82e88`, Husky Raid CTF 1.13, joueur J10685, images 838 à 962).**

- Un message de tir par pression : 32 tirs, espacés de 7 à 9 images (canon du tag : 4,29 tirs par seconde).
- Un message de dégât par coup direct : effet `5f4f28f1` (arme de base) ou `7fe3cedc` (variante de Fiesta). 13 messages.
- Un dégât continu, effet `7e6a7461` : un message par image et par victime. Il démarre au quatrième coup direct d'affilée (coups aux images 846, 855, 863, 886 ; premier message à l'image 887) et dure jusqu'à l'image 962. La valeur des messages change après chaque nouveau coup direct (images 893, 901, 910).
- Une zone, effet `eea85c26`, absente de ce film.
- Aucun projectile créé, aucune touche sur objet pour ce joueur.

**Où l'information se perd.** Le bilan compte un tir par message de tir et, pour les touches, des coefficients ajustés : coup direct × 1,4, zone × 0,7, dégât continu × 0 (`precisionrules/data/regles.tsv`, statut « ajusté »). Ces coefficients sont des moyennes : ils donnent le bon total sur le parc et un mauvais nombre par joueur. C'est ce qui fait du Disrupteur la première arme du classement.

**Indices (vérifiés, mais faibles).**

| Joueur (autres armes : MA40, BR75, Sidekick, Commando seulement) | Tirs écrits → reste API | Coups directs → reste API | Dégât continu |
|---|---|---|---|
| `d62778f5` J11861 | 31 → 32 | 9 → 10 | aucun |
| `0727867d` J460 | 39 → 37 | 10 → 10 | aucun |
| `75f1188f` J6564 | 42 → 45 | 19 → 24 | 1 épisode, 4 coups directs pendant l'épisode |
| `cb55aa4c` J11200 | 38 → 45 | 16 → 22 | 2 épisodes, 5 coups directs pendant |
| `c0a82e88` J10685 | 32 → 35 | 13 → 16 | 1 épisode, 3 coups directs pendant |
| `e232ffce` J12538 | 34 → 44 | 2 → 22 | aucun (cas à part, inexpliqué) |

Sans dégât continu, le film et l'API s'accordent. Avec, l'API compte quelques tirs ET quelques touches de plus, en nombre voisin. Sur 62 joueurs classiques, « tirs écrits + 2,7 par épisode » met 53,7 % des joueurs à 10 % du reste de l'API, contre 37,1 % pour les tirs écrits seuls.

**Hypothèse de lecture (déduite, non prouvée).** Chaque application du dégât continu (son démarrage, puis chaque coup direct porté pendant qu'il court) vaut un tir et une touche de plus à l'API. Tout est déjà dans le film : la règle se calcule sur les messages, sans coefficient.

**Ce qui la vérifierait.** Les écarts du tableau (+3 à +7) sont du même ordre que le bruit des autres armes (±5). Il faut une vérité par construction : un match d'essai où un joueur ne tire qu'au Disrupteur (item E du plan). Trois scénarios suffisent : tirs dans le vide, coups isolés sur une cible, quatre coups d'affilée et plus.

### 2.3 Crémateur — les tirs sont justes, les touches de la variante de Fiesta ne se lisent pas dans le rejeu

**Ce que le film écrit (vérifié, film `9a8d7d9b`, Super Husky Raid CTF 1.13, joueur J8120, images 446 à 1228).**

- Un message de tir par pression (12).
- Un projectile primaire créé par tir : type `218acc87` (variante de Fiesta) ou `83314c19` (arme de base). 12.
- Pour la variante de Fiesta seulement, des projectiles secondaires `95c04ef6` lâchés pendant le vol du primaire, environ un toutes les 8 images, vie de 12 à 13 images. 21.
- Un message de dégât de zone `0e7eac6d` par victime touchée. 3.
- Des touches sur objet quand il y en a (0 ici ; 23 pour le joueur J8253 de `9ba7c3cd`).

**Tirs : justes (vérifié).** L'API compte un tir par projectile créé. Joueurs qui n'ont que le Crémateur : 33 projectiles contre 35 tirs API (J8120), 37 contre 37 (J8253).

**Où l'information se perd : les touches.** Le bilan compte les messages de zone plus 0,55 touche par secondaire créé (coefficient ajusté). Sur les deux joueurs qui n'ont que cette arme :

| Joueur | Touches API | Messages de zone | Secondaires | Touche API par secondaire | Bilan actuel |
|---|---|---|---|---|---|
| `9a8d7d9b` J8120 | 26 | 3 | 21 | 1,1 | 15,6 |
| `9ba7c3cd` J8253 | 19 | 5 | 24 | 0,58 | 18,2 |

Le même coefficient ne peut pas donner les deux. J8120 a 23 touches à l'API que rien, dans le rejeu, n'explique : aucun message de dégât sur un joueur, un objet, un véhicule ou lui-même. L'API compte donc une touche pour un secondaire sur un critère que le rejeu ne porte pas.

**Pistes testées sans succès (vérifié, 994 joueurs Fiesta).** Secondaire à vie courte ; secondaire ou primaire dont la fin tombe sur un dégât à un joueur ou à un objet ; touches sur objet par nature. Aucune n'améliore la part de joueurs à 10 % du reste de l'API (28 à 29 % dans tous les cas).

**Hypothèse de lecture (déduite).** Le film écrit la fin de chaque projectile (la couche `projectiles[]` porte une détonation lue, `detoLue`). L'API compte probablement une touche quand le secondaire détone sur une surface « touchable » plutôt qu'à la fin de sa vie. À chercher dans le record de fin du projectile, pas dans les messages de dégât.

**Ce qui la vérifierait.** Instrumenter la lecture de la fin des projectiles `95c04ef6` sur `9a8d7d9b` (images 446 à 1228) et comparer ce qui distingue les secondaires de J8120 de ceux de J8253. Puis un match d'essai au Crémateur seul (item E).

**Crémateur de base (classique).** Sur 28 joueurs dont les autres armes sont bien lues : 412 tirs écrits pour 349 au reste de l'API, 160 messages de zone pour 236 touches au reste de l'API. Ces écarts sont de l'ordre du bruit des autres armes (le MA40 est sur-compté d'environ 2 %, les touches du film sont 0 à 5 sous l'API par joueur). Rien à conclure sans match d'essai.

### 2.4 En plus : les armes de véhicule (rang 4, vérifié pour le constat, déduit pour la cause)

Les « touches sans arme » des modes classiques sont des armes de véhicule : effets `f712c64a` (Ghost, 4 452 touches chez les joueurs concernés), `003f582d` (tourelles, 885), `fa4fad21` (Banshee, 690), `382cafaf` (mitrailleuse, 611). Leurs touches entrent au bilan, leurs tirs non : −47 % de tirs chez les faux exposés. Le décodeur sait déjà poser les tirs des joueurs embarqués (`replay/vehicle_shots.go`) ; ils ne sont pas comptés au bilan. À vérifier par lecture de `replay/bilan_tirs.go`, que je n'ai pas instruite.

## 3. Proposition de plan

Une seule montée du décodeur et une seule régénération du parc (règle 19). Preuve commune : `diag-precision-film` avant et après, sur une copie de la base.

| Item | Contenu | Gain attendu (1.13) | Preuve |
|---|---|---|---|
| **A. Rayon : porte du canal des munitions** | Ne plus refuser un film parce qu'un Rayon y est plein. Borne du chargeur par arme tenue (250 pour le Rayon, lue dans le tag par la brique des fichiers du jeu), ou porte jugée après rattachement à l'arme. | ≈ 92 joueurs classiques, 18 Fiesta ; 87 en 1.11 et 1.12 | Test sur `f447bb2d` : tirs du Rayon 807, 1 320 et 55. Les 9 films « contaminés » du corpus de la porte relus un par un. Mesure : classique ≥ 92 %. |
| **B. Rayon : arme de la première vie** | Lire l'arme d'un emplacement dans la dotation d'image-clé quand la naissance manque. | ≈ 85 joueurs Fiesta | Test sur `31d5e7e7`, joueur J2725 : Rayon ≈ 450 tirs au lieu de 159. |
| **C. Rayon : repli par la rafale** | Quand les baisses manquent encore : durée de rafale × cadence du tag, marquée approximative, à la place des sauts du numéro. Rien après la fin de manche. | inclus dans A et B (filet) | Part des joueurs au Rayon à 10 % du reste de l'API : 49,8 % → 85 % au moins. |
| **D. Armes de véhicule** | Compter au bilan les tirs des joueurs embarqués, sous une ligne d'arme de véhicule ; nommer l'arme des touches. | ≤ 102 classiques, ≤ 38 Fiesta (attribution) | Mesure sur `BTB Heavies`, `Total Control`, `One Flag CTF` : 50 à 62 % de faux aujourd'hui. |
| **E. Matchs d'essai, vérité par construction** | Parties personnalisées où un joueur ne tire qu'une arme, scénarios courts. D'abord Disrupteur, Crémateur (les deux variantes), Needler ; puis Fusil électrique, Ravageur, SPNKr, Hydra, Empaleur. | débloque F, G, H | Pour chaque arme : tirs et touches de l'API égaux à la règle, sans coefficient. |
| **F. Disrupteur** | Remplacer les coefficients 1,4 et 0,7 par la règle des applications du dégât continu, si E la confirme. | ≤ 251 (attribution) ; 100 au moins (excès de faux chez les exposés) | Mesure avant/après ; joueurs du tableau 2.2. |
| **G. Crémateur de Fiesta** | Lire la fin des secondaires et compter la touche sur le critère trouvé. | ≤ 161 ; 65 au moins | J8120 : 26 touches ; J8253 : 19. |
| **H. Armes suivantes** | Needler, Ravageur, SPNKr, Fusil électrique, dans l'ordre du tableau, chacune après son match d'essai. | 63 à 90 chacune (attribution) | Idem. |
| **I. Outil de mesure** | Ajouter à `diag-precision-film` le bilan par arme et le classement de ce rapport ; ranger `Husky Raid` avec les modes à armes aléatoires. | aucune précision, mais la preuve de chaque item | Le tableau 1.3 sort de l'outil du dépôt. |

Ordre conseillé : A, B, C et I tout de suite (cause prouvée, gain mesuré). E dès que possible, car il conditionne F, G et H. D en parallèle.

Hors de ce plan : les versions 1.8 à 1.10 (lecture arrêtée, pas un défaut d'arme) et le filtre de suffisance.

## 4. Commandes rejouables

Dossier : `<dossier de travail>/`. Outil : `classement/` (Go, bibliothèque standard seule).

```bash
cd classement && export GOCACHE=<cache go dédié> && go build -o classement.exe .
R=<dossier des rejeux>/halo_infinite/<empreinte> ; J=../../mesure192/out/joueurs.tsv
./classement.exe extract  $R $J bilan_armes.tsv    # bilan par joueur et par arme (2 min)
./classement.exe extract2 $R $J brut.tsv           # comptes bruts : tirs, dégâts, créations, rafales, canal refusé
./classement.exe extract3 $R $J orphelines.tsv     # rafales du Rayon sur une vie sans arme connue
./classement.exe extract4 $R $J fin.tsv            # Disrupteur (dégât continu) et Crémateur (fin des projectiles)
./classement.exe analyse bilan_armes.tsv > analyse.txt                      # sections 1.2 à 1.4
REFUS=1 ./classement.exe focus bilan_armes.tsv brut.tsv classique tirs 0xa0955e9e 60 "rafale_frames:0xa0955e9e"
./classement.exe munitions <rejeu.json> <delta.tsv> bilan_armes.tsv         # section 2.1, preuve sur film
```

Instrument du décodeur (section 2.1) : copier le décodeur v1.9.2 du cache des modules, passer `invDeltaMagEnvelope` à 255 et `invDeltaResEnvelope` à 2047, déposer `instrument/zz_lecture_par_arme_test.go.txt` sous `internal/grammar/` (extension `.go`), puis :

```bash
ZZ_FILM=<archive des films>/film_chunks/f447bb2d ZZ_OUT=f447bb2d_delta.tsv CGO_ENABLED=0 \
  go test ./internal/grammar/ -run '^TestZZMunitionsDelta$' -count=1 -v
```

Sorties gardées : `f447bb2d_delta.tsv`, `ed8adf67_delta.tsv`, et les TSV de `classement/`.

## 5. Ménage et incidents

- Copie du décodeur, rejeux décompressés et binaires supprimés. Aucune cuisson de film n'a été lancée : les films n'ont été lus que par l'instrument, sans verrou ni écriture.
- **Incident 1** : en nettoyant, j'ai lancé `go clean -cache` une fois sans `GOCACHE`. Le cache de compilation Go par défaut du poste (`AppData/Local/go-build`) est vidé. Aucune donnée perdue ; la prochaine compilation qui l'utilise repartira de zéro. Les caches dédiés (`go-build-prec-*`, `go-build-v192`…) ne sont pas touchés.
- **Incident 2** : une ligne `python -` tapée par erreur a lancé l'interpréteur sans script ; il n'a rien exécuté et a été arrêté. Aucun Python n'a été écrit.
- Le modèle « biais + variance par arme » essayé en plus a été écarté : mal calibré (1 963 faux attendus pour 1 123 réels en Fiesta).
