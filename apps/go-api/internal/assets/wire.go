package assets

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

// AssetConfig contient la configuration complète de la couche assets.
type AssetConfig struct {
	// CacheRootDir est le répertoire racine du cache FS (ex: "data/cache").
	CacheRootDir string
	// MetaDBPath est le chemin vers metadata.duckdb.
	MetaDBPath string
	// GameCMSBaseURL est l'URL de base de GameCMS (vide → défaut prod).
	GameCMSBaseURL string
	// TokenProvider est la fonction de récupération des tokens Halo.
	// Nil → seuls les assets publics (médailles, maps) peuvent être fetchés.
	TokenProvider TokenProvider
	// MapImageURLFetcher résout l'URL CDN de l'image d'une map via DiscoveryUGC
	// (KindMapImage). Injecté pour éviter le cycle assets→halo. Nil → pas de
	// résolution d'image de carte inconnue (seul le local-first amont s'applique).
	MapImageURLFetcher MapImageURLFetcher
	// MapImageBytesFetcher obtient les octets de l'image publiée d'une carte (grande image, miniature)
	// pour les kinds dérivés KindMapHero et KindMapThumb. Injecté pour éviter le cycle assets→halo.
	// Nil → ces kinds ne se récupèrent pas (seul le cache et l'image locale curée servent).
	MapImageBytesFetcher MapImageBytesFetcher
	// StaticRoot est la racine des fichiers statiques servis sous /static (images de cartes curées).
	// Vide → la vignette ne part jamais de l'image locale curée.
	StaticRoot string
	// HTTPClient est le client HTTP à utiliser (nil → http.DefaultClient).
	HTTPClient *http.Client
	// ReconcileInterval est la périodicité du ReconcileWorker (0 → désactivé).
	ReconcileInterval time.Duration
	// TitleKnown dit si un identifiant de titre est enregistré (registre des titres).
	// Il alimente le catalogue de la porte HTTP (Gate) ; nil → la porte refuse tout
	// identifiant. Inutile aux outils en ligne de commande, qui n'utilisent pas la porte.
	TitleKnown func(titleID string) bool
	// PlayedMapVersions parcourt les couples (carte, version) des matchs enregistrés d'un
	// titre : une version de carte jouée est alors connue de la porte HTTP (récupérable par
	// tout appelant). Nil → seule la version courante du catalogue de métadonnées est connue.
	PlayedMapVersions PlayedMapVersionLoader
}

// New crée et démarre un DefaultResolver avec la configuration fournie.
// Le caller doit appeler Close(ctx) lors du graceful shutdown.
//
// Note Phase 6 plan finition multi-titres : l'ancien override
// WithRootOverride(KindMapImage, StaticMapDir) a été retiré — il était
// partiellement cassé (le path résolu via LocalFSStore.Path() ajoutait
// {kind}/{titleID} sous le root override, ce qui ne correspondait pas à la
// réalité FS). La résolution d'URL d'image map passe désormais exclusivement
// par les helpers de internal/assets/static (couche 2 SRP) et l'adapter HI
// (internal/games/halo_infinite/adapter_asset_urls.go, couche 3).
func New(cfg AssetConfig) (*DefaultResolver, error) {
	if cfg.CacheRootDir == "" {
		return nil, fmt.Errorf("assets.New: CacheRootDir requis")
	}
	if cfg.MetaDBPath == "" {
		return nil, fmt.Errorf("assets.New: MetaDBPath requis")
	}

	// BinaryStore.
	fs := NewLocalFSStore(cfg.CacheRootDir)

	// IndexStore.
	idx := NewDuckDBIndexStore(cfg.MetaDBPath)

	// Ensure table (best-effort — si la DB est verrouillée au démarrage, on continue sans index).
	if idx.Available(context.Background()) {
		if err := idx.EnsureTable(context.Background()); err != nil {
			// Non-bloquant : l'index sera créé lors du premier accès ou par ReconcileWorker.
			slog.WarnContext(context.Background(), "assets: index des ressources non préparé au démarrage", "err", err)
		}
	}

	// Fetcher.
	gameCMSFetcher := NewGameCMSFetcher(cfg.HTTPClient, cfg.TokenProvider, cfg.GameCMSBaseURL)
	medalFetcher := NewSpritesheetFallbackFetcher(gameCMSFetcher, cfg.GameCMSBaseURL)
	mapFetcher := NewDiscoveryMapFetcher(cfg.MapImageURLFetcher) // KindMapImage (DiscoveryUGC)

	// Versions de cartes jouées : UNE instance pour le catalogue de la porte et pour la vignette (une
	// version jouée de la carte), qui partagent ainsi leur lecture de la base partagée.
	var played *PlayedMapVersions
	var versionOf MapVersionResolver
	if cfg.PlayedMapVersions != nil {
		played = NewPlayedMapVersions(cfg.PlayedMapVersions)
		versionOf = played.AnyVersion
	}
	var localImage MapLocalImageReader
	if cfg.StaticRoot != "" {
		localImage = NewRegistryMapImageReader(idx, cfg.StaticRoot)
	}
	variantFetcher := NewDiscoveryMapVariantFetcher(cfg.MapImageBytesFetcher, versionOf, localImage) // KindMapHero, KindMapThumb
	fetcher := &multiFetcher{fetchers: []Fetcher{medalFetcher, gameCMSFetcher, mapFetcher, variantFetcher}}

	// Metrics (no-op par défaut — remplacer par PrometheusMetrics en prod).
	metrics := Metrics(NoopMetrics{})

	// WriteQueue.
	queue := NewWriteQueue(idx, metrics)

	resolver := NewDefaultResolver(fs, idx, fetcher, queue, metrics)
	catalog := NewMetadataCatalog(idx, cfg.TitleKnown)
	if played != nil {
		catalog.WithPlayedMapVersions(played)
	}
	resolver.catalog = catalog
	return resolver, nil
}

// multiFetcher est un dispatche vers le bon fetcher selon le Kind.
type multiFetcher struct {
	fetchers []Fetcher
}

func (m *multiFetcher) Supports(k Kind) bool {
	for _, f := range m.fetchers {
		if f.Supports(k) {
			return true
		}
	}
	return false
}

func (m *multiFetcher) Fetch(ctx context.Context, ref Ref) (Payload, error) {
	for _, f := range m.fetchers {
		if f.Supports(ref.Kind) {
			return f.Fetch(ctx, ref)
		}
	}
	return nil, fmt.Errorf("%w: %s", ErrUnsupportedKind, ref.Kind)
}
