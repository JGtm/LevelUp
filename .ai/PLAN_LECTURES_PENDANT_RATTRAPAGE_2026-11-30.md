# Plan — lectures servies pendant le rattrapage du démarrage (2026-11-30)

Branche : `fix/lectures-pendant-rattrapage`, tirée de `release/v8.3.0`.
Statut : étape 0 faite (diagnostic sur pièces et plan). Aucun code modifié.
Contrat d'exécution : skills `plan-execution` et `levelup-plan`.

## Objectif

Au premier démarrage d'une nouvelle version, l'application de bureau enchaîne en tâche de fond le
rattrapage du coup d'envoi, le recalcul complet des notes, la lecture des films et la construction des
rejeux. Pendant ce temps (environ 14 minutes le 2026-11-30), les pages doivent :

1. se charger, parce qu'une lecture en attente passe entre deux rafales d'écriture ;
2. dire clairement « données en cours de mise à jour » et réessayer seules quand une lecture échoue quand même ;
3. laisser un journal qui nomme ce qui a échoué ;
4. ne subir qu'un recalcul complet des notes, pas deux.

## Suppositions et limites du diagnostic

- Les journaux lus sont ceux de l'application de bureau du 2026-11-30, en lecture seule. Aucune base n'a été ouverte.
- Le binaire qui tournait a été compilé depuis un autre worktree que celui-ci. Les numéros de ligne cités ci-dessous
  sont ceux de CE worktree ; le code des fichiers cités a été relu ici.
- `http.log` ne garde que les requêtes lentes ou en erreur. Une requête rapide et réussie n'y laisse pas de trace :
  l'absence d'une ligne ne prouve pas l'absence d'une requête.
- Ce que l'utilisateur a vu à l'écran est déduit du code web et des réponses journalisées, pas d'une capture.

Marquage : « vérifié » = relu dans le fichier ou le journal ; « déduit » = raisonné, avec ce qui le vérifierait.

## Chronologie du 2026-11-30 (vérifiée dans les journaux)

| Heure | Fait |
|---|---|
| 19:41:29 | Démarrage. Cycle de synchronisation lancé par le réveil. Premier essai du rattrapage du coup d'envoi refusé (écriture refusée par DuckDB, une référence de lecture tenue hors du fournisseur), repris et terminé à 19:41:36 (2 043 matchs, 2 004 écrits). |
| 19:41:36 à 19:43:45 | Premier recalcul complet des notes (révision des formules changée) : 56 rafales d'écriture de 2,0 s, une toutes les 2,12 s. |
| 19:42:28 à 19:43:31 | Vue d'un match : une réponse 500, puis deux réponses 200 presque vides. État de génération du rejeu : deux réponses 503. |
| 19:42:51 | La file de persistance n'acquitte plus rien depuis 60 s (7 lots en attente). |
| 19:43:46 à 19:53:52 | Post-sync : lecture de 41 films, construction de 41 rejeux, report du coup d'envoi de 41 matchs. |
| 19:44:16 à 19:54:18 | Écritures de la base du joueur refusées (verrou d'écriture non obtenu en 30 s) : 14 nouveaux essais, 6 échecs, reprise par le journal de reprise à 19:51:28. |
| 19:53:53 à 19:55:40 | Second recalcul complet des notes (temps de jeu changé) : 50 rafales. |
| 19:56 | Plus aucune erreur. |

Les 60 expirations de lecture se répartissent ainsi : 30 à 19:42, 24 à 19:43, 2 à 19:45, 3 à 19:54, 1 à 19:55.
Elles tombent toutes pendant un recalcul des notes, sauf 2 pendant la lecture des films.

---

## Item 1 — équité entre lecteurs et écrivain de la base partagée

### Constat

1. **Hypothèse de départ confirmée, avec une précision : c'est le même écrivain qui reprend la main, pas un autre.**
   (déduit des pièces ci-dessous ; le test de l'étape E1 doit le montrer rouge avant correctif)
   - `sharedprovider/provider_writer.go:369-374` (vérifié) : à la libération, `releaseWriter` rouvre en lecture,
     ferme le canal `ready`, puis rend le verrou interne. Le verrou d'écriture (`dblease`) est rendu juste après
     (`provider_writer.go:89-98`).
   - `sync/skill/skill_v2_shared_access.go:103-121` (vérifié) : la boucle des rafales reprend une rafale tout de
     suite, sans pause, dans la même goroutine.
   - `sharedprovider/provider_writer.go:132-144` (vérifié) : `gateToDraining` ferme la porte aux lecteurs sans
     regarder s'il y en a en attente.
   - `sharedprovider/provider.go:299-318` (vérifié) : un lecteur réveillé par `ready` doit encore être ordonnancé
     puis reprendre le verrou interne. S'il arrive après `gateToDraining`, il se rendort pour une rafale entière.
     Rien ne lui garantit un tour.
   - Journaux (vérifié) : une rafale dure 2,0 à 2,1 s, la suivante commence 0,1 s plus tard. Les lectures de la vue
     d'un match ont toutes expiré après 3 s d'attente (19:42:42,87 puis 19:42:45,88). Une attente de 3 s a
     forcément traversé au moins une libération : le lecteur était en attente, la porte s'est ouverte, il n'est pas
     passé.
2. **Le seuil qui a expiré est le budget de 3 s des requêtes de page, pas `readyTimeout` (30 s).** (vérifié)
   `api/middleware/read_budget.go:14` pose `DefaultUserFacingReadBudget = 3 s` ; `provider.go:249-253` prend le
   plus court des deux.
3. **Le budget vaut par lecture, pas par requête.** (vérifié) La vue d'un match enchaîne plusieurs lectures
   (métadonnées, participation, une vingtaine de sources en parallèle, avancement de l'analyse). Le 2026-11-30 :
   6,7 s puis 15,9 s pour une seule page, soit 2 puis 5 attentes de 3 s bout à bout.
4. **Coût d'une bascule** (vérifié dans les journaux) : environ 0,1 s pour lecture vers écriture puis retour, entre
   deux rafales.
5. **Ce qui existe déjà** (vérifié) : chien de garde à 2 s et alarme à 30 s sur la tenue de l'écrivain
   (`provider.go:43-48`, `provider_writer.go:207-245`), compteur `lectures_retenues` par prise (`provider.go:295-298`),
   compteurs `readerDelayedTotal`, `getTimeoutTotal`, `readerStallNsTotal`. Ils mesurent la famine, aucun ne
   l'empêche. Le 2026-11-30 le chien de garde n'a écrit que deux épisodes, tous deux sur les rafales des notes : la
   lecture des films ne tient pas l'écrivain au-delà de 2 s.
6. **Base du joueur : ce n'est pas le même mécanisme.** (vérifié pour le recalcul, déduit pour le post-sync)
   - `sync/match_recomputer.go:159-163` (vérifié) : le recalcul tient le verrou d'écriture de la base du joueur
     d'un seul tenant, pendant tout le recalcul.
   - Le post-sync tient ce même verrou pendant toute sa durée (déduit : les refus de 19:44:16 à 19:54:18 couvrent
     exactement le post-sync ; à confirmer en lisant l'appelant de `RunPostSyncForV2Shared` sous `internal/sync/v2`).
   - `persist/combined_persister.go:176-185` (vérifié) : la persistance attend ce verrou 30 s au plus, puis échoue.
     `home: Challenges persist failed` attend 5 s (`dblease.PlayerLeaseTimeout`).
   - Ce n'est donc pas une famine entre rafales : c'est une tenue unique de 2 minutes (recalcul) puis de 10 minutes
     (post-sync). Le correctif de l'item 1 n'y change rien. Voir « Découvertes hors périmètre ».
7. **Entre écrivains, la base partagée a le même défaut.** (vérifié) `dblease/writer.go:164-210` attend le verrou
   par `TryLock` toutes les 5 ms. L'écrivain qui vient de libérer et reprend tout de suite gagne presque toujours :
   la file de persistance n'a rien acquitté pendant 60 s (19:42:51) et le balayage des noms a échoué à prendre le
   verrou (19:43:31). Hors périmètre de ce lot, noté plus bas.

### Correction choisie

**Dans le fournisseur partagé : avant de fermer la porte aux lecteurs, l'écrivain laisse passer ceux qui
attendaient, puis leur laisse une courte fenêtre de lecture.**

- Le fournisseur compte les lectures en attente (`Get` endormi parce que l'état n'est pas « lecture »).
- `gateToDraining` : s'il y a des lectures en attente, il attend qu'elles soient toutes admises ou parties
  (borne `defaultReaderTurnTimeout`, 500 ms ; à l'expiration, il continue, écrit un avertissement et incrémente un
  compteur). Pendant que l'état est « lecture », le nombre d'attentes ne peut que baisser : un nouveau lecteur est
  admis directement.
- Si au moins une lecture attendait, il laisse ensuite une fenêtre de lecture de `defaultReaderWindow` (150 ms)
  avant de fermer la porte. Motif mesuré : une page enchaîne jusqu'à 5 lectures l'une après l'autre (constat 3) ;
  sans fenêtre, chacune attendrait une rafale entière, soit environ 10 s pour la page.
- Sans lecture en attente : aucun délai, comportement inchangé.
- Le contexte de l'appelant annulé pendant l'attente rend son erreur ; `AcquireWriter` rend déjà le verrou
  d'écriture dans ce cas (`provider_writer.go:41-44`).

Pourquoi ce choix et pas un autre :

- Une pause dans la boucle des rafales (côté appelant) ne garantit rien pour les autres écrivains et repose sur la
  discipline de chaque appelant. La règle dans le fournisseur vaut pour tous.
- Rafales plus courtes (1 s) : divise l'attente par deux mais ne supprime pas la course. Non retenu.
- Budget de lecture par requête : changerait le contrat de toutes les pages. Non retenu.

Invariants anti-corruption tenus (à relire dans le diff) :

- Un seul écrivain : pendant l'attente, l'écrivain tient déjà le verrou `dblease` ; aucun autre ne peut entrer.
- Jamais lecture et écriture ouvertes ensemble : pendant l'attente le handle reste en lecture seule ; la fermeture
  du handle de lecture et l'ouverture en écriture restent dans `swapToRW`, après la vidange des lecteurs en vol.
- Aucune nouvelle ouverture de base, aucun appel `OpenReadWrite` ajouté, aucune écriture SQL touchée.
- Surcoût borné : au plus 650 ms par rafale, et seulement quand un lecteur attendait (7 % de 2,1 s pour la seule
  fenêtre).

### Fichiers touchés

| Fichier | Changement |
|---|---|
| `apps/go-api/internal/platform/duckdb/sharedprovider/reader_turn.go` (nouveau, environ 80 lignes) | Compteur d'attentes, canal « plus personne n'attend », attente du tour des lecteurs, fenêtre de lecture, constantes nommées. |
| `.../sharedprovider/provider.go` (374 lignes) | Champs du compteur ; `Get` entre et sort de l'attente par les fonctions de `reader_turn.go`. `Get` fait déjà 77 lignes : extraire l'attente du canal dans une fonction pour rester sous 80. |
| `.../sharedprovider/provider_writer.go` (440 lignes) | `gateToDraining` reçoit le contexte et appelle l'attente du tour. Aucun autre ajout dans ce fichier (seuil de 500 lignes). |
| `.../sharedprovider/metrics.go` | Compteur `reader_turn_timeout_total`. |
| `.../sharedprovider/export_test.go` | Réglages de test des deux durées. |
| `.../sharedprovider/doc.go` | Une phrase sur le tour des lecteurs. |
| `docs/adr/0016-shared-db-provider-b-swap.md` | Amendement daté (EN) : tour des lecteurs et fenêtre de lecture. |

Journalisation : le cas nominal reste en DEBUG (`no_nominal_info_log_test.go` l'impose) ; seule l'expiration de la
borne écrit un WARN.

### Tests à écrire

Fichier `sharedprovider/reader_turn_integration_test.go` (tag `integration`, paquet `sharedprovider_test`, base
DuckDB réelle comme les tests voisins) :

1. `TestLecteurEnAttente_PasseEntreDeuxRafales` — **à voir ROUGE avant le correctif.** Un écrivain enchaîne
   40 prises de 50 ms sans pause (libère puis reprend aussitôt). Un lecteur appelle `Get` pendant une prise, avec
   un budget de 20 prises. Attendu : le lecteur est admis à la première libération qui suit son entrée en attente
   (au plus 1 prise complète observée entre son appel et son retour). Lancer avec `runtime.GOMAXPROCS(1)` pour que
   la course tourne toujours contre le lecteur avant correctif. Preuve exigée dans le compte rendu de l'étape : la
   sortie rouge sur `-count=20` avant le correctif, verte après.
2. `TestLecteurEnAttente_ChaineDeLecturesDansLaFenetre` : trois `Get` successifs (chacun libéré avant le suivant)
   passent dans la même ouverture quand la fenêtre de lecture est réglée à 150 ms ; avec une fenêtre à 0, le
   deuxième attend la prise suivante.
3. `TestTourDesLecteurs_SansAttenteAucunDelai` : sans lecteur en attente, 100 prises enchaînées ne durent pas plus
   qu'avant (comparer à une mesure prise sur la même machine avec les deux durées à 0, tolérance 20 %).
4. `TestTourDesLecteurs_BorneExpiree` : la borne réglée à 1 ms et un lecteur retenu artificiellement ; l'écrivain
   continue, le compteur `reader_turn_timeout_total` monte de 1.
5. `TestTourDesLecteurs_ContexteAnnule` : contexte de l'écrivain annulé pendant l'attente ; erreur du contexte,
   verrou d'écriture rendu (une prise suivante réussit), état « lecture ».
6. `TestTourDesLecteurs_LecteurParti` : un lecteur en attente dont le budget expire sort du compte ; l'écrivain
   suivant ne l'attend pas.
7. `TestTourDesLecteurs_FermetureEtErreur` : `Close` et l'état d'erreur (réouverture échouée) vident le compte
   d'attente ; aucune goroutine ne reste bloquée.

Les tests existants du paquet restent verts sans retouche (rafales, coordination, vidange, chien de garde, niveaux
de journal).

### Gate de l'étape E1

```bash
cd apps/go-api
go build ./...
go vet ./internal/platform/duckdb/sharedprovider/
go test -tags=integration -count=1 ./internal/platform/duckdb/sharedprovider/ ./internal/platform/dblease/
go test -tags=integration -count=20 -run 'TestLecteurEnAttente|TestTourDesLecteurs' ./internal/platform/duckdb/sharedprovider/
go test -tags=integration -race -count=1 ./internal/platform/duckdb/sharedprovider/
go test -tags=integration -count=1 ./internal/sync/skill/ ./internal/sync/v2/
go test -count=1 ./internal/archlint/
```

Lire la sortie entière de chaque commande avant de cocher. Modèle conseillé : Sonnet, conception figée ci-dessus.
Revue adversariale de ce lot à part (fournisseur partagé = écriture de données), par un contexte frais.

---

## Item 2 — affichage quand une lecture échoue

### Constat : ce que l'utilisateur a vu

Vue d'un match (réponses vérifiées dans les journaux, affichage déduit du code) :

1. 19:42:28 à 19:42:35 : chargement, puis **réponse 500** après 6,7 s. La lecture des métadonnées a expiré et
   `handlers/match_view_replay_context.go:62-74` (vérifié) rend un 500 pour toute erreur qui n'est ni « non
   participant » ni « introuvable » : une base occupée n'y est pas reconnue, alors que `mapServiceError`
   (`handlers/helpers.go:107-109`) la rend en 503 `db_busy` partout ailleurs. Le client a relancé seul (deux
   nouvelles tentatives sur 500 et 503, `app/queryClient.ts:32-40`).
2. 19:42:36 à 19:42:51 : chargement de 15,9 s, puis **réponse 200 de 949 octets** : l'en-tête du match, aucune
   donnée, toutes les sources marquées « indisponible ». L'écran : l'en-tête, le bandeau rouge « Une partie de ce
   match n'a pas pu être lue. — Nouvel essai automatique » (`features/match-view/i18n/fr.ts:42-43`,
   `MatchNotices.tsx:30-38`), et des onglets vides.
3. 19:43:21 à 19:43:31 : nouvel essai automatique après 30 s (`lib/analysis-pending/matchRefreshPolicy.ts:14`),
   10 s de chargement, encore une réponse partielle (1 468 octets).

Donc : pas une page blanche sans message, mais 23 s de chargement puis une page vide sous un message qui dit
« une partie » alors que rien n'a été lu, qui ne dit pas que les données se mettent à jour, et qui ne réessaie que
toutes les 30 s.

État de génération du rejeu (vérifié) : deux réponses 503 `db_busy` après 11 s et 19 s, puis 200. Pendant ce
temps le bloc n'affiche rien (`features/_shared/replayGeneration/logic.ts:64-65` : état non lu = rien). Aucun état
faux n'a été montré.

Page escouade (vérifié dans les journaux, cause déduite) : **aucune lecture de cette page n'a échoué côté
serveur.** Le 499 de 19:45:35 est une requête abandonnée par le navigateur après 0,3 s (remplacée par la suivante),
et la suivante a répondu 200 en 1,3 s à 19:45:36. Les erreurs `context canceled` de 19:45:36 appartiennent à la
requête abandonnée. Si la page était vide, la cause la plus probable est ailleurs : les matchs récents de la
session n'étaient pas encore écrits dans la base du joueur, puisque la persistance a été refusée de 19:44 à 19:54
(constat 6 de l'item 1). Ce qui le vérifierait : demander à l'utilisateur si les 11 matchs étaient ceux de la
soirée, et compter dans `persist.log` les lots rejoués à 19:51:28.

Mécanisme déjà en place (vérifié) : le serveur classe une base occupée par un seul prédicat
(`platform/dbfault/dbfault.go:35-39`, `handlers/helpers.go:127-129`) et répond 503, code `db_busy`, en-tête
`Retry-After: 5` (`handlers/helpers.go:72-78`). Côté web, rien ne reconnaît ce code hors de l'installation et de
l'accueil : `TimeseriesPage.tsx:119-131` et `SquadLayout.tsx:323-327` affichent une erreur générique rouge.

### Correction choisie

**Un mécanisme transversal par code d'erreur, pas un signal « rattrapage en cours ».** Le code `db_busy` existe
déjà, il dit la vérité au moment de la lecture, et il couvre aussi une synchronisation ordinaire. Un signal dans
le bootstrap serait faux par construction (le bootstrap se lit une fois) ; un nouvel état sondé serait une seconde
source de vérité à tenir d'accord avec la première. Avec l'item 1, l'échec devient rare ; le message couvre le
reste.

Serveur :

- S1. `matchViewServiceError` passe toute erreur autre que « non participant » et « introuvable » à
  `mapServiceError` : une base occupée rend 503 `db_busy`, plus jamais 500.
- S2. Vue d'un match : quand les quatre sources à raison dédiée (`matchViewSources`) ont toutes échoué,
  `GetMatchView` rend une erreur qui enveloppe la première cause (`%w`) au lieu d'une vue vide. Le handler la
  classe : base occupée = 503 `db_busy`, autre panne = 500. Une panne partielle garde la réponse 200 et son
  bandeau, qui redevient exact (« une partie »). `sourceFailures` retient la première erreur.

Web :

- W1. `lib/api/dbBusy.ts` : `isDbBusyError(err)` (statut 503 et code `db_busy`) et `DB_BUSY_RETRY_MS = 5_000`.
- W2. `app/queryClient.ts` : `refetchInterval` par défaut = 5 s tant que la dernière erreur de la requête est
  `db_busy`, sinon rien. Les requêtes qui posent leur propre intervalle le composent avec cette règle :
  `matchRefreshPolicy.ts` (vue d'un match et contexte du rejeu) et `replayGeneration/queries.ts`.
- W3. `components/ui/data-updating.tsx` : un seul composant, bâti sur `Notice` (ton info), titre « Données en cours
  de mise à jour », mention « Nouvel essai automatique ». Texte écrit une fois, dans les manifestes
  `lib/i18n/manifests/` (fr et en), lu par le composant lui-même : pas de troisième copie dans les dictionnaires
  des features.
- W4. Les trois pages l'affichent quand l'erreur est `db_busy`, à la place de leur erreur générique :
  `MatchViewPage.tsx` (branche d'erreur), `TimeseriesPage.tsx`, `SquadLayout.tsx`. La décision vit dans une
  fonction de `lib/` ou un `*.logic.ts`, pas dans le `.tsx`.

### Fichiers touchés

| Fichier | Changement |
|---|---|
| `apps/go-api/internal/api/handlers/match_view_replay_context.go` | S1. |
| `apps/go-api/internal/service/match_view_source_failures.go` (228 lignes) | S2 : première erreur retenue, prédicat « les quatre sources ont échoué ». |
| `apps/go-api/internal/service/match_view_service.go` | S2 : `GetMatchView` rend l'erreur. |
| `apps/web/src/lib/api/dbBusy.ts` (nouveau) | W1. |
| `apps/web/src/app/queryClient.ts` | W2. |
| `apps/web/src/lib/analysis-pending/matchRefreshPolicy.ts`, `features/match-view/matchPartial.logic.ts`, `features/_shared/replayGeneration/queries.ts` | W2, composition. |
| `apps/web/src/components/ui/data-updating.tsx` (nouveau), manifestes `lib/i18n/manifests/*.toml` | W3. |
| `apps/web/src/features/match-view/MatchViewPage.tsx`, `features/timeseries/TimeseriesPage.tsx`, `features/squad/SquadLayout.tsx` | W4. |

Le contrat OpenAPI ne change pas si le 503 de la vue d'un match y figure déjà ; sinon `make generate-types` dans
la même étape (à vérifier en ouvrant `openapi.yaml` avant de coder).

### Tests à écrire

Serveur :

- `handlers` (httptest) : métadonnées en échec « base occupée » = 503, code `db_busy`, `Retry-After: 5` ;
  métadonnées en échec quelconque = 500 (inchangé) ; « introuvable » et « non participant » inchangés.
- `service` (ports simulés) : quatre sources en échec = erreur qui enveloppe la cause (`errors.Is`) ; trois
  sources en échec = réponse 200 partielle avec les trois raisons ; aucune = vue complète.
- `handlers` de bout en bout : quatre sources en échec « base occupée » = 503 ; rétablies = 200 complète.

Web (vitest) :

- `dbBusy.test.ts` : 503 + `db_busy` reconnu ; 503 autre code, 500, erreur réseau non reconnus.
- `queryClient` : intervalle de 5 s sur erreur `db_busy`, aucun sinon ; une requête rétablie cesse de sonder.
- `matchRefreshPolicy` : `db_busy` prime (5 s), puis source en panne (30 s), puis analyse (60 s).
- Pages : sur erreur `db_busy`, le composant « Données en cours de mise à jour » est rendu et l'erreur générique ne
  l'est pas (vue d'un match, timeseries, escouade) ; sur une autre erreur, rendu inchangé.
- Composant : rendu dans chaque langue de `config/locales.toml`.

### Gates

Étape E2 (serveur) :

```bash
cd apps/go-api
go build ./...
go test -count=1 ./internal/api/handlers/ ./internal/service/ ./internal/domain/...
go test -count=1 ./internal/archlint/
```

Étape E3 (web) :

```bash
cd apps/web
npx tsc --noEmit
npx vitest run src/lib/api src/app src/lib/analysis-pending src/components/ui src/features/match-view src/features/timeseries src/features/squad src/features/_shared/replayGeneration --maxWorkers=2
node tools/lint-cross-feature-imports.mjs
```

Modèle conseillé : Sonnet pour les deux.

---

## Item 3 — formulation du journal « bit film absent du match »

### Constat

- `api/wire/registry_replay_generation.go:94-96` (vérifié) : l'erreur de `LoadAnalysisProbes` est enveloppée par
  « bit film absent du match: ». Lu dans un journal, cela se lit « le film est absent ». Ce qui a échoué est la
  LECTURE de l'indicateur.
- L'erreur ne devient pas un état faux (vérifié) : `service/replay_generation_service.go:108-113` la rend telle
  quelle, le handler la classe « base occupée » (journal `page: base occupée` à 19:43:23) et répond 503. Le champ
  `FilmAbsent` n'est jamais posé sur ce chemin. L'écran n'a rien affiché pendant l'échec (voir item 2).
- Niveau du journal (vérifié) : `replay_generation_service.go:110` écrit une ERREUR pour une base occupée, alors
  que le handler écrit un avertissement pour la même cause.

### Correction choisie

- Libellé : `fmt.Errorf("lecture de l'indicateur de film absent du match: %w", err)`.
- Niveau : garder ERREUR pour une vraie panne ; pour une base occupée, le journal du handler suffit. Le service ne
  peut pas importer le classement des pannes de base : laisser le niveau tel quel et ne changer que le libellé.
  (Noter l'écart de niveau dans `.ai/BACKLOG.md`, ne pas le traiter ici.)

### Fichiers touchés, test, gate

- `apps/go-api/internal/api/wire/registry_replay_generation.go` : une ligne.
- Test : dans le test existant du paquet `wire` ou `service` qui couvre la sonde, vérifier qu'une erreur de
  lecture de l'indicateur garde sa cause (`errors.Is`) et que son texte commence par « lecture de ». Ajouter un cas
  au test du handler : lecture en échec « base occupée » = 503, jamais un état `film_unavailable`.
- Gate : celui de l'étape E2, plus `go test -count=1 ./internal/api/wire/`.
- Regroupé avec E2 (mêmes paquets). Modèle : Sonnet.

---

## Item 4 — un seul recalcul complet des notes au démarrage

### Constat

- Premier recalcul (vérifié) : le passage de démarrage (`service/scoringrevision/service.go:97-128`) rattrape la
  base partagée, puis `kpiRevisionStep.Apply` (`api/wire/registry_scoring_revision.go:64-73`) appelle
  `ApplyScoringRevision` (`sync/match_recomputer.go:228-250`) : la révision rangée diffère, recalcul complet.
- Second recalcul (vérifié) : le post-sync du même cycle construit 41 rejeux, dont la publication reporte le coup
  d'envoi au registre (9 lignes « coup d'envoi du rejeu reporté au registre », 41 matchs écrits, 19:53:34 à
  19:53:52). Le persisteur du coup d'envoi pose alors la marque « notes à rejouer » du joueur
  (`persist/kickoff_persister.go:118-124`). L'étape 1.585 du post-sync (`sync/engine_postsync.go:361-363`,
  `sync/engine_postsync_scoring.go:430-479`) lit la marque et rejoue tout.
- Le rattrapage du coup d'envoi au démarrage ne pose aucune marque (vérifié : `sync/kickoff/write.go:138`,
  ADR 0050 D-9) : il n'est pas la cause du second recalcul.
- Les deux recalculs font la même passe (vérifié) : notes de performance en force puis rejeu complet du LUSR
  (`match_recomputer.go:176-190` et `engine_postsync_scoring.go:451-474`).
- Le second est juste : le temps de jeu de 41 matchs a changé après le premier. C'est donc le premier qui est de
  trop, parce qu'il part avant la publication des rejeux du cycle en cours.
- Ordre des faits (vérifié) : le cycle de synchronisation démarre à 19:41:29,3 ; l'étape des notes du passage de
  démarrage commence à 19:41:36,5. Le cycle du joueur est déjà en vol quand elle commence.

### Correction choisie

**Le rejeu de l'étape 1.585 vaut rejeu de révision, et le passage de démarrage lui cède quand un cycle du joueur
est en vol.**

1. Étape 1.585 du post-sync : elle se déclenche si la marque est posée OU si la révision rangée du joueur diffère
   de `skill.ScoringRevision()` (titres qui portent le LUSR seulement, comme le passage de démarrage). Après un
   rejeu réussi et complet, elle range la révision dans le `sync_meta` de la base du joueur, puis lève la marque
   si elle en avait lu une. Un rejeu en échec ou partiel ne range rien et garde la marque, comme aujourd'hui.
2. Le pré-contrôle « post-sync complet sans nouveau match » (`engine_postsync.go:107-115`) compte aussi une
   révision différente : sans cela le chemin léger sauterait l'étape.
3. Passage de démarrage : le port `ScoringRevisionPlayers` gagne `SyncInFlight(titleSlug, player) bool`, câblé sur
   `SyncGate.IsInFlightT` (`sync/coordinator.go:429`). Si un cycle du joueur est en vol, le service ne joue pas
   l'étape des notes : issue « différée » (ni appliquée, ni erreur), journal INFO, compteur
   `scoring_revision_differee_total`. L'étape des campagnes se joue comme avant (les étapes sont indépendantes,
   `scoringrevision/service.go:181-186`).
4. Sans cycle en vol : comportement actuel, recalcul immédiat.

Justesse :

- Une note est toujours recalculée après un changement de temps de jeu : la marque et sa levée conditionnelle ne
  changent pas.
- Si le cycle en vol échoue avant l'étape 1.585, la révision reste différente : le post-sync suivant la rejoue
  (point 2), et à défaut le démarrage suivant (point 4).
- Limite acceptée (déduit) : un cycle qui démarre juste après le contrôle du point 3 laisse deux recalculs, comme
  aujourd'hui. Le 2026-11-30 l'écart était de 7 s dans le bon sens. Ce qui le vérifierait : le compteur
  `scoring_revision_differee_total` à 1 et un seul « rafale terminée » complet dans le journal du prochain
  démarrage avec changement de révision.

Options non retenues : poser la marque au démarrage et ne jamais recalculer hors post-sync (un joueur suivi sans
synchronisation garderait d'anciennes notes) ; rejeu partiel à partir du plus ancien match touché (les notes de
performance se classent contre l'historique et le LUSR est une chaîne : chantier à part, à mesurer d'abord).

### Fichiers touchés

| Fichier | Changement |
|---|---|
| `apps/go-api/internal/sync/lusr_full_recompute.go` | Reçoit l'étape 1.585 déplacée depuis `engine_postsync_scoring.go` (495 lignes, au seuil), plus le déclenchement sur révision et le rangement de la révision. Pas de fichier neuf : plafond de fichiers du paquet `sync` (garde-rail `TestSyncRootPackageFrozen`). |
| `apps/go-api/internal/sync/engine_postsync_scoring.go` | Perd le bloc 1.585 (lignes 390 à 495). |
| `apps/go-api/internal/sync/engine_postsync.go` (459 lignes) | Pré-contrôle : révision différente comptée. |
| `apps/go-api/internal/port/scoring_revision.go` | `SyncInFlight`. |
| `apps/go-api/internal/service/scoringrevision/service.go` | Issue « différée », compteur, journal. |
| `apps/go-api/internal/api/wire/registry_scoring_revision.go` | Câblage de `SyncInFlight`. |
| `apps/go-api/cmd/server/boot_crons.go`, `apps/go-api/internal/scheduler/auto_sync_inflight.go` | Le passage de démarrage reçoit le gate et la méthode `CycleEnVol` de `AutoSyncScheduler` (cycles de l'auto-sync vus même sans watcher). |
| `docs/adr/0047-scoring-revision-replay.md`, `docs/adr/0050-match-kickoff-single-resolution.md` | Amendements datés (EN). |

Aucune formule ne change : `PerformanceScoreRev` et `LUSRRev` ne bougent pas.

### Tests à écrire

- `sync` (tag `integration`, à côté de `scoring_replay_pending_test.go`) :
  - révision différente, pas de marque : un rejeu, révision rangée ;
  - révision différente ET marque : UN rejeu (compter les écritures de notes), révision rangée, marque levée ;
  - rejeu partiel : révision non rangée, marque gardée ;
  - révision égale, pas de marque : aucun rejeu ;
  - marque reposée pendant le rejeu : révision rangée, marque gardée (levée conditionnelle inchangée) ;
  - pré-contrôle : révision différente sans nouveau match = post-sync complet.
- `scoringrevision` (ports simulés) : joueur en vol = étape des notes différée, compteur à 1, étape des campagnes
  jouée ; joueur pas en vol = comportement actuel ; deux joueurs dont un en vol = chacun son issue.
- `wire` : `SyncInFlight` lit le titre et le gamertag passés.
- Les tests existants restent verts, dont `TestMatchRecomputer_ApplyScoringRevision_DeuxMonteesUnSeulRecalcul`.

### Gate de l'étape E4

```bash
cd apps/go-api
go build ./...
go test -tags=integration -count=1 ./internal/sync/ ./internal/sync/kickoff/ ./internal/persist/
go test -count=1 ./internal/service/scoringrevision/ ./internal/api/wire/ ./internal/port/...
go test -count=1 ./internal/archlint/
```

Modèle conseillé : Sonnet. Revue adversariale à part (sync et notes).

---

## Ordre, pistes parallèles, modèles

| Étape | Contenu | Dépend de | Fichiers | Modèle |
|---|---|---|---|---|
| E0 | Témoins avant : lancer les gates de E1, E2, E3 et E4 sur la branche intacte, garder les sorties dans le scratchpad. | rien | aucun | Haiku |
| E1 | Item 1, tour des lecteurs. Test 1 vu rouge d'abord. | E0 | `sharedprovider/` seul | Sonnet |
| E2 | Items 2 (serveur) et 3. | E0 | `api/handlers`, `service/match_view_*`, `api/wire/registry_replay_generation.go` | Sonnet |
| E3 | Item 2 (web). | E0 | `apps/web` | Sonnet |
| E4 | Item 4. | E0 | `sync/engine_postsync*`, `port/scoring_revision.go`, `service/scoringrevision`, `api/wire/registry_scoring_revision.go` | Sonnet |
| E5 | Intégration des quatre pistes sur la branche, gates des paquets touchés rejoués ensemble, `npx vitest run` complet une fois, amendements des ADR 0016, 0047 et 0050, entrée du journal, découvertes au backlog. | E1 à E4 | docs, `.ai/` | Sonnet |
| E6 | Revue adversariale du diff entier, une ronde. P0 et P1 corrigés, P2 au backlog. | E5 | selon constats | Fable |

E1, E2, E3 et E4 sont parallèles : leurs fichiers sont disjoints (E2 et E4 touchent deux fichiers différents de
`api/wire`). Un worktree par agent qui écrit. Les agents ne poussent pas.

Gate final de E5 (paquets touchés seulement ; `make gate-push` reste réservé à la veille de `main`) :

```bash
cd apps/go-api
go build ./... && go vet ./...
go test -tags=integration -count=1 ./internal/platform/duckdb/sharedprovider/ ./internal/platform/dblease/ ./internal/sync/ ./internal/sync/skill/ ./internal/sync/v2/ ./internal/sync/kickoff/ ./internal/persist/
go test -count=1 ./internal/api/... ./internal/service/... ./internal/port/... ./internal/archlint/
make -C ../.. go-api-lint
cd ../web && npx tsc --noEmit && npx vitest run --maxWorkers=4 && node tools/lint-cross-feature-imports.mjs
```

Vérification à l'écran, à faire par l'utilisateur en dernier, une seule fois : au prochain démarrage qui change
une révision, ouvrir la vue d'un match pendant le recalcul ; elle se charge, ou affiche « Données en cours de mise
à jour » puis se remplit seule.

## Statut des items

- [~] E0 témoins avant : faits par chaque piste, sorties dans le scratchpad du pilote
- [x] E1 item 1 : `7271e43135` (fusion `a2212e5050`)
- [x] E2 items 2 (serveur) et 3 : `696f7ebe4e` (fusion `24ba8b9d51`)
- [x] E3 item 2 (web) : `b3e748d86d` (fusion `200f246020`)
- [x] E4 item 4 : `616a59886d`, `1747c6ace0` et `c4d84a3e19` (fusion `48e973d838`)
- [x] E5 intégration, ADR, journal, backlog : documentation seulement (amendements des ADR 0016, 0047 et 0050, entrée du journal, découvertes) ; gates d'intégration : voir le journal
- [x] E6 revue adversariale (une ronde, trois relecteurs à contexte frais, un par lentille : tour des lecteurs (Fable),
      recalcul unique des notes, base occupée côté API et pages). 3 constats recevables : 1 P1 corrigé (`267228c4a8` :
      le message « base occupée » clignotait avec une page vide entre deux tentatives ; test rouge avant, vert après ;
      `db_busy` n'est plus rejoué aussitôt), 2 P2 au backlog ; 1 observation à mesurer au backlog. Aucun P0, pas de
      seconde ronde.

## Découvertes hors périmètre (à noter dans `.ai/BACKLOG.md` à l'étape E5, ne pas traiter ici)

1. **Verrou d'écriture de la base du joueur tenu d'un seul tenant** par le recalcul (2 minutes) puis par le
   post-sync (10 minutes) : la persistance des matchs du cycle échoue (6 lots le 2026-11-30, repris par le journal
   de reprise), les défis et le passe de combat de l'accueil ne s'écrivent pas. Les matchs récents restent
   invisibles pendant ce temps.
2. **Verrou d'écriture par `TryLock` toutes les 5 ms** (`dblease`) : l'écrivain qui reprend tout de suite passe
   devant ceux qui attendent. File de persistance bloquée 60 s, balayage des noms en échec.
3. **Budget de lecture par lecture et non par requête** : une page qui enchaîne 5 lectures peut attendre 5 fois
   3 s avant d'échouer.
4. **Premier essai du rattrapage du coup d'envoi refusé au démarrage** (19:41:29) : une référence de lecture tenue
   hors du fournisseur a fait refuser l'ouverture en écriture ; le fournisseur est resté une seconde en erreur.
5. **Recalcul complet des notes à chaque cycle qui publie un rejeu** : tant que le parc de rejeux se construit par
   tranches (budget de passe épuisé le 2026-11-30), chaque cycle suivant peut relancer 2 minutes de rafales.
6. **Niveau ERREUR pour une base occupée** dans `replay_generation_service.go:110`, alors que le handler écrit un
   avertissement pour la même cause.

Reportées au backlog le 2026-11-30 (section 4).

## Décisions (tranchées par le pilote le 2026-11-30, sur le feu vert de l'utilisateur au lot)

- **D-1** Fenêtre de lecture de 150 ms après le tour des lecteurs : GARDÉE. Sans elle, une page qui enchaîne
  5 lectures attend une rafale par lecture ; le coût (environ 7 % du rattrapage, seulement quand quelqu'un lit)
  est accepté.
- **D-2** Vue d'un match entièrement illisible = 503 `db_busy` (ou 500 pour une autre panne) au lieu d'une page vide
  avec bandeau : RETENU.
- **D-3** Verrou de la base du joueur (découverte 1) : HORS de ce lot. Lot suivant, sur sa propre branche, qui
  commence par vérifier la cause de la page escouade vide. Motif : il touche la persistance et le post-sync, un
  périmètre et une revue différents ; le mêler ici retarderait les items 1 à 4, établis sur pièces.
- **D-4** Contrat d'API : E2 est le SEUL à toucher `openapi.yaml` et `apps/web/src/lib/api/generated.ts` (si le 503 de
  la vue d'un match n'y figure pas). E3 ne touche jamais ces deux fichiers ; il se fonde sur le code `db_busy` déjà
  servi ailleurs.

## Lots suivants (décidés par l'utilisateur le 2026-11-30, à inscrire au backlog en E5)

1. **Verrou de la base du joueur** (D-3) : tenu d'un seul tenant par le recalcul puis le post-sync ; persistance et
   écritures de l'accueil en échec pendant ce temps. Commence par un diagnostic sur pièces.
2. **Rejeux 2D partagés entre développement et bureau, rangés par version** (accord de l'utilisateur, « Oui »,
   2026-11-30). Constat vérifié : le rejeu d'un même match fabriqué par le bureau et par le développement à la même
   version est identique octet pour octet (seule la fiche `.meta` diffère). Gain : la régénération complète du parc
   au bureau à chaque release. Contrainte : un dossier commun SANS clé de version ferait s'écraser deux versions
   différentes ; ranger par empreinte des versions de couches (fiche `.meta`), nettoyer les versions orphelines,
   relire la règle « une régénération du parc par version ». Dossier proposé : `D:\LevelUp\rejeux`.
3. **Dossier 3D partagé** : instruit par le chantier du rejeu 3D (autre session), décision présentée par elle.

## Exécution

- Contrat : skill `plan-execution` + complément `levelup-plan`. Statuts : `[x]` fait, `[~]` couvert ailleurs (avec
  référence), `[!]` non traité (justification écrite). Aucune case vide à la clôture. Une étape est close quand son
  gate est passé, sortie lue en entier, et son commit fait sur sa branche d'agent.
- Effort : E0 rapide, E1 moyen (concurrence), E2 moyen, E3 moyen, E4 moyen, E5 rapide, E6 moyen.
- Worktrees : un par agent qui écrit, sous `C:\Users\Guillaume\Downloads\Scripts\LevelUp-wt-lect-e<N>`, branche
  `fix/lectures-pendant-rattrapage-e<N>` tirée de `fix/lectures-pendant-rattrapage`. Caches : `GOCACHE=%LOCALAPPDATA%\go-build-lect-e<N>`.
  Les agents committent sur leur branche, ne poussent pas ; le pilote intègre (E5) et supprime la branche d'agent.
- Reprise de session : lire la section « Statut des items » ci-dessous et `git log --oneline` de chaque branche d'agent.
- Découvertes faites en cours d'exécution : ajoutées à la section « Découvertes hors périmètre », jamais traitées.
