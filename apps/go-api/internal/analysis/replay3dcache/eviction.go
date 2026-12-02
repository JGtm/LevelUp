package replay3dcache

import (
	"sort"
	"strings"
	"time"
)

// EvictionPlan est le résultat de PlanEviction.
type EvictionPlan struct {
	// Keys liste les cartes à supprimer, dans l'ordre : la plus anciennement ouverte d'abord.
	Keys []string
	// FreedBytes est la somme des tailles des cartes de Keys.
	FreedBytes int64
	// Satisfied vaut true quand le cache repasse sous le plafond une fois Keys supprimées.
	// Il vaut false quand même supprimer toutes les cartes supprimables ne suffit pas
	// (bibliothèques, carte ouverte et cartes ouvertes depuis moins de [ProtectedWindow] au-dessus
	// du plafond) : Keys porte alors toutes les cartes supprimables et l'appelant décide de la suite.
	Satisfied bool
}

// PlanEviction choisit les cartes à supprimer pour ramener la place totale de entries sous
// capBytes (égalité au plafond comprise : le plafond est atteignable, pas dépassable). now est
// l'instant présent, que la fenêtre de protection compare aux dates d'ouverture ; window est la durée de cette
// fenêtre, [ProtectedWindow] quand un autre serveur partage le dossier, zéro (aucune protection) sinon.
//
// Règles :
//   - la carte ouverte il y a le plus longtemps part la première, l'ouverture étant la plus récente
//     de celle de l'index et de celle du fichier commun ([Entry.Opened]) ; à instant égal, l'ordre des
//     clés tranche, de sorte que le résultat ne dépend pas de l'ordre de entries ;
//   - une carte ouverte depuis moins de window n'est jamais proposée, quel que soit le
//     serveur qui l'a ouverte (une date dans le futur, d'une horloge en avance, protège aussi) ; une
//     fenêtre nulle ou négative ne protège rien ;
//   - la carte de clé openKey (vide = aucune) n'est jamais proposée ;
//   - une bibliothèque commune n'est jamais proposée ;
//   - une carte sans taille ne libère rien et n'est jamais proposée ;
//   - un plafond négatif vaut zéro ;
//   - on s'arrête dès que le total repasse sous le plafond.
//
// entries n'est pas modifié. Aucune erreur : un plafond inatteignable se lit dans Satisfied.
func PlanEviction(entries []Entry, capBytes int64, openKey string, now time.Time, window time.Duration) EvictionPlan {
	capBytes = max(capBytes, 0)

	var total int64
	for _, e := range entries {
		total += entrySize(e)
	}
	if total <= capBytes {
		return EvictionPlan{Satisfied: true}
	}

	var plan EvictionPlan
	for _, e := range evictable(entries, openKey, now, window) {
		if total <= capBytes {
			break
		}
		size := entrySize(e)
		plan.Keys = append(plan.Keys, e.Key)
		plan.FreedBytes += size
		total -= size
	}
	plan.Satisfied = total <= capBytes
	return plan
}

// OldestFirst rend les clés des cartes de entries, la plus anciennement ouverte d'abord, sans tenir compte de la
// fenêtre de protection : l'ordre que l'état d'ensemble montre. Une bibliothèque et une carte sans taille n'y sont
// pas.
func OldestFirst(entries []Entry) []string {
	sorted := oldestFirst(entries, "")
	keys := make([]string, len(sorted))
	for i, e := range sorted {
		keys[i] = e.Key
	}
	return keys
}

// evictable rend les cartes supprimables, de la plus anciennement ouverte à la plus récente : celles que ni la
// carte ouverte ni la fenêtre de protection n'écartent.
func evictable(entries []Entry, openKey string, now time.Time, window time.Duration) []Entry {
	all := oldestFirst(entries, openKey)
	out := all[:0]
	for _, e := range all {
		if !protected(e, now, window) {
			out = append(out, e)
		}
	}
	return out
}

// oldestFirst rend les cartes de taille non nulle, hors la carte de clé openKey, de la plus anciennement ouverte à
// la plus récente.
func oldestFirst(entries []Entry, openKey string) []Entry {
	out := make([]Entry, 0, len(entries))
	for _, e := range entries {
		if e.Kind != KindMap || entrySize(e) == 0 {
			continue
		}
		if openKey != "" && e.Key == openKey {
			continue
		}
		out = append(out, e)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if !out[i].Opened().Equal(out[j].Opened()) {
			return out[i].Opened().Before(out[j].Opened())
		}
		return strings.Compare(out[i].Key, out[j].Key) < 0
	})
	return out
}

// protected dit si la carte a été ouverte depuis moins de window. Une carte jamais ouverte ne l'est pas ; sans
// fenêtre (window <= 0), aucune carte ne l'est, pas même celle dont la date est dans le futur.
func protected(e Entry, now time.Time, window time.Duration) bool {
	opened := e.Opened()
	return window > 0 && !opened.IsZero() && now.Sub(opened) < window
}

// entrySize est la taille d'une entrée, bornée à zéro par le bas.
func entrySize(e Entry) int64 {
	return max(e.SizeBytes, 0)
}
