package title

import (
	"path/filepath"
	"testing"
)

// Le fichier de temps forts vit en sous-dossier, sous la forme courte du match : jamais pris pour un
// artefact par les listages du dossier.
func TestHighlightsPath(t *testing.T) {
	p := NewPathResolver("root")
	full := "000d5950-aaaa-bbbb-cccc-0123456789ab"
	want := filepath.Join(p.ReplayArtifactsDir("halo_infinite"), "highlights", "000d5950.json.gz")
	for _, id := range []string{full, "000d5950"} {
		if got := p.HighlightsPath("halo_infinite", id); got != want {
			t.Errorf("HighlightsPath(%q) = %q, attendu %q", id, got, want)
		}
	}
	if filepath.Dir(want) == p.ReplayArtifactsDir("halo_infinite") {
		t.Errorf("le fichier de temps forts est à plat dans le dossier des artefacts : un listage le prendrait pour un artefact")
	}
	if got := HighlightsFileIn("dir", "abcd1234"); got != filepath.Join("dir", "highlights", "abcd1234.json.gz") {
		t.Errorf("HighlightsFileIn = %q", got)
	}
}
