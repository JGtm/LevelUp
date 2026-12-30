package coachadvisor_test

import (
	"context"
	"testing"
	"time"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/prestige"
	"levelup/go-api/internal/progression/coachadvisor"
)

// reachJournal : une télémétrie qui relit le dernier jugement rangé d'un modèle, comme le dépôt du joueur.
type reachJournal struct{ events []prestige.PrestigeTelemetry }

func (j *reachJournal) Emit(_ context.Context, ev prestige.PrestigeTelemetry) error {
	j.events = append(j.events, ev)
	return nil
}

func (j *reachJournal) LastReachJudgement(_ context.Context, userID, templateID string) (string, bool, error) {
	for i := len(j.events) - 1; i >= 0; i-- {
		if ev := j.events[i]; ev.UserID == userID && ev.ChallengeID == templateID {
			return ev.EventType, true, nil
		}
	}
	return "", false, nil
}

func repeatInput(now time.Time) coachadvisor.GenerateInput {
	return coachadvisor.GenerateInput{
		UserID: "u1", TitleSlug: "halo_infinite", ProactiveEnabled: true, Now: now,
		Signals: []coachadvisor.Signal{
			{Kind: coachadvisor.SignalLOWESSSoftNegative, Metric: "accuracy", LUSRComponent: "accuracy_delta", RadarAxis: "combat", Strength: 0.9},
		},
	}
}

func countStatus(repo *fakeRepo, status coachadvisor.ProposalStatus) int {
	n := 0
	for _, p := range repo.proposals {
		if p.Status == status {
			n++
		}
	}
	return n
}

// Deux générations identiques de suite : une seule proposition en attente et un seul jugement rangé.
func TestGenerateProposals_RepeatedSignalCreatesOnePendingAndOneJudgement(t *testing.T) {
	repo, tplRepo, _, deps := buildFullDeps(t)
	catalogWithAccuracy(tplRepo)
	journal := &reachJournal{}
	deps.Telemetry = journal
	svc := coachadvisor.NewService(deps)
	now := time.Date(2026, 5, 25, 0, 0, 0, 0, time.UTC)

	first, err := svc.GenerateProposals(context.Background(), repeatInput(now))
	if err != nil || len(first) != 1 {
		t.Fatalf("première génération : %d propositions (err %v), attendu 1", len(first), err)
	}
	second, err := svc.GenerateProposals(context.Background(), repeatInput(now.Add(time.Hour)))
	if err != nil {
		t.Fatal(err)
	}
	if len(second) != 0 {
		t.Errorf("seconde génération : %d propositions, attendu 0 (une est déjà en attente)", len(second))
	}
	if n := countStatus(repo, coachadvisor.ProposalPending); n != 1 {
		t.Errorf("propositions en attente = %d, attendu 1", n)
	}
	if len(journal.events) != 1 {
		t.Errorf("jugements rangés = %d, attendu 1 (le jugement n'a pas changé)", len(journal.events))
	}
	// Un jugement qui change se range : la cible devient trop dure.
	deps.Reach = constReach{values: []float64{0.40}}
	changed := coachadvisor.NewService(deps)
	if _, err := changed.GenerateProposals(context.Background(), repeatInput(now.Add(2*time.Hour))); err != nil {
		t.Fatal(err)
	}
	var forCatalog []string
	for _, ev := range journal.events {
		if ev.ChallengeID == "catalog_accuracy" {
			forCatalog = append(forCatalog, ev.EventType)
		}
	}
	if len(forCatalog) != 2 || forCatalog[1] != domain.CoachReachTooHard {
		t.Errorf("jugements du modèle = %v, attendu [kept too_hard]", forCatalog)
	}
	// Redonner le même verdict ne range rien de plus.
	before := len(journal.events)
	if _, err := changed.GenerateProposals(context.Background(), repeatInput(now.Add(3*time.Hour))); err != nil {
		t.Fatal(err)
	}
	if len(journal.events) != before {
		t.Errorf("jugements = %d, attendu %d (verdict inchangé)", len(journal.events), before)
	}
}

// Une proposition ignorée ne revient pas avant le délai anti-répétition.
func TestGenerateProposals_DismissedDoesNotComeBackBeforeCooldown(t *testing.T) {
	repo, tplRepo, _, deps := buildFullDeps(t)
	catalogWithAccuracy(tplRepo)
	svc := coachadvisor.NewService(deps)
	now := deps.Now()

	first, err := svc.GenerateProposals(context.Background(), repeatInput(now))
	if err != nil || len(first) != 1 {
		t.Fatalf("première génération : %d (err %v)", len(first), err)
	}
	if err := svc.DismissProposal(context.Background(), first[0].ID); err != nil {
		t.Fatal(err)
	}
	if countStatus(repo, coachadvisor.ProposalDismissed) != 1 {
		t.Fatal("la proposition n'est pas ignorée")
	}
	early, err := svc.GenerateProposals(context.Background(), repeatInput(now.Add(24*time.Hour)))
	if err != nil || len(early) != 0 {
		t.Fatalf("un jour après l'abandon : %d propositions (err %v), attendu 0", len(early), err)
	}
	late, err := svc.GenerateProposals(context.Background(), repeatInput(now.Add(coachadvisor.DismissedCooldown+time.Hour)))
	if err != nil || len(late) != 1 {
		t.Fatalf("après le délai : %d propositions (err %v), attendu 1", len(late), err)
	}
}

// challengeStates : un fournisseur d'objectifs dont le statut se règle, comme le service Prestige relu par
// le coach.
type challengeStates struct {
	*fakePrestigeWriter
	status map[string]prestige.ChallengeStatus
}

func (c challengeStates) GetChallenge(_ context.Context, id string) (prestige.Challenge, error) {
	st, ok := c.status[id]
	if !ok {
		return prestige.Challenge{}, prestige.ErrChallengeNotFound
	}
	return prestige.Challenge{ID: id, Status: st}, nil
}

// Une suggestion acceptée n'est pas reproposée tant que l'objectif né de son acceptation est en cours ; une fois
// cet objectif terminé (réussi, expiré, abandonné), elle peut revenir si le signal persiste.
func TestGenerateProposals_AcceptedNotRepeatedWhileObjectiveRuns(t *testing.T) {
	for _, ended := range []prestige.ChallengeStatus{prestige.StatusCompleted, prestige.StatusExpired, prestige.StatusAbandoned} {
		t.Run(string(ended), func(t *testing.T) {
			_, tplRepo, pw, deps := buildFullDeps(t)
			catalogWithAccuracy(tplRepo)
			states := challengeStates{fakePrestigeWriter: pw, status: map[string]prestige.ChallengeStatus{}}
			deps.Prestige = states
			svc := coachadvisor.NewService(deps)
			now := deps.Now()

			first, err := svc.GenerateProposals(context.Background(), repeatInput(now))
			if err != nil || len(first) != 1 {
				t.Fatalf("première génération : %d (err %v)", len(first), err)
			}
			res, err := svc.AcceptProposal(context.Background(), first[0].ID)
			if err != nil {
				t.Fatal(err)
			}
			states.status[res.ChallengeID] = prestige.StatusActive
			during, err := svc.GenerateProposals(context.Background(), repeatInput(now.Add(24*time.Hour)))
			if err != nil || len(during) != 0 {
				t.Fatalf("objectif en cours : %d propositions (err %v), attendu 0", len(during), err)
			}
			states.status[res.ChallengeID] = ended
			after, err := svc.GenerateProposals(context.Background(), repeatInput(now.Add(48*time.Hour)))
			if err != nil || len(after) != 1 {
				t.Fatalf("objectif %s : %d propositions (err %v), attendu 1", ended, len(after), err)
			}
		})
	}
}

// arcStates : un fournisseur d'arcs dont l'état se règle, comme le service Prestige relu par le coach.
type arcStates struct {
	*fakePrestigeWriter
	arc   *prestige.Arc // nil : arc introuvable
	steps []prestige.Challenge
}

func (a arcStates) GetArc(_ context.Context, id string) (prestige.Arc, error) {
	if a.arc == nil {
		return prestige.Arc{}, prestige.ErrArcNotFound
	}
	out := *a.arc
	out.ID = id
	return out, nil
}

func (a arcStates) ListChallenges(_ context.Context, userID, _ string, statuses []prestige.ChallengeStatus) ([]prestige.Challenge, error) {
	if userID != testPrestigeUserID {
		return nil, nil // les étapes sont rangées sous l'identifiant Prestige, jamais sous le xuid
	}
	var out []prestige.Challenge
	for _, c := range a.steps {
		for _, st := range statuses {
			if c.Status == st {
				out = append(out, c)
			}
		}
	}
	return out, nil
}

func arcInput(now time.Time) coachadvisor.GenerateInput {
	return coachadvisor.GenerateInput{
		UserID: "u1", TitleSlug: "halo_infinite", ProactiveEnabled: true, Now: now,
		Signals: []coachadvisor.Signal{
			{Kind: coachadvisor.SignalLOWESSSoftNegative, Metric: "accuracy", LUSRComponent: "accuracy_delta", RadarAxis: "combat", Strength: 0.85},
			{Kind: coachadvisor.SignalCombatPatternActive, Metric: "kda", RadarAxis: "combat", Strength: 0.75},
		},
	}
}

// Une suggestion d'arc acceptée n'est pas reproposée tant que l'arc est en cours (non terminé, au moins une
// étape brouillon ou active) ; terminé, abandonné (étapes toutes terminées ou abandonnées) ou supprimé, il
// peut revenir si le signal persiste.
func TestGenerateProposals_AcceptedArcNotRepeatedWhileArcRuns(t *testing.T) {
	done := time.Date(2026, 5, 25, 0, 0, 0, 0, time.UTC)
	step := func(st prestige.ChallengeStatus) prestige.Challenge {
		return prestige.Challenge{ArcID: "arc_test_1", Status: st}
	}
	cases := []struct {
		name   string
		arc    *prestige.Arc
		steps  []prestige.Challenge
		repeat bool
	}{
		{"en cours", &prestige.Arc{}, []prestige.Challenge{step(prestige.StatusCompleted), step(prestige.StatusActive)}, false},
		{"termine", &prestige.Arc{CompletedAt: &done}, []prestige.Challenge{step(prestige.StatusCompleted)}, true},
		{"abandonne", &prestige.Arc{}, []prestige.Challenge{step(prestige.StatusAbandoned), step(prestige.StatusAbandoned)}, true},
		{"supprime", nil, nil, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, tplRepo, pw, deps := buildFullDeps(t)
			catalogWithAccuracy(tplRepo)
			tplRepo.templates["catalog_kda"] = prestige.Template{
				ID: "catalog_kda", TitleSlug: "halo_infinite", Metric: "kda", RadarAxes: []string{"combat"}, Source: "catalog",
			}
			states := arcStates{fakePrestigeWriter: pw}
			deps.Prestige = states
			svc := coachadvisor.NewService(deps)
			now := deps.Now()

			first, err := svc.GenerateProposals(context.Background(), arcInput(now))
			if err != nil || len(first) != 1 || first[0].Kind != coachadvisor.ProposalKindArc {
				t.Fatalf("première génération : %+v (err %v), attendu un arc", first, err)
			}
			res, err := svc.AcceptProposal(context.Background(), first[0].ID)
			if err != nil || res.ArcID == "" {
				t.Fatalf("acceptation : %+v (err %v)", res, err)
			}
			states.arc, states.steps = tc.arc, tc.steps
			deps.Prestige = states
			again, err := coachadvisor.NewService(deps).GenerateProposals(context.Background(), arcInput(now.Add(24*time.Hour)))
			if err != nil {
				t.Fatal(err)
			}
			if got := len(again) == 1; got != tc.repeat {
				t.Errorf("%s : %d proposition(s), reproposée attendue = %v", tc.name, len(again), tc.repeat)
			}
		})
	}
}

// Un modèle né d'une synthèse passée reste dans le catalogue partagé, avec un ratio pour cible : il ne se propose
// jamais comme un modèle du catalogue, sinon l'objectif viserait 1,25 au lieu d'une valeur.
func TestGenerateProposals_SynthesizedTemplateNeverServedAsCatalog(t *testing.T) {
	_, tplRepo, _, deps := buildFullDeps(t)
	tplRepo.templates["synth_kda"] = prestige.Template{
		ID: "synth_kda", TitleSlug: "halo_infinite", Metric: "kda", RadarAxes: []string{"combat"},
		Source: prestige.TemplateSourceCoachSynthesized, NormalTarget: 1.1, HeroicTarget: 1.25, LegendaryTarget: 1.4,
	}
	in := arcInput(deps.Now())
	in.Signals = in.Signals[1:]
	out, err := coachadvisor.NewService(deps).GenerateProposals(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range out {
		if p.Origin == coachadvisor.OriginCatalog {
			t.Errorf("modèle %s servi comme un modèle du catalogue", p.TemplateID)
		}
	}
}
