# Plan — page Escouade : coéquipiers toujours visibles, messages pour l'utilisateur (2026-12-20)

Branche : `feat/suivre-coequipier` (worktree `LevelUp-wt-suivre`), tirée de `release/v8.3.4`. Son premier commit
(`98e1a12150`, demande de fusion 257 fermée le 2026-12-20 pour reprendre l'ensemble) sert de base : causes des
coéquipiers sans données nommées côté serveur, suivi en un clic, joueur par défaut du bureau.
Statut : plan validé par l'utilisateur le 2026-12-20 (« ok go »). CLOS le 2026-12-21 : demande 258 fusionnée par squash dans `release/v8.3.4` (`db823dfb92`), CI verte (41 contrôles), sur accord de l'utilisateur. Restent les vérifications à l'écran de l'utilisateur (artefact des vérifications, six lignes « Escouade : coéquipiers et messages »).
Contrat d'exécution : skills `plan-execution` et `levelup-plan`.

## Objectif

Sur la page Escouade, l'utilisateur ne voit plus de liste de chargements en échec. Il voit :

1. ses coéquipiers dans tous les blocs, avec les chiffres que la base partagée porte déjà, suivis ou non ;
2. « Données en cours de mise à jour » quand l'application est occupée, et la page qui se recharge seule ;
3. une seule phrase en cas de vraie panne.

Critère de succès observable : sur la session du 10 novembre avec un coéquipier non suivi, et pendant un recalcul
des notes au démarrage, aucun texte « non chargé », « non chargées » ni « Données partielles » n'apparaît.

## Constats sur pièces (2026-12-20)

Marquage : « vérifié » = relu dans le code ou les journaux ; « déduit » = raisonné, avec ce qui le vérifierait.

1. **Seule la page Escouade a ce bandeau** (vérifié) : `domain.DataIssue` n'est produit que par
   `service/teammates`, lu par `features/squad/squadDataIssues.ts`. Cinq producteurs : matchs d'un coéquipier
   (`teammates_service.go:322`), équipes alliées (`teammates_service_intersect.go:295`), historique par carte
   (`teammates_service_sections.go:133`), grille joueur × carte (`teammates_squad_charts_sessions_maps.go:343`).
2. **Une base occupée devient un message d'erreur** (vérifié) : quand la requête entière échoue sur une base occupée,
   le serveur rend 503 `db_busy` et la page affiche déjà « Données en cours de mise à jour » avec nouvel essai seul
   (`components/ui/data-updating.tsx`, plan des lectures pendant le rattrapage du 2026-11-30). Mais quand une lecture
   secondaire échoue pour la même cause, `dataIssues.add` la range comme une panne : le 2026-12-20 à 21:37, le
   recalcul des notes des trois amis ajoutés a fait expirer l'historique par carte et la grille (journaux du bureau,
   « swap timeout »), d'où le bandeau signalé par l'utilisateur.
3. **Un coéquipier non suivi disparaît en silence de six blocs** (vérifié pour les appels, déduit pour l'écran) :
   `squadLoader.LoadFor` lit la base personnelle du joueur et échoue sans profil suivi. Appelants : grille joueur ×
   carte, résumé de session (`teammates_service_briefing.go:127`), radar de synergie
   (`teammates_squad_charts_synergy.go:126`), assistances attendues (`teammates_squad_charts_weapons_perf.go:459`),
   stats par minute (`teammates_squad_per_minute.go:207`), performance par session
   (`teammates_squad_session_perf.go:40`). Seule la grille le signale.
4. **La base partagée porte déjà ces chiffres** (déduit) : `PlayerMatchesRepo` lit d'abord les lignes partagées par
   `r.pdb.XUID` (`player_matches_repo.go:116`), puis complète par la base personnelle (note de performance, session,
   dominance, engagement) et `match_skill_rank`. Une lecture partagée seule, par xuid, rendrait les mêmes lignes avec
   les champs personnels vides. Vérification : étape E0.
5. **Ce qui exige le suivi** (vérifié à la lecture du code, 2026-12-20) : la note de performance (relative à
   l'historique du joueur), donc la grille joueur × carte, la performance par session, les courbes « note de
   performance » et « rang & MMR ».

## Décisions (accord de l'utilisateur sur les trois règles, 2026-12-20 : « oui écris le plan »)

- **D-1 Trois situations, trois traitements, plus aucune liste de codes à l'écran.**
  Donnée absente = état du bloc ; application occupée = « mise à jour » et nouvel essai seul ; vraie panne = une phrase.
- **D-2 Lecture secondaire sur base occupée** : le serveur la range sous le code `db_busy` (sans détail), reconnu par
  le prédicat existant de `platform/dbfault`. La réponse reste 200 : le reste de la page s'affiche. Le web affiche le
  composant existant « Données en cours de mise à jour » en tête de page et relance la requête toutes les 5 s
  (`DB_BUSY_RETRY_MS`) tant que le code est présent.
- **D-3 Coéquipier non suivi = présent partout.** `LoadFor` lit ses lignes partagées par xuid quand il n'a pas de
  base personnelle. Les blocs à note de performance gardent sa ligne, sans valeur (« — »), avec l'aide « Disponible
  quand tous ses matchs sont synchronisés. ». La grille joueur × carte affiche son nombre de matchs par carte, cellules
  sans couleur. Aucun bloc ne propose d'action dans la cellule.
- **D-4 Une ligne discrète sous le choix de l'escouade** remplace le bandeau des non-suivis. Textes validés par
  l'utilisateur le 2026-12-21 (le mot « suivre » est retiré des textes de la page Escouade, jugé obscur). Administrateur :
  « Note et rang de Chocoboflor : pas encore disponibles. » et bouton « Synchroniser tous ses matchs » (plusieurs
  joueurs : « Note et rang de Chocoboflor et Madina97294 : pas encore disponibles. » et « Synchroniser tous leurs
  matchs »). Dialogue gardé (limite d'historique, « depuis aujourd'hui » par défaut) : titre « Synchroniser tous les
  matchs de Chocoboflor ? » (pluriel : « … de Chocoboflor et Madina97294 ? »), texte « Ses anciens matchs sont
  récupérés jusqu'à la profondeur choisie, puis chaque nouveau match automatiquement. » (pluriel : « Leurs anciens
  matchs… »). Autre utilisateur, sans bouton (l'ajout d'un joueur est réservé à l'administrateur par le serveur ;
  décision de l'utilisateur du 2026-12-21 : la phrase seule, pas de demande à l'administrateur) : « Note et rang de
  Chocoboflor : pas encore disponibles. Seul l'administrateur peut synchroniser ses matchs. » Retours du dialogue,
  alignés par le pilote sur ce vocabulaire : « Synchronisation lancée : Chocoboflor. » et « Synchronisation
  impossible : Chocoboflor. »
- **D-5 Coéquipier suivi dont la première synchronisation tourne** : même ligne, texte « Synchronisation des matchs de
  Chocoboflor en cours. », sans bouton.
- **D-6 Vraie panne** (tout autre échec de lecture secondaire) : une phrase en tête de page, ton avertissement :
  « Une partie de la page n'a pas pu se charger. Recharge la page. » Aucune mention du journal ni de code.
  Les messages par code (`dataIssues.*` des dictionnaires, `formatDataIssues`) sont supprimés. Le serveur garde ses
  codes et son journal ERROR.
- **D-7 Dans le périmètre : les recalculs au démarrage qui font expirer les lectures.** Constat né de ce chantier,
  donc traité ici (étape E5), pas au backlog. E0.4 mesure ; E5 corrige la cause mesurée selon cette règle :
  si les expirations tombent pendant les rafales du recalcul des notes d'un joueur ajouté, la lecture de la page
  attend la fin de la rafale en cours au lieu d'expirer (budget d'attente par requête et non par lecture, découverte 3
  du plan du 2026-11-30) ; si elles tombent ailleurs, la cause est écrite ici et corrigée dans E5 avec son test.
  Critère de clôture : sur une copie des données du bureau, ajouter un joueur puis ouvrir la page Escouade pendant
  son recalcul ne produit aucune expiration de lecture dans le journal.
- **D-8 Maquette avant le code web** : une page HTML simple qui défile, chaque état activé (non suivi, en cours de
  récupération, occupé, panne), publiée en artefact privé. L'utilisateur la valide avant E3.
- **D-9 Contrat d'API inchangé** : `db_busy` est un code de plus dans `data_issues[].code` (chaîne libre), aucun
  champ neuf. Seule E2 peut toucher `openapi.yaml` et `generated.ts`, et seulement si E0 montre qu'un champ manque.

- **D-10 Aucune fausse note** (décision du pilote, 2026-12-21, née du témoin d'E2 ; confirmée par l'utilisateur le 2026-12-21, joueurs suivis sans note compris) : une carte
  de joueur sans note de performance n'en affiche pas. Le repli « 50 + 10 × (K/D − 1) » de
  `squadagg.computeOneCard`, qui déguisait un K/D en note et entrait dans le score d'escouade, est supprimé. Le score
  d'escouade se calcule sur les seules cartes notées ; aucune carte notée = pas de score d'escouade.

Ce qui revient à l'utilisateur seul : la validation de la maquette (E-M), la fusion dans `release/v8.3.4`, `main`.

## Étapes

Ordre : E0, puis E1, E2, E5 et E-M en parallèle, puis E3, puis E4. Chemin critique : E0 (faisabilité de D-3 et
mesure de D-7), puis E2. Effort : E0 rapide, E1 rapide, E2 moyen, E5 moyen, E-M rapide, E3 moyen, E4 moyen.

### E0 — diagnostic et témoins avant (Fable, pilote)

- [x] E0.1 Vérifier sur pièces le constat 4 : lire `player_matches_repo.go`, `player_matches_loaders.go`,
      `player_matches_scan.go`, et dire comment une lecture partagée seule par xuid se branche (poignée sans base
      personnelle, ou dépôt dédié). Écrire le choix ici, avant E2.
      **Résultat** (vérifié, `player_matches_loaders.go:11-40`) : les lignes partagées passent par
      `pdb.SharedReadDB()` et la clé `r.pdb.XUID` ; la base personnelle ne sert qu'aux enrichissements
      (`player_match_enrichment_latest`) et à `match_skill_rank` ; `match_csrs_latest` est partagée.
      **Choix** : une méthode dédiée `PlayerMatchesRepo.LoadSharedOnly(ctx, xuid, gamertag, filters)`, qui réutilise
      `buildSharedQuery` (garde campagne compris) et les chargeurs partagés paramétrés par xuid, enrichissements vides ;
      les filtres qui exigent la base personnelle (`HadBotTeammate`, tri par note) sont refusés
      (`ErrPlayerMatchFiltersInvalid`). Le porteur du lecteur partagé est la base du joueur principal
      (`resolveAnyPlayerDB`, patron de `LoadMedals`). Écarté : une poignée sans base personnelle (un `nil` exposé à
      tout code qui lit `pdb.Player`).
- [x] E0.2 Dire comment `LoadFor` obtient le xuid d'un non-suivi (participants du match, annuaire des noms) et
      vérifier qu'un gamertag ambigu ne se résout pas sur un autre joueur.
      **Résultat** (vérifié, `teammates_service_kpis.go:49-83`) : le service résout déjà le xuid de chaque coéquipier
      sélectionné (top coéquipiers par xuid, sinon `LookupXUIDByGamertag`) et le porte dans `TeammateRow.XUID`. Les
      six appelants reçoivent ce xuid résolu (table gamertag vers xuid), jamais une nouvelle résolution par nom.
      Défaut trouvé dans la même résolution (vérifié, `squad_repo.go:139-157`) : `gamertag ILIKE ?` traite `_` et `%`
      comme des jokers ; corrigé dans E2 (comparaison exacte sans casse).
- [~] E0.3 Remplacé par E2.0 : aucun serveur de développement ne tourne, et en lancer un sur une copie touche les
      dossiers réels des réglages ; le témoin se prend au niveau du service, sur des chargeurs simulés. Texte initial :
      Témoins avant : réponse JSON de `POST /pages/teammates` sur une copie des données de développement, pour
      une session avec un coéquipier non suivi, rangée dans le scratchpad du pilote.
- [x] E0.4 Mesure D-7 : compter dans les journaux du bureau du 2026-12-20 les expirations de lecture, leur durée
      totale et ce qui écrivait à ce moment ; résultat écrit ici, il fixe le correctif d'E5.
      **Résultat (vérifié dans `service.log`, `general.log`, `provider.log` du bureau)** :
      - Cause du recalcul : les bases importées de Chocoboflor et Madina97294 n'avaient pas de révision des formules
        rangée (`stored=""`), d'où un recalcul complet par joueur au démarrage (ADR 0047). Attendu une fois par
        joueur ajouté.
      - Rafales : 2,0 à 2,2 s de détention de l'écrivain, une toutes les 2,1 s environ, plafonnées par la durée et
        non par le nombre (14 matchs par rafale au lieu de 50). Madina97294 : 1 274 matchs, 42 rafales faites et
        698 matchs restants à la fermeture (21:39:35). Durée estimée par joueur : environ 3 minutes.
      - Expirations : 49 lignes, toutes entre 21:37:30 et 21:37:41, en deux vagues (accueil puis Escouade). Dans
        chaque vague, toutes les lectures d'une même page expirent à la même milliseconde : elles attendaient la même
        transition. Aucune expiration après 21:37:41, alors que les rafales ont continué jusqu'à 21:39:35.
      - Budget : 3 s d'attente par lecture (`middleware.DefaultUserFacingReadBudget`), rafale 2,0 à 2,2 s, fenêtre
        de lecture 150 ms (`reader_turn.go`). Une rafale seule ne dépasse pas le budget : l'attente dépassée vient
        de la transition qui suit ou d'une rafale enchaînée (déduit ; E5.0 le prouve par un test).
      - **Découverte qui change E1** (vérifié) : sur la page Escouade, une trentaine de lectures ont échoué
        (`teammates_radar_load_failed`, `teammates_per_minute_load_failed`, `teammates_briefing.load_failed`,
        journal des morts, boucliers, emprise…) mais **trois seulement** sont remontées à l'écran. Les autres sont
        journalisées puis la page s'affiche amputée, sans rien dire. E1 doit donc attraper toute expiration de la
        requête, pas seulement celles du collecteur.

Gate E0 : les quatre réponses écrites dans ce plan, sous chaque item.

### E1 — serveur : base occupée rangée à part (Sonnet, piste A)

- [x] E1.1 Témoin occupé : une requête de la page dont TOUTES les lectures partagées expirent rend aujourd'hui des
      blocs vides sans `db_busy` (test rouge avant correctif).
- [x] E1.2 Marqueur par requête : nouveau petit paquet sans dépendance (`internal/platform/readbusy` :
      `With(ctx)`, `Mark(ctx)`, `Seen(ctx)`). `sharedprovider.Get` appelle `Mark` quand il rend `ErrSwapTimeout`
      (point unique de cette erreur, `sharedprovider/errors.go:16`). Le middleware `UserFacingReadBudget` pose le
      marqueur sur chaque requête.
- [x] E1.3 `TeammatesService.GetPage` : en fin de construction, si `readbusy.Seen(ctx)`, ajoute une seule entrée
      `db_busy` (constante `DataIssueDBBusy`, `domain/teammates.go`) ; `dataIssues.add` ne range plus une expiration
      comme une panne (journal WARN au lieu d'ERROR, comme le handler).
- [x] E1.4 Tests : une lecture secondaire quelconque (radar, par minute) qui expire suffit à rendre `db_busy` ;
      une autre panne garde son code ; aucune expiration = aucune entrée.

Gate E1 : `cd apps/go-api && go test ./internal/service/teammates/... ./internal/domain/...` ; `go vet` des mêmes.

Résultat E1 (vérifié par le pilote) : commits `86b2f0e3ec` et `8ee644e28a`, fusionnés sur la branche du chantier.
Gate vert (codes de sortie 0). Test rouge avant correctif : `TestGetPage_DBBusy_ExpirationDUneLectureSecondaire`.
Lien réel fournisseur vers marqueur : `TestProvider_ExpirationDeLecture_MarqueLaRequete_integration`, rouge quand le
marqueur est retiré (rejoué par le pilote), vert avec.

### E2 — serveur : lecture partagée d'un coéquipier non suivi (Sonnet, piste B)

- [x] E2.0 Témoin avant : test de service qui construit la page avec un coéquipier suivi et un non suivi (chargeur
      simulé) et capture les six blocs ; sortie rangée, comparée après E2.3 (seuls les blocs du non-suivi changent).
- [x] E2.1 Lecture partagée seule par xuid, selon le choix d'E0.1, sous `platform/duckdb/`.
- [x] E2.1b `LookupXUIDByGamertag` : comparaison exacte sans casse (`lower(gamertag) = lower(?)`), test avec `_`.
- [x] E2.2 `SquadV2LoaderAdapter.LoadSharedFor(ctx, slug, xuid, gamertag, filters)` et méthode du port
      `squadagg.SquadV2Loader` ; un seul helper du service charge un membre : `LoadFor`, puis sur
      `ErrCapabilityNotSupported` (non suivi ou sans base) `LoadSharedFor` avec le xuid résolu. La cause reste émise
      (`teammate_not_tracked` / `teammate_not_synced`) pour le web. Mémo de la page (`lecturesDeLaPage.membre`) : clé
      avec le xuid.
- [x] E2.3 Les six appelants du constat 3 reçoivent des lignes ; la grille compte les matchs, la note reste vide.
- [x] E2.4 Tests : dépôt sur DuckDB `:memory:` (non-suivi, gamertag ambigu) ; service (le non-suivi apparaît dans les
      stats par minute et le radar, pas de note).

Gate E2 : `go test ./internal/platform/duckdb/... ./internal/service/...` ;
`go test -tags=integration -p 1 ./internal/platform/duckdb/...` ; témoin E0.3 rejoué : seuls les blocs du non-suivi
changent.

Résultat E2 (vérifié par le pilote) : commits `9d29dfcb8c` et `711d4d9812`, fusionnés (`13f1888841`). Témoin avant /
après (scratchpad du pilote, `e2_temoin_*.txt`) : le joueur principal et le coéquipier suivi sont identiques ; le
non-suivi apparaît dans les six blocs, la grille compte ses matchs, sa note reste vide. Le témoin a révélé la fausse
note de D-10, corrigée (score d'escouade du témoin : 75 avec ou sans le non-suivi). Écarts au plan : la table gamertag
vers xuid est portée par la copie de la requête (`xuidsMembres`) et non passée en paramètre ; le rang du match reste
vide pour un non-suivi (son type de classement vit dans la base personnelle). Contrat : `score` d'une carte de joueur
devient facultatif (`openapi.yaml`, `generated.ts` régénérés). Gate rejoué par le pilote sur la branche du chantier
après fusion d'E1, E2 et E5 : `go test` service, domain, api, readbudget, readbusy et
`-tags=integration -p 1 ./internal/platform/duckdb/` : codes de sortie 0.

### E-M — maquette (Sonnet, en parallèle d'E1 et E2)

- [x] E-M.1 Page HTML simple, quatre états de D-2 à D-6, textes FR exacts, publiée en artefact privé. Six états (A à F) et la liste des messages retirés : https://claude.ai/artifact/VTMLMqQ3VbpcBpoaoexVNL
- [x] E-M.2 Chaque état ouvert et relu avant publication (vérification hors navigateur). jsdom, 20 contrôles sur 20, rejoués par le pilote (code de sortie 0).

Gate E-M : accord de l'utilisateur sur la maquette, écrit dans ce plan.

Résultat E-M : maquette validée par l'utilisateur le 2026-12-21, avec les textes réécrits de D-3, D-4 et D-5 (« parfait
je valide, pas besoin de refaire une maquette ») ; la maquette publiée garde les anciens textes, ce plan fait foi.

### E3 — web (Sonnet, après E1, E2 et E-M)

- [x] E3.1 `squadDataIssues.ts` : trois sorties (occupé, panne, coéquipiers non suivis ou en récupération) ;
      suppression de `formatDataIssues` et des textes par code (fr, en, contrat).
- [x] E3.2 `SquadLayout.tsx` : `DataUpdating` sur `db_busy`, relance toutes les 5 s par la règle existante du
      `queryClient` ou une option de la requête, décision dans un `*.logic.ts` ; phrase unique de D-6.
- [x] E3.3 `SquadUntrackedNotice.tsx` devient la ligne discrète de D-4 et D-5.
- [x] E3.4 Blocs à note : « — » et aide « Disponible quand tous ses matchs sont synchronisés. » pour un non-suivi
      (cartes de joueur sans note de `SquadVerdict.tsx` comprises) ; grille : nombre de matchs, cellules neutres.
- [x] E3.5 Tests : un par état ; aucun texte « non chargé » rendu (recherche dans les dictionnaires de la feature).
- [x] E3.6 Découverte : suppression du composant mort `PlayerScoreCard.tsx` de la page Escouade et de ses tests.

Décisions du pilote (2026-12-21, sur questions de l'agent) : le message « mise à jour » et la phrase de panne restent
sous la barre de filtres collante (emplacement du message existant) ; la grille affiche le nombre de matchs en case
neutre pour toute case sans note, suivi ou non (la grille ne distingue pas les deux, et le compte reste vrai).

Gate E3 : `npx vitest run src/features/squad --maxWorkers=2` ; `npm run typecheck` après purge de
`node_modules/.tmp` ; `npm run lint` ; `node ../../tools/lint-cross-feature-imports.mjs`.

Résultat E3 (vérifié par le pilote) : commits `0c7936879d` et `451bbfe3bb`, fusionnés (`dbea12c0af`). Gate rejoué par
le pilote sur la branche du chantier : vitest complet, types, lint et imports entre features, codes de sortie 0.
Écart : l'aide de « Composition stricte » dit « autre joueur de LevelUp » au lieu de « autre joueur suivi ».

### E5 — serveur : lectures qui attendent la fin d'une rafale (Sonnet, piste C, après E0 ; en parallèle d'E1 à E3)

- [x] E5.0 Test rouge qui reproduit la mesure d'E0.4 : un écrivain enchaîne des rafales de 2 s séparées par le tour
      des lecteurs ; une suite de lectures d'une requête au budget de 3 s en voit au moins une expirer. Le test nomme la
      cause (transition après la rafale, rafale enchaînée avant le passage du lecteur, ou autre), écrite ici.
- [x] E5.1 Correctif choisi par la règle de D-7 sur la mesure d'E0.4, dans `sharedprovider` ou le lecteur de la page.
- [x] E5.2 Test rouge avant, vert après : une lecture de la page pendant une suite de rafales d'écriture aboutit.
- [~] E5.3 Critère de D-7 rejoué sur une copie des données du bureau (chemins des réglages neutralisés avant).
      Remplacé (décision du pilote, 2026-12-20) : un serveur lancé sur une copie des données du bureau synchronise
      avec le jeton du joueur et ferait tourner son jeton de rafraîchissement, que l'application réelle perdrait (règle
      des jetons : ne jamais perdre une rotation). Le critère est tenu par les tests d'intégration sur une vraie base
      DuckDB (`read_budget_rafales_integration_test.go`) et par une vérification à l'écran de l'utilisateur après
      mise à jour de l'application de bureau (E4.5).
- [x] E5.4 Plafond total d'attente par requête (10 s), pour qu'une page ne pende pas N rafales : au-delà, les
      lectures expirent et la page dit « mise à jour » (E1). Tests du cumul et du plafond.
- [x] E5.5 Tests de rafales robustes à la charge : 10 passes sur 10 pendant une autre suite en parallèle (un échec
      isolé constaté sur un premier essai).

Cause nommée par E5.0 (vérifiée par le test rouge `TestBudgetRequete_SuiteDeLecturesPendantRafalesEnchainees`) : la
borne du budget de 3 s se posait à la première attente de la requête et n'était jamais effacée ; la lecture suivante,
derrière la rafale suivante, n'avait que le reste du budget. Correctif E5.1 (`a503ae94ff`) : une lecture admise efface
la borne (`readbudget.Budget.Admitted`, remplacé par `WaitBegin` / `WaitEnd` en `6858c5cd53`). D-7 précisée : le
budget borne une attente continue ; le plafond d'E5.4 (`readbudget.TotalWaitCap`, 10 s, attentes parallèles comptées
une fois, aucun plafond pour un travail détaché) borne la requête entière. Tests de rafales à l'échelle 1/4 (rafale
500 ms, budget 750 ms) : 10 passes sur 10 pendant la suite `archlint` en parallèle. L'échec isolé du premier essai (à
l'ancienne échelle 1/10) ne s'est plus reproduit. Fusionné sur la branche du chantier (`694986d649`).

Gate E5 : `go test -tags=integration -p 1` des paquets touchés ; journal de l'essai E5.3 sans expiration.

### E4 — intégration, revue, livraison (pilote ; revue Fable, après E3 et E5)

- [x] E4.1 Gates de fusion dans la release (skill `levelup-livraison`, section 0) : `go test ./...`, intégration
      des paquets touchés, `npx vitest run` complet une fois, en parallèle.
- [x] E4.2 Revue adversariale du diff cumulé, une ronde (Fable) ; constats de ce chantier tous corrigés avant fusion.
- [x] E4.3 Docs : amendement de l'ADR 0045 du 2026-12-20 complété (coéquipiers lus sans suivi) ; entrées
      « Unreleased » des deux CHANGELOG réécrites ; entrée du journal. Ajout : amendement du 2026-12-21 de l'ADR 0016
      (budget d'attente par requête, marqueur unique), la règle de lecture ayant changé.

Résultat E4.1 et E4.2 (vérifié par le pilote) : `go test ./...` (261 paquets), vitest complet (18 872 tests), types,
lint, imports entre features : codes de sortie 0. Revue en une ronde, deux relecteurs Sonnet (Fable refusé faute de
crédits, deux essais) : 3 constats recevables (P2), corrigés dans `feat/escouade-e4` avec test rouge puis vert
(`f1ce8af034`, `e34ef9a42e`, `4bd097e930`, fusionnés `f68ef764b8`) ; gates des paquets touchés rejoués, verts.
- [x] E4.4 Nouvelle demande de fusion vers `release/v8.3.4` ; CI relue (`gh run list --branch feat/suivre-coequipier
      --workflow CI --limit 1`).
- [x] E4.5 Vérifs écran à ajouter à l'artefact des vérifications de l'utilisateur (une par état). Six lignes, ordres 1517 à 1522.

## Statuts et règles

`[x]` fait, `[~]` couvert ailleurs (référence), `[!]` non traité (justification écrite). Aucune case vide à la
clôture. Une étape ne commence que quand la précédente a passé son gate. Clos = toutes les cases statuées, gates
passés, demande de fusion ouverte et CI verte.

Reprise de session : lire « Statut » en tête et les cases ci-dessus, puis `git log --oneline -10` de la branche.

## Découvertes

Un constat né de ce chantier se traite dans ce chantier : il reçoit un item ici. Seul ce qui ne touche ni la page
Escouade ni ses lectures est noté à part, avec la raison.

- 2026-12-21, hors de la page Escouade : le mot « suivi » reste dans d'autres textes (« Sans coéquipier suivi » de
  Tendances, « ami suivi » d'Ascension, pages d'administration). Noté à part : l'utilisateur a jugé le mot obscur sur la
  page Escouade seulement ; l'étendre aux autres pages est une décision à lui proposer.
- 2026-12-21, dans la page Escouade : `features/squad/components/PlayerScoreCard.tsx` sans appelant hors tests, avec
  `score` obligatoire contraire au contrat neuf. Traité dans E3 (E3.6).
