package playerdims

// validity.go — le garde-fou de validité des mesures nouvelles (« guarded » au catalogue). Une mesure nouvelle
// n'est servie dans une dimension que si le verdict rangé ici la garde ; sans verdict, ou avec un verdict
// défavorable, elle est écartée avant tout affichage et le profil se sert sans elle.
//
// Le verdict se mesure sur données réelles par [CheckValidity] (validity_check.go) ; la constante ci-dessous
// consigne le résultat, avec sa date et ses chiffres.

// Verdict est le résultat consigné du garde-fou pour une mesure.
type Verdict struct {
	// Kept vrai : la mesure passe le garde-fou et se sert.
	Kept bool
	// Date du calcul (AAAA-MM-JJ).
	Date string
	// ParityCorrelation et WinLossGapSign : les deux chiffres du calcul, pour mémoire.
	ParityCorrelation float64
	WinLossGapSign    int
}

// verdicts range les verdicts par clé de mesure. Une mesure sans entrée (non mesurable faute de valeurs, ou jamais
// calculée) est écartée comme une mesure au verdict défavorable.
var verdicts = map[string]Verdict{
	// Mesure du 2026-12-13 sur une copie de la base partagée, 12 mois, 566 matchs : corrélation pairs/impairs
	// négative sur 3 joueurs, donc écartée.
	"outnumbered_death_share": {Kept: false, Date: "2026-12-13", ParityCorrelation: -0.934, WinLossGapSign: -1},
}

// Served dit si une définition du catalogue se sert : toute mesure non gardée, ou une mesure gardée dont le
// verdict est favorable.
func Served(def MeasureDef) bool {
	if !def.Guarded {
		return true
	}
	v, ok := verdicts[def.Key]
	return ok && v.Kept
}
