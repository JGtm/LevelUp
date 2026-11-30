package service

import (
	"testing"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/port"
)

// Les tuiles de l'Accueil portent has_replay_3d : rejeu 2D ET carte reconnue, sur la bonne tuile seulement ; une
// scène fermée (type zéro) ne pose rien.
func TestApplyReplayAvailabilityToRecentItems_Repere3D(t *testing.T) {
	two := port.ReplayAvailability{"aaaa1111": {}, "cccc3333": {}}
	scene := port.NewReplay3DAvailability(map[string]port.Replay3DMatch{
		m3DEnregistre: {}, m3DSans2D: {},
	})
	items := []domain.RecentMatchItem{{MatchID: m3DEnregistre}, {MatchID: m3DSans2D}, {MatchID: m3DAncien}}
	applyReplayAvailabilityToRecentItems(two, scene, items)
	if !items[0].HasReplay || !items[0].HasReplay3D {
		t.Errorf("rejeu 2D + carte reconnue : %+v", items[0])
	}
	if items[1].HasReplay3D {
		t.Error("sans rejeu 2D : pas de repère")
	}
	if !items[2].HasReplay || items[2].HasReplay3D {
		t.Errorf("rejeu 2D jamais préparé en 3D : repère absent, rejeu présent : %+v", items[2])
	}

	closed := []domain.RecentMatchItem{{MatchID: m3DEnregistre}}
	applyReplayAvailabilityToRecentItems(two, port.Replay3DAvailability{}, closed)
	if closed[0].HasReplay3D || !closed[0].HasReplay {
		t.Errorf("scène fermée : la 2D seule : %+v", closed[0])
	}
}

// L'en-tête de la page match porte has_replay_3d, qui pose le repère sur le bouton de rejeu.
func TestApplyMatchHeaderReplay3D(t *testing.T) {
	scene := sceneAvec(m3DEnregistre)
	h := domain.MatchViewHeader{ReplayAvailable: true}
	applyMatchHeaderReplay3D(&h, m3DEnregistre, scene)
	if !h.HasReplay3D {
		t.Error("rejeu 2D + carte reconnue : repère attendu")
	}
	h = domain.MatchViewHeader{ReplayAvailable: false}
	applyMatchHeaderReplay3D(&h, m3DEnregistre, scene)
	if h.HasReplay3D {
		t.Error("sans rejeu 2D : pas de repère")
	}
	h = domain.MatchViewHeader{ReplayAvailable: true}
	applyMatchHeaderReplay3D(&h, m3DEnregistre, nil)
	if h.HasReplay3D {
		t.Error("source non câblée (hébergé) : pas de repère")
	}
	applyMatchHeaderReplay3D(nil, m3DEnregistre, scene) // ne panique pas
}
