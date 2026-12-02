// Package replay3dqueue porte les règles pures de la file de préparation du rejeu 3D : l'ordre de traitement
// et la borne de la préparation automatique.
//
// Calcul pur : ni disque ni horloge. L'appelant (le service du rejeu 3D) passe les demandes en attente, rend
// leur ordre et retire celles que la borne écarte.
package replay3dqueue

import (
	"slices"
	"strings"
	"time"
)

// DefaultMaxAuto est le nombre de matchs en préparation automatique que la file garde : les dix plus
// récents. Une demande du joueur ne compte pas dans cette borne.
const DefaultMaxAuto = 10

// DefaultMaxBackground est le nombre de préparations de fond (les autres matchs d'une carte déjà construite) que
// la file garde en attente : vingt. Ce n'est pas un plafond du travail total : celui qui range le fond en remet à
// chaque fin de travail, jusqu'à ce que la carte n'ait plus de match à préparer. La borne tient la file
// (écrite en entier à chaque changement) et la page des tâches lisibles, sans retarder les matchs que la
// synchronisation apporte : ils passent devant le fond, quel que soit son nombre.
const DefaultMaxBackground = 20

// Item est une demande en attente, vue par les règles.
type Item struct {
	// Key identifie la demande de façon unique (match et qualité).
	Key string
	// Requested : la demande vient du joueur, elle passe devant toute préparation automatique.
	Requested bool
	// Background : préparation de fond, rangée parce qu'un autre match de la même carte vient d'être préparé. Elle
	// passe après toute demande du joueur et toute préparation automatique, et ne compte pas dans la borne de
	// [TrimAuto].
	Background bool
	// Seq est le numéro d'arrivée de la demande, croissant.
	Seq int64
	// Date est la date du match pour l'ordre : sa fin quand le registre la donne, sinon la date d'entrée de la
	// demande en file. L'appelant la fournit toujours ; une date nulle ne vaut jamais « la plus ancienne » : elle
	// passe pour la plus récente, de sorte qu'une demande sans date ne sort pas de la file avant les autres.
	Date time.Time
}

// Order rend les demandes dans l'ordre de traitement :
//   - les demandes du joueur d'abord, dans leur ordre d'arrivée ;
//   - puis les préparations automatiques, le match le plus récent d'abord ; à date égale, la demande arrivée la
//     première (l'ordre où le cycle de synchronisation a listé ses matchs), puis la clé, de sorte que le résultat ne
//     dépend pas de l'ordre de items ;
//   - puis les préparations de fond, selon la même règle de date.
//
// items n'est pas modifié.
func Order(items []Item) []Item {
	out := slices.Clone(items)
	slices.SortStableFunc(out, compare)
	return out
}

func compare(a, b Item) int {
	if a.Requested != b.Requested {
		if a.Requested {
			return -1
		}
		return 1
	}
	if a.Requested {
		return cmpSeqKey(a.Seq, b.Seq, a.Key, b.Key)
	}
	if a.Background != b.Background {
		if b.Background {
			return -1
		}
		return 1
	}
	if a.Date.IsZero() != b.Date.IsZero() {
		if a.Date.IsZero() {
			return -1
		}
		return 1
	}
	if !a.Date.Equal(b.Date) {
		if a.Date.After(b.Date) {
			return -1
		}
		return 1
	}
	return cmpSeqKey(a.Seq, b.Seq, a.Key, b.Key)
}

func cmpSeqKey(sa, sb int64, ka, kb string) int {
	switch {
	case sa < sb:
		return -1
	case sa > sb:
		return 1
	}
	return strings.Compare(ka, kb)
}

// TrimAuto rend les clés des préparations automatiques que la borne max écarte : au-delà des max matchs les
// plus récents (selon [Order]), les plus anciens sortent. Les demandes du joueur ne sont jamais écartées, et les
// préparations de fond ni ne comptent ni ne sortent : leur borne est [DefaultMaxBackground].
// Un max négatif vaut zéro.
func TrimAuto(items []Item, max int) []string {
	max = maxInt(max, 0)
	kept := 0
	var dropped []string
	for _, it := range Order(items) {
		if it.Requested || it.Background {
			continue
		}
		if kept < max {
			kept++
			continue
		}
		dropped = append(dropped, it.Key)
	}
	return dropped
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
