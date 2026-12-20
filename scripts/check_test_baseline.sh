#!/usr/bin/env bash
# scripts/check_test_baseline.sh — Vérifie que la baseline de tests pré-migration
# reste verte sur la branche courante.
#
# Référence : .ai/V7/PLAN_DB_WRITE_CONCURRENCY.md §Stratégie de tests — non-régression blindée
#
# Garanties vérifiées (mode tests) — dans cet ordre :
#   1. PRÉSENCE : tout test de la baseline existe encore dans le run courant.
#      Le bilan d'absence est rendu PAR PACKAGE (cf. report_missing_par_paquet) :
#      « tous absents » sur un package = compilation impossible, un compte partiel
#      = tests renommés ou supprimés. Deux causes, deux remèdes.
#   2. VERDICT TEST : aucun test du run courant n'est en échec ("Action":"fail" + "Test").
#   3. VERDICT PACKAGE : aucun package en échec sans test en échec (compilation,
#      panic hors test, TestMain non-zéro).
#   4. COUVERTURE (mode coverage) : le total ne baisse pas de plus de 1 point, ET
#      aucun package pris isolément ne baisse de plus de 1 point.
#
# LE CONTRÔLE 4 ÉTAIT UNE DOC INVERSÉE JUSQU'AU 2026-09-05 : il annonçait « par
# package » et ne lisait que la ligne `^total:` de `go tool cover -func`, un seul
# chiffre global — qui absorbe, à l'échelle du module, l'effondrement de la
# couverture d'un package entier (registre d'audit 2026-09-05, constat G3, verdict
# V-GO-C2). La comparaison par package est désormais faite (cf.
# compare_coverage_par_paquet, qui documente aussi ce que la mesure ne vaut pas).
#
# CE QUE LA BASELINE DE PRÉSENCE COUVRE. `tests_pre_migration.jsonl` a été capturée
# le 2026-06-26 ; elle ignorait donc tout le chantier v7.5 du rejeu. Les entrées des
# packages `games/halo_infinite/film/replay` (+ `replay/mapvar`), `replaybuild`, `sync/replayartifacts`,
# `sync/killcollector` et `analysis/objectiveevents` ont été AJOUTÉES le 2026-09-05
# (1 209 tests, events pass/skip terminaux d'un run réel `-tags=integration`), sans
# rejouer la capture entière — la baseline est un CUMUL, pas un instantané. Supprimer
# ou renommer un test de ces packages fait désormais rougir le gate : c'est voulu, et
# le remède est d'ajouter les nouvelles entrées dans le même commit.
#
# RETRAIT DU 2026-11-10 (plan architecture, étape 1) : 38 tests quittent la baseline avec le code qu'ils
# couvraient, supprimé faute d'appelant : commandes `h5-roster-topup`, `reindex-media-thumbs`,
# `backfill-world-player-stats`, `backfill_bp_items` (28), sondeur Steam de `presence` (4),
# `openspartan.IsOpenSpartanDB` (2), `domain/chart` (2), `games.ProvidesNativeKDA` (1), `logging.InstallCLI` (1).
#
# RETRAIT DU 2026-11-18 (backlog des 17 et 18 novembre) : 4 paires quittent la baseline avec le code qu'elles
# couvraient, supprimé faute de lecteur : `TestAssetURLAdapter_MedalImageURL` et ses sous-tests `numeric` et `zero`
# (`games/halo_infinite`), `TestAssetURLAdapter_MedalImageURL_Empty` (`games/halo_5`). L'URL d'image d'une médaille
# n'était plus servie par aucune réponse (champs de médaille retirés de l'événement de temps fort du match).
#
# RETRAIT DU 2026-11-18 (coup d'envoi du match, ADR 0050) : 38 paires (Package, Test), 134 lignes JSONL, quittent la
# baseline avec le code qu'elles couvraient. `internal/analysis` (30) : le fichier `spawn_detection.go`, sans appelant
# hors tests (EstimateFilmMatchStartMS, ScanFirstMovements, FindPeakActivityWindow, PickSpawnReferences et leurs aides),
# supprimé avec `spawn_detection_test.go`, `spawn_detection_bits_test.go` et `coverage_boost_test.go`. `internal/sync`
# (2) : TestComputeMatchT0 et TestComputeMatchT0_NoParticipation, l'estimation calculée sur le payload, remplacée par la
# résolution unique sur les lignes (`sync/kickoff`). `internal/sync/replayartifacts` (6) : TestEcrireUnT0Film_* (3),
# TestReporterT0Film_* (3), le report du coup d'envoi par `t0film.go`, remplacé par `coupdenvoi.go`. Les commandes
# supprimées `cmd/backfill_t0`, `cmd/backfill_t0_film` et `cmd/backfill_time_played` n'avaient aucune paire. Aucune
# paire réinscrite : TestDeriverSansArtefactLisibleNeFaitRien garde son paquet et son nom. Vérifié par différence des
# paires de la baseline contre `go test -tags=integration -list '.*'` des 18 paquets touchés (0 paire manquante après).
# Suite du même retrait (les lecteurs passent par `timeline.ForMatch`, ADR 0050 D-7 et D-8) : 12 paires (Package, Test), 49
# lignes JSONL. `internal/analysis/timeline` (4) : TestBuildFromRegistry_* (3) et TestBuildForMatchMs_UsesT0Ms, les deux
# constructeurs remplacés par `ForMatch`. `internal/games/canonical` (6) : TestMatchSummary_GameplayDurationSeconds et ses
# 5 sous-tests, la méthode supprimée (la durée de jeu se lit sur la chronologie). `internal/sync` (2) :
# TestFindMatchesMissingData_PlayableDurationScope et le sous-test ForcePlayableDuration de
# TestSyncScope_Resolve_ForceAllGranular, la portée `--playable-duration` du rattrapage supprimée avec la colonne lue.
# Aucune paire réinscrite. Vérifié par différence des paires (Package, Test) de la baseline contre les événements d'un
# `go test -tags=integration -json` des 47 paquets touchés ou voisins (12 manquantes, toutes ci-dessus).
#
# RETRAIT DU 2026-11-22 (plan des antagonistes, F.3) : 4 paires (Package, Test), 16 lignes JSONL, `internal/service` :
# TestBuildNemesisMap_Basic, TestBuildNemesisMap_Empty, TestBuildNemesisMap_FallbackGT et TestSortNemesisByKilledMe,
# supprimés avec `buildNemesisMap` et `sortNemesisByKilledMe` quand le champ `team_tab.nemesis` a perdu son dernier lecteur
# (les cartes de la page du match le calculent depuis le fil). Aucune paire réinscrite. Vérifié par le bilan d'absence du
# gate : ces 4 paires étaient les seules absentes du run courant.
#
# RETRAIT DU 2026-11-24 (montée du décodeur v1.6.1) : 1 paire (Package, Test), 1 ligne dans `tests_halo-infinite-film-decoder.jsonl`,
# `github.com/JGtm/halo-infinite-film-decoder/replay` : TestPowerupPadsFamilleInconnueNeDonneRien/famille_connue_mais_pas_un_power-up.
# Le cas existait au tag v1.5.0 (un panneau de mur, équipement porté qui n'est pas un power-up, ne devait donner aucun socle). Le
# commit 2fe2f49 (v1.6.0, « décodage deux à trois fois plus rapide, contenu neuf ») a élargi la règle : un équipement porté
# récurrent au même point donne désormais un socle publié sous sa famille. Le cas a donc changé de sens et ses deux remplaçants
# sont dans le même fichier de la brique : le sous-test « forme deployee » (le mur posé, au repos, ne donne aucun socle) dans
# TestPowerupPadsFamilleInconnueNeDonneRien, et TestPowerupPadsRetientLEquipementPorte (le mur récurrent donne un socle `wall`).
# Aucune couverture perdue sans remplacement. Vérifié par lecture du source aux tags v1.5.0 et v1.6.1 et par `git log` du fichier.
# Aucune paire réinscrite.
#
# RENOMMAGE DU 2026-11-24 (anonymisation, commit 48f85c9bdb) : 7 paires de `levelup/go-api/internal/analysis/skill_v2` (28 lignes de
# `tests_pre_migration.jsonl`) changent de nom : leurs sous-tests ne portent plus de pseudo de joueur mais un identifiant neutre
# `joueur_NNN` (sous-tests de TestInferTier_ReferencePlayers et de TestMapMuToLegacyRating_ReferencePlayers). Les anciens noms
# quittent le fichier. Les lignes sont réécrites en place (même nombre de lignes). Vérifié par
# `go test -run ReferencePlayers -json` (les 12 sous-tests passent sous leurs nouveaux noms).
# Les trois autres tests dont le nom portait un pseudo de joueur sont renommés le même jour (piste d'hygiène du backlog du
# 2026-11-24, item E.4) : platform/duckdb TestQ7XPHistory_RegressionScenario, service TestBuildProjections_ScenarioPostFix,
# sync TestComputeAndPersistHadBotTeammate_RealCase_FALSE. Leurs 13 lignes de `tests_pre_migration.jsonl` sont réécrites en
# place (même nombre de lignes) ; les corps des tests ne changent pas.
#
# RETRAIT DU 2026-11-23 (montée du décodeur v1.5.0) : 4 paires (Package, Test), 4 lignes JSONL, quittent la baseline
# avec le code qu'elles couvraient. `internal/sync/killcollector` (3 paires, 3 lignes dans `tests_pre_migration.jsonl`) :
# TestPorteDePrecisionSansFixture, TestPrecisionNonConfigureeNeCassePas et TestPrecisionSurFilmReel, l'ancien calcul de
# précision par film retiré de LevelUp faute de lecteur (fichiers `hits.go`, `weapon_accuracy_film.go` et
# `weapon_hit_distance_persister.go` supprimés). Brique du décodeur de film, paquet
# `github.com/JGtm/halo-infinite-film-decoder/replay` (1 paire, 1 ligne dans `tests_halo-infinite-film-decoder.jsonl`) :
# TestT0FilmTracksOfConserveIdentiteEtPoints, parce que le décodeur v1.5.0 lit le coup d'envoi à l'horloge du jeu : le
# détecteur par premier mouvement et ses pistes ne sont plus la source, le test a disparu avec le code. Aucune paire
# réinscrite. Vérifié par recherche des quatre noms dans le code (aucune occurrence dans `apps/go-api` ni dans le
# décodeur au tag v1.5.0) et par le nombre de lignes retirées. Compte PARTIEL d'absences volontaires -> remède prescrit
# ici même.
#
# RELOCALISATION DU 2026-11-14 (plan architecture, étapes 4.2, 5.7 et 5.8 réinscrites) : 49 paires (Package, Test), 282
# lignes JSONL, réinscrites sous leur nouveau paquet ; les retraits des trois étapes les avaient sorties de la baseline
# alors qu'elles tournent toujours, sous le même nom. 4.2 : 13 paires de `internal/api/handlers` vers `internal/service`
# (TestBuildSyncScope_*, TestNewPooledEngine_*, TestTryManualSyncCooldown{,_Disabled}). 5.7 : 29 paires de
# `internal/analysis` vers `internal/platform/duckdb/sqlfrag` (TestBuildNeighborsWhereClause_* et leurs sous-tests,
# TestBotSQLCase_*, TestSQLFragments_StableStrings et ses sous-tests). 5.8 : 7 paires de `internal/config` vers
# `internal/playerresolve` (TestBuildPoolConfig_*, TestResolveDemoPlayer_*, TestSharedReaderForTitle_*). Lignes reprises à
# l'identique de la baseline d'origine, seul le champ Package change ; vérifié par un run `-tags=integration` de
# chaque paquet de destination (aucun échec, les 49 paires y figurent) et par différence des paires avant/après
# (49 ajoutées, 0 perdue). Les sous-tests renommés par l'anonymisation des identités ne sont pas réinscrits.
#
# RENOMMAGE DU 2026-11-03 (lot Desktop L22b, revue U1) : `sync/replayartifacts` :
# `TestBuildAll_VerrouTenuAilleurs_CompteEnEchec` devient `TestBuildAll_VerrouTenuAilleurs_ReporteSansEchec`,
# parce que le contrat a changé : un verrou de décodage tenu ailleurs REPORTE le match au cycle suivant
# au lieu de le compter en échec (un seul décodage de film à la fois sur la machine). Une seule paire
# d'entrées a bougé.
#
# RENOMMAGE DU 2026-11-08 (backlog E1.3) : `service` :
# `TestCitationsService_GetCitationsPage_MappingsError_Graceful` devient `..._MappingsError_Remonte`, parce que le
# contrat a changé : un échec de lecture des règles de citations remonte au lieu de rendre une page vide. Une seule
# entrée a bougé.
#
# RETRAIT DU 2026-09-13 (lot B.2 des finitions v7.5) : 23 tests ont été RETIRÉS de la
# baseline — 17 de `internal/platform/auth` (TestMigrateLegacyTokens_*,
# TestEnvRefreshTokenForGamertag_*) et 6 de `cmd/server`
# (TestMigrateLegacyAuthTokensAtBoot_*). Leur code de production a été supprimé avec la
# clôture de la Phase 5 de l'ADR 0023 (migration one-shot des jetons legacy, critère tenu
# en prod) : les tests d'une fonction qui n'existe plus ne peuvent pas rester exigés. Seules
# ces 23 entrées ont bougé (120 lignes JSONL), vérifié par différence des paires
# (Package, Test) avant/après. C'est le remède que ce script prescrit lui-même pour un
# compte PARTIEL d'absences volontaires — jamais une re-capture complète, qui absorberait
# en silence toute autre dérive.
#
# RETRAIT DU 2026-09-13 (lot G.1 des finitions v7.5) : 3 lignes package-level du
# package `cmd/force_rebuild_art` (start / output « no test files » / skip) ont été
# retirées avec la suppression du CLI. Elles ne portaient AUCUN champ `Test` : le
# contrôle de présence ne les voyait pas, leur retrait ne relâche donc rien — il
# garde seulement la baseline en phase avec l'arbre.
#
# RETRAIT DU 2026-11-15 (relecture finale des compléments 8.2.0, commit 91a6aa8dad) : 4 tests de `internal/service`
# retirés, TestExtractTeamOutcomes_MapsAllCodes, TestBuildMatchImpactRoles8_AttributesFirstBlood,
# TestBuildMatchImpactRoles8_EmptyInputs et TestBuildMatchImpactRoles8FromCanonical_NoConversion. Le champ `impact_roles`
# de la vue Match n'avait plus de lecteur : il a été supprimé comme code mort avec ses constructeurs et ses tests
# (`narrative.IdentifyImpactRoles` reste couvert, il sert la matrice d'impact de l'Escouade). 32 lignes JSONL, exactement
# 4 paires (Package, Test), vérifié par différence avant/après. Compte PARTIEL d absences volontaires → remède prescrit ici même.
#
# RETRAIT DU 2026-11-15 (axe Objectif des radars sur le noyau de la note, commit 9765aed2e2) : 11 tests de
# `internal/service` retirés, TestBuildMatchRadar_{AggregatesByAxis,EmptyInputs,MultiplePlayersStableOrder,
# PlayerWithoutMappedAwardSkipped,UnknownAwardsIgnored} et TestBuildRadarSeries_{DefaultModeFamily,EmptyInput,
# NormalizesAxes,ObjectiveDeferredToZero,OneSeriesPerPlayer,SkipsRowsWithoutOptional}. Leur code (BuildMatchRadar,
# radar Squad V2) a été supprimé comme code mort ; le radar de la vue Match est couvert par
# TestBuildMatchRadarFromScoreboard_*, présents dans le run courant. 88 lignes JSONL, exactement 11 paires
# (Package, Test), vérifié par différence avant/après. Compte PARTIEL d absences volontaires → remède prescrit ici même.
#
# RETRAIT DU 2026-11-17 (suites de l'audit 8.2.0 à 8.3.0, S.2, commit d7286b0175) : 1 test de
# `internal/platform/duckdb` retiré, TestStatsRepo_LoadLUSRHistory_WithData. `StatsRepository.LoadLUSRHistory` et la
# requête `Q24LUSRHistory` n'avaient aucun appelant de production : ils ont été supprimés comme code mort avec leur
# test. 5 lignes JSONL, exactement 1 paire (Package, Test), vérifié par différence avant/après. Contrôle de présence
# fait sur toute la baseline : c'est le seul test de `apps/go-api` dont la fonction n'existe plus dans le code. Compte
# PARTIEL d'absences volontaires → remède prescrit ici même.
#
# RETRAIT DU 2026-09-16 (lot annuaire des joueurs, ADR 0035, commit 53d19824c) : 3 tests de
# `internal/api/handlers` retirés — TestFileExists_Exists, TestFileExists_NotExists et
# TestSetupHandler_CreatePlayer_ProfileServiceError. Le lot a fait d Onboard le SEUL chemin de
# création de profil : le mockProfileService et le test d erreur du ProfileService côté
# handler n ont plus d objet (remplacés par TestSetupHandler_CreatePlayer_ViaAnnuaire /
# _SansAnnuaire, présents dans le run courant), et les deux TestFileExists suivaient le
# helper supprimé. 13 lignes JSONL, exactement 3 paires (Package, Test), vérifié par
# différence avant/après. Compte PARTIEL d absences volontaires → remède prescrit ici même.
#
# RETRAIT DU 2026-09-16 (lots amis/invitations et sync par le pool) : 2 tests RENOMMÉS parce que
# leur assertion s est inversée — `internal/service::TestXboxSSOLinkStrategy_LegacyInviteNoGroup_Locked_Rejected`
# (une invitation sans groupe LÈVE désormais le verrou d instance : remplacé par
# `..._InviteWithoutGroup_Locked_CreatesUserAndGrant`) et
# `internal/scheduler::TestRunOnce_PlayerNotInPool_Skipped` (un joueur hors pool est désormais
# synchronisé par le pool : remplacé par `TestPreconditions_JoueurHorsPoolAccepte`). Les deux
# remplaçants sont dans le run courant. Exactement 2 paires (Package, Test), vérifié par
# différence avant/après.
#
# RETRAIT DU 2026-09-16 (lot robustesse du sync, etape 3, D4) : 2 tests RENOMMES de
# `internal/sync` — TestPooledHaloClientGetCareerRank_PinnedToken et
# TestPooledHaloClientGetCareerRank_NoPinnedToken. La mesure du 2026-09-16 (trois preteurs sur
# un xuid TIERS rendent le meme rang et la meme XP que le proprietaire) a fait passer
# GetCareerRank en PolicyAnyPublic : il n y a plus de token « epingle », donc plus de branche a
# tester. Remplaces par TestPooledHaloClientGetCareerRank_AcquiertEnPublic, present dans le run
# courant. 8 lignes JSONL, exactement 2 paires (Package, Test), verifie par difference
# avant/apres. Compte PARTIEL d absences volontaires -> remede prescrit ici meme.
#
# RETRAIT DU 2026-09-23 (campagne perf, lot L5b commit 7cd64d664, constate par la CI de
# cloture) : 8 tests de `internal/platform/duckdb` retires — TestCachedPlayerMatchesRepo_
# {Coalescence, DistinctFiltersDifferentKeys, ErrorNotCached, FIFOEviction, HitMiss,
# Invalidate, TTLExpiration} et TestTTLCache_LenAndInvalidateAll. Le lot a reecrit
# `player_matches_cache.go` (cache FIFO/TTL jamais instancie) sur le cache generique
# `player_read_cache.go` (singleflight, generation d invalidation, copies) : les tests du
# cache FIFO/TTL n ont plus d objet, remplaces par TestCachedPlayerMatchesRepo_
# {HitPerFilters, ReturnsCopies, ConcurrentReEnrichment, ConcurrentMissesCoalesce,
# LobbySizesDelegates, InvalidatePlayer, PanneMetadataNonMiseEnCache,
# KeyCoversAllFilterFields}, presents dans le run courant. 80 lignes JSONL, exactement
# 8 paires (Package, Test), verifie par difference avant/apres. Compte PARTIEL d absences
# volontaires -> remede prescrit ici meme.
#
# Le contrôle 2 a été ajouté le 2026-07-26 : le `|| true` sur le `go test -json`
# (nécessaire pour pouvoir analyser le JSONL même quand la suite échoue) rendait
# le gate MENTEUR — un test FAIL était compté comme « présent » par le contrôle 1
# (le filtre accepte pass|fail|skip) et le script sortait 0. Les deux contrôles
# sont volontairement distincts : ils diagnostiquent des causes différentes
# (test renommé/supprimé, ou package qui ne compile pas VS régression réelle).
#
# Le contrôle 3 a été ajouté le 2026-07-26 avec le mode consommateur : quand ce
# script est le SEUL juge d'un run (CI, cf. ci-dessous), un package NOUVEAU qui ne
# compile pas passait entre les mailles — il n'a aucun test en baseline (contrôle 1
# aveugle) et un échec de compilation n'émet pas d'event fail test-level
# (contrôle 2 aveugle). Le seul signal restant est l'event fail PACKAGE-level.
#
# RETRAIT DU 2026-09-30 (jalon J12.7 du PLAN_SUITE_AUDIT_DECODEUR_FILM, DU-5 a) : 159 tests
# retirés (12 de `film/internal/facts/objectives`, 5 de `film/internal/grammar`, 134 de
# `film/replay`, 8 de `film/replay/mapvar`). Leurs fichiers (`*_research_test.go` et les
# compagnons qui ne compilent qu'avec eux) sont passés sous `//go:build research` : ils ne
# tournent plus dans le build par défaut, donc plus dans le run CI. 159 lignes JSONL, 159 paires
# (Package, Test), vérifié par différence avant/après — compte PARTIEL d'absences volontaires,
# remède prescrit ici même. La CI les COMPILE toujours (`go vet -tags=research ./...`).
#
# CORRECTION DU MÊME JOUR (J12.7 bis) : le tag « par fermeture » avait sorti des GARDES du build
# par défaut (`*_gate_test.go`, `ground_weapon_pads_cluster_test.go`, `visee_zoom_cablage_test.go`,
# `inventory_delta_corpus_test.go`, `powerup_socle_oracle/temoin_test.go`...). Détaguées, leurs
# symboles de recherche déplacés dans des helpers non tagués (`instruments_partages*_test.go`) :
# 24 tests REMIS à leur place d'origine (3 de `film/internal/grammar`, 21 de `film/replay`).
# Restent retirés 135 tests (12 de `film/internal/facts/objectives`, 2 de `film/internal/grammar`,
# 113 de `film/replay`, 8 de `film/replay/mapvar`), tous définis dans un fichier tagué `research` ;
# ratchet `archlint/research_tag_test.go` (TestGardeNeCachePasDerriereResearch).
#
# RETRAIT DU 2026-10-02 (retrait des replis nuls, décision DU-7, règle 4 de D-10 de l'ADR 0034 :
# un repli supprimé l'est avec ses tests) : 5 tests retirés — `film/replay` ::
# TestZoneStatesSansRosterAccepteLesDeuxCampsMesures (remplacé par
# TestZoneStatesSansRosterNeDevineAucunCamp) ; `replaybuild` :: TestResolveKillIdentity_ReplixuidPrefixe,
# TestResolveKillIdentity_ReplixuidNonDecimalRefuse (la forme `xuid:<N>` n'existe plus),
# TestGamertagXUIDIndex_PremierGagneEnCasDeDoublon (remplacé par TestGamertagXUIDIndex_DoublonNeResoutRien) ;
# `sync/killcollector` :: TestRosterResoutLesDeuxFormesDeNom (remplacé par
# TestRosterResoutParLaVueCanonique). Les remplaçants sont dans le run courant. 5 lignes JSONL,
# 5 paires (Package, Test), vérifié par différence avant/après.
#
# RELOCALISATION DU 2026-10-03 (lot 2.6 de la représentation intermédiaire : la lecture du statborg
# descend de `film/internal/facts/objectives` dans `film/internal/grammar/signaux`, avec ses tests) :
# 9 lignes changent de PAQUET, rien d'autre — TestDecodeComponentsRefuseUnCoupleDepareille,
# TestDecodeComponentsRefuseUneMancheHorsBorne, TestStatRecordsPlafond, TestStatborgListeDenseLue,
# TestStatborgManche2RejeteeParLAncienneGrammaire, TestStatborgVectorsReels et ses trois sous-tests.
# Mêmes noms, même code, désormais dans `grammar/signaux` ; vérifié par différence avant/après.
#
# RELOCALISATION DU 2026-10-29 (plan D2 du découplage de la brique « décodeur de film », item 2.11) :
# 2 lignes changent de PAQUET, rien d'autre — `film/replay` :: TestCatalogueDuTitreNommeLesArmesDuFilmDeReference
# et TestLeManifesteNommeSesObjetsDObjectifDansLesDeuxLangues, deux gardes qui lisent les libellés
# du titre (chargeurs de LevelUp) et que la brique ne peut plus porter ; mêmes noms, désormais dans
# `internal/filmcorpus` ; vérifié par différence avant/après (70 paires (Package, Test) ont changé de
# paquet ou de nom de paquet depuis le lot 0 du plan D2, 2 seulement figuraient à la baseline).
#
# RETRAIT DU 2026-10-06 (lot « Sessions aux formes de l'Emprise », S1 commit 65e82cbb4, constaté
# par la revue adversariale, S8) : 8 tests RENOMMÉS de `internal/analysis` —
# TestBuildScoreLabelCanonical_{NegativeScore, NilScore, NoTeams, OnlyOneTeam,
# TeamIDNilDefaultsZero, TeamOneSwap, TeamZeroNotSwap, ZeroScores}. La fonction testée
# `BuildScoreLabelCanonical` est devenue `ScoreLabelCanonical` (score canonique partagé par
# l'accueil et la page Sessions) ; mêmes cas, remplacés par TestScoreLabelCanonical_<même
# suffixe>, présents dans le run courant. 64 lignes JSONL, exactement 8 paires (Package, Test),
# vérifié par différence avant/après ; diff complet baseline ↔ fonctions de test de l'arbre :
# aucune autre absence introduite par le lot.
#
# RETRAIT DU 2026-10-07 (plan Tactique v2, lot L13, F1 : une seule résolution du libellé de carte) :
# 1 test RETIRÉ de `internal/platform/duckdb` — TestFiltersRepo_GetAvailableMaps. La méthode
# `FiltersRepo.GetAvailableMaps` n'avait aucun appelant de production (port, double et ce test
# seulement) et portait une seconde résolution du libellé de carte ; elle est supprimée avec son
# test. 5 lignes JSONL, exactement 1 paire (Package, Test), vérifié par différence avant/après.
#
# RETRAIT DU 2026-10-08 (règle unique des matchs connus de la sync, `internal/sync/knownset` :
# connu seulement si présent au registre partagé pour le joueur ; base partagée illisible =
# arrêt) : 10 tests retirés. `internal/sync` :: TestLoadKnownMatchIDs_{Deduplication,
# EmptyTable, WithMatches, MissingTable, UnionWithSharedParticipants, NilSharedFallsBackToPlayer}
# — la fonction `loadKnownMatchIDs` est supprimée (remplacée par `knownset.Load`), et ces tests
# figeaient l'ancienne union enrichissements ∪ participants, enrichissement seul compris ;
# remplacés par les tests de `internal/sync/knownset` et TestKnownSetV1_* (delta, full,
# régime normal, arrêt). `internal/sync/v2` :: TestKnownLoaderV2_{PlayerSourceOnly,
# PlayerAndSharedUnion, EmptyXUIDSkipsSharedSource, NilSharedDBSkipsSource2} — ils exigeaient
# un ensemble sans base partagée ou sans xuid, désormais une erreur ; remplacés par
# TestKnownLoaderV2_{ConnuSeulementSiAuRegistre, BasePartageeAbsenteEstFatale, XUIDVideEstFatal}.
# 44 lignes JSONL, exactement 10 paires (Package, Test), vérifié par différence avant/après ;
# diff complet baseline ↔ fonctions de test des paquets touchés : aucune autre absence
# introduite par le lot.
#
# RETRAIT DU 2026-10-08 (connexion Xbox du device-flow : échange par la chaîne XBL classique,
# l'appel sisu.xboxlive.com/authorize — 400 corps vide — est supprimé avec la paire PoP et le
# device token qui ne servaient qu'à lui) : 20 tests retirés de `internal/platform/auth` —
# TestDERtoP1363_{WellFormed,SmallRS,InvalidDER}, TestGeneratePoPKeyPair{,_CurveIsP256},
# TestSignRequest_{Base64Standard,TimestampEncoded,VerifiableSignature}, TestWindowsFILETIME,
# TestExtractPathAndQuery, TestProofKey_IndependentInstances (pop_signing.go supprimé),
# TestCompleteSISUFlow_{ExtractsXSTSFields,MissingToken,MissingAuthorizationToken}
# (sisu_client.go supprimé), TestRequestDeviceToken_{Success,HTTPError,MissingTokenField,
# DeviceIDFormat} (device_token.go supprimé), TestSISUProvider_InitDeviceFlow_DeviceTokenError
# (plus de device token à l'initialisation) et TestSISUProvider_InitDeviceFlowWithURLs_HappyPath
# (renommé TestSISUProvider_InitDeviceFlowWithURL_HappyPath, présent dans le run courant). La
# complétion est couverte par TestSISUDeviceFlow_ExchangeFlow_{ClassicChain,PropagatesXboxError}.
# 89 lignes JSONL, exactement 20 paires (Package, Test), vérifié par différence avant/après.
#
# RETRAIT DU 2026-10-09 (lot E « hygiène » des recommandations du registre, item E1 : code mort
# supprimé avec ses tests, règle 7 de CLAUDE.md) : 18 tests retirés. `service.FanoutService` n'avait
# aucun appelant de production ; il est supprimé avec toute sa chaîne (port.FanoutRepository,
# config.FanoutFactory, duckdb.FanoutRepo, domain.Fanout*). `internal/service` ::
# TestFanoutBuildPlan_{EmptyMatchIDs,EmptySlice}, TestFanoutExecute_{NilPlan,EmptyPlan,
# TargetWithResolveError}, TestFanoutPlan_Empty, TestFanoutResult_NoErrors ;
# `internal/platform/duckdb` :: TestFanoutRepo_{InsertStubEnrichments,InsertStubEnrichments_Empty,
# InsertStubEnrichments_Idempotent,LoadExistingEnrichments,LoadExistingEnrichments_Empty,
# LoadExistingEnrichments_EmptyInput,LoadExistingEnrichments_Subset,CountCommonMatches,
# CountCommonMatches_Empty,CountCommonMatchesForXUID,CountCommonMatchesForXUID_Empty}. 79 lignes
# JSONL, exactement 18 paires (Package, Test), vérifié par différence avant/après.
#
# RETRAIT DU 2026-10-09 (lot F des recommandations, catégorie de mode : une seule règle) : 16 tests
# de premier niveau retirés — 15 de `internal/games/halo_infinite` (TestStripMapSuffix_*, TestNormalizeModeCase_*,
# TestAllKnownPairNamePrefixes_*, TestPairNamePrefixesForCategory{,_*}, TestInferModeCategoryFromPairName),
# DÉPLACÉS avec la règle dans `internal/analysis/modelabel` (category_test.go : TestInferCategory,
# TestPrefixesForCategory{,_*}, TestKnownPrefixes_*, TestNormalizeModeCase_*, TestStripMapSuffix_*),
# et TestDetermineModeCategoryTable de `internal/sync` (le classifieur par sous-chaînes qu'il
# figeait est supprimé ; remplacé par TestExtractRegistry_CategorieSuitLeNomDeLaPaire et
# TestModeCategoryRuleIsSingle). 320 lignes JSONL, exactement 67 paires (Package, Test) dont les
# sous-tests, vérifié par différence avant/après.
#
# RETRAIT DU 2026-10-09 (lot recos-d, D1 : garde générale « démo en lecture seule »,
# middleware/demo_read_only.go) : 3 tests retirés de `internal/api/handlers` —
# TestStartImport_DemoModeReturns503, TestAuthHandler_StartDeviceFlow_DemoMode et
# TestSettingsHandler_PatchSettings_DemoMode_422. Les refus démo PAR HANDLER (503 `demo_mode`,
# 422 `demo_mode`, 422 `demo_mode_unsupported`) sont supprimés : la garde refuse toute écriture
# avant le handler, en un seul contrat 403 `demo_mode_forbidden`, couvert par
# TestDemoReadOnly_* (middleware) et TestDemoReadOnlyRatchet (internal/api). 13 lignes JSONL,
# exactement 3 paires (Package, Test), vérifié par différence avant/après.
#
# RETRAIT DU 2026-10-14 (lot aj14-a, règle unique de classement d'un match, décision D-10) : 6 tests
# retirés de `internal/sync`. `isRankedPlaylist` (décision de classement par nom de playlist) est
# supprimé avec ses tests, règle 7 de CLAUDE.md : TestIsRankedPlaylist_{ByName,ByTag,NoPlaylist,
# CaseInsensitive,UnrankedPlaylist}. TestExtractRegistry_RankedMatch est RENOMMÉ
# TestExtractRegistry_PlaylistNameDoesNotDecideRanked (le nom de playlist ne pose plus is_ranked).
# 24 lignes JSONL, exactement 6 paires (Package, Test), vérifié par différence avant/après.
#
# RETRAIT DU 2026-10-16 (lot backlog-2026-10-15, E4.8b : les lectures de la vue match remontent leurs
# erreurs) : 1 test retiré de `internal/service`. TestNewFriendsExtrasResolver_OpenerErrorIsSilenced est
# RENOMMÉ TestNewFriendsExtrasResolver_OpenerErrorRemonte (assertion inversée : l'erreur d'ouverture
# d'une player DB d'ami remonte au lieu d'être tue). 8 lignes JSONL, exactement 1 paire (Package, Test),
# vérifié par différence avant/après.
#
# RETRAIT DU 2026-10-16 (chantier sécurité, lot L8-1, démo : lectures d'administration fermées) : 2 tests
# de `internal/api/middleware` dont le contrat est volontairement INVERSÉ (RequireAuth et RequireAdmin ne
# sont plus transparents en démo) : TestRequireAuth_DemoMode_PassThrough devient
# TestRequireAuth_DemoMode_RefusesExceptNamedReads, TestRequireAdmin_DemoMode_200 devient
# TestRequireAdmin_DemoMode_RefusesExceptNamedReads. 8 lignes JSONL, exactement 2 paires (Package, Test),
# vérifié par différence avant/après.
#
# RETRAIT DU 2026-10-17 (lot backlog-2026-10-16, E4, D-6 : suppression du LUSR v1) : 7 tests de
# `internal/sync` dont le code testé est supprimé — TestE2E_ARTPipeline_BatchComputeLUSR_ProducesWrites
# (cascade v1), TestPipelineFixture_LUSRRatings et TestPipelineFixture_LUSRRatings_RankedExcluded (étape
# LUSR v1 de la fixture de pipeline), et les quatre TestRecomputeAfterARTRebuild_* (orchestrateur sans
# appelant de production, qui rejouait la v1). Le LUSR v2 est couvert par
# TestMatchRecomputer_ExclusionServeLaNoteV2SansLeMatchExclu, TestPostSyncLUSRV2_WritesTheEightComponents
# et les tests de `internal/sync/skill`. 40 lignes JSONL, exactement 7 paires (Package, Test), vérifié par
# différence avant/après.
#
# RETRAIT DU 2026-10-17 (lot backlog-2026-10-16, E5.1 : code mort supprimé) : 18 tests dont le code
# testé est supprimé (règle n°7) — `FindMatchesMissingParticipantBits` (3 tests de `internal/sync`),
# `loadAwardsForScoreboard` (4 tests de `internal/service`), `CachedHighlightEventsRepo` et son cache
# (10 tests de `internal/platform/duckdb`, dont TestHighlightEventsCacheKey_* et TestTTLCacheHE_*) et le
# assainissement des composantes LUSR du lot d'ingestion (`PlayerBatch.LUSRComponents`, sans appelant de production
# depuis E4 : TestSanitizeBatch_LUSRComponentsNaN_BecomesZero de `internal/persist`). 128 lignes JSONL,
# exactement 18 paires (Package, Test), vérifié par différence avant/après.
#
# RETRAIT DU 2026-10-19 (release v8, D-15 : le pool ne s'abonne plus aux bascules du provider,
# ADR 0016 amendée) : 8 tests dont le code testé est supprimé (règle n°7) — le crochet du pool
# (`PrepareForSharedSwap` / `RestoreSharedAfterSwap` : TestPool_PrepareAndRestoreSharedSwap_integration,
# TestPool_PrepareForSharedSwap_NoopWithoutSharedReader_integration de `internal/platform/duckdb`) et
# `Provider.Subscribe` (TestProvider_Subscribe_* ×5, TestFromInMemoryDB_SubscribeNoEvents de
# `internal/platform/duckdb/sharedprovider`). 207 lignes JSONL, exactement 8 paires (Package, Test),
# vérifié par différence avant/après.
#
# RETRAIT DU 2026-10-21 (correctif sessions, règle unique de découpage) : 3 tests dont le code testé
# est supprimé (règle n°7) — `sessionComputeOptionsFor` du recalcul admin, remplacée par
# settings.SessionOptions (TestSessionComputeOptionsFor_OverlayPerTitle et
# TestSessionComputeOptionsFor_GapFallbackAndNilStore de `internal/api/handlers`, repris par
# TestSessionOptions_OverlayPerTitle / _FallbacksToDefaults de `internal/platform/settings`) et
# l'écart de session propre à l'import OpenSpartan (`PostImportOptions.SessionGapMinutes` :
# TestPostImport_ApplyDefaults_RejectsNegativeGap de `internal/service`). 12 lignes JSONL, exactement
# 3 paires (Package, Test), vérifié par différence avant/après.
#
# RETRAIT DU 2026-10-21 (même correctif, suite de revue P1-1) : 3 tests dont le code testé est
# supprimé (règle n°7) — `otherPlayerGamertags` de `internal/games/halo_5/livesync`, qui prenait
# tous les profils déclarés pour les amis du joueur (TestOtherPlayerGamertags, _LoadError,
# _MissingFile), remplacé par `enrichmentBackfillPlayerFor` (liste d'amis du joueur ; tests
# TestEnrichmentBackfillPlayerFor_*). 12 lignes JSONL, exactement 3 paires (Package, Test),
# vérifié par différence avant/après.
#
# RETRAIT DU 2026-10-21 (plan perf pages v8.0.1, étape 3 : l'Accueil sert une fenêtre de tuiles) : 17 tests
# dont le code testé est supprimé (règle n°7) — les médias récents de la réponse de l'Accueil
# (`BuildRecentMedia` : 4 tests de `internal/analysis` ; `HomeRepo.LoadRecentMedia` : 2 tests de
# `internal/platform/duckdb`, la rail de médias lit son propre endpoint) et `HomeMatchesCache`, cache
# TTL qui ne servait plus rien depuis P4.3 (8 TestHomeMatchesCache_* et les 2 TestHomeService_GetHomePage_Cache*
# déjà skippés, de `internal/service`) ; plus TestHomeService_GetHomePage_MediaGraceful. 78 lignes JSONL,
# exactement 17 paires (Package, Test), vérifié par différence avant/après.
#
# RETRAIT DU 2026-10-21 (correctif fix/medias-calage : l'heure de capture est un début ou une fin selon sa
# source) : les 5 TestComputeMediaEnd_* de `internal/ops` — `computeMediaEnd` est supprimée, remplacée par
# `captureWindow` (ancre par source) et couverte par les TestCaptureWindow_* de media_capture_source_test.go.
# 20 lignes JSONL, exactement 5 paires (Package, Test).
#
# RETRAIT DU 2026-10-21 (même correctif, suite de revue P2-1) : les 7 TestParseCaptureTimeFromFilename_*
# de `internal/ops` sont RENOMMÉS TestCaptureInstantFromName_* — `parseCaptureTimeFromFilename` est
# supprimée (plus d'appelant), ses tests visent `captureInstantFromName`. 28 lignes JSONL, exactement
# 7 paires (Package, Test).
#
# RETRAIT DU 2026-10-27 (plan des modes par titre, release v8.1.0 : le mode d'un match est fourni par la
# source du titre, le repli de `modeLabels` sur le type de jeu est supprimé) : 3 tests de `internal/analysis`
# — TestModeLabels_PrefersPairMode, TestModeLabels_FallbackGameVariant et
# TestModeLabels_PairModeEmptyFallbackGameVariant, remplacés par TestModeText_LitLeModeFourniParLaSource et
# TestModeText_SansModeNeRepliePasSurGameVariant (renommés à la fusion de l'i18n, `modeLabels` devenu `modeText`). 24 lignes JSONL, exactement 3 paires (Package, Test),
# vérifié par différence avant/après.
#
# RETRAIT DU 2026-10-27 (i18n à N langues, ADR 0040, branche feat/i18n-multilangue) : 46 tests dont le
# code testé est supprimé ou remplacé. `internal/analysis` (19) : `assetLabels`, `labelFR`,
# `labelForLocale`, `modeLabels` et la branche `frPreferred` de `buildCSRTierLabel` remplacés par les
# lecteurs `i18n.Text` (TestModeText_* et suivants). `career/top-matches` supprimé, sans consommateur
# (handlers 3, service 7 dont TestReverseTopMatches / TestSplitTopRows_*, platform/duckdb 2) ; liste des
# matchs exclus sans route (`ListExcluded` : platform/duckdb 4, service 1) ; `GetAvailablePlaylists` et
# `formatDateFRLong` morts (1 + 2) ; `ParsePlacementRemaining` déplacé vers `internal/domain`
# (platform/duckdb 4, service 1 ; couvert par les tests de `domain`). 293 lignes JSONL, exactement 46
# paires (Package, Test), vérifié par différence avant/après. Rejouée sur release/v8.1.0 : les 3 paires TestModeLabels_*
# ci-dessus figurent dans ces 46 et ont déjà été retirées par le retrait de la release (24 lignes) ; la baseline
# fusionnée retire donc 46 paires (293 lignes) au total, pas 49 : jamais une paire retirée deux fois.
#
# RETRAIT DU 2026-10-28 (plan de découplage D1, lot 3 : le paquet `mapvar` quitte le module `go-api` pour
# la brique `halo-infinite-files-reader`, ADR 0041) : 48 paires (Package, Test) retirées, 48 lignes JSONL, toutes du
# paquet `levelup/go-api/internal/games/halo_infinite/film/replay/mapvar`. Ce n'est PAS une perte de test :
# 38 des 48 tournent dans la brique `halo-infinite-files-reader` (paquet `github.com/JGtm/halo-infinite-files-reader/mapvar`),
# joués par le pas « go test (brique gamefiles) » du job go-build, et les 10 autres (TestArbreRacineVarianteInventaire,
# TestBalayageChampsObjets{Isolation,Native}, TestCandidatsNomDeLieu, TestCategorieDesCoquesForge,
# TestChamp6DesObjetsForge, TestInventaireBranchesRacine, TestNomsLisiblesDeLaVariante,
# TestZonesNommees{DIsolation,PortentUneForme}) sont passés en instruments `*_research_test.go` au lot 2c du
# même plan (tag `research`, à la demande). La baseline reste celle du module `go-api` seul : le `go list ./...`
# de ce script ne franchit jamais la frontière d'un module, une entrée d'un autre module y serait « absente ».
# Vérifié par différence des paires avant/après : aucune autre absence introduite par le lot.
#
# RETRAIT DU 2026-10-29 (plan D2 lot 3 : paquets du décodeur devenus la brique `halo-infinite-film-decoder`, renaissent dans
# tests_halo-infinite-film-decoder.jsonl) : les 1 050 lignes JSONL (877 paires (Package, Test)) des paquets
# `levelup/go-api/internal/games/halo_infinite/film/...` (`internal/grammar` 208, `internal/grammar/signaux` 9,
# `internal/grammar/weaponscan` 48, `internal/facts/objectives` 65, `replay` 720) quittent cette baseline et
# forment `.ai/baselines/tests_halo-infinite-film-decoder.jsonl`, À L'IDENTIQUE sauf le préfixe de paquet réécrit en
# `github.com/JGtm/halo-infinite-film-decoder`. Aucun test ne sort du contrôle de présence : la seconde baseline est
# jugée contre le JSONL des lots de la brique du décodeur (`--baseline`, cf. ci-dessous). Les 2 lignes que le
# lot 2.11 du même plan a relocalisées de `film/replay` vers `internal/filmcorpus` restent ici.
#
# RETRAIT DU 2026-10-29 (plan D3 lot 2 : chaîne d'authentification déplacée de `platform/auth` vers
# `internal/haloapi/xblauth`, mêmes noms de test, voir `.ai/V8/PLAN_DECOUPLAGE_BRIQUES_D3_2026-10-29.md`) :
# 59 paires (Package, Test), 242 lignes JSONL, toutes du paquet `levelup/go-api/internal/platform/auth`
# (49 tests de tête et 10 sous-tests : TestExtractUserHash_Missing/*, TestRequestClearanceTokenWith_GoldenAndRouting/*,
# TestRequestSpartanTokenWith_GoldenAndRouting/*). Ce n'est PAS une perte de test : chacune des 59 paires existe
# sous le même nom dans le paquet `levelup/go-api/internal/haloapi/xblauth`, vérifié par différence entre cette
# baseline et le JSONL d'un run de `./internal/platform/auth/...` + `./internal/haloapi/...`. Le paquet
# `haloapi/xblauth` est neuf : il n'entre pas dans la baseline (il tourne dans le lot CI `reste`). Les 161 autres
# paires de `platform/auth` restent contrôlées.
#
# RETRAIT DU 2026-10-29 (plan D3 lot 4 : `platform/halo` et `sync/haloclient` supprimés ; tests portés sous
# `haloapi/infinite`, `haloadapter`, `filmfetch`, `tokencache` sous le même nom, voir
# `.ai/V8/PLAN_DECOUPLAGE_BRIQUES_D3_2026-10-29.md`) : 186 paires (Package, Test), 767 lignes JSONL —
# `levelup/go-api/internal/platform/halo` (178 paires, 735 lignes) et `levelup/go-api/internal/platform/halo/duration`
# (8 paires, 32 lignes ; `sync/haloclient` n'avait aucune ligne). Ce n'est PAS une perte de test : chacun des
# 92 tests de tête (et ses sous-tests) existe sous le même nom dans son paquet de destination, vérifié par
# différence entre ces lignes et le JSONL d'un run complet de `./...` : 64 dans
# `levelup/go-api/internal/games/halo_infinite/haloadapter`, 16 dans `levelup/go-api/internal/platform/auth/tokencache`
# (cache de jetons et filet RetryWithFreshTokens), 9 dans `levelup/go-api/internal/duration` (paquet déplacé tel quel,
# plus TestParseISO8601DurationSeconds), 3 dans `levelup/go-api/internal/haloapi/infinite` (TestBuildAssetImageURL,
# TestBuildSeasonServiceRecordURL, TestParseLeaderboardPage : fonctions pures de la brique). Les paquets de
# destination sont neufs : ils n'entrent pas dans la baseline (ils tournent dans les lots CI `sync` et `reste`).
#
# ENTRÉE DU 2026-11-01 (plan PUBLICATION lot 3 : la brique `internal/haloapi` devient la brique
# `halo-api`, lot CI `haloapi`) : aucune ligne ne quitte `tests_pre_migration.jsonl` (les paquets
# `haloapi` y étaient absents, cf. les deux retraits du 2026-10-29 ci-dessus : neufs, ils tournaient dans le
# lot `reste` sans y être inscrits). `.ai/baselines/tests_halo-api.jsonl` est créée depuis un run
# `go test -json ./... -count=1` du module (216 événements terminaux `pass`/`skip` de test, 6 paquets).
#
# RETRAIT DU 2026-11-08 (ADR 0046, médias alignés sur le disque) : 21 lignes de
# `internal/service::TestEffectiveMediaBase` (5 tests). `effectiveMediaBase` est devenue `resolveMediaBase`,
# qui rend aussi la politique de marquage ; ses cas sont repris, avec cette politique, par
# `TestResolveMediaBase` (`internal/service/media_index_base_test.go`).
#
# RETRAIT DU 2026-12-14 (arcs prédéfinis, leviers de la note) : 1 paire (Package, Test), 7 lignes JSONL.
#   - `internal/prestige::TestService_AdoptPresetArc_SkipsMissingTemplate` : le test fixait qu'une étape sans modèle
#     était sautée et l'arc rendu amputé. Ce comportement est retiré (un arc prédéfini adopté porte toutes ses
#     étapes ou l'adoption est refusée) ; son remplaçant est
#     `TestService_AdoptPresetArc_EtapeSansModeleRefuseEtRetireLArc`, dans le même paquet.
#
# RETRAIT DU 2026-12-14 (refonte Ascension, ADR 0053) : 164 paires (Package, Test), 1 411 lignes JSONL, toutes
# de code supprimé ou remplacé par la refonte ; aucun test n'est perdu sans remplaçant, vérifié par différence entre
# la baseline et `go test -tags=integration -list '.*' ./...` (tests de tête) et un run ciblé `-json` des paquets aux
# fichiers de test modifiés (sous-tests) : 0 paire absente après le retrait.
#   - `internal/progression/coach_advisor` (66 paires, 277 lignes) : le paquet devient `internal/progression/coachadvisor`.
#     63 des 66 tests existent sous le même nom dans le nouveau paquet (neuf : il n'entre pas dans la baseline, il
#     tourne dans le lot CI `reste`). Les trois autres (`TestSignalsFromAlerts_Comeback_FixedStrength`,
#     `..._LOWESSPositive_StrengthScalesWithSlope`, `..._LUSRTierApproach_CloserGapMeansStronger`) couvraient des
#     sources de proposition retirées (retour après une pause, hausse, approche d'un palier : elles restent des
#     notifications).
#   - `internal/progression/profile` (65 paires dont 24 sous-tests, 988 lignes) : l'ancien profil joueur (paquet,
#     route, handler, port, type) est supprimé ; la note et sa tendance (lecture du coach) et la performance par
#     composante passent dans `progression/lusrread` (`lusrread_test.go`), le calendrier d'activité dans
#     `service/ascension`. Le reste (rangs de palier, style, engagement, leviers, radar) n'a plus de lecteur.
#   - `internal/games/mappings` (7 paires, 28 lignes) : chargeur des awards (`loader_awards.go`) et sa configuration
#     `config/titles/halo_infinite/mappings/awards.toml` supprimés ; son seul lecteur était l'ancien profil.
#   - `internal/campaign` (8 paires, 42 lignes) : `LinkChallenge`, la règle R5 d'effet de levier (4 tests et le
#     helper `containsString`), `AbandonCampaign` (route sans lecteur) et l'ancien contrat « un seul cap actif,
#     sinon ErrAlreadyActive ». Remplaçants : `TestStartCampaign_AbandonsActiveCampaign` (changement de cap
#     atomique), `TestTransitions_PauseResumeClose`, les tests de plateau de `start_window_test.go`.
#   - `internal/platform/duckdb` (4 paires, 19 lignes) : SQL radar et LUSR du dépôt de campagne
#     (`campaign_objective_samples.go`, `axisValueExpression`) ; la mesure d'un cap est lue par
#     `service/ascension.DimensionSamples` (`dimension_samples_test.go`, `profilerepo/dims_test.go`).
#   - `internal/prestige` (10 paires, 41 lignes) : évaluation manuelle d'un objectif d'escouade
#     (`EvaluateSquadChallenge`), agrégat par axe de radar, biais de modèles par axe, orientation par axe le plus
#     faible ; remplacés par l'évaluation après synchronisation (`EvaluateSquadChallengesForUser`) et les six
#     dimensions du Profil (`squad_dimensions_test.go`, `squad_progress_test.go`, `service_squad_eval_test.go`).
#   - `internal/api/handlers` (3 paires, 12 lignes) : `TestPrestigeHandler_EvaluateSquadChallenge_OK`,
#     `..._RequiresRequestedBy` et le sous-test `evaluate` de `TestPrestigeHandler_SquadActorGuard_DeniesForeignActor`
#     (route d'évaluation manuelle supprimée ; la garde d'acteur reste couverte par les sept autres sous-cas).
#   - `internal/sync` (1 paire, 4 lignes) : le sous-test `sync échoué : finalizer skip` de
#     `TestSyncEngine_PostSyncRunner_Contract` ; le contrat change (la clôture de fin de synchronisation est appelée
#     aussi sur échec, sous `port.WithSyncFailed`), remplaçant `sync échoué : finalizer appelé en mode échec`.
#
# TROIS BASELINES, UNE PAR MODULE DES LOTS CI : `tests_pre_migration.jsonl` pour `apps/go-api` (défaut),
# `tests_halo-infinite-film-decoder.jsonl` pour la brique du décodeur de film et `tests_halo-api.jsonl`
# pour celle de l'API Halo (dépendances publiées, ADR 0043, jouées à la version que fixe go.mod).
# Chaque baseline se juge contre le JSONL de SON module. Le mode AUTONOME joue deux voies : go-api, et
# les quatre briques (jugées contre les deux baselines de briques ; les briques de cartes n'en ont pas,
# leurs échecs comptent).
#
# DEUX MODES (le code de vérification est le MÊME — verify_tests_jsonl) :
#   - AUTONOME (défaut) : le script lance lui-même la suite. C'est le mode du
#     filet local `make gate-push`.
#   - CONSOMMATEUR (`--from-jsonl <fichier>`) : la suite a DÉJÀ tourné en amont,
#     le script ne fait que vérifier son JSONL. C'est le mode de la CI : les lots du job
#     `go-coverage` produisent `-json` + `-coverprofile` en UNE exécution (JSONL concaténés
#     par `go-coverage-merge`, qui lance ce script), au lieu
#     des deux runs complets (~22 min chacun) de l'ancien couple de jobs
#     go-baseline-tests / go-coverage (dédup 2026-07-26).
#
# Sortie :
#   - exit 0 si toutes les vérifications passent.
#   - exit 1 si un test baseline manque, si un test/package échoue, ou si la couverture régresse.
#   - exit 2 si la baseline elle-même est introuvable, si le JSONL fourni est
#     absent/vide, ou si les arguments sont invalides.
#
# Diagnostic : en mode autonome le JSONL du run courant est conservé (NON supprimé
# à la sortie) dans apps/go-api/baseline_current.jsonl — ignoré par git, uploadé en
# artefact par la CI (job go-coverage-merge, step « Upload JSONL du run courant »,
# if: failure()). En cas d'échec, les lignes de sortie humaine des tests fautifs
# sont extraites du JSONL et affichées : sous `-json` le log de la CI ne contient
# plus aucune sortie lisible, il ne faut pas avoir à télécharger l'artefact pour
# un simple test rouge.
#
# Usage :
#   bash scripts/check_test_baseline.sh                              # tests + coverage (lance 2 suites)
#   bash scripts/check_test_baseline.sh tests                        # tests uniquement (lance la suite)
#   bash scripts/check_test_baseline.sh coverage                     # coverage uniquement (lance la suite)
#   bash scripts/check_test_baseline.sh tests --from-jsonl <fichier> # vérifie un JSONL déjà produit
#   bash scripts/check_test_baseline.sh tests --from-jsonl <fichier> --baseline .ai/baselines/tests_halo-infinite-film-decoder.jsonl
#                                                                    # idem pour la brique du décodeur

set -euo pipefail

REPO_ROOT="$(cd "$(dirname "$0")/.." && pwd)"
BASELINE_DIR="$REPO_ROOT/.ai/baselines"
BASELINE_TESTS="$BASELINE_DIR/tests_pre_migration.jsonl"
# BASELINE_FILM et BASELINE_HALOAPI : les baselines des briques du décodeur de film et de l'API Halo,
# jugées contre le JSONL de la voie des briques en mode autonome.
BASELINE_FILM="$BASELINE_DIR/tests_halo-infinite-film-decoder.jsonl"
BASELINE_HALOAPI="$BASELINE_DIR/tests_halo-api.jsonl"
BASELINE_COV_TXT="$BASELINE_DIR/coverage_pre_migration.txt"

# JSONL du run courant (mode autonome) — chemin STABLE (pas un mktemp détruit à la
# sortie) : sans lui, un échec du gate en CI n'était pas diagnosticable (aucune
# trace des tests en cause). Ignoré par git (.gitignore), uploadé en artefact par
# la CI si échec.
CURRENT_TESTS_JSONL="$REPO_ROOT/apps/go-api/baseline_current.jsonl"
# JSONL de la voie des briques en mode autonome, même régime que ci-dessus.
CURRENT_FILM_JSONL="$REPO_ROOT/apps/go-api/baseline_current_briques.jsonl"

usage() {
  echo "Usage: $0 [tests|coverage|all] [--from-jsonl <fichier>] [--baseline <fichier>]"
  echo "  tests                    présence + verdict de la suite (baseline de non-régression)"
  echo "  coverage                 couverture totale ET par package vs baseline"
  echo "  all (défaut)             les deux"
  echo "  --from-jsonl <fichier>   mode consommateur : ne relance PAS la suite, vérifie"
  echo "                           le JSONL 'go test -json' fourni (mode tests uniquement)"
  echo "  --baseline <fichier>     baseline de présence du mode consommateur (défaut :"
  echo "                           .ai/baselines/tests_pre_migration.jsonl, module apps/go-api)"
}

MODE="all"
FROM_JSONL=""

while [[ $# -gt 0 ]]; do
  case "$1" in
    tests | coverage | all)
      MODE="$1"
      shift
      ;;
    --from-jsonl)
      if [[ $# -lt 2 ]]; then
        echo "[ECHEC] --from-jsonl attend un chemin de fichier"
        usage
        exit 2
      fi
      FROM_JSONL="$2"
      shift 2
      ;;
    --from-jsonl=*)
      FROM_JSONL="${1#*=}"
      shift
      ;;
    --baseline)
      if [[ $# -lt 2 ]]; then
        echo "[ECHEC] --baseline attend un chemin de fichier"
        usage
        exit 2
      fi
      BASELINE_TESTS="$2"
      shift 2
      ;;
    -h | --help)
      usage
      exit 0
      ;;
    *)
      echo "[ECHEC] Argument inconnu : $1"
      usage
      exit 2
      ;;
  esac
done

# Garde d'usage : le mode coverage relance NÉCESSAIREMENT une suite (il a besoin
# d'un profil de couverture, pas d'un JSONL). Accepter --from-jsonl avec coverage
# ferait croire à une vérification sans exécution alors que la plus longue des
# deux tournerait quand même.
if [[ -n "$FROM_JSONL" && "$MODE" != "tests" ]]; then
  echo "[ECHEC] --from-jsonl n'est valide qu'avec le mode 'tests' (mode reçu : '$MODE')."
  echo "        Le mode coverage doit produire son propre profil de couverture."
  echo "        Écrire : $0 tests --from-jsonl $FROM_JSONL"
  exit 2
fi

require_baseline_tests() {
  if [[ ! -f "$BASELINE_TESTS" ]]; then
    echo "[ECHEC] Baseline tests introuvable : $BASELINE_TESTS"
    echo "   La baseline doit être capturée au commit 0 de cette branche."
    return 2
  fi
  return 0
}

# extract_test_names — parse les noms PASS/FAIL/SKIP depuis go test -json.
# Format JSON par ligne : {"Action":"pass","Package":"...","Test":"..."}
# Le champ Test est absent pour les events package-level → on les filtre.
# NB : ce filtre répond à « le test existe-t-il ? », PAS à « passe-t-il ? » —
# le verdict pass/fail est le rôle de extract_failed_test_names ci-dessous.
extract_test_names() {
  local file="$1"
  grep -hE '"Action":"(pass|fail|skip)"' "$file" 2>/dev/null \
    | sed -n 's/.*"Package":"\([^"]*\)".*"Test":"\([^"]*\)".*/\1::\2/p' \
    | sort -u
}

# extract_failed_test_names — tests en ÉCHEC du run courant.
# Le champ Test est absent des events "fail" package-level (échec de compilation,
# panic hors test) → ils ne remontent pas ici : ce cas est couvert par
# extract_failed_packages (contrôle 3).
extract_failed_test_names() {
  local file="$1"
  grep -hE '"Action":"fail"' "$file" 2>/dev/null \
    | sed -n 's/.*"Package":"\([^"]*\)".*"Test":"\([^"]*\)".*/\1::\2/p' \
    | sort -u
}

# extract_failed_packages — packages en échec SANS aucun test en échec.
# go test émet un event fail PACKAGE-level (sans champ Test) pour tout package
# rouge ; quand ce package n'a par ailleurs AUCUN event fail test-level, la cause
# est ailleurs que dans un test : compilation impossible, panic hors test,
# TestMain qui sort non-zéro. C'est le seul signal disponible pour un package
# absent de la baseline (les contrôles 1 et 2 sont aveugles, cf. en-tête).
extract_failed_packages() {
  local file="$1"
  local pkg_failed pkg_with_failed_test
  pkg_failed=$(
    { grep -hE '"Action":"fail"' "$file" 2>/dev/null || true; } \
      | grep -v '"Test":"' \
      | sed -n 's/.*"Package":"\([^"]*\)".*/\1/p' \
      | sed '/^$/d' | sort -u
  ) || true
  pkg_with_failed_test=$(
    { grep -hE '"Action":"fail"' "$file" 2>/dev/null || true; } \
      | grep '"Test":"' \
      | sed -n 's/.*"Package":"\([^"]*\)".*/\1/p' \
      | sed '/^$/d' | sort -u
  ) || true
  comm -23 <(printf '%s\n' "$pkg_failed" | sed '/^$/d') \
    <(printf '%s\n' "$pkg_with_failed_test" | sed '/^$/d')
}

# print_failure_output — lignes de SORTIE HUMAINE (max $2) des tests/packages en
# échec, reconstituées depuis les events output du JSONL.
# POURQUOI : sous `-json` (le seul format exploitable par ce script), le log de la
# CI ne contient plus une seule ligne lisible — un test rouge obligeait à
# télécharger l'artefact JSONL de plusieurs Mo pour savoir CE qui avait cassé.
#
# TROIS familles d'events sont nécessaires (vérifié sur du go test -json réel,
# toolchain 1.26) — les deux dernières portent `ImportPath` et AUCUN champ
# `Package`, donc un extracteur qui ne regarde que `Package` rate exactement le cas
# le plus fréquent, l'erreur de compilation :
#   - {"Action":"output","Package":..,"Test":..}  sortie d'un test ;
#   - {"Action":"output","Package":..}            sortie package-level ;
#   - {"Action":"build-output","ImportPath":..}   sortie du compilateur, rattachée
#     au package via {"Action":"build-fail","ImportPath":..} et/ou le champ
#     "FailedBuild" de l'event fail package-level.
# Désescape best-effort (\n \r \t \" \\ uniquement) : c'est un extrait de
# diagnostic, la source de vérité reste le JSONL.
print_failure_output() {
  local file="$1"
  local max="${2:-20}"
  awk -v max="$max" '
    function jfield(line, name,    pat) {
      pat = "\"" name "\":\""
      if (match(line, pat "[^\"]*\"") == 0) return ""
      return substr(line, RSTART + length(pat), RLENGTH - length(pat) - 1)
    }
    function emit(line,    out) {
      out = line
      sub(/^.*"Output":"/, "", out)
      sub(/"[[:space:]]*}[[:space:]]*$/, "", out)
      gsub(/\\n/, "", out)
      gsub(/\\r/, "", out)
      gsub(/\\t/, "  ", out)
      gsub(/\\"/, "\"", out)
      gsub(/\\\\/, "\\", out)
      if (out ~ /^[[:space:]]*$/) return 0
      print "    " out
      return 1
    }
    # 1re passe : mémoriser tests, packages et builds en échec.
    NR == FNR {
      if (index($0, "\"Action\":\"build-fail\"") > 0) {
        ip = jfield($0, "ImportPath")
        if (ip != "") failed_build[ip] = 1
      } else if (index($0, "\"Action\":\"fail\"") > 0) {
        t = jfield($0, "Test")
        if (t != "") failed_test[jfield($0, "Package") "::" t] = 1
        else failed_pkg[jfield($0, "Package")] = 1
        fb = jfield($0, "FailedBuild")
        if (fb != "") failed_build[fb] = 1
      }
      next
    }
    # 2e passe : réémettre leurs lignes de sortie, dans l ordre du run.
    printed >= max { exit }
    {
      if (index($0, "\"Action\":\"build-output\"") > 0) {
        if (!(jfield($0, "ImportPath") in failed_build)) next
        printed += emit($0)
        next
      }
      if (index($0, "\"Action\":\"output\"") == 0) next
      p = jfield($0, "Package")
      t = jfield($0, "Test")
      if (t != "") {
        if (!((p "::" t) in failed_test)) next
      } else if (!(p in failed_pkg)) next
      printed += emit($0)
    }
    END {
      if (printed == 0) print "    (aucune ligne de sortie associée dans le JSONL)"
    }
  ' "$file" "$file"
}

# VOIES du mode AUTONOME (b1016, E1.7) : la suite se joue en DEUX processus `go test`
# parallèles, chacun jugé contre SES baselines :
#   - la voie des briques : les quatre briques publiées (motifs FILM_LANE_PATTERNS, joués depuis
#     apps/go-api à la version que fixe go.mod), jugée contre BASELINE_FILM et BASELINE_HALOAPI ;
#     aucun paquet ne dépend du driver DuckDB, tests compris — garde-rail
#     archlint/film_lane_duckdb_free_test.go, qui juge CES motifs ;
#   - la voie DuckDB : tout le module `apps/go-api`, en `-p 1` (driver mono-process, ADR 0013),
#     jugé contre BASELINE_TESTS.
# Le parallélisme ne partage donc aucune base. Il partage le cache de build Go : sur ce poste,
# deux commandes `go` concurrentes ont déjà corrompu le cache Windows ; un échec de compilation
# inexplicable en gate-push se rejoue avec un GOCACHE neuf avant de conclure.
FILM_LANE_PATTERNS=(
  'github.com/JGtm/halo-infinite-film-decoder/...'
  'github.com/JGtm/halo-api/...'
  'github.com/JGtm/halo-infinite-files-reader/...'
  'github.com/JGtm/halo-infinite-map-images/...'
)

# Paquets LOURDS de la voie DuckDB : leur durée, sous la charge d'un poste qui fait aussi tourner
# la voie des briques, dépasse `-timeout=300s` sans qu'aucun test échoue (archlint 428 s,
# ops 249 s, sync 699 s mesurés seuls sous charge, cmd/server plus de 570 s joué seul, tous verts). Ils se jouent dans une exécution
# séparée, avec un budget à eux (`GATE_PUSH_HEAVY_TIMEOUT`, 40m par défaut) ; tous les autres
# paquets gardent `-timeout=300s`. Un paquet qui devient lourd s'ajoute ICI, il ne relâche pas le
# budget des autres. Motif de fin d'import path (`go list`).
GATE_HEAVY_PKG_RE='/(internal/(archlint|ops|sync)|cmd/server)$'
GATE_PUSH_LIGHT_TIMEOUT="300s"
GATE_PUSH_HEAVY_TIMEOUT="${GATE_PUSH_HEAVY_TIMEOUT:-40m}"

# run_duckdb_lane — la voie DuckDB en deux exécutions `go test` (légers puis lourds), un seul JSONL.
# $1 = fichier JSONL, $2... = chemins d'import des paquets de la voie (`go list`). Les paquets sont
# passés en chemins relatifs au module (`./internal/x`) : la ligne de commande de `go test` reste
# sous la limite de 32 Ko de Windows.
run_duckdb_lane() {
  local out="$1"; shift
  local prefix light heavy
  prefix="$(go list -m | tr -d '\r')/"
  mapfile -t heavy < <(printf '%s\n' "$@" | grep -E "$GATE_HEAVY_PKG_RE" | sed "s|^$prefix|./|")
  mapfile -t light < <(printf '%s\n' "$@" | grep -Ev "$GATE_HEAVY_PKG_RE" | sed "s|^$prefix|./|")
  if [[ ${#heavy[@]} -eq 0 || ${#light[@]} -eq 0 ]]; then
    echo "[ECHEC] voie DuckDB : partition légers/lourds vide (légers=${#light[@]}, lourds=${#heavy[@]})" > "$out"
    return 1
  fi
  go test -tags=integration -count=1 -timeout="$GATE_PUSH_LIGHT_TIMEOUT" -p 1 -json "${light[@]}" > "$out" 2>&1 || true
  go test -tags=integration -count=1 -timeout="$GATE_PUSH_HEAVY_TIMEOUT" -p 1 -json "${heavy[@]}" >> "$out" 2>&1 || true
}

# run_current_suite — mode AUTONOME : exécute la suite complète et écrit les JSONL des deux voies.
# `-timeout=300s` : budget par package d'un run NON instrumenté (voie des briques, et voie DuckDB
# hors paquets lourds, cf. run_duckdb_lane). La CI, elle, instrumente la couverture dans la même
# exécution et utilise 600s (cf. ci.yml).
run_current_suite() {
  local out="$1" out_film="$2"
  echo "  Lancement de la suite courante : voie film et voie DuckDB en parallèle (plusieurs minutes)..."
  (
    # Sur Windows local, utiliser le gcc fourni par msys64 via le PATH. Sur
    # Linux CI, utiliser le gcc système (déjà dans le PATH).
    # NE PAS exporter CC en chemin POSIX absolu (/c/msys64/.../gcc.exe) : invoqué
    # ainsi hors shell msys, gcc ne résout plus ses objets internes (emutls) et le
    # lien des binaires de test embarquant libduckdb_static échoue en
    # « undefined reference __emutls_v._ZSt11__once_call » — échec DÉTERMINISTE
    # reproduit le 2026-08-03 (4 gate-push rouges), vert avec CC=gcc résolu PATH.
    if [[ -f /c/msys64/ucrt64/bin/gcc.exe ]]; then
      export PATH="/c/msys64/ucrt64/bin:$PATH"
      export CC=gcc
    fi
    export CGO_ENABLED=1

    local film duckdb
    mapfile -t film < <(cd "$REPO_ROOT/apps/go-api" && go list -tags=integration "${FILM_LANE_PATTERNS[@]}" | tr -d '\r' | sort)
    mapfile -t duckdb < <(cd "$REPO_ROOT/apps/go-api" && go list -tags=integration ./... | tr -d '\r' | sort)
    if [[ ${#film[@]} -eq 0 || ${#duckdb[@]} -eq 0 ]]; then
      echo "[ECHEC] énumération des voies impossible (film=${#film[@]}, DuckDB=${#duckdb[@]} paquet(s))" > "$out"
      exit 1
    fi
    echo "  voie des briques : ${#film[@]} paquet(s), voie DuckDB : ${#duckdb[@]} paquet(s)"

    (
      cd "$REPO_ROOT/apps/go-api"
      start=$SECONDS
      # Les tests du décodeur qui lisent des données de ce dépôt les trouvent par cette variable.
      DECODEUR_FILM_RACINE_DONNEES="$REPO_ROOT" go test -tags=integration -count=1 -timeout=300s -p 1 -json "${FILM_LANE_PATTERNS[@]}" > "$out_film" 2>&1
      echo "  [voie des briques] terminée en $((SECONDS - start)) s"
    ) &
    pid_film=$!
    (
      cd "$REPO_ROOT/apps/go-api"
      start=$SECONDS
      run_duckdb_lane "$out" "${duckdb[@]}"
      echo "  [voie DuckDB] terminée en $((SECONDS - start)) s"
    ) &
    pid_duckdb=$!
    # Les codes retour ne comptent pas : le verdict vient de l'analyse du JSONL.
    wait "$pid_film" || true
    wait "$pid_duckdb" || true
  ) || true # verdict rendu par l'ANALYSE du JSONL (présence + échecs), pas par ce code retour
}

# report_missing_par_paquet — le bilan de PRÉSENCE, PACKAGE PAR PACKAGE.
#
# POURQUOI PAR PACKAGE, et pas la liste à plat d'avant : les deux causes d'absence
# n'ont ni le même diagnostic ni le même remède, et seul le COMPTE PAR PACKAGE les
# distingue. Un package qui ne compile plus rend TOUS ses tests absents d'un coup
# (aucun event n'est émis) ; un test renommé ou supprimé en fait manquer un ou deux
# sur des dizaines. La liste à plat mélangeait les deux et, sur un package de 300
# tests, noyait le signal (l'ancienne sortie imprimait les 300 lignes sans dire que
# c'était un package entier).
#
# $1 = les entrées manquantes (« package::test », une par ligne), $2 = la baseline,
# $3 = le run courant, tous trois au format de extract_test_names.
report_missing_par_paquet() {
  local missing="$1" baseline="$2" current="$3"
  local pkg manquants total presents
  # Packages touchés, du plus atteint au moins atteint.
  while read -r pkg manquants; do
    [[ -z "$pkg" ]] && continue
    total=$(printf '%s\n' "$baseline" | grep -c "^${pkg}::" || true)
    presents=$(printf '%s\n' "$current" | grep -c "^${pkg}::" || true)
    if [[ "$presents" -eq 0 ]]; then
      echo "    $pkg : $manquants/$total absents — AUCUN test du package n'a rendu de verdict"
    else
      echo "    $pkg : $manquants/$total absents ($presents présents)"
    fi
    # Les noms, plafonnés : le compte ci-dessus porte le diagnostic, les noms
    # servent à retrouver le test — dix suffisent, le reste est dans le JSONL.
    printf '%s\n' "$missing" | grep "^${pkg}::" | head -10 | sed 's/^/        /'
    local reste=$((manquants - 10))
    if [[ "$reste" -gt 0 ]]; then
      echo "        ... ($reste autres)"
    fi
  done < <(printf '%s\n' "$missing" | sed 's/::.*//' | sort | uniq -c | sort -rn | awk '{print $2, $1}')
}

# verify_tests_jsonl — CŒUR DE VÉRIFICATION, partagé par les deux modes (autonome
# et consommateur). Toute évolution des contrôles se fait ICI et nulle part
# ailleurs : deux implémentations divergeraient (le mode local et le gate CI ne
# rendraient plus le même verdict, ce qui est précisément la panne qu'on évite).
verify_tests_jsonl() {
  local current_jsonl="$1" baseline="${2:-$BASELINE_TESTS}"

  local baseline_tests current_tests
  baseline_tests=$(extract_test_names "$baseline")
  current_tests=$(extract_test_names "$current_jsonl")

  local baseline_count current_count
  # `|| true` et NON `|| echo 0` : sur zéro test, `grep -c .` imprime DÉJÀ « 0 »
  # puis sort 1 ; le repli ajoutait une SECONDE ligne « 0 » et l'affichage devenait
  # « Baseline : 0\n0 tests ». Le cas se produit quand le run n'a rien émis — celui
  # où l'opérateur a le plus besoin d'un compte lisible.
  baseline_count=$(printf '%s\n' "$baseline_tests" | grep -c . || true)
  current_count=$(printf '%s\n' "$current_tests" | grep -c . || true)

  echo "  Baseline : $baseline_count tests"
  echo "  Courant  : $current_count tests"

  local missing
  missing=$(comm -23 <(printf '%s\n' "$baseline_tests") <(printf '%s\n' "$current_tests"))

  if [[ -n "$missing" ]]; then
    echo ""
    echo "❌ Tests baseline absents du run courant, PAR PACKAGE :"
    report_missing_par_paquet "$missing" "$baseline_tests" "$current_tests"
    echo ""
    echo "  LIRE LE BILAN CI-DESSUS D'ABORD : « tous absents » sur un package entier"
    echo "  est la signature d'une COMPILATION IMPOSSIBLE (aucun event pass/fail/skip"
    echo "  n'est émis) — vérifier la sortie de compilation dans $current_jsonl"
    echo "  (lignes \"Action\":\"output\" et \"build-output\"). Un compte PARTIEL désigne"
    echo "  au contraire des tests renommés ou supprimés : si c'est volontaire,"
    echo "  documenter la raison dans le commit message ET rejouer la baseline."
    return 1
  fi

  echo "✅ Tous les tests baseline présents dans le run courant"

  # Contrôle de VERDICT (distinct de la présence) : un test peut exister et échouer.
  # NB : on teste la chaîne AVANT de compter (comme pour "$missing") — `grep -c`
  # sort 1 sur zéro match, et le `|| echo 0` de repli produirait alors deux lignes
  # ("0\n0"), inexploitable dans une comparaison arithmétique.
  local failed
  # `|| true` OBLIGATOIRE : sans aucun test en échec (le cas NOMINAL), le `grep`
  # de la fonction sort 1 ; sous `set -e` + `pipefail` l'affectation ferait sortir
  # le script en erreur — un run 100 % vert aurait rendu le gate rouge.
  failed=$(extract_failed_test_names "$current_jsonl" || true)

  if [[ -n "$failed" ]]; then
    local failed_count
    failed_count=$(printf '%s\n' "$failed" | wc -l | tr -d '[:space:]')
    echo ""
    echo "[ECHEC] $failed_count test(s) en échec dans le run courant (20 premiers) :"
    printf '%s\n' "$failed" | head -20 | sed 's/^/    /'
    if [[ "$failed_count" -gt 20 ]]; then
      echo "    ... ($((failed_count - 20)) autres — liste complète dans $current_jsonl)"
    fi
    echo ""
    echo "  Sortie des tests en échec (extrait, 20 lignes max) :"
    print_failure_output "$current_jsonl" 20
    echo ""
    echo "  Ces tests EXISTENT (donc pas un problème de renommage) mais ne passent"
    echo "  plus : régression fonctionnelle à corriger avant livraison."
    return 1
  fi

  echo "[OK] Aucun test en échec dans le run courant"

  # Contrôle de VERDICT PACKAGE (cf. en-tête, contrôle 3).
  local failed_pkgs
  failed_pkgs=$(extract_failed_packages "$current_jsonl" || true)

  if [[ -n "$failed_pkgs" ]]; then
    echo ""
    echo "[ECHEC] Package(s) en échec SANS aucun test en échec (10 premiers) :"
    printf '%s\n' "$failed_pkgs" | head -10 | sed 's/^/    /'
    echo ""
    echo "  Sortie associée (extrait, 20 lignes max) :"
    print_failure_output "$current_jsonl" 20
    echo ""
    echo "  Signature d'une compilation impossible, d'un panic hors test ou d'un"
    echo "  TestMain qui sort non-zéro — PAS d'une assertion. Aucun test n'a pu"
    echo "  rendre de verdict pour ce(s) package(s)."
    return 1
  fi

  echo "[OK] Aucun package en échec hors test"
  return 0
}

# check_tests — mode AUTONOME : lance la suite puis la vérifie.
check_tests() {
  require_baseline_tests || return $?

  echo "[BASELINE] Comparaison de la suite courante vs baseline"
  echo "  Baseline : $BASELINE_TESTS"

  # Chemin STABLE conservé après exécution (cf. en-tête) : aucune trap de cleanup
  # ici. L'ancien mktemp + `trap rm` détruisait la seule pièce permettant de
  # diagnostiquer un échec (incident : gate rouge en CI sans trace exploitable).
  local current_jsonl="$CURRENT_TESTS_JSONL"
  mkdir -p "$(dirname "$current_jsonl")"
  echo "  JSONL du run courant : $current_jsonl"

  echo "  JSONL de la voie des briques (baselines $BASELINE_FILM, $BASELINE_HALOAPI) : $CURRENT_FILM_JSONL"
  local b
  for b in "$BASELINE_FILM" "$BASELINE_HALOAPI"; do
    if [[ ! -f "$b" ]]; then
      echo "[ECHEC] Baseline de brique introuvable : $b"
      return 2
    fi
  done

  run_current_suite "$current_jsonl" "$CURRENT_FILM_JSONL"
  local rc=0
  echo "[BASELINE] module apps/go-api"
  verify_tests_jsonl "$current_jsonl" "$BASELINE_TESTS" || rc=$?
  echo "[BASELINE] brique du décodeur de film"
  verify_tests_jsonl "$CURRENT_FILM_JSONL" "$BASELINE_FILM" || rc=$?
  echo "[BASELINE] brique de l'API Halo"
  verify_tests_jsonl "$CURRENT_FILM_JSONL" "$BASELINE_HALOAPI" || rc=$?
  return "$rc"
}

# check_tests_from_jsonl — mode CONSOMMATEUR : aucune exécution, on vérifie le
# JSONL produit en amont (lots du job CI go-coverage, concaténés par go-coverage-merge).
check_tests_from_jsonl() {
  local current_jsonl="$1"
  require_baseline_tests || return $?

  if [[ ! -f "$current_jsonl" ]]; then
    echo "[ECHEC] JSONL du run courant introuvable : $current_jsonl"
    echo "   Mode consommateur : le fichier doit avoir été produit en amont par un"
    echo "   « go test -json » (CI : job go-coverage, step « go test du lot avec couverture »)."
    return 2
  fi
  if [[ ! -s "$current_jsonl" ]]; then
    echo "[ECHEC] JSONL du run courant VIDE : $current_jsonl"
    echo "   La suite n'a émis aucun event — le « go test -json » a-t-il démarré ?"
    echo "   (toolchain absente, flag invalide, redirection cassée)."
    return 2
  fi

  echo "[BASELINE] Comparaison de la suite courante vs baseline (JSONL fourni — aucune ré-exécution)"
  echo "  Baseline : $BASELINE_TESTS"
  echo "  JSONL du run courant : $current_jsonl"

  verify_tests_jsonl "$current_jsonl"
}

check_coverage() {
  if [[ ! -f "$BASELINE_COV_TXT" ]]; then
    echo "⚠️  Coverage baseline absent : $BASELINE_COV_TXT (skip)"
    return 0
  fi

  echo "▶ Comparaison de la couverture vs baseline"

  # Note: globaux volontairement (pas `local`) — la trap EXIT s'exécute APRÈS
  # le retour de la fonction (cf. check_tests pour le même pattern).
  current_raw=$(mktemp --suffix=.raw)
  current_txt=$(mktemp --suffix=.txt)
  trap 'rm -f "$current_raw" "$current_txt"' EXIT

  (
    cd "$REPO_ROOT/apps/go-api"
    # Sur Windows local, utiliser le gcc fourni par msys64. Sur Linux CI,
    # utiliser le gcc système (déjà dans le PATH).
    if [[ -f /c/msys64/ucrt64/bin/gcc.exe ]]; then
      export PATH="/c/msys64/ucrt64/bin:$PATH"
      export CC="/c/msys64/ucrt64/bin/gcc.exe"
    fi
    CGO_ENABLED=1 \
      go test -tags=integration -count=1 -timeout=40m -p 1 \
        -coverprofile="$current_raw" -covermode=atomic -coverpkg=./... ./... > /dev/null 2>&1
    go tool cover -func="$current_raw" > "$current_txt"
  ) || {
    echo "❌ Échec capture coverage courant"
    return 1
  }

  local baseline_pct current_pct
  baseline_pct=$(awk '/^total:/ { gsub("%",""); print $3 }' "$BASELINE_COV_TXT")
  current_pct=$(awk '/^total:/ { gsub("%",""); print $3 }' "$current_txt")

  echo "  Total baseline : ${baseline_pct}%"
  echo "  Total courant  : ${current_pct}%"

  awk -v c="$current_pct" -v b="$baseline_pct" 'BEGIN {
    if (c + 1.0 < b) {
      printf "❌ Coverage TOTAL %.1f%% < baseline %.1f%% - 1.0 (régression > 1 point)\n", c, b
      exit 1
    }
    printf "✅ Coverage TOTAL %.1f%% >= baseline %.1f%% - 1.0\n", c, b
    exit 0
  }' || return 1

  compare_coverage_par_paquet "$BASELINE_COV_TXT" "$current_txt"
}

# compare_coverage_par_paquet — LE CONTRÔLE 4, PACKAGE PAR PACKAGE.
#
# CE QUI ÉTAIT FAUX AVANT LE 2026-09-05 (doc inversée, registre d'audit G3, verdict
# V-GO-C2) : l'en-tête annonçait « Coverage par package ne baisse pas de plus de
# 1 point » et le code ne lisait QUE la ligne `^total:` de `go tool cover -func`,
# c'est-à-dire UN SEUL chiffre global. À l'échelle du module, un chiffre global
# absorbe la disparition de la couverture d'un package entier.
#
# CE QUE LA MESURE VAUT, ET CE QU'ELLE NE VAUT PAS. `go tool cover -func` ne publie
# PAS le nombre d'instructions par fonction : le pourcentage d'un package est donc
# la MOYENNE NON PONDÉRÉE des pourcentages de ses fonctions, calculée à l'identique
# des deux côtés. Ce n'est pas la couverture d'instructions du package (qui
# exigerait le profil brut, `coverage_pre_migration.raw`, non versionné). Une
# moyenne non pondérée sous-estime le poids des grosses fonctions ; elle suffit à
# attraper ce que ce contrôle vise — un package dont la couverture s'effondre.
#
# LES PACKAGES ABSENTS D'UN CÔTÉ NE SONT PAS JUGÉS, ils sont COMPTÉS et nommés :
# un package neuf n'a rien à comparer, un package disparu n'est pas une régression
# de couverture (sa disparition relève des contrôles 1 à 3).
compare_coverage_par_paquet() {
  local baseline_txt="$1" current_txt="$2"
  echo "  Comparaison PAR PACKAGE (tolérance 1,0 point) :"
  awk -v tol=1.0 '
    # pct_par_paquet : "<fichier>:<ligne>:\t<fonction>\t<pct>%" -> moyenne par répertoire.
    function paquet(chemin,   i) {
      i = length(chemin)
      while (i > 0 && substr(chemin, i, 1) != "/") i--
      return substr(chemin, 1, i - 1)
    }
    $1 ~ /^total:/ { next }
    {
      # Le pourcentage est le DERNIER champ ; le chemin est le premier, "fichier.go:ligne:".
      pct = $NF
      if (pct !~ /%$/) next
      sub(/%$/, "", pct)
      split($1, morceaux, ":")
      p = paquet(morceaux[1])
      if (p == "") next
      somme[FILENAME "\x1c" p] += pct
      compte[FILENAME "\x1c" p] += 1
      if (FILENAME == ARGV[1]) vus_base[p] = 1; else vus_cour[p] = 1
    }
    END {
      base = ARGV[1]; cour = ARGV[2]
      regressions = 0; compares = 0; neufs = 0; disparus = 0
      for (p in vus_base) {
        if (!(p in vus_cour)) { disparus++; continue }
        b = somme[base "\x1c" p] / compte[base "\x1c" p]
        c = somme[cour "\x1c" p] / compte[cour "\x1c" p]
        compares++
        if (c + tol < b) {
          printf "    [ECHEC] %s : %.1f%% -> %.1f%% (-%.1f pt)\n", p, b, c, b - c
          regressions++
        }
      }
      for (p in vus_cour) if (!(p in vus_base)) neufs++
      printf "    %d package(s) comparé(s), %d neuf(s) non jugé(s), %d disparu(s) (contrôles 1-3)\n",
        compares, neufs, disparus
      if (regressions > 0) {
        printf "[ECHEC] %d package(s) en regression de couverture de plus de %.1f point\n", regressions, tol
        exit 1
      }
      printf "[OK] Aucun package en regression de couverture de plus de %.1f point\n", tol
      exit 0
    }
  ' "$baseline_txt" "$current_txt"
}

case "$MODE" in
  tests)
    if [[ -n "$FROM_JSONL" ]]; then
      check_tests_from_jsonl "$FROM_JSONL"
    else
      check_tests
    fi
    ;;
  coverage)
    check_coverage
    ;;
  all)
    check_tests || exit $?
    check_coverage || exit $?
    ;;
esac
