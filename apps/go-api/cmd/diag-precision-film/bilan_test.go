package main

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// docBilan est un document de rejeu minimal : trois joueurs, dont un approximatif (m1, Fiesta),
// un exact (m2, classique) et un hors seuil API.
const docBilan = `{"matchId":"m1","coverage":{"decoder":{"build":"HI_1_13_0"}},"shotStats":[
 {"xuid":"1","shots":100,"hits":40,"sufficient":true,"weapons":[
   {"w":"0xaa","shots":60,"hits":30.5,"shotsApprox":10,"hitsApprox":4.5},
   {"w":"0xbb","shots":40,"hits":9.5}]},
 {"xuid":"2","shots":50,"hits":10,"sufficient":false,"weapons":[{"w":"0xaa","shots":50,"hits":10}]}]}`

func lireDocBilan(t *testing.T, id, doc string) *replayDoc {
	t.Helper()
	var d replayDoc
	if err := json.Unmarshal([]byte(strings.Replace(doc, `"m1"`, `"`+id+`"`, 1)), &d); err != nil {
		t.Fatal(err)
	}
	return &d
}

func parcBilan(t *testing.T) *report {
	t.Helper()
	p := &parc{votes: map[string]map[string]int{}, labels: map[string]string{},
		buildOf: map[string]string{}, docEffects: map[string]map[string]int{}}
	p.addDoc(lireDocBilan(t, "m1", docBilan))
	p.addDoc(lireDocBilan(t, "m2", docBilan))
	api := map[string]apiRow{
		"m1|1": {fired: 100, hit: 40}, // film 40/100 : écart 0
		"m1|2": {fired: 50, hit: 10},  // film 10/50 : écart 0
		"m2|1": {fired: 100, hit: 50}, // film 40 %, API 50 % : écart 10 pts
		"m2|2": {fired: 20, hit: 10},  // sous le seuil d'entrée
	}
	modes := map[string]modeInfo{"m1": classifyMode("Fiesta:Slayer on Recharge"), "m2": classifyMode("Ranked:Slayer on Recharge")}
	return newReport(p, api, modes)
}

func TestBilanLitLesSommesParArmeEtLaPartApproximative(t *testing.T) {
	r := parcBilan(t)
	pl := r.p.players[0]
	if pl.filmShots != 100 || math.Abs(pl.filmHits-40) > 1e-9 || pl.shotsApprox != 10 || math.Abs(pl.hitsApprox-4.5) > 1e-9 {
		t.Fatalf("bilan inattendu : %+v", pl)
	}
	if !pl.approx() || r.p.players[1].approx() {
		t.Fatal("approx : le premier joueur l'est, le second non")
	}
}

func TestBilanRepliSurLesTotauxEntiersSansWeapons(t *testing.T) {
	var d replayDoc
	if err := json.Unmarshal([]byte(`{"matchId":"m9","shotStats":[{"xuid":"1","shots":20,"hits":5}]}`), &d); err != nil {
		t.Fatal(err)
	}
	p := &parc{votes: map[string]map[string]int{}, labels: map[string]string{},
		buildOf: map[string]string{}, docEffects: map[string]map[string]int{}}
	p.addDoc(&d)
	if pl := p.players[0]; pl.hasWeapons || pl.filmShots != 20 || pl.filmHits != 5 {
		t.Fatalf("repli attendu sur shots/hits : %+v", pl)
	}
}

func TestMesureEParFamilleEtApprox(t *testing.T) {
	txt := parcBilan(t).mesureE()
	attendus := []string{
		"api_shots_fired >= 30",
		"  tous les joueurs\n    fiesta\n      approx       1 joueurs, 100.0 % à 3 pts",
		"      exact        1 joueurs, 100.0 % à 3 pts", // fiesta, joueur 2 (sufficient faux)
		"    classique\n      approx       1 joueurs, 0.0 % à 3 pts",
		"      exact    0 joueur", // classique : le joueur 2 est sous le seuil API
		"  sufficient seulement\n    fiesta\n      approx       1 joueurs, 100.0 %",
	}
	for _, a := range attendus {
		if !strings.Contains(txt, a) {
			t.Errorf("résumé sans %q :\n%s", a, txt)
		}
	}
}

func TestJoueursTSVGardeLesColonnesEtAjouteLesApprox(t *testing.T) {
	r := parcBilan(t)
	f := filepath.Join(t.TempDir(), "joueurs.tsv")
	if err := r.writeJoueurs(f); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(f)
	lignes := strings.Split(strings.TrimSpace(string(raw)), "\n")
	tete := strings.Split(lignes[0], "\t")
	if tete[0] != "match_id" || tete[16] != "tirs_apres_fin_manche" {
		t.Fatalf("colonnes existantes déplacées : %v", tete)
	}
	if got := strings.Join(tete[17:], ","); got != "tirs_bilan,touches_bilan,tirs_approx,touches_approx,approx" {
		t.Fatalf("colonnes ajoutées : %s", got)
	}
	for i, l := range lignes[1:] {
		if n := len(strings.Split(l, "\t")); n != len(tete) {
			t.Fatalf("ligne %d : %d champs, attendu %d", i, n, len(tete))
		}
	}
	if c := strings.Split(lignes[1], "\t"); c[19] != "10" || c[20] != "4.50" || c[21] != "1" {
		t.Errorf("approx du premier joueur : %v", c[17:])
	}
}
