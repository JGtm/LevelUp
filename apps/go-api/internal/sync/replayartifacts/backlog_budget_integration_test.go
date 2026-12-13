//go:build integration

package replayartifacts

// backlog_budget_integration_test.go — LA LIMITE D UNE PASSE EST SON TEMPS, PAS UN NOMBRE DE MATCHS.
//
// Un match synchronise l'est en totalite, film traite compris : `maxPerCycle` n'est qu'un garde-fou
// (cf. sa declaration). Sur une base reelle :
//
//	budget large   le cycle met en file TOUS les matchs en retard, bien au-dela des cinq d'avant ;
//	budget court   le cycle s'arrete ENTRE deux matchs sur l'horloge, et l'arriere publie pour
//	               l'ordonnanceur (`filmbacklog`) compte ce que la passe n'a pas atteint.
//
// MUTATION QUI DOIT LES FAIRE ROUGIR : remettre `maxPerCycle` a 5 (le premier echoue) ou retirer le
// controle du budget de `enqueueAll` (le second echoue).

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"testing"
	"time"

	titlePkg "levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/replaybuild"
	"levelup/go-api/internal/sync/filmbacklog"
)

// retardEnFile : vingt matchs au registre, une mise en file qui met `delai` a repondre et depose
// l'artefact (l'ouvrier simule), et les Deps du cycle.
func retardEnFile(t *testing.T, delai time.Duration) (d Deps, enfiles *[]string) {
	t.Helper()
	db := baseRegistre(t)
	repoRoot := racineAvecTitres(t, titlePkg.DefaultSlug)
	t0 := time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC)
	for i := 0; i < 20; i++ {
		inscrireAuRegistre(t, db, fmt.Sprintf("%08d-1111-4000-8000-000000000000", i),
			t0.Add(time.Duration(i)*time.Hour), 0)
	}
	filmbacklog.Reset()
	enfiles = new([]string)
	d = Deps{
		Placement: replaybuild.PlacementWorker,
		RepoRoot:  repoRoot,
		TitleSlug: titlePkg.DefaultSlug,
		WithRead:  func(ctx context.Context, _ string, fn func(*sql.DB)) { fn(db) },
		Enqueue: func(_ context.Context, _, matchID string, _ int) error {
			time.Sleep(delai)
			poserArtefact(t, repoRoot, matchID)
			*enfiles = append(*enfiles, matchID)
			return nil
		},
	}
	return d, enfiles
}

func TestRun_LeBudgetDeTempsEstLaSeuleLimiteDuLot(t *testing.T) {
	d, enfiles := retardEnFile(t, 5*time.Millisecond)
	d.Budget = time.Minute

	Run(context.Background(), d, nil)

	if len(*enfiles) != 20 {
		t.Errorf("matchs mis en file = %d, attendu 20 : la passe doit aller au bout, le garde-fou de %d ne "+
			"doit pas la couper a cinq", len(*enfiles), maxPerCycle)
	}
	if got := filmbacklog.Lire(titlePkg.DefaultSlug).Rejeux; got != 0 {
		t.Errorf("arriere des rejeux = %d, attendu 0 apres une passe qui a tout traite", got)
	}
}

func TestRun_ArretSurLeBudgetDeTempsEtArrierePublie(t *testing.T) {
	d, enfiles := retardEnFile(t, 40*time.Millisecond)
	d.Budget = 100 * time.Millisecond // ~3 mises en file de 40 ms

	Run(context.Background(), d, nil)

	traites := len(*enfiles)
	if traites < 1 || traites >= 20 {
		t.Fatalf("matchs mis en file = %d : la passe devait s'arreter sur le budget de temps, entre 1 et 19", traites)
	}
	if got, want := filmbacklog.Lire(titlePkg.DefaultSlug).Rejeux, 20-traites; got != want {
		t.Errorf("arriere des rejeux = %d, attendu %d (20 - %d mis en file) : l'arriere decrit l'etat "+
			"APRES la passe, budget de temps compris", got, want, traites)
	}

	// Le cycle suivant reprend le solde, et lui seul (les artefacts poses quittent le retard).
	d.Budget = time.Minute
	Run(context.Background(), d, nil)
	if len(*enfiles) != 20 {
		t.Errorf("mis en file au total = %d, attendu 20 (chaque match une seule fois)", len(*enfiles))
	}
	if got := filmbacklog.Lire(titlePkg.DefaultSlug).Rejeux; got != 0 {
		t.Errorf("arriere des rejeux = %d, attendu 0 une fois le solde repris", got)
	}
}

// L'arriéré publié pour le joueur du cycle ne compte que les matchs auxquels il a pris part ; celui d'un autre joueur
// du titre n'est pas touché, et l'arriéré du titre reste celui du registre entier.
func TestRun_ArriereDuJoueur_ComptePasLesMatchsDesAutres(t *testing.T) {
	const (
		joueurA = "2000000000000001"
		joueurB = "2000000000000002"
	)
	d, enfiles := retardEnFile(t, 40*time.Millisecond)
	d.Budget = 100 * time.Millisecond
	d.XUID = joueurA
	db := baseRegistreDe(d)
	for i := 0; i < 20; i++ {
		xuid := joueurB
		if i%2 == 0 {
			xuid = joueurA
		}
		if _, err := db.Exec(`INSERT INTO match_participants (match_id, xuid) VALUES (?, ?)`,
			fmt.Sprintf("%08d-1111-4000-8000-000000000000", i), xuid); err != nil {
			t.Fatalf("participant: %v", err)
		}
	}

	Run(context.Background(), d, nil)

	traites := len(*enfiles)
	if traites < 1 || traites >= 20 {
		t.Fatalf("matchs mis en file = %d, attendu entre 1 et 19", traites)
	}
	restantsA := 0
	for i := 0; i < 20; i += 2 {
		if !slices.Contains(*enfiles, fmt.Sprintf("%08d-1111-4000-8000-000000000000", i)) {
			restantsA++
		}
	}
	if got := filmbacklog.LireJoueur(titlePkg.DefaultSlug, joueurA).Rejeux; got != restantsA {
		t.Errorf("arriéré du joueur = %d, attendu %d (ses matchs non traités)", got, restantsA)
	}
	if got := filmbacklog.LireJoueur(titlePkg.DefaultSlug, joueurB).Rejeux; got != 0 {
		t.Errorf("arriéré de l'autre joueur = %d : sa passe n'a pas tourné, rien n'est publié pour lui", got)
	}
	if got, want := filmbacklog.Lire(titlePkg.DefaultSlug).Rejeux, 20-traites; got != want {
		t.Errorf("arriéré du titre = %d, attendu %d", got, want)
	}
}

// baseRegistreDe rend la base du registre que lit le cycle (le segment de lecture des Deps).
func baseRegistreDe(d Deps) *sql.DB {
	var db *sql.DB
	d.WithRead(context.Background(), "test", func(r *sql.DB) { db = r })
	return db
}

// L'arriéré du joueur ne compte pas ce que la passe a déjà mis en file : un match enfilé n'a pas encore son artefact
// (l'ouvrier le dépose plus tard), mais il n'est plus à rattraper. Compté, l'arriéré du joueur dépassait la réalité
// et retenait le rejeu de ses notes.
func TestRun_ArriereDuJoueur_NeComptePasCeQuiEstDejaEnFile(t *testing.T) {
	const (
		joueurA = "2000000000000001"
		joueurB = "2000000000000002"
	)
	d, enfiles := retardEnFile(t, 40*time.Millisecond)
	d.Budget = 100 * time.Millisecond
	d.XUID = joueurA
	d.Enqueue = func(_ context.Context, _, matchID string, _ int) error {
		time.Sleep(40 * time.Millisecond)
		*enfiles = append(*enfiles, matchID) // l'ouvrier n'a pas encore déposé l'artefact
		return nil
	}
	db := baseRegistreDe(d)
	for i := 0; i < 20; i++ {
		xuid := joueurB
		if i%2 == 0 {
			xuid = joueurA
		}
		if _, err := db.Exec(`INSERT INTO match_participants (match_id, xuid) VALUES (?, ?)`,
			fmt.Sprintf("%08d-1111-4000-8000-000000000000", i), xuid); err != nil {
			t.Fatalf("participant: %v", err)
		}
	}

	Run(context.Background(), d, nil)

	if len(*enfiles) < 1 || len(*enfiles) >= 20 {
		t.Fatalf("matchs mis en file = %d, attendu entre 1 et 19", len(*enfiles))
	}
	restantsA := 0
	for i := 0; i < 20; i += 2 {
		if !slices.Contains(*enfiles, fmt.Sprintf("%08d-1111-4000-8000-000000000000", i)) {
			restantsA++
		}
	}
	if got := filmbacklog.LireJoueur(titlePkg.DefaultSlug, joueurA).Rejeux; got != restantsA {
		t.Errorf("arriéré du joueur = %d, attendu %d (ses seuls matchs ni mis en file ni cuits)", got, restantsA)
	}
}
