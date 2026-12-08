package main

import (
	"reflect"
	"testing"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/games/halo_infinite/haloadapter"
)

// TestParseAssetTypes : vide = les quatre types, sinon la liste donnée, espaces et vides retirés.
func TestParseAssetTypes(t *testing.T) {
	if got := parseAssetTypes(""); len(got) != 4 {
		t.Errorf("types par défaut = %v, quatre attendus", got)
	}
	want := []haloadapter.AssetType{haloadapter.AssetTypeMap, haloadapter.AssetTypePlaylist}
	if got := parseAssetTypes(" map, ,playlist "); !reflect.DeepEqual(got, want) {
		t.Errorf("types = %v, attendu %v", got, want)
	}
}

// TestParseLangs : vide = toutes les langues cibles ; une langue inconnue est écartée ; sans
// aucune langue valide, la langue par défaut.
func TestParseLangs(t *testing.T) {
	if got := parseLangs(""); !reflect.DeepEqual(got, domain.TargetLanguages) {
		t.Errorf("langues par défaut = %v", got)
	}
	if got := parseLangs("zz-ZZ"); !reflect.DeepEqual(got, []string{domain.DefaultLanguage}) {
		t.Errorf("aucune langue valide : langue par défaut attendue, got %v", got)
	}
	if got := parseLangs(domain.TargetLanguages[0] + ",zz-ZZ"); !reflect.DeepEqual(got, []string{domain.TargetLanguages[0]}) {
		t.Errorf("langue inconnue non écartée : %v", got)
	}
}

// TestFilterToFetch : sans --force, seuls les assets absents de la base sont à récupérer.
func TestFilterToFetch(t *testing.T) {
	ids := []string{"a", "b", "c"}
	existing := map[string]bool{"b": true}
	if got := filterToFetch(ids, existing, false); !reflect.DeepEqual(got, []string{"a", "c"}) {
		t.Errorf("sans force = %v", got)
	}
	if got := filterToFetch(ids, existing, true); !reflect.DeepEqual(got, ids) {
		t.Errorf("avec force = %v", got)
	}
}
