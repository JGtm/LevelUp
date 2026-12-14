package prestige

// squad_success.go — LA règle de réussite d'un objectif d'escouade, lue par le crédit des points, par la
// lecture « objectif en cours », par l'évaluation après synchronisation et par l'écran : l'objectif est réussi
// quand chaque participant INSCRIT à l'objectif a atteint sa cible, avec au moins un inscrit. Les autres membres
// du roster (un ami hors application, un membre qui n'a pas rejoint) gardent leur progression à titre
// indicatif : elle ne bloque rien et ne déclenche rien, et ils ne sont pas crédités.

// enrolledProgress : un participant inscrit à l'objectif et s'il a atteint sa cible.
type enrolledProgress struct {
	UserID string
	Done   bool
}

// squadSucceeded est la règle : au moins un inscrit, et tous ont atteint leur cible.
func squadSucceeded(enrolled []enrolledProgress) bool {
	if len(enrolled) == 0 {
		return false
	}
	for _, e := range enrolled {
		if !e.Done {
			return false
		}
	}
	return true
}

// enrolledFromParticipants lit la réussite RANGÉE de chaque inscrit (date de réussite posée).
func enrolledFromParticipants(parts []SquadChallengeParticipant) []enrolledProgress {
	out := make([]enrolledProgress, 0, len(parts))
	for _, p := range parts {
		out = append(out, enrolledProgress{UserID: p.UserID, Done: p.CompletedAt != nil})
	}
	return out
}

// enrolledFromProgress lit la réussite CALCULÉE de chaque inscrit sur les matchs : la progression du membre du
// roster que le participant désigne (même identifiant d'utilisateur). Un inscrit qui n'est plus au roster ne
// progresse plus : sa réussite rangée fait foi, comme dans enrolledFromParticipants.
func enrolledFromProgress(parts []SquadChallengeParticipant, members []SquadMember, progress []SquadParticipantProgress) []enrolledProgress {
	xuidOf := make(map[string]string, len(members))
	for _, m := range members {
		if m.UserID != "" {
			xuidOf[m.UserID] = m.Xuid
		}
	}
	doneOf := make(map[string]bool, len(progress))
	for _, p := range progress {
		doneOf[p.Xuid] = p.Completed
	}
	out := make([]enrolledProgress, 0, len(parts))
	for _, p := range parts {
		done := p.CompletedAt != nil
		if x, ok := xuidOf[p.UserID]; ok {
			done = doneOf[x]
		}
		out = append(out, enrolledProgress{UserID: p.UserID, Done: done})
	}
	return out
}
