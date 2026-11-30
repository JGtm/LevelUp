package teammates

import (
	"testing"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/port"
)

// Les lignes du tableau de l'escouade portent has_replay_3d : rejeu 2D (HasReplay déjà posé) ET carte reconnue.
func TestAttachSquadReplay3D(t *testing.T) {
	const enregistre = "aaaa1111-0000-4000-8000-000000000001"
	const autre = "bbbb2222-0000-4000-8000-000000000002"
	scene := port.NewReplay3DAvailability(map[string]port.Replay3DMatch{enregistre: {}, autre: {}})
	rows := []domain.SquadMatchHistoryRow{
		{MatchID: enregistre, HasReplay: true},
		{MatchID: autre, HasReplay: false},
	}
	attachSquadReplay3D(rows, scene)
	if !rows[0].HasReplay3D {
		t.Error("rejeu 2D + carte reconnue : repère attendu")
	}
	if rows[1].HasReplay3D {
		t.Error("sans rejeu 2D : pas de repère")
	}
	attachSquadReplay3D(rows, port.Replay3DAvailability{})
	if rows[0].HasReplay3D {
		t.Error("scène fermée : le repère disparaît")
	}
}
