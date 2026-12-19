package roletimeline

import (
	"testing"

	"levelup/go-api/internal/domain"
)

// joueurSansScore : un joueur dont tous les compteurs sont acquis à 1 s, sans FDA ni score au tableau.
func joueurSansScore(xuid string, kills, deaths, assists int) Player {
	return Player{
		Final: domain.ScoreboardRaw{XUID: xuid, Kills: kills, Deaths: deaths, Assists: assists},
		Named: true,
		Kills: cumul(1_000, kills), Deaths: cumul(1_000, deaths), Assists: cumul(1_000, assists),
	}
}

// Une élimination parfaite que le film porte et que le tableau final n'a pas ne fait pas changer le
// titulaire à la dernière tranche : au tableau, B est MVP (3 points contre 2 pour A) ; compter la
// médaille du film donnerait 3 points à A, premier à égalité, MVP de la tranche 0 seulement.
func TestCumulPlafonne_ParfaitesAbsentesDuTableau(t *testing.T) {
	a := joueurSansScore("1", 5, 3, 0)
	a.PerfectKills = []int{img(2_000)}
	ps := []Player{a, joueurSansScore("2", 3, 1, 2), joueurSansScore("3", 1, 5, 1)}
	res, r := Compute(Input{Players: ps, Clock: horloge(60_000)})
	if r != ReasonNone || len(res.Slices) != 2 {
		t.Fatalf("raison %q, %d tranches", r, len(res.Slices))
	}
	derniere(t, res, ps)
	if s := res.Slices[0]; s.MVPXUID != "2" || s.LVPXUID != "3" {
		t.Errorf("tranche 0 : MVP %q LVP %q, attendu le titulaire de la dernière (2, 3)", s.MVPXUID, s.LVPXUID)
	}
}

// Tout compteur du film que le tableau final porte, et qui ne fait que croître, est borné par sa
// valeur de fin : frags, morts, assistances, tirs à la tête, plus longue série, éliminations
// parfaites. Le score personnel ne l'est pas : au tableau il peut reculer (pénalités).
func TestCumulPlafonne_ChaqueCompteur(t *testing.T) {
	p := joueurSansScore("1", 2, 1, 1)
	p.Kills, p.Deaths, p.Assists = cumul(1_000, 4), cumul(1_000, 3), cumul(1_000, 2)
	p.Final.HeadshotKills, p.Final.MaxKillingSpree = entier(1), entier(2)
	p.Headshots, p.MaxSpree, p.HeadshotsKnown, p.SpreeKnown = cumul(1_000, 3), cumul(1_000, 5), true, true
	p.PerfectKills = []int{img(1_000), img(1_500)}
	p.Final.PerfectKills = 1
	p.Final.PersonalScore, p.Score = f64(-100), cumul(1_000, 300)
	row := rowAt(p, img(10_000), lateRefs{})
	if row.Kills != 2 || row.Deaths != 1 || row.Assists != 1 || *row.HeadshotKills != 1 ||
		*row.MaxKillingSpree != 2 || row.PerfectKills != 1 {
		t.Errorf("ligne = frags %d morts %d assistances %d tête %d série %d parfaites %d, attendu les valeurs du tableau",
			row.Kills, row.Deaths, row.Assists, *row.HeadshotKills, *row.MaxKillingSpree, row.PerfectKills)
	}
	if *row.PersonalScore != 300 {
		t.Errorf("score = %v, attendu 300 : le score n'est pas borné", *row.PersonalScore)
	}
}
