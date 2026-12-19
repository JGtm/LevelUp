package main

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"levelup/go-api/internal/analysis/playerdims"
	"levelup/go-api/internal/platform/duckdb/profilerepo"
	"levelup/go-api/internal/port"
)

// Toute mesure gardée du catalogue a sa famille de lecture : une mesure nouvelle sans entrée ne pourrait pas être examinée.
func TestFamillesDeValidite_CouvrentLesMesuresGardees(t *testing.T) {
	for _, d := range playerdims.Catalog() {
		if _, ok := famillesDeValidite[d.Key]; d.Guarded && !ok {
			t.Errorf("mesure gardée %s sans famille de lecture", d.Key)
		}
	}
}

func TestMesuresAExaminer(t *testing.T) {
	all, err := mesuresAExaminer("")
	if err != nil || len(all) != len(famillesDeValidite) {
		t.Fatalf("toutes les mesures gardées : %v, %v", all, err)
	}
	if one, err := mesuresAExaminer(playerdims.MeasureLostDuelShield); err != nil || len(one) != 1 {
		t.Fatalf("une mesure : %v, %v", one, err)
	}
	if _, err := mesuresAExaminer("accuracy"); err == nil {
		t.Fatal("une mesure non gardée doit être refusée")
	}
}

// fauxLecteur : 6 joueurs de 40 matchs ; la mesure d'usage vaut le niveau du joueur plus un bonus aux victoires,
// la mesure de morts est un bruit sans structure.
type fauxLecteur struct{}

func (fauxLecteur) ValidityParticipants(_ context.Context, since, _ time.Time) ([]profilerepo.ValidityParticipant, error) {
	var out []profilerepo.ValidityParticipant
	for p := 0; p < 6; p++ {
		for i := 0; i < 40; i++ {
			o := playerdims.OutcomeLoss
			if i%3 != 0 {
				o = playerdims.OutcomeWin
			}
			out = append(out, profilerepo.ValidityParticipant{
				MatchID: fmt.Sprintf("m%02d", i), XUID: fmt.Sprintf("p%d", p), Outcome: o,
				StartedAt: since.Add(time.Duration(i) * time.Hour),
			})
		}
	}
	return out, nil
}

func (fauxLecteur) Observations(_ context.Context, fam port.DimFamily, read port.DimRead) ([]playerdims.Observation, error) {
	var out []playerdims.Observation
	for _, id := range read.MatchIDs {
		var i int
		_, _ = fmt.Sscanf(id, "m%d", &i)
		for p := 0; p < 6; p++ {
			x := fmt.Sprintf("p%d", p)
			switch fam {
			case port.DimFamilyUsage:
				v := float64(p) + 0.01*float64((p*7+i*13)%5)
				if i%3 != 0 {
					v += 0.5
				}
				out = append(out, playerdims.Observation{MatchID: id, XUID: x, Key: playerdims.MeasureLostDuelShield, Value: v})
			case port.DimFamilyOutnumbered:
				out = append(out, playerdims.Observation{MatchID: id, XUID: x, Key: playerdims.MeasureOutnumberedDeathShare,
					Value: float64((p*31+i*17+p*i)%11) / 11})
			}
		}
	}
	return out, nil
}

func TestExaminerValidite_RapportEtVerdict(t *testing.T) {
	var buf bytes.Buffer
	now := time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)
	err := examinerValidite(context.Background(), &buf, fauxLecteur{},
		optionsValidite{mesures: "lost_duel_shield,outnumbered_death_share", mois: 12, lot: 7}, now)
	if err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	for _, want := range []string{
		"population : 240 participants, 40 matchs",
		"lost_duel_shield", "GARDÉE", `"lost_duel_shield": {Kept: true, Date: "2026-12-13"`,
		"outnumbered_death_share", "ÉCARTÉE",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("rapport sans %q :\n%s", want, out)
		}
	}
}

func TestExaminerValidite_PopulationRestreinte(t *testing.T) {
	var buf bytes.Buffer
	err := examinerValidite(context.Background(), &buf, fauxLecteur{},
		optionsValidite{mesures: "lost_duel_shield", joueurs: "p0,p1", mois: 12, lot: 400}, time.Now())
	if err != nil || !strings.Contains(buf.String(), "population : 80 participants") ||
		!strings.Contains(buf.String(), "ÉCARTÉE") {
		t.Fatalf("deux joueurs seulement : écartée pour trop peu de joueurs.\n%s\n%v", buf.String(), err)
	}
}

// lecteurSansUsage : la famille d'usage est illisible (copie non migrée), les autres se lisent.
type lecteurSansUsage struct{ fauxLecteur }

func (l lecteurSansUsage) Observations(ctx context.Context, fam port.DimFamily, read port.DimRead) ([]playerdims.Observation, error) {
	if fam == port.DimFamilyUsage {
		return nil, fmt.Errorf("colonne absente")
	}
	return l.fauxLecteur.Observations(ctx, fam, read)
}

// Une mesure illisible est « non mesurable » ; elle n'arrête ni la commande ni les autres mesures.
func TestExaminerValidite_MesureIllisibleNonMesurable(t *testing.T) {
	var out bytes.Buffer
	o := optionsValidite{mois: 12, lot: 400}
	if err := examinerValidite(context.Background(), &out, lecteurSansUsage{}, o, time.Now().UTC()); err != nil {
		t.Fatalf("la commande ne doit pas échouer : %v", err)
	}
	txt := out.String()
	if !strings.Contains(txt, "non mesurable") || !strings.Contains(txt, "couverture") {
		t.Fatalf("rapport inattendu : %s", txt)
	}
}
