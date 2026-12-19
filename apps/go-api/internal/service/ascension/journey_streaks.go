package ascension

import (
	"time"

	"levelup/go-api/internal/progression/streaks"
)

const (
	// journeyMinBrokenDays : longueur minimale d'une série en jours pour que son interruption entre au
	// journal. Une série d'un ou deux jours qui s'arrête n'est pas un événement : elle noyait les lignes
	// qui comptent.
	journeyMinBrokenDays = 3
	// journeyMinBrokenWeeks : même seuil pour une série en semaines (deux semaines de suite).
	journeyMinBrokenWeeks = 2
)

// journeyMinBrokenLength rend la longueur à partir de laquelle l'interruption d'une série du type `t` est
// listée au journal.
func journeyMinBrokenLength(t streaks.StreakType) int {
	if t.IsWeekly() {
		return journeyMinBrokenWeeks
	}
	return journeyMinBrokenDays
}

// breakStaleStreaks rend une copie de la liste où toute série encore active ou en pause, mais dont la
// dernière progression est plus ancienne que la tolérance de son unité, est marquée rompue à son jour de
// coupure. La liste reçue n'est pas modifiée.
func breakStaleStreaks(list []streaks.Streak, now time.Time) []streaks.Streak {
	out := make([]streaks.Streak, len(list))
	copy(out, list)
	for i := range out {
		if cut, stale := out[i].StaleBreak(now); stale {
			out[i].Status = streaks.StreakStatusBroken
			out[i].BrokenAt = &cut
		}
	}
	return out
}
