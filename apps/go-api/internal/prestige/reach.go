package prestige

// reach.go — preuve d'atteignabilité d'une proposition (D-19), commune au coach personnel et au coach
// d'escouade : une proposition n'est émise que si sa cible a déjà été atteinte entre ReachMinHits et
// ReachMaxHits fois sur les ReachUnits dernières unités.
//
// En dessous du minimum, la cible est hors de portée ; au-dessus du maximum, elle ne pousse à rien.
const (
	ReachUnits   = 20
	ReachMinHits = 3
	ReachMaxHits = 12
)

// Reach est la preuve d'atteignabilité : la cible a été atteinte Hits fois sur Of unités.
type Reach struct {
	Hits int `json:"hits"`
	Of   int `json:"of"`
}

// Acceptable dit si la preuve tient dans les bornes du contrat. Sur ReachUnits unités, le maximum est
// ReachMaxHits ; sur moins d'unités (escouade qui compte moins de ReachUnits matchs communs), le maximum
// suit la même proportion et le minimum reste ReachMinHits.
func (r Reach) Acceptable() bool {
	if r.Of <= 0 || r.Hits < ReachMinHits {
		return false
	}
	return r.Hits*ReachUnits <= ReachMaxHits*r.Of
}
