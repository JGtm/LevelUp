package main

import (
	"fmt"
	"regexp"
	"strings"

	"levelup/go-api/internal/platform/duckdb"
)

// apiRow est la ligne de match_participants d'un joueur.
type apiRow struct {
	fired, hit int
}

// modeInfo décrit le mode d'un match d'après match_registry.pair_name.
type modeInfo struct{ jeu, famille string }

const (
	familleFiesta    = "fiesta"
	familleClassique = "classique"
	familleInconnue  = "inconnue"
)

var prefixeJeu = regexp.MustCompile(`^[A-Za-z]+:`)

// classifyMode applique la définition du plan : jeu = pair_name avant " on ",
// sans préfixe "Xxx:" ; famille fiesta si pair_name contient « fiesta ».
func classifyMode(pairName string) modeInfo {
	jeu := prefixeJeu.ReplaceAllString(strings.SplitN(pairName, " on ", 2)[0], "")
	fam := familleClassique
	if strings.Contains(strings.ToLower(pairName), "fiesta") {
		fam = familleFiesta
	}
	return modeInfo{jeu: jeu, famille: fam}
}

// isSlayerClassique : « slayer classique » = jeu Slayer ou Team Slayer.
func isSlayerClassique(jeu string) bool { return jeu == "Slayer" || jeu == "Team Slayer" }

// normXuid ne garde que les chiffres (l'API peut écrire xuid(NNN)).
func normXuid(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, s)
}

// loadDB lit, en lecture seule, les chiffres de l'API et le mode de chaque match.
func loadDB(path string) (map[string]apiRow, map[string]modeInfo, error) {
	db, closeDB, err := duckdb.OpenReadForQuery(path)
	if err != nil {
		return nil, nil, fmt.Errorf("ouverture %s: %w", path, err)
	}
	defer closeDB()
	api := map[string]apiRow{}
	rows, err := db.Query(`SELECT match_id, CAST(xuid AS VARCHAR), COALESCE(shots_fired,0), COALESCE(shots_hit,0) FROM match_participants`)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var m, x string
		var r apiRow
		if err := rows.Scan(&m, &x, &r.fired, &r.hit); err != nil {
			return nil, nil, err
		}
		api[m+"|"+normXuid(x)] = r
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	modes := map[string]modeInfo{}
	mr, err := db.Query(`SELECT match_id, COALESCE(pair_name,'') FROM match_registry`)
	if err != nil {
		return nil, nil, err
	}
	defer mr.Close()
	for mr.Next() {
		var m, pn string
		if err := mr.Scan(&m, &pn); err != nil {
			return nil, nil, err
		}
		modes[m] = classifyMode(pn)
	}
	return api, modes, mr.Err()
}
