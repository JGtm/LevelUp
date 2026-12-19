package highlights

import (
	"sort"
	"strings"

	"levelup/go-api/internal/domain"
)

// scope_sort.go — LE TRI ET LA PAGINATION DE LA LISTE DES TEMPS FORTS D'UN PÉRIMÈTRE.
//
// Le tri est serveur : la page ne grossit pas avec l'historique. Les colonnes du match se trient sur leur
// valeur sous-jacente, jamais sur le libellé ; une valeur absente (FDA ou performance non calculés) se range
// en dernier dans les deux sens. À valeur égale, l'ordre est celui de l'Explorer puis du rejeu : match le plus
// récent d'abord, moments dans l'ordre du temps.

// sortRecords range `records` selon `field` et `dir` (champs : [domain.HighlightsSortFields]). Champ vide :
// la date du match ; sens vide : décroissant pour la date, croissant pour les autres champs.
func sortRecords(records []domain.HighlightsScopeRecord, field, dir string) {
	if field == "" {
		field = domain.HighlightsSortStartTime
	}
	desc := dir == domain.HighlightsSortDesc || (dir == "" && field == domain.HighlightsSortStartTime)
	sort.SliceStable(records, func(i, j int) bool {
		a, b := records[i], records[j]
		if c := compareByField(a, b, field, desc); c != 0 {
			return c < 0
		}
		return tieBreak(a, b)
	})
}

// tieBreak : à valeur égale, le match le plus récent d'abord, puis l'ordre du rejeu.
func tieBreak(a, b domain.HighlightsScopeRecord) bool {
	if !a.Match.StartTime.Equal(b.Match.StartTime) {
		return a.Match.StartTime.After(b.Match.StartTime)
	}
	if a.Match.MatchID != b.Match.MatchID {
		return a.Match.MatchID < b.Match.MatchID
	}
	if a.Moment.StartReplayMs != b.Moment.StartReplayMs {
		return a.Moment.StartReplayMs < b.Moment.StartReplayMs
	}
	return a.Moment.XUID < b.Moment.XUID
}

// compareByField rend le signe de l'ordre de a et b sur `field`, sens `desc` appliqué ; 0 = égalité.
func compareByField(a, b domain.HighlightsScopeRecord, field string, desc bool) int {
	switch field {
	case domain.HighlightsSortMap:
		return directed(compareText(deref(a.Match.MapUI), deref(b.Match.MapUI)), desc)
	case domain.HighlightsSortMode:
		return directed(compareText(deref(a.Match.ModeUI), deref(b.Match.ModeUI)), desc)
	case domain.HighlightsSortOutcome:
		return directed(compareOrdered(a.Match.OutcomeCode, b.Match.OutcomeCode), desc)
	case domain.HighlightsSortKills:
		return directed(compareOrdered(a.Match.Kills, b.Match.Kills), desc)
	case domain.HighlightsSortDeaths:
		return directed(compareOrdered(a.Match.Deaths, b.Match.Deaths), desc)
	case domain.HighlightsSortAssists:
		return directed(compareOrdered(a.Match.Assists, b.Match.Assists), desc)
	case domain.HighlightsSortKDA:
		return compareNullable(a.Match.KDA, b.Match.KDA, desc)
	case domain.HighlightsSortPerf:
		return compareNullable(intAsFloat(a.Match.PerformanceScoreRelative), intAsFloat(b.Match.PerformanceScoreRelative), desc)
	case domain.HighlightsSortMoment:
		return directed(compareOrdered(momentClock(a.Moment), momentClock(b.Moment)), desc)
	case domain.HighlightsSortKind:
		return directed(compareText(a.Moment.KindLabel, b.Moment.KindLabel), desc)
	case domain.HighlightsSortPlayer:
		return directed(compareText(a.Moment.Gamertag, b.Moment.Gamertag), desc)
	case domain.HighlightsSortClipDuration:
		return directed(compareOrdered(momentSpanMs(a.Moment), momentSpanMs(b.Moment)), desc)
	case domain.HighlightsSortScore:
		return directed(compareOrdered(a.Moment.Score, b.Moment.Score), desc)
	default: // start_time
		return directed(compareTime(a, b), desc)
	}
}

// momentSpanMs : la durée d'un moment sur l'axe du rejeu ; la durée d'un clip en est une fonction croissante.
func momentSpanMs(m domain.HighlightMoment) int64 { return m.EndReplayMs - m.StartReplayMs }

func compareTime(a, b domain.HighlightsScopeRecord) int {
	switch {
	case a.Match.StartTime.Before(b.Match.StartTime):
		return -1
	case a.Match.StartTime.After(b.Match.StartTime):
		return 1
	}
	return 0
}

// momentClock : l'instant du moment, au chrono du match quand il est connu, sinon sur l'axe du rejeu.
func momentClock(m domain.HighlightMoment) int64 {
	if m.StartMatchMs != nil {
		return *m.StartMatchMs
	}
	return m.StartReplayMs
}

func directed(c int, desc bool) int {
	if desc {
		return -c
	}
	return c
}

func compareOrdered[T int | int64 | float64](a, b T) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

func compareText(a, b string) int {
	return strings.Compare(strings.ToLower(a), strings.ToLower(b))
}

// compareNullable range les valeurs absentes en dernier quel que soit le sens.
func compareNullable(a, b *float64, desc bool) int {
	switch {
	case a == nil && b == nil:
		return 0
	case a == nil:
		return 1
	case b == nil:
		return -1
	}
	return directed(compareOrdered(*a, *b), desc)
}

func intAsFloat(v *int) *float64 {
	if v == nil {
		return nil
	}
	f := float64(*v)
	return &f
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// paginateRecords rend la page demandée et ses métadonnées. Page hors bornes : la dernière ; liste vide :
// page 1 sans ligne.
func paginateRecords(records []domain.HighlightsScopeRecord, req domain.PaginationRequest) ([]domain.HighlightsScopeRecord, domain.PaginationMeta) {
	size := req.PageSize
	if size <= 0 {
		size = domain.DefaultHighlightsPageSize
	}
	total := len(records)
	pages := max(1, (total+size-1)/size)
	page := min(max(req.Page, 1), pages)
	start := min((page-1)*size, total)
	end := min(start+size, total)
	out := make([]domain.HighlightsScopeRecord, end-start)
	copy(out, records[start:end])
	return out, domain.PaginationMeta{
		Total: total, Page: page, PageSize: size, HasNext: page < pages, HasPrev: page > 1,
	}
}
