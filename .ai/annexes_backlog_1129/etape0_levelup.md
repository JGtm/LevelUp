# Étape 0 — instruction sur pièces, LevelUp (plan du backlog du 29 novembre)

Date : 2026-11-29. Tête relue : `3307c92e27` sur `release/v8.3.0`. Lecture seule : rien n'a été écrit dans le dépôt.

Conventions de ce document :
- « vérifié » : relu dans le fichier ou rejoué aujourd'hui. « déduit » : raisonné, avec ce qui le vérifierait.
- Les mesures SQL viennent d'une COPIE de la base partagée de Halo Infinite du poste (état du 2026-11-25, 2 050 matchs),
  interrogée en lecture seule par `cmd/diag_q`, puis supprimée. Aucun fichier sous `data/` n'a été ouvert en place.
- Les rejeux lus sont les artefacts du poste (1 457 fichiers, tous au schéma 127), un fichier à la fois, sans décodage.
- Joueurs en libellés neutres ; un match est désigné par les 8 premiers caractères de son identifiant.
- Chemins relatifs à la racine du dépôt ; `go-api/` abrège `apps/go-api/`, `web/` abrège `apps/web/src/`.

Ce qui contredit une hypothèse du plan est repris en section 5.

---

## 1. Item 0.1 — état de chaque item

### Tableau de synthèse

| Item | Défaut encore présent | Classement | Effort |
|---|---|---|---|
| A.1 | oui (vérifié) | à faire | S |
| A.2 | oui, mais 18 matchs retrouvés, pas 35 (vérifié) | à faire, liste à refaire d'abord | M |
| A.3 | non : aucun lecteur ne filtre sur le code (vérifié) | déjà fait ; un test qui le fige suffit | S |
| A.4 | repli présent, mais 0 joueur humain touché (vérifié) | à faire selon 0.3 (recommandation : clore sans code) | S |
| A.5 | limite présente (vérifié dans l'ADR) | à faire selon 0.3 | S à M |
| A.6 | écart présent (442 matchs), aucune valeur fausse trouvée | à écarter, un contrôle restant | S |
| A.7 | oui : trois colonnes sans lecteur ni écrivain (vérifié) | à faire | M |
| A.8 | coût mesuré : environ 20 ms | à écarter (mesure) | — |
| B.1 | 2 points sur 6 à faire, 3 à écarter, 1 à mesurer | à faire, réduit | S |
| B.2 | pas une dette (vérifié) | à écarter (fermeture sans code) | — |
| B.3 | non fait | à faire après 0.3 | M |
| B.4 | non fait | à faire après 0.3 | M |
| C.1 | oui (vérifié) | à faire | S |
| C.2 | oui (vérifié par lecture, pas à l'écran) | à faire | M |
| C.3 | plausible (lu), non mesuré | à faire, mesure d'abord | M |
| C.4 | oui pour la bulle (vérifié) ; bouton grisé voulu et testé | à faire, réduit | S |
| C.5 | oui : 20 constantes candidates (vérifié) | à faire | S |
| C.6 | oui : 128 retrouvés, dont environ 60 sans preuve | à faire, réduit | M |
| D.1 | oui, trois points (vérifié) | à faire | M |
| D.2 | geste du user | à faire (user) | S |
| D.3 | oui (vérifié) | à faire | S |
| D.4 | oui (vérifié) | à faire | S |
| D.5 | oui (vérifié) | à faire | S |
| D.6 | commentaire déjà corrigé ; `DELETE` présent (vérifié) | à faire, réduit de moitié | S |
| E.1 | oui (vérifié) | à faire | S |
| E.2 | oui (vérifié) | à faire | S |
| E.3 | oui (vérifié) | à faire | S |
| E.4 | oui (vérifié) | à faire | S |
| E.5 | oui, les trois (vérifié, deux gardes rejoués) | à faire | S |
| E.6 | non rejoué | à faire (essai par la piste) | S |
| E.7 | non localisé | à faire (recherche bornée, liste fournie) | S |
| E.8 | non : la doc dit déjà `go run` (vérifié) | déjà fait ; une phrase au plus | — |
| E.9 | oui (prouvé par le calcul) | à faire | S |
| E.10 | oui ; le test réécrit passe mais ne prouve qu'une moitié | à faire, à compléter | S |
| G.1 | oui (déduit) | à faire | S |
| G.1b | oui ; dépend de ce que publie le décodeur | à faire | S à M |
| G.2 | attend la v1.7.0 | à faire | S |
| G.3 | code déjà retiré ; reste une table vide | à faire, très réduit | S |
| G.4 | oui (lu) | à faire | S |
| G.5 | attend la v1.7.0 | à faire | M |

Comptes : 35 « à faire » (dont 1 geste du user), 2 « déjà fait », 3 « à écarter ».

### Piste A — données

**A.1 — « Annexion forcée » compte les captures de tout le match.**
- Défaut présent (vérifié) : `go-api/internal/games/halo_infinite/citations_custom.go:99-110`. La boucle compte tout
  événement « mode », quel que soit son joueur ; seule la mort est filtrée sur le joueur (ligne 112). Les événements
  chargés sont ceux de tous les joueurs du match (`go-api/internal/sync/citations.go:501-505`, vérifié).
- Mesure (vérifié, copie) : 87 matchs de Bases, 77 avec captures. Un match porte en moyenne 64,3 captures distinctes
  pour 8,1 joueurs ; le meilleur joueur en a 12,2 en moyenne. Trois exemples : match `aaaf6c76`, 158 captures au match,
  24 pour le meilleur joueur ; `c4f6ce05`, 118 et 21 ; `1141896d`, 118 et 19. La citation de chaque joueur est donc
  comptée sur environ cinq fois ses propres captures.
- Fichiers : `citations_custom.go`, `citations_custom_test.go` (les cinq cas existants, lignes 95 à 150, construisent
  des événements à relire : certains n'ont peut-être qu'un joueur).
- Recalcul : `levelup backfill --citations-recompute-all` sur copie, puis geste du user. Les valeurs vivent dans les
  bases par joueur (la base partagée ne porte aucune table de citations, vérifié) : le témoin avant se prend là.
- Classement : à faire. Effort S.

**A.2 — temps de jeu écrêté sur les matchs à durée fausse.**
- Défaut présent (vérifié, copie), mais le compte diffère du relevé. Critère rejoué : dernier temps fort du match plus
  de 60 s après la durée du registre. Résultat : 18 matchs (17 à plus de 120 s), 382 lignes de joueurs dont 358 humains.
  Exemples : `dd29957c` (durée 24 s, dernier événement à 674 s), `1c5c10cc` (181 s contre 718 s), `268337cf` (969 s
  contre 1 131 s). Sur ces 18 matchs, « fin moins début » vaut exactement la durée : l'heure de fin est fausse aussi.
- Le relevé du backlog dit 35 matchs et environ 550 joueurs. Son critère n'est écrit nulle part dans le dépôt (cherché
  dans le plan du 24 novembre et ses annexes). Déduit : il comparait la durée à la longueur du rejeu.
- Mesure à faire par la piste, avant tout code : refaire la liste par deux critères et prendre l'union. (1) le critère
  ci-dessus ; (2) `frameCount × frameIntervalMs` de l'artefact de rejeu, comparé à `duration_seconds`. Écrire la liste
  (8 caractères, durée rangée, durée lue) dans l'annexe.
- Fichiers : une commande neuve sous `go-api/cmd/levelup/`, le persisteur `go-api/internal/persist/kickoff_persister.go`
  (il n'écrit aujourd'hui ni `duration_seconds` ni `end_time` : à étendre, et le garde
  `go-api/internal/archlint/kickoff_write_guard_test.go` avec lui), `go-api/internal/sync/kickoff/`.
- La commande appelle l'API Halo : essai sur copie par la piste avec accord, jamais par un agent sans jeton.
- Classement : à faire. Effort M.

**A.3 — temps forts « mode » sans code (D-8).**
- Mesure (vérifié, copie) : 21 712 événements « mode » ; 20 666 au code 10 sur 485 matchs ; 1 046 sans code sur 43
  matchs. Aucun autre code. Conforme à D-8.
- Lecteurs d'événements « mode », tous relus aujourd'hui. Aucun ne lit le code :
  1. `go-api/internal/games/halo_infinite/citations_custom.go:101` : compte par type, joueur et instant.
  2. `go-api/internal/games/halo_infinite/events.go:118-119` : passe le type « mode » en `MatchEventImpulse` pour la
     chronologie du match.
  3. `go-api/internal/analysis/temporal/engagement_signals.go:123` : compte les événements « mode » du joueur.
  4. `go-api/internal/analysis/temporal/engagement_calibration.go:48` : poids par type.
  5. `go-api/internal/sync/citations.go:501-505` : la requête ne sélectionne pas `type_hint`.
  6. `go-api/internal/platform/duckdb/engagement_score_repo_queries.go:113-147` et `highlight_events_repo.go:205` :
     filtres par type seulement (déduit pour le second : seul le filtre a été relu).
  7. `go-api/internal/persist/events_completion_surplus.go:120-127` : hors médaille, la clé est (type, instant, joueur).
     Le code n'y entre pas, donc un rejeu des événements ne double pas ces 43 matchs.
  8. Halo 5 : `go-api/internal/games/halo_5/events.go:30` et `ingest/objective_impulses.go:44`. Le code y porte
     l'identifiant de l'impulsion, jamais 10 ; aucun lecteur ne compare à 10.
- La seule requête qui sélectionne `type_hint` pour ces événements, `Q15MatchEvents`
  (`go-api/internal/platform/duckdb/queries_match.go:169`), n'a aucun appelant (vérifié par recherche, tests compris).
- Classement : déjà fait. Reste possible : un test qui fige « code absent accepté » sur la citation et l'engagement, et
  le retrait de `Q15MatchEvents` (règle 7). Effort S. Aucune écriture sur la base partagée.

**A.4 — notes quand le temps de jeu manque.** Preuve en section 2, décision en section 3 (c).
- Replis présents (vérifié) : `go-api/internal/sync/performance.go:64` (600 s), `performance_helpers.go:52-56` et
  `:241`, `go-api/internal/sync/skill/skill_v2_quit_penalty.go:354-361` (poids 0, puis 1 côté solveur :
  `go-api/internal/analysis/skill_v2/ep/match2team.go:77-90`), `skill_v2_quit_penalty.go:80-140` (ordre des partants).
- Classement : à faire selon 0.3. Effort S si la formule ne change pas ; une révision et un rejeu des notes sinon.

**A.5 — limite de la révision des notes.** Preuve en section 2, décision en section 3 (d).
- Limite écrite (vérifié) : `docs/adr/0050-match-kickoff-single-resolution.md:150-151`.
- Fichiers probables : `go-api/internal/sync/kickoff/write.go` (`Persist` sait quels joueurs changent),
  `go-api/internal/service/scoringrevision/`, `go-api/internal/sync/skill/scoring_revision.go`.
- Classement : à faire selon 0.3. Effort S à M.

**A.6 — durée de l'API différente de « fin moins début ».** Preuve en section 2.
- Classement : à écarter comme défaut de LevelUp, sous un contrôle restant (lecteurs de `end_time`). Effort S.

**A.7 — colonnes mortes du registre des matchs.** Preuve en section 2.
- Classement : à faire. Effort M.

**A.8 — lignes d'objectif rechargées à chaque passage.**
- Code relu : `go-api/internal/sync/performance_helpers.go:35-41`, requête dans
  `go-api/internal/platform/duckdb/objective_team_rows_repo.go:33-48`.
- Mesure (vérifié, copie, ordre de grandeur) : pour le joueur le plus chargé, la jointure rend 5 405 lignes sur 353
  matchs en environ 20 ms (0,102 s contre 0,083 s pour une requête vide, lancement compris). La table entière fait
  6 582 lignes sur 453 matchs.
- Limite de la mesure : requête équivalente en compte, pas la lecture colonne par colonne du code ; base du poste, pas
  celle de production. La piste peut la confirmer par un chronomètre autour de `applyPerfEnrichments` sur copie.
- Classement : à écarter, `[!]` avec cette mesure. Aucun coût visible.

### Piste B — page du match, contrat, historique

**B.1 — restes du plan du 24 novembre.** Six points, relus un par un :
1. `raw_json.medal_name` « sans lecteur » : FAUX aujourd'hui (vérifié). `go-api/internal/persist/events_completion_surplus.go:56-67`
   et `:129` lisent ce nom : c'est la clé qui distingue deux médailles au rejeu des événements. La base ne range pas
   l'autre moitié de l'identité (`medal_type`) ; le nom est donc le seul porteur rangé. Arrêter de l'écrire ferait
   doubler les médailles à chaque rejeu d'un match déjà rempli (déduit du code de `highlightSurplus`). À écarter.
   À corriger en revanche : `go-api/internal/ops/medal_feed_backfill.go:5-7` et `go-api/cmd/levelup/cmd_backfill_medailles_feed.go:8`
   disent encore « plus aucun lecteur ».
2. `LookupMedalMetaByName` : a un appelant de production (vérifié), `go-api/internal/service/replay_medal_labels.go:65`,
   par le port `go-api/internal/port/replay_medals.go:15`. À écarter. Reste possible : retirer la méthode de la grande
   interface `MatchViewRepository` (`go-api/internal/port/repository.go:245` et son double vide `:480`) si rien ne
   l'appelle par elle (déduit, à vérifier par la piste).
3. `MatchHistoryService.dataAdapter` : assigné, jamais lu (vérifié) : `go-api/internal/service/match_history_service.go:75`
   et `:263`. `WithDataAdapter` a cinq appelants (`go-api/internal/api/wire/registry_auth.go:42` et `:127`,
   `registry_career.go:46`, `registry_pages.go:361`, `registry_pages_explorer.go:39`). Attention : `registry_career`
   et d'autres peuvent viser un autre service du même nom de méthode ; relire chaque appelant avant de retirer. À faire.
4. `mapMatchSummaries` de Halo 5 : a un appelant de production (vérifié), `go-api/internal/games/halo_5/capture.go:269`.
   À écarter.
5. Pied de grille à « 0 » : présent (vérifié). `web/components/charts/valueGridModel.ts:192-203` : la somme part de 0
   et s'affiche même si aucune valeur n'a été mesurée dans la colonne. À faire, avec `valueGridModel.test.ts`.
6. Snapshot de surface du contrat : `web/lib/api/contract-surface.snapshot.json`, garde
   `web/lib/api/contract-surface.guard.test.ts`. Le garde tolère les ajouts, donc un retard ne rougit pas. Mesure à
   faire par la piste : `UPDATE_CONTRACT_SURFACE=1 npx vitest run src/lib/api/contract-surface.guard.test.ts`, puis
   `git diff --stat` sur le snapshot ; n'accepter que des ajouts.
- Classement : à faire, réduit aux points 3, 5 et 6 et à deux commentaires. Effort S.

**B.2 — `scoreActions[].target` (D-9).**
- Vérifié : le champ est produit par le décodeur. Module `github.com/JGtm/halo-infinite-film-decoder@v1.6.1` du cache
  de modules, `replay/document_score_actions.go:77` (déclaration) et `:314` (composition, cible résolue lignes 412-422).
- Vérifié : LevelUp ne le compose pas. `go-api/internal/service/replayview/convert_medals.go:47-51` recopie `v.Target`.
- Vérifié : aucun lecteur web (`scoreActions` est lu par `web/features/match-replay/model/playerInstantScore.ts` et
  `playerInstantEstimates.ts`, sans `target`). LevelUp le dit déjà : `go-api/internal/testutil/replay_non_servis_v160.go:20`.
- La règle 18 exclut les champs du décodeur. Classement : à écarter, entrée fermée sans code.

**B.3 — séries temporelles des éliminations d'objectif.** Décision en section 3 (a).
- Existant (vérifié) : six colonnes sur la fiche de match (`web/features/match-view/MatchScoreboard.logic.ts`, commit
  `15f9300c3b`) : porteurs de drapeau éliminés, rapporteurs éliminés, éliminations en attaque et en défense de zone,
  porteurs du crâne éliminés, aides sur le VIP. Le cumul servi aux séries temporelles
  (`go-api/internal/domain/objective_aggregate.go:9-22`) ne porte aucune de ces six grandeurs.
- Fichiers : `objective_aggregate.go`, le service `go-api/internal/service/timeseries_service*.go`, sa lecture sous
  `go-api/internal/platform/duckdb/`, `web/features/timeseries/TimeseriesObjectiveCard.tsx`, manifeste i18n
  `timeseries`, `make generate-types`. Règle du projet : un indicateur multi-matchs va aussi en Sessions et en Escouade.
- Classement : à faire après 0.3. Effort M.

**B.4 — limite d'historique (D-5).** Décision en section 3 (b).
- Existant (vérifié) : `go-api/internal/sync/historystate/historystate.go:6-17` (rattrapage sans limite, par tranches,
  jusqu'à la fin de l'historique ; clé `history_complete_at`), `:54` (`MaxDepth` 50 000). Trois parcours le lisent :
  `go-api/internal/sync/v2/fetchers_history.go:218`, `go-api/internal/sync/engine.go:255`,
  `go-api/internal/games/halo_5/livesync/backfill_walk.go:59`.
- Écran actuel : `web/features/settings/HistoryState.tsx` et `SyncNowCard.tsx` (état de l'historique par titre, texte
  résolu par le serveur) ; onboarding : `web/features/setup/StepInitialSync.tsx`.
- Fichiers : `historystate` (une limite lue en un point, fin d'historique rangée quand la limite est atteinte), le
  réglage par joueur et par titre (à côté de l'interrupteur de synchronisation par titre de `db_profiles.json`, déduit),
  `go-api/internal/service/history_sync_service.go`, les trois parcours, l'écran, les messages
  `go-api/internal/i18n/messages/*.toml`.
- Classement : à faire après 0.3. Effort M.

### Piste C — rejeu (web)

**C.1** — présent (vérifié) : `web/features/match-view/MatchNemesisCards.logic.ts:11` (« un bot […] n'est jamais un
antagoniste ») ; `web/lib/replay/replayDocumentSchema.ts:12` (« 58 clés », le schéma en porte bien plus : à recompter,
ou retirer le nombre) ; deux hooks jumeaux `web/features/_shared/assists/useElementWidth.ts` et
`web/features/synthesis/WeaponRecordsRuler.tsx`, inscrits `web/lib/layout/resizeObserver.guard.test.ts:38` et `:40`.
À faire. Effort S.

**C.2** — présent (vérifié par lecture, non vu à l'écran) : `web/lib/replay/relief/shading.ts:6`, `:24`, `:77`. Le
lissage est une moyenne 5 × 5 des pixels connus, sans arrêt aux ruptures de hauteur ; l'ombrage lit ces hauteurs
lissées (`:87-91`). Fichiers : `shading.ts`, ses tests, l'instantané de palette. Validation à l'écran sur plusieurs
cartes. À faire. Effort M.

**C.3** — preuve en section 2. À faire, mesure d'abord. Effort M.

**C.4** — bulle : présent (vérifié), `web/features/match-replay/model/chatterBubbles.ts:15` (`CHATTER_LIFE_MS = 2600`,
soit 0,65 s réelle à 4× si l'âge est compté en temps de match : déduit, à confirmer dans `chatterLayer.ts`). Bouton
épinglé : l'état « atteignable mais grisé, avec sa raison » est le comportement voulu et testé
(`web/features/match-replay/settings/chatterSettings.test.ts:81`) : le changer est une décision de comportement, à
montrer au user avant. Mémoire des voix : mesure dans un navigateur par le pilote. À faire, réduit. Effort S.

**C.5** — présent (vérifié) : 20 constantes au suffixe `_M` hors conversion, par exemple
`web/features/match-replay/layers/placementShroud.ts:32`, `placementWall.ts:80` et `:119`, `placementShapes.ts:293`,
`model/feedZone.ts:67` et `:70`, `model/killFx.ts:44`, `model/padPresenceRefine.ts:56`, `model/threatSensor.ts:78`,
`model/vehicleCycleTime.ts:46`, `lib/replay/translocationCuts.ts:37`, `lib/replay/heatPaint.ts:227-228`,
`features/tactical/tueurs.logic.ts:50-52`. À trier par la piste : lesquelles comparent des unités du jeu (à renommer)
et lesquelles sont de vrais mètres (`features/synthesis/weaponRecords_logic.ts:39` l'est sans doute). Comportement
inchangé. À faire. Effort S (Haiku possible après le tri).

**C.6** — preuve en section 2. À faire, réduit à environ 60 cas. Effort M.

### Piste D — serveur, authentification, synchronisation

**D.1 — pool de jetons.**
- Retrait de consentement ignoré pendant une reconnexion : présent (vérifié).
  `go-api/internal/platform/auth/pool/pool.go:421-475` : la résolution se fait hors verrou (ligne 433, une à trois
  secondes), puis la mise à jour du slot recopie `src.PoolExcluded` lu AVANT la résolution (ligne 458). Un
  `SetShared(xuid, false)` arrivé entre les deux (`pool_sharing.go:72-100`) est écrasé.
- Plafond non tenu pendant le remplissage : présent (vérifié). `pool_background.go:267-280` (`installBootSlot`) ajoute
  le slot sans relire `maxSize`, alors que l'ajout à chaud le relit (`pool.go:467`).
- Tests instables : nommés (vérifié, `go test -race -count=15 ./internal/platform/auth/pool/...`, 68 s) :
  `TestPoolOn429ForToken_AIMDHalvesAccountBudget` échoue 14 fois sur 15 (« budget initial = 2, want 4 »,
  `pool_test.go:478`) : il passe la première fois et échoue à chaque répétition, donc un état partagé survit d'une
  exécution à l'autre (déduit) ; `TestPoolOn429ForToken_NiveauSelonLaDuree` échoue 2 fois sur 15 ; 4 avertissements
  « DATA RACE ».
- Taille : `pool.go` fait 851 lignes (vérifié).
- Fichiers : `pool.go`, `pool_background.go`, `pool_sharing.go`, leurs tests. À faire. Effort M.

**D.2** — geste du user (ligne dans l'artefact des vérifications). Rien à lire dans le code.

**D.3** — présent (vérifié) : étape `accounts` (`go-api/cmd/server/boot_gate.go:54-55`, posée
`go-api/cmd/server/boot_tasks.go:65`), libellé `common.root.server_step.accounts` (`web/app/serverStartup.ts:67`).
Les comptes se résolvent en tâche de fond (`boot_tasks.go:61-62`), l'étape ne dure donc plus. Fichiers : ces trois-là,
le manifeste i18n `common` (fr et en), `serverStartup.test.ts`. À faire. Effort S.

**D.4** — présent (vérifié) : `go-api/internal/sync/kickoff/write.go:50-59` compte à la résolution, avant l'insertion ;
trois appelants (`go-api/internal/sync/engine_fetch.go:95`, `engine_v2bridge.go:104`,
`go-api/internal/service/openspartan_import_service.go:253`). La file acquitte par lots
(`go-api/internal/persist/queue.go:71`) sans point d'accrochage par match : il faut en créer un. À faire. Effort S,
M si le point d'accrochage touche la file.

**D.5** — présent (vérifié) : `go-api/internal/sync/events_replay.go:163-180`. Sans insertion ni avertissement, le
statut tombe sur `no_film`, y compris pour un match déjà rempli. Fichiers : `events_replay.go`, son test,
`go-api/cmd/levelup/cmd_replay_events.go:106` (ligne d'affichage). À faire. Effort S.

**D.6** — commentaire : déjà corrigé (vérifié). `go-api/internal/games/halo_5/capture.go:369-370` et `:399` disent
« aucun passage automatique ne le reprend » (commit `395b4b82e4`, plan du 24 novembre). `DELETE` : présent (vérifié),
`go-api/internal/games/halo_5/livesync/events_backfill_surfaces.go:103-110`. Son commentaire (`:92-94`) dit « tables
sans index », ce qui est faux : `highlight_events` porte deux index (`idx_events_match_type`, `idx_highlight_match`,
vérifié sur la copie). Piste de correctif : passer par l'insertion du surplus de `persist` (plus de `DELETE`). Halo 5
est peu actif : garder le correctif petit. À faire, réduit. Effort S.

### Piste E — hygiène et tests

**E.1** — présent (vérifié) : `go-api/internal/archlint/checkpoint_single_site_test.go:152` et
`no_inline_per_minute_test.go:152` testent `strings.Contains(…, "2026-")`. Modèle à suivre : la garde des jetons
(commit `ff05b2b2b5`). À faire. Effort S.

**E.2 (D-11)** — présent (vérifié). La garde `go-api/internal/archlint/childproc_single_spawn_test.go` balaie
`internal` et les quatre briques (`:27`), pas `pkg`. Quatre lancements nus : `go-api/pkg/duckdbbackup/restic.go:48` et
`:82`, `restorer.go:38` et `:80`. Coût d'y faire entrer `pkg/` : ajouter `"pkg"` à la liste des racines, remplacer les
quatre appels par `childproc.Command` (même signature que `exec.CommandContext`,
`go-api/internal/platform/childproc/childproc.go:29`), corriger deux commentaires (`:13-14` et `:26` de la garde).
Aucune frontière neuve : `pkg/duckdbbackup` importe déjà `internal/platform/atomicfile` (`ddl.go:13`). `pkg/duckdbkeys`
ne lance rien. À faire. Effort S.

**E.3** — présent (vérifié) : `go-api/internal/mapcatalog/store.go:117`, `:130`, `:136`. À faire. Effort S.

**E.4** — présent (vérifié). `scripts/check_test_baseline.sh:80-87` cite les anciens noms de tests, pseudos de joueurs
compris (un texte versionné qui porte encore des pseudos) ; `:434-449` cite `libs/gamefiles` et `libs/film`.
`go-api/internal/archlint/no_unbounded_film_loop_test.go:14`, `:57`, `:161`, `:166`, `:266`, `:274` citent
`libs/film/memguard`. Attention à la ligne 74 : `"libs/film/replay/build_from_film.go"` est une CLÉ de garde résolue
vers la brique, pas un chemin mort ; ne pas la renommer sans relire `internal/briques`. À faire. Effort S.

**E.5** — présent, les trois (vérifié).
- `go-api/internal/service/replay_weapon_labels_completion_test.go:122` lit l'artefact compressé par `os.ReadFile` puis
  le réécrit comme texte (`:130`) ; le fichier existe sur ce poste, donc le test y échoue (déduit, non rejoué). Les
  lignes 113-114 portent en plus un chemin du poste en dur, à retirer.
- Les deux gardes sont nommés (vérifié en les rejouant) : `TestLesBinairesDeAppsSontCouverts`
  (`go-api/cmd/anonymise-gamertags/binaires_couverts_test.go:169`, 47 fichiers signalés : exécutables, journaux et
  caches locaux) et `TestLesXuidsDesFixturesSontFictifs` (`registre_test.go:297`, 3 fichiers). Tous ces fichiers sont
  ignorés par git (vérifié par `git check-ignore` et `git ls-files`). Correctif : balayer `git ls-files`.
- `web/features/_shared/encounters/encountersFormat.guard.test.ts` : non rejoué sous charge.
- À faire. Effort S.

**E.6** — non rejoué (l'essai sous charge appartient à la piste). À faire : `-count=50` avec les suites en parallèle ;
`[!]` avec la sortie s'il ne se reproduit pas.

**E.7** — preuve en section 2 (non localisé). À faire comme recherche bornée.

**E.8** — déjà fait (vérifié) : `docs/COMMANDS.md:962-969` et `docs/FR/COMMANDS.md:1000-1007` lancent `chatter-build`
par `go run`. Aucune mention de l'antivirus dans les deux fichiers : une phrase dans chaque langue, si le user la veut.

**E.9** — preuve en section 2. À faire. Effort S.

**E.10** — voir l'analyse ci-dessous. À faire, à compléter. Effort S.

#### E.10 — le test réécrit prouve-t-il l'échec d'écriture ?

Pièces relues : le diff `.ai/annexes_backlog_1129/e10_test_coup_d_envoi_non_commite.diff`,
`go-api/internal/sync/kickoff/write.go` (`Prepare` lignes 87-95, `Persist` lignes 121-140),
`go-api/internal/persist/kickoff_persister.go` (`WriteMatch` lignes 67-103), les aides du test
(`backfill_integration_test.go:44-59`).

Ce que fait le test réécrit :
1. `semer` range trois matchs. `Prepare` reçoit deux films : `api` illisible, `film` absent.
2. Les deux plans changent quelque chose : la source rangée est vide et la résolution rend `api` (vérifié par la
   sortie du test : deux écritures tentées).
3. `Persist` reçoit un contexte déjà annulé. `WriteMatch` échoue dès `BeginTx` (« context canceled »).

Rejoué aujourd'hui dans le worktree qui porte la modification, sans rien y changer (vérifié) :
`go test -tags=integration -run TestPersist_EcritureRefusee_MatchEnEchec ./internal/sync/kickoff/` passe ; le journal
montre deux échecs (`api`, `film`), `written = 0`. Un contexte annulé rend donc bien des échecs, pas « rien du tout ».

Ce que le test prouve : `Persist` rend dans `failed` un match dont l'écriture rend une erreur, et ne le compte pas
écrit. Une mutation qui avalerait l'erreur le ferait rougir (déduit du code ; à vérifier par la piste, c'est le gate
de l'item).

Ce qu'il ne prouve pas :
- Ce n'est pas une écriture REFUSÉE : la transaction ne s'ouvre jamais. Une erreur à l'`UPDATE` ou au `Commit` n'est
  pas couverte.
- Tous les matchs échouent. « Les autres matchs ne sont pas retenus » (un échec parmi des réussites) n'est pas prouvé.
- La suite de la chaîne n'est pas touchée : `ErrPartial`, `rep.Failures`, `rep.FailedExample`, la révision non rangée.
  L'ancien nom du test promettait « révision retenue » ; le nouveau commentaire cite encore `ErrPartial` sans le
  tester. Et on ne peut pas passer ce contexte annulé à `Backfill` : il s'arrête avant sur `ctx.Err()`
  (`backfill.go:67-69`) et rend l'erreur du contexte, pas `ErrPartial`.
- L'assertion `len(failed) == 0` est lâche : elle accepte n'importe quelle liste non vide.

Pour le rendre probant, deux ajouts :
1. Garder ce test, resserré : attendre exactement `failed == ["api", "film"]`, `written == 0`, et relire la base pour
   montrer que rien n'a bougé (`etat`).
2. Ajouter un test de bout en bout par `ApplyRevision`, avec une écriture réellement refusée : fermer la base du test,
   la rouvrir en lecture seule (`?access_mode=read_only`) et la donner comme accès d'écriture. La lecture et la
   résolution passent, chaque `UPDATE` est refusé par DuckDB. Attendu : `errors.Is(err, ErrPartial)`,
   `rep.Failures == 2`, `rep.FailedExample` non vide, `applied == false`, puis, base rouverte en écriture, aucune
   révision rangée (`revisionRangee`) et les trois matchs inchangés. (Déduit : le refus de l'`UPDATE` par une base en
   lecture seule est le comportement documenté de DuckDB ; la piste le constate en écrivant le test.)
3. Si l'on veut « un échec parmi des réussites » : `Persist` construit son persisteur lui-même (`write.go:122`), sans
   couture. Soit une petite interface interne (`WriteMatch`) injectée dans une fonction privée, soit on s'en tient
   aux points 1 et 2. Recommandation : points 1 et 2, sans couture neuve.

Mutation à vérifier au gate : remplacer `failed = append(failed, plan.MatchID)` par rien, puis faire compter l'échec
comme écrit ; les deux tests doivent rougir.

### Piste G — LevelUp autour du décodeur

**G.1** — `go-api/cmd/replay-equiv/child.go:63-82` : une ligne par étape observée. Les étapes viennent de
l'observateur du constructeur (`:157`). Ajout possible côté LevelUp : une étape calculée sur le document final
(`scoreTimeline.players[]` et `players[].stats`), sans changer le décodeur (déduit, à confirmer en lisant
`digestsDuFilm`). À faire avant F6. Effort S.

**G.1b** — les trois mesures sont déclarées `config/replay_corpus.toml:436`, `:443`, `:450`, polarités dans
`go-api/internal/replaydiff/polarite_table.go:132` et `:151`. Le décodeur v1.6.1 publie ces compteurs en un seul
total (`replay/pad_pickup_dating.go:85-88` du module, vérifié) : pas de ventilation par famille. Deux voies : le
décodeur publie le compte par famille (changement de schéma, à verser à la piste F avant F6), ou le gate recalcule par
famille à partir des socles du document. À trancher par le pilote avec l'agent du décodeur. À faire. Effort S à M.

**G.2** — `go-api/go.mod:14` exige v1.6.1 ; la liste `go-api/internal/testutil/replay_servis_seuls.go` est encore
peuplée. À faire après le tag v1.7.0. Effort S.

**G.3** — le code est déjà parti (vérifié) : aucun `hits.go` sous `go-api/internal/sync/killcollector/`, aucune
occurrence de `ConfigureFilmAccuracy`, de mapper ni de persister des distances de touche dans tout `go-api`. Reste la
table `match_weapon_hit_distance` : 0 ligne sur la copie (vérifié), créée par
`go-api/internal/migration/steps_shared_weapon_hit_distance.go`, citée par `compaction_registry.go:100`, `order.go:359`,
et trois tests (`sync/append_only_state_guard_test.go`, `sync/no_art_patterns_test.go`,
`ops/seed_demo_shared_tables_schema_test.go`). Les deux replis ne sont plus cités dans LevelUp ; ils sont encore
déclarés par le décodeur v1.6.1 (`decfilm/replis_obsoletes.go:15` et `:21`, vérifié) : c'est l'item F7.2. À faire, très
réduit : une migration qui retire la table vide et sa vue, les entrées de registre et de gardes. Effort S.

**G.4** — `go-api/cmd/levelup/cmd_backfill_killsource.go:29-37` : la reprise se décide sur `decoder_rev` seul (vérifié
par lecture de l'en-tête). La comparaison sur 30 films copiés reste à faire par la piste (un film à la fois). Effort S.

**G.5** — attend la v1.7.0. Effort M.

---

## 2. Découvertes (D-13 : preuve d'abord)

### A.4 — notes quand le temps de jeu manque : le défaut existe dans le code, pas dans les données

- Code : voir A.4 plus haut (replis relus aujourd'hui).
- Requête (copie) : lignes de `match_participants` dont le temps de jeu est NULL ou 0.
- Résultat (vérifié) : 44 lignes sur 29 149 (39 à NULL, 5 à zéro), dans 26 matchs. Les 44 sont des bots (identifiant de
  bot). Les 39 à NULL n'ont aucune statistique ; 33 des 44 ont l'issue « parti ». Aucun joueur humain. Aucun match sans
  durée au registre (0 sur 2 050).
- Conséquence : les 600 s supposées ne servent à aucune note de joueur humain sur cette base. Le repli du LUSR (poids
  plein pour une ligne sans temps de jeu) s'applique à ces 44 lignes de bots.
- Limite : base du poste ; la production n'a pas été lue.

### A.5 — limite de la révision des notes : la limite est écrite, sa fréquence n'est pas mesurée

- Preuve : `docs/adr/0050-match-kickoff-single-resolution.md:150-151`. `Persist` (`write.go:121-140`) réécrit le temps
  de jeu et ne déclenche aucun rejeu de notes (vérifié).
- Cas courant (déduit) : un match entre par la synchronisation avec un coup d'envoi estimé (source `api`), ses notes
  sont calculées, puis son rejeu est publié et le coup d'envoi passe à `film` ; le temps de jeu de chaque joueur bouge
  alors de l'écart entre les deux coups d'envoi. Sur la copie : 1 457 matchs à la source `film`, 582 à `api`.
- Mesure à faire par la piste, sur copie : pour les matchs à source `film`, l'écart entre le coup d'envoi du film et
  l'estimation par les arrivées (`timeline.ComputeT0` rejoué sur les participants), en distribution (médiane, centile
  95, maximum) ; puis, sur 20 matchs aux plus grands écarts, la note de performance et le LUSR recalculés avec et sans
  le changement. C'est ce qui dit si l'effet se voit à l'écran.

### A.6 — durée de l'API différente de « fin moins début » : l'écart existe, il vient de la donnée servie

- Requête (copie) : `abs(epoch(end_time) - epoch(start_time) - duration_seconds) > 1` sur `match_registry`.
- Résultat (vérifié) : 442 matchs sur 2 050 (437 au relevé). Toujours dans le même sens : « fin moins début » est plus
  long, de 17 à 92 s, le plus souvent 18 à 33 s. Modes : Assassin 234, Super Fiesta 201, Grande bataille 4, autres 3.
  Par mois de match en 2026 : 0 sur 179 en janvier, 9 sur 173 en février, 69 sur 86 en avril, 74 sur 86 en mai, puis
  la grande majorité.
- Origine des colonnes (vérifié) : `go-api/internal/sync/transforms.go:105` range `Duration` de l'API ; `:108-112`
  range `EndTime` de l'API, ou « début plus durée » si `EndTime` est illisible.
- Qui a raison (vérifié, copie, matchs Assassin et Super Fiesta depuis février 2026) : le dernier temps fort tombe en
  médiane 1,3 s avant la durée, avec ou sans écart ; jamais après. La durée dit donc la fin du jeu. Sur les matchs à
  écart, l'heure de fin est environ 29 s après le dernier temps fort.
- Temps de jeu (vérifié) : sur les matchs à écart et à source `film`, « durée moins décalage du coup d'envoi moins plus
  grand temps de jeu » vaut 0,6 s en médiane. Le temps de jeu rangé suit la durée, pas l'heure de fin.
- Cause (déduit) : les matchs sans écart sont pour l'essentiel d'anciennes lignes (premier enregistrement le
  2026-02-14) où la fin a été calculée « début plus durée » ; les lignes écrites depuis mai 2026 portent le vrai
  `EndTime` de l'API, qui inclut l'après-match. Ce qui le vérifierait : le JSON brut d'un match à écart (un appel à
  l'API, ou un export OpenSpartan), pour lire `Duration`, `EndTime` et `StartTime` côte à côte ; et
  `git log -S"EndTime" -- apps/go-api/internal/sync/transforms.go`.
- Sous-produit, hors périmètre : sur les anciennes lignes, `start_time` brut est décalé d'une heure par rapport au
  coup d'envoi (dette de fuseau déjà connue ; la colonne canonique est `start_time_utc`).
- Ce qui reste à contrôler avant de clore : la liste des lecteurs de `end_time` ou `end_time_utc` qui s'en servent
  comme fin du JEU (recherche dans `go-api/internal/platform/duckdb/` et `sqlfrag`). S'il y en a un, il doit lire
  « début plus durée ». S'il n'y en a pas : clos `[!]`, « défaut non reproduit : aucune valeur fausse ».

### A.7 — colonnes mortes du registre : prouvé

- Aucun lecteur ni écrivain de production (vérifié par recherche sur tout `apps/`, `config/`, `scripts/`). Les seules
  mentions hors tests et migrations : la définition de table d'une base neuve (`go-api/internal/sync/schema.go:192`,
  `playable_duration_seconds`) et son double de test (`go-api/internal/sync/testutil/fixture.go:51`). Deux gardes
  tiennent déjà l'interdiction : `go-api/internal/archlint/kickoff_read_guard_test.go:33` et
  `kickoff_write_guard_test.go:45`.
- Une migration ancienne lit `t0_quality` pour amorcer la source (`go-api/internal/migration/steps_shared_registry_kickoff_source.go:83-92`,
  elle tolère déjà l'absence de la colonne) ; une autre lit `playable_duration_seconds`
  (`go-api/internal/migration/steps_shared.go:280`) : à relire, elle doit tolérer l'absence sur une base neuve.
- Les colonnes portent des valeurs (vérifié, copie) : `t0_quality` 2 043 sur 2 050 (`film_movement` 1 449, `ok` 583,
  `negative` 11), `film_match_start_ms` 814, `playable_duration_seconds` 2 045. Le retrait efface ces valeurs : c'est
  voulu, mais à dire dans les gestes.
- Contraintes de la table (vérifié, copie) : clé primaire `match_id`, 5 index (`idx_match_registry_season_id`,
  `idx_mr_start_time`, `idx_registry_map`, `idx_registry_playlist`, `idx_registry_time`), 49 colonnes. Une vue cite une
  des trois colonnes : `mv_player_matches`. Elle est à recréer dans la même migration.
- Recette : `append_only_rebuild.go` sert aux conversions en append-only ; la mécanique d'échange vit dans
  `go-api/internal/migration/table_swap.go` (transaction, garde « autant de lignes après qu'avant », reprise après
  arrêt). Le registre n'est PAS append-only : c'est `table_swap` qu'il faut, pas le helper de conversion. Que DuckDB
  refuse le `DROP COLUMN` ici reste déduit (documentation et commentaire du garde) ; la piste le constate sur copie.
- Aussi à mettre à jour : `schema.go:192`, `fixture.go:51`, les deux gardes (les noms des colonnes sortent des
  expressions et de l'exemption datée), `go-api/internal/archlint/match_registry_ddl_types_test.go`, le skill
  `db-schema`.
- Témoins avant : section 4.

### C.3 — scène du rejeu reconstruite à chaque rendu : plausible à la lecture, non mesuré

- Lu (vérifié) : `web/features/match-replay/ui/ReplayCanvas.tsx:492-540`. La scène est un `useMemo` à une soixantaine
  de dépendances, dont le retour entier de quinze hooks de calques. Plusieurs de ces hooks reçoivent à chaque rendu des
  objets et des fonctions neufs, par exemple `ink: { … }` et `identity: { colorOfXuid }` (`:404-470`), ou
  `offscreenLabelOf: (name, meters) => …` (`:431-432`). Si un hook mémoïse sur ces entrées, son retour change à chaque
  rendu, donc la scène, donc `draw` (`:546-554`), donc l'effet qui redessine (`:559-562`).
- Non vérifié : quel hook rend réellement un objet neuf. Chaque hook porte des `useMemo` (2 à 12 selon le fichier),
  mais leurs dépendances n'ont pas été relues une à une.
- Mesure à faire par la piste, exactement :
  1. Test de rendu (`@testing-library/react`) de `ReplayCanvas` sur un document réel aminci : forcer 10 rendus sans
     changer aucune prop ; compter les changements d'identité de `scene` (espion sur `paintReplayFrame`, qui reçoit la
     scène). Attendu après correctif : 0 changement. Relever le nombre avant.
  2. Pour chaque hook de `layers/use*.ts` rendu dans la scène, le même compte sur son retour (`renderHook`, 10 rendus,
     mêmes entrées par référence, puis mêmes entrées recréées) : cela nomme les hooks fautifs.
  3. En lecture (navigateur du pilote, instance isolée) : nombre d'appels de `paintReplayFrame` par image affichée sur
     10 s de lecture à 1×. Attendu : 1. Plus de 1 prouve le double dessin.
  4. Horloge : en pause, basculer de cadre, lire l'heure de la barre. Écrire un test qui échoue si l'effet de bord
     disparaît, puis le faire passer par une écriture explicite de l'horloge.

### C.6 — corps supprimés sans mort : 128 retrouvés, la moitié sont des morts que le film prouve

- Films nommés par le relevé (`.ai/V8.3/annexes_backlog_1118/mesures.md:68`), relus aujourd'hui au schéma 127 (vérifié) :
  - `084a804d`, image 25 243 : vie de 23 175 à 25 243, fin « corps supprimé », vie suivante à 25 548. À l'image
    25 244, un dégât mesuré sur ce joueur (bouclier 102,5, corps 90). Aucune élimination publiée qui le nomme.
  - `111cb657`, image 6 082 : vie de 4 116 à 6 082, vie suivante à 6 329. Une élimination nomme ce joueur comme
    victime à l'image 6 086, tir à la tête. C'est une mort réelle.
  - `06dfe6d9`, image 7 634 : vie de 2 169 à 7 634, vie suivante 6 952 images plus tard (3 min 50). Rien autour.
- Balayage des 1 457 rejeux du poste (vérifié), mêmes règles que le relevé (ni bot, ni dernières 10 s, ni suppression
  groupée à 15 images, joueur avec une vie ensuite) : 1 284 fins « corps supprimé », dont 36 de bots, 35 de fin de
  match, 225 groupées, 860 dernières vies, et **128 isolées** sur 61 films. Le compte du relevé tient après la
  régénération du parc.
- Classement des 128 :

  | Ce que le film dit à la fin de la vie | Cas | Dont compte à rebours de réapparition lu (de −2 à +6 images) |
  |---|---|---|
  | Une élimination nomme le joueur comme victime (0 à 4 images après, médiane 1) | 31 | 28 |
  | Un dégât au corps d'au moins 45, sans élimination | 3 | 2 |
  | Des dégâts seulement | 5 | 5 |
  | Rien | 89 | 30 |
  | **Total** | **128** | **65** |

- Lecture : 65 cas ont un compte à rebours, donc la règle du site les tient déjà pour des morts prouvées
  (`web/features/match-replay/model/lifeEndProof.ts`, signal S2). 3 autres ont une élimination. Restent **60 cas sans
  aucune preuve** (59 « rien », 1 dégât sans compte à rebours).
- Indice sur ces 60 (déduit) : le film `1c4c63c2` en porte plusieurs à des images voisines mais espacées de plus de
  15 images (22 951, 23 024, 23 131). Cela ressemble à une fin de manche dont les corps partent un par un, que la règle
  « groupée à 15 images » ne reconnaît pas. `06dfe6d9` ressemble à un départ suivi d'un retour.
- Où cela se joue : `web/features/match-replay/model/killFeedLogic.ts:359-378` et `:465` (toute fin de vie sans frag
  donne une ligne neutre, « prouvée » ou non), `lifeEndProof.ts`, `departureLogic.ts`. Les 28 + 3 fins « corps
  supprimé » suivies d'une élimination interrogent le décodeur : la fin de vie devrait y être une mort (à verser en
  F4.6, avec `084a804d` pour le dégât mortel sans élimination).
- Mesure à faire par la piste avant correctif : sur les 60 cas, (1) l'écart à la fin de manche la plus proche
  (`rounds` du document) et le nombre d'autres corps supprimés dans les 10 s ; (2) l'état de présence du joueur
  (`roster[].presence`) entre les deux vies ; (3) ouvrir `1c4c63c2` et `06dfe6d9` en lecture et noter ce que le fil
  affiche à ces instants. Pas de fenêtre de temps élargie sans cause établie (D-13).

### E.7 — libellé d'un garde-rail qui décrit l'ancien comportement : non localisé

- Aucune pièce ne nomme le garde (backlog, plan du 18 novembre, journal). La recherche par mots (« ancien
  comportement ») ne rend rien d'exploitable.
- Trois gardes candidats ont été relus sans trouver de message faux : `kickoff_read_guard_test.go`,
  `kickoff_write_guard_test.go`, `no_raw_real_start_offset_test.go` (messages aux lignes 104, 63 et 107, 75).
- Mesure à faire par la piste : relire message contre code les gardes modifiés entre le 18 et le 24 novembre. Liste
  (vérifié par `git log`), 24 côté Go sous `go-api/internal/archlint/` : `campaign_exclusion_guard`,
  `campaign_exclusion_guard_dispenses`, `childproc_single_spawn`, `deploy_root_copie_unique`,
  `deployment_single_resolver`, `film_facade_surface`, `film_layers_deps`, `film_slog_contexte`, `film_tri_total`,
  `history_key_single_source`, `kickoff_read_guard`, `kickoff_write_guard`, `medals_earned_lecture_brute`,
  `no_absolute_path_in_versioned_catalog`, `no_accidental_goos_suffix`, `no_bare_duckdb_rw_open`, `no_film_reread`,
  `no_french_label_literal`, `no_raw_real_start_offset`, `no_recomputed_film_context`,
  `no_shared_writer_on_request_path`, `replay_generation_token_source`, `repo_root_readers_allowlist`,
  `wire_jeton_par_profil` ; 15 côté web : `dismissableLayers`, `sceneBinding`, `replayPreferences`,
  `orientationWiring`, `playerFocusWiring`, `reliefNoPlayerMask`, `cardGabarit`, `fragMarksIcon`, `scoreSingleSource`,
  `timelineGeometry`, `lintNoHardcodedColors`, `functionSize`, `keys.title-slug`, `matchKickoff`, `useAutoTurned`.
  Un cas trouvé aujourd'hui hors de cette liste, à corriger au passage : la garde des processus enfants dit que
  « cmd/ et pkg/ sont des outils » (`childproc_single_spawn_test.go:26`), ce que D-11 rend faux.
- Sans trouvaille : `[!]` avec cette liste relue.

### E.9 — test de l'ouvrier réel : la valeur à 100 ms n'a pas été remesurée (prouvé par le calcul)

- Pièce : `go-api/internal/api/wire/build_queue_worker_valeurs_integration_test.go:178-193`. La table donne, pour le
  même film, un coup d'envoi de 35 170 ms au pas de 100 ms et de 34 819 ms au pas de 33 ms.
- Le commentaire (`:180-181`) dit que le coup d'envoi est lu 348 ms plus tôt depuis le décodeur v1.5.0. Or
  35 170 − 348 = 34 822, à 3 ms de la valeur au pas de 33 ms. La valeur à 100 ms est donc l'ancienne (vérifié par
  l'arithmétique ; déduit quant à la valeur juste, qui demande de rejouer le film à ce pas).
- Aucun test ne tourne à 100 ms : la table est lue au pas courant de cuisson (`:196-203`).
- Deux sorties : retirer l'entrée 100 (règle 7 : une valeur que rien ne lit ; la table dit déjà « un pas sans mesure
  fait échouer le test »), ou la remesurer (un film, une cuisson au pas de 100 ms par l'ouvrier). Recommandation :
  la retirer, avec le motif.

---

## 3. Item 0.3 — quatre propositions à trancher

### (a) Séries temporelles : quelle grandeur pour les éliminations liées à l'objectif (B.3)

Le constat. La fiche d'un match montre six compteurs selon le mode : porteurs de drapeau éliminés, rapporteurs de
drapeau éliminés, éliminations en attaque de zone, en défense de zone, porteurs du crâne éliminés, aides sur le VIP.
D'une période à l'autre, ces nombres dépendent d'abord du nombre de matchs joués dans chaque mode : un mois à dix
matchs de drapeau en compte forcément plus qu'un mois à deux.

- **Option 1 — le cumul par période.** Vous voyez, par semaine ou par mois, le total de chaque compteur. Simple, mais
  la courbe suit surtout le nombre de matchs du mode : elle monte quand vous jouez plus, pas quand vous jouez mieux.
- **Option 2 — la moyenne par match du mode.** Vous voyez, par période, « porteurs éliminés par match de drapeau »,
  « éliminations de zone par match de Bases », etc. Comparable d'une période à l'autre. Une période sans match du mode
  n'a pas de point (trait interrompu, pas un zéro).
- **Option 3 — une seule courbe, tous modes réunis.** Vous voyez « éliminations liées à l'objectif par match à
  objectif » : la somme des cinq compteurs d'élimination, divisée par le nombre de matchs à objectif de la période.
  Le détail par mode reste dans les tuiles de cumul, au-dessus. Les aides sur le VIP restent à part (ce sont des aides).

Recommandation : **option 3 pour la courbe, option 1 pour les tuiles.** Les tuiles de cumul existent déjà dans
l'onglet Usages et accueillent les six totaux sans rien inventer. Une seule courbe se lit d'un coup et garde assez de
matchs par point pour ne pas sauter ; cinq courbes par mode auraient des points à un ou deux matchs. Si vous voulez
le détail par mode en courbe, l'option 2 s'ajoute ensuite sans rien défaire.

### (b) Limite d'historique : où et comment le joueur la choisit (D-5, B.4)

Aujourd'hui. La synchronisation remonte tout l'historique, par tranches, jusqu'au premier match. Les réglages
montrent, par titre, l'état de l'historique (en cours ou complet), le nombre de matchs et la date du plus ancien.

- **Option 1 — dans les réglages, fiche de synchronisation, par titre.** Sous l'état de l'historique de chaque
  titre, un choix à trois positions : « Tout l'historique », « Depuis le… » (une date), « Les … derniers matchs »
  (un nombre). Le même choix est proposé à l'onboarding, à l'étape de la première synchronisation, réglé sur « Tout ».
- **Option 2 — à l'onboarding seulement.** Le choix se fait une fois, à la création du profil. Plus simple, mais on ne
  peut plus changer d'avis sans passer par l'administration.
- **Option 3 — un réglage unique pour toute l'instance.** L'administrateur fixe la limite pour tous les joueurs. Ne
  répond pas à « au choix du joueur ».

Recommandation : **option 1.** Elle part de l'écran qui existe et laisse changer d'avis. Règles proposées, à valider
avec elle :
- Sans choix : tout l'historique, comme aujourd'hui.
- Limite atteinte : l'état affiche « Historique complet jusqu'au [date] » ou « Historique complet : [N] derniers
  matchs », et le rattrapage s'arrête.
- Limite resserrée plus tard : rien n'est supprimé ; les matchs déjà enregistrés restent.
- Limite élargie plus tard : le rattrapage reprend de lui-même à la synchronisation suivante.
- La limite en nombre compte les matchs enregistrés pour ce joueur dans ce titre, du plus récent au plus ancien.

### (c) Notes quand le temps de jeu d'un joueur manque (A.4)

Le constat. Quand le temps de jeu d'un joueur manque, la note de performance suppose 600 secondes, et le LUSR compte
ce joueur comme présent tout le match. Sur la base du poste, cela concerne 44 lignes sur 29 149, dans 26 matchs, et ce
sont toutes des bots, presque tous partis sans aucune statistique. Aucun joueur humain n'est touché. La production
n'a pas été lue.

- **Option 1 — ne rien changer.** Les notes restent telles quelles. L'entrée est close avec cette mesure.
- **Option 2 — remplacer les 600 secondes par la durée du match.** Plus juste sur le principe. Ne change aucune note
  de joueur humain aujourd'hui. Ne demande pas de rejouer les notes si l'on vérifie qu'aucune ne bouge.
- **Option 3 — ne pas compter une ligne sans temps de jeu ni statistique.** Le bot parti sans avoir joué sort du
  calcul du LUSR de son équipe. C'est un changement de formule : toutes les notes sont rejouées une fois au démarrage,
  pour un effet attendu infime.

Recommandation : **option 1**, avec la même requête rejouée sur la production dans les gestes de la 8.3.0. Si elle y
trouve des joueurs humains, on reprend avec l'option 2. L'option 3 coûte un rejeu complet des notes pour 44 lignes de
bots.

### (d) Limite de la révision des notes (A.5, ADR 0050 et 0047)

Le constat. Quand le rejeu d'un match est publié, son coup d'envoi peut bouger de quelques secondes, donc le temps de
jeu de chaque joueur aussi. Les notes déjà calculées (performance, LUSR) ne sont pas refaites : elles se rattrapent au
prochain recalcul du joueur ou à la prochaine révision des formules. L'effet sur les notes n'a pas été mesuré.

- **Option 1 — garder la limite.** Rien ne change. Des notes peuvent rester très légèrement décalées jusqu'au
  prochain recalcul.
- **Option 2 — rejouer les notes du joueur à chaque publication qui change un temps de jeu.** Les notes sont toujours
  à jour. Mais une régénération du parc (1 457 rejeux) déclencherait autant de rejeux de notes.
- **Option 3 — rejeu différé et groupé.** La publication marque le joueur « à rejouer » ; ses notes sont refaites une
  fois, à la fin de la synchronisation suivante ou au démarrage. Un seuil évite de rejouer pour un écart sans effet.

Recommandation : **mesurer d'abord, puis option 3 si la mesure montre un effet visible, option 1 sinon.** La mesure
est écrite en section 2 (A.5) : distribution des écarts de coup d'envoi, puis notes recalculées sur 20 matchs. Si
aucune note affichée ne change, la limite reste, avec la mesure dans l'ADR. L'option 2 est à écarter : la 8.3.0
régénère tout le parc.

---

## 4. Item 0.4 — témoins avant, pistes A et B

Tous pris sur la copie de la base partagée de Halo Infinite (état du 2026-11-25). À rejouer à l'identique après.

### Comptes SQL

| Témoin | Requête (résumé) | Valeur |
|---|---|---|
| Registre | lignes, clés distinctes | 2 050, 2 050 |
| Registre, empreinte des clés | `bit_xor(hash(match_id))` | 12797239005095045419 |
| Registre, somme des durées | `sum(duration_seconds)` | 1 172 870 |
| Registre, coups d'envoi | rangés ; source `film`, `api`, inconnue | 2 039 ; 1 457, 582, 11 |
| Registre, colonnes à retirer | non NULL : `t0_quality`, `film_match_start_ms`, `playable_duration_seconds` | 2 043, 814, 2 045 |
| Registre, structure | colonnes ; index ; vues de la base | 49 ; 5 ; 31 |
| Participants | lignes ; somme des temps de jeu ; sans temps de jeu | 29 149 ; 15 218 175 ; 39 |
| Participants, empreinte | `bit_xor(hash(match_id \|\| xuid \|\| coalesce(time_played_seconds,-1)))` | 6576282741468220099 |
| Temps forts par type | `death`, `kill`, `medal`, `mode` | 146 706 ; 146 399 ; 63 635 ; 21 712 |
| Temps forts « mode » | code 10 (matchs) ; sans code (matchs) | 20 666 (485) ; 1 046 (43) |
| Bases, captures | matchs de Bases ; avec captures ; captures distinctes par match (moyenne) | 87 ; 77 ; 64,3 |
| Bases, plafond de la citation | somme des « captures du joueur ÷ 3 » ; même somme sur le match entier | 1 435 ; 1 623 |
| Durée contre fin moins début | matchs à plus d'une seconde d'écart | 442 |
| Durée trop courte | matchs dont le dernier temps fort dépasse la durée de 60 s ; joueurs ; humains ; somme des temps de jeu | 18 ; 382 ; 358 ; 145 258 |
| Objectifs | lignes brutes ; vue `_latest` ; matchs | 6 582 ; 6 582 ; 453 |
| Révision du coup d'envoi | `sync_meta.kickoff_revision` | `kickoff-2026-11-24b` |
| Ancienne précision | lignes de `match_weapon_hit_distance`, de `weapon_accuracy` | 0, 0 |

Notes :
- Après A.7 : mêmes lignes, mêmes clés, même empreinte des clés, mêmes sommes ; 46 colonnes ; 5 index ; 31 vues.
- Après A.2 : la somme des durées et la somme des temps de jeu MONTENT, sur les seuls matchs de la liste ; l'empreinte
  des participants change ; tout le reste est identique. Prendre l'empreinte restreinte aux matchs hors liste.
- Après A.1 : rien ne bouge dans la base partagée. Le témoin de la citation se prend dans les bases par joueur (non
  copiées ici) : valeur de la citation « Annexion forcée » par joueur suivi, avant et après le recalcul sur copie.
- Non pris ici, à prendre par la piste avant de coder : les citations des bases par joueur ; la sortie de la page d'un
  match de Bases (par exemple `aaaf6c76`) et des séries temporelles d'un joueur, par les tests de service ci-dessous
  ou par un serveur sur copie, chemins des réglages neutralisés d'abord.

### Tests qui couvrent les pages touchées

Piste A (Go) :
- Citations : `go-api/internal/games/halo_infinite/citations_custom_test.go`, `citations_custom_modes_test.go`,
  `citations_custom_helpers_test.go` ; `go-api/internal/sync/citations_*_test.go` (11 fichiers, dont
  `citations_recreate_test.go` et `citations_relance_integration_test.go`) ; `go-api/internal/service/citations_service_test.go`.
- Coup d'envoi et temps de jeu : `go-api/internal/sync/kickoff/*_test.go`, `go-api/internal/persist/kickoff_persister_test.go`,
  `go-api/internal/service/match_view_t0_golden_test.go`, `match_view_lead_share_test.go`,
  `timeseries_service_lead_share_test.go`.
- Temps forts « mode » : `go-api/internal/sync/events_replay_test.go`, `engagement_*_test.go`,
  `go-api/internal/service/match_view_chronologie_test.go`.
- Notes : `go-api/internal/sync/performance_test.go`, `performance_unit_test.go`, `performance_objective_blend_test.go`,
  `performance_integration_test.go`, `performance_objective_integration_test.go` ; `go-api/internal/sync/skill/*_test.go`
  (dont `skill_v2_parity_test.go`, `skill_v2_quit_credit_pass_test.go`) ; `go-api/internal/service/scoringrevision/service_test.go`.
- Registre : `go-api/internal/migration/steps_shared_registry_kickoff_source_test.go`,
  `steps_shared_registry_integrity_columns_test.go`, `go-api/internal/archlint/kickoff_read_guard_test.go`,
  `kickoff_write_guard_test.go`, `match_registry_ddl_types_test.go`.

Piste B :
- Page du match : `go-api/internal/service/match_view_service_test.go`, `match_view_extra_test.go`,
  `match_view_converters_bomb_test.go` ; web : `features/match-view/MatchObjectivesSection.test.tsx`,
  `objectivesKills.test.ts`, `objectivesChart.test.ts`, `MatchScoreboard.test.ts(x)`,
  `components/charts/valueGridModel.test.ts`, `ValueGrid.test.tsx`.
- Séries temporelles : `go-api/internal/service/timeseries_service_test.go`, `timeseries_service_aggregations_test.go`,
  `session_page_objective_test.go` ; web : `features/timeseries/TimeseriesObjectiveCard.test.tsx`.
- Historique : `go-api/internal/service/history_sync_service_test.go`, `go-api/internal/sync/historystate/*_test.go`
  (6 fichiers) ; web : `features/settings/SyncNowCard.test.tsx`, `syncNowLogic.test.ts`,
  `features/setup/SetupPage.test.tsx`. `HistoryState.tsx` n'a pas de test à lui.
- Contrat : `web/lib/api/contract-surface.guard.test.ts`, `generated-types-fresh.guard.test.ts`,
  `go-api/internal/service/replayview/parity_test.go`.

---

## 5. Ce qui contredit une hypothèse du plan

1. **B.1, `raw_json.medal_name`** : il a un lecteur de production depuis le plan du 24 novembre (la clé du rejeu des
   événements). Ne pas arrêter de l'écrire.
2. **B.1, `LookupMedalMetaByName` et `mapMatchSummaries`** : tous deux ont un appelant de production. Pas de
   suppression.
3. **G.3** : `hits.go`, le mapper, le persister et `ConfigureFilmAccuracy` n'existent déjà plus. Il ne reste que la
   table vide et ses mentions.
4. **D.6** : le commentaire de `capture.go` est déjà corrigé. Reste le `DELETE`, dont le commentaire voisin est faux
   (la table a des index).
5. **A.2** : 18 matchs retrouvés par le critère rejoué, pas 35. La liste est à refaire avant d'écrire la commande.
6. **A.3 (D-8)** : rien à coder côté lecteurs. La recommandation D-8 tient telle quelle.
7. **A.4** : les replis ne touchent que 44 lignes de bots sur le poste, aucun joueur humain.
8. **A.6** : l'écart vient de l'API elle-même (heure de fin après l'après-match) ; aucune valeur fausse trouvée.
9. **A.8** : la lecture coûte environ 20 ms pour le joueur le plus chargé. Pas de correctif.
10. **C.6** : 128 cas confirmés, mais 68 sont des morts que le film prouve déjà. Le défaut vrai porte sur environ 60 cas.
11. **C.4** : le bouton épinglé grisé sur un rejeu sans réplique est un comportement testé, pas un oubli.
12. **E.8** : la documentation lance déjà `chatter-build` par `go run`.
13. **E.10** : le test réécrit passe et prouve que `Persist` rend l'échec, mais pas la révision retenue ni une vraie
    écriture refusée.
14. **G.1b** : le décodeur ne publie pas ces compteurs par famille. L'item dépend d'un choix à faire avec la piste F.

Relevés en passant, hors périmètre (section 9 du plan, à noter par le pilote) :
- `Q15MatchEvents` (`go-api/internal/platform/duckdb/queries_match.go:169`) n'a aucun appelant.
- `go-api/internal/service/replay_weapon_labels_completion_test.go:113-114` porte un chemin du poste en dur.
- `scripts/check_test_baseline.sh:80-87` porte encore des pseudos de joueurs dans un commentaire.
- `go-api/internal/ops/medal_feed_backfill.go:5-7` dit « plus aucun lecteur » du nom de médaille : faux (point 1).
- Pendant cette instruction, `.ai/PLAN_BACKLOG_2026-11-29.md` est apparu modifié dans l'arbre de travail. Ce n'est pas
  cet agent : il n'a rien écrit dans le dépôt.
