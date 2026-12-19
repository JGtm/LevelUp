package replay3d_test

import (
	"context"
	"testing"
	"time"

	"levelup/go-api/internal/domain"
)

// Enabled se décide sur la configuration seule : le réglage actif avec un jeu désigné, sur un profil qui offre le jeu.
// La scène n'a pas besoin d'être ouverte, ni même démarrée : c'est ce que lit l'offre des clips au bootstrap, que
// l'application lit dès son lancement, des secondes avant l'ouverture de la scène.
func TestEnabled_SuitLeReglageSansScene(t *testing.T) {
	b := newBench()
	b.settings = actif("/jeu")
	svc := b.service(true)
	if !svc.Enabled() {
		t.Fatal("réglage actif, profil bureau : Enabled doit être vrai avant l'ouverture de la scène")
	}
	if svc.Opened() {
		t.Fatal("la scène n'est pas ouverte avant Start")
	}

	b.settings = domain.Replay3DSettings{State: domain.Replay3DStateRefused}
	if svc.Enabled() {
		t.Error("réglage refusé : Enabled doit suivre le réglage à chaud")
	}
	b.settings = domain.Replay3DSettings{State: domain.Replay3DStateActive} // aucun jeu désigné
	if svc.Enabled() {
		t.Error("sans installation du jeu désignée, le rejeu 3D n'est pas utilisable")
	}
	b.settings = actif("/jeu")
	if b.service(false).Enabled() {
		t.Error("un profil qui n'offre pas le jeu n'active jamais le rejeu 3D")
	}
}

// Starting : vrai du démarrage du serveur à la fin de l'ouverture de la scène, qu'elle ait réussi ou non ; faux quand
// le réglage n'est pas actif ou que le profil n'ouvre rien. Une scène qui n'a pas pu s'ouvrir ne « démarre » pas : le
// clip doit alors échouer, pas attendre pour toujours.
func TestStarting_JusquALaFinDeLOuverture(t *testing.T) {
	b := newBench()
	b.settings = actif("/jeu")
	svc := b.service(true)
	if !svc.Starting() {
		t.Fatal("avant Start, réglage actif : la scène démarre")
	}
	svc.Start(context.Background())
	t.Cleanup(func() { svc.Close(context.Background()) })
	if svc.Starting() || !svc.Opened() {
		t.Errorf("après Start : starting=%v opened=%v", svc.Starting(), svc.Opened())
	}

	echec := newBench()
	echec.settings = actif("/jeu")
	echec.openErr = context.DeadlineExceeded
	sv := echec.service(true)
	sv.Start(context.Background())
	if sv.Starting() || sv.Opened() {
		t.Errorf("ouverture en échec : starting=%v opened=%v, attendu ni l'un ni l'autre", sv.Starting(), sv.Opened())
	}

	inactif := newBench()
	if inactif.service(true).Starting() {
		t.Error("réglage non actif : rien ne démarre")
	}
	b.settings = actif("/jeu")
	if b.service(false).Starting() {
		t.Error("profil sans le jeu : rien ne démarre")
	}
}

// Le démarrage du serveur n'a pas encore ouvert la scène : l'état d'un match est « starting » (attente nommée, relue par la
// page), pas « unavailable » (définitif). Quand le réglage est coupé, il n'y a pas d'attente : « unavailable »
// pour une scène fermée.
func TestMatchState_SceneQuiDemarre(t *testing.T) {
	h := newHarness(t)
	h.match("m00", time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC))
	ctx := context.Background()
	st, err := h.s.MatchState(ctx, h.ref("m00"))
	if err != nil || st.Standard.State != domain.Replay3DBuildStarting || st.High.State != domain.Replay3DBuildStarting || st.Standard.Message == "" {
		t.Fatalf("avant Start : %+v (%v), attendu starting avec un texte", st, err)
	}
	h.start()
	st, err = h.s.MatchState(ctx, h.ref("m00"))
	if err != nil || st.Standard.State == domain.Replay3DBuildStarting || st.Standard.State == domain.Replay3DBuildUnavailable {
		t.Fatalf("après Start, scène ouverte : %+v (%v)", st, err)
	}

	closed := newHarness(t)
	closed.match("m00", time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC))
	closed.b.settings = domain.Replay3DSettings{State: domain.Replay3DStateRefused}
	closed.start()
	st, err = closed.s.MatchState(ctx, closed.ref("m00"))
	if err != nil || st.Standard.State != domain.Replay3DBuildUnavailable {
		t.Fatalf("réglage coupé : %+v (%v), attendu unavailable", st, err)
	}
}
