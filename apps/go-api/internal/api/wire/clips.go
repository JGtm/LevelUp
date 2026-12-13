package wire

// clips.go — l'assemblage de la file des clips des temps forts (service/clips) : ce qu'elle demande au serveur (portes
// du poste, temps forts du match, scène 3D en haute définition, rangement dans la bibliothèque des médias), puis sa
// liaison au démarrage, appelée par cmd/server sous le profil desktop seulement.

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"levelup/go-api/internal/analysis/timeline"
	"levelup/go-api/internal/api/handlers"
	"levelup/go-api/internal/ctxkeys"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/games"
	"levelup/go-api/internal/notifications/native"
	"levelup/go-api/internal/ops"
	"levelup/go-api/internal/platform/diskfree"
	"levelup/go-api/internal/platform/duckdb"
	"levelup/go-api/internal/platform/gameproc"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/replayregen"
	"levelup/go-api/internal/service/clips"
	"levelup/go-api/internal/service/highlights"
	"levelup/go-api/internal/service/replay3d"
)

// ClipQueue rend la file des clips du processus : la même pour les routes et pour le démarrage. Elle reste non reliée
// (chaque appel rend domain.ErrClipUnavailable) tant que [ServiceRegistry.BindClips] n'a pas été appelée.
func (r *ServiceRegistry) ClipQueue() *clips.Service {
	r.clipsOnce.Do(func() { r.clips = clips.New() })
	return r.clips
}

// BindClips relie la file au serveur et reprend ce qui était en vol : ctx arrête sa surveillance, wg la fait attendre
// avant la fermeture des bases. syncRunning dit qu'un cycle de synchronisation tourne (nil : jamais).
func (r *ServiceRegistry) BindClips(ctx context.Context, wg *sync.WaitGroup, syncRunning func() bool) {
	q := r.ClipQueue()
	q.Bind(ctx, wg, r.clipsDeps(syncRunning))
	q.Resume()
}

// clipsDeps assemble les dépendances de la file.
func (r *ServiceRegistry) clipsDeps(syncRunning func() bool) clips.Deps {
	paths := r.cfg.PathResolver()
	return clips.Deps{
		Store:             clips.NewFileStore(paths.ClipQueuePath()),
		Media:             clipMedia{reg: r},
		Participated:      r.MatchParticipation,
		ResolveMoment:     r.clipMoment,
		MatchInfo:         r.clipMatchInfo,
		High:              r.clipHighState,
		HeavyAllowed:      gameproc.Default().HeavyWorkAllowed,
		SyncRunning:       syncRunning,
		ReplayRegenBusy:   replayregen.Default().Busy,
		Preparation3DBusy: r.preparation3DBusy,
		Scene3DStarting:   r.scene3DStarting,
		FreeBytes:         func() (int64, error) { return freeBytesAt(r.clipsDiskPath()) },
		Usage:             r.clipsUsage,
		TempDir:           r.clipsTempDir,
		MediaStored:       handlers.BumpMediaFeedVersion,
		RenderFinished:    func(ctx context.Context) { native.Default().Announce(ctx, native.KindClip) },
	}
}

// clipMoment rend le moment demandé depuis les temps forts du match : le joueur qu'il montre et ses bornes sur l'axe du
// rejeu. Un titre qui ne produit pas de temps forts rend games.ErrCapabilityNotSupported ; le moment d'un joueur qui
// n'est ni le joueur du clip ni l'un de ses amis rend domain.ErrClipMomentNotFound.
func (r *ServiceRegistry) clipMoment(ctx context.Context, titleSlug, playerSlug, matchID, momentID string) (clips.Moment, error) {
	reader := r.NewHighlights().Reader(titleSlug)
	if reader == nil {
		return clips.Moment{}, fmt.Errorf("temps forts du titre %q : %w", titleSlug, games.ErrCapabilityNotSupported)
	}
	file, err := reader.Get(ctx, matchID)
	if errors.Is(err, port.ErrHighlightsNotAvailable) {
		return clips.Moment{}, domain.ErrClipMomentNotFound
	}
	if err != nil {
		return clips.Moment{}, err
	}
	span, ok := highlights.FindMoment(file, momentID)
	if !ok {
		return clips.Moment{}, domain.ErrClipMomentNotFound
	}
	// Le moment d'un inconnu est refusé : seuls ceux du joueur et de ses amis se filment (même audience que la liste).
	pdb, err := r.resolve(ctxkeys.WithTitleSlug(ctx, titleSlug), playerSlug)
	if err != nil {
		return clips.Moment{}, fmt.Errorf("profil du clip: %w", err)
	}
	if !r.highlightsAudience(pdb).Allows(ctx, span.XUID) {
		slog.InfoContext(ctx, "clips: moment d'un joueur hors amis refusé", "match_id", matchID, "moment_id", momentID, "player", playerSlug)
		return clips.Moment{}, domain.ErrClipMomentNotFound
	}
	return clips.Moment{
		XUID: span.XUID, Kind: span.Kind, StartReplayMs: span.StartMs, EndReplayMs: span.EndMs, ActsMs: span.ActsMs, StartMatchMs: span.StartMatchMs,
	}, nil
}

// clipMatchInfo nomme le match d'un clip comme la file du rejeu 3D nomme le sien : la même lecture du registre
// ([ServiceRegistry.replay3DMatchInfo]). Un match que le registre ne connaît pas est une erreur : le clip s'affiche sans carte.
func (r *ServiceRegistry) clipMatchInfo(ctx context.Context, titleSlug, matchID string) (clips.MatchInfo, error) {
	info, err := r.replay3DMatchInfo(ctx, titleSlug, matchID)
	if err != nil {
		return clips.MatchInfo{}, err
	}
	return clipMatchOf(info)
}

// clipMatchOf retient d'un match lu au registre ce que la page des tâches montre d'un clip. Un match absent du registre
// n'a rien à montrer : erreur, pour que la lecture le journalise.
func clipMatchOf(info port.Replay3DMatchInfo) (clips.MatchInfo, error) {
	if !info.Known {
		return clips.MatchInfo{}, errMatchUnknown
	}
	return clips.MatchInfo{MapNames: info.MapLabels, ModeNames: info.ModeLabels, PlayedAt: info.EndedAt}, nil
}

// errMatchUnknown : le registre ne connaît pas le match (absent, ou préfixe ambigu).
var errMatchUnknown = errors.New("match absent du registre")

// clipHighState dit si la scène 3D du match d'un clip est prête en haute définition (D-11) et la demande à la façade
// quand elle manque. Une scène fermée, un match inconnu, un échec ou un refus faute de place valent « ne se prépare
// pas » : le clip échoue avec sa raison. La préparation en file ou en cours est attendue.
func (r *ServiceRegistry) clipHighState(ctx context.Context, cj domain.ClipJob) (clips.HighState, error) {
	if r.replay3D == nil {
		return clips.HighFailed, nil
	}
	pdb, err := r.resolve(ctxkeys.WithTitleSlug(ctx, cj.TitleSlug), cj.PlayerSlug)
	if err != nil {
		return clips.HighPending, fmt.Errorf("profil du clip: %w", err)
	}
	ref := port.Replay3DRef{TitleSlug: cj.TitleSlug, MatchID: cj.MatchID, XUID: pdb.XUID}
	st, err := r.replay3D.MatchState(ctx, ref)
	if err != nil {
		return highStateOfError(err)
	}
	switch st.High.State {
	case domain.Replay3DBuildReady:
		return clips.HighReady, nil
	case domain.Replay3DBuildQueued, domain.Replay3DBuildBuilding, domain.Replay3DBuildStarting:
		return clips.HighPending, nil
	case domain.Replay3DBuildAbsent, domain.Replay3DBuildOutdated:
		return r.requestHigh(ctx, ref, cj)
	}
	slog.WarnContext(ctx, "clips: scène haute définition indisponible", "id", cj.ID, "match_id", cj.MatchID, "state", st.High.State)
	return clips.HighFailed, nil
}

// requestHigh demande la préparation haute définition à la façade.
func (r *ServiceRegistry) requestHigh(ctx context.Context, ref port.Replay3DRef, cj domain.ClipJob) (clips.HighState, error) {
	st, err := r.replay3D.Prepare(ctx, ref, domain.Replay3DQualityHigh)
	if err != nil {
		return highStateOfError(err)
	}
	slog.InfoContext(ctx, "clips: préparation haute définition demandée", "id", cj.ID, "match_id", cj.MatchID, "state", st.High.State)
	switch st.High.State {
	case domain.Replay3DBuildQueued, domain.Replay3DBuildBuilding, domain.Replay3DBuildReady:
		return clips.HighPending, nil
	}
	return clips.HighFailed, nil
}

// highStateOfError classe l'erreur de la façade : une scène fermée ou un match refusé ne se préparent pas (échec du clip) ;
// toute autre erreur laisse le clip attendre (rendue à la file, qui la journalise).
func highStateOfError(err error) (clips.HighState, error) {
	if errors.Is(err, domain.ErrReplay3DUnavailable) || errors.Is(err, domain.ErrReplay3DUnknownMatch) || errors.Is(err, domain.ErrReplay3DNoReplay) {
		return clips.HighFailed, nil
	}
	return clips.HighPending, err
}

// preparation3DBusy dit qu'une construction 3D tourne : la file des clips ne rend rien pendant ce temps. Une demande qui
// attend dans la file de la préparation, ou son film absent, n'en est pas une.
func (r *ServiceRegistry) preparation3DBusy() bool {
	if r.replay3D == nil {
		return false
	}
	return r.replay3D.ConstructionRunning()
}

// scene3DStarting dit que la scène 3D voulue par le réglage n'a pas fini de s'ouvrir au démarrage : la file retient alors ses
// clips au lieu de les faire échouer (la scène fermée vaut « ne se prépare pas », voir [ServiceRegistry.clipHighState]).
func (r *ServiceRegistry) scene3DStarting() bool {
	return r.replay3D != nil && r.replay3D.Starting()
}

// Replay3DOffered : le rejeu 3D est offert d'après la configuration, scène ouverte ou non (voir [replay3d.Service.Enabled]) ;
// le titre courant s'y ajoute au bootstrap. Une scène pas encore ouverte au lancement est un état d'attente de la page
// ([domain.Replay3DBuildStarting]), pas une absence de capacité.
func (r *ServiceRegistry) Replay3DOffered() bool {
	return r.replay3D != nil && r.replay3D.Enabled()
}

// ClipsOffered : le rendu de clips est offert pour ce titre d'après la configuration, scène ouverte ou non : le rejeu 3D est
// actif dans les réglages (profil bureau, jeu désigné) et le titre produit des temps forts. Une scène pas encore ouverte
// n'est pas une absence de capacité mais une attente de la file ([domain.ClipWaitScene3DStarting]) : l'application lit
// ses capacités à son lancement, avant l'ouverture de la scène, et ne les relit qu'à un changement de réglage.
func (r *ServiceRegistry) ClipsOffered(desc *title.TitleDescriptor) bool {
	return r.replay3D != nil && r.replay3D.Enabled() && desc != nil && desc.HasCapability(title.CapHighlights)
}

// *replay3d.Service est la préparation 3D que la file des clips consulte, par son port.
var _ port.Replay3DConstructionState = (*replay3d.Service)(nil)

// clipsDiskPath : le dossier dont le disque porte les clips : la racine des captures choisie, sinon la racine des données.
func (r *ServiceRegistry) clipsDiskPath() string {
	if base := r.mediaCapturesBase(); base != "" {
		return base
	}
	return r.cfg.Roots().Data
}

// freeBytesAt rend l'espace libre du disque qui porte path, ou celui de son plus proche ancêtre existant.
func freeBytesAt(path string) (int64, error) {
	for p := path; ; {
		free, _, err := diskfree.Free(p)
		if err == nil {
			return int64(free), nil
		}
		parent := filepath.Dir(p)
		if parent == p {
			return 0, err
		}
		p = parent
	}
}

// clipsUsage totalise les clips générés de tous les titres qui produisent des temps forts.
func (r *ServiceRegistry) clipsUsage(ctx context.Context) (port.ClipUsage, error) {
	var total port.ClipUsage
	paths := r.cfg.PathResolver()
	for _, desc := range title.DefaultRegistry().Active() {
		if desc == nil || !desc.HasCapability(title.CapHighlights) {
			continue
		}
		u, err := ops.ClipMediaUsage(ctx, paths.SharedSocialDBPath(desc.Slug))
		if err != nil {
			return port.ClipUsage{}, err
		}
		total.Count += u.Count
		total.Bytes += u.Bytes
	}
	return total, nil
}

// clipsTempDir : le dossier de réception d'un MP4, celui des captures du joueur (même volume que le rangement final).
// Un profil qui ne se résout pas refuse la réception : on ne crée pas de dossier sous un identifiant brut.
func (r *ServiceRegistry) clipsTempDir(ctx context.Context, titleSlug, playerSlug string) (string, error) {
	pdb, err := r.resolve(ctxkeys.WithTitleSlug(ctx, titleSlug), playerSlug)
	if err != nil {
		slog.ErrorContext(ctx, "clips: profil du clip introuvable, réception refusée",
			"title", titleSlug, "player", playerSlug, "err", err)
		return "", fmt.Errorf("profil du clip: %w", err)
	}
	return r.cfg.PathResolver().ResolveCapturesDir(titleSlug, pdb.Gamertag, r.mediaCapturesBase()), nil
}

// clipMedia range les clips dans la bibliothèque des médias du titre (port.ClipMediaStore, écrit par ops).
type clipMedia struct{ reg *ServiceRegistry }

var _ port.ClipMediaStore = clipMedia{}

// Ingest range le MP4 reçu : un média par empreinte, rattaché au match, au joueur et au moment.
func (m clipMedia) Ingest(ctx context.Context, c port.ClipMedia) (port.ClipMediaResult, error) {
	r := m.reg
	pdb, err := r.resolve(ctxkeys.WithTitleSlug(ctx, c.TitleSlug), c.PlayerSlug)
	if err != nil {
		return port.ClipMediaResult{}, fmt.Errorf("profil du clip: %w", err)
	}
	base := r.mediaCapturesBase()
	paths := r.cfg.PathResolver()
	res, err := ops.IngestRenderedClip(ctx, ops.ClipIngestOptions{
		SharedSocialDBPath: paths.SharedSocialDBPath(c.TitleSlug),
		CapturesDir:        paths.ResolveCapturesDir(c.TitleSlug, pdb.Gamertag, base),
		CapturesBase:       base, Gamertag: pdb.Gamertag, Timezone: r.timezone,
		TempPath: c.TempPath, Stem: c.Stem, MatchID: c.MatchID, MomentID: c.MomentID, XUID: c.XUID,
		CapturedAt: r.clipCapturedAt(ctx, c), StartReplayMs: c.StartReplayMs, EndReplayMs: c.EndReplayMs,
	})
	if err != nil {
		return port.ClipMediaResult{}, err
	}
	return port.ClipMediaResult{MediaID: res.MediaID, FilePath: res.StoredPath, SizeBytes: res.SizeBytes, ThumbnailPath: res.ThumbnailPath, Created: res.Created}, nil
}

// clipCapturedAt date le clip qu'on range : l'instant de son moment dans le match, lu au registre de la base partagée du
// titre. Une base illisible se journalise et vaut « pas de date » : le clip garde la date du rendu.
func (r *ServiceRegistry) clipCapturedAt(ctx context.Context, c port.ClipMedia) *time.Time {
	shared, release, err := r.titleBases().ReadShared(ctx, c.TitleSlug)
	if err != nil {
		slog.WarnContext(ctx, "clips: registre illisible, le clip garde la date du rendu",
			"title_slug", c.TitleSlug, "match_id", c.MatchID, "err", err)
		return nil
	}
	defer release()
	return clipMomentInstant(ctx, duckdb.NewReplayRegistryRepo(shared, nil), c.TitleSlug, c.MatchID, c.StartMatchMs)
}

// clipMomentInstant rend la date d'un moment de match : début du match au registre, plus le coup d'envoi, plus le décalage
// du moment sur l'horloge du match ([timeline.MomentInstant]). Le début est celui du registre (fuseau canonique) : le
// registre ne sert pas d'heure de début plus fine que celle-là, et la fin du match (`end_time_utc`, donnée par l'API
// après l'écran de fin) est moins sûre. Sans décalage lu, la date du match seule. Nil quand le match est inconnu,
// ambigu ou sans heure de début : le clip garde alors la date du rendu, et le repli se journalise.
func clipMomentInstant(ctx context.Context, repo port.ReplayRegistryRepo, titleSlug, matchID string, startMatchMs *int64) *time.Time {
	hits, err := repo.MatchesByIDOrPrefix(ctx, strings.TrimSpace(matchID))
	var clock port.ReplayMatchClock
	if err == nil && len(hits) == 1 {
		clock, err = repo.MatchClock(ctx, hits[0].ID)
	}
	if err != nil {
		slog.WarnContext(ctx, "clips: date du match illisible, le clip garde la date du rendu",
			"title_slug", titleSlug, "match_id", matchID, "err", err)
		return nil
	}
	at, kind := timeline.MomentInstant(clock.StartUTC, clock.T0Ms, startMatchMs)
	switch kind {
	case timeline.MomentAtClock:
		return &at
	case timeline.MomentAtMatchDate:
		slog.InfoContext(ctx, "clips: instant du moment inconnu, le clip prend la date du match",
			"title_slug", titleSlug, "match_id", matchID)
		return &at
	}
	slog.WarnContext(ctx, "clips: match absent, ambigu ou sans heure de début au registre, le clip garde la date du rendu",
		"title_slug", titleSlug, "match_id", matchID, "matches", len(hits))
	return nil
}

// Find rend le média présent du clip de ce moment dans la bibliothèque du titre.
func (m clipMedia) Find(ctx context.Context, titleSlug, matchID, momentID, xuid string) (port.ClipMediaResult, bool, error) {
	return duckdb.ClipMediaRepo{}.FindRenderedClip(ctx, m.reg.cfg.PathResolver().SharedSocialDBPath(titleSlug), matchID, momentID, xuid)
}
