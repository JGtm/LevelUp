package service

// replay_map_background_plan_mode.go — LE PLAN DES MURS SELON LE MODE JOUE.
//
// Le sidecar d'un fond porte, par famille de mode, l'image plan des familles dont le plan diffère du plan
// commun (`planModes`). Le mode d'un match se traduit en radical par la table du titre
// (`mappings/plan_families.toml`, même lecteur que les familles de réapparition) ; l'image servie pour ce match
// est celle de la famille du radical quand elle diffère, le plan commun sinon. C'est le SEUL point de décision :
// le rejeu et « Occupation du terrain » lisent la route par match, le client ne choisit rien. La route par carte
// (Tactique, plusieurs modes sur une carte) sert toujours le plan commun.

import (
	"context"
	"errors"
	"expvar"
	"io/fs"
	"log/slog"
	"path/filepath"

	"levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/games/mappings"
	"levelup/go-api/internal/mapfondsidecar"
	"levelup/go-api/internal/port"
)

// fichierFamillesDePlan est le nom de la table mode -> radical dans le dossier des mappings d'un titre.
const fichierFamillesDePlan = "plan_families.toml"

// planModeNonMappe compte les matchs dont le mode n'est dans aucun radical de la table : ils se servent au plan
// commun. Une valeur qui monte dit qu'un mode manque à la table.
var planModeNonMappe = expvar.NewInt("replay_plan_mode_non_mappe")

// famillesDePlan : la table de chaque titre, décodée une fois par processus.
var famillesDePlan = nouveauCacheParChemin(func(chemin string) (*mappings.SpawnFamilySet, error) {
	return mappings.LoadSpawnFamiliesFromFile(chemin)
})

// imageDePlanDuMatch rend le nom de l'image plan du mode du match quand elle diffère du plan commun, "" sinon
// (carte sans plan par mode, registre absent, mode inconnu ou plan identique). Toute raison de repli sur le plan
// commun est journalisée ou comptée.
func (s *replayService) imageDePlanDuMatch(ctx context.Context, matchID string, full *mapfondsidecar.MapBackground) string {
	if full.PlanModes == nil {
		return ""
	}
	reg, ok := s.maps.(port.ReplaySpawnRegistry)
	if !ok {
		return ""
	}
	m, err := reg.SpawnMatchOf(ctx, matchID)
	if err != nil {
		if !errors.Is(err, port.ErrMatchMapUnknown) {
			slog.WarnContext(ctx, "plan par mode : mode du match illisible, plan commun servi",
				"err", err, "match_id", matchID, "titleSlug", s.titleSlug)
		}
		return ""
	}
	table, err := famillesDePlan.lire(filepath.Join(title.NewPathResolver(s.repoRoot).TitleMappingsDir(s.titleSlug), fichierFamillesDePlan))
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			slog.ErrorContext(ctx, "plan par mode : table des modes illisible, plan commun servi",
				"err", err, "titleSlug", s.titleSlug)
		}
		return ""
	}
	radical := table.FamilyOf(m.Variant, m.Category)
	if radical == "" {
		planModeNonMappe.Add(1)
		slog.InfoContext(ctx, "plan par mode : mode absent de la table, plan commun servi",
			"match_id", matchID, "variante", m.Variant, "titleSlug", s.titleSlug)
		return ""
	}
	return full.PlanModes.ImageDuRadical(radical)
}
