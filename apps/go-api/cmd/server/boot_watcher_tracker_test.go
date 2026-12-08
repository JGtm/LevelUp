package main

import (
	"bytes"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"levelup/go-api/internal/platform/auth"
)

func TestAdoptTracker(t *testing.T) {
	now := time.Now()
	consent := &auth.PoolSharing{Granted: true, DecidedAt: now}
	refuse := &auth.PoolSharing{Granted: false, DecidedAt: now}
	valide := func(xuid, gt string, ps *auth.PoolSharing) *auth.UserTokens {
		return &auth.UserTokens{XUID: xuid, Gamertag: gt, XSTSToken: "x", XSTSUserHash: "h",
			XSTSExpiresAt: now.Add(time.Hour), PoolSharing: ps}
	}
	perime := func(xuid, gt, rt string, ps *auth.PoolSharing) *auth.UserTokens {
		return &auth.UserTokens{XUID: xuid, Gamertag: gt, XSTSToken: "x", XSTSExpiresAt: now.Add(-time.Hour),
			OAuthRefreshToken: rt, PoolSharing: ps}
	}

	cas := []struct {
		nom      string
		all      map[string]*auth.UserTokens
		wantHow  trackerAdoption
		wantXUID string
	}{
		{"magasin vide", nil, trackerNone, ""},
		{"XSTS valide et consentant prioritaire sur un compte rafraîchissable", map[string]*auth.UserTokens{
			"1": perime("1", "a", "rt", consent), "2": valide("2", "b", consent)}, trackerValidXSTS, "2"},
		{"XSTS valide sans consentement : rien", map[string]*auth.UserTokens{
			"2": valide("2", "b", nil), "3": valide("3", "c", refuse)}, trackerNone, ""},
		{"XSTS valide d'un compte sans consentement : le compte consentant suivant", map[string]*auth.UserTokens{
			"1": valide("1", "a", refuse), "2": perime("2", "b", "rt", consent)}, trackerRefreshable, "2"},
		{"XSTS périmé et refresh token consentant : identité reprise", map[string]*auth.UserTokens{
			"1": perime("1", "a", "rt", consent)}, trackerRefreshable, "1"},
		{"sans consentement : rien", map[string]*auth.UserTokens{
			"1": perime("1", "a", "rt", refuse), "2": perime("2", "b", "rt", nil)}, trackerNone, ""},
		{"sans refresh token : rien", map[string]*auth.UserTokens{
			"1": perime("1", "a", "", consent)}, trackerNone, ""},
		{"choix stable : plus petit xuid", map[string]*auth.UserTokens{
			"9": perime("9", "z", "rt", consent), "3": perime("3", "c", "rt", consent)}, trackerRefreshable, "3"},
	}
	for _, c := range cas {
		t.Run(c.nom, func(t *testing.T) {
			got, how := adoptTracker(c.all)
			if how != c.wantHow {
				t.Fatalf("adoption = %d, attendu %d", how, c.wantHow)
			}
			if c.wantHow == trackerNone {
				if got != nil {
					t.Fatalf("aucun tracker attendu, reçu %+v", got)
				}
				return
			}
			if got.XSTSXUID != c.wantXUID || got.XSTSGamertag == "" {
				t.Fatalf("tracker = %q/%q, attendu le xuid %q", got.XSTSXUID, got.XSTSGamertag, c.wantXUID)
			}
			if c.wantHow == trackerRefreshable && (got.XSTSToken != "" || got.AccessToken != "") {
				t.Fatal("un tracker à rafraîchir ne porte aucun jeton")
			}
		})
	}
}

// trackerFixture ouvre un état de tracker et un magasin multi-utilisateur vides dans un dossier
// temporaire.
func trackerFixture(t *testing.T) (*auth.TokenStore, *auth.MultiUserTokenStore) {
	t.Helper()
	dir := t.TempDir()
	return auth.NewTokenStore(filepath.Join(dir, "watcher_tokens.json")),
		auth.NewMultiUserTokenStore(filepath.Join(dir, "watcher_tokens"))
}

func seedAccount(t *testing.T, multi *auth.MultiUserTokenStore, xuid, gt string, consent bool) {
	t.Helper()
	if err := multi.Upsert(&auth.UserTokens{XUID: xuid, Gamertag: gt, OAuthRefreshToken: "rt-" + xuid}); err != nil {
		t.Fatalf("seed %s: %v", xuid, err)
	}
	if consent {
		if err := multi.SetPoolSharing(xuid, true, auth.PoolSharingBasisUserChoice); err != nil {
			t.Fatalf("consentement %s: %v", xuid, err)
		}
	}
}

// TestResolveTracker_ConsentementRetireEntreDeuxDemarrages : le compte repris au premier démarrage
// ne sert plus de tracker au suivant dès que son propriétaire a retiré son accord, et son état
// n'est pas gardé sur disque.
func TestResolveTracker_ConsentementRetireEntreDeuxDemarrages(t *testing.T) {
	store, multi := trackerFixture(t)
	seedAccount(t, multi, "100", "Alice", true)

	first, ok := resolveTracker(store, multi)
	if !ok || first.XSTSXUID != "100" {
		t.Fatalf("premier démarrage : (%+v, %v), attendu le compte 100", first, ok)
	}
	if err := store.Save(first); err != nil { // l'état rangé par le premier démarrage
		t.Fatal(err)
	}

	if err := multi.SetPoolSharing("100", false, auth.PoolSharingBasisUserChoice); err != nil {
		t.Fatal(err)
	}
	second, ok := resolveTracker(store, multi)
	if ok && second.XSTSXUID != "" {
		t.Fatalf("second démarrage : le compte 100 a retiré son accord mais sert encore (%+v)", second)
	}
	if kept, _ := store.Load(); kept.XSTSXUID != "" || kept.XSTSGamertag != "" {
		t.Fatalf("l'état du tracker garde l'identité d'un compte sans accord : %+v", kept)
	}
}

// TestResolveTracker_EtatRangeSansEntreeNiDecision : un état rangé dont le compte n'a pas de
// fichier de jetons, ou pas de décision, ne sert pas (aucune décision vaut refus).
func TestResolveTracker_EtatRangeSansEntreeNiDecision(t *testing.T) {
	for nom, seed := range map[string]func(*auth.MultiUserTokenStore, *testing.T){
		"sans fichier":  func(*auth.MultiUserTokenStore, *testing.T) {},
		"sans décision": func(m *auth.MultiUserTokenStore, t *testing.T) { seedAccount(t, m, "100", "Alice", false) },
	} {
		t.Run(nom, func(t *testing.T) {
			store, multi := trackerFixture(t)
			seed(multi, t)
			if err := store.Save(&auth.StoredTokens{XSTSXUID: "100", XSTSGamertag: "Alice", XSTSToken: "x"}); err != nil {
				t.Fatal(err)
			}
			if got, ok := resolveTracker(store, multi); ok && got.XSTSXUID != "" {
				t.Fatalf("tracker servi sans accord enregistré : %+v", got)
			}
		})
	}
}

// TestResolveTracker_DeuxComptesMemeGamertag : le bon compte est pris par son xuid. L'état désigne
// le compte B (consentant) ; A, même gamertag et sans accord, ne doit ni être pris ni bloquer B.
// L'inverse (état sur B sans accord, A consentant) refuse : le gamertag ne désigne pas le compte.
func TestResolveTracker_DeuxComptesMemeGamertag(t *testing.T) {
	t.Run("etat sur le compte consentant", func(t *testing.T) {
		store, multi := trackerFixture(t)
		seedAccount(t, multi, "100", "Joueur", false)
		seedAccount(t, multi, "200", "Joueur", true)
		if err := store.Save(&auth.StoredTokens{XSTSXUID: "200", XSTSGamertag: "Joueur", XSTSToken: "x"}); err != nil {
			t.Fatal(err)
		}
		got, ok := resolveTracker(store, multi)
		if !ok || got.XSTSXUID != "200" {
			t.Fatalf("(%+v, %v), attendu le compte 200", got, ok)
		}
	})
	t.Run("etat sur le compte sans accord", func(t *testing.T) {
		store, multi := trackerFixture(t)
		seedAccount(t, multi, "100", "Joueur", true)
		seedAccount(t, multi, "200", "Joueur", false)
		if err := store.Save(&auth.StoredTokens{XSTSXUID: "200", XSTSGamertag: "Joueur", XSTSToken: "x"}); err != nil {
			t.Fatal(err)
		}
		got, ok := resolveTracker(store, multi)
		// Le compte 200 est refusé ; le compte consentant (100) est repris par adoption.
		if !ok || got.XSTSXUID != "100" {
			t.Fatalf("(%+v, %v), attendu le compte 100 : le 200 n'a pas d'accord", got, ok)
		}
	})
	t.Run("etat sans xuid", func(t *testing.T) {
		store, multi := trackerFixture(t)
		seedAccount(t, multi, "100", "Joueur", true)
		if err := store.Save(&auth.StoredTokens{XSTSGamertag: "Joueur", XSTSToken: "x"}); err != nil {
			t.Fatal(err)
		}
		got, ok := resolveTracker(store, multi)
		if !ok || got.XSTSXUID != "100" {
			t.Fatalf("état sans xuid : (%+v, %v), attendu l'adoption du compte 100 par son xuid", got, ok)
		}
	})
}

// capturerJournal redirige slog vers un tampon le temps du test.
func capturerJournal(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(prev) })
	return &buf
}

// N° 18 : un magasin de jetons illisible n'est pas un refus d'accord. Le suivi se désactive pour ce
// démarrage, l'état rangé reste intact, et le journal donne la vraie cause avec l'erreur.
func TestResolveTracker_MagasinIllisible_EtatConserveEtVraieCause(t *testing.T) {
	etat := &auth.StoredTokens{XSTSXUID: "100", XSTSGamertag: "Alice", XSTSToken: "x"}
	// La branche « balayage du dossier en erreur » (os.ReadDir) ne se provoque pas de façon portable :
	// sous Windows un dossier remplacé par un fichier se lit comme absent.
	cas := map[string]func(t *testing.T, store *auth.TokenStore, multi *auth.MultiUserTokenStore, dir string){
		// Le fichier du compte du tracker est corrompu : lecture en échec, ni accord ni refus.
		"fichier du compte corrompu": func(t *testing.T, _ *auth.TokenStore, multi *auth.MultiUserTokenStore, dir string) {
			seedAccount(t, multi, "100", "Alice", true)
			if err := os.WriteFile(filepath.Join(dir, "watcher_tokens", "100.json"), []byte("{pas du json"), 0o600); err != nil {
				t.Fatal(err)
			}
		},
	}
	for nom, preparer := range cas {
		t.Run(nom, func(t *testing.T) {
			dir := t.TempDir()
			store := auth.NewTokenStore(filepath.Join(dir, "watcher_tokens.json"))
			multi := auth.NewMultiUserTokenStore(filepath.Join(dir, "watcher_tokens"))
			if err := store.Save(etat); err != nil {
				t.Fatal(err)
			}
			preparer(t, store, multi, dir)
			journal := capturerJournal(t)

			if got, ok := resolveTracker(store, multi); ok {
				t.Fatalf("le suivi doit être désactivé pour ce démarrage, obtenu (%+v, true)", got)
			}
			kept, err := store.Load()
			if err != nil {
				t.Fatal(err)
			}
			if kept.XSTSXUID != "100" || kept.XSTSToken != "x" {
				t.Fatalf("l'état du tracker a été effacé sur une simple erreur de lecture : %+v", kept)
			}
			sortie := journal.String()
			if !strings.Contains(sortie, "lecture du magasin de jetons") || !strings.Contains(sortie, "err=") {
				t.Fatalf("le journal ne donne pas la cause de lecture avec err :\n%s", sortie)
			}
			if strings.Contains(sortie, "pas d'accord de mise en commun") {
				t.Fatalf("le journal annonce un refus d'accord à tort :\n%s", sortie)
			}
		})
	}
}

// N° 20 : des comptes connectés mais sans accord de mise en commun donnent un message distinct de
// celui des jetons expirés ; sans aucun compte, un troisième message.
func TestResolveTracker_SansCompteConsentant_MessageDAccordManquant(t *testing.T) {
	t.Run("comptes sans accord", func(t *testing.T) {
		store, multi := trackerFixture(t)
		seedAccount(t, multi, "100", "Alice", false)
		journal := capturerJournal(t)

		if got, ok := resolveTracker(store, multi); ok {
			t.Fatalf("(%+v, true) : aucun compte ne consent, le suivi ne doit pas démarrer", got)
		}
		sortie := journal.String()
		if !strings.Contains(sortie, "accord de mise en commun manquant") {
			t.Fatalf("journal sans le message d'accord manquant :\n%s", sortie)
		}
		if strings.Contains(sortie, "expirés") {
			t.Fatalf("le journal parle de jetons expirés alors que l'accord manque :\n%s", sortie)
		}
	})
	t.Run("aucun compte", func(t *testing.T) {
		store, multi := trackerFixture(t)
		journal := capturerJournal(t)

		if _, ok := resolveTracker(store, multi); ok {
			t.Fatal("aucun compte : le suivi ne doit pas démarrer")
		}
		if sortie := journal.String(); strings.Contains(sortie, "accord de mise en commun manquant") {
			t.Fatalf("aucun compte ne manque d'accord :\n%s", sortie)
		}
	})
}
