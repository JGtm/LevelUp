package assets

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"testing"
)

// fetchSpy est un MapImageBytesFetcher qui enregistre ses appels.
type fetchSpy struct {
	calls   []fetchCall
	payload []byte
	err     error
}

type fetchCall struct {
	titleID, mapID, versionID string
	grande                    bool
}

func (s *fetchSpy) fetch(_ context.Context, titleID, mapID, versionID string, grande bool) ([]byte, error) {
	s.calls = append(s.calls, fetchCall{titleID, mapID, versionID, grande})
	return s.payload, s.err
}

func versionConnue(v string) MapVersionResolver {
	return func(context.Context, string, string) (string, bool, error) { return v, true, nil }
}

var (
	refHero  = Ref{Kind: KindMapHero, TitleID: "halo_infinite", ID: "map-1", Variant: "ver-1"}
	refThumb = Ref{Kind: KindMapThumb, TitleID: "halo_infinite", ID: "map-1"}
)

func TestVariantFetcher_Supports(t *testing.T) {
	f := NewDiscoveryMapVariantFetcher(nil, nil, nil)
	for k, want := range map[Kind]bool{KindMapHero: true, KindMapThumb: true, KindMapImage: false, KindMedalImage: false} {
		if got := f.Supports(k); got != want {
			t.Errorf("Supports(%s) = %v, want %v", k, got, want)
		}
	}
}

func TestVariantFetcher_GrandeImageTrouvee(t *testing.T) {
	spy := &fetchSpy{payload: pngFixture(t, 1516, 852)}
	p, err := NewDiscoveryMapVariantFetcher(spy.fetch, nil, nil).Fetch(context.Background(), refHero)
	if err != nil {
		t.Fatal(err)
	}
	bin, ok := p.(BinaryPayload)
	if !ok || bin.ContentType != MimeImageJPEG || bin.ETag == "" {
		t.Fatalf("payload %#v, attendu un BinaryPayload JPEG avec ETag", p)
	}
	if size := decodedSize(t, bin.Bytes); size.X != 1516 {
		t.Errorf("largeur %d, attendu 1516 (grande image non réduite)", size.X)
	}
	if want := (fetchCall{"halo_infinite", "map-1", "ver-1", true}); len(spy.calls) != 1 || spy.calls[0] != want {
		t.Errorf("appels %v, attendu un seul appel %v", spy.calls, want)
	}
}

func TestVariantFetcher_VignetteSansVersionPasseParLeResolveur(t *testing.T) {
	spy := &fetchSpy{payload: jpegFixture(t, 1516, 852)}
	p, err := NewDiscoveryMapVariantFetcher(spy.fetch, versionConnue("ver-jouee"), nil).Fetch(context.Background(), refThumb)
	if err != nil {
		t.Fatal(err)
	}
	if size := decodedSize(t, p.(BinaryPayload).Bytes); size.X != 320 {
		t.Errorf("largeur %d, attendu 320", size.X)
	}
	if want := (fetchCall{"halo_infinite", "map-1", "ver-jouee", false}); len(spy.calls) != 1 || spy.calls[0] != want {
		t.Errorf("appels %v, attendu %v (miniature, version du résolveur)", spy.calls, want)
	}
}

func TestVariantFetcher_ResolveurSansReponse(t *testing.T) {
	spy := &fetchSpy{payload: pngFixture(t, 10, 10)}
	sans := func(context.Context, string, string) (string, bool, error) { return "", false, nil }
	for name, version := range map[string]MapVersionResolver{"absent": sans, "nil": nil} {
		_, err := NewDiscoveryMapVariantFetcher(spy.fetch, version, nil).Fetch(context.Background(), refThumb)
		if !errors.Is(err, ErrNotFound) {
			t.Errorf("résolveur %s : erreur %v, attendu ErrNotFound", name, err)
		}
	}
	if len(spy.calls) != 0 {
		t.Errorf("aucun appel sortant attendu sans version, obtenu %v", spy.calls)
	}
}

func TestVariantFetcher_ResolveurEnPanne(t *testing.T) {
	spy := &fetchSpy{}
	boom := func(context.Context, string, string) (string, bool, error) {
		return "", false, errors.New("base illisible")
	}
	_, err := NewDiscoveryMapVariantFetcher(spy.fetch, boom, nil).Fetch(context.Background(), refThumb)
	if !errors.Is(err, ErrUpstreamUnavailable) {
		t.Errorf("erreur %v, attendu ErrUpstreamUnavailable", err)
	}
}

func TestVariantFetcher_PasDeGrandeImage(t *testing.T) {
	for name, payload := range map[string][]byte{"nil": nil, "vide": {}} {
		spy := &fetchSpy{payload: payload}
		_, err := NewDiscoveryMapVariantFetcher(spy.fetch, nil, nil).Fetch(context.Background(), refHero)
		if !errors.Is(err, ErrNotFound) {
			t.Errorf("%s : erreur %v, attendu ErrNotFound", name, err)
		}
	}
}

func TestVariantFetcher_ErreurAmont(t *testing.T) {
	spy := &fetchSpy{err: errors.New("discovery 503")}
	_, err := NewDiscoveryMapVariantFetcher(spy.fetch, nil, nil).Fetch(context.Background(), refHero)
	if !errors.Is(err, ErrUpstreamUnavailable) {
		t.Errorf("erreur %v, attendu ErrUpstreamUnavailable", err)
	}
}

func TestVariantFetcher_OctetsIllisibles(t *testing.T) {
	spy := &fetchSpy{payload: []byte("<html>pas une image</html>")}
	_, err := NewDiscoveryMapVariantFetcher(spy.fetch, nil, nil).Fetch(context.Background(), refHero)
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("erreur %v, attendu ErrNotFound", err)
	}
}

// Une source qui refuse l'image démesurée (ErrMapImageTooLarge) : refus mémorisable (ErrNotFound),
// pas une panne.
func TestVariantFetcher_PlafondDeTaille(t *testing.T) {
	spy := &fetchSpy{err: fmt.Errorf("lecture arrêtée : %w", ErrMapImageTooLarge)}
	_, err := NewDiscoveryMapVariantFetcher(spy.fetch, nil, nil).Fetch(context.Background(), refHero)
	if !errors.Is(err, ErrNotFound) || errors.Is(err, ErrUpstreamUnavailable) {
		t.Errorf("erreur %v, attendu ErrNotFound seul", err)
	}
}

func TestVariantFetcher_FetchNilEtDemandeurParti(t *testing.T) {
	if _, err := NewDiscoveryMapVariantFetcher(nil, nil, nil).Fetch(context.Background(), refHero); !errors.Is(err, ErrNotFound) {
		t.Errorf("fetch nil : erreur %v, attendu ErrNotFound", err)
	}
	// Un demandeur parti n'annule pas le travail partagé : le fetch voit un contexte vivant.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var vivant bool
	f := NewDiscoveryMapVariantFetcher(func(c context.Context, _, _, _ string, _ bool) ([]byte, error) {
		vivant = c.Err() == nil
		return pngFixture(t, 10, 10), nil
	}, nil, nil)
	if _, err := f.Fetch(ctx, refHero); err != nil {
		t.Fatal(err)
	}
	if !vivant {
		t.Error("le contexte du fetch est annulé avec celui du demandeur")
	}
}

func localImage(raw []byte, err error) MapLocalImageReader {
	return func(context.Context, string, string) ([]byte, error) { return raw, err }
}

// La vignette part de l'image locale curée : aucun appel distant, ni du résolveur de version.
func TestVariantFetcher_VignetteDepuisLImageLocale(t *testing.T) {
	spy := &fetchSpy{payload: pngFixture(t, 10, 10)}
	f := NewDiscoveryMapVariantFetcher(spy.fetch, versionConnue("v"), localImage(pngFixture(t, 800, 450), nil))
	p, err := f.Fetch(context.Background(), refThumb)
	if err != nil {
		t.Fatal(err)
	}
	if size := decodedSize(t, p.(BinaryPayload).Bytes); size.X != 320 {
		t.Errorf("largeur %d, attendu 320", size.X)
	}
	if len(spy.calls) != 0 {
		t.Errorf("appels distants %v, attendu aucun (image locale)", spy.calls)
	}
}

// Sans image locale, ou si elle est illisible, la vignette retombe sur Discovery. La grande image
// ne consulte jamais l'image locale.
func TestVariantFetcher_RepliSurDiscovery(t *testing.T) {
	for name, local := range map[string]MapLocalImageReader{
		"absente":    localImage(nil, nil),
		"en erreur":  localImage(nil, errors.New("disque illisible")),
		"illisible":  localImage([]byte("pas une image"), nil),
		"jamais lue": nil,
	} {
		spy := &fetchSpy{payload: jpegFixture(t, 1516, 852)}
		f := NewDiscoveryMapVariantFetcher(spy.fetch, versionConnue("v"), local)
		if _, err := f.Fetch(context.Background(), refThumb); err != nil {
			t.Errorf("%s : %v", name, err)
		}
		if len(spy.calls) != 1 {
			t.Errorf("%s : %d appel(s) distant(s), attendu 1", name, len(spy.calls))
		}
	}
	spy := &fetchSpy{payload: jpegFixture(t, 1516, 852)}
	f := NewDiscoveryMapVariantFetcher(spy.fetch, nil, localImage(pngFixture(t, 800, 450), nil))
	if _, err := f.Fetch(context.Background(), refHero); err != nil || len(spy.calls) != 1 {
		t.Errorf("grande image : erreur %v, %d appel(s), attendu Discovery", err, len(spy.calls))
	}
}

// L'annulation du demandeur ne fait jamais basculer la source de la vignette : la lecture de l'image
// locale et la relecture des versions jouées suivent la même règle de détachement que l'appel distant.
func TestVariantFetcher_VignetteLocaleEtDemandeurParti(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	locale := pngFixture(t, 800, 450)
	local := func(c context.Context, _, _ string) ([]byte, error) {
		if err := c.Err(); err != nil {
			return nil, err
		}
		return locale, nil
	}
	spy := &fetchSpy{payload: jpegFixture(t, 1516, 852)}
	f := NewDiscoveryMapVariantFetcher(spy.fetch, versionConnue("v"), local)
	p, err := f.Fetch(ctx, refThumb)
	if err != nil {
		t.Fatal(err)
	}
	if len(spy.calls) != 0 {
		t.Errorf("appels distants %v, attendu aucun : l'image locale doit rester la source", spy.calls)
	}
	want, _, err := encodeMapImage(locale, mapThumbProfile)
	if err != nil {
		t.Fatal(err)
	}
	if got := p.(BinaryPayload).Bytes; !bytes.Equal(got, want) {
		t.Error("l'image écrite n'est pas celle de l'image locale")
	}
}

// Sans image locale, la relecture des versions jouées ne voit pas non plus le demandeur parti.
func TestVariantFetcher_VignetteVersionEtDemandeurParti(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	version := func(c context.Context, _, _ string) (string, bool, error) {
		if err := c.Err(); err != nil {
			return "", false, err
		}
		return "v", true, nil
	}
	spy := &fetchSpy{payload: jpegFixture(t, 1516, 852)}
	if _, err := NewDiscoveryMapVariantFetcher(spy.fetch, version, nil).Fetch(ctx, refThumb); err != nil {
		t.Fatalf("relecture des versions annulée avec le demandeur : %v", err)
	}
}
