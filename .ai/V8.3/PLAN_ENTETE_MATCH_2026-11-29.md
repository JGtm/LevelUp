# Plan : en-tête de la fiche du match, image de carte en grand, onglets collants (8.3.0)

Objectif : refaire la partie haute de la fiche du match d'après la maquette validée par le user le
2026-11-29, avec la grande image de présentation que Halo publie pour chaque carte, une barre repliée
au défilement, et des onglets collants sur toutes les pages à onglets du site.

Critère de succès : sur la fiche d'un match de Halo Infinite, l'en-tête montre la grande image de la
carte (servie en WebP depuis le cache du serveur), toutes les informations de l'en-tête actuel, la
barre d'une ligne apparaît quand l'en-tête sort de l'écran et les onglets restent collés sous elle ;
les onglets des réglages, des séries temporelles, de l'aide et de l'administration restent collés en
haut au défilement ; CI verte sur `release/v8.3.0`.

- Maquette validée : https://claude.ai/artifact/LrEApDged5PJQ78EjKV7wW (option « image nette voilée »).
- Contrat d'exécution : skills `plan-execution` + `levelup-plan`. Statuts : `[x]` fait, `[~]` couvert
  ailleurs (référence), `[!]` non traité (justification écrite). Aucune case vide à la clôture.
- Ordre : une étape n'est close que gate passé ET cases statuées. Les pistes d'une même vague tournent
  en parallèle, chacune dans son worktree.
- Branches : LevelUp `feat/entete-match` (worktree `../LevelUp-wt-entete`, depuis
  `origin/release/v8.3.0`) ; une sous-branche par piste, `feat/entete-match-<piste>`, worktree
  `../LevelUp-wt-entete-<piste>`, sans jonction vers `data/`. Brique : clone `../halo-api`, branche
  `feat/image-hero`. Intégration des pistes dans `feat/entete-match`, puis fusion dans
  `release/v8.3.0` (CI verte). `main` reste le geste du user.
- Caches de compilation dédiés : `GOCACHE=%LOCALAPPDATA%\go-build-entete-<piste>`, nettoyés à la clôture
  de chaque piste (`scripts/disk-hygiene.ps1 -Lot entete-<piste> -Apply`).
- Reprise de session : lire les cases de ce fichier, puis `git log --oneline -15` sur
  `feat/entete-match` et `ListAgents`.

## Décisions

Tranchées par le user le 2026-11-29 (messages de la session), sauf mention « pilote ».

- D-1 Mise en page : la maquette, version compacte. Fil d'Ariane et navigation entre matchs sur une
  ligne au-dessus ; une carte d'en-tête avec titre, date, durée, playlist et boutons, puis une ligne de
  chiffres (résultat et badges, score et points aside, performance, mainmise, rang et sa barre) ; la
  ligne d'onglets dessous. AUCUNE information de l'en-tête actuel n'est retirée (le user : « je les
  veux toutes, on n'en retire pas »).
- D-2 Fond : l'image de la carte, nette, en plein cadre de la carte d'en-tête, sous un voile sombre
  (62 % dans la maquette). La vignette séparée disparaît ; le favori rejoint les boutons.
- D-3 Boutons et icônes : ceux de l'en-tête actuel, mêmes formes (carré à contour de 36 px) : icône du
  rejeu (`replay-*.png`, avec l'action de génération quand le rejeu n'existe pas), copie de
  l'identifiant, logo Halo Waypoint, exclusion, étoile du favori, bouclier du match classé. Aucune icône
  neuve. Seul ajout : un fond sombre léger sous les boutons pour la lisibilité sur l'image.
- D-4 Barre repliée : une ligne (hauteur de l'en-tête collant de la page d'une session), visible quand
  la carte d'en-tête est sortie de l'écran : navigation précédent / suivant et compteur, titre et
  rappel date · durée · playlist, résultat et score, points aside, badges, performance, mainmise et
  retournements, rang, CSR, écart et barre, boutons. Même fond image et voile.
- D-5 Onglets de la fiche du match : la ligne d'onglets habituelle, collée juste sous la barre repliée
  (sous le haut de page quand la barre n'est pas affichée). Jamais intégrée à la barre.
- D-6 Image : la grande image de présentation que Halo publie pour la carte (`images/hero.*`, mesurée
  1516 × 852 sur cinq cartes), à défaut une capture (`screenshot*`) ; jamais la miniature pour le fond
  si une grande image existe. Convertie en WebP par le serveur et gardée en cache sur le disque : jamais
  téléchargée à chaque affichage. Repli, dans l'ordre : miniature actuelle (`map_image_url`) sous le même
  voile, puis carte d'en-tête unie sans image.
- D-7 Brique `halo-api` : ajout sans rupture (nouvelle fonction et nouveau champ) ; le choix de la
  miniature (`BuildAssetImageURL`) ne change pas. Version `v1.1.0`, tag et release GitHub posés par la
  session (délégation du user aux sessions pour les briques).
- D-8 Onglets collants étendus aux pages du site qui ont leurs propres onglets : réglages, séries
  temporelles, aide, administration (le user : « sur l'app web c'est je pense nécessaire »). Même rendu
  sur le bureau. L'Escouade est hors périmètre : traitée par le plan des retours du 29/11 (D4).
- D-9 (pilote) Thème clair : la carte d'en-tête reste un bandeau sombre dans les deux thèmes (image sous
  voile sombre, texte clair), comme un visuel ; le reste de la page suit le thème. Le user peut revenir
  dessus à l'écran.
- D-10 (pilote) Titre sans grande image (Halo 5, ou carte sans image publiée) : le repli de D-6 ; le
  serveur ne sert le champ de la grande image que si le titre le déclare (capability), jamais par
  comparaison de slug.
- D-11 (pilote) Version : la 8.3.0 (branche de version en cours).

### Amendé le 2026-11-29 (après l'étape 0)

- D-9, D-10, D-11 validés par le user (« ok pour tes 3 choix »).
- D-12 (user) Tableaux avec une colonne Carte : image de la carte « fondue à droite » de la cellule
  (maquette https://claude.ai/artifact/M1prZPC4hvFWrHvtErHEGX, variante « Image fondue à droite ») :
  piste E, conception 0.7. Escouade (historique des synergies) traitée comme les autres (`full`).
- D-13 (pilote, mesuré) Format des images dérivées : JPEG par la bibliothèque standard (sortie 1 de
  l'alerte de 0.2), qualité 82. Mesuré le 29/11 sur Streets avec `image/jpeg` + `x/image/draw`
  (CatmullRom) : grande image 1516 px = 244 Ko (197 Ko en qualité 75) ; vignette 320 px = 13 à 14 Ko.
  Même ordre que le WebP avec perte de la maquette, sans dépendance neuve. Partout où ce plan écrit
  « WebP » pour la sortie du cache, lire JPEG (`.jpg`, `image/jpeg`).
- D-14 (pilote) Source des vignettes : l'image locale de `map_images_registry` (`static/maps`) réduite
  quand elle existe, la miniature Discovery sinon. Ainsi la démo et le hors-ligne ont leurs vignettes
  pour les cartes curées. (Remplace la question 6 de 0.7.)
- D-15 (user) Le même réglage d'image que l'Explorateur partout où sert son tableau (Carrière, onglet
  Progression des séries temporelles, recherche par joueur). Le réglage de l'Explorateur lui-même est
  en attente du user (fondu discret ou fond de cellule), maquette dense à l'appui : la piste E ne
  part qu'après sa réponse.
- D-16 (user) Séries temporelles : trois lignes collantes acceptées (onglets de section, filtres,
  onglets de la page).
- D-18 (user, amende D-8) L'Escouade ENTRE dans la piste D : même structure que les séries temporelles
  (onglets de section, barre des indicateurs et objectifs, onglets de la page), ses onglets collés sous
  la barre des indicateurs. Depuis le correctif D4 du plan des retours du 29/11 (commit `0e00369079`,
  déjà dans la base), la barre d'onglets de l'Escouade est sous cette barre mais n'est plus collante ;
  le test `SquadLayout.nav.test.tsx` qui vérifie l'absence de `.sticky` change en conséquence. La page
  Sessions a déjà son en-tête collant : hors périmètre.
- D-19 (user, tranche D-15) Tableau de l'Explorateur et tous ses usages (Explorateur en modes Matchs et
  recherche par joueur, session, Carrière, onglet Progression) : FOND DE CELLULE, pas le fondu. La
  cellule Carte porte l'image en `cover` (position `center 45%`) sous un voile sombre (55 % dans la
  maquette, jeton `scrim`), nom en texte clair (`on-scrim`) avec une ombre légère : un petit bandeau
  sombre dans les deux thèmes, comme l'en-tête (D-9). Largeur de colonne et troncature actuelles
  inchangées. Ligne sélectionnée : voile allégé (40 %) et un liseré intérieur de la couleur de
  sélection du thème, pour que la sélection reste visible sur cette cellule. Maquette : section
  « Explorateur : tableau dense », variante « Fond de cellule ». Dans la conception 0.7, la valeur
  `dense` de `mapThumb` désigne désormais ce traitement ; le fondu à droite (`full`) reste celui de
  l'historique des synergies de l'Escouade.
- D-20 (user) Arrondis : la norme de l'app, jamais les rayons des maquettes. `--radius` = 0,5 rem
  (`globals.css`). Carte d'en-tête et blocs : `rounded-lg` (comme `Card` / `SectionCard` et l'en-tête
  actuel) ; boutons carrés, champs, navigation : `rounded-md` (comme `ReplayLink` et l'en-tête collant
  de la session) ; badges et pastilles : le composant `Badge` (`rounded-full`) ; badge de domination :
  `DominanceBadgeInline` tel quel (`rounded`). Barre repliée pleine largeur et cellules de tableau :
  aucun arrondi. Aucune valeur arbitraire (`rounded-[…]`, `rounded-xl`, `rounded-2xl`) dans le code neuf.
- D-17 (pilote) Ordre d'intégration : B, C et E entrent ensemble dans `feat/entete-match` avant toute
  fusion dans la release (règle 18 : `map_hero_url` et `map_thumb_url` n'ont de lecteur qu'avec C et E).

## Effort et chemin critique

- Étape 0 (conception) : moyen. Bloque tout.
- Piste A (brique) : rapide. Bloque la piste B (montée du `require`).
- Piste B (serveur) : moyen. Son contrat d'API (champ servi + `generated.ts`) bloque la piste C.
- Piste C (en-tête web) : lourd.
- Piste D (onglets collants des autres pages) : rapide à moyen. Indépendante, part après l'étape 0.
- Chemin critique : 0 → A → B (contrat) → C → intégration → revue → fusion.

## Étape 0 : conception technique (Fable)

Livrable : la section « Conception » ci-dessous, remplie, sans question ouverte. Le pilote la relit avant
de lancer les pistes.

- [x] 0.1 Brique : signature de la fonction et du champ neufs, ordre de choix (hero, screenshot), tests.
- [x] 0.2 Serveur : comment la grande image est obtenue (appel authentifié Discovery déjà câblé pour
  la miniature, ou page publique anonyme), où vit le cache (chemin par `PathResolver`, desktop
  `DataRoot`), conversion WebP (`nativewebp`, déjà dans `go.mod`), route servie et ses en-têtes de
  cache, garde du catalogue (`assets.Gate`, versions jouées), compteurs et logs de dégradation.
- [x] 0.3 Contrat d'API : nom et forme du champ de l'en-tête, capability du titre (`capabilities.toml`),
  OpenAPI et `generated.ts`, lecteur de production (règle 18).
- [x] 0.4 Web : découpage des composants (fichiers ≤ 500 lignes), détection du repli (observateur
  d'intersection, pas d'écouteur de défilement), décalages collants avec la coquille de l'app
  (`SoloFiltersBar`, `PageHeader`, `STICKY_BELOW_TABS_CLASS`), tokens de couleur du bandeau (skill
  `color-tokens`), textes i18n neufs (fr, en), accessibilité (la barre repliée ne double pas les
  annonces), mouvement réduit.
- [x] 0.5 Pages de la piste D : pour chacune, le conteneur de défilement, le décalage, ce qui doit
  rester sous la ligne collante ; l'état de la question côté bureau (recherche dans `.ai/`, `docs/`,
  `apps/desktop/`).
- [x] 0.6 Tests et témoins par piste : commandes exactes des gates, tests à écrire, ce qui prouve que
  rien n'a changé ailleurs (miniatures des listes intactes, `BuildAssetImageURL` inchangée).

Gate : section « Conception » complète ; chaque item ci-dessus y renvoie ; aucune décision laissée à
une piste.

## Piste A : brique `halo-api` (Sonnet)

- [x] A.1 Fonction et champ neufs selon 0.1, tests unitaires (table de chemins réels relevés sur cinq
  cartes : Streets, Bazaar, Live Fire, Recharge, Aquarius).
- [x] A.2 README ou notes de version de la brique.
- [x] A.3 PR sur `JGtm/halo-api`, CI verte, squash-merge, tag `v1.1.0`, release GitHub
  (`gh release create v1.1.0 -R JGtm/halo-api --title v1.1.0 --generate-notes --verify-tag`).

Gate : `go test ./...` et `go vet ./...` dans le clone ; CI du dépôt verte ; `git tag` montre `v1.1.0`.

## Piste B : serveur LevelUp (Sonnet)

- [x] B.1 `go get github.com/JGtm/halo-api@v1.1.0` et `make tidy`.
- [x] B.2 Obtention, conversion WebP et cache de la grande image selon 0.2, avec tests.
- [x] B.3 Champ de l'en-tête et capability selon 0.3 ; OpenAPI ; `make generate-types`. Commit du
  contrat en premier, signalé au pilote (débloque la piste C).
- [x] B.4 Tests handlers et service selon 0.6.

Gate : `go test` des paquets touchés et de `internal/archlint/` ; `go test ./contracttest/...` ;
golangci-lint sur les paquets touchés (0 nouveau constat) ; `make check-types`.

## Piste C : en-tête web de la fiche du match (Sonnet)

Part dès le commit de contrat de B.3.

- [x] C.1 Carte d'en-tête selon D-1 à D-3 et 0.4 (image, voile, repli de D-6).
- [x] C.2 Barre repliée selon D-4.
- [x] C.3 Onglets collants de la fiche selon D-5.
- [x] C.4 Textes i18n neufs dans chaque langue de `config/locales.toml`.
- [x] C.5 Tests : mise à jour de `MatchHeader.test.tsx` et des tests de la page (toutes les
  informations présentes, repli image, barre repliée), aucun test supprimé sans justification écrite.

Gate : `npx vitest run src/features/match-view --maxWorkers=2` ; `make check-types` ; lint web ;
`node tools/lint-cross-feature-imports.mjs` ; gardes `*.guard.test.ts` concernées.

## Piste D : onglets collants des autres pages (Sonnet)

- [x] D.1 Réglages.
- [x] D.2 Séries temporelles.
- [x] D.3 Aide.
- [x] D.4 Administration.
- [x] D.5 Tests ou garde selon 0.5 et 0.6 (dans chaque commit de page ; vérifié par le pilote : typecheck propre, lint 0 erreur, 1 502 tests verts sur les dossiers touchés, 3 gardes en délai dépassé identiques sur la release).
- [x] D.6 Escouade (D-18) : onglets collés sous la barre des indicateurs et objectifs.

Gate : `npx vitest run` sur les dossiers des quatre pages `--maxWorkers=2` ; `make check-types`.

## Piste E : image de carte dans les tableaux (Sonnet)

Part après le commit de contrat de B.3 (réglage de l'Explorateur tranché : D-19).

- [x] E.1 Composant `MapNameCell` et masque (conception 0.7).
- [x] E.2 Historique des synergies de l'Escouade (`full`).
- [x] E.3 Tableau de l'Explorateur et ses usages (session, Carrière, Progression, recherche par joueur),
  réglage selon la réponse du user.
- [x] E.4 Tests et gate de 0.7.

## Intégration, revue, fusion (pilote, revue Fable)

- [x] I.1 Fusion des pistes B, C, D dans `feat/entete-match` ; branches de piste supprimées.
- [x] I.2 Gates globaux une fois : `npx vitest run` complet, `make check-types`, lint web,
  `cd apps/go-api && go test ./...`, golangci-lint (ratchet).
- [x] I.3 Revue adversariale Fable du diff cumulé (une ronde, P0/P1 corrigés, P2 au backlog).
- [x] I.4 Fusion dans `release/v8.3.0`, CI verte (`gh run list --branch release/v8.3.0 --workflow CI --limit 1`).
- [x] I.5 Lignes de contrôle à l'écran dans l'artefact des vérifications (en-tête, repli et image,
  barre repliée, onglets collants des cinq pages, thème clair, match Halo 5).
- [x] I.6 Journal (`.ai/thought_log.md`), registre des reports, plan archivé.

## Conception

Rédigée par l'étape 0 le 2026-11-29, sur lecture du code de `feat/entete-match` (`4f9f2cfe33`) et du
clone `../halo-api` (`v1.0.1`). « Vérifié » = relu dans le fichier cité ; « déduit » = raisonné, avec ce
qui le vérifierait. Chemins Go relatifs à `apps/go-api/`, chemins web relatifs à `apps/web/src/`.

### Alerte : l'encodeur WebP du dépôt ne sait pas compresser avec perte (touche D-6 et 0.7)

- Vérifié : `github.com/HugoSmits86/nativewebp v1.3.0` (`go.mod`) n'écrit que du WebP SANS perte
  (`writer.go`, `Options{UseExtendedFormat, CompressionLevel}`, aucune qualité ; `cmd/mapfond-webp/roundtrip.go`
  le dit aussi). Le fichier de la maquette (`streets_hero.webp`, 198 158 octets, en-tête `VP8X`) et les
  vignettes de 7 à 14 Ko viennent d'un encodeur AVEC perte, hors du dépôt.
- Déduit : en sans perte, une image de 1516 × 852 pèserait de l'ordre de 1,5 à 2 Mo (et une source JPEG
  de 158 Ko, comme le `hero.jpg` de Live Fire, grossirait d'un facteur 10) ; une vignette de 320 px, de
  l'ordre de 100 Ko. Vérification : encoder les fichiers du dossier de la maquette avec `nativewebp`.
- Conséquence : « WebP léger » (198 Ko, 7 à 14 Ko) est impossible avec les dépendances actuelles. Trois
  sorties, à trancher par le user AVANT B.2 (rien d'autre dans cette conception n'en dépend : l'encodage
  tient dans un seul fichier, `internal/assets/map_image_encode.go`, et deux constantes) :
  1. JPEG par la bibliothèque standard (`image/jpeg`), qualité 82 (grande image) et 80 (vignette). Aucune
     dépendance neuve. Poids déduit : 250 à 350 Ko et 12 à 20 Ko. Écart avec D-6 : ce n'est pas du WebP.
     RECOMMANDÉE.
  2. WebP avec perte par une dépendance neuve. Candidat vu : `github.com/gen2brain/webp` (v0.6.4 existe,
     vérifié par `go list -m`), mais son `go.mod` exige `ebitengine/purego` : il charge peut-être une
     bibliothèque `libwebp` du système, ce qui ne tiendrait ni dans l'image Docker ni sur le bureau sans
     la livrer. Non vérifié : à instruire (licence, build sans cgo, poids du binaire) avant tout choix.
  3. WebP sans perte par `nativewebp` : lettre de D-6 respectée, poids multiplié par 8 à 10. Déconseillée.
- La suite écrit « format de sortie » : `.jpg` / `image/jpeg` en sortie 1, `.webp` / `image/webp` en
  sorties 2 et 3. Les URL servies n'ont pas d'extension : le choix ne touche ni le contrat ni le web.

### 0.1 Brique `halo-api` (piste A)

Fichier `infinite/discovery.go`, ajout sans rupture :

- `func BuildAssetHeroURL(prefix string, relPaths []string) string` : fonction pure. Ne retient que les
  chemins d'image (`.jpg`, `.jpeg`, `.png`, `.webp`, casse ignorée, espaces rognés). Ordre : le premier
  chemin dont le nom contient `hero` ; à défaut le chemin contenant `screenshot` le plus petit dans
  l'ordre lexical (donc `screenshot1` avant `screenshot2`) ; sinon `""`. Jamais `thumbnail`, jamais une
  autre image (D-6 : le repli sur la miniature est fait par le web). `prefix` vide ou liste vide : `""`.
  Barre finale du préfixe ajoutée si absente (même règle que `BuildAssetImageURL`). Le prédicat d'image
  et l'ajout de la barre sont extraits en deux fonctions privées (`estCheminImage`, `joindrePrefixe`) que
  `BuildAssetImageURL` appelle aussi : son comportement ne change pas (témoin :
  `TestBuildAssetImageURL` inchangé et vert).
- Champ `HeroURL string` (`json:"-"`) sur `DiscoveryAsset`, rempli par `FetchAsset` avec
  `BuildAssetHeroURL(raw.Files.Prefix, raw.Files.FileRelativePaths)`. Commentaire : « URL CDN de la grande
  image de présentation (`hero`, à défaut `screenshot`) ; vide si l'actif n'en publie pas ».
- Téléchargement : aucune fonction neuve. LevelUp utilise `(*Client).DownloadBlob(ctx, url, 0)` (vérifié :
  GET sans jeton, garde du `Doer`, reprise de la politique du client). A.2 ajoute une phrase au commentaire
  d'en-tête de `infinite/blob.go` : la fonction sert aussi les images du stockage UGC.
- Tests (`infinite/discovery_image_test.go`, table) : les cinq listes réelles du plan, attendus Streets
  `images/hero.png`, Bazaar `images/hero.png`, Live Fire `images/hero.jpg`, Recharge `images/hero.jpg`,
  Aquarius `images/hero.png` ; plus : sans `hero` avec `screenshot2` puis `screenshot1` → `screenshot1` ;
  miniature seule → `""` ; `HERO.PNG` en majuscules → retenu ; `hero.mvar` → ignoré ; préfixe sans barre ;
  préfixe vide. Et dans `services_economie_test.go` (test de `FetchAsset` existant, ligne 109) : assertion
  de `HeroURL` ajoutée. Référence consultée, non copiée : `installation-08/internal/haloapi/context.go`
  (`mapImageRank`, qui retombe sur la miniature : écart voulu ici).
- README : ligne « Install » passée à `@v1.1.0`, une phrase sous `infinite` (« map hero image URL »).

### 0.2 Serveur (piste B)

Une seule mécanique pour les deux tailles (grande image de l'en-tête, vignette des tableaux de 0.7) : deux
kinds du paquet `internal/assets`, servis par le flux existant `Gate` → `DefaultResolver` →
`LocalFSStore`. Rien n'est ajouté au handler hors deux trampolines.

Obtention. Appel authentifié Discovery déjà câblé (jetons du pool par `reg.AnyPlayerTokens`), puis
téléchargement anonyme du blob. La page publique de Waypoint n'est pas retenue (analyse de HTML, fragile).

- `internal/games/halo_infinite/haloadapter/discovery.go` : méthode neuve
  `func (p *Provider) FetchMapImage(ctx context.Context, mapID, versionID string, grande bool) ([]byte, error)` :
  `FetchAsset(ctx, AssetTypeMap, "", mapID, versionID, "en-US")`, puis URL = `a.HeroURL` si `grande`, sinon
  `a.ImageURL` ; URL vide → `(nil, nil)` ; sinon
  `p.api(ctx, surfaceAPIBlob, infinite.RetryDiscovery()).DownloadBlob(ctx, url, 0)`. La surface
  `halo_api.download_blob` existe (`haloadapter/doer.go`) : en démo `netguard` refuse avant toute requête.
- `internal/assets/fetcher_discovery_map_variants.go` (neuf, ≤ 150 lignes) :
  - `type MapImageBytesFetcher func(ctx context.Context, titleID, mapID, versionID string, grande bool) ([]byte, error)` ;
  - `type MapVersionResolver func(ctx context.Context, titleID, mapID string) (versionID string, ok bool, err error)` ;
  - `func NewDiscoveryMapVariantFetcher(fetch MapImageBytesFetcher, version MapVersionResolver) Fetcher`,
    `Supports` : `KindMapHero` et `KindMapThumb`.
  - `Fetch` : version = `ref.Variant` ; vide (cas de la vignette) → `version(ctx, ref.TitleID, ref.ID)`,
    absente → `ErrNotFound`. `fetch == nil` → `ErrNotFound`. Appel de `fetch` sous
    `context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)` : un demandeur parti n'annule pas le
    travail partagé par `singleflight`. Erreur → `ErrUpstreamUnavailable` enveloppée ; octets vides →
    `ErrNotFound` ; plus de `mapImageMaxBytes = 16 << 20` → `ErrNotFound` journalisé en `Warn`.
    Puis `encodeMapImage` ; échec de décodage → `Warn` (`ref.LogAttrs()`, `err`) et `ErrNotFound` (mémorisé
    10 min par la porte : pas de rafale).
  - Résultat : `BinaryPayload{ContentType, Bytes, ETag: contentHash(bytes)}`.
- `internal/assets/map_image_encode.go` (neuf) :
  `func encodeMapImage(raw []byte, largeurMax int) (out []byte, mime string, err error)`. `image.DecodeConfig`
  d'abord : refus au-delà de 4096 × 4096. Décodage par `image.Decode` (imports anonymes `image/png`,
  `image/jpeg`, `golang.org/x/image/webp`). Réduction seulement si la largeur dépasse `largeurMax`
  (`golang.org/x/image/draw.CatmullRom`, hauteur au prorata) ; jamais d'agrandissement. Constantes :
  `mapHeroMaxWidth = 1600` (les 1516 px mesurés passent tels quels), `mapThumbWidth = 320`,
  `mapHeroQuality = 82`, `mapThumbQuality = 80`. Encodage : selon la sortie retenue de l'alerte.
- `internal/assets/kinds.go` : `KindMapHero Kind = "map-hero"`, `KindMapThumb Kind = "map-thumb"`, ajoutés à
  `allKinds` et `IsBinary`. `store_localfs.go` : `extensionForKind` rend l'extension du format de sortie
  pour ces deux kinds ; `detectContentType` reconnaît le WebP (`RIFF` + `WEBP` aux octets 8 à 12,
  constante `MimeImageWebP`) si la sortie est WebP.
- Cache : `{CacheRootDir}/map-hero/{titre}/{mapID}.{versionID}.<ext>` et
  `{CacheRootDir}/map-thumb/{titre}/{mapID}.<ext>` (`LocalFSStore.Path`, racine `PathResolver.CacheRootDir()`
  = `DataRoot/cache` : vérifié, bon sur le bureau). Écriture atomique existante (`.tmp` puis renommage).
  Une vignette par carte (toutes versions confondues), une grande image par version.
- Concurrence : `DefaultResolver.Get` passe par `singleflight` sur `ref.String()` (vérifié) : deux requêtes
  simultanées = un seul appel Discovery, un seul encodage, une seule écriture.
- Version de la vignette : `internal/assets/played_map_versions.go`, méthode neuve
  `func (p *PlayedMapVersions) AnyVersion(ctx context.Context, titleID, mapID string) (string, bool, error)` ;
  `playedVersionSet` gagne `byMap map[string]string` (carte → plus grande version dans l'ordre lexical,
  choix stable), rempli dans `reload`. Même attente partagée que `Played` (extraire l'attente du vol en
  une méthode privée commune). `assets.New` passe `played.AnyVersion` au fetcher (nil sans
  `cfg.PlayedMapVersions`).
- Catalogue (`catalog.go`, `Classify`) : `KindMapHero` → `classifyMap` tel quel (mêmes verdicts que la
  miniature : version courante ou jouée = connue ; version jamais jouée d'une carte connue = appelant de
  confiance seulement ; carte inconnue = refus mémorisé). `KindMapThumb` (sans version) → fonction neuve
  `classifyMapThumb` : `VerdictKnown` si la carte est au catalogue (`presence` des trois sondes de carte)
  OU si `AnyVersion` en trouve une ; base illisible → `VerdictUnavailable` ; sinon `VerdictUnknown`.
- Câblage : `AssetConfig.MapImageBytesFetcher` (champ neuf, `wire.go`), ajout du fetcher à `multiFetcher`.
  Fermeture construite dans un fichier neuf `internal/api/map_images_wire.go` (`server_apiv1.go` fait déjà
  1 770 lignes : ne pas l'allonger au-delà de l'appel)
  `func mapImageBytesFetcher(reg *wire.ServiceRegistry, p *haloadapter.Provider, capsFor func(titleID string) games.CapabilityMap) assets.MapImageBytesFetcher` :
  titre sans `games.CapMapDerivedImages` → `(nil, nil)` (donc `ErrNotFound`, aucun appel) ; sinon jetons
  par `reg.AnyPlayerTokens`, puis `p.WithTokens(tokens).FetchMapImage(...)`. `capsFor` : lecture de la
  `CapabilityMap` de l'adaptateur de données du titre (modèle : `ServiceRegistry.engagementCapabilityFor`,
  `wire/registry_pages.go:245`) ; ajouter l'accesseur exporté
  `func (r *ServiceRegistry) CapabilitiesForTitle(slug string) games.CapabilityMap` dans
  `wire/registry_accessors.go`.
- Routes (`server_apiv1.go`, à côté de la ligne 774) et handlers (`handlers/assets.go`) :
  - `GET /api/v1/assets/maps/{title_id}/{map_id}/hero?v=` → `(*AssetHandler).GetMapHero` : `v` OBLIGATOIRE et
    UUID (`analysis.IsRawAssetUUID`), sinon 400 ;
  - `GET /api/v1/assets/maps/{title_id}/{map_id}/thumb` → `(*AssetHandler).GetMapThumb` : pas de `v`.
  - Les trois handlers de carte partagent une fonction privée `serveMapAsset(w, r, kind, version)` (le
    corps actuel de `GetMapImage`, qui garde son comportement).
- En-têtes : ceux de `serveResolved` → `servirBlobAvecETag` : `Cache-Control: public, max-age=86400`, ETag
  fort, 304 sur `If-None-Match`. Pas d'`immutable` : un changement d'encodage doit pouvoir atteindre les
  navigateurs en un jour.
- Statuts : 200 ; 404 (carte ou version inconnue, pas de grande image, image illisible, titre sans la
  capability) ; 502 (pas de jeton, Discovery ou CDN en panne, démo : `netguard`). Le web traite 404 et 502
  de la même façon (repli de D-6).
- Hors ligne et démo : aucun appel sortant (garde `netguard` de la brique), aucune écriture de cache en
  démo (invariant de `demo_offline_no_persist_test.go`, à étendre aux deux kinds) ; une image déjà en
  cache est servie sans réseau (bureau hors ligne compris) ; sinon 502 et repli.
- Journal et compteurs : ceux du resolver (`assets: cache_miss`, `fetch_ok`, `fetch_error`, `Metrics` par
  kind). Aucune erreur avalée : chaque dégradation ci-dessus est journalisée avant le repli.
- Garde-rails à tenir : `platform/netguard/netguard_coverage_test.go` (le fetcher neuf n'émet pas lui-même,
  il passe par la fermeture ; si le garde le réclame, y inscrire le fichier avec sa date),
  `archlint/haloapi_doer_garde_test.go` (la méthode neuve utilise `p.api`), aucune lecture d'environnement,
  aucun slug comparé.
- Coût connu, accepté : une carte sans grande image redemande Discovery au plus une fois par 10 minutes
  et par carte (refus mémorisé de la porte), seulement quand sa fiche est ouverte.

### 0.3 Contrat d'API (piste B, commit de contrat en premier)

- Capability : `CapMapDerivedImages CapabilityKey = "map.derived_images"`, déclarée dans un fichier neuf
  `internal/games/capabilities_map_images.go` (`adapter.go` fait 528 lignes : ne pas l'allonger), ajoutée
  à `AllCapabilityKeys()` (`games/capabilities.go`), à la table en dur de
  `games/halo_infinite/adapter_data.go` (`CapSupported`) et à
  `config/titles/halo_infinite/mappings/capabilities.toml` (`"map.derived_images" = "supported"`, avec un
  commentaire d'une ligne). Halo 5 et `synthetic_title_b` ne la déclarent pas. Sens : « le titre publie
  les images de ses cartes dans Discovery UGC ; LevelUp en sert la grande image et la vignette ».
- Grande image : `MatchMetaRaw.MapHeroURL *string` (`domain/match_view_raw.go`) et
  `MatchViewHeader.MapHeroURL *string` avec `json:"map_hero_url,omitempty"` (`domain/match_view.go`, sous
  `MapImageURL`). Rempli dans `MatchViewRepo.GetMatchMeta` (`platform/duckdb/match_view_repo.go`, bloc
  `if row.MapAssetID != nil`) quand l'option `WithMapDerivedImages(enabled bool)` est active
  (`match_view_repo_options.go`) ET que `MapVersionID` est connu : valeur
  `/api/v1/assets/maps/{slug}/{mapID}/hero?v={versionID}`. Câblage : `wire/registry.go`,
  `newMatchViewRepo`, `.WithMapDerivedImages(r.capabilitiesForPDB(pdb).Has(games.CapMapDerivedImages))`.
  Copie dans l'en-tête : première ligne de `applyMatchHeaderMapImage`
  (`service/match_view_builders_header.go`), avant la cascade de la miniature, qui ne change pas.
- Vignette (0.7) : champ `MapThumbURL *string` avec `json:"map_thumb_url,omitempty"` sur
  `domain.MatchHistoryRow`, `domain.SessionDetailMatchRow` et `domain.SquadMatchHistoryRow`. Valeur
  `/api/v1/assets/maps/{slug}/{mapID}/thumb`. Type neuf dans `internal/domain/map_images.go` :
  `type MapThumbURLFunc func(mapID string) string`, méthode `func (f MapThumbURLFunc) Ptr(mapID string) *string`
  (nil si `f` est nil, si `mapID` est vide ou si l'URL est vide). Les trois constructeurs de ligne
  appellent `Ptr` : `service/match_history_service_enrich.go:226` (identifiant : `MapID` de la ligne
  brute, `domain/match_history.go:24`), `service/session_page_service.go:699` (`row.MapID`,
  `legacymatch.StatsMatchRow`), `service/teammates/teammates_service_assets.go:335` (`m.MapID`). Chaque
  service reçoit la fonction par une option `WithMapThumbURL(fn domain.MapThumbURLFunc)` ; le câblage la
  fournit par `func (r *ServiceRegistry) mapThumbURLFor(pdb *duckdb.PlayerDB) domain.MapThumbURLFunc`
  (`wire/registry.go`), nil quand le titre n'a pas la capability. Aucune requête SQL ne change.
- Les deux formats d'URL vivent une seule fois, dans `internal/assets/static/urls.go` :
  `func MapHeroURL(titleSlug, mapID, versionID string) string` et
  `func MapThumbURL(titleSlug, mapID string) string` (le dépôt de vue match et le câblage les appellent ;
  `platform/duckdb` et `service` importent déjà ce paquet).
- OpenAPI : `make openapi-gen`, puis `make generate-types` ; `make openapi-check` vert. Jamais d'édition à
  la main de `api/openapi.yaml` ni de `generated.ts`.
- Règle 18 : `map_hero_url` est lu par `MatchHeader.backdrop.tsx` (piste C), `map_thumb_url` par
  `MapNameCell` (piste E). Tant que les pistes C et E ne sont pas fusionnées, les champs n'ont pas de
  lecteur : les pistes B, C et E entrent ensemble dans `feat/entete-match` (I.1), jamais B seule dans la
  version.
- Langue : aucune (URL sans libellé, pas de clé de cache par langue).

### 0.4 Web : en-tête de la fiche du match (piste C)

Constats (vérifiés) : la page défile dans `<main class="flex-1 overflow-y-auto">`
(`components/shell/AppShell.tsx:103`) ; sur la route du match ni `SectionHeader` ni `SoloFiltersBar` ne
s'affichent (`sectionWithHeader` ne reconnaît que les sections de la navigation, `routeShowsSoloFilters`
que `/stats/…`) : le haut collant de la fiche est donc `top: 0`. Les jetons `--scrim` et `--on-scrim`
existent (`styles/globals.css`, noir et blanc dans les deux thèmes), classes `bg-scrim/NN`,
`text-on-scrim`.

Découpage (`features/match-view/`, chaque fichier ≤ 500 lignes, chaque fonction ≤ 80) :

| Fichier | Rôle |
|---|---|
| `MatchHeader.tsx` (existant) | `MatchBreadcrumb` reçoit l'emplacement `action` déjà prévu : la navigation entre matchs passe sur la ligne du fil (D-1). `MatchNavigationBar` devient `MatchNavInline` (deux boutons carrés de 32 px, compteur, « Quitter le contexte ») ; sa logique sort dans le hook ci-dessous. |
| `useMatchNavigation.ts` (neuf) | Tout l'état de l'actuelle `MatchNavigationBar` (voisins, pas en attente, raccourcis clavier, libellé du compteur, sortie de contexte). Monté UNE fois par `MatchViewPage`, son résultat est passé au fil et à la barre repliée : un seul écouteur de clavier. |
| `MatchHeader.card.tsx` (existant, réécrit) | `MatchHeaderCard` : état (mutations favori et exclusion, copie, boîte de confirmation) et assemblage : fond, ligne titre et boutons, ligne de chiffres. Retire `MapImageSection`. Garde `RankedIcon` et `DominanceBadgeInline` exportés. |
| `MatchHeader.backdrop.tsx` (neuf) | `MatchHeaderBackdrop({ heroUrl, thumbUrl, children, className })` : conteneur `relative overflow-hidden bg-scrim text-on-scrim`, `<img alt="" aria-hidden>` en `absolute inset-0 h-full w-full object-cover object-[center_45%]`, voile `absolute inset-0 bg-scrim/60`, contenu en `relative`. Cascade de D-6 par état local : `heroUrl`, puis sur `onError` `thumbUrl`, puis aucune image (bandeau uni). Sert la carte ET la barre repliée. |
| `MatchHeader.actions.tsx` (neuf) | `MatchHeaderActions` : favori (étoile, sorti de l'image), rejeu (`ReplayLink`), copie, Waypoint, exclusion. Mêmes icônes SVG et PNG qu'aujourd'hui. Prop `size: 'md' \| 'sm'` (36 px, 32 px dans la barre). |
| `MatchHeader.onImage.ts` (neuf) | Constantes de classes du bandeau : `ON_IMAGE_ICON_BUTTON_CLASS` (`inline-flex items-center justify-center rounded-md border border-on-scrim/20 bg-scrim/45 text-on-scrim transition-colors hover:bg-scrim/70 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring`), `ON_IMAGE_MUTED_CLASS` (`text-on-scrim/75`), `ON_IMAGE_RULE_CLASS` (`border-on-scrim/10`). |
| `MatchHeader.stats.tsx` (neuf) | `MatchHeaderStats` : la ligne de chiffres en grille (`grid-cols-[auto_auto_auto_auto_1fr]`, repli en `flex-wrap` sous `lg`), fond `bg-scrim/35`, filet haut. Cellules : Résultat (issue, badge de domination, prolongation), Score (libellé, aside des manches et des points : `ScoreRoundsAside` déplacé ici), Performance, Mainmise (`LeadShareBlock`), Rang. |
| `MatchHeader.perfRank.tsx` (existant) | Le calcul de la barre de rang sort dans `rankProgress(rank)` (fonction pure du même fichier) ; `RankCell` (icône, palier, CSR, écart, barre) remplace `PerfRankRow`, avec une prop `compact` pour la barre repliée (barre de 48 px, sans libellés de bornes). |
| `MatchHeader.foldedBar.tsx` (neuf) | `MatchFoldedBar` : une ligne `h-14` (hauteur de l'en-tête collant de la session, `SessionDetailPage.tsx`), même `MatchHeaderBackdrop`, contenu de D-4 dans l'ordre de la maquette. |
| `useHeaderFolded.ts` (neuf) | `useHeaderFolded(ref: RefObject<HTMLElement \| null>): boolean`. |
| `MatchViewPage.tsx` (existant) | Monte le hook de navigation, la référence de la carte, la barre repliée, et remplace sa ligne d'onglets par `StickyTabBar` (0.5). |

- Icônes à deux variantes : dans le bandeau (toujours sombre, D-9), `ReplayLink` et `WaypointLink`
  reçoivent une prop `onImage?: boolean` qui force la variante blanche (`themedIconSrc('replay', 'dark')`,
  `waypointLogoSrc('dark')`) et la classe `ON_IMAGE_ICON_BUTTON_CLASS`. `ReplayGenerateAction`
  (`features/_shared/replayGeneration/`) reçoit une prop facultative `triggerClassName` appliquée à son
  bouton en ligne ; sans elle, rendu inchangé. Les boutons `Button variant="outline"` de la carte
  deviennent des `<button>` portant la classe du bandeau (même taille, même contour).
- Couleurs : aucune valeur hexadécimale neuve. Table de traduction de la maquette : fond et voile →
  `bg-scrim`, `bg-scrim/60` ; texte → `text-on-scrim` ; texte secondaire → `text-on-scrim/75` ; filets et
  contours → `border-on-scrim/10` et `/20` ; fond des boutons → `bg-scrim/45` ; bande des chiffres →
  `bg-scrim/35` ; issue, score et performance → les jetons déjà servis (`outcome_color_token`,
  `performance_color_token` par `tokenCssVar`) ; domination → `DOMINANCE_COLOR_TOKENS` ; prolongation →
  `OVERTIME_COLOR_TOKEN` ; barre de rang → `divergent-pos` / `divergent-neg` / `divergent-neutral`, rail
  `bg-on-scrim/15` ; contour d'exclusion → `text-destructive border-destructive/50`. L'étoile garde ses
  deux `color-allow(hex)` existants, déplacés tels quels. Contraste : le texte secondaire reste à 75 %
  d'opacité au minimum sur le voile. Gate : `npm run lint:colors`.
- Repli (barre) : `useHeaderFolded` pose un `IntersectionObserver` (racine `null`, seuil 0) sur la carte
  d'en-tête ; replié = `!entry.isIntersecting && entry.boundingClientRect.bottom <= 0`. Sans
  `IntersectionObserver` (jsdom) : `false`. Aucun écouteur de défilement.
- Collant : premier enfant de la racine de la page, un ancrage `sticky top-0 z-30 h-0` ; dedans la barre
  en `absolute inset-x-0 top-0`. Cachée : `invisible -translate-y-full opacity-0` et attribut `inert` ;
  visible : sans ces classes. Transition `transition-[transform,opacity] duration-200 motion-reduce:transition-none`.
  Onglets : `StickyTabBar` avec `top={folded ? '3.5rem' : 0}` et `z-20` (sous la barre). La zone de
  messages `MatchNotices` reste entre la carte et les onglets, non collante.
- Accessibilité : un seul `h1` (celui de la carte). La barre repliée est un `div role="region"` nommé
  (`match_view.header.folded_bar_aria`) ; ses textes (titre, date, score, chiffres) sont dans des groupes
  `aria-hidden="true"` puisqu'ils doublent la carte, ses boutons gardent leurs noms accessibles ; `inert`
  quand elle est cachée (ni focus ni lecture). Aucune zone `aria-live`. L'image de fond est décorative.
  Ordre de tabulation : fil, navigation, boutons de la carte, onglets.
- i18n : clés neuves dans `lib/i18n/manifests/match_view.toml`, en `fr` et `en` (les deux langues de
  `config/locales.toml`), puis `node apps/web/scripts/build_i18n_manifests.mjs` :
  `match_view.header.result_label` (« Résultat » / « Result »), `match_view.header.score_label`
  (« Score » / « Score »), `match_view.header.score_rounds_label` (« Score en manches » / « Score in
  rounds »), `match_view.header.folded_bar_aria` (« Résumé du match » / « Match summary »). Tous les autres
  libellés existent (`t.performance`, `t.rank`, `LEAD_SHARE_TEXT`, boutons, navigation).
- Halo 5 et repli : `map_hero_url` absent → la carte part directement de `map_image_url` sous le même
  voile ; sans image, bandeau uni `bg-scrim`.

### 0.5 Onglets collants (pistes C et D)

Pages à onglets propres (vérifié par recherche de `activeTab`, `role="tab"` et `TABS` dans `features/`,
`components/` et `routes/`) : fiche du match, réglages, séries temporelles, aide, administration. Aucune
autre page n'échappe ; les cinq autres fichiers à `role="tab"` sont des volets ou des fenêtres
(`AssetPanelContent`, `CareerHighlightMatchesSection`, `FeedbackDrawer`, `ReplayRubricTabs`,
`SpartanCustomizerModal`), hors sujet. L'Escouade reste hors périmètre (D-8).

Composant partagé (cinq copies du même balisage : règle des trois copies) :
`components/foundations/StickyTabBar.tsx`.

- `StickyTabRow({ top = 0, bleed = false, className, children })` : enveloppe
  `sticky z-20 bg-background px-6` (`-mx-6` si `bleed`), `style={{ top }}`.
- `StickyTabBar<K extends string>({ tabs, active, onChange, ariaLabel, top, bleed })`, avec
  `tabs: readonly { id: K; label: ReactNode }[]` : `role="tablist"`, boutons `role="tab"`,
  `aria-selected`, hauteur `PAGE_HEADER_TABS_HEIGHT_CLASS`, style de `PageHeaderTabStrip` (soulignement
  `border-primary`, `text-foreground`), défilement horizontal sans barre visible.
- Garde `components/foundations/stickyTabBar.guard.test.ts` : (1) les cinq fichiers de page importent
  `@/components/foundations/StickyTabBar` ; (2) aucun `.tsx` de `features/` ne contient `role="tab"` hors
  d'une liste datée (les cinq volets et fenêtres ci-dessus, `2026-11-29`).

| Page | Conteneur de défilement | Collage | Changement |
|---|---|---|---|
| Fiche du match (`MatchViewPage.tsx`, piste C) | `main` de la coquille | `top: 0`, ou `3.5rem` sous la barre repliée | `StickyTabBar` à la place des `Button` |
| Réglages (`settings/SettingsPage.tsx`) | `main` | `top: 0` | `StickyTabBar` ; le bandeau de démo et `SaveStatusBadge` restent au-dessus, non collants |
| Aide (`help/HelpPage.tsx`) | `main` | `top: 0`, `bleed` (la page a `p-6`) | `StickyTabBar` ; la barre de recherche collante de `help/GlossaryTab.tsx:135` passe de `top-0` à `STICKY_BELOW_TABS_CLASS` |
| Administration (`admin/AdminLayout.tsx`) | `main` | `top: 0`, `bleed` | `StickyTabRow` autour du `<nav>` existant (liens de route et pastilles gardés) ; le titre et « Retour » défilent |
| Séries temporelles (`timeseries/TimeseriesPage.tsx`) | `main` | sous les onglets de section ET le bandeau des filtres : `calc(2.75rem + hauteur mesurée)` | `StickyTabBar` avec `top` rendu par le hook ci-dessous ; le bloc `SessionBriefing` défile |

- Séries temporelles : la page vit sous `PageHeader` (onglets de section collants, 44 px) et
  `SoloFiltersBar` (collant, hauteur variable). `SessionDetailPage.tsx:110-125` mesure déjà ce bandeau.
  Cette mesure sort dans `components/shell/useStickyTopBelowFilters.ts`
  (`useStickyTopBelowFilters(rootRef): string`, valeur CSS de `top`) ; `SessionDetailPage` et
  `TimeseriesPage` l'utilisent tous deux (pas de deuxième copie ; le rendu de la session ne change pas,
  témoin : ses tests). Conséquence à voir à l'écran : sur cette page, trois lignes collantes empilées
  (environ 180 px).
- Tout ce qui est collant plus bas dans ces pages doit se décaler de la hauteur des onglets : relevé fait,
  seul `GlossaryTab` est concerné.
- Harmonisation assumée : les quatre lignes d'onglets à boutons prennent le style de `PageHeader` (elles
  en avaient quatre légèrement différents).
- Bureau : recherche dans `.ai/`, `docs/` et `apps/desktop/`. Aucune conception propre au bureau n'existe.
  Trouvé : l'en-tête de `PageHeader.tsx` (« site hébergé et application de bureau, même rendu », ligne
  d'onglets collante `top-0`) ; l'entrée du journal ligne 1962 (ligne d'onglets réservée partout et
  collante) ; `docs/CHANGELOG.md:320` ; `.ai/archive/V8/PLAN_DESKTOP_2026-11-01.md` cite le mot « collant »
  sans traiter les onglets des pages ; `apps/desktop/` ne contient rien sur le sujet (la coquille
  n'affiche que la page web). La piste D n'a donc rien de particulier à faire pour le bureau.

### 0.6 Tests, témoins et gates

Piste A (dans `../halo-api`) : tests de 0.1. Gate : `go test ./...` ; `go vet ./...` ; CI du dépôt ;
`git tag -l v1.1.0`. Témoin : `TestBuildAssetImageURL` non modifié et vert.

Piste B. Tests à écrire :
- `assets/fetcher_discovery_map_variants_test.go` : grande image trouvée ; pas de grande image →
  `ErrNotFound` ; erreur amont → `ErrUpstreamUnavailable` ; vignette sans version résolue par le
  résolveur ; résolveur sans réponse → `ErrNotFound` ; octets illisibles → `ErrNotFound` ; plafond de taille.
- `assets/map_image_encode_test.go` : PNG et JPEG synthétiques en entrée ; largeur de sortie ≤ 320 pour la
  vignette, inchangée pour 1516 ; refus au-delà de 4096 ; type MIME attendu.
- `assets/resolver_default_test.go` : deux `Get` simultanés sur le même `KindMapHero` = un seul appel du
  fetcher, un seul fichier ; deuxième `Get` servi du disque sans fetcher.
- `assets/played_map_versions_test.go` : `AnyVersion` (trouvée, absente, choix stable entre deux versions).
- `assets/catalog_metadata_test.go` : verdicts des deux kinds. `kinds_test.go`, `store_localfs_test.go` :
  extension et type MIME. `demo_offline_no_persist_test.go` : étendu aux deux kinds.
- `api/handlers/assets_map_route_test.go` : `/hero` sans `v` = 400, `v` non UUID = 400, 200 avec ETag puis
  304, 404, 502 ; `/thumb` 200 et 404 ; `/image` inchangée (témoin : ses tests existants non modifiés).
- `service` : en-tête avec et sans `MapHeroURL` ; `MapThumbURL` présent avec la fonction, absent sans.
  `platform/duckdb` : `GetMatchMeta` avec et sans l'option, avec et sans version.
- `games` : la capability est connue, déclarée par `halo_infinite`, absente de `halo_5`.
- Gate (depuis `apps/go-api`, `GOCACHE` dédié du plan) :
  `go test ./internal/assets/... ./internal/api/... ./internal/service/... ./internal/platform/duckdb/... ./internal/games/... ./internal/domain/... ./internal/archlint/... ./internal/platform/netguard/...` ;
  `go test ./contracttest/...` (le paquet est `apps/go-api/contracttest`, pas `internal/contracttest` comme
  l'écrit le gate de la piste B) ; `make openapi-check` ; `make go-api-lint` (0 constat neuf) ;
  `make generate-types` puis `make check-types`.

Piste C. `MatchHeader.test.tsx` mis à jour (aucun cas supprimé sans justification écrite dans le commit) ;
ajouts : chaque information de D-1 présente (liste de contrôle : titre, bouclier classé, date, durée,
playlist, issue, score, aside des manches et des points, domination, prolongation, performance, mainmise
et retournements, rang, CSR, écart, barre, favori, rejeu ou génération, copie, Waypoint, exclusion) ;
cascade du fond (`map_hero_url` → erreur → `map_image_url` → erreur → aucune image) ; profil en lecture
seule sans favori ni exclusion ; `useHeaderFolded` avec un `IntersectionObserver` simulé ; barre repliée
`inert` puis visible ; un seul `h1` ; un seul écouteur de clavier pour la navigation. Gate (depuis
`apps/web`) : `npx vitest run src/features/match-view src/components/foundations --maxWorkers=2` ;
`npm run typecheck` ; `npm run lint` ; `npm run lint:colors` ; `node tools/lint-cross-feature-imports.mjs` ;
`npx vitest run src/lib/i18n --maxWorkers=2` (gardes de langue).

Piste D. Tests : `StickyTabBar` (rôles, sélection, `top`) ; la garde `stickyTabBar.guard.test.ts` ; tests
existants des quatre pages et de la session adaptés aux rôles d'onglet. Gate :
`npx vitest run src/components/foundations src/components/shell src/features/settings src/features/timeseries src/features/help src/features/admin src/features/session-detail --maxWorkers=2` ;
`npm run typecheck` ; `npm run lint`. Les pistes C et D écrivent toutes deux `StickyTabBar` : la piste D
le crée et le pousse en premier commit ; la piste C part de ce commit pour C.3.

Piste E : voir 0.7.

Témoins « rien n'a changé ailleurs » : `TestBuildAssetImageURL` (brique) ; tests existants de
`/assets/maps/…/image` et de `fetcher_discovery_map_test.go` non modifiés ; `map_image_url` identique dans
les tests du constructeur de l'en-tête ; tests de `match-card` et de `MediaMatchPicker` (seuls autres
lecteurs de la miniature) non touchés.

### 0.7 Image de carte fondue à droite dans les tableaux (piste E, Sonnet)

Dépendance : part du commit de contrat de B.3 (champ `map_thumb_url` dans `generated.ts`). La route
`/thumb` peut arriver après : sans image servie, la cellule est celle d'aujourd'hui.

Inventaire (vérifié par recherche de `accessorKey: 'map…'` et des usages de `ExplorerMatchesTable`) : il
n'existe que DEUX tableaux à colonne Carte.

| Surface citée | Colonne Carte ? | Où |
|---|---|---|
| Page d'une session | Oui en vue pleine ; masquée en vue compacte (`COMPACT_HIDDEN_COLUMNS.map_ui`) | `session-detail/SessionMatchesTable.tsx`, qui rend `ExplorerMatchesTable` |
| Escouade | Oui | `squad/SquadSynergyHistoryTable.tsx:242`, monté par `SquadSynergiesPage` |
| Séries temporelles | Oui, dans l'onglet Progression seulement | `timeseries/TimeseriesPage.progression.tsx:309` (`ExplorerMatchesTable`) ; `TimeseriesPage.tsx` n'a pas de tableau |
| Explorateur, mode Matchs | Oui | `explorer/ExplorerPage.matchesMode.tsx:388` (`ExplorerMatchesTable`) |
| Explorateur, recherche par joueur | Oui, deux fois (matchs en commun : alliés, adversaires) | `explorer/ExplorerPage.playerMode.tsx:202` et `:224`, même `ExplorerMatchesTable` |
| Carrière, matchs marquants (non citée) | Oui | `career/CareerHighlightMatchesSection.tsx:254`, même tableau |

- Recherche par joueur : même composant, et les lignes viennent de la même requête que le mode Matchs
  (`splitCommonMatchRows`, une seule requête `matches-query` sur les matchs du joueur courant). L'image s'y
  applique donc telle quelle, avec le même champ. Déduit du commentaire de `explorerTableRows.ts` ; à
  confirmer par le test de la piste. Les graphes du profil de l'autre joueur ne sont pas des tableaux.
- URL : champ servi par ligne, `map_thumb_url` (0.3). Les lignes ne portent ni l'identifiant ni la
  version de la carte en JSON (vérifié : `MapAssetID` est `json:"-"`), d'où un champ servi plutôt qu'une
  URL construite par le web. `toExplorerRow` (`SessionMatchesTable.tsx`) recopie le champ.
- Composant partagé : `components/ui/MapNameCell.tsx`,
  `MapNameCell({ name, title, thumbUrl, density = 'full' })`. Rend le nom (`relative z-[1]`, couleur du
  thème, inchangée) et, si `thumbUrl` est présent et n'a pas échoué, une
  `<img alt="" aria-hidden loading="lazy" decoding="async">` en `pointer-events-none absolute inset-y-0 right-0 h-full object-cover object-[center_45%]`,
  largeur et opacité selon `density`, avec la classe utilitaire `map-cell-fade` définie dans
  `styles/globals.css` (`mask-image: linear-gradient(to right, transparent, black 70%)` et son préfixe
  `-webkit-`) : aucune couleur dans `features/` ni `components/`. `onError` → image retirée (cellule
  actuelle). Pas de voile ; survol et fond de sélection inchangés (l'image est au-dessus du fond de la
  cellule, sous le texte).
- Tableaux : la cellule `<td>` de la colonne `map_ui` reçoit `relative` et une largeur minimale (dans
  `ExplorerMatchesTable.tsx` par `widthClass`, dans `SquadSynergyHistoryTable.tsx` à l'équivalent) ; le
  rendu de cellule appelle `MapNameCell`. `ExplorerMatchesTable` reçoit une prop
  `mapThumb?: 'full' | 'dense' | 'off'` (défaut `'full'`). Le fichier fait 1 165 lignes (dette gelée) :
  solde de lignes nul ou négatif exigé (le rendu en ligne de la cellule est remplacé par l'appel).
- Deux usages du composant : pas de garde-rail (seuil à trois).
- Réglages `full` (maquette) : image sur 62 % de la cellule, opacité 0,9, largeur minimale 190 px.
- Explorateur, tableau dense (30 colonnes, nom tronqué à 12 caractères, cellules `px-1.5 py-1`) : trois
  solutions, au choix du user.
  1. `dense` : colonne non élargie au-delà de 150 px, image sur 50 % de la cellule, opacité 0,7. Le
     tableau garde sa largeur à quelques dizaines de pixels près. RECOMMANDÉE.
  2. Image seulement si la cellule dépasse une largeur (requête de conteneur à 170 px) : aucune largeur
     imposée ; sur un écran étroit, pas d'image. Rendu variable d'un écran à l'autre.
  3. `off` : pas d'image dans l'Explorateur (modes Matchs et recherche par joueur) ; les autres tableaux
     l'ont.
- Tests : `components/ui/MapNameCell.test.tsx` (sans URL = nom seul ; avec URL = image décorative ; erreur
  de chargement = nom seul ; `dense` et `full`) ; `SessionMatchesTable` (`toExplorerRow` recopie le
  champ) ; un test par tableau : la colonne Carte rend l'image quand la ligne porte le champ, et rien de
  plus sinon. Gate (depuis `apps/web`) :
  `npx vitest run src/components/ui src/features/explorer src/features/session-detail src/features/squad src/features/timeseries src/features/career --maxWorkers=2` ;
  `npm run typecheck` ; `npm run lint` ; `npm run lint:colors` ; `node tools/lint-cross-feature-imports.mjs`.
- Limites connues : en démo et hors ligne sans cache, pas d'image (cellule actuelle) ; Halo 5 n'a pas le
  champ ; première visite d'une page = un appel Discovery par carte distincte, puis plus jamais (cache
  disque, une vignette par carte).

Questions au user :

1. Format des images, suite à l'alerte : JPEG par la bibliothèque standard (recommandé), dépendance neuve
   pour du WebP avec perte (à instruire), ou WebP sans perte (lourd) ?
2. Explorateur : solution 1 (`dense`, recommandée), 2 (selon la largeur) ou 3 (pas d'image) ? Même choix
   pour la recherche par joueur, ou réglage distinct ?
3. Escouade : son tableau d'historique a une colonne Carte ; il est traité ici comme les autres (`full`),
   alors que ses onglets sont hors périmètre (D-8). D'accord ?
4. Carrière (matchs marquants) et Séries temporelles (onglet Progression) utilisent le tableau de
   l'Explorateur : `full` comme la session, ou `dense` comme l'Explorateur ?
5. Séries temporelles : trois lignes collantes empilées (onglets de section, filtres, onglets de la
   page), environ 180 px. Accepté, ou les onglets de cette page restent-ils non collants ?
6. Source des vignettes : la miniature de Discovery (un appel par carte, une fois), pas les 133 fichiers
   locaux de `static/maps`. Conséquence : pas de vignette en démo. Accepté ?

## Découvertes

Correctifs hors périmètre interdits : noter ici, ne pas traiter.

- Proposition du user du 29/11 à instruire hors de ce plan : miniatures de carte dans les tableaux qui
  listent des cartes (fond de cellule, de ligne ou vignette).
- Piste D (29/11) : `SquadLayout.tsx` et `SquadFilterBar.tsx` portent un attribut `data-squad-filter-bar`
  pour que le hook de mesure retrouve la barre ; alternative : la barre donne elle-même sa mesure.
- Piste D (29/11) : le badge d'enregistrement des réglages défile avec la page (déjà le cas avant).
- Gate du pilote (29/11) : trois gardes qui parcourent les fichiers (`lab-removal.guard`,
  `squadCompositionPicker.guard`, `emprise/objectName.guard`) dépassent leur délai de 5 s sous la charge
  du poste, à l'identique sur la copie principale de `release/v8.3.0` (6 à 36 s) : pas une régression
  de la piste ; à rejouer machine calme lors du gate complet (I.2).
- Piste E (29/11) : trou de la conception 0.3 : `map_thumb_url` manquait sur `ExplorerMatchesRow`
  (Explorateur, recherche par joueur, Progression, Carrière) ; ajout demandé à la piste B. Aucun tableau
  n'a de sélection de ligne : la variante « sélectionnée » de D-19 est retirée (code sans lecteur) ;
  le survol allège le voile de la cellule `dense` (décision du pilote).
- Piste B (29/11) : `apps/go-api/internal/assets/wire.go` avale une erreur (`_ = err`) à la création de la
  table d'index ; `server_apiv1.go` et `domain/title/registry.go` au-delà de 500 lignes, allongés de
  quelques lignes par la piste. Changement de comportement à faire relire (I.3) : le resolver d'assets ne
  persiste plus rien quand `netguard.Offline()` (démo).
- Pilote (29/11) : `go.sum` de `halo-api v1.1.0` calculé en direct ; le proxy public répondait « not
  found » (panne de son côté vers GitHub, `v1.0.1` servi normalement). `go mod verify` passe. À
  revérifier par le proxy avant toute poussée (I.2).
- Piste C (29/11) : `apps/web/e2e/match-view-combat.spec.ts` cherche encore un onglet « Combat » (périmé
  avant la piste) ; clé `match_view.header.outcome_label` apparemment sans lecteur ; infobulle et
  pastille d'attente de génération du rejeu gardent des couleurs de thème sur le bandeau sombre (à
  regarder à l'écran). Barre repliée : aux largeurs étroites, résultat, performance et mainmise
  n'apparaissent qu'à partir de `lg`, le rang à partir de `xl` (la carte dépliée garde tout).
- Revue I.3 (29/11), web : 5 constats (P2 proposés), tous corrigés car trois sont des régressions visibles
  du lot (survol des icônes de l'Explorateur, débordement du fil d'Ariane en zone étroite, dialogue
  d'exclusion masqué avec la barre repliée), plus un test manquant et deux fonctions au-delà de
  80 lignes (règle 5). Serveur : 2 constats P2 ; le 1 (annulation du demandeur qui fige en cache la
  miniature Discovery au lieu de l'image locale) est corrigé ; le 2 va au backlog : `DownloadBlob` de la
  brique `halo-api` lit tout le corps sans limite (`infinite/blob.go:123`), le plafond de 16 Mo de
  `fetcher_discovery_map_variants.go` ne borne pas la mémoire. Hors constat : la fermeture prend ses
  jetons par `reg.AnyPlayerTokens`, chemin déjà emprunté par `/image` (ADR 0038 à garder en vue).
  Suites complètes : `go test ./...` vert (gardes archlint et netguard confirmés par le relecteur).

## Clôture (2026-11-30)

- I.2 : sur la branche réunie avec `origin/release/v8.3.0` : `go test ./...` vert, `go vet ./...` propre,
  `go test -tags=integration -p 1 ./internal/platform/duckdb/...` vert, `openapi-gen -check` à jour ;
  `npx vitest run` complet : 1 486 fichiers, 16 149 tests verts ; typecheck (cache purgé) propre ; lint
  0 erreur (26 avertissements préexistants) ; couleurs et imports entre features propres. Après la
  dernière réunion avec la release (25 commits, un conflit dans `registry_pages_home.go`) : tests ciblés
  Go (`api/wire`, `service`, `assets`, `contracttest`) et web (759 fichiers, 6 998 tests) verts.
- I.3 : deux relecteurs Fable (serveur, web) : 0 P0, 0 P1 ; 7 constats P2, 6 corrigés (trois régressions
  visibles du lot, un test, deux fonctions trop longues, la source de la vignette figée par une
  annulation), 1 au backlog (téléchargement non borné en mémoire, brique). Gardes globales du front
  corrigées au passage (observateur de taille, plafond de longueur 237).
- I.4 : poussée de `feat/entete-match` sur `release/v8.3.0`, CI : voir le journal.
- I.5 : 5 lignes `entete-*` (ordre 1040 à 1044) dans l'artefact des vérifications, état « à venir ».
- I.6 : journal, registre des reports, plan archivé sous `.ai/V8.3/`.
