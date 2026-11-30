// Package service — match_history_replay_3d_test.go : le repère « rejeu 3D » de la colonne « Rejeu » et le filtre
// `replay_scope = with_3d`. La scène 3D se lit en mémoire (une source, jamais un accès disque par ligne) ; hors
// bureau ou « Rejeu 3D » inactif, la source rend le type zéro et aucune ligne ne porte le repère.
package service

import (
	"context"
	"slices"
	"testing"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/port"
)

const (
	m3DEnregistre = "aaaa1111-0000-4000-8000-000000000001" // rejeu 2D, carte reconnue
	m3DSans2D     = "bbbb2222-0000-4000-8000-000000000002" // enregistré mais sans rejeu 2D
	m3DAncien     = "cccc3333-0000-4000-8000-000000000003" // rejeu 2D, jamais passé par la file
)

func sceneAvec(ids ...string) port.Replay3DAvailabilitySource {
	matches := map[string]port.Replay3DMatch{}
	for _, id := range ids {
		matches[id] = port.Replay3DMatch{}
	}
	scene := port.NewReplay3DAvailability(matches)
	return func() port.Replay3DAvailability { return scene }
}

func serviceReplay3D(src port.Replay3DAvailabilitySource) *MatchHistoryService {
	stub := &stubReplayService{shortIDs: []string{m3DEnregistre, m3DAncien}}
	svc := NewMatchHistoryService(&mockMatchHistoryRepo{rows: replayTestRows()}, "GT").WithReplay(stub)
	if src != nil {
		svc = svc.WithReplay3D(src)
	}
	return svc
}

// has_replay_3d : rejeu 2D ET carte reconnue, sur la bonne ligne seulement.
func TestGetPage_HasReplay3D_RejeuEtCarteReconnue(t *testing.T) {
	svc := serviceReplay3D(sceneAvec(m3DEnregistre, m3DSans2D))
	resp, err := svc.GetPage(context.Background(), domain.MatchHistoryQueryRequest{})
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, it := range resp.Table.Items {
		got[it.MatchID] = it.HasReplay3D
	}
	if !got[m3DEnregistre] {
		t.Error("rejeu 2D + carte reconnue : has_replay_3d attendu")
	}
	if got[m3DSans2D] {
		t.Error("sans rejeu 2D : pas de repère, même enregistré")
	}
	if got[m3DAncien] {
		t.Error("match jamais passé par la file : pas de repère")
	}
}

// Hors bureau ou 3D inactive : aucune source, ou une source zéro, aucun repère.
func TestGetPage_HasReplay3D_HorsBureauAucunRepere(t *testing.T) {
	for nom, src := range map[string]port.Replay3DAvailabilitySource{
		"source non câblée": nil,
		"scène fermée":      func() port.Replay3DAvailability { return port.Replay3DAvailability{} },
	} {
		t.Run(nom, func(t *testing.T) {
			resp, err := serviceReplay3D(src).GetPage(context.Background(), domain.MatchHistoryQueryRequest{})
			if err != nil {
				t.Fatal(err)
			}
			for _, it := range resp.Table.Items {
				if it.HasReplay3D {
					t.Errorf("%s : %s porte le repère", nom, it.MatchID)
				}
			}
		})
	}
}

// replay_scope = with_3d ne garde que les matchs qui s'ouvrent en 3D ; with garde tous ceux qui ont un rejeu 2D.
func TestGetPage_ReplayScope_With3D(t *testing.T) {
	svc := serviceReplay3D(sceneAvec(m3DEnregistre, m3DSans2D))
	cases := []struct {
		scope string
		want  []string
	}{
		{"with_3d", []string{m3DEnregistre}},
		{"with", []string{m3DEnregistre, m3DAncien}},
		{"without", []string{m3DSans2D}},
	}
	for _, c := range cases {
		resp, err := svc.GetPage(context.Background(), domain.MatchHistoryQueryRequest{ReplayScope: c.scope})
		if err != nil {
			t.Fatal(err)
		}
		got := replayRowMatchIDs(resp.Table.Items)
		slices.Sort(got)
		slices.Sort(c.want)
		if !slices.Equal(got, c.want) {
			t.Errorf("scope %q : %v, attendu %v", c.scope, got, c.want)
		}
	}
}

// Scène fermée : « avec rejeu 3D » ne garde rien (vérité mesurée, pas une panne).
func TestGetPage_ReplayScope_With3DSceneFermee(t *testing.T) {
	resp, err := serviceReplay3D(nil).GetPage(context.Background(), domain.MatchHistoryQueryRequest{ReplayScope: "with_3d"})
	if err != nil {
		t.Fatal(err)
	}
	if n := len(resp.Table.Items); n != 0 {
		t.Errorf("%d lignes, aucune attendue", n)
	}
}
