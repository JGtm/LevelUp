package weaponprecision

import (
	"encoding/json"
	"strings"
	"testing"

	"levelup/go-api/internal/domain"
)

// br75Zones : le BR75 de l'annexe de l'étape 0 (4 824 tirs, 2 067,2 touches, 34,0 % en tête).
func br75Zones() *domain.WeaponZoneHits {
	return &domain.WeaponZoneHits{
		Head: 703, Chest: 440, Pelvis: 120, LeftArm: 304, RightArm: 68, LeftLeg: 153, RightLeg: 134, Unknown: 145.2,
	}
}

func TestBuildBlock_CasAnnexeBR75(t *testing.T) {
	in := infinite(scope("m1"), []domain.WeaponPrecisionRow{row("m1", br75, 4824, 2067.2, br75Zones())}, nil)
	blk := BuildBlock(in, 0)
	if blk.Detail != domain.PrecisionDetailAvailable || !blk.ZonesCapable || blk.MatchCount != 1 {
		t.Fatalf("bloc inattendu : %+v", blk)
	}
	l := blk.Weapons[0]
	near(t, "touches", l.Hits, 2067.2)
	z := l.Zones
	if z.State != domain.PrecisionZonesKnown {
		t.Fatalf("état des zones : %+v", z)
	}
	near(t, "somme des zones", z.Hits, 2067.2)
	near(t, "zone tête", z.Head, 703)
	near(t, "sans zone", z.None, 145.2)
	near(t, "somme des huit termes", z.Head+z.Chest+z.Pelvis+z.LeftArm+z.RightArm+z.LeftLeg+z.RightLeg+z.None, z.Hits)
	if got := int(z.Head/z.Hits*1000 + 0.5); got != 340 {
		t.Errorf("part en tête = %d pour mille, attendu 340", got)
	}
	h := l.Head
	if h.State != domain.PrecisionHeadKnown || h.HeadHits != 703 {
		t.Fatalf("tête : %+v", h)
	}
	near(t, "part", *h.Share, 703/2067.2)
	// Un seul film : « Toutes armes » donne le même chiffre que la ligne (bloc et silhouette concordent).
	near(t, "part totale", *blk.Total.Head.Share, *h.Share)
}

func TestBuildBlock_ToutesArmesCompteurEtZones(t *testing.T) {
	in := infinite(scope("m1"),
		[]domain.WeaponPrecisionRow{row("m1", br75, 212, 91, zh(26, 40, 25)), row("m1", needler, 40, 20, zh(2, 10, 8))},
		[]domain.MatchShotCounter{counter("m1", 300, 130)})
	blk := BuildBlock(in, 0)
	// Précision : compteur du jeu, jamais approximative ; zones : toutes les armes à libellé, Needler compris.
	near(t, "précision totale", blk.Total.Accuracy, 130.0/300.0)
	if blk.Total.Shots != 300 || blk.Total.Approximate {
		t.Errorf("total : %+v", blk.Total)
	}
	near(t, "touches des zones", blk.Total.Zones.Hits, 111)
	near(t, "part totale", *blk.Total.Head.Share, 28.0/111.0)
	// L'arme sans bonus de tête n'est plus à part : sa part mesurée s'affiche.
	n := blk.Weapons[1]
	if n.WeaponID != needler || n.Head.State != domain.PrecisionHeadKnown {
		t.Fatalf("Needler : %+v", n)
	}
	near(t, "part Needler", *n.Head.Share, 2.0/20.0)
}

func TestBuildBlock_Fiesta(t *testing.T) {
	r := row("m1", br75, 100, 40, nil)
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
	if blk.Total.Head.State != domain.PrecisionHeadUnknown || blk.Total.Zones.State != domain.PrecisionZonesUnknown ||
		blk.Weapons == nil {
		t.Errorf("zones inconnues, liste non nulle : %+v", blk.Total)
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
		[]domain.WeaponPrecisionRow{row("m1", br75, 100, 50, zh(10, 30, 10)), row("m2", br75, 100, 50, nil)},
		[]domain.MatchShotCounter{counter("m1", 100, 50), counter("m2", 100, 50), counter("m3", 100, 50)})
	in.Rows[1].Sufficient = false
	blk := BuildBlock(in, 0)
	if blk.Detail != domain.PrecisionDetailAvailable || blk.MatchCount != 3 || len(blk.IncompleteMatches) != 2 {
		t.Errorf("session : %+v", blk)
	}
	near(t, "part sur le seul match connu", *blk.Total.Head.Share, 0.2)
	if blk.Total.Shots != 300 {
		t.Errorf("tirs du compteur sur les trois matchs : %d", blk.Total.Shots)
	}
}

// Périmètre mêlé (D-8) : les parts des zones se calculent sur les seuls matchs aux zones connues, la
// précision sur tout le périmètre.
func TestBuildBlock_PerimetreMeleParts(t *testing.T) {
	in := infinite(scope("m1", "m2"),
		[]domain.WeaponPrecisionRow{row("m1", br75, 100, 50, zh(10, 30, 10)), row("m2", br75, 100, 20, nil)}, nil)
	l := BuildBlock(in, 0).Weapons[0]
	near(t, "précision du périmètre entier", l.Accuracy, 70.0/200.0)
	near(t, "touches des zones : match connu seulement", l.Zones.Hits, 50)
	near(t, "part des têtes", *l.Head.Share, 0.2)
	near(t, "touches de la ligne", l.Hits, 70)
}

func TestBuildBlock_AucunMatchConnu(t *testing.T) {
	in := infinite(scope("m1"), []domain.WeaponPrecisionRow{row("m1", br75, 100, 50, nil)}, nil)
	blk := BuildBlock(in, 0)
	for _, l := range []domain.PrecisionLine{blk.Total, blk.Weapons[0]} {
		if l.Zones.State != domain.PrecisionZonesUnknown || l.Zones.Hits != 0 ||
			l.Head.State != domain.PrecisionHeadUnknown || l.Head.Share != nil {
			t.Errorf("zones inconnues, jamais 0 : %+v", l)
		}
	}
}

// Arme à 100 % sans zone (M41) dans un match à zones : la ligne est connue, toutes ses touches sont
// « sans zone », sa part de têtes vaut 0 sur des touches mesurées.
func TestBuildBlock_ArmeSansAucuneZone(t *testing.T) {
	m41 := "0xM41"
	in := infinite(scope("m1"), []domain.WeaponPrecisionRow{
		row("m1", br75, 100, 50, zh(10, 30, 10)), row("m1", m41, 39, 30, zh(0, 0, 30)),
	}, nil)
	l := BuildBlock(in, 0).Weapons[1]
	if l.WeaponID != m41 || l.Zones.State != domain.PrecisionZonesKnown {
		t.Fatalf("ligne : %+v", l)
	}
	near(t, "sans zone", l.Zones.None, 30)
	near(t, "somme", l.Zones.Hits, 30)
	if l.Head.State != domain.PrecisionHeadKnown || *l.Head.Share != 0 {
		t.Errorf("tête : %+v", l.Head)
	}
}

func TestBuildBlock_Halo5(t *testing.T) {
	in := infinite(scope("m1"), []domain.WeaponPrecisionRow{row("m1", br75, 100, 40, nil)}, []domain.MatchShotCounter{counter("m1", 100, 40)})
	in.ZonesAvailable = false
	blk := BuildBlock(in, 0)
	if blk.ZonesCapable || blk.Total.Head.State != domain.PrecisionHeadUnavailable ||
		blk.Total.Zones.State != domain.PrecisionZonesUnavailable ||
		blk.Weapons[0].Zones.State != domain.PrecisionZonesUnavailable || blk.IncompleteMatches != nil {
		t.Errorf("Halo 5 : %+v", blk)
	}
	if blk.Weapons[0].Head.Share != nil || blk.Total.Head.Share != nil {
		t.Error("aucune part de tête sous Halo 5")
	}
}

func TestBuildBlock_ToucheFractionnaire(t *testing.T) {
	in := infinite(scope("m1", "m2"),
		[]domain.WeaponPrecisionRow{row("m1", br75, 50, 10.25, nil), row("m2", br75, 50, 20.5, nil)}, nil)
	l := BuildBlock(in, 0).Weapons[0]
	near(t, "touches BR75", l.Hits, 30.75)
	if l.Approximate {
		t.Error("BR75 non plafonnée")
	}
}

// Plafond (D-5) : touches plafonnées aux tirs, chaque zone réduite du même facteur, proportions gardées,
// somme des zones = touches plafonnées.
func TestBuildBlock_PlafondReduitLesZones(t *testing.T) {
	z := &domain.WeaponZoneHits{Head: 7, Chest: 3.5, Unknown: 3.5} // 14 touches pour 10 tirs
	in := infinite(scope("m1"), []domain.WeaponPrecisionRow{row("m1", needler, 10, 14, z)}, nil)
	l := BuildBlock(in, 0).Weapons[0]
	near(t, "touches plafonnées", l.Hits, 10)
	if !l.Approximate || l.Accuracy != 1 {
		t.Errorf("plafond : %+v", l)
	}
	near(t, "somme des zones", l.Zones.Hits, 10)
	near(t, "tête réduite", l.Zones.Head, 5)
	near(t, "torse réduit", l.Zones.Chest, 2.5)
	near(t, "sans zone réduit", l.Zones.None, 2.5)
	near(t, "proportion gardée", *l.Head.Share, 0.5)
	if l.Head.HeadHits != 5 {
		t.Errorf("têtes arrondies : %d", l.Head.HeadHits)
	}
}

func TestBuildBlock_DeuxLignesMemeArmeSeSomment(t *testing.T) {
	in := infinite(scope("m1"), []domain.WeaponPrecisionRow{
		row("m1", br75, 50, 20, zh(5, 10, 5)), row("m1", br75, 50, 10, zh(1, 8, 1)),
	}, nil)
	l := BuildBlock(in, 0).Weapons[0]
	near(t, "touches", l.Hits, 30)
	near(t, "têtes", l.Zones.Head, 6)
	near(t, "zones", l.Zones.Hits, 30)
}

func TestBuildBlock_SeuilDeTirsEtLimite(t *testing.T) {
	in := infinite(scope("m1"), []domain.WeaponPrecisionRow{
		row("m1", br75, 100, 40, nil), row("m1", needler, 50, 10, nil), row("m1", "0xFEW", 4, 2, nil),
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
	in := infinite(scope("m1"), []domain.WeaponPrecisionRow{row("m1", br75, 100, 40, nil), other, row("m1", "0xGRENADE", 20, 0, nil)}, nil)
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

// Règle 18 : un champ servi a un lecteur. Le web ne lit pas l'identifiant d'un match incomplet (il en lit le
// nom de carte), ni le compte du match d'avant d'un horizon ; il lit `zones` et `zones_capable`.
func TestBuildBlock_ChampsSansLecteurNonServis(t *testing.T) {
	bad := row("m1", br75, 100, 40, nil)
	bad.Sufficient = false
	in := infinite(scope("m1", "m2"),
		[]domain.WeaponPrecisionRow{bad, row("m2", br75, 212, 91, zh(26, 40, 25))},
		[]domain.MatchShotCounter{counter("m1", 120, 50), counter("m2", 300, 130)})
	raw, err := json.Marshal(BuildBlock(in, 0))
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	for _, key := range []string{`"base_hits"`, `"match_id"`, `"head_capable"`, `"no_head"`} {
		if strings.Contains(string(raw), key) {
			t.Errorf("le bloc sert %s, que le web ne lit pas : %s", key, raw)
		}
	}
	for _, key := range []string{`"incomplete_matches"`, `"zones"`, `"zones_capable"`} {
		if !strings.Contains(string(raw), key) {
			t.Errorf("le bloc doit servir %s : %s", key, raw)
		}
	}
	cell, _ := json.Marshal(domain.TrendsWeaponHorizonCell{Days: 7})
	if strings.Contains(string(cell), `"prev_matches"`) {
		t.Errorf("l'horizon sert prev_matches, que le web ne lit pas : %s", cell)
	}
}

// La classe et le rôle du registre arrivent sur la ligne d'arme ; « Toutes armes » les laisse vides, et sans
// résolveur la ligne ne porte ni l'un ni l'autre.
func TestBuildBlock_ClasseEtRoleSurLArme(t *testing.T) {
	in := infinite(scope("m1"), []domain.WeaponPrecisionRow{row("m1", br75, 100, 40, nil)},
		[]domain.MatchShotCounter{counter("m1", 100, 40)})
	in.Kind = func(id string) (string, string) {
		if id == br75 {
			return domain.FragClassShoulder, "precision"
		}
		return "", ""
	}
	blk := BuildBlock(in, 0)
	if l := blk.Weapons[0]; l.WeaponClass != domain.FragClassShoulder || l.WeaponRole != "precision" {
		t.Errorf("classe et rôle de l'arme : %+v", l)
	}
	if blk.Total.WeaponClass != "" || blk.Total.WeaponRole != "" {
		t.Errorf("« Toutes armes » sans classe ni rôle : %+v", blk.Total)
	}
	in.Kind = nil
	if l := BuildBlock(in, 0).Weapons[0]; l.WeaponClass != "" || l.WeaponRole != "" {
		t.Errorf("sans résolveur : %+v", l)
	}
}
