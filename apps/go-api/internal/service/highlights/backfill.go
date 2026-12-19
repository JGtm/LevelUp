package highlights

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"slices"
	"time"

	detector "levelup/go-api/internal/analysis/highlights"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/replayartifact"
)

// backfill.go — LE RATTRAPAGE : lister le dossier des rejeux et refaire, UN ARTEFACT À LA FOIS, les fichiers
// de temps forts qui manquent, qui datent d'une autre révision du détecteur, ou qui sont plus anciens que
// leur artefact.
//
// UN DOCUMENT À LA FOIS, ET C'EST LA BORNE DE MÉMOIRE : un artefact lu pèse de 5 à 60 Mo décompressé ; le
// lire, détecter, écrire et le lâcher avant de passer au suivant garde l'empreinte à celle d'un seul match.
// Aucun lot, aucun travailleur en parallèle. Reprise sans état : un arrêt en cours ne perd rien, les fichiers
// déjà à la bonne révision sont sautés au passage suivant.
//
// Du plus récent au plus ancien, pour servir d'abord les matchs que l'on regarde.

// progressEvery : le rattrapage journalise son avancement tous les N fichiers calculés.
const progressEvery = 250

// headBytes : de quoi lire le début d'un fichier de temps forts (forme et révision précèdent les joueurs).
const headBytes = 256

// Backfill rattrape tout le dossier des rejeux du titre. Il rend la main, avec le bilan déjà établi, dès que
// `ctx` est annulé ; un artefact illisible est compté, journalisé et sauté.
func (s *Service) Backfill(ctx context.Context) (port.HighlightsBackfillReport, error) {
	var rep port.HighlightsBackfillReport
	if err := s.supported(); err != nil {
		return rep, err
	}
	start := time.Now()
	dir := s.paths.ReplayArtifactsDir(s.titleSlug)
	entries, err := replayartifact.List(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return rep, nil // titre sans rejeu construit : rien à rattraper
	}
	if err != nil {
		slog.ErrorContext(ctx, "temps forts : dossier des rejeux illisible", "title_slug", s.titleSlug, "dir", dir, "err", err)
		return rep, err
	}
	rep.Listed = len(entries)
	slog.InfoContext(ctx, "temps forts : rattrapage commencé", "title_slug", s.titleSlug, "artefacts", rep.Listed,
		"revision", detector.Revision)
	for _, e := range newestFirst(entries) {
		if !s.waitTurn(ctx) {
			break
		}
		s.backfillOne(ctx, e, &rep)
	}
	rep.Duration = time.Since(start)
	slog.InfoContext(ctx, "temps forts : rattrapage terminé", "title_slug", s.titleSlug, "artefacts", rep.Listed,
		"calcules", rep.Computed, "a_jour", rep.Fresh, "echecs", rep.Failed, "interrompu", ctx.Err() != nil,
		"duree_ms", rep.Duration.Milliseconds())
	return rep, ctx.Err()
}

// backfillOne rattrape UN artefact : saute un fichier à jour, refait les autres.
func (s *Service) backfillOne(ctx context.Context, e replayartifact.Entry, rep *port.HighlightsBackfillReport) {
	artifact := s.paths.ReplayArtifactPath(s.titleSlug, e.Short)
	if s.isFresh(ctx, artifact, s.paths.HighlightsPath(s.titleSlug, e.Short)) {
		rep.Fresh++
		return
	}
	if err := s.Compute(ctx, e.Short); err != nil {
		rep.Failed++
		slog.WarnContext(ctx, "temps forts : calcul impossible, artefact sauté", "title_slug", s.titleSlug,
			"match_id", e.Short, "err", err)
		return
	}
	rep.Computed++
	if rep.Computed%progressEvery == 0 {
		slog.InfoContext(ctx, "temps forts : rattrapage en cours", "title_slug", s.titleSlug, "calcules", rep.Computed,
			"restants_au_plus", rep.Listed-rep.Computed-rep.Fresh-rep.Failed)
	}
}

// newestFirst ordonne les artefacts du plus récent au plus ancien (date du fichier ; un fichier dont la
// date n'est pas lisible passe en dernier).
func newestFirst(entries []replayartifact.Entry) []replayartifact.Entry {
	stamp := func(e replayartifact.Entry) time.Time {
		if info, err := e.Entry.Info(); err == nil {
			return info.ModTime()
		}
		return time.Time{}
	}
	out := slices.Clone(entries)
	slices.SortStableFunc(out, func(a, b replayartifact.Entry) int { return stamp(b).Compare(stamp(a)) })
	return out
}

// isFresh dit si le fichier de temps forts existe, porte la forme et la révision courantes, et n'est pas plus
// ancien que son artefact. Un fichier absent, illisible ou d'une autre révision se refait.
func (s *Service) isFresh(ctx context.Context, artifactPath, highlightsPath string) bool {
	hl, err := replayartifact.Locate(highlightsPath)
	if err != nil {
		return false
	}
	art, err := replayartifact.Locate(artifactPath)
	if err != nil || hl.Info.ModTime().Before(art.Info.ModTime()) {
		return false
	}
	schema, revision, ok := readHeader(highlightsPath)
	if !ok {
		slog.DebugContext(ctx, "temps forts : en-tête illisible, le fichier sera refait", "path", highlightsPath)
		return false
	}
	return schema == FileSchemaVersion && revision == detector.Revision
}

// readHeader lit la forme et la révision au début du fichier : `schema_version` et `detector_revision` sont
// ses deux premières clés, avant les joueurs.
func readHeader(path string) (schema, revision int, ok bool) {
	head, err := replayartifact.ReadHead(path, headBytes)
	if err != nil {
		return 0, 0, false
	}
	dec := json.NewDecoder(bytes.NewReader(head))
	if tok, err := dec.Token(); err != nil || tok != json.Delim('{') {
		return 0, 0, false
	}
	got := map[string]int{}
	for len(got) < 2 && dec.More() {
		key, err := dec.Token()
		if err != nil {
			return 0, 0, false
		}
		val, err := dec.Token()
		if err != nil {
			return 0, 0, false
		}
		if n, isNumber := val.(float64); isNumber {
			if name, isName := key.(string); isName {
				got[name] = int(n)
			}
		}
	}
	schema, hasSchema := got["schema_version"]
	revision, hasRevision := got["detector_revision"]
	return schema, revision, hasSchema && hasRevision
}

// waitTurn attend qu'un travail lourd soit permis (pas de partie en cours). Faux quand ctx est annulé en
// attendant. La cause d'attente est journalisée une fois par attente.
func (s *Service) waitTurn(ctx context.Context) bool {
	announced := false
	for {
		if ctx.Err() != nil {
			return false
		}
		if s.heavyAllowed == nil || s.heavyAllowed() {
			return true
		}
		if !announced {
			announced = true
			slog.InfoContext(ctx, "temps forts : rattrapage différé jusqu'à la fin de la partie", "title_slug", s.titleSlug)
		}
		select {
		case <-ctx.Done():
			return false
		case <-time.After(s.pollEvery):
		}
	}
}
