package title

import (
	"path/filepath"
	"testing"
)

// Le fichier de la file des clips vit sous AdminStateDir, dérivé de la racine de données.
func TestPathResolver_ClipQueueSousAdminState(t *testing.T) {
	pr := NewPathResolverRoots(Roots{Resources: "/res", Data: "/donnees", Logs: "/journaux", DataSet: true})
	want := filepath.Join("/donnees", "global", "admin_state", "clip_queue.json")
	if got := pr.ClipQueuePath(); got != want {
		t.Errorf("ClipQueuePath() = %q, attendu %q", got, want)
	}
	if filepath.Dir(pr.ClipQueuePath()) != pr.AdminStateDir() {
		t.Errorf("le fichier doit être directement sous AdminStateDir")
	}
}
