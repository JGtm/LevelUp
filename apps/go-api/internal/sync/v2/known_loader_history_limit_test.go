// Package v2 — known_loader_history_limit_test.go : la fin d'historique rangée sous une limite ne vaut que pour
// les limites qu'elle couvre ; élargir la limite rouvre le rattrapage au cycle suivant.
package v2

import (
	"context"
	"database/sql"
	"testing"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/sync/historystate"
)

func TestKnownLoaderV2_LimiteElargieRouvreLeRattrapage(t *testing.T) {
	last := func(n int) domain.HistoryLimit { return domain.HistoryLimit{Kind: domain.HistoryLimitLast, Matches: n} }
	all := domain.HistoryLimit{Kind: domain.HistoryLimitAll}
	for _, c := range []struct {
		name            string
		rangee, choisie domain.HistoryLimit
		wantIncomplete  bool
	}{
		{"même limite : complet", last(100), last(100), false},
		{"limite resserrée : le rattrapage reparcourt, sans rien récupérer", last(100), last(40), true},
		{"limite élargie : le rattrapage reprend", last(100), last(300), true},
		{"limite levée : le rattrapage reprend", last(100), all, true},
		{"fin vue sans limite, limite choisie ensuite : reparcourt", all, last(10), true},
	} {
		t.Run(c.name, func(t *testing.T) {
			ctx := context.Background()
			playerDB, _ := setupTestPlayerDB(t, nil)
			if _, err := playerDB.SQLDb().Exec(`CREATE TABLE sync_meta (key VARCHAR PRIMARY KEY, value VARCHAR, updated_at TIMESTAMP)`); err != nil {
				t.Fatal(err)
			}
			if !historystate.MarkComplete(ctx, playerDB.SQLDb(), "alice", c.rangee) {
				t.Fatal("MarkComplete")
			}
			sharedDB := setupTestSharedDB(t, map[string][]string{"999": {"m1"}})
			opener := func(context.Context, string) (*sql.DB, func(), error) { return playerDB.SQLDb(), func() {}, nil }
			st, err := NewKnownLoader(opener, SharedBorrower(nil, func() *sql.DB { return sharedDB })).
				LoadKnown(ctx, PlayerProfile{Gamertag: "alice", XUID: "999", HistoryLimit: c.choisie})
			if err != nil {
				t.Fatalf("LoadKnown: %v", err)
			}
			if st.History.Incomplete != c.wantIncomplete || st.History.Unreadable {
				t.Errorf("Incomplete = %v, Unreadable = %v, want %v, faux", st.History.Incomplete, st.History.Unreadable, c.wantIncomplete)
			}
		})
	}
}
