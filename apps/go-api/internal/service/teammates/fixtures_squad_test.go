package teammates

import (
	"context"
	"errors"
	"sync"
	"time"

	"levelup/go-api/internal/analysis/narrative"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/games"
	"levelup/go-api/internal/games/canonical"
	"levelup/go-api/internal/platform/duckdb/sharedprovider"
	"levelup/go-api/internal/platform/readbusy"
	"levelup/go-api/internal/port"
)

// fixtures_squad_test.go — fixtures de test dupliquées de service/squad_service_v2_test.go
// (K3b : packages de test disjoints après extraction du sous-package teammates).

// fakeSquadLoader mock de squadagg.SquadV2Loader pour les tests.
type fakeSquadLoader struct {
	mu       sync.Mutex
	rowsByGT map[string][]canonical.PlayerMatchRow
	errByGT  map[string]error
	calls    []string // gamertags appeles dans l'ordre
	// avecExclus : par gamertag, IncludeExcluded reçu.
	avecExclus map[string]bool
	delayPerGT time.Duration
	// modelByGT : si renseigné, LoadPlayerAssistsModel retourne ce modèle personnel
	// pour le gamertag (tous modes). Sert les tests d'écart au FDA attendu (D8).
	modelByGT map[string]*domain.PlayerAssistsModel
	// sharedByXUID : lignes de la base partagée seule par xuid (LoadSharedFor).
	sharedByXUID map[string][]canonical.PlayerMatchRow
	// sharedCalls : gamertags lus par LoadSharedFor, dans l'ordre.
	sharedCalls []string
	// sharedErr : si non nil, LoadSharedFor échoue avec elle.
	sharedErr error
	// popCoef : si ok, LoadPopulationalAssistsCoef retourne ce fallback (tous modes).
	popCoef *struct{ slope, intercept float64 }
}

func (f *fakeSquadLoader) LoadPlayerAssistsModel(
	_ context.Context, _, gamertag, _ string,
) (*domain.PlayerAssistsModel, error) {
	if f.modelByGT != nil {
		return f.modelByGT[gamertag], nil
	}
	return nil, nil
}

func (f *fakeSquadLoader) LoadPopulationalAssistsCoef(
	_ context.Context, _, _ string,
) (float64, float64, bool, error) {
	if f.popCoef != nil {
		return f.popCoef.slope, f.popCoef.intercept, true, nil
	}
	return 0, 0, false, nil
}

func (f *fakeSquadLoader) LoadFor(
	ctx context.Context,
	_, gamertag string,
	filters port.PlayerMatchFilters,
) ([]canonical.PlayerMatchRow, error) {
	f.mu.Lock()
	f.calls = append(f.calls, gamertag)
	if f.avecExclus == nil {
		f.avecExclus = map[string]bool{}
	}
	f.avecExclus[gamertag] = filters.IncludeExcluded
	f.mu.Unlock()
	if f.delayPerGT > 0 {
		time.Sleep(f.delayPerGT)
	}
	if err, ok := f.errByGT[gamertag]; ok {
		// Comme le fournisseur de la base partagée : l'expiration est signalée à la requête.
		if errors.Is(err, sharedprovider.ErrSwapTimeout) {
			readbusy.Mark(ctx)
		}
		return nil, err
	}
	return f.rowsByGT[gamertag], nil
}

func (f *fakeSquadLoader) LoadHighlightEvents(
	_ context.Context, _ string, _ port.HighlightEventFilters,
) ([]canonical.HighlightEvent, error) {
	return nil, games.ErrCapabilityNotSupported
}

func (f *fakeSquadLoader) LoadWeaponKills(
	_ context.Context, _ string, _ port.WeaponKillFilters,
) ([]port.WeaponKillRow, error) {
	return nil, games.ErrCapabilityNotSupported
}

func (f *fakeSquadLoader) LoadKillMechanics(
	_ context.Context, _ string, _ port.WeaponKillFilters,
) ([]port.KillMechanicsRow, error) {
	return nil, nil
}

func (f *fakeSquadLoader) LoadMedals(
	_ context.Context, _ string, _ port.MedalsByXUIDFilters,
) ([]port.MedalRow, error) {
	return nil, games.ErrCapabilityNotSupported
}

func (f *fakeSquadLoader) LoadEmblemURLs(
	_ context.Context, _ string, _ []string,
) map[string]string {
	return nil
}

func (f *fakeSquadLoader) LoadMapStatsForSquad(
	_ context.Context, _, _ string, _ []string,
) (map[string]domain.MapSquadStats, error) {
	return nil, nil
}

// fakeObjectiveTeamRepo mock de port.ObjectiveTeamRepository (axe Objectif du radar synergie).
// rows : lignes des deux camps par match ; xuids : identités par gamertag ; les compteurs de
// requêtes prouvent qu'il n'y a pas de lecture par joueur ni par match.
type fakeObjectiveTeamRepo struct {
	rows         map[string][]narrative.ObjectiveTeamRow
	xuids        map[string][]string
	err          error
	rowsCalls    int
	aliasCalls   int
	askedMatches []string
}

func (f *fakeObjectiveTeamRepo) LoadObjectiveTeamRows(
	_ context.Context, matchIDs []string,
) (map[string][]narrative.ObjectiveTeamRow, error) {
	f.rowsCalls++
	f.askedMatches = matchIDs
	return f.rows, f.err
}

func (f *fakeObjectiveTeamRepo) XUIDsByGamertag(
	_ context.Context, _ []string,
) (map[string][]string, error) {
	f.aliasCalls++
	return f.xuids, f.err
}

// rowWithStats construit une PlayerMatchRow avec les stats Self renseignées.
func rowWithStats(matchID string, ts time.Time, outcome canonical.Outcome,
	kills, deaths, assists, timePlayed int, accuracy float64,
	performanceScore float64,
) canonical.PlayerMatchRow {
	k, d, a, tp := kills, deaths, assists, timePlayed
	acc := accuracy
	perf := performanceScore
	return canonical.PlayerMatchRow{
		Summary: canonical.MatchSummary{
			MatchID:      matchID,
			StartedAtUTC: ts,
			Outcome:      outcome,
		},
		Self: canonical.MatchParticipant{
			Outcome:    outcome,
			Kills:      &k,
			Deaths:     &d,
			Assists:    &a,
			TimePlayed: &tp,
			Accuracy:   &acc,
		},
		Enrichment: canonical.PlayerMatchEnrichment{
			PerformanceScore: &perf,
		},
	}
}

// rowWithStatsXUID est rowWithStats avec un xuid renseigne sur Self.Identity.
func rowWithStatsXUID(xuid, matchID string, ts time.Time, outcome canonical.Outcome,
	kills, deaths, assists, timePlayed int, accuracy float64, perfScore float64,
) canonical.PlayerMatchRow {
	row := rowWithStats(matchID, ts, outcome, kills, deaths, assists, timePlayed, accuracy, perfScore)
	row.Self.Identity.XUID = xuid
	return row
}

// LoadSharedFor rend les lignes de la base partagée seule du xuid (sharedByXUID) ; sans table
// câblée, la capacité est absente comme dans un titre sans base partagée.
func (f *fakeSquadLoader) LoadSharedFor(
	_ context.Context, _, xuid, gamertag string, _ port.PlayerMatchFilters,
) ([]canonical.PlayerMatchRow, error) {
	f.mu.Lock()
	f.sharedCalls = append(f.sharedCalls, gamertag)
	f.mu.Unlock()
	if f.sharedErr != nil {
		return nil, f.sharedErr
	}
	if f.sharedByXUID == nil {
		return nil, games.ErrCapabilityNotSupported
	}
	return f.sharedByXUID[xuid], nil
}
