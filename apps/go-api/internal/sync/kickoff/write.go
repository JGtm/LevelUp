package kickoff

// write.go — préparer (lire et résoudre) puis écrire les plans d'un lot de matchs, et observer
// chaque résolution (journal et compteurs : l'issue de l'estimation n'est rangée nulle part).

import (
	"context"
	"database/sql"
	"log/slog"
	"sort"

	"levelup/go-api/internal/analysis/timeline"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/observability"
	"levelup/go-api/internal/persist"
)

// Compteurs expvar (ADR 0009), par titre. Ils comptent des coups d'envoi RÉSOLUS ET RANGÉS : un plan
// qui change quelque chose et que le persisteur a écrit (publication d'un rejeu, rattrapage), ou une
// résolution à l'insertion d'un match, synchronisation ou import ([Observe] la porte sur le lot, le persister
// partagé la compte par [CountInserted] quand il insère réellement la ligne du registre : une insertion qui
// échoue, ou un match déjà présent, n'est pas comptée ; un lot relu du journal après un arrêt l'est).
// Une simulation, ou un rattrapage qui retrouve ce que la base porte déjà, ne les touche pas.
const (
	// prefixeSource + source + "_total" : coups d'envoi résolus et rangés (plan écrit, ou résolution à
	// l'insertion d'un match), par source retenue.
	prefixeSource = "kickoff_source_"
	// prefixeEstimation + issue + "_total" : issues de l'estimation des coups d'envoi résolus et rangés.
	prefixeEstimation = "kickoff_estimation_"
	// CompteurRejeuHorsBornes : coups d'envoi résolus et rangés dont le rejeu publiait une valeur hors de la
	// fenêtre du match (refusée, source suivante).
	CompteurRejeuHorsBornes = "kickoff_film_hors_bornes_total"
	// CompteurEcrits : matchs dont le coup d'envoi ou un temps de jeu a été réécrit.
	CompteurEcrits = "kickoff_matchs_ecrits_total"
	// CompteurEchecs : matchs dont l'écriture a échoué (retentés au passage suivant).
	CompteurEchecs = "kickoff_matchs_echecs_total"
	// CompteurArtefactsIllisibles : rejeux présents mais illisibles (rien de neuf n'en est tiré).
	CompteurArtefactsIllisibles = "kickoff_artefacts_illisibles_total"
	// CompteurAbsentsDuRegistre : rejeux ou matchs du lot sans ligne au registre (rien n'est créé).
	CompteurAbsentsDuRegistre = "kickoff_absents_du_registre_total"
)

// sourceLabel nomme une source dans un compteur (la source inconnue est vide).
func sourceLabel(s timeline.KickoffSource) string {
	if s == timeline.KickoffSourceUnknown {
		return "inconnue"
	}
	return string(s)
}

// Observe journalise le coup d'envoi résolu d'un match qui va être inséré (synchronisation, import) :
// la source retenue, l'issue de l'estimation quand elle a été jouée (une seule arrivée, arrivées dispersées,
// rejet) et le refus d'un coup d'envoi du rejeu hors de la fenêtre du match. Rend ce que le lot doit porter
// (persist.MatchBatch.Kickoff) pour être compté à l'insertion du registre. Ne compte rien.
func Observe(ctx context.Context, titleSlug, matchID string, k timeline.Kickoff) *domain.KickoffObservation {
	logResolution(ctx, titleSlug, matchID, k)
	return &domain.KickoffObservation{
		Source:          string(k.Source),
		Estimate:        string(k.Estimate),
		FilmOutOfBounds: k.FilmOutOfBounds,
	}
}

// CountInserted compte le coup d'envoi d'un match dont le registre vient d'être inséré.
func CountInserted(titleSlug string, o domain.KickoffObservation) {
	countKickoff(titleSlug, timeline.Kickoff{
		Source:          timeline.KickoffSource(o.Source),
		Estimate:        timeline.T0Quality(o.Estimate),
		FilmOutOfBounds: o.FilmOutOfBounds,
	})
}

// InstallCounters branche CountInserted sur le persister partagé (persist.OnMatchInserted). Appelé une
// fois au boot du serveur.
func InstallCounters() {
	persist.OnMatchInserted = func(_ context.Context, titleSlug, _ string, k domain.KickoffObservation) {
		CountInserted(titleSlug, k)
	}
}

// countKickoff compte un coup d'envoi résolu et rangé : après l'écriture d'un plan ([Persist]), ou à
// l'insertion d'un match ([CountInserted] ; cf. les compteurs ci-dessus).
func countKickoff(titleSlug string, k timeline.Kickoff) {
	observability.IncCounterT(titleSlug, prefixeSource+sourceLabel(k.Source)+"_total")
	if k.Estimate != "" {
		observability.IncCounterT(titleSlug, prefixeEstimation+string(k.Estimate)+"_total")
	}
	if k.FilmOutOfBounds {
		observability.IncCounterT(titleSlug, CompteurRejeuHorsBornes)
	}
}

// logResolution journalise une résolution, écrite ou non ; un coup d'envoi du rejeu hors de la
// fenêtre du match se dit en avertissement.
func logResolution(ctx context.Context, titleSlug, matchID string, k timeline.Kickoff) {
	if k.FilmOutOfBounds {
		slog.WarnContext(ctx, "coup d'envoi : le rejeu publie une valeur hors de la fenêtre du match, refusée",
			"titleSlug", titleSlug, "match_id", matchID, "source_retenue", sourceLabel(k.Source))
	}
	slog.DebugContext(ctx, "coup d'envoi résolu", "titleSlug", titleSlug, "match_id", matchID,
		"source", sourceLabel(k.Source), "estimation", string(k.Estimate), "decalage_ms", k.OffsetMs)
}

// Prepare lit l'état rangé des matchs de films et résout leur coup d'envoi. films associe à chaque
// match ce que son rejeu dit. Un match absent du registre est rendu dans missing, sans plan.
func Prepare(ctx context.Context, db *sql.DB, titleSlug string, films map[string]Film) (plans []Plan, missing []string, err error) {
	ids := make([]string, 0, len(films))
	for id := range films {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return prepareIDs(ctx, db, titleSlug, ids, films)
}

// prepareIDs résout les matchs ids, dans cet ordre.
func prepareIDs(ctx context.Context, q queryer, titleSlug string, ids []string, films map[string]Film) ([]Plan, []string, error) {
	state, err := loadMatches(ctx, q, ids)
	if err != nil {
		return nil, nil, err
	}
	plans := make([]Plan, 0, len(ids))
	var missing []string
	for _, id := range ids {
		m, ok := state[id]
		if !ok {
			missing = append(missing, id)
			continue
		}
		p := Resolve(*m, films[id])
		logResolution(ctx, titleSlug, id, p.Kickoff)
		plans = append(plans, p)
	}
	return plans, missing, nil
}

// Persist écrit les plans qui changent quelque chose, un match par transaction, sur db (qui porte
// le writer partagé). Rend le nombre de matchs écrits et les matchs en échec ; chaque échec est
// journalisé et compté, les autres matchs ne sont pas retenus. Ne pose aucune marque : le rattrapage de révision
// l'emploie au démarrage du serveur, où la révision des notes qui le suit rejoue tous les joueurs ; hors de ce
// cas, l'appelant écrit par [PersistMarked].
func Persist(ctx context.Context, db *sql.DB, titleSlug string, plans []Plan) (written int, failed []string) {
	return persistPlans(ctx, db, titleSlug, plans, nil)
}

// PersistMarked écrit comme [Persist] et pose, dans la transaction de chaque match, la marque « notes à
// rejouer » des joueurs dont le temps de jeu change assez pour se voir ([Plan.ReplayMarks]) : la publication
// d'un rejeu, la reprise des durées et la commande `levelup backfill-kickoff` ([Options.MarkReplay]) l'emploient,
// leurs notes ne se rejouent pas d'elles-mêmes.
func PersistMarked(ctx context.Context, db *sql.DB, titleSlug string, suivi Suivi, plans []Plan) (written int, failed []string) {
	return persistPlans(ctx, db, titleSlug, plans, func(p Plan) []string { return p.ReplayMarks(suivi) })
}

// persistPlans écrit les plans ; marks (nil : aucune marque) rend les joueurs à marquer pour un plan.
func persistPlans(ctx context.Context, db *sql.DB, titleSlug string, plans []Plan, marks func(Plan) []string) (written int, failed []string) {
	p := persist.NewKickoffPersister(db)
	for _, plan := range plans {
		if plan.Unchanged() {
			continue
		}
		w := plan.Write()
		if marks != nil {
			w.ReplayMarks = marks(plan)
		}
		if err := p.WriteMatch(ctx, w); err != nil {
			slog.WarnContext(ctx, "coup d'envoi : écriture du match échouée, retentée au passage suivant",
				"titleSlug", titleSlug, "match_id", plan.MatchID, "err", err)
			failed = append(failed, plan.MatchID)
			continue
		}
		countKickoff(titleSlug, plan.Kickoff)
		written++
	}
	observability.AddIntT(titleSlug, CompteurEcrits, int64(written))
	observability.AddIntT(titleSlug, CompteurEchecs, int64(len(failed)))
	return written, failed
}
