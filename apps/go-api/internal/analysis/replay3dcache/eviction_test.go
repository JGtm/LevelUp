package replay3dcache

import (
	"reflect"
	"testing"
	"time"
)

var t0 = time.Date(2026, 11, 1, 12, 0, 0, 0, time.UTC)

// testNow est loin après toutes les dates des cartes de test : la fenêtre de protection n'y joue pas.
var testNow = t0.AddDate(1, 0, 0)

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
			got := PlanEviction(tc.entries, tc.cap, tc.openKey, testNow, ProtectedWindow)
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

	pa := PlanEviction(a, 60, "", testNow, ProtectedWindow)
	pb := PlanEviction(b, 60, "", testNow, ProtectedWindow)
	if !reflect.DeepEqual(pa, pb) {
		t.Errorf("l'ordre d'entree change le resultat : %v contre %v", pa, pb)
	}
	if !reflect.DeepEqual(a, copieA) {
		t.Errorf("entries modifie : %v", a)
	}
}

func TestConstantesParDefaut(t *testing.T) {
	if DefaultMinFreeBytes != 10*1024*1024*1024 {
		t.Errorf("DefaultMinFreeBytes = %d", DefaultMinFreeBytes)
	}
}

// partagee : une carte dont l'index de ce serveur est vieux et dont le fichier commun porte une ouverture plus récente.
func partagee(key string, size int64, indexJours, communJours int) Entry {
	e := carte(key, size, indexJours)
	e.SharedOpened = t0.AddDate(0, 0, communJours)
	return e
}

// L'autre serveur a ouvert « a » après tous les autres : sa date commune la range en dernier, malgré un index ancien.
func TestPlanEvictionOrdreParDatesCommunes(t *testing.T) {
	entries := []Entry{partagee("a", 40, 1, 9), carte("b", 40, 3), carte("c", 40, 5)}
	got := PlanEviction(entries, 40, "", testNow, ProtectedWindow)
	if want := []string{"b", "c"}; !reflect.DeepEqual(got.Keys, want) {
		t.Errorf("Keys = %v, attendu %v : la carte ouverte en dernier par l'autre serveur part la dernière", got.Keys, want)
	}
	if want := []string{"b", "c", "a"}; !reflect.DeepEqual(OldestFirst(entries), want) {
		t.Errorf("OldestFirst = %v, attendu %v", OldestFirst(entries), want)
	}
}

// Sans fichier commun la date de l'index fait foi ; un fichier commun plus ancien que l'index ne la recule pas.
func TestPlanEvictionRepliSurLIndex(t *testing.T) {
	vieuxFichier := partagee("b", 40, 8, 2) // l'index dit le jour 8, le fichier commun le jour 2
	entries := []Entry{carte("a", 40, 5), vieuxFichier, carte("c", 40, 7)}
	got := PlanEviction(entries, 40, "", testNow, ProtectedWindow)
	if want := []string{"a", "c"}; !reflect.DeepEqual(got.Keys, want) {
		t.Errorf("Keys = %v, attendu %v", got.Keys, want)
	}
	if got := vieuxFichier.Opened(); !got.Equal(t0.AddDate(0, 0, 8)) {
		t.Errorf("Opened = %v, attendu la date de l'index", got)
	}
	if got := (Entry{SharedOpened: t0}).Opened(); !got.Equal(t0) {
		t.Errorf("Opened sans index = %v, attendu la date commune", got)
	}
}

// Une carte ouverte depuis moins de quinze minutes n'est jamais proposée, même quand le plafond est dépassé de
// beaucoup ; à quinze minutes pile elle peut partir.
func TestPlanEvictionFenetreDeProtection(t *testing.T) {
	now := t0.AddDate(0, 0, 30)
	ouverte := func(key string, depuis time.Duration) Entry {
		return Entry{Key: key, Kind: KindMap, SizeBytes: 50, SharedOpened: now.Add(-depuis)}
	}
	cases := []struct {
		name    string
		entries []Entry
		want    []string
		sat     bool
	}{
		{"ouverte il y a 14 min 59 s : gardee", []Entry{ouverte("a", ProtectedWindow-time.Second)}, nil, false},
		{"ouverte il y a 15 min : retiree", []Entry{ouverte("a", ProtectedWindow)}, []string{"a"}, true},
		{"date dans le futur : gardee", []Entry{ouverte("a", -time.Hour)}, nil, false},
		{"jamais ouverte : retiree", []Entry{{Key: "a", Kind: KindMap, SizeBytes: 50}}, []string{"a"}, true},
		{
			"l'ancienne part, la recente reste",
			[]Entry{ouverte("recente", time.Minute), ouverte("ancienne", time.Hour)},
			[]string{"ancienne"}, false,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := PlanEviction(tc.entries, 0, "", now, ProtectedWindow)
			if !reflect.DeepEqual(got.Keys, tc.want) || got.Satisfied != tc.sat {
				t.Errorf("Keys = %v, Satisfied = %v ; attendu %v, %v", got.Keys, got.Satisfied, tc.want, tc.sat)
			}
		})
	}
}

// La fenêtre se lit sur la date commune comme sur celle de l'index.
func TestPlanEvictionFenetreLitLesDeuxDates(t *testing.T) {
	now := t0.AddDate(0, 0, 30)
	parIndex := Entry{Key: "i", Kind: KindMap, SizeBytes: 50, LastOpened: now.Add(-time.Minute)}
	parFichier := Entry{Key: "f", Kind: KindMap, SizeBytes: 50, SharedOpened: now.Add(-time.Minute)}
	if got := PlanEviction([]Entry{parIndex, parFichier}, 0, "", now, ProtectedWindow); len(got.Keys) != 0 {
		t.Errorf("Keys = %v : les deux cartes ouvertes il y a une minute restent", got.Keys)
	}
}

// Sans fenêtre (aucun autre serveur ne partage le dossier), une carte ouverte à l'instant ou datée dans le futur peut
// partir : le plafond se tient comme avant la protection. La carte de openKey reste, elle, toujours gardée.
func TestPlanEvictionSansFenetre(t *testing.T) {
	now := t0.AddDate(0, 0, 30)
	entries := []Entry{
		{Key: "recente", Kind: KindMap, SizeBytes: 50, SharedOpened: now.Add(-time.Minute)},
		{Key: "future", Kind: KindMap, SizeBytes: 50, SharedOpened: now.Add(time.Hour)},
		{Key: "ouverte", Kind: KindMap, SizeBytes: 50, LastOpened: now},
	}
	got := PlanEviction(entries, 0, "ouverte", now, 0)
	if want := []string{"recente", "future"}; !reflect.DeepEqual(got.Keys, want) || got.Satisfied {
		t.Errorf("Keys = %v, Satisfied = %v ; attendu %v, faux (la carte ouverte reste)", got.Keys, got.Satisfied, want)
	}
}
