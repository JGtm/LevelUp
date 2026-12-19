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
	// RejectedMoments rend les moments écartés par `voterSlug` : leurs identités (clé de [domain.MomentVoteKey]) et les fenêtres
	// rangées avec les rejets qui en portent une. Aucun : ensemble vide.
	RejectedMoments(ctx context.Context, voterSlug string) (domain.RejectedMoments, error)
}

// ClipMomentWindows donne la fenêtre d'un moment dans les temps forts de son match : ce que le rejet range avec son vote.
type ClipMomentWindows interface {
	// MomentWindow rend les bornes du moment sur l'axe du rejeu, en millisecondes. Faux : le moment n'est pas (ou plus) dans
	// le fichier, ou le titre ne produit pas de temps forts ; le rejet est alors rangé sans fenêtre.
	MomentWindow(ctx context.Context, matchID, momentID string) (startMs, endMs int64, ok bool)
}
