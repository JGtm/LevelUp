// Package handlers — projections_test.go : BuildExplorerRowFromMatchHistory.
//
// V72-32 : vérifie que le signal de placement (PlacementDone/PlacementTotal),
// déjà utilisé par la colonne "Rang" de l'Explorer, traverse bien la
// projection MatchHistoryRow → ExplorerMatchesRow AUX CÔTÉS d'un PerfScore et
// d'un RatingType nuls — c'est ce triplet (placement présent + note absente)
// que consomme ExplorerMatchesTable.placement.tsx (front) pour afficher le
// badge « En placement » sur Perf/ΔPerf/Note à la place du "-".
package handlers

import (
	"testing"

	"levelup/go-api/internal/domain"
)

func intPtr(v int) *int { return &v }

func TestBuildExplorerRowFromMatchHistory_placementPropagatesWithNilScoreAndRating(t *testing.T) {
	item := domain.MatchHistoryRow{
		MatchID:                  "btb-1",
		PerformanceScoreRelative: nil, // en placement → pas encore de note relative
		PerfTier:                 0,
		SkillRatingType:          nil, // en placement → pas encore de LUSR/CSR
		PlacementDone:            intPtr(3),
		PlacementTotal:           intPtr(10),
	}
	row := BuildExplorerRowFromMatchHistory(item)

	if row.PerfScore != nil {
		t.Errorf("PerfScore want nil (en placement), got %v", *row.PerfScore)
	}
	if row.DeltaPerf != nil {
		t.Errorf("DeltaPerf want nil (dérivé de PerfScore nil), got %v", *row.DeltaPerf)
	}
	if row.RatingType != nil {
		t.Errorf("RatingType want nil (en placement), got %v", *row.RatingType)
	}
	if row.PlacementDone == nil || *row.PlacementDone != 3 {
		t.Errorf("PlacementDone want 3, got %v", row.PlacementDone)
	}
	if row.PlacementTotal == nil || *row.PlacementTotal != 10 {
		t.Errorf("PlacementTotal want 10, got %v", row.PlacementTotal)
	}
}

// TestBuildExplorerRowFromMatchHistory_perfPlacementPropagatesIndependently (V72-34)
// vérifie que le signal DÉDIÉ aux colonnes Perf/ΔPerf traverse la projection
// INDÉPENDAMMENT du placement de classement — cas JGtm : LUSR établi (rating_type
// non nul, PAS de placement_done) MAIS chaîne perf sous le seuil → perf_placement 8/10
// et perf_score nul. C'est ce couple que consomme hasPerfPlacementSignal côté front.
func TestBuildExplorerRowFromMatchHistory_perfPlacementPropagatesIndependently(t *testing.T) {
	item := domain.MatchHistoryRow{
		MatchID:                  "btb-jgtm",
		PerformanceScoreRelative: nil, // chaîne perf en calibration
		PerfTier:                 0,
		SkillRatingType:          strPtrHandlers("LUSR"), // Note établie
		SkillTierLabel:           strPtrHandlers("Or II"),
		PlacementDone:            nil, // pas en placement de CLASSEMENT
		PlacementTotal:           nil,
		PerfPlacementDone:        intPtr(8),
		PerfPlacementTotal:       intPtr(10),
	}
	row := BuildExplorerRowFromMatchHistory(item)

	if row.PerfScore != nil || row.DeltaPerf != nil {
		t.Errorf("PerfScore/DeltaPerf want nil (chaîne perf en calibration), got %v/%v", row.PerfScore, row.DeltaPerf)
	}
	if row.PerfPlacementDone == nil || *row.PerfPlacementDone != 8 {
		t.Errorf("PerfPlacementDone want 8, got %v", row.PerfPlacementDone)
	}
	if row.PerfPlacementTotal == nil || *row.PerfPlacementTotal != 10 {
		t.Errorf("PerfPlacementTotal want 10, got %v", row.PerfPlacementTotal)
	}
	// La colonne Note garde son propre signal : rating_type présent, placement absent.
	if row.RatingType == nil || *row.RatingType != "LUSR" {
		t.Errorf("RatingType want LUSR (Note inchangée), got %v", row.RatingType)
	}
	if row.PlacementDone != nil || row.PlacementTotal != nil {
		t.Errorf("placement de classement doit rester nil, got %v/%v", row.PlacementDone, row.PlacementTotal)
	}
}

func TestBuildExplorerRowFromMatchHistory_deltaPerfDerivedFromScoreMinus50(t *testing.T) {
	score := 73
	item := domain.MatchHistoryRow{
		MatchID:                  "rated-1",
		PerformanceScoreRelative: &score,
		PerfTier:                 2,
		SkillRatingType:          strPtrHandlers("LUSR"),
	}
	row := BuildExplorerRowFromMatchHistory(item)

	if row.PerfScore == nil || *row.PerfScore != 73 {
		t.Errorf("PerfScore want 73, got %v", row.PerfScore)
	}
	if row.DeltaPerf == nil || *row.DeltaPerf != 23 {
		t.Errorf("DeltaPerf want 23 (73-50), got %v", row.DeltaPerf)
	}
	if row.RatingType == nil || *row.RatingType != "LUSR" {
		t.Errorf("RatingType want LUSR, got %v", row.RatingType)
	}
	if row.PlacementDone != nil {
		t.Errorf("PlacementDone want nil (hors placement), got %v", *row.PlacementDone)
	}
}

func strPtrHandlers(s string) *string { return &s }

// TestBuildExplorerRowFromMatchHistory_badgeAndPersonalScore (V73-L2 2.4a/2.5) :
// la projection est le SEUL pont entre l'enrichissement et les lignes servies à
// l'Explorer, à la vue session, à la progression Timeseries et aux « matchs
// marquants » de la carrière — un champ oublié ici disparaît des 5 surfaces d'un
// coup, sans erreur de compilation.
func TestBuildExplorerRowFromMatchHistory_badgeAndPersonalScore(t *testing.T) {
	badge := "/static/ranks/halo_infinite/120px-HINF-CSR_Diamond4.png"
	score := 1450
	row := BuildExplorerRowFromMatchHistory(domain.MatchHistoryRow{
		MatchID:           "m1",
		SkillTierLabel:    strPtrHandlers("Diamant IV"),
		SkillRankImageURL: &badge,
		PersonalScore:     &score,
	})

	if row.SkillRankImageURL == nil || *row.SkillRankImageURL != badge {
		t.Errorf("SkillRankImageURL want %q, got %v", badge, row.SkillRankImageURL)
	}
	// Le libellé texte reste servi à côté : alt de l'image + repli quand elle manque.
	if row.SkillTierLabel == nil || *row.SkillTierLabel != "Diamant IV" {
		t.Errorf("SkillTierLabel want \"Diamant IV\", got %v", row.SkillTierLabel)
	}
	if row.PersonalScore == nil || *row.PersonalScore != 1450 {
		t.Errorf("PersonalScore want 1450, got %v", row.PersonalScore)
	}

	// Titre/match sans badge ni score : nil des deux côtés (dégradation propre).
	bare := BuildExplorerRowFromMatchHistory(domain.MatchHistoryRow{MatchID: "m2"})
	if bare.SkillRankImageURL != nil || bare.PersonalScore != nil {
		t.Errorf("ligne nue = (%v, %v), want (nil, nil)", bare.SkillRankImageURL, bare.PersonalScore)
	}
}

// La vignette de la carte de la ligne d'historique est recopiée telle quelle sur la ligne de
// l'Explorateur (Explorateur, recherche par joueur, Progression, Carrière) ; absente, elle reste nil.
func TestBuildExplorerRowFromMatchHistory_mapThumbURLPropagates(t *testing.T) {
	thumb := "/api/v1/assets/maps/halo_infinite/map-1/thumb"
	row := BuildExplorerRowFromMatchHistory(domain.MatchHistoryRow{MatchID: "m1", MapThumbURL: &thumb})
	if row.MapThumbURL == nil || *row.MapThumbURL != thumb {
		t.Errorf("MapThumbURL = %v, want %q", row.MapThumbURL, thumb)
	}
	if got := BuildExplorerRowFromMatchHistory(domain.MatchHistoryRow{MatchID: "m2"}); got.MapThumbURL != nil {
		t.Errorf("sans vignette : MapThumbURL = %q, want nil", *got.MapThumbURL)
	}
}
