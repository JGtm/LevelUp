# Plan des quick wins du 9 décembre

Statut : en cours. Contrat d'exécution : skill `plan-execution` (complément `levelup-plan`). Go du user le 2026-12-09
(« ok go pour les quick wins »), après la liste proposée par le pilote.

## 0. Objectif et critère de succès

Vider la partie rapide du bloc `[découvertes] Constats du plan du 8 décembre` de `.ai/BACKLOG.md` et l'entrée
`[outillage/poste]` des fins de ligne. Succès : chaque item ci-dessous `[x]` ou `[!]` justifié, gates verts, fusion dans
`release/v8.3.0`, CI verte, entrées traitées retirées du backlog.

Hors périmètre (restent au backlog) : limite de lecture des morceaux de film (mesure d'abord), cartes Satellite à refaire,
temps forts bombe et crâne, et les constats qui demandent une mesure ou une décision (post-score de Halo 5, verrou de
l'après-import, temps forts masqués par un autre rejet, mesure du dossier 3D, jetons du suivi après retrait d'accord, compte
du poste à l'ouverture de la session, arriéré majorant, coût de la marque des coéquipiers, budget détaché réarmé,
éliminations parfaites hors badge, rôles et résumé d'usage divergents, film devenu illisible, suite `cmd/server` longue,
accueil de Halo 5 en thème clair).

## 1. Orchestration

| Piste | Agent | Worktree | Branche |
|---|---|---|---|
| G (Go et rôles) | Sonnet | `LevelUp-wt-qw-go` | `qw/go` |
| W (web) | Sonnet | `LevelUp-wt-qw-web` | `qw/web` |
| B (briques) | Haiku | clones `halo-infinite-files-reader`, `halo-api` | `chore/gitattributes` dans chaque dépôt |

Intégration : `feat/quick-wins-2026-12-09` (worktree `LevelUp-wt-qw`), puis fusion dans `release/v8.3.0`. Pas de revue
adversariale par lot (aucun lot n'écrit en base ni ne touche l'auth) ; une ronde de revue (Sonnet) sur le diff cumulé.
Tests neufs : vus en échec d'abord.

## 2. Items

### Piste G

- [x] **G.1** (`6bdaecbd6d`) Commentaire orphelin de `loadSharedRows` en fin de `platform/duckdb/player_matches_repo.go` : retiré.
- [x] **G.2** (`06d87d78dc`) Erreurs avalées : `_ = h.sessionStore.Touch(sess)` (`api/handlers/setup_create.go:88`), lecture des réglages
  ignorée dans `uploadStoredSettings` (`api/handlers/media_upload.go:155`), comptages ignorés dans `previewReset`
  (`cmd/levelup/cmd_reset_bitmasks.go`), `continue` sans journal dans `findLegacyCSRTable` (`cmd/levelup/cmd_restore_csr.go`) :
  journal structuré avant la dégradation (règle 3), comportement inchangé.
- [x] **G.3** (`cfb31e27af` ; instabilité jamais reproduite en 80 exécutions, motifs français ajoutés et prouvés par trois cas de test vus en échec avant) `TestBackfillRegistryNames_BaseTenueParUnAutreProcessus` instable sous charge : cause trouvée (message de verrou
  Windows en français non classé en `errServeurLance`) et corrigée dans le code ou le test, prouvée par 20 exécutions
  sous charge (`-count=20`).
- [x] **G.4** (`66d6c424ee`) Test qui prouve que `engine.run` appelle `markScoringReplayForInserted` après une insertion (revue A.4, P2-2).
- [x] **G.5** (`c90b619bcd`) Migration de la fenêtre des rejets : test qui couvre aussi `window_end_ms` et la vue (revue T, P3).
- [x] **G.6** (`d39eaf008b`, `3277ba9618`, `eca01bd9dc`, `e340a25d1a`) État vide des rôles MVP / LVP (`role_time_status`, `service/session_page_role_time.go`, web
  `features/session-detail/SessionRolesDonut.tsx`) : films présents pas encore lus ne disent plus « pas de film » ; passe
  mesurée sans ligne du joueur ne dit plus « n'a pas pu être lu » à tort ; un échec de lecture des temps par rôle ne donne
  plus `no_film`. Textes dans chaque langue de `config/locales.toml`, contrat régénéré si l'énumération change.

### Piste W

- [x] **W.1** (`93019d349f`) `TypeError` de programmation comptée comme panne réseau (`lib/api/dbBusy.ts`, `NETWORK_ERROR_NAMES`) : seule une
  erreur de `fetch` (échec réseau) est passagère.
- [x] **W.2** (`44c75a6802`) Sondage toutes les 5 s sans plafond sur une erreur 500 durable d'une page déjà chargée : espacé ou plafonné,
  sans changer la base occupée (5 s) ni les 502 et 504 (jamais relancés). Chaque essai n'est plus rejoué deux fois.
- [x] **W.3** (`8aeac982c4`) Test de `SceneMount` sans poignée de scène (revue R.1, P3).

### Piste B

- [x] **B.1** `.gitattributes` (copie de celui du décodeur) sur `halo-infinite-files-reader` et `halo-api` : une PR par
  dépôt, CI verte, squash ; aucune nouvelle version.

### Pilote

- [x] **P.1** (fusion `1732ebedbc`, CI verte sur `f996ceaa72`) Fusion des pistes, gates, revue, fusion dans la release, CI lue ; backlog (entrées traitées retirées, ligne
  « Récemment complété ») ; journal ; worktrees, branches et caches retirés.

## 3. Gates

- Agent Go : `go build ./...`, `go vet` et `go test` des paquets touchés ; `-tags=integration` pour `migration/` et
  `sync/` ; `golangci-lint run --allow-parallel-runners --new-from-merge-base=origin/main` sur les paquets touchés ; si le
  contrat change, `make generate-types` et tests du contrat.
- Agent web : `npx tsc -p tsconfig.app.json --noEmit`, vitest des dossiers touchés, `lint:colors`, imports croisés.
- Pilote, sur l'intégration : `go test ./...` une fois, `-tags=integration -p 1` sur les paquets touchés, vitest complet une
  fois, tsc, puis poussée et CI.

## 4. Découvertes

- 2026-12-09 (W.1) : `app/serverStartup.ts:95` teste encore `error instanceof TypeError` pour dire « serveur en démarrage » : une erreur de programmation y passe pour un échec réseau ; `NetworkFailure` permettrait de resserrer.
- 2026-12-09 (W.1) : les `fetch` directs de `features/feedback-drawer/queries.ts` et de `match-replay/sound` ne passent pas par le client et ne sont pas marqués `NetworkFailure`.

## 5. Journal d'exécution

- 2026-12-09 : plan écrit, worktrees créés depuis `release/v8.3.0` (`01ccdd2048`).
- 2026-12-09 (B.1) : `halo-infinite-files-reader` PR #8 (`9014205`) et `halo-api` PR #6 (`7b803e7`) fusionnées en squash, CI verte ; un seul fichier changé chacune (vérifié), renormalisation sans autre fichier, même empreinte que le fichier du décodeur ; identité des commits identique à l'historique de ces dépôts.
- 2026-12-09 (W, rendu) : trois commits (`8aeac982c4` W.3, `93019d349f` W.1, `44c75a6802` W.2 : erreur serveur d'une page chargée relancée toutes les 30 s, base occupée et réseau à 5 s, 502 et 504 jamais, un seul appel par essai) ; tests vus en échec puis verts selon l'agent, à rejouer à l'intégration. Écart de consigne : l'agent a tué tous les `node.exe` du poste pour relancer un vitest bloqué ; les trois autres sessions ont été prévenues.
- 2026-12-09 (G, rendu) : sept commits de `6bdaecbd6d` à `eca01bd9dc` ; G.3 : l'instabilité n'a pas été reproduite (80 exécutions vertes), la cause probable (messages de verrou de Windows en français) est couverte par trois cas vus en échec avant le correctif.
- 2026-12-09 (P.1, intégration) : pistes fusionnées sur `feat/quick-wins-2026-12-09` ; gates du pilote verts : `go build`, `go vet`, `go test ./...`, `-tags=integration -p 1` sur `migration/`, `platform/duckdb/` et `sync/` (dont `TestNoRawDeleteOnAppendOnlyTables`), golangci 0 constat ; tsc, couleurs, imports croisés ; vitest complet vert à la seconde passe (18 133 tests ; la première, lancée en même temps que la suite Go, comptait 3 échecs dans un fichier non retrouvé ensuite, attribués à la charge, déduit). Revue Sonnet : aucun P0 ni P1 ; P3 du texte « pas de film lu » corrigé (`e340a25d1a`), P2 et P3 restants = les deux découvertes W ci-dessus, versées au backlog.
- 2026-12-09 (P.1, clôture) : fusion dans `release/v8.3.0` (`1732ebedbc`), poussée, CI verte ; backlog et journal à jour (`f996ceaa72`) ; worktrees, branches et caches retirés. Plan clos.
