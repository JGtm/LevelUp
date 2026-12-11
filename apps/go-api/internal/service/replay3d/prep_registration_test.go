package replay3d_test

// prep_registration_test.go — un match enregistré auprès de la scène sous une révision d'enregistrement plus ancienne
// est enregistré de nouveau à sa prochaine ouverture : la scène y range ce que son ancienne version ne rangeait pas.

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/service/replay3d"
)

// seedReadyAt pose un index où le match est enregistré et prêt, sous la révision d'enregistrement donnée (zéro : un
// index écrit avant la révision), et le déclare construit dans la scène.
func (h *harness) seedReadyAt(id string, rev int) {
	h.t.Helper()
	m := map[string]any{"title_slug": "halo_infinite", "registered": true, "standard": map[string]any{"state": "ready"}, "high": map[string]any{}}
	if rev != 0 {
		m["registered_rev"] = rev
	}
	writeIndex(h.t, h.stateDir, map[string]any{id: m})
	h.sceneHolds(id)
	h.b.m.setStatus(id, domain.Replay3DQualityStandard, domain.Replay3DBuildStatus{State: domain.Replay3DBuildReady, Progress: 1})
}

func (h *harness) registeredRev(id string) int {
	h.t.Helper()
	raw, err := os.ReadFile(filepath.Join(h.stateDir, replay3d.IndexFileName))
	if err != nil {
		h.t.Fatal(err)
	}
	var doc struct {
		Matches map[string]struct {
			RegisteredRev int `json:"registered_rev"`
		} `json:"matches"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		h.t.Fatal(err)
	}
	return doc.Matches[id].RegisteredRev
}

// Un match prêt, enregistré avant la révision courante : la page le voit « à mettre à jour », la demande l'enregistre
// de nouveau avec le jeton du joueur, puis il est prêt et ne s'enregistre plus.
func TestEnregistrementPerime_ReenregistreALaDemande(t *testing.T) {
	h := newHarness(t)
	h.match("m00", t0)
	h.seedReadyAt("m00", 0)
	h.start()

	if got := h.state("m00").Standard.State; got != domain.Replay3DBuildOutdated {
		t.Fatalf("état avant la demande : %q, attendu %q", got, domain.Replay3DBuildOutdated)
	}
	if _, err := h.s.Prepare(context.Background(), h.ref("m00"), domain.Replay3DQualityStandard); err != nil {
		t.Fatal(err)
	}
	eventually(t, "match prêt après le nouvel enregistrement", func() bool {
		return h.state("m00").Standard.State == domain.Replay3DBuildReady
	})
	if got, want := h.registered(), []string{"m00@2533274800000001"}; !slices.Equal(got, want) {
		t.Fatalf("enregistrements : %v, attendu %v", got, want)
	}
	if got := h.registeredRev("m00"); got != replay3d.RegistrationRev {
		t.Fatalf("révision rangée : %d, attendu %d", got, replay3d.RegistrationRev)
	}

	if _, err := h.s.Prepare(context.Background(), h.ref("m00"), domain.Replay3DQualityStandard); err != nil {
		t.Fatal(err)
	}
	if got := h.state("m00").Standard.State; got != domain.Replay3DBuildReady {
		t.Fatalf("état après la seconde demande : %q", got)
	}
	if n := len(h.registered()); n != 1 {
		t.Fatalf("un match à la révision courante ne s'enregistre pas de nouveau : %d enregistrements", n)
	}
}

// Un match enregistré sous la révision courante reste prêt et ne s'enregistre pas de nouveau.
func TestEnregistrementCourant_ResteLu(t *testing.T) {
	h := newHarness(t)
	h.match("m00", t0)
	h.seedReadyAt("m00", replay3d.RegistrationRev)
	h.start()

	if got := h.state("m00").Standard.State; got != domain.Replay3DBuildReady {
		t.Fatalf("état : %q, attendu prêt", got)
	}
	if _, err := h.s.Prepare(context.Background(), h.ref("m00"), domain.Replay3DQualityStandard); err != nil {
		t.Fatal(err)
	}
	if n := len(h.registered()); n != 0 {
		t.Fatalf("aucun enregistrement attendu, %d faits", n)
	}
}

// Le nouvel enregistrement échoue (hors ligne) : le rejeu déjà construit reste ouvrable, la révision n'est pas rangée
// et le prochain démarrage réessaiera.
func TestEnregistrementPerime_EchecLaisseLeRejeuOuvrable(t *testing.T) {
	h := newHarness(t)
	h.match("m00", t0)
	h.seedReadyAt("m00", 0)
	h.b.m.registerErr = errors.New("réseau indisponible")
	h.start()

	if _, err := h.s.Prepare(context.Background(), h.ref("m00"), domain.Replay3DQualityStandard); err != nil {
		t.Fatal(err)
	}
	eventually(t, "rejeu de nouveau ouvrable", func() bool {
		return h.state("m00").Standard.State == domain.Replay3DBuildReady
	})
	if got := h.registeredRev("m00"); got != 0 {
		t.Fatalf("révision rangée malgré l'échec : %d", got)
	}
}
