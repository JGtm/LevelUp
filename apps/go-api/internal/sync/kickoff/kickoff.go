// Package kickoff résout, range et rattrape le coup d'envoi des matchs d'une base partagée et le
// temps de jeu de leurs joueurs (ADR 0050).
//
// # UNE RÉSOLUTION
//
// [Resolve] est le seul point où se décide ce qu'un match doit porter : le coup d'envoi par
// `timeline.ResolveKickoff` (rejeu, sinon estimation, sinon inconnu), puis le temps de jeu de
// chaque joueur par `timeline.PlayedSeconds` sur CE coup d'envoi. Les trois écrivains l'appellent
// : la synchronisation (lignes en mémoire avant leur insertion, [ApplyToRows]), la
// publication d'un rejeu (`replayartifacts.Deriver`) et le rattrapage ([Backfill]).
//
// # CE QUE LE REJEU DIT, EN TROIS ÉTATS ([Film])
//
// Un rejeu PRÉSENT qui publie un coup d'envoi donne la source `film` ; un rejeu PRÉSENT qui n'en
// publie pas dit qu'il n'y en a pas : la source suivante décide. Un rejeu ABSENT (jamais généré,
// purgé par la rétention) ou ILLISIBLE ne dit rien de neuf : un match dont le coup d'envoi rangé est
// de source `film` le garde tel quel (coup d'envoi et source ; le temps de jeu des joueurs se calcule sur lui), les autres se résolvent
// normalement.
//
// # UNE ÉCRITURE
//
// Hors des insertions de la synchronisation, tout passe par `persist.KickoffPersister`, un match par
// transaction, sous le writer partagé tenu par l'appelant : [Persist] ne lui passe que ce qui diffère
// de la base, donc un second passage n'écrit rien.
package kickoff

import (
	"time"

	"levelup/go-api/internal/analysis/timeline"
	"levelup/go-api/internal/persist"
)

// Participant est ce que la résolution lit d'une ligne de `match_participants`.
type Participant struct {
	XUID string
	// FirstJoined / LastLeave : arrivée et départ du joueur (UTC) ; nil = inconnu.
	FirstJoined *time.Time
	LastLeave   *time.Time
	// PresentAtBeginning : le joueur était là au début (seuls ceux-là entrent dans l'estimation).
	PresentAtBeginning bool
	// TimePlayed : le temps de jeu rangé ; nil = absent.
	TimePlayed *int
}

// Match est l'état rangé d'un match, tel que la résolution le lit.
type Match struct {
	MatchID string
	// StartUTC : début canonique (`start_time_utc`, sinon `start_time` lu en UTC).
	StartUTC        time.Time
	DurationSeconds *int
	// RealStart / Source : le coup d'envoi rangé et sa source.
	RealStart    *time.Time
	Source       timeline.KickoffSource
	Participants []Participant
}

// FilmState dit ce que la lecture du rejeu d'un match a donné.
type FilmState int

const (
	// FilmAbsent : aucun rejeu rangé (jamais généré, purgé, ou titre sans rejeu).
	FilmAbsent FilmState = iota
	// FilmUnreadable : un rejeu est rangé mais ne se lit pas (fichier verrouillé, remplacé, abîmé).
	FilmUnreadable
	// FilmRead : le rejeu est lu ; son coup d'envoi publié peut manquer.
	FilmRead
)

// Film est ce que le rejeu d'un match dit de son coup d'envoi.
type Film struct {
	State FilmState
	// T0Ms : le coup d'envoi publié par le document (`t0FilmMs`), en ms depuis le début canonique ;
	// nil quand le document n'en publie pas. Sans sens hors de FilmRead.
	T0Ms *int64
}

// FilmPublished : un rejeu lu qui publie (ou non, t0Ms nil) un coup d'envoi.
func FilmPublished(t0Ms *int64) Film { return Film{State: FilmRead, T0Ms: t0Ms} }

// TimePlayedChange est un temps de jeu qui change.
type TimePlayedChange struct {
	XUID string
	// Before : la valeur rangée ; nil = absente.
	Before *int
	After  int
}

// Plan est ce que la résolution décide pour un match, et ce qui diffère de la base.
type Plan struct {
	MatchID string
	Kickoff timeline.Kickoff
	// RealStart : le coup d'envoi résolu (nil = inconnu).
	RealStart *time.Time
	// Before / BeforeSource : le coup d'envoi rangé avant la résolution.
	Before       *time.Time
	BeforeSource timeline.KickoffSource
	// TimePlayed : les joueurs dont le temps de jeu change.
	TimePlayed []TimePlayedChange
	// Duration : la durée et l'heure de fin du registre à corriger (reprise des durées écrêtées,
	// [ResolveReread]) ; nil pour tout autre rattrapage, qui ne les touche pas.
	Duration *persist.MatchDuration
	// DurationPlayers : les joueurs humains du match quand Duration est posée. Le poids d'un joueur dans ses
	// notes est son temps de jeu rapporté à la durée du match : une durée corrigée déplace les notes de tous, même
	// de celui dont le temps de jeu ne bouge pas ([Plan.ReplayMarks]). Vide quand Duration est nil.
	DurationPlayers []string
	// FilmKept : le coup d'envoi rangé, de source `film`, est conservé parce que le rejeu n'a rien
	// dit de neuf (absent ou illisible) ; le registre n'est pas réécrit, le temps de jeu suit ce coup d'envoi.
	FilmKept bool
}

// ValueChanged dit si l'instant du coup d'envoi change (inconnu compris).
func (p Plan) ValueChanged() bool { return !sameInstant(p.RealStart, p.Before) }

// SourceChanged dit si la source du coup d'envoi change.
func (p Plan) SourceChanged() bool { return p.Kickoff.Source != p.BeforeSource }

// KickoffChanged dit si le registre du match est à réécrire.
func (p Plan) KickoffChanged() bool { return p.ValueChanged() || p.SourceChanged() }

// Unchanged dit si le match porte déjà tout ce que la résolution décide.
func (p Plan) Unchanged() bool {
	return !p.KickoffChanged() && len(p.TimePlayed) == 0 && p.Duration == nil
}

// Resolve décide ce que le match doit porter, d'après ce que son rejeu dit (f). Fonction pure.
func Resolve(m Match, f Film) Plan {
	p := Plan{MatchID: m.MatchID, Before: m.RealStart, BeforeSource: m.Source}
	longest := longestPlayed(m.Participants)
	window := timeline.MatchWindowSeconds(m.DurationSeconds, longest)
	kept, outOfBounds := keptFilmWithinWindow(m, f, window)
	if kept {
		// Le rejeu n'a rien dit de neuf : le coup d'envoi rangé reste, et le temps de jeu des joueurs
		// se calcule sur lui comme pour tout autre match.
		p.Kickoff, p.RealStart, p.FilmKept = keptFilm(m), m.RealStart, true
	} else {
		var filmT0 *int64
		if f.State == FilmRead {
			filmT0 = f.T0Ms
		}
		p.Kickoff = timeline.ResolveKickoff(timeline.KickoffInput{
			StartUTC: m.StartUTC, FilmT0Ms: filmT0, DurationSeconds: m.DurationSeconds,
			LongestPlayedSeconds: longest,
			Participations:       estimateInputs(m.Participants),
		})
		p.Kickoff.FilmOutOfBounds = p.Kickoff.FilmOutOfBounds || outOfBounds
		p.RealStart = p.Kickoff.RealStart(m.StartUTC)
	}
	// Une durée du registre manifestement fausse ne fait pas de fenêtre de jeu fiable : le temps de
	// jeu rangé (celui de l'API) reste, plutôt que d'être recalculé sur une fenêtre trop courte.
	duration := m.DurationSeconds
	if timeline.DurationUnreliable(m.DurationSeconds, longest) {
		duration = nil
	}
	tl, hasWindow := timeline.GameplayTimeline(m.StartUTC, duration, p.Kickoff)
	for _, part := range m.Participants {
		if part.FirstJoined == nil {
			continue // présence inconnue : la valeur rangée reste
		}
		secs, ok := timeline.PlayedSeconds(timeline.TimePlayedInput{
			FirstJoinedTime: part.FirstJoined.UTC(), LastLeaveTime: part.LastLeave,
		}, tl, hasWindow)
		if !ok || (part.TimePlayed != nil && *part.TimePlayed == secs) {
			continue
		}
		p.TimePlayed = append(p.TimePlayed, TimePlayedChange{XUID: part.XUID, Before: part.TimePlayed, After: secs})
	}
	return p
}

// keptFilmWithinWindow dit si le coup d'envoi `film` rangé est gardé tel quel : le rejeu n'a rien dit
// de neuf (absent ou illisible) ET le coup d'envoi rangé tombe dans la fenêtre du match, la même règle
// que celle qui accepte un coup d'envoi lu (timeline.FilmWithinMatch sur MatchWindowSeconds). Hors
// fenêtre il n'est pas gardé (`outOfBounds` : refusé et compté, le match se résout sur la source suivante).
func keptFilmWithinWindow(m Match, f Film, window *int) (kept, outOfBounds bool) {
	if f.State == FilmRead || m.Source != timeline.KickoffSourceFilm {
		return false, false
	}
	if !timeline.FilmWithinMatch(keptFilm(m).OffsetMs, window) {
		return false, true
	}
	return true, false
}

// longestPlayed rend le plus long temps de jeu rangé des joueurs HUMAINS du match (nil quand aucun n'est
// rangé) : un bot n'est pas un joueur, son temps de jeu dépasse la durée sans que la durée soit fausse
// (cas réel : durée juste de 917 s, deux bots à 947 s).
func longestPlayed(parts []Participant) *int {
	var longest *int
	for _, p := range parts {
		if timeline.HumanXUID(p.XUID) && p.TimePlayed != nil && (longest == nil || *p.TimePlayed > *longest) {
			v := *p.TimePlayed
			longest = &v
		}
	}
	return longest
}

// keptFilm : le coup d'envoi rangé d'un match de source `film`, repris tel quel (décalage = coup
// d'envoi rangé moins le début canonique).
func keptFilm(m Match) timeline.Kickoff {
	k := timeline.Kickoff{Source: timeline.KickoffSourceFilm}
	if m.RealStart != nil {
		k.OffsetMs = m.RealStart.Sub(m.StartUTC).Milliseconds()
	}
	return k
}

// ReplayMinChangeSeconds : écart minimal de temps de jeu (en secondes, dans un sens ou dans l'autre) qui
// rend les notes d'un joueur périmées. Les notes se calculent par minute jouée : sur le parc du poste, un écart
// de 47 à 76 s déplace la note de performance affichée de 1 à 4,6 points et le LUSR jusqu'à 2,5, un écart de
// moins de 3 s la déplace de 0,9 point au plus (2 matchs sur 40 changent d'entier). En dessous de 5 s l'écart
// reste sous le point ; le rejeu complet d'un joueur ne se déclenche pas pour lui.
const ReplayMinChangeSeconds = 5

// Suivi dit si un joueur est suivi (profil déclaré et actif). L'appelant le fournit : ce paquet ne lit aucun profil.
// Un Suivi nil ne désigne personne.
type Suivi func(xuid string) bool

// ReplayMarks rend les joueurs dont les notes sont à rejouer : les joueurs humains dont le temps de jeu change
// de ReplayMinChangeSeconds ou plus, ou qui n'en avaient pas (les notes ont alors supposé le repli sur 600 s) ; et,
// quand la durée du match change, tous ses joueurs humains ([Plan.DurationPlayers]), puisque leur poids est leur
// temps de jeu rapporté à cette durée. Chaque joueur n'est rendu qu'une fois, et seulement s'il est suivi : la marque
// d'un joueur sans profil serait une ligne de `sync_meta` que rien ne lit.
func (p Plan) ReplayMarks(suivi Suivi) []string {
	var out []string
	seen := map[string]bool{}
	add := func(xuid string) {
		if suivi != nil && suivi(xuid) && timeline.HumanXUID(xuid) && !seen[xuid] {
			seen[xuid] = true
			out = append(out, xuid)
		}
	}
	if p.Duration != nil {
		for _, xuid := range p.DurationPlayers {
			add(xuid)
		}
	}
	for _, c := range p.TimePlayed {
		if c.Before == nil || absInt(c.After-*c.Before) >= ReplayMinChangeSeconds {
			add(c.XUID)
		}
	}
	return out
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// Write rend l'écriture du persisteur pour ce plan (vide quand rien ne change).
func (p Plan) Write() persist.MatchKickoffWrite {
	w := persist.MatchKickoffWrite{MatchID: p.MatchID}
	if p.KickoffChanged() {
		w.Kickoff = &persist.KickoffValue{RealStart: p.RealStart, Source: string(p.Kickoff.Source)}
	}
	w.Duration = p.Duration
	for _, c := range p.TimePlayed {
		w.TimePlayed = append(w.TimePlayed, persist.PlayerTimePlayed{XUID: c.XUID, Seconds: c.After})
	}
	return w
}

// estimateInputs rend les arrivées que l'estimation lit : joueurs (pas les bots) dont l'heure
// d'arrivée est connue.
func estimateInputs(parts []Participant) []timeline.ParticipationT0Input {
	out := make([]timeline.ParticipationT0Input, 0, len(parts))
	for _, p := range parts {
		if p.FirstJoined == nil {
			continue
		}
		out = append(out, timeline.ParticipationT0Input{
			FirstJoinedTime:    p.FirstJoined.UTC(),
			PresentAtBeginning: p.PresentAtBeginning,
			IsBot:              !timeline.HumanXUID(p.XUID),
		})
	}
	return out
}

// sameInstant compare deux instants optionnels (deux absences sont égales).
func sameInstant(a, b *time.Time) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return a.Equal(*b)
}
