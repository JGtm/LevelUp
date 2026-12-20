# Plan — page Escouade : coéquipiers toujours visibles, messages pour l'utilisateur (2026-12-20)

Branche : `feat/suivre-coequipier` (worktree `LevelUp-wt-suivre`), tirée de `release/v8.3.4`. Son premier commit
(`98e1a12150`, demande de fusion 257 fermée le 2026-12-20 pour reprendre l'ensemble) sert de base : causes des
coéquipiers sans données nommées côté serveur, suivi en un clic, joueur par défaut du bureau.
Statut : plan validé par l'utilisateur le 2026-12-20 (« ok go »). Exécution en cours, étape E0.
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
  base personnelle. Les blocs à note de performance gardent sa ligne, sans valeur, avec l'aide « Note de performance
  disponible quand ce joueur est suivi ». La grille joueur × carte affiche son nombre de matchs par carte, cellules
  sans couleur. Aucun bloc ne propose d'action dans la cellule.
- **D-4 Une ligne discrète sous le choix de l'escouade** remplace le bandeau des non-suivis. Administrateur :
  « Note de performance et rang de Chocoboflor : disponibles en le suivant. » et bouton « Suivre » (plusieurs
  joueurs : « de Chocoboflor et Madina97294 : disponibles en les suivant. »). Autre utilisateur, sans bouton :
  « Note de performance et rang de Chocoboflor : disponibles quand ce joueur est suivi. » Le dialogue de suivi du
  premier commit (limite d'historique, « depuis aujourd'hui » par défaut) est gardé.
- **D-5 Coéquipier suivi dont la première synchronisation tourne** : même ligne, texte « Récupération des données de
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

Ce qui revient à l'utilisateur seul : la validation de la maquette (E-M), la fusion dans `release/v8.3.4`, `main`.

## Étapes

Ordre : E0, puis E1, E2, E5 et E-M en parallèle, puis E3, puis E4. Chemin critique : E0 (faisabilité de D-3 et
mesure de D-7), puis E2. Effort : E0 rapide, E1 rapide, E2 moyen, E5 moyen, E-M rapide, E3 moyen, E4 moyen.

### E0 — diagnostic et témoins avant (Fable, pilote)

- [ ] E0.1 Vérifier sur pièces le constat 4 : lire `player_matches_repo.go`, `player_matches_loaders.go`,
      `player_matches_scan.go`, et dire comment une lecture partagée seule par xuid se branche (poignée sans base
      personnelle, ou dépôt dédié). Écrire le choix ici, avant E2.
- [ ] E0.2 Dire comment `LoadFor` obtient le xuid d'un non-suivi (participants du match, annuaire des noms) et
      vérifier qu'un gamertag ambigu ne se résout pas sur un autre joueur.
- [ ] E0.3 Témoins avant : réponse JSON de `POST /pages/teammates` sur une copie des données de développement, pour
      une session avec un coéquipier non suivi, rangée dans le scratchpad du pilote.
- [ ] E0.4 Mesure D-7 : compter dans les journaux du bureau du 2026-12-20 les expirations de lecture, leur durée
      totale et ce qui écrivait à ce moment ; résultat écrit ici, il fixe le correctif d'E5.

Gate E0 : les quatre réponses écrites dans ce plan, sous chaque item.

### E1 — serveur : base occupée rangée à part (Sonnet, piste A)

- [ ] E1.1 `dataIssues.add` : si `dbfault` reconnaît une base occupée, ranger `db_busy` une seule fois par réponse
      (journal WARN), sinon comportement actuel. Constante `DataIssueDBBusy` dans `domain/teammates.go`.
- [ ] E1.2 Test : une lecture de l'historique par carte qui échoue sur base occupée rend `db_busy`, une autre panne
      rend `map_stats`.

Gate E1 : `cd apps/go-api && go test ./internal/service/teammates/... ./internal/domain/...` ; `go vet` des mêmes.

### E2 — serveur : lecture partagée d'un coéquipier non suivi (Sonnet, piste B)

- [ ] E2.1 Lecture partagée seule par xuid, selon le choix d'E0.1, sous `platform/duckdb/`.
- [ ] E2.2 `SquadV2LoaderAdapter.LoadFor` : sans base personnelle, rend les lignes partagées et garde la cause dans
      les données de la réponse (`teammate_not_tracked` / `teammate_not_synced` restent émis pour le web).
- [ ] E2.3 Les six appelants du constat 3 reçoivent des lignes ; la grille compte les matchs, la note reste vide.
- [ ] E2.4 Tests : dépôt sur DuckDB `:memory:` (non-suivi, gamertag ambigu) ; service (le non-suivi apparaît dans les
      stats par minute et le radar, pas de note).

Gate E2 : `go test ./internal/platform/duckdb/... ./internal/service/...` ;
`go test -tags=integration -p 1 ./internal/platform/duckdb/...` ; témoin E0.3 rejoué : seuls les blocs du non-suivi
changent.

### E-M — maquette (Sonnet, en parallèle d'E1 et E2)

- [ ] E-M.1 Page HTML simple, quatre états de D-2 à D-6, textes FR exacts, publiée en artefact privé.
- [ ] E-M.2 Chaque état ouvert et relu avant publication (vérification hors navigateur).

Gate E-M : accord de l'utilisateur sur la maquette, écrit dans ce plan.

### E3 — web (Sonnet, après E1, E2 et E-M)

- [ ] E3.1 `squadDataIssues.ts` : trois sorties (occupé, panne, coéquipiers non suivis ou en récupération) ;
      suppression de `formatDataIssues` et des textes par code (fr, en, contrat).
- [ ] E3.2 `SquadLayout.tsx` : `DataUpdating` sur `db_busy`, relance toutes les 5 s par la règle existante du
      `queryClient` ou une option de la requête, décision dans un `*.logic.ts` ; phrase unique de D-6.
- [ ] E3.3 `SquadUntrackedNotice.tsx` devient la ligne discrète de D-4 et D-5.
- [ ] E3.4 Blocs à note : aide « disponible quand ce joueur est suivi » pour un non-suivi ; grille : nombre de
      matchs, cellules neutres.
- [ ] E3.5 Tests : un par état ; aucun texte « non chargé » rendu (recherche dans les dictionnaires de la feature).

Gate E3 : `npx vitest run src/features/squad --maxWorkers=2` ; `npm run typecheck` après purge de
`node_modules/.tmp` ; `npm run lint` ; `node ../../tools/lint-cross-feature-imports.mjs`.

### E5 — serveur : lectures qui attendent la fin d'une rafale (Sonnet, piste C, après E0 ; en parallèle d'E1 à E3)

- [ ] E5.1 Correctif choisi par la règle de D-7 sur la mesure d'E0.4, dans `sharedprovider` ou le lecteur de la page.
- [ ] E5.2 Test rouge avant, vert après : une lecture de la page pendant une suite de rafales d'écriture aboutit.
- [ ] E5.3 Critère de D-7 rejoué sur une copie des données du bureau (chemins des réglages neutralisés avant).

Gate E5 : `go test -tags=integration -p 1` des paquets touchés ; journal de l'essai E5.3 sans expiration.

### E4 — intégration, revue, livraison (pilote ; revue Fable, après E3 et E5)

- [ ] E4.1 Gates de fusion dans la release (skill `levelup-livraison`, section 0) : `go test ./...`, intégration
      des paquets touchés, `npx vitest run` complet une fois, en parallèle.
- [ ] E4.2 Revue adversariale du diff cumulé, une ronde (Fable) ; constats de ce chantier tous corrigés avant fusion.
- [ ] E4.3 Docs : amendement de l'ADR 0045 du 2026-12-20 complété (coéquipiers lus sans suivi) ; entrées
      « Unreleased » des deux CHANGELOG réécrites ; entrée du journal.
- [ ] E4.4 Nouvelle demande de fusion vers `release/v8.3.4` ; CI relue (`gh run list --branch feat/suivre-coequipier
      --workflow CI --limit 1`).
- [ ] E4.5 Vérifs écran à ajouter à l'artefact des vérifications de l'utilisateur (une par état).

## Statuts et règles

`[x]` fait, `[~]` couvert ailleurs (référence), `[!]` non traité (justification écrite). Aucune case vide à la
clôture. Une étape ne commence que quand la précédente a passé son gate. Clos = toutes les cases statuées, gates
passés, demande de fusion ouverte et CI verte.

Reprise de session : lire « Statut » en tête et les cases ci-dessus, puis `git log --oneline -10` de la branche.

## Découvertes

Un constat né de ce chantier se traite dans ce chantier : il reçoit un item ici. Seul ce qui ne touche ni la page
Escouade ni ses lectures est noté à part, avec la raison.

- (aucune pour l'instant)
