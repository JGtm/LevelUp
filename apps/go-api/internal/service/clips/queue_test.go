package clips

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/games"
	"levelup/go-api/internal/port"
)

// Un clip demandé entre dans la file avec les bornes du moment, la cadence servie et la vue du joueur du moment.
func TestRequest_MetEnFile(t *testing.T) {
	e := newEnv(t)
	res := e.request(testMatch1, testMoment)
	if !res.Created || res.Error != "" || res.Job == nil {
		t.Fatalf("résultat = %+v, attendu un clip créé", res)
	}
	j := res.Job
	if j.State != domain.ClipStateQueued || j.Position != 1 || j.XUID != testXUID || j.PlayerSlug != testPlayer {
		t.Errorf("clip = %+v", j)
	}
	if j.StartReplayMs != 100_000 || j.EndReplayMs != 112_000 || j.FPS != DefaultFPS {
		t.Errorf("bornes/cadence = %d..%d à %d i/s", j.StartReplayMs, j.EndReplayMs, j.FPS)
	}
}

// Une même demande, même avec la forme courte de l'identifiant du match, est un doublon : rien n'entre, la file ne
// compte qu'un clip.
func TestRequest_DoublonSansEffet(t *testing.T) {
	e := newEnv(t)
	first := e.request(testMatch1, testMoment)
	second := e.request(testMatch1, testMoment)
	if second.Created || second.Job == nil || second.Job.ID != first.Job.ID {
		t.Fatalf("second = %+v, attendu le même clip sans création", second)
	}
	if n := len(e.state().Jobs); n != 1 {
		t.Errorf("la file compte %d clips, attendu 1", n)
	}
	// Un doublon pendant le rendu ne le perturbe pas.
	e.next()
	third := e.request(testMatch1, testMoment)
	if third.Created || third.Job.State != domain.ClipStateRunning {
		t.Errorf("doublon pendant le rendu = %+v", third)
	}
}

// Aucun plafond du nombre de clips par match : trois moments d'un même match entrent tous.
func TestRequest_AucunPlafondParMatch(t *testing.T) {
	e := newEnv(t)
	for _, m := range []string{"aa01", "aa02", "aa03", "aa04"} {
		if res := e.request(testMatch1, m); !res.Created {
			t.Fatalf("moment %s refusé : %+v", m, res)
		}
	}
	if n := len(e.state().Jobs); n != 4 {
		t.Errorf("la file compte %d clips, attendu 4", n)
	}
}

func TestRequest_Refus(t *testing.T) {
	e := newEnv(t)
	cases := []struct {
		nom, match, moment, want string
		setup                    func()
	}{
		{"match mal formé", "pas un match !", testMoment, domain.ClipErrorInvalid, nil},
		{"moment mal formé", testMatch1, "../x", domain.ClipErrorInvalid, nil},
		{"joueur absent du match", testMatch2, testMoment, domain.ClipErrorNotParticipant, nil},
		{"moment introuvable", testMatch1, "bb01", domain.ClipErrorMomentNotFound, func() {
			e.momentEr = domain.ErrClipMomentNotFound
		}},
		{"bornes vides", testMatch1, "bb02", domain.ClipErrorMomentNotFound, func() {
			e.momentEr, e.moment = nil, Moment{XUID: testXUID, StartReplayMs: 5, EndReplayMs: 5}
		}},
		{"lecture des temps forts en panne", testMatch1, "bb03", domain.ClipErrorUnavailable, func() {
			e.momentEr = errors.New("disque")
		}},
	}
	for _, c := range cases {
		t.Run(c.nom, func(t *testing.T) {
			if c.setup != nil {
				c.setup()
			}
			res := e.request(c.match, c.moment)
			if res.Created || res.Job != nil || res.Error != c.want {
				t.Errorf("résultat = %+v, attendu l'erreur %q", res, c.want)
			}
		})
	}
	if n := len(e.state().Jobs); n != 0 {
		t.Errorf("aucun clip ne devait entrer, la file en compte %d", n)
	}
}

// Un titre qui ne produit pas de temps forts : la demande entière rend l'erreur de capacité, pas un résultat par moment.
func TestRequest_TitreSansTempsForts(t *testing.T) {
	e := newEnv(t)
	e.momentEr = games.ErrCapabilityNotSupported
	_, err := e.svc.Request(context.Background(), port.ClipRequestCall{
		TitleSlug: "halo_5", PlayerSlug: testPlayer, Items: []domain.ClipRequestItem{{MatchID: testMatch1, MomentID: testMoment}},
	})
	if !errors.Is(err, games.ErrCapabilityNotSupported) {
		t.Fatalf("err = %v, attendu ErrCapabilityNotSupported", err)
	}
}

func TestRequest_DemandeInvalide(t *testing.T) {
	e := newEnv(t)
	for nom, call := range map[string]port.ClipRequestCall{
		"vide":       {TitleSlug: testTitle, PlayerSlug: testPlayer},
		"sans titre": {PlayerSlug: testPlayer, Items: []domain.ClipRequestItem{{MatchID: testMatch1, MomentID: testMoment}}},
		"trop longue": {
			TitleSlug: testTitle, PlayerSlug: testPlayer,
			Items: make([]domain.ClipRequestItem, domain.ClipMaxRequestItems+1),
		},
	} {
		if _, err := e.svc.Request(context.Background(), call); !errors.Is(err, domain.ErrClipInvalid) {
			t.Errorf("%s : err = %v, attendu ErrClipInvalid", nom, err)
		}
	}
}

// Sans liaison au serveur, la file refuse tout : aucune demande ne se perd en silence.
func TestService_NonRelie(t *testing.T) {
	svc := New()
	if _, err := svc.State(context.Background()); !errors.Is(err, domain.ErrClipUnavailable) {
		t.Errorf("State : err = %v", err)
	}
	if _, err := svc.NextTask(context.Background()); !errors.Is(err, domain.ErrClipUnavailable) {
		t.Errorf("NextTask : err = %v", err)
	}
}

// Le serveur ne décide pas de la durée du clip : les bornes du moment passent telles quelles, un moment court (3 s) comme un
// moment long (45 s) ; la page de rendu applique ses règles de durée (de 8 à 20 s, mort du joueur, meilleure fenêtre).
func TestRequest_LesBornesDuMomentPassentTellesQuelles(t *testing.T) {
	for _, c := range []struct{ start, end int64 }{{10_000, 13_000}, {10_000, 18_000}, {10_000, 45_000}} {
		e := newEnv(t)
		e.moment = Moment{XUID: testXUID, StartReplayMs: c.start, EndReplayMs: c.end, ActsMs: []int64{c.start + 500}}
		j := e.request(testMatch1, testMoment).Job
		if j == nil || j.StartReplayMs != c.start || j.EndReplayMs != c.end {
			t.Errorf("moment %d..%d servi %+v", c.start, c.end, j)
		}
	}
}

// Des bornes vides, inversées ou négatives ne font pas un moment : le moment est refusé, rien n'entre en file.
func TestRequest_BornesInvalides(t *testing.T) {
	for _, c := range []struct{ start, end int64 }{{10_000, 10_000}, {20_000, 10_000}, {-1, 5_000}} {
		e := newEnv(t)
		e.moment = Moment{XUID: testXUID, StartReplayMs: c.start, EndReplayMs: c.end}
		if res := e.request(testMatch1, testMoment); res.Created || res.Error != domain.ClipErrorMomentNotFound {
			t.Errorf("bornes %d..%d : %+v", c.start, c.end, res)
		}
	}
}

// La cadence servie est 30 ou 60 (les deux que la page accepte) : 60 sur demande de la configuration, 30 sinon.
func TestRequest_CadenceTrenteOuSoixante(t *testing.T) {
	for fps, want := range map[int]int{0: 30, 30: 30, 45: 30, 60: 60, 120: 30} {
		e := newEnv(t)
		e.deps.FPS = fps
		e.svc.Bind(context.Background(), &e.wg, e.deps)
		if j := e.request(testMatch1, testMoment).Job; j == nil || j.FPS != want {
			t.Errorf("FPS configuré %d : servi %+v, attendu %d", fps, j, want)
		}
	}
}

// Annulation : un clip en file sort ; un rendu en cours est abandonné (la page le sait à sa prochaine progression) ;
// un clip terminé ou inconnu se refuse.
func TestCancel(t *testing.T) {
	e := newEnv(t)
	id1 := e.request(testMatch1, "cc01").Job.ID
	e.request(testMatch1, "cc02")
	task := e.next().Task
	if task == nil || task.JobID != id1 {
		t.Fatalf("tâche = %+v", task)
	}
	if _, err := e.svc.Cancel(context.Background(), id1); err != nil {
		t.Fatalf("Cancel du rendu en cours : %v", err)
	}
	ack, err := e.svc.Progress(context.Background(), id1, task.Claim, 0.4)
	if err != nil || !ack.Abort {
		t.Errorf("Progress après annulation = %+v, %v ; attendu abort", ack, err)
	}
	if _, err := e.svc.Cancel(context.Background(), id1); !errors.Is(err, domain.ErrClipNotCancellable) {
		t.Errorf("second Cancel : err = %v", err)
	}
	if _, err := e.svc.Cancel(context.Background(), "inconnu"); !errors.Is(err, domain.ErrClipNotFound) {
		t.Errorf("Cancel inconnu : err = %v", err)
	}
	st, err := e.svc.Cancel(context.Background(), e.state().Jobs[0].ID)
	if err != nil {
		t.Fatalf("Cancel d'un clip en file : %v", err)
	}
	for _, j := range st.Jobs {
		if j.State != domain.ClipStateCancelled {
			t.Errorf("clip %s à l'état %s, attendu cancelled", j.ID, j.State)
		}
	}
	// Un clip annulé se redemande : il rentre à nouveau dans la file.
	if again := e.request(testMatch1, "cc01"); !again.Created {
		t.Errorf("un clip annulé doit pouvoir se redemander : %+v", again)
	}
}

// Reprise après arrêt : la file est relue du fichier, dans l'ordre ; un rendu interrompu repart en tête sans compter comme
// une tentative ratée ; les clips terminés restent lisibles.
func TestResume_ApresArret(t *testing.T) {
	e := newEnv(t)
	idA := e.request(testMatch1, "dd01").Job.ID
	idB := e.request(testMatch1, "dd02").Job.ID
	idC := e.request(testMatch1, "dd03").Job.ID
	if _, err := e.svc.Cancel(context.Background(), idC); err != nil {
		t.Fatal(err)
	}
	if task := e.next().Task; task == nil || task.JobID != idA {
		t.Fatalf("tâche = %+v", task)
	}

	e.rebind() // le serveur redémarre en plein rendu

	st := e.state()
	if len(st.Jobs) != 3 {
		t.Fatalf("la file reprise compte %d clips, attendu 3 : %+v", len(st.Jobs), st.Jobs)
	}
	if st.Jobs[0].ID != idA || st.Jobs[0].State != domain.ClipStateQueued || st.Jobs[1].ID != idB {
		t.Errorf("ordre repris = %s(%s), %s ; attendu %s en file puis %s", st.Jobs[0].ID, st.Jobs[0].State, st.Jobs[1].ID, idA, idB)
	}
	if st.Jobs[2].ID != idC || st.Jobs[2].State != domain.ClipStateCancelled {
		t.Errorf("le clip annulé doit rester lisible : %+v", st.Jobs[2])
	}
	e.svc.mu.Lock()
	attempts := e.svc.jobs[0].Attempts
	e.svc.mu.Unlock()
	if attempts != 0 {
		t.Errorf("un arrêt ne compte pas comme une tentative ratée, attempts = %d", attempts)
	}
	// Le rendu interrompu se reprend avec une prise neuve.
	if task := e.next().Task; task == nil || task.JobID != idA {
		t.Errorf("tâche reprise = %+v", task)
	}
}

// Un fichier de file illisible laisse une file vide et journalisée, sans bloquer le démarrage.
func TestResume_FichierIllisible(t *testing.T) {
	e := newEnv(t)
	if err := writeFile(e.dir, "clip_queue.json", "{pas du json"); err != nil {
		t.Fatal(err)
	}
	e.rebind()
	if n := len(e.state().Jobs); n != 0 {
		t.Errorf("file reprise = %d clips, attendu 0", n)
	}
	if res := e.request(testMatch1, testMoment); !res.Created {
		t.Errorf("la file reste utilisable : %+v", res)
	}
}

// Le seuil d'avertissement se règle, persiste après un arrêt, et refuse une valeur nulle.
func TestSetWarnBytes(t *testing.T) {
	e := newEnv(t)
	if _, err := e.svc.SetWarnBytes(context.Background(), 0); !errors.Is(err, domain.ErrClipInvalid) {
		t.Errorf("seuil nul : err = %v", err)
	}
	if st, err := e.svc.SetWarnBytes(context.Background(), 3<<30); err != nil || st.WarnBytes != 3<<30 {
		t.Fatalf("SetWarnBytes = %+v, %v", st, err)
	}
	e.rebind()
	if got := e.state().WarnBytes; got != 3<<30 {
		t.Errorf("seuil après arrêt = %d, attendu %d", got, int64(3<<30))
	}
}

func TestJobID_StableEtIndependantDeLaFormeDuMatch(t *testing.T) {
	long := jobID(testTitle, testMatch1, testMoment)
	short := jobID(testTitle, "0edb8512", testMoment)
	if long != short || strings.TrimSpace(long) == "" {
		t.Errorf("identifiants différents : %q et %q", long, short)
	}
	if long == jobID(testTitle, testMatch1, "aabbccdd00112234") {
		t.Errorf("deux moments d'un même match doivent avoir deux identifiants")
	}
}

// Un arrêt entre le rangement du média et la clôture du clip laisse le clip « en cours » au fichier alors que son média est
// déjà dans la bibliothèque : à la reprise, la bibliothèque décide, le clip est clos prêt sur ce média, sans second rendu.
func TestResume_ClipDontLeMediaEstDejaRangeNEstPasRendu(t *testing.T) {
	e := newEnv(t)
	id := e.request(testMatch1, "de01").Job.ID
	if task := e.next().Task; task == nil || task.JobID != id {
		t.Fatalf("tâche = %+v", task)
	}
	e.media.addClip(testMatch1, "de01", testXUID, testPlayer+"/clips/LevelUp-clip-de01.mp4") // rangé, puis l'arrêt

	e.rebind()

	if r := e.next(); r.Task != nil {
		t.Fatalf("le média existe : aucun nouveau rendu, tâche = %+v", r.Task)
	}
	j := e.state().Jobs[0]
	if j.ID != id || j.State != domain.ClipStateReady || e.mediaPathOf(id) != testPlayer+"/clips/LevelUp-clip-de01.mp4" {
		t.Errorf("clip = %+v, attendu prêt sur le média rangé", j)
	}
}

// Sans média dans la bibliothèque, le rendu interrompu reprend ; une bibliothèque illisible ne laisse rien se rendre à
// l'aveugle, et le rendu part dès qu'elle se lit.
func TestResume_BibliothequeIllisibleRetientLeRendu(t *testing.T) {
	e := newEnv(t)
	id := e.request(testMatch1, "df01").Job.ID
	e.next()
	e.rebind()
	e.media.mu.Lock()
	e.media.findErr = errors.New("base verrouillée")
	e.media.mu.Unlock()
	if r := e.next(); r.Task != nil {
		t.Fatalf("bibliothèque illisible : aucun rendu à l'aveugle, tâche = %+v", r.Task)
	}
	e.media.mu.Lock()
	e.media.findErr = nil
	e.media.mu.Unlock()
	if r := e.next(); r.Task == nil || r.Task.JobID != id {
		t.Errorf("sans média, le rendu interrompu reprend : %+v", r)
	}
}

// Les clips d'un même match se rendent à la suite : une demande se range derrière le dernier clip de son match, pour que
// la scène du match ne s'ouvre qu'une fois (D-9).
func TestRequest_GroupeParMatch(t *testing.T) {
	e := newEnv(t)
	const matchA, matchB = "aaaaaaaa-1111-4222-8333-444455556666", "bbbbbbbb-1111-4222-8333-444455556666"
	ids := map[string]string{}
	for _, c := range []struct{ name, match, moment string }{
		{"a1", matchA, "aa01"}, {"b1", matchB, "aa01"}, {"a2", matchA, "aa02"}, {"c1", testMatch1, "aa01"}, {"b2", matchB, "aa02"}, {"a3", matchA, "aa03"},
	} {
		res := e.request(c.match, c.moment)
		if !res.Created {
			t.Fatalf("%s refusé : %+v", c.name, res)
		}
		ids[res.Job.ID] = c.name
	}
	var got []string
	for _, j := range e.state().Jobs {
		got = append(got, ids[j.ID])
	}
	want := []string{"a1", "a2", "a3", "b1", "b2", "c1"}
	if !slices.Equal(got, want) {
		t.Fatalf("ordre de la file %v, attendu %v", got, want)
	}
	for i, j := range e.state().Jobs {
		if j.Position != i+1 {
			t.Errorf("clip %s : rang %d, attendu %d", ids[j.ID], j.Position, i+1)
		}
	}
}

// Un clip en cours garde la tête : la demande d'un même match se range derrière lui, jamais devant.
func TestRequest_GroupeParMatch_DerriereLeClipEnCours(t *testing.T) {
	e := newEnv(t)
	const matchB = "bbbbbbbb-1111-4222-8333-444455556666"
	first := e.request(testMatch1, "aa01").Job.ID
	e.request(matchB, "aa01")
	if r := e.next(); r.Task == nil || r.Task.JobID != first {
		t.Fatalf("tâche = %+v", r)
	}
	late := e.request(testMatch1, "aa02").Job.ID
	jobs := e.state().Jobs
	if jobs[0].ID != first || jobs[1].ID != late {
		t.Fatalf("le clip du même match doit suivre celui qui rend : %+v", jobs)
	}
}
