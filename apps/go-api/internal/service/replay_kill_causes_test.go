package service

// replay_kill_causes_test.go — les causes des frags rangees a cote du rejeu ne se servent que par le document complet
// de la scene 3D (replay_full_document_test.go) ; le document 2D de la page ne les porte jamais.

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"levelup/go-api/internal/domain/replaydoc"
	"levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/replayartifact"

	"github.com/JGtm/halo-infinite-film-decoder/replay"
)

const matchCauses = "0000c0a1"

func causesDuTest() []replaydoc.KillCause {
	return []replaydoc.KillCause{
		{FeedMs: 1200, Killer: "111", Victim: "222", Class: "weapon", Category: "Headshot"},
		{FeedMs: 4800, Killer: "222", Class: "melee"},
	}
}

// racineAvecRejeu range un artefact valide pour `matchCauses` et rend la racine du depot.
func racineAvecRejeu(t *testing.T) string {
	t.Helper()
	doc := replay.ReplayDocument{
		SchemaVersion: replay.SchemaVersion, MatchID: matchCauses, TitleSlug: title.DefaultSlug,
		FrameIntervalMS: 50, FrameCount: 10, Tracks: []replay.Track{{XUID: "111"}, {XUID: "222"}},
	}
	raw, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return artefactAt(t, title.DefaultSlug, matchCauses, string(raw))
}

func poserLesCauses(t *testing.T, root string, causes []replaydoc.KillCause) {
	t.Helper()
	path := title.NewPathResolver(root).KillCausesPath(title.DefaultSlug, matchCauses)
	if err := replayartifact.WriteKillCauses(context.Background(), path, causes); err != nil {
		t.Fatal(err)
	}
}

// serviEnOctets : le document servi, encode comme le handler l'encode (le corps est `replaydoc.ReplayDocument`).
func serviEnOctets(t *testing.T, root string, opts ...ReplayOption) []byte {
	t.Helper()
	got, err := NewReplayService(title.DefaultSlug, root, nil, nil, opts...).GetReplay(context.Background(), matchCauses)
	if err != nil {
		t.Fatalf("GetReplay : %v", err)
	}
	raw, err := json.Marshal(got.ReplayDocument)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

// Le document 2D que la page lit ne porte jamais les causes des frags, fichier présent ou non : la scène les lit dans le
// document complet.
func TestKillCauses_LeDocument2DNeLesPorteJamais(t *testing.T) {
	root := racineAvecRejeu(t)
	base := serviEnOctets(t, root)
	poserLesCauses(t, root, causesDuTest())
	avec := serviEnOctets(t, root)
	if string(avec) != string(base) {
		t.Errorf("un fichier de causes change le document 2D :\n%s\n%s", base, avec)
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(avec, &m); err != nil {
		t.Fatal(err)
	}
	if _, ok := m["killCauses"]; ok {
		t.Error("la cle killCauses est dans le document 2D")
	}
}

// Un fichier de causes illisible se journalise et le document complet se sert sans elles, à l'octet de l'artefact.
func TestKillCauses_FichierIllisibleSeSertSansLesCauses(t *testing.T) {
	root := racineAvecRejeu(t)
	path := title.NewPathResolver(root).KillCausesPath(title.DefaultSlug, matchCauses)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("pas du gzip"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := completEnOctets(t, root); string(got) != string(stocke(t, root)) {
		t.Errorf("un fichier de causes illisible change le document complet :\n%s", got)
	}
}
