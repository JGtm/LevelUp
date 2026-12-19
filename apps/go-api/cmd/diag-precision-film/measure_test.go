package main

import (
	"math"
	"testing"
)

func TestWeaponKey(t *testing.T) {
	if got := weaponKey("0x48C19D2D42C9679F"); got != "0x48c19d2d" {
		t.Fatalf("got %q", got)
	}
	if got := weaponKey("48C19D2D"); got != "0x48c19d2d" {
		t.Fatalf("got %q", got)
	}
	if got := weaponKey(""); got != "" {
		t.Fatalf("got %q", got)
	}
}

func TestPrecision(t *testing.T) {
	if v, ok := precision(3, 4); !ok || v != 0.75 {
		t.Fatalf("got %v %v", v, ok)
	}
	if _, ok := precision(1, 0); ok {
		t.Fatal("zéro tir doit être non calculable")
	}
}

func TestRoundEnd(t *testing.T) {
	clock := []clockPoint{{0, 1}, {10, 6}, {20, 6}, {30, 7}, {40, 6}, {50, 6}, {60, 3}}
	if end, ok := roundEnd(clock); !ok || end != 60 {
		t.Fatalf("got %d %v", end, ok)
	}
	if _, ok := roundEnd([]clockPoint{{0, 1}, {5, 2}}); ok {
		t.Fatal("pas de transition attendue")
	}
	if n := countAfter([]int{50, 60, 61, 90}, 60); n != 2 {
		t.Fatalf("got %d", n)
	}
}

func TestDominantWeapon(t *testing.T) {
	w, share := dominantWeapon(map[string]int{"0xaa": 8, "0xbb": 2, "": 5}, 15)
	if w != "0xaa" || math.Abs(share-8.0/15) > 1e-9 {
		t.Fatalf("got %s %v", w, share)
	}
	if w, _ := dominantWeapon(map[string]int{}, 0); w != "" {
		t.Fatalf("got %q", w)
	}
}

func TestWeaponPrecision(t *testing.T) {
	// 10 touches sur 20 tirs écrits ; le jeu en a numéroté 40 pour 20 écrits : 40 tirs estimés.
	if v, ok := weaponPrecision(10, 20, 40, 20); !ok || math.Abs(v-0.25) > 1e-9 {
		t.Fatalf("got %v %v", v, ok)
	}
	if _, ok := weaponPrecision(1, 0, 10, 10); ok {
		t.Fatal("arme sans tir")
	}
}

func TestVoteEffectWeapons(t *testing.T) {
	got := voteEffectWeapons(map[string]map[string]int{
		"e1": {"0xaa": 5, "0xbb": 2},
		"e2": {"0xbb": 1, "0xaa": 1},
	})
	if got["e1"] != "0xaa" || got["e2"] != "0xaa" {
		t.Fatalf("got %v", got)
	}
}

func TestMedianEtPart(t *testing.T) {
	if m := median([]float64{0.03, 0.01, 0.02, 0.10}); math.Abs(m-0.025) > 1e-9 {
		t.Fatalf("got %v", m)
	}
	if s := shareWithin([]float64{0.01, 0.03, 0.04, 0.5}, 0.03); s != 0.5 {
		t.Fatalf("got %v", s)
	}
	if !math.IsNaN(median(nil)) {
		t.Fatal("médiane vide = NaN")
	}
}

func TestClassifyMode(t *testing.T) {
	m := classifyMode("Ranked:Team Slayer on Aquarius")
	if m.jeu != "Team Slayer" || m.famille != familleClassique || !isSlayerClassique(m.jeu) {
		t.Fatalf("got %+v", m)
	}
	if m := classifyMode("Fiesta:Slayer on Recharge"); m.famille != familleFiesta {
		t.Fatalf("got %+v", m)
	}
	if normXuid("xuid(1234)") != "1234" {
		t.Fatal("normXuid")
	}
}
