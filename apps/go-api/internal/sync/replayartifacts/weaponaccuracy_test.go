package replayartifacts

// weaponaccuracy_test.go — la projection de la precision par arme lit le bilan du document tel quel,
// sans bot, sans touche orpheline, et sans jamais faire depasser la part approximative de son compte.

import (
	"bytes"
	"context"
	"log/slog"
	"math"
	"strings"
	"testing"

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
	b := ProjeterPrecisionParArme(context.Background(), "m1", &doc, true)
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
	if b := ProjeterPrecisionParArme(context.Background(), "m1", &doc, true); b.MatchID != "" {
		t.Errorf("passe non vide pour un document sans bilan par arme : %+v", b)
	}
}

// docZones : un document au schema des zones. Joueur 111 : un BR a 14,25 touches ; une arme a explosif tout en
// « sans zone ». Joueur 222 : un BR. Un bot.
func docZones(schema int) replay.ReplayDocument {
	return replay.ReplayDocument{
		SchemaVersion: schema,
		ShotStats: []replay.ShotStat{
			{XUID: "111", Sufficient: true, Weapons: []replay.WeaponStat{
				{Weapon: "0x9D6AAED242C9679F", Shots: 40, Hits: 14.25,
					Zones:       map[string]float64{zoneTete: 5, zoneTorse: 4, zoneBassin: 1.25, zoneBrasGauche: 1, zoneBrasDroit: 0.5, zoneJambeGauche: 1, zoneJambeDroite: 0.5},
					ZoneUnknown: 1},
				{Weapon: "0x2B1824D542C9679F", Shots: 10, Hits: 4, ZoneUnknown: 4},
			}},
			{XUID: "222", Sufficient: true, Weapons: []replay.WeaponStat{{Weapon: "0x9D6AAED242C9679F", Shots: 20, Hits: 6,
				Zones: map[string]float64{zoneTete: 2, zoneTorse: 3}, ZoneUnknown: 1}}},
			{Bot: true, Bid: "bid(3.0)", Weapons: []replay.WeaponStat{{Weapon: "0x9D6AAED242C9679F", Shots: 50, Hits: 20,
				Zones: map[string]float64{zoneTete: 20}}}},
		},
	}
}

func zonesDe(t *testing.T, b persist.WeaponAccuracyBatch, xuid string, arme uint64) *persist.WeaponZones {
	t.Helper()
	for _, p := range b.Players {
		if p.XUID != xuid {
			continue
		}
		for _, w := range p.Weapons {
			if w.WeaponID == arme {
				return w.Zones
			}
		}
	}
	t.Fatalf("arme %x du joueur %s absente de la passe", arme, xuid)
	return nil
}

const (
	armeBR   = uint64(0x9D6AAED242C9679F)
	armeAvec = uint64(0x2B1824D542C9679F)
)

func TestProjeterPrecisionParArme_LitLesZonesDuBilan(t *testing.T) {
	doc := docZones(156)
	b := ProjeterPrecisionParArme(context.Background(), "m1", &doc, true)
	want := persist.WeaponZones{Head: 5, Chest: 4, Pelvis: 1.25, LeftArm: 1, RightArm: 0.5, LeftLeg: 1, RightLeg: 0.5, Unknown: 1}
	if z := zonesDe(t, b, "111", armeBR); z == nil || *z != want {
		t.Errorf("zones du BR du joueur 111 : %+v, attendu %+v", z, want)
	}
	// arme a 100 % sans zone dans un match a zones : mesure (Unknown = touches), pas NULL.
	if z := zonesDe(t, b, "111", armeAvec); z == nil || *z != (persist.WeaponZones{Unknown: 4}) {
		t.Errorf("arme tout en « sans zone » : %+v, attendu Unknown=4", z)
	}
	if z := zonesDe(t, b, "222", armeBR); z == nil || z.Head != 2 || z.Chest != 3 || z.Unknown != 1 {
		t.Errorf("zones du joueur 222 : %+v", z)
	}
	if len(b.Players) != 2 {
		t.Errorf("%d joueurs, attendu 2 (le bot n a pas de ligne)", len(b.Players))
	}
	for _, p := range b.Players {
		for _, w := range p.Weapons {
			if w.Zones.Sum()-w.Hits > persist.WeaponZonesTolerance || w.Hits-w.Zones.Sum() > persist.WeaponZonesTolerance {
				t.Errorf("somme des zones %v differente des touches %v", w.Zones.Sum(), w.Hits)
			}
		}
	}
}

func TestProjeterPrecisionParArme_SchemaAvantLesZonesLesLaisseInconnues(t *testing.T) {
	doc := docZones(155) // meme contenu, schema anterieur : aucune zone, jamais « tout sans zone »
	b := ProjeterPrecisionParArme(context.Background(), "m1", &doc, true)
	if b.MatchID == "" || len(b.Players) != 2 {
		t.Fatalf("les tirs et touches restent ecrits : %+v", b)
	}
	if z := zonesDe(t, b, "111", armeBR); z != nil {
		t.Errorf("schema 155 : zones %+v, attendu NULL", z)
	}
}

func TestProjeterPrecisionParArme_SansZoneNommeeLeMatchResteInconnu(t *testing.T) {
	doc := docZones(157)
	for i := range doc.ShotStats {
		for j := range doc.ShotStats[i].Weapons {
			w := &doc.ShotStats[i].Weapons[j]
			w.Zones = nil
			w.ZoneUnknown = w.Hits // film sans touche lue : tout « sans zone » au bilan
		}
	}
	b := ProjeterPrecisionParArme(context.Background(), "m1", &doc, true)
	if z := zonesDe(t, b, "111", armeBR); z != nil {
		t.Errorf("match sans aucune zone nommee : %+v, attendu NULL pour tout le match", z)
	}
	if z := zonesDe(t, b, "222", armeBR); z != nil {
		t.Errorf("joueur 222 : %+v, attendu NULL", z)
	}
}

func TestProjeterPrecisionParArme_UneArmeAZonesSuffitAuMatch(t *testing.T) {
	doc := docZones(156)
	// seul le joueur 222 a une zone nommee : le match est aux zones connues pour tous.
	doc.ShotStats[0].Weapons[0].Zones = nil
	doc.ShotStats[0].Weapons[0].ZoneUnknown = 14.25
	b := ProjeterPrecisionParArme(context.Background(), "m1", &doc, true)
	if z := zonesDe(t, b, "111", armeBR); z == nil || z.Unknown != 14.25 {
		t.Errorf("zones du joueur 111 : %+v, attendu 14,25 sans zone (mesure)", z)
	}
}

func TestProjeterPrecisionParArme_SansCapabilityLesZonesRestentNULL(t *testing.T) {
	doc := docZones(157)
	sans := ProjeterPrecisionParArme(context.Background(), "m1", &doc, false)
	if z := zonesDe(t, sans, "111", armeBR); z != nil {
		t.Errorf("titre sans la capability : zones %+v, attendu NULL", z)
	}
	if len(sans.Players) == 0 || sans.Players[0].Weapons[0].Hits == 0 {
		t.Errorf("les tirs et touches restent ecrits sans les zones : %+v", sans.Players)
	}
	if sans.ProjectionRev == "" {
		t.Error("la passe doit porter la revision de la projection")
	}
}

func TestProjeterPrecisionParArme_DeuxEntreesDeMemeArmeSeSommentZonesComprises(t *testing.T) {
	doc := replay.ReplayDocument{SchemaVersion: 156, ShotStats: []replay.ShotStat{{XUID: "111", Sufficient: true, Weapons: []replay.WeaponStat{
		{Weapon: "0x9D6AAED242C9679F", Shots: 10, Hits: 4, Zones: map[string]float64{zoneTete: 3, zoneTorse: 1}},
		{Weapon: "0x9D6AAED242C9679F", Shots: 5, Hits: 3, Zones: map[string]float64{zoneTete: 1, zoneJambeGauche: 1}, ZoneUnknown: 1},
	}}}}
	b := ProjeterPrecisionParArme(context.Background(), "m1", &doc, true)
	want := persist.WeaponZones{Head: 4, Chest: 1, LeftLeg: 1, Unknown: 1}
	if z := zonesDe(t, b, "111", armeBR); z == nil || *z != want {
		t.Errorf("zones sommees : %+v, attendu %+v", z, want)
	}
	if w := b.Players[0].Weapons[0]; w.Shots != 15 || w.Hits != 7 {
		t.Errorf("tirs et touches sommes : %+v", w)
	}
}

func TestProjeterPrecisionParArme_UneLigneIncoherenteAPerduSesZonesSeulement(t *testing.T) {
	doc := docZones(156)
	doc.ShotStats[1].Weapons[0].ZoneUnknown = 3 // 8 zones pour 6 touches
	var logs bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	defer slog.SetDefault(old)
	b := ProjeterPrecisionParArme(context.Background(), "m1", &doc, true)
	if z := zonesDe(t, b, "222", armeBR); z != nil {
		t.Errorf("ligne incoherente : zones %+v, attendu NULL", z)
	}
	if z := zonesDe(t, b, "111", armeBR); z == nil {
		t.Error("la ligne coherente garde ses zones")
	}
	if !strings.Contains(logs.String(), "somme des zones differente") {
		t.Errorf("avertissement attendu, journal : %q", logs.String())
	}
}

func TestProjeterPrecisionParArme_UnNomDeZoneInconnuVaDansSansZone(t *testing.T) {
	doc := replay.ReplayDocument{SchemaVersion: 156, ShotStats: []replay.ShotStat{{XUID: "111", Sufficient: true, Weapons: []replay.WeaponStat{
		{Weapon: "0x9D6AAED242C9679F", Shots: 10, Hits: 5, Zones: map[string]float64{zoneTete: 3, "tail": 2}},
	}}}}
	var logs bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	defer slog.SetDefault(old)
	b := ProjeterPrecisionParArme(context.Background(), "m1", &doc, true)
	if z := zonesDe(t, b, "111", armeBR); z == nil || z.Head != 3 || z.Unknown != 2 {
		t.Errorf("zones : %+v, attendu tete 3 et sans zone 2", z)
	}
	if !strings.Contains(logs.String(), "tail") {
		t.Errorf("le nom de zone inconnu doit etre journalise : %q", logs.String())
	}
}

func TestProjeterPrecisionParArme_LaProjectionNeLitPlusLesTouchesNiLaCategorie(t *testing.T) {
	// Une ancienne colonne de tete ne peut plus naitre : le type persiste n a plus de champ HeadHits (compilation) ;
	// la passe est la meme avec ou sans `hits[]` dans le document.
	doc := docZones(156)
	doc.Hits = []replay.Hit{{Shooter: "111", Victim: "9", Weapon: "0x9D6AAED242C9679F", Category: "Headshot"}}
	avec := ProjeterPrecisionParArme(context.Background(), "m1", &doc, true)
	doc.Hits = nil
	sans := ProjeterPrecisionParArme(context.Background(), "m1", &doc, true)
	if zonesDe(t, avec, "111", armeBR).Head != zonesDe(t, sans, "111", armeBR).Head {
		t.Error("la zone tete ne depend que du bilan")
	}
}

// Chaque entree est coherente au centieme pres de ses termes (somme 1,03 pour 1 touche) ; trois entrees de meme arme
// cumulent 0,09 d'ecart, au-dela de la tolerance d'UNE ligne : la ligne sommee garde pourtant ses zones, dont la
// somme rejoint les touches.
func TestProjeterPrecisionParArme_ArrondisDeEntreesSommeesNeFontPasPerdreLesZones(t *testing.T) {
	entree := replay.WeaponStat{Weapon: "0x9D6AAED242C9679F", Shots: 2, Hits: 1,
		Zones: map[string]float64{zoneTete: 0.34, zoneTorse: 0.34}, ZoneUnknown: 0.35}
	doc := replay.ReplayDocument{SchemaVersion: 156, ShotStats: []replay.ShotStat{{XUID: "111", Sufficient: true,
		Weapons: []replay.WeaponStat{entree, entree, entree}}}}
	b := ProjeterPrecisionParArme(context.Background(), "m1", &doc, true)
	z := zonesDe(t, b, "111", armeBR)
	if z == nil {
		t.Fatal("les zones des entrees sommees ont ete perdues par l'ecart d'arrondi cumule")
	}
	if got := z.Sum(); math.Abs(got-3) > 1e-9 {
		t.Errorf("somme des zones %v, attendu les 3 touches", got)
	}
	if z.Head <= 0 || z.Head >= 1.03 {
		t.Errorf("tete %v : proportions conservees attendues (environ 1,0)", z.Head)
	}
}
