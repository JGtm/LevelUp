//go:build integration

package main

// La selection du rattrapage saute un match seulement si sa passe porte les TROIS revisions de la
// facade du decodeur (journal des morts, grammaire, profil). Un changement de grammaire ou de
// profil peut alterer les faits sans que la revision du journal bouge : le match doit alors etre
// relu. Une passe ecrite avant la cle composee (revision du journal seule) est relue une fois.

import (
	"context"
	"strings"
	"testing"
	"time"

	"levelup/go-api/internal/domain/killscope"
	"levelup/go-api/internal/sync/killcollector"

	"github.com/JGtm/halo-infinite-film-decoder/decfilm"
)

func TestMatchsAJour_CleDesTroisRevisions(t *testing.T) {
	db := baseDeSelection(t)
	cas := map[string]string{
		"courant":            killcollector.KillSourceDecoderRev,
		"grammaire-changee":  strings.Replace(killcollector.KillSourceDecoderRev, decfilm.GrammarRev, "grammar-1999-01-01", 1),
		"profil-change":      strings.Replace(killcollector.KillSourceDecoderRev, decfilm.ProfileRev, "profile-1999-01-01", 1),
		"journal-change":     strings.Replace(killcollector.KillSourceDecoderRev, decfilm.Rev, "killsource-1999-01-01", 1),
		"avant-cle-composee": decfilm.Rev,
	}
	for id, rev := range cas {
		executer(t, db, `INSERT INTO match_kill_events (match_id, decode_pass, decoder_rev, time_ms,
			victim_gamertag, feed_present, assist_known, publishable, read_path, read_origin)
			VALUES (?, 'k1', ?, 1000, 'V', TRUE, TRUE, TRUE, ?, 'concordant-test')`,
			id, rev, killscope.ReadPathFilmWalk)
	}
	aJour, err := matchsAJour(context.Background(), db)
	if err != nil {
		t.Fatalf("matchsAJour: %v", err)
	}
	for id := range cas {
		if attendu := id == "courant"; aJour[id] != attendu {
			t.Errorf("%s : a jour = %v, attendu %v", id, aJour[id], attendu)
		}
	}
}

// Le film lu sans kill porte la meme cle composee.
func TestMatchsAJour_FilmSansKillCleDesTroisRevisions(t *testing.T) {
	db := baseDeSelection(t)
	quand := time.Date(2026, 12, 7, 8, 0, 0, 0, time.UTC)
	cas := map[string]string{
		"muet-courant":           killcollector.KillSourceDecoderRev,
		"muet-grammaire-changee": strings.Replace(killcollector.KillSourceDecoderRev, decfilm.GrammarRev, "grammar-1999-01-01", 1),
		"muet-profil-change":     strings.Replace(killcollector.KillSourceDecoderRev, decfilm.ProfileRev, "profile-1999-01-01", 1),
	}
	for id, rev := range cas {
		executer(t, db, `INSERT INTO match_registry (match_id, start_time, start_time_utc,
			killsource_sans_killfeed_rev) VALUES (?, ?, ?, ?)`, id, quand, quand, rev)
	}
	aJour, err := matchsAJour(context.Background(), db)
	if err != nil {
		t.Fatalf("matchsAJour: %v", err)
	}
	for id := range cas {
		if attendu := id == "muet-courant"; aJour[id] != attendu {
			t.Errorf("%s : a jour = %v, attendu %v", id, aJour[id], attendu)
		}
	}
}
