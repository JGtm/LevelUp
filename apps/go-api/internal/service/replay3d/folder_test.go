package replay3d_test

// folder_test.go — le partage du dossier des fichiers 3D entre deux serveurs : le dossier d'état propre à chaque
// serveur (file et index) et son adoption à l'ouverture, puis la garde de format (un serveur de format plus ancien se
// replie sur son dossier par défaut).

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/service/replay3d"
)

const folderXUID = "2533274800000001"

// writeLegacyLedger pose, à la racine du dossier des fichiers 3D, les fichiers d'avant le dossier d'état : un index
// qui connaît m00 et une file qui l'attend.
func writeLegacyLedger(t *testing.T, dir string) {
	t.Helper()
	writeIndex(t, dir, map[string]any{"m00": map[string]any{"title_slug": "halo_infinite", "registered": true}})
	queue := map[string]any{"version": 1, "seq": 1, "items": []any{map[string]any{
		"title_slug": "halo_infinite", "match_id": "m00", "xuid": folderXUID, "quality": "standard", "seq": 1,
		"enqueued_at": t0,
	}}}
	raw, err := json.Marshal(queue)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, replay3d.QueueFileName), raw, 0o644); err != nil {
		t.Fatal(err)
	}
}

func exists(dir, name string) bool {
	_, err := os.Stat(filepath.Join(dir, name))
	return err == nil
}

// presenceOf est la consultation de présence simulée : elle note si la scène était déjà ouverte quand on l'a
// interrogée (elle verrait alors sa propre présence).
type presenceOf struct {
	h          *harness
	held       bool
	err        error
	calls      int
	openBefore bool
}

func (p *presenceOf) check(dir string) (bool, error) {
	p.calls++
	p.openBefore = slices.Contains(p.h.b.journal(), "open:"+dir)
	return p.held, p.err
}

// legacyHarness : un banc dont le dossier des fichiers 3D porte l'ancienne file et l'ancien index, et dont la
// consultation de présence est p. La partie en cours garde la file à l'arrêt : elle se lit sans rien construire.
func legacyHarness(t *testing.T, p *presenceOf) *harness {
	t.Helper()
	h := newHarness(t)
	h.match("m00", t0)
	h.game.Store(true)
	writeLegacyLedger(t, h.dir)
	p.h = h
	h.folder = func(f *replay3d.FolderConfig) { f.Presence = p.check }
	h.s = h.service()
	return h
}

func TestDossierEtat_FileEtIndexHorsDuDossier3D(t *testing.T) {
	h := newHarness(t)
	h.match("m00", t0)
	h.start()
	h.s.EnqueueAuto(context.Background(), "halo_infinite", folderXUID, []string{"m00"})
	eventually(t, "match prêt", func() bool { return h.state("m00").Standard.State == domain.Replay3DBuildReady })
	for _, name := range []string{replay3d.QueueFileName, replay3d.IndexFileName} {
		if !exists(h.stateDir, name) {
			t.Errorf("%s manque au dossier d'état", name)
		}
		if exists(h.dir, name) {
			t.Errorf("%s ne doit plus être écrit dans le dossier des fichiers 3D", name)
		}
	}
}

// Le premier serveur qui ouvre le dossier, sans autre hôte présent, adopte l'ancienne file et l'ancien index : les
// fichiers changent de dossier, et la demande en file reprend.
func TestDossierEtat_AdopteLAncienEmplacement(t *testing.T) {
	p := &presenceOf{}
	h := legacyHarness(t, p)
	legacyIndex, err := os.ReadFile(filepath.Join(h.dir, replay3d.IndexFileName))
	if err != nil {
		t.Fatal(err)
	}
	h.start()

	if st, _ := h.s.DesktopState(context.Background()); st.QueueLength != 1 {
		t.Errorf("la demande de l'ancienne file n'a pas été reprise : %+v", st)
	}
	for _, name := range []string{replay3d.QueueFileName, replay3d.IndexFileName} {
		if !exists(h.stateDir, name) {
			t.Errorf("%s n'a pas été adopté", name)
		}
		if exists(h.dir, name) {
			t.Errorf("%s est resté dans le dossier des fichiers 3D", name)
		}
	}
	got, err := os.ReadFile(filepath.Join(h.stateDir, replay3d.IndexFileName))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(legacyIndex) {
		t.Errorf("l'index adopté diffère de l'original :\n%s\n%s", got, legacyIndex)
	}
	if p.calls != 1 || p.openBefore {
		t.Errorf("la présence se consulte une fois, avant l'ouverture de l'hôte : appels %d, hôte déjà ouvert %v", p.calls, p.openBefore)
	}
}

// Un second serveur qui ouvre le dossier partagé ne reprend jamais la file de l'autre : le premier a emporté les
// fichiers, le second part vide et garde son propre dossier d'état.
func TestDossierEtat_SecondServeurPartVide(t *testing.T) {
	p := &presenceOf{}
	first := legacyHarness(t, p)
	first.start()
	first.s.Close(context.Background())

	second := newHarness(t)
	second.dir = first.dir
	second.b.dataDir = first.dir
	second.folder = func(f *replay3d.FolderConfig) { f.Presence = (&presenceOf{h: second}).check }
	second.s = second.service()
	second.start()

	if st, _ := second.s.DesktopState(context.Background()); st.QueueLength != 0 {
		t.Errorf("le second serveur a repris la file du premier : %+v", st)
	}
	if exists(second.stateDir, replay3d.QueueFileName) || exists(second.stateDir, replay3d.IndexFileName) {
		t.Error("le dossier d'état du second serveur ne devrait porter rien du premier")
	}
	if !exists(first.stateDir, replay3d.QueueFileName) {
		t.Error("la file du premier serveur doit rester dans son dossier d'état")
	}
}

// Un autre hôte ouvert sur le dossier : les fichiers sont les siens, rien n'est adopté et ils restent en place.
func TestDossierEtat_PresenceDUnAutreHoteSansAdoption(t *testing.T) {
	p := &presenceOf{held: true}
	h := legacyHarness(t, p)
	h.start()
	if st, _ := h.s.DesktopState(context.Background()); st.QueueLength != 0 {
		t.Errorf("file reprise malgré la présence d'un autre hôte : %+v", st)
	}
	if exists(h.stateDir, replay3d.QueueFileName) {
		t.Error("la file a été adoptée malgré la présence d'un autre hôte")
	}
	for _, name := range []string{replay3d.QueueFileName, replay3d.IndexFileName} {
		if !exists(h.dir, name) {
			t.Errorf("%s doit rester en place pour l'autre hôte", name)
		}
	}
}

// Une présence qu'on ne sait pas lire, ou qu'on ne peut pas consulter, vaut refus : adopter à tort prendrait la file
// d'un autre serveur.
func TestDossierEtat_PresenceIllisibleOuAbsenteSansAdoption(t *testing.T) {
	t.Run("lecture en erreur", func(t *testing.T) {
		h := legacyHarness(t, &presenceOf{err: errors.New("verrou illisible")})
		h.start()
		if exists(h.stateDir, replay3d.QueueFileName) || !exists(h.dir, replay3d.QueueFileName) {
			t.Error("adoption malgré une présence illisible")
		}
	})
	t.Run("consultation non branchée", func(t *testing.T) {
		h := legacyHarness(t, &presenceOf{})
		h.folder = nil
		h.s = h.service()
		h.start()
		if exists(h.stateDir, replay3d.QueueFileName) || !exists(h.dir, replay3d.QueueFileName) {
			t.Error("adoption sans pouvoir consulter la présence")
		}
	})
}

// Un dossier d'état déjà rempli est celui de ce serveur : l'ancien emplacement n'est pas relu.
func TestDossierEtat_DejaRempliPasDAdoption(t *testing.T) {
	p := &presenceOf{}
	h := legacyHarness(t, p)
	writeIndex(t, h.stateDir, map[string]any{})
	h.start()
	if p.calls != 0 {
		t.Errorf("la présence est consultée alors que le dossier d'état est rempli : %d appels", p.calls)
	}
	if st, _ := h.s.DesktopState(context.Background()); st.QueueLength != 0 {
		t.Errorf("file reprise de l'ancien emplacement : %+v", st)
	}
	if !exists(h.dir, replay3d.QueueFileName) {
		t.Error("l'ancienne file ne devait pas être touchée")
	}
}

// formatStore est le tampon de format simulé, avec la même règle d'écriture que le vrai (jamais vers le bas).
type formatStore struct {
	mu      sync.Mutex
	stamps  map[string]domain.Replay3DFormat
	readErr error
	reads   []string
	raises  []string
}

func newFormatStore() *formatStore { return &formatStore{stamps: map[string]domain.Replay3DFormat{}} }

func (s *formatStore) read(dir string) (domain.Replay3DFormat, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reads = append(s.reads, dir)
	if s.readErr != nil {
		return domain.Replay3DFormat{}, false, s.readErr
	}
	f, ok := s.stamps[dir]
	return f, ok, nil
}

func (s *formatStore) raise(_ context.Context, dir string, f domain.Replay3DFormat) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.raises = append(s.raises, dir)
	if cur, ok := s.stamps[dir]; ok && !f.Newer(cur) {
		return false, nil
	}
	s.stamps[dir] = f
	return true, nil
}

func (s *formatStore) stamp(dir string) (domain.Replay3DFormat, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f, ok := s.stamps[dir]
	return f, ok
}

func (s *formatStore) set(dir string, f domain.Replay3DFormat) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stamps[dir] = f
}

// formatHarness : un serveur de format ours, avec un dossier choisi (h.dir) et un dossier par défaut distinct.
func formatHarness(t *testing.T, ours domain.Replay3DFormat) (*harness, *formatStore, string) {
	t.Helper()
	h := newHarness(t)
	store := newFormatStore()
	def := t.TempDir()
	h.folder = func(f *replay3d.FolderConfig) {
		f.DefaultDir = func() string { return def }
		f.Format = ours
		f.ReadFormat = store.read
		f.RaiseFormat = store.raise
	}
	h.s = h.service()
	return h, store, def
}

var (
	format7  = domain.Replay3DFormat{Build: 7, Variant: 3}
	format8  = domain.Replay3DFormat{Build: 8, Variant: 1}
	format73 = domain.Replay3DFormat{Build: 7, Variant: 4}
)

func opened(h *harness, dir string) bool { return slices.Contains(h.b.journal(), "open:"+dir) }

// Le tampon du dossier choisi annonce un format plus récent : la scène s'ouvre sur le dossier par défaut, l'état
// d'ensemble le dit dans la langue de la requête, et le tampon du dossier commun reste intact.
func TestGardeDeFormat_PlusRecentReplieSurLeDossierParDefaut(t *testing.T) {
	for _, newer := range []domain.Replay3DFormat{format8, format73} {
		h, store, def := formatHarness(t, format7)
		store.set(h.dir, newer)
		h.start()

		if opened(h, h.dir) || !opened(h, def) {
			t.Errorf("tampon %+v : journal = %v, la scène devait s'ouvrir sur %s", newer, h.b.journal(), def)
		}
		fr, err := h.s.DesktopState(i18n.WithContext(context.Background(), i18n.LocaleFR))
		if err != nil {
			t.Fatal(err)
		}
		en, _ := h.s.DesktopState(i18n.WithContext(context.Background(), i18n.LocaleEN))
		for _, st := range []domain.Replay3DDesktopState{fr, en} {
			if !strings.Contains(st.FormatNotice, h.dir) || !strings.Contains(st.FormatNotice, def) {
				t.Errorf("le message doit nommer les deux dossiers : %q", st.FormatNotice)
			}
		}
		if fr.FormatNotice == en.FormatNotice || strings.Contains(fr.FormatNotice, "{") {
			t.Errorf("messages fr et en : %q / %q", fr.FormatNotice, en.FormatNotice)
		}
		if got, _ := store.stamp(h.dir); got != newer {
			t.Errorf("le tampon du dossier commun a changé : %+v", got)
		}
		if len(store.raises) != 0 {
			t.Errorf("aucun tampon ne s'écrit sur le dossier par défaut : %v", store.raises)
		}
	}
}

// Format égal : le dossier choisi s'ouvre, rien n'est dit. Format plus ancien ou tampon absent : il s'ouvre et le
// tampon est porté au format de ce serveur.
func TestGardeDeFormat_EgalPlusAncienOuAbsent(t *testing.T) {
	for _, tc := range []struct {
		nom   string
		stamp *domain.Replay3DFormat
	}{
		{"égal", &format7},
		{"plus ancien", &domain.Replay3DFormat{Build: 6, Variant: 9}},
		{"révision plus ancienne", &domain.Replay3DFormat{Build: 7, Variant: 2}},
		{"absent", nil},
	} {
		t.Run(tc.nom, func(t *testing.T) {
			h, store, _ := formatHarness(t, format7)
			if tc.stamp != nil {
				store.set(h.dir, *tc.stamp)
			}
			h.start()
			if !opened(h, h.dir) {
				t.Errorf("le dossier choisi devait s'ouvrir : %v", h.b.journal())
			}
			if st, _ := h.s.DesktopState(context.Background()); st.FormatNotice != "" {
				t.Errorf("rien à dire : %q", st.FormatNotice)
			}
			if got, ok := store.stamp(h.dir); !ok || got != format7 {
				t.Errorf("le tampon devait être au format du serveur : %+v (%v)", got, ok)
			}
		})
	}
}

// Un tampon illisible compte pour absent : le dossier s'ouvre et le tampon est repris.
func TestGardeDeFormat_TamponIllisibleTenuPourAbsent(t *testing.T) {
	h, store, _ := formatHarness(t, format7)
	store.readErr = errors.New("tampon illisible")
	h.start()
	if !opened(h, h.dir) {
		t.Errorf("le dossier choisi devait s'ouvrir : %v", h.b.journal())
	}
	if len(store.raises) != 1 {
		t.Errorf("le tampon devait être repris : %v", store.raises)
	}
}

// Le dossier par défaut est privé : ni lu ni tamponné. Un format inconnu (serveur sans la scène) désarme la garde.
func TestGardeDeFormat_DossierParDefautEtFormatInconnu(t *testing.T) {
	h, store, def := formatHarness(t, format7)
	h.b.dataDir = def
	h.start()
	if len(store.reads) != 0 || len(store.raises) != 0 {
		t.Errorf("le dossier par défaut n'a pas de tampon : lectures %v, écritures %v", store.reads, store.raises)
	}

	h2, store2, _ := formatHarness(t, domain.Replay3DFormat{})
	store2.set(h2.dir, format8)
	h2.start()
	if !opened(h2, h2.dir) || len(store2.reads) != 0 {
		t.Errorf("format inconnu : la garde doit être désarmée (%v, lectures %v)", h2.b.journal(), store2.reads)
	}
}

// Le tampon du dossier commun change pendant que ce serveur est ouvert : la garde se rejoue au changement de réglage.
// Elle ne rouvre pas un dossier déjà ouvert, et revient au dossier choisi quand le tampon ne l'interdit plus.
func TestGardeDeFormat_RejoueeAuChangementDeReglage(t *testing.T) {
	h, store, def := formatHarness(t, format7)
	store.set(h.dir, format8)
	h.start()
	if !opened(h, def) {
		t.Fatalf("repli attendu : %v", h.b.journal())
	}
	st := h.b.settings
	h.s.SettingsChanged(context.Background(), st, st)
	if n := strings.Count(strings.Join(h.b.journal(), " "), "open:"); n != 1 {
		t.Errorf("la scène déjà ouverte sur le dossier par défaut ne se rouvre pas : %v", h.b.journal())
	}

	store.set(h.dir, format7) // l'autre serveur a été ramené à ce format, ou le tampon a été remplacé
	h.s.SettingsChanged(context.Background(), st, st)
	if !opened(h, h.dir) {
		t.Fatalf("retour au dossier choisi attendu : %v", h.b.journal())
	}
	if got, _ := h.s.DesktopState(context.Background()); got.FormatNotice != "" {
		t.Errorf("le message doit disparaître : %q", got.FormatNotice)
	}
}

// L'autre serveur (format plus récent) pose son tampon APRES l'ouverture de celui-ci sur le dossier commun : avant la
// construction suivante, ce serveur relit le tampon et se replie sur son dossier par défaut. Rien ne se construit dans
// le dossier commun (il reconstruirait les cartes de l'autre) ; la demande en file se construit dans le dossier par
// défaut, et l'état d'ensemble dit pourquoi.
func TestGardeDeFormat_TamponPlusRecentPoseApresOuverture(t *testing.T) {
	h, store, def := formatHarness(t, format7)
	h.match("m00", t0)
	h.start()
	if !opened(h, h.dir) {
		t.Fatalf("le dossier commun devait s'ouvrir d'abord : %v", h.b.journal())
	}

	store.set(h.dir, format8)
	h.s.EnqueueAuto(context.Background(), "halo_infinite", folderXUID, []string{"m00"})

	eventually(t, "repli sur le dossier par défaut", func() bool { return opened(h, def) })
	eventually(t, "match prêt", func() bool { return h.state("m00").Standard.State == domain.Replay3DBuildReady })
	for _, dir := range h.b.m.snapshot(func(m *sceneModel) []string { return m.builtIn }) {
		if dir == h.dir {
			t.Errorf("une construction a été lancée dans le dossier commun après le tampon plus récent : %v", h.b.m.builtIn)
		}
	}
	st, err := h.s.DesktopState(i18n.WithContext(context.Background(), i18n.LocaleFR))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(st.FormatNotice, h.dir) || !strings.Contains(st.FormatNotice, def) {
		t.Errorf("le message doit nommer les deux dossiers : %q", st.FormatNotice)
	}
	if got, _ := store.stamp(h.dir); got != format8 {
		t.Errorf("le tampon du dossier commun a changé : %+v", got)
	}
}

// La relecture ne dépend pas d'une demande en file : à chaque passe de la boucle de préparation, file vide comprise.
func TestGardeDeFormat_TamponPlusRecentPoseApresOuvertureFileVide(t *testing.T) {
	h, store, def := formatHarness(t, format7)
	h.start()
	store.set(h.dir, format8)
	eventually(t, "repli sur le dossier par défaut", func() bool { return opened(h, def) })
	if st, _ := h.s.DesktopState(context.Background()); st.FormatNotice == "" {
		t.Error("le message du repli manque")
	}
}

// La relecture ne replie pas ce serveur quand le tampon ne dépasse pas son format : la construction se fait dans le
// dossier commun, la scène ne se rouvre pas.
func TestGardeDeFormat_RelectureSansRepliQuandLeTamponNeDepassePas(t *testing.T) {
	h, store, _ := formatHarness(t, format7)
	h.match("m00", t0)
	h.start()
	store.set(h.dir, format7)
	h.s.EnqueueAuto(context.Background(), "halo_infinite", folderXUID, []string{"m00"})
	eventually(t, "match prêt", func() bool { return h.state("m00").Standard.State == domain.Replay3DBuildReady })
	if n := strings.Count(strings.Join(h.b.journal(), " "), "open:"); n != 1 {
		t.Errorf("la scène ne doit pas se rouvrir : %v", h.b.journal())
	}
	if st, _ := h.s.DesktopState(context.Background()); st.FormatNotice != "" {
		t.Errorf("rien à dire : %q", st.FormatNotice)
	}
}
