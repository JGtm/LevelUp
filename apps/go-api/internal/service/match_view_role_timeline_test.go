package service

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

// roleTimelineFake : un lecteur des rôles dans le temps à réponse fixe, qui note ce qu'on lui demande.
type roleTimelineFake struct {
	temps      map[string]map[string]roletimeline.PlayerTime
	passe      roletimeline.MatchRoles
	passes     map[string]bool
	err        error
	errTemps   error // échec de LoadRoleTime seul ; err échoue les deux lectures
	vusIDs     []string
	vusXUIDs   []string
	vuMatch    string
	nbLectures int
}

func (f *roleTimelineFake) LoadRoleTime(_ context.Context, ids, xuids []string) (map[string]map[string]roletimeline.PlayerTime, error) {
	f.nbLectures++
	f.vusIDs, f.vusXUIDs = ids, xuids
	if f.errTemps != nil {
		return nil, f.errTemps
	}
	return f.temps, f.err
}

func (f *roleTimelineFake) LoadRolePasses(_ context.Context, ids []string) (map[string]bool, error) {
	f.nbLectures++
	f.vusIDs = ids
	return f.passes, f.err
}

func (f *roleTimelineFake) LoadMatchRoles(_ context.Context, id string) (roletimeline.MatchRoles, error) {
	f.nbLectures++
	f.vuMatch = id
	return f.passe, f.err
}

// passeMesureeAB : deux tranches, a MVP puis b MVP dans la dernière, c LVP partout.
func passeMesureeAB() roletimeline.MatchRoles {
	return roletimeline.MatchRoles{
		Measured: true, SliceMS: 30_000, MeasuredMS: 50_000,
		Slices: []roletimeline.Slice{
			{Index: 0, StartMS: 0, EndMS: 30_000, MVPXUID: "a", LVPXUID: "c"},
			{Index: 1, StartMS: 30_000, EndMS: 50_000, MVPXUID: "b", LVPXUID: "c"},
		},
		Players: []roletimeline.PlayerTime{
			{XUID: "a", MVPMS: 30_000, RankedMS: 50_000},
			{XUID: "b", MVPMS: 20_000, RankedMS: 50_000},
			{XUID: "c", LVPMS: 50_000, RankedMS: 50_000},
		},
	}
}

func tableauBadge(mvp, lvp string) *domain.MatchTeamTab {
	rows := []domain.MatchScoreboardRow{{XUID: "a"}, {XUID: "b"}, {XUID: "c"}}
	for i := range rows {
		rows[i].IsMVP = rows[i].XUID == mvp
		rows[i].IsLVP = rows[i].XUID == lvp
	}
	return &domain.MatchTeamTab{Scoreboard: rows}
}

func TestApplyTeamRoleTimeline_MesureeEtAlignee(t *testing.T) {
	f := &roleTimelineFake{passe: passeMesureeAB()}
	s := &MatchViewService{roleTimelineRepo: f}
	team := tableauBadge("b", "c")
	s.applyTeamRoleTimeline(context.Background(), "m1", team)
	rt := team.RoleTimeline
	if rt == nil || rt.Status != domain.RoleTimelineMeasured || len(rt.Slices) != 2 || len(rt.Players) != 3 {
		t.Fatalf("bloc mesuré attendu, obtenu %+v", rt)
	}
	if f.vuMatch != "m1" || f.nbLectures != 1 {
		t.Errorf("une lecture du match m1 attendue : %q, %d lectures", f.vuMatch, f.nbLectures)
	}
	if last := rt.Slices[1]; last.MVPXUID != "b" || last.LVPXUID != "c" {
		t.Errorf("dernière tranche %+v, attendu le badge b / c", last)
	}
}

func TestApplyTeamRoleTimeline_BaseChangee_DerniereTrancheSurLeBadge(t *testing.T) {
	// Le badge servi désigne a : la passe rangée disait b. La dernière tranche et les temps suivent
	// le badge de la même réponse.
	s := &MatchViewService{roleTimelineRepo: &roleTimelineFake{passe: passeMesureeAB()}}
	team := tableauBadge("a", "c")
	s.applyTeamRoleTimeline(context.Background(), "m1", team)
	rt := team.RoleTimeline
	if rt == nil || rt.Slices[1].MVPXUID != "a" {
		t.Fatalf("dernière tranche non alignée : %+v", rt)
	}
	temps := map[string]domain.MatchRolePlayer{}
	for _, p := range rt.Players {
		temps[p.XUID] = p
	}
	if temps["a"].MVPMS != 50_000 || temps["b"].MVPMS != 0 {
		t.Errorf("temps non reportés : a=%+v b=%+v", temps["a"], temps["b"])
	}
}

func TestApplyTeamRoleTimeline_SansFilmEtNonMesure_StatutSeul(t *testing.T) {
	for nom, c := range map[string]struct {
		fake   *roleTimelineFake
		status string
	}{
		"aucune passe":  {&roleTimelineFake{err: fmt.Errorf("m1: %w", port.ErrNotFound)}, domain.RoleTimelineNoFilm},
		"passe refusée": {&roleTimelineFake{passe: roletimeline.MatchRoles{Reason: roletimeline.ReasonScoreMissing}}, domain.RoleTimelineUnmeasured},
	} {
		t.Run(nom, func(t *testing.T) {
			s := &MatchViewService{roleTimelineRepo: c.fake}
			team := tableauBadge("a", "c")
			s.applyTeamRoleTimeline(context.Background(), "m1", team)
			rt := team.RoleTimeline
			if rt == nil || rt.Status != c.status || rt.Slices != nil || rt.Players != nil {
				t.Fatalf("statut %q seul attendu, obtenu %+v", c.status, rt)
			}
		})
	}
}

func TestApplyTeamRoleTimeline_ChampAbsent(t *testing.T) {
	for nom, s := range map[string]*MatchViewService{
		"titre sans la capacité": {},
		"capability absente":     {roleTimelineRepo: &roleTimelineFake{err: games.ErrCapabilityNotSupported}},
		"lecture en échec":       {roleTimelineRepo: &roleTimelineFake{err: errors.New("boom")}},
	} {
		t.Run(nom, func(t *testing.T) {
			team := tableauBadge("a", "c")
			s.applyTeamRoleTimeline(context.Background(), "m1", team)
			if team.RoleTimeline != nil {
				t.Fatalf("champ absent attendu, obtenu %+v", team.RoleTimeline)
			}
		})
	}
}
