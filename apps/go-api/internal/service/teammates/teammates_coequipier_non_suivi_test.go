package teammates

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/games"
	"levelup/go-api/internal/games/canonical"
)

// Témoin des six blocs de l'Escouade avec un coéquipier suivi (friend1) et un coéquipier sans
// base personnelle (friend2) : chargeur simulé dont LoadFor refuse friend2 comme le fait
// l'adaptateur de production (capacité non prise en charge, cause « non suivi »).

var temoinT0 = time.Date(2026, 4, 1, 10, 0, 0, 0, time.UTC)

// erreurNonSuivi : l'erreur que LoadFor rend pour un joueur sans profil suivi.
func erreurNonSuivi() error {
	return fmt.Errorf("%w: title=%q gamertag=%q (%w)",
		games.ErrCapabilityNotSupported, "halo_infinite", "friend2", domain.ErrPlayerNotTracked)
}

// temoinLigne : un match de la carte « Streets » du joueur xuid.
func temoinLigne(xuid, matchID string, kills int, perf *float64) canonical.PlayerMatchRow {
	r := rowWithStatsXUID(xuid, matchID, temoinT0, canonical.OutcomeWin, kills, 4, 3, 600, 50, 0)
	r.Enrichment.PerformanceScore = perf
	r.Summary.Map = &canonical.AssetReference{Kind: "map", ID: "Streets", DefaultLabel: "Streets"}
	return r
}

// temoinChargeur : main et friend1 suivis (notes de performance), friend2 sans base personnelle
// mais présent dans la base partagée (mêmes matchs, notes absentes).
func temoinChargeur() *fakeSquadLoader {
	p80, p50 := 80.0, 50.0
	return &fakeSquadLoader{
		rowsByGT: map[string][]canonical.PlayerMatchRow{
			"main":    {temoinLigne("xuid-main", "m1", 10, &p80), temoinLigne("xuid-main", "m2", 8, &p80)},
			"friend1": {temoinLigne("xuid-f1", "m1", 6, &p50), temoinLigne("xuid-f1", "m2", 4, &p50)},
		},
		errByGT: map[string]error{"friend2": erreurNonSuivi()},
		sharedByXUID: map[string][]canonical.PlayerMatchRow{
			"xuid-f2": {temoinLigne("xuid-f2", "m1", 12, nil), temoinLigne("xuid-f2", "m2", 2, nil)},
		},
	}
}

func temoinService(l *fakeSquadLoader) *TeammatesService {
	s := &TeammatesService{titleSlug: "halo_infinite", gamertag: "main", squadLoader: l}
	s.xuidsMembres = map[string]string{"friend1": "xuid-f1", "friend2": "xuid-f2"}
	return s
}

func temoinJSON(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return "erreur: " + err.Error()
	}
	return string(b)
}

// resumeDesSixBlocs rend un résumé compact et déterministe des six blocs pour chaque membre.
func resumeDesSixBlocs(s *TeammatesService) string {
	ctx := context.Background()
	p80 := 80.0
	sel := []string{"friend1", "friend2"}
	rows := []domain.SquadMatchRow{
		{MatchID: "m1", StartTime: temoinT0, MapUI: "Streets", PerformanceScore: &p80, Kills: 10, Deaths: 4, Assists: 3, TimePlayedSecs: 600},
		{MatchID: "m2", StartTime: temoinT0.Add(time.Hour), MapUI: "Streets", PerformanceScore: &p80, Kills: 8, Deaths: 4, Assists: 3, TimePlayedSecs: 600},
	}
	var sb strings.Builder
	issues := &dataIssues{}
	fmt.Fprintf(&sb, "heatmap: %s\n", temoinJSON(s.buildSquadMapHeatmap(ctx, rows, sel, issues, domain.GroupesDeCartes{})))
	fmt.Fprintf(&sb, "heatmap.issues: %s\n", temoinJSON(issues.list()))
	main := []canonical.PlayerMatchRow{temoinLigne("xuid-main", "m1", 10, &p80), temoinLigne("xuid-main", "m2", 8, &p80)}
	fmt.Fprintf(&sb, "briefing: %s\n", temoinJSON(s.buildBriefingHeaderForTeammatesPage(ctx, main, sel, nil, nil, nil)))
	fmt.Fprintf(&sb, "radar: %s\n", temoinJSON(s.buildSquadSynergyRadar(ctx, rows, "main", sel)))
	fmt.Fprintf(&sb, "series_perf: %s\n", temoinJSON(s.buildSquadPerformanceSeries(ctx, rows, "main", "xuid-main", sel, nil)))
	fmt.Fprintf(&sb, "par_minute: %s\n", temoinJSON(s.buildSquadPerMinuteStats(ctx, rows, "main", sel, nil)))
	fmt.Fprintf(&sb, "perf_session: %s\n", temoinJSON(s.squadPerfByMatch(ctx, rows, sel)))
	return sb.String()
}

// TestTemoinSixBlocs_ecritSortie range le résumé dans le fichier nommé par TEMOIN_E2_SORTIE
// (sans variable : le résumé est seulement calculé).
func TestTemoinSixBlocs_ecritSortie(t *testing.T) {
	out := resumeDesSixBlocs(temoinService(temoinChargeur()))
	if chemin := os.Getenv("TEMOIN_E2_SORTIE"); chemin != "" {
		if err := os.WriteFile(chemin, []byte(out), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// temoinBlocs : les six blocs sur la population de deux matchs, un résultat par bloc.
type temoinBlocs struct {
	heatmap  *domain.SquadMapHeatmap
	issues   []domain.DataIssue
	header   *domain.SquadHeader
	radar    []domain.SquadSynergyRadarSeries
	series   map[string][]domain.SquadPerformanceSeriesPoint
	parMinut []domain.SquadPerMinuteEntry
	perfSess map[string]float64
}

func lireSixBlocs(s *TeammatesService) temoinBlocs {
	ctx := context.Background()
	p80 := 80.0
	sel := []string{"friend1", "friend2"}
	rows := []domain.SquadMatchRow{
		{MatchID: "m1", StartTime: temoinT0, MapUI: "Streets", PerformanceScore: &p80, Kills: 10, Deaths: 4, Assists: 3, TimePlayedSecs: 600},
		{MatchID: "m2", StartTime: temoinT0.Add(time.Hour), MapUI: "Streets", PerformanceScore: &p80, Kills: 8, Deaths: 4, Assists: 3, TimePlayedSecs: 600},
	}
	issues := &dataIssues{}
	main := []canonical.PlayerMatchRow{temoinLigne("xuid-main", "m1", 10, &p80), temoinLigne("xuid-main", "m2", 8, &p80)}
	return temoinBlocs{
		heatmap:  s.buildSquadMapHeatmap(ctx, rows, sel, issues, domain.GroupesDeCartes{}),
		issues:   issues.list(),
		header:   s.buildBriefingHeaderForTeammatesPage(ctx, main, sel, nil, nil, nil),
		radar:    s.buildSquadSynergyRadar(ctx, rows, "main", sel),
		series:   s.buildSquadPerformanceSeries(ctx, rows, "main", "xuid-main", sel, nil),
		parMinut: s.buildSquadPerMinuteStats(ctx, rows, "main", sel, nil),
		perfSess: s.squadPerfByMatch(ctx, rows, sel),
	}
}

func celluleDe(t *testing.T, h *domain.SquadMapHeatmap, joueur string) domain.SquadMapHeatmapCell {
	t.Helper()
	for _, c := range h.Cells {
		if c.Player == joueur {
			return c
		}
	}
	t.Fatalf("heatmap sans cellule pour %s", joueur)
	return domain.SquadMapHeatmapCell{}
}

// Le coéquipier sans base personnelle apparaît dans les six blocs avec ce que la base partagée
// porte ; la note de performance reste vide, jamais zéro ; la cause reste signalée une fois.
func TestCoequipierNonSuivi_ApparaitDansLesSixBlocs(t *testing.T) {
	l := temoinChargeur()
	b := lireSixBlocs(temoinService(l))

	// Heatmap : matchs comptés, pas de note, cause signalée.
	c := celluleDe(t, b.heatmap, "friend2")
	if c.MatchCount != 2 || c.PerfAvg != nil {
		t.Errorf("heatmap friend2 : 2 matchs et note vide attendus, got %+v", c)
	}
	if len(b.issues) != 1 || b.issues[0].Code != domain.DataIssueTeammateNotTracked || b.issues[0].Detail != "friend2" {
		t.Errorf("la cause « non suivi » doit rester signalée une fois, got %+v", b.issues)
	}
	// Briefing : sa carte et ses KPI existent (xuid lu sur ses lignes).
	if b.header == nil || b.header.KPIsByXUID["xuid-f2"] == nil {
		t.Fatalf("briefing sans KPI pour friend2 : %+v", b.header)
	}
	// Sans note : carte sans score, et score d'escouade inchangé (75 avec ou sans lui).
	if b.header.SquadScore == nil || b.header.SquadScore.Score != 75 {
		t.Errorf("score d'escouade attendu 75, got %+v", b.header.SquadScore)
	}
	for _, c := range b.header.PlayerCards {
		if c.XUID == "xuid-f2" && (c.Score != nil || c.Label != "" || c.Comparison != "") {
			t.Errorf("carte de friend2 sans note attendue, got %+v", c)
		}
	}
	// Radar : axes calculés depuis ses lignes partagées.
	if axe := axeRadar(b.radar, "friend2", "combat"); axe != 16.8 {
		t.Errorf("radar friend2 combat = %v, attendu 16.8", axe)
	}
	// Séries de performance : deux points, note absente.
	pts := b.series["friend2"]
	if len(pts) != 2 || pts[0].PerformanceScore != nil || pts[0].Kills != 12 {
		t.Errorf("série friend2 : 2 points sans note attendus, got %+v", pts)
	}
	// Par minute : cadences et compte de matchs.
	var e domain.SquadPerMinuteEntry
	for _, x := range b.parMinut {
		if x.Player == "friend2" {
			e = x
		}
	}
	if e.MatchCount != 2 || e.KillsPerMinute == nil || *e.KillsPerMinute != 0.7 {
		t.Errorf("par minute friend2 : 2 matchs à 0,7 frag/min attendus, got %+v", e)
	}
	// Performance de session : la moyenne n'est pas tirée vers zéro par la note absente.
	if b.perfSess["m1"] != 65 || b.perfSess["m2"] != 65 {
		t.Errorf("performance de session = %v, attendu 65 par match (note absente ignorée)", b.perfSess)
	}
	if len(l.sharedCalls) == 0 {
		t.Errorf("la base partagée n'a pas été lue")
	}
}

func axeRadar(radar []domain.SquadSynergyRadarSeries, joueur, axe string) float64 {
	for _, s := range radar {
		if s.Player != joueur {
			continue
		}
		for _, a := range s.Axes {
			if a.Axis == axe {
				return a.Raw
			}
		}
	}
	return -1
}

// Le coéquipier suivi ne change pas : mêmes sorties que sans lecture partagée.
func TestCoequipierNonSuivi_LeSuiviResteIdentique(t *testing.T) {
	avec := lireSixBlocs(temoinService(temoinChargeur()))
	sans := temoinChargeur()
	sans.sharedByXUID = nil // friend2 reste illisible, comme avant
	ref := lireSixBlocs(temoinService(sans))

	if temoinJSON(celluleDe(t, avec.heatmap, "friend1")) != temoinJSON(celluleDe(t, ref.heatmap, "friend1")) ||
		temoinJSON(celluleDe(t, avec.heatmap, "main")) != temoinJSON(celluleDe(t, ref.heatmap, "main")) {
		t.Error("heatmap : les cellules des membres suivis ont changé")
	}
	for _, j := range []string{"main", "friend1"} {
		if temoinJSON(avec.series[j]) != temoinJSON(ref.series[j]) {
			t.Errorf("séries de performance de %s ont changé", j)
		}
		if axeRadar(avec.radar, j, "combat") != axeRadar(ref.radar, j, "combat") {
			t.Errorf("radar de %s a changé", j)
		}
	}
	for i := 0; i < 2; i++ { // main, friend1 : mêmes cadences
		if temoinJSON(avec.parMinut[i]) != temoinJSON(ref.parMinut[i]) {
			t.Errorf("cadences de %s ont changé", avec.parMinut[i].Player)
		}
	}
	if temoinJSON(avec.perfSess) != temoinJSON(ref.perfSess) {
		t.Errorf("performance de session a changé : %v / %v", avec.perfSess, ref.perfSess)
	}
	// Sans lecture partagée, friend2 reste absent partout (aucune régression de dégradation).
	if celluleDe(t, ref.heatmap, "friend2").MatchCount != 0 || len(ref.series["friend2"]) != 0 {
		t.Error("sans base partagée, friend2 doit rester vide")
	}
}

// Sans xuid connu, pas de repli : comportement d'avant, jamais de résolution par nom.
func TestCoequipierNonSuivi_SansXuidPasDeRepli(t *testing.T) {
	l := temoinChargeur()
	s := temoinService(l)
	s.xuidsMembres = nil
	b := lireSixBlocs(s)
	if celluleDe(t, b.heatmap, "friend2").MatchCount != 0 || len(l.sharedCalls) != 0 {
		t.Errorf("sans xuid, aucune lecture partagée attendue (appels : %v)", l.sharedCalls)
	}
}

// Une vraie panne de LoadFor n'est pas une absence de base : pas de repli, panne signalée.
func TestCoequipierNonSuivi_PanneReelleSansRepli(t *testing.T) {
	l := temoinChargeur()
	l.errByGT["friend2"] = fmt.Errorf("base corrompue")
	b := lireSixBlocs(temoinService(l))
	if len(l.sharedCalls) != 0 {
		t.Errorf("une panne réelle ne doit pas déclencher le repli : %v", l.sharedCalls)
	}
	if len(b.issues) != 1 || b.issues[0].Code != domain.DataIssueHeatmapTeammate {
		t.Errorf("la panne doit rester signalée sous heatmap_teammate, got %+v", b.issues)
	}
}

// Un coéquipier suivi sans base encore (état « pas synchronisé ») est lu de la même façon et sa
// cause reste « teammate_not_synced ».
func TestCoequipierNonSuivi_SuiviSansBaseEncore(t *testing.T) {
	l := temoinChargeur()
	l.errByGT["friend2"] = fmt.Errorf("%w: base absente", games.ErrCapabilityNotSupported)
	b := lireSixBlocs(temoinService(l))
	if celluleDe(t, b.heatmap, "friend2").MatchCount != 2 {
		t.Error("friend2 doit être lu dans la base partagée")
	}
	if len(b.issues) != 1 || b.issues[0].Code != domain.DataIssueTeammateNotSynced {
		t.Errorf("cause attendue teammate_not_synced, got %+v", b.issues)
	}
}

// Une lecture partagée qui échoue vraiment est signalée comme panne, sans masquer la cause.
func TestCoequipierNonSuivi_PanneDeLaLecturePartagee(t *testing.T) {
	l := temoinChargeur()
	l.sharedErr = fmt.Errorf("lecture partagée en échec")
	b := lireSixBlocs(temoinService(l))
	if len(b.issues) != 1 || b.issues[0].Code != domain.DataIssueHeatmapTeammate {
		t.Errorf("panne attendue sous heatmap_teammate, got %+v", b.issues)
	}
}

// La mémoire de la page : plusieurs blocs lisent friend2, la base partagée n'est lue qu'une fois.
func TestCoequipierNonSuivi_LuUneFoisParRequete(t *testing.T) {
	l := temoinChargeur()
	s, _ := temoinService(l).pourLaRequete()
	lireSixBlocs(s)
	if len(l.sharedCalls) != 1 {
		t.Errorf("lecture partagée attendue une fois par requête, got %d : %v", len(l.sharedCalls), l.sharedCalls)
	}
}
