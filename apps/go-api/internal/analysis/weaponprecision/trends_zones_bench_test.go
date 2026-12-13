package weaponprecision

import (
	"testing"
	"time"

	"levelup/go-api/internal/domain"
)

// benchTrendsInput construit un gros périmètre de Tendances : nMatches matchs sur 730 jours, nWeapons armes
// par match, zones connues sur tous les matchs.
func benchTrendsInput(nMatches, nWeapons int) (Input, TrendsOptions) {
	now := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)
	in := Input{XUID: testXUID, ZonesAvailable: true}
	for i := 0; i < nMatches; i++ {
		id := matchID(i)
		in.Matches = append(in.Matches, ScopeMatch{ID: id, Start: now.Add(-time.Duration(i) * 8 * time.Hour)})
		in.Counters = append(in.Counters, counter(id, int64(100*nWeapons), int64(40*nWeapons)))
		for w := 0; w < nWeapons; w++ {
			in.Rows = append(in.Rows, row(id, "0xW"+matchID(w), 100, 40, &domain.WeaponZoneHits{
				Head: 12, Chest: 14, Pelvis: 4, LeftArm: 3, RightArm: 3, LeftLeg: 2, RightLeg: 2,
			}))
		}
	}
	return in, TrendsOptions{Now: now, Loc: time.UTC, MaxWeapons: TrendsMaxWeapons}
}

// BenchmarkTrends mesure le calcul de la page Tendances sur un gros profil (2 000 matchs, 12 armes) :
// la carte « Précision par arme » seule, puis avec la carte « Zones touchées ».
func BenchmarkTrends(b *testing.B) {
	in, opts := benchTrendsInput(2000, 12)
	b.Run("precision_seule", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			BuildTrendsRows(in, opts)
		}
	})
	b.Run("avec_zones", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			BuildTrendsRows(in, opts)
			BuildTrendsZones(in, "", opts)
		}
	})
}
