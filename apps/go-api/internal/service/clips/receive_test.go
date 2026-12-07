package clips

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"levelup/go-api/internal/domain"
)

// restants liste les fichiers que la réception laisse dans le dossier des médias.
func restants(t *testing.T, e *env) []string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(e.dir, "captures", testPlayer))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, en := range entries {
		names = append(names, en.Name())
	}
	return names
}

// Le MP4 reçu est rangé dans la bibliothèque, rattaché au match, au joueur et au moment ; le clip est prêt avec son média.
func TestReceive_RangeLeClipEtLeCloture(t *testing.T) {
	e := newEnv(t)
	stored := 0
	e.deps.MediaStored = func() { stored++ }
	e.svc.Bind(context.Background(), &e.wg, e.deps)
	a := e.request(testMatch1, testMoment).Job.ID
	task := e.next().Task

	if err := e.svc.Receive(context.Background(), a, task.Claim, bytes.NewReader(mp4("contenu du clip"))); err != nil {
		t.Fatalf("Receive: %v", err)
	}
	if e.media.ingested != 1 {
		t.Errorf("%d médias créés, attendu 1", e.media.ingested)
	}
	req := e.media.lastReq
	if req.MatchID != testMatch1 || req.MomentID != testMoment || req.XUID != testXUID || req.PlayerSlug != testPlayer || req.TitleSlug != testTitle {
		t.Errorf("le média doit être rattaché au match, au joueur et au moment : %+v", req)
	}
	if !strings.HasSuffix(req.Stem, testMoment) {
		t.Errorf("nom = %q", req.Stem)
	}
	j := e.state().Jobs[0]
	if j.State != domain.ClipStateReady || e.mediaPathOf(j.ID) == "" || j.FinishedAt == nil {
		t.Errorf("clip = %+v, attendu prêt", j)
	}
	if stored != 1 {
		t.Errorf("la galerie doit être prévenue une fois : %d", stored)
	}
	if left := restants(t, e); len(left) != 0 {
		t.Errorf("aucun fichier temporaire ne doit rester : %v", left)
	}
}

// Un clip prêt sert l'adresse de la miniature de son média (sous le joueur qui l'a demandé) ; un média sans miniature n'en
// sert aucune.
func TestReceive_ServiLAdresseDeLaMiniature(t *testing.T) {
	e := newEnv(t)
	a := e.request(testMatch1, testMoment).Job.ID
	task := e.next().Task
	if j := e.state().Jobs[0]; j.ThumbnailURL != "" {
		t.Errorf("un clip qui n'est pas prêt ne sert aucune miniature : %q", j.ThumbnailURL)
	}
	if err := e.svc.Receive(context.Background(), a, task.Claim, bytes.NewReader(mp4("contenu du clip"))); err != nil {
		t.Fatalf("Receive: %v", err)
	}
	j := e.state().Jobs[0]
	want := "/api/v1/players/" + testPlayer + "/media/files/" + testPlayer + "/thumbs/" + e.media.lastReq.Stem + ".webp"
	if j.State != domain.ClipStateReady || j.ThumbnailURL != want {
		t.Errorf("clip = %s %q, attendu prêt avec %q", j.State, j.ThumbnailURL, want)
	}
}

// Un moment déjà dans la bibliothèque est adopté avec la miniature de son média, ou sans quand le média n'en a pas.
func TestRequest_AdopteLaMiniatureDuMediaExistant(t *testing.T) {
	e := newEnv(t)
	thumb := testPlayer + "/thumbs/deja.webp"
	e.media.addClipWithThumbnail(testMatch1, "cc01", testXUID, testPlayer+"/clips/deja.mp4", thumb)
	e.media.addClip(testMatch1, "cc02", testXUID, testPlayer+"/clips/sans.mp4")
	with := e.request(testMatch1, "cc01").Job
	without := e.request(testMatch1, "cc02").Job
	if want := "/api/v1/players/" + testPlayer + "/media/files/" + thumb; with.State != domain.ClipStateReady || with.ThumbnailURL != want {
		t.Errorf("avec miniature : %s %q, attendu prêt avec %q", with.State, with.ThumbnailURL, want)
	}
	if without.State != domain.ClipStateReady || without.ThumbnailURL != "" {
		t.Errorf("sans miniature : %s %q, attendu prêt sans adresse", without.State, without.ThumbnailURL)
	}
}

// Un contenu identique, reçu pour un autre clip, ne crée pas un second média : le clip est prêt sur le média existant.
func TestReceive_MemeContenuUnSeulMedia(t *testing.T) {
	e := newEnv(t)
	a := e.request(testMatch1, "bb11").Job.ID
	b := e.request(testMatch1, "bb12").Job.ID
	first := e.next().Task
	if err := e.svc.Receive(context.Background(), a, first.Claim, bytes.NewReader(mp4("identique"))); err != nil {
		t.Fatalf("premier envoi: %v", err)
	}
	second := e.next().Task
	if second == nil || second.JobID != b {
		t.Fatalf("second = %+v", second)
	}
	if err := e.svc.Receive(context.Background(), b, second.Claim, bytes.NewReader(mp4("identique"))); err != nil {
		t.Fatal(err)
	}
	if p1, p2 := e.mediaPathOf(a), e.mediaPathOf(b); p1 == "" || p2 != p1 {
		t.Errorf("second envoi : média %q, attendu le média existant %q sans création", p2, p1)
	}
	if e.media.ingested != 1 {
		t.Errorf("%d médias créés, attendu 1", e.media.ingested)
	}
}

// Taille plafonnée : un fichier au-delà du plafond est refusé, le clip reste en cours (la page peut échouer ou réessayer),
// aucun fichier ne reste.
func TestReceive_TaillePlafonnee(t *testing.T) {
	e := newEnv(t)
	e.deps.MaxBytes = 1024
	e.svc.Bind(context.Background(), &e.wg, e.deps)
	a := e.request(testMatch1, testMoment).Job.ID
	task := e.next().Task

	big := mp4(strings.Repeat("x", 2000))
	if err := e.svc.Receive(context.Background(), a, task.Claim, bytes.NewReader(big)); !errors.Is(err, domain.ErrClipTooLarge) {
		t.Fatalf("err = %v, attendu ErrClipTooLarge", err)
	}
	if left := restants(t, e); len(left) != 0 {
		t.Errorf("fichier laissé : %v", left)
	}
	if e.media.ingested != 0 {
		t.Errorf("rien ne doit être rangé : %d", e.media.ingested)
	}
	if j := e.state().Jobs[0]; j.State != domain.ClipStateRunning {
		t.Errorf("le clip doit rester en cours : %+v", j)
	}
	// Pile au plafond : accepté.
	exact := mp4(strings.Repeat("x", 1024-len(mp4(""))))
	if err := e.svc.Receive(context.Background(), a, task.Claim, bytes.NewReader(exact)); err != nil {
		t.Errorf("un fichier au plafond exact doit passer : %v", err)
	}
}

// Type refusé : un contenu qui n'est pas un MP4 (texte, page web, fichier trop court) est refusé sans rien ranger.
func TestReceive_TypeRefuse(t *testing.T) {
	for nom, body := range map[string][]byte{
		"texte":      []byte("<html><script>alert(1)</script></html> et la suite"),
		"trop court": []byte("ftyp"),
		"vide":       nil,
		"png":        append([]byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a}, make([]byte, 20)...),
	} {
		t.Run(nom, func(t *testing.T) {
			e := newEnv(t)
			a := e.request(testMatch1, testMoment).Job.ID
			task := e.next().Task
			if err := e.svc.Receive(context.Background(), a, task.Claim, bytes.NewReader(body)); !errors.Is(err, domain.ErrClipBadType) {
				t.Fatalf("err = %v, attendu ErrClipBadType", err)
			}
			if left := restants(t, e); len(left) != 0 {
				t.Errorf("fichier laissé : %v", left)
			}
			if e.media.ingested != 0 {
				t.Errorf("rien ne doit être rangé")
			}
		})
	}
}

// Une prise perdue (annulation, partie lancée, prise étrangère) ne reçoit rien : aucun fichier n'est écrit.
func TestReceive_PrisePerdue(t *testing.T) {
	e := newEnv(t)
	a := e.request(testMatch1, testMoment).Job.ID
	task := e.next().Task
	if err := e.svc.Receive(context.Background(), a, "autre-prise", bytes.NewReader(mp4("x"))); !errors.Is(err, domain.ErrClipClaimLost) {
		t.Errorf("prise étrangère : err = %v", err)
	}
	if err := e.svc.Receive(context.Background(), "inconnu", task.Claim, bytes.NewReader(mp4("x"))); !errors.Is(err, domain.ErrClipNotFound) {
		t.Errorf("clip inconnu : err = %v", err)
	}
	if _, err := e.svc.Cancel(context.Background(), a); err != nil {
		t.Fatal(err)
	}
	if err := e.svc.Receive(context.Background(), a, task.Claim, bytes.NewReader(mp4("x"))); !errors.Is(err, domain.ErrClipClaimLost) {
		t.Errorf("clip annulé : err = %v", err)
	}
	if left := restants(t, e); len(left) != 0 {
		t.Errorf("fichier laissé : %v", left)
	}
}

// Un échec de rangement supprime le fichier temporaire et clôt le clip en échec (`store_failed`, avec son message) : il
// ne reste ni en cours ni remis en rendu ; l'envoi est refusé avec une erreur, et la prise est perdue pour tout renvoi.
func TestReceive_EchecDeRangement(t *testing.T) {
	e := newEnv(t)
	e.media.failWith = errors.New("shared_social verrouillée")
	a := e.request(testMatch1, testMoment).Job.ID
	task := e.next().Task
	if err := e.svc.Receive(context.Background(), a, task.Claim, bytes.NewReader(mp4("x"))); err == nil {
		t.Fatal("l'échec de rangement doit remonter")
	}
	if left := restants(t, e); len(left) != 0 {
		t.Errorf("fichier laissé : %v", left)
	}
	j := e.state().Jobs[0]
	if j.State != domain.ClipStateFailed || j.Message != failedBy(domain.ClipReasonStoreFailed) || j.FinishedAt == nil {
		t.Fatalf("clip = %+v, attendu un échec store_failed avec son message", j)
	}
	if r := e.next(); r.Task != nil {
		t.Errorf("le clip en échec ne repart pas en rendu : %+v", r)
	}
	e.media.failWith = nil
	if err := e.svc.Receive(context.Background(), a, task.Claim, bytes.NewReader(mp4("x"))); !errors.Is(err, domain.ErrClipClaimLost) {
		t.Errorf("la prise d'un clip en échec est perdue : err = %v", err)
	}
	if again := e.request(testMatch1, testMoment); !again.Created {
		t.Errorf("un clip en échec doit pouvoir se redemander : %+v", again)
	}
}

// attemptsOf rend les prises ratées d'un clip.
func (e *env) attemptsOf(id string) int {
	e.svc.mu.Lock()
	defer e.svc.mu.Unlock()
	j, _ := e.svc.findLocked(id)
	if j == nil {
		e.t.Fatalf("clip %s introuvable", id)
	}
	return j.Attempts
}

// Pendant toute la réception et le rangement, le clip est « en réception » : un rangement lent (verrou d'indexation) ne
// le fait pas reprendre par la surveillance, ni prendre par une page, ni compter une tentative.
func TestReceive_RangementLentNEstPasReprisParLaSurveillance(t *testing.T) {
	e := newEnv(t)
	a := e.request(testMatch1, testMoment).Job.ID
	task := e.next().Task
	e.media.entered, e.media.gate = make(chan struct{}), make(chan struct{})
	done := make(chan error, 1)
	go func() {
		err := e.svc.Receive(context.Background(), a, task.Claim, bytes.NewReader(mp4("rangement lent")))
		done <- err
	}()
	<-e.media.entered

	e.advance(10 * time.Minute) // bien au-delà de StaleAfter
	e.svc.Supervise(context.Background())
	e.game.Store(true) // une partie démarre : le rangement d'un fichier déjà reçu n'est pas abandonné
	e.svc.Supervise(context.Background())
	e.game.Store(false)
	if j := e.state().Jobs[0]; j.State != domain.ClipStateRunning {
		t.Fatalf("clip = %+v, attendu en cours (en réception)", j)
	}
	if n := e.attemptsOf(a); n != 0 {
		t.Errorf("%d tentatives comptées, attendu 0", n)
	}
	if r := e.next(); r.Task != nil || r.Wait != waitBusy {
		t.Errorf("aucune page ne reprend le clip en réception : %+v", r)
	}
	// Un second envoi de la même prise pendant la réception est refusé : il n'y a qu'une réception à la fois.
	if err := e.svc.Receive(context.Background(), a, task.Claim, bytes.NewReader(mp4("second"))); !errors.Is(err, domain.ErrClipClaimLost) {
		t.Errorf("second envoi : err = %v, attendu ErrClipClaimLost", err)
	}

	close(e.media.gate)
	if err := <-done; err != nil {
		t.Fatalf("Receive: %v", err)
	}
	if j := e.state().Jobs[0]; j.State != domain.ClipStateReady {
		t.Errorf("clip = %+v, attendu prêt", j)
	}
}

// Le drapeau de réception est retiré quel que soit le résultat : après un envoi refusé, la surveillance reprend la
// main sur une page muette, et le silence se compte depuis la fin de la réception, pas depuis son début.
func TestReceive_LeDrapeauEstRetireApresUnEnvoiRefuse(t *testing.T) {
	e := newEnv(t)
	a := e.request(testMatch1, testMoment).Job.ID
	task := e.next().Task
	e.advance(90 * time.Second)
	if err := e.svc.Receive(context.Background(), a, task.Claim, bytes.NewReader([]byte("pas un mp4 du tout"))); !errors.Is(err, domain.ErrClipBadType) {
		t.Fatalf("err = %v, attendu ErrClipBadType", err)
	}
	e.advance(90 * time.Second) // 3 min depuis la prise, 90 s depuis la fin de la réception
	e.svc.Supervise(context.Background())
	if n := e.attemptsOf(a); n != 0 {
		t.Fatalf("la page a donné signe de vie il y a 90 s : %d tentatives comptées", n)
	}
	e.advance(90 * time.Second)
	e.svc.Supervise(context.Background())
	if n := e.attemptsOf(a); n != 1 {
		t.Errorf("page muette depuis 3 min après la réception : %d tentatives, attendu 1", n)
	}
}

// Le rangement reçoit l'instant du moment sur l'horloge du match : la bibliothèque en tire la date du clip. Sans
// horloge lue, il n'en reçoit pas (la date du match seule sert alors).
func TestReceive_TransmetLInstantDuMomentAuRangement(t *testing.T) {
	for _, c := range []struct {
		name  string
		start *int64
	}{
		{"horloge lue", func() *int64 { v := int64(754_000); return &v }()},
		{"horloge absente", nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			e := newEnv(t)
			e.moment.StartMatchMs = c.start
			a := e.request(testMatch1, testMoment).Job.ID
			task := e.next().Task
			if err := e.svc.Receive(context.Background(), a, task.Claim, bytes.NewReader(mp4("contenu du clip"))); err != nil {
				t.Fatalf("Receive: %v", err)
			}
			got := e.media.lastReq.StartMatchMs
			switch {
			case c.start == nil && got != nil:
				t.Errorf("StartMatchMs = %d, attendu absent", *got)
			case c.start != nil && (got == nil || *got != *c.start):
				t.Errorf("StartMatchMs = %v, attendu %d", got, *c.start)
			}
		})
	}
}

// Un clip qui vient d'être rendu et rangé le dit une fois (la notification Windows du bureau) ; un rangement en échec
// ne dit rien.
func TestReceive_AnnonceLaFinDuRenduSeulementQuandLeClipEstPret(t *testing.T) {
	e := newEnv(t)
	finished := 0
	e.deps.RenderFinished = func(context.Context) { finished++ }
	e.svc.Bind(context.Background(), &e.wg, e.deps)
	a := e.request(testMatch1, testMoment).Job.ID
	task := e.next().Task

	e.media.failWith = errors.New("disque plein")
	if err := e.svc.Receive(context.Background(), a, task.Claim, bytes.NewReader(mp4("x"))); err == nil {
		t.Fatal("le rangement en échec doit remonter")
	}
	if finished != 0 {
		t.Fatalf("un clip en échec ne s'annonce pas : %d", finished)
	}

	b := e.request(testMatch1, "cc21").Job.ID
	task = e.next().Task
	e.media.failWith = nil
	if err := e.svc.Receive(context.Background(), b, task.Claim, bytes.NewReader(mp4("contenu"))); err != nil {
		t.Fatalf("Receive: %v", err)
	}
	if finished != 1 {
		t.Fatalf("la fin du rendu doit s'annoncer une fois : %d", finished)
	}
}

// Un dossier de réception qui ne se résout pas (profil du joueur inconnu) refuse la réception : aucun dossier n'est
// créé, aucun média n'est rangé.
func TestReceive_DossierDeReceptionIntrouvableRefuse(t *testing.T) {
	e := newEnv(t)
	e.deps.TempDir = func(context.Context, string, string) (string, error) {
		return "", errors.New("profil introuvable")
	}
	e.svc.Bind(context.Background(), &e.wg, e.deps)
	a := e.request(testMatch1, testMoment).Job.ID
	task := e.next().Task
	if err := e.svc.Receive(context.Background(), a, task.Claim, bytes.NewReader(mp4("x"))); err == nil {
		t.Fatal("la réception doit être refusée")
	}
	if e.media.ingested != 0 {
		t.Errorf("%d média(s) rangé(s), attendu 0", e.media.ingested)
	}
	if _, err := os.Stat(filepath.Join(e.dir, "captures")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("aucun dossier ne doit être créé : %v", err)
	}
}
