package service

import (
	"context"
	"errors"
	"testing"

	"levelup/go-api/internal/analysis/roletimeline"
)

func TestTrendsReadRoles_UneLectureDuJoueur(t *testing.T) {
	f := &roleTimelineFake{temps: map[string]map[string]roletimeline.PlayerTime{
		"m1": {trendsMe: {XUID: trendsMe, MVPMS: 30_000, LVPMS: 10_000, RankedMS: 300_000}},
	}}
	s := (&TrendsService{}).WithPlayerXUID(trendsMe).WithRoleTimeline(f)
	got := s.readSources(context.Background(), []string{"m1", "m2"}, "fr").roles
	if f.nbLectures != 1 || len(f.vusIDs) != 2 || len(f.vusXUIDs) != 1 || f.vusXUIDs[0] != trendsMe {
		t.Fatalf("une lecture bornée par les matchs et le joueur attendue : %d, %v, %v", f.nbLectures, f.vusIDs, f.vusXUIDs)
	}
	if len(got) != 1 || got["m1"].MVPMS != 30_000 || got["m1"].LVPMS != 10_000 || got["m1"].RankedMS != 300_000 {
		t.Fatalf("échantillons %+v, attendu m1 seul (m2 non mesuré)", got)
	}
}

func TestTrendsReadRoles_Degradations(t *testing.T) {
	for nom, s := range map[string]*TrendsService{
		"titre sans la capacité": (&TrendsService{}).WithPlayerXUID(trendsMe),
		"lecture en échec":       (&TrendsService{}).WithPlayerXUID(trendsMe).WithRoleTimeline(&roleTimelineFake{err: errors.New("boom")}),
	} {
		t.Run(nom, func(t *testing.T) {
			if got := s.readSources(context.Background(), []string{"m1"}, "fr").roles; got != nil {
				t.Fatalf("aucun échantillon attendu : %+v", got)
			}
		})
	}
}
