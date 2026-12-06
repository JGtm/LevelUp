package service

import (
	"context"
	"errors"
	"testing"

	"levelup/go-api/internal/domain"
)

type recordingRejecter struct {
	votes []domain.MomentVote
	err   error
}

func (r *recordingRejecter) RejectClipMoment(_ context.Context, v domain.MomentVote) error {
	r.votes = append(r.votes, v)
	return r.err
}

// Supprimer le clip d'un moment l'écarte : un vote « nul » du propriétaire, sur le moment et le joueur du clip.
func TestRejectClipMoment_UnClipSupprimeEcarteSonMoment(t *testing.T) {
	rej := &recordingRejecter{}
	target := domain.MediaDeletionTarget{
		OwnerSlug: "JGtm", ClipMomentID: "aabbccdd00112233", ClipXUID: "2533274800000001", ClipMatchID: "0edb8512-1111-4222-8333-444455556666",
	}
	(&MediaService{}).rejectClipMoment(context.Background(), rej, target)
	if len(rej.votes) != 1 {
		t.Fatalf("votes = %v, attendu un", rej.votes)
	}
	want := domain.MomentVote{
		VoterSlug: "JGtm", MatchID: target.ClipMatchID, MomentID: target.ClipMomentID, XUID: target.ClipXUID,
		Vote: domain.MomentVoteNul, Source: domain.MomentVoteSourceClipDeleted,
	}
	if rej.votes[0] != want {
		t.Errorf("vote = %+v, attendu %+v", rej.votes[0], want)
	}
}

// Un média qui n'est pas un clip (ou dont le match n'est pas connu), et un dépôt qui ne range pas de rejet, n'écartent rien.
func TestRejectClipMoment_SansEffetHorsClip(t *testing.T) {
	rej := &recordingRejecter{}
	s := &MediaService{}
	s.rejectClipMoment(context.Background(), rej, domain.MediaDeletionTarget{OwnerSlug: "JGtm"})
	s.rejectClipMoment(context.Background(), rej, domain.MediaDeletionTarget{OwnerSlug: "JGtm", ClipMomentID: "aa", ClipXUID: "1"})
	if len(rej.votes) != 0 {
		t.Errorf("aucun vote attendu : %v", rej.votes)
	}
	s.rejectClipMoment(context.Background(), struct{}{}, domain.MediaDeletionTarget{ClipMomentID: "aa", ClipXUID: "1", ClipMatchID: "m"})
}

// Un rejet qui échoue est tracé et ne fait pas échouer la suppression (aucune panique, aucune erreur rendue).
func TestRejectClipMoment_EchecNonFatal(t *testing.T) {
	rej := &recordingRejecter{err: errors.New("base occupée")}
	(&MediaService{}).rejectClipMoment(context.Background(), rej,
		domain.MediaDeletionTarget{ClipMomentID: "aa", ClipXUID: "1", ClipMatchID: "m"})
	if len(rej.votes) != 1 {
		t.Errorf("le rejet doit être tenté : %v", rej.votes)
	}
}
