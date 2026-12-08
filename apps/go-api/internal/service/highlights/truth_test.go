package highlights

import (
	"fmt"
	"sort"
	"strings"
	"testing"

	detector "levelup/go-api/internal/analysis/highlights"
	"levelup/go-api/internal/games/halo_infinite/replaylabels"

	"github.com/JGtm/halo-infinite-film-decoder/replay"
)

// truth_test.go — LA VÉRITÉ TERRAIN : les votes du user sur des moments candidats de 12 matchs et les
// treize fins de partie serrées, rejoués sur les rejeux locaux (item A.2 du plan des temps forts).
//
// Les votes sont versionnés (testdata/verite_terrain.json, matchs nommés `Mxx`). Le test lit en plus des
// DONNÉES LOCALES : la table `Mxx` -> identifiant de match (testdata/ids.local.json, ignorée par git, jamais
// versionnée) et les artefacts de rejeu du poste. Sans elles (la CI, un poste neuf) il SAUTE avec la raison.
// Aucun identifiant, nom ni xuid n'est écrit dans le dépôt : le joueur actif est retrouvé sur les votes
// eux-mêmes.
//
// Il écrit ses chiffres dans la sortie du test (`go test -v`) : les deux taux de la décision D-2.

const (
	// matchSlackS : tolérance, en secondes, pour dire qu'un moment recouvre un vote ou un instant.
	matchSlackS = 1.0
	// topMoments : D-2 juge les premiers moments du classement de chaque match.
	topMoments = 3
	// seuils de la décision D-2 : part de « bon » parmi les moments détectés ; part des « bon » retrouvés.
	seuilBonParmiDetectes = 0.70
	seuilBonRetrouves     = 0.80
)

func momentSpan(m detector.Moment) span {
	return span{from: float64(m.StartMs) / 1000, to: float64(m.EndMs)/1000 + 1}
}

type verdict struct{ bon, autre int }

// votesOver rend les votes d'un match qui recouvrent l'intervalle.
func votesOver(votes []truthVote, match string, s span) verdict {
	var v verdict
	for _, vote := range votes {
		if vote.Match != match {
			continue
		}
		from, err1 := parseClock(vote.Debut)
		to, err2 := parseClock(vote.Fin)
		if err1 != nil || err2 != nil || !s.overlaps(span{from, to + 1}) {
			continue
		}
		if vote.Vote == "bon" {
			v.bon++
		} else {
			v.autre++
		}
	}
	return v
}

// TestVeriteTerrain rejoue le détecteur sur les matchs votés et mesure les deux taux de D-2.
func TestVeriteTerrain(t *testing.T) {
	d, ok := findLocalData(t)
	if !ok {
		t.Skip("données locales absentes (testdata/ids.local.json, artefacts de rejeu du poste) : vérité terrain non rejouée")
	}
	cat, err := replaylabels.Catalogue(d.repoRoot, "halo_infinite")
	if err != nil {
		t.Fatalf("catalogue d'armes : %v", err)
	}
	roles := func(id string) string {
		family, ok := replay.FamilyOfWeaponID(id)
		if !ok {
			return ""
		}
		return cat.Roles[cat.Keys[family]]
	}
	truth := loadTruth(t)

	wanted := map[string]bool{}
	for _, v := range truth.Votes {
		wanted[v.Match] = true
	}
	for _, c := range truth.Clutch {
		wanted[c.Match] = true
	}
	for _, n := range truth.Negatifs {
		if _, ok := d.ids[n.Match]; ok {
			wanted[n.Match] = true
		}
	}
	runs := map[string]matchRun{}
	for key := range wanted {
		runs[key] = runMatch(t, d, key, roles)
	}
	active := activeXUID(t, runs, truth.Votes)

	checkInvariants(t, runs)
	precision := measurePrecision(t, truth, runs, active)
	recall := measureRecall(t, truth, runs, active)
	closes := measureCloseEnds(t, truth, runs, active)
	negatives := measureNegatives(truth.Negatifs, func(match, joueur string) ([]detector.Moment, bool) {
		run, ok := runs[match]
		xuid, known := d.players[joueur]
		if !ok || !known {
			return nil, false
		}
		return run.players[xuid], true
	})
	t.Logf("moments écartés : %d négatifs, %d confrontés au détecteur, %d sans fenêtre, %d sans rejeu ou joueur local ; "+
		"proposés quand même : %v", negatives.Total, negatives.Judged, negatives.Unjudgeable, negatives.Unreplayed, negatives.Proposed)
	for _, cle := range negatives.Proposed {
		t.Errorf("moment écarté %s proposé par le détecteur", cle)
	}

	if precision.rate < seuilBonParmiDetectes {
		t.Errorf("D-2 non tenu : %.0f %% de « bon » parmi les %d premiers moments de chaque match (seuil %.0f %%)",
			100*precision.rate, topMoments, 100*seuilBonParmiDetectes)
	}
	if recall.rate < seuilBonRetrouves {
		t.Errorf("D-2 non tenu : %.0f %% des « bon » retrouvés (seuil %.0f %%)", 100*recall.rate, 100*seuilBonRetrouves)
	}
	if closes.found != closes.total {
		t.Errorf("fins serrées marquées : %d retrouvées sur %d", closes.found, closes.total)
	}
}

// checkInvariants : de 0 à MaxMoments par joueur, classés, bornes cohérentes, aucun doublon de rang.
func checkInvariants(t *testing.T, runs map[string]matchRun) {
	t.Helper()
	max := detector.DefaultParams().MaxMoments
	players, withMoments, total := 0, 0, 0
	for key, run := range runs {
		for x, ms := range run.players {
			players++
			if len(ms) > max {
				t.Errorf("%s : %d moments pour un joueur, plafond %d", key, len(ms), max)
			}
			if len(ms) > 0 {
				withMoments++
			}
			total += len(ms)
			ids := map[string]bool{}
			for i, m := range ms {
				if m.ID == "" || ids[m.ID] || len(m.Acts) == 0 || killActs(m) != m.Kills {
					t.Errorf("%s : moment %d sans identité unique ou aux actes incohérents : %+v", key, i, m)
				}
				ids[m.ID] = true
				if m.Rank != i+1 || m.EndFrame < m.StartFrame || m.FocusFrame < m.StartFrame || m.FocusFrame > m.EndFrame ||
					len(m.Signals) == 0 || m.Kind == "" {
					t.Errorf("%s joueur %s : moment %d incohérent : %+v", key, strings.Repeat("*", 4), i, m)
				}
				if i > 0 && m.Score > ms[i-1].Score {
					t.Errorf("%s : moments non classés", key)
				}
			}
			_ = x
		}
	}
	t.Logf("invariants : %d matchs, %d joueurs lus, %d avec au moins un moment, %d moments au total",
		len(runs), players, withMoments, total)
}

type rate struct {
	rate          float64
	num, den      int
	unjudged      int
	detail        []string
	distinctRate  float64
	distinctNum   int
	distinctDenom int
}

// measurePrecision : parmi les moments du joueur actif classés dans les premiers du match, la part de ceux que
// les votes jugent « bon ». Un moment est « bon » quand les votes qui le recouvrent sont majoritairement « bon ».
// Un moment qu'aucun vote ne recouvre n'est pas jugé : il est compté à part, jamais dans le taux.
func measurePrecision(t *testing.T, truth truthFile, runs map[string]matchRun, active string) rate {
	t.Helper()
	var r rate
	var all rate
	for _, key := range truth.MatchsChoisis {
		run, ok := runs[key]
		if !ok {
			continue
		}
		for i, m := range run.players[active] {
			v := votesOver(truth.Votes, key, momentSpan(m))
			judged := v.bon+v.autre > 0
			good := v.bon > v.autre
			if judged {
				all.den++
				if good {
					all.num++
				}
			} else {
				all.unjudged++
			}
			if i >= topMoments {
				continue
			}
			label := "non jugé"
			if judged {
				r.den++
				label = "pas bon"
				if good {
					r.num++
					label = "bon"
				}
			} else {
				r.unjudged++
			}
			r.detail = append(r.detail, fmt.Sprintf("%s n°%d %s %s %s", key, m.Rank, m.Kind, clockLabel(m.StartMs), label))
		}
	}
	if r.den > 0 {
		r.rate = float64(r.num) / float64(r.den)
	}
	sort.Strings(r.detail)
	t.Logf("D-2 (1) « bon » parmi les moments détectés, %d premiers par match, joueur actif : %d sur %d jugés = %.1f %% "+
		"(%d moments sans vote, non jugés)", topMoments, r.num, r.den, 100*r.rate, r.unjudged)
	t.Logf("D-2 (1 bis) tous les moments détectés (au plus %d par match) : %d « bon » sur %d jugés = %.1f %% (%d non jugés)",
		detector.DefaultParams().MaxMoments, all.num, all.den, 100*safeRatio(all.num, all.den), all.unjudged)
	for _, line := range r.detail {
		t.Logf("   %s", line)
	}
	return r
}

// measureRecall : la part des votes « bon » que recouvre un moment détecté du joueur actif, par vote puis par
// moment distinct (les votes d'un même instant, vus sur les deux pages, ne comptent qu'une fois).
func measureRecall(t *testing.T, truth truthFile, runs map[string]matchRun, active string) rate {
	t.Helper()
	var r rate
	var missed []string
	type group struct {
		match string
		span  span
		found bool
	}
	var groups []group
	for _, v := range truth.Votes {
		if v.Vote != "bon" {
			continue
		}
		run, ok := runs[v.Match]
		if !ok {
			continue
		}
		from, _ := parseClock(v.Debut)
		to, _ := parseClock(v.Fin)
		s := span{from, to + 1}
		found := false
		for _, m := range run.players[active] {
			if momentSpan(m).overlaps(s) {
				found = true
				break
			}
		}
		r.den++
		if found {
			r.num++
		} else {
			missed = append(missed, fmt.Sprintf("%s %s", v.Match, v.Debut))
		}
		merged := false
		for i := range groups {
			if groups[i].match == v.Match && groups[i].span.overlaps(s) {
				groups[i].span = span{min(groups[i].span.from, s.from), max(groups[i].span.to, s.to)}
				groups[i].found = groups[i].found || found
				merged = true
				break
			}
		}
		if !merged {
			groups = append(groups, group{v.Match, s, found})
		}
	}
	for _, g := range groups {
		r.distinctDenom++
		if g.found {
			r.distinctNum++
		}
	}
	r.rate = safeRatio(r.num, r.den)
	r.distinctRate = safeRatio(r.distinctNum, r.distinctDenom)
	sort.Strings(missed)
	t.Logf("D-2 (2) « bon » retrouvés par un moment détecté du joueur actif : %d sur %d votes = %.1f %% ; %d sur %d "+
		"moments distincts = %.1f %%", r.num, r.den, 100*r.rate, r.distinctNum, r.distinctDenom, 100*r.distinctRate)
	t.Logf("   « bon » manqués : %s", strings.Join(missed, ", "))
	return r
}

type closeEnds struct{ found, total int }

// measureCloseEnds : les treize actes de fin de partie serrée, tous votés « bon », doivent chacun tomber dans
// un moment du joueur actif ; les deux clutchs stricts portent le signal de clutch.
func measureCloseEnds(t *testing.T, truth truthFile, runs map[string]matchRun, active string) closeEnds {
	t.Helper()
	var ce closeEnds
	for _, c := range truth.Clutch {
		run, ok := runs[c.Match]
		if !ok {
			continue
		}
		at, err := parseClock(c.Instant)
		if err != nil {
			t.Fatal(err)
		}
		ce.total++
		kind := "absent"
		for _, m := range run.players[active] {
			if momentSpan(m).overlaps(span{at, at}) && m.FocusFrame >= 0 {
				kind = string(m.Kind)
				ce.found++
				break
			}
		}
		t.Logf("fin serrée %s %s (%s) : %s", c.Cle, c.Instant, c.Vote, kind)
	}
	t.Logf("fins de partie serrées marquées retrouvées : %d sur %d", ce.found, ce.total)
	return ce
}

func clockLabel(ms int64) string {
	s := ms / 1000
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}

func safeRatio(n, d int) float64 {
	if d == 0 {
		return 0
	}
	return float64(n) / float64(d)
}

// killActs compte les éliminations parmi les actes d'un moment.
func killActs(m detector.Moment) int {
	n := 0
	for _, a := range m.Acts {
		if a.Type == detector.ActTypeKill {
			n++
		}
	}
	return n
}
