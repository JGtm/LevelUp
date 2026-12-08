package replayartifacts

// perfect_film.go — LES ÉLIMINATIONS PARFAITES TELLES QUE LE FILM LES DONNE (décision D-19).
//
// Le badge de fin de match (MVP / LVP) compte les éliminations parfaites de chaque joueur. La table
// `medals_earned` en omet pour une partie des joueurs ; le film les porte toutes. La règle : le film
// quand il est lisible, `medals_earned` sinon.
//
// UN SEUL POINT DE DÉCISION CÔTÉ FILM, [PerfectKillsDuFilm], pour ses deux usages :
//   - le résumé d'usage range ces comptes (`match_usage_players.perfect_kills`, drapeau
//     `match_usage_films.perfect_read`), que la lecture du tableau final (Q12 et tableaux réduits,
//     platform/duckdb) préfère à `medals_earned` : c'est ce que lisent le badge de la page du match,
//     celui de l'historique et la dernière tranche des rôles dans le temps ;
//   - la projection des rôles ([ProjeterRoles]) l'applique au tableau final qu'elle a lu AVANT que le
//     résumé d'usage de la même passe ne soit écrit : sa dernière tranche égale le badge.

import (
	"levelup/go-api/internal/domain"

	"github.com/JGtm/halo-infinite-film-decoder/replay"
)

// PerfectKillsDuFilm rend, par joueur, le nombre d'éliminations parfaites que le film porte, et si le
// film les rend lisibles. Lisible = le calque des médailles est lu, aucune médaille n'a été écartée
// (origine inconnue, avant la première image, après la dernière) et aucune n'est restée sans nom : une
// médaille écartée ou sans nom lisible pourrait être une élimination parfaite, le compte ne serait plus
// une mesure. Une médaille sans xuid est ignorée (aucune ligne de joueur anonyme n'entre au résumé). Illisible : (nil, false), et l'appelant
// retombe sur `medals_earned`. Lisible : un joueur absent de la carte a zéro.
func PerfectKillsDuFilm(doc *replay.ReplayDocument) (map[string]int, bool) {
	if doc == nil || doc.Coverage == nil || doc.Coverage.Medals == nil {
		return nil, false
	}
	cov := doc.Coverage.Medals
	if cov.NoOrigin+cov.BeforeOrigin+cov.AfterEnd > 0 || cov.Decoded != cov.Published || cov.UnknownName > 0 {
		return nil, false
	}
	out := map[string]int{}
	for _, m := range doc.Medals {
		if m.Name == medailleParfaite && m.XUID != "" {
			out[m.XUID]++
		}
	}
	return out, true
}

// appliquerParfaitesDuFilm remplace, dans les lignes du tableau final, les éliminations parfaites par
// celles du film quand il les rend lisibles. Rend une copie ; le tableau reçu n'est pas modifié.
func appliquerParfaitesDuFilm(tableau []domain.ScoreboardRaw, doc *replay.ReplayDocument) []domain.ScoreboardRaw {
	film, lisible := PerfectKillsDuFilm(doc)
	if !lisible {
		return tableau
	}
	out := make([]domain.ScoreboardRaw, len(tableau))
	copy(out, tableau)
	for i := range out {
		out[i].PerfectKills = film[out[i].XUID]
	}
	return out
}
