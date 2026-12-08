package handlers_test

// trends_roles_test.go — les deux lignes de rôle des Tendances (part MVP, part LVP) : présentes en vue
// Solo quand le titre mesure les rôles, absentes sans la capacité et absentes de la vue Escouade.
// Service Solo réel derrière le handler, dépôts simulés.

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"testing"
	"time"

	"levelup/go-api/internal/analysis/roletimeline"
	"levelup/go-api/internal/analysis/trends"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/games/canonical"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/service"
)

const rolesMe = "xuid-moi"

var rolesNow = time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)

type rolesMatchesRepo struct{ rows []canonical.PlayerMatchRow }

func (r rolesMatchesRepo) LoadPlayerMatches(context.Context, string, string, port.PlayerMatchFilters) ([]canonical.PlayerMatchRow, error) {
	return r.rows, nil
}

func (rolesMatchesRepo) InvalidatePlayer(string, string) {}

type rolesTimelineRepo struct {
	temps map[string]map[string]roletimeline.PlayerTime
}

func (r rolesTimelineRepo) LoadRoleTime(context.Context, []string, []string) (map[string]map[string]roletimeline.PlayerTime, error) {
	return r.temps, nil
}

func (rolesTimelineRepo) LoadRolePasses(context.Context, []string) (map[string]bool, error) {
	return nil, nil
}

func (rolesTimelineRepo) LoadMatchRoles(context.Context, string) (roletimeline.MatchRoles, error) {
	return roletimeline.MatchRoles{}, port.ErrNotFound
}

// rolesFixture : trois matchs solo récents ; m0 et m1 mesurés (90 s MVP et 30 s LVP sur 600 s classées).
func rolesFixture() (rolesMatchesRepo, rolesTimelineRepo) {
	var rows []canonical.PlayerMatchRow
	for i := 0; i < 3; i++ {
		rows = append(rows, canonical.PlayerMatchRow{
			Summary: canonical.MatchSummary{MatchID: fmt.Sprintf("m%d", i), StartedAtUTC: rolesNow.Add(-time.Duration(i+1) * time.Hour)},
			Self:    canonical.MatchParticipant{Outcome: canonical.OutcomeWin},
		})
	}
	temps := map[string]map[string]roletimeline.PlayerTime{
		"m0": {rolesMe: {XUID: rolesMe, MVPMS: 60_000, LVPMS: 0, RankedMS: 300_000}},
		"m1": {rolesMe: {XUID: rolesMe, MVPMS: 30_000, LVPMS: 30_000, RankedMS: 300_000}},
	}
	return rolesMatchesRepo{rows: rows}, rolesTimelineRepo{temps: temps}
}

func soloTrends(withRoles bool) port.TrendsService {
	matches, timeline := rolesFixture()
	svc := service.NewTrendsService(matches, "halo_infinite", "gt").
		WithClock(func() time.Time { return rolesNow }).
		WithPlayerXUID(rolesMe)
	if withRoles {
		svc.WithRoleTimeline(timeline)
	}
	return svc
}

// roleRows décode la réponse et rend, par clé de rôle présente, la valeur de l'horizon 365 jours.
func roleRows(t *testing.T, body []byte) map[string]*float64 {
	t.Helper()
	var resp domain.TrendsPageResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		t.Fatalf("décodage : %v", err)
	}
	out := map[string]*float64{}
	for _, ind := range resp.Indicators {
		if ind.Key != domain.TrendsKeyRoleMVPShare && ind.Key != domain.TrendsKeyRoleLVPShare {
			continue
		}
		out[ind.Key] = nil
		for _, h := range ind.Horizons {
			if h.Days == 365 {
				out[ind.Key] = h.Value
			}
		}
	}
	return out
}

func TestTrendsHandler_RolesEnVueSolo(t *testing.T) {
	w := postTrends(t, soloTrends(true), nil, `{}`)
	if w.Code != http.StatusOK {
		t.Fatalf("code %d : %s", w.Code, w.Body.String())
	}
	got := roleRows(t, w.Body.Bytes())
	mvp, lvp := got[domain.TrendsKeyRoleMVPShare], got[domain.TrendsKeyRoleLVPShare]
	if mvp == nil || lvp == nil {
		t.Fatalf("les deux lignes de rôle attendues avec une valeur : %v", got)
	}
	// Somme des durées sur la somme du temps classé des seuls matchs mesurés.
	if math.Abs(*mvp-0.15) > 1e-9 || math.Abs(*lvp-0.05) > 1e-9 {
		t.Fatalf("parts %v et %v, attendu 0,15 et 0,05", *mvp, *lvp)
	}
}

func TestTrendsHandler_RolesAbsentsSansLaCapacite(t *testing.T) {
	w := postTrends(t, soloTrends(false), nil, `{}`)
	if w.Code != http.StatusOK {
		t.Fatalf("code %d : %s", w.Code, w.Body.String())
	}
	if got := roleRows(t, w.Body.Bytes()); len(got) != 0 {
		t.Fatalf("aucune ligne de rôle attendue sans la capacité : %v", got)
	}
}

func TestTrendsHandler_RolesAbsentsEnVueEscouade(t *testing.T) {
	matches, timeline := rolesFixture()
	ms := trends.FromCanonical(matches.rows, trends.FromOptions{Loc: time.UTC})
	roles := map[string]trends.RoleSample{}
	for id, p := range timeline.temps {
		roles[id] = trends.RoleSample{MVPMS: p[rolesMe].MVPMS, LVPMS: p[rolesMe].LVPMS, RankedMS: p[rolesMe].RankedMS}
	}
	trends.AttachRoles(ms, roles)
	squad := &mockSquadTrendsService{page: trends.BuildSquad(ms, trends.SquadOptions{Options: trends.Options{Now: rolesNow, Loc: time.UTC}})}
	w := postTrendsBoth(t, &mockTrendsService{}, nil, squad, nil, squadBody)
	if w.Code != http.StatusOK || squad.calls != 1 {
		t.Fatalf("code %d, appels %d : %s", w.Code, squad.calls, w.Body.String())
	}
	if got := roleRows(t, w.Body.Bytes()); len(got) != 0 {
		t.Fatalf("aucune ligne de rôle attendue en vue Escouade : %v", got)
	}
}
