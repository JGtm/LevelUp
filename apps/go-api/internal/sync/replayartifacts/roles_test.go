package replayartifacts

// roles_test.go — LA PROJECTION DES RÔLES, sans base : du document rangé et du tableau final à la
// passe que le persister accepte.

import (
	"testing"

	"levelup/go-api/internal/analysis/roletimeline"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/persist"

	"github.com/JGtm/halo-infinite-film-decoder/replay"
)

func rlCourbe(points ...int) replay.ScoreSeries {
	s := replay.ScoreSeries{}
	for i := 0; i+1 < len(points); i += 2 {
		s.Total = append(s.Total, replay.ScoreTick{T: points[i], V: points[i+1]})
	}
	return s
}

// rlDocument : le film de la Mainmise (600 s, partie jouée de l'image 150 à l'image 5950), où le
// joueur a mène au début et le joueur b à la fin.
func rlDocument() *replay.ReplayDocument {
	doc := lsDocument()
	doc.ScoreTimeline.Players = []replay.PlayerScore{
		{XUID: "a", Kills: rlCourbe(200, 1, 300, 2, 3000, 3), Deaths: rlCourbe(2100, 2, 4100, 5)},
		{XUID: "b", Kills: rlCourbe(2000, 3, 4000, 6), Deaths: rlCourbe(400, 1)},
	}
	return doc
}

// rlMatch : le tableau final (b MVP, a LVP) et la fenêtre du registre.
func rlMatch() MatchRoles {
	return MatchRoles{Ident: lsIdentite(), Tableau: []domain.ScoreboardRaw{
		{XUID: "a", Kills: 3, Deaths: 5},
		{XUID: "b", Kills: 6, Deaths: 1},
	}}
}

func TestProjeterRoles_Nominal(t *testing.T) {
	b := ProjeterRoles("m1", rlDocument(), rlMatch())
	if err := persist.ValidateRoleTimelineBatch(b); err != nil {
		t.Fatalf("passe refusée par le persister : %v", err)
	}
	if !b.Measured || b.MeasuredMS != 580_000 || len(b.Slices) != 20 || b.CalcRev != roletimeline.Rev ||
		b.SliceMS != roletimeline.SliceMS || b.DocSchema != replay.SchemaVersion {
		t.Fatalf("passe = mesurée %v, %d ms, %d tranches, révision %d, largeur %d, schéma %d",
			b.Measured, b.MeasuredMS, len(b.Slices), b.CalcRev, b.SliceMS, b.DocSchema)
	}
	if s := b.Slices[0]; s.MVPXUID != "a" || s.LVPXUID != "b" {
		t.Errorf("tranche 0 : MVP %q LVP %q, attendu a et b (a mène à l'image 450)", s.MVPXUID, s.LVPXUID)
	}
	if s := b.Slices[19]; s.MVPXUID != "b" || s.LVPXUID != "a" || s.EndMS != 580_000 {
		t.Errorf("dernière tranche : %+v, attendu le badge (b MVP, a LVP) jusqu'à 580 000 ms", s)
	}
}

func TestProjeterRoles_Refus(t *testing.T) {
	sansCourbes := rlDocument()
	sansCourbes.ScoreTimeline.Players = nil
	tronque := rlDocument()
	tronque.Coverage.Score.Truncated = true
	cas := []struct {
		nom    string
		doc    *replay.ReplayDocument
		match  MatchRoles
		raison roletimeline.Reason
	}{
		{"document absent", nil, rlMatch(), roletimeline.ReasonScoreMissing},
		{"sans courbe de joueur", sansCourbes, rlMatch(), roletimeline.ReasonScoreMissing},
		{"score tronqué", tronque, rlMatch(), roletimeline.ReasonScoreTruncated},
		{"humain sans courbe", rlDocument(), MatchRoles{Ident: lsIdentite(), Tableau: append(rlMatch().Tableau,
			domain.ScoreboardRaw{XUID: "c"})}, roletimeline.ReasonPlayersUnnamed},
		{"un seul joueur", rlDocument(), MatchRoles{Ident: lsIdentite(), Tableau: rlMatch().Tableau[:1]},
			roletimeline.ReasonTooFewPlayers},
		{"durée inconnue", rlDocument(), MatchRoles{Tableau: rlMatch().Tableau}, roletimeline.ReasonDurationUnknown},
	}
	for _, c := range cas {
		b := ProjeterRoles("m1", c.doc, c.match)
		if b.Measured || b.Reason != string(c.raison) || b.MatchID != "m1" {
			t.Errorf("%s : mesurée %v raison %q, attendu le refus %q", c.nom, b.Measured, b.Reason, c.raison)
		}
		if err := persist.ValidateRoleTimelineBatch(b); err != nil {
			t.Errorf("%s : refus non persistable : %v", c.nom, err)
		}
	}
}

// Dégâts, touches et tirs vont au bon joueur ; un tir se rend au joueur dont la vie tient le slot.
func TestSourcesEstimees(t *testing.T) {
	doc := rlDocument()
	doc.Damage = []replay.Damage{{T: 10, Attacker: "a", Victim: "b", Shield: 50, Body: 25}}
	doc.Hits = []replay.Hit{{T: 10, Shooter: "a", Victim: "b"}}
	doc.Tracks = []replay.Track{{Slot: 7, XUID: "b", StartFrame: 500}, {Slot: 7, XUID: "a", StartFrame: 0}}
	doc.Shots = []replay.Shot{{T: 100, Slot: 7}, {T: 600, Slot: 7}, {T: 50, Slot: 9}}
	s := sourcesEstimees(doc)
	a, b := s["a"], s["b"]
	if len(a.DamageDealt) != 1 || a.DamageDealt[0].Amount != 75 || len(b.DamageTaken) != 1 || len(a.DamageTaken) != 0 {
		t.Errorf("dégâts : a=%+v b=%+v", a, b)
	}
	if len(a.ShotsHit) != 1 || len(a.ShotsFired) != 1 || a.ShotsFired[0].Frame != 100 ||
		len(b.ShotsFired) != 1 || b.ShotsFired[0].Frame != 600 {
		t.Errorf("tirs : a=%+v b=%+v (le slot 9 sans vie n'est à personne)", a, b)
	}
}

// Les éliminations parfaites se lisent par le nom de la médaille ; les manches d'un compteur de
// série entrent toutes.
func TestEntreeDesRoles_MedaillesEtSeries(t *testing.T) {
	doc := rlDocument()
	doc.Medals = []replay.Medal{{T: 300, XUID: "a", Name: medailleParfaite}, {T: 310, XUID: "a", Name: "Double Kill"}}
	doc.ScoreTimeline.Players[0].Stats = map[string]replay.ScoreSeries{statPlusLongueSerie: {Rounds: []replay.ScoreRound{
		{Round: 0, Points: []replay.ScoreTick{{T: 300, V: 2}}}, {Round: 1, Points: []replay.ScoreTick{{T: 3000, V: 1}}},
	}}}
	in := EntreeDesRoles(doc, rlMatch())
	a := in.Players[0]
	if len(a.PerfectKills) != 1 || a.PerfectKills[0] != 300 || len(a.MaxSpree) != 2 || !a.SpreeKnown || !a.Named {
		t.Errorf("joueur a : %+v", a)
	}
}
