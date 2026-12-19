package ascension

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"levelup/go-api/internal/analysis/patterns"
	"levelup/go-api/internal/analysis/playerdims"
	"levelup/go-api/internal/games"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/sync/skill"
)

// scopedDims : 100 matchs, un par jour. Indices 0 et 1 modulo 4 classés (50), 2 sociaux (25), 3 autres (25).
// Sur 90 jours : 90 matchs, dont 46 classés, 22 sociaux et 22 autres. Les comptes du sélecteur ne portent que sur la période.
func scopedDims() *fakeDims {
	return &fakeDims{n: 100, varied: true, mu: skill.SkillTiers[2].MinRating + 1, lusrN: 50,
		kind: func(i int) playerdims.MatchKind {
			switch i % 4 {
			case 0, 1:
				return playerdims.MatchKindRanked
			case 2:
				return playerdims.MatchKindSocial
			}
			return playerdims.MatchKindOther
		}}
}

func TestProfile_PerimetreTroisProfilsDistincts(t *testing.T) {
	var accuracy [3]float64
	for i, scope := range []string{"all", "ranked", "social"} {
		f := scopedDims()
		got, err := newService(f).ProfileInScope(frCtx(), "joueur", "90d", scope, testNow)
		if err != nil {
			t.Fatal(err)
		}
		if got.Scope != scope {
			t.Errorf("périmètre servi %q, attendu %q", got.Scope, scope)
		}
		if c := got.ScopeMatches; c.All != 90 || c.Ranked != 46 || c.Social != 22 {
			t.Errorf("%s : compte par périmètre = %+v, attendu 90 / 46 / 22 (matchs de la période, sans élargissement)", scope, c)
		}
		if scope == "social" {
			// 22 matchs dans la fenêtre : élargie à la totalité du périmètre (25), toujours sous le seuil.
			if got.EnoughData || len(got.Dimensions) != 0 || got.Window.Matches != 25 {
				t.Errorf("périmètre vide : profil %+v, attendu en construction", got)
			}
			if len(f.obsIDs) != 0 {
				t.Errorf("aucune lecture attendue sous le seuil, reçu %d matchs", len(f.obsIDs))
			}
			continue
		}
		want := map[string]int{"all": 90, "ranked": 46}[scope]
		if !got.EnoughData || got.Window.Matches != want {
			t.Fatalf("%s : fenêtre %+v, attendu %d matchs", scope, got.Window, want)
		}
		for _, id := range f.obsIDs {
			var idx int
			_, _ = fmt.Sscanf(id, "m%d", &idx)
			if scope == "ranked" && idx%4 > 1 {
				t.Fatalf("périmètre classé : match %s lu hors périmètre", id)
			}
		}
		for _, d := range got.Dimensions {
			if d.Key == "shooting" {
				accuracy[i] = *d.Position
			}
		}
	}
	if accuracy[0] == accuracy[1] || accuracy[0] == 0 || accuracy[1] == 0 {
		t.Errorf("positions de tir all=%v ranked=%v : les deux profils doivent différer", accuracy[0], accuracy[1])
	}
}

func TestProfile_PerimetrePaliersEtContextes(t *testing.T) {
	f := scopedDims()
	f.csr = &port.RankedCSR{PlaylistName: "Arene", Matches: 30, Value: 760, Tier: "Gold", SubTier: 4}
	rows := make([]patterns.MatchRow, 0, 90)
	for i := 0; i < 90; i++ {
		rows = append(rows, patterns.MatchRow{MatchID: fmt.Sprintf("m%03d", i), PlayedAt: testNow.AddDate(0, 0, -i-1), Mode: "Slayer", MapID: "map-y", Outcome: 2, SessionID: "s"})
	}
	pat := &fakePatterns{all: rows}
	svc := New(func(context.Context, string) (Scope, error) {
		return Scope{XUID: me, Dims: f, Patterns: pat, DamageTaken: true, Has: func(games.CapabilityKey) bool { return false }}, nil
	})
	got, err := svc.ProfileInScope(frCtx(), "joueur", "90d", "ranked", testNow)
	if err != nil {
		t.Fatal(err)
	}
	if len(f.boundIDs) != 90 || len(f.rankedIDs) != 90 {
		t.Errorf("les paliers se lisent sur la fenêtre entière : %d / %d matchs, attendu 90", len(f.boundIDs), len(f.rankedIDs))
	}
	if got.NextTierRanked == nil {
		t.Error("le palier classé reste servi")
	}
	n := 0
	for _, c := range got.Contexts {
		if c.Kind == "map" {
			n = c.Matches
		}
	}
	if n != 0 && n != 46 {
		t.Errorf("contexte de carte sur %d matchs, attendu ceux du périmètre (46)", n)
	}
}

func TestProfile_PerimetreInconnu(t *testing.T) {
	_, err := newService(scopedDims()).ProfileInScope(frCtx(), "joueur", "90d", "firefight", testNow)
	if err == nil || !errors.Is(err, port.ErrAscensionScope) {
		t.Errorf("err = %v, attendu ErrAscensionScope", err)
	}
}

// Le match classé date d'avant la période : le compte du sélecteur dit 0 (période choisie), alors que le
// profil du périmètre s'ouvre, lui, sur la période élargie.
func TestProfile_ComptesDuSelecteurSansElargissement(t *testing.T) {
	f := &fakeDims{n: 100, varied: true, mu: skill.SkillTiers[2].MinRating + 1, lusrN: 50,
		kind: func(i int) playerdims.MatchKind {
			if i == 99 { // le plus ancien (un match par jour, le plus récent est l'indice 0)
				return playerdims.MatchKindRanked
			}
			return playerdims.MatchKindSocial
		}}
	got, err := newService(f).ProfileInScope(frCtx(), "joueur", "90d", "ranked", testNow)
	if err != nil {
		t.Fatal(err)
	}
	if c := got.ScopeMatches; c.All != 90 || c.Ranked != 0 || c.Social != 90 {
		t.Errorf("comptes = %+v, attendu 90 / 0 / 90 sur la période choisie", c)
	}
	if !got.Window.Widened || got.Window.Matches != 1 {
		t.Errorf("le contenu du profil reste élargi : fenêtre %+v", got.Window)
	}
}
