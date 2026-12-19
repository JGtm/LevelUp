package ascension

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/prestige"
	"levelup/go-api/internal/progression/milestones"
	"levelup/go-api/internal/progression/records"
	"levelup/go-api/internal/progression/streaks"
)

var journeyNow = time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC) // un dimanche

type fakeProgression struct {
	streaks    []streaks.Streak
	streaksErr error
	recs       port.PlayerRecords
	recsErr    error
	miles      []port.MilestoneStatus
	milesErr   error
}

func (f fakeProgression) Streaks(context.Context, string, string) ([]streaks.Streak, error) {
	return f.streaks, f.streaksErr
}

func (f fakeProgression) Records(_ context.Context, _, _ string, limit int) (port.PlayerRecords, error) {
	if limit != journeyRecordHistoryLimit {
		return port.PlayerRecords{}, errors.New("limite de lecture non bornée")
	}
	return f.recs, f.recsErr
}

func (f fakeProgression) Milestones(context.Context, string, string) ([]port.MilestoneStatus, error) {
	return f.miles, f.milesErr
}

type fakeActivity struct {
	days  []port.ProfileMatchTime
	err   error
	since time.Time
	until time.Time
}

func (f *fakeActivity) MatchDays(_ context.Context, _ string, since, until time.Time) ([]port.ProfileMatchTime, error) {
	f.since, f.until = since, until
	return f.days, f.err
}

type fakeRating struct {
	points []port.ProfileLUSRPoint
	err    error
}

func (f fakeRating) RatingPoints(context.Context, string, time.Time, time.Time) ([]port.ProfileLUSRPoint, error) {
	return f.points, f.err
}

type fakeObjectives struct {
	objs []port.JourneyObjective
	arcs []port.JourneyArc
	err  error
}

func (f fakeObjectives) FinishedObjectives(context.Context, string, string, time.Time) ([]port.JourneyObjective, []port.JourneyArc, error) {
	return f.objs, f.arcs, f.err
}

type fakePrestige struct {
	state      port.JourneyPrestigeState
	friends    []domain.AscensionJourneyFriend
	err        error
	friendsErr error
	gotSince   time.Time
}

func (f *fakePrestige) PrestigeState(_ context.Context, _, _ string, since time.Time) (port.JourneyPrestigeState, error) {
	f.gotSince = since
	return f.state, f.err
}

func (f *fakePrestige) FriendsPoints(context.Context, string, string) ([]domain.AscensionJourneyFriend, error) {
	return f.friends, f.friendsErr
}

type fakeTiers struct{ gains []port.JourneyTierGain }

func (f fakeTiers) TierGains(context.Context, string, time.Time) ([]port.JourneyTierGain, error) {
	return f.gains, nil
}

type fakeMilestoneValues struct {
	values map[string]float64
	err    error
}

func (f fakeMilestoneValues) MilestoneValues(context.Context, string) (map[string]float64, error) {
	return f.values, f.err
}

func at(daysAgo int) time.Time { return journeyNow.AddDate(0, 0, -daysAgo) }

func ptr[T any](v T) *T { return &v }

func newTestService(prog fakeProgression, prof *fakeActivity, opts func(*JourneyDeps)) *JourneyService {
	d := JourneyDeps{Progression: prog, Activity: prof, Rating: fakeRating{}}
	if opts != nil {
		opts(&d)
	}
	return NewJourneyService(d)
}

func catalogEntry(id, metric string, threshold float64, fr, en string) milestones.CatalogEntry {
	return milestones.CatalogEntry{
		ID: id, Metric: metric, Threshold: threshold,
		Title: i18n.Text{i18n.Locale("fr"): fr, i18n.Locale("en"): en},
	}
}

func TestJourney_JoueurIntrouvable(t *testing.T) {
	notFound := &port.ProgressionError{Kind: port.ProgErrPlayerNotFound, Err: errors.New("absent")}
	svc := newTestService(fakeProgression{streaksErr: notFound}, &fakeActivity{}, nil)
	_, err := svc.Journey(context.Background(), "x", "halo_infinite", port.AscensionJourneyQuery{}, journeyNow)
	var pe *port.ProgressionError
	if !errors.As(err, &pe) || pe.Kind != port.ProgErrPlayerNotFound {
		t.Fatalf("attendu un joueur introuvable, reçu %v", err)
	}
}

func TestJourney_UnionTriee_ID_Source_Et_Filtre(t *testing.T) {
	prog := fakeProgression{
		streaks: []streaks.Streak{{
			ID: "st-1", Type: streaks.StreakTypeDailyPlay, StartedAt: at(30), CurrentLength: 6, BestLength: 9,
			Status: streaks.StreakStatusBroken, BrokenAt: ptr(at(8)),
		}},
		recs: port.PlayerRecords{History: []records.RecordHistory{
			{ID: "rh-1", Metric: "kda", Period: records.RecordPeriod90d, Value: 5.25, AchievedAt: at(5)},
			{ID: "rh-old", Metric: "kda", Period: records.RecordPeriod90d, Value: 4, AchievedAt: at(400)},
		}},
		miles: []port.MilestoneStatus{
			{Entry: catalogEntry("ms-1", "wins", 100, "Cent victoires", "One hundred wins"), Earned: true, EarnedAt: ptr(at(3))},
			{Entry: catalogEntry("ms-nodate", "wins", 50, "Sans date", "No date"), Earned: true},
		},
	}
	svc := newTestService(prog, &fakeActivity{}, func(d *JourneyDeps) {
		d.Objectives = fakeObjectives{
			objs: []port.JourneyObjective{
				{ID: "ch-ok", Label: "Précision 50 %", Status: port.JourneyObjectiveCompleted, At: at(2), Points: 40},
				{ID: "ch-exp", Label: "Dix frags", Status: port.JourneyObjectiveExpired, At: at(10)},
				{ID: "ch-ab", Label: "Série de trois", Status: port.JourneyObjectiveAbandoned, At: at(11)},
				{ID: "ch-step", Label: "Étape 1", Status: port.JourneyObjectiveCompleted, At: at(12), ArcID: "arc-1"},
				{ID: "ch-nodate", Label: "x", Status: port.JourneyObjectiveCompleted},
			},
			arcs: []port.JourneyArc{{ID: "arc-1", Title: "Reprise solide", CompletedAt: at(1), BonusPoints: 25}},
		}
		d.Tiers = fakeTiers{gains: []port.JourneyTierGain{{ID: "77", At: at(4), RatingType: "csr", Tier: "Platinum", SubTier: 3}}}
	})
	ctx := i18n.WithContext(context.Background(), i18n.Locale("fr"))

	got, err := svc.Journey(ctx, "jg", "halo_infinite", port.AscensionJourneyQuery{}, journeyNow)
	if err != nil {
		t.Fatal(err)
	}
	wantOrder := []string{"arc-1", "ch-ok", "ms-1", "77", "rh-1", "st-1", "ch-exp", "ch-ab", "ch-step"}
	var gotOrder []string
	kinds := map[string]string{}
	for _, e := range got.Events {
		gotOrder = append(gotOrder, e.ID)
		kinds[e.ID] = e.Kind
	}
	if strings.Join(gotOrder, ",") != strings.Join(wantOrder, ",") {
		t.Fatalf("ordre: attendu %v, reçu %v", wantOrder, gotOrder)
	}
	wantKinds := map[string]string{
		"arc-1": "arc", "ch-ok": "objectif", "ms-1": "jalon", "77": "palier", "rh-1": "record",
		"ch-exp": "objectif", "st-1": "serie", "ch-ab": "objectif", "ch-step": "arc",
	}
	for id, k := range wantKinds {
		if kinds[id] != k {
			t.Errorf("genre de %s: attendu %s, reçu %s", id, k, kinds[id])
		}
	}
	if got.Events[0].Label != "Arc terminé : Reprise solide" || got.Events[0].Detail != "+25 points" {
		t.Errorf("arc: %+v", got.Events[0])
	}
	if got.Events[3].Label != "Palier gagné : Platine III" {
		t.Errorf("palier: %q", got.Events[3].Label)
	}

	filtered, err := svc.Journey(ctx, "jg", "halo_infinite", port.AscensionJourneyQuery{Kinds: []string{"objectif", "palier"}}, journeyNow)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range filtered.Events {
		if e.Kind != "objectif" && e.Kind != "palier" {
			t.Errorf("genre hors filtre: %+v", e)
		}
	}
	if len(filtered.Events) != 4 {
		t.Errorf("attendu 4 événements filtrés, reçu %d", len(filtered.Events))
	}

	limited, _ := svc.Journey(ctx, "jg", "halo_infinite", port.AscensionJourneyQuery{Limit: 2}, journeyNow)
	if len(limited.Events) != 2 || limited.Events[0].ID != "arc-1" {
		t.Errorf("limite: %+v", limited.Events)
	}
}

func TestJourney_LimiteBornee(t *testing.T) {
	if journeyLimit(0) != JourneyDefaultLimit || journeyLimit(-3) != JourneyDefaultLimit {
		t.Error("défaut attendu")
	}
	if journeyLimit(10_000) != JourneyMaxLimit {
		t.Error("plafond attendu")
	}
	if journeyLimit(7) != 7 {
		t.Error("valeur demandée attendue")
	}
}

func TestJourney_EnAnglais(t *testing.T) {
	svc := newTestService(fakeProgression{}, &fakeActivity{}, func(d *JourneyDeps) {
		d.Objectives = fakeObjectives{objs: []port.JourneyObjective{
			{ID: "ch-exp", Label: "Ten kills", Status: port.JourneyObjectiveExpired, At: at(1)},
		}}
	})
	ctx := i18n.WithContext(context.Background(), i18n.Locale("en"))
	got, _ := svc.Journey(ctx, "jg", "halo_infinite", port.AscensionJourneyQuery{}, journeyNow)
	if len(got.Events) != 1 || got.Events[0].Label != "Objective expired: Ten kills" {
		t.Fatalf("%+v", got.Events)
	}
}

func TestJourney_SourceEnPanneRetireSonBloc(t *testing.T) {
	prog := fakeProgression{recsErr: errors.New("lecture"), milesErr: errors.New("lecture")}
	prof := &fakeActivity{err: errors.New("lecture")}
	svc := newTestService(prog, prof, func(d *JourneyDeps) {
		d.Rating = fakeRating{err: errors.New("lecture")}
		d.Objectives = fakeObjectives{err: errors.New("lecture")}
		d.Prestige = &fakePrestige{err: errors.New("lecture")}
	})
	got, err := svc.Journey(context.Background(), "jg", "halo_infinite", port.AscensionJourneyQuery{}, journeyNow)
	if err != nil {
		t.Fatalf("un bloc en panne ne doit pas faire échouer la page: %v", err)
	}
	if got.Prestige != nil || len(got.Events) != 0 || len(got.Records) != 0 || len(got.RatingYear) != 0 {
		t.Errorf("blocs attendus vides: %+v", got)
	}
	if got.Events == nil || got.Calendar == nil || got.Streaks == nil || got.NextMilestones == nil {
		t.Error("les listes vides se servent en [] et non en null")
	}
}

func TestJourney_CalendrierBorne(t *testing.T) {
	day := time.Date(2026, 12, 10, 18, 0, 0, 0, time.UTC)
	prof := &fakeActivity{days: []port.ProfileMatchTime{
		{MatchID: "m1", At: day}, {MatchID: "m2", At: day.Add(time.Hour)}, {MatchID: "m3", At: day.Add(2 * time.Hour)}, {MatchID: "m4", At: day.Add(3 * time.Hour)},
	}}
	svc := newTestService(fakeProgression{}, prof, nil)
	got, _ := svc.Journey(context.Background(), "jg", "halo_infinite", port.AscensionJourneyQuery{}, journeyNow)
	if len(got.Calendar) != 1 || got.Calendar[0].Count != 4 {
		t.Fatalf("calendrier: %+v", got.Calendar)
	}
	if days := int(prof.until.Sub(prof.since).Hours() / 24); days != journeyCalendarDays {
		t.Errorf("fenêtre du calendrier: %d jours", days)
	}
}

// Mêmes sorties que le calendrier de l'ancien profil sur les mêmes entrées : jours UTC, matchs distincts par
// jour (un match listé deux fois compte une fois), du plus ancien au plus récent.
func TestJourneyActivityDays_MemesSortiesQueLAncienCalendrier(t *testing.T) {
	d1 := time.Date(2026, 5, 10, 23, 30, 0, 0, time.UTC)
	got := journeyActivityDays([]port.ProfileMatchTime{
		{MatchID: "m1", At: d1}, {MatchID: "m1", At: d1}, {MatchID: "m2", At: d1.Add(time.Minute)},
		{MatchID: "m3", At: d1.Add(2 * time.Hour)}, {MatchID: "m4", At: d1.Add(50 * time.Hour)},
	})
	want := []domain.ActivityDay{{Date: "2026-05-10", Count: 2}, {Date: "2026-05-11", Count: 1}, {Date: "2026-05-13", Count: 1}}
	if !slices.Equal(got, want) {
		t.Errorf("jours = %+v, attendu %+v", got, want)
	}
	if empty := journeyActivityDays(nil); len(empty) != 0 {
		t.Errorf("sans match : %+v, attendu aucun jour", empty)
	}
}

func TestJourney_Records(t *testing.T) {
	prog := fakeProgression{recs: port.PlayerRecords{PersonalBests: []records.PersonalRecord{
		{Metric: "kda", Period: records.RecordPeriod90d, Value: 6.5},
		{Metric: "kda", Period: records.RecordPeriodAllTime, Value: 9.25},
		{Metric: "accuracy", Period: records.RecordPeriodAllTime, Value: 0.71},
		{Metric: "kda", Period: records.RecordPeriod30d, Value: 5},
	}}}
	svc := newTestService(prog, &fakeActivity{}, nil)
	ctx := i18n.WithContext(context.Background(), i18n.Locale("fr"))
	got, _ := svc.Journey(ctx, "jg", "halo_infinite", port.AscensionJourneyQuery{}, journeyNow)
	if len(got.Records) != 2 {
		t.Fatalf("records: %+v", got.Records)
	}
	kda, acc := got.Records[0], got.Records[1]
	if kda.Metric != "kda" || kda.Label != "FDA" || *kda.RecentBest != 6.5 || *kda.CareerBest != 9.25 {
		t.Errorf("kda: %+v", kda)
	}
	if acc.Metric != "accuracy" || acc.RecentBest != nil || *acc.CareerBest != 0.71 {
		t.Errorf("accuracy: %+v", acc)
	}
}

func TestJourney_ProchainsJalons(t *testing.T) {
	prog := fakeProgression{miles: []port.MilestoneStatus{
		{Entry: catalogEntry("a", "wins", 100, "Cent victoires", "100 wins")},
		{Entry: catalogEntry("b", "kills", 1000, "Mille frags", "1000 kills")},
		{Entry: catalogEntry("c", "matches_played", 200, "Deux cents matchs", "200 matches")},
		{Entry: catalogEntry("d", "assists", 500, "Cinq cents assists", "500 assists")},
		{Entry: catalogEntry("e", "unknown_metric", 10, "Sans valeur", "No value")},
		{Entry: catalogEntry("f", "wins", 10, "Déjà obtenu", "Earned"), Earned: true, EarnedAt: ptr(at(1))},
	}}
	values := map[string]float64{"wins": 90, "kills": 950, "matches_played": 20, "assists": 400}
	svc := newTestService(prog, &fakeActivity{}, func(d *JourneyDeps) { d.Milestones = fakeMilestoneValues{values: values} })
	ctx := i18n.WithContext(context.Background(), i18n.Locale("fr"))
	got, _ := svc.Journey(ctx, "jg", "halo_infinite", port.AscensionJourneyQuery{}, journeyNow)
	if len(got.NextMilestones) != 3 {
		t.Fatalf("attendu 3 jalons: %+v", got.NextMilestones)
	}
	want := []string{"Mille frags", "Cent victoires", "Cinq cents assists"}
	for i, w := range want {
		if got.NextMilestones[i].Label != w {
			t.Errorf("jalon %d: attendu %q, reçu %q", i, w, got.NextMilestones[i].Label)
		}
	}
	if got.NextMilestones[0].Value != 950 || got.NextMilestones[0].Threshold != 1000 {
		t.Errorf("valeurs: %+v", got.NextMilestones[0])
	}
}

func TestJourney_NoteSurDouzeMois(t *testing.T) {
	var pts []port.ProfileLUSRPoint
	for d := 40; d >= 0; d-- {
		pts = append(pts, port.ProfileLUSRPoint{At: at(d), Value: 20 + float64(40-d)*0.1})
		pts = append(pts, port.ProfileLUSRPoint{At: at(d).Add(time.Hour), Value: 20 + float64(40-d)*0.1})
	}
	svc := newTestService(fakeProgression{}, &fakeActivity{}, func(d *JourneyDeps) { d.Rating = fakeRating{points: pts} })
	got, _ := svc.Journey(context.Background(), "jg", "halo_infinite", port.AscensionJourneyQuery{}, journeyNow)
	if len(got.RatingYear) != 41 {
		t.Fatalf("une valeur par jour noté attendue, reçu %d", len(got.RatingYear))
	}
	if got.RatingYear[0].Date != at(40).Format("2006-01-02") || got.RatingYear[40].Date != at(0).Format("2006-01-02") {
		t.Errorf("bornes: %s .. %s", got.RatingYear[0].Date, got.RatingYear[40].Date)
	}

	few := journeyRatingYear(pts[:2])
	if len(few) != 0 {
		t.Errorf("sous trois jours notés, rien n'est servi: %+v", few)
	}
}

func TestJourney_Prestige_VentilationHebdomadaire(t *testing.T) {
	ev := func(src string, pp int, daysAgo int) prestige.PrestigeEvent {
		return prestige.PrestigeEvent{SourceType: src, PPAmount: pp, CreatedAt: at(daysAgo)}
	}
	state := port.JourneyPrestigeState{
		Points: 1234,
		Level:  prestige.Level{Index: 3, Name: "Sergent", NextThresholdPP: 1500},
		Events: []prestige.PrestigeEvent{
			ev(prestige.SourceChallenge, 40, 0),   // dimanche 13/12, semaine du 7/12
			ev(prestige.SourceChallenge, 10, 1),   // samedi 12/12, même semaine
			ev(prestige.SourceArc, 25, 2),         // vendredi 11/12
			ev(prestige.SourceStreak, 5, 6),       // lundi 7/12
			ev(prestige.SourceChallenge, 30, 7),   // dimanche 6/12, semaine du 30/11
			ev(prestige.SourceMatch, 3, 8),        // hors des trois colonnes
			ev(prestige.SourceChallenge, 99, 200), // hors fenêtre
		},
	}
	pres := &fakePrestige{
		state:   state,
		friends: []domain.AscensionJourneyFriend{{Gamertag: "Ami", Points: 800}},
	}
	prog := fakeProgression{streaks: []streaks.Streak{
		{ID: "s1", Type: streaks.StreakTypeDailyPlay, CurrentLength: 9, Status: streaks.StreakStatusActive},
		{ID: "s2", Type: streaks.StreakTypeWeeklyPlay, CurrentLength: 40, Status: streaks.StreakStatusBroken},
	}}
	svc := newTestService(prog, &fakeActivity{}, func(d *JourneyDeps) { d.Prestige = pres })
	got, _ := svc.Journey(context.Background(), "jg", "halo_infinite", port.AscensionJourneyQuery{}, journeyNow)

	p := got.Prestige
	if p == nil {
		t.Fatal("bloc Prestige attendu")
	}
	if p.Level != 3 || p.LevelName != "Sergent" || p.Points != 1234 || p.NextThreshold == nil || *p.NextThreshold != 1500 {
		t.Errorf("niveau: %+v", p)
	}
	if p.Bonus != 1.25 {
		t.Errorf("bonus: la série rompue ne compte pas, attendu 1.25, reçu %v", p.Bonus)
	}
	if len(p.Weekly) != journeyWeeks || p.Weekly[journeyWeeks-1].Week != "2026-12-07" || p.Weekly[0].Week != "2026-09-21" {
		t.Fatalf("semaines: %s .. %s (%d)", p.Weekly[0].Week, p.Weekly[journeyWeeks-1].Week, len(p.Weekly))
	}
	cur, prev := p.Weekly[journeyWeeks-1], p.Weekly[journeyWeeks-2]
	if cur.Objectives != 50 || cur.Arcs != 25 || cur.StreakBonus != 5 || cur.OtherSources != 0 {
		t.Errorf("semaine courante: %+v", cur)
	}
	if prev.Objectives != 30 || prev.OtherSources != 3 {
		t.Errorf("semaine précédente: %+v", prev)
	}
	if len(p.Friends) != 1 || p.Friends[0].Points != 800 {
		t.Errorf("amis: %+v", p.Friends)
	}
	if !pres.gotSince.Equal(journeyNow.AddDate(-1, 0, 0)) {
		t.Errorf("la lecture des événements couvre la fenêtre du journal (un an): %v", pres.gotSince)
	}
}

func TestJourney_ObjectifEscouade_PointsEtJournal(t *testing.T) {
	pres := &fakePrestige{state: port.JourneyPrestigeState{
		Points: 90,
		Events: []prestige.PrestigeEvent{
			{ID: "pe1", SourceType: prestige.SourceSquadChallenge, SourceID: "sc1", PPAmount: 90, CreatedAt: at(1)},
			{ID: "pe2", SourceType: prestige.SourceSquadChallenge, SourceID: "sc0", PPAmount: 60, CreatedAt: at(100)}, // hors des douze semaines
		},
	}}
	svc := newTestService(fakeProgression{}, &fakeActivity{}, func(d *JourneyDeps) { d.Prestige = pres })
	ctx := i18n.WithContext(context.Background(), i18n.Locale("fr"))
	got, _ := svc.Journey(ctx, "jg", "halo_infinite", port.AscensionJourneyQuery{Kinds: []string{"objectif"}}, journeyNow)

	if len(got.Events) != 2 {
		t.Fatalf("un événement du journal par réussite d'objectif d'escouade, reçu %+v", got.Events)
	}
	if got.Events[0].ID != "pe1" || got.Events[0].Label != "Objectif d'escouade réussi" || got.Events[0].Detail != "+90 points" {
		t.Errorf("événement: %+v", got.Events[0])
	}
	if cur := got.Prestige.Weekly[journeyWeeks-1]; cur.Objectives != 90 || cur.OtherSources != 0 {
		t.Errorf("les points d'un objectif d'escouade se rangent avec les objectifs: %+v", cur)
	}
}

func TestJourney_Prestige_NiveauMaximalEtAmisEnPanne(t *testing.T) {
	pres := &fakePrestige{
		state:      port.JourneyPrestigeState{Points: 99999, Level: prestige.Level{Index: 9, NextThresholdPP: -1}},
		friendsErr: errors.New("lecture"),
	}
	svc := newTestService(fakeProgression{}, &fakeActivity{}, func(d *JourneyDeps) { d.Prestige = pres })
	got, _ := svc.Journey(context.Background(), "jg", "halo_infinite", port.AscensionJourneyQuery{}, journeyNow)
	if got.Prestige == nil || got.Prestige.NextThreshold != nil || got.Prestige.Friends == nil || got.Prestige.Bonus != 1 {
		t.Fatalf("%+v", got.Prestige)
	}
}

func TestJourney_SerieEnCoursEtCalendrier(t *testing.T) {
	prog := fakeProgression{streaks: []streaks.Streak{
		{ID: "act", Type: streaks.StreakTypeDailyPlay, StartedAt: at(12), CurrentLength: 12, Status: streaks.StreakStatusActive, LastIncrementAt: ptr(at(0))},
		{ID: "old", Type: streaks.StreakTypeDailyPlay, StartedAt: at(300), CurrentLength: 5, Status: streaks.StreakStatusBroken, LastIncrementAt: ptr(at(295)), BrokenAt: ptr(at(294))},
		{ID: "brk", Type: streaks.StreakTypeDailyPlay, StartedAt: at(60), CurrentLength: 20, Status: streaks.StreakStatusBroken, LastIncrementAt: ptr(at(41)), BrokenAt: ptr(at(40))},
		{ID: "wk", Type: streaks.StreakTypeWeeklyPlay, StartedAt: at(60), CurrentLength: 2, Status: streaks.StreakStatusActive, LastIncrementAt: ptr(at(1))},
	}}
	svc := newTestService(prog, &fakeActivity{}, nil)
	ctx := i18n.WithContext(context.Background(), i18n.Locale("fr"))
	got, _ := svc.Journey(ctx, "jg", "halo_infinite", port.AscensionJourneyQuery{Kinds: []string{"serie"}}, journeyNow)

	if len(got.Streaks) != 2 || got.Streaks[0].Status != "broken" || got.Streaks[1].Status != "active" {
		t.Fatalf("séries du calendrier: %+v", got.Streaks)
	}
	if got.Streaks[0].To != at(41).Format("2006-01-02") {
		t.Errorf("une série rompue s'arrête au dernier jour compté: %+v", got.Streaks[0])
	}
	ids := map[string]string{}
	for _, e := range got.Events {
		ids[e.ID] = e.Label
	}
	if len(ids) != 3 || !strings.HasPrefix(ids["act"], "Série en cours : jours joués (12)") ||
		!strings.HasPrefix(ids["brk"], "Série interrompue : jours joués (20)") {
		t.Errorf("événements de séries: %+v", ids)
	}
}
