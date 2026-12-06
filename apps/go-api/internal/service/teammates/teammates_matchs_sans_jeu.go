// Package teammates — teammates_matchs_sans_jeu.go : LES MATCHS QU'UN MEMBRE DE L'ESCOUADE N'A PAS JOUÉS.
//
// Un membre inscrit dans un match sans y avoir joué (jeu planté : toutes ses mesures à zéro) reste dans
// l'équipe alliée du joueur principal : le match reste dans la session et dans la composition (ADR 0033,
// quitter un match n'est pas quitter la session). Mais ce match ne se compte pas comme JOUÉ par lui : ni
// dans un compte de matchs joués, ni dans une moyenne, une cadence ou un point de ses statistiques.
//
// La source est l'indicateur de la lecture de l'équipe alliée (domain.AllyParticipant.NotPlayed, prédicat
// commun sqlfrag.SQLParticipantFantome). Ce type est la porte par laquelle les calculs par membre le lisent ;
// les calculs de la population (matchs de la session, composition, totaux de l'équipe) ne le lisent pas.
package teammates

import (
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/games/canonical"
)

// matchsSansJeu — par match, les membres de l'équipe alliée qui n'y ont pas joué. La valeur zéro (équipe
// alliée non lue) ne retire rien : chaque match est joué par chacun, comme avant la lecture de l'indicateur.
type matchsSansJeu struct {
	// principal : le xuid du joueur de la page, pour ses lignes de la population (domain.SquadMatchRow), qui
	// ne portent pas de xuid.
	principal string
	parMatch  map[string]map[string]struct{}
}

// matchsSansJeuDe indexe les lignes de l'équipe alliée qui portent l'indicateur « n'a pas joué ».
func matchsSansJeuDe(principal string, allies []domain.AllyParticipant) matchsSansJeu {
	m := matchsSansJeu{principal: principal}
	for _, a := range allies {
		if !a.NotPlayed || a.XUID == "" {
			continue
		}
		if m.parMatch == nil {
			m.parMatch = map[string]map[string]struct{}{}
		}
		if m.parMatch[a.MatchID] == nil {
			m.parMatch[a.MatchID] = map[string]struct{}{}
		}
		m.parMatch[a.MatchID][a.XUID] = struct{}{}
	}
	return m
}

// aJoue est faux seulement quand l'équipe alliée lue dit que xuid n'a pas joué matchID. Équipe non lue,
// match absent de la lecture ou xuid inconnu : joué (rien n'est retiré sans la preuve de la lecture).
func (m matchsSansJeu) aJoue(matchID, xuid string) bool {
	_, sansJeu := m.parMatch[matchID][xuid]
	return !sansJeu
}

// principalAJoue : aJoue pour le joueur de la page.
func (m matchsSansJeu) principalAJoue(matchID string) bool { return m.aJoue(matchID, m.principal) }

// matchsJoues rend le nombre de matchs de `matchs` que xuid a joués : tous, moins ceux où l'équipe alliée
// lue le dit inscrit sans avoir joué. Ne dépend pas des lignes que la base du joueur porte pour ces matchs.
func (m matchsSansJeu) matchsJoues(xuid string, matchs map[string]struct{}) int {
	n := len(matchs)
	for id := range matchs {
		if !m.aJoue(id, xuid) {
			n--
		}
	}
	return n
}

// lignesJouees rend les lignes canoniques d'un membre sans celles des matchs qu'il n'a pas joués. La tranche
// reçue n'est jamais modifiée (les lectures de la page la partagent entre les blocs) : sans ligne à retirer,
// elle est rendue telle quelle, sinon une nouvelle tranche.
func (m matchsSansJeu) lignesJouees(rows []canonical.PlayerMatchRow) []canonical.PlayerMatchRow {
	if len(m.parMatch) == 0 {
		return rows
	}
	var out []canonical.PlayerMatchRow
	for i, r := range rows {
		if m.aJoue(r.Summary.MatchID, r.Self.Identity.XUID) {
			if out != nil {
				out = append(out, r)
			}
			continue
		}
		if out == nil {
			out = append(make([]canonical.PlayerMatchRow, 0, len(rows)-1), rows[:i]...)
		}
	}
	if out == nil {
		return rows
	}
	return out
}

// partagesJoues rend les matchs partagés du bandeau sans les lignes des membres qui n'y ont pas joué : le
// match reste dans le bandeau pour les autres membres. Le xuid d'un membre se lit dans gtToXUID, à défaut
// sur sa ligne. Un membre qui n'a joué AUCUN des matchs garde ses lignes : sa carte reste au bandeau (le
// client y lit le xuid du joueur principal), avec les mesures nulles du jeu planté. Les matchs reçus ne
// sont pas modifiés.
func (m matchsSansJeu) partagesJoues(shared []domain.SquadSharedMatch, gtToXUID map[string]string) []domain.SquadSharedMatch {
	if len(m.parMatch) == 0 {
		return shared
	}
	xuidDe := func(gt string, row canonical.PlayerMatchRow) string {
		if x := gtToXUID[gt]; x != "" {
			return x
		}
		return row.Self.Identity.XUID
	}
	aJoueUnMatch := map[string]bool{}
	for _, sm := range shared {
		for gt, row := range sm.Players {
			if m.aJoue(sm.MatchID, xuidDe(gt, row)) {
				aJoueUnMatch[gt] = true
			}
		}
	}
	out := make([]domain.SquadSharedMatch, 0, len(shared))
	for _, sm := range shared {
		joues := make(map[string]canonical.PlayerMatchRow, len(sm.Players))
		for gt, row := range sm.Players {
			if !aJoueUnMatch[gt] || m.aJoue(sm.MatchID, xuidDe(gt, row)) {
				joues[gt] = row
			}
		}
		sm.Players = joues
		out = append(out, sm)
	}
	return out
}
