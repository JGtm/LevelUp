package service

// weapon_precision_pages_test.go — le bloc « Précision » servi par les pages du service (Sessions, Synthèse,
// Séries temporelles, Vue match, Tendances) : un seul chargement par weaponprecisionload, un titre sans source
// de précision par arme donne « pas de bloc », les libellés suivent la langue de la requête.

import (
	"context"
	"testing"
	"time"

	"levelup/go-api/internal/analysis/trends"
	"levelup/go-api/internal/analysis/weaponprecision"
	"levelup/go-api/internal/ctxkeys"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/games"
	"levelup/go-api/internal/games/canonical"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/legacymatch"
	"levelup/go-api/internal/port"
)

// fakePrecisionRepo simule port.WeaponAccuracyRepository : les lignes par match et le compteur du jeu se règlent
// par champ ; err remplace la lecture par match.
type fakePrecisionRepo struct {
	rows     []port.WeaponAccuracyMatchRow
	counters []domain.MatchShotCounter
	err      error
	calls    int
	filters  port.WeaponAccuracyFilters
}

func (f *fakePrecisionRepo) LoadWeaponAccuracyByMatch(
	_ context.Context, _ string, filters port.WeaponAccuracyFilters,
) ([]port.WeaponAccuracyMatchRow, error) {
	f.calls++
	f.filters = filters
	return f.rows, f.err
}

func (f *fakePrecisionRepo) LoadMatchShotCounters(
	context.Context, string, port.WeaponAccuracyFilters,
) ([]domain.MatchShotCounter, error) {
	return f.counters, nil
}

const (
	precXUID   = "x1"
	precBR75   = "0xBR75"
	precMagnum = "0xMAGNUM"
)

func precRow(match, weapon, label string, shots int64, hits float64, head *int64) port.WeaponAccuracyMatchRow {
	return port.WeaponAccuracyMatchRow{
		WeaponPrecisionRow: domain.WeaponPrecisionRow{
			MatchID: match, XUID: precXUID, WeaponID: weapon, Shots: shots, Hits: hits, Zones: zonesFromHead(head, hits), Sufficient: true,
		},
		Label: label, Class: domain.FragClassShoulder,
	}
}

// zonesFromHead range les touches à la tête d'une ligne de test en zones : tête, le reste au torse.
func zonesFromHead(head *int64, hits float64) *domain.WeaponZoneHits {
	if head == nil {
		return nil
	}
	return &domain.WeaponZoneHits{Head: float64(*head), Chest: hits - float64(*head)}
}

func precCounter(match string, shots, hits int64) domain.MatchShotCounter {
	return domain.MatchShotCounter{MatchID: match, XUID: precXUID, ShotsFired: &shots, ShotsHit: &hits}
}

// precRepo : deux matchs m1 et m2, BR75 et Magnum, compteur du jeu ; BR75 porte les têtes quand heads.
func precRepo(heads bool) *fakePrecisionRepo {
	var h1, h2 *int64
	if heads {
		a, b := int64(30), int64(20)
		h1, h2 = &a, &b
	}
	r := &fakePrecisionRepo{
		rows: []port.WeaponAccuracyMatchRow{
			precRow("m1", precBR75, "BR75", 100, 40, h1),
			precRow("m1", precMagnum, "Magnum", 50, 45, nil),
			precRow("m2", precBR75, "BR75", 100, 50, h2),
		},
		counters: []domain.MatchShotCounter{precCounter("m1", 160, 90), precCounter("m2", 110, 55)},
	}
	return r
}

func precStatsRows() []legacymatch.StatsMatchRow {
	return []legacymatch.StatsMatchRow{
		{MatchID: "m1", StartTime: time.Now().Add(-2 * time.Hour), Kills: 10, Deaths: 4},
		{MatchID: "m2", StartTime: time.Now().Add(-1 * time.Hour), Kills: 8, Deaths: 6},
	}
}

func precCanonRows() []canonical.PlayerMatchRow {
	now := time.Now()
	return []canonical.PlayerMatchRow{
		{Summary: canonical.MatchSummary{MatchID: "m1", StartedAtUTC: now.Add(-2 * time.Hour)}},
		{Summary: canonical.MatchSummary{MatchID: "m2", StartedAtUTC: now.Add(-1 * time.Hour)}},
	}
}

func allWeaponsLabel(loc i18n.Locale) string { return i18n.Msg(loc, "precision.all_weapons", nil) }

func TestSessionPrecision_Halo5(t *testing.T) {
	repo := precRepo(false)
	svc := &SessionPageService{titleSlug: "halo_5", gamertag: "GT", weaponAccuracyRepo: repo}
	entry := &domain.SessionCompareEntry{}
	svc.attachSessionFragDistribution(context.Background(), entry, nil, precStatsRows())

	p := entry.Precision
	if p == nil {
		t.Fatal("Precision absente")
	}
	if p.MatchCount != 2 || p.Total.Shots != 270 || p.Detail != domain.PrecisionDetailAvailable {
		t.Errorf("bloc inattendu : %+v", p)
	}
	if p.ZonesCapable || p.Total.Head.State != domain.PrecisionHeadUnavailable {
		t.Errorf("Halo 5 : têtes indisponibles attendues, got %+v / %v", p.ZonesCapable, p.Total.Head.State)
	}
	if len(p.Weapons) != 2 || p.Weapons[0].Label != "BR75" {
		t.Errorf("armes par volume de tirs : %+v", p.Weapons)
	}
	if repo.filters.Gamertag != "GT" || len(repo.filters.MatchIDs) != 2 || repo.calls != 1 {
		t.Errorf("une lecture sur le périmètre de la session : filtre %+v, appels %d", repo.filters, repo.calls)
	}
}

func TestSessionPrecision_HaloInfiniteTetes(t *testing.T) {
	svc := &SessionPageService{titleSlug: "halo_infinite", gamertag: "GT", weaponAccuracyRepo: precRepo(true)}
	entry := &domain.SessionCompareEntry{}
	svc.attachSessionFragDistribution(context.Background(), entry, nil, precStatsRows())

	p := entry.Precision
	if p == nil || !p.ZonesCapable {
		t.Fatalf("bloc à têtes attendu : %+v", p)
	}
	var br *domain.PrecisionLine
	for i := range p.Weapons {
		if p.Weapons[i].WeaponID == precBR75 {
			br = &p.Weapons[i]
		}
	}
	if br == nil || br.Head.State != domain.PrecisionHeadKnown || br.Head.HeadHits != 50 {
		t.Errorf("têtes du BR75 : %+v", br)
	}
}

// Titre sans source de précision par arme, dépôt absent, joueur inconnu ou périmètre vide : « pas de bloc ».
func TestPrecision_SansSource(t *testing.T) {
	ctx := context.Background()
	absent := &fakePrecisionRepo{err: games.ErrCapabilityNotSupported}
	ok := precRepo(false)

	sess := func(repo port.WeaponAccuracyRepository, gt string, rows []legacymatch.StatsMatchRow) *domain.PrecisionBlock {
		svc := &SessionPageService{titleSlug: "halo_5", gamertag: gt}
		if repo != nil {
			svc.weaponAccuracyRepo = repo
		}
		e := &domain.SessionCompareEntry{}
		svc.attachSessionFragDistribution(ctx, e, nil, rows)
		return e.Precision
	}
	if sess(absent, "GT", precStatsRows()) != nil {
		t.Error("capacité absente : Precision attendue nil")
	}
	if sess(nil, "GT", precStatsRows()) != nil {
		t.Error("dépôt absent : Precision attendue nil")
	}
	if sess(ok, "", precStatsRows()) != nil {
		t.Error("gamertag vide : Precision attendue nil")
	}
	if sess(ok, "GT", nil) != nil {
		t.Error("session vide : Precision attendue nil")
	}

	syn := &SynthesisService{titleSlug: "halo_infinite", gamertag: "GT", weaponAccuracyRepo: absent}
	if syn.loadPrecision(ctx, precCanonRows()) != nil {
		t.Error("Synthèse, capacité absente : nil attendu")
	}
	mv := &MatchViewService{titleSlug: "halo_infinite", xuid: precXUID, weaponAccuracyRepo: absent}
	if mv.matchPrecision(ctx, "m1") != nil {
		t.Error("Vue match, capacité absente : nil attendu")
	}
	ts := &TimeseriesService{titleSlug: "halo_infinite", gamertag: "GT", weaponAccuracyRepo: absent}
	if ts.loadPrecisionSeries(ctx, precStatsRows(), weaponprecision.SeriesChoice{}) != nil {
		t.Error("Séries, capacité absente : nil attendu")
	}
	tr := &TrendsService{titleSlug: "halo_infinite", playerXUID: precXUID, loc: time.UTC, weaponAccuracy: absent}
	if p, z := tr.weaponPrecision(ctx, []trends.Match{{ID: "m1", Start: time.Now()}}, time.Now(), ""); p != nil || z != nil {
		t.Error("Tendances, capacité absente : nil attendu")
	}
}

func TestSynthesisPrecision_ToutesLesArmes(t *testing.T) {
	rows := make([]port.WeaponAccuracyMatchRow, 0, synthesisWeaponChartTopN+5)
	for i := 0; i < synthesisWeaponChartTopN+5; i++ {
		id := "0xW" + string(rune('A'+i))
		rows = append(rows, precRow("m1", id, "W"+string(rune('A'+i)), int64(100+i), 50, nil))
	}
	repo := &fakePrecisionRepo{rows: rows, counters: []domain.MatchShotCounter{precCounter("m1", 5000, 2000)}}
	svc := &SynthesisService{titleSlug: "halo_5", gamertag: "GT", weaponAccuracyRepo: repo}
	p := svc.loadPrecision(context.Background(), precCanonRows()[:1])
	if p == nil || len(p.Weapons) != synthesisWeaponChartTopN+5 {
		t.Fatalf("toutes les armes attendues (%d), got %+v", synthesisWeaponChartTopN+5, p)
	}
	if len(repo.filters.MatchIDs) != 1 || repo.filters.Gamertag != "GT" {
		t.Errorf("filtre : %+v", repo.filters)
	}
}

func TestMatchPrecision_UnMatchUnJoueur(t *testing.T) {
	repo := precRepo(true)
	svc := &MatchViewService{titleSlug: "halo_infinite", xuid: precXUID, weaponAccuracyRepo: repo}
	p := svc.matchPrecision(context.Background(), "m1")
	if p == nil || p.MatchCount != 1 || p.Total.Shots != 160 {
		t.Fatalf("bloc du match m1 : %+v", p)
	}
	if len(repo.filters.XUIDs) != 1 || repo.filters.XUIDs[0] != precXUID || len(repo.filters.MatchIDs) != 1 {
		t.Errorf("filtre : %+v", repo.filters)
	}
}

func TestTimeseriesPrecision_SerieDeLArmeChoisie(t *testing.T) {
	svc := &TimeseriesService{titleSlug: "halo_5", gamertag: "GT", weaponAccuracyRepo: precRepo(false)}
	ctx := context.Background()

	all := svc.loadPrecisionSeries(ctx, precStatsRows(), weaponprecision.SeriesChoice{})
	if all == nil || len(all.Points) != 2 {
		t.Fatalf("deux points attendus : %+v", all)
	}
	if len(all.Weapons) < 3 || all.Weapons[0].WeaponID != "" || all.Weapons[0].Label != allWeaponsLabel(i18n.Default) {
		t.Errorf("« Toutes armes » d'abord : %+v", all.Weapons)
	}
	if all.SelectedWeaponID != "" {
		t.Errorf("sélection vide = Toutes armes, got %q", all.SelectedWeaponID)
	}

	br := svc.loadPrecisionSeries(ctx, precStatsRows(), weaponprecision.SeriesChoice{WeaponID: precBR75})
	if br == nil || br.SelectedWeaponID != precBR75 || len(br.Points) != 2 {
		t.Fatalf("série du BR75 : %+v", br)
	}
}

// Le rôle choisi donne la somme par match des armes de ce rôle ; l'arme prime sur le rôle.
func TestTimeseriesPrecision_SerieDuRoleChoisi(t *testing.T) {
	repo := precRepo(false)
	for i := range repo.rows {
		repo.rows[i].Role = "automatic"
		if repo.rows[i].WeaponID == precMagnum {
			repo.rows[i].Role = "sidearm"
		}
	}
	svc := &TimeseriesService{titleSlug: "halo_5", gamertag: "GT", weaponAccuracyRepo: repo}
	ctx := context.Background()

	auto := svc.loadPrecisionSeries(ctx, precStatsRows(), weaponprecision.SeriesChoice{Role: "automatic"})
	if auto == nil || auto.SelectedRole != "automatic" || len(auto.Points) != 2 || auto.Points[0].Shots != 100 {
		t.Fatalf("série du rôle automatic : %+v", auto)
	}
	if len(auto.Roles) != 2 || auto.Roles[0] != "automatic" || auto.Roles[1] != "sidearm" {
		t.Errorf("rôles de la liste : %v", auto.Roles)
	}
	side := svc.loadPrecisionSeries(ctx, precStatsRows(), weaponprecision.SeriesChoice{Role: "sidearm"})
	if side == nil || len(side.Points) != 1 || side.Points[0].Shots != 50 {
		t.Errorf("série du rôle sidearm : %+v", side)
	}
	none := svc.loadPrecisionSeries(ctx, precStatsRows(), weaponprecision.SeriesChoice{Role: "inconnu"})
	if none == nil || len(none.Points) != 0 {
		t.Errorf("rôle inconnu : série vide attendue, got %+v", none)
	}
	both := svc.loadPrecisionSeries(ctx, precStatsRows(), weaponprecision.SeriesChoice{WeaponID: precBR75, Role: "sidearm"})
	if both == nil || both.SelectedRole != "" || both.SelectedWeaponID != precBR75 {
		t.Errorf("l'arme prime : %+v", both)
	}
}

func TestTrendsPrecision_PerimetreDeLaMatrice(t *testing.T) {
	now := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)
	repo := &fakePrecisionRepo{}
	var scope []trends.Match
	for i := 0; i < 12; i++ {
		id := "m" + string(rune('a'+i))
		start := now.Add(-time.Duration(i+1) * 24 * time.Hour)
		scope = append(scope, trends.Match{ID: id, Start: start})
		repo.rows = append(repo.rows, precRow(id, precBR75, "BR75", 100, 40, nil))
		repo.counters = append(repo.counters, precCounter(id, 120, 50))
	}
	svc := &TrendsService{titleSlug: "halo_5", playerXUID: precXUID, loc: time.UTC, weaponAccuracy: repo}
	p, zones := svc.weaponPrecision(context.Background(), scope, now, "")
	if zones != nil {
		t.Errorf("titre sans zones : carte des zones absente attendue, got %+v", zones)
	}
	if p == nil || len(p.Rows) == 0 {
		t.Fatalf("carte attendue : %+v", p)
	}
	if p.Rows[0].WeaponID != "" || p.Rows[0].Label != allWeaponsLabel(i18n.Default) {
		t.Errorf("« Toutes armes » en tête : %+v", p.Rows[0])
	}
	if len(repo.filters.MatchIDs) != 12 || len(repo.filters.XUIDs) != 1 {
		t.Errorf("le dépôt lit exactement le périmètre : %+v", repo.filters)
	}
	if p, z := svc.weaponPrecision(context.Background(), nil, now, ""); p != nil || z != nil {
		t.Error("périmètre vide : nil attendu")
	}
}

// B3.3 : la carte « Zones touchées » se sert avec la carte de précision, d'UN seul chargement, pour l'arme
// demandée ; la liste « Arme » commence par « Toutes armes » ; sans la capacité des zones, la carte est absente.
func TestTrendsZones_ArmeDemandeeEtListe(t *testing.T) {
	now := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)
	repo := &fakePrecisionRepo{}
	var scope []trends.Match
	head := int64(30)
	for i := 0; i < 12; i++ {
		id := "m" + string(rune('a'+i))
		scope = append(scope, trends.Match{ID: id, Start: now.Add(-time.Duration(i+1) * 24 * time.Hour)})
		repo.rows = append(repo.rows, precRow(id, precBR75, "BR75", 100, 40, &head), precRow(id, precMagnum, "Magnum", 100, 40, nil))
		repo.counters = append(repo.counters, precCounter(id, 200, 80))
	}
	svc := &TrendsService{titleSlug: "halo_infinite", playerXUID: precXUID, loc: time.UTC, weaponAccuracy: repo}
	_, z := svc.weaponPrecision(context.Background(), scope, now, precBR75)
	if repo.calls != 1 {
		t.Errorf("un seul chargement attendu, got %d", repo.calls)
	}
	if z == nil || z.SelectedWeaponID != precBR75 || z.State != domain.PrecisionZonesKnown || len(z.Rows) != len(domain.TrendsZoneKeys) {
		t.Fatalf("zones du BR75 : %+v", z)
	}
	if len(z.Weapons) < 2 || z.Weapons[0].WeaponID != "" || z.Weapons[0].Label != allWeaponsLabel(i18n.Default) {
		t.Errorf("« Toutes armes » d'abord : %+v", z.Weapons)
	}
	if z.Rows[0].Zone != domain.PrecisionZoneHead || z.Rows[0].Cells.Horizons[0].Value == nil {
		t.Errorf("tête en première ligne, valeur d'horizon attendue : %+v", z.Rows[0])
	}
	_, zAll := svc.weaponPrecision(context.Background(), scope, now, "")
	if zAll == nil || zAll.SelectedWeaponID != "" {
		t.Errorf("« Toutes armes » par défaut : %+v", zAll)
	}
}

// Les libellés « Toutes armes » suivent la langue de la requête, sur chaque page qui les sert.
func TestPrecision_LibellesDeLaLangueDeLaRequete(t *testing.T) {
	now := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)
	for _, loc := range i18n.Locales() {
		ctx := ctxkeys.WithLocale(context.Background(), string(loc))
		want := allWeaponsLabel(loc)

		sess := &SessionPageService{titleSlug: "halo_5", gamertag: "GT", weaponAccuracyRepo: precRepo(false)}
		e := &domain.SessionCompareEntry{}
		sess.attachSessionFragDistribution(ctx, e, nil, precStatsRows())
		if e.Precision == nil || e.Precision.Total.Label != want {
			t.Errorf("%s : Sessions, libellé %+v, attendu %q", loc, e.Precision, want)
		}
		ts := &TimeseriesService{titleSlug: "halo_5", gamertag: "GT", weaponAccuracyRepo: precRepo(false)}
		if s := ts.loadPrecisionSeries(ctx, precStatsRows(), weaponprecision.SeriesChoice{}); s == nil || s.Weapons[0].Label != want {
			t.Errorf("%s : Séries, libellé %+v, attendu %q", loc, s, want)
		}
		repo := &fakePrecisionRepo{}
		var scope []trends.Match
		for i := 0; i < 12; i++ {
			id := "m" + string(rune('a'+i))
			scope = append(scope, trends.Match{ID: id, Start: now.Add(-time.Duration(i+1) * 24 * time.Hour)})
			repo.rows = append(repo.rows, precRow(id, precBR75, "BR75", 100, 40, nil))
			repo.counters = append(repo.counters, precCounter(id, 120, 50))
		}
		tr := &TrendsService{titleSlug: "halo_5", playerXUID: precXUID, loc: time.UTC, weaponAccuracy: repo}
		if p, _ := tr.weaponPrecision(ctx, scope, now, ""); p == nil || p.Rows[0].Label != want {
			t.Errorf("%s : Tendances, libellé %+v, attendu %q", loc, p, want)
		}
	}
}

// D-5 : Sessions sert une ligne par arme, sans plafond.
func TestSessionPrecision_SansPlafondDArmes(t *testing.T) {
	n := synthesisWeaponChartTopN + 5
	rows := make([]port.WeaponAccuracyMatchRow, 0, n)
	for i := 0; i < n; i++ {
		rows = append(rows, precRow("m1", "0xW"+string(rune('A'+i)), "W"+string(rune('A'+i)), int64(100+i), 50, nil))
	}
	repo := &fakePrecisionRepo{rows: rows, counters: []domain.MatchShotCounter{precCounter("m1", 5000, 2000)}}
	svc := &SessionPageService{titleSlug: "halo_5", gamertag: "GT", weaponAccuracyRepo: repo}
	entry := &domain.SessionCompareEntry{}
	svc.attachSessionFragDistribution(context.Background(), entry, nil, precStatsRows()[:1])
	if entry.Precision == nil || len(entry.Precision.Weapons) != n {
		t.Fatalf("session : %d armes attendues, got %+v", n, entry.Precision)
	}
}

// Les matchs au film incomplet ne se servent qu'en Sessions, seule page qui en écrit la note : les autres
// pages (Synthèse, vue du match) ne portent pas la liste.
func TestPrecision_MatchsIncompletsSeulementEnSessions(t *testing.T) {
	insuffisant := precRow("m2", precBR75, "BR75", 100, 50, nil)
	insuffisant.Sufficient = false
	build := func() *fakePrecisionRepo {
		r := precRepo(true)
		r.rows = []port.WeaponAccuracyMatchRow{precRow("m1", precBR75, "BR75", 100, 40, nil), insuffisant}
		return r
	}
	ctx := context.Background()

	sess := &SessionPageService{titleSlug: "halo_infinite", gamertag: "GT", weaponAccuracyRepo: build()}
	entry := &domain.SessionCompareEntry{}
	sess.attachSessionFragDistribution(ctx, entry, nil, precStatsRows())
	if entry.Precision == nil || len(entry.Precision.IncompleteMatches) != 1 {
		t.Fatalf("Sessions : un match incomplet attendu, got %+v", entry.Precision)
	}

	syn := &SynthesisService{titleSlug: "halo_infinite", gamertag: "GT", weaponAccuracyRepo: build()}
	if p := syn.loadPrecision(ctx, precCanonRows()); p == nil || p.IncompleteMatches != nil {
		t.Errorf("Synthèse : aucune liste de matchs incomplets attendue, got %+v", p)
	}
	mv := &MatchViewService{titleSlug: "halo_infinite", xuid: precXUID, weaponAccuracyRepo: build()}
	if p := mv.matchPrecision(ctx, "m2"); p == nil || p.IncompleteMatches != nil {
		t.Errorf("Vue du match : aucune liste de matchs incomplets attendue, got %+v", p)
	}
}
