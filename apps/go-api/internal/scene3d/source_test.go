package scene3d

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"testing"

	"golang.org/x/time/rate"

	"levelup/go-api/internal/ctxkeys"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/platform/auth/tokencache"

	"github.com/JGtm/halo-api/haloapitest"
	"github.com/JGtm/halo-api/infinite"
)

// Données synthétiques : aucun identifiant réel.
const (
	joueurTest   = "1000000000000001"
	autreTest    = "1000000000000002"
	matchTest    = "00000000-0000-4000-8000-000000000001"
	carteTest    = "00000000-0000-4000-8000-0000000000a1"
	versionTest  = "00000000-0000-4000-8000-0000000000b1"
	spartanTest  = "spartan-synthetique"
	clearanceTst = "clearance-synthetique"
	// corpsNonCanonique : un JSON qu'un décodage suivi d'un réencodage ne rendrait pas à l'identique.
	corpsNonCanonique = "{ \"Z\" : 1,\n  \"A\" :  12345678901234567890, \"Nom\":\"caf\u00e9 \\u0041\" }\n"
)

func jetonsTest(*testing.T) TokenFunc {
	return func(context.Context, string) (*domain.HaloTokens, error) {
		return &domain.HaloTokens{SpartanToken: spartanTest, ClearanceToken: clearanceTst}, nil
	}
}

// sourceTest construit une source sur un enregistreur qui répond par repondre, sans attente de débit.
func sourceTest(tokens TokenFunc, repondre func(n int, req *http.Request) *http.Response) (*HaloSource, *haloapitest.Enregistreur) {
	e := &haloapitest.Enregistreur{Repondre: repondre}
	return NewHaloSource(SourceConfig{
		HTTP:    &http.Client{Transport: e},
		Tokens:  tokens,
		Limiter: rate.NewLimiter(rate.Inf, 1),
	}), e
}

func reponseFixe(code int, corps string) func(int, *http.Request) *http.Response {
	return func(int, *http.Request) *http.Response { return haloapitest.Reponse(code, corps) }
}

func entete(ligne, nom string) string {
	i := strings.Index(ligne, nom+"=")
	if i < 0 {
		return ""
	}
	reste := ligne[i+len(nom)+1:]
	if j := strings.IndexAny(reste, ";]"); j >= 0 {
		reste = reste[:j]
	}
	return reste
}

func TestMatchStats_OctetsIntactsEtJetonDuJoueur(t *testing.T) {
	s, e := sourceTest(jetonsTest(t), reponseFixe(200, corpsNonCanonique))
	got, err := s.MatchStats(WithPlayer(context.Background(), joueurTest), matchTest)
	if err != nil || string(got) != corpsNonCanonique {
		t.Fatalf("octets %q, erreur %v : attendu le corps du service à l'identique", got, err)
	}
	reqs := e.Requetes()
	if len(reqs) != 1 || !strings.Contains(reqs[0], "/matches/"+matchTest+"/stats") {
		t.Fatalf("requêtes = %q", reqs)
	}
	if entete(reqs[0], "X-343-Authorization-Spartan") != spartanTest || entete(reqs[0], "343-Clearance") != clearanceTst {
		t.Errorf("jetons absents de la requête : %s", reqs[0])
	}
}

func TestCustomization_OctetsIntactsVuePublique(t *testing.T) {
	s, e := sourceTest(jetonsTest(t), reponseFixe(200, corpsNonCanonique))
	got, err := s.Customization(WithPlayer(context.Background(), joueurTest), autreTest)
	if err != nil || string(got) != corpsNonCanonique {
		t.Fatalf("octets %q, erreur %v", got, err)
	}
	reqs := e.Requetes()
	if len(reqs) != 1 || !strings.Contains(reqs[0], "/players/xuid("+autreTest+")/customization?view=public") {
		t.Fatalf("requêtes = %q", reqs)
	}
	// Le jeton est celui du joueur de l'appel, pas celui du joueur dont on lit la personnalisation.
	if entete(reqs[0], "X-343-Authorization-Spartan") != spartanTest {
		t.Errorf("jeton absent : %s", reqs[0])
	}
}

func TestGameCMSFile_OctetsIntactsSousProgression(t *testing.T) {
	s, e := sourceTest(jetonsTest(t), reponseFixe(200, corpsNonCanonique))
	got, err := s.GameCMSFile(WithPlayer(context.Background(), joueurTest), "/Inventory/Armor/Themes/x.json")
	if err != nil || string(got) != corpsNonCanonique {
		t.Fatalf("octets %q, erreur %v", got, err)
	}
	reqs := e.Requetes()
	if len(reqs) != 1 || !strings.Contains(reqs[0], "gamecms-hacs.svc.") ||
		!strings.Contains(reqs[0], "/hi/progression/file/Inventory/Armor/Themes/x.json ") {
		t.Fatalf("requêtes = %q", reqs)
	}
	if entete(reqs[0], "X-343-Authorization-Spartan") != spartanTest {
		t.Errorf("jeton absent : %s", reqs[0])
	}
}

// mvarDiscovery : le DTO du Discovery d'une carte aux fichiers donnés.
func mvarDiscovery(prefixe string, fichiers ...string) string {
	quoted := make([]string, len(fichiers))
	for i, f := range fichiers {
		quoted[i] = fmt.Sprintf("%q", f)
	}
	return fmt.Sprintf(`{"AssetId":%q,"VersionId":%q,"Files":{"Prefix":%q,"FileRelativePaths":[%s]}}`,
		carteTest, versionTest, prefixe, strings.Join(quoted, ","))
}

func TestMapVariant_DiscoveryPuisBlobSansJeton(t *testing.T) {
	const prefixe = "https://blob.test.invalid/ugc/carte/"
	discovery := mvarDiscovery(prefixe, "images/a.png", "autre.mvar", "sous/Map.MVAR")
	s, e := sourceTest(jetonsTest(t), func(n int, _ *http.Request) *http.Response {
		if n == 1 {
			return haloapitest.Reponse(200, discovery)
		}
		return haloapitest.Reponse(200, corpsNonCanonique)
	})
	got, err := s.MapVariant(WithPlayer(context.Background(), joueurTest), carteTest, versionTest)
	if err != nil || string(got) != corpsNonCanonique {
		t.Fatalf("octets %q, erreur %v", got, err)
	}
	reqs := e.Requetes()
	if len(reqs) != 2 {
		t.Fatalf("requêtes = %q", reqs)
	}
	if !strings.Contains(reqs[0], "/Maps/"+carteTest+"/versions/"+versionTest+" ") ||
		entete(reqs[0], "X-343-Authorization-Spartan") != spartanTest {
		t.Errorf("Discovery : %s", reqs[0])
	}
	// map.mvar préféré (quelle que soit la casse) au premier .mvar ; le blob ne reçoit aucun jeton.
	if !strings.HasPrefix(reqs[1], "GET "+prefixe+"sous/Map.MVAR ") ||
		strings.Contains(reqs[1], "Spartan") || strings.Contains(reqs[1], "Clearance") {
		t.Errorf("blob : %s", reqs[1])
	}
}

func TestMapVariant_PremierMvarSansMapMvarEtCarteSansVariante(t *testing.T) {
	const prefixe = "https://blob.test.invalid/ugc/carte"
	s, e := sourceTest(jetonsTest(t), func(n int, _ *http.Request) *http.Response {
		if n == 1 {
			return haloapitest.Reponse(200, mvarDiscovery(prefixe, "a.png", "premier.mvar", "second.mvar"))
		}
		return haloapitest.Reponse(200, "x")
	})
	if _, err := s.MapVariant(WithPlayer(context.Background(), joueurTest), carteTest, ""); err != nil {
		t.Fatal(err)
	}
	reqs := e.Requetes()
	if !strings.Contains(reqs[0], "/Maps/"+carteTest+" ") || strings.Contains(reqs[0], "/versions/") {
		t.Errorf("sans version, la dernière publiée se lit : %s", reqs[0])
	}
	if !strings.HasPrefix(reqs[1], "GET "+prefixe+"/premier.mvar ") {
		t.Errorf("blob : %s", reqs[1])
	}

	s, e = sourceTest(jetonsTest(t), reponseFixe(200, mvarDiscovery(prefixe, "a.png")))
	_, err := s.MapVariant(WithPlayer(context.Background(), joueurTest), carteTest, versionTest)
	if !errors.Is(err, ErrNoMapVariant) || len(e.Requetes()) != 1 {
		t.Errorf("carte sans .mvar : erreur %v, %d requête(s)", err, len(e.Requetes()))
	}
}

func TestLecture_SansJoueurErreurTypeeSansRequete(t *testing.T) {
	s, e := sourceTest(jetonsTest(t), reponseFixe(200, "{}"))
	ctx := context.Background()
	for nom, appel := range map[string]func() ([]byte, error){
		"stats":   func() ([]byte, error) { return s.MatchStats(ctx, matchTest) },
		"mvar":    func() ([]byte, error) { return s.MapVariant(ctx, carteTest, versionTest) },
		"perso":   func() ([]byte, error) { return s.Customization(ctx, autreTest) },
		"gamecms": func() ([]byte, error) { return s.GameCMSFile(ctx, "a/b.json") },
	} {
		if _, err := appel(); !errors.Is(err, ErrNoPlayer) {
			t.Errorf("%s : erreur %v, attendu ErrNoPlayer", nom, err)
		}
	}
	if n := len(e.Requetes()); n != 0 {
		t.Errorf("%d requête(s) sans joueur", n)
	}
}

func TestLecture_SansJetonErreurTypeeSansRequete(t *testing.T) {
	cause := errors.New("pas de refresh token")
	cas := map[string]TokenFunc{
		"erreur du helper": func(context.Context, string) (*domain.HaloTokens, error) { return nil, cause },
		"jetons nil":       func(context.Context, string) (*domain.HaloTokens, error) { return nil, nil },
		"spartan vide":     func(context.Context, string) (*domain.HaloTokens, error) { return &domain.HaloTokens{}, nil },
	}
	for nom, tokens := range cas {
		s, e := sourceTest(tokens, reponseFixe(200, "{}"))
		_, err := s.MatchStats(WithPlayer(context.Background(), joueurTest), matchTest)
		if !errors.Is(err, ErrNoToken) {
			t.Errorf("%s : erreur %v, attendu ErrNoToken", nom, err)
		}
		if nom == "erreur du helper" && !errors.Is(err, cause) {
			t.Errorf("la cause du helper doit rester lisible : %v", err)
		}
		if n := len(e.Requetes()); n != 0 {
			t.Errorf("%s : %d requête(s) sans jeton", nom, n)
		}
	}
}

func TestLecture_JetonDuContexteDUnAutrePorteurIgnore(t *testing.T) {
	var demandes []string
	s, e := sourceTest(func(_ context.Context, xuid string) (*domain.HaloTokens, error) {
		demandes = append(demandes, xuid)
		return &domain.HaloTokens{SpartanToken: spartanTest}, nil
	}, reponseFixe(200, "{}"))
	// Un contexte de requête qui porte le jeton d'un AUTRE joueur.
	ctx := ctxAvecJetons(WithPlayer(context.Background(), joueurTest), "spartan-etranger", autreTest)
	if _, err := s.MatchStats(ctx, matchTest); err != nil {
		t.Fatal(err)
	}
	reqs := e.Requetes()
	if len(demandes) != 1 || demandes[0] != joueurTest {
		t.Errorf("jetons demandés pour %q, attendu le joueur de l'appel", demandes)
	}
	if strings.Contains(reqs[0], "spartan-etranger") || entete(reqs[0], "X-343-Authorization-Spartan") != spartanTest {
		t.Errorf("le jeton d'un autre joueur a servi : %s", reqs[0])
	}
}

func TestLecture_ArgumentsInvalidesSansRequete(t *testing.T) {
	s, e := sourceTest(jetonsTest(t), reponseFixe(200, "{}"))
	ctx := WithPlayer(context.Background(), joueurTest)
	var erreurs []error
	_, err := s.MatchStats(ctx, "pas-un-uuid")
	erreurs = append(erreurs, err)
	_, err = s.Customization(ctx, "  ")
	erreurs = append(erreurs, err)
	_, err = s.MapVariant(ctx, " ", "")
	erreurs = append(erreurs, err)
	for _, chemin := range []string{"", "/", "a/../b", "a?x=1", "a#f", `a\b`, "a\nb"} {
		_, err = s.GameCMSFile(ctx, chemin)
		erreurs = append(erreurs, err)
		if !errors.Is(err, ErrInvalidArgument) {
			t.Errorf("chemin %q : erreur %v, attendu ErrInvalidArgument", chemin, err)
		}
	}
	for i, err := range erreurs {
		if err == nil {
			t.Errorf("appel %d : erreur attendue", i)
		}
	}
	if n := len(e.Requetes()); n != 0 {
		t.Errorf("%d requête(s) pour des arguments invalides", n)
	}
}

// journalTest capture les enregistrements du journal par défaut le temps du test.
func journalTest(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	var mu sync.Mutex
	h := slog.NewTextHandler(&lockedWriter{w: &buf, mu: &mu}, &slog.HandlerOptions{Level: slog.LevelDebug})
	ancien := slog.Default()
	slog.SetDefault(slog.New(h))
	t.Cleanup(func() { slog.SetDefault(ancien) })
	return &buf
}

type lockedWriter struct {
	w  *bytes.Buffer
	mu *sync.Mutex
}

func (l *lockedWriter) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.w.Write(p)
}

func TestLecture_ErreurHTTPEnveloppeeEtJournaliseeSansJeton(t *testing.T) {
	journal := journalTest(t)
	s, _ := sourceTest(jetonsTest(t), reponseFixe(404, "absent"))
	_, err := s.MatchStats(WithPlayer(context.Background(), joueurTest), matchTest)
	var statut *infinite.HTTPError
	if !errors.As(err, &statut) || statut.StatusCode != 404 || !infinite.IsNotFound(err) {
		t.Fatalf("erreur %v : attendu un *HTTPError 404 lisible par errors.As", err)
	}
	if !strings.Contains(err.Error(), "scene3d: match_stats") {
		t.Errorf("erreur non enveloppée : %v", err)
	}
	sortie := journal.String()
	if !strings.Contains(sortie, "level=ERROR") || !strings.Contains(sortie, "scene3d: lecture de l'API Halo") ||
		!strings.Contains(sortie, "op=match_stats") || !strings.Contains(sortie, matchTest) {
		t.Errorf("journal : %s", sortie)
	}
	for _, secret := range []string{spartanTest, clearanceTst} {
		if strings.Contains(sortie, secret) || strings.Contains(err.Error(), secret) {
			t.Errorf("le jeton %q fuit dans le journal ou l'erreur", secret)
		}
	}
}

func TestLecture_SansJoueurEstJournalisee(t *testing.T) {
	journal := journalTest(t)
	s, _ := sourceTest(jetonsTest(t), reponseFixe(200, "{}"))
	if _, err := s.GameCMSFile(context.Background(), "a.json"); !errors.Is(err, ErrNoPlayer) {
		t.Fatal(err)
	}
	if !strings.Contains(journal.String(), "level=ERROR") || !strings.Contains(journal.String(), "op=gamecms_file") {
		t.Errorf("journal : %s", journal)
	}
}

// TestLecture_RefusDAuthentificationRejoueUneFoisAvecJetonFrais exerce le chemin de production : le
// helper canonique `tokencache` (cache, puis hook de re-dérivation) et son filet 401/403.
func TestLecture_RefusDAuthentificationRejoueUneFoisAvecJetonFrais(t *testing.T) {
	const xuid = "1000000000000099"
	tokencache.SetCachedPlayerTokens(xuid, &domain.HaloTokens{SpartanToken: "vieux-spartan"})
	var derivations int
	tokencache.SetPlayerTokenRefresher(func(_ context.Context, id string) (*domain.HaloTokens, error) {
		derivations++
		if id != xuid {
			t.Errorf("re-dérivation pour %q, attendu %q", id, xuid)
		}
		return &domain.HaloTokens{SpartanToken: "nouveau-spartan"}, nil
	})
	t.Cleanup(func() {
		tokencache.SetPlayerTokenRefresher(nil)
		tokencache.InvalidateCachedPlayerTokens(xuid)
	})

	e := &haloapitest.Enregistreur{Repondre: func(n int, _ *http.Request) *http.Response {
		if n == 1 {
			return haloapitest.Reponse(401, "expiré")
		}
		return haloapitest.Reponse(200, corpsNonCanonique)
	}}
	// Jetons par défaut : le helper canonique de production.
	s := NewHaloSource(SourceConfig{HTTP: &http.Client{Transport: e}, Limiter: rate.NewLimiter(rate.Inf, 1)})
	got, err := s.MatchStats(WithPlayer(context.Background(), xuid), matchTest)
	if err != nil || string(got) != corpsNonCanonique {
		t.Fatalf("octets %q, erreur %v", got, err)
	}
	reqs := e.Requetes()
	if len(reqs) != 2 || derivations != 1 {
		t.Fatalf("%d requête(s), %d re-dérivation(s) : attendu 2 et 1", len(reqs), derivations)
	}
	if entete(reqs[0], "X-343-Authorization-Spartan") != "vieux-spartan" ||
		entete(reqs[1], "X-343-Authorization-Spartan") != "nouveau-spartan" {
		t.Errorf("jetons des deux essais : %q", reqs)
	}
}

func TestLecture_SecondRefusDAuthentificationRendLErreur(t *testing.T) {
	const xuid = "1000000000000098"
	tokencache.SetCachedPlayerTokens(xuid, &domain.HaloTokens{SpartanToken: "vieux-spartan"})
	tokencache.SetPlayerTokenRefresher(func(context.Context, string) (*domain.HaloTokens, error) {
		return &domain.HaloTokens{SpartanToken: "nouveau-spartan"}, nil
	})
	t.Cleanup(func() {
		tokencache.SetPlayerTokenRefresher(nil)
		tokencache.InvalidateCachedPlayerTokens(xuid)
	})
	e := &haloapitest.Enregistreur{Repondre: reponseFixe(403, "refusé")}
	s := NewHaloSource(SourceConfig{HTTP: &http.Client{Transport: e}, Limiter: rate.NewLimiter(rate.Inf, 1)})
	_, err := s.Customization(WithPlayer(context.Background(), xuid), autreTest)
	if !infinite.IsAuthError(err) || len(e.Requetes()) != 2 {
		t.Errorf("erreur %v, %d requête(s) : attendu un refus d'authentification après UN seul rejeu", err, len(e.Requetes()))
	}
}

// ctxAvecJetons rend un contexte qui porte, comme celui d'une requête, le jeton spartan du porteur.
func ctxAvecJetons(ctx context.Context, spartan, porteur string) context.Context {
	return ctxkeys.WithHaloAuth(ctx, &domain.HaloTokens{SpartanToken: spartan}, porteur)
}

// TestMapVariant_RefusDuBlobHorsDuRejeu : le blob UGC est public et sans jeton, son 401/403 ne dit rien
// des jetons du joueur : ni invalidation du cache, ni re-dérivation, ni second essai.
func TestMapVariant_RefusDuBlobHorsDuRejeu(t *testing.T) {
	for _, code := range []int{401, 403} {
		const xuid = "1000000000000097"
		tokencache.SetCachedPlayerTokens(xuid, &domain.HaloTokens{SpartanToken: "spartan-en-cache"})
		var derivations int
		tokencache.SetPlayerTokenRefresher(func(context.Context, string) (*domain.HaloTokens, error) {
			derivations++
			return &domain.HaloTokens{SpartanToken: "autre"}, nil
		})
		t.Cleanup(func() {
			tokencache.SetPlayerTokenRefresher(nil)
			tokencache.InvalidateCachedPlayerTokens(xuid)
		})
		journal := journalTest(t)
		e := &haloapitest.Enregistreur{Repondre: func(n int, _ *http.Request) *http.Response {
			if n == 1 {
				return haloapitest.Reponse(200, mvarDiscovery("https://blob.test.invalid/ugc/carte", "map.mvar"))
			}
			return haloapitest.Reponse(code, "refusé")
		}}
		s := NewHaloSource(SourceConfig{HTTP: &http.Client{Transport: e}, Limiter: rate.NewLimiter(rate.Inf, 1)})
		_, err := s.MapVariant(WithPlayer(context.Background(), xuid), carteTest, versionTest)
		var statut *infinite.HTTPError
		if !errors.As(err, &statut) || statut.StatusCode != code || !strings.Contains(err.Error(), "scene3d: map_variant") {
			t.Fatalf("%d : erreur %v, attendu le *HTTPError enveloppé", code, err)
		}
		if derivations != 0 || len(e.Requetes()) != 2 {
			t.Errorf("%d : %d re-dérivation(s), %d requête(s) : attendu 0 et 2", code, derivations, len(e.Requetes()))
		}
		if tokencache.GetCachedPlayerTokens(xuid) == nil {
			t.Errorf("%d : le cache de jetons du joueur a été invalidé", code)
		}
		if !strings.Contains(journal.String(), "level=ERROR") || !strings.Contains(journal.String(), "op=map_variant") {
			t.Errorf("%d : journal : %s", code, journal)
		}
	}
}

func TestGameCMSFile_CheminsRefusesSansRequete(t *testing.T) {
	s, e := sourceTest(jetonsTest(t), reponseFixe(200, "{}"))
	ctx := WithPlayer(context.Background(), joueurTest)
	for _, chemin := range []string{
		"%2e%2e/secret", "a/%2E%2e/b", "a/%2e/b", "a%2fb", "a%00b", "100%", "%25",
		"..", "a/..", "../a", ".", "a/./b", "./a", "/./a", "a//..",
	} {
		if _, err := s.GameCMSFile(ctx, chemin); !errors.Is(err, ErrInvalidArgument) {
			t.Errorf("chemin %q : erreur %v, attendu ErrInvalidArgument", chemin, err)
		}
	}
	// Un nom qui contient des points reste un nom de fichier.
	if _, err := s.GameCMSFile(ctx, "Inventory/Armor/v1.2/x..json"); err != nil {
		t.Errorf("chemin légitime refusé : %v", err)
	}
	if n := len(e.Requetes()); n != 1 {
		t.Errorf("%d requête(s) : attendu 1, celle du chemin légitime", n)
	}
}

func TestMapVariant_IdentifiantsRefusesSansRequete(t *testing.T) {
	s, e := sourceTest(jetonsTest(t), reponseFixe(200, "{}"))
	ctx := WithPlayer(context.Background(), joueurTest)
	for _, id := range []string{".", "..", "a/b", `a\b`, "a%2fb", "%2e%2e", "../x"} {
		if _, err := s.MapVariant(ctx, id, versionTest); !errors.Is(err, ErrInvalidArgument) {
			t.Errorf("assetID %q : erreur %v, attendu ErrInvalidArgument", id, err)
		}
		if _, err := s.MapVariant(ctx, carteTest, id); !errors.Is(err, ErrInvalidArgument) {
			t.Errorf("versionID %q : erreur %v, attendu ErrInvalidArgument", id, err)
		}
	}
	if _, err := s.MapVariant(ctx, "..", ".."); !errors.Is(err, ErrInvalidArgument) {
		t.Errorf("deux identifiants « .. » : erreur %v", err)
	}
	if n := len(e.Requetes()); n != 0 {
		t.Errorf("%d requête(s) pour des identifiants refusés", n)
	}
}
