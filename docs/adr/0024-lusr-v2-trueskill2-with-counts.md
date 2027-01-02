# ADR 0024 — LUSR v2 : TrueSkill 2 avec observations kills/deaths (Halo Infinite)

**Statut** : Accepté (2026-05-27) — Phases 0, 1a-d, 2 (squadOffset), 3a-d livrées. **Bascule canonical effectuée en prod (2026-05-30)** : v2 est le writer du rating affiché (Stratégie C), sentinelle auto + capability `CapLUSR` en place. Phase 3e (damping EP matchs déséquilibrés) reste en backlog ; calibration tier validée empiriquement (pas de recalibration nécessaire). Cleanup du code v1 (`batchComputeLUSR`) volontairement différé tant que v2 n'a pas plusieurs jours stables (le rollback `LEVELUP_LUSR_CANONICAL=LUSR` reste donc possible).

**Branche source** : `feat/lusr-v2-phase0-metrics`

---

## Contexte

Le LUSR v1 (`internal/sync/skill_rating.go`) calcule un score Bayésien-like avec une formule composite ad-hoc (KvE, DvE, damage_efficiency, accuracy_delta, etc.) pondérée à la main. Validation Phase 0 sur 2513 observations a montré des biais structurels :

| Métrique Menke | Verdict baseline LUSR v1 |
|---|---|
| Squad effect (duo +3pp vs solo -2.6pp) | SIGNAL PRÉSENT |
| Experience effect (newbies surcôtés) | SIGNAL PRÉSENT sur 0-9 matchs |
| Kill rate prédictivité | SIGNAL FORT (+7.7pp entre kpm<0.8 et kpm≥2.0) |

Et surtout : verdict Phase 1d (replay shadow d'un TS classique propre sur les 4 joueurs trackés) — le modèle TS sans signal individuel **ne discrimine pas les coéquipiers récurrents**. joueur_075 (forte, win rate 47.8%, mais carry stats individuelles) finit en bas du classement vs joueur_901/JGtm (moyens, win rate 50%) qui finissent au-dessus — l'ordre est inversé parce que les 3 jouent ensemble 40-75% du temps et leurs μ bougent en parallèle.

**Conclusion** : il faut un modèle Bayésien qui intègre le signal individuel (kills/deaths) **dans le même framework** que le skill, pas en post-traitement (Moving Target Problem de Menke).

---

## Décision

> **Implémenter TrueSkill 2 (Minka/Cleven/Zaykov, MSR 2018), Section 8 (kills/deaths comme observations Bayésiennes), via un factor graph + Expectation Propagation.**

Le LUSR v1 reste actif (rating_type='LUSR' dans match_skill_rank). LUSR v2 cohabite dans des tables séparées (`player_skill_state_v2`, `lusr_hyperparams_v2`) et un sous-package isolé (`internal/analysis/skill_v2/`), gated par le flag d'env `LEVELUP_LUSR_V2_ENABLED`. Bascule prod future via **Stratégie C (write-through aliasing)** : quand v2 deviendra canonical, son writer remplira `rating_type='LUSR'` (slot historique inchangé) — pas de migration de readers UI.

### Couches livrées

```
internal/analysis/skill_v2/                — math pure, 0 dépendance externe
  ├── gaussian.go, math.go, trueskill.go    Closed-form TS classique (Phase 1a)
  ├── trueskill_ep.go                       Wrapper EP (Phase 3b)
  └── ep/                                   Factor graph EP (Phase 3a-c)
        ├── gaussian.go, variable.go,
        ├── factor.go (Runner)
        ├── prior_factor.go, likelihood_factor.go,
        ├── sum_factor.go, greater_than_factor.go,
        ├── within_factor.go (draws),
        ├── match2team.go (orchestrateur match),
        └── count_obs.go (TS2 §8 observations)

internal/domain/skill_v2.go                 — SkillV2State, SkillV2Hyperparam
internal/migration/                         — 2 nouvelles migrations idempotentes
  ├── steps_shared_skill_v2.go              player_skill_state_v2 + lusr_hyperparams_v2
  └── steps_shared_add_participation_info.go    4 booleans ParticipationInfo

internal/platform/duckdb/skill_v2_repo.go   — Load/Upsert state + hyperparams
internal/service/skill_v2_service.go         — Orchestration externe (tests, futurs handlers)
internal/sync/skill_v2_shadow.go             — Pipeline shadow (gated env flag)

cmd/lusr_v2_phase0/                          — Métriques Menke baseline LUSR v1
cmd/lusr_v2_replay/                          — Replay offline sur les joueurs trackés
cmd/restore_one_player/                      — Outil ops (corruption DuckDB après kill)
```

### Modèle probabiliste

Pour un match à 2 équipes A/B avec N et M joueurs, et observations counts (kills, deaths) optionnelles par joueur :

```
skill_i ~ N(prior.μ, prior.σ²)                        (prior par joueur × playlist_group)
perf_i  ~ N(skill_i, β²)                              (bruit du jeu)
team_perf_A = Σ perf_{A,i}
team_perf_B = Σ perf_{B,j}
diff = team_perf_A − team_perf_B

observed:
  TeamWin   :  diff > ε    (GreaterThanFactor)
  TeamLoss  :  diff < -ε   (encodé via swap interne A↔B → diff > ε)
  TeamDraw  :  |diff| < ε  (WithinFactor)

Pour chaque (player_i, count_type) avec obs :
  expected_count_i = bias + w_p · perf_i + (w_o / M_opp) · Σ perf_opp_j
  observed_count_i ~ N(expected_count_i, v)            (PriorFactor sur expected_count_i)
```

Inférence : Expectation Propagation, runner round-robin, convergence sur max-delta < tolerance, MaxIters = 500 (bumped pour absorber les contradictions count-vs-outcome).

Après convergence, τ² ajouté aux variances posterieures pour modéliser le random walk dynamique (parité avec le closed-form).

### Hyperparamètres (Halo Infinite, valeurs initiales)

| Param | Valeur | Origine |
|---|---|---|
| μ_0 | 25 | Convention TrueSkill (Herbrich 2007) |
| σ_0 | 25/3 ≈ 8.33 | idem |
| β | σ_0/2 ≈ 4.17 | idem |
| τ | σ_0/100 ≈ 0.083 | idem |
| DrawProbability | 0.10 | empirique Halo |
| kill.Bias | 0 | calibré pour DefaultPriors |
| kill.w_p | +1.0 | TS2 paper §8 (signe positif) |
| kill.w_o | -0.5 | TS2 paper §8 (signe opposé) |
| kill.v | 25 | σ_count ≈ 5, ordre de grandeur des kill counts |
| death.Bias | +25 | **calibré pour μ_0 = 25 (compense le scale shift vs Halo 5 paper où μ_0=3)** |
| death.w_p | -1.0 | TS2 paper §8 |
| death.w_o | +0.5 | TS2 paper §8 |
| death.v | 25 | idem kill |

À ré-estimer en Phase 5 (TrueSkill Through Time batch) sur des données représentatives.

### Pourquoi un intercept (bias) pour deaths ?

Sur l'échelle native TrueSkill (μ_0 = 25, perf typique ≈ 25), la formule paper `expected_death = w_p · perf + w_o · perf_opp` donne **-12.5** typiquement (perf positives + w_p négatif). L'observation étant toujours ≥ 0, la résiduelle est systématiquement positive et pousse perf vers le bas — biais aveugle.

Le paper Halo 5 utilise μ_0 = 3 (échelle 8× plus serrée) ; la formule sans bias produit alors `expected_death ≈ 0` qui colle bien à la zone des observations (0-15). Le `max(0, ...)` du paper sert de plancher mais n'a pas besoin de jouer souvent.

Sur notre échelle, le bias = 25 ramène l'expected_death à ~12.5 pour des perfs typiques, ce qui matche la moyenne observée. Le `max(0, ...)` devient inutile pour les counts > 0.

### Stratégie multi-mode (séparation par playlist_group)

Le pair_name de chaque match est mappé vers 1 des 4 chaînes via `internal/sync/skill_config.go:GetLUSRChain` :
- `arena_slayer` (Slayer sous-modes Arena/Tactical/Assault/Community + Rumble Pit + fallback)
- `arena_objectif` (CTF, Strongholds, KotH, Total Control, etc.)
- `btb` (Big Team Battle, BTB Heavies)
- `chaos` (Fiesta, Super Fiesta, Husky Raid, Action Sack, Infection, etc.)

Matchs Ranked → CSR (calculé séparément). Matchs Firefight → PvE (pas de skill rating).

Chaque (xuid, playlist_group) a son posterior indépendant — le modèle ne corrèle PAS les groupes (Phase 4 du paper §11 non implémentée). Un joueur top arena_slayer démarre depuis priors en chaos s'il n'a jamais joué chaos.

---

## Conséquences

### Positives

- **Verdict Phase 1d résolu** : sur les 4 joueurs trackés, ordre relatif correct (joueur_075 > joueur_901 > JGtm > joueur_639) après replay Phase 3d.
- **Architecture isolée** : 0 modification du code LUSR v1, cohabitation triviale, rollback = env flag.
- **Math testée** : 62 tests dans `skill_v2/*` (25 closed-form Phase 1a + 22 EP factors Phase 3a + 10 régression EP vs closed-form Phase 3b + 5 discrimination intra-squad Phase 3c).
- **Pipeline shadow** : `LEVELUP_LUSR_V2_ENABLED=1` active le calcul en parallèle de v1, sans aucun reader UI à ce stade.

### Limites et dette

1. **Calibration tier non faite** (Phase 3e backlog) — les seuils μ → Bronze/.../Onyx du cmd replay sont à l'œil. Doit être figé dans `lusr_hyperparams_v2.tier_boundary_*` après calibration empirique sur population réelle.
2. **~10% des matchs ne convergent pas** en 500 itérations EP — équipes très déséquilibrées (4v6, 5v8+). Skippés silencieusement, retentés au prochain run. Solutions possibles : damping EP, MaxIters plus grand, ou skip explicite ratio > 2:1.
3. **Truncated Gaussian non-impl** : MVP utilise Gaussien pur sur les count observations (pas le `max(0, ...)` du paper). Pour count = 0, le bias compense. Pour matchs très courts où count = 0 est fréquent : à monitorer.
4. **Pas de mode correlation (TS2 §11)** : un nouveau joueur démarre à priors par groupe, pas avec l'info inférée des autres groupes. **Livrée** (`internal/analysis/skill_v2/mode_correlation.go`, `internal/analysis/skill_v2/mode_correlation_matrix.go`), voir l'amendement du 2026-11-17.
5. **Pas de squadOffset (TS2 §6)** : déprioritisé après Phase 3d (les counts règlent l'essentiel du carry intra-squad). Toujours utile pour la prédiction squad-vs-solo mais bloqué par l'absence de `party_id` dans l'API Halo publique — seul proxy disponible = `is_with_friends` + coéquipiers trackés (bruité). **Livrée** (`internal/analysis/skill_v2/squad.go`, `internal/platform/duckdb/squad_offset_repo.go`), voir l'amendement du 2026-11-17.
6. **Pas de quit penalty (TS2 §9)** : la capture `ParticipationInfo` (Mini-Phase 0.5) est en place mais le facteur n'est pas implémenté. Nécessaire surtout pour Ranked, moins pour LUSR (qui filtre les DNF en amont). **Livrée** (`internal/sync/skill/skill_v2_quit_penalty.go`, `internal/analysis/skill_v2/trueskill_ep.go`, `internal/domain/skill_v2.go`), voir l'amendement du 2026-11-17.
7. **Cycle import sync↔service contourné par duplication** : `computeMatchToSkillV2` (nommée `applyMatchToSkillV2` à la rédaction de cette ADR) dans le package sync duplique la logique de `SkillV2Service.UpdateAfterMatch` parce que sync ne peut pas importer service (cycle existant via career_live_cache). À refactorer plus tard si on stabilise davantage.

---

## Migration prod (Stratégie C — write-through aliasing)

Quand le LUSR v2 sera validé pour bascule (Phase 3e + calibration + monitoring shadow N semaines), la bascule se fera en :

1. **Stopper la compute v1** : skip de l'étape 2 LUSR du `runPostSyncPipeline` si `LEVELUP_LUSR_CANONICAL=LUSR_V2`.
2. **Routage du writer v2** : le service v2 écrit dans **deux rows** de `match_skill_rank` :
   - `rating_type='LUSR'` avec la valeur v2 mappée sur la grille legacy [1000..2000] (cf. mapping_func à calibrer en Phase 3e)
   - `rating_type='LUSR_V2'` avec μ/σ natifs (audit/transparence)
3. **Readers actuels** : aucune modification — ils lisent toujours `rating_type='LUSR'` via la vue `match_skill_rank_latest`.
4. **Sentinelle** : test E2E qui vérifie qu'après un sync, chaque match récent a au moins une row `rating_type='LUSR'`. Métrique expvar `levelup.lusr_canonical_missing` pour alerting.
5. **Rollback** : `LEVELUP_LUSR_CANONICAL=LUSR` + cmd `lusr_v1_recompute_all` qui repasse `BatchComputeLUSR` sur l'historique pour écraser les rows v2-en-déguisement. Append-only → last-writer-wins via la vue `_latest`.

Cleanup final (optionnel) : `DELETE FROM match_skill_rank WHERE rating_type='LUSR_V2'` post-bascule.

---

## État as-built post-bascule (2026-05-30)

La bascule décrite ci-dessus est **effectuée**. Différences vs le plan initial :

1. **Défaut code, pas seulement env (Fix B 2026-05-30)** : `sync.DefaultLUSRModeIfUnset` (appelée au boot dans `cmd/server`) pose `LEVELUP_LUSR_V2_ENABLED=1` + `LEVELUP_LUSR_CANONICAL=LUSR_V2` si les flags sont absents du process. v2 canonical survit donc à un reset `.air.toml`/`.env.local`. Rollback explicite préservé : `LEVELUP_LUSR_CANONICAL=LUSR`.

2. **Sentinelle dual-row automatique (Sprint 2.C)** : `RunDualRowSentinel` est appelée à l'étape 2.6 de `runPostSyncPipeline` (engine_postsync.go), uniquement en mode canonical, avec timeout 30s, read-only. Toute incohérence (`OnlyLUSRV2 > 0` = match avec row audit mais sans slot LUSR) émet un `slog.ErrorContext` auto-routé vers `logs/sync.log`. Pas de notif externe (cohérent ADR 0009). Remplace l'appel CLI manuel qui n'était jamais déclenché en prod.

3. **Capability `CapLUSR` (Sprint 3.C)** : le LUSR (v1 + v2 + sentinelle) est gardé par `title.CapLUSR` (déclaré par halo_infinite dans `title.NewRegistry`), plus aucun couplage `slug == "halo_infinite"`. Helpers `slugHasLUSR` / `titleHasLUSR` / `skipIfNoLUSRCapability` (skill_v2_capability.go). `RunLUSRV2Shadow` self-gate ; `runPostSyncPipeline` gate sur `e.titleSlug`. Un titre futur sans CapLUSR → LUSR no-op silencieux pour ce titre.

4. **Readers UI → vue `_latest`** : `playerMatchesSkillRankTpl` (table Explorer/Session) et `Q22aMatchSkillRankPlayer` (carte rang) lisent `match_skill_rank_latest` (et non la table brute) — sinon la row audit `LUSR_V2` ou une row LUSR périmée fuite à l'affichage de façon non-déterministe.

5. **Réconciliation historique** : `cmd/lusr_v2_canonical_backfill --commit` lancé **une fois par joueur** (le shadow avance le watermark des coéquipiers → un run multi-joueurs ne traite que le 1er). Résiduel v1 attendu = matchs v2-inéligibles (BTB déséquilibrés `|nA-nB|>1` + FFA, cf. `isTeamImbalanceTooHigh`) ; ils gardent leur slot LUSR v1 (label jamais `LUSR_V2`).

**Reste backlog** (non bloquant) : Sprint 1.D (wiring frontend `expected_win_prob`/`rating_delta`, calculés+stockés mais non affichés) ; cleanup code v1 `batchComputeLUSR` (différé pour préserver le rollback) ; Phase 3e damping EP (couvrirait les matchs déséquilibrés).

---

## Amendment 2026-10-17 — v1 removed, v2 is the only LUSR path (plan backlog 2026-10-16, E4, D-6)

The v1 TrueSkill-2 cascade and its rollback are gone; this amendment supersedes the "rollback" item of the cut-over plan and the "v1 cleanup deferred" backlog line above.

- **Removed**: the v1 batch (`BatchComputeLUSR*`, `computeSkillRatingsBatch`, `upsertLUSRRatings*`, `loadExistingLUSRStates`), the post-sync v1 step (`runLUSRV1UnderRead`), the v1 dry-run preview (`RunBackfillLUSRDryRun`, `levelup backfill --lusr --dry-run`), `RecomputeAfterARTRebuild`, and both environment switches: `LEVELUP_LUSR_V2_ENABLED` and `LEVELUP_LUSR_CANONICAL` (with its `=LUSR` opt-out) no longer exist, nor does the boot-time defaulting (`DefaultLUSRModeIfUnset`) or the mode log. The v2 runs whenever the title declares `CapLUSR`; it is canonical (writes `match_skill_rank` + the 8 components) whenever a player DB is supplied, shadow-only (state only) when it is not. The formula simulator (`levelup backfill --compare-formulas`) is the only remaining TrueSkill-v1 code: it writes nothing.
- **Exclusions**: the v2 skips `is_excluded` matches (`LoadExcludedMatchIDs`, applied in the read-segment selection so a cycle whose only pending match is excluded takes no writer). Excluding or re-including a match replays the whole v2 chain of the player (`MatchRecomputer` -> `RecomputeLUSRCanonicalWithAccess`: reset sentinel, then replay), so the served rating is the v2 value computed without the excluded match. Before this change the recompute rewrote `rating_type='LUSR'` rows with the v1 model on every exclusion: they stayed hidden from `match_skill_rank_latest` (ordered `start_time DESC NULLS LAST` before `written_at`, v1 rows carry no `start_time`) but won in `match_skill_rank_latest_by_type` (ordered on `written_at`), i.e. the career evolution graph showed v1 values, and the v2 never saw the exclusion.
- **Writer contract of the recompute**: `MatchRecomputer` no longer promises to "never acquire the shared writer" (that held only while it replayed v1). It takes the shared writer in **short bursts only**: one for the reset sentinel (a single INSERT), then the v2 bursts (at most 50 matches or 2 s each, selection and watermark under a reader). It is never held continuously; the performance-score step reads under a reader segment released before the first burst. Test: `TestMatchRecomputer_TakesTheSharedWriterInShortBurstsOnly`. Since 2026-12-31 the replay computes in memory and writes every state in one burst (ADR 0047, amendment 2026-12-31).
- **The 8 performance components** (`lusr_component_history`, read by Prestige, the player profile and the squad profile) were written only by the v1; since the canonical cut-over (2026-05-30) they were frozen. They depend on match statistics and on rolling per-mode averages of the player, never on (mu, sigma), so the same calculation (`computeCompositeScoreWithBreakdown`) is now driven by the v2 (`skill_v2_components.go`): one INSERT-only write per rated match (`AppendOnlyLUSRPersister.PersistComponents`, read through `lusr_component_history_latest`), best-effort with a counter (`levelup.lusr_v2.component_write_errors_total`). Parity checked once against the v1 on a 40-match fixture: 275 component values identical to 1e-12. A full replay (`levelup backfill --lusr`) rebuilds them.

- Herbrich, Minka, Graepel — TrueSkill: A Bayesian Skill Rating System (NIPS 2006)
- Minka, Cleven, Zaykov — TrueSkill 2: An improved Bayesian skill rating system (MSR 2018) ([texte extrait](../../.ai/archive/V7/LUSR%20v2/trueskill2.txt))
- Menke (GDC) — Significantly Improving your Skill System with TrueSkill Through Time ([texte extrait](../../.ai/archive/V7/LUSR%20v2/menke.txt))
- Moserware/Skills (C#, BSD) — implémentation de référence des facteurs EP utilisée pour valider les formules
- Rapport Phase 0 : [.ai/archive/V7/LUSR%20v2/lusr_v2_phase0_metrics.md](../../.ai/archive/V7/LUSR%20v2/lusr_v2_phase0_metrics.md)
- Rapport Phase 1d : [.ai/archive/V7/LUSR%20v2/lusr_v2_phase1d_replay.md](../../.ai/archive/V7/LUSR%20v2/lusr_v2_phase1d_replay.md)
- Rapport Phase 3d : [.ai/archive/V7/LUSR%20v2/lusr_v2_phase3d_replay.md](../../.ai/archive/V7/LUSR%20v2/lusr_v2_phase3d_replay.md)

---

## Amendment 2026-11-09 — solver that does not converge: measured rate, cause, fallback (plan v8.1.2, item 2.4)

This amendment supersedes limit 2 of "Limites et dette" ("~10 % of the matches do not converge ... skipped silently, retried at the next run") and the "Phase 3e damping EP" backlog line.

- **Measured rate.** An in-memory replay of the whole LUSR chain on real data gives 16 non-converging matches out of 1 198 eligible (joueur_117), 12 of 1 160 (JGtm) and 7 of 587 (joueur_165), i.e. about 1 to 1.4 % (rosters from 4v5 to 16v16), not 10 %. A match that did not converge got no score, and the next matches advanced the watermark over it: the hole was permanent, not retried.
- **Cause.** The kills and deaths observations (one `SumFactor` and one `PriorFactor` per player against the opposing average) diverge. Without them, 35 of the 35 non-converging matches converge, with the time-played weights and the quit penalties kept.
- **Damping is not retained.** A fixed damping rescues 3 to 6 of the 12 to 16 matches depending on the player; no setting tried (0.1 to 0.5, 500 to 20 000 iterations) rescues more than half of them. A larger `MaxIters` has the same limit.
- **Decision: fall back on the counts.** When `UpdateTwoTeamWithCountsEP` returns `ErrNotConverged` and the match carries kills or deaths observations, the match is computed a second time with `Kills` and `Deaths` set to nil for every player (`Weight`, `Quit` and `QuitPenaltyDelta` kept), in `sync/skill` (`solveWithCountFallback`, called by `computeMatchToSkillV2`). The fallback is logged at warning level with the match id and counted by the expvar `levelup.lusr_v2.solver_count_fallback_total`, which counts fallback attempts (a match can be retried by a later cycle or replay, so it can exceed the number of distinct matches). Only `ErrNotConverged` triggers it. If the second computation fails, the error is returned wrapped, still matches `ErrNotConverged` and is classified as before (`skipped_not_converged`, ADR 0047), logged by the caller and never swallowed. The solver itself is unchanged.
- **Revision.** The fallback is logic, not a hashed number: `LUSRRev` moves to `lusr-2026-11-09` with the same parameter fingerprint as `lusr-2026-11-08`. This is not optional: replaying the chain with the fallback changes the notes that follow a rescued match (a single rescued match changes about 170 later notes of one player), so without the revision a manual or automatic replay would produce a history different from the stored one. ADR 0047 therefore replays every player once at the first startup. Measured on the three local players, 844 of 1 182 existing notes move for joueur_117 (922 of 1 148 for JGtm, 434 of 580 for joueur_165), 186 by at least 5 rating points and 85 by at least 20, with a maximum of 130 points.
- **Check after the change.** The same replay with the fallback leaves 0 match without a score for the three players (15, 13 and 7 matches fall back, 35 in all).

---

## Amendment 2026-11-17 — ADR checked against the code (plan backlog 2026-11-17, C.7)

No formula is changed. This amendment corrects statements that the code no longer matches; the body above keeps its original wording except where edited in place.

- **Iterations.** `MaxIters` is 500, not 200 (`DefaultMatch2TeamConfig`, `internal/analysis/skill_v2/ep/match2team.go`). The two places that said 200 (the inference paragraph and limit 2) now say 500.
- **Limits 4, 5 and 6 are delivered.** Mode correlation: `internal/analysis/skill_v2/mode_correlation.go`, `mode_correlation_matrix.go`. squadOffset: `internal/analysis/skill_v2/squad.go`, `internal/platform/duckdb/squad_offset_repo.go`. Quit penalty: `internal/sync/skill/skill_v2_quit_penalty.go`, `internal/analysis/skill_v2/trueskill_ep.go`, `internal/domain/skill_v2.go`.
- **Limit 7 stays open.** The duplicated update still exists in `internal/sync/skill/skill_v2_shadow.go` (`computeMatchToSkillV2`), and the cause still holds (`internal/sync` cannot import `internal/service`). The name `applyMatchToSkillV2` no longer exists in the code.
- **Links.** The LUSR v2 reports now live under `.ai/archive/V7/LUSR v2/`; the five links point there.
