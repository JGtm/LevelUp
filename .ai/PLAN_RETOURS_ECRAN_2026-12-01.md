# Plan : retours à l'écran du 1er décembre (8.3.0)

Objectif : traiter les retours du user du 1er décembre sur la 8.3.0 (Carrière, page du match, Médias, fil du rejeu),
préparer le graphe Relations « par jour et moment » et ouvrir l'étude du MVP dans le temps par des maquettes.
Critère de succès : chaque item est statué ; les changements visibles ont leur ligne « à faire » dans l'artefact des
vérifications ; CI verte sur `release/v8.3.0`.

- Contrat d'exécution : skill `plan-execution` + `levelup-plan`. Statuts : `[x]` fait, `[~]` couvert ailleurs
  (référence), `[!]` non traité (motif écrit). Aucune case vide à la clôture. Un item est clos quand son gate est passé et
  son résultat écrit sous sa ligne.
- Reprise de session : lire les cases de ce fichier, puis `git log --oneline -15` sur `release/v8.3.0`.
- Statut : **GO du user le 2026-12-01 (« Go pour le jalon 1 ET le jalon 3 pour la version 8.3.0. Ok avec tes recos pour
  les filtres retenus dans la page Médias. Tu peux préparer la maquette MVP maintenant »).** D-5 et D-6 confirmés.

## Décisions

- D-1 (user, 01/12) Rivalités : le graphe en papillon revient, dans une carte grise (titre, (i)). Maquette
  `.ai/annexes_retours_1201/maquette_cartes_tableaux.html`, validée.
- D-2 (user, 01/12) Historique des rencontres (page du match) : carte grise, tableau bord à bord. Validé sur la maquette.
- D-3 (user, 01/12) Tableau des scores : un tableau par équipe, chacun dans sa carte grise, nom et issue de l'équipe dans
  le bandeau. Validé sur la maquette (version 2).
- D-4 (pilote, recommandation) Carrière : « Joueurs les plus croisés » et « Rivalités » l'une sous l'autre. Côte à côte,
  le tableau défile en largeur. Le tableau des joueurs croisés est posé bord à bord dans sa carte.
- D-5 (pilote, recommandation) Page Médias : les choix de filtres se retiennent d'une visite à l'autre (auteurs, type,
  tri, regroupement, « aimés »). Carte, mode et liste de lecture restent propres à la visite : retenus, ils masqueraient
  des médias sans que le user s'en souvienne.
- D-6 (pilote, recommandation confirmée le 01/12) Pistes son des vidéos : la règle d'élection du « jeu » est revue, pas
  rustinée par un seuil de volume. Aujourd'hui (`classifyGameComponent`) elle élit la composante la plus continue,
  mesurée par rapport à son PROPRE niveau fort : un souffle constant et presque muet est « parfaitement continu » et
  gagne. Nouvelle règle : ne sont candidates que les composantes qui pèsent réellement dans le mix complet (part et
  activité déjà calculées par la régression de `decideFullMix`) ; parmi elles, la plus continue. Le titre de piste OBS
  reste prioritaire. Les bornes se fixent sur la mesure des clips du poste (B2).
- D-7 (user, 01/12) Relations « par jour et moment » : maquette du 29/11 validée (quatre moments, nuit rattachée au jour
  d'avant, vue par défaut) ; code DANS LA 8.3.0 (go du 01/12), jalon 3, branche depuis `release/v8.3.0`.
- D-8 (user, 01/12) MVP et LVP dans le temps : étude par maquettes d'abord, pour Sessions, page du match, Séries
  temporelles, Escouade ; Explorer, Tendances et Synthèse seulement si un usage s'y trouve. Aucun code avant validation.
- D-9 (user, 01/12) Le bouton des réglages du rejeu qui recouvre les équipes : vérification à l'écran reportée.

Au user seul : la régénération des pistes son des clips (B3), la validation des maquettes du MVP, la fusion dans `main`.

## Jalon 1 : corrections (8.3.0)

Pistes parallèles, une branche `fix/retours-1201-<piste>` depuis `release/v8.3.0` et un worktree par agent sous
`Downloads/Scripts`, sans jonction vers `data/`. Chaque agent localise l'item sur pièces d'abord et note toute
découverte hors périmètre en bas de ce fichier, sans la corriger.

### Piste A : cartes grises (web, Sonnet, effort moyen)

- [x] A1 `CareerRivalsSection` : le papillon de `76fb63c58d^` revient dans la `SectionCard` actuelle (titre, (i), état
      vide pointillé, erreur). Tests de la section réécrits sur le papillon.
- [x] A2 `CareerTopEncountersSection` : tableau bord à bord dans la carte (plus de marge intérieure autour du tableau).
- [x] A3 Page du match, onglet Joueurs : « Historique des rencontres » dans une `SectionCard`, tableau bord à bord ; le
      titre de section hors carte disparaît.
- [x] A4 Tableau des scores : chaque tableau d'équipe dans sa carte grise, nom et issue de l'équipe dans le bandeau ;
      le cadre `border-2` et la ligne de titre dans le tableau disparaissent. MVP et LVP inchangés.

Gate A (dans `apps/web`) : `npx tsc -b --noEmit` ; `npx vitest run src/features/career src/features/match-view
--maxWorkers=2` ; `npx vitest run guard --maxWorkers=2` ; `node tools/lint-cross-feature-imports.mjs`.

Résultat A (01/12) : commit `2fd679f39e`. Gate rejoué par le pilote : `tsc` sans erreur ; career + match-view + gardes :
252 fichiers, 1 608 tests verts ; import croisé 0 violation (rapport de l'agent). Intégré dans `release/v8.3.0` par
avance rapide. Choix de l'agent gardé : pastille de couleur d'équipe dans le bandeau (sans elle, le réglage
d'accessibilité des couleurs d'équipe n'agirait plus sur le tableau). Découverte : la branche sans `hideCardWrapper` de
`MatchEncountersTable` n'a plus d'appelant (code mort, à retirer).

### Piste B : Médias (web + Go, Sonnet, effort moyen)

- [x] B1 `stores/mediaPrefsStore.ts` (zustand `persist`, clé `levelup-media-prefs`, sur le modèle de
      `relationsPrefsStore`) : auteurs, type, tri, regroupement, « aimés » (D-5). `MediaPage.tsx` le lit à la place de
      ses `useState`. Test du store et de la migration de défaut (« mes médias » tant que rien n'est choisi).
- [x] B2 Mesure, sur les sources des clips multipistes du poste (lecture seule, outil existant
      `cmd/migrate-hls-audio --analyze`) : part dans le mix, activité, part de silence et niveau de chaque composante,
      composante élue « jeu ». Résultat écrit sous cette ligne (tableau en annexe) ; les bornes de D-6 en découlent.
- [x] B3 `internal/media/hls_audio_analyze.go` : nouvelle règle d'élection (D-6), fonction pure testée sur les mesures
      de B2 (dont le clip du match 72b0a25e, Replay 2026-09-01 22-54-51). Liste des clips dont l'élection change ; leur
      régénération est un geste du user.

Gate B : gate web de A sur `src/features/media src/stores` ; `cd apps/go-api && go test ./internal/media/...`.

Résultat B (01/12) : commits `bc9983f82f` (B1), `e9994d07fb` (B3), `b445bea67f` (B2, annexe
`.ai/annexes_retours_1201/mesure_pistes_son.md`), `88fe1e1340` (garde de niveau relatif, demandé par le pilote). Règle :
titre OBS prioritaire ; sinon candidates = composantes actives, part >= 0,05 ET niveau p90 à au plus 30 dB sous la plus
forte du clip (mesure : vrais jeux jusqu'à 20,7 dB sous la plus forte, pistes muettes à 51,5 dB au moins ; le pilote avait
proposé 25 dB sur une estimation fausse, corrigée par la mesure) ; parmi elles la plus continue. 27 sources relancées :
deux clips changent (24/07 et 01/09, de 0:a:3 vers 0:a:1). Gate rejoué par le pilote après rebase : `go vet` et
`go test ./internal/media/...` verts ; `tsc` sans erreur ; media + stores + gardes : 198 fichiers, 1 100 tests verts.
Intégré dans `release/v8.3.0`. Geste du user : régénérer les deux clips (manœuvre au compte rendu de clôture).
Découverte : aucun outil ne régénère un clip qui a déjà son HLS (il faut supprimer son dossier HLS puis relancer
`cmd/backfill-media-hls`).

### Piste C : zones du fil (web, Sonnet)

- [x] C1 Constat du 01/12 (vérifié) : sur le match 38900a5e, le catalogue des zones installé, le document de rejeu et
      les événements du match sont identiques entre l'application de bureau et le dépôt ; le code web réel nomme 71
      frags sur 76. Le 02/12, le user voit les zones dans le fil sur le bureau : pas de défaut.
- [~] C2 Sans objet (C1 : pas de défaut) ; entrée du backlog retirée.

## Jalon 2 : maquettes du MVP dans le temps (pilote, validation du user avant tout code)

Prototype interactif, une page simple qui défile, joueurs fictifs.

Retours du user sur la maquette v1 (01/12) : calcul B retenu ; Sessions = part du temps dans chaque rôle pour le joueur
de la page (pas de comparaison entre joueurs) ; page du match = temps passé dans chaque rôle et phase du match ;
Séries temporelles sans « attendu » ; Escouade : un graphe à trouver ; Explorer : colonne « Placement » (place + titre,
largeur fixe) et « Contexte » en symbole. Maquette v2 publiée le 01/12.

Retours du user sur la v2 (01/12) : page du match validée, classement « depuis le début », variante carte de chaleur
demandée ; Sessions validé, à poser aussi dans le tiroir de comparaison avec place réservée (alignement avec la vue
compacte) ; Séries temporelles validé ; Escouade « part de chaque rôle par membre » validé, variante carte de chaleur
demandée ; Explorer validé ; Synthèse abandonné ; Tendances : proposer un ajout ; harmonisation (M0) accordée pour la
8.3.0. Maquette v3 publiée le 01/12 (cartes de chaleur match et escouade, tiroir des sessions, deux lignes Tendances).

- [x] M0 Harmonisation (D-10, recommandation) : le tableau des scores lit `is_mvp` / `is_lvp` du serveur ; le calcul
      du navigateur (`getMvpLvp`, `MatchScoreboard.logic.ts`) est supprimé avec ses tests ; les cases vertes et rouges
      par colonne restent. Accord du user le 01/12 (« ok pour harmoniser dans la 8.3.0 ») ; en cours, branche
      `fix/retours-1201-mvp` posée sur la release après la piste A (même fichier du tableau des scores).
      Résultat (01/12) : commit `07538c9a24` (l'entrée de journal de l'agent retirée du commit, reprise à la clôture) ;
      `getMvpLvp` et ses aides mortes supprimés ; test Go du départage pondéré ajouté ; Halo 5 passe par le même calcul.
      Gate rejoué par le pilote : `go test ./internal/analysis/` vert, `tsc` sans erreur, match-view + explorer + squad
      + gardes : 380 fichiers, 2 866 tests verts. Intégré dans `release/v8.3.0` par avance rapide.
- [x] M1 Définition commune : calcul B (pondéré, serveur), user 01/12. Ancien texte : à trancher avec le user, présentée dans la maquette : il existe deux calculs divergents (Go
      pondéré, `analysis/scoreboard_extremes.go`, servi en `is_mvp`/`is_lvp` mais lu par personne ; web non pondéré,
      `MatchScoreboard.logic.ts`, celui qu'on voit). Recommandation : le calcul Go devient la seule source. Bots : exclus
      du titre, comme aujourd'hui.
Maquette v5 validée par le user le 01/12 (`.ai/annexes_retours_1201/maquette_mvp_dans_le_temps.html`). Règles
communes : trois rôles à chaque instant (MVP, LVP, aucun), couleur binaire sans dégradé, titres « MVP / LVP … »
concis et factuels, rien sous un graphe que sa légende, noms de joueurs en blanc.

- [x] M2 Page du match : carte de chaleur seule, une ligne par joueur, tranches de 30 secondes, rôle à la fin de chaque
      tranche sur le classement cumulé depuis le début du match, temps par rôle à droite. Titre « MVP / LVP au fil du
      match ».
- [x] M3 Sessions : un anneau (part du temps MVP / aucun / LVP) pour le joueur de la page, sans libellé répété ; même
      carte dans le tiroir de comparaison, place réservée (bloc pointillé de même taille sans données). Titre « MVP /
      LVP sur la session ».
- [x] M4 Séries temporelles : barres empilées à 100 % par période, sans ligne « attendu ». Titre « MVP / LVP par
      période ».
- [x] M5 Escouade : barres « part de chaque rôle par membre ». Titre « MVP / LVP par membre ».
- [x] M6 Explorer : colonne « Placement » à largeur fixe (place, case réservée au badge MVP / LVP) et « Contexte » en
      symbole. Tendances : lignes « Part MVP » et « Part LVP » dans « Indicateurs par mois et par horizon » (part LVP :
      la baisse est un mieux). Synthèse : abandonné.
- [~] M7 Plan de code du MVP dans le temps (données du film, calcul, persistance, contrat, cinq pages) : maquette v5
      validée et version cible tranchées par le user le 01/12 (« ok validé, on fait ça après la 8.3.0 »). Le plan de code
      s'écrit à l'ouverture de ce chantier, sur le code d'alors ; entrée au backlog (section 4, après la 8.3.0).

## Jalon 3 : Relations par jour et moment (8.3.0, piste parallèle au jalon 1)

Branche `fix/retours-1201-relations` depuis `release/v8.3.0`, worktree dédié, Sonnet, effort moyen. Maquette
`.ai/annexes_retours_1129/maquette_relations_moments.html`.

- [x] R1 Serveur : comptes par joueur, jour et moment (matin 6-12 h, après-midi 12-18 h, soir 18-24 h, nuit 0-6 h
      rattachée au jour d'avant), fuseau canonique (règle 8), sous-endpoint des moments de Relations ; test du
      rattachement de la nuit.
- [x] R2 Web : troisième découpage de la grille, par défaut ; migration du store (`relationsPrefsStore`, version 3).
- [x] R3 Libellés fr et en ; tests du graphe.

Gate R : `go test` des paquets touchés + `./contracttest/... ./internal/archlint/...` ; `make generate-types` ; gate web.

Résultat R (01/12) : commits `ae38e04f5c` (serveur : `analysis/relations.DayMoment`, nuit rattachée au jour d'avant,
tableau `heatmap_day_moment` servi, contrat régénéré) et `5049a7d42b` (web : mode `daymoment` par défaut, store en
version 3, grille par le wrapper canonique, option `xLabelFormatter` ajoutée au wrapper). Gate rejoué par le pilote après
rebase : `go test` relations, service, api, contracttest verts ; `tsc` sans erreur ; palmares + stores + charts + gardes :
235 fichiers, 1 395 tests verts. Intégré dans `release/v8.3.0`. À l'écran : alignement des en-têtes de jours, libellés
courts, nuit réelle en fuseau Paris.

## Clôture

Jalons 1 et 3 et item M0 intégrés dans `release/v8.3.0` le 01/12 (`2fd679f39e`, `07538c9a24`, `ae38e04f5c`,
`5049a7d42b`, `bc9983f82f`, `e9994d07fb`, `b445bea67f`, `88fe1e1340`). Revue adversariale, une ronde, deux relecteurs
Sonnet à contexte frais (serveur et calculs ; web et tests) : aucun P0. Trois constats recevables, triés par le pilote
et corrigés avec test dans `4bd6902a9d` : bandeau d'équipe qui prenait l'issue d'un joueur parti (« dnf ») pour celle
de l'équipe (résultat faux à l'écran) ; page Médias qui interrogeait le serveur avec un choix d'auteurs précis avant de
connaître les auteurs du profil ; test Go du MVP pondéré qui passait par une égalité. 28 conditions vérifiées tenues.
Jalon 2 : maquette MVP v5 validée, code reporté après la 8.3.0 (M7, backlog). Le 02/12 : zones du fil vues par le user (C1 clos sans défaut) ; les deux clips sont régénérés (voir
ci-dessous). Restent au user : les vérifications à l'écran, `main`.

CI de `release/v8.3.0` (01/12) : première poussée (`fd593222bf`) rouge sur deux lints que les gates d'intégration ne
lançaient pas (ESLint `max-lines` sur `apps/web/src/test/handlers.ts`, `gocyclo` sur `electGameComponent`) ; corrigés
sans changement de comportement (`c7e328613c`), CI verte (run 46760751678). Leçon : le gate d'intégration d'une piste
web lance aussi ESLint sur les fichiers touchés et les fichiers de test partagés ; une piste Go lance golangci-lint sur
ses paquets.

## Découvertes

Régénération des deux clips (02/12, pilote, accord du user) : l'application de bureau installée porte encore l'ancienne
élection (binaire construit sans les commits du 01/12), une régénération depuis l'application aurait refait le même
choix. Arbres HLS reconstruits par `media.BuildHLS` du code de la release dans un dossier à part, vérifiés lisibles
(ffprobe), puis substitués au dossier du clip ; aucune écriture en base (le chemin du master ne change pas). Résultat :
composante « jeu » 1 sur les deux clips ; pistes `game` et `voices` changées, `full` et vidéo identiques. Anciens arbres
gardés dans le dossier temporaire de la session.
