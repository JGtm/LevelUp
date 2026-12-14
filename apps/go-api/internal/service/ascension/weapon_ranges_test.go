package ascension

import (
	"context"
	"fmt"
	"testing"

	"levelup/go-api/internal/analysis"
	"levelup/go-api/internal/games"
)

func weaponKills(weapon string, n int, base float64) []analysis.MeasuredKill {
	out := make([]analysis.MeasuredKill, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, analysis.MeasuredKill{WeaponKey: weapon, Side: analysis.SideKiller, DistanceM: base + float64(i)})
	}
	return out
}

func weaponService(f *fakeDims, caps ...games.CapabilityKey) *Service {
	has := map[games.CapabilityKey]bool{}
	for _, c := range caps {
		has[c] = true
	}
	return New(func(context.Context, string) (Scope, error) {
		return Scope{XUID: me, Dims: f, DamageTaken: true,
			Has:         func(k games.CapabilityKey) bool { return has[k] },
			WeaponImage: func(k string) string { return "/img/" + k + ".png" }}, nil
	})
}

func TestProfile_DistanceDesFragsParArme(t *testing.T) {
	f := scopedDims()
	f.weaponKills = append(weaponKills("br75", 9, 10), weaponKills("sans_nom", 8, 5)...) // br75 : 10..18, médiane 14
	f.weaponKills = append(f.weaponKills, weaponKills("sidekick", 3, 1)...)              // sous le minimum
	for i := 0; i < 9; i++ {
		f.weaponKills = append(f.weaponKills, weaponKills(fmt.Sprintf("arme%d", i), 8, 20)...)
	}
	got, err := weaponService(f, games.CapFilmKillPositions).ProfileInScope(frCtx(), "joueur", "90d", "ranked", testNow)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.WeaponRanges) != MaxWeaponRanges {
		t.Fatalf("%d armes, attendu au plus %d", len(got.WeaponRanges), MaxWeaponRanges)
	}
	first := got.WeaponRanges[0]
	if first.Weapon.Key != "br75" || first.Kills != 9 || first.Median != 14 || first.P25 != 12 || first.P75 != 16 {
		t.Errorf("première arme = %+v, attendu br75, 9 frags, quartiles 12 / 14 / 16", first)
	}
	if first.Weapon.Label != "Arme br75" || first.Weapon.Image != "/img/br75.png" {
		t.Errorf("arme = %+v, attendu libellé résolu et image", first.Weapon)
	}
	for _, w := range got.WeaponRanges {
		if w.Weapon.Key == "sidekick" {
			t.Error("une arme sous le minimum de frags ne doit pas être servie")
		}
		if w.Weapon.Key == "sans_nom" && w.Weapon.Label != "sans_nom" {
			t.Errorf("arme sans libellé : %+v, attendu un repli sur la clé", w.Weapon)
		}
	}
	for _, id := range f.weaponIDs {
		var idx int
		_, _ = fmt.Sscanf(id, "m%d", &idx)
		if idx%4 > 1 {
			t.Fatalf("match %s lu hors du périmètre classé", id)
		}
	}
	if len(f.weaponIDs) != 46 {
		t.Errorf("%d matchs lus, attendu les 46 du périmètre", len(f.weaponIDs))
	}
}

func TestProfile_DistanceDesFragsSansCapacite(t *testing.T) {
	f := scopedDims()
	f.weaponKills = weaponKills("br75", 20, 10)
	got, err := weaponService(f).Profile(frCtx(), "joueur", "90d", testNow)
	if err != nil {
		t.Fatal(err)
	}
	if got.WeaponRanges == nil || len(got.WeaponRanges) != 0 || f.weaponIDs != nil {
		t.Errorf("sans capacité : %+v, lecture %v ; attendu une liste vide sans lecture", got.WeaponRanges, f.weaponIDs)
	}
}
