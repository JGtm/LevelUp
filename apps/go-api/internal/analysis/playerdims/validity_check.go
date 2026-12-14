package playerdims

import (
	"math"
	"sort"
	"time"
)

// validity_check.go — le calcul du garde-fou de validité (D-14) d'une mesure nouvelle, sur des données réelles.
//
// Deux épreuves, sur les joueurs d'une même population :
//
//   - fidélité : la valeur moyenne d'un joueur sur ses matchs pairs et sur ses matchs impairs (rangés par instant
//     de début) doit se corréler entre joueurs, à ParityCorrelationMin au moins. Une mesure qui ne distingue pas
//     les joueurs entre eux a une corrélation proche de zéro ;
//   - lien au résultat : l'écart de moyenne entre matchs gagnés et matchs perdus d'un joueur doit avoir le même
//     signe chez tous les joueurs qui ont assez de matchs gagnés et perdus. Une mesure sans rapport avec le jeu a
//     un signe qui change d'un joueur à l'autre.

const (
	// ParityCorrelationMin : corrélation minimale entre les moyennes des matchs pairs et impairs.
	ParityCorrelationMin = 0.4
	// MinPlayersForValidity : nombre minimal de joueurs pour chaque épreuve.
	MinPlayersForValidity = 3
	// MinMatchesPerOutcome : nombre minimal de matchs gagnés et de matchs perdus pour qu'un joueur compte dans
	// l'épreuve du résultat.
	MinMatchesPerOutcome = 5
)

// Outcome d'un match pour un joueur, pour l'épreuve du résultat.
type Outcome int

// Issues d'un match.
const (
	OutcomeOther Outcome = iota
	OutcomeWin
	OutcomeLoss
)

// ValiditySample est la valeur d'une mesure pour un joueur dans un match, avec l'instant de début du match et son
// issue pour ce joueur.
type ValiditySample struct {
	XUID      string
	MatchID   string
	StartedAt time.Time
	Value     float64
	Outcome   Outcome
}

// ValidityReport est le résultat chiffré du garde-fou pour une mesure.
type ValidityReport struct {
	Key string
	// ParityPlayers : joueurs ayant au moins MinMatchesPerMeasure observations, donc comptés dans la corrélation.
	ParityPlayers     int
	ParityCorrelation float64
	// OutcomePlayers : joueurs ayant assez de matchs gagnés et perdus ; PositiveGaps et NegativeGaps : ceux dont
	// l'écart victoires moins défaites est positif et négatif (un écart nul ne compte dans aucun des deux).
	OutcomePlayers int
	PositiveGaps   int
	NegativeGaps   int
	// PooledGap : écart victoires moins défaites sur tous les matchs de la population, pour mémoire.
	PooledGap float64
	Samples   int

	// Kept : les deux épreuves sont passées. Reasons dit pourquoi elle ne l'est pas.
	Kept    bool
	Reasons []string
}

// GapSign rend le signe constant de l'écart victoires moins défaites (1, -1), ou 0 quand il change d'un joueur
// à l'autre ou que personne n'est compté.
func (r ValidityReport) GapSign() int {
	switch {
	case r.PositiveGaps > 0 && r.NegativeGaps == 0:
		return 1
	case r.NegativeGaps > 0 && r.PositiveGaps == 0:
		return -1
	}
	return 0
}

// CheckValidity applique les deux épreuves aux observations d'une mesure.
func CheckValidity(key string, samples []ValiditySample) ValidityReport {
	rep := ValidityReport{Key: key, Samples: len(samples)}
	byPlayer := map[string][]ValiditySample{}
	for _, s := range samples {
		byPlayer[s.XUID] = append(byPlayer[s.XUID], s)
	}
	even, odd := parityMeans(byPlayer)
	rep.ParityPlayers = len(even)
	rep.ParityCorrelation = pearson(even, odd)
	rep.OutcomePlayers, rep.PositiveGaps, rep.NegativeGaps = outcomeGaps(byPlayer)
	rep.PooledGap = pooledGap(samples)

	if rep.ParityPlayers < MinPlayersForValidity {
		rep.Reasons = append(rep.Reasons, ReasonParityTooFewPlayers)
	} else if !(rep.ParityCorrelation >= ParityCorrelationMin) {
		rep.Reasons = append(rep.Reasons, ReasonParityBelowThreshold)
	}
	if rep.OutcomePlayers < MinPlayersForValidity {
		rep.Reasons = append(rep.Reasons, ReasonOutcomeTooFewPlayers)
	} else if rep.GapSign() == 0 {
		rep.Reasons = append(rep.Reasons, ReasonOutcomeSignChanges)
	}
	rep.Kept = len(rep.Reasons) == 0
	return rep
}

// parityMeans rend, pour chaque joueur ayant assez d'observations, la moyenne de ses matchs pairs et celle de ses
// matchs impairs, rangés par instant de début.
func parityMeans(byPlayer map[string][]ValiditySample) (even, odd []float64) {
	for _, ss := range byPlayer {
		if len(ss) < MinMatchesPerMeasure {
			continue
		}
		sort.Slice(ss, func(i, j int) bool {
			if !ss[i].StartedAt.Equal(ss[j].StartedAt) {
				return ss[i].StartedAt.Before(ss[j].StartedAt)
			}
			return ss[i].MatchID < ss[j].MatchID
		})
		var e, o []float64
		for i, s := range ss {
			if i%2 == 0 {
				e = append(e, s.Value)
			} else {
				o = append(o, s.Value)
			}
		}
		even, odd = append(even, mean(e)), append(odd, mean(o))
	}
	return even, odd
}

// PlayerGap est l'écart victoires moins défaites d'un joueur qui a assez de matchs gagnés et perdus.
type PlayerGap struct {
	XUID         string
	Wins, Losses int
	Gap          float64
}

// OutcomeGapsByPlayer rend, par joueur ayant assez de matchs gagnés et perdus, l'écart de moyenne de la mesure
// entre ses victoires et ses défaites, dans l'ordre des identifiants.
func OutcomeGapsByPlayer(samples []ValiditySample) []PlayerGap {
	byPlayer := map[string][]ValiditySample{}
	for _, s := range samples {
		byPlayer[s.XUID] = append(byPlayer[s.XUID], s)
	}
	var out []PlayerGap
	for xuid, ss := range byPlayer {
		var wins, losses []float64
		for _, s := range ss {
			switch s.Outcome {
			case OutcomeWin:
				wins = append(wins, s.Value)
			case OutcomeLoss:
				losses = append(losses, s.Value)
			}
		}
		if len(wins) < MinMatchesPerOutcome || len(losses) < MinMatchesPerOutcome {
			continue
		}
		out = append(out, PlayerGap{XUID: xuid, Wins: len(wins), Losses: len(losses), Gap: mean(wins) - mean(losses)})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].XUID < out[j].XUID })
	return out
}

// outcomeGaps compte les joueurs qui ont assez de matchs gagnés et perdus, et le signe de leur écart.
func outcomeGaps(byPlayer map[string][]ValiditySample) (players, positive, negative int) {
	var all []ValiditySample
	for _, ss := range byPlayer {
		all = append(all, ss...)
	}
	for _, g := range OutcomeGapsByPlayer(all) {
		players++
		switch {
		case g.Gap > 0:
			positive++
		case g.Gap < 0:
			negative++
		}
	}
	return players, positive, negative
}

func pooledGap(samples []ValiditySample) float64 {
	var wins, losses []float64
	for _, s := range samples {
		switch s.Outcome {
		case OutcomeWin:
			wins = append(wins, s.Value)
		case OutcomeLoss:
			losses = append(losses, s.Value)
		}
	}
	if len(wins) == 0 || len(losses) == 0 {
		return 0
	}
	return mean(wins) - mean(losses)
}

// pearson rend la corrélation de deux séries de même longueur ; zéro quand elle n'est pas définie (moins de deux
// points, ou une série constante).
func pearson(a, b []float64) float64 {
	n := len(a)
	if n < 2 || n != len(b) {
		return 0
	}
	ma, mb := mean(a), mean(b)
	var cov, va, vb float64
	for i := range a {
		da, db := a[i]-ma, b[i]-mb
		cov += da * db
		va += da * da
		vb += db * db
	}
	if va == 0 || vb == 0 {
		return 0
	}
	return cov / math.Sqrt(va*vb)
}

// Codes des raisons d'écart d'une mesure ; le libellé est rendu par l'appelant.
const (
	ReasonParityTooFewPlayers  = "parity_too_few_players"
	ReasonParityBelowThreshold = "parity_below_threshold"
	ReasonOutcomeTooFewPlayers = "outcome_too_few_players"
	ReasonOutcomeSignChanges   = "outcome_sign_changes"
)
