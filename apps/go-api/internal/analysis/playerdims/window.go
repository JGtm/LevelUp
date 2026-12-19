package playerdims

import (
	"sort"
	"time"
)

// WindowKind désigne une fenêtre demandée.
type WindowKind string

// Fenêtres proposées ; Window90d est le défaut.
const (
	Window30d    WindowKind = "30d"
	Window90d    WindowKind = "90d"
	WindowSeason WindowKind = "season"
	Window12m    WindowKind = "12m"
)

// DefaultWindow est la fenêtre servie sans demande explicite.
const DefaultWindow = Window90d

// ParseWindow reconnaît une fenêtre demandée ; vide donne DefaultWindow, le reste est refusé.
func ParseWindow(s string) (WindowKind, bool) {
	switch WindowKind(s) {
	case "":
		return DefaultWindow, true
	case Window30d, Window90d, WindowSeason, Window12m:
		return WindowKind(s), true
	}
	return "", false
}

// Range est un intervalle [From, To] en UTC.
type Range struct {
	From, To time.Time
}

// LookbackStart est la date la plus ancienne que lisent les mesures.
func LookbackStart(now time.Time) time.Time {
	return now.UTC().AddDate(0, -MaxLookbackMonths, 0)
}

const (
	days30 = 30
	days90 = 90
)

// ResolveRange rend l'intervalle d'une fenêtre. seasonStart est le début de la saison courante (nil :
// inconnu, la saison retombe sur 90 jours). Le début ne remonte jamais avant LookbackStart.
func ResolveRange(kind WindowKind, now time.Time, seasonStart *time.Time) Range {
	now = now.UTC()
	from := now.AddDate(0, 0, -days90)
	switch kind {
	case Window30d:
		from = now.AddDate(0, 0, -days30)
	case Window12m:
		from = LookbackStart(now)
	case WindowSeason:
		if seasonStart != nil && !seasonStart.IsZero() {
			from = seasonStart.UTC()
		}
	}
	if floor := LookbackStart(now); from.Before(floor) {
		from = floor
	}
	return Range{From: from, To: now}
}

// Selection est le résultat du choix des matchs d'une fenêtre.
type Selection struct {
	// Matches sont les matchs retenus, du plus ancien au plus récent.
	Matches []MatchRef
	// Range est l'intervalle effectif : celui demandé, ou, après élargissement, du premier match retenu à To.
	Range Range
	// Widened est vrai quand la fenêtre demandée comptait moins de MinMatchesForProfile matchs et que la
	// sélection a été élargie aux WidenedMatchCount derniers matchs des MaxLookbackMonths derniers mois.
	Widened bool
	// EnoughData est faux quand même élargie, la sélection compte moins de MinMatchesForProfile matchs.
	EnoughData bool
}

// SelectMatches choisit les matchs d'une fenêtre. `all` peut être dans n'importe quel ordre et déborder.
func SelectMatches(all []MatchRef, r Range, now time.Time) Selection {
	floor := LookbackStart(now)
	sorted := make([]MatchRef, 0, len(all))
	for _, m := range all {
		if !m.StartedAt.Before(floor) && !m.StartedAt.After(r.To) {
			sorted = append(sorted, m)
		}
	}
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].StartedAt.Before(sorted[j].StartedAt) })
	inWindow := matchesFrom(sorted, r.From)
	if len(inWindow) >= MinMatchesForProfile {
		return Selection{Matches: inWindow, Range: r, EnoughData: true}
	}
	pool := sorted
	if len(pool) > WidenedMatchCount {
		pool = pool[len(pool)-WidenedMatchCount:]
	}
	widened := len(pool) > len(inWindow)
	if !widened {
		return Selection{Matches: inWindow, Range: r}
	}
	return Selection{
		Matches:    pool,
		Range:      Range{From: pool[0].StartedAt, To: r.To},
		Widened:    true,
		EnoughData: len(pool) >= MinMatchesForProfile,
	}
}

// PreviousMatches rend les matchs de la fenêtre précédente de même durée que `r`. Elle doit tenir dans
// les MaxLookbackMonths derniers mois, sinon aucun match n'est rendu : les mesures du film ne remontent
// pas plus loin.
func PreviousMatches(all []MatchRef, r Range, now time.Time) []MatchRef {
	from := r.From.Add(-r.To.Sub(r.From))
	if from.Before(LookbackStart(now)) {
		return nil
	}
	var out []MatchRef
	for _, m := range all {
		if !m.StartedAt.Before(from) && m.StartedAt.Before(r.From) {
			out = append(out, m)
		}
	}
	return out
}

// matchesFrom rend les matchs, déjà triés, qui commencent à `from` ou après.
func matchesFrom(sorted []MatchRef, from time.Time) []MatchRef {
	i := sort.Search(len(sorted), func(i int) bool { return !sorted[i].StartedAt.Before(from) })
	return sorted[i:]
}

// CountInRange compte les matchs de la période demandée, sans élargissement : ceux qui commencent entre
// `r.From` et `r.To` et pas avant le plancher de lecture. C'est le compte que le sélecteur de périmètre
// affiche, le même pour tous les périmètres.
func CountInRange(all []MatchRef, r Range, now time.Time) int {
	floor := LookbackStart(now)
	n := 0
	for _, m := range all {
		if !m.StartedAt.Before(floor) && !m.StartedAt.Before(r.From) && !m.StartedAt.After(r.To) {
			n++
		}
	}
	return n
}
