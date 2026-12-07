package trends

import (
	"math"
	"testing"

	"levelup/go-api/internal/domain"
)

func withRoles(mvp, lvp, ranked int64) func(*Match) {
	return func(m *Match) { m.Roles = &RoleSample{MVPMS: mvp, LVPMS: lvp, RankedMS: ranked} }
}

func TestRoleIndicators_SensEtUnite(t *testing.T) {
	loc := paris(t)
	ms := many(loc, 6, ago(3, 0), withRoles(60_000, 0, 600_000))
	resp := BuildSolo(ms, opts(loc))
	mvp := indicatorOf(t, resp, domain.TrendsKeyRoleMVPShare, "")
	lvp := indicatorOf(t, resp, domain.TrendsKeyRoleLVPShare, "")
	if mvp.Better != betterHigh || lvp.Better != betterLow {
		t.Errorf("sens : MVP %d (attendu plus haut = mieux), LVP %d (attendu plus bas = mieux)", mvp.Better, lvp.Better)
	}
	if mvp.Unit != domain.TrendsUnitRatio || !mvp.InMatrix || !lvp.InMatrix {
		t.Errorf("unité %q, dans la matrice MVP %v LVP %v : ratio 0..1 dans la matrice attendu", mvp.Unit, mvp.InMatrix, lvp.InMatrix)
	}
}

func TestRoleShare_SommeDesDureesPasMoyenneDesParts(t *testing.T) {
	ms := []Match{
		{Roles: &RoleSample{MVPMS: 100_000, RankedMS: 100_000}}, // part 1
		{Roles: &RoleSample{MVPMS: 0, LVPMS: 300_000, RankedMS: 900_000}},
		{}, // non mesuré : hors numérateur et dénominateur
	}
	got, ok := roleShare(func(r *RoleSample) int64 { return r.MVPMS })(ms)
	if !ok || math.Abs(got-0.1) > 1e-9 {
		t.Fatalf("part MVP %v (%v), attendu 0,1 = 100 s / 1 000 s, pas la moyenne des parts (0,5)", got, ok)
	}
	got, ok = roleShare(func(r *RoleSample) int64 { return r.LVPMS })(ms)
	if !ok || math.Abs(got-0.3) > 1e-9 {
		t.Fatalf("part LVP %v (%v), attendu 0,3", got, ok)
	}
	if _, ok := roleShare(func(r *RoleSample) int64 { return r.MVPMS })([]Match{{}, {}}); ok {
		t.Fatal("aucun match mesuré : pas de valeur, jamais un zéro")
	}
}

func TestAttachRoles_PoseParIdentifiant(t *testing.T) {
	ms := []Match{{ID: "m1"}, {ID: "m2"}}
	AttachRoles(ms, map[string]RoleSample{"m2": {MVPMS: 1, RankedMS: 2}})
	if ms[0].Roles != nil || ms[1].Roles == nil || ms[1].Roles.RankedMS != 2 {
		t.Fatalf("échantillons mal posés : %+v / %+v", ms[0].Roles, ms[1].Roles)
	}
}
