package clips

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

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

	res, err := e.svc.Receive(context.Background(), a, task.Claim, bytes.NewReader(mp4("contenu du clip")))
	if err != nil {
		t.Fatalf("Receive: %v", err)
	}
	if !res.Created || res.MediaPath == "" || res.SizeBytes != int64(len(mp4("contenu du clip"))) {
		t.Errorf("réponse = %+v", res)
	}
	req := e.media.lastReq
	if req.MatchID != testMatch1 || req.MomentID != testMoment || req.XUID != testXUID || req.PlayerSlug != testPlayer || req.TitleSlug != testTitle {
		t.Errorf("le média doit être rattaché au match, au joueur et au moment : %+v", req)
	}
	if !strings.HasSuffix(req.Stem, testMoment) {
		t.Errorf("nom = %q", req.Stem)
	}
	j := e.state().Jobs[0]
	if j.State != domain.ClipStateReady || j.MediaPath != res.MediaPath || j.FinishedAt == nil {
		t.Errorf("clip = %+v, attendu prêt", j)
	}
	if stored != 1 {
		t.Errorf("la galerie doit être prévenue une fois : %d", stored)
	}
	if left := restants(t, e); len(left) != 0 {
		t.Errorf("aucun fichier temporaire ne doit rester : %v", left)
	}
}

// Un contenu identique, reçu pour un autre clip, ne crée pas un second média : le clip est prêt sur le média existant.
func TestReceive_MemeContenuUnSeulMedia(t *testing.T) {
	e := newEnv(t)
	a := e.request(testMatch1, "bb11").Job.ID
	b := e.request(testMatch1, "bb12").Job.ID
	first := e.next().Task
	r1, err := e.svc.Receive(context.Background(), a, first.Claim, bytes.NewReader(mp4("identique")))
	if err != nil || !r1.Created {
		t.Fatalf("premier envoi = %+v, %v", r1, err)
	}
	second := e.next().Task
	if second == nil || second.JobID != b {
		t.Fatalf("second = %+v", second)
	}
	r2, err := e.svc.Receive(context.Background(), b, second.Claim, bytes.NewReader(mp4("identique")))
	if err != nil {
		t.Fatal(err)
	}
	if r2.Created || r2.MediaPath != r1.MediaPath {
		t.Errorf("second envoi = %+v, attendu le média existant %s sans création", r2, r1.MediaPath)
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
	if _, err := e.svc.Receive(context.Background(), a, task.Claim, bytes.NewReader(big)); !errors.Is(err, domain.ErrClipTooLarge) {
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
	if _, err := e.svc.Receive(context.Background(), a, task.Claim, bytes.NewReader(exact)); err != nil {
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
			if _, err := e.svc.Receive(context.Background(), a, task.Claim, bytes.NewReader(body)); !errors.Is(err, domain.ErrClipBadType) {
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
	if _, err := e.svc.Receive(context.Background(), a, "autre-prise", bytes.NewReader(mp4("x"))); !errors.Is(err, domain.ErrClipClaimLost) {
		t.Errorf("prise étrangère : err = %v", err)
	}
	if _, err := e.svc.Receive(context.Background(), "inconnu", task.Claim, bytes.NewReader(mp4("x"))); !errors.Is(err, domain.ErrClipNotFound) {
		t.Errorf("clip inconnu : err = %v", err)
	}
	if _, err := e.svc.Cancel(context.Background(), a); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.Receive(context.Background(), a, task.Claim, bytes.NewReader(mp4("x"))); !errors.Is(err, domain.ErrClipClaimLost) {
		t.Errorf("clip annulé : err = %v", err)
	}
	if left := restants(t, e); len(left) != 0 {
		t.Errorf("fichier laissé : %v", left)
	}
}

// Un échec de rangement supprime le fichier temporaire et laisse le clip en cours : la page peut renvoyer.
func TestReceive_EchecDeRangement(t *testing.T) {
	e := newEnv(t)
	e.media.failWith = errors.New("shared_social verrouillée")
	a := e.request(testMatch1, testMoment).Job.ID
	task := e.next().Task
	if _, err := e.svc.Receive(context.Background(), a, task.Claim, bytes.NewReader(mp4("x"))); err == nil {
		t.Fatal("l'échec de rangement doit remonter")
	}
	if left := restants(t, e); len(left) != 0 {
		t.Errorf("fichier laissé : %v", left)
	}
	if j := e.state().Jobs[0]; j.State != domain.ClipStateRunning {
		t.Errorf("clip = %+v", j)
	}
	e.media.failWith = nil
	if _, err := e.svc.Receive(context.Background(), a, task.Claim, bytes.NewReader(mp4("x"))); err != nil {
		t.Errorf("le renvoi doit aboutir : %v", err)
	}
}

// Un clip prêt dont l'utilisateur a supprimé le média se redemande ; tant que le média existe, c'est un doublon.
func TestRequest_ClipPretSupprimeSeRedemande(t *testing.T) {
	e := newEnv(t)
	a := e.request(testMatch1, testMoment).Job.ID
	task := e.next().Task
	if _, err := e.svc.Receive(context.Background(), a, task.Claim, bytes.NewReader(mp4("x"))); err != nil {
		t.Fatal(err)
	}
	if dup := e.request(testMatch1, testMoment); dup.Created {
		t.Fatalf("média présent : doublon attendu, %+v", dup)
	}
	e.media.present = false
	if again := e.request(testMatch1, testMoment); !again.Created {
		t.Errorf("média supprimé : le clip doit se redemander, %+v", again)
	}
}
