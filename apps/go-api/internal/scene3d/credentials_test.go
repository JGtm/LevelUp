package scene3d

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/JGtm/halo-api/haloapitest"

	"levelup/go-api/internal/ctxkeys"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/platform/auth/tokencache"
	"levelup/go-api/internal/platform/netguard"
)

// Données synthétiques : aucun identifiant réel.
const (
	joueurTest  = "1000000000000001"
	spartanTest = "spartan-synthetique"
	clearTest   = "clearance-synthetique"
)

func jetonsTest(*testing.T) TokenFunc {
	return func(context.Context, string) (*domain.HaloTokens, error) {
		return &domain.HaloTokens{SpartanToken: spartanTest, ClearanceToken: clearTest}, nil
	}
}

// armerHorsLigne coupe les sorties tierces (mode démo) le temps du test.
func armerHorsLigne(t *testing.T) {
	t.Helper()
	netguard.SetOffline(true)
	t.Cleanup(func() { netguard.SetOffline(false) })
}

// serveurCompteur rend un serveur qui compte les requêtes reçues.
func serveurCompteur(t *testing.T) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	var n atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		n.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)
	return srv, &n
}

func get(t *testing.T, c *http.Client, url string) (*http.Response, error) {
	t.Helper()
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	return c.Do(req)
}

// La garde réseau vit dans le Transport du client prêté à la scène : une sortie refusée l'est par CE client,
// sans requête. Rouge si la garde quitte le Transport (la scène émet par `client.Do`, pas par un Doer).
func TestNewHTTPClient_LaGardeRefuseUneSortieHorsLigne(t *testing.T) {
	srv, hits := serveurCompteur(t)
	client := NewHTTPClient(nil)

	resp, err := get(t, client, srv.URL)
	if err != nil {
		t.Fatalf("en ligne : %v", err)
	}
	_ = resp.Body.Close()
	if hits.Load() != 1 {
		t.Fatalf("en ligne : %d requête(s) reçue(s), attendu 1", hits.Load())
	}

	armerHorsLigne(t)
	if resp, err = get(t, client, srv.URL); err == nil {
		_ = resp.Body.Close()
		t.Fatal("hors ligne : la requête devait être refusée")
	}
	if !errors.Is(err, netguard.ErrOffline) {
		t.Errorf("erreur %v, attendu netguard.ErrOffline", err)
	}
	if hits.Load() != 1 {
		t.Errorf("hors ligne : %d requête(s) reçue(s), attendu aucune de plus", hits.Load())
	}
}

// Une redirection suivie repasse par le Transport, donc par la garde.
func TestNewHTTPClient_LaGardeVoitLesRedirections(t *testing.T) {
	srv, hits := serveurCompteur(t)
	rec := &haloapitest.Enregistreur{Repondre: func(n int, req *http.Request) *http.Response {
		if n == 1 {
			armerHorsLigne(t) // la sortie se coupe entre la requête et sa redirection
			return haloapitest.Reponse(http.StatusFound, "", "Location", srv.URL)
		}
		return haloapitest.Reponse(http.StatusOK, "")
	}}
	base := &http.Client{Transport: rec}
	client := NewHTTPClient(base)
	netguard.SetOffline(false)
	resp, err := get(t, client, "http://origine.invalid/")
	if err == nil {
		_ = resp.Body.Close()
		t.Fatal("la redirection devait être refusée par la garde")
	}
	if !errors.Is(err, netguard.ErrOffline) || hits.Load() != 0 {
		t.Errorf("erreur %v, %d requête(s) reçue(s) : attendu netguard.ErrOffline et aucune requête", err, hits.Load())
	}
}

func TestNewHTTPClient_NeModifiePasLeClientDeBase(t *testing.T) {
	base := &http.Client{Transport: &haloapitest.Enregistreur{}}
	c := NewHTTPClient(base)
	if _, ok := c.Transport.(gardeTransport); !ok {
		t.Errorf("transport %T, attendu la garde", c.Transport)
	}
	if _, ok := base.Transport.(gardeTransport); ok {
		t.Error("le client de base ne doit pas être modifié")
	}
	if NewHTTPClient(nil).Timeout != delaiLecture {
		t.Error("sans client de base, le délai de lecture s'applique")
	}
}

func TestJetonsDuJoueur_SansJoueurErreurTypee(t *testing.T) {
	if _, err := jetonsDuJoueur(context.Background(), jetonsTest(t)); !errors.Is(err, ErrNoPlayer) {
		t.Errorf("erreur %v, attendu ErrNoPlayer", err)
	}
}

func TestJetonsDuJoueur_SansJetonErreurTypee(t *testing.T) {
	ctx := WithPlayer(context.Background(), joueurTest)
	echec := errors.New("pas de jeton")
	_, err := jetonsDuJoueur(ctx, func(context.Context, string) (*domain.HaloTokens, error) { return nil, echec })
	if !errors.Is(err, ErrNoToken) || !errors.Is(err, echec) {
		t.Errorf("erreur %v, attendu ErrNoToken enveloppant la cause", err)
	}
	_, err = jetonsDuJoueur(ctx, func(context.Context, string) (*domain.HaloTokens, error) {
		return &domain.HaloTokens{}, nil
	})
	if !errors.Is(err, ErrNoToken) {
		t.Errorf("jeton vide : erreur %v, attendu ErrNoToken", err)
	}
}

func TestJetonsDuJoueur_JetonsDuJoueurDeLAppel(t *testing.T) {
	var demande string
	ctx := WithPlayer(context.Background(), joueurTest)
	j, err := jetonsDuJoueur(ctx, func(_ context.Context, xuid string) (*domain.HaloTokens, error) {
		demande = xuid
		return &domain.HaloTokens{SpartanToken: spartanTest, ClearanceToken: clearTest}, nil
	})
	if err != nil || j.SpartanToken != spartanTest || j.ClearanceToken != clearTest || demande != joueurTest {
		t.Errorf("jetons %+v, erreur %v, joueur demandé %q", j, err, demande)
	}
}

// Des jetons posés dans le contexte pour un AUTRE porteur ne servent jamais : on relit ceux du joueur de l'appel.
func TestJetonsDuJoueur_JetonsDUnAutrePorteurIgnores(t *testing.T) {
	ctx := ctxkeys.WithHaloAuth(WithPlayer(context.Background(), joueurTest), &domain.HaloTokens{SpartanToken: "etranger"}, "1000000000000002")
	j, err := jetonsDuJoueur(ctx, jetonsTest(t))
	if err != nil || j.SpartanToken != spartanTest {
		t.Errorf("jetons %+v, erreur %v : attendu ceux du joueur de l'appel", j, err)
	}
}

func TestEstRefusAuth(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want bool
	}{
		{errors.New("register m: match data: Halo service returned HTTP 401"), true},
		{errors.New("register m: summary: Halo service returned HTTP 403"), true},
		{errors.New("register m: match data: Halo service returned HTTP 500"), false},
		{errors.New("autre"), false},
		{nil, false},
	} {
		if got := estRefusAuth(tc.err); got != tc.want {
			t.Errorf("estRefusAuth(%v) = %v, attendu %v", tc.err, got, tc.want)
		}
	}
}

// poserJetonsEtHook arme le cache de jetons du joueur et la re-dérivation de production (hooks de `tokencache`).
func poserJetonsEtHook(t *testing.T, xuid string, derivations *int) {
	t.Helper()
	tokencache.SetCachedPlayerTokens(xuid, &domain.HaloTokens{SpartanToken: "vieux-spartan"})
	tokencache.SetPlayerTokenRefresher(func(_ context.Context, id string) (*domain.HaloTokens, error) {
		*derivations++
		if id != xuid {
			t.Errorf("re-dérivation pour %q, attendu %q", id, xuid)
		}
		return &domain.HaloTokens{SpartanToken: "nouveau-spartan"}, nil
	})
	t.Cleanup(func() {
		tokencache.SetPlayerTokenRefresher(nil)
		tokencache.InvalidateCachedPlayerTokens(xuid)
	})
}

// Un refus 401 ou 403 rejoue l'enregistrement UNE fois, avec le jeton frais du même joueur.
func TestAvecFiletAuth_RefusRejoueUneFoisAvecJetonFrais(t *testing.T) {
	const xuid = "1000000000000099"
	var derivations int
	poserJetonsEtHook(t, xuid, &derivations)

	var vus []string
	err := avecFiletAuth(WithPlayer(context.Background(), xuid), func(ctx context.Context) error {
		j, err := jetonsDuJoueur(ctx, nil)
		if err != nil {
			return err
		}
		vus = append(vus, j.SpartanToken)
		if len(vus) == 1 {
			return errors.New("register: match data: Halo service returned HTTP 401")
		}
		return nil
	})
	if err != nil {
		t.Fatalf("erreur %v", err)
	}
	if len(vus) != 2 || vus[0] != "vieux-spartan" || vus[1] != "nouveau-spartan" || derivations != 1 {
		t.Errorf("jetons des essais %v, %d re-dérivation(s) : attendu [vieux nouveau] et 1", vus, derivations)
	}
}

func TestAvecFiletAuth_SecondRefusRendLErreurEtAutreErreurNeRejouePas(t *testing.T) {
	const xuid = "1000000000000098"
	var derivations int
	poserJetonsEtHook(t, xuid, &derivations)
	ctx := WithPlayer(context.Background(), xuid)

	essais := 0
	err := avecFiletAuth(ctx, func(context.Context) error {
		essais++
		return errors.New("Halo service returned HTTP 403")
	})
	if err == nil || essais != 2 {
		t.Errorf("erreur %v, %d essai(s) : attendu un refus après UN seul rejeu", err, essais)
	}

	essais = 0
	err = avecFiletAuth(ctx, func(context.Context) error {
		essais++
		return errors.New("Halo service returned HTTP 500")
	})
	if err == nil || essais != 1 {
		t.Errorf("erreur %v, %d essai(s) : une autre erreur ne se rejoue pas", err, essais)
	}
}

func TestAvecFiletAuth_SansJoueurNeRejoueRien(t *testing.T) {
	essais := 0
	err := avecFiletAuth(context.Background(), func(ctx context.Context) error {
		essais++
		_, err := jetonsDuJoueur(ctx, jetonsTest(t))
		return err
	})
	if !errors.Is(err, ErrNoPlayer) || essais != 1 {
		t.Errorf("erreur %v, %d essai(s) : attendu ErrNoPlayer et un seul essai", err, essais)
	}
}
