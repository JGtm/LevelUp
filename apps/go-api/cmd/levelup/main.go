// cmd/levelup - CLI d'exploitation LevelUp.
//
// Sous-commandes disponibles :
//
//	levelup backup         --gamertag X [--output-dir D] [--compression-level N]
//	levelup restore        --gamertag X --backup-dir D [--replace] [--dry-run] [--tables T1,T2]
//	levelup healthcheck    [--verbose]
//	levelup diagnose       --db PATH [--verbose]
//	levelup check-env
//	levelup archive        --gamertag X --xuid U --cutoff YYYY-MM-DD [--delete-after] [--dry-run]
//	levelup index-media    --gamertag X [--force-rescan] [--tolerance-min N]
//	levelup media-capture-times [--dry-run] [--title slug] [--db PATH]
//	levelup seed           career-ranks | citation-mappings | medals | rank-translations
//	levelup notify-version --version v1.2.3
//	levelup notify-sync    --gamertag X --op sync_delta --duration 120s [--matches N]
//	levelup compare-db     --go-db PATH --python-db PATH [--json]
//	levelup gate-check     [--gamertag X] [--json]
//	levelup sync-delta     (--gamertag X | --all) [--max-matches N] [--match-type T] [--rps N]
//	levelup sync-full      (--gamertag X | --all) [--max-matches N] [--match-type T] [--rps N]
//	levelup sync-achievements (--gamertag X | --all) [--dry-run]
//	levelup add-title      --name "Nom du jeu" [--slug s] [--capabilities c1,c2] [--xbox-id X] [--steam-id S]
//	levelup populate-assets [--types map,playlist] [--langs fr-FR] [--dry-run] [--force] [--title-id slug]
//	levelup backfill-registry-names [--dry-run] [--title slug]
//	levelup backfill-is-ranked [--dry-run] [--title slug]
//	levelup backfill-kickoff [--dry-run] [--db PATH] [--replays-dir DIR] [--lot N] [--title slug]
//	levelup calibrate-highlights [--dry-run] [--db PATH] [--replays-dir DIR] [--truth FILE] [--table FILE] [--ids-locaux FILE] [--title slug]
//	levelup backfill-durations (--liste | --gamertag X) [--dry-run] [--match ID,ID] [--db PATH] [--title slug]
//	levelup identity       list | purge <xuid> [--yes]
//	levelup pool-sharing   list | grandfather --players GT1,GT2 | --all [--yes]
//	levelup film           recompress [--dry-run] [--films ID,ID] | archive-move (--to DIR | --default) [--resume]
//	levelup replay3d       move (--to DIR | --default | --adopt DIR) [--resume]
//
// Variables d'environnement : LEVELUP_REPO_ROOT (auto-detecte si absent).
//
// Implementation des sous-commandes :
//   - cmd_data.go    - backup, restore, archive, index-media, seed
//   - cmd_media_capture_times.go - media-capture-times (fenetres de capture selon leur source)
//   - cmd_ops.go     - healthcheck, diagnose, check-env, compare-db, gate-check
//   - cmd_sync.go    - sync-delta, sync-full
//   - cmd_notify.go  - notify-version, notify-sync
//   - cmd_title.go   - add-title
//   - cmd_populate_assets.go - populate-assets (traductions d'assets Discovery UGC)
//   - cmd_backfill_registry_names.go - backfill-registry-names (convergence des noms du registre)
//   - cmd_backfill_is_ranked.go - backfill-is-ranked (is_ranked du registre depuis le CSR)
//   - cmd_backfill_kickoff.go - backfill-kickoff (coup d envoi, source et temps de jeu, ADR 0050)
//   - cmd_backfill_durations.go - backfill-durations (reprise des durees ecretees, relecture de l API)
//   - cmd_calibrate_highlights.go - calibrate-highlights (rejets de moments vers la verite terrain du detecteur, ADR 0052)
//   - cmd_identity.go - identity list / identity purge (annuaire des identites, ADR 0035)
package main

import (
	"context"
	"fmt"
	"os"

	"levelup/go-api/internal/config"
	"levelup/go-api/internal/games/titleseams"
	"levelup/go-api/internal/replaychild"
)

// wireStartupSeams pose les seams title-owned de la CLI — MÊME câblage que le
// serveur (2026-09-16). Couvre MT-07 (libellés de rangs, dont dépend
// `seed rank-translations`), les steps de migration title-owned (sans eux les
// racines shared_social ne sont pas exécutées par RunForDB → seed-demo média
// échoue) ET les classifiers LUSR / famille objectif : sans eux, le post-sync de
// `sync-delta` / `sync-full` panique (fail-loud MT-15) et rend perf_scores=0
// lusr=0 citations=0 dominance=0 sur toute la passe.
//
// Extrait de main() pour être exerçable par main_seams_test.go : un test qui
// n'invoquerait pas ce chemin passerait avec ET sans le câblage.
func wireStartupSeams(cfg *config.AppConfig) {
	titleseams.RegisterAll(titleseams.PrestigeConfigDir(cfg.RepoRoot))
}

// commandes associe chaque sous-commande de la CLI à son exécution. L'aide (usageText)
// les décrit ; TestUsageDecritChaqueCommande tient les deux d'accord.
func commandes() map[string]func(cfg *config.AppConfig, args []string) error {
	return map[string]func(cfg *config.AppConfig, args []string) error{
		"backup":                     runBackup,
		"restore":                    runRestore,
		"healthcheck":                runHealthcheck,
		"diagnose":                   func(_ *config.AppConfig, args []string) error { return runDiagnose(args) },
		"check-env":                  func(cfg *config.AppConfig, _ []string) error { return runCheckEnv(cfg) },
		"archive":                    runArchive,
		"media-capture-times":        runMediaCaptureTimes,
		"index-media":                runIndexMedia,
		"seed":                       runSeed,
		"seed-demo":                  runSeedDemo,
		"notify-version":             runNotifyVersion,
		"notify-sync":                runNotifySync,
		"compare-db":                 runCompareDB,
		"gate-check":                 runGateCheck,
		"sync-delta":                 runSyncDelta,
		"sync-full":                  runSyncFull,
		"sync-achievements":          runSyncAchievements,
		"backfill":                   runBackfill,
		"replay-events":              runReplayEvents,
		"reset-bitmasks":             runResetBitmasks,
		"engagement-coefs":           runEngagementCoefs,
		"rebuild-pme-art":            runRebuildPME,
		"compact-passes":             runCompactPasses,
		"repair-highlight-phantoms":  runRepairHighlightPhantoms,
		"consolidate-aliases":        runConsolidateAliases,
		"recompute-friends":          runRecomputeFriends,
		"backfill-squad-creators":    runBackfillSquadCreators,
		"backfill-h5-kill-mechanics": runBackfillH5KillMechanics,
		"backfill-killsource":        runBackfillKillSource,
		"backfill-medailles-feed":    runBackfillMedaillesFeed,
		"archive-films":              runArchiveFilms,
		"import-matches":             runImportMatches,
		"backfill-replay":            runBackfillReplay,
		"backfill-usage-summary":     runBackfillUsageSummary,
		"backfill-registry-names":    runBackfillRegistryNames,
		"backfill-is-ranked":         runBackfillIsRanked,
		"backfill-bomb-stats":        runBackfillBombStats,
		"backfill-flag-grabs-net":    runBackfillFlagGrabsNet,
		"backfill-weapon-accuracy":   runBackfillWeaponAccuracy,
		"backfill-pad-tiers":         runBackfillPadTiers,
		"backfill-vehicle-takes":     runBackfillVehicleTakes,
		"backfill-lead-share":        runBackfillLeadShare,
		"backfill-role-timeline":     runBackfillRoleTimeline,
		"backfill-kickoff":           runBackfillKickoff,
		"backfill-durations":         runBackfillDurations,
		"calibrate-highlights":       runCalibrateHighlights,
		"backfill-match-summaries":   runBackfillMatchSummaries,
		"backfill-map-callouts":      runBackfillMapCallouts,
		"tactical-rasters":           runTacticalRasters,
		"spawn-model":                runSpawnModel,
		"replay-facts-export":        runReplayFactsExport,
		"replay-parc-vies":           runReplayParcVies,
		"diag-portages":              runDiagPortages,
		"ascension-validity":         runAscensionValidity,
		"migrate":                    runMigrate,
		"restore-csr":                runRestoreCSR,
		"add-title":                  runAddTitle,
		"populate-assets":            runPopulateAssets,
		"identity":                   runIdentity,
		"pool-sharing":               runPoolSharing,
		"film":                       runFilm,
		"replay":                     runReplay,
		"replay3d":                   runReplay3D,
	}
}

func main() {
	// Enfant de cuisson d'un film (protocole replaychild) : `seed-demo` recuit les rejeux
	// figés de la démo en relançant CE binaire avec ce drapeau, un film par processus.
	if replaychild.IsChild(os.Args) {
		config.InstallProcessRootsFromEnv() // racines du parent, transmises par l'environnement (sans Load)
		os.Exit(replaychild.RunChild(context.Background(), os.Args))
	}
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "erreur config: %v\n", err)
		os.Exit(1)
	}

	wireStartupSeams(cfg)

	subcmd := os.Args[1]
	args := os.Args[2:]

	var exitErr error
	if run, ok := commandes()[subcmd]; ok {
		exitErr = run(cfg, args)
	} else if subcmd == "help" || subcmd == "--help" || subcmd == "-h" {
		printUsage()
	} else {
		fmt.Fprintf(os.Stderr, "sous-commande inconnue: %q\n", subcmd)
		printUsage()
		os.Exit(1)
	}

	if exitErr != nil {
		// LE CODE DE SORTIE N EST PLUS TOUJOURS 1 (lot 5.24.4) : une passe de backfill
		// INTERROMPUE par un signal n est pas une panne, et un script doit pouvoir faire la
		// difference entre « relance-moi » et « repare-moi ». `sortirSur` ecrit le message et
		// rend le code ; tout ce qui n est pas reconnu reste a 1.
		os.Exit(sortirSur(exitErr))
	}
}

// usageText est l'aide globale de la CLI.
const usageText = `levelup - Outil d'exploitation LevelUp (backend Go)

Usage:
  levelup <commande> [options]

Commandes:
  backup          Sauvegarder une DB joueur en Parquet Zstd ; « backup restore --from <jeu> --to <racine> » restaure un jeu de
                  sauvegarde periodique de l application de bureau (--dry-run, --force, serveur arrete)
  restore         Restaurer une DB joueur depuis un backup Parquet
  healthcheck     Diagnostic d'integrite des bases DuckDB
  diagnose        Inspecter le schema d'une DB DuckDB
  check-env       Verifier l'environnement et la configuration
  archive         Archiver les matchs anciens en Parquet
  index-media     Indexer et associer les medias au joueur
  media-capture-times  Recalcule le debut et la fin des medias indexes avant la regle par source (un clip « Replay » ou
                  « record that » finit a l heure de son nom). Le serveur le fait seul a chaque indexation ; la commande
                  simule (--dry-run : comptes par source, sur une COPIE si le serveur tourne, --db) ou ecrit serveur
                  arrete (--title, --db)
  seed            Peupler les referentiels metadata.duckdb
  seed-demo       Generer les donnees demo (data/demo/) depuis un joueur source anonymise
  notify-version  Envoyer une notification Discord de nouvelle version
  notify-sync     Envoyer une notification Discord de fin de sync (test/debug)
  compare-db      Comparer la parite Go vs Python (DB joueur)
  gate-check      Verifier la checklist Gate Phase 4
  sync-delta      Lancer une sync delta pour un joueur ou pour tous les joueurs configures
  sync-full       Parcourir les N derniers matchs API et insérer les manquants (comble les trous)
  sync-achievements Lancer le backfill des achievements Xbox (admin one-shot, --dry-run dispo)
  backfill        Lancer un backfill local (Go-only, pas d'API) — voir --engagement-scores
  replay-events   Re-parse highlight events sur les matchs cassés (parser bit-aligné fix mai 2026)
  reset-bitmasks  Reset rétroactif skill/participants/PVE bits (Phase 4 PLAN_BITMASKS_AUDIT_FIX)
  engagement-coefs Recompute des coefficients d'engagement (--with-scores pour rejouer aussi les scores) — bypasse les migrations
  rebuild-pme-art  Reconstruit l'index ART de player_match_enrichment (--all|--gamertag) — anti-corruption DuckDB 1.5.x, serveur arrêté
  compact-passes  Retire les passes de décodage supersédées des tables du film (base partagée, par titre) : reconstruction sans
                  DELETE, vues _latest identiques, sauvegarde préalable obligatoire ; à jouer après une campagne de redécodage
                  (--dry-run, --title, --rewrite-file, --backup-dir, serveur arrêté)
  repair-highlight-phantoms  Retire de highlight_events les lignes emises en double sous un faux xuid (ancien lecteur des temps forts)
                  et recalcule les couples killer_victim_pairs de tous les matchs qui diffèrent de l appariement courant :
                  reconstructions sans DELETE, sauvegarde préalable, idempotente et reprenable (--dry-run, --title,
                  --backup-dir, serveur arrêté) ; suite : backfill-killsource
  consolidate-aliases  Merge la DB globale xbox_aliases dans shared.xuid_aliases (dédup par xuid) — serveur arrêté
  recompute-friends Recompute is_with_friends sur toutes les player DBs (idempotent, --dry-run dispo)
  backfill-squad-creators Réinscrit le créateur manquant dans les escouades legacy (append-only, idempotent, --dry-run dispo, serveur arrêté)
  backfill-h5-kill-mechanics Corrige les mécaniques de kill H5 (assassination/ground_pound/shoulder_bash) écrites à 0 avant l'activation du mapper (re-fetch carnage, UPDATE ciblé, --dry-run dispo, serveur arrêté)
  backfill-killsource Remplit match_kill_events + match_weapon_shots : décodage HORS LIGNE des films en cache (gros films en dernier,
                  reprenable par decoder_rev) puis producteur credit-seul depuis highlight_events (--dry-run, --limit, --films-only,
                  --credit-only, serveur arrêté). --workers N décode N films en parallèle (défaut 3 ; un seul goroutine touche la
                  base) et --status LIT le fichier d'état de la passe en cours, depuis un autre terminal, sans ouvrir aucune base.
                  --online --gamertag <GT> va CHERCHER les films absents du cache et les y archive :
                  c'est ce qui rattrape l'attribution des assistances, sans film il n'y en a aucune
  backfill-medailles-feed Rend leur nom aux médailles déjà en base : relit HORS LIGNE le chunk highlight des films en cache, apparie
                  par (xuid, time_ms) et remplit highlight_events.raw_json + type_hint, restés vides depuis avril 2026 (415 matchs /
                  22 031 events sans identité, donc aucune médaille au fil des éliminations). Film absent du cache = match consigné
                  et sauté (--dry-run, --limit, --cache, serveur arrêté)
  archive-films   Télécharge et CONSERVE les films manquants du cache local (manifeste + chunks complets, sans aucun décodage). Les
                  films EXPIRENT côté 343 et ne se retéléchargent jamais : cette passe est la seule qui les sauve. Lecture seule sur
                  la base (elle ne peut rien corrompre) mais SERVEUR ARRÊTÉ quand même : DuckDB n'autorise qu'un processus par
                  fichier (--dry-run, --limit, --gamertag, --sauter-marques)
  import-matches  Fait entrer des matchs NOMMÉS par identifiant dans la base partagée (sans toucher à aucune base de joueur : ils
                  n'entrent ni dans l'historique ni dans les statistiques d'un joueur absent du match), puis archive leur film.
                  Pour rendre en 3D une carte que le poste n'a jamais jouée. Déjà au registre = sauté, film absent = compté
                  (--match ID[,ID...], --from-file, --player, --dry-run, --cache, --bureau, --migrer, serveur arrêté)
  backfill-bomb-stats  Projette en base les statistiques d'Assaut portées par les artefacts de rejeu déjà cuits (match_bomb_stats
                  append-only + faits datés dans match_objective_events) : AUCUN décodage de film. À lancer APRÈS backfill-replay,
                  qui est la passe qui les fait naître dans les artefacts (--dry-run, --force, --match, --limit, serveur arrêté)
  backfill-flag-grabs-net  Projette en base les prises de drapeau BRUTES et NETTES lues du calque de drapeau des artefacts de rejeu
                  déjà rangés (match_flag_grabs_net append-only) : AUCUN décodage, AUCUNE recuisson — tout artefact de schéma >= 14
                  est lisible tel quel. La fenêtre de jonglage vient de regulation.toml ; un changement de fenêtre EXIGE --force
                  (--dry-run, --force, --match, --limit, serveur arrêté)
  backfill-weapon-accuracy  Projette en base la PRECISION PAR ARME (tirs, touches, part approximative, touches par zone du corps) lue du bilan de tir des artefacts
                  de rejeu deja ranges (match_weapon_accuracy append-only) : AUCUN decodage, AUCUNE recuisson. Un artefact d un schema
                  anterieur au bilan par arme est compte « sans bilan », jamais ecrit a zero ; un artefact d un schema sans zone (avant 156) n ecrit rien (zones inconnues, NULL).
                  Apres une regeneration du parc, --force
                  (--dry-run, --force, --match, --limit, serveur arrete)
  backfill-pad-tiers       Projette en base les prises de socle VENTILEES PAR NIVEAU d arme (base / terrain / puissance) lues des artefacts de rejeu
  backfill-vehicle-takes  Projette en base la ressource VEHICULES de l Emprise (prises, temps a bord, frags apparies par camp/joueur/famille) lue du calque
                  vehicules des artefacts de rejeu deja ranges (match_vehicle_takes append-only) : AUCUN decodage, AUCUNE recuisson. Un artefact
                  de schema < 67 est ecrit « non mesure ». Apres une recuisson, --force (--dry-run, --force, --match, --limit, serveur arrete)
  backfill-lead-share  Projette en base la MAINMISE (part de la duree jouee passee en tete du score par camp, retournements) lue de la courbe
                  de score des artefacts de rejeu deja ranges (match_lead_share append-only) : AUCUN decodage, AUCUNE recuisson. Un mode a
                  peu de points, un score non couvert ou une horloge sans origine est ecrit « non mesure » avec sa raison. --dry-run ouvre la
                  base en LECTURE SEULE (rien d ecrit, aucune migration). Apres une recuisson, --force (--dry-run, --force, --match, --limit,
                  serveur arrete)
  backfill-role-timeline  Projette en base les ROLES MVP ET LVP DANS LE TEMPS (titulaire de chaque tranche de 30 s, temps par role de chaque
                  joueur) lus des compteurs de joueur des artefacts de rejeu deja ranges et du tableau final (match_role_timeline
                  append-only) : AUCUN decodage. La derniere tranche egale le badge de fin de match. Reprise par revision du calcul : une
                  passe d une autre revision est reprise. --dry-run ouvre la base en LECTURE (rien d ecrit, aucune migration)
                  (--dry-run, --force, --match, --limit, --db, --replays-dir, serveur arrete)
  calibrate-highlights  Verse les moments ecartes par les joueurs (clips supprimes) dans la verite terrain du detecteur de temps
                  forts, comme negatifs ANONYMISES ; la table cle anonyme -> match et joueur reels reste sous data/, jamais
                  versionnee. Idempotente ; --dry-run = bilan sans rien ecrire (--dry-run, --db, --replays-dir, --truth, --table, --ids-locaux, --title)
  backfill-kickoff  Recalcule le COUP D ENVOI de chaque match (source : rejeu, sinon estimation par les arrivees, sinon
                  inconnue), sa source et le temps de jeu des joueurs, puis range la revision (ADR 0050) : la meme fonction
                  que le rattrapage du demarrage. AUCUN decodage : le coup d envoi du rejeu est lu dans les artefacts ranges.
                  --dry-run liste les ecarts sans rien ecrire (base en lecture seule, aucune migration) (--dry-run, --db,
                  --replays-dir, --lot, --title, serveur arrete pour l application)
  backfill-durations  Reprend les DUREES ECRETEES : les matchs dont la duree du registre est plus courte que le jeu (dernier temps
                  fort, ou longueur du rejeu) sont relus aupres de l API Halo ; duree, heure de fin et temps de jeu des joueurs sont
                  reecrits par le persisteur unique du coup d envoi, sauf si la duree relue reste trop courte. --liste affiche les
                  matchs touches SANS appel a l API (--liste, --gamertag, --dry-run, --match, --db, --replays-dir, --rps, --title,
                  serveur arrete pour l application)
  backfill-map-callouts  Donne leurs ZONES NOMMEES (callouts) aux cartes Forge jouees qui n en ont pas : variante .mvar lue au cache,
                  sinon telechargee une fois (pool de jetons) et deposee au cache, zones rangees au catalogue GENERE
                  reference/generated/map_callouts.json (le versionne n est jamais ecrit). AUCUNE recuisson : les zones se
                  resolvent au service. Idempotente ; bilan chiffre et string_id sans libelle (--dry-run, --hors-ligne,
                  --carte ID[,ID...], --rps, --cache-dir, --title, serveur arrete)
  backfill-replay Construit les artefacts de rejeu 2D de tous les films en cache : décodage HORS LIGNE via la librairie replaybuild,
                  UN PROCESSUS PAR FILM (un film-bombe n'emporte plus la passe ni la machine ; gros films en dernier, reprenable par
                  SchemaVersion, échecs ventilés : carte hors catalogue, mémoire, mort subite). Sélection : --since AAAA-MM-JJ
                  (matchs depuis ce jour UTC, date canonique ; sans date = écarté et compté), --demo (rejeux figés des manifestes
                  config/demo du --title, s'ajoute à --since), --match id1,id2 (liste exacte, ID complets ou préfixes de 8+ ;
                  s'emploie seul) (--dry-run, --limit, --force, --only-existing, --mem-limit-gib)
  backfill-usage-summary Résume les artefacts de rejeu déjà cuits en usages d'équipement et de socles (match_usage_players +
                  match_usage_films, append-only) : AUCUN décodage de film, un artefact lu à la fois, reprenable par (summary_rev,
                  artifact_schema) via la vue _latest. --dry-run imprime les compteurs par match (prises nommées/anonymes, bonus par
                  famille) pour les contrôles croisés (--force, --match, --limit, serveur arrêté)
  backfill-match-summaries  Écrit les résumés par match du journal des morts (match_kill_heads, match_kill_pairs, match_assist_pairs)
                  des passes qui n'en ont pas ou dont la tête est à une ancienne révision : AUCUN décodage de film, la passe courante
                  est relue en base (match_kill_events_latest). Reprenable (anti-jointure passe courante / tête), lots avec journal de
                  progression, jauge finale (--title, --dry-run, --batch, serveur arrêté)
  tactical-rasters  Depose le sidecar d'occupation (« ou chaque joueur a passe son temps ») des artefacts de rejeu deja cuits :
                  AUCUN decodage de film, AUCUNE base ouverte — une lecture d'artefacts suivie de petits JSON compresses (.json.gz) ranges sous
                  data/cache/replays/{slug}/rasters/. Idempotent (un sidecar n'est refait que s'il manque ou si son artefact a
                  change de schema) (--backfill obligatoire, --dry-run, --title, --limit)
  spawn-model   Mesure (evaluate) et ajuste (fit) le modele de reapparition : lit les artefacts de rejeu un a un (aucun film decode)
                  et le registre de la base partagee en lecture seule ; fit ecrit data/titles/{slug}/reference/spawn_model.json
                  (evaluate | fit ; --title, --sections m3,m4|poids, --famille, --limit, --variantes)
  replay-facts-export  Exporte les faits de match (JSON, forme de replay-build --facts) et les cartes candidates de matchs nommes, pour le harnais d'equivalence (--out, --title, --oracle : + <short8>.oracle.json)
  replay-parc-vies  Mesure les vies sans identite du parc : cuit chaque film nomme par un fichier de faits dans un enfant borne (un a la fois,
                  verrou solo), sans base ni ecriture sous le depot ; films.tsv + identites/<id>.tsv (--faits, --cache, --sortie, --ids) ;
                  --comparer <avant> <apres> : vies nommees, perdues, noms changes entre deux passes
  diag-portages   Compare, film par film, les portages d objectif du sync et ceux du document de rejeu (lecture seule :
                  COPIE de la base, décode les films du cache ; --base, --rejeux, --films, --matchs | --fichier, --metadata, --seuil-ms)
  ascension-validity  Garde-fou de validite des mesures nouvelles du profil Ascension (lecture seule : COPIE de la base partagee ;
                  correlation des moyennes pairs/impairs entre joueurs et signe de l ecart victoires/defaites ; imprime le rapport chiffre
                  et la ligne de verdict : --base, --title, --months, --measures, --players, --batch)
  migrate         Migrer les donnees vers le namespace multi-titres
  restore-csr     Ajouter les CSR historiques absents depuis un backup DuckDB legacy (INSERT seul, le CSR prime sur le LUSR à la lecture) (--gamertag X --backup PATH [--dry-run])
  add-title       Initialiser l'arborescence d'un nouveau titre de jeu
  populate-assets Peupler asset_translations (noms localises des assets via Discovery UGC)
  backfill-registry-names  Fait converger les noms de carte, paire, playlist et variante du registre restés NULL ou égaux
                  à leur identifiant vers leurs traductions (paire sans traduction construite « {variante} on {carte} »).
                  Un match à la fois, idempotente, catégorie de mode recalculée avec la paire (--dry-run : comptes par colonne,
                  aucune écriture ; --title). SERVEUR ARRÊTÉ, y compris pour --dry-run (le serveur tient la base).
  backfill-is-ranked  Repare match_registry.is_ranked depuis le CSR par match : tout match qui porte une ligne CSR est classe
                  (regle unique : RankRecap a InitialMeasurementMatches > 0). Un match a la fois, idempotente, jamais de
                  declassement (--dry-run : comptes, aucune ecriture ; --title). A lancer apres backfill --shared-csr.
                  SERVEUR ARRETE, y compris pour --dry-run (le serveur tient la base).
  identity        Annuaire des identites : identity list (compte / profils / jeton / anomalies par xuid) et
                  identity purge <xuid> [--yes] (retire compte, jeton, profils, dossiers et groupes ; SANS --yes
                  c est une simulation qui imprime le rapport). La base partagee des matchs n est JAMAIS touchee.
                  Le serveur ne doit pas tenir la player DB du joueur : la purge n evince que les handles du
                  processus courant, un fichier tenu ailleurs fait echouer l etape (et le rapport le dit)
  pool-sharing    Mise en commun des jetons : pool-sharing list (etat par joueur) et pool-sharing grandfather
                  --players GT1,GT2 | --all [--yes] (enregistre l accord des joueurs designes qui l ont donne
                  hors de l application ; SANS --yes c est une simulation ; n ecrase jamais une decision)
  film            Archive des films, gestes de l utilisateur (serveur arrete, jamais lances automatiquement) :
                  film recompress [--dry-run] [--films ID,ID] (passe en zstd-3 les chunks bruts et zlib, un film a la fois,
                  ecriture atomique, reprenable ; --dry-run chiffre le gain sans ecrire) et film archive-move
                  (--to DIR | --default) [--resume] (range les films dans un autre dossier puis enregistre film_archive_dir)
  replay          Dossier partage des rejeux 2D (replay_artifacts_dir), geste de l utilisateur, jamais lance automatiquement :
                  replay prune [--apply [--include-newer]] (SIMULATION par defaut : liste les empreintes de couches du decodeur autres que celle de
                  ce serveur, avec date de derniere ecriture et fichiers, de la plus ancienne a la plus recente, et la place rendue ;
                  --apply supprime les plus anciennes ; une empreinte plus recente (autre serveur ?) n est supprimee qu avec
                  --include-newer ; l empreinte de ce serveur ne se supprime jamais)
  replay3d        Dossier des fichiers 3D, geste de l utilisateur (serveur arrete, scene fermee dans TOUS les serveurs, jamais
                  lance automatiquement) : replay3d move (--to DIR | --default) [--resume] (copie verifiee vers un dossier absent
                  ou vide, puis enregistre replay_3d.dossier, puis retire l origine ; la file et l index restent dans le dossier
                  d etat du serveur) ou replay3d move --adopt DIR (rejoint un dossier 3D existant sans rien copier, second serveur)

Options globales:
  LEVELUP_REPO_ROOT        Racine du repo (auto-detecte si absent)
  LEVELUP_NOTIFY_VERSIONS  Mettre a '1' pour activer les notifs de version en prod
  DISCORD_WEBHOOK_URL      URL webhook Discord (prevaut sur app_settings.json)

Aide par commande:
  levelup <commande> --help
`

func printUsage() {
	fmt.Print(usageText)
}
