package roletimeline

// late_columns.go — LES TROIS COLONNES SANS CUMUL EXACT : dégâts infligés, dégâts subis, précision.
//
// Le film ne les publie qu'en fin de manche. En cours de match, leur valeur est ESTIMÉE par les
// événements du film ([LateSource]) puis RECALÉE sur le tableau final : la courbe estimée donne la
// forme, le tableau final le niveau.
//
//	dégâts(t)    = total final x estimation(t) / estimation(fin)     estimation(fin) nulle : 0
//	précision(t) = précision finale x (touches(t) / tirs(t)) / (touches(fin) / tirs(fin))
//	               sans tir à l'instant t : absente ; aucune touche à la fin : 0
//
// À la fin de la partie jouée, la valeur est celle du tableau. CE FICHIER EST LE SEUL QUI LIT
// [LateSource] : passer à des compteurs exacts ne change que lui (et la forme de la source), jamais
// les tranches rangées ni les surfaces qui les lisent ; la révision [Rev] monte alors.

// lateRefs : les estimations cumulées d'un joueur et leurs valeurs à la fin de la partie jouée.
type lateRefs struct {
	dealt, taken, fired, hit             cumulative
	dealtEnd, takenEnd, firedEnd, hitEnd float64
}

// lateEnds prépare les estimations d'un joueur ; endFrame est la dernière image de la partie jouée.
func lateEnds(p Player, endFrame int) lateRefs {
	r := lateRefs{
		dealt: newCumulative(p.Late.DamageDealt), taken: newCumulative(p.Late.DamageTaken),
		fired: newCumulative(p.Late.ShotsFired), hit: newCumulative(p.Late.ShotsHit),
	}
	r.dealtEnd, r.takenEnd = r.dealt.at(endFrame), r.taken.at(endFrame)
	r.firedEnd, r.hitEnd = r.fired.at(endFrame), r.hit.at(endFrame)
	return r
}

// lateColumnsAt rend les trois colonnes d'un joueur à l'image `frame`. Une colonne absente du
// tableau final reste absente.
func lateColumnsAt(p Player, frame int, r lateRefs) (dealt, taken, accuracy *float64) {
	if p.Final.DamageDealt != nil {
		dealt = floatPtr(rescale(*p.Final.DamageDealt, r.dealt.at(frame), r.dealtEnd))
	}
	if p.Final.DamageTaken != nil {
		taken = floatPtr(rescale(*p.Final.DamageTaken, r.taken.at(frame), r.takenEnd))
	}
	if p.Final.Accuracy != nil {
		accuracy = accuracyAt(*p.Final.Accuracy, r, frame)
	}
	return dealt, taken, accuracy
}

// rescale rend final x part / total, ou 0 quand l'estimation de fin est nulle.
func rescale(final, part, total float64) float64 {
	if total <= 0 {
		return 0
	}
	return final * part / total
}

func accuracyAt(final float64, r lateRefs, frame int) *float64 {
	fired := r.fired.at(frame)
	if fired <= 0 || r.firedEnd <= 0 {
		return nil
	}
	endRatio := r.hitEnd / r.firedEnd
	if endRatio <= 0 {
		return floatPtr(0)
	}
	return floatPtr(final * (r.hit.at(frame) / fired) / endRatio)
}

// anyLate dit si une estimation sert avant la dernière tranche : un joueur porte au tableau final
// au moins une des trois colonnes.
func anyLate(humans []Player) bool {
	for _, p := range humans {
		if p.Final.DamageDealt != nil || p.Final.DamageTaken != nil || p.Final.Accuracy != nil {
			return true
		}
	}
	return false
}
