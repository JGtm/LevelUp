# CLAUDE.md - Instructions pour agents IA

> Ce fichier est lu par Claude Code et autres agents IA au début de chaque session.
> Réécrit le 2026-07-02 (purge du monde Python supprimé, chemins v7 multi-titre, règles
> d'exécution des plans). Si une affirmation de ce fichier contredit le code : le code fait
> foi, corriger ce fichier dans le même commit.

## Contexte Projet

**LevelUp** — Dashboard de statistiques multi-titres Halo (Halo Infinite + Halo 5, extensible) :

| Composant | Stack | Emplacement |
|---|---|---|
| API + sync + analyse | **Go** (chi + Huma, slog, DuckDB) | `apps/go-api/` |
| Frontend | **React/TypeScript** (Vite, TanStack Router/Query/Table, ECharts) | `apps/web/` |
| Briques Go (ADR 0041 ; publication, ADR 0043) | **Go**, dépendances publiées de `apps/go-api/go.mod` (aucun `go.work` versionné ; espace de travail local : `scripts/briques-workspace.sh` + `GOWORK`) | dépôts dédiés `github.com/JGtm/halo-infinite-files-reader` (lecteurs de fichiers du jeu), `halo-infinite-map-images` (images de carte), `halo-infinite-film-decoder` (décodeur de film), `halo-api` (API Halo) ; plus de `libs/` dans ce dépôt depuis la bascule de la 8.1.2 : le code d'une brique se modifie dans son dépôt dédié, jamais ici ; nouvelle version = un tag là-bas, puis une montée du `require` (ADR 0043, amendement du 2026-11-12) |
| API Halo (protocole, ADR 0042) | **Go**, paquets sans état ni politique | brique `github.com/JGtm/halo-api` (`xblauth` : chaîne d'échange ; `infinite` : services Halo Infinite ; `halo5` : services Halo 5 ; `xboxlive` : succès Xbox ; services UGC cartes et fichiers GameCMS dans `infinite` ; `haloapitest` : enregistreur de tests, public) ; l'exploitation reste dans `platform/auth`, `games/halo_infinite/haloadapter`, `games/halo_5`, `sync/filmfetch` |
| Coquille Windows (ADR 0045) | **Rust / Tauri 2** : fenêtre, sidecar Go, updater ; aucune logique métier | `apps/desktop/` |
| Stockage | **DuckDB** par titre + Parquet (archives) | `data/titles/{slug}/` |
| Config | JSON + TOML | `db_profiles.json`, `app_settings.json`, `.env.local`, `config/titles/` |

La migration Python→Go est **terminée** : les anciens dossiers Python (code source +
environnement virtuel) n'existent plus. Il reste 3
scripts `.py` utilitaires (2 générateurs de fixtures sous `apps/go-api/tests/`, 1 analyse
ponctuelle sous `scripts/`). **Ne pas écrire de nouveau Python** : tout code applicatif est
en Go ou TypeScript (seule exception : la coquille Rust de `apps/desktop/`, règle 2). **SQLite interdit** : DuckDB uniquement.

## Workflow Agentique

**AVANT TOUTE ACTION** :
- `.ai/thought_log.md` — journal des décisions (lire les entrées récentes)
- Le plan actif du chantier en cours (`.ai/PLAN_*.md`, les plans clos vivent sous `.ai/archive/V7.5/`) s'il existe
- `docs/ARCHITECTURE_V6.md` + `docs/FOUNDATIONS_GUIDE.md` (onboarding)
- `.ai/project_map.md` — cartographie (vérifier la date : doctrine RE-VÉRIFIER, les
  documents `.ai/` rotent plus vite qu'ils ne sont maintenus)
- **Équipement (usages, poses, lâchers, ramassages, charges)** :
  `.ai/archive/V7.5/REFERENCE_CANAUX_EQUIPEMENT_2026-09-09.md` — À LIRE AVANT toute affirmation sur le
  sujet, y compris en conversation. Les faits sont éparpillés sur quatre documents et
  répondre de mémoire y produit des contradictions (constaté le 2026-09-09).
- Recherche / rétro-ingénierie (film Theater, arme par kill, rejeu 2D, cartes) :
  `.ai/archive/V7.5/README.md` — index du dossier. La racine de `.ai/` ne garde que le chantier
  vivant (états de l'art, plans et handoffs à traiter).

**APRÈS CHAQUE MODIFICATION SIGNIFICATIVE** : mettre à jour ces fichiers.

**THOUGHT LOG — RÈGLE OBLIGATOIRE** : avant tout commit (ou à défaut avant de rendre la
main), ajouter une entrée dans `.ai/thought_log.md` avec : date `[YYYY-MM-DD]`, titre,
statut (En cours / Complété), décision technique principale, résultats observés,
conclusion / prochaine étape. L'absence d'entrée = tâche non terminée. **Rotation
trimestrielle** : quand un trimestre est clos, déplacer ses entrées vers
`.ai/archive/thought_log_<AAAA>-Q<N>.md` — le journal actif ne garde que le
trimestre courant + le précédent.

**Skills agent** — invoquer le skill AVANT d'agir dans son domaine. Les cinq skills de méthode
sont généraux et vivent sur le compte claude.ai de l'utilisateur, communs à tous les projets
(synchronisés, invoqués sous le nom `anthropic-skills:<nom>`) ;
leur complément LevelUp vit ici (`.claude/skills/levelup-*`) et se lit avec eux. Les autres skills
sont propres à LevelUp (`.claude/skills/*/SKILL.md`).

| Skill | Complément LevelUp | Quand |
|---|---|---|
| `plan-execution` | `levelup-plan` | Dès qu'on exécute un plan multi-étapes (OBLIGATOIRE — anti-partiel, anti-report) |
| `plan-review` | `levelup-plan` | Avant de finaliser un plan d'implémentation |
| `adversarial-review` | `levelup-revue` | Faire relire un diff par un contexte frais avant merge (en fin de jalon ; par lot si persist/sync, auth, algo) |
| `adversarial-audit` | `levelup-revue` | Auditer du code existant hors diff (périmètre × axe, registre daté, ne corrige pas) |
| `delivery-checklist` | `levelup-livraison` | Avant tout commit / PR / « c'est livré » |
| `arch-rules` | Code Go (couches, ports, multi-titre, logging) |
| `canonical-types` | Types inter-titres (`internal/games/canonical/`) |
| `db-schema` | Requêtes / schéma DuckDB |
| `go-features` | Avant d'implémenter un algo (vérifier l'existant) |
| `frontend-patterns` | Code React/TS |
| `color-tokens` | Toute couleur côté web |
| `foundations-usage` | Nouvelle page ou nouveau chart |
| `halo-modes` | Normalisation modes Halo Infinite |

## Exécution des plans — règle critique

Tout plan multi-étapes s'exécute sous le contrat du skill `plan-execution`. Le résumé
tient en 5 règles (le skill fait foi) :

1. **Ordre strict, une étape à la fois** — ne jamais commencer l'étape N+1 tant que
   l'étape N n'est pas terminée ET vérifiée (gate passé).
2. **Ne jamais différer une étape exécutable maintenant.** « Je ferai X plus tard », un
   TODO, ou une étape sautée « pour avancer » = tâche non terminée. Les seuls reports
   valides : dépendance explicite du plan, blocage nécessitant l'utilisateur, délai
   d'observation prescrit (soak).
3. **Statuer chaque item** : fait `[x]` / couvert ailleurs `[~]` (référence) / non traité
   `[!]` (justification écrite). Aucun item sans statut à la clôture.
4. **Vérifier sur pièces** avant de coder et avant de cocher (rouvrir le fichier/la ligne
   cible — le code a pu bouger).
5. **Zéro fix opportuniste hors périmètre** : noter la découverte, ne pas la traiter.

## Architecture des Données (v7 — isolation par titre, ADR 0008)

Tous les chemins passent par `PathResolver` (`internal/domain/title/registry.go`).
**Jamais** de `filepath.Join(..., "data", ...)` à la main.

| Donnée | Chemin |
|---|---|
| Matchs partagés (tous joueurs) | `data/titles/{slug}/warehouse/shared_matches_v2.duckdb` |
| Référentiels (modes, armes, rangs) | `data/titles/{slug}/warehouse/metadata.duckdb` |
| Stats PvE Firefight | `data/titles/halo_infinite/warehouse/shared_pve.duckdb` |
| Social (médias, likes, favoris, notifications, records, escouades, prestige) | `data/titles/{slug}/warehouse/shared_social.duckdb` |
| Enrichissements joueur | `data/titles/{slug}/players/{gamertag}/stats.duckdb` |
| Aliases Xbox globaux | `data/global/xbox_aliases.duckdb` |
| Archive des films (chunks zstd-3/brut/zlib + manifestes) | `PathResolver.FilmArchiveDir()` : `film_chunks/{short8}/` et `film_manifests/` (réglage `film_archive_dir`, défaut `data/cache`) ; recompression et déplacement = commandes de l'utilisateur (`levelup film recompress`, `film archive-move`), jamais automatiques |
| Rejeux 2D générés | `PathResolver.ReplayArtifactsDir(slug)` : `data/cache/replays/{slug}/` par défaut ; avec le réglage `replay_artifacts_dir` (dossier partagé entre serveurs), `<dossier>/{slug}/couches-<empreinte>/` (empreinte des révisions de couches du décodeur, `internal/replayshare`) ; nettoyage des anciennes empreintes = commande de l'utilisateur (`levelup replay prune`, simulation par défaut), jamais automatique |
| Images « Vue 3D » des cartes, libellé « Satellite » (image rendue par la scène + copie du calage ; calage différent de celui du fond = image absente, ADR 0051) | Publiées : `data/titles/{slug}/reference/map_backgrounds/<cle>.vue3d.webp`, déclarées par le champ `vue3d` du sidecar, versées par `mapfond-build --vue3d-seul --vue3d-depuis` ; locales (bureau seulement, lues si rien n'est publié) : `PathResolver.MapVue3DDir(slug)` = `data/titles/{slug}/map_vue3d/` |
| Tokens auth (source unique) | `data/auth/watcher_tokens/{xuid}.json` |
| Comptes utilisateurs (rôle, mot de passe, xuid lié) | `data/auth/users.json` |
| Groupes / escouades | `data/auth/groups.json` |
| Profils suivis (db_path, sync par titre, `auth_only`) | `db_profiles.json` |
| Sessions HTTP | `data/sessions/` |
| Manifests par titre | `config/titles/{slug}/title.toml` + `mappings/{fields,assets,outcomes,capabilities}.toml` |

Détail des tables : skill `db-schema`. Slugs actifs : `halo_infinite` (défaut), `halo_5`.

**Identités joueurs (ADR 0035)** : quatre registres (profils, comptes, tokens, suivi live du
watcher) et une seule clé de jointure, le **xuid** (gamertag/slug = affichage et chemin FS).
Lecture composite et écritures d'onboarding/purge passent par le port `PlayerDirectory`
(`internal/service/playerdirectory/`) : `Onboard` est le SEUL appelant de
`ProfileService.CreatePlayer` (ratchet), aucun sync ni suivi live sans profil suivi
(`domain.ProfileGate` sur le coordinateur, le daemon et le SSO), le verrou d'instance se lit
UNIQUEMENT via `authz.InstanceLocked` (ratchet), la purge (`levelup identity purge`) ne
touche jamais la base partagée. Vue admin : `GET /admin/identities` / section « Identités ».

## Règles critiques — écritures DuckDB (anti-corruption ART)

Contexte : le bug DuckDB ART #23645 (`Failed to delete all rows from index`, ouvert, présent
en 1.5.5 embarquée) a corrompu
des DBs en prod. L'éradication (ADR 0019/0026) repose sur des invariants NON NÉGOCIABLES :

1. **Toute écriture per-match sur une DB partagée** (shared, player, pve, metadata) passe
   par `internal/persist/BatchBuilder.Submit()` → `persist.*Persister.Persist()`
   (INSERT-only). Jamais d'UPSERT/`ON CONFLICT DO UPDATE` concurrent sur les tables
   critiques.
2. **Tables append-only** (`match_skill_rank`, `match_csrs`, `player_csr_snapshots`,
   `pve_match_stats`, ...) : écriture = INSERT pur avec `written_at` ; **lecture = vue
   `<table>_latest` UNIQUEMENT** (une lecture brute sert des lignes périmées — piège
   documenté ADR 0026). Recette d'ajout d'une table : ADR 0026 +
   `internal/migration/append_only_rebuild.go`.
3. **Garde-rails** : `internal/sync/no_art_patterns_test.go` (allowlist explicite) — ne
   jamais allowlister sans justification datée. Toute entrée d'allowlist d'écriture ou de
   lecture brute commence par une date (`sync` : `TestAllowlistsEcritureDatees` ;
   `platform/duckdb` : `TestAllowlistLecturesBrutesDatee`) ; `duckdb.OpenReadWrite` n'est
   appelé que depuis l'allowlist datée de l'ADR 0030 D-3
   (`archlint/no_bare_duckdb_rw_open_test.go`).
4. **Un seul process writer par DB** (ADR 0013 dblease + ADR 0016 B-swap) : RO et RW sur
   le même fichier dans deux process = interdit. Pour lire une DB potentiellement tenue
   RW : `OpenReadForQuery` (jamais `OpenReadOnly` forcé). Écritures `sync_meta` : sous
   `AcquirePlayerWriterTimeout`.
5. **shared_social** : écritures via `SharedSocialPersister` + `CHECKPOINT` (ADR 0022 —
   sans CHECKPOINT le WAL peut être perdu).
6. Piège : `CREATE TABLE IF NOT EXISTS` n'ajoute jamais une PK à une table existante →
   `ON CONFLICT` échoue. Player DBs legacy sans contraintes : pattern
   `SELECT-then-UPDATE-or-INSERT`.
7. **Ajout d'un enrichment local** sur `player_match_enrichment` : la recette de
   `internal/persist/doc.go` (huit étapes : migration ALTER, champ pointer dans
   `EnrichmentRow`, if-block dans `enrichmentFields()`, projection dans la vue ; les deux
   tables de stages sont liées par `TestEnrichmentColumnStage_LieALaVueMergeOnRead`) — ADR 0019.

## Règle auth tokens (ADR 0023)

- **Source unique et EXCLUSIVE** : `data/auth/watcher_tokens/{xuid}.json` via
  `*auth.MultiUserTokenStore` (champ `OAuthRefreshToken` par xuid). Depuis la Phase 5
  (2026-08-25), **plus aucun fallback** : ni `sync_meta.oauth_refresh_token` /
  `msal_token_cache`, ni `SPNKR_OAUTH_REFRESH_TOKEN_*`, ni le store mono-user
  `data/auth/watcher_tokens.json` (celui-ci ne porte plus que l'état du watcher RTA :
  access_token + XSTS). Un joueur absent du store n'a pas de token.
- **Chaîne d'échange (ADR 0042)** : jeton d'accès Microsoft -> XBL -> XSTS -> Spartan vit dans
  `xblauth` (brique `halo-api`), qui ne lit ni env ni fichier ni `sync_meta` (client Azure et descripteur de
  titre passés par l'appelant) ; le magasin, la mise en commun et la politique de rafraîchissement restent dans
  `platform/auth`, helper canonique et ratchets inchangés. Cache de jetons par joueur :
  `platform/auth/tokencache`.
- **Mise en commun (ADR 0038)** : un jeton n'entre dans le round-robin public (`PolicyAnyPublic`)
  que si `UserTokens.PoolSharing` porte un accord ; aucune décision = refus. Ne jamais ajouter de
  chemin qui sert le jeton d'un joueur à un autre sans passer par `Pool` (`IsWithheld`).
- **JAMAIS de re-capture de token** pour « réparer » une auth : un refresh token valide se
  rafraîchit ; s'il est mort, diagnostiquer la cause (rotation perdue, mauvais xuid) avant
  tout. `AADSTS70000` = vieille app / RT étranger, pas une raison de re-capturer.
- **Onboarding** : SSO web (`/auth/xbox/callback`) ; avancé : `go run ./cmd/token-capture/ <GT>`
  ou `token-import` (RT sur stdin). Pré-requis : joueur déclaré dans `db_profiles.json`.
- **Cache process** : après rotation externe d'un RT, appeler
  `tokencache.InvalidateCachedPlayerTokens(xuid)` (`platform/auth/tokencache` ; sinon le cache 50 min sert l'ancien chain).
- **Aucune exception legacy** : la migration one-shot du boot a été retirée le 2026-09-13
  (critère tenu en prod depuis le 2026-06-14 : `rt_migrated=0` à chaque boot). Plus aucun
  code ne lit env ni `sync_meta` pour un credential. Garde-rails : `auth/sentinel_test.go`
  (allowlists des guards 2 et 3 VIDES — ce sont des ratchets anti-résurrection),
  `sync/no_legacy_source_used_test.go`. Aucune logique métier dans le package `auth`.
- Helper canonique CLI : `auth.RefreshHaloTokensViaStoreFirst(...)` ; access_token brut :
  `auth.ResolveMSAccessTokenStoreFirst(...)`.

## Multi-titre — title-agnostic (règle transverse)

- Brancher sur **capabilities** (`HasCapability`, `CapabilityMap`, clés fines
  `capabilities.toml`), **jamais** sur `slug == "..."` (ratchet
  `no_slug_comparison_test.go`).
- Libellés/assets/outcomes via `TitleSemanticAdapter` + TOML `config/titles/{slug}/mappings/`
  — jamais de label FR/EN en dur côté Go.
- Dégradation gracieuse : `ErrCapabilityNotSupported` → réponse partielle/503 propre,
  jamais de panic ni de données d'un autre titre.
- Aucun import d'un paquet de titre (`internal/games/<titre>/...`) dans `analysis/`, `service/`
  ni `api/handlers` : ce qui dépend du titre arrive par un port que `api/wire` ou `cmd/` injecte.
  Les gardes lisent les titres sur `internal/games/` (hors `paquetsInterTitres`) : un titre ajouté
  est refusé sans éditer un test (`TestAnalysisImporteAucunPaquetDeTitre`,
  `TestServiceImporteAucunPaquetDeTitre`, `TestHandlersSansMoteurDeSync`).
- Détail : skill `arch-rules` (adapters, PathResolver, TitleRegistry).

## Frontières de couches — garde-rails (plafond 0)

Une règle de couche est tenue par un test, allowlist vide ou datée. Gardes Go dans
`apps/go-api/internal/archlint/` (`frontieres_imports_test.go`, `frontieres_sql_test.go`) :

| Règle | Garde-rail |
|---|---|
| `api/handlers` sans `sync`, `persist` ni paquet de titre ; sans `platform/duckdb` (une panne de lecture se classe par `platform/dbfault`) ; sans type concret de `service` (interfaces de `port/`) | `TestHandlersSansMoteurDeSync`, `TestHandlersSansStockageDuckDB`, `TestHandlersSansTypeConcretDeService` |
| `scheduler/` sans `platform/duckdb` ; `analysis/` sans `database/sql` ni stockage ; `worldenrich` sans `service` | `TestSchedulerSansStockageDuckDB`, `TestAnalysisSansStockage`, `TestWorldenrichSansService` |
| ni SQL ni `database/sql` dans `api/` (racine, `wire/`, `handlers/`, `middleware/`), `service/`, `analysis/`, `progression/`, `scheduler/`, `prestige/` ; aucun type `sql.` dans `port/` | `TestApiSansSQL`, `TestMetierSansSQL`, `TestPortSansTypeSQL` |
| `os.Getenv` / `os.LookupEnv` seulement dans `internal/config`, `cmd/` et l'allowlist datée de données de déploiement | `TestAucuneLectureEnvHorsConfig` |

Où va le code : une lecture SQL vit sous `platform/duckdb/` (`profilerepo`, `worldrepo`, `sqlfrag`
pour les fragments dont le fuseau canonique) ou dans `importstore` (services d'import) et
`cronstore` (tâches de fond du scheduler), derrière un port de `port/` ; une absence de ligne se
rend par `platform/duckdb.NotFound` et se reconnaît par `errors.Is(err, port.ErrNotFound)`
(`domain.ErrRecordNotFound`), jamais par `sql.ErrNoRows` ; `playerresolve` ouvre le PlayerDB d'un
joueur (câblage, que `config` n'importe plus) ; `replaytext` convertit les libellés du rejeu entre
`i18n.Text` et le décodeur ; `api/wire` et la racine `api/` assemblent, sans SQL ni logique métier.

Front (`apps/web`) : `node tools/lint-cross-feature-imports.mjs` (imports entre features, `_shared`
sans dépendance vers une feature, `components/` sans `features/`) ; gardes `*.guard.test.ts` :
`echarts` et `<LazyECharts` seulement sous `components/charts/`
(`chartsImportBoundary`, `lazyEchartsMount`), `fetch` seulement dans `lib/api/` et `lib/desktop/`
(`rawFetch`, liste datée), types de contrat réexportés de `generated.ts`
(`response-types`), aucun `useQuery` dans un `.tsx` de `features/` (`featureTsxNoQuery`), aucun
`toggleSort` local (`noLocalSortToggle`), une seule lecture du bootstrap (`bootstrap`), aucune
feature qui importe `@/routes` (`noRouteImport`).

## i18n — N langues (ADR 0040)

- **Source unique des langues** : `config/locales.toml` (`default`, `fallback`, une entrée
  `[[locale]]` par langue : `code`, `intl`, `halo`, `required`). `node apps/web/scripts/build_i18n_manifests.mjs`
  en tire `lib/i18n/generated/locales.ts` et `internal/i18n/locales_gen.go` (versionnés, tenus par
  un test de fraîcheur). Jamais de liste de langues, de `=== 'fr'` / `== "en"` ni d'étiquette Intl
  en dur : garde-rails web (`lib/i18n/*.guard.test.ts`) et Go (`internal/archlint/`, `no_locale_literal_test.go`
  et `i18n_*_test.go`).
- **Réponses d'API = libellé résolu** dans la langue de la requête (`label`, `name`,
  `description`), jamais une paire `x_fr` / `x_en` ; une réponse localisée porte la locale dans
  sa query key web et dans toute clé de cache serveur. Une valeur réutilisée comme clé de filtre
  ou d'URL reste le nom de la langue par défaut et se sert dans un champ séparé du libellé.
- **Go** : `i18n.Text` (`map[Locale]string`) pour les données, `Pick` / `i18n.FromContext(ctx)`
  pour choisir ; texte composé par le serveur = catalogue `internal/i18n/messages/*.toml`
  (`i18n.Msg`, variables `{nom}`), jamais une chaîne française ou anglaise dans le code.
- **Web** : `normalizeLocale` (`lib/i18n/locale.ts`), `pickText` pour un libellé par langue,
  `intlLocale` / `INTL_TAG` pour `Intl.*`.
- **Base** : une ligne par (identifiant, langue) dans `asset_translations` / `medal_translations`
  (étiquettes Halo de `locales.toml`) et les tables par langue des noms curés ; aucune colonne
  `_fr` / `_en` neuve. Ajouter une langue : `docs/FOUNDATIONS_GUIDE.md` § « Adding a language ».
- Détail : skills `frontend-patterns`, `arch-rules`, `db-schema`.

## Commandes Utiles

```bash
# Backend (depuis la racine)
make go-api-test            # tests Go rapides (domain/analysis/contracttest)
cd apps/go-api && go test ./...                      # suite complète
cd apps/go-api && go test -tags=integration ./...    # inclut les tests persist anti-ART (OBLIGATOIRE avant livraison sync/persist)
make go-api-test-gamefiles  # corpus cartes (paquet himap de la brique images de carte, par chemin d import) + internal/gamefilescorpus (tag `gamefiles`, EXIGE Halo installe, ~6 min)
make go-api-lint            # golangci-lint
make desktop-test           # coquille Rust (apps/desktop) : cargo test contre le faux serveur Go, clippy, fmt
make desktop-installer-quick # installeur de test (moteur seul, zlib, jamais livré) ; affiche la commande pour l'installer par-dessus l'existant
make desktop-refresh        # remplace serveur + front de l'application INSTALLÉE sans installeur (application fermée ; -InstallDir pour une copie)
make gate-push              # filet local avant merge vers main UNIQUEMENT, jamais avant une fusion dans la release (~40 min), pas du tout pour un changement d'affichage seul (circuit court : skill levelup-livraison §0) : ratchet lint Go + typecheck/lint web + baseline de tests (voies briques et DuckDB en parallèle ; GOWORK=off) ; la CI reste le gate d'autorité
powershell -File scripts/disk-hygiene.ps1                  # disque : simulation (caches Go dédiés, dossiers de session, C:\t ; jamais un dossier qui contient un dépôt ou worktree git) ; -Apply supprime
powershell -File scripts/disk-hygiene.ps1 -Lot <lot> -Apply # clôture de lot : supprime go-build-<lot> / golangci-<lot> (convention : skill plan-execution §5)

# Briques (dépôts dédiés ; détail : docs/COMMANDS.md § « Développer une brique »)
bash scripts/briques-workspace.sh ../<clone-de-brique>     # engendre levelup-briques.work (LOCAL, jamais versionné) ; puis GOWORK="$PWD/levelup-briques.work"
cd apps/go-api && go get github.com/JGtm/<brique>@vX.Y.Z && make tidy   # monter le require après le tag posé sur le dépôt dédié

# Frontend
make check-types            # tsc
make test-web               # vitest
make generate-types         # openapi.yaml -> apps/web/src/lib/api/generated.ts

# Dev servers
make dev                    # go-api (air) + vite
# Redémarrage du serveur air local : Start-Process détaché, puis vérifier le port 8000

# Requêtes DuckDB ad hoc (pas de Python). CLI duckdb en version 1.5.6, la même que la
# bibliothèque embarquée par le serveur ; une CLI plus récente ne doit jamais ouvrir une base en écriture.
duckdb data/titles/halo_infinite/warehouse/metadata.duckdb "SELECT ..."
go run apps/go-api/cmd/inspect_bp/main.go            # outil Go (CGO : gcc msys64)

# CLI principal
go run ./apps/go-api/cmd/levelup --help              # sync, backfill, diag
```

**Tag `gamefiles` (2026-09-05)** : les 34 `*_gamefiles_test.go` du paquet `himap` de la brique des cartes lisent
l'installation locale de Halo Infinite et coûtent des dizaines de minutes
(`TestBalayageCoquille` seul : 203 s pour 26 cartes ; 1 246 s avant le passage du lecteur
 de modules en projection mémoire le 2026-09-05). Ils sont derrière
`//go:build gamefiles` — sans quoi le `go test` du paquet ne terminait jamais sur un
poste où le jeu est installé, alors que la CI (pas de jeu → `t.Skip`) restait verte. Un test
qui ouvre le jeu se nomme `*_gamefiles_test.go` ET porte le tag : garde-rails dans
`internal/archlint/gamefiles_tag_test.go` (ratchet sur tout l'espace de travail Go, 2026-09-06 ; remplace l'ancien `corpus_tag_test.go` de la brique).

Référence complète des commandes : `docs/COMMANDS.md`. Déploiement : `docs/RUNBOOK_GO_LIVE*`
— **push sur `main` = déploiement prod automatique** : prévenir l'utilisateur avant.

## Règles

1. **Répondre en français.** UI : FR sans anglicismes (« série » pas « streak »,
   « Taux de victoire » pas « WR ») ; toute string UI dans CHAQUE langue de
   `config/locales.toml` (fr et en obligatoires ; une langue listée est complète ou refusée par le
   build) : manifests web `lib/i18n/manifests/*.toml` et dictionnaires de feature typés
   `Record<Locale, T>` (parité par typage). Section « i18n » ci-dessus.
2. **Go/TS, plus Rust limité à `apps/desktop/`.** Pas de nouveau Python, pas de SQLite, pas de
   Pandas/Polars (morts avec la migration). Le Rust n'existe que dans la coquille Tauri
   (`apps/desktop/src-tauri`) et n'y porte aucune logique métier : tout ce qui se décide est décidé
   par le serveur Go (ADR 0045 D-18).
3. **Logging Go** : `slog.InfoContext/ErrorContext(ctx, "...", "err", err)` structuré.
   Jamais `fmt.Println`/`log.Printf`. Jamais d'erreur avalée en silence : logger AVANT
   toute dégradation best-effort.
4. **Pas d'emojis dans les fichiers versionnés.**
5. **Seuils** : fichier ≤ 500 L, fonction ≤ 80 L, ≤ 5 paramètres, complexité ≤ 12.
   Au-delà : extraire (mixins/sous-fichiers/sous-fonctions) ou exemption justifiée par
   commentaire. Dette existante gelée par baseline lint — ne pas l'accroître.
6. **≤ 2 copies d'un même pattern** : à la 3e, centraliser dans un helper ET ajouter un
   garde-rail (test grep) qui interdit l'ancien littéral — une factorisation sans
   garde-rail re-diverge (leçon : prédicat bot passé de 8 à 36 copies après
   centralisation).
7. **0 code mort** : ce qu'on débranche du routing/des callers, on le supprime avec ses
   tests et imports. Pas de « au cas où » — git garde l'historique.
8. **Timezone canonique** : `COALESCE(x.start_time_utc, x.start_time AT TIME ZONE 'UTC')`
   via le fragment SQL partagé — jamais `start_time` brut dans un filtre/tri temporel.
9. **KDA/KDR (ADR 0006)** : KDA n'est JAMAIS le quotient. Per-match = valeur API native ;
   agrégat = `((frags + assists/3) − morts) / nb_matchs`. KDR = frags/morts, distinct.
   Réutiliser les KPI dérivés existants, ne pas recalculer ad hoc.
10. **Ratings** : lecteurs → vues `_latest` uniquement (règle ART n°2). LUSR : v2 seul
    (ADR 0024) ; la v1 est SUPPRIMÉE (code, tests, interrupteurs `LEVELUP_LUSR_*`, aperçu
    `--lusr --dry-run`). Rejeu complet : `RecomputeLUSRCanonicalWithAccess` (calcul en
    mémoire sous des lectures bornées, états écrits en une rafale courte de l'écrivain partagé) ou `…ForPlayer` (handle déjà tenu) ; les 8
    composantes (`lusr_component_history`) sont écrites par la v2, les matchs `is_excluded`
    n'entrent pas dans la note.
11. **Feature flags** : pas de flag qui laisse une feature OFF « pour plus tard » —
    corriger la cause et livrer actif. Tout kill-switch porte en commentaire : date du
    basculement de défaut + date cible de retrait + critère mesurable (modèle :
    `scheduler/auto_sync_convergence.go`). Une variable d'environnement se lit UNE fois,
    dans `internal/config`.
12. **Couleurs web** : aucune valeur hex ni classe Tailwind couleur dans `features/` /
    `components/` — tokens sémantiques uniquement (skill `color-tokens`).
13. **Tableaux interactifs** : TanStack Table (tri : `lib/table/useColumnSort`). **Query keys** :
    `lib/query/keys.ts`, jamais inline ni dérivées sur place ; **bootstrap** : `lib/query/bootstrap.ts`.
    **Graphes** : `components/charts/` seul importe `echarts`. **Routes** : file-based, ne jamais éditer `routeTree.gen.ts`.
14. **Vérifier l'existant avant d'implémenter** : `internal/analysis/` + skill
    `go-features` + grep des exports. Beaucoup d'algos existent déjà.
15. **docs/FR — politique** : guides majeurs (`FOUNDATIONS_GUIDE`, `COMMANDS`,
    `SYNC_GUIDE`, `ARCHITECTURE_V6`) = bilingues, toute modif EN inclut la MAJ FR dans le
    même PR. **ADRs et runbooks = EN-only** (pas de traduction à créer ni maintenir).
16. **Git** : jamais `git stash` (commit WIP à la place) ; demander avant tout commit ;
    jamais travailler sur `main` ; ne pas changer de branche si un travail est en cours.
17. **Commentaires** : le code porte le contrat (ce que fait la déclaration, ses invariants,
    pourquoi) ; l'histoire (mesures datées, lots, comptes du jour) va dans l'ADR, la chronique
    ou le journal. S'applique au code neuf et à toute affirmation fausse rencontrée, pas de
    réécriture de masse. Détail : skill `arch-rules`.
18. **Une donnée que LevelUp calcule et sert, ou persiste, a un lecteur.** Un champ de réponse
    d'API ou d'un fichier dérivé produit par LevelUp a un lecteur de production. Les champs du
    document de rejeu produits par le décodeur n'entrent pas dans cette règle : le décodeur est un
    projet public, un champ que LevelUp ne lit pas y est légitime.
19. **Décodeur : une montée par version de LevelUp.** La régénération du parc des rejeux se
    lance une fois, à la publication de la version, pas à chaque montée intermédiaire. Avec un dossier partagé
    (`replay_artifacts_dir`), les rejeux se rangent par empreinte des couches du décodeur : cette régénération unique
    sert tous les serveurs qui partagent le dossier, et les autres empreintes se retirent par `levelup replay prune`
    (geste de l'utilisateur, simulation par défaut ; une empreinte plus récente que celle du serveur n'est supprimée
    qu'avec `--include-newer`).

## Diagnostic de revue de code — anti-patterns interdits

1. **Dead code museum** — conserver du code mort « au cas où » (le pire : avec des tests
   verts qui entretiennent l'illusion).
2. **Compatibility guard forever** — flag/branche legacy sans date d'expiration.
3. **God file / god function** — > 500 L / > 80 L mêlant des responsabilités.
4. **Copy-paste config** — même littéral en 3+ endroits → constante + garde-rail.
5. **Bare connect** — ouverture DuckDB hors provider/lease (viole le modèle mono-process).
6. **Magic number** — `outcome == 2` → constante/enum ; seuils nommés.
7. **Logique métier dans un handler HTTP ou un composant React** — extraire
   (service/analysis côté Go ; hook/`*_logic.ts` côté web).
8. **Factorisation abandonnée** — créer le helper canonique sans migrer les copies ni
   poser le garde-rail (la dette re-croît).
9. **Doc inversée** — commentaire qui décrit l'ancien défaut d'un flag ; la doc d'un
   kill-switch se met à jour dans le commit qui bascule le défaut.
10. **Swallowed error** — `_ = f()` / `continue` sur erreur sans log ni compteur.

## Stratégie de branches Git

### Règle fondamentale : 1 tâche = 1 branche, N commits

```
# Correct — phases séquentielles = commits sur une branche
git checkout -b refactor/cleanup-all
git commit -m "refactor(phase1): ..."
git commit -m "refactor(phase2): ..."

# Interdit — une branche par phase séquentielle (oblige rebase/merge manuels)
```

1. Vérifier la branche courante avant de committer : `git branch --show-current`
2. **JAMAIS travailler sur `main`** — aucune exception (push main = deploy prod auto)
3. Nouvelle feature/fix → nouvelle branche depuis la branche appropriée
4. Ne jamais changer de branche si un travail différent est en cours — informer l'utilisateur
5. Pas de nom fourni → en proposer un avant de créer
6. Entre sessions : `git log --oneline -10` pour reprendre au bon endroit
7. Plusieurs branches uniquement pour des tâches réellement indépendantes/parallèles
8. **Merge vers `main` = squash merge uniquement** (imposé par GitHub : seul « Squash and
   merge » est activé). Une branche = un commit sur `main` ; le titre du squash suit
   Conventional Commits et résume la tâche. Branche supprimée après merge. Ne jamais
   faire de `git merge` local vers `main`.

## Décisions architecturales (ADRs) — `docs/adr/`

- `0001` charts ECharts · `0002` canonical PlayerMatchRow · `0003` i18n manifests + lint ·
  `0004` narrative engine · `0005` Prestige activation phasée · `0006` indicateurs
  canoniques KDA/KDR/WinRate/Accuracy + unité 0..1 · `0007` migration canonical big-bang ·
  `0008` isolation par chemin FS + xuid global · `0009` monitoring expvar ·
  `0010` binning serveur · `0011` frontière canonical vs semantic vs asset-URL adapters ·
  `0012` extraction adapters Halo-only (`internal/games/halo_infinite/`) ·
  `0013` LeasedWriter/dblease (un seul writer RW) · `0014` progression V2 Ascension ·
  `0015` PlayerProfile V1 partiel · `0016` SharedDBProvider B-swap RO↔RW ·
  `0017`/`0018` CLOSED (supersedés par 0019) · `0019` **Collect→Persist anti-ART** ·
  `0020` coach→pont Prestige · `0021` recovery WAL shared_social ·
  `0022` shared_social Collect→Persist · `0023` **tokens source unique** ·
  `0024` LUSR v2 TrueSkill2 · `0025` refactor title-agnostic (master :
  `.ai/archive/V7/PLAN_TITLE_AGNOSTIC_REFACTORING.md`) · `0026` **append-only ART eradication**
  (+ vues `_latest`) · `0027` sync pipeline V2 cycle orchestrator ·
  `0028` template synthesis coach · `0029` ownership joueur multi-user ·
  `0030` **persist write aggregates** (durcissement compile-time anti-ART : batch opaque,
  allowlist datée `OpenReadWrite`, garde-rail lecture `_latest`) · `0031` frontière source
  de données par titre (mutualisation HTTP `platform/httpx`, `TitleSyncRunner` ; amende 0027) ·
  `0032` **score des modes à manches** (table mesurée `regulation.toml [rounds_decide]` +
  `analysis.ReadTeamScore` : sur ces modes le score en points peut donner la victoire au
  perdant — afficher les manches) · `0033` **population escouade, un seul compte**
  (appartenance d'un match à la session d'une composition indépendante de la présence à la
  fin — quitter un match n'est pas quitter la session ; `composition_sessions[].match_count`
  seule source d'un compte de session, `/filters/resolve` en repli de chargement seulement ;
  2 ratchets) · `0034` **décodeur de film** (profil immuable par build ; cinq couches
  `source`→`profile`→`grammar`→`facts`→`replay`, les quatre premières sous `internal/` du dépôt du décodeur (`halo-infinite-film-decoder`),
  fermées par le compilateur ; hors du module du décodeur, on passe par sa façade `decfilm`, dont la
  surface est tenue par `archlint/film_facade_surface_test.go` (les plafonds de symboles et
  d'identifiants `replay.X` se lisent dans ce test ; réduction non retenue, V25) ;
  porte unique aux octets ; build inconnu = erreur typée + film mis de côté + compteur ; une
  révision par couche, empreinte insensible aux commentaires ; faits PERSISTÉS, la
  publication rejoue depuis eux quand ils sont frais ; équipe = le film seul ; replis
  nommés, comptés, retirés (D-10) ; état courant court dans l'ADR, historique M2-M4 dans
  `docs/adr/0034-annex-history.md`) ·
  `0035` **annuaire des joueurs** (xuid = clé d'identité unique ; port `PlayerDirectory` ;
  aucun sync ni suivi sans profil suivi ; `Onboard` seul chemin de création ; verrou décidé
  en un point, défauts sûrs en mode appliqué ; purge sans toucher la base partagée) ·
  `0036` **lectures par périmètre** (ni `v_gamertag_lookup` ni fenêtre `_latest` non bornée dans
  une lecture de page ; un chargement par requête ; cache invalidé au sync ; sync stationnaire sans
  écrivain ; sections de durée ; bornes DuckDB lues à l'ouverture — 7 invariants à garde-rail nommé) ·
  `0037` **représentation intermédiaire du film** (la marche de production devient la lecture unique de
  la grammaire : structure typée à étendues en bits, deux phases images-clés puis trames, une seule table
  d'entités, fermeture refusée distincte de la queue opaque, récupération marquée ; types dans
  `grammar/lecture`, que ni `replay` ni `decfilm` n'importent ; amende 0034 D-1, D-2, D-6, D-7, D-10) ·
  `0038` **mise en commun des jetons = opt-in par joueur** (un jeton n'entre dans le round-robin public que sur un
  consentement enregistré dans son fichier de jetons ; sans décision il ne sert que son propriétaire ; `levelup pool-sharing`) ·
  `0039` **résumés par match du journal des morts** (agrégat décomposable par match = calculé une fois,
  écrit dans la transaction de sa passe par `insertKillSummaryRows` ; S0 tête / S1 paires et armes / S2
  assistances, vues `_latest` décidées par la tête ; lecteurs de requête interdits sur le journal brut hors
  allowlist datée de lecteurs ligne à ligne ; jauge « sans tête » = porte de release) ·
  `0040` **i18n à N langues** (source unique `config/locales.toml` → `lib/i18n/generated/locales.ts` +
  `internal/i18n/locales_gen.go` ; un `normalizeLocale` / `i18n.Parse` par côté, jamais de repli binaire
  fr/en ; le serveur renvoie le libellé résolu ; langue complète ou refusée, repli `en` admis pour les
  noms de jeu seulement ; compteurs gelés à garde-rail ; amende 0003). ·
  `0041` **briques Go = modules à part** (une brique = un module, paquets au premier niveau ; critère
  d'autonomie = `go list -deps` sans `levelup/go-api` ; table `archlint/briques_imports_test.go` ; aucun fichier
  extrait du jeu dans une brique ; modules au rang `film` → `himap` → `gamefiles`, plus `haloapi` qui n'importe
  aucune brique ; le décodeur de film garde ses empreintes de couche par un cadre historique ; amendé le
  2026-11-12 : les briques vivent dans leurs dépôts dédiés, `libs/` et `go.work` ont quitté ce dépôt, `./...` de
  `apps/go-api` ne couvre que LevelUp, un espace de travail LOCAL non versionné `levelup-briques.work` désigné par
  `GOWORK` sert au développement) ·
  `0042` **API Halo : protocole et exploitation** (paquets `xblauth`, `infinite`, `halo5` et
  `xboxlive` de la brique `halo-api`, sans état ni politique ni import de LevelUp hors d'eux ; tout est passé :
  `Doer` gardé par surface `netguard` et consulté avant le limiteur, `Retry` en valeur — trois politiques
  conservées —, `Endpoints`, `ClientAzure`, `Descriptor`, jetons et langue en paramètres ; octets de film
  COMPRESSÉS, `filmfetch` décompresse ; conversions DTO -> domaine dans `games/halo_infinite/haloadapter` et `games/halo_5` ;
  ligne `haloapi` de `archlint/briques_imports_test.go` (brique `halo-api` depuis le 2026-11-01, avec
  `halo5`, `xboxlive`, et les services UGC cartes et fichiers GameCMS dans `infinite`) ; amende 0031 D-1,
  précise 0023) ·
  `0043` **publication des briques** (quatre modules publiables, `halo-infinite-files-reader`, `halo-infinite-map-images`,
  `halo-infinite-film-decoder` et `halo-api` (`github.com/JGtm/<dépôt>`), d'abord depuis le dépôt unique (`libs/`), depuis la bascule du
  2026-11-12 depuis leurs seuls dépôts dédiés, que LevelUp exige aux versions de `apps/go-api/go.mod` (`halo-api` retire `v0.1.0` et `v1.0.0`) ; une nouvelle version = un tag sur le dépôt dédié, posé par l'utilisateur seul,
  puis une montée du `require` dans `apps/go-api/go.mod` ; pseudo-version permise sur une branche de travail, tag obligatoire avant `main` (amendement du 2026-11-13 : premier usage, ADR 0048) ;
  `v1.0.0` depuis le 2026-11-09 (promesse de compatibilité semver, changement cassant = `/v2`), un numéro par module ; un README modèle unique par brique, exemple compilé
  par `example_test.go` ; licences : `gamefiles` GPL-3.0 à cause de `ooz`, `himap`, `film` et `haloapi` AGPL-3.0 ;
  critère de séparation en dépôt : contributeur externe, ou cadence indépendante, ou CI qui pèse, décision finale de
  l'utilisateur exécutée ensemble pour les quatre (dépôt du décodeur : `JGtm/halo-infinite-film-decoder`) ; `haloapitest` public ; l'exploitation reste dans LevelUp ; amende 0041 et 0042) ·
  `0044` **profil de déploiement** (un seul concept `Deployment` : `hosted`, `desktop`, `demo`, `dev`, résolu UNE fois
  dans `internal/config` ; `AuthMode`, hôte d'écoute et capacités fines DÉRIVÉS, jamais posés à la main ; consommateurs
  branchés sur les capacités de `/bootstrap`, jamais sur le profil ; tâches de fond déclarées par profil ; ratchet :
  aucune nouvelle lecture de `.DemoMode` / `.AuthMode` / `LEVELUP_ENV` hors du résolveur) ·
  `0045` **mode desktop et contrat coquille ↔ serveur** (Tauri 2, Windows seul, autonome ; serveur Go en sidecar lancé
  `-mode desktop -arret-sur-stdin`, événements stdout `listening` / `ready` / `failed` / `stopping` / `stopped`, arrêt
  par EOF stdin ou `POST /api/v1/internal/shutdown` secret, arrêt propre = `arrêt: terminé clean=true` ET aucun WAL ;
  `/desktop/enter?secret=` pose le cookie suffixé par le port, `/health` seule route ouverte ; port stable mémorisé,
  verrou d'instance, jetons chiffrés DPAPI derrière le port `TokenCipher` (amende 0023), archive des films par défaut,
  updater signé par sa propre clé sans signature de code, ffmpeg livré, Rust limité à `apps/desktop` ; amende 0008 :
  trois racines `ResourcesRoot` / `DataRoot` / `LogsRoot`) ·
  `0046` **identité des médias et réconciliation avec le disque** (identité = empreinte du contenu, chemin = attribut ;
  `status='missing'` et `deleted` distincts ; relocalisation par empreinte ou changement de format seulement ; likes
  transférés par INSERT ; garde-fous de marquage en masse ; suppression depuis l'app avec Corbeille, jamais de suppression
  définitive sur échec de la Corbeille ; `file_stem` figé ; capacité `KeepMediaSources` sur le bureau) ·
  `0047` **révision des formules de notation et rejeu au démarrage** (deux constantes de révision dans `sync/skill` ;
  une valeur par joueur dans `sync_meta`, comparée sur « différent » ; rien n'est noté avant un recalcul réussi ; rejeu
  au démarrage joueur par joueur ; garde-rail par empreinte des paramètres, qui ne voit pas un changement de logique sans
  changement de nombre : la révision se change alors à la main ; échec partiel = pas de révision rangée) ·
  `0048` **fonds de carte tenus par le maillage de navigation** (même décodeur pour le natif, module `any`, et le Forge,
  `navmesh.blob` ; le fond riche reste la base, le maillage cadre par rognage et arbitre par la référence de sol ; plan des
  murs sous deux formes tirées du même maillage : l'image `<clé>.plan.webp`, fond « Plan » et défaut, et le vecteur `plan`
  du sidecar, que le serveur ne sert plus depuis le 2026-12-06 faute de lecteur (chaque fond ne garde que ce qui lui est propre) ; orientation par quarts de tour horaires dans la projection
  unique, par carte, partagée par le rejeu, la Tactique et « Occupation du terrain » ; carte sans maillage = dégradation
  nommée, chaîne historique, pas de plan ; maillage secondaire ignoré et compté ; `-plan-seul` ajoute le plan sans recuire ;
  `internal/mapfondsidecar` seul lecteur et écrivain du sidecar complet) ·
  `0049` **fond Relief et coupe par étage** (troisième fond de carte, le Plan restant le défaut : hauteur du dessus par
  pixel, drapeaux, étages, sols du maillage et traits calculés UNE fois à la cuisson par la brique
  `halo-infinite-map-images` v1.4.0, teintés, ombrés, coupés et dessinés par le navigateur dans un Web Worker ; fichiers
  `<clé>.relief.webp` et `<clé>.relief.json.gz`, JAMAIS `.json`, que l'index des fonds du décodeur prendrait pour un
  sidecar ; `mapfond-build --relief-seul` projette dans le calage PUBLIÉ du sidecar et n'y ajoute que `reliefImage` et
  `reliefData` ; dessus relevé au sol praticable du maillage, sol sans géométrie tiré du maillage ; coupe par étage dans
  les trois vues 2D, avec suivi de l'étage du joueur ouvert dans le rejeu ; relief périmé (calage différent) = relief
  absent, repli sur le Plan ; une teinte par palette d'accessibilité ; cerne deux tons des marqueurs ; étages en rangs,
  unités du jeu d'environ 3 m ; lumière en haut à gauche de l'écran ; maillage de Live Fire lu dans le module partagé,
  frontière et eau partagées non appliquées ; crédit OpenSpartan Cartographer, Den, MIT ; amende 0048 D-3, D-4, D-5 et
  D-8) ·
  `0050` **coup d'envoi du match : une résolution, une écriture** (`timeline.ResolveKickoff` seul point de décision,
  ordre fixe `film` (coup d'envoi publié par le rejeu, tel quel) > `api` (estimation par les arrivées, un appel) > inconnu ;
  source rangée dans `match_registry.real_start_source` ; temps de jeu recalculé sur ce coup d'envoi ; hors des insertions
  de la synchronisation, seul `persist.KickoffPersister` écrit coup d'envoi, source et temps de jeu (garde-rail
  `archlint/kickoff_write_guard_test.go`) ; rattrapage unique `sync/kickoff.Backfill`, au démarrage quand la révision
  `kickoff_revision` du `sync_meta` partagé diffère de `timeline.KickoffRev` (avant le rejeu des notes) ou par
  `levelup backfill-kickoff [--dry-run]` ; `t0_quality` et `film_match_start_ms` sans écrivain ni lecteur, restées en base) ·
  `0051` **intégration du rejeu 3D** (la scène du contributeur, module `github.com/llampwall/infinite-theater-3d`, exigée par
  `replace` vers le fork public PERMANENT `JGtm/installation-08` (« Hindsight ») à un tag de sa branche `integration/hindsight`
  (D-22 : on fusionne SES versions chez nous, jamais l'inverse ; outil de veille et test de contrat dans le fork) ; ce n'est pas une brique de l'ADR 0043 ; compilée seulement avec l'étiquette `-tags=scene3d`, posée
  par les builds du serveur de bureau, jamais par le serveur hébergé, bouchon `ErrUnavailable` sans elle ; `internal/scene3d`
  seul paquet qui l'importe, fichiers étiquetés, tenu par `archlint.TestSceneImporteSeulementParSonAdaptateur` à liste vide ;
  première lecture du jeu par le serveur en production, chemin tiré du réglage et jamais de l'environnement ; dossier des
  fichiers 3D choisi par le joueur ; `IT3D_EKUR_DIR` lue par la scène seule ; crédit du contributeur, clause 7(b) ;
  amendement du 2026-11-30 : onglet Tâches `/admin/tasks` (routes `desktop/replay-3d/jobs/*`), dossier 3D commun à deux serveurs
  (présence et dernière ouverture sous `.verrous/`, verrous de construction tenus par la scène sous `<data>/locks` depuis le 2026-12-10, file et index sous `<Data>/replay3d-state/`, tampon de format jamais
  descendu, dernière ouverture commune `levelup-opened/`, commande `levelup replay3d move`); amendement du 2026-12-08 : images « Vue 3D » publiées avec les fonds, libellé « Satellite » ; amendement du 2026-12-10 : la scène est appelée dans le serveur de bureau (`internal/hostserver` du fork), décodeur publié sans copie, réseau = client HTTP + identifiants prêtés par LevelUp avec la garde `netguard` dans le `Transport`, verrous et révision de cache à la scène, `ErrGameNotFound` typé) ·
  `0052` **temps forts : détection et clips** (détecteur pur `analysis/highlights`, un fichier par match à côté de l'artefact
  de rejeu, aucune écriture en base ; signaux à poids en quatre paliers, regroupement des actes par valeur, fusion des moments
  proches, 5 moments par joueur sans remplissage ; score non fiable = aucune lecture de score ; `highlights.Revision` rangée
  dans le fichier, rattrapage au démarrage ; fenêtre de clip de 8 à 20 s ; file des clips d'un rendu à la fois, groupée par
  match, clip = média de la bibliothèque (ADR 0046) ; supprimer un clip écarte son moment par un vote « nul » append-only,
  rendu à la liste si un clip vivant le porte ; capacité `RenderClips` du bureau seul, aucune route de clips en démo ; limites
  nommées : bombe, crâne, véhicules, table des médailles sans empreinte ; idée venue de csstat, créditée) ·
  `0053` **Ascension : profil par dimensions, coach à cibles atteignables, objectifs d'escouade** (six dimensions de mesures
  de `analysis/playerdims`, chacune classée par son rang en pourcentage parmi les joueurs humains des mêmes matchs,
  calculé à la lecture, aucune table ; fenêtres 30 j / 90 j / saison / 12 mois, 30 matchs au moins sinon élargie à 50 ;
  mesure nouvelle servie seulement avec un verdict de validité favorable, `levelup ascension-validity` sur une copie ;
  une suggestion du coach n'est émise que si sa cible a été atteinte 3 à 12 fois sur les 20 dernières unités, cibles
  « au moins » seulement ; objectif d'escouade réussi quand tous les INSCRITS ont atteint la cible, crédité une seule fois
  par membre, portée des cumulatifs jugée par session commune, évaluation qui écrit après la synchronisation d'un membre,
  lecture sans écriture ; bonus de série crédité dans un événement `streak` séparé ; Parcours = union en lecture seule ;
  `progression/profile` et `GET .../profile` supprimés ; amende 0014, 0015, 0020).

READMEs catalogues : `apps/go-api/internal/analysis/{temporal,breakdown,narrative}/README.md`,
`apps/web/src/components/charts/README.md` (wrappers ECharts).

## Serveurs MCP disponibles

**duckdb** — SQL direct sur les données :
```sql
ATTACH 'data/titles/halo_infinite/warehouse/metadata.duckdb' AS meta (READ_ONLY);
```
Attention au modèle mono-process : ne jamais ouvrir en RW une DB que le serveur tient.

**browser** — tester l'app visuellement (dev local sur :8000 / vite).
