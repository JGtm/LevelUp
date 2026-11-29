package static

import "testing"

func TestMapHeroURL(t *testing.T) {
	cases := []struct {
		name                   string
		slug, mapID, versionID string
		want                   string
	}{
		{"complet", "halo_infinite", "m-1", "v-1", "/api/v1/assets/maps/halo_infinite/m-1/hero?v=v-1"},
		{"sans version", "halo_infinite", "m-1", "", ""},
		{"sans carte", "halo_infinite", "", "v-1", ""},
		{"sans titre", "", "m-1", "v-1", ""},
	}
	for _, c := range cases {
		if got := MapHeroURL(c.slug, c.mapID, c.versionID); got != c.want {
			t.Errorf("%s : MapHeroURL = %q, want %q", c.name, got, c.want)
		}
	}
}

func TestMapThumbURL(t *testing.T) {
	if got, want := MapThumbURL("halo_infinite", "m-1"), "/api/v1/assets/maps/halo_infinite/m-1/thumb"; got != want {
		t.Errorf("MapThumbURL = %q, want %q", got, want)
	}
	if got := MapThumbURL("halo_infinite", ""); got != "" {
		t.Errorf("sans carte : %q, want vide", got)
	}
	if got := MapThumbURL("", "m-1"); got != "" {
		t.Errorf("sans titre : %q, want vide", got)
	}
}
