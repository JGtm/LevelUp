//go:build cgo

// Package wire — build_queue_transport_gzip_cgo_test.go : le dépôt d'un artefact COMPRESSÉ, sur la même pile réelle que
// build_queue_transport_e2e_cgo_test.go (qui couvre le dépôt non compressé d'un ouvrier plus ancien).
package wire

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"levelup/go-api/internal/domain"
	titlePkg "levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/ops"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/replayartifact"
	syncpkg "levelup/go-api/internal/sync"

	"github.com/JGtm/halo-infinite-film-decoder/replay"
)

// postEncoded dépose un corps sous un Content-Encoding donné et rend (status, corps).
func postEncoded(t *testing.T, srv *httptest.Server, path, encoding string, body []byte) (int, []byte) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, srv.URL+path, bytes.NewReader(body))
	if err != nil {
		t.Fatalf("requête %s: %v", path, err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Content-Encoding", encoding)
	req.Header.Set("Authorization", "Bearer "+transportToken)
	resp, err := srv.Client().Do(req)
	if err != nil {
		t.Fatalf("appel %s: %v", path, err)
	}
	defer func() { _ = resp.Body.Close() }()
	payload, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, payload
}

// pack compresse comme l'ouvrier.
func pack(t *testing.T, doc []byte) []byte {
	t.Helper()
	packed, err := replayartifact.Pack(doc)
	if err != nil {
		t.Fatalf("Pack: %v", err)
	}
	return packed
}

// TestTransport_GrosArtefactCompresse : un rejeu dont le JSON dépasse le plafond d'octets reçus passe en gzip, et le
// disque porte le document envoyé, octet pour octet. Le même document non compressé est refusé.
func TestTransport_GrosArtefactCompresse(t *testing.T) {
	srv, reg, repoRoot := transportStack(t)
	job := enqueueTransportJob(t, reg, transportMatchID)
	claimTransportJob(t, srv, transportWorker)

	doc := transportDoc(transportMatchID)
	for i := range 700_000 {
		doc.Tracks[0].Points = append(doc.Tracks[0].Points, replay.Point{T: i + 2, X: float32(i%997) / 7, Y: float32(i%991) / 3})
	}
	sent, err := json.Marshal(doc)
	if err != nil {
		t.Fatalf("sérialisation: %v", err)
	}
	if len(sent) <= domain.MaxBuildArtifactBytes {
		t.Fatalf("le document de test fait %d octets, il doit dépasser %d", len(sent), domain.MaxBuildArtifactBytes)
	}
	path := artifactPath(job.JobID, transportWorker)
	if code, payload := postJSON(t, srv, path, sent); code != http.StatusRequestEntityTooLarge {
		t.Fatalf("même document non compressé : status %d (attendu 413) body=%s", code, payload)
	}
	if code, payload := postEncoded(t, srv, path, domain.BuildArtifactContentEncoding, pack(t, sent)); code != http.StatusOK {
		t.Fatalf("dépôt compressé : status %d body=%s", code, payload)
	}
	onDisk, err := replayartifact.ReadBytes(titlePkg.NewPathResolver(repoRoot).ReplayArtifactPath(titlePkg.DefaultSlug, transportMatchID))
	if err != nil {
		t.Fatalf("artefact illisible: %v", err)
	}
	if !bytes.Equal(onDisk, sent) {
		t.Fatalf("artefact rangé ≠ artefact envoyé (%d octets vs %d)", len(onDisk), len(sent))
	}
}

// TestTransport_RefusCompresse : les refus propres au corps compressé n'écrivent rien sur le disque.
func TestTransport_RefusCompresse(t *testing.T) {
	srv, reg, repoRoot := transportStack(t)
	job := enqueueTransportJob(t, reg, transportMatchID)
	claimTransportJob(t, srv, transportWorker)
	valide, _ := json.Marshal(transportDoc(transportMatchID))
	// Un document VALIDE suivi d'espaces : seule la borne de taille peut le refuser.
	horsBorne := append(bytes.Clone(valide), bytes.Repeat([]byte(" "), domain.MaxBuildArtifactJSONBytes)...)

	disque := titlePkg.NewPathResolver(repoRoot).ReplayArtifactPath(titlePkg.DefaultSlug, transportMatchID)
	for _, c := range []struct {
		nom, encoding string
		body          []byte
		attend        int
	}{
		{"décompressé au-delà de la borne", "gzip", pack(t, horsBorne), http.StatusRequestEntityTooLarge},
		{"gzip illisible", "gzip", valide, http.StatusBadRequest},
		{"encodage inconnu", "br", valide, http.StatusUnsupportedMediaType},
	} {
		if len(c.body) > domain.MaxBuildArtifactBytes {
			t.Fatalf("%s : corps de %d octets, le refus viendrait du plafond d'octets reçus", c.nom, len(c.body))
		}
		code, payload := postEncoded(t, srv, artifactPath(job.JobID, transportWorker), c.encoding, c.body)
		if code != c.attend {
			t.Errorf("%s : status %d (attendu %d) body=%s", c.nom, code, c.attend, payload)
		}
		if _, err := os.Stat(disque); !os.IsNotExist(err) {
			t.Fatalf("%s : un artefact a été écrit alors que le dépôt est refusé", c.nom)
		}
	}
}

// TestEnqueueReplayBuildJob_RejeuTropGros_SansRelance : après un refus pour taille, la mise en file automatique ne
// reprend pas le match (ni job, ni résolution du film) ; l'action admin le peut, et sa réussite lève le refus.
func TestEnqueueReplayBuildJob_RejeuTropGros_SansRelance(t *testing.T) {
	ctx := context.Background()
	reg := buildQueueRegistry(t)
	faits := 0
	reg.replayJobFactsFn = func(context.Context, string, string) (string, []string, port.MatchFacts, error) {
		faits++
		return transportMatchID, nil, port.MatchFacts{}, nil
	}
	reg.replayFilmResolver = &stubFilmResolver{found: true, refs: []syncpkg.FilmChunkRef{{URL: "https://cdn/0"}}}
	auto := func() error {
		return reg.EnqueueReplayBuildJob(ctx, titlePkg.DefaultSlug, transportMatchID, domain.BuildPriorityRecent)
	}
	rendre := func(req ops.CompleteBuildJobRequest) {
		t.Helper()
		job, err := reg.monitoringStore.ClaimBuildJob(ctx, transportWorker, "", "")
		if err != nil || job == nil {
			t.Fatalf("prise: job=%v err=%v", job, err)
		}
		req.JobID, req.WorkerID = job.JobID, transportWorker
		if err := reg.monitoringStore.CompleteBuildJob(ctx, req); err != nil {
			t.Fatalf("compte rendu: %v", err)
		}
	}

	if err := auto(); err != nil {
		t.Fatalf("première mise en file: %v", err)
	}
	rendre(ops.CompleteBuildJobRequest{ErrorCode: domain.BuildJobErrorCodeArtifactTooLarge, ErrorMessage: "413"})
	avant := faits
	if err := auto(); err == nil {
		t.Fatal("un rejeu refusé pour sa taille a été remis en file automatiquement")
	}
	if faits != avant {
		t.Error("le refus doit précéder toute lecture du match et toute résolution du film")
	}
	if _, created, err := reg.EnqueueReplayBuild(ctx, titlePkg.DefaultSlug, transportMatchID); err != nil || !created {
		t.Fatalf("l'action admin doit pouvoir relancer : created=%v err=%v", created, err)
	}
	rendre(ops.CompleteBuildJobRequest{Succeeded: true})
	if err := auto(); err != nil {
		t.Fatalf("après une relance réussie, la mise en file automatique doit repasser: %v", err)
	}
}
