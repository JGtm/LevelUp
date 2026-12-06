package service

// Le plan des murs selon le mode joué : l'image de la famille du mode quand elle diffère du plan commun, le plan
// commun sinon, et jamais autre chose que le plan commun sur la route par carte.

import (
	"context"
	"expvar"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/port"
)

const tablePlanModesTest = `
[meta]
title_slug = "halo_infinite"
schema_version = 1
[[families]]
id = "infection"
variant_contains = ["infection"]
[[families]]
id = "slayer"
variant_contains = ["slayer"]
`

// sidecarAvecPlanModes : deux familles, une qui diffère (autres modes), une identique (infection).
const planModesTest = `"planModes":{"families":[` +
	`{"family":"infection","status":"identique"},` +
	`{"family":"other_modes","status":"differente","image":"ridgeline.plan.other_modes.webp"}]},`

func fondAvecPlanParMode(t *testing.T, variante string) (*replayService, string) {
	t.Helper()
	root := fondDeCarte(t, title.DefaultSlug, "cliffhanger", "ridgeline", true)
	res := title.NewPathResolver(root)
	sidecar := strings.Replace(sidecarAvecPlan, `"plan":{`, `"planImage":"ridgeline.plan.webp",`+planModesTest+`"plan":{`, 1)
	ecrire(t, res.MapBackgroundMetaPath(title.DefaultSlug, "ridgeline"), sidecar)
	ecrire(t, res.MapBackgroundImageFilePath(title.DefaultSlug, "ridgeline.plan.webp"), "RIFFcommun")
	ecrire(t, res.MapBackgroundImageFilePath(title.DefaultSlug, "ridgeline.plan.other_modes.webp"), "RIFFautres")
	ecrire(t, filepath.Join(res.TitleMappingsDir(title.DefaultSlug), fichierFamillesDePlan), tablePlanModesTest)
	reg := &registreSpawnStub{
		mapNamesStub: mapNamesStub{mapID: "asset-cliffhanger", names: []string{"Cliffhanger"}},
		matchs:       []port.SpawnMatch{{MatchID: "match-1", MapID: "asset-cliffhanger", Variant: variante}},
	}
	return NewReplayService(title.DefaultSlug, root, reg, nil).(*replayService), root
}

func TestMapBackgroundPlanImage_PlanDuModeDuMatch(t *testing.T) {
	cas := []struct {
		nom, variante, attendu string
	}{
		{"mode a plan different", "Team Slayer:Arena", "RIFFautres"},
		{"mode au plan identique", "Infection:Arena", "RIFFcommun"},
		{"mode absent de la table", "Fiesta:Arena", "RIFFcommun"},
	}
	for _, c := range cas {
		t.Run(c.nom, func(t *testing.T) {
			svc, _ := fondAvecPlanParMode(t, c.variante)
			blob, _, err := svc.MapBackgroundPlanImage(context.Background(), "match-1")
			if err != nil || string(blob) != c.attendu {
				t.Fatalf("plan servi = %q, %v ; attendu %q", blob, err, c.attendu)
			}
		})
	}
}

func TestMapBackgroundPlanImage_ParCarteGardeLePlanCommun(t *testing.T) {
	svc, _ := fondAvecPlanParMode(t, "Team Slayer:Arena")
	blob, _, err := svc.MapBackgroundPlanImageForMap(context.Background(), "asset-cliffhanger")
	if err != nil || string(blob) != "RIFFcommun" {
		t.Fatalf("par carte = %q, %v ; attendu le plan commun", blob, err)
	}
}

func TestMapBackgroundPlanImage_ModeAbsentEstCompte(t *testing.T) {
	svc, _ := fondAvecPlanParMode(t, "Fiesta:Arena")
	avant := planModeNonMappe.Value()
	if _, _, err := svc.MapBackgroundPlanImage(context.Background(), "match-1"); err != nil {
		t.Fatal(err)
	}
	if got := planModeNonMappe.Value() - avant; got != 1 {
		t.Errorf("compteur du mode non mappe : +%d, attendu +1", got)
	}
	if expvar.Get("replay_plan_mode_non_mappe") == nil {
		t.Error("compteur non publie")
	}
}

func TestMapBackgroundPlanImage_SansTableOuSansRegistreLePlanCommun(t *testing.T) {
	svc, root := fondAvecPlanParMode(t, "Team Slayer:Arena")
	// Sans registre des matchs : le mode est inconnu.
	sans := NewReplayService(title.DefaultSlug, root, &mapNamesStub{mapID: "asset-cliffhanger", names: []string{"Cliffhanger"}}, nil)
	if blob, _, err := sans.MapBackgroundPlanImage(context.Background(), "match-1"); err != nil || string(blob) != "RIFFcommun" {
		t.Fatalf("sans registre = %q, %v", blob, err)
	}
	// Sans la table : titre sans plan par mode.
	chemin := filepath.Join(title.NewPathResolver(root).TitleMappingsDir(title.DefaultSlug), fichierFamillesDePlan)
	if err := os.Remove(chemin); err != nil {
		t.Fatal(err)
	}
	if blob, _, err := svc.MapBackgroundPlanImage(context.Background(), "match-1"); err != nil || string(blob) != "RIFFcommun" {
		t.Fatalf("sans table = %q, %v", blob, err)
	}
}
