package roletimeline

// AlignLastSlice pose sur la dernière tranche d'une passe mesurée les titulaires du badge de fin de
// match servi à la même lecture (`mvp`, `lvp` : vides = aucun titulaire), et reporte la durée de
// cette tranche sur les temps des joueurs : l'ancien titulaire la perd, le nouveau la gagne s'il est
// classé. La passe a été rangée sur le tableau final de son écriture ; si la base a changé depuis
// (statistiques corrigées, médailles rattrapées), la page reste cohérente avec son badge.
// Rend vrai quand un titulaire a changé.
func AlignLastSlice(m *MatchRoles, mvp, lvp string) bool {
	if m == nil || !m.Measured || len(m.Slices) == 0 {
		return false
	}
	last := &m.Slices[len(m.Slices)-1]
	if last.MVPXUID == mvp && last.LVPXUID == lvp {
		return false
	}
	d := last.EndMS - last.StartMS
	moveRoleTime(m.Players, last.MVPXUID, mvp, d, func(p *PlayerTime) *int64 { return &p.MVPMS })
	moveRoleTime(m.Players, last.LVPXUID, lvp, d, func(p *PlayerTime) *int64 { return &p.LVPMS })
	last.MVPXUID, last.LVPXUID = mvp, lvp
	return true
}

// moveRoleTime retire la durée `d` du rôle de `from` et l'ajoute à `to` (vides = personne).
func moveRoleTime(players []PlayerTime, from, to string, d int64, role func(*PlayerTime) *int64) {
	if from == to {
		return
	}
	for i := range players {
		switch players[i].XUID {
		case "":
			continue
		case from:
			*role(&players[i]) -= d
		case to:
			*role(&players[i]) += d
		}
	}
}
