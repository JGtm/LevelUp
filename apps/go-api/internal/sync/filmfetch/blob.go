package filmfetch

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"levelup/go-api/internal/observability"

	"github.com/JGtm/halo-api/infinite"
	"github.com/JGtm/halo-infinite-film-decoder/decfilm"
	"golang.org/x/sync/errgroup"
)

// Compteurs expvar du téléchargement des blobs de film (convention observability :
// "<categorie>_<sous_cle>" en snake_case). La brique les signale par ses crochets ; ce paquet les
// compte.
const (
	// metricBlobRetrySuccess : blobs obtenus grâce à une nouvelle tentative — sans elle, c'était
	// un film déclaré illisible.
	metricBlobRetrySuccess = "halo_api_blob_retry_success"
	// metricBlobRetryExhausted : abandons après épuisement des tentatives.
	metricBlobRetryExhausted = "halo_api_blob_retry_exhausted"
	// compteurChunkIncomplet : blobs reçus d'une autre taille que celle annoncée, refusés.
	compteurChunkIncomplet = "film_fetch_chunk_incomplet"
	// cleJournalBlobReseau : clé anti-rafale du journal d'abandon sur échec réseau (une panne fait
	// échouer tous les téléchargements de blobs en rafale).
	cleJournalBlobReseau = "log_throttle_halo_api_download_blob"
	// compteurBlobTropGros : blobs refusés parce que leur corps dépasse le plafond de lecture.
	compteurBlobTropGros = "film_fetch_blob_trop_gros"
)

// Limites de lecture du corps d'un blob (voir plafondBlob).
const (
	// blobMarge : octets tolérés au-delà de la taille annoncée avant de refuser la lecture. Le contrôle
	// d'égalité de la brique refuse de toute façon un blob d'une autre taille ; la marge ne sert qu'à
	// borner la mémoire.
	blobMarge = 64 << 10
	// blobPlafondSansAnnonce : plafond de lecture d'un blob dont le manifeste n'annonce aucune taille. Le
	// plus gros morceau mesuré de l'archive (49 256 morceaux, 1 631 films) pèse 3,1 Mo ; 32 Mo laisse
	// plus de dix fois cette marge.
	blobPlafondSansAnnonce = 32 << 20
)

// crochets : les compteurs et le journal limité que ce paquet pose sur le client des blobs.
func crochets() infinite.Crochets {
	return infinite.Crochets{
		BlobEpuise:        func() { observability.AddInt(metricBlobRetryExhausted, 1) },
		BlobIncomplet:     func() { observability.IncCounter(compteurChunkIncomplet) },
		JournalBlobReseau: journalBlobReseau,
	}
}

// compterReprise compte une reprise réussie pour un blob LISIBLE obtenu en `essais` essais (> 1).
// L'appelant ne l'appelle qu'après la décompression : un blob obtenu en reprise mais illisible n'est
// pas une reprise réussie.
func compterReprise(essais int) {
	if essais > 1 {
		observability.AddInt(metricBlobRetrySuccess, 1)
	}
}

// journalBlobReseau journalise l'abandon d'un blob sur échec RÉSEAU, au plus une fois par fenêtre
// de rafale ; le nombre de journaux étouffés depuis le dernier est porté par le suivant.
func journalBlobReseau(ctx context.Context, blobURL string, essais int, err error) {
	if allow, since := observability.AllowThrottledLog(cleJournalBlobReseau, observability.NetworkFloodWindow); allow {
		slog.WarnContext(ctx, "halo_api: downloadBlob échec réseau",
			"url", blobURL, "attempts", essais, "err", err, "throttled_since_last", since)
	}
}

// plafondBlob est la limite de lecture du corps d'un blob : la taille annoncée plus blobMarge, ou
// blobPlafondSansAnnonce quand le manifeste n'annonce rien. Un corps plus gros est refusé sans être lu
// en entier.
func plafondBlob(tailleAnnoncee int) int64 {
	if tailleAnnoncee > 0 {
		return int64(tailleAnnoncee) + blobMarge
	}
	return blobPlafondSansAnnonce
}

// downloadBlob télécharge un blob du CDN par la brique (reprise, taille annoncée contrôlée, lecture
// bornée par plafondBlob) et le décompresse. `tailleAnnoncee` (> 0) est la taille du blob BRUT que le
// manifeste annonce ; 0 = aucun contrôle d'égalité, plafond blobPlafondSansAnnonce. Un blob plus gros
// que le plafond rend [infinite.ErrBlobTropGros], définitif, journalisé et compté.
func (f *Films) downloadBlob(ctx context.Context, blobURL string, tailleAnnoncee int) ([]byte, error) {
	brut, essais, err := f.telechargerBrut(ctx, blobURL, tailleAnnoncee)
	if err != nil {
		return nil, err
	}
	data, err := inflateBlob(brut)
	if err != nil {
		return nil, err
	}
	compterReprise(essais)
	return data, nil
}

// inflateBlob décompresse le corps zlib d'un blob (le CDN des films sert le zlib brut, format de
// stockage des films, sans `Content-Encoding`).
func inflateBlob(raw []byte) ([]byte, error) {
	out, err := decfilm.Decompresser(raw)
	if err != nil {
		return nil, fmt.Errorf("downloadBlob: %w", err)
	}
	return out, nil
}

// telechargerBruts télécharge en parallèle (infinite.FilmChunkParallelism) les blobs `chunks` du film
// sous `prefixe`, chacun avec la lecture bornée de plafondBlob, et rend leurs octets compressés DANS
// L'ORDRE de `chunks`. La première erreur annule les téléchargements en cours ; elle est préfixée par
// `caller`, l'index du morceau et `matchID`.
func (f *Films) telechargerBruts(ctx context.Context, prefixe string, chunks []infinite.FilmChunkMetaDTO, caller, matchID string) ([]infinite.FragmentBrut, error) {
	out := make([]infinite.FragmentBrut, len(chunks))
	eg, egCtx := errgroup.WithContext(ctx)
	eg.SetLimit(infinite.FilmChunkParallelism)
	for i, ch := range chunks {
		eg.Go(func() error {
			brut, essais, err := f.telechargerBrut(egCtx, infinite.BuildChunkURL(prefixe, ch.FileRelativePath), ch.ChunkSize)
			if err != nil {
				return fmt.Errorf("%s chunk %d(%s): %w", caller, ch.Index, matchID, err)
			}
			out[i] = infinite.FragmentBrut{Index: ch.Index, ChunkType: ch.ChunkType, Brut: brut,
				StartMS: ch.ChunkStartTimeOffsetMilliseconds, DurationMS: ch.DurationMilliseconds, Essais: essais}
			return nil
		})
	}
	if err := eg.Wait(); err != nil {
		return nil, err
	}
	return out, nil
}

// telechargerBrut télécharge un blob COMPRESSÉ avec la lecture bornée de plafondBlob ; un dépassement
// est journalisé et compté.
func (f *Films) telechargerBrut(ctx context.Context, blobURL string, tailleAnnoncee int) ([]byte, int, error) {
	brut, essais, err := f.blobs.DownloadBlobLimite(ctx, blobURL, tailleAnnoncee, plafondBlob(tailleAnnoncee))
	if errors.Is(err, infinite.ErrBlobTropGros) {
		observability.IncCounter(compteurBlobTropGros)
		slog.WarnContext(ctx, "filmfetch: blob plus gros que le plafond de lecture, refusé",
			"url", blobURL, "annonce", tailleAnnoncee, "plafond", plafondBlob(tailleAnnoncee), "err", err)
	}
	return brut, essais, err
}
