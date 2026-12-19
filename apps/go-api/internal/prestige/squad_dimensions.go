package prestige

import (
	"context"
	"log/slog"
	"math"

	"levelup/go-api/internal/analysis/playerdims"
	"levelup/go-api/internal/i18n"
)

// squad_dimensions.go : orientation d'une escouade sur les six dimensions du profil (Tir, Survie, Duels,
// Jeu d'équipe, Objectif, Ressources), les mêmes que la page Profil. Les valeurs de chaque membre viennent
// du service du profil, derrière SquadProfileProvider : aucun second calcul ici.

// SquadDimensionValues donne, pour un membre, la position (0..100, 50 = médiane) de chaque dimension
// mesurée. Une dimension absente n'est pas mesurée.
type SquadDimensionValues map[string]float64

// SquadProfileProvider fournit les dimensions du profil des membres d'une escouade. Optionnel dans Deps
// (nil : aucune dimension mesurée, pas de biais).
type SquadProfileProvider interface {
	// MemberDimensions rend, par xuid de membre MESURÉ, ses dimensions. Un membre sans profil suivi ou
	// dont le profil est en construction est absent du résultat.
	MemberDimensions(ctx context.Context, rosterXUIDs []string, titleSlug string) (map[string]SquadDimensionValues, error)
}

// SquadOrientationMember est la valeur d'un membre sur une dimension ; Value est nil quand il n'est pas
// mesuré.
type SquadOrientationMember struct {
	Xuid     string   `json:"xuid"`
	Gamertag string   `json:"gamertag,omitempty"`
	Value    *float64 `json:"value"`
}

// SquadOrientationDimension est une dimension vue par l'escouade : la valeur d'escouade (moyenne des
// membres mesurés, nil quand aucun ne l'est) et celle de chaque membre.
type SquadOrientationDimension struct {
	Key     string                   `json:"key"`
	Label   string                   `json:"label"`
	Value   *float64                 `json:"value"`
	Members []SquadOrientationMember `json:"members"`
}

// SquadOrientation est l'orientation de l'escouade. Axis est la clé de la dimension à travailler (valeur
// d'escouade <= playerdims.WeaknessThreshold, la plus basse), vide si aucune ; Strongest la clé de la
// dimension forte (>= playerdims.StrengthThreshold, la plus haute), vide si aucune.
type SquadOrientation struct {
	Axis       string                      `json:"axis"`
	Strongest  string                      `json:"strongest"`
	Dimensions []SquadOrientationDimension `json:"dimensions"`
}

// BuildSquadOrientation assemble l'orientation depuis les valeurs des membres. Les dimensions suivent
// l'ordre du profil ; à égalité, la première de cet ordre l'emporte.
func BuildSquadOrientation(loc i18n.Locale, members []SquadMember, values map[string]SquadDimensionValues) SquadOrientation {
	out := SquadOrientation{Dimensions: make([]SquadOrientationDimension, 0, len(playerdims.AllDimensions()))}
	var weakest, strongest *float64
	for _, key := range playerdims.AllDimensions() {
		k := string(key)
		d := SquadOrientationDimension{
			Key: k, Label: DimensionLabel(loc, k), Members: make([]SquadOrientationMember, 0, len(members)),
		}
		var sum float64
		var n int
		for _, m := range members {
			if m.Xuid == "" {
				continue
			}
			om := SquadOrientationMember{Xuid: m.Xuid, Gamertag: m.Gamertag}
			if v, ok := values[m.Xuid][k]; ok {
				om.Value = roundTenth(v)
				sum += v
				n++
			}
			d.Members = append(d.Members, om)
		}
		if n > 0 {
			mean := sum / float64(n)
			d.Value = roundTenth(mean)
			if mean <= playerdims.WeaknessThreshold && (weakest == nil || mean < *weakest) {
				weakest, out.Axis = &mean, k
			}
			if mean >= playerdims.StrengthThreshold && (strongest == nil || mean > *strongest) {
				strongest, out.Strongest = &mean, k
			}
		}
		out.Dimensions = append(out.Dimensions, d)
	}
	return out
}

// DimensionLabel rend le libellé d'une dimension du profil dans la langue demandée.
func DimensionLabel(loc i18n.Locale, key string) string {
	return i18n.Msg(loc, "ascension.dim."+key, nil)
}

func roundTenth(v float64) *float64 {
	r := math.Round(v*10) / 10
	return &r
}

// WeakDimension rend la dimension à travailler de l'escouade ; ok est faux quand il n'y en a pas.
func (o SquadOrientation) WeakDimension() (SquadOrientationDimension, bool) {
	for _, d := range o.Dimensions {
		if d.Key == o.Axis && d.Value != nil {
			return d, true
		}
	}
	return SquadOrientationDimension{}, false
}

// squadOrientation lit les dimensions des membres puis assemble l'orientation. Une lecture en échec est
// journalisée et se sert comme « aucun membre mesuré » : pas de biais, jamais d'erreur à l'écran.
func (s *service) squadOrientation(ctx context.Context, members []SquadMember, titleSlug string) SquadOrientation {
	var values map[string]SquadDimensionValues
	if s.deps.SquadProfile != nil {
		v, err := s.deps.SquadProfile.MemberDimensions(ctx, rosterXUIDs(members), titleSlug)
		if err != nil {
			slog.WarnContext(ctx, "prestige: dimensions de l'escouade illisibles, aucune orientation", "err", err, "title_slug", titleSlug)
		} else {
			values = v
		}
	}
	return BuildSquadOrientation(i18n.FromContext(ctx), members, values)
}

// dimensionTargets rend les métriques et composantes de note des modèles de la dimension (table du coach) ;
// rien quand la table n'est pas branchée ou que la dimension est vide.
func (s *service) dimensionTargets(dimension string) (metrics, components []string) {
	if s.deps.DimensionTargets == nil || dimension == "" {
		return nil, nil
	}
	return s.deps.DimensionTargets(dimension)
}
