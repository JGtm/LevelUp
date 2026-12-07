package assets

// fetcher_discovery_map_variants.go — fetcher des images de carte DÉRIVÉES (KindMapHero,
// KindMapThumb) : l'image d'une carte, réduite et encodée en JPEG.
//
// Sources : la grande image vient toujours de Discovery UGC. La vignette part de l'image locale
// curée de la carte (map_images_registry, static/maps) quand elle existe, de la miniature Discovery
// sinon : la démo et le hors ligne ont ainsi leurs vignettes pour les cartes curées.
//
// Contrairement à KindMapImage (redirection 302 vers l'URL CDN de la miniature), ces deux kinds
// rendent un BinaryPayload que le resolver persiste sur le disque : l'image n'est jamais téléchargée
// à chaque affichage. L'obtention des octets est INJECTÉE (MapImageBytesFetcher), comme celle de
// l'URL de la miniature, pour éviter le cycle assets -> haloadapter ; la fermeture vit côté câblage
// (api/map_images_wire.go) et porte la capability du titre.

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"
)

const (
	// MapImageMaxBytes plafonne les octets bruts acceptés d'une image de carte (Discovery publie des
	// images de 150 Ko à 1 Mo) : au-delà, la source est jugée anormale. Le plafond est passé à la
	// lecture du CDN (la source rend ErrMapImageTooLarge sans lire le corps entier) ; il borne aussi
	// l'image locale.
	MapImageMaxBytes = 16 << 20
	// mapImageFetchTimeout borne l'obtention d'une image de carte (image locale, versions jouées, appel Discovery, puis CDN).
	mapImageFetchTimeout = 30 * time.Second
)

// MapImageBytesFetcher rend les octets de l'image publiée d'une carte : la grande image de
// présentation si grande est vrai, la miniature sinon. (nil, nil) dit que l'image n'existe pas
// (titre sans la capability, carte sans image publiée) ; une erreur dit que la source est en panne,
// sauf ErrMapImageTooLarge (image au-delà de MapImageMaxBytes : refus, pas panne).
type MapImageBytesFetcher func(ctx context.Context, titleID, mapID, versionID string, grande bool) ([]byte, error)

// MapVersionResolver rend une version jouée de la carte, pour les kinds sans version (la vignette,
// une par carte). ok est faux si aucune version n'est connue.
type MapVersionResolver func(ctx context.Context, titleID, mapID string) (versionID string, ok bool, err error)

// discoveryMapVariantFetcher implémente Fetcher pour KindMapHero et KindMapThumb.
type discoveryMapVariantFetcher struct {
	fetch   MapImageBytesFetcher
	version MapVersionResolver
	local   MapLocalImageReader
}

// NewDiscoveryMapVariantFetcher construit le fetcher des images de carte dérivées. fetch nil :
// plus aucune image distante (ErrNotFound). version nil : la vignette d'une carte sans image locale
// répond ErrNotFound. local nil : la vignette part toujours de Discovery.
func NewDiscoveryMapVariantFetcher(fetch MapImageBytesFetcher, version MapVersionResolver, local MapLocalImageReader) Fetcher {
	return &discoveryMapVariantFetcher{fetch: fetch, version: version, local: local}
}

func (f *discoveryMapVariantFetcher) Supports(k Kind) bool {
	return k == KindMapHero || k == KindMapThumb
}

// Fetch obtient l'image, la réduit et l'encode. Erreurs : ErrNotFound (pas d'image, image
// illisible ou démesurée : le refus est mémorisé par la porte), ErrUpstreamUnavailable (source en
// panne : jamais mémorisé). Chaque issue négative est journalisée avant le repli.
func (f *discoveryMapVariantFetcher) Fetch(ctx context.Context, ref Ref) (Payload, error) {
	mapID := strings.TrimSpace(ref.ID)
	if mapID == "" {
		return nil, ErrNotFound
	}
	// Tout le travail (image locale, versions jouées, appel distant) est partagé par singleflight et
	// détaché de l'annulation du demandeur : un client parti ne doit ni l'interrompre pour les suivants,
	// ni faire basculer la source de l'image mise en cache vers Discovery.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), mapImageFetchTimeout)
	defer cancel()
	if ref.Kind == KindMapThumb {
		if p, ok := f.fromLocalImage(ctx, ref); ok {
			return p, nil
		}
	}
	if f.fetch == nil {
		return nil, ErrNotFound
	}
	versionID, err := f.versionOf(ctx, ref)
	if err != nil {
		return nil, err
	}
	profile, grande := mapHeroProfile, true
	if ref.Kind == KindMapThumb {
		profile, grande = mapThumbProfile, false
	}
	raw, err := f.fetch(ctx, ref.TitleID, mapID, versionID, grande)
	if errors.Is(err, ErrMapImageTooLarge) {
		slog.WarnContext(ctx, "assets: image de carte démesurée, refusée",
			append(ref.LogAttrs(), "max", MapImageMaxBytes, "err", err)...)
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("%w: image de carte %s: %v", ErrUpstreamUnavailable, mapID, err)
	}
	if len(raw) == 0 {
		slog.InfoContext(ctx, "assets: aucune image de carte publiée", ref.LogAttrs()...)
		return nil, ErrNotFound
	}
	out, mime, err := encodeMapImage(raw, profile)
	if err != nil {
		slog.WarnContext(ctx, "assets: image de carte illisible, refusée", append(ref.LogAttrs(), "err", err)...)
		return nil, ErrNotFound
	}
	return BinaryPayload{ContentType: mime, Bytes: out, ETag: contentHash(out)}, nil
}

// versionOf rend la version de la carte : celle de la Ref (grande image), sinon une version jouée
// (vignette). Aucune version connue : ErrNotFound.
func (f *discoveryMapVariantFetcher) versionOf(ctx context.Context, ref Ref) (string, error) {
	if v := strings.TrimSpace(ref.Variant); v != "" {
		return v, nil
	}
	if f.version == nil {
		return "", ErrNotFound
	}
	v, ok, err := f.version(ctx, ref.TitleID, ref.ID)
	if err != nil {
		return "", fmt.Errorf("%w: version de la carte %s: %v", ErrUpstreamUnavailable, ref.ID, err)
	}
	if !ok || v == "" {
		slog.InfoContext(ctx, "assets: aucune version jouée connue pour la vignette de carte", ref.LogAttrs()...)
		return "", ErrNotFound
	}
	return v, nil
}

// fromLocalImage tente la vignette depuis l'image locale curée. Faux : pas d'image locale, ou lecture
// ou encodage en échec (journalisé) : l'appelant passe à Discovery.
func (f *discoveryMapVariantFetcher) fromLocalImage(ctx context.Context, ref Ref) (Payload, bool) {
	if f.local == nil {
		return nil, false
	}
	raw, err := f.local(ctx, ref.TitleID, strings.TrimSpace(ref.ID))
	if err != nil {
		slog.WarnContext(ctx, "assets: image locale de carte illisible, repli sur Discovery", append(ref.LogAttrs(), "err", err)...)
		return nil, false
	}
	if len(raw) == 0 {
		return nil, false
	}
	if len(raw) > MapImageMaxBytes {
		slog.WarnContext(ctx, "assets: image locale de carte démesurée, repli sur Discovery",
			append(ref.LogAttrs(), "bytes", len(raw), "max", MapImageMaxBytes)...)
		return nil, false
	}
	out, mime, err := encodeMapImage(raw, mapThumbProfile)
	if err != nil {
		slog.WarnContext(ctx, "assets: image locale de carte non encodable, repli sur Discovery", append(ref.LogAttrs(), "err", err)...)
		return nil, false
	}
	return BinaryPayload{ContentType: mime, Bytes: out, ETag: contentHash(out)}, true
}
