package wire

import (
	"errors"
	"testing"

	"levelup/go-api/internal/domain"
)

func TestHabilleVraimentSuiviEtEscouade(t *testing.T) {
	suivis := map[string]bool{"1": true}
	groupes := []domain.Group{{Members: []domain.GroupMember{{XUID: "2"}, {XUID: "3"}}}}
	habille := habilleVraiment(
		func(xuid string) (bool, error) { return suivis[xuid], nil },
		func() ([]domain.Group, error) { return groupes, nil },
	)
	for xuid, want := range map[string]bool{"1": true, "2": true, "3": true, "4": false, "": false} {
		if got := habille(xuid); got != want {
			t.Errorf("xuid %q : %v, attendu %v", xuid, got, want)
		}
	}
}

func TestHabilleVraimentRelitACHaqueDemande(t *testing.T) {
	suivis := map[string]bool{}
	var groupes []domain.Group
	habille := habilleVraiment(
		func(xuid string) (bool, error) { return suivis[xuid], nil },
		func() ([]domain.Group, error) { return groupes, nil },
	)
	if habille("7") || habille("8") {
		t.Fatal("inconnus habillés")
	}
	suivis["7"] = true
	groupes = []domain.Group{{Members: []domain.GroupMember{{XUID: "8"}}}}
	if !habille("7") || !habille("8") {
		t.Fatal("un ami ajouté doit être habillé à la demande suivante, sans redémarrage")
	}
}

func TestHabilleVraimentUneLectureEnEchecDonneUneBasique(t *testing.T) {
	boom := errors.New("lecture")
	habille := habilleVraiment(
		func(string) (bool, error) { return false, boom },
		func() ([]domain.Group, error) { return nil, boom },
	)
	if habille("1") {
		t.Fatal("une lecture en échec ne doit habiller personne")
	}
	// Un groupe lisible suffit quand les profils ne le sont pas.
	habille = habilleVraiment(
		func(string) (bool, error) { return false, boom },
		func() ([]domain.Group, error) {
			return []domain.Group{{Members: []domain.GroupMember{{XUID: "1"}}}}, nil
		},
	)
	if !habille("1") {
		t.Fatal("un membre d'escouade lisible doit rester habillé")
	}
}

func TestHabilleVraimentSansEscouade(t *testing.T) {
	habille := habilleVraiment(func(xuid string) (bool, error) { return xuid == "1", nil }, nil)
	if !habille("1") || habille("2") {
		t.Fatal("sans magasin d'escouades, seuls les profils suivis sont habillés")
	}
}
