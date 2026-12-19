package duckdb

// replay_registry_repo.go : le registre des matchs vu par la mise en file d'un rejeu, derrière
// `port.ReplayRegistryRepo`. Lecture seule, courte ; le repo n'ouvre ni ne ferme rien (les handles sont
// relâchés par l'appelant AVANT le décodage).

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"levelup/go-api/internal/analysis"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/platform/duckdb/sqlfrag"
	"levelup/go-api/internal/port"
)

var _ port.ReplayRegistryRepo = (*ReplayRegistryRepo)(nil)

// ReplayRegistryRepo lit match_registry (base partagée) et asset_translations (metadata).
type ReplayRegistryRepo struct {
	shared *sql.DB
	meta   *sql.DB
}

// NewReplayRegistryRepo crée le repo sur des connexions DÉJÀ ouvertes. meta peut être nil (dégradation :
// aucun nom EN de carte).
func NewReplayRegistryRepo(shared, meta *sql.DB) *ReplayRegistryRepo {
	return &ReplayRegistryRepo{shared: shared, meta: meta}
}

// MatchesByIDOrPrefix rend au plus trois matchs dont l'identifiant est matchID ou commence par lui (forme
// courte acceptée : match_registry est indexé par le match_id COMPLET).
func (r *ReplayRegistryRepo) MatchesByIDOrPrefix(ctx context.Context, matchID string) ([]port.ReplayRegistryMatch, error) {
	rows, err := r.shared.QueryContext(ctx,
		`SELECT match_id, map_name, map_id, pair_name, pair_id, `+sqlfrag.SQLModeNonGere("")+` FROM match_registry
		 WHERE match_id = ? OR match_id LIKE ? LIMIT 3`,
		matchID, matchID+"%")
	if err != nil {
		return nil, fmt.Errorf("lecture match_registry: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var hits []port.ReplayRegistryMatch
	for rows.Next() {
		var id string
		var rawName, mapID, pairName, pairID sql.NullString
		var nonGere bool
		if err := rows.Scan(&id, &rawName, &mapID, &pairName, &pairID, &nonGere); err != nil {
			return nil, fmt.Errorf("lecture match_registry (scan): %w", err)
		}
		hits = append(hits, port.ReplayRegistryMatch{ID: id, RawMapName: strings.TrimSpace(rawName.String),
			MapID: strings.TrimSpace(mapID.String), PairName: strings.TrimSpace(pairName.String),
			PairID: strings.TrimSpace(pairID.String), UnmanagedMode: nonGere})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return hits, nil
}

// EndedAt rend l'heure de fin (UTC, `end_time_utc`) du match d'identifiant COMPLET matchID ; zéro quand la ligne est
// absente ou ne porte pas d'heure de fin.
func (r *ReplayRegistryRepo) EndedAt(ctx context.Context, matchID string) (time.Time, error) {
	var endedAt sql.NullTime
	err := r.shared.QueryRowContext(ctx, `SELECT end_time_utc FROM match_registry WHERE match_id = ?`, matchID).Scan(&endedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return time.Time{}, nil
	}
	if err != nil {
		return time.Time{}, fmt.Errorf("heure de fin du match: %w", err)
	}
	return endedAt.Time.UTC(), nil
}

// MatchClock rend le début canonique du match d'identifiant COMPLET matchID (fragment `sqlfrag.SQLStartTimeCanonical`)
// et son coup d'envoi en ms depuis ce début (fragment `sqlfrag.SQLT0Ms`, nil = inconnu). Un match absent, ou sans heure
// de début, rend une horloge vide.
func (r *ReplayRegistryRepo) MatchClock(ctx context.Context, matchID string) (port.ReplayMatchClock, error) {
	var (
		start sql.NullTime
		t0    sql.NullInt64
	)
	err := r.shared.QueryRowContext(ctx,
		`SELECT `+sqlfrag.SQLStartTimeCanonical("")+`, `+sqlfrag.SQLT0Ms("")+` FROM match_registry WHERE match_id = ?`,
		matchID).Scan(&start, &t0)
	if errors.Is(err, sql.ErrNoRows) {
		return port.ReplayMatchClock{}, nil
	}
	if err != nil {
		return port.ReplayMatchClock{}, fmt.Errorf("horloge du match: %w", err)
	}
	var out port.ReplayMatchClock
	if start.Valid {
		out.StartUTC = start.Time.UTC()
	}
	if t0.Valid {
		v := t0.Int64
		out.T0Ms = &v
	}
	return out, nil
}

// EnglishMapName rend le nom EN technique d'une carte (traduction d'asset dans la langue de repli des noms de
// jeu, i18n.Fallback, dont l'étiquette Halo est `en-US`) ; vide sans metadata. C'est la clé du catalogue de
// modules du rejeu : si la langue de repli de config/locales.toml cessait d'être l'anglais, cette clé changerait.
func (r *ReplayRegistryRepo) EnglishMapName(ctx context.Context, mapID string) (string, error) {
	if r.meta == nil {
		return "", nil
	}
	var en string
	if err := r.meta.QueryRowContext(ctx,
		`SELECT name FROM asset_translations WHERE asset_type = 'map' AND asset_id = ? AND lang = ?`,
		mapID, i18n.HaloTags(i18n.Fallback)[0]).Scan(&en); err != nil {
		return "", err
	}
	return en, nil
}

// UnmanagedModeMatchIDs rend les identifiants complets des matchs refusés par règle : le MÊME prédicat
// (sqlfrag.SQLModeNonGere, lu au registre) que le refus de la cuisson.
func (r *ReplayRegistryRepo) UnmanagedModeMatchIDs(ctx context.Context) ([]string, error) {
	rows, err := r.shared.QueryContext(ctx, `SELECT match_id FROM match_registry WHERE `+sqlfrag.SQLModeNonGere(""))
	if err != nil {
		return nil, fmt.Errorf("registre des matchs (modes non gérés): %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("registre des matchs (modes non gérés, scan): %w", err)
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

// replayMetaQuerier donne à un handle `*sql.DB` la forme que demandent les lecteurs de textes d'actifs.
type replayMetaQuerier struct{ db *sql.DB }

func (q replayMetaQuerier) Query(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	return q.db.QueryContext(ctx, query, args...)
}

// DisplayLabels rend le nom de la carte et le libellé du mode du match dans chaque langue qui en porte un :
// la carte par asset_translations (à défaut de langue de repli, le nom brut du registre), le mode par la cascade
// de la page d'un match (resolveModeNameTexts : mode_name_tr, nom de la paire) et, pour la langue
// de repli, par le pair_name du registre. Les libellés se choisissent ensuite par la langue de la requête
// (i18n.Text.Pick). Sans metadata, seuls les noms bruts de la langue de repli sont rendus. Best-effort : une
// lecture qui échoue est journalisée et laisse le nom de la langue de repli.
func (r *ReplayRegistryRepo) DisplayLabels(ctx context.Context, m port.ReplayRegistryMatch) (maps, modes i18n.Text) {
	var pair i18n.Text
	if r.meta != nil {
		q := replayMetaQuerier{db: r.meta}
		maps = r.assetLabel(ctx, q, assetTypeMap, m.MapID)
		pair = r.assetLabel(ctx, q, assetTypePair, m.PairID)
	}
	if !maps.Has(i18n.Fallback) && m.RawMapName != "" {
		maps = maps.Clone()
		maps.Set(i18n.Fallback, m.RawMapName)
	}
	if m.PairName == "" && pair.Empty() {
		return maps, nil
	}
	modes = resolveModeNameTexts(m.PairName, nil, pair, knownModesOnSQL(ctx, r.meta),
		func(keys []string) map[i18n.Locale]map[string]string {
			out := make(map[i18n.Locale]map[string]string, len(i18n.Locales()))
			for _, l := range i18n.Locales() {
				if names := modeNamesOnSQL(ctx, r.meta, l, keys); len(names) > 0 {
					out[l] = names
				}
			}
			return out
		})
	source := m.PairName
	if source == "" {
		source = pair.Pick(i18n.Fallback)
	}
	if label := analysis.ResolveModeUIIn(i18n.Fallback, i18n.Text{i18n.Fallback: source}); label != nil {
		modes.Set(i18n.Fallback, *label)
	}
	for l, name := range modes {
		modes[l] = analysis.NormalizeModeLabel(name, maps.PickOptional(l))
	}
	return maps, modes
}

// assetLabel lit les noms par langue d'un actif ; vide sans identifiant, sans ligne ou en cas d'erreur (journalisée).
func (r *ReplayRegistryRepo) assetLabel(ctx context.Context, q replayMetaQuerier, assetType, id string) i18n.Text {
	if id == "" {
		return nil
	}
	texts, err := LoadAssetNames(ctx, q, assetType, []string{id})
	if err != nil {
		slog.WarnContext(ctx, "replay_registry: noms d'affichage illisibles, nom de la langue de repli", "asset_type", assetType, "asset_id", id, "err", err)
		return nil
	}
	return texts[id].Name
}
