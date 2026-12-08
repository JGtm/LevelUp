package highlights

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	detector "levelup/go-api/internal/analysis/highlights"
	"levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/replayartifact"
	"levelup/go-api/internal/service/highlights/calibrage"

	"github.com/JGtm/halo-infinite-film-decoder/replay"
)

// truth_data_test.go — LES DONNÉES DE LA VÉRITÉ TERRAIN : les votes versionnés, les données locales (table des
// identifiants et artefacts du poste) et le rejeu du détecteur sur un match.

type truthVote struct {
	Match, Vote string
	Version     int
	Debut, Fin  string
}

type truthClutch struct {
	Cle, Match, Instant, Vote string
}

type truthFile struct {
	MatchsChoisis []string      `json:"matchs_choisis"`
	Votes         []truthVote   `json:"-"`
	RawVotes      []truthRaw    `json:"votes"`
	Clutch        []truthClutch `json:"clutch"`
	// Negatifs : les moments que les joueurs ont écartés (versés par `levelup calibrate-highlights`).
	Negatifs    []truthNegative    `json:"-"`
	RawNegatifs []truthNegativeRaw `json:"negatifs"`
}

// truthNegative est un moment à NE PAS proposer. Match et joueur sont des clés anonymes, résolues par la table locale ;
// debut et fin (horloge du match) manquent quand le rejet n'avait pas de fenêtre.
type truthNegative struct {
	Cle, Match, Joueur string
	Debut, Fin         string
}

type truthNegativeRaw struct {
	Cle    string `json:"cle"`
	Match  string `json:"match"`
	Joueur string `json:"joueur"`
	Debut  string `json:"debut"`
	Fin    string `json:"fin"`
}

type truthRaw struct {
	Match   string `json:"match"`
	Vote    string `json:"vote"`
	Version int    `json:"version"`
	Debut   string `json:"debut"`
	Fin     string `json:"fin"`
}

// span est un intervalle de l'horloge du match, en secondes.
type span struct{ from, to float64 }

func (s span) overlaps(o span) bool { return s.from <= o.to+matchSlackS && o.from <= s.to+matchSlackS }

func parseClock(s string) (float64, error) {
	var m, sec int
	if _, err := fmt.Sscanf(strings.TrimSpace(s), "%d:%d", &m, &sec); err != nil {
		return 0, fmt.Errorf("horloge %q : %w", s, err)
	}
	return float64(m*60 + sec), nil
}

// localData rassemble ce que le test lit hors du dépôt : la table locale des identifiants de match et les
// artefacts de rejeu du poste.
type localData struct {
	artifacts []string // dossiers d'artefacts de rejeu possibles (le dépôt, puis le dépôt principal d'un worktree)
	ids       map[string]string
	players   map[string]string // clé anonyme de joueur (`J01`) -> xuid, depuis la table locale
	repoRoot  string
}

// idsLocalFile : la table locale `Mxx` -> identifiant de match. Ignorée par git (testdata/.gitignore), jamais
// versionnée. Un poste sans elle ni table du calibrage (`levelup calibrate-highlights`) saute le test.
const idsLocalFile = "ids.local.json"

// findLocalData cherche les tables des identifiants (testdata/ et data/ du calibrage) et les artefacts du poste, dans le dépôt puis,
// pour un worktree, dans le dépôt principal dont il dépend ; (_, faux) quand l'un manque.
func findLocalData(t *testing.T) (localData, bool) {
	t.Helper()
	ids := map[string]string{}
	if idsRaw, err := os.ReadFile(filepath.Join("testdata", idsLocalFile)); err == nil {
		if err := json.Unmarshal(idsRaw, &ids); err != nil {
			t.Fatalf("%s illisible : %v", idsLocalFile, err)
		}
	}
	root := repoRoot(t)
	var dirs []string
	players := map[string]string{}
	for _, base := range []string{root, mainCheckout(root)} {
		if base == "" {
			continue
		}
		resolver := title.NewPathResolver(base)
		// La table locale du calibrage (data/, hors dépôt) complète ou remplace `ids.local.json`.
		table, err := calibrage.LoadTable(resolver.HighlightsCalibrationTablePath(testTitle))
		if err != nil {
			t.Fatalf("table de correspondance illisible : %v", err)
		}
		for key, id := range table.Matchs {
			if _, ok := ids[key]; !ok {
				ids[key] = id
			}
		}
		for key, xuid := range table.Joueurs {
			if _, ok := players[key]; !ok {
				players[key] = xuid
			}
		}
		dir := resolver.ReplayArtifactsDir(testTitle)
		if _, err := os.Stat(dir); err == nil {
			dirs = append(dirs, dir)
		}
	}
	return localData{artifacts: dirs, ids: ids, players: players, repoRoot: root}, len(ids) > 0 && len(dirs) > 0
}

// readLocalArtifact lit l'artefact d'un match dans le premier dossier qui le porte.
func (d localData) readLocalArtifact(short string) ([]byte, error) {
	var last error
	for _, dir := range d.artifacts {
		raw, err := replayartifact.ReadBytes(filepath.Join(dir, short+".json.gz"))
		if err == nil {
			return raw, nil
		}
		last = err
	}
	return nil, last
}

// repoRoot remonte du dossier du test à la racine du dépôt (le dossier qui porte `.git`, dossier ou fichier).
func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("racine du dépôt introuvable")
		}
		dir = parent
	}
}

// mainCheckout rend la racine du dépôt principal quand `root` est un worktree (son `.git` est un fichier
// `gitdir: <principal>/.git/worktrees/<nom>`) ; vide sinon.
func mainCheckout(root string) string {
	raw, err := os.ReadFile(filepath.Join(root, ".git"))
	if err != nil {
		return ""
	}
	gitdir, ok := strings.CutPrefix(strings.TrimSpace(string(raw)), "gitdir:")
	if !ok {
		return ""
	}
	gitdir = filepath.FromSlash(strings.TrimSpace(gitdir))
	if i := strings.Index(gitdir, string(filepath.Separator)+".git"+string(filepath.Separator)); i > 0 {
		return gitdir[:i]
	}
	return ""
}

// loadTruth lit les votes versionnés (testdata/verite_terrain.json).
func loadTruth(t *testing.T) truthFile {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "verite_terrain.json"))
	if err != nil {
		t.Fatal(err)
	}
	tf, err := parseTruth(raw)
	if err != nil {
		t.Fatalf("verite_terrain.json : %v", err)
	}
	return tf
}

// parseTruth décode le fichier de vérité terrain : les votes, les fins serrées et les négatifs.
func parseTruth(raw []byte) (truthFile, error) {
	var tf truthFile
	if err := json.Unmarshal(raw, &tf); err != nil {
		return tf, err
	}
	for _, v := range tf.RawVotes {
		tf.Votes = append(tf.Votes, truthVote{Match: v.Match, Vote: v.Vote, Version: v.Version, Debut: v.Debut, Fin: v.Fin})
	}
	for _, n := range tf.RawNegatifs {
		tf.Negatifs = append(tf.Negatifs, truthNegative{Cle: n.Cle, Match: n.Match, Joueur: n.Joueur, Debut: n.Debut, Fin: n.Fin})
	}
	return tf, nil
}

// matchRun est un match détecté pour tous ses joueurs.
type matchRun struct {
	key     string
	doc     *replay.ReplayDocument
	players map[string][]detector.Moment
	// acts : pour trouver le joueur actif sur les votes
	elims map[string][]float64 // xuid -> secondes de ses éliminations (horloge du match)
}

func runMatch(t *testing.T, d localData, key string, roles func(string) string) matchRun {
	t.Helper()
	id, ok := d.ids[key]
	if !ok {
		t.Fatalf("%s absent de ids.local.json", key)
	}
	raw, err := d.readLocalArtifact(id[:8])
	if err != nil {
		t.Skipf("artefact de %s absent ou illisible (%v) : vérité terrain non rejouée", key, err)
	}
	var doc replay.ReplayDocument
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("%s : %v", key, err)
	}
	in := inputFromDocument(&doc, roles)
	in.MatchID = key
	res := detector.Detect(in, detector.DefaultParams())
	run := matchRun{key: key, doc: &doc, players: map[string][]detector.Moment{}, elims: map[string][]float64{}}
	for _, pm := range res {
		run.players[pm.XUID] = pm.Moments
	}
	for _, e := range in.Eliminations {
		ms := float64(e.T*in.FrameMs) + float64(in.ClockOffsetMs)
		run.elims[e.Killer] = append(run.elims[e.Killer], ms/1000)
	}
	return run
}

// activeXUID retrouve le joueur dont les votes parlent : celui de qui le plus de votes recouvrent une
// élimination, parmi les joueurs présents dans chaque match voté.
func activeXUID(t *testing.T, runs map[string]matchRun, votes []truthVote) string {
	t.Helper()
	count := map[string]int{}
	for _, v := range votes {
		run, ok := runs[v.Match]
		if !ok {
			continue
		}
		from, err1 := parseClock(v.Debut)
		to, err2 := parseClock(v.Fin)
		if err1 != nil || err2 != nil {
			continue
		}
		for x, secs := range run.elims {
			for _, s := range secs {
				if s >= from && s <= to+1 {
					count[x]++
					break
				}
			}
		}
	}
	best, bestN := "", 0
	for x, n := range count {
		if n > bestN || (n == bestN && x < best) {
			best, bestN = x, n
		}
	}
	if bestN == 0 {
		t.Fatal("aucun joueur actif retrouvé sur les votes")
	}
	return best
}
