# Vitesse de la scène 3D : notre travail et celui du contributeur se cumulent-ils ?

Date : 2026-12-29. Étude en lecture seule sur les dépôts. Versions comparées : notre fork

CORRECTION (2026-12-29) : le serveur branchait déjà le cache d encodage sur les cartes et les couches ; voir `cache_encodage.md`.
`v0.2.10-levelup.5` (`acb62008`) et la branche du contributeur (`4a2f260e`).

## Ce qui est supposé

- Le poste était chargé pendant toutes les mesures (processeur à 43-97 % avant chaque lancement,
  d'autres agents compilaient). Les temps écoulés sont donc pessimistes et bruités ; le temps
  processeur et les écarts entre versions restent lisibles.
- « Cache froid » veut dire : aucun fichier de carte, de couche ni de texture déjà construit. Le cache
  de fichiers de Windows, lui, était chaud après le premier lancement (impossible à vider sans droits
  d'administrateur). L'alternance des versions compense.
- Mode de la couche : `ctf` pour Aquarius, `koth` pour Solitude (le mode exact des matchs d'origine
  n'a pas été relu ; il est le même pour les deux versions, donc sans effet sur la comparaison).
- L'ouverture dans la page et les images par seconde n'ont PAS été mesurées (pas de navigateur) :
  cette partie repose sur la lecture du code, sur ses documents et sur nos mesures du 14/12.

## Réponse courte

Les deux travaux ne se recouvrent presque pas : ils portent sur des temps différents.

| Temps | Nous | Lui (depuis v0.2.10) | Cumul |
|---|---|---|---|
| Construction d'une carte et de sa couche | Rien sur la ligne 0.2 (notre branche mémoire n'y est jamais entrée) | Tout le gain | Son gain seul, mesuré ici : Aquarius 43 s -> 17 s, Solitude 43 s -> 29 s |
| Ouverture du match dans la page | Carte et session gardées, scène montée avant le document, pas de compression (57 s -> 22 s, second match 27 s -> 12 s) | Programmes graphiques gardés entre deux lancements, compilation réduite | Complémentaires SI la page hôte reste en mode « dessin dans la page » |
| Images par seconde | Rien de retenu (six essais sans gain mesurable le 10/12) | Tout le gain | Son gain seul, à condition de reprendre son correctif de three dans notre paquet |

## 1. Liste des gains, un par un

Légende : MÊME = même idée des deux côtés ; COMPL = complémentaire ; CONTRA = contradictoire.

### 1.1 Construction d'une carte et de sa couche

| Gain | Côté | Relation | Survit à la fusion ? |
|---|---|---|---|
| Pièces placées, sommets, reflets, lecture des images sur tous les cœurs (`3ad5dbc6`, `46c8a214`, `023cfc1d`, `6b6961fe`) | Lui | Seul | Oui, vient avec son code |
| Éclairage et effets lus pendant la géométrie (`3aa94c25`) | Lui | Seul | Oui |
| Images plus empaquetées deux fois (PNG puis décodage) (`d4798d03`) | Lui | MÊME que la partie « temps » de notre branche `perf/map-build-memory` (nous encodions les PNG en parallèle ; lui ne les fait plus du tout) | Oui ; la nôtre devient sans objet |
| Les plus grosses images d'abord (`40296c9c`) | Lui | Seul | Oui |
| Toute la machine quand le joueur attend, la moitié sinon (`4a59f816`, `jobpriority.Waited`) | Lui | MÊME but que notre branche `perf/awaited-match-first` (arrêter la construction de fond pendant qu'un match s'ouvre) | Oui ; la nôtre devient sans objet |
| Blocs de texture du jeu repris tels quels | Les deux | Déjà commun : notre version en a 300, la sienne 301 sur Aquarius (journaux) | Oui |
| Deux constructions donnent le même fichier, octet pour octet | Lui (vérifié ici : 4 constructions, 8 ou 16 cœurs, même empreinte) ; déjà vrai chez nous sur ces deux cartes (2 constructions) | - | Oui |
| Carte et couche lancées avant le téléchargement du film (`9396ca40`) | Nous | COMPL (il ne l'a pas : aucune trace dans son code) | Oui si la fusion garde `fetch_prefetch.go` ; à contrôler par son test |
| Tampon binaire sur disque et textures décodées à la demande (`perf/map-build-memory`, 5,0 -> 3,0 Go sur Streets en novembre) | Nous, jamais porté sur 0.2 | COMPL en principe | Non : absent des deux versions. Voir section 3 |
| Textures Forge partagées entre couches (`perf/shared-forge-textures`) | Nous, jamais porté | COMPL : il a un dépôt d'images pour armes et armures, pas pour les couches | Non : absent des deux versions. Voir section 3 |
| Une couche par carte quel que soit le mode (`perf/one-layer-per-map`) | Nous | Abandonnée le 10/12 sur mesure (gain net 1,4 s sur trois modes) | Sans objet |
| Ouvrir le match avant la couche Forge, aperçu en aplats (`perf/open-before-forge-layer`, `perf/plain-tint-first-layer`) | Nous, jamais porté | COMPL : rien d'équivalent chez lui | Non : absent des deux versions |

### 1.2 Ouverture du match dans la page

| Gain | Côté | Relation | Survit à la fusion ? |
|---|---|---|---|
| Carte gardée d'un match à l'autre, par carte et qualité (`4510cb1b`) | Nous, repris de lui | MÊME : son `01d699f4` le fait par l'adresse du fichier | Remplacé par le sien (étude de fusion, 1.3) |
| Session de la scène gardée entre deux matchs, libérée 10 minutes après la sortie | Nous | CONTRA avec son fil de dessin par match (`6c59d65e`), qui jette tout à la fermeture : chez lui une réouverture coûte autant qu'une ouverture (93 s et 93 s sur Live Fire, son `docs/TODO.md`) | Oui en mode « dans la page » ; PERDU si le fil séparé est activé |
| Couche gardée par son fichier partagé (`448533ae`) | Nous | COMPL : chez lui la couche reste rangée par match | À rebrancher (enrobage côté hôte + `useVariantLayer`) |
| Scène montée avant le document, carte téléchargée pendant ce temps (`66c550e3`) | Nous | COMPL : son idée voisine (demander armes et armures pendant le chargement de la carte, 12,6 s d'attente en série) est « à moitié écrite, jamais lancée » | À re-clé sur son adresse de fichier de carte |
| Réservation de la carte dès qu'elle est tenue, plafond du cache réglable (`dc33d72d`, `50fe7606`) | Nous | COMPL | À refaire pour la réservation, sans conflit pour le plafond |
| Pas de compression HTTP sur le bureau | Nous (LevelUp) | COMPL | Oui : hors du fork |
| Cache des programmes graphiques agrandi dans la fenêtre | Les deux | MÊME idée, réglage CONTRA : nous 1 Gio disque / 256 Mio mémoire, lui 512 / 512 après avoir mesuré que des tailles inégales font tout recompiler (ouvertures de 205 et 244 s) | Hors du fork. Vérifié : le cache de l'application installée pèse 55 Mo, sous les 256 Mio : le défaut qu'il décrit n'est pas atteint aujourd'hui. Correctif préventif, pas un gain immédiat |
| Ne compiler que ce qui peut se dessiner (`63d9fd62` : 123 -> 99 s à cache vide), compiler une seule fois (`2b315009`), programmes courts gardés aussi (`8747ed35`, `2a007954`) | Lui | COMPL | Oui |
| Liste de programmes précompilée à l'installation (62,7 s, 12 cartes classées) | Lui | COMPL | NON pour nous : c'est une étape de SON écran d'installation, que la page hôte n'a pas |
| Registre et événements du match servis depuis un cache serveur (`6bc245be`, `ca02929b`, `3cbbe5cc`) | Lui | COMPL | Oui (routes copiées dans l'hôte) |
| Peintures du HUD, plaques, traceurs préparés au chargement (`c768a6a5` et suivants) | Lui | COMPL pour la fluidité ; allonge le chargement | Oui ; risque d'ouverture plus longue, voir section 4 |
| Pièces de bras en cache de session (`perf/first-person-piece-cache`) | Nous, non publié | - | Reste local (décision du 14/12) |

### 1.3 Images par seconde et mémoire de la page

| Gain | Côté | Relation | Survit à la fusion ? |
|---|---|---|---|
| Moins de triangles dans la carte fusionnée : 2,38 M au lieu de 6,55 M sur Aquarius (vérifié dans les deux journaux de construction), le reste en instances avec niveaux de détail (`ead28f6d`) | Lui | Seul | Oui, par la reconstruction des cartes |
| Carte cachée derrière les murs non dessinée (`cf16f3ea`, `7b2b0723`), herbe, lampes, cadavres figés | Lui | Seul | Oui |
| Son propre chemin de dessin à la place de three (`961d3696`), listes de dessin gardées (-5 à -9 % par image) | Lui | Seul | Seulement si notre paquet applique son correctif de three (étape F5 de l'étude de fusion). Sans lui : aucun gain |
| Étiquettes dessinées dans l'image (+1 à +14 images par seconde selon la carte graphique) | Lui | Seul | Oui |
| Fil de dessin séparé (+5 à +17 %) | Lui | CONTRA avec notre session gardée | Non retenu pour la 8.4.0 (étude de fusion) |
| Niveaux de texture rendus au processeur après envoi (`daa04bf7`), sondes et tampons rendus à la fermeture (`4d111f40`) | Lui | COMPL avec notre libération de session | Oui |
| Libération complète de la scène à la sortie (`releaseSceneSession`, 21 ressources à reprendre), budget mémoire de l'index de rayons (`ae61f672`) | Nous | COMPL | À étendre (étude de fusion, 1.3) |
| Nos six commits de vitesse de la vue | Nous | Aucun gain mesurable le 10/12 (84 à 86 images par seconde partout, plafond de l'écran) | Non refaits |

## 2. Mesure de la construction, même machine, en alternance

Méthode (vérifiée) : deux exécutables compilés dans le scratchpad à partir d'archives des deux
commits ; commandes `build-mesh` et `build-variant`, qualité standard, textures par défaut (KTX2),
jeu installé lu en lecture seule ; une construction à la fois ; chaque sortie dans un dossier neuf ;
`IT3D_DATA_DIR` posé sur un dossier vide du scratchpad. Sans cette variable, le journal serait parti
dans `%LOCALAPPDATA%\infinite-theater-3d\data\logs` (dossier réel) : vérifié avant le premier
lancement, et le dossier réel n'a pas bougé (dernier fichier du 12/12). Les sous-commandes de
construction n'ont pas de cache d'encodage : chaque lancement est froid.

Trois réglages :

- « nous » : notre version, 8 cœurs sur 16 en priorité basse. C'est ce que fait notre serveur
  aujourd'hui, que le joueur attende ou non.
- « lui, 8 cœurs » : sa version dans les mêmes conditions. Compare les deux codes à moyens égaux.
- « lui, 16 cœurs » : sa version avec la part de machine qu'elle prend quand le joueur attend. C'est
  ce que le joueur verra après la fusion. La ligne de commande ne le permet pas : un exécutable de
  banc y ajoute trois lignes (lecture d'une variable d'environnement), sans rien changer d'autre.
  Vérifié : mêmes fichiers, octet pour octet, qu'à 8 cœurs.

Temps écoulé en secondes, passe 1 / passe 2 (ordre inversé à la passe 2) :

| Construction | Nous | Lui, 8 cœurs | Lui, 16 cœurs |
|---|---|---|---|
| Aquarius, carte | 40,4 / 32,8 | 22,4 / 12,8 | 13,5 / 11,3 |
| Aquarius, couche | 6,9 / 5,8 | 5,5 / 6,0 | 4,8 / 4,2 |
| Solitude, carte | 6,4 / 6,0 | 7,1 / 4,5 | 6,4 / 4,4 |
| Solitude, couche | 39,5 / 34,6 | 28,9 / 32,2 | 23,3 / 23,7 |
| **Aquarius, carte + couche (moyenne)** | **43,0** | **23,4** | **16,9** |
| **Solitude, carte + couche (moyenne)** | **43,3** | **36,4** | **28,9** |

Temps processeur en secondes (passe 1 / passe 2) :

| Construction | Nous | Lui, 8 cœurs | Lui, 16 cœurs |
|---|---|---|---|
| Aquarius, carte | 75,8 / 77,6 | 70,1 / 67,3 | 70,3 / 69,0 |
| Aquarius, couche | 33,6 / 33,1 | 31,1 / 32,1 | 31,7 / 31,2 |
| Solitude, carte | 7,6 / 7,5 | 7,1 / 6,0 | 7,2 / 6,4 |
| Solitude, couche | 218,2 / 217,5 | 199,7 / 203,5 | 202,4 / 204,3 |

Mémoire de pointe du processus, en Go (passe 1 / passe 2) :

| Construction | Nous | Lui, 8 cœurs | Lui, 16 cœurs |
|---|---|---|---|
| Aquarius, carte | 3,30 / 3,68 | 3,80 / 3,78 | 3,99 / 3,63 |
| Aquarius, couche | 0,58 / 0,54 | 0,74 / 0,63 | 0,72 / 0,59 |
| Solitude, carte | 0,40 / 0,40 | 0,77 / 0,78 | 0,72 / 0,67 |
| Solitude, couche | 1,59 / 1,86 | 2,00 / 2,57 | 2,09 / 2,19 |

Détail par étape, carte d'Aquarius, passe 2, d'après le journal de chaque construction (secondes) :

| Étape | Nous | Lui, 8 cœurs | Lui, 16 cœurs |
|---|---|---|---|
| Géométrie | 4,9 | 2,1 | 1,6 |
| Éclairage | 3,1 | pendant la géométrie | pendant la géométrie |
| Écriture | 5,5 | 1,7 | 1,9 |
| Textures (773 ou 774 images encodées) | 9,2 | 7,3 | 6,4 |
| Compression de la géométrie | 1,7 | 1,4 | 1,1 |
| Total annoncé par le journal | 24,3 | 12,5 | 11,0 |

Ce que disent ces chiffres :

- Vérifié : sa version construit Aquarius (carte + couche) 2,5 fois plus vite que la nôtre, 43 s ->
  17 s, et Solitude 1,5 fois plus vite, 43 s -> 29 s. Ses propres chiffres (31 -> 12 s, 39 -> 20 s)
  comparaient son ancien code au nouveau ; contre le NÔTRE, l'écart est du même ordre, parce que
  notre version est son ancien code sur ce point : nous n'avions rien changé à la construction.
- Vérifié : le temps processeur ne baisse que de 8 % environ. Le gain vient du parallélisme (étapes
  faites côte à côte, tous les cœurs quand le joueur attend), pas d'un travail en moins. Sur une
  machine à 4 ou 6 cœurs le gain sera plus petit (ses mesures sur un portable 6 cœurs : 34,7 s + 14,2 s
  pour Aquarius).
- Vérifié : sur une couche Forge, presque tout le temps est l'encodage des textures (28 s sur 32 à
  8 cœurs, des deux côtés, 810 images). Son code n'y gagne que par le nombre de cœurs. C'est le
  reste à gagner le plus gros (section 3).
- Vérifié : la mémoire de pointe monte un peu avec sa version, de 0,2 à 0,5 Go.
- Vérifié : la carte d'Aquarius pèse 449 Mo chez lui contre 414 Mo chez nous (+8 % à télécharger par
  la page à la première ouverture), pour 2,4 M de triangles fusionnés au lieu de 6,5 M.

Qualité haute : non mesurée. Trois lancements étaient prévus ; la garde des 8 Go libres les a
retenus (2,4 Go libres à 15 h 18, mémoire prise par d'autres travaux).

## 3. Ce que nos anciennes branches ajouteraient à son code actuel

Aucune de nos branches de vitesse de la construction n'est dans notre version actuelle ni dans la
sienne (vérifié par recherche des fichiers et par `git log`).

### Mémoire de construction (`perf/map-build-memory`, `16d9a03e`)

- Vérifié : rejouer le commit sur son code échoue sur 7 fichiers et 16 blocs en conflit, au cœur de
  l'écriture du fichier (`glb_couches.go`, `glb_tampon.go`, `textures_monde.go`), qu'il a réécrit le
  26/12. Pas faisable proprement en une heure : essai annulé.
- Sa partie « temps » (encoder les PNG en parallèle) n'a plus d'objet : il ne produit plus de PNG.
- Essai de remplacement, sans toucher à son code : limiter la mémoire du ramasse-miettes de Go
  pendant la construction. Mesuré sur sa version à 16 cœurs, un lancement chacun, fichiers produits
  identiques octet pour octet :

| Construction | Sans limite | Avec limite | Coût en temps |
|---|---|---|---|
| Aquarius, carte, limite 2 Gio | 3,6 à 4,0 Go | 2,47 Go | 14,2 s contre 11,3 à 13,5 s |
| Aquarius, carte, ramasse-miettes deux fois plus fréquent | 3,6 à 4,0 Go | 3,35 Go | 10,2 s (aucun) |
| Solitude, couche, limite 1 Gio | 2,1 à 2,2 Go | 1,42 Go | 28,6 s contre 23,5 s |

  Déduit : une bonne part de la pointe est de la mémoire déjà libérable, pas des données vivantes.
  Une limite rend 1,2 à 1,5 Go sur Aquarius pour 1 à 3 s. Notre ancienne branche rendait 2 Go sur
  Streets en standard et 7 Go en haute ; ce qu'elle rendrait EN PLUS de la limite sur son code n'est
  pas mesuré.

### Textures Forge partagées (`perf/shared-forge-textures`)

Même idée disponible chez lui sous une autre forme : un cache d'encodage rangé par contenu
(`texcompress.WithEncodeCache`), qu'il n'utilise que pour les armes. Essai jetable : le brancher sur
la construction des cartes et des couches (trois lignes dans l'exécutable de banc). Sa version,
16 cœurs, un lancement chacun :

| Cas | Sans cache | Avec cache | Fichier produit |
|---|---|---|---|
| Solitude, couche, cache vide | 23,3 / 23,7 s | 28,2 s (83 Mo écrits) | Identique |
| Solitude, autre mode, après le premier | environ 23,5 s | **3,8 s** (temps processeur 6 s au lieu de 204) | Propre à ce mode |
| Fortitude (autre carte Forge), après Solitude | 23,9 s | **18,9 s** (190 images trouvées sur 557) | Même taille |
| Aquarius, carte, cache vide | 11,3 à 13,5 s | 14,8 s | Identique |
| Aquarius, carte, reconstruite avec le cache | 11,3 à 13,5 s | **6,7 s** | Identique |

Place prise : 128 Mo pour ces trois constructions (1 829 fichiers).

Vérifié : c'est le gain que visait notre branche abandonnée « une couche par carte » (D-25), sans
son défaut : chaque mode garde sa couche légère, et le second mode coûte 4 s au lieu de 23.
Déduit : le coût de 3 à 5 s à cache vide est dans le bruit du poste (un seul lancement) ; à remesurer.

### Les autres branches

- `perf/build-before-film` : déjà dans notre version (`9396ca40`), à garder à la fusion.
- `perf/awaited-match-first` : même but que son « toute la machine quand le joueur attend ». Sans objet.
- `perf/one-layer-per-map` : abandonnée, et remplacée en mieux par le cache ci-dessus.
- `perf/open-before-forge-layer`, `perf/plain-tint-first-layer` : non essayées (elles touchent la vue
  web, en conflit lourd à la fusion). Elles cacheraient les 4 à 24 s d'attente de la couche à la
  première ouverture d'une carte Forge. Déduit : avec le cache d'encodage l'attente restante ne
  concerne plus que la toute première couche d'une carte ; l'effort ne se justifie plus.

## 4. Conclusion

### Ce que la fusion donnera

- Vérifié : première ouverture d'une carte jamais construite, 26 s de moins sur Aquarius et 14 s de
  moins sur Solitude sur ce poste. Ce gain s'ajoute tel quel à nos gains d'ouverture, qui portent sur
  les étapes suivantes (téléchargement, décodage, mise en chauffe).
- Vérifié sur les constantes : la fusion fait reconstruire une fois chaque carte (format 156 -> 160)
  et chaque couche (17 -> 19). Le dossier 3D commun contient 206 cartes (19 Go) et 116 couches. La
  reconstruction se fait à l'ouverture, carte par carte : c'est précisément là que son gain sert.
- Déduit de ses mesures : plus d'images par seconde sur les cartes lourdes (triangles divisés par
  2,7 sur Aquarius, carte cachée non dessinée). Sur Live Fire, notre poste était déjà au plafond de
  l'écran le 10/12 : pas de gain visible à attendre là.

### Ce que la fusion risque de perdre, et le contrôle qui le montre

| Risque | Contrôle |
|---|---|
| Second match sur la même carte qui redevient aussi long que le premier (session ou carte non gardée) | Outil `D:\LevelUp\outils-gestes\mesure-ouverture-3d`, cas « autre match, même carte » : référence 11,8 s, poids 71 Mo. Un poids de plusieurs centaines de Mo = carte retéléchargée |
| Couche retéléchargée à chaque match (rangement par fichier partagé non rebranché) | Même outil, cas « retour au premier match » : référence 35 Mo. Test `host_variant_identity_test` |
| Premier match plus long : son chargement prépare plus de choses (HUD, pièces de bras de tous les joueurs) et ses propres ouvertures « programmes déjà gardés » vont de 26 à 65 s sur des machines plus fortes | Même outil, premier match : référence 22 à 24 s. C'est le gate L2 de l'étude de fusion (pas plus de 20 % au-dessus) |
| Scène montée avant le document non rebranchée | Étapes de l'outil : le téléchargement de la carte doit commencer pendant l'attente du document |
| Aucun gain d'images par seconde (correctif de three absent du paquet) | Compteur d'images sur Aquarius avant et après, même instant, même joueur suivi |
| Constructions de fond qui prennent toute la machine du serveur LevelUp | Journal : ligne `build processor limit ... waited=true` seulement quand une page attend |
| Construction lancée avant le film perdue | Test de `fetch_prefetch` de notre fork (rouge si le code a disparu) |

### Optimisations à ajouter par-dessus (au plus trois)

1. **Cache d'encodage branché sur les cartes et les couches.** Gain mesuré : second mode d'une carte
   Forge 23,5 s -> 3,8 s ; autre carte Forge 23,9 s -> 18,9 s ; reconstruction après un changement de
   format 12 s -> 6,7 s. Coût : trois lignes dans le serveur de l'hôte, environ 40 à 80 Mo de disque
   par carte, une règle de plafond à écrire. Vaut l'effort : chaque fusion de ses versions change les
   numéros de format et fait tout reconstruire. À proposer aussi chez lui (il note lui-même que la
   couche « encode chaque image à nouveau », 12,6 de ses 15,5 s).
2. **Limite de mémoire pendant une construction.** Gain mesuré : 1,2 à 1,5 Go de moins en pointe sur
   Aquarius, pour 1 à 3 s. Coût : quelques lignes là où la priorité est déjà baissée. Vaut l'effort
   seulement si un poste à 16 Go doit ouvrir un match pendant une construction ; sur ce poste, non.
3. Pas de troisième piste qui vaille l'effort aujourd'hui. Les candidats (garder les blocs du jeu
   dans les couches, demander armes et armures pendant le chargement de la carte) sont dans SA liste,
   touchent le rendu ou la vue, et ne sont pas mesurés.

Le cumul « nos anciennes branches par-dessus son code » ne vaut pas l'effort : la branche mémoire ne
se rejoue pas, et les deux idées utiles (textures partagées, mémoire) s'obtiennent à moindre coût par
ce qu'il a déjà écrit.

## Ce qui a été fait pour l'établir

- Lu : `docs/PERFORMANCE.md` (sections 20 et 21), `docs/PERFORMANCE-TRACKER.md`, `docs/TODO.md` de sa
  branche ; notre plan du 09/12 (B.4, B.5, C.5 quinquies et sexies) ; `RESULTATS.md` de l'outil de
  mesure (lu, non lancé) ; l'étude de fusion ; les commits de nos branches `perf/*`.
- Mesuré : 24 constructions de la série, 9 d'essai. Relevé brut, scripts et journaux :
  `C:\Users\Guillaume\AppData\Local\Temp\claude\s\928362192579\scratchpad\v2-cartes\logs\mesures.csv`
  (dossier temporaire : les fichiers construits sont supprimés à la fin de l'étude).
- Rien n'a été écrit dans les deux clones, dans le dossier 3D commun, ni dans les données de son
  application. Trois variantes de carte ont été COPIÉES depuis `D:\LevelUp\replay3d\matches` vers le
  scratchpad pour servir d'entrée.

## En bref

- Les deux travaux se cumulent : le sien accélère la construction (Aquarius 43 s -> 17 s, Solitude
  43 s -> 29 s, mesuré ici contre NOTRE version) et les images par seconde ; le nôtre accélère
  l'ouverture dans la page. Le seul vrai conflit est son fil de dessin séparé, déjà écarté.
- Nos anciennes branches de vitesse n'apportent plus rien telles quelles ; leurs deux idées utiles
  s'obtiennent avec son propre code (cache d'encodage : 23,5 s -> 3,8 s pour un second mode).
- La fusion reconstruit une fois les 206 cartes et 116 couches du dossier commun, à l'ouverture.

Décisions attendues : **ajouter le cache d'encodage aux cartes et couches après la fusion** (gain
mesuré, trois lignes, un plafond de disque à fixer) ; **dire si la limite de mémoire vaut un lot**
(utile seulement pour un poste à 16 Go).

Attention : le gain d'ouverture de la 8.3 (22 s, puis 12 s) n'est tenu que par le contrôle L2 ; son
chargement prépare plus de choses qu'avant et peut l'allonger.
