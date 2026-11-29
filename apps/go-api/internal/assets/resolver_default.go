package assets

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"time"

	"golang.org/x/sync/singleflight"

	"levelup/go-api/internal/platform/netguard"
)

// DefaultResolver implémente Resolver avec le flux :
//
//  1. Lookup binaire FS                 → hit ? return SourceLocalFile.
//  2. Lookup index DuckDB (best-effort) → si Available()=false, traiter comme miss.
//  3. singleflight.Do(ref.String())     → fetcher.Fetch.
//  4. Persist FS (synchrone, atomique)  → échec = ErrPersistFailed.
//  5. Enqueue write index (async)       → le return HTTP n'attend jamais la DB.
//  6. return SourceRemote.
type DefaultResolver struct {
	binary  BinaryStore
	index   IndexStore
	fetcher Fetcher
	queue   *WriteQueue
	metrics Metrics
	sf      singleflight.Group
	// catalog juge les références des requêtes HTTP (cf. Gate) ; posé par New.
	catalog Catalog
}

// NewDefaultResolver crée un resolver avec les composants injectés.
func NewDefaultResolver(binary BinaryStore, index IndexStore, fetcher Fetcher, queue *WriteQueue, m Metrics) *DefaultResolver {
	if m == nil {
		m = NoopMetrics{}
	}
	return &DefaultResolver{
		binary:  binary,
		index:   index,
		fetcher: fetcher,
		queue:   queue,
		metrics: m,
	}
}

// Gate rend la porte des requêtes HTTP devant ce resolver. Sans catalogue (resolver
// construit hors New), la porte refuse toute référence absente du stock local.
func (r *DefaultResolver) Gate() *Gate {
	catalog := r.catalog
	if catalog == nil {
		catalog = refuseAll{}
	}
	return NewGate(r, catalog)
}

// refuseAll est le catalogue qui ne reconnaît rien.
type refuseAll struct{}

func (refuseAll) Classify(context.Context, Ref) Verdict { return VerdictUnknown }

// Get retourne l'asset identifié par ref (séquence 6 étapes). Une ref mal formée
// (Ref.Validate) rend ErrInvalidRef sans lecture ni appel sortant.
func (r *DefaultResolver) Get(ctx context.Context, ref Ref) (Resolved, error) {
	if err := ref.Validate(); err != nil {
		return Resolved{}, err
	}
	start := time.Now()
	if res, ok := r.LookupLocal(ctx, ref); ok {
		return res, nil
	}

	// Étape 3 : cache miss → fetch distant via singleflight.
	r.metrics.IncMiss(ref.Kind)
	slog.Info("assets: cache_miss", ref.LogAttrs()...)

	result, err, _ := r.sf.Do(ref.String(), func() (any, error) {
		return r.fetchAndPersist(ctx, ref)
	})
	if err != nil {
		r.metrics.IncFetchError(ref.Kind)
		slog.Warn("assets: fetch_error", append(ref.LogAttrs(), "err", err)...)
		return Resolved{}, err
	}

	resolved := result.(Resolved)
	r.metrics.ObserveLatency(ref.Kind, SourceRemote, time.Since(start))
	return resolved, nil
}

// LookupLocal sert ref depuis le seul stock local (étapes 1 et 2 : binaire FS puis
// index DuckDB), sans jamais appeler la source distante. Faux si rien n'est servable
// localement, ou si la ref est mal formée (Ref.Validate).
func (r *DefaultResolver) LookupLocal(ctx context.Context, ref Ref) (Resolved, bool) {
	if err := ref.Validate(); err != nil {
		slog.DebugContext(ctx, "assets: référence refusée", append(ref.LogAttrs(), "err", err)...)
		return Resolved{}, false
	}
	start := time.Now()
	slog.Debug("assets: lookup", ref.LogAttrs()...)

	// Étape 1 : binaire local.
	if r.binary != nil {
		bin, err := r.binary.LookupBinary(ctx, ref)
		if err != nil {
			slog.Warn("assets: localfs read error", append(ref.LogAttrs(), "err", err)...)
		} else if bin != nil {
			r.metrics.IncHit(ref.Kind, SourceLocalFile)
			r.metrics.ObserveLatency(ref.Kind, SourceLocalFile, time.Since(start))
			slog.Debug("assets: cache_hit_fs", append(ref.LogAttrs(), "latency_ms", time.Since(start).Milliseconds())...)
			return Resolved{Payload: *bin, Source: SourceLocalFile, FetchedAt: time.Now(), ETag: bin.ETag}, true
		}
	}

	// Étape 2 : index DuckDB (best-effort).
	if r.index != nil {
		if !r.index.Available(ctx) {
			slog.Warn("assets: index_unavailable", "path", "metadata.duckdb")
			r.metrics.IncIndexUnavailable()
		} else {
			entry, err := r.index.LookupIndex(ctx, ref)
			if err != nil {
				slog.Debug("assets: index lookup error", append(ref.LogAttrs(), "err", err)...)
			} else if entry != nil && (entry.URL != "" || entry.LocalPath != "" || len(entry.RawJSON) > 0) {
				// Si l'entry pointe vers un binaire local mais le fichier a été
				// supprimé du FS (cache flush manuel, rename d'asset upstream),
				// entryToPayload retournerait un URLPayload vide → 302 vers
				// directory cassé. Détecter ce cas et retomber sur fetch frais.
				payload := r.entryToPayload(ref, entry)
				if urlp, ok := payload.(URLPayload); ok && urlp.URL == "" {
					slog.Info("assets: index_orphan_refetching", ref.LogAttrs()...)
				} else {
					r.metrics.IncHit(ref.Kind, SourceLocalDB)
					r.metrics.ObserveLatency(ref.Kind, SourceLocalDB, time.Since(start))
					slog.Debug("assets: cache_hit_index", append(ref.LogAttrs(), "latency_ms", time.Since(start).Milliseconds())...)
					return Resolved{Payload: payload, Source: SourceLocalDB, FetchedAt: entry.FetchedAt, ETag: entry.ContentHash}, true
				}
			}
		}
	}

	return Resolved{}, false
}

// Refresh force un re-fetch depuis la source distante (ErrInvalidRef pour une ref mal
// formée).
func (r *DefaultResolver) Refresh(ctx context.Context, ref Ref) (Resolved, error) {
	if err := ref.Validate(); err != nil {
		return Resolved{}, err
	}
	result, err, _ := r.sf.Do("refresh:"+ref.String(), func() (any, error) {
		return r.fetchAndPersist(ctx, ref)
	})
	if err != nil {
		return Resolved{}, err
	}
	return result.(Resolved), nil
}

// Warm pré-cache les refs de façon asynchrone.
func (r *DefaultResolver) Warm(ctx context.Context, refs ...Ref) {
	for _, ref := range refs {
		refCopy := ref
		go func() {
			if _, err := r.Get(ctx, refCopy); err != nil && !errors.Is(err, ErrNotFound) {
				slog.Debug("assets: warm failed", append(refCopy.LogAttrs(), "err", err)...)
			}
		}()
	}
}

// RegisterLocalFile enregistre un fichier FS existant dans l'index DuckDB.
func (r *DefaultResolver) RegisterLocalFile(ctx context.Context, ref Ref, path string) error {
	if r.index == nil {
		return nil
	}
	data, err := readFileBytes(path)
	if err != nil {
		return fmt.Errorf("registerLocalFile: read %s: %w", path, err)
	}
	entry := IndexEntry{
		Ref:         ref,
		LocalPath:   path,
		ContentHash: contentHash(data),
		FetchedAt:   time.Now(),
	}
	r.queue.Enqueue(ref, entry)
	return nil
}

// Close flush la WriteQueue et libère les ressources.
func (r *DefaultResolver) Close(ctx context.Context) error {
	if r.queue != nil {
		r.queue.Shutdown(ctx)
	}
	// L'index store DuckDB tient un handle RW persistant sur metadata.duckdb
	// (clé cache "rw:", ouverte en lazy au premier accès). Sans ce Close, son
	// refCount dans le cache duckdb.openDBs ne retombe pas à 0 au shutdown →
	// handle Windows tenu jusqu'à exit process → verrou metadata.duckdb au
	// prochain hot-reload Air (cf. INCIDENT_2026-05-21_metadata_duckdb_lock
	// _air_hot_reload.md). Flush de la queue AVANT (elle écrit via l'index).
	// L'interface IndexStore n'expose pas Close() (seul le backend DuckDB en a
	// besoin) → type-assertion best-effort.
	if c, ok := r.index.(interface{ Close() }); ok {
		c.Close()
	}
	return nil
}

// fetchAndPersist fetche l'asset depuis la source distante et le persiste.
func (r *DefaultResolver) fetchAndPersist(ctx context.Context, ref Ref) (Resolved, error) {
	if r.fetcher == nil || !r.fetcher.Supports(ref.Kind) {
		return Resolved{}, fmt.Errorf("%w: %s", ErrUnsupportedKind, ref.Kind)
	}

	start := time.Now()
	payload, err := r.fetcher.Fetch(ctx, ref)
	if err != nil {
		return Resolved{}, err
	}

	latency := time.Since(start)
	fetchedAt := time.Now()
	meta, err := r.storePayload(ctx, ref, payload)
	if err != nil {
		return Resolved{}, err
	}
	etag, byteLen := meta.etag, meta.byteLen
	if meta.servedReadOnly {
		return Resolved{Payload: payload, Source: SourceRemote, FetchedAt: fetchedAt, ETag: etag}, nil
	}

	slog.Info("assets: fetch_ok",
		append(ref.LogAttrs(), "bytes", byteLen, "latency_ms", latency.Milliseconds())...)

	// Étape 5 : enqueue write index (async).
	if r.queue != nil {
		entry := IndexEntry{
			Ref:         ref,
			ContentHash: etag,
			FetchedAt:   fetchedAt,
		}
		switch p := payload.(type) {
		case URLPayload:
			entry.URL = p.URL
		case BinaryPayload:
			// Get et Refresh refusent une ref mal formée avant le fetch : Path réussit ici.
			if r.binary != nil {
				if path, err := r.binary.Path(ref); err == nil {
					entry.LocalPath = path
				}
			}
		case JSONPayload:
			entry.RawJSON = p.RawJSON
		}
		r.queue.Enqueue(ref, entry)
	}

	return Resolved{Payload: payload, Source: SourceRemote, FetchedAt: fetchedAt, ETag: etag}, nil
}

// storedPayload décrit ce que storePayload a retenu d'un payload frais.
type storedPayload struct {
	etag    string
	byteLen int
	// servedReadOnly : démo, image servie sans écriture ni indexation.
	servedReadOnly bool
}

// storePayload calcule l'empreinte du payload et persiste un binaire sur le FS.
//
// Démo (netguard hors ligne) : le cache d'assets est enraciné sur le dépôt, en lecture seule. Une
// source locale (vignette tirée d'une image livrée) est servie, jamais écrite ni indexée.
func (r *DefaultResolver) storePayload(ctx context.Context, ref Ref, payload Payload) (storedPayload, error) {
	var meta storedPayload
	if bin, ok := payload.(BinaryPayload); ok && r.binary != nil {
		meta.etag = bin.ETag
		meta.byteLen = len(bin.Bytes)
		if netguard.Offline() {
			slog.InfoContext(ctx, "assets: démo, image servie sans écriture du cache",
				append(ref.LogAttrs(), "bytes", meta.byteLen)...)
			meta.servedReadOnly = true
			return meta, nil
		}
		if persistErr := r.binary.PersistBinary(ctx, ref, bin); persistErr != nil {
			slog.Error("assets: persist_fs_failed",
				append(ref.LogAttrs(), "err", persistErr)...)
			return meta, persistErr
		}
	}
	if urlp, ok := payload.(URLPayload); ok {
		meta.etag = contentHash([]byte(urlp.URL))
	}
	if jsonp, ok := payload.(JSONPayload); ok {
		meta.etag = contentHash(jsonp.RawJSON)
		meta.byteLen = len(jsonp.RawJSON)
	}
	return meta, nil
}

// entryToPayload convertit une IndexEntry en Payload selon le Kind.
func (r *DefaultResolver) entryToPayload(ref Ref, entry *IndexEntry) Payload {
	if ref.Kind.IsBinary() {
		if entry.LocalPath != "" {
			// Lire depuis FS si le chemin local est connu.
			if bin, err := r.binary.LookupBinary(context.Background(), ref); err == nil && bin != nil {
				return *bin
			}
		}
		if entry.URL != "" {
			return URLPayload{URL: entry.URL, ContentType: MimeImagePNG}
		}
	}
	if len(entry.RawJSON) > 0 {
		return JSONPayload{RawJSON: entry.RawJSON}
	}
	if entry.URL != "" {
		return URLPayload{URL: entry.URL}
	}
	return URLPayload{URL: entry.URL}
}

// readFileBytes lit un fichier en entier via os.ReadFile.
func readFileBytes(path string) ([]byte, error) {
	return os.ReadFile(path)
}
