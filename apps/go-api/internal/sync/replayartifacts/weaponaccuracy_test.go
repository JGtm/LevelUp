package replayartifacts

// weaponaccuracy_test.go — la projection de la precision par arme lit le bilan du document tel quel,
// sans bot, sans touche orpheline, et sans jamais faire depasser la part approximative de son compte.

import (
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/replay"
)

func docPrecision() replay.ReplayDocument {
	return replay.ReplayDocument{
		SchemaVersion: 130,
		MatchID:       "00000000",
		ShotStats: []replay.ShotStat{
			{XUID: "111", Sufficient: true, Weapons: []replay.WeaponStat{
				{Weapon: "0x9D6AAED242C9679F", Shots: 33, Hits: 14.25, ShotsApprox: 3, HitsApprox: 2.5},
				{Weapon: "0x2B1824D542C9679F", Shots: 10, Hits: 4, ShotsApprox: 12, HitsApprox: 4.01},
				{Shots: 0, Hits: 5}, // touches sans arme : ecartees
				{Weapon: "0x0000000000000001", Shots: 4, Hits: 1}, // sentinelle : ecartee
				{Weapon: "0x1111111111111111", Shots: 0, Hits: 0}, // ni tir ni touche : ecartee
				{Weapon: "pas-un-identifiant", Shots: 9, Hits: 9}, // illisible : ecartee
			}},
			{XUID: "222", Sufficient: false, Weapons: []replay.WeaponStat{{Weapon: "0x2B1824D542C9679F", Shots: 5, Hits: 1}}},
			{XUID: "", Bot: true, Bid: "bid(3.0)", Weapons: []replay.WeaponStat{{Weapon: "0x2B1824D542C9679F", Shots: 50, Hits: 20}}},
			{XUID: "333", Sufficient: true}, // aucun bilan par arme : pas de ligne
		},
	}
}

func TestProjeterPrecisionParArme_LitLeBilanSansBotNiOrphelin(t *testing.T) {
	doc := docPrecision()
	b := ProjeterPrecisionParArme("m1", &doc)
	if b.MatchID != "m1" || b.DocSchema != 130 {
		t.Fatalf("en-tete de passe : %+v", b)
	}
	if len(b.Players) != 2 {
		t.Fatalf("%d joueurs, attendu 2 (le bot et le joueur sans bilan n'ont pas de ligne) : %+v", len(b.Players), b.Players)
	}
	p := b.Players[0]
	if p.XUID != "111" || !p.Sufficient || len(p.Weapons) != 2 {
		t.Fatalf("joueur 111 : %+v", p)
	}
	w := p.Weapons[0]
	if w.WeaponID != 0x9D6AAED242C9679F || w.Shots != 33 || w.Hits != 14.25 || w.ShotsApprox != 3 || w.HitsApprox != 2.5 {
		t.Errorf("arme a bit de poids fort : %+v", w)
	}
	w = p.Weapons[1]
	if w.ShotsApprox != 10 || w.HitsApprox != 4 {
		t.Errorf("la part approximative depasse son compte : %+v", w)
	}
	if b.Players[1].XUID != "222" || b.Players[1].Sufficient {
		t.Errorf("le joueur insuffisant doit etre range avec son verdict : %+v", b.Players[1])
	}
}

func TestProjeterPrecisionParArme_UnDocumentSansBilanRendUnePasseVide(t *testing.T) {
	doc := replay.ReplayDocument{SchemaVersion: 120, ShotStats: []replay.ShotStat{{XUID: "111", Sufficient: true}}}
	if b := ProjeterPrecisionParArme("m1", &doc); b.MatchID != "" {
		t.Errorf("passe non vide pour un document sans bilan par arme : %+v", b)
	}
}
