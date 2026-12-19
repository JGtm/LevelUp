package highlights

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	detector "levelup/go-api/internal/analysis/highlights"
	"levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/games"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/replayartifact"

	"github.com/JGtm/halo-infinite-film-decoder/replay"
)

// service_test.go — le service sur des artefacts construits : écriture, lecture, rattrapage, dégradation.

const testTitle = "halo_infinite"

type labelsStub struct {
	cat replay.LabelCatalog
	err error
}

func (l labelsStub) LabelCatalogue(string) (replay.LabelCatalog, error) { return l.cat, l.err }

func intp(n int) *int { return &n }

// testDoc : un match où le joueur "11" enchaîne deux éliminations en deux secondes.
func testDoc(matchID string) *replay.ReplayDocument {
	frame := func(s float64) int { return int(s * 1000 / 100) }
	doc := &replay.ReplayDocument{SchemaVersion: 128, MatchID: matchID, TitleSlug: testTitle, FrameIntervalMS: 100}
	for _, p := range []struct {
		xuid string
		team int
		slot uint32
	}{{"11", 0, 1}, {"22", 1, 2}, {"33", 1, 3}} {
		doc.Roster = append(doc.Roster, replay.RosterEntry{XUID: p.xuid, Team: intp(p.team)})
		tr := replay.Track{Slot: p.slot, Team: p.team, XUID: p.xuid, StartFrame: 0, EndFrame: frame(600)}
		for t := 0; t <= frame(600); t += 10 {
			tr.Points = append(tr.Points, replay.Point{T: t, X: float32(p.team) * 3})
		}
		doc.Tracks = append(doc.Tracks, tr)
	}
	doc.Eliminations = []replay.Elimination{
		{T: frame(100), XUID: "11", Victim: "22"},
		{T: frame(102), XUID: "11", Victim: "33"},
	}
	return doc
}

type env struct {
	root  string
	paths *title.PathResolver
	svc   *Service
}

func newEnv(t *testing.T, caps games.CapabilityMap) env {
	t.Helper()
	root := t.TempDir()
	paths := title.NewPathResolver(root)
	return env{root: root, paths: paths, svc: New(testTitle, paths, caps, labelsStub{})}
}

var supported = games.CapabilityMap{games.CapHighlights: games.CapSupported}

// storeArtifact range l'artefact d'un match, comme le rangeur de rejeux.
func (e env) storeArtifact(t *testing.T, matchID string, doc *replay.ReplayDocument) {
	t.Helper()
	raw, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := replayartifact.Write(context.Background(), e.paths.ReplayArtifactPath(testTitle, matchID), raw); err != nil {
		t.Fatal(err)
	}
}

const matchA = "aaaa1111-0000-0000-0000-000000000001"
const matchB = "bbbb2222-0000-0000-0000-000000000002"

func TestCompute_EcritLeFichierEtGetLeRelit(t *testing.T) {
	e := newEnv(t, supported)
	e.storeArtifact(t, matchA, testDoc(matchA))
	if err := e.svc.Compute(context.Background(), matchA); err != nil {
		t.Fatalf("Compute : %v", err)
	}
	got, err := e.svc.Get(context.Background(), matchA)
	if err != nil {
		t.Fatalf("Get : %v", err)
	}
	if got.SchemaVersion != FileSchemaVersion || got.DetectorRevision != detector.Revision || got.MatchID != matchA ||
		got.ArtifactSchemaVersion != 128 || got.FrameIntervalMs != 100 || got.ClockKnown {
		t.Errorf("en-tête du fichier : %+v", got)
	}
	var moments []detector.Moment
	for _, p := range got.Players {
		if p.XUID == "11" {
			moments = p.Moments
		}
	}
	if len(got.Players) != 3 || len(moments) != 1 || moments[0].Kind != detector.KindSeries || moments[0].Kills != 2 {
		t.Errorf("joueurs et moments : %+v", got.Players)
	}
}

// Le fichier de temps forts vit hors du dossier des artefacts de premier niveau : un listage ne le prend jamais
// pour l'artefact d'un autre match.
func TestCompute_LeFichierNEstJamaisPrisPourUnArtefact(t *testing.T) {
	e := newEnv(t, supported)
	e.storeArtifact(t, matchA, testDoc(matchA))
	if err := e.svc.Compute(context.Background(), matchA); err != nil {
		t.Fatal(err)
	}
	entries, err := replayartifact.List(e.paths.ReplayArtifactsDir(testTitle))
	if err != nil || len(entries) != 1 || entries[0].Short != "aaaa1111" {
		t.Fatalf("listage des artefacts : %+v, %v", entries, err)
	}
	if _, err := os.Stat(e.paths.HighlightsPath(testTitle, matchA)); err != nil {
		t.Errorf("fichier de temps forts absent : %v", err)
	}
}

func TestCompute_ClockKnownQuandLeFilmDonneLeCoupDEnvoi(t *testing.T) {
	e := newEnv(t, supported)
	doc := testDoc(matchA)
	origin, t0 := int64(26312), int64(26278)
	doc.OriginMs, doc.T0FilmMs = &origin, &t0
	e.storeArtifact(t, matchA, doc)
	if err := e.svc.Compute(context.Background(), matchA); err != nil {
		t.Fatal(err)
	}
	got, _ := e.svc.Get(context.Background(), matchA)
	if !got.ClockKnown {
		t.Fatalf("horloge connue attendue : %+v", got)
	}
	// l'horloge du match ajoute originMs - t0FilmMs : le moment de la série démarre 3 s avant l'image du premier acte
	want := int64(frame(97))*100 + (origin - t0)
	for _, p := range got.Players {
		for _, m := range p.Moments {
			if m.StartMs != want {
				t.Errorf("StartMs = %d, attendu %d", m.StartMs, want)
			}
		}
	}
}

func frame(s float64) int { return int(s * 10) }

func TestCompute_ArtefactAbsent(t *testing.T) {
	e := newEnv(t, supported)
	if err := e.svc.Compute(context.Background(), matchA); !errors.Is(err, port.ErrReplayNotAvailable) {
		t.Fatalf("erreur %v, attendu ErrReplayNotAvailable", err)
	}
	if _, err := e.svc.Get(context.Background(), matchA); !errors.Is(err, port.ErrHighlightsNotAvailable) {
		t.Fatalf("erreur %v, attendu ErrHighlightsNotAvailable", err)
	}
}

func TestCompute_CatalogueIllisibleNEcritRien(t *testing.T) {
	e := newEnv(t, supported)
	e.svc.labels = labelsStub{err: errors.New("catalogue cassé")}
	e.storeArtifact(t, matchA, testDoc(matchA))
	if err := e.svc.Compute(context.Background(), matchA); err == nil {
		t.Fatal("un catalogue illisible doit refuser le calcul")
	}
	if _, err := os.Stat(e.paths.HighlightsPath(testTitle, matchA)); err == nil {
		t.Fatal("un fichier a été écrit sans catalogue d'armes : il serait pris pour courant")
	}
}

// Dégradation d'un appelant : un titre sans la capacité `highlights` (Halo 5) reçoit
// games.ErrCapabilityNotSupported de chaque entrée du service et ne voit aucun fichier écrit.
func TestDegradation_TitreSansTempsForts(t *testing.T) {
	e := newEnv(t, games.CapabilityMap{}) // aucune capacité
	e.storeArtifact(t, matchA, testDoc(matchA))
	ctx := context.Background()
	if err := e.svc.Compute(ctx, matchA); !errors.Is(err, games.ErrCapabilityNotSupported) {
		t.Errorf("Compute : %v", err)
	}
	if err := e.svc.ComputeFromDocument(ctx, matchA, testDoc(matchA)); !errors.Is(err, games.ErrCapabilityNotSupported) {
		t.Errorf("ComputeFromDocument : %v", err)
	}
	if _, err := e.svc.Get(ctx, matchA); !errors.Is(err, games.ErrCapabilityNotSupported) {
		t.Errorf("Get : %v", err)
	}
	if _, err := e.svc.Backfill(ctx); !errors.Is(err, games.ErrCapabilityNotSupported) {
		t.Errorf("Backfill : %v", err)
	}
	if _, err := os.Stat(filepath.Dir(e.paths.HighlightsPath(testTitle, matchA))); err == nil {
		t.Error("un dossier de temps forts a été créé pour un titre qui n'en produit pas")
	}
}

func TestBackfill_CalculeLesAbsentsEtSauteLesFichiersAJour(t *testing.T) {
	e := newEnv(t, supported)
	e.storeArtifact(t, matchA, testDoc(matchA))
	e.storeArtifact(t, matchB, testDoc(matchB))
	ctx := context.Background()
	rep, err := e.svc.Backfill(ctx)
	if err != nil || rep.Listed != 2 || rep.Computed != 2 || rep.Fresh != 0 || rep.Failed != 0 {
		t.Fatalf("premier passage : %+v, %v", rep, err)
	}
	rep, err = e.svc.Backfill(ctx)
	if err != nil || rep.Computed != 0 || rep.Fresh != 2 {
		t.Fatalf("second passage : tout est à jour, %+v, %v", rep, err)
	}
}

func TestBackfill_RefaitLesFichiersDUneAutreRevision(t *testing.T) {
	e := newEnv(t, supported)
	e.storeArtifact(t, matchA, testDoc(matchA))
	ctx := context.Background()
	if _, err := e.svc.Backfill(ctx); err != nil {
		t.Fatal(err)
	}
	// un fichier d'une révision plus ancienne, plus récent que l'artefact : il se refait quand même
	path := e.paths.HighlightsPath(testTitle, matchA)
	stale := port.MatchHighlights{SchemaVersion: FileSchemaVersion, DetectorRevision: detector.Revision - 1, MatchID: matchA}
	raw, _ := json.Marshal(stale)
	if _, _, err := replayartifact.Write(ctx, path, raw); err != nil {
		t.Fatal(err)
	}
	rep, err := e.svc.Backfill(ctx)
	if err != nil || rep.Computed != 1 || rep.Fresh != 0 {
		t.Fatalf("révision périmée : %+v, %v", rep, err)
	}
	got, _ := e.svc.Get(ctx, matchA)
	if got.DetectorRevision != detector.Revision {
		t.Errorf("révision rangée %d, attendu %d", got.DetectorRevision, detector.Revision)
	}
}

// Les fichiers rangés à la révision 3 (avant la garde du score non fiable et le porteur arrêté) se refont tous au
// prochain rattrapage : la montée de révision est ce qui les désigne, sans commande à lancer.
func TestBackfill_LesFichiersDeLaRevision3SeRefont(t *testing.T) {
	if detector.Revision < 4 {
		t.Fatalf("la révision du détecteur doit avoir monté au-delà de 3 : %d", detector.Revision)
	}
	e := newEnv(t, supported)
	e.storeArtifact(t, matchA, testDoc(matchA))
	ctx := context.Background()
	if _, err := e.svc.Backfill(ctx); err != nil {
		t.Fatal(err)
	}
	path := e.paths.HighlightsPath(testTitle, matchA)
	stale := port.MatchHighlights{SchemaVersion: FileSchemaVersion, DetectorRevision: 3, MatchID: matchA}
	raw, _ := json.Marshal(stale)
	if _, _, err := replayartifact.Write(ctx, path, raw); err != nil {
		t.Fatal(err)
	}
	rep, err := e.svc.Backfill(ctx)
	if err != nil || rep.Computed != 1 || rep.Fresh != 0 {
		t.Fatalf("fichier de la révision 3 : %+v, %v", rep, err)
	}
	if got, _ := e.svc.Get(ctx, matchA); got.DetectorRevision != detector.Revision {
		t.Errorf("révision rangée %d, attendu %d", got.DetectorRevision, detector.Revision)
	}
	// Une fois refait, le fichier est frais : le rattrapage suivant n'y touche plus.
	if rep, err := e.svc.Backfill(ctx); err != nil || rep.Computed != 0 || rep.Fresh != 1 {
		t.Errorf("second rattrapage : %+v, %v", rep, err)
	}
}

func TestBackfill_RefaitUnFichierPlusAncienQueSonArtefact(t *testing.T) {
	e := newEnv(t, supported)
	e.storeArtifact(t, matchA, testDoc(matchA))
	ctx := context.Background()
	if _, err := e.svc.Backfill(ctx); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-time.Hour)
	if err := os.Chtimes(e.paths.HighlightsPath(testTitle, matchA), old, old); err != nil {
		t.Fatal(err)
	}
	rep, _ := e.svc.Backfill(ctx)
	if rep.Computed != 1 {
		t.Fatalf("un artefact plus récent que son fichier : le fichier se refait, %+v", rep)
	}
}

func TestBackfill_UnArtefactIllisibleEstCompteEtSaute(t *testing.T) {
	e := newEnv(t, supported)
	e.storeArtifact(t, matchA, testDoc(matchA))
	bad := e.paths.ReplayArtifactPath(testTitle, matchB)
	if err := os.WriteFile(bad, []byte("pas du gzip"), 0o644); err != nil {
		t.Fatal(err)
	}
	rep, err := e.svc.Backfill(context.Background())
	if err != nil || rep.Computed != 1 || rep.Failed != 1 || rep.Listed != 2 {
		t.Fatalf("bilan : %+v, %v", rep, err)
	}
}

func TestBackfill_DossierAbsent(t *testing.T) {
	e := newEnv(t, supported)
	rep, err := e.svc.Backfill(context.Background())
	if err != nil || rep.Listed != 0 {
		t.Fatalf("titre sans rejeu : %+v, %v", rep, err)
	}
}

func TestBackfill_ContexteAnnuleRendLaMain(t *testing.T) {
	e := newEnv(t, supported)
	e.storeArtifact(t, matchA, testDoc(matchA))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	rep, err := e.svc.Backfill(ctx)
	if !errors.Is(err, context.Canceled) || rep.Computed != 0 {
		t.Fatalf("contexte annulé : %+v, %v", rep, err)
	}
}

func TestBackfill_AttendLaFinDeLaPartie(t *testing.T) {
	e := newEnv(t, supported)
	e.storeArtifact(t, matchA, testDoc(matchA))
	var allowed atomic.Bool
	e.svc.WithHeavyGate(allowed.Load)
	e.svc.pollEvery = 5 * time.Millisecond
	done := make(chan port.HighlightsBackfillReport, 1)
	go func() { rep, _ := e.svc.Backfill(context.Background()); done <- rep }()
	select {
	case rep := <-done:
		t.Fatalf("le rattrapage a travaillé pendant une partie : %+v", rep)
	case <-time.After(50 * time.Millisecond):
	}
	allowed.Store(true)
	select {
	case rep := <-done:
		if rep.Computed != 1 {
			t.Fatalf("après la partie : %+v", rep)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("le rattrapage n'a pas repris à la fin de la partie")
	}
}

// Un fichier à une autre forme (schema_version) se refait comme une autre révision.
func TestEnTeteDuFichier(t *testing.T) {
	e := newEnv(t, supported)
	e.storeArtifact(t, matchA, testDoc(matchA))
	if err := e.svc.Compute(context.Background(), matchA); err != nil {
		t.Fatal(err)
	}
	schema, revision, ok := readHeader(e.paths.HighlightsPath(testTitle, matchA))
	if !ok || schema != FileSchemaVersion || revision != detector.Revision {
		t.Fatalf("en-tête lu : %d, %d, %v", schema, revision, ok)
	}
	if _, _, ok := readHeader(filepath.Join(e.root, "absent.json.gz")); ok {
		t.Error("un fichier absent n'a pas d'en-tête")
	}
}

// Le fichier porte l'identité de chaque moment et le détail de ses actes ; un second calcul du même document
// rend les mêmes identités.
func TestCompute_IdentiteEtActesDansLeFichier(t *testing.T) {
	e := newEnv(t, supported)
	doc := testDoc(matchA)
	doc.Hits = []replay.Hit{{T: 995, Shooter: "11", Victim: "22", Weapon: "arme_test"}}
	doc.Medals = []replay.Medal{{T: 1003, XUID: "11", Name: medalPerfect}}
	e.storeArtifact(t, matchA, doc)
	read := func() detector.Moment {
		t.Helper()
		if err := e.svc.Compute(context.Background(), matchA); err != nil {
			t.Fatalf("Compute : %v", err)
		}
		got, err := e.svc.Get(context.Background(), matchA)
		if err != nil {
			t.Fatalf("Get : %v", err)
		}
		for _, p := range got.Players {
			if p.XUID == "11" && len(p.Moments) == 1 {
				return p.Moments[0]
			}
		}
		t.Fatalf("moment du joueur absent : %+v", got.Players)
		return detector.Moment{}
	}
	first := read()
	if first.ID != read().ID || first.ID == "" {
		t.Errorf("identité %q instable d'un calcul à l'autre", first.ID)
	}
	if len(first.Acts) != 2 {
		t.Fatalf("actes : %+v", first.Acts)
	}
	a := first.Acts[0]
	if a.Type != detector.ActTypeKill || a.Victim != "22" || a.Weapon != "arme_test" || a.Frame != 1000 ||
		len(a.Medals) != 1 || a.Medals[0] != medalPerfect {
		t.Errorf("premier acte : %+v", a)
	}
}
