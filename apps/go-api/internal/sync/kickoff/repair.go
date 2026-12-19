package kickoff

// repair.go — la reprise des durées écrêtées : un match dont la durée du registre est plus courte que ce que
// le jeu a duré est relu auprès de l'API, sa durée, son heure de fin et le temps de jeu de ses joueurs sont
// réécrits par le persisteur unique ([persist.KickoffPersister]), sur la fenêtre que la durée corrigée donne.
//
// # LA LISTE DES MATCHS TOUCHÉS
//
// Deux mesures indépendantes de la durée du registre, qui ne dépendent que de ce que le match contient :
//
//  1. le dernier temps fort du match (`highlight_events.time_ms`) tombe plus de [EventMarginSeconds] après la
//     durée du registre ;
//  2. le rejeu rangé (nombre d'images × pas d'une image) est plus long que la durée de plus de
//     [FilmMarginSeconds].
//
// La liste est leur union. Sur les matchs sains, le rejeu dépasse la durée de 14 s au plus (le décompte
// d'avant le coup d'envoi) : 30 s sépare nettement les deux populations (mesure du 2026-11-29 sur 1 457
// rejeux : écart maximal sain 14 s, plus petit écart des matchs touchés 30 s).
//
// # CE QUI EST RÉÉCRIT, ET CE QUI NE L'EST JAMAIS
//
// La relecture n'est retenue que si la durée rendue par l'API est COHÉRENTE avec la mesure qui a désigné le
// match : une durée qui reste plus courte que le dernier temps fort, ou que le rejeu, n'écrit rien (le match
// est compté « incohérent » : aucune durée n'est devinée ni prise d'ailleurs). Le temps de jeu de chaque joueur
// part de la valeur de l'API (l'écrêtage est dans la valeur rangée, pas dans celle de l'API) puis passe par
// [Resolve] comme tout rattrapage : un second passage ne réécrit rien.

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"regexp"
	"sort"
	"strconv"
	"time"

	"levelup/go-api/internal/analysis/timeline"
	"levelup/go-api/internal/persist"
	"levelup/go-api/internal/replayartifact"
	"levelup/go-api/internal/replaybuild"
)

// Les deux marges de la liste des matchs touchés (cf. l'en-tête du fichier).
const (
	// EventMarginSeconds : écart minimal entre le dernier temps fort et la durée du registre.
	EventMarginSeconds = 60
	// FilmMarginSeconds : écart minimal entre la longueur du rejeu et la durée du registre.
	FilmMarginSeconds = 30
	// filmHeadBytes : de quoi lire `frameCount`, qui ouvre le document.
	filmHeadBytes = 2048
)

// Reread est ce que l'API dit aujourd'hui d'un match.
type Reread struct {
	// DurationSeconds : la durée du match ; nil = illisible.
	DurationSeconds *int
	// EndTime : l'heure de fin (UTC) ; nil = illisible.
	EndTime *time.Time
	// TimePlayed : le temps de jeu de l'API, par joueur.
	TimePlayed map[string]int
}

// FetchFunc relit un match auprès de l'API Halo.
type FetchFunc func(ctx context.Context, matchID string) (Reread, error)

// Suspect est un match désigné par la liste des matchs touchés.
type Suspect struct {
	MatchID string
	// DurationSeconds : la durée rangée.
	DurationSeconds int
	// LastEventSeconds / FilmSeconds : les deux mesures ; nil = non mesurée (aucun temps fort, aucun rejeu).
	LastEventSeconds *float64
	FilmSeconds      *float64
	// ByEvent / ByFilm : la mesure qui désigne le match.
	ByEvent, ByFilm bool
}

// RepairOptions règle une reprise.
type RepairOptions struct {
	TitleSlug string
	// ArtifactPath rend le chemin du rejeu d'un match ; nil = pas de rejeu (mesure 2 absente, coup d'envoi
	// `film` non relu).
	ArtifactPath func(matchID string) string
	// DryRun : la relecture a lieu, rien n'est écrit.
	DryRun bool
	// MatchIDs : seulement ces matchs (identifiants complets, présents au registre) ; vide = la liste mesurée.
	MatchIDs []string
	// Suivi : les joueurs que la marque « notes à rejouer » peut désigner (profils suivis). Sans lui, aucune marque.
	Suivi Suivi
}

// Issue de la reprise d'un match.
const (
	IssueWritten       = "ecrit"
	IssueWouldWrite    = "a_ecrire"
	IssueUnchanged     = "deja_juste"
	IssueIncoherent    = "incoherent"
	IssueFetchFailed   = "api_en_echec"
	IssueWriteFailed   = "ecriture_en_echec"
	IssueMissing       = "absent_du_registre"
	IssueAPINoDuration = "api_sans_duree"
)

// RepairLine est le bilan d'un match.
type RepairLine struct {
	Suspect
	Issue string
	// DurationAfter : la durée relue ; nil = illisible.
	DurationAfter *int
	// PlayersChanged : joueurs dont le temps de jeu change (ou a changé).
	PlayersChanged int
}

// RepairReport est le bilan d'une reprise.
type RepairReport struct {
	Lines []RepairLine
	// Written : matchs écrits.
	Written int
}

// Count rend le nombre de matchs d'une issue.
func (r RepairReport) Count(issue string) int {
	n := 0
	for _, l := range r.Lines {
		if l.Issue == issue {
			n++
		}
	}
	return n
}

// ListSuspects rend la liste mesurée des matchs touchés, dans l'ordre de leur identifiant. Aucune écriture,
// aucun appel à l'API.
func ListSuspects(ctx context.Context, acc Access, o RepairOptions) ([]Suspect, error) {
	db, release, err := acc.Read(ctx)
	if err != nil {
		return nil, fmt.Errorf("kickoff: segment de lecture: %w", err)
	}
	defer release()
	return listSuspects(ctx, db, o)
}

func listSuspects(ctx context.Context, q queryer, o RepairOptions) ([]Suspect, error) {
	rows, err := q.QueryContext(ctx, `
		SELECT r.match_id, r.duration_seconds, ev.last_s
		FROM match_registry r
		LEFT JOIN (SELECT match_id, MAX(time_ms) / 1000.0 AS last_s FROM highlight_events GROUP BY match_id) ev
		       USING (match_id)
		WHERE r.duration_seconds IS NOT NULL
		ORDER BY r.match_id`)
	if err != nil {
		return nil, fmt.Errorf("kickoff: liste des matchs touchés: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []Suspect
	for rows.Next() {
		var s Suspect
		var last sql.NullFloat64
		if err := rows.Scan(&s.MatchID, &s.DurationSeconds, &last); err != nil {
			return nil, fmt.Errorf("kickoff: liste des matchs touchés (scan): %w", err)
		}
		if last.Valid {
			v := last.Float64
			s.LastEventSeconds = &v
			s.ByEvent = v > float64(s.DurationSeconds+EventMarginSeconds)
		}
		if o.ArtifactPath != nil {
			if v, ok := filmSeconds(ctx, o.ArtifactPath(s.MatchID)); ok {
				s.FilmSeconds = &v
				s.ByFilm = v > float64(s.DurationSeconds+FilmMarginSeconds)
			}
		}
		if s.ByEvent || s.ByFilm {
			out = append(out, s)
		}
	}
	return out, rows.Err()
}

// frameCountRE lit `frameCount` dans le début du document de rejeu.
var frameCountRE = regexp.MustCompile(`"frameCount":(\d+)`)

// filmSeconds rend la longueur du rejeu rangé en secondes (images × pas d'une image) ; ok=false quand le
// rejeu est absent ou que ses deux grandeurs ne se lisent pas. Seul le début du fichier est lu, et aucun fichier n'est écrit
// (la liste et la simulation ne modifient rien).
func filmSeconds(ctx context.Context, path string) (float64, bool) {
	head, err := replayartifact.ReadHead(path, filmHeadBytes)
	if err != nil {
		return 0, false
	}
	m := frameCountRE.FindSubmatch(head)
	if m == nil {
		return 0, false
	}
	frames, err := strconv.Atoi(string(m[1]))
	if err != nil || frames <= 0 {
		return 0, false
	}
	h, ok := replaybuild.ArtifactHeaderSansEcriture(ctx, path)
	if !ok {
		return 0, false
	}
	return float64(frames) * float64(replaybuild.FrameIntervalOrHistorical(h.FrameIntervalMS)) / 1000.0, true
}

// coherent dit si la durée relue explique la mesure qui désignait le match.
func (s Suspect) coherent(durationSeconds int) bool {
	if s.LastEventSeconds != nil && float64(durationSeconds+EventMarginSeconds) < *s.LastEventSeconds {
		return false
	}
	if s.FilmSeconds != nil && float64(durationSeconds+FilmMarginSeconds) < *s.FilmSeconds {
		return false
	}
	return true
}

// Repair relit auprès de l'API les matchs touchés et réécrit ce qui change. Les matchs sont traités un à un ;
// l'échec de l'un n'arrête pas les autres. L'écriture d'un match est UN burst du writer partagé.
func Repair(ctx context.Context, acc Access, o RepairOptions, fetch FetchFunc) (RepairReport, error) {
	var rep RepairReport
	suspects, err := suspectsToRepair(ctx, acc, o)
	if err != nil {
		return rep, err
	}
	for _, s := range suspects {
		if err := ctx.Err(); err != nil {
			return rep, err
		}
		line := repairOne(ctx, acc, o, fetch, s)
		if line.Issue == IssueWritten {
			rep.Written++
		}
		rep.Lines = append(rep.Lines, line)
	}
	sort.Slice(rep.Lines, func(i, j int) bool { return rep.Lines[i].MatchID < rep.Lines[j].MatchID })
	return rep, nil
}

// suspectsToRepair rend les matchs à traiter : ceux de MatchIDs (mesurés, désignés ou non), sinon la liste mesurée.
func suspectsToRepair(ctx context.Context, acc Access, o RepairOptions) ([]Suspect, error) {
	all, err := ListSuspects(ctx, acc, o)
	if err != nil {
		return nil, err
	}
	if len(o.MatchIDs) == 0 {
		return all, nil
	}
	byID := make(map[string]Suspect, len(all))
	for _, s := range all {
		byID[s.MatchID] = s
	}
	out := make([]Suspect, 0, len(o.MatchIDs))
	for _, id := range o.MatchIDs {
		s, ok := byID[id]
		if !ok {
			s = Suspect{MatchID: id} // demandé hors de la liste : aucune mesure ne le désigne, la relecture suffit
		}
		out = append(out, s)
	}
	return out, nil
}

// repairOne relit et réécrit UN match.
func repairOne(ctx context.Context, acc Access, o RepairOptions, fetch FetchFunc, s Suspect) RepairLine {
	line := RepairLine{Suspect: s}
	r, err := fetch(ctx, s.MatchID)
	if err != nil {
		slog.WarnContext(ctx, "reprise des durées : relecture de l'API en échec", "match_id", s.MatchID, "err", err)
		line.Issue = IssueFetchFailed
		return line
	}
	line.DurationAfter = r.DurationSeconds
	if r.DurationSeconds == nil {
		line.Issue = IssueAPINoDuration
		return line
	}
	if !s.coherent(*r.DurationSeconds) {
		slog.WarnContext(ctx, "reprise des durées : la durée relue reste plus courte que le jeu, rien n'est écrit",
			"match_id", s.MatchID, "duree_relue", *r.DurationSeconds, "duree_rangee", s.DurationSeconds)
		line.Issue = IssueIncoherent
		return line
	}
	films := readFilms(ctx, Options{TitleSlug: o.TitleSlug, ArtifactPath: o.ArtifactPath, DryRun: o.DryRun}, []string{s.MatchID}, &Report{})
	open := acc.Write
	if o.DryRun {
		open = acc.Read
	}
	db, release, err := open(ctx)
	if err != nil {
		slog.WarnContext(ctx, "reprise des durées : segment de la base indisponible", "match_id", s.MatchID, "err", err)
		line.Issue = IssueWriteFailed
		return line
	}
	defer release()
	plan, found, err := planRepair(ctx, db, o.TitleSlug, s.MatchID, r, films[s.MatchID])
	switch {
	case err != nil:
		slog.WarnContext(ctx, "reprise des durées : lecture du match en échec", "match_id", s.MatchID, "err", err)
		line.Issue = IssueWriteFailed
		return line
	case !found:
		line.Issue = IssueMissing
		return line
	}
	line.PlayersChanged = len(plan.TimePlayed)
	if plan.Unchanged() {
		line.Issue = IssueUnchanged
		return line
	}
	if o.DryRun {
		line.Issue = IssueWouldWrite
		return line
	}
	if _, failed := PersistMarked(ctx, db, o.TitleSlug, o.Suivi, []Plan{plan}); len(failed) > 0 {
		line.Issue = IssueWriteFailed
		return line
	}
	line.Issue = IssueWritten
	return line
}

// planRepair lit l'état rangé d'un match et rend ce que la relecture y change.
func planRepair(ctx context.Context, q queryer, titleSlug, matchID string, r Reread, f Film) (Plan, bool, error) {
	state, err := loadMatches(ctx, q, []string{matchID})
	if err != nil {
		return Plan{}, false, err
	}
	m, ok := state[matchID]
	if !ok {
		return Plan{}, false, nil
	}
	p := ResolveReread(*m, f, r)
	logResolution(ctx, titleSlug, matchID, p.Kickoff)
	return p, true, nil
}

// ResolveReread décide ce que le match doit porter d'après ce que l'API en dit aujourd'hui (r) et ce que son
// rejeu dit de son coup d'envoi (f). Fonction pure. La durée rangée devient celle de l'API ; le temps de jeu
// de chaque joueur part de la valeur de l'API quand elle existe (la valeur rangée a été écrêtée), puis passe par
// [Resolve] sur la fenêtre que cette durée donne. Le plan rend la différence avec l'état rangé.
func ResolveReread(m Match, f Film, r Reread) Plan {
	fresh := m
	fresh.DurationSeconds = r.DurationSeconds
	fresh.Participants = make([]Participant, len(m.Participants))
	for i, p := range m.Participants {
		if v, ok := r.TimePlayed[p.XUID]; ok {
			p.TimePlayed = &v
		}
		fresh.Participants[i] = p
	}
	p := Resolve(fresh, f)
	after := make(map[string]int, len(m.Participants))
	for _, part := range fresh.Participants {
		if part.TimePlayed != nil {
			after[part.XUID] = *part.TimePlayed
		}
	}
	for _, c := range p.TimePlayed {
		after[c.XUID] = c.After
	}
	p.TimePlayed = nil
	for _, part := range m.Participants {
		v, ok := after[part.XUID]
		if !ok || (part.TimePlayed != nil && *part.TimePlayed == v) {
			continue
		}
		p.TimePlayed = append(p.TimePlayed, TimePlayedChange{XUID: part.XUID, Before: part.TimePlayed, After: v})
	}
	if r.DurationSeconds != nil && !sameInt(r.DurationSeconds, m.DurationSeconds) {
		p.Duration = &persist.MatchDuration{DurationSeconds: *r.DurationSeconds, EndTime: r.EndTime}
		for _, part := range m.Participants {
			if timeline.HumanXUID(part.XUID) {
				p.DurationPlayers = append(p.DurationPlayers, part.XUID)
			}
		}
	}
	return p
}

func sameInt(a, b *int) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}
