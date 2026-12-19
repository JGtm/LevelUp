package diagportages

import "testing"

func TestComparer_Accord(t *testing.T) {
	j := Joueur{
		Sync:     []Intervalle{{1000, 5000}},
		Document: []Intervalle{{1050, 5000}},
		Vies:     []Vie{{DebutMS: 0, FinMS: 10000, PorteurMS: 4100}},
	}
	r := Comparer(j, 500)
	if r.Cause != CauseAccord {
		t.Fatalf("cause = %s, attendu accord (%+v)", r.Cause, r)
	}
	if r.TotalSyncMS != 4000 || r.TotalDocumentMS != 3950 {
		t.Fatalf("totaux = %d / %d", r.TotalSyncMS, r.TotalDocumentMS)
	}
}

func TestComparer_DecodeurSeulDocument(t *testing.T) {
	j := Joueur{
		Sync:     []Intervalle{{1000, 5000}},
		Document: []Intervalle{{1000, 5000}, {8000, 12000}},
		Vies:     []Vie{{DebutMS: 0, FinMS: 10000, PorteurMS: 4100}},
	}
	r := Comparer(j, 500)
	if r.Cause != CauseDecodeur {
		t.Fatalf("cause = %s", r.Cause)
	}
	if len(r.SeulSync) != 0 || len(r.SeulDocument) != 1 {
		t.Fatalf("écarts = %+v / %+v", r.SeulSync, r.SeulDocument)
	}
	e := r.SeulDocument[0]
	if e.DebutMS != 8000 || e.FinMS != 12000 || e.Cote != CoteDocument {
		t.Fatalf("écart = %+v", e)
	}
	// 8000-10000 tombe dans la vie, 10000-12000 hors de toute vie.
	if e.DansVieMS != 2000 || e.HorsVieMS != 2000 {
		t.Fatalf("dans/hors vie = %d / %d", e.DansVieMS, e.HorsVieMS)
	}
}

func TestComparer_SeuilAbsorbeLeDecalage(t *testing.T) {
	j := Joueur{
		Sync:     []Intervalle{{1000, 5000}},
		Document: []Intervalle{{1300, 5200}},
		Vies:     []Vie{{DebutMS: 0, FinMS: 10000, PorteurMS: 4000}},
	}
	if r := Comparer(j, 500); r.Cause == CauseDecodeur {
		t.Fatalf("un décalage de 300 ms sous le seuil ne doit pas être un écart : %+v", r)
	}
	if r := Comparer(j, 100); r.Cause != CauseDecodeur {
		t.Fatalf("seuil 100 ms : attendu décodeur, cause = %s", r.Cause)
	}
}

func TestComparer_PlacementQuandLesIntervallesConcordent(t *testing.T) {
	// Les deux côtés portent 4 s, mais la vie n'en retient que 1 s.
	j := Joueur{
		Sync:     []Intervalle{{1000, 5000}},
		Document: []Intervalle{{1000, 5000}},
		Vies:     []Vie{{DebutMS: 0, FinMS: 10000, PorteurMS: 1000}},
	}
	r := Comparer(j, 500)
	if r.Cause != CausePlacement {
		t.Fatalf("cause = %s, attendu placement", r.Cause)
	}
}

func TestComparer_PortageHorsDeToutesLesVies(t *testing.T) {
	// Le portage de 3 s tombe hors de toute vie nommée : carrier_ms = 0 est attendu, pas un écart.
	j := Joueur{
		Sync:     []Intervalle{{20000, 23000}},
		Document: []Intervalle{{20000, 23000}},
		Vies:     []Vie{{DebutMS: 0, FinMS: 10000, PorteurMS: 0}},
	}
	r := Comparer(j, 500)
	if r.Cause != CauseAccord || r.SyncHorsVieMS != 3000 || r.SyncDansViesMS != 0 {
		t.Fatalf("résultat = %+v", r)
	}
}

func TestComparer_NonSitueEnBorneHaute(t *testing.T) {
	j := Joueur{
		Sync:     nil,
		Document: []Intervalle{{2000, 6000}},
		Vies:     []Vie{{DebutMS: 0, FinMS: 10000, NonSitueMS: 1500}},
	}
	r := Comparer(j, 500)
	if len(r.SeulDocument) != 1 || r.SeulDocument[0].NonSitueMaxMS != 1500 {
		t.Fatalf("écarts = %+v", r.SeulDocument)
	}
}

func TestUnion_FusionneEtIgnoreLesVides(t *testing.T) {
	got := union([]Intervalle{{5, 9}, {1, 3}, {3, 4}, {7, 7}, {8, 12}})
	want := []Intervalle{{1, 4}, {5, 12}}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("union = %+v", got)
	}
}

func TestSoustraire(t *testing.T) {
	got := soustraire([]Intervalle{{0, 100}}, []Intervalle{{10, 20}, {50, 150}})
	want := []Intervalle{{0, 10}, {20, 50}}
	if len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("soustraire = %+v", got)
	}
}
