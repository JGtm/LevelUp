package duckdb

// role_timeline_repo_test.go — LES RÔLES DANS LE TEMPS SE LISENT SUR LA VUE `_latest`, BORNÉS (ADR 0026,
// ADR 0036). Base `:memory:` migrée (les vraies migrations shared, donc la vraie vue). Ce que chaque
// test verrouille :
//   - la lecture ne rend que la DERNIÈRE PASSE ENTIÈRE de chaque match ;
//   - un match non mesuré n'entre pas dans les temps par rôle : jamais un zéro ;
//   - la passe d'UN match se lit entière, refus compris ; aucune passe = port.ErrNotFound ;
//   - table absente : games.ErrCapabilityNotSupported.

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"levelup/go-api/internal/analysis/roletimeline"
	"levelup/go-api/internal/games"
	"levelup/go-api/internal/port"
)

// poserLigneRole écrit UNE ligne de `match_role_timeline` : `cols` et `vals` sont les colonnes propres
// à la nature de la ligne.
func poserLigneRole(t *testing.T, pdb *PlayerDB, match, pass, written, kind string, measured bool, reason string,
	measuredMS int64, cols string, vals ...any) {
	t.Helper()
	marques := ""
	for range vals {
		marques += ", ?"
	}
	args := append([]any{match, pass, written, kind, measured, reason, measuredMS}, vals...)
	tacExec(t, pdb, `INSERT INTO match_role_timeline
		(match_id, decode_pass, written_at, row_kind, measured, unmeasured_reason, measured_ms,
		 doc_schema, calc_rev, slice_ms, estimated`+cols+`)
		VALUES (?, ?, CAST(? AS TIMESTAMP), ?, ?, ?, ?, 128, 1, 30000, false`+marques+`)`, args...)
}

// passeRoles : une passe mesurée de 60 s, deux tranches, deux joueurs.
func passeRoles(t *testing.T, pdb *PlayerDB, match, pass, written string, mvpA int64) {
	t.Helper()
	poserLigneRole(t, pdb, match, pass, written, "match", true, "", 60_000, "")
	poserLigneRole(t, pdb, match, pass, written, "player", true, "", 60_000,
		", xuid, mvp_ms, lvp_ms, ranked_ms, joined_ms", "A", mvpA, 60_000-mvpA, 60_000, 0)
	poserLigneRole(t, pdb, match, pass, written, "player", true, "", 60_000,
		", xuid, mvp_ms, lvp_ms, ranked_ms, joined_ms", "B", 60_000-mvpA, mvpA, 60_000, 0)
	poserLigneRole(t, pdb, match, pass, written, "slice", true, "", 60_000,
		", slice_index, start_ms, end_ms, mvp_xuid, lvp_xuid", 0, 0, 30_000, "A", "B")
	poserLigneRole(t, pdb, match, pass, written, "slice", true, "", 60_000,
		", slice_index, start_ms, end_ms, mvp_xuid, lvp_xuid", 1, 30_000, 60_000, "A", nil)
}

func corpusRoles(t *testing.T, pdb *PlayerDB) {
	t.Helper()
	passeRoles(t, pdb, "m1", "p1", lsrAncien, 0)
	passeRoles(t, pdb, "m1", "p2", lsrCourant, 60_000)
	poserLigneRole(t, pdb, "m2", "p2", lsrCourant, "match", false, "kickoff_unmeasured", 0, "")
	for i := 0; i < 8; i++ {
		passeRoles(t, pdb, "m9", fmt.Sprintf("p%d", i), lsrCourant, 1)
	}
}

func TestRoleTimelineRepo_LoadRoleTime_DernierePasseEtBorne(t *testing.T) {
	b := newBaseNotee(t)
	corpusRoles(t, b.pdb)
	b.carnet.vider()

	got, err := NewRoleTimelineRepo(b.pdb).LoadRoleTime(context.Background(), []string{"m1", "m2"}, []string{"A"})
	if err != nil {
		t.Fatalf("LoadRoleTime : %v", err)
	}
	// Fenêtre : les lignes des deux matchs demandés seulement (m1 : 10, m2 : 1), que m9 ne grossit pas.
	exigerFenetresBornees(t, b, "LoadRoleTime", 11, 1)
	if a := got["m1"]["A"]; a.MVPMS != 60_000 || a.LVPMS != 0 || a.RankedMS != 60_000 {
		t.Errorf("m1/A = %+v, attendu la passe courante (60 s MVP)", a)
	}
	if _, ok := got["m1"]["B"]; ok {
		t.Error("B n'est pas demandé et il est rendu")
	}
	if _, ok := got["m2"]; ok {
		t.Error("m2 non mesuré est rendu : jamais un zéro")
	}
	if _, ok := got["m9"]; ok {
		t.Error("m9, hors de la liste, est lu")
	}
}

func TestRoleTimelineRepo_LoadMatchRoles(t *testing.T) {
	b := newBaseNotee(t)
	corpusRoles(t, b.pdb)
	repo := NewRoleTimelineRepo(b.pdb)
	ctx := context.Background()

	m1, err := repo.LoadMatchRoles(ctx, "m1")
	if err != nil {
		t.Fatalf("LoadMatchRoles m1 : %v", err)
	}
	if !m1.Measured || m1.CalcRev != 1 || m1.SliceMS != 30_000 || m1.MeasuredMS != 60_000 ||
		len(m1.Slices) != 2 || len(m1.Players) != 2 {
		t.Fatalf("m1 = %+v", m1)
	}
	if s := m1.Slices[1]; s.Index != 1 || s.StartMS != 30_000 || s.MVPXUID != "A" || s.LVPXUID != "" {
		t.Errorf("tranche 1 = %+v, attendu MVP A et aucun LVP", s)
	}
	m2, err := repo.LoadMatchRoles(ctx, "m2")
	if err != nil || m2.Measured || m2.Reason != roletimeline.ReasonKickoffUnmeasured || len(m2.Slices) != 0 {
		t.Errorf("m2 = %+v, %v : attendu le refus, sans tranche", m2, err)
	}
	if _, err := repo.LoadMatchRoles(ctx, "absent"); !errors.Is(err, port.ErrNotFound) {
		t.Errorf("match sans passe : %v, attendu port.ErrNotFound", err)
	}
}

func TestRoleTimelineRepo_TableAbsente(t *testing.T) {
	b := newBaseNotee(t)
	tacExec(t, b.pdb, `DROP VIEW match_role_timeline_latest`)
	repo := NewRoleTimelineRepo(b.pdb)
	if _, err := repo.LoadRoleTime(context.Background(), []string{"m1"}, nil); !errors.Is(err, games.ErrCapabilityNotSupported) {
		t.Errorf("LoadRoleTime : %v, attendu games.ErrCapabilityNotSupported", err)
	}
	if _, err := repo.LoadMatchRoles(context.Background(), "m1"); !errors.Is(err, games.ErrCapabilityNotSupported) {
		t.Errorf("LoadMatchRoles : %v, attendu games.ErrCapabilityNotSupported", err)
	}
}

func TestRoleTimelineRepo_LoadRolePasses(t *testing.T) {
	b := newBaseNotee(t)
	corpusRoles(t, b.pdb)
	repo := NewRoleTimelineRepo(b.pdb)
	got, err := repo.LoadRolePasses(context.Background(), []string{"m1", "m2", "absent"})
	if err != nil {
		t.Fatalf("LoadRolePasses : %v", err)
	}
	if len(got) != 2 || !got["m1"] {
		t.Errorf("passes = %v, attendu m1 mesuré", got)
	}
	if mesure, ok := got["m2"]; !ok || mesure {
		t.Errorf("m2 : %v présent=%v, attendu une passe non mesurée", mesure, ok)
	}
	if _, ok := got["absent"]; ok {
		t.Error("un match sans passe ne figure pas au résultat")
	}
	tacExec(t, b.pdb, `DROP VIEW match_role_timeline_latest`)
	if _, err := repo.LoadRolePasses(context.Background(), []string{"m1"}); !errors.Is(err, games.ErrCapabilityNotSupported) {
		t.Errorf("table absente : %v, attendu games.ErrCapabilityNotSupported", err)
	}
}
