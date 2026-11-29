package handlers_test

// assets_map_variants_route_test.go — routes /hero et /thumb des images de carte dérivées : forme des
// paramètres, statuts, en-têtes de cache. La source est une fausse porte qui enregistre les Ref.

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/go-chi/chi/v5"

	"levelup/go-api/internal/api/handlers"
	"levelup/go-api/internal/assets"
)

// refSource est une handlers.AssetSource qui rend une réponse programmée et note les références.
type refSource struct {
	mu   sync.Mutex
	refs []assets.Ref
	res  assets.Resolved
	err  error
}

func (s *refSource) Get(_ context.Context, ref assets.Ref, _ bool) (assets.Resolved, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.refs = append(s.refs, ref)
	return s.res, s.err
}

func (s *refSource) calls() []assets.Ref {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]assets.Ref(nil), s.refs...)
}

var jpegOctets = []byte{0xff, 0xd8, 0xff, 0xe0, 0x00, 0x10, 'J', 'F', 'I', 'F', 0x00, 0x01}

func jpegResolved() assets.Resolved {
	return assets.Resolved{Payload: assets.BinaryPayload{ContentType: assets.MimeImageJPEG, Bytes: jpegOctets}}
}

func newMapVariantRouter(src handlers.AssetSource) http.Handler {
	h := handlers.NewAssetHandler(src)
	r := chi.NewRouter()
	r.Get("/assets/maps/{title_id}/{map_id}/image", h.GetMapImage)
	r.Get("/assets/maps/{title_id}/{map_id}/hero", h.GetMapHero)
	r.Get("/assets/maps/{title_id}/{map_id}/thumb", h.GetMapThumb)
	return r
}

func heroPath(version string) string {
	p := "/assets/maps/halo_infinite/" + mapKnownID + "/hero"
	if version != "" {
		p += "?v=" + version
	}
	return p
}

const thumbPath = "/assets/maps/halo_infinite/" + mapKnownID + "/thumb"

// /hero exige ?v= : sans version ou avec une valeur qui n'est pas un UUID, 400 sans aucun appel.
func TestAssetRoutes_MapHero_VersionObligatoire(t *testing.T) {
	src := &refSource{res: jpegResolved()}
	r := newMapVariantRouter(src)
	for _, v := range []string{"", "x", "latest", mapKnownVersion + "0", "..", "%2F..%2Fsecret"} {
		if w := getPath(r, heroPath(v)); w.Code != http.StatusBadRequest {
			t.Errorf("v=%q : statut %d, attendu 400", v, w.Code)
		}
	}
	if got := len(src.calls()); got != 0 {
		t.Errorf("%d appel(s) de la source pour des v refusés, attendu 0", got)
	}
}

// 200 avec le JPEG, l'ETag fort et le cache d'un jour, puis 304 sur If-None-Match.
func TestAssetRoutes_MapHero_200Puis304(t *testing.T) {
	src := &refSource{res: jpegResolved()}
	r := newMapVariantRouter(src)

	w := getPath(r, heroPath(mapKnownVersion))
	if w.Code != http.StatusOK {
		t.Fatalf("statut %d, attendu 200", w.Code)
	}
	if got := w.Header().Get("Content-Type"); got != assets.MimeImageJPEG {
		t.Errorf("Content-Type %q, attendu %q", got, assets.MimeImageJPEG)
	}
	if got := w.Header().Get("Cache-Control"); got != "public, max-age=86400" {
		t.Errorf("Cache-Control %q, attendu public, max-age=86400", got)
	}
	etag := w.Header().Get("ETag")
	if etag == "" {
		t.Fatal("ETag absent")
	}
	if w.Body.Len() != len(jpegOctets) {
		t.Errorf("corps de %d octets, attendu %d", w.Body.Len(), len(jpegOctets))
	}

	req := httptest.NewRequest(http.MethodGet, heroPath(mapKnownVersion), nil)
	req.Header.Set("If-None-Match", etag)
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req)
	if w2.Code != http.StatusNotModified {
		t.Errorf("If-None-Match : statut %d, attendu 304", w2.Code)
	}

	refs := src.calls()
	want := assets.Ref{Kind: assets.KindMapHero, TitleID: "halo_infinite", ID: mapKnownID, Variant: mapKnownVersion}
	if len(refs) == 0 || refs[0] != want {
		t.Errorf("référence demandée %v, attendu %v", refs, want)
	}
}

// 404 (carte ou version inconnue, pas de grande image) et 502 (source en panne) ; mêmes statuts pour
// la vignette.
func TestAssetRoutes_MapVariants_404Et502(t *testing.T) {
	for _, tc := range []struct {
		name string
		path string
		err  error
		want int
	}{
		{"hero introuvable", heroPath(mapKnownVersion), assets.ErrNotFound, http.StatusNotFound},
		{"hero source en panne", heroPath(mapKnownVersion), assets.ErrUpstreamUnavailable, http.StatusBadGateway},
		{"thumb introuvable", thumbPath, assets.ErrNotFound, http.StatusNotFound},
		{"thumb source en panne", thumbPath, assets.ErrUpstreamUnavailable, http.StatusBadGateway},
	} {
		r := newMapVariantRouter(&refSource{err: tc.err})
		if w := getPath(r, tc.path); w.Code != tc.want {
			t.Errorf("%s : statut %d, attendu %d", tc.name, w.Code, tc.want)
		}
	}
}

// /thumb : pas de ?v= (ignoré, jamais dans la clé de cache), 200 avec ETag.
func TestAssetRoutes_MapThumb_SansVersion(t *testing.T) {
	src := &refSource{res: jpegResolved()}
	r := newMapVariantRouter(src)

	for _, path := range []string{thumbPath, thumbPath + "?v=" + mapKnownVersion, thumbPath + "?v=pas-un-uuid"} {
		w := getPath(r, path)
		if w.Code != http.StatusOK {
			t.Fatalf("%s : statut %d, attendu 200", path, w.Code)
		}
		if w.Header().Get("ETag") == "" {
			t.Errorf("%s : ETag absent", path)
		}
	}
	for _, ref := range src.calls() {
		want := assets.Ref{Kind: assets.KindMapThumb, TitleID: "halo_infinite", ID: mapKnownID}
		if ref != want {
			t.Errorf("référence %v, attendu %v (sans variante)", ref, want)
		}
	}
}

// Témoin : /image garde son comportement (kind miniature, ?v= facultatif mais validé).
func TestAssetRoutes_MapImage_InchangeeParLesRoutesDerivees(t *testing.T) {
	src := &refSource{res: jpegResolved()}
	r := newMapVariantRouter(src)

	if w := getPath(r, "/assets/maps/halo_infinite/"+mapKnownID+"/image"); w.Code != http.StatusOK {
		t.Errorf("sans v : statut %d, attendu 200", w.Code)
	}
	if w := getPath(r, mapImagePath("x")); w.Code != http.StatusBadRequest {
		t.Errorf("v invalide : statut %d, attendu 400", w.Code)
	}
	refs := src.calls()
	if len(refs) != 1 || refs[0].Kind != assets.KindMapImage || refs[0].Variant != "" {
		t.Errorf("références %v, attendu un seul appel KindMapImage sans variante", refs)
	}
}

// newGatedMapVariantRouter monte /hero et /thumb derrière la vraie porte et le catalogue de
// métadonnées (carte mapKnownID, version courante mapKnownVersion).
func newGatedMapVariantRouter(t *testing.T, spy *fsSpyResolver, trusted bool) http.Handler {
	t.Helper()
	h := handlers.NewAssetHandler(assets.NewGate(spy, mapCatalogFixture(t))).
		WithTrust(func(*http.Request) bool { return trusted })
	r := chi.NewRouter()
	r.Get("/assets/maps/{title_id}/{map_id}/hero", h.GetMapHero)
	r.Get("/assets/maps/{title_id}/{map_id}/thumb", h.GetMapThumb)
	return r
}

// Derrière la porte : une carte inventée ou une version inventée ne déclenche aucun appel sortant
// pour un anonyme ; la carte et la version du catalogue sont récupérées (grande image et vignette).
func TestAssetRoutes_MapVariants_PorteDuCatalogue(t *testing.T) {
	spy := &fsSpyResolver{store: assets.NewLocalFSStore(t.TempDir())}
	anon := newGatedMapVariantRouter(t, spy, false)

	inventee := "/assets/maps/halo_infinite/0f0e0d0c-0b0a-4908-8706-050403020101"
	for _, path := range []string{
		inventee + "/hero?v=" + mapKnownVersion,
		inventee + "/thumb",
		heroPath(mapNewVersion), // carte connue, version jamais jouée : pas pour un anonyme
	} {
		if w := getPath(anon, path); w.Code != http.StatusNotFound {
			t.Errorf("%s : statut %d, attendu 404", path, w.Code)
		}
	}
	if got := spy.fetches.Load(); got != 0 {
		t.Fatalf("%d appel(s) sortant(s) pour des références inventées, attendu 0", got)
	}

	for _, path := range []string{heroPath(mapKnownVersion), thumbPath} {
		if w := getPath(anon, path); w.Code != http.StatusFound {
			t.Errorf("%s : statut %d, attendu 302 (source factice)", path, w.Code)
		}
	}
	if got := spy.fetches.Load(); got != 2 {
		t.Errorf("%d appel(s) sortant(s), attendu 2 (grande image et vignette du catalogue)", got)
	}
}
