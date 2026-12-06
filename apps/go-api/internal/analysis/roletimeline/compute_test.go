package roletimeline

import (
	"testing"

	"levelup/go-api/internal/analysis"
	"levelup/go-api/internal/analysis/leadshare"
	"levelup/go-api/internal/domain"
)

// Horloge des cas : une image = 100 ms, origine du film au coup d'envoi (fenêtre depuis l'image 0).
const pas = 100

func i64(v int64) *int64     { return &v }
func f64(v float64) *float64 { return &v }
func entier(v int) *int      { return &v }
func img(ms int) int         { return ms / pas }
func cumul(pts ...int) []Tick { // paires (ms, valeur)
	out := make([]Tick, 0, len(pts)/2)
	for i := 0; i+1 < len(pts); i += 2 {
		out = append(out, Tick{Frame: img(pts[i]), Value: pts[i+1]})
	}
	return out
}

// horloge rend une horloge dont la fenêtre jouée va de 0 à dureeMS sur l'axe du film.
func horloge(dureeMS int64) leadshare.Clock {
	return leadshare.Clock{
		OriginMS: i64(0), T0FilmMS: i64(0), DurationSeconds: i64(dureeMS / 1000),
		FrameIntervalMS: pas, FrameCount: int(dureeMS/pas) + 50,
	}
}

// joueur rend un joueur nommé dont le tableau final est tiré de ses courbes à la fin.
func joueur(xuid string, kills, deaths, assists, score []Tick) Player {
	last := func(t []Tick) int {
		if len(t) == 0 {
			return 0
		}
		return t[len(t)-1].Value
	}
	k, d, a := last(kills), last(deaths), last(assists)
	return Player{
		Final: domain.ScoreboardRaw{
			XUID: xuid, Kills: k, Deaths: d, Assists: a,
			KDA: f64(float64(k) + float64(a)/3 - float64(d)), PersonalScore: f64(float64(last(score))),
		},
		Named: true, Kills: kills, Deaths: deaths, Assists: assists, Score: score,
	}
}

func finals(ps []Player) []domain.ScoreboardRaw {
	out := make([]domain.ScoreboardRaw, 0, len(ps))
	for _, p := range ps {
		out = append(out, p.Final)
	}
	return out
}

// derniere vérifie la garantie du calcul : la dernière tranche porte exactement le badge.
func derniere(t *testing.T, res Result, ps []Player) {
	t.Helper()
	if len(res.Slices) == 0 {
		t.Fatal("aucune tranche")
	}
	last := res.Slices[len(res.Slices)-1]
	badge := analysis.ComputeMVPLVP(finals(ps))
	if last.MVPXUID != badge.MVPXUID || last.LVPXUID != badge.LVPXUID {
		t.Fatalf("dernière tranche %q/%q, badge %q/%q", last.MVPXUID, last.LVPXUID, badge.MVPXUID, badge.LVPXUID)
	}
}

// renversement : A domine la première minute, B finit loin devant.
func renversement() []Player {
	a := joueur("1", cumul(10_000, 3), cumul(50_000, 1, 80_000, 4), cumul(), cumul(10_000, 300))
	b := joueur("2", cumul(70_000, 2, 85_000, 8), cumul(5_000, 2), cumul(20_000, 1), cumul(70_000, 200, 85_000, 900))
	c := joueur("3", cumul(40_000, 1), cumul(30_000, 1, 60_000, 3), cumul(), cumul(40_000, 100))
	return []Player{a, b, c}
}

func TestCompute_DerniereTrancheEgaleAuBadge(t *testing.T) {
	ps := renversement()
	res, r := Compute(Input{Players: ps, Clock: horloge(90_000)})
	if r != ReasonNone {
		t.Fatalf("refus %q", r)
	}
	derniere(t, res, ps)
	if got := res.Slices[0].MVPXUID; got != "1" {
		t.Fatalf("MVP de la première tranche = %q, attendu 1 (A mène à 30 s)", got)
	}
	if got := res.Slices[2].MVPXUID; got != "2" {
		t.Fatalf("MVP final = %q, attendu 2", got)
	}
}

// Le tableau final peut différer des courbes du film (médailles rattrapées, statistique corrigée) :
// la dernière tranche suit le tableau, jamais le film.
func TestCompute_DerniereTrancheSuitLeTableauPasLeFilm(t *testing.T) {
	ps := renversement()
	ps[0].Final.Kills, ps[0].Final.PersonalScore, ps[0].Final.KDA = 40, f64(5000), f64(30)
	res, r := Compute(Input{Players: ps, Clock: horloge(90_000)})
	if r != ReasonNone {
		t.Fatalf("refus %q", r)
	}
	derniere(t, res, ps)
	if res.Slices[2].MVPXUID != "1" {
		t.Fatalf("le tableau final désigne 1, la dernière tranche dit %q", res.Slices[2].MVPXUID)
	}
}

func TestCompute_TranchePartielleEtDurees(t *testing.T) {
	ps := renversement()
	res, _ := Compute(Input{Players: ps, Clock: horloge(75_000)})
	if len(res.Slices) != 3 {
		t.Fatalf("%d tranches, attendu 3", len(res.Slices))
	}
	if s := res.Slices[2]; s.StartMS != 60_000 || s.EndMS != 75_000 {
		t.Fatalf("dernière tranche [%d, %d], attendu [60000, 75000]", s.StartMS, s.EndMS)
	}
	if res.MeasuredMS != 75_000 {
		t.Fatalf("durée mesurée %d", res.MeasuredMS)
	}
	for _, p := range res.Players {
		if p.MVPMS+p.LVPMS > p.RankedMS || p.RankedMS > res.MeasuredMS {
			t.Fatalf("invariant violé pour %s : %+v", p.XUID, p)
		}
		if p.RankedMS != 75_000 {
			t.Fatalf("%s classé %d ms, attendu toute la partie", p.XUID, p.RankedMS)
		}
	}
	derniere(t, res, ps)
}

// Un joueur arrivé à 40 s n'a pas de rôle dans la tranche [0, 30 s[ et entre au classement à la
// tranche suivante, dont la fin (60 s) suit son arrivée.
func TestCompute_ArriveeEnCours(t *testing.T) {
	ps := renversement()
	ps[2].JoinFrame = img(40_000)
	res, _ := Compute(Input{Players: ps, Clock: horloge(90_000)})
	var c PlayerTime
	for _, p := range res.Players {
		if p.XUID == "3" {
			c = p
		}
	}
	if c.JoinedMS != 30_000 || c.RankedMS != 60_000 {
		t.Fatalf("arrivant : %+v, attendu entrée à 30000 et 60000 ms classés", c)
	}
	if s := res.Slices[0]; s.MVPXUID == "3" || s.LVPXUID == "3" {
		t.Fatalf("l'arrivant a un rôle avant son arrivée : %+v", s)
	}
	derniere(t, res, ps)
}

// Un joueur parti à 35 s reste classé, cumuls figés (D-17) : il finit LVP comme dans le badge.
func TestCompute_JoueurPartiResteClasse(t *testing.T) {
	a := joueur("1", cumul(10_000, 3, 70_000, 9), cumul(60_000, 1), cumul(20_000, 2), cumul(10_000, 300, 70_000, 900))
	b := joueur("2", cumul(20_000, 2, 80_000, 6), cumul(25_000, 2, 80_000, 3), cumul(), cumul(20_000, 200, 80_000, 600))
	parti := joueur("3", cumul(5_000, 1), cumul(15_000, 2, 35_000, 3), cumul(), cumul(5_000, 50))
	ps := []Player{a, b, parti}
	res, _ := Compute(Input{Players: ps, Clock: horloge(90_000)})
	for _, p := range res.Players {
		if p.XUID == "3" && p.RankedMS != 90_000 {
			t.Fatalf("le parti doit rester classé toute la partie, %d ms", p.RankedMS)
		}
	}
	if got := res.Slices[2].LVPXUID; got != "3" {
		t.Fatalf("LVP final %q, attendu le joueur parti", got)
	}
	derniere(t, res, ps)
}

// Deux manches : les cumuls `total` traversent les manches, la plus longue série est le maximum
// courant de toutes les manches.
func TestCompute_DeuxManchesSerieMaximumCourant(t *testing.T) {
	ps := renversement()
	ps[0].SpreeKnown, ps[1].SpreeKnown, ps[2].SpreeKnown = true, true, true
	ps[0].MaxSpree = cumul(10_000, 3, 50_000, 1) // manche 2 : la série retombe, le maximum reste 3
	ps[1].MaxSpree = cumul(20_000, 1, 80_000, 2)
	for i := range ps {
		ps[i].Final.MaxKillingSpree = entier(maxSpreeAt(ps[i].MaxSpree, 1<<30))
	}
	row := rowAt(ps[0], img(60_000), lateRefs{})
	if row.MaxKillingSpree == nil || *row.MaxKillingSpree != 3 {
		t.Fatalf("série à 60 s = %v, attendu 3 (maximum courant)", row.MaxKillingSpree)
	}
	res, _ := Compute(Input{Players: ps, Clock: horloge(90_000)})
	derniere(t, res, ps)
}

// Une colonne absente du tableau final (titre ou film qui ne la porte pas) reste absente avant la fin.
func TestCompute_ColonneAbsenteResteAbsente(t *testing.T) {
	ps := renversement()
	ps[0].HeadshotsKnown = true
	ps[0].Headshots = cumul(10_000, 2)
	row := rowAt(ps[0], img(30_000), lateRefs{})
	if row.HeadshotKills != nil || row.DamageDealt != nil || row.Accuracy != nil {
		t.Fatalf("colonnes absentes au tableau final, présentes en cours : %+v", row)
	}
	ps[0].Final.HeadshotKills = entier(2)
	if row = rowAt(ps[0], img(30_000), lateRefs{}); row.HeadshotKills == nil || *row.HeadshotKills != 2 {
		t.Fatalf("tirs à la tête à 30 s = %v, attendu 2", row.HeadshotKills)
	}
	ps[0].HeadshotsKnown = false // compteur retenu par le décodeur : absent en cours
	if row = rowAt(ps[0], img(30_000), lateRefs{}); row.HeadshotKills != nil {
		t.Fatalf("compteur retenu : attendu absent, %v", *row.HeadshotKills)
	}
	ps[0].HeadshotsKnown, ps[0].Headshots = true, nil // courbe absente, compteur connu : resté à zéro
	if row = rowAt(ps[0], img(30_000), lateRefs{}); row.HeadshotKills == nil || *row.HeadshotKills != 0 {
		t.Fatalf("courbe absente : attendu 0, %v", row.HeadshotKills)
	}
}

// D-18 : dégâts et précision estimés par le film, recalés sur le tableau final.
func TestCompute_EstimationRecalee(t *testing.T) {
	ps := renversement()
	p := &ps[0]
	p.Final.DamageDealt, p.Final.DamageTaken, p.Final.Accuracy = f64(1000), f64(500), f64(40)
	p.Late = LateSource{
		DamageDealt: []Event{{Frame: img(10_000), Amount: 30}, {Frame: img(70_000), Amount: 70}},
		DamageTaken: nil, // total estimé nul
		ShotsFired:  []Event{{Frame: img(5_000), Amount: 10}, {Frame: img(60_000), Amount: 10}},
		ShotsHit:    []Event{{Frame: img(5_000), Amount: 5}, {Frame: img(60_000), Amount: 1}},
	}
	refs := lateEnds(*p, img(90_000))
	row := rowAt(*p, img(30_000), refs)
	if row.DamageDealt == nil || *row.DamageDealt != 300 {
		t.Fatalf("dégâts infligés à 30 s = %v, attendu 1000 x 30/100 = 300", row.DamageDealt)
	}
	if row.DamageTaken == nil || *row.DamageTaken != 0 {
		t.Fatalf("dégâts subis à estimation nulle = %v, attendu 0", row.DamageTaken)
	}
	// précision : 40 x (5/10) / (6/20) = 66,67
	if row.Accuracy == nil || *row.Accuracy < 66.6 || *row.Accuracy > 66.7 {
		t.Fatalf("précision à 30 s = %v, attendu 66,67", row.Accuracy)
	}
	if row = rowAt(*p, img(2_000), refs); row.Accuracy != nil {
		t.Fatalf("précision sans tir à l'instant : attendu absente, %v", *row.Accuracy)
	}
	res, _ := Compute(Input{Players: ps, Clock: horloge(90_000)})
	if !res.Estimated {
		t.Fatal("Estimated attendu vrai : dégâts et précision estimés avant la fin")
	}
	derniere(t, res, ps)
}

func TestCompute_Refus(t *testing.T) {
	ps := renversement()
	sansOrigine := horloge(90_000)
	sansOrigine.OriginMS = nil
	sansT0 := horloge(90_000)
	sansT0.T0FilmMS = nil
	sansDuree := horloge(90_000)
	sansDuree.DurationSeconds = nil
	sansPas := horloge(90_000)
	sansPas.FrameIntervalMS = 0
	vide := horloge(90_000)
	vide.DurationSeconds = i64(0)
	anonyme := renversement()
	anonyme[1].Named = false
	cas := []struct {
		nom  string
		in   Input
		want Reason
	}{
		{"origine", Input{Players: ps, Clock: sansOrigine}, ReasonClockOriginMissing},
		{"coup d'envoi", Input{Players: ps, Clock: sansT0}, ReasonKickoffUnmeasured},
		{"durée", Input{Players: ps, Clock: sansDuree}, ReasonDurationUnknown},
		{"pas", Input{Players: ps, Clock: sansPas}, ReasonClockStepMissing},
		{"fenêtre", Input{Players: ps, Clock: vide}, ReasonWindowIncoherent},
		{"sans courbe", Input{Players: anonyme, Clock: horloge(90_000)}, ReasonPlayersUnnamed},
		{"un seul", Input{Players: ps[:1], Clock: horloge(90_000)}, ReasonTooFewPlayers},
		{"sans cumuls", Input{Clock: horloge(90_000)}, ReasonTooFewPlayers},
	}
	for _, c := range cas {
		res, r := Compute(c.in)
		if r != c.want {
			t.Errorf("%s : raison %q, attendu %q", c.nom, r, c.want)
		}
		if len(res.Slices) != 0 || len(res.Players) != 0 {
			t.Errorf("%s : un refus ne rend aucun rôle, %+v", c.nom, res)
		}
	}
}

// Les bots ne concourent pas : ni dans le décompte des humains, ni dans un rôle.
func TestCompute_BotsExclus(t *testing.T) {
	ps := renversement()
	bot := joueur("bid(1)", cumul(1_000, 30), cumul(), cumul(), cumul(1_000, 9000))
	res, _ := Compute(Input{Players: append(ps[:1:1], bot), Clock: horloge(90_000)})
	if len(res.Slices) != 0 {
		t.Fatalf("un humain et un bot : aucun rôle attendu, %+v", res.Slices)
	}
	res, _ = Compute(Input{Players: append(renversement(), bot), Clock: horloge(90_000)})
	for _, s := range res.Slices {
		if s.MVPXUID == "bid(1)" || s.LVPXUID == "bid(1)" {
			t.Fatalf("un bot tient un rôle : %+v", s)
		}
	}
}

// Rev est liée aux règles du badge : un changement de poids, de sens ou de seuil sans montée de
// Rev fait échouer ce test. Monter Rev, puis recopier la nouvelle empreinte ici.
func TestRev_LieeAuxReglesDuBadge(t *testing.T) {
	const empreinteRev1 = "min=2;kills:+2;deaths:-2;assists:+1;kda:+3;accuracy:+1;personal_score:+3;" +
		"damage_dealt:+2;damage_taken:-2;headshot_kills:+1;max_killing_spree:+1;perfect_kills:+1"
	if Rev != 1 || analysis.MVPLVPRulesFingerprint() != empreinteRev1 {
		t.Fatalf("Rev=%d, empreinte %q : les règles du badge ont changé, monter Rev et figer l'empreinte",
			Rev, analysis.MVPLVPRulesFingerprint())
	}
}
