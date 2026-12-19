package highlights

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"
	"testing"

	detector "levelup/go-api/internal/analysis/highlights"
)

// empreintesMedailles range, par révision du détecteur, l'empreinte de la table des catégories de médaille.
// Une médaille ajoutée, retirée ou reclassée change des moments : sans montée de `detector.Revision`, un
// fichier de temps forts calculé avec l'ancienne table serait pris pour courant.
var empreintesMedailles = map[int]string{
	4: "e08c271662e6a7d7",
}

// empreinteDesMedailles : empreinte du contenu de la table, indépendante de l'ordre de la carte.
func empreinteDesMedailles() string {
	lines := make([]string, 0, len(medalCategories))
	for name, cat := range medalCategories {
		lines = append(lines, fmt.Sprintf("%q=%q", name, cat))
	}
	sort.Strings(lines)
	sum := sha256.Sum256([]byte(strings.Join(lines, "\n")))
	return hex.EncodeToString(sum[:8])
}

// TestEmpreinteDeLaTableDesMedailles : modifier `medalCategories` sans monter `detector.Revision` fait échouer
// le test.
func TestEmpreinteDeLaTableDesMedailles(t *testing.T) {
	got := empreinteDesMedailles()
	want, ok := empreintesMedailles[detector.Revision]
	if !ok {
		t.Fatalf("révision %d du détecteur sans empreinte de la table des médailles : ajouter %q à `empreintesMedailles`",
			detector.Revision, got)
	}
	if got != want {
		t.Fatalf("la table des catégories de médaille a changé (empreinte %s, attendue %s pour la révision %d) : "+
			"monter `Revision` dans analysis/highlights/params.go, puis ajouter la nouvelle empreinte à "+
			"`empreintesMedailles`", got, want, detector.Revision)
	}
}
