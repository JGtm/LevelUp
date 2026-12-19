package highlights

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	detector "levelup/go-api/internal/analysis/highlights"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/games"
	"levelup/go-api/internal/port"
)

type fakeHistory struct {
	items []domain.MatchHistoryRow
	total int
	err   error
	reqs  []domain.MatchHistoryQueryRequest
}

func (f *fakeHistory) GetPage(_ context.Context, req domain.MatchHistoryQueryRequest) (domain.MatchHistoryPageResponse, error) {
	f.reqs = append(f.reqs, req)
	if f.err != nil {
		return domain.MatchHistoryPageResponse{}, f.err
	}
	total := f.total
	if total == 0 {
		total = len(f.items)
	}
	return domain.MatchHistoryPageResponse{
		Summary: domain.MatchHistoryQuerySummary{TotalMatchesScoped: total},
		Table:   domain.MatchHistoryTable{Items: f.items},
	}, nil
}

func (f *fakeHistory) ExportCSV(context.Context, domain.MatchHistoryQueryRequest) ([]domain.MatchHistoryRow, error) {
	return nil, nil
}
func (f *fakeHistory) OutcomeText(context.Context, int) string { return "" }

type countingCache struct {
	stored   *domain.HighlightsScopeSet
	variants []string
	builds   int
}

func (c *countingCache) Load(ctx context.Context, variant string,
	build func(context.Context) (domain.HighlightsScopeSet, bool, error)) (domain.HighlightsScopeSet, error) {
	c.variants = append(c.variants, variant)
	if c.stored != nil {
		return cloneSet(*c.stored), nil
	}
	c.builds++
	set, degraded, err := build(ctx)
	if err == nil && !degraded {
		kept := cloneSet(set)
		c.stored = &kept
	}
	return set, err
}

func cloneSet(s domain.HighlightsScopeSet) domain.HighlightsScopeSet {
	s.Records = append([]domain.HighlightsScopeRecord(nil), s.Records...)
	return s
}

func matchRow(id string, day int, kills int) domain.MatchHistoryRow {
	mapName := "Map " + id
	return domain.MatchHistoryRow{
		MatchID: id, StartTime: time.Date(2026, 12, day, 20, 0, 0, 0, time.UTC),
		MapUI: &mapName, Kills: kills, Outcome: "win",
	}
}

func fileWith(matchID string, perPlayer map[string][]detector.Moment) port.MatchHighlights {
	f := port.MatchHighlights{MatchID: matchID, FrameIntervalMs: 33, ClockKnown: true}
	for _, x := range []string{"1001", "1002", "1003"} {
		if ms, ok := perPlayer[x]; ok {
			f.Players = append(f.Players, detector.PlayerMoments{XUID: x, Moments: ms})
		}
	}
	return f
}

// scopeEnv : trois matchs, du plus récent au plus ancien : M3 (jour 3), M2 (jour 2, sans fichier), M1 (jour 1).
func scopeEnv() (*Browser, *fakeHistory, *fakeReader, *fakeNames) {
	history := &fakeHistory{items: []domain.MatchHistoryRow{matchRow("M3", 3, 10), matchRow("M2", 2, 30), matchRow("M1", 1, 20)}}
	reader := &fakeReader{files: map[string]port.MatchHighlights{
		"M3": fileWith("M3", map[string][]detector.Moment{
			"1001": {moment("a3", 200, 260, detector.KindSeries), moment("a3b", 900, 960, detector.KindGesture)},
			"1002": {moment("b3", 400, 460, detector.KindClutch)},
			"1003": {moment("c3", 500, 560, detector.KindPrecision)},
		}),
		"M1": fileWith("M1", map[string][]detector.Moment{
			"1001": {moment("a1", 300, 360, detector.KindLongShot)},
			"1002": {moment("b1", 100, 160, detector.KindObjective)},
		}),
	}}
	names := &fakeNames{byMatch: map[string]map[string]string{
		"M3": {"1002": "Bravo", "1003": "Charlie"}, "M1": {"1002": "Bravo"},
	}}
	b := NewBrowser(BrowserDeps{History: history, Reader: reader, Names: names, ActiveXUID: "1001", ActiveGamertag: "Alpha",
		Audience: NewAudience("1001", friends("1002", "1003"))})
	return b, history, reader, names
}

func ids(p domain.HighlightsScopePage) []string {
	var out []string
	for _, r := range p.Records {
		out = append(out, r.Moment.ID)
	}
	return out
}

func equal(a, b []string) bool { return fmt.Sprint(a) == fmt.Sprint(b) }

func TestScope_JoueurActifSeulParDefaut(t *testing.T) {
	b, history, _, names := scopeEnv()
	page, err := b.QueryScope(context.Background(), domain.HighlightsScopeQuery{})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"a3", "a3b", "a1"}; !equal(ids(page), want) {
		t.Fatalf("moments = %v, attendu %v (match récent d'abord, rejeu ensuite)", ids(page), want)
	}
	if page.Records[0].Moment.Gamertag != "Alpha" {
		t.Errorf("gamertag du joueur actif = %q", page.Records[0].Moment.Gamertag)
	}
	if page.Records[0].Match.MatchID != "M3" || page.Records[0].Match.Kills != 10 {
		t.Errorf("colonnes du match non reprises de la lecture de l'Explorer : %+v", page.Records[0].Match)
	}
	s := page.Summary
	if s.TotalMoments != 3 || s.MatchesWithMoments != 2 || s.MatchesAwaitingHighlights != 1 || s.Truncated {
		t.Errorf("résumé = %+v", s)
	}
	if len(names.calls) != 0 {
		t.Errorf("annuaire appelé pour le seul joueur actif : %v", names.calls)
	}
	if len(history.reqs) != 1 || history.reqs[0].Pagination.PageSize != scopeMatchCeiling {
		t.Errorf("la lecture de l'Explorer doit être appelée une fois sur tout le périmètre : %+v", history.reqs)
	}
}

func TestScope_CoequipiersChoisis(t *testing.T) {
	b, _, _, names := scopeEnv()
	page, err := b.QueryScope(context.Background(), domain.HighlightsScopeQuery{TeammateXUIDs: []string{"1002", " 1002 ", "1003"}})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"a3", "b3", "c3", "a3b", "b1", "a1"}; !equal(ids(page), want) {
		t.Fatalf("moments = %v, attendu %v", ids(page), want)
	}
	byID := map[string]string{}
	for _, r := range page.Records {
		byID[r.Moment.ID] = r.Moment.Gamertag
	}
	if byID["b3"] != "Bravo" || byID["c3"] != "Charlie" || byID["b1"] != "Bravo" {
		t.Errorf("gamertags = %v", byID)
	}
	// 1002 et 1003 sont nommés d'abord dans M3 (le plus récent) : un seul appel d'annuaire, jamais un par ligne.
	if len(names.calls) != 1 || names.calls[0] != "M3" {
		t.Errorf("appels de l'annuaire = %v, attendu un seul, sur M3", names.calls)
	}
}

func TestScope_PerimetreVideEstUnePageVide(t *testing.T) {
	b, _, _, _ := scopeEnv()
	b.deps.History = &fakeHistory{}
	page, err := b.QueryScope(context.Background(), domain.HighlightsScopeQuery{})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Records) != 0 || page.Pagination.Total != 0 || page.Pagination.Page != 1 || page.Pagination.HasNext {
		t.Errorf("page = %+v", page)
	}
}

func TestScope_TriEtPagination(t *testing.T) {
	b, _, _, _ := scopeEnv()
	ctx := context.Background()
	q := domain.HighlightsScopeQuery{
		TeammateXUIDs: []string{"1002", "1003"}, SortField: domain.HighlightsSortKills, SortDir: "desc",
		Pagination: domain.PaginationRequest{Page: 1, PageSize: 3},
	}
	p1, err := b.QueryScope(ctx, q)
	if err != nil {
		t.Fatal(err)
	}
	// M1 a 20 frags (2 moments), M3 en a 10 (4 moments) : M1 d'abord ; à égalité, le rejeu.
	if want := []string{"b1", "a1", "a3"}; !equal(ids(p1), want) {
		t.Errorf("page 1 = %v, attendu %v", ids(p1), want)
	}
	if m := p1.Pagination; m.Total != 6 || m.Page != 1 || m.PageSize != 3 || !m.HasNext || m.HasPrev {
		t.Errorf("pagination page 1 = %+v", m)
	}
	q.Pagination.Page = 2
	p2, _ := b.QueryScope(ctx, q)
	if want := []string{"b3", "c3", "a3b"}; !equal(ids(p2), want) {
		t.Errorf("page 2 = %v, attendu %v", ids(p2), want)
	}
	q.Pagination.Page = 9
	if p9, _ := b.QueryScope(ctx, q); p9.Pagination.Page != 2 {
		t.Errorf("page hors bornes = %d, attendu la dernière", p9.Pagination.Page)
	}
	q.SortField, q.SortDir = domain.HighlightsSortMoment, "asc"
	q.Pagination = domain.PaginationRequest{Page: 1, PageSize: 2}
	pm, _ := b.QueryScope(ctx, q)
	if want := []string{"b1", "a3"}; !equal(ids(pm), want) {
		t.Errorf("tri par moment = %v, attendu %v", ids(pm), want)
	}
}

func TestSortRecords_ValeursAbsentesEnDernier(t *testing.T) {
	score := func(v int) *int { return &v }
	mk := func(id string, perf *int) domain.HighlightsScopeRecord {
		m := matchRow(id, 1, 0)
		m.PerformanceScoreRelative = perf
		return domain.HighlightsScopeRecord{Match: m, Moment: domain.HighlightMoment{ID: id}}
	}
	for _, dir := range []string{"asc", "desc"} {
		rows := []domain.HighlightsScopeRecord{mk("none", nil), mk("p40", score(40)), mk("p70", score(70))}
		sortRecords(rows, domain.HighlightsSortPerf, dir)
		if rows[2].Moment.ID != "none" {
			t.Errorf("%s : valeur absente pas en dernier : %s %s %s", dir, rows[0].Moment.ID, rows[1].Moment.ID, rows[2].Moment.ID)
		}
	}
}

func TestScope_CacheSansTriNiPage(t *testing.T) {
	b, history, _, _ := scopeEnv()
	cache := &countingCache{}
	b.deps.Cache = cache
	ctx := context.Background()
	for _, q := range []domain.HighlightsScopeQuery{
		{}, {SortField: domain.HighlightsSortScore}, {Pagination: domain.PaginationRequest{Page: 2, PageSize: 1}},
	} {
		if _, err := b.QueryScope(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	if cache.builds != 1 || len(history.reqs) != 1 {
		t.Errorf("constructions = %d, lectures de l'Explorer = %d, attendu 1 et 1", cache.builds, len(history.reqs))
	}
	if cache.variants[0] != cache.variants[1] || cache.variants[1] != cache.variants[2] {
		t.Errorf("la clé de cache change avec le tri ou la page : %v", cache.variants)
	}
	other, _ := scopeVariant("fr", domain.HighlightsScopeQuery{}, b.selectedPlayers(context.Background(), []string{"1002"}))
	if other == cache.variants[0] {
		t.Error("la clé de cache ignore les joueurs choisis")
	}
	if en, _ := scopeVariant("en", domain.HighlightsScopeQuery{}, b.selectedPlayers(context.Background(), nil)); en == cache.variants[0] {
		t.Error("la clé de cache ignore la langue")
	}
}

func TestScope_FichierIllisibleServiMaisPasGarde(t *testing.T) {
	b, _, reader, _ := scopeEnv()
	reader.errs = map[string]error{"M1": errors.New("octets illisibles")}
	cache := &countingCache{}
	b.deps.Cache = cache
	page, err := b.QueryScope(context.Background(), domain.HighlightsScopeQuery{})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"a3", "a3b"}; !equal(ids(page), want) {
		t.Errorf("moments = %v, attendu %v", ids(page), want)
	}
	if cache.stored != nil {
		t.Error("un résultat incomplet a été gardé")
	}
}

func TestScope_PerimetreTronque(t *testing.T) {
	b, history, _, _ := scopeEnv()
	history.total = scopeMatchCeiling + 5
	page, err := b.QueryScope(context.Background(), domain.HighlightsScopeQuery{})
	if err != nil || !page.Summary.Truncated {
		t.Errorf("truncated = %v, err = %v", page.Summary.Truncated, err)
	}
}

func TestScope_Erreurs(t *testing.T) {
	ctx := context.Background()
	b, history, reader, _ := scopeEnv()
	b.deps.Reader = nil
	if _, err := b.QueryScope(ctx, domain.HighlightsScopeQuery{}); !errors.Is(err, games.ErrCapabilityNotSupported) {
		t.Errorf("titre sans temps forts : %v", err)
	}
	b.deps.Reader = reader
	reader.errs = map[string]error{"M3": games.ErrCapabilityNotSupported}
	if _, err := b.QueryScope(ctx, domain.HighlightsScopeQuery{}); !errors.Is(err, games.ErrCapabilityNotSupported) {
		t.Errorf("capacité retirée à la lecture : %v", err)
	}
	history.err = errors.New("base")
	if _, err := b.QueryScope(ctx, domain.HighlightsScopeQuery{}); err == nil {
		t.Error("échec de la lecture de l'Explorer avalé")
	}
	cctx, cancel := context.WithCancel(ctx)
	cancel()
	history.err = nil
	reader.errs = nil
	if _, err := b.QueryScope(cctx, domain.HighlightsScopeQuery{}); !errors.Is(err, context.Canceled) {
		t.Errorf("contexte annulé : %v", err)
	}
}

func TestPaginateRecords(t *testing.T) {
	recs := make([]domain.HighlightsScopeRecord, 45)
	_, m := paginateRecords(recs, domain.PaginationRequest{})
	if m.PageSize != domain.DefaultHighlightsPageSize || m.Total != 45 || !m.HasNext {
		t.Errorf("défauts = %+v", m)
	}
	out, m := paginateRecords(recs, domain.PaginationRequest{Page: 3, PageSize: 20})
	if len(out) != 5 || m.HasNext || !m.HasPrev {
		t.Errorf("dernière page = %d lignes, %+v", len(out), m)
	}
}

// La colonne « Clip » se trie sur la durée du moment (ses bornes sur l'axe du rejeu) : le serveur ne sert plus de durée
// de clip, c'est le web qui l'applique aux bornes (de 8 à 20 s, ordre inchangé).
func TestSortRecords_ClipParLaDureeDuMoment(t *testing.T) {
	mk := func(id string, startMs, endMs int64) domain.HighlightsScopeRecord {
		return domain.HighlightsScopeRecord{
			Match:  matchRow(id, 1, 0),
			Moment: domain.HighlightMoment{ID: id, StartReplayMs: startMs, EndReplayMs: endMs},
		}
	}
	rows := []domain.HighlightsScopeRecord{mk("long", 10_000, 40_000), mk("court", 5_000, 8_000), mk("moyen", 0, 12_000)}
	sortRecords(rows, domain.HighlightsSortClipDuration, "asc")
	if got := rows[0].Moment.ID + " " + rows[1].Moment.ID + " " + rows[2].Moment.ID; got != "court moyen long" {
		t.Errorf("tri croissant = %s, attendu court moyen long", got)
	}
	sortRecords(rows, domain.HighlightsSortClipDuration, "desc")
	if got := rows[0].Moment.ID + " " + rows[1].Moment.ID + " " + rows[2].Moment.ID; got != "long moyen court" {
		t.Errorf("tri décroissant = %s, attendu long moyen court", got)
	}
}

func TestScope_CoequipierHorsAmisNonListe(t *testing.T) {
	b, _, _, _ := scopeEnv()
	b.deps.Audience = NewAudience("1001", friends("1002")) // 1003 est dans la composition sans être un ami
	page, err := b.QueryScope(context.Background(), domain.HighlightsScopeQuery{TeammateXUIDs: []string{"1002", "1003"}})
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range page.Records {
		if r.Moment.XUID == "1003" {
			t.Fatalf("le moment %s d'un coéquipier hors amis est listé", r.Moment.ID)
		}
	}
	if want := []string{"a3", "b3", "a3b", "b1", "a1"}; !equal(ids(page), want) {
		t.Errorf("moments = %v, attendu %v (le joueur actif et son ami)", ids(page), want)
	}
}

func TestScope_SansAudienceLeJoueurActifSeul(t *testing.T) {
	b, _, _, _ := scopeEnv()
	b.deps.Audience = nil
	b = NewBrowser(b.deps)
	page, err := b.QueryScope(context.Background(), domain.HighlightsScopeQuery{TeammateXUIDs: []string{"1002"}})
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range page.Records {
		if r.Moment.XUID != "1001" {
			t.Fatalf("sans audience, seul le joueur actif se liste : %s de %s", r.Moment.ID, r.Moment.XUID)
		}
	}
}

// Les sessions d'escouade choisies partent à la lecture des matchs et changent la clé de cache.
func TestScope_SessionsDEscouadeTransmisesEtDansLaCle(t *testing.T) {
	b, history, _, _ := scopeEnv()
	ctx := context.Background()
	q := domain.HighlightsScopeQuery{PickedSquadSessionLabels: []string{"Q1"}}
	if _, err := b.QueryScope(ctx, q); err != nil {
		t.Fatal(err)
	}
	if len(history.reqs) != 1 || len(history.reqs[0].PickedSquadSessionLabels) != 1 || history.reqs[0].PickedSquadSessionLabels[0] != "Q1" {
		t.Fatalf("la lecture des matchs doit recevoir la session d'escouade : %+v", history.reqs)
	}
	sel := b.selectedPlayers(ctx, nil)
	with, _ := scopeVariant("fr", q, sel)
	without, _ := scopeVariant("fr", domain.HighlightsScopeQuery{}, sel)
	if with == without {
		t.Error("la clé de cache ignore les sessions d'escouade")
	}
}
