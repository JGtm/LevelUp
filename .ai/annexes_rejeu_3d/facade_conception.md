# Façade de la scène 3D : conception (PR.3)

Date : 2026-11-29. Lecture seule : aucun code écrit, aucun commit. Base lue : branche
`integration/levelup` du fork (commit `d6293327`), module `github.com/llampwall/infinite-theater-3d`.
Chaque affirmation est marquée « vérifié » (lu dans le code, fichier:ligne) ou « déduit ».
Les chemins `cmd/...`, `internal/...` et `web/...` sont ceux du dépôt de la scène.

## 0. Conclusion

- La façade Go recommandée exporte **un `http.Handler`** pour les routes de données de la scène, plus
  quatre fonctions de préparation. LevelUp le monte sous un préfixe. Le protocole entre sa page et son
  serveur reste privé : LevelUp ne le réécrit pas (D-14).
- **Obstacle vérifié** : tout son serveur est en `package main` (`cmd/infinite-theater-3d`, 14 334 lignes
  hors tests). Go interdit d'importer un `package main`. La façade Go ne peut donc pas être un pur ajout :
  D-20 (« sans déplacer un fichier ») ne tient pas pour la moitié Go. Voir la question 6.1.
- La façade web est un ajout : un point d'entrée `mountScene(...)` bâti en bibliothèque, plus une base
  d'adresse réglable à l'exécution (environ 45 adresses en dur à faire passer par une fonction).
- La scène n'a pas besoin de décoder le film chez l'hôte : la page hôte fournit le document (D-15). Le film
  de l'archive sert seulement à nommer la carte (premier morceau du film).

## 1. Inventaire de l'existant

### 1.1 Constructeurs Go (tous sous `internal/`, appelables par un paquet du même module)

| Objet | Point d'entrée | Entrées | Sortie |
|---|---|---|---|
| Carte native | `meshbuild.BuildMap` (`internal/meshbuild/build.go:39`) | module de carte, qualité, racine du jeu, fichier de sortie, `announce func(mapmesh.Step)` | un GLB ; `mapmesh.Summary{Bytes, Triangles}` |
| Carte Forge | `meshbuild.BuildForgeMap` (`forge.go:67`), options `ForgeMapOptions` (`forge.go:50`) | clé = identifiant de la carte, noms, fichier de variante, racine du jeu, qualité | un GLB |
| Calque d'objets d'une variante | `meshbuild.BuildVariant` (`variant.go:78`), options `BuildVariantOptions` (`variant.go:49`) | module, fichier de variante, racine du jeu, qualité, dépôt de textures, fichier d'aperçu | un GLB + textures KTX2 partagées |
| Armes | `weapons.Build` (`internal/weapons/library.go:57`), `weapons.Discover` (`catalog.go:39`) | catalogue, racine du jeu, dossier de données | dossier `weapons/` + `index.json` |
| Bras et armes en vue subjective | `firstperson.Build` (`internal/firstperson/library.go:59`) | carte, racine du jeu, dossier de données | dossier `first-person/` |
| Pièces d'armure | `spartanpieces.Build` (`internal/spartanpieces/library.go:86`) | idem | dossier `spartan-pieces/` |
| Référence des peintures | `ekursetup.Run` (`internal/ekursetup/ekursetup.go:112`) | racine du jeu, dossier de données | dossier `ekur/` (environ 52 000 fichiers) |
| Icônes d'armes et du HUD | `weaponicons.Build` (`build.go:75`), `BuildHud` (`hud.go:301`) | racine du jeu, dossier de données | PNG + index |
| Sons (annonceur, rechargements, ambiance) | `announcer.Extract` (`extract.go:112`), `ambience.Build` (`build.go:55`), etc. | racine du jeu, dossier de données | `.ogg` + manifestes |
| Identité de carte d'un film | `build.IdentityOfFilmDir` (`internal/build/identity.go:49`) | dossier des morceaux du film | module de carte, build, identifiant de carte |
| File de construction | `meshjobs.Runner` (`internal/meshjobs/runner.go:240`) : `New` (300), `Enqueue` (371), `EnqueueSpeculative` (386), `EnqueueFirst` (425), `Cancel` (641), `Snapshot` (664), `Stop` (747) | un constructeur, la racine du jeu | un travail à la fois, progression par `ProgressFromContext` (189), annulation par contexte |

Qualité : `meshjobs.Quality`, Standard ou High (`runner.go:94`). Vérifié.

Disposition des fichiers (`internal/store/store.go`) : `matches/<id>/` (résumé `match.json`, variante
`map.mvar`, `stats.json`, `stats-full.json`, `customization/<xuid>.json`, morceaux du film, document),
`maps/` (GLB par carte et par qualité, `MeshPath`, ligne 213), `variant-cache/`, `variant-textures/`,
`weapons/`, `first-person/`, `spartan-pieces/`, `ekur/`, `assets/`. Vérifié.

### 1.2 Ce qui vit dans `package main` et que la façade doit pouvoir appeler

- Câblage de la file : `meshJobsFor` (`cmd/infinite-theater-3d/serve_jobs.go:351`), avec les règles « prêt »
  et « périmé » (`jobModuleReady` 39, `jobModuleOutdated` 80). Vérifié.
- Construction d'une carte et d'un calque avec cache : `buildMapMesh` (`serve_mapmesh.go:49`),
  `buildMatchVariant` et sa clé de cache (`variantroutes.go:81-150`). Vérifié.
- Bibliothèques lancées au démarrage : `runServeStartup` (`serve_startup.go:101`). Vérifié.
- Les 64 routes : `buildMux` (`remote_routes.go:353-419`). Vérifié.
- Lecture des données de match auprès de l'API Halo : `fetchArtifacts` (`fetch.go:307`), qui appelle
  `Stats`, `Mvar`, `Customization` et `ProgressionFile` de son client. Vérifié.

### 1.3 Routes que la scène montée lit

Lues par `Replay3DView` et ce qu'il charge (vérifié, adresses dans `web/src`) :

| Route | Lecteur web |
|---|---|
| `GET /api/matches/{id}/mesh.glb`, `mesh/state`, `POST mesh/build`, `mesh/cancel` | `lib/api/standalone.ts:163-236`, `screens/useMeshBuild.ts` |
| `GET, PUT /api/matches/{id}/mesh/bvh` et `variant/bvh` | `lib/api/standalone.ts:260-275` |
| `GET /api/matches/{id}/variant.glb`, `variant/state`, `POST variant/build` | `screens/useVariantLayer.ts:29` |
| `GET /api/variant-textures/{file}`, `POST /api/bundle` | `scene3d/meshFetchBatcher.ts:20-175` |
| `GET /api/weapons`, `/api/weapons/{file}` | `screens/MatchViewScreen.tsx:385` |
| `GET /api/first-person/index.json`, `bras.json`, `{file}` | bibliothèque de vue subjective |
| `GET /api/spartan-pieces/{file}`, `/api/matches/{id}/spartans` | `lib/replay/spartanArmor.ts:93-122` |
| `GET /api/matches/{id}/callouts` | `ui/useMapCallouts.ts:21` |
| `GET /api/spartan/poses/{id}` | `scene3d/poseClips3d.ts:35` |
| `GET /api/matches/{id}/ambience.json`, `ambience/{file}` | `lib/api/standalone.ts:169-174` |
| `GET /static/weapons-assets/halo_infinite/hud/{file}`, `/static/sounds/halo_infinite/{file}` | HUD et sons (`model/shieldHud.ts:161`, `sound/announcerVoice.ts:45`, etc.) |
| `GET /api/coatings/status`, `POST /api/client-log` | `lib/api/standalone.ts:477`, `lib/clientLog.ts:50` |

Routes hors façade (restent à son application) : connexion (`/api/auth/*`), liste et téléchargement des
matchs, `replay`, `context`, `ledger`, scripts de caméra, exports, mise à jour, fond d'accueil.

### 1.4 Points d'entrée web

- `Replay3DView` (`web/src/features/match-replay/ui/Replay3DView.tsx:97-148`) : la vue 3D et son HUD
  (`ReplayHud3d`, ligne 615). Propriétés : adresses de la carte, du calque et des armes ; `armor` ; `doc` ;
  `frameRef` (l'horloge, lue à chaque image) ; `viewpoint` (joueur suivi) ; `colorOfXuid` ; `locale` ;
  `width`, `height` ; `action` (couleurs, calques affichés, éliminations, noms) ; `view` ; `cameraMode` ;
  `onLoadState`. Vérifié.
- Rendu image par image : `Replay3DExportSource` (`export/replay3dExportStore.ts:72-106`), avec
  `beginExport`, `exportFrame(frame)` qui rend un canvas 2D, `exportTags`, `exportPendingLoads`, `endExport`.
  La vue s'y inscrit seule (`Replay3DView.tsx:568`). Une vue 3D par page. Vérifié.
- La porte de construction et l'état du calque sont hors de la vue, dans `screens/` (`useMeshBuild`,
  `useVariantSource`). Le point d'entrée de la façade doit les composer. Vérifié.
- Aucun prop Seul / Masquer aujourd'hui (aucune occurrence dans `scene3d/` ni `ui/`). C'est l'objet de PR.4.
  Vérifié.

## 2. Façade proposée

### 2.1 Go : paquet `github.com/llampwall/infinite-theater-3d/theater`

```go
type Config struct {
    DataDir       string                    // dossier des fichiers 3D choisi par l'hôte (D-11)
    GameRoot      string                    // racine « deploy » du jeu ; vide = aucune construction
    Source        Source                    // lectures auprès de l'API Halo, faites par l'hôte
    AllowOrigin   func(*http.Request) bool  // nil = sa règle actuelle (origine locale seulement)
    BuildRevision string                    // entre dans la clé de cache des calques
}

type Source interface {
    MatchStats(ctx context.Context, matchID string) ([]byte, error)
    MapVariant(ctx context.Context, assetID, versionID string) ([]byte, error)
    Customization(ctx context.Context, xuid string) ([]byte, error)
    GameCMSFile(ctx context.Context, path string) ([]byte, error)
}

type Match struct {
    ID       string
    MapName  string
    ModeName string
    Chunk0   []byte  // premier morceau du film, octets décompressés, lu par l'hôte dans son archive
}

type Quality string // "standard", "high"

type Status struct {
    State    string  // absent, queued, building, ready, outdated, failed, unavailable
    Progress float64
    Error    string
}

func Open(cfg Config) (*Host, error)
func (h *Host) Handler() http.Handler
func (h *Host) Register(ctx context.Context, m Match) error
func (h *Host) Prepare(matchID string, q Quality) Status
func (h *Host) Status(matchID string, q Quality) Status
func (h *Host) PrepareLibraries()
func (h *Host) Close(grace time.Duration)
```

Lecteur LevelUp de chaque symbole (règle 18) :

| Symbole | Lecteur côté LevelUp |
|---|---|
| `Open`, `Config`, `Close` | démarrage et arrêt du serveur (`api/wire`), profil bureau |
| `Handler` | monté sous un préfixe, derrière la session de LevelUp |
| `Source` | adaptateur de LevelUp sur sa brique `halo-api`, avec ses jetons (ADR 0042, 0023) |
| `Register` | la synchronisation, quand un match est enregistré (D-24) |
| `Prepare` | la synchronisation en Standard ; le bouton High de la page |
| `Status` | repère « rejeu 3D » (D-13) et état de préparation servi par l'API de LevelUp |
| `PrepareLibraries` | activation de « Rejeu 3D » dans l'onglet Jeux |
| `AllowOrigin`, `BuildRevision` | voir écarts 3.3 et 3.4 |

Comportement :
- `Handler` sert seulement les routes du tableau 1.3, aux chemins `/api/...` et `/static/...`. LevelUp le
  monte avec `http.StripPrefix`. Aucune route de connexion, de liste ni de téléchargement.
- `Register` nomme la carte depuis `Chunk0` avec sa règle (`internal/build`), demande à `Source` les stats,
  la variante, les personnalisations et les fichiers GameCMS, puis écrit le dossier du match. Il ne copie
  pas le film et ne décode rien.
- `Prepare` met en file la carte et le calque et rend aussitôt l'état. Un travail à la fois : c'est déjà la
  règle de `meshjobs.Runner`. L'annulation passe par sa route `mesh/cancel`.
- La borne de la file, l'ordre et la garde de disque restent à LevelUp (item 0.9, D-11).

### 2.2 Handler ou fonctions de construction : recommandation

**Recommandé : le Handler.** Raisons :
1. Les routes portent environ 4 500 lignes de logique à lui (armures, index des armes, lot de fichiers,
   états de calque avec les libellés de mode, cache de maillage, zones nommées). Des fonctions de
   construction seules obligeraient LevelUp à réécrire ce protocole et à le suivre à chaque version. Déduit
   du compte des fichiers `serve_*.go` concernés.
2. La surface publique tient en sept fonctions et quatre types. Le format des routes peut changer chez lui
   sans casser LevelUp, tant que sa page et son serveur viennent de la même version.
3. Sa file, ses règles « prêt » et « périmé » et son cache de calques servent tels quels.

Fonctions seules, écartées : surface plus large (une fonction et un type d'options par objet), routes à
réécrire dans LevelUp, contraire à D-14.

### 2.3 Web : point d'entrée `web/src/embed/index.ts`, bâti en bibliothèque

```ts
export interface SceneHost {
  serverBase: string                      // ex. « /api/v1/scene3d », fourni par l'hôte
  matchId: string
  doc: ReplayDocumentReady                // le document de la page hôte
  frameRef: { current: number }           // l'horloge de la page hôte
  followedXuid: string | null
  cameraMode: CameraMode3d
  view: SceneView3d
  quality: 'standard' | 'high'
  locale: string
  action: PageAction3dInputs              // couleurs, calques affichés, éliminations, noms
  onLoadState?: (s: LoadState) => void
  onBuildState?: (s: { phase: string; progress?: number; error?: string }) => void
}
export interface SceneHandle {
  update(next: Partial<SceneHost>): void
  exportSource(): Replay3DExportSource | null   // rendu image par image (D-17)
  unmount(): void
}
export function mountScene(el: HTMLElement, host: SceneHost): SceneHandle
```

- `mountScene` crée sa propre racine React dans `el`. Aucun composant ne traverse la frontière : LevelUp
  et la scène n'ont pas à partager la même version de React. La taille suit `el` (ResizeObserver).
- Le point d'entrée compose `Replay3DView`, `useMeshBuild` et `useVariantSource`. La barre de lecture, le
  fil et les fiches restent à la page de LevelUp (D-16) : rien de `screens/` n'est monté d'autre.
- Livraison : `vite build` en mode bibliothèque (un module ES, une feuille de style, les deux fichiers du
  transcodeur Basis), archive `.tgz` jointe à la version étiquetée du fork. LevelUp l'installe par son
  adresse. Consommer ses sources n'est pas possible : son alias `@` vise son `src`, celui de LevelUp aussi.
  Vérifié (`web/vite.config.ts`, alias `@`).
- Seul / Masquer et joueurs mis en évidence : champs ajoutés à `SceneHost` en PR.4, pas avant.

## 3. Écarts et plus petit changement

| # | Constat | Plus petit changement |
|---|---|---|
| 3.1 | Serveur en `package main`, non importable. Vérifié. | Déplacement mécanique des fichiers de routes vers `internal/server` (renommage du paquet, aucune logique changée) ; `cmd/` garde `main.go`, la fenêtre, la console, le lancement et les commandes. Sa commande de build et son exécutable ne changent pas. Voir 6.1. |
| 3.2 | La fenêtre importe `webview_go` par un `replace` local (`go.mod:16`). Go ignore les `replace` d'un module importé. Vérifié. | Le paquet déplacé n'importe ni fenêtre ni navigateur. Le test de contrat le vérifie par `go list -deps`. |
| 3.3 | `originAllowed` refuse toute origine non locale en 16 points d'appel (`serve.go:474`). Vérifié. | Champ `AllowOrigin` ; nul = règle actuelle. |
| 3.4 | La clé de cache des calques contient l'empreinte de l'exécutable (`variantroutes.go:60-76`). Chez l'hôte, chaque version de LevelUp viderait ce cache. Vérifié. | Champ `BuildRevision` ; vide = empreinte de l'exécutable, comme aujourd'hui. |
| 3.5 | `fetchArtifacts` exige son client concret `*haloapi.Client` et son propre compte (`fetch.go:307`, `authroutes.go`). Vérifié. | Une interface à quatre méthodes, que son client satisfait déjà ; `Register` l'appelle avec la `Source` de l'hôte. |
| 3.6 | L'identité de carte se lit dans un dossier de morceaux (`identity.go:49`). L'archive de LevelUp range ses morceaux compressés. | Fonction sœur `IdentityOfChunk0(in, chunk0)` ; la fonction privée `resolveMapEntryFrom` accepte déjà des octets (`identity.go:54`). |
| 3.7 | `build.Build` arrête tout le processus si la mémoire déborde (`build.go:151-162`). Vérifié. | La façade n'appelle jamais `Build`. Le test de contrat le vérifie. |
| 3.8 | État global : `earlyMatches` (`fetch_prefetch.go:41`), `ekurStampCache` (`serve_jobs.go:207`), `appWindowDataDir`. Vérifié. | Un seul `Host` par processus, dit dans la doc de `Open` ; un second `Open` rend une erreur. |
| 3.9 | Dossier de données lu dans l'environnement (`datadir.go:41`), racine du jeu aussi (`gameroot.go:46`), peintures par `IT3D_EKUR_DIR` (`spartanpieces/ekur.go:58`). Vérifié. | `Config.DataDir` et `Config.GameRoot` priment ; les deux premières lectures restent dans `cmd/`. La troisième reste lue : à documenter. |
| 3.10 | Web : la base d'adresse est fixée au build (`lib/api/client.ts:14`) ; environ 45 adresses `/api/...` et `/static/...` sont en dur, dont des images créées au chargement du module (`ui/ShieldBar3d.tsx:21-26`, `ui/ReplayHud3d.tsx:62`). Vérifié. | `setServerBase()` et `serverUrl()` dans `lib/api/client.ts` ; chaque adresse passe par `serverUrl` ; les images de module deviennent paresseuses. Base vide par défaut : son application ne change pas. Un test garde interdit le littéral. |
| 3.11 | Routeur par `location.hash` (`App.tsx:28`), lu aussi par `useDefaultViewpoint.ts:42` et `useAutoExport.ts:92`. Vérifié. | Le point d'entrée ne monte ni `App` ni ces deux hooks. |
| 3.12 | Singletons web : registre d'export, lot de fichiers (`scene3d/meshFetch.ts:15`), script de caméra. Vérifié. | Une scène par page, dit dans la doc de `mountScene`. |
| 3.13 | Préférences en `localStorage` sous des clés `replay-*`, les mêmes noms que la 2D de LevelUp. Déduit (code repris de LevelUp). | Aucun pour PR.3 ; à vérifier à l'écran : un réglage 2D ne doit pas dérégler la 3D. |
| 3.14 | Feuille de style Tailwind de l'application entière. Déduit : risque de collision avec les styles de LevelUp. | Le build bibliothèque sort une feuille sans remise à zéro globale, limitée aux classes de la vue et du HUD. |
| 3.15 | Langue : `'en'` en dur dans `screens/`, mais `Replay3DView` et le HUD prennent `locale`. Vérifié. | Rien : `mountScene` transmet la langue de l'hôte. |

Conséquences côté LevelUp (déduit, à vérifier au premier essai de build) :
- Son module exige `halo-infinite-map-images` v1.5.0 et `halo-infinite-files-reader` v1.3.0 (`go.mod:6-8`).
  LevelUp est en v1.4.0 et v1.2.0 : l'import fait monter les deux. La v1.5.0 change les fonds Rendu et
  Relief (recuisson déjà décidée en PR.2bis.2).
- Son code compile du C++ (`internal/basisu`, `internal/meshopt`). Le serveur hébergé n'a ni jeu ni carte
  graphique : LevelUp peut tenir l'import derrière une étiquette de build réservée au bureau.
- Si LevelUp monte le décodeur, son module compile contre la nouvelle version. Le test de contrat le voit.
- La brique `halo-api` rend la personnalisation en objet typé (`infinite/appearance.go:30`), pas en octets
  bruts. `Source.Customization` peut demander une lecture brute dans la brique. Vérifié pour la signature.

## 4. Test de contrat

Dans son dépôt, deux fichiers ajoutés :

1. `theater/contract_test.go` (paquet externe `theater_test`) :
   - compile un usage complet : `Open` sur un dossier temporaire sans jeu, `Handler`, `Register` avec une
     `Source` factice, `Prepare`, `Status`, `PrepareLibraries`, `Close` ;
   - `Status` rend `unavailable` sans jeu, jamais une panique ;
   - `Handler` répond sur `GET /api/matches/{id}/mesh/state` et rend 404 sur `/api/auth/state` ;
   - `AllowOrigin` : une origine non locale est refusée par défaut, acceptée quand la fonction dit oui ;
   - liste figée des symboles exportés du paquet (ajout permis, retrait refusé) ;
   - `go list -deps ./theater` ne contient ni `webview_go`, ni `cmd/`, ni `internal/build.Build` appelé.
2. `web/src/embed/contract.test.ts` : la forme de `SceneHost` et `SceneHandle` par typage ; `mountScene`
   puis `unmount` dans jsdom avec une scène simulée ; `setServerBase('/x')` change `serverUrl('/api/a')` ;
   le test garde de 3.10 (aucun littéral `/api/` ou `/static/` hors de `lib/api/client.ts`).

Côté LevelUp, un test `archlint` tient l'import de la scène dans un seul paquet d'adaptation.

## 5. Ordre d'implémentation

Chaque commit est en anglais, un sujet, selon son `CLAUDE.md` : tests ciblés seulement, jamais de suite
complète.

| # | Commit | Porte |
|---|---|---|
| 1 | Déplacement mécanique des routes vers `internal/server` (si 6.1 = oui) | `go build ./...`, `go vet ./cmd/... ./internal/server/...`, trois de ses tests de routes existants, nommés au moment du commit (`go test ./internal/server -run '<noms>' -count=1`) |
| 2 | `IdentityOfChunk0` | `go test ./internal/build -run 'TestIdentityOfChunk0' -count=1` |
| 3 | Interface de source des données de match, satisfaite par son client | `go test ./internal/server -run 'TestFetchArtifacts' -count=1` |
| 4 | `AllowOrigin` et `BuildRevision`, défauts inchangés | `go test ./internal/server -run 'TestOriginAllowed|TestVariantCacheKey' -count=1` |
| 5 | Paquet `theater` et son test de contrat | `go test ./theater -run 'TestContract' -count=1`, `go vet ./theater` |
| 6 | `setServerBase`, `serverUrl`, adresses converties, test garde | `npx tsc --noEmit -p web`, `npx vitest run src/lib/api --maxWorkers=2` et le test garde |
| 7 | `web/src/embed` : `mountScene`, test de contrat | `npx tsc --noEmit -p web`, `npx vitest run src/embed --maxWorkers=2` |
| 8 | Build bibliothèque (configuration Vite à part, script `build:embed`) | le build sort le module, la feuille et les deux fichiers Basis ; `npm run build` de l'application inchangé |
| 9 | Module jetable qui importe `theater` sans `replace`, puis étiquette du fork | `go build` du module jetable |

Reste hors de PR.3 :
- Seul / Masquer, joueurs mis en évidence, porteur, clips en vue subjective (PR.4).
- File d'attente, plafond de disque, parcours du joueur, serveur hébergé (item 0.9).
- Le code de LevelUp : adaptateur `Source`, montage du Handler, page, export vidéo.
- Ses routes de connexion, de liste, de contexte, de scripts de caméra et d'export.

## 6. Questions pour le user

1. **Déplacer ses fichiers de routes, oui ou non ?** D-20 dit « sans déplacer un fichier ». Le serveur est en
   `package main` : aucune façade Go ne peut l'appeler sans le rendre importable. Trois voies :
   (a) déplacement mécanique vers `internal/server`, son exécutable et sa commande de build inchangés
   (recommandé ; coût : les rejeux sur sa prochaine publication suivent des fichiers renommés) ;
   (b) copie générée des fichiers dans un paquet miroir, tenue par un test de fraîcheur (aucun de ses
   fichiers ne bouge, mais environ 10 000 lignes en double qu'il ne fusionnera pas) ;
   (c) fonctions de construction seules, routes réécrites dans LevelUp (contraire à D-14).
2. **Le film sert-il à autre chose qu'à nommer la carte ?** D-24 dit que la scène lit le film dans l'archive.
   Avec le document fourni par la page (D-15), le premier morceau suffit. Si le user veut aussi ses champs
   propres (`killCauses`), il faut décoder une seconde fois chez lui, dans un processus à part.
