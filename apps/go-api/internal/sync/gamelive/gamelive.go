// Package gamelive : la vérification rapide des nouveaux matchs pendant que le jeu tourne sur le poste.
//
// Tant que le jeu est lancé ([GameState.Running], la détection du jeu du serveur de bureau), la
// boucle lit l'historique récent du joueur du poste toutes les [Interval] et, quand un match
// qu'elle n'avait pas vu apparaît, lance la synchronisation de ce joueur par le chemin ordinaire
// ([Syncer], le déclencheur du watcher). Le match arrive ainsi dans l'application 30 à 60 secondes
// après sa fin, le délai de l'API Halo.
//
// Ce que la boucle ne fait pas : elle ne touche pas au suivi de présence Xbox (aucune lecture de
// présence, aucun jeton RTA) ; elle ne couvre que les couples (joueur, titre) que lui donne
// [Targets] (le joueur du poste) ; elle ne se lance jamais seule hors d'un profil qui la câble.
//
// Cadence et exclusion :
//   - un seul tour à la fois, jamais d'empilement : un tour plus long que [Interval] retarde le
//     suivant, le tic arrivé pendant ce temps est jeté ;
//   - un appel léger par tour et par couple (joueur, titre), jamais de rafale : le client de
//     l'historique passe par le limiteur et la politique de reprise de l'API ;
//   - un tour saute le couple quand une synchronisation du même joueur est déjà en vol
//     ([Gate]), avant tout appel à l'API, et le compte ([MetricSkippedBusy]) ;
//   - après un échec de synchronisation, le couple attend [FailureCooldown] avant de réessayer.
//
// L'état d'une session (joueurs visés, matchs déjà vus) est jeté à la fermeture du jeu : le match
// joué avant le lancement du jeu et non encore synchronisé reste l'affaire de la synchronisation de
// fin de partie et du cycle périodique.
package gamelive

import (
	"context"
	"log/slog"
	"time"

	"levelup/go-api/internal/ctxkeys"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/observability"
	"levelup/go-api/internal/util/httpstatus"
)

const (
	// Interval : période des tours.
	Interval = 30 * time.Second
	// HistoryWindow : nombre de matchs lus à chaque tour (la même fenêtre que le suivi de présence).
	HistoryWindow = 25
	// FailureCooldown : délai avant de réessayer la synchronisation d'un couple (joueur, titre) qui a
	// échoué ; sans lui, un échec durable relancerait une synchronisation complète toutes les 30 s.
	FailureCooldown = 2 * time.Minute
)

// Compteurs expvar de la boucle (clés fixes, jamais par joueur).
const (
	// MetricTurns : tours faits pendant que le jeu tournait.
	MetricTurns = "game_live_check_turns_total"
	// MetricNewMatches : tours qui ont trouvé au moins un match neuf.
	MetricNewMatches = "game_live_check_new_matches_total"
	// MetricSkippedBusy : tours sautés parce qu'une synchronisation du même joueur était en cours.
	MetricSkippedBusy = "game_live_check_skipped_busy_total"
	// MetricSkippedCooldown : tours sautés pendant le délai qui suit un échec de synchronisation.
	MetricSkippedCooldown = "game_live_check_skipped_cooldown_total"
	// MetricRefusedNoProfile : tours refusés faute de profil suivi (ADR 0035).
	MetricRefusedNoProfile = "game_live_check_refused_no_profile_total"
	// MetricRateLimited : lectures de l'historique refusées par un 429, reprises au tour suivant.
	MetricRateLimited = "game_live_check_429_total"
	// MetricErrors : lectures de l'historique ou synchronisations échouées.
	MetricErrors = "game_live_check_errors_total"
)

// Target est un couple (joueur, titre) à vérifier.
type Target struct {
	XUID      string
	Gamertag  string
	TitleSlug string
}

// GameState dit si le jeu tourne (satisfait par *gameproc.Mode).
type GameState interface {
	Running() bool
}

// History lit les derniers identifiants de match d'un joueur (satisfait par *watcher.HaloMatchFetcher).
// Le titre est porté par le contexte (ctxkeys.WithTitleSlug).
type History interface {
	FetchRecentMatchIDs(ctx context.Context, xuid string, count int) ([]string, error)
}

// Syncer synchronise un joueur (satisfait par *sync.Trigger). Le titre est porté par le contexte.
type Syncer interface {
	RunSync(ctx context.Context, gamertag, xuid string, matchIDs []string) error
}

// Gate est la déduplication des synchronisations d'un même joueur (satisfait par sync.SyncGate).
type Gate interface {
	IsInFlightT(titleSlug, gamertag string) bool
	TryClaimT(titleSlug, gamertag string) (release func(), ok bool)
}

// Selection est le choix du joueur du poste : les couples à vérifier, et si ce choix est encore provisoire.
type Selection struct {
	// Targets : les couples (joueur, titre) à vérifier.
	Targets []Target
	// Provisional : vrai quand plusieurs comptes étaient possibles et que rien ne dit encore lequel joue (le
	// choix est tombé sur le repli). La boucle résout alors de nouveau à chaque tour de la session, jusqu'à ce
	// que le choix cesse d'être provisoire.
	Provisional bool
	// Reason : pourquoi ce choix, pour le journal.
	Reason string
}

// Targets rend le choix du joueur du poste pour une session de jeu.
type Targets func(ctx context.Context) (Selection, error)

// Loop est la boucle de vérification rapide. Tous les champs sauf Ticks et Now sont obligatoires.
type Loop struct {
	Game    GameState
	Targets Targets
	History History
	Syncer  Syncer
	Gate    Gate
	// Tracked est la porte « profil suivi » (ADR 0035) : un couple refusé n'est ni lu ni synchronisé.
	Tracked domain.ProfileGate
	// Ticks : les tics des tours ; nil = un ticker de [Interval], arrêté avec Run.
	Ticks <-chan time.Time
	// Now : l'horloge du délai d'échec ; nil = time.Now.
	Now func() time.Time

	// afterTurn : crochet des tests, appelé quand un tour de Run est fini et son tic en trop jeté.
	afterTurn func()

	active bool
	// provisional : le choix du joueur de la session n'est pas confirmé ; il est résolu de nouveau à chaque tour.
	provisional bool
	// per : l'état de session de chaque couple ; nil hors session.
	per map[Target]*pairState
}

// pairState : ce que la session sait d'un couple (joueur, titre).
type pairState struct {
	seeded     bool
	known      map[string]bool
	retryAfter time.Time
}

// Run fait un tour à chaque tic jusqu'à l'annulation de ctx. Bloquant : à lancer dans une goroutine suivie.
func (l *Loop) Run(ctx context.Context) {
	ticks := l.Ticks
	if ticks == nil {
		ticker := time.NewTicker(Interval)
		defer ticker.Stop()
		ticks = ticker.C
	}
	slog.InfoContext(ctx, "game_live: vérification rapide armée", "intervalle", Interval)
	defer slog.InfoContext(ctx, "game_live: vérification rapide arrêtée")
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticks:
			l.Turn(ctx)
			// Un tic arrivé pendant un tour lent est jeté : pas d'empilement, le tour suivant
			// attend un tic entier.
			select {
			case <-ticks:
			default:
			}
			if l.afterTurn != nil {
				l.afterTurn()
			}
		}
	}
}

// Turn fait un tour : hors partie, il clôt la session éventuelle ; en partie, il vérifie chaque couple.
func (l *Loop) Turn(ctx context.Context) {
	if !l.Game.Running() {
		l.endSession(ctx)
		return
	}
	if !l.active {
		if !l.startSession(ctx) {
			return
		}
	} else if l.provisional {
		l.reselect(ctx)
	}
	observability.IncCounter(MetricTurns)
	for target, st := range l.per {
		if ctx.Err() != nil {
			return
		}
		l.checkPair(ctx, target, st)
	}
}

// startSession résout les joueurs visés ; rend faux (session non ouverte, nouvel essai au tour suivant)
// si la résolution échoue.
func (l *Loop) startSession(ctx context.Context) bool {
	sel, err := l.Targets(ctx)
	if err != nil {
		observability.IncCounter(MetricErrors)
		slog.WarnContext(ctx, "game_live: joueur du poste introuvable, nouvel essai au prochain tour", "err", err)
		return false
	}
	l.adopt(sel)
	l.active = true
	slog.InfoContext(ctx, "game_live: jeu lancé, vérification des nouveaux matchs",
		"couples", len(sel.Targets), "raison", sel.Reason)
	return true
}

// reselect résout de nouveau le joueur d'une session au choix provisoire : la présence du compte qui joue
// peut n'avoir basculé « en jeu » qu'après l'ouverture de la session. Un choix inchangé garde l'état de la
// session ; un choix différent la repart de zéro (base de l'historique relevée de nouveau pour le nouveau
// compte). Une résolution en échec garde le choix courant.
func (l *Loop) reselect(ctx context.Context) {
	sel, err := l.Targets(ctx)
	if err != nil {
		observability.IncCounter(MetricErrors)
		slog.WarnContext(ctx, "game_live: nouvelle résolution du joueur du poste échouée, choix courant gardé", "err", err)
		return
	}
	if sameTargets(l.per, sel.Targets) {
		l.provisional = sel.Provisional
		return
	}
	l.adopt(sel)
	slog.InfoContext(ctx, "game_live: joueur du poste changé, la présence a désigné un autre compte",
		"couples", len(sel.Targets), "raison", sel.Reason)
}

// adopt pose le choix : un état neuf pour chaque couple.
func (l *Loop) adopt(sel Selection) {
	l.per = make(map[Target]*pairState, len(sel.Targets))
	for _, t := range sel.Targets {
		l.per[t] = &pairState{known: make(map[string]bool)}
	}
	l.provisional = sel.Provisional
}

// sameTargets dit si les couples visés sont ceux de la session.
func sameTargets(per map[Target]*pairState, targets []Target) bool {
	if len(per) != len(targets) {
		return false
	}
	for _, t := range targets {
		if _, ok := per[t]; !ok {
			return false
		}
	}
	return true
}

// endSession jette l'état de la session à la fermeture du jeu.
func (l *Loop) endSession(ctx context.Context) {
	if !l.active {
		return
	}
	l.active = false
	l.provisional = false
	l.per = nil
	slog.InfoContext(ctx, "game_live: jeu fermé, vérification des nouveaux matchs en pause")
}

func (l *Loop) now() time.Time {
	if l.Now != nil {
		return l.Now()
	}
	return time.Now()
}

// checkPair vérifie un couple : une lecture légère de l'historique, puis, si un match neuf apparaît,
// la synchronisation du joueur sous la réservation de la porte de déduplication.
func (l *Loop) checkPair(ctx context.Context, t Target, st *pairState) {
	if l.now().Before(st.retryAfter) {
		observability.IncCounter(MetricSkippedCooldown)
		return
	}
	if l.Tracked != nil && !l.Tracked(ctx, t.TitleSlug, t.XUID) {
		observability.IncCounter(MetricRefusedNoProfile)
		slog.WarnContext(ctx, "game_live: joueur sans profil suivi, vérification refusée",
			"xuid", t.XUID, "title_slug", t.TitleSlug)
		return
	}
	if l.Gate.IsInFlightT(t.TitleSlug, t.Gamertag) {
		l.skipBusy(ctx, t)
		return
	}
	tctx := ctxkeys.WithTitleSlug(ctx, t.TitleSlug)
	ids, err := l.History.FetchRecentMatchIDs(tctx, t.XUID, HistoryWindow)
	if err != nil {
		l.historyFailed(ctx, t, err)
		return
	}
	fresh := unseen(ids, st.known)
	if !st.seeded {
		// Premier tour de la session : l'historique existant est la base, rien à synchroniser.
		st.seeded = true
		markSeen(st.known, fresh)
		slog.InfoContext(ctx, "game_live: base de l'historique relevée", "title_slug", t.TitleSlug, "matchs", len(fresh))
		return
	}
	if len(fresh) == 0 {
		return
	}
	l.syncFresh(tctx, t, st, ids, fresh)
}

// syncFresh synchronise le joueur pour les matchs neufs, sous la réservation de la porte.
func (l *Loop) syncFresh(ctx context.Context, t Target, st *pairState, all, fresh []string) {
	release, ok := l.Gate.TryClaimT(t.TitleSlug, t.Gamertag)
	if !ok {
		// Une synchronisation a démarré depuis le contrôle : les matchs restent neufs, repris au tour suivant.
		l.skipBusy(ctx, t)
		return
	}
	defer release()
	observability.IncCounter(MetricNewMatches)
	slog.InfoContext(ctx, "game_live: match neuf trouvé, synchronisation du joueur",
		"title_slug", t.TitleSlug, "xuid", t.XUID, "gamertag", t.Gamertag, "matchs", len(fresh))
	if err := l.Syncer.RunSync(ctx, t.Gamertag, t.XUID, fresh); err != nil {
		observability.IncCounter(MetricErrors)
		st.retryAfter = l.now().Add(FailureCooldown)
		slog.ErrorContext(ctx, "game_live: synchronisation échouée, nouvel essai après le délai",
			"title_slug", t.TitleSlug, "xuid", t.XUID, "delai", FailureCooldown, "err", err)
		return
	}
	markSeen(st.known, all)
}

func (l *Loop) skipBusy(ctx context.Context, t Target) {
	observability.IncCounter(MetricSkippedBusy)
	slog.DebugContext(ctx, "game_live: synchronisation du joueur en cours, tour sauté",
		"title_slug", t.TitleSlug, "xuid", t.XUID)
}

// historyFailed classe l'échec d'une lecture de l'historique : un 429 est nominal sous charge (compté,
// repris au tour suivant), le reste est un avertissement.
func (l *Loop) historyFailed(ctx context.Context, t Target, err error) {
	if httpstatus.IsTooManyRequests(err) {
		observability.IncCounter(MetricRateLimited)
		slog.InfoContext(ctx, "game_live: 429, nouvelle tentative au prochain tour", "title_slug", t.TitleSlug)
		return
	}
	observability.IncCounter(MetricErrors)
	slog.WarnContext(ctx, "game_live: lecture de l'historique échouée", "title_slug", t.TitleSlug, "err", err)
}

// unseen rend, dans l'ordre, les identifiants absents de known.
func unseen(ids []string, known map[string]bool) []string {
	var out []string
	for _, id := range ids {
		if !known[id] {
			out = append(out, id)
		}
	}
	return out
}

func markSeen(known map[string]bool, ids []string) {
	for _, id := range ids {
		known[id] = true
	}
}
