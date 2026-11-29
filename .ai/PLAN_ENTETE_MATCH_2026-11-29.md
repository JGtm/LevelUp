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

- [ ] 0.1 Brique : signature de la fonction et du champ neufs, ordre de choix (hero, screenshot), tests.
- [ ] 0.2 Serveur : comment la grande image est obtenue (appel authentifié Discovery déjà câblé pour
  la miniature, ou page publique anonyme), où vit le cache (chemin par `PathResolver`, desktop
  `DataRoot`), conversion WebP (`nativewebp`, déjà dans `go.mod`), route servie et ses en-têtes de
  cache, garde du catalogue (`assets.Gate`, versions jouées), compteurs et logs de dégradation.
- [ ] 0.3 Contrat d'API : nom et forme du champ de l'en-tête, capability du titre (`capabilities.toml`),
  OpenAPI et `generated.ts`, lecteur de production (règle 18).
- [ ] 0.4 Web : découpage des composants (fichiers ≤ 500 lignes), détection du repli (observateur
  d'intersection, pas d'écouteur de défilement), décalages collants avec la coquille de l'app
  (`SoloFiltersBar`, `PageHeader`, `STICKY_BELOW_TABS_CLASS`), tokens de couleur du bandeau (skill
  `color-tokens`), textes i18n neufs (fr, en), accessibilité (la barre repliée ne double pas les
  annonces), mouvement réduit.
- [ ] 0.5 Pages de la piste D : pour chacune, le conteneur de défilement, le décalage, ce qui doit
  rester sous la ligne collante ; l'état de la question côté bureau (recherche dans `.ai/`, `docs/`,
  `apps/desktop/`).
- [ ] 0.6 Tests et témoins par piste : commandes exactes des gates, tests à écrire, ce qui prouve que
  rien n'a changé ailleurs (miniatures des listes intactes, `BuildAssetImageURL` inchangée).

Gate : section « Conception » complète ; chaque item ci-dessus y renvoie ; aucune décision laissée à
une piste.

## Piste A : brique `halo-api` (Sonnet)

- [ ] A.1 Fonction et champ neufs selon 0.1, tests unitaires (table de chemins réels relevés sur cinq
  cartes : Streets, Bazaar, Live Fire, Recharge, Aquarius).
- [ ] A.2 README ou notes de version de la brique.
- [ ] A.3 PR sur `JGtm/halo-api`, CI verte, squash-merge, tag `v1.1.0`, release GitHub
  (`gh release create v1.1.0 -R JGtm/halo-api --title v1.1.0 --generate-notes --verify-tag`).

Gate : `go test ./...` et `go vet ./...` dans le clone ; CI du dépôt verte ; `git tag` montre `v1.1.0`.

## Piste B : serveur LevelUp (Sonnet)

- [ ] B.1 `go get github.com/JGtm/halo-api@v1.1.0` et `make tidy`.
- [ ] B.2 Obtention, conversion WebP et cache de la grande image selon 0.2, avec tests.
- [ ] B.3 Champ de l'en-tête et capability selon 0.3 ; OpenAPI ; `make generate-types`. Commit du
  contrat en premier, signalé au pilote (débloque la piste C).
- [ ] B.4 Tests handlers et service selon 0.6.

Gate : `go test` des paquets touchés et de `internal/archlint/` ; `go test ./internal/contracttest/...` ;
golangci-lint sur les paquets touchés (0 nouveau constat) ; `make check-types`.

## Piste C : en-tête web de la fiche du match (Sonnet)

Part dès le commit de contrat de B.3.

- [ ] C.1 Carte d'en-tête selon D-1 à D-3 et 0.4 (image, voile, repli de D-6).
- [ ] C.2 Barre repliée selon D-4.
- [ ] C.3 Onglets collants de la fiche selon D-5.
- [ ] C.4 Textes i18n neufs dans chaque langue de `config/locales.toml`.
- [ ] C.5 Tests : mise à jour de `MatchHeader.test.tsx` et des tests de la page (toutes les
  informations présentes, repli image, barre repliée), aucun test supprimé sans justification écrite.

Gate : `npx vitest run src/features/match-view --maxWorkers=2` ; `make check-types` ; lint web ;
`node tools/lint-cross-feature-imports.mjs` ; gardes `*.guard.test.ts` concernées.

## Piste D : onglets collants des autres pages (Sonnet)

- [ ] D.1 Réglages.
- [ ] D.2 Séries temporelles.
- [ ] D.3 Aide.
- [ ] D.4 Administration.
- [ ] D.5 Tests ou garde selon 0.5 et 0.6.

Gate : `npx vitest run` sur les dossiers des quatre pages `--maxWorkers=2` ; `make check-types`.

## Intégration, revue, fusion (pilote, revue Fable)

- [ ] I.1 Fusion des pistes B, C, D dans `feat/entete-match` ; branches de piste supprimées.
- [ ] I.2 Gates globaux une fois : `npx vitest run` complet, `make check-types`, lint web,
  `cd apps/go-api && go test ./...`, golangci-lint (ratchet).
- [ ] I.3 Revue adversariale Fable du diff cumulé (une ronde, P0/P1 corrigés, P2 au backlog).
- [ ] I.4 Fusion dans `release/v8.3.0`, CI verte (`gh run list --branch release/v8.3.0 --workflow CI --limit 1`).
- [ ] I.5 Lignes de contrôle à l'écran dans l'artefact des vérifications (en-tête, repli et image,
  barre repliée, onglets collants des cinq pages, thème clair, match Halo 5).
- [ ] I.6 Journal (`.ai/thought_log.md`), registre des reports, plan archivé.

## Conception

(Remplie par l'étape 0.)

## Découvertes

Correctifs hors périmètre interdits : noter ici, ne pas traiter.

- Proposition du user du 29/11 à instruire hors de ce plan : miniatures de carte dans les tableaux qui
  listent des cartes (fond de cellule, de ligne ou vignette).
