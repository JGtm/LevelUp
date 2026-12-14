package ops

// seed_demo_prestige_friends.go : les amis du joueur démo. Le parcours classe le joueur parmi ses amis suivis
// par leurs points de progression : la démo déclare les deux coéquipiers comme amis et leur donne un total de
// points. Les valeurs sont déterministes (aucune horloge) comme le reste du jeu de démonstration.

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	titlePkg "levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/prestige"
)

// demoFriendShares : part des points du joueur démo détenue par chacun de ses deux amis (coéquipiers 2 et 3).
var demoFriendShares = []float64{0.6, 0.35}

// insertDemoFriendTotals écrit le total de points de chaque ami, une ligne append-only par ami.
func insertDemoFriendTotals(ctx context.Context, db *sql.DB, plan demoPrestigePlan) (int, error) {
	n := 0
	for i, share := range demoFriendShares {
		pp := int(float64(plan.TotalPP) * share)
		if _, err := db.ExecContext(ctx, `
			INSERT INTO user_prestige_history (user_id, title_slug, total_pp, current_level, updated_at, written_at)
			VALUES (?,?,?,?,?,?)`,
			demoSquadSlug(i+1), plan.TitleSlug, pp, prestige.LevelFromPP(prestige.DefaultTuning(), pp, i18n.Default).Index, plan.Anchor, plan.Anchor,
		); err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}

// writeDemoFriends déclare les coéquipiers démo comme amis du joueur démo (fichier des amis par joueur de la
// disposition démo).
func writeDemoFriends(layout titlePkg.DemoLayout) error {
	type entry struct {
		Gamertags []string `json:"gamertags"`
		UpdatedAt string   `json:"updated_at"`
	}
	doc := struct {
		Version string           `json:"version"`
		Friends map[string]entry `json:"friends"`
	}{
		Version: "1.0",
		Friends: map[string]entry{demoXUIDForIndex(0): {
			Gamertags: []string{demoSquadGamertag(1), demoSquadGamertag(2)},
			UpdatedAt: synthAnchor.Format("2006-01-02T15:04:05Z"),
		}},
	}
	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	path := layout.RuntimePaths().PlayerFriendsPath()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("amis démo: mkdir: %w", err)
	}
	return os.WriteFile(path, data, 0o644)
}
