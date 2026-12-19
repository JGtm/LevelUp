package main

import (
	"context"
	"errors"
	"os"
	"strings"
	"sync"
	"testing"

	"levelup/go-api/internal/api/wire"
	"levelup/go-api/internal/config"
	"levelup/go-api/internal/domain"
)

// clipsBootState : un état de démarrage minimal, avec la capacité de profil et le profil choisis ; avecRegistre : un
// registre de services sur le même dépôt temporaire.
func clipsBootState(t *testing.T, profil config.Deployment, capability, avecRegistre bool) *bootState {
	t.Helper()
	var wg sync.WaitGroup
	cfg := &config.AppConfig{RepoRoot: t.TempDir()}
	cfg.Capabilities.RenderClips = capability
	st := &bootState{ctx: context.Background(), cfg: cfg, boot: newBootTasks(profil, &wg), schedulerCtx: context.Background()}
	if avecRegistre {
		st.reg = wire.NewServiceRegistry(cfg, nil)
	}
	return st
}

// Sous le profil desktop avec la capacité, la file est reliée : elle répond (état vide) au lieu de refuser.
func TestBindClips_DesktopRelieLaFile(t *testing.T) {
	st := clipsBootState(t, config.DeploymentDesktop, true, true)
	bindClips(st)
	if _, err := st.reg.ClipQueue().State(context.Background()); err != nil {
		t.Fatalf("la file doit répondre une fois reliée : %v", err)
	}
}

// Hors du profil desktop (hébergé, développement, démo) la tâche est coupée : la file reste non reliée, et la coupure est
// notée dans le journal de boot. Sans la capacité de profil, rien n'est relié non plus.
func TestBindClips_CoupeeHorsDuBureau(t *testing.T) {
	for _, c := range []struct {
		nom        string
		profil     config.Deployment
		capability bool
	}{
		{"hébergé", config.DeploymentHosted, true},
		{"développement", config.DeploymentDev, true},
		{"démo", config.DeploymentDemo, true},
		{"bureau sans capacité", config.DeploymentDesktop, false},
	} {
		t.Run(c.nom, func(t *testing.T) {
			st := clipsBootState(t, c.profil, c.capability, true)
			bindClips(st)
			if _, err := st.reg.ClipQueue().State(context.Background()); !errors.Is(err, domain.ErrClipUnavailable) {
				t.Errorf("la file doit rester non reliée : err = %v", err)
			}
		})
	}
}

// Sans registre (démarrage incomplet) la liaison ne fait rien et ne plante pas.
func TestBindClips_SansRegistre(t *testing.T) {
	bindClips(clipsBootState(t, config.DeploymentDesktop, true, false))
}

// L'ordre de main() est une propriété du démarrage : la porte du mode jeu est armée, puis la régénération des rejeux
// reliée, AVANT que la file des clips donne un clip.
func TestBootClips_ApresLaPorteDuJeuEtLesRejeux(t *testing.T) {
	src, err := os.ReadFile("main.go")
	if err != nil {
		t.Fatal(err)
	}
	arm := strings.Index(string(src), "\tarmGameWatch(st)")
	regen := strings.Index(string(src), "\tbindReplayRegen(st)")
	clips := strings.Index(string(src), "\tbindClips(st)")
	if arm < 0 || regen < 0 || clips < 0 || arm > regen || regen > clips {
		t.Fatalf("armGameWatch (%d), bindReplayRegen (%d), bindClips (%d) : l'ordre doit être celui-là dans main()", arm, regen, clips)
	}
}
