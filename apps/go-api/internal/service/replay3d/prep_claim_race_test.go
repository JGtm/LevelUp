package replay3d_test

// prep_claim_race_test.go — une demande que la boucle prend pendant la lecture de son état n'échappe pas à cette
// lecture : elle est en file ou en cours, jamais ni l'un ni l'autre. La page cesse de relire l'état d'un match qui
// n'attend rien : un état manqué la laisserait sur son bandeau alors que le rejeu 3D est prêt.

import (
	"context"
	"testing"
	"time"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/service/replay3d"
)

func TestEtat_DemandePrisePendantLaLecture_ResteVue(t *testing.T) {
	// La boucle ne se relève que sur une nouvelle demande : le test choisit l'instant où elle prend le match.
	h := newHarness(t, func(p *replay3d.PrepConfig) { p.PollEvery = time.Hour })
	h.match("m00", t0)
	h.match("m01", t0.Add(-time.Hour))
	claimed, release := make(chan struct{}), make(chan struct{})
	h.chunkHook = func(id string) {
		if id == "m00" {
			close(claimed)
			<-release
		}
	}
	defer close(release)
	h.game.Store(true) // la partie en cours retient la préparation automatique en file
	h.start()
	ctx, ref := context.Background(), h.ref("m00")
	h.s.EnqueueAuto(ctx, ref.TitleSlug, ref.XUID, []string{"m00"})
	eventually(t, "demande vue par la boucle", func() bool { return h.infoCount("m00") > 0 })
	time.Sleep(50 * time.Millisecond) // la boucle se rendort

	h.b.m.mu.Lock()
	h.b.m.librariesHook = func() { // la lecture de l'état est en route : la boucle prend le match à cet instant
		h.game.Store(false)
		h.s.EnqueueAuto(ctx, ref.TitleSlug, ref.XUID, []string{"m01"})
		<-claimed
	}
	h.b.m.mu.Unlock()

	if got := h.state("m00").Standard.State; got != domain.Replay3DBuildBuilding {
		t.Fatalf("état lu pendant la prise de la demande : %q, attendu %q", got, domain.Replay3DBuildBuilding)
	}
}
