package service

// replay_full_document_test.go — le document complet de la scène 3D : l'artefact stocké à l'octet, plus la clé
// `killCauses` quand le match en a.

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

// completEnOctets rend le document complet.
func completEnOctets(t *testing.T, root string) []byte {
	t.Helper()
	raw, err := NewReplayFullDocumentService(title.DefaultSlug, root, nil, nil).GetFullReplay(context.Background(), matchCauses)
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

// TestGetFullReplay_PorteLesClesDArmeDuTitre : la scène lit la clé de chaque arme (réticule, éclair de bouche, son)
// comme la page 2D ; le document complet la porte donc, et garde les champs que la projection servie ne connaît pas.
func TestGetFullReplay_PorteLesClesDArmeDuTitre(t *testing.T) {
	root := t.TempDir()
	mappingsReels(t, root, title.DefaultSlug)
	artefactSocleMutilator(t, root, title.DefaultSlug, "a0000004")
	path := title.NewPathResolver(root).ReplayArtifactPath(title.DefaultSlug, "a0000004")
	raw, err := replayartifact.ReadBytes(path)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	m["reloads"] = json.RawMessage(`[{"t":1}]`)
	if raw, err = json.Marshal(m); err != nil {
		t.Fatal(err)
	}
	if _, _, err := replayartifact.Write(context.Background(), path, raw); err != nil {
		t.Fatal(err)
	}

	got, err := NewReplayFullDocumentService(title.DefaultSlug, root, nil, labelsDe(root)).
		GetFullReplay(context.Background(), "a0000004")
	if err != nil {
		t.Fatalf("GetFullReplay : %v", err)
	}
	var doc struct {
		WeaponLabels map[string]struct {
			Key  string `json:"key"`
			Role string `json:"role"`
		} `json:"weaponLabels"`
		Reloads json.RawMessage `json:"reloads"`
	}
	if err := json.Unmarshal(got, &doc); err != nil {
		t.Fatalf("document invalide : %v", err)
	}
	if k := doc.WeaponLabels["0x48C19D2D"].Key; k == "" {
		t.Error("le libellé cuit du MA40 n'a pas de clé d'arme : la scène ne dessine pas son réticule")
	}
	if lbl := doc.WeaponLabels[familleMutilator]; lbl.Key != "hinf_mutilator" || lbl.Role != "shotgun" {
		t.Errorf("Mutilator = %+v, attendu la clé hinf_mutilator et le rôle shotgun", lbl)
	}
	if string(doc.Reloads) != `[{"t":1}]` {
		t.Errorf("le champ du décodeur a été perdu : %s", doc.Reloads)
	}
}

func TestGetFullReplay_SansRejeu(t *testing.T) {
	_, err := NewReplayFullDocumentService(title.DefaultSlug, t.TempDir(), nil, nil).GetFullReplay(context.Background(), matchCauses)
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
