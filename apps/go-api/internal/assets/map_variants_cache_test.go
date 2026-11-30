package assets

// map_variants_cache_test.go — le cache disque des images de carte dérivées : chemins, version
// jouée, verdicts du catalogue, concurrence, démo, image locale curée.

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"

	"levelup/go-api/internal/platform/netguard"
)

func TestLocalFSStore_Path_ImagesDeCarteDerivees(t *testing.T) {
	s := NewLocalFSStore("cache")
	hero, err := s.Path(Ref{Kind: KindMapHero, TitleID: "halo_infinite", ID: "map-1", Variant: "ver-1"})
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join("cache", "map-hero", "halo_infinite", "map-1.ver-1.jpg"); hero != want {
		t.Errorf("grande image : %q, attendu %q", hero, want)
	}
	thumb, err := s.Path(Ref{Kind: KindMapThumb, TitleID: "halo_infinite", ID: "map-1"})
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join("cache", "map-thumb", "halo_infinite", "map-1.jpg"); thumb != want {
		t.Errorf("vignette : %q, attendu %q", thumb, want)
	}
}

// Les octets persistés d'une image dérivée sont relus avec leur type JPEG.
func TestLocalFSStore_ImageDerivee_PersistEtRelecture(t *testing.T) {
	s := NewLocalFSStore(t.TempDir())
	ref := Ref{Kind: KindMapHero, TitleID: "halo_infinite", ID: "map-1", Variant: "ver-1"}
	if err := s.PersistBinary(context.Background(), ref, BinaryPayload{Bytes: jpegFixture(t, 40, 20)}); err != nil {
		t.Fatal(err)
	}
	got, err := s.LookupBinary(context.Background(), ref)
	if err != nil || got == nil {
		t.Fatalf("LookupBinary = %v, %v", got, err)
	}
	if got.ContentType != MimeImageJPEG {
		t.Errorf("type %q, attendu %q", got.ContentType, MimeImageJPEG)
	}
}

func TestPlayedMapVersions_AnyVersion(t *testing.T) {
	l := &countingLoader{pairs: map[string][][2]string{"halo_infinite": {
		{"map-a", "v-1"}, {"map-a", "v-3"}, {"map-a", "v-2"}, {"map-b", "v-9"},
	}}}
	p := NewPlayedMapVersions(l.load)
	ctx := context.Background()

	if v, ok, err := p.AnyVersion(ctx, "halo_infinite", "map-a"); err != nil || !ok || v != "v-3" {
		t.Errorf("map-a : (%q, %v, %v), attendu (v-3, true, nil) : la plus grande version, choix stable", v, ok, err)
	}
	if v, ok, err := p.AnyVersion(ctx, "halo_infinite", "map-b"); err != nil || !ok || v != "v-9" {
		t.Errorf("map-b : (%q, %v, %v), attendu (v-9, true, nil)", v, ok, err)
	}
	if v, ok, err := p.AnyVersion(ctx, "halo_infinite", "map-absente"); err != nil || ok || v != "" {
		t.Errorf("carte absente : (%q, %v, %v), attendu vide, false, nil", v, ok, err)
	}
	if v, ok, _ := p.AnyVersion(ctx, "autre_titre", "map-a"); ok || v != "" {
		t.Errorf("autre titre : (%q, %v), attendu absent", v, ok)
	}
	// Les demandes d'un même titre partagent une lecture ; l'absence ne relit pas avant l'intervalle.
	if got := l.loads.Load(); got != 2 {
		t.Errorf("%d lectures, attendu 2 (une par titre)", got)
	}
}

func TestPlayedMapVersions_AnyVersion_ErreurDeLecture(t *testing.T) {
	boom := errors.New("base partagée illisible")
	p := NewPlayedMapVersions((&countingLoader{err: boom}).load)
	if _, ok, err := p.AnyVersion(context.Background(), "halo_infinite", "map-a"); ok || !errors.Is(err, boom) {
		t.Errorf("(%v, %v), attendu (false, erreur de lecture)", ok, err)
	}
}

// catalogueCartes crée un catalogue avec une carte au catalogue (version courante v-current) et,
// si loader n'est pas nil, la source des versions jouées.
func catalogueCartes(t *testing.T, loader PlayedMapVersionLoader) *MetadataCatalog {
	t.Helper()
	store := NewDuckDBIndexStore(filepath.Join(t.TempDir(), "metadata.duckdb"))
	t.Cleanup(store.Close)
	db, err := store.openDB()
	if err != nil {
		t.Fatalf("openDB: %v", err)
	}
	for _, stmt := range []string{
		`CREATE TABLE maps_catalog (title_slug VARCHAR, map_asset_id VARCHAR, current_version_id VARCHAR)`,
		`INSERT INTO maps_catalog VALUES ('halo_infinite', 'map-known', 'v-current')`,
	} {
		if _, err := db.Exec(context.Background(), stmt); err != nil {
			t.Fatalf("%s: %v", stmt, err)
		}
	}
	cat := NewMetadataCatalog(store, func(id string) bool { return id == "halo_infinite" })
	if loader != nil {
		cat.WithPlayedMapVersions(NewPlayedMapVersions(loader))
	}
	return cat
}

func TestMetadataCatalog_ClassifyImagesDeCarteDerivees(t *testing.T) {
	played := &countingLoader{pairs: map[string][][2]string{"halo_infinite": {{"map-played", "v-1"}}}}
	cat := catalogueCartes(t, played.load)
	cases := []struct {
		name string
		ref  Ref
		want Verdict
	}{
		{"grande image, version courante", Ref{Kind: KindMapHero, TitleID: "halo_infinite", ID: "map-known", Variant: "v-current"}, VerdictKnown},
		{"grande image, version jouée hors catalogue", Ref{Kind: KindMapHero, TitleID: "halo_infinite", ID: "map-played", Variant: "v-1"}, VerdictKnown},
		{"grande image, version jamais jouée d'une carte connue", Ref{Kind: KindMapHero, TitleID: "halo_infinite", ID: "map-known", Variant: "v-invented"}, VerdictUnverifiable},
		{"grande image, carte inconnue", Ref{Kind: KindMapHero, TitleID: "halo_infinite", ID: "map-invented", Variant: "v-1"}, VerdictUnknown},
		{"grande image, titre inconnu", Ref{Kind: KindMapHero, TitleID: "halo_999", ID: "map-known", Variant: "v-current"}, VerdictUnknown},
		{"vignette, carte du catalogue", Ref{Kind: KindMapThumb, TitleID: "halo_infinite", ID: "map-known"}, VerdictKnown},
		{"vignette, carte jouée hors catalogue", Ref{Kind: KindMapThumb, TitleID: "halo_infinite", ID: "map-played"}, VerdictKnown},
		{"vignette, carte inconnue", Ref{Kind: KindMapThumb, TitleID: "halo_infinite", ID: "map-invented"}, VerdictUnknown},
		{"vignette, titre inconnu", Ref{Kind: KindMapThumb, TitleID: "halo_999", ID: "map-known"}, VerdictUnknown},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := cat.Classify(context.Background(), tc.ref); got != tc.want {
				t.Fatalf("Classify(%s) = %v, attendu %v", tc.ref, got, tc.want)
			}
		})
	}
}

// Sans source des versions jouées, une carte hors catalogue est inconnue ; base partagée illisible :
// indisponible (refus non mémorisé).
func TestMetadataCatalog_ClassifyVignette_SansOuAvecSourceEnPanne(t *testing.T) {
	ref := Ref{Kind: KindMapThumb, TitleID: "halo_infinite", ID: "map-played"}
	if got := catalogueCartes(t, nil).Classify(context.Background(), ref); got != VerdictUnknown {
		t.Errorf("sans source : %v, attendu VerdictUnknown", got)
	}
	broken := catalogueCartes(t, (&countingLoader{err: errors.New("illisible")}).load)
	if got := broken.Classify(context.Background(), ref); got != VerdictUnavailable {
		t.Errorf("source en panne : %v, attendu VerdictUnavailable", got)
	}
}

// Deux demandes simultanées de la même grande image : un seul appel du fetcher, un seul fichier ;
// la suivante est servie du disque sans fetcher.
func TestDefaultResolver_ImageDerivee_SingleflightEtDisque(t *testing.T) {
	netguard.SetOffline(false)
	dir := t.TempDir()
	var calls atomic.Int32
	started := make(chan struct{})
	release := make(chan struct{})
	fetch := func(context.Context, string, string, string, bool) ([]byte, error) {
		if calls.Add(1) == 1 {
			close(started)
		}
		<-release
		return pngFixture(t, 1516, 852), nil
	}
	r := NewDefaultResolver(NewLocalFSStore(dir), nil,
		NewDiscoveryMapVariantFetcher(fetch, nil, nil), nil, nil)
	ref := Ref{Kind: KindMapHero, TitleID: "halo_infinite", ID: "map-1", Variant: "ver-1"}

	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i := range errs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, errs[i] = r.Get(context.Background(), ref)
		}()
	}
	<-started // la première demande est dans le fetcher : la seconde rejoint le vol partagé
	close(release)
	wg.Wait()

	for i, err := range errs {
		if err != nil {
			t.Fatalf("demande %d : %v", i, err)
		}
	}
	if got := calls.Load(); got != 1 {
		t.Errorf("%d appels du fetcher, attendu 1 (singleflight)", got)
	}
	if files := fichiersDuCache(t, dir); len(files) != 1 {
		t.Errorf("fichiers du cache %v, attendu un seul", files)
	}
	res, err := r.Get(context.Background(), ref)
	if err != nil {
		t.Fatal(err)
	}
	if res.Source != SourceLocalFile {
		t.Errorf("source %v, attendu SourceLocalFile (disque)", res.Source)
	}
	if got := calls.Load(); got != 1 {
		t.Errorf("%d appels du fetcher après relecture, attendu 1", got)
	}
}

// Démo : la grande image ne part pas sur le réseau (le garde refuse) et rien n'est écrit ; la
// vignette tirée d'une image locale curée est servie sans écriture du cache.
func TestImagesDeCarteDerivees_Demo_NiReseauNiEcriture(t *testing.T) {
	netguard.SetOffline(true)
	t.Cleanup(func() { netguard.SetOffline(false) })
	dir := t.TempDir()
	var hits atomic.Int32
	fetch := func(ctx context.Context, _, _, _ string, _ bool) ([]byte, error) {
		hits.Add(1)
		return nil, netguard.Check(ctx, "halo_api.download_blob")
	}
	local := func(context.Context, string, string) ([]byte, error) { return pngFixture(t, 800, 450), nil }
	r := NewDefaultResolver(NewLocalFSStore(dir), nil, NewDiscoveryMapVariantFetcher(fetch, nil, local), nil, nil)

	_, err := r.Get(context.Background(), Ref{Kind: KindMapHero, TitleID: "halo_infinite", ID: "map-1", Variant: "ver-1"})
	if !errors.Is(err, ErrUpstreamUnavailable) {
		t.Errorf("grande image en démo : erreur %v, attendu ErrUpstreamUnavailable", err)
	}
	res, err := r.Get(context.Background(), Ref{Kind: KindMapThumb, TitleID: "halo_infinite", ID: "map-1"})
	if err != nil {
		t.Fatalf("vignette locale en démo : %v", err)
	}
	if _, ok := res.Payload.(BinaryPayload); !ok {
		t.Errorf("payload %T, attendu BinaryPayload", res.Payload)
	}
	if files := fichiersDuCache(t, dir); len(files) != 0 {
		t.Errorf("démo : le cache a été écrit : %v", files)
	}
}

// Hors démo, la vignette locale est écrite au cache.
func TestImageDeCarteDerivee_HorsDemo_PersisteLaVignetteLocale(t *testing.T) {
	netguard.SetOffline(false)
	dir := t.TempDir()
	local := func(context.Context, string, string) ([]byte, error) { return pngFixture(t, 800, 450), nil }
	r := NewDefaultResolver(NewLocalFSStore(dir), nil, NewDiscoveryMapVariantFetcher(nil, nil, local), nil, nil)
	ref := Ref{Kind: KindMapThumb, TitleID: "halo_infinite", ID: "map-1"}
	if _, err := r.Get(context.Background(), ref); err != nil {
		t.Fatal(err)
	}
	if files := fichiersDuCache(t, dir); len(files) != 1 {
		t.Errorf("fichiers du cache %v, attendu la vignette", files)
	}
}

func TestRegistryMapImageReader(t *testing.T) {
	staticRoot := t.TempDir()
	if err := os.MkdirAll(filepath.Join(staticRoot, "maps", "halo_infinite"), 0o755); err != nil {
		t.Fatal(err)
	}
	img := pngFixture(t, 50, 30)
	if err := os.WriteFile(filepath.Join(staticRoot, "maps", "halo_infinite", "Streets.png"), img, 0o644); err != nil {
		t.Fatal(err)
	}

	store := NewDuckDBIndexStore(filepath.Join(t.TempDir(), "metadata.duckdb"))
	t.Cleanup(store.Close)
	db, err := store.openDB()
	if err != nil {
		t.Fatal(err)
	}
	for _, stmt := range []string{
		`CREATE TABLE map_images_registry (title_id VARCHAR, map_id VARCHAR, local_path VARCHAR)`,
		`INSERT INTO map_images_registry VALUES
			('halo_infinite', 'map-streets', '/static/maps/halo_infinite/Streets.png'),
			('halo_infinite', 'map-sans-fichier', '/static/maps/halo_infinite/Absente.png'),
			('halo_infinite', 'map-vide', '  '),
			('halo_infinite', 'map-evasion', '/static/../../secret.png'),
			('halo_infinite', 'map-hors-static', '/ailleurs/x.png')`,
	} {
		if _, err := db.Exec(context.Background(), stmt); err != nil {
			t.Fatalf("%s : %v", stmt, err)
		}
	}
	read := NewRegistryMapImageReader(store, staticRoot)
	ctx := context.Background()

	if got, err := read(ctx, "halo_infinite", "map-streets"); err != nil || len(got) != len(img) {
		t.Errorf("carte curée : (%d octets, %v), attendu %d octets", len(got), err, len(img))
	}
	for _, id := range []string{"map-inconnue", "map-sans-fichier", "map-vide"} {
		if got, err := read(ctx, "halo_infinite", id); got != nil || err != nil {
			t.Errorf("%s : (%d octets, %v), attendu nil, nil", id, len(got), err)
		}
	}
	for _, id := range []string{"map-evasion", "map-hors-static"} {
		if _, err := read(ctx, "halo_infinite", id); err == nil {
			t.Errorf("%s : chemin hors de la racine statique, erreur attendue", id)
		}
	}
}

// Un registre absent (titre sans ce référentiel) n'est pas une erreur : pas d'image locale.
func TestRegistryMapImageReader_RegistreAbsent(t *testing.T) {
	store := NewDuckDBIndexStore(filepath.Join(t.TempDir(), "vide.duckdb"))
	t.Cleanup(store.Close)
	if got, err := NewRegistryMapImageReader(store, t.TempDir())(context.Background(), "halo_infinite", "m"); got != nil || err != nil {
		t.Errorf("(%d octets, %v), attendu nil, nil", len(got), err)
	}
}

// New branche le fetcher des images dérivées dans le resolver.
func TestNew_BrancheLeFetcherDesImagesDeCarteDerivees(t *testing.T) {
	dir := t.TempDir()
	r, err := New(AssetConfig{
		CacheRootDir:         filepath.Join(dir, "cache"),
		MetaDBPath:           filepath.Join(dir, "metadata.duckdb"),
		MapImageBytesFetcher: func(context.Context, string, string, string, bool) ([]byte, error) { return nil, nil },
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = r.Close(context.Background()) })
	for _, k := range []Kind{KindMapHero, KindMapThumb} {
		if !r.fetcher.Supports(k) {
			t.Errorf("le resolver ne gère pas %s", k)
		}
	}
}
