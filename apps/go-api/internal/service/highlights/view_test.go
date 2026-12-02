package highlights

import (
	"context"
	"errors"
	"testing"

	detector "levelup/go-api/internal/analysis/highlights"
	"levelup/go-api/internal/ctxkeys"
	"levelup/go-api/internal/games"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/port"
)

type fakeReader struct {
	files map[string]port.MatchHighlights
	errs  map[string]error
	calls int
}

func (f *fakeReader) Get(_ context.Context, matchID string) (port.MatchHighlights, error) {
	f.calls++
	if err := f.errs[matchID]; err != nil {
		return port.MatchHighlights{}, err
	}
	if file, ok := f.files[matchID]; ok {
		return file, nil
	}
	return port.MatchHighlights{}, port.ErrHighlightsNotAvailable
}

type fakeNames struct {
	byMatch map[string]map[string]string
	err     error
	calls   []string
}

func (f *fakeNames) ResolveGamertags(_ context.Context, matchID string, xuids []string) (map[string]string, error) {
	f.calls = append(f.calls, matchID)
	if f.err != nil {
		return nil, f.err
	}
	out := map[string]string{}
	for _, x := range xuids {
		if g, ok := f.byMatch[matchID][x]; ok {
			out[x] = g
		}
	}
	return out, nil
}

func moment(id string, startFrame, endFrame int, kind detector.Kind) detector.Moment {
	return detector.Moment{
		ID: id, Rank: 1, Kind: kind, Score: 80,
		StartFrame: startFrame, EndFrame: endFrame,
		StartMs: int64(startFrame)*33 + 5000, EndMs: int64(endFrame)*33 + 5000,
	}
}

func twoPlayerFile(matchID string, clockKnown bool) port.MatchHighlights {
	return port.MatchHighlights{
		MatchID: matchID, FrameIntervalMs: 33, ClockKnown: clockKnown,
		Players: []detector.PlayerMoments{
			{XUID: "1001", Moments: []detector.Moment{moment("m-b", 600, 900, detector.KindSeries)}},
			{XUID: "1002", Moments: []detector.Moment{moment("m-a", 100, 130, detector.KindClutch)}},
		},
	}
}

func TestView_TousLesJoueursDansLOrdreDuRejeu(t *testing.T) {
	reader := &fakeReader{files: map[string]port.MatchHighlights{"M1": twoPlayerFile("M1", true)}}
	names := &fakeNames{byMatch: map[string]map[string]string{"M1": {"1001": "Alpha", "1002": "Bravo"}}}
	page, err := NewView(reader, names).GetMatchHighlights(context.Background(), "M1")
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Moments) != 2 || page.Moments[0].ID != "m-a" || page.Moments[1].ID != "m-b" {
		t.Fatalf("ordre ou contenu inattendu : %+v", page.Moments)
	}
	a := page.Moments[0]
	if a.XUID != "1002" || a.Gamertag != "Bravo" {
		t.Errorf("joueur = %q / %q", a.XUID, a.Gamertag)
	}
	if a.StartReplayMs != 3300 || a.EndReplayMs != 4290 {
		t.Errorf("temps de rejeu = %d..%d", a.StartReplayMs, a.EndReplayMs)
	}
	if a.StartMatchMs == nil || *a.StartMatchMs != 8300 || *a.EndMatchMs != 9290 {
		t.Errorf("chrono du match = %v..%v", a.StartMatchMs, a.EndMatchMs)
	}
	if a.ClipDurationS != 1 {
		t.Errorf("durée de clip = %d, attendu 1 (990 ms)", a.ClipDurationS)
	}
	if b := page.Moments[1]; b.ClipDurationS != 10 {
		t.Errorf("durée de clip = %d, attendu 10 (9,9 s)", b.ClipDurationS)
	}
	if !page.ClockKnown || page.FrameIntervalMs != 33 || page.MatchID != "M1" {
		t.Errorf("en-tête = %+v", page)
	}
	if len(names.calls) != 1 {
		t.Errorf("annuaire appelé %d fois, attendu 1", len(names.calls))
	}
}

func TestView_SansChronoDuMatch(t *testing.T) {
	reader := &fakeReader{files: map[string]port.MatchHighlights{"M1": twoPlayerFile("M1", false)}}
	page, err := NewView(reader, nil).GetMatchHighlights(context.Background(), "M1")
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range page.Moments {
		if m.StartMatchMs != nil || m.EndMatchMs != nil {
			t.Errorf("chrono servi sans coup d'envoi lu : %+v", m)
		}
		if m.Gamertag != "" {
			t.Errorf("gamertag sans annuaire : %q", m.Gamertag)
		}
	}
	if page.ClockKnown {
		t.Error("clock_known vrai sans coup d'envoi")
	}
}

func TestView_LibelleDansLaLangueDeLaRequete(t *testing.T) {
	reader := &fakeReader{files: map[string]port.MatchHighlights{"M1": twoPlayerFile("M1", true)}}
	view := NewView(reader, nil)
	seen := map[string]string{}
	for _, l := range i18n.Locales() {
		page, err := view.GetMatchHighlights(ctxkeys.WithLocale(context.Background(), string(l)), "M1")
		if err != nil {
			t.Fatal(err)
		}
		seen[string(l)] = page.Moments[0].KindLabel
		if page.Moments[0].Kind != "clutch" {
			t.Errorf("la clé stable change avec la langue : %q", page.Moments[0].Kind)
		}
	}
	if len(seen) > 1 && seen["fr"] == seen["en"] {
		t.Errorf("même libellé dans deux langues : %v", seen)
	}
}

func TestKindLabel_ChaqueNatureADesLibelles(t *testing.T) {
	kinds := []detector.Kind{detector.KindClutch, detector.KindSeries, detector.KindGesture, detector.KindLongShot,
		detector.KindObjective, detector.KindEndOfTime, detector.KindTightFinish, detector.KindPrecision}
	if len(kinds) != len(knownKinds) {
		t.Fatalf("knownKinds (%d) et le test (%d) divergent", len(knownKinds), len(kinds))
	}
	for _, l := range i18n.Locales() {
		for _, k := range kinds {
			if got := kindLabel(l, k); got == "" || got == "highlights.kind."+string(k) {
				t.Errorf("%s / %s : libellé absent (%q)", l, k, got)
			}
		}
	}
	if got := kindLabel(i18n.Default, "inconnue"); got != "inconnue" {
		t.Errorf("nature inconnue = %q, attendu la clé brute", got)
	}
}

func TestView_Erreurs(t *testing.T) {
	ctx := context.Background()
	if _, err := NewView(nil, nil).GetMatchHighlights(ctx, "M1"); !errors.Is(err, games.ErrCapabilityNotSupported) {
		t.Errorf("titre sans temps forts : %v", err)
	}
	if _, err := NewView(&fakeReader{}, nil).GetMatchHighlights(ctx, "M1"); !errors.Is(err, port.ErrHighlightsNotAvailable) {
		t.Errorf("match sans fichier : %v", err)
	}
	boom := errors.New("disque")
	if _, err := NewView(&fakeReader{errs: map[string]error{"M1": boom}}, nil).GetMatchHighlights(ctx, "M1"); !errors.Is(err, boom) {
		t.Errorf("lecture en échec : %v", err)
	}
}

func TestView_AnnuaireEnEchecLaissePasserLesMoments(t *testing.T) {
	reader := &fakeReader{files: map[string]port.MatchHighlights{"M1": twoPlayerFile("M1", true)}}
	page, err := NewView(reader, &fakeNames{err: errors.New("lecture")}).GetMatchHighlights(context.Background(), "M1")
	if err != nil || len(page.Moments) != 2 {
		t.Fatalf("page = %+v, err = %v", page, err)
	}
}

func TestClipDurationS(t *testing.T) {
	cases := []struct {
		start, end int64
		want       int
	}{{0, 0, 1}, {0, -5, 1}, {0, 1, 1}, {0, 1000, 1}, {0, 1001, 2}, {1000, 9000, 8}, {0, 45000, 45}}
	for _, c := range cases {
		if got := clipDurationS(c.start, c.end); got != c.want {
			t.Errorf("clipDurationS(%d,%d) = %d, attendu %d", c.start, c.end, got, c.want)
		}
	}
}
