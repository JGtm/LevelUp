// Package shellstate compose l'état que le serveur de bureau publie à sa coquille (événement `server_state`, ADR 0045) :
// la ligne d'état, le travail en cours, l'alerte et l'occupation de la page, à partir de faits relevés ailleurs. Le
// serveur décide tout ; la coquille reçoit et affiche, sans rien recalculer.
package shellstate

import (
	"math"
	"slices"
	"time"

	"levelup/go-api/internal/i18n"
)

// Noms des variables des messages `shell_state.*` : un nombre entier (minutes, heures, jours, rejeux 3D) et
// l'avancement d'un rendu en pour cent.
const (
	ParamN       = "n"
	ParamPercent = "percent"
)

// Facts est ce que le serveur sait de son activité à un instant.
type Facts struct {
	// SyncRunning : un cycle de synchronisation tourne.
	SyncRunning bool
	// LastSyncAt : la fin du dernier cycle de synchronisation connu ; zéro quand aucun ne l'est.
	LastSyncAt time.Time
	// ReauthNeeded : un compte du poste doit repasser par la connexion Xbox (jeton de rafraîchissement mort).
	ReauthNeeded bool
	// ClipRendering : la page rend un clip en ce moment ; ClipProgress est son avancement, de 0 à 1.
	ClipRendering bool
	ClipProgress  float64
	// Replay3DPending : préparations du rejeu 3D en cours ou en file.
	Replay3DPending int
}

// State est l'état publié à la coquille.
type State struct {
	// Status : la ligne d'état, dans la langue du joueur.
	Status string `json:"status"`
	// Work : une ligne par travail en cours ; vide (jamais nulle) quand rien ne tourne.
	Work []string `json:"work"`
	// Alert : une action du joueur est attendue.
	Alert bool `json:"alert"`
	// PageBusy : la page porte un travail qui doit finir avant qu'elle soit déchargée (le rendu d'un clip).
	PageBusy bool `json:"page_busy"`
}

// Equal compare deux états par leur contenu.
func (s State) Equal(o State) bool {
	return s.Status == o.Status && s.Alert == o.Alert && s.PageBusy == o.PageBusy && slices.Equal(s.Work, o.Work)
}

// Compose rend l'état des faits, dans la langue loc, à l'instant now.
func Compose(loc i18n.Locale, now time.Time, f Facts) State {
	return State{
		Status:   status(loc, now, f),
		Work:     work(loc, f),
		Alert:    f.ReauthNeeded,
		PageBusy: f.ClipRendering,
	}
}

// status : une reconnexion attendue d'abord, puis la synchronisation en cours, puis l'âge de la dernière.
func status(loc i18n.Locale, now time.Time, f Facts) string {
	switch {
	case f.ReauthNeeded:
		return i18n.Msg(loc, "shell_state.status.reauth", nil)
	case f.SyncRunning:
		return i18n.Msg(loc, "shell_state.status.syncing", nil)
	case f.LastSyncAt.IsZero():
		return i18n.Msg(loc, "shell_state.status.never", nil)
	}
	age := now.Sub(f.LastSyncAt)
	switch {
	case age < time.Minute: // une horloge en retard sur la fin du cycle compte comme « à l'instant »
		return i18n.Msg(loc, "shell_state.status.just_now", nil)
	case age < time.Hour:
		return i18n.Msg(loc, "shell_state.status.minutes", i18n.Params{ParamN: int(age / time.Minute)})
	case age < 24*time.Hour:
		return i18n.Msg(loc, "shell_state.status.hours", i18n.Params{ParamN: int(age / time.Hour)})
	default:
		return i18n.Msg(loc, "shell_state.status.days", i18n.Params{ParamN: int(age / (24 * time.Hour))})
	}
}

// work : le rendu d'un clip, puis la file du rejeu 3D, chacun seulement quand il existe.
func work(loc i18n.Locale, f Facts) []string {
	out := []string{}
	if f.ClipRendering {
		percent := int(math.Floor(min(max(f.ClipProgress, 0), 1) * 100))
		out = append(out, i18n.Msg(loc, "shell_state.work.clip", i18n.Params{ParamPercent: percent}))
	}
	if f.Replay3DPending > 0 {
		out = append(out, i18n.Msg(loc, "shell_state.work.replay3d", i18n.Params{ParamN: f.Replay3DPending}))
	}
	return out
}
