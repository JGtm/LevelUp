package calibrage

import (
	"errors"
	"fmt"
	"sort"
)

// Rejection est un moment écarté, tel que la base sociale le range (vue `_latest`). La fenêtre est sur l'axe du rejeu.
type Rejection struct {
	MatchID, MomentID, XUID string
	HasWindow               bool
	StartMs, EndMs          int64
}

// ErrNoArtifact : le rejeu du match manque, l'écart entre l'axe du rejeu et l'horloge du match est inconnu.
var ErrNoArtifact = errors.New("rejeu du match absent")

// ClockOffset rend l'écart (millisecondes) entre l'axe du rejeu et l'horloge du match, pour le match réel donné. Une
// erreur : l'écart n'est pas connu, la fenêtre ne peut pas être versée.
type ClockOffset func(matchID string) (int64, error)

// Report est le bilan d'un versement.
type Report struct {
	// Read : rejets lus. Added : négatifs versés. Already : déjà dans le fichier. Windowless : parmi les versés, ceux
	// sans fenêtre. NoArtifact : rejets à fenêtre laissés pour une prochaine exécution, faute de rejeu.
	Read, Added, Already, Windowless, NoArtifact int
}

// Pour verse les rejets dans la vérité terrain comme négatifs anonymisés. Idempotent : un rejet déjà versé (sa clé est dans
// la table ET dans le fichier) n'est pas dupliqué. Les rejets sont traités dans un ordre fixe, pour que les clés ne
// dépendent pas de l'ordre de lecture. Ne touche pas au disque : l'appelant enregistre la table puis le fichier.
func Pour(truth *Truth, table *Table, rejs []Rejection, offset ClockOffset) Report {
	table.ReserveMatchKeys(truth.MatchKeys()...)
	sorted := append([]Rejection(nil), rejs...)
	sort.SliceStable(sorted, func(i, j int) bool { return less(sorted[i], sorted[j]) })
	rep := Report{Read: len(sorted)}
	for _, r := range sorted {
		id := rejectKey(r.MatchID, r.MomentID, r.XUID)
		if cle, ok := table.Rejets[id]; ok && truth.hasNegative(cle) {
			rep.Already++
			continue
		}
		var off int64
		if r.HasWindow {
			var err error
			if off, err = offset(r.MatchID); err != nil {
				rep.NoArtifact++
				continue
			}
		}
		match, player := table.MatchKey(r.MatchID), table.PlayerKey(r.XUID)
		cle, ok := table.Rejets[id]
		if !ok {
			cle = nextNegativeKey(truth, table, match)
			table.Rejets[id] = cle
		}
		n := Negative{Cle: cle, Match: match, Joueur: player}
		if r.HasWindow {
			n.Debut, n.Fin = clock(r.StartMs+off), clock(r.EndMs+off)
		} else {
			rep.Windowless++
		}
		truth.Negatifs = append(truth.Negatifs, n)
		rep.Added++
	}
	return rep
}

func less(a, b Rejection) bool {
	if sa, sb := shortOf(a.MatchID), shortOf(b.MatchID); sa != sb {
		return sa < sb
	}
	if a.XUID != b.XUID {
		return a.XUID < b.XUID
	}
	if wa, wb := windowStart(a), windowStart(b); wa != wb {
		return wa < wb
	}
	return a.MomentID < b.MomentID
}

func windowStart(r Rejection) int64 {
	if !r.HasWindow {
		return -1
	}
	return r.StartMs
}

// nextNegativeKey rend `<match>-N<nn>` : un cran après le plus grand numéro déjà pris pour ce match, dans le fichier comme
// dans la table.
func nextNegativeKey(truth *Truth, table *Table, match string) string {
	prefix := match + "-N"
	highest := 0
	for _, n := range truth.Negatifs {
		highest = max(highest, numberOf(prefix, n.Cle))
	}
	for _, cle := range table.Rejets {
		highest = max(highest, numberOf(prefix, cle))
	}
	return fmt.Sprintf("%s%02d", prefix, highest+1)
}

// clock met des millisecondes d'horloge de match en `m:ss` (seconde entière, jamais avant le début du match).
func clock(ms int64) string {
	s := max(ms/1000, 0)
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}
