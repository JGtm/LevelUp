package replay3d_test

// prep_same_map_test.go — la préparation de fond des autres matchs d'une carte déjà construite : déclencheur,
// réglage, priorité, rattrapage unique, borne, exclusions, place.

import (
	"context"
	"encoding/json"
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
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/service/replay3d"
)

const xuidSuivi = "2533274800000001"

// fakeSameMap est la lecture simulée du registre : la carte de chaque match et les matchs de chaque carte.
type fakeSameMap struct {
	mu       sync.Mutex
	mapOf    map[string]string
	onMap    map[string][]port.Replay3DMapMatch
	idsCalls int
	err      error
}

func newFakeSameMap() *fakeSameMap {
	return &fakeSameMap{mapOf: map[string]string{}, onMap: map[string][]port.Replay3DMapMatch{}}
}

// add déclare un match de la carte mapID, le plus récent en dernier de la liste déclarée (la lecture les rend du plus
// récent au plus ancien).
func (f *fakeSameMap) add(mapID, id string, ended time.Time) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.mapOf[id] = mapID
	f.onMap[mapID] = append(f.onMap[mapID], port.Replay3DMapMatch{MatchID: id, XUID: xuidSuivi, EndedAt: ended})
	slices.SortStableFunc(f.onMap[mapID], func(a, b port.Replay3DMapMatch) int { return b.EndedAt.Compare(a.EndedAt) })
}

func (f *fakeSameMap) MapIDs(_ context.Context, _ string, ids []string) (map[string]string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.idsCalls++
	if f.err != nil {
		return nil, f.err
	}
	out := map[string]string{}
	for _, id := range ids {
		if m, ok := f.mapOf[id]; ok {
			out[id] = m
		}
	}
	return out, nil
}

func (f *fakeSameMap) MatchesOnMap(_ context.Context, _, mapID string, _ time.Time) ([]port.Replay3DMapMatch, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return nil, f.err
	}
	return slices.Clone(f.onMap[mapID]), nil
}

func (f *fakeSameMap) mapIDsCalls() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.idsCalls
}

// sameMapHarness assemble un banc où le réglage est actif, avec la carte « A » : id -> fin du match.
func sameMapHarness(t *testing.T, src *fakeSameMap) *harness {
	t.Helper()
	h := newHarness(t, func(c *replay3d.PrepConfig) { c.SameMap = src })
	h.b.settings.SameMapAuto = true
	return h
}

// onMap déclare un match au registre (il se lit, son rejeu 2D est rangé) ET à la lecture des cartes.
func (h *harness) onMap(src *fakeSameMap, mapID, id string, ended time.Time) {
	h.match(id, ended)
	h.infoMu.Lock()
	info := h.infos[id]
	info.MapID = mapID
	h.infos[id] = info
	h.infoMu.Unlock()
	src.add(mapID, id, ended)
}

// seedIndex pose l'index du serveur avant l'ouverture : chaque match avec l'état noté en Standard. Les prêts sont aussi
// déclarés à la mesure du dossier, sans quoi l'ouverture les remet à « non prêt ».
func (h *harness) seedIndex(states map[string]string) {
	h.t.Helper()
	matches := map[string]any{}
	var ready []string
	for id, st := range states {
		matches[id] = map[string]any{"title_slug": "halo_infinite", "registered": st == "ready", "registered_rev": replay3d.RegistrationRev, "standard": map[string]any{"state": st}, "high": map[string]any{}}
		if st == "ready" {
			ready = append(ready, id)
		}
	}
	raw, err := json.Marshal(map[string]any{"version": 1, "matches": matches})
	if err != nil {
		h.t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(h.stateDir, replay3d.IndexFileName), raw, 0o644); err != nil {
		h.t.Fatal(err)
	}
	if len(ready) > 0 {
		h.sceneHolds(ready...)
	}
}

func (h *harness) queueLength() int {
	h.t.Helper()
	st, err := h.s.DesktopState(context.Background())
	if err != nil {
		h.t.Fatal(err)
	}
	return st.QueueLength
}

func (h *harness) isReady(id string) bool {
	return h.state(id).Standard.State == domain.Replay3DBuildReady
}

func registeredIDs(h *harness) []string {
	var out []string
	for _, r := range h.registered() {
		out = append(out, strings.SplitN(r, "@", 2)[0])
	}
	return out
}

// Quand un match vient d'être prêt en Standard, les autres matchs de sa carte se préparent seuls, le plus récent
// d'abord ; ceux d'une autre carte ne bougent pas. La file écrit l'origine de fond.
func TestSameMap_UnMatchPretPrepareLesAutresDeSaCarte(t *testing.T) {
	src := newFakeSameMap()
	h := sameMapHarness(t, src)
	h.onMap(src, "A", "m00", t0.Add(3*time.Hour))
	h.onMap(src, "A", "m01", t0.Add(2*time.Hour))
	h.onMap(src, "A", "m02", t0.Add(time.Hour))
	h.onMap(src, "B", "b00", t0.Add(5*time.Hour))
	h.start()

	h.s.EnqueueAuto(context.Background(), "halo_infinite", xuidSuivi, []string{"m00"})

	eventually(t, "les trois matchs de la carte A prêts", func() bool { return h.isReady("m01") && h.isReady("m02") })
	if got := registeredIDs(h); !slices.Equal(got, []string{"m00", "m01", "m02"}) {
		t.Errorf("enregistrements = %v, attendu m00 puis ses voisins du plus récent au plus ancien", got)
	}
	if h.state("b00").Standard.State != domain.Replay3DBuildAbsent {
		t.Errorf("un match d'une autre carte ne se prépare pas : %+v", h.state("b00").Standard)
	}
	if h.state("m01").High.State != domain.Replay3DBuildAbsent {
		t.Errorf("la haute définition ne se prépare jamais de fond : %+v", h.state("m01").High)
	}
}

// Le réglage coupé : un match prêt ne range rien.
func TestSameMap_ReglageCoupeRienNeSeRange(t *testing.T) {
	src := newFakeSameMap()
	h := sameMapHarness(t, src)
	h.b.settings.SameMapAuto = false
	h.onMap(src, "A", "m00", t0.Add(2*time.Hour))
	h.onMap(src, "A", "m01", t0.Add(time.Hour))
	h.start()

	h.s.EnqueueAuto(context.Background(), "halo_infinite", xuidSuivi, []string{"m00"})
	eventually(t, "m00 prêt", func() bool { return h.isReady("m00") })
	time.Sleep(80 * time.Millisecond)

	if got := registeredIDs(h); !slices.Equal(got, []string{"m00"}) {
		t.Errorf("enregistrements = %v : réglage coupé, seul m00 se prépare", got)
	}
	if n := h.queueLength(); n != 0 {
		t.Errorf("file = %d, attendu vide", n)
	}
}

// Sans la lecture du registre câblée (titre sans ce port), la préparation de fond est désarmée, sans erreur.
func TestSameMap_SansLectureDuRegistreDesarmee(t *testing.T) {
	h := newHarness(t)
	h.b.settings.SameMapAuto = true
	h.match("m00", t0)
	h.start()
	h.s.EnqueueAuto(context.Background(), "halo_infinite", xuidSuivi, []string{"m00"})
	eventually(t, "m00 prêt", func() bool { return h.isReady("m00") })
	if n := h.queueLength(); n != 0 {
		t.Errorf("file = %d", n)
	}
}

// Priorité : une demande du joueur, puis les matchs que la synchronisation vient d'enregistrer, puis le fond. La file
// attend la fin de la partie ; un match de fond en attente que la synchronisation apporte à son tour passe devant le fond.
func TestSameMap_LeFondPasseApresLeJoueurEtLaSynchronisation(t *testing.T) {
	src := newFakeSameMap()
	h := sameMapHarness(t, src)
	h.onMap(src, "A", "m00", t0.Add(10*time.Hour)) // prêt (index)
	h.onMap(src, "A", "m01", t0.Add(4*time.Hour))
	h.onMap(src, "A", "m02", t0.Add(3*time.Hour))
	h.onMap(src, "A", "m03", t0.Add(2*time.Hour))
	h.match("sync-ancien", t0) // un match de synchronisation plus ancien que tout le fond
	h.seedIndex(map[string]string{"m00": "ready"})
	h.game.Store(true)
	h.start()
	eventually(t, "trois matchs de fond en file", func() bool { return h.queueLength() == 3 })

	h.s.EnqueueAuto(context.Background(), "halo_infinite", xuidSuivi, []string{"sync-ancien", "m03"}) // m03 : déjà en fond, il devient automatique
	if _, err := h.s.Prepare(context.Background(), h.ref("m02"), domain.Replay3DQualityStandard); err != nil {
		t.Fatal(err)
	}
	h.game.Store(false)

	eventually(t, "tout est prêt", func() bool {
		return h.isReady("m01") && h.isReady("m02") && h.isReady("m03") && h.isReady("sync-ancien")
	})
	want := []string{"m02", "m03", "sync-ancien", "m01"}
	if got := registeredIDs(h); !slices.Equal(got, want) {
		t.Errorf("ordre = %v, attendu %v : demande du joueur, synchronisation (m03 promu, plus récent), puis fond", got, want)
	}
}

// Pendant une partie le fond ne démarre pas, comme toute préparation automatique.
func TestSameMap_RienNeDemarrePendantUnePartie(t *testing.T) {
	src := newFakeSameMap()
	h := sameMapHarness(t, src)
	h.onMap(src, "A", "m00", t0.Add(2*time.Hour))
	h.onMap(src, "A", "m01", t0.Add(time.Hour))
	h.seedIndex(map[string]string{"m00": "ready"})
	h.game.Store(true)
	h.start()
	eventually(t, "m01 en file", func() bool { return h.queueLength() == 1 })
	time.Sleep(80 * time.Millisecond)

	if got := h.registered(); len(got) != 0 {
		t.Fatalf("enregistrements pendant la partie : %v", got)
	}
	if st := h.state("m01").Standard; !st.WaitingForGame {
		t.Errorf("état = %+v, attendu en attente de la fin de la partie", st)
	}
	h.game.Store(false)
	eventually(t, "m01 prêt après la partie", func() bool { return h.isReady("m01") })
}

// Le rattrapage se fait une fois à l'ouverture : il lit les cartes des matchs prêts une fois, puis plus rien tant
// qu'aucun travail ne finit.
func TestSameMap_RattrapageUneSeuleFois(t *testing.T) {
	src := newFakeSameMap()
	h := sameMapHarness(t, src)
	h.onMap(src, "A", "m00", t0.Add(2*time.Hour))
	h.onMap(src, "A", "m01", t0.Add(time.Hour))
	h.seedIndex(map[string]string{"m00": "ready"})
	h.game.Store(true)
	h.start()
	eventually(t, "rattrapage fait", func() bool { return h.queueLength() == 1 })
	time.Sleep(100 * time.Millisecond) // une vingtaine de tours de la boucle
	if n := src.mapIDsCalls(); n != 1 {
		t.Errorf("lectures des cartes = %d, attendu 1 : le rattrapage ne se rejoue pas", n)
	}
}

// Chaque passage ne range que la place libre de la file de fond : vingt à la fois ; chaque fin de travail en remet,
// jusqu'à ce que tous les matchs de la carte soient prêts.
func TestSameMap_BorneDeVingtEtRemiseALaFinDesTravaux(t *testing.T) {
	src := newFakeSameMap()
	h := sameMapHarness(t, src)
	h.onMap(src, "A", "m00", t0.Add(100*time.Hour))
	all := ids(26)[1:] // m01 à m25
	for i, id := range all {
		h.onMap(src, "A", id, t0.Add(time.Duration(i)*time.Hour))
	}
	h.seedIndex(map[string]string{"m00": "ready"})
	h.game.Store(true)
	h.start()
	eventually(t, "file de fond pleine", func() bool { return h.queueLength() == 20 })
	time.Sleep(40 * time.Millisecond)
	if n := h.queueLength(); n != 20 {
		t.Fatalf("file de fond = %d, attendu 20 au plus", n)
	}

	h.game.Store(false)
	eventually(t, "les vingt-cinq matchs prêts", func() bool {
		for _, id := range all {
			if !h.isReady(id) {
				return false
			}
		}
		return true
	})
}

// Un match que la préparation a écarté (échec, annulation, libération par le joueur) ou qui est déjà prêt ne se range pas.
func TestSameMap_LesMatchsEcartesNeSeRangentPas(t *testing.T) {
	src := newFakeSameMap()
	h := sameMapHarness(t, src)
	for i, id := range []string{"m00", "echec", "annule", "libere", "pret", "neuf"} {
		h.onMap(src, "A", id, t0.Add(time.Duration(10-i)*time.Hour))
	}
	h.seedIndex(map[string]string{"m00": "ready", "pret": "ready", "echec": "failed", "annule": "cancelled", "libere": "released"})
	h.start()

	eventually(t, "le match neuf est prêt", func() bool { return h.isReady("neuf") })
	time.Sleep(60 * time.Millisecond)
	if got := registeredIDs(h); !slices.Equal(got, []string{"neuf"}) {
		t.Errorf("enregistrements = %v, attendu seulement le match neuf", got)
	}
}

// Un match libéré par le joueur depuis l'application n'est pas refait par un passage ultérieur.
func TestSameMap_UnMatchLibereNEstPasRefait(t *testing.T) {
	src := newFakeSameMap()
	h := sameMapHarness(t, src)
	h.onMap(src, "A", "m00", t0.Add(2*time.Hour))
	h.onMap(src, "A", "m01", t0.Add(time.Hour))
	h.seedIndex(map[string]string{"m00": "ready"})
	h.start()
	eventually(t, "m01 prêt", func() bool { return h.isReady("m01") })

	if _, err := h.s.Purge(context.Background(), domain.Replay3DPurgeRequest{MatchID: "m01"}); err != nil {
		t.Fatal(err)
	}
	// Le réglage coupé puis rallumé déclenche un nouveau passage.
	prev := h.b.settings
	off := prev
	off.SameMapAuto = false
	h.s.SettingsChanged(context.Background(), prev, off)
	h.s.SettingsChanged(context.Background(), off, prev)
	time.Sleep(100 * time.Millisecond)

	n := 0
	for _, id := range registeredIDs(h) {
		if id == "m01" {
			n++
		}
	}
	if n != 1 {
		t.Errorf("m01 enregistré %d fois : %v", n, registeredIDs(h))
	}
}

// Couper le réglage vide la file des préparations de fond qui n'ont pas commencé, sans toucher aux autres demandes ;
// le rallumer refait un passage.
func TestSameMap_CouperLeReglageVideLaFileDeFond(t *testing.T) {
	src := newFakeSameMap()
	h := sameMapHarness(t, src)
	h.onMap(src, "A", "m00", t0.Add(5*time.Hour))
	h.onMap(src, "A", "m01", t0.Add(2*time.Hour))
	h.onMap(src, "A", "m02", t0.Add(time.Hour))
	h.match("sync", t0)
	h.seedIndex(map[string]string{"m00": "ready"})
	h.game.Store(true)
	h.start()
	eventually(t, "deux préparations de fond", func() bool { return h.queueLength() == 2 })
	h.s.EnqueueAuto(context.Background(), "halo_infinite", xuidSuivi, []string{"sync"})
	raw, _ := os.ReadFile(filepath.Join(h.stateDir, replay3d.QueueFileName))
	if !strings.Contains(string(raw), `"origin":"same_map"`) {
		t.Errorf("la file écrite ne marque pas l'origine de fond : %s", raw)
	}

	prev := h.b.settings
	off := prev
	off.SameMapAuto = false
	h.b.settings = off
	h.s.SettingsChanged(context.Background(), prev, off)
	if n := h.queueLength(); n != 1 {
		t.Fatalf("file = %d, attendu 1 (la préparation de la synchronisation reste)", n)
	}

	h.b.settings = prev
	h.s.SettingsChanged(context.Background(), off, prev)
	eventually(t, "nouveau passage", func() bool { return h.queueLength() == 3 })
}

// Sans la place d'une construction (disque) ou sous le plafond du cache (cartes), rien ne se range de fond.
func TestSameMap_SansPlaceRienNeSeRange(t *testing.T) {
	for name, setup := range map[string]func(h *harness){
		"disque presque plein": func(h *harness) { h.free.Store(5 * gib) },
		"cache au plafond": func(h *harness) {
			h.b.m.usage.Maps = []domain.Replay3DMapUsage{{MapKey: "pleine", Bytes: 20 * gib, MapBytes: 20 * gib, MatchIDs: []string{"m00"}}}
		},
	} {
		t.Run(name, func(t *testing.T) {
			src := newFakeSameMap()
			h := sameMapHarness(t, src)
			h.onMap(src, "A", "m00", t0.Add(2*time.Hour))
			h.onMap(src, "A", "m01", t0.Add(time.Hour))
			h.seedIndex(map[string]string{"m00": "ready"})
			setup(h)
			h.game.Store(true)
			h.start()
			time.Sleep(80 * time.Millisecond)
			if n := h.queueLength(); n != 0 {
				t.Errorf("file = %d, attendu vide : %s", n, name)
			}
		})
	}
}

// Une lecture du registre qui échoue se journalise et ne casse ni la boucle ni la file.
func TestSameMap_LectureEnEchecNeCassePas(t *testing.T) {
	src := newFakeSameMap()
	src.err = errors.New("registre indisponible")
	h := sameMapHarness(t, src)
	h.onMap(src, "A", "m00", t0)
	h.start()
	h.s.EnqueueAuto(context.Background(), "halo_infinite", xuidSuivi, []string{"m00"})
	eventually(t, "m00 prêt malgré la panne", func() bool { return h.isReady("m00") })
	if n := h.queueLength(); n != 0 {
		t.Errorf("file = %d", n)
	}
}

// Un match que la scène refuse (carte inconnue d'elle) est tenté une fois, puis écarté : un nouveau passage ne le retente pas.
func TestSameMap_UnEchecEstEcarteAuPassageSuivant(t *testing.T) {
	src := newFakeSameMap()
	h := sameMapHarness(t, src)
	h.onMap(src, "A", "m00", t0.Add(3*time.Hour))
	h.onMap(src, "A", "m01", t0.Add(2*time.Hour))
	h.onMap(src, "A", "m02", t0.Add(time.Hour))
	h.seedIndex(map[string]string{"m00": "ready"})
	h.b.m.registerErr = fmt.Errorf("scène: %w", domain.ErrReplay3DMapUnknown)
	h.start()

	eventually(t, "m01 et m02 en échec", func() bool {
		return h.state("m01").Standard.State == domain.Replay3DBuildFailed && h.state("m02").Standard.State == domain.Replay3DBuildFailed
	})
	h.b.m.mu.Lock()
	h.b.m.registerErr = nil
	h.b.m.mu.Unlock()
	prev := h.b.settings
	off := prev
	off.SameMapAuto = false
	h.s.SettingsChanged(context.Background(), prev, off) // un nouveau passage : coupé puis rallumé
	h.s.SettingsChanged(context.Background(), off, prev)
	time.Sleep(80 * time.Millisecond)
	if got := h.registered(); len(got) != 0 {
		t.Errorf("enregistrements = %v : les matchs en échec ne se retentent pas de fond", got)
	}
}
