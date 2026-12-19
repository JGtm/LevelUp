package clips

import (
	"context"
	"strings"
	"testing"

	"levelup/go-api/internal/ctxkeys"
	"levelup/go-api/internal/domain"
)

// Le total occupé par les clips est exposé ; au-delà du seuil (10 Go par défaut) un avertissement est servi, et rien
// n'est supprimé.
func TestState_TotalEtAvertissement(t *testing.T) {
	e := newEnv(t)
	e.media.usage.Count, e.media.usage.Bytes = 12, 9<<30
	st := e.state()
	if st.ClipCount != 12 || st.UsedBytes != 9<<30 || st.WarnBytes != domain.ClipDefaultWarnBytes || st.OverWarn || st.WarnMessage != "" {
		t.Fatalf("sous le seuil : %+v", st)
	}
	e.media.usage.Bytes = 10<<30 + 1
	st = e.state()
	if !st.OverWarn || !strings.Contains(st.WarnMessage, "Rien n'est supprimé") {
		t.Errorf("au-delà du seuil : %+v", st)
	}
	// Le seuil est réglable.
	st, err := e.svc.SetWarnBytes(context.Background(), 20<<30)
	if err != nil || st.OverWarn || st.WarnBytes != 20<<30 {
		t.Errorf("seuil relevé : %+v, %v", st, err)
	}
}

// Les textes suivent la langue de la requête.
func TestState_Langue(t *testing.T) {
	e := newEnv(t)
	e.request(testMatch1, testMoment)
	e.game.Store(true)
	fr, _ := e.svc.State(context.Background())
	en, _ := e.svc.State(ctxkeys.WithLocale(context.Background(), "en"))
	if fr.Block.Message == "" || en.Block.Message == "" || fr.Block.Message == en.Block.Message {
		t.Errorf("fr = %q, en = %q", fr.Block.Message, en.Block.Message)
	}
	if !strings.Contains(en.Block.Message, "game") {
		t.Errorf("message anglais = %q", en.Block.Message)
	}
}

// La route d'état est en lecture seule : la lire ne prend aucune tâche et ne change rien.
func TestState_LectureSeule(t *testing.T) {
	e := newEnv(t)
	e.request(testMatch1, testMoment)
	for range 3 {
		if st := e.state(); st.Jobs[0].State != domain.ClipStateQueued {
			t.Fatalf("la lecture a changé l'état : %+v", st.Jobs[0])
		}
	}
	if e.highAsks.Load() != 0 {
		t.Errorf("la lecture ne doit pas demander la scène 3D : %d appels", e.highAsks.Load())
	}
}

// Ordre servi : le clip en cours, puis ceux qui attendent avec leur rang, puis les terminés.
func TestState_OrdreEtRang(t *testing.T) {
	e := newEnv(t)
	a := e.request(testMatch1, "cd01").Job.ID
	b := e.request(testMatch1, "cd02").Job.ID
	c := e.request(testMatch1, "cd03").Job.ID
	e.next()
	if _, err := e.svc.Cancel(context.Background(), c); err != nil {
		t.Fatal(err)
	}
	st := e.state()
	want := []struct {
		id    string
		state string
		pos   int
	}{{a, domain.ClipStateRunning, 0}, {b, domain.ClipStateQueued, 1}, {c, domain.ClipStateCancelled, 0}}
	for i, w := range want {
		if st.Jobs[i].ID != w.id || st.Jobs[i].State != w.state || st.Jobs[i].Position != w.pos {
			t.Errorf("ligne %d = %+v, attendu %s %s rang %d", i, st.Jobs[i], w.id, w.state, w.pos)
		}
	}
}

// L'activité de la page (état publié à la coquille de bureau) : vraie seulement pendant un rendu pris, avec son
// avancement ; un clip qui attend ne compte pas, un clip reçu non plus.
func TestRendering_SeulementPendantUnRenduPris(t *testing.T) {
	e := newEnv(t)
	if on, _ := e.svc.Rendering(); on {
		t.Fatal("file vide : aucun rendu")
	}
	a := e.request(testMatch1, "ac01").Job.ID
	if on, _ := e.svc.Rendering(); on {
		t.Fatal("un clip qui attend n'est pas un rendu")
	}
	task := e.next().Task
	if on, p := e.svc.Rendering(); !on || p != 0 {
		t.Fatalf("rendu pris : %v %v", on, p)
	}
	if _, err := e.svc.Progress(context.Background(), a, task.Claim, 0.3); err != nil {
		t.Fatal(err)
	}
	if on, p := e.svc.Rendering(); !on || p != 0.3 {
		t.Fatalf("avancement : %v %v, attendu vrai 0.3", on, p)
	}
	if err := e.svc.Receive(context.Background(), a, task.Claim, strings.NewReader(string(mp4("a")))); err != nil {
		t.Fatal(err)
	}
	if on, _ := e.svc.Rendering(); on {
		t.Fatal("clip reçu : plus de rendu")
	}
}

// Un service non relié (hors bureau) n'a aucun rendu.
func TestRendering_NonRelie(t *testing.T) {
	if on, p := New().Rendering(); on || p != 0 {
		t.Fatalf("non relié : %v %v", on, p)
	}
}
