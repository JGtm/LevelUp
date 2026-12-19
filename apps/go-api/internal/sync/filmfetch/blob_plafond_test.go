package filmfetch

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/JGtm/halo-api/infinite"

	"levelup/go-api/internal/observability"
)

func TestPlafondBlob(t *testing.T) {
	if got := plafondBlob(1000); got != 1000+blobMarge {
		t.Fatalf("plafond avec annonce = %d, attendu %d", got, 1000+blobMarge)
	}
	if got := plafondBlob(0); got != blobPlafondSansAnnonce {
		t.Fatalf("plafond sans annonce = %d, attendu %d", got, blobPlafondSansAnnonce)
	}
}

// Un blob plus gros que la taille annoncée plus la marge est refusé sans nouvelle tentative : erreur
// typée, comptée.
func TestDownloadBlob_DepassementDuPlafondRefuse(t *testing.T) {
	var requetes atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requetes.Add(1)
		_, _ = w.Write(make([]byte, 1000+blobMarge+1024))
	}))
	t.Cleanup(srv.Close)
	avant := observability.LoadCounter(compteurBlobTropGros)

	_, err := clientBlobTest(srv).downloadBlob(context.Background(), srv.URL+"/filmChunk3", 1000)

	if !errors.Is(err, infinite.ErrBlobTropGros) {
		t.Fatalf("err = %v, attendu infinite.ErrBlobTropGros", err)
	}
	if n := requetes.Load(); n != 1 {
		t.Fatalf("%d requêtes, attendu 1 (refus définitif, pas de reprise)", n)
	}
	if got := observability.LoadCounter(compteurBlobTropGros) - avant; got != 1 {
		t.Fatalf("compteur +%d, attendu +1", got)
	}
}

// Sans taille annoncée, le plafond nommé borne la lecture.
func TestDownloadBlob_SansAnnonceBorneParLePlafondNomme(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		buf := make([]byte, 1<<20)
		for written := 0; written <= blobPlafondSansAnnonce; written += len(buf) {
			if _, err := w.Write(buf); err != nil {
				return
			}
		}
	}))
	t.Cleanup(srv.Close)

	_, err := clientBlobTest(srv).downloadBlob(context.Background(), srv.URL+"/filmChunk3", 0)
	if !errors.Is(err, infinite.ErrBlobTropGros) {
		t.Fatalf("err = %v, attendu infinite.ErrBlobTropGros", err)
	}
}

// Un blob de la taille annoncée passe, avec la marge comme tolérance de lecture seulement.
func TestDownloadBlob_SousLePlafondPasse(t *testing.T) {
	corps := zlibCompress(t, []byte("morceau"))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(corps) }))
	t.Cleanup(srv.Close)

	out, err := clientBlobTest(srv).downloadBlob(context.Background(), srv.URL+"/filmChunk3", len(corps))
	if err != nil || string(out) != "morceau" {
		t.Fatalf("out=%q err=%v", out, err)
	}
}

// Un film dont un morceau est servi bien plus gros que l'annonce est refusé en entier, sans être
// rendu ni classé perdu : le morceau n'est pas lu en entier, la lecture s'arrête au plafond.
func TestGetFilmChunks_MorceauAuDessusDuPlafondRefuse(t *testing.T) {
	blobs := map[string][]byte{}
	var entrees []map[string]any
	for i, typ := range []int{FilmChunkTypeHeader, FilmChunkTypeReplicationData, FilmChunkTypeHighlightEvents} {
		nom := "c" + string(rune('0'+i)) + ".bin"
		blobs["/"+nom] = zlibCompress(t, []byte("contenu-"+nom))
		entree := filmChunkEntry(i, typ, nom)
		entree["ChunkSize"] = len(blobs["/"+nom])
		entrees = append(entrees, entree)
	}
	blobs["/c1.bin"] = make([]byte, entrees[1]["ChunkSize"].(int)+blobMarge+4096)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/spectate") {
			_ = json.NewEncoder(w).Encode(filmManifestJSON("http://blobs.test/", entrees))
			return
		}
		_, _ = w.Write(blobs[r.URL.Path])
	}))
	t.Cleanup(srv.Close)

	avant := observability.LoadCounter(compteurBlobTropGros)
	chunks, found, err := newFilmTestClient(srv).GetFilmChunks(context.Background(), testFilmMatchUUID)

	if !errors.Is(err, infinite.ErrBlobTropGros) {
		t.Fatalf("err = %v, attendu infinite.ErrBlobTropGros", err)
	}
	if found || chunks != nil {
		t.Errorf("film rendu malgré le dépassement : found=%v, %d chunks", found, len(chunks))
	}
	if IsFilmGoneErr(err) {
		t.Error("blob trop gros classé film PERDU : le marqueur terminal serait posé")
	}
	if d := observability.LoadCounter(compteurBlobTropGros) - avant; d != 1 {
		t.Errorf("%s += %d, attendu 1", compteurBlobTropGros, d)
	}
}
