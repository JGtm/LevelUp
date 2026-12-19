package service

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/platform/dbprofiles"
)

// La limite d'historique se range dans la fiche du couple (joueur, titre), validée et canonique ; une
// limite invalide ne touche pas au fichier ; revenir à « tout » efface les champs.
func TestSetTitleHistoryLimit_RangeValideEtCanonique(t *testing.T) {
	svc, repoRoot := newTitleSyncFixture(t)
	read := func() string {
		raw, err := os.ReadFile(filepath.Join(repoRoot, "db_profiles.json"))
		if err != nil {
			t.Fatal(err)
		}
		return string(raw)
	}

	if err := svc.SetTitleHistoryLimit("halo_5", "JGtm", domain.HistoryLimit{Kind: domain.HistoryLimitSince, Since: " 2026-03-01 "}); err != nil {
		t.Fatalf("depuis une date : %v", err)
	}
	if got := read(); !strings.Contains(got, `"history_limit": "since"`) || !strings.Contains(got, `"history_since": "2026-03-01"`) {
		t.Errorf("fiche halo_5 sans la limite rangée : %s", got)
	}
	// L'autre titre du joueur a sa propre limite.
	if err := svc.SetTitleHistoryLimit("halo_infinite", "JGtm", domain.HistoryLimit{Kind: domain.HistoryLimitLast, Matches: 150}); err != nil {
		t.Fatalf("derniers matchs : %v", err)
	}
	if got := read(); strings.Count(got, `"history_limit"`) != 2 || !strings.Contains(got, `"history_last_matches": 150`) {
		t.Errorf("deux limites attendues, une par titre : %s", got)
	}

	before := read()
	for _, bad := range []domain.HistoryLimit{
		{Kind: "hier"}, {Kind: domain.HistoryLimitSince, Since: "demain"}, {Kind: domain.HistoryLimitLast, Matches: 0},
		{Kind: domain.HistoryLimitLast, Matches: domain.HistoryLimitMaxMatches + 1},
	} {
		if err := svc.SetTitleHistoryLimit("halo_5", "JGtm", bad); !errors.Is(err, domain.ErrInvalidHistoryLimit) {
			t.Errorf("limite %+v : err = %v, want ErrInvalidHistoryLimit", bad, err)
		}
	}
	if read() != before {
		t.Error("une limite invalide a modifié db_profiles.json")
	}

	if err := svc.SetTitleHistoryLimit("halo_5", "JGtm", domain.HistoryLimit{Kind: domain.HistoryLimitAll}); err != nil {
		t.Fatal(err)
	}
	if got := read(); strings.Contains(got, "history_since") || strings.Count(got, `"history_limit"`) != 1 {
		t.Errorf("« tout » doit effacer la limite du titre : %s", got)
	}
	if err := svc.SetTitleHistoryLimit("halo_5", "Inconnu", domain.HistoryLimit{Kind: domain.HistoryLimitAll}); !errors.Is(err, dbprofiles.ErrEntryNotFound) {
		t.Errorf("joueur inconnu : %v", err)
	}
}
