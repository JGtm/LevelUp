//go:build integration

package duckdb

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"levelup/go-api/internal/games"
	"levelup/go-api/internal/port"
)

const (
	mateXUID = "xuid_mate"
	mateGT   = "Mate_One"
)

// seedCoequipierSansBase ajoute un coéquipier qui n'a PAS de base personnelle : seulement des
// lignes partagées (participant de deux matchs, médaille, classement par match).
func seedCoequipierSansBase(t *testing.T, pdb *PlayerDB) {
	t.Helper()
	ctx := context.Background()
	seedPlayerMatchesFixtures(t, pdb)
	for _, m := range []struct {
		match         string
		kills, deaths int
	}{{"m_recent_win", 9, 4}, {"m_old_loss", 3, 11}} {
		execOnSharedDBs(t, pdb, ctx, `INSERT INTO shared.match_participants
			(match_id, xuid, gamertag, outcome, kills, deaths, assists, time_played_seconds, team_id)
			VALUES (?, ?, ?, 2, ?, ?, 1, 600, 0)`, m.match, mateXUID, mateGT, m.kills, m.deaths)
	}
	execOnSharedDBs(t, pdb, ctx, `INSERT INTO shared.medals_earned (medal_id, medal_name_id, xuid, match_id, count)
		VALUES (1, 1512363953, ?, 'm_recent_win', 2)`, mateXUID)
	if _, err := pdb.Player.Exec(ctx, `INSERT INTO shared.match_csrs
		(id, match_id, xuid, rating_type, rating_value, tier, sub_tier, season_id, measurement_matches_remaining)
		VALUES (1, 'm_recent_win', ?, 'CSR', 1400.0, 'Gold', 1, 'CsrSeason9-1', 2),
		       (2, 'm_recent_win', ?, 'CSR', 1800.0, 'Diamond', 1, 'CsrSeason-main', 0)`, mateXUID, pTestXUID); err != nil {
		t.Fatalf("seed match_csrs: %v", err)
	}
}

func TestPlayerMatchesRepo_LoadSharedOnly_IdentiteEtChiffresDuCoequipier(t *testing.T) {
	pdb := newTestPlayerDB(t)
	seedCoequipierSansBase(t, pdb)

	rows, err := NewPlayerMatchesRepo(pdb).LoadSharedOnly(context.Background(), mateXUID, mateGT, port.PlayerMatchFilters{})
	if err != nil {
		t.Fatalf("LoadSharedOnly: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("2 matchs attendus, got %d", len(rows))
	}
	for _, r := range rows {
		if r.Self.Identity.XUID != mateXUID || r.Self.Identity.Gamertag != mateGT {
			t.Errorf("la ligne %s doit porter l'identité du coéquipier, got %+v", r.Summary.MatchID, r.Self.Identity)
		}
	}
	// start_time DESC : m_recent_win d'abord, avec les frags du coéquipier (pas ceux du principal : 20).
	if rows[0].Summary.MatchID != "m_recent_win" || rows[0].Self.Kills == nil || *rows[0].Self.Kills != 9 {
		t.Errorf("ligne 0 : m_recent_win à 9 frags attendue, got %s %v", rows[0].Summary.MatchID, rows[0].Self.Kills)
	}
	// Médaille Perfect du coéquipier (pas celle du principal).
	if rows[0].Self.PerfectKills == nil || *rows[0].Self.PerfectKills != 2 {
		t.Errorf("perfect kills du coéquipier = %v, attendu 2", rows[0].Self.PerfectKills)
	}
}

func TestPlayerMatchesRepo_LoadSharedOnly_ChampsPersonnelsVides(t *testing.T) {
	pdb := newTestPlayerDB(t)
	seedCoequipierSansBase(t, pdb)

	rows, err := NewPlayerMatchesRepo(pdb).LoadSharedOnly(context.Background(), mateXUID, mateGT, port.PlayerMatchFilters{})
	if err != nil {
		t.Fatalf("LoadSharedOnly: %v", err)
	}
	for _, r := range rows {
		e := r.Enrichment
		if e.PerformanceScore != nil || e.SessionID != nil || e.SessionLabel != nil ||
			e.DominanceFlag != 0 || e.HadBotTeammate || e.IsWithFriends || e.SkillSnapshot != nil ||
			e.EngagementScoreBrut != nil || e.EngagementPaceRatio != nil {
			t.Errorf("ligne %s : aucun champ personnel attendu, got %+v", r.Summary.MatchID, e)
		}
	}
}

// Mêmes lignes que Load pour le joueur de la base, enrichissements en moins.
func TestPlayerMatchesRepo_LoadSharedOnly_MemesLignesQueLoadSansEnrichissement(t *testing.T) {
	pdb := newTestPlayerDB(t)
	seedCoequipierSansBase(t, pdb)
	repo := NewPlayerMatchesRepo(pdb)
	ctx := context.Background()

	complet, err := repo.Load(ctx, port.PlayerMatchFilters{})
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	partage, err := repo.LoadSharedOnly(ctx, pTestXUID, pTestGamertag, port.PlayerMatchFilters{})
	if err != nil {
		t.Fatalf("LoadSharedOnly: %v", err)
	}
	if len(complet) != len(partage) {
		t.Fatalf("Load %d lignes, LoadSharedOnly %d", len(complet), len(partage))
	}
	for i := range complet {
		if !reflect.DeepEqual(complet[i].Summary, partage[i].Summary) || !reflect.DeepEqual(complet[i].Self, partage[i].Self) {
			t.Errorf("ligne %d (%s) : Summary/Self diffèrent de Load", i, complet[i].Summary.MatchID)
		}
		if complet[i].Enrichment.TeamMMR != nil && partage[i].Enrichment.TeamMMR == nil {
			t.Errorf("ligne %d : le MMR d'équipe partagé doit être servi", i)
		}
	}
}

func TestPlayerMatchesRepo_LoadSharedOnly_XuidInconnuTrancheVide(t *testing.T) {
	pdb := newTestPlayerDB(t)
	seedCoequipierSansBase(t, pdb)
	rows, err := NewPlayerMatchesRepo(pdb).LoadSharedOnly(context.Background(), "xuid_inconnu", "Nobody", port.PlayerMatchFilters{})
	if err != nil {
		t.Fatalf("LoadSharedOnly: %v", err)
	}
	if len(rows) != 0 {
		t.Errorf("xuid inconnu : tranche vide attendue, got %d lignes", len(rows))
	}
}

func TestPlayerMatchesRepo_LoadSharedOnly_FiltresPartagesAppliques(t *testing.T) {
	pdb := newTestPlayerDB(t)
	seedCoequipierSansBase(t, pdb)
	repo := NewPlayerMatchesRepo(pdb)
	ctx := context.Background()

	rows, err := repo.LoadSharedOnly(ctx, mateXUID, mateGT, port.PlayerMatchFilters{MapIDs: []string{"aquarius"}})
	if err != nil || len(rows) != 1 || rows[0].Summary.MatchID != "m_old_loss" {
		t.Errorf("filtre de carte : m_old_loss seul attendu, got %v (%v)", rows, err)
	}
	rows, err = repo.LoadSharedOnly(ctx, mateXUID, mateGT, port.PlayerMatchFilters{Limit: 1})
	if err != nil || len(rows) != 1 {
		t.Errorf("limite 1 : une ligne attendue, got %d (%v)", len(rows), err)
	}
}

func TestPlayerMatchesRepo_LoadSharedOnly_FiltresPersonnelsRefuses(t *testing.T) {
	pdb := newTestPlayerDB(t)
	seedCoequipierSansBase(t, pdb)
	repo := NewPlayerMatchesRepo(pdb)
	faux := false
	cas := map[string]port.PlayerMatchFilters{
		"HadBotTeammate":         {HadBotTeammate: &faux},
		"tri note décroissant":   {OrderBy: "performance_score DESC"},
		"tri note croissant":     {OrderBy: "performance_score ASC"},
		"limite négative (base)": {Limit: -1},
	}
	for nom, f := range cas {
		_, err := repo.LoadSharedOnly(context.Background(), mateXUID, mateGT, f)
		if !errors.Is(err, port.ErrPlayerMatchFiltersInvalid) {
			t.Errorf("%s : ErrPlayerMatchFiltersInvalid attendue, got %v", nom, err)
		}
	}
	if _, err := repo.LoadSharedOnly(context.Background(), " ", mateGT, port.PlayerMatchFilters{}); err == nil {
		t.Error("xuid vide : erreur attendue (jamais les lignes du joueur principal)")
	}
}

// Le classement par match lu est celui du coéquipier, pas celui du joueur principal.
func TestPlayerMatchesRepo_LoadSharedOnly_ClassementDuCoequipier(t *testing.T) {
	pdb := newTestPlayerDB(t)
	seedCoequipierSansBase(t, pdb)
	cible := &PlayerMatchesRepo{pdb: pdb, xuid: mateXUID, gamertag: mateGT}
	meta, err := cible.loadMatchCSRMetaForMatches(context.Background(), []string{"m_recent_win"})
	if err != nil {
		t.Fatalf("loadMatchCSRMetaForMatches: %v", err)
	}
	m, ok := meta["m_recent_win"]
	if !ok || m.seasonID.String != "CsrSeason9-1" || m.measurementRemaining.Int64 != 2 {
		t.Errorf("classement du coéquipier attendu (CsrSeason9-1, 2), got %+v ok=%v", m, ok)
	}
}

// L'adaptateur lit le coéquipier par le porteur du joueur par défaut ; sans joueur par défaut
// câblé, la capacité est absente (le service garde alors son comportement d'avant).
func TestSquadV2LoaderAdapter_LoadSharedFor(t *testing.T) {
	pdb := newTestPlayerDB(t)
	seedCoequipierSansBase(t, pdb)
	a := NewSquadV2LoaderAdapter(func(context.Context, string, string) (*PlayerDB, error) { return pdb, nil })

	if _, err := a.LoadSharedFor(context.Background(), "halo_infinite", mateXUID, mateGT, port.PlayerMatchFilters{}); !errors.Is(err, games.ErrCapabilityNotSupported) {
		t.Fatalf("sans joueur par défaut : ErrCapabilityNotSupported attendue, got %v", err)
	}
	a.SetDefaultGamertag(pTestGamertag)
	rows, err := a.LoadSharedFor(context.Background(), "halo_infinite", mateXUID, mateGT, port.PlayerMatchFilters{})
	if err != nil || len(rows) != 2 || rows[0].Self.Identity.XUID != mateXUID {
		t.Errorf("2 lignes du coéquipier attendues, got %d (%v)", len(rows), err)
	}
}
