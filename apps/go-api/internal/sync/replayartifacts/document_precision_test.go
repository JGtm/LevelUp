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
)

// La lecture réduite du rattrapage donne la même passe que la lecture du document entier.
func TestLireDocumentPrecision_MemePasseQueLeDocumentEntier(t *testing.T) {
	doc := docZones(156)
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
	attendu := ProjeterPrecisionParArme(context.Background(), "m1", &doc, true)
	if got := ProjeterPrecision(context.Background(), "m1", *lu, true); !reflect.DeepEqual(got, attendu) {
		t.Errorf("passe réduite %+v, attendu %+v", got, attendu)
	}
	if _, err := LireDocumentPrecision(t.TempDir() + "/absent.json.gz"); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("fichier absent : %v, attendu os.ErrNotExist", err)
	}
}
