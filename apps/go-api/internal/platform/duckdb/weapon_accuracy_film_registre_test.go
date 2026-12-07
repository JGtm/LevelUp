//go:build integration

// Package duckdb — weapon_accuracy_film_registre_test.go : une arme du registre = une entrée de
// précision, quel que soit le nombre d'identifiants de film qu'elle porte.
package duckdb

import (
	"context"
	"testing"

	"levelup/go-api/internal/port"
)

// TestWeaponAccuracyRepo_Film_UneArmeDuRegistreUneEntree : deux identifiants de film du Bandit (même
// arme du registre) ne donnent qu'une ligne, tirs et touches sommés avant tout quotient ; une autre
// arme reste à part.
func TestWeaponAccuracyRepo_Film_UneArmeDuRegistreUneEntree(t *testing.T) {
	const (
		banditA = uint64(0x2fb21c8742c9679f)
		banditB = uint64(0x6acdc44d42c9679f)
		br75    = uint64(0x2b1824d542c9679f)
	)
	pdb := newTestPlayerDB(t)
	pdb.Metadata = resolverTestMeta(t, true)
	putCuratedWeaponNames(t, pdb.Metadata, "halo_infinite", "hinf_bandit", frEn("Bandit EVO", "Bandit EVO"))
	creerPrecisionFilm(t, pdb)
	ecrirePassePrecision(t, pdb, "mf1", "p1", pTestXUID, banditA, 10, 5, 0, true)
	ecrirePassePrecision(t, pdb, "mf2", "p1", pTestXUID, banditB, 30, 15, 1, true)
	ecrirePassePrecision(t, pdb, "mf2", "p1", pTestXUID, br75, 20, 10, 0, true)

	rows, err := NewWeaponAccuracyRepo(pdb).LoadWeaponAccuracyAggregated(context.Background(), "halo_infinite",
		port.WeaponAccuracyFilters{MatchIDs: []string{"mf1", "mf2"}, XUIDs: []string{pTestXUID}})
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	var bandits []port.WeaponAccuracyRow
	for _, r := range rows {
		if r.Label == "Bandit EVO" {
			bandits = append(bandits, r)
		}
	}
	if len(bandits) != 1 {
		t.Fatalf("%d entrées « Bandit EVO », attendu 1 : %+v", len(bandits), rows)
	}
	if b := bandits[0]; b.ShotsFired != 40 || b.ShotsLanded != 20 || !b.Approximate {
		t.Errorf("Bandit = %+v, attendu 20/40 approximatif (somme avant quotient)", b)
	}
	if len(rows) != 2 {
		t.Errorf("%d armes servies, attendu 2 (Bandit fusionné + BR75) : %+v", len(rows), rows)
	}
}
