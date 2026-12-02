package replay3d_test

// shared_test.go — l'éviction quand deux serveurs partagent un dossier des fichiers 3D : dernière ouverture commune,
// fenêtre de protection de quinze minutes, retrait refusé puis carte suivante, ménage des verrous orphelins. Les deux
// serveurs sont deux services, chacun avec son index, sur un même dossier temporaire et le vrai adaptateur du dossier
// commun (`scene3d.Shared`) ; seule la scène est simulée.

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/observability"
	"levelup/go-api/internal/scene3d"
	"levelup/go-api/internal/service/replay3d"
)

// sharedHarness est un serveur dont le service tient le dossier commun, avec le vrai adaptateur.
func sharedHarness(t *testing.T, dir string) *harness {
	t.Helper()
	h := newHarness(t)
	if dir != "" {
		h.b.dataDir, h.dir = dir, dir
	}
	h.folder = func(f *replay3d.FolderConfig) { f.Shared = scene3d.Shared{} }
	h.s = h.service()
	return h
}

// withPeer fait de h un serveur qui partage son dossier avec un second hôte : la présence des autres hôtes est vraie, et
// le nom du fichier de présence que le service passe (le sien, que l'adaptateur ne doit pas compter) est noté dans *own.
func withPeer(h *harness, own *string) {
	prev := h.folder
	h.folder = func(f *replay3d.FolderConfig) {
		if prev != nil {
			prev(f)
		}
		f.PeerPresence = func(_, ownFile string) (bool, error) {
			*own = ownFile
			return true, nil
		}
	}
	h.s = h.service()
}

// otherServerOpened date au fichier commun l'ouverture de la carte key par « l'autre serveur ».
func otherServerOpened(t *testing.T, dir, key string, at time.Time) {
	t.Helper()
	if err := (scene3d.Shared{}).TouchOpened(dir, key, at); err != nil {
		t.Fatal(err)
	}
}

func removedMaps(h *harness) []string {
	got := h.b.m.snapshot(func(m *sceneModel) []string { return m.removedMaps })
	slices.Sort(got)
	return got
}

// build construit le match m00 (sa carte, « built ») : c'est la construction qui déclenche l'éviction.
func build(t *testing.T, h *harness) {
	t.Helper()
	h.match("m00", t0)
	h.start()
	h.s.EnqueueAuto(context.Background(), "halo_infinite", "2533274800000001", []string{"m00"})
}

func builtUsage(h *harness, others ...string) {
	h.b.m.usage = domain.Replay3DUsage{Maps: []domain.Replay3DMapUsage{{MapKey: "built", Bytes: gib, MatchIDs: []string{"m00"}}}}
	for _, k := range others {
		h.b.m.usage.Maps = append(h.b.m.usage.Maps, domain.Replay3DMapUsage{MapKey: k, Bytes: gib, MatchIDs: []string{"match-" + k}})
	}
}

// L'ordre d'éviction lit les dates communes : la carte que l'autre serveur a ouverte en dernier reste, alors que
// l'index de ce serveur n'en sait rien (il rangerait les trois cartes par ordre de clé). La carte retirée perd sa date.
func TestEvictionOrdreParOuverturesCommunes(t *testing.T) {
	dir := t.TempDir()
	h := sharedHarness(t, dir)
	now := t0.Add(2 * time.Hour)
	h.setClock(now)
	h.cap.Store(3 * gib)
	builtUsage(h, "a", "b", "c")
	otherServerOpened(t, dir, "a", now.Add(-time.Hour))
	otherServerOpened(t, dir, "b", now.Add(-3*time.Hour))
	otherServerOpened(t, dir, "c", now.Add(-2*time.Hour))

	build(t, h)
	eventually(t, "une carte retirée", func() bool { return len(removedMaps(h)) == 1 })
	if got := removedMaps(h); !slices.Equal(got, []string{"b"}) {
		t.Errorf("cartes retirées = %v, attendu la plus anciennement ouverte par l'autre serveur", got)
	}
	dates, err := scene3d.Shared{}.OpenedAt(dir, []string{"a", "b", "c", "built"})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := dates["b"]; ok {
		t.Error("la carte retirée garde sa date d'ouverture commune")
	}
	if _, ok := dates["a"]; !ok {
		t.Error("la carte gardée perd sa date d'ouverture commune")
	}
	if got := dates["built"]; !got.Equal(now) {
		t.Errorf("la carte construite est datée %v, attendu l'instant de la construction %v", got, now)
	}
}

// Sans fichier commun, l'index de ce serveur fait foi.
func TestEvictionRepliSurLIndexSansFichierCommun(t *testing.T) {
	h := sharedHarness(t, "")
	now := t0.Add(10 * time.Hour)
	h.setClock(now)
	h.cap.Store(3 * gib)
	builtUsage(h, "a", "b", "c")
	ouvert := func(at time.Time) map[string]any {
		return map[string]any{"title_slug": "halo_infinite", "registered": true, "last_opened": at}
	}
	writeIndex(t, h.stateDir, map[string]any{
		"match-a": ouvert(t0.Add(5 * time.Hour)), "match-b": ouvert(t0.Add(time.Hour)), "match-c": ouvert(t0.Add(2 * time.Hour)),
	})
	h.s = h.service()

	build(t, h)
	eventually(t, "une carte retirée", func() bool { return len(removedMaps(h)) == 1 })
	if got := removedMaps(h); !slices.Equal(got, []string{"b"}) {
		t.Errorf("cartes retirées = %v, attendu la plus anciennement ouverte selon l'index", got)
	}
}

// Aucune carte ouverte depuis moins de quinze minutes n'est retirée, par quelque serveur que ce soit, même quand le
// plafond reste dépassé ; passé quinze minutes elle peut partir.
func TestEvictionFenetreDeQuinzeMinutes(t *testing.T) {
	dir := t.TempDir()
	h := sharedHarness(t, dir)
	var own string
	withPeer(h, &own)
	now := t0.Add(2 * time.Hour)
	h.setClock(now)
	h.cap.Store(gib)
	builtUsage(h, "x", "y", "z")
	otherServerOpened(t, dir, "x", now.Add(-5*time.Minute))  // ouverte à l'instant par l'autre serveur
	otherServerOpened(t, dir, "z", now.Add(-20*time.Minute)) // sortie de la fenêtre

	build(t, h)
	eventually(t, "deux cartes retirées", func() bool { return len(removedMaps(h)) == 2 })
	time.Sleep(50 * time.Millisecond)
	if got := removedMaps(h); !slices.Equal(got, []string{"y", "z"}) {
		t.Errorf("cartes retirées = %v : x, ouverte il y a 5 minutes, reste malgré le dépassement", got)
	}
	if st, _ := h.s.DesktopState(context.Background()); st.OverCapBytes != gib {
		t.Errorf("dépassement = %d, attendu 1 Go (la carte construite et la carte protégée restent, 2 Go pour un plafond de 1 Go)", st.OverCapBytes)
	}
	if own != fakePresenceFile {
		t.Errorf("le service doit passer le nom de la présence de son propre hôte : %q", own)
	}
}

// Le refus de la scène (un autre processus construit la carte) est compté et la carte suivante essayée ; le plafond
// se tient avec les autres cartes, et la carte refusée reste.
func TestEvictionRefusEstCompteEtLaCarteSuivanteEstEssayee(t *testing.T) {
	dir := t.TempDir()
	h := sharedHarness(t, dir)
	now := t0.Add(5 * time.Hour)
	h.setClock(now)
	h.cap.Store(2 * gib)
	builtUsage(h, "a", "b", "c")
	otherServerOpened(t, dir, "a", now.Add(-4*time.Hour))
	otherServerOpened(t, dir, "b", now.Add(-3*time.Hour))
	otherServerOpened(t, dir, "c", now.Add(-2*time.Hour))
	h.b.m.removeErrs = map[string]error{"a": domain.ErrReplay3DBuilding}
	before := observability.LoadCounter(replay3d.MetricEvictRefused)

	build(t, h)
	eventually(t, "deux cartes retirées", func() bool { return len(removedMaps(h)) == 2 })
	if got := removedMaps(h); !slices.Equal(got, []string{"b", "c"}) {
		t.Errorf("cartes retirées = %v : « a » refusée, « b » puis « c » prennent le relais", got)
	}
	if got := observability.LoadCounter(replay3d.MetricEvictRefused) - before; got != 1 {
		t.Errorf("refus comptés = %d, attendu 1", got)
	}
	eventually(t, "prêt", func() bool { return h.state("m00").Standard.State == domain.Replay3DBuildReady })
}

// Quand la scène refuse tout, l'éviction s'arrête : chaque carte est essayée une fois, jamais en boucle, et le match
// construit reste prêt.
func TestEvictionToutRefuseNeBoucleJamais(t *testing.T) {
	dir := t.TempDir()
	h := sharedHarness(t, dir)
	now := t0.Add(5 * time.Hour)
	h.setClock(now)
	h.cap.Store(gib)
	builtUsage(h, "a", "b", "c")
	h.b.m.removeErr = domain.ErrReplay3DBuilding
	before := observability.LoadCounter(replay3d.MetricEvictRefused)

	build(t, h)
	eventually(t, "trois refus", func() bool {
		return observability.LoadCounter(replay3d.MetricEvictRefused)-before >= 3
	})
	time.Sleep(100 * time.Millisecond)
	if got := observability.LoadCounter(replay3d.MetricEvictRefused) - before; got != 3 {
		t.Errorf("refus comptés = %d, attendu 3 : une tentative par carte", got)
	}
	if got := removedMaps(h); len(got) != 0 {
		t.Errorf("cartes retirées malgré les refus : %v", got)
	}
	eventually(t, "prêt", func() bool { return h.state("m00").Standard.State == domain.Replay3DBuildReady })
}

// Ouvrir un rejeu (déjà prêt) date sa carte au fichier commun, que l'autre serveur lit ; l'ouverture suivante, dans la
// minute, ne réécrit pas le fichier.
func TestOuvertureDateLaCarteAuFichierCommun(t *testing.T) {
	dir := t.TempDir()
	h := sharedHarness(t, dir)
	now := t0.Add(time.Hour)
	h.setClock(now)
	h.match("m00", t0)
	builtUsage(h)
	h.b.m.setStatus("m00", domain.Replay3DQualityStandard, domain.Replay3DBuildStatus{State: domain.Replay3DBuildReady, Progress: 1})
	h.start()

	if _, err := h.s.Prepare(context.Background(), h.ref("m00"), domain.Replay3DQualityStandard); err != nil {
		t.Fatal(err)
	}
	dates, err := scene3d.Shared{}.OpenedAt(dir, []string{"built"})
	if err != nil || !dates["built"].Equal(now) {
		t.Fatalf("date commune = %v, %v ; attendu %v", dates["built"], err, now)
	}
	h.setClock(now.Add(30 * time.Second))
	if _, err := h.s.Prepare(context.Background(), h.ref("m00"), domain.Replay3DQualityStandard); err != nil {
		t.Fatal(err)
	}
	if dates, _ := (scene3d.Shared{}).OpenedAt(dir, []string{"built"}); !dates["built"].Equal(now) {
		t.Errorf("la date est réécrite avant la minute : %v", dates["built"])
	}
	h.setClock(now.Add(2 * time.Minute))
	if _, err := h.s.Prepare(context.Background(), h.ref("m00"), domain.Replay3DQualityStandard); err != nil {
		t.Fatal(err)
	}
	if dates, _ := (scene3d.Shared{}).OpenedAt(dir, []string{"built"}); !dates["built"].Equal(now.Add(2 * time.Minute)) {
		t.Errorf("la date n'est pas rafraîchie après la minute : %v", dates["built"])
	}
}

// Deux serveurs : l'ouverture par l'un protège la carte contre l'éviction de l'autre.
func TestOuvertureParUnServeurProtegeLaCarteContreLAutre(t *testing.T) {
	dir := t.TempDir()
	now := t0.Add(2 * time.Hour)

	opener := sharedHarness(t, dir)
	opener.setClock(now)
	opener.match("mx", t0)
	opener.b.m.usage = domain.Replay3DUsage{Maps: []domain.Replay3DMapUsage{{MapKey: "ouverte-ailleurs", Bytes: gib, MatchIDs: []string{"mx"}}}}
	opener.b.m.setStatus("mx", domain.Replay3DQualityStandard, domain.Replay3DBuildStatus{State: domain.Replay3DBuildReady, Progress: 1})
	opener.start()
	if _, err := opener.s.Prepare(context.Background(), opener.ref("mx"), domain.Replay3DQualityStandard); err != nil {
		t.Fatal(err)
	}

	evictor := sharedHarness(t, dir)
	var own string
	withPeer(evictor, &own)
	evictor.setClock(now.Add(10 * time.Minute)) // dix minutes plus tard : dans la fenêtre
	evictor.cap.Store(gib)
	builtUsage(evictor, "ouverte-ailleurs", "autre")
	build(t, evictor)
	eventually(t, "carte retirée", func() bool { return len(removedMaps(evictor)) == 1 })
	time.Sleep(50 * time.Millisecond)
	if got := removedMaps(evictor); !slices.Equal(got, []string{"autre"}) {
		t.Errorf("cartes retirées = %v : celle qu'un autre serveur vient d'ouvrir reste", got)
	}
}

func gateLocks(t *testing.T, dir, readable string) []string {
	t.Helper()
	got, err := filepath.Glob(filepath.Join(dir, ".verrous", "build-"+readable+"-*.lock"))
	if err != nil {
		t.Fatal(err)
	}
	return got
}

// À chaque éviction, les fichiers de verrou de construction dont la carte ou le match n'existe plus et que personne ne
// tient sont supprimés ; un verrou tenu, ceux des cartes présentes, la présence et le tampon de format restent.
func TestEvictionPurgeLesVerrousOrphelins(t *testing.T) {
	dir := t.TempDir()
	h := sharedHarness(t, dir)
	h.cap.Store(20 * gib)
	builtUsage(h)
	gate, err := scene3d.NewGate(dir)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	for _, key := range []string{"built", "variant:m00", "carte-disparue", "variant:match-disparu"} {
		release, err := gate.Acquire(ctx, key)
		if err != nil {
			t.Fatal(err)
		}
		release()
	}
	held, err := gate.Acquire(ctx, "orpheline-tenue")
	if err != nil {
		t.Fatal(err)
	}
	defer held()
	if _, err := scene3d.RaiseFormat(ctx, dir, domain.Replay3DFormat{Build: 7, Variant: 3}); err != nil {
		t.Fatal(err)
	}

	build(t, h)
	eventually(t, "verrous orphelins supprimés", func() bool {
		return len(gateLocks(t, dir, "carte-disparue")) == 0 && len(gateLocks(t, dir, "variant_match-disparu")) == 0
	})
	for _, readable := range []string{"built", "variant_m00", "orpheline-tenue"} {
		if len(gateLocks(t, dir, readable)) != 1 {
			t.Errorf("le verrou %q devait rester", readable)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, ".verrous", "format.lock")); err != nil {
		t.Errorf("le verrou du tampon de format a disparu : %v", err)
	}
	if _, found, err := scene3d.ReadFormat(dir); err != nil || !found {
		t.Errorf("le tampon de format a disparu : %v", err)
	}
	other, err := scene3d.NewGate(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := other.TryAcquire("orpheline-tenue"); ok {
		t.Error("le verrou tenu a été pris par un autre")
	}
}

// Une carte affichée est redatée toutes les dix minutes même quand la file ne s'arrête jamais : pendant une préparation
// qui dure (ici sans fin), l'autre serveur ne voit pas la carte sortir de sa fenêtre de protection.
func TestOuvertureRedateeMemeQuandLaFileTravaille(t *testing.T) {
	dir := t.TempDir()
	h := sharedHarness(t, dir)
	now := t0.Add(time.Hour)
	h.setClock(now)
	h.match("m00", t0)
	h.match("mx", t0)
	h.b.m.usage = domain.Replay3DUsage{Maps: []domain.Replay3DMapUsage{
		{MapKey: "built", Bytes: gib, MatchIDs: []string{"m00"}},
		{MapKey: "affichee", Bytes: gib, MatchIDs: []string{"mx"}},
	}}
	h.b.m.setStatus("mx", domain.Replay3DQualityStandard, domain.Replay3DBuildStatus{State: domain.Replay3DBuildReady, Progress: 1})
	h.b.m.prepare = func(string, string) domain.Replay3DBuildStatus {
		return domain.Replay3DBuildStatus{State: domain.Replay3DBuildBuilding, Progress: 0.1}
	}
	h.start()

	if _, err := h.s.Prepare(context.Background(), h.ref("mx"), domain.Replay3DQualityStandard); err != nil {
		t.Fatal(err)
	}
	h.s.EnqueueAuto(context.Background(), "halo_infinite", "2533274800000001", []string{"m00"})
	eventually(t, "préparation en cours", func() bool {
		return slices.Contains(h.b.m.snapshot(func(m *sceneModel) []string { return m.prepared }), "m00/standard")
	})

	later := now.Add(11 * time.Minute)
	h.setClock(later)
	eventually(t, "carte affichée redatée pendant la préparation", func() bool {
		dates, err := scene3d.Shared{}.OpenedAt(dir, []string{"affichee"})
		return err == nil && dates["affichee"].Equal(later)
	})
}

// Un serveur seul sur son dossier (aucun autre hôte n'y tient de présence) ne s'impose aucune fenêtre : une carte
// ouverte il y a cinq minutes se retire comme avant, le plafond se tient.
func TestEvictionServeurSeulSansFenetre(t *testing.T) {
	dir := t.TempDir()
	h := sharedHarness(t, dir)
	now := t0.Add(2 * time.Hour)
	h.setClock(now)
	h.cap.Store(gib)
	builtUsage(h, "x", "y", "z")
	otherServerOpened(t, dir, "x", now.Add(-5*time.Minute))

	build(t, h)
	eventually(t, "trois cartes retirées", func() bool { return len(removedMaps(h)) == 3 })
	if got := removedMaps(h); !slices.Equal(got, []string{"x", "y", "z"}) {
		t.Errorf("cartes retirées = %v : sans autre serveur, la carte ouverte il y a 5 minutes part aussi", got)
	}
	if st, _ := h.s.DesktopState(context.Background()); st.OverCapBytes != 0 {
		t.Errorf("dépassement = %d, attendu 0 : le plafond se tient comme avant", st.OverCapBytes)
	}
}

// « Libérer l'espace » sans précision, serveur seul : la carte ouverte il y a cinq minutes se retire si la place le
// demande.
func TestPurgeServeurSeulSansFenetre(t *testing.T) {
	dir := t.TempDir()
	h := sharedHarness(t, dir)
	now := t0.Add(2 * time.Hour)
	h.setClock(now)
	h.free.Store(10 * gib)
	h.b.m.usage = domain.Replay3DUsage{Maps: []domain.Replay3DMapUsage{{MapKey: "a", Bytes: gib, MatchIDs: []string{"ma"}}}}
	h.b.m.onRemove = func(freed int64) { h.free.Add(freed) }
	otherServerOpened(t, dir, "a", now.Add(-5*time.Minute))
	h.start()

	if _, err := h.s.Purge(context.Background(), domain.Replay3DPurgeRequest{}); err != nil {
		t.Fatal(err)
	}
	if got := removedMaps(h); !slices.Equal(got, []string{"a"}) {
		t.Errorf("cartes retirées = %v, attendu la carte ouverte il y a 5 minutes", got)
	}
}

// Une présence qu'on ne sait pas lire se tient pour un autre hôte : la carte ouverte il y a cinq minutes reste.
func TestEvictionPresenceIllisibleGardeLaFenetre(t *testing.T) {
	dir := t.TempDir()
	h := sharedHarness(t, dir)
	prev := h.folder
	h.folder = func(f *replay3d.FolderConfig) {
		prev(f)
		f.PeerPresence = func(string, string) (bool, error) { return false, errors.New("verrou illisible") }
	}
	h.s = h.service()
	now := t0.Add(2 * time.Hour)
	h.setClock(now)
	h.cap.Store(gib)
	builtUsage(h, "x", "y")
	otherServerOpened(t, dir, "x", now.Add(-5*time.Minute))

	build(t, h)
	eventually(t, "une carte retirée", func() bool { return len(removedMaps(h)) == 1 })
	time.Sleep(50 * time.Millisecond)
	if got := removedMaps(h); !slices.Equal(got, []string{"y"}) {
		t.Errorf("cartes retirées = %v : x reste, la présence des autres hôtes est inconnue", got)
	}
}
