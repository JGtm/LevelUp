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

- [ ] **G.1** Commentaire orphelin de `loadSharedRows` en fin de `platform/duckdb/player_matches_repo.go` : retiré.
- [ ] **G.2** Erreurs avalées : `_ = h.sessionStore.Touch(sess)` (`api/handlers/setup_create.go:88`), lecture des réglages
  ignorée dans `uploadStoredSettings` (`api/handlers/media_upload.go:155`), comptages ignorés dans `previewReset`
  (`cmd/levelup/cmd_reset_bitmasks.go`), `continue` sans journal dans `findLegacyCSRTable` (`cmd/levelup/cmd_restore_csr.go`) :
  journal structuré avant la dégradation (règle 3), comportement inchangé.
- [ ] **G.3** `TestBackfillRegistryNames_BaseTenueParUnAutreProcessus` instable sous charge : cause trouvée (message de verrou
  Windows en français non classé en `errServeurLance`) et corrigée dans le code ou le test, prouvée par 20 exécutions
  sous charge (`-count=20`).
- [ ] **G.4** Test qui prouve que `engine.run` appelle `markScoringReplayForInserted` après une insertion (revue A.4, P2-2).
- [ ] **G.5** Migration de la fenêtre des rejets : test qui couvre aussi `window_end_ms` et la vue (revue T, P3).
- [ ] **G.6** État vide des rôles MVP / LVP (`role_time_status`, `service/session_page_role_time.go`, web
  `features/session-detail/SessionRolesDonut.tsx`) : films présents pas encore lus ne disent plus « pas de film » ; passe
  mesurée sans ligne du joueur ne dit plus « n'a pas pu être lu » à tort ; un échec de lecture des temps par rôle ne donne
  plus `no_film`. Textes dans chaque langue de `config/locales.toml`, contrat régénéré si l'énumération change.

### Piste W

- [ ] **W.1** `TypeError` de programmation comptée comme panne réseau (`lib/api/dbBusy.ts`, `NETWORK_ERROR_NAMES`) : seule une
  erreur de `fetch` (échec réseau) est passagère.
- [ ] **W.2** Sondage toutes les 5 s sans plafond sur une erreur 500 durable d'une page déjà chargée : espacé ou plafonné,
  sans changer la base occupée (5 s) ni les 502 et 504 (jamais relancés). Chaque essai n'est plus rejoué deux fois.
- [ ] **W.3** Test de `SceneMount` sans poignée de scène (revue R.1, P3).

### Piste B

- [ ] **B.1** `.gitattributes` (copie de celui du décodeur) sur `halo-infinite-files-reader` et `halo-api` : une PR par
  dépôt, CI verte, squash ; aucune nouvelle version.

### Pilote

- [ ] **P.1** Fusion des pistes, gates, revue, fusion dans la release, CI lue ; backlog (entrées traitées retirées, ligne
  « Récemment complété ») ; journal ; worktrees, branches et caches retirés.

## 3. Gates

- Agent Go : `go build ./...`, `go vet` et `go test` des paquets touchés ; `-tags=integration` pour `migration/` et
  `sync/` ; `golangci-lint run --allow-parallel-runners --new-from-merge-base=origin/main` sur les paquets touchés ; si le
  contrat change, `make generate-types` et tests du contrat.
- Agent web : `npx tsc -p tsconfig.app.json --noEmit`, vitest des dossiers touchés, `lint:colors`, imports croisés.
- Pilote, sur l'intégration : `go test ./...` une fois, `-tags=integration -p 1` sur les paquets touchés, vitest complet une
  fois, tsc, puis poussée et CI.

## 4. Découvertes

## 5. Journal d'exécution

- 2026-12-09 : plan écrit, worktrees créés depuis `release/v8.3.0` (`01ccdd2048`).
