package ascension

import (
	"context"
	"testing"

	"levelup/go-api/internal/analysis/playerdims"
	"levelup/go-api/internal/games"
	"levelup/go-api/internal/port"
)

// outnumberedDims rend, en plus du tableau des scores, une mesure nouvelle pour chaque joueur.
type outnumberedDims struct{ *fakeDims }

func (o outnumberedDims) Observations(ctx context.Context, fam port.DimFamily, read port.DimRead) ([]playerdims.Observation, error) {
	if fam != port.DimFamilyOutnumbered {
		return o.fakeDims.Observations(ctx, fam, read)
	}
	o.asked = append(o.asked, fam)
	var obs []playerdims.Observation
	for _, id := range read.MatchIDs {
		for i, x := range []string{me, "a", "b", "c"} {
			obs = append(obs, playerdims.Observation{MatchID: id, XUID: x, Key: playerdims.MeasureOutnumberedDeathShare, Value: 0.2 * float64(i)})
		}
	}
	return obs, nil
}

// Sans verdict de validité favorable, une mesure nouvelle est lue mais jamais servie ; le profil se sert sans elle.
func TestProfile_MesureNouvelleEcarteeSansVerdict(t *testing.T) {
	f := &fakeDims{n: 40}
	svc := New(func(context.Context, string) (Scope, error) {
		return Scope{XUID: me, Dims: outnumberedDims{f}, DamageTaken: true,
			Has: func(k games.CapabilityKey) bool { return k == games.CapFilmKillPositions }}, nil
	})
	got, err := svc.Profile(frCtx(), "joueur", "90d", testNow)
	if err != nil {
		t.Fatal(err)
	}
	if !got.EnoughData || len(got.Dimensions) == 0 {
		t.Fatalf("le profil doit se servir sans la mesure écartée : %+v", got)
	}
	for _, d := range got.Dimensions {
		for _, m := range d.Measures {
			if m.Key == playerdims.MeasureOutnumberedDeathShare {
				t.Fatalf("mesure nouvelle servie sans verdict : %+v", m)
			}
		}
	}
}
