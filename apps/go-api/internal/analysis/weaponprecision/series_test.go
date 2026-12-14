package weaponprecision

import (
	"testing"

	"levelup/go-api/internal/domain"
)

func seriesInput() Input {
	return infinite(scope("m1", "m2", "m3"),
		[]domain.WeaponPrecisionRow{
			row("m1", br75, 100, 40, zh(8, 24, 8)), row("m2", br75, 50, 20, nil),
			row("m3", needler, 30, 10, zh(1, 8, 1)),
		},
		[]domain.MatchShotCounter{counter("m1", 120, 50), counter("m2", 60, 25), counter("m3", 0, 0)})
}

func TestBuildSeries_ToutesArmes(t *testing.T) {
	s := BuildSeries(seriesInput(), SeriesChoice{})
	if len(s.Weapons) != 2 || s.Weapons[0].WeaponID != br75 || s.Weapons[0].HeadState != domain.PrecisionHeadKnown ||
		s.Weapons[1].HeadState != domain.PrecisionHeadKnown {
		t.Errorf("armes : %+v", s.Weapons)
	}
	// m3 : compteur à zéro tir, pas de point.
	if len(s.Points) != 2 {
		t.Fatalf("points : %+v", s.Points)
	}
	p := s.Points[0]
	if p.Shots != 120 || p.Hits != 50 || p.HeadHits == nil || *p.HeadHits != 8 || *p.BaseHits != 40 {
		t.Errorf("point m1 : %+v", p)
	}
	if q := s.Points[1]; q.HeadHits != nil || q.BaseHits != nil {
		t.Errorf("zones inconnues sur m2 : %+v", q)
	}
}

func TestBuildSeries_ArmeChoisie(t *testing.T) {
	s := BuildSeries(seriesInput(), SeriesChoice{WeaponID: br75})
	if s.SelectedWeaponID != br75 || len(s.Points) != 2 || s.Points[0].Shots != 100 {
		t.Errorf("série BR75 : %+v", s)
	}
	// L'arme sans bonus de tête a sa part comme les autres.
	if n := BuildSeries(seriesInput(), SeriesChoice{WeaponID: needler}).Points; len(n) != 1 || n[0].HeadHits == nil || *n[0].HeadHits != 1 ||
		*n[0].BaseHits != 10 {
		t.Errorf("Needler : %+v", n)
	}
	if got := BuildSeries(seriesInput(), SeriesChoice{WeaponID: "0xABSENT"}); len(got.Points) != 0 || got.Points == nil {
		t.Errorf("arme hors périmètre : %+v", got)
	}
}

func TestBuildSeries_Halo5SansZones(t *testing.T) {
	in := seriesInput()
	in.ZonesAvailable = false
	s := BuildSeries(in, SeriesChoice{})
	if s.Weapons[0].HeadState != domain.PrecisionHeadUnavailable || s.Points[0].HeadHits != nil {
		t.Errorf("Halo 5 : %+v", s)
	}
}

// D-13 : un match dont toutes les touches sont « sans zone » garde ses touches aux zones connues mais n'a pas de
// valeur de tête (jamais 0 sur une base positive).
func TestBuildSeries_SansAucuneZoneNommee_PasDeTete(t *testing.T) {
	in := infinite(scope("m1", "m2"), []domain.WeaponPrecisionRow{
		row("m1", br75, 100, 40, zh(0, 0, 40)), row("m2", br75, 100, 40, zh(4, 30, 6)),
	}, nil)
	p := BuildSeries(in, SeriesChoice{WeaponID: br75}).Points
	if len(p) != 2 || p[0].BaseHits == nil || *p[0].BaseHits != 40 || p[0].HeadHits != nil {
		t.Errorf("match sans zone nommée : %+v", p[0])
	}
	if p[1].HeadHits == nil || *p[1].HeadHits != 4 || *p[1].BaseHits != 40 {
		t.Errorf("match à zones nommées : %+v", p[1])
	}
}

const (
	smg    = "0xSMG"
	sniper = "0xSNIPER"
	rocket = "0xROCKET"
)

// roleInput : deux armes automatiques (BR75 et SMG), un sniper et une arme hors registre.
func roleInput() Input {
	in := infinite(scope("m1", "m2", "m3"),
		[]domain.WeaponPrecisionRow{
			row("m1", br75, 100, 40, zh(8, 24, 8)), row("m1", smg, 50, 10, zh(2, 6, 2)),
			row("m2", br75, 50, 20, nil), row("m2", sniper, 10, 8, zh(5, 3, 0)),
			row("m3", smg, 20, 5, nil), row("m3", rocket, 6, 1, nil),
		}, nil)
	in.Kind = func(id string) (string, string) {
		switch id {
		case br75, smg:
			return "shoulder", "automatic"
		case sniper:
			return "scoped", "sniper"
		}
		return "", ""
	}
	return in
}

func TestBuildSeries_Role_SommeDesArmesDuRole(t *testing.T) {
	s := BuildSeries(roleInput(), SeriesChoice{Role: "automatic"})
	if s.SelectedRole != "automatic" || s.SelectedWeaponID != "" || len(s.Points) != 3 {
		t.Fatalf("série automatic : %+v", s)
	}
	p := s.Points[0]
	if p.Shots != 150 || p.Hits != 50 || p.HeadHits == nil || *p.HeadHits != 10 || *p.BaseHits != 50 {
		t.Errorf("m1 : %+v", p)
	}
	if q := s.Points[1]; q.Shots != 50 || q.Hits != 20 || q.HeadHits != nil || q.BaseHits != nil {
		t.Errorf("m2 (zones inconnues) : %+v", q)
	}
	if r := s.Points[2]; r.Shots != 20 || r.Hits != 5 {
		t.Errorf("m3 : %+v", r)
	}
}

func TestBuildSeries_Role_MatchsSansTirDuRoleSansPoint(t *testing.T) {
	s := BuildSeries(roleInput(), SeriesChoice{Role: "sniper"})
	if len(s.Points) != 1 || s.Points[0].MatchID != "m2" || s.Points[0].Shots != 10 {
		t.Errorf("sniper : %+v", s.Points)
	}
}

func TestBuildSeries_Role_AbsentOuInconnuSerieVide(t *testing.T) {
	for _, role := range []string{"power", "inconnu"} {
		s := BuildSeries(roleInput(), SeriesChoice{Role: role})
		if len(s.Points) != 0 || s.Points == nil || s.SelectedRole != role {
			t.Errorf("rôle %q : %+v", role, s)
		}
	}
	in := roleInput()
	in.Kind = nil
	if s := BuildSeries(in, SeriesChoice{Role: "automatic"}); len(s.Points) != 0 || len(s.Roles) != 0 {
		t.Errorf("sans registre : %+v", s)
	}
}

func TestBuildSeries_Role_ArmePrimeSurRole(t *testing.T) {
	s := BuildSeries(roleInput(), SeriesChoice{WeaponID: smg, Role: "sniper"})
	if s.SelectedRole != "" || s.SelectedWeaponID != smg || len(s.Points) != 2 || s.Points[0].Shots != 50 {
		t.Errorf("arme + rôle : %+v", s)
	}
}

func TestBuildSeries_Roles_OrdreFixeEtArmesPortentLeurRole(t *testing.T) {
	in := roleInput()
	kind := in.Kind
	in.Kind = func(id string) (string, string) {
		if id == rocket {
			return "heavy", "zeta"
		}
		return kind(id)
	}
	in.Rows = append(in.Rows, row("m3", rocket, 6, 1, nil), row("m1", "0xALPHA", 9, 1, nil))
	k := in.Kind
	in.Kind = func(id string) (string, string) {
		if id == "0xALPHA" {
			return "x", "alpha"
		}
		return k(id)
	}
	s := BuildSeries(in, SeriesChoice{})
	want := []string{"automatic", "sniper", "alpha", "zeta"}
	if len(s.Roles) != len(want) {
		t.Fatalf("rôles : %v", s.Roles)
	}
	for i := range want {
		if s.Roles[i] != want[i] {
			t.Fatalf("rôles : %v, attendu %v", s.Roles, want)
		}
	}
	if s.Weapons[0].Role != "automatic" {
		t.Errorf("armes : %+v", s.Weapons)
	}
}
