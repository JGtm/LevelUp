// Package api — registry_media.go : factories services Media + Social du
// ServiceRegistry. Découpé de registry.go (god-file split, refactor 2026-05-27).
package wire

import (
	"context"

	"levelup/go-api/internal/analysis"
	"levelup/go-api/internal/api/handlers"
	"levelup/go-api/internal/config"
	"levelup/go-api/internal/games/halo_infinite"
	"levelup/go-api/internal/ops"
	"levelup/go-api/internal/platform/dblease"
	"levelup/go-api/internal/platform/duckdb"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/service"
	"levelup/go-api/internal/service/highlights"
)

// haloInfiniteModeTaxonomy est la taxonomie de classification des modes injectée dans
// MediaRepo (F1), MatchViewRepo (F15-2, filtrage neighbors) et MatchViewService
// (MatchViewHeader.ModeCategory — corrélation Fiesta du rejeu 2D, 2026-08-20). Le
// couplage games/halo_infinite vit désormais au niveau composition (registry = racine
// DI, autorisée à importer games) et NON plus dans platform/duckdb ni service.
// Actuellement Halo Infinite (seul titre avec ces surfaces en prod ; comportement
// byte-identique au code d'avant F1/F15-2). FOLLOW-UP per-titre : quand un 2e titre
// exposera média/neighbors/header filtrés, résoudre la taxonomie via le title
// resolver (comme assetURLFor).
func haloInfiniteModeTaxonomy() analysis.ModeTaxonomy {
	return analysis.ModeTaxonomy{
		InferCategory: halo_infinite.InferModeCategoryFromPairName,
		PrefixesFor:   halo_infinite.PairNamePrefixesForCategory,
		AllPrefixes:   halo_infinite.AllKnownPairNamePrefixes,
		Other:         halo_infinite.ModeCategoryOther,
	}
}

// viewerSlugFor résout le VIEWER d'une requête : le joueur dont on doit servir
// l'état de like (le cœur), par opposition au propriétaire de la page consultée.
//
// SOURCE UNIQUE de cette résolution côté lecture — les deux surfaces qui servent
// un cœur (galerie médias, onglet Médias d'un match) doivent répondre pareil,
// sinon le même clip apparaît liké sur une page et vide sur l'autre. Le résolveur
// est celui du demandeur des écritures (WithViewerResolver, câblé par le routeur) :
// le cœur affiché est celui que le like écrit.
//
// C'est le point de composition qui la fait : platform/duckdb n'a pas (et ne
// doit pas avoir) accès à la session HTTP. Retourne "" sans résolveur ou sans
// demandeur — les repos replient alors sur le propriétaire de la page
// (cf. MediaRepo.viewer, seul endroit où ce repli est décidé et justifié).
func (r *ServiceRegistry) viewerSlugFor(ctx context.Context) string {
	if r.viewer == nil {
		return ""
	}
	return r.viewer(ctx)
}

// WithViewerResolver câble la résolution du viewer des galeries (le demandeur des
// écritures de médias).
func (r *ServiceRegistry) WithViewerResolver(resolve func(context.Context) string) *ServiceRegistry {
	r.viewer = resolve
	return r
}

// mediaWriterAcquirerFor construit l'acquéreur shared_social pour un PlayerDB.
// Factorise la création de l'option pour les deux factories (Media, MediaUpload).
// Cf. commit 6 du refactor leased-writer-enforcement (atomicité likes).
func mediaWriterAcquirerFor(pdb *duckdb.PlayerDB) func() (*dblease.LeasedWriter, error) {
	return func() (*dblease.LeasedWriter, error) {
		return pdb.AcquireSharedSocialWriterTimeout(dblease.SharedLeaseTimeout)
	}
}

// Media retourne un MediaService pour le joueur.
//
// Configure WithMediaTxOpener pour activer le chemin atomique de
// SetMediaLike (transaction unique sur shared_social.duckdb), et WithAssetURL
// pour le fallback name-based d'image map dans le picker de réassociation
// (aligné sur HomeRepo / MatchViewService).
func (r *ServiceRegistry) Media(ctx context.Context, slug string) (port.MediaService, error) {
	pdb, err := r.resolve(ctx, slug)
	if err != nil {
		return nil, err
	}
	repo := duckdb.NewMediaRepo(pdb).
		WithModeTaxonomy(haloInfiniteModeTaxonomy()).
		WithViewer(r.viewerSlugFor(ctx))
	if a := r.assetURLFor(pdb.TitleSlug); a != nil {
		repo = repo.WithAssetURL(a)
	}
	opts := []service.MediaOption{
		service.WithMediaTxOpener(duckdb.NewMediaTxOpener(repo, mediaWriterAcquirerFor(pdb))),
		service.WithMediaFileRemover(r.mediaFileRemover()),
	}
	if reader := r.NewHighlights().Reader(pdb.TitleSlug); reader != nil {
		opts = append(opts, service.WithMediaMomentWindows(highlights.NewMomentWindows(reader)))
	}
	var caps config.DeploymentCapabilities
	if r.cfg != nil {
		caps = r.cfg.Capabilities
	}
	if trasher := mediaTrasherFor(caps, r.mediaFileTrasher); trasher != nil {
		opts = append(opts, service.WithMediaFileTrasher(trasher))
	}
	if revealer := mediaRevealerFor(caps, func() port.MediaFileRevealer { return ops.NewOSFileRevealer() }); revealer != nil {
		opts = append(opts, service.WithMediaFileRevealer(revealer, r.mediaCapturesBase))
	}
	return service.NewMediaService(repo, r.timezone, opts...), nil
}

// mediaTrasherFor décide de la Corbeille du système : le trasher construit par build quand la
// capacité TrashMediaSources est vraie, nil sinon (suppression définitive, instance hébergée). build
// n'est pas appelé sans la capacité.
func mediaTrasherFor(caps config.DeploymentCapabilities, build func() port.MediaFileTrasher) port.MediaFileTrasher {
	if !caps.TrashMediaSources {
		return nil
	}
	return build()
}

// mediaRevealerFor décide de l'ouverture de l'explorateur : le revealer construit par build quand la
// capacité RevealFilesInExplorer est vraie, nil sinon (la route répond comme une route inexistante).
// build n'est pas appelé sans la capacité.
func mediaRevealerFor(caps config.DeploymentCapabilities, build func() port.MediaFileRevealer) port.MediaFileRevealer {
	if !caps.RevealFilesInExplorer {
		return nil
	}
	return build()
}

// mediaFileRemover construit le port de retrait disque des médias (item 3.1).
// La base de captures est relue à chaque suppression (réglage modifiable à
// chaud) ; sans settings store, le remover ne traite que les chemins absolus
// legacy et trace les autres.
func (r *ServiceRegistry) mediaFileRemover() port.MediaFileRemover {
	return ops.NewOSMediaFileRemover(r.mediaCapturesBase)
}

// mediaCapturesBase rend le dossier de captures configuré, "" quand il n'y en a pas ou que les
// réglages sont illisibles.
func (r *ServiceRegistry) mediaCapturesBase() string {
	if r.settingsStore == nil {
		return ""
	}
	cfg, err := r.settingsStore.Load()
	if err != nil {
		return ""
	}
	return cfg.MediaCapturesBaseDir
}

// mediaFileTrasher construit le port de la Corbeille du système (capacité TrashMediaSources, profil
// desktop). Même base de captures que le remover, relue à chaque suppression.
func (r *ServiceRegistry) mediaFileTrasher() port.MediaFileTrasher {
	return ops.NewOSMediaFileTrasher(r.mediaCapturesBase)
}

// MediaUpload retourne un MediaService + métadonnées joueur pour l'upload.
// Signature conforme à handlers.MediaUploadContextFactory.
func (r *ServiceRegistry) MediaUpload(ctx context.Context, slug string) (
	port.MediaService, string, string, string, string, string, error,
) {
	pdb, err := r.resolve(ctx, slug)
	if err != nil {
		return nil, "", "", "", "", "", err
	}
	repo := duckdb.NewMediaRepo(pdb).
		WithModeTaxonomy(haloInfiniteModeTaxonomy()).
		WithViewer(r.viewerSlugFor(ctx))
	if a := r.assetURLFor(pdb.TitleSlug); a != nil {
		repo = repo.WithAssetURL(a)
	}
	mediaOpts := []service.MediaOption{service.WithMediaTxOpener(duckdb.NewMediaTxOpener(repo, mediaWriterAcquirerFor(pdb)))}
	if r.jobStore != nil {
		// Transcoding HLS async à l'upload : feed-bump rafraîchit la galerie
		// quand un clip 'processing' devient 'ready'.
		mediaOpts = append(mediaOpts, service.WithMediaTranscoding(r.jobStore, handlers.BumpMediaFeedVersion))
	}
	svc := service.NewMediaService(repo, r.timezone, mediaOpts...)
	sharedSocialPath := ""
	if pdb.SharedSocial != nil {
		sharedSocialPath = pdb.SharedSocial.Path()
	}
	// Chemin du fichier, pas d'un handle : en mode B-swap le PlayerDB n'en tient aucun sur
	// la base partagée (pdb.Shared nil), l'association des médias lit par le cache process.
	return svc, pdb.Gamertag, pdb.TitleSlug, pdb.Player.Path(), sharedSocialPath, pdb.SharedDBPath(), nil
}

// MediaPlayerCtx résout slug → (titleSlug, gamertag) sans construire de service.
// Signature conforme à handlers.MediaPlayerContextFactory.
func (r *ServiceRegistry) MediaPlayerCtx(ctx context.Context, slug string) (string, string, error) {
	pdb, err := r.resolve(ctx, slug)
	if err != nil {
		return "", "", err
	}
	return pdb.TitleSlug, pdb.Gamertag, nil
}

// Social retourne un SocialService pour le joueur.
//
// Configure un WriterAcquirer sur shared_social.duckdb pour sérialiser
// ToggleMatchFavorite avec les autres écritures (sync engine, autres handlers).
// Cf. commit 5 du refactor leased-writer-enforcement.
func (r *ServiceRegistry) Social(ctx context.Context, slug string) (port.SocialService, error) {
	pdb, err := r.resolve(ctx, slug)
	if err != nil {
		return nil, err
	}
	acquirer := func() (*dblease.LeasedWriter, error) {
		return pdb.AcquireSharedSocialWriterTimeout(dblease.SharedLeaseTimeout)
	}
	return service.NewSocialService(duckdb.NewSocialRepo(pdb), service.WithWriterAcquirer(acquirer)), nil
}
