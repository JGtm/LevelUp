package service

import (
	"context"
	"testing"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/legacymatch"
)

func strp(s string) *string { return &s }

// TestBuildMatchHeader_MapHeroURL : le champ de l'en-tête recopie celui du dépôt, avec ou sans
// miniature ; sans valeur du dépôt (capability absente, version inconnue) il reste nil. La
// cascade de la miniature ne change pas.
func TestBuildMatchHeader_MapHeroURL(t *testing.T) {
	hero := "/api/v1/assets/maps/halo_infinite/m1/hero?v=v1"
	thumb := "/static/maps/halo_infinite/Streets.png"

	h := buildMatchHeader(context.Background(), "m1",
		&domain.MatchMetaRaw{MapHeroURL: &hero, MapImageURL: &thumb}, nil, nil, nil, nil, false)
	if h.MapHeroURL == nil || *h.MapHeroURL != hero {
		t.Errorf("MapHeroURL = %v, want %q", h.MapHeroURL, hero)
	}
	if h.MapImageURL == nil || *h.MapImageURL != thumb {
		t.Errorf("MapImageURL = %v, want %q (inchangée)", h.MapImageURL, thumb)
	}

	h = buildMatchHeader(context.Background(), "m1", &domain.MatchMetaRaw{MapImageURL: &thumb}, nil, nil, nil, nil, false)
	if h.MapHeroURL != nil {
		t.Errorf("sans valeur du dépôt : MapHeroURL = %q, want nil", *h.MapHeroURL)
	}
	if h.MapImageURL == nil || *h.MapImageURL != thumb {
		t.Errorf("MapImageURL = %v, want %q", h.MapImageURL, thumb)
	}
}

func thumbFn(id string) string { return "/api/v1/assets/maps/halo_infinite/" + id + "/thumb" }

// TestEnrichRow_MapThumbURL : la ligne d'historique porte la vignette quand le résolveur est
// injecté et que la carte est connue ; sinon le champ est nil.
func TestEnrichRow_MapThumbURL(t *testing.T) {
	r := domain.MatchHistoryRawRow{MatchID: "m1", MapID: strp("map-1"), MapName: i18n.Text{i18n.Fallback: "Streets"}}

	with := enrichRow(r, nil, rowFormatters{mapThumb: thumbFn}, i18n.Default)
	if with.MapThumbURL == nil || *with.MapThumbURL != thumbFn("map-1") {
		t.Errorf("MapThumbURL = %v, want %q", with.MapThumbURL, thumbFn("map-1"))
	}
	if without := enrichRow(r, nil, rowFormatters{}, i18n.Default); without.MapThumbURL != nil {
		t.Errorf("sans résolveur : MapThumbURL = %q, want nil", *without.MapThumbURL)
	}
	r.MapID = nil
	if noMap := enrichRow(r, nil, rowFormatters{mapThumb: thumbFn}, i18n.Default); noMap.MapThumbURL != nil {
		t.Errorf("sans carte : MapThumbURL = %q, want nil", *noMap.MapThumbURL)
	}
}

// TestAttachSessionMapThumbs : la vignette est posée ligne à ligne ; sans résolveur, rien ne change.
func TestAttachSessionMapThumbs(t *testing.T) {
	src := []legacymatch.StatsMatchRow{{MatchID: "a", MapID: "map-a"}, {MatchID: "b"}}
	rows := buildSessionDetailRows(src, nil, "fr", nil, nil)

	attachSessionMapThumbs(rows, src, nil)
	if rows[0].MapThumbURL != nil {
		t.Errorf("sans résolveur : MapThumbURL = %q, want nil", *rows[0].MapThumbURL)
	}
	attachSessionMapThumbs(rows, src, thumbFn)
	if rows[0].MapThumbURL == nil || *rows[0].MapThumbURL != thumbFn("map-a") {
		t.Errorf("ligne a : MapThumbURL = %v, want %q", rows[0].MapThumbURL, thumbFn("map-a"))
	}
	if rows[1].MapThumbURL != nil {
		t.Errorf("ligne b (sans carte) : MapThumbURL = %q, want nil", *rows[1].MapThumbURL)
	}
	// Longueurs différentes : jamais de pose décalée.
	attachSessionMapThumbs(rows[:1], src, thumbFn)
}
