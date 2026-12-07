package teammates

// teammates_matchs_sans_jeu_test.go — UN AMI DONT LE JEU A PLANTÉ.
//
// Il est inscrit au match (ligne de l'équipe alliée, toutes ses mesures à zéro) sans y avoir joué. Deux
// règles tenues ensemble : le match RESTE dans la session et dans la composition (ADR 0033), et il ne se
// compte comme joué par lui dans aucun calcul par membre de la page.

import (
	"context"
	"math"
	"testing"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/games/canonical"
)

// sansJeuMatch : le match de la fixture où l'allié n'a pas joué.
const sansJeuMatch = "m2"

// pageSansJeuFixture : la page complète (trois matchs de la session S1, joueur principal et allié), où
// l'allié a planté sur m2 : sa ligne d'équipe alliée porte l'indicateur, toutes mesures à zéro ; sa ligne
// canonique est à zéro (27 s de présence) ; il n'a aucun événement sur ce match.
func pageSansJeuFixture() (*countingSquadRepo, *fakeSquadLoader) {
	repo, loader := pageCompleteFixture()
	for i, a := range repo.allyRows {
		if a.MatchID == sansJeuMatch && a.XUID == "x_ally" {
			repo.allyRows[i] = domain.AllyParticipant{
				MatchID: sansJeuMatch, XUID: "x_ally", Gamertag: "Ally", Outcome: domain.OutcomeDNF, NotPlayed: true,
			}
		}
	}
	var impacts []domain.ImpactEventRow
	for _, e := range repo.impactRows {
		if e.MatchID == sansJeuMatch && e.XUID == "x_ally" {
			continue
		}
		impacts = append(impacts, e)
	}
	repo.impactRows = impacts
	rows := append([]canonical.PlayerMatchRow(nil), loader.rowsByGT["Ally"]...)
	for i, r := range rows {
		if r.Summary.MatchID == sansJeuMatch {
			rows[i] = rowWithStatsXUID("x_ally", sansJeuMatch, r.Summary.StartedAtUTC, canonical.OutcomeDNF, 0, 0, 0, 27, 0, 0)
			rows[i].Enrichment.PerformanceScore = nil
		}
	}
	loader.rowsByGT["Ally"] = rows
	// La carte des lignes (clé de la carte de chaleur), sur des copies : la fixture d'origine est partagée.
	for _, gt := range []string{"Main", "Ally"} {
		withMap := append([]canonical.PlayerMatchRow(nil), loader.rowsByGT[gt]...)
		for i := range withMap {
			withMap[i].Summary.Map = &canonical.AssetReference{Kind: "map", ID: "map-aq", DefaultLabel: "Aquarius"}
		}
		loader.rowsByGT[gt] = withMap
	}
	return repo, loader
}

func pageSansJeu(t *testing.T) domain.TeammatesPageResponse {
	t.Helper()
	repo, loader := pageSansJeuFixture()
	resp, err := servicePageComplete(repo, loader).GetPage(context.Background(), "x_main",
		domain.TeammatesQueryRequest{SelectedGamertags: []string{"Ally"}})
	if err != nil {
		t.Fatalf("GetPage : %v", err)
	}
	return resp
}

// TestGetPage_AmiSansJeu_MatchGardeDansLaSessionNonCompteJoue : le match reste dans la session (historique,
// sessions de la composition), et le tableau d'impact par session ne le compte pas comme joué par l'allié.
func TestGetPage_AmiSansJeu_MatchGardeDansLaSessionNonCompteJoue(t *testing.T) {
	resp := pageSansJeu(t)
	historique := map[string]bool{}
	for _, r := range resp.MatchHistory {
		historique[r.MatchID] = true
	}
	if len(resp.MatchHistory) != 3 || !historique[sansJeuMatch] {
		t.Fatalf("historique %v : le match sans jeu de l'allié doit rester dans la session", historique)
	}
	if len(resp.CompositionSessions) != 1 || resp.CompositionSessions[0].MatchCount != 3 {
		t.Fatalf("sessions de la composition %+v : attendu S1 à 3 matchs", resp.CompositionSessions)
	}
	imp := resp.SquadImpactSessions
	if imp == nil || len(imp.Sessions) != 1 || len(imp.Sessions[0].Matches) != 3 {
		t.Fatalf("tableau d'impact %+v : attendu une session de 3 matchs", imp)
	}
	joues := map[string]int{}
	for _, p := range imp.Sessions[0].Players {
		joues[p.Player] = p.MatchesPlayed
	}
	if joues["Main"] != 3 || joues["Ally"] != 2 {
		t.Errorf("matchs joués %v : attendu Main 3, Ally 2 (m2 non joué par l'allié)", joues)
	}
	for _, tot := range imp.Totals {
		if tot.Player == "Ally" && tot.MatchesPlayed != 2 {
			t.Errorf("total de l'allié : %d matchs joués, attendu 2", tot.MatchesPlayed)
		}
	}
}

// TestGetPage_AmiSansJeu_Bandeau : la carte et les indicateurs de l'allié portent sur ses deux matchs joués ;
// ceux du joueur principal restent sur les trois.
func TestGetPage_AmiSansJeu_Bandeau(t *testing.T) {
	resp := pageSansJeu(t)
	if resp.Header == nil || resp.Header.KPIsByXUID == nil {
		t.Fatal("bandeau attendu")
	}
	if k := resp.Header.KPIsByXUID["x_ally"]; k == nil || k.MatchesCount != 2 || k.KillsPerGame != 4 {
		t.Errorf("indicateurs de l'allié %+v : attendu 2 matchs, 4 frags par match", k)
	}
	if s := resp.Header.SoloKPIs; s == nil || s.MatchesCount != 3 {
		t.Errorf("indicateurs solo %+v : attendu 3 matchs", s)
	}
}

// TestGetPage_AmiSansJeu_Radar : les axes sommés de l'allié (combat, soutien) se rapportent à ses deux matchs
// joués, pas aux trois de la population.
func TestGetPage_AmiSansJeu_Radar(t *testing.T) {
	resp := pageSansJeu(t)
	for _, s := range resp.SynergyRadar {
		if s.Player != "Ally" {
			continue
		}
		for _, a := range s.Axes {
			if a.Axis != "combat" {
				continue
			}
			// Combat : 25 par match joué = 100 ; l'allié a (4 + 0 + 0) × (1 + 0,4 × 0,40) par match joué.
			want := math.Round(a.Raw/(25.0*2)*100*100) / 100
			if math.Abs(a.Value-want) > 0.02 {
				t.Errorf("combat de l'allié %v (brut %v) : attendu %v (seuil sur 2 matchs joués)", a.Value, a.Raw, want)
			}
			return
		}
	}
	t.Fatal("axe combat de l'allié absent")
}

// TestGetPage_RadarSansFantome_LigneManquante : sans aucun match sans jeu, une base de coéquipier à qui il
// manque la ligne d'un match partagé ne change pas son seuil : il reste le nombre de matchs partagés (3).
func TestGetPage_RadarSansFantome_LigneManquante(t *testing.T) {
	repo, loader := pageCompleteFixture()
	var rows []canonical.PlayerMatchRow
	for _, r := range loader.rowsByGT["Ally"] {
		if r.Summary.MatchID != "m3" {
			rows = append(rows, r)
		}
	}
	if len(rows) != len(loader.rowsByGT["Ally"])-1 {
		t.Fatalf("fixture : %d lignes après retrait de m3, attendu une de moins", len(rows))
	}
	loader.rowsByGT["Ally"] = rows
	resp, err := servicePageComplete(repo, loader).GetPage(context.Background(), "x_main",
		domain.TeammatesQueryRequest{SelectedGamertags: []string{"Ally"}})
	if err != nil {
		t.Fatalf("GetPage : %v", err)
	}
	for _, s := range resp.SynergyRadar {
		if s.Player != "Ally" {
			continue
		}
		for _, a := range s.Axes {
			if a.Axis != "combat" {
				continue
			}
			want := math.Round(a.Raw/(25.0*3)*100*100) / 100
			if math.Abs(a.Value-want) > 0.02 {
				t.Errorf("combat de l'allié %v (brut %v) : attendu %v (seuil sur les 3 matchs partagés)", a.Value, a.Raw, want)
			}
			return
		}
	}
	t.Fatal("axe combat de l'allié absent")
}

// TestGetPage_AmiSansJeu_ParMinute : le compte et les cadences de l'allié ignorent m2.
func TestGetPage_AmiSansJeu_ParMinute(t *testing.T) {
	resp := pageSansJeu(t)
	for _, e := range resp.PerMinuteStats {
		switch e.Player {
		case "Ally":
			if e.MatchCount != 2 || e.KillsPerMinute == nil || *e.KillsPerMinute != 0.4 {
				t.Errorf("allié %+v : attendu 2 matchs, 0,4 frag par minute (8 frags en 20 min)", e)
			}
		case "Main":
			if e.MatchCount != 3 {
				t.Errorf("principal : %d matchs, attendu 3", e.MatchCount)
			}
		}
	}
}

// TestGetPage_AmiSansJeu_CarteDeChaleur : la cellule de l'allié compte ses deux matchs joués.
func TestGetPage_AmiSansJeu_CarteDeChaleur(t *testing.T) {
	resp := pageSansJeu(t)
	if resp.MapHeatmap == nil {
		t.Fatal("carte de chaleur attendue")
	}
	for _, c := range resp.MapHeatmap.Cells {
		if c.Player == "Ally" && c.MatchCount != 2 {
			t.Errorf("cellule de l'allié %+v : attendu 2 matchs", c)
		}
		if c.Player == "Main" && c.MatchCount != 3 {
			t.Errorf("cellule du principal %+v : attendu 3 matchs", c)
		}
	}
}

// TestGetPage_AmiSansJeu_SeriesDePerformance : la série de l'allié n'a pas de point sur m2 ; la performance
// d'escouade de m2 dans l'historique est celle du seul joueur qui l'a joué.
func TestGetPage_AmiSansJeu_SeriesDePerformance(t *testing.T) {
	resp := pageSansJeu(t)
	for _, pt := range resp.PerformanceSeries["Ally"] {
		if pt.MatchID == sansJeuMatch {
			t.Errorf("point de l'allié sur le match qu'il n'a pas joué : %+v", pt)
		}
	}
	if n := len(resp.PerformanceSeries["Ally"]); n != 2 {
		t.Errorf("série de l'allié : %d points, attendu 2", n)
	}
	if n := len(resp.PerformanceSeries["Main"]); n != 3 {
		t.Errorf("série du principal : %d points, attendu 3", n)
	}
}

// TestGetPage_AmiSansJeu_PremierFrag : la bande de l'allié compte ses deux matchs joués (« x sur 2 »).
func TestGetPage_AmiSansJeu_PremierFrag(t *testing.T) {
	resp := pageSansJeu(t)
	for _, s := range resp.FirstBlood {
		if s.Player == "Ally" && len(s.Matches) != 2 {
			t.Errorf("premier frag de l'allié : %d matchs, attendu 2", len(s.Matches))
		}
		if s.Player == "Main" && len(s.Matches) != 3 {
			t.Errorf("premier frag du principal : %d matchs, attendu 3", len(s.Matches))
		}
	}
}

// TestSquadPerfByMatch_AmiSansJeu : la performance d'escouade d'un match (frise des sessions) ne prend pas la
// note d'un membre qui ne l'a pas joué, même quand une note existe.
func TestSquadPerfByMatch_AmiSansJeu(t *testing.T) {
	_, loader := pageSansJeuFixture()
	rows := loader.rowsByGT["Ally"]
	for i := range rows {
		if rows[i].Summary.MatchID == sansJeuMatch {
			v := 25.0
			rows[i].Enrichment.PerformanceScore = &v
		}
	}
	perf := 60.0
	population := []domain.SquadMatchRow{{MatchID: sansJeuMatch, PerformanceScore: &perf}}
	svc := &TeammatesService{titleSlug: "halo_infinite", gamertag: "Main", squadLoader: loader}
	svc.sansJeu = matchsSansJeuDe("x_main", []domain.AllyParticipant{
		{MatchID: sansJeuMatch, XUID: "x_ally", NotPlayed: true},
	})
	if got := svc.squadPerfByMatch(context.Background(), population, []string{"Ally"}); got[sansJeuMatch] != 60 {
		t.Errorf("performance d'escouade de m2 = %v, attendu 60 (la note de l'allié sans jeu n'entre pas)", got[sansJeuMatch])
	}
	// Le principal sans jeu : sa note n'entre pas non plus.
	svc.sansJeu = matchsSansJeuDe("x_main", []domain.AllyParticipant{
		{MatchID: sansJeuMatch, XUID: "x_main", NotPlayed: true},
	})
	if got := svc.squadPerfByMatch(context.Background(), population, []string{"Ally"}); got[sansJeuMatch] != 25 {
		t.Errorf("performance d'escouade de m2 = %v, attendu 25 (la note du principal sans jeu n'entre pas)", got[sansJeuMatch])
	}
}

// TestLignesJouees_NeModifiePasLaTranche : les lectures de la page partagent les lignes d'un membre entre les
// blocs ; retirer un match n'en modifie jamais la tranche.
func TestLignesJouees_NeModifiePasLaTranche(t *testing.T) {
	_, loader := pageSansJeuFixture()
	rows := loader.rowsByGT["Ally"]
	avant := make([]string, len(rows))
	for i, r := range rows {
		avant[i] = r.Summary.MatchID
	}
	sj := matchsSansJeuDe("x_main", []domain.AllyParticipant{{MatchID: sansJeuMatch, XUID: "x_ally", NotPlayed: true}})
	got := sj.lignesJouees(rows)
	if len(got) != 2 || got[0].Summary.MatchID != "m1" || got[1].Summary.MatchID != "m3" {
		t.Errorf("lignes jouées %v, attendu m1 et m3", got)
	}
	for i, r := range rows {
		if r.Summary.MatchID != avant[i] {
			t.Fatalf("tranche d'origine modifiée : %v", rows)
		}
	}
	if got := (matchsSansJeu{}).lignesJouees(rows); len(got) != 3 {
		t.Errorf("sans équipe alliée lue, rien ne se retire : %d lignes", len(got))
	}
}

// Bandeau : la ligne d'un membre sans jeu sort de ses matchs ; un membre qui n'a joué AUCUN des matchs
// (session faite du seul match planté) garde sa ligne, pour que sa carte reste au bandeau.
func TestPartagesJoues_MembreSansAucunMatchJoueGardeSaCarte(t *testing.T) {
	ligne := func(xuid string) canonical.PlayerMatchRow {
		var r canonical.PlayerMatchRow
		r.Self.Identity.XUID = xuid
		return r
	}
	gtToXUID := map[string]string{"Main": "x_main", "Ally": "x_ally"}
	shared := []domain.SquadSharedMatch{
		{MatchID: "m1", Players: map[string]canonical.PlayerMatchRow{"Main": ligne(""), "Ally": ligne("x_ally")}},
		{MatchID: "m2", Players: map[string]canonical.PlayerMatchRow{"Main": ligne(""), "Ally": ligne("x_ally")}},
	}
	sj := matchsSansJeuDe("x_main", []domain.AllyParticipant{{MatchID: "m2", XUID: "x_ally", NotPlayed: true}})
	got := sj.partagesJoues(shared, gtToXUID)
	if len(got) != 2 || len(got[0].Players) != 2 || len(got[1].Players) != 1 {
		t.Fatalf("matchs partagés %+v : attendu les 2 matchs, l'allié retiré de m2 seulement", got)
	}
	if len(shared[1].Players) != 2 {
		t.Error("les matchs reçus ont été modifiés")
	}
	// Le principal planté sur l'unique match : sa ligne reste (le xuid vient de gtToXUID).
	seul := shared[1:]
	sj = matchsSansJeuDe("x_main", []domain.AllyParticipant{{MatchID: "m2", XUID: "x_main", NotPlayed: true}})
	if got := sj.partagesJoues(seul, gtToXUID); len(got[0].Players) != 2 {
		t.Errorf("joueurs de m2 = %v, attendu les deux (aucun autre match joué par le principal)", got[0].Players)
	}
}
