# PLAN — Backlog du 29 novembre (2026-11-29)

Statut : **écrit le 2026-11-29 à la demande du user (« dans la partie à faire on va tout planifier et traiter, les deux
parties confidentialité on vire. On va aussi planifier les 27 points du décodeur de film. [...] Pour les découvertes du
22 et du 23/11 on va s'en occuper aussi mais ça me paraît plus délicat donc si le backlog l'explique pas on doit
revérifier sur preuve et faire ça proprement »). Relu contre la grille `plan-review` et son complément `levelup-plan`.
GO DONNÉ par le user le 2026-11-29 (« Sinon oui tu as mon go »), recommandations D-8 à D-11 comprises, coût annoncé
(section 2).**

Contrat d'exécution : skill `plan-execution`, complément `levelup-plan`. Statuts : `[x]` fait, `[~]` couvert ailleurs
(référence), `[!]` non traité (motif écrit). Aucune case vide à la clôture. Ordre strict dans une piste ; un item est clos
quand son gate est passé et son résultat écrit sous sa ligne. Zéro correctif hors périmètre : section 9.

## 0. Objectif et critère de succès

Vider la section 1 du backlog, ses 27 entrées du décodeur et les découvertes des 22 et 23 novembre, dans la 8.3.0.

Critère : chaque entrée du périmètre est corrigée et sort du backlog, ou porte un motif écrit et prouvé (« défaut non
reproduit », « impossible : la donnée n'existe pas dans le film ») ; décodeur v1.7.0 publié et monté ; parc des rejeux
régénéré une fois ; CI de `release/v8.3.0` verte ; chaque changement visible a sa ligne dans l'artefact des vérifications.

## 1. Décisions

- **D-1 — périmètre (user, 2026-11-29).** Section 1 du backlog (21 entrées restantes), section 3 (27 entrées du
  décodeur), et les trois blocs de découvertes datés des 22 et 23 novembre. Hors plan : section 2 (en attente du user ou
  d'une ressource), section 4 (après la 8.3.0 ou bloqué faute de donnée), Coach × Prestige, chantier « précision »
  (sauf ce que touchent D-10 et F7), refonte du rattrapage (`.ai/CONCEPTION_RATTRAPAGE_HISTORIQUE_8_3_0.md`).
- **D-2 — confidentialité retirée du backlog (user, 2026-11-29 : « on vire »).** Fait le 2026-11-29 : entrées
  « Surnoms dérivés de pseudos réels dans des identifiants de tests », « Pseudos réels hors de `apps/` » et section
  « Confidentialité du dépôt public ». Le pseudo du mainteneur dans trois fixtures HTML du rejeu (signalements du plan du
  24 novembre) est clos au même titre. La règle « rien de neuf » (libellés neutres, pas de chemin du poste) reste.
- **D-3 — ligne « Version 8.2.0 » retirée de « En cours »** (user, 2026-11-29 : « déjà livrée depuis un moment »). Fait.
- **D-4 — cible : 8.3.0 (user, 2026-11-29).** Conséquence acceptée : `main` attend la fin du plan, et le parc des rejeux est
  régénéré une deuxième fois pour la 8.3.0 (la première, avec le décodeur v1.6.1, date du 2026-11-24).
- **D-5 — historique d'un joueur : les deux limites, au choix du joueur (user, 2026-11-29).** Une date de début OU un
  nombre de matchs récents ; sans choix, tout l'historique (comportement actuel). Bâti sur le rattrapage actuel (8.2.2) ;
  la refonte décrite dans la conception reste hors plan.
- **D-6 — bouclier brisé (badge « os de verre », frags sans bouclier) : abandonné (user, 2026-11-29).** Entrée retirée.
- **D-7 — rejeux du site hébergé à l'ancien schéma : entrée fermée (user, 2026-11-29).** Les films n'existent plus ; ces
  rejeux restent servis tels quels. Entrée retirée.
- **D-8 — recommandation : temps forts « mode » sans code (1 046 événements, 43 matchs).** Les lecteurs acceptent le code
  absent comme le code 10 (tous les événements « mode » portent 10 ou rien, mesuré le 2026-11-24). Aucune écriture sur
  la base partagée. À confirmer par le go.
- **D-9 — recommandation : `scoreActions[].target` n'est pas une dette.** Le champ est produit par le décodeur
  (`replay/document_score_actions.go`, v1.6.1, vérifié le 2026-11-29) ; la règle 18 de `CLAUDE.md` exclut ces champs. Entrée
  fermée sans code après contrôle en 0.1. À confirmer par le go.
- **D-10 — recommandation : tirs lus dans le film (« 12 % des joueurs »).** Ce plan recompte la part à lecture suffisante
  sur le parc régénéré et instruit les causes des écarts (annexe) ; il ne change aucune règle de tir. Les corrections
  vont au chantier « précision », que le user veut ouvrir avec ses idées. À confirmer par le go.
- **D-11 — recommandation : `pkg/` entre dans la garde « tout processus enfant naît par childproc ».** Le lancement de
  restic par `pkg/duckdbbackup` passe par le helper. À confirmer par le go.
- **D-12 — une seule version du décodeur, v1.7.0**, pour toutes les entrées du décodeur. Tag et release GitHub après les
  gates de la brique (empreintes `replay-equiv` refigées ; perte du gate du corpus = bloquant ; notes de version qui
  disent chaque changement de sortie). Une montée dans LevelUp, une régénération du parc.
- **D-13 — découvertes : preuve d'abord.** Chaque découverte commence par une vérification sur pièces (fichier et ligne,
  requête, film nommé), écrite dans l'annexe de l'étape 0. Pas de correctif sans preuve ; un défaut non reproduit est
  clos `[!]` avec la preuve de son absence ; une cause non établie n'autorise pas une heuristique.
- **D-14 — branches.** Base `release/v8.3.0` (`main` n'a aucun commit absent de la release, vérifié le 2026-11-29).
  Intégration `feat/backlog-2026-11-29` ; une sous-branche et un worktree par piste
  (`<poste>/Downloads/Scripts/LevelUp-wt-bl29-<piste>`, sans jonction vers `data/`). Décodeur : branche `feat/v1.7.0` depuis
  `origin/main` du dépôt de la brique, un worktree par sous-piste (`halo-infinite-film-decoder-wt-bl29-<piste>`). Fusion
  dans `release/v8.3.0` par piste, dès son gate. `main` : geste du user.
- **D-15 — gestes du user, groupés.** Écritures sur la base du poste (A.1, A.2, A.7), régénération du parc (G.6, un film à
  la fois, jamais en lot), vérifications à l'écran (en dernier, groupées), gestes de production (`.ai/gestes_prod_8_3_0.md`),
  `main`. Les agents travaillent sur des copies, chemins des réglages neutralisés avant tout serveur lancé sur copie.
- **D-16 — écarts avec les maquettes du rejeu : retirés du backlog (user, 2026-11-29 : « on vire, j'ai déjà fait des
  retours visuels à un autre agent et il s'en occupe »).** Fait ; aucun item dans ce plan.
- **D-17 — worktree `LevelUp-wt-kickoff` (user, 2026-11-29 : « vérifie sur preuve »).** Constat du 2026-11-29 (vérifié) :
  le correctif de la branche `fix/830-rattrapage-coup-d-envoi` (`a72e5668e2`, rejeu illisible) est dans la release
  (`FilmUnreadable`, `internal/sync/kickoff/backfill.go:128`) ; branche jamais poussée ; seule une modification non commitée
  du 2026-11-23 n'y est pas : elle réécrit `TestApplyRevision_EcritureDeMatchRefusee_RevisionRetenue`, qui dans la release
  ne teste rien (il remplit le bilan à la main), en un test qui passe par `Prepare` et `Persist`. Elle est reprise par
  l'item E.10, puis le worktree et sa branche sont retirés.

## 2. Orchestration et coût

- Pilote : cette session. Elle ne code pas, relit chaque compte rendu sur pièces, intègre, lance la suite web complète
  une fois et lit la CI après chaque poussée.
- Modèles : **Fable** pour l'étape 0 (deux agents en parallèle, LevelUp et décodeur) et la revue finale ; **Sonnet** par
  défaut ; **Haiku** pour les items marqués (H). **Opus** pour F2.2 et F2.3 (motif : lecture de la grammaire sur des
  builds où des milliers de trames s'arrêtent, recherche longue où un faux pas produit une heuristique).
- Borne : 4 agents d'écriture à la fois sur LevelUp, 3 sur le décodeur.
- Chemin critique : étape 0 → gate 0 (décisions du user) → pistes F et G.1 → F6 (version) → G.2 à G.7 → clôture. Les
  pistes A à E tournent en parallèle de F.
- Fichiers partagés : `features/match-replay` (C seule) ; `internal/sync` (A et D : A fusionne d'abord) ;
  `apps/go-api/go.mod` (G seule).
- Coût estimé : 2 agents Fable (étape 0), environ 32 agents Sonnet, 2 Opus, 6 Haiku, des revues adversariales par lot à
  risque (A, D, F6), une revue finale Fable et deux Sonnet. Plus lourd que le plan du 24 novembre.

## 3. Étape 0 — instruction sur pièces (Fable, lecture seule)

Rendu : `.ai/annexes_backlog_1129/etape0_levelup.md` et `etape0_decodeur.md`. Pour chaque item : le défaut existe-t-il
encore sur la tête (fichier et ligne), sa mesure, les fichiers à toucher, l'effort, et pour les découvertes la preuve
(D-13).

- [ ] 0.1 LevelUp : les items des pistes A à E et G, une ligne chacun ; D-8, D-9, D-11 contrôlés.
- [ ] 0.2 Décodeur : les items des pistes F1 à F7, une ligne chacun ; état des branches du dépôt (`piste/bl-zones` et les
      autres) ; aucun conflit avec la scène 3D du contributeur.
- [ ] 0.3 Propositions à trancher par le user, rédigées pour être lues seules : grandeur des séries temporelles des
      éliminations d'objectif (B.3) ; emplacement et libellés de la limite d'historique (B.4) ; sort des notes quand le
      temps de jeu manque (A.4) ; limite de la révision des notes (A.5).
- [ ] 0.4 Témoins avant : sorties capturées des pages et commandes touchées par A, B et G (citations d'un match de Bases,
      fil d'un match à corps supprimés, `replay-equiv` et gate du corpus sur les témoins du parc).
- **Gate 0 :** deux annexes écrites, chaque item classé « à faire », « déjà fait » ou « à écarter (motif) » ; le user
  tranche 0.3 et les écarts proposés en une fois. Aucune piste ne code avant.

## 4. Pistes LevelUp

Gates communs. Go : `go build ./... && go vet ./...`, tests des paquets touchés, `go test ./internal/archlint/...`,
`make go-api-lint`. Web : `make check-types`, `npx vitest run <dossiers touchés> --maxWorkers=2`,
`node tools/lint-cross-feature-imports.mjs`. Toute chaîne d'interface dans chaque langue de `config/locales.toml`.

### Piste A — données (Go ; `-tags=integration` au gate)

- [ ] A.1 (S) « Annexion forcée » : confirmer sur un match de Bases (compte du joueur contre compte du match), filtrer sur
      le joueur, tests ; recalcul `levelup backfill --citations-recompute-all` sur une copie, puis geste du user (D-15).
- [ ] A.2 (M) Temps de jeu écrêté sur 35 matchs : commande de reprise qui relit les statistiques de ces matchs auprès de
      Halo, réécrit temps de jeu ET durée du registre par `persist.KickoffPersister` (ADR 0050), puis rejoue la Mainmise
      (`levelup backfill-lead-share --force --match …`). Essai sur copie ; passage sur le poste = geste du user ; production
      dans les gestes.
- [ ] A.3 (S) Temps forts « mode » sans code (D-8) : lecteurs qui acceptent le code absent, tests.
- [ ] A.4 (S, découverte) Notes quand le temps de jeu manque (600 s supposées, replis R11 à R14) : décision 0.3, puis
      correctif et constante de révision (ADR 0047) si la formule change.
- [ ] A.5 (S, découverte) Limite de la révision des notes (ADR 0050) : décision 0.3 ; si retenu, la publication d'un
      rejeu qui change un temps de jeu rejoue les notes du joueur.
- [ ] A.6 (M, découverte) Durée de l'API différente de « fin moins début » sur 437 matchs : preuve (D-13), cause, puis
      correctif par la voie admise ou motif écrit.
- [ ] A.7 (M, découverte) Colonnes mortes du registre des matchs (`t0_quality`, `film_match_start_ms`,
      `playable_duration_seconds`) : preuve qu'aucun lecteur ni écrivain ne reste, reconstruction de la table par la
      recette de `internal/migration/append_only_rebuild.go`, témoins avant / après (comptes et clé) ; passage sur le poste
      = geste du user ; production dans les gestes.
- [ ] A.8 (S puis M) Lignes d'objectif rechargées à chaque passage post-sync : mesure du passage sur la base du poste ;
      correctif (matchs à noter et fenêtre de leur chaîne) seulement si la mesure montre un coût, sinon `[!]` avec la mesure.
- **Gate A :** gates Go, `go test -tags=integration ./internal/persist/... ./internal/sync/... ./internal/migration/...`,
  témoins 0.4 comparés, revue adversariale du diff de la piste (écritures).

### Piste B — page du match, contrat, historique

- [ ] B.1 (S) Restes du plan du 24 novembre : `raw_json.medal_name` plus écrit ; `LookupMedalMetaByName`,
      `MatchHistoryService.dataAdapter`, `mapMatchSummaries` de Halo 5 supprimés s'ils sont sans appelant (recherche hors
      tests) ; pied de grille vide au lieu de « 0 » pour une colonne sans valeur ; snapshot de surface du contrat à jour.
- [ ] B.2 (S) `scoreActions[].target` (D-9) : entrée fermée après 0.1.
- [ ] B.3 (M) Séries temporelles des éliminations d'objectif : la grandeur retenue en 0.3, son champ serveur par mode,
      `TimeseriesObjectiveCard`.
- [ ] B.4 (M) Limite d'historique (D-5) : réglage par joueur et par titre, respecté par le rattrapage (`historystate`) et
      l'onboarding ; écran selon 0.3 ; tests de service et d'interface.
- **Gate B :** gates Go et web, `make generate-types`, témoins 0.4 comparés, `go test -tags=integration ./internal/sync/...`
  pour B.4.

### Piste C — rejeu (web)

- [ ] C.1 (S) Commentaire de `MatchNemesisCards.logic.ts` (bots antagonistes) ; « 58 clés » du schéma ; deux copies du hook
      de largeur (`useElementWidth.ts`, `WeaponRecordsRuler.tsx`) réunies, ligne retirée de la liste datée du garde.
- [ ] C.2 (M) Fond Relief : lissage et ombrage arrêtés aux ruptures de hauteur, bord net d'un pixel (recette de Den, crédit
      gardé) ; coupe par étage et palettes inchangées ; ligne dans l'artefact des vérifications (plusieurs cartes).
- [ ] C.3 (M, découverte) Scène du rejeu reconstruite à chaque rendu : mesure (compte de reconstructions par image en
      lecture, test de rendu) ; mémoïsation des calques ; l'horloge de la barre après bascule de cadre en pause ne dépend
      plus d'un effet de bord ; vérification EN LECTURE.
- [ ] C.4 (S) Répliques : durée d'une bulle à 4× ; bouton épinglé des répliques sur un rejeu sans réplique nommée ; mémoire
      des voix mesurée dans un navigateur par le pilote (instance isolée).
- [ ] C.5 (S, H) Une dizaine de constantes web nommées « M » réglées sur des unités du jeu : renommées, comportement inchangé.
- [ ] C.6 (M, découverte) Corps supprimés sans mort (128) : preuve (D-13) sur films nommés ; cause dans LevelUp (fil) ou
      dans le décodeur (versée en F4) ; plus de ligne « mort » non prouvée dans le fil.
- **Gate C :** gates web, vérification EN LECTURE sur deux rejeux, lignes ajoutées à l'artefact des vérifications.

### Piste D — serveur, authentification, synchronisation (Go ; `-tags=integration` au gate)

- [ ] D.1 (M) Pool de jetons : retrait de consentement pendant une reconnexion pris en compte (ADR 0038) ; plafond tenu
      pendant le remplissage ; les deux tests instables nommés par `-race -count=N`, puis corrigés ; `pool.go` sous 500 lignes.
- [ ] D.2 (S, user) Connexion Microsoft du bureau (`redirect_uri`) : ligne dans l'artefact des vérifications ; entrée close
      sur le constat du user.
- [ ] D.3 (S) Étape de démarrage « comptes » : libellé retiré ou reformulé (fr et en).
- [ ] D.4 (S) Compteur des coups d'envoi branché à l'écriture acquittée par la file.
- [ ] D.5 (S) Rejeu des événements d'un match déjà rempli : statut juste au lieu de « no_film ».
- [ ] D.6 (S) Halo 5 : commentaire de `capture.go` corrigé ; `DELETE` de `events_backfill_surfaces.go` sur `highlight_events`
      passé par la voie d'écriture admise.
- **Gate D :** gates Go, `go test -race -count=20 ./internal/platform/auth/pool/...`,
  `go test -tags=integration ./internal/sync/... ./internal/scheduler/...`, revue adversariale (authentification).

### Piste E — hygiène et tests (H pour les items marqués)

- [ ] E.1 (S, H) `checkpoint_single_site_test.go` et `no_inline_per_minute_test.go` indifférents à l'année.
- [ ] E.2 (S) Garde des processus enfants étendue à `pkg/` (D-11), `pkg/duckdbbackup` par le helper.
- [ ] E.3 (S, H) `mapcatalog/store.go` : `slog.WarnContext` avec contexte.
- [ ] E.4 (S, H) `scripts/check_test_baseline.sh` et `archlint/no_unbounded_film_loop_test.go` : anciens noms retirés.
- [ ] E.5 (S) `TestWeaponLabels_ArtefactReelDuPoste` décompresse le rejeu ; les deux gardes de confidentialité limités aux
      fichiers suivis par git ; `encountersFormat.guard.test.ts` allégé ou délai relevé, motif écrit.
- [ ] E.6 (S) `TestBackfillRegistryNames_BaseTenueParUnAutreProcessus` : essai de reproduction sous charge
      (`-count=50`, suites en parallèle) ; corrigé si reproduit, sinon `[!]` avec la sortie.
- [ ] E.7 (S, découverte) Libellé de garde-rail qui décrit l'ancien comportement : recherche sur les messages des gardes
      contre leur code ; corrigé si trouvé, sinon `[!]` avec la liste relue.
- [ ] E.8 (S, H) `docs/COMMANDS.md` (EN et FR) : `chatter-build` se lance par `go run` (faux positif d'antivirus sur
      l'exécutable bâti).
- [ ] E.9 (S, découverte) Test de l'ouvrier réel de la file de génération : cadence de 100 ms remesurée sur l'horloge du
      jeu, valeur attendue corrigée ou motif.
- [ ] E.10 (S, D-17) Test du rattrapage du coup d'envoi qui ne teste rien : la réécriture non commitée de
      `LevelUp-wt-kickoff` reprise sur la piste (copie du diff, sauvé le 2026-11-29 dans
      `.ai/annexes_backlog_1129/e10_test_coup_d_envoi_non_commite.diff` ; pas de cherry-pick de la branche), le test doit échouer
      si `Persist` ne rend pas l'échec (mutation vérifiée) ; puis jonctions contrôlées, worktree retiré dans un tour à part,
      branche locale supprimée.
- **Gate E :** gates Go et web, `go test ./...` complet, `go test -tags=integration ./internal/sync/kickoff/...`.

## 5. Décodeur (dépôt `halo-infinite-film-decoder`, D-12)

Gates de chaque sous-piste : tests de la brique, banc des films, zéro faux positif sur les films hors du mode visé,
compte avant / après par film dans l'annexe. Toute règle est générale et validée sur le parc, jamais un correctif par film.

### F1 — objectifs : drapeau et zones

- [ ] F1.1 (M) Grande bataille, 45 films sans calque de portages : règle de reconnaissance qui ne suppose pas que les
      rafales comptent des captures ; mesure sur les 45 films et sur tout film hors drapeau (0 faux positif).
- [ ] F1.2 (M) Porteurs faux au-delà de 8 sièges : porteur précédent bot arrivé en cours de match, premier occupant d'un
      siège non nommé, cartes à 6 socles.
- [ ] F1.3 (S) `carrierTeamUnknown` renommé selon ce qu'il mesure (schéma).
- [ ] F1.4 (S) `gaugeReads` et compteurs de rejet de la jauge sur la même base (schéma).
- [ ] F1.5 (M à L) Marqueurs d'objectifs : la lettre des zones de `piste/bl-zones` intégrée, état et équipe des marqueurs
      publiés, deux compteurs de couverture, compteur d'accord avec le rang dans `coverage.zones` ; compteurs de zones des
      anciens builds bornés par build (lecteur Go des définitions, Rust de Den en témoin, crédit).
- [ ] F1.6 (S, découverte) Compteur des émissions jetées gonflé hors Drapeau : enregistreur à part pour la passe du verdict
      de mode ; compteurs publiés inchangés (témoin).

### F2 — actions de score (Opus pour F2.2 et F2.3)

- [ ] F2.1 (M) Assaut : explosion de la bombe et bonus nommés par l'arbre des actions du mode lu dans les fichiers du jeu ;
      sans nom prouvé, rien n'est publié et l'item est `[!]` avec la preuve.
- [ ] F2.2 (L, Opus) Arbre des actions sur la version précédant `HI_1_11_0` : table des genres de la vue A de `HI_1_10_0`.
- [ ] F2.3 (L, Opus) 34 Grandes batailles à drapeau : source du groupe de scripts dans les fichiers du jeu.
- [ ] F2.4 (S) Temps forts « mode » en Extraction : un film d'Extraction du parc mesuré ; `[!]` s'il n'y en a aucun.
- Verdict « lecture complète » juste dans chaque mode traité ; tant qu'il est faux, le détail daté reste masqué.

### F3 — builds anciens et grammaire

- [ ] F3.1 (M) Genres 13, 27, 93 et 117 : abstentions de 27 en 1.12 et 117 en 1.11 levées sur d'autres films ; largeurs en
      1.10 cherchées.
- [ ] F3.2 (M) Nom court des répliques avant `HI_1_12_0` : décalage prouvé par build (hachage ou accord à 100 % sur un
      échantillon large), garde de build ouverte là où c'est prouvé.
- [ ] F3.3 (M) Limites des calques v1.6.x et découvertes des gestes : gestes sur 1.9 à 1.11 ; accroupis et glissades
      au-delà de 7 films ; saut sur les films à 30 Hz ; sens des quatre booléens d'un rechargement. Chaque point publié ou
      `[!]` avec la preuve.
- [ ] F3.4 (S) Profil `HI_1_5_1` : ajouté avec preuve sur le film `58e6f72a`, ou écart gardé nommé et compté.
- [ ] F3.5 (S, découverte) Coup d'envoi environ 0,9 s plus tôt sur trois anciens builds : cause établie dans le film.

### F4 — vies, identités, véhicules, équipement

- [ ] F4.1 (S à M) Vie sans tracé : liste du parc des joueurs dont les morts dépassent les tracés, cause, correctif.
- [ ] F4.2 (S) « Vies publiées sans identité » sur 4 films du banc : compte par film et par occupant, absence de lecture ou
      état normal du jeu.
- [ ] F4.3 (S) Cinq pièces montées sans porteur sur trois films : cause, correctif ou repli nommé.
- [ ] F4.4 (S à M) 33 collages de projectile sur un véhicule sans cible : recoupement par la position ou repli nommé.
- [ ] F4.5 (S) Équipement : place reprise à l'image même du lâcher, et poses lues « ou juste avant » contre la lecture
      stricte du site ; une seule règle des deux côtés (décodeur et `rosterLogic`).
- [ ] F4.6 (S) Part de C.6 qui relève du décodeur, s'il y en a une.

### F5 — outillage, tests, documentation

- [ ] F5.1 (S) `medalLabels` déclaré dans le document du décodeur.
- [ ] F5.2 (M) Nom des options de variante : recherche dans l'exécutable du jeu des 30 hachages ; publié si trouvé, `[!]`
      avec la preuve sinon.
- [ ] F5.3 (M) Format des jeux d'entrées figés étendu au complément du fichier de faits ; budget des fixtures de contrat.
- [ ] F5.4 (M) Borne de fils tenue (`Fils` partagé entre les voies), temps mesuré avant / après à 1, 2, 4 et 8 fils.
- [ ] F5.5 (S, H) Lots de CI `film-grammar-lourd` et `film-replay-reste` recoupés sous 6 minutes chacun.

### F7 — tirs (D-10)

- [ ] F7.1 (M) Part des joueurs à lecture suffisante recomptée sur le parc régénéré ; causes des écarts (bilan par joueur,
      `shotStats.coverage`) dans l'annexe ; aucune règle de tir changée.
- [ ] F7.2 (S) Les deux replis de précision tenus par LevelUp retirés de la déclaration (`decfilm/replis_obsoletes.go`).

### F6 — version v1.7.0 (après F1 à F5 et F7)

- [ ] F6.1 Intégration des sous-pistes dans `feat/v1.7.0` ; README à `@v1.7.0`.
- [ ] F6.2 Empreintes `replay-equiv` refigées (après G.1) ; gate du corpus (après G.1b) ; perte = bloquant.
- [ ] F6.3 Notes de version (chaque changement de sortie), tag `v1.7.0`, release GitHub ; CI de la brique verte.
- **Gate F :** tests et CI de la brique verts, gate du corpus vert ou décisions inscrites dans sa configuration, revue
  adversariale du diff de la version.

## 6. Piste G — LevelUp autour du décodeur

- [ ] G.1 (S, avant F6) `cmd/replay-equiv` : empreinte des joueurs du tableau des scores et de leurs stats.
- [ ] G.1b (S, avant F6) `cmd/replay-corpus-gate` : `padDating` et `groundWeapons` comparés par famille de socle.
- [ ] G.2 (S) Montée du `require` à v1.7.0 ; liste des champs « servis seuls » vidée (`internal/testutil/replay_servis_seuls.go`).
- [ ] G.3 (M) Retrait de l'ancienne précision par film : `sync/killcollector/hits.go`, mapper, persister, table
      `match_weapon_hit_distance` (inventaire `.ai/V8.3/annexes_backlog_1117/verification_0_3.md`, section F), avec leurs
      tests ; `ConfigureFilmAccuracy` supprimé.
- [ ] G.4 (S) `backfill-killsource` : vies, placement et tirs comparés sur 30 films copiés ; révisions de grammaire et de
      profil dans la décision de saut si la comparaison le demande.
- [ ] G.5 (M) Écarts du gate du corpus depuis la v1.3.9 : six témoins remesurés sur v1.7.0, cause de chaque écart restant
      dans le film, zéro repli actif visé.
- [ ] G.6 (user) Régénération du parc : go du user, un film à la fois (jamais en lot).
- [ ] G.7 (user) `levelup backfill-killsource` sur le poste : recalcule aussi la part « hors radar » de l'Emprise (entrée
      « mètres », reste 1).
- **Gate G :** gates Go, `go test -tags=integration ./internal/sync/... ./internal/persist/... ./internal/migration/...`,
  `replay-equiv` et gate du corpus sur le parc régénéré, CI de la release.

## 7. Clôture

- [ ] Z.1 Suite web complète une fois (`npx vitest run`), `go test ./...`, `go test -tags=integration ./...`.
- [ ] Z.2 Revue finale Fable et deux Sonnet du diff cumulé (skills `adversarial-review` et `levelup-revue`), une ronde ; P0 et
      P1 corrigés, P2 au backlog.
- [ ] Z.3 Skills `delivery-checklist` et `levelup-livraison` ; CI de la release lue.
- [ ] Z.4 Backlog (entrées traitées en « Récemment complété ») ; registre des reports ; journal ; gestes de production ;
      lignes de l'artefact des vérifications ; caches de compilation rendus (`scripts/disk-hygiene.ps1 -Lot bl29-<piste> -Apply`) ;
      worktrees retirés dans un tour à part, jonctions d'abord.

## 8. Blocages connus

- Gestes du user (D-15) : écritures sur la base du poste, régénération, vérifications à l'écran, `main`.
- La 8.3.0 attend aussi le rejeu 3D (accord du contributeur) et les 17 vérifications à l'écran du plan du 24 novembre.
- F2.1, F2.3, F5.2 dépendent de données des fichiers du jeu : un résultat négatif prouvé est une clôture valide.

## 9. Découvertes

(vide)

## 10. Reprise de session

Lire ce fichier (statuts, résultats sous chaque item), les annexes de l'étape 0, puis `git log --oneline -10` sur
`feat/backlog-2026-11-29` et sur `feat/v1.7.0` du décodeur, et `ListAgents`. Reprendre au premier item non coché de chaque
piste dont la dépendance est close.

## 11. Journal d'exécution

- 2026-11-29 — plan écrit ; décisions D-2 à D-7 prises par le user le même jour ; backlog mis à jour (D-2, D-3, D-6, D-7).
- 2026-11-29 — go du user ; D-16 (maquettes retirées) et D-17 (worktree du coup d'envoi, item E.10) ajoutées.
