package wire

import (
	"os"
	"path/filepath"
	"testing"

	"levelup/go-api/internal/config"
	"levelup/go-api/internal/domain"
	syncpkg "levelup/go-api/internal/sync"
)

// gateEnVol : un suivi des cycles qui note le titre et le gamertag demandés et rend une réponse fixe.
type gateEnVol struct {
	syncpkg.NopSyncGate
	enVol           bool
	titre, gamertag string
}

func (g *gateEnVol) IsInFlightT(titleSlug, gamertag string) bool {
	g.titre, g.gamertag = titleSlug, gamertag
	return g.enVol
}

// SyncInFlight interroge le suivi des cycles avec le titre et le gamertag du joueur, et rend sa réponse.
func TestScoringRevisionPlayers_SyncInFlightLitLeTitreEtLeGamertag(t *testing.T) {
	for _, enVol := range []bool{true, false} {
		g := &gateEnVol{enVol: enVol}
		p := scoringRevisionPlayers{r: &ServiceRegistry{}, gate: g}

		got := p.SyncInFlight("halo_5", domain.PlayerSummary{Gamertag: "Joueur", XUID: "1"})

		if got != enVol {
			t.Errorf("SyncInFlight = %v, attendu %v", got, enVol)
		}
		if g.titre != "halo_5" || g.gamertag != "Joueur" {
			t.Errorf("interrogé avec (%q, %q), attendu (halo_5, Joueur)", g.titre, g.gamertag)
		}
	}
}

// Un profil sans fichier de base joueur n'a pas de base : faux sans erreur, et la base n'est pas créée.
func TestScoringRevisionPlayers_ProfilSansBaseJoueur(t *testing.T) {
	cfg := &config.AppConfig{RepoRoot: t.TempDir()}
	p := scoringRevisionPlayers{r: &ServiceRegistry{cfg: cfg}}
	path := config.PlayerDBPath(cfg, "halo_infinite", "SansBase")

	present, err := p.HasPlayerDB("halo_infinite", domain.PlayerSummary{Gamertag: "SansBase", XUID: "1"})
	if err != nil || present {
		t.Fatalf("HasPlayerDB = (%v, %v), attendu (false, nil)", present, err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("la base joueur %s existe après la lecture (stat err = %v) : elle ne doit pas la créer", path, err)
	}
}

// Un profil dont le fichier de base joueur existe a une base.
func TestScoringRevisionPlayers_ProfilAvecBaseJoueur(t *testing.T) {
	cfg := &config.AppConfig{RepoRoot: t.TempDir()}
	path := config.PlayerDBPath(cfg, "halo_infinite", "Joueur")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	p := scoringRevisionPlayers{r: &ServiceRegistry{cfg: cfg}}

	present, err := p.HasPlayerDB("halo_infinite", domain.PlayerSummary{Gamertag: "Joueur", XUID: "1"})
	if err != nil || !present {
		t.Fatalf("HasPlayerDB = (%v, %v), attendu (true, nil)", present, err)
	}
}

// cyclesFixes : les cycles d'auto-sync en vol, par couple (titre, gamertag).
type cyclesFixes map[[2]string]bool

func (c cyclesFixes) CycleEnVol(titleSlug, gamertag string) bool {
	return c[[2]string{titleSlug, gamertag}]
}

// Watcher éteint (NopSyncGate : le gate ne voit rien) : un cycle de l'auto-sync en vol pour le joueur compte, un
// cycle d'un autre joueur ou d'un autre titre non, et sans aucune source de cycles rien n'est en vol.
func TestScoringRevisionPlayers_SyncInFlightVoitLesCyclesDeLAutoSyncSansWatcher(t *testing.T) {
	joueur := domain.PlayerSummary{Gamertag: "Joueur", XUID: "1"}
	cycles := cyclesFixes{{"halo_infinite", "Joueur"}: true}
	p := scoringRevisionPlayers{r: &ServiceRegistry{}, gate: syncpkg.NopSyncGate{}, cycles: cycles}

	if !p.SyncInFlight("halo_infinite", joueur) {
		t.Error("cycle de l'auto-sync en vol, watcher éteint : attendu en vol")
	}
	if p.SyncInFlight("halo_5", joueur) {
		t.Error("cycle d'un autre titre : attendu pas en vol")
	}
	if p.SyncInFlight("halo_infinite", domain.PlayerSummary{Gamertag: "Autre", XUID: "2"}) {
		t.Error("cycle d'un autre joueur : attendu pas en vol")
	}
	rien := scoringRevisionPlayers{r: &ServiceRegistry{}, gate: syncpkg.NopSyncGate{}}
	if rien.SyncInFlight("halo_infinite", joueur) {
		t.Error("aucun cycle suivi : attendu pas en vol")
	}
}
