package replayregen

import (
	"errors"
	"testing"
	"time"

	"levelup/go-api/internal/domain"
)

// La fenêtre : moins de cinq minutes après la fin du match, un film introuvable est « pas encore prêt » (réessayable,
// aucun marqueur) ; à cinq minutes pile, passé ce délai ou sans heure de fin connue, le verdict est définitif.
func TestFilmGoneVerdict_Fenetre(t *testing.T) {
	now := time.Date(2026, 11, 18, 12, 0, 0, 0, time.UTC)
	cause := errors.New("404")
	for _, c := range []struct {
		nom     string
		fini    time.Duration // 0 = heure de fin inconnue
		pasPret bool
	}{
		{"fini depuis 2 minutes", 2 * time.Minute, true},
		{"fini depuis 4 min 59", 4*time.Minute + 59*time.Second, true},
		{"fini depuis 5 minutes pile", FilmPublishWindow, false},
		{"fini depuis 2 heures", 2 * time.Hour, false},
		{"heure de fin inconnue", 0, false},
		{"fin dans le futur (horloge décalée)", -time.Minute, true},
	} {
		t.Run(c.nom, func(t *testing.T) {
			var d domain.ReplayGenerationDemand
			if c.fini != 0 {
				d.MatchEndedAt = now.Add(-c.fini)
			}
			for _, cause := range []error{nil, cause} {
				err, mark := FilmGoneVerdict(d, now, cause)
				if c.pasPret {
					if !errors.Is(err, domain.ErrReplayFilmNotReady) || errors.Is(err, domain.ErrReplayFilmGone) || mark {
						t.Fatalf("err = %v, marqueur = %v, attendu ErrReplayFilmNotReady sans marqueur", err, mark)
					}
				} else if !errors.Is(err, domain.ErrReplayFilmGone) || errors.Is(err, domain.ErrReplayFilmNotReady) || !mark {
					t.Fatalf("err = %v, marqueur = %v, attendu ErrReplayFilmGone avec marqueur", err, mark)
				}
				if cause != nil && !errors.Is(err, cause) {
					t.Fatalf("le verdict doit envelopper la cause : %v", err)
				}
			}
		})
	}
}
