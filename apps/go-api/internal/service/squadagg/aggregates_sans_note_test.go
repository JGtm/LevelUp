package squadagg

import (
	"testing"

	"levelup/go-api/internal/games/canonical"
)

func ligneNotee(kills, deaths int, note *float64, issue canonical.Outcome) canonical.PlayerMatchRow {
	r := canonical.PlayerMatchRow{}
	r.Self.Kills, r.Self.Deaths, r.Self.Outcome = &kills, &deaths, issue
	r.Enrichment.PerformanceScore = note
	return r
}

func ptrNote(v float64) *float64 { return &v }

func rowsDe(rows ...canonical.PlayerMatchRow) []canonical.PlayerMatchRow { return rows }

// Un joueur sans aucune note n'a ni score, ni libelle, ni comparaison : jamais un K/D deguise.
func TestBuildPlayerScoreCards_SansNotePasDeScore(t *testing.T) {
	cartes := buildPlayerScoreCards(map[string][]canonical.PlayerMatchRow{
		"a": rowsDe(ligneNotee(10, 5, ptrNote(80), canonical.OutcomeWin)),
		"b": rowsDe(ligneNotee(6, 5, ptrNote(60), canonical.OutcomeWin)),
		"c": rowsDe(ligneNotee(12, 4, nil, canonical.OutcomeWin)),
	}, nil)
	par := map[string]int{}
	for i, c := range cartes {
		par[c.Gamertag] = i
	}
	c := cartes[par["c"]]
	if c.Score != nil || c.Label != "" || c.Comparison != "" {
		t.Errorf("carte sans note : score, libelle et comparaison vides attendus, got %+v", c)
	}
	if c.Kills != 12 || c.KDRatio != 3 {
		t.Errorf("les autres chiffres de la carte restent servis, got %+v", c)
	}
	// Moyenne des seules cartes notees : (80+60)/2 = 70 ; a = +10 (above), b = -10 (below).
	if cartes[par["a"]].Comparison != "above" || cartes[par["b"]].Comparison != "below" {
		t.Errorf("comparaison entre cartes notees seulement : a above, b below ; got %q %q",
			cartes[par["a"]].Comparison, cartes[par["b"]].Comparison)
	}
}

func TestBuildPlayerScoreCards_AucuneNote(t *testing.T) {
	cartes := buildPlayerScoreCards(map[string][]canonical.PlayerMatchRow{
		"a": rowsDe(ligneNotee(10, 5, nil, canonical.OutcomeWin)),
	}, nil)
	if len(cartes) != 1 || cartes[0].Score != nil || cartes[0].Comparison != "" {
		t.Errorf("aucune note : carte sans score ni comparaison attendue, got %+v", cartes)
	}
}

// Le score d'escouade avec un joueur non note est celui de l'escouade sans lui, pour la partie
// qui depend de la note ; les bonus independants de la note restent calcules sur tous.
func TestBuildSquadScoreCard_NonNoteSansEffetSurLaMoyenne(t *testing.T) {
	notes := map[string][]canonical.PlayerMatchRow{
		"a": rowsDe(ligneNotee(10, 5, ptrNote(80), canonical.OutcomeWin)),
		"b": rowsDe(ligneNotee(8, 4, ptrNote(50), canonical.OutcomeWin)),
	}
	sans := buildSquadScoreCard(buildPlayerScoreCards(notes, nil))
	notes["c"] = rowsDe(ligneNotee(9, 4, nil, canonical.OutcomeWin))
	avec := buildSquadScoreCard(buildPlayerScoreCards(notes, nil))
	if sans == nil || avec == nil {
		t.Fatal("score d'escouade attendu")
	}
	if sans.BaseAvg != 65 || avec.BaseAvg != 65 {
		t.Errorf("moyenne de base sur les seules cartes notees : 65 attendu, got %v / %v", sans.BaseAvg, avec.BaseAvg)
	}
	// Les bonus restent calcules sur les trois joueurs (taux de victoire, K/D minimal, equilibre).
	if avec.MinKD != 2 || avec.TeamWinRate != 1 {
		t.Errorf("bonus independants de la note sur tous les joueurs, got minKD=%v winRate=%v", avec.MinKD, avec.TeamWinRate)
	}
}

func TestBuildSquadScoreCard_AucunJoueurNotePasDeScore(t *testing.T) {
	cartes := buildPlayerScoreCards(map[string][]canonical.PlayerMatchRow{
		"a": rowsDe(ligneNotee(10, 5, nil, canonical.OutcomeWin)),
		"b": rowsDe(ligneNotee(8, 4, nil, canonical.OutcomeWin)),
	}, nil)
	if got := buildSquadScoreCard(cartes); got != nil {
		t.Errorf("aucun joueur note : pas de score d'escouade, got %+v", got)
	}
}
