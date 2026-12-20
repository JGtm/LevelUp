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

func TestDetachReArmeLaBorneALaBasculeSuivante(t *testing.T) {
	t0 := time.Now()
	nb, _ := From(Detach(With(context.Background(), 3*time.Second)))

	first := nb.DeadlineFrom(t0)
	if got := nb.DeadlineFrom(t0.Add(time.Second)); !got.Equal(first) {
		t.Fatalf("une attente dans la fenêtre doit partager la borne : %v, attendu %v", got, first)
	}
	// Seconde bascule, bien après l'échéance de la première.
	later := t0.Add(time.Minute)
	if got := nb.DeadlineFrom(later); !got.After(later) {
		t.Fatalf("seconde bascule : borne %v déjà échue à %v", got, later)
	}
}

func TestBudgetDeRequeteNeSeReArmePas(t *testing.T) {
	t0 := time.Now()
	b, _ := From(With(context.Background(), 3*time.Second))
	first := b.DeadlineFrom(t0)
	if got := b.DeadlineFrom(t0.Add(time.Minute)); !got.Equal(first) {
		t.Fatal("la borne d'une requête ne doit pas être reposée")
	}
}

func TestAdmittedRendUnBudgetEntierSeulementAvantEcheance(t *testing.T) {
	t0 := time.Now()
	b, _ := From(With(context.Background(), 3*time.Second))

	first := b.DeadlineFrom(t0)
	b.Admitted(t0.Add(time.Second))
	later := t0.Add(2 * time.Second)
	if got := b.DeadlineFrom(later); !got.Equal(later.Add(3 * time.Second)) {
		t.Fatalf("après une admission, la borne %v devrait partir de la nouvelle attente (%v)", got, later.Add(3*time.Second))
	}

	// Une borne échue ne se rend pas : l'admission tardive n'y change rien.
	expiree := b.DeadlineFrom(later)
	b.Admitted(expiree.Add(time.Millisecond))
	if got := b.DeadlineFrom(expiree.Add(time.Second)); !got.Equal(expiree) {
		t.Fatalf("borne échue modifiée : %v, attendu %v (première borne %v)", got, expiree, first)
	}
}
