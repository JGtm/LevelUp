package highlights

import (
	"testing"

	detector "levelup/go-api/internal/analysis/highlights"
)

// momentsAt fabrique un moment du détecteur sur [from, to] secondes de l'horloge du match.
func momentsAt(from, to int64) detector.Moment {
	return detector.Moment{ID: "m", StartMs: from * 1000, EndMs: to * 1000}
}

func TestMesurerNegatifs_UnMomentProposeSurUneFenetreEcarteeEstUneErreur(t *testing.T) {
	negs := []truthNegative{
		{Cle: "M31-N01", Match: "M31", Joueur: "J01", Debut: "1:00", Fin: "1:08"},
		{Cle: "M31-N02", Match: "M31", Joueur: "J01", Debut: "5:00", Fin: "5:08"},
		{Cle: "M31-N03", Match: "M31", Joueur: "J01"},                             // sans fenêtre : non jugeable
		{Cle: "M32-N01", Match: "M32", Joueur: "J02", Debut: "0:10", Fin: "0:18"}, // match sans rejeu
	}
	moments := func(match, joueur string) ([]detector.Moment, bool) {
		if match == "M31" && joueur == "J01" {
			// le premier recouvre la fenêtre N01 ; le second est loin de toute fenêtre écartée.
			return []detector.Moment{momentsAt(58, 66), momentsAt(200, 210)}, true
		}
		return nil, false
	}
	r := measureNegatives(negs, moments)
	if r.Total != 4 || r.Judged != 2 || r.Unjudgeable != 1 || r.Unreplayed != 1 {
		t.Errorf("bilan = %+v", r)
	}
	if len(r.Proposed) != 1 || r.Proposed[0] != "M31-N01" {
		t.Errorf("seul M31-N01 est proposé par le détecteur : %v", r.Proposed)
	}
}

func TestMesurerNegatifs_AucunNegatifAucuneErreur(t *testing.T) {
	r := measureNegatives(nil, func(string, string) ([]detector.Moment, bool) { return nil, false })
	if r.Total != 0 || len(r.Proposed) != 0 {
		t.Errorf("bilan = %+v", r)
	}
}

// negativeReport est le bilan des négatifs : ce que le détecteur propose encore alors que le joueur l'a écarté.
type negativeReport struct {
	Total       int
	Judged      int      // fenêtre et rejeu lus : le détecteur a pu être confronté au rejet
	Unjudgeable int      // rejet sans fenêtre
	Unreplayed  int      // match ou joueur introuvable dans les données locales
	Proposed    []string // clés des négatifs que le détecteur propose quand même (des erreurs)
}

// measureNegatives confronte le détecteur aux moments écartés : un moment proposé au joueur dont la fenêtre recouvre celle
// d'un moment écarté compte comme une erreur. `momentsOf` rend les moments détectés d'un joueur (clés anonymes), faux quand
// le match ou le joueur n'est pas lisible sur ce poste.
func measureNegatives(negs []truthNegative, momentsOf func(match, joueur string) ([]detector.Moment, bool)) negativeReport {
	r := negativeReport{Total: len(negs)}
	for _, n := range negs {
		if n.Debut == "" || n.Fin == "" {
			r.Unjudgeable++
			continue
		}
		moments, ok := momentsOf(n.Match, n.Joueur)
		from, err1 := parseClock(n.Debut)
		to, err2 := parseClock(n.Fin)
		if !ok || err1 != nil || err2 != nil {
			r.Unreplayed++
			continue
		}
		r.Judged++
		for _, m := range moments {
			if momentSpan(m).overlaps(span{from, to + 1}) {
				r.Proposed = append(r.Proposed, n.Cle)
				break
			}
		}
	}
	return r
}

func TestParseTruth_LitLesNegatifs(t *testing.T) {
	tf, err := parseTruth([]byte(`{"votes":[{"match":"M01","vote":"bon","debut":"0:10","fin":"0:20"}],
		"negatifs":[{"cle":"M03-N01","match":"M03","joueur":"J01","debut":"1:00","fin":"1:08"},{"cle":"M03-N02","match":"M03","joueur":"J01"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(tf.Votes) != 1 || len(tf.Negatifs) != 2 {
		t.Fatalf("votes %d, négatifs %d", len(tf.Votes), len(tf.Negatifs))
	}
	if n := tf.Negatifs[0]; n.Cle != "M03-N01" || n.Match != "M03" || n.Joueur != "J01" || n.Debut != "1:00" || n.Fin != "1:08" {
		t.Errorf("négatif lu : %+v", n)
	}
	if tf.Negatifs[1].Debut != "" {
		t.Errorf("un négatif sans fenêtre reste sans fenêtre : %+v", tf.Negatifs[1])
	}
}
