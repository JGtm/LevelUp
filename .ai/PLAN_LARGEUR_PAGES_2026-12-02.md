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

- sur un écran de 2 560 px, la carte du Rejeu (cadre Standard) et le plan de la Tactique dépassent 1 200 px de côté,
  contre 807 et 697 px aujourd'hui (mesures de la maquette, à refaire sur l'app en témoin avant) ;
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

- [ ] 0.1 Relire ce plan sur pièces : chaque ligne citée en section 2 existe encore à l'endroit dit.
- [ ] 0.2 Témoins avant (pilote) : aux trois largeurs, au bureau, largeur du contenu, côté de la carte du Rejeu,
  côté du plan de la Tactique, nombre de colonnes des grilles de l'Accueil, de la Synthèse, des Sessions (volet
  ouvert et fermé), de la fiche du match, colonnes du tableau de l'Explorateur lisibles sans défiler,
  agrandissement de chaque image de fond de la liste E. Sortie rangée dans
  `.ai/annexes_largeur/temoins_avant.md`.
- [ ] 0.3 Même relevé sur le site aux trois largeurs.

Gate : les deux fichiers de témoins existent et couvrent chaque mesure listée.

### Lot A — Socle des gabarits (chemin critique)

- [ ] A.1 `gabarit?: 'lecture' | 'tableau' | 'pleine'` dans les données statiques de route
  (`app/router/index.ts`) et fonction `gabaritDeLaRoute(matches)` à côté de `piedDePageAffiche`, avec ses tests.
- [ ] A.2 `ShellMain` pose `data-gabarit` sur la boîte de contenu et en fait un conteneur nommé ; les plafonds et
  la marge de D-1 vivent dans `globals.css`, identiques au bureau et sur le site (D-2). La marge s'ajoute aux
  24 px que les pages posent déjà, sans les doubler.
- [ ] A.3 Déclarer le gabarit des 14 routes de D-9 (Pleine largeur et Lecture).
- [ ] A.4 Mettre à jour `AppShell.chrome.test.tsx` (le test de la boîte plafonnée) : un cas par gabarit, au bureau
  et sur le site.

Gate : `npm run typecheck`, `npx vitest run src/components/shell src/app --maxWorkers=2`, `npm run lint` ; le
pilote mesure la largeur du contenu de trois routes (une par gabarit) aux trois largeurs, au bureau et sur le
site : 1 040, jusqu'à 1 920, sans plafond.

### Lot B — Rejeu et Tactique (piste P1)

- [ ] B.1 Cadre Standard du Rejeu : le contenu n'est plus plafonné à 1 200 px ; la colonne équipes et
  fil garde 360 px ; la carte prend le reste, bornée par la hauteur. Mettre à jour
  `ReplayPage.frames.test.tsx:415-418` et le commentaire de `cotesStandard.ts`.
- [ ] B.2 Cadre Cinéma : vérifier qu'il prend toute la largeur du corps sous le gabarit Pleine largeur (aucun
  changement attendu).
- [ ] B.3 Tactique : le corps et le plan suivent la largeur du conteneur ; la colonne de zone garde sa largeur.
  Le plein cadre existant est inchangé.

Gate : `npx vitest run src/features/match-replay src/features/tactical --maxWorkers=2` ; mesure du pilote :
à 2 560 px, carte et plan > 1 200 px de côté ; à 1 366 px, côtés au moins égaux aux témoins avant.

### Lot C — Tableaux de matchs (piste P2)

- [ ] C.1 Vérifier sur pièces que les six tableaux de la section 2 gardent toutes leurs colonnes et défilent sur
  le côté sous les trois gabarits (aucune modification attendue).
- [ ] C.2 `SessionMatchesTable` en mode compact : mêmes colonnes qu'en pleine page, défilement sur le côté (D-10) ;
  retirer `COMPACT_HIDDEN_COLUMNS` s'il n'a plus d'usage, et le test qui le tenait.

Gate : `npx vitest run src/features/session-detail src/features/explorer --maxWorkers=2`.

### Lot E — Images de fond (piste P3, avant D)

- [ ] E.0 Mesurer la taille d'origine de chaque source de la liste E.1 (bannière du joueur : plusieurs exemples
  du parc) ; résultat dans `.ai/annexes_largeur/images_de_fond.md`.
- [ ] E.1 Composant partagé `ImageDeFondCadree` sous `components/ui/` (règle D-5 ; taille d'origine lue au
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
  9. `features/home/HomePrestigeSection.tsx:169-170`.
- [ ] E.2 Garde-rail `*.guard.test.ts` : aucun `bg-cover` ni `backgroundImage: url(` dans `features/` hors du
  composant (liste d'exceptions datée, vide si possible ; les sprites de médailles et d'assets ne sont pas des
  images de fond cadrées et restent hors du garde-rail, motif écrit dans le test).

Gate : `npx vitest run src/components/ui src/features/home src/features/explorer src/features/match-view src/features/palmares --maxWorkers=2` ;
mesure du pilote : aucun agrandissement > 100 % aux trois largeurs.

### Lot D — Grilles des tableaux de bord (piste P3, après E)

- [ ] D.1 Seuils de conteneur nommés, une seule source dans `globals.css`, choisis selon D-3.
- [ ] D.2 Convertir les grilles de page des 88 fichiers relevés par
  `grep -rlE "(sm|md|lg|xl|2xl):grid-cols-" apps/web/src --include=*.tsx` (hors tests), fichier par fichier ;
  les grilles qui ne dépendent pas de la page (contenu d'un dialogue, d'une infobulle) restent telles quelles,
  avec leur motif noté dans la liste d'avancement `.ai/annexes_largeur/grilles.md`.
- [ ] D.3 Sessions : les deux moitiés décident sur leur propre largeur ; retirer l'aide `compact` de
  `_chartSections.tsx` si les requêtes de conteneur la remplacent, avec son garde-rail
  `sessionShrink.guard.test.ts` réécrit pour la nouvelle règle (pas de code mort).
- [ ] D.4 Garde-rail : compteur gelé des préfixes de fenêtre sur `grid-cols-` dans `features/`, qui ne peut que
  baisser.

Gate : `npx tsc -b`, `npm run lint`, `node tools/lint-cross-feature-imports.mjs`, tests des dossiers touchés ;
mesure du pilote : aucun nombre de colonnes inférieur au témoin avant, aux trois largeurs, bureau et site.

### Clôture

- [ ] F.1 Pilote : `npx vitest run` complet une fois sur `feat/largeur-pages`, `npm run typecheck`, `npm run lint`,
  `npm run lint:colors`, `node tools/lint-cross-feature-imports.mjs` (depuis `apps/web`).
- [ ] F.2 Témoins après aux trois largeurs, comparés aux témoins avant ; écart non voulu = item rouvert.
- [ ] F.3 Revue adversariale du diff cumulé (Fable, skills `adversarial-review` et `levelup-revue`).
- [ ] F.4 `docs/FOUNDATIONS_GUIDE.md` (anglais et français) : paragraphe « gabarits de page et grilles sur le
  conteneur » ; commentaire de `_chartSections.tsx` mis à jour.
- [ ] F.5 Vérifications à l'écran du user : lignes `largeur-*` dans l'artefact des vérifications (Rejeu,
  Tactique, Accueil, Recherche de joueur, Sessions volet ouvert, fiche du match, une page Lecture).
- [ ] F.6 Skill `delivery-checklist` et complément `levelup-livraison` ; entrée du journal ; fusion dans la
  release selon D-11, sur accord du user.

## 6. Reprise de session

Avancement : cases de ce fichier, puis `git log --oneline -10` sur `feat/largeur-pages` et ses branches d'agent,
puis `ListAgents` (une autre session a pu reprendre un worktree). Reprendre au premier item sans statut de la piste.

## 7. Découvertes

Toute découverte hors périmètre est notée ici, datée, sans correctif.

- [2026-12-02] `LeaderboardBlock.tsx:49-50` masque des colonnes selon la fenêtre (`hidden sm:table-cell`,
  `hidden lg:table-cell`). Ce n'est pas un tableau de matchs : hors D-4, à proposer au user.
