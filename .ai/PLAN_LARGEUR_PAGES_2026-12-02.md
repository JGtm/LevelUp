# PLAN — Largeur des pages au bureau (2026-12-02)

Statut : **rédigé le 2026-12-02, go du user le même jour (« Tu as mon feu vert »), en exécution.** D-2, D-10 et
D-11 tranchés par le user le 2026-12-02 ; D-12 ajouté le même jour sur son message.
Contrat d'exécution : skill `plan-execution` (ordre strict dans chaque piste, un item clos et vérifié avant le
suivant, aucune case vide à la clôture, zéro correctif hors périmètre, découvertes en section 7). Grille relue :
skill `plan-review` et son complément `levelup-plan` (le 2026-12-02).
Statut des items : `[x]` fait, `[~]` couvert ailleurs (référence écrite), `[!]` non traité (justification écrite).

Maquette validée par étapes avec le user le 2026-12-02 : https://claude.ai/artifact/REXUmVqHJ4UnamzGvABTin
(version 4 : niveaux à droite du bandeau de l'Accueil et de la Recherche de joueur).

## 1. Objectif

Au bureau, une grande fenêtre donne plus de place aux pages au lieu de laisser deux bandes vides autour d'un
contenu de 1 320 px, sans coller le contenu aux bords et sans agrandir une image de fond au-delà de sa taille
d'origine.

**Critère de succès (mesuré par le pilote, à 1 366, 1 920 et 2 560 px de fenêtre, au bureau et sur le site) :**

- à 2 560 px, le côté utile de la carte du Rejeu (cadre Standard) et celui du plan de la Tactique grandissent d'au
  moins 30 % par rapport aux témoins avant (720 et 435 px, `.ai/annexes_largeur/temoins_avant.md`) ; à 1 366 px,
  ils ne diminuent pas ;
- aucune grille de page ne perd de colonne par rapport à aujourd'hui, à aucune des trois largeurs ;
- aucune image de fond n'est affichée au-delà de 100 % de sa taille d'origine ;
- la comparaison côte à côte des Sessions reste utilisable ;
- aucune information n'est retirée ni masquée d'une page (D-12).

## 2. Constat (vérifié le 2026-12-02)

- Plafond unique : `.app-shell-width { max-width: 1320px }` (`apps/web/src/styles/globals.css:401`), posé par
  `ShellMain` (`components/shell/AppShell.tsx:111` et `:118`) sur toutes les routes, bureau comme site.
- Les grilles décident leur nombre de colonnes sur la **fenêtre** (préfixes `sm:` à `2xl:`) : 130 occurrences
  dans 88 fichiers de `features/` et `components/`. Avec le plafond, `xl:` est vrai dès 1 280 px et la largeur
  réelle ne bouge plus (commentaire de `features/session-detail/_chartSections.tsx:74-82`).
- Rejeu, cadre Standard : contenu plafonné à 1 200 px, marges de 24 px, colonne équipes et fil de 360 px
  (`features/match-replay/model/cotesStandard.ts`).
- Tactique : corps en grille `lg:grid-cols-[minmax(0,1fr)_var(--tac-zone-l)]`
  (`features/tactical/TacticalFullFrame.tsx:30`) ; la route porte déjà une donnée statique (`piedDePage: false`).
- Une route peut déjà déclarer une donnée statique lue par la coquille : `piedDePage`
  (`app/router/index.ts:38`, `components/shell/piedDePage.ts`). Le gabarit suivra le même chemin.
- Tableaux de matchs : tous défilent déjà sur le côté (`overflow-x-auto` dans `ExplorerMatchesTable`,
  `MatchScoreboard`, `MatchEncountersTable`, `SquadSynergyHistoryTable`, `SquadImpactSessionsTable`,
  `RelationsTable`). Seul `SessionMatchesTable` masque des colonnes, en mode compact (comparaison) : D-10.
- Images de fond : les en-têtes de l'Accueil (site seulement, `HomeHeroBanner`) font 1 600 × 450 px (vérifié sur
  les 8 fichiers de `public/titles/`) ; l'image de carte de la fiche du match fait 1 516 × 852 px (journal du
  2026-11-29). Les bannières du joueur (Accueil, Recherche de joueur) viennent de Halo : taille à mesurer (E.0).
- Au bureau, l'Accueil n'affiche pas `HomeHeroBanner` (`HomePage.tsx:192`) ; son bandeau est celui du joueur,
  avec la colonne des meilleurs niveaux à sa droite (`HomeSpartanIdentityBanner.tsx:91`, 18 à 19,5 rem). Même
  disposition dans la Recherche de joueur quand le joueur a des records (`ExplorerTargetIdentityBanner.tsx:142`).

## 3. Décisions

- **D-1 — Trois gabarits** (proposition de la maquette). *Lecture* : contenu de 1 040 px au plus, centré.
  *Tableau de bord* : contenu de 1 920 px au plus. *Pleine largeur* : sans plafond. Marge de chaque côté :
  `clamp(24px, 3.5cqi, 80px)` de la zone de contenu. Gabarit par défaut : Tableau de bord.
- **D-2 — Site et bureau : même traitement** (user, 2026-12-02 : « on va faire la version web en même temps,
  même traitement »). Aucun branchement sur le profil ni sur une capacité pour la largeur. Pas de travail sur la
  vue mobile (le user la juge en partie gérée et inadaptée à la plupart des pages).
- **D-3 — Aucune perte de colonne.** Les grilles de page décident sur la largeur de leur conteneur
  (requêtes de conteneur de Tailwind 4), plus sur la fenêtre. Les seuils sont choisis pour qu'à 1 366, 1 920 et
  2 560 px de fenêtre, bureau et site, aucune grille n'ait moins de colonnes qu'aujourd'hui. Les colonnes
  gagnées au-delà divisent le nombre d'éléments (4 cartes : 2 puis 4 ; 6 graphes : 2 puis 3).
- **D-4 — Tableaux de matchs** (user, 2026-12-02) : toutes les colonnes restent, le tableau défile sur le
  côté quand la place manque ; jamais de colonne qui apparaît ou disparaît selon la largeur.
- **D-5 — Images de fond** (user, 2026-12-02 : « oui pour les côtés floutés »). Le cadre garde toute sa
  largeur ; l'image reste à sa taille d'origine, centrée ; de chaque côté, une copie floutée et assombrie de la
  même image remplit la place, les bords de l'image se fondent dedans. Quand le cadre est plus étroit que
  l'image, elle est rognée sur les côtés, jamais agrandie. Un seul composant partagé porte cette règle (règle
  n° 6 : plus de deux copies), tenu par un garde-rail.
- **D-6 — Accueil et Recherche de joueur** (user, 2026-12-02) : seul le bandeau suit D-5, la page reste en
  Tableau de bord ; la colonne des meilleurs niveaux reste à droite du bandeau.
- **D-7 — Sessions** : la comparaison côte à côte reste. Chaque moitié choisit son nombre de colonnes sur sa
  propre largeur.
- **D-8 — Ordre** (user, 2026-12-02) : Rejeu et Tactique, puis tableaux de matchs, puis tableaux de bord. C'est
  l'ordre des fusions dans la branche de travail.
- **D-9 — Gabarit par route** : donnée statique `gabarit` de la route (même chemin que `piedDePage`), lue par la
  coquille ; la route la plus profonde qui en déclare un l'emporte. Répartition (liste fermée des 74 routes) :
  - *Pleine largeur* : `matches/$matchId/replay.tsx`, `ascension/tactique.tsx` ;
  - *Lecture* : `settings.tsx`, `help.tsx`, `changelog.tsx`, `privacy.tsx`, `terms.tsx`, `login.tsx`,
    `register.tsx`, `join.tsx`, `setup.tsx`, `telecharger.tsx`, `onboarding.openspartan.tsx`,
    `players/$playerSlug/notifications.tsx` ;
  - *Tableau de bord* : toutes les autres (défaut, rien à déclarer).
- **D-10 — Tableau des matchs d'une session en comparaison** (user, 2026-12-02) : il garde les mêmes colonnes
  qu'en pleine page et défile sur le côté. Le masquage du mode compact (`COMPACT_HIDDEN_COLUMNS`) est retiré.
- **D-11 — Version cible : 8.3.0** (user, 2026-12-02). Branche `feat/largeur-pages` tirée de
  `origin/release/v8.3.0`, fusionnée dans `release/v8.3.0`.
- **D-12 — Le contenu ne change pas** (user, 2026-12-02 : « on ne cache ou supprime pas d'info, le niveau
  d'information doit être le même, on touche pas au contenu en lui-même »). Ce plan change la place et la
  disposition, jamais ce qui est affiché : aucun élément, aucune colonne, aucun texte retiré ou masqué selon la
  largeur. Un écart à cette règle trouvé en cours de route est une découverte, notée en section 7, pas corrigée
  hors de C.2.

### Décisions ajoutées après la relecture de l'étape 0 (2026-12-02, pilote)

La relecture sur pièces (Fable) a corrigé des faits et relevé des choix laissés à l'exécutant. Ce bloc prime
sur les sections qu'il contredit.

- **Faits corrigés.** Préfixes de fenêtre sur `grid-cols-` : 156 occurrences dans 89 fichiers (tests compris),
  79 hors tests, dont `components/ui/pair-row.ts`. Le plafond du Rejeu est appliqué dans
  `features/match-replay/ui/frames/standardPage.ts:13-16`. La colonne de droite de la Recherche de joueur fait
  16 à 18 rem. `SessionMatchesTable` masque aussi `score_label` en pleine page (`SESSION_HIDDEN_COLUMNS`), sans
  lien avec la largeur : hors périmètre (choix produit antérieur). Le script des frontières est à la racine du
  dépôt : `node ../../tools/lint-cross-feature-imports.mjs` depuis `apps/web`. Tableaux de matchs à ajouter à
  C.1 : `CareerHighlightMatchesSection.tsx:254`, `TimeseriesPage.progression.tsx:309`,
  `ExplorerPage.playerMode.tsx:202` et `:224` (tous par `ExplorerMatchesTable`), `SessionMatrix.tsx:125`.
- **Vérifié par le pilote** : dans Chromium 158 (moteur de WebView2), `container-type: inline-size` ne fait PAS
  de la boîte le repère d'un descendant `position: fixed` (essai : un `fixed inset-0` dans un conteneur de 300 px
  garde la largeur de la fenêtre). Le plein cadre de la Tactique et les fenêtres sans portail ne sont pas touchés.
- **D-13 — Conditions de mesure.** Fenêtre de largeur W et de hauteur W × 9 / 16. Bureau : barre latérale dans
  son état automatique (dépliée dès 1 100 px), volet des référentiels non épinglé. Le bureau est simulé sur le
  serveur de développement en forçant la capacité `can_use_compact_chrome` dans la réponse de `/bootstrap`
  (côté navigateur du pilote seulement).
- **D-14 — Deux conteneurs.** `main` est le conteneur `coquille` : la marge et le plafond de D-1 s'y calculent.
  La boîte de contenu est le conteneur `page` : les grilles de page s'y lisent. Marge ajoutée par la coquille :
  `max(0px, clamp(24px, 3.5cqi, 80px) - 24px)` de chaque côté ; les pages gardent leur propre marge intérieure
  (24 px pour la plupart, 16 px pour quelques-unes, inchangée). Le pied de page suit le gabarit de la route. La
  marge s'applique aussi au gabarit Pleine largeur.
- **D-15 — Rejeu.** `contenuMaxPx` et `BOITE_PAGE_STANDARD_MAX_PX` sont supprimés ; le test « la page bornée et
  centrée » (`ReplayPage.frames.test.tsx:412-419`) devient « la page suit la largeur de la coquille, colonne de
  360 px ». Les témoins avant montrent deux autres bornes que le lot B doit trouver et lever : la carte du Rejeu
  ne dépasse pas 720 px de haut, quelle que soit la hauteur de la fenêtre (838 × 720 à 1 920 comme à 2 560) ; le
  plan de la Tactique reste dans une colonne de 435 px de large et 719 px de haut. Critère de B : celui de la
  section 1 (+30 % de côté utile à 2 560 px, rien de perdu à 1 366 px).
- **D-16 — Grilles concernées par D.2.** Une grille de page est une grille dont les enfants sont des blocs de la
  page (cartes, graphes, tuiles, colonnes). Elle lit le conteneur `page`, sauf si elle vit dans une moitié ou une
  colonne qui change de largeur sans la page (moitiés des Sessions, colonne de la Tactique) : elle lit alors un
  conteneur local posé sur cette moitié. Les autres préfixes de fenêtre (`flex-row`, `col-span`, `row-span`,
  `basis-`) d'un fichier converti sont convertis avec sa grille, pour rester cohérents. Une grille interne à un
  composant (contenu d'une carte, d'un dialogue, d'une infobulle) garde ses préfixes.
- **D-17 — Masquages selon la largeur retirés (D-12).** Liste fermée, traitée en D.5 :
  `MatchHeader.foldedBar.tsx:192` (`hidden xl:flex` sur le rang), `SynthesisHighlightsSection.tsx:53`
  (`hidden sm:inline` sur « Perf »), `LeaderboardBlock.tsx:49-50` (deux colonnes masquées). La barre de
  `components/ui/combat-yield-display.tsx` reste masquée quand le bloc est étroit : ses chiffres restent
  affichés, aucune information n'est perdue.
- **D-18 — Mode comparaison des Sessions (D-12).** Le mode compact ne change plus le contenu : mêmes colonnes
  (D-10), mêmes libellés (`SessionSummaryCard.tsx:114`), mêmes indicateurs (`SessionColumnBody.tsx:60`), mêmes
  étiquettes de donuts (`_chartSections.tsx:101`). Seule la disposition change (D.3).
- **D-19 — Images de fond, cas particuliers.** (1) Le composant accepte une image (adresse) ou un canevas
  (`RecoloredMask`) avec sa taille d'origine passée en propriété. (2) Un cadre à proportions fixes
  (`aspect-[986/248] w-full`) garde ses proportions jusqu'à la largeur d'origine de l'image ; au-delà, sa hauteur
  reste celle de l'image et les côtés se remplissent de flou. (3) Le zoom de 5 % au survol de
  `SeasonPassPage.tsx:310` est conservé : c'est un effet passager, pas l'affichage au repos. (4) Une source plus
  étroite que la moitié du cadre (vignette de repli de `MatchHeader.backdrop.tsx:27`) s'affiche seulement en
  couche floue, sans centre net. (5) Les fonds décoratifs à opacité réduite suivent la même règle. (6) Un cadre
  plus haut que l'image (bannières de joueur de 1 048 × 196 px dans un cadre de 218 à 220 px, témoins avant) :
  l'image est agrandie juste assez pour remplir la hauteur, au plus 115 % (c'est l'affichage d'aujourd'hui,
  112 %) ; au-delà de la largeur ainsi obtenue, les côtés se remplissent de flou.
- **D-20 — Garde-rail des images (E.2).** Il interdit, dans `features/` et `components/` hors du composant,
  `bg-cover` et toute valeur `backgroundImage` qui contient `url(` (quelle que soit l'écriture), avec une liste
  d'exceptions datée pour les sprites (`components/ui/MedalIcon.tsx`, `features/asset-drawer/AssetCard.tsx`).
  Les `<img object-cover>` de la liste E.1 sont tenus par les tests de leurs composants.
- **D-21 — Routes non listées** : `groups.tsx`, `players/$.tsx`, `admin/*` et toute route future sont en Tableau de
  bord (défaut).
- **D-22 — Marge de la Pleine largeur (pilote, 2026-12-02, après le lot B).** Avec la marge commune, le plan de
  la Tactique au bureau à 1 366 px perdait 10 px de côté (348 → 338). Les pages à canevas passent d'abord : en
  Pleine largeur, la coquille n'ajoute de marge qu'au-delà de 40 px de marge totale
  (`max(0px, clamp(24px, 3.5cqi, 80px) - 40px)`). Mesuré : côtés inchangés à 1 366 px.
- **D-23 — Plus de plafond de hauteur pour la carte (pilote, 2026-12-02).** Le lot B a retiré le plafond fixe de
  720 px (`CANVAS_HEIGHT_CEILING`, présenté comme garde-fou de mémoire des calques). Mesuré par le pilote sur le
  Rejeu en lecture, à 2 560 × 1 440 et une densité de 1,75 : toile de 3 598 × 1 806 px ; 60 images/s sur deux
  passages, 50 images/s (p95 50 ms) sur un troisième, machine chargée ; ancienne version, même fenêtre :
  1 467 × 1 260 px, 60 images/s. Pas de nouveau plafond sans mesure qui le justifie (pas de sur-correction) ;
  la fluidité du Rejeu sur grand écran entre dans les vérifications à l'écran du user.
- **D-24 — Une seule marge pour les trois gabarits (pilote, 2026-12-02, après le lot D ; remplace D-22).** La
  marge commune faisait perdre au briefing de la Recherche de joueur ses 8 colonnes sur le site à 1 366 px (8 → 4 :
  boîte de 1 304 px sous le seuil de 1 256 px de sa grille). La règle de D-22 s'applique à tous les gabarits :
  `max(0px, clamp(24px, 3.5cqi, 80px) - 40px)`, rien sous ~1 150 px de coquille, au plus 40 px (64 px de marge
  totale de chaque côté à 2 560 px). Mesuré à 1 366 px : boîte de 1 336 px sur le site (1 320 avant), 1 111 px au
  bureau (1 111 avant), aucune grille avec moins de colonnes, côtés du Rejeu et de la Tactique inchangés.
- **D-25 — Pas de colonne gagnée au-delà de 1 080 px de boîte (pilote, 2026-12-02).** Les grilles de page sont
  des rangées de deux, des bandes de tuiles déjà complètes ou des listes de longueur variable : aucune ne remplit
  la condition de D-3 (colonnes en plus qui divisent le nombre d'éléments). Sur grand écran, les cartes
  s'élargissent sans se multiplier ; la Synthèse garde ses rangées de deux graphes (la maquette en montrait trois).
  Les rangées de deux graphes des Sessions décident chacune sur leur largeur (`auto-fit`, piste de 22 rem) au lieu
  d'un conteneur local par moitié (pistes `grid-rows-subgrid`, non vérifiables sans navigateur).
- **D-26 — Volet des référentiels épinglé (pilote, 2026-12-02, revue finale).** Au bureau à 1 366 px, le volet
  épinglé (360 px) laisse une boîte d'environ 766 px : les grilles lisent cette largeur réelle et passent à moins de
  colonnes, et la comparaison des Sessions s'empile, là où l'ancienne règle de fenêtre serrait quatre cartes dans
  766 px. Accepté : c'est le but des grilles sur le conteneur ; D-3 se mesure volet non épinglé (D-13). À voir à
  l'écran par le user (ligne de vérification dédiée).
- **D-27 — Triage de la revue finale (pilote, 2026-12-02).** Deux relecteurs Fable (contenu et mise en page ; web,
  tests et code mort), aucun P0 ni P1. Corrigés dans le lot : Cinéma du Rejeu qui lit la largeur de la page cachée
  (vu par les deux relecteurs), carte « Outils de destruction » apparue en pleine page avec « Non attribué » seul
  (contraire à D-12), saut de hauteur des bandeaux du passe au chargement, deux commentaires faux, titres de test
  vides. Au backlog : motif du garde-rail des grilles trop étroit, gabarit des routes sans test. Accepté : D-26.
  Jeté : garde `rosterHeight` affaibli (repris dans la correction du Cinéma).

## 4. Pistes, ordre et modèles

Chemin critique : lot A (le socle des gabarits), puis lot B. Après A, trois pistes parallèles, chacune dans son
worktree sous `Downloads/Scripts` (jamais `C:\t`), branche d'agent tirée de `feat/largeur-pages` :

| Piste | Lots | Modèle | Effort |
|---|---|---|---|
| Socle (pilote) | A | Sonnet | rapide |
| P1 | B (Rejeu, Tactique) | Sonnet | moyen |
| P2 | C (tableaux de matchs) | Haiku | rapide |
| P3 | E (images de fond) puis D (grilles) | Sonnet | E moyen, D lourd |
| Ouverture et clôture | étape 0, revue finale | Fable | rapide |

Fusions dans `feat/largeur-pages` dans l'ordre D-8 : A, B, C, E, D. Une branche d'agent est supprimée dès sa
fusion. Témoins avant et après : mesures prises par le **pilote** dans le navigateur, sur le serveur de
développement, aux trois largeurs (les agents n'ouvrent pas de navigateur).

## 5. Étapes

### Étape 0 — Ouverture (Fable)

- [x] 0.1 Relire ce plan sur pièces : chaque ligne citée en section 2 existe encore à l'endroit dit. Relecture
  Fable du 2026-12-02 ; écarts et choix laissés ouverts intégrés en section 3 (D-13 à D-21, faits corrigés).
- [x] 0.2 Témoins avant (pilote) : aux trois largeurs, au bureau, largeur du contenu, côté de la carte du Rejeu,
  côté du plan de la Tactique, nombre de colonnes des grilles de l'Accueil, de la Synthèse, des Sessions (volet
  ouvert et fermé), de la fiche du match, colonnes du tableau de l'Explorateur lisibles sans défiler,
  agrandissement de chaque image de fond de la liste E. Sortie rangée dans
  `.ai/annexes_largeur/temoins_avant.md`. Image de la page du passe de combat non mesurable (page vide pour le
  joueur mesuré) ; celle du widget de l'Accueil est mesurée.
- [x] 0.3 Même relevé sur le site aux trois largeurs (même fichier).

Gate : le fichier de témoins existe et couvre chaque mesure listée. Passé le 2026-12-02.

### Lot A — Socle des gabarits (chemin critique)

- [x] A.1 `gabarit?: 'lecture' | 'tableau' | 'pleine'` dans les données statiques de route
  (`app/router/index.ts`) et fonction `gabaritDeLaRoute(matches)` à côté de `piedDePageAffiche`, avec ses tests.
- [x] A.2 `ShellMain` pose `data-gabarit` sur la boîte de contenu et en fait un conteneur nommé ; les plafonds et
  la marge de D-1 vivent dans `globals.css`, identiques au bureau et sur le site (D-2). La marge s'ajoute aux
  24 px que les pages posent déjà, sans les doubler. Le pied de page devient une boîte sœur au même gabarit.
- [x] A.3 Déclarer le gabarit des 14 routes de D-9 (Pleine largeur et Lecture).
- [x] A.4 Mettre à jour `AppShell.chrome.test.tsx` (le test de la boîte plafonnée) : un cas par gabarit, au bureau
  et sur le site.

Gate : `npm run typecheck`, `npx vitest run src/components/shell src/app --maxWorkers=2`, `npm run lint` ; le
pilote mesure la largeur du contenu de trois routes (une par gabarit) aux trois largeurs, au bureau et sur le
site : 1 040, jusqu'à 1 920, sans plafond.
**Passé le 2026-12-02** (commit `d787c39108`) : typecheck 0, 416 tests verts (rejoués par le pilote), eslint des
20 fichiers, couleurs et frontières propres. Mesures du pilote (largeur de la boîte de contenu) : Lecture 1 040
aux trois largeurs ; Tableau de bord, site 1 319 / 1 834 / 1 920, bureau 1 095 / 1 610 / 1 920 ; Pleine largeur,
site 1 319 / 1 834 / 2 448, bureau 1 095 / 1 610 / 2 208. À 1 366 px la marge vaut déjà 3,5 % de la coquille
(47 px de chaque côté sur le site, 39 au bureau) : le contenu du bureau passe de 1 111 à 1 095 px. Les témoins
avant de « reglages » ont été pris sur `/fr/settings`, qui n'est pas la page des Réglages (`/settings`) : le
script de mesure est corrigé.

### Lot B — Rejeu et Tactique (piste P1)

- [x] B.1 Cadre Standard du Rejeu : le contenu n'est plus plafonné à 1 200 px ; la colonne équipes et
  fil garde 360 px ; la carte prend le reste, bornée par la hauteur. Mettre à jour
  `ReplayPage.frames.test.tsx:415-418` et le commentaire de `cotesStandard.ts`.
- [x] B.2 Cadre Cinéma : vérifier qu'il prend toute la largeur du corps sous le gabarit Pleine largeur (aucun
  changement attendu).
- [x] B.3 Tactique : le corps et le plan suivent la largeur du conteneur ; la colonne de zone garde sa largeur.
  Le plein cadre existant est inchangé.

Gate : `npx vitest run src/features/match-replay src/features/tactical --maxWorkers=2` ; mesure du pilote :
à 2 560 px, carte et plan > 1 200 px de côté ; à 1 366 px, côtés au moins égaux aux témoins avant (critère
remplacé par celui de la section 1 et de D-15 : +30 %).
**Passé le 2026-12-02** (commit `65d9252e4e`, marge D-22 `696c528626`) : 535 fichiers et 7 516 tests verts rejoués
par le pilote sur la branche intégrée ; six témoins du moteur de la toile régénérés (le banc offre 752 px de haut
au lieu du plafond de 720). Mesures du pilote (côté utile, avant → après) : Rejeu site 360 → 360, 672 → 672,
720 → 1 032 (+43 %) ; bureau 424 → 424, 720 → 736, 720 → 1 096 (+52 %). Tactique site 360 → 360, 377 → 624,
435 → 984 (+126 %) ; bureau 348 → 348, 435 → 536, 435 → 898 (+106 %). Fluidité : D-23.

### Lot C — Tableaux de matchs (piste P2)

- [x] C.1 Vérifier sur pièces que les tableaux de la section 2 et les cinq ajoutés en section 3 (faits corrigés)
  gardent toutes leurs colonnes et défilent sur le côté sous les trois gabarits (aucune modification attendue).
  Les neuf tableaux défilent (enveloppes relevées) ; aucune colonne ne dépend de la largeur.
- [x] C.2 `SessionMatchesTable` en mode compact : mêmes colonnes qu'en pleine page, défilement sur le côté (D-10) ;
  retirer `COMPACT_HIDDEN_COLUMNS` s'il n'a plus d'usage, et le test qui le tenait. Retiré ; tests réécrits.

Gate : `npx vitest run src/features/session-detail src/features/explorer --maxWorkers=2`.
**Passé le 2026-12-02** (commits `4a8e6fbfdb`, `b951314b63`) : 523 tests verts, typecheck 0 ; renvois au plan
retirés des commentaires par le pilote. Mesure du pilote : tableau de la Recherche de joueur 25/25 colonnes
lisibles à 2 560 px.

### Lot E — Images de fond (piste P3, avant D)

- [x] E.0 Mesurer la taille d'origine de chaque source de la liste E.1 (bannière du joueur : plusieurs exemples
  du parc) ; résultat dans `.ai/annexes_largeur/images_de_fond.md`.
- [x] E.1 Composant partagé `ImageDeFondCadree` sous `components/ui/` (règle D-5 ; taille d'origine lue au
  chargement de l'image ; repli sans flou tant qu'elle n'est pas chargée ; respect de la réduction des
  animations pour le fondu d'`HomeHeroBanner`). Les neuf usages, liste fermée :
  1. `features/home/HomeHeroBanner.tsx:113` (les deux couches du fondu enchaîné) ;
  2. `features/home/HomeSpartanIdentityBanner.tsx:95-100` ;
  3. `features/explorer/ExplorerTargetIdentityBanner.tsx:146-147` ;
  4. `features/match-view/MatchHeader.backdrop.tsx:39` ;
  5. `features/home/HomeBattlePassPanel.tsx:163` ;
  6. `features/palmares/SeasonPassPage.tsx:310` ;
  7. `features/palmares/SeasonPassPage.tsx:432` ;
  8. `features/home/HomeAscensionWidget.tsx:63-64` ;
  9. `features/home/HomePrestigeSection.tsx:169-170` ;
  10. `features/home/HomeSpartanIdentityBanner.tsx:130-135` (plaque Halo 5, `RecoloredMask`, source 1 296 × 272) ;
  11. `features/explorer/ExplorerTargetIdentityBanner.tsx:158-163` (même cas) ;
  12. `features/explorer/ExplorerTargetIdentityBanner.tsx:83-90` (même cas, branche sans identité).
  Cas particuliers : D-19.
- [x] E.2 Garde-rail `*.guard.test.ts` : aucun `bg-cover` ni `backgroundImage: url(` dans `features/` hors du
  composant (liste d'exceptions datée, vide si possible ; les sprites de médailles et d'assets ne sont pas des
  images de fond cadrées et restent hors du garde-rail, motif écrit dans le test).

Gate : `npx vitest run src/components/ui src/features/home src/features/explorer src/features/match-view src/features/palmares --maxWorkers=2` ;
mesure du pilote : aucun agrandissement > 100 % aux trois largeurs.
**Passé le 2026-12-02** (commit `6ceff0b6b8`) : E.0, E.1 (douze usages, plus `NameplateFond` pour les trois
plaques Halo 5) et E.2 faits ; 1 600 tests verts (dossiers du gate plus `spartan-customizer`) ; le garde-rail
échouait sur l'état d'avant (11 occurrences dans 6 fichiers). Mesure du pilote à 2 560 px (site) : en-tête
1 600 × 450 à 100 %, image de carte 1 516 × 852 à 100 %, widget du passe 986 × 248 à 100 %, `prestige-bg` à
100 % ; bannières de joueur à 111-112 % et `auntie-dot` à 113 %, cadres plus hauts que l'image (D-19, ≤ 115 %).
Rendu des côtés floutés vu à l'écran sur l'Accueil à 2 560 px. Reste à contrôler par le user : le fondu en
dégradé (non vérifiable sous jsdom).

### Lot D — Grilles des tableaux de bord (piste P3, après E)

- [x] D.1 Seuils de conteneur nommés, une seule source dans `globals.css`, choisis selon D-3.
- [x] D.2 Convertir les grilles de page des 88 fichiers relevés par
  `grep -rlE "(sm|md|lg|xl|2xl):grid-cols-" apps/web/src --include=*.tsx` (hors tests), fichier par fichier ;
  les grilles qui ne dépendent pas de la page (contenu d'un dialogue, d'une infobulle) restent telles quelles,
  avec leur motif noté dans la liste d'avancement `.ai/annexes_largeur/grilles.md`.
- [x] D.3 Sessions : les deux moitiés décident sur leur propre largeur ; le mode compact ne change plus le
  contenu (D-18) ; retirer l'aide `compact` de
  `_chartSections.tsx` si les requêtes de conteneur la remplacent, avec son garde-rail
  `sessionShrink.guard.test.ts` réécrit pour la nouvelle règle (pas de code mort).
- [x] D.4 Garde-rail : compteur gelé des préfixes de fenêtre sur `grid-cols-` dans `features/`, qui ne peut que
  baisser.
- [x] D.5 Retirer les trois masquages selon la largeur de D-17 (l'information reste affichée à toute largeur).

Gate : `npx tsc -b`, `npm run lint`, `node ../../tools/lint-cross-feature-imports.mjs`, tests des dossiers touchés ;
mesure du pilote : aucun nombre de colonnes inférieur au témoin avant, aux trois largeurs, bureau et site.
**Passé le 2026-12-02** (25 commits, de `307f530e71` à `c52e63b12c`, liste dans `.ai/annexes_largeur/grilles.md`) :
quatre seuils nommés (600, 720, 960, 1 080 px de boîte) ; 100 grilles converties dans 78 fichiers, 12 gardées sur
la fenêtre avec motif (contenus de carte et de dialogue), compteur gelé à 12 ; D.3 : la comparaison des Sessions
affiche le contenu de la pleine page (libellés, anneaux, cartes « Frags et usages » en comptes, tous les outils),
variantes `compact` retirées avec leurs tests ; D.5 : rang, résultat, performance et mainmise de la barre repliée,
« Perf » de la Synthèse et deux colonnes du classement visibles à toute largeur. Gates des agents verts (typecheck,
eslint, couleurs, frontières, 3 154 tests sur les derniers dossiers touchés). Mesure du pilote : aucune grille avec
moins de colonnes aux six configurations, après D-24 (une perte à 1 366 px sur le site, corrigée par D-24).

### Clôture

- [x] F.1 Pilote : `npx vitest run` complet une fois sur `feat/largeur-pages`, `npm run typecheck`, `npm run lint`,
  `npm run lint:colors`, `node ../../tools/lint-cross-feature-imports.mjs` (depuis `apps/web`). Après les
  corrections de revue (`e723415fa8`) : 1 528 fichiers, 16 673 tests verts ; typecheck purgé 0 ; eslint 0 erreur
  (26 avertissements préexistants) ; couleurs et frontières propres. Le passage précédent avait trouvé le garde
  `resizeObserver` rouge (corrigé). Aucun changement côté Go ni configuration : pas de `go test`.
- [x] F.2 Témoins après aux trois largeurs, comparés aux témoins avant ; écart non voulu = item rouvert.
  `.ai/annexes_largeur/temoins_apres.md`. Aucune grille avec moins de colonnes ; Rejeu et Tactique : section 5,
  lot B ; images ≤ 100 % hors cadres plus hauts (≤ 113 %) ; comparaison des Sessions : mêmes colonnes à 1 366 px,
  rangées de deux graphes par moitié dès 1 920 px, tableau à 24 colonnes qui défile (11 avant, colonnes masquées).
  Cinéma du Rejeu non mesurable dans le navigateur du pilote (plein écran refusé dans un cadre intégré) : tenu par
  ses tests et par la vérification à l'écran `largeur-01-rejeu`.
- [x] F.3 Revue adversariale du diff cumulé (Fable, skills `adversarial-review` et `levelup-revue`). Triage : D-27.
- [x] F.4 `docs/FOUNDATIONS_GUIDE.md` (anglais et français) : paragraphe « gabarits de page et grilles sur le
  conteneur » ; commentaire de `_chartSections.tsx` mis à jour. Section 3.8 des deux guides (`3e51a624c6`).
- [x] F.5 Vérifications à l'écran du user : lignes `largeur-*` dans l'artefact des vérifications (Rejeu,
  Tactique, Accueil, Recherche de joueur, Sessions volet ouvert, fiche du match, une page Lecture). Sept lignes
  `largeur-01` à `largeur-07` (ordre 1150 à 1156), état « à venir » jusqu'à la fusion dans la release.
- [x] F.6 Skill `delivery-checklist` et complément `levelup-livraison` ; entrée du journal ; fusion dans la
  release selon D-11, sur accord du user. Accord : D-11 (« v8.3.0 oui »).

## 6. Reprise de session

Avancement : cases de ce fichier, puis `git log --oneline -10` sur `feat/largeur-pages` et ses branches d'agent,
puis `ListAgents` (une autre session a pu reprendre un worktree). Reprendre au premier item sans statut de la piste.

## 7. Découvertes

Toute découverte hors périmètre est notée ici, datée, sans correctif.

- [2026-12-02] `LeaderboardBlock.tsx:49-50` masque des colonnes selon la fenêtre (`hidden sm:table-cell`,
  `hidden lg:table-cell`). Ce n'est pas un tableau de matchs : hors D-4, à proposer au user.
