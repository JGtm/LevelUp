package ascension

import (
	"context"
	"errors"
	"testing"

	"levelup/go-api/internal/campaign"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/progression/records"
)

// fakeCampaigns ne sert que Ended : les autres méthodes du port ne sont pas lues par le parcours.
type fakeCampaigns struct {
	port.CampaignService
	ended []campaign.ImprovementCampaign
	err   error
}

func (f fakeCampaigns) Ended(context.Context, string, string) ([]campaign.ImprovementCampaign, error) {
	return f.ended, f.err
}

func endedCap(id, axis string, status campaign.CampaignStatus, startedDaysAgo, endedDaysAgo int, snapshot float64, final *float64) campaign.ImprovementCampaign {
	return endedCapOfKind(id, axis, campaign.AxisKindRadar, status, startedDaysAgo, endedDaysAgo, snapshot, final)
}

func endedCapOfKind(id, axis string, kind campaign.AxisKind, status campaign.CampaignStatus, startedDaysAgo, endedDaysAgo int, snapshot float64, final *float64) campaign.ImprovementCampaign {
	end := at(endedDaysAgo)
	return campaign.ImprovementCampaign{
		ID: id, Axis: axis, AxisKind: kind, Status: status,
		StartedAt: at(startedDaysAgo), EndedAt: &end,
		SnapshotValue: snapshot, SnapshotSample: 20, CurrentValueRaw: final,
	}
}

func TestJourney_CapsClosDansLeJournal(t *testing.T) {
	caps := fakeCampaigns{ended: []campaign.ImprovementCampaign{
		endedCap("cap-ok", "combat", campaign.StatusCompleted, 30, 2, 50, ptr(57.0)),
		endedCap("cap-ab", "survival", campaign.StatusAbandoned, 12, 6, 40, nil),
		endedCap("cap-old", "combat", campaign.StatusCompleted, 500, 400, 40, ptr(45.0)),
	}}
	svc := newTestService(fakeProgression{}, &fakeActivity{}, func(d *JourneyDeps) { d.Campaigns = caps })

	fr := i18n.WithContext(context.Background(), i18n.Locale("fr"))
	got, err := svc.Journey(fr, "jg", "halo_infinite", port.AscensionJourneyQuery{Kinds: []string{domain.JourneyKindCap}}, journeyNow)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Events) != 2 {
		t.Fatalf("attendu 2 caps (le cap hors des 12 mois est écarté), reçu %+v", got.Events)
	}
	ok, ab := got.Events[0], got.Events[1]
	if ok.ID != "cap-ok" || ok.Kind != "cap" || ok.Label != "Cap clos : Combat" {
		t.Errorf("cap clos: %+v", ok)
	}
	if ok.Detail != "De 50 à 57 · 28 j" {
		t.Errorf("détail du cap clos: %q", ok.Detail)
	}
	if ab.ID != "cap-ab" || ab.Label != "Cap abandonné : Survie" || ab.Detail != "Résultat non mesuré · 6 j" {
		t.Errorf("cap abandonné: %+v", ab)
	}

	en := i18n.WithContext(context.Background(), i18n.Locale("en"))
	gotEn, _ := svc.Journey(en, "jg", "halo_infinite", port.AscensionJourneyQuery{Kinds: []string{domain.JourneyKindCap}}, journeyNow)
	if gotEn.Events[0].Label != "Focus closed: Combat" || gotEn.Events[0].Detail != "From 50 to 57 · 28 d" {
		t.Errorf("en: %+v", gotEn.Events[0])
	}
}

// Un cap sur une dimension porte le libellé du Profil ; un cap clos d'une ancienne version garde son ancien
// libellé (axe de radar ou composante de la note), sans erreur.
func TestJourney_CapDimensionEtCapDUneAncienneVersion(t *testing.T) {
	caps := fakeCampaigns{ended: []campaign.ImprovementCampaign{
		endedCapOfKind("cap-dim", "teamplay", campaign.AxisKindDimension, campaign.StatusCompleted, 20, 2, 45, ptr(52.0)),
		endedCapOfKind("cap-lusr", "win_factor", campaign.AxisKindLUSRComponent, campaign.StatusAbandoned, 20, 4, 0.5, nil),
		endedCapOfKind("cap-inconnu", "axe_disparu", campaign.AxisKindRadar, campaign.StatusAbandoned, 20, 5, 1, nil),
	}}
	svc := newTestService(fakeProgression{}, &fakeActivity{}, func(d *JourneyDeps) { d.Campaigns = caps })
	fr := i18n.WithContext(context.Background(), i18n.Locale("fr"))
	got, err := svc.Journey(fr, "jg", "halo_infinite", port.AscensionJourneyQuery{Kinds: []string{domain.JourneyKindCap}}, journeyNow)
	if err != nil || len(got.Events) != 3 {
		t.Fatalf("événements = %+v (err %v), attendu 3", got.Events, err)
	}
	labels := map[string]string{}
	for _, e := range got.Events {
		labels[e.ID] = e.Label
	}
	if labels["cap-dim"] != "Cap clos : Jeu d'équipe" {
		t.Errorf("cap sur une dimension : %q", labels["cap-dim"])
	}
	if labels["cap-lusr"] != "Cap abandonné : Facteur de victoire" || labels["cap-inconnu"] != "Cap abandonné : axe_disparu" {
		t.Errorf("anciens caps : %q, %q", labels["cap-lusr"], labels["cap-inconnu"])
	}
}

func TestJourney_CapsEnPanneRetirentLeGenreSeulement(t *testing.T) {
	svc := newTestService(fakeProgression{}, &fakeActivity{}, func(d *JourneyDeps) {
		d.Campaigns = fakeCampaigns{err: errors.New("base indisponible")}
	})
	got, err := svc.Journey(context.Background(), "jg", "halo_infinite", port.AscensionJourneyQuery{}, journeyNow)
	if err != nil || len(got.Events) != 0 {
		t.Fatalf("une lecture de caps en panne ne casse pas le parcours: %v %+v", err, got.Events)
	}
}

// Les repères de la courbe de note couvrent les douze mois, quels que soient le filtre et la limite du journal.
func TestJourney_RepèresDeLaCourbeIndependantsDuJournal(t *testing.T) {
	svc := newTestService(fakeProgression{
		recs: port.PlayerRecords{History: []records.RecordHistory{
			{ID: "rh-old", Metric: "kda", Value: 9, Period: records.RecordPeriodAllTime, AchievedAt: at(300)},
			{ID: "rh-new", Metric: "kda", Value: 10, Period: records.RecordPeriodAllTime, AchievedAt: at(2)},
		}},
	}, &fakeActivity{}, func(d *JourneyDeps) {
		d.Objectives = fakeObjectives{objs: []port.JourneyObjective{
			{ID: "ch-1", Label: "a", Status: port.JourneyObjectiveCompleted, At: at(1)},
			{ID: "ch-2", Label: "b", Status: port.JourneyObjectiveCompleted, At: at(3)},
		}}
		d.Tiers = fakeTiers{gains: []port.JourneyTierGain{{ID: "77", At: at(200), RatingType: "csr", Tier: "Platinum", SubTier: 3}}}
	})
	got, err := svc.Journey(context.Background(), "jg", "halo_infinite",
		port.AscensionJourneyQuery{Kinds: []string{"objectif"}, Limit: 1}, journeyNow)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Events) != 1 {
		t.Fatalf("le journal reste borné: %+v", got.Events)
	}
	ids := map[string]bool{}
	for _, m := range got.RatingMarks {
		ids[m.ID] = true
		if m.Kind != "record" && m.Kind != "arc" && m.Kind != "palier" {
			t.Errorf("genre hors repères: %+v", m)
		}
	}
	for _, want := range []string{"rh-old", "rh-new", "77"} {
		if !ids[want] {
			t.Errorf("repère %s absent: %+v", want, got.RatingMarks)
		}
	}
}
