// Package halo_infinite — citations_custom.go : les fonctions custom du moteur citations.
//
// Port Go de src/analysis/citations/custom_rules.py.
// 0 accès DB — toutes les données arrivent via domain.CitationContext.
package halo_infinite

import (
	"strings"

	"levelup/go-api/internal/analysis"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/domain/highlightevent"
)

// init enregistre DispatchCustom auprès du moteur citations canonical
// (P5.4) — évite l'import cycle analysis → halo_infinite.
func init() {
	analysis.RegisterCustomDispatcher(DispatchCustom)
}

// customFunctions : le registre nom de custom_function -> règle. Une table plutôt qu'un switch :
// chaque citation custom ajoute une entrée, sans faire croître la complexité du routage.
var customFunctions = map[string]func(domain.CitationContext) int{
	"compute_bulldozer":          computeBulldozer,
	"compute_wins_ctf":           computeWinsCTF,
	"compute_wins_firefight":     computeWinsFirefight,
	"compute_wins_slayer":        computeWinsSlayer,
	"compute_wins_strongholds":   computeWinsStrongholds,
	"compute_wins_assault":       computeWinsAssault,
	"compute_first_strike":       computeFirstStrike,
	"compute_wonderful_toys":     computeWonderfulToys,
	"compute_annexion_forcee":    computeAnnexionForcee,
	"compute_flag_em_down":       computeFlagEmDown,
	"compute_hijack":             computeHijack,
	"compute_vandalism":          computeVandalism,
	"compute_wraith_destroyer":   computeWraithDestroyer,
	"compute_mongoose_destroyer": computeMongooseDestroyer,
	"compute_warthog_destroyer":  computeWarthogDestroyer,
}

// DispatchCustom route vers la bonne fonction par nom de custom_function ; un nom inconnu vaut 0.
// P5.4 (ADR 0012) : public car appelé depuis `analysis/citations_engine.go`
// (pont vers les règles citations Halo-only).
func DispatchCustom(fnName string, ctx domain.CitationContext) int {
	if fn, ok := customFunctions[fnName]; ok {
		return fn(ctx)
	}
	return 0
}

// computeBulldozer : KDA > 8 en Slayer/Assassin hors firefight/BTB.
func computeBulldozer(ctx domain.CitationContext) int {
	if ctx.IsFirefight {
		return 0
	}
	if ctx.Stats["kda"] <= 8 {
		return 0
	}
	if isBigTeam(ctx) || !isSlayerMode(ctx) {
		return 0
	}
	return 1
}

// computeWinsCTF : victoire en CTF.
func computeWinsCTF(ctx domain.CitationContext) int {
	return winIn(ctx, isCTFMode)
}

// computeWinsFirefight : victoire en Firefight.
func computeWinsFirefight(ctx domain.CitationContext) int {
	return winIn(ctx, isFirefightMode)
}

// computeWinsSlayer : victoire en Slayer/Assassin.
func computeWinsSlayer(ctx domain.CitationContext) int {
	return winIn(ctx, isSlayerMode)
}

// computeWinsStrongholds : victoire en Strongholds/Bases.
func computeWinsStrongholds(ctx domain.CitationContext) int {
	return winIn(ctx, isStrongholdsMode)
}

// computeAnnexionForcee : séries de 3 captures de zone du joueur, sans mort du joueur entre elles.
// Utilise highlight_events si disponibles ET si le match est une partie de Bases, sinon
// fallback sur awards["zone_captured"] / 3. Hors Bases, un temps fort « mode » n'est pas une
// capture de zone. Seuls les temps forts du joueur comptent : les événements chargés sont ceux de
// tout le match, et les captures ou les morts des autres joueurs n'entrent ni dans sa série ni ne la
// coupent. Une capture = un instant : un temps fort écrit deux fois (forme sans code puis forme
// avec code, ou recopie d'un rejeu) ne compte qu'une fois.
func computeAnnexionForcee(ctx domain.CitationContext) int {
	if len(ctx.Events) > 0 && isStrongholdsMode(ctx) {
		streak := 0
		total := 0
		vues := make(map[int64]struct{})
		for _, e := range ctx.Events {
			if e.XUID != ctx.PlayerXUID {
				continue
			}
			switch e.EventType {
			case highlightevent.EventTypeMode:
				if _, deja := vues[e.TimeMS]; deja {
					continue
				}
				vues[e.TimeMS] = struct{}{}
				streak++
				if streak%3 == 0 {
					total++
				}
			case highlightevent.EventTypeDeath:
				streak = 0
			}
		}
		return total
	}
	return ctx.Awards["zone_captured"] / 3
}

// computeFlagEmDown : arrêts de porteur de drapeau.
func computeFlagEmDown(ctx domain.CitationContext) int {
	return sumAwardsExact(ctx.Awards,
		"runner_stopped", "Porteur arrêté", "Flag Carrier Kill", "Flag Carrier Killed",
	)
}

// computeHijack : piratage de véhicule/tourelle.
func computeHijack(ctx domain.CitationContext) int {
	total := sumAwardsWithPrefix(ctx.Awards, "hijacked_")
	total += sumAwardsContaining(ctx.Awards, "hijack")
	total += sumAwardsContaining(ctx.Awards, "skyjack")
	return total
}

// computeVandalism : destruction d'objectifs ennemis.
func computeVandalism(ctx domain.CitationContext) int {
	total := sumAwardsWithPrefix(ctx.Awards, "destroyed_")
	total += sumAwardsContaining(ctx.Awards, "destroyed")
	total += sumAwardsContaining(ctx.Awards, "destruction")
	return total
}

// computeWraithDestroyer : destruction de Wraith.
func computeWraithDestroyer(ctx domain.CitationContext) int {
	return sumAwardsExact(ctx.Awards,
		"destroyed_wraith", "Wraith Destroyed", "Wraith destroyed",
	)
}

// computeMongooseDestroyer : destruction de Mongoose.
func computeMongooseDestroyer(ctx domain.CitationContext) int {
	return sumAwardsExact(ctx.Awards,
		"destroyed_mongoose", "Mongoose Destroyed", "Mongoose destroyed",
	)
}

// computeWarthogDestroyer : destruction de Warthog (standard + roquettes).
func computeWarthogDestroyer(ctx domain.CitationContext) int {
	return sumAwardsExact(ctx.Awards,
		"destroyed_warthog", "destroyed_rocket_warthog",
		"Warthog Destroyed", "Warthog destroyed",
		"Rocket Warthog Destroyed",
	)
}

// --- helpers awards ---

func sumAwardsExact(awards map[string]int, names ...string) int {
	total := 0
	for _, n := range names {
		total += awards[n]
	}
	return total
}

func sumAwardsWithPrefix(awards map[string]int, prefix string) int {
	total := 0
	for name, count := range awards {
		if strings.HasPrefix(name, prefix) {
			total += count
		}
	}
	return total
}

func sumAwardsContaining(awards map[string]int, substr string) int {
	total := 0
	for name, count := range awards {
		if strings.Contains(name, substr) {
			total += count
		}
	}
	return total
}
