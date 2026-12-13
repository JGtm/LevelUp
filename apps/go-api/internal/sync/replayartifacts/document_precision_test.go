package replayartifacts

// document_precision_test.go — la lecture réduite du rattrapage de la précision par arme.

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"testing"

	"levelup/go-api/internal/replayartifact"

	"github.com/JGtm/halo-infinite-film-decoder/replay"
)

// La lecture réduite du rattrapage donne la même passe que la lecture du document entier.
func TestLireDocumentPrecision_MemePasseQueLeDocumentEntier(t *testing.T) {
	doc := docTetes([]replay.Hit{hit("111", "0x9D6AAED242C9679F", "Headshot"), hit("222", "0x9D6AAED242C9679F", "WeakSpot")})
	blob, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	reduit := t.TempDir() + "/doc.json.gz"
	if _, _, err := replayartifact.Write(context.Background(), reduit, blob); err != nil {
		t.Fatal(err)
	}
	lu, err := LireDocumentPrecision(reduit)
	if err != nil {
		t.Fatalf("LireDocumentPrecision: %v", err)
	}
	attendu := ProjeterPrecisionParArme("m1", &doc, true)
	if got := ProjeterPrecision("m1", *lu, true); !reflect.DeepEqual(got, attendu) {
		t.Errorf("passe réduite %+v, attendu %+v", got, attendu)
	}
	if _, err := LireDocumentPrecision(t.TempDir() + "/absent.json.gz"); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("fichier absent : %v, attendu os.ErrNotExist", err)
	}
}
