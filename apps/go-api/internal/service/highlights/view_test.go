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

// viewAudience : le joueur de la page (1001) et son ami (1002).
var viewAudience = NewAudience("1001", friends("1002"))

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
	page, err := NewView(reader, names, viewAudience).GetMatchHighlights(context.Background(), "M1")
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
	if a.StartMatchMs == nil || *a.StartMatchMs != 8300 {
		t.Errorf("chrono du match = %v", a.StartMatchMs)
	}
	if !page.ClockKnown || page.MatchID != "M1" {
		t.Errorf("en-tête = %+v", page)
	}
	if len(names.calls) != 1 {
		t.Errorf("annuaire appelé %d fois, attendu 1", len(names.calls))
	}
}

func TestView_SansChronoDuMatch(t *testing.T) {
	reader := &fakeReader{files: map[string]port.MatchHighlights{"M1": twoPlayerFile("M1", false)}}
	page, err := NewView(reader, nil, viewAudience).GetMatchHighlights(context.Background(), "M1")
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range page.Moments {
		if m.StartMatchMs != nil {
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
	view := NewView(reader, nil, viewAudience)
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
	if _, err := NewView(nil, nil, viewAudience).GetMatchHighlights(ctx, "M1"); !errors.Is(err, games.ErrCapabilityNotSupported) {
		t.Errorf("titre sans temps forts : %v", err)
	}
	if _, err := NewView(&fakeReader{}, nil, viewAudience).GetMatchHighlights(ctx, "M1"); !errors.Is(err, port.ErrHighlightsNotAvailable) {
		t.Errorf("match sans fichier : %v", err)
	}
	boom := errors.New("disque")
	if _, err := NewView(&fakeReader{errs: map[string]error{"M1": boom}}, nil, viewAudience).GetMatchHighlights(ctx, "M1"); !errors.Is(err, boom) {
		t.Errorf("lecture en échec : %v", err)
	}
}

func TestView_AnnuaireEnEchecLaissePasserLesMoments(t *testing.T) {
	reader := &fakeReader{files: map[string]port.MatchHighlights{"M1": twoPlayerFile("M1", true)}}
	page, err := NewView(reader, &fakeNames{err: errors.New("lecture")}, viewAudience).GetMatchHighlights(context.Background(), "M1")
	if err != nil || len(page.Moments) != 2 {
		t.Fatalf("page = %+v, err = %v", page, err)
	}
}

func TestView_EtatALInstantEtFDACanonique(t *testing.T) {
	kills, deaths, assists, own, opp, streak, left, aliveOwn, aliveOpp := 7, 2, 4, 30, 25, 3, 520, 4, 3
	m := moment("m-a", 100, 130, detector.KindClutch)
	m.Instant = &detector.Instant{
		ScoreOwn: &own, ScoreOpponent: &opp, Dominance: detector.LeadOpponent, Kills: &kills, Deaths: &deaths, Assists: &assists, Streak: &streak, TimeLeftS: &left,
		AliveOwn: &aliveOwn, AliveOpponent: &aliveOpp,
	}
	bare := moment("m-b", 200, 230, detector.KindSeries)
	bare.Instant = &detector.Instant{Dominance: detector.LeadTie, Kills: &kills} // compteurs incomplets : pas de FDA
	file := port.MatchHighlights{MatchID: "M1", FrameIntervalMs: 33, Players: []detector.PlayerMoments{
		{XUID: "1001", Moments: []detector.Moment{m, bare}},
	}}
	page, err := NewView(&fakeReader{files: map[string]port.MatchHighlights{"M1": file}}, nil, viewAudience).GetMatchHighlights(context.Background(), "M1")
	if err != nil {
		t.Fatal(err)
	}
	got := page.Moments[0].Instant
	if got == nil || got.FDA == nil || got.Dominance != "opponent" || *got.ScoreOwn != 30 || *got.ScoreOpponent != 25 {
		t.Fatalf("état à l'instant mal servi : %+v", got)
	}
	if got.Streak == nil || *got.Streak != 3 || got.TimeLeftS == nil || *got.TimeLeftS != 520 {
		t.Errorf("série et temps restant mal servis : %+v", got)
	}
	if got.AliveOwn == nil || got.AliveOpponent == nil || *got.AliveOwn != 4 || *got.AliveOpponent != 3 {
		t.Errorf("joueurs en vie mal servis : %+v", got)
	}
	// (7 + 4/3 - 2) : le net, jamais le quotient frags / morts (règle 9)
	if want := 7 + 4.0/3 - 2; *got.FDA < want-1e-9 || *got.FDA > want+1e-9 {
		t.Errorf("FDA = %v, attendu %v", *got.FDA, want)
	}
	if partial := page.Moments[1].Instant; partial == nil || partial.FDA != nil || partial.Dominance != "tie" {
		t.Errorf("trois compteurs manquent : pas de FDA, mais la dominance reste servie : %+v", partial)
	}
}

func TestView_LesInconnusNeSontPasServis(t *testing.T) {
	file := twoPlayerFile("M1", true)
	file.Players = append(file.Players, detector.PlayerMoments{
		XUID: "1009", Moments: []detector.Moment{moment("m-inconnu", 300, 340, detector.KindPrecision)},
	})
	reader := &fakeReader{files: map[string]port.MatchHighlights{"M1": file}}
	names := &fakeNames{byMatch: map[string]map[string]string{"M1": {"1001": "Alpha", "1002": "Bravo", "1009": "Inconnu"}}}
	page, err := NewView(reader, names, viewAudience).GetMatchHighlights(context.Background(), "M1")
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Moments) != 2 {
		t.Fatalf("%d moments, attendu 2 : le joueur de la page et son ami, pas l'inconnu : %+v", len(page.Moments), page.Moments)
	}
	for _, m := range page.Moments {
		if m.XUID == "1009" {
			t.Errorf("le moment %s de l'inconnu est servi", m.ID)
		}
	}
	// l'annuaire n'est interrogé que pour les joueurs servis
	if len(names.calls) != 1 {
		t.Errorf("annuaire interrogé %d fois, attendu 1", len(names.calls))
	}
	if _, err := NewView(reader, names, nil).GetMatchHighlights(context.Background(), "M1"); err != nil {
		t.Fatal(err)
	}
}
