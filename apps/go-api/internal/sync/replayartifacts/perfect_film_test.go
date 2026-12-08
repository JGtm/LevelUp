package replayartifacts

// perfect_film_test.go — D-19 : les éliminations parfaites du badge viennent du film quand il est
// lisible, du tableau final tel que la base le donne sinon. Sans base.

import (
	"testing"

	"levelup/go-api/internal/analysis"
	"levelup/go-api/internal/domain"

	"github.com/JGtm/halo-infinite-film-decoder/replay"
)

// pfMedailles : le calque des médailles lu, `parfaites` éliminations parfaites par joueur.
func pfMedailles(doc *replay.ReplayDocument, parfaites map[string]int) {
	n := 0
	for xuid, c := range parfaites {
		for range c {
			doc.Medals = append(doc.Medals, replay.Medal{T: 300 + n, XUID: xuid, Name: medailleParfaite})
			n++
		}
	}
	doc.Medals = append(doc.Medals, replay.Medal{T: 100, XUID: "a", Name: "Double Kill"})
	if doc.Coverage == nil {
		doc.Coverage = &replay.Coverage{}
	}
	doc.Coverage.Medals = &replay.MedalCoverage{Decoded: len(doc.Medals), Published: len(doc.Medals)}
}

func TestPerfectKillsDuFilm_Lisibilite(t *testing.T) {
	lu := rlDocument()
	pfMedailles(lu, map[string]int{"a": 2, "b": 1})
	ecarte := rlDocument()
	pfMedailles(ecarte, map[string]int{"a": 2})
	ecarte.Coverage.Medals.Decoded++
	ecarte.Coverage.Medals.AfterEnd++
	sansCalque := rlDocument() // le calque n'a pas été lu : Coverage.Medals absent
	sansNom := rlDocument()
	pfMedailles(sansNom, map[string]int{"a": 2})
	sansNom.Coverage.Medals.UnknownName = 1
	sansXUID := rlDocument()
	pfMedailles(sansXUID, map[string]int{"a": 2, "": 3})

	cas := []struct {
		nom     string
		doc     *replay.ReplayDocument
		lisible bool
		a, b    int
	}{
		{"film lisible", lu, true, 2, 1},
		{"médaille écartée : le compte n'est plus une mesure", ecarte, false, 0, 0},
		{"médaille sans nom lisible : peut être une parfaite", sansNom, false, 0, 0},
		{"médaille sans xuid ignorée", sansXUID, true, 2, 0},
		{"calque des médailles non lu", sansCalque, false, 0, 0},
		{"document absent", nil, false, 0, 0},
	}
	for _, c := range cas {
		m, ok := PerfectKillsDuFilm(c.doc)
		if ok != c.lisible || m["a"] != c.a || m["b"] != c.b {
			t.Errorf("%s : lisible %v a=%d b=%d, attendu %v a=%d b=%d", c.nom, ok, m["a"], m["b"], c.lisible, c.a, c.b)
		}
	}
}

// pfTableau : A a plus de frags, B moins de morts ; seules les éliminations parfaites départagent.
// La base donne une élimination parfaite à B : sans le film, B est MVP et A LVP.
func pfTableau() []domain.ScoreboardRaw {
	return []domain.ScoreboardRaw{
		{XUID: "a", Kills: 10, Deaths: 5},
		{XUID: "b", Kills: 8, Deaths: 2, PerfectKills: 1},
	}
}

func pfDerniereTranche(t *testing.T, doc *replay.ReplayDocument) (mvp, lvp string) {
	t.Helper()
	b := ProjeterRoles("m1", doc, MatchRoles{Ident: lsIdentite(), Tableau: pfTableau()})
	if !b.Measured || len(b.Slices) == 0 {
		t.Fatalf("passe non mesurée (%q)", b.Reason)
	}
	s := b.Slices[len(b.Slices)-1]
	return s.MVPXUID, s.LVPXUID
}

func TestProjeterRoles_ParfaitesDuFilmChangentLaDerniereTranche(t *testing.T) {
	if ext := analysis.ComputeMVPLVP(pfTableau()); ext.MVPXUID != "b" || ext.LVPXUID != "a" {
		t.Fatalf("tableau de la base : MVP %q LVP %q, attendu b et a (la mise en scène du test)", ext.MVPXUID, ext.LVPXUID)
	}
	// Film lisible : A deux parfaites, B une. Les rôles s'inversent.
	doc := rlDocument()
	pfMedailles(doc, map[string]int{"a": 2, "b": 1})
	if mvp, lvp := pfDerniereTranche(t, doc); mvp != "a" || lvp != "b" {
		t.Errorf("film lisible : dernière tranche MVP %q LVP %q, attendu a et b", mvp, lvp)
	}
	// Film illisible : le repli est le tableau de la base, donc le badge d'avant.
	if mvp, lvp := pfDerniereTranche(t, rlDocument()); mvp != "b" || lvp != "a" {
		t.Errorf("film illisible : dernière tranche MVP %q LVP %q, attendu le repli b et a", mvp, lvp)
	}
}

// Le tableau reçu n'est jamais modifié : la projection travaille sur une copie.
func TestAppliquerParfaitesDuFilm_NeModifiePasLeTableauRecu(t *testing.T) {
	doc := rlDocument()
	pfMedailles(doc, map[string]int{"a": 2})
	tableau := pfTableau()
	rendu := appliquerParfaitesDuFilm(tableau, doc)
	if tableau[1].PerfectKills != 1 || rendu[0].PerfectKills != 2 || rendu[1].PerfectKills != 0 {
		t.Errorf("reçu %+v, rendu %+v : attendu le reçu intact et le film appliqué (b à zéro, sans médaille)", tableau, rendu)
	}
}

// Le résumé d'usage range les comptes du film : zéro compris pour une ligne existante, une ligne
// neuve pour un joueur qui en a et n'en avait pas ; film illisible = NULL partout et drapeau faux.
func TestAttacherMesuresLevelUp_ParfaitesDuFilm(t *testing.T) {
	doc := rlDocument()
	pfMedailles(doc, map[string]int{"a": 2, "c": 1})
	s := &replay.UsageSummary{Players: []replay.UsagePlayerSummary{{XUID: "a"}, {XUID: "b"}}}
	lu := AttacherMesuresLevelUp(s, doc, EntreesMesuresUsage{})
	if !lu.PerfectRead {
		t.Fatal("PerfectRead faux : le film est lisible")
	}
	if valeur(lu.Players["a"].PerfectKills) != 2 || valeur(lu.Players["b"].PerfectKills) != 0 {
		t.Errorf("a=%d b=%d, attendu 2 et 0 (zéro mesuré, pas NULL)",
			valeur(lu.Players["a"].PerfectKills), valeur(lu.Players["b"].PerfectKills))
	}
	if valeur(lu.Players["c"].PerfectKills) != 1 || len(s.Players) != 3 {
		t.Errorf("c=%d, %d lignes : attendu une ligne neuve pour c avec 1", valeur(lu.Players["c"].PerfectKills), len(s.Players))
	}

	illisible := &replay.UsageSummary{Players: []replay.UsagePlayerSummary{{XUID: "a"}}}
	lu = AttacherMesuresLevelUp(illisible, rlDocument(), EntreesMesuresUsage{})
	if lu.PerfectRead || lu.Players["a"].PerfectKills != nil {
		t.Errorf("film illisible : PerfectRead %v, a=%v, attendu faux et NULL", lu.PerfectRead, lu.Players["a"].PerfectKills)
	}
}
