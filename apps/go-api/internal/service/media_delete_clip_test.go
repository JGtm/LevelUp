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
		VoterSlug: "jgtm", MatchID: target.ClipMatchID, MomentID: target.ClipMomentID, XUID: target.ClipXUID,
		Vote: domain.MomentVoteNul,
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

type fakeMomentWindows struct {
	start, end int64
	found      bool
	asked      []string
}

func (f *fakeMomentWindows) MomentWindow(_ context.Context, matchID, momentID string) (int64, int64, bool) {
	f.asked = append(f.asked, matchID+"/"+momentID)
	return f.start, f.end, f.found
}

// Le rejet est rangé avec la fenêtre du moment lue dans ses temps forts : c'est elle qui retrouve le moment si une révision
// du détecteur déplace son acte d'ancrage.
func TestRejectClipMoment_RangeLaFenetreDuMoment(t *testing.T) {
	rej := &recordingRejecter{}
	win := &fakeMomentWindows{start: 6_000, end: 8_000, found: true}
	s := &MediaService{momentWindows: win}
	target := domain.MediaDeletionTarget{OwnerSlug: "JGtm", ClipMomentID: "aa", ClipXUID: "1", ClipMatchID: "m"}
	s.rejectClipMoment(context.Background(), rej, target)
	if len(rej.votes) != 1 {
		t.Fatalf("votes = %v", rej.votes)
	}
	v := rej.votes[0]
	if !v.HasWindow || v.WindowStartMs != 6_000 || v.WindowEndMs != 8_000 {
		t.Errorf("fenêtre du vote = %+v", v)
	}
	if len(win.asked) != 1 || win.asked[0] != "m/aa" {
		t.Errorf("fenêtre demandée pour %v", win.asked)
	}
}

// Moment absent des temps forts (recalculé, rejeu régénéré) ou lecteur non branché : le rejet est rangé sans fenêtre.
func TestRejectClipMoment_SansFenetreQuandLeMomentEstIntrouvable(t *testing.T) {
	target := domain.MediaDeletionTarget{OwnerSlug: "JGtm", ClipMomentID: "aa", ClipXUID: "1", ClipMatchID: "m"}
	for name, s := range map[string]*MediaService{
		"moment introuvable": {momentWindows: &fakeMomentWindows{found: false}},
		"lecteur absent":     {},
	} {
		rej := &recordingRejecter{}
		s.rejectClipMoment(context.Background(), rej, target)
		if len(rej.votes) != 1 || rej.votes[0].HasWindow {
			t.Errorf("%s : votes = %+v, attendu un vote sans fenêtre", name, rej.votes)
		}
	}
}

// Une révision du détecteur a retiré l'identité du moment du fichier : le rejet reprend alors la fenêtre rangée avec le clip
// lui-même (posée au rendu), au lieu d'être rangé sans fenêtre. Sans lecteur de temps forts, de même.
func TestRejectClipMoment_FenetreRangeeAvecLeClipQuandLeMomentEstIntrouvable(t *testing.T) {
	start, end := int64(6_000), int64(8_000)
	target := domain.MediaDeletionTarget{OwnerSlug: "JGtm", ClipMomentID: "aa", ClipXUID: "1", ClipMatchID: "m",
		ClipWindowStartMs: &start, ClipWindowEndMs: &end}
	for name, s := range map[string]*MediaService{
		"moment retiré par une révision": {momentWindows: &fakeMomentWindows{found: false}},
		"lecteur absent":                 {},
	} {
		rej := &recordingRejecter{}
		s.rejectClipMoment(context.Background(), rej, target)
		if len(rej.votes) != 1 || !rej.votes[0].HasWindow || rej.votes[0].WindowStartMs != 6_000 || rej.votes[0].WindowEndMs != 8_000 {
			t.Errorf("%s : votes = %+v, attendu la fenêtre rangée avec le clip", name, rej.votes)
		}
	}
}

// Quand le fichier connaît le moment, sa fenêtre courante prime sur celle du clip.
func TestRejectClipMoment_FenetreDuFichierPrimeSurCelleDuClip(t *testing.T) {
	start, end := int64(1_000), int64(2_000)
	rej := &recordingRejecter{}
	s := &MediaService{momentWindows: &fakeMomentWindows{start: 6_000, end: 8_000, found: true}}
	s.rejectClipMoment(context.Background(), rej, domain.MediaDeletionTarget{OwnerSlug: "JGtm", ClipMomentID: "aa", ClipXUID: "1",
		ClipMatchID: "m", ClipWindowStartMs: &start, ClipWindowEndMs: &end})
	if v := rej.votes[0]; v.WindowStartMs != 6_000 || v.WindowEndMs != 8_000 {
		t.Errorf("fenêtre du vote = %+v, attendu celle du fichier", v)
	}
}
