package readbudget

import (
	"context"
	"testing"
	"time"
)

func TestDetachRenouvelleUnBudgetEpuise(t *testing.T) {
	now := time.Now()
	req := With(context.Background(), 3*time.Second)
	b, ok := From(req)
	if !ok {
		t.Fatal("budget absent")
	}
	// La requête a épuisé son budget : la borne est dans le passé.
	b.DeadlineFrom(now.Add(-10 * time.Second))
	if !b.DeadlineFrom(now).Before(now) {
		t.Fatal("précondition : la borne de la requête devrait être échue")
	}

	nb, ok := From(Detach(req))
	if !ok {
		t.Fatal("le travail détaché a perdu son budget")
	}
	if nb == b {
		t.Fatal("le travail détaché partage le budget de la requête")
	}
	if got := nb.DeadlineFrom(now); !got.After(now) {
		t.Fatalf("borne du travail détaché %v, attendu dans le futur de %v", got, now)
	}
}

func TestDetachCoupeAnnulationEtGardeValeurs(t *testing.T) {
	type k struct{}
	parent, cancel := context.WithCancel(context.WithValue(context.Background(), k{}, "v"))
	d := Detach(With(parent, time.Second))
	cancel()
	if d.Err() != nil {
		t.Fatal("l'annulation du parent traverse Detach")
	}
	if d.Value(k{}) != "v" {
		t.Fatal("les valeurs du parent sont perdues")
	}
}

func TestDetachSansBudgetResteSansBudget(t *testing.T) {
	if _, ok := From(Detach(context.Background())); ok {
		t.Fatal("Detach ne doit pas inventer un budget")
	}
}

func TestWithNeRepartPasUnBudgetExistant(t *testing.T) {
	a := With(context.Background(), time.Second)
	if b := With(a, time.Hour); b != a {
		t.Fatal("With a remplacé le budget de la requête")
	}
}
