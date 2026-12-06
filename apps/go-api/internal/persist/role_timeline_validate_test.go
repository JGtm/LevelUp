package persist

import "testing"

// passeRolesValide : 75 s jouées, trois tranches ; le joueur 1 MVP deux tranches puis LVP, le
// joueur 2 MVP à la dernière, aucun LVP en tranche 0.
func passeRolesValide() RoleTimelineBatch {
	return RoleTimelineBatch{
		MatchID: "m1", Measured: true, DocSchema: 128, CalcRev: 1, SliceMS: 30_000, MeasuredMS: 75_000,
		Estimated: true,
		Players: []RoleTimelinePlayer{
			{XUID: "1", MVPMS: 60_000, LVPMS: 15_000, RankedMS: 75_000},
			{XUID: "2", MVPMS: 15_000, LVPMS: 30_000, RankedMS: 75_000},
		},
		Slices: []RoleTimelineSlice{
			{Index: 0, StartMS: 0, EndMS: 30_000, MVPXUID: "1"},
			{Index: 1, StartMS: 30_000, EndMS: 60_000, MVPXUID: "1", LVPXUID: "2"},
			{Index: 2, StartMS: 60_000, EndMS: 75_000, MVPXUID: "2", LVPXUID: "1"},
		},
	}
}

func TestValidateRoleTimelineBatch(t *testing.T) {
	if err := ValidateRoleTimelineBatch(passeRolesValide()); err != nil {
		t.Fatalf("passe valide refusée : %v", err)
	}
	refus := RoleTimelineBatch{MatchID: "m1", Reason: "too_few_players", CalcRev: 1, SliceMS: 30_000}
	if err := ValidateRoleTimelineBatch(refus); err != nil {
		t.Fatalf("refus valide refusé : %v", err)
	}
	cas := map[string]func(*RoleTimelineBatch){
		"sans match":              func(b *RoleTimelineBatch) { b.MatchID = "" },
		"sans révision":           func(b *RoleTimelineBatch) { b.CalcRev = 0 },
		"sans largeur":            func(b *RoleTimelineBatch) { b.SliceMS = 0 },
		"mesurée avec raison":     func(b *RoleTimelineBatch) { b.Reason = "x" },
		"sans durée":              func(b *RoleTimelineBatch) { b.MeasuredMS = 0 },
		"sans tranche":            func(b *RoleTimelineBatch) { b.Slices = nil },
		"trou entre tranches":     func(b *RoleTimelineBatch) { b.Slices[1].StartMS = 31_000 },
		"fin avant la partie":     func(b *RoleTimelineBatch) { b.Slices[2].EndMS = 70_000; b.MeasuredMS = 75_000 },
		"mvp et lvp":              func(b *RoleTimelineBatch) { b.Slices[0].LVPXUID = "1" },
		"titulaire inconnu":       func(b *RoleTimelineBatch) { b.Slices[0].MVPXUID = "9" },
		"doublon":                 func(b *RoleTimelineBatch) { b.Players[1].XUID = "1" },
		"classé au-delà":          func(b *RoleTimelineBatch) { b.Players[0].RankedMS = 80_000 },
		"rôles au-delà du classé": func(b *RoleTimelineBatch) { b.Players[1].RankedMS = 40_000 },
		"rôle hors des tranches":  func(b *RoleTimelineBatch) { b.Players[1].LVPMS = 29_000 },
		"temps négatif":           func(b *RoleTimelineBatch) { b.Players[0].JoinedMS = -1 },
	}
	for nom, casse := range cas {
		b := passeRolesValide()
		casse(&b)
		if err := ValidateRoleTimelineBatch(b); err == nil {
			t.Errorf("%s : passe acceptée", nom)
		}
	}
	nonMesure := map[string]func(*RoleTimelineBatch){
		"sans raison":  func(b *RoleTimelineBatch) { b.Reason = "" },
		"avec durée":   func(b *RoleTimelineBatch) { b.MeasuredMS = 1 },
		"avec tranche": func(b *RoleTimelineBatch) { b.Slices = passeRolesValide().Slices },
		"avec estimée": func(b *RoleTimelineBatch) { b.Estimated = true },
	}
	for nom, casse := range nonMesure {
		b := refus
		casse(&b)
		if err := ValidateRoleTimelineBatch(b); err == nil {
			t.Errorf("non mesurée %s : passe acceptée", nom)
		}
	}
}
