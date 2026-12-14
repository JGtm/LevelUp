package prestige

import (
	"context"
	"testing"
	"time"
)

// reachingMatches : alice (xA) et bob (xB) valent chacun la valeur donnée sur deux matchs communs (cible 10).
func setSquadValues(svc *service, a, b float64) {
	svc.deps.SquadMatches = &fakeSquadMatchProvider{matches: []SquadMatchMetric{
		{MatchID: "m1", Xuids: []string{xA, xB}, Values: map[string]float64{xA: a, xB: b}},
		{MatchID: "m2", Xuids: []string{xA, xB}, Values: map[string]float64{xA: a, xB: b}},
	}}
}

func creditedUsers(repo *recordingPrestigeRepo) map[string]int {
	out := map[string]int{}
	for _, ev := range repo.emitted {
		out[ev.UserID]++
	}
	return out
}

// Une seule règle : chaque participant inscrit a atteint la cible. Les inscrits qui l'ont atteinte sont
// crédités une fois ; un membre non inscrit (ici bob) sous la cible, ou un ami hors application, ne bloque rien
// et n'est pas crédité.
func TestSquadSuccess_EnrolledReachedOthersBelowTarget(t *testing.T) {
	svc, repo, scRepo := creditFixture(true)
	svc.deps.Squads.(*fakeSquadRepo).members = append(svc.deps.Squads.(*fakeSquadRepo).members,
		SquadMember{SquadID: "sq1", Xuid: "xuid-friend", Gamertag: "Ami"})
	friend := "xuid-friend"
	svc.deps.SquadMatches = &fakeSquadMatchProvider{matches: []SquadMatchMetric{
		{MatchID: "m1", Xuids: []string{xA, xB, friend}, Values: map[string]float64{xA: 20, xB: 1, friend: 1}},
		{MatchID: "m2", Xuids: []string{xA, xB, friend}, Values: map[string]float64{xA: 20, xB: 1, friend: 1}},
	}} // alice atteint largement ; bob (non inscrit) et l'ami restent sous la cible
	scRepo.participants = []SquadChallengeParticipant{{UserID: "alice", ChosenTier: TierLegendary}}

	evaluate(t, svc, "alice")
	evaluate(t, svc, "bob")
	got := creditedUsers(repo)
	if got["alice"] != 1 || len(got) != 1 {
		t.Fatalf("crédits = %v, attendu alice une fois et personne d'autre", got)
	}
	if want := PPForCompletion(svc.deps.Tuning, TierLegendary, true, DataFull); repo.emitted[0].PPAmount != want {
		t.Errorf("points = %d, attendu %d (palier choisi)", repo.emitted[0].PPAmount, want)
	}
}

// Un inscrit sous la cible : l'objectif n'est pas réussi, rien n'est versé, et il reste « en cours ».
func TestSquadSuccess_EnrolledBelowTargetIsNotSucceeded(t *testing.T) {
	svc, repo, scRepo := creditFixture(true)
	setSquadValues(svc, 20, 1)
	scRepo.participants = []SquadChallengeParticipant{{UserID: "alice"}, {UserID: "bob"}}
	evaluate(t, svc, "alice")
	if len(repo.emitted) != 0 {
		t.Fatalf("crédits = %d, attendu 0 (bob inscrit n'a pas atteint la cible)", len(repo.emitted))
	}
	running, err := svc.squadHasRunningChallenge(context.Background(), "sq1")
	if err != nil || !running {
		t.Errorf("objectif en cours = %v (err %v), attendu vrai", running, err)
	}
}

// Un objectif sans inscrit n'est jamais réussi, ni crédité, ni « terminé ».
func TestSquadSuccess_NoEnrolledNeverSucceeds(t *testing.T) {
	svc, repo, scRepo := creditFixture(true)
	scRepo.participants = nil
	evaluate(t, svc, "alice")
	if len(repo.emitted) != 0 {
		t.Fatalf("crédits = %d, attendu 0 sans inscrit", len(repo.emitted))
	}
}

// Le crédit et la lecture « objectif en cours » donnent la même réponse sur les mêmes données : l'objectif est
// réglé (plus en cours) exactement quand le crédit a lieu.
func TestSquadSuccess_CreditAndRunningAgree(t *testing.T) {
	done := time.Now().UTC()
	cases := []struct {
		name         string
		a, b         float64
		participants []SquadChallengeParticipant
		storedDone   map[string]bool // participants dont la réussite est rangée (même vérité que le calcul)
	}{
		{"inscrits tous atteints, non-inscrit sous la cible", 20, 1, []SquadChallengeParticipant{{UserID: "alice"}}, map[string]bool{"alice": true}},
		{"un inscrit sous la cible", 20, 1, []SquadChallengeParticipant{{UserID: "alice"}, {UserID: "bob"}}, map[string]bool{"alice": true}},
		{"tous inscrits atteints", 20, 20, []SquadChallengeParticipant{{UserID: "alice"}, {UserID: "bob"}}, map[string]bool{"alice": true, "bob": true}},
		{"aucun inscrit", 20, 20, nil, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			svc, repo, scRepo := creditFixture(true)
			setSquadValues(svc, c.a, c.b)
			scRepo.participants = c.participants
			evaluate(t, svc, "alice")
			credited := len(repo.emitted) > 0

			stored := make([]SquadChallengeParticipant, len(c.participants))
			for i, p := range c.participants {
				if c.storedDone[p.UserID] {
					p.CompletedAt = &done
				}
				stored[i] = p
			}
			scRepo.participants = stored
			running, err := svc.squadHasRunningChallenge(context.Background(), "sq1")
			if err != nil {
				t.Fatal(err)
			}
			if credited == running {
				t.Errorf("crédit = %v, en cours = %v : les deux lectures doivent être opposées", credited, running)
			}
		})
	}
}

// La progression d'un membre non inscrit reste servie, avec le champ `enrolled` qui la distingue.
func TestSquadSuccess_MembersCarryEnrolledFlag(t *testing.T) {
	svc, _, scRepo := creditFixture(true)
	setSquadValues(svc, 20, 1)
	scRepo.participants = []SquadChallengeParticipant{{UserID: "alice"}}
	views, err := svc.ListSquadChallenges(context.Background(), "sq1", "alice")
	if err != nil || len(views) != 1 || len(views[0].Members) != 2 {
		t.Fatalf("vues = %+v (err %v)", views, err)
	}
	byName := map[string]SquadMemberProgress{}
	for _, m := range views[0].Members {
		byName[m.Gamertag] = m
	}
	if a := byName["Alice"]; !a.Enrolled || !a.Reached {
		t.Errorf("Alice = %+v, attendu inscrite et atteinte", a)
	}
	if b := byName["Bob"]; b.Enrolled || b.Reached {
		t.Errorf("Bob = %+v, attendu non inscrit et sous la cible (progression indicative servie)", b)
	}
}
