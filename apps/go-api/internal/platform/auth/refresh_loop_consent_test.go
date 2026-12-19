package auth

import (
	"bytes"
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// boucleConsentement prépare un tracker dont l'access_token est valide et le XSTS expiré : à chaque
// contrôle, la boucle utilise le jeton du compte (acquisition XSTS) sauf si l'accord manque. Le
// compte 111 porte un accord enregistré.
func boucleConsentement(t *testing.T) (*RefreshLoop, *MultiUserTokenStore, *int) {
	t.Helper()
	dir := t.TempDir()
	store := NewTokenStore(filepath.Join(dir, "watcher_tokens.json"))
	multi := NewMultiUserTokenStore(filepath.Join(dir, "watcher_tokens"))
	if err := store.Save(&StoredTokens{
		XSTSXUID: "111", XSTSGamertag: "Alice",
		AccessToken: "at", OAuthExpiresAt: time.Now().Add(time.Hour),
		XSTSExpiresAt: time.Now().Add(-time.Hour),
	}); err != nil {
		t.Fatal(err)
	}
	if err := multi.Upsert(&UserTokens{XUID: "111", Gamertag: "Alice", OAuthRefreshToken: "rt-1"}); err != nil {
		t.Fatal(err)
	}
	if err := multi.SetPoolSharing("111", true, PoolSharingBasisUserChoice); err != nil {
		t.Fatal(err)
	}
	acquisitions := new(int)
	rl := NewRefreshLoop(store, nil).WithMultiUserMirror(multi)
	rl.acquireXSTSFn = func(_ context.Context, _ string) (*XSTSResult, error) {
		*acquisitions++
		return &XSTSResult{Token: "x", UserHash: "u", Gamertag: "Alice", XUID: "111", NotAfter: time.Now().Add(time.Hour)}, nil
	}
	return rl, multi, acquisitions
}

// captureLogs redirige slog vers un tampon le temps du test.
func captureLogs(t *testing.T) *bytes.Buffer {
	t.Helper()
	var (
		mu  sync.Mutex
		buf bytes.Buffer
	)
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&lockedWriter{mu: &mu, w: &buf}, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(prev) })
	return &buf
}

type lockedWriter struct {
	mu *sync.Mutex
	w  *bytes.Buffer
}

func (l *lockedWriter) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.w.Write(p)
}

// Accord enregistré : la boucle rafraîchit comme avant.
func TestRefreshLoop_AccordEnregistre_RafraichitLeJeton(t *testing.T) {
	rl, _, acquisitions := boucleConsentement(t)
	if !rl.check(context.Background()) {
		t.Fatal("check a demandé l'arrêt alors que l'accord est enregistré")
	}
	if *acquisitions != 1 {
		t.Fatalf("acquisitions XSTS = %d, attendu 1", *acquisitions)
	}
}

// D-14 : l'accord est relu à chaque contrôle. Retiré en cours de route, le jeton n'est plus utilisé,
// la boucle s'arrête et le suivi en est prévenu, avec un journal qui dit la cause.
func TestRefreshLoop_AccordRetire_LeJetonNeSertPlusEtLeSuiviSArrete(t *testing.T) {
	rl, multi, acquisitions := boucleConsentement(t)
	logs := captureLogs(t)
	var perdu []string
	rl.WithConsentLost(func(xuid string) { perdu = append(perdu, xuid) })

	if !rl.check(context.Background()) {
		t.Fatal("premier contrôle : arrêt inattendu")
	}
	if err := multi.SetPoolSharing("111", false, PoolSharingBasisUserChoice); err != nil {
		t.Fatal(err)
	}
	if rl.check(context.Background()) {
		t.Fatal("accord retiré : check devait demander l'arrêt")
	}
	if *acquisitions != 1 {
		t.Fatalf("acquisitions XSTS = %d : le jeton a servi après le retrait", *acquisitions)
	}
	if len(perdu) != 1 || perdu[0] != "111" {
		t.Fatalf("callback d'accord perdu = %v, attendu [111]", perdu)
	}
	if !strings.Contains(logs.String(), "accord de mise en commun retiré") {
		t.Fatalf("journal sans la cause :\n%s", logs.String())
	}
}

// Le même contrôle s'applique à Run : la boucle rend la main d'elle-même après un retrait.
func TestRefreshLoop_Run_SArreteSurRetraitDAccord(t *testing.T) {
	rl, multi, _ := boucleConsentement(t)
	if err := multi.SetPoolSharing("111", false, PoolSharingBasisUserChoice); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() { defer close(done); rl.Run(context.Background()) }()
	attendreFin(t, done)
}

// Un fichier de jetons illisible n'est pas un retrait : pas d'arrêt, pas de callback, mais le jeton
// ne sert pas non plus ce tour-là (l'accord n'est pas prouvé), avec une erreur journalisée.
func TestRefreshLoop_AccordIllisible_PasDArretMaisPasDeJeton(t *testing.T) {
	rl, multi, acquisitions := boucleConsentement(t)
	logs := captureLogs(t)
	rl.WithConsentLost(func(string) { t.Error("callback d'accord perdu sur une simple erreur de lecture") })
	entries, _ := os.ReadDir(multi.dir)
	for _, e := range entries {
		if err := os.WriteFile(filepath.Join(multi.dir, e.Name()), []byte("{pas du json"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if !rl.check(context.Background()) {
		t.Fatal("une erreur de lecture ne doit pas arrêter la boucle")
	}
	if *acquisitions != 0 {
		t.Fatalf("acquisitions XSTS = %d : jeton utilisé sans accord prouvé", *acquisitions)
	}
	if !strings.Contains(logs.String(), "lecture de l'accord") || !strings.Contains(logs.String(), "err=") {
		t.Fatalf("journal sans la cause de lecture :\n%s", logs.String())
	}
}

// Un retrait efface tout de suite l'état du tracker rangé sur disque (XSTS, access_token, identité) :
// le jeton ne reste pas lisible jusqu'au démarrage suivant. Les jetons du compte lui-même, dans le
// magasin multi-utilisateur, restent intacts.
func TestRefreshLoop_AccordRetire_EffaceLEtatDuTrackerSurDisque(t *testing.T) {
	rl, multi, _ := boucleConsentement(t)
	if err := multi.SetPoolSharing("111", false, PoolSharingBasisUserChoice); err != nil {
		t.Fatal(err)
	}
	if rl.check(context.Background()) {
		t.Fatal("accord retiré : check devait demander l'arrêt")
	}
	etat, err := rl.store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if etat.AccessToken != "" || etat.XSTSToken != "" || etat.XSTSXUID != "" {
		t.Fatalf("état du tracker encore sur disque après le retrait : %+v", etat)
	}
	ut, err := multi.Load("111")
	if err != nil || ut.OAuthRefreshToken != "rt-1" {
		t.Fatalf("les jetons du compte ne doivent pas être touchés : %v %+v", err, ut)
	}
}
