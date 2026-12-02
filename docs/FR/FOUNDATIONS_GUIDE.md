# Guide des fondations

> Guide d'onboarding pour tout dev qui doit écrire un nouveau service de page ou un chart dans cette codebase.
>
> Temps de lecture : ~15 min. Après la lecture, tu dois être capable d'ajouter une nouvelle page qui consomme les données Halo, rend des charts ECharts, et respecte les contrats multi-titres + i18n — sans réinventer les couches existantes.

---

## 1. Pourquoi ce guide existe

La migration Go + React de LevelUp repose sur **quatre fondations transverses** consommées par chaque service de page :

| # | Fondation | Source de vérité | Rôle |
|---|---|---|---|
| 1 | **Types canoniques** | `apps/go-api/internal/games/canonical/` | Shapes title-agnostiques pour la donnée entre couches |
| 2 | **Pattern adapter** | `apps/go-api/internal/games/adapter.go` | 2 interfaces (`TitleDataAdapter` + `TitleSemanticAdapter`) — séparation données vs libellés |
| 3 | **Manifests TOML i18n** | `apps/web/src/lib/i18n/manifests/*.toml` | Source unique pour toutes les strings UI (une entrée par langue de `config/locales.toml`) |
| 4 | **Wrappers ECharts** | `apps/web/src/components/charts/*.tsx` | Composants charts client-side réutilisables |

Ces fondations ont été figées en Phase 0 du `.ai/V7/PLAN_META_FOUNDATIONS_GO.md` et validées sur 8 migrations de pages (Phases 1–3). Elles sont stables. **Ne les réinvente pas.**

---

## 2. Architecture en couches (côté Go)

```
apps/go-api/internal/
├── api/handlers/   ← HTTP : decode requête, appelle service via port, encode JSON
├── api/middleware/ ← cross-cutting : auth, CSRF, slog, TitleExtractor
├── port/           ← interfaces : *Service, Repository… (découplage handler ↔ service)
├── service/        ← orchestration : combine repo + analysis → réponse
├── domain/         ← types purs : structs, enums (zéro DB, zéro HTTP)
├── analysis/       ← algorithmes purs : fonctions stateless
├── games/          ← cœur multi-titres : types canoniques + adapters
├── platform/duckdb/← infrastructure : implémente port.Repository
├── config/         ← config + feature flags
└── ops/            ← backup, restore, diagnose (hors chemin HTTP)
```

**Règle générale** :

- Une fonction qui fait un calcul → `analysis/`.
- Un type partagé entre couches → `domain/` (ou `games/canonical/` si cross-titres).
- Une fonction qui combine DB + algo → `service/`.
- Une fonction qui décode HTTP → appelle service → encode JSON → `api/handlers/`.
- Une requête SQL → `platform/duckdb/`.

Pour l'ensemble des règles, voir le skill `arch-rules` dans `.claude/skills/arch-rules/SKILL.md`.

---

## 3. Les quatre fondations en détail

### 3.1 Types canoniques

Définis dans `apps/go-api/internal/games/canonical/`. N'ajoute pas de champs title-specific ici.

Types principaux (non exhaustif) :

```go
canonical.MatchSummary        // lignes liste/historique
canonical.MatchDetail         // page détail d'un match
canonical.MatchParticipant    // ligne scoreboard
canonical.PlayerStats         // stats agrégées
canonical.PlayerIdentity      // XUID + gamertag + emblème
canonical.CareerSnapshot      // rang + progression XP
canonical.AssetReference      // mode/map/playlist localisé
canonical.Outcome             // enum : Win / Loss / Tie / DNF
canonical.MatchType           // enum : Ranked / Social / Custom / Firefight
```

Les constantes **FieldKey** (`canonical/fields.go`) nomment les champs de données qui référencent les libellés TOML dans `config/titles/{slug}/mappings/fields.toml`. Exemple : `kills`, `deaths`, `accuracy`, `kda`, `kdr`, `team_mmr`.

Pour le catalogue complet, voir le skill `canonical-types`.

### 3.2 Pattern adapter (multi-titres)

Deux interfaces séparées par responsabilité unique :

```go
// TitleDataAdapter — charge les données canoniques depuis la DuckDB title-specific
type TitleDataAdapter interface {
    LoadMatchDetail(ctx, string) (*canonical.MatchDetail, error)
    LoadPlayerStats(ctx, string, StatsScope) (*canonical.PlayerStats, error)
    // ...
}

// TitleSemanticAdapter — expose libellés + assets + outcomes (TOML read-only)
type TitleSemanticAdapter interface {
    Fields() *mappings.FieldMappingSet
    Assets() *mappings.AssetMappingSet
    Outcomes() *mappings.OutcomeMappingSet
}
```

Injecte-les dans ton service via le `Resolver` :

```go
type MyService struct {
    data     games.TitleDataAdapter
    semantic games.TitleSemanticAdapter
}

func (s *MyService) GetPage(ctx context.Context) (*domain.MyPage, error) {
    stats, err := s.data.LoadPlayerStats(ctx, xuid, canonical.StatsScope{})
    if errors.Is(err, games.ErrCapabilityNotSupported) {
        // dégradation gracieuse — réponse partielle, jamais panic
        return &domain.MyPage{HasData: false}, nil
    }
    // ...
}
```

Pour les fichiers TOML (`fields.toml`, `assets.toml`, `outcomes.toml`), voir l'ADR 0002 + skill `arch-rules`.

### 3.3 Manifests TOML i18n

Toutes les strings UI dans `apps/web/src/features/**` et `apps/web/src/components/**` viennent des manifests dans `apps/web/src/lib/i18n/manifests/`. Une feuille porte une entrée par langue listée dans `config/locales.toml` (`fr` et `en` aujourd'hui ; pour en ajouter une, voir 3.5).

**Workflow** :

1. Ajouter la clé dans le manifest concerné (par ex. `home.toml`) :

   ```toml
   [home.foo.bar]
   fr = "Bonjour {name}"
   en = "Hello {name}"
   ```

2. Régénérer le module TS :

   ```bash
   node apps/web/scripts/build_i18n_manifests.mjs
   ```

   Produit `apps/web/src/lib/i18n/generated/home.ts` avec la const `homeManifest` + le type `HomeManifestKey`.

3. Consommer dans ton composant :

   ```tsx
   import { formatMessage } from '@/lib/i18n/format'
   import { homeManifest } from '@/lib/i18n/generated/home'
   import { useAppShellStore } from '@/stores/appShellStore'

   const locale = useAppShellStore((s) => s.locale)
   const text = formatMessage(homeManifest, 'home.foo.bar', locale, { name: 'World' })
   ```

**ICU MessageFormat** est supporté pour les pluriels + interpolation : `{n, plural, one {# match} other {# matchs}}`.

**Lint** : `npm run lint` échoue sur les strings JSX hardcodées dans `features/` ou `components/`. `node tools/lint-no-hardcoded-fields.mjs` tourne dans le hook **pre-push** lefthook (`lefthook.yml`) et détecte les collisions de libellés avec `fields.toml`.

Pour les règles + allow-list, voir l'ADR 0003.

### 3.4 Wrappers ECharts

11 wrappers réutilisables (9 dans `apps/web/src/components/charts/`, 2 page-specific dans `features/timeseries/`) :

| Wrapper | Cas d'usage |
|---|---|
| `<TimeseriesLineChart>` | lignes multi-séries time / category / value |
| `<BarStackedChart>` | barres empilées (outcomes, components) |
| `<BarGroupedChart>` | barres côte-à-côte (filtré vs total) |
| `<HistogramChart>` | distribution buckets |
| `<ScatterChart>` | scatter multi-séries (corrélations) |
| `<DonutChart>` | pie/donut avec slice colors sémantiques |
| `<Heatmap2DChart>` | heatmap 2D avec palette sequential ou divergent |
| `<RadarChart>` | radar 6 axes N séries (narrative engine) |
| `<OutcomeSequenceTape>` | bande narrative RLE des outcomes récents |
| `<TimeseriesCombatYield>` | OC + DR avec markLines de référence p80 |
| `<TimeseriesKdaBars>` | bars K + bars D + line K/D ratio (dual yAxis) |

**Sandbox visuel** : `npm run dev` puis va sur `/lab/charts` pour des samples des 11.

**Pattern** :

```tsx
import { HistogramChart } from '@/components/charts/HistogramChart'
import { distributionBucketsToSeries } from '@/features/timeseries/seriesAdapters'

<HistogramChart
  series={distributionBucketsToSeries(buckets, { key: 'demo', name: 'KD' })}
  colorToken="perf-tier-2"
  xAxisLabel={t('timeseries.distributions.kda_axis_x')}
  height={280}
/>
```

Chaque wrapper expose un builder pur `buildXxxOption` (testable sans React) — voir ADR 0001.

Pour les tokens couleur (`perf-tier-2`, `outcome-win`, etc.), voir le skill `color-tokens`.

### 3.5 Ajouter une langue (ADR 0040)

Une langue coûte une entrée dans une liste, les traductions et les données : aucune modification de
code. Une langue listée et incomplète est refusée par le générateur, le compilateur ou un test ; elle
n'est jamais servie par un repli silencieux. Exemple : l'espagnol (`es`).

1. **La déclarer** dans `config/locales.toml`, source unique des langues (l'ordre des entrées est
   l'ordre d'affichage ; `fr` reste la langue par défaut (`default`), `en` la langue de repli
   (`fallback`) des noms de jeu) :

   ```toml
   [[locale]]
   code = "es"                  # sous-étiquette BCP-47 primaire, minuscules : clé de toute table par langue
   intl = "es-ES"               # étiquette passée à Intl.* (nombres, dates) ; sa sous-étiquette primaire doit être `code`
   halo = ["es-ES", "es-MX"]    # étiquettes Halo de asset_translations, par ordre de préférence
   required = true              # true : les textes curés doivent la couvrir (voir l'étape 4) ; false : repli sur `en`
   ```

   Une langue qui livre une interface est `required = true` : avec `false`, les libellés curés (noms de
   métriques, issues, niveaux Prestige) restent silencieusement en anglais. La sous-étiquette primaire de
   `intl` doit être égale à `code` : certains appelants passent une étiquette Intl là où une langue est
   attendue (`normalizeLocale("es-ES")`), donc `en-GB` sur une langue autre que `en` serait relu comme `en`.

   Pour que `populate-assets` la récupère (étape 5), chaque étiquette `halo` doit figurer dans
   `domain.TargetLanguages` (`apps/go-api/internal/domain/asset_langs.go`, les 14 langues de Halo
   Infinite).

2. **Générer** les deux listes dérivées et les modules de manifests :

   ```bash
   node apps/web/scripts/build_i18n_manifests.mjs
   ```

   Le script réécrit `apps/web/src/lib/i18n/generated/locales.ts` et
   `apps/go-api/internal/i18n/locales_gen.go` (tous deux versionnés), puis chaque module de manifest, et
   s'arrête à la première feuille qui n'a pas la langue avec
   `<fichier> : cle "<chemin>" : langue manquante "<code>"`. `TestGeneratedTableMatchesLocalesTOML` (Go) et
   `generatedLocalesFresh.guard.test.ts` (web) échouent dès que les fichiers générés diffèrent de
   `locales.toml`.

3. **Traduire l'interface (web).** Ajouter `es = "..."` à chaque feuille de
   `apps/web/src/lib/i18n/manifests/*.toml` (placeholders ICU inchangés), puis régénérer (étape 2).
   Chaque dictionnaire de feature sous `features/<feature>/i18n/` reçoit un `es.ts` typé par son
   `contract.ts` et une ligne dans son `index.ts` (`Record<Locale, T>`) ; `npx tsc -b` nomme chaque
   dictionnaire qui n'a pas la langue, et `lib/i18n/locale-keyed-objects.guard.test.ts` exige que tout
   autre objet à clés de langue soit typé par `Locale`. `tsc` nomme aussi les fixtures de test typées par le
   contrat généré (les libellés de rejeu portent un membre par langue : une vingtaine de fichiers
   `*.test.ts(x)` sous `features/match-replay/`). Les données par langue qui ne sont pas du texte demandent
   leurs propres fichiers : les sons de l'annonceur de `features/match-replay/sound/` veulent un `.ogg` par
   langue (`replaySoundAssets.guard.test.ts`). Le sélecteur de langue de la page Réglages ne liste que `fr`
   et `en` (ADR 0040, hors périmètre du plan) : il fait partie de la première vraie langue.

4. **Traduire ce que le serveur écrit (Go).**
   - Catalogue de messages : ajouter `es = "..."` à chaque message de
     `apps/go-api/internal/i18n/messages/*.toml`, avec les mêmes `{variables}` ; `TestCatalogueComplet`
     (`go test ./internal/i18n/`) liste ce qui manque.
   - Tables curées par langue (`config/titles/{slug}/mappings/*.toml`, `internal/ops/citation_texts.toml`,
     `config/prestige/tuning.toml` (`levels.names`), ...) : une langue `required` est obligatoire (le chargeur refuse une langue manquante et un code
     inconnu, `i18n.Text.Validate`) ; une langue listée mais non `required` est facultative et se replie
     sur `en` (compteur `levelup.i18n.text_fallback_total`).
   - Documents facultatifs : `docs/ES/RELEASE_NOTES.md` (absent : les notes anglaises sont servies après
     un avis écrit dans la langue demandée, compteur `levelup.i18n.document_fallback_total`) et une
     fixture de démonstration `internal/service/demo_fixtures/challenges.es.json`.

5. **Noms de jeu.** Les noms des cartes, playlists, paires et variantes viennent de l'API Halo :

   ```bash
   levelup populate-assets --langs es-ES,es-MX --dry-run   # puis sans --dry-run
   ```

   La commande remplit `asset_translations` (une ligne par actif et par étiquette Halo ; `--langs` par
   défaut = les 14) ; les lecteurs choisissent la ligne de la langue de la requête par `i18n.Text.Pick` et
   se replient sur `en`, sans code ni colonne. Les noms écrits à la main (médailles, succès, jalons,
   citations, armes...) sont des lignes de `medal_translations` / `asset_translations` ou des entrées des
   tables TOML par langue de l'étape 4 ; le formulaire d'administration propose une saisie par langue
   listée.

6. **Régénérer le contrat et vérifier.** Les libellés de rejeu sont une propriété par langue du document
   OpenAPI : `make openapi-gen && make generate-types` (`TestOpenAPIYAMLIsUpToDate` refuse un
   `api/openapi.yaml` périmé). Puis `cd apps/go-api && go test ./internal/i18n/... ./internal/archlint/...`,
   `cd apps/web && npx tsc -b && npx vitest run` et `node tools/check-generated-types-fresh.mjs`.

| Ce qui manque pour une langue listée | Qui refuse |
|---|---|
| une feuille de manifest | le générateur (étape 2) |
| un dictionnaire de feature | `tsc` (`Record<Locale, T>`) |
| un message du catalogue ou une `{variable}` | `TestCatalogueComplet` |
| une langue `required` dans une table curée, ou un code inconnu | le chargeur, au démarrage |
| un nom de jeu | personne : repli sur `en`, compté |
| un fichier généré périmé | les deux tests de fraîcheur (étape 2) |

**Mode preuve.** `node apps/web/scripts/build_i18n_manifests.mjs --pseudo xx [--out <dossier>]` fabrique une
langue `xx` depuis `en` (texte entre `⟦` et `⟧`, placeholders ICU intacts) sans toucher à
`config/locales.toml` ni à aucun fichier versionné : les modules, `locales.ts` et `locales_gen.go` vont dans
`--out` (un dossier temporaire par défaut). Tout texte visible hors des crochets dans l'application est une
chaîne qui ne passe pas par un manifest. C'est un outil de preuve, jamais une langue livrée. Il n'écrit que les modules générés : pour faire tourner
l'application en `xx`, il faut les mêmes fichiers qu'une vraie langue (étapes 1 à 6), dérivés de `en`
(procédure de la branche jetable et résultats : `.ai/V8/PLAN_I18N_MULTILANGUE.md`, étape 10). Le code de langue
inconnue des tests est `zz`, jamais `xx`.

### 3.6 Fonds de carte, plan des murs et orientation (ADR 0048)

Les vues 2D (rejeu, onglet Tactique, « Occupation du terrain ») se dessinent sur une image de fond vue de dessus, une
par carte. Tout ce qui la concerne tient en trois endroits : l'outil de cuisson, le sidecar posé à côté de chaque image,
et une projection partagée côté web.

**Les fichiers.** `data/titles/{slug}/reference/map_backgrounds/{key}.webp` est l'image ; `{key}.json` est son sidecar :
le calage de `replay.MapBackground` du décodeur de film, plus un `plan` facultatif. Le sidecar ne se lit et ne s'écrit
que par `internal/mapfondsidecar`, parce que le type du décodeur ignore `plan` et le perdrait sans bruit à la réécriture.

**Le maillage de navigation cadre le fond.** Le fond riche (cuit depuis la géométrie de la carte) reste la base. Le
maillage de navigation Havok de la carte, lu par le même décodeur pour les deux sources, lui fait deux choses : il
**rogne** la matière hors du maillage (dilaté d'une marge) et il fournit la **référence de sol** sur laquelle une
surface haute est projetée.

| Source | D'où vient le maillage | Rognage par défaut |
|---|---|---|
| Carte native | une ressource du module `any` de la carte (`himap.ChargeMaillageNatif`) | actif, 1,5 m |
| Carte Forge | `navmesh.blob` du dépôt (`cmd/mapnav-fetch`) ; référence seulement là où la carte pose `navmeshReference` | inactif |

**Réglages par carte** (`map_fond_reglages.json` ; chaque entrée garde sa `raison` et son `gateLe`, et un réglage ne se
déclare que là où la carte a été jugée à l'œil) :

| Réglage | Effet |
|---|---|
| `rogneAuNavmesh` | `true` / `false` : rogner au maillage, ou ne le garder que comme référence (absent garde le défaut de la source ci-dessus) |
| `margeNavmesh` | dilatation du masque de rognage, en mètres (0 = le défaut de la source) |
| `toleranceNavmesh` | vider les cellules dont la surface retenue s'écarte de plus de N mètres du sol du maillage (0 = rien) ; fait un plan d'étage plutôt qu'une vue de dessus |
| `maillageNiveauHaut` | là où deux niveaux se superposent, prendre le plus haut du maillage comme référence, pour que étages et passerelles survivent à la substitution |
| `sansNavmesh` | carte native seulement : cuire sans le maillage (ni référence, ni rognage), le `plan` des murs reste publié |

**Le plan des murs.** `plan { source, vertices, faces, edges }` dans le sidecar porte les arêtes de bord du maillage
(celles qu'une seule face porte : murs, vides, bords de plateforme) en `[x1, y1, x2, y2]`, en mètres monde, au
millimètre. C'est un vecteur, jamais une seconde image. Une carte dont le module n'a pas de maillage (Live Fire) est
cuite par la chaîne historique, consigne la dégradation dans `degradations` et n'a pas de `plan` ; le web le traite
comme normal.

**Côté web.** Chaque fond ne garde que ce qui lui est propre : l'image « Plan » porte ses murs, le « Relief » ses
traits du relief, le « Rendu » rien de plus. Le client web ne lit pas le vecteur `plan` du sidecar et ne dessine aucun
calque de murs par-dessus un fond ; le champ reste servi. L'orientation (`lib/replay/orientation.ts`) tourne le monde par quarts de tour, dans le sens horaire à l'écran,
**avant** la projection unique (`CanvasView.orient`) : textes et icônes restent droits. Les deux choix sont des
préférences par visiteur (`replay-orientation.<mapId>` et `replay-background-style`) ; le rejeu porte la commande, l'onglet
Tactique et « Occupation du terrain » ne font que les lire par `useMapViewPreferences`. Une nouvelle vue 2D lit le même
hook et dessine par la même projection ; elle ne définit jamais sa propre orientation.

**Le fond Relief (ADR 0049).** Un troisième fond à côté de « Plan » (le défaut) et de « Rendu » : la surface du dessus de la carte vue de
dessus, en un seul gris teinté par palette d'accessibilité (jeton `map-relief-base`), plus clair plus haut, ombré depuis le haut à gauche de
l'écran. Il s'accompagne d'une couche de « traits du relief » vectoriels (ruptures de hauteur, courbes de niveau, liseré) et de la **coupe par
étage** des trois vues 2D (l'étage choisi en plein, les autres pâles). Deux fichiers par carte, à côté du fond : `{key}.relief.webp`
(hauteur par pixel sur 16 bits, deux drapeaux, alpha 0 ou 255 seulement) et `{key}.relief.json.gz` (calage, sols, traits ; jamais `.json`,
que l'index des fonds du décodeur prendrait pour un sidecar) ; le sidecar les nomme (`reliefImage`, `reliefData`). Tout le lourd est calculé
une fois à la cuisson, dans la brique `halo-infinite-map-images` : le navigateur ne fait que teinter, couper et dessiner
(`lib/replay/relief/`, dans un Web Worker). `mapfond-build --relief-seul` ajoute le relief à un fond publié en le projetant dans le calage
**publié** ; le service sert comme absent un relief dont le calage ne correspond plus à son sidecar, et le client retombe sur le Plan. Les
hauteurs sont des unités du jeu (environ 3 m) : les étages s'affichent en rangs, jamais en mètres. Les principes et les seuils de départ
suivent OpenSpartan Cartographer (Den, MIT) ; l'algorithme est écrit en Go.

**Ajouter une carte.** Aucun changement de code.

1. Carte Forge : `go run ./cmd/mapnav-fetch ...` rapporte son `navmesh.blob`.
2. `CGO_ENABLED=1 go run ./cmd/mapfond-build --maps "<nom>"` cuit l'image et le sidecar (le jeu doit être installé).
   `--plan-seul` ajoute seulement le plan au sidecar publié d'une carte Forge, sans recuire.
3. `go run ./cmd/mapfond-webp -convertir` convertit l'image et réécrit le sidecar par `mapfondsidecar`.
4. Si le résultat est jugé faux à l'écran, ajouter le réglage à `map_fond_reglages.json` avec sa `raison` et son `gateLe`.
5. Un changement du décodeur de maillage ou des options de cuisson se fait dans les dépôts des briques
   (`halo-infinite-files-reader`, `halo-infinite-map-images`) et s'adopte par une montée de `require` (ADR 0043).

Référence : `docs/adr/0048-map-backgrounds-held-by-navigation-mesh.md`, `docs/adr/0049-relief-map-background-and-floor-cut.md`,
`docs/COMMANDS.md` section « mapfond-build ».

### 3.7 Unités de distance

Les positions du rejeu et toutes les distances qui en sont tirées (base, API, document de rejeu) sont en
**unités du jeu**, pas en mètres. Une unité du jeu vaut 10 pieds, soit **3,048 m**. Un champ nommé `_m` qui vient
d'une mesure du film (`distance_mort_m`, `median_m`, `pas_m`, `lobby_delta_m`, ...) est donc en unités du jeu : les
noms de champs ne sont pas renommés, et le contrat les documente comme tels. Les seuls vrais mètres sont les portées
de radar annoncées par le jeu (18 m en arène, 24 m en Grande bataille ; `regulation.toml [radar_range_m]`, servies
sous `rayon_m` et `rayons_radar_m`).

- **Affichage** : une distance écrite « m » se convertit par `gameUnitsToMeters` (`apps/web/src/lib/formatters/distance.ts`)
  là où l'écran la lit (modèle du graphe ou du tableau, ou appel de son propre formateur, qui garde son arrondi). Les
  gabarits de texte portent l'unité « m » et reçoivent le nombre déjà converti. Un garde
  (`distanceFields.guard.test.ts`) échoue quand un fichier lit un champ du contrat documenté « unités du jeu » sans
  passer par le helper ; la liste des champs est lue dans les descriptions du contrat, jamais écrite à la main.
- **Comparaison** : une valeur en vrais mètres (la portée du radar) se ramène en unités du jeu par
  `gameunits.MetersToUnits` (Go) ou `metersToGameUnits` (web) avant d'être comparée à une distance du film.
- **Un seul foyer du facteur** : `internal/analysis/gameunits` (Go) et `lib/formatters/distance.ts` (web). Le littéral
  `3.048` est interdit ailleurs (gardes `archlint/gameunits_factor_test.go` et `distance.guard.test.ts`), et un test
  de parité tient les deux valeurs égales.
- **Cas persisté** : `match_life_placement.beyond_ms` (part d'une vie passée hors du radar) est calculé au sync par le décodeur de film, qui compare des distances en unités du jeu à la portée qu'on lui donne : le collecteur lui transmet donc la portée déjà convertie (`killcollector.entreeDuPlacement`), et `radar_m` reste en vrais mètres.

### 3.8 Gabarits de page et grilles sur le conteneur

Les mêmes règles valent pour le site et pour l'application de bureau.

- **Trois gabarits par route**, déclarés par la donnée statique de route `gabarit` (lue par `gabaritDeLaRoute`,
  `components/shell/piedDePage.ts`) : `lecture` (textes et formulaires, contenu de 1 040 px au plus), `tableau`
  (défaut, tableaux de bord, 1 920 px au plus) et `pleine` (pages à canevas : Rejeu, Tactique ; sans plafond). Une
  route neuve n'a rien à déclarer, sauf si c'est une page de texte ou une page à canevas.
- **Deux conteneurs de requêtes** (`styles/globals.css`) : `main` est le conteneur `coquille`, où se calculent la marge
  et le plafond ; la boîte de contenu est le conteneur `page`. La coquille ajoute de chaque côté
  `max(0px, clamp(24px, 3.5cqi, 80px) - 40px)`, en plus de la marge intérieure de la page : rien sous environ
  1 150 px de coquille, 40 px au plus.
- **Les grilles de page lisent le conteneur `page`, pas la fenêtre.** Seuils nommés : `@grille-sm/page:` (600 px),
  `@grille-md/page:` (720), `@grille-lg/page:` (960) et `@grille-xl/page:` (1 080). Un préfixe de fenêtre
  (`lg:grid-cols-…`) dans `features/` est gelé par `features/grillesSurConteneur.guard.test.ts` ; seules les grilles
  internes à une carte, un dialogue ou une infobulle en gardent un, avec leur motif dans la liste du garde. Un bloc
  qui change de largeur sans la page (les moitiés de la comparaison des sessions) utilise une piste `auto-fit` ou son
  propre conteneur.
- **Aucune information ne dépend de la largeur.** Un tableau garde toutes ses colonnes et défile sur le côté ; aucun
  `hidden lg:…` sur une valeur ; une vue étroite ou de comparaison affiche les mêmes valeurs, libellés et légendes que
  la pleine page, seulement disposés autrement.
- **Une image de fond n'est jamais agrandie** : `components/ui/ImageDeFondCadree.tsx` l'affiche à sa taille d'origine,
  centrée, avec une copie floutée qui remplit les côtés (jusqu'à 115 % seulement pour remplir un cadre plus haut que
  l'image). `components/ui/imageDeFond.guard.test.ts` interdit ailleurs `bg-cover` et les fonds en `url(`.

---

## 4. Exemple de bout en bout

Tu veux ajouter une page "Adversaires fréquents" qui liste les joueurs que tu as croisés le plus souvent dans les 30 derniers jours, avec un graphe montrant K/D contre chacun.

### 4.1 Backend (Go)

```go
// 1. Service consomme les types canoniques via les adapters
type EnemiesService struct {
    data games.TitleDataAdapter
}

func (s *EnemiesService) GetEnemies(ctx context.Context, slug string) (*domain.EnemiesPage, error) {
    encounters, err := s.data.LoadEncounters(ctx, slug, canonical.StatsScope{
        From: time.Now().AddDate(0, 0, -30),
        To:   time.Now(),
    })
    if errors.Is(err, games.ErrCapabilityNotSupported) {
        return &domain.EnemiesPage{HasData: false}, nil
    }
    if err != nil {
        slog.ErrorContext(ctx, "load encounters failed", "err", err, "player", slug)
        return nil, err
    }
    return &domain.EnemiesPage{
        HasData:    true,
        Encounters: encounters, // []canonical.EncounterRow
    }, nil
}

// 2. Handler bind HTTP, zéro logique métier
func (h *Handler) GetEnemies(w http.ResponseWriter, r *http.Request) {
    page, err := h.svc.GetEnemies(r.Context(), chi.URLParam(r, "slug"))
    if err != nil {
        writeError(w, http.StatusInternalServerError, "load_failed", err.Error())
        return
    }
    writeJSON(w, http.StatusOK, page)
}
```

### 4.2 Frontend

1. **Ajouter les entrées du manifest** (`apps/web/src/lib/i18n/manifests/enemies.toml`) :

   ```toml
   [enemies.title]
   fr = "Adversaires fréquents"
   en = "Frequent enemies"

   [enemies.empty]
   fr = "Aucun adversaire récurrent sur les 30 derniers jours."
   en = "No recurring enemy in the last 30 days."
   ```

2. **Régénérer** :

   ```bash
   node apps/web/scripts/build_i18n_manifests.mjs
   ```

3. **Composant page** :

   ```tsx
   import { formatMessage } from '@/lib/i18n/format'
   import { enemiesManifest } from '@/lib/i18n/generated/enemies'
   import { BarGroupedChart } from '@/components/charts/BarGroupedChart'
   import { useAppShellStore } from '@/stores/appShellStore'

   export function EnemiesPage() {
     const locale = useAppShellStore((s) => s.locale)
     const t = (k) => formatMessage(enemiesManifest, k, locale)
     const { data } = useEnemiesQuery()

     if (!data?.has_data) {
       return <EmptyStateCard title={t('enemies.title')} description={t('enemies.empty')} />
     }

     const series = [{
       key: 'enemies.kd',
       meta: { gamertag: 'enemies' },
       datapoints: data.encounters.map((e) => ({
         category: e.identity.gamertag,
         components: { Wins: e.wins ?? 0, Losses: e.losses ?? 0 },
       })),
     }]

     return (
       <Card>
         <CardHeader>
           <CardTitle>{t('enemies.title')}</CardTitle>
         </CardHeader>
         <CardContent>
           <BarGroupedChart
             series={series}
             componentColors={{ Wins: 'outcome-win', Losses: 'outcome-loss' }}
           />
         </CardContent>
       </Card>
     )
   }
   ```

C'est tout — multi-titres ready, i18n FR/EN, wrapper ECharts, zéro hex code.

---

## 5. FAQ

**Q : J'ai besoin d'un chart qui ne rentre dans aucun des 11 wrappers. Comment je fais ?**
R : Trois options, par ordre de préférence :

1. Composer des wrappers existants dans un composant parent (ex : `TimeseriesCombatYield` compose `<ChartCard>` + buildOption custom).
2. Ajouter un helper `composeXxx` dans `_utils.ts` si la pièce manquante est petite (axe, tooltip).
3. Créer un nouveau wrapper dans `components/charts/` uniquement si la viz est fondamentalement nouvelle et réutilisable. Ajouter des tests pour le builder pur.

**Q : Ma page a un libellé qui n'a pas de FieldKey canonique. Où il vit ?**
R : Dans le manifest spécifique à la page (`apps/web/src/lib/i18n/manifests/<page>.toml`). N'ajoute pas dans `fields.toml` sauf si le même libellé apparaît sur plusieurs pages et est title-specific.

**Q : Comment je dégrade gracieusement quand un titre ne supporte pas une feature ?**
R : Les adapters retournent `games.ErrCapabilityNotSupported`. Catch-le dans ton service et retourne une réponse partielle avec `HasData: false` (ou flag équivalent). Le frontend rend un `<EmptyStateCard>` ou `<CapabilityGap>` avec texte explicatif.

**Q : Je peux écrire un service qui appelle un autre service ?**
R : Non (anti-pattern, cf. skill `arch-rules`). Si deux services ont besoin de la même logique, extrais-la dans `analysis/` (pur) ou `service/shared.go` (helper d'orchestration sans state).

**Q : Où je mets les fixtures pour les tests ?**
R :
- Tests d'algorithmes purs : inline dans le fichier de test (`*_test.go`).
- Tests de service : mock `port.Repository` via interface.
- Tests d'intégration avec DuckDB : DB `:memory:` + tag `//go:build integration`.
- Frontend : `apps/web/src/test/handlers.ts` pour les mocks MSW.

**Q : J'ai ajouté un nouveau chart wrapper. Où je le liste ?**
R :
- Ajoute-le à `apps/web/src/features/lab/ChartsShowcasePage.tsx` (sandbox visuel).
- Update `apps/web/src/components/charts/README.md` (catalogue).
- Si le chart est page-specific (comme `TimeseriesCombatYield`), garde-le dans `features/<page>/` plutôt que `components/charts/`.

**Q : Je construis un panneau/une section pour le dashboard monitoring admin. Quelles primitives utiliser ?**
R : Le dashboard admin (refonte 2026-07) a ses propres primitives canoniques sous
`apps/web/src/features/admin/components/` — les utiliser au lieu de re-déclarer des
composants locaux (garde-rail : `admin-ui.guard.test.ts`) :

- `AdminKpi` — LA carte KPI unique (enveloppe la primitive foundations `KpiCard` ;
  props : label, value, accent, delta, sub, size, to). Ne jamais déclarer un `*Kpi` local.
- `SectionHeader` — titre de section (caps muted) + description/actions optionnelles.
- `AdminTable` / `AdminTh` / `AdminTr` / `AdminTd` — tables natives statiques.
  Les tables interactives (tri/filtre/actions) restent TanStack Table (`DetectionsPanel`).
- `useCounterSnapshot(storageKey, generatedAt, build)` — LE hook du pattern « baseline
  roulante » localStorage (delta vs visite précédente). Ne jamais appeler
  `readCountersSnapshot`/`writeCountersSnapshot` directement hors de `countersTrend.ts`.

---

## 6. Références

| Doc | Rôle |
|---|---|
| `docs/adr/0001-charts-stack-echarts.md` | Pourquoi ECharts (contexte de la décision) |
| `docs/adr/0002-canonical-player-match-row.md` | Pourquoi les types canoniques |
| `docs/adr/0003-i18n-manifest-and-linter.md` | Pourquoi les manifests TOML + lint |
| `docs/adr/0040-i18n-n-locales.md` | Pourquoi une seule liste de langues (`config/locales.toml`) et comment ajouter une langue (§ 3.5) |
| `docs/adr/0004-narrative-engine.md` | Pourquoi 8 rôles + radar 6 axes |
| `docs/adr/0048-map-backgrounds-held-by-navigation-mesh.md` | Fonds de carte tenus par le maillage de navigation, plan des murs, orientation (§ 3.6) |
| `docs/adr/0049-relief-map-background-and-floor-cut.md` | Fond Relief, traits du relief, coupe par étage (§ 3.6) |
| `.ai/V7/PLAN_META_FOUNDATIONS_GO.md` | Plan maître (Phases 0–4) |
| `.claude/skills/arch-rules/SKILL.md` | Règles de couches + contrat multi-titres |
| `.claude/skills/canonical-types/SKILL.md` | Catalogue des types |
| `.claude/skills/color-tokens/SKILL.md` | Système de tokens couleur |
| `.claude/skills/foundations-usage/SKILL.md` | Checklist rapide quand tu écris du code |
| `apps/web/src/components/charts/README.md` | Catalogue des wrappers |
| `apps/go-api/internal/analysis/temporal/README.md` | Helpers temporels |
| `apps/go-api/internal/analysis/breakdown/README.md` | Décomposition par carte/mode |
| `apps/go-api/internal/analysis/narrative/README.md` | Narrative engine |
