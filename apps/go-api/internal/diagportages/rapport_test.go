package diagportages

import (
	"bytes"
	"strings"
	"testing"
)

func TestFilmEcrire_LibellesNeutres(t *testing.T) {
	f := Assembler("abcd1234",
		map[uint64][]Intervalle{76561198000001234: {{1000, 5000}}},
		map[uint64][]Intervalle{76561198000001234: {{1000, 9000}}},
		map[uint64][]Vie{76561198000001234: {{DebutMS: 0, FinMS: 20000, PorteurMS: 4100}}}, 500)
	var b bytes.Buffer
	f.Ecrire(&b)
	s := b.String()
	for _, attendu := range []string{"film abcd1234 : 1 joueur(s), 1 avec écart", "joueur 1 (xuid ...1234)",
		"cause=decodeur", "seul document : debut=5000 fin=9000 duree=4000"} {
		if !strings.Contains(s, attendu) {
			t.Errorf("sortie sans %q :\n%s", attendu, s)
		}
	}
	if strings.Contains(s, "76561198000001234") {
		t.Errorf("xuid complet dans la sortie :\n%s", s)
	}
}
