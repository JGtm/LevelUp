package teammates

// teammates_db_busy_test.go — une lecture secondaire de la page Escouade qui expire parce que la
// base partagée est tenue par un écrivain doit se dire par UN code `db_busy`, jamais par une
// liste de chargements en panne ni par des blocs amputés sans un mot.

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/platform/duckdb/sharedprovider"
	"levelup/go-api/internal/platform/readbusy"
)

func pageAvecLecteur(t *testing.T, loader *fakeSquadLoader) domain.TeammatesPageResponse {
	t.Helper()
	repo := newExtraTeammateRepo()
	svc := NewTeammatesService(repo, nil).
		WithPlayerMatchesRepo(newSynthMockFromRows(repo.synthRows, repo.synthErr), "halo_infinite", "Test").
		WithSquadLoader(loader)
	resp, err := svc.GetPage(readbusy.With(context.Background()), "px", domain.TeammatesQueryRequest{
		SelectedGamertags: []string{"AllyA", "AllyB"},
	})
	if err != nil {
		t.Fatalf("GetPage: %v", err)
	}
	return resp
}

func compterCode(issues []domain.DataIssue, code string) int {
	n := 0
	for _, it := range issues {
		if it.Code == code {
			n++
		}
	}
	return n
}

// Une expiration de lecture (radar, par minute...) suffit à rendre db_busy, une seule fois même
// quand toutes les lectures expirent.
func TestGetPage_DBBusy_ExpirationDUneLectureSecondaire(t *testing.T) {
	expiree := fmt.Errorf("load: %w", sharedprovider.ErrSwapTimeout)
	resp := pageAvecLecteur(t, &fakeSquadLoader{errByGT: map[string]error{"AllyA": expiree, "AllyB": expiree, "Test": expiree}})
	if n := compterCode(resp.DataIssues, domain.DataIssueDBBusy); n != 1 {
		t.Fatalf("db_busy attendu une fois, obtenu %d : %+v", n, resp.DataIssues)
	}
	for _, it := range resp.DataIssues {
		if it.Detail != "" && it.Code == domain.DataIssueDBBusy {
			t.Errorf("db_busy sans détail attendu, obtenu %q", it.Detail)
		}
	}
}

// Une autre panne garde son propre code et ne produit pas db_busy.
func TestGetPage_DBBusy_AutrePanneGardeSonCode(t *testing.T) {
	resp := pageAvecLecteur(t, &fakeSquadLoader{errByGT: map[string]error{"AllyA": errors.New("disque illisible")}})
	if n := compterCode(resp.DataIssues, domain.DataIssueDBBusy); n != 0 {
		t.Errorf("aucun db_busy attendu, obtenu %d : %+v", n, resp.DataIssues)
	}
}

// Aucune expiration : aucune entrée db_busy.
func TestGetPage_DBBusy_AbsentSansExpiration(t *testing.T) {
	resp := pageAvecLecteur(t, &fakeSquadLoader{})
	if n := compterCode(resp.DataIssues, domain.DataIssueDBBusy); n != 0 {
		t.Errorf("aucun db_busy attendu, obtenu %d", n)
	}
}

// Une expiration n'est pas rangée comme une panne : ni coéquipier « heatmap_teammate » ni autre
// entrée de chargement, db_busy la couvre seule.
func TestGetPage_DBBusy_ExpirationNEstPasUnePanneListee(t *testing.T) {
	expiree := fmt.Errorf("load: %w", sharedprovider.ErrSwapTimeout)
	resp := pageAvecLecteur(t, &fakeSquadLoader{errByGT: map[string]error{"AllyA": expiree}})
	if len(resp.DataIssues) != 1 || resp.DataIssues[0].Code != domain.DataIssueDBBusy {
		t.Fatalf("db_busy seul attendu, obtenu %+v", resp.DataIssues)
	}
}

// Une expiration d'un chargement qui passe par dataIssues.add (sans marqueur posé par le
// fournisseur) suffit aussi, et n'ajoute pas d'entrée de panne.
func TestDataIssuesAdd_ExpirationMarqueLaRequeteSansEntree(t *testing.T) {
	ctx := readbusy.With(context.Background())
	d := &dataIssues{}
	d.add(ctx, domain.DataIssueTeammateMatches, "AllyA", fmt.Errorf("x: %w", sharedprovider.ErrSwapFailed))
	d.add(ctx, domain.DataIssueTeammateMatches, "AllyB", errors.New("autre"))
	d.busy(ctx)
	d.busy(ctx)
	codes := map[string]int{}
	for _, it := range d.list() {
		codes[it.Code]++
	}
	if codes[domain.DataIssueDBBusy] != 1 || codes[domain.DataIssueTeammateMatches] != 1 || len(d.list()) != 2 {
		t.Fatalf("attendu 1 db_busy + 1 teammate_matches, obtenu %+v", d.list())
	}
}
