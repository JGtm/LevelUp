// Package teammates - teammates_data_issues.go : collecte des chargements
// best-effort dégradés d'une requête page Escouade.
//
// Avant (2026-08-02) chaque échec best-effort se contentait d'un slog.Warn puis
// poursuivait : la page affichait des nombres amputés sans que rien ne le dise,
// d'où des compteurs non reproductibles d'une requête à l'autre. Tout échec passe
// désormais par ce collecteur : journal structuré côté serveur (ERROR, DEBUG quand la
// requête a pris fin) ET remontée dans la réponse (domain.DataIssue) pour affichage
// côté UI.
package teammates

import (
	"context"
	"errors"
	"log/slog"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/games"
	"levelup/go-api/internal/observability"
	"levelup/go-api/internal/platform/dbfault"
	"levelup/go-api/internal/platform/readbusy"
)

// dataIssues accumule les dégradations d'une seule requête (usage séquentiel,
// aucune synchronisation nécessaire — GetPage n'a pas de goroutine concurrente).
type dataIssues struct {
	items []domain.DataIssue
}

// add logge l'échec (jamais avalé : ERROR, ou DEBUG quand la requête a pris fin — un
// client parti n'est pas une panne, lot perf L9-go) et le mémorise pour la réponse.
// detail identifie la ressource concernée (ex. gamertag) — jamais le message
// d'erreur brut, qui reste côté serveur.
//
// Une expiration sur base occupée (dbfault.IsSharedSwapContention) n'est pas une panne : journal
// WARN, aucune entrée ici ; elle est couverte par l'entrée unique db_busy de la réponse (marquée
// sur la requête, lue par busy).
func (d *dataIssues) add(ctx context.Context, code, detail string, err error) {
	if dbfault.IsSharedSwapContention(err) {
		readbusy.Mark(ctx)
		slog.WarnContext(ctx, "teammates.data_issue_busy", "code", code, "detail", detail, "err", err)
		return
	}
	slog.Log(ctx, observability.LevelUnlessCanceled(ctx, err, slog.LevelError), "teammates.data_issue",
		"code", code,
		"detail", detail,
		"err", err,
	)
	if d == nil {
		return
	}
	d.items = append(d.items, domain.DataIssue{Code: code, Detail: detail})
}

// addMember mémorise l'échec de lecture des lignes personnelles d'un coéquipier, sous le code de
// sa cause : non suivi, suivi sans base encore, ou vraie panne. Les deux premiers sont des états
// normaux de l'instance, journalisés en INFO ; la panne passe par add (ERROR).
func (d *dataIssues) addMember(ctx context.Context, gamertag string, err error) {
	code := domain.DataIssueTeammateNotSynced
	switch {
	case errors.Is(err, domain.ErrPlayerNotTracked):
		code = domain.DataIssueTeammateNotTracked
	case !errors.Is(err, games.ErrCapabilityNotSupported):
		d.add(ctx, domain.DataIssueHeatmapTeammate, gamertag, err)
		return
	}
	slog.InfoContext(ctx, "teammates.member_without_data", "code", code, "gamertag", gamertag, "err", err)
	if d != nil {
		d.items = append(d.items, domain.DataIssue{Code: code, Detail: gamertag})
	}
}

// busy ajoute l'entrée unique db_busy quand une lecture de la requête a expiré sur base occupée.
func (d *dataIssues) busy(ctx context.Context) {
	if d == nil || !readbusy.Seen(ctx) {
		return
	}
	for _, it := range d.items {
		if it.Code == domain.DataIssueDBBusy {
			return
		}
	}
	d.items = append(d.items, domain.DataIssue{Code: domain.DataIssueDBBusy})
}

// list retourne les dégradations collectées (nil si aucune → champ omis du JSON).
func (d *dataIssues) list() []domain.DataIssue {
	if d == nil || len(d.items) == 0 {
		return nil
	}
	return d.items
}
