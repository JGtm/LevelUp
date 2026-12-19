package haloadapter

// map_image_test.go — Provider.FetchMapImage : la grande image et la miniature d'une carte, lues
// sur un faux Discovery et un faux CDN (aucun appel réseau réel).

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"levelup/go-api/internal/assets"
	"levelup/go-api/internal/platform/netguard"
)

// fauxDiscoveryEtCDN sert l'actif de carte (JSON de Discovery) et ses blobs. `fichiers` est la liste
// FileRelativePaths ; `blobs` associe un chemin de blob à son statut (200 : le contenu, sinon le
// statut). `appels` compte les requêtes vers les blobs.
func fauxDiscoveryEtCDN(t *testing.T, fichiers string, blobs map[string]int) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	var appels atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/versions/") {
			_, _ = w.Write([]byte(`{"AssetId":"map-1","VersionId":"ver-1","PublicName":"Streets","Description":"",` +
				`"Files":{"Prefix":"https://blobs.test/ugc/","FileRelativePaths":` + fichiers + `}}`))
			return
		}
		appels.Add(1)
		statut, ok := blobs[strings.TrimPrefix(r.URL.Path, "/ugc/")]
		if !ok {
			statut = http.StatusNotFound
		}
		if statut != http.StatusOK {
			w.WriteHeader(statut)
			return
		}
		_, _ = w.Write([]byte("octets-de-" + r.URL.Path))
	}))
	t.Cleanup(srv.Close)
	return srv, &appels
}

func TestFetchMapImage_GrandeImageEtMiniature(t *testing.T) {
	srv, _ := fauxDiscoveryEtCDN(t,
		`["images/thumbnail.png","images/hero.png","images/screenshot1.png"]`,
		map[string]int{"images/hero.png": 200, "images/thumbnail.png": 200})
	p := providerVers(srv).WithTokens(testTokens())

	grande, err := p.FetchMapImage(context.Background(), "map-1", "ver-1", true)
	if err != nil || string(grande) != "octets-de-/ugc/images/hero.png" {
		t.Errorf("grande image : (%q, %v), attendu le blob hero", grande, err)
	}
	mini, err := p.FetchMapImage(context.Background(), "map-1", "ver-1", false)
	if err != nil || string(mini) != "octets-de-/ugc/images/thumbnail.png" {
		t.Errorf("miniature : (%q, %v), attendu le blob thumbnail", mini, err)
	}
}

// Une carte qui ne publie pas la grande image, ou dont le blob est absent du CDN : l'image n'existe
// pas (nil, nil), ce n'est pas une panne.
func TestFetchMapImage_ImageAbsente(t *testing.T) {
	cas := map[string]struct {
		fichiers string
		blobs    map[string]int
		appels   int32
	}{
		"pas de grande image publiée": {`["images/thumbnail.png"]`, map[string]int{"images/thumbnail.png": 200}, 0},
		"blob 404":                    {`["images/hero.png"]`, map[string]int{"images/hero.png": http.StatusNotFound}, 1},
		"blob 410":                    {`["images/hero.png"]`, map[string]int{"images/hero.png": http.StatusGone}, 1},
	}
	for nom, c := range cas {
		srv, appels := fauxDiscoveryEtCDN(t, c.fichiers, c.blobs)
		got, err := providerVers(srv).WithTokens(testTokens()).FetchMapImage(context.Background(), "map-1", "ver-1", true)
		if got != nil || err != nil {
			t.Errorf("%s : (%q, %v), attendu nil, nil", nom, got, err)
		}
		if appels.Load() != c.appels {
			t.Errorf("%s : %d appel(s) au CDN, attendu %d", nom, appels.Load(), c.appels)
		}
	}
}

// Un CDN en panne (5xx) est une erreur, pas une absence : le cache ne mémorise pas ce refus.
func TestFetchMapImage_CDNEnPanne(t *testing.T) {
	srv, _ := fauxDiscoveryEtCDN(t, `["images/hero.png"]`, map[string]int{"images/hero.png": http.StatusServiceUnavailable})
	got, err := providerVers(srv).WithTokens(testTokens()).FetchMapImage(context.Background(), "map-1", "ver-1", true)
	if err == nil || got != nil {
		t.Errorf("(%q, %v), attendu une erreur", got, err)
	}
}

// Un actif inconnu de Discovery (404) : l'image n'existe pas.
func TestFetchMapImage_ActifInconnu(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	t.Cleanup(srv.Close)
	got, err := providerVers(srv).WithTokens(testTokens()).FetchMapImage(context.Background(), "map-1", "ver-1", true)
	if got != nil || err != nil {
		t.Errorf("(%q, %v), attendu nil, nil", got, err)
	}
}

// Démo : le garde refuse avant toute requête (Discovery comme CDN).
func TestFetchMapImage_Demo_AucuneRequete(t *testing.T) {
	var requetes atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { requetes.Add(1) }))
	t.Cleanup(srv.Close)
	netguard.SetOffline(true)
	t.Cleanup(func() { netguard.SetOffline(false) })

	_, err := providerVers(srv).WithTokens(testTokens()).FetchMapImage(context.Background(), "map-1", "ver-1", true)
	if !errors.Is(err, netguard.ErrOffline) {
		t.Errorf("erreur %v, attendu netguard.ErrOffline", err)
	}
	if requetes.Load() != 0 {
		t.Errorf("%d requête(s) émise(s) en démo, attendu 0", requetes.Load())
	}
}

// Une image au-delà du plafond des images de carte est refusée par la lecture elle-même : le CDN ne
// peut pas servir son corps entier (la lecture s'arrête au plafond), l'erreur se reconnaît par
// assets.ErrMapImageTooLarge, sans nouvelle tentative.
func TestFetchMapImage_ImageDemesuree(t *testing.T) {
	const total = 4 * assets.MapImageMaxBytes
	var requetes atomic.Int32
	var ecrits atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/versions/") {
			_, _ = w.Write([]byte(`{"AssetId":"map-1","VersionId":"ver-1","PublicName":"Streets","Description":"",` +
				`"Files":{"Prefix":"https://blobs.test/ugc/","FileRelativePaths":["images/hero.png"]}}`))
			return
		}
		requetes.Add(1)
		morceau := make([]byte, 64<<10)
		for ecrit := 0; ecrit < total; ecrit += len(morceau) {
			n, err := w.Write(morceau)
			ecrits.Add(int64(n))
			if err != nil {
				return
			}
			w.(http.Flusher).Flush()
		}
	}))
	t.Cleanup(srv.Close)
	got, err := providerVers(srv).WithTokens(testTokens()).FetchMapImage(context.Background(), "map-1", "ver-1", true)
	if !errors.Is(err, assets.ErrMapImageTooLarge) || got != nil {
		t.Fatalf("(%d octets, %v), attendu assets.ErrMapImageTooLarge", len(got), err)
	}
	if requetes.Load() != 1 {
		t.Errorf("%d requête(s) au CDN, attendu 1 (refus définitif)", requetes.Load())
	}
	if ecrits.Load() >= total {
		t.Errorf("le CDN a écrit %d octets sur %d : le corps n'a pas été borné", ecrits.Load(), total)
	}
}
