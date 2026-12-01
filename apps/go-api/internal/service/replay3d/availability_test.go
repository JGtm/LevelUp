package replay3d_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"levelup/go-api/internal/domain"
)

const xuidTest = "2533274800000001"

// marker rend le repère « rejeu 3D » d'un match qui a son rejeu 2D, tel que les listes le lisent.
func (h *harness) marker(id string) bool {
	return h.s.Availability("halo_infinite").OpensIn3D(id, true)
}

// Sans scène ouverte (serveur hébergé, bureau avec « Rejeu 3D » inactif) : la lecture est vide, aucun repère.
func TestAvailability_SansSceneRienNeSOuvreEn3D(t *testing.T) {
	h := newHarness(t)
	h.b.settings = domain.Replay3DSettings{State: domain.Replay3DStateNotAsked}
	h.start()
	if h.s.Opened() {
		t.Fatal("aucune scène ouverte attendue")
	}
	av := h.s.Availability("halo_infinite")
	if av.Active() || av.OpensIn3D("m00", true) {
		t.Errorf("sans scène, aucun repère : %+v", av)
	}
}

// Un match dont la préparation Standard est prête porte le repère s'il a son rejeu 2D ; un match jamais passé par
// la file, non. Le titre filtre.
func TestAvailability_MatchPretSeulement(t *testing.T) {
	h := newHarness(t)
	h.match("m00", t0)
	h.start()
	h.s.EnqueueAuto(context.Background(), "halo_infinite", xuidTest, []string{"m00"})
	eventually(t, "match prêt à l'index", func() bool { return h.marker("m00") })

	av := h.s.Availability("halo_infinite")
	if !av.Active() || !h.s.Opened() {
		t.Fatal("scène ouverte : lecture active")
	}
	if !av.OpensIn3D("m00", true) {
		t.Error("match prêt avec rejeu 2D : repère attendu")
	}
	if av.OpensIn3D("m00", false) {
		t.Error("sans rejeu 2D : pas de repère")
	}
	if av.OpensIn3D("ancien", true) {
		t.Error("match jamais passé par la file : pas de repère")
	}
	if h.s.Availability("halo_5").OpensIn3D("m00", true) {
		t.Error("un autre titre ne voit pas les matchs de celui-ci")
	}
}

// Un match enregistré auprès de la scène mais pas encore prêt, en préparation ou en file, n'a pas le repère ; il
// l'obtient quand sa préparation aboutit.
func TestAvailability_PasDeRepereAvantQueLeMatchSoitPret(t *testing.T) {
	h := newHarness(t)
	h.match("m00", t0)
	h.match("m01", t0)
	h.match("m02", t0)
	h.b.m.prepare = func(id, _ string) domain.Replay3DBuildStatus {
		if id == "m01" {
			return domain.Replay3DBuildStatus{State: domain.Replay3DBuildBuilding, Progress: 0.3}
		}
		return domain.Replay3DBuildStatus{State: domain.Replay3DBuildReady, Progress: 1}
	}
	h.start()
	h.s.EnqueueAuto(context.Background(), "halo_infinite", xuidTest, []string{"m00"})
	eventually(t, "m00 prêt", func() bool { return h.marker("m00") })

	h.s.EnqueueAuto(context.Background(), "halo_infinite", xuidTest, []string{"m01", "m02"})
	// m01 doit être enregistré auprès de la scène, puis en construction, pour que le cas compte.
	eventually(t, "m01 enregistré et en construction, m02 en file", func() bool {
		return len(h.registered()) == 2 && h.state("m01").Standard.Step == domain.Replay3DStepBuilding &&
			h.state("m02").Standard.State == domain.Replay3DBuildQueued
	})
	if h.marker("m01") {
		t.Error("match enregistré mais en préparation : pas de repère")
	}
	if h.marker("m02") {
		t.Error("match en file : pas de repère")
	}
	if !h.marker("m00") {
		t.Error("le match prêt garde son repère")
	}

	// La scène termine la construction (le statut est reposé à chaque essai : StartBuild range le sien en dernier).
	eventually(t, "m01 prêt : repère", func() bool {
		h.b.m.setStatus("m01", domain.Replay3DQualityStandard, domain.Replay3DBuildStatus{State: domain.Replay3DBuildReady, Progress: 1})
		return h.marker("m01")
	})
}

// Une préparation qui réutilise une carte déjà construite aboutit tout de suite à « prêt » : même issue, même repère.
func TestAvailability_CarteDejaConstruiteDonneLeMemeRepere(t *testing.T) {
	h := newHarness(t)
	h.match("m00", t0)
	h.match("m01", t0.Add(time.Minute))
	h.b.m.usage = domain.Replay3DUsage{Maps: []domain.Replay3DMapUsage{{MapKey: "a", Bytes: gib, MatchIDs: []string{"m00", "m01"}}}}
	h.start()
	h.s.EnqueueAuto(context.Background(), "halo_infinite", xuidTest, []string{"m00"})
	eventually(t, "m00 prêt", func() bool { return h.marker("m00") })
	h.s.EnqueueAuto(context.Background(), "halo_infinite", xuidTest, []string{"m01"})
	eventually(t, "m01 prêt sur la carte déjà construite", func() bool { return h.marker("m01") })
	if !h.marker("m00") {
		t.Error("le premier match garde son repère")
	}
}

// Une carte non reconnue par la scène n'enregistre pas le match : pas de repère.
func TestAvailability_CarteNonReconnuePasDeRepere(t *testing.T) {
	h := newHarness(t)
	h.match("m00", t0)
	h.b.m.registerErr = errors.New("register m00: map identity: unknown map")
	h.start()
	h.s.EnqueueAuto(context.Background(), "halo_infinite", xuidTest, []string{"m00"})
	eventually(t, "échec noté", func() bool { return h.state("m00").Standard.State == domain.Replay3DBuildFailed })
	if h.marker("m00") {
		t.Error("carte non reconnue : pas de repère")
	}
}

// Un échec de la préparation Standard, définitif (fichiers du jeu absents) ou réessayable, ne porte pas de repère.
func TestAvailability_EchecPasDeRepere(t *testing.T) {
	for nom, status := range map[string]domain.Replay3DBuildStatus{
		"définitif":   {State: domain.Replay3DBuildUnavailable},
		"réessayable": {State: domain.Replay3DBuildFailed, Error: "boom"},
	} {
		t.Run(nom, func(t *testing.T) {
			h := newHarness(t)
			h.match("m00", t0)
			h.b.m.prepare = func(string, string) domain.Replay3DBuildStatus { return status }
			h.start()
			h.s.EnqueueAuto(context.Background(), "halo_infinite", xuidTest, []string{"m00"})
			eventually(t, "échec rangé à l'index", func() bool { return h.state("m00").Standard.State == domain.Replay3DBuildFailed })
			if h.marker("m00") {
				t.Errorf("échec %s : pas de repère", nom)
			}
		})
	}
}

// Le plafond du cache retire les fichiers de la carte la plus anciennement ouverte : les matchs de cette carte
// perdent le repère, celui du match qui vient d'être construit l'a.
func TestAvailability_PlusDeRepereApresLEvictionParLePlafond(t *testing.T) {
	h := newHarness(t)
	h.cap.Store(gib)
	h.match("m00", t0)
	h.match("m01", t0)
	h.b.m.usage = domain.Replay3DUsage{Maps: []domain.Replay3DMapUsage{{MapKey: "premiere", Bytes: 3 * gib, MatchIDs: []string{"m00"}}}}
	h.setClock(t0.Add(time.Hour))
	h.start()
	h.s.EnqueueAuto(context.Background(), "halo_infinite", xuidTest, []string{"m00"})
	// Sans lire l'état du match : le lire reviendrait à ouvrir son rejeu, ce qui protège sa carte.
	eventually(t, "m00 prêt", func() bool { return h.marker("m00") })

	h.setClock(t0.Add(2 * time.Hour))
	h.b.m.mu.Lock()
	h.b.m.usage.Maps = append(h.b.m.usage.Maps, domain.Replay3DMapUsage{MapKey: "seconde", Bytes: gib, MatchIDs: []string{"m01"}})
	h.b.m.mu.Unlock()
	h.s.EnqueueAuto(context.Background(), "halo_infinite", xuidTest, []string{"m01"})
	eventually(t, "m01 prêt", func() bool { return h.marker("m01") })
	eventually(t, "carte de m00 retirée par le plafond", func() bool {
		return len(h.b.m.snapshot(func(m *sceneModel) []string { return m.removedMaps })) == 1
	})
	if h.marker("m00") {
		t.Error("fichiers de m00 retirés par le plafond : plus de repère")
	}
	if !h.marker("m01") {
		t.Error("m01 vient d'être construit : repère attendu")
	}
}

// Libérer à la main une carte, ou les fichiers d'un seul match, retire le repère des matchs concernés seulement.
func TestAvailability_PlusDeRepereApresLaLiberation(t *testing.T) {
	h := newHarness(t)
	h.match("m00", t0)
	h.match("m01", t0)
	h.match("m02", t0)
	h.start()
	h.s.EnqueueAuto(context.Background(), "halo_infinite", xuidTest, []string{"m00", "m01", "m02"})
	eventually(t, "trois matchs prêts", func() bool { return h.marker("m00") && h.marker("m01") && h.marker("m02") })
	h.b.m.mu.Lock()
	h.b.m.usage = domain.Replay3DUsage{Maps: []domain.Replay3DMapUsage{{MapKey: "a", Bytes: gib, MatchIDs: []string{"m00"}}}}
	h.b.m.mu.Unlock()

	if _, err := h.s.Purge(context.Background(), domain.Replay3DPurgeRequest{MapKey: "a"}); err != nil {
		t.Fatal(err)
	}
	if h.marker("m00") {
		t.Error("carte libérée : plus de repère pour ses matchs")
	}
	if !h.marker("m01") || !h.marker("m02") {
		t.Error("les matchs d'une autre carte gardent leur repère")
	}
	if _, err := h.s.Purge(context.Background(), domain.Replay3DPurgeRequest{MatchID: "m01"}); err != nil {
		t.Fatal(err)
	}
	if h.marker("m01") {
		t.Error("fichiers du match libérés à la main : plus de repère")
	}
	if !h.marker("m02") {
		t.Error("un match non concerné garde son repère")
	}
}

// Un autre serveur du dossier commun a retiré les fichiers d'un match que l'index tient pour prêt : à l'ouverture du
// match, la scène répond « absent » et l'index le remet à « non prêt » ; un match réellement présent garde son repère.
func TestAvailability_OuvertureRetireLeRepereDUnMatchDontLesFichiersOntDisparu(t *testing.T) {
	h := newHarness(t)
	h.match("m00", t0)
	h.match("m01", t0)
	h.start()
	h.s.EnqueueAuto(context.Background(), "halo_infinite", xuidTest, []string{"m00", "m01"})
	eventually(t, "deux matchs prêts à l'index", func() bool { return h.marker("m00") && h.marker("m01") })

	// Retrait fait par l'autre serveur : l'index de celui-ci ne le sait pas.
	h.b.m.setStatus("m00", domain.Replay3DQualityStandard, domain.Replay3DBuildStatus{State: domain.Replay3DBuildAbsent})
	if !h.marker("m00") {
		t.Fatal("l'index n'a rien vu : le repère reste tant que le match n'est pas rouvert")
	}
	if st := h.state("m00").Standard; st.State != domain.Replay3DBuildAbsent {
		t.Fatalf("la scène dit absent : %+v", st)
	}
	if h.marker("m00") {
		t.Error("scène absente à l'ouverture : plus de repère")
	}
	if got := h.state("m01").Standard.State; got != domain.Replay3DBuildReady || !h.marker("m01") {
		t.Errorf("m01 est réellement présent : état %q, repère %v", got, h.marker("m01"))
	}
}

// Au démarrage, un match que l'index tient pour prêt mais dont aucun fichier n'est mesuré dans le dossier repasse à
// « non prêt » : match que la scène n'enregistre plus, ou carte dont les fichiers ont été retirés. Un match dont la
// carte est construite garde son repère. Aucune relecture du statut de chaque match : la mesure du dossier suffit.
func TestAvailability_DemarrageRetireLeRepereDesMatchsSansFichiers(t *testing.T) {
	h := newHarness(t)
	for _, id := range []string{"m00", "m01", "m02"} {
		h.match(id, t0)
	}
	h.start()
	h.s.EnqueueAuto(context.Background(), "halo_infinite", xuidTest, []string{"m00", "m01", "m02"})
	eventually(t, "trois matchs prêts", func() bool { return h.marker("m00") && h.marker("m01") && h.marker("m02") })
	h.s.Close(context.Background())

	// Même dossier d'état, nouveau service : m00 n'est plus enregistré (retiré par l'autre serveur), la carte de m01 n'a
	// plus de fichiers (retirée), celle de m02 est construite.
	h2 := &harness{t: t, b: newBench(), dir: h.dir, stateDir: h.stateDir, infos: h.infos}
	h2.b.dataDir = h.dir
	h2.b.settings = actif("/jeu")
	h2.free.Store(freeLarge)
	h2.cap.Store(20 * gib)
	h2.b.m.usage = domain.Replay3DUsage{Maps: []domain.Replay3DMapUsage{
		{MapKey: "retiree", Bytes: 100, MatchIDs: []string{"m01"}},
		{MapKey: "construite", Bytes: 5 * gib, MapBytes: gib, LayerBytes: gib, MatchIDs: []string{"m02"}},
	}}
	h2.s = h2.service()
	h2.start()

	eventually(t, "m00 et m01 retirés de l'index", func() bool { return !h2.marker("m00") && !h2.marker("m01") })
	if !h2.marker("m02") {
		t.Error("m02 a ses fichiers : le repère reste")
	}
}
