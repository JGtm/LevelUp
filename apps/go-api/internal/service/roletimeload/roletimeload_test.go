package roletimeload

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"levelup/go-api/internal/analysis/roletimeline"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/games"
	"levelup/go-api/internal/port"
)

type depotFactice struct {
	temps     map[string]map[string]roletimeline.PlayerTime
	passe     roletimeline.MatchRoles
	passes    map[string]bool
	err       error
	appels    int
	idsLus    []string
	xuidsLus  []string
	matchsLus []string
}

func (d *depotFactice) LoadRoleTime(_ context.Context, ids, xuids []string) (map[string]map[string]roletimeline.PlayerTime, error) {
	d.appels++
	d.idsLus, d.xuidsLus = ids, xuids
	return d.temps, d.err
}

func (d *depotFactice) LoadRolePasses(_ context.Context, ids []string) (map[string]bool, error) {
	d.appels++
	d.idsLus = ids
	return d.passes, d.err
}

func (d *depotFactice) LoadMatchRoles(_ context.Context, id string) (roletimeline.MatchRoles, error) {
	d.appels++
	d.matchsLus = append(d.matchsLus, id)
	return d.passe, d.err
}

var _ port.RoleTimelineRepository = (*depotFactice)(nil)

func TestLoadTime_RienAPoser(t *testing.T) {
	ids := []string{"m1"}
	for nom, c := range map[string]struct {
		repo port.RoleTimelineRepository
		ids  []string
	}{
		"lecteur nil":        {nil, ids},
		"liste vide":         {&depotFactice{}, nil},
		"capability absente": {&depotFactice{err: games.ErrCapabilityNotSupported}, ids},
		"lecture en échec":   {&depotFactice{err: errors.New("boom")}, ids},
	} {
		if got, ok := LoadTime(context.Background(), c.repo, c.ids, []string{"xa"}, "test"); ok || got != nil {
			t.Errorf("%s : rien à poser attendu, obtenu ok=%v got=%v", nom, ok, got)
		}
	}
}

func TestLoadTime_UneLecture(t *testing.T) {
	d := &depotFactice{temps: map[string]map[string]roletimeline.PlayerTime{"m1": {"xa": {MVPMS: 1}}}}
	got, ok := LoadTime(context.Background(), d, []string{"m1", "m2"}, []string{"xa"}, "test")
	if !ok || got["m1"]["xa"].MVPMS != 1 || d.appels != 1 {
		t.Fatalf("une lecture attendue : ok=%v got=%v appels=%d", ok, got, d.appels)
	}
	if len(d.idsLus) != 2 || len(d.xuidsLus) != 1 {
		t.Fatalf("lecture non bornée par le périmètre : ids=%v xuids=%v", d.idsLus, d.xuidsLus)
	}
}

func TestLoadMatch_Statuts(t *testing.T) {
	mesuree := roletimeline.MatchRoles{Measured: true, SliceMS: 30_000, Estimated: true,
		Slices:  []roletimeline.Slice{{StartMS: 0, EndMS: 30_000, MVPXUID: "xa"}},
		Players: []roletimeline.PlayerTime{{XUID: "xa", MVPMS: 30_000, RankedMS: 30_000}}}
	for nom, c := range map[string]struct {
		repo   port.RoleTimelineRepository
		ok     bool
		status string
	}{
		"lecteur nil (titre sans la capacité)": {nil, false, ""},
		"capability absente":                   {&depotFactice{err: games.ErrCapabilityNotSupported}, false, ""},
		"lecture en échec":                     {&depotFactice{err: errors.New("boom")}, false, ""},
		"aucune passe":                         {&depotFactice{err: fmt.Errorf("x: %w", port.ErrNotFound)}, true, domain.RoleTimelineNoFilm},
		"passe refusée":                        {&depotFactice{passe: roletimeline.MatchRoles{Reason: roletimeline.ReasonScoreMissing}}, true, domain.RoleTimelineUnmeasured},
		"passe mesurée":                        {&depotFactice{passe: mesuree}, true, domain.RoleTimelineMeasured},
	} {
		_, status, ok := LoadMatch(context.Background(), c.repo, "m1", "test")
		if ok != c.ok || status != c.status {
			t.Errorf("%s : ok=%v status=%q, attendu ok=%v status=%q", nom, ok, status, c.ok, c.status)
		}
	}
}

func TestBlock_FormeServie(t *testing.T) {
	m := roletimeline.MatchRoles{Measured: true, SliceMS: 30_000, Estimated: true,
		Slices:  []roletimeline.Slice{{Index: 0, StartMS: 0, EndMS: 30_000, MVPXUID: "xa", LVPXUID: "xb"}},
		Players: []roletimeline.PlayerTime{{XUID: "xa", MVPMS: 30_000, RankedMS: 30_000, JoinedMS: 0}}}
	b := Block(domain.RoleTimelineMeasured, m)
	if b == nil || b.Status != domain.RoleTimelineMeasured || b.SliceMS != 30_000 || !b.Estimated {
		t.Fatalf("bloc mesuré : %+v", b)
	}
	if len(b.Slices) != 1 || b.Slices[0].LVPXUID != "xb" || len(b.Players) != 1 || b.Players[0].MVPMS != 30_000 {
		t.Fatalf("tranches ou joueurs perdus : %+v", b)
	}
	for _, st := range []string{domain.RoleTimelineNoFilm, domain.RoleTimelineUnmeasured} {
		nu := Block(st, roletimeline.MatchRoles{SliceMS: 30_000, Estimated: true})
		if nu.Status != st || nu.SliceMS != 0 || nu.Estimated || nu.Slices != nil || nu.Players != nil {
			t.Errorf("%s : statut seul attendu, obtenu %+v", st, nu)
		}
	}
}

func TestLoadPasses_RienAPoser(t *testing.T) {
	for nom, c := range map[string]struct {
		repo port.RoleTimelineRepository
		ids  []string
	}{
		"lecteur nil":        {nil, []string{"m1"}},
		"aucun match":        {&depotFactice{}, nil},
		"capability absente": {&depotFactice{err: games.ErrCapabilityNotSupported}, []string{"m1"}},
		"lecture en échec":   {&depotFactice{err: errors.New("boom")}, []string{"m1"}},
	} {
		if _, ok := LoadPasses(context.Background(), c.repo, c.ids, "test"); ok {
			t.Errorf("%s : l'appelant ne doit rien poser", nom)
		}
	}
	d := &depotFactice{passes: map[string]bool{"m1": false}}
	got, ok := LoadPasses(context.Background(), d, []string{"m1", "m2"}, "test")
	if !ok || len(got) != 1 || got["m1"] || d.appels != 1 || len(d.idsLus) != 2 {
		t.Errorf("lecture bornée attendue : %v ok=%v appels=%d ids=%v", got, ok, d.appels, d.idsLus)
	}
}
