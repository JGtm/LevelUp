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

// attendre joue une attente d'une lecture de la requête, de from à to.
func attendre(b *Budget, from, to time.Time, admitted bool) {
	b.WaitBegin(from)
	b.DeadlineFrom(from)
	b.WaitEnd(to, admitted)
}

func TestWaitEndRendUnBudgetEntierSeulementAvantEcheance(t *testing.T) {
	t0 := time.Now()
	b, _ := From(WithTotalCap(context.Background(), 3*time.Second, 0))

	b.WaitBegin(t0)
	b.DeadlineFrom(t0)
	b.WaitEnd(t0.Add(time.Second), true)
	later := t0.Add(2 * time.Second)
	if got := b.DeadlineFrom(later); !got.Equal(later.Add(3 * time.Second)) {
		t.Fatalf("après une admission, la borne %v devrait partir de la nouvelle attente (%v)", got, later.Add(3*time.Second))
	}

	// Une borne échue ne se rend pas : l'admission tardive n'y change rien.
	expiree := b.DeadlineFrom(later)
	b.WaitBegin(later)
	b.WaitEnd(expiree.Add(time.Millisecond), true)
	if got := b.DeadlineFrom(expiree.Add(time.Second)); !got.Equal(expiree) {
		t.Fatalf("borne échue modifiée : %v, attendu %v", got, expiree)
	}
}

func TestPlafondTotal_LesAttentesSeCumulentEtLeResteLimiteLaBorne(t *testing.T) {
	t0 := time.Now()
	b, _ := From(WithTotalCap(context.Background(), 3*time.Second, 5*time.Second))

	// Deux attentes de 2 s admises : cumul 4 s, sous le plafond, la borne est effacée à chaque fois.
	attendre(b, t0, t0.Add(2*time.Second), true)
	attendre(b, t0.Add(3*time.Second), t0.Add(5*time.Second), true)

	// Troisième attente : il ne reste que 1 s de plafond, la borne est ramenée à 1 s et non 3 s.
	debut := t0.Add(6 * time.Second)
	b.WaitBegin(debut)
	if got := b.DeadlineFrom(debut); !got.Equal(debut.Add(time.Second)) {
		t.Fatalf("borne %v, attendu le reste du plafond (%v)", got, debut.Add(time.Second))
	}
	// Admise à 1 s pile : le cumul atteint le plafond, la borne reste échue.
	fin := debut.Add(time.Second)
	b.WaitEnd(fin, true)
	if got := b.DeadlineFrom(fin.Add(time.Second)); got.After(fin) {
		t.Fatalf("plafond atteint : la borne %v devrait être échue (<= %v)", got, fin)
	}
}

func TestPlafondTotal_AttentesParalleles_CompteesUneSeuleFois(t *testing.T) {
	t0 := time.Now()
	b, _ := From(WithTotalCap(context.Background(), 3*time.Second, 5*time.Second))

	// Quatre lectures attendent ensemble 2 s : le cumul est de 2 s, pas 8 s.
	for i := 0; i < 4; i++ {
		b.WaitBegin(t0)
	}
	b.DeadlineFrom(t0)
	for i := 0; i < 4; i++ {
		b.WaitEnd(t0.Add(2*time.Second), true)
	}
	b.mu.Lock()
	cumul := b.cumul
	b.mu.Unlock()
	if cumul != 2*time.Second {
		t.Fatalf("cumul %v, attendu 2s (attentes parallèles comptées une fois)", cumul)
	}
}

func TestPlafondTotal_ExpirationNeCompteQueLeTempsAttendu_DetacheSansPlafond(t *testing.T) {
	t0 := time.Now()
	// Une lecture expirée (non admise) cumule son attente sans effacer la borne.
	b, _ := From(WithTotalCap(context.Background(), time.Second, 10*time.Second))
	attendre(b, t0, t0.Add(time.Second), false)
	if got := b.DeadlineFrom(t0.Add(2 * time.Second)); !got.Equal(t0.Add(time.Second)) {
		t.Fatalf("borne expirée modifiée : %v", got)
	}

	// Un travail détaché n'a pas de plafond total, même après des attentes très longues.
	d, _ := From(Detach(With(context.Background(), time.Second)))
	if d.totalCap != 0 {
		t.Fatalf("plafond du budget détaché = %v, attendu aucun", d.totalCap)
	}
	for i := 0; i < 20; i++ {
		debut := t0.Add(time.Duration(i) * time.Minute)
		attendre(d, debut, debut.Add(time.Second), true)
		if got := d.DeadlineFrom(debut.Add(time.Minute - time.Second)); !got.After(debut.Add(time.Minute - time.Second)) {
			t.Fatalf("budget détaché plafonné à la fenêtre %d", i)
		}
	}
}

func TestWithPoseLePlafondParDefaut(t *testing.T) {
	b, _ := From(With(context.Background(), time.Second))
	if b.totalCap != TotalWaitCap {
		t.Fatalf("plafond %v, attendu %v", b.totalCap, TotalWaitCap)
	}
}
