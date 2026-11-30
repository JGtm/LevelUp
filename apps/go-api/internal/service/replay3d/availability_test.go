package replay3d_test

import (
	"context"
	"errors"
	"testing"

	"levelup/go-api/internal/domain"
)

const xuidTest = "2533274800000001"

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

// Un match que la scène a enregistré (carte reconnue) porte le repère s'il a son rejeu 2D ; un match jamais passé
// par la file, ou dont la carte n'est pas reconnue, non. Le titre filtre.
func TestAvailability_MatchEnregistreSeulement(t *testing.T) {
	h := newHarness(t)
	h.match("m00", t0)
	h.match("inconnue", t0)
	h.b.m.registerErr = nil
	h.start()
	h.s.EnqueueAuto(context.Background(), "halo_infinite", xuidTest, []string{"m00"})
	eventually(t, "match prêt", func() bool { return h.state("m00").Standard.State == domain.Replay3DBuildReady })

	av := h.s.Availability("halo_infinite")
	if !av.Active() || !h.s.Opened() {
		t.Fatal("scène ouverte : lecture active")
	}
	if !av.OpensIn3D("m00", true) {
		t.Error("match enregistré avec rejeu 2D : repère attendu")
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

// Une carte non reconnue par la scène n'enregistre pas le match : pas de repère (le repère n'annonce jamais une 3D
// qui échouerait).
func TestAvailability_CarteNonReconnuePasDeRepere(t *testing.T) {
	h := newHarness(t)
	h.match("m00", t0)
	h.b.m.registerErr = errors.New("register m00: map identity: unknown map")
	h.start()
	h.s.EnqueueAuto(context.Background(), "halo_infinite", xuidTest, []string{"m00"})
	eventually(t, "échec noté", func() bool { return h.state("m00").Standard.State == domain.Replay3DBuildFailed })
	if h.s.Availability("halo_infinite").OpensIn3D("m00", true) {
		t.Error("carte non reconnue : pas de repère")
	}
}

// Le plafond du cache retire les fichiers d'une carte : le match reste enregistré, le repère reste (le rejeu se
// regénère à l'ouverture). Libérer les fichiers d'un seul match, à la main, retire le repère.
func TestAvailability_RestApresLePlafondPasApresLaLiberationDUnMatch(t *testing.T) {
	h := newHarness(t)
	h.match("m00", t0)
	h.match("m01", t0)
	h.start()
	h.s.EnqueueAuto(context.Background(), "halo_infinite", xuidTest, []string{"m00", "m01"})
	eventually(t, "deux matchs prêts", func() bool {
		return h.state("m00").Standard.State == domain.Replay3DBuildReady && h.state("m01").Standard.State == domain.Replay3DBuildReady
	})
	h.b.m.usage = domain.Replay3DUsage{Maps: []domain.Replay3DMapUsage{{MapKey: "a", Bytes: gib, MatchIDs: []string{"m00"}}}}

	if _, err := h.s.Purge(context.Background(), domain.Replay3DPurgeRequest{MapKey: "a"}); err != nil {
		t.Fatal(err)
	}
	av := h.s.Availability("halo_infinite")
	if !av.OpensIn3D("m00", true) {
		t.Error("carte retirée par le plafond : le match reste enregistré, le repère reste")
	}
	if _, err := h.s.Purge(context.Background(), domain.Replay3DPurgeRequest{MatchID: "m01"}); err != nil {
		t.Fatal(err)
	}
	if h.s.Availability("halo_infinite").OpensIn3D("m01", true) {
		t.Error("fichiers du match libérés à la main : plus de repère")
	}
}

// Un échec définitif de la préparation Standard (fichiers du jeu absents) retire le repère.
func TestAvailability_EchecDefinitifRetireLeRepere(t *testing.T) {
	h := newHarness(t)
	h.match("m00", t0)
	h.b.m.prepare = func(string, string) domain.Replay3DBuildStatus {
		return domain.Replay3DBuildStatus{State: domain.Replay3DBuildUnavailable}
	}
	h.start()
	h.s.EnqueueAuto(context.Background(), "halo_infinite", xuidTest, []string{"m00"})
	// Le match est enregistré avant la construction : le repère n'est retiré qu'une fois l'échec rangé à l'index.
	eventually(t, "match enregistré", func() bool { return len(h.registered()) == 1 })
	eventually(t, "échec rangé à l'index : repère retiré", func() bool {
		return !h.s.Availability("halo_infinite").OpensIn3D("m00", true)
	})
	if st := h.state("m00").Standard; st.State != domain.Replay3DBuildFailed || st.Retryable {
		t.Errorf("état = %+v, échec définitif attendu", st)
	}
}
