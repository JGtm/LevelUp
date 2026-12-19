package calibrage

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Des identifiants FAUX, de la forme des vrais : le test vérifie qu'aucun ne sort du fichier de vérité terrain.
const (
	realMatchA = "0edb8512-1111-4222-8333-444455556666"
	realMatchB = "7a7a7a7a-1111-4222-8333-444455556666"
	realXUID1  = "2533274800000001"
	realXUID2  = "2533274800000002"
	realMom1   = "aabbccdd00112233"
	realMom2   = "1122334455667788"
	realMom3   = "99aabbccddeeff00"
)

func fixtureTruth(t *testing.T) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "verite_terrain.json")
	const base = `{
 "note": "n",
 "matchs_choisis": [
  "M01"
 ],
 "votes": [
  {
   "match": "M01",
   "vote": "bon",
   "debut": "0:10",
   "fin": "0:20"
  }
 ],
 "clutch": [
  {
   "cle": "M02-K1",
   "match": "M02",
   "instant": "1:00",
   "vote": "bon"
  }
 ]
}
`
	if err := os.WriteFile(p, []byte(base), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func offsetOf(m map[string]int64) ClockOffset {
	return func(matchID string) (int64, error) {
		if off, ok := m[strings.ToLower(matchID[:8])]; ok {
			return off, nil
		}
		return 0, ErrNoArtifact
	}
}

func rejections() []Rejection {
	return []Rejection{
		{MatchID: realMatchA, MomentID: realMom1, XUID: realXUID1, HasWindow: true, StartMs: 10_000, EndMs: 18_900},
		{MatchID: realMatchA, MomentID: realMom2, XUID: realXUID1}, // sans fenêtre
		{MatchID: "7a7a7a7a", MomentID: realMom3, XUID: realXUID2, HasWindow: true, StartMs: 5_000, EndMs: 9_000},
	}
}

func run(t *testing.T, truthPath, tablePath string, rejs []Rejection, offs map[string]int64) (Report, []byte, []byte) {
	t.Helper()
	truth, err := LoadTruth(truthPath)
	if err != nil {
		t.Fatal(err)
	}
	table, err := LoadTable(tablePath)
	if err != nil {
		t.Fatal(err)
	}
	table.ReserveMatchKeys(truth.MatchKeys()...)
	rep := Pour(truth, table, rejs, offsetOf(offs))
	if err := table.Save(tablePath); err != nil {
		t.Fatal(err)
	}
	if err := truth.Save(truthPath); err != nil {
		t.Fatal(err)
	}
	tb, _ := os.ReadFile(tablePath)
	tr, _ := os.ReadFile(truthPath)
	return rep, tb, tr
}

func TestPour_AnonymiseSansFuiteEtPlaceSurLHorlogeDuMatch(t *testing.T) {
	truthPath := fixtureTruth(t)
	tablePath := filepath.Join(t.TempDir(), "sous", "table.json")
	rep, table, truth := run(t, truthPath, tablePath, rejections(), map[string]int64{"0edb8512": 2_000, "7a7a7a7a": 0})

	if rep.Added != 3 || rep.Already != 0 || rep.NoArtifact != 0 {
		t.Fatalf("bilan = %+v", rep)
	}
	for _, real := range []string{realMatchA, realMatchB, realMatchA[:8], realXUID1, realXUID2, realMom1, realMom2, realMom3} {
		if bytes.Contains(truth, []byte(real)) {
			t.Errorf("le fichier de vérité terrain porte l'identifiant réel %q", real)
		}
		if !bytes.Contains(table, []byte(real)) && real != realMatchB && real != realMatchA[:8] {
			t.Errorf("la table locale devrait porter %q", real)
		}
	}
	// Les clés de la vérité terrain (M01, M02) sont réservées : les nouveaux matchs commencent après.
	if !bytes.Contains(truth, []byte(`"match": "M03"`)) || !bytes.Contains(truth, []byte(`"match": "M04"`)) {
		t.Errorf("clés de match attendues M03 et M04 :\n%s", truth)
	}
	// Fenêtre 10 s - 18,9 s sur l'axe du rejeu + 2 s d'écart d'horloge : 0:12 à 0:20.
	if !bytes.Contains(truth, []byte(`"debut": "0:12"`)) || !bytes.Contains(truth, []byte(`"fin": "0:20"`)) {
		t.Errorf("fenêtre convertie sur l'horloge du match attendue :\n%s", truth)
	}
	// Le contenu d'avant reste en place.
	for _, keep := range []string{`"cle": "M02-K1"`, `"matchs_choisis"`, `"vote": "bon"`} {
		if !bytes.Contains(truth, []byte(keep)) {
			t.Errorf("contenu existant perdu : %s", keep)
		}
	}
}

func TestPour_IdentifiantsStablesEtIdempotence(t *testing.T) {
	offs := map[string]int64{"0edb8512": 0, "7a7a7a7a": 0}
	truthPath := fixtureTruth(t)
	tablePath := filepath.Join(t.TempDir(), "table.json")
	_, table1, truth1 := run(t, truthPath, tablePath, rejections(), offs)

	// Seconde exécution sur les mêmes rejets : rien n'est versé, rien ne change.
	rep, table2, truth2 := run(t, truthPath, tablePath, rejections(), offs)
	if rep.Added != 0 || rep.Already != 3 {
		t.Errorf("seconde exécution : %+v (attendu 0 ajouté, 3 déjà versés)", rep)
	}
	if !bytes.Equal(truth1, truth2) || !bytes.Equal(table1, table2) {
		t.Error("une exécution sans nouveau rejet doit laisser les deux fichiers identiques")
	}

	// Un nouveau rejet s'ajoute avec la clé suivante ; les anciens gardent la leur.
	more := append(rejections(), Rejection{MatchID: realMatchA, MomentID: "ffffffffffffffff", XUID: realXUID2, HasWindow: true, StartMs: 30_000, EndMs: 35_000})
	rep, _, truth3 := run(t, truthPath, tablePath, more, offs)
	if rep.Added != 1 || rep.Already != 3 {
		t.Errorf("troisième exécution : %+v", rep)
	}
	if !bytes.Contains(truth3, []byte("M03-N03")) || bytes.Contains(truth3, []byte("M05")) {
		t.Errorf("le nouveau rejet du match A reçoit M03-N03 :\n%s", truth3)
	}

	// Même jeu de rejets, ordre différent, table neuve : mêmes clés (l'ordre de lecture ne décide pas).
	truthB := fixtureTruth(t)
	tableB := filepath.Join(t.TempDir(), "table.json")
	rev := rejections()
	rev[0], rev[2] = rev[2], rev[0]
	_, _, truthRev := run(t, truthB, tableB, rev, offs)
	if !bytes.Equal(truth1, truthRev) {
		t.Errorf("l'ordre des rejets ne doit pas changer les clés :\n%s\n---\n%s", truth1, truthRev)
	}
}

func TestPour_VersementSeRepareSiLeFichierEstRemisAZero(t *testing.T) {
	offs := map[string]int64{"0edb8512": 0, "7a7a7a7a": 0}
	truthPath := fixtureTruth(t)
	tablePath := filepath.Join(t.TempDir(), "table.json")
	_, _, truth1 := run(t, truthPath, tablePath, rejections(), offs)

	// Le fichier de vérité terrain revient à son état versionné ; la table locale se souvient des clés.
	fresh := fixtureTruth(t)
	_, _, truth2 := run(t, fresh, tablePath, rejections(), offs)
	if !bytes.Equal(truth1, truth2) {
		t.Errorf("un fichier remis à zéro doit retrouver les mêmes clés :\n%s\n---\n%s", truth1, truth2)
	}
}

func TestPour_RejeuAbsentNEstPasVerse(t *testing.T) {
	truthPath := fixtureTruth(t)
	tablePath := filepath.Join(t.TempDir(), "table.json")
	rep, _, truth := run(t, truthPath, tablePath, rejections(), map[string]int64{"7a7a7a7a": 0})
	// Le rejet daté du match A a une fenêtre mais pas de rejeu : non versé, à rejouer plus tard ; celui sans fenêtre l'est.
	if rep.NoArtifact != 1 || rep.Added != 2 || rep.Windowless != 1 {
		t.Fatalf("bilan = %+v", rep)
	}
	if !bytes.Contains(truth, []byte("M03-N01")) || bytes.Contains(truth, []byte("M03-N02")) {
		t.Errorf("seul le rejet sans fenêtre du match A est versé, sous M03-N01 :\n%s", truth)
	}
}

func TestTruth_AllerRetourOctetPourOctet(t *testing.T) {
	src, err := os.ReadFile(filepath.Join("..", "testdata", "verite_terrain.json"))
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(t.TempDir(), "v.json")
	if err := os.WriteFile(p, src, 0o600); err != nil {
		t.Fatal(err)
	}
	tr, err := LoadTruth(p)
	if err != nil {
		t.Fatal(err)
	}
	if err := tr.Save(p); err != nil {
		t.Fatal(err)
	}
	out, _ := os.ReadFile(p)
	if !bytes.Equal(src, out) {
		t.Error("relire puis réécrire le fichier versionné doit le laisser identique")
	}
}

func TestLoadTruth_RefuseUneCleInconnue(t *testing.T) {
	p := filepath.Join(t.TempDir(), "v.json")
	if err := os.WriteFile(p, []byte(`{"note":"n","inconnue":1}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadTruth(p); err == nil {
		t.Error("une clé inconnue serait perdue à la réécriture : le chargement doit la refuser")
	}
}

func TestTable_ImporteLesCorrespondancesExistantes(t *testing.T) {
	tb := NewTable()
	tb.ImportMatchs(map[string]string{"M05": realMatchB, "M30": realMatchA})
	if got := tb.MatchKey(realMatchA[:8]); got != "M30" {
		t.Errorf("match importé retrouvé par sa forme courte : %q", got)
	}
	if got := tb.MatchKey("deadbeef"); got != "M31" {
		t.Errorf("nouveau match : %q (attendu M31, après le plus grand numéro connu)", got)
	}
}
