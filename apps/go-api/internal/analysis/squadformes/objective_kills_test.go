package squadformes

import (
	"testing"

	"levelup/go-api/internal/analysis/narrative"
	"levelup/go-api/internal/analysis/sessionusage"
	"levelup/go-api/internal/domain"
)

func killsInput() Input {
	return Input{
		PlayerXUID: "moi",
		SquadPlayers: []domain.SessionUsageSquadPlayer{
			{XUID: "moi", Gamertag: "JGtm"}, {XUID: "cop", Gamertag: "Joueur90002"},
		},
		Metas: []MatchMeta{
			{MatchID: "ctf", StartTime: "2026-07-31T19:00:00Z"},
			{MatchID: "slayer", StartTime: "2026-07-31T19:10:00Z"},
			{MatchID: "vip", StartTime: "2026-07-31T19:20:00Z"},
			{MatchID: "zones", StartTime: "2026-07-31T19:30:00Z"},
		},
		Matches: []sessionusage.MatchInput{
			{MatchID: "ctf", PlayerTeam: team(0)}, {MatchID: "slayer", PlayerTeam: team(0)},
			{MatchID: "vip", PlayerTeam: team(0)}, {MatchID: "zones", PlayerTeam: team(0)},
		},
		Objectives: []ObjectiveColumnRow{
			{MatchID: "ctf", XUID: "moi", Family: narrative.FamilyCTF, KillsMeasured: true,
				Values: map[string]float64{"flag_captures": 2, "flag_carriers_killed": 3, "flag_returners_killed": 1, "time_as_flag_carrier_seconds": 40.5}},
			{MatchID: "ctf", XUID: "cop", Family: narrative.FamilyCTF, KillsMeasured: true,
				Values: map[string]float64{"flag_carriers_killed": 7}},
			// Chasse au VIP : une feuille, aucune des cinq colonnes ; les aides ne sont pas des éliminations.
			{MatchID: "vip", XUID: "moi", Family: narrative.FamilyVIP, Values: map[string]float64{"vip_kills": 4, "vip_assists": 5}},
			{MatchID: "zones", XUID: "moi", Family: narrative.FamilyZonesStrongholds, KillsMeasured: true,
				Values: map[string]float64{"zone_captures": 3, "zone_offensive_kills": 2, "zone_defensive_kills": 0, "time_in_zones_seconds": 12.25}},
		},
	}
}

func killsOf(b domain.SquadFormesBlock, xuid string) *domain.SquadFormesObjectiveKills {
	for i := range b.ObjectiveKills {
		if b.ObjectiveKills[i].XUID == xuid {
			return &b.ObjectiveKills[i]
		}
	}
	return nil
}

func TestBuild_EliminationsDObjectifParJoueur(t *testing.T) {
	b := Build(killsInput())
	moi := killsOf(b, "moi")
	if moi == nil {
		t.Fatalf("pas d'entrée pour le joueur de la page : %+v", b.ObjectiveKills)
	}
	// Mesurés : le drapeau (3 + 1) et les zones (2 + 0). La chasse au VIP a une feuille mais aucune élimination.
	if moi.MeasuredMatches != 2 || moi.Kills != 6 || moi.PerMatch == nil || *moi.PerMatch != 3 {
		t.Errorf("moi = %+v, want 2 matchs mesurés, 6 éliminations, 3 par match", moi)
	}
	if len(moi.Matches) != 2 || moi.Matches[0].MatchID != "ctf" || moi.Matches[0].Kills != 4 ||
		moi.Matches[1].MatchID != "zones" || moi.Matches[1].Kills != 2 {
		t.Errorf("éliminations par match = %+v, want ctf 4 puis zones 2, dans l'ordre du scope", moi.Matches)
	}
	// Le cumul est celui des Séries temporelles : les six totaux, aides sur le VIP comprises, sur tous les matchs à objectif.
	want := domain.ObjectiveAggregate{
		FlagCaptures: 2, FlagCarrierSeconds: 40.5, ZoneCaptures: 3, ZoneSeconds: 12.25,
		FlagCarriersKilled: 3, FlagReturnersKilled: 1, ZoneOffensiveKills: 2, VipAssists: 5,
	}
	if moi.Totals != want {
		t.Errorf("cumul = %+v, want %+v", moi.Totals, want)
	}
}

func TestBuild_EliminationsDObjectifCoequipier(t *testing.T) {
	b := Build(killsInput())
	cop := killsOf(b, "cop")
	if cop == nil || cop.MeasuredMatches != 1 || cop.Kills != 7 || cop.PerMatch == nil || *cop.PerMatch != 7 {
		t.Errorf("coéquipier = %+v, want 1 match mesuré, 7 éliminations", cop)
	}
	// Un joueur du bloc sans feuille d'objectif n'a pas d'entrée.
	in := killsInput()
	in.SquadPlayers = append(in.SquadPlayers, domain.SessionUsageSquadPlayer{XUID: "absent", Gamertag: "X"})
	if killsOf(Build(in), "absent") != nil {
		t.Error("un joueur sans feuille d'objectif porte une entrée")
	}
}

// Un coéquipier inscrit à un match sans y avoir joué (jeu planté) : sa ligne d'objectif de ce match,
// mesurée à zéro, n'entre ni au dénominateur ni dans ses éliminations ; la feuille du match reste publiée.
func TestBuild_EliminationsDObjectifCoequipierSansJeu(t *testing.T) {
	in := killsInput()
	in.Objectives = append(in.Objectives, ObjectiveColumnRow{
		MatchID: "zones", XUID: "cop", Family: narrative.FamilyZonesStrongholds, KillsMeasured: true, Values: map[string]float64{},
	})
	blocAvant := Build(in)
	avant := killsOf(blocAvant, "cop")
	if avant == nil || avant.MeasuredMatches != 2 || avant.PerMatch == nil || *avant.PerMatch != 3.5 {
		t.Fatalf("témoin sans prédicat = %+v, attendu 2 matchs mesurés, 3,5 par match", avant)
	}
	in.NotPlayed = func(matchID, xuid string) bool { return matchID == "zones" && xuid == "cop" }
	b := Build(in)
	cop := killsOf(b, "cop")
	if cop == nil || cop.MeasuredMatches != 1 || cop.Kills != 7 || cop.PerMatch == nil || *cop.PerMatch != 7 {
		t.Errorf("coéquipier = %+v, attendu 1 match mesuré, 7 par match (le match sans jeu n'entre pas)", cop)
	}
	if moi := killsOf(b, "moi"); moi == nil || moi.MeasuredMatches != 2 {
		t.Errorf("joueur de la page = %+v, attendu ses 2 matchs mesurés inchangés", moi)
	}
	if len(b.Matches) != len(blocAvant.Matches) {
		t.Errorf("%d feuilles de match publiées, attendu %d : le match sans jeu reste au bloc", len(b.Matches), len(blocAvant.Matches))
	}
}

// Sessions : le joueur seul, sans liste d'escouade, est celui de la page.
func TestBuild_EliminationsDObjectifJoueurSeul(t *testing.T) {
	in := killsInput()
	in.SquadPlayers = nil
	b := Build(in)
	if len(b.ObjectiveKills) != 1 || b.ObjectiveKills[0].XUID != "moi" {
		t.Errorf("entrées = %+v, want le seul joueur de la page", b.ObjectiveKills)
	}
}

// Aucun match du scope n'a ses éliminations mesurées (chasse au VIP seule) : rien n'est publié, la carte garde son état vide.
func TestBuild_EliminationsDObjectifAucunMatchMesure(t *testing.T) {
	in := killsInput()
	in.Objectives = in.Objectives[2:3] // la chasse au VIP seule
	if got := Build(in).ObjectiveKills; got != nil {
		t.Errorf("entrées = %+v, want aucune", got)
	}
}

// Un zéro mesuré (drapeau sans élimination) est une mesure : il entre au dénominateur.
func TestBuild_EliminationsDObjectifUnZeroMesureCompte(t *testing.T) {
	in := killsInput()
	in.Objectives = []ObjectiveColumnRow{
		{MatchID: "ctf", XUID: "moi", Family: narrative.FamilyCTF, KillsMeasured: true, Values: map[string]float64{"flag_captures": 1}},
		{MatchID: "zones", XUID: "moi", Family: narrative.FamilyZonesStrongholds, KillsMeasured: true, Values: map[string]float64{"zone_offensive_kills": 3}},
	}
	moi := killsOf(Build(in), "moi")
	if moi == nil || moi.MeasuredMatches != 2 || moi.PerMatch == nil || *moi.PerMatch != 1.5 {
		t.Errorf("moi = %+v, want 1,5 par match (un zéro mesuré et un 3)", moi)
	}
}

// Une seule définition de « match mesuré » sur les trois surfaces : les cinq colonnes d'élimination ne sont pas
// toutes NULL. Une ligne de drapeau dont ces cinq colonnes sont NULL mais dont `flag_captures` est renseignée
// (KillsMeasured faux) n'entre ni au dénominateur ni dans les éliminations par match, comme dans les Séries temporelles.
func TestBuild_EliminationsDObjectifCinqColonnesNullNeComptentPas(t *testing.T) {
	in := killsInput()
	in.Objectives = []ObjectiveColumnRow{
		{MatchID: "ctf", XUID: "moi", Family: narrative.FamilyCTF, KillsMeasured: false, Values: map[string]float64{"flag_captures": 2}},
		{MatchID: "zones", XUID: "moi", Family: narrative.FamilyZonesStrongholds, KillsMeasured: true, Values: map[string]float64{"zone_offensive_kills": 3}},
	}
	moi := killsOf(Build(in), "moi")
	if moi == nil || moi.MeasuredMatches != 1 || moi.PerMatch == nil || *moi.PerMatch != 3 {
		t.Errorf("moi = %+v, want 1 match mesuré, 3 par match (la ligne aux cinq colonnes NULL est hors dénominateur)", moi)
	}
	// Son cumul d'actions, lui, compte : la ligne existe.
	if moi != nil && moi.Totals.FlagCaptures != 2 {
		t.Errorf("captures = %d, want 2 (le cumul garde la ligne)", moi.Totals.FlagCaptures)
	}
}

// Un zéro mesuré est une mesure : des matchs à objectif mesurés tous à zéro donnent « 0 par match à objectif »
// avec leur dénominateur, même si le bloc ne publie aucun match à objectif (famille aux seules valeurs nulles).
func TestBuild_EliminationsDObjectifZeroMesureAffiche(t *testing.T) {
	in := killsInput()
	in.Objectives = []ObjectiveColumnRow{
		{MatchID: "ctf", XUID: "moi", Family: narrative.FamilyCTF, KillsMeasured: true, Values: map[string]float64{}},
		{MatchID: "zones", XUID: "moi", Family: narrative.FamilyZonesStrongholds, KillsMeasured: true, Values: map[string]float64{}},
	}
	b := Build(in)
	if len(b.Matches) != 0 {
		t.Fatalf("le bloc publie %d match(s) à objectif : le cas testé est celui d'un scope sans feuille publiée", len(b.Matches))
	}
	moi := killsOf(b, "moi")
	if moi == nil || moi.MeasuredMatches != 2 || moi.Kills != 0 || moi.PerMatch == nil || *moi.PerMatch != 0 {
		t.Fatalf("moi = %+v, want 2 matchs mesurés, 0 élimination, 0 par match", moi)
	}
	// Chaque match mesuré porte de quoi se placer sur l'axe sans le bloc : début et mode.
	if len(moi.Matches) != 2 || moi.Matches[0].StartTime != "2026-07-31T19:00:00Z" || moi.Matches[1].MatchID != "zones" {
		t.Errorf("matches = %+v, want ctf puis zones avec leur début", moi.Matches)
	}
}
