package skill

// skill_v2_replay.go — rejeu complet du LUSR v2 en mémoire (WithInMemoryReplay).
//
// Un cycle ordinaire relit en base, pour chaque match, l'état de chaque joueur et la note précédente, et tient
// l'écrivain partagé pendant tout le calcul : sur un historique entier, les pages du site attendent. Le rejeu lit tout
// cela une fois, calcule sous des segments de LECTURE bornés comme les rafales, et n'écrit la base partagée qu'à la
// fin, en une rafale (duckdb.SkillV2Repo.AppendStates).
//
// Le corps par match (processOneShadowMatch) est celui du cycle ordinaire : replayMemory se place derrière les mêmes
// ports. L'invariant durable-avant-progrès tient : les notes du joueur sont écrites match par match, l'état qui avance
// le filigrane ne l'est qu'après toutes. Un rejeu interrompu n'écrit aucun état : le filigrane reste où la remise à
// zéro l'a laissé et le cycle suivant reprend tout.

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"sort"
	"strconv"
	"time"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/persist"
	"levelup/go-api/internal/platform/duckdb"
	"levelup/go-api/internal/port"
)

var (
	_ port.SkillV2Repository     = (*replayMemory)(nil)
	_ port.SquadOffsetRepository = (*replayMemory)(nil)
)

// stateKey désigne l'état d'un joueur dans un groupe de modes.
type stateKey struct{ xuid, group string }

// replayMemory porte ce qu'un rejeu lit et écrit sans repasser par la base partagée.
type replayMemory struct {
	states  map[stateKey]domain.SkillV2State
	groups  map[string][]string                      // groupes connus d'un joueur, dans l'ordre d'apparition
	offsets map[string]map[string]map[string]float64 // joueur, groupe, coéquipier
	hyper   map[string]map[string]float64            // groupe ; rempli à la demande
	written []domain.SkillV2State                    // états produits, dans l'ordre du calcul
	notes   *replayNotes
	shared  *sql.DB // lecteur du segment courant (hyperparamètres)
}

// runInMemoryReplay rejoue la file sous des segments de lecture, puis écrit les états du joueur. Même contrat que
// runWriterBursts : une file non vidée ou une écriture finale refusée est une erreur. Rend le nombre de segments.
func runInMemoryReplay(ctx context.Context, shared SharedAccessor, base shadowRunContext, w shadowWork, s *shadowRunStats) (int, error) {
	q := &burstQueue{pending: w.pending, heldGroups: make(map[string]bool)}
	segments := 0
	for len(q.pending) > 0 {
		if err := yieldBeforeBurst(ctx, base, segments, len(q.pending)); err != nil {
			return segments, err
		}
		if err := replaySegment(ctx, shared, &base, q, s); err != nil {
			return segments, err
		}
		segments++
	}
	if err := ctx.Err(); err != nil {
		return segments, fmt.Errorf("rejeu interrompu avant l'écriture des états: %w", err)
	}
	return segments, base.replay.flush(ctx, shared, base.xuid)
}

// replaySegment traite la tête de la file sous un segment de lecture ; le premier charge la mémoire du rejeu.
func replaySegment(ctx context.Context, shared SharedAccessor, base *shadowRunContext, q *burstQueue, s *shadowRunStats) error {
	readDB, release, err := shared.Read(ctx)
	if err != nil {
		return fmt.Errorf("rejeu: segment de lecture: %w", err)
	}
	defer release()
	if readDB == nil {
		return fmt.Errorf("rejeu: segment de lecture: handle nil")
	}
	if base.replay == nil {
		if base.replay, err = loadReplayMemory(ctx, readDB, base.playerDB); err != nil {
			return err
		}
	}
	base.replay.shared = readDB
	processShadowBurst(ctx, *base, readDB, q, s)
	return nil
}

func loadReplayMemory(ctx context.Context, sharedDB, playerDB *sql.DB) (*replayMemory, error) {
	states, err := duckdb.NewSkillV2Repo(sharedDB).LoadEveryState(ctx)
	if err != nil {
		return nil, fmt.Errorf("rejeu: %w", err)
	}
	offsets, err := duckdb.NewSquadOffsetRepo(sharedDB).LoadEverySquadOffset(ctx)
	if err != nil {
		// Comme un cycle ordinaire : des offsets illisibles laissent la correction sans effet.
		slog.WarnContext(ctx, "LUSR v2 squad: offsets d'escouade illisibles — offset 0", "err", err)
	}
	notes, err := loadReplayNotes(ctx, playerDB)
	if err != nil {
		return nil, fmt.Errorf("rejeu: notes du joueur: %w", err)
	}
	m := &replayMemory{
		states:  make(map[stateKey]domain.SkillV2State, len(states)),
		groups:  make(map[string][]string),
		offsets: offsets,
		hyper:   make(map[string]map[string]float64),
		notes:   notes,
	}
	for _, st := range states {
		m.put(st)
	}
	return m, nil
}

func (m *replayMemory) put(st domain.SkillV2State) {
	k := stateKey{st.XUID, st.PlaylistGroup}
	if _, known := m.states[k]; !known {
		m.groups[st.XUID] = append(m.groups[st.XUID], st.PlaylistGroup)
	}
	m.states[k] = st
}

// LoadState rend l'état courant d'un joueur dans un groupe ; nil s'il n'en a pas.
func (m *replayMemory) LoadState(_ context.Context, xuid, playlistGroup string) (*domain.SkillV2State, error) {
	st, ok := m.states[stateKey{xuid, playlistGroup}]
	if !ok {
		return nil, nil
	}
	return &st, nil
}

// LoadAllStates rend les états courants d'un joueur, un par groupe.
func (m *replayMemory) LoadAllStates(_ context.Context, xuid string) ([]domain.SkillV2State, error) {
	out := make([]domain.SkillV2State, 0, len(m.groups[xuid]))
	for _, g := range m.groups[xuid] {
		out = append(out, m.states[stateKey{xuid, g}])
	}
	return out, nil
}

// UpsertState retient l'état ; il part en base à la fin du rejeu (flush).
func (m *replayMemory) UpsertState(_ context.Context, s domain.SkillV2State) error {
	m.put(s)
	m.written = append(m.written, s)
	return nil
}

// LoadHyperparams lit les hyperparamètres d'un groupe, une fois par rejeu.
func (m *replayMemory) LoadHyperparams(ctx context.Context, playlistGroup string) (map[string]float64, error) {
	if hp, ok := m.hyper[playlistGroup]; ok {
		return hp, nil
	}
	hp, err := duckdb.NewSkillV2Repo(m.shared).LoadHyperparams(ctx, playlistGroup)
	if err != nil {
		return nil, err
	}
	m.hyper[playlistGroup] = hp
	return hp, nil
}

// LoadSquadOffsets rend les offsets de synergie d'un joueur dans un groupe.
func (m *replayMemory) LoadSquadOffsets(_ context.Context, xuid, playlistGroup string) (map[string]float64, error) {
	return m.offsets[xuid][playlistGroup], nil
}

// flush écrit les états produits en une rafale d'écrivain.
func (m *replayMemory) flush(ctx context.Context, shared SharedAccessor, xuid string) error {
	if len(m.written) == 0 {
		return nil
	}
	burstDB, release, err := shared.Write(ctx, "lusr")
	if err == nil && burstDB == nil {
		if release != nil {
			release()
		}
		err = errNilBurstHandle
	}
	if err != nil {
		slog.ErrorContext(ctx, "LUSR v2: écrivain partagé indisponible — états du rejeu non écrits, rejeu à refaire",
			"xuid", xuid, "states", len(m.written), "err", err)
		return fmt.Errorf("rafale Write shared indisponible: %w", err)
	}
	defer release()
	start := time.Now()
	if err := duckdb.NewSkillV2Repo(burstDB).AppendStates(ctx, m.written, start); err != nil {
		return fmt.Errorf("rejeu: écriture des états: %w", err)
	}
	slog.InfoContext(ctx, "lusr_v2: états du rejeu écrits",
		"xuid", xuid, "states", len(m.written), "held_ms", time.Since(start).Milliseconds())
	return nil
}

// replayNote est une note LUSR du joueur : la ligne que la recherche du match précédent lirait en base.
type replayNote struct {
	matchID string
	start   sql.NullTime
	row     previousRow
}

// replayNotes tient les notes LUSR du joueur par groupe, dans l'ordre de previousLUSRSQL : du match le plus récent au
// plus ancien, matchs sans date en dernier, puis de la dernière écriture à la première.
type replayNotes struct {
	byGroup map[string][]replayNote
	groupOf map[string]string // groupe de la note courante d'un match
}

func loadReplayNotes(ctx context.Context, playerDB *sql.DB) (*replayNotes, error) {
	rows, err := playerDB.QueryContext(ctx, `
		SELECT match_id, playlist_group, start_time, rating_value, tier, sub_tier
		FROM match_skill_rank_latest_by_type
		WHERE rating_type = 'LUSR' AND playlist_group IS NOT NULL
		ORDER BY start_time DESC NULLS LAST, written_at DESC, id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close() //nolint:errcheck
	n := &replayNotes{byGroup: make(map[string][]replayNote), groupOf: make(map[string]string)}
	for rows.Next() {
		var note replayNote
		var group string
		if err := rows.Scan(&note.matchID, &group, &note.start, &note.row.rating, &note.row.tier, &note.row.sub); err != nil {
			return nil, err
		}
		n.byGroup[group] = append(n.byGroup[group], note)
		n.groupOf[note.matchID] = group
	}
	return n, rows.Err()
}

// previous rend la note du match précédent, avec les conditions de loadPreviousRow ; nil si aucune.
func (n *replayNotes) previous(q previousQuery, notNull string) *previousRow {
	for i := range n.byGroup[q.group] {
		note := &n.byGroup[q.group][i]
		present := note.row.rating.Valid
		if notNull == "tier" {
			present = note.row.tier.Valid
		}
		if !present || note.matchID == q.matchID || q.excluded[note.matchID] ||
			(note.start.Valid && !note.start.Time.Before(q.start)) {
			continue
		}
		return &note.row
	}
	return nil
}

// record remplace la note d'un match par celle qui vient d'être écrite.
func (n *replayNotes) record(r persist.LUSRRatingInsert) {
	if old, ok := n.groupOf[r.MatchID]; ok {
		kept := n.byGroup[old]
		if i := indexOfNote(kept, r.MatchID); i >= 0 {
			n.byGroup[old] = append(kept[:i], kept[i+1:]...)
		}
	}
	note := replayNote{matchID: r.MatchID}
	note.row.rating = sql.NullFloat64{Float64: asReadBack(r.RatingValue), Valid: true}
	if r.Tier != nil {
		note.row.tier = sql.NullString{String: *r.Tier, Valid: true}
	}
	if r.SubTier != nil {
		note.row.sub = sql.NullInt64{Int64: int64(*r.SubTier), Valid: true}
	}
	if r.StartTime != nil {
		note.start = sql.NullTime{Time: *r.StartTime, Valid: true}
	}
	list := n.byGroup[r.PlaylistGroup]
	// Écrite en dernier : elle passe devant les notes de même date.
	at := sort.Search(len(list), func(i int) bool {
		if !list[i].start.Valid {
			return true
		}
		return note.start.Valid && !list[i].start.Time.After(note.start.Time)
	})
	list = append(list, replayNote{})
	copy(list[at+1:], list[at:])
	list[at] = note
	n.byGroup[r.PlaylistGroup] = list
	n.groupOf[r.MatchID] = r.PlaylistGroup
}

// asReadBack rend v telle qu'une relecture de la colonne rating_value la rendrait : FLOAT sur 32 bits, que
// database/sql convertit en float64 par son écriture décimale la plus courte. L'écart au match précédent est ainsi le
// même qu'avec une lecture en base.
func asReadBack(v float64) float64 {
	back, err := strconv.ParseFloat(strconv.FormatFloat(v, 'g', -1, 32), 64)
	if err != nil {
		return v
	}
	return back
}

func indexOfNote(list []replayNote, matchID string) int {
	for i := range list {
		if list[i].matchID == matchID {
			return i
		}
	}
	return -1
}
