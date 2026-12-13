package domain

import "testing"

func ptr(v int64) *int64 { return &v }

// Un rejet rangé avec sa fenêtre écarte tout moment du même match et du même joueur dont l'acte d'ancrage y tombe ; un
// rejet sans fenêtre n'écarte que l'identité exacte (règle d'avant la fenêtre).
func TestRejectedMoments_Rejects(t *testing.T) {
	r := RejectedMoments{
		Exact: map[string]struct{}{
			MomentVoteKey("aaaa1111", "id-fenetre", "1001"): {},
			MomentVoteKey("aaaa1111", "id-ancien", "1002"):  {},
		},
		Windows: []RejectedWindow{{ShortMatchID: "aaaa1111", XUID: "1001", StartMs: 10_000, EndMs: 20_000}},
	}
	cases := []struct {
		name      string
		match, id string
		xuid      string
		anchor    *int64
		want      bool
	}{
		{"identité exacte", "AAAA1111", "id-fenetre", "1001", nil, true},
		{"ancre déplacée dans la fenêtre", "aaaa1111", "autre-id", "1001", ptr(15_000), true},
		{"ancre sur le bord de la fenêtre", "aaaa1111", "autre-id", "1001", ptr(20_000), true},
		{"ancre hors de la fenêtre", "aaaa1111", "autre-id", "1001", ptr(20_001), false},
		{"autre joueur, ancre dans la fenêtre", "aaaa1111", "autre-id", "1002", ptr(15_000), false},
		{"autre match, ancre dans la fenêtre", "bbbb2222", "autre-id", "1001", ptr(15_000), false},
		{"ancien rejet sans fenêtre : identité exacte", "aaaa1111", "id-ancien", "1002", nil, true},
		{"ancien rejet sans fenêtre : autre identité, aucune fenêtre", "aaaa1111", "autre-id", "1002", ptr(15_000), false},
		{"ancre inconnue, autre identité", "aaaa1111", "autre-id", "1001", nil, false},
	}
	for _, c := range cases {
		if got := r.Rejects(c.match, c.id, c.xuid, c.anchor); got != c.want {
			t.Errorf("%s : Rejects = %v, attendu %v", c.name, got, c.want)
		}
	}
	if (RejectedMoments{}).Len() != 0 || r.Len() != 2 {
		t.Errorf("Len : %d", r.Len())
	}
}

// Un moment porté par un clip vivant reste listé, même quand l'ancre tombe dans la fenêtre d'un autre rejet : le clip refait
// rend le moment à la liste (D-10), aucune fenêtre ne le recache.
func TestRejectedMoments_ClipVivantEmportesurUneFenetre(t *testing.T) {
	r := RejectedMoments{
		Exact:   map[string]struct{}{MomentVoteKey("aaaa1111", "id-rejete", "1001"): {}},
		Windows: []RejectedWindow{{ShortMatchID: "aaaa1111", XUID: "1001", StartMs: 10_000, EndMs: 20_000}},
		Alive:   map[string]struct{}{MomentVoteKey("aaaa1111", "id-voisin", "1001"): {}},
	}
	if r.Rejects("AAAA1111", "id-voisin", "1001", ptr(15_000)) {
		t.Error("le moment d'un clip vivant ne doit pas être écarté par la fenêtre d'un autre rejet")
	}
	if !r.Rejects("aaaa1111", "id-sans-clip", "1001", ptr(15_000)) {
		t.Error("un moment sans clip, ancre dans la fenêtre, reste écarté")
	}
	if !r.Rejects("aaaa1111", "id-rejete", "1001", nil) {
		t.Error("le moment rejeté lui-même reste écarté")
	}
}
