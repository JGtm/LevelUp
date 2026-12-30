package prestige

import (
	"context"
	"fmt"
	"time"

	"levelup/go-api/internal/platform/duckdb"
)

// OwnerRepair rend au joueur les objectifs et les arcs rangés sous son xuid.
//
// Les pages Prestige rangent et lisent par slug de joueur. Les suggestions du coach acceptées avant la 8.3.6
// créaient leurs objectifs sous le xuid : ni affichés ni évalués. La base est celle d'un seul joueur, la
// reprise ne peut donc pas prendre l'objectif d'un autre.
//
// À retirer quand le journal de production ne montre plus aucun `prestige_owner_repaired` pendant deux versions
// (posé le 2026-12-30, cible 2027-03-31).
type OwnerRepair struct{ db duckdb.PlayerReadHandle }

// NewOwnerRepair construit la reprise pour la base d'un joueur.
func NewOwnerRepair(db *duckdb.DB) *OwnerRepair {
	return &OwnerRepair{db: duckdb.NewPlayerReadHandle(db)}
}

// Adopt range sous playerSlug ce qui est encore sous xuid et rend le nombre de lignes reprises. Idempotent ;
// sans effet si l'un des identifiants manque ou s'ils sont égaux. L'appelant tient l'écriture de la base joueur.
func (r *OwnerRepair) Adopt(ctx context.Context, xuid, playerSlug string) (int64, error) {
	if xuid == "" || playerSlug == "" || xuid == playerSlug {
		return 0, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	var total int64
	for _, q := range []string{
		`UPDATE arc SET user_id = ? WHERE user_id = ?`,
		`UPDATE challenge SET user_id = ? WHERE user_id = ?`,
	} {
		res, err := r.db.ExecRecovered(ctx, q, playerSlug, xuid)
		if err != nil {
			return total, fmt.Errorf("OwnerRepair.Adopt: %w", err)
		}
		n, err := res.RowsAffected()
		if err != nil {
			return total, fmt.Errorf("OwnerRepair.Adopt: %w", err)
		}
		total += n
	}
	return total, nil
}
