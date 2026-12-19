package replay3d

// ledger.go — la mémoire de la préparation 3D : la file des demandes et l'index des matchs enregistrés, chacun
// dans un fichier du dossier d'état de CE serveur (`Roots.Replay3DStateDir`, jamais le dossier des fichiers 3D, que
// deux serveurs peuvent partager ; jamais en base), écrits par le service seul. La file survit à l'arrêt : une
// demande n'en sort que lorsqu'elle est close, celle qu'un arrêt interrompt reprend à l'ouverture suivante.
// L'index garde ce que la scène oublie (matchs enregistrés, échecs, dernière ouverture).

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"levelup/go-api/internal/analysis/replay3dqueue"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/platform/atomicfile"
)

const (
	// QueueFileName et IndexFileName sont les fichiers de la préparation, à la racine du dossier d'état du serveur ;
	// les versions d'avant ce dossier les rangeaient à la racine du dossier des fichiers 3D (voir folder.go).
	QueueFileName = "levelup-queue.json"
	IndexFileName = "levelup-index.json"
	// ledgerVersion est la version du format des deux fichiers ; un fichier d'une autre version est ignoré.
	ledgerVersion = 1
	// touchFlushEvery borne les écritures de l'index dues aux seules ouvertures de rejeu.
	touchFlushEvery = 10 * time.Minute
)

// queueItem est une demande de préparation d'un match à une qualité.
type queueItem struct {
	TitleSlug string `json:"title_slug"`
	// MatchID est l'identifiant complet du registre.
	MatchID string `json:"match_id"`
	// XUID est le joueur dont le jeton sert aux lectures de l'API Halo.
	XUID    string `json:"xuid"`
	Quality string `json:"quality"`
	// Requested : demande du joueur (passe devant la préparation automatique, ne compte pas dans sa borne).
	Requested bool  `json:"requested"`
	Seq       int64 `json:"seq"`
	// EnqueuedAt est la date d'entrée de la demande en file : posée à l'arrivée, jamais modifiée. C'est la date du
	// match tant que le registre ne donne pas sa fin.
	EnqueuedAt time.Time `json:"enqueued_at,omitzero"`
	// EndedAt est la fin du match, lue au registre ; nulle tant qu'elle n'est pas connue (lecture pas faite, en
	// échec, ou registre sans date).
	EndedAt time.Time `json:"ended_at,omitzero"`
	// FilmRetries compte les reprises faites parce que le film du match n'était pas encore à l'archive ; NotBefore
	// est l'instant avant lequel la demande n'est pas reprise. Les deux sont nuls pour une demande qui n'a pas attendu de film.
	FilmRetries int       `json:"film_retries,omitempty"`
	NotBefore   time.Time `json:"not_before,omitzero"`
	// Origin : vide pour une demande du joueur ou une préparation automatique de la synchronisation ; [originSameMap]
	// pour une préparation de fond rangée parce qu'un autre match de la même carte vient d'être préparé (same_map.go).
	Origin string `json:"origin,omitempty"`
}

// originSameMap marque une préparation de fond : un autre match de la même carte est prêt.
const originSameMap = "same_map"

// background : la demande est une préparation de fond (une demande du joueur, même née de fond, ne l'est plus).
func (q queueItem) background() bool { return q.Origin == originSameMap && !q.Requested }

// date est la date du match pour l'ordre de la file : sa fin quand elle est connue, sinon l'entrée en file.
func (q queueItem) date() time.Time {
	if !q.EndedAt.IsZero() {
		return q.EndedAt
	}
	return q.EnqueuedAt
}

func (q queueItem) key() string { return q.TitleSlug + "/" + q.MatchID + "/" + q.Quality }

func (q queueItem) rule() replay3dqueue.Item {
	return replay3dqueue.Item{Key: q.key(), Requested: q.Requested, Background: q.background(), Seq: q.Seq, Date: q.date()}
}

type queueFile struct {
	Version int         `json:"version"`
	Seq     int64       `json:"seq"`
	Items   []queueItem `json:"items"`
}

// indexQuality est le dernier état connu d'un match à une qualité, hors ce que la scène sait elle-même.
type indexQuality struct {
	// State : vide, `ready`, `failed`, `no_space` ou `cancelled`.
	State        string `json:"state,omitempty"`
	Reason       string `json:"reason,omitempty"`
	Retryable    bool   `json:"retryable,omitempty"`
	MissingBytes int64  `json:"missing_bytes,omitempty"`
	// At est la fin de la préparation (l'instant où l'issue est notée) ; StartedAt son début et DurationMS la durée
	// entre les deux. Les trois manquent aux issues notées avant leur mesure : un index sans eux se relit sans erreur.
	At         time.Time `json:"at,omitzero"`
	StartedAt  time.Time `json:"started_at,omitzero"`
	DurationMS int64     `json:"duration_ms,omitempty"`
	// XUID est le joueur dont le jeton a servi à cette préparation : un réessai ne sert que celui-là (ADR 0038). Vide
	// pour une issue notée avant lui, qui ne se réessaie pas depuis la page des tâches.
	XUID string `json:"xuid,omitempty"`
}

// Dernier état noté dans l'index, en plus des états de domain.
const (
	indexReady     = domain.Replay3DBuildReady
	indexFailed    = domain.Replay3DBuildFailed
	indexNoSpace   = domain.Replay3DBuildNoSpace
	indexCancelled = "cancelled"
	// indexReleased : le joueur a libéré les fichiers de ce match. La préparation de fond ne le refait pas ; une demande
	// du joueur, elle, passe et remplace cet état.
	indexReleased = "released"
)

// indexMatch est un match enregistré auprès de la scène.
type indexMatch struct {
	TitleSlug string `json:"title_slug"`
	// MapNames, ModeNames et PlayedAt sont ce que la page des tâches montre d'un match qui n'est plus en file : les
	// libellés d'affichage par langue (choisis à la lecture par la langue de la requête) et la fin du match, notés
	// avec l'issue, vides pour un match noté avant eux.
	MapNames   i18n.Text `json:"map_names,omitempty"`
	ModeNames  i18n.Text `json:"mode_names,omitempty"`
	PlayedAt   time.Time `json:"played_at,omitzero"`
	Registered bool      `json:"registered"`
	// RegisteredRev est la révision d'enregistrement ([RegistrationRev]) sous laquelle la scène a enregistré le match ;
	// zéro pour un match enregistré avant elle.
	RegisteredRev int          `json:"registered_rev,omitempty"`
	LastOpened    time.Time    `json:"last_opened,omitzero"`
	Standard      indexQuality `json:"standard"`
	High          indexQuality `json:"high"`
}

func (m *indexMatch) quality(q string) *indexQuality {
	if q == domain.Replay3DQualityHigh {
		return &m.High
	}
	return &m.Standard
}

type indexFile struct {
	Version int                    `json:"version"`
	Matches map[string]*indexMatch `json:"matches"`
}

// loadLedger relit la file et l'index du dossier d'état. Un fichier absent est le cas nominal ; un fichier illisible ou
// d'une autre version se journalise et repart d'un état vide (la scène reste la référence des fichiers construits).
func (h *hosted) loadLedger(ctx context.Context) {
	h.mu.Lock()
	defer h.mu.Unlock()
	var q queueFile
	if readLedgerFile(ctx, h.ledgerPath(QueueFileName), &q, func() int { return q.Version }) {
		h.items, h.seq = dropIncomplete(ctx, q.Items), q.Seq
		for i := range h.items {
			if h.items[i].EnqueuedAt.IsZero() {
				h.items[i].EnqueuedAt = time.Now().UTC() // fichier d'avant la date d'entrée
			}
		}
	}
	var ix indexFile
	if readLedgerFile(ctx, h.ledgerPath(IndexFileName), &ix, func() int { return ix.Version }) && ix.Matches != nil {
		h.index = ix.Matches
	}
}

func readLedgerFile(ctx context.Context, path string, into any, version func() int) bool {
	if path == "" {
		return false
	}
	raw, err := os.ReadFile(path) //nolint:gosec // chemin du dossier des fichiers 3D, composé par le service
	if errors.Is(err, fs.ErrNotExist) {
		return false
	}
	if err != nil {
		slog.WarnContext(ctx, "replay3d: fichier de préparation illisible, état vide", "path", path, "err", err)
		return false
	}
	if err := json.Unmarshal(raw, into); err != nil {
		slog.WarnContext(ctx, "replay3d: fichier de préparation invalide, état vide", "path", path, "err", err)
		return false
	}
	if v := version(); v != ledgerVersion {
		slog.WarnContext(ctx, "replay3d: fichier de préparation d'une autre version, état vide", "path", path, "version", v)
		return false
	}
	return true
}

// dropIncomplete écarte, en le journalisant, les demandes que le fichier porte sans match, titre ou qualité.
func dropIncomplete(ctx context.Context, items []queueItem) []queueItem {
	var kept []queueItem
	for _, it := range items {
		if it.TitleSlug == "" || it.MatchID == "" || !validQuality(it.Quality) {
			slog.WarnContext(ctx, "replay3d: demande persistée incomplète, écartée",
				"title_slug", it.TitleSlug, "match_id", it.MatchID, "quality", it.Quality)
			continue
		}
		kept = append(kept, it)
	}
	return kept
}

func validQuality(q string) bool {
	return q == domain.Replay3DQualityStandard || q == domain.Replay3DQualityHigh
}

// persistQueueLocked écrit la file : la demande en cours d'abord (sauf si le joueur l'a annulée), puis celles qui
// attendent. La demande qu'un arrêt a interrompue reste la demande en cours : toute écriture qui suit la sortie de
// la boucle la garde au fichier jusqu'au redémarrage. h.mu est tenu.
// Un échec se journalise : la mémoire reste juste, seule la reprise après arrêt en pâtit.
func (h *hosted) persistQueueLocked(ctx context.Context) {
	items := make([]queueItem, 0, len(h.items)+1)
	if h.active != nil && !h.active.cancelled {
		items = append(items, h.active.item)
	}
	items = append(items, h.items...)
	writeLedgerFile(ctx, h.ledgerPath(QueueFileName), queueFile{Version: ledgerVersion, Seq: h.seq, Items: items})
}

// persistIndexLocked écrit l'index. h.mu est tenu.
func (h *hosted) persistIndexLocked(ctx context.Context) {
	writeLedgerFile(ctx, h.ledgerPath(IndexFileName), indexFile{Version: ledgerVersion, Matches: h.index})
	h.indexDirty, h.indexSaved = false, time.Now()
}

func writeLedgerFile(ctx context.Context, path string, doc any) {
	if path == "" {
		return
	}
	raw, err := json.Marshal(doc)
	if err == nil {
		err = os.MkdirAll(filepath.Dir(path), 0o755)
	}
	if err == nil {
		err = atomicfile.WriteFile(ctx, path, raw, 0o644)
	}
	if err != nil {
		slog.WarnContext(ctx, "replay3d: fichier de préparation non écrit, reprise après arrêt compromise",
			"path", filepath.Base(path), "err", err)
	}
}

// matchLocked rend la fiche de l'index d'un match, créée au besoin. h.mu est tenu.
func (h *hosted) matchLocked(matchID, titleSlug string) *indexMatch {
	m := h.index[matchID]
	if m == nil {
		m = &indexMatch{TitleSlug: titleSlug}
		h.index[matchID] = m
	}
	return m
}

// runInfo est ce que la boucle sait d'une préparation à son issue : le début de la préparation (nul pour un état
// noté hors d'une préparation) et le match lu au registre (vide si la lecture n'a pas eu lieu).
type runInfo struct {
	started time.Time
	match   matchInfo
}

// noteQuality range le dernier état d'un match à une qualité et écrit l'index.
func (h *hosted) noteQuality(ctx context.Context, it queueItem, st indexQuality) {
	h.noteRun(ctx, it, st, runInfo{})
}

// noteRun range l'état d'un match à une qualité avec la mesure de sa préparation (début, fin, durée) et ce que le
// registre dit du match, puis écrit l'index.
func (h *hosted) noteRun(ctx context.Context, it queueItem, st indexQuality, run runInfo) {
	h.mu.Lock()
	defer h.mu.Unlock()
	st.At = h.now()
	if !run.started.IsZero() {
		st.StartedAt, st.DurationMS = run.started, max(st.At.Sub(run.started).Milliseconds(), 0)
	}
	m := h.matchLocked(it.MatchID, it.TitleSlug)
	st.XUID = it.XUID
	switch {
	case run.match.Known:
		m.MapNames, m.ModeNames = run.match.MapLabels, run.match.ModeLabels
		m.PlayedAt = run.match.EndedAt
	case m.PlayedAt.IsZero():
		m.PlayedAt = it.EndedAt
	}
	*m.quality(it.Quality) = st
	h.persistIndexLocked(ctx)
}

// markRegistered note que la scène a enregistré le match.
func (h *hosted) markRegistered(ctx context.Context, it queueItem) {
	h.mu.Lock()
	defer h.mu.Unlock()
	m := h.matchLocked(it.MatchID, it.TitleSlug)
	m.Registered, m.RegisteredRev = true, RegistrationRev
	h.persistIndexLocked(ctx)
}

// markUnregistered note que la scène ne tient plus le match (fichiers retirés, ou perdus) : il n'est plus prêt.
func (h *hosted) markUnregistered(ctx context.Context, matchID string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if m := h.index[matchID]; m != nil {
		m.Registered = false
		m.Standard, m.High = indexQuality{}, indexQuality{}
		h.persistIndexLocked(ctx)
	}
}

// markReleased note que le joueur a libéré les fichiers du match : il n'est plus enregistré ni prêt, et la préparation
// de fond ne le refait pas.
func (h *hosted) markReleased(ctx context.Context, matchID string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if m := h.index[matchID]; m != nil {
		m.Registered = false
		m.Standard, m.High = indexQuality{State: indexReleased, At: h.now()}, indexQuality{}
		h.persistIndexLocked(ctx)
	}
}

// isRegistered dit si l'index tient le match pour enregistré auprès de la scène.
func (h *hosted) isRegistered(matchID string) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	m := h.index[matchID]
	return m != nil && m.Registered
}

// touch note l'ouverture d'un rejeu : la carte du match ne sera pas retirée par le plafond. L'index n'est écrit
// qu'à intervalle borné pour les seules ouvertures.
func (h *hosted) touch(ctx context.Context, titleSlug, matchID string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	m := h.matchLocked(matchID, titleSlug)
	m.LastOpened, h.openMatch, h.indexDirty = time.Now().UTC(), matchID, true
	if time.Since(h.indexSaved) >= touchFlushEvery {
		h.persistIndexLocked(ctx)
	}
}

// flushIndex écrit l'index quand des ouvertures en attendent l'écriture.
func (h *hosted) flushIndex(ctx context.Context) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.indexDirty {
		h.persistIndexLocked(ctx)
	}
}

// ledgerPath rend le chemin d'un fichier de la préparation dans le dossier d'état ; vide quand le serveur n'en
// a pas (rien ne se lit ni ne s'écrit alors).
func (h *hosted) ledgerPath(name string) string {
	if h.stateDir == "" {
		return ""
	}
	return filepath.Join(h.stateDir, name)
}
