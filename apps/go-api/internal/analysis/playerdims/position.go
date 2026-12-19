package playerdims

// RankPosition rend la position, entre 0 et 100, d'une valeur parmi `population` (qui contient la valeur
// elle-même, une fois pour le joueur) : 100 pour le meilleur, 0 pour le dernier, 50 pour la médiane. Les ex
// aequo partagent le rang moyen : un joueur à zéro parmi dix joueurs à zéro vaut 50, jamais 0. Quand
// higherIsBetter est faux, les plus petites valeurs sont les meilleures. Le second retour est faux quand la
// population compte moins de MinPopulation joueurs : un match sans comparaison ne donne pas de rang.
func RankPosition(value float64, population []float64, higherIsBetter bool) (float64, bool) {
	n := len(population)
	if n < MinPopulation {
		return 0, false
	}
	better, equal := 0, 0
	for _, v := range population {
		switch {
		case v == value:
			equal++
		case higherIsBetter && v > value, !higherIsBetter && v < value:
			better++
		}
	}
	// Rang moyen (1 = le meilleur) d'un groupe de `equal` ex aequo derrière `better` joueurs.
	rank := float64(better) + float64(equal+1)/2
	return (float64(n) - rank) / float64(n-1) * 100, true
}
