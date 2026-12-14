package prestige

import (
	"context"
	"sync"
	"testing"
	"time"
)

// sharedCreditRepo : un dépôt d'événements commun à deux services, sûr en accès concurrent. Une lecture
// d'événements d'un membre attend (au plus rendezvousWait) qu'une seconde lecture du même membre arrive :
// les deux évaluations ont alors lu « pas encore crédité » avant que l'une écrive.
type sharedCreditRepo struct {
	stubPrestigeRepo
	mu      sync.Mutex
	events  []PrestigeEvent
	waiting map[string]chan struct{}
}

const rendezvousWait = 400 * time.Millisecond

func (r *sharedCreditRepo) rendezvous(user string) {
	r.mu.Lock()
	ch, ok := r.waiting[user]
	if ok {
		delete(r.waiting, user)
		r.mu.Unlock()
		close(ch)
		return
	}
	ch = make(chan struct{})
	r.waiting[user] = ch
	r.mu.Unlock()
	select {
	case <-ch:
	case <-time.After(rendezvousWait):
	}
}

func (r *sharedCreditRepo) ListEvents(_ context.Context, userID, titleSlug string, _ time.Time) ([]PrestigeEvent, error) {
	r.rendezvous(userID)
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []PrestigeEvent
	for _, ev := range r.events {
		if ev.UserID == userID && ev.TitleSlug == titleSlug {
			out = append(out, ev)
		}
	}
	return out, nil
}

func (r *sharedCreditRepo) EmitEvent(_ context.Context, ev PrestigeEvent) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.events = append(r.events, ev)
	return nil
}

// EmitEventOnce : la vérification et l'écriture sont indivisibles, comme dans le dépôt DuckDB.
func (r *sharedCreditRepo) EmitEventOnce(_ context.Context, ev PrestigeEvent) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, e := range r.events {
		if e.UserID == ev.UserID && e.TitleSlug == ev.TitleSlug && e.SourceType == ev.SourceType && e.SourceID == ev.SourceID {
			return false, nil
		}
	}
	r.events = append(r.events, ev)
	return true, nil
}

// TestSquadCredit_TwoServiceInstancesCreditOnce : la synchronisation de chaque membre construit son propre
// service ; deux synchronisations simultanées sur la même base ne créditent qu'une fois chaque membre.
func TestSquadCredit_TwoServiceInstancesCreditOnce(t *testing.T) {
	svcA, _, _ := creditFixture(true) // alice et bob inscrits
	repo := &sharedCreditRepo{waiting: map[string]chan struct{}{}}
	svcA.deps.Prestige = repo
	svcB := &service{deps: svcA.deps, emitter: svcA.emitter}

	var wg sync.WaitGroup
	for _, run := range []struct {
		svc  *service
		user string
	}{{svcA, "alice"}, {svcB, "bob"}} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			evaluate(t, run.svc, run.user)
		}()
	}
	wg.Wait()

	perUser := map[string]int{}
	for _, ev := range repo.events {
		perUser[ev.UserID]++
	}
	for _, user := range []string{"alice", "bob"} {
		if perUser[user] != 1 {
			t.Errorf("%s : %d événements, want 1 (%+v)", user, perUser[user], perUser)
		}
	}
}
