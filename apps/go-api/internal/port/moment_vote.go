package port

import (
	"context"

	"levelup/go-api/internal/domain"
)

// ClipMomentRejecter range le rejet d'un moment dont le clip vient d'être supprimé (D-12). Interface SÉPARÉE de
// MediaRepository, détectée par type-assertion comme [MediaDeleter] : élargir MediaRepository casserait les mocks.
//
// Implémentée par platform/duckdb.MediaRepo (media_repo_moment_vote.go), qui écrit par le SocialPersister.
type ClipMomentRejecter interface {
	// RejectClipMoment range un vote « nul » sur le moment. Idempotent pour la lecture : un second vote identique ne change
	// pas l'état courant (vue `_latest`).
	RejectClipMoment(ctx context.Context, vote domain.MomentVote) error
}

// MomentRejections lit les moments qu'un joueur a écartés : un vote « nul » courant que ne contredit aucun clip vivant du
// même moment (un clip refait rend le moment à la liste).
//
// Implémentée par platform/duckdb.MomentVoteRepo.
type MomentRejections interface {
	// RejectedMoments rend les moments écartés par `voterSlug`, sous la clé de [domain.MomentVoteKey]. Aucun : ensemble vide.
	RejectedMoments(ctx context.Context, voterSlug string) (map[string]struct{}, error)
}
