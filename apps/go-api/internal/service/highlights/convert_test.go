package highlights

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strings"
	"testing"

	detector "levelup/go-api/internal/analysis/highlights"
	"levelup/go-api/internal/games/weapons"

	"github.com/JGtm/halo-infinite-film-decoder/replay"
)

// convert_test.go — la traduction du document : classes de médailles, actes d'objectif, armes de précision,
// et l'empreinte des tables qui la portent.

func TestMedalFlags(t *testing.T) {
	cas := []struct {
		name string
		want detector.MedalFlags
	}{
		{medalPerfect, detector.MedalGesture | detector.MedalPrecision},
		{"Snipe", detector.MedalGesture | detector.MedalPrecision},
		{"Sharpshooter", detector.MedalPrecision}, // cumul d'arme (proficiency) : précision seule
		{"Yard Sale", detector.MedalGesture},
		{"Stopped Short", detector.MedalObjective},
		{"Double Kill", detector.MedalSeries},
		{"Back Smack", 0},     // réaction
		{"Reversal", 0},       // réaction
		{"From the Grave", 0}, // réaction
		{"Off the Rack", 0},   // réaction
		{"Killing Spree", 0},  // cumul
		{"Gunslinger", 0},     // cumul
		{"Nom inconnu", 0},
		{"", 0},
	}
	for _, c := range cas {
		if got := medalFlags(c.name); got != c.want {
			t.Errorf("medalFlags(%q) = %b, attendu %b", c.name, got, c.want)
		}
	}
}

func TestInputFromDocument(t *testing.T) {
	origin, t0 := int64(1000), int64(400)
	team0, team1 := 0, 1
	doc := &replay.ReplayDocument{
		FrameIntervalMS: 33, OriginMs: &origin, T0FilmMs: &t0,
		Roster:       []replay.RosterEntry{{XUID: "11", Team: &team0}, {XUID: "", Bot: true}},
		Tracks:       []replay.Track{{Slot: 1, XUID: "11", Points: []replay.Point{{T: 5}, {T: 90}}}},
		Eliminations: []replay.Elimination{{T: 20, XUID: "11", Victim: "22", Headshot: boolPtr(true)}},
		Medals:       []replay.Medal{{T: 21, XUID: "11", Name: medalPerfect}, {T: 22, XUID: "11", Name: "Gunslinger"}},
		ScoreActions: []replay.ScoreAction{
			{T: 30, XUID: "11", Name: "flagCaptureScore"}, {T: 31, XUID: "11", Name: "killPersonalScore"}, {T: 32, Name: "flagReturnScore"},
		},
		Damage: []replay.Damage{{T: 19, By: 1, Slot: 2, Weapon: "0xAAAAAAAA00000001"}},
		Hits:   []replay.Hit{{T: 19, Shooter: "11", Victim: "22", Weapon: "0xBBBBBBBB00000002"}},
		ScoreTimeline: &replay.ScoreTimeline{
			Teams:       []replay.TeamScore{{TeamID: &team1, Total: []replay.ScoreTick{{T: 10, V: 1}}}, {Total: []replay.ScoreTick{{T: 11, V: 2}}}},
			TargetScore: intp(50),
		},
		ZoneStates: nil,
	}
	roles := func(id string) string {
		if id == "0xAAAAAAAA00000001" {
			return weaponRolePrecision
		}
		return "automatic"
	}
	// l'intervalle de présence vide (fin avant début) se lit dans le document, sous sa forme sérialisée
	if err := json.Unmarshal([]byte(`[{"xuid":"11","team":0,"presence":[{"from":0,"to":500},{"from":900,"to":800}]},{"xuid":"","bot":true}]`), &doc.Roster); err != nil {
		t.Fatal(err)
	}
	in := inputFromDocument(doc, roles)
	if in.ClockOffsetMs != 600 || in.FrameMs != 33 || !in.KillsScore || in.TargetScore != 50 {
		t.Errorf("entrée : %+v", in)
	}
	if len(in.Roster) != 1 || len(in.Roster[0].Presence) != 1 {
		t.Errorf("roster : un bot n'est pas rendu, et un intervalle vide est écarté : %+v", in.Roster)
	}
	// Tracks : bornes à défaut des points
	if tr := in.Tracks[0]; tr.Start != 5 || tr.End != 90 {
		t.Errorf("bornes de la vie : %+v", tr)
	}
	if len(in.Eliminations) != 1 || !in.Eliminations[0].Headshot {
		t.Errorf("éliminations : %+v", in.Eliminations)
	}
	if len(in.Medals) != 1 || in.Medals[0].Flags != detector.MedalGesture|detector.MedalPrecision {
		t.Errorf("une médaille sans classe n'est pas transmise : %+v", in.Medals)
	}
	if len(in.ScoreActions) != 1 || in.ScoreActions[0].Kind != detector.ObjectiveFlagCapture {
		t.Errorf("actions de score : %+v", in.ScoreActions)
	}
	if len(in.TeamScores) != 1 || in.TeamScores[0].Team != 1 {
		t.Errorf("une série sans camp ne se rattache à rien : %+v", in.TeamScores)
	}
	if !in.PrecisionWeapons["0xAAAAAAAA00000001"] || in.PrecisionWeapons["0xBBBBBBBB00000002"] {
		t.Errorf("armes de précision : %+v", in.PrecisionWeapons)
	}
	// sans coup d'envoi lu, aucun décalage ; un mode à zones ne fait pas marquer les éliminations
	doc.OriginMs = nil
	doc.ZoneStates = []replay.ZoneState{{}}
	in = inputFromDocument(doc, nil)
	if in.ClockOffsetMs != 0 || in.KillsScore || in.PrecisionWeapons["0xAAAAAAAA00000001"] {
		t.Errorf("sans origine, mode à zones, sans rôles : %+v", in)
	}
}

// Un porteur du crâne arrêté est un acte d'objectif ; le contrôle de la balle et son ramassage n'en sont pas.
func TestInputFromDocument_CraneLePorteurArrete(t *testing.T) {
	doc := &replay.ReplayDocument{ScoreActions: []replay.ScoreAction{
		{T: 10, XUID: "11", Name: "carrierKilledPlayerResponse"},
		{T: 20, XUID: "11", Name: "ballControlResponse"},
		{T: 30, XUID: "11", Name: "ballPickedUpCarrierPersonalScoreResponse"},
	}}
	in := inputFromDocument(doc, nil)
	if len(in.ScoreActions) != 1 || in.ScoreActions[0].Kind != detector.ObjectiveCarrierKill || in.ScoreActions[0].T != 10 {
		t.Errorf("actes d'objectif du crâne : %+v", in.ScoreActions)
	}
}

func boolPtr(b bool) *bool { return &b }

// Le rôle « précision » du détecteur est celui que le registre canonique des armes donne à ses armes de
// précision : un renommage du rôle casserait le tir de précision sans bruit.
func TestRolePrecisionEstCeluiDuRegistre(t *testing.T) {
	roles := weapons.RolesByKey()
	n := 0
	for key, role := range roles {
		if role == weaponRolePrecision && strings.HasPrefix(key, "hinf_") {
			n++
		}
	}
	if n < 2 {
		t.Fatalf("%d armes de rôle %q chez Halo Infinite, attendu au moins le sniper et le fusil électrique", n, weaponRolePrecision)
	}
	if roles["hinf_s7_sniper"] != weaponRolePrecision {
		t.Errorf("le S7 Sniper a le rôle %q", roles["hinf_s7_sniper"])
	}
}

// empreintes range, par révision du détecteur, l'empreinte des tables de classes de ce paquet. Changer une
// catégorie de médaille, une liste de réactions ou de précision, ou une action d'objectif sans monter
// detector.Revision fait rougir TestEmpreinteDesTablesDeClasses.
var empreintes = map[int]string{
	1: "30bdbc7e495b82be",
	2: "30bdbc7e495b82be",
	3: "30bdbc7e495b82be",
	4: "63f68c60998bf4b1",
}

func empreinteDesTables() string {
	var lines []string
	for name, cat := range medalCategories {
		lines = append(lines, "m:"+name+"="+cat)
	}
	for name := range reactionMedals {
		lines = append(lines, "r:"+name)
	}
	for name := range precisionMedals {
		lines = append(lines, "p:"+name)
	}
	for name, kind := range objectiveKinds {
		lines = append(lines, fmt.Sprintf("o:%s=%d", name, kind))
	}
	lines = append(lines, "w:"+weaponRolePrecision)
	sort.Strings(lines)
	sum := sha256.Sum256([]byte(strings.Join(lines, "\n")))
	return hex.EncodeToString(sum[:8])
}

func TestEmpreinteDesTablesDeClasses(t *testing.T) {
	want, ok := empreintes[detector.Revision]
	if !ok {
		t.Fatalf("Revision = %d : ajouter l'empreinte %q à `empreintes`", detector.Revision, empreinteDesTables())
	}
	if got := empreinteDesTables(); got != want {
		t.Fatalf("les tables de classes ont changé (empreinte %s, attendue %s pour la révision %d) : monter "+
			"highlights.Revision, puis ajouter la nouvelle empreinte", got, want, detector.Revision)
	}
}

func TestLesTablesDeReactionEtDePrecisionSontConnues(t *testing.T) {
	for _, tab := range []map[string]bool{reactionMedals, precisionMedals} {
		for name := range tab {
			if _, ok := medalCategories[name]; !ok {
				t.Errorf("la médaille %q n'est pas dans la table des catégories", name)
			}
		}
	}
	if !slices.Contains([]string{"style", "skill", "mode", "proficiency", "spree", "multikill"}, medalCategories[medalPerfect]) {
		t.Error("catégorie de Perfect inattendue")
	}
}

func TestInputFromDocument_EtatALInstant(t *testing.T) {
	team0, team1 := 0, 1
	place, eight := 7, 8
	doc := &replay.ReplayDocument{
		Coverage: &replay.Coverage{OriginResolved: true},
		Roster: []replay.RosterEntry{
			{XUID: "11", Team: &team0}, {XUID: "", Bot: true, FilmIndex: 7, Team: &team1}, {XUID: "", Bot: true, FilmIndex: 8},
		},
		Eliminations: []replay.Elimination{
			{T: 10, XUID: "11", Victim: "22"},
			{T: 20, Place: &place, Victim: "11"},
			{T: 30, Place: &eight}, // bot que le roster ne place pas dans un camp
		},
		ScoreTimeline: &replay.ScoreTimeline{Players: []replay.PlayerScore{{
			XUID:    "11",
			Kills:   replay.ScoreSeries{Total: []replay.ScoreTick{{T: 10, V: 1}, {T: 50, V: 2}}},
			Deaths:  replay.ScoreSeries{Total: []replay.ScoreTick{{T: 20, V: 1}}},
			Assists: replay.ScoreSeries{},
		}}},
	}
	in := inputFromDocument(doc, nil)
	if in.ScoreUntrusted {
		t.Error("origine résolue : le score est digne de confiance")
	}
	if in.Eliminations[0].BotTeam != nil || in.Eliminations[2].BotTeam != nil {
		t.Errorf("un tueur humain ou un bot sans camp n'a pas de camp de bot : %+v", in.Eliminations)
	}
	if bt := in.Eliminations[1].BotTeam; bt == nil || *bt != 1 {
		t.Errorf("le tueur bot de l'index 7 est du camp 1 : %v", bt)
	}
	if len(in.Counters) != 1 || in.Counters[0].XUID != "11" || len(in.Counters[0].Kills) != 2 || len(in.Counters[0].Assists) != 0 {
		t.Errorf("compteurs du joueur publié mal rangés : %+v", in.Counters)
	}
}

func TestInputFromDocument_HorlogeNonRecalee(t *testing.T) {
	doc := &replay.ReplayDocument{Coverage: &replay.Coverage{OriginResolved: false}}
	if !inputFromDocument(doc, nil).ScoreUntrusted {
		t.Error("origine non résolue et absente : le score n'est pas digne de confiance")
	}
	origin := int64(10)
	doc.OriginMs = &origin
	if inputFromDocument(doc, nil).ScoreUntrusted {
		t.Error("origine portée par le document : le score est digne de confiance")
	}
}
