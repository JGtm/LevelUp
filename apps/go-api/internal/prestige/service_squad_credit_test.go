package prestige

import (
	"context"
	"fmt"
	"testing"
	"time"
)

// recordingPrestigeRepo garde les événements émis et les rend à ListEvents : le crédit unique par
// (objectif, membre) se lit dessus, comme sur la table prestige_events.
type recordingPrestigeRepo struct {
	stubPrestigeRepo
}

func (r *recordingPrestigeRepo) ListEvents(_ context.Context, userID, titleSlug string, _ time.Time) ([]PrestigeEvent, error) {
	var out []PrestigeEvent
	for _, ev := range r.emitted {
		if ev.UserID == userID && ev.TitleSlug == titleSlug {
			out = append(out, ev)
		}
	}
	return out, nil
}

// creditFixture : l'escouade sq1 (alice, bob), l'objectif sc1 (cible 10 par membre). Les valeurs des
// matchs décident de la réussite : both = les deux membres atteignent la cible.
func creditFixture(bothReach bool) (*service, *recordingPrestigeRepo, *fakeSquadChallengeRepo) {
	svc, scRepo, _, _, _ := squadEvalFixture()
	scRepo.participants = []SquadChallengeParticipant{{UserID: "alice"}, {UserID: "bob"}} // les deux membres sont inscrits
	repo := &recordingPrestigeRepo{}
	svc.deps.Prestige = repo
	if bothReach {
		svc.deps.SquadMatches = &fakeSquadMatchProvider{matches: []SquadMatchMetric{
			{MatchID: "m1", Xuids: []string{xA, xB}, Values: map[string]float64{xA: 6, xB: 6}},
			{MatchID: "m2", Xuids: []string{xA, xB}, Values: map[string]float64{xA: 5, xB: 5}},
		}}
	}
	return svc, repo, scRepo
}

func evaluate(t *testing.T, svc *service, user string) {
	t.Helper()
	if _, err := svc.EvaluateSquadChallengesForUser(context.Background(), user, "halo_infinite"); err != nil {
		t.Fatalf("EvaluateSquadChallengesForUser: %v", err)
	}
}

func TestSquadCredit_OnSuccess_OneEventPerMember(t *testing.T) {
	svc, repo, scRepo := creditFixture(true)
	scRepo.participants = []SquadChallengeParticipant{{UserID: "alice"}, {UserID: "bob", ChosenTier: TierLegendary}}
	evaluate(t, svc, "alice")
	if len(repo.emitted) != 2 {
		t.Fatalf("événements = %d, want 2 (un par membre)", len(repo.emitted))
	}
	want := map[string]int{
		"alice": PPForCompletion(svc.deps.Tuning, TierHeroic, true, DataFull), // pas de ligne participant : palier par défaut
		"bob":   PPForCompletion(svc.deps.Tuning, TierLegendary, true, DataFull),
	}
	for _, ev := range repo.emitted {
		if ev.SourceType != SourceSquadChallenge || ev.SourceID != "sc1" || ev.TitleSlug != "halo_infinite" || ev.ID == "" {
			t.Errorf("événement mal formé : %+v", ev)
		}
		if ev.PPAmount <= 0 || ev.PPAmount != want[ev.UserID] {
			t.Errorf("%s : %d points, want %d", ev.UserID, ev.PPAmount, want[ev.UserID])
		}
	}
}

func TestSquadCredit_NoDoubleCredit(t *testing.T) {
	svc, repo, _ := creditFixture(true)
	evaluate(t, svc, "alice")
	evaluate(t, svc, "alice")
	evaluate(t, svc, "bob") // la synchronisation d'un autre membre ne recrédite pas
	if len(repo.emitted) != 2 {
		t.Fatalf("événements = %d après trois évaluations, want 2", len(repo.emitted))
	}
}

func TestSquadCredit_CompletesLaterOnlyOnce(t *testing.T) {
	svc, repo, _ := creditFixture(false) // bob n'a pas atteint la cible
	evaluate(t, svc, "alice")
	if len(repo.emitted) != 0 {
		t.Fatalf("crédit sans réussite de l'objectif : %d événements", len(repo.emitted))
	}
	svc.deps.SquadMatches = &fakeSquadMatchProvider{matches: []SquadMatchMetric{
		{MatchID: "m1", Xuids: []string{xA, xB}, Values: map[string]float64{xA: 11, xB: 11}},
	}}
	evaluate(t, svc, "bob")
	evaluate(t, svc, "alice")
	if len(repo.emitted) != 2 {
		t.Fatalf("événements = %d, want 2", len(repo.emitted))
	}
}

func TestSquadCredit_NoSuccessNoCredit(t *testing.T) {
	svc, repo, _ := creditFixture(false)
	evaluate(t, svc, "alice")
	if len(repo.emitted) != 0 {
		t.Fatalf("alice a réussi seule, l'objectif non : %d événements", len(repo.emitted))
	}
}

// Un ami hors application sous la cible ne bloque pas la réussite des inscrits et n'est pas crédité.
func TestSquadCredit_FriendOffAppDoesNotBlock(t *testing.T) {
	svc, repo, _ := creditFixture(true)
	svc.deps.Squads.(*fakeSquadRepo).members = append(svc.deps.Squads.(*fakeSquadRepo).members,
		SquadMember{SquadID: "sq1", Xuid: "xuid-friend", Gamertag: "Ami"})
	svc.deps.SquadMatches = &fakeSquadMatchProvider{matches: []SquadMatchMetric{
		{MatchID: "m1", Xuids: []string{xA, xB, "xuid-friend"}, Values: map[string]float64{xA: 11, xB: 11, "xuid-friend": 1}},
	}}
	evaluate(t, svc, "alice")
	if len(repo.emitted) != 2 {
		t.Fatalf("les deux inscrits ont atteint la cible : %d événements, want 2", len(repo.emitted))
	}
}

func TestSquadCredit_EmitFailureIsRetried(t *testing.T) {
	svc, repo, _ := creditFixture(true)
	repo.emitErr = fmt.Errorf("base verrouillée")
	evaluate(t, svc, "alice")
	repo.emitErr = nil
	evaluate(t, svc, "alice")
	if len(repo.emitted) != 2 {
		t.Fatalf("après un échec d'écriture, le crédit doit se rejouer : %d événements, want 2", len(repo.emitted))
	}
}

// squadReachFixture : templates dont la cible normale est 10 ; les valeurs de match décident des coups au but.
func squadReachFixture(hits, total int) (*service, *fakeSquadChallengeRepo) {
	svc, scRepo, _, tplRepo, prov := squadEvalFixture()
	scRepo.listBySquad = nil
	tplRepo.templates = []Template{{ID: "t-kills", Metric: "kills", EvalType: EvalCumulative, NormalTarget: 10}}
	prov.matches = nil
	for i := 0; i < total; i++ {
		v := 2.0
		if i < hits {
			v = 12
		}
		prov.matches = append(prov.matches, SquadMatchMetric{
			MatchID: fmt.Sprintf("m%d", i), StartTime: squadTestDay(i), Xuids: []string{xA, xB}, Values: map[string]float64{xA: v, xB: v},
		})
	}
	return svc, scRepo
}

func TestSquadProposals_ReachBounds(t *testing.T) {
	cases := []struct {
		name        string
		hits, total int
		want        int
	}{
		{"deux coups au but : hors de portée", 2, 20, 0},
		{"trois coups au but : borne basse", 3, 20, 1},
		{"douze coups au but : borne haute", 12, 20, 1},
		{"treize coups au but : trop facile", 13, 20, 0},
		{"aucun coup au but", 0, 20, 0},
		{"moins de matchs, proportion tenue (3 sur 5)", 3, 5, 1},
		{"moins de matchs, trop facile (4 sur 5)", 4, 5, 0},
		{"moins de matchs, sous le minimum (2 sur 5)", 2, 5, 0},
		{"aucun match commun", 0, 0, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc, _ := squadReachFixture(tc.hits, tc.total)
			got, err := svc.SquadProposals(context.Background(), "sq1", "alice")
			if err != nil {
				t.Fatalf("SquadProposals: %v", err)
			}
			if len(got) != tc.want {
				t.Fatalf("propositions = %d, want %d (%+v)", len(got), tc.want, got)
			}
			if tc.want == 1 && (got[0].Reach.Hits != tc.hits || got[0].Reach.Of != tc.total) {
				t.Errorf("preuve = %+v, want %d sur %d", got[0].Reach, tc.hits, tc.total)
			}
		})
	}
}

func TestSquadProposals_MemberBelowTargetIsAMiss(t *testing.T) {
	svc, _ := squadReachFixture(5, 20)
	prov := svc.deps.SquadMatches.(*fakeSquadMatchProvider)
	for i := range prov.matches {
		prov.matches[i].Values[xB] = 1 // bob n'atteint jamais la cible : l'escouade non plus
	}
	got, err := svc.SquadProposals(context.Background(), "sq1", "alice")
	if err != nil || len(got) != 0 {
		t.Fatalf("got=%v err=%v, want aucune proposition", got, err)
	}
}

// Chaque crédit porte le xuid du membre tel que l'escouade le range : c'est la clé qui permet de retrouver
// son profil, l'identifiant de compte ne désigne pas un dossier joueur.
func TestSquadCredit_CarriesMemberXuid(t *testing.T) {
	svc, _, _ := creditFixture(true)
	credits, err := svc.EvaluateSquadChallengesForUser(context.Background(), "alice", "halo_infinite")
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, c := range credits {
		got[c.UserID] = c.Xuid
	}
	if len(got) != 2 || got["alice"] != xA || got["bob"] != xB {
		t.Errorf("xuid par crédit = %v, attendu alice=%s bob=%s", got, xA, xB)
	}
}
