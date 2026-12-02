package scene3d

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"levelup/go-api/internal/domain"
)

func TestShared_OuverturesCommunesDeUnDossierSansFichier(t *testing.T) {
	got, err := Shared{}.OpenedAt(t.TempDir(), []string{"carte"})
	if err != nil || len(got) != 0 {
		t.Errorf("OpenedAt sans dossier = %v, %v ; attendu une table vide", got, err)
	}
}

// Deux serveurs sur le même dossier : la date d'ouverture posée par l'un se lit par l'autre ; la date se rafraîchit à
// chaque ouverture ; une carte qui n'a jamais été ouverte n'a pas de date.
func TestShared_TouchOpenedSeLitParUnAutreServeur(t *testing.T) {
	dir := t.TempDir()
	at := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	if err := (Shared{}).TouchOpened(dir, "mp_recharge", at); err != nil {
		t.Fatal(err)
	}
	got, err := Shared{}.OpenedAt(dir, []string{"mp_recharge", "jamais-ouverte"})
	if err != nil {
		t.Fatal(err)
	}
	if !got["mp_recharge"].Equal(at) {
		t.Errorf("date lue = %v, attendue %v", got["mp_recharge"], at)
	}
	if _, ok := got["jamais-ouverte"]; ok {
		t.Error("une carte sans fichier n'a pas de date")
	}

	later := at.Add(40 * time.Minute)
	if err := (Shared{}).TouchOpened(dir, "mp_recharge", later); err != nil {
		t.Fatal(err)
	}
	if got, _ := (Shared{}).OpenedAt(dir, []string{"mp_recharge"}); !got["mp_recharge"].Equal(later) {
		t.Errorf("date rafraîchie = %v, attendue %v", got["mp_recharge"], later)
	}
	files, _ := os.ReadDir(filepath.Join(dir, openedDirName))
	if len(files) != 1 {
		t.Errorf("un fichier par carte : %d fichiers", len(files))
	}
	if info, _ := files[0].Info(); info.Size() != 0 {
		t.Errorf("le fichier d'ouverture est vide, taille %d", info.Size())
	}
}

// Les clés qui portent « : » et « . » ou qui ne diffèrent que par la casse ont chacune leur fichier.
func TestShared_ClesAvecCaracteresSpeciauxEtCasse(t *testing.T) {
	dir := t.TempDir()
	at := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	keys := []string{"variant:abc.high", "Carte", "carte"}
	for i, k := range keys {
		if err := (Shared{}).TouchOpened(dir, k, at.Add(time.Duration(i)*time.Hour)); err != nil {
			t.Fatalf("TouchOpened(%q) : %v", k, err)
		}
	}
	got, err := Shared{}.OpenedAt(dir, keys)
	if err != nil {
		t.Fatal(err)
	}
	for i, k := range keys {
		if want := at.Add(time.Duration(i) * time.Hour); !got[k].Equal(want) {
			t.Errorf("%q : %v, attendu %v", k, got[k], want)
		}
	}
}

func TestShared_ForgetOpened(t *testing.T) {
	dir := t.TempDir()
	if err := (Shared{}).ForgetOpened(dir, "absente"); err != nil {
		t.Errorf("oublier une carte sans fichier n'est pas une erreur : %v", err)
	}
	if err := (Shared{}).TouchOpened(dir, "carte", time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := (Shared{}).ForgetOpened(dir, "carte"); err != nil {
		t.Fatal(err)
	}
	if got, _ := (Shared{}).OpenedAt(dir, []string{"carte"}); len(got) != 0 {
		t.Errorf("la date survit à l'oubli : %v", got)
	}
}

// lockFiles liste les fichiers de verrou du dossier.
func lockFiles(t *testing.T, dir string) map[string]bool {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(dir, lockDirName))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]bool{}
	for _, e := range entries {
		out[e.Name()] = true
	}
	return out
}

// La purge retire les fichiers de verrou orphelins que personne ne tient, et rien d'autre : ni un verrou tenu (même
// orphelin), ni ceux d'une carte ou d'un match qui existe, ni une bibliothèque, ni la présence ou le tampon de format.
func TestPurgeBuildLocks_OrphelinsNonTenusSeulement(t *testing.T) {
	dir := t.TempDir()
	g := newTestGate(t, dir)
	ctx := t.Context()

	maps := []domain.Replay3DMapUsage{{MapKey: "carte-vivante", MatchIDs: []string{"match-vivant"}}}
	// Verrous créés par des constructions passées : on prend puis on rend chaque clé.
	vivants := []string{"carte-vivante", "carte-vivante.high", "variant:match-vivant", "variant:match-vivant.high", "recode:match-vivant", "weapons", "variant-textures"}
	orphelins := []string{"carte-disparue", "carte-disparue.high", "variant:match-disparu", "recode:match-disparu"}
	for _, key := range append(append([]string{}, vivants...), orphelins...) {
		release, err := g.Acquire(ctx, key)
		if err != nil {
			t.Fatalf("Acquire(%q) : %v", key, err)
		}
		release()
	}
	// Un orphelin que personne ne tient plus mais qu'un autre processus (un autre verrou ici) tient encore à la purge.
	tenu, err := g.Acquire(ctx, "carte-orpheline-tenue")
	if err != nil {
		t.Fatal(err)
	}
	// La présence d'un hôte et le tampon de format vivent dans le même dossier : ils ne se touchent pas.
	presence, err := takePresence(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer presence.release()
	if _, err := RaiseFormat(ctx, dir, domain.Replay3DFormat{Build: 7, Variant: 3}); err != nil {
		t.Fatal(err)
	}
	before := lockFiles(t, dir)

	removed, err := Shared{}.PurgeBuildLocks(dir, maps)
	if err != nil {
		t.Fatalf("PurgeBuildLocks : %v", err)
	}
	if removed != len(orphelins) {
		t.Errorf("supprimés = %d, attendu %d", removed, len(orphelins))
	}
	after := lockFiles(t, dir)
	for _, key := range orphelins {
		if after[gateFileName(key)] {
			t.Errorf("le verrou orphelin de %q n'est pas supprimé", key)
		}
	}
	for name := range before {
		isOrphan := false
		for _, key := range orphelins {
			isOrphan = isOrphan || name == gateFileName(key)
		}
		if !isOrphan && !after[name] {
			t.Errorf("%s supprimé à tort", name)
		}
	}
	if !after[gateFileName("carte-orpheline-tenue")] {
		t.Error("un verrou tenu a été supprimé")
	}
	if _, found, _ := ReadFormat(dir); !found {
		t.Error("le tampon de format a disparu")
	}

	// Le verrou tenu est resté tenu, et une fois rendu il devient un orphelin comme les autres.
	if _, ok := newTestGate(t, dir).TryAcquire("carte-orpheline-tenue"); ok {
		t.Error("le verrou tenu a été pris par un autre pendant la purge")
	}
	tenu()
	if removed, err := (Shared{}).PurgeBuildLocks(dir, maps); err != nil || removed != 1 {
		t.Errorf("seconde purge : %d supprimés, %v ; attendu 1", removed, err)
	}
	// Une construction qui redemande une clé supprimée recrée son fichier.
	release, err := g.Acquire(ctx, "carte-disparue")
	if err != nil {
		t.Fatalf("Acquire après purge : %v", err)
	}
	release()
}

func TestPurgeBuildLocks_DossierSansVerrous(t *testing.T) {
	if removed, err := (Shared{}).PurgeBuildLocks(t.TempDir(), nil); err != nil || removed != 0 {
		t.Errorf("PurgeBuildLocks = %d, %v", removed, err)
	}
}
