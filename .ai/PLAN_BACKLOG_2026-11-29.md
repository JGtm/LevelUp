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
- **D-18 — conventions appliquées à l'étape 0 du décodeur (pilote, 2026-11-29, règles déjà posées par le user).** Les
  tables de Den se reprennent sans redemander, toujours créditées (F5.2). Promesse de compatibilité de la v1 (ADR 0043) :
  un champ ou une constante publiés ne se retirent ni ne se renomment à sec ; le nouveau nom s'ajoute, l'ancien reste
  déprécié (F1.3, F1.4, F7.2). Toute sous-piste n'AJOUTE que des champs (rejeu 3D du contributeur). Les sous-pistes ne
  touchent ni les révisions, ni la chronique, ni les références figées : le pilote les refige une fois en F6.
- **D-19 — découpage du décodeur (étape 0).** Vague 1 : `drapeau` (F1.3, F1.4, F1.1, F1.2 ; Sonnet), `score` (F3.4, F3.1,
  F2.2, F2.3, F2.1 ; Opus), `vies` (F4.2, F4.1, F4.3, F4.4, compteurs de socles par famille pour G.1b ; Sonnet). Vague 2 :
  `zones` (F1.5, par copie des deux fichiers de `piste/bl-zones`, jamais par fusion de cette branche), `gestes` (F3.5,
  F3.3, F3.2), `outils` (F5.2, F5.4, puis F5.3). Hors worktree de la brique : F2.4, F4.6, F7.1, G.4, G.5.
- **D-20 — décodages de films pour mesurer (user, 2026-11-29 : « Un film à la fois »).** Les agents peuvent décoder des
  films du poste pour leurs mesures, un seul à la fois sur toute la machine : chaque décodage passe par le lanceur
  `Scripts/dec-v170-recup/decode-solo.ps1` (verrou exclusif partagé, 4 Go libres exigés ; essayé le 2026-11-29 : un second
  lancement attend la fin du premier). Consignes : `.ai/annexes_backlog_1129/consignes_decodeur.md`.
- **D-24 — régénération du parc (user, 2026-11-29, « Tu as mon accord pour regen le parc »).** Accord donné pour G.6 ;
  elle se lance après la publication de la v1.7.0 et la montée du `require` dans la release, sauvegarde d'abord, un film à la
  fois, puis les passes dérivées.
- **D-23 — gate du corpus de la v1.7.0 (user, 2026-11-29).** Les 3 FAUX sont acceptés (`c75f33b8` vie de plus en mode à
  manches, `111fa685` vie de deux images, `4f77afc1` deux replis du drapeau sur un film désormais reconnu), avec les filets
  des mêmes vies de plus ; `gestures.withoutPlayer` accepté témoin par témoin, la feuille reste en échec. Deux recherches
  au backlog (replis du drapeau sur un film 1.13 ; gestes sans index de joueur, abandon si le défaut ne touche que des
  builds trop anciens).
- **D-22 — morts sans trajet (2026-11-29, message du user : « je suis ok avec ta reco »).** Les corps que le film
  n'écrit à aucune position (cause A de F4.1, 70 des 88 morts sans vie) restent comptés par
  `coverage.tracks.bodiesWithoutPosition`, sans vie publiée ; pas de recherche dans l'état de création en v1.7.0.
- **D-21 — gate 0 tranché par le user (2026-11-29, recommandations retenues).** B.3 : une courbe « éliminations liées à
  l'objectif par match à objectif », tous modes réunis, aides sur le VIP à part, détail par mode en tuiles de cumul.
  B.4 : dans Réglages, fiche de synchronisation, par titre (« Tout l'historique », « Depuis le… », « Les … derniers
  matchs »), même choix à l'onboarding ; resserrer ne supprime rien, élargir relance le rattrapage. A.4 : rien ne change,
  la requête est rejouée sur la production (gestes) ; si elle touche des humains, la durée du match remplace les 600 s.
  A.5 : mesure sur 20 matchs ; effet visible = recalcul groupé à la synchronisation suivante, sinon la limite reste,
  mesure écrite dans l'ADR 0050. Écartés : A.8 (20 ms au pire), B.2 (D-9), A.6 réduit au contrôle des lecteurs de
  l'heure de fin de l'API.

## 2. Orchestration et coût

- Pilote : cette session. Elle ne code pas, relit chaque compte rendu sur pièces, intègre, lance la suite web complète
  une fois et lit la CI après chaque poussée.
- Modèles : **Fable** pour l'étape 0 (deux agents en parallèle, LevelUp et décodeur) et la revue finale ; **Sonnet** par
  défaut ; **Haiku** pour les items marqués (H). **Opus** pour F2.2 et F2.3 (motif : lecture de la grammaire sur des
  builds où des milliers de trames s'arrêtent, recherche longue où un faux pas produit une heuristique).
- Borne : 4 agents d'écriture à la fois sur LevelUp, 3 sur le décodeur.
- Chemin critique : étape 0 → gate 0 (décisions du user) → pistes F et G.1 → F6 (version) → G.2 à G.7 → clôture. Les
  pistes A à E tournent en parallèle de F.
- Fichiers partagés : `features/match-replay` (C seule ; la piste C part APRÈS la fusion dans la release du plan
  `.ai/PLAN_RETOURS_ECRAN_2026-11-29.md` de la session levelup-a3, qui touche le rejeu, le fond Relief, Escouade,
  Tendances, Tactique et Carrière, message reçu le 2026-11-29 ; la partie web de B.3, page des séries temporelles, attend
  la même fusion) ; `internal/sync` (A et D : A fusionne d'abord) ;
  `apps/go-api/go.mod` (G seule).
- Coût estimé : 2 agents Fable (étape 0), environ 32 agents Sonnet, 2 Opus, 6 Haiku, des revues adversariales par lot à
  risque (A, D, F6), une revue finale Fable et deux Sonnet. Plus lourd que le plan du 24 novembre.

## 3. Étape 0 — instruction sur pièces (Fable, lecture seule)

Rendu : `.ai/annexes_backlog_1129/etape0_levelup.md` et `etape0_decodeur.md`. Pour chaque item : le défaut existe-t-il
encore sur la tête (fichier et ligne), sa mesure, les fichiers à toucher, l'effort, et pour les découvertes la preuve
(D-13).

- [x] 0.1 (2026-11-29, annexe `etape0_levelup.md` ; 35 à faire, 2 déjà faits, 3 à écarter ; trois constats recontrôlés par
      le pilote : lecteur de `medal_name`, `hits.go` absent, commentaire Halo 5 corrigé) LevelUp : les items des pistes A à
      E et G, une ligne chacun ; D-8, D-9, D-11 contrôlés.
- [x] 0.2 (2026-11-29, annexe `etape0_decodeur.md` ; 18 à faire, 4 déjà faits, 8 recherches à issue incertaine, 2 sans
      objet ; six constats recontrôlés par le pilote : F1.6, F5.1, F7.2, F5.5, F7.1, G.1) Décodeur : les items des pistes F1
      à F7, une ligne chacun ; état des branches du dépôt (`piste/bl-zones` et les autres) ; aucun conflit avec la scène 3D
      du contributeur (aucun champ qu'elle lit n'est retiré ni renommé ; consigne : ajouts seulement).
- [x] 0.3 (2026-11-29, tranché : D-21) Propositions à trancher par le user, rédigées pour être lues seules : grandeur des séries temporelles des
      éliminations d'objectif (B.3) ; emplacement et libellés de la limite d'historique (B.4) ; sort des notes quand le
      temps de jeu manque (A.4) ; limite de la révision des notes (A.5).
- [x] 0.4 (2026-11-29, annexe `etape0_levelup.md` section 4 : comptes SQL sur copie et tests qui couvrent les pages ; les
      témoins des citations par joueur sont pris en tête de A.1, ceux de `replay-equiv` et du gate du corpus en tête de la
      piste G) Témoins avant des pistes A et B.
- **Gate 0 :** deux annexes écrites, chaque item classé « à faire », « déjà fait » ou « à écarter (motif) » ; le user
  tranche 0.3 et les écarts proposés en une fois. Aucune piste ne code avant.

## 4. Pistes LevelUp

Gates communs. Go : `go build ./... && go vet ./...`, tests des paquets touchés, `go test ./internal/archlint/...`,
`make go-api-lint`. Web : `make check-types`, `npx vitest run <dossiers touchés> --maxWorkers=2`,
`node tools/lint-cross-feature-imports.mjs`. Toute chaîne d'interface dans chaque langue de `config/locales.toml`.

### Piste A — données (Go ; `-tags=integration` au gate)

- [x] A.1 (S) « Annexion forcée » : confirmer sur un match de Bases (compte du joueur contre compte du match), filtrer sur
      le joueur, tests ; recalcul `levelup backfill --citations-recompute-all` sur une copie, puis geste du user (D-15).
- [x] A.2 (M) Temps de jeu écrêté (étape 0 : le critère rejoué en retrouve 18, pas 35 ; le critère d'origine n'est écrit
      nulle part : la liste se refait et s'écrit en tête de l'item) : commande de reprise qui relit les statistiques de ces matchs auprès de
      Halo, réécrit temps de jeu ET durée du registre par `persist.KickoffPersister` (ADR 0050), puis rejoue la Mainmise
      (`levelup backfill-lead-share --force --match …`). Essai sur copie ; passage sur le poste = geste du user ; production
      dans les gestes.
- [x] A.3 (S) Temps forts « mode » sans code (D-8 ; étape 0 : aucun des huit lecteurs ne lit le code) : un test qui fige
      cette indépendance.
- [x] A.4 (S, découverte) Notes quand le temps de jeu manque (600 s supposées, replis R11 à R14) : décision 0.3, puis
      correctif et constante de révision (ADR 0047) si la formule change.
- [x] A.5 (S, découverte) Limite de la révision des notes (ADR 0050) : décision 0.3 ; si retenu, la publication d'un
      rejeu qui change un temps de jeu rejoue les notes du joueur.
- [x] A.6 (S, réduit par D-21 : l'API finit environ 29 s après le jeu sur 442 matchs, aucune valeur fausse
      trouvée) Contrôle des lecteurs de `end_time` : aucun ne la prend pour la fin du jeu, ou correction. Ancien libellé : durée de l'API différente de « fin moins début » sur 437 matchs : preuve (D-13), cause, puis
      correctif par la voie admise ou motif écrit.
- [x] A.7 (M, découverte) Colonnes mortes du registre des matchs (`t0_quality`, `film_match_start_ms`,
      `playable_duration_seconds`) : preuve qu'aucun lecteur ni écrivain ne reste, reconstruction de la table par la
      recette de `internal/migration/append_only_rebuild.go`, témoins avant / après (comptes et clé) ; passage sur le poste
      = geste du user ; production dans les gestes.
- [!] A.8 (écarté par le user, D-21 : la lecture coûte environ 20 ms pour le joueur le plus chargé, étape 0) Lignes d'objectif rechargées à chaque passage post-sync : mesure du passage sur la base du poste ;
      correctif (matchs à noter et fenêtre de leur chaîne) seulement si la mesure montre un coût, sinon `[!]` avec la mesure.
- **Gate A :** gates Go, `go test -tags=integration ./internal/persist/... ./internal/sync/... ./internal/migration/...`,
  témoins 0.4 comparés, revue adversariale du diff de la piste (écritures).

### Piste B — page du match, contrat, historique

- [x] B.1 (S) Restes du plan du 24 novembre, réduits par l'étape 0 : `raw_json.medal_name` RESTE écrit (lecteur de
      production : la clé du rejeu des événements, `persist/events_completion_surplus.go:18`, recontrôlé ; l'arrêter
      doublerait les médailles) ; `LookupMedalMetaByName` et `mapMatchSummaries` ont un appelant et restent ; seul
      `MatchHistoryService.dataAdapter` est supprimé ; pied de grille vide au lieu de « 0 » pour une colonne sans valeur ;
      snapshot de surface du contrat à jour.
- [!] B.2 (écarté par le user, D-21 : champ produit par le décodeur, règle 18) `scoreActions[].target`.
- [x] B.3 (M) Séries temporelles des éliminations d'objectif : la grandeur retenue en 0.3, son champ serveur par mode,
      `TimeseriesObjectiveCard`.
- [x] B.4 (M) Limite d'historique (D-5) : réglage par joueur et par titre, respecté par le rattrapage (`historystate`) et
      l'onboarding ; écran selon 0.3 ; tests de service et d'interface.
- **Gate B :** gates Go et web, `make generate-types`, témoins 0.4 comparés, `go test -tags=integration ./internal/sync/...`
  pour B.4.

### Piste C — rejeu (web)

- [x] C.1 (S) Commentaire de `MatchNemesisCards.logic.ts` (bots antagonistes) ; « 58 clés » du schéma ; deux copies du hook
      de largeur (`useElementWidth.ts`, `WeaponRecordsRuler.tsx`) réunies, ligne retirée de la liste datée du garde.
- [x] C.2 (M) Fond Relief : lissage et ombrage arrêtés aux ruptures de hauteur, bord net d'un pixel (recette de Den, crédit
      gardé) ; coupe par étage et palettes inchangées ; ligne dans l'artefact des vérifications (plusieurs cartes).
- [x] C.3 (M, découverte) Scène du rejeu reconstruite à chaque rendu : mesure (compte de reconstructions par image en
      lecture, test de rendu) ; mémoïsation des calques ; l'horloge de la barre après bascule de cadre en pause ne dépend
      plus d'un effet de bord ; vérification EN LECTURE.
- [x] C.4 (S) Répliques : durée d'une bulle à 4× ; bouton épinglé des répliques sur un rejeu sans réplique nommée ; mémoire
      des voix mesurée dans un navigateur par le pilote (instance isolée).
- [x] C.5 (S, H) Une dizaine de constantes web nommées « M » réglées sur des unités du jeu : renommées, comportement inchangé.
- [x] C.6 (M, découverte) Corps supprimés sans mort (128) : preuve (D-13) sur films nommés ; cause dans LevelUp (fil) ou
      dans le décodeur (versée en F4) ; plus de ligne « mort » non prouvée dans le fil.
- [x] C.7 (S, depuis F4.5) Usage d'équipement : les poses lues par le site comme par le décodeur (« la vie qui couvre
      l'image, ou juste avant »), pour que l'« utilisé » du mur soit le même sur la page du match et dans les Sessions.
- **Gate C :** gates web, vérification EN LECTURE sur deux rejeux, lignes ajoutées à l'artefact des vérifications.

### Piste D — serveur, authentification, synchronisation (Go ; `-tags=integration` au gate)

- [x] D.1 (M) Pool de jetons : retrait de consentement pendant une reconnexion pris en compte (ADR 0038) ; plafond tenu
      pendant le remplissage ; les deux tests instables nommés par `-race -count=N`, puis corrigés ; `pool.go` sous 500 lignes.
- [ ] D.2 (S, user) Connexion Microsoft du bureau (`redirect_uri`) : ligne dans l'artefact des vérifications ; entrée close
      sur le constat du user. Ligne ajoutée à l'artefact des vérifications le 2026-11-29 (ordre 1011) ; attend le constat.
- [x] D.3 (S) Étape de démarrage « comptes » : libellé retiré ou reformulé (fr et en).
- [x] D.4 (S) Compteur des coups d'envoi branché à l'écriture acquittée par la file.
- [x] D.5 (S) Rejeu des événements d'un match déjà rempli : statut juste au lieu de « no_film ».
- [x] D.6 (S) Halo 5 (étape 0 : le commentaire de `capture.go` est déjà corrigé) : `DELETE` de
      `events_backfill_surfaces.go` sur `highlight_events` passé par la voie d'écriture admise ; le commentaire voisin
      « tables sans index » (ligne 95, faux) corrigé.
- **Gate D :** gates Go, `go test -race -count=20 ./internal/platform/auth/pool/...`,
  `go test -tags=integration ./internal/sync/... ./internal/scheduler/...`, revue adversariale (authentification).

### Piste E — hygiène et tests (H pour les items marqués)

- [x] E.1 (S, H) `checkpoint_single_site_test.go` et `no_inline_per_minute_test.go` indifférents à l'année.
- [x] E.2 (S) Garde des processus enfants étendue à `pkg/` (D-11), `pkg/duckdbbackup` par le helper.
- [x] E.3 (S, H) `mapcatalog/store.go` : `slog.WarnContext` avec contexte.
- [x] E.4 (S, H) `scripts/check_test_baseline.sh` et `archlint/no_unbounded_film_loop_test.go` : anciens noms retirés.
- [x] E.5 (S) `TestWeaponLabels_ArtefactReelDuPoste` décompresse le rejeu ; les deux gardes de confidentialité limités aux
      fichiers suivis par git ; `encountersFormat.guard.test.ts` allégé ou délai relevé, motif écrit.
- [!] E.6 (S) `TestBackfillRegistryNames_BaseTenueParUnAutreProcessus` : essai de reproduction sous charge
      (`-count=50`, suites en parallèle) ; corrigé si reproduit, sinon `[!]` avec la sortie.
- [x] E.7 (S, découverte) Libellé de garde-rail qui décrit l'ancien comportement : recherche sur les messages des gardes
      contre leur code ; corrigé si trouvé, sinon `[!]` avec la liste relue.
- [x] E.8 (déjà fait, étape 0 : la documentation lance déjà `chatter-build` par `go run`, en anglais et en français)
      `docs/COMMANDS.md` : `chatter-build` par `go run`.
- [x] E.9 (S, découverte) Test de l'ouvrier réel de la file de génération : cadence de 100 ms remesurée sur l'horloge du
      jeu, valeur attendue corrigée ou motif.
- [x] E.10 (S, D-17) Test du rattrapage du coup d'envoi qui ne teste rien : la réécriture non commitée de
      `LevelUp-wt-kickoff` reprise sur la piste (copie du diff, sauvé le 2026-11-29 dans
      `.ai/annexes_backlog_1129/e10_test_coup_d_envoi_non_commite.diff` ; pas de cherry-pick de la branche), le test doit échouer
      si `Persist` ne rend pas l'échec (mutation vérifiée) ; puis jonctions contrôlées, worktree retiré dans un tour à part,
      branche locale supprimée.
- [x] E.11 (S, H, après G.2) Lots de CI `film-grammar-lourd` et `film-replay-reste` de `.github/ci/go-shards.txt`
      Mesuré sur la CI de la release (run 46328236686) : `film-grammar-lourd` 4 min 02, `film-replay-reste` 4 min 28, pour
      un délai de 10 min ; rien à recouper.
      recoupés (environ 8 minutes pour un délai de 10), mesure des durées sur la CI de la release.
- **Gate E :** gates Go et web, `go test ./...` complet, `go test -tags=integration ./internal/sync/kickoff/...`.

## 5. Décodeur (dépôt `halo-infinite-film-decoder`, D-12)

Gates de chaque sous-piste : tests de la brique, banc des films, zéro faux positif sur les films hors du mode visé,
compte avant / après par film dans l'annexe. Toute règle est générale et validée sur le parc, jamais un correctif par film.

### F1 — objectifs : drapeau et zones

- [x] F1.1 (M) Grande bataille, 45 films sans calque de portages : règle de reconnaissance qui ne suppose pas que les
      rafales comptent des captures ; mesure sur les 45 films et sur tout film hors drapeau (0 faux positif).
      Sous-piste `drapeau` : le film de drapeau se reconnaît au script de mode déclaré dans son chunk 0 ; rafales = repli
      quand l'appelant ne donne pas les scripts. Parc : 236 films déclarent le script (190 reconnus avant, 236 après), 0
      faux positif sur les 1 221 autres ; 4 contrôles hors drapeau décodés identiques ; 8 films : 168 -> 216 joueurs justes
      sur 226, erreur du temps de porteur 1 333 s -> 256 s. Mesuré sans les scripts côté LevelUp : à remesurer en G.2.
- [x] F1.2 (M) Porteurs faux au-delà de 8 sièges : porteur précédent bot arrivé en cours de match, premier occupant d'un
      siège non nommé, cartes à 6 socles.
      Premier occupant non nommé `[x]` : nommé par l'entrée de l'entité (compteur `namedByEntry`), 13 films, 80 prises ;
      12 films décodés, 147 -> 157 joueurs justes sur 172, aucun juste devenu faux. Bot arrivé en cours `[x]` : sa vie se
      range sous son `bid`, `noTrack` 1 -> 0 et 3 -> 0. Six socles `[!]` : non reproduit (10 films, six drapeaux publiés
      partout, `5f90df2e` décodé inchangé). Restes : 2 films dont l'occupant est un bot que rien ne nomme (Découvertes).
- [x] F1.3 (S) `carrierTeamUnknown` renommé selon ce qu'il mesure (schéma). Nom neuf `flagNotNamedByTeam` (32 = 32 sur `390b1de5`,
      recontrôlé) ; l'ancien reste au schéma, déprécié, et s'écrit en double pendant la v1.x (décision du pilote, D-18 : un
      lecteur qui ignore le nom neuf ne doit pas lire 0) : fait à l'intégration F6.1.
- [x] F1.4 (S) `gaugeReads` et compteurs de rejet de la jauge sur la même base (schéma). `gaugeWalkReads` existait ; `gaugeReadsPlaced` ajouté :
      259 + 247 = 506 = 7 + 18 + 0 + 481 sur `390b1de5` (recontrôlé par le pilote dans le document).
- [x] F1.5 (M à L) Marqueurs d'objectifs : la lettre des zones de `piste/bl-zones` intégrée, état et équipe des marqueurs
      publiés, deux compteurs de couverture, compteur d'accord avec le rang dans `coverage.zones` ; compteurs de zones des
      anciens builds bornés par build (lecteur Go des définitions, Rust de Den en témoin, crédit).
      Sous-piste `zones` (commits `573ff61`, `aa2b2bb`) : contrôle de la lettre copié de `piste/bl-zones` ; `coverage.zones`
      gagne marqueurs, lettres lues, accordées, sans rattachement ; 24 films de Bases décodés (plafond), 72 lettres sur 72
      accordées, `zoneStates` identique à l'octet sur 27 films, films hors zones identiques (recontrôlé : 29 tests neufs
      verts, aucun xuid, compteurs relus dans un document). Calque neuf `zoneMarkers[]` (lettre, équipe qui tient, équipe
      qui capture) ; faits persistés 31 -> 32. Lecteur des définitions d'emplacements `[x]` (identique au témoin de Den sur
      47 films, présent aussi sur 1.8 à 1.11) ; compteurs bornés par build `[!]` (les deux films visés n'ont pas
      d'identification) ; composant `i19` `[!]` (largeur non prouvée, inutile au contrôle). Les 53 autres films de Bases se
      mesurent après G.6.
- [x] F1.6 (déjà fait par la v1.6.0, étape 0 : la passe du verdict de mode lit sur un essai et n'adopte ses diagnostics que
      sur un film à drapeau, `replay/build_objectives_live.go:156-167`, recontrôlé par le pilote) Compteur des émissions
      jetées gonflé hors Drapeau : enregistreur à part pour la passe du verdict de mode.

### F2 — actions de score (Opus pour F2.2 et F2.3)

- [!] F2.1 (M) Assaut : explosion de la bombe et bonus nommés par l'arbre des actions du mode lu dans les fichiers du jeu ;
      sans nom prouvé, rien n'est publié et l'item est `[!]` avec la preuve.
      Sous-piste `score` : aucun script d'Assaut multijoueur dans les 548 tags de script de l'installation, aucun nom
      d'explosion ni de bonus ; rien publié ; verdict « incomplet » juste sur les 8 films d'Assaut.
- [!] F2.2 (L, Opus) Arbre des actions sur la version précédant `HI_1_11_0` : table des genres de la vue A de `HI_1_10_0`.
      Écartés : largeur constante, quatre genres courts seuls, insertion avant le genre 107. Instrument par genre accordé
      par le pilote (6 décodages, hors code de production). Cause principale située : le tir (genre 36) ; lire son poids de
      composante sur 13 bits au lieu de 16 rend justes 214 fins fausses sur 272 (`d91e85b4`) et 642 sur 847 (`1c5c10cc`), mais
      casse 3 listes prouvées sur 3 015, écart rattaché à aucun champ : pas de correction (R-1). Abandon en l'état décidé par
      le pilote (33 films 1.10, verdict « incomplet » juste) ; reprise possible avec le lecteur du tir d'un exécutable 1.10
      (relevés `dec-v170-recup/score/f22/`, au registre des reports à la clôture).
- [!] F2.3 (L, Opus) 34 Grandes batailles à drapeau : source du groupe de scripts dans les fichiers du jeu.
      Aucun script d'évènements de mode dans l'installation (558 noms `.lua`, contrôle positif tenu) ; le film ne porte que
      les noms. Abandon décidé par le pilote (résultat négatif prouvé, section 8) : ni appel à l'API ni piste par hachage.
      Verdict « incomplet » juste sur les 76 films sans groupe reconnu.
- [!] F2.4 (S) Temps forts « mode » en Extraction : un film d'Extraction du parc mesuré ; `[!]` s'il n'y en a aucun.
      Pilote, sur les 1 457 rejeux publiés : groupe de scripts des actions de score lu par film, aucun `eevents.lua`
      (1 025 Slayer, 179 Drapeau, 77 Bases, 48 Bastion, 45 Grande bataille Slayer, 7 Oddball, 76 sans groupe reconnu :
      Grandes batailles à drapeau et Assaut, F2.1 et F2.3). Aucun film d'Extraction au parc : rien à mesurer.
- Verdict « lecture complète » juste dans chaque mode traité ; tant qu'il est faux, le détail daté reste masqué.

### F3 — builds anciens et grammaire

- [x] F3.1 (M) Genres 13, 27, 93 et 117 : abstentions de 27 en 1.12 et 117 en 1.11 levées sur d'autres films ; largeurs en
      1.10 cherchées.
      Genre 117 sur 1.11 `[x]` : 37 trames arrêtées sur 12 films, toutes fermées au bit ; `9d293550` et `e3a2c1e9` passent à
      « lecture complète » (recontrôlé dans les documents), somme des actions = score de l'API pour 26 sur 26 et 24 sur 24.
      Commit `c732088`. Genre 27 sur 1.12 `[!]` : 3 trames sur 145 films, sous le seuil de cinq. 13 et 93 : rien à lever.
      Partie 1.10 `[!]` : voir F2.2. La chronique (`replay/document_chronicle.go:4904`) se corrige en F6.
- [x] F3.2 (M) Nom court des répliques avant `HI_1_12_0` : décalage prouvé par build (hachage ou accord à 100 % sur un
      échantillon large), garde de build ouverte là où c'est prouvé.
      Commit `ed4c28c` : 1.11 prouvé (même son à L et L − 205, 294 couples sur 294, 57 films) : 0 -> 34 324 répliques nommées
      sur 35 325 ; 1.12 et 1.13 inchangés (test des 4 096 indices). 1.10 et 1.9 `[!]` : aucune disposition commune prouvée.
- [x] F3.3 (M) Limites des calques v1.6.x et découvertes des gestes : gestes sur 1.9 à 1.11 ; accroupis et glissades
      au-delà de 7 films ; saut sur les films à 30 Hz ; sens des quatre booléens d'un rechargement. Chaque point publié ou
      `[!]` avec la preuve.
      Commit `d8888f0` : gestes à toute cadence `[x]` (mêlée précédée d'un geste : 99,2 % à 60 Hz, 99,6 % à 30 Hz ; porte
      retirée, 118 films et 29 160 gestes publiés en plus ; `coverage.gestures.gated` déprécié, à 0). Accroupis et glissades
      `[!]` (6 films seulement annoncent ces états) ; saut à 30 Hz `[!]` (91,9 % contre 50,9 %, limite de l'enregistrement) ;
      booléens du rechargement `[!]` (deux bits constants, deux sans vérité).
- [x] F3.4 (S) Profil `HI_1_5_1` : ajouté avec preuve sur le film `58e6f72a`, ou écart gardé nommé et compté.
      Largeur de personnalisation 1 868 octets (seule qui ferme la table, le même balayage retrouve les deux largeurs
      connues), amorce de grenade de `HI_1_4_1`, empreinte de registre et format 23 ajoutés ; le rejeu se publie, 25 joueurs
      sur 25 en équipe juste. Commit `820262d`. En G.2 : `film_profiles.json` et `filmprofile/conformite_table21_test.go`.
- [x] F3.5 (S, découverte) Coup d'envoi environ 0,9 s plus tôt sur trois anciens builds : cause établie dans le film.
      Sous-piste `gestes`, commit `763b81a` : cause = première lecture d'horloge déjà entamée (12 films, pas « trois builds » ni
      `startRead`) ; coup d'envoi = plus tardif des départs déduits de la même marche ; +0,3 à +0,4 s sur ces films, les autres
      inchangés. Borne de 32 lectures éprouvée sans elle (R-2) : sans borne, la dérive de la minuterie (1 ms par lecture)
      fait passer 138 films sur 148 après leur départ lu ; borne gardée, contrat en commentaire (commit `cbb9a37`).

### F4 — vies, identités, véhicules, équipement

- [x] F4.1 (S à M) Vie sans tracé : liste du parc des joueurs dont les morts dépassent les tracés, cause, correctif.
      Sous-piste `vies`, recontrôlé par le pilote : 88 morts sans vie dans 65 films (liste
      `dec-v170-recup/vies/mesures/liste_f41.tsv`), deux causes. Cause B `[x]` : un corps créé après la dernière image-clé
      sortait de la bande des slots ; la bande se prolonge jusqu'à la dernière création lue (`233e34b9` 96 -> 102 vies,
      `220c00a6` 98 -> 99, `fb1a1a72` inchangé ; recompté par le pilote). Cause A `[!]` (70 des 88) : le corps existe mais le
      film n'écrit aucune position pour lui ; la position de départ est dans l'état de création, que le décodeur ne lit
      qu'en partie : compteur `coverage.tracks.bodiesWithoutPosition` ajouté, aucune vie publiée (R-3 : pas de vie sans
      points, qui toucherait les lecteurs web). Le critère « 145 vies sur `fb1a1a72` » n'est pas atteignable (cause A). Cause A laissée
      comptée, sans vie publiée : accord du user le 2026-11-29 (D-22).
- [x] F4.2 (S) « Vies publiées sans identité » sur 4 films du banc : compte par film et par occupant, absence de lecture ou
      état normal du jeu. Sous-piste `vies` : au parc, 1 466 vies sans nom, toutes dans 5 films sans section
      d'identification (état normal du format) ; l'alerte devient un avertissement qui nomme la cause dans ce seul cas.
      Les 3 autres films : `51101d1d` lu sans roster (état normal, avertissement aussi), `01e1f945` et `9f57c612` sans vie
      sans nom en décodage complet (artefact des options du banc, déduit). Commit `af68827`, sans changement de sortie.
- [x] F4.3 (S) Cinq pièces montées sans porteur sur trois films : cause, correctif ou repli nommé. Cause : la fusion des
      relais ne gardait pas la clé de la vie fondue ; corrigé (`a808c389` 2 -> 0, `47d20b5d` 2 -> 1). Restes nommés : 1 pièce
      de `d22a5577` (châssis né et détruit entre deux images-clés, vérifié) et 1 de `47d20b5d` (même nature, déduit).
- [x] F4.4 (S à M) 33 collages de projectile sur un véhicule sans cible : recoupement par la position ou repli nommé. Même
      cause que F4.3 : collages sur véhicule `084a804d` 15 -> 178, `a808c389` 121 -> 143, `d22a5577` 20 -> 58 ; les non
      résolus restants comptés par `coverage.projectiles.attach.vehicleUnpublished` (0 sur ces films : ce ne sont pas des
      véhicules à création lue). Le chiffre « 33 » du backlog ne se retrouve pas : le réel était plus grand.
- [~] F4.5 (étape 0 : le lâcher à l'image de la reprise est corrigé et testé dans le décodeur depuis la v1.5.0,
      `replay/usage_summary_owners.go:119` ; l'écart des poses vient de la lecture stricte du site : item C.7) Équipement :
      une seule règle des deux côtés (décodeur et `rosterLogic`).
- [!] F4.6 (S) Part de C.6 qui relève du décodeur, s'il y en a une.
      Sous-piste `morts` (Sonnet), aucun code : le document est fidèle au film. Des 128 fins « corps supprimé » isolées, 68
      sont des morts que le film prouve déjà (mort du kill-feed, compte à rebours, santé à zéro), 60 n'ont aucune preuve.
      `084a804d` : mort écrite (santé à 0, compte à rebours), seul le nom de la victime manque, que cette version du jeu
      n'écrit pas. Un dégât élevé n'est pas une preuve (`dc0d9e19`). `deletionsUnproven` : 96 = un seul film
      (`1c4c63c2`), 105 sur 7 films au parc (chronique corrigée en F6). Décision du pilote : la santé à zéro (`vitals[].dead`)
      devient la troisième preuve du site (C.6) ; pas de champ neuf au décodeur (doublon de `vitals`) ; pas d'instrument
      pour la cause du lâcher absent (R-3).

### F5 — outillage, tests, documentation

- [~] F5.1 (sans objet : `MedalLabels` est déclaré dans le document depuis la v1.5.0, `replay/document.go:300`, rempli à la
      requête par l'hôte ; il n'est plus sur la liste des champs « servis seuls » de LevelUp ; recontrôlé par le pilote)
      `medalLabels` déclaré dans le document du décodeur.
- [x] F5.2 (M) Nom des options de variante : les 98 noms du clone local de libfilmshell (Den, MIT), chacun vérifié par son
      hachage contre le film, repris avec crédit (D-18) ; les hachages sans nom restent publiés bruts et comptés.
      Commit `ef120f9` : paquet interne `variantoption`, 98 noms sur 98 rejoués par leur hachage (`chattername.Hash`
      réutilisé) ; `rules.options[]` et `coverage.rules.options` publiés ; 365 hachages nommés sur 409 (41 films), 9
      hachages distincts sans nom.
- [x] F5.3 (M) Format des jeux d'entrées figés étendu au complément du fichier de faits ; budget des fixtures de contrat.
      Commit `06c38f2` (+ `adb1a8b`) : cinq canaux figés pour les 8 builds (40 fichiers, 317 690 octets), un test par canal
      rouge si la lecture est coupée ; aucun xuid réel (garde `TestGoldenCanauxPorteDesXuidsFictifs`, contrôle du pilote
      sur les 40 fichiers décompressés). Plafond des fixtures de contrat relevé à 11,5 Mio (11 747 969 octets mesurés),
      décision du pilote : les canaux figés sont le but de l'item. Les gestes ne se publient pas dans les fixtures (pas des
      commandes tenues non figé) : Découvertes.
- [x] F5.4 (M) Borne de fils tenue (`Fils` partagé entre les voies), temps mesuré avant / après à 1, 2, 4 et 8 fils.
      Commit `b646cf2` : au plus `Fils` calculs simultanés ; sortie identique à l'octet à 1, 2, 4 et 8 fils ; `-race` propre ;
      temps à 4 fils +0,1 % (critère d'abandon à 5 % non atteint), relevés `bench/releves/v1.7.0.tsv`. Machine chargée : le
      +8 % de `film02` à 2 fils se remesure au repos avant le tag (F6.3).
- [~] F5.5 (étape 0 : les deux lots sont des lots de la CI de LevelUp, `.github/ci/go-shards.txt:120` et `:126` ; item E.11)
      Lots de CI `film-grammar-lourd` et `film-replay-reste`.

### F7 — tirs (D-10)

- [x] F7.1 (M) Causes des écarts de tirs entre le film et l'API (bilan par joueur, `shotStats.coverage`) dans l'annexe ; aucune
      règle de tir changée. La part des joueurs à lecture suffisante est déjà recomptée après la régénération du 24 novembre :
      57,63 % contre 46,12 % (`.ai/V8.3/annexes_decodeur_v160/l7_mesures_apres_regeneration.md:109`, recontrôlé) ; recompte
      sur le parc v1.7.0 après G.6.
      Annexe `.ai/annexes_backlog_1129/f7_tirs_v171.md` : 57,53 % de joueurs à lecture suffisante sur le parc v1.7.1 (57,63 %
      avant), tirs inchangés ; causes classées (couverture sous 0,7 : 20,6 % ; doublons : 13,7 % ; lecture arrêtée des
      builds 1.8 à 1.10 : 7,4 %) ; le mode pèse plus que le build (Super Fiesta et Grande bataille) ; causes par arme déduites.
- [!] F7.2 (sans objet, étape 0 recontrôlée : les deux replis ne sont plus au registre de la brique, leurs constantes
      exportées sont dépréciées, `decfilm/replis_obsoletes.go:19-21` ; les retirer est un changement cassant, réservé à une
      v2 (ADR 0043) ; G.3 n'attend donc plus le décodeur) Les deux replis de précision retirés de la déclaration.

### F8 — ajout du 2026-11-29 (décision du user, piste des PR du rejeu 3D)

- [x] F8.1 (S) Seconde famille du Stalker Rifle (`0xadb78225`), que la copie du décodeur du contributeur de la 3D nomme et
      que la v1.6.1 ne nomme pas (environ 6 lignes). Pièce : `.ai/annexes_rejeu_3d/retouches_briques_contributeur.md`,
      ligne Stalker. Entre dans la v1.7.0 pour ne régénérer le parc qu'une fois.
      Sous-piste `outils`, commit `30a3f71` : « Stalker Rifle (standard) », cadences et fusion ; nom prouvé sur `f3a4c0b4`
      (l'effet de dégât de sa touche est nommé « Stalker Rifle ») ; paire de décodages à état identique : un socle et une
      arme au sol de plus, `groundWeapons.rejected` 3 -> 0.

### F6 — version v1.7.0 (après F1 à F5, F7 et F8)

- [x] F6.1 Intégration des sous-pistes dans `feat/v1.7.0` ; README à `@v1.7.0`.
- [x] F6.2 Révisions, chronique et références figées mises à jour une fois (D-18) ; empreintes `replay-equiv` refigées ; gate du corpus ; perte = bloquant ; décisions du manifeste réinscrites pour les témoins que F4.1 et F1.1 changent.
      Rouges attendus de `vies` : `internal/grammar` (`TestGrammarRevSuitLaGrammaire`,
      `TestMarcheurDeltaBipedeCompteSesRecordsSurLaMiniBobine`, `TestGoldenMiniBobineFamilles`,
      `TestLesPositionsSuiventLaMarcheSurLaMiniBobine` dont l'assertion « slot 529 hors bande » se réécrit : vrai corps),
      `revision` (`TestChaqueRevisionEgaleSonGolden/grammar`), `replay` (`TestContractFixturesMatchCommitted`,
      `TestDocumentShapeMatchesGolden`, `TestGoldenAssembly`, `TestGoldenBuildsAssembly`) ; `grammar.Rev` monte.
      Rouges attendus de `drapeau` : `internal/facts/objectives` (`TestObjectivesRevSuitLaSortie`), `revision`
      (`TestChaqueRevisionEgaleSonGolden/objectives`), `replay` (`TestDocumentShapeMatchesGolden`) ; `objectives.Rev` monte.
      Rouges attendus de `score` : `TestProfileRevSuitLaCoucheProfil`, `TestChaqueRevisionEgaleSonGolden/profile` ;
      `profile.Rev` monte.
      Rouges attendus de `zones` : `TestGrammarRevSuitLaGrammaire`, `TestProfileRevSuitLaCoucheProfil`,
      `TestChaqueRevisionEgaleSonGolden` (`/profile`, `/grammar`), `TestDocumentShapeMatchesGolden`, `TestGoldenAssembly`,
      `TestGoldenBuildsAssembly`, `TestGrainesDeFaitsPortentDesXuidsFictifs` (graines au schéma 31 : `-update-graines-faits`),
      `TestCalquesCouvrentTousLesChampsRacineCuits` (deux lignes de `layers.go`, fragment prêt). Une seule montée de
      `SchemaDesFaits` à la fusion des sous-pistes.
      Rouges attendus de `outils` : `TestGrammarRevSuitLaGrammaire`, `TestChaqueRevisionEgaleSonGolden/grammar`,
      `TestDocumentShapeMatchesGolden`, `TestGoldenAssembly`, `TestGoldenBuildsAssembly`, `TestContractFixturesMatchCommitted`.
      Rouges attendus de `gestes` : `TestGoldenBuildsAssembly/HI_1_4_1/a521164d`,
      `TestContractFixturesMatchCommitted/HI_1_4_1/a521164d` (coup d'envoi seul).
- [x] F6.3 Notes de version (chaque changement de sortie), tag `v1.7.0`, release GitHub ; CI de la brique verte.
- **Gate F :** tests et CI de la brique verts, gate du corpus vert ou décisions inscrites dans sa configuration, revue
  adversariale du diff de la version.

## 6. Piste G — LevelUp autour du décodeur

- [x] G.1 (déjà fait à la montée v1.6.1, étape 0 : étape `scoreTimeline` de l'outil, joueurs du tableau des scores et
      leurs compteurs, `internal/replaybuild/etapes_observees.go:17-20`, recontrôlé par le pilote) `cmd/replay-equiv` :
      empreinte des joueurs du tableau des scores et de leurs stats.
- [!] G.1b (S, après F6) `cmd/replay-corpus-gate` : `padDating` et `groundWeapons` comparés par famille de socle, sur les
      compteurs par famille que la brique publie (sous-piste « vies » du décodeur : un socle publié n'a pas de famille
      aujourd'hui, étape 0). Partie décodeur faite (sous-piste `vies`, commit `7d6ae91`) : `coverage.padDating.families` et
      `coverage.groundWeapons.families`, somme des familles = total sur deux films ; reste la comparaison dans l'outil.
      Décision du pilote : les compteurs par famille ventilent des totaux déjà jugés par le gate (somme des familles égale au
      total, vérifiée sur les 19 témoins) ; ils sont publiés et affichés par le gate en neutre (règle datée de
      `polarite_table.go`), pas jugés : les juger n'ajouterait aucune protection. `groundWeapons.pads`, qui ne se partitionne
      pas, reste jugé.
- [x] G.2 (S) Montée du `require` à v1.7.0 ; appel `replaybuild/matchfacts.go:156` vers `EntreeDuDrapeauAvecScripts`
      (scripts du film passés au drapeau), 2 ou 3 des 46 films remesurés ; lecteurs LevelUp d'un porteur `bid(N.0)` au lieu
      d'un xuid (temps de porteur, placement des vies) contrôlés ; liste des champs « servis seuls » : n'y restent que les champs calculés par
      LevelUp à la requête (`ShieldCycles` et voisins), chacun avec son motif.
- [x] G.3 (S, sans attendre F6 : F7.2 ; réduit par l'étape 0 : `hits.go`, le mapper, le persister et `ConfigureFilmAccuracy`
      n'existent plus, recontrôlé) Retrait de la table vide `match_weapon_hit_distance` par migration, et de ses dernières
      mentions (schéma, inventaire `.ai/V8.3/annexes_backlog_1117/verification_0_3.md`, section F).
- [x] G.4 (S) `backfill-killsource` : vies, placement et tirs comparés sur 30 films copiés ; la révision de la grammaire
      Décision du pilote : `--force` en G.7 (la révision de la grammaire n'entre pas dans la clé de saut sans un symbole de
      façade de plus). Sur 30 films : tirs identiques (30 sur 30), vies identiques sur 24, six films gagnent une vie, aucune
      perdue ; placement identique sur 23 (35 lignes remplacées par 41). Sans `--force`, ces vies ne seraient pas en base.
      entre dans la décision de saut (étape 0 : la révision lue n'a pas bougé depuis le 10 novembre, sans quoi les vies
      corrigées par F4.1 n'arriveraient jamais en base).
- [x] G.5 (M) Écarts du gate du corpus depuis la v1.3.9 : les 19 témoins du manifeste remesurés sur v1.7.0 (29 décisions
      relues), cause de chaque écart restant
      dans le film, zéro repli actif visé.
      Les 19 témoins remesurés sur v1.7.x (trois passages du gate, 19 ok au dernier) ; chaque écart instruit dans
      `dec-v170-recup/g2/gate_corpus.md` et rattaché à un changement annoncé ou à D-23 ; les 29 décisions « sans effet »
      retirées du manifeste (`acd0c5c9b5`, 21 restantes). « Zéro repli actif » non atteignable sur les deux films sans
      section d'identification (étape 0) ; 128 replis au registre, aucun neuf.
- [x] G.6 (user) Régénération du parc : go du user, un film à la fois (jamais en lot). D-24 ; 1 457 rejeux sur 1 457 au schéma 128 (décodeur v1.7.1) en 1 h 16, 0 échec,
      pic mémoire 2,56 Gio ; sauvegarde d'avant dans `dec-v170-recup/regen/sauvegarde` (recontrôlé : 1 457 rejeux, schéma 128
      sur un échantillon, aucun processus, aucun `.wal` de la base partagée).
- [x] G.7 (user) `levelup backfill-killsource` sur le poste : recalcule aussi la part « hors radar » de l'Emprise (entrée
      Fait avec la régénération (`--force`, 1 h 15) : 1 462 films écrits, 0 erreur ; passes dérivées toutes vertes ; coup
      d'envoi : 12 matchs changent (288 à 437 ms), 54 temps de jeu à -1 s. Migrations de la release jouées à la première
      écriture (registre 49 -> 46 colonnes, 2 050 lignes ; table vide retirée).
      « mètres », reste 1).
- **Gate G :** gates Go, `go test -tags=integration ./internal/sync/... ./internal/persist/... ./internal/migration/...`,
  `replay-equiv` et gate du corpus sur le parc régénéré, CI de la release.

## 7. Clôture

- [x] Z.1 Suite web complète une fois (`npx vitest run`), `go test ./...`, `go test -tags=integration ./...`.
- [x] Z.2 Revue finale Fable et deux Sonnet du diff cumulé (skills `adversarial-review` et `levelup-revue`), une ronde ; P0 et
      P1 corrigés, P2 au backlog.
- [x] Z.3 Skills `delivery-checklist` et `levelup-livraison` ; CI de la release lue.
- [x] Z.4 Backlog (entrées traitées en « Récemment complété ») ; registre des reports ; journal ; gestes de production ;
      lignes de l'artefact des vérifications ; caches de compilation rendus (`scripts/disk-hygiene.ps1 -Lot bl29-<piste> -Apply`) ;
      worktrees retirés dans un tour à part, jonctions d'abord.

## 8. Blocages connus

- Gestes du user (D-15) : écritures sur la base du poste, régénération, vérifications à l'écran, `main`.
- La 8.3.0 attend aussi le rejeu 3D (accord du contributeur) et les 17 vérifications à l'écran du plan du 24 novembre.
- F2.1, F2.3, F5.2 dépendent de données des fichiers du jeu : un résultat négatif prouvé est une clôture valide.

## 9. Découvertes

- (étape 0) `Q15MatchEvents` n'a aucun appelant.
- (pilote) `mapcatalog` `TestAddOverlayEntryConcurrentNePerdPasDEntree` : « Accès refusé » au renommage sous charge (1 échec
  dans la suite complète, 0 sur 20 seul).
- (pilote) `pkg/duckdbbackup` `TestExportTargetTablesHeld_TableTimeoutMakesItPartial` instable avant la piste E (10 échecs sur 30
  sans elle, 1 sur 30 avec) : échéance d'une nanoseconde que l'export bat parfois.
- (piste C) Page du match et rejeu divergent sur les bots antagonistes : la page n'a pas les éliminations de bots.
- (gestes) La CLI `duckdb` n'est pas installée sur le poste, alors que les consignes et `CLAUDE.md` la citent.
- (outils) Gestes absents des jeux d'entrées figés : le pas des commandes tenues n'est pas figé.
- (outils) Option de variante `0x8d9d0ac5` sans nom, présente sur 36 films sur 41.
- (drapeau) Nommage d'un bot par l'entrée de l'entité : 2 films gardent des prises sans nom (6 et 5).
- (drapeau) Le sync (`PortagesAuSync`) ne nomme pas par l'entrée : ses portages peuvent différer du document sur ces prises.
- (étape 0) `replay_weapon_labels_completion_test.go` porte un chemin du poste en dur (lié à E.5).
- (étape 0) `scripts/check_test_baseline.sh` porte encore des pseudos dans un commentaire (lié à E.4).

## 10. Reprise de session

Lire ce fichier (statuts, résultats sous chaque item), les annexes de l'étape 0, puis `git log --oneline -10` sur
`feat/backlog-2026-11-29` et sur `feat/v1.7.0` du décodeur, et `ListAgents`. Reprendre au premier item non coché de chaque
piste dont la dépendance est close.

## 11. Journal d'exécution

- 2026-11-29 — plan écrit ; décisions D-2 à D-7 prises par le user le même jour ; backlog mis à jour (D-2, D-3, D-6, D-7).
- 2026-11-29 — go du user ; D-16 (maquettes retirées) et D-17 (worktree du coup d'envoi, item E.10) ajoutées.
- 2026-11-29 — étape 0 close (deux annexes, constats recontrôlés par le pilote) ; gate 0 tranché par le user (D-21) ;
  décodages un film à la fois (D-20, lanceur essayé). Lancés : sous-pistes du décodeur `drapeau` (Sonnet), `score` (Opus),
  `vies` (Sonnet), dans le clone `dec-v170` et ses worktrees ; pistes A et D de LevelUp (Sonnet). La piste C et la partie
  web de B.3 attendent la fusion de la session des retours à l'écran.
- 2026-11-29 — sous-piste `vies` rendue et recontrôlée (17 tests neufs verts, `go vet` et `gofmt` vides, aucun xuid dans le
  diff, vies recomptées sur deux films) : F4.1, F4.3, F4.4 faits (cause A de F4.1 `[!]`), partie décodeur de G.1b faite ;
  F4.2 relancée sur 3 films. Le compteur des corps sans position n'est vérifié que par test : à recompter en F6.
- 2026-11-29 — sous-piste `drapeau` rendue et recontrôlée (60 tests neufs verts, `go vet` et `gofmt` vides, aucun xuid,
  compteurs relus dans un document) : F1.1 à F1.4 faits, six socles `[!]` non reproduit ; F4.2 close. Décision du pilote :
  `carrierTeamUnknown` s'écrit en double pendant la v1.x. Vague 2 lancée : `zones` (F1.5) et `outils` (F8.1, F5.2, F5.4,
  F5.3), Sonnet ; `gestes` attend la fin de `score` (mêmes fichiers d'actions de score).
- 2026-11-29 — sous-piste `score` : F3.4 fait, genre 117 sur 1.11 fait (recontrôlés : 18 tests verts, aucun xuid, deux
  films passés à « complet » dans les documents) ; F2.1 et F2.3 `[!]` sur preuve négative ; F2.2 et la partie 1.10 de F3.1
  relancées avec un instrument par genre, borné à 6 décodages.
- 2026-11-29 — sous-piste `score` close : F2.2 et la partie 1.10 de F3.1 `[!]` (hypothèse des 13 bits, 3 lectures prouvées
  cassées) ; abandon en l'état décidé par le pilote. Sous-piste `gestes` lancée (F3.5, F3.3, F3.2 ; Sonnet).
- 2026-11-29 — piste A rendue (A.1 à A.7 codés, 10 commits sur `bl29/a`, lint vert, intégration persist/sync/migration
  verte au premier passage, archlint vert après corrections) ; cases non cochées avant la revue adversariale (deux
  relecteurs Sonnet, lentilles écritures et justesse) et la suite d'intégration `sync` relancée par le pilote.
- 2026-11-29 — piste D rendue (D.1, D.3 à D.6 codés, 7 commits sur `bl29/d` ; intégration sync et scheduler, pool en
  `-race -count=20`, archlint, lint verts selon l'agent) ; revue adversariale lancée (deux relecteurs Sonnet : pool de
  jetons, écritures et compteurs) ; D.2 inscrite à l'artefact des vérifications.
- 2026-11-29 — revue adversariale de la piste A (deux relecteurs Sonnet) : 7 constats recevables, 31 conditions tenues.
  Retenus et renvoyés à l'agent : marque des notes levée sans rejeu si le second segment de lecture est refusé (P1) ;
  en-têtes de rejeu écrits en `--liste` et `--dry-run` (P1) ; durée à 0 qui vide la fenêtre d'engagement (régression de
  A.6) ; tests du chemin de publication de A.5 ; marque à la seconde ; commentaire et message faux de la migration ;
  recalcul d'engagement des matchs réparés dans le bilan de la commande. Aucun constat jeté. Release locale rejointe à
  l'origine après la fusion des quatre pistes de la session des retours à l'écran : la piste C peut partir.
- 2026-11-29 — pilote : `go test -tags=integration ./internal/sync/...` sur `bl29/a` (avant corrections de revue) : 20
  paquets `ok`, code de sortie 0. Revue du pool (piste D) : test `AIMDHalvesAccountBudget` encore instable en répétition
  isolée sous Windows (horloge grossière), fenêtre de retrait plus large que le commentaire ; corrections groupées avec
  le second relecteur. Piste C lancée (Sonnet) dans `LevelUp-wt-bl29-c`.
- 2026-11-29 — revue adversariale de la piste D (deux relecteurs Sonnet) : 8 constats recevables (aucun P0 ni P1), 23
  conditions tenues. Retenus et renvoyés à l'agent : test du pool encore instable ; fenêtre de retrait du consentement
  jusqu'au re-scan ; compteur des coups d'envoi faux sur V2, sur les lots relus du journal et au réimport (le compte doit
  suivre l'insertion réelle au registre) ; assistance Halo 5 doublée quand l'alias arrive entre deux passes (régression
  du retrait du DELETE) ; commentaires faux. Aucun constat jeté.
- 2026-11-29 — sous-piste `zones` rendue et recontrôlée : F1.5 fait (deux parties `[!]` prouvées). Piste A : sept
  corrections de revue commitées, gate en cours.
- 2026-11-29 — sous-piste `outils` rendue et recontrôlée (40 tests neufs verts, vet et gofmt vides, aucun xuid dans le
  diff ni dans les 40 fixtures décompressées) : F8.1, F5.2, F5.3, F5.4 faits. Restent au décodeur : `gestes` en cours,
  puis F6.
- 2026-11-29 — corrections de revue des pistes A et D rendues (gates verts selon les agents ; pas de seconde ronde : aucun
  P0). Pilote : décision D sur le compte en attente (exclusion gardée jusqu'au re-scan quand rien ne départage, défaut
  sûr de l'ADR 0038). Intégration ouverte dans `LevelUp-wt-bl29-integ` (`feat/backlog-2026-11-29`, partie de la release) :
  A puis D fusionnées sans conflit, build et vet verts, gates d'intégration en cours. Sous-piste `gestes` rendue et
  recontrôlée (23 tests neufs verts, aucun xuid) ; elle a lu une copie de la base par Python (interdit par le projet,
  sans écriture ni fichier versionné) : rappel fait.
- 2026-11-29 — six sous-pistes du décodeur rendues : F6 ouverte. Agent d'intégration (Sonnet) dans `dec-v170-f6`
  (`feat/v1.7.0-f6`) : fusions, décisions appliquées, révisions montées une fois, références régénérées, fragments
  assemblés (seul écrivain : R-15 levée pour lui), brouillon des notes de version. `replay-equiv` et gate du corpus
  réservés au pilote. La part décodeur de C.6 (F4.6) attend le compte rendu de la piste C ; si elle ajoute du code, les
  références se regénèrent une fois de plus avant le tag.
- 2026-11-29 — piste C rendue (C.1 à C.7 commités sur `bl29/c`, 911 fichiers vitest verts sur les dossiers touchés,
  tsc et lint des imports propres). Avant revue : retrait de la branche rendue morte par C.6 et classement des environ
  1 333 fins touchées sur le parc (ampleur bien au-delà des 60 cas visés) demandés à l'agent. C.3 point 3 (appels de
  peinture par image, en lecture) : au pilote, à la clôture. Quatre lignes ajoutées à l'artefact des vérifications
  (ordre 1012 à 1015, « à venir »). F4.6 lancée (sous-piste `morts`, Sonnet) sur la part décodeur de C.6. Découverte :
  la page du match ne compte pas les bots comme antagonistes, le rejeu si.
- 2026-11-29 — piste C : code mort de `livesMarks` retiré (`9f91b9848c`) ; mesure de C.6 sur le parc avec le vrai code du
  fil : 443 lignes « mort » retirées sur 21 969 (194 fins groupées de manche, 16 dernières vies, 233 en cours de match),
  aucun frag retiré ; 11 des 233 ont une preuve au-delà de la tolérance du site (3 dégâts mortels, 8 preuves à 7-10
  images) : transmises à F4.6 plutôt que d'élargir la tolérance (mesurée sur 99 films). Revue de la piste C lancée
  (un relecteur Sonnet, justesse de l'affichage et tests).
- 2026-11-29 — revue adversariale de la piste C (un relecteur Sonnet) : aucun défaut de comportement, 9 conditions tenues,
  un constat retenu (deux en-têtes de commentaire faux sur la ligne « mort », règle 17), renvoyé à l'agent. La piste C
  se rebase sur la release après la fusion de la piste « fonds de carte » de l'autre session.
- 2026-11-29 — F4.6 close `[!]` sans code (fidélité du document prouvée) ; la santé à zéro du film renvoyée à la piste C
  comme troisième preuve de mort ; correction de la chronique (`deletionsUnproven`) transmise à l'intégration F6.
- 2026-11-29 — pistes A et D closes et fusionnées dans la release : gates d'intégration du pilote sur la réunion A + D
  (archlint et contrat ; intégration persist, migration, scheduler, Halo 5, service, platform/duckdb, cmd/levelup ;
  intégration sync ; pool `-race -count=20` ; intégration `cmd/server` ; tsc, garde des imports, vitest lib/app/routes
  2 672 tests) : tous verts ; release d'origine rejointe, poussée (`11cd1b53b5`), CI lancée. Le plan se tient désormais
  dans `LevelUp-wt-bl29-integ` (le dossier principal porte des fichiers non commités d'autres sessions). F6.1 rendue :
  six fusions sans conflit, `grammar`, `profile`, `objectives` montées, schéma 128, faits 32 ; décisions du pilote : la
  vie de deux images de `111fa685` reste (règle générale de F4.1) ; les fixtures de contrat se reportent dans LevelUp en
  G.2 ; `killsource.Rev` se tranche en G.4.
- 2026-11-29 — lancés : piste E et G.3 (Sonnet, `LevelUp-wt-bl29-e`) ; G.2 avec `replay-equiv` et gate du corpus
  (Sonnet, `LevelUp-wt-bl29-g2`, workspace sur `dec-v170-f6`, archive de l'hôte lue par réglage et non par jonction, gate
  du corpus enveloppé par le lanceur exclusif). Le `require` monte au tag seulement.
- 2026-11-29 — C.6 complétée : la santé à zéro du film devient la troisième preuve de mort, servie par un champ calculé à
  la requête (`deadReads`, comme `shieldCycles` ; décision du pilote : seul chemin, l'API ne sert pas `vitals`) ; 38 des
  443 lignes reviennent, 405 restent retirées, les 60 sans preuve toutes retirées, aucun frag touché. Revue ciblée lancée
  (nouveau champ de contrat). À l'intégration : `archlint` complet, et la liste des champs « servis seuls » (aussi
  touchée par G.2).
- 2026-11-29 — revue ciblée de `deadReads` (un relecteur Sonnet) : 3 constats P2 recevables, 9 conditions tenues. Retenus
  et renvoyés : une santé à zéro d'une vie non publiée rattachée à la vie précédente du même slot (règle tirée du film :
  aucune santé vivante du slot entre la fin de la vie et la ligne) ; clés de bots servies sans lecteur (règle 18) ; cas
  de test manquant. La release d'origine a reçu la piste « murs et barre fine » de l'autre session (`77cd09a512`).
- 2026-11-29 — piste B rendue (B.1, B.3, B.4 commités sur `bl29/b`, gates verts selon l'agent). Décisions du pilote :
  dénominateur de la courbe = matchs où les colonnes d'élimination d'objectif sont mesurées ; hypothèses de B.4
  validées. Extension de B.3 à Sessions et Escouade (règle permanente du user : tout indicateur inter-matchs sur les trois
  surfaces) renvoyée à l'agent ; revue de B.4 lancée (synchronisation, écritures, accès). Trois lignes ajoutées à
  l'artefact des vérifications (ordre 1016 à 1018, « à venir »). Piste C fusionnée dans l'intégration, gates en cours.
- 2026-11-29 — piste C close et fusionnée : C.1 à C.7 `[x]` (C.3 point 3, mesure en lecture des appels de peinture, au
  pilote à la clôture). Gates du pilote sur l'intégration : build, vet, tests `service`, `api`, `contracttest`, `testutil`,
  `archlint` verts ; `make generate-types` sans écart ; tsc (deux configurations) et garde des imports propres ; vitest
  complet : 15 917 tests verts, 8 en échec par délai de 5 s sous charge (gardes qui balaient `src/`), les six fichiers
  repassés seuls avec un délai long : 14 sur 14 verts. Découverte : les gardes web qui balaient `src/` dépassent 5 s
  quand la machine est chargée (E.5 en traite une).
- 2026-11-29 — revue de B.4 (un relecteur Sonnet) : 6 constats recevables (2 P1, 4 P2), 14 conditions tenues, aucun
  jeté. Tous renvoyés à l'agent après l'extension de B.3 : date inconnue lue comme ancienne côté Halo 5 (faux
  « complet ») ; limite ignorée par les synchronisations manuelle et du watcher ; onboarding qui garde une limite
  abandonnée ; date future acceptée ; fin rangée sous une limite plus large après un resserrement ; écritures de la limite
  et de la fin non atomiques.
- 2026-11-29 — piste E et G.3 rendues (9 commits sur `bl29/e`) : E.1 à E.5, E.7, E.9, E.10, G.3 faits ; E.6 `[!]` (250
  passages verts sous charge, non reproduit). Revue lancée sur la migration de G.3, les processus enfants de E.2 et les
  tests de E.10. Le worktree `LevelUp-wt-kickoff` ne porte aucune jonction (vérifié) : son retrait se fait dans un tour à
  part. Découverte : des pseudos de joueurs restent dans quelques fichiers versionnés (archives `.ai/`, `.gitignore`,
  ADR 0018, deux scripts de banc) ; le sujet « confidentialité » a été retiré du backlog par le user : noté seulement.
- 2026-11-29 — piste C poussée dans la release (CI de la fusion A + D verte, celle de C en cours). E.10, fin : le worktree
  `LevelUp-wt-kickoff` (aucune jonction ; son seul changement non commité est identique à l'annexe ; son correctif est
  dans la release, `kickoff/backfill.go:128`) est retiré et sa branche locale supprimée.
- 2026-11-29 — piste E et G.3 closes et fusionnées : revue (un relecteur Sonnet) avec un constat P2 corrigé (couverture de
  la compaction de `match_lead_share` rendue). Gates du pilote sur l'intégration : `go build`, `go vet`, `go test ./...`
  complet (`-p 2`) verts ; intégration kickoff, migrations, `pkg/` verte sauf un test de sauvegarde instable déjà avant la
  piste (Découvertes) ; tsc et vitest `lib` + rencontres verts.
- 2026-11-29 — piste B : extension de B.3 à Sessions et Escouade commitée (un seul calcul serveur, une seule liste de
  colonnes) et six corrections de la revue de B.4 commitées, chacune avec un test qui échouait avant. Décision du
  pilote : le re-import administrateur respecte la limite du joueur. Pas de seconde ronde sur B.4 (aucun P0) ; revue de
  B.3 et B.1 lancée (justesse de l'indicateur ; tests écrits après le code, mutations demandées). Les gates restants de
  la piste (archlint complet, lint, gardes web) passent par le pilote sur l'intégration.
- 2026-11-29 — revue de B.3 et B.1 (un relecteur Sonnet) : 8 mutations sur 8 détectées, 9 conditions tenues, 4 constats
  P2. Retenus : une seule définition de « match mesuré » sur les trois surfaces ; un zéro mesuré affiché comme tel ; six
  totaux servis sans lecteur sur la Synthèse (règle 18). Écarté par le pilote : une période sans aucun match n'est pas un
  point de l'axe, comme la courbe des issues. Piste E poussée dans la release (CI de C verte, de E en cours).
- 2026-11-29 — G.2 rendue (`bl29/g2`, require inchangé, workspace sur `dec-v170-f6`) : `replay-equiv` refigé, 20 identiques ;
  gates verts. Gate du corpus ROUGE : 16 PERTE, 3 FAUX, instruits ligne à ligne (`dec-v170-recup/g2/gate_corpus.md`).
  Pertes : surtout des compteurs neufs classés en échec par la table de polarité de G.2 ; restent quatre vies de plus
  (F4.1), des gestes sans joueur (F3.3), deux points non établis. Décisions du pilote : compteurs neufs de ventilation et
  de télémétrie en neutre (règle écrite et testée), gestes sans joueur instruits d'abord, second passage unique. Les trois
  FAUX (vie de plus de `c75f33b8` en mode à manches, vie de deux images de `111fa685`, deux replis du drapeau déclenchés
  sur `4f77afc1` désormais reconnu) seront soumis au user. Les outils ignorent `film_archive_dir` : copie de 28 films et
  de deux bases dans le worktree de G.2 (à retirer à la clôture). Piste B fusionnée dans l'intégration, gates en cours.
- 2026-11-29 — second passage du gate du corpus (règle de polarité des feuilles neuves écrite et testée) : 12 ok, 3 FAUX,
  4 PERTE, toutes rattachées aux vies de plus ou aux gestes sans index de joueur. D-23 (user) ; décisions inscrites au
  manifeste, troisième passage en cours ; deux recherches notées au backlog (`07cf40c44d`).
- 2026-11-29 — gate du corpus VERT au troisième passage : 19 témoins ok, D-23 inscrite en 20 décisions bornées à la
  valeur mesurée (champ `valeur` neuf du manifeste, testé). F6.1 et F6.2 closes (`replay-equiv` refigé, 20 identiques).
  F6.3 en préparation (notes de version en anglais, `gorelease` contre v1.6.1, remesure de vitesse à 2 et 4 fils, tests
  façon CI du dépôt) ; puis poussée de la branche, PR, CI de la brique, fusion, tag et release par le pilote.
- 2026-11-29 — piste B close et fusionnée : revues de B.4 (6 constats) et de B.3 (3 retenus) corrigées. Gates du pilote sur
  l'intégration : build, vet, intégration sync / platform/duckdb / Halo 5, contrat régénéré sans écart, lint, garde des
  imports, tsc verts ; `go test ./...` : un seul échec, `mapcatalog` sous charge (0 sur 20 seul, Découvertes) ; vitest
  complet : 16 106 verts, 3 en échec sur des fichiers du rejeu de l'autre session, corrigés par sa fusion suivante (les 3
  fichiers repassés verts après reprise de la release).
- 2026-11-29 — D-24 (accord du user pour la régénération du parc). Avant le tag, tous les tests de LevelUp contre le
  décodeur non publié, par l'espace de travail (règle tirée de la v1.6.0) : `go test ./...` complet et vitest complet sur
  `bl29/g2`, en cours. Piste B poussée dans la release.
- 2026-11-29 — piste B poussée dans la release (`a45eac99c9`) après un refus de la garde de poussée (`lint-no-hardcoded-fields` :
  un libellé d'axe en dur, remplacé par le dictionnaire de la feature, `a0d60eacec`). Toutes les pistes LevelUp (A à E)
  sont dans la release ; restent G.2 (montée au tag), G.4 à G.7, F6.3, F7.1, E.11, Z.
- 2026-11-30 — tous les tests de LevelUp contre le décodeur intégré (workspace de `bl29/g2`) : vitest complet (15 939) et
  typecheck verts ; `go test ./...` : trois gardes rouges, renvoyées à l'agent avant le tag : famille « Stalker Rifle »
  absente du registre du titre (F8.1) ; 43 fichiers binaires neufs de la brique non couverts par la garde d'identités
  (jeux d'entrées figés de F5.3, licences de libfilmshell) ; un nombre de 16 chiffres dans une référence d'équivalence à
  identifier avant toute publication.
- 2026-11-30 — trois gardes corrigées (`6916bc68e6` sur `bl29/g2`) : Stalker Rifle au registre sous la clé existante ;
  couverture des 40 jeux d'entrées figés par le test qui les décode et vérifie chaque identifiant, licences rattachées ;
  le nombre de 16 chiffres est un fragment d'empreinte SHA-256 (recontrôlé par le pilote dans la référence, étape
  `flag`), nommé avec sa raison. F6.3 : notes de version écrites ; avant le tag, corrections demandées : tests des canaux
  figés qui échouent sans données de l'hôte (CI publique), trois alertes de lint, `MatchRules.Options` en pointeur
  (promesse de compatibilité de la v1), et ralentissement de +42 à +46 % du décodage d'un film du banc, bissecté sur la
  bande des slots de F4.1 : cause cherchée, correction seulement à sortie identique.
- 2026-11-30 — F6.3, obstacles levés (`2192fb5`, `083403a`, `dec3eab`, `c5f39e2`) : tests des canaux figés sautés sans les
  données de l'hôte, lint à 0, `MatchRules` reste comparable (gorelease : seules les constantes de schéma), coût de la bande
  prolongée réduit de 19 à 23 % à sortie identique (recherche des en-têtes par mots de 64 bits). Décisions du pilote :
  empreinte de la grammaire refigée à révision constante ; golden de forme corrigé à la main pour le seul champ
  `Options` (le schéma 128 n'a jamais été publié ; règle de l'empreinte cuite intacte) ; écart de vitesse restant à la
  v1.6.1 (environ +16 à +36 %, mesure non appariée sur machine chargée) accepté et écrit dans les notes (préférence du
  user : la justesse avant le coût de génération) ; une recherche de vitesse va au backlog à la clôture.
- 2026-11-30 — références refigées (`1d73f25`, `1937d58`), décodeur : 0 FAIL avec et sans les données de l'hôte, lint,
  vet, gofmt propres. Contrôles du pilote sur le diff public : aucun xuid, aucun chemin du poste. Branche `feat/v1.7.0`
  poussée, PR 36 ouverte (corps = notes de version), CI de la brique en cours ; puis fusion, tag et release.
- 2026-11-30 — F6.3 close : CI de la PR 36 verte (lint, govulncheck, course sur grammar et replay, module entier, tests des
  couches Ubuntu et Windows), fusion squash (`1aabb0d`, contenu identique à la branche), tag `v1.7.0` sur ce commit,
  release GitHub publiée avec les notes. G.2 : montée du `require` en cours dans `bl29/g2`.
- 2026-11-30 — G.2 : `require` monté à v1.7.0 (`7ddf93faf9`) ; sans workspace, deux gardes rouges que le passage avec
  workspace n'avait pas vues (le correctif de vitesse et le registre du Stalker Rifle sont arrivés après lui) : instantané
  du catalogue du titre dans le décodeur, et lecture d'octets bruts hors de la couche `source` (ADR 0034 D-2). Décision du
  pilote : correctif v1.7.1 du décodeur, sans changement de sortie, lecture du mot de 64 bits passée par `source` (pas
  d'exception dans la garde) ; cette fois TOUT LevelUp passe contre le correctif avant le tag. La régénération attend la
  v1.7.1 (même sortie, mais une seule montée par version de LevelUp).
- 2026-11-30 — décodeur v1.7.1 publié (PR 37, CI verte, fusion squash `f3f063c` identique à la branche, tag, release) :
  lecture du mot de 64 bits par `source.U64BE`, instantané du catalogue à jour ; sortie identique à l'octet, vitesse dans le
  bruit (moins de 0,5 %), `gorelease` sans incompatibilité ; toute la suite Go de LevelUp verte contre lui avant le tag.
  G.2 : montée à v1.7.1 et gates sans workspace en cours.
- 2026-11-30 — G.2 fusionnée dans l'intégration (conflit sur la garde des binaires résolu : structure de la release par
  fichiers suivis + couverture des canaux figés et des licences de G.2 + saut du lien `.git` d'un worktree ; motif à
  points échappés), gates complets sans workspace en cours avant la poussée. Décision du pilote pour G.4 : la révision de la
  grammaire n'entre pas dans la décision de saut de `backfill-killsource` pour cette version (il faudrait un symbole de
  façade de plus, donc un décodeur v1.7.2) ; G.7 passe avec `--force` après la régénération, et la comparaison des vies,
  du placement et des tirs se fait sur ce passage. L'entrée structurelle (grammaire et profil dans la clé de saut) va au
  backlog à la clôture.
- 2026-11-30 — G.2 close : gates complets sans workspace sur l'intégration (build, vet, `go test ./...` complet, typecheck,
  vitest complet 16 457) verts ; poussée dans la release. G.6 et G.7 lancées (D-24) : préconditions vérifiées par le
  pilote (aucun processus LevelUp, aucun `.wal`, 235 Go libres, 1 457 rejeux, aucune variable `LEVELUP_*`, pas de
  `film_archive_dir`) ; binaire compilé depuis l'intégration, sauvegarde d'abord, un film à la fois, passes dérivées,
  `backfill-killsource --force` ; les gestes réservés au user (citations, durées, engagement) ne sont pas lancés.
- 2026-11-30 — G.4, G.6, G.7 closes : parc régénéré sans échec, passes dérivées vertes, vies corrigées arrivées en base
  par `--force`. Restent F7.1, G.1b, G.5, E.11, la mesure en lecture de C.3, D.2 (user) et la clôture Z.
- 2026-11-30 — CI de la release ROUGE après la poussée de G.2 (run 46341141703) : `internal/api/wire`
  `TestOuvrierReel_ConstruitEtLivre` (tag `integration`, que la suite locale sans tag ne joue pas) fige les valeurs d'une
  fixture d'avant la v1.7.0 (21 trajectoires, 2 366 images) ; le décodeur en lit 23 et 2 370 (bande prolongée de F4.1,
  à prouver). Correction en cours dans `bl29/z` ; la suite d'intégration complète (Z.1) tourne sur l'intégration. E.11
  close (lots de CI sous 5 min).
- 2026-11-30 — test de l'ouvrier réel corrigé dans `bl29/z` (`29acc7d6ae`, `b0fb84fc4e`) : cause prouvée par un double
  décodage avec et sans la seule prolongation de la bande (deux corps au-delà de l'ancienne bande, slots 535 et 538, les
  21 autres pistes identiques), valeurs mises à jour, ligne de valeurs à 100 ms retirée (aucun lecteur). Z.2 lancée : revue
  finale Fable (interactions entre pistes) et deux Sonnet (écritures et synchronisation ; web et affichage) sur `bl29/z`.
  Z.1 (`go test -tags=integration ./...` complet) en cours sur l'intégration.
- 2026-11-30 — Z.2, relecteur « écritures et synchronisation » : 1 constat P2, 17 conditions tenues. Les marques « notes à
  rejouer » se posent aussi pour les joueurs non suivis d'un match corrigé et ne sont jamais levées (lignes sans lecteur
  dans `sync_meta`, règle 18 ; déjà écrit dans l'ADR 0050 D-9). P2 : au backlog à la clôture (restreindre aux joueurs
  suivis, la liste venant de l'appelant).
- 2026-11-30 — Z.1 : `go test -tags=integration ./...` complet : 235 paquets `ok`, un seul rouge, le test de l'ouvrier réel
  déjà corrigé dans `bl29/z`. Z.2 rendue : relecteur Fable (interactions) 2 P2, 14 conditions tenues ; relecteur web 4 P2,
  18 conditions tenues ; relecteur écritures 1 P2. Retenus et corrigés avant la clôture (défauts du code neuf de ce
  plan, visibles) : marque des notes posée pour tous les joueurs humains quand la DURÉE d'un match change (poids du LUSR) ;
  `backfill-kickoff` par l'écriture marquée ; commentaires faux sur la limite d'historique ; Escouade : section vide et
  carte inatteignable quand seules des éliminations d'objectif sont mesurées ; Sessions : noms de joueurs faux sans
  film ; un texte sans lecteur. Au backlog : marques posées pour des joueurs non suivis (lignes sans lecteur).
  Vérifié pour la régénération du parc : le coup d'envoi n'a déplacé que des temps de jeu de -1 s (sous le seuil de 5 s),
  donc aucune note n'est restée périmée par ce chemin.
- 2026-11-30 — C.3 point 3 (appels de peinture par image en lecture) : `[~]` couvert par `ReplayCanvas.sceneStable.test.tsx`
  et `useSceneLayers.test.tsx` (0 scène neuve sur 10 rendus ; un calque dont le peintre change donne une scène neuve) ;
  la fluidité en lecture reste à l'artefact des vérifications. G.1b `[!]` (décision écrite sous l'item).
- 2026-11-30 — F7.1 close (annexe des tirs) ; Z.1 close (`go test ./...`, `-tags=integration ./...`, vitest complet :
  seul rouge, le test de l'ouvrier réel, corrigé) ; Z.2 close (7 constats P2, 6 corrigés dans `bl29/z2` et `bl29/z3`, 1 au
  backlog) ; clôture documentaire faite (`cb6d8ea7d3` : 46 entrées closes, 14 ajoutées, 13 reports). Gates finaux sur
  l'intégration en cours, puis Z.3 et Z.4.
- 2026-11-30 — Z.3 close : check-list de livraison relue (aucun TODO ni impression de débogage ajoutés, gates rejoués dans
  la session avec codes de sortie, branche d'intégration, ajouts par chemin) ; gates finaux verts (build, vet, `go test`
  complet et intégration des paquets touchés, lint, gardes, typecheck, vitest 16 461) ; CI de la release : rouge sur 105
  erreurs nées d'un test de la Tactique d'une autre session (corrigé par elle), le reste vert. Z.4 close : backlog,
  registre, gestes, journal (`cb6d8ea7d3`) ; artefact des vérifications à jour (7 lignes à faire, une neuve pour le parc
  régénéré) ; worktrees du plan et du décodeur retirés (aucune jonction, vérifié avant), branches locales supprimées ;
  caches de compilation des lots rendus (environ 45 Go). Gardés : le worktree d'intégration, le clone du décodeur, et le
  dossier de récupération (sauvegarde d'avant régénération). Plan clos ; reste D.2 (constat du user).
