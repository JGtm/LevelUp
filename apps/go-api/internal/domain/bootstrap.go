// Package domain contient les types métier purs de LevelUp (0 import externe, 0 IO).
package domain

// FeatureFlags représente les flags de fonctionnalités actifs sur ce déploiement.
type FeatureFlags struct {
	V7Enabled         bool `json:"v7_enabled"`
	MediaEnabled      bool `json:"media_enabled"`
	DemoMode          bool `json:"demo_mode"`
	DiscordConfigured bool `json:"discord_configured"`
	TailscaleEnabled  bool `json:"tailscale_enabled"`
}

// SettingsExcerpt représente l'extrait des préférences utilisateur nécessaires au shell.
type SettingsExcerpt struct {
	Lang                string `json:"lang"`
	UserTimezone        string `json:"user_timezone"`
	ShowRecords         bool   `json:"show_records"`
	NormalizeModeLabels bool   `json:"normalize_mode_labels"`
}

// CapabilityMap représente les capacités actives selon la configuration serveur.
type CapabilityMap struct {
	CanReadLocalData    bool `json:"can_read_local_data"`
	CanRunSync          bool `json:"can_run_sync"`
	CanUseLiveHalo      bool `json:"can_use_live_halo"`
	CanManageSettings   bool `json:"can_manage_settings"`
	CanResetMediaIndex  bool `json:"can_reset_media_index"`
	CanViewMedia        bool `json:"can_view_media"`
	CanSelfProvision    bool `json:"can_self_provision"`
	CanStartInitialSync bool `json:"can_start_initial_sync"`
	CanManageInstance   bool `json:"can_manage_instance"`

	// Capacités du profil de déploiement (ADR 0044, config.DeploymentCapabilities) : ce que
	// l'instance OFFRE, décidé une fois au chargement de la configuration. Le client branche
	// dessus, jamais sur Deployment.
	CanUseAccounts           bool `json:"can_use_accounts" doc:"Comptes et inscriptions (authentification password ou xbox)."`
	CanSignInWithXbox        bool `json:"can_sign_in_with_xbox" doc:"Connexion par le SSO Xbox (mode xbox)."`
	CanUseInvitations        bool `json:"can_use_invitations" doc:"Codes d'invitation entre comptes et groupes."`
	CanUseGroups             bool `json:"can_use_groups" doc:"Groupes (accès mutuel entre comptes)."`
	CanPoolTokens            bool `json:"can_pool_tokens" doc:"Mise en commun des jetons proposée à l'utilisateur."`
	CanUseAdmin              bool `json:"can_use_admin" doc:"Espace d'administration de l'instance."`
	CanUseRestic             bool `json:"can_use_restic" doc:"Sauvegarde restic des bases."`
	CanUseDiscord            bool `json:"can_use_discord" doc:"Relais d'alertes Discord."`
	CanUseOutboundNetwork    bool `json:"can_use_outbound_network" doc:"Sortie du serveur vers les services tiers (API Halo, Microsoft)."`
	CanUpdateApp             bool `json:"can_update_app" doc:"Mise à jour de l'application par la coquille desktop."`
	CanOfferWindowsDownload  bool `json:"can_offer_windows_download" doc:"Téléchargement de l'application Windows proposé."`
	CanEditSettings          bool `json:"can_edit_settings" doc:"Réglages de l'instance modifiables (figés en démo)."`
	CanUploadMedia           bool `json:"can_upload_media" doc:"Dépôt de captures (refusé en démo)."`
	CanUseCompactChrome      bool `json:"can_use_compact_chrome" doc:"Chrome d'application de bureau : barre latérale, fenêtre À propos, accueil sans image de couverture."`
	CanLoginViaBrowser       bool `json:"can_login_via_browser" doc:"Connexion Microsoft dans le navigateur par défaut, sans code à recopier (application de bureau)."`
	CanCompareAccounts       bool `json:"can_compare_accounts" doc:"L'instance suit plusieurs comptes : les pages qui les confrontent (classements de la communauté) sont offertes."`
	CanWatchGameProcess      bool `json:"can_watch_game_process" doc:"Détection du jeu en cours (mode jeu : cuisson et tâches lourdes suspendues pendant la partie, synchronisation à sa fermeture)."`
	CanIntegrateShell        bool `json:"can_integrate_shell" doc:"Intégration de la coquille avec le poste : notifications Windows, zone de notification, démarrage avec Windows."`
	CanScheduleRefresh       bool `json:"can_schedule_refresh" doc:"Tâche planifiée Windows qui rafraîchit les jetons quand l'application est fermée."`
	CanBackupToFolder        bool `json:"can_backup_to_folder" doc:"Sauvegarde périodique des données en Parquet vers un dossier choisi, et restauration."`
	CanImportFromSite        bool `json:"can_import_from_site" doc:"Import des données d'un joueur depuis une instance hébergée (jeton d'export à usage unique)."`
	CanExportForDesktop      bool `json:"can_export_for_desktop" doc:"L'instance livre au joueur connecté ses données pour l'application de bureau."`
	CanReportDiagnostic      bool `json:"can_report_diagnostic" doc:"Rapport de diagnostic (archive de journaux et d'état, sans secret) à joindre à un signalement."`
	CanLimitMemory           bool `json:"can_limit_memory" doc:"Plafond mémoire des bases réglable, mémoire du processus affichée."`
	CanRegenerateReplays     bool `json:"can_regenerate_replays" doc:"Régénération des rejeux en retard sur la version de l'application, sur demande (file de fond, un film à la fois)."`
	CanGenerateReplays       bool `json:"can_generate_replays" doc:"Génération à la demande du rejeu d'un match qui n'en a pas (bureau et poste de développement, titre qui sait fabriquer un rejeu)."`
	CanKeepMediaSources      bool `json:"can_keep_media_sources" doc:"L'original d'une vidéo convertie n'est jamais supprimé par l'application (réglage de rétention masqué)."`
	CanRevealFilesInExplorer bool `json:"can_reveal_files_in_explorer" doc:"Ouverture de l'explorateur de fichiers du système sur un média."`
	CanTrashMediaSources     bool `json:"can_trash_media_sources" doc:"Suppression d'un média : l'original part à la Corbeille du système quand le support en a une."`
	CanPickFolder            bool `json:"can_pick_folder" doc:"Choix d'un dossier par la boîte « Parcourir » du système, demandée à la coquille de bureau."`
	CanUseGameInstall        bool `json:"can_use_game_install" doc:"Recherche et lecture de l'installation locale de Halo Infinite (réglage « Rejeu 3D »), au bureau seulement."`
	CanAskGameInstall        bool `json:"can_ask_game_install" doc:"La question « Où est installé Halo Infinite ? » a un sens : bureau et titre courant capable de fabriquer un rejeu 3D. Branche la carte d'accueil de cette question."`
	CanRenderClips           bool `json:"can_render_clips" doc:"Rendu de clips des temps forts : bureau, rejeu 3D actif et titre avec temps forts. Branche la section « Clips » de Médias et « Créer le clip »."`
	CanViewReplay3D          bool `json:"can_view_replay_3d" doc:"Rejeu 3D offert : bureau, réglage « Rejeu 3D » actif avec un jeu désigné, titre capable de le fabriquer. Branche le commutateur 2D / 3D."`

	// Deployment : nom du profil de déploiement, pour l'affichage et le diagnostic SEULEMENT.
	Deployment string `json:"deployment" enum:"hosted,desktop,demo,dev" doc:"Profil de déploiement (affichage et diagnostic ; ne jamais brancher dessus)."`
}

// PlayerSummary représente le résumé d'un profil joueur (couple joueur × titre).
type PlayerSummary struct {
	PlayerSlug     string `json:"player_slug"`
	Gamertag       string `json:"gamertag"`
	XUID           string `json:"xuid"`
	WaypointPlayer string `json:"waypoint_player"`
	IsDemo         bool   `json:"is_demo"`
	SteamID        string `json:"steam_id,omitempty"`   // Steam ID (réservé, sans lecteur)
	TitleSlug      string `json:"title_slug,omitempty"` // Sprint 44 : titre associé
	// SyncEnabled : false = sync en PAUSE pour ce (joueur, titre) — les données
	// restent sur disque mais ne sont plus rafraîchies. Résolu nil→true au chargement.
	SyncEnabled bool `json:"sync_enabled"`
	// InitialMaxMatches : nombre de matchs demandés à l'onboarding (0 = défaut).
	InitialMaxMatches int `json:"initial_max_matches,omitempty"`
	// HistoryLimit : la profondeur d'historique que le joueur veut suivre sur ce titre. Côté serveur
	// seulement : l'écran la lit dans l'état de l'historique (TitleHistoryStatus.Limit).
	HistoryLimit HistoryLimit `json:"-"`
	// AuthOnly : profil existant uniquement pour la gestion des tokens auth (pas
	// un vrai joueur suivi). Exclu des listes front-facing (sélecteur L1, favoris
	// gamertag) par le BootstrapService ; conservé pour les usages serveur.
	AuthOnly bool `json:"auth_only,omitempty"`
}

// SyncablePlayers retourne les couples (joueur, titre) dont le sync est ACTIF
// (sync_enabled != false) ET qui sont de VRAIS joueurs suivis (pas AuthOnly).
// C'est le filtre CANONIQUE des CHEMINS SYNC (scheduler auto_sync, watcher daemon,
// fan-out, recompute amis) : un titre « en pause » ne doit plus être rafraîchi
// (données conservées sur disque), et un profil AuthOnly n'a PAS de DB joueur
// (db_path vide) — le synchroniser échoue systématiquement (duckdb.OpenReadOnly
// sur chemin inexistant) et pollue les cycles de sync à chaque tick sans jamais
// pouvoir aboutir. Les profils AuthOnly existent uniquement pour fournir des
// refresh tokens au pool ; ils restent visibles des chemins AUTH (pool discovery,
// worldenrich) mais jamais des chemins SYNC.
//
// NE PAS l'appliquer aux chemins UI/LECTURE (bootstrap, liste /players,
// résolution d'un joueur pour servir une page) : un titre en pause doit y rester
// VISIBLE, sinon réactivation impossible (404 ErrPlayerNotFound) et disparition
// des réglages. Les profils AuthOnly y ont leur propre filtre dédié
// (excludeAuthOnly côté BootstrapService), à ne pas confondre avec celui-ci.
func SyncablePlayers(players []PlayerSummary) []PlayerSummary {
	out := make([]PlayerSummary, 0, len(players))
	for _, p := range players {
		if p.SyncEnabled && !p.AuthOnly {
			out = append(out, p)
		}
	}
	return out
}

// HaloIdentitySummary représente l'identité Halo résolue côté backend.
type HaloIdentitySummary struct {
	Gamertag string `json:"gamertag"`
	XUID     string `json:"xuid"`
}

// TitleSummary résume un titre supporté pour le frontend.
type TitleSummary struct {
	Slug         string   `json:"slug"`
	Name         string   `json:"name"`
	IconURL      string   `json:"icon_url,omitempty"`
	Status       string   `json:"status" enum:"active,coming_soon,archived"`
	Capabilities []string `json:"capabilities"`
	IsDefault    bool     `json:"is_default"`
	// EffectiveHpToKill : PV effectifs pour tuer un joueur (baseline rendement/
	// résistance), title-spécifique (229 Infinite, 115 Halo 5). Permet au front de
	// rendre le copy d'aide combat title-aware sans dupliquer la constante.
	EffectiveHpToKill float64 `json:"effective_hp_to_kill"`
	// OffensiveConversionP80 : frontière élite (80e percentile) du rendement OC du
	// titre, repère de normalisation des barres/radars de rendement (0.90 Infinite,
	// 1.264 Halo 5). Permet au front de normaliser les barres OC sur la bonne échelle.
	OffensiveConversionP80 float64 `json:"offensive_conversion_p80"`
	// DefensiveResistanceP80 : frontière élite (80e percentile) de la résistance DR du
	// titre (dégâts_subis / (PV × morts)), pendant défensif d'OffensiveConversionP80
	// (1.65 Infinite). Permet au front de tracer l'écart à la frontière élite sans
	// dupliquer la constante. Un titre sans damage_taken sert le défaut, non consommé
	// (ProvidesDamageTaken=false → les surfaces de résistance sont neutralisées).
	DefensiveResistanceP80 float64 `json:"defensive_resistance_p80"`
	// ProvidesDamageTaken : false si l'API du titre ne fournit PAS damage_taken
	// (Halo 5 — carnage cryptum sans dégâts subis). Le front NEUTRALISE alors la
	// Résistance défensive (N/A) au lieu d'afficher 0 (trompeur : « résistance
	// nulle »). Défaut true (Infinite, byte-identique).
	ProvidesDamageTaken bool `json:"provides_damage_taken" doc:"false si l'API du titre ne fournit pas damage_taken (Halo 5) : le front neutralise la Résistance défensive (N/A) au lieu d'afficher 0."`
	// ProvidesTeamMMR : false si l'API du titre ne fournit PAS de MMR d'équipe/
	// adverse par match (Halo 5). Le front MASQUE alors la colonne MMR du tableau
	// Escouade (et d'Explorer) au lieu d'afficher 0 (trompeur). Défaut true (Infinite).
	ProvidesTeamMMR bool `json:"provides_team_mmr" doc:"false si l'API du titre ne fournit pas de MMR d'équipe/adverse par match (Halo 5) : le front masque la colonne MMR au lieu d'afficher 0."`
	// ProvidesMaxKillingSpree : true si le titre SUPPORTE la « folie meurtrière max »
	// par match — soit via sa valeur native (Infinite), soit en la CALCULANT depuis ses
	// events kill/death horodatés (Halo 5, dérivé de la capability events-timeline). La
	// série n'est MASQUÉE que pour un titre sans events horodatés (false). Défaut true.
	ProvidesMaxKillingSpree bool `json:"provides_max_killing_spree" doc:"true si le titre fournit la folie meurtrière max par match (native ou calculée via events horodatés). Front masque la série si false."`
}

// BootstrapResponse est la réponse de GET /api/v1/bootstrap.
// Contient tout ce dont le shell React a besoin pour s'initialiser.
type BootstrapResponse struct {
	SetupRequired    bool            `json:"setup_required"`
	AuthState        string          `json:"auth_state" enum:"missing,partial,ready"`
	SetupState       string          `json:"setup_state" enum:"no_halo_link,halo_linked_no_profile,profile_ready_no_sync,ready"`
	CurrentPlayer    *PlayerSummary  `json:"current_player"`
	AvailablePlayers []PlayerSummary `json:"available_players"`
	// WritablePlayerSlugs : les profils de available_players sur lesquels la session
	// peut ÉCRIRE (les siens, tous pour un admin ; tous quand la propriété n'est pas
	// appliquée). Un profil d'ami, lisible par appartenance à un groupe, n'y figure
	// pas : le front masque ses actions d'écriture (ADR 0029, accès famille en lecture
	// seule).
	WritablePlayerSlugs []string             `json:"writable_player_slugs" doc:"Profils de available_players sur lesquels la session peut écrire."`
	CurrentTitleSlug    string               `json:"current_title_slug" doc:"Sprint 44 : slug du titre courant de la session."`
	AvailableTitles     []TitleSummary       `json:"available_titles" doc:"Sprint 44 : titres disponibles (title switcher) : active + coming_soon."`
	Locale              string               `json:"locale" default:"fr"`
	HintsVisibleDefault bool                 `json:"hints_visible_default" default:"true"`
	FeatureFlags        FeatureFlags         `json:"feature_flags"`
	Capabilities        CapabilityMap        `json:"capabilities"`
	SettingsExcerpt     SettingsExcerpt      `json:"settings_excerpt"`
	LinkedHaloIdentity  *HaloIdentitySummary `json:"linked_halo_identity,omitempty"`
	// Sprint 54 B : privacy du compte courant (chargée en parallèle).
	Privacy *MatchPrivacyInfo `json:"privacy,omitempty" doc:"Sprint 54-B : informations de confidentialité des matchs du joueur actif."`
	// Auth locale
	AuthMode         string `json:"auth_mode" enum:"none,password,xbox"`
	RegistrationMode string `json:"registration_mode" enum:"invite,open,closed"`
	// InstanceLocked : instance fermée (aucune nouvelle identité/BDD). Le frontend
	// l'utilise pour afficher un bandeau « inscriptions fermées » et désactiver les
	// CTA de création. Verrou effectif = env (LEVELUP_INSTANCE_LOCKED) OU app_settings.
	InstanceLocked bool `json:"instance_locked"`
	// ReauthRequired : true si le refresh_token Microsoft du joueur courant est mort
	// (refresh silencieux définitivement KO). Le front affiche une bannière
	// « reconnecte ton compte Xbox ». Remis à false après une ré-auth réussie.
	ReauthRequired bool `json:"reauth_required"`
	// OwnHaloXUID : le xuid du compte CONNECTÉ (celui que `reauth_required` concerne), vide sans identité
	// propre. Le front s'en sert pour ne dire « reconnecte-toi » que sur le profil de ce compte : le jeton
	// mort d'un admin ne dit rien de la synchronisation du joueur qu'il consulte.
	OwnHaloXUID string `json:"own_halo_xuid,omitempty" doc:"xuid du compte connecté, celui que reauth_required concerne."`
	// PoolSharing : où en est le user connecté sur la mise en commun de son jeton avec le
	// pool qui sert la synchro des autres joueurs. « undecided » déclenche la question au
	// front ; « unavailable » = pas de jeton (compte password sans Xbox) ou pas de résolveur.
	PoolSharing string `json:"pool_sharing" enum:"granted,declined,undecided,unavailable"`
	// HasPassword : l'utilisateur connecté a défini un mot de passe (opt-in PR-C).
	// Le front l'utilise pour proposer « définir » vs « changer » et masquer la
	// proposition en onboarding une fois faite.
	HasPassword bool `json:"has_password"`
	// IsAdmin : la main d'administration. Vrai pour le compte administrateur d'une instance à comptes, et
	// pour l'unique utilisateur d'une instance sans comptes (config.AppConfig.LocalUserIsAdmin, même règle
	// que middleware.RequireAdmin) ; la démo ne le donne pas d'office.
	IsAdmin         bool    `json:"is_admin"`
	CurrentUsername *string `json:"current_username"`
	FirstLaunch     bool    `json:"first_launch"`
	// PR 4 — Authorization Code Flow disponible (true si cfg.OAuthRedirectURI configuré).
	// Le frontend affiche un bouton "SSO redirect" en plus du Device Code si true.
	OAuthCodeFlowEnabled bool `json:"oauth_code_flow_enabled"`
	// DemoMode : instance démo publique. Le frontend l'utilise pour figer les
	// settings (read-only, sauf langue/accessibilité) et basculer le changement de
	// langue en client-side (le PATCH /settings est refusé en démo).
	DemoMode bool `json:"demo_mode"`
	// AppInfo : version et dossier des données de l'application, servis seulement quand l'instance
	// adopte le chrome d'application de bureau (capacité can_use_compact_chrome) ; absent sinon.
	AppInfo *AppInfo `json:"app_info,omitempty" doc:"Version de l'application et racine des données, pour la fenêtre À propos (chrome de bureau seulement)."`
	// MediaH264Missing : le ffmpeg de l'instance n'a aucun encodeur H.264 utilisable (une édition Windows N
	// sans Media Foundation, par exemple) : les clips que le navigateur ne lit pas tels quels ne se
	// transcodent pas. Sondé une fois au démarrage (MediaToolingStatus.H264EncoderMissing).
	MediaH264Missing bool `json:"media_h264_missing,omitempty" doc:"Aucun encodeur H.264 utilisable : le transcodage vidéo des clips est refusé."`
}

// AppInfo : ce que la fenêtre « À propos » de l'application de bureau montre de l'installation.
type AppInfo struct {
	Version  string `json:"version" doc:"Version de l'application (celle du serveur)."`
	DataRoot string `json:"data_root" doc:"Dossier des données de l'utilisateur (bases, jetons, archive des films)."`
}

// PlayersListResponse est la réponse de GET /api/v1/players.
type PlayersListResponse struct {
	Items             []PlayerSummary `json:"items"`
	DefaultPlayerSlug *string         `json:"default_player_slug"`
}

// États de la mise en commun du jeton d'un joueur (BootstrapResponse.PoolSharing).
const (
	PoolSharingGranted     = "granted"
	PoolSharingDeclined    = "declined"
	PoolSharingUndecided   = "undecided"
	PoolSharingUnavailable = "unavailable" // pas de jeton : rien à mettre en commun
)
