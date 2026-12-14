package wire

import (
	"context"
	"encoding/json"
	"log/slog"
	"strconv"

	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/notifications"
	"levelup/go-api/internal/prestige"
)

// prestige_notifier.go — émission des notifications de Prestige après une synchronisation :
// objectif LevelUp réussi, arc terminé, niveau de prestige gagné. Chacune mène à la page
// Parcours du joueur, ouverte sur l'événement (TargetSearch `evenement` = « genre:identifiant »).

const (
	// Genres d'événement de la page Parcours (valeur de TargetSearch `evenement`, avant « : »).
	eventKindObjective = "objectif"
	eventKindArc       = "arc"
	eventKindLevel     = "niveau"
	// eventKindOfficialChallenge : les défis officiels du jeu (notifications de compteurs), sans
	// identifiant : la page ouvre la section des défis du jeu.
	eventKindOfficialChallenge = "defi"

	// parcoursRouteSuffix : route joueur de la page Parcours.
	parcoursRouteSuffix = "ascension/parcours"

	// paramLevel : clé du niveau gagné dans les paramètres de la notification.
	paramLevel = "level"

	// targetSearchEvent : clé de recherche de l'événement à ouvrir.
	targetSearchEvent = "evenement"
)

// parcoursScope : la portée de notifications d'une synchronisation du joueur ; la ligne « N autres
// nouveautés » ouvre sa page Parcours (journal).
func parcoursScope(titleSlug, playerSlug string) notifications.SyncScopeInfo {
	return notifications.SyncScopeInfo{
		DigestRoute: notifications.PlayerTargetRoute(titleSlug, playerSlug, parcoursRouteSuffix),
	}
}

// notificationLister relit les notifications déjà émises d'une catégorie (dédoublonnage).
type notificationLister interface {
	List(ctx context.Context, f notifications.ListFilter) (notifications.ListResult, error)
}

// prestigeNotifier traduit les événements de Prestige en notifications du joueur.
type prestigeNotifier struct {
	emitter    notifications.Emitter
	recent     notificationLister // nil : pas de dédoublonnage
	tuning     prestige.Tuning
	playerSlug string
	titleSlug  string
}

var _ prestige.Notifier = (*prestigeNotifier)(nil)

func (n *prestigeNotifier) ObjectiveSucceeded(ctx context.Context, e prestige.ObjectiveEvent) {
	params := map[string]any{"title": e.Label, "pp": e.PP}
	n.emit(ctx, notifications.CategoryLevelUpObjectiveSucceeded, "levelup_objective_succeeded", eventKindObjective, e.ChallengeID, params)
}

func (n *prestigeNotifier) ArcCompleted(ctx context.Context, e prestige.ArcEvent) {
	params := map[string]any{"title": e.Title, "pp": e.PP}
	n.emit(ctx, notifications.CategoryArcCompleted, "arc_completed", eventKindArc, e.ArcID, params)
}

func (n *prestigeNotifier) LevelGained(ctx context.Context, e prestige.LevelEvent) {
	params := map[string]any{paramLevel: e.To, "pp": e.TotalPP}
	// Le nom du niveau est écrit une fois par langue ; le serveur le résout à la lecture.
	for _, l := range i18n.Locales() {
		params[i18n.ParamKey(notifications.ParamLevelName, l)] = prestige.LevelFromPP(n.tuning, e.TotalPP, l).Name
	}
	n.emit(ctx, notifications.CategoryPrestigeLevelGained, "prestige_level_gained", eventKindLevel, strconv.Itoa(e.To), params)
}

// emit range l'événement dans la notification de sa catégorie, sauf s'il l'a déjà été.
func (n *prestigeNotifier) emit(ctx context.Context, cat notifications.Category, keyBase, kind, id string, params map[string]any) {
	event := kind + ":" + id
	if n.alreadyEmitted(ctx, cat, event) {
		return
	}
	params[notifications.ParamDedupKey] = event
	err := n.emitter.Emit(ctx, notifications.EmitInput{
		Category:     cat,
		Severity:     notifications.SeveritySuccess,
		TitleKey:     "notif." + keyBase + ".title",
		BodyKey:      "notif." + keyBase + ".body",
		Params:       params,
		TargetRoute:  notifications.PlayerTargetRoute(n.titleSlug, n.playerSlug, parcoursRouteSuffix),
		TargetSearch: map[string]any{targetSearchEvent: event},
		Source:       postSyncSource,
	})
	if err != nil {
		slog.WarnContext(ctx, "prestige: notification emit failed",
			"category", cat, "event", event, "player", n.playerSlug, "err", err)
	}
}

// alreadyEmitted dit si une notification de la catégorie porte déjà cet événement (clé
// `dedup_key`, même convention que les alertes du coach). Une lecture en échec n'empêche pas
// l'émission : mieux vaut un doublon qu'un événement muet.
func (n *prestigeNotifier) alreadyEmitted(ctx context.Context, cat notifications.Category, event string) bool {
	if n.recent == nil {
		return false
	}
	lr, err := n.recent.List(ctx, notifications.ListFilter{Category: cat, Limit: ProgressionRecentNotifsLimit})
	if err != nil {
		slog.WarnContext(ctx, "prestige: recent notifications read failed, dedup skipped",
			"category", cat, "err", err)
		return false
	}
	for _, it := range lr.Items {
		var p map[string]any
		if json.Unmarshal(it.Params, &p) == nil && p[notifications.ParamDedupKey] == event {
			return true
		}
	}
	return false
}

// deferredNotifier retient les événements le temps de l'évaluation et les émet ensuite. Le hook de
// Prestige tourne pendant que la synchronisation tient l'écriture de la base sociale partagée (verrou
// pris par le moteur de synchronisation, pas par ce type) ; le service de notifications attend cette
// même écriture pour insérer : émettre dans le hook attendrait jusqu'au délai du verrou, puis perdrait
// la notification. flush part donc après le hook.
//
// Le type ne tient aucun verrou : la file n'est pas protégée contre un accès concurrent. Une instance
// sert une seule exécution du hook (une par synchronisation et par joueur), le hook la remplit seul,
// puis flush la vide une fois le hook rendu.
type deferredNotifier struct {
	inner *prestigeNotifier
	// forMember rend le notifieur d'un AUTRE membre crédité par l'évaluation d'escouade (nil : membre dont
	// les notifications ne sont pas disponibles, son niveau n'est pas annoncé). Absent : aucune annonce.
	forMember func(userID, xuid string) *prestigeNotifier
	pending   []func(context.Context)
}

var (
	_ prestige.Notifier       = (*deferredNotifier)(nil)
	_ prestige.MemberNotifier = (*deferredNotifier)(nil)
)

// MemberLevelGained retient l'annonce du niveau gagné par un autre membre, émise à flush sur le notifieur
// de ce membre.
func (d *deferredNotifier) MemberLevelGained(_ context.Context, userID, xuid string, e prestige.LevelEvent) {
	if d.forMember == nil {
		return
	}
	d.pending = append(d.pending, func(ctx context.Context) {
		if n := d.forMember(userID, xuid); n != nil {
			n.LevelGained(ctx, e)
		}
	})
}

func (d *deferredNotifier) ObjectiveSucceeded(_ context.Context, e prestige.ObjectiveEvent) {
	d.pending = append(d.pending, func(ctx context.Context) { d.inner.ObjectiveSucceeded(ctx, e) })
}

func (d *deferredNotifier) ArcCompleted(_ context.Context, e prestige.ArcEvent) {
	d.pending = append(d.pending, func(ctx context.Context) { d.inner.ArcCompleted(ctx, e) })
}

func (d *deferredNotifier) LevelGained(_ context.Context, e prestige.LevelEvent) {
	d.pending = append(d.pending, func(ctx context.Context) { d.inner.LevelGained(ctx, e) })
}

// flush émet les événements retenus, dans l'ordre où ils sont survenus.
func (d *deferredNotifier) flush(ctx context.Context) {
	for _, emit := range d.pending {
		emit(ctx)
	}
	d.pending = nil
}
