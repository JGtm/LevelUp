package weaponprecision

import (
	"fmt"
	"math"
	"testing"
	"time"

	"levelup/go-api/internal/domain"
)

const (
	testXUID = "xuid(1)"
	br75     = "0xBR75"
	needler  = "0xNEEDLER"
)

func i64(v int64) *int64 { return &v }

func near(t *testing.T, name string, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 1e-9 {
		t.Errorf("%s = %v, attendu %v", name, got, want)
	}
}

func scope(ids ...string) []ScopeMatch {
	out := make([]ScopeMatch, len(ids))
	for i, id := range ids {
		out[i] = ScopeMatch{ID: id, MapLabel: "Map " + id, Start: time.Date(2026, 12, 1+i, 12, 0, 0, 0, time.UTC)}
	}
	return out
}

func row(match, weapon string, shots int64, hits float64, zones *domain.WeaponZoneHits) domain.WeaponPrecisionRow {
	return domain.WeaponPrecisionRow{
		MatchID: match, XUID: testXUID, WeaponID: weapon, Shots: shots, Hits: hits, Zones: zones, Sufficient: true,
	}
}

// zh range des zones : tête, torse, puis le reste en « sans zone ».
func zh(head, chest, none float64) *domain.WeaponZoneHits {
	return &domain.WeaponZoneHits{Head: head, Chest: chest, Unknown: none}
}

func counter(match string, shots, hits int64) domain.MatchShotCounter {
	return domain.MatchShotCounter{MatchID: match, XUID: testXUID, ShotsFired: i64(shots), ShotsHit: i64(hits)}
}

func infinite(matches []ScopeMatch, rows []domain.WeaponPrecisionRow, counters []domain.MatchShotCounter) Input {
	return Input{
		XUID: testXUID, Matches: matches, Rows: rows, Counters: counters,
		ZonesAvailable: true,
	}
}

func matchID(i int) string { return fmt.Sprintf("m%02d", i) }
