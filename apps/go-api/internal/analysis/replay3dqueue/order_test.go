package replay3dqueue

import (
	"slices"
	"testing"
	"time"
)

var t0 = time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)

func keys(items []Item) []string {
	out := make([]string, len(items))
	for i, it := range items {
		out[i] = it.Key
	}
	return out
}

func TestOrder_DemandeDuJoueurDevantLesAutomatiques(t *testing.T) {
	items := []Item{
		{Key: "auto-recent", Seq: 5, Date: t0.Add(time.Hour)},
		{Key: "demande-2", Requested: true, Seq: 4, Date: t0},
		{Key: "auto-ancien", Seq: 1, Date: t0},
		{Key: "demande-1", Requested: true, Seq: 2, Date: t0.Add(-time.Hour)},
	}
	got := keys(Order(items))
	want := []string{"demande-1", "demande-2", "auto-recent", "auto-ancien"}
	if !slices.Equal(got, want) {
		t.Fatalf("ordre = %v, attendu %v", got, want)
	}
}

func TestOrder_AutomatiquesLePlusRecentDAbord(t *testing.T) {
	items := []Item{
		{Key: "b", Seq: 1, Date: t0},
		{Key: "a", Seq: 2, Date: t0.Add(2 * time.Hour)},
		{Key: "c", Seq: 3, Date: t0.Add(time.Hour)},
	}
	got := keys(Order(items))
	want := []string{"a", "c", "b"}
	if !slices.Equal(got, want) {
		t.Fatalf("ordre = %v, attendu %v", got, want)
	}
}

func TestOrder_DateEgaleLaPremiereArriveeDAbordPuisLaCle(t *testing.T) {
	items := []Item{
		{Key: "x", Seq: 1, Date: t0},
		{Key: "z", Seq: 2, Date: t0},
		{Key: "y", Seq: 2, Date: t0},
	}
	got := keys(Order(items))
	want := []string{"x", "y", "z"}
	if !slices.Equal(got, want) {
		t.Fatalf("ordre = %v, attendu %v", got, want)
	}
}

func TestOrder_NeModifiePasLEntreeEtNeDependPasDeSonOrdre(t *testing.T) {
	items := []Item{{Key: "a", Seq: 1, Date: t0}, {Key: "b", Seq: 2, Date: t0.Add(time.Minute)}}
	rev := []Item{items[1], items[0]}
	if !slices.Equal(keys(Order(items)), keys(Order(rev))) {
		t.Fatal("l'ordre dépend de celui de l'entrée")
	}
	if items[0].Key != "a" {
		t.Fatal("l'entrée a été modifiée")
	}
}

func TestTrimAuto_GardeLesPlusRecentsEtJamaisLesDemandes(t *testing.T) {
	var items []Item
	for i := range 12 {
		items = append(items, Item{Key: string(rune('a' + i)), Seq: int64(i), Date: t0.Add(time.Duration(i) * time.Minute)})
	}
	items = append(items, Item{Key: "demande", Requested: true, Seq: 99, Date: t0.Add(-time.Hour)})
	got := TrimAuto(items, DefaultMaxAuto)
	want := []string{"b", "a"}
	if !slices.Equal(got, want) {
		t.Fatalf("écartées = %v, attendu %v", got, want)
	}
}

func TestTrimAuto_SousLaBorneRienNeSort(t *testing.T) {
	if got := TrimAuto([]Item{{Key: "a"}}, 10); len(got) != 0 {
		t.Fatalf("écartées = %v", got)
	}
	if got := TrimAuto([]Item{{Key: "a"}}, -3); !slices.Equal(got, []string{"a"}) {
		t.Fatalf("borne négative : écartées = %v", got)
	}
}

// Une date nulle n'est jamais « la plus ancienne » : la demande sans date passe devant, et la borne ne l'écarte pas.
func TestOrder_UneDateNulleNEstJamaisLaPlusAncienne(t *testing.T) {
	items := []Item{{Key: "a", Seq: 1, Date: t0}, {Key: "sans-date", Seq: 2}, {Key: "b", Seq: 3, Date: t0.Add(time.Hour)}}
	if got := keys(Order(items)); !slices.Equal(got, []string{"sans-date", "b", "a"}) {
		t.Errorf("ordre = %v", got)
	}
	if got := TrimAuto(items, 2); !slices.Equal(got, []string{"a"}) {
		t.Errorf("écartée = %v : la demande sans date ne sort pas la première", got)
	}
}

// Une préparation de fond (autres matchs d'une carte déjà construite) passe après toute préparation automatique,
// même plus récente, et après toute demande du joueur ; entre elles, la plus récente d'abord.
func TestOrder_LeFondPasseApresLesAutomatiques(t *testing.T) {
	items := []Item{
		{Key: "fond-recent", Background: true, Seq: 1, Date: t0.Add(5 * time.Hour)},
		{Key: "auto-ancien", Seq: 2, Date: t0},
		{Key: "fond-ancien", Background: true, Seq: 3, Date: t0.Add(time.Hour)},
		{Key: "demande", Requested: true, Seq: 4, Date: t0.Add(-time.Hour)},
		{Key: "auto-recent", Seq: 5, Date: t0.Add(2 * time.Hour)},
	}
	got := keys(Order(items))
	want := []string{"demande", "auto-recent", "auto-ancien", "fond-recent", "fond-ancien"}
	if !slices.Equal(got, want) {
		t.Fatalf("ordre = %v, attendu %v", got, want)
	}
}

// La borne de la préparation automatique ne compte pas le fond et ne l'écarte pas : il a sa propre borne, tenue
// par celui qui le range (DefaultMaxBackground).
func TestTrimAuto_IgnoreLeFond(t *testing.T) {
	items := []Item{{Key: "a", Seq: 1, Date: t0}, {Key: "b", Seq: 2, Date: t0.Add(time.Minute)}}
	for i := range 30 {
		items = append(items, Item{Key: string(rune('A' + i)), Background: true, Seq: int64(10 + i), Date: t0.Add(time.Duration(i) * time.Minute)})
	}
	if got := TrimAuto(items, 2); len(got) != 0 {
		t.Fatalf("écartées = %v : le fond ne compte pas dans la borne des automatiques", got)
	}
	if got := TrimAuto(items, 1); !slices.Equal(got, []string{"a"}) {
		t.Fatalf("écartées = %v, attendu seulement le plus ancien des automatiques", got)
	}
}
