package wire

// replay3d_same_map.go — la lecture du registre que la préparation 3D de fond demande : la carte de chaque match, et les
// matchs d'une carte joués par les joueurs suivis du titre dont le rejeu 2D est rangé. Aucun SQL ici : la lecture passe
// par le dépôt de platform/duckdb, sur la base partagée du titre en lecture (fournisseur B-swap) ; rien ne s'écrit.

import (
	"context"
	"fmt"
	"slices"
	"time"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/platform/duckdb"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/replayartifact"
)

// replay3DSameMap implémente [port.Replay3DSameMapSource] sur le registre de services.
type replay3DSameMap struct{ reg *ServiceRegistry }

var _ port.Replay3DSameMapSource = replay3DSameMap{}

// MapIDs rend la carte (identifiant du registre) de chaque match de matchIDs que le registre nomme.
func (s replay3DSameMap) MapIDs(ctx context.Context, titleSlug string, matchIDs []string) (map[string]string, error) {
	db, release, err := s.reg.titleBases().ReadShared(ctx, titleSlug)
	if err != nil {
		return nil, fmt.Errorf("base partagée de %s: %w", titleSlug, err)
	}
	defer release()
	return duckdb.NewReplaySameMapRepo(db).MapIDs(ctx, matchIDs)
}

// MatchesOnMap rend les matchs de la carte des trente derniers jours joués par un joueur suivi (sync actif, hors profil
// réservé aux jetons), dont le rejeu 2D est rangé : sans lui la 3D n'a rien à lire.
func (s replay3DSameMap) MatchesOnMap(ctx context.Context, titleSlug, mapID string, now time.Time) ([]port.Replay3DMapMatch, error) {
	players, err := s.reg.cfg.LoadPlayers(titleSlug)
	if err != nil {
		return nil, fmt.Errorf("joueurs suivis de %s: %w", titleSlug, err)
	}
	xuids := followedXUIDs(players)
	if len(xuids) == 0 {
		return nil, nil
	}
	db, release, err := s.reg.titleBases().ReadShared(ctx, titleSlug)
	if err != nil {
		return nil, fmt.Errorf("base partagée de %s: %w", titleSlug, err)
	}
	rows, err := duckdb.NewReplaySameMapRepo(db).MatchesOnMap(ctx, titleSlug, mapID, xuids, now)
	release() // la base partagée se rend avant de toucher au disque : un lecteur en vol retarde une prise d'écriture
	if err != nil {
		return nil, err
	}
	paths := s.reg.cfg.PathResolver()
	out := make([]port.Replay3DMapMatch, 0, len(rows))
	for _, r := range rows {
		if replayartifact.Exists(paths.ReplayArtifactPath(titleSlug, r.MatchID)) {
			out = append(out, port.Replay3DMapMatch{MatchID: r.MatchID, XUID: r.XUID, EndedAt: r.EndedAt})
		}
	}
	return out, nil
}

// followedXUIDs rend les xuids, sans doublon ni vide, des joueurs suivis dont le sync est actif : le filtre canonique des
// chemins de fond ([domain.SyncablePlayers]).
func followedXUIDs(players []domain.PlayerSummary) []string {
	var out []string
	for _, p := range domain.SyncablePlayers(players) {
		if p.XUID != "" && !slices.Contains(out, p.XUID) {
			out = append(out, p.XUID)
		}
	}
	return out
}
