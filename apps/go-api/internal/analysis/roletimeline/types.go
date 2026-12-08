// Package roletimeline calcule les rôles MVP et LVP d'un match DANS LE TEMPS : par tranche de
// [SliceMS], le calcul du badge de fin de match ([analysis.ComputeMVPLVP]) appliqué aux statistiques
// cumulées depuis le coup d'envoi. Un rôle par tranche, au plus un MVP et un LVP.
//
// Calcul pur : aucune base, aucun HTTP, aucun import du décodeur de film ni d'un paquet de titre.
// L'appelant (sync/replayartifacts) tire les cumuls du document de rejeu et le tableau final de la
// base, et les passe ici.
//
// # LES RÈGLES
//
//   - Aucune règle de classement n'est écrite ici : chaque tranche appelle [analysis.ComputeMVPLVP].
//   - La DERNIÈRE tranche est calculée sur les lignes du tableau final telles quelles : elle porte
//     exactement le badge de fin de match.
//   - Un joueur parti reste classé avec ses cumuls figés, comme le tableau final le garde.
//   - Un joueur arrivé en cours entre au classement à la première tranche dont la fin suit son
//     arrivée ; avant, il n'a pas de rôle.
//   - Une colonne absente du tableau final pour un joueur reste absente à toutes les tranches.
//   - Dégâts infligés, dégâts subis et précision n'ont pas de cumul exact dans le film : leur
//     valeur en cours de match passe par le seul [lateColumnsAt] (late_columns.go).
package roletimeline

import (
	"levelup/go-api/internal/analysis/leadshare"
	"levelup/go-api/internal/domain"
)

// Rev est la révision du calcul des rôles par tranche. Elle monte quand une règle de ce paquet
// change, ou quand les règles du badge changent (empreinte figée par TestRev_LieeAuxReglesDuBadge).
// Elle est rangée avec chaque passe : le rattrapage rejoue les matchs rangés à une autre révision.
const Rev = 2

// SliceMS est la largeur d'une tranche, en millisecondes de la partie jouée.
const SliceMS = 30_000

// Tick est un palier de cumul : à partir de l'image Frame, la valeur est Value. Les paliers d'une
// courbe sont croissants en Frame.
type Tick = leadshare.Tick

// Event est une quantité datée (dégâts d'un coup, un tir, une touche), sur l'axe des images.
type Event struct {
	Frame  int
	Amount float64
}

// LateSource porte ce que le film donne des trois colonnes sans cumul exact : les dégâts infligés,
// les dégâts subis, les tirs et les touches, en événements datés. Seul [lateColumnsAt] la lit :
// remplacer cette source par des compteurs exacts ne touche que ce point.
type LateSource struct {
	DamageDealt, DamageTaken, ShotsFired, ShotsHit []Event
}

// Player est un joueur humain du tableau final et ses courbes dans le film.
type Player struct {
	// Final : la ligne du tableau des scores de fin de match (celle que lit le badge).
	Final domain.ScoreboardRaw
	// JoinFrame : première image de présence dans le film ; 0 = présent au coup d'envoi.
	JoinFrame int
	// Named : le film publie les courbes de ce joueur. Faux pour un seul humain = refus de la mesure.
	Named bool
	// Courbes cumulées du film (manches confondues).
	Kills, Deaths, Assists, Score, Headshots []Tick
	// MaxSpree : les valeurs de la plus longue série publiées par le film, toutes manches ; le
	// calcul en prend le maximum courant.
	MaxSpree []Tick
	// PerfectKills : les images des éliminations parfaites du joueur.
	PerfectKills []int
	// HeadshotsKnown, SpreeKnown : le film publie ces compteurs pour ce match. Faux = colonne
	// absente avant la dernière tranche. Vrai et courbe vide = compteur resté à zéro.
	HeadshotsKnown, SpreeKnown bool
	// Late : la source des dégâts et de la précision en cours de match.
	Late LateSource
}

// Input est tout ce que le calcul lit.
type Input struct {
	// Players : les joueurs du tableau final. Les bots ([analysis.IsMVPCandidate] faux) sont ignorés.
	Players []Player
	// Clock : le temps du match ; la partie jouée est [leadshare.PlayedWindow].
	Clock leadshare.Clock
}

// Slice est une tranche de la partie jouée et ses rôles.
type Slice struct {
	Index int
	// StartMS, EndMS : bornes sur l'axe du match, depuis le coup d'envoi.
	StartMS, EndMS int64
	// MVPXUID, LVPXUID : titulaires du rôle ; vide = aucun.
	MVPXUID, LVPXUID string
}

// PlayerTime est le temps passé par un joueur dans chaque rôle. Invariant :
// MVPMS + LVPMS <= RankedMS <= MeasuredMS du match.
type PlayerTime struct {
	XUID string
	// MVPMS, LVPMS : temps passé MVP, LVP. RankedMS : temps passé dans le classement.
	MVPMS, LVPMS, RankedMS int64
	// JoinedMS : entrée dans le classement, depuis le coup d'envoi (0 = dès la première tranche).
	JoinedMS int64
}

// Result est la mesure d'un match.
type Result struct {
	Slices     []Slice
	Players    []PlayerTime
	MeasuredMS int64
	// Estimated : des dégâts ou une précision estimés ont servi avant la dernière tranche.
	Estimated bool
}

// MatchRoles est la passe retenue d'un match, telle que la base la sert : mesurée ou non, et pourquoi.
type MatchRoles struct {
	Measured bool
	// Reason : pourquoi la mesure est refusée ; ReasonNone sur une passe mesurée.
	Reason Reason
	// CalcRev : révision du calcul qui a écrit la passe ([Rev] au moment de l'écriture).
	CalcRev int
	// SliceMS : largeur d'une tranche. MeasuredMS : durée de la partie jouée.
	SliceMS, MeasuredMS int64
	// Estimated : des dégâts ou une précision estimés ont servi avant la dernière tranche.
	Estimated bool
	Slices    []Slice
	Players   []PlayerTime
}
