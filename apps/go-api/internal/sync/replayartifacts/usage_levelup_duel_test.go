package replayartifacts

// usage_levelup_duel_test.go — la jointure des deux mesures de duel (bouclier au début d'un duel perdu, part des
// frags isolés) aux lignes du résumé : ce qui est mesuré, ce qui reste NULL.

import (
	"math"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/replay"
)

func nombre(p *float64) float64 {
	if p == nil {
		return -1
	}
	return *p
}

// docDuel : V (équipe 0) perd un duel contre K (équipe 1) à l'image 11 en ayant eu une remontée à 0,5 avant la
// chute ; M, coéquipier de K, est loin ; K tue V à 1,1 s du début du film.
func docDuel(bouclier bool) *replay.ReplayDocument {
	origin := int64(0)
	var mesures []replay.Point
	if bouclier {
		mesures = []replay.Point{{T: 5, Sh: sh(0.3)}, {T: 8, Sh: sh(0.5)}, {T: 9, Sh: sh(0.4)}, {T: 10, Sh: sh(0)}}
	} else {
		mesures = []replay.Point{{T: 5}, {T: 10}}
	}
	return &replay.ReplayDocument{
		OriginMs: &origin, FrameIntervalMS: 100,
		Tracks: []replay.Track{
			{XUID: "V", StartFrame: 1, EndFrame: 11, Points: mesures},
			{XUID: "K", StartFrame: 1, EndFrame: 100, Points: []replay.Point{{T: 10, X: 0, Y: 0}}},
			{XUID: "M", StartFrame: 1, EndFrame: 100, Points: []replay.Point{{T: 10, X: 500, Y: 0}}},
		},
	}
}

func entreesDuel(rayon float64) EntreesMesuresUsage {
	return EntreesMesuresUsage{
		Frags:   replay.ShieldlessKillsInput{Read: true, Kills: []replay.ShieldlessKillRef{{Killer: "K", Victim: "V", TimeMS: 1100}}},
		Equipes: map[string]int{"V": 0, "K": 1, "M": 1}, RayonRadarM: rayon, RayonLu: true,
	}
}

func TestAttacherMesuresLevelUp_DuelBouclierEtFragsIsoles(t *testing.T) {
	s := &replay.UsageSummary{Players: []replay.UsagePlayerSummary{{XUID: "V"}, {XUID: "K"}, {XUID: "M"}}}
	lu := AttacherMesuresLevelUp(s, docDuel(true), entreesDuel(18))
	if v := nombre(lu.Players["V"].LostDuelShield); math.Abs(v-0.5) > 1e-6 {
		t.Errorf("bouclier de V au début de son duel perdu = %v, attendu 0,5", v)
	}
	if lu.Players["K"].LostDuelShield != nil {
		t.Errorf("K n'a perdu aucun duel : NULL, jamais zéro")
	}
	if v := nombre(lu.Players["K"].IsolatedKillShare); v != 1 {
		t.Errorf("K a tué sans coéquipier à portée (M à 500 unités) : part isolée = %v, attendu 1", v)
	}
	if lu.Players["V"].IsolatedKillShare != nil {
		t.Errorf("V n'a aucun frag : NULL")
	}
}

func TestAttacherMesuresLevelUp_DuelNonMesure(t *testing.T) {
	s := func() *replay.UsageSummary {
		return &replay.UsageSummary{Players: []replay.UsagePlayerSummary{{XUID: "V"}, {XUID: "K"}}}
	}
	// Aucune mesure de bouclier dans le document : le bouclier du duel n'est pas mesuré ; les frags isolés le sont.
	lu := AttacherMesuresLevelUp(s(), docDuel(false), entreesDuel(18))
	if lu.Players["V"].LostDuelShield != nil {
		t.Errorf("sans mesure Sh dans le document, le bouclier du duel est NULL")
	}
	if lu.Players["K"].IsolatedKillShare == nil {
		t.Errorf("les frags isolés ne dépendent pas du bouclier")
	}
	// Variante sans portée de radar : les frags isolés ne sont pas mesurés.
	lu = AttacherMesuresLevelUp(s(), docDuel(true), entreesDuel(0))
	if lu.Players["K"].IsolatedKillShare != nil {
		t.Errorf("sans portée de radar, la part des frags isolés est NULL")
	}
	if lu.Players["V"].LostDuelShield == nil {
		t.Errorf("le bouclier du duel ne dépend pas du radar")
	}
	// Une piste sans xuid : les coéquipiers peuvent manquer, les frags isolés ne sont pas mesurés.
	doc := docDuel(true)
	doc.Tracks = append(doc.Tracks, replay.Track{Points: []replay.Point{{T: 10}}})
	lu = AttacherMesuresLevelUp(s(), doc, entreesDuel(18))
	if lu.Players["K"].IsolatedKillShare != nil {
		t.Errorf("une vie non nommée : la part des frags isolés est NULL")
	}
}
