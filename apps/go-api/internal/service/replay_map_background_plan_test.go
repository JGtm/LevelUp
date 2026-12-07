package service

// replay_map_background_plan_test.go — LE PLAN VECTORIEL DES MURS N'EST PLUS SERVI.
//
// Le sidecar d'un fond porte encore le vecteur `plan` (ADR 0048, amendement du 2026-12-06), mais le
// client web ne le dessine plus : la reponse du service ne le porte pas, que le sidecar l'ait ou non,
// et un sidecar au plan illisible sert quand meme le calage.

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"levelup/go-api/internal/domain/title"
)

const sidecarAvecPlan = `{"schemaVersion":1,"module":"ridgeline",` +
	`"mapNames":["cliffhanger","cliffhanger_ridgeline"],"image":"ridgeline.png",` +
	`"source":"test","generatedAt":"2026-08-10T20:25:25Z","style":"encre",` +
	`"calibration":{"metersPerPixel":0.092,"originX":-57.3,"originY":78.87,` +
	`"widthPx":1633,"heightPx":1627,"convention":"x = originX + (px+0.5)*mpp"},` +
	`"stats":{"anchors":14,"anchorsInFrame":14,"anchorsWithGround":14},` +
	`"plan":{"source":"navmesh module any","vertices":5,"faces":2,` +
	`"edges":[[0,0,1,0],[1,0,1,1.5],[-2.25,3,0,0]]}}`

// reponseSansPlan sert la carte depuis `sidecar` et verifie que le calage passe et que le champ `plan` est absent.
func reponseSansPlan(t *testing.T, sidecar string) {
	t.Helper()
	root := fondDeCarte(t, title.DefaultSlug, "cliffhanger", "ridgeline", true)
	if sidecar != "" {
		ecrire(t, title.NewPathResolver(root).MapBackgroundMetaPath(title.DefaultSlug, "ridgeline"), sidecar)
	}
	repo := &mapNamesStub{mapID: "asset-cliffhanger", names: []string{"Cliffhanger"}}
	svc := NewReplayService(title.DefaultSlug, root, repo, nil)

	bg, err := svc.MapBackgroundForMap(context.Background(), "asset-cliffhanger")
	if err != nil {
		t.Fatalf("MapBackgroundForMap: %v", err)
	}
	if bg.Calibration.MetersPerPixel != 0.092 {
		t.Errorf("calage perdu : %+v", bg.Calibration)
	}
	blob, err := json.Marshal(bg)
	if err != nil {
		t.Fatal(err)
	}
	var champs map[string]json.RawMessage
	if err := json.Unmarshal(blob, &champs); err != nil {
		t.Fatal(err)
	}
	if _, present := champs["plan"]; present {
		t.Errorf("le champ plan ne doit pas etre servi : %s", blob)
	}
}

func TestMapBackgroundForMap_NeServPasLePlanDesMurs(t *testing.T) {
	reponseSansPlan(t, sidecarAvecPlan)
}

func TestMapBackgroundForMap_SansPlanLeChampEstAbsent(t *testing.T) {
	reponseSansPlan(t, "")
}

// Un plan illisible ne prive pas le client du calage ni de l'image.
func TestMapBackgroundForMap_PlanIllisibleSertLeCalage(t *testing.T) {
	corrompu := strings.Replace(sidecarAvecPlan, `"edges":[[0,0,1,0],[1,0,1,1.5],[-2.25,3,0,0]]`, `"edges":"pas un tableau"`, 1)
	if corrompu == sidecarAvecPlan {
		t.Fatal("le sidecar de test n'a pas ete corrompu")
	}
	reponseSansPlan(t, corrompu)
}
