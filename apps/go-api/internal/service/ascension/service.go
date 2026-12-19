// Package ascension assemble le profil par dimensions d'un joueur : la fenêtre, les valeurs par match du
// joueur et des autres joueurs (via port.PlayerDimsStore), le calcul pur de analysis/playerdims, puis le
// rendu localisé (libellés du catalogue de messages). Aucun SQL ici ; ce qui dépend du titre arrive par
// les capacités et le magasin injectés dans Scope.
package ascension

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"levelup/go-api/internal/analysis/playerdims"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/games"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/port"
)

// Scope réunit ce qu'il faut pour servir UN joueur : ses lectures et les capacités de son titre.
type Scope struct {
	XUID string
	Dims port.PlayerDimsStore
	// Patterns porte les lignes de matchs des contextes et de la courbe de session ; nil les omet.
	Patterns port.PatternsWindowRepository
	// Has dit si le titre porte une capacité ; inconnue = faux (une famille de film ne se suppose pas).
	Has func(games.CapabilityKey) bool
	// DamageTaken dit si le titre fournit les dégâts reçus.
	DamageTaken bool
	// KillJournal dit si le titre nomme le tueur de chaque mort (games.JournalDesMortsFiable) : la porte des
	// appuis nommés.
	KillJournal bool
	// WeaponImage rend l'URL du pictogramme d'une arme ; nil ou vide : pas d'image.
	WeaponImage func(weaponKey string) string
	// SeasonStart rend le début de la saison courante ; nil ou erreur : la fenêtre « season » retombe sur
	// la fenêtre par défaut.
	SeasonStart func(ctx context.Context) (*time.Time, error)
}

// ScopeResolver résout le joueur désigné par son slug ; une erreur se lit « joueur inconnu ».
type ScopeResolver func(ctx context.Context, slug string) (Scope, error)

// Service est le service du profil par dimensions.
type Service struct {
	resolve ScopeResolver
}

var _ port.PlayerAscensionService = (*Service)(nil)

// New construit le service.
func New(resolve ScopeResolver) *Service { return &Service{resolve: resolve} }

// Profile rend le profil du joueur sur la fenêtre demandée (vide = 90 jours), tous matchs confondus.
func (s *Service) Profile(ctx context.Context, playerSlug, window string, now time.Time) (*domain.AscensionProfile, error) {
	return s.ProfileInScope(ctx, playerSlug, window, "", now)
}

// ProfileInScope rend le profil du joueur sur la fenêtre et le périmètre demandés (vide = 90 jours, tous
// matchs). La règle des fenêtres s'applique au périmètre : sous le seuil, les derniers matchs du
// périmètre ; sous le seuil au total, profil en construction. Les paliers suivants se lisent sur les
// matchs de la fenêtre tous périmètres confondus : ils décrivent la note du joueur, pas le périmètre.
func (s *Service) ProfileInScope(ctx context.Context, playerSlug, window, scope string, now time.Time) (*domain.AscensionProfile, error) {
	kind, ok := playerdims.ParseWindow(window)
	if !ok {
		return nil, fmt.Errorf("%w: %q", port.ErrAscensionWindow, window)
	}
	sco, ok := playerdims.ParseScope(scope)
	if !ok {
		return nil, fmt.Errorf("%w: %q", port.ErrAscensionScope, scope)
	}
	sc, err := s.resolve(ctx, playerSlug)
	if err != nil {
		return nil, &port.ProgressionError{Kind: port.ProgErrPlayerNotFound, Err: err}
	}
	now = now.UTC()
	all, err := sc.Dims.PlayerMatches(ctx, sc.XUID, playerdims.LookbackStart(now), now)
	if err != nil {
		return nil, fmt.Errorf("ascension: matchs du joueur: %w", err)
	}
	rng := playerdims.ResolveRange(kind, now, s.seasonStart(ctx, sc, kind))
	selAll := playerdims.SelectMatches(all, rng, now)
	sel := selAll
	if sco != playerdims.ScopeAll {
		sel = playerdims.SelectMatches(playerdims.FilterByScope(all, sco), rng, now)
	}
	out := &domain.AscensionProfile{
		Scope:        string(sco),
		ScopeMatches: scopeCounts(all, rng, now),
		Window:       domain.AscensionWindow{From: sel.Range.From, To: sel.Range.To, Matches: len(sel.Matches), Widened: sel.Widened},
		EnoughData:   sel.EnoughData,
		Dimensions:   []domain.AscensionDimension{},
		Strengths:    []domain.AscensionHighlight{},
		ToImprove:    []domain.AscensionHighlight{},
		Levers:       []domain.AscensionLever{},
		Contexts:     []domain.AscensionContext{},
		SessionCurve: []domain.AscensionSessionPoint{},

		DimensionHistory: []domain.AscensionDimensionHistory{},
		WeaponRanges:     []domain.AscensionWeaponRange{},
	}
	if !sel.EnoughData {
		return out, nil
	}
	loc := i18n.FromContext(ctx)
	prev := playerdims.PreviousMatches(playerdims.FilterByScope(all, sco), rng, now)
	ids := matchIDs(sel.Matches, prev)
	out.Window.FilmMatches = s.filmCount(ctx, sc, sel.Matches, ids)

	in := playerdims.Input{
		XUID: sc.XUID, Current: sel.Matches, Previous: prev,
		Observations: observations(ctx, sc, ids), Defs: definitions(sc),
	}
	prof := playerdims.Build(in)
	renderProfile(out, prof, loc)
	renderHistory(out, prof, playerdims.History(in, sel.Range, playerdims.HistorySliceCount(kind, len(sel.Matches))), loc)
	out.WeaponRanges = s.weaponRanges(ctx, sc, matchIDs(sel.Matches, nil), loc)
	tierIDs := matchIDs(selAll.Matches, nil)
	var levers []domain.AscensionComponentGain
	out.NextTier, levers = s.nextTier(ctx, sc, tierIDs, loc)
	if levers != nil {
		out.Levers = withSubLevers(levers, prof, loc)
	}
	out.NextTierRanked = s.nextRankedTier(ctx, sc, tierIDs, loc)
	s.addPatterns(ctx, sc, sel, out, loc)
	return out, nil
}

// scopeCounts compte, par périmètre, les matchs de la période choisie, sans élargissement : les trois comptes
// du sélecteur portent sur la même période. L'élargissement ne s'applique qu'au contenu du profil ouvert.
func scopeCounts(all []playerdims.MatchRef, rng playerdims.Range, now time.Time) domain.AscensionScopeCounts {
	count := func(s playerdims.Scope) int {
		return playerdims.CountInRange(playerdims.FilterByScope(all, s), rng, now)
	}
	return domain.AscensionScopeCounts{All: count(playerdims.ScopeAll), Ranked: count(playerdims.ScopeRanked), Social: count(playerdims.ScopeSocial)}
}

func (s *Service) seasonStart(ctx context.Context, sc Scope, kind playerdims.WindowKind) *time.Time {
	if kind != playerdims.WindowSeason || sc.SeasonStart == nil {
		return nil
	}
	start, err := sc.SeasonStart(ctx)
	if err != nil {
		slog.WarnContext(ctx, "ascension: début de saison illisible, fenêtre par défaut", "err", err)
		return nil
	}
	return start
}

// filmCount compte, parmi les matchs de la fenêtre, ceux dont le film est lu.
func (s *Service) filmCount(ctx context.Context, sc Scope, current []playerdims.MatchRef, ids []string) int {
	if !sc.has(games.CapFilmUsageSummary) {
		return 0
	}
	films, err := sc.Dims.FilmMatchIDs(ctx, ids)
	if err != nil {
		slog.WarnContext(ctx, "ascension: matchs de film illisibles", "err", err)
		return 0
	}
	in := make(map[string]bool, len(films))
	for _, id := range films {
		in[id] = true
	}
	n := 0
	for _, m := range current {
		if in[m.MatchID] {
			n++
		}
	}
	return n
}

func (sc Scope) has(k games.CapabilityKey) bool { return sc.Has != nil && sc.Has(k) }

// definitions rend les mesures que le titre sait produire.
func definitions(sc Scope) []playerdims.MeasureDef {
	var defs []playerdims.MeasureDef
	for _, d := range playerdims.Catalog() {
		if d.Key == playerdims.MeasureDamageTakenPerDeath && !sc.DamageTaken {
			continue
		}
		if !playerdims.Served(d) {
			slog.Debug("ascension: mesure nouvelle écartée, sans verdict de validité favorable", "measure", d.Key)
			continue
		}
		defs = append(defs, d)
	}
	return defs
}

func matchIDs(a, b []playerdims.MatchRef) []string {
	ids := make([]string, 0, len(a)+len(b))
	for _, m := range a {
		ids = append(ids, m.MatchID)
	}
	for _, m := range b {
		ids = append(ids, m.MatchID)
	}
	return ids
}

// families dit quelle porte ouvre chaque famille de source : une capacité du titre, ou la fiabilité de son
// journal des morts.
var families = []struct {
	family port.DimFamily
	open   func(Scope) bool
}{
	{port.DimFamilyScoreboard, func(Scope) bool { return true }},
	{port.DimFamilyWeaponAccuracy, needs(games.CapFilmWeaponAccuracy)},
	{port.DimFamilyUsage, needs(games.CapFilmUsageSummary)},
	{port.DimFamilyPlacement, needs(games.CapFilmKillPositions)},
	{port.DimFamilyKillDistances, needs(games.CapFilmKillPositions)},
	{port.DimFamilyOutnumbered, needs(games.CapFilmKillPositions)},
	{port.DimFamilyAssists, func(sc Scope) bool { return sc.KillJournal }},
	{port.DimFamilyWeaponTiers, needs(games.CapFilmWeaponTiers)},
	{port.DimFamilyRoles, needs(games.CapFilmRoleTimeline)},
	{port.DimFamilyFlagGrabs, needs(games.CapFilmFlagGrabsNet)},
}

func needs(k games.CapabilityKey) func(Scope) bool { return func(sc Scope) bool { return sc.has(k) } }

// observations lit toutes les familles ouvertes puis les mesures dérivées, pour le profil. Une lecture en échec
// est journalisée et laissée de côté : ses mesures manquent, le reste du profil se sert.
func observations(ctx context.Context, sc Scope, ids []string) []playerdims.Observation {
	obs, failures := readObservations(ctx, sc, ids)
	for _, f := range failures {
		slog.WarnContext(ctx, "ascension: lecture de mesures illisible", "read", f.name, "err", f.err)
	}
	return obs
}

// readFailure est une lecture de mesures en échec : de quoi la journaliser, ou refuser un résultat qui s'en
// passerait.
type readFailure struct {
	name string
	err  error
}

// readObservations lit toutes les familles ouvertes puis les mesures dérivées ; chaque lecture en échec est
// rendue avec ce qui a pu être lu. Une famille que le titre ne produit pas n'est pas un échec.
func readObservations(ctx context.Context, sc Scope, ids []string) ([]playerdims.Observation, []readFailure) {
	read := port.DimRead{XUID: sc.XUID, MatchIDs: ids}
	var obs []playerdims.Observation
	var failures []readFailure
	for _, f := range families {
		if !f.open(sc) {
			continue
		}
		got, err := sc.Dims.Observations(ctx, f.family, read)
		if errors.Is(err, games.ErrCapabilityNotSupported) {
			continue
		}
		if err != nil {
			failures = append(failures, readFailure{name: string(f.family), err: err})
			continue
		}
		obs = append(obs, got...)
	}
	scoreboard := obs
	got, err := firstBloodObservations(ctx, sc, ids, scoreboard)
	if err != nil {
		failures = append(failures, readFailure{name: "first_blood", err: err})
	}
	obs = append(obs, got...)
	got, err = objectiveObservations(ctx, sc, ids)
	if err != nil {
		failures = append(failures, readFailure{name: "objectives", err: err})
	}
	obs = append(obs, got...)
	return obs, failures
}
