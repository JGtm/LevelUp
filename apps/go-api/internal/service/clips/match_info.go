package clips

// match_info.go — ce qui nomme le match d'un clip et situe son moment : la carte, le mode, la date du match et l'instant du
// moment sur l'horloge du match. Le serveur les range avec la demande quand il les connaît ; ceux d'une demande plus
// ancienne, ou que le registre n'avait pas encore, se retrouvent à la lecture de l'état : au plus [infoMatchReads]
// matchs et [infoJobsMax] clips par relevé, chaque clip une seule fois par processus (une lecture en échec ne se refait
// pas : la ligne s'affiche sans carte).

import (
	"context"
	"log/slog"
	"time"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/i18n"
)

const (
	// infoMatchReads borne les lectures du registre d'un relevé : un match se lit une fois pour tous ses clips.
	infoMatchReads = 5
	// infoJobsMax borne les moments relus aux temps forts d'un relevé.
	infoJobsMax = 25
)

// MatchInfo : ce que le registre dit du match d'un clip, un libellé par langue (choisi à la lecture de l'état).
type MatchInfo struct {
	MapNames, ModeNames i18n.Text
	// PlayedAt : la fin du match (UTC) ; zéro quand le registre ne la porte pas.
	PlayedAt time.Time
}

// infoWork : un clip dont il manque la carte, l'instant du match, ou les deux, et ce qu'il faut lire pour lui.
type infoWork struct {
	job                    domain.ClipJob
	needLabels, needMoment bool
}

// infoFound : ce que la lecture a retrouvé pour un clip.
type infoFound struct {
	id    string
	info  *MatchInfo
	start *int64
}

// matchRead : le résultat de la lecture d'un match, partagé par ses clips ; ok faux : illisible.
type matchRead struct {
	info MatchInfo
	ok   bool
}

// fillMissingInfo retrouve ce qui manque aux clips de la file et des terminés, hors du verrou, puis le range et le
// persiste. Sans dépendance branchée, ne fait rien.
func (s *Service) fillMissingInfo(ctx context.Context) {
	work := s.pickInfoWork()
	if len(work) == 0 {
		return
	}
	reads := map[string]matchRead{}
	found := make([]infoFound, 0, len(work))
	for _, w := range work {
		f := infoFound{id: w.job.ID}
		if w.needLabels {
			if r := s.readMatch(ctx, reads, w.job); r.ok {
				info := r.info
				f.info = &info
			}
		}
		if w.needMoment {
			f.start = s.readMomentClock(ctx, w.job)
		}
		found = append(found, f)
	}
	s.storeInfo(ctx, found)
}

// pickInfoWork choisit les clips à compléter et les marque tentés. Un clip dont la carte manque et dont le match fait
// dépasser [infoMatchReads] matchs, ou au-delà de [infoJobsMax] clips, attend le relevé suivant.
func (s *Service) pickInfoWork() []infoWork {
	s.mu.Lock()
	defer s.mu.Unlock()
	var work []infoWork
	matches := map[string]bool{}
	for _, j := range append(append([]*job(nil), s.jobs...), s.done...) {
		if len(work) == infoJobsMax {
			break
		}
		labels, moment := j.infoNeeds(s.deps)
		if labels && !admitMatch(matches, matchKey(j.ClipJob)) {
			labels = false
		}
		if !labels && !moment {
			continue
		}
		j.labelsTried, j.momentTried = j.labelsTried || labels, j.momentTried || moment
		work = append(work, infoWork{job: j.ClipJob, needLabels: labels, needMoment: moment})
	}
	return work
}

// infoNeeds dit ce qui manque au clip et que le serveur sait lire : sa carte, son instant sur l'horloge du match. Ce qui a
// déjà été cherché dans ce processus ne se cherche plus.
func (j *job) infoNeeds(deps Deps) (labels, moment bool) {
	labels = deps.MatchInfo != nil && j.MapNames.Empty() && !j.labelsTried
	moment = deps.ResolveMoment != nil && j.StartMatchMs == nil && !j.momentTried
	return labels, moment
}

// admitMatch compte un match parmi ceux que ce relevé lira ; faux quand [infoMatchReads] matchs sont déjà pris.
func admitMatch(matches map[string]bool, key string) bool {
	if matches[key] {
		return true
	}
	if len(matches) >= infoMatchReads {
		return false
	}
	matches[key] = true
	return true
}

// matchKey : l'identité d'un match, titre compris, pour ne le lire qu'une fois.
func matchKey(cj domain.ClipJob) string { return cj.TitleSlug + "|" + cj.MatchID }

// readMatch lit le match d'un clip au registre, une fois par match et par relevé ; une panne se journalise.
func (s *Service) readMatch(ctx context.Context, reads map[string]matchRead, cj domain.ClipJob) matchRead {
	key := matchKey(cj)
	if r, done := reads[key]; done {
		return r
	}
	info, err := s.deps.MatchInfo(ctx, cj.TitleSlug, cj.MatchID)
	r := matchRead{info: info, ok: err == nil && (!info.MapNames.Empty() || !info.ModeNames.Empty())}
	if err != nil {
		slog.WarnContext(ctx, "clips: carte et mode du match illisibles pour la page des tâches",
			"title_slug", cj.TitleSlug, "match_id", cj.MatchID, "err", err)
	}
	reads[key] = r
	return r
}

// readMomentClock retrouve l'instant du moment sur l'horloge du match depuis les temps forts ; nil quand il n'est pas lu
// ou que le moment n'y est plus.
func (s *Service) readMomentClock(ctx context.Context, cj domain.ClipJob) *int64 {
	m, err := s.deps.ResolveMoment(ctx, cj.TitleSlug, cj.PlayerSlug, cj.MatchID, cj.MomentID)
	if err != nil {
		slog.InfoContext(ctx, "clips: instant du moment sur l'horloge du match introuvable",
			"id", cj.ID, "match_id", cj.MatchID, "moment_id", cj.MomentID, "err", err)
		return nil
	}
	return m.StartMatchMs
}

// storeInfo range ce que la lecture a retrouvé sur les clips qui l'attendent et réécrit le fichier si quelque chose a changé.
func (s *Service) storeInfo(ctx context.Context, found []infoFound) {
	s.mu.Lock()
	defer s.mu.Unlock()
	changed := false
	for _, f := range found {
		j, _ := s.findLocked(f.id)
		if j == nil {
			continue
		}
		if f.info != nil && j.MapNames.Empty() {
			j.MapNames, j.ModeNames = f.info.MapNames.Clone(), f.info.ModeNames.Clone()
			if !f.info.PlayedAt.IsZero() {
				played := f.info.PlayedAt
				j.PlayedAt = &played
			}
			changed = true
		}
		if f.start != nil && j.StartMatchMs == nil {
			start := *f.start
			j.StartMatchMs = &start
			changed = true
		}
	}
	if changed {
		s.persistLocked(ctx)
	}
}
