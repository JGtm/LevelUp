// Package service - teammates_service_assets.go : asset enrichment +
// collectUniqueIDs + modeLabel + computeMapBreakdown + collectModeENs +
// buildSquadMatchHistory + buildMatchSeries. Decoupe de teammates_service.go
// (god-file split, refactor 2026-05-27).
package teammates

import (
	"cmp"
	"context"
	"log/slog"
	"slices"
	"sort"
	"strings"
	"time"

	"levelup/go-api/internal/analysis"
	"levelup/go-api/internal/analysis/timeline"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/games"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/observability/timing"
	"levelup/go-api/internal/port"
)

func enrichSquadMatchAssets(ctx context.Context, repo port.SquadRepository, rows []domain.SquadMatchRow) {
	defer timing.FromContext(ctx).Section("enrich_assets")()
	loc := i18n.FromContext(ctx)
	maps := loadSquadAssetTexts(ctx, repo, games.AssetKindMap, collectUniqueIDs(rows, func(r domain.SquadMatchRow) string { return r.MapID }))
	playlists := loadSquadAssetTexts(ctx, repo, games.AssetKindPlaylist, collectUniqueIDs(rows, func(r domain.SquadMatchRow) string { return r.PlaylistID }))
	pairs := loadSquadAssetTexts(ctx, repo, games.AssetKindPair, collectUniqueIDs(rows, func(r domain.SquadMatchRow) string { return r.PairID }))
	// game_variant : source du mode pour les titres SANS pair_name (Halo 5).
	// Le mode = nom de la variante de jeu résolu depuis game_variant_id. Même
	// résolveur que map/playlist/pair (asset_translations) — read-time, zéro
	// backfill. Title-agnostic : Infinite a pair_name → ce fallback n'est pas
	// consulté (squadModeUI le préfère). Un 3e titre sans pair_name en bénéficie.
	variants := loadSquadAssetTexts(ctx, repo, games.AssetKindGameVariant, collectUniqueIDs(rows, func(r domain.SquadMatchRow) string { return r.GameVariantID }))
	// mode_name_tr de chaque langue des modes normalisés — dérivés du pair_name brut ET des noms
	// d'asset résolus, pour couvrir le cas pair_name=UUID. Même cascade canonique que match_history
	// (applyMatchHistoryFRTranslations).
	modes := loadSquadModeNames(ctx, repo, rows, pairs)

	for i := range rows {
		row := &rows[i]
		row.UILocale = loc
		if name := squadAssetName(maps[row.MapID], loc); name != "" {
			row.MapUI = name
		}
		if name := squadAssetName(playlists[row.PlaylistID], loc); name != "" {
			row.PlaylistName = name
		}
		for _, l := range i18n.Locales() {
			if l == i18n.Fallback {
				continue
			}
			// Le nom de la variante de chaque langue autre que la langue de repli (celle-ci garde le
			// nom brut du registre, clé de la table des manches).
			if name := squadAssetName(variants[row.GameVariantID], l); name != "" {
				row.GameVariantName.Set(l, name)
			}
			// Résolution canonique du libellé du mode dans chaque langue (source unique partagée avec
			// home / historique / filtres). Gère pair_name brut, vide ou UUID.
			row.PairName.Set(l, analysis.ResolvePairName(
				row.PairName[i18n.Fallback], row.PairName[l], squadAssetName(pairs[row.PairID], l), modes[l]))
		}
	}
}

// loadSquadAssetTexts lit le nom de chaque langue des actifs `ids` ; l'échec est journalisé et la
// lecture rend vide (best-effort, les libellés du registre restent).
func loadSquadAssetTexts(ctx context.Context, repo port.SquadRepository, kind string, ids []string) map[string]i18n.Text {
	texts, err := repo.LoadAssetTexts(ctx, kind, ids)
	if err != nil {
		slog.WarnContext(ctx, "teammates: LoadAssetTexts failed", "asset_type", kind, "err", err)
	}
	return texts
}

// squadAssetName choisit le nom d'un actif dans la langue `loc` le long de i18n.Chain (la langue,
// la langue de repli, la langue par défaut) : un nom manquant dans la langue demandée est comblé par
// une autre plutôt que laissé vide. "" si l'actif n'a aucun nom.
func squadAssetName(t i18n.Text, loc i18n.Locale) string {
	for _, l := range i18n.Chain(loc) {
		if v := strings.TrimSpace(t[l]); v != "" {
			return v
		}
	}
	return ""
}

// loadSquadModeNames charge mode_name_tr, pour chaque langue autre que la langue de repli, des modes
// normalisés issus des pair_name bruts ET des noms d'asset résolus (pair_id). Miroir de
// match_history : nécessaire car un pair_name brut peut être un UUID, auquel cas le nom exploitable
// vient de asset_translations[pair_id].
func loadSquadModeNames(
	ctx context.Context,
	repo port.SquadRepository,
	rows []domain.SquadMatchRow,
	pairs map[string]i18n.Text,
) map[i18n.Locale]map[string]string {
	seen := make(map[string]struct{}, 16)
	modeKeys := make([]string, 0, 16)
	add := func(raw string) {
		if key := analysis.NormalizeModeLabel(raw); key != "" {
			if _, ok := seen[key]; !ok {
				seen[key] = struct{}{}
				modeKeys = append(modeKeys, key)
			}
		}
	}
	for _, r := range rows {
		add(r.PairName[i18n.Fallback])
		if r.PairID != "" {
			for _, l := range i18n.Locales() {
				add(pairs[r.PairID][l])
			}
		}
	}
	if len(modeKeys) == 0 {
		return nil
	}
	out := make(map[i18n.Locale]map[string]string, len(i18n.Locales()))
	for _, l := range i18n.Locales() {
		if l == i18n.Fallback {
			continue
		}
		names, err := repo.LoadModeTranslations(ctx, l, modeKeys)
		if err != nil {
			slog.WarnContext(ctx, "teammates: LoadModeTranslations failed", "locale", l, "err", err)
		}
		out[l] = names
	}
	return out
}

func collectUniqueIDs(rows []domain.SquadMatchRow, idOf func(domain.SquadMatchRow) string) []string {
	seen := make(map[string]struct{}, len(rows))
	result := make([]string, 0, len(rows))
	for _, r := range rows {
		id := idOf(r)
		if id == "" {
			continue
		}
		if _, ok := seen[id]; !ok {
			seen[id] = struct{}{}
			result = append(result, id)
		}
	}
	return result
}

// squadModeUI calcule le libellé de mode affiché dans la table Escouade, dans la langue de la
// ligne (UILocale). Normalise la meilleure source déjà résolue (le mode de la langue via la cascade
// canonique, sinon celui de la langue de repli), puis masque un éventuel UUID résiduel (trou de
// metadata) pour ne JAMAIS afficher d'UUID — même garde que cleanAssetLabel côté home. Retourne ""
// si rien d'exploitable (le front affiche alors "-").
//
// Fallback title-agnostic (presence-driven) : si la source pair_name est vide (titre SANS
// pair_name — Halo 5), le mode retombe sur le nom de la variante de jeu (GameVariantName, résolu
// depuis game_variant_id via asset_translations). Infinite (qui a pair_name) est inchangé : la
// source pair est préférée. Aucun gating par titre — c'est une résolution de données.
func squadModeUI(m domain.SquadMatchRow) string {
	loc := m.UILocale
	if loc == "" {
		loc = i18n.Default
	}
	src := m.PairName.PickOptional(loc)
	if strings.TrimSpace(src) == "" {
		// Titre sans pair_name : le mode = nom de la variante de jeu.
		src = m.GameVariantName[loc]
	}
	ui := analysis.NormalizeModeLabel(src, m.MapUI)
	if analysis.IsRawAssetUUID(ui) {
		return ""
	}
	return ui
}

// computeMapBreakdown agrège les stats par carte depuis les matchs escouade.
// PerformanceAvg = moyenne des PerformanceScore non nil ; nil si aucun.
//
// Résultat trié par ordre CHRONOLOGIQUE de première apparition (firstSeen =
// StartTime minimal des matchs de la carte), tie-break MapUI pour un ordre
// déterministe — l'itération d'une map Go ne l'est pas, ce qui produisait un
// ordre aléatoire d'un appel à l'autre avant ce tri (bug latent). Même
// stratégie de tri que buildSquadMapHeatmap
// (teammates_squad_charts_sessions_maps.go), pour une cohérence d'ordre entre
// les charts teammates.02/13 et la heatmap teammates.03.
func computeMapBreakdown(matches []domain.SquadMatchRow, groups domain.GroupesDeCartes) []domain.MapBreakdownRow {
	type stats struct {
		mapUI       string
		count, wins int
		perfSum     float64
		perfCount   int
		firstSeen   time.Time
	}
	m := map[string]*stats{}
	for _, r := range matches {
		// Clé interne = groupe de l'UUID si dispo (language-agnostic ; une variante compte sous sa
		// carte de base), sinon label d'affichage.
		key := cleCarteGroupee(r.MapID, r.MapUI, groups)
		if key == "" {
			key = tsLabelUnknown
		}
		s, ok := m[key]
		if !ok {
			lbl := libelleCarteGroupee(r.MapID, r.MapUI, r.UILocale, groups)
			if lbl == "" {
				lbl = tsLabelUnknown
			}
			s = &stats{mapUI: lbl, firstSeen: r.StartTime}
			m[key] = s
		} else if r.StartTime.Before(s.firstSeen) {
			s.firstSeen = r.StartTime
		}
		s.count++
		if r.Outcome == analysis.OutcomeWin {
			s.wins++
		}
		if r.PerformanceScore != nil {
			s.perfSum += *r.PerformanceScore
			s.perfCount++
		}
	}
	result := make([]domain.MapBreakdownRow, 0, len(m))
	for mapKey, s := range m {
		row := domain.MapBreakdownRow{
			MapID:      mapKey,
			MapUI:      s.mapUI,
			MatchCount: s.count,
			WinRate:    round2(float64(s.wins) / float64(s.count)),
		}
		if s.perfCount > 0 {
			avg := round2(s.perfSum / float64(s.perfCount))
			row.PerformanceAvg = &avg
		}
		result = append(result, row)
	}
	sort.Slice(result, func(i, j int) bool {
		fi, fj := m[result[i].MapID].firstSeen, m[result[j].MapID].firstSeen
		if !fi.Equal(fj) {
			return fi.Before(fj)
		}
		return result[i].MapUI < result[j].MapUI
	})
	return result
}

// squadMapWinRate rend le taux de victoire historique du joueur principal sur la carte de la
// ligne, et le nombre de matchs qui le fondent.
//
// DEUX NIL VEULENT DIRE « PAS DE MESURE », et la cellule front affiche « — ». Jamais un zéro,
// qui se lirait « jamais gagné ici » : la carte peut simplement n'avoir aucun historique, ou
// n'être identifiée par aucune clé (`MapID` vide ET `MapName` vide). Extrait de
// buildSquadMatchHistory le 2026-08-30 pour repasser sous le seuil de 80 lignes (funlen) —
// le calcul est autonome, il ne lit que la ligne et la table.
func squadMapWinRate(m domain.SquadMatchRow, mapWR map[string][2]int) (*float64, *int) {
	if mapWR == nil {
		return nil, nil
	}
	key := m.MapID
	if key == "" {
		key = m.MapName
	}
	if key == "" {
		return nil, nil
	}
	entry, ok := mapWR[key]
	if !ok || entry[1] <= 0 {
		return nil, nil
	}
	v := round2(float64(entry[0]) / float64(entry[1]))
	total := entry[1]
	return &v, &total
}

// attachSquadReplay3D pose le repère « rejeu 3D » des lignes dont le rejeu 2D existe (HasReplay posé par
// buildSquadMatchHistory) : la lecture de la scène est en mémoire, jamais un accès disque par ligne.
func attachSquadReplay3D(rows []domain.SquadMatchHistoryRow, scene port.Replay3DAvailability) {
	for i := range rows {
		rows[i].HasReplay3D = scene.OpensIn3D(rows[i].MatchID, rows[i].HasReplay)
	}
}

// buildSquadMatchHistory construit la table historique pour teammates.11 :
// une ligne par match unique, triée par StartTime DESC. Pas de cap serveur —
// la pagination (20/page) est gérée côté client (TanStack Table).
//
// mapWR : (wins, total) par MapID sur l'historique complet du joueur
// principal — sert à injecter le taux historique par carte. Si nil ou clé
// absente, WinRateHist reste nil (la cellule front affiche "—").
//
// titleSlug : titre courant. Quand le titre ne fournit pas de MMR d'équipe
// (games.ProvidesTeamMMR=false, ex. Halo 5), TeamMMRAvg reste nil (la colonne MMR
// est masquée côté front) au lieu d'afficher un 0 trompeur.
//
// replays : ensemble des matchs ayant un artefact de rejeu 2D, résolu UNE FOIS par
// requête (nil = aucun rejeu publié sur les lignes).
// roundsDecide : table `game_variant_name -> le resultat se lit en MANCHES` (ADR 0032).
// Nil -> lecture en points, le comportement d'avant le 2026-08-29.
func buildSquadMatchHistory(
	matches []domain.SquadMatchRow, mapWR map[string][2]int, titleSlug string,
	replays port.ReplayAvailability, roundsDecide map[string]bool,
) []domain.SquadMatchHistoryRow {
	provideTeamMMR := games.ProvidesTeamMMR(titleSlug)
	seen := make(map[string]struct{}, len(matches))
	rows := make([]domain.SquadMatchHistoryRow, 0, len(matches))
	for _, m := range matches {
		if m.MatchID == "" {
			continue
		}
		if _, dup := seen[m.MatchID]; dup {
			continue
		}
		seen[m.MatchID] = struct{}{}
		// MMR (équipe / adverse / delta) : nil quand le titre ne fournit pas de MMR
		// d'équipe (Halo 5) → la colonne MMR est masquée côté front au lieu d'afficher
		// un 0 trompeur. Les trois champs partent ensemble (delta dérive des deux). Un MMR à
		// 0 (match classé abandonné) est absent (analysis.MMRKnown) : pas d'écart sans les deux.
		var teamMMR, deltaMMR, enemyMMR *float64
		if provideTeamMMR {
			teamMMR = analysis.KnownMMRValue(m.TeamMMR)
			enemyMMR = analysis.KnownMMR(m.EnemyMMR)
			if teamMMR != nil && enemyMMR != nil {
				d := *teamMMR - *enemyMMR
				deltaMMR = &d
			}
		}
		// Score de la ligne : points ou MANCHES, tranché par la source unique
		// (analysis.ReadTeamScore) — la MÊME que la vue match et l'historique, pour que les
		// trois surfaces ne puissent pas afficher trois nombres différents du même match.
		scoreLabel, scoreKind := "", ""
		if d, ok := analysis.ReadTeamScore(analysis.TeamScoreInput{
			MyPoints: m.MyTeamScore, EnemyPoints: m.EnemyTeamScore,
			MyRoundsWon: m.MyRoundsWon, EnemyRoundsWon: m.EnemyRoundsWon,
			RoundsTotal:  m.RoundsTotal,
			RoundsDecide: roundsDecide[strings.TrimSpace(m.GameVariantName[i18n.Fallback])],
		}); ok {
			scoreLabel = analysis.FormatTeamScoreLabel(d)
			scoreKind = string(d.Kind)
		}
		winRate, winRateTotal := squadMapWinRate(m, mapWR)
		modeUI := squadModeUI(m)
		rows = append(rows, domain.SquadMatchHistoryRow{
			MatchID:      m.MatchID,
			StartTime:    m.StartTime.Format("2006-01-02T15:04:05Z"),
			MapUI:        m.MapUI,
			PlaylistName: m.PlaylistName,
			// PairName (json pair_name) = même libellé résolu que ModeUI : sert de
			// fallback front et ne doit donc jamais être un UUID.
			PairName:                modeUI,
			ModeUI:                  modeUI,
			Outcome:                 m.Outcome,
			Kills:                   m.Kills,
			Deaths:                  m.Deaths,
			Assists:                 m.Assists,
			Accuracy:                m.Accuracy,
			PerformanceScore:        m.PerformanceScore,
			TeamMMRAvg:              teamMMR,
			EnemyMMRAvg:             enemyMMR,
			DeltaMMR:                deltaMMR,
			ScoreLabel:              scoreLabel,
			ScoreKind:               scoreKind,
			HasReplay:               replays.Has(m.MatchID),
			DurationSeconds:         m.DurationSeconds,
			GameplayDurationSeconds: int(timeline.ForMatch(time.Time{}, int64(m.DurationSeconds)*1000, m.T0Ms).GameplayDurationSeconds()),
			WinRateHist:             winRate,
			WinRateHistTotal:        winRateTotal,
			SessionLabel:            m.SessionLabel,
			DominanceFlag:           m.DominanceFlag,
		})
	}
	slices.SortFunc(rows, func(a, b domain.SquadMatchHistoryRow) int {
		return cmp.Compare(b.StartTime, a.StartTime) // DESC
	})
	return rows
}

// buildMatchSeries construit la série temporelle des matchs pour un coéquipier.
func buildMatchSeries(matches []domain.SquadMatchRow) []domain.SquadMatchSeriesPoint {
	series := make([]domain.SquadMatchSeriesPoint, 0, len(matches))
	for _, m := range matches {
		series = append(series, domain.SquadMatchSeriesPoint{
			MatchID:          m.MatchID,
			StartTime:        m.StartTime.Format("2006-01-02T15:04:05Z"),
			Outcome:          m.Outcome,
			PerformanceScore: m.PerformanceScore,
			TeamMMRAvg:       analysis.KnownMMRValue(m.TeamMMR),
			SessionLabel:     m.SessionLabel,
		})
	}
	return series
}

// cleCarteGroupee rend la clé de regroupement d'une carte de l'escouade : le groupe de son identifiant (une
// variante compte sous sa carte de base), à défaut le libellé quand la ligne n'a pas d'identifiant.
func cleCarteGroupee(id, ui string, groups domain.GroupesDeCartes) string {
	if id != "" {
		return groups.Groupe(id)
	}
	return ui
}

// libelleCarteGroupee rend le libellé d'affichage dans la langue `loc` (UILocale de la ligne) : celui de la// carte de BASE pour une carte de groupe (jamais le nom d'une variante), sinon le libellé propre de la ligne.
func libelleCarteGroupee(id, ui string, loc i18n.Locale, groups domain.GroupesDeCartes) string {
	if id != "" {
		if base, ok := groups.Libelle(id, loc); ok {
			return base
		}
	}
	return ui
}
