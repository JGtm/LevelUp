# Vérification finale du plan du 8 décembre (V.1)

Rejouée le 2026-12-08 par le pilote sur `feat/backlog-2026-12-08` après la fusion de `bl08/v3` (`1bfb24927d`).
Une ligne par item `[x]` : la pièce rouverte ou la commande rejouée. Les gates complets sont au journal du plan
(V.4) ; les comportements visibles ont leur ligne dans l'artefact des vérifications (ordre 1401 à 1414).

| Item | Preuve rejouée |
|---|---|
| A.1 | `f3702837c9` : le LUSR du post-score de Halo 5 ne reprend plus le verrou du joueur en tenant la base partagée ; test vu en échec puis vert (journal). |
| A.2 | `platform/auth/refresh_loop.go:91` `WithConsentLost` ; `checkTrackerConsent` dans `cmd/server` ; amendement de l'ADR 0038 ; tests `cmd/server` et `platform/auth` verts à la fusion. |
| A.3 | paquet `internal/platform/readbudget` (`readbudget.go` et son test) ; garde `archlint/detached_context_budget_test.go` présent et vert (`go test ./internal/archlint`). |
| A.4 | `sync/engine.go:625` appelle `markScoringReplayForInserted` (`sync/lusr_full_recompute.go:395`), qui pose la marque par `persist.MarkScoringReplay` (`persist/scoring_replay_mark.go:56`) dans le `sync_meta` partagé. |
| A.5 | `watcher/shared_history.go` (`SharedHistoryTTL` 20 s) ; `cmd/server/boot_gamelive.go:94` `hostPlayerTargets` (choix du compte de D-13). |
| A.6 | `config/config_tracked_profile_gate.go:13` et `:20` ; garde `archlint/tracked_profile_gate_single_test.go`. |
| A.7 | `.ai/BACKLOG.md` : entrées de la piste retirées, ligne « Récemment complété » (relu à la clôture V.5). |
| W.1 | fusion `1f63a4c83f` ; lignes de l'artefact 1404 à 1406. |
| W.2 | `lib/api/dbBusy.ts` `classifyApiError`, `GATEWAY_STATUSES_NOT_RETRIED` ; `LobbySizesAtCompletion` : 0 occurrence dans `apps/go-api` ; retouche de la revue finale (`25d755c2d0`, bandeau sans promesse d'essai sur 502 et 504). |
| W.3 | deux commentaires corrigés (lot mécanique `bl08/d`, journal). |
| W.4 | backlog de la piste (journal). |
| T.1 | `analysis/highlights/params_test.go` lie l'empreinte de la table des médailles à `highlights.Revision`. |
| T.2 | migration `migration/steps_shared_social_moment_votes_window.go` (`window_start_ms`, `window_end_ms`). |
| T.3 | `cmd/levelup/cmd_calibrate_highlights.go` ; paquet `service/highlights/calibrage/` (`pour.go`, `table.go`, `truth.go`, test) ; COMMANDS EN et FR. |
| T.4 | D-10 appliquée (journal). |
| T.5 | backlog de la piste (journal). |
| M.1 | `replayartifacts/usage_levelup.go:46` `UsageLevelUpRev = "lu3"` ; `analysis/roletimeline/types.go:30` `Rev = 2` ; recette sur copie des bases : 7 matchs changent de badge, tous concordants avec la dernière tranche. |
| R.0 | `.ai/annexes_backlog_1208/r0_mesure_cache_3d.md`. |
| R.1 | fork `14426be3` (clé du cache par carte et qualité) ; garde de fraîcheur côté LevelUp (`6a0fa099a9`, `d2aab8eecc`). |
| R.2 | `apps/go-api/go.mod:73` `replace ... => github.com/JGtm/installation-08 v0.1.2-levelup.2 // commit 14426be37efd` ; archive web `scene-14426be3`. |
| D.1 | `ActiveSyncJobID` : 0 occurrence dans `apps/go-api` et `apps/web/src`. |
| D.2 | un seul `// Package scheduler` hors tests (`scheduler/auto_sync.go`). |
| D.4 | `scheduler/data_health_check.go` : `runCycle` l. 189 à 251 (63 lignes), `logCycleResult` extrait l. 252. |
| D.5 | `.github/ci/go-shards.txt:142` `timeout 2400s sync` ; `scripts/check_test_baseline.sh:1048` `-timeout=40m` ; `ci.yml` jobs à 50 min (`5da85dedc0`). |
| D.6 | golangci en ratchet depuis `origin/main` : 0 constat (V.4) ; témoins de tests identiques (journal). |
| D.7 | `duckdb --version` = `v1.5.6 (Variegata) 069cc9f9b5` (paquet winget `DuckDB.cli`) ; `CLAUDE.md:287` donne la version. |
| D.8 | `docs/ACKNOWLEDGMENTS.md` et `docs/FR/ACKNOWLEDGMENTS.md` : trois mentions de v1.6.1 chacune, datées (« since / in / added in »). |
| B.1 | `halo-infinite-map-images` PR #10 fusionnée (`bc902e7b`). |
| P.1 | `.ai/BACKLOG.md` : n° 38 retirée, n° 50, 22, 24, 16 fermées, n° 39 réduite (journal). |
| V.3 | revue finale : aucun P0 ni P1 ; retouches `bl08/v3` fusionnées (`1bfb24927d`). |
