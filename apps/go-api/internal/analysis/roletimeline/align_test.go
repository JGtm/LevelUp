package roletimeline

import "testing"

func passeDeTest() MatchRoles {
	return MatchRoles{
		Measured: true, SliceMS: SliceMS, MeasuredMS: 50_000,
		Slices: []Slice{
			{Index: 0, StartMS: 0, EndMS: 30_000, MVPXUID: "a", LVPXUID: "b"},
			{Index: 1, StartMS: 30_000, EndMS: 50_000, MVPXUID: "a", LVPXUID: "b"},
		},
		Players: []PlayerTime{
			{XUID: "a", MVPMS: 50_000, RankedMS: 50_000},
			{XUID: "b", LVPMS: 50_000, RankedMS: 50_000},
			{XUID: "c", RankedMS: 50_000},
		},
	}
}

func TestAlignLastSlice_DejaAligne_RienNeChange(t *testing.T) {
	m := passeDeTest()
	if AlignLastSlice(&m, "a", "b") {
		t.Fatal("dernière tranche déjà égale au badge : aucun écart")
	}
	if m.Players[0].MVPMS != 50_000 {
		t.Fatalf("temps modifié sans écart : %+v", m.Players)
	}
}

func TestAlignLastSlice_BadgeDifferent_TrancheEtTempsSuivent(t *testing.T) {
	m := passeDeTest()
	if !AlignLastSlice(&m, "c", "") {
		t.Fatal("badge différent : écart attendu")
	}
	last := m.Slices[1]
	if last.MVPXUID != "c" || last.LVPXUID != "" {
		t.Fatalf("dernière tranche %+v, attendu MVP c et aucun LVP", last)
	}
	a, b, c := m.Players[0], m.Players[1], m.Players[2]
	if a.MVPMS != 30_000 || c.MVPMS != 20_000 || b.LVPMS != 30_000 {
		t.Fatalf("temps non reportés : a=%+v b=%+v c=%+v", a, b, c)
	}
	for _, p := range m.Players {
		if p.MVPMS+p.LVPMS > p.RankedMS {
			t.Fatalf("invariant rompu : %+v", p)
		}
	}
}

func TestAlignLastSlice_NonMesure_Ignore(t *testing.T) {
	m := MatchRoles{Measured: false}
	if AlignLastSlice(&m, "a", "b") {
		t.Fatal("passe non mesurée : rien à aligner")
	}
}

func TestAlignLastSlice_TitulaireHorsClassement_TrancheSeule(t *testing.T) {
	m := passeDeTest()
	if !AlignLastSlice(&m, "z", "b") {
		t.Fatal("écart attendu")
	}
	if m.Slices[1].MVPXUID != "z" || m.Players[0].MVPMS != 30_000 {
		t.Fatalf("tranche %+v joueurs %+v", m.Slices[1], m.Players)
	}
}
