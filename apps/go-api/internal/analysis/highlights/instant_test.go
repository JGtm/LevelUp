package highlights

import (
	"testing"

	"levelup/go-api/internal/analysis/leadshare"
)

// instant_test.go — l'état du match au début d'un moment : score, dominance aux frags, compteurs du joueur.

// serie ajoute à "p" une série de deux éliminations à 100 s : un moment, dont on lit l'état de début.
func serie(in *Input) {
	kill(in, pX, e1X, 100)
	kill(in, pX, e2X, 103)
}

// instantDuMoment rend l'état de début du seul moment de "p".
func instantDuMoment(t *testing.T, in Input) (Moment, *Instant) {
	t.Helper()
	ms := detect(t, in, pX)
	if len(ms) != 1 {
		t.Fatalf("%d moments, attendu 1 : %+v", len(ms), ms)
	}
	return ms[0], ms[0].Instant
}

func ticks(values ...[2]float64) []leadshare.Tick {
	out := make([]leadshare.Tick, 0, len(values))
	for _, v := range values {
		out = append(out, leadshare.Tick{Frame: sec(v[0]), Value: int(v[1])})
	}
	return out
}

func TestInstant_ScoreAuDebutDuMoment(t *testing.T) {
	in := newMatch()
	serie(&in)
	score(&in, 0, [2]float64{0, 30}, [2]float64{101, 31})
	score(&in, 1, [2]float64{0, 10})
	m, got := instantDuMoment(t, in)
	if got == nil || got.ScoreOwn == nil || got.ScoreOpponent == nil {
		t.Fatalf("score absent : %+v", got)
	}
	// le palier de 101 s tombe après le début du moment (marge avant le premier acte) : 30 et non 31
	if *got.ScoreOwn != 30 || *got.ScoreOpponent != 10 {
		t.Errorf("score %d-%d à l'image %d, attendu 30-10", *got.ScoreOwn, *got.ScoreOpponent, m.StartFrame)
	}
}

func TestInstant_DominanceAuxFrags(t *testing.T) {
	cases := []struct {
		name string
		prep func(in *Input)
		want Lead
	}{
		{"égalité au coup d'envoi", func(in *Input) {}, LeadTie},
		{"l'équipe du joueur mène", func(in *Input) { kill(in, mateX, e1X, 10) }, LeadOwn},
		{"l'adversaire mène", func(in *Input) { kill(in, e1X, mateX, 10) }, LeadOpponent},
		{"égalité après un frag de chaque camp", func(in *Input) {
			kill(in, mateX, e1X, 10)
			kill(in, e2X, mateX, 20)
		}, LeadTie},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in := newMatch()
			c.prep(&in)
			serie(&in)
			_, got := instantDuMoment(t, in)
			if got == nil || got.Dominance != c.want {
				t.Errorf("dominance %+v, attendue %q", got, c.want)
			}
		})
	}
}

func TestInstant_DominanceSansFragAbsente(t *testing.T) {
	m := newMatchCtx(newMatch(), DefaultParams())
	if lead, ok := m.leadAt(0, sec(100)); ok {
		t.Errorf("aucun frag dans le match : la dominance n'est pas mesurée, reçu %q", lead)
	}
}

func TestInstant_FragDeBotCompteDansSonCamp(t *testing.T) {
	in := newMatch()
	botTeam := 1
	in.Eliminations = append(in.Eliminations, Elimination{T: sec(10), BotTeam: &botTeam, Victim: mateX})
	serie(&in)
	_, got := instantDuMoment(t, in)
	if got == nil || got.Dominance != LeadOpponent {
		t.Errorf("un bot du camp adverse qui frappe : dominance %+v, attendue %q", got, LeadOpponent)
	}
}

func TestInstant_FragSansCampNeCompteDePersonne(t *testing.T) {
	in := newMatch()
	in.Eliminations = append(in.Eliminations, Elimination{T: sec(10), Victim: mateX}) // ni xuid ni camp de bot
	in.Medals = []Medal{{T: sec(100), XUID: pX, Flags: MedalGesture}}
	kill(&in, pX, e1X, 100)
	_, got := instantDuMoment(t, in)
	if got == nil || got.Dominance != LeadTie {
		t.Errorf("dominance %+v, attendue l'égalité : le frag sans camp ne compte pour personne", got)
	}
}

func TestInstant_CompteursDuJoueur(t *testing.T) {
	in := newMatch()
	serie(&in)
	in.Counters = []PlayerCounters{{
		XUID:    pX,
		Kills:   ticks([2]float64{20, 1}, [2]float64{60, 4}, [2]float64{100, 5}),
		Deaths:  ticks([2]float64{40, 1}),
		Assists: ticks([2]float64{30, 2}),
	}}
	_, got := instantDuMoment(t, in)
	if got == nil || got.Kills == nil || got.Deaths == nil || got.Assists == nil {
		t.Fatalf("compteurs absents : %+v", got)
	}
	if *got.Kills != 4 || *got.Deaths != 1 || *got.Assists != 2 {
		t.Errorf("F-D-A = %d-%d-%d, attendu 4-1-2 (le palier de 100 s est après le début)", *got.Kills, *got.Deaths, *got.Assists)
	}
}

func TestInstant_JoueurNonPublieSansCompteurs(t *testing.T) {
	in := newMatch()
	serie(&in)
	in.Counters = []PlayerCounters{{XUID: mateX, Kills: ticks([2]float64{20, 1})}}
	_, got := instantDuMoment(t, in)
	if got == nil || got.Kills != nil || got.Deaths != nil || got.Assists != nil {
		t.Errorf("un joueur que le calque ne publie pas n'a pas de compteurs : %+v", got)
	}
}

func TestInstant_HorlogeNonRecaleeTaitScoreEtCompteurs(t *testing.T) {
	in := newMatch()
	serie(&in)
	in.Counters = []PlayerCounters{{XUID: pX, Kills: ticks([2]float64{20, 1})}}
	in.ScoreUntrusted = true
	_, got := instantDuMoment(t, in)
	if got == nil {
		t.Fatal("la dominance aux frags reste lisible")
	}
	if got.ScoreOwn != nil || got.ScoreOpponent != nil || got.Kills != nil {
		t.Errorf("score et compteurs doivent se taire sur une horloge non recalée : %+v", got)
	}
	if got.Dominance == "" {
		t.Error("la dominance, lue sur les éliminations, reste servie")
	}
}

func TestInstant_ModeSansEquipes(t *testing.T) {
	in := newMatch()
	in.TeamScores = nil
	serie(&in)
	m := newMatchCtx(in, DefaultParams())
	if got := m.instantAt(pX, -1, sec(100)); got != nil {
		t.Errorf("sans équipes, ni score ni dominance : %+v", got)
	}
}

func TestInstant_SerieEnCours(t *testing.T) {
	cas := []struct {
		name string
		c    PlayerCounters
		at   float64
		want int
	}{
		{"aucune mort : tous les frags", PlayerCounters{Kills: ticks([2]float64{20, 1}, [2]float64{60, 4})}, 80, 4},
		{
			"depuis la dernière mort",
			PlayerCounters{Kills: ticks([2]float64{20, 2}, [2]float64{60, 5}), Deaths: ticks([2]float64{40, 1})}, 80, 3,
		},
		{
			"un frag à l'image de la mort compte avant elle",
			PlayerCounters{Kills: ticks([2]float64{20, 2}, [2]float64{40, 3}), Deaths: ticks([2]float64{40, 1})}, 80, 0,
		},
		{
			"une mort après l'image ne coupe pas",
			PlayerCounters{Kills: ticks([2]float64{20, 2}), Deaths: ticks([2]float64{90, 1})}, 80, 2,
		},
		{
			"deux morts d'un palier : la dernière coupe",
			PlayerCounters{Kills: ticks([2]float64{20, 2}, [2]float64{50, 4}), Deaths: ticks([2]float64{30, 1}, [2]float64{70, 2})}, 80, 0,
		},
	}
	for _, c := range cas {
		t.Run(c.name, func(t *testing.T) {
			if got := streakAt(c.c, sec(c.at)); got != c.want {
				t.Errorf("série = %d, attendue %d", got, c.want)
			}
		})
	}
}

func TestInstant_SerieServieAvecLesCompteurs(t *testing.T) {
	in := newMatch()
	serie(&in)
	in.Counters = []PlayerCounters{{
		XUID: pX, Kills: ticks([2]float64{20, 2}, [2]float64{60, 5}), Deaths: ticks([2]float64{40, 1}),
	}}
	_, got := instantDuMoment(t, in)
	if got == nil || got.Streak == nil || *got.Streak != 3 {
		t.Errorf("série %+v, attendue 3", got)
	}
}

func TestInstant_TempsRestantALHorloge(t *testing.T) {
	in := newMatch()
	serie(&in)
	in.Clock = []ClockSample{{T: 0, Left: 600, Limit: 600}, {T: sec(80), Left: 520.4, Limit: 600}, {T: sec(100), Left: 500, Limit: 600}}
	_, got := instantDuMoment(t, in)
	if got == nil || got.TimeLeftS == nil || *got.TimeLeftS != 520 {
		t.Errorf("temps restant %+v, attendu 520 s (dernière lecture avant le début du moment, secondes entières)", got)
	}
}

func TestInstant_TempsRestantAbsentSansLimite(t *testing.T) {
	m := newMatchCtx(newMatch(), DefaultParams())
	if _, ok := m.timeLeftAt(sec(100)); ok {
		t.Error("aucune lecture d'horloge : pas de temps restant")
	}
	in := newMatch()
	in.Clock = []ClockSample{{T: 0, Left: 12, Limit: 0}, {T: sec(80), Left: 92, Limit: 0}}
	m = newMatchCtx(in, DefaultParams())
	if left, ok := m.timeLeftAt(sec(100)); ok {
		t.Errorf("une horloge sans limite compte le temps écoulé : temps restant %d non lisible", left)
	}
	in.Clock = []ClockSample{{T: sec(50), Left: 400, Limit: 600}}
	m = newMatchCtx(in, DefaultParams())
	if _, ok := m.timeLeftAt(sec(10)); ok {
		t.Error("avant la première lecture : non lisible")
	}
}

// vivants fixe les fenêtres de vie des quatre joueurs du fixture : (début, fin) en secondes, une seule vie chacun.
func vivants(in *Input, windows map[string][2]float64) {
	for i := range in.Tracks {
		if w, ok := windows[in.Tracks[i].XUID]; ok {
			in.Tracks[i].Start, in.Tracks[i].End = sec(w[0]), sec(w[1])
		}
	}
}

func TestInstant_JoueursEnVieDeChaqueCote(t *testing.T) {
	in := newMatch()
	// à 90 s : p et mate en vie, e1 mort à 50 s, e2 en vie
	vivants(&in, map[string][2]float64{pX: {0, 600}, mateX: {0, 600}, e1X: {0, 50}, e2X: {0, 600}})
	m := newMatchCtx(in, DefaultParams())
	own, opponent, ok := m.aliveAt(0, sec(90))
	if !ok || own != 2 || opponent != 1 {
		t.Errorf("en vie = %d v %d (lu %v), attendu 2 v 1", own, opponent, ok)
	}
	if own, opponent, _ = m.aliveAt(1, sec(90)); own != 1 || opponent != 2 {
		t.Errorf("du point de vue de l'autre camp : %d v %d, attendu 1 v 2", own, opponent)
	}
}

func TestInstant_EnVieUnJoueurComptePlusDUneFoisEtLesBotsComptent(t *testing.T) {
	in := newMatch()
	vivants(&in, map[string][2]float64{pX: {0, 600}, mateX: {0, 600}, e1X: {0, 600}, e2X: {0, 600}})
	// e1 meurt à 40 s et réapparaît : deux vies, jamais deux fois dans le compte ; un bot adverse vit toute la partie
	in.Tracks = append(in.Tracks,
		Track{Slot: 9, Team: 1, XUID: e1X, Start: sec(40), End: sec(600)},
		Track{Slot: 10, Team: 1, Start: 0, End: sec(600)},
	)
	for i := range in.Tracks {
		if in.Tracks[i].XUID == e1X && in.Tracks[i].Slot == 3 {
			in.Tracks[i].End = sec(40)
		}
	}
	m := newMatchCtx(in, DefaultParams())
	own, opponent, ok := m.aliveAt(0, sec(40))
	if !ok || own != 2 || opponent != 3 {
		t.Errorf("en vie = %d v %d, attendu 2 v 3 (e1 une fois, e2 et le bot)", own, opponent)
	}
}

func TestInstant_EnVieIllisible(t *testing.T) {
	in := newMatch()
	for i := range in.Tracks {
		if in.Tracks[i].Team == 1 {
			in.Tracks[i].Team = -1 // le film ne dit aucune équipe adverse
		}
	}
	m := newMatchCtx(in, DefaultParams())
	if _, _, ok := m.aliveAt(0, sec(90)); ok {
		t.Error("sans camp en face, l'effectif n'est pas dit")
	}
	if _, _, ok := newMatchCtx(newMatch(), DefaultParams()).aliveAt(-1, sec(90)); ok {
		t.Error("équipe du joueur inconnue : l'effectif n'est pas dit")
	}
}

func TestInstant_EnVieServiAvecLeMoment(t *testing.T) {
	in := newMatch()
	serie(&in)
	_, got := instantDuMoment(t, in)
	if got == nil || got.AliveOwn == nil || got.AliveOpponent == nil || *got.AliveOwn != 2 || *got.AliveOpponent != 2 {
		t.Errorf("en vie %+v, attendu 2 v 2 (quatre joueurs en vie toute la partie)", got)
	}
}
