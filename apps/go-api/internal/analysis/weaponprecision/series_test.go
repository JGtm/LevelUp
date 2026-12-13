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
	s := BuildSeries(seriesInput(), "")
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
	s := BuildSeries(seriesInput(), br75)
	if s.SelectedWeaponID != br75 || len(s.Points) != 2 || s.Points[0].Shots != 100 {
		t.Errorf("série BR75 : %+v", s)
	}
	// L'arme sans bonus de tête a sa part comme les autres.
	if n := BuildSeries(seriesInput(), needler).Points; len(n) != 1 || n[0].HeadHits == nil || *n[0].HeadHits != 1 ||
		*n[0].BaseHits != 10 {
		t.Errorf("Needler : %+v", n)
	}
	if got := BuildSeries(seriesInput(), "0xABSENT"); len(got.Points) != 0 || got.Points == nil {
		t.Errorf("arme hors périmètre : %+v", got)
	}
}

func TestBuildSeries_Halo5SansZones(t *testing.T) {
	in := seriesInput()
	in.ZonesAvailable = false
	s := BuildSeries(in, "")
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
	p := BuildSeries(in, br75).Points
	if len(p) != 2 || p[0].BaseHits == nil || *p[0].BaseHits != 40 || p[0].HeadHits != nil {
		t.Errorf("match sans zone nommée : %+v", p[0])
	}
	if p[1].HeadHits == nil || *p[1].HeadHits != 4 || *p[1].BaseHits != 40 {
		t.Errorf("match à zones nommées : %+v", p[1])
	}
}
