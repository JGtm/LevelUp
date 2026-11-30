package service

// replay_kill_causes_test.go — les causes des frags rangees a cote du rejeu s'ajoutent au document servi sous la cle
// `killCauses`, au bureau seulement ; un rejeu sans fichier, ou hors bureau, se sert a l'octet comme avant.

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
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

func TestKillCauses_SansFichierLeDocumentNeChangePas(t *testing.T) {
	root := racineAvecRejeu(t)
	sans := serviEnOctets(t, root)
	avecOption := serviEnOctets(t, root, WithReplayKillCauses())
	if string(sans) != string(avecOption) {
		t.Errorf("un rejeu sans fichier de causes se sert autrement avec l'option :\n%s\n%s", sans, avecOption)
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(avecOption, &m); err != nil {
		t.Fatal(err)
	}
	if _, ok := m["killCauses"]; ok {
		t.Error("la cle killCauses est presente sans fichier")
	}
}

func TestKillCauses_AvecFichierSeuleLaCleSAjoute(t *testing.T) {
	root := racineAvecRejeu(t)
	base := serviEnOctets(t, root)
	poserLesCauses(t, root, causesDuTest())
	avec := serviEnOctets(t, root, WithReplayKillCauses())

	var mBase, mAvec map[string]json.RawMessage
	if err := json.Unmarshal(base, &mBase); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(avec, &mAvec); err != nil {
		t.Fatal(err)
	}
	brut, ok := mAvec["killCauses"]
	if !ok {
		t.Fatalf("la cle killCauses manque : %s", avec)
	}
	var causes []replaydoc.KillCause
	if err := json.Unmarshal(brut, &causes); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(causes, causesDuTest()) {
		t.Errorf("killCauses = %+v, attendu %+v", causes, causesDuTest())
	}
	delete(mAvec, "killCauses")
	if !reflect.DeepEqual(mAvec, mBase) {
		t.Errorf("une autre cle a change :\n%s\n%s", base, avec)
	}
	// Meme document, meme ordre des cles : le corps sans la cle se serialise a l'octet comme avant.
	got, err := NewReplayService(title.DefaultSlug, root, nil, nil, WithReplayKillCauses()).GetReplay(context.Background(), matchCauses)
	if err != nil {
		t.Fatal(err)
	}
	got.ReplayDocument.KillCauses = nil
	retire, err := json.Marshal(got.ReplayDocument)
	if err != nil {
		t.Fatal(err)
	}
	if string(retire) != string(base) {
		t.Error("le corps sans killCauses n'est pas identique a l'octet au document servi sans fichier")
	}
}

func TestKillCauses_HorsBureauRienNEstAjoute(t *testing.T) {
	root := racineAvecRejeu(t)
	base := serviEnOctets(t, root)
	poserLesCauses(t, root, causesDuTest())
	if sans := serviEnOctets(t, root); string(sans) != string(base) {
		t.Errorf("sans l'option (hors bureau), un fichier de causes change le document :\n%s\n%s", base, sans)
	}
}

func TestKillCauses_FichierIllisibleSeSertSansLesCauses(t *testing.T) {
	root := racineAvecRejeu(t)
	base := serviEnOctets(t, root)
	path := title.NewPathResolver(root).KillCausesPath(title.DefaultSlug, matchCauses)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("pas du gzip"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := serviEnOctets(t, root, WithReplayKillCauses()); string(got) != string(base) {
		t.Errorf("un fichier de causes illisible change le document :\n%s\n%s", base, got)
	}
}
