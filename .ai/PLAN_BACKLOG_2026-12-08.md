# PLAN — Backlog du 8 décembre (2026-12-08)

Statut : **écrit le 2026-12-08 à la demande du user** (« Pour les sections 1, 2, 3 : tu me fais tout sauf les points 1, 10 [...]
Fais un plan pour tout ça, tu penses dès le début à orchestrer avec Sonnet et Haiku, tu feras des vérifications par lot »).
Relu contre la grille `plan-review` et son complément `levelup-plan`. **GO DONNÉ par le user le 2026-12-08 (« ok go avec
tes recos ») : toutes les décisions marquées PROPOSÉ sont validées telles quelles, coût annoncé compris (section 2).**

Contrat d'exécution : skill `plan-execution`, complément `levelup-plan`. Statuts : `[x]` fait, `[~]` couvert ailleurs
(référence), `[!]` non traité (motif écrit et prouvé). Aucune case vide à la clôture. Ordre strict dans une piste ; un item
est clos quand son gate est passé, lu en entier, et son résultat écrit sous sa ligne. Zéro correctif hors périmètre :
section 9.

Modèles, entre parenthèses après chaque item : **H** Haiku (mécanique), **S** Sonnet (défaut), **F** Fable (étape 0 et
revue finale), **P** le pilote (mesure, relecture sur pièces, geste sur le poste). Aucun Opus prévu. Effort : rapide,
moyen, lourd.

Les numéros `n°` renvoient à la liste numérotée remise au user le 2026-12-08 (titres du backlog entre crochets).

## 0. Objectif et critère de succès

Traiter les sections 1 à 3 du backlog, sauf les n° 1 (fonds Satellite) et 10 (bombe et crâne), plus le n° 51 de la
section 4, et trancher les entrées que le user a mises « à évaluer ».

Critère : chaque entrée du périmètre sort du backlog, corrigée, fermée par une décision écrite ici, ou portée au registre
des reports avec une preuve ; chaque lot a passé ses gates et sa vérification par le pilote ; CI de `release/v8.3.0`
verte après la fusion ; chaque changement visible a sa ligne dans l'artefact des vérifications.

## 1. Décisions

- **D-1 — périmètre (user, 2026-12-08).** Sections 1, 2 et 3 sauf n° 1 et n° 10 ; section 4 : n° 51 seulement.
- **D-2 — hors plan.** N° 1, n° 10 ; section 4 hors n° 51 (n° 45 à 49) ; section « précision » ; idées du coach ; n° 27
  (`[films] DownloadBlobLimite`), qui reste au backlog (« bien mais vraiment pas prioritaire »).
- **D-3 — retirée sans traitement (user).** N° 38, clips vidéo sur le site hébergé.
- **D-4 — n° 50, plan par mode : fermée (user : « le 50 est fait »).** Vérifié le 2026-12-08 : le point (2) est fait (l'aide
  de l'option dit qu'elle ne sert pas `-relief-seul`) ; (1) la garde par positions jouées et (3) la lecture de la table des
  familles par le service ne sont pas faits. PROPOSÉ : fermer quand même. (1) est impossible tant que les positions rangées
  n'ont ni mode ni match, et (3) ne fait que changer l'endroit où la table est lue, sans effet à l'écran.
- **D-5 — n° 22, attente de 2 s pendant un rejeu complet des notes : fermée** (user : « superflu et rare » ; le rejeu complet
  ne tourne qu'au démarrage, quand la révision des notes change).
- **D-6 — n° 24, profil créé sans jeton : PROPOSÉ fermer.** Vérifié : le seul chemin est `POST /setup/players`, puis
  `playerdirectory.relaunchCycle` (`internal/service/playerdirectory/onboard.go`). Sur le site hébergé, seul un admin peut
  créer un profil sans jeton ; l'effet est un cycle avancé, qui n'écrit rien quand il n'y a rien de neuf. Aucun risque sur
  les données.
- **D-7 — n° 16, rejeux 2D partagés : PROPOSÉ garder la fonction et fermer l'entrée.** Vérifié : elle sert sur le poste
  (`app_settings.json` : `replay_artifacts_dir` = `D:\LevelUp\rejeux`, commun au serveur de dev et au bureau). Les trois
  limites n'ont pas d'effet visible : un serveur sans faits relit le film (plus lent, même résultat) ; le parc a déjà été
  déplacé ; le réglage ne se pose qu'une fois par poste.
- **D-8 — n° 39, répliques des Spartans : PROPOSÉ réduire l'entrée.** Vérifié : affichage et voix françaises livrés
  (`static/sounds/halo_infinite/repliques/fr/`, 519 fichiers), aucune voix anglaise. L'entrée ne garde que les voix
  anglaises attendues du contributeur (section 2) ; le contrôle à l'écran et à l'oreille devient une ligne de l'artefact
  des vérifications ; la mesure de mémoire est faite au pilote (item P.3).
- **D-9 — n° 40, 42, 43 (décodeur) : tranchés par l'étape 0.** N° 40 : retirée si la mesure sur tout le parc confirme
  6 lancers ou moins (règle du user). N° 42 : traitée dans la piste F seulement si l'étape 0 montre qu'un lecteur de
  LevelUp ou le chantier « lecture par arme » dépend de la victime d'une touche ; sinon portée au chantier précision. N° 43 :
  retirée si les deux films sont isolés sur le parc des films à drapeau ; sinon traitée dans F. Chaque verdict est soumis
  au user avant la piste F.
- **D-10 — n° 14, clips quand la fenêtre est fermée : PROPOSÉ garder le comportement actuel** (D-12 du plan du
  6 décembre : le clip en cours se termine, la file reprend à l'ouverture suivante, rien ne se perd) et fermer l'entrée sans
  code. Alternative : terminer toute la file, fenêtre cachée.
- **D-11 — n° 6, bandeau « Données en cours de mise à jour » : PROPOSÉ.** Une erreur passagère de rechargement (réseau,
  délai dépassé, erreur serveur 5xx, base occupée) garde la page avec le bandeau ; 401, 403 et 404 remplacent la page.
- **D-12 — n° 9, taille du lobby : PROPOSÉ** une seule définition, « joueurs du match » = les lignes du tableau du match
  (bots compris, partants compris), utilisée par Sessions comme par l'Explorateur.
- **D-13 — n° 25, « joueur du poste » : PROPOSÉ** confirmer la définition de S.7 (compte connecté, à jeton valide, avec un
  profil suivi sur un titre qui a un client PC). Avec plusieurs comptes : celui dont la présence dit que Halo tourne quand le
  suivi de présence est actif, sinon le premier par identifiant ; le journal nomme le compte pris. L'historique n'est lu
  qu'une fois par cycle.
- **D-14 — n° 19, retrait d'accord** : l'accord est relu à chaque rafraîchissement du jeton du suivi ; amendement de
  l'ADR 0038 dans le même lot.
- **D-15 — n° 33, constats de lint anciens** : corrigés paquet par paquet ; un constat ne va à la baseline, datée, que si
  sa correction changerait un comportement (motif écrit).
- **D-16 — n° 35, fins de ligne** : `.gitattributes` qui fixe `eol=lf` sur les sources de LevelUp ; les deux briques que ce
  plan touche (décodeur, images de carte) reçoivent le même fichier dans leur PR ; les deux autres au prochain passage.
- **D-17 — n° 36, CLI duckdb** : installée sur le poste par le pilote, version 1.5.6 exactement (celle que le serveur
  embarque : un client plus récent pourrait réécrire le format d'un fichier ouvert en écriture). La consigne de
  `CLAUDE.md` gagne la version.
- **D-18 — n° 15, cache de la carte 3D par carte** : modifié dans le fork public `JGtm/installation-08`, branche
  `integration/levelup` ; étiquette `v0.1.2-levelup.2` posée par le pilote ; `replace` monté dans `apps/go-api/go.mod` ;
  PR proposée au contributeur ensuite.
- **D-19 — n° 8, éliminations parfaites du badge** : lues dans les faits du film quand ils sont lisibles, dans
  `medals_earned` sinon. Si la mesure de l'étape 0 ne change aucun rôle MVP ou LVP sur le parc, l'item se ferme en `[!]`
  avec la mesure.
- **D-20 — n° 12, moment écarté qui revient** : un rejet s'applique à tout moment dont l'acte d'ancrage tombe dans la
  fenêtre du moment rejeté ; la fenêtre est rangée avec le rejet (append-only, comme le vote « nul »).
- **D-21 — n° 11, rejets vers le calibrage** : la table de correspondance (identifiant anonyme vers match réel) vit hors
  dépôt, sous `data/` par `PathResolver` ; une commande verse les rejets au fichier de calibrage comme négatifs anonymisés.
  Aucun identifiant réel dans un fichier versionné.
- **D-22 — n° 13, table des médailles** : un test fige l'empreinte de la table avec `highlights.Revision` ; changer la table
  sans monter la révision fait échouer le test. Le commentaire est corrigé.
- **D-23 — décodeur : une seule version** pour les n° 41, 44 et ceux que l'étape 0 garde (D-9), ouverte après la fusion du
  chantier `feat/decodeur-v192` (autre session, v1.9.2 et suite v1.9.3) dans la release, sur son code. Gates de la brique :
  `replay-equiv` refigé et attribué écart par écart, perte au gate du corpus = bloquant, notes de version qui disent chaque
  changement de sortie, release GitHub au tag. Régénération du parc une fois, sur go du user donné à ce moment-là.
- **D-24 — n° 4, 5 et 17 : aucun code.** Une ligne chacun dans l'artefact des vérifications ; l'entrée se ferme sur le
  constat du user.

- **D-25 (pilote, 2026-12-08, sur la mesure R.0)** : le plafond du cache de la scène (512 Mio) ne change pas ; le relever
  coûterait 2 à 2,5 fois sa valeur en mémoire. La clé par carte profite aux 51 cartes Forge et aux cartes natives qui tiennent
  (9 sur 16 en fichier, moins une fois les bibliothèques déduites) ; les autres restent évincées à la fermeture, comme
  aujourd'hui. Le gardien de session de LevelUp passe aussi à « carte|qualité », sans quoi la clé du fork est sans effet.

- **D-26 (pilote, 2026-12-08)** : `highlights.Revision` ne monte pas pour T.2. La règle de fenêtre ne sert qu'après une
  prochaine montée de révision, et c'est cette montée qui écrira l'ancre (`anchor_frame`) dans les fichiers ; monter
  maintenant recalculerait tout le parc pour rien.

## 2. Orchestration et coût

- **Pilote** : cette session. Il ne code pas. Il écrit chaque brief, relit chaque compte rendu sur pièces (fichier rouvert,
  commande rejouée), vérifie la tête du worktree avant de fusionner, et lit la CI après chaque poussée.
- **Branches** : intégration `feat/backlog-2026-12-08` depuis `release/v8.3.0`, worktree
  `C:\Users\Guillaume\Downloads\Scripts\LevelUp-wt-bl08`. Une branche `bl08/<piste>` et un worktree
  `LevelUp-wt-bl08-<piste>` par agent qui écrit, sous `Downloads\Scripts`, jamais sous `C:\t`. Branche d'agent supprimée dès
  sa fusion dans l'intégration.
- **Quatre agents au plus à la fois**, tous dépôts confondus. Aucun agent ne pousse, n'ouvre de navigateur, ne lance de
  serveur sur les données réelles, ni ne cuit de rejeu.
- **Chemin critique** : étape 0, puis piste A (synchronisation et suivi, la plus risquée et la plus longue). La piste F
  attend une ressource externe (fin du chantier v1.9.2) : elle ne bloque pas la fusion des autres pistes.
- **Vagues** :

  | Vague | Ouvertes | Dépend de |
  |---|---|---|
  | 0 | Étape 0 (F, lecture seule) | rien |
  | 1 | A lot 1, W lot 1, T, D-mécanique | étape 0 |
  | 2 | A suite, W suite, M, R | lots précédents clos un à un |
  | 3 | D-suite, D.6 lint (après A et W), B | A et W fusionnées |
  | 4 | F (décodeur), régénération | fusion de `feat/decodeur-v192`, verdicts D-9 |
  | 5 | Vérification finale, revue Fable, clôture | tout |

- **Coût annoncé** (ordre de grandeur, à valider avec le go) : environ 25 lancements d'agents : 2 Fable (étape 0, revue
  finale), environ 18 Sonnet (dont 6 relecteurs de lot), 4 Haiku. Postes lourds : piste A, piste F, piste R (fork de la
  scène 3D).
- **Caches de compilation** : `GOCACHE=%LOCALAPPDATA%\go-build-bl08-<piste>` (et `GOLANGCI_LINT_CACHE` de même nom), retirés
  à la clôture de la piste par `powershell -File scripts/disk-hygiene.ps1 -Lot bl08-<piste> -Apply`.

## 3. Gates communs et vérification par lot

Un item n'est coché que sur la sortie lue en entier de ses commandes.

- **Go** : `cd apps/go-api && go test ./<paquets touchés>/...` ; `go test -timeout 40m ./internal/archlint/...` ;
  `make go-api-lint`. Avec `-tags=integration` dès que `persist`, `sync`, `migration` ou `auth` sont touchés.
- **Web** : `npx vitest run <dossiers touchés> --maxWorkers=2` ; `make check-types` ;
  `node tools/lint-cross-feature-imports.mjs` ; aucun processus vitest vivant à la fin de l'agent.
- **Contrat** : un champ de réponse ajouté ou retiré passe par `make generate-types`, diff de `generated.ts` relu.
- **Témoins avant/après** : les items marqués « témoins » capturent leurs sorties à l'étape 0, dans
  `.ai/annexes_backlog_1208/temoins/<item>/`, et les comparent après ; un écart non expliqué bloque l'item.
- **Vérification par lot (pilote, à la fin de chaque lot, avant sa fusion dans l'intégration)** : tête du worktree = la
  branche ; diff relu ; gates du lot rejoués par le pilote ; gardes globaux (`npx vitest run guard --maxWorkers=4`,
  `go test ./internal/archlint/... ./contracttest/...`) ; liste des tests supprimés contre la référence ; résultat écrit
  sous l'item.
- **Revue adversariale par lot** (Sonnet, une ronde, contexte frais, skills `adversarial-review` et `levelup-revue`) pour
  A.1, A.2, A.4, T.2 et R.1 (verrou, consentement, écriture des notes, rejets, scène 3D). P0 et P1 corrigés avec test,
  P2 au backlog.
- **Rejeu ou coquille touchés** (R.1) : `make desktop-test`, le test `e2e_windows` du serveur et les specs de
  rasterisation du rejeu, avant la fusion.
- **Avant la poussée de l'intégration (pilote)** : `npx vitest run` complet une fois ;
  `cd apps/go-api && go test -tags=integration ./...` ; puis `gh run list --branch release/v8.3.0 --workflow CI --limit 1`.
  `make gate-push` : jamais ici, une fois avant `main`.

## 4. Étape 0 — instruction sur pièces (F, lecture seule)

Un agent Fable, sur un worktree propre de la release, sans écriture hors de `.ai/annexes_backlog_1208/`.

- [x] **0.1 (F)** Rouvrir chaque entrée du périmètre et confirmer sur le code que le constat tient encore ; une entrée déjà
  traitée passe en `[~]` avec la référence.
- [x] **0.2 (F)** Témoins avant pour D.4 (n° 29), W.6 (n° 30), A.6 (n° 32), D.6 (n° 33) : sorties des tests et des rendus
  concernés, liste des constats de lint par paquet.
- [x] **0.3 (F)** N° 40 : compter sur tout le parc des rejeux les gestes sans joueur, par type et par film, un document à la
  fois (jamais en parallèle : mémoire vive).
- [x] **0.4 (F)** N° 43 : nombre de films à drapeau du parc, nombre où les portages du sync et du document s'écartent, taille
  des écarts.
- [x] **0.5 (F)** N° 42 : lecteurs de la victime d'une touche dans LevelUp (règle 18) et dans le chantier « lecture par
  arme » (`.ai/ETAT_LECTURE_PAR_ARME_2026-12-08.md`, branche `feat/decodeur-v192`) ; le chantier précision le résout-il ?
- [x] **0.6 (F)** N° 8 : sur le parc, nombre de rôles MVP ou LVP qui changent si les éliminations parfaites viennent du
  film.
- [x] **0.7 (F)** N° 34 : durée de `go test ./internal/archlint/...` au repos, test par test (les cinq plus lents).
- [x] **0.8 (F)** N° 15 : dans le fork de la scène, où se forme la clé du cache et ce que coûte une clé par carte.
- [x] **0.9 (P)** Plan corrigé selon les résultats ; verdicts D-9 soumis au user.

### Résultats de l'étape 0 et corrections du plan (2026-12-08)

Rapport : `.ai/annexes_backlog_1208/etape0.md` (témoins sous `temoins/`). Contrôles du pilote sur pièces : `.gitattributes`
de LevelUp porte `* text=auto eol=lf` ; `(*AppConfig).TrackedProfileGate()` existe
(`internal/config/config_tracked_profile_gate.go:13`) ; le tableau de l'Explorateur est un `useReactTable`
(`ExplorerMatchesTable.hooks.ts`).

- **Verdicts D-9** : les trois entrées restent à traiter dans F. N° 40 : 1 848 gestes sans joueur sur 357 des 1 463 films
  (loin des 6 de la règle) ; n° 42 : trois lecteurs de production lisent la victime d'une touche, le chantier précision ne la
  résout pas ; n° 43 : 236 films à drapeau, 10 gardent un écart inexpliqué de 3 à 100 s.
- **D-19** : 709 lignes en écart sur 14 146 (323 matchs), 7 matchs changeraient de MVP (5) ou de LVP (2) : M.1 se fait.
- **Corrections** reportées sous les items concernés (A.1, A.3, A.6, W.1, W.3, T.2, R.1, D.3, D.4, D.5, D.6, D.8).

## 5. Pistes LevelUp

### Piste A — synchronisation, suivi de présence, lectures (Go ; `-tags=integration` ; un worktree, lots en série)

- [x] **A.1 (S, revue)** N° 21 `[sync/verrou]` : le LUSR incrémental de Halo 5, le post-score de Halo 5 et l'après-import
  OpenSpartan prennent `AcquirePlayerWriterTimeout`, par rafales courtes comme le recalcul des notes. Test qui prouve le
  verrou tenu pendant l'écriture. Moyen. Étape 0 : le recalcul LUSR de l'après-import tient déjà le verrou ; restent quatre
  étapes de l'après-import et le crochet de Halo 5, dont le réseau se fait hors du verrou (étape0.md, n° 21).
- [x] **A.2 (S, revue)** N° 18, 19, 20 `[suivi de présence]` : une erreur de lecture du magasin de jetons désactive le suivi
  sans effacer son état et journalise la vraie cause ; l'accord est relu à chaque rafraîchissement du jeton (D-14, ADR 0038
  amendée) ; message distinct « accord manquant » et revérification dans `EnsureWatcherAccessToken`. Un test par cas. Moyen.
- [x] **A.3 (S)** N° 23 `[lecture/serveur]` : budget d'attente neuf à l'entrée d'un travail détaché de la requête
  (handler des médias manquants, mise en commun des exécutions) ; commentaire de l'emprunteur partagé corrigé. Moyen
  (étape 0 : une dizaine de sites détachés, liste triée dans étape0.md, n° 23).
- [x] **A.4 (S, revue)** N° 26 `[sync/recalculs]` : marque de rejeu des notes posée à l'insertion d'un match ancien ; le
  report d'un rejeu lit l'arriéré du joueur seul. Moyen.
- [x] **A.5 (S)** N° 25 `[sync/bureau]` : historique lu une fois par cycle ; choix du compte selon D-13, nommé au journal.
  Moyen.
- [x] **A.6 (S, témoins)** N° 32 `[garde-rails]` : les quatre portes « profil suivi » passent par le helper canonique
  (`domain.ProfileGate`), garde-rail qui interdit l'ancien littéral (règle 6). Moyen. Étape 0 : le helper existe déjà,
  `(*AppConfig).TrackedProfileGate()` ; quatre copies à y passer.
- [x] **A.7 (H)** Backlog : entrées de la piste retirées, ligne dans « Récemment complété ».
  Fait le 2026-12-08 : cinq entrées retirées, répliques réduites, une ligne « Récemment complété » ; sections recomptées sur les titres : 34, 1, 5, 6.

### Piste W — web (Sonnet ; trois lots)

- [x] **W.1 (S)** Lot 1. N° 2 `[accueil/thème clair]` : couleur de repli sous l'image de la plaque (jetons, skill
  `color-tokens`) ; n° 3 `[match/rejeu]` : antagonistes du panneau de détail avec les bots ; n° 7 `[sessions/MVP]` : deux
  textes d'état vide selon la cause (film absent, film illisible), dans chaque langue, et un garde qui lie la clé des rôles
  à la capacité de rejeu. Lourd (étape 0 : la cause n'est pas servie, champ de contrat et `make generate-types` ; le
  fond synthétisé sans image pose le même défaut que l'image qui échoue, les deux cas sont couverts).
- [x] **W.2 (S)** Lot 2. N° 6 : règle D-11 ; n° 9 : règle D-12, côté serveur si la taille y est calculée. Moyen.
- [x] **W.3 (H)** N° 30 `[web/explorateur]` : deux commentaires corrigés (`apps/web/eslint.config.js`, en-tête du
  composant). La migration du tri vers `useColumnSort` passe en `[!]` : le tableau est déjà un TanStack Table complet, tri
  client et serveur, que `useColumnSort` ne sait pas servir (étape0.md, n° 30). Rapide.
- [x] **W.4 (H)** Backlog de la piste.

### Piste T — temps forts et clips (Sonnet)

- [x] **T.1 (S)** N° 13 : test d'empreinte de la table des médailles lié à `highlights.Revision` (D-22) ; commentaire
  corrigé. Rapide.
- [x] **T.2 (S, revue)** N° 12 : règle D-20, fenêtre rangée avec le rejet ; test d'une révision qui change l'acte d'ancrage.
  Moyen. Étape 0 : migration (fenêtre rangée avec le rejet, vue) ; un rejet déjà rangé sans fenêtre garde la règle actuelle
  (seconde d'ancrage exacte).
- [x] **T.3 (S)** N° 11 : table de correspondance hors dépôt et commande de versement au calibrage (D-21) ; documentée dans
  `docs/COMMANDS.md` (EN et FR). Moyen.
- [x] **T.4 (P)** N° 14 : selon D-10 (fermeture sans code, ou item ajouté si le user choisit l'alternative).
- [x] **T.5 (H)** Backlog de la piste.

### Piste M — badge de fin de match (Sonnet)

- [x] **M.1 (S)** N° 8 : selon D-19 et la mesure 0.6 ; dernière tranche MVP et LVP toujours concordante avec le badge. Moyen.

### Piste R — carte 3D (Sonnet ; fork public de la scène)

- [x] **R.0 (S)** Mesure avant code : taille d'une carte dans le cache de la page (plafond 512 Mio) contre le poids des
  cartes (400 Mo à 1,2 Go) ; si le plafond annule le gain, R.1 et R.2 passent en `[!]` avec la mesure (section 8).
- [x] **R.1 (S, revue)** N° 15 : clé du cache par carte et qualité dans le fork (D-18) ; garde de fraîcheur de la scène à
  jour ; build `-tags=scene3d` ; gates « rejeu ou coquille ». Lourd.
- [x] **R.2 (P)** Étiquette `v0.1.2-levelup.2` sur le fork, `replace` monté, archive web de la scène rebâtie et montée dans
  `package.json`, PR proposée au contributeur.

### Piste D — dette, outillage, documentation

- [x] **D.1 (H)** N° 28 `[code mort]` : `ActiveSyncJobID` retiré avec ses tests, après recherche hors tests. Rapide.
- [x] **D.2 (H)** N° 31 `[scheduler]` : un seul commentaire de paquet. Rapide.
- [~] **D.3 (H)** N° 35 : LevelUp porte déjà `* text=auto eol=lf` et `gofmt -l` y est vide (vérifié à l'étape 0 et par le
  pilote). Le décodeur a son `.gitattributes` ; la brique des images de carte reçoit le sien par B.1 ; les lecteurs de fichiers
  et l'API Halo au prochain passage (D-16).
- [x] **D.4 (S, témoins)** N° 29 `[dette]` : `HealthScheduler.runCycle` sous 80 lignes ; commentaires faux corrigés (au moins huit hors tests
  selon l'étape 0, dont un des trois cités qui est juste). Moyen.
- [x] **D.5 (S)** N° 34 `[tests/charge]` : selon la mesure 0.7, délai de la cible `make` et de la CI relevé (381 s au
  repos, 481 tests ; `-timeout` explicite aussi dans la voie de la scène 3D de `ci.yml`). Rapide.
- [x] **D.6 (S, témoins ; après A et W)** N° 33 `[lint Go]` : constats des paquets config, handlers, `cmd/levelup`
  traités selon D-15 (`service/replay3d` est propre). 59 constats : 39 mécaniques, 16 découpes de fonctions de la CLI ;
  exclusion datée éventuelle dans `.golangci.yml` (pas de fichier de baseline). Lourd.
- [x] **D.7 (P)** N° 36 : CLI duckdb 1.5.6 sur le poste (D-17) ; `duckdb --version` ; consigne de `CLAUDE.md` complétée.
- [x] **D.8 (H ; à la clôture)** N° 37 `[docs]` : `docs/ACKNOWLEDGMENTS.md` : les trois mentions « v1.6.1 » datent une lecture ;
  reformulées pour le dire, sans fausse version courante.

### Piste B — brique des images de carte (Haiku)

- [x] **B.1 (H)** N° 51 : README de `halo-infinite-map-images` (lien vers l'ancien dossier, exemple `.relief.json.gz`), et
  `.gitattributes` (D-16), par PR sur le dépôt de la brique ; pas de nouvelle version.

## 6. Piste F — décodeur (après la fusion de `feat/decodeur-v192`)

Dépôt `halo-infinite-film-decoder`, branche depuis son `main`, worktree dédié. Une version (D-23).

- [~] **F.1 (S)** N° 41 `[décodeur/variantes]` : chercher la chaîne dont le hachage vaut `0x8d9d0ac5` (même fonction que les
  50 noms déjà trouvés) dans les chaînes des fichiers du jeu installés et les dépôts de Den ; jamais deviné ; sans preuve,
  `[!]` avec la liste des sources lues. Moyen.
- [~] **F.2 (S)** N° 44 `[décodeur]` restes de la v1.8.0 : (1) fenêtres en millisecondes et entrées tolérées de LevelUp
  retirées ; (2) `deathsWithoutLife` instruit sur les deux témoins ; (3) vitesse mesurée appariée au repos ; (4) film sans
  victime retrouvée instruit ; (5) deux cas `unknown` lus dans la grammaire. Chaque point corrigé sur preuve, ou `[!]` avec
  la mesure. Lourd.
- [~] **F.3 (S)** N° 40, 42, 43 : selon les verdicts D-9 (traités, retirés ou portés au chantier précision).
- [~] **F.4 (S, revue)** Revue du diff du décodeur, une ronde.
- [~] **F.5 (P)** PR, CI verte, squash, tag, release GitHub ; montée dans LevelUp ; `.gitattributes` (D-16).
- [~] **F.6 (P, go du user)** Régénération du parc une fois, sauvegarde d'abord, un film à la fois, puis les passes dérivées
  dans l'ordre du 2026-12-07.

## 7. Pilote — gestes, artefact, backlog

- [x] **P.1** Backlog : n° 38 retirée (D-3), n° 50, 22, 24, 16 fermées (D-4 à D-7), n° 39 réduite (D-8), chacune avec sa ligne
  dans « Récemment complété ».
- [x] **P.2** Artefact des vérifications : lignes pour n° 4, 5, 17 (D-24), le contrôle à l'oreille des répliques (D-8) et
  chaque changement visible du plan.
- [x] **P.3** N° 39 : mémoire des voix préchargées mesurée au navigateur sur un rejeu en build 1.12 ou 1.13.

## 8. Blocages connus

- Piste F : attend la fusion de `feat/decodeur-v192` (décision du user sur la mesure du parc v1.9.2, puis la suite v1.9.3).
  Contournement : les autres pistes fusionnent sans elle ; D.8 attend F.
- R.1 : dépend de ce que le fork permet ; si la clé par carte demande de toucher le cœur de la scène au-delà du cache, `[!]`
  avec la mesure 0.8 et retour au user.
- D.7 : installer un logiciel sur le poste ; si 1.5.6 n'est pas disponible par `winget`, archive officielle de la version.

## 9. Découvertes

Tout constat hors périmètre est noté ici, daté, puis versé au backlog à la clôture. Aucun correctif hors périmètre.

- 2026-12-08 (W.1) : sur Halo 5, le nom et le tag de l'accueil restent en `text-on-scrim` sur un voile qui suit le thème
  (`from-background/85`) : en thème clair, texte probablement illisible même avec une image (déduit, à voir à l'écran).
- 2026-12-08 (W.1) : `role_time_status` peut dire `no_film` à tort si la lecture des temps par rôle échoue et celle des
  passes réussit (cas rare, sans test).
- 2026-12-08 (revue A.1, P2) : le post-score de Halo 5 fait le réseau des ratings sous l'écrivain de la base partagée
  (antérieur au lot) ; un registre lu en lecture suffirait.
- 2026-12-08 (revue A.1, P2) : un refus du verrou du joueur au post-score de Halo 5 perd les ratings rassemblés, sans
  rattrapage automatique prouvé (à vérifier : qui relit `match_skill_rank` pour un match inséré sans CSR).
- 2026-12-08 (A.1) : les notes de performance et les citations de l'après-import tiennent le verrou du joueur toute l'étape,
  pas par rafales par match.
- 2026-12-08 (revue T, P2) : un moment qui a un clip vivant peut être masqué par la fenêtre d'un AUTRE rejet (ADR 0052 D-10
  dit qu'un clip vivant garde son moment listé) ; corriger dans `withoutRejected` ou écrire l'exception dans l'ADR.
- 2026-12-08 (revue T, P3) : la migration de la fenêtre des rejets ne teste que `window_start_ms` ; un échec entre ses
  instructions laisserait `window_end_ms` ou la vue manquants (sauf transaction du lanceur, non vérifié).
- 2026-12-08 (T.2) : la fenêtre est lue dans le fichier courant à la suppression du clip ; si une révision a déjà retiré
  l'identifiant, le rejet est rangé sans fenêtre (la ranger à la création du clip demanderait une colonne de `media_files`).
- 2026-12-08 (revue R.1, P2) : la mesure du dossier 3D tient son verrou pendant le parcours du dossier ; la re-mesure forcée de `mapKeyOfBuilt` (un match absent de la mesure en cache) peut donc attendre un parcours complet à l'ouverture.
- 2026-12-08 (revue R.1, P3) : `SceneMount` ne suit plus la scène quand la poignée manque (garde ajoutée) ; le cas n'a pas de test.
- 2026-12-08 (A.2) : la suite d'intégration de `cmd/server` dépasse 40 min d'un seul tenant sur un poste chargé (`TestDifficile_Interruption_ArretPendantPersistance` seul : 526 s) ; à mesurer avant le gate V.4.
- 2026-12-08 (A.2) : un accord retiré laisse les jetons du suivi sur disque jusqu'au démarrage suivant.
- 2026-12-08 (W.2) : une `TypeError` de programmation dans une requête compte comme panne réseau (passagère).
- 2026-12-08 (W.2) : commentaire orphelin de `loadSharedRows` en fin de `platform/duckdb/player_matches_repo.go`.
- 2026-12-08 (revue M.1, P2-2) : sur un match à film lisible, la colonne des éliminations parfaites du tableau du match (et le badge) suit le film, mais la médaille « Perfect » de la même page, l'accueil, l'historique par ligne, l'escouade et la comparaison lisent `medals_earned` : deux valeurs possibles pour le même match.
- 2026-12-08 (revue M.1, P2-3) : si l'écriture du résumé d'usage échoue alors que les rôles s'écrivent, les rôles suivent le film et le badge la base ; l'écart est masqué à l'écran par l'alignement de la dernière tranche et compté dans la synthèse du rattrapage.
- 2026-12-08 (revue M.1, P2-5) : un film lisible devenu illisible après une recuisson : la projection des rôles retombe sur l'ancien compte du film lu en base (cas rare, sans test).
- 2026-12-08 (revue A.4, P2-2) : aucun test ne prouve l'appel de la pose de la marque dans `engine.run` (les tests appellent la fonction directement).
- 2026-12-08 (revue A.4, P2-3) : l'arriéré du joueur est un majorant (il compte les matchs tentés sans succès) : un rejeu peut être retenu à tort jusqu'à `StallLimit`.
- 2026-12-08 (revue A.5, P2-4) : le compte du poste est choisi à l'ouverture de la session de jeu ; si la présence n'a pas encore basculé « en jeu », on retombe sur le premier compte pour toute la session (à mesurer).
- 2026-12-08 (revue A.4, P2-5) : la marque des coéquipiers relit leur historique complet à chaque cycle avec insertion (coût sous l'écrivain partagé, à mesurer).
- 2026-12-08 (D.6) : erreurs avalées héritées : `_ = h.sessionStore.Touch(sess)` dans `closeCreatePlayer`, lecture des réglages ignorée dans `uploadStoredSettings`, comptages ignorés dans `previewReset` (`reset-bitmasks`), `continue` sans journal dans `findLegacyCSRTable` (`restore-csr`).
- 2026-12-08 (revue finale, P2-2) : sondage toutes les 5 s sans plafond sur une erreur 500 durable d'une page déjà chargée (chaque essai rejoué deux fois) ; borner ou espacer.
- 2026-12-08 (revue finale, P2-3) : `readbudget.Detach` rend un budget de même durée posé une seule fois : un travail de fond qui rencontre une seconde bascule plus tard (rattrapages de `coalesce`, boucle de la scène 3D) échoue aussitôt ; budget réarmé par tour ou absent.
- 2026-12-08 (revue finale, P3) : textes d'état vide des rôles : films présents mais pas encore lus = « pas de film » ; passe mesurée sans ligne du joueur = « n'a pas pu être lu ».
- 2026-12-08 (V.4) : `TestBackfillRegistryNames_BaseTenueParUnAutreProcessus` (`cmd/levelup`) a échoué une fois dans la suite complète (message de verrou Windows en français non classé « serveur lancé ») ; il passe seul sur la release et trois fois sur l'intégration, avec et sans `-tags=integration` : instable sous charge, antérieur au plan.

## 10. Vérification finale et clôture

- [x] **V.1 (P)** Chaque item `[x]` : fichier rouvert ou commande rejouée ; tableau dans
  `.ai/annexes_backlog_1208/verification_finale.md`, une ligne par item avec sa preuve.
- [~] **V.2 (P)** Changements visibles : capture au navigateur (thème clair et sombre, français et anglais quand un texte
  change) ; ce qui ne se prouve pas ainsi part dans l'artefact des vérifications.
- [x] **V.3 (F)** Revue adversariale du diff cumulé, une ronde, contexte frais : P0 et P1 corrigés, P2 au backlog.
- [x] **V.4 (P)** Gates de la section 3 ; skills `delivery-checklist` et `levelup-livraison`.
- [x] **V.5 (P)** Fusion dans `release/v8.3.0`, poussée, CI lue verte ; backlog relu en entier ; reports au registre ;
  entrée de `.ai/thought_log.md` ; caches des pistes retirés.

## 11. Reprise de session

Lire ce fichier (statuts et section 12), `git log --oneline -20` sur `feat/backlog-2026-12-08`, `git worktree list` et la
liste des agents en cours. Reprendre au premier item sans statut de chaque piste ouverte.

## 12. Journal d'exécution

- 2026-12-08 : plan écrit ; go du user (« ok go avec tes recos »), décisions PROPOSÉ validées. Intégration `feat/backlog-2026-12-08` créée depuis `release/v8.3.0` (`83189ab308`).
- 2026-12-08 (étape 0) : close, rapport `etape0.md`, corrections portées sous les items ; verdicts D-9 remis au user.
- 2026-12-08 (lot mécanique `bl08/d`, fusionné) : D.1 champ retiré avec son cas de test (aucun écrivain, recherche rejouée) ; D.2 doc de paquet unique (celle de `auto_sync.go`), descriptions des 27 autres fichiers gardées et détachées après retouche du pilote ; W.3 deux commentaires ; D.7 consigne de `CLAUDE.md`. Gates rejoués par le pilote : `go build ./...`, `go vet`, `go test` domain, scheduler, api verts ; archlint (890 s) et contracttest verts ; gardes du front 181 fichiers, 841 tests verts. Tests supprimés contre la référence : le seul cas `active_sync_job` (attendu). W.3 : migration du tri `[!]` (étape 0). Commentaires `// Package scheduler` des fichiers de test laissés : `go doc` les ignore.
- 2026-12-08 (R.0) : mesure faite, `r0_mesure_cache_3d.md` ; décision D-25 ; R.1 lancé (fork `bl08/cle-carte`, LevelUp `bl08/r`).
- 2026-12-08 (A.1) : agent rendu (commit `b89aab68d8`), revue adversariale lancée.
- 2026-12-08 (W.1, fusionné `3a12061307`) : n° 2, 3, 7 faits ; champ `role_time_status` (`measured`, `no_film`, `unmeasured`) servi sur `SessionCompareEntry`, lu par l'état vide ; garde `rolesCapability.guard.test.ts`. Gates rejoués par le pilote : go test service, platform/duckdb, api, port, contracttest verts ; archlint 323 s vert ; tsc vert ; vitest session-detail, home, match-view et gardes : 317 fichiers, 2 110 tests verts ; aucun test supprimé. Sans film, le panneau de détail lit désormais les temps forts comme les cartes de la page (ligne de l'artefact).
- 2026-12-08 (A.1) : revue adversariale, un P1 (ordre des verrous au post-score de Halo 5 : écrivain partagé épinglé pendant la cession du verrou du joueur) confirmé sur le code et corrigé (`f3702837c9`, accès à rafales, test vu en échec) ; deux P2 en Découvertes.
- 2026-12-08 (T.1, T.2) : agent rendu (`9e0222498f`, `f9b9526555`) ; revue adversariale : aucun P0 ni P1, un P2 et deux P3 en Découvertes. Pas de montée de `highlights.Revision` (D-26).
- 2026-12-08 (D.7, partie poste) : CLI duckdb 1.5.6 installée par `winget` (`DuckDB.cli`, version épinglée par `winget pin`), `duckdb --version` = v1.5.6 ; même version que la bibliothèque embarquée (`duckdb-go-bindings v0.10506.0`). Reste la consigne de `CLAUDE.md`.
- 2026-12-08 (A.1, fusionné `048e26b25a`) ; (T.1, T.2, fusionnés `d08d45d8f1`). Lancés : W.2 (`bl08/w`), A.2 (`bl08/a`), T.3 (`bl08/t`).
- 2026-12-08 (R.1) : agent rendu (fork `14426be3`, LevelUp `6a0fa099a9`) ; revue adversariale : un P2 (clé de carte arrivée tard, rechargement en pleine lecture) corrigé (`d2aab8eecc`, la clé se fige tant que la scène est ouverte) ; un P2 et un P3 en Découvertes.
- 2026-12-08 (R.2) : suite complète du fork, 3 échecs sur 3 315 (export automatique, envoi de réverbération x2), présents aussi sur la base `1b9bd9e6` (rejoués sur les fichiers de la base) : antérieurs au lot. Branche `integration/levelup` du fork avancée (avance rapide), étiquette `v0.1.2-levelup.2`, préversion `scene-14426be3` publiée (archive web, sha256 `3667d9a5…3e3c`). `replace` et `package.json` montés dans `bl08/r`. PR au contributeur : `[~]`, le brouillon n° 10 suit `integration/levelup` et porte le commit.
- 2026-12-08 (R.1, R.2, fusionnés `321c72ed31`) : gates rejoués par le pilote sur `bl08/r` : vitest de la scène 19 fichiers, 169 tests (fraîcheur comprise) ; tsc ; specs de rasterisation 3/3 ; `go test -tags=scene3d` scene3d et replay3d ; `e2e_windows` du serveur (209 s) ; `make desktop-test` complet ; golangci (ratchet) 0 constat.
- 2026-12-08 : worktree `LevelUp-wt-bl08-r` et branche `bl08/r` retirés après fusion ; M.1 lancé (`bl08/m`, Sonnet).
- 2026-12-08 (W.2) : agent rendu (`1e1c69bbc0`, `32a90edd46`) ; retouche du pilote demandée : pas de sondage toutes les 5 s sur 502 et 504 (statuts que le client ne rejoue jamais, calcul lourd), une seule liste de ces statuts.
- 2026-12-08 (A.2) : agent rendu (`3f9c0ce27f`) ; revue adversariale lancée (Sonnet).
- 2026-12-08 (A.2, revue) : aucun P0 ni P1 déclaré ; le P2 « fichier absent laisse servir le jeton d'accès sans accord » est confirmé sur le code (`watcher_refresh.go` bloc 0) et traité comme défaut du contrat ; retouches demandées : fichier absent = refus, scellé = erreur, extraction (94 lignes), journaux qui ne promettent plus une reprise, deux phrases d'ADR. P3 (journaux sans contexte, garde sans xuid) laissés.
- 2026-12-08 (T.3) : agent rendu (`70671163f9`) : commande `levelup calibrate-highlights [--dry-run]`, table hors dépôt par `PathResolver` (`HighlightsCalibrationTablePath`), négatifs anonymisés dans la vérité terrain ; aucune vraie donnée touchée. Écart de consigne : un script Python a servi d'outil d'édition (aucun fichier Python versionné). Le versement réel est un geste du user (artefact).
- 2026-12-08 (W.2, fusionné `1f63a4c83f`) : retouche `2f5dfae494` (502 et 504 gardent la page sans sondage ; une seule liste de ces statuts dans `lib/api/dbBusy.ts`, vérifié par recherche). Gates de l'agent : vitest des dossiers touchés 685 fichiers, 6 955 tests ; gardes 182 fichiers ; tsc, couleurs, imports croisés propres.
- 2026-12-08 (T.3, fusionné `dcf01e69b8`) : gates rejoués par le pilote : `go build`, `go vet`, `go test` highlights, calibrage, title, `cmd/levelup` ; intégration du vote de moment ; golangci (ratchet) 0 constat.
- 2026-12-08 (A.2, fusionné) : retouches de revue `6e4a97bd7e` ; gates rejoués par le pilote : 19 tests ciblés de `cmd/server` ; `-tags=integration` auth (5 paquets) et watcher ; `cmd/server` en intégration sans `TestDifficile` (536 s), verts.
- 2026-12-08 (W.4, T.4, T.5) : backlog `3da1e67866` : 18 entrées traitées retirées (section 1 : 34 → 16), une ligne « Récemment complété » ; n° 14 fermée sans code (D-10) ; n° 9 : la piste « badge côté SQL » des places reste sans objet faute de besoin mesuré. Worktrees `-t` et `-w` retirés. Lancés : A.3 + A.6 (`bl08/a`), A.4 + A.5 (`bl08/a4`), D.5 + D.4 (`bl08/d2`).
- 2026-12-08 (M.1) : agent rendu (`4ba5c90381`) : éliminations parfaites du film rangées à côté du résumé d'usage (migration `shared_match_usage_perfect_v1`), une CTE SQL pour le badge, `UsageLevelUpRev` lu3 et `roletimeline.Rev` 2 ; recette : les 7 films de l'étape 0 changent comme mesuré (5 MVP, 2 LVP), dernière tranche = badge. Rattrapages `backfill-usage-summary` puis `backfill-role-timeline` = geste à la publication (pas de régénération du parc). Revue adversariale lancée (persist, migration, SQL du badge).
- 2026-12-08 (D.4, D.5, fusionnés `d811976afb`) : D.4 `runCycle` 103 → 61 lignes, témoins du scheduler identiques (215 PASS), neuf commentaires faux corrigés, mentions justes laissées ; D.5 : 40 min pour archlint dans la voie `scene3d` de la CI, dans le lot `sync` des tranches (`timeout 2400s sync`) et dans le mode couverture de la baseline (retouche du pilote : la consigne initiale excluait à tort les deux derniers). Pilote : `go build`, `go vet`, `go test` scheduler verts.
- 2026-12-08 (M.1, revue) : aucun P0 ni P1 ; archlint complet vert (306 s). Retouches demandées avant fusion : fenêtre de `match_usage_films_latest` bornée sur la liste (ADR 0036, P2-1, traité comme défaut d'invariant), médaille sans nom = pas de mesure, xuid vide ignoré, ordre des deux rattrapages écrit dans la documentation. P2-2 tranché par le pilote : la colonne des éliminations parfaites du tableau du match suit le badge (même ligne) ; les autres pages restent sur `medals_earned` (Découvertes). Écart de consigne du relecteur : vérification de migration rejouée avec DuckDB par Python.
- 2026-12-08 (piste F) : `feat/decodeur-v192` n'est pas encore dans `release/v8.3.0` (vérifié `merge-base --is-ancestor`) : F.1 à F.6 restent en attente de leur dépendance déclarée.
- 2026-12-08 (B.1) : PR n° 10 du dépôt `halo-infinite-map-images` (README : fichier `.relief.json.gz`, liens vers ce dépôt et vers l'ADR 0041 de LevelUp en absolu ; `.gitattributes` LF) ; CI verte (5 contrôles), squash-merge `bc902e7b` par le pilote (délégation des fusions des briques), pas de version. Worktree de la brique retiré.
- 2026-12-08 (A.3, A.6, fusionnés) : A.3 paquet neutre `platform/readbudget` (`Detach` : sans annulation, budget neuf de même durée), appliqué aux sites nommés et aux candidats qui lisent la base partagée (instantané Parquet exclu, allowlist datée), garde-rail `detached_context_budget_test.go` ; A.6 helper unique avec variante « dans le doute » pour deux sites qui répondaient vrai (comportement gardé), garde-rail `tracked_profile_gate_single_test.go`, témoins : seuls des tests ajoutés. Pilote : build, readbudget, config, sharedprovider, coalesce, handlers, gardes archlint verts.
- 2026-12-08 (M.1, fusionné `25dbb27b71`) : retouches de revue `3702753c3b` (fenêtre bornée, test de fenêtres vu en échec 20 lignes contre 4 ; médaille sans nom ; xuid vide ; ordre des rattrapages dans COMMANDS EN et FR). Pilote : intégration replayartifacts, persist, migration, roletimeline, service et sous-paquets verts ; migration rejouée après fusion. Lancé : D.6 (`bl08/d6`).
- 2026-12-08 (D.8) : `docs/ACKNOWLEDGMENTS.md` et son jumeau FR : les trois « v1.6.1 » disent qu'elles datent une lecture (« since / in / added in v1.6.1 », « depuis la / en / ajoutée en v1.6.1 ») ; aucune version courante citée, pour ne pas vieillir. Fait par le pilote (trois mots).
- 2026-12-08 (P.2, en cours) : 12 lignes ajoutées à l'artefact des vérifications (ordre 1401 à 1412) : n° 4, n° 5 (D-24), répliques à l'oreille (D-8), W.1 x3, W.2 x2, R.1, M.1 (après les deux rattrapages), A.2, geste du calibrage T.3. N° 17 a déjà sa ligne (ordre 1011). Restent les lignes de A.4, A.5 et D.6 à leur retour.
- 2026-12-08 (A.4, A.5) : agent rendu (`2952fe9643`, `df407b0dab`) ; écarts de consigne : Python utilisé une fois comme outil d'édition ; tests de la marque et de A.5 non vus en échec avant le code ; le commit A.5 touche `.ai/BACKLOG.md` et le journal (à résoudre à la fusion). Point à trancher par la revue : marque écrite sans le verrou du joueur quand il est refusé. Revue adversariale lancée.
- 2026-12-08 (A.4, A.5, revue) : aucun P0 ni P1 ; la marque est dans le `sync_meta` de la base PARTAGÉE, sous l'écrivain partagé unique (pas d'écriture de la base du joueur sans son verrou, vérifié par le relecteur). P2-1 (import OpenSpartan sans marque) sans objet : l'après-import rejoue tout le LUSR du joueur sous son verrou (vérifié, `openspartan_post_import.go:115`). Autres P2 en Découvertes. Fusionné ; conflit du compte de la section 1 du backlog résolu par recompte (14).
- 2026-12-08 (D.6, fusionné `e735da4897`) : 59 constats → 0 sur config, handlers et `cmd/levelup`, sans exclusion datée ; témoins de tests identiques (config 361, handlers 1 710), `cmd/levelup` 277 → 294 PASS (17 tests ajoutés, dont des tests figés avant découpe) ; deux allowlists d'archlint suivent des fichiers déplacés (mêmes comptes). Découvertes : quatre erreurs avalées héritées (`closeCreatePlayer`, `uploadStoredSettings`, `previewReset`, `findLegacyCSRTable`).
- 2026-12-08 (V.4, lancé) : gate web complet une fois (npm ci, tsc, couleurs, imports croisés, vitest complet) et gate Go complet une fois (`go build` avec et sans `scene3d`, `go vet ./...`, `go test -tags=integration -timeout 90m ./...`, golangci ratchet) sur l'intégration. V.3 (revue finale, Fable) lancée sur le diff cumulé.
- 2026-12-08 (V.3) : revue finale (Fable) du diff cumulé : aucun P0 ni P1. Retouches lancées (`bl08/v3`) pour les défauts introduits par les lots eux-mêmes : bandeau qui promet un nouvel essai sur 502 et 504 (P2-1, régression de la retouche W.2), saut de ligne de COMMANDS, `//nolint` déplacé, option absente de l'aide, quatre commentaires devenus faux, jobs de CI plafonnés à 30 min sous un délai de test de 40 min. P2-2, P2-3 et le P3 des textes d'état vide en Découvertes.
- 2026-12-08 (V.4, web) : gate web complet une fois sur l'intégration (`79dbf45e10`) : tsc vert ; couleurs 0 violation ; imports croisés propres ; vitest complet 1 671 fichiers, 18 121 tests passés, 20 sautés, 0 échec (1 290 s).
- 2026-12-08 (V.4, Go) : `go build` avec et sans `scene3d`, `go vet ./...` et golangci (ratchet depuis `origin/main`, 0 constat) verts ; `go test -tags=integration ./...` : deux échecs. Le garde `TestNoUnauthorizedSharedSocialMention` refusait `cmd/levelup/cmd_seed_demo.go`, fichier sorti de `cmd_data.go` par D.6 : défaut du lot, corrigé dans `bl08/v3` (`d6711eecfd`, entrée de liste déplacée, même compte). L'autre échec est instable et antérieur (Découvertes).
- 2026-12-08 (P.2, clos) : deux lignes de plus dans l'artefact (ordre 1413 : compte du poste à plusieurs comptes, A.5 ; 1414 : notes rejouées après un match ancien, A.4) ; note de la ligne 1407 complétée pour les erreurs 502 et 504 (retouche de la revue finale). D.6 ne change rien à l'écran (témoins identiques) : pas de ligne.
- 2026-12-08 (P.3) : mesure faite sur les fichiers, pas au navigateur : un tampon décodé par Web Audio est du PCM flottant 32 bits au débit du contexte. Les 519 voix françaises sont en stéréo 48 kHz (`ffprobe`), 1,28 s en médiane, 2,45 s au plus : 0,48 Mo décodé en moyenne, 13,1 Mo pour les 16 plus longues (plafond `CHATTER_VOICE_CACHE_MAX` = 16). Le cache borné tient : moins de 15 Mo au pire à 48 kHz, le double sur une sortie à 96 kHz. Aucun travail de plus.
- 2026-12-08 (V.1) : tableau des preuves rejouées dans `.ai/annexes_backlog_1208/verification_finale.md`, une ligne par item `[x]`.
- 2026-12-08 (V.2) : `[~]` renvoi à P.2 : aucun serveur de développement ne tourne sur le poste ; chaque changement visible a sa ligne dans l'artefact des vérifications (1401 à 1414), que le user fait en dernier, groupées.
- 2026-12-08 (V.4, clos) : après la fusion de `bl08/v3` (`1bfb24927d`) : gates ciblés rejoués (build, vet, `cmd/levelup`, handlers, `service`, garde du `shared_social` sous `-tags=integration`, archlint `TestCI`/`TestAllowlist`, tsc, vitest des dossiers touchés : 318 fichiers, 2 929 tests). `delivery-checklist` et `levelup-livraison` relus : aucun TODO, print ni test sauté ajouté ; aucune formule de note changée (le seul ajout sous `sync/skill` est une lecture).
- 2026-12-08 (V.5) : fusionné dans `release/v8.3.0` (`4502896521`) et poussé. Première CI rouge sur un seul job : la baseline des tests listait encore `TestPlayerMatchesRepo_LobbySizesAtCompletion`, retiré avec sa fonction par W.2 ; ligne retirée de la baseline (`4b42dc7d60`), CI suivante verte (run 48180606948) ainsi que la construction de la release. Backlog relu (8, 1, 5 et 5 entrées), reports au registre, journal clos, worktrees, branches et caches des pistes retirés. Reste la piste F, sur sa dépendance (`feat/decodeur-v192` non fusionnée).
- 2026-12-09 (piste F) : la dépendance est levée (la release exige le décodeur v1.9.4 depuis la clôture de `feat/decodeur-v192`), mais le plan `.ai/PLAN_REJEU_3D_HINDSIGHT_2026-12-09.md`, ouvert le même jour par une autre session, refait le décodeur (reprise des changements du contributeur de la 3D). Décision du user du 2026-12-09 : F.1 à F.6 sont versés dans ce plan, pour une seule publication et une seule régénération du parc. Statut `[~]` : renvoi à ce plan ; la session du plan Hindsight a reçu la liste et les verdicts de l'étape 0 (n° 40, 42, 43 à traiter) et les a inscrits en lot A.5 ter, version v1.10.0 du décodeur.
- 2026-12-09 (gestes) : `backfill-usage-summary` rejoué par la session du décodeur dans sa chaîne v1.9.4 ; `backfill-role-timeline` lancé par le pilote après elle, sur les données de développement : 1 462 matchs écrits, 0 échec, 1 452 mesurés dont 0 dont la dernière tranche diffère du badge. `calibrate-highlights` : rien à verser, aucune base du poste n'a de moment écarté (l'application de bureau installée précède la fonction).
