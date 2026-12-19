# PLAN — Images « Vue 3D » publiées avec les fonds de carte (2026-12-08)

Statut : **écrit le 2026-12-08 à la demande du user (« rédige le plan du lot »). GO DONNÉ le 2026-12-08 (« go pour le
plan et ok pour le commit »), Tactique comprise (« ok pour la tactique »), libellé tranché le même jour (D-10).**
Relu contre la grille `plan-review` et son complément `levelup-plan`.

Contrat d'exécution : skill `plan-execution`, complément `levelup-plan`. Statuts : `[x]` fait, `[~]` couvert ailleurs
(référence), `[!]` non traité (motif écrit et prouvé). Aucune case vide à la clôture. Ordre strict dans une piste ; un
item est clos quand son gate est passé et son résultat écrit sous sa ligne. Zéro correctif hors périmètre : section 8.

Modèles, entre parenthèses après chaque item : **H** Haiku (mécanique), **S** Sonnet (défaut), **F** Fable (étape 0,
revue finale), **P** le pilote lui-même.

## 0. Objectif et critère de succès

Les images « Vue 3D » produites sur le poste du user sont versées dans le dossier des fonds publiés du dépôt et servies
partout (site hébergé compris) comme quatrième fond du rejeu 2D, d'« Occupation du terrain » et de la Tactique.

Critère : sur le site hébergé (profil `dev` local sans capacité bureau), le rejeu d'un match joué sur Bazaar propose
« Vue 3D » et l'affiche calée sur le Plan ; un fond recuit dont le calage change perd son image « Vue 3D » sans geste
manuel ; tous les gates de la section 6 sont verts.

## 1. Décisions

- **D-1 — publication (user, 2026-12-08 : « oui pour publier »).** Les images « Vue 3D », qui montrent les textures du
  jeu, entrent dans le dépôt public. L'ADR 0051 D-8 (« aucun élément du jeu n'est distribué ») est amendée en ce sens.
- **D-2 — génération hors dépôt (user, 2026-12-08 : « je veux pas alourdir levelup pour ça »).** Les images sont
  produites par un outil ponctuel du user, non versionné, qui ouvre chaque carte en 3D dans le bureau ; la production existante de la page (`useVue3dBackground`, route d'envoi)
  reste telle quelle : c'est elle qui fabrique l'image. Aucun chemin du poste dans un fichier versionné.
- **D-3 — rangement.** Image `<cle>.vue3d.webp` dans le dossier des fonds publiés, telle que la page l'a produite
  (WebP, aux dimensions du calage), sans reconversion. Le sidecar la nomme dans un champ `vue3d` qui porte le nom de
  l'image ET une copie du calage auquel elle a été rendue : `{"image": "...", "calibration": {...}}`. Écrit seulement
  par `internal/mapfondsidecar` (ADR 0048).
- **D-4 — un fond périmé est un fond absent (règle de l'ADR 0049 D-15).** Le service ne sert l'image publiée que si la
  copie du calage est égale au calage du sidecar. Une cuisson qui change le calage d'un fond retire le champ `vue3d` et
  le fichier, et le dit dans son rapport. Un test des fonds publiés refuse un champ `vue3d` périmé, une image absente,
  illisible ou aux mauvaises dimensions, et un fichier `.vue3d.` que rien ne nomme.
- **D-5 — ordre des sources.** Publiée et fraîche d'abord ; sinon, au bureau seulement, l'image locale fraîche
  (`map_vue3d/`, comportement actuel). Le champ servi `vue3dImage` reste le seul signal pour le web.
- **D-6 — trois vues (user, 2026-12-08 : « ok pour la tactique »).** La Vue 3D est offerte partout où le calage servi
  l'annonce : rejeu 2D et « Occupation du terrain » (route du match), Tactique (route de la carte, qui accepte
  `?variante=vue3d`).
- **D-7 — versement.** Nouveau geste de `mapfond-build` : `--vue3d-seul --vue3d-depuis <dossier>`, exclusif des autres
  gestes « seul ». Pour chaque `<cle>.calage.json` du dossier : fond publié présent, calage copié égal à celui du
  sidecar, image décodable aux bonnes dimensions → copie et champ `vue3d` ; sinon ligne « écartée » avec le motif. Ne
  modifie jamais le dossier source. Rapport : versées, inchangées, écartées.
- **D-8 — cartes Forge.** L'image porte les objets du match qui a servi à la produire. Accepté tel quel.
- **D-9 — hors plan.** Les 44 fonds qu'aucun match du bureau ne couvre et les 2 fonds dont le seul match n'a pas de
  rejeu (inventaire du 2026-12-08) : une entrée dans `.ai/BACKLOG.md`. La publication sur `main` reste un geste du user.
- **D-10 — libellé affiché « Satellite » (user, 2026-12-08 : « "vue 3D" peut être trompeur », puis choix de
  « Satellite »).** Le fond s'appelle « Satellite » dans toutes les langues de `config/locales.toml` (fr et en :
  « Satellite »), partout où le choix des fonds l'affiche (rejeu, Occupation du terrain, Tactique) et dans les textes
  qui le décrivent. Les noms internes ne changent pas : `vue3d` dans le code, le paramètre `?variante=vue3d`, le champ
  `vue3d` du sidecar, les fichiers `<cle>.vue3d.webp`.
- **D-11 — témoins (pilote, 2026-12-08).** Les témoins d'E0.2 se prennent au niveau du service Go (calages servis
  construits sur les vrais fonds publiés, avec et sans l'option du bureau), pas sur un serveur lancé : l'application de
  bureau est occupée par la génération et deux serveurs ne tiennent pas les mêmes bases.
- **D-12 — route de la carte au bureau (pilote, 2026-12-08, après E0).** La route de la carte (Tactique) suit le même
  ordre de sources que celle du match (D-5), image locale comprise au bureau ; l'image « vue3d » y est servie avec le
  cache `cacheVue3D` (`no-cache`). Une image produite en session invalide aussi les clés de fond de la Tactique et
  d'« Occupation du terrain », pas seulement celles du rejeu.
- **D-13 — format du calage local partagé (pilote, 2026-12-08, après E0).** Le format du fichier `<cle>.calage.json` du
  poste (type, version, suffixe, contrôle du nom d'image) quitte le service pour `internal/mapfondsidecar`, lu par le
  service et par le versement ; jamais recopié. Le versement écarte une image PNG avec son motif (la page produit du
  WebP, le dépôt ne publie que du WebP).
- **D-14 — démo (pilote, 2026-12-08, après E0).** La démo passe par le même service : elle servira le fond « Satellite »
  des cartes publiées. Aucune action.
- **D-15 — Satellite remplace Rendu (user, 2026-12-08 : « ces vues satellites vont remplacer les vues "rendus" si les
  deux coexistent », puis « oui c'est exactement ça » sur la reformulation).** Rendu et Satellite occupent UNE seule
  place dans le choix des fonds, à la position actuelle de « Rendu » : une carte dont le calage servi annonce l'image
  Satellite propose Plan / Satellite / Relief (plus de « Rendu ») ; une carte sans Satellite garde Plan / Rendu / Relief.
  Une préférence enregistrée « rendu » ou « vue3d » vaut cette place : elle pose Satellite quand il est offert, Rendu
  sinon, sans réglage à refaire. Repli : image Satellite qui ne se charge pas → Rendu (au lieu du Plan aujourd'hui).
  Le Plan reste le défaut. Les images Rendu restent publiées. S'applique aux trois vues (rejeu 2D, Occupation du
  terrain, Tactique).
- **D-16 — Satellite coupé à la silhouette du fond (user, 2026-12-08 : « sur les vues satellites il faut conserver que les
  zones jouables », choix « coupé une fois au versement »).** Le versement garde, de l'image, les pixels que couvre
  l'alpha du fond par défaut (image plan, sinon image rendu), élargi d'un mètre pour ne pas couper les murs ; le reste
  devient transparent. Une image dont la part opaque dans cette silhouette est sous 5 % est écartée (« image vide »).
  Le calage ne change pas : les positions restent justes par construction.

## 2. Branche, coût, pistes

- Branche : `feat/vue3d-publiee`, depuis `release/v8.3.0`, worktree `LevelUp-wt-vue3d` sous `Downloads/Scripts`.
- Effort : moyen. Environ 6 items Sonnet, une revue Fable. Aucune régénération de rejeu, aucune recuisson.
- Chemin critique : E1 (le champ du sidecar) bloque tout. Ensuite deux pistes parallèles, un worktree chacune :
  piste A = E2 (versement et cuisson) ; piste B = E3 puis E4 (service puis web). E5 (données) attend A ; E6 attend tout.

## 3. Étape 0 — verrou et témoins (F)

- [x] E0.1 Relire sur pièces : `mapfondsidecar/sidecar.go` (`Load`, `Write`, `extensionsSidecar`),
  `service/replay_map_background_vue3d.go`, `service/replay_map_background.go` (champ servi), `handlers/background_variante.go`,
  `cmd/mapfond-build` (gestes « seul », réécriture du sidecar à la cuisson), `cmd/mapfond-webp` (choix des fichiers),
  `lib/replay/mapBackgroundVariant.ts`, `features/tactical/TacticalSettingsPanel.tsx`. Écrire sous cet item tout écart
  avec ce plan ; un écart qui change une décision arrête l'exécution.
  - Fait le 2026-12-08 (Fable). Aucune décision remise en cause. Écarts intégrés au plan : Occupation du terrain sans
    item (ajoutée à E4.1 et E4.4) ; gardes de parité du sidecar hors du gate d'E1 (`replayview`, `filmcorpus`,
    `testutil/replay_servis_seuls.go`, ajoutés à E1) ; `background_vue3d_test.go:76` et l'ADR 0051 ligne 209 refusent
    la variante sur la route de la carte (E3.3, E6.1) ; format du calage local privé au service (D-13) ; cache de la
    route de la carte et cache web de la Tactique (D-12). Confirmé : l'index du décodeur ne lit que les `.json` ; seuls
    `mapfond-build` et `mapfond-webp` écrivent un sidecar ; la cuisson (`cuisson.go`, `publie`) est le seul endroit qui
    perdrait le champ. Livraison : le paquet du bureau prend tout le dossier de référence ; hébergé, le référentiel vit
    dans le volume de données (à vérifier en E6.3).
- [x] E0.2 Témoins avant (D-11), dans `.ai/annexes_vue3d_publiee/temoins/` : calage servi (JSON) par le service pour
  trois clés de fond publiées (native `ctf_bazaar`, Forge `78da545f-a168-4a5e-9c8d-dd379067c352`, une clé sans image),
  avec et sans `WithReplayMapVue3D`, par un test jetable hors commit ; sortie de
  `go test ./internal/mapfondsidecar/... ./internal/service/... ./internal/api/handlers/... -run 'Vue3D|Relief|Background'`.
  - Fait le 2026-12-08. Troisième clé : `28a3ac28-…` (Thunderhead). Par match et par carte, avec et sans l'option :
    quatre calages identiques par clé, aucun `vue3dImage` ; empreintes dans `SHA256SUMS.txt`. 17 paquets verts.

## 4. Étapes

### E1 — Le champ `vue3d` du sidecar (S)

- [x] E1.1 `mapfondsidecar` : type `MapBackgroundVue3D{Image, Calibration}`, champ `Vue3D *MapBackgroundVue3D
  json:"vue3d,omitempty"`, lu par `Load` et écrit par `Write` avant le plan ; `NomImageVue3D(cle)` et
  `CleDeImageVue3D(nom)` (seul point qui sait lire ce nom). Tests : aller-retour, sidecar sans le champ inchangé à
  l'octet près. Décision écrite du champ neuf dans `internal/testutil/replay_servis_seuls.go` (champ stocké, jumeau
  servi `vue3dImage`) et texte de `ReplayChampsServisSeuls["MapBackground.Vue3DImage"]` remis au vrai.
  - Fait. `Vue3D *MapBackgroundVue3D` (`{Image, Calibration CalageDeFond}`, cinq nombres) lu par `Load`, ecrit par `Write` avant le plan ; `NomImageVue3D` / `CleDeImageVue3D` dans `nommage_vue3d.go`. Decision `MapBackground.Vue3D` et type `MapBackgroundVue3D` dans `replay_servis_seuls.go` (non servis, jumeau `vue3dImage`), texte de `Vue3DImage` remis au vrai. `vue3d_test.go` vu en echec (compilation) puis vert ; trois sidecars publies relus puis reecrits identiques a l'octet.
- [x] E1.3 Format du calage local partagé (D-13) : type, version, suffixe et contrôle du nom d'image déplacés de
  `service/replay_map_background_vue3d.go` vers `mapfondsidecar`, lus par le service ; comportement du service
  inchangé (ses tests existants verts sans retouche d'assertion).
  - Fait. `mapfondsidecar/calage_local_vue3d.go` porte `CalageDeFond` (alias cote service, `calageDeFond`), `CalageLocalVue3D`, `VersionSchemaCalageLocalVue3D`, `SuffixeCalageLocalVue3D`, `NomImageLocaleVue3DSur` ; le service les lit. `service/` n'importait deja `mapfondsidecar` ; aucune assertion de test retouchee, `go test ./internal/service/...` et `archlint` verts.
- [x] E1.2 `vue3d_publiees_test.go` (sur le modèle de `reliefs_publies_test.go`) : pour chaque sidecar publié qui porte
  `vue3d`, image présente, WebP décodable, dimensions = calage, copie du calage = calage ; aucun fichier `*.vue3d.*`
  sans sidecar qui le nomme. Essais qui échouent sur chaque cas.
  - Fait. `vue3d_publiees_test.go` : passe a vide (0 fond sur 114 porte l'image) ; `controleUneImageVue3D` essayee sur six cas fabriques (juste, absente, illisible, mauvaises dimensions, calage perime, nom hors convention) et `orphelinesVue3D` sur un orphelin.
- Gate : `go test ./internal/mapfondsidecar/... ./internal/service/... ./internal/filmcorpus/... ./internal/testutil/...
  ./internal/archlint/...` ; un sidecar publié tiré au hasard relu et réécrit est identique.

### E2 — Versement et cuisson (piste A, S)

- [x] E2.1 `mapfond-build --vue3d-seul --vue3d-depuis <dossier>` selon D-7 ; options refusées avec les autres gestes
  « seul » (`options.go` et ses tests).
- [x] E2.2 Cuisson complète et gestes « seul » qui réécrivent un sidecar : champ `vue3d` gardé si le calage est
  inchangé, retiré avec son fichier sinon (D-4), ligne au rapport. Tests sur un dossier temporaire.
- [x] E2.3 `mapfond-webp` ne prend jamais une image `.vue3d.` pour un fond (`CleDeImageVue3D`). Test.
- Gate : `go test ./cmd/mapfond-build/... ./cmd/mapfond-webp/...` ; un versement sur un dossier temporaire contenant
  une image fraîche, une périmée et une aux mauvaises dimensions donne 1 versée, 2 écartées.
- Clos le 2026-12-08 (commit 8f509f19ca, piste A) : gate vert, rejoué sur la branche intégrée. Le retrait d'une image
  périmée à la cuisson se dit dans le journal de la commande, pas dans le TSV (constat P3 de la revue, accepté).

### E3 — Service et routes (piste B, S)

- [x] E3.1 Service : `vue3dImage` servi et `MapBackgroundVue3DImage` selon D-5, image publiée lue par `PathResolver`,
  hors capacité bureau ; l'image locale reste sous `WithReplayMapVue3D`. Jumelle par carte
  (`MapBackgroundVue3DImageForMap`) pour la Tactique. Journal `slog` sur image publiée périmée.
- [x] E3.2 Handlers : `?variante=vue3d` accepté sur la route de la carte (`varianteFond`) ; commentaires « bureau
  seulement » corrigés (lecture partout, écriture au bureau). `openapi.yaml` et `make generate-types` si le contrat
  bouge ; instantané `contract-surface.snapshot.json` mis à jour.
- [x] E3.3 Tests : service avec fond publié frais, périmé, absent, et image locale présente (ordre D-5) ; handlers
  `httptest` des deux routes en profil hébergé ; `background_vue3d_test.go` (`TestFondParCarte_VarianteVue3DRefusee`)
  inversé ; cache `no-cache` de la variante sur la route de la carte (D-12).
- Gate : `go test ./internal/service/... ./internal/api/...` ; `go test ./internal/archlint/...`.
- Clos le 2026-12-08 (commit 5c0ea56788, piste B) : tests vus en échec puis verts ; archlint vert ; gate Go rejoué vert
  sur la branche intégrée (`service`, `api`, `domain`, `mapfondsidecar`, `mapfond-build`, `mapfond-webp`).

### E4 — Web (piste B, S)

- [x] E4.1 Tactique et « Occupation du terrain » : le fond est offert quand le calage servi l'annonce
  (`TacticalSettingsPanel`, chargement de l'image par la route de la carte ; `useOccupationRelief`,
  `MatchPositionsHeatmap`, `ReliefPills`, par la route du match) ; aucune lecture de capacité pour offrir le fond ;
  invalidation des clés de fond de ces deux vues après une production en session (D-12).
- [x] E4.2 Commentaires et textes « bureau seulement » de `mapBackgroundVariant.ts`, `useVue3dBackground.ts`,
  `vue3dBackgroundLogic.ts` remis au vrai (production au bureau, lecture partout).
- [x] E4.3 Libellé « Satellite » (D-10) dans chaque langue de `config/locales.toml`, partout où le choix des fonds
  l'affiche (rejeu, Occupation du terrain, Tactique) et dans les textes d'aide qui citent ce fond ; recherche de contrôle :
  plus aucun texte affiché « Vue 3D » ou « 3D view » pour ce fond (la vue 3D du rejeu, elle, garde son nom).
- [x] E4.4 Tests : Tactique et Occupation du terrain proposent et chargent le fond quand il est annoncé, ne le
  proposent pas sinon ; libellé « Satellite » affiché.
- [x] E4.5 Une seule place Rendu / Satellite (D-15), dans la logique commune des fonds (`lib/replay/mapBackgroundVariant.ts`
  et ce qui construit la liste des choix, `lib/replay/useReliefView.ts`, `features/match-replay/hooks/reliefLogic.ts`) :
  liste des choix Plan / Satellite / Relief quand Satellite est offert, Plan / Rendu / Relief sinon, jamais les deux ;
  préférence « rendu » ou « vue3d » résolue en Satellite si offert, Rendu sinon ; repli d'une image Satellite qui ne
  se charge pas sur le Rendu (`lib/replay/queries.ts`, chargement des images) ; même règle pour les trois vues.
  Tests d'abord, vus en échec : les quatre combinaisons (préférence × offert), le repli, l'absence de « Rendu » dans la
  liste quand Satellite est offert.
- Gate : `npx vitest run src/features/tactical src/features/match-view src/lib/replay src/features/match-replay src/components/map-relief --maxWorkers=2` ;
  `make check-types`.
- Clos le 2026-12-08 (commit 8d458adbca, piste B, intégré par 14dbab2401) : tests vus en échec puis verts, sauf deux
  tests de D-15 passés dès leur écriture (repli du rejeu vers le Rendu, invalidation de la Tactique). Gate rejoué sur la
  branche intégrée : 9877 tests verts, `tsc -b` vert, un échec par délai dépassé (garde `replayPreferences.guard`,
  6,4 s sous la charge d'une revue en parallèle ; seul, vert en 0,6 s). Décisions de la piste : une carte sans plan ni
  relief n'a pas de choix (une seule place) ; vignettes de la grille de la Tactique laissées sur le Plan.

### E5 — Données publiées (P, après la fin de l'outil du poste)

- [x] E5.1 Versement réel depuis le dossier `map_vue3d` du bureau. Rapport recopié sous cet item (versées, écartées et
  motifs).
  - Premier versement le 2026-12-08 : 46 versées, 0 inchangée, 21 écartées, toutes pour « calage périmé ». Cause
    vérifiée : l'application installée (8.2.3) a rendu ces 21 images au calage de ses fonds, et la recuisson de 34
    cartes publiée le même jour (`962b3f9142`) a changé leur calage dans la release. Les 21 restent à produire au
    nouveau calage (application qui embarque les fonds de la release), puis à verser.
  - Second versement le 2026-12-08 : les fonds de la release copiés le temps du rendu dans l'application installée
    (sauvegarde vérifiée, remise à l'identique après : 568 fichiers, empreintes égales), l'outil relancé sur les 21.
    Rendu : 20 images, 1 échec (Corpo, voir Découvertes). Versement : 20 versées, 46 inchangées, 1 écartée (Corpo,
    « calage périmé » : son ancienne image reste dans le dossier du poste). Total publié : 66 images.
- [x] E5.2 Poids ajouté au dépôt mesuré et écrit ici. Gate : `go test ./internal/mapfondsidecar/...` vert sur les vraies
  données.
  - Premier versement : 13 Mo pour 46 images ; gate vert sur les vraies données. Le test aller-retour du sidecar d'E1
    supposait qu'aucun fond publié ne portait le champ : il prend désormais des témoins avec et sans champ
    (`TestSidecar_PublieReecritIdentique`).
  - Après le second versement : 66 images, 16,4 Mo au total. Gate vert : `go test ./internal/mapfondsidecar/...
    ./cmd/mapfond-build/...` et les tests Vue 3D du service.

- [x] E5.3 (ajout du 2026-12-08, D-16) Coupe à la silhouette et refus des images vides dans `mapfond-build --vue3d-seul`,
  tests d'abord ; retrait des 6 images vides publiées (Fortitude, Nemesis, Banished Narrows, Salvation, Empyrean,
  Detachment : sidecar rendu à son état d'avant le versement) ; nouveau versement des 66 ; poids mesuré ; mesure de
  contrôle rejouée (part de la zone jouable couverte, part hors silhouette = 0). Constat qui l'a déclenché : contrôle
  du pilote après la remarque du user, 6 images entièrement transparentes et des trous dans la zone jouable sur
  Illusion (56 %), Launch Site (47 %), Streets (29 %), Bazaar (23 %), Live Fire (19 %).
  - Fait le 2026-12-08. Le réencodage sans perte du versement portait les images à 38,2 Mo : décision du pilote, la
    coupe et l'encodage avec perte se font dans l'outil du poste (ffmpeg, même règle), le versement contrôle la coupe
    (image non coupée ou vide refusée) et copie les octets (commits 8564e5190d, b0429c5c1d). Les 6 sidecars rendus à leur
    état d'avant le versement. Versement : 60 versées, 6 écartées « image vide », 0 non coupée ; 60 images, 6,1 Mo
    (contre 16,4 Mo). Les trous de la zone jouable (sols absents du rendu) restent ; ils ne changent pas le calage.
  - Retour du user le 2026-12-08 après la galerie : masque et rendu validés ; Vagabond, Thunderhead, Launch Site et
    Illusion retirés de la publication (sidecars rendus à leur état d'avant le versement), à retravailler ; Smallhalla
    gardée, eau à retirer plus tard (backlog).
  - Après la fusion de la release (recuisson du 2026-12-08) : Critical Dewpoint et Live Fire - Ranked avaient un calage
    changé ; rendus de nouveau au calage recuit, coupés et versés. Total publié : 56 images, 5,7 Mo.

### E6 — Documents, revue, clôture

- [x] E6.1 ADR 0051 : amendement daté de D-8 (images publiées, D-1 à D-4 et D-12 de ce plan) et du passage qui refuse la variante sur la route de la carte (ligne 209), en anglais. `CLAUDE.md` : ligne
  « Images Vue 3D » du tableau des données (deux emplacements, règle de péremption). `docs/COMMANDS.md` et
  `docs/FR/COMMANDS.md` : le geste `--vue3d-seul`. `NOTICE` : les images « Vue 3D » sont des rendus d'éléments de
  Halo Infinite, faits par la scène du contributeur (crédit existant de l'ADR 0051). (S)
  - Fait le 2026-12-08 (8c35047c2d), avec la ligne des notes de version (EN et FR) qui disait « 3D view ».
- [x] E6.2 Revue adversariale du diff cumulé (skill `adversarial-review`, complément `levelup-revue`), une ronde ;
  P0 et P1 corrigés avec un test qui échouait. (F)
  - Ronde faite le 2026-12-08 : aucun P0 ni P1. P2 et P3 du lot lui-même corrigés (affirmations fausses de ses propres
    documents) : ADR « lossless » retiré (les images sont en WebP avec perte) ; COMMANDS EN et FR : la cuisson ne relit
    l'ancien sidecar que dans `--out-dir`, relancer `--vue3d-seul` après une publication par copie ; options communes
    du geste 6 ; rapport qui compte les inchangées ; commentaire « bureau seulement » de `relief.i18n.ts` ;
    `slog.WarnContext` dans le versement. Constat antérieur au lot noté en Découvertes.
- [x] E6.3 Vérifier sur pièces comment le déploiement hébergé met à jour le dossier de référence (volume de données) et l'écrire ici. Gates finaux du pilote : `cd apps/go-api && go test ./...`, `make go-api-lint`, `npx vitest run` complet une
  fois, `make check-types`.
  - Gates du 2026-12-08 sur la branche intégrée : `go test ./...` vert ; `make go-api-lint` vert après la mise en
    constantes des extensions d'image (`goconst`, 8eb2c9b509) ; `npx vitest run` complet : 18 068 tests verts ;
    `make check-types` vert ; archlint et paquets touchés rejoués verts après E5.3. Témoins d'E0.2 (test jetable recréé,
    supprimé) : les 12 calages identiques, plus la seule ligne `vue3dImage`, dans les deux profils ; une carte sans
    Satellite ne porte aucune annonce.
  - Déploiement hébergé, vérifié sur pièces : `scripts/deploy.sh` fait `git reset --hard origin/main` dans
    `/opt/levelup`, ce qui met à jour les fichiers suivis de `data/titles/halo_infinite/reference/` ; le serveur les lit
    par le volume `./data:/app/data` et la démo par `./data/titles/halo_infinite/reference` en lecture seule
    (`docker-compose.yml`). Les images publiées arrivent donc en prod avec la fusion sur `main`, sans geste de plus. Comparaison aux témoins d'E0.2 : le profil bureau sert les mêmes calages, sauf `vue3dImage`
  sur les cartes versées. (P)
- [x] E6.4 Une ligne dans l'artefact des vérifications du user : rejeu 2D, Occupation du terrain et Tactique sur
  Bazaar sur le fond « Satellite » (plus de « Rendu » dans le choix), puis une carte sans Satellite qui garde « Rendu », au site de dev sans capacité bureau. (P)
  - Ligne « Fond Satellite à la place du Rendu, dans les trois vues » ajoutée le 2026-12-08 (état « à venir »).
- [x] E6.5 Entrée `.ai/thought_log.md` ; entrée du backlog pour D-9 ; reports dans `.ai/REGISTRE_REPORTS.md`. (H)
  - Fait le 2026-12-08 (backlog section 1, deux lignes au registre, entrée du journal passée à « Complété »).
- [x] E6.6 Artefact pour le user (demande du 2026-12-08 : « un artefact me montrant toutes les cartes quand tu auras
  fini ») : page simple qui défile, une ligne par fond publié avec son nom, l'image Satellite à côté du Plan, et le motif
  quand une image a été écartée au versement ; à la fin, la liste des fonds sans Satellite. Ouvrir la page et vérifier
  chaque section avant de donner le lien. (P)
  - Publié le 2026-12-08, republié après la coupe : 60 cartes, aucune image cassée, sections ouvertes et vérifiées.

## 5. Ce qui ne doit pas changer

- Production locale de l'image (page, route d'envoi, rangement sous `map_vue3d/`) : comportement identique.
- Calages servis des cartes sans Vue 3D : identiques à l'octet près aux témoins d'E0.2.
- Aucun fichier `.json` neuf dans le dossier des fonds publiés (l'index du décodeur prendrait un `.json` pour un sidecar).

## 6. Fini quand

Toutes les cases statuées ; gates d'E6.3 verts ; revue d'E6.2 close ; commits sur `feat/vue3d-publiee` fusionnée dans
`release/v8.3.0` après accord du user ; CI de la release verte. `main` reste le geste du user.

## 7. Reprise de session

Lire ce fichier (cases et résultats sous les items), puis `git log --oneline -10` dans le worktree `LevelUp-wt-vue3d`.
Le journal de l'outil du poste est rangé à côté de l'outil (`journal-*.json`).

## 8. Découvertes

Toute découverte hors périmètre est notée ici avec sa date et n'est pas traitée dans ce plan.
- 2026-12-08 (pilote) : génération sur le poste terminée, 62 images produites sur 63 fonds faisables (67 au total avec
  les 5 antérieures, 18 Mo). Refuge (`41217472-…`) échoue trois fois de suite : la scène se charge, mais la page n'envoie
  jamais d'image et ne journalise aucune erreur (la règle de production n'est pas remplie pour ce match). Non traité ici ;
  Refuge reste sans Satellite et figurera comme tel dans l'artefact (E6.6).
- 2026-12-08 (pilote) : Corpo (`8be179f7-…`) a produit une image avec l'application 8.2.3 (ancien calage), mais échoue
  au nouveau calage avec le même symptôme que Refuge (scène chargée, aucune image envoyée, aucune erreur). Non traité
  ici ; Corpo reste sans Satellite publié.
- 2026-12-08 (revue E6.2, antérieur au lot) : au bureau, un sidecar dont le plan est illisible peut annoncer l'image
  locale alors que sa lecture répond 404 (`service/replay_map_background.go:303` contre `readVue3DImage`) ; le web
  retombe sur le Rendu. Non traité ici.
