package main

// cmd_backfill_squad_creators_test.go — idempotence du backfill : le créateur
// n'est réinséré QUE s'il manque du roster. squadHasMember porte cette décision
// (présent -> skip ; absent -> insert), donc une relance est sans effet de bord.

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"levelup/go-api/internal/prestige"
)

func TestSquadHasMember_IdempotencyGuard(t *testing.T) {
	roster := []prestige.SquadMember{
		{Xuid: "px", UserID: "jgtm"},
		{Xuid: "xa"},
	}
	if !squadHasMember(roster, "px") {
		t.Errorf("créateur déjà membre -> squadHasMember(px) doit être true (skip, pas de doublon)")
	}
	if squadHasMember(roster, "missing") {
		t.Errorf("créateur absent -> squadHasMember doit être false (réinsertion)")
	}
	if squadHasMember(nil, "px") {
		t.Errorf("roster vide -> false")
	}
}

// TestRunBackfillSquadCreators_SharedSocialAbsent : sans base shared_social pour le titre
// demandé, la commande refuse en nommant le chemin, sans rien créer.
func TestRunBackfillSquadCreators_SharedSocialAbsent(t *testing.T) {
	cfg, pr := racineBackfillTitre(t)
	err := runBackfillSquadCreators(cfg, []string{"--title", titreHalo5, "--dry-run"})
	if err == nil || !strings.Contains(err.Error(), "shared_social introuvable") ||
		!strings.Contains(err.Error(), pr.SharedSocialDBPath(titreHalo5)) {
		t.Fatalf("refus nommant le chemin attendu, got %v", err)
	}
	if _, statErr := os.Stat(pr.SharedSocialDBPath(titreHalo5)); !os.IsNotExist(statErr) {
		t.Errorf("la base ne devait pas être créée (stat: %v)", statErr)
	}
}

// squadStoreFactice : un dépôt d'escouades en mémoire qui note les ajouts.
type squadStoreFactice struct {
	roster map[string][]prestige.SquadMember
	ajouts []prestige.SquadMember
}

func (s *squadStoreFactice) ListMembers(_ context.Context, id string) ([]prestige.SquadMember, error) {
	return s.roster[id], nil
}

func (s *squadStoreFactice) AddMember(_ context.Context, m prestige.SquadMember) error {
	s.ajouts = append(s.ajouts, m)
	return nil
}

// TestBackfillSquadCreator : créateur inconnu -> non résolu ; déjà membre -> sauté ;
// absent -> inséré (dry-run : rien écrit) avec le gamertag et l'identifiant du compte.
func TestBackfillSquadCreator(t *testing.T) {
	maps := squadCreatorMaps{
		xuidBySlug: map[string]string{"jgtm": "1001"},
		slugByXUID: map[string]string{"1001": "jgtm"},
		gtByXUID:   map[string]string{"1001": "JGtm"},
	}
	store := &squadStoreFactice{roster: map[string][]prestige.SquadMember{"deja": {{Xuid: "1001"}}}}
	now := time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)
	cas := []struct {
		nom, squad, createur string
		dryRun               bool
		attendu              squadCreatorOutcome
		ajouts               int
	}{
		{"créateur sans xuid", "s1", "Inconnu", false, squadCreatorUnresolved, 0},
		{"deja membre", "deja", "JGtm", false, squadCreatorSkipped, 0},
		{"dry-run", "s2", "JGtm", true, squadCreatorInserted, 0},
		{"insertion", "s3", "JGtm", false, squadCreatorInserted, 1},
	}
	for _, c := range cas {
		got, err := backfillSquadCreator(context.Background(), store,
			squadCreatorRow{id: c.squad, createdBy: c.createur}, maps, now, c.dryRun)
		if err != nil || got != c.attendu {
			t.Errorf("%s : issue %v err %v, attendu %v", c.nom, got, err, c.attendu)
		}
		if len(store.ajouts) != c.ajouts {
			t.Errorf("%s : %d ajouts cumulés, attendu %d", c.nom, len(store.ajouts), c.ajouts)
		}
	}
	if m := store.ajouts[0]; m.SquadID != "s3" || m.Xuid != "1001" || m.UserID != "jgtm" || m.Gamertag != "JGtm" || !m.JoinedAt.Equal(now) {
		t.Errorf("membre ajouté inattendu : %+v", m)
	}
}
