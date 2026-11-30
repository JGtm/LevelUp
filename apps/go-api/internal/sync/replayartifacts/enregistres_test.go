package replayartifacts

import (
	"context"
	"levelup/go-api/internal/domain"
	"slices"
	"testing"
	"time"
)

func TestNotifieurDesMatchsEnregistres(t *testing.T) {
	var titre, xuid string
	var ids []string
	SetNotifieurMatchsEnregistres(func(_ context.Context, t, x string, m []string) { titre, xuid, ids = t, x, m })
	defer SetNotifieurMatchsEnregistres(nil)

	notifierMatchsEnregistres(context.Background(), "halo_infinite", "2533", nil)
	if ids != nil {
		t.Fatal("sans match, le notifieur ne doit pas être appelé")
	}
	notifierMatchsEnregistres(context.Background(), "halo_infinite", "2533", []string{"a", "b"})
	if titre != "halo_infinite" || xuid != "2533" || !slices.Equal(ids, []string{"a", "b"}) {
		t.Fatalf("reçu %q %q %v", titre, xuid, ids)
	}
	SetNotifieurMatchsEnregistres(nil)
	notifierMatchsEnregistres(context.Background(), "halo_infinite", "2533", []string{"c"}) // sans notifieur : sans effet
}

// La liste que le cycle donne au notifieur ne dépend pas de l'ordre où le cycle a listé ses matchs : elle suit la
// date du registre que la sélection a déjà lue, du plus récent au plus ancien, les matchs sans date à la suite, et
// ne porte que les matchs insérés (jamais ceux du rattrapage).
func TestInseresRecentsDAbord(t *testing.T) {
	t0 := time.Date(2026, 10, 1, 10, 0, 0, 0, time.UTC)
	work := []buildWork{
		{matchID: "ancien", priorite: domain.BuildPriorityInsere, start: t0},
		{matchID: "rattrapage", priorite: domain.BuildPriorityRattrapage, start: t0.Add(48 * time.Hour)},
		{matchID: "sans-date", priorite: domain.BuildPriorityInsere},
		{matchID: "recent", priorite: domain.BuildPriorityInsere, start: t0.Add(2 * time.Hour)},
		{matchID: "milieu", priorite: domain.BuildPriorityInsere, start: t0.Add(time.Hour)},
	}
	got := inseresRecentsDAbord(work)
	want := []string{"recent", "milieu", "ancien", "sans-date"}
	if !slices.Equal(got, want) {
		t.Errorf("ordre = %v, attendu %v", got, want)
	}
	if len(inseresRecentsDAbord(nil)) != 0 {
		t.Error("sans travail, aucune liste")
	}
}
