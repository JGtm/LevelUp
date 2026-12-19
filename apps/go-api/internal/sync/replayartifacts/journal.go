package replayartifacts

// journal.go — CE QUE L'ÉTAPE 1.58 DIT D'ELLE-MÊME.
//
// # POURQUOI CE FICHIER EXISTE
//
// L'étape était MUETTE. Sur les 222 matchs des 90 derniers jours, UN SEUL portait un
// artefact, et le journal de synchronisation ne contenait pas une ligne « rejeu 2D » —
// mesure du 2026-09-01. Le cycle du 2026-08-27 à 23h02 a inséré 7 matchs, l'étape 1.55 les
// a traités la minute même avec le film disponible (`no_film: 0`), et l'étape 1.58 n'a rien
// dit du tout.
//
// La raison est structurelle : `Run` avait SEPT sorties sans trace au niveau INFO (placement
// éteint, pas de segment de lecture, client sans chunks, sélection vide, titre sans
// catalogue, et le résumé lui-même conditionné à `built > 0 || filmsSaved > 0`). Aucune de
// ces sorties ne se distinguait de « l'étape n'a jamais tourné » — c'est exactement
// l'ambiguïté qui a coûté cinq mois à l'étape 1.57 (cf. killcollector/postsync.go).
//
// # LA RÈGLE, LA MÊME QUE POUR 1.57
//
// Les compteurs portent le « ça a tourné », les journaux portent les incidents. Un compteur
// publié MÊME À ZÉRO se distingue d'une clé absente de /debug/vars ; une ligne de journal
// par CYCLE (jamais par match) dit ce que le cycle a fait et pourquoi il n'a rien fait.

import (
	"context"
	"log/slog"

	"levelup/go-api/internal/ctxkeys"
	"levelup/go-api/internal/observability"
	"levelup/go-api/internal/replaybuild"
)

// Compteurs expvar de l'étape (ADR 0009 : entiers, snake_case, aucun ratio). Ils sont
// publiés PAR TITRE (`observability.*T`), comme le reste des compteurs de ce paquet.
const (
	// CompteurCycles : cycles où l'étape a effectivement travaillé (placement armé,
	// segment de lecture disponible). Zéro alors que la synchronisation tourne = l'étape
	// est éteinte ou désarmée, et c'est la première chose à regarder.
	CompteurCycles = "postsync_replay_cycles_total"
	// CompteurSelectionnes : matchs retenus par la sélection, avant plafond de cycle.
	CompteurSelectionnes = "postsync_replay_selectionnes_total"
	// CompteurConstruits : artefacts effectivement écrits.
	CompteurConstruits = "postsync_replay_artifacts_built_total"
	// CompteurFilmsPersistes : films archivés au cache disque. Ils EXPIRENT côté serveur
	// Halo (~29 % du corpus déjà perdu) : cette valeur-là est irremplaçable.
	CompteurFilmsPersistes = "postsync_replay_films_persisted_total"
	// CompteurFilmsRetiresSansArchive : films dont les chunks ont été retirés après leur
	// cuisson parce que l'archive est désactivée (ADR 0045 D-12).
	CompteurFilmsRetiresSansArchive = "postsync_replay_films_removed_no_archive_total"
	// CompteurDejaAJour : matchs sautés parce que leur artefact est déjà courant ET complet.
	CompteurDejaAJour = "postsync_replay_deja_a_jour_total"
	// CompteurEnfiles : matchs mis dans la file durable (placement « worker »).
	CompteurEnfiles = "postsync_replay_jobs_enqueued_total"
	// CompteurAppauvrisReEnfiles : artefacts au bon schéma mais sans compteurs de joueur,
	// remis en file.
	CompteurAppauvrisReEnfiles = "postsync_replay_artifacts_factless_requeued_total"
	// CompteurRetard : JAUGE du retard restant après le travail du cycle. Publiée même à
	// zéro — une clé absente ne se distingue pas d'une étape qui ne tourne pas.
	CompteurRetard = "postsync_replay_backlog_restant"
	// CompteurClientSansChunks : le client injecté ne porte pas GetFilmChunks alors que le
	// placement exige une construction locale. C'EST UN DÉFAUT DE CÂBLAGE, PAS UN ÉTAT
	// NORMAL (pendant de killcollector.CompteurPostSyncClientSansFilm).
	CompteurClientSansChunks = "postsync_replay_client_sans_chunks"
	// CompteurClientSansMvar : cycles ou le client ne portait pas FetchMvarForMap alors que le
	// rattrapage du catalogue de cartes aurait pu travailler. MEME NATURE que
	// CompteurClientSansChunks : un DEFAUT DE CABLAGE, pas un etat normal.
	CompteurClientSansMvar = "postsync_mvar_client_sans_capacite"
	// Bilan du rattrapage des cartes absentes. JAUGES, publiees MEME A ZERO : une cle absente
	// de /debug/vars ne se distingue pas d'une etape qui ne tourne pas, et c'est exactement
	// l'ambiguite qu'un compteur de rattrapage doit fermer.
	JaugeMvarAjoutees      = "postsync_mvar_cartes_ajoutees"
	JaugeMvarDejaLa        = "postsync_mvar_cartes_deja_presentes"
	JaugeMvarSansMapID     = "postsync_mvar_matchs_sans_map_id"
	JaugeMvarHorsObjectifs = "postsync_mvar_cartes_hors_catalogue_objectifs"
	JaugeMvarEchecs        = "postsync_mvar_echecs"
	// Bilan du rattrapage des ZONES NOMMEES des cartes Forge (cf. zones_rattrapage.go), par
	// cycle. JAUGES publiees MEME A ZERO, pour la meme raison que les precedentes.
	// JaugeZonesEchecs : telechargement refuse, variante illisible, ecriture du catalogue
	// genere refusee, lexique ou capabilities illisibles — un defaut, jamais un etat normal.
	JaugeZonesAjoutees      = "postsync_zones_cartes_ajoutees"
	JaugeZonesDejaCouvertes = "postsync_zones_cartes_deja_couvertes"
	JaugeZonesSansZone      = "postsync_zones_cartes_sans_zone"
	JaugeZonesSansLibelle   = "postsync_zones_cartes_sans_libelle"
	JaugeZonesTelechargees  = "postsync_zones_variantes_telechargees"
	JaugeZonesEchecs        = "postsync_zones_echecs"
	// CompteurZonesPasseDejaEnCours : cycles retires parce qu un autre joueur du meme titre
	// rattrapait deja les zones (zones_rattrapage.go, passesDeZones). Etat normal d un cycle
	// multi-joueur, jamais un echec.
	CompteurZonesPasseDejaEnCours = "postsync_zones_passe_deja_en_cours_total"
	// Resume d'usage equipement/socles derive des artefacts cuits dans le cycle, ecrit dans
	// `match_usage_films` + `match_usage_players` (cf. usage.go). CompteurUsageEcrits :
	// passes persistees ; CompteurUsageEchecs : artefact illisible, writer indisponible,
	// capabilities illisibles ou INSERT refuse — un defaut, jamais un etat normal (un titre
	// SANS la capability film.usage_summary ne compte rien : silence propre, en DEBUG).
	CompteurUsageEcrits = "postsync_replay_usage_ecrits_total"
	CompteurUsageEchecs = "postsync_replay_usage_echecs_total"
	// Statistiques d Assaut projetees des artefacts cuits dans le cycle, ecrites dans
	// `match_bomb_stats` + les faits dates de `match_objective_events` (cf. bombstats.go).
	// CompteurBombStatsEcrits : passes persistees ; CompteurBombStatsEchecs : artefact
	// illisible, writer indisponible, capabilities illisibles ou INSERT refuse — un defaut,
	// jamais un etat normal. UN MATCH HORS ASSAUT NE COMPTE NI DANS L UN NI DANS L AUTRE :
	// son artefact ne porte simplement aucun calque de bombe, et c est le cas majoritaire.
	CompteurBombStatsEcrits = "postsync_replay_bomb_stats_ecrits_total"
	CompteurBombStatsEchecs = "postsync_replay_bomb_stats_echecs_total"
	// Prises de drapeau brutes et nettes projetees des artefacts ranges, ecrites dans
	// `match_flag_grabs_net` (cf. flaggrabsnet.go). CompteurPrisesNettesEcrites : passes
	// persistees ; CompteurPrisesNettesEchecs : writer indisponible, capabilities ou
	// regulation illisibles, ou INSERT refuse — un defaut, jamais un etat normal.
	// UN FILM QUI N EST PAS DU CTF NE COMPTE NI DANS L UN NI DANS L AUTRE : c est le cas
	// majoritaire du parc (63 artefacts sur 76 au releve du 2026-09-13).
	CompteurPrisesNettesEcrites = "postsync_replay_flag_grabs_net_ecrites_total"
	CompteurPrisesNettesEchecs  = "postsync_replay_flag_grabs_net_echecs_total"
	// Niveaux d armes projetes des artefacts ranges, ecrits dans `match_pad_pickups_by_tier`
	// (cf. padtiers.go). CompteurNiveauxArmesEcrits : passes persistees ;
	// CompteurNiveauxArmesEchecs : writer indisponible, capabilities, reference des
	// emplacements ou regulation illisibles, ou INSERT refuse — un defaut, jamais un etat
	// normal. UN ARTEFACT ANTERIEUR AU SCHEMA 30 NE COMPTE NI DANS L UN NI DANS L AUTRE : il
	// ne porte aucun ramasseur nomme, et c est dit en DEBUG.
	CompteurNiveauxArmesEcrits = "postsync_replay_pad_tiers_ecrites_total"
	CompteurNiveauxArmesEchecs = "postsync_replay_pad_tiers_echecs_total"
	// Ressource VEHICULES de l Emprise projetee des artefacts ranges, ecrite dans
	// `match_vehicle_takes` (cf. vehicletakes.go, plan vehicules L7.2).
	// CompteurPrisesVehiculesEcrites : passes persistees (y compris « non mesure » — D8 — et
	// « zero mesure ») ; CompteurPrisesVehiculesEchecs : writer indisponible, capabilities ou
	// frags de mort illisibles, ou INSERT refuse — un defaut, jamais un etat normal ;
	// CompteurPrisesVehiculesNonMesurees : passes ecrites « non mesure » (artefact sans occupation
	// lue) — un etat normal tant que le parc n est pas recuit, compte pour que « non mesure » ne
	// se confonde pas avec « zero ».
	CompteurPrisesVehiculesEcrites     = "postsync_replay_vehicle_takes_ecrites_total"
	CompteurPrisesVehiculesEchecs      = "postsync_replay_vehicle_takes_echecs_total"
	CompteurPrisesVehiculesNonMesurees = "postsync_replay_vehicle_takes_non_mesurees_total"
	// Mainmise (temps en tete du score) projetee des artefacts ranges, ecrite dans
	// `match_lead_share` (cf. leadshare.go). CompteurMainmiseEcrites : passes persistees (y compris
	// « non mesure », avec sa raison) ; CompteurMainmiseEchecs : writer indisponible, capabilities,
	// reglement ou identites illisibles, ou INSERT refuse — un defaut, jamais un etat normal ;
	// CompteurMainmiseNonMesurees : passes ecrites « non mesure » — un etat normal (mode a peu de
	// points, score non couvert, horloge sans origine), compte pour ne jamais se confondre avec zero.
	CompteurMainmiseEcrites     = "postsync_replay_lead_share_ecrites_total"
	CompteurMainmiseEchecs      = "postsync_replay_lead_share_echecs_total"
	CompteurMainmiseNonMesurees = "postsync_replay_lead_share_non_mesurees_total"
	// Rôles MVP et LVP dans le temps projetés des artefacts rangés, écrits dans `match_role_timeline`
	// (cf. roles.go). Même lecture que la Mainmise : écrites (refus compris), échecs (un défaut),
	// non mesurées (un état normal, compté pour ne jamais se confondre avec zéro).
	CompteurRolesEcrits     = "postsync_replay_role_timeline_ecrits_total"
	CompteurRolesEchecs     = "postsync_replay_role_timeline_echecs_total"
	CompteurRolesNonMesures = "postsync_replay_role_timeline_non_mesures_total"
	// Precision par arme lue du film, projetee des artefacts ranges, ecrite dans
	// `match_weapon_accuracy` (cf. weaponaccuracy.go). CompteurPrecisionArmeEcrits : passes persistees ;
	// CompteurPrecisionArmeEchecs : writer indisponible, capabilities illisibles ou INSERT refuse, un
	// defaut. UN ARTEFACT SANS BILAN PAR ARME (schema anterieur a 130) NE COMPTE NI DANS L UN NI DANS
	// L AUTRE : rien a projeter, dit en DEBUG.
	CompteurPrecisionArmeEcrits = "postsync_replay_weapon_accuracy_ecrites_total"
	CompteurPrecisionArmeEchecs = "postsync_replay_weapon_accuracy_echecs_total"
	// CompteurPrecisionArmeZonesIncoherentes : lignes dont la somme des zones s ecarte des touches du bilan ; leurs
	// zones restent inconnues (NULL), le reste de la passe s ecrit.
	CompteurPrecisionArmeZonesIncoherentes = "postsync_replay_weapon_accuracy_zones_incoherentes_total"
	// Positions joueurs projetees des artefacts ranges, ecrites dans `match_player_positions`
	// (cf. positions.go, decision utilisateur 1). CompteurPositionsEcrites : passes persistees ;
	// CompteurPositionsEchecs : writer indisponible, absent du cablage, ou INSERT refuse — un
	// defaut, jamais un etat normal. UN ARTEFACT SANS TRAJECTOIRE NE COMPTE NI DANS L UN NI
	// DANS L AUTRE : il n y a rien a projeter, et c est dit en DEBUG.
	CompteurPositionsEcrites = "postsync_replay_positions_ecrites_total"
	CompteurPositionsEchecs  = "postsync_replay_positions_echecs_total"
	// Rattrapage des DERIVES (derivations_backlog.go, constat A2) : artefacts DEJA RANGES dont
	// les derivations manquaient ou dataient d une revision anterieure, et qu on vient de
	// rejouer. CompteurDerivationsRattrapees compte les artefacts PRIS EN CHARGE, pas les
	// lignes ecrites — ce que chaque famille a ecrit se lit dans SES compteurs ci-dessus.
	CompteurDerivationsRattrapees = "postsync_replay_derivations_rattrapees_total"
	// JaugeDerivationsRetard : JAUGE du reste a rattraper APRES le cycle, dans l horizon lu.
	// Publiee MEME A ZERO — « tout est derive » et « le rattrapage ne tourne pas » s ecriraient
	// autrement pareil (meme regle que CompteurRetard).
	JaugeDerivationsRetard = "postsync_replay_derivations_retard"
	// Rasters tactiques projetes des artefacts cuits dans le cycle, deposes en SIDECAR a
	// cote de leur artefact (cf. raster.go). CompteurRastersEcrits : sidecars deposes ;
	// CompteurRastersEchecs : artefact illisible, sans matchId, ou ecriture refusee — un
	// defaut, jamais un etat normal. UN ARTEFACT SANS PISTE NOMMEE COMPTE POUR ECRIT :
	// son sidecar existe et vaut zero, ce qui n'est pas la meme chose qu'un match sans
	// sidecar (celui-la est NON MESURE pour la lecture d'occupation).
	CompteurRastersEcrits = "postsync_replay_rasters_ecrits_total"
	CompteurRastersEchecs = "postsync_replay_rasters_echecs_total"
	// CompteurRastersSansLectureFilm : sidecars projetes depuis un document sans aucune lecture de fin
	// de vie du film (artefact anterieur a ces champs) : ils ne portent aucune reapparition. Une
	// degradation nommee, jamais un echec ; elle s'eteint avec la regeneration du parc.
	CompteurRastersSansLectureFilm = "postsync_replay_rasters_sans_lecture_du_film_total"
)

// SignalerClientSansChunks journalise et compte l'échec de l'assertion `ChunksFetcher` faite
// par le câblage (`sync.postSyncFilmSteps.runReplayArtifacts`).
//
// ELLE EXISTE PARCE QUE L'ASSERTION JETAIT SON RÉSULTAT. `fetcher, _ := s.client.(...)` :
// un client sans la capacité donnait un fetcher nil, l'étape sortait, et RIEN ne le disait.
// C'est le défaut qui a fait tourner l'étape 1.57 nulle part pendant cinq mois, reproduit
// dans le câblage de l'étape 1.58.
//
// LE NIVEAU DÉPEND DU PLACEMENT, ET CE N'EST PAS UNE COMMODITÉ. Mettre en file ne télécharge
// aucun film (c'est l'ouvrier qui le fera) : sur le chemin « worker » — celui de la
// production — l'absence de la capacité est SANS CONSÉQUENCE, et un avertissement par cycle
// y serait du bruit qui finirait par masquer les vrais. Sur le chemin « local », en
// revanche, elle désarme complètement l'étape : WARN et compteur.
func SignalerClientSansChunks(ctx context.Context, placement replaybuild.Placement, gamertag, typeClient string) {
	if placement != replaybuild.PlacementLocal {
		slog.DebugContext(ctx, "post-sync: rejeu 2D — le client ne porte pas GetFilmChunks (sans effet sur ce placement)",
			"gamertag", gamertag, "client", typeClient, "placement", string(placement))
		return
	}
	observability.IncCounterT(ctxkeys.TitleSlug(ctx), CompteurClientSansChunks)
	slog.WarnContext(ctx, "post-sync: rejeu 2D désarmée — le client ne porte pas GetFilmChunks",
		"gamertag", gamertag, "client", typeClient,
		"consequence", "aucun film archivé ni artefact construit sur ce cycle")
}

// SignalerClientSansMvar dit qu'un client ne porte pas FetchMvarForMap.
//
// IL EXISTE PARCE QUE LE SILENCE A ETE REINTRODUIT UNE FOIS DE PLUS. Le premier jet de ce
// chantier ecrivait `mvarFetcher, _ := s.client.(...)` — une ligne SOUS le commentaire qui
// explique pourquoi cette forme est interdite. L'assertion echouait sur les deux wrappers de
// production, et le rattrapage sortait sans un mot : indistinguable d'un lot non deploye.
func SignalerClientSansMvar(ctx context.Context, gamertag, typeClient string) {
	observability.IncCounterT(ctxkeys.TitleSlug(ctx), CompteurClientSansMvar)
	slog.WarnContext(ctx, "post-sync: rattrapage des cartes DESARME — le client ne porte pas "+
		"FetchMvarForMap",
		"gamertag", gamertag, "client", typeClient,
		"consequence", "aucune carte absente n'entrera au catalogue ; les rejeux de ces cartes "+
			"resteront sans origine `spawner`")
}
