package gamelive

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"levelup/go-api/internal/ctxkeys"
	"levelup/go-api/internal/observability"
)

type fakeGame struct{ running atomic.Bool }

func (g *fakeGame) Running() bool { return g.running.Load() }

type fakeHistory struct {
	mu      sync.Mutex
	ids     map[string][]string // par xuid
	err     error
	calls   []string // xuid de chaque appel
	slugs   []string // titre porté par le contexte de chaque appel
	enter   chan struct{}
	release chan struct{}
	live    atomic.Int32
	maxLive atomic.Int32
}

func (h *fakeHistory) FetchRecentMatchIDs(ctx context.Context, xuid string, count int) ([]string, error) {
	n := h.live.Add(1)
	defer h.live.Add(-1)
	for {
		m := h.maxLive.Load()
		if n <= m || h.maxLive.CompareAndSwap(m, n) {
			break
		}
	}
	h.mu.Lock()
	h.calls = append(h.calls, xuid)
	h.slugs = append(h.slugs, ctxkeys.TitleSlug(ctx))
	ids, err := append([]string(nil), h.ids[xuid]...), h.err
	enter, release := h.enter, h.release
	h.mu.Unlock()
	if enter != nil {
		enter <- struct{}{}
		<-release
	}
	return ids, err
}

func (h *fakeHistory) set(xuid string, ids ...string) {
	h.mu.Lock()
	h.ids[xuid] = ids
	h.mu.Unlock()
}

func (h *fakeHistory) callCount() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.calls)
}

type syncCall struct {
	gamertag, xuid, slug string
	ids                  []string
}

type fakeSyncer struct {
	mu    sync.Mutex
	calls []syncCall
	err   error
}

func (s *fakeSyncer) RunSync(ctx context.Context, gamertag, xuid string, ids []string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.calls = append(s.calls, syncCall{gamertag, xuid, ctxkeys.TitleSlug(ctx), ids})
	return s.err
}

func (s *fakeSyncer) count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.calls)
}

type fakeGate struct {
	inFlight bool
	claimed  bool
	deny     bool
	released int
}

func (g *fakeGate) IsInFlightT(string, string) bool { return g.inFlight }
func (g *fakeGate) TryClaimT(string, string) (func(), bool) {
	if g.deny {
		return nil, false
	}
	g.claimed = true
	return func() { g.released++ }, true
}

const (
	xuidPoste = "2535000000000001"
	xuidAutre = "2535000000000002"
)

func poste() Target {
	return Target{XUID: xuidPoste, Gamertag: "PosteGT", TitleSlug: "titre_pc"}
}

type rig struct {
	loop *Loop
	game *fakeGame
	hist *fakeHistory
	sync *fakeSyncer
	gate *fakeGate
	now  time.Time
}

func newRig(targets ...Target) *rig {
	r := &rig{
		game: &fakeGame{},
		hist: &fakeHistory{ids: map[string][]string{}},
		sync: &fakeSyncer{},
		gate: &fakeGate{},
		now:  time.Date(2026, 12, 6, 20, 0, 0, 0, time.UTC),
	}
	r.game.running.Store(true)
	r.loop = &Loop{
		Game:    r.game,
		Targets: func(context.Context) (Selection, error) { return Selection{Targets: targets}, nil },
		History: r.hist,
		Syncer:  r.sync,
		Gate:    r.gate,
		Now:     func() time.Time { return r.now },
	}
	return r
}

func counter(name string) func() int64 {
	before := observability.LoadCounter(name)
	return func() int64 { return observability.LoadCounter(name) - before }
}

// Jeu lancé : le premier tour relève la base sans synchroniser, un match neuf déclenche UNE
// synchronisation du joueur du poste avec le titre dans le contexte, et le match n'est plus neuf ensuite.
func TestTour_MatchNeufSynchroniseLeJoueurDuPosteSeul(t *testing.T) {
	r := newRig(poste())
	r.hist.set(xuidPoste, "m2", "m1")
	r.hist.set(xuidAutre, "x9") // un autre joueur : jamais lu
	nouveaux := counter(MetricNewMatches)
	ctx := context.Background()

	r.loop.Turn(ctx) // base
	if r.sync.count() != 0 {
		t.Fatalf("le premier tour est une base : aucune synchronisation, %d lancée(s)", r.sync.count())
	}
	r.loop.Turn(ctx) // rien de neuf
	if r.sync.count() != 0 {
		t.Fatalf("aucun match neuf : aucune synchronisation, %d lancée(s)", r.sync.count())
	}

	r.hist.set(xuidPoste, "m3", "m2", "m1")
	r.loop.Turn(ctx)
	if r.sync.count() != 1 {
		t.Fatalf("un match neuf : une synchronisation attendue, %d", r.sync.count())
	}
	c := r.sync.calls[0]
	if c.xuid != xuidPoste || c.gamertag != "PosteGT" || c.slug != "titre_pc" || len(c.ids) != 1 || c.ids[0] != "m3" {
		t.Fatalf("synchronisation inattendue : %+v", c)
	}
	if r.gate.released != 1 || !r.gate.claimed {
		t.Fatalf("la réservation de la porte doit être prise puis rendue : %+v", r.gate)
	}

	r.loop.Turn(ctx) // m3 est connu depuis la synchronisation réussie
	if r.sync.count() != 1 {
		t.Fatalf("le match synchronisé n'est plus neuf : %d synchronisations", r.sync.count())
	}
	if nouveaux() != 1 {
		t.Fatalf("compteur de matchs neufs = %d, attendu 1", nouveaux())
	}
	for i, x := range r.hist.calls {
		if x != xuidPoste {
			t.Fatalf("lecture %d pour %q : seul le joueur du poste se lit", i, x)
		}
		if r.hist.slugs[i] != "titre_pc" {
			t.Fatalf("lecture %d : titre %q dans le contexte, attendu titre_pc", i, r.hist.slugs[i])
		}
	}
	if len(r.hist.calls) != 4 {
		t.Fatalf("un appel léger par tour : %d appels pour 4 tours", len(r.hist.calls))
	}
}

// Jeu fermé : plus aucune lecture, la session est jetée ; au prochain lancement la base est relevée
// de nouveau (le match joué entre-temps n'est pas pris pour un match neuf de la session).
func TestTour_JeuFermeArreteLaBoucleEtJetteLaSession(t *testing.T) {
	r := newRig(poste())
	r.hist.set(xuidPoste, "m1")
	ctx := context.Background()
	r.loop.Turn(ctx)
	r.game.running.Store(false)
	r.loop.Turn(ctx)
	r.loop.Turn(ctx)
	if got := r.hist.callCount(); got != 1 {
		t.Fatalf("jeu fermé : aucune lecture de plus, %d appels au total", got)
	}
	if r.loop.active || r.loop.per != nil {
		t.Fatal("la session doit être jetée à la fermeture du jeu")
	}
	r.hist.set(xuidPoste, "m2", "m1")
	r.game.running.Store(true)
	r.loop.Turn(ctx) // nouvelle base
	if r.sync.count() != 0 {
		t.Fatalf("la nouvelle session relève sa base sans synchroniser : %d", r.sync.count())
	}
}

// Run : un tour par tic tant que le jeu tourne, arrêt propre à l'annulation, aucune lecture jeu fermé.
func TestRun_UnTourParTicEtArretALAnnulation(t *testing.T) {
	r := newRig(poste())
	r.hist.set(xuidPoste, "m1")
	ticks := make(chan time.Time, 1)
	fin := make(chan struct{}, 16)
	r.loop.Ticks = ticks
	r.loop.afterTurn = func() { fin <- struct{}{} }
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { r.loop.Run(ctx); close(done) }()
	tic := func() { // un tic, puis l'attente de la fin du tour qu'il déclenche
		ticks <- time.Time{}
		<-fin
	}

	for i := 0; i < 4; i++ {
		tic()
	}
	if got := r.hist.callCount(); got != 4 {
		t.Fatalf("un tour par tic : %d lectures après 4 tics, 4 attendues", got)
	}
	r.game.running.Store(false)
	tic()
	tic()
	if got := r.hist.callCount(); got != 4 {
		t.Fatalf("jeu fermé : plus de lecture, 4 -> %d", got)
	}
	cancel()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Run doit rendre la main à l'annulation")
	}
}

// Aucun joueur du poste : la session s'ouvre, rien n'est lu ni synchronisé.
func TestTour_SansJoueurDuPosteRienNeSeLit(t *testing.T) {
	r := newRig()
	r.loop.Turn(context.Background())
	r.loop.Turn(context.Background())
	if r.hist.callCount() != 0 || r.sync.count() != 0 {
		t.Fatal("aucun couple visé : ni lecture ni synchronisation")
	}
}

// Résolution du joueur en échec : avertissement, compté, nouvel essai au tour suivant.
func TestTour_ResolutionEnEchecReessayeAuTourSuivant(t *testing.T) {
	r := newRig(poste())
	essais := 0
	r.loop.Targets = func(context.Context) (Selection, error) {
		essais++
		if essais == 1 {
			return Selection{}, errors.New("annuaire illisible")
		}
		return Selection{Targets: []Target{poste()}}, nil
	}
	erreurs := counter(MetricErrors)
	r.loop.Turn(context.Background())
	if erreurs() != 1 || r.loop.active {
		t.Fatalf("erreurs=%d active=%v : la session ne s'ouvre pas sur un échec", erreurs(), r.loop.active)
	}
	r.loop.Turn(context.Background())
	if !r.loop.active || r.hist.callCount() != 1 {
		t.Fatal("le tour suivant résout de nouveau et relève la base")
	}
}

// Une synchronisation du même joueur en cours : tour sauté AVANT tout appel à l'API, compté.
func TestTour_SynchroEnCoursSauteLeTourEtLeCompte(t *testing.T) {
	r := newRig(poste())
	r.hist.set(xuidPoste, "m1")
	sautes := counter(MetricSkippedBusy)
	r.loop.Turn(context.Background()) // base
	appels := r.hist.callCount()

	r.gate.inFlight = true
	r.loop.Turn(context.Background())
	if r.hist.callCount() != appels {
		t.Fatal("synchronisation en cours : aucun appel à l'API")
	}
	if sautes() != 1 {
		t.Fatalf("tours sautés = %d, attendu 1", sautes())
	}

	// Une synchronisation démarre entre le contrôle et la réservation : match neuf conservé, repris ensuite.
	r.gate.inFlight = false
	r.gate.deny = true
	r.hist.set(xuidPoste, "m2", "m1")
	r.loop.Turn(context.Background())
	if r.sync.count() != 0 || sautes() != 2 {
		t.Fatalf("réservation refusée : pas de synchronisation (%d) et tour compté (%d)", r.sync.count(), sautes())
	}
	r.gate.deny = false
	r.loop.Turn(context.Background())
	if r.sync.count() != 1 {
		t.Fatalf("le match resté neuf est synchronisé au tour suivant : %d", r.sync.count())
	}
}

// Tour lent : jamais deux tours en même temps, et un tic arrivé pendant le tour est jeté.
func TestRun_TourLentSansEmpilement(t *testing.T) {
	r := newRig(poste())
	r.hist.set(xuidPoste, "m1")
	r.hist.enter = make(chan struct{})
	r.hist.release = make(chan struct{})
	ticks := make(chan time.Time, 1)
	fin := make(chan struct{}, 16)
	r.loop.Ticks = ticks
	r.loop.afterTurn = func() { fin <- struct{}{} }
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { r.loop.Run(ctx); close(done) }()
	defer func() { cancel(); <-done }()

	ticks <- time.Time{}
	<-r.hist.enter       // le tour 1 est dans la lecture
	ticks <- time.Time{} // tic arrivé pendant le tour : à jeter
	r.hist.release <- struct{}{}
	<-fin

	ticks <- time.Time{} // tour 2, le seul à venir
	<-r.hist.enter
	r.hist.release <- struct{}{}
	<-fin

	ticks <- time.Time{} // tour 3
	<-r.hist.enter
	r.hist.release <- struct{}{}
	<-fin
	// Si le tic du tour 1 avait été gardé, il aurait fait un tour de plus : 4 lectures.
	if got := r.hist.callCount(); got != 3 {
		t.Fatalf("%d lectures, attendu 3 : le tic du tour lent doit être jeté", got)
	}
	if m := r.hist.maxLive.Load(); m != 1 {
		t.Fatalf("%d lectures simultanées, attendu 1", m)
	}
}

// Échec de synchronisation : erreur comptée, le match reste neuf, délai avant le nouvel essai.
func TestTour_EchecDeSynchroDelaiPuisNouvelEssai(t *testing.T) {
	r := newRig(poste())
	r.hist.set(xuidPoste, "m1")
	erreurs := counter(MetricErrors)
	cooldown := counter(MetricSkippedCooldown)
	r.loop.Turn(context.Background()) // base

	r.hist.set(xuidPoste, "m2", "m1")
	r.sync.err = errors.New("synchronisation impossible")
	r.loop.Turn(context.Background())
	if r.sync.count() != 1 || erreurs() != 1 {
		t.Fatalf("une tentative en échec : synchronisations=%d erreurs=%d", r.sync.count(), erreurs())
	}
	if r.gate.released != 1 {
		t.Fatal("la réservation est rendue même en cas d'échec")
	}

	r.now = r.now.Add(Interval)
	r.loop.Turn(context.Background())
	if r.sync.count() != 1 || cooldown() != 1 {
		t.Fatalf("pendant le délai : pas de nouvel essai (%d), tour compté (%d)", r.sync.count(), cooldown())
	}

	r.now = r.now.Add(FailureCooldown)
	r.sync.err = nil
	r.loop.Turn(context.Background())
	if r.sync.count() != 2 {
		t.Fatalf("après le délai : nouvel essai, %d synchronisations", r.sync.count())
	}
	r.loop.Turn(context.Background())
	if r.sync.count() != 2 {
		t.Fatal("réussi : le match n'est plus neuf")
	}
}

// Un 429 sur la lecture : compté à part, repris au tour suivant, sans synchronisation.
func TestTour_429CompteEtRepris(t *testing.T) {
	r := newRig(poste())
	r.hist.set(xuidPoste, "m1")
	limites := counter(MetricRateLimited)
	erreurs := counter(MetricErrors)
	r.hist.err = errors.New("statut HTTP 429")
	r.loop.Turn(context.Background())
	if limites() != 1 || erreurs() != 0 {
		t.Fatalf("429=%d erreurs=%d, attendu 1 et 0", limites(), erreurs())
	}
	r.hist.err = nil
	r.loop.Turn(context.Background()) // base
	if r.sync.count() != 0 {
		t.Fatal("aucune synchronisation sur la base")
	}
}

// Porte « profil suivi » : un couple refusé n'est ni lu ni synchronisé.
func TestTour_ProfilNonSuiviRefuse(t *testing.T) {
	r := newRig(poste())
	r.hist.set(xuidPoste, "m1")
	refuses := counter(MetricRefusedNoProfile)
	r.loop.Tracked = func(context.Context, string, string) bool { return false }
	r.loop.Turn(context.Background())
	if r.hist.callCount() != 0 || r.sync.count() != 0 || refuses() != 1 {
		t.Fatalf("lectures=%d synchronisations=%d refus=%d", r.hist.callCount(), r.sync.count(), refuses())
	}
}

func autre() Target { return Target{XUID: xuidAutre, Gamertag: "AutreGT", TitleSlug: "titre_pc"} }

// Deux comptes, le jeu se lance AVANT que la présence bascule « en jeu » : la session s'ouvre sur le repli
// (premier par xuid, choix provisoire). Quand la présence désigne l'autre compte, la boucle le suit au tour
// suivant et relève la base de SON historique : le mauvais compte ne tient pas toute la session.
func TestTour_ChoixProvisoire_SuitLaPresenceQuandElleBascule(t *testing.T) {
	r := newRig()
	presenceSurAutre := false
	r.loop.Targets = func(context.Context) (Selection, error) {
		if presenceSurAutre {
			return Selection{Targets: []Target{autre()}, Reason: "presence_en_jeu"}, nil
		}
		return Selection{Targets: []Target{poste()}, Provisional: true, Reason: "premier_par_xuid"}, nil
	}
	r.hist.set(xuidPoste, "p1")
	r.hist.set(xuidAutre, "a1")

	r.loop.Turn(context.Background()) // session ouverte sur le repli, base du premier compte
	presenceSurAutre = true           // la présence bascule : c'est l'autre compte qui joue
	r.loop.Turn(context.Background()) // choix changé, base du second compte
	r.hist.set(xuidAutre, "a2", "a1")
	r.loop.Turn(context.Background()) // match neuf du compte qui joue

	if r.sync.count() != 1 || r.sync.calls[0].xuid != xuidAutre {
		t.Fatalf("synchronisations = %+v : le match neuf du compte qui joue devait être synchronisé", r.sync.calls)
	}
	if r.loop.provisional {
		t.Fatal("le choix confirmé par la présence ne doit plus être provisoire")
	}
}

// Un choix confirmé n'est plus résolu de nouveau : un seul appel de résolution pour toute la session.
func TestTour_ChoixConfirme_NeResoutQuUneFois(t *testing.T) {
	r := newRig()
	appels := 0
	r.loop.Targets = func(context.Context) (Selection, error) {
		appels++
		return Selection{Targets: []Target{poste()}}, nil
	}
	for range 3 {
		r.loop.Turn(context.Background())
	}
	if appels != 1 {
		t.Fatalf("résolutions = %d, attendu 1", appels)
	}
}

// Choix provisoire inchangé : l'état de la session (base de l'historique) est gardé, pas de nouvelle base.
func TestTour_ChoixProvisoireInchange_GardeLEtat(t *testing.T) {
	r := newRig()
	r.loop.Targets = func(context.Context) (Selection, error) {
		return Selection{Targets: []Target{poste()}, Provisional: true}, nil
	}
	r.hist.set(xuidPoste, "p1")
	r.loop.Turn(context.Background())
	r.hist.set(xuidPoste, "p2", "p1")
	r.loop.Turn(context.Background())
	if r.sync.count() != 1 {
		t.Fatalf("synchronisations = %d : la base ne doit pas être relevée de nouveau, le match neuf doit partir", r.sync.count())
	}
}
