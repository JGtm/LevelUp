package replayartifact

import (
	"bytes"
	"errors"
	"testing"
)

func TestUnpack_RendLesOctetsDePack(t *testing.T) {
	doc := []byte(`{"matchId":"m-1","tracks":[1,2,3]}`)
	packed, err := Pack(doc)
	if err != nil {
		t.Fatalf("Pack: %v", err)
	}
	// La borne est INCLUSE : un contenu exactement à la borne passe.
	got, err := Unpack(packed, int64(len(doc)))
	if err != nil {
		t.Fatalf("Unpack: %v", err)
	}
	if !bytes.Equal(got, doc) {
		t.Fatalf("Unpack = %q, attendu %q", got, doc)
	}
}

func TestUnpack_RefuseAuDelaDeLaBorne(t *testing.T) {
	packed, err := Pack(bytes.Repeat([]byte("a"), 4096))
	if err != nil {
		t.Fatalf("Pack: %v", err)
	}
	if _, err := Unpack(packed, 4095); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("err = %v, attendu ErrTooLarge", err)
	}
	// Deux membres gzip concaténés se décompressent à la suite : la borne porte sur leur total.
	if _, err := Unpack(append(bytes.Clone(packed), packed...), 4096); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("deux membres : err = %v, attendu ErrTooLarge", err)
	}
}

func TestUnpack_FluxIllisible(t *testing.T) {
	packed, err := Pack(bytes.Repeat([]byte("a"), 4096))
	if err != nil {
		t.Fatalf("Pack: %v", err)
	}
	for nom, flux := range map[string][]byte{
		"vide": nil, "pas du gzip": []byte(`{"matchId":"m"}`), "tronqué": packed[:len(packed)-4],
	} {
		if _, err := Unpack(flux, 1<<20); err == nil || errors.Is(err, ErrTooLarge) {
			t.Errorf("%s : err = %v, attendu une erreur de lecture", nom, err)
		}
	}
}
