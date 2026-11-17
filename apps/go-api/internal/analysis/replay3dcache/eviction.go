package replay3dcache

import (
	"sort"
	"strings"
)

// EvictionPlan est le résultat de PlanEviction.
type EvictionPlan struct {
	// Keys liste les cartes à supprimer, dans l'ordre : la plus anciennement ouverte d'abord.
	Keys []string
	// FreedBytes est la somme des tailles des cartes de Keys.
	FreedBytes int64
	// Satisfied vaut true quand le cache repasse sous le plafond une fois Keys supprimées.
	// Il vaut false quand même supprimer toutes les cartes supprimables ne suffit pas
	// (bibliothèques et carte ouverte au-dessus du plafond) : Keys porte alors toutes les
	// cartes supprimables et l'appelant décide de la suite.
	Satisfied bool
}

// PlanEviction choisit les cartes à supprimer pour ramener la place totale de entries sous
// capBytes (égalité au plafond comprise : le plafond est atteignable, pas dépassable).
//
// Règles :
//   - la carte ouverte il y a le plus longtemps part la première ; à instant égal, l'ordre des
//     clés tranche, de sorte que le résultat ne dépend pas de l'ordre de entries ;
//   - la carte de clé openKey (vide = aucune) n'est jamais proposée ;
//   - une bibliothèque commune n'est jamais proposée ;
//   - une carte sans taille ne libère rien et n'est jamais proposée ;
//   - un plafond négatif vaut zéro ;
//   - on s'arrête dès que le total repasse sous le plafond.
//
// entries n'est pas modifié. Aucune erreur : un plafond inatteignable se lit dans Satisfied.
func PlanEviction(entries []Entry, capBytes int64, openKey string) EvictionPlan {
	capBytes = max(capBytes, 0)

	var total int64
	for _, e := range entries {
		total += entrySize(e)
	}
	if total <= capBytes {
		return EvictionPlan{Satisfied: true}
	}

	var plan EvictionPlan
	for _, e := range evictable(entries, openKey) {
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

// evictable rend les cartes supprimables, de la plus anciennement ouverte à la plus récente.
func evictable(entries []Entry, openKey string) []Entry {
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
		if !out[i].LastOpened.Equal(out[j].LastOpened) {
			return out[i].LastOpened.Before(out[j].LastOpened)
		}
		return strings.Compare(out[i].Key, out[j].Key) < 0
	})
	return out
}

// entrySize est la taille d'une entrée, bornée à zéro par le bas.
func entrySize(e Entry) int64 {
	return max(e.SizeBytes, 0)
}
