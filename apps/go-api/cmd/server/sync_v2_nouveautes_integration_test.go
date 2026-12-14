//go:build integration

// sync_v2_nouveautes_integration_test.go : le cycle de synchronisation automatique (orchestrateur V2 de
// production) déclenche les nouveautés d'après synchronisation (deltas, progression, coach) : l'état
// d'avant est pris avant la persistance, la fin tourne après le post-sync et après le hook Prestige,
// une fois par joueur et par cycle.
package main

import (
	"context"
	"sync"
	"testing"

	"levelup/go-api/internal/api/wire"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/migration"
	"levelup/go-api/internal/notifications"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/progression/milestones"
)

// nouveautesSpy est un port.PostSyncRunner qui journalise ses appels et ce que la base partagée
// contient à chaque instant.
type nouveautesSpy struct {
	mu     sync.Mutex
	events []string
	// registered : présence du match neuf dans le registre partagé, lue à l'ouverture puis à la fin.
	registered func() bool
	seenBefore []bool
	seenAfter  []bool
}

// seen lit la présence du match neuf (faux tant que le second cycle ne l'a pas désignée).
func (s *nouveautesSpy) seen() bool {
	if s.registered == nil {
		return false
	}
	return s.registered()
}

func (s *nouveautesSpy) log(e string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.events = append(s.events, e)
}

func (s *nouveautesSpy) BeforeSync(_ context.Context, slug string) port.PostSyncFinalizer {
	s.log("avant:" + slug)
	s.mu.Lock()
	s.seenBefore = append(s.seenBefore, s.seen())
	s.mu.Unlock()
	return func(ctx context.Context) {
		if port.SyncFailed(ctx) {
			s.log("fin-echec:" + slug)
			return
		}
		s.mu.Lock()
		s.seenAfter = append(s.seenAfter, s.seen())
		s.mu.Unlock()
		s.log("fin:" + slug)
	}
}

func (s *nouveautesSpy) snapshot() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.events...)
}

// TestSyncV2_CycleDeProduction_DeclencheLesNouveautes : sans ce câblage, le cycle V2 n'appelle jamais
// le runner d'après synchronisation (zéro delta, zéro progression, zéro conseil du coach).
func TestSyncV2_CycleDeProduction_DeclencheLesNouveautes(t *testing.T) {
	spy := &nouveautesSpy{}
	var prestigeMu sync.Mutex
	var prestige []string
	e := newConvergenceEnv(t, 3, func(d *SyncV2WiringDeps) {
		d.PostSyncRunner = spy
		d.PrestigeHook = func(_ context.Context, playerSlug, _ string) {
			prestigeMu.Lock()
			prestige = append(prestige, playerSlug)
			prestigeMu.Unlock()
			spy.log("prestige:" + playerSlug)
		}
	})
	// Premier cycle : l'historique entre ; puis un match neuf, vu par le delta du second cycle.
	e.cycle()
	fresh := e.fake.addOnTop(1)[0]
	spy.mu.Lock()
	spy.events, spy.seenBefore, spy.seenAfter = nil, nil, nil
	spy.registered = func() bool { return e.registryIDs()[fresh] }
	spy.mu.Unlock()

	out, _ := e.cycle()
	if out.Status != "ok" || out.MatchesInserted != 1 {
		t.Fatalf("cycle : issue %+v, attendu ok avec 1 match inséré", out)
	}
	want := []string{"avant:" + convergenceGamertag, "prestige:" + convergenceGamertag, "fin:" + convergenceGamertag}
	got := spy.snapshot()
	if len(got) != len(want) {
		t.Fatalf("appels du runner d'après synchronisation = %v, attendu %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("appels du runner d'après synchronisation = %v, attendu %v", got, want)
		}
	}
	if len(spy.seenBefore) != 1 || spy.seenBefore[0] {
		t.Errorf("l'état d'avant doit être pris avant la persistance du match neuf (vu : %v)", spy.seenBefore)
	}
	if len(spy.seenAfter) != 1 || !spy.seenAfter[0] {
		t.Errorf("la fin doit voir le match neuf persisté (vu : %v)", spy.seenAfter)
	}
}

// deferNext rend en mode report la fin du prochain cycle quand il est armé, comme le cycle le fait quand
// des matchs du joueur sont encore dans la file d'écriture ; les autres cycles sont ordinaires.
type deferNext struct {
	inner port.PostSyncRunner
	armed bool
}

func (d *deferNext) BeforeSync(ctx context.Context, slug string) port.PostSyncFinalizer {
	fin := d.inner.BeforeSync(ctx, slug)
	if fin == nil || !d.armed {
		return fin
	}
	d.armed = false
	return func(fctx context.Context) { fin(port.WithDeltasDeferred(fctx)) }
}

// TestSyncV2_CycleDeProduction_RunnerReelEcritEtReporteLesNouveautes : le runner de production (registre,
// portée, progression, dépôt de shared_social sous son bail) tourne dans le cycle V2 sans blocage et range
// la nouveauté du joueur ; un cycle sans match neuf n'ajoute rien ; un cycle reporté (matchs encore en
// file) n'annonce rien, et le cycle suivant annonce ses nouveautés.
//
// Un seul scénario dans un seul environnement : le service de notifications est mis en cache par xuid pour
// la vie du process (registry_notifications.go), un second environnement au même xuid hériterait du service
// lié à la base du premier.
func TestSyncV2_CycleDeProduction_RunnerReelEcritEtReporteLesNouveautes(t *testing.T) {
	var reg *wire.ServiceRegistry
	runner := &deferNext{}
	e := newConvergenceEnv(t, 3, func(d *SyncV2WiringDeps) {
		// Deux jalons : l'un franchi par l'historique (3 matchs), l'autre par le match du cycle reporté.
		for _, m := range []struct {
			id        string
			threshold float64
		}{{"test.matches.2", 2}, {"test.matches.4", 4}} {
			entry := milestones.CatalogEntry{ID: m.id, TitleSlug: d.TitleSlug, Metric: "matches_played",
				Threshold: m.threshold, Title: i18n.Text{i18n.Default: m.id}}
			if err := migration.UpsertMilestoneCatalogEntry(context.Background(), d.MetaDB, entry); err != nil {
				t.Fatalf("jalon de test: %v", err)
			}
		}
		reg = wire.NewServiceRegistry(d.Cfg, nil)
		runner.inner = wire.NewPostSyncRunner(reg)
		d.PostSyncRunner = runner
	})
	list := func() []notifications.Notification {
		svc, err := reg.Notifications(e.ctx, convergenceGamertag)
		if err != nil {
			t.Fatalf("service de notifications: %v", err)
		}
		lr, err := svc.List(e.ctx, notifications.ListFilter{Limit: 100})
		if err != nil {
			t.Fatalf("liste des notifications: %v", err)
		}
		return lr.Items
	}
	unlocked := func() int {
		n := 0
		for _, it := range list() {
			if it.Category == notifications.CategoryMilestoneUnlocked {
				n++
			}
		}
		return n
	}

	if out, _ := e.cycle(); out.Status != "ok" || out.MatchesInserted != 3 {
		t.Fatalf("premier cycle : issue %+v", out)
	}
	first := list()
	if got := unlocked(); got != 1 {
		t.Fatalf("premier cycle : %d jalon(s) annoncé(s), attendu 1 ; notifications %v", got, categoriesOfNotifs(first))
	}
	if out, _ := e.cycle(); out.Status != "ok" {
		t.Fatalf("second cycle : issue %+v", out)
	}
	if second := list(); len(second) != len(first) {
		t.Fatalf("second cycle sans match neuf : %d notification(s) au lieu de %d (%v)",
			len(second), len(first), categoriesOfNotifs(second))
	}

	e.fake.addOnTop(1)
	runner.armed = true
	if out, _ := e.cycle(); out.Status != "ok" || out.MatchesInserted != 1 {
		t.Fatalf("cycle reporté : issue %+v", out)
	}
	if got := unlocked(); got != 1 {
		t.Fatalf("cycle reporté : %d jalon(s) annoncé(s), attendu 1 (rien de neuf)", got)
	}
	if out, _ := e.cycle(); out.Status != "ok" {
		t.Fatalf("cycle suivant : issue %+v", out)
	}
	if got := unlocked(); got != 2 {
		t.Fatalf("cycle suivant : %d jalon(s) annoncé(s), attendu 2 (le jalon du cycle reporté)", got)
	}
}

func categoriesOfNotifs(ns []notifications.Notification) []notifications.Category {
	out := make([]notifications.Category, 0, len(ns))
	for _, n := range ns {
		out = append(out, n.Category)
	}
	return out
}
