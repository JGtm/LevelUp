package highlights

import (
	"context"
	"errors"
	"log/slog"
	"sort"

	"levelup/go-api/internal/games"
	"levelup/go-api/internal/port"

	"github.com/JGtm/halo-infinite-film-decoder/replay"
)

// set.go — LES SERVICES DE TOUS LES TITRES QUI PRODUISENT DES TEMPS FORTS, derrière deux entrées : le calcul
// d'un artefact qui vient d'être rangé, et le rattrapage de départ.

// Set range un service par titre.
type Set struct {
	byTitle map[string]*Service
}

// NewSet construit l'ensemble des services, par slug de titre.
func NewSet(byTitle map[string]*Service) *Set { return &Set{byTitle: byTitle} }

// Reader rend le lecteur de temps forts du titre, ou nil quand le titre n'en produit pas (le nil est un vrai
// nil d'interface : un service qui le reçoit rend games.ErrCapabilityNotSupported).
func (s *Set) Reader(titleSlug string) port.HighlightsReader {
	svc, ok := s.byTitle[titleSlug]
	if !ok {
		return nil
	}
	return svc
}

// Project écrit le fichier de temps forts d'un artefact qui vient d'être rangé, depuis son document déjà lu.
// Un titre sans service, ou sans la capacité, est une absence voulue : rien n'est écrit, rien n'est signalé
// en erreur. Toute autre panne est journalisée et rendue : l'appelant n'en fait jamais échouer un rangement.
func (s *Set) Project(ctx context.Context, titleSlug, matchID string, doc *replay.ReplayDocument) error {
	svc, ok := s.byTitle[titleSlug]
	if !ok {
		return nil
	}
	err := svc.ComputeFromDocument(ctx, matchID, doc)
	if err != nil && !errors.Is(err, games.ErrCapabilityNotSupported) {
		slog.WarnContext(ctx, "temps forts : calcul impossible après le rangement du rejeu",
			"title_slug", titleSlug, "match_id", matchID, "err", err)
		return err
	}
	return nil
}

// Backfill rattrape, titre par titre (ordre alphabétique des slugs), le dossier des rejeux. Il rend la main
// quand `ctx` est annulé ; la panne d'un titre n'arrête pas les suivants.
func (s *Set) Backfill(ctx context.Context) {
	slugs := make([]string, 0, len(s.byTitle))
	for slug := range s.byTitle {
		slugs = append(slugs, slug)
	}
	sort.Strings(slugs)
	for _, slug := range slugs {
		if ctx.Err() != nil {
			return
		}
		if _, err := s.byTitle[slug].Backfill(ctx); err != nil && ctx.Err() == nil &&
			!errors.Is(err, games.ErrCapabilityNotSupported) {
			slog.ErrorContext(ctx, "temps forts : rattrapage en échec", "title_slug", slug, "err", err)
		}
	}
}
