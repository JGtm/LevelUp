package wire

// replay3d_prep.go — les dépendances de la préparation du rejeu 3D tirées du registre de services : le match lu au
// registre, le premier morceau du film lu à l'archive des films (le lecteur d'archive existant), les causes des
// frags rangées depuis les faits, la porte du mode jeu de la régénération 2D, l'espace libre du disque, et le
// branchement de la synchronisation. Aucun SQL ici : les lectures passent par les dépôts de platform/duckdb.

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/platform/diskfree"
	"levelup/go-api/internal/platform/duckdb"
	"levelup/go-api/internal/platform/gameproc"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/replayartifact"
	"levelup/go-api/internal/replaybuild"
	"levelup/go-api/internal/scene3d"
	"levelup/go-api/internal/service"
	"levelup/go-api/internal/service/replay3d"
	"levelup/go-api/internal/sync/replayartifacts"

	"github.com/JGtm/halo-infinite-film-decoder/filmcache"
)

// premierMorceauDuFilm est le numéro du morceau que la scène lit pour nommer la carte du match.
const premierMorceauDuFilm = 0

// ConfigureReplay3D branche la préparation du rejeu 3D sur le registre. titleSupports dit si un titre porte la
// capacité `film.replay_3d`. Sans service attaché, ne fait rien. À appeler avant l'ouverture de la scène.
func (r *ServiceRegistry) ConfigureReplay3D(titleSupports func(titleSlug string) bool) {
	if r.replay3D == nil {
		return
	}
	r.replay3D.WithPrep(replay3d.PrepConfig{
		TitleSupports:    titleSupports,
		MatchInfo:        r.replay3DMatchInfo,
		ReadChunk0:       r.replay3DChunk0,
		EnsureKillCauses: r.replay3DKillCauses,
		HeavyAllowed:     gameproc.Default().HeavyWorkAllowed,
		FreeBytes:        freeBytesOf,
		SameMap:          replay3DSameMap{reg: r},
	})
}

// replay3DMatchInfo lit le match au registre de la base partagée du titre : identité complète, nom de carte brut,
// fin du match, mode, présence du rejeu 2D. Le match inconnu ou ambigu rend Known faux.
func (r *ServiceRegistry) replay3DMatchInfo(ctx context.Context, titleSlug, matchID string) (port.Replay3DMatchInfo, error) {
	hit, endedAt, err := (&replayMatchProbe{reg: r}).registryMatch(ctx, titleSlug, matchID)
	if err != nil || hit == nil {
		return port.Replay3DMatchInfo{}, err
	}
	maps, modes := r.replay3DDisplayLabels(ctx, titleSlug, *hit)
	return port.Replay3DMatchInfo{
		Known: true, FullID: hit.ID, MapName: hit.RawMapName, MapID: hit.MapID, MapLabels: maps, ModeLabels: modes, EndedAt: endedAt, UnmanagedMode: hit.UnmanagedMode,
		ArtifactPresent: replayartifact.Exists(r.cfg.PathResolver().ReplayArtifactPath(titleSlug, hit.ID)),
	}, nil
}

// replay3DDisplayLabels rend les libellés d'affichage de la carte et du mode du match, par langue (ReplayRegistryRepo.
// DisplayLabels) : la page des tâches les choisit par la langue de la requête. Une base illisible est journalisée et
// laisse la carte et le mode sans libellé : la ligne s'affiche avec l'identifiant court du match.
func (r *ServiceRegistry) replay3DDisplayLabels(ctx context.Context, titleSlug string, hit port.ReplayRegistryMatch) (maps, modes i18n.Text) {
	h, err := r.dataQualityHandles(ctx, titleSlug)
	if err != nil {
		slog.WarnContext(ctx, "replay3d: libellés de la carte et du mode illisibles", "title_slug", titleSlug, "match_id", hit.ID, "err", err)
		return nil, nil
	}
	defer h.Close()
	return duckdb.NewReplayRegistryRepo(h.Shared, h.Meta).DisplayLabels(ctx, hit)
}

// replay3DChunk0 lit le premier morceau du film à l'archive des films et le rend décompressé (il est rangé en
// zstd, en zlib ou brut). Un film absent de l'archive est [domain.ErrReplay3DFilmMissing].
func (r *ServiceRegistry) replay3DChunk0(_ string, matchID string) ([]byte, error) {
	raw, err := filmcache.LireChunk(r.cfg.PathResolver().FilmArchiveDir(), title.FilmShortMatchID(matchID), premierMorceauDuFilm)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, domain.ErrReplay3DFilmMissing
	}
	if err != nil {
		return nil, fmt.Errorf("premier morceau du film: %w", err)
	}
	out, err := filmcache.OctetsLogiquesStricts(raw)
	if err != nil {
		return nil, fmt.Errorf("premier morceau du film illisible: %w", err)
	}
	return out, nil
}

// replay3DKillCauses range les causes des frags d'un rejeu déjà généré qui n'en a pas, depuis ses faits rangés :
// ni film lu, ni artefact régénéré. Sans faits frais, les causes se rangeront à la prochaine cuisson du rejeu.
func (r *ServiceRegistry) replay3DKillCauses(ctx context.Context, titleSlug, matchID string) error {
	h, err := r.dataQualityHandles(ctx, titleSlug)
	if err != nil {
		return err
	}
	fullID, names, err := replayMatchIdentity(ctx, duckdb.NewReplayRegistryRepo(h.Shared, h.Meta), matchID)
	h.Close()
	if err != nil {
		return err
	}
	_, err = replaybuild.RangerLesCausesDepuisLesFaits(ctx, r.cfg.Roots().Resources, titleSlug, fullID, names,
		scene3d.NewKillCauseSource())
	if errors.Is(err, replaybuild.ErrCausesSansFaits) {
		return nil
	}
	return err
}

// freeBytesOf rend l'espace libre du volume qui porte le chemin.
func freeBytesOf(path string) (int64, error) {
	free, _, err := diskfree.Free(path)
	if err != nil {
		return 0, fmt.Errorf("espace libre de %s: %w", path, err)
	}
	return int64(min(free, uint64(1<<62))), nil //nolint:gosec // borné
}

// connectReplay3DSync branche la préparation automatique sur la synchronisation : les matchs qu'un cycle vient
// d'insérer se mettent en file de la scène ; débrancher à la fermeture.
func (r *ServiceRegistry) connectReplay3DSync() {
	svc := r.replay3D
	replayartifacts.SetNotifieurMatchsEnregistres(func(ctx context.Context, titleSlug, xuid string, matchIDs []string) {
		if xuid == "" {
			return
		}
		svc.EnqueueAuto(ctx, titleSlug, xuid, matchIDs)
	})
}

func disconnectReplay3DSync() { replayartifacts.SetNotifieurMatchsEnregistres(nil) }

// ReplayFullDocument rend le service du document complet du rejeu pour le joueur de la page : le document stocké
// que la scène 3D lit, avec les résolutions du titre du document 2D (mêmes catalogues de libellés, même traduction
// des sources de dégât) et les causes des frags (route réservée au bureau).
func (r *ServiceRegistry) ReplayFullDocument(ctx context.Context, slug string) (port.ReplayFullDocument, error) {
	pdb, err := r.resolve(ctx, slug)
	if err != nil {
		return nil, err
	}
	maps := duckdb.NewReplayMapRepo(pdb.SharedReadDB(), pdb.Metadata)
	var icons port.KillSourceIconResolver
	if a := r.assetURLFor(pdb.TitleSlug); a != nil {
		icons = a
	}
	return service.NewReplayFullDocumentService(pdb.TitleSlug, r.cfg.Roots().Resources, maps, r.replayLabels(),
		service.WithReplayKillSourceIcons(icons)), nil
}
