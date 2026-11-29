package teammates

import (
	"testing"

	"levelup/go-api/internal/domain"
)

func thumbFn(id string) string { return "/api/v1/assets/maps/halo_infinite/" + id + "/thumb" }

// TestAttachSquadMapThumbs : la vignette se retrouve par match dans les lignes sources (l'historique
// est dédoublonné), et reste absente sans résolveur ou sans carte connue.
func TestAttachSquadMapThumbs(t *testing.T) {
	src := []domain.SquadMatchRow{{MatchID: "a", MapID: "map-a"}, {MatchID: "b"}}
	history := []domain.SquadMatchHistoryRow{{MatchID: "b"}, {MatchID: "a"}}

	attachSquadMapThumbs(history, src, nil)
	if history[1].MapThumbURL != nil {
		t.Errorf("sans résolveur : MapThumbURL = %q, want nil", *history[1].MapThumbURL)
	}
	attachSquadMapThumbs(history, src, thumbFn)
	if history[1].MapThumbURL == nil || *history[1].MapThumbURL != thumbFn("map-a") {
		t.Errorf("match a : MapThumbURL = %v, want %q", history[1].MapThumbURL, thumbFn("map-a"))
	}
	if history[0].MapThumbURL != nil {
		t.Errorf("match b (sans carte) : MapThumbURL = %q, want nil", *history[0].MapThumbURL)
	}
}
