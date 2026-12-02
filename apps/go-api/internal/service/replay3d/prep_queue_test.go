package replay3d_test

// prep_queue_test.go — la file de préparation du rejeu 3D : borne, ordre, pause pendant une partie, demande du joueur, échecs, annulation, reprise après arrêt.

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/service/replay3d"
)

// La synchronisation met un match en file : la boucle le lit au registre, lit le premier morceau du film,
// l'enregistre avec le jeton du joueur de la synchronisation, le met en construction Standard et le range prêt.
func TestEnqueueAuto_PrepareLeMatchDeBoutEnBout(t *testing.T) {
	h := newHarness(t)
	h.match("m00", t0)
	h.start()

	h.s.EnqueueAuto(context.Background(), "halo_infinite", "2533274800000001", []string{"m00"})

	eventually(t, "match prêt", func() bool { return h.state("m00").Standard.State == domain.Replay3DBuildReady })
	if got := h.registered(); !slices.Equal(got, []string{"m00@2533274800000001"}) {
		t.Errorf("enregistrements = %v", got)
	}
	if got := h.b.m.snapshot(func(m *sceneModel) []string { return m.prepared }); !slices.Equal(got, []string{"m00/standard"}) {
		t.Errorf("constructions = %v", got)
	}
	if st := h.state("m00"); st.High.State != domain.Replay3DBuildAbsent {
		t.Errorf("la haute définition ne se prépare pas d'elle-même : %+v", st.High)
	}
	// La file et l'index sont des fichiers du dossier d'état du serveur, pas du dossier des fichiers 3D.
	for _, name := range []string{replay3d.QueueFileName, replay3d.IndexFileName} {
		if _, err := os.Stat(filepath.Join(h.stateDir, name)); err != nil {
			t.Errorf("%s n'est pas écrit : %v", name, err)
		}
	}
}

// Les préparations automatiques vont du match le plus récent au plus ancien, quel que soit leur ordre d'arrivée.
func TestEnqueueAuto_LesPlusRecentsDAbord(t *testing.T) {
	h := newHarness(t)
	h.match("ancien", t0)
	h.match("recent", t0.Add(2*time.Hour))
	h.match("milieu", t0.Add(time.Hour))
	h.game.Store(true) // la file s'emplit sans rien lancer
	h.start()
	h.s.EnqueueAuto(context.Background(), "halo_infinite", "2533274800000001", []string{"ancien", "recent", "milieu"})
	// La boucle date les matchs pendant la partie : la file se lit dans l'ordre des fins une fois la date posée
	// (avant, elle suit l'ordre d'arrivée).
	eventually(t, "matchs datés", func() bool {
		return slices.Equal(queueIDs(h.desktop()), []string{"recent", "milieu", "ancien"})
	})
	h.game.Store(false)

	eventually(t, "trois enregistrements", func() bool { return len(h.registered()) == 3 })
	want := []string{"recent@2533274800000001", "milieu@2533274800000001", "ancien@2533274800000001"}
	if got := h.registered(); !slices.Equal(got, want) {
		t.Errorf("ordre = %v, attendu %v", got, want)
	}
}

// La file automatique garde les dix matchs les plus récents ; le onzième plus ancien sort.
func TestEnqueueAuto_BorneDeDix(t *testing.T) {
	h := newHarness(t)
	all := ids(12)
	for i, id := range all {
		h.match(id, t0.Add(-time.Duration(i)*time.Minute)) // un cycle liste ses matchs du plus récent au plus ancien
	}
	h.game.Store(true)
	h.start()
	h.s.EnqueueAuto(context.Background(), "halo_infinite", "2533274800000001", all)

	st, err := h.s.DesktopState(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if st.QueueLength != 10 || !h.state("m00").Standard.WaitingForGame {
		t.Fatalf("file = %d (attendu 10), attente de la partie = %v", st.QueueLength, h.state("m00").Standard.WaitingForGame)
	}
	// Les dates d'entrée sont égales (un seul cycle) : l'ordre où le cycle liste ses matchs décide, les deux
	// derniers listés, les plus anciens, sortent.
	for _, id := range []string{"m10", "m11"} {
		if got := h.state(id).Standard.State; got != domain.Replay3DBuildAbsent {
			t.Errorf("%s devait sortir de la file : %s", id, got)
		}
	}
}

// Pendant une partie, aucune préparation automatique ne démarre ; une demande du joueur passe quand même, et la
// file reprend à la fin de la partie.
func TestPendantUnePartieSeulLeJoueurPasse(t *testing.T) {
	h := newHarness(t)
	h.match("auto", t0)
	h.match("voulu", t0.Add(-time.Hour))
	h.game.Store(true)
	h.start()
	h.s.EnqueueAuto(context.Background(), "halo_infinite", "2533274800000001", []string{"auto"})

	waiting := h.state("auto").Standard
	if waiting.State != domain.Replay3DBuildQueued || !waiting.WaitingForGame || waiting.Position != 1 {
		t.Fatalf("état = %+v", waiting)
	}
	if want := "En attente de la fin de la partie."; waiting.Message != want {
		t.Errorf("message = %q", waiting.Message)
	}

	if _, err := h.s.Prepare(context.Background(), h.ref("voulu"), domain.Replay3DQualityStandard); err != nil {
		t.Fatal(err)
	}
	eventually(t, "demande du joueur servie", func() bool { return h.state("voulu").Standard.State == domain.Replay3DBuildReady })
	if got := h.registered(); len(got) != 1 || !strings.HasPrefix(got[0], "voulu@") {
		t.Fatalf("pendant la partie, seule la demande du joueur part : %v", got)
	}

	h.game.Store(false)
	eventually(t, "préparation automatique après la partie", func() bool { return h.state("auto").Standard.State == domain.Replay3DBuildReady })
}

// Une demande du joueur passe devant les préparations automatiques en attente.
func TestDemandeDuJoueurDevantLaFile(t *testing.T) {
	h := newHarness(t)
	h.match("a", t0.Add(3*time.Hour))
	h.match("b", t0.Add(2*time.Hour))
	h.match("c", t0)
	h.game.Store(true)
	h.start()
	h.s.EnqueueAuto(context.Background(), "halo_infinite", "2533274800000001", []string{"a", "b", "c"})
	eventually(t, "fins des matchs lues", func() bool { return h.infoCount("a") > 0 && h.infoCount("b") > 0 && h.infoCount("c") > 0 })

	if _, err := h.s.Prepare(context.Background(), h.ref("c"), domain.Replay3DQualityStandard); err != nil {
		t.Fatal(err)
	}
	eventually(t, "c prêt", func() bool { return h.state("c").Standard.State == domain.Replay3DBuildReady })
	h.game.Store(false)
	eventually(t, "trois enregistrements", func() bool { return len(h.registered()) == 3 })
	if got := h.registered(); !strings.HasPrefix(got[0], "c@") {
		t.Errorf("la demande du joueur devait partir la première : %v", got)
	}
}

// Un match déjà préparé ou déjà en file ne se met pas deux fois en file.
func TestEnqueueAuto_DoublonSansEffet(t *testing.T) {
	h := newHarness(t)
	h.match("m00", t0)
	h.game.Store(true)
	h.start()
	for range 3 {
		h.s.EnqueueAuto(context.Background(), "halo_infinite", "2533274800000001", []string{"m00"})
	}
	if st, _ := h.s.DesktopState(context.Background()); st.QueueLength != 1 {
		t.Fatalf("file = %d", st.QueueLength)
	}
}

// Sans la capacité du titre ou sans scène, rien n'entre en file.
func TestEnqueueAuto_SansCapaciteOuSansScene(t *testing.T) {
	h := newHarness(t, func(p *replay3d.PrepConfig) { p.TitleSupports = func(string) bool { return false } })
	h.match("m00", t0)
	h.game.Store(true)
	h.start()
	h.s.EnqueueAuto(context.Background(), "halo_5", "x", []string{"m00"})
	if st, _ := h.s.DesktopState(context.Background()); st.QueueLength != 0 {
		t.Fatalf("titre sans capacité : file = %d", st.QueueLength)
	}

	h2 := newHarness(t)
	h2.b.settings = domain.Replay3DSettings{State: domain.Replay3DStateRefused}
	h2.start()
	h2.s.EnqueueAuto(context.Background(), "halo_infinite", "x", []string{"m00"})
	if st, _ := h2.s.DesktopState(context.Background()); st.Libraries.State != domain.Replay3DBuildUnavailable || st.QueueLength != 0 {
		t.Fatalf("sans scène : %+v", st)
	}
}

// Un échec est compté et n'arrête pas la file : le match suivant se prépare.
func TestUnEchecNArretePasLaFile(t *testing.T) {
	h := newHarness(t)
	h.match("m00", t0.Add(time.Hour))
	h.match("m01", t0)
	h.b.m.prepare = func(id, _ string) domain.Replay3DBuildStatus {
		if id == "m00" {
			return domain.Replay3DBuildStatus{State: domain.Replay3DBuildFailed, Error: "boom"}
		}
		return domain.Replay3DBuildStatus{State: domain.Replay3DBuildReady}
	}
	h.start()
	h.s.EnqueueAuto(context.Background(), "halo_infinite", "2533274800000001", []string{"m00", "m01"})

	eventually(t, "m01 prêt", func() bool { return h.state("m01").Standard.State == domain.Replay3DBuildReady })
	st := h.state("m00").Standard
	if st.State != domain.Replay3DBuildFailed || !st.Retryable {
		t.Errorf("m00 = %+v", st)
	}
	if st.Message != "La génération du rejeu 3D a échoué." {
		t.Errorf("message = %q", st.Message)
	}
}

func TestEchecsDEnregistrement(t *testing.T) {
	for _, tc := range []struct {
		nom       string
		err       error
		message   string
		retryable bool
	}{
		{"carte non reconnue", fmt.Errorf("register m00: %w: map identity", domain.ErrReplay3DMapUnknown), "replay3d.failed.map_unknown", false},
		{"réseau", errors.New("register m00: match data: timeout"), "replay3d.failed.retryable", true},
	} {
		t.Run(tc.nom, func(t *testing.T) {
			h := newHarness(t)
			h.match("m00", t0)
			h.b.m.registerErr = tc.err
			h.start()
			h.s.EnqueueAuto(context.Background(), "halo_infinite", "2533274800000001", []string{"m00"})
			eventually(t, "échec noté", func() bool { return h.state("m00").Standard.State == domain.Replay3DBuildFailed })
			st := h.state("m00").Standard
			if want := i18n.Msg(i18n.FromContext(context.Background()), tc.message, nil); st.Message != want || st.Retryable != tc.retryable {
				t.Errorf("état = %+v", st)
			}
			if strings.Contains(st.Message, "map identity") || strings.Contains(st.Message, "timeout") {
				t.Errorf("le texte de la scène ne s'affiche jamais : %q", st.Message)
			}
		})
	}
}

func TestFilmAbsentDeLArchive(t *testing.T) {
	h := newHarness(t)
	h.match("m00", t0)
	h.chunkErr = domain.ErrReplay3DFilmMissing
	h.start()
	h.s.EnqueueAuto(context.Background(), "halo_infinite", "2533274800000001", []string{"m00"})
	eventually(t, "échec noté", func() bool { return h.state("m00").Standard.State == domain.Replay3DBuildFailed })
	want := i18n.Msg(i18n.FromContext(context.Background()), "replay3d.failed.film_missing", nil)
	if st := h.state("m00").Standard; st.Message != want || !st.Retryable {
		t.Errorf("état = %+v", st)
	}
	if got := h.registered(); len(got) != 0 {
		t.Errorf("sans film, rien ne s'enregistre : %v", got)
	}
}

// Un match inconnu du registre, ou d'un mode non géré, est écarté sans rien noter ni enregistrer.
func TestMatchInconnuOuModeNonGereEcarte(t *testing.T) {
	h := newHarness(t)
	h.infos["ff"] = port.Replay3DMatchInfo{Known: true, FullID: "ff", UnmanagedMode: true}
	h.start()
	h.s.EnqueueAuto(context.Background(), "halo_infinite", "2533274800000001", []string{"ff", "inconnu"})
	eventually(t, "file vidée", func() bool {
		st, _ := h.s.DesktopState(context.Background())
		return st.QueueLength == 0
	})
	if got := h.registered(); len(got) != 0 {
		t.Errorf("enregistrements = %v", got)
	}
}

// Les causes des frags se rangent avant l'enregistrement, pour un rejeu déjà généré ; un échec n'arrête rien.
func TestCausesDesFragsRangeesAvantLEnregistrement(t *testing.T) {
	var calls []string
	var mu sync.Mutex
	h := newHarness(t, func(p *replay3d.PrepConfig) {
		p.EnsureKillCauses = func(_ context.Context, _, id string) error {
			mu.Lock()
			calls = append(calls, id)
			mu.Unlock()
			return errors.New("faits périmés")
		}
	})
	h.match("m00", t0)
	h.start()
	h.s.EnqueueAuto(context.Background(), "halo_infinite", "2533274800000001", []string{"m00"})
	eventually(t, "prêt malgré l'échec des causes", func() bool { return h.state("m00").Standard.State == domain.Replay3DBuildReady })
	mu.Lock()
	defer mu.Unlock()
	if !slices.Equal(calls, []string{"m00"}) {
		t.Errorf("causes demandées = %v", calls)
	}
}

// La construction avance : l'état rend l'étape puis le pourcentage de la scène, sans durée.
func TestEtatEnConstruction(t *testing.T) {
	h := newHarness(t)
	h.match("m00", t0)
	h.b.m.prepare = func(string, string) domain.Replay3DBuildStatus {
		return domain.Replay3DBuildStatus{State: domain.Replay3DBuildBuilding}
	}
	h.start()
	h.s.EnqueueAuto(context.Background(), "halo_infinite", "2533274800000001", []string{"m00"})
	eventually(t, "en construction", func() bool {
		st := h.state("m00").Standard
		return st.State == domain.Replay3DBuildBuilding && st.Step == domain.Replay3DStepBuilding
	})
	h.b.m.setStatus("m00", "standard", domain.Replay3DBuildStatus{State: domain.Replay3DBuildBuilding, Progress: 0.64})
	eventually(t, "64 %", func() bool { return h.state("m00").Standard.Progress == 0.64 })
	st := h.state("m00").Standard
	if st.Message != "Génération du rejeu 3D : 64 %" || st.Position != 0 {
		t.Errorf("état = %+v", st)
	}
	// La langue de la requête choisit le texte.
	ctx := i18n.WithContext(context.Background(), i18n.Parse("en"))
	en, err := h.s.MatchState(ctx, h.ref("m00"))
	if err != nil || en.Standard.Message != "Generating the 3D replay: 64%" {
		t.Errorf("message en = %q (%v)", en.Standard.Message, err)
	}
	h.b.m.setStatus("m00", "standard", domain.Replay3DBuildStatus{State: domain.Replay3DBuildReady})
	eventually(t, "prêt", func() bool { return h.state("m00").Standard.State == domain.Replay3DBuildReady })
}

// Demander un rejeu déjà prêt ne relance aucune construction.
func TestDemandeDUnRejeuDejaPretNeConstruitRien(t *testing.T) {
	h := newHarness(t)
	h.match("m00", t0)
	h.start()
	h.s.EnqueueAuto(context.Background(), "halo_infinite", "2533274800000001", []string{"m00"})
	eventually(t, "prêt", func() bool { return h.state("m00").Standard.State == domain.Replay3DBuildReady })

	st, err := h.s.Prepare(context.Background(), h.ref("m00"), domain.Replay3DQualityStandard)
	if err != nil || st.Standard.State != domain.Replay3DBuildReady {
		t.Fatalf("état = %+v, %v", st.Standard, err)
	}
	if got := h.b.m.snapshot(func(m *sceneModel) []string { return m.prepared }); len(got) != 1 {
		t.Errorf("constructions = %v, attendu une seule", got)
	}
}

// Une file pleine de dix matchs datés : le match tout neuf (daté de son entrée en file) la remplace, et c'est le
// plus ancien qui sort, pas le neuf.
func TestFilePleine_LePlusAncienSortPasLeNeuf(t *testing.T) {
	h := newHarness(t)
	all := ids(10)
	for i, id := range all {
		h.match(id, t0.Add(time.Duration(i)*time.Minute))
	}
	h.match("neuf", t0.Add(200*time.Hour))
	h.setClock(t0.Add(100 * time.Hour))
	h.game.Store(true)
	h.start()
	h.s.EnqueueAuto(context.Background(), "halo_infinite", "2533274800000001", all)
	// Datés, les matchs se lisent du plus récent au plus ancien ; avant, dans l'ordre d'arrivée (m00 d'abord).
	want := slices.Clone(all)
	slices.Reverse(want)
	eventually(t, "dates de fin posées", func() bool { return slices.Equal(queueIDs(h.desktop()), want) })

	h.setClock(t0.Add(101 * time.Hour))
	h.s.EnqueueAuto(context.Background(), "halo_infinite", "2533274800000001", []string{"neuf"})
	if st, err := h.s.DesktopState(context.Background()); err != nil || st.QueueLength != 10 {
		t.Fatalf("file = %d (%v), attendu 10", st.QueueLength, err)
	}
	if got := h.state("m00").Standard.State; got != domain.Replay3DBuildAbsent {
		t.Errorf("le plus ancien (m00) sort de la file : %s", got)
	}
	if neuf := h.state("neuf").Standard; neuf.State != domain.Replay3DBuildQueued || neuf.Position != 1 {
		t.Errorf("le neuf reste, et passe en premier (le plus récent) : %+v", neuf)
	}
}

// Quand le registre ne répond pas, l'ordre suit les dates d'entrée en file : jamais l'instant du `claim`, jamais
// une date nulle prise pour la plus ancienne.
func TestRegistreEnEchec_L_OrdreSuitLesDatesDEntree(t *testing.T) {
	h := newHarness(t)
	// Les fins déclarées disent l'inverse des dates d'entrée : elles ne doivent pas servir.
	h.match("a", t0.Add(3*time.Hour))
	h.match("b", t0.Add(2*time.Hour))
	h.match("c", t0.Add(time.Hour))
	h.setInfoErr(true)
	h.game.Store(true)
	h.start()
	for i, id := range []string{"a", "b", "c"} {
		h.setClock(t0.Add(time.Duration(10+i) * time.Hour))
		h.s.EnqueueAuto(context.Background(), "halo_infinite", "2533274800000001", []string{id})
	}
	// Le registre dit « en panne » dans la section même qui compte la lecture : une lecture comptée est une lecture
	// échouée, et la boucle, un seul fil, la range avant tout tour de tri. Les trois ont donc échoué avant la reprise.
	eventually(t, "lectures tentées", func() bool {
		return h.infoCount("a") > 0 && h.infoCount("b") > 0 && h.infoCount("c") > 0
	})
	h.setInfoErr(false)
	h.game.Store(false)

	eventually(t, "trois enregistrements", func() bool { return len(h.registered()) == 3 })
	want := []string{"c@2533274800000001", "b@2533274800000001", "a@2533274800000001"}
	if got := h.registered(); !slices.Equal(got, want) {
		t.Errorf("ordre = %v, attendu %v (le dernier entré d'abord)", got, want)
	}
}

// Une fermeture qui annule le contexte pendant la lecture du registre n'écrit aucune date dans la file.
func TestFermetureNEcritAucuneDate(t *testing.T) {
	h := newHarness(t)
	h.match("m00", t0)
	h.game.Store(true)
	entered := make(chan struct{}, 1)
	h2 := h.service(func(p *replay3d.PrepConfig) {
		inner := p.MatchInfo
		p.MatchInfo = func(ctx context.Context, title, id string) (port.Replay3DMatchInfo, error) {
			select {
			case entered <- struct{}{}:
			default:
			}
			<-ctx.Done() // la lecture ne rend la main qu'une fois la fermeture lancée : elle finit sur un contexte annulé
			return inner(ctx, title, id)
		}
	})
	h.s = h2
	h.start()
	h.s.EnqueueAuto(context.Background(), "halo_infinite", "2533274800000001", []string{"m00"})
	<-entered
	h.s.Close(context.Background())
	eventually(t, "scène fermée", func() bool { return slices.Contains(h.b.journal(), "close:"+h.dir) })
	raw, err := os.ReadFile(filepath.Join(h.stateDir, replay3d.QueueFileName))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "ended_at") {
		t.Errorf("une date de fin a été écrite à la fermeture : %s", raw)
	}
}

// bloque l'étape de lecture du film d'un match jusqu'à release ; entered dit que la boucle y est.
func (h *harness) blockFilm(id string) (entered <-chan struct{}, release func()) {
	in := make(chan struct{}, 1)
	gate := make(chan struct{})
	h.chunkHook = func(got string) {
		if got != id {
			return
		}
		select {
		case in <- struct{}{}:
		default:
		}
		<-gate
	}
	var once sync.Once
	return in, func() { once.Do(func() { close(gate) }) }
}

// Une annulation qui arrive pendant l'enregistrement est relue avant la construction : rien ne se construit, la
// demande part, l'état est « annulé ». Une demande du même match après l'annulation n'est pas absorbée par la
// demande annulée encore en cours.
func TestAnnulationPendantLEnregistrement(t *testing.T) {
	h := newHarness(t)
	h.match("m00", t0)
	entered, release := h.blockFilm("m00")
	h.start()
	defer release()
	h.s.EnqueueAuto(context.Background(), "halo_infinite", "2533274800000001", []string{"m00"})
	<-entered

	if _, err := h.s.Cancel(context.Background(), h.ref("m00"), domain.Replay3DQualityStandard); err != nil {
		t.Fatal(err)
	}
	// La demande annulée est toujours la demande en cours : la nouvelle demande du joueur n'y est pas absorbée.
	if _, err := h.s.Prepare(context.Background(), h.ref("m00"), domain.Replay3DQualityStandard); err != nil {
		t.Fatal(err)
	}
	if d, _ := h.s.DesktopState(context.Background()); d.QueueLength != 2 {
		t.Fatalf("file = %d, attendu la demande annulée en cours et la nouvelle", d.QueueLength)
	}
	h.chunkHook = nil
	release()

	eventually(t, "nouvelle demande prête", func() bool { return h.state("m00").Standard.State == domain.Replay3DBuildReady })
	if got := h.b.m.snapshot(func(m *sceneModel) []string { return m.prepared }); !slices.Equal(got, []string{"m00/standard"}) {
		t.Errorf("constructions = %v : la demande annulée ne construit rien, la nouvelle une fois", got)
	}
}

func TestAnnulationPendantLEnregistrementSansNouvelleDemande(t *testing.T) {
	h := newHarness(t)
	h.match("m00", t0)
	entered, release := h.blockFilm("m00")
	h.start()
	defer release()
	h.s.EnqueueAuto(context.Background(), "halo_infinite", "2533274800000001", []string{"m00"})
	<-entered
	if _, err := h.s.Cancel(context.Background(), h.ref("m00"), domain.Replay3DQualityStandard); err != nil {
		t.Fatal(err)
	}
	release()
	eventually(t, "annulée", func() bool {
		st := h.state("m00").Standard
		return st.State == domain.Replay3DBuildAbsent && st.Message == "Génération annulée."
	})
	if got := h.b.m.snapshot(func(m *sceneModel) []string { return m.prepared }); len(got) != 0 {
		t.Errorf("une demande annulée ne construit rien : %v", got)
	}
	if got := h.registered(); len(got) != 0 {
		t.Errorf("annulée avant l'enregistrement : %v", got)
	}
}

// Une demande annulée n'est plus dans le fichier de la file : un redémarrage ne la reprend pas.
func TestAnnulationNEstPlusDansLeFichierDeLaFile(t *testing.T) {
	h := newHarness(t)
	h.match("m00", t0)
	h.match("m01", t0.Add(-time.Hour))
	entered, release := h.blockFilm("m00")
	h.start()
	defer release()
	h.s.EnqueueAuto(context.Background(), "halo_infinite", "2533274800000001", []string{"m00", "m01"})
	<-entered
	for _, id := range []string{"m00", "m01"} {
		if _, err := h.s.Cancel(context.Background(), h.ref(id), domain.Replay3DQualityStandard); err != nil {
			t.Fatal(err)
		}
	}
	raw, err := os.ReadFile(filepath.Join(h.stateDir, replay3d.QueueFileName))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "m00") || strings.Contains(string(raw), "m01") {
		t.Errorf("une demande annulée est restée au fichier : %s", raw)
	}
}

// L'arrêt interrompt la demande en cours ; une écriture de la file qui suit la sortie de la boucle (une requête déjà
// entrée) la garde au fichier jusqu'au redémarrage.
func TestFermetureGardeLaDemandeInterrompueMemeSiLaFileSEcritApres(t *testing.T) {
	h := newHarness(t)
	h.match("m00", t0)
	h.match("m01", t0.Add(-time.Hour))
	h.b.m.prepare = func(string, string) domain.Replay3DBuildStatus {
		return domain.Replay3DBuildStatus{State: domain.Replay3DBuildBuilding}
	}
	entered := make(chan struct{}, 1)
	release := make(chan struct{})
	h.b.m.mu.Lock()
	h.b.m.statusHook = func(id string) {
		if id != "m01" {
			return
		}
		select {
		case entered <- struct{}{}:
		default:
		}
		<-release
	}
	h.b.m.mu.Unlock()
	h.s.Start(context.Background())
	h.s.EnqueueAuto(context.Background(), "halo_infinite", "2533274800000001", []string{"m00"})
	eventually(t, "m00 en construction", func() bool { return h.state("m00").Standard.State == domain.Replay3DBuildBuilding })

	// Une demande du joueur est déjà entrée dans le service (elle lit l'état de la scène) quand l'arrêt survient.
	done := make(chan struct{})
	go func() {
		defer close(done)
		_, _ = h.s.Prepare(context.Background(), h.ref("m01"), domain.Replay3DQualityStandard)
	}()
	<-entered
	go h.s.Close(context.Background())
	eventually(t, "scène fermée", func() bool { return slices.Contains(h.b.journal(), "close:"+h.dir) })
	close(release)
	<-done

	raw, err := os.ReadFile(filepath.Join(h.stateDir, replay3d.QueueFileName))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "m00") {
		t.Errorf("la demande interrompue par l'arrêt a quitté le fichier : %s", raw)
	}
}
