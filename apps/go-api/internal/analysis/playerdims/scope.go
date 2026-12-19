package playerdims

// Scope désigne le périmètre des matchs d'un profil : tous, les seuls matchs classés, ou les seuls matchs
// sociaux (ni classés ni Firefight). Chaque partie du profil se calcule sur les matchs du périmètre.
type Scope string

// Périmètres servis ; ScopeAll est le défaut.
const (
	ScopeAll    Scope = "all"
	ScopeRanked Scope = "ranked"
	ScopeSocial Scope = "social"
)

// DefaultScope est le périmètre servi sans demande explicite.
const DefaultScope = ScopeAll

// AllScopes rend les périmètres dans l'ordre de présentation.
func AllScopes() []Scope { return []Scope{ScopeAll, ScopeRanked, ScopeSocial} }

// ParseScope reconnaît un périmètre demandé ; vide donne DefaultScope, le reste est refusé.
func ParseScope(s string) (Scope, bool) {
	switch Scope(s) {
	case "":
		return DefaultScope, true
	case ScopeAll, ScopeRanked, ScopeSocial:
		return Scope(s), true
	}
	return "", false
}

// MatchKind est la nature d'un match, décidée par le stockage avec le prédicat de playlist du projet.
type MatchKind string

// Natures de match. MatchKindOther regroupe ce qui n'est ni classé ni social (Firefight).
const (
	MatchKindRanked MatchKind = "ranked"
	MatchKindSocial MatchKind = "social"
	MatchKindOther  MatchKind = "other"
)

// Includes dit si un match de nature `k` appartient au périmètre.
func (s Scope) Includes(k MatchKind) bool {
	switch s {
	case ScopeRanked:
		return k == MatchKindRanked
	case ScopeSocial:
		return k == MatchKindSocial
	}
	return true
}

// FilterByScope rend les matchs du périmètre, dans leur ordre.
func FilterByScope(all []MatchRef, s Scope) []MatchRef {
	if s == ScopeAll {
		return all
	}
	out := make([]MatchRef, 0, len(all))
	for _, m := range all {
		if s.Includes(m.Kind) {
			out = append(out, m)
		}
	}
	return out
}
