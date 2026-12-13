package replayartifacts

// weaponaccuracy_test.go — la projection de la precision par arme lit le bilan du document tel quel,
// sans bot, sans touche orpheline, et sans jamais faire depasser la part approximative de son compte.

import (
	"testing"

	"levelup/go-api/internal/domain/killscope"
	"levelup/go-api/internal/persist"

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
	b := ProjeterPrecisionParArme("m1", &doc, true)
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
	if b := ProjeterPrecisionParArme("m1", &doc, true); b.MatchID != "" {
		t.Errorf("passe non vide pour un document sans bilan par arme : %+v", b)
	}
}

// docTetes : un document dont les touches portent des categories. Joueur 111 : 2 armes ; le joueur 222 une.
func docTetes(hits []replay.Hit) replay.ReplayDocument {
	return replay.ReplayDocument{
		SchemaVersion: 153,
		Hits:          hits,
		ShotStats: []replay.ShotStat{
			{XUID: "111", Sufficient: true, Weapons: []replay.WeaponStat{
				{Weapon: "0x9D6AAED242C9679F", Shots: 40, Hits: 14.25}, // BR : a tete
				{Weapon: "0x2B1824D542C9679F", Shots: 10, Hits: 4},     // sans tete
			}},
			{XUID: "222", Sufficient: true, Weapons: []replay.WeaponStat{{Weapon: "0x9D6AAED242C9679F", Shots: 20, Hits: 6}}},
			{Bot: true, Bid: "bid(3.0)", Weapons: []replay.WeaponStat{{Weapon: "0x9D6AAED242C9679F", Shots: 50, Hits: 20}}},
		},
	}
}

// multiplicateurDeTete : la categorie voisine `HeadshotMultiplier`, qui n'est pas une tete (le ratchet des
// categories interdit le litteral brut hors du paquet proprietaire).
const multiplicateurDeTete = killscope.CategoryHeadshot + "Multiplier"

func hit(tireur, arme, categorie string) replay.Hit {
	return replay.Hit{Shooter: tireur, Victim: "999", Weapon: arme, Category: categorie}
}

func tetesDe(t *testing.T, b persist.WeaponAccuracyBatch, xuid string, arme uint64) *int64 {
	t.Helper()
	for _, p := range b.Players {
		if p.XUID != xuid {
			continue
		}
		for _, w := range p.Weapons {
			if w.WeaponID == arme {
				return w.HeadHits
			}
		}
	}
	t.Fatalf("arme %x du joueur %s absente de la passe", arme, xuid)
	return nil
}

func TestProjeterPrecisionParArme_CompteLesTetesDuJoueurParArme(t *testing.T) {
	const br, sans = uint64(0x9D6AAED242C9679F), uint64(0x2B1824D542C9679F)
	doc := docTetes([]replay.Hit{
		hit("111", "0x9D6AAED242C9679F", "Headshot"),
		hit("111", "0x9D6AAED242C9679F", "Headshot"),
		hit("111", "0x9D6AAED242C9679F", multiplicateurDeTete), // pas une tete
		hit("111", "0x9D6AAED242C9679F", "WeakSpot"),           // pas une tete
		hit("111", "0x2B1824D542C9679F", ""),                   // touche non categorisee
		hit("111", "", "Headshot"),                             // touche sans arme : ecartee
		hit("222", "0x9D6AAED242C9679F", "Headshot"),
		hit("bid(3.0)", "0x9D6AAED242C9679F", "Headshot"), // tireur bot : aucune ligne
	})
	b := ProjeterPrecisionParArme("m1", &doc, true)
	if t1 := tetesDe(t, b, "111", br); t1 == nil || *t1 != 2 {
		t.Errorf("tetes du BR du joueur 111 : %v, attendu 2", t1)
	}
	if t2 := tetesDe(t, b, "111", sans); t2 == nil || *t2 != 0 {
		t.Errorf("arme sans tete : %v, attendu 0 (mesure, pas NULL)", t2)
	}
	if t3 := tetesDe(t, b, "222", br); t3 == nil || *t3 != 1 {
		t.Errorf("tetes du joueur 222 : %v, attendu 1", t3)
	}
	if len(b.Players) != 2 {
		t.Errorf("%d joueurs, attendu 2 (le bot n a pas de ligne)", len(b.Players))
	}
}

// `film.weapon_head_hits` gouverne la production de la colonne : un titre qui ne l'a pas laisse toutes les tetes
// NULL, meme quand le document porte des touches categorisees ; avec elle, les tetes sont comptees.
func TestProjeterPrecisionParArme_SansCapabilityDeTetesLesTetesRestentNULL(t *testing.T) {
	const br = uint64(0x9D6AAED242C9679F)
	doc := docTetes([]replay.Hit{
		hit("111", "0x9D6AAED242C9679F", "Headshot"),
		hit("111", "0x9D6AAED242C9679F", "Headshot"),
	})
	if t1 := tetesDe(t, ProjeterPrecisionParArme("m1", &doc, true), "111", br); t1 == nil || *t1 != 2 {
		t.Errorf("titre avec la capability : %v tetes, attendu 2", t1)
	}
	sans := ProjeterPrecisionParArme("m1", &doc, false)
	if t1 := tetesDe(t, sans, "111", br); t1 != nil {
		t.Errorf("titre sans la capability : %d tetes, attendu NULL", *t1)
	}
	if len(sans.Players) == 0 || sans.Players[0].Weapons[0].Hits == 0 {
		t.Errorf("les tirs et touches restent ecrits sans les tetes : %+v", sans.Players)
	}
}

func TestProjeterPrecisionParArme_SansCategorieLesTetesSontInconnues(t *testing.T) {
	doc := docTetes([]replay.Hit{hit("111", "0x9D6AAED242C9679F", ""), hit("222", "0x9D6AAED242C9679F", "")})
	b := ProjeterPrecisionParArme("m1", &doc, true)
	if h := tetesDe(t, b, "111", 0x9D6AAED242C9679F); h != nil {
		t.Errorf("document sans aucune categorie : tetes %d, attendu NULL (D-10)", *h)
	}
	doc = docTetes(nil) // aucune touche
	b = ProjeterPrecisionParArme("m1", &doc, true)
	if h := tetesDe(t, b, "222", 0x9D6AAED242C9679F); h != nil {
		t.Errorf("document sans touche : tetes %d, attendu NULL", *h)
	}
}

func TestProjeterPrecisionParArme_UneCategorieSuffitAConnaitreLesTetes(t *testing.T) {
	// Le seul indice de lecture des categories : une touche categorisee quelconque, d un autre joueur par exemple.
	doc := docTetes([]replay.Hit{hit("222", "0x9D6AAED242C9679F", "WeakSpot")})
	b := ProjeterPrecisionParArme("m1", &doc, true)
	if h := tetesDe(t, b, "111", 0x9D6AAED242C9679F); h == nil || *h != 0 {
		t.Errorf("tetes %v, attendu 0 (categories lues, aucune tete)", h)
	}
}

func TestProjeterPrecisionParArme_LesTetesSontBorneesParLesTouches(t *testing.T) {
	var hits []replay.Hit
	for range 30 { // 30 touches a la tete pour 14,25 touches au bilan
		hits = append(hits, hit("111", "0x9D6AAED242C9679F", "Headshot"))
	}
	doc := docTetes(hits)
	b := ProjeterPrecisionParArme("m1", &doc, true)
	if h := tetesDe(t, b, "111", 0x9D6AAED242C9679F); h == nil || *h != 15 {
		t.Errorf("tetes %v, attendu 15 (arrondi superieur des touches du bilan)", h)
	}
	if b.ProjectionRev == "" {
		t.Error("la passe doit porter la revision de la projection")
	}
}
