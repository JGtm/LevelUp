package highlights

import (
	"math"
	"slices"
	"sort"
	"strconv"

	"levelup/go-api/internal/analysis/leadshare"
)

// instant.go — L'ÉTAT DU MATCH AU DÉBUT D'UN MOMENT : le score, la dominance et les compteurs du joueur, tels
// que le rejeu les lit à la même image. Rien n'est recalculé ici : le score est le palier tenu de
// `leadshare.ScoreAt` (celui que le détecteur lit déjà pour la fin serrée), les compteurs sont ceux du calque
// de score du film, et la dominance est la course aux frags de `leadshare.LeaderStates` (même définition du
// meneur que la piste « Dominance » de la frise du rejeu : l'équipe SEULE en tête, l'égalité n'a pas de meneur).

// Lead dit qui domine aux frags à un instant, du point de vue du joueur du moment.
type Lead string

// Les trois états de la dominance. Une dominance non lisible est absente, jamais l'un de ces états.
const (
	// LeadOwn : l'équipe du joueur a strictement plus de frags que chaque autre camp.
	LeadOwn Lead = "own"
	// LeadOpponent : un autre camp en a strictement plus que tous les autres.
	LeadOpponent Lead = "opponent"
	// LeadTie : deux camps ou plus à égalité en tête, dont le 0-0 du coup d'envoi.
	LeadTie Lead = "tie"
)

// Instant est l'état du match à l'image de début d'un moment. Chaque champ absent n'est pas lisible : ce n'est
// pas un zéro (mode sans équipes, calque de score non publié pour ce joueur, horloge non recalée).
type Instant struct {
	// ScoreOwn et ScoreOpponent : le score du mode de l'équipe du joueur et le meilleur score des autres camps.
	ScoreOwn      *int `json:"score_own,omitempty"`
	ScoreOpponent *int `json:"score_opponent,omitempty"`
	// Dominance : qui mène aux frags, éliminations de toute la salle (bots compris).
	Dominance Lead `json:"dominance,omitempty"`
	// Kills, Deaths, Assists : les compteurs du joueur depuis le début du match.
	Kills   *int `json:"kills,omitempty"`
	Deaths  *int `json:"deaths,omitempty"`
	Assists *int `json:"assists,omitempty"`
	// Streak : les éliminations du joueur depuis sa dernière mort (depuis le début du match s'il n'est pas encore
	// mort), lues sur les mêmes compteurs que Kills et Deaths : un frag daté à l'image d'une mort compte avant elle.
	Streak *int `json:"streak,omitempty"`
	// AliveOwn et AliveOpponent : les joueurs en vie de l'équipe du joueur et de la meilleure équipe adverse, bots
	// compris.
	AliveOwn      *int `json:"alive_own,omitempty"`
	AliveOpponent *int `json:"alive_opponent,omitempty"`
	// TimeLeftS : le temps restant à l'horloge de manche, en secondes entières ; absent hors d'un mode à limite de
	// temps (l'horloge y compte le temps écoulé).
	TimeLeftS *int `json:"time_left_s,omitempty"`
}

// empty dit que l'état ne porte aucune valeur lisible.
func (i Instant) empty() bool {
	return i.ScoreOwn == nil && i.Dominance == "" && i.Kills == nil && i.TimeLeftS == nil && i.AliveOwn == nil
}

// indexInstant range ce que la lecture à l'instant interroge : la course aux frags et les compteurs par joueur.
func (m *matchCtx) indexInstant() {
	m.counters = map[string]PlayerCounters{}
	if !m.in.ScoreUntrusted {
		for _, c := range m.in.Counters {
			m.counters[c.XUID] = c
		}
	}
	m.fragLead = m.fragStates()
}

// fragStates rend la course aux frags : un état par changement de meneur, égalités comprises. Un frag compte pour
// le camp de son tueur ; un tueur dont le camp n'est pas lu ne compte pour personne (l'attribuer par défaut
// fausserait le meneur). nil quand aucun frag n'a de camp, ou qu'un seul camp existe.
func (m *matchCtx) fragStates() []leadshare.State {
	frags := slices.Clone(m.in.Eliminations)
	slices.SortStableFunc(frags, func(a, b Elimination) int { return a.T - b.T })
	ticks := map[int][]leadshare.Tick{}
	camps := map[int]bool{}
	for _, t := range m.teamOf {
		if t >= 0 {
			camps[t] = true
		}
	}
	for _, e := range frags {
		team, ok := m.killerTeam(e)
		if !ok {
			continue
		}
		camps[team] = true
		series := ticks[team]
		next := 1
		if n := len(series); n > 0 {
			next = series[n-1].Value + 1
		}
		ticks[team] = append(series, leadshare.Tick{Frame: e.T, Value: next})
	}
	ids := make([]int, 0, len(ticks))
	for t := range ticks {
		ids = append(ids, t)
	}
	sort.Ints(ids)
	teams := make([]leadshare.Team, 0, len(ids))
	for i, t := range ids {
		teams = append(teams, leadshare.Team{ID: &ids[i], Totals: ticks[t]})
	}
	return leadshare.LeaderStates(teams, len(camps))
}

// killerTeam rend le camp du tueur d'une élimination : celui du roster pour un humain, celui que le film donne
// pour un bot. Faux quand il n'est pas lu (ou que le mode n'a pas de camps : -1).
func (m *matchCtx) killerTeam(e Elimination) (int, bool) {
	team, ok := -1, false
	if e.Killer != "" {
		team, ok = m.teamOf[e.Killer]
	} else if e.BotTeam != nil {
		team, ok = *e.BotTeam, true
	}
	return team, ok && team >= 0
}

// leadAt rend qui domine aux frags à l'image `frame`, du point de vue de `team`. Faux quand la dominance n'est pas
// lisible : camp du joueur inconnu, aucun frag avec un camp. Avant le premier changement de meneur, c'est
// l'égalité : le 0-0 du coup d'envoi est un état mesuré, pas un trou.
func (m *matchCtx) leadAt(team, frame int) (Lead, bool) {
	if team < 0 || len(m.fragLead) == 0 {
		return "", false
	}
	i := sort.Search(len(m.fragLead), func(i int) bool { return m.fragLead[i].Frame > frame }) - 1
	if i < 0 || m.fragLead[i].Leader == nil {
		return LeadTie, true
	}
	if *m.fragLead[i].Leader == team {
		return LeadOwn, true
	}
	return LeadOpponent, true
}

// instantAt rend l'état du match de `xuid`, de camp `team`, à l'image `frame` ; nil quand rien ne s'en lit.
func (m *matchCtx) instantAt(xuid string, team, frame int) *Instant {
	var out Instant
	if team >= 0 && !m.in.ScoreUntrusted && len(m.in.TeamScores) > 0 {
		own, opponent := m.score(team, frame)
		out.ScoreOwn, out.ScoreOpponent = &own, &opponent
	}
	if lead, ok := m.leadAt(team, frame); ok {
		out.Dominance = lead
	}
	if c, ok := m.counters[xuid]; ok {
		kills, deaths, assists := leadshare.ScoreAt(c.Kills, frame), leadshare.ScoreAt(c.Deaths, frame), leadshare.ScoreAt(c.Assists, frame)
		out.Kills, out.Deaths, out.Assists = &kills, &deaths, &assists
		streak := streakAt(c, frame)
		out.Streak = &streak
	}
	if own, opponent, ok := m.aliveAt(team, frame); ok {
		out.AliveOwn, out.AliveOpponent = &own, &opponent
	}
	if left, ok := m.timeLeftAt(frame); ok {
		out.TimeLeftS = &left
	}
	if out.empty() {
		return nil
	}
	return &out
}

// streakAt rend les éliminations de `c` depuis sa dernière mort à l'image `frame` : ses frags à l'image moins ses
// frags à l'image de sa dernière mort. Même règle que la fiche du rejeu (série en cours) : un palier de mort daté
// de l'image même est la dernière mort, et les frags de cette image comptent avant elle.
func streakAt(c PlayerCounters, frame int) int {
	kills := leadshare.ScoreAt(c.Kills, frame)
	i := sort.Search(len(c.Deaths), func(i int) bool { return c.Deaths[i].Frame > frame }) - 1
	if i < 0 {
		return kills
	}
	return kills - leadshare.ScoreAt(c.Kills, c.Deaths[i].Frame)
}

// timeLeftAt rend le temps restant à l'horloge de manche à l'image `frame`, en secondes entières : la dernière
// lecture au plus tard à cette image. Faux hors d'un mode à limite de temps (limite nulle : `Left` compte le temps
// écoulé), ou avant la première lecture de l'horloge.
func (m *matchCtx) timeLeftAt(frame int) (int, bool) {
	i := sort.Search(len(m.clock), func(i int) bool { return m.clock[i].T > frame }) - 1
	if i < 0 || !countsDown(m.clock[i]) {
		return 0, false
	}
	return int(math.Floor(m.clock[i].Left)), true
}

// aliveAt rend les joueurs en vie de l'équipe `team` et de la meilleure équipe adverse à l'image `frame`, bots
// compris. C'est la lecture de la supériorité numérique du rejeu (lib/replay/aliveBalanceLogic) : en vie, c'est
// qu'une vie du joueur couvre l'image (fenêtre de sa piste, bornes incluses) ; un joueur compte une fois ; l'équipe est
// celle de la piste, donnée par le film ; une piste sans équipe n'entre dans aucun camp. Faux quand elle ne se dit
// pas : équipe du joueur inconnue, ou un côté dont le film ne publie aucune vie (zéro en vie serait une mesure inventée).
func (m *matchCtx) aliveAt(team, frame int) (own, opponent int, ok bool) {
	if team < 0 {
		return 0, 0, false
	}
	camps := map[int]map[string]bool{} // camp -> ses joueurs en vie ; présent dès qu'une vie du camp est publiée
	for _, t := range m.in.Tracks {
		if t.Team < 0 {
			continue
		}
		if camps[t.Team] == nil {
			camps[t.Team] = map[string]bool{}
		}
		if frame >= t.Start && frame <= t.End {
			camps[t.Team][trackPlayer(t)] = true
		}
	}
	mine, published := camps[team]
	if !published || len(camps) < 2 {
		return 0, 0, false
	}
	for other, alive := range camps {
		if other != team {
			opponent = max(opponent, len(alive))
		}
	}
	return len(mine), opponent, true
}

// trackPlayer rend la clé du joueur d'une vie : son xuid, ou son slot pour un bot (qui n'a pas de xuid).
func trackPlayer(t Track) string {
	if t.XUID != "" {
		return t.XUID
	}
	return "slot:" + strconv.FormatUint(uint64(t.Slot), 10)
}
