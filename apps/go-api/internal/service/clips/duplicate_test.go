package clips

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"testing"

	"levelup/go-api/internal/domain"
)

// render demande un moment, le fait rendre et recevoir : le clip est prêt et son média est dans la bibliothèque. Rend
// l'identifiant du clip.
func (e *env) render(matchID, momentID string) string {
	e.t.Helper()
	id := e.request(matchID, momentID).Job.ID
	task := e.next().Task
	if task == nil || task.JobID != id {
		e.t.Fatalf("tâche = %+v, attendu le clip %s", task, id)
	}
	if err := e.svc.Receive(context.Background(), id, task.Claim, bytes.NewReader(mp4("clip "+momentID))); err != nil {
		e.t.Fatalf("Receive: %v", err)
	}
	return id
}

// Les clips prêts ne sortent jamais de la file : l'interface lit leur état « prêt », et un clip présent dans la Galerie
// ne doit pas redevenir « sans clip ». 250 clips prêts gardent tous leur état, et la redemande du premier reste un doublon
// décidé par la bibliothèque.
func TestRequest_ClipsPretsJamaisElagues(t *testing.T) {
	e := newEnv(t)
	const total = 250
	firstID := e.render(testMatch1, fmt.Sprintf("%016x", 1))
	for i := 2; i <= total; i++ {
		e.render(testMatch1, fmt.Sprintf("%016x", i))
	}
	firstPath := e.mediaPathOf(firstID)
	ready := 0
	var firstSeen bool
	for _, j := range e.state().Jobs {
		if j.State == domain.ClipStateReady {
			ready++
		}
		if e.mediaPathOf(j.ID) == firstPath {
			firstSeen = true
		}
	}
	if ready != total || !firstSeen {
		t.Fatalf("%d clips prêts dans la file (le premier y est : %v), attendu %d", ready, firstSeen, total)
	}
	again := e.request(testMatch1, fmt.Sprintf("%016x", 1))
	if again.Created || again.Job == nil || again.Job.State != domain.ClipStateReady || e.mediaPathOf(again.Job.ID) != firstPath {
		t.Fatalf("redemande = %+v, attendu un doublon prêt sur %s", again, firstPath)
	}
	if e.media.ingested != total {
		t.Errorf("%d médias créés, attendu %d", e.media.ingested, total)
	}
}

// Seuls les échecs et les annulations anciens sortent de la file, au-delà de la borne ; les clips prêts restent, quel que
// soit leur âge.
func TestFinish_SeulsLesEchecsEtAnnulationsAnciensSortent(t *testing.T) {
	e := newEnv(t)
	readyID := e.request(testMatch1, fmt.Sprintf("%016x", 1)).Job.ID
	task := e.next().Task
	if err := e.svc.Receive(context.Background(), readyID, task.Claim, bytes.NewReader(mp4("prêt"))); err != nil {
		t.Fatal(err)
	}
	var oldestCancelled, newestCancelled string
	for i := 2; i <= maxDone+31; i++ {
		id := e.request(testMatch1, fmt.Sprintf("%016x", i)).Job.ID
		if _, err := e.svc.Cancel(context.Background(), id); err != nil {
			t.Fatal(err)
		}
		if oldestCancelled == "" {
			oldestCancelled = id
		}
		newestCancelled = id
	}
	got := map[string]string{}
	for _, j := range e.state().Jobs {
		got[j.ID] = j.State
	}
	if got[readyID] != domain.ClipStateReady {
		t.Errorf("le clip prêt le plus ancien doit rester : %q", got[readyID])
	}
	if _, kept := got[oldestCancelled]; kept {
		t.Errorf("l'annulation la plus ancienne devait sortir de la file")
	}
	if got[newestCancelled] != domain.ClipStateCancelled {
		t.Errorf("l'annulation la plus récente doit rester : %q", got[newestCancelled])
	}
	cancelled := 0
	for _, st := range got {
		if st == domain.ClipStateCancelled {
			cancelled++
		}
	}
	if cancelled != maxDone {
		t.Errorf("%d annulations gardées, plafond %d", cancelled, maxDone)
	}
}

// Un média déplacé ou renommé (la réconciliation change son chemin) reste le média du moment : pas de second rendu, et
// le clip prêt porte le chemin courant.
func TestRequest_MediaDeplaceResteUnDoublon(t *testing.T) {
	e := newEnv(t)
	e.render(testMatch1, testMoment)
	e.media.moveClips(testPlayer + "/Autre dossier")
	again := e.request(testMatch1, testMoment)
	if again.Created || again.Job == nil || again.Job.State != domain.ClipStateReady {
		t.Fatalf("redemande = %+v, attendu un doublon prêt", again)
	}
	if want := testPlayer + "/Autre dossier/LevelUp-clip-" + testMoment + ".mp4"; e.mediaPathOf(again.Job.ID) != want {
		t.Errorf("chemin = %q, attendu le chemin courant %q", e.mediaPathOf(again.Job.ID), want)
	}
	if n := len(e.state().Jobs); n != 1 {
		t.Errorf("la file compte %d clips, attendu 1", n)
	}
}

// Un média supprimé autorise la redemande ; un clip prêt dont le média est dans la bibliothèque n'en autorise aucune.
func TestRequest_MediaSupprimeAutoriseLaRedemande(t *testing.T) {
	e := newEnv(t)
	e.render(testMatch1, testMoment)
	if dup := e.request(testMatch1, testMoment); dup.Created {
		t.Fatalf("média présent : doublon attendu, %+v", dup)
	}
	e.media.removeClips()
	again := e.request(testMatch1, testMoment)
	if !again.Created || again.Job == nil || again.Job.State == domain.ClipStateReady {
		t.Errorf("média supprimé : le clip doit se redemander, %+v", again)
	}
}

// Une demande pour un moment dont le média existe est sans effet même quand la file n'a aucune trace du clip (fichier
// de la file perdu, clip sorti des terminés) : la file ne rend rien.
func TestRequest_MediaExistantSansTraceDansLaFile(t *testing.T) {
	e := newEnv(t)
	e.media.addClip(testMatch1, testMoment, testXUID, testPlayer+"/LevelUp clips/ancien.mp4")
	res := e.request(testMatch1, testMoment)
	if res.Created || res.Job == nil || res.Job.State != domain.ClipStateReady || e.mediaPathOf(res.Job.ID) != testPlayer+"/LevelUp clips/ancien.mp4" {
		t.Fatalf("demande = %+v, attendu un clip prêt sur le média existant", res)
	}
	if got := e.next(); got.Task != nil {
		t.Errorf("rien ne doit être rendu : %+v", got)
	}
	if n := len(e.state().Jobs); n != 1 || e.state().Jobs[0].State != domain.ClipStateReady {
		t.Errorf("état = %+v, attendu un seul clip prêt", e.state().Jobs)
	}
	// Un autre moment du même match n'est pas couvert par ce média.
	if other := e.request(testMatch1, "aabbccdd00112234"); !other.Created {
		t.Errorf("un autre moment doit entrer en file : %+v", other)
	}
}

// Une bibliothèque illisible ne fait jamais rendre un second clip : le moment est refusé comme indisponible.
func TestRequest_BibliothequeIllisible(t *testing.T) {
	e := newEnv(t)
	e.media.findErr = errors.New("shared_social verrouillée")
	res := e.request(testMatch1, testMoment)
	if res.Created || res.Job != nil || res.Error != domain.ClipErrorUnavailable {
		t.Fatalf("demande = %+v, attendu unavailable sans clip", res)
	}
	if n := len(e.state().Jobs); n != 0 {
		t.Errorf("la file compte %d clips, attendu 0", n)
	}
}
