package service

import (
	"context"
	"errors"
	"testing"

	"levelup/go-api/internal/analysis/roletimeline"
	"levelup/go-api/internal/domain"
)

func sessionAvecRoles(temps map[string]map[string]roletimeline.PlayerTime) (*SessionPageService, *roleTimelineFake) {
	f := &roleTimelineFake{temps: temps}
	s := &SessionPageService{}
	s.sessionXUID = "xu1"
	s.roleTimelineRepo = f
	return s, f
}

func TestAttachSessionRoleTime_SommeDesMatchsMesuresParSession(t *testing.T) {
	s, f := sessionAvecRoles(map[string]map[string]roletimeline.PlayerTime{
		"m1": {"xu1": {XUID: "xu1", MVPMS: 30_000, RankedMS: 300_000}},
		"m3": {"xu1": {XUID: "xu1", MVPMS: 60_000, LVPMS: 30_000, RankedMS: 400_000}},
		// m2 non mesuré ; c1 mesuré, c2 non.
		"c1": {"xu1": {XUID: "xu1", LVPMS: 90_000, RankedMS: 500_000}},
	})
	resp := reponseDeTest()
	s.attachSessionRoleTime(context.Background(), resp)

	if f.nbLectures != 1 || len(f.vusIDs) != 5 || len(f.vusXUIDs) != 1 || f.vusXUIDs[0] != "xu1" {
		t.Errorf("%d lecture(s) de %v pour %v : attendu une seule, des 5 matchs des deux sessions, pour xu1",
			f.nbLectures, f.vusIDs, f.vusXUIDs)
	}
	want := domain.RoleTime{MVPMS: 90_000, LVPMS: 30_000, RankedMS: 700_000, Matches: 2}
	if got := resp.CurrentSession.RoleTime; got == nil || *got != want {
		t.Errorf("session affichée : %+v, attendu %+v (m2 non mesuré hors somme)", got, want)
	}
	wantCmp := domain.RoleTime{LVPMS: 90_000, RankedMS: 500_000, Matches: 1}
	if got := resp.CompareSession.RoleTime; got == nil || *got != wantCmp {
		t.Errorf("session comparée : %+v, attendu %+v", got, wantCmp)
	}
}

func TestAttachSessionRoleTime_AucunMatchMesure_ChampAbsent(t *testing.T) {
	s, _ := sessionAvecRoles(map[string]map[string]roletimeline.PlayerTime{
		"c1": {"xu1": {XUID: "xu1", RankedMS: 1}},
	})
	resp := reponseDeTest()
	s.attachSessionRoleTime(context.Background(), resp)
	if resp.CurrentSession.RoleTime != nil {
		t.Errorf("session sans match mesuré : %+v, jamais un zéro", resp.CurrentSession.RoleTime)
	}
	if resp.CompareSession.RoleTime == nil {
		t.Error("la session comparée mesurée garde son bloc")
	}
}

func TestAttachSessionRoleTime_Degradations(t *testing.T) {
	for nom, s := range map[string]*SessionPageService{
		"sans lecteur":     {},
		"lecture en échec": {sessionBlocksDeps: sessionBlocksDeps{sessionXUID: "xu1", roleTimelineRepo: &roleTimelineFake{err: errors.New("boom")}}},
		"sans joueur":      {sessionBlocksDeps: sessionBlocksDeps{roleTimelineRepo: &roleTimelineFake{}}},
	} {
		t.Run(nom, func(t *testing.T) {
			resp := reponseDeTest()
			s.attachSessionRoleTime(context.Background(), resp)
			if resp.CurrentSession.RoleTime != nil || resp.CompareSession.RoleTime != nil {
				t.Errorf("aucun bloc attendu : %+v / %+v", resp.CurrentSession.RoleTime, resp.CompareSession.RoleTime)
			}
		})
	}
}

func TestAttachSessionRoleTimeStatus_CauseDuVide(t *testing.T) {
	// m2 a un film lu mais non mesurable ; c1 et c2 n'ont aucune passe.
	s, f := sessionAvecRoles(nil)
	f.passes = map[string]bool{"m2": false}
	resp := reponseDeTest()
	s.attachSessionRoleTimeStatus(context.Background(), resp)
	if got := resp.CurrentSession.RoleTimeStatus; got != domain.RoleTimelineUnmeasured {
		t.Errorf("session affichée : %q, attendu %q (film lu, non mesurable)", got, domain.RoleTimelineUnmeasured)
	}
	if got := resp.CompareSession.RoleTimeStatus; got != domain.RoleTimelineNoFilm {
		t.Errorf("session comparée : %q, attendu %q (aucun film)", got, domain.RoleTimelineNoFilm)
	}
	if f.nbLectures != 1 || len(f.vusIDs) != 5 {
		t.Errorf("%d lecture(s) de %v : attendu une seule, des 5 matchs sans mesure", f.nbLectures, f.vusIDs)
	}
}

func TestAttachSessionRoleTimeStatus_MesureeSansLecture(t *testing.T) {
	s, f := sessionAvecRoles(nil)
	resp := reponseDeTest()
	resp.CurrentSession.RoleTime = &domain.RoleTime{Matches: 1}
	resp.CompareSession.RoleTime = &domain.RoleTime{Matches: 1}
	s.attachSessionRoleTimeStatus(context.Background(), resp)
	if resp.CurrentSession.RoleTimeStatus != domain.RoleTimelineMeasured || resp.CompareSession.RoleTimeStatus != domain.RoleTimelineMeasured {
		t.Errorf("statuts : %q / %q, attendu measured", resp.CurrentSession.RoleTimeStatus, resp.CompareSession.RoleTimeStatus)
	}
	if f.nbLectures != 0 {
		t.Errorf("%d lecture(s) : aucune attendue quand tout est mesuré", f.nbLectures)
	}
}

func TestAttachSessionRoleTimeStatus_Degradations(t *testing.T) {
	for nom, s := range map[string]*SessionPageService{
		"sans lecteur":     {},
		"lecture en échec": {sessionBlocksDeps: sessionBlocksDeps{sessionXUID: "xu1", roleTimelineRepo: &roleTimelineFake{err: errors.New("boom")}}},
		"sans joueur":      {sessionBlocksDeps: sessionBlocksDeps{roleTimelineRepo: &roleTimelineFake{}}},
	} {
		t.Run(nom, func(t *testing.T) {
			resp := reponseDeTest()
			s.attachSessionRoleTimeStatus(context.Background(), resp)
			if resp.CurrentSession.RoleTimeStatus != "" || resp.CompareSession.RoleTimeStatus != "" {
				t.Errorf("aucun statut attendu : %q / %q", resp.CurrentSession.RoleTimeStatus, resp.CompareSession.RoleTimeStatus)
			}
		})
	}
}

// Une passe mesurée sans ligne du joueur n'est pas un film illisible : `player_absent`.
func TestAttachSessionRoleTimeStatus_PasseMesureeSansLigneDuJoueur(t *testing.T) {
	s, f := sessionAvecRoles(nil)
	f.passes = map[string]bool{"m1": true, "c1": false}
	resp := reponseDeTest()
	s.attachSessionRoleTimeStatus(context.Background(), resp)
	if got := resp.CurrentSession.RoleTimeStatus; got != domain.RoleTimelinePlayerAbsent {
		t.Errorf("session affichée : %q, attendu %q (passe mesurée, joueur absent)", got, domain.RoleTimelinePlayerAbsent)
	}
	if got := resp.CompareSession.RoleTimeStatus; got != domain.RoleTimelineUnmeasured {
		t.Errorf("session comparée : %q, attendu %q (passe non mesurable)", got, domain.RoleTimelineUnmeasured)
	}
}

// Une lecture des temps en échec ne se déguise pas en cause : malgré des passes lisibles, aucun statut n'est servi.
func TestAttachSessionRoles_LectureDesTempsEnEchec_AucunStatut(t *testing.T) {
	s, f := sessionAvecRoles(nil)
	f.errTemps = errors.New("boom")
	f.passes = map[string]bool{"m1": true}
	resp := reponseDeTest()
	s.attachSessionRoles(context.Background(), resp)
	if resp.CurrentSession.RoleTimeStatus != "" || resp.CompareSession.RoleTimeStatus != "" {
		t.Errorf("statuts %q / %q : aucun attendu quand la lecture des temps échoue",
			resp.CurrentSession.RoleTimeStatus, resp.CompareSession.RoleTimeStatus)
	}
}
