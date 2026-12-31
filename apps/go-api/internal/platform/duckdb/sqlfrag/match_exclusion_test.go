package sqlfrag

import (
	"errors"
	"testing"
)

func TestSQLMatchIDNotIn(t *testing.T) {
	for _, tc := range []struct {
		nom  string
		ids  []string
		want string
	}{
		{"aucun exclu", nil, ""},
		{"deux exclus", []string{"a", "b"}, " AND mp.match_id NOT IN ('a','b')"},
		{"quote doublée", []string{"a'b"}, " AND mp.match_id NOT IN ('a''b')"},
		{"identifiant à %, écarté", []string{"a%d"}, ""},
	} {
		if got := SQLMatchIDNotIn("mp.match_id", tc.ids); got != tc.want {
			t.Errorf("%s : %q, attendu %q", tc.nom, got, tc.want)
		}
	}
}

func TestIsSchemaMissing(t *testing.T) {
	for msg, want := range map[string]bool{
		"Catalog Error: Table with name x does not exist!":                        true,
		`Binder Error: Referenced column "is_excluded" not found in FROM clause!`: true,
		"IO Error: Could not read from file":                                      false,
	} {
		if got := IsSchemaMissing(errors.New(msg)); got != want {
			t.Errorf("%q : %v, attendu %v", msg, got, want)
		}
	}
	if IsSchemaMissing(nil) {
		t.Error("nil n'est pas un schéma absent")
	}
}
