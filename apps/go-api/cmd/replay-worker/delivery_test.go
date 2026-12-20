package main

// delivery_test.go — ce que devient un job quand le serveur refuse l'artefact : un 413 le rend en
// échec avec son motif, toute autre panne le laisse au bail.

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"levelup/go-api/internal/api/handlers"
	"levelup/go-api/internal/domain"
)

// livrerSurRefus livre un artefact à un serveur qui répond `status` au dépôt, rend compte comme
// processJob, et rend les comptes rendus reçus et l'erreur de livraison.
func livrerSurRefus(t *testing.T, status int) ([]handlers.BuildQueueCompleteRequest, error) {
	t.Helper()
	var rendus []handlers.BuildQueueCompleteRequest
	srv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/build-queue/artifact":
			http.Error(rw, "<html>refus</html>", status) // le corps HTML d'nginx
		case "/build-queue/complete":
			var recu handlers.BuildQueueCompleteRequest
			if err := json.NewDecoder(r.Body).Decode(&recu); err != nil {
				t.Errorf("décodage du compte rendu: %v", err)
			}
			rendus = append(rendus, recu)
		default:
			t.Errorf("route inattendue: %s", r.URL.Path)
		}
	}))
	defer srv.Close()
	w := &worker{identity: workerIdentity{workerID: "w-1"}, client: newProtocolClient(srv.URL, "tok")}
	job := &domain.BuildQueueJob{JobID: "job-1", MatchID: "m-1"}
	_, err := w.deliverArtifact(context.Background(), job, []byte(`{"matchId":"m-1"}`))
	w.reportResult(context.Background(), job, "", err)
	return rendus, err
}

func TestDeliverArtifact_413_EchecDefinitifAvecSonMotif(t *testing.T) {
	rendus, err := livrerSurRefus(t, http.StatusRequestEntityTooLarge)
	if !errors.Is(err, errArtifactTooLarge) || errors.Is(err, errArtifactNotDelivered) {
		t.Fatalf("err = %v, attendu errArtifactTooLarge seul", err)
	}
	if len(rendus) != 1 {
		t.Fatalf("%d compte(s) rendu(s), attendu 1 : sans lui le job repart en file", len(rendus))
	}
	r := rendus[0]
	if r.Succeeded || r.ErrorCode != domain.BuildJobErrorCodeArtifactTooLarge {
		t.Fatalf("compte rendu = %+v, attendu un échec %q", r, domain.BuildJobErrorCodeArtifactTooLarge)
	}
	if !strings.Contains(r.ErrorMessage, "413") || strings.Contains(r.ErrorMessage, "<html>") {
		t.Fatalf("motif = %q, attendu la mention 413 sans le corps HTML", r.ErrorMessage)
	}
}

func TestDeliverArtifact_AutrePanne_LaisseeAuBail(t *testing.T) {
	rendus, err := livrerSurRefus(t, http.StatusBadGateway)
	if !errors.Is(err, errArtifactNotDelivered) {
		t.Fatalf("err = %v, attendu errArtifactNotDelivered", err)
	}
	if len(rendus) != 0 {
		t.Fatalf("compte rendu inattendu : %+v", rendus)
	}
}
