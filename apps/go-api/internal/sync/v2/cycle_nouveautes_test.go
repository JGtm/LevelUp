// Package v2 — cycle_nouveautes_test.go : le cycle émet les nouveautés d'après synchronisation de chaque
// joueur dans la même portée de notifications que Prestige (plafond de trois, plus la ligne de synthèse),
// et rien pour un joueur en échec, une sortie anticipée ou une panique.
//
// Le service de notifications est le vrai (portée, plafond, synthèse) ; seul son stockage est en
// mémoire. Le runner d'après synchronisation et le hook Prestige reproduisent le contrat de production :
// ouverture de la portée à BeforeSync, fermeture par la fin (après les deltas sur un succès, seule sur
// un échec) ; Prestige ouvre sa portée imbriquée et émet depuis une goroutine, comme
// PrestigeBundle.RunPostSync.
package v2

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	gosync "sync"
	"testing"
	"time"

	"levelup/go-api/internal/notifications"
	"levelup/go-api/internal/observability"
	"levelup/go-api/internal/port"
)

// memNotifRepo : stockage en mémoire des notifications d'un joueur (vue « dernière ligne par id »).
type memNotifRepo struct {
	mu   gosync.Mutex
	rows []notifications.Notification
	read map[int64]bool
}

func newMemNotifRepo() *memNotifRepo { return &memNotifRepo{read: map[int64]bool{}} }

func (r *memNotifRepo) Insert(_ context.Context, n *notifications.Notification) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.rows = append(r.rows, *n)
	// Une nouveauté rangée par la portée s'insère déjà lue (ReadAt posé).
	if n.ReadAt != nil {
		r.read[n.ID] = true
	}
	return nil
}

func (r *memNotifRepo) List(_ context.Context, f notifications.ListFilter) (notifications.ListResult, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var items []notifications.Notification
	for i := len(r.rows) - 1; i >= 0; i-- {
		if f.Category == "" || r.rows[i].Category == f.Category {
			items = append(items, r.rows[i])
		}
	}
	return notifications.ListResult{Items: items}, nil
}

func (r *memNotifRepo) MarkRead(_ context.Context, ids []int64) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, id := range ids {
		r.read[id] = true
	}
	return len(ids), nil
}

func (r *memNotifRepo) UnreadCount(context.Context) (notifications.UnreadCount, error) {
	return notifications.UnreadCount{}, nil
}
func (r *memNotifRepo) MarkUnread(context.Context, int64) error { return nil }
func (r *memNotifRepo) MarkAllRead(context.Context, notifications.Category) (int, error) {
	return 0, nil
}
func (r *memNotifRepo) Delete(context.Context, int64) error                 { return nil }
func (r *memNotifRepo) CapAndSweep(context.Context, int) error              { return nil }
func (r *memNotifRepo) SweepStaleInfoRead(context.Context, time.Time) error { return nil }
func (r *memNotifRepo) GetPreferences(context.Context) ([]notifications.Preference, error) {
	return nil, nil
}
func (r *memNotifRepo) UpsertPreferences(context.Context, []notifications.Preference) error {
	return nil
}
func (r *memNotifRepo) IsCategoryEnabled(context.Context, notifications.Category) (bool, error) {
	return true, nil
}

// tally : lignes affichées (non lues, hors synthèse), lignes rangées (lues) et synthèses.
func (r *memNotifRepo) tally() (shown []notifications.Category, absorbed, digests int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, n := range r.rows {
		switch {
		case n.Category == notifications.CategorySyncDigest:
			digests++
		case r.read[n.ID]:
			absorbed++
		default:
			shown = append(shown, n.Category)
		}
	}
	return shown, absorbed, digests
}

func (r *memNotifRepo) count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.rows)
}

// nouveautesBench : un service de notifications par joueur, le runner d'après synchronisation et le
// hook Prestige, avec le journal ordonné de leurs appels.
type nouveautesBench struct {
	mu       gosync.Mutex
	events   []string
	repos    map[string]*memNotifRepo
	svcs     map[string]*notifications.Service
	prestige gosync.WaitGroup
	// prestigePanics : le hook Prestige panique (test de panique).
	prestigePanics bool
}

func newNouveautesBench(slugs ...string) *nouveautesBench {
	b := &nouveautesBench{repos: map[string]*memNotifRepo{}, svcs: map[string]*notifications.Service{}}
	for _, s := range slugs {
		b.repos[s] = newMemNotifRepo()
		b.svcs[s] = notifications.NewService(b.repos[s])
	}
	return b
}

func (b *nouveautesBench) log(e string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.events = append(b.events, e)
}

func (b *nouveautesBench) journal() []string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return append([]string(nil), b.events...)
}

func emitInput(c notifications.Category) notifications.EmitInput {
	return notifications.EmitInput{Category: c, TitleKey: "notif." + string(c) + ".title", Source: "post_sync"}
}

// BeforeSync : contrat de wire.postSyncRunnerAdapter (portée ouverte, fin qui la ferme toujours).
func (b *nouveautesBench) BeforeSync(ctx context.Context, slug string) port.PostSyncFinalizer {
	b.log("avant:" + slug)
	svc := b.svcs[slug]
	end := notifications.OpenSyncScope(ctx, svc, notifications.SyncScopeInfo{DigestRoute: "/parcours"})
	return func(fctx context.Context) {
		defer end(fctx)
		if port.SyncFailed(fctx) {
			b.log("fin-echec:" + slug)
			return
		}
		if port.DeltasDeferred(fctx) {
			b.log("fin-reportee:" + slug)
			return
		}
		for _, c := range []notifications.Category{
			notifications.CategoryCareerRank, notifications.CategorySkillTier,
			notifications.CategoryPersonalRecord, notifications.CategoryMedalFirstEarned,
		} {
			_ = svc.Emit(fctx, emitInput(c))
		}
		b.log("fin:" + slug)
	}
}

// prestigeHook : contrat de PrestigeBundle.RunPostSync (portée imbriquée, émission en goroutine).
func (b *nouveautesBench) prestigeHook(ctx context.Context, playerSlug, _ string) {
	b.log("prestige:" + playerSlug)
	if b.prestigePanics {
		panic("prestige en panne")
	}
	svc := b.svcs[playerSlug]
	end := notifications.OpenSyncScope(ctx, svc, notifications.SyncScopeInfo{DigestRoute: "/parcours"})
	b.prestige.Add(1)
	go func() {
		defer b.prestige.Done()
		defer end(context.Background())
		_ = svc.Emit(ctx, emitInput(notifications.CategoryPrestigeLevelGained))
		_ = svc.Emit(ctx, emitInput(notifications.CategoryArcCompleted))
	}()
}

// newNouveautesOrch : un cycle d'un match neuf par joueur, persistance journalisée.
func newNouveautesOrch(b *nouveautesBench, players []PlayerProfile, post *mockPostSyncRunner,
	persister *mockCyclePersister, provider *mockProvider) *CycleOrchestratorImpl {
	known := map[string]map[string]bool{}
	all := map[string][]string{}
	shared := map[string]map[string]any{}
	enr := map[string]map[string]any{}
	for i, p := range players {
		m := fmt.Sprintf("m%d", i)
		known[p.PlayerSlug] = map[string]bool{}
		all[p.PlayerSlug] = []string{m}
		shared[m] = map[string]any{"k": i}
		enr[p.PlayerSlug+"|"+m] = map[string]any{"a": i}
	}
	if provider == nil {
		provider = &mockProvider{}
	}
	provider.allMatches = all
	persister.hookBeforeReturn = func(context.Context, CycleBatch) { b.log("persistance") }
	return NewCycleOrchestrator(&mockLoader{known: known}, provider,
		&mockFetcher{perMatchData: shared}, &mockEnrichmentFetcher{dataFor: enr},
		persister, post, CycleConfig{}).
		WithPrestigeHook(b.prestigeHook).
		WithPostSyncDeltas(b)
}

func okPostSync(slugs ...string) *mockPostSyncRunner {
	res := map[string]PlayerPostSyncResult{}
	for _, s := range slugs {
		res[s] = PlayerPostSyncResult{}
	}
	return &mockPostSyncRunner{resultFor: res}
}

func assertJournal(t *testing.T, got, want []string) {
	t.Helper()
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("journal = %v, attendu %v", got, want)
	}
}

// Succès : quatre deltas et deux événements de Prestige, une seule portée → trois lignes affichées (les
// plus importantes : niveau de prestige, arc, rang de carrière), trois rangées, une synthèse.
func TestCycle_Nouveautes_SuccesTroisPlusSynthese(t *testing.T) {
	b := newNouveautesBench("alice")
	orch := newNouveautesOrch(b, mkPlayers("alice"), okPostSync("alice"), &mockCyclePersister{}, nil)
	if _, err := orch.Run(context.Background(), mkPlayers("alice")); err != nil {
		t.Fatalf("Run: %v", err)
	}
	b.prestige.Wait()

	assertJournal(t, b.journal(), []string{"avant:alice", "persistance", "prestige:alice", "fin:alice"})
	shown, absorbed, digests := b.repos["alice"].tally()
	want := []notifications.Category{
		notifications.CategoryCareerRank, notifications.CategoryArcCompleted, notifications.CategoryPrestigeLevelGained,
	}
	if fmt.Sprint(shown) != fmt.Sprint(want) || absorbed != 3 || digests != 1 {
		t.Fatalf("affichées %v, rangées %d, synthèses %d ; attendu %v, 3, 1", shown, absorbed, digests, want)
	}
}

// Échec du post-sync : la portée se ferme sans delta, Prestige ne tourne pas, rien n'est écrit.
func TestCycle_Nouveautes_EchecPostSyncRienNEstEmis(t *testing.T) {
	b := newNouveautesBench("alice")
	post := &mockPostSyncRunner{errorFor: map[string]error{"alice": errors.New("post-sync en panne")}}
	orch := newNouveautesOrch(b, mkPlayers("alice"), post, &mockCyclePersister{}, nil)
	if _, err := orch.Run(context.Background(), mkPlayers("alice")); err != nil {
		t.Fatalf("Run: %v", err)
	}
	b.prestige.Wait()
	assertJournal(t, b.journal(), []string{"avant:alice", "persistance", "fin-echec:alice"})
	if n := b.repos["alice"].count(); n != 0 {
		t.Fatalf("%d notification(s) écrite(s) après un échec, attendu 0", n)
	}
}

// Échec de la persistance : sortie anticipée du cycle, portée fermée en mode échec, rien n'est écrit.
func TestCycle_Nouveautes_EchecPersistanceRienNEstEmis(t *testing.T) {
	b := newNouveautesBench("alice")
	orch := newNouveautesOrch(b, mkPlayers("alice"), okPostSync("alice"),
		&mockCyclePersister{err: errors.New("disque plein")}, nil)
	if _, err := orch.Run(context.Background(), mkPlayers("alice")); err == nil {
		t.Fatal("Run devait échouer sur la persistance")
	}
	assertJournal(t, b.journal(), []string{"avant:alice", "persistance", "fin-echec:alice"})
	if n := b.repos["alice"].count(); n != 0 {
		t.Fatalf("%d notification(s) écrite(s) après un échec, attendu 0", n)
	}
}

// Découverte en échec pour un joueur : lui ne reçoit rien (ni deltas, ni Prestige), l'autre reçoit ses
// trois lignes et sa synthèse.
func TestCycle_Nouveautes_JoueurEnEchecRienLAutreRecoitTout(t *testing.T) {
	b := newNouveautesBench("alice", "bob")
	provider := &mockProvider{failFor: map[string]error{"alice": errors.New("historique illisible")}}
	orch := newNouveautesOrch(b, mkPlayers("alice", "bob"), okPostSync("alice", "bob"), &mockCyclePersister{}, provider)
	if _, err := orch.Run(context.Background(), mkPlayers("alice", "bob")); err != nil {
		t.Fatalf("Run: %v", err)
	}
	b.prestige.Wait()
	if n := b.repos["alice"].count(); n != 0 {
		t.Errorf("alice (en échec) : %d notification(s), attendu 0 ; journal %v", n, b.journal())
	}
	shown, absorbed, digests := b.repos["bob"].tally()
	if len(shown) != 3 || absorbed != 3 || digests != 1 {
		t.Errorf("bob : affichées %v, rangées %d, synthèses %d ; attendu 3, 3, 1", shown, absorbed, digests)
	}
	for _, e := range b.journal() {
		if e == "prestige:alice" || e == "fin:alice" {
			t.Errorf("alice en échec ne doit recevoir ni Prestige ni deltas : %v", b.journal())
		}
	}
}

// Panique pendant le cycle (hook Prestige) : la panique remonte, la portée du joueur est fermée en mode
// échec ; une émission ultérieure part donc tout de suite (aucune portée restée ouverte).
func TestCycle_Nouveautes_PaniqueFermeLaPortee(t *testing.T) {
	b := newNouveautesBench("alice")
	b.prestigePanics = true
	orch := newNouveautesOrch(b, mkPlayers("alice"), okPostSync("alice"), &mockCyclePersister{}, nil)
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("la panique du hook Prestige devait remonter")
			}
		}()
		_, _ = orch.Run(context.Background(), mkPlayers("alice"))
	}()
	assertJournal(t, b.journal(), []string{"avant:alice", "persistance", "prestige:alice", "fin-echec:alice"})
	if n := b.repos["alice"].count(); n != 0 {
		t.Fatalf("%d notification(s) écrite(s) après une panique, attendu 0", n)
	}
	_ = b.svcs["alice"].Emit(context.Background(), emitInput(notifications.CategoryCareerRank))
	if n := b.repos["alice"].count(); n != 1 {
		t.Fatalf("après la panique, une émission doit partir tout de suite (portée fermée) : %d ligne(s)", n)
	}
}

// Sans runner câblé, le cycle tourne comme avant.
func TestCycle_Nouveautes_SansRunner(t *testing.T) {
	orch := NewCycleOrchestrator(&mockLoader{known: map[string]map[string]bool{"alice": {}}},
		&mockProvider{allMatches: map[string][]string{"alice": {"m1"}}},
		&mockFetcher{perMatchData: map[string]map[string]any{"m1": {"k": 1}}},
		&mockEnrichmentFetcher{dataFor: map[string]map[string]any{"alice|m1": {"a": 1}}},
		&mockCyclePersister{}, okPostSync("alice"), CycleConfig{}).WithPostSyncDeltas(nil)
	if _, err := orch.Run(context.Background(), mkPlayers("alice")); err != nil {
		t.Fatalf("Run: %v", err)
	}
}

// TestStatutEchecUnSeulLitteral : le statut d'échec d'un joueur s'écrit outcomeFailed, jamais le
// littéral, dans le code du paquet (ses lecteurs et son écrivain restent d'accord).
func TestStatutEchecUnSeulLitteral(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range strings.Split(string(src), "\n") {
			if c := strings.Index(line, "//"); c >= 0 {
				line = line[:c] // commentaires exclus
			}
			if strings.Contains(line, `"failed"`) && !strings.Contains(line, "outcomeFailed =") {
				t.Errorf("%s:%d : littéral \"failed\", utiliser outcomeFailed", f, i+1)
			}
		}
	}
}

// Attente de la file expirée : le joueur dont des matchs sont encore en file a sa fin reportée (nouveautés
// gardées pour la synchronisation suivante, une fois les matchs en base), et il est journalisé et compté.
// Sa portée se ferme quand même : Prestige part. Le joueur sans match en file reçoit tout.
func TestCycle_Nouveautes_MatchsEnFileReportes(t *testing.T) {
	b := newNouveautesBench("alice", "bob")
	persister := &mockCyclePersister{}
	orch := newNouveautesOrch(b, mkPlayers("alice", "bob"), okPostSync("alice", "bob"), persister, nil)
	persister.hookBeforeReturn = func(_ context.Context, batch CycleBatch) {
		b.log("persistance")
		// m0 : le match d'alice (newNouveautesOrch) ; celui de bob est rangé.
		if _, ok := batch.Matches["m0"]; ok {
			persister.err = &DrainTimeoutError{Waited: time.Minute, Submitted: []string{"m0"}}
		}
	}
	before := observability.LoadCounterT("", counterDeltasDeferred)
	if _, err := orch.Run(context.Background(), mkPlayers("alice", "bob")); err != nil {
		t.Fatalf("Run: %v", err)
	}
	b.prestige.Wait()
	assertJournal(t, b.journal(), []string{"avant:alice", "avant:bob", "persistance",
		"prestige:alice", "prestige:bob", "fin-reportee:alice", "fin:bob"})
	if got := observability.LoadCounterT("", counterDeltasDeferred) - before; got != 1 {
		t.Fatalf("joueurs reportés = %d, attendu 1", got)
	}
	shown, _, _ := b.repos["alice"].tally()
	if fmt.Sprint(shown) != fmt.Sprint([]notifications.Category{
		notifications.CategoryArcCompleted, notifications.CategoryPrestigeLevelGained}) {
		t.Fatalf("alice : affichées %v, attendu les deux de Prestige seules", shown)
	}
	if got := b.repos["bob"].count(); got != 7 {
		t.Fatalf("bob : %d lignes, attendu 7 (3 affichées, 3 rangées, 1 synthèse)", got)
	}
}
