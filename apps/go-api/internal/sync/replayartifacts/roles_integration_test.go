//go:build integration

package replayartifacts

// roles_integration_test.go — LES RÔLES DANS LE TEMPS, DE L'ARTEFACT À LA VUE `_latest`, sur une
// VRAIE base migrée (registre et tableau final garnis) et un VRAI artefact rangé.

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"

	titlePkg "levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/games"
	"levelup/go-api/internal/platform/duckdb"
)

// rlLot : base migrée, registre et tableau final (b MVP, a LVP), artefact rangé, Deps du fil de l'eau.
func rlLot(t *testing.T, matchID string) (*sql.DB, Deps, string) {
	t.Helper()
	db, d, _ := lsLot(t, matchID, lsPairSlay, lsDuree)
	for _, p := range []struct {
		xuid          string
		kills, deaths int
	}{{"a", 3, 5}, {"b", 6, 1}} {
		if _, err := db.Exec(`INSERT INTO match_participants (match_id, xuid, team_id, kills, deaths, assists)
			VALUES (?, ?, 0, ?, ?, 0)`, matchID, p.xuid, p.kills, p.deaths); err != nil {
			t.Fatalf("insert participant: %v", err)
		}
	}
	doc := rlDocument()
	doc.MatchID = matchID
	return db, d, vhPoser(t, d.RepoRoot, matchID, *doc)
}

func rlFamille(t *testing.T, d Deps, b *bilanDerivations, chemin, matchID string) {
	t.Helper()
	ctx := context.Background()
	lus := lireArtefacts(ctx, d, []ArtefactRange{{MatchID: matchID, Path: chemin}})
	if len(lus) != 1 {
		t.Fatalf("%d artefact(s) lu(s), attendu 1", len(lus))
	}
	ecrireRoles(ctx, d, b, preparerRoles(ctx, d, b, lus))
}

func TestRoles_EcritLaPasseEtLaDerniereTrancheEgaleLeBadge(t *testing.T) {
	db, d, chemin := rlLot(t, "0000ff01")
	rlFamille(t, d, &bilanDerivations{}, chemin, "0000ff01")
	var measured bool
	var rev, tranches int
	var mvp, lvp string
	if err := db.QueryRow(`SELECT measured, calc_rev FROM match_role_timeline_latest
		WHERE match_id = '0000ff01' AND row_kind = 'match'`).Scan(&measured, &rev); err != nil {
		t.Fatalf("ligne match: %v", err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM match_role_timeline_latest
		WHERE match_id = '0000ff01' AND row_kind = 'slice'`).Scan(&tranches); err != nil {
		t.Fatalf("tranches: %v", err)
	}
	if err := db.QueryRow(`SELECT mvp_xuid, lvp_xuid FROM match_role_timeline_latest
		WHERE match_id = '0000ff01' AND row_kind = 'slice' ORDER BY slice_index DESC LIMIT 1`).Scan(&mvp, &lvp); err != nil {
		t.Fatalf("dernière tranche: %v", err)
	}
	if !measured || tranches != 20 || mvp != "b" || lvp != "a" {
		t.Errorf("mesurée=%v tranches=%d dernière tranche MVP %q LVP %q, attendu 20 tranches et le badge (b, a)",
			measured, tranches, mvp, lvp)
	}
	revs, err := duckdb.ReadRoleTimelineRevs(context.Background(), db)
	if err != nil || revs["0000ff01"] != rev || rev < 1 {
		t.Errorf("révisions = %v, %v : attendu la révision écrite (%d)", revs, err, rev)
	}
}

func TestRoles_DocumentSansCourbesSEcritNonMesure(t *testing.T) {
	db, d, _ := rlLot(t, "0000ff02")
	doc := lsDocument()
	doc.MatchID = "0000ff02"
	chemin := vhPoser(t, d.RepoRoot, "0000ff02", *doc)
	rlFamille(t, d, &bilanDerivations{}, chemin, "0000ff02")
	var measured bool
	var reason string
	var n int
	if err := db.QueryRow(`SELECT measured, unmeasured_reason FROM match_role_timeline_latest
		WHERE match_id = '0000ff02'`).Scan(&measured, &reason); err != nil {
		t.Fatalf("lecture: %v", err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM match_role_timeline_latest WHERE match_id = '0000ff02'`).Scan(&n); err != nil {
		t.Fatalf("comptage: %v", err)
	}
	if measured || reason != "score_missing" || n != 1 {
		t.Errorf("mesurée=%v raison=%q lignes=%d, attendu la seule ligne match « score_missing »", measured, reason, n)
	}
}

func TestRoles_MatchSansTableauNEstNiProjeteNiMarque(t *testing.T) {
	db, d, chemin := rlLot(t, "0000ff03")
	if _, err := db.Exec(`DELETE FROM match_participants WHERE match_id = '0000ff03'`); err != nil {
		t.Fatalf("delete: %v", err)
	}
	b := &bilanDerivations{}
	rlFamille(t, d, b, chemin, "0000ff03")
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM match_role_timeline_latest WHERE match_id = '0000ff03'`).Scan(&n); err != nil {
		t.Fatalf("comptage: %v", err)
	}
	if n != 0 || !b.aEchoue("0000ff03") {
		t.Errorf("%d ligne(s) écrite(s), échec au bilan = %v : attendu 0 et vrai", n, b.aEchoue("0000ff03"))
	}
}

func TestRoles_SansLaCapabilityRienNEstEcrit(t *testing.T) {
	db, d, chemin := rlLot(t, "0000ff04")
	p := filepath.Join(d.RepoRoot, "config", "titles", titlePkg.DefaultSlug, "mappings", "capabilities.toml")
	blob, err := os.ReadFile(p) //nolint:gosec // racine de test
	if err != nil {
		t.Fatalf("lecture capabilities: %v", err)
	}
	var out []string
	for _, l := range strings.Split(string(blob), "\n") {
		if !strings.Contains(l, string(games.CapFilmRoleTimeline)) {
			out = append(out, l)
		}
	}
	if err := os.WriteFile(p, []byte(strings.Join(out, "\n")), 0o600); err != nil {
		t.Fatalf("écriture capabilities: %v", err)
	}
	b := &bilanDerivations{}
	rlFamille(t, d, b, chemin, "0000ff04")
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM match_role_timeline_latest`).Scan(&n); err != nil {
		t.Fatalf("comptage: %v", err)
	}
	if n != 0 || b.aEchoue("0000ff04") {
		t.Errorf("%d ligne(s) écrite(s), échec = %v : attendu aucune ligne et aucun échec (titre sans la clé)",
			n, b.aEchoue("0000ff04"))
	}
}
