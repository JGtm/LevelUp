package sync

import "context"

// recomputeAndWait lance le recalcul d'une exclusion et en attend la fin : son erreur est celle du recalcul.
func recomputeAndWait(ctx context.Context, r *MatchRecomputer, matchID string) error {
	wait, err := r.startAfterExclusion(ctx, matchID)
	if err != nil {
		return err
	}
	return wait(ctx)
}
