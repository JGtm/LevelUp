package clips

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/observability"
)

// Une file vide dit « rien à rendre » ; un clip en file est donné avec ses bornes, sa cadence et la qualité haute
// définition ; un second appel pendant le rendu dit « occupé ».
func TestNextTask_PriseEtOccupe(t *testing.T) {
	e := newEnv(t)
	if r := e.next(); r.Task != nil || r.Wait != waitIdle {
		t.Fatalf("file vide : %+v", r)
	}
	id := e.request(testMatch1, testMoment).Job.ID
	r := e.next()
	if r.Task == nil || r.Task.JobID != id || r.Task.Claim == "" {
		t.Fatalf("tâche = %+v", r)
	}
	tk := r.Task
	if tk.XUID != testXUID || tk.MatchID != testMatch1 || tk.PlayerSlug != testPlayer || tk.TitleSlug != testTitle {
		t.Errorf("identité de la tâche = %+v", tk)
	}
	if tk.StartReplayMs != 100_000 || tk.EndReplayMs != 112_000 || len(tk.ActsMs) != 2 || tk.ActsMs[0] != 103_000 || tk.ActsMs[1] != 109_500 {
		t.Errorf("le moment (bornes et actes) doit être servi tel quel : %+v", tk)
	}
	if tk.Kind != "clutch" {
		t.Errorf("la nature du moment doit être servie à la page de rendu (marge d avant) : %q", tk.Kind)
	}
	if tk.Rules != domain.ClipRulesMoment || tk.FPS != DefaultFPS || tk.Resolution != domain.ClipResolution || tk.Quality != domain.Replay3DQualityHigh {
		t.Errorf("règles et réglages du rendu = %+v", tk)
	}
	if again := e.next(); again.Task != nil || again.Wait != waitBusy {
		t.Errorf("pendant le rendu : %+v, attendu busy", again)
	}
	if st := e.state(); st.Jobs[0].State != domain.ClipStateRunning {
		t.Errorf("état = %s, attendu running", st.Jobs[0].State)
	}
}

// Un seul rendu à la fois, dans l'ordre de la file.
func TestNextTask_UnRenduALaFoisDansLOrdre(t *testing.T) {
	e := newEnv(t)
	a := e.request(testMatch1, "ee01").Job.ID
	b := e.request(testMatch1, "ee02").Job.ID
	first := e.next().Task
	if first == nil || first.JobID != a {
		t.Fatalf("premier = %+v", first)
	}
	if err := e.svc.Receive(context.Background(), a, first.Claim, strings.NewReader(string(mp4("a")))); err != nil {
		t.Fatal(err)
	}
	if second := e.next().Task; second == nil || second.JobID != b {
		t.Errorf("second = %+v, attendu %s", second, b)
	}
}

// La file attend : la partie en cours, les rejeux, la synchronisation, la préparation 3D, dans cet ordre de priorité ; le
// clip est alors « paused » avec la cause, et part dès que la cause tombe.
func TestNextTask_Attentes(t *testing.T) {
	cases := []struct {
		nom  string
		set  func(e *env, on bool)
		want string
	}{
		{"partie en cours", func(e *env, on bool) { e.game.Store(on) }, domain.ClipWaitGame},
		{"régénération des rejeux", func(e *env, on bool) { e.regen.Store(on) }, domain.ClipWaitReplayRegen},
		{"synchronisation", func(e *env, on bool) { e.syncing.Store(on) }, domain.ClipWaitSync},
		{"préparation 3D", func(e *env, on bool) { e.prep3d.Store(on) }, domain.ClipWaitPreparation3D},
		{"scène 3D qui démarre", func(e *env, on bool) { e.starting.Store(on) }, domain.ClipWaitScene3DStarting},
	}
	for _, c := range cases {
		t.Run(c.nom, func(t *testing.T) {
			e := newEnv(t)
			id := e.request(testMatch1, testMoment).Job.ID
			c.set(e, true)
			r := e.next()
			if r.Task != nil || r.Wait != c.want || r.Message == "" || r.RetryAfterS <= 0 {
				t.Fatalf("attente = %+v, attendu %s", r, c.want)
			}
			st := e.state()
			if st.Block.Reason != c.want || st.Block.Message == "" {
				t.Errorf("blocage = %+v", st.Block)
			}
			if j := st.Jobs[0]; j.State != domain.ClipStatePaused || j.Message != pausedBy(c.want) {
				t.Errorf("clip = %+v, attendu paused par %s", j, c.want)
			}
			c.set(e, false)
			if r := e.next(); r.Task == nil || r.Task.JobID != id {
				t.Errorf("après la cause : %+v, attendu la tâche %s", r, id)
			}
		})
	}
}

// La partie passe avant tout : avec une partie et une préparation 3D, la cause servie est la partie.
func TestNextTask_PriorityDesCauses(t *testing.T) {
	e := newEnv(t)
	e.request(testMatch1, testMoment)
	e.prep3d.Store(true)
	e.regen.Store(true)
	if r := e.next(); r.Wait != domain.ClipWaitReplayRegen {
		t.Errorf("rejeux avant préparation 3D : %+v", r)
	}
	e.game.Store(true)
	if r := e.next(); r.Wait != domain.ClipWaitGame {
		t.Errorf("la partie avant tout : %+v", r)
	}
}

// Aucun rendu ne démarre sous 2 Go libres, avec un message qui le dit ; la garde tombe quand la place revient.
func TestNextTask_GardeDesDeuxGoLibres(t *testing.T) {
	e := newEnv(t)
	e.request(testMatch1, testMoment)
	e.free.Store(domain.ClipMinFreeBytes - 1)
	r := e.next()
	if r.Task != nil || r.Wait != domain.ClipWaitLowDisk {
		t.Fatalf("sous 2 Go : %+v", r)
	}
	if !strings.Contains(r.Message, "2,0 Go") || !strings.Contains(r.Message, "Aucun clip") {
		t.Errorf("le message doit dire l'espace libre et le minimum : %q", r.Message)
	}
	st := e.state()
	if st.Block.Reason != domain.ClipWaitLowDisk || st.Jobs[0].State != domain.ClipStatePaused || st.FreeBytes != domain.ClipMinFreeBytes-1 {
		t.Errorf("état = %+v", st)
	}
	e.free.Store(domain.ClipMinFreeBytes) // exactement 2 Go : le rendu part
	if r := e.next(); r.Task == nil {
		t.Errorf("à 2 Go libres le rendu doit partir : %+v", r)
	}
}

// Un disque dont l'espace libre ne se lit pas ne bloque pas la file pour toujours.
func TestNextTask_EspaceLibreIllisible(t *testing.T) {
	e := newEnv(t)
	e.deps.FreeBytes = func() (int64, error) { return 0, context.DeadlineExceeded }
	e.svc.Bind(context.Background(), &e.wg, e.deps)
	e.request(testMatch1, testMoment)
	if r := e.next(); r.Task == nil {
		t.Errorf("la garde de place doit se lever quand le disque ne se lit pas : %+v", r)
	}
}

// Scène haute définition (D-11) : le clip attend tant qu'elle se prépare, part quand elle est prête, et échoue avec une
// raison quand elle ne se prépare pas, sans bloquer le clip suivant.
func TestNextTask_SceneHauteDefinition(t *testing.T) {
	e := newEnv(t)
	a := e.request(testMatch1, "ff01").Job.ID
	b := e.request(testMatch1, "ff02").Job.ID
	e.high.Store(int32(HighPending))
	if r := e.next(); r.Task != nil || r.Wait != domain.ClipWaitPreparation3D {
		t.Fatalf("scène en préparation : %+v", r)
	}
	e.high.Store(int32(HighReady))
	if r := e.next(); r.Task == nil || r.Task.JobID != a {
		t.Fatalf("scène prête : %+v", r)
	}
	if err := e.svc.Fail(context.Background(), a, e.claimOf(a), "render_failed", "x"); err != nil {
		t.Fatal(err)
	}
	e.high.Store(int32(HighFailed))
	r := e.next()
	if r.Task != nil {
		t.Fatalf("aucune tâche attendue quand la scène échoue : %+v", r)
	}
	var failed domain.ClipJobView
	for _, j := range e.state().Jobs {
		if j.ID == b {
			failed = j
		}
	}
	if failed.State != domain.ClipStateFailed || failed.Message != failedBy(domain.ClipReasonPreparation3DFailed) {
		t.Errorf("clip %s = %+v, attendu un échec de préparation 3D", b, failed)
	}
}

// Un moment disparu des temps forts au moment de la prise (recalcul, rejeu régénéré) clôt le clip en échec avec sa raison,
// sans bloquer le clip suivant ; une lecture des temps forts en panne laisse le clip attendre.
func TestNextTask_MomentDisparuDesTempsForts(t *testing.T) {
	e := newEnv(t)
	a := e.request(testMatch1, "ba01").Job.ID
	b := e.request(testMatch1, "ba02").Job.ID
	gone, broken := true, false
	e.deps.ResolveMoment = func(_ context.Context, _, _, _, momentID string) (Moment, error) {
		switch {
		case broken:
			return Moment{}, errors.New("temps forts illisibles")
		case gone && momentID == "ba01":
			return Moment{}, fmt.Errorf("moment %s : %w", momentID, domain.ErrClipMomentNotFound)
		}
		return e.moment, nil
	}
	e.svc.Bind(context.Background(), &e.wg, e.deps)

	broken = true
	if r := e.next(); r.Task != nil {
		t.Fatalf("temps forts illisibles : aucune tâche attendue, %+v", r)
	}
	for _, j := range e.state().Jobs {
		if j.State == domain.ClipStateFailed {
			t.Fatalf("une panne de lecture ne clôt aucun clip : %+v", j)
		}
	}
	broken = false
	r := e.next()
	if r.Task == nil || r.Task.JobID != b {
		t.Fatalf("le clip suivant doit être pris : %+v", r)
	}
	var failed domain.ClipJobView
	for _, j := range e.state().Jobs {
		if j.ID == a {
			failed = j
		}
	}
	if failed.State != domain.ClipStateFailed || failed.Message != failedBy(domain.ClipReasonMomentGone) {
		t.Errorf("clip %s = %+v, attendu un échec moment_gone avec son message", a, failed)
	}
	if again := e.request(testMatch1, "ba01"); again.Created {
		t.Errorf("le moment n'existe plus : la redemande doit être refusée, %+v", again)
	}
}

// Des bornes devenues invalides ou un joueur disparu valent un moment disparu.
func TestNextTask_MomentSansBornesNiJoueur(t *testing.T) {
	for nom, m := range map[string]Moment{
		"sans joueur":   {StartReplayMs: 1000, EndReplayMs: 5000},
		"bornes vides":  {XUID: testXUID, StartReplayMs: 5000, EndReplayMs: 5000},
		"début négatif": {XUID: testXUID, StartReplayMs: -1, EndReplayMs: 5000},
	} {
		t.Run(nom, func(t *testing.T) {
			e := newEnv(t)
			id := e.request(testMatch1, "bb01").Job.ID
			e.moment = m
			if r := e.next(); r.Task != nil {
				t.Fatalf("aucune tâche attendue : %+v", r)
			}
			if j := e.state().Jobs[0]; j.ID != id || j.State != domain.ClipStateFailed || j.Message != failedBy(domain.ClipReasonMomentGone) {
				t.Errorf("clip = %+v, attendu un échec moment_gone", j)
			}
		})
	}
}

// Une partie qui démarre PENDANT un rendu l'abandonne : la page reçoit `abort`, le clip repart en tête de file, devant
// les autres, sans compter comme une tentative ratée ; la partie finie, il est repris avec une prise neuve.
func TestProgress_PartieDemarreAbandonneEtRemetEnTete(t *testing.T) {
	e := newEnv(t)
	a := e.request(testMatch1, "aa11").Job.ID
	e.request(testMatch1, "aa12")
	task := e.next().Task
	if ack, err := e.svc.Progress(context.Background(), a, task.Claim, 0.3); err != nil || ack.Abort {
		t.Fatalf("progression normale = %+v, %v", ack, err)
	}
	e.game.Store(true)
	ack, err := e.svc.Progress(context.Background(), a, task.Claim, 0.4)
	if err != nil || !ack.Abort {
		t.Fatalf("partie lancée : %+v, %v ; attendu abort", ack, err)
	}
	st := e.state()
	if st.Jobs[0].ID != a || st.Jobs[0].State != domain.ClipStatePaused || st.Jobs[0].Message != pausedBy(domain.ClipWaitGame) {
		t.Fatalf("le clip abandonné doit être en tête, en pause pour la partie : %+v", st.Jobs)
	}
	if st.Jobs[0].Progress != 0 {
		t.Errorf("l'avancement doit retomber à zéro : %v", st.Jobs[0].Progress)
	}
	if old, err := e.svc.Progress(context.Background(), a, task.Claim, 0.5); err != nil || !old.Abort {
		t.Errorf("l'ancienne prise doit rester perdue : %+v, %v", old, err)
	}
	e.game.Store(false)
	again := e.next().Task
	if again == nil || again.JobID != a || again.Claim == task.Claim {
		t.Fatalf("reprise = %+v, attendu %s avec une prise neuve", again, a)
	}
	e.svc.mu.Lock()
	attempts := e.svc.jobs[0].Attempts
	e.svc.mu.Unlock()
	if attempts != 0 {
		t.Errorf("une partie ne compte pas comme une tentative ratée : %d", attempts)
	}
}

// La surveillance (tâche de fond) abandonne aussi le rendu quand la page est muette pendant que la partie démarre.
func TestSupervise_PartieAbandonneLeRendu(t *testing.T) {
	e := newEnv(t)
	a := e.request(testMatch1, "ab01").Job.ID
	task := e.next().Task
	e.game.Store(true)
	e.svc.Supervise(context.Background())
	if ack, _ := e.svc.Progress(context.Background(), a, task.Claim, 0.1); !ack.Abort {
		t.Errorf("la page doit apprendre l'abandon : %+v", ack)
	}
	if j := e.state().Jobs[0]; j.ID != a || j.State != domain.ClipStatePaused {
		t.Errorf("clip = %+v", j)
	}
}

// Une page de rendu muette trop longtemps est reprise ; après trois prises qui calent, le clip échoue.
func TestSupervise_PageMuette(t *testing.T) {
	e := newEnv(t)
	a := e.request(testMatch1, "ac01").Job.ID
	for i := 1; i <= DefaultMaxAttempts; i++ {
		task := e.next().Task
		if task == nil {
			t.Fatalf("prise %d : aucune tâche", i)
		}
		e.advance(DefaultStaleAfter / 2)
		e.svc.Supervise(context.Background())
		if j := e.state().Jobs[0]; j.State != domain.ClipStateRunning {
			t.Fatalf("le rendu récent ne doit pas être repris : %+v", j)
		}
		e.advance(DefaultStaleAfter)
		e.svc.Supervise(context.Background())
		if ack, _ := e.svc.Progress(context.Background(), a, task.Claim, 0.1); !ack.Abort {
			t.Fatalf("prise %d : l'ancienne prise doit être perdue", i)
		}
	}
	j := e.state().Jobs[0]
	if j.State != domain.ClipStateFailed || j.Message != failedBy(domain.ClipReasonRenderStalled) {
		t.Errorf("clip = %+v, attendu un échec render_stalled", j)
	}
}

// La page déclare l'échec : le clip passe en échec, le détail brut ne sort jamais dans la vue.
func TestFail(t *testing.T) {
	e := newEnv(t)
	a := e.request(testMatch1, "ad01").Job.ID
	task := e.next().Task
	if err := e.svc.Fail(context.Background(), a, "mauvaise-prise", "render_failed", "boom"); err == nil {
		t.Error("une prise étrangère ne doit pas pouvoir clore le clip")
	}
	if err := e.svc.Fail(context.Background(), a, task.Claim, "render_failed", "secret: C:\\Users\\x\\boom"); err != nil {
		t.Fatal(err)
	}
	j := e.state().Jobs[0]
	if j.State != domain.ClipStateFailed || j.Message != failedBy(domain.ClipReasonRenderFailed) || strings.Contains(j.Message, "boom") {
		t.Errorf("clip = %+v", j)
	}
	if again := e.request(testMatch1, "ad01"); !again.Created {
		t.Errorf("un clip en échec doit pouvoir se redemander : %+v", again)
	}
}

// claimOf rend le jeton de prise courant d'un clip en cours.
func (e *env) claimOf(id string) string {
	e.svc.mu.Lock()
	defer e.svc.mu.Unlock()
	j, _ := e.svc.findLocked(id)
	if j == nil {
		e.t.Fatalf("clip %s introuvable", id)
	}
	return j.claim
}

// Le temps passe : une page vivante qui progresse n'est jamais reprise.
func TestSupervise_PageVivanteNEstJamaisReprise(t *testing.T) {
	e := newEnv(t)
	a := e.request(testMatch1, "ae01").Job.ID
	task := e.next().Task
	for range 6 {
		e.advance(DefaultStaleAfter / 2)
		if ack, err := e.svc.Progress(context.Background(), a, task.Claim, 0.5); err != nil || ack.Abort {
			t.Fatalf("progression = %+v, %v", ack, err)
		}
		e.svc.Supervise(context.Background())
	}
	if j := e.state().Jobs[0]; j.State != domain.ClipStateRunning || j.Progress != 0.5 {
		t.Errorf("clip = %+v", j)
	}
}

// Une construction 3D qui démarre PENDANT un rendu l'abandonne, comme une partie : la page reçoit `abort`, le clip repart
// en tête de file, en pause pour la préparation 3D, sans compter comme un échec ni comme une tentative ratée. La
// construction finie, il est repris avec une prise neuve.
func TestProgress_ConstructionDemarreAbandonneEtRemetEnTete(t *testing.T) {
	e := newEnv(t)
	a := e.request(testMatch1, "ad01").Job.ID
	e.request(testMatch1, "ad02")
	task := e.next().Task
	if ack, err := e.svc.Progress(context.Background(), a, task.Claim, 0.3); err != nil || ack.Abort {
		t.Fatalf("progression normale = %+v, %v", ack, err)
	}
	failed, abandoned := observability.LoadCounter(MetricFailed), observability.LoadCounter(MetricAbandoned)
	e.prep3d.Store(true)
	ack, err := e.svc.Progress(context.Background(), a, task.Claim, 0.4)
	if err != nil || !ack.Abort {
		t.Fatalf("construction démarrée : %+v, %v ; attendu abort", ack, err)
	}
	st := e.state()
	if st.Jobs[0].ID != a || st.Jobs[0].State != domain.ClipStatePaused || st.Jobs[0].Message != pausedBy(domain.ClipWaitPreparation3D) {
		t.Fatalf("le clip abandonné doit être en tête, en pause pour la préparation 3D : %+v", st.Jobs)
	}
	if got := observability.LoadCounter(MetricFailed) - failed; got != 0 {
		t.Errorf("un abandon n'est pas un échec : %d échec(s) comptés", got)
	}
	if got := observability.LoadCounter(MetricAbandoned) - abandoned; got != 1 {
		t.Errorf("l'abandon se compte une fois : %d", got)
	}
	e.prep3d.Store(false)
	again := e.next().Task
	if again == nil || again.JobID != a || again.Claim == task.Claim {
		t.Fatalf("reprise = %+v, attendu %s avec une prise neuve", again, a)
	}
	e.svc.mu.Lock()
	attempts := e.svc.jobs[0].Attempts
	e.svc.mu.Unlock()
	if attempts != 0 {
		t.Errorf("une construction ne compte pas comme une tentative ratée : %d", attempts)
	}
}

// La surveillance (tâche de fond) abandonne aussi le rendu quand la construction démarre.
func TestSupervise_ConstructionAbandonneLeRendu(t *testing.T) {
	e := newEnv(t)
	a := e.request(testMatch1, "ae01").Job.ID
	task := e.next().Task
	e.prep3d.Store(true)
	e.svc.Supervise(context.Background())
	if ack, _ := e.svc.Progress(context.Background(), a, task.Claim, 0.1); !ack.Abort {
		t.Errorf("la page doit apprendre l'abandon : %+v", ack)
	}
	if j := e.state().Jobs[0]; j.ID != a || j.State != domain.ClipStatePaused || j.Message != pausedBy(domain.ClipWaitPreparation3D) {
		t.Errorf("clip = %+v", j)
	}
}
