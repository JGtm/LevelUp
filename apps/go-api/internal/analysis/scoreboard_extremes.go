// Package analysis — scoreboard_extremes.go : détection MVP et LVP d'un match.
//
// Calcul PONDÉRÉ sur les onze colonnes de [mvpColumns] : dans chaque colonne, le meilleur joueur
// humain reçoit le poids de la colonne en points « meilleur », le moins bon en points « moins bon ».
// MVP = plus de points « meilleur », LVP = plus de points « moins bon », au moins [mvpMinPoints]
// chacun. Les bots ([IsMVPCandidate] faux) sont exclus.
package analysis

import (
	"fmt"
	"math"
	"strings"

	"levelup/go-api/internal/domain"
)

// ScoreboardExtremes contient les XUID du MVP et du LVP.
// Les deux champs sont vides si moins de 2 joueurs humains ou si aucun
// joueur n'atteint le seuil minimum de points (mvpMinPoints).
type ScoreboardExtremes struct {
	MVPXUID string
	LVPXUID string
}

// mvpMinPoints est le nombre minimum de points pondérés « meilleur » (ou « moins bon ») pour
// qu'un joueur soit désigné MVP (ou LVP).
const mvpMinPoints = 2

// mvpColumn est une colonne du calcul : son nom (empreinte seulement), son sens et son poids.
// value rend NaN pour une valeur absente : la colonne l'ignore, et une colonne sans aucune valeur
// ne compte pas.
type mvpColumn struct {
	name     string
	inverted bool // plus bas = mieux
	weight   int
	value    func(domain.ScoreboardRaw) float64
}

// mvpColumns : LA table des colonnes du badge. Toute règle qui doit concorder avec le badge
// (rôles par tranche de analysis/roletimeline) lit son empreinte par [MVPLVPRulesFingerprint].
var mvpColumns = []mvpColumn{
	{StatLabelKills, false, 2, func(r domain.ScoreboardRaw) float64 { return float64(mvpKills(r)) }},
	{StatLabelDeaths, true, 2, func(r domain.ScoreboardRaw) float64 { return float64(r.Deaths) }},
	{StatLabelAssists, false, 1, func(r domain.ScoreboardRaw) float64 { return float64(r.Assists) }},
	{StatLabelKDA, false, 3, func(r domain.ScoreboardRaw) float64 { return floatOrNaN(r.KDA) }},
	{StatLabelAccuracy, false, 1, func(r domain.ScoreboardRaw) float64 { return floatOrNaN(r.Accuracy) }},
	{"personal_score", false, 3, func(r domain.ScoreboardRaw) float64 { return floatOrNaN(r.PersonalScore) }},
	{"damage_dealt", false, 2, func(r domain.ScoreboardRaw) float64 { return floatOrNaN(r.DamageDealt) }},
	{"damage_taken", true, 2, func(r domain.ScoreboardRaw) float64 { return floatOrNaN(r.DamageTaken) }},
	{"headshot_kills", false, 1, func(r domain.ScoreboardRaw) float64 { return intOrNaN(r.HeadshotKills) }},
	{"max_killing_spree", false, 1, func(r domain.ScoreboardRaw) float64 { return intOrNaN(r.MaxKillingSpree) }},
	{"perfect_kills", false, 1, func(r domain.ScoreboardRaw) float64 { return float64(r.PerfectKills) }},
}

// MVPLVPRulesFingerprint rend l'empreinte des règles du badge : seuil, puis chaque colonne avec son
// sens (+ plus haut = mieux, - plus bas = mieux) et son poids, dans l'ordre de la table. Un calcul
// qui doit rester égal au badge fige cette chaîne dans un test et monte sa révision quand elle change.
func MVPLVPRulesFingerprint() string {
	var b strings.Builder
	fmt.Fprintf(&b, "min=%d", mvpMinPoints)
	for _, c := range mvpColumns {
		sens := "+"
		if c.inverted {
			sens = "-"
		}
		fmt.Fprintf(&b, ";%s:%s%d", c.name, sens, c.weight)
	}
	return b.String()
}

// IsMVPCandidate dit si une ligne du tableau des scores concourt au badge : tout joueur dont le
// xuid n'est pas celui d'un bot (préfixe "bid("). Seul prédicat des humains du badge, partagé avec
// les rôles par tranche.
func IsMVPCandidate(xuid string) bool {
	return !strings.HasPrefix(xuid, "bid(")
}

// ComputeMVPLVP désigne le MVP (plus de points « meilleur ») et le LVP (plus de points
// « moins bon ») parmi les joueurs humains du tableau des scores. Colonnes, sens et poids :
// [mvpColumns]. La colonne des frags est ajustée par mvpKills (frags bruts moins assassinat,
// charge spartane et coup au sol) : seule la valeur de départage change, pas les frags affichés.
// Quand le même joueur serait MVP et LVP, il reste LVP et le MVP revient au suivant.
func ComputeMVPLVP(scoreboard []domain.ScoreboardRaw) ScoreboardExtremes {
	humans := humanPlayers(scoreboard)
	if len(humans) < 2 {
		return ScoreboardExtremes{}
	}

	cols := scoreboardColumns(humans)
	bestCount := make([]int, len(humans))
	worstCount := make([]int, len(humans))

	for _, c := range cols {
		minV, maxV := colMinMax(c.vals)
		if math.IsNaN(minV) || minV == maxV {
			continue
		}
		for i, v := range c.vals {
			if math.IsNaN(v) {
				continue
			}
			best := maxV
			worst := minV
			if c.inverted {
				best, worst = minV, maxV
			}
			switch v {
			case best:
				bestCount[i] += c.weight
			case worst:
				worstCount[i] += c.weight
			}
		}
	}

	mvp := pickBest(humans, bestCount, mvpMinPoints)
	lvp := pickBest(humans, worstCount, mvpMinPoints)
	if mvp != "" && lvp != "" && mvp == lvp {
		mvp = pickBestExcluding(humans, bestCount, mvpMinPoints, lvp)
	}
	return ScoreboardExtremes{MVPXUID: mvp, LVPXUID: lvp}
}

// ---------------------------------------------------------------------------
// Helpers internes
// ---------------------------------------------------------------------------

type scoreboardCol struct {
	vals     []float64
	inverted bool
	weight   int
}

// mvpKills retourne le nombre de frags retenu pour DÉPARTAGER le MVP/LVP :
// frags bruts moins les mécaniques de kill exclues (assassinat, charge spartane
// / shoulder_bash, coup au sol / ground_pound). Ces mécaniques ne reflètent pas
// la performance de tir qui doit peser dans le badge MVP/LVP.
//
// N'affecte QUE la valeur de départage : les frags par-match affichés ailleurs
// (colonne Frags du scoreboard) restent inchangés. Title-agnostic : ces trois
// champs sont nil hors Halo 5 (Infinite ne les fournit pas) → aucun effet sur
// Infinite. Le résultat est borné à 0 (défense en profondeur contre une donnée
// incohérente où la somme des mécaniques dépasserait les frags bruts).
func mvpKills(r domain.ScoreboardRaw) int {
	k := r.Kills - intPtrOrZero(r.AssassinationKills) -
		intPtrOrZero(r.ShoulderBashKills) - intPtrOrZero(r.GroundPoundKills)
	if k < 0 {
		return 0
	}
	return k
}

// intPtrOrZero déréférence un *int nullable en retournant 0 si nil.
func intPtrOrZero(p *int) int {
	if p == nil {
		return 0
	}
	return *p
}

func floatOrNaN(p *float64) float64 {
	if p == nil {
		return math.NaN()
	}
	return *p
}

func intOrNaN(p *int) float64 {
	if p == nil {
		return math.NaN()
	}
	return float64(*p)
}

func humanPlayers(rows []domain.ScoreboardRaw) []domain.ScoreboardRaw {
	out := make([]domain.ScoreboardRaw, 0, len(rows))
	for _, r := range rows {
		if IsMVPCandidate(r.XUID) {
			out = append(out, r)
		}
	}
	return out
}

// scoreboardColumns rend les valeurs de chaque colonne de [mvpColumns], dans l'ordre des lignes.
func scoreboardColumns(rows []domain.ScoreboardRaw) []scoreboardCol {
	out := make([]scoreboardCol, 0, len(mvpColumns))
	for _, c := range mvpColumns {
		vals := make([]float64, len(rows))
		for i, r := range rows {
			vals[i] = c.value(r)
		}
		out = append(out, scoreboardCol{vals: vals, inverted: c.inverted, weight: c.weight})
	}
	return out
}

func colMinMax(vals []float64) (min, max float64) {
	min, max = math.NaN(), math.NaN()
	for _, v := range vals {
		if math.IsNaN(v) {
			continue
		}
		if math.IsNaN(min) || v < min {
			min = v
		}
		if math.IsNaN(max) || v > max {
			max = v
		}
	}
	return
}

func pickBest(humans []domain.ScoreboardRaw, counts []int, minCount int) string {
	bestIdx, bestVal := -1, 0
	for i, c := range counts {
		if c > bestVal {
			bestVal = c
			bestIdx = i
		}
	}
	if bestIdx < 0 || bestVal < minCount {
		return ""
	}
	return humans[bestIdx].XUID
}

func pickBestExcluding(humans []domain.ScoreboardRaw, counts []int, minCount int, excludeXUID string) string {
	bestIdx, bestVal := -1, 0
	for i, c := range counts {
		if humans[i].XUID == excludeXUID {
			continue
		}
		if c > bestVal {
			bestVal = c
			bestIdx = i
		}
	}
	if bestIdx < 0 || bestVal < minCount {
		return ""
	}
	return humans[bestIdx].XUID
}
