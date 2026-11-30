package service

// replay_full_document_test.go — le document complet de la scène 3D : l'artefact stocké à l'octet, plus la clé
// `killCauses` quand le match en a, au bureau seulement.

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	"levelup/go-api/internal/domain/replaydoc"
	"levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/replayartifact"
)

// completEnOctets rend le document complet ; sansCauses lit le service hors bureau, qui n'a pas l'option des causes.
func completEnOctets(t *testing.T, root string, sansCauses ...bool) []byte {
	t.Helper()
	var svc port.ReplayFullDocument = NewReplayFullDocumentService(title.DefaultSlug, root, nil)
	if len(sansCauses) > 0 && sansCauses[0] {
		svc = &replayService{titleSlug: title.DefaultSlug, repoRoot: root,
			artifactsDir: title.NewPathResolver(root).ReplayArtifactsDir(title.DefaultSlug)}
	}
	raw, err := svc.GetFullReplay(context.Background(), matchCauses)
	if err != nil {
		t.Fatalf("GetFullReplay : %v", err)
	}
	return raw
}

func stocke(t *testing.T, root string) []byte {
	t.Helper()
	raw, err := replayartifact.ReadBytes(title.NewPathResolver(root).ReplayArtifactPath(title.DefaultSlug, matchCauses))
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestGetFullReplay_SansCauseLesOctetsDeLArtefact(t *testing.T) {
	root := racineAvecRejeu(t)
	got := completEnOctets(t, root)
	if string(got) != string(stocke(t, root)) {
		t.Error("sans fichier de causes, le document complet n'est pas l'artefact à l'octet")
	}
}

func TestGetFullReplay_AvecCausesSeuleLaCleSAjouteEtLesChampsInconnusRestent(t *testing.T) {
	root := racineAvecRejeu(t)
	// Un champ que la projection servie ne connaît pas : le document complet le garde.
	path := title.NewPathResolver(root).ReplayArtifactPath(title.DefaultSlug, matchCauses)
	var m map[string]json.RawMessage
	if err := json.Unmarshal(stocke(t, root), &m); err != nil {
		t.Fatal(err)
	}
	m["reloads"] = json.RawMessage(`[{"t":1}]`)
	raw, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := replayartifact.Write(context.Background(), path, raw); err != nil {
		t.Fatal(err)
	}
	poserLesCauses(t, root, causesDuTest())

	got := completEnOctets(t, root)
	var avec map[string]json.RawMessage
	if err := json.Unmarshal(got, &avec); err != nil {
		t.Fatalf("document invalide : %v\n%s", err, got)
	}
	var causes []replaydoc.KillCause
	if err := json.Unmarshal(avec["killCauses"], &causes); err != nil || !reflect.DeepEqual(causes, causesDuTest()) {
		t.Errorf("killCauses = %+v (%v)", causes, err)
	}
	if string(avec["reloads"]) != `[{"t":1}]` {
		t.Errorf("le champ du décodeur a été perdu : %s", avec["reloads"])
	}
	delete(avec, "killCauses")
	if !reflect.DeepEqual(avec, m) {
		t.Error("une autre clé a changé")
	}
}

func TestGetFullReplay_HorsBureauLesCausesNeSontPasLues(t *testing.T) {
	root := racineAvecRejeu(t)
	poserLesCauses(t, root, causesDuTest())
	if got := completEnOctets(t, root, true); string(got) != string(stocke(t, root)) {
		t.Error("sans l'option (hors bureau), les causes sont ajoutées")
	}
}

func TestGetFullReplay_SansRejeu(t *testing.T) {
	_, err := NewReplayFullDocumentService(title.DefaultSlug, t.TempDir(), nil).GetFullReplay(context.Background(), matchCauses)
	if !errors.Is(err, port.ErrReplayNotAvailable) {
		t.Errorf("erreur = %v", err)
	}
}

func TestWithKillCausesKey(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{`{"a":1}`, `{"a":1,"killCauses":[1]}`},
		{`{"a":1}` + "\n", `{"a":1,"killCauses":[1]}`},
		{`{}`, `{"killCauses":[1]}`},
		{`{ }`, `{"killCauses":[1]}`},
	} {
		got, err := withKillCausesKey([]byte(tc.in), []byte(`[1]`))
		if err != nil || string(got) != tc.want {
			t.Errorf("withKillCausesKey(%q) = %q, %v", tc.in, got, err)
		}
	}
	if _, err := withKillCausesKey([]byte(`[1]`), []byte(`[1]`)); err == nil {
		t.Error("un document qui n'est pas un objet doit être refusé")
	}
}
