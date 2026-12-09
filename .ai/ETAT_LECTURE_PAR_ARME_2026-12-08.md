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


---

# Étape 1 (2026-12-08) : règles de compte de l API par arme, estimées sur le parc

## Lecture par arme, étape 1 : comment l'API compte les tirs et les touches

Date : 2026-12-08. Périmètre : Disrupteur, Crémateur, Needler, armes de véhicule. Le Rayon de Sentinelle est hors étude.
Aucun match d'essai n'a été joué : tout vient du parc du poste (films, rejeux, base), en lecture seule.

Chaque affirmation porte « vérifié » (mesuré ou relu sur pièces) ou « déduit » (raisonné), avec ce qui la vérifierait.

## 1. Cadre de mesure

- L'API donne deux nombres par joueur et par match : tirs et touches. Un joueur est « juste » quand la précision tirée du film est à 3 points de celle de l'API. Seuls les joueurs à 20 tirs ou plus comptent.
- Base recalculée, version 1.13 du jeu (vérifié) : Fiesta 3 917 joueurs, 2 772 justes (70,8 %) ; classique 6 084 joueurs, 5 529 justes (90,9 %). Husky Raid est rangé avec Fiesta.
- Bruit de fond, joueurs classiques qui n'ont que des armes sûres (vérifié) : le film donne exactement le nombre de l'API pour 19 % des joueurs en tirs et 25 % en touches ; à 2 près pour 60 % et 74 %. Aucune règle ne fera mieux que cela sur une arme.
- Méthode : régression robuste (Huber), un coefficient libre par autre arme, variables brutes pour l'arme étudiée, deux moitiés de matchs tenues à part, intervalle à 95 % par rééchantillonnage des matchs. Puis résidu exact sur les joueurs quasi purs, et simulation du nombre de joueurs rendus justes.
- Les joueurs sont numérotés (J suivi d'un nombre). Les matchs sont cités par leurs 8 premiers caractères.

## 2. Idée générale qui se dégage

Déduit : l'API compte des projectiles, pas des messages de dégât. Un tir par projectile créé, sous-munitions comprises. Une touche par projectile qui touche, quel que soit le nombre de victimes.

Ce qui l'appuie (vérifié) : les secondaires du Crémateur comptent comme tirs (coefficient 1,09) ; le Needler compte une touche par aiguille et zéro pour l'explosion ; le Disrupteur de Fiesta compte plus de tirs que de pressions de gâchette (1,31 fois). Le rejeu 3D documente le même mécanisme pour le Fusil électrique (un projectile né d'une touche, lancé vers l'ennemi le plus proche).

Ce qui la vérifierait : un match d'essai par arme, avec un nombre de tirs connu.

## 3. Needler : règle établie

**Règle la plus probable.** Tirs : inchangés, ils sont déjà justes. Touches : une par message d'aiguille sur un joueur (effets `ec919da5` en classique, `0000d580` en Fiesta) ; l'explosion (`0000d57f`, `4a555df8`) vaut zéro.

**Preuve (vérifié).**
- Tirs : coefficient 0,990 [0,981 ; 0,998] en classique, 0,992 [0,979 ; 1,006] en Fiesta.
- Touches, aiguilles seules : 0,967 [0,951 ; 0,979] en classique (moitiés 0,966 et 0,967), 0,998 [0,974 ; 1,020] en Fiesta.
- Quasi purs classiques (46 joueurs, Needler à 25 % des tirs ou plus, autres armes sûres) : la règle « aiguilles » tombe juste à l'unité pour 21,7 %, à 2 près pour 65,2 %, à 5 près pour 91,3 %. Le bilan actuel : 13,0 %, 50,0 %, 76,1 %. Ajouter l'explosion dégrade : 8,7 %, 45,7 %, 73,9 %.
- Exemples exacts : match eaed079b, J12977, 42 pour 42 ; match 846044ba, J7217, 48 pour 48 ; match a974fdeb, J9144, 62 pour 62.

**Gain estimé (vérifié par simulation).** Classique : +6 joueurs justes (13 gagnés, 7 perdus). Fiesta : −1 (26 gagnés, 27 perdus). Le bilan Fiesta actuel (0,9 par aiguille plus l'explosion) vaut la même chose en moyenne ; la nouvelle règle est plus simple et repose sur un événement écrit.

**Incertain.** Les aiguilles sur un objet (0,48 en classique, 0,69 en Fiesta, intervalles larges, peu de joueurs). Le coefficient classique reste un peu sous 1 (0,967) : déduit, quelques aiguilles écrites deux fois ; un match d'essai court le dirait.

## 4. Disrupteur classique : règle partielle

Effets : coup direct `5f4f28f1`, dégât continu `7e6a7461`.

**Vérifié.**
- Le dégât continu dure 75 frames fixes, démarre au 4e coup direct, un message par frame.
- Sans épisode de dégât continu, tirs et coups directs du film s'accordent avec l'API.
- Avec épisode, les tirs écrits seuls tombent justes pour 7,1 % des 28 joueurs testables. La règle « un tir de plus par application du dégât continu (début d'épisode, puis chaque coup direct pendant l'épisode) » monte à 35,7 %.
- Régression : 0,87 [0,65 ; 1,12] tir par application ; 0,64 [0,31 ; 0,99] touche par application.

**Règle la plus probable (déduit).** Chaque application du dégât continu crée un projectile de plus, compté comme un tir et comme une touche. Ce qui le vérifierait : un essai avec 4 coups et plus d'affilée sur la même cible, compte connu.

**Gain estimé.** 0 à +2 joueurs. Le bilan classique actuel vaut déjà à peu près « coups directs plus épisodes ».

**Incertain.** Les touches : trois écritures donnent le même résultat (direct plus 2 par épisode, direct plus messages continus pondérés, direct plus applications). Le parc ne les départage pas (28 joueurs).

## 5. Disrupteur de Fiesta : la plus grosse source d'écart

Projectile `b7147a88` : coup direct `7fe3cedc`, explosion de zone `eea85c26`.

**Vérifié.**
- La charge se colle : l'explosion de zone suit son coup direct de 22 à 23 frames.
- 97 % des coups directs sans explosion ont une victime éliminée dans les 24 frames (3 638 sur 3 760).
- Une explosion sans coup direct est une charge collée au décor.
- L'API compte plus de tirs que la numérotation des tirs : 1,31 [1,28 ; 1,35], identique sur les deux moitiés (1,311 et 1,310).
- Touches par événement : coup direct suivi de son explosion 1,29 [1,14 ; 1,47] ; coup direct dont la victime meurt avant l'explosion 2,41 [2,15 ; 2,67] ; explosion seule 3,0 [2,5 ; 3,5] ; explosion sur un voisin 2,6 [1,1 ; 4,5] ; coup direct sur objet 0,6.
- Tirs : 1,12 par tir numéroté [1,07 ; 1,17], plus 1,41 [1,12 ; 1,67] par victime morte avant l'explosion, plus 1,63 [1,27 ; 2,13] par explosion seule, plus 2,6 par explosion sur un voisin. Le coup direct suivi de son explosion n'ajoute rien (−0,15, intervalle qui contient 0).
- Les projectiles du Disrupteur ne sont pas écrits dans les créations d'objets du film (0 création pour `b7147a88`, `08077026`, `5cfeef28`).

**Règle la plus probable (déduit).** Un tir et une touche par charge. Quand la victime meurt avant la détonation, ou quand la charge tient au décor, les charges en attente sont recréées : chaque recréation compte un tir et une touche de plus. Modèle réduit qui en découle : touches = 1,12 par coup direct + 1,9 par événement [1,58 ; 2,22] ; tirs = 1,08 par tir numéroté + 1,46 par événement [1,28 ; 1,65].

Cette règle reste statistique : le film n'écrit pas le projectile recréé, donc elle ne s'appuie pas encore sur un événement écrit. Seul un match d'essai la transformerait en règle de grammaire.

**Gain estimé (vérifié par simulation, coefficients ajustés sur tout le parc, donc un peu optimiste).**
- Touches seules : +47. Tirs seuls : +25. Les deux : +81 joueurs justes en Fiesta (70,8 % à 72,8 %). Modèle réduit : +71.
- En contrôle tenu à part : +29 (touches) et +21 (tirs).
- Joueurs où le Disrupteur fait 10 % des tirs ou plus (267) : l'erreur type rognée passe de 10,86 à 6,14 en tirs, de 6,95 à 6,04 en touches.

**Incertain.** Le nombre exact de charges recréées par événement (entre 1,3 et 2,2). Le cas « explosion sur un voisin » (75 joueurs seulement).

## 6. Crémateur : tirs compris, touches non

**Vérifié.**
- Tirs = projectiles créés. Classique, primaire : 1,02 [0,99 ; 1,06]. Fiesta, secondaire : 1,09 [0,96 ; 1,21] ; primaire 0,87 [0,66 ; 1,12].
- Chaque primaire crée jusqu'à 2 secondaires, qui détonent tous par minuterie à 233 ms.
- Film 9a8d7d9b, J8120 : 12 primaires et 22 secondaires, tous avec un message de détonation, un seul avec un impact. Rien dans ces messages ne sépare les 26 touches de l'API. Deux détonations seulement sont à moins de 2,2 unités d'un ennemi.
- Même joueur : dégâts API 286, dégâts film 260. Les touches de l'API ne sont donc pas un compte de dégâts.
- Touches, Fiesta : message de zone 1,10 [0,92 ; 1,29], secondaire créé 0,645 [0,48 ; 0,82]. Classique : zone 0,945 [0,75 ; 1,12].

**Règle la plus probable (déduit).** Une touche par projectile qui blesse au moins une cible, pas par victime. Indice : un terme « par instant de dégât » ressort à 0,87 en Fiesta et 1,09 en classique, mais avec des intervalles larges ([−0,14 ; 1,79] et [0,11 ; 2,72]).

**Gain estimé (vérifié par simulation).** +14 en Fiesta, 0 en classique. Le coefficient actuel de 0,55 est déjà à peu près le meilleur coefficient linéaire.

**Incertain.** Le critère exact d'une touche. Le parc ne le donne pas ; un match d'essai est nécessaire.

## 7. Armes de véhicule : cause trouvée dans le code

**Vérifié par relecture du décodeur v1.9.2.**
- Les armes de véhicule à tir continu n'écrivent aucun tir dans le film (`replay/tir_continu_armes.go` : type de prédiction 1 et débit nul). Ce sont le Ghost, le Banshee, le Chopper, le Wasp, les tourelles du Warthog, du Falcon, du Scorpion et du Wraith.
- Le bilan ne reconstruit les rafales que pour le Rayon à pied (`replay/bilan_rayon.go`, `rafalesDuRayon` saute toute rafale tenue depuis un véhicule).
- Il ne reste donc au bilan que les trous de la numérotation des tirs du joueur. Cette numérotation tourne à 256 : un tour complet perdu est invisible. Les trous vus sont rangés sous l'arme du tir qui les révèle, pas sous l'arme du véhicule.

**Vérifié sur le parc.**
- 424 joueurs de la 1.13 ont une rafale de véhicule ; 173 sont justes.
- Écart de tirs avec l'API : nul pour 138 ; multiple exact de 256 pour 20 ; autre pour 266.
- Chez 195 gros utilisateurs, 72 écarts sont à 6 près d'un multiple de 256 (9 attendus au hasard).
- Les armes de véhicule qui écrivent leurs tirs sont justes (65 pour 66, 86 pour 87, 48 pour 46, 45 pour 44). Exception : le Warthog lance-roquettes, où l'API vaut 1,77 fois les tirs écrits.
- Touches : 1,015 [0,98 ; 1,05] par message sur un joueur ; 0,58 [0,52 ; 0,78] sur un véhicule ; environ 0,15 sur un objet.
- Tirs de l'API par frame de rafale : Ghost 0,195 [0,18 ; 0,20] (la table du jeu dit 0,25), Scorpion 0,40, Wraith 0,28, Wasp 0,225, Banshee 0,16, tourelle du Warthog 0,12.

**Règle la plus probable.** Garder la numérotation, et lui ajouter des tours de 256, le nombre de tours étant choisi par la cadence de l'arme fois la durée des rafales. La numérotation est un événement écrit ; la cadence ne sert qu'à lever l'ambiguïté du tour.

**Gain estimé (vérifié par simulation).** 173 à 204 joueurs justes (+31) sur la 1.13 ; 530 à 590 toutes versions. Le repli naïf « cadence fois durée », sans la numérotation, fait pire que l'existant (146) : à ne pas retenir.

**Incertain.** Les 266 écarts « autres ». Déduit : tirs faits après le dernier tir écrit du joueur (aucun tir ultérieur ne révèle le trou), ou plusieurs tours perdus. Ce qui le vérifierait : un essai au Ghost seul, gâchette tenue jusqu'à la surchauffe, puis rien d'autre.

## 8. Matchs d'essai encore utiles

Par ordre de gain attendu.

1. **Disrupteur de Fiesta** (gain possible : environ 80 joueurs). Quatre séquences séparées, compte de tirs noté : charges qui explosent sur une cible vivante ; cible tuée par un autre tir avant la détonation ; tir au sol près d'une cible ; tir dans le vide.
2. **Ghost seul** (environ 30 à 60 joueurs avec les autres véhicules). Gâchette tenue jusqu'à la surchauffe, un nombre connu de fois, sans autre arme ensuite.
3. **Crémateur, les deux variantes** (environ 14 joueurs, mais règle inconnue). Tirs dans le vide, au sol, sur une cible, sur un allié.
4. **Disrupteur de base**. Quatre coups et plus d'affilée sur la même cible.
5. **Warthog lance-roquettes**. Quelques salves comptées, pour comprendre le 1,77.
6. **Fusil électrique**. Tir sur une cible avec un ennemi voisin, pour confirmer que les sous-munitions comptent.

Le Needler n'a pas besoin de match d'essai.

## 9. Rejouer les mesures

Dossier : `<dossier de travail>/etape1/`

- `resultats.txt` : toutes les tables de ce rapport (406 lignes).
- `rejouer.sh` : relance toutes les mesures à partir de `feat.tsv`.
- `main.go` et les fichiers `ext.go`, `ext2.go`, `data.go`, `reg.go`, `purs.go`, `tl.go`, `delai.go`, `prox.go`, `vehic.go`, `sim.go` : l'outil, en Go, bibliothèque standard. Commandes : `ext` (extraction des rejeux vers `feat.tsv`, environ 2 minutes), `reg` (régression), `purs` (résidu exact), `sim` (joueurs rendus justes), `tl`, `delai`, `prox`, `vehic`.
- `cartes/` : lecture de la base par le pilote DuckDB Go (nom de carte par match).
- `instrument/zz_etape1_test.go.txt` et `deto.sh` : instrument de lecture des détonations d'un film, à poser dans une copie du décodeur, jamais dans le dépôt.
- `feat.tsv` a été supprimé (40 Mo). Il se régénère par la commande `ext`. Les fichiers `joueurs.tsv` et `bilan_armes.tsv` de l'étape 0 sont à recopier depuis `../classement/` avant de relancer.

Toutes les commandes Go se lancent avec `GOCACHE=<cache go dédié>`.

## 10. Crédits

- Table des effets de dégât (`damageeffects/data/effects.tsv` du décodeur) : tirée de libfilmshell, projet OpenSpartan, par Den, licence MIT.
- Décalages des canons et documentation des sous-munitions (rejeu 3D, `shot.go`, `shot_effects.go`) : llampwall, projet infinite-theater-3d.

## 11. Limites et incidents

- Aucune écriture dans un dépôt, dans `<archive des films>` ni dans `<dossier des rejeux>` (vérifié : les outils n'ouvrent ces dossiers qu'en lecture).
- Un seul film a été lu par l'instrument (9a8d7d9b). Un second (carte « Aquarius - Forge ») n'a pas pu l'être : son nom n'est pas dans le catalogue des bornes de carte.
- Les gains simulés du Disrupteur de Fiesta utilisent des coefficients ajustés sur le même parc : ils sont un peu optimistes. Les chiffres tenus à part (+29 et +21) sont la borne prudente.
- Le Disrupteur et le Crémateur n'ont pas de règle appuyée sur un événement écrit du film. Leur règle reste statistique tant qu'un match d'essai ne l'a pas confirmée.

## Lecture par arme, étape 2 : ce que le film écrit pour compter les tirs des armes difficiles

Date : 2026-12-08. Décodeur lu : v1.9.2 (copie de travail, voir « Rejouer »). Parc : 1 463 rejeux de la version courante, dont 1 454 exploités (9 films écartés : calage temporel introuvable entre le rejeu et le film).

« Vérifié » veut dire relu dans une sortie rejouable, citée. « Déduit » veut dire raisonné, avec ce qui le vérifierait.
Les joueurs sont notés J<n> (ligne n de `mesure192/out/joueurs.tsv`), les matchs par leurs 8 premiers caractères.

## 1. La trouvaille : le film écrit le compteur de tirs de l'API

Le tableau des scores du film (une ligne par joueur) porte le compteur « tirs tirés » de l'API. Il n'est pas écrit en continu : le film l'écrit **à chaque élimination à la tête du joueur** (les deux valeurs voyagent ensemble). Entre deux écritures, les images-clés ne font que répéter la dernière valeur.

- Vérifié : `stat/9a8d7d9b.tsv`, joueur du siège 5 : compteur écrit 23 à 47 457 ms, alors que la numérotation des tirs va de 0 à 22 à 47 418 ms. Siège 6 : compteur 181, numéro 180.
- Vérifié sur le parc (`res/valide.txt`, version 1.13, matchs classiques, 21 214 intervalles sans rafale de véhicule) : entre deux écritures, le compteur avance exactement comme la numérotation dans 61,6 % des intervalles, à 1 près dans 84,5 %, à 2 près dans 92,2 %. L'écart résiduel penche d'un côté (la numérotation compte un peu plus que l'API).
- Couverture (vérifié, `out/points.tsv`, version 1.13) : 4 825 joueurs sur 6 107 en classique (79 %) et 2 133 sur 3 926 en Fiesta (54 %) ont au moins une écriture.

Ce compteur sert de deux façons :
1. il donne le nombre exact de tirs de l'API entre deux instants, donc une « expérience naturelle » par intervalle, arme par arme ;
2. il fixe le nombre de tours de 256 perdus par la numérotation avant sa dernière écriture.

Ce qu'il ne donne pas :
- les **touches** : le compteur de touches n'est jamais écrit en direct (vérifié : sur les 1 116 écritures directes de ce composant dans le parc, 980 valent zéro et les autres sont sans rapport avec des touches, 32 répété ou valeurs négatives) ;
- la fin du match : rien après la dernière élimination à la tête.

Attention (vérifié, `res/sim.txt`, règle A) : remplacer en bloc les tirs du bilan par ce compteur **fait perdre** des joueurs justes (Fiesta : 476 perdus pour 187 gagnés, net −289 ; classique : net −27). Raison : pour beaucoup d'armes de Fiesta, tirs et touches du bilan sont sous-comptés ensemble et la précision tombe juste ; corriger les tirs seuls casse cet équilibre. Même avec les tirs exacts de l'API partout, le gain plafonne à +210 en Fiesta et +200 en classique. Le compteur ne doit donc servir que là où seuls les tirs manquent : les armes de véhicule.

### Fins de manche

À la fin d'une manche, le film écrit pour chaque joueur les valeurs figées de la manche : tirs **et touches**. C'est le seul endroit où les touches de l'API sont écrites.

- Vérifié (`stat/19ef6b04.tsv`) : 8 lignes figées à 802 s, par exemple 563 tirs et 280 touches.
- Piège vérifié : ces lignes sont écrites après une redistribution des lignes du tableau ; la ligne ne désigne plus le même joueur qu'avant. Je les ai rattachées par les éliminations et les morts figées : 167 lignes reconnues, 88 laissées sans joueur ; 166 des 167 sont compatibles avec les totaux de l'API.
- Portée faible : 134 joueurs de la 1.13 classique, 0 en Fiesta (drapeau, drapeau unique, crâne). La dernière manche n'est jamais figée.
- Gain non prouvé : ma simulation (grossière : part du bilan après la manche au prorata) donne −9. Ces joueurs sont déjà justes à 97 %. Pas une règle prête.

## 2. Armes de véhicule à tir continu

### Ce qui a été cherché sans succès (piste A)

Aucun état de chauffe, de surchauffe, de charge ni de batterie n'est écrit pour une arme de véhicule.
- Vérifié sur 5faa6b74 (BTB Heavies), rafales de tourelle de Wraith, images 1693 à 1744 (`etat_5faa6b74.tsv`) : le véhicule n'écrit pendant la rafale que son compteur de commandes (+4 par image). Son minuteur d'IEM est un vrai minuteur (il décroît de 1 par image). Le corps du tireur n'écrit aucun état d'arme. L'état de chauffe existe pour les armes tenues en main, pas pour les armes de véhicule.
- Limite : un seul film inspecté composant par composant. Déduit pour les autres véhicules ; un film avec Ghost et Banshee inspecté de la même façon le vérifierait.

### Ce qui est écrit (piste B)

1. Le début et la fin de chaque rafale (déjà lus par le décodeur).
2. La numérotation des tirs, qui avance pendant la rafale mais repasse par zéro tous les 256 tirs.
3. Le compteur de l'API (section 1), qui dit combien de tours ont été perdus avant sa dernière écriture.

Vérifié (`res/veh2.txt`, version 1.13) : sur 142 intervalles à rafale de véhicule aux bornes propres, 82 tombent à 4 près sur un multiple de 256 ; le compteur y lit 71 fois 0 tour, 8 fois 1 tour, 2 fois 2 tours.

### La cadence mesurée à l'unité (piste E)

Le compteur écrit permet de mesurer les tirs de l'API par image de rafale, sans régression (vérifié, `res/veh2.txt`, version 1.13, intervalles d'au moins 60 images) :

| Arme | Intervalles | Tirs par image mesurés (médiane, q10 à q90) | Table du jeu |
|---|---|---|---|
| Ghost | 59 | 0,251 (0,247 à 0,255) | 0,250 (7,5 tirs/s) |
| Banshee | 12 | 0,266 (0,258 à 0,271) | 0,267 (8 tirs/s) |
| Tourelle du Warthog | 3 | 0,394 | 0,600 (cadence maximale ; l'arme monte en régime) |
| Chopper | 2 | 0,136 | 0,133 |
| Tourelle du Wraith (tous builds) | 5 | 0,377 | 0,400 |
| Wasp (tous builds) | 22 | 0,246 (dispersé jusqu'à 0,343) | 0,333 |

Le 0,195 du Ghost trouvé par régression à l'étape 1 était biaisé : la vraie valeur est la cadence du jeu. Exemples de la passe partielle : J429, 1 076 images de rafale pour 270 tirs ; J878, 1 363 images pour 343 tirs.

La cadence fois la durée retrouve le nombre de tours lu sur le compteur dans 80 intervalles sur 82 (10 sur 11 quand il y a au moins un tour perdu).

### Règle proposée

Tirs = tirs du bilan actuel
1. plus 256 × le nombre de tours perdus, **lu sur le compteur écrit** quand une rafale de véhicule précède sa dernière écriture (arrondi de (compteur − numérotation) / 256) ;
2. plus, pour chaque trou de numérotation à rafale situé après, 256 × l'arrondi de (cadence × images de rafale − saut de numéro) / 256 ;
3. plus la queue : cadence × images des rafales tirées après le dernier tir écrit.

Les points 2 et 3 reposent sur la cadence du jeu, validée ci-dessus par le compteur écrit ; ce ne sont pas des coefficients ajustés.

### Gain simulé (version 1.13, `res/sim.txt`, règle G)

| | Joueurs avec rafale de véhicule | Justes aujourd'hui | Avec la règle | Gagnés / perdus | Plafond (tirs de l'API) |
|---|---|---|---|---|---|
| Classique | 232 | 90 | 129 | +45 / −6, net **+39** | 182 |
| Fiesta | 192 | 84 | 93 | +13 / −4, net **+9** | 126 |

Ensemble du parc 1.13 : classique 5 529 → 5 568 sur 6 084 ; Fiesta 2 772 → 2 781 sur 3 917. La base de l'étape 1 est bien reproduite (2 772 et 5 529).
Sans le compteur (règle C : cadence seule pour tous les trous, plus la queue) : +34 en classique, +10 en Fiesta. Le compteur apporte donc surtout la preuve ; les deux variantes se valent à 5 joueurs près.
Avec la cadence mesurée de la tourelle du Warthog (0,394) : +42 en classique, +7 en Fiesta (`res/sim_mes.txt`).

### Ce qui reste incertain

- La queue après le dernier tir écrit n'a aucun témoin écrit : c'est cadence × durée.
- Tourelle du Warthog, Wasp, Falcon, Scorpion, Wraith : trop peu d'intervalles propres en 1.13 (0 à 3) pour fixer leur cadence réelle ; la montée en régime du Warthog rend la table fausse d'un tiers.
- Écart au plafond : 53 joueurs en classique et 33 en Fiesta resteraient à gagner avec des tirs exacts. Au-delà, 50 joueurs en classique et 66 en Fiesta ne seraient pas justes même avec les tirs de l'API : leurs touches sont en cause.

## 3. Warthog lance-roquettes

Recherché : le facteur 1,77 de l'étape 0 entre tirs écrits et tirs de l'API.

Vérifié (`res/roq.txt`, tous builds) : sur 55 intervalles sans rafale contenant 1 072 tirs écrits de cette arme, l'écart entre compteur de l'API et numérotation vaut 0 dans 14 cas, reste entre −2 et +2 dans 29 cas et entre −5 et +5 dans 38 cas. Exemples : J3701 (43880965), 29 roquettes écrites, compteur +79, numérotation +79 ; J3245 (3abf0258), 18 roquettes, +96 et +96.

Conclusion : l'API compte **un tir par tir numéroté**. Le facteur 1,77 ne vient pas de cette arme. Déduit : il venait des rafales continues tirées par les mêmes joueurs (tourelles, Ghost), absentes des tirs écrits ; le vérifier demanderait de refaire la régression de l'étape 0 en retirant les joueurs à rafale.

Règle : aucune règle propre à cette arme ; la numérotation suffit. Gain propre : nul (déjà dans le bilan), le gain de ces joueurs est celui de la section 2.

## 4. Disrupteur de Fiesta

Recherché :
- un état de charge ou de chauffe : le Disrupteur est une arme à chargeur ; le chargeur baisse d'un cran par pression, sans trace des charges recréées (vérifié sur 5faa6b74, composants d'arme du corps, `etat_5faa6b74.tsv` ; déduit pour la variante de Fiesta, à vérifier sur un film de Fiesta) ;
- des projectiles créés : aucun projectile de cette arme n'apparaît dans les créations du rejeu (vérifié : 0 occurrence dans `out/inter.tsv`) ;
- la scène 3D du contributeur (piste C) : elle ne décrit que la chaîne du fusil à choc ; rien sur le Disrupteur, les armes de véhicule ni le Crémateur (vérifié par recherche dans le module `installation-08@v0.1.2-levelup.1`) ;
- une règle à l'unité sur le compteur écrit (`res/disr.txt`) : 19 intervalles propres en 1.13 (Disrupteur, armes sans surprise, aucune rafale, aucun autre projectile créé).

Résultat : l'API compte bien plus de tirs que la numérotation (écart positif dans les grands intervalles), mais aucune des 8 hypothèses testées ne tombe juste : la meilleure, « 2 tirs en plus par coup direct suivi de la mort de la cible », est exacte dans 32 % des cas et à 1 près dans 63 %. Cas favorables : J566 (086713e9) 2 morts, +4 ; J1865 (20c703a7) 0 mort, 0 ; J1860 3 morts, +5. Cas contraire : J907 (0f645324) 1 mort, −1.

Donnée publique : la variante de Fiesta (Calcine Disruptor) tire des charges à détonation retardée (Halopedia).

Conclusion : **rien d'écrit dans le film ne donne ce compte**. Piste à confronter à un match d'essai : la détonation retardée compterait comme tirs supplémentaires quand la cible meurt du coup direct. 19 intervalles bruités ne suffisent pas à la prouver. Gain : aucun à ce jour.

## 5. Crémateur

Tirs. Vérifié à l'unité : l'API compte un tir par projectile créé, donc numérotation + projectiles secondaires (95c04ef6). Sur les 8 intervalles de la 1.13 où le Crémateur est la seule source de projectiles créés : écart nul dans 3 cas, à 1 près dans 6, à 2 près dans 8 ; 73 projectiles secondaires pour 70 tirs en plus. Exemples : J482 (07798704) 8 secondaires, +8 ; J611 (08964aeb) 12, +12 ; J671 (0a44c6cc) 16, +16. Cela confirme la règle de l'étape 1 par un événement écrit. Gain : celui chiffré à l'étape 1, non resimulé ici.
En classique (Crémateur de base, aucun projectile créé écrit) la numérotation suffit : écart 0 sur les intervalles relevés.

Touches (piste D). Recherché : un critère écrit pour les 26 touches de J8120 (9a8d7d9b). Rien : les touches ne sont pas écrites en direct, la Fiesta n'a pas de manche figée, et le film ne porte que 3 messages de zone pour ses 34 projectiles (12 primaires, 22 secondaires, tous détonés au minuteur). Un critère de proximité entre détonation et joueur serait un seuil ajusté, pas un événement : non retenu. **Match d'essai nécessaire.**

## 6. Autres constats utiles

- Fusil à choc : l'API compte environ 1,8 à 2,05 fois les tirs écrits, jamais exactement sur un intervalle (`res/armes.txt`) ; pas de règle à l'unité.
- Bruit de fond : sur les armes simples, la numérotation dépasse l'API de 1 ou 2 tirs dans 22 % des intervalles classiques. Cause non cherchée.

## 7. Incidents et limites

- Un appel `python3 --version` est parti par erreur ; aucun script Python écrit ni lancé.
- Les instruments ajoutés au décodeur vivent dans une copie sous le dossier de travail (`decodeur/`), jamais dans le cache des modules ni dans un dépôt. Aucun commit, aucun film modifié, aucune base du projet ouverte.
- Films lus un par un (environ 1 h 50 pour le parc).
- La simulation garde les touches du bilan actuel ; un joueur « juste » l'est à 3 points, avec au moins 20 tirs à l'API.

## 9. Classement

Règles prêtes à coder dans le décodeur (événement écrit, gain prouvé) :

1. **Armes de véhicule à tir continu** : tours de 256 lus sur le compteur de tirs écrit au tableau des scores, puis cadence du jeu × durée de rafale pour les trous suivants et pour la queue. Gain 1.13 : +39 joueurs justes en classique, +9 en Fiesta. Variante plus simple sans le compteur : +34 et +10.
2. **Crémateur, tirs** : un tir par projectile créé (numérotation + secondaires). Confirmé à l'unité par le compteur écrit ; gain de l'étape 1.
3. **Warthog lance-roquettes** : rien à coder, la numérotation est déjà le compte de l'API ; le facteur 1,77 est à retirer des hypothèses.

Écrit dans le film mais pas prêt :

4. **Valeurs figées de fin de manche** (tirs et touches exacts) : rattachement de la ligne au joueur à refaire proprement, 134 joueurs concernés, gain non prouvé.
5. **Compteur de tirs en remplacement général du bilan** : à ne pas faire, il fait perdre des joueurs tant que les touches ne suivent pas.

Exigent encore un match d'essai :

6. **Disrupteur de Fiesta** (tirs) : hypothèse « 2 tirs en plus par coup direct mortel », non prouvée.
7. **Crémateur, touches** : rien d'écrit.
8. **Cadence réelle de la tourelle du Warthog, du Wasp, du Falcon, du Scorpion et du Wraith** : trop peu d'intervalles propres en 1.13.

## Suite donnée à l'étape 2 (2026-12-08)

Décision du user du 2026-12-08 (D-8 du plan du décodeur v1.9.2) : la règle des armes de véhicule entre dans le décodeur v1.9.3, restreinte au Ghost, au Banshee et au Chopper (cadence prouvée par le compteur écrit). Les tours lus sur le compteur sont exacts ; après sa dernière écriture lisible, la part tirée de la cadence est marquée approximative. Mesure du décodeur sur 27 films (20 du corpus, 2 témoins, 5 films au Ghost) : 134 → 139 joueurs à 3 points de l'API, 5 entrent, aucun ne sort. Le Disrupteur de Fiesta, les touches du Crémateur et les tourelles attendent un match d'essai.

---

## Précision par arme, étape 0 : trois constats instruits

Date : 2026-12-09. Décodeur mesuré : v1.9.4 (branche `fix/precision-v110`), en lecture seule.
Rien n'a été corrigé : ce rapport mesure et propose.

### Ce qui est supposé, ce qui manque

- « Joueur juste » : écart entre la précision du film (touches / tirs) et celle de l'API d'au plus 3 points, avec au moins
  20 tirs côté API et au moins un tir côté film. C'est la définition du rapport d'état du 2026-12-08, reprise telle quelle.
- Les familles « classique » et « Fiesta » sont celles de ce même rapport.
- Le parc mesuré pour (a) et (b) : les 1 463 films dont les faits sont rangés sur le poste (14 006 joueurs avec au moins un
  tir écrit ; 13 820 joueurs comparables à l'API, sur 1 454 matchs). Le bilan est rejoué depuis ces faits, sans relire les films.
- Fidélité du banc : le bilan rejoué est identique au bilan publié pour 13 983 joueurs sur 14 138 (98,9 %) ; la réplique hors
  ligne de la numérotation rend le même total que le décodeur pour 14 006 joueurs sur 14 006 (vérifié).
- Référence reproduite (vérifié) : v1.13 classique 6 132 joueurs, 5 682 justes (92,7 %) ; v1.13 Fiesta 3 866 joueurs,
  2 837 justes (73,4 %) ; autres versions classique 2 869 joueurs, 1 499 justes ; autres versions Fiesta 953 joueurs, 292 justes.
- Les gains sont simulés sur le total de tirs du joueur (les touches ne bougent pas). L'attribution arme par arme n'est pas
  simulée : elle dépend de l'écriture finale de la règle.
- Limite d'exécution : deux passes ont tourné en même temps pendant une partie de la mesure (lecture des chargeurs sur les
  films, rejeu du bilan sur les faits), chacune un film à la fois.

---

### (a) Les tirs d'avant le premier tir écrit

#### Constat

Le premier événement de tir écrit d'un joueur porte un numéro. Aujourd'hui `numerotationDuTireur.saut`
(`replay/document_numerotation.go`) compte 1 tir pour ce premier événement, quel que soit son numéro. Les tirs faits avant
sont donc absents du bilan.

#### Preuve

- 13 030 joueurs sur 14 006 (93,0 %) ont un premier numéro égal à 0 : la numérotation part bien de zéro en début de match (vérifié).
- 976 joueurs (7,0 %), sur 409 films, ont un premier numéro supérieur à 0, pour 78 230 tirs (numéros lus modulo 256) (vérifié).
- Ce qui précède le premier tir écrit, dans le film (vérifié) :

| Événement écrit avant le premier tir | Joueurs | Films | Tirs (somme des premiers numéros) | Premier numéro médian |
|---|---|---|---|---|
| Rafale de Rayon de la Sentinelle | 299 | 229 | 30 515 | 90 |
| Rafale d'arme de véhicule ou de tourelle | 406 | 166 | 34 528 | 69 |
| Aucune rafale écrite | 268 | 141 | 13 187 | 17,5 |

- Contrôle par le compteur de tirs du tableau des scores (écriture lue dans le film, comparée au bilan au même instant ;
  joueurs de la v1.13 dont le premier numéro vaut au moins 10) (vérifié) :
  - avec une rafale de véhicule avant : le compteur dépasse le bilan du premier numéro, à 10 tirs près, pour 28 joueurs
    sur 34, et jamais il ne dit « rien ne manque » ;
  - sans aucune rafale avant : le compteur ne confirme le manque que pour 6 joueurs sur 14 ; pour 4 joueurs il dit que le
    bilan est déjà complet. Exemple : match 981414d6, joueur J1, premier numéro 233, bilan 77 tirs, API 77 tirs.
- Rafale de Rayon avant : ces tirs sont déjà comptés par les baisses de chargeur (écart médian au total API : 0 tir en
  classique, -2 en Fiesta, sur 255 joueurs de la v1.13). Les ajouter les compterait deux fois (vérifié).
- Les deux exemples du constat (vérifié) : match 0862dce4, joueur J2, premier numéro 219, bilan 318 tirs, API 535 tirs,
  rafales de Ghost écrites avant ; match 06c48289, joueur J3, premier numéro 41, bilan 530, API 568, rafales de Ghost avant.

#### L'hypothèse « la numérotation part de zéro »

- Début de match : vraie pour 93 % des joueurs (vérifié).
- Manches : pas de remise à zéro visible. Sur les matchs à trois manches, l'écart au total API n'augmente pas d'un demi-tour
  par manche (médiane +11,5 tirs ; petit échantillon) (déduit ; se vérifierait en suivant le numéro autour d'un changement de manche).
- Arrivées en cours de match : 120 joueurs arrivés tard, 6 avec un premier numéro non nul (5 %), contre 7 % pour les autres.
  Pas d'effet propre aux arrivées tardives (vérifié).
- Bots : aucun bot n'apparaît dans la trace du bilan des tirs ; non mesurable ici (vérifié pour l'absence, pas pour la règle).
- Limite : sans rafale écrite avant le premier tir, le premier numéro n'est pas fiable (4 contre-exemples sur 14). L'hypothèse
  n'est donc tenue que si un événement écrit explique les tirs manquants.

#### Nombre de films et de joueurs touchés

Par la règle proposée (rafale de véhicule ou de tourelle écrite avant le premier tir, hors Rayon) : 391 joueurs comparables
à l'API, 161 films, 34 003 tirs (vérifié). Dont v1.13 : 59 joueurs en classique (5 772 tirs), 19 en Fiesta (707 tirs).

#### Règle proposée

« Quand au moins une rafale d'arme de véhicule ou de tourelle est écrite avant le premier tir écrit du joueur, les tirs
d'avant ce premier tir (son numéro) sont comptés, et rangés sur l'arme de cette rafale. »

- Événement écrit sur lequel elle s'appuie : la rafale de véhicule (`FireBurst`, déjà suivie par `suivreLesVehicules`) et le
  numéro du premier tir écrit (`suiviDesVehicules.premierTir`, qui le range déjà dans `premiers`).
- Fichiers et fonctions :
  - `replay/bilan_vehicules.go` : dans `compterLesVehiculesDe`, ajouter `premiers[cle]` tirs par `ajouterAuVehicule`, sur
    l'arme que `coupsParArme` / `armeQuiPese` désigne entre le début du match et le premier tir ; revoir `toursLus`, dont la
    référence ajoute aujourd'hui `premiers[cle]` au bilan parce que ces tirs n'y sont pas (sans cela ils seraient comptés deux fois) ;
  - `replay/bilan_tirs.go` : seulement si le passage du premier numéro au suivi des véhicules doit changer.
- La règle ne touche ni `internal/grammar/fire_events.go` ni `replay/tirs_par_place.go`.
- Ce que la règle ne fait pas : rien sans rafale écrite avant (268 joueurs, pas d'événement écrit, compteur contradictoire) ;
  rien quand une rafale de Rayon couvre ces tirs (déjà comptés par les chargeurs).

#### Gain simulé (entrées / sorties de joueurs justes)

| | Règle proposée (rafale de véhicule écrite) | Variante large (tout premier numéro, hors Rayon) |
|---|---|---|
| v1.13 classique | +25 / -2 | +29 / -5 |
| v1.13 Fiesta | +5 / -1 | +10 / -4 |
| Autres versions classique | +36 / -19 | +47 / -31 |
| Autres versions Fiesta | +13 / -5 | +15 / -9 |

Toutes versions, règle proposée : classique +61 / -21, Fiesta +18 / -6 (vérifié, simulation).
Cumulée avec la règle (b) en v1.13 : classique +61 / -2, Fiesta +27 / -1.

#### Risques

- Les 2 sorties de la v1.13 classique (matchs 78919882 et 8171b141) : le total de tirs devient exact (258 pour 258, 457 pour
  453), mais les touches du véhicule manquent ; la justesse d'avant tenait à une compensation (vérifié).
- Un véhicule qui tire plus de 256 coups avant le premier tir écrit : le numéro ne rend que le reste. Tourelles en v1.13
  classique : 7 joueurs, écart médian de -163 à -42 tirs, pas à 0. Estimer les tours par la durée des rafales serait une
  heuristique : non proposé.
- Versions autres que v1.13 : 19 sorties en classique, sur un parc déjà juste à 52 % seulement.
- Le premier numéro peut lui-même venir d'un message mal lu (constat b) : coder (b) d'abord, ou ensemble.

---

### (b) Le saut de numérotation sur une autre unité

#### Constat

Match 084a804d : un numéro en retard de 34 sur la tête, porté par une autre unité et une arme sans nom, compte presque un
tour complet (222 tirs).

#### Preuve

- Cause du cas (vérifié) : à la frame 12763, un message de tir sans unité (emplacement 0), arme d'identifiant inconnu,
  numéro 53, s'intercale entre deux vrais tirs de fusil d'assaut numérotés 16 et 19. Le compte fait +37 puis +222, pour
  3 tirs réels. Ce message n'est pas un tir : il est mal lu.
- Deux mécanismes généraux sur le parc (vérifié) :
  1. Messages de tir mal lus : 116 événements sans unité chez 72 joueurs (jamais de visée, identifiants d'arme sans forme
     connue, numéros typiques 0, 53, 166), et 48 événements avec unité mais arme de forme inconnue chez 44 joueurs.
  2. Un numéro derrière la tête de moins d'un demi-tour, qui ne tombe dans aucun trou enregistré, compte presque un tour.
     `saut` n'enregistre les trous que si le saut se fait sur la même unité ; un numéro sauté pendant un changement d'unité
     n'est donc pas un trou, et son arrivée tardive coûte jusqu'à 255 tirs. Même unité, moins d'une seconde d'écart :
     119 sauts, 27 823 tirs, 104 joueurs, 92 films. Exemple : match 036c102a, numéros 14, 17, 18, puis 16 en retard : +254.

#### Est-ce la règle de (a), une règle générale, ou un cas isolé ?

Ce n'est pas la règle de (a). C'est une règle générale de numérotation : 121 joueurs sur 101 films pour le tour impossible,
205 joueurs sur 112 films en comptant aussi les messages mal lus (vérifié).

#### Règle proposée

Deux règles, à coder ensemble :

1. « Un tour que la cadence maximale des armes ne permet pas dans le temps écoulé depuis la tête n'est pas un tour. »
   Un numéro derrière la tête de moins d'un demi-tour ne compte rien quand revenir à ce numéro par un tour demanderait plus
   de coups que la cadence maximale (60 par seconde, `cadenceMaximaleDesArmes`) n'en laisse. C'est la règle physique que
   `relecture` applique déjà, étendue au cas où la position n'a pas été écrite par la même unité.
   Fichier : `replay/document_numerotation.go`, fonctions `saut` et `relecture`. Événements écrits : le numéro et l'instant
   du tir, tous deux dans le film.
   Seul le côté « tour » est concerné : un saut en avant, même grand, reste compté (ce sont de vrais tirs ; une variante qui
   les retirait a été essayée et écartée).
2. « Un message de tir sans unité n'est pas un tir. » Fichier : `replay/bilan_tirs.go`, boucle de `compterLesTirs`
   (condition sur `Unit.Present`). Le même rejet peut se faire à la source, dans `tirsApresLaTete` de
   `internal/grammar/fire_events.go`, mais ce fichier est en cours de modification par une autre session : la version dans
   `bilan_tirs.go` n'y touche pas. Pour les 48 événements avec unité mais arme de forme inconnue, le rejet demande de
   reconnaître la forme de l'identifiant : à décider à l'écriture (table des armes connues du film, pas une liste en dur).

La règle ne touche pas `replay/tirs_par_place.go`. Elle ne touche `fire_events.go` que si le rejet est fait à la source.

#### Gain simulé (entrées / sorties de joueurs justes)

| | Règle 1 seule | Règles 1 et 2 | Règle 2 seule |
|---|---|---|---|
| v1.13 classique | +36 / -0 | +36 / -0 | 0 / 0 |
| v1.13 Fiesta | +22 / -0 | +22 / -0 | 0 / 0 |
| Autres versions classique | +9 / -2 | +13 / -4 | +5 / -2 |
| Autres versions Fiesta | +8 / -2 | +9 / -3 | +1 / -1 |

Tirs retirés du bilan : 35 005 (règle 1, 121 joueurs), 63 405 (règles 1 et 2, 205 joueurs) (vérifié, simulation).

#### Risques

- Après un message mal lu qui porte une unité (matchs 9b3b9c1a et cdb0ffcf), la règle 1 seule perd environ 9 vrais tirs
  puis compte quand même un tour : la règle 2 doit passer avant.
- La règle 2 ne change rien en v1.13 à elle seule ; son intérêt est de protéger la règle 1 et les versions plus anciennes.
- Les sorties (4 en classique, 3 en Fiesta, hors v1.13) sont des joueurs justes par compensation d'un autre défaut (déduit ;
  se vérifierait joueur par joueur).

---
### (c) Le garde des munitions et le Rayon de la Sentinelle sur un film qui dérive

#### Constat (de revue, déduit)

`internal/grammar/inventory_delta_ammo.go` publie les chargeurs de 121 à 250 quand l'emplacement porte le Rayon
(`chargeurPublie`, cas `chargeurPorte`). La crainte : sur un film dont le canal est contaminé, des valeurs fausses seraient
publiées sous couvert d'un Rayon écrit.

#### Preuve

- Films examinés : les 1 631 films de l'archive, un à la fois. 1 465 lus avec leur carte, comme en production ; 162 sans
  carte connue du catalogue de mesure (lecture qui dérive par construction, écartés des conclusions) ; 4 illisibles (vérifié).
- Sur les 1 465 films lus avec leur carte (vérifié) :
  - 295 films publient des chargeurs de Rayon entre 121 et 250 (125 998 lectures) ;
  - 30 films ont au moins une lecture hors enveloppe (765 lectures, 40 suites) ; 7 sont refusés par le garde ;
  - 17 films ont à la fois des lectures hors enveloppe et des chargeurs de Rayon publiés ; 10 d'entre eux ne sont pas refusés.
- Les chargeurs de Rayon publiés se comportent comme un vrai Rayon : sur 749 films, 465 372 pas consécutifs cohérents sur
  469 605 (99,1 % : baisse de 1 à 3, ou recharge par multiples de 25). Sur les 10 films non refusés qui cumulent les deux
  signes, la cohérence va de 95,3 % à 100 % (vérifié).
- Aucun film ne reproduit la crainte : sur aucun des 1 465 films une dérive ne fait publier des chargeurs de Rayon faux (vérifié).
- Ce que la mesure montre à la place (vérifié) : les lectures hors enveloppe sont, pour l'essentiel, de vraies descentes de
  Rayon (248, 246, 244 … 122) lues sur un emplacement dont l'arme écrite n'est pas encore le Rayon (arme précédente ou aucune
  arme). 661 pas cohérents sur 722. Les 7 films refusés le sont uniquement pour cela : toutes leurs lectures hors enveloppe
  (54 à 97 par film, soit une charge de Rayon) forment une descente propre. Matchs 03af54c3, 47d20b5d, 50247b26, 6f08f90a,
  a521164d, ac97753c, bf831a6b.
- Reste non expliqué : 8 petites suites non cohérentes (5 à 25 lectures) sur 8 films, aucune assez longue pour un refus.

#### Nombre de films et de joueurs touchés

- Par la crainte de la revue : 0 film sur 1 465.
- Par le refus à tort : 7 films sur 1 465. Trois sont dans la base de comparaison (Fiesta, versions autres que v1.13,
  73 joueurs dont 18 avec du Rayon) ; l'écart médian de tirs de ces joueurs au total API va de -11 à +3. L'effet sur la
  justesse n'est donc pas visible ici (vérifié sur ces trois films ; non mesuré sur les quatre autres, absents de la base).

#### Règle proposée

Aucune pour la crainte de la revue : rien à corriger tant qu'aucun film ne la reproduit.

Pour le refus à tort, une piste à instruire plus tard, pas à coder dans ce lot : ne pas compter comme « hors enveloppe » une
lecture que l'écriture du Rayon sur le même emplacement vient ensuite couvrir. L'événement écrit serait l'identité d'arme de
l'emplacement (`inventory_delta_armes.go`) ; la fonction concernée, `refuseAmmoIfContaminated`. Non simulée : pour les suites
sur un emplacement sans aucune arme écrite (11 films), il n'y a pas d'événement écrit à quoi se raccrocher.

#### Gain simulé

Aucun gain attendu sur les joueurs justes, classique ou Fiesta, v1.13 ou autres : 0 entrée, 0 sortie (déduit des écarts
mesurés ci-dessus ; se vérifierait en rejouant les 7 films sans le refus).

#### Risques

- Durcir le garde pour répondre à la crainte ferait refuser davantage de films sains, alors qu'il en refuse déjà 7 à tort.
- La mesure porte sur l'archive du jour. Un film futur réellement contaminé reste possible ; le garde actuel (1 % de
  lectures hors enveloppe sur au moins 200 lectures) le couvrirait dans le cas général.
- Les 162 films sans carte au catalogue de mesure n'ont pas pu être jugés : ils ne font pas partie du parc cuit.

---

### Verdicts

| Constat | Verdict | Gain simulé en v1.13 (entrées / sorties) | Fichiers du décodeur |
|---|---|---|---|
| (a) tirs d'avant le premier tir écrit | prêt à coder, dans sa forme restreinte (rafale de véhicule écrite avant) | classique +25 / -2 ; Fiesta +5 / -1 | `replay/bilan_vehicules.go`, au besoin `replay/bilan_tirs.go` |
| (b) saut de numérotation | prêt à coder (règle générale, pas un cas isolé) | classique +36 / -0 ; Fiesta +22 / -0 | `replay/document_numerotation.go`, `replay/bilan_tirs.go` |
| (c) garde des munitions et Rayon | ne pas coder | 0 / 0 | aucun |

(a) et (b) cumulés en v1.13 : classique +61 / -2 (de 92,7 % à 93,6 %), Fiesta +27 / -1 (de 73,4 % à 74,1 %).

Aucune des deux règles ne demande de toucher `replay/tirs_par_place.go`. `internal/grammar/fire_events.go` n'est touché que
si le rejet des messages de tir sans unité est fait à la source plutôt que dans `replay/bilan_tirs.go`.

---

## Lecture par arme, étape 4 : compter les tirs des tourelles de véhicule sans match d'essai

Date : 2026-12-09. Lecture seule : aucun dépôt, aucun film, aucun rejeu, aucune base modifiés.
Base de mesure : rejeux et mesure du décodeur v1.9.4 (1 463 matchs). Joueurs notés J<n> (ligne n du fichier des joueurs de la mesure
v1.9.4), matchs par leurs 8 premiers caractères.
« Vérifié » = relu dans une sortie rejouable de ce dossier. « Déduit » = raisonné, avec ce qui le vérifierait.

### 0. Suppositions et limites

- Aucun film n'a été relu : les tirs numérotés et les écritures du compteur viennent des fichiers de l'instrument de l'étape 2 (un par
  film), qui ne dépendent pas de la version du décodeur. Les rafales viennent des rejeux v1.9.4.
- Un joueur est « juste » à 3 points de précision de l'API, avec 20 tirs API ou plus. Les touches restent celles du bilan v1.9.4.
- La simulation prend la numérotation des tirs comme référence du compteur ; le décodeur prend le bilan à l'instant (toutes règles
  comprises). En Fiesta les deux diffèrent (Disrupteur, Crémateur), donc les chiffres Fiesta des règles « exactes » sont moins sûrs que
  les chiffres classiques. Seule la mesure du décodeur sur son corpus tranchera.
- Mon émulation de la règle v1.9.4 (Ghost, Banshee, Chopper) retrouve l'ajout publié dans le rejeu pour 1 594 joueurs sur 1 733, et pour
  729 des 761 joueurs à tourelle (vérifié, `res/sim.txt`, première ligne). Les gains sont des différences entre deux émulations, ce qui
  annule l'essentiel de cet écart.
- Population concernée, petite : en 1.13, 144 joueurs à 20 tirs API ou plus ont une rafale de tourelle (52 en classique, 92 en Fiesta),
  dont 56 justes aujourd'hui ; avec les tirs exacts de l'API, 96 le seraient (vérifié, `res/sim_table.md`).

### 1. Trois constats neufs

#### 1.1 La cadence du jeu suffit, à condition de l'arrondir au tic (vérifié)

Barillets lus dans les tags `weap` de l'installation (instrument `gamefiles/himodule/zz_etape4_research_test.go`, modules ouverts en
lecture seule ; champs de l'élément de barillet : cadence min et max à +0x04 et +0x08, durée d'accélération à +0x10, durée de décélération
à +0x18) :

| Arme | Tag | Cadence min → max (coups/s) | Accélération | Décélération | Période au tic de 1/60 s |
|---|---|---|---|---|---|
| Tourelle du Warthog | `0c6fd911` | 5 → 18 | 1,6 s | 1,1 s | 18/s → 4 tics = 15/s |
| Mitrailleuse du Wasp | `d3c407ed` | 10 → 10 | 2 s | 2 s | 6 tics = 10/s |
| Tourelle du Wraith | `001b33e8` | 6 → 12 | 0,4 s | 0,5 s | 5 tics = 12/s |
| Mitrailleuse du Scorpion | `00015cd3` | 13 → 13 | 0 | 0 | 4,6 → 5 tics = 12/s |
| Tourelle du Falcon | `e2066f44` | 13 → 13 | 1,25 s | 2 s | 4,6 → 5 tics = 12/s |
| Ghost, Banshee, Chopper | | 2 × 3,75 ; 2 × 4 ; 2 × 2 | 0 | 0 | 16, 15 et 30 tics : exact |

La brique sait lire ces champs ; rien ne manque. La table du décodeur (`replay/tir_continu_armes.go`) porte déjà min, max et accélération ;
il lui manque la décélération.

Deux modèles en découlent, sans aucun coefficient ajusté sur le parc :

- **modèle de la numérotation** : la cadence monte de min à max pendant la durée d'accélération, et la période entre deux coups est
  arrondie au tic de 1/60 s supérieur ; le régime atteint se garde entre deux rafales et retombe pendant la durée de décélération ;
- **modèle nominal** : la même montée, sans arrondi au tic.

Confrontation aux intervalles du compteur écrit (une seule arme, bornes propres, au moins 60 images de rafale, rafales à bornes lues,
aucun tir écrit pendant ; `res/inter.txt`, `res/intervalles.tsv`) :

| Arme | Intervalles retenus (1.13 / toutes versions) | Numérotation à 5 % (ou 3 tirs) du modèle de la numérotation | Compteur de l'API à 5 % du modèle nominal |
|---|---|---|---|
| Warthog | 12 / 79 | 12 sur 12 / 58 sur 79, rapport médian 1,011 / 1,003 | 9 sur 12 / 56 sur 79, rapport médian 0,991 / 0,983 |
| Wasp | 2 / 12 | 2 sur 2 / 9 sur 12, rapport médian 0,998 | voir 1.3 |
| Wraith | 2 / 11 | 2 sur 2 / 8 sur 11, rapport médian 0,993 | voir 1.3 |
| Scorpion | 1 / 6 | 1 sur 1 / 3 sur 6 | non établi |
| Falcon | 1 / 3 | 0 sur 1 / 1 sur 3 | non établi |
| Ghost (témoin) | 96 / 165 | 90 sur 96 | égal à la numérotation |

Contrôle plus large, sur tous les trous de numérotation d'au moins 60 images de rafale d'une seule arme, 1.13 (`res/garde.txt`) : le saut
de numéro s'accorde au modèle de la numérotation, modulo 256, à 6 % ou 4 tirs près, pour 43 trous sur 65 au Warthog, 69 sur 90 au Wasp,
10 sur 15 au Wraith, 10 sur 11 au Scorpion, 2 sur 12 au Falcon ; le Ghost, déjà compté, fait 217 sur 262. Le hasard donnerait 4 à 14 %.

Ce que cela corrige de l'étape 2 :

- le « 0,394 tir par image » du Warthog n'était pas une cadence : c'était la moyenne d'une montée de 5 à 18 coups par seconde ;
- le « 0,246 » du Wasp était tiré vers le bas par des rafales sans aucun tir (1.2) ; hors ces cas, le Wasp tire à 10 coups par seconde,
  la valeur de la table.

#### 1.2 Des rafales publiées sans aucun tir (vérifié pour le constat, déduit pour la cause)

Une partie des rafales de tourelle n'a tiré aucun coup : ni la numérotation ni le compteur ne bougent. En 1.13, sur les trous d'au moins
60 images : 10 sur 65 au Warthog, 4 sur 90 au Wasp, 3 sur 15 au Wraith, 3 sur 12 au Falcon (`res/garde.txt`).
Exemple : match 58d09c44, J4976, 376 images de rafale de Warthog pour 1 tir caché, et un tir de fusil écrit au milieu d'une rafale ;
J4985, 312 images pour 0 tir caché.

Cause déduite : la rafale est posée sur le mauvais occupant de la place, ou le joueur tient la gâchette sans que l'arme tire. Ce qui le
vérifierait : relire, sur 58d09c44, la place et le siège du tireur de ces rafales (`replay/tirs_par_place.go`, que je n'ai pas instruit).

Conséquence : toute règle « cadence × durée » sans témoin écrit ajoute de faux tirs à ces joueurs. C'est la cause des sorties de la
simulation S4 ci-dessous, et la raison de la garde proposée en 2.

#### 1.3 Pour le Warthog, la numérotation va moins vite que le compteur de l'API (vérifié)

La numérotation des tirs avance à 15 coups par seconde en régime, le compteur « tirs tirés » à 18. L'écart entre les deux, par
intervalle, vaut en médiane 12 tirs en 1.13 pour 12,3 attendus par la différence des deux modèles (13 pour 15,5 toutes versions).
Exemples : 96cd58c8, J7964, deux rafales de 237 et 226 images : 225 tirs à la numérotation, 275 au compteur ; modèles 223 et 266.
b54b8326, J9956, rafales de 972 et 176 images : 561 et 668 ; modèles 566 et 676.

Donc, pour le Warthog, « lire les tours de 256 » ne suffit pas : il manque aussi environ un sixième des tirs, que seul le compteur (ou le
modèle nominal) donne. Le Scorpion et le Falcon (13 coups par seconde, 4,6 tics) doivent avoir le même défaut d'un treizième : déduit, un
seul intervalle l'appuie pour le Falcon (41 d'écart pour 45 attendus, 1.12).

Pour le Wasp et le Wraith, dont la cadence est un nombre entier de tics, numérotation et compteur doivent avancer ensemble, comme pour le
Ghost. Les intervalles de la 1.13 montrent pourtant un excédent du compteur (+18 à +61) : ils sont tous en Super Fiesta, où d'autres armes
comptent plus à l'API qu'à la numérotation (étape 1). Déduit ; un intervalle classique le vérifierait, le parc 1.13 n'en a pas.

### 2. Règles simulées

Toutes s'ajoutent au bilan v1.9.4, qui garde la règle du Ghost, de la Banshee et du Chopper.

- **S1, tours lus seuls** : la règle v1.9.4 étendue aux tourelles pour sa seule part exacte (tours de 256 lus sur la dernière écriture
  lisible du compteur). Rien par cadence pour les tourelles : ni trous d'après, ni queue.
- **S2, écart du compteur par segment** : entre deux écritures lisibles qui encadrent des rafales de véhicule, tours de 256 ; et, si le
  segment contient une rafale de Warthog, de Scorpion ou de Falcon, l'écart entier entre compteur et référence. Rien par cadence.
- **S3g** : S2, plus, pour chaque trou de numérotation d'après la dernière écriture, les tours choisis par le modèle de la numérotation et
  l'écart nominal, **seulement si le saut de numéro s'accorde au modèle, modulo 256, à 6 % ou 4 tirs près** (la garde). Approximatif.
- **S4g** : S3g, plus la queue (rafales d'après le dernier tir écrit et la dernière écriture) au modèle nominal. Approximatif, sans témoin.
- **S4** : S4g sans la garde. **S5** : la règle v1.9.4 étendue telle quelle avec la cadence maximale de la table.

Entrées / sorties de joueurs justes (`res/sim_table.md`, table complète avec les variantes S6 à S8, non retenues) :

| Groupe | Joueurs | Justes v1.9.4 | Plafond | S1 | S2 | S3g | S4g | S4 | S5 |
|---|---|---|---|---|---|---|---|---|---|
| 1.13 classique, toutes tourelles | 52 | 19 | 35 | +3/−0 | +4/−0 | +5/−2 | +5/−2 | +5/−7 | +3/−4 |
| 1.13 classique, Warthog | 41 | 16 | 27 | +2/−0 | +3/−0 | +3/−2 | +3/−2 | +3/−6 | +2/−3 |
| 1.13 classique, Falcon | 8 | 2 | 6 | +2/−0 | +2/−0 | +2/−0 | +2/−0 | +2/−0 | +2/−0 |
| 1.13 classique, Scorpion | 4 | 1 | 2 | 0 | 0 | +1/−0 | +1/−0 | +1/−0 | 0 |
| 1.13 classique, Wraith | 5 | 1 | 4 | +1/−0 | +1/−0 | +1/−0 | +1/−0 | +1/−1 | +1/−1 |
| 1.13 classique, Wasp | 0 | | | | | | | | |
| 1.13 Fiesta, toutes tourelles | 92 | 37 | 61 | +1/−1 | +3/−1 | +9/−2 | +11/−2 | +11/−3 | +8/−1 |
| 1.13 Fiesta, Warthog | 26 | 10 | 19 | 0 | +2/−0 | +5/−1 | +6/−1 | +6/−1 | +3/−0 |
| 1.13 Fiesta, Wasp | 44 | 21 | 31 | +0/−1 | +0/−1 | +3/−1 | +3/−1 | +3/−2 | +1/−1 |
| 1.13 Fiesta, Falcon | 5 | 2 | 3 | 0 | 0 | 0 | 0 | +0/−1 | 0 |
| 1.13 Fiesta, Scorpion | 10 | 2 | 7 | 0 | 0 | +2/−0 | +2/−0 | +2/−0 | +2/−0 |
| 1.13 Fiesta, Wraith | 15 | 5 | 8 | +1/−0 | +1/−0 | +1/−0 | +2/−0 | +2/−0 | +2/−0 |
| Toutes versions, classique | 479 | 125 | 200 | +23/−5 | +25/−7 | +49/−14 | +57/−15 | +64/−25 | +50/−22 |
| Toutes versions, Fiesta | 282 | 100 | 161 | +5/−1 | +9/−2 | +21/−7 | +26/−12 | +28/−16 | +16/−11 |

Un joueur à plusieurs tourelles compte dans chaque ligne de tourelle.

Lecture :

- la part exacte seule (S2) ne fait sortir personne en classique 1.13 et en fait entrer 4 ; en Fiesta 1.13, 3 entrent et 1 sort ;
- la sortie Fiesta de S1 et S2 (35f5cdea, J2974) est un artefact de la simulation : son bilan (651) vaut déjà l'API (654), l'écart de 142
  entre compteur et numérotation vient d'autres armes de Fiesta, et le décodeur, qui se réfère au bilan, n'ajouterait rien (déduit) ;
- avec les trous d'après et la queue, la garde enlève 5 des 7 sorties classiques ; les trois sorties restantes de la 1.13 que j'ai
  relues (1cd3848a J1705, 58d09c44 J4988, 879a4dba J7346) rapprochent les tirs de l'API (500 → 533 pour 527 ; 681 → 699 pour 719 ;
  374 → 421 pour 410) : ce sont leurs touches de véhicule, sous-comptées, qui les font sortir (vérifié sur ces trois joueurs) ;
- sans la garde (S4) ou avec la cadence de la table (S5), la règle fait sortir plus de joueurs classiques qu'elle n'en fait entrer.

### 3. Par tourelle

#### Warthog (`0c6fd911`)

- **Règle** : (a) entre deux écritures lisibles du compteur qui encadrent ses rafales, ajouter l'écart entier entre compteur et bilan ;
  (b) après la dernière écriture, par trou de numérotation, tours de 256 choisis par le modèle de la numérotation et écart nominal, sous
  la garde de congruence ; (c) queue au modèle nominal. (b) et (c) marqués approximatifs.
- **Appui** : compteur écrit et numérotation pour (a) ; tag `weap` (5 → 18 coups par seconde, 1,6 s, retombée 1,1 s) et tic de 1/60 s
  pour (b) et (c), validés sur 12 intervalles en 1.13 et 79 toutes versions.
- **Gain simulé 1.13** : (a) seul, classique +3/−0, Fiesta +2/−0 ; (a)+(b)+(c), classique +3/−2, Fiesta +6/−1.
- **Risques** : rafales sans tir (10 trous sur 65) : la garde les écarte des trous, rien ne les écarte de la queue ; en Fiesta l'écart
  entier importe l'erreur des autres armes du segment.

#### Wasp (`d3c407ed`)

- **Règle** : celle du Ghost, telle quelle, à 10 coups par seconde (la table) ; la garde de congruence en plus pour les trous estimés.
- **Appui** : numérotation au modèle sur 9 intervalles sur 12 (médiane 0,998) et 69 trous sur 90 en 1.13.
- **Gain simulé 1.13** : aucun joueur classique ; Fiesta, part exacte 0 (une sortie artefact), avec trous et queue +3/−1.
- **Risques** : rafales sans tir (5 intervalles sur 17 toutes versions, concentrés sur un match ancien, 7aa132d1) ; aucun intervalle
  classique en 1.13 pour confirmer que compteur et numérotation avancent ensemble.

#### Wraith (`001b33e8`)

- **Règle** : celle du Ghost, avec la montée de 6 à 12 coups par seconde en 0,4 s (retombée 0,5 s) et la garde.
- **Appui** : numérotation au modèle sur 8 intervalles sur 11 (médiane 0,993), 2 sur 2 en 1.13 (367 pour 371 ; 640 pour 646).
- **Gain simulé 1.13** : classique +1/−0 ; Fiesta +1/−0 (part exacte) à +2/−0.
- **Risques** : peu de données (15 trous en 1.13, dont 3 sans tir).

#### Scorpion (`00015cd3`)

- **Règle prête** : la part exacte seule, comme (a) du Warthog. Gain simulé 1.13 : nul.
- **Règle à confirmer** : trous et queue avec 12 coups par seconde pour la numérotation et 13 pour l'API. La numérotation à 12 est
  vérifiée (10 trous sur 11 en 1.13, `res/garde.txt`) ; le compteur à 13 ne l'est pas (un seul intervalle, en Fiesta).
  Gain simulé avec cette part : classique +1/−0, Fiesta +2/−0.

#### Falcon (`e2066f44`)

- **Règle prête** : la part exacte seule. Gain simulé 1.13 : classique +2/−0, Fiesta 0.
- **Cadence non établie** : le modèle (13 coups par seconde, 12 au tic) ne s'accorde qu'à 2 trous sur 12 en 1.13, et 3 trous sont sans
  tir. Déduit : des rafales posées sur la tourelle alors que le tireur est un passager, ou une accélération (1,25 s) qui joue autrement
  que sur la cadence. Match d'essai nécessaire pour toute part estimée.

### 4. Ce qu'il faudrait pour finir

- **Falcon** : un match à deux joueurs, pilote seul au canon. Avant de monter : un tir de pistolet, puis une élimination à la tête (elle
  écrit le compteur). Trois rafales de 2 s, 5 s et 10 s séparées de 5 s. Descendre, un tir de pistolet, une élimination à la tête. Puis
  la même chose avec un passager latéral qui tient la gâchette de son arme, pour voir si une rafale se pose sur la tourelle. Il faut
  5 intervalles propres au moins.
- **Scorpion** : même séquence au poste de mitrailleur, en mode classique, 3 intervalles propres d'au moins 300 images pour voir l'écart
  d'un treizième entre compteur et numérotation.
- **Wasp et Wraith** : une séquence classique chacun (aucune arme de Fiesta), pour confirmer que le compteur suit la numérotation.
- **Queue** : pour toute arme, finir le match gâchette tenue, sans tir à pied ensuite : les tirs de l'API du match donnent la queue.

### 5. Fichiers du décodeur à changer

- `precisionrules/data/regles.tsv` : rôle véhicule pour le Warthog, le Wasp, le Wraith, le Scorpion et le Falcon (les deux derniers
  limités à la part exacte).
- `replay/tir_continu_armes.go` : ajouter la décélération à `continuousWeapon` (Warthog 1,1 s, Wraith 0,5 s) et les deux comptes d'une
  rafale, numérotation (période au tic) et nominal, avec le régime gardé entre deux rafales.
- `replay/bilan_vehicules.go` : `suivreLesVehicules` et `rafaleDeVehicule` (deux comptes par rafale au lieu de `parFrame`) ;
  `lectureAttribuable` (une rafale de tourelle n'est plus une « autre arme ») ; `ecritureLue` et `toursLus` (lecture par segment entre
  deux écritures lisibles, écart entier pour le Warthog, le Scorpion et le Falcon) ; `compterLesVehiculesDe` (garde de congruence avant
  tout trou estimé ; pas de trou estimé ni de queue pour le Scorpion et le Falcon).
- **Aucun changement** dans `internal/grammar/fire_events.go` ni dans `replay/tirs_par_place.go`. La règle lit en revanche ce que
  `tirs_par_place.go` décide (le tireur d'une rafale) : un changement de l'autre session y déplace des rafales d'un joueur à l'autre, et
  peut retirer une partie des rafales sans tir. Mesurer après elle.
- `replay/fire_bursts.go` porte déjà un compte de coups par rafale (`coupsDeLaRafale`) que je n'ai pas relu : à comparer au modèle
  nominal avant d'en écrire un second.

### 7. Incidents et limites

- Deux commandes de lecture ont dépassé leur délai et ont fini en arrière-plan ; aucune n'écrivait hors du dossier de travail.
- `gamefiles/` est une copie de la brique des fichiers du jeu (sans son historique git), avec un instrument ajouté ; rien n'a été écrit
  dans le dépôt de la brique ni dans celui du décodeur.
- Les seuils de la garde (6 % ou 4 tirs) sont posés à partir de la justesse mesurée du modèle sur le Ghost et le Warthog ; ils n'ont pas
  été optimisés sur le parc, et je n'ai pas séparé apprentissage et contrôle puisque rien n'a été ajusté.
- Le tic de 1/60 s est une hypothèse sur le moteur, pas une donnée lue : elle est validée par le Warthog (79 intervalles) et compatible
  avec toutes les autres armes ; un désassemblage la prouverait.

---

## Étape 5 : la catégorie de dégât sert-elle la précision du Disrupteur et du Crémateur ?

Date : 2026-12-09. Travail en lecture seule : aucune modification du décodeur, des films ni des bases.

### Résultat en trois lignes

- **Disrupteur de Fiesta (tirs)** : aucune catégorie ne permet de compter les tirs comme l'API. Match d'essai nécessaire.
- **Crémateur (touches)** : aucune catégorie ne permet de compter les touches comme l'API. Match d'essai nécessaire.
- **Disrupteur de base** : la catégorie ne marque ni le coup direct ni le dégât continu. Un événement écrit neuf existe (salve au démarrage de l'épisode de dégât continu, arc en chaîne), mais la règle qu'il suggère n'est pas assez juste pour être codée.

### Suppositions et limites

- « Juste » dans les simulations : écart entre la précision du bilan et celle de l'API d'au plus 0,03, pour un joueur d'au moins 20 tirs à l'API. Les simulations ne retouchent que le bilan de la mesure v1.9.4, elles ne rejouent pas le décodeur (déduit : le gain réel peut différer de quelques joueurs).
- L'attribution d'un tir ou d'un dégât à un joueur passe par le listage des sièges, puis par l'unité observée lors des tirs. Les lectures de prise de contrôle et de mort d'une unité sont incomplètes : une mort n'est pas toujours lue. La mort au coup direct est donc approchée par un fait écrit, « coup direct sans détonation ensuite » (vérifié : limite de lecture ; déduit : l'approximation).
- Sur 35 intervalles du Disrupteur de Fiesta, 8 ont un nombre de tirs différent de celui de l'étape 2 (vérifié). L'attribution de ces 8 intervalles est douteuse.
- Les projectiles du Disrupteur n'apparaissent ni dans les créations ni dans les projectiles collés lus (vérifié).

### Méthode

1. Un outil Go lit chaque film avec les bornes de sa carte et écrit, par film, les messages de dégât (instant, effet, victime, auteur, échelle, catégorie), les tirs numérotés, les créations de projectile, les projectiles collés, les morts et les prises de contrôle.
2. Parc lu : 838 films, un à la fois, aucun échec. 1 251 169 messages de dégât, dont 77 824 avec une catégorie autre que None (vérifié).
3. Les comptes de l'API viennent du compteur écrit du tableau des scores (méthode de l'étape 2) : sur un intervalle entre deux valeurs du compteur, X = tirs de l'API moins tirs numérotés du film.
4. Un intervalle est « propre » quand aucune autre arme connue pour fausser le compte n'y tire.

### 1. Catégories relevées par arme et type d'impact

Tous les comptes sont vérifiés (relus dans les sorties de l'outil).

#### Disrupteur de Fiesta

| Impact | Effet | Victime | Catégorie | Messages |
|---|---|---|---|---|
| Coup direct | `7fe3cedc` | joueur ou bot | None | 7 882 |
| Coup direct | `7fe3cedc` | joueur ou bot | HeadshotMultiplier | 169 |
| Coup direct | `7fe3cedc` | objet ou véhicule | None | 599 |
| Détonation | `eea85c26` | joueur ou bot | None | 9 426 |
| Détonation | `eea85c26` | joueur ou bot | VehicleTransferDamage | 1 |
| Détonation | `eea85c26` | objet ou véhicule | None | 1 322 |
| Détonation | `eea85c26` | le tireur lui-même | None | 504 |

Exemple daté, match `000d5950`, joueur J1 du relevé : tir à 66 750 ms, coup direct `7fe3cedc` (None, échelle 15) sur une victime à 66 899 ms, détonation `eea85c26` (None) sur la même victime à 67 634 ms, soit 735 ms plus tard. Second cycle : coup direct à 68 234 ms, détonation à 68 969 ms. Plus loin, coup direct à 187 074 ms sur une victime qui meurt 1 223 ms après, d'une autre source (vérifié).

HeadshotMultiplier marque un coup à la tête (déduit : bouclier tombé). Il n'est pas lié à la mort de la victime (vérifié : aucune corrélation avec X).

#### Disrupteur de base

| Impact | Effet | Victime | Catégorie | Messages |
|---|---|---|---|---|
| Coup direct | `5f4f28f1` | joueur ou bot | None | 1 474 |
| Coup direct | `5f4f28f1` | joueur ou bot | HeadshotMultiplier | 19 |
| Coup direct | `5f4f28f1` | objet ou véhicule | None | 1 558 |
| Dégât continu | `7e6a7461` | joueur ou bot | None | 33 879 |
| Dégât continu | `7e6a7461` | objet ou véhicule | None | 14 241 |

763 épisodes de dégât continu, dont 556 sur un joueur ou un bot. Au démarrage d'un épisode (à 60 ms près), le même auteur écrit :

| Effet | Catégorie | Cible | Messages |
|---|---|---|---|
| `d1e01803` (salve) | None | même cible | 640 |
| `5f4f28f1` (coup direct) | None | même cible | 233 |
| `d1e01803` | None | autre cible | 166 |
| `ffebe84e` (arc) | ChainedProjectile | autre cible | 91 |
| `ffebe84e` | ChainedProjectile | même cible | 15 |

Pendant l'épisode, l'effet `78dfcf31` porte parfois AttachedDamage (23 fois sur la même unité, 33 fois sur une autre).

Sur toute l'arme, ChainedProjectile ne marque que l'arc `ffebe84e` (545 messages) et AttachedDamage que l'effet `78dfcf31` (51 messages).

#### Crémateur (deux variantes)

| Impact | Effet | Victime | Catégorie | Messages |
|---|---|---|---|---|
| Zone | `0e7eac6d` | joueur ou bot | None | 7 085 |
| Zone | `0e7eac6d` | joueur ou bot | VehicleTransferDamage | 1 239 |
| Zone | `0e7eac6d` | objet ou véhicule | None | 7 954 |
| Zone | `0e7eac6d` | le tireur lui-même | None | 499 |
| Zone | `e1f38ea2` | joueur ou bot | None | 2 185 |
| Zone | `e1f38ea2` | joueur ou bot | VehicleTransferDamage | 113 |
| Zone | `e1f38ea2` | objet ou véhicule | None | 1 161 |
| Zone | `e1f38ea2` | le tireur lui-même | None | 126 |

Répartition : la variante de Fiesta écrit surtout `0e7eac6d` (13 249 messages en Fiesta 1.13), la variante de base surtout `e1f38ea2`.

Exemple daté, match `9a8d7d9b`, joueur J1 du relevé, variante de Fiesta : tirs à 47 067, 47 986, 49 837, 50 754, 51 671 et 52 588 ms ; chaque tir est suivi de deux à quatre créations de projectile secondaire `95c04ef6` ; le premier dégât lu sur une victime arrive à 53 774 ms (effet `7900795d`, None, échelle 8). Sur ce match, ce joueur a 12 tirs, 22 projectiles secondaires, 3 zones (None) et 26 touches à l'API : rien d'écrit n'explique les 26 touches (vérifié).

Aucun message AttachedDamage, ChainedProjectile ni SweetHeat sur les effets du Crémateur (vérifié).

#### VehicleTransferDamage : ce que c'est

99,8 % des messages de cette catégorie (9 420 contre 17) sont accompagnés, au même instant, d'un message hors catégorie du même auteur sur un objet ou un véhicule (vérifié). C'est la répercussion sur l'occupant d'un dégât porté au véhicule (déduit). Le même bipède en reçoit souvent 2 à 8 au même instant (vérifié).

### 2. Disrupteur de Fiesta : compter les tirs

Hypothèse testée : « 2 tirs en plus à l'API par coup direct mortel », et ses variantes.

Intervalles propres avec tirs du Disrupteur de Fiesta : 19 avec la liste stricte des autres projectiles admis, 35 avec la liste élargie (choisie sur des intervalles témoins sans Disrupteur), 39 toutes versions.

| Hypothèse pour X (35 intervalles) | Exact | À 1 près | Écart moyen |
|---|---|---|---|
| X = 0 (la numérotation suffit) | 17,1 % | 45,7 % | 7,20 |
| Coups directs sans détonation | 28,6 % | 45,7 % | 6,66 |
| 2 x coups directs sans détonation | 22,9 % | 48,6 % | 6,57 |
| 2 x (morts au direct + morts avant détonation) | 20,0 % | 48,6 % | 7,03 |
| Coups directs HeadshotMultiplier | 17,1 % | 45,7 % | 7,20 |
| Messages ChainedProjectile de l'auteur | 17,1 % | 45,7 % | 7,14 |
| Messages AttachedDamage de l'auteur | 20,0 % | 48,6 % | 7,03 |
| Tous messages à catégorie, arme = Disrupteur | 17,1 % | 45,7 % | 7,14 |

Sur les 19 intervalles stricts, la meilleure hypothèse (« coups directs sans détonation ») atteint 36,8 % exact et « 2 x » 31,6 % exact, 63,2 % à 1 près.

Témoins : 903 intervalles propres sans Disrupteur donnent X = 0 exact dans 76 à 77 % des cas et à 1 près dans 92 à 93,5 % (vérifié). Une règle prête à coder devrait approcher ce plancher. Aucune n'en approche.

Faits contraires à l'hypothèse (vérifié) :

- Les hypothèses fondées sur une catégorie donnent le même résultat que X = 0 : la catégorie n'apporte rien.
- Des intervalles sans aucune touche ont un X fort : `e13b44cc` (14 tirs, X = +14), `8a726369` (26 tirs, X = +5), `2751de29` (5 tirs, X = +10). L'écart ne vient donc pas seulement des coups directs mortels. L'attribution est douteuse sur une partie de ces intervalles.
- Quelques X très grands (`22a87c95` +92, `340584f6` +36, `f097225d` +32) relèvent d'une autre cause, non identifiée.

Gain simulé d'une règle non prouvée, pour mémoire :

| Règle | Parc | Entrent | Sortent | Net |
|---|---|---|---|---|
| +2 tirs par coup direct sans détonation | Fiesta 1.13 | 57 | 36 | +21 |
| +1 tir par coup direct sans détonation | Fiesta 1.13 | 32 | 12 | +20 |
| +2 par direct sans détonation, +1 par détonation sans direct | Fiesta 1.13 | 100 | 62 | +38 |
| Les trois | Classique | - | - | environ 0 |

Ces gains viennent d'un biais moyen (l'API compte plus de tirs que le film), pas d'un événement écrit qui explique chaque tir. Les coder serait un coefficient ajusté sur le parc : exclu par la règle du chantier.

**Verdict : match d'essai nécessaire.**

Risques si on codait quand même : 36 à 62 joueurs justes deviennent faux en Fiesta 1.13 ; la règle dépend d'une lecture de mort incomplète.

Fichiers concernés le jour où la règle est connue (déduit) : `replay/bilan_tirs.go` (compte des tirs par arme), `replay/touches_regles.go` et `precisionrules/data/regles.tsv` (ligne `disrupteur_direct`).

#### Match d'essai à jouer

Disrupteur de Fiesta seul, une séquence à la fois, avec une pause de 10 secondes entre deux séquences, en notant le nombre de tirs de chacune :

1. 10 tirs dans le ciel.
2. 10 tirs au sol ou sur un mur, loin de toute cible.
3. 5 coups directs sur une cible qui survit à la détonation.
4. 5 coups directs sur une cible tuée par le coup direct ou avant la détonation.
5. 5 tirs sur le décor à côté d'une cible (détonation sans coup direct).
6. 5 coups directs sur un véhicule vide, puis occupé.

### 3. Crémateur : compter les touches

2 703 joueurs ont tiré au Crémateur. La seule catégorie présente est VehicleTransferDamage (408 zones sur bipède sur 9 218 pour ces joueurs).

Aucun candidat ne bat le bilan actuel. Variante de Fiesta, 1 773 joueurs : le bilan actuel est exact pour 5,4 % d'entre eux et à 1 près pour 16,4 %, écart moyen 6,73 ; tous les autres candidats font pire (vérifié). Sur les 9 joueurs dont le Crémateur fait au moins 40 % des tirs : 11 % exact, 44 % à 1 près.

Gains simulés, parc complet (vérifié) :

| Touches du Crémateur = | Fiesta 1.13 (entrent / sortent / net) | Classique toutes versions | Fiesta toutes versions |
|---|---|---|---|
| Zones sur bipède seules | 99 / 194 / -95 | 1 / 11 / -10 | 99 / 194 / -95 |
| Zones sur bipède hors VehicleTransferDamage | 107 / 198 / -91 | 2 / 12 / -10 | 107 / 200 / -93 |
| Zones sur bipède à échelle pleine | 135 / 297 / -162 | 6 / 22 / -16 | 139 / 308 / -169 |
| Instants de zone (hors soi) | 119 / 211 / -92 | 2 / 15 / -13 | 126 / 219 / -93 |
| Zones sur bipède + objet ou véhicule | 123 / 293 / -170 | 3 / 20 / -17 | 133 / 302 / -169 |
| Tous les projectiles créés | 92 / 478 / -386 | 13 / 51 / -38 | 105 / 506 / -401 |

Toutes négatives. Le bilan actuel (zone = 1 touche, secondaire de Fiesta à 0,55) reste le moins mauvais.

Limite de lecture : sur 286 films de la variante de Fiesta, 996 projectiles primaires lus contre 8 945 secondaires. Le coefficient 0,55 du bilan ne s'applique que si un primaire est lu, donc rarement (vérifié).

**Verdict : match d'essai nécessaire.**

Fichiers concernés le jour où la règle est connue (déduit) : `replay/bilan_creations.go` (`compterLesCreations`, `ajouterLesTouchesDuCremateur`), `replay/document_hits.go`, `precisionrules/data/regles.tsv` (lignes `cremateur_zone`, `cremateur_secondaire_fiesta`).

#### Match d'essai à jouer

Crémateur seul, une partie par variante (base, Fiesta), pause de 10 secondes entre deux séquences, tirs notés :

1. 5 tirs dans le ciel.
2. 5 tirs au sol, loin de toute cible.
3. 5 tirs sur un mur avec rebond.
4. 5 tirs sur une cible immobile qui survit.
5. 5 tirs sur une cible tuée.
6. 5 tirs sur un allié.
7. 5 tirs sur un véhicule vide, puis occupé.
8. 3 tirs à ses propres pieds.

Relever les touches de l'API après chaque partie.

### 4. Disrupteur de base : ce que montrent les catégories

Les catégories ne marquent ni le coup direct ni le dégât continu. Le fait écrit utile est ailleurs : la salve `d1e01803` au démarrage de l'épisode, et l'arc `ffebe84e` en ChainedProjectile vers une autre unité.

Règle candidate : « tirs de l'API = tirs numérotés + 2 par épisode de dégât continu + 1 par arc ». Apprentissage et contrôle séparés par le premier caractère de l'identifiant du match (0 à 7 : apprentissage ; 8 à f : contrôle).

| Lot | Intervalles avec épisode | Règle : exact / à 1 près | X = 0 : exact / à 1 près |
|---|---|---|---|
| Apprentissage | 22 | 36,4 % / 63,6 % | 4,5 % / 4,5 % |
| Contrôle | 20 | 25,0 % / 45,0 % | 0 % / 20,0 % |

Plancher (intervalles au Disrupteur sans épisode) : 36 à 38 % exact, 73 à 85 % à 1 près. Résidu : 23 intervalles sur 42 à 1 près, queue positive jusqu'à +12 quand les épisodes s'enchaînent (vérifié).

Gain simulé (vérifié) : classique toutes versions 8 entrent, 5 sortent, net +3 ; Fiesta toutes versions 12 entrent, 4 sortent, net +8.

La règle améliore nettement X = 0 mais reste loin du plancher, pour un gain faible. Pas prête à coder (déduit). À jouer en match d'essai : coups isolés ; 4 coups d'affilée sur la même cible (un épisode) ; coups continus pendant l'épisode ; cible avec un voisin proche (arc).

### 5. VehicleTransferDamage : faut-il le sortir des touches ?

Non (vérifié par simulation) :

| Règle | Classique toutes versions | Fiesta toutes versions | Fiesta 1.13 |
|---|---|---|---|
| Un message de cette catégorie n'est pas une touche | 50 entrent, 127 sortent, net -77 | 51 / 92, net -41 | 26 / 33, net -7 |
| Messages répétés au même instant = une touche | 40 / 85, net -45 | 40 / 62, net -22 | 16 / 23, net -7 |

