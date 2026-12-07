package replayregen

// film_gone.go — la règle « film pas encore publié » : un film introuvable chez l'éditeur est-il expiré pour de bon,
// ou seulement pas encore publié ? Le câblage de la génération à la demande n'assemble que les entrées de cette règle.

import (
	"fmt"
	"time"

	"levelup/go-api/internal/domain"
)

// FilmPublishWindow : le délai après la fin d'un match pendant lequel un film introuvable chez l'éditeur (404, 410 ou
// manifeste sans morceau) n'est PAS tenu pour expiré. L'éditeur publie le film après la fin du match ; ce que son
// service répond juste avant (404) ne se distingue pas de sa réponse pour un film expiré, et seul le délai les sépare.
// Dans ce délai la demande échoue en « film pas encore prêt » (réessayable) et le bit « film absent » n'est pas posé ;
// passé ce délai, un film introuvable est perdu pour de bon. Un manifeste publié sans morceau de temps forts n'a pas
// besoin du délai : finalise.ErrFilmNonFinalise le reconnaît. Seule la génération à la demande applique ce délai ;
// l'heure de fin vient de la demande (domain.ReplayGenerationDemand.MatchEndedAt), zéro = inconnue = aucun délai.
const FilmPublishWindow = 5 * time.Minute

// FilmGoneVerdict juge un film introuvable pour la demande d, à l'instant now. cause est l'erreur de l'éditeur (nil
// pour un manifeste vide). Pour un match fini depuis moins de [FilmPublishWindow] : domain.ErrReplayFilmNotReady
// (réessayable) et markAbsent faux. Sinon : domain.ErrReplayFilmGone et markAbsent vrai, l'appelant pose alors le
// marqueur « film absent ». Le verdict enveloppe cause quand elle existe.
func FilmGoneVerdict(d domain.ReplayGenerationDemand, now time.Time, cause error) (verdict error, markAbsent bool) {
	sentinel, mark := domain.ErrReplayFilmGone, true
	if justEnded(d, now) {
		sentinel, mark = domain.ErrReplayFilmNotReady, false
	}
	if cause != nil {
		return fmt.Errorf("%w: %w", sentinel, cause), mark
	}
	return sentinel, mark
}

// justEnded dit si le match de d a fini il y a moins de [FilmPublishWindow] ; faux quand son heure de fin est inconnue.
func justEnded(d domain.ReplayGenerationDemand, now time.Time) bool {
	if d.MatchEndedAt.IsZero() {
		return false
	}
	return now.Sub(d.MatchEndedAt) < FilmPublishWindow
}
