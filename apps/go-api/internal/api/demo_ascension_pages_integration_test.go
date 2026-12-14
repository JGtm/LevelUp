//go:build integration && cgo

// Garde du jeu de démonstration : chaque page du chantier Ascension (profil par dimensions, progression,
// parcours, objectifs et orientation d'escouade, suivi du coach) doit recevoir de quoi s'afficher. Le test
// construit la démo synthétique sur un dossier temporaire, monte le routeur du serveur dessus et échoue si
// l'une des réponses est vide au sens de la page (aucune dimension mesurée, aucun objectif, journal vide...).
package api_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"levelup/go-api/internal/api/openapigen"
	halomigrations "levelup/go-api/internal/games/halo_infinite/migrations"
	"levelup/go-api/internal/migration"
	"levelup/go-api/internal/ops"
	"levelup/go-api/internal/platform/duckdb"
	"levelup/go-api/internal/testutil"
)

const (
	demoSlug  = "demo-player"
	demoSquad = "demo-squad-01"
)

type jsonObj = map[string]any

// buildDemoRouterOnSeed sème la démo synthétique dans un dossier temporaire (avec la configuration du dépôt,
// que le serveur lit à côté des données) et monte le routeur dessus.
func buildDemoRouterOnSeed(t *testing.T) (http.Handler, string) {
	t.Helper()
	migration.SetCareerRankTranslationsProvider(halomigrations.CareerRankTranslations)
	migration.SetTitleStepsProvider(halomigrations.StepsFor)
	root := t.TempDir()
	repo, err := testutil.RepoRoot()
	if err != nil {
		t.Fatalf("racine du dépôt: %v", err)
	}
	halomigrations.RegisterMilestonesSeedMigration(filepath.Join(repo, "config", "titles"))
	if err := os.CopyFS(root+"/config", os.DirFS(filepath.Join(repo, "config"))); err != nil {
		t.Fatalf("copie de la configuration: %v", err)
	}
	if _, err := ops.SeedDemoSynthetic(context.Background(), ops.SyntheticDemoOptions{OutDir: root, ServiceTag: "DEMO", Anchor: time.Now()}); err != nil {
		t.Fatalf("SeedDemoSynthetic: %v", err)
	}
	router, _, err := openapigen.BuildDemoRouter(context.Background(), openapigen.Options{
		Root: root, GroupStorePath: root + "/groups.json", Prestige: true,
	})
	if err != nil {
		t.Fatalf("BuildDemoRouter: %v", err)
	}
	return router, root
}

func getJSON(t *testing.T, h http.Handler, path string) jsonObj {
	t.Helper()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
	if w.Code != http.StatusOK {
		t.Fatalf("GET %s -> %d : %s", path, w.Code, w.Body.String())
	}
	var out jsonObj
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		t.Fatalf("GET %s : JSON illisible: %v", path, err)
	}
	return out
}

func list(o jsonObj, key string) []any {
	l, _ := o[key].([]any)
	return l
}

func TestDemoFeedsEveryAscensionPage(t *testing.T) {
	router, root := buildDemoRouterOnSeed(t)
	base := "/api/v1/players/" + demoSlug

	t.Run("profil : six dimensions positionnées", func(t *testing.T) {
		prof := getJSON(t, router, base+"/ascension/profile")
		measured := map[string]bool{}
		for _, d := range list(prof, "dimensions") {
			dim := d.(jsonObj)
			if dim["position"] != nil {
				measured[dim["key"].(string)] = true
			}
		}
		for _, k := range []string{"shooting", "survival", "duels", "teamplay", "objective", "resources"} {
			if !measured[k] {
				t.Errorf("dimension %q sans position en démo (mesurées : %v)", k, measured)
			}
		}
	})

	t.Run("progression : cap, objectifs, proposition avec sa portée, arc", func(t *testing.T) {
		p := getJSON(t, router, base+"/ascension/progress")
		if p["focus"] == nil {
			t.Error("aucun cap")
		}
		if len(list(p, "objectives")) == 0 {
			t.Error("aucun objectif en cours")
		}
		withReach := 0
		for _, pr := range list(p, "proposals") {
			if pr.(jsonObj)["reach"] != nil {
				withReach++
			}
		}
		if withReach == 0 {
			t.Errorf("aucune proposition avec preuve de portée : %v", p["proposals"])
		}
		if p["arc"] == nil {
			t.Error("aucun arc en cours")
		}
	})

	t.Run("parcours : journal varié, prestige, amis, défis du jeu", func(t *testing.T) {
		j := getJSON(t, router, base+"/ascension/journey")
		kinds := map[string]int{}
		for _, e := range list(j, "events") {
			kinds[e.(jsonObj)["kind"].(string)]++
		}
		if len(kinds) < 5 {
			t.Errorf("journal trop pauvre : %v", kinds)
		}
		if kinds["defi"] < 3 {
			t.Errorf("défis du jeu = %d, want >= 3 (genres : %v)", kinds["defi"], kinds)
		}
		prestige, _ := j["prestige"].(jsonObj)
		if prestige == nil {
			t.Fatal("bloc Prestige absent")
		}
		if len(list(prestige, "friends")) == 0 {
			t.Error("aucun ami classé")
		}
		if len(list(j, "streaks")) == 0 || len(list(j, "calendar")) == 0 {
			t.Error("séries ou calendrier vides")
		}
		if len(list(j, "next_milestones")) == 0 {
			t.Error("aucun jalon à venir")
		}
	})

	t.Run("escouade : orientation et objectif en cours avec progression par membre", func(t *testing.T) {
		o := getJSON(t, router, base+"/squads/"+demoSquad+"/orientation?requested_by="+demoSlug)
		measured := 0
		for _, d := range list(o, "dimensions") {
			if d.(jsonObj)["value"] != nil {
				measured++
			}
		}
		if measured < 4 {
			t.Errorf("orientation d'escouade : %d dimensions mesurées, want >= 4", measured)
		}
		ch := getJSON(t, router, base+"/squads/"+demoSquad+"/challenges")
		running := list(ch, "squad_challenges")
		if len(running) == 0 {
			t.Fatal("aucun objectif d'escouade")
		}
		first := running[0].(jsonObj)
		parts, _ := first["participants"].([]any)
		if len(parts) < 2 {
			t.Errorf("objectif d'escouade sans progression par membre : %v", first)
		}
	})

	t.Run("suivi du coach : entonnoir et filtre d'atteignabilité", func(t *testing.T) {
		// La route d'administration est fermée en démo (403) : on lit par le comptage qu'elle sert.
		pdb := openDemoPlayerDB(t, root)
		counts, err := duckdb.CollectCoachTracking(context.Background(), pdb, "halo_infinite", time.Now().AddDate(-1, 0, 0))
		if err != nil {
			t.Fatalf("CollectCoachTracking: %v", err)
		}
		if counts.Funnel.Proposed == 0 || counts.Funnel.Accepted == 0 || counts.Funnel.Succeeded == 0 {
			t.Errorf("entonnoir vide : %+v", counts.Funnel)
		}
		if counts.ReachFilter.Candidates == 0 || counts.ReachFilter.TooEasy+counts.ReachFilter.TooHard == 0 {
			t.Errorf("filtre d'atteignabilité vide : %+v", counts.ReachFilter)
		}
	})
}

// openDemoPlayerDB ouvre en lecture la base du joueur démo (par le chemin de lecture des bases possiblement
// tenues par le serveur).
func openDemoPlayerDB(t *testing.T, root string) *sql.DB {
	t.Helper()
	db, release, err := duckdb.OpenReadForQuery(filepath.Join(root, "players", "DEMO", "stats.duckdb"))
	if err != nil {
		t.Fatalf("ouverture de la base joueur démo: %v", err)
	}
	t.Cleanup(release)
	return db
}
