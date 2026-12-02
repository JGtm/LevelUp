# PLAN — Rejeu en 3D dans l'application de bureau (2026-11-15)

Statut : **réécrit le 2026-11-29, validé par le user le même jour (« Oui go »), en exécution.** Les sections 0, 1 bis, 1 ter et 2 à 9 remplacent
les anciens lots 0, A, B, C, D, E et la revue finale, écrits avant les décisions D-14 à D-27. Les blocs
« Amendé le … » et la section 1 (D-1 à D-13) sont des décisions : ils sont gardés tels quels. Quand un bloc
ancien contredit un bloc plus récent, le plus récent prime. Rien ne s'exécute avant la validation du user :
les décisions proposées de la section 1 ter (D-28 à D-34), puis le go.
Contrat d'exécution : skill `plan-execution`, complété par `levelup-plan` (ordre strict dans chaque piste, un
item clos et vérifié avant le suivant, aucune case vide à la clôture, zéro correctif hors périmètre,
découvertes en section 8). Grille relue le 2026-11-29 : skill `plan-review`, résultat dans
`annexes_rejeu_3d/revue_plan_2026-11-29.md`.

**Amendé le 2026-11-17** par le plan maître `.ai/PLAN_MAITRE_8_3_0_2026-11-17.md`, qui fixe l'ordre entre
plans, les fichiers partagés et la borne machine. Réponse du user du 2026-11-17 (plan maître, DM-2 : « Tout ce
que le plan permet ») : les items ouverts « dès le go, sans le source » démarrent. Restent attendus du user :
le source du contributeur, la validation de D-13, puis le go du reste du plan. Règles du plan maître qui
s'appliquent ici :
- rien de ce plan n'entre dans `release/v8.3.0` avant la Gate 0 (source reçu et mesuré), sauf D.2 ;
- D.2 part sur sa branche `refactor/rejeu-moteur-2d` et fusionne dans `release/v8.3.0` dès son gate, avant
  l'item E.1 de la refonte ;
- les items web qui se posent dans les cadres (C.5, C.8, D.3, E.5) attendent la fusion de la refonte ;
- A.4 attend l'intégration de la piste G du plan backlog (mêmes fichiers de capacités) ;
- un écart qui demanderait de changer le décodeur ou le document de rejeu (mesure M-4 comprise) revient au
  user avant tout code : une seule montée du décodeur et une seule régénération par version ;
- worktrees `C:/t/3d-<piste>`, sans aucune jonction ; borne de 4 agents d'écriture commune aux quatre plans.
Faits mis à jour le 2026-11-17 : `release/v8.3.0` porte le décodeur v1.4.1 et la brique des cartes v1.3.1 ;
`ui/ReplayCanvas.tsx` fait 810 lignes ; l'item 0.1 est `[~]` (le pilote de la 8.3.0 est la session du plan
maître).

**Amendé le 2026-11-22** après lecture du dépôt du contributeur, `llampwall/installation-08` (AGPL-3.0, public
depuis le 2026-11-13), et échange avec le user. Ce bloc prime sur les sections qu'il contredit. Elles seront
réécrites quand le contributeur aura répondu sur le découpage (D-15) ; d'ici là, rien de ce plan ne s'exécute.

- **D-14 — pour tout ce qui est 3D, la version du contributeur fait foi.** User, 2026-11-22 : « sur tout ce qui
  est 3D, c'est sa version qui fait foi […] sa scene 3D est la bonne et je la veux comme lui le rend ».
  LevelUp ne réécrit ni ne réinterprète sa scène. Les items C.2, C.4 et C.7 (logique de scène, caméras,
  contours) ne s'écrivent plus ici : ils deviennent du branchement. La version de `three` est celle de son
  paquet (C.1 à revoir).
- **D-15 — sa scène arrive comme une dépendance publiée, pas comme une copie.** Recommandation retenue par le
  user le 2026-11-22 (« ok avec tes deeux recos »), SOUS RÉSERVE de l'accord du contributeur (« faut voir s'il
  sera partant pour ce découpage »). Amende D-12 : ni cinquième brique chez JGtm, ni lecteur réécrit dans
  LevelUp.
  - Un paquet web : la scène 3D telle qu'il la rend. Il reçoit de la page hôte le document de rejeu,
    l'horloge, le joueur suivi, Seul / Masquer, la langue et les couleurs. Il expose son rendu image par image.
  - Un module Go : ses constructeurs de cartes, d'armes, d'armures, de bras et de peintures, aujourd'hui sous
    `internal/` de son dépôt, donc non importables. Le serveur de LevelUp les appelle avec ses dossiers et ses
    règles de cache (D-11 inchangée).
  - Récupération de ses évolutions : il pose un tag ; un robot de dépendances ouvre la PR de montée sur la
    branche de release ; CI verte, fusion, version mineure de LevelUp.
  - Repli s'il refuse le découpage : import mécanique de ses dossiers à chaque tag, sans les modifier, derrière
    une couche d'adaptation de LevelUp. À retrancher avec le user avant tout code.
- **D-16 — frontière entre sa scène et la page.** Retenu par le user le 2026-11-22 (même message). La vue 3D et
  son HUD en vue subjective sont les siens. La barre de lecture, le fil et les fiches restent ceux de la page
  de LevelUp. Amende D-10 : plus de variante de HUD à dessiner, reste son emplacement dans les cadres.
- **D-17 — l'export vidéo et la capture d'écran de LevelUp prennent la vue 3D.** User, 2026-11-22 : « l'export
  video ou capture d'écran comme il existe en 2D, doit être rendu compatible ». Retire l'export de la 3D du
  « hors périmètre » de la section 0. Exige de son paquet le rendu image par image (D-15).
- **D-18 — le décodeur d'abord, en v1.6.0.** Retenu par le user le 2026-11-22 (même message). La v1.5.0 sort
  comme son plan le prévoit, sans ajout. Les canaux que sa copie du décodeur porte et que la nôtre n'a pas
  (pistes à pleine cadence, direction des tirs par la visée, arme en main, causes des morts, munitions,
  gestes, postures, hauteur et pleine cadence des projectiles) remontent ensuite, rebasés sur la v1.5.0.
  - Collision constatée : la v1.5.0 fait passer le schéma du document de 125 à 126 ; sa copie emploie déjà 126
    et 127 pour la hauteur et la pleine cadence des projectiles. Les numéros sont à réattribuer au rebase.
  - **La 3D reste dans la 8.3.0.** User, 2026-11-22 : « non la 3D en 8.3.0 ». La 8.3.0 attend donc la v1.6.0
    du décodeur. Deux montées du décodeur tombent dans la même version de LevelUp (v1.5.0, puis v1.6.0) : la
    régénération du parc se lance une seule fois, à la publication (règle 19). Le go donné d'avance pour une
    régénération à la v1.5.0 (plan du décodeur) est à revoir par le user avec la session du décodeur.
  - Les copies modifiées de la brique des cartes et du lecteur de fichiers remontent elles aussi. Un module Go
    publié ne transmet pas ses directives `replace` à qui en dépend : tant que ses constructeurs s'appuient
    sur des copies locales, LevelUp ne peut pas les importer.
- **Constats sur pièces du 2026-11-22.**
  - L'item 0.2 n'attend plus le source : le dépôt est public.
  - Son application web est une copie de `features/match-replay` de LevelUp (142 chemins communs sur 464)
    augmentée de 211 fichiers de scène 3D. Son serveur Go a sa propre authentification, son propre
    téléchargement des films et son propre dossier de données.
  - Il embarque des copies modifiées de trois briques : décodeur v1.3.6 porté (schéma 127), cartes v1.0.1,
    lecteur de fichiers v1.0.1. LevelUp exige v1.4.1, v1.4.0 et v1.2.0.
  - Item 0.7 : les deux demandes sont faites. Contours en couleur d'équipe, visibles à travers les murs
    (`scene3d/outline3d.ts`). Mini-carte de coin dans la vue 3D, orientation verrouillable, un clic ouvre la
    vue 2D (`scene3d/topDownMinimap3d.ts`). Selon D-14, sa mini-carte remplace celle du lot D ; reste à voir
    si elle peut afficher la vue Plan de LevelUp (D-7).
  - Aucune interface de pilotage par un hôte n'existe : routes de données, origine locale seule, routeur par
    fragment d'URL.
- **Attendu.** Du contributeur : son accord sur D-15 et sur la remontée de ses changements dans les trois
  briques. La note destinée à ses agents lui a été transmise le 2026-11-22 puis retirée du dépôt ; elle se relit dans le commit `d65dadaa39`.

**Amendé le 2026-11-24** à la demande du user (« il faut réfléchir à la génération auto et/ou à la demande des
replays 3D […] c'est vraiment plus long et lourd que le 2D donc faut penser à l'expérience utilisateur de bout
en bout »). Ce bloc ouvre une décision ; il ne tranche rien.

- **D-19 — quand et comment un rejeu 3D se prépare : À INSTRUIRE (item 0.9), puis à trancher par le user.**
  - Ce que le plan dit aujourd'hui : construction à la demande seulement (D-11, tranchée le 2026-11-15),
    une file à une construction à la fois (B.4), un état « file, pourcentage, place occupée » (B.5), aucune
    construction anticipée. Le plan ne dit rien de ce que le user voit et peut faire entre le clic sur « 3D » et
    la scène affichée, ni de la préparation automatique. D-19 rouvre ce point de D-11 et de B.4.
  - Trois modes à comparer, sur les mesures M-1 (durée, taille, mémoire d'une construction) :
    1. à la demande seule (état actuel du plan) ;
    2. automatique : la carte d'un match se prépare après sa synchronisation ou la génération de son rejeu 2D,
       hors du mode jeu, bornée par le plafond du cache et la garde d'espace libre de D-11 ; à borner aussi dans
       son périmètre (derniers matchs seulement, cartes les plus jouées, ou bibliothèques communes seules) ;
    3. mixte : bibliothèques communes et cartes récentes préparées d'avance, le reste à la demande.
  - File d'attente : dire si une file est nécessaire et laquelle. Deux modèles à lire avant de choisir :
    - LevelUp, rejeu 2D : `internal/replayregen` (demandes persistées dans un fichier, reprise au redémarrage,
      un film à la fois, doublon sans effet, plafond de dix demandes, attente pendant une partie, pause, rang
      dans la file et étape « téléchargement » puis « construction » rendus à la page) ;
    - projet voisin `csstat` (dossier parent, `apps/api/src/queues/index.ts`, `workers/replay.worker.ts`,
      `routes/matches.ts`) : file dédiée à la génération du rejeu, séparée de l'analyse du match pour ne pas la
      bloquer ; un travail à la fois ; identifiant de travail stable par match, donc un second clic rend le
      travail en cours ; progression par paliers ; notification à celui qui a demandé, à la fin comme à
      l'échec ; drapeau « en cours » remis à zéro quand aucun travail vivant ne le porte ; génération
      automatique après l'analyse, coupée pour les traitements de masse afin de ne pas saturer la file. Sa
      mécanique repose sur Redis et BullMQ, exclus ici (bureau autonome, serveur Go) : c'est le procédé qui se
      reprend, pas l'outil.
    - Question propre à la 3D : l'unité de travail est la CARTE (et les bibliothèques communes), pas le match.
      Plusieurs demandes de matchs joués sur la même carte se rangent sur une seule construction.
  - Expérience de bout en bout, à écrire puis à maquetter (prototype interactif) avant tout code :
    - premier usage : durée et place annoncées avant de lancer la préparation des bibliothèques communes ;
    - au clic sur « 3D » d'un match dont la carte n'est pas prête : durée estimée, rang dans la file, étape en
      cours, pourcentage ; le rejeu 2D reste utilisable pendant l'attente ;
    - le user quitte la page ou l'application : la construction continue ou reprend, et il est prévenu quand
      c'est prêt (notification de l'application, repère sur le match) ;
    - annuler une demande, changer d'avis, demander plusieurs matchs d'affilée ;
    - échec, place insuffisante, jeu mis à jour pendant la construction, partie lancée pendant la construction ;
    - sens du repère « rejeu 3D » (D-13) : « ouvrable tout de suite » ou « à préparer », et un moyen de préparer
      un match sans l'ouvrir ;
    - priorité entre une préparation automatique en cours et une demande explicite du user.
  - Sortie attendue de 0.9 : `annexes_rejeu_3d/generation_et_file.md` (comparaison chiffrée des trois modes,
    recommandation, parcours écrit), puis la maquette. Les items B.4, B.5, B.6, C.5 et E.1 à E.5 se réécrivent
    selon la décision.

Constats relus sur pièces le 2026-11-15 sur `origin/release/v8.2.0` (`0ccbed4e2c`) et sur le binaire
`infinite-theater-3d-0.1.0-test.8` du contributeur llampwall (lu, non lancé). L'exécutant les RE-VÉRIFIE
sur la tête de `release/v8.3.0` avant de coder (base déplacée le 2026-11-15, voir D-2).

---

## Amendé le 2026-11-29 — piste des PR vers le dépôt du contributeur

Contexte : le contributeur ne répond plus sur l'intégration depuis le 2026-11-27 ; rien de public depuis
le 2026-11-23. Sa branche `feat/levelup-host` (2026-11-19) décrit un exécutable embarqué piloté par
messages, contraire à D-15, et rien n'en est codé. Pièces : `annexes_rejeu_3d/audit_optimisations.md`,
`annexes_rejeu_3d/pr_candidates.md`.

- **D-20 — fork public et PR par ajout.** User, 2026-11-29 (« ok pour la méthode et l'ordre des PR »).
  Fork `JGtm/installation-08`, sa branche principale tenue identique à celle du contributeur ; une branche
  par PR tirée de sa branche principale, un sujet, en anglais, selon son `CLAUDE.md`. La vision D-15 se pose
  par une façade publique AJOUTÉE (paquet Go public qui appelle ses constructeurs internes, point d'entrée
  web avec adresse de serveur fournie par l'hôte), sans déplacer un fichier : son application autonome ne
  change pas. Un test de contrat dans son dépôt compile la façade. Aucune poussée vers le fork sans accord
  du user.
- **D-21 — LevelUp dépend du fork en attendant ses fusions.** User, 2026-11-29. Son module se déclare
  `github.com/llampwall/infinite-theater-3d` : LevelUp l'exige avec un `replace` vers une version
  étiquetée du fork, retiré quand le contributeur fusionne ; s'il ne fusionne pas, le fork devient la source,
  crédit gardé. Ce n'est pas une brique au sens de l'ADR 0043 ; l'ADR de l'intégration 3D s'écrit avec le
  premier code d'intégration et porte cette règle.
- **D-22 — pas de relance du contributeur.** User, 2026-11-29 : les descriptions des PR portent la vision et
  ses raisons ; aucun message séparé.
- **D-9 amendé** (voir D-9) : contours du contributeur gardés.

Piste PR (ordre décidé par le user, une PR close avant la suivante ; une PR est close quand elle est ouverte
chez le contributeur, gates verts ; sa fusion est son geste et ne bloque pas la suivante) :
- [x] PR.1 (ouverte le 2026-11-29 : `llampwall/installation-08#2`, trois commits, gates ciblés Go et web verts,
      un vrai film décodé de bout en bout au schéma 127 ; paquet complet non lancé, PowerShell 7 absent du poste)
      Son application passe au décodeur publié v1.6.1. Préalable : inventaire de ses retouches marquées
      `LOCAL-CHANGE` dans ses copies des trois briques (240 marques), chacune notée « présente dans la
      brique publiée » ou « à remonter » ; les secondes passent d'abord dans la brique (une version de brique).
      Constat du 2026-11-29 : ses schémas 128 à 130 (`attach`, `deto`, `padCandidates`) sont dans la v1.6.1.
      Inventaire fait le 2026-11-29 (`annexes_rejeu_3d/retouches_briques_contributeur.md`) : décodeur, 28
      fonctionnalités, 20 présentes (dont 9 sous d'autres clés : `damage`, `gestures`, `reloads`...), 1 absente
      (seconde famille du Stalker Rifle, environ 6 lignes), 2 propres à l'application (scores cibles,
      `killCauses`), 5 abandons sans perte. La PR « décodeur seul » est faisable sans remontée préalable,
      en adaptant son application aux clés renommées. Cartes : sa copie porte l'export 3D complet (environ
      18 700 lignes de production, absentes de la v1.4.0, vérifié : aucun `glb*.go` publié) ; lecteur de
      fichiers : environ 380 lignes absentes, dont un décalage du compagnon `.module_hd1` en conflit avec la
      calibration de la v1.2.0. Ces deux copies restent en `replace` dans la PR.1.
- [x] PR.2 (f ouverte : `#8`, une couche par carte tous modes, fidélité prouvée contre l ancienne règle ; les six ouvertes le 2026-11-29, rien vu à l écran ; a ouverte le 2026-11-29 : `llampwall/installation-08#3` ; b ouverte : `#4` ; c ouverte : `#5`, ouverture avant la couche Forge, rien vu à l écran ; d ouverte : `#6`, textures Forge en dépôt partagé par lots du bundle, sans purge ; e ouverte : `#7`, empilée sur #5, couche provisoire en teintes unies, conflits d ajouts voisins avec #6 ; premier morceau du film lu avant le reste, même clé de cache prouvée par test, conflit léger avec #3 dans `runner.go` signalé) Accélérations, ordre validé par le user le 2026-11-29 (seconde passe de l'audit, une PR chacune) :
      (a) priorité au match attendu ; (b) statistiques et variante avant le film, préparation lancée au
      téléchargement ; (c) l'écran de chargement n'attend plus la couche Forge ; (d) dépôt de textures partagé
      pour les couches Forge ; (e) ouverture d'abord en teintes unies, remplacée par la couche texturée
      (étape provisoire validée par le user) ; (f) un fichier par carte pour tous les modes.
- **D-23 — l'export 3D reste dans le code du contributeur.** User, 2026-11-29 (« ok pour tes recos »). Sa
  copie de `halo-infinite-map-images` porte l'export 3D (environ 18 700 lignes) : il reste chez lui, derrière
  la façade ; la brique publie seulement les points d'accroche qu'il emploie (21 fichiers de la brique
  modifiés dans sa copie), par une version mineure de la brique, avant PR.3. La seconde famille du Stalker
  Rifle entre dans la v1.7.0 du décodeur (plan du backlog du 2026-11-29, F8.1).
- **D-25 — feu vert unique pour pousser les PR de la série.** User, 2026-11-29 (« oui et ok ») : chaque PR de
  la piste est poussée sur le fork et ouverte chez le contributeur dès qu'elle est vérifiée sur pièces par le
  pilote (gates rejoués, aucune donnée personnelle, auteur JGtm en adresse masquée), sans redemander.
  Remplace la dernière phrase de D-20.
- **D-24 — préparation déclenchée par la synchronisation de LevelUp, film lu dans l'archive de LevelUp.**
  User, 2026-11-29 (« oui ok »), tranche en partie D-19 : la préparation 3D d'un match est AUTOMATIQUE,
  demandée par LevelUp quand sa synchronisation enregistre le match (souvent avant que le joueur l'ouvre),
  par la façade ; un build lourd à la fois, en Standard, le High restant à la demande. La scène lit le film
  dans l'archive de LevelUp (`PathResolver.FilmArchiveDir()`) au lieu de le retélécharger. Restent à instruire
  par l'item 0.9 : la file d'attente (borne, ordre, disque), le parcours du joueur et ce qui se passe sur
  le serveur hébergé (ni carte graphique ni fichiers du jeu). Se branche après PR.3 (façade).
- [ ] PR.2bis (constat du 2026-11-29, préalable de PR.3) Go ignore les `replace` d un module importé : LevelUp ne peut
      importer son module tant qu il dépend de ses copies modifiées de `halo-infinite-map-images` (environ 18 700
      lignes d export 3D, 21 fichiers de la brique modifiés) et de `halo-infinite-files-reader` (environ 380 lignes,
      dont un décalage du compagnon `.module_hd1` en conflit avec la calibration de la v1.2.0). Suite : points
      d accroche publiés par la brique des cartes et export 3D déplacé dans ses paquets à lui (D-23) ; lecteur de
      fichiers : remontée dans la brique. **Tranché par le user le 2026-11-29 (« ok pour tes trois recos ») :** ses
      ajouts au lecteur de fichiers remontent dans la brique (v1.3.0, conflit de calibration instruit avant tout
      code) ; la brique des cartes publie les points d accroche (v1.5.0) ; la PR qui déplace son export dans ses
      paquets ne s ouvre chez lui qu après une première réaction de sa part. Instruction : `annexes_rejeu_3d/remontees_briques.md`.
- **D-26 — ce qui remonte dans les briques.** User, 2026-11-29 (« ok avec tes recos »), après l'instruction
  `annexes_rejeu_3d/remontees_briques.md`, amende D-23 : sur les 18 700 lignes de sa copie de la brique des
  cartes, seul l'export glTF (17 fichiers `glb*`, environ 2 700 lignes) et ses matériaux et émissifs (environ
  1 000 lignes, liés à ses shaders) restent dans son code ; les lecteurs génériques des fichiers du jeu (tags,
  images, bitmaps, maillages) entrent dans `halo-infinite-map-images` v1.5.0, en addition, avec la dépendance
  `bcn` (MIT, Go pur, décision du pilote) ; la méthode exportée `RuntimeGeoAsset.Bounds` est gardée. Ses trois
  retouches qui changent une sortie employée par LevelUp (bornes de déquantification des `rtgo`, échelle des
  objets Forge, références typées des définitions Forge) se MESURENT d'abord (tests `gamefiles` nommés, un à la
  fois), puis le user choisit : les prendre (fonds de carte refaits) ou non. Lecteur de fichiers v1.3.0 : ses
  ajouts en addition et sa correction du calage du compagnon `.module_hd1` (la v1.2.0 écarte toute base
  négative), prouvée par test d'empreinte avant / après et par un test `gamefiles` (décision du pilote).
- [x] PR.2bis.1 (publiée le 2026-11-29 : PR #4 de la brique fusionnée, tag `v1.3.0`, release GitHub ; CI verte ; empreintes avant / après : seules les 25 entrées du compagnon changent ; `TestCompagnonsHd1Installation` vert sur le jeu, 38 compagnons ; deux empreintes de `TestEmpreinteLecteurDeModules` à refiger dans la brique des cartes, PR.2bis.3) Lecteur de fichiers v1.3.0.
- [x] PR.2bis.2 (mesure du 2026-11-29, `annexes_rejeu_3d/mesure_retouches_sortie.md` ; décision du user le même jour, « ok avec tes recos ») Retouche 1 (bornes des `rtgo`, juste, prouvée) et retouche 3 (références typées, juste) PRISES dans la v1.5.0, avec une seule recuisson des fonds Rendu et Relief, lancée sur go du user, carte par carte ; retouche 2 (échelle Forge) NON prise dans la brique : son code l applique chez lui (champ publié par le lecteur v1.3.0), la version du contributeur fait foi ; pas d issue tant qu un doute n est pas établi sur sa chaîne complète ; cuisson en mémoire de Cliffhanger et Fragmentation autorisée pour savoir si le calage publié bouge.
- [x] PR.2bis.3 (publiée le 2026-11-29 : PR #7 de la brique fusionnée, tag `v1.5.0`, release GitHub, CI verte ; `gorelease` contre v1.4.0 : 72 ajouts, aucune rupture, après correction d une rupture trouvée par le pilote ; calage de Cliffhanger et Fragmentation identique aux sidecars publiés, cuisson en mémoire ; son export compile contre la brique) Brique des cartes v1.5.0.
- [ ] PR.2ter (fusions faites le 2026-11-29 : les sept PR réunies sur `integration/levelup` du fork, poussée, gates ciblés Go et web verts, film réel décodé ; restent la montée vers les briques publiées, le déplacement de son export et la façade) (user, 2026-11-29 : cette session pilote la suite) Branche d'intégration `integration/levelup` du fork,
      tirée de sa branche principale : fusion des PR #2 à #8, conflits réglés une fois ; montée vers les briques
      publiées de PR.2bis et déplacement de son export dans ses paquets ; puis la façade (PR.3) ; une version
      étiquetée du fork, que LevelUp exige par `replace` (D-21). Rien ne s'ouvre chez le contributeur sans sa
      réaction (PR.2bis).
      Montée faite le 2026-11-29 (vérifiée par le pilote : build, `go mod tidy -diff` vide, `go list -deps` avec
      et sans tags sans `third_party/map-images` ni `files-reader`, tests de `mapexport`, `gameroot`, `mapmesh`,
      `weapons`, `spartanpieces` verts ; par l agent : film réel décodé, 7 tests `gamefiles` un par processus,
      carte native et calque Forge identiques à l octet, module jetable qui compile sa scène sans autre `replace`).
      Décisions du pilote : la recherche d installation par lecteur C à Z perdue au passage est rétablie dans
      `internal/gameroot` (comportement du contributeur, pas un écart voulu ; fait, `85685be8`, poussé sur le fork ;
      seul reste non couvert un Steam sans clé de registre, cas rare laissé tel quel) ; les tests de recensement des images
      et des noms de Bandit, qui lisent l état privé des briques, sont retirés de son dépôt (voir Découvertes).
- **Information du 2026-11-29 (user) :** le contributeur dit avoir beaucoup travaillé en local et publier
  prochainement. Trajectoire inchangée (user). À sa publication : relire ce qu'il a poussé ; pour chaque PR #2 à
  #8, dire si elle s'applique encore, à rebaser ou devenue sans objet (et la fermer avec un mot) ; rejouer la
  branche `integration/levelup` sur sa nouvelle branche principale ; revoir la liste des symboles de la façade
  et de la v1.5.0 de la brique des cartes contre son nouveau code.
- [x] PR.3 (faite le 2026-11-29 sur le fork, branche `integration/levelup` poussée en `8dde379e` ; vérifiée par le pilote : build, `go mod tidy -diff` vide, tests de `theater` dont le contrat, `gameroot`, `mapexport` verts, `theater` sans code de fenêtre, tsc propre, tests `src/embed` et `src/lib/api` verts ; déplacement suivi par git en renommages, 117 fichiers ; pas d étiquette : LevelUp prend une pseudo-version sur sa branche de travail, étiquette avant `main`, ADR 0043 ; PR chez le contributeur après sa première réaction) Façade Go, puis façade web, avec le test de contrat.
      Conception rendue le 2026-11-29 (`annexes_rejeu_3d/facade_conception.md`, agent Fable, lecture seule) :
      un paquet public `theater` qui exporte un `http.Handler` de ses routes et `Open` / `Register` / `Prepare` /
      `Status` / `PrepareLibraries` / `Close` ; côté web, `mountScene(el, host)` livré en bibliothèque bâtie.
      Constat vérifié par le pilote : son serveur est en `package main` (90 fichiers), non importable. La façade
      Go exige de déplacer ses fichiers de routes dans un paquet importable, ce qui amende la lettre de D-20
      (« sans déplacer un fichier ») : **D-27, user, 2026-11-29 (« ok ») : ses fichiers de routes passent par
      un déplacement mécanique dans `internal/server`, son exécutable et sa commande de build inchangés ; d abord
      sur le fork, la PR chez lui seulement après sa première réaction.** Exécution : Go (commits 1 à 5 et 9 de
      l annexe) et web (commits 6 à 8) en deux pistes parallèles, deux worktrees, fusionnées sur
      `integration/levelup`.
      Piste web rendue le 2026-11-29 (`integration/levelup-web`, trois commits ; vérifié par le pilote : tsc
      propre, tests `src/embed` et `src/lib/api` verts, auteur JGtm masqué, aucune donnée personnelle ; par
      l agent : build de l application identique à l empreinte près, 60 adresses passées par `serverUrl`).
      Décisions du pilote : la scène ne lance pas seule une construction (`autoBuild` faux par défaut), la
      préparation vient de la synchronisation par la façade Go (D-24) ; les adresses d icônes et de médailles
      portées par le document restent celles du document, servies par LevelUp qui le compose.
      Piste Go rendue le 2026-11-29 (`integration/levelup-go`, six commits : routes et sous-commandes déplacées
      dans `internal/server`, `IdentityOfChunk0`, source de données à quatre lectures, `AllowOrigin` et
      `BuildRevision`, `KillCauses`, paquet `theater` et test de contrat ; par l agent : 12 tests de routes
      témoins identiques avant et après, module extérieur qui importe `theater` sans code de fenêtre).
      Décisions du pilote : `datadir.go` reste dans `internal/server` ; `Prepare` en High passe devant la file
      (demande explicite du joueur), Standard derrière ; `KillCauses` contrôlé sur un vrai film avant d en
      faire le chemin de LevelUp (en cours). Décision du pilote : ses causes de mort
      (`killCauses`, lues par 6 fichiers de sa scène, vérifié) sont produites par une fonction de la façade à
      partir du décodage que LevelUp fait déjà, sans second décodage ; à confirmer par l exécutant sur le code de
      LevelUp.
- [x] PR.3bis (faite le 2026-11-30, `51c26f17` poussé sur `integration/levelup` ; vérifié par le pilote : build, vet, 21 tests de la façade et du serveur verts, un test ancien sauté faute de droit de lien symbolique) Façade : `Usage`, `RemoveMatch`, `RemoveMap`, `Cancel`, `LibrariesStatus` (L0.1, point 3) ; une texture partagée n est effacée que si aucun calque restant ne la nomme, jamais pendant un build de calque. LevelUp passe à ce commit du fork au lot 3 (L1.1 a pris `8dde379e`).
- [ ] PR.3ter (audit du 2026-11-30, `annexes_rejeu_3d/audit_traitement_taille_memoire.md`) Vitesse et mémoire des constructions de cartes, sans changer la sortie : (1) images du fichier intermédiaire encodées sur tous les cœurs (environ la moitié du temps de construction) ; (2) mémoire bornée (haute définition de 8,6 Go à environ 3 Go, déduit). Décision du pilote : 1 et 2 sur la branche d intégration du fork, empreintes identiques exigées sur Streets, PR chez le contributeur après sa publication. Faites le 2026-11-30 (`896ebd28`, poussé sur `integration/levelup`) : sorties identiques à l octet dans les deux qualités (vérifié sur les empreintes) ; haute définition de 326 s et 9,5 Go à 252 s et 3,7 Go, standard de 111 s et 5,0 Go à 85 s et 3,1 Go (rejoués le même jour) ; la compression des textures reste l étape la plus longue. (3) dépôt de textures commun aux cartes natives et haute définition en complément de la qualité standard (−304 Mo pour les deux qualités de Streets, au moins 10 % par carte) : change le format, touche ses fichiers les plus remaniés, à proposer après sa publication. Haute définition seule écartée par l audit (2,2 fois le coût). Règle de départ validée par le user le 2026-11-30 (« ok pour la règle de départ ») : standard pour la préparation automatique, haute définition pour les matchs dont on rend un clip (plan des temps forts) et à la demande du joueur ; à confirmer ou corriger après une comparaison à l écran en 1080p sur Streets, vue d ensemble et vue subjective (ligne `verifs` au lot 4).
- (2026-11-30) La branche principale du contributeur a avancé de deux commits le 2026-11-29 (`aade5ccc`, `3ea7b3e4` : HUD, arme en main à la largeur du jeu, barre de bouclier), 9 fichiers ; ce n est pas la grande publication annoncée. `integration/levelup` reste sur `2b783f4a` : à rejouer sur sa tête au prochain passage (lot 6).
- [x] PR.3quater (ouverte le 2026-11-30 : `llampwall/installation-08#9`, commit `16d9a03e` sur sa tête `3ea7b3e4` ; sorties identiques à l octet sur son code, Streets standard 121 s et 5,0 Go devient 91 s et 3,0 Go, haute définition 397 s et 10,6 Go devient 282 s et 3,4 Go ; vérifié par le pilote : build, corps de PR sans donnée personnelle) (lancée le 2026-11-30 sur accord du user, « ok vas-y, lance la PR ») Port de `896ebd28` sur sa branche principale publique (`3ea7b3e4`), preuve d octets identiques sur son code, PR ouverte chez lui.
- (2026-11-30, L3.5) Demande à ajouter à PR.4 : une erreur typée « carte inconnue » de la façade, pour remplacer la détection par le texte de l erreur côté LevelUp.
- [~] PR.4 (partie hôte faite le 2026-11-30 sur le fork, `ff7a9a1f` poussé sur `integration/levelup` : Seul et Masquer sur tous les calques avec la règle de la 2D, un élément à plusieurs joueurs s affiche dès qu un de ses joueurs est affiché ; mise en évidence ; masquage de la mini-carte ; `theater.ErrMapUnknown` ; marqueurs de porteurs, éteints par défaut ; vérifié par le pilote : build, tests de la façade, typage, 45 tests ciblés ; reste : clips en vue subjective, lot C du plan des temps forts ; PR chez le contributeur après sa publication) Fonctionnalités par la façade : Seul / Masquer sur tous les calques, joueurs mis en évidence,
      porteur d'arme puissante ou d'équipement, clips en vue subjective (temps forts).

## 0. Objectif et critère de succès

Objectif : dans l'application de bureau, le joueur ouvre un rejeu en 3D rendu par la scène du contributeur,
dans la page de rejeu de LevelUp, sur un match que la synchronisation a déjà préparé.

Critère de succès observable : sur le poste du user, un match synchronisé affiche le repère « rejeu 3D » ; le
commutateur 2D / 3D ouvre la scène dans les cadres de la page ; la barre de lecture, le fil et les fiches de
LevelUp la pilotent ; Seul / Masquer agit sur tous les calques ; l'export vidéo et la capture prennent la vue
3D ; le site hébergé ne montre rien de la 3D et ne compile pas son code.

Demande d'origine du user (2026-11-15), toujours valable : rejeu 3D réservé au bureau ; question « où est
installé Halo Infinite » avec l'accord du joueur ; commutateur 2D / 3D ; mini-carte en vue 3D. Niveau visé :
celui du contributeur, dont la version fait foi (D-14).

Côté fork, le travail est fait : PR.1 à PR.3 (façade Go `theater` et façade web `mountScene`, branche
`integration/levelup`). PR.4 reste dans le fork. Ce plan couvre le côté LevelUp.

| Lot | Ce que le user verra | Critère de succès | Effort |
|---|---|---|---|
| 0 | Un prototype animé du parcours, de la synchronisation à la scène | D-19 tranchée par le user sur le prototype | moyen |
| 1 | Rien à l'écran | LevelUp compile avec la scène au bureau, sans elle en hébergé ; ADR écrit ; fonds Rendu et Relief refaits carte par carte | lourd (recuisson) |
| 2 | Question « Où est installé Halo Infinite ? » et section « Rejeu 3D » de l'onglet Jeux | Aucun disque lu avant la réponse ; « Pas maintenant » laisse le réglage éteint | moyen |
| 3 | Rien à l'écran (routes) | Un match synchronisé se prépare seul ; son état se lit par l'API de LevelUp | lourd |
| 4 | La scène 3D dans la page de rejeu | Critère de succès ci-dessus, en lecture et pas seulement à l'arrêt | lourd |
| 5 | Repère « rejeu 3D » et filtre « Avec rejeu 3D » | Règle D-13 tenue ; rien de changé hors bureau | moyen |
| 6 | Rien à l'écran | Procédure de montée du fork écrite et jouée une fois | rapide |
| R | Rien à l'écran | Revue finale close, `make gate-push` vert, vérifications à l'écran faites | moyen |

Hors périmètre : sons extraits de l'installation ; clips des temps forts (plan à part, après celui-ci) ; les
fonctionnalités de PR.4 autres que Seul / Masquer ; toute réécriture de la scène (D-14).

## 1. Décisions

- **D-1 — partir du travail du contributeur.** **Tranché (user, 2026-11-15) : « il m'a donné son code exprès
  pour que je travaille l'intégration, j'ai sa validation ».** Le source reste à recevoir : les paquets
  test.8 et test.9 ne contiennent que l'exécutable (item 0.2).
  - Constat : son application lit déjà la géométrie, les lumières, les textures, les animations, les armures
    et les peintures depuis le jeu. Sa copie de `halo-infinite-map-images` (v1.0.1) porte des lecteurs que la
    nôtre (v1.3.0) n'a pas, et il a porté en Go une partie d'Ekur (GPL-3.0-or-later). Son code source n'est
    pas public (`llampwall/infinite-theater-3d` introuvable). L'AGPL donne droit au source à qui reçoit le
    binaire.
  - Viser sa qualité (D-3, D-4) revient en pratique à reprendre son code.
  - Proposition : le user lui demande le source et lui propose de contribuer. La lecture du jeu passe dans
    le dépôt `halo-infinite-map-images` ; le lecteur 3D s'adapte au document de rejeu de LevelUp. Ses crédits
    sont conservés, comme l'exige sa clause 7(b). Les mentions de copyright d'Ekur restent dans les fichiers
    qui le portent.
  - Si le source n'arrive pas, la qualité visée n'est plus tenable en 8.3.0, et le
    plan revient au user avant toute exécution.
- **D-2 — base.** **Tranché (user, 2026-11-15) : `release/v8.3.0`.** Le user visait d'abord la 8.2.0. Il a
  ensuite sorti la 3D et les temps forts de la 8.2.0 pour la 8.3.0 (décision relayée par le pilote
  levelup-dd le 2026-11-15). `release/v8.3.0` a été créée depuis `origin/main` (`5ecbcfe934`).
  - Règles de la release, celles du pilote de la 8.3.0, à relire au go : pas de PR ; chaque lot se pousse
    sur `release/v8.3.0` après ses portes, rebasé juste avant l'envoi ; SHA transmis au pilote.
  - Sous-branche `feat/rejeu-3d`, un worktree par agent (`LevelUp-wt-3d-<lot>`, SANS jonction vers `data/`).
  - Conséquence : la sortie de la 8.3.0 attend la clôture de ce plan. À annoncer au pilote avant le lot A.
- **D-3 — qualité de la carte.** **Tranché (user, 2026-11-15) : qualité du contributeur, « pas de version
  légère ».** Réglages de rendu à la volée dans le menu « Vue » (ombres, définition, distance d'affichage),
  sans reconstruction ni place en plus. La place sur le disque relève de D-11.
- **D-11 — stratégie anti-saturation du disque.** **Tranché (user, 2026-11-15, « ouais ok ») : proposition
  retenue, à affiner par l'audit 0.8.**
  - Constat : la place se compte **par carte, pas par match**. Une carte construite sert à tous les matchs
    joués dessus ; un match n'ajoute qu'un petit manifeste (quelques Ko). S'y ajoutent les bibliothèques
    communes (armes, armures, bras, peintures), construites une seule fois : rien que l'export des peintures
    fait 109 Mo en 52 000 fichiers, d'après le contributeur. Le reste est mesuré en M-1. Ordre de grandeur :
    20 à 40 cartes jouées font 12 à 36 Go à 600-900 Mo pièce. Le jeu compte environ 114 cartes, Forge
    comprises.
  - **Construction à la demande seulement.** Une carte ne se construit qu'à l'ouverture d'un rejeu en 3D sur
    cette carte. Jamais de construction de toutes les cartes des matchs en base au démarrage, contrairement
    au lecteur du contributeur.
  - **Plafond du cache 3D**, réglable dans Jeux, 20 Go par défaut. Au-delà, les cartes ouvertes il y a le
    plus longtemps sont supprimées. La carte du rejeu ouvert et les bibliothèques communes ne le sont jamais.
  - **Garde d'espace libre.** Avant chaque construction, le serveur vérifie qu'il restera au moins 10 Go
    libres sur le disque après la construction estimée. Sinon, rien n'est construit. Le message dit la place
    manquante et propose « Libérer l'espace » ou de changer de dossier ; la 2D reste disponible.
  - **Dossier des fichiers 3D** au choix, sur le modèle de l'archive des films (`FolderPickButton`, sur un
    autre disque par exemple). Le changement déplace les fichiers, comme `film archive-move`.
  - **Textures communes rangées une seule fois.** Si M-1 montre que des cartes partagent des textures, un
    dépôt commun par empreinte les range une fois pour toutes les cartes, comme le fait déjà la bibliothèque
    des bras du contributeur.
  - **Ménage automatique.** Les fichiers d'une construction échouée ou interrompue sont supprimés. Une carte
    reconstruite après une mise à jour du jeu remplace l'ancienne, supprimée une fois la nouvelle prête.
    Désactiver « Rejeu 3D » demande s'il faut supprimer les fichiers 3D.
  - Affichage dans Jeux : place occupée, plafond, espace libre du disque, « Libérer l'espace ».
- **D-4 — joueurs.** **Tranché (user, 2026-11-15) : niveau du contributeur.** Cela couvre le corps animé du
  Spartan, les pièces d'armure et les peintures du joueur (sa personnalisation publique), l'arme en main et
  les bras en 1re personne.
- **D-5 — moment de la question.** **Tranché (user, 2026-11-15).**
  - Le réglage « Rejeu 3D » vit dans l'onglet **Jeux** (`titles`, `TitlesTab`). Il est visible au bureau
    seulement, et porte trois états : `non_demande`, `refuse`, chemin.
  - La question s'affiche à trois moments : dans l'assistant d'installation neuve ; en carte d'accueil tant
    que l'état est `non_demande` (app mise à jour) ; à l'activation de « Rejeu 3D » dans l'onglet Jeux.
  - « Pas maintenant » écrit `refuse` : la carte ne revient plus, et l'activation reste possible dans Jeux.
- **D-6 — recherche.** **Tranché (user, 2026-11-15) : oui.** Seulement les emplacements de la boutique
  choisie. Pour Steam : registre `SteamPath`, puis les bibliothèques de `libraryfolders.vdf`. Pour Xbox :
  `<lecteur>:\XboxGames\Halo Infinite\Content\deploy` sur chaque lecteur fixe. Si rien n'est trouvé, proposer
  « Parcourir ». Aucune recherche avant le clic.
- **D-7 — mini-carte.** **Tranché (user, 2026-11-15) : oui, un peu écartée des bords.**
  - Coin bas gauche du lecteur 3D, carrée, environ 22 % de la largeur, écartée des bords (marge par token
    d'espacement, valeur fixée par la maquette).
  - Centrée sur le joueur suivi (sinon sur la caméra libre), rayon par défaut 30 m, avec les niveaux de zoom
    de la 2D.
  - **Verrouillée au nord (user, 2026-11-15) : elle ne tourne jamais avec la caméra.** Le « nord » est
    l'orientation par quarts de tour choisie pour la carte en 2D. Seul le cône de la caméra tourne.
    Le user a transmis ce point au contributeur : vérifier à l'intégration s'il l'a traité (item 0.7).
    (amendé le 2026-11-17, plan de refonte D-14) Le « nord » est l'orientation EFFECTIVE de la 2D, rotation
    automatique comprise.
  - Clic sur la mini-carte = recentrer la caméra libre.
- **D-8 — emplacement.** **Tranché (user, 2026-11-15) : ok.** La 3D occupe l'emplacement de `ReplayCanvas`,
  donc les cadres Standard / Cinéma / Plein cadre l'accueillent sans changement. (amendé le 2026-11-17, plan
  de refonte D-9 et F.3, validés par le user le 2026-11-15) Le commutateur 2D / 3D va dans l'emplacement en
  superposition à gauche du bouton « Vue », posé par l'item F.3 de la refonte, et non dans le panneau de
  `settings/ReplayViewMenu.tsx`.
- **D-9 — joueurs vus à travers les murs.** **Demandé par le user (2026-11-15), transmis au contributeur.**
  Un joueur caché par un mur reste visible par son seul contour (silhouette surlignée), à la couleur de son
  équipe (tokens). Un joueur visible n'a pas de contour. Seul / Masquer s'appliquent aussi aux contours.
  Vérifier à l'intégration si le contributeur l'a fait (item 0.7) ; sinon, c'est l'item C.7.
  **Amendé le 2026-11-29 (user) :** on garde la version du contributeur, qui trace tous les joueurs vivants,
  visibles ou non (`outlineShaders3d.ts` ne lit pas la profondeur). La règle « un joueur visible n'a pas de
  contour » est retirée ; Seul / Masquer s'applique toujours aux contours. L'item C.7 est sans objet.
- **D-10 — HUD en vue 3D.** **À trancher sur maquette (item C.0).** Constat : le lecteur du contributeur
  affiche un HUD complet (vie, bouclier, arme, munitions, grenades, équipement, fil des éliminations, score).
  Sur la page de rejeu, le fil, les fiches joueurs et le bandeau de score le répètent. Proposition :
  - HUD réduit au joueur suivi : réticule, vie et bouclier, arme et munitions, grenades et équipement ;
  - ni fil des éliminations ni score dans la 3D, car la page les montre déjà ;
  - (amendé le 2026-11-17, plan de refonte D-2 et D-4) en Cinéma et en Plein cadre, les fiches et le fil
    restent à l'écran : le HUD ne reprend ni le fil ni le score, dans aucun cadre. La maquette C.0 se dessine
    DANS les cadres validés de la refonte (tableaux A, K et D du canevas de la refonte), jamais sur l'ancienne
    page.

- **D-12 — où vit le code.** **Tranché (user, 2026-11-15, « ok parfait, à voir comment le contributeur a pensé les choses ») : proposition retenue, confrontée en 0.2 au découpage du source du contributeur ; un écart est rapporté au user avant le lot B.**
  - **Une cinquième brique Go** pour l'export 3D depuis le jeu : cartes, armes, armures, corps et
    animations du Spartan, bras, peintures. Nom proposé : `JGtm/halo-infinite-3d-assets`, module
    `github.com/JGtm/halo-infinite-3d-assets`, AGPL-3.0. Les fichiers portés d'Ekur gardent leur en-tête
    GPL-3.0-or-later, et la clause 7(b) du contributeur s'applique à sa part (README et NOTICE).
    - Motif : c'est le premier critère de séparation de l'ADR 0043, un contributeur externe. llampwall peut y
      contribuer directement et son application autonome peut en dépendre au lieu d'en garder une copie.
      Ses tests `gamefiles` lourds ne pèsent pas sur la CI de LevelUp.
    - Rang : la brique 3D importe `halo-infinite-map-images` (lecture de la géométrie de carte déjà là) et
      `halo-infinite-files-reader`. Aucune brique n'importe la brique 3D.
    - Les lecteurs génériques de formats du jeu (textures, modèles, animations) qu'il a ajoutés à sa copie
      de `halo-infinite-map-images` vont dans la brique la plus basse qui en a besoin. Le rangement fichier
      par fichier se décide en 0.2, avec l'audit 0.8.
    - La détection de l'installation (A.1) reste dans `halo-infinite-map-images`, où vit déjà `DeployRoot`.
    - Aucun fichier extrait du jeu dans la brique (ADR 0041) : ses tests lisent l'installation derrière le
      tag `gamefiles`.
  - **Le lecteur 3D reste dans LevelUp** (`apps/web/src/features/match-replay/three/`). Il est branché sur le
    document de rejeu, l'horloge, Seul / Masquer, les tokens de couleur et l'i18n de LevelUp. Un paquet npm
    partagé avec l'application du contributeur n'est envisagé que si lui le demande, dans un plan à part.
  - **L'exploitation reste dans LevelUp**, selon le découpage de l'ADR 0042 : réglage, file de construction,
    cache et anti-saturation, routes, capacités.
  - Gestes : la création du dépôt et l'accès du contributeur reviennent au user. Les PR et les tags de la
    brique sont délégués à sa session. Amendement de l'ADR 0043 (cinquième brique) et ligne de la table
    `archlint/briques_imports_test.go`.

- **D-13 — repère « rejeu 3D » dans les listes.** **Demandé par le user (2026-11-15).** **Règle validée par le user le 2026-11-17 (« règle du repère ok ») ; dessin : variante C, couleur ambre.** Les surfaces qui
  disent ou filtrent « rejeu disponible » ont une variante « rejeu 3D disponible » : filtre de l'Explorer,
  tuiles de match, tableaux, page match. Proposition, **à valider** :
  - un match a un rejeu 3D quand son rejeu 2D existe ET que l'export sait construire sa carte depuis le jeu
    installé ;
  - le repère ne dépend pas de la présence de la carte dans le cache : une carte supprimée par le plafond se
    reconstruit à l'ouverture ;
  - hors bureau, ou si « Rejeu 3D » est inactif, rien ne change par rapport à aujourd'hui ;
  - le dessin du repère se choisit sur la maquette C.0 (lot E).
  - **Amendé le 2026-12-01 (message du user : « Option a en effet »)** : le repère et le filtre ne valent que pour un
    match dont le rejeu 3D est PRÊT (préparation Standard prête, fichiers présents) ; en file, en préparation, retiré
    par le plafond ou libéré : pas de repère. Remplace la règle « carte reconnue » du 2026-11-17. Branche
    `fix/rejeu-3d-repere-pret`.

## 1 bis. Orchestration : pistes parallèles et modèles

Règles (elles précisent le contrat `plan-execution` pour ce plan) :
- **Numérotation.** Les items de cette réécriture se nomment `L<lot>.<n>`. Les anciens numéros (0.x, A.x à
  E.x, R.x) sont statués un par un en section 3 et ne s'exécutent plus. L'« item 0.9 » de D-19 et D-24 est
  le lot 0.
- **Branche.** `feat/rejeu-3d` (locale, jamais poussée, vérifié le 2026-11-29), rebasée sur la tête de
  `release/v8.3.0` avant L1.1. Son commit `b1edd4d1bd` (dépendance `three` directe) n'est pas repris ; son
  commit `4610e56677` (règles pures du cache) est gardé. Intégration dans la release : D-28.
- **Pistes.** Dans une piste, ordre strict : un item est clos et vérifié avant le suivant. Des pistes
  différentes tournent en même temps. Un item ne démarre que si sa colonne « Attend » est close.
- **Chemin critique.** L1.1 puis L1.2 (LevelUp compile avec la scène), puis le lot 3, puis L4.3. Le lot 0
  tourne dès le go, car L3.5 à L3.7, L4.5 et le lot 5 l'attendent.
- **Un worktree par agent qui écrit**, dans le dossier parent du dépôt : `../LevelUp-wt-3d-<piste>`. Jamais
  sous `C:\t`, jamais de jonction vers `data/`. Cette règle remplace celle du bloc du 2026-11-17. Chaque
  agent Go reçoit `GOCACHE=%LOCALAPPDATA%\go-build-3d-<piste>` ; à la clôture de la piste :
  `powershell -File scripts/disk-hygiene.ps1 -Lot 3d-<piste> -Apply`.
- **Agents sans commit ni poussée.** Le pilote relit le compte rendu sur pièces, rejoue le gate, commite dans
  le worktree, intègre dans `feat/rejeu-3d`, puis supprime la branche de l'agent.
- **Bornes.** Au plus 4 agents d'écriture en même temps, tous plans confondus. Une seule construction de
  carte, une seule cuisson de fond ou un seul test `gamefiles` à la fois sur la machine. Un agent n'ouvre
  jamais de navigateur.
- **Fichiers partagés.** Une seule piste écrit chacun de ces fichiers à un instant donné : `go.mod` et
  `go.sum` (P1, puis P3 pour L3.1), `package.json` et son verrou (P4), `capabilities.toml`,
  `config/deployment.go`, `domain/bootstrap.go`, `deploymentCapabilities.ts`, `lib/query/keys.ts`,
  `TitlesTab` (P2). `openapi.yaml` et `generated.ts` sont régénérés par le pilote après chaque intégration
  (`make generate-types`), jamais fusionnés à la main.
- **Modèles.** Sonnet par défaut. Haiku pour le mécanique, contrôlé sur pièces par le pilote. Opus : aucun
  item prévu ; s'il en faut un, le motif s'écrit ici avant le lancement. Fable pour l'étape 0 (L0.1) et la
  revue finale (R.1). Tout agent porte `model` explicite. Le pilote annonce le coût et demande avant de
  lancer une vague de plusieurs agents.
- **Gates par niveau.** Tests ciblés par paquet touché à chaque item. `-tags=integration` sur les paquets
  de `sync` ou `persist` touchés. La suite vitest complète tourne une fois, par le pilote, sur la branche
  intégrée. `make gate-push` tourne une seule fois, avant `main` (Gate R).
- **Revue adversariale.** Par lot pour L3.2 (jetons) et L3.5 (synchronisation), sur leur diff. Une revue
  finale sur le diff cumulé (R.1). Une seule ronde chaque fois.
- **Vérifications à l'écran.** Chaque gate ajoute ses lignes à l'artefact unique des vérifications
  (collection `verifs`, état `a_venir`). Le user les fait toutes à la fin (lot R), groupées.

- **Statuts et clôture.** `[x]` fait (date, preuve), `[~]` couvert ailleurs (référence), `[!]` non traité
  (motif écrit). Un item est clos quand ses tests passent, que le pilote a rejoué son gate sur pièces et que
  sa case porte un statut. Un lot est clos quand son gate est vert et que le journal a son entrée. Aucune
  case vide à la clôture du plan.
| Piste | Items | Modèle | Attend |
|---|---|---|---|
| P0 Étape 0 | L0.1 | **Fable** | go |
| P0 | L0.2 | Sonnet | L0.1 |
| P0 | L0.3 | user | L0.2 |
| P1 Socle | L1.1 à L1.5 | Sonnet | go, D-28 à D-30 validées |
| P1 | L1.6 recuisson | pilote, une carte à la fois | L1.2, go du user |
| P2 Installation | L2.1 | Haiku | L1.2 |
| P2 | L2.2 à L2.5 | Sonnet | L2.1 |
| P3 Serveur 3D | L3.1 | Sonnet (dépôt de la brique) | go, D-32 validée |
| P3 | L3.2 à L3.4 | Sonnet | L1.3, L3.1 étiquetée, L2.2 |
| P3 | L3.5 à L3.7 | Sonnet | L3.4, L0.3 |
| P3 | L3.8, L3.9 | Sonnet | L3.4 (L3.8 : D-31 validée) |
| P4 Web | L4.1 | Sonnet | L1.1 (version du fork fixée), D-29 validée |
| P4 | L4.2 | Sonnet | L4.1 |
| P4 | L4.3, L4.4 | Sonnet | L4.2, L3.4, fusion dans la release du jalon 1 du plan des retours à l'écran |
| P4 | L4.5 | Sonnet | L4.4, L3.7 |
| P4 | L4.6 | Sonnet | L4.3 |
| P4 | L4.7 | Sonnet | L4.3, PR.4 (part Seul / Masquer) faite sur le fork et montée par la procédure du lot 6 |
| P4 | L4.8 | Haiku (lecture), puis user | L4.1 |
| P5 Listes | L5.1 à L5.4 | Sonnet | L0.3, L3.7 (L5.3 : L4.4) |
| P6 Entretien | L6.1, L6.2 | Sonnet | L4.3 |
| R Clôture | R.1 | **Fable** | Gates 1 à 6 |
| R | R.2 | Sonnet | R.1 |
| R | R.3, R.4 | Haiku, pilote | R.2 |

Vagues, pour lecture rapide :
- **Dès le go** : P0 (L0.1), P1 (L1.1), P3 (L3.1, dans le dépôt de la brique). Un agent Fable, deux Sonnet.
- **Dès que LevelUp compile avec la scène (L1.2)** : P2, P4 (L4.1, L4.2, L4.8), suite de P1 et de P3.
- **Dès D-19 tranchée (L0.3)** : L3.5 à L3.7, puis L4.5 et le lot 5.
- **Fin** : lot 6, revue finale, vérifications à l'écran, `make gate-push`.

Blocages connus :
- Deux autres plans touchent `features/match-replay` (retours à l'écran du 2026-11-29, backlog du
  2026-11-29). L4.3 attend la fusion du jalon 1 des retours (il refait les cadres). Avant chaque intégration
  web, le pilote rebase `feat/rejeu-3d` sur la release.
- Le plan du backlog prévoit le décodeur v1.7.0 dans la 8.3.0. Sa montée passe par L6.1 (étape 3).
- PR.4 n'est pas commencée. L4.7 l'attend ; sans elle, la Gate 4 ne passe pas (règle du user : Seul /
  Masquer sur tous les calques).
- La 8.3.0 peut sortir sans la 3D (réexamen du user dans la semaine du 30/11). D-28 garde cette porte
  ouverte.

## 1 ter. Décisions proposées le 2026-11-29 (à valider par le user avant le go)

**Validées par le user le 2026-11-29 (« Oui go », en réponse à la liste des recommandations) : D-28 à D-34 telles que proposées, et go du plan.** Branche `feat/rejeu-3d` rebasée sur `release/v8.3.0` (`a1b7f71fb7`) le 2026-11-30, commit `b1edd4d1bd` retiré, règles du cache gardées en `27dc4f4859`.

- **D-28 — une seule fusion dans la release, à la fin. Proposée.** Tout le plan vit sur `feat/rejeu-3d`
  jusqu'à la Gate R. Motif : la 8.3.0 peut sortir sans la 3D, et une intégration à moitié fusionnée
  obligerait à un interrupteur (règle 11). Amende la règle « chaque lot se pousse sur la release » de D-2.
  Si refusée : chaque lot se pousse après son gate, comme D-2.
- **D-29 — comment le paquet web de la scène arrive dans LevelUp. Proposée.** La scène bâtie
  (`npm run build:embed`, un module, une feuille de style, deux fichiers du transcodeur) est jointe en
  archive à une version publiée sur le fork. Sur la branche de travail : une pré-version du fork, sous une
  étiquette non numérotée qui ne change pas la pseudo-version Go. Avant `main` : l'étiquette numérotée du
  fork (D-21), posée par la session comme pour les briques. LevelUp installe l'archive par son adresse,
  empreinte au verrou. À valider : la session publie-t-elle ces versions sur le fork sans redemander ?
  Recommandation : oui.
- **D-30 — étiquette de build `scene3d`. Proposée.** L'import de la scène ne se compile qu'avec
  `-tags=scene3d`, posé par le build du serveur de l'application de bureau. Sans l'étiquette (site hébergé,
  CI Linux, tests courants), un bouchon rend « indisponible ». Motif : son code compile du C++ (`basisu`,
  `meshopt`), le serveur hébergé n'a ni jeu ni carte graphique. Ce que le joueur du site hébergé voit (rien,
  ou un mot qui renvoie au bureau) se tranche en L0.
- **D-31 — causes des morts rangées à part. Proposée.** `theater.KillCauses` est appelée quand LevelUp
  décode déjà le film pour le détail des éliminations ; le résultat va dans un petit fichier par match, à
  côté du rejeu, et s'ajoute sous la clé `killCauses` au document servi à la page, au bureau seulement.
  Rien n'entre dans le fichier du rejeu : aucune régénération du parc. Un rejeu déjà généré reçoit ses causes
  à sa première préparation 3D. Lecteur de la clé : la scène montée (règle 18).
- **D-32 — lectures brutes ajoutées à la brique `halo-api`. Proposée.** `theater.Source` attend les octets
  tels que le service les rend. La brique rend les statistiques en table et la personnalisation en objet
  typé (vérifié : `GetMatchStats`, `GetCustomizationAppearance`) ; la variante de carte et les fichiers
  GameCMS sortent déjà en octets (`TelechargerFichierUGC`, `TelechargerFichierGameCMS`). Deux lectures
  brutes s'ajoutent, en addition, par une version mineure de la brique.
- **D-33 — réglages de rendu de D-3. Proposée.** La façade expose Standard et High, pas les ombres, la
  définition ni la distance d'affichage. Recommandation : ne pas les livrer dans ce plan ; les verser à la
  liste de PR.4. Si le user les veut d'abord, L4.4 attend PR.4 sur ce point.
- **D-36 — licence du serveur de bureau. User, 2026-11-30 (« ok pour la GPLv3 sur le bureau »).** Le serveur de bureau compilé avec l étiquette `scene3d` embarque le décodeur Oodle GPLv3 de la brique de lecture des fichiers, par la scène et la brique des cartes ; permis parce que LevelUp est sous AGPL-3.0 (GPLv3 §13). Le serveur hébergé ne l embarque jamais : garde `licence_gplv3_test.go` rendu sensible aux étiquettes, second test qui limite le chemin au paquet d adaptation. Écrit dans l ADR 0051 et les mentions de tiers du bureau. Constat du même jour : le lot 2 avait fait entrer ce décodeur dans le serveur hébergé (recherche de l installation par `himap`, non étiquetée) ; correction en cours.
- **D-34 — mini-carte.** Celle du contributeur (constat du 2026-11-22, D-14). L4.8 vérifie sur pièces si
  elle sait afficher la vue Plan et rester verrouillée au nord (D-7). Un écart revient au user, qui choisit :
  le demander par PR.4 ou l'accepter.
  - **Amendé le 2026-12-01 (message du user : « ok pour les deux »)** : avec un joueur suivi, la mini-carte (la vue 2D
    réduite) se centre sur lui et ne montre que la portée de son radar ; portée lue dans `regulation.toml`
    `[radar_range_m]` (Arène 18 m, BTB 24 m, règle du user du 2026-09-05), variante absente = carte entière, jamais
    un rayon deviné ; orientation = celle choisie pour la carte en 2D (ADR 0048 D-4), la carte ne tourne pas avec le
    joueur ; sans joueur suivi : carte entière. Branche `feat/rejeu-3d-minicarte-radar`.

Questions que L0 doit trancher avec le user (D-19), avec la recommandation de départ du pilote :
1. **Pendant une partie** : la synchronisation enregistre un match alors que le joueur est souvent dans le
   suivant. Recommandation : même règle que la régénération 2D, aucune construction pendant une partie ; la
   file reprend à la fermeture du jeu ; une demande explicite du joueur passe quand même.
2. **Borne de la préparation automatique** : recommandation, les matchs que la synchronisation vient
   d'enregistrer, les plus récents d'abord, plafonnés en nombre ; l'historique ancien se prépare à
   l'ouverture. Mesure du contributeur à garder en tête : 37 min et 8 Go de pointe pour 17 matchs.
3. **Disque** : plafond 20 Go et 10 Go libres (D-11). La façade n'a ni mesure de place ni suppression.
   Recommandation : deux fonctions ajoutées à la façade sur le fork (place occupée, retrait des fichiers
   d'un match ou d'une carte), plutôt que LevelUp qui supprime dans des dossiers dont il ne tient pas le
   format.
4. **Sens du repère** (D-13) : la brique 3D qui devait dire « carte prise en charge » n'existe plus.
   Recommandation : LevelUp tient un petit index (match enregistré auprès de la scène, dernier état), en
   mémoire et dans un fichier du dossier 3D, écrit par le service seul ; aucun accès disque par ligne,
   aucune écriture en base.

## 2. Ce qui existe (relu sur pièces le 2026-11-29)

- **Façade Go** (fork, branche `integration/levelup`, `8dde379e`, vérifié dans `theater/theater.go`) :
  `Open(Config) (*Host, error)` ; `Config{DataDir, GameRoot, Source, AllowOrigin, BuildRevision}` ;
  `Source{MatchStats, MapVariant, Customization, GameCMSFile}`, quatre lectures en octets ;
  `Match{ID, MapName, ModeName, Chunk0}` ; `Register(ctx, Match) error` ; `Prepare(matchID, Quality) Status`
  (Standard derrière la file, High devant) ; `Status(matchID, Quality) Status` avec sept états (`absent`,
  `queued`, `building`, `ready`, `outdated`, `failed`, `unavailable`) ; `PrepareLibraries()` ;
  `Close(grace)` ; `Handler() http.Handler`, à monter par `http.StripPrefix` derrière la session de l'hôte ;
  `KillCauses(*decfilm.Result, replay.ReplayDocument) []KillCause` (`theater/killcauses.go`).
  Un seul `Host` par processus (`ErrAlreadyOpen`). `Register` ne décode pas le film et n'en copie rien.
- **Façade web** (vérifié dans `web/src/embed/index.ts` et `mountScene.tsx`) :
  `mountScene(el, host): SceneHandle`. `SceneHost` : `serverBase`, `matchId`, `doc`, `frameRef`,
  `followedXuid`, `cameraMode`, `view`, `quality`, `locale`, `action`, `playWindow?`, `timeLimitMs?`,
  `autoBuild?` (faux par défaut), `onLoadState?`, `onBuildState?`. `SceneHandle` : `update`,
  `exportSource()`, `unmount`. Une scène par page. Aucun champ Seul / Masquer (objet de PR.4).
  Build : `npm run build:embed`, sortie `dist-embed/scene3d.js`.
- **Dépendances du module de la scène** (vérifié, son `go.mod`) : lecteur de fichiers v1.3.0, décodeur
  v1.6.1, brique des cartes v1.5.0. LevelUp est en v1.2.0, v1.6.1 et v1.4.0 (vérifié,
  `apps/go-api/go.mod`). Son seul `replace` vise la fenêtre, que `theater` n'importe pas. C++ par cgo dans
  `internal/basisu` et `internal/meshopt` seulement (vérifié).
- **Recherche de l'installation** : `himap.CandidatsInstallation` et `himap.ValideDeploy` sont publiées
  dans la brique des cartes v1.5.0 (vérifié dans le cache des modules).
- **Sur `feat/rejeu-3d`** : règles pures du cache dans `internal/analysis/replay3dcache/` (`PlanEviction`,
  `CheckFreeSpace`), absentes de la release (vérifié).
- **LevelUp, points d'accroche** (vérifiés par recherche, à rouvrir avant de coder) :
  - chemins : `PathResolver.FilmArchiveDir()`, `CacheRootDir()`, `DataRoot()`
    (`internal/domain/title/roots.go`, `registry.go`) ;
  - capacités de déploiement : `internal/config/deployment.go`, `lib/capabilities/deploymentCapabilities.ts` ;
    aucune capacité « jeu installé » ni « 3D » ;
  - modèle de tâche de fond : `internal/replayregen` (`waitTurn` : attente pendant une partie), routes
    `/desktop/replay-regen` ;
  - montage d'un gestionnaire hors Huma : `handlers/static_files.go` (`r.Handle`, `http.StripPrefix`) ;
  - décodage du film pour le détail des éliminations : `internal/replaybuild/kills.go` (`decfilm.Decode`) ;
  - `has_replay` : six fichiers de `internal/domain` (`home`, `match_history`, `explorer`, `teammates`,
    `match_view`, `tactical_cellule`) ; `ReplayScope` : `""`, `with`, `without` ;
  - web : `features/match-replay/` (`ReplayPage.tsx`, `ui/ReplayCanvasBlock.tsx`, `ui/frames/`, `export/`,
    `hooks/useReplayPlayerFocus.ts`, `hooks/useReplayClock.ts`), `lib/match-nav/MatchReplayLink.tsx`,
    `features/explorer/explorerScope.ts` ; aucune dépendance 3D dans `package.json` ;
  - build du serveur de bureau en développement : `scripts/desktop-dev.ps1:56`.
- **Pièges connus.** La coquille retire `LEVELUP_*` de l'environnement du serveur : le dossier du jeu vient
  du réglage, jamais de l'environnement. Le paquet de la scène lit une variable à lui (`IT3D_EKUR_DIR`) :
  LevelUp ne la pose pas ; l'ADR le dit. Les préférences de sa scène vivent en `localStorage` sous des clés
  `replay-*`, proches de celles de la 2D (déduit, à contrôler à l'écran).
- **Mesures disponibles** (`annexes_rejeu_3d/audit_optimisations.md`) : couche d'objets d'une carte Forge,
  25 s à 1 min 30 ; décodage du film, 5 à 6 s ; chargement dans le navigateur, 11 à 20 s à froid ; carte
  native, 2 min en Standard et 8 min en High selon le contributeur. Aucune mesure propre sur carte native.

## 3. Statut des anciens items

`[x]` fait, `[~]` couvert ailleurs (référence), `[!]` non traité (motif). Aucune case vide.

| Ancien item | Statut |
|---|---|
| 0.1 | `[~]` plan maître (2026-11-17) |
| 0.2 | `[~]` dépôt public ; inventaire dans `annexes_rejeu_3d/retouches_briques_contributeur.md` ; licences et crédits : R.4 |
| 0.3 M-1 | `[~]` mesures du journal de son application dans l'audit ; carte native : L0.1 |
| 0.4 M-2 | `[!]` sa scène place les joueurs elle-même (D-14) ; un écart de hauteur se voit à l'écran (lot R) |
| 0.5 M-3 | `[~]` vérification à l'écran du lot R (fluidité dans la fenêtre de l'application) |
| 0.6 M-4 | `[~]` L4.2 |
| 0.7 | `[x]` constats du 2026-11-22 |
| 0.8 | `[x]` audit rendu le 2026-11-29, propositions passées en PR.2 |
| 0.9 | `[~]` lot 0 |
| A.1 | `[x]` publié dans la brique des cartes v1.5.0 |
| A.2 à A.6 | `[~]` lot 2 |
| B.1, B.2 | `[~]` D-23, D-26 : l'export reste chez le contributeur, derrière la façade |
| B.3 | `[~]` L3.3 |
| B.4 | `[~]` la file est celle de la scène (`Prepare`) ; ce qui revient à LevelUp : L3.5 |
| B.4b | `[~]` partie pure faite (`4610e56677`) ; reprise en L3.6 |
| B.5, B.6 | `[~]` L3.4, L3.7 ; tests dans chaque item |
| C.0 | `[x]` publiée le 2026-11-17 ; repère variante C ambre gardé ; HUD, mini-carte et contours sans objet (D-14, D-16, D-9 amendé) |
| C.1 | `[~]` `three` arrive dans le paquet bâti de la scène ; commit non repris ; garde de frontière refait en L4.1 |
| C.2, C.4 | `[~]` D-14 : branchement, L4.3 |
| C.3 | `[~]` L4.3 et L4.7 |
| C.5, C.6 | `[~]` L4.4, L4.5 |
| C.7 | `[~]` sans objet (D-9 amendé) |
| C.8 | `[~]` HUD du contributeur (D-16) |
| D.1, D.3 | `[~]` mini-carte du contributeur (D-34), L4.8 |
| D.2 | `[x]` fusionné le 2026-11-17 |
| E.1 | `[!]` la brique 3D n'existe plus ; question 4 de la section 1 ter, tranchée en L0 |
| E.2 à E.6 | `[~]` lot 5 |
| R.1, R.2 | `[~]` lot R |

## 4. Lot 0 — étape 0 : préparation, file, parcours (D-19, D-24)

Aucun code de LevelUp. Sortie : D-19 tranchée par le user.

- [x] L0.1 (rendue le 2026-11-30 : sept points répondus ; carte native non mesurée, les cinq matchs construits du poste sont en Forge ; la façade a besoin de cinq fonctions, `Usage`, `RemoveMatch`, `RemoveMap`, `Cancel`, `LibrariesStatus`, ajoutées sur le fork par la piste PR, décision du pilote ; « périmé » ne vient que d un changement de format de la scène) (Fable, lecture seule) Instruction `annexes_rejeu_3d/generation_et_file.md`. Elle lit
      `internal/replayregen`, la file de la scène (`internal/meshjobs`, `internal/server` du fork) et
      l'audit. Elle répond, chiffres à l'appui, à cette liste fermée :
      1. borne et ordre de la file côté LevelUp (question 2 de la section 1 ter) ;
      2. pendant une partie (question 1) ;
      3. plafond du disque et garde d'espace libre (question 3), avec la taille mesurée d'une carte native
         et d'une carte Forge dans le dossier de la scène ;
      4. sens du repère et index (question 4) ;
      5. parcours du joueur, état par état : première activation, match en file, en construction, prêt,
         périmé après une mise à jour du jeu, échec, place insuffisante, application fermée pendant une
         construction, demande en High, annulation ;
      6. site hébergé : ce que le joueur y voit ;
      7. forme des réponses d'état (rang, étape, pourcentage, durée estimée ou non).
      Une mesure qui exige de construire une carte se fait une carte à la fois, annoncée au user avant.
- [x] L0.2 (rendu le 2026-11-30, publié en artefact privé https://claude.ai/artifact/8jfmkLPfYJMr9tUNFGvGmd, ligne ajoutée à `verifs` ; onze scènes, les dix états jouables ; relu par le pilote avant publication, aucune donnée personnelle, aucun appel réseau) (Sonnet) Prototype interactif animé du parcours L0.1-5 : une page HTML simple qui défile, où
      chaque état se joue (boutons, progression qui avance), dans les cadres de la page de rejeu. Jamais une
      planche statique, jamais le canevas Design. Source dans `annexes_rejeu_3d/maquette_preparation/`,
      publiée en artefact privé par le pilote, ligne ajoutée à `verifs`.
- [x] L0.3 (user, 2026-11-30 : « ok avec tes recos », sauf le repère : « il faut juste mettre un symbole dans la colonne rejeu déjà existante » ; vérifié par le pilote : l Explorateur a déjà une colonne « Rejeu » et un filtre « Rejeu : tous / Avec rejeu / Sans rejeu » (`lib/i18n/manifests/explorer.toml`) ; donc le repère 3D est un symbole dans cette colonne et le filtre gagne une valeur « Avec rejeu 3D », pas de colonne ni de filtre neufs. Sens du repère : « ce match s ouvre en 3D, carte reconnue ». Site hébergé : aucune 3D possible (ni jeu ni Windows de bureau sur le serveur, user), une ligne inactive qui renvoie à l application de bureau. Libellé « haute définition » retenu. File : 10 matchs automatiques, les plus récents d abord, demande du joueur devant, pause pendant une partie. Question ouverte du user le même jour : ne préparer qu en haute définition ; mesure faite le 2026-11-30 sur Streets, carte native : Standard 3 min 36, 4,1 Go de mémoire au pic, 482 Mo ; haute définition 8 min 50, 8,6 Go, 1 034 Mo ; même géométrie, seules les textures changent ; 1 676 textures, aucune réutilisée ; audit Fable lancé sur le traitement, la taille et la mémoire, `annexes_rejeu_3d/audit_traitement_taille_memoire.md`) Validation du prototype et des sept réponses. Le pilote recopie la décision dans ce plan
      (bloc « Amendé le … », D-19 close) et réécrit L3.5 à L3.7, L4.5 et le lot 5 si elle s'écarte des
      recommandations de la section 1 ter. Une fonction à ajouter à la façade devient un item de la piste
      PR, fait avant L3.6.
- **Gate 0 :** l'annexe répond aux sept points, chacun marqué « vérifié » ou « déduit » ; le prototype
  joue les dix états de L0.1-5 ; un message daté du user valide. Entrée au journal.

## 5. Lot 1 — dépendance et socle

- [x] L1.1 (fait le 2026-11-30, `29da0f031e` sur `feat/rejeu-3d`, gates rejoués par le pilote : deux builds, 0 et 41 paquets de la scène, tests `scene3d` avec et sans étiquette, gardes de briques et d import) `apps/go-api/go.mod` : `require github.com/llampwall/infinite-theater-3d` en pseudo-version du
      commit `integration/levelup` retenu, avec `replace` vers `github.com/JGtm/installation-08` à la même
      pseudo-version (D-21). `make tidy`. Témoin avant : `go list -m all` capturé ; après : seuls changent
      la scène, la brique des cartes (v1.5.0), le lecteur de fichiers (v1.3.0) et leurs dépendances propres.
- [x] L1.2 (fait le 2026-11-30, `29da0f031e` sur `feat/rejeu-3d`, gates rejoués par le pilote : deux builds, 0 et 41 paquets de la scène, tests `scene3d` avec et sans étiquette, gardes de briques et d import) Paquet d'adaptation `internal/scene3d/` : seul paquet qui importe la scène. Ses fichiers qui
      l'importent portent `//go:build scene3d` ; un bouchon sans l'étiquette rend l'état `unavailable`
      (D-30). Pour l'instant : `Open` et `Close` seulement, de quoi prouver la compilation.
      Vérifier d'abord `g++ --version` sur le poste (chaîne msys64 déjà employée par cgo).
- [x] L1.3 (fait le 2026-11-30, `29da0f031e` sur `feat/rejeu-3d`, gates rejoués par le pilote : deux builds, 0 et 41 paquets de la scène, tests `scene3d` avec et sans étiquette, gardes de briques et d import) Garde `internal/archlint/scene3d_import_test.go` : l'import
      `github.com/llampwall/infinite-theater-3d` n'existe que sous `internal/scene3d/`, et seulement dans
      des fichiers qui portent l'étiquette. Liste d'exceptions vide.
- [x] L1.4 (fait le 2026-11-30, `29da0f031e` sur `feat/rejeu-3d`, gates rejoués par le pilote : deux builds, 0 et 41 paquets de la scène, tests `scene3d` avec et sans étiquette, gardes de briques et d import) Builds de bureau : la commande qui bâtit le serveur livré avec l'application et
      `scripts/desktop-dev.ps1` passent `-tags=scene3d`. Les retrouver par
      `git grep -n "cmd/server" -- apps/desktop scripts .github Makefile`. Le build hébergé reste sans
      étiquette. La CI de bureau compile avec l'étiquette et joue
      `go test -tags=scene3d ./internal/scene3d/... ./internal/archlint/...` : sans cela, aucun test
      étiqueté ne tourne en CI.
- [x] L1.5 (fait le 2026-11-30, `29da0f031e` sur `feat/rejeu-3d`, gates rejoués par le pilote : deux builds, 0 et 41 paquets de la scène, tests `scene3d` avec et sans étiquette, gardes de briques et d import) ADR `docs/adr/0051-rejeu-3d-integration.md` (EN seul) : dépendance au fork par `replace` et sa
      règle de retrait (D-21), étiquette de build, paquet d'adaptation unique, première lecture du jeu par
      le serveur en production, dossier des fichiers 3D, variable d'environnement lue par la scène,
      provenance et crédits. Ligne ajoutée à la liste des ADR de `CLAUDE.md`.
- [x] L1.6 (go du user le 2026-11-30 pour la première carte, « tu as le go », puis pour toutes les cartes à la suite, « go pour régénérer toutes les cartes à la suite » : une cuisson à la fois, arrêt à la première carte dont le calage bouge, puis nouvel installeur de test ; Cliffhanger cuit le 2026-11-30 : calage identique, Plan identique, Rendu sans les rochers en surplomb du vide, accepté par le user, « Oui c est nickel » ; fait le 2026-11-30, `33770d6941` puis `18fef801ff` sur `feat/rejeu-3d` : 67 cartes recuites au calage publié inchangé, avis par carte appliqués (7 rognées à la silhouette comme le publié, 60 cuites avec les avis), 3 remises au publié selon les avis, 44 au calage dérivé gardées au publié (au backlog, décision du user : après la 8.3.0) ; Smallhalla rognée à 6,0 % au lieu de 8,6 %, même règle sur une matière nouvelle, acceptée par le pilote) Recuisson des fonds Rendu et Relief (décidée en PR.2bis.2). Sur go du user, **carte par
      carte**, jamais en lot sans redemander ; une cuisson à la fois. Le pilote cuit une première carte,
      compare le calage au sidecar publié, ajoute une ligne à `verifs`, puis demande le go pour la suite.
      Ne bloque pas les lots 2 à 5 ; bloque la Gate R.
- **Gate 1** (depuis `apps/go-api`) :
  - `go build ./cmd/server` puis `go build -tags=scene3d ./cmd/server` ;
  - `go list -deps ./cmd/server | grep -c infinite-theater-3d` rend 0 ; avec `-tags=scene3d`, plus de 0 ;
  - `go test ./internal/archlint/... ./internal/scene3d/...` et les mêmes avec `-tags=scene3d` ;
  - `make go-api-test` ; `make go-api-test-gamefiles` une fois (empreintes des briques montées) ;
  - `make go-api-lint`.
  Entrée au journal.

## 6. Lot 2 — installation du jeu : question, réglage, onglet Jeux (D-5, D-6, D-11)

- [x] L2.1 (fait le 2026-11-30, `1016e07663` sur `feat/rejeu-3d` ; gate 2 rejoué par le pilote : deux builds, tests Go des paquets touchés, typage, 380 tests vitest des réglages, de l installation et des capacités, garde des imports entre features ; plancher de 1 Go sur le plafond et question de suppression à la désactivation reportée à L4.5 acceptés par le pilote) (Haiku) Capacité `can_use_game_install`, vraie au bureau seulement, aux trois endroits :
      `config/deployment.go`, `domain/bootstrap.go`, `deploymentCapabilities.ts`. Clé de titre
      `film.replay_3d = "supported"` dans `config/titles/halo_infinite/mappings/capabilities.toml` ; absente
      pour Halo 5.
- [x] L2.2 (fait le 2026-11-30, `1016e07663` sur `feat/rejeu-3d` ; gate 2 rejoué par le pilote : deux builds, tests Go des paquets touchés, typage, 380 tests vitest des réglages, de l installation et des capacités, garde des imports entre features ; plancher de 1 Go sur le plafond et question de suppression à la désactivation reportée à L4.5 acceptés par le pilote) Réglage `replay_3d` dans `app_settings.json` : `etat` (`non_demande`, `refuse`, `actif`),
      `deploy` (chemin absolu), `plafond_cache` (octets, 20 Go par défaut), `dossier` (chemin absolu ;
      défaut rendu par `PathResolver`). Types dans `internal/domain`, validation dans un handler mince
      (chemin absolu et `himap.ValideDeploy`, 400 sinon), écrivain unique `platform/settings.Store.Update`,
      lecture au démarrage et prise à chaud sur le modèle de `film_archive_dir`. Jamais par l'environnement.
      `GET /settings/replay-3d` rend le réglage et dit si la scène est compilée dans ce serveur.
- [x] L2.3 (fait le 2026-11-30, `1016e07663` sur `feat/rejeu-3d` ; gate 2 rejoué par le pilote : deux builds, tests Go des paquets touchés, typage, 380 tests vitest des réglages, de l installation et des capacités, garde des imports entre features ; plancher de 1 Go sur le plafond et question de suppression à la désactivation reportée à L4.5 acceptés par le pilote) Route `POST /desktop/game-install/search {store}` : candidats validés de
      `himap.CandidatsInstallation`, par un port et un service `internal/service/gameinstall/`. Elle n'écrit
      rien. `slog.InfoContext(ctx, "game install search", "store", s, "found", n)` ; une erreur de lecture
      du registre est journalisée avant le repli.
- [x] L2.4 (fait le 2026-11-30, `1016e07663` sur `feat/rejeu-3d` ; gate 2 rejoué par le pilote : deux builds, tests Go des paquets touchés, typage, 380 tests vitest des réglages, de l installation et des capacités, garde des imports entre features ; plancher de 1 Go sur le plafond et question de suppression à la désactivation reportée à L4.5 acceptés par le pilote) Web : composant `GameInstallQuestion` (Steam, Xbox, Parcourir avec `FolderPickButton`, Pas
      maintenant), monté à trois endroits (D-5) : assistant d'installation, carte d'accueil tant que l'état
      est `non_demande`, section « Rejeu 3D » de l'onglet Jeux. La section porte l'interrupteur, le dossier
      du jeu, le dossier des fichiers 3D, le plafond, la place occupée, l'espace libre et « Libérer
      l'espace » ; ces trois derniers se branchent en L4.5. Désactiver demande s'il faut supprimer les
      fichiers 3D. Textes dans chaque langue de `config/locales.toml`, clés de requête dans
      `lib/query/keys.ts`, couleurs par tokens.
- [x] L2.5 (fait le 2026-11-30, `1016e07663` sur `feat/rejeu-3d` ; gate 2 rejoué par le pilote : deux builds, tests Go des paquets touchés, typage, 380 tests vitest des réglages, de l installation et des capacités, garde des imports entre features ; plancher de 1 Go sur le plafond et question de suppression à la désactivation reportée à L4.5 acceptés par le pilote) Tests : handler `httptest` (200, 400), service sur un faux arbre, capacité fausse en hébergé ;
      vitest : carte d'accueil masquée après réponse, activation qui ouvre la question, « Pas maintenant »
      qui laisse l'interrupteur éteint.
- **Gate 2 :** `go test ./internal/service/gameinstall/... ./internal/api/handlers/... ./internal/config/... ./internal/archlint/...`,
  `make generate-types`, `make check-types`, `npx vitest run src/features/settings src/features/setup --maxWorkers=2`.
  Lignes `verifs` : installation neuve, application mise à jour, activation depuis Jeux. Entrée au journal.

## 7. Lot 3 — serveur de bureau : source, ouverture, routes, synchronisation

Couches : le port dans `internal/port/` (`Scene3D`), l'adaptateur dans `internal/scene3d/`,
l'orchestration dans `internal/service/replay3d/`, les règles pures dans `internal/analysis/replay3dcache/`,
des handlers minces. Aucun handler n'importe `sync` ni le paquet d'adaptation ; `api/wire` assemble. Tout
branchement se fait sur les capacités, jamais sur le nom du titre. Journal par `slog.*Context`. Un message
montré au joueur vient du catalogue `internal/i18n/messages/*.toml`, dans chaque langue ; le texte d'erreur
de la scène (`Status.Error`, en anglais) se journalise et ne s'affiche jamais tel quel.

- [x] L3.1 (faite le 2026-11-30 : `halo-api` v1.2.0 publiée, PR #4 fusionnée, CI verte, release GitHub, `gorelease` deux ajouts compatibles ; la personnalisation lue est la vue publique `?view=public`, celle que lit la scène, pas `/appearance` ; montée du `require` dans LevelUp avec L3.2) (dépôt de la brique `halo-api`, D-32) Deux lectures brutes, en addition : statistiques
      complètes d'un match et personnalisation d'un joueur, rendues en octets. Tests avec l'enregistreur
      `haloapitest`. Étiquette et release de la brique par la session ; puis montée du `require` dans
      LevelUp. Avant de coder : relire dans le fork ce que `Register` lit de chaque document, pour ne
      demander que ces deux lectures.
- [x] L3.2 (fait le 2026-11-30, `f696ba1070` sur `feat/rejeu-3d` : jeton du joueur de l appel par `tokencache`, joueur posé dans le contexte par l appelant (décision du pilote : plusieurs profils suivis) ; revue adversariale, une ronde, aucun P0, deux constats corrigés (blob public hors du rejeu d authentification, chemins encodés refusés) ; gates rejoués par le pilote dont archlint complet, 340 s) Adaptateur `theater.Source` dans `internal/scene3d/` : quatre lectures par la brique `halo-api`,
      avec le jeton du joueur local du bureau obtenu par le helper canonique de `platform/auth` (ADR 0023,
      0042). Aucun chemin neuf ne sert le jeton d'un joueur à un autre hors de `Pool` (ADR 0038). Tests
      avec une source enregistrée ; revue adversariale sur ce diff.
- [x] L3.3 (fait le 2026-11-30, `08ea759a4f` sur `feat/rejeu-3d` ; gates rejoués par le pilote ; décision du pilote : bibliothèques mises en file à chaque ouverture issue d un réglage, une bibliothèque interrompue à la fermeture est reprise par L3.5) Ouverture et arrêt. `PathResolver.Replay3DDir()` (réglage `dossier`, sinon sous
      `CacheRootDir()`). `api/wire` ouvre la scène au démarrage quand la capacité de déploiement et le
      réglage `actif` sont vrais : `DataDir` de `PathResolver`, `GameRoot` du réglage, `BuildRevision` = la
      version du module de la scène (pour qu'une mise à jour de LevelUp ne vide pas le cache des calques),
      `AllowOrigin` = la règle d'origine de LevelUp. Changement du dossier du jeu ou du dossier 3D :
      fermeture puis réouverture. À l'arrêt : `Close` avec délai, avant la fin propre du serveur (ADR 0045).
      Un échec d'ouverture est journalisé et laisse la 2D intacte.
- [x] L3.4 (fait le 2026-11-30, `08ea759a4f` sur `feat/rejeu-3d` ; gates rejoués par le pilote ; décision du pilote : bibliothèques mises en file à chaque ouverture issue d un réglage, une bibliothèque interrompue à la fermeture est reprise par L3.5) Montage de `Handler` sous `/api/v1/scene3d/`, par `http.StripPrefix`, derrière la session de
      LevelUp. 404 quand la scène n'est pas ouverte, hors bureau, ou pour un titre sans `film.replay_3d`
      (`ErrCapabilityNotSupported`). Tests `httptest` : session absente refusée, route d'état servie, route
      de connexion de la scène en 404.
- [x] L3.5 (fait le 2026-11-30, `fd9ca710d2` sur `feat/rejeu-3d` ; revue adversariale : six constats P2 corrigés (ordre par date d entrée, annulation relue avant la construction et non persistée, carte construite jamais évincée par sa propre construction et toujours utilisable, demande interrompue gardée à la fermeture), aucun P0 ; ordre d un cycle trié par la date du registre ; gates rejoués par le pilote dont archlint et `-tags=integration` ; écrit dans `3d/p3d` avec L3.6, L3.7 et la route du document de D-35 ; gates de l agent verts ; revue adversariale en cours ; décisions du pilote : bibliothèques mises en file à chaque ouverture ; le plafond compte cartes, calques et dépôt de textures partagé, les bibliothèques à part ; non prouvé de bout en bout sur un vrai match archivé, à faire à l écran au lot R) Synchronisation (D-24). Quand la synchronisation enregistre un match, l'étape d'après
      synchronisation (celle qui met en file le rejeu 2D) appelle le port : lecture du premier morceau du
      film, décompressé, dans `PathResolver.FilmArchiveDir()` par le lecteur d'archive existant (à retrouver
      avant de coder ; aucun second décompresseur ; s'il n'en existe pas de réutilisable, le dire au pilote
      avant d'écrire) ; `Register` ; `Prepare` en Standard. Borne, ordre et
      règle « pendant une partie » : décision L0.3. Aucune écriture en base. Un échec est journalisé et
      compté, il n'arrête pas la synchronisation. Revue adversariale sur ce diff.
- [x] L3.6 (voir L3.5) Disque (D-11) : plafond et garde d'espace libre selon L0.3, avec les règles pures de
      `analysis/replay3dcache` (`PlanEviction`, `CheckFreeSpace`). Un refus faute de place est un état rendu
      à la page, pas une erreur 500. Index des matchs enregistrés et de leur dernier état (question 4), écrit
      par le service seul.
- [x] L3.7 (voir L3.5 ; routes de bureau hors du contrat généré, comme la régénération 2D ; types web écrits à la main au lot 4) État et commandes, par port, service et handlers, contrat généré :
      `GET /players/{slug}/matches/{id}/replay/3d/state` (état du match en Standard et en High) ;
      `POST /players/{slug}/matches/{id}/replay/3d/prepare {quality}` (bouton High, ou préparation d'un
      match ancien) ; `GET /desktop/replay-3d/state` (file, place occupée, plafond, espace libre) ;
      `POST /desktop/replay-3d/purge` (« Libérer l'espace »). Types de réponse dans `internal/domain`. Forme exacte : décision L0.3.
- [x] L3.8 (fait le 2026-11-30, `f3ffd86713` et `c13c4225b2` : causes calculées à la génération d un rejeu depuis le décodage déjà fait, fichier `killcauses/<short8>.json.gz`, clé `killCauses` du document servi remplie au bureau seulement, fichiers de référence des colonnes régénérés (seule la clé change) ; un rejeu déjà généré n en a pas : L3.5 appelle un point d entrée de `replaybuild` qui les calcule depuis les faits rangés, sans régénérer l artefact) Causes des morts (D-31) : appel de `KillCauses` là où `replaybuild` décode déjà le film, derrière
      le port ; fichier par match à côté du rejeu ; clé `killCauses` ajoutée au document servi, au bureau.
      Test : document sans le fichier inchangé à l'octet ; avec le fichier, seule la clé s'ajoute.
- [x] L3.9 (fait le 2026-11-30, `08ea759a4f` sur `feat/rejeu-3d` ; gates rejoués par le pilote ; décision du pilote : bibliothèques mises en file à chaque ouverture issue d un réglage, une bibliothèque interrompue à la fermeture est reprise par L3.5) Bibliothèques : passer le réglage à `actif` appelle `PrepareLibraries` par le service. Test avec
      un port simulé.
- **Gate 3** (depuis `apps/go-api`) :
  - `go build ./cmd/server` et `go build -tags=scene3d ./cmd/server` ;
  - `go test -tags=scene3d ./internal/scene3d/... ./internal/service/replay3d/... ./internal/analysis/replay3dcache/... ./internal/api/... ./internal/port/... ./internal/config/... ./internal/archlint/...` ;
  - `go test -tags=integration,scene3d` sur chaque paquet de `internal/sync` et `internal/persist` touché ;
  - `make go-api-lint` ; `make generate-types`, puis `git diff --stat` : le contrat ne gagne que les routes
    de L2 et L3 ;
  - témoin « rien n'a changé ailleurs » : `go test ./internal/replaybuild/... ./internal/replayartifact/...`
    verts sans mise à jour de fichier de référence.
  Entrée au journal.

## 7 bis. Lot 4 — web : la scène dans la page de rejeu

Règles : aucune logique métier dans un composant (hook ou `*_logic.ts`) ; aucun `useQuery` dans un `.tsx`
de `features/` ; clés de requête dans `lib/query/keys.ts` ; aucune couleur en dur ; chaque texte dans chaque
langue de `config/locales.toml` (dictionnaire typé de `features/match-replay/i18n/`). La barre de lecture, le
fil et les fiches restent ceux de LevelUp (D-16).

- [x] L4.1 (fait le 2026-11-30, `ad879f269a` sur `feat/rejeu-3d`, gates rejoués par le pilote : 14 tests vitest de la scène et du transcodeur, deux builds du serveur ; pré-version `scene-896ebd28` publiée sur le fork avec l archive de la scène, intégrité sha512 vérifiée par l agent ; point d entrée, garde et test de fraîcheur écrits ; la scène passe dans `go.mod` au commit `896ebd28` ; copie du transcodeur au build) Dépendance : archive de la scène bâtie, installée par son adresse (D-29), chargée en différé par
      un point d'entrée unique `features/match-replay/scene3d/SceneMount.tsx`. Garde
      `sceneImportBoundary.guard.test.ts` : aucun autre fichier n'importe le paquet. Test de fraîcheur : la
      version du paquet web et celle du module Go désignent le même commit du fork. Aucun poids ajouté au
      chargement de la 2D (vérifié sur la sortie de `vite build` : la scène est dans un morceau à part).
- [~] L4.2 (fait le 2026-11-30 dans `3d/p4`, annexe `annexes_rejeu_3d/ecart_document.md` : six champs lus par la scène absents du document servi (`ammoReads`, `drawnWeapons`, `damage` avec `slot`, `shots`, `gestures`, `reloads`), aucun changement de décodeur requis ; **D-35, décision du pilote du 2026-11-30** : au bureau seulement, la scène reçoit le document complet déjà stocké dans l artefact de rejeu (vérifié sur un artefact du parc au schéma 128 : les six champs y sont) plus `killCauses`, par une route réservée au bureau ; le document public n est pas élargi, aucune régénération du parc ; la route se code avec L4.3) Écart de document (ancienne mesure M-4). Un test de typage affecte le document servi par
      LevelUp au type `ReplayDocumentReady` de la scène. Une liste des champs que la scène lit et que le
      document de LevelUp ne porte pas, ou porte sous un autre nom, va dans
      `annexes_rejeu_3d/ecart_document.md`. Un écart qui demande de changer le décodeur ou le document de
      rejeu revient au user avant tout code.
- [x] L4.3 (fait le 2026-11-30, `8df969c931` sur `feat/rejeu-3d` ; gates rejoués par le pilote : deux builds, tests Go avec et sans l étiquette, 10 799 tests vitest, gardes d imports et de couleurs ; disponibilité lue sur la seule capacité `can_view_replay_3d`, lien `view=3d` valable pour l ouverture seulement ; mini-carte = vue 2D de LevelUp ; non vérifié à l écran) Montage dans les cadres : `mountScene` occupe l'emplacement du canevas 2D (D-8), dans chaque
      cadre de la page. Branchements : `serverBase` rendu par `lib/api/`, `doc`, `frameRef` de l'horloge de
      la page, `followedXuid` du joueur suivi, `cameraMode`, `view`, `locale` par `normalizeLocale`,
      couleurs d'équipe de `action` lues des tokens. `unmount` au retour en 2D et à la sortie de la page.
      Tests vitest du hook de branchement, scène simulée.
- [x] L4.4 (fait le 2026-11-30, `8df969c931` sur `feat/rejeu-3d` ; gates rejoués par le pilote : deux builds, tests Go avec et sans l étiquette, 10 799 tests vitest, gardes d imports et de couleurs ; disponibilité lue sur la seule capacité `can_view_replay_3d`, lien `view=3d` valable pour l ouverture seulement ; mini-carte = vue 2D de LevelUp ; non vérifié à l écran) Commutateur 2D / 3D dans l'emplacement à gauche du bouton « Vue » (D-8). Visible si
      `can_use_game_install`, réglage `actif`, scène compilée et titre avec `film.replay_3d`. Sinon le bloc
      affiche son état vide, jamais un bouton inactif. Choix mémorisé dans `replayPreferences.ts`. Paramètre
      de recherche de la route (fichier sous `routes/`, jamais `routeTree.gen.ts`) qui ouvre directement en 3D.
- [x] L4.5 (fait le 2026-11-30, `8df969c931` sur `feat/rejeu-3d` ; gates rejoués par le pilote : deux builds, tests Go avec et sans l étiquette, 10 799 tests vitest, gardes d imports et de couleurs ; disponibilité lue sur la seule capacité `can_view_replay_3d`, lien `view=3d` valable pour l ouverture seulement ; mini-carte = vue 2D de LevelUp ; non vérifié à l écran) État de préparation et bouton High, selon le prototype validé (L0.3) : lecture de l'état par un
      hook (`refetchInterval`), étape et progression, la 2D reste utilisable pendant l'attente ; bouton High
      qui appelle la route de préparation puis passe `quality: 'high'` à la scène quand l'état est prêt.
      Place occupée, espace libre et « Libérer l'espace » de l'onglet Jeux (L2.4).
- [x] L4.6 (fait le 2026-11-30, `8df969c931` sur `feat/rejeu-3d` ; gates rejoués par le pilote : deux builds, tests Go avec et sans l étiquette, 10 799 tests vitest, gardes d imports et de couleurs ; disponibilité lue sur la seule capacité `can_view_replay_3d`, lien `view=3d` valable pour l ouverture seulement ; mini-carte = vue 2D de LevelUp ; non vérifié à l écran) Export vidéo et capture d'écran (D-17) : en vue 3D, `export/replayCapture.ts` et
      `export/replayRecording.ts` prennent leurs images de `exportSource()` (`beginExport`, `exportFrame`,
      `endExport`) ; l'export attend que la scène n'ait plus de chargement en cours. Témoin : les tests
      d'export 2D existants restent verts sans changement de fichier de référence.
- [x] L4.7 (fait le 2026-11-30, `8df969c931` sur `feat/rejeu-3d` ; gates rejoués par le pilote : deux builds, tests Go avec et sans l étiquette, 10 799 tests vitest, gardes d imports et de couleurs ; disponibilité lue sur la seule capacité `can_view_replay_3d`, lien `view=3d` valable pour l ouverture seulement ; mini-carte = vue 2D de LevelUp ; non vérifié à l écran) Seul / Masquer sur tous les calques pour ce qui appartient au joueur, par les champs que PR.4
      ajoute à `SceneHost` ; ce qui n'appartient à aucun joueur reste affiché. Un joueur présent qui n'a pas
      quitté reste affiché, même figé. Tests du hook.
- [~] L4.8 (lecture faite le 2026-11-30, vérifiée par le pilote : la mini-carte ne montre que le rendu de la scène vue de dessus, aucune image externe possible aujourd hui ; orientation fixe, haut de l écran = même axe que la vue 2D de la scène, sans réglage ; un clic ouvre la vue de dessus ; changement minimal pour accepter une image de l hôte : texture et bornes passées à `renderImage`, déduit ; écart rapporté au user, D-34 ; décision du user le 2026-11-30 : « faire afficher mon plan je préfère avec ma vue 2D comme on l a travaillée » : la mini-carte de la 3D est la vue 2D de LevelUp, réduite dans un coin de la vue 3D, sur la même horloge ; celle du contributeur est masquée par une option de la façade, à ajouter à PR.4) (Haiku, lecture seule, puis user) Mini-carte de la scène : dire, fichier et ligne du fork à
      l'appui, si elle affiche la vue Plan de LevelUp et reste verrouillée au nord (D-7). Écart rapporté au
      user (D-34).
- **Gate 4 :** `make check-types` ; depuis `apps/web` :
  `npx vitest run src/features/match-replay src/features/settings --maxWorkers=2`,
  `node tools/lint-cross-feature-imports.mjs`, `npm run lint:colors` ; témoins du moteur 2D (suites d'appels
  de dessin du contexte enregistreur) identiques. Lignes `verifs` : ouverture en 3D de trois rejeux choisis
  par le user, en lecture ; fluidité ; passage 2D / 3D ; High ; export vidéo et capture ; Seul / Masquer ;
  un réglage de la 2D ne dérègle pas la 3D. Entrée au journal.

## 7 ter. Lot 5 — repère et filtre « rejeu 3D » dans les listes (D-13)

Dessin validé : variante C, couleur ambre (2026-11-17). Sens du repère et source de « carte prise en
charge » : décision L0.3.

- [x] L5.1 (fait le 2026-11-30, `24072c8b75` sur `feat/rejeu-3d`, selon L0.3 : symbole dans la colonne « Rejeu » existante et valeur « Avec rejeu 3D » du filtre existant ; gates rejoués par le pilote : deux builds, tests Go, archlint, 6 228 tests vitest ; onglet Tactique sans repère, colonne trop étroite) Port `port.Replay3DAvailability`, sur le modèle de `port.ReplayAvailability` : lu en mémoire,
      vide hors bureau ou si « Rejeu 3D » est inactif, jamais un accès disque par ligne. Règle unique dans
      `internal/analysis/` (rejeu 2D présent ET condition de L0.3), avec un garde qui interdit de la
      recalculer ailleurs.
- [x] L5.2 (fait le 2026-11-30, `24072c8b75` sur `feat/rejeu-3d`, selon L0.3 : symbole dans la colonne « Rejeu » existante et valeur « Avec rejeu 3D » du filtre existant ; gates rejoués par le pilote : deux builds, tests Go, archlint, 6 228 tests vitest ; onglet Tactique sans repère, colonne trop étroite) Champ `has_replay_3d` (`omitempty`) partout où `has_replay` est servi. Liste à re-vérifier par
      `git grep -n -E 'HasReplay|ReplayAvailable' -- apps/go-api/internal/domain` avant de coder. Filtre :
      `ReplayScope` gagne `with_3d`, en Go et en web (`features/explorer/explorerScope.ts`) ; proposé
      seulement si la 3D est active au bureau, sinon la valeur d'une URL retombe sur `with`.
- [x] L5.3 (fait le 2026-11-30, `24072c8b75` sur `feat/rejeu-3d`, selon L0.3 : symbole dans la colonne « Rejeu » existante et valeur « Avec rejeu 3D » du filtre existant ; gates rejoués par le pilote : deux builds, tests Go, archlint, 6 228 tests vitest ; onglet Tactique sans repère, colonne trop étroite) Repère : `lib/match-nav/MatchReplayLink.tsx` reste le point unique de l'icône et gagne la
      présentation « 3D » dans ses trois tailles, plus le bouton de la page match. Un token sémantique pour
      l'ambre (skill `color-tokens`). Le lien ouvre le rejeu en 3D (paramètre de L4.4). Textes dans chaque
      langue.
- [x] L5.4 (fait le 2026-11-30, `24072c8b75` sur `feat/rejeu-3d`, selon L0.3 : symbole dans la colonne « Rejeu » existante et valeur « Avec rejeu 3D » du filtre existant ; gates rejoués par le pilote : deux builds, tests Go, archlint, 6 228 tests vitest ; onglet Tactique sans repère, colonne trop étroite) Tests : règle (rejeu absent, condition fausse, 3D inactive, hébergé), filtre en Go et en vitest,
      présentations du repère, nettoyage d'URL hors bureau.
- **Gate 5 :** `go test ./internal/analysis/... ./internal/service/... ./internal/api/handlers/... ./internal/archlint/...`,
  `make generate-types`, `make check-types`,
  `npx vitest run src/lib/match-nav src/features/explorer --maxWorkers=2`. Lignes `verifs` : Explorer
  (filtre et colonne), tuiles de l'accueil, page match, Synergies d'escouade. Entrée au journal.

## 7 quater. Lot 6 — entretien : prendre une nouvelle version du fork

- [x] L6.1 (faite le 2026-11-30, `511c1ebfb3` sur `feat/rejeu-3d`, anglais et français, crochet docs-fr-sync vert ; emballage de l archive décrit à la main, le fork n a pas de script) Procédure écrite dans `docs/COMMANDS.md` et sa version de `docs/FR/`, section « Updating the 3D scene » :
      1. sur le fork : test de contrat `go test ./theater -run TestContract -count=1`, tests de
         `web/src/embed`, `npm run build:embed`, version publiée avec l'archive (D-29) ;
      2. dans LevelUp : `go get` de la nouvelle version avec son `replace`, `make tidy`, adresse de
         l'archive web mise à jour ; le test de fraîcheur de L4.1 prouve que les deux côtés viennent du même
         commit ;
      3. quand LevelUp monte le décodeur ou une brique : d'abord le test de contrat du fork contre la
         nouvelle version, dans une copie jetable ; un échec revient au user avant la montée ;
      4. gates : Gate 1, tests de `internal/scene3d` avec l'étiquette, vitest de `features/match-replay`,
         une ligne `verifs` « scène après montée » ;
      5. quand le contributeur fusionne la façade : retirer le `replace` (D-21) ; s'il ne fusionne pas, le
         fork reste la source, crédit gardé.
- [x] L6.2 (jouée le 2026-11-30 avec la montée vers `ff7a9a1f`, la version qui porte PR.4 : paquet `scene-ff7a9a1f`, `go.mod` et `package.json` sur le même commit, test de fraîcheur vert, gates du lot 4 verts) Jouer la procédure une fois, sur la version du fork qui porte PR.4 (c'est la montée qu'attend
      L4.7).
- **Publication du contributeur** (annoncée le 2026-11-29) : l'étape écrite dans le bloc « Amendé le
  2026-11-29 » (« Information du 2026-11-29 ») s'exécute d'abord, sur le fork ; puis L6.1, étapes 1 à 4.
  Si elle tombe pendant un lot, le lot en cours se clôt d'abord.
- **Gate 6 :** la section existe dans les deux langues ; L6.2 laisse les gates de l'étape 4 verts. Entrée au
  journal.

## 7 quinquies. Lot R — revue finale, vérifications, clôture

- [x] R.1 (faite le 2026-11-30, `annexes_rejeu_3d/revue_finale.md` : 0 P0, 6 P1, 8 P2, 5 constats jetés ; aucun défaut sur les jetons ni sur le document servi au site hébergé ; serveur hébergé sans code de la scène ni GPLv3, vérifié par `go list -deps`) Revue finale par un agent **Fable**, en lecture seule, suivant `adversarial-review` et
      `levelup-revue`, sur le diff `release/v8.3.0..feat/rejeu-3d`. Axes : rien d'actif ni de compilé hors
      bureau ; jetons (ADR 0023, 0038) ; synchronisation jamais bloquée par la scène ; suppressions de
      fichiers et garde de disque ; titre sans `film.replay_3d` ; Seul / Masquer et joueur présent ; langues
      et tokens ; licences et crédits. Rendu : `annexes_rejeu_3d/revue_finale.md`, chaque constat avec
      fichier, ligne et scénario d'échec.
- [x] R.2 (fait le 2026-11-30, `f3e5349ed5` à `d31da09349` sur `feat/rejeu-3d` ; six P1 corrigés avec test, gates rejoués par le pilote : deux builds, garde de licence, 9 738 tests vitest ; scène au commit `0430c965` du fork ; P2 au backlog ; C-12 vérifié par le pilote ; décisions du pilote : C-9 corrigé côté fork par une clé de bot dans les listes Seul et Masquer, C-12 et C-13 retirés du document et de l état servis faute de lecteur (règle 18), C-3 la demande reste en file et repart à l arrivée du film, C-4 garde d espace libre avant les bibliothèques, C-11 mentions de tiers complétées ; P2 au backlog) Le pilote vérifie chaque constat sur pièces. P0 et P1 corrigés par Sonnet, avec un test qui
      échoue avant le correctif ; P2 au backlog. Une seule ronde.
- [ ] R.3 Vérifications à l'écran : le user fait toutes les lignes `verifs` du plan, groupées. Un défaut
      devient un item daté de ce lot ou une découverte.
- [ ] R.4 Clôture : `NOTICE` et crédits (contributeur, Ekur, clause 7(b)) ; note de version ; report des
      items `[!]` dans `.ai/REGISTRE_REPORTS.md` ; entrée au journal ; étiquette numérotée du fork avant
      `main` (D-21, D-29) ; `disk-hygiene` des caches du plan.
- **Gate R :** chaque constat de R.1 corrigé ou écarté avec motif ; L1.6 close ; suite vitest complète une
  fois (`npx vitest run`) ; `cd apps/go-api && go test -tags=integration ./...` ; les tests étiquetés
  `go test -tags=scene3d ./internal/scene3d/... ./internal/service/replay3d/...` (`gate-push` ne les joue pas) ; fusion dans la release
  (D-28), CI lue après la poussée ; `make gate-push` une fois, avant `main`. La fusion dans `main` est le
  geste du user.

## 7 sexies. Amendé le 2026-11-30 au soir — onglet « Travaux » et dossier 3D commun

Décisions du user (messages du 2026-11-30, après ses premiers essais de l'installeur) :

- **D-37** Une page de suivi et de gestion des travaux de fond dans l'administration, onglet « Tâches » (en : « Tasks »,
  route `/admin/tasks` ; nom choisi par le user le 2026-11-30 au soir, à la place de « Travaux », provisoire). Une section par type de
  travail, même forme pour toutes (en cours, en file, échecs récents, derniers terminés ; annuler, retirer, passer
  devant, réessayer). Section Rejeu 3D maintenant ; section des clips des temps forts avec le lot C du plan des
  temps forts. Idées tirées de la page « Jobs » de l'administration de csstat, sans code repris.
- **D-38** Un seul travail sur la carte graphique à la fois par défaut, réglable par l'utilisateur ; chaque
  travail garde ses horodatages (entrée, début, fin) et sa durée, affichés dans « Travaux », pour aider à choisir.
  Le réglage du nombre de travaux simultanés arrive avec le second type de travail sur la carte graphique (clips,
  lot C des temps forts) : avant lui, il n'a rien à régler.
- **D-39** Un seul dossier des fichiers 3D, commun au serveur de développement et à l'application de bureau,
  maintenant (« dossier 3D commun on fait maintenant »), sur le modèle de l'archive commune des films
  (`D:\LevelUp\films`). Préalable : les quatre risques de la découverte du 2026-11-30 (écrivains concurrents de
  l'index et de la file, éviction aveugle à l'autre serveur, construction simultanée d'une même carte,
  compatibilité entre versions de l'outil).

Pistes : T (Travaux) et P (dossier commun) partent ensemble ; P.0 est en lecture seule. T.1 et les items
d'écriture de P touchent tous deux le registre de `service/replay3d` : les items P qui l'écrivent attendent la
fusion de T dans `feat/rejeu-3d`.

- [x] T.1 (fait le 2026-11-30, `28e81338b2` ; routes `/desktop/replay-3d/jobs/{promote,cancel,retry,clear-failures}`, hors document OpenAPI comme les autres routes de bureau ; quatrième commande `cancel` faute de joueur dans une page d administration) (Sonnet, worktree dédié depuis `feat/rejeu-3d`) Serveur : l'état d'ensemble de la préparation détaille
      la file. En cours : match (carte, mode, date du match), qualité, étape, pourcentage, début. En file, dans
      l'ordre : position, demande du joueur ou automatique, attente du film et heure de la prochaine tentative.
      Échecs récents : cause en clair, date. Derniers prêts : date et durée. L'index range début, fin et durée de
      chaque préparation (D-38). Trois commandes neuves : passer devant (une demande), tout réessayer (les échecs
      réessayables), effacer la liste des échecs. Tests de service à ports simulés et `httptest`.
- [x] T.2 (fait le 2026-11-30, `bcec2de915`, onglet « Tâches », route `/admin/tasks`) (même agent, après T.1) Web : onglet « Travaux » de l'administration, section Rejeu 3D (D-37),
      présente seulement sous la capacité `can_use_game_install` ; rafraîchissement toutes les 3 s tant que la
      file travaille ; chaque match ouvre son rejeu en 3D (`?view=3d`) ; liens vers l'onglet depuis le bandeau
      « position N » du rejeu et depuis Réglages, onglet Jeux. Textes fr et en, tokens de couleur, tableau par
      les composants de l'administration.
- [x] T.3 Revue adversariale (Sonnet, une ronde) du diff T, puis fusion dans `feat/rejeu-3d`. Fait le 2026-11-30 : 1 P1 (libellé de mode brut) et 6 P2 (actif sans carte en préparation automatique, place additionnant bibliothèques et cartes, compteurs tronqués, annulation tardive qui écrase un état prêt, jeton du dernier joueur au lieu de celui de l échec, attente du film périmée) tous corrigés avec test dans `e764fe8e44` et `8dbefce5ad` ; fusion `--no-ff` dans `feat/rejeu-3d` (ERREUR du pilote : ces deux commits étaient sur une tête détachée du worktree, la première fusion `fbb7187262` ne les portait pas ; vu par la revue finale, rattachés et fusionnés le 2026-12-01 dans `715d086494`, trois tests adaptés au dossier d état, gates Go et 7 604 tests vitest ciblés rejoués) ; builds avec et sans étiquette, tests Go ciblés, tsc et 7 546 tests vitest ciblés rejoués par le pilote sur la branche fusionnée.
- [ ] P.0 (Fable, lecture seule) Étape 0 du dossier commun. Inventaire de ce que contient le dossier des fichiers
      3D et de qui l'écrit (scène du fork : cartes, matchs, bibliothèques, outils ; LevelUp : index et file) ;
      atomicité d'une construction et verrou entre processus ; clé d'une carte et version de l'outil de
      construction ; éviction quand deux serveurs partagent le plafond ; séparation des fichiers propres à
      chaque serveur ; dossiers de données des deux serveurs (bureau et développement) ; déplacement du dossier
      sur le modèle de `levelup film archive-move`. Rendu : `annexes_rejeu_3d/dossier_commun.md`, avec les items
      P.1 et suivants proposés (dépôt touché, modèle, tests), relus par le pilote avant d'être inscrits ici.
      Fait le 2026-11-30 (Fable) ; affirmations clés revérifiées par le pilote (capacité réservée au bureau,
      `.air.toml` sans étiquette `scene3d`, file du fork sérialisée dans le processus seulement, temporaires à nom
      fixe, format de carte comparé par égalité). Trois décisions du user attendues (serveur de dev qui fait de la
      3D, deux versions du fork, plafond) : elles conditionnent P.2, P.4, P.5 et P.7, pas P.1 ni P.3.
      Décision 1 tranchée par le user le 2026-11-30 : la version web (`make dev`) ne sert pas la 3D ; le
      dossier commun se partage entre l'application installée et `make desktop-dev`. Décisions 2 et 3 tranchées
      par le user le 2026-11-30 (« ok avec tes recos ») : le serveur au format le plus ancien se replie sur son
      dossier privé ; un plafond par serveur (même valeur conseillée des deux côtés), aucun réglage partagé.
- [x] P.1 (fait le 2026-11-30 : `2e580f93` et `d242116b` sur `feat/build-gate` du fork, avancée rapide de `integration/levelup` poussée, paquet de la scène publié en pré-version `scene-d242116b` ; revue adversariale Sonnet : 3 constats P2, deux corrigés dans `d242116b` avec test qui échouait avant (réalignement des bibliothèques sous clé et temporaires uniques, `RemoveMatch` gardé par `recode:<match>`), le troisième en découverte ; tests ciblés, `go build`, `go vet` et test de contrat rejoués par le pilote) (fork, Sonnet, revue adversariale : concurrence) `theater.Config.BuildGate` pris autour de chaque
      construction (cartes, calques, bibliothèques, export des peintures, mise à l'écart d'une bibliothèque
      périmée), recontrôle « déjà prêt » une fois obtenu ; retraits sans attente, `ErrBuilding` ; export de
      `BuildFormat` et `VariantRevision`. Aucune politique dans le fork. Branche du fork, puis PR proposée à
      Jordan après sa publication (D-22 ; confirmé par le user le 2026-11-30 : « Ok on attend »).
- [x] P.2 (fait le 2026-11-30 avec P.5, `b565304837`, un commit pour les deux (mêmes fichiers) ; dossier d état `<Data>/replay3d-state/` par `PathResolver.Replay3DStateDir()`, adoption de l ancienne file seulement sans autre hôte présent ; tests de service, build étiqueté et tests ciblés rejoués par le pilote ; avance rapide de `feat/rejeu-3d`) (LevelUp, après la fusion de T) File et index dans un dossier d'état propre à chaque serveur, migration
      à l'ouverture.
- [x] P.3 (fait le 2026-11-30 : `3cba4c5c54` montée du fork à `d242116b`, `daf5ec60f8` verrous sous `<dossier 3D>/.verrous/` (un fichier par clé, présence par hôte) ; gates de l agent verts dont archlint ; tests ciblés, build étiqueté et `go list -deps` rejoués par le pilote ; avancée rapide de `feat/rejeu-3d` ; découverte : fichiers de verrou jamais purgés, à traiter avec P.4) (LevelUp, après P.1) Verrou de construction et verrou de présence par `platform/filelock`, branchés
      dans `scene3d` ; montée du fork.
- [x] P.4 (fait le 2026-11-30, `5a28ea8a2b` : `<dossier 3D>/levelup-opened/` daté par les deux serveurs, `ProtectedWindow` de 15 min, refus de la scène comptés et carte suivante, purge des `.verrous/build-*.lock` orphelins (garantie sous Windows seulement, documentée) ; tests étiquetés et build rejoués par le pilote ; avance rapide de `feat/rejeu-3d` ; à décrire dans P.7 ; fichiers d ouverture d une carte retirée par l autre serveur non rattrapés, 0 octet) (LevelUp, après P.2 et P.3) Dernière ouverture commune par carte, aucune carte ouverte depuis moins de
      15 minutes retirée, retraits sous verrou ; plafond selon la décision du user.
- [x] P.5 (fait avec P.2, `b565304837` : tampon `<dossier 3D>/levelup-format.json`, jamais descendu, repli sur le dossier par défaut et message `replay3d.format_fallback` dans l onglet Jeux) (LevelUp, après P.1) Garde de version par tampon de format à la racine ; conduite selon la décision du
      user ; message dans l'onglet Jeux.
- [x] P.6 (fait le 2026-11-30 et le 2026-12-01, `6b976db72a` et `478557b872`, paquet `internal/replay3dmove`, garde-rail `archlint/no_auto_replay3d_move_test.go`, doc `COMMANDS` EN et FR ; décision du pilote : `--adopt` ne contrôle la présence que sur l origine ; anciens fichiers de file et d index non copiés, signalés, jamais supprimés ; tests étiquetés et builds rejoués par le pilote sur la branche fusionnée, fusion `--no-ff` `6dfe83f5e0`) (LevelUp, après P.2 et P.3) Commande `levelup replay3d move` (scène fermée, copie vérifiée, réglage
      posé à la fin, `--adopt`, reprise).
- [x] P.7 (clos le 2026-12-01) ADR 0051 amendé et `COMMANDS` fr et en complétés `3f0715559d` ; archlint vert sur la branche fusionnée ; revue finale Fable `annexes_rejeu_3d/revue_dossier_commun.md` : 2 P1 (corrections de revue hors branche, garde de format non relue en cours de route) et 5 P2 ; le premier P1 réglé par le pilote, le second et les P2 3, 4 et 7 corrigés avec test (`51f3f8e988` à `8917599453`, tête du worktree vérifiée égale à la branche, gates ciblés rejoués par le pilote, avance rapide de `feat/rejeu-3d`), P2 5 et 6 au backlog. Gestes faits le 2026-12-01 avec l accord du user (message « Oui ok » puis « est ce que t es en capacité de le faire ? ») : sauvegarde des données du bureau (`titles`, `auth`, `global`, réglages) sous `D:\LevelUp\sauvegardes\avant_test3_2026-12-01`, comptes et tailles vérifiés ; installeur de test n°3 posé en silencieux, binaire installé vérifié (dossier d état et fork `d242116b`) ; `replay3d move --to D:\LevelUp\replay3d` (données du bureau) : 65 953 fichiers, 2,1 Gio, 8 min 46, cible = origine au fichier et à l octet près ; file et index du bureau rangés à la main dans `replay3d-state/` (voir Découvertes), origine retirée ; `--adopt` pour les données de `make desktop-dev`, fichier de réglages réduit à la seule section `replay_3d` (voir Découvertes). Reste la vérification à l écran (ligne rejeu3d-12).

## 7 septies. Amendé le 2026-12-01 au soir — contrat scène ↔ LevelUp (fin des raccords écrits à la main)

Décision du user (2026-12-01, « Oui au deux » : changement de fond à la place des rustines, et le proposer à Jordan).
Constat : deux pannes de suite sur l'installeur de test (n°3 : `fullRate` brut, plantage `aimAt` ; n°4 :
`inks.body.overshield` absent, blocage « Loading models and armor » à 47 %, exception lue dans la console de la
fenêtre par le port de débogage WebView2). Cause commune : LevelUp tient une COPIE de la frontière de la scène
(`sceneDocumentOf`, `sceneBoundary.ts`, `sceneFullRate.ts`) et une description du paquet ÉCRITE À LA MAIN
(`scene3d/sceneModule.d.ts`) que le compilateur croit ; aucun test n'ouvre un rejeu en 3D.

- **D-40 — la scène prépare son document.** L'hôte passe le document BRUT servi par `.../replay/3d/document` ; la
  scène le passe par SA frontière (une seule lectrice, celle qui suit le décodeur). La copie de LevelUp est supprimée.
- **D-41 — le paquet publie ses types.** Le paquet de la scène livre une déclaration générée et autonome
  (`types` du `package.json`) ; `sceneModule.d.ts` est supprimé ; un écart devient une erreur de compilation.
- **D-42 — un essai qui ouvre un rejeu en 3D.** Un script lance l'application (port de débogage WebView2), ouvre un
  match en 3D, exige `data-it3d-scene-load = ready` sans exception ni `console.error` de la scène, et ferme
  proprement. Joué par le pilote avant de remettre un installeur au user.

Items :
- [x] C.1 (fait le 2026-12-01, `21d47035` `eceac67e` `45ca8828` sur `feat/scene-contrat-hote` du fork ; tgz local `0.0.0-integration.45ca8828` vérifié : `scene3d.d.ts` autonome, `types` posé, `host.document` brut ; 3 échecs de tests du fork préexistants sur `integration/levelup` : son x2, export x1) (fork, branche depuis `feat/scene-fr`) : D-40 et D-41 dans la scène ; tests du fork ; paquet construit en
      local (tgz). Sonnet.
- [x] C.2 (fait le 2026-12-01, `57ed99b383` : déclaration à la main et copie de la frontière supprimées, 8 écarts révélés par le compilateur corrigés, garde `sceneContract.guard` ; `28e884349b` : lectures de la scène exemptées du limiteur de débit (429 en rafale constatés par l essai) ; `38d95fa762` : montée au fork `45ca8828` ; revue adversariale : 0 défaut recevable, 1 P2 de test au backlog ; fusionné dans `feat/rejeu-3d` `70c82c7f90`) (LevelUp, après C.1) : dépendance sur le tgz local pour l'essai, suppression de la copie et de la
      déclaration à la main, corrections que le compilateur exige. Sonnet.
- [x] C.3 (fait le 2026-12-01, `e9ad094aed` + `763f726edd` sur `feat/essai-3d-fenetre` ; joué par le pilote sur l installeur n°4 : ÉCHEC attendu détecté, exception `overshield` et blocage `loading:assets`, arrêt propre vérifié) (LevelUp) : script d essai D-42 sous `apps/desktop/scripts/`, documenté dans `docs/COMMANDS.md` (en et fr).
      Sonnet.
- [x] C.4 (fait le 2026-12-02 : essai D-42 réussi sur l installation patchée puis sur l installeur n°5 installé, captures regardées par le pilote ; paquet publié `scene-45ca8828` sur `JGtm/installation-08`, branche `integration/levelup` poussée ; installeur n°5 dans Téléchargements, `5E99B535AA60BE91…`) (pilote) : essai D-42 sur l'application installée avec le paquet C.1, puis publication du paquet sur le fork
      (comme `scene-d242116b`), montée dans LevelUp, installeur n°5. Revue adversariale du diff C.1-C.3 avant.
- [x] C.5 (ouverte en brouillon le 2026-12-02 sur go du user : `llampwall/installation-08#10`, tête `fa4d5b77` de `integration/levelup`, empilée sur #2 à #9 ; build, tests `theater`, `internal/server`, `mapexport`, vitest `src/embed` et `src/lib` (93) verts, `tsc` de l embarqué propre ; diff relu sans donnée personnelle) : proposer D-40 et D-41 à Jordan avec la PR du point d'accroche.

## 8. Découvertes

(rien n'y est traité dans ce plan)

- (2026-11-29, PR.1) Les messages d'erreur et de journal du décodeur publié sont en français ; la copie du
  contributeur en avait traduit 164 en anglais. Un projet public lu par d'autres gagnerait des messages en
  anglais (décision de la brique, hors de ce plan).
- (2026-11-29, PR.1) `npm ci` échoue chez le contributeur sous Node 24 (verrou sans `@emnapi`) ; installation
  faite sans toucher au verrou.
- (2026-11-29, PR.2ter) Les tests de recensement des images et des noms localisés de Bandit vivaient dans sa
  copie de la brique des cartes ; ils sont retirés de son dépôt. Vérifier qu un test équivalent couvre ces
  lecteurs dans la brique (décision de la brique, hors de ce plan).
- (2026-11-30, L1.6) L option `-rogne-publie` de `mapfond-build` a été retirée (`26fd304fe4`) : une recuisson future perd le rognage à la silhouette décidé par le user, sauf à rejouer l ancien binaire (fait ici depuis `248884e996`). À rétablir dans l outil avant la prochaine recuisson (backlog).
- (2026-11-30, D-36) La brique de lecture des fichiers dit encore dans `ooz/NOTICE.md` que LevelUp ne doit jamais lier ce paquet ; à mettre à jour dans son dépôt dédié (texte seul, sans nouvelle version de code). Un serveur hébergé compilé par erreur avec `-tags=scene3d` lierait du GPLv3 : seul le script de build hébergé le garde (sans étiquette).
- (2026-11-30, L2.2) Le dossier par défaut des fichiers 3D est sous le dossier du cache (`<Data>/cache/replay3d`) : vérifier en L3.6 qu aucun nettoyage du cache ne l efface. Le plafond par défaut existe en deux constantes gardées égales par un test : à fusionner en L3.6.
- (2026-11-30, PR.3ter) Un build tué laisse ses fichiers temporaires (`glb-tampon-*.tmp`, jusqu à 1,7 Go en haute définition, comme les `.src` et `.tmp` déjà existants) ; à nettoyer à l ouverture de la scène (côté fork) ou par la purge de LevelUp (L3.6).
- (2026-11-29, PR.2ter) Les commentaires de son export déplacé restent en français (environ 18 000 lignes),
  alors que son `CLAUDE.md` exige l anglais. Non traduits.
- (2026-11-29, réécriture) La façade n'a ni mesure de la place occupée ni suppression des fichiers d'un
  match ou d'une carte, ni pause de la file. D-11 en a besoin : question 3 de la section 1 ter.
- (2026-11-29, réécriture) La façade n'expose pas les réglages de rendu de D-3 : D-33.
- (2026-11-29, réécriture) Les règles du plan maître du 2026-11-17 qui citent les anciens items (C.5, C.8,
  D.3, E.5, A.4) et les worktrees sous `C:/t` sont périmées ; le plan maître n'est pas corrigé ici.
- (2026-11-30, écran du user) Archive des films désactivée sur le bureau : films retirés après la 2D, la 3D ne
  trouve jamais le premier morceau. Réglé hors code par l'archive commune `D:\LevelUp\films` (archivage actif).
- (2026-11-30, écran du user) Aucune vue de la file 3D : proposition d'un onglet « Travaux » de l'administration
  (3D, puis clips des temps forts), en attente de l'accord du user.
- (2026-11-30, session voisine, demande du user relayée) Dossier des fichiers 3D commun au serveur de dev et au
  bureau. Non permis en l'état : index et file écrits dans le dossier des cartes par chaque serveur, éviction
  sans voir l'autre serveur, verrou de construction dans le fork, clé d'une carte et version de l'outil non
  vérifiées. Décision du user attendue avant tout item.
- (2026-11-30, revue de P.1) Fork : bibliothèque de peintures périmée non mise à l'écart quand sa clé est tenue
  par l'autre processus (`internal/server/serve_startup.go:198-212`) ; la reconstruction suivante rattrape. P2,
  au backlog à la clôture. Deux autres constats de la même revue corrigés dans P.1 (réalignement des
  bibliothèques hors clé, `RemoveMatch` sans la clé `recode:<match>`).
- (2026-11-30, P.2) Anciens `levelup-queue.json` et `levelup-index.json` laissés à la racine du dossier 3D quand un
  second serveur ouvre pendant que le premier tient le dossier : jamais purgés. À traiter par P.6 (déplacement) ou au
  backlog. Tampon de format sans numéro de schéma propre : noté.
- (2026-12-01, geste P.7) `replay3d move --to` laisse la file et l index à l origine sans les ranger dans le dossier
  d état quand celui-ci est vide (cas d un serveur qui n a jamais démarré avec le dossier d état) : la file du
  bureau (deux demandes) aurait été perdue. Rangée à la main. Correctif au backlog : le déplacement adopte file et
  index dans le dossier d état vide, comme le démarrage.
- (2026-12-01, geste P.7) Une commande en ligne (`replay3d move`, `film archive-move`) qui enregistre un réglage dans
  un dossier de données sans `app_settings.json` écrit TOUTES les clés, dont `lang` : la langue n est plus celle du
  système. Fichier réduit à la main côté développement. Backlog : n écrire que la clé changée quand le fichier
  n existe pas.
- (2026-12-01, écran du user, installeur n°3) « The 3D map could not be loaded » : `sceneDocumentOf` passait `tracks[].fullRate`
  (colonnes différentielles) brut à la scène, qui l attend relu par sa frontière ; vie sans visée = plantage, autres vies
  = positions fausses. Trois écarts du même ordre (hauteur et accroche des projectiles, détonation d un lancer).
  Corrigé `e8ea7e9d49` (`fix/rejeu-3d-plein-debit`, avance rapide de `feat/rejeu-3d`), tests scene3d rejoués par le
  pilote (85 verts).
- (2026-12-01, essai D-42 sur la scène 45ca8828) À reprendre au backlog : (1) le contrôle de zoom de la 2D (« 1x », flèches) reste posé sur la vue 3D en bas à droite et recouvre le compteur de munitions ; (2) polices et couleurs du HUD de la scène absentes (`static/weapons-assets/halo_infinite/hud/*`, 404) ; (3) P2 de la revue : aucun test ne garantit qu un coup de rafale n a pas d `index` (`shotFx.test.ts`) ; (4) trois tests du fork en échec avant le lot (son x2, export x1).
- (2026-12-02, écran du user, installeur n°5) Armures et armes grises : le résumé `match.json` d un match enregistré par l hôte n avait ni joueurs ni durée (`Register` du fork), donc `/spartans` vide. Corrigé dans le fork `fa4d5b77` (roster tiré de `stats.json` par la même règle que l import autonome, anciens résumés complétés à la lecture sans réécriture), publié `scene-fa4d5b77`, monté dans LevelUp `effec39c3d`. L essai D-42 contrôle désormais le roster (`1d5e7ad9ad`). Backlog : identifiant de bot tronqué `bid(7.0` (`fetch_facts.go` du fork) ; durée = `MatchInfo.Duration` de l API, pas celle du film.

## 9. Reprise de session

1. Lire le statut en tête, puis les blocs « Amendé le … » du plus récent au plus ancien, puis la section
   1 ter (décisions proposées : validées ou non ?).
2. Table de la section 1 bis : pour chaque piste, première case vide des sections 4 à 7 quinquies dont la colonne
   « Attend » est close.
3. `git log --oneline -10` sur `feat/rejeu-3d` ; `git worktree list` ; agents encore en cours.
4. Côté fork : `git log --oneline -5` de `integration/levelup`, état de PR.4.
5. `.ai/thought_log.md`, dernières entrées « rejeu 3D ».
