package replay3d_test

// prep_map_key_test.go — la clé de la carte que l'état d'un match sert au web : la même pour tous les matchs d'une
// carte, absente tant que la scène ne tient pas le match.

import (
	"testing"
	"time"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/service/replay3d"
)

func TestMatchState_CleDeCarteCommuneAuxMatchsDeLaCarte(t *testing.T) {
	h := newHarness(t)
	h.match("m00", t0)
	h.match("m01", t0)
	h.match("m02", t0)
	h.b.m.usage = domain.Replay3DUsage{Maps: []domain.Replay3DMapUsage{
		{MapKey: "carte-a", Bytes: gib, MatchIDs: []string{"m00", "m01"}},
		{MapKey: "carte-b", Bytes: gib, MatchIDs: []string{"m02"}},
	}}
	h.start()
	for _, id := range []string{"m00", "m01", "m02"} {
		h.b.m.setStatus(id, domain.Replay3DQualityStandard, domain.Replay3DBuildStatus{State: domain.Replay3DBuildReady, Progress: 1})
	}
	if a, b := h.state("m00").MapKey, h.state("m01").MapKey; a != "carte-a" || b != "carte-a" {
		t.Errorf("deux matchs de la même carte : clés %q et %q, attendu carte-a deux fois", a, b)
	}
	if c := h.state("m02").MapKey; c != "carte-b" {
		t.Errorf("autre carte : clé %q, attendu carte-b", c)
	}
}

func TestMatchState_SansCleTantQueLeMatchNEstPasConstruit(t *testing.T) {
	h := newHarness(t)
	h.match("m00", t0)
	h.b.m.usage = domain.Replay3DUsage{Maps: []domain.Replay3DMapUsage{{MapKey: "carte-a", Bytes: gib, MatchIDs: []string{"m00"}}}}
	h.start()
	h.b.m.setStatus("m00", domain.Replay3DQualityStandard, domain.Replay3DBuildStatus{State: domain.Replay3DBuildAbsent})
	h.b.m.setStatus("m00", domain.Replay3DQualityHigh, domain.Replay3DBuildStatus{State: domain.Replay3DBuildAbsent})
	if k := h.state("m00").MapKey; k != "" {
		t.Errorf("match absent : clé %q, attendu vide", k)
	}
}

// La mesure du dossier en cache précède la construction : le premier état « prêt » porte quand même la clé.
func TestMatchState_CleDeCarteApresUneMesureAnterieureALaConstruction(t *testing.T) {
	h := newHarness(t, func(p *replay3d.PrepConfig) { p.UsageTTL = time.Hour })
	h.match("m00", t0)
	h.start()
	h.b.m.setStatus("m00", domain.Replay3DQualityStandard, domain.Replay3DBuildStatus{State: domain.Replay3DBuildReady, Progress: 1})
	if k := h.state("m00").MapKey; k != "" {
		t.Fatalf("mesure sans le match : clé %q, attendu vide", k)
	}
	// La scène a construit la carte depuis : la mesure en cache ne la connaît pas encore.
	h.b.m.mu.Lock()
	h.b.m.usage = domain.Replay3DUsage{Maps: []domain.Replay3DMapUsage{{MapKey: "carte-a", Bytes: gib, MatchIDs: []string{"m00"}}}}
	h.b.m.mu.Unlock()
	if k := h.state("m00").MapKey; k != "carte-a" {
		t.Errorf("après la construction : clé %q, attendu carte-a", k)
	}
}
