# Étape 0 — items 0.7 (verrou de la base du joueur) et 0.8 (fonds de carte)

Instruction sur pièces du 2026-12-06, branche `feat/backlog-2026-12-06`, lecture seule.
Marquage : « vérifié » = relu dans le fichier ou rejoué par commande ; « déduit » = raisonné, avec la pièce qui le vérifierait.
Chemins relatifs à `apps/go-api/` sauf mention. « Brique des cartes » = `halo-infinite-map-images` v1.5.0, « brique des fichiers » = `halo-infinite-files-reader` v1.3.0, lues dans le cache des modules Go.

Ce qui n'a pas été fait : aucun test lancé, aucune cuisson, aucun journal d'exécution relu (la chronologie du 2026-11-30 est reprise du plan d'origine, qui la dit vérifiée dans les journaux).

---

## Item 0.7 — Verrou d'écriture de la base du joueur

### 0.7.0 Les trois faits relevés

| Fait | Verdict | Preuve |
|---|---|---|
| Le recalcul prend le verrou au début et le rend à la fin | vérifié | `internal/sync/match_recomputer.go:159-163` (`AcquireWriterCtx` puis `defer Release`), tout `recompute` est dessous (notes de performance l. 174, rejeu LUSR l. 182) |
| L'après-synchronisation tient le verrou jusqu'à la fermeture | vérifié | `cmd/server/sync_v2_wiring.go:325-341` ; l'appelant le garde pour tout le pipeline : `internal/sync/v2/post_sync_runner.go:101-105` (`defer releasePlayer()`) puis l. 127 (`RunPostSyncForV2Shared`) |
| `dblease` attend par essais toutes les 5 ms, sans file | vérifié | `internal/platform/dblease/lease.go:38` (`pollInterval`), `lease.go:60-68` et `76-97`, `writer.go:131-155` et `170-210` (`TryLock` + minuterie) ; l'ADR 0013 l'écrit lui-même : « Fairness not guaranteed », `docs/adr/0013-leased-writer-enforcement.md:161-162` |

Le verrou est un `sync.Mutex` par chemin de base, dans le processus (`internal/platform/verrous`, `dblease/lease.go:42-47`). Ce n'est ni un verrou de fichier ni une transaction DuckDB. (vérifié)

### 0.7.1 Carte : qui prend le verrou, combien de temps, qui attend

**Preneurs longs** (attente bornée par le contexte seulement, tenue d'un seul tenant) :

| Preneur | Site | Durée de tenue |
|---|---|---|
| Après-synchronisation du cycle (chemin du serveur) | `cmd/server/sync_v2_wiring.go:328` | tout le pipeline ; le 2026-11-30 : environ 10 minutes (41 films lus, 41 rejeux construits), d'après la chronologie du plan d'origine (`.ai/PLAN_LECTURES_PENDANT_RATTRAPAGE_2026-11-30.md:37-39`) |
| Recalcul des notes (exclusion d'un match, révision des formules au démarrage) | `internal/sync/match_recomputer.go:159` | tout le recalcul ; environ 2 minutes le 2026-11-30 (56 rafales de 2 s côté base partagée) |
| Rangement de la révision après recalcul | `match_recomputer.go:288` | une écriture |
| Historique du cycle (`WithHistoryWriter`, même ouvreur que l'après-synchronisation) | `sync_v2_wiring.go:183` | court |
| Synchronisation par l'ancien moteur (outils, tests) : tout le passage, puis tout l'après-synchronisation | `internal/sync/engine.go:423`, `:602`, `:632` | long |
| Rattrapages et recalculs (sept commandes de rattrapage, assistances, scores personnels, citations, amis, sessions, CSR, import) | `engine_backfills.go:30,75,123,164,211,320,384`, `assists_model.go:335`, `backfill_personal_scores.go:38`, `citations_backfill.go:103,243`, `citationsfilm/relance.go:94`, `friends_recompute.go:66`, `session_recalc.go:131`, `engine_postsync_csr.go:240`, `internal/importstore/site.go:26` | le temps du travail |

**Preneurs courts, qui attendent derrière** :

| Qui attend | Site | Attente maximale | Effet quand le verrou est tenu |
|---|---|---|---|
| Persistance des matchs du cycle (ouvrier de la file) | `internal/persist/combined_persister.go:176-185` | 30 s | échec du lot ; la partie « base partagée » est déjà écrite (ordre partagée puis joueur, `combined_persister.go:66-70`), la partie joueur attend le journal de reprise |
| Défis de l'accueil | `internal/platform/duckdb/persist_sink_challenges.go:106` | 5 s (`PlayerLeaseTimeout`, `lease.go:30`) | « home: Challenges persist failed » (`internal/service/home_service_battlepass.go:112`) |
| Passe de combat de l'accueil | `internal/platform/duckdb/persist_sink.go:137` | 5 s | « home: BattlePass persist failed » (`home_service_battlepass.go:28`) |
| `sync_meta` du joueur | `internal/platform/duckdb/sync_meta_repo.go:43` | 5 s | écriture refusée |
| Exclusion d'un match, vie privée, engagement, campagne, prestige, progression de carrière, historique Halo 5 | `match_exclusion_repo.go:34`, `privacy_state_repo.go:37`, `engagement_score_repo.go:241`, `engagement_response_bins_repo.go:85`, `campaign_rebaseline_repo.go:51`, `api/wire/prestige_lazy_service.go:123`, `career_progression_partial.go:79`, `games/halo_5/livesync/history_store.go:69` | 5 s (ou le contexte) | 503 ou écriture sautée |

Tout ce tableau : vérifié par `grep` de `KindPlayer`, `AcquirePlayerWriter`, `AcquireLease(` hors tests.

**Balayage des noms** : il n'attend pas le verrou de la base du joueur mais celui de la base partagée (constat 7 du plan d'origine, l. 89-92). Il relève donc du point 0.7.4 (équité), pas de la découpe. (vérifié dans le plan ; déduit pour le site exact, non relu)

**Pourquoi la persistance du cycle croise l'après-synchronisation** : le cycle lance l'après-synchronisation alors que des lots sont encore dans la file (« encore dans la file d'écriture : rangé en arrière-plan, après ce cycle », `internal/sync/v2/cycle.go:283-286`). L'ouvrier de la file demande alors un verrou que l'après-synchronisation vient de prendre pour dix minutes. (vérifié pour le code ; l'enchaînement exact du 2026-11-30 est déduit)

### 0.7.2 Pourquoi d'un seul tenant, et ce qui permet de le rendre

**Ce n'est ni une transaction ni un handle exclusif.** (vérifié)

- Aucune transaction ne couvre le pipeline : chaque étape fait ses propres écritures ; pour le LUSR, « aucune transaction ne couvre plusieurs matchs — chaque état v2 est un INSERT autonome, la ligne canonique a sa propre transaction côté base du joueur » (`internal/sync/skill/skill_v2_shared_access.go:91-97`, écriture par `skill_v2_canonical.go:116`).
- Le handle est partagé et compté : `OpenPlayerDB` passe par le cache du processus (`internal/sync/schema.go:472-476`), comme la persistance (`combined_persister.go:187-193`). Rendre le verrou n'oblige pas à fermer la base.
- La tenue unique vient de la construction : l'ouvreur lie « ouvrir la base » et « prendre le verrou » dans la même fermeture (`sync_v2_wiring.go:337-340`), et le recalcul pose un `defer` en tête de fonction. Motif écrit : ADR 0013, un seul écrivain par base (`sync_v2_wiring.go:319-324`).

**Ce que la tenue unique protège sans le dire** (déduit de la lecture, à tenir dans la découpe) :

1. Deux rejeux complets du même joueur ne s'entrelacent pas. Le recalcul d'exclusion et celui du démarrage sont absorbés entre eux par `exclusionRecomputes` (`match_recomputer.go:111,137,241`), mais le rejeu de l'étape 1.585 de l'après-synchronisation n'y passe pas (`internal/sync/lusr_full_recompute.go:185-213`) : seul le verrou du joueur l'empêche de croiser un recalcul d'exclusion. Un rejeu pose une sentinelle de remise à zéro puis rejoue tout (`lusr_full_recompute.go:66-68`, `:92-105`) ; deux rejeux croisés donneraient une chaîne fausse.
2. Les séquences « lire puis écrire » d'une étape ne sont pas coupées par un autre écrivain.
3. Le `sync_meta` du joueur s'écrit « sur le handle de l'après-synchronisation, qui tient déjà le verrou » (`lusr_full_recompute.go:181-184`, `match_recomputer.go:279-284`).

**Ce qui permet de le rendre** :

- Les deux étapes qui durent (source du kill 1.57, rejeux 1.58) **n'écrivent jamais la base du joueur** : leurs dépendances ne portent que la base partagée (`internal/sync/convergence.go:590-609` et `:654-677`), et `grep -rn "PlayerDB\|playerDB\|KindPlayer"` sur `internal/sync/killcollector` et `internal/sync/replayartifacts` ne rend rien hors tests. (vérifié) Le verrou du joueur est donc tenu une dizaine de minutes sans qu'une ligne s'y écrive.
- Le rejeu LUSR est déjà découpé en rafales côté base partagée (50 matchs ou 2 s, `skill_v2_shared_access.go:74`), avec un point de coupe propre entre deux rafales (`runWriterBursts`, `:99-118`).
- Les notes de performance s'accumulent en mémoire et s'écrivent en un lot à la fin (`internal/sync/performance.go:379`). (vérifié pour le commentaire, non pour chaque ligne)

**Ce qui l'interdit aujourd'hui** : avec l'attente par essais, rendre puis reprendre aussitôt ne laisse passer personne (celui qui reprend gagne presque toujours, constat 7 du plan d'origine). Une cession entre deux rafales ne vaut donc rien sans file ordonnée. Seule une vraie absence de tenue (pendant les étapes film) est efficace sans toucher à `dblease`.

**Pièce manquante** : le sort d'un match plus ancien que le filigrane, inséré pendant un rejeu rendu entre deux rafales (lecture de `internal/sync/skill/skill_v2_watermark.go` et test dédié). Le cas existe déjà entre deux rejeux ; la découpe l'élargit.

### 0.7.3 Découpe proposée

Invariants à tenir à chaque étape : un seul écrivain à la fois par base (ADR 0013, 0016) ; écritures par les persisteurs INSERT-only (ADR 0019) ; rien de rangé (révision, marque) avant un rejeu entier réussi, un échec partiel ne range rien (ADR 0047, `docs/adr/0047-scoring-revision-replay.md:30,45,114-126`) ; reprise après échec : toutes les étapes restent idempotentes.

**Lot 1 — ne plus tenir le verrou quand on n'écrit pas** (ne dépend pas de `dblease`)

1. Séparer « tour de travail long » et « verrou d'écriture ». Un tour par base de joueur, tenu d'un seul tenant par l'après-synchronisation, par `MatchRecomputer.recompute` et par le rejeu 1.585 (étendre `exclusionRecomputes`, ou un registre voisin). Il reprend la protection n° 1 ci-dessus. Les écrivains courts ne le prennent pas.
2. Séparer l'ouverture de la base et le verrou dans `postSyncPlayerOpener` : la base reste ouverte pour tout le pipeline, le verrou devient un objet que le pipeline prend et rend.
3. Dans `runPostSyncPipeline` (`internal/sync/engine_postsync.go:166-402`) : verrou tenu pour le bloc rapide (lignes d'enrichissement jusqu'aux agrégats, l. 242-347), **rendu** avant 1.57 (l. 355), repris pour 1.585 et les citations (l. 365-369), rendu pendant le balayage des médias (l. 375-379), repris pour les succès et la préparation (l. 382-399). Une reprise refusée (contexte annulé) saute les étapes restantes et le dit dans le résultat ; ni marque ni révision ne bougent.
4. Même traitement pour l'ancien moteur (`engine.go:602`, `:632`), qui passe par le même pipeline.

Gain attendu : les dix minutes de l'après-synchronisation du 2026-11-30 deviennent deux tenues courtes. (déduit ; la mesure sur copie le dira)

**Lot 2 — file ordonnée, puis cession entre rafales** (dépend du lot 1)

5. File ordonnée dans `dblease` (point 0.7.4).
6. Recalcul des notes : calcul des notes de performance sans verrou, verrou pour le seul lot d'écriture ; cession du verrou du joueur entre deux rafales LUSR, par une option du paquet `skill` appelée dans `runWriterBursts` quand l'écrivain partagé est rendu (le paquet `skill` ne peut pas importer `sync`). Reprise refusée entre deux rafales = erreur remontée, comme le contexte annulé aujourd'hui (`skill_v2_shared_access.go:102-106`) : recalcul partiel, rien de rangé.
7. Écriture de la révision : reste sous verrou, après le rejeu entier (inchangé).
8. Amendements : ADR 0013 (politique de tenue, équité), ADR 0047 (une phrase : le rejeu rend le verrou du joueur entre deux rafales, le tour de travail long garantit l'unicité).

**Faut-il couper l'item en deux lots : oui.** Le lot 1 est local à l'après-synchronisation et règle l'essentiel de la durée. Le lot 2 change le verrou de toutes les bases (joueur, partagée, sociale, référentiels) et demande sa propre revue et ses propres mesures. Le faire dans l'ordre inverse ne sert à rien : une file ordonnée ne fait pas passer un écrivain qui abandonne au bout de 5 s derrière une tenue de dix minutes.

Découverte hors périmètre : `engine.go:602-607` et `:632-637` journalisent l'échec de prise du verrou après la vidange de la file puis **continuent l'après-synchronisation sans verrou**. À noter au backlog, pas à corriger dans ce lot. (vérifié)

### 0.7.4 Équité entre écrivains dans `dblease`

**Proposition** : remplacer `TryLock` + minuterie par un jeton sur canal de capacité 1, par chemin. Prendre = envoyer dans le canal sous `select` avec le contexte (ou une minuterie pour les variantes à délai) ; rendre = recevoir. Le moteur Go sert les envois bloqués dans l'ordre d'arrivée et remet la place directement au plus ancien : celui qui rend puis reprend aussitôt se range derrière. Les quatre signatures publiques ne changent pas (`AcquireLease`, `AcquireLeaseCtx`, `AcquireWriter`, `AcquireWriterCtx`) ; le champ `mu` de `LeasedWriter` devient une fonction de libération. Le registre `platform/verrous` (partagé avec d'autres usages) n'est pas modifié : registre propre à `dblease`. Gain annexe : plus d'attente de 5 ms à vide.

**Risques** :

- Convoi : la place est remise à une goroutine qui n'est pas encore ordonnancée ; le débit sous forte contention peut baisser. Les trois bancs existants (`writer_bench_test.go`) servent de témoin avant et après.
- Un rejeu qui cède à chaque rafale passe derrière tous les écrivains en attente : il s'allonge. C'est le but, mais la durée totale se mesure (seuil proposé : pas plus de 15 % de plus sans autre écrivain).
- Le contrôle « contexte déjà annulé = verrou refusé même libre » doit rester avant l'envoi (`writer.go:171-182`, tests `TestAcquireWriterCtx_FreeLeaseCancelledCtx`, `TestAcquireLeaseCtx_FreeLeaseCancelledCtx`).
- Base partagée : l'écrivain attend déjà les lecteurs jusqu'à 650 ms en tenant le verrou (correction du 2026-11-30) ; la file n'y change rien, mais l'ordre strict peut faire attendre un rejeu derrière plusieurs écrivains courts qui paient chacun cette fenêtre.
- Ordre de prise entre bases : la persistance prend la base partagée puis celle du joueur, l'après-synchronisation tient le joueur et demande des rafales sur la partagée. Aujourd'hui les délais (30 s, 5 s) dénouent ; avec une file aussi. À couvrir par un test de non-blocage. (déduit ; la libération de la base partagée avant la prise du joueur dans `CombinedPersister.Persist` n'a pas été relue ligne à ligne)

Autre voie écartée : une priorité aux écrivains courts. Elle demande de classer chaque site d'appel et rouvre le risque de famine dans l'autre sens.

### 0.7.5 Preuve à exiger de l'exécutant

Tests d'intégration, rouges avant, verts après (`-tags=integration`) :

1. Lot 1 : une après-synchronisation dont l'étape film est bloquée sur un canal ; pendant le blocage, `dblease.AcquireWriter(chemin, KindPlayer, 200 ms)` doit réussir, et une persistance de lot pour ce joueur doit aboutir. Rouge aujourd'hui : c'est le comportement que `TestPostSyncPlayerOpener_TientLeLeaseJoueur` fige.
2. Lot 1 : pendant chaque étape qui écrit la base du joueur, la même prise échoue (le verrou n'est pas simplement retiré).
3. Lot 1 : un recalcul d'exclusion demandé pendant le rejeu 1.585 attend la fin de l'après-synchronisation (tour de travail long), y compris pendant l'étape film.
4. Lot 2 : un détenteur qui rend et reprend cent fois de suite ; un demandeur arrivé pendant la première tenue obtient le verrou à la première libération. Rouge ou instable aujourd'hui.
5. Lot 2 : rejeu de 300 candidats (jeu d'essai de `TestLUSRV2Shadow_RafalesBornees_300Candidats`) avec un écrivain court concurrent : l'écrivain passe avant la fin du rejeu, et les notes obtenues sont identiques à celles d'un rejeu non interrompu (notes LUSR et les huit composantes).
6. Lot 2 : match ancien inséré entre deux rafales : comportement décidé et testé (pièce manquante de 0.7.2).

Mesure sur copie (chemins des réglages neutralisés avant le démarrage du serveur sur la copie) : démarrage avec révision des formules changée et matchs à rapatrier. Attendu : 0 expiration du verrou de type « player » (compteurs de `dblease/metrics.go`), 0 « CombinedPersister: player lease », 0 « home: Challenges persist failed » et « BattlePass persist failed », durées par étape (`postsync_step_ms_*`, `internal/sync/postsync_clock.go:73`) à 10 % près, durée du recalcul comparée à l'avant.

### 0.7.6 Tests et garde-rails existants à ne pas casser

- `internal/platform/dblease/` : `lease_test.go` (11 tests), `writer_test.go` (16 tests, dont `StressNoDeadlock`, `NoLeakOnPanic`, `NoLeakOnCtxCancel`, `AcquireReleaseBalance`, `AssertNoLeasedWriters_DetectsLeak`), `writer_commit_checkpoint_test.go`, `writer_bench_test.go`.
- `cmd/server/sync_v2_wiring_lease_test.go` : `TestPostSyncPlayerOpener_TientLeLeaseJoueur`. **Il affirme la tenue jusqu'à la fermeture : à réécrire sciemment pour dire le nouveau contrat, pas à supprimer.**
- `internal/sync/` : `match_recomputer_shared_bursts_test.go` (2 tests), `match_recomputer_scoring_revision_integration_test.go` (11 tests, ADR 0047), `scoring_replay_pending_test.go`, `scoring_replay_revision_test.go`, `scoring_replay_revision_integration_test.go`, `scoring_revision_test.go`, `engine_postsync_order_test.go` (`TestRunPostSyncPipeline_StepOrder`), `engine_postsync_order_integration_test.go`, `engine_postsync_films_integration_test.go`, `postsync_e2e_test.go`, `postsync_e2e_firstwrite_test.go`, `citations_relance_integration_test.go` (`TestRelanceCitations_BaseTenueNEstPasAttendue`), `achievements_race_test.go`, `burst_integration_test.go`, `shared_write_guard_test.go`, `lease_test.go`, `engine_provider_*_test.go`.
- `internal/sync/skill/` : tests des rafales (`RafalesBornees_300Candidats`, `RafaleRendueApresMaxHold`, `ParityWithLegacyOrchestration_RafalesMultiples`, `EcrivainIndisponible_RemonteLErreur`, `ContexteAnnuleEntreDeuxRafales_RemonteLErreur`, `OneWriterBurstPerCycle`).
- `internal/persist/combined_persister*_test.go` (5 tests), `internal/platform/duckdb/career_progression_partial_lease_test.go`, `checkpoint_held_test.go`, `sharedprovider/*` (chien de garde, lecteurs en attente).
- Garde-rails : `internal/sync/no_art_patterns_test.go`, `archlint/no_bare_duckdb_rw_open_test.go`, `archlint/checkpoint_single_site_test.go`, `archlint/frontieres_sql_test.go`, `archlint/lusr_medal_exploit_option_test.go`, `TestSyncV2WiringHasSingleTitleSource`.
- Gate : celui du plan d'origine, `go test -tags=integration -count=1 ./internal/platform/duckdb/sharedprovider/ ./internal/platform/dblease/ ./internal/sync/ ./internal/sync/skill/ ./internal/sync/v2/ ./internal/persist/`, plus `./cmd/server/`.

---

## Item 0.8 — Fonds de carte

### 0.8.a Demande n° 1 du dépôt public de Cartographer

Commandes : `gh api repos/OpenSpartan/cartographer/issues/1`, `.../issues/1/comments`, `.../pulls/1`, `.../commits`, `.../releases`, lecture du README et de `src/host/src/navmesh.rs` ; `gh api repos/OpenSpartan/films-ui/commits?path=src/floor.ts` ; `gh api repos/OpenSpartan/libfilmshell/commits`. Lecture seule, rien d'envoyé.

- **État** (vérifié) : demande ouverte, créée le 2026-11-17, mise à jour le 2026-11-19, un seul commentaire. Il n'existe pas de demande de fusion n° 1 (404) : le n° 1 est une demande simple.
- **Contenu** (vérifié) : zones à retirer des minicartes des cartes de compétition (Aquarius : triangles à 19 m et zone basse inaccessible ; Live Fire : intérieur fermé hors Infection ; Streets : ruelles fermées hors Infection et structures du haut ; Recharge : plateforme isolée dans l'eau), couleurs réglables, relief plus lisible, export en image, cartes Forge sans plan.
- **Réponse de l'auteur** (vérifié) : un commentaire du 2026-11-17, de remerciement, « working on the improvements here ». Aucun détail technique dans le fil.
- **La réponse est dans la version 1.0.2 du 2026-11-19** (vérifié, README section « Floor plans ») : le plan d'une carte de studio montre où l'on peut aller **dans le mode joué** ; les données retirent les zones qu'une carte ferme dans ce mode (l'intérieur de Live Fire et les ruelles de Streets hors Infection sont cités), les sols que personne n'atteint (toits) et les sols perdus hors carte ; le plan change avec le mode, et une carte choisie au menu montre « le plan que la plupart des modes partagent ». Couleur du sol réglable et export en image sont livrés aussi. Le dépôt ne porte qu'un commit (« Cartographer 1.0.2 »).
- **Ce qui reste privé** (vérifié) : les plans par mode sortent de son générateur privé. Le code public donne la coupe d'une carte Forge : `NavMesh::rings_within` de `libfilmshell` (`src/floor.rs`), qui retire les faces sous un volume de mort hors volume de sécurité, puis les morceaux du maillage loin des points d'apparition et des objectifs (seuils écrits : 40 unités d'un ancrage, boîte des ancrages élargie de 60 en plan et 30 en hauteur). `navmesh.rs` de Cartographer reconnaît un volume par le type des propriétés multijoueur de l'objet : 15 mort, 14 sécurité, drapeau « soft ».
- **Commits récents utiles** (vérifié) : `films-ui`, `src/floor.ts` : 2026-11-15 (bandes de hauteur et coupe), 2026-11-18 (carte vue de dessus, rampes et contremarches), 2026-11-18 et 2026-11-19 (murs du sol sous le sol, en tirets puis sur liseré sombre), fusion n° 8 le 2026-11-19 ; rien depuis. `libfilmshell` : 2026-11-17 (`floor` : plan depuis le maillage ; pièces retournées, trous, plan de plusieurs maillages), fusion n° 18 le 2026-11-18 ; rien depuis.

**Conclusion** : la condition de reprise posée le 2026-11-24 (« réponse de l'auteur ») est remplie par la version 1.0.2 : le plan par mode est la voie qu'il a retenue, avec un plan commun en repli. Rien de plus n'est à attendre du fil.

### 0.8.b Les quatre types de `himap.TypesVolumesDeMort`

Table : brique des cartes, `himap/cuisson_forge.go:52-57`. Rattachement : `.ai/V8.3/annexes_plan_par_mode/recherche.md:402-406` et tableau l. 55, 85-89.

| Identifiant de type | Libellé de la table | Libellé réel | Type d'objet du jeu | Verdict |
|---|---|---|---|---|
| -588988541 | « volume de mort principal » | Light probe marker (sonde de lumière, une par carte) | 29 | **à retirer** |
| 176825834 | « plancher de mort » | Nav Cutter (coupe de maillage, 1 184 objets au catalogue) | 28 | **à retirer** |
| 937132837 | « volume de mort sous-sol » | Kill Volume (242 objets) | 15 | à garder, libellé à corriger |
| -1751270658 | « mur de limite » | Soft Kill Volume (940 objets) | 15 | à garder, libellé à corriger |

Rattachement : vérifié dans la recherche du 2026-11-18, non rejoué sur les fichiers de variante (ils ne sont pas dans le dépôt).

**Où la table sert** (vérifié) :

1. `poseObjetsForge`, `cuisson_forge.go:489-492` : l'objet est sauté et compté (`VolumesDeMort` du bilan). Sans effet sur l'image : ces types n'ont pas de modèle (commentaire l. 50-51) ; retirés de la table, ils tomberaient dans « sans modèle ». Seuls les deux compteurs du bilan changent.
2. `BoiteDesVolumesDeMort`, `cuisson_forge.go:715-749`, appelée par `boiteForge` (`:752-764`) : **cadrage**, seulement quand le réglage `rogneAuxVolumesDeMort` est armé. Cinq cartes l'arment (`data/titles/halo_infinite/reference/map_fond_reglages.json`, relevé par `jq`) : The Pit, Ronin, Warehouse (recuites le 2026-11-30), Goliath et Rat's Nest (parmi les 44). Les coupes de maillage ont une forme lisible (recherche l. 89) : elles élargissent donc la boîte aujourd'hui.

Côté LevelUp, la table est lue par `internal/gamefilescorpus/cle_forge_test.go:147` et listée dans `internal/archlint/film_exported_vars_test.go:67` ; `cmd/mapfond-build/cuisson.go:275` publie le compteur.

Piste plus solide que la table, à décider en K.1 : reconnaître un volume de mort par le type d'objet du jeu (15), que la brique des fichiers lit déjà sous le nom `Object.Flags` (`mapvar/mapvar.go:62`, recherche l. 55). C'est le critère de Cartographer. Elle change le périmètre (tout objet de type 15), donc à mesurer d'abord.

### 0.8.c Échelle des objets Forge

- **L'entrée du backlog est périmée sur un point** (vérifié) : la brique des fichiers v1.3.0 lit l'échelle. `mapvar.Object.Scale *Vec3`, par axe local (X avant, Y gauche, Z haut), `mapvar/mapvar.go:82-84`, lecture `:171` et `:217-228`, test `echelle_test.go`. Elle lit aussi le mode Forge (`ModeForge`, `ModeForgeTelescopique = 3`, `:50-52`).
- **La brique des cartes pose toujours à l'échelle 1** (vérifié) : `InstanceForge`, `himap/cuisson_forge.go:681-696`, `Scale: [3]float64{1, 1, 1}`, seul appel l. 519. L'instance applique l'échelle dans l'ordre avant, gauche, haut (`himap/instances.go:110-125`), le même que `Object.Scale`.

**À changer dans la brique des cartes (K.2)** :

1. `InstanceForge` : `Scale` pris de `o.Scale` quand il n'est pas nul, 1 sinon.
2. Objets télescopiques (`ModeForge == 3`) : leur échelle « ajuste une des tailles du type », ce n'est pas un facteur simple. À traiter à part ou à laisser à 1 avec un compteur, après mesure.
3. Commentaires faux à corriger dans le même commit : l'en-tête (`cuisson_forge.go:21-23`, « échelle : aucune ») et la doc d'`InstanceForge` (« mesurée absente du format »).
4. Formes des volumes : Cartographer note que la taille d'un volume est stockée sans son échelle. Vérifier si les volumes de mort portent une échelle différente de 1 avant de toucher `BoiteDesVolumesDeMort`. Pièce manquante : la mesure sur les variantes (sondes `mvarscale` et `mvarprim` de la recherche, hors dépôt).
5. Mesure du diagnostic « types étendus » (`etendueMondeDe`) : elle change avec l'échelle ; relire les types exclus des réglages.

**Mesurer sans rien installer** (options vérifiées dans `cmd/mapfond-build/options.go`) : brique modifiée dans l'espace de travail local (`GOWORK`), puis une carte à la fois, `mapfond-build --natives=false --maps <clé> --avis <les deux fichiers> --out-dir <dossier temporaire> --rapport-tsv <fichier> --avant-dir <dossier publié>`. Comparer : le calage du sidecar neuf au publié (cinq champs), l'occupation du cadre (`mapfond-cadrage --dir`), les compteurs du bilan, et une planche avant/après (`mapfond-planche`). Témoins proposés : Isolation (déjà mesurée le 2026-11-30), The Pit (bornage aux volumes), une carte riche en murs étirés. L'outil lit le jeu installé : à lancer sur le poste du user, une carte à la fois, jamais en lot.

### 0.8.d Les 44 cartes au calage dérivé

Source : `.ai/annexes_rejeu_3d/fonds_sautes_2026-11-30.txt` (44 blocs « CALAGE DIFFERENT », vérifié par comptage), croisée par `jq` avec les deux fichiers d'avis et les réglages (présents dans le dépôt). Avis du 13/11 : défaut « silhouette » ; avis du 14/11 : défaut « nouveau » (nouveau fond validé). Une seule carte change d'échelle (Thunderhead).

Décalage = origine neuve moins origine publiée, en mètres ; cadre en pixels, publié puis neuf.

**Groupe A — même image, marge plus serrée d'environ 2,5 m de chaque côté (18 cartes, toutes rognées au maillage, avis par défaut sauf mention).** Décalage (+2,5 ; -2,5) et cadre réduit d'environ 5 m.
Guardian, Vagabond, Refuge, Foundry, Ghost Town, Cold Storage, Corpo, Kaiketsu, Banished Narrows, Obituary, Critical Dewpoint, Arrival, Empyrean, Argyle, Kiken'na, Powerhouse, Takamanohara, Diminished (avis du 13/11 : « aucune », rendus croisés tout blancs).

**Groupe A' — même motif sur un axe, autre écart sur l'autre (9 cartes, rognées au maillage).**
Fortitude (+2,49 ; -3,88), Opulence (+0,89 ; -2,48), Absolution (+1,37 ; -2,51), Sylvanus (+2,76 ; -3,21), Exiled (+2,51 ; -1,55), Salvation (+1,38 ; -2,49), Insolence (+0,71 ; -2,54), Solitude (+2,12 ; -2,51), Detachment (+2,53 ; -2,93 ; avis du 13/11 : « aucune », rendus croisés tout blancs).

**Groupe B — écart faible (6 cartes).**
Live Fire (native, cadre 1192x1024 vers 1192x1027, sans maillage, boîte manuelle), Showdown Arena (+0,22 ; 0 ; commentaire seul : « rendus complètement ratés pour les croisés, plusieurs îlots »), Recharge (native, 0 ; -1,02 ; **avis « publié »** : la silhouette retire un carré jouable au nord-ouest qui porte un socle d'arme), Courtyard (0 ; -1,84), Vacancy (+1,80 ; -0,31), Curfew (-1,03 ; -1,74 ; rognée au maillage).

**Groupe C — cadre agrandi, de la matière en plus (8 cartes).**
Isolation (hauteur +7,6 m), Goliath (+4,9 m et +4,1 m ; bornage aux volumes de mort), Rat's Nest (+6,8 m et +8,4 m ; bornage aux volumes de mort ; avis « aucune », rendus tout blancs), Boulevard (+11,6 m et +6,6 m), Outlook (hauteur +10,5 m), Megapolis (+21,7 m et +18,7 m), Flood Gulch (largeur +22,2 m ; avis « aucune », rendus bizarres), carte sans nom aux réglages `944396dd…` (+44 m et +36 m).

**Groupe D — cadre réduit ou échelle changée (3 cartes).**
Security Zone (hauteur -8,9 m), Ardent Prayer (-18 m sur les deux axes ; avis « aucune » le 13/11, **« reprendre » le 14/11**), Thunderhead (échelle 0,0659 vers 0,0634 m par pixel, sans maillage).

Lecture des groupes A et A' : déduite des nombres (décalage constant, même échelle) ; elle désigne une marge de rognage différente à la cuisson publiée. Pièce qui le vérifierait : la valeur de marge de l'ancienne cuisson, ou une superposition des deux images sur une carte.

**Ordre conseillé** : A (une carte pilote, Guardian, puis les autres), A', B sauf Recharge, C, D. Recharge : ne pas recuire tant que le carré jouable n'est pas rendu au plan (avis « publié »). Les six cartes à avis « aucune » ou « reprendre » (Diminished, Detachment, Rat's Nest, Flood Gulch, Ardent Prayer, Showdown Arena) passent en dernier dans leur groupe, avec contrôle renforcé.

Conséquence de toute recuisson (déduit de l'ADR 0048, 0049 et 0051) : le Rendu, le Plan, le Relief et le sidecar d'une carte se refont ensemble, et l'image « Vue 3D » de la carte devient périmée (calage copié) donc absente jusqu'à sa régénération.

**K.1 et K.2 changeront-ils encore ce calage ?**

- K.1 : oui pour les cinq cartes au bornage par volumes de mort, dont deux des 44 (Goliath, Rat's Nest) et trois déjà recuites (The Pit, Ronin, Warehouse). Non pour les autres. (vérifié pour le périmètre, l'ampleur reste à mesurer)
- K.2 : l'image de toute carte Forge change (42 des 44, et les Forge déjà recuites). Le calage peut bouger là où le cadre final suit la matière dessinée ; il devrait tenir là où il suit la silhouette du maillage (27 cartes des groupes A et A'). (déduit ; se vérifie par la mesure de 0.8.c sur trois témoins)
- **Donc recuire après K.1 et K.2, une seule fois**, sur la brique v1.6.0. L'ordre du plan (G.4 puis G.5) est le bon. Les Forge déjà installées le 2026-11-30 devront être remesurées après K.2 : G.5 ne se limite pas aux 44.

### 0.8.e Plan par mode : découpage proposé

Ce qui existe (vérifié) : la brique des fichiers lit les étiquettes d'un objet (`Object.Labels`, `HasLabel`, `LabelHash`, `LabelName`, `LabelInfectionInclude`, `UnresolvedLabels`, `mapvar/mapvar.go:156-180,301,390`), le type d'objet du jeu (`Flags`), la forme (`Shape()`), l'échelle. Aucune règle d'apparition par mode n'est écrite, aucun code ne découpe le plan (ADR 0048 : un plan par carte, tiré du maillage, image `<clé>.plan.webp` et vecteur du sidecar). Les 20 fichiers de variante des cartes natives sont vides en local.

Règle d'apparition (recherche l. 68-69) : un objet existe dans un mode s'il ne porte pas `<mode>_exclude` et, dès qu'il porte une étiquette `*_include`, s'il porte `<mode>_include`.

| Item | Où | Contenu | Dépend de |
|---|---|---|---|
| K.5a | brique des fichiers | règle d'apparition par mode, liste des fermants (bloqueurs de joueur, portes, grilles, barrières), type d'objet nommé à la place de `Flags`, noms d'étiquettes complétés ; témoins sur fixtures | rien |
| K.5b | LevelUp, outil | rapatrier les fichiers de variante des cartes natives du catalogue (`mapnav-fetch -fichier map.mvar -nom-cuisson`), inventaire des fermants étiquetés par carte | rien |
| K.5c | brique des cartes | retrait par famille de mode : fermants actifs posés sur le maillage à hauteur de corps, connexité depuis les points d'apparition du mode, chaque région retirée avec sa raison ; rapport par carte | K.5a, K.2 (les bloqueurs « à échelle » ont besoin de l'échelle) |
| K.5d | LevelUp Go | sidecar : retraits par famille et raisons (`internal/mapfondsidecar`, seul lecteur et écrivain) ; cuisson par `-plan-seul`, sans recuire les images ; table « mode du match vers famille » dans le TOML du titre ; garde par les positions jouées (une région fermée qui porte des positions du mode dans deux matchs n'est pas fermée) | K.5b, K.5c |
| K.5e | web | choix du plan selon le mode du match dans le rejeu, la Tactique et « Occupation du terrain » ; textes dans chaque langue ; le Relief garde son lisère commun tant que le retrait n'y est pas porté | K.5d (contrat du sidecar figé tôt) |

Hors de ce découpage, à garder pour plus tard (recherche § 6.6) : volumes sans rendu des cartes natives (murs invisibles), volumes de mort natifs, sol jamais atteint (toits).

**Repli quand le mode n'a pas d'étiquette** : le plan commun, celui d'aujourd'hui. Trois cas : carte sans fermant étiqueté (un seul plan) ; mode du match absent de la table du TOML (plan commun, compté) ; carte sans maillage (pas de plan, donc pas de plan par mode, dégradation déjà nommée par l'ADR 0048). C'est aussi le choix de Cartographer (« le plan que la plupart des modes partagent »).

**Ce qui dépend de la réponse de l'auteur de Cartographer** : plus rien de bloquant. Sa version 1.0.2 confirme le principe ; sa méthode pour les cartes de studio reste privée, la nôtre repose sur les étiquettes des variantes (fermetures de Live Fire et Streets déjà retrouvées par la recherche). Restent de simples témoins : comparer nos fermetures aux siennes sur Live Fire, Streets, Aquarius et Recharge. Les seuils publics de `rings_within` peuvent servir de point de départ au tri des morceaux éloignés, avec crédit.

### 0.8.f Passages couverts et contremarches

**Ce que la cuisson du Relief calcule déjà** (vérifié, brique des cartes) :

- hauteur du dessus par pixel, quantifiée, et drapeaux (`relief.go`, `relief_image.go`) ;
- sols du maillage de navigation : sommets et faces de tous les niveaux, y compris ceux qui passent sous un autre (`relief_sols*.go`, champs `floors.vertices` et `floors.faces`) ;
- pile des sols par pixel, jusqu'à plusieurs sols superposés (`relief_sols_pile.go:1-10`) : elle ne sert aujourd'hui qu'à détecter les étages ;
- trois familles de traits (`relief_traits.go:1-24`) : ruptures de hauteur (seuil 0,35 unité), courbes de niveau sur les pentes, lisère de la zone.

**Ce qui manque** :

1. Passages couverts (`under`) : le bord des sols bas là où un sol plus haut ou un dessus les couvre. Les entrées existent (faces du maillage, pile des sols, hauteur du dessus) ; il faut extraire les arêtes de bord des morceaux de sol couverts et les chaîner. Le chaînage, la simplification et l'encodage existants se réutilisent (`relief_traits_graphe.go`, `relief_traits_simplifie.go`).
2. Contremarches (`treads`) : les marches d'un escalier font des sauts sous le seuil de rupture, et le maillage lisse un escalier en rampe. Calcul neuf : là où le maillage dit une pente et où la hauteur du dessus avance par paliers, tracer les pas compris entre un petit seuil et le seuil de rupture. Seuils à valider à l'écran sur deux cartes. Le générateur de l'auteur de Cartographer est privé : seul le dessin est repris, avec crédit (`films-ui`, MIT : tirets 6 pleins 4 vides, 2 px, sur liseré sombre de 4 px, force 0,85).

**Format de sortie** : `<clé>.relief.json.gz`, objet `lines` (`relief.go:149-160`). Ajouter deux familles facultatives, `lines.treads` et `lines.under`, au même encodage que les autres (dixièmes de pixel du cadre publié, premier point absolu puis écarts). Son format à lui est en dixièmes d'unité monde : ne pas le copier, garder notre repère.

**Compatibilité avec les reliefs publiés** :

- Garder `schemaVersion` à 1. Le lecteur web refuse toute autre version (`apps/web/src/lib/replay/relief/decodeData.ts:202-203`) : monter la version rendrait tous les reliefs publiés « absents » jusqu'à leur recuisson, et un web ancien refuserait les neufs. (vérifié)
- Le lecteur web lit `lines` clé par clé (`decodeData.ts:180-186`) : une famille inconnue est ignorée par un web ancien, une famille absente se lit comme vide par un web neuf. Un relief déjà publié s'affiche donc sans passages ni contremarches, sans erreur. (vérifié pour la lecture par clé ; le traitement « absent = vide » est à écrire en K.4)
- Recuisson par `mapfond-build --relief-seul`, qui projette dans le calage publié et ne touche pas aux images Rendu et Plan (ADR 0049). Elle ne dépend pas du recalage des 44 cartes, sauf pour ces cartes-là, dont le relief se refait avec le reste.
- Côté web, les traits passent par le même chemin que les ruptures (Web Worker, teinte par palette d'accessibilité, coupe par étage) : un passage couvert se dessine pour l'étage affiché, pas pour tous.
