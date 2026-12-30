package prestige

import (
	"context"
	"testing"
)

func pilotTemplate(id, source string, heroic, legendary, mythic float64) Template {
	return Template{
		ID: id, Source: source, Cadence: CadenceDaily, WindowType: WindowSession, EvalType: EvalThreshold,
		Metric: "FieldKDA", NormalTarget: 1.1, HeroicTarget: heroic, LegendaryTarget: legendary, MythicTarget: mythic,
	}
}

// Les cibles d'un modèle fabriqué par le coach sont des ratios : le mode pilote ne le tire jamais.
func TestEnablePilotMode_IgnoreLesModelesDuCoach(t *testing.T) {
	for range 20 {
		svc, chRepo, _, _, _, tplRepo := buildFullService()
		tplRepo.templates = []Template{
			pilotTemplate("syn_1", TemplateSourceCoachSynthesized, 1.25, 1.5, 2),
			pilotTemplate("tpl_1", "catalog", 1.35, 1.6, 2),
		}
		if _, err := svc.EnablePilotMode(context.Background(), "u1", "halo_infinite"); err != nil {
			t.Fatalf("EnablePilotMode: %v", err)
		}
		if len(chRepo.createdChallenges) != 1 || chRepo.createdChallenges[0].TemplateID != "tpl_1" {
			t.Fatalf("objectifs créés = %+v ; attendu le seul modèle du catalogue", chRepo.createdChallenges)
		}
	}
}

// Moyenne du joueur : 1. Une cible trop facile fait essayer un autre modèle, puis un palier plus haut.
func TestEnablePilotMode_CibleTropFacile(t *testing.T) {
	cases := map[string]struct {
		templates  []Template
		wantID     string
		wantTarget float64
	}{
		"autre modèle": {
			[]Template{pilotTemplate("facile", "catalog", 0.9, 1.6, 2), pilotTemplate("bon", "catalog", 1.35, 1.6, 2)},
			"bon", 1.35,
		},
		"palier supérieur": {[]Template{pilotTemplate("facile", "catalog", 0.9, 1.4, 2)}, "facile", 1.4},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			for range 20 {
				svc, chRepo, _, _, _, tplRepo := buildFullService()
				tplRepo.templates = append([]Template(nil), tc.templates...)
				out, err := svc.EnablePilotMode(context.Background(), "u1", "halo_infinite")
				if err != nil {
					t.Fatalf("EnablePilotMode: %v", err)
				}
				if out.Daily == nil || out.Daily.TemplateID != tc.wantID || out.Daily.Target != tc.wantTarget {
					t.Fatalf("quotidien = %+v ; attendu %s à %v", out.Daily, tc.wantID, tc.wantTarget)
				}
				if chRepo.createCount != 1 {
					t.Fatalf("objectifs créés = %d ; attendu 1", chRepo.createCount)
				}
			}
		})
	}
}

// Rien d'assez difficile : aucun objectif, sans erreur pour le joueur.
func TestEnablePilotMode_ToutTropFacile(t *testing.T) {
	svc, chRepo, _, _, _, tplRepo := buildFullService()
	tplRepo.templates = []Template{pilotTemplate("facile", "catalog", 0.7, 0.8, 0.9)}
	out, err := svc.EnablePilotMode(context.Background(), "u1", "halo_infinite")
	if err != nil || out.Daily != nil || chRepo.createCount != 0 {
		t.Fatalf("daily=%v créés=%d err=%v ; attendu aucun objectif", out.Daily, chRepo.createCount, err)
	}
}
