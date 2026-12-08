//go:build integration

package replayartifacts

// perfect_film_integration_test.go — LE BADGE ET LA DERNIÈRE TRANCHE DES RÔLES CONCORDENT : sur une base
// migrée, le résumé d'usage range les éliminations parfaites du film, la lecture du tableau final (celle du
// badge) les préfère à `medals_earned`, et la dernière tranche écrite par la projection des rôles — préparée
// AVANT que le résumé de la même passe ne soit écrit — donne le même MVP et le même LVP.

import (
	"context"
	"testing"

	"levelup/go-api/internal/analysis"
	"levelup/go-api/internal/platform/duckdb"
)

func TestParfaitesDuFilm_BadgeEtDerniereTrancheConcordent(t *testing.T) {
	const match = "0000ff10"
	db, d, _ := lsLot(t, match, lsPairSlay, lsDuree)
	for _, p := range []struct {
		xuid          string
		kills, deaths int
	}{{"a", 10, 5}, {"b", 8, 2}} {
		if _, err := db.Exec(`INSERT INTO match_participants (match_id, xuid, team_id, kills, deaths, assists)
			VALUES (?, ?, 0, ?, ?, 0)`, match, p.xuid, p.kills, p.deaths); err != nil {
			t.Fatalf("insert participant: %v", err)
		}
	}
	// La base donne une élimination parfaite à b : sans le film, b est MVP.
	if _, err := db.Exec(`INSERT INTO medals_earned (match_id, xuid, medal_name_id, count) VALUES (?, 'b', 1512363953, 1)`,
		match); err != nil {
		t.Fatalf("insert medals_earned: %v", err)
	}
	avant, err := duckdb.LireTableauFinal(context.Background(), db, "halo_infinite", match)
	if err != nil {
		t.Fatalf("tableau avant: %v", err)
	}
	if ext := analysis.ComputeMVPLVP(avant); ext.MVPXUID != "b" {
		t.Fatalf("avant le film : MVP %q, attendu b", ext.MVPXUID)
	}

	// Le film : a deux éliminations parfaites, b une.
	doc := rlDocument()
	doc.MatchID = match
	pfMedailles(doc, map[string]int{"a": 2, "b": 1})
	chemin := vhPoser(t, d.RepoRoot, match, *doc)

	ctx := context.Background()
	b := &bilanDerivations{}
	lus := lireArtefacts(ctx, d, []ArtefactRange{{MatchID: match, Path: chemin}})
	if len(lus) != 1 {
		t.Fatalf("%d artefact(s) lu(s), attendu 1", len(lus))
	}
	// L'ordre de Deriver : les rôles sont lus et projetés AVANT l'écriture du résumé d'usage.
	roles := preparerRoles(ctx, d, b, lus)
	persisterResumesUsage(ctx, d, b, lus)
	ecrireRoles(ctx, d, b, roles)

	apres, err := duckdb.LireTableauFinal(ctx, db, "halo_infinite", match)
	if err != nil {
		t.Fatalf("tableau après: %v", err)
	}
	badge := analysis.ComputeMVPLVP(apres)
	var mvp, lvp string
	if err := db.QueryRow(`SELECT mvp_xuid, lvp_xuid FROM match_role_timeline_latest
		WHERE match_id = ? AND row_kind = 'slice' ORDER BY slice_index DESC LIMIT 1`, match).Scan(&mvp, &lvp); err != nil {
		t.Fatalf("dernière tranche: %v", err)
	}
	if badge.MVPXUID != "a" || badge.LVPXUID != "b" {
		t.Errorf("badge après le film : MVP %q LVP %q, attendu a et b", badge.MVPXUID, badge.LVPXUID)
	}
	if mvp != badge.MVPXUID || lvp != badge.LVPXUID {
		t.Errorf("dernière tranche MVP %q LVP %q, badge MVP %q LVP %q : attendu la concordance",
			mvp, lvp, badge.MVPXUID, badge.LVPXUID)
	}
}
