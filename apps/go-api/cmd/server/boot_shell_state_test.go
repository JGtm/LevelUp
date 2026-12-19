package main

import (
	"bytes"
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"levelup/go-api/internal/analysis/shellstate"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/platform/auth"
	"levelup/go-api/internal/platform/settings"
)

// recordingServerState retient les états écrits.
type recordingServerState struct {
	mu  sync.Mutex
	got []shellstate.State
}

func (r *recordingServerState) ServerState(s shellstate.State) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.got = append(r.got, s)
}

func (r *recordingServerState) all() []shellstate.State {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]shellstate.State(nil), r.got...)
}

// mutableFacts : des faits que le test change entre deux tics.
type mutableFacts struct {
	mu sync.Mutex
	f  shellstate.Facts
}

func (m *mutableFacts) Facts(context.Context) shellstate.Facts {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.f
}

func (m *mutableFacts) set(f shellstate.Facts) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.f = f
}

// L'événement a sa forme exacte, une ligne ; une liste de travail vide s'écrit [].
func TestDesktopEvents_ServerState(t *testing.T) {
	var buf bytes.Buffer
	e := newDesktopEvents(&buf)
	e.ServerState(shellstate.State{Status: "Synchro en cours…", Work: []string{"Rendu d'un clip : 45 %"}, Alert: true, PageBusy: true})
	e.ServerState(shellstate.State{Status: "x", Work: []string{}})
	want := []string{
		`{"event":"server_state","status":"Synchro en cours…","work":["Rendu d'un clip : 45 %"],"alert":true,"page_busy":true}`,
		`{"event":"server_state","status":"x","work":[],"alert":false,"page_busy":false}`,
	}
	got := lignes(&buf)
	if len(got) != len(want) {
		t.Fatalf("%d lignes, attendu %d :\n%s", len(got), len(want), buf.String())
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("ligne %d = %s, attendu %s", i, got[i], want[i])
		}
	}
}

// La coquille reçoit l'état une première fois, puis à chaque changement seulement, dans la langue des réglages.
func TestServerStateLoop_PremiereFoisPuisChaqueChangement(t *testing.T) {
	facts := &mutableFacts{}
	store := &mutableSettings{cfg: settings.Defaults()}
	w := &recordingServerState{}
	ticks := make(chan time.Time)
	at := time.Date(2026, 12, 6, 15, 0, 0, 0, time.UTC)
	clock := func() time.Time { return at }
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { runServerStateLoop(ctx, facts, store, w, ticks, 0, clock); close(done) }()

	waitFor(t, func() bool { return len(w.all()) == 1 }, "l'écriture initiale")
	loc := i18n.Parse(settings.Defaults().Lang)
	if got := w.all()[0]; got.Status != i18n.Msg(loc, "shell_state.status.never", nil) || len(got.Work) != 0 || got.Alert || got.PageBusy {
		t.Fatalf("état initial = %+v", got)
	}

	ticks <- at // rien n'a changé : rien n'est écrit
	facts.set(shellstate.Facts{ClipRendering: true, ClipProgress: 0.5})
	ticks <- at
	waitFor(t, func() bool { return len(w.all()) == 2 }, "le rendu")
	if got := w.all()[1]; !got.PageBusy || len(got.Work) != 1 {
		t.Fatalf("pendant le rendu = %+v", got)
	}

	other := i18n.Default // une autre langue que celle des réglages par défaut
	if other == loc {
		other = i18n.Fallback
	}
	cfg := settings.Defaults()
	cfg.Lang = string(other)
	store.set(cfg, nil)
	ticks <- at
	waitFor(t, func() bool { return len(w.all()) == 3 }, "le changement de langue")
	if got := w.all()[2]; got.Work[0] != i18n.Msg(other, "shell_state.work.clip", i18n.Params{shellstate.ParamPercent: 50}) {
		t.Fatalf("langue des réglages non suivie : %+v", got)
	}

	store.set(nil, errors.New("fichier illisible")) // la langue précédente reste : rien ne change
	ticks <- at
	ticks <- at
	cancel()
	<-done
	if n := len(w.all()); n != 3 {
		t.Fatalf("%d écritures, attendu 3", n)
	}
}

// Les faits se relèvent de chaque source présente ; une source absente (profil, réglage) ne compte pas, une lecture des
// jetons en panne laisse « pas de reconnexion » et se journalise une fois par panne.
func TestShellFactSources_Releve(t *testing.T) {
	last := time.Date(2026, 12, 6, 14, 0, 0, 0, time.UTC)
	reauthErr := errors.New("dossier illisible")
	reauth := false
	src := &shellFactSources{
		syncRunning:   []func() bool{func() bool { return false }, func() bool { return true }},
		lastSyncAt:    func() time.Time { return last },
		reauthNeeded:  func() (bool, error) { return reauth, reauthErr },
		clipRendering: func() (bool, float64) { return true, 0.25 },
		replay3d:      func() int { return 2 },
	}
	got := src.Facts(context.Background())
	want := shellstate.Facts{SyncRunning: true, LastSyncAt: last, ClipRendering: true, ClipProgress: 0.25, Replay3DPending: 2}
	if got != want {
		t.Fatalf("faits = %+v, attendu %+v", got, want)
	}
	reauth, reauthErr = true, nil
	if !src.Facts(context.Background()).ReauthNeeded {
		t.Fatal("reconnexion nécessaire non relevée")
	}
	if got := (&shellFactSources{}).Facts(context.Background()); got != (shellstate.Facts{}) {
		t.Fatalf("sans aucune source : %+v", got)
	}
}

type fakeAllTokens struct {
	all map[string]*auth.UserTokens
	err error
}

func (f fakeAllTokens) LoadAll() (map[string]*auth.UserTokens, error) { return f.all, f.err }

// Un seul compte du poste marqué par l'échec définitif de son rafraîchissement suffit ; une lecture en panne est rendue.
func TestReauthReader(t *testing.T) {
	ok := map[string]*auth.UserTokens{"1": {OAuthRefreshToken: "rt"}, "2": nil}
	if needed, err := reauthReader(fakeAllTokens{all: ok})(); needed || err != nil {
		t.Fatalf("aucun compte marqué : %v %v", needed, err)
	}
	ok["3"] = &auth.UserTokens{ReauthRequired: true}
	if needed, err := reauthReader(fakeAllTokens{all: ok})(); !needed || err != nil {
		t.Fatalf("un compte marqué : %v %v", needed, err)
	}
	if _, err := reauthReader(fakeAllTokens{err: errors.New("x")})(); err == nil {
		t.Fatal("la panne de lecture doit être rendue")
	}
}
