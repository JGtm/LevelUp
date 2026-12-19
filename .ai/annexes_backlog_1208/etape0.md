# Étape 0 du plan du backlog du 8 décembre : instruction sur pièces

Écrit le 2026-12-08 par l'agent de l'étape 0 (lecture seule). Tête lue : branche `bl08/e0`, partie de
`feat/backlog-2026-12-08`, elle-même partie de `release/v8.3.0`. Décodeur exigé : v1.9.1. Parc des rejeux 2D : 1 463 documents,
une seule empreinte de couches, schéma 130.

Convention : « vérifié » = relu dans le fichier ou commande rejouée ce jour ; « déduit » = raisonné sans preuve directe, avec ce
qui permettrait de le vérifier. Les numéros `n°` sont ceux du plan. Les films sont nommés par les huit premiers caractères de
leur identifiant ; aucun joueur n'est nommé.

Rien n'a été modifié dans le code, rien n'a été commité. Les témoins sont sous `temoins/<item>/`.

## Synthèse : corrections à apporter au plan

| Item du plan | Correction | Preuve |
|---|---|---|
| W.3 (n° 30) | Le tableau de l'Explorateur est déjà un TanStack Table complet ; `useColumnSort` ne sait pas le servir. Migration du tri à passer en `[!]`, garder les deux commentaires. | § 0.1, n° 30 |
| D.3 (n° 35) | LevelUp porte déjà `eol=lf` depuis mars ; `gofmt -l` est vide dans LevelUp et dans le décodeur. Reste trois briques sans `.gitattributes`. | § 0.1, n° 35 |
| A.6 (n° 32) | Le helper canonique existe déjà (`(*AppConfig).TrackedProfileGate()`) ; il reste à y passer quatre copies et à poser le garde-rail. | § 0.1, n° 32 |
| A.1 (n° 21) | Le recalcul LUSR de l'après-import OpenSpartan tient déjà le verrou. Restent quatre étapes de l'après-import et le crochet de Halo 5, qui fait du réseau entre ses écritures. | § 0.1, n° 21 |
| A.3 (n° 23) | Plus de deux sites détachés portent un contexte de requête : liste de candidats à trier. | § 0.1, n° 23 |
| D.4 (n° 29) | Bien plus de trois commentaires périmés (au moins huit hors tests) ; l'un des trois cités est juste. | § 0.1, n° 29 |
| W.1 (n° 7) | La cause de l'état vide n'est pas servie : il faut un champ de contrat (`make generate-types`). Effort au-dessus de « moyen » pour le lot. | § 0.1, n° 7 |
| T.2 (n° 12) | D-20 demande une migration (fenêtre rangée avec le rejet, vue) et une règle pour les rejets déjà rangés sans fenêtre. | § 0.1, n° 12 |
| R.1, R.2 (n° 15) | Le paquet web de la scène est une archive publiée par le fork : R.2 doit la rebâtir et monter `package.json`. Le plafond de 512 Mio du cache peut annuler le gain : à mesurer avant de coder. | § 0.8 |
| D.5 (n° 34) | 381 s au repos : relever le délai suffit, pas de découpe. La CI lance aussi archlint sans `-timeout` dans une voie. | § 0.7 |
| D.6 (n° 33) | 59 constats, zéro dans `service/replay3d` (à retirer de l'item). 39 mécaniques, 16 demandent de découper des fonctions : effort au-dessus de « moyen » si tout est corrigé. Pas de fichier de baseline : une exclusion datée va dans `.golangci.yml`. | § 0.2, D.6 |
| D.8 (n° 37) | La version montée est v1.9.1, et les trois mentions « v1.6.1 » datent une lecture, pas la version courante : à reformuler plutôt qu'à remplacer. | § 0.1, n° 37 |
| D-9, n° 40 | Non retirable par la règle « 6 lancers ou moins » : 1 848 gestes sans joueur sur 357 films. | § 0.3 |
| D-9, n° 43 | Pas deux cas isolés : 10 films au moins gardent un écart inexpliqué. | § 0.4 |
| D-9, n° 42 | Trois lecteurs de production lisent la victime ; le chantier précision ne la résout pas. | § 0.5 |
| D-19, M.1 (n° 8) | 7 matchs du parc changeraient de MVP ou de LVP : la clause de fermeture ne joue pas, M.1 se fait. | § 0.6 |

## 0.1 Revue des entrées du périmètre

Statut de chaque entrée : **tient** (constat confirmé), **tient, mal décrit** (constat vrai, description ou remède à corriger),
**déjà traité** (à passer en `[~]`).

### N° 2, accueil en thème clair : tient (vérifié)

`apps/web/src/features/home/HomeSpartanIdentityBanner.tsx` : fond `bg-muted/60` (l. 96), image `ImageDeFondCadree` sans
`onError` (l. 117), nom et tag en `text-on-scrim` (l. 201 et 209). Sans adresse de bannière, le fond synthétisé clair
(l. 143 environ, `from-primary/25 via-muted/45 to-background`) pose le même défaut de lisibilité : W.1 doit couvrir les deux
cas (image qui échoue, image absente).

### N° 3, antagonistes du panneau de détail : tient (vérifié)

`apps/web/src/features/match-view/PlayerDetailPanel.tsx` : `computeAntagonists` (l. 277-283), appelé l. 381, sur
`combat_tab.killer_victim` (`MatchViewPage.tsx:251`). Modèle à suivre : `MatchNemesisCards.logic.ts` et
`features/match-replay/matchPageAntagonists.ts`.

### N° 6, bandeau « Données en cours de mise à jour » : tient (vérifié)

`apps/web/src/lib/api/dbBusy.ts:23` (`isDbBusyError` : 503 et codes), `lib/api/useDbBusy.ts`, `components/ui/data-updating.tsx`,
quatre pages (`HomePage`, `MatchViewPage`, `SquadLayout`, `TimeseriesPage`). Point d'attention pour W.2 : le texte « Nouvel essai
automatique » n'est vrai que pour la base occupée ; les autres erreurs passagères de D-11 n'ont pas de relance automatique
aujourd'hui. Il faut soit la relance, soit un autre texte.

### N° 7, état vide des rôles MVP et LVP : tient, effort sous-estimé (vérifié)

`features/session-detail/SessionRolesDonut.tsx:57` : une seule clé `session.roles.empty`. La porte web est la capacité `replay`
(`_chartSections.tsx:120` et `305`), la porte serveur est `film.role_timeline` (`api/wire/registry_pages_sessions.go:43`) : le
garde demandé a bien un objet. `role_time` (`domain/session_compare.go:59`) ne dit pas pourquoi il est vide : distinguer « film
absent » de « film illisible » demande un champ serveur neuf, donc contrat et `make generate-types`.

### N° 8, éliminations parfaites du badge : voir § 0.6

### N° 9, deux tailles de lobby : tient (vérifié)

Sessions : `service/session_page_service.go:422-485` et `platform/duckdb/player_matches_repo.go:348`
(`LobbySizesAtCompletion`, joueurs présents à la fin). Explorateur : `platform/duckdb/final_scoreboard_repo.go:140`
(`len(fs.Rows)`) et `service/match_history_service_placement.go:67`. La règle D-12 se pose côté serveur, dans Sessions.

### N° 11, rejets vers le calibrage : tient (vérifié)

Rejets dans `highlight_moment_votes_history` (base sociale) ; vérité terrain dans
`internal/service/highlights/testdata/verite_terrain.json`, lue par les tests `truth_*_test.go`. Rien ne relie les deux.

### N° 12, moment écarté qui revient : tient, migration nécessaire (vérifié)

Identité du moment : `analysis/highlights/moment_acts.go:18` (`MomentID`). Rejet : `domain/moment_vote.go`, migration
`migration/steps_shared_social_moment_votes.go` (aucune colonne de fenêtre), `platform/duckdb/media_repo_moment_vote.go:43` et
`68`, filtre `service/highlights/scope.go:99-120`. D-20 demande donc des colonnes de fenêtre, la vue `_latest` à jour, et une
règle écrite pour les rejets déjà rangés, qui n'ont pas de fenêtre (repli sur l'identifiant).

### N° 13, table des médailles : tient (vérifié)

`service/highlights/medal_kinds.go:11-12` cite `TestEmpreinteDeLaTableDesMedailles`, absent du dépôt (recherche sur tout
`apps/go-api`). Modèle : `analysis/highlights/params_test.go:17-38` (`TestRevisionTientLesParametres`) ; `Revision = 4`
(`params.go:10`).

### N° 14, clips quand la fenêtre est fermée : pas de code (D-10)

### N° 15, clé du cache de la carte 3D : voir § 0.8

### N° 18, 19, 20, suivi de présence : tiennent (vérifié)

- N° 18 : `cmd/server/boot_watcher.go:201-222` (`resolveTracker`). L'erreur de lecture du magasin est seulement journalisée,
  puis `trackerStillConsents(tokens, nil)` rend faux et l'état est effacé (l. 216-220) avec le message du retrait d'accord.
- N° 19 : `platform/auth/refresh_loop.go:119-175` (`check`, `trackerRefreshToken`), lancé par `boot_watcher.go:420` ; l'accord
  n'y est pas relu. ADR 0038, amendement l. 54.
- N° 20 : `boot_watcher.go:119-123` (« tokens XSTS expirés ») et branche `default` l. 239 ;
  `platform/auth/watcher_refresh.go:66` (`EnsureWatcherAccessToken`) ne relit pas `PoolSharing`.

### N° 21, passes sans verrou : tient, en partie déjà traité (vérifié)

- Halo 5 : `games/halo_5/livesync/wire.go:95-134`, crochet `PostScore` : `BackfillEnrichmentFromShared`,
  `RunLUSRV2ShadowOwnerOnly`, `PersistPerMatchRatings`, sans tenue. Le crochet fait aussi des appels réseau : la tenue ne doit
  pas les englober (rafales courtes autour des seules écritures).
- Après-import OpenSpartan, `importstore/openspartan_post_import.go` : `PrimeEnrichment` (l. 62), `ProjectCSR` (l. 75),
  `ComputePerfScores` (l. 107), `BackfillCitations` (l. 119) sans tenue. `RecomputeLUSR` (l. 91) prend déjà
  `playerhold.Acquire` : **déjà traité** pour cette étape.

### N° 23, budget d'attente hérité : tient, périmètre plus large (vérifié)

`platform/duckdb/sharedprovider/read_budget.go:58` : `WithSwapWaitBudget` rend le contexte tel quel quand un budget existe ; le
commentaire l. 51-53 est faux pour un travail détaché. Sites nommés : `api/handlers/media_missing.go:305`,
`platform/coalesce/runs.go:97` ; commentaire à corriger : `sync/v2/shared_borrower.go:81`.

Autres travaux détachés qui gardent un contexte de requête (candidats, non instruits un à un) :
`service/career_live_persist.go:25`, `api/server_apiv1_auth.go:76`, `service/replay3d/folder.go:213` et `service.go:285`,
`platform/duckdb/title_bases.go:49`, `sync/engine.go:418`, `sync/snapshot/snapshot_shared_reader.go:137`,
`assets/played_map_versions.go:91`, `api/wire/post_sync_progression_queries.go:50`, `123`, `185`. Proposition : A.3 pose le
budget neuf dans un helper d'entrée de travail détaché et l'applique aux sites qui lisent la base partagée ; les autres sont
notés en découverte.

### N° 25, vérification rapide quand le jeu tourne : tient (vérifié)

`sync/gamelive/gamelive.go:227` et `watcher/match_poller.go:107` lisent chacun l'historique.
`cmd/server/boot_gamelive.go:86-110` (`hostPlayerTargets`) prend le premier compte par identifiant.

### N° 26, marque de rejeu des notes : tient (vérifié)

`sync/scoringreplay/scoringreplay.go:54-57` : `Building` lit `filmbacklog.Lire(titleSlug).Rejeux`, l'arriéré du titre entier ;
`filmbacklog` n'a pas de compte par joueur (à créer). La marque n'est posée que pour les matchs insérés dans le cycle du joueur
(`sync/engine_postsync_scoring.go:199`, `sync/lusr_full_recompute.go:390-420`, `persist/scoring_replay_mark.go:56`).

### N° 28, `ActiveSyncJobID` : tient (vérifié)

`domain/session.go:29` et `87`, test `domain/session_meaningful_test.go:25` ; aucun écrivain Go (recherche sur
`apps/go-api`). Ne pas confondre avec `activeSyncJobId` du web (`stores/appShellStore.ts`), autre état, vivant.

### N° 29, restes de la découpe du serveur : tient, sous-compté (vérifié)

- `scheduler/data_health_check.go:188-290` : `runCycle` fait 103 lignes.
- Commentaires : `port/tactical.go:4` dit que `services.go` fait 84 lignes (faux) et `repository_data.go` 652 (vrai).
  `server_apiv1.go` existe encore (239 lignes, assembleur). Mentions périmées hors tests relevées : `handlers/catalog.go:10` et
  `172`, `handlers/internal_shutdown.go:5`, `handlers/admin_auto_sync.go:61`, `handlers/openspartan_import.go:116`,
  `handlers/prestige.go:6`, `wire/post_sync_deltas_bespoke.go:25` et `35`, `config/config_settings.go:53` : au moins huit, plus
  34 mentions dans des tests. Proposition : D.4 corrige les mentions hors tests, par recherche de `server_apiv1.go` et
  `services.go`, et ne touche pas aux tests.

### N° 30, tableau de l'Explorateur : tient, mal décrit (vérifié)

`features/explorer/ExplorerMatchesTable.hooks.ts:151-208` : le tableau utilise déjà `useReactTable` avec tri client et tri
serveur (`manualSorting`), pagination, visibilité des colonnes, `sortingFn` par colonne, `enableSortingRemoval: false`.
`lib/table/useColumnSort.ts` est un hook pour tableau HTML simple, sans mode serveur ni pagination : y passer ferait perdre des
fonctions. Le garde `noLocalSortToggle.guard.test.ts` n'interdit que l'identifiant `toggleSort`, que ce tableau n'a pas ; huit
autres tableaux utilisent `useReactTable` directement.

Proposition : migration du tri en `[!]` (motif : le tableau satisfait déjà la règle 13) ; W.3 ne garde que les deux
commentaires : `apps/web/eslint.config.js:96-98` (exemption retirée, aucun `eslint-disable max-lines` dans les fichiers) et
l'en-tête de `ExplorerMatchesTable.tsx:1-36` (colonnes et fonctions périmées). Les témoins de W.3 restent utiles si le user
veut quand même la migration.

### N° 31, en-têtes `Package scheduler` : tient (vérifié)

42 fichiers de `internal/scheduler` portent `// Package scheduler`, dont 28 hors tests.

### N° 32, porte « profil suivi » : tient, helper déjà là (vérifié)

Quatre copies : `cmd/server/boot_watcher.go:403-411`, `internal/api/server_apiv1_auth.go:47-55`,
`cmd/levelup/cmd_backfill_kickoff.go` (l. 126 environ), `internal/sync/replayartifacts/artifacts.go` (l. 151 environ). Le helper
canonique existe : `config/config_tracked_profile_gate.go:13`, `(*AppConfig).TrackedProfileGate()`, déjà utilisé par
`cmd/server/boot_gamelive.go:47`. A.6 = passer les quatre copies par lui et poser le garde-rail ; le plan cite
`domain.ProfileGate`, qui est le type rendu, pas le helper.

### N° 33, constats de lint anciens : voir § 0.2, D.6

### N° 34, durée d'archlint : voir § 0.7

### N° 35, fins de ligne : déjà traité dans LevelUp (vérifié)

- LevelUp : `.gitattributes` porte `* text=auto eol=lf` depuis le 2026-03-04. Dans un worktree neuf, `git ls-files --eol` ne
  rend aucun fichier texte en CRLF et `gofmt -l apps/go-api` est vide. Dans le dossier principal du poste, `gofmt -l` est vide
  aussi ; quatre fichiers non Go, sous `.ai/` (trois `.html`, un `.txt`), sont en CRLF ou mixtes dans le dossier de travail,
  index en LF.
- Briques : le décodeur a déjà son `.gitattributes` (`gofmt -l` vide). Les trois autres n'en ont pas et sont en CRLF dans le
  dossier de travail du poste : `gofmt -l` y signale 186 fichiers (images de carte), 84 (lecteurs de fichiers), 90 (API Halo).

Proposition : D.3 en `[~]` pour LevelUp (rien à changer) ; le défaut ne vit plus que dans trois briques. B.1 pose le fichier
dans la brique des images de carte ; les deux autres « au prochain passage » (D-16) ; F.5 n'a rien à poser dans le décodeur.

### N° 36, CLI duckdb : installée (journal du plan) ; reste la consigne de `CLAUDE.md`

La CLI 1.5.6 a servi à cette étape. Non revérifié au-delà.

### N° 37, `docs/ACKNOWLEDGMENTS.md` : tient, remède à préciser (vérifié)

`docs/ACKNOWLEDGMENTS.md:26`, `34`, `37` (et le jumeau de `docs/FR/`) : trois « v1.6.1 ». Elles se lisent comme la version où
une lecture a été écrite. La version exigée aujourd'hui est v1.9.1 (le backlog dit v1.8.0). Proposition : D.8 reformule (« depuis
la v1.6.1 ») là où la mention date une lecture, et ne cite la version courante qu'à un seul endroit.

### N° 41, option de variante sans nom : tient (vérifié)

`0x8d9d0ac5` figure toujours sans nom dans les documents du parc (`rules.options`) ; dans le chantier du décodeur en cours, le
hachage n'apparaît que dans `FORMAT.md`.

### N° 44, restes de la v1.8.0 : tient pour le point (1) (vérifié) ; (2) à (5) non rejoués

`apps/go-api/internal/archlint/no_seuil_en_images_go_test.go:40-52` porte les deux entrées tolérées (fenêtres de 5 et de
1 image). Les points (2) à (5) se mesurent dans le dépôt du décodeur, en piste F.

### N° 51, README de la brique des images de carte : tient (vérifié)

Dépôt `halo-infinite-map-images`, `README.md` : l. 242 cite `.relief.json` (le fichier est `.relief.json.gz`), l. 370 renvoie à
`libs/himap/` de LevelUp, l. 375 à l'ADR par un chemin relatif de l'ancien dossier.

## 0.2 Témoins avant

| Item | Fichiers | Commande | Résultat |
|---|---|---|---|
| D.4 (n° 29) | `temoins/D.4/scheduler_verdicts.txt`, `scheduler_health_verdicts.txt` | `go test -count=1 -v ./internal/scheduler/` ; la même avec `-run 'Health\|DataHealth'` | 215 PASS, 0 FAIL, 0 SKIP |
| W.3 (n° 30) | `temoins/W.3/vitest_verdicts.txt`, `colonnes_et_tri.txt` | `npx vitest run src/features/explorer/ExplorerMatchesTable src/features/explorer/explorerMatchesClientSort --maxWorkers=2 --reporter=verbose` | 11 fichiers, 124 tests passés |
| A.6 (n° 32) | `temoins/A.6/*_verdicts.txt` (cinq paquets) | `go test -count=1 -timeout 30m -v ./<paquet>/` | `internal/config` 360 PASS, 2 SKIP ; `cmd/server` 256 ; `internal/api` 160 ; `cmd/levelup` 274, 3 SKIP ; `internal/sync/replayartifacts` 209 ; 0 FAIL |
| D.6 (n° 33) | `temoins/D.6/` | voir ci-dessous | voir ci-dessous |

Les témoins ne gardent que les lignes de verdict, triées : la sortie complète porte des chemins du poste. Les tests web ont été
lancés depuis le dossier principal (le worktree n'a pas de `node_modules`), à la même révision de `apps/web` (diff vide,
vérifié). Tri par défaut du tableau : `start_time` décroissant ; liste des colonnes et règles dans `colonnes_et_tri.txt`.

### D.6, constats de lint hors ratchet

**Mesure (vérifié).** `golangci-lint` v2.12.2, depuis `apps/go-api`, sans `--new-from-merge-base` :
`golangci-lint run --allow-parallel-runners --timeout 30m ./internal/config/... ./internal/api/handlers/... ./cmd/levelup/... ./internal/service/replay3d/...`
(`--allow-parallel-runners` parce qu'un autre lint tournait sur le poste). Témoin : `temoins/D.6/lint_constats.txt` (compte et
liste fichier:ligne).

**59 constats**, aucun dans un fichier de test.

| Paquet | Total | Par linter |
|---|---|---|
| `cmd/levelup` | 31 | `noctx` 17, `gocyclo` 8, `revive` 2 (nombre d'arguments), `unparam` 2, `funlen` 1, `lll` 1 |
| `internal/api/handlers` | 22 | `goconst` 18, `funlen` 2, `revive` 2 |
| `internal/config` | 6 | `goconst` 4, `gocyclo` 1, `staticcheck` 1 |
| `internal/service/replay3d` | 0 | |

Lecture pour D.6 : 39 constats sont mécaniques et sans effet sur le comportement (`noctx` 17, dont 11 dans le seul
`cmd_reset_bitmasks.go` ; `goconst` 22). Les 16 autres touchent la forme des fonctions (`gocyclo` 9, `funlen` 3, `revive` 4) :
les corriger demande de découper des commandes de la CLI (`runBackfill` est à 29 de complexité), ce qui dépasse « moyen » si
tout est fait. `internal/service/replay3d` est propre : à retirer de l'item.

Note : le dépôt n'a pas de fichier de baseline de lint ; la « baseline » est le ratchet `--new-from-merge-base=origin/main`
(`Makefile`, l. 355). « Ajouter à la baseline avec la date » (D-15) veut donc dire une règle d'exclusion datée dans
`apps/go-api/.golangci.yml`.

## 0.3 N° 40 : gestes sans joueur sur tout le parc

**Mesure (vérifié).** Lecture de `coverage.gestures` des 1 463 documents, un à la fois. Témoin : `temoins/0.3/gestes_sans_joueur.txt`.

- 227 692 gestes lus, 225 813 publiés (71 195 corps à corps, 154 618 débuts de lancer).
- **1 848 gestes sans joueur, sur 357 films.**
- Builds 1.11 à 1.13 sans bot : 0 geste sans joueur sur 732 films (120 653 gestes lus).
- Builds 1.11 à 1.13 avec bots : 1 521 sur 324 des 677 films (1,6 % des gestes lus).
- Builds 1.9 et 1.10 : 327 sur 33 des 34 films, avec ou sans bot (3,1 % des gestes lus).
- Par film touché : médiane 4, 9e décile 10, maximum 50 ; 78 films au-dessus de 6, 35 au-dessus de 10.

**Limite.** Le document ne publie ni le genre ni l'auteur des gestes écartés (`replay/document_gestes.go:121` du décodeur) : la
part lancers contre corps à corps n'est pas mesurable sur le parc sans relire les films. Déduit, par corrélation : sur les
builds récents ce sont des gestes de bots (aucun cas sans bot) ; sur les builds 1.9 et 1.10 ce sont des gestes d'humains (252
sur 27 films sans bot). Pour le vérifier : un compteur par genre dans la couverture du décodeur.

**Verdict.** La règle D-9 (« retirée si 6 lancers ou moins ») ne s'applique pas : le chiffre de 6 valait pour un film (6 sur
292, soit 2 %, cohérent avec le taux du parc). L'entrée ne se retire pas. Elle se réécrit avec la mesure du parc et se scinde
en deux causes : bots des builds récents (la preuve manque toujours pour attribuer), humains des builds 1.9 et 1.10 (34 films,
anciens, cause différente : pas d'index lisible).

## 0.4 N° 43 : portages du drapeau, sync contre document

**Mesure (vérifié, par indicateur de substitution).** 236 films à drapeau sur le parc (tous par script), 572 calques de drapeau.
Aucune commande du dépôt ne rejoue la comparaison des intervalles un à un (`PortagesAuSync` contre `flagCarries[]`), et les
outils du 6 décembre, hors dépôt, n'existent plus. Substitut : par (match, joueur), somme de
`match_life_placement_latest.carrier_ms` (copie de la base partagée, pas de 100 ms) contre somme des intervalles `carried` du
document. Témoin : `temoins/0.4/portages_drapeau.txt`.

- 1 757 porteurs humains : écart absolu médian 107 ms, 9e décile 439 ms, 99e centile 11,9 s, maximum 100 s.
- Films avec au moins un joueur à plus de 1 s : **53 sur 236** ; à plus de 10 s : 19.
- 77 joueurs à plus de 1 s ; pour 74 le sync en compte moins que le document.
- 65 de ces 77 ont un temps « non situé » (`unplaced_ms`) qui couvre au moins 90 % de l'écart (déduit : le portage tombe dans
  du temps que le placement des vies ne situe pas ; pour le vérifier, comparer les intervalles).
- **Restent 12 joueurs sur 10 films**, de 3 s à 100 s : `3efe4592`, `b2a95a35`, `dc7bbf5b`, `82f29378` (28,2 s, sans doute le
  cas de 28 s de l'entrée), `b81f6415`, `1af26997`, `81cc9952`, `4d78ae14` (trois joueurs), `1488cbe6`, `ad824bcc`.

**Limites.** L'indicateur compare des totaux, pas des intervalles : deux écarts de sens contraire se compensent, et un portage
mal attribué entre deux joueurs se voit des deux côtés. Le cas de 198 ms de l'entrée est sous le bruit de cet indicateur
(médiane 107 ms). `carrier_ms` passe par le placement des vies, pas seulement par `PortagesAuSync`.

**Verdict.** Les deux films ne sont pas isolés : l'entrée ne se retire pas par D-9. À traiter dans la piste F, en commençant
par l'outil qui manque (comparaison des intervalles, film par film, versée au dépôt comme commande de diagnostic), puis les dix
films ci-dessus. Une part des écarts peut relever de LevelUp (temps non situé du placement des vies) et non du décodeur : la
première mesure de F.3 doit trancher ce point avant tout correctif.

## 0.5 N° 42 : qui lit la victime d'une touche

**Lecteurs de production dans LevelUp (vérifié).** Le document publie la victime dans `hits[].victim` et `damage[].victim`
(décodeur, `replay/document_hits.go:76`, `replay/document_damage.go:47`), nommée par la règle « unité vers piste »
(`decalageDesSlotsDUnite`, piste = index d'unité + 512).

| Lecteur | Ce qu'il fait de la victime |
|---|---|
| `apps/go-api/internal/analysis/highlights/acts.go:99-101` (alimenté par `service/highlights/convert.go:126-127`) | cherche la touche du tueur sur la victime pour nommer l'arme d'une élimination des temps forts |
| `apps/go-api/internal/sync/replayartifacts/roles.go:211-214` (`sourcesEstimees`) | range les dégâts subis par joueur, source des rôles MVP et LVP dans le temps |
| `apps/web/src/features/match-replay/model/playerInstantEstimates.ts:284-296` | écarte les touches sur soi et range les dégâts subis de la fiche du joueur à l'instant |

Hors production : `cmd/diag-precision-film` ne lit que le tireur et l'effet.

**Chantier « lecture par arme » (vérifié sur `.ai/ETAT_LECTURE_PAR_ARME_2026-12-08.md` de `feat/decodeur-v192` et sur le plan de
la v1.9.2).** Il compte des tirs et des touches par tireur et par arme ; une touche y est comptée par auteur, unité blessée et
trame. Il dépend de l'unité blessée, pas du joueur que la règle lui donne. Ni l'état ni le plan ne citent la règle « unité vers
piste », et le diff de la branche du décodeur en cours ne la touche pas. Le chantier précision ne résout donc pas l'entrée, et
n'en dépend pas.

**Verdict.** Condition de D-9 remplie (des lecteurs de LevelUp dépendent de la victime) : à instruire dans la piste F. Portée à
écrire dans l'item : le constat de 13 % porte sur des gestes d'un film de Grand combat, pas sur des touches ; on ne sait pas
lequel des deux (index du geste ou règle) se trompe. F.3 commence donc par une mesure (la règle contre un témoin indépendant, par
exemple la victime du fil des éliminations, sur les touches mortelles), et ne corrige que sur preuve. Effet possible à l'écran
si la règle est en cause : dégâts subis rangés sous un autre joueur, sur les matchs concernés.

## 0.6 N° 8 : éliminations parfaites, base contre film

**Mesure (vérifié).** Test Go jetable (non commité, supprimé après la mesure), sur les 1 463 documents du parc, un à la fois, et
une copie de la base partagée ouverte en lecture seule. Pour chaque humain du roster du film : médailles « Perfect » du document
(`parfaitesParJoueur`) contre `PerfectKills` du tableau final lu par `LireMatchsRoles` ; puis `analysis.ComputeMVPLVP` rejoué
avec les valeurs du film. Témoin : `temoins/0.6/parfaites_base_contre_film.txt`.

- 1 462 matchs comparés (1 sans tableau en base), 14 146 lignes d'humains.
- **709 lignes en écart (5,0 %), sur 323 matchs (22 %)** ; dans 707 cas le film en compte plus que la base (1 013 éliminations
  parfaites absentes de la base), dans 2 cas la base en compte plus.
- **7 matchs où un rôle change** : le MVP dans 5, le LVP dans 2. Films `09a2c7eb`, `316205b8`, `415f2c6c`, `6b7c596c`,
  `7fa0e638`, `f3e6c715`, `f795dbb3`.

Cohérent avec le relevé du 6 décembre (30 lignes sur 769, 4 matchs sur 80).

**Limite.** La mesure prend le film pour juste. Les 2 cas où la base en compte plus n'ont pas été instruits (déduit : médaille
hors de l'axe du film ou film tronqué ; à vérifier en ouvrant ces deux documents).

**Verdict.** La clause de fermeture de D-19 ne joue pas : 7 badges changeraient sur le parc. M.1 se fait. Critère de recette
proposé pour M.1 : sur ces 7 films, le badge suit le film, et il reste d'accord avec la dernière tranche des rôles dans le temps.

## 0.7 N° 34 : durée d'archlint au repos

**Mesure (vérifié).** `go test -count=1 -timeout 40m -v ./internal/archlint/...`, paquet déjà compilé, poste presque au repos
(quelques recherches de texte en parallèle) : **381 s (6 min 23)**, 481 tests passés. Témoin : `temoins/0.7/archlint_durees.txt`.

| Test | Durée |
|---|---|
| `TestCIGoShardScriptRefusesBrokenDefinitions` | 60,4 s |
| `TestI18nTextJamaisArgumentSQL` | 54,5 s |
| `TestCIGoShardsPartitionIsExact` | 25,6 s |
| `TestAdminHandlerReceivesSessionStore` | 23,9 s |
| `TestLEnsembleDesFamillesConnuesSeConstruitUneFois` | 17,7 s |

Les cinq font 182 s, soit 48 % du total. Marge au repos sous le délai par défaut de 10 min : 37 %.

**Verdict.** Relever le délai suffit ; pas de découpe de famille. À poser par D.5 : `-timeout` explicite partout où archlint
tourne sans lui. `.github/workflows/ci.yml:645` le lance sans `-timeout` (voie `scene3d`) ; le `Makefile` (l. 418) dit déjà
qu'archlint se rejoue à part. Les deux tests des tranches de la CI (86 s à eux deux) lancent un script : c'est là qu'un gain
existerait, hors périmètre.

## 0.8 N° 15 : clé du cache de la carte 3D

**Où se forme la clé (vérifié, fork `installation-08` à `v0.1.2-levelup.1`, lu dans le cache des modules Go).**

- `web/src/lib/api/standalone.ts:163` : `meshUrl(matchId, quality)` rend `/api/matches/{matchId}/mesh.glb[?quality=high]`.
- `web/src/embed/mountScene.tsx:185` passe cette adresse en `meshPath`.
- `web/src/scene3d/sessionAssetCache3d.ts:23` : `mapModelKey(meshPath) = 'map:' + meshPath` ; usage dans
  `ui/Replay3DView.tsx:300-331`.

La clé est par match parce que l'adresse l'est, alors que le serveur de la scène sert le même fichier par carte
(`internal/server/serve.go:527-528`, `serve_mapmesh.go:23`, `meshKeyOf` : module de carte ou ressource Forge).

Côté LevelUp : `apps/web/src/features/match-replay/scene3d/sceneSessionKeeper.ts:22` (`sceneSessionKey = matchId|quality`) et
l. 57 (`open` libère tout si la clé diffère) ; `SceneMount.tsx:95` et `113`. Le Go connaît déjà la clé de carte par match
(`internal/scene3d/host_on.go:137`, `service/replay3d`).

**Coût d'une clé par carte (déduit de la lecture).**

- Fork : une clé de cache distincte de l'adresse (prop de `Replay3DView`, champ de clé de carte dans l'hôte de la scène,
  `MatchViewScreen.tsx:379`), tests. Le calque de variante (`layer:`) reste par match, à raison.
- LevelUp : clé du gardien de session (ne plus tout libérer quand seule la partie change), clé de carte servie au web, tests,
  `sceneFreshness.test.ts`.

**Deux corrections au plan.**

1. Le paquet web de la scène n'est pas tiré du `replace` Go : c'est une archive `.tgz` d'une release GitHub du fork
   (`apps/web/package.json:26`). R.2 doit aussi bâtir et publier cette archive, puis monter `package.json` et le fichier de
   verrouillage.
2. Risque sur le gain (déduit, à mesurer avant de coder) : le cache de la page hôte est plafonné à 512 Mio
   (`sessionCache3d.ts:46`, posé par `mountScene.tsx:223`). Les cartes mesurées pèsent de 400 Mo à 1,2 Go : à la fermeture
   d'un rejeu, une carte lourde peut être évincée quelle que soit sa clé. Sans relever le plafond, le gain peut être nul sur
   ces cartes. Mesure à faire en tête de R.1 : taille en cache d'une carte après ouverture, sur trois cartes.

**Verdict.** Faisable sans toucher le cœur de la scène (le cas de blocage de la section 8 du plan ne se présente pas). Gain à
prouver par la mesure ci-dessus avant d'engager le lot « lourd ».

## Nettoyage

Fait à la fin de l'étape : copie de la base partagée et relevés du dossier temporaire supprimés ; test jetable supprimé ;
`git status` du worktree ne montre que `.ai/annexes_backlog_1208/` ; aucun processus `go`, `vitest` ou `golangci-lint` de cette
étape en cours. Rien n'est commité.

Reste au pilote : les caches de compilation de l'étape (`go-build-bl08-e0`, `golangci-bl08-e0`), à retirer par
`powershell -File scripts/disk-hygiene.ps1 -Lot bl08-e0 -Apply`.
