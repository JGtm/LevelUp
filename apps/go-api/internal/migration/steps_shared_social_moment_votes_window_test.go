//go:build cgo

package migration

import "testing"

// Un rejet déjà rangé (table d'avant la fenêtre) garde sa ligne, sans fenêtre ; la vue `_latest` expose les deux colonnes ;
// la migration se rejoue sans effet ; un nouveau rejet range sa fenêtre par un INSERT de plus.
func TestMomentVotesWindow_AjouteLaFenetreSansToucherLesRejetsRanges(t *testing.T) {
	db := openTmpDB(t)
	if err := applyHighlightMomentVotes(db); err != nil {
		t.Fatalf("table d'origine: %v", err)
	}
	mustExec(t, db, `INSERT INTO highlight_moment_votes_history (voter_slug, match_id, moment_id, xuid, vote)
		VALUES ('jgtm', '0edb8512-1111', 'ancien', '1001', 'nul')`)

	if err := applyHighlightMomentVotesWindow(db); err != nil {
		t.Fatalf("migration: %v", err)
	}
	if err := applyHighlightMomentVotesWindow(db); err != nil {
		t.Fatalf("migration rejouée: %v", err)
	}
	mustExec(t, db, `INSERT INTO highlight_moment_votes_history
		(voter_slug, match_id, moment_id, xuid, vote, window_start_ms, window_end_ms)
		VALUES ('jgtm', '0edb8512-1111', 'recent', '1001', 'nul', 6000, 8000)`)

	rows, err := db.Query(`SELECT moment_id, window_start_ms, window_end_ms FROM highlight_moment_votes_latest ORDER BY id`)
	if err != nil {
		t.Fatalf("vue: %v", err)
	}
	defer rows.Close()
	type row struct {
		id         string
		start, end *int64
	}
	var got []row
	for rows.Next() {
		var r row
		if err := rows.Scan(&r.id, &r.start, &r.end); err != nil {
			t.Fatal(err)
		}
		got = append(got, r)
	}
	if len(got) != 2 {
		t.Fatalf("lignes de la vue = %d, attendu 2", len(got))
	}
	if got[0].id != "ancien" || got[0].start != nil || got[0].end != nil {
		t.Errorf("l'ancien rejet doit rester sans fenêtre : %+v", got[0])
	}
	if got[1].id != "recent" || got[1].start == nil || *got[1].start != 6000 || got[1].end == nil || *got[1].end != 8000 {
		t.Errorf("le nouveau rejet doit porter sa fenêtre : %+v", got[1])
	}
}

// Un arrêt entre les deux ALTER laisse window_start_ms seule : la migration rejouée ajoute window_end_ms et recrée la vue
// avec les deux colonnes (un garde sur window_start_ms seule les laisserait absentes pour toujours).
func TestMomentVotesWindow_EtatPartielSansWindowEnd_EstCompleteAuRejeu(t *testing.T) {
	db := openTmpDB(t)
	if err := applyHighlightMomentVotes(db); err != nil {
		t.Fatalf("table d'origine: %v", err)
	}
	mustExec(t, db, `ALTER TABLE highlight_moment_votes_history ADD COLUMN window_start_ms BIGINT`)

	if err := applyHighlightMomentVotesWindow(db); err != nil {
		t.Fatalf("migration sur état partiel: %v", err)
	}
	for _, col := range []string{"window_start_ms", "window_end_ms"} {
		if ok, err := columnExists(db, "highlight_moment_votes_history", col); err != nil || !ok {
			t.Errorf("colonne %s de l'historique absente (err %v)", col, err)
		}
	}
	rows, err := db.Query(`SELECT window_start_ms, window_end_ms FROM highlight_moment_votes_latest`)
	if err != nil {
		t.Fatalf("la vue _latest n'expose pas les deux colonnes : %v", err)
	}
	_ = rows.Close()
}
