package weaponprecision

import (
	"encoding/json"
	"strings"
	"testing"

	"levelup/go-api/internal/domain"
)

func TestBuildBlock_CasMaquetteBR75(t *testing.T) {
	in := infinite(scope("m1"),
		[]domain.WeaponPrecisionRow{row("m1", br75, 212, 91, i64(26)), row("m1", needler, 40, 20, i64(0))},
		[]domain.MatchShotCounter{counter("m1", 300, 130)})
	blk := BuildBlock(in, 0)
	if blk.Detail != domain.PrecisionDetailAvailable || !blk.HeadCapable || blk.MatchCount != 1 {
		t.Fatalf("bloc inattendu : %+v", blk)
	}
	if len(blk.Weapons) != 2 || blk.Weapons[0].WeaponID != br75 {
		t.Fatalf("armes : %+v", blk.Weapons)
	}
	l := blk.Weapons[0]
	near(t, "précision BR75", l.Accuracy, 91.0/212.0)
	if got := int(l.Accuracy*1000 + 0.5); got != 429 {
		t.Errorf("précision arrondie = %d, attendu 429 (42,9 %%)", got)
	}
	if l.Head.State != domain.PrecisionHeadKnown || l.Head.HeadHits != 26 || *l.Head.Share < 0.285 || *l.Head.Share > 0.286 {
		t.Errorf("tête BR75 : %+v", l.Head)
	}
	if got := int(*l.Head.Share*100 + 0.5); got != 29 {
		t.Errorf("part des têtes = %d %%, attendu 29", got)
	}
	// « Toutes armes » : compteur du jeu, jamais approximative ; dénominateur = touches des armes à tête.
	near(t, "précision totale", blk.Total.Accuracy, 130.0/300.0)
	if blk.Total.Shots != 300 || blk.Total.Approximate {
		t.Errorf("total : %+v", blk.Total)
	}
	near(t, "part totale", *blk.Total.Head.Share, 26.0/91.0)
	near(t, "part de barre", *blk.Total.Head.BarShare, 26.0/111.0)
}

func TestBuildBlock_Fiesta(t *testing.T) {
	r := row("m1", br75, 100, 40, i64(4))
	r.Approx = true
	in := infinite(scope("m1"), []domain.WeaponPrecisionRow{r}, []domain.MatchShotCounter{counter("m1", 120, 50)})
	blk := BuildBlock(in, 0)
	if !blk.Weapons[0].Approximate {
		t.Error("l'arme approximative doit l'être")
	}
	if blk.Total.Approximate {
		t.Error("le total tiré du compteur n'est jamais approximatif")
	}
	// Sans compteur : somme des armes du match, approximative.
	in.Counters = nil
	blk = BuildBlock(in, 0)
	if !blk.Total.Approximate || blk.Total.Shots != 100 {
		t.Errorf("repli sur les armes : %+v", blk.Total)
	}
}

func TestBuildBlock_FilmIncompletEtAbsent(t *testing.T) {
	bad := row("m1", br75, 100, 40, nil)
	bad.Sufficient = false
	in := infinite(scope("m1"), []domain.WeaponPrecisionRow{bad}, []domain.MatchShotCounter{counter("m1", 120, 50)})
	blk := BuildBlock(in, 0)
	if blk.Detail != domain.PrecisionDetailIncomplete || len(blk.Weapons) != 0 {
		t.Errorf("incomplet : %+v", blk)
	}
	if blk.Total.Head.State != domain.PrecisionHeadUnknown || blk.Weapons == nil {
		t.Errorf("têtes inconnues, liste non nulle : %+v", blk.Total.Head)
	}
	if len(blk.IncompleteMatches) != 1 || blk.IncompleteMatches[0].MapLabel != "Map m1" {
		t.Errorf("matchs incomplets : %+v", blk.IncompleteMatches)
	}
	near(t, "précision du compteur", blk.Total.Accuracy, 50.0/120.0)

	in.Rows = nil
	if d := BuildBlock(in, 0).Detail; d != domain.PrecisionDetailUnread {
		t.Errorf("film absent : %v", d)
	}
}

func TestBuildBlock_SessionMelangeFilmComplet(t *testing.T) {
	in := infinite(scope("m1", "m2", "m3"),
		[]domain.WeaponPrecisionRow{row("m1", br75, 100, 50, i64(10)), row("m2", br75, 100, 50, nil)},
		[]domain.MatchShotCounter{counter("m1", 100, 50), counter("m2", 100, 50), counter("m3", 100, 50)})
	in.Rows[1].Sufficient = false
	blk := BuildBlock(in, 0)
	if blk.Detail != domain.PrecisionDetailAvailable || blk.MatchCount != 3 || len(blk.IncompleteMatches) != 2 {
		t.Errorf("session : %+v", blk)
	}
	// Têtes sur le seul match connu : 10 / 50.
	near(t, "part", *blk.Total.Head.Share, 0.2)
	if blk.Total.Shots != 300 {
		t.Errorf("tirs du compteur sur les trois matchs : %d", blk.Total.Shots)
	}
}

func TestBuildBlock_ArmeSansTete(t *testing.T) {
	in := infinite(scope("m1"), []domain.WeaponPrecisionRow{row("m1", needler, 60, 30, i64(0))}, nil)
	blk := BuildBlock(in, 0)
	l := blk.Weapons[0]
	if l.Head.State != domain.PrecisionHeadNone || l.Head.Share != nil {
		t.Errorf("arme sans tête : %+v", l.Head)
	}
	if blk.Total.Head.State != domain.PrecisionHeadNone {
		t.Errorf("total sans touche d'arme à tête : %+v", blk.Total.Head)
	}
}

func TestBuildBlock_Halo5(t *testing.T) {
	in := infinite(scope("m1"), []domain.WeaponPrecisionRow{row("m1", br75, 100, 40, nil)}, []domain.MatchShotCounter{counter("m1", 100, 40)})
	in.HeadsAvailable = false
	blk := BuildBlock(in, 0)
	if blk.HeadCapable || blk.Total.Head.State != domain.PrecisionHeadUnavailable ||
		blk.Weapons[0].Head.State != domain.PrecisionHeadUnavailable || blk.IncompleteMatches != nil {
		t.Errorf("Halo 5 : %+v", blk)
	}
	if blk.Weapons[0].Head.Share != nil || blk.Total.Head.BarShare != nil {
		t.Error("aucune part de tête sous Halo 5")
	}
}

func TestBuildBlock_ToucheFractionnaireEtPlafond(t *testing.T) {
	in := infinite(scope("m1", "m2"),
		[]domain.WeaponPrecisionRow{
			row("m1", br75, 50, 10.25, i64(2)), row("m2", br75, 50, 20.5, i64(3)),
			row("m1", needler, 10, 14, i64(0)), // touches > tirs : plafonnées, approximative
		}, nil)
	blk := BuildBlock(in, 0)
	near(t, "touches BR75", blk.Weapons[0].Hits, 30.75)
	if blk.Weapons[0].Approximate {
		t.Error("BR75 non plafonnée")
	}
	n := blk.Weapons[1]
	near(t, "touches plafonnées", n.Hits, 10)
	if !n.Approximate || n.Accuracy != 1 {
		t.Errorf("plafond : %+v", n)
	}
}

func TestBuildBlock_TetesBorneesParLesTouches(t *testing.T) {
	in := infinite(scope("m1"), []domain.WeaponPrecisionRow{row("m1", br75, 10, 4, i64(9))}, nil)
	h := BuildBlock(in, 0).Weapons[0].Head
	near(t, "part bornée", *h.Share, 1)
	if h.HeadHits != 4 {
		t.Errorf("têtes bornées : %d", h.HeadHits)
	}
}

func TestBuildBlock_SeuilDeTirsEtLimite(t *testing.T) {
	in := infinite(scope("m1"), []domain.WeaponPrecisionRow{
		row("m1", br75, 100, 40, i64(4)), row("m1", needler, 50, 10, i64(0)),
		row("m1", "0xFEW", 4, 2, i64(0)),
	}, nil)
	if got := len(BuildBlock(in, 0).Weapons); got != 2 {
		t.Errorf("sous 5 tirs écartée : %d lignes", got)
	}
	blk := BuildBlock(in, 1)
	if len(blk.Weapons) != 1 || blk.Weapons[0].WeaponID != br75 {
		t.Errorf("limite : %+v", blk.Weapons)
	}
}

func TestBuildBlock_LibelleEtJoueurs(t *testing.T) {
	other := row("m1", br75, 999, 999, nil)
	other.XUID = "xuid(2)"
	in := infinite(scope("m1"), []domain.WeaponPrecisionRow{row("m1", br75, 100, 40, i64(4)), other, row("m1", "0xGRENADE", 20, 0, i64(0))}, nil)
	in.Label = func(id string) (string, bool) {
		if id == "0xGRENADE" {
			return "", false
		}
		return "BR75", true
	}
	blk := BuildBlock(in, 0)
	if len(blk.Weapons) != 1 || blk.Weapons[0].Label != "BR75" || blk.Total.Shots != 100 {
		t.Errorf("libellé, autre joueur et arme écartée : %+v", blk)
	}
}

func TestHeadCapableWeapons(t *testing.T) {
	got := HeadCapableWeapons([]WeaponHeadTotal{
		{WeaponID: "ma40", Hits: 498030, HeadHits: 328},
		{WeaponID: "disrupteur", Hits: 30852, HeadHits: 7},
		{WeaponID: "plasma", Hits: 15720, HeadHits: 1},
		{WeaponID: "gros", Hits: 1e9, HeadHits: 1000}, // 50+ têtes mais sous 0,05 %
		{WeaponID: "bandit1", Key: "bandit", Hits: 20000, HeadHits: 30},
		{WeaponID: "bandit2", Key: "bandit", Hits: 16000, HeadHits: 30},
		{WeaponID: "needler"},
	})
	for id, want := range map[string]bool{
		"ma40": true, "disrupteur": false, "plasma": false, "gros": false,
		"bandit1": true, "bandit2": true, "needler": false,
	} {
		if got[id] != want {
			t.Errorf("%s : %v, attendu %v", id, got[id], want)
		}
	}
}

// Règle 18 : un champ servi a un lecteur. Le web ne lit ni le dénominateur des têtes d'une ligne (il lit la part),
// ni l'identifiant d'un match incomplet (il en lit le nom de carte), ni le compte du match d'avant d'un horizon.
func TestBuildBlock_ChampsSansLecteurNonServis(t *testing.T) {
	bad := row("m1", br75, 100, 40, nil)
	bad.Sufficient = false
	in := infinite(scope("m1", "m2"),
		[]domain.WeaponPrecisionRow{bad, row("m2", br75, 212, 91, i64(26))},
		[]domain.MatchShotCounter{counter("m1", 120, 50), counter("m2", 300, 130)})
	raw, err := json.Marshal(BuildBlock(in, 0))
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	for _, key := range []string{`"base_hits"`, `"match_id"`} {
		if strings.Contains(string(raw), key) {
			t.Errorf("le bloc sert %s, que le web ne lit pas : %s", key, raw)
		}
	}
	if !strings.Contains(string(raw), `"incomplete_matches"`) {
		t.Errorf("la liste des matchs incomplets reste servie par le calcul : %s", raw)
	}
	cell, _ := json.Marshal(domain.TrendsWeaponHorizonCell{Days: 7})
	if strings.Contains(string(cell), `"prev_matches"`) {
		t.Errorf("l'horizon sert prev_matches, que le web ne lit pas : %s", cell)
	}
}
