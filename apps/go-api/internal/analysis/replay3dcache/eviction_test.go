package replay3dcache

import (
	"reflect"
	"testing"
	"time"
)

var t0 = time.Date(2026, 11, 1, 12, 0, 0, 0, time.UTC)

func carte(key string, size int64, jours int) Entry {
	return Entry{Key: key, Kind: KindMap, SizeBytes: size, LastOpened: t0.AddDate(0, 0, jours)}
}

func biblio(key string, size int64) Entry {
	return Entry{Key: key, Kind: KindLibrary, SizeBytes: size, LastOpened: t0.AddDate(-1, 0, 0)}
}

func TestPlanEviction(t *testing.T) {
	cases := []struct {
		name      string
		entries   []Entry
		cap       int64
		openKey   string
		wantKeys  []string
		wantFreed int64
		wantSat   bool
	}{
		{
			name: "liste vide", entries: nil, cap: 100, wantSat: true,
		},
		{
			name: "liste vide et plafond nul", entries: nil, cap: 0, wantSat: true,
		},
		{
			name:    "sous le plafond rien a supprimer",
			entries: []Entry{carte("a", 30, 1), carte("b", 30, 2)},
			cap:     100, wantSat: true,
		},
		{
			name:    "egal au plafond rien a supprimer",
			entries: []Entry{carte("a", 50, 1), carte("b", 50, 2)},
			cap:     100, wantSat: true,
		},
		{
			name:      "au dessus la plus ancienne part la premiere",
			entries:   []Entry{carte("recente", 50, 9), carte("ancienne", 50, 1), carte("milieu", 50, 5)},
			cap:       100,
			wantKeys:  []string{"ancienne"},
			wantFreed: 50, wantSat: true,
		},
		{
			name:      "plusieurs suppressions dans l ordre des dates",
			entries:   []Entry{carte("c", 40, 3), carte("a", 40, 1), carte("d", 40, 4), carte("b", 40, 2)},
			cap:       60,
			wantKeys:  []string{"a", "b", "c"},
			wantFreed: 120, wantSat: true,
		},
		{
			name:      "arret des que le total repasse sous le plafond",
			entries:   []Entry{carte("a", 10, 1), carte("b", 100, 2), carte("c", 100, 3)},
			cap:       150,
			wantKeys:  []string{"a", "b"},
			wantFreed: 110, wantSat: true,
		},
		{
			name:      "carte ouverte protegee meme la plus ancienne",
			entries:   []Entry{carte("ouverte", 80, 0), carte("autre", 80, 5)},
			cap:       100,
			openKey:   "ouverte",
			wantKeys:  []string{"autre"},
			wantFreed: 80, wantSat: true,
		},
		{
			name:    "carte ouverte et bibliotheque au dessus du plafond",
			entries: []Entry{carte("ouverte", 80, 0), biblio("armes", 50)},
			cap:     100,
			openKey: "ouverte",
			wantSat: false,
		},
		{
			name:      "bibliotheques jamais supprimees",
			entries:   []Entry{biblio("armes", 60), biblio("peintures", 60), carte("a", 30, 1)},
			cap:       100,
			wantKeys:  []string{"a"},
			wantFreed: 30, wantSat: false,
		},
		{
			name:      "egalite de dates ordre par cle",
			entries:   []Entry{carte("zeta", 50, 1), carte("alpha", 50, 1), carte("mu", 50, 1)},
			cap:       50,
			wantKeys:  []string{"alpha", "mu"},
			wantFreed: 100, wantSat: true,
		},
		{
			name:      "plafond inatteignable rend tout le supprimable",
			entries:   []Entry{biblio("armes", 500), carte("b", 20, 2), carte("a", 20, 1)},
			cap:       100,
			wantKeys:  []string{"a", "b"},
			wantFreed: 40, wantSat: false,
		},
		{
			name:      "plafond nul supprime toutes les cartes",
			entries:   []Entry{carte("b", 20, 2), carte("a", 20, 1)},
			cap:       0,
			wantKeys:  []string{"a", "b"},
			wantFreed: 40, wantSat: true,
		},
		{
			name:      "plafond nul avec bibliotheque non satisfait",
			entries:   []Entry{biblio("armes", 5), carte("a", 20, 1)},
			cap:       0,
			wantKeys:  []string{"a"},
			wantFreed: 20, wantSat: false,
		},
		{
			name:      "plafond negatif vaut zero",
			entries:   []Entry{carte("a", 20, 1)},
			cap:       -5,
			wantKeys:  []string{"a"},
			wantFreed: 20, wantSat: true,
		},
		{
			name:      "taille negative ou nulle ne libere rien",
			entries:   []Entry{carte("vide", 0, 1), carte("neg", -50, 2), carte("a", 120, 3)},
			cap:       100,
			wantKeys:  []string{"a"},
			wantFreed: 120, wantSat: true,
		},
		{
			name: "date nulle est la plus ancienne",
			entries: []Entry{
				carte("datee", 50, -400),
				{Key: "sans_date", Kind: KindMap, SizeBytes: 50},
			},
			cap:       50,
			wantKeys:  []string{"sans_date"},
			wantFreed: 50, wantSat: true,
		},
		{
			name:      "cle ouverte vide ne protege rien",
			entries:   []Entry{{Key: "", Kind: KindMap, SizeBytes: 50, LastOpened: t0}, carte("a", 50, 1)},
			cap:       50,
			openKey:   "",
			wantKeys:  []string{""},
			wantFreed: 50, wantSat: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := PlanEviction(tc.entries, tc.cap, tc.openKey)
			if !reflect.DeepEqual(got.Keys, tc.wantKeys) {
				t.Errorf("Keys = %v, attendu %v", got.Keys, tc.wantKeys)
			}
			if got.FreedBytes != tc.wantFreed {
				t.Errorf("FreedBytes = %d, attendu %d", got.FreedBytes, tc.wantFreed)
			}
			if got.Satisfied != tc.wantSat {
				t.Errorf("Satisfied = %v, attendu %v", got.Satisfied, tc.wantSat)
			}
		})
	}
}

func TestPlanEvictionIndependantDeLOrdreEtNeModifiePasLEntree(t *testing.T) {
	a := []Entry{carte("c", 40, 3), carte("a", 40, 1), carte("b", 40, 1), carte("d", 40, 4)}
	b := []Entry{a[3], a[1], a[0], a[2]}
	copieA := append([]Entry(nil), a...)

	pa := PlanEviction(a, 60, "")
	pb := PlanEviction(b, 60, "")
	if !reflect.DeepEqual(pa, pb) {
		t.Errorf("l'ordre d'entree change le resultat : %v contre %v", pa, pb)
	}
	if !reflect.DeepEqual(a, copieA) {
		t.Errorf("entries modifie : %v", a)
	}
}

func TestConstantesParDefaut(t *testing.T) {
	if DefaultCapBytes != 20*1024*1024*1024 {
		t.Errorf("DefaultCapBytes = %d", DefaultCapBytes)
	}
	if DefaultMinFreeBytes != 10*1024*1024*1024 {
		t.Errorf("DefaultMinFreeBytes = %d", DefaultMinFreeBytes)
	}
}
