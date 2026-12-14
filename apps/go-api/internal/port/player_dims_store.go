package port

// player_dims_store.go — les lectures du profil par dimensions (Ascension) : les matchs du joueur, les
// valeurs par match du joueur ET des autres joueurs de ces matchs (une famille de source par lecture), et la
// note LUSR bornée à la fenêtre. Un magasin est lié à UN joueur ; le service qui l'orchestre ne connaît
// aucun type SQL.

import (
	"context"
	"time"

	"levelup/go-api/internal/analysis"
	"levelup/go-api/internal/analysis/narrative"
	"levelup/go-api/internal/analysis/playerdims"
	"levelup/go-api/internal/games/canonical"
)

// DimFamily désigne une famille de sources : une lecture, plusieurs mesures.
type DimFamily string

// Familles de sources du profil par dimensions.
const (
	// DimFamilyScoreboard : tableau des scores (match_participants et médailles de frag parfait).
	DimFamilyScoreboard DimFamily = "scoreboard"
	// DimFamilyWeaponAccuracy : précision par arme lue du film, lignes suffisantes seulement.
	DimFamilyWeaponAccuracy DimFamily = "weapon_accuracy"
	// DimFamilyUsage : usages du film (boucliers, vengeances, bonus, équipement).
	DimFamilyUsage DimFamily = "usage"
	// DimFamilyPlacement : placement des vies et isolement des morts.
	DimFamilyPlacement DimFamily = "placement"
	// DimFamilyWeaponTiers : prises de socle par niveau d'arme.
	DimFamilyWeaponTiers DimFamily = "weapon_tiers"
	// DimFamilyAssists : frags préparés par un coéquipier (appuis nommés par le film).
	DimFamilyAssists DimFamily = "assists"
	// DimFamilyKillDistances : distance médiane des frags et des morts, frags mesurés seulement.
	DimFamilyKillDistances DimFamily = "kill_distances"
	// DimFamilyOutnumbered : part des morts en infériorité numérique (vies et voisinage des morts du film).
	DimFamilyOutnumbered DimFamily = "outnumbered"
	// DimFamilyRoles : rôles dans le temps (meilleur joueur).
	DimFamilyRoles DimFamily = "roles"
	// DimFamilyFlagGrabs : prises nettes de drapeau.
	DimFamilyFlagGrabs DimFamily = "flag_grabs"
)

// DimRead désigne ce qu'une lecture de famille porte : le joueur, et les matchs de la fenêtre. Les
// observations rendues couvrent tous les joueurs humains de ces matchs.
type DimRead struct {
	XUID     string
	MatchIDs []string
}

// PlayerDimsStore lit tout ce que le service du profil par dimensions assemble.
type PlayerDimsStore interface {
	// TitleSlug rend le titre des bases du joueur.
	TitleSlug() string

	// PlayerMatches rend les matchs du joueur entre since et until (Campagne exclue), dans un ordre
	// quelconque, avec leur instant de début canonique.
	PlayerMatches(ctx context.Context, xuid string, since, until time.Time) ([]playerdims.MatchRef, error)
	// FilmMatchIDs rend, parmi les matchs donnés, ceux dont le film est lu (résumé d'usage rangé).
	FilmMatchIDs(ctx context.Context, matchIDs []string) ([]string, error)
	// Observations rend les valeurs par match des mesures d'une famille, pour le joueur et pour les autres
	// joueurs humains des matchs. Un match où une mesure n'est pas lue n'a pas d'observation. Une famille
	// dont la table est absente rend games.ErrCapabilityNotSupported.
	Observations(ctx context.Context, family DimFamily, read DimRead) ([]playerdims.Observation, error)
	// ObjectiveTeamRows rend, par match, les lignes d'objectif de tous les participants.
	ObjectiveTeamRows(ctx context.Context, matchIDs []string) (map[string][]narrative.ObjectiveTeamRow, error)
	// KillDeathEvents rend les événements de frag et de mort des matchs donnés, tous joueurs.
	KillDeathEvents(ctx context.Context, matchIDs []string) ([]canonical.HighlightEvent, error)

	// PlayerWeaponKills rend les frags du joueur dont la distance est mesurée, avec l'arme de chaque frag (côté
	// tueur seulement), sur les matchs de la lecture. Une arme hors registre n'a pas de ligne. Un titre sans
	// positions par frag rend games.ErrCapabilityNotSupported ; sans classificateur d'armes, aucune ligne.
	PlayerWeaponKills(ctx context.Context, read DimRead) ([]analysis.MeasuredKill, error)
	// WeaponLabels rend le nom de chaque clé d'arme connue du référentiel du titre, dans toutes les langues.
	WeaponLabels(ctx context.Context, weaponKeys []string) (map[string]WeaponLabel, error)

	// RankedPlaylistCSR rend le CSR courant du joueur dans la playlist classée qu'il a le plus jouée parmi les
	// matchs donnés ; nil quand aucun de ces matchs n'est classé ou que le joueur n'a pas de CSR mesuré
	// dans cette playlist.
	RankedPlaylistCSR(ctx context.Context, matchIDs []string) (*RankedCSR, error)
	// LatestLUSR rend la dernière note LUSR et le nombre de matchs notés.
	LatestLUSR(ctx context.Context) (ProfileLUSR, error)
	// LUSRComponentsForMatches agrège les composantes LUSR des seuls matchs donnés, hors matchs exclus.
	// Contrairement à la lecture de tout l'historique (profilerepo.Repo.LUSRComponents), la lecture est bornée à la fenêtre du caller.
	LUSRComponentsForMatches(ctx context.Context, matchIDs []string) ([]ProfileComponentAggregate, error)
}

// RankedCSR est le CSR courant du joueur dans une playlist classée.
type RankedCSR struct {
	// PlaylistName est le nom de la playlist dans la langue du contexte, à défaut celui de l'API.
	PlaylistName string
	// Matches est le nombre de matchs classés du joueur dans cette playlist, sur les matchs demandés.
	Matches int
	Value   float64
	// Tier est le nom anglais du palier ("Gold") et SubTier son sous-palier (0 pour Onyx).
	Tier    string
	SubTier int
}
