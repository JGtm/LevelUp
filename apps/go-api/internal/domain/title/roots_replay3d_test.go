package title

// roots_replay3d_test.go — le dossier des fichiers 3D du rejeu a sa propre racine : défaut sous le
// cache, réglage au démarrage, valeur posée à chaud par les réglages.

import (
	"path/filepath"
	"testing"
)

func TestReplay3DRoot_ParDefautSousLeCache(t *testing.T) {
	ResetReplay3DRuntime()
	pr := NewPathResolverRoots(Roots{Resources: "/res", Data: "/donnees"})
	if got, want := pr.Replay3DRoot(), filepath.Join("/donnees", "cache", "replay3d"); got != want {
		t.Fatalf("Replay3DRoot par défaut = %q, attendu %q", got, want)
	}
	if pr.Roots().DefaultReplay3DRoot() != pr.Replay3DRoot() {
		t.Fatal("DefaultReplay3DRoot doit désigner l'emplacement sans réglage")
	}
}

func TestReplay3DRoot_ReglageAuDemarrageEtAChaud(t *testing.T) {
	t.Cleanup(ResetReplay3DRuntime)
	ResetReplay3DRuntime()
	regle := filepath.Join("/disque-externe", "fichiers3d")
	pr := NewPathResolverRoots(Roots{Resources: "/res", Data: "/donnees", Replay3D: regle})
	if pr.Replay3DRoot() != regle {
		t.Fatalf("Replay3DRoot = %q, attendu le réglage %q", pr.Replay3DRoot(), regle)
	}
	chaud := filepath.Join("/autre-disque", "3d")
	SetReplay3DRuntime(chaud)
	if pr.Replay3DRoot() != chaud {
		t.Fatalf("Replay3DRoot à chaud = %q, attendu %q", pr.Replay3DRoot(), chaud)
	}
	SetReplay3DRuntime("")
	if got, want := pr.Replay3DRoot(), filepath.Join("/donnees", "cache", "replay3d"); got != want {
		t.Fatalf("chaîne vide posée à chaud = %q, attendu le défaut %q", got, want)
	}
}

// Le dossier des fichiers 3D ne déplace rien d'autre : ni l'archive des films ni le cache.
func TestReplay3DRoot_NeDeplacePasLArchiveDesFilms(t *testing.T) {
	ResetReplay3DRuntime()
	pr := NewPathResolverRoots(Roots{Resources: "/res", Data: "/donnees", Replay3D: filepath.Join("/x", "3d")})
	if pr.FilmArchiveDir() != filepath.Join("/donnees", "cache") || pr.CacheRootDir() != filepath.Join("/donnees", "cache") {
		t.Errorf("archive = %q, cache = %q : inchangés", pr.FilmArchiveDir(), pr.CacheRootDir())
	}
}

// Le dossier d'état du rejeu 3D est propre au serveur : sous sa racine de données, que ni le réglage du dossier des
// fichiers 3D ni sa valeur à chaud ne déplacent.
func TestReplay3DStateDir_SousLaRacineDeDonneesIndependantDuDossier3D(t *testing.T) {
	t.Cleanup(ResetReplay3DRuntime)
	ResetReplay3DRuntime()
	pr := NewPathResolverRoots(Roots{Resources: "/res", Data: "/donnees", Replay3D: filepath.Join("/disque-externe", "fichiers3d")})
	want := filepath.Join("/donnees", "replay3d-state")
	if got := pr.Replay3DStateDir(); got != want {
		t.Fatalf("Replay3DStateDir = %q, attendu %q", got, want)
	}
	SetReplay3DRuntime(filepath.Join("/autre", "dossier"))
	if got := pr.Replay3DStateDir(); got != want {
		t.Fatalf("Replay3DStateDir après changement du dossier 3D = %q, attendu %q", got, want)
	}
}
