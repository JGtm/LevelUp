package kickoff

import (
	"reflect"
	"testing"
	"time"

	"levelup/go-api/internal/analysis/timeline"
	"levelup/go-api/internal/persist"
)

// matchEcrete : un match de 700 s dont la durée rangée est de 60 s (durée de l'API écrêtée) et dont le temps
// de jeu des joueurs a été écrêté à cette fenêtre fausse.
func matchEcrete(start time.Time) Match {
	d := 60
	return Match{
		MatchID: "m1", StartUTC: start, DurationSeconds: &d,
		RealStart: at(start, 20), Source: timeline.KickoffSourceAPI,
		Participants: []Participant{
			{XUID: "2603225103667623", FirstJoined: at(start, 20), PresentAtBeginning: true, TimePlayed: ip(40)},
			{XUID: "2547408409520575", FirstJoined: at(start, 20), PresentAtBeginning: true, TimePlayed: ip(40)},
			{XUID: "2535000000000001", TimePlayed: ip(40)}, // présence inconnue : la valeur de l'API
		},
	}
}

// La relecture rend la durée juste : durée et heure de fin sont à réécrire, le temps de jeu suit la fenêtre
// corrigée, et la présence inconnue prend la valeur de l'API.
func TestResolveReread_RangeLaDureeJusteEtLeTempsDeJeu(t *testing.T) {
	start := time.Date(2026, 11, 18, 12, 0, 0, 0, time.UTC)
	m := matchEcrete(start)
	fin := start.Add(700 * time.Second)
	r := Reread{
		DurationSeconds: ip(700), EndTime: &fin,
		TimePlayed: map[string]int{"2603225103667623": 690, "2547408409520575": 690, "2535000000000001": 680},
	}
	p := ResolveReread(m, Film{}, r)
	if p.Duration == nil || p.Duration.DurationSeconds != 700 || p.Duration.EndTime == nil || !p.Duration.EndTime.Equal(fin) {
		t.Fatalf("durée à écrire = %+v", p.Duration)
	}
	got := map[string]int{}
	for _, c := range p.TimePlayed {
		got[c.XUID] = c.After
	}
	// 700 s de match, coup d'envoi estimé à 20 s : les joueurs présents jouent 680 s, l'autre garde l'API.
	if got["2603225103667623"] != 680 || got["2547408409520575"] != 680 || got["2535000000000001"] != 680 || len(got) != 3 {
		t.Fatalf("temps de jeu = %+v, attendu 680 / 680 / 680 (valeur de l'API pour la présence inconnue)", got)
	}
	w := p.Write()
	if w.Duration == nil || w.Duration.DurationSeconds != 700 || len(w.TimePlayed) != 3 {
		t.Fatalf("écriture = %+v", w)
	}
	if p.Unchanged() {
		t.Fatal("un plan qui range une durée n'est pas « inchangé »")
	}
}

// Un second passage sur ce que le premier a écrit ne change rien.
func TestResolveReread_IdempotentApresEcriture(t *testing.T) {
	start := time.Date(2026, 11, 18, 12, 0, 0, 0, time.UTC)
	m := matchEcrete(start)
	fin := start.Add(700 * time.Second)
	r := Reread{
		DurationSeconds: ip(700), EndTime: &fin,
		TimePlayed: map[string]int{"2603225103667623": 690, "2547408409520575": 690, "2535000000000001": 680},
	}
	m.DurationSeconds = ip(700)
	for i := range m.Participants {
		m.Participants[i].TimePlayed = ip(680)
	}
	if again := ResolveReread(m, Film{}, r); !again.Unchanged() {
		t.Fatalf("second passage = %+v, attendu aucun changement", again)
	}
}

// Une API qui répète la même durée n'écrit pas de durée ; sans valeur de joueur, la valeur rangée reste.
func TestResolveReread_MemeDureeEtSansTempsDeJeuDeLAPI(t *testing.T) {
	start := time.Date(2026, 11, 18, 12, 0, 0, 0, time.UTC)
	m := matchEcrete(start)
	r := Reread{DurationSeconds: ip(60)}
	p := ResolveReread(m, Film{}, r)
	if p.Duration != nil {
		t.Fatalf("durée = %+v, attendu aucune écriture de durée", p.Duration)
	}
}

// La relecture n'est retenue que si la durée explique la mesure qui désignait le match.
func TestSuspect_Coherent(t *testing.T) {
	event, film := 674.0, 660.0
	s := Suspect{DurationSeconds: 24, LastEventSeconds: &event, FilmSeconds: &film}
	for _, c := range []struct {
		dur  int
		want bool
	}{{24, false}, {600, false}, {614, false}, {630, true}, {677, true}, {2000, true}} {
		if got := s.coherent(c.dur); got != c.want {
			t.Errorf("durée relue %d : cohérent=%v, attendu %v", c.dur, got, c.want)
		}
	}
	// Un match demandé sans mesure : toute durée est acceptée (aucune preuve contraire).
	if !(Suspect{MatchID: "x", DurationSeconds: 10}).coherent(10) {
		t.Error("sans mesure, la durée relue est acceptée")
	}
}

func tousSuivis(string) bool { return true }

// Seuls les joueurs suivis reçoivent une marque : une marque pour un joueur sans profil est une ligne de sync_meta que
// rien ne lit. Sans liste de suivis (nil), aucun joueur n'est marqué.
func TestPlan_ReplayMarks_SeulsLesJoueursSuivis(t *testing.T) {
	suivi, ami, bot := "2603225103667623", "2547408409520575", "bid(1.2)"
	p := Plan{
		Duration:        &persist.MatchDuration{DurationSeconds: 700},
		DurationPlayers: []string{suivi, ami, bot},
		TimePlayed:      []TimePlayedChange{{XUID: ami, Before: ip(40), After: 690}},
	}
	got := p.ReplayMarks(func(x string) bool { return x == suivi })
	if !reflect.DeepEqual(got, []string{suivi}) {
		t.Fatalf("marques = %v, attendu le seul joueur suivi", got)
	}
	if got := p.ReplayMarks(nil); len(got) != 0 {
		t.Fatalf("sans liste de suivis, marques = %v, attendu aucune", got)
	}
}

// Les notes d'un joueur humain sont à rejouer quand son temps de jeu change de 5 s ou plus, ou n'existait pas ;
// un bot, ou un écart plus petit, n'en pose pas.
func TestPlan_ReplayMarks(t *testing.T) {
	p := Plan{TimePlayed: []TimePlayedChange{
		{XUID: "2603225103667623", Before: ip(580), After: 585}, // 5 s : posée
		{XUID: "2547408409520575", Before: ip(580), After: 575}, // -5 s : posée
		{XUID: "2535000000000001", Before: ip(580), After: 584}, // 4 s : trop petit
		{XUID: "2535000000000002", Before: nil, After: 600},     // sans temps de jeu avant : posée
		{XUID: "bid(1.2)", Before: ip(100), After: 600},         // un bot n'a pas de notes
		{XUID: "2535000000000003", Before: ip(580), After: 580}, // inchangé (ne devrait pas figurer)
	}}
	got := p.ReplayMarks(tousSuivis)
	want := []string{"2603225103667623", "2547408409520575", "2535000000000002"}
	if len(got) != len(want) {
		t.Fatalf("marques = %v, attendu %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("marques = %v, attendu %v", got, want)
		}
	}
}

// Quand la durée rangée change, le poids de CHAQUE joueur humain du match change (temps de jeu / durée) : tous sont
// marqués, même celui dont le temps de jeu ne bouge pas ; un bot n'en pose pas, et un joueur déjà marqué par son temps
// de jeu ne l'est qu'une fois.
func TestPlan_ReplayMarks_DureeChangee(t *testing.T) {
	parti, reste, bot := "2603225103667623", "2547408409520575", "bid(1.2)"
	p := Plan{
		Duration:        &persist.MatchDuration{DurationSeconds: 700},
		DurationPlayers: []string{parti, reste, bot},
		TimePlayed:      []TimePlayedChange{{XUID: reste, Before: ip(40), After: 690}},
	}
	got := p.ReplayMarks(tousSuivis)
	want := []string{parti, reste}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("marques = %v, attendu %v", got, want)
	}
	// Sans changement de durée, la liste des joueurs du match ne pose rien.
	p.Duration = nil
	if got := p.ReplayMarks(tousSuivis); !reflect.DeepEqual(got, []string{reste}) {
		t.Fatalf("durée inchangée : marques = %v, attendu le seul joueur dont le temps de jeu bouge", got)
	}
}

// ResolveReread désigne tous les joueurs humains du match quand la durée change, et aucun quand elle ne change pas.
func TestResolveReread_DureeChangeeDesigneLesHumains(t *testing.T) {
	start := time.Date(2026, 11, 18, 12, 0, 0, 0, time.UTC)
	join := start.Add(20 * time.Second)
	m := Match{
		MatchID: "m", StartUTC: start, DurationSeconds: ip(600),
		Participants: []Participant{
			{XUID: "2603225103667623", FirstJoined: &join, PresentAtBeginning: true, TimePlayed: ip(580)},
			{XUID: "bid(1.2)", FirstJoined: &join, PresentAtBeginning: true, TimePlayed: ip(580)},
		},
	}
	p := ResolveReread(m, Film{State: FilmAbsent}, Reread{DurationSeconds: ip(700)})
	if p.Duration == nil || !reflect.DeepEqual(p.DurationPlayers, []string{"2603225103667623"}) {
		t.Fatalf("durée=%v joueurs=%v, attendu la durée et le seul humain", p.Duration, p.DurationPlayers)
	}
	p = ResolveReread(m, Film{State: FilmAbsent}, Reread{DurationSeconds: ip(600)})
	if p.Duration != nil || len(p.DurationPlayers) != 0 {
		t.Fatalf("durée inchangée : durée=%v joueurs=%v, attendu rien", p.Duration, p.DurationPlayers)
	}
}
