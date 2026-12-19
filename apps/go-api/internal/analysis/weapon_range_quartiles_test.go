package analysis

import "testing"

func killsOf(weapon string, side Side, dists ...float64) []MeasuredKill {
	out := make([]MeasuredKill, 0, len(dists))
	for _, d := range dists {
		out = append(out, MeasuredKill{WeaponKey: weapon, Side: side, DistanceM: d})
	}
	return out
}

func TestWeaponKillQuartiles(t *testing.T) {
	var kills []MeasuredKill
	kills = append(kills, killsOf("br75", SideKiller, 50, 10, 30, 20, 40)...) // 10..50 : p25=20, médiane=30, p75=40
	kills = append(kills, killsOf("sidekick", SideKiller, 5, 6, 7)...)        // sous le minimum
	kills = append(kills, killsOf("br75", SideVictim, 999, 999, 999, 999)...) // les morts ne comptent pas
	kills = append(kills, killsOf("sniper", SideKiller, 100, 200)...)
	kills = append(kills, killsOf("ma40", SideKiller, 1, 2, 3, 4, 5, 6)...)

	got := WeaponKillQuartiles(kills, 5, 8)
	if len(got) != 2 || got[0].WeaponKey != "ma40" || got[1].WeaponKey != "br75" {
		t.Fatalf("armes = %+v, attendu ma40 (6 frags) puis br75 (5), les armes sous le minimum absentes", got)
	}
	br := got[1]
	if br.Kills != 5 || br.P25 != 20 || br.Median != 30 || br.P75 != 40 {
		t.Errorf("br75 = %+v, attendu 5 frags, quartiles 20 / 30 / 40", br)
	}
	if limited := WeaponKillQuartiles(kills, 5, 1); len(limited) != 1 || limited[0].WeaponKey != "ma40" {
		t.Errorf("limite = %+v", limited)
	}
	if in := kills[0].DistanceM; in != 50 {
		t.Error("l'entrée ne doit pas être mutée")
	}
}
