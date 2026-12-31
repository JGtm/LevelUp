package sqlfrag

import (
	"fmt"
	"strings"
)

// SQLExcludedMatchIDs liste les matchs que le joueur a exclus de ses statistiques. Se lit sur la base du
// joueur. Texte unique des lecteurs du moteur de notes et des pages.
const SQLExcludedMatchIDs = `SELECT match_id FROM player_match_enrichment_latest WHERE COALESCE(is_excluded, FALSE) = TRUE`

// SQLMatchIDNotIn rend ` AND <matchIDCol> NOT IN ('id1','id2')`, ou "" pour une liste vide. Les
// identifiants sont posés en littéraux, quotes doublées ; le fragment traverse des
// gabarits fmt.Sprintf, un identifiant qui porterait un `%` est donc écarté (ceux de Halo sont des GUID).
func SQLMatchIDNotIn(matchIDCol string, ids []string) string {
	kept := make([]string, 0, len(ids))
	for _, id := range ids {
		if !strings.Contains(id, "%") {
			kept = append(kept, id)
		}
	}
	list := quotedIDList(kept)
	if list == "" {
		return ""
	}
	return fmt.Sprintf(" AND %s NOT IN (%s)", matchIDCol, list)
}

// IsSchemaMissing reconnaît les erreurs DuckDB « table introuvable » et « colonne introuvable ». Motifs
// littéraux et étroits : une erreur de disque ou de contention n'en est pas une.
func IsSchemaMissing(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "does not exist") ||
		strings.Contains(msg, "not found in FROM clause") ||
		strings.Contains(msg, "Catalog Error")
}
