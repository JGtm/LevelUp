// Package persist — batch.go : structs représentant un batch atomique à
// persister (1 match complet par convention §6.bis du design).

package persist

import (
	"time"

	"levelup/go-api/internal/domain"
)

// DBTarget identifie la DB cible d'un sous-batch. Permet au BatchQueue de
// router vers le bon worker.
type DBTarget string

const (
	// TargetShared : shared_matches_v2.duckdb (registry, participants, medals,
	// events, weapon_kills, killer_victim, xuid_aliases).
	TargetShared DBTarget = "shared"

	// TargetPlayer : stats.duckdb d'UN joueur (enrichments, skill_rank,
	// citations, awards, career_progression, sessions).
	TargetPlayer DBTarget = "player"

	// TargetPVE : shared_pve.duckdb (Firefight stats).
	TargetPVE DBTarget = "pve"

	// TargetMetadata : metadata.duckdb (rare en sync, ex. mode_name_tr update).
	TargetMetadata DBTarget = "metadata"
)

// MatchBatch est l'unité atomique de persistance — 1 match complet
// (data API + tous les enrichments locaux computed). Cf. §6.bis du design.
//
// Property critique : si un MatchBatch est persisté, le match est
// entièrement complet (pas d'état partiel). Si crash mid-persist, la
// transaction rollback préserve l'atomicité.
//
// Sérialisable JSON pour le WAL (durabilité crash).
type MatchBatch struct {
	// Métadonnées identifiant le batch et son origine.
	BatchID   string    `json:"batch_id"`   // UUID v4 généré par BatchBuilder
	TitleSlug string    `json:"title_slug"` // ex. "halo_infinite" (multi-titres ready)
	Player    string    `json:"player"`     // gamertag (route vers le bon player DB)
	XUID      string    `json:"xuid"`
	CreatedAt time.Time `json:"created_at"`
	Source    string    `json:"source"` // "sync_delta", "backfill_cli", "manual_recompute", etc.

	// Données pour shared_matches_v2.duckdb.
	Shared SharedBatch `json:"shared"`

	// Données pour stats.duckdb du joueur (Player).
	PlayerData PlayerBatch `json:"player_data"`

	// Données pour shared_pve.duckdb (nil si match non-Firefight).
	PVE *PVEBatch `json:"pve,omitempty"`

	// Données pour metadata.duckdb (rare, nil si pas d'update mappings).
	Metadata *MetadataBatch `json:"metadata,omitempty"`

	// Kickoff : le coup d'envoi résolu du match, que SharedPersister compte quand il insère réellement la
	// ligne du registre (OnMatchInserted). Nil : rien à compter.
	Kickoff *domain.KickoffObservation `json:"kickoff,omitempty"`
}

// SharedBatch contient les écritures pour shared_matches_v2.duckdb
// liées à 1 match.
type SharedBatch struct {
	// Match : la row registry du match (1 seule).
	// Nil si on ne crée pas de nouveau match (cas rare : recompute pur).
	Match *domain.MatchRegistryRow `json:"match,omitempty"`

	// Participants : les 10-16 participants du match (1 par joueur).
	Participants []domain.MatchParticipantRow `json:"participants,omitempty"`

	// Medals : médailles gagnées par tous les participants du match.
	Medals []domain.MedalRow `json:"medals,omitempty"`

	// HighlightEvents : events depuis le film (kill, death, etc.).
	HighlightEvents []HighlightEventInsert `json:"highlight_events,omitempty"`

	// WeaponKills : attributions kills par arme depuis le film.
	WeaponKills []WeaponKillInsert `json:"weapon_kills,omitempty"`

	// WeaponAccuracy : tirs par arme agrégés par (match, joueur, arme) — précision
	// par arme reconstruite des events WeaponDrop (Halo 5 ; carnage WeaponStats vide).
	WeaponAccuracy []WeaponAccuracyInsert `json:"weapon_accuracy,omitempty"`

	// KillerVictim : agrégats killer→victim pour le match.
	KillerVictim []KillerVictimInsert `json:"killer_victim,omitempty"`

	// KillPositions : positions monde tueur/victime par kill (Halo 5 natif,
	// Infinite plus tard). Jointes au kill par (match_id, killer_xuid, time_ms).
	//
	// Table cible `kill_positions` : append-only, UNE PASSE par match — la vue
	// `kill_positions_latest` (lecture obligatoire, ADR 0026) ne rend que la
	// DERNIÈRE PASSE ENTIÈRE. Le `decode_pass` n'est pas porté par le batch : il
	// est tiré à l'écriture (persist.persistKillPositionsPass), comme pour
	// `kill_openings` et `match_kill_events`.
	KillPositions []KillPositionInsert `json:"kill_positions,omitempty"`

	// XUIDAliases : nouveaux mappings xuid→gamertag observés dans le match.
	XUIDAliases []XUIDAliasInsert `json:"xuid_aliases,omitempty"`

	// Commendations : commendations NATIVES progressées sur le match (Halo 5
	// natif, AXE B). 1 row par (xuid, commendation_id) avec le compte gagné CE
	// match. Vide pour les titres sans commendations natives (Infinite).
	Commendations []CommendationInsert `json:"commendations,omitempty"`

	// MatchCSRs : CSR de tous les participants d'un match ranked (lobby
	// context pour match view / compare). Vide pour les matchs non-ranked.
	MatchCSRs []MatchCSRInsert `json:"match_csrs,omitempty"`

	// ObjectiveStats : stats objectifs par joueur (CTF/Zones/Oddball). 1 row par
	// participant d'un match à objectif ; vide pour Slayer et les titres qui
	// n'exposent pas ces stats (Halo 5 = capability not_exposed).
	ObjectiveStats []ObjectiveStatsInsert `json:"objective_stats,omitempty"`

	// KillSource : le résultat d'UNE passe de décodage du film — 1 ligne par
	// mort, avec les DEUX vérités (crédit du kill-feed + source du dégât).
	// nil = aucun film décodé pour ce match (le cas courant : le film n'existe
	// pas encore au sync primaire, il arrive un cycle plus tard, et la passe
	// emprunte alors le chemin direct KillSourcePersister.PersistPass).
	//
	// Table cible `match_kill_events` : append-only, lecture par la vue
	// `match_kill_events_latest` UNIQUEMENT (ADR 0026). ⚠ NE PAS confondre avec
	// KillerVictim ci-dessus (table legacy `killer_victim_pairs`, conservée le
	// temps que ses 8 lecteurs migrent).
	KillSource *KillSourceBatch `json:"kill_source,omitempty"`

	// WeaponShots : la VENTILATION DES TIRS PAR ARME d'une passe de décodage du
	// film — grain match x joueur x arme, une seule mesure (le nombre de tirs
	// décodés). nil = aucun film décodé pour ce match.
	//
	// Table cible `match_weapon_shots` : append-only, lecture par la vue
	// `match_weapon_shots_latest` UNIQUEMENT (ADR 0026).
	//
	// ⚠ NE PAS confondre avec WeaponKills ci-dessus (grain KILL, question « avec
	// quoi ce kill a-t-il été fait »). Ici la question est « combien de tirs,
	// avec quelle arme » — aucun kill n'y entre.
	WeaponShots *WeaponShotsBatch `json:"weapon_shots,omitempty"`

	// BombStats : LES STATISTIQUES D'ASSAUT d'une passe de décodage du film — les cinq
	// mesures par joueur, plus les faits datés (armements, explosions). nil = aucun film
	// décodé pour ce match, ou match hors Assaut.
	//
	// Tables cibles : `match_bomb_stats` (append-only, lecture par la vue
	// `match_bomb_stats_latest` UNIQUEMENT — ADR 0026) et `match_objective_events` /
	// `match_objective_event_players` pour les faits datés.
	//
	// ⚠ L'API 343 ne publie AUCUNE statistique d'objectif pour l'Assaut : cette charge n'a
	// pas d'équivalent dans `ObjectiveStats` ci-dessus, et les deux ne se recouvrent jamais.
	BombStats *BombStatsBatch `json:"bomb_stats,omitempty"`

	// FlagGrabsNet : LES PRISES DE DRAPEAU BRUTES ET NETTES d'une passe de lecture
	// d'artefact — deux comptes par joueur, plus la fenêtre de jonglage sous laquelle ils
	// ont été calculés. nil = aucun artefact lisible pour ce match, match hors CTF, ou
	// titre qui ne déclare pas la fenêtre.
	//
	// Table cible `match_flag_grabs_net` : append-only, lecture par la vue
	// `match_flag_grabs_net_latest` UNIQUEMENT (ADR 0026).
	//
	// ⚠ NE PAS confondre avec `ObjectiveStats.flag_grabs` ci-dessus, qui vient de l'API et
	// compte CHAQUE ramassage, jonglage compris. Les deux coexistent sans se recouvrir :
	// l'API garde son compteur, le film porte la grandeur nette.
	FlagGrabsNet *FlagGrabsNetBatch `json:"flag_grabs_net,omitempty"`

	// PadTiers : LES PRISES DE SOCLE VENTILEES PAR NIVEAU D'ARME (base / terrain /
	// puissance / non classe / bonus), lues de l'artefact range et croisees a la reference
	// des emplacements de la carte. Meme regime que FlagGrabsNet : produite par l'etape
	// post-sync (`sync/replayartifacts/padtiers.go`), jamais au sync primaire — le film
	// arrive un cycle plus tard.
	//
	// Table cible `match_pad_pickups_by_tier` : append-only, lecture par la vue
	// `match_pad_pickups_by_tier_latest` UNIQUEMENT (ADR 0026).
	PadTiers *PadTiersBatch `json:"pad_tiers,omitempty"`

	// VehicleTakes : LA RESSOURCE VEHICULES de l'Emprise (prises, temps a bord, frags apparies
	// par camp, joueur et famille de vehicule), lue de l'artefact range. Meme regime que
	// PadTiers : produite par l'etape post-sync (`sync/replayartifacts/vehicletakes.go`), jamais
	// au sync primaire.
	//
	// Table cible `match_vehicle_takes` : append-only, lecture par la vue
	// `match_vehicle_takes_latest` UNIQUEMENT (ADR 0026).
	VehicleTakes *VehicleTakesBatch `json:"vehicle_takes,omitempty"`

	// LeadShare : LA MAINMISE (temps en tete du score par camp, retournements), calculee de la
	// courbe de score de l'artefact range. Meme regime que VehicleTakes : produite par l'etape
	// post-sync (`sync/replayartifacts/leadshare.go`), jamais au sync primaire.
	//
	// Table cible `match_lead_share` : append-only, lecture par la vue `match_lead_share_latest`
	// UNIQUEMENT (ADR 0026).
	LeadShare *LeadShareBatch `json:"lead_share,omitempty"`

	// RoleTimeline : LES RÔLES MVP ET LVP DANS LE TEMPS (rôle de chaque tranche de 30 s, temps passé
	// par chaque joueur dans chaque rôle), calculés de l artefact rangé et du tableau final. Même
	// régime que LeadShare : produits par l étape post-sync (`sync/replayartifacts/roles.go`).
	//
	// Table cible `match_role_timeline` : append-only, lecture par la vue
	// `match_role_timeline_latest` UNIQUEMENT (ADR 0026).
	RoleTimeline *RoleTimelineBatch `json:"role_timeline,omitempty"`

	// WeaponAccuracy : LA PRECISION PAR ARME lue du film (tirs, touches et part approximative par
	// joueur et arme), tiree de `shotStats[].weapons[]` de l artefact range. Meme regime que
	// RoleTimeline : produite par l etape post-sync (`sync/replayartifacts/weaponaccuracy.go`), jamais
	// au sync primaire.
	//
	// Table cible `match_weapon_accuracy` : append-only, lecture par la vue
	// `match_weapon_accuracy_latest` UNIQUEMENT (ADR 0026).
	//
	// ⚠ NE PAS confondre avec `WeaponAccuracy` de Halo 5 ci-dessus (table native `weapon_accuracy`,
	// comptes entiers), ni avec `WeaponShots` (tirs bruts du decodage, sans touche).
	FilmWeaponAccuracy *WeaponAccuracyBatch `json:"film_weapon_accuracy,omitempty"`
}

// PlayerBatch contient les écritures pour stats.duckdb (du joueur Player).
type PlayerBatch struct {
	// Enrichment : 1 row complète pour ce match (tous les enrichments
	// computed dans le même struct — performance, dominance, engagement,
	// session, is_with_friends, etc.).
	Enrichment *EnrichmentRow `json:"enrichment,omitempty"`

	// SkillRank : rating LUSR ou CSR pour ce match (1 row, PK=match_id).
	SkillRank *SkillRankInsert `json:"skill_rank,omitempty"`

	// Citations : citations gagnées pour ce match.
	Citations []CitationInsert `json:"citations,omitempty"`

	// PersonalScoreAwards : awards PersonalScore API pour ce match.
	PersonalScoreAwards []PersonalScoreAwardInsert `json:"personal_score_awards,omitempty"`

	// CareerProgression : snapshot rang post-match (nil si rang inchangé).
	CareerProgression *CareerProgressionInsert `json:"career_progression,omitempty"`

	// Session : assignation session pour ce match (1 row).
	Session *SessionInsert `json:"session,omitempty"`
}

// PVEBatch — Firefight stats (1 match Firefight). Une row par participant
// (PK shared_pve.pve_match_stats = (match_id, xuid)). Le sync collecte tous
// les participants présents dans le payload Halo, pas seulement le joueur sync.
type PVEBatch struct {
	Stats []PVEMatchStatsInsert `json:"stats,omitempty"`
}

// MetadataBatch — rare en sync, ex. nouvelles traductions mode/playlist.
type MetadataBatch struct {
	ModeNameTranslations []ModeNameTranslationInsert `json:"mode_name_translations,omitempty"`
	// (extensible : autres updates metadata)
}
