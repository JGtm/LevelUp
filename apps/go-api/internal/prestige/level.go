package prestige

import "levelup/go-api/internal/i18n"

// level.go — calcul du niveau Prestige d'un joueur depuis son total PP.
//
// Référence : Axe 6 du plan conceptuel.
// Les seuils et noms sont configurables via tuning.Levels ; le nom est rendu dans la langue `loc`
// (langue de repli des noms de jeu si absente).

// LevelFromPP retourne le niveau Prestige correspondant au total PP donné.
//
// Le niveau est l'index du dernier seuil franchi.
// ProgressRatio est la fraction parcourue vers le seuil suivant ([0, 1]).
// NextThresholdPP = -1 si on est au niveau max.
//
// Précondition : tuning.Levels.Thresholds est trié, monotone, commence par 0.
// (Validé dans tuning.Validate())
func LevelFromPP(t Tuning, totalPP int, loc i18n.Locale) Level {
	thresholds := t.Levels.Thresholds
	names := t.Levels.Names
	if len(thresholds) == 0 || len(names) == 0 {
		return Level{}
	}

	// Trouver l'index du dernier seuil franchi.
	idx := 0
	for i, th := range thresholds {
		if totalPP >= th {
			idx = i
		}
	}

	current := thresholds[idx]
	var next int
	var progress float64
	if idx < len(thresholds)-1 {
		next = thresholds[idx+1]
		span := float64(next - current)
		if span > 0 {
			progress = float64(totalPP-current) / span
		}
	} else {
		next = -1
		progress = 1.0
	}

	if progress < 0 {
		progress = 0
	}
	if progress > 1 {
		progress = 1
	}

	name := ""
	if idx < len(names) {
		name = names[idx].Pick(loc)
	}

	return Level{
		Index:           idx,
		Name:            name,
		ThresholdPP:     current,
		NextThresholdPP: next,
		ProgressRatio:   progress,
	}
}

// LevelThreshold est un niveau de prestige avec le total de points qui l'ouvre.
type LevelThreshold struct {
	Name      string
	Threshold int
}

// LevelThresholds rend les niveaux de la configuration, du plus bas au plus haut, avec leur nom dans la
// langue `loc`. Un seuil sans nom configuré est omis.
func LevelThresholds(t Tuning, loc i18n.Locale) []LevelThreshold {
	n := min(len(t.Levels.Thresholds), len(t.Levels.Names))
	out := make([]LevelThreshold, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, LevelThreshold{Name: t.Levels.Names[i].Pick(loc), Threshold: t.Levels.Thresholds[i]})
	}
	return out
}

// LevelName rend le nom du niveau d'indice `index` dans la langue `loc` ; vide si l'indice est hors
// configuration.
func LevelName(t Tuning, index int, loc i18n.Locale) string {
	if index < 0 || index >= len(t.Levels.Names) {
		return ""
	}
	return t.Levels.Names[index].Pick(loc)
}
