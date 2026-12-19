# PLAN — Backlog du 6 décembre (2026-12-06)

Statut : **écrit le 2026-12-06 à la demande du user (« un plan pour les items du backlog que je veux traiter [...] pensé
pour une implem pilotée et vérifiée à la toute fin par toi sur preuve »), périmètre validé item par item dans la même
conversation, « ok go pour le plan » le même jour. Relu contre la grille `plan-review` et son complément `levelup-plan`.
GO DONNÉ par le user le 2026-12-06 (« go pour le plan, commit oui, tags tu les poses »), coût annoncé compris (section 2).**

Contrat d'exécution : skill `plan-execution`, complément `levelup-plan`. Statuts : `[x]` fait, `[~]` couvert ailleurs
(référence), `[!]` non traité (motif écrit et prouvé). Aucune case vide à la clôture. Ordre strict dans une piste ; un
item est clos quand son gate est passé et son résultat écrit sous sa ligne. Zéro correctif hors périmètre : section 13.

Modèles, entre parenthèses après chaque item : **H** Haiku (mécanique), **S** Sonnet (défaut), **O** Opus (motif écrit),
**F** Fable (étape 0, revue finale), **P** le pilote lui-même (mesure au navigateur, relecture sur pièces).

## 0. Objectif et critère de succès

Vider le backlog de tout ce que LevelUp et ses briques peuvent traiter aujourd'hui : sections 1 et 3, les blocs de
découvertes, les constats de l'audit du 6 décembre, et les chantiers de la section 4 que rien ne bloque (MVP et LVP dans
le temps, oublis des temps forts, synchronisation et lectures, rejeux 2D partagés, fonds de carte).

Critère : chaque entrée du périmètre sort du backlog, corrigée, ou porte un motif écrit et prouvé ; décodeur v1.8.0 et
brique des cartes v1.6.0 publiés et montés ; parc des rejeux régénéré une fois ; CI de `release/v8.3.0` verte ; chaque
changement visible a sa ligne dans l'artefact des vérifications ; la vérification finale du pilote (section 10) porte
une preuve par item.

## 1. Décisions

Toutes datées du 2026-12-06, messages du user dans la conversation du plan.

- **D-1 — périmètre.** « à part le truc du CLI duckdb et de la précision je ne vois pas pourquoi nous ne les traiterions
  pas » ; « La section 3 on peut le faire aussi ça me dérange pas de regenerer les rejeux » ; « Pour le décodeur on peut
  faire dans le même ensemble de chantiers » ; « Fonds de cartes on les fait ici ».
- **D-2 — hors plan.** CLI `duckdb` du poste (installation par le user) ; chantier « précision » (le user a ses idées à
  donner) ; carte connue pendant le match (« oui on laisse dehors » : il faut d'abord une présence enregistrée pendant
  une partie) ; bloqués faute de donnée (fins de partie multi-équipes, Élimination, Infection) ; voix anglaises des
  répliques (fichiers attendus du contributeur) ; connexion Microsoft du bureau (seulement un essai du user) ; clips
  vidéo sur le site hébergé ; section « Coach proactif × Prestige » ; idées parquées du 29 novembre ; plans de la racine
  dont le statut dit encore « en cours » (bloc « En cours » du backlog).
- **D-3 — onglet Tâches (constat WEB-2).** Les deux libellés sans affichage sont retirés (« Ok pour tes recos pour 38
  et 12 »). Motif : le serveur ne sert ni étape ni motif « non reprenable » (vérifié le 2026-12-06).
- **D-4 — goutte d'apparition.** Ordre des sources : axe « avant » du point d'apparition de la variante de carte, puis
  premier cap lu dans les 2 s qui suivent l'apparition, puis anneau seul. Crédit à Den si l'axe du point est repris de sa
  lecture (`m_forward`, libfilmshell, MIT).
- **D-5 — découpe des fichiers hors seuil.** « ok pour faire l'item 50 » : tableau de l'Explorateur, fichier des routes,
  liste des interfaces de services, deux fonctions. Aucun changement visible : témoins avant/après obligatoires.
- **D-6 — MVP et LVP dans le temps : dans ce plan.** Maquette validée le 2026-12-01
  (`.ai/annexes_retours_1201/maquette_mvp_dans_le_temps.html`, version 5). Les tranches appliquent le calcul du serveur
  à neuf colonnes (`analysis.ComputeMVPLVP`), pas les quatre colonnes de la maquette, pour que la dernière tranche
  concorde avec le badge de fin de match. Match sans film : aucun rôle dans le temps, bloc en pointillé.
- **D-7 — une seule version du décodeur, v1.8.0**, pour toutes les entrées du décodeur de ce plan ; une montée dans
  LevelUp, une régénération du parc (accord du user, D-1). Gates de la brique : empreintes `replay-equiv` refigées, perte
  du gate du corpus = bloquant, notes de version qui disent chaque changement de sortie, release GitHub au tag.
- **D-8 — démo.** Les clips y sont cachés (« pour la démo je suis ok avec ta reco ») ; l'en-tête de sécurité de la démo
  reste tel quel.
- **D-9 — trois idées reprises de csstat.** File de rendu groupée par match (« on fait ») ; miniature animée des clips par
  le système des captures (« on a déjà un système similaire avec les gifs des médias de captures, on pourrait faire
  pareil ») ; début du clip plus tôt pour un clutch ou un objectif (« on fait »).
- **D-10 — backlog tenu au fil de l'eau.** « Tu oublieras pas de nettoyer/vider/référencer le fichier backlog au fur et à
  mesure » : chaque piste se clôt par un item qui retire ses entrées, ajoute sa ligne à « Récemment complété » avec la
  référence de ce plan, et range les reports dans `.ai/REGISTRE_REPORTS.md`.
- **D-11 — orchestration.** Sonnet par défaut, Haiku dès que l'item est mécanique, Opus avec motif écrit, quatre agents
  en parallèle au plus (relecteurs compris), vérification finale par le pilote, sur preuve.
- **D-12 — décisions déjà écrites dans le backlog, reprises telles quelles.** Fenêtre fermée (la croix détruit la
  fenêtre ; synchronisation, jetons, notifications et tâches demandées continuent ; un clip en cours se termine d'abord,
  notification à la fin ; « Quitter » arrête tout). Menu de l'icône (ligne d'état, travail en cours, pastille d'alerte
  seulement quand une action est attendue ; aucune entrée pour suspendre la synchronisation). Ami au jeu planté (le match
  reste dans la session, il n'entre dans aucune statistique de cet ami ; rien ne change aux sessions normales). Écarter
  un moment (décision du 2026-11-30, plan des temps forts : supprimer un clip écarte son temps fort, chaque rejet compte
  comme un vote).
- **D-13 — recommandations du pilote, confirmées par le go sur ce plan.**
  - Bots antagonistes : la page du match s'aligne sur le rejeu (règle du user : les bots comptent partout).
  - Fichiers 3D : le plafond compte le dépôt de textures et l'onglet Jeux affiche cette place ; « Libérer l'espace »
    demande confirmation et dit quand la place n'est pas rendue.
  - Rejeux 2D partagés : réglage `replay_artifacts_dir`, rangement `<dossier>/<titre>/<empreinte des couches>/`,
    nettoyage par une commande du user (`levelup replay prune`, simulation par défaut), jamais automatique ; la règle 19
    de `CLAUDE.md` (une régénération par version) reste, relue dans le même commit.
  - Seuil d'alerte du disque : espace libre en Go ET pourcentage, pas le pourcentage seul.
  - Titre d'un défi : traduit s'il est composé par le serveur, laissé tel quel si le joueur l'a saisi.
- **D-14 — branches.** Base `release/v8.3.0`. Intégration `feat/backlog-2026-12-06` ; une sous-branche et un worktree par
  piste, à côté du dépôt (`LevelUp-wt-bl06-<piste>`), sans jonction vers `data/`. Briques : branche `feat/v1.8.0` du dépôt
  du décodeur et `feat/v1.6.0` du dépôt des cartes, un worktree par sous-piste. Fusion d'une piste dans l'intégration dès
  son gate, branche d'agent supprimée à l'intégration. Fusion de l'intégration dans la release : une fois, à la clôture.
  `main` : geste du user.
- **D-15 — gestes du user, groupés en fin de plan.** Validation des deux maquettes (C.2, C.3) ; régénération du parc (un film à la
  fois, sauvegarde d'abord, jamais en
  lot) ; recuisson des fonds, carte par carte ; vérifications à l'écran (en dernier, groupées, artefact des
  vérifications) ; gestes de production (`.ai/gestes_prod_8_3_0.md`) ; `make gate-push` puis `main`.
- **D-17 — MVP et LVP, joueur qui quitte le match** (user, 2026-12-06 : « ok avec ta reco pour le joueur qui quitte le
  match »). Il reste classé avec ses statistiques figées à son départ, pour que la dernière tranche ne contredise pas
  le badge de fin de match.
- **D-18 — MVP et LVP, dégâts infligés, dégâts subis et précision en cours de match** (user, 2026-12-06 : « ok avec ta
  reco pour les dégâts et la précision. Mais laisse la porte ouverte au cas où on parvienne à affiner ces stats plus
  tard »). Ces trois statistiques sont estimées depuis le film et recalées sur le total final. Porte ouverte : leur
  source passe par un seul point du calcul (M.1a), remplaçable par des compteurs exacts sans toucher aux surfaces ; la
  table des rôles porte une révision du calcul, et le rattrapage (M.1c) rejoue les matchs quand elle change. Aucun
  compteur neuf n'est demandé au décodeur dans ce plan (il relève du chantier « précision »).
- **D-16 — tags des dépôts de briques : posés par le pilote** (user, 2026-12-06 : « tags tu les poses »), une fois les
  gates de la brique passés, avec la release GitHub. `main` de LevelUp reste au user.

## 2. Orchestration et coût

- **Pilote** : cette session. Elle ne code pas ; elle écrit chaque brief, relit chaque compte rendu sur pièces (fichier
  rouvert, commande rejouée), vérifie que la tête du worktree est bien la branche avant de fusionner, lance les gardes
  globaux avant chaque fusion de piste, la suite web complète une fois avant toute poussée, et lit la CI après chaque
  poussée.
- **Quatre agents au plus à la fois**, tous dépôts confondus. Un agent qui écrit a son worktree. Aucun agent ne pousse,
  ne lance de navigateur, ne lance un serveur sur les données réelles (copie, chemins des réglages neutralisés d'abord).
- **Chemin critique** : étape 0, puis le décodeur (F), dont dépendent la montée, la régénération du parc et les lecteurs
  web de la cause de fin de vie ; en second, la découpe des fichiers partagés (E0), qui passe avant toute piste qui
  ajoute une route ou une colonne à l'Explorateur.
- **Vagues** (ordre d'ouverture ; une place libérée est reprise par la piste suivante) :

  | Vague | Pistes ouvertes | Dépend de |
  |---|---|---|
  | 0 | Étape 0 (pilote) | rien |
  | 1 | E0 (découpes), F-drapeau, F-vies, F-outils | étape 0 |
  | 2 | A (données), B (bureau), C (rejeu), D (web) | E0 |
  | 3 | S (synchronisation), T (temps forts), K (cartes), F-suite | pistes de la vague 2 closes une à une |
  | 4 | M (MVP et LVP), R (3D), F10 (version du décodeur) | E0, T pour M ; F pour F10 |
  | 5 | G (montées, régénération, recuisson), clôture | F10, K |

- **Coût annoncé** (ordre de grandeur, à valider avec le go) : environ 50 lancements d'agents, dont 11 Opus, 27 Sonnet,
  12 Haiku, plus l'étape 0 et la revue finale en Fable. Les postes lourds : le décodeur, MVP et LVP, le verrou de la base
  du joueur, les fonds de carte.
- **Caches de compilation** : `GOCACHE=%LOCALAPPDATA%\go-build-bl06-<piste>` par piste Go, retiré à la clôture par
  `powershell -File scripts/disk-hygiene.ps1 -Lot bl06-<piste> -Apply`.

## 3. Gates communs

Un item n'est coché que sur la sortie lue en entier de ses commandes.

- **Go (par piste)** : `cd apps/go-api && go test ./<paquets touchés>/...` ; `go test ./internal/archlint/...` ;
  `make go-api-lint`. Avec `-tags=integration` dès que `persist`, `sync` ou `migration` sont touchés.
- **Web (par piste)** : `npx vitest run <dossiers touchés> --maxWorkers=2` ; `make check-types` ;
  `node tools/lint-cross-feature-imports.mjs` ; aucun processus vitest vivant à la fin de l'agent.
- **Bureau** : `make desktop-test`.
- **Contrat** : tout champ de réponse ajouté ou retiré passe par `make generate-types`, diff de `generated.ts` relu.
- **Pilote, avant chaque fusion de piste** : gardes du front (`npx vitest run guard --maxWorkers=4`, soit les
  `*.guard.test.ts`), `go test ./internal/archlint/... ./contracttest/...`, liste des tests supprimés contre la
  référence.
- **Pilote, avant la poussée de l'intégration** : `npx vitest run` complet une fois ;
  `cd apps/go-api && go test -tags=integration ./...` ; puis CI lue (`gh run list --branch release/v8.3.0 --workflow CI
  --limit 1`). `make gate-push` : une fois, avant `main` seulement.
- **Témoins avant/après** : tout item marqué « témoins » capture ses sorties avant le changement, dans
  `.ai/annexes_backlog_1206/temoins/<item>/`, et les compare après ; un écart non expliqué bloque l'item.
- **Revue adversariale** : une ronde, en fin de plan, sur le diff cumulé (section 10). Par lot, en plus, pour A.4, S.1,
  S.2 et T.1 (écritures, verrou, consentement).

## 4. Étape 0 — instruction sur pièces (F, lecture seule, puis P au navigateur)

Résultats écrits dans `.ai/annexes_backlog_1206/etape0.md`. Un item que l'étape 0 ferme est statué dans ce plan avant
l'ouverture de sa piste.

- [x] **0.1 (F)** Entrées déjà corrigées selon la relecture du 2026-12-06, à confirmer puis à retirer du backlog :
  vies sans nom signalées en erreur par le sync ; portages du sync (le code est dans le décodeur) ; constats 3D C-6 et
  C-7 ; partie `GOWORK` de `replay-equiv` ; recomptage des tirs (item F7.1 du plan du 29 novembre, annexe
  `f7_tirs_v171.md`), dont le reste part à la section « précision ».
- [x] **0.2 (F)** Goutte d'apparition : dire si LevelUp lit déjà l'axe du point d'apparition (brique des fichiers du
  jeu, `mapvar`), et si le premier cap lu concorde avec cet axe sur 20 vies de 3 matchs. Sortie : la source retenue et,
  s'il le faut, l'item de brique à ajouter en K.
- [x] **0.3 (F)** MVP et LVP : écrire le plan de code (item M7 du plan du 1er décembre) : source des cumuls par joueur et
  par tranche de 30 s dans le document de rejeu, forme du fichier dérivé par match (patron des temps forts : révision,
  rattrapage), contrat de chaque surface, jetons de couleur à la place des hex de la maquette.
- [x] **0.4 (F)** Temps forts : confirmer par lecture le plafond de 45 s d'une série, l'absence de l'avertissement de
  disque dans les Médias, l'absence de signal bombe et crâne (et dire si les données en portent), et si un clip reçoit
  déjà une miniature animée.
- [x] **0.5 (F)** Titre d'un défi resté en français : dire d'où vient le titre (composé par le serveur ou saisi).
- [x] **0.6 (F)** Premier lancement : dire si `StepInitialSync` est atteint (lecture de `setupRouting.ts`) ; relire la
  décision D-4 du plan du premier lancement sur le choix de langue de la page de connexion.
- [x] **0.7 (F)** Verrou de la base du joueur : diagnostic sur pièces (qui tient le verrou, combien de temps, qui
  attend), à partir du journal du 2026-11-30 et du code ; proposer la découpe.
- [x] **0.8 (F)** Fonds de carte : relire la demande n° 1 du dépôt `OpenSpartan/cartographer` et la réponse de Den ;
  rattacher les types 28 et 29 à leurs libellés ; lister les 44 cartes et leurs avis.
- [x] **0.9 (P)** Mesures au navigateur, build de production : changement de fond et d'étage (procédure de l'entrée du
  backlog) ; bannière du score sur le Grand combat à drapeau de Ravin Parasite ; bulles et noms à 100 % et à 200 % ;
  légende « Probabilité de réapparition ». Captures dans l'annexe.
  Fait le 2026-12-06 (`annexes_backlog_1206/etape0_mesures_navigateur.md`) : bannière absente reproduite ; noms deux
  fois trop grands à 200 % reproduits ; légende transparente reproduite à 1150 de large ; fonds et étages sans tâche
  longue, mais 1 s fixe pour revenir au Plan et 0,3 s avant le premier étage. Captures non versionnées (pseudos).
- [x] **0.10 (H)** Backlog : retirer les entrées fermées par 0.1, corriger les emplacements déplacés relevés le
  2026-12-06, corriger l'entrée périmée des clips (elle cite encore ffmpeg), mettre à jour le bloc « En cours ».
  Fait le 2026-12-06 : trois entrées retirées et tracées (vies sans nom, C-6 et C-7, lecture des tirs), cinq restes
  versés au chantier précision, bloc « En cours » à jour ; aucun emplacement à corriger d'après l'annexe. L'entrée
  des clips est réécrite à la clôture de la piste T, qui sait ce qui reste vrai.

Gate 0 : l'annexe porte une preuve par item (fichier et ligne, commande, capture) ; les items M, K et la goutte ont
leur source arrêtée ; aucun « à voir » ne reste.

### Résultats de l'étape 0 et corrections du plan (2026-12-06)

Rapports : `.ai/annexes_backlog_1206/etape0_confirmations.md`, `etape0_goutte_temps_forts.md`, `etape0_mvp_lvp.md`,
`etape0_verrou_fonds.md`. Ce bloc fait foi sur le texte des items des sections 5 à 8 quand ils diffèrent.

- **0.1** Sortent du backlog : vies sans nom signalées en erreur ; constats 3D C-6 et C-7 ; recomptage des tirs (cinq
  restes versés à la section « précision »). Restent : portages du sync (le calcul du décodeur ne reçoit pas les entrées
  du tableau des scores) et les deux outils de comparaison (rien n'est fait).
  - **Ajout F5b (S ; sous-piste drapeau)** : `PortagesAuSync` reçoit les entrées du tableau des scores et nomme par
    l'entrée de l'entité ; écart mesuré sur le parc avant et après.
  - **A.13 précisé** : les deux outils lisent `film_archive_dir` ; `replay-corpus-gate` accepte un décodeur non publié
    par une option explicite qui lui passe l'espace de travail, jamais par un `GOWORK` hérité en silence.
- **0.2** Goutte : ordre de D-4 confirmé (681 vies de 6 matchs : écart médian 0,1° entre l'axe du point et le premier
  cap ; l'axe couvre 95 à 100 % des vies). Aucune brique à modifier.
  - **K.6 devient un item LevelUp Go (S)** : points d'apparition et leur axe servis par le sidecar des fonds (champ
    ajouté par `mapfond-build`, crédit à Den), `internal/mapfondsidecar` seul lecteur et écrivain. Il passe en vague 2,
    avant C.5.
  - **C.5 précisé** : rattachement d'une vie au point à moins de 2 m, puis cap lu dans les 2 s, puis anneau ; cartes
    sans fond publié : cap lu puis anneau.
- **0.3** MVP et LVP : plan de code dans `etape0_mvp_lvp.md`, qui remplace la liste M.1 à M.9.
  - Source : calque de score du document de rejeu, médailles, dégâts, touches, tirs. Onze colonnes ; huit se lisent
    exactement (769 lignes de joueurs sur 769 pour frags, morts, assistances, score, FDA).
  - La dernière tranche est le résultat de `ComputeMVPLVP` sur le tableau final : égale au badge par construction.
  - Persistance : table append-only `match_role_timeline` et vue `_latest` dans la base partagée, écrite par la chaîne
    des dérivations du rejeu (`persist.BatchBuilder`) ; six réponses existantes étendues, aucune route neuve.
  - **Items** : M.1a calcul (O), M.1b table et persister (S, revue du lot, `-tags=integration`), M.1c projection et
    commande de rattrapage (S, `-tags=integration`), M.2 contrat des six surfaces (O, `-tags=integration`), M.2w socle
    web (S : jeton de rôle « aucun », légende, toutes les clés de texte), M.3 à M.8 surfaces (S), M.9 clôture (H).
    M.8 ajoute trois champs servis (rang dans le lobby, taille du lobby, rôle final).
  - Tranché par le user : D-17 (joueur parti) et D-18 (dégâts et précision estimés puis recalés, source remplaçable).
    Nom « Placement » : celui de la maquette validée.
- **0.4** Temps forts.
  - Plafond de 45 s : `[~]`, remplacé par la règle des 20 s (message du user du 2026-12-02, appliquée par le code).
  - **T.5 réduit** : la miniature animée d'un clip existe déjà ; il reste à la servir dans la vue des tâches de clip et
    à l'afficher dans l'onglet « Temps forts ».
  - **T.7 précisé** : avertissement de disque dans l'onglet « Temps forts » (donnée déjà servie) ; signal du crâne par
    la table de conversion existante ; signal de la bombe par une lecture à part (9 rejeux sur 1 457 en portent).
- **0.5** **D.16 précisé** : traduire à la lecture le titre d'un arc proposé par le coach, seul titre composé par le
  serveur et non traduit ; avant de coder, lire la ligne vue le 2026-12-03 sur une copie de la base du joueur.
- **0.6** `StepInitialSync` n'est jamais atteint : supprimé en D.8, après contrôle que le parcours actuel couvre la
  profondeur par titre et l'import depuis le site. D.17 reste : la décision d'origine reportait le choix de langue sans
  l'écarter ; rien n'est rangé sur un compte avant la connexion.
- **0.7** Verrou : **S.1 coupé en deux lots**.
  - **S.1a (O)** : verrou rendu pendant les étapes qui n'écrivent pas la base du joueur (film, médias) ; plus aucune
    poursuite de l'après-synchronisation sans verrou quand sa prise échoue (`sync/v2`, deux endroits) ; `dblease` non
    touché. Le test qui fige la tenue unique est réécrit sciemment.
  - **S.1b (O)** : file ordonnée des écrivains dans `dblease` (signatures inchangées), puis cession entre rafales du
    recalcul des notes ; sort d'un match ancien inséré entre deux rafales établi d'abord ; rien n'est rangé avant un
    rejeu entier (ADR 0047).
  - Preuve des deux lots : six tests d'intégration rouges avant, mesure sur copie (aucune expiration du verrou joueur,
    aucun échec de persistance ni d'accueil).
- **0.8** Fonds de carte.
  - Plan par mode : plus rien n'attend l'auteur de Cartographer (sa version du 2026-11-19 livre un plan par mode avec
    repli sur le plan commun). **K.5 coupé en cinq** : K.5a brique des fichiers du jeu (S), K.5b rapatriement des
    fichiers de variante des 20 cartes natives (S), K.5c brique des cartes (O), K.5d sidecar et TOML (S), K.5e web (S).
  - **K.1 précisé** : deux types retirés (Light probe marker, Nav Cutter), deux gardés ; cadrage touché sur cinq cartes.
  - **K.2 précisé** : la lecture de l'échelle existe ; reste la cuisson (`InstanceForge`), les objets télescopiques et
    deux commentaires faux. Mesure par `mapfond-build` avec rapport, une carte à la fois, sans rien installer.
  - **K.3 précisé** : `lines.under` et `lines.treads` ajoutés au relief, facultatifs, version de schéma inchangée.
  - **G.5 précisé** : une seule recuisson, après K.1 et K.2 ; les cartes Forge déjà recuites sont remesurées aussi.

## 5. Pistes LevelUp

### Piste E0 — découpes structurelles (vague 1 ; O : refactor de fichiers que toutes les pistes touchent)

- [x] **E0.1 (O)** `api/server_apiv1.go` : un fichier de montage par domaine de routes. Témoins : liste triée des routes
  (méthode, chemin, capacité) avant et après, identiques ; `openapi.yaml` inchangé.
- [x] **E0.2 (S)** `port/services.go` : une interface par fichier de domaine. Témoin : `go build ./...` et archlint.
- [x] **E0.3 (O)** `ExplorerMatchesTable.tsx` : extraction annoncée (colonnes, cellules, logique sous `*_logic.ts`).
  Témoins : instantanés du tableau sur trois jeux de données, identiques.
  Résultat (2026-12-06) : sept fichiers de 97 à 404 lignes, quatre témoins de rendu identiques octet pour octet, 321
  tests de la feature verts, types propres ; plafond du garde des fonctions longues abaissé de 236 à 234. Relu et
  rejoué par le pilote. Découvertes en section 13.
- [x] **E0.4 (S)** `handlePatchSettings` et `runCycle` : étapes ajoutées sorties en sous-fonctions. Témoins : tests
  existants verts sans retouche.
  Résultat de la piste (2026-12-06) : fichier des routes en neuf fichiers de 172 à 407 lignes, liste des 920 routes
  montées identique avant et après, contrat inchangé ; interfaces en neuf fichiers, `go doc` identique ; deux fonctions
  à 26 et environ 50 lignes, tests sans retouche. Comptes des garde-rails répartis à total inchangé (42 et 38, addition
  refaite par le pilote). Gate rejoué par le pilote sur la branche intégrée : compilation, tests de l'API, des
  interfaces, du planificateur, des garde-rails d'architecture et du contrat, aucun échec. Piste E0 close.

### Piste A — justesse des données (vague 2 ; Go ; `-tags=integration` au gate)

- [x] **A.1 (S)** Sessions en « 90 jours » : la session ouverte par défaut se choisit par date
  (`session_compare_service.go`, tri des libellés). Test : une période à cheval sur deux mois.
- [x] **A.2 (S)** Déplacement du dossier 3D (constat R3D-1) : contrôle d'emboîtement sur l'origine ; refus à
  l'enregistrement d'un dossier 3D qui contient la racine de données ou le dossier d'état ; test d'une origine qui
  contient autre chose que des fichiers 3D. **Obligatoire avant `main`.**
- [x] **A.3 (O ; motif : cas rare et délicat, aucune régression admise)** Ami au jeu planté (constat DON-2). Ordre :
  inventaire des calculs de l'Escouade qui divisent par un nombre de matchs du coéquipier ; compte des matchs concernés
  sur une copie de la base ; indicateur « n'a pas joué » porté par la lecture de l'équipe alliée (prédicat de
  `sqlfrag.SQLParticipantFantome`), lu seulement là où un match se compte comme joué ; lecture de l'équipe alliée non
  filtrée. Témoins : réponses de l'Escouade sur des sessions sans match sans jeu, identiques ; test « match gardé dans la
  session, non compté comme joué par l'ami ». Revue adversariale du lot.
- [x] **A.4 (S)** Tendances : la part attendue écarte les participants fantômes (`sessionusage.BuildTeamContext`), après
  mesure sur un match à fantôme. Révision de note à monter si la formule d'une note change (ADR 0047).
- [x] **A.5 (S)** Marques « notes à rejouer » : posées seulement pour les joueurs suivis, liste fournie par l'appelant
  (`sync/kickoff`, ADR 0050 D-9 mis à jour).
- [x] **A.6 (S)** Bots antagonistes : la page du match les compte comme le rejeu (D-13).
- [x] **A.7 (H)** Alerte de disque : seuil en espace libre et en pourcentage (`ops/resources.go`, D-13).
- [x] **A.8 (S)** Migration du registre des matchs : plus d'avertissement sur une base neuve (ne plus créer les colonnes
  retirées, ou journaliser seulement quand des lignes sont reconstruites).
- [x] **A.9 (S)** Règle « film pas encore publié » déplacée du câblage vers `replayregen` (constat COU-1). Témoins :
  tests existants de la fenêtre de 5 minutes.
- [x] **A.10 (H)** Erreurs avalées : `api/wire/clips.go` (`clipsTempDir` journalise et refuse sans créer le dossier,
  constat R3D-3) ; `assets/wire.go` (`_ = err`).
- [x] **A.11 (H)** Code mort Go : `Q15MatchEvents` et ses tests ; `activeSyncJobId` du bootstrap (sans écrivain), avec le
  contrat régénéré.
- [x] **A.12 (S)** Deux tests instables : échéance que l'export ne peut pas battre ; renommage sous charge de
  `mapcatalog` (réessai dans le code si la cause est un verrou de fichier Windows, sinon dans le test). Preuve : 30
  répétitions vertes de chacun.
- [x] **A.13 (S)** `replay-equiv` et `replay-corpus-gate` lisent `film_archive_dir` par le résolveur de chemins.
- [x] **A.14 (S)** Régénérer le HLS d'un clip qui en a déjà un : option de l'outil existant ; la marge du seuil
  d'activité est écrite dans le commentaire du seuil.
- [x] **A.15 (S)** Téléchargement d'une image de carte borné : limite de lecture passée à `DownloadBlob` (brique
  `halo-api`, version mineure, tag selon D-15), puis montée.
- [x] **A.16 (H)** Clôture de piste : backlog, registre, journal (D-10).

### Piste B — application de bureau (vague 2 ; Rust, web, événement d'état du serveur)

- [x] **B.1 (O ; motif : cycle de vie de la fenêtre et du rendu en cours)** La croix détruit la fenêtre (D-12) : page
  déchargée ; « Ouvrir » recrée la fenêtre sur la dernière page visitée ; si un clip est en cours de rendu, la fenêtre se
  cache, le rendu se termine, puis la page se décharge ; aucune question à la fermeture. Aucune logique métier en Rust :
  le serveur dit s'il y a un rendu en cours.
- [x] **B.2 (S)** Événement d'état du serveur vers la coquille (patron de `native_notice.rs`) : dernière synchronisation,
  synchronisation en cours, reconnexion Xbox nécessaire, travail en cours (rendu de clip, file 3D).
- [x] **B.3 (S)** Menu de l'icône : ligne d'état grisée en tête, reprise dans la bulle d'aide ; travail en cours quand il
  y en a ; pastille d'alerte sur l'icône quand une action est attendue, même signal sur la barre des tâches (à vérifier
  dans Tauri 2 avant de coder ; sinon `[!]` pour la barre des tâches seule). Textes dans chaque langue.
- [x] **B.4 (S)** Notification Windows à la fin d'un rendu de clip (oubli du plan des temps forts, lié à B.1).
- [x] **B.5 (H)** Barre de défilement : l'écart ne reste que quand un bandeau est affiché (`AppShell.tsx`).
- [x] **B.6 (H)** Installeur : `synthetic_title_b` exclu du paquet par `stage-bundle.ps1`, dossier conservé au dépôt.
- [x] **B.7 (S)** Arrêt non propre quand l'application se ferme pendant une synchronisation qui démarre : reproduire sur
  copie, puis rendre la main à l'annulation. `[!]` avec la preuve si non reproduit.
- [x] **B.8 (H)** Scripts `smoke-3d.mjs` et `measure-clip.mjs` découpés par rôle (pur, pilotage, rapport).
- [x] **B.9 (H)** Clôture de piste (D-10).

### Piste C — rejeu 2D et 3D (vague 2 ; web)

- [x] **C.1 (S)** Tailles des marquages en pixels CSS : le facteur de densité ne sert plus qu'à la résolution (bulles,
  noms, pions, traits ; mini-carte de la vue 3D comprise). Témoins : exports aux densités de format, identiques.
- [x] **C.2 (S, puis user ; choix du user du 2026-12-07 : variante A plafonnée à 220 px, codée et fusionnée)** Mini-carte 3D : maquette interactive des trois cadres (Standard, Cinéma, plein écran), page
  HTML simple, chaque état ouvert par le pilote avant publication ; cotes de `COTES_MINIMAP` reprises après validation
  du user ; tests de `planFeedOffsetPx` mis à jour.
- [x] **C.3 (S, puis user ; choix du user du 2026-12-07 : pastille en haut à gauche, variante A, codée et fusionnée)** Bandeau « Préparation des données du match… » réductible en pastille d'avancement, la 2D
  lisible dessous sans voile : maquette interactive d'abord, code après validation.
- [x] **C.4 (H)** Légende « Probabilité de réapparition » : fond opaque par jeton.
- [x] **C.5 (S)** Goutte d'apparition : sources dans l'ordre de D-4, selon 0.2. Preuve : part des apparitions orientées
  sur 12 matchs, avant et après.
- [x] **C.6 (H)** Commentaire de `lifeEndProof.ts` corrigé (il nie une fenêtre de temps que le code applique).
- [x] **C.7 (S)** Bornes et recherches d'index (constat WRM-3) : deux helpers sous `lib/`, copies migrées, un garde par
  motif.
- [x] **C.8 (S)** Carte 3D gardée entre deux ouvertures : cache d'une seule carte, plafonné, clé par carte et qualité.
  Preuve : séquence d'ouvertures avec instantané du tas, mémoire rendue à la sortie définitive.
- [~] **C.9 (S)** Bannière du score en Grand combat à drapeau : correctif selon 0.9 ; `[!]` si non reproduit.
- [!] **C.10 (S)** Changement de fond et d'étage : correctif seulement si 0.9 le mesure (clé des tranches du relief
  sans l'orientation ; repli du worker).
- [x] **C.11 (S)** Restes du plan du 29 novembre : colonne des médailles du fil élargie ; clignotement résiduel des noms
  en foule dense ; mesure de vitalité des fiches bornée ; clés de stockage sans lecteur retirées ; `ReliefPills` rangé
  avec sa seule page ; champ `plan` du sidecar retiré du service s'il n'a aucun lecteur (ADR 0048 mis à jour).
- [x] **C.12 (S)** Quatre fichiers au-delà de 500 lignes : `ReplayCanvas.tsx`, `vehiclesPaint.ts`,
  `i18n/i18nContract.ts`, `ReplayRosterColumn.test.tsx`. Témoins : tests existants verts sans retouche.
- [x] **C.13 (H)** Clôture de piste (D-10).

### Piste D — retouches web, traductions, gardes (vague 2 ; web)

- [x] **D.1 (H)** Accueil, thème clair : nom et tag en texte clair sur l'image, par jeton.
- [x] **D.2 (H)** `StatsGlobales.tsx` : « Stats globales », « Tous », « Pilote » au dictionnaire, chaque langue.
- [x] **D.3 (H)** Escouade › Dynamique : titre de l'axe vertical traduit (`EngagementCurve.tsx`,
  `SquadEngagementView.tsx`).
- [x] **D.4 (H)** Astuces : séparateur des deux-points selon la langue (`tips-ticker.tsx`).
- [x] **D.5 (S)** Chronologie : « Frags cumulés » et « Engagement » sur l'axe du temps partagé (`matchTimeAxis`).
- [x] **D.6 (S)** Carrousel des sessions : plus de bouton dans un bouton.
- [x] **D.7 (H)** Registre unique (tutoiement ou vouvoiement, celui de la majorité des textes) dans Accessibilité,
  partage du jeton et connexion Microsoft ; texte « Un profil local sera créé » accordé à l'écran suivant.
- [x] **D.8 (H)** Code mort web : branche sans `hideCardWrapper` de `MatchEncountersTable` et ses tests ; clé
  `match_view.header.outcome_label` ; test e2e « Combat » ; `StepInitialSync` si 0.6 le dit non atteint ; deux clés de
  l'onglet Tâches (D-3).
- [x] **D.9 (S)** Gardes web : un seul balayage de `src/` partagé entre les gardes. Preuve : durée de la famille avant
  et après, sous charge.
- [x] **D.10 (S)** Largeur des pages : motif du garde des grilles élargi ; test du gabarit déclaré par les routes.
- [x] **D.11 (S)** Barres de progression (constat WEB-1) : un composant sous `components/ui/`, onze usages migrés, garde
  sur `role="progressbar"`.
- [x] **D.12 (S)** `AlertDialog` : rendu par portail, identifiants uniques par instance.
- [x] **D.13 (H)** Tests : `TestProviders` garde son client de requêtes entre deux rendus ; le test de changement de
  langue de `SettingsPage.test.tsx` vérifie l'appel de la mutation.
- [x] **D.14 (H)** `usePlayerSyncStatus` déplacé sous `_shared`, exception de lint retirée.
- [x] **D.15 (H)** Barre de l'Escouade : la barre donne sa mesure elle-même ; « Chargement… » de `SquadLayout.tsx` au
  dictionnaire.
- [x] **D.16 (S)** Titre d'un défi : selon 0.5 (D-13).
- [x] **D.17 (S)** Page de connexion : choix de langue, selon 0.6 ; `[~]` avec la référence si la décision D-4 du plan du
  premier lancement l'écarte.
- [x] **D.18 (H)** Clôture de piste (D-10).

### Piste S — synchronisation et lectures (vague 3 ; Go puis web ; `-tags=integration`)

- [x] **S.1 (O ; motif : verrou d'écriture, modèle à un seul écrivain)** Verrou de la base du joueur : découpe selon
  0.7 (rafales courtes pendant le recalcul des notes et l'après-synchronisation) ; attente équitable entre écrivains
  dans `dblease`. Preuve : sur copie, la persistance des matchs du cycle n'échoue plus pendant un recalcul. Revue
  adversariale du lot.
- [x] **S.2 (S)** Consentement du compte de suivi de présence : relu à chaque démarrage ; jeton cherché par xuid ;
  phrase d'amendement dans l'ADR 0038 (constat ACC-1). Revue adversariale du lot.
- [x] **S.3 (S)** Lectures, côté serveur : budget de lecture compté par requête ; premier essai du rattrapage du coup
  d'envoi (référence de lecture tenue hors du fournisseur) ; base occupée journalisée en avertissement dans
  `replay_generation_service.go` ; horloge de la bascule posée après le tour des lecteurs.
- [x] **S.4 (O ; motif : recalcul des notes, ordre des écritures)** Recalculs : un seul recalcul quand le parc se
  construit par tranches ; joueur sans révision rangée initialisé à sa création ; recalcul de démarrage et premier cycle
  de l'auto-sync qui ne se doublent plus ; après-synchronisations de plusieurs joueurs mesurées, mises l'une après
  l'autre si la mesure le justifie.
- [x] **S.5 (S)** Lectures, côté web : accueil, tuiles, tactique et réglages profitent du nouvel essai sur base occupée
  (codes de l'accueil alignés) ; une page déjà chargée garde ses données, avec un bandeau, quand un rechargement échoue.
- [x] **S.6 (S)** Deux jeux choisis au premier lancement : la seconde création relance le cycle.
- [x] **S.7 (S)** Vérification rapide des nouveaux matchs quand Halo tourne sur le poste (toutes les 30 s, joueur du
  poste, sans présence Xbox). Après S.1.
- [x] **S.8 (S)** Rejeux 2D partagés et rangés par version (D-13) : réglage, rangement par empreinte, commande de
  nettoyage, règle 19 relue. Preuve : deux versions de couches cohabitent sans s'écraser.
- [x] **S.9 (H)** Clôture de piste (D-10).

### Piste T — temps forts et clips (vague 3)

- [x] **T.1 (S)** Temps forts sur score non fiable (constat DON-1) : garde `ScoreUntrusted` sur les signaux de score,
  après rejeu du détecteur sur un film sans origine. **Obligatoire avant `main`.**
- [x] **T.2 (S)** Écarter un moment (D-12) : supprimer un clip écarte son temps fort ; le rejet est rangé comme un vote
  et lu par la vérité terrain. Revue adversariale du lot (écriture).
- [x] **T.3 (S)** Début du clip plus tôt pour un clutch ou un objectif (`clipWindow.ts`, D-9).
- [x] **T.4 (S)** File de rendu groupée par match (`service/clips/claim.go`, D-9).
- [x] **T.5 (S)** Miniature animée des clips par le système des captures, affichée dans l'onglet « Temps forts » (D-9,
  selon 0.4).
- [x] **T.6 (S)** Filtre de sessions de l'onglet « Temps forts » : sessions en escouade aussi.
- [x] **T.7 (S)** Selon 0.4 : plafond de 45 s d'une série ; avertissement de disque dans les Médias ; signaux bombe et
  crâne (`[!]` avec la preuve si les données n'en portent pas).
- [x] **T.8 (H)** Démo : vérifier que les clips y sont cachés (D-8) ; fermer la question de l'en-tête.
- [x] **T.9 (S)** ADR des temps forts (détection et clips), en anglais, crédit à csstat ; crédit ajouté aux notes de
  version.
- [x] **T.10 (H)** Révision du détecteur montée une fois pour T.1 à T.3 ; rattrapage des fichiers par match vérifié.
- [x] **T.11 (H)** Clôture du plan des temps forts (cases restées vides, journal, reports au registre) et de la piste
  (D-10).

### Piste M — MVP et LVP dans le temps (vague 4 ; après E0.3 et 0.3)

- [x] **M.1 (O ; motif : algorithme et contrat communs à six surfaces)** Calcul par tranche de 30 s : `ComputeMVPLVP`
  appliqué aux cumuls depuis le début (D-6), rôle par joueur et par tranche, dans `internal/analysis/` (tests purs) ;
  fichier dérivé par match selon 0.3 ; dernière tranche égale au badge de fin de match sur 30 matchs (preuve).
- [x] **M.2 (S)** Service, port, contrat et route, sous capacité de titre ; match sans film = aucun rôle (D-6).
- [x] **M.3 (S)** Page du match : carte de chaleur par joueur, composant sous `components/charts/`.
- [x] **M.4 (S)** Sessions : anneau du temps dans chaque rôle, aussi dans le tiroir de comparaison (bloc en pointillé
  sans film).
- [x] **M.5 (S)** Séries temporelles : barres empilées à 100 % par période.
- [x] **M.6 (S)** Escouade : part de chaque rôle par membre.
- [x] **M.7 (S)** Tendances : lignes « Part MVP » et « Part LVP ».
- [x] **M.8 (S)** Explorateur : colonne « Placement » à largeur fixe, « Contexte » en symbole.
- [x] **M.9 (H)** Textes dans chaque langue, titres « MVP / LVP … », rien sous un graphe que sa légende ; clôture (D-10).

### Piste R — fichiers du rejeu 3D (vague 4)

- [x] **R.1 (S)** Site hébergé : le code de la scène 3D et le transcodeur ne partent plus dans son build (C-1).
- [x] **R.2 (S)** Route des réglages 3D sous la capacité du bureau, sans chemin de dossier du serveur ailleurs (C-2).
- [x] **R.3 (S)** Plafond des fichiers 3D : dépôt de textures compté, place affichée dans l'onglet Jeux (C-5, D-13).
- [x] **R.4 (S)** « Libérer l'espace » : confirmation, message quand la place n'est pas rendue (C-14, D-13).
- [x] **R.5 (H)** Carte « Où est installé Halo Infinite ? » sous capacité de titre (C-8) ; message d'échec d'export
  traduit (C-10).
- [x] **R.6 (S)** Reprise d'un déplacement après retrait raté : rejouer le cas sur un dossier d'essai, corriger si le
  défaut se confirme.
- [x] **R.7 (H)** Geste « étiquette numérotée de la scène 3D » ajouté à `.ai/gestes_prod_8_3_0.md` (section « Plan du backlog du 6 décembre », E1) ; clôture (D-10) : reste à faire par le pilote.

## 6. Décodeur — v1.8.0 (dépôt `halo-infinite-film-decoder`, D-7)

Règles : promesse de compatibilité de la v1 (un champ publié ne se retire ni ne se renomme ; on ajoute) ; la grammaire
prime sur une heuristique ; un film à la fois pour toute mesure sur le poste ; aucun vrai xuid en fixture ; les
sous-pistes ne touchent ni les révisions ni les références figées, que F10 refige une fois.

- [x] **F1 (S ; sous-piste outils)** Messages d'erreur et de journal en anglais (environ 140), point de départ : les
  traductions du contributeur du rejeu 3D, créditées ; vérifier d'abord qu'aucun lecteur ne compare un texte.
- [x] **F2 (O ; sous-piste vies ; motif : lecture de la grammaire)** Victime absente sur une partie des éliminations :
  compter sur le parc par mode et par effectif, puis lire la victime dans le film.
- [x] **F3 (O ; sous-piste vies ; motif : champ neuf lu par le rejeu)** Cause de fin de vie publiée par le décodeur
  (mort, départ, fin de manche), pour le constat WRM-1.
- [x] **F4 (O ; sous-piste drapeau ; motif : grammaire à la place d'une règle de secours)** Deux règles de secours du
  drapeau déclenchées sur une Grande bataille à drapeau : chercher la cause dans le film.
- [x] **F5 (S ; sous-piste drapeau)** Bot que rien ne nomme sur 2 films.
  Résultats de la sous-piste drapeau (2026-12-06, fusionnée dans `feat/v1.8.0`, relue et rejouée par le pilote : 49
  tests neufs verts, analyse statique et format propres, aucun identifiant réel) :
  - **F5b `[x]`** : le calcul des portages du sync reçoit les entrées du tableau des scores. Sur 16 films, portages du
    sync égaux à ceux du document : 364 sur 445 avant, 443 sur 445 après ; prises nommées par l'entrée : 0 sur 79
    avant, 79 sur 79 après.
  - **F5** : le siège désigné par l'entrée est un siège de bot déclaré à un seul bot ; prises sans nom 5 et 6 avant,
    0 après sur les deux films ; aucun portage d'humain ne change.
  - **F4** : la position d'un lâcher se lit sur l'objet drapeau créé à cet instant quand le porteur a quitté la
    réplication. Sur les 25 films où le repli servait : repli « le lâcher prend la prise » 29 avant, 9 après ; repli
    « drapeau seul en jeu » 7 avant, 2 après ; 18 lâchers déplacés sur 660, 12 des 13 vérifiables tombent à moins de
    0,6 m de la prise suivante ; aucun portage, porteur ni durée modifié.
  - Tests de révision à refiger en F10 : `TestObjectivesRevSuitLaSortie`, `TestDocumentShapeMatchesGolden`,
    `TestChaqueRevisionEgaleSonGolden/objectives`. Pièces : dossier de sorties de la sous-piste, hors dépôt.
- [!] **F6a (S ; sous-piste outils)** Gestes sans index de joueur : chercher le propriétaire ; `[!]` si le défaut ne
  tient qu'à des builds trop anciens (consigne du user du 2026-11-29).
- [x] **F6b (S ; sous-piste outils)** Jeux d'entrées figés avec les gestes (pas des commandes tenues figé, plafond des
  fixtures revu).
- [!] **F7 (S ; sous-piste outils)** Option de variante `0x8d9d0ac5` : chercher la source de son nom, sans le deviner.
- [x] **F8 (S)** Vitesse : mesure appariée au repos (v1.6.1 puis v1.7.1, même film), profil ; correctif seulement à
  sortie identique.
- [x] **F9 (S)** Révisions de la grammaire et du profil exposées par la façade `decfilm`.
  Résultats de la sous-piste outils (2026-12-06, fusionnée dans `feat/v1.8.0` sans conflit ; branche réunie recompilée,
  analyse statique et format propres, aucun identifiant réel ; relu par le pilote) :
  - **F9** : `decfilm.GrammarRev` et `decfilm.ProfileRev`.
  - **F1** : environ 667 messages passés en anglais (le backlog en annonçait 140), crédit au contributeur ; aucun
    lecteur de texte en production ; deux messages restent en français parce qu'une référence figée les lit.
  - **F7 `[!]`** : `0x8d9d0ac5` reste sans nom, source non trouvée (table des modes de libfilmshell et listes publiques
    essayées) ; 50 autres noms ajoutés, crédités : 64 hachages sans nom avant sur le parc, 14 après.
  - **F6b** : les gestes étaient déjà figés ; sixième canal figé pour les commandes tenues et le pas des entrées,
    8 fichiers ; plafond des canaux à 640 Kio ; fixtures de contrat à 11,87 Mo sous le plafond inchangé.
  - **F8** : mesure appariée, 7 passes alternées, 3 films : v1.7.1 plus lente que v1.6.1 de 4,1 à 9,9 % ; le profil
    met en tête la lecture d'octets de la couche source ; aucun correctif (rien de prouvé à sortie identique).
  - **F6a** : décodage propre, 6 gestes sans joueur sur 292 (l'écart à 44 sur 340 venait de l'outil de mesure). Les 6
    sont des lancers de bots : la référence d'unité de l'en-tête désigne la piste du bot (règle déjà utilisée pour les
    touches). Branchement confié à un agent Sonnet (branche `bl06/gestes`), avec les derniers messages à traduire.
    Sur un film de build 1.10, 2 corps à corps restent sans propriétaire lisible : `[!]` pour ceux-là.
    Verdict du branchement (2026-12-06) : `[!]`, rien livré. La règle unité vers piste, contrôlée sur les gestes qui
    portent déjà un joueur, ne retrouve pas ce joueur dans 37 cas sur 286 (13 %) sur le premier film et 5 sur 259 sur
    le second ; aucun geste de bot ne permet de la contrôler. Sans preuve, pas d'attribution : les 6 lancers de bots
    restent sans joueur. Patch abandonné et preuves gardés hors dépôt (`bl06-recup/gestes`). Aucun message restant à
    traduire.
  Résultats de la sous-piste vies (2026-12-06, fusionnée dans `feat/v1.8.0` ; relue par le pilote ; seuls rouges : les
  références figées et la révision, à refiger en F10) :
  - **F2** : cause = modes absents de la table des actions de score (Grande bataille à drapeau, Contrôle total,
    Extraction, VIP), pas les bots ni les véhicules ; 19 848 éliminations sans victime sur 144 306 dans le parc. La
    victime se lit au fil des kills quand aucune action de score ne la donne : +555 victimes sur 9 films (534 puis
    1 089 sur 1 144), aucune perdue ni changée ; un film reste à 0 sur 120 (fil non transmis ligne à ligne).
  - **F3** : `tracks[].endCause` (`killed`, `died`, `filmEnd`, `left`, `roundEnd`, `unknown`) et
    `coverage.tracks.endCauses`, en ajouts seulement. Sur 15 films, 3 353 vies : 79 `unknown`. Accord avec le client
    web sur 3 056 vies humaines ; 46 vies que le client dit « mort » sont des fins de manche (le tableau des scores ne
    compte pas de mort) : G.2 changera donc l'affichage de ces vies. Deux cas restent `unknown` : remise en place
    horloge en marche, fin d'une prolongation.
  - À faire en F10 : numéro de schéma, chronique, étiquette de couche de `eliminations` et de `tracks`, quatre
    références figées de `replay`.
  - À faire en F10 : refiger six tests de révision ; en G.1 : poser dans LevelUp les fixtures de contrat régénérées
    (`apps/web/src/features/match-replay/test/fixtures/go/`), surface de la façade recomptée (+2 symboles).
- [x] **F11 (O ; motif : lecture de la grammaire ; ajouté le 2026-12-06 pour C.9)** Calque de score absent du document
  d'un Grand combat à drapeau : constater, mesurer l'étendue par mode, lire le tableau dans le film.
- [x] **F10 (P puis user)** Version v1.8.0 : `replay-equiv` refigé, gate du corpus, notes de version, tag et release
  GitHub (D-15).

## 7. Fonds de carte — brique des cartes v1.6.0 (piste K, vague 3)

- [x] **K.1 (S)** Types 28 et 29 retirés des volumes de mort, effet mesuré sur le cadrage des fonds Forge.
- [x] **K.2 (O ; motif : géométrie de la cuisson)** Échelle des objets Forge appliquée à la cuisson (`Object.Scale`),
  effet mesuré sur les fonds publiés avant toute installation.
- [x] **K.3 (O ; motif : calcul neuf sur le maillage de navigation)** Passages couverts et contremarches calculés à la
  cuisson du Relief ; crédit à Den.
- [x] **K.4 (S)** Dessin web des passages et des contremarches (tirets sur liseré, jetons), dans les trois vues 2D.
- [x] **K.5 (O ; motif : découpage du plan par mode)** Plan par mode, selon 0.8 : fichiers de variante des 20 cartes
  natives téléchargés, étiquettes de mode lues, plan découpé selon le mode joué ; repli sur le plan commun.
- [x] **K.6 (S)** Axe du point d'apparition servi au rejeu, si 0.2 le demande (pour C.5).
- [x] **K.7 (P puis user)** Version v1.6.0 de la brique (et version de la brique des fichiers du jeu si K.6 la touche),
  tag et release GitHub (D-15).
- [x] **K.8 (H)** Clôture de piste (D-10).

## 8. Piste G — montées, régénération, recuisson (vague 5)

- [x] **G.1 (S)** Montée du décodeur v1.8.0 : clé de saut de `backfill-killsource` avec les deux révisions (F9).
- [x] **G.2 (S)** Le rejeu web lit la cause de fin de vie publiée (F3) à la place de sa propre décision ; ancien calcul
  retiré quand le document la porte, gardé en repli nommé sinon.
- [x] **G.3 (user ; fait sur le poste le 2026-12-07 par la session, avec l accord du user du même jour ; production : geste du user)** Régénération du parc des rejeux, un film à la fois, sauvegarde d'abord, puis les passes dérivées
  (temps forts, MVP et LVP).
- [x] **G.4 (S)** Montée de la brique des cartes v1.6.0.
- [x] **G.5 (S puis user ; points d apparition et plan par mode ajoutés le 2026-12-07 ; recuisson faite le 2026-12-08 sur les choix du user carte par carte : 40 cartes au nouveau fond cuit avec les avis, Sylvanus et Recharge au fond du 7/12, Isolation, Security Zone, Salvation, Thunderhead et Live Fire gardés ; Critical Dewpoint au backlog)** Recuisson des fonds : reliefs, puis les 44 cartes au calage dérivé une par une, avis par
  carte relus d'abord, chaque carte contrôlée à l'écran par le user.
- [x] **G.6 (H)** Clôture de piste (D-10).

## 9. Blocages connus

- Maquettes C.2 et C.3 : le code attend la validation du user ; le reste de la piste C avance.
- Tags des briques (F10, K.7, A.15) : G attend le tag ; les pistes LevelUp travaillent sur pseudo-version entre-temps.
- Plan par mode (K.5) : si Den n'a pas répondu, l'item avance sur la recherche du 2026-11-18 (D-1).
- Pastille sur la barre des tâches (B.3) : dépend de ce que Tauri 2 permet sur Windows.

## 10. Vérification finale par le pilote, sur preuve

Faite sur la branche d'intégration, avant sa fusion dans la release. Tableau écrit dans
`.ai/annexes_backlog_1206/verification_finale.md` : une ligne par item, avec sa preuve.

- [x] **V.1 (P)** Chaque item `[x]` : fichier rouvert ou commande rejouée par le pilote ; « bon » seulement sur preuve
  complète.
- [x] **V.2 (P)** Chaque changement visible : capture au navigateur piloté (thème clair et sombre, français et anglais
  quand un texte change ; rejeu vérifié en lecture, pas à l'arrêt). Ce que le pilote ne peut pas prouver part dans
  l'artefact des vérifications, pour le user.
- [x] **V.3 (P)** Chaque témoin avant/après comparé ; chaque `[!]` relu avec sa preuve.
- [x] **V.4 (F)** Revue adversariale du diff cumulé, une ronde, contexte frais (skills `adversarial-review` et
  `levelup-revue`) : P0 et P1 corrigés, P2 au backlog.
- [x] **V.5 (P)** Gates de la section 3 ; skill `delivery-checklist` et `levelup-livraison`.

## 11. Clôture

- [x] Fusion de l'intégration dans `release/v8.3.0`, poussée, CI lue verte (au second passage, après trois correctifs de tests).
- [x] Backlog relu en entier : aucune entrée du périmètre n'y reste ; reports au registre ; bloc « En cours » à jour.
- [x] Entrée de `.ai/thought_log.md`.
- [!] Ce plan archivé avec ses annexes : G.5 est clos le 2026-12-08 ; le plan reste à la racine jusqu aux vérifications à l écran
  du user (lignes bl06 de l artefact des vérifications), comme les plans des 24 et 29 novembre.
- [x] Remis au user : artefact des vérifications, gestes de production, `make gate-push`, `main`.

## 12. Reprise de session

Lire ce fichier (statuts et section 14), `git log --oneline -20` sur `feat/backlog-2026-12-06`, la liste des worktrees
et celle des agents en cours. Reprendre au premier item sans statut de chaque piste ouverte.

## 13. Découvertes

Notées ici, non traitées ; versées au backlog à la clôture.

- Panneau de détail du joueur (`PlayerDetailPanel.tsx`) : ses antagonistes excluent les bots, comme la page du match
  avant A.6 ; autre source (paires de l'onglet combat), non traité.
- `domain/session.go` garde un `ActiveSyncJobID` sans écrivain. Clips : seul le clip en cours de rendu retient la page
  fermée, ceux en file attendent la prochaine ouverture. `archlint` dépasse le délai de 10 min sous charge (`-timeout 40m`).

- Décodeur, touches : la règle qui relie une unité à une piste (celle qui nomme la victime d'une touche) désigne un
  autre joueur que l'index du geste dans 13 % des gestes d'un film de Grand combat (toujours les mêmes paires, piste
  d'un humain). Cause non élucidée (corps repris par un bot, ou décalage de numérotation) ; à instruire avant de se
  fier aux victimes des touches sur les matchs à bots.

- Incident (2026-12-06) : un agent du décodeur a écrit des fixtures dans le dépôt principal puis l'a restauré ; un
  fichier `go.mod` jetable est resté à sa racine, retiré par le pilote. Dépôt vérifié propre. Depuis : état du dépôt
  principal contrôlé à chaque retour d'agent, consigne « outil jetable dans le dossier de sorties » dans chaque brief.
- Décodeur, drapeau : deux films gardent un écart entre les portages du sync et ceux du document, sans lien avec
  l'entrée (un joueur décalé de 28 s sur l'un, 198 ms sur l'autre). Le nommage par l'entrée sert sur 17 films, pas 13 ; les
  deux replis du drapeau servaient sur 25 et 13 films, pas sur un seul match.
- E0 (serveur) : `HealthScheduler.runCycle` fait aussi 103 lignes ; des commentaires citent encore `server_apiv1.go`
  comme lieu de montage ; la doc du paquet dans `port/tactical.go` dit à tort que `services.go` dépasse 500 lignes.
- E0.3 : le tableau de l'Explorateur garde son propre tri au lieu de `lib/table/useColumnSort` ; un commentaire de
  `apps/web/eslint.config.js` cite encore l'exemption de taille retirée ; l'en-tête du composant cite une fonction et
  une liste de colonnes périmées.
- Étape 0 (MVP et LVP) : le badge de fin de match lit ses éliminations parfaites dans `medals_earned`, incomplète pour
  une partie des joueurs (30 lignes sur 769 en écart).

- Suivi de présence : une erreur de lecture du magasin de jetons est traitée comme un refus d'accord et efface l'état du suivi,
  avec un message faux ; désactiver sans effacer et journaliser la vraie cause.
- Suivi de présence : un retrait d'accord n'agit qu'au redémarrage suivant (écrit dans l'ADR 0038) ; le jeton continue de
  servir d'ici là.
- Suivi de présence : sans compte consentant, le journal dit « jetons expirés, se reconnecter » au lieu de dire que l'accord
  manque ; `EnsureWatcherAccessToken` ne revérifie pas l'accord lui-même.
- Bandeau « données en cours de mise à jour » : il ne couvre que la base occupée ; une autre erreur sur une page déjà chargée
  remplace toujours la page.
- En-têtes `Package scheduler` en double dans plusieurs fichiers du planificateur.
- Porte « profil suivi » écrite en quatre exemplaires (démarrage du suivi, authentification de l'API, rattrapage du coup
  d'envoi, artefacts de rejeu) plus l'accesseur de config : règle des deux copies dépassée, garde-rail manquant.
- Vérification rapide quand le jeu tourne : avec le suivi de présence actif, les deux détections lisent chacune l'historique
  (pas de double synchronisation) ; avec plusieurs comptes connectés, le premier par identifiant est pris.
- Recalculs : un match ancien rangé par le cycle d'un coéquipier, ou dont l'après-synchronisation a été sautée faute de verrou,
  reste sans marque de rejeu jusqu'au prochain recalcul complet ; le report d'un rejeu lit l'arriéré du titre entier, pas celui
  du joueur (2 h au plus).
- Pendant un rejeu complet des notes, une lecture attend environ 2 s en médiane (durée des rafales d'écriture) : sujet de
  réactivité à part.
- Budget d'attente d'une lecture : hérité par un travail détaché de la requête (`context.WithoutCancel`), il ne se renouvelle
  pas ; sites candidats dans le handler des médias manquants et le paquet de mise en commun des exécutions ; commentaire de
  l'emprunteur partagé de la synchronisation devenu faux dans ce cas.
- Création d'un profil sans jeton : relance un cycle de tous les profils, y compris sur le site hébergé.
- Rejeux 2D partagés : les faits de film restent sous le cache local, hors du dossier partagé (la republication depuis les
  faits n'est pas mutualisée) ; changer le réglage ne déplace pas le parc existant ; le réglage n'a pas d'écran.
- Places de l'Explorateur : 277 ms pour 10 000 matchs après allègement ; piste suivante si besoin : calcul du badge côté SQL ;
  la taille du lobby de la page Sessions (présents à la fin) diffère de celle de l'Explorateur (lignes du tableau du match).
- Page Sessions : l'état vide des rôles MVP et LVP ne dit pas la cause (film absent ou illisible) ; pas de garde qui lie la
  clé des rôles à la capacité de rejeu dans la page de détail.
- Décodeur : deux fenêtres de la cause de fin de vie exprimées en images (5 et 1) au lieu de millisecondes, tolérées par
  entrées datées côté LevelUp ; à convertir dans une prochaine version ; `deathsWithoutLife` vaut 1 et 2 sur deux témoins ;
  vitesse de la v1.8.0 non mesurée.
- `docs/ACKNOWLEDGMENTS.md` cite encore le décodeur v1.6.1.
- Films : `DownloadBlobLimite` pourrait aussi borner la lecture d'un morceau de film (taille annoncée plus une marge).
- Plan par mode : garde par positions jouées non fait (les positions rangées n'ont ni mode ni match) ; `-relief-seul` calcule
  aussi le plan par mode (journal superflu) ; la table des familles de mode est lue par le service et non par l'adaptateur
  sémantique.
- Brique des cartes : README (lien vers l'ancien dossier `libs/himap`, exemple `.relief.json`).
- Lint Go : plusieurs dizaines de constats anciens hors baseline apparaissent quand on lint des paquets entiers sans
  `--new-from-rev` (config, handlers, `cmd/levelup`, `service/replay3d`).
- Fins de ligne : plusieurs fichiers du dépôt et des briques sont en CRLF dans le dossier de travail du poste, ce qui fait
  échouer `gofmt -l` localement.
- Du journal (S.1) : le LUSR incrémental de Halo 5, le post-score de Halo 5 et les étapes d'après-import OpenSpartan s'exécutent
  sans le verrou du joueur.
- ADR 0052 : la table des catégories de médaille du détecteur cite un test d'empreinte qui n'existe pas.

Versées au backlog le 2026-12-07 (clôture documentaire) : toute cette section.

## 14. Journal d'exécution

- 2026-12-07 (suite, après la clôture) : messages du user du jour : « ok pour le menage, et tu peux faire les gestes »,
  mini-carte « variante a [...] plafonnée à 220px », bandeau « Option A », les deux choix par défaut validés (joueur du
  poste ; report d un rejeu des notes borné à 2 h), dossier commun des rejeux `D:\LevelUp\rejeux` validé. Fait par la
  session : ménage (56 dossiers de travail supprimés un par un, données recomptées après chacun, 23 branches fusionnées
  supprimées, caches de compilation des lots retirés) ; C.2 et C.3 codés, relus sur le diff et fusionnés ; étiquette
  `v0.1.2-levelup.1` posée sur le fork de la scène 3D et montée (le garde de fraîcheur web lit désormais le commit d une
  étiquette dans un commentaire du `replace`) ; `replay_artifacts_dir` réglé côté développement ; sauvegarde puis
  régénération des rejeux du poste (1 463 au schéma 129 en 20 min, 2 films vides non lus, 3 cartes hors catalogue), passes
  dérivées sans échec (équipement, armes des socles, véhicules, prises de drapeau, occupation du terrain, coup d envoi :
  6 matchs corrigés, rôles MVP et LVP : 1 462 écrits, 1 452 mesurés, 0 écart avec le badge), journal des morts depuis
  les films (1 462 matchs, 0 erreur, 36 min) ; accord de mise en commun du compte du suivi de présence lu en production
  (lecture seule, « granted »). Suite web complète verte après fusion (18 023 tests). Défaut trouvé par cette suite et
  corrigé avant toute poussée : le garde de fraîcheur de la scène refusait une étiquette. Découverte : les dépendances
  web du dépôt principal n avaient pas été réinstallées depuis la fusion de la 3D (22 fichiers de test en erreur de
  résolution, sans défaut du produit).

- 2026-12-07 : fusion dans `release/v8.3.0`. Première CI rouge sur trois jobs que les gates locaux du pilote ne
  rejouaient pas : Clippy de la coquille (lint récent sur deux lignes de test), test de bout en bout du lanceur de
  bureau (un état du serveur intercalé avant les réglages ; la coquille traite les deux à part, le test était trop
  strict), garde Playwright du rendu du rejeu (deux imports de valeur de plus, harnais complété). Trois correctifs de
  tests, aucun changement du produit ; CI verte ensuite. Leçon : avant une fusion qui touche la coquille ou le rejeu,
  rejouer aussi `make desktop-test`, le test `e2e_windows` du serveur et les deux specs de rasterisation.

- 2026-12-07 : vérification finale et clôture. Revue adversariale du diff cumulé (une ronde, contexte frais) : aucun
  P0 ; un P1 corrigé et testé (S.7, cycle en cours non vu sans suivi de présence) ; deux P2 corrigés (S.8, une
  empreinte plus récente n'est plus supprimée ; G.2, fonction sans lecteur retirée) ; deux P2 et les P3 au backlog.
  A.15, G.1, G.2 fusionnés et cochés (brique de l'API Halo v1.3.0 et décodeur v1.8.0 montés). Clôtures de piste
  cochées sur la clôture documentaire fusionnée (backlog, registre, gestes). T.11 : plan des temps forts clos, ses deux
  dernières cases statuées (fenêtre de rendu dédiée non requise ; tests des clips présents). C.2, C.3, G.3 et G.5
  passent en `[!]` : ils attendent le user (registre). Contrôle sur une copie des bases par le pilote : rejeux existants
  lus sans régénération ; rattrapage des rôles 1 456 matchs en 4 min, dernière tranche égale au badge sur 1 447
  matchs ; les cinq surfaces MVP et LVP vues à l'écran ; accueil en anglais sans reste français sur l'échantillon.
  Deux faux défauts écartés pendant ce contrôle (option `--replays-dir` donnée un niveau trop bas ; origine du port
  d'essai non admise, d'où des écritures refusées). Découverte versée au backlog : nom illisible en thème clair quand
  l'image de la plaque manque. Tableau des preuves : `.ai/annexes_backlog_1206/verification_finale.md`.

- 2026-12-07 : S.1 à S.8, M.3 à M.8, K.4, K.5, K.7, G.4 et F10 cochés. Tests rejoués par le pilote sur la branche
  intégrée : suite Go complète, intégration (sync, base, scheduler, serveur, auth), gardes d architecture, typage
  et gardes web ; 17 743 tests web verts après les six fusions. Publiés par le pilote, CI verte, tag et release :
  brique des cartes v1.6.0, décodeur v1.8.0 (schéma 129, aucune révision de couche), brique de l API Halo v1.3.0.
  S.4 : cinq points, quatre corrigés, la mise en file des après-synchronisations non retenue sur mesure (249 s en
  parallèle, 240 s en file, lectures identiques) ; notes identiques avant et après sur quatre joueurs ; borne de
  report d un rejeu fixée à 2 h par l agent. S.7 : « joueur du poste » défini par l agent (compte connecté à
  jeton valide et profil suivi sur un titre à client PC, premier par xuid), soumis au user. S.2 : contournement par
  l authentification du suivi depuis l administration corrigé après relecture. M.8 : lecture des places allégée
  sur mesure (403 ms puis 277 ms pour 10 000 matchs, résultat identique). K.5 : garde par positions jouées [!]
  (positions sans mode ni match). Trois échecs trouvés par le pilote après fusion et corrigés : parité du fond de
  carte servi (planModes déclaré non servi), xuids de tests hors registre fictif, conflit du catalogue de messages.
  Écart du pilote : la résolution de ce conflit a été validée sans les contrôles d avant validation, rejoués à la
  main ensuite (format, secrets). Maquettes C.2 et C.3 publiées au user, chaque état ouvert avant publication.

- 2026-12-06 : T.5, T.8, T.9 (miniature animée des clips, démo sans clips, ADR 0052 et crédit csstat) et M.2 avec son socle
  web (contrat des six surfaces MVP et LVP, jeton de rôle « aucun », légende, clés de texte) fusionnés et cochés sur tests
  rejoués par le pilote (imports, typage, 892 tests de gardes et d API, paquets Go, contrat, intégration de la base,
  gardes d architecture). M.2 : dénominateur des parts = temps classé ; taille du lobby corrigée (un fantôme compté).
  S.1 : cinq retouches de relecture sur six faites, la sixième (délai fixe de deux tests d équité) acceptée telle
  quelle par le pilote. Relecture de S.2 : un contournement (authentification du suivi depuis l administration sans
  accord) renvoyé en correction ; quatre constats mineurs à verser au backlog.

- 2026-12-06 : K.6 et C.5 (points d'apparition au sidecar, goutte orientée) et D lot 2 (D.5, D.6, D.9 à D.12, D.16,
  D.17) fusionnés et cochés sur tests rejoués (web, paquets Go, contrat, gardes d'architecture). C.5 : apparitions
  orientées 0,7 % puis 98,0 % sur 12 matchs de cartes Forge, 0,8 % puis 78,8 % sur 6 matchs sans points ; les 20
  variantes natives du poste étaient des fichiers vides. D.11 : dix usages, pas onze. D.16 : le défi vu le 3 décembre
  est un texte libre, non traduisible ; le correctif traduit les arcs du coach. Conflit d'import résolu par le pilote
  dans `ClipActionBar.tsx` (T.7 et D.11).
  Plan par mode : K.5a (brique des fichiers du jeu : type d'objet nommé, règle d'apparition par mode, fermants, 18 noms
  d'étiquettes ; trois noms sans source écrite retirés par décision du pilote) **publié en v1.4.0** (demande de fusion,
  CI verte après un constat de lint corrigé, tag et release GitHub posés par le pilote, D-16). K.5b : 35 fichiers de
  variante natifs rapatriés hors dépôt par `mapnav-fetch` (requêtes anonymes, aucun jeton). K.5c : découpage par
  famille dans la brique des cartes (`CalculePlanParMode`), branche `feat/v1.6.0` poussée, `require` monté à la v1.4.0 ;
  seule l'Infection change des passages ; Live Fire 38,7 m² retirés hors Infection (accord avec la recherche), Streets
  55,0 m² (recherche : 70,4) ; une carte Forge refusée par le garde-fou de 25 %. Restent K.5d, K.5e, K.4, K.7.
  S.1 : relecture indépendante, aucun P0 ni P1 ; six retouches mineures demandées avant fusion. Découvertes : match
  ancien inséré pendant un rejeu des notes resté sans note (versé à S.4) ; LUSR incrémental de Halo 5, post-score
  Halo 5 et étapes d'après-import OpenSpartan sans verrou du joueur (backlog à la clôture). T lot 2 (T.5, T.8, T.9) et
  M.2w fusionnés, vérification en cours. M.2 : contrat des six surfaces rendu, retouches demandées (taille du lobby
  égale au tableau, test de handler des Tendances, quatre constats de lint de R.4 et R.5).
- 2026-12-06 : **décision du user sur K.2** (messages du 2026-12-06, planche avant/après de The Pit, Isolation et
  Outlook vue) : les fonds Rendu des cartes Forge restent tels qu'ils sont publiés, aucune recuisson pour l'échelle des
  objets ; le Plan, jugé bien meilleur, reste la référence, et le user verra plus tard s'il retire ces fonds. La
  correction reste dans la brique (géométrie juste, brique publique). Conséquence sur G.5 : la recuisson ne reprend pas
  le Rendu des cartes Forge pour K.2 ; ce que G.5 recuit se décide carte par carte avec le user, comme prévu.
- 2026-12-06 : brique des cartes, K.1 à K.3 commités sur `feat/v1.6.0` du dépôt dédié (worktree à côté, rien poussé ;
  dossier relu par le pilote, gates rapportés verts, à rejouer avant le tag en K.7). K.1 : sonde de lumière et coupe de
  maillage ne sont plus des volumes de mort (elles étaient dessinées, l'annexe disait le contraire) ; calage identique
  au pixel sur les cinq cartes ; bornage refusé quand il laisse une ancre dehors. K.2 : objets Forge à leur échelle,
  point de pose et objets télescopiques repris du contributeur du rejeu 3D (crédité) ; calage et Plan inchangés, Rendu
  et Relief changés sur 21 à 54 % des pixels des trois témoins ; planche avant/après hors dépôt, à montrer au user
  (toits d'Outlook). K.3 : `lines.treads` et `lines.under`, facultatifs, schéma inchangé ; seuils à juger à l'écran
  après K.4. À faire à la montée (G.4, G.5) : retirer `rogneAuxVolumesDeMort` des cinq cartes, une seule recuisson,
  réglages par carte à revoir. M.2 ouvert (Opus).
- 2026-12-06 : fichiers du rejeu 3D (R.1 à R.6), temps forts lot 1 (T.1 à T.4, T.6, T.7, T.10) et socle MVP et LVP
  (M.1a à M.1c) fusionnés. R : le build du web est « hébergé » par défaut, le bureau pose `LEVELUP_WEB_TARGET=desktop`
  (installeur, script de développement, publication : les trois chemins relus par le pilote) ; R.6, défaut confirmé et
  corrigé. T : relecture indépendante de T.1, T.2, T.10, contrats tenus ; un défaut visible corrigé avant fusion (un
  moment écarté revient quand un clip vivant le porte), colonne `source` sans lecteur retirée, nom du votant normalisé
  des deux côtés. Restes statués : T.2, lecture des rejets par la vérité terrain `[!]`, et T.7, bombe et crâne `[!]` :
  au backlog sur décision du user du 2026-12-06 ; T.7, plafond de 45 s `[~]` (règle des 20 s). M.1 : sur 30 matchs avec
  film la dernière tranche égale le badge ; décision du pilote : cumuls du film plafonnés par le tableau final (score
  personnel excepté, il peut reculer) ; révision des dérivations non montée (régénération du parc en G.3 et commande
  `backfill-role-timeline`). Plancher des migrations relevé à 250 par le pilote après les deux fusions. Gardes web
  `xuidMeta`, `squadCompositionPicker` et `fragClass.colorSource` en échec par délai sous charge, verts rejoués seuls
  (D.9 en cours). Ouverts : brique des cartes K.1 à K.3 (Opus), K.6 puis C.5, D lot 2, S.1.
- 2026-12-06 : justesse A.3 (ami au jeu planté) coché sur tests rejoués après fusion (services, analyse, domaine,
  contrat, intégration `platform/duckdb`, gardes d'architecture verts). Relecture indépendante : un P1 réel (seuil du
  radar tiré des lignes lues) corrigé avant fusion. Choix du pilote : la règle s'applique aussi au joueur principal ;
  A.4 s'étend à Coordination, Emprise et Formes. Témoins non rejoués après le correctif du radar. Rejeu lot 2 fusionné
  (C.7, C.8, C.11, C.12). Restes statués : C.8, clé du cache par match et qualité, pas par carte `[!]` (le cache du
  paquet de scène est par match, une clé par carte demande de modifier le fork) ; C.11, clignotement résiduel des noms
  `[!]` (non reproductible sans écran, versé aux vérifications à l'écran) ; C.12, `ReplayCanvas.tsx` à 584 lignes
  brutes, 437 lignes de code, seuil du lint tenu, accepté par le pilote ; colonne F/M/A et armes absentes en grande
  équipe : voulu (forme `mini`, test) ; piste « Temps forts » absente en Grand combat : tient au fichier de temps forts
  du match, non reproduit sans données, versé aux vérifications à l'écran. Le serveur ne sert plus le vecteur `plan`
  du sidecar (ADR 0048 amendé, `CLAUDE.md` corrigé). Agents du rejeu lot 2 et des temps forts lot 1 arrêtés sans compte
  rendu puis relancés. Piste S ouverte (S.1a, S.1b, Opus).
- 2026-12-06 : bureau lot 2 (B.3 à B.8) et justesse lot 2 (A.6 à A.8, A.10 à A.14) fusionnés, relus, rejoués sur
  l'intégration (`make desktop-test`, paquets Go touchés, `sync` en 254 s avec délai long, contrat, gardes web et page du
  match 1 645 tests, typage, imports). Conflit de fusion dans `service/clips/receive_test.go` (deux tests ajoutés au
  même endroit) résolu en gardant les deux. A.6 : façade `match-replay/matchPageAntagonists` et une exception d'import
  datée (décision du pilote). A.7 : 80 % et moins de 20 Go, 90 % et moins de 10 Go (seuils retenus par le pilote).
  B.7 : cause sur le poste déduite. À l'écran en fin de plan : menu, bulle, pastilles, notification « Clip prêt »,
  barre de défilement, installeur. Lancés : M.1a à M.1c (Opus), temps forts lot 1 (Sonnet), rejeu lot 2 (Sonnet).
- 2026-12-06 : F11 fusionné dans `feat/v1.8.0` (relu, compilé, seul rouge : la référence figée de forme). Le calque de
  score n'était pas absent : ses courbes d'équipe sortaient sans camp à égalité de score quand un camp compte un bot
  ou un joueur non identifié, ce qui masque la bannière ; 28 rejeux sur 1 457, dont 22 en Grand combat. Le camp se lit
  dans l'entrée de la ligne d'équipe (`teamIdentity` gagne la valeur `entry`) : 20 rejeux sur 28 retrouvent leur camp ;
  restent 6 films anciens et 2 matchs chacun pour soi. Format des faits inchangé. C.9 `[~]` : couvert par F11, visible
  après G.3. Colonne F / M / A, armes et piste des temps forts absentes sur ce match : item C.9b, lot 2 du rejeu.
  Justesse lot 2 revenue (A.7, A.8, A.10 à A.14 écrits ; seuils de disque 20 Go et 10 Go retenus par le pilote) ; A.6
  renvoyé à l'agent : une façade côté rejeu et une seule exception d'import datée (décision du pilote).
  À faire en F10 : numéro de schéma et chronique pour `entry`.
- 2026-12-06 : bureau lot 1 fusionné (B.2 état du serveur publié à la coquille, B.1 la croix décharge la page), relu,
  `make desktop-test` et tests du serveur rejoués verts sur l'intégration ; ADR 0045 amendé deux fois. Réglage « fermer
  dans la zone de notification » coupé : la croix quitte, comme avant. À l'écran en fin de plan : mémoire libérée,
  retour sur la dernière page, session gardée, taille rendue, clip rendu fenêtre cachée. Lot 2 lancé (B.3 à B.8).
- 2026-12-06 : fusions dans l'intégration, relues et rejouées par le pilote (gardes du front 827 tests, typage,
  tests Go ciblés) : justesse lot 1 (A.1, A.2, A.4, A.9 ; A.5 attend la fin des tests d'intégration), retouches web
  lot 1 (D.1 à D.4, D.7, D.8, D.13 à D.15), rejeu lot 1 (C.1, C.4, C.6).
  - A.4 : 84 camps sur 4 119 avaient un fantôme compté ; aucune note enregistrée ne change, pas de révision.
  - A.6 : non fait au lot 1 (l'équipe d'un bot n'est connue que du rejeu) ; repris au lot 2, la page réutilise le
    calcul du rejeu.
  - D.8 : l'étape de synchronisation initiale est GARDÉE, elle est atteinte (`profile_ready_no_sync`), l'étape 0
    se trompait ; un test de bout en bout périmé supprimé (`match-view-combat.spec.ts`).
  - C.1 : exports identiques avant et après (empreintes en témoins) ; mini-carte 3D à vérifier à l'écran.
  - C.9 : pas de correctif web, le document du match n'a pas de calque de score ; item ouvert au décodeur (F11,
    agent Opus, branche `bl06/score`). C.9 se coche avec F11.
  - C.10 `[!]` : le nouveau fond s'affiche en 16 à 32 ms, aucun délai posé à la main ; 0,3 s au premier étage
    (calcul gardé ensuite) ; lenteur non reproduite, carte tournée non mesurée ; à revoir aux vérifications à l'écran.
  - Écart de consigne : l'agent Haiku des retouches web a lancé la suite vitest complète (verte, 17 677 tests).
  Lancés : bureau B.2 puis B.1 (Opus), A.3 (Opus), justesse lot 2 (Sonnet, A.6 à A.8, A.10 à A.14), F11 (Opus).
- 2026-12-06 : décodeur, sous-piste vies fusionnée (F2, F3) ; F6a relancé en branchement (agent Sonnet) ; 0.10 confié à
  un agent Haiku ; 0.9 en cours par le pilote (serveur sur copie des bases, port 8137, sans jetons, chemins des
  réglages vers des dossiers vides).
- 2026-12-06 : étape 0, items 0.1 à 0.8 clos (rapports en annexe, corrections du plan en section 4). Vague 1 ouverte,
  quatre agents Opus : découpes Go (E0.1, E0.2, E0.4), découpe de l'Explorateur (E0.3), décodeur sous-piste drapeau
  (F5b, F5, F4), décodeur sous-piste vies (F2, F3). Les items 0.9 (mesures au navigateur) et 0.10 (backlog) ne
  conditionnent que la piste C et la tenue du backlog : ils passent dès qu'une place se libère, avant l'ouverture de
  la piste C. Dépôt du décodeur cloné à côté du dépôt, branche `feat/v1.8.0`. En attente du user pour M.1a : règle des
  trois colonnes sans cumul exact, sort du joueur parti.
- 2026-12-06 : go du user (plan, coût, commit, tags par le pilote). Worktree d'intégration créé. Étape 0 ouverte :
  quatre instructions sur pièces en parallèle (confirmations ; goutte et temps forts ; plan de code MVP et LVP ; verrou
  et fonds de carte). Ce fichier, dans le worktree d'intégration, fait foi pour l'avancement.
- 2026-12-06 : plan écrit. Relectures préalables (quatre agents Sonnet, lecture seule) : MVP et LVP non livré hors
  définition de fin de match ; temps forts et clips livrés avec six oublis ; aucun chantier de la section 4 livré ;
  cinq entrées du backlog déjà corrigées.
