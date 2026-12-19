package wire

import (
	"slices"
	"testing"

	"levelup/go-api/internal/domain"
)

// Les joueurs de la préparation de fond sont les joueurs suivis dont le sync est actif : ni un profil réservé aux
// jetons, ni un sync en pause, ni un xuid vide ou répété.
func TestFollowedXUIDs(t *testing.T) {
	got := followedXUIDs([]domain.PlayerSummary{
		{Gamertag: "a", XUID: "1", SyncEnabled: true},
		{Gamertag: "jetons", XUID: "2", SyncEnabled: true, AuthOnly: true},
		{Gamertag: "pause", XUID: "3", SyncEnabled: false},
		{Gamertag: "sans-xuid", SyncEnabled: true},
		{Gamertag: "doublon", XUID: "1", SyncEnabled: true},
		{Gamertag: "b", XUID: "4", SyncEnabled: true},
	})
	if want := []string{"1", "4"}; !slices.Equal(got, want) {
		t.Fatalf("xuids = %v, attendu %v", got, want)
	}
}
