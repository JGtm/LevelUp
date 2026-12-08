package teammates

import (
	"context"
	"errors"
	"testing"

	"levelup/go-api/internal/analysis/roletimeline"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/games"
)

type roleTimelineFake struct {
	temps    map[string]map[string]roletimeline.PlayerTime
	err      error
	vusIDs   []string
	vusXUIDs []string
	n        int
}

func (f *roleTimelineFake) LoadRoleTime(_ context.Context, ids, xuids []string) (map[string]map[string]roletimeline.PlayerTime, error) {
	f.n++
	f.vusIDs, f.vusXUIDs = ids, xuids
	return f.temps, f.err
}

func (f *roleTimelineFake) LoadRolePasses(_ context.Context, _ []string) (map[string]bool, error) {
	f.n++
	return nil, f.err
}

func (f *roleTimelineFake) LoadMatchRoles(_ context.Context, _ string) (roletimeline.MatchRoles, error) {
	f.n++
	return roletimeline.MatchRoles{}, f.err
}

func TestBuildSquadRoleTime_JoueurPuisMembres_UneLecture(t *testing.T) {
	rows := []domain.SquadMatchRow{{MatchID: "m1"}, {MatchID: "m2"}, {MatchID: "m3"}}
	f := &roleTimelineFake{temps: map[string]map[string]roletimeline.PlayerTime{
		"m1": {"xu1": {XUID: "xu1", MVPMS: 30_000, RankedMS: 300_000}, "xu2": {XUID: "xu2", LVPMS: 30_000, RankedMS: 300_000}},
		"m3": {"xu1": {XUID: "xu1", MVPMS: 60_000, RankedMS: 200_000}},
	}}
	s := &TeammatesService{gamertag: "Moi", roleTimelineRepo: f}
	membres := []domain.TeammateRow{{Gamertag: "Ami", XUID: strPtr("xu2")}, {Gamertag: "Absent", XUID: strPtr("xu3")}, {Gamertag: "SansXuid"}}
	got := s.buildSquadRoleTime(context.Background(), rows, "xu1", membres)

	if f.n != 1 || len(f.vusIDs) != 3 || len(f.vusXUIDs) != 3 {
		t.Fatalf("une lecture bornée attendue : %d lectures, ids=%v xuids=%v", f.n, f.vusIDs, f.vusXUIDs)
	}
	if len(got) != 2 || got[0].XUID != "xu1" || got[0].Gamertag != "Moi" || got[1].XUID != "xu2" || got[1].Gamertag != "Ami" {
		t.Fatalf("membres %+v : le joueur de la page puis les membres mesurés, xu3 sans match mesuré absent", got)
	}
	if got[0].RoleTime != (domain.RoleTime{MVPMS: 90_000, RankedMS: 500_000, Matches: 2}) {
		t.Errorf("joueur de la page %+v", got[0].RoleTime)
	}
	if got[1].RoleTime != (domain.RoleTime{LVPMS: 30_000, RankedMS: 300_000, Matches: 1}) {
		t.Errorf("membre %+v", got[1].RoleTime)
	}
}

func TestBuildSquadRoleTime_Degradations(t *testing.T) {
	rows := []domain.SquadMatchRow{{MatchID: "m1"}}
	for nom, c := range map[string]struct {
		s    *TeammatesService
		rows []domain.SquadMatchRow
	}{
		"titre sans la capacité": {&TeammatesService{}, rows},
		"capability absente":     {&TeammatesService{roleTimelineRepo: &roleTimelineFake{err: games.ErrCapabilityNotSupported}}, rows},
		"lecture en échec":       {&TeammatesService{roleTimelineRepo: &roleTimelineFake{err: errors.New("boom")}}, rows},
		"aucun match mesuré":     {&TeammatesService{roleTimelineRepo: &roleTimelineFake{}}, rows},
		"population vide":        {&TeammatesService{roleTimelineRepo: &roleTimelineFake{}}, nil},
	} {
		t.Run(nom, func(t *testing.T) {
			if got := c.s.buildSquadRoleTime(context.Background(), c.rows, "xu1", nil); got != nil {
				t.Fatalf("liste vide attendue : %+v", got)
			}
		})
	}
}
