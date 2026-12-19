package squadagg

// vehicle_labels.go — LE NOM DES FAMILLES DE VEHICULE (ressource véhicules de l'Emprise).
//
// Le nom d'une famille vient du manifeste du titre (`replay_labels.toml`, `[[vehicle_families]]`),
// le même que celui du rejeu 2D, lu du même catalogue : le nom du jeu pour un véhicule (Warthog,
// Apparition), une description pour une tourelle. Une famille absente du manifeste garde sa clé à
// l'écran. Jamais de nom en dur côté Go.

import (
	"context"
	"errors"
	"log/slog"

	"levelup/go-api/internal/games"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/replaytext"

	"github.com/JGtm/halo-infinite-film-decoder/replay"
)

// labelCatalogue rend le catalogue de libellés du rejeu du titre, ou faux quand il manque : source
// absente, titre vide, titre sans rejeu (`games.ErrCapabilityNotSupported`, dégradation voulue) ou
// catalogue illisible (dit sous `message`). Les appelants servent alors sans libellé du titre.
func labelCatalogue(ctx context.Context, labels port.ReplayLabelSource, titleSlug, message string) (replay.LabelCatalog, bool) {
	if labels == nil || titleSlug == "" {
		return replay.LabelCatalog{}, false
	}
	cat, err := labels.LabelCatalogue(titleSlug)
	switch {
	case err == nil:
		return cat, true
	case errors.Is(err, games.ErrCapabilityNotSupported):
		slog.DebugContext(ctx, "escouade: titre sans catalogue de libellés du rejeu",
			"titleSlug", titleSlug, "err", err)
	default:
		slog.WarnContext(ctx, message, "err", err, "titleSlug", titleSlug)
	}
	return replay.LabelCatalog{}, false
}

// VehicleFamilyLabels — famille de véhicule qualifiée -> libellé dans la langue de la requête. Map
// vide (jamais nil) quand le catalogue manque : les familles gardent alors leur clé à l'écran.
func VehicleFamilyLabels(ctx context.Context, labels port.ReplayLabelSource, titleSlug, locale string) map[string]string {
	out := map[string]string{}
	cat, ok := labelCatalogue(ctx, labels, titleSlug,
		"escouade: catalogue des familles de vehicule illisible — familles non nommees")
	if !ok {
		return out
	}
	labelLocale := i18n.Parse(locale)
	for family, info := range cat.VehicleFamilies {
		label := replaytext.TexteDepuisFilm(info.Label).Pick(labelLocale)
		if label != "" {
			out[family] = label
		}
	}
	return out
}
