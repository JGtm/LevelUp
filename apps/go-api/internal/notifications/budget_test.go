package notifications

import (
	"testing"
)

// TestChaqueCategorieAUneRegleDePlafond : une catégorie ajoutée sans priorité ni exemption fait
// échouer ce test, pour qu'aucune nouveauté ne parte hors plafond par oubli.
func TestChaqueCategorieAUneRegleDePlafond(t *testing.T) {
	for _, c := range AllCategories() {
		_, ranked := SyncPriority(c)
		exempt := IsSyncExempt(c)
		switch {
		case ranked && exempt:
			t.Errorf("categorie %q a la fois classee et exemptee du plafond", c)
		case !ranked && !exempt:
			t.Errorf("categorie %q sans priorite ni exemption : la ranger dans syncPriorityOrder ou syncExemptCategories", c)
		}
	}
}

// TestReglesDePlafondSansDoublonNiInconnue : les deux tables ne portent que des catégories connues, une fois.
func TestReglesDePlafondSansDoublonNiInconnue(t *testing.T) {
	known := map[Category]bool{}
	for _, c := range AllCategories() {
		known[c] = true
	}
	seen := map[Category]bool{}
	for _, c := range append(append([]Category{}, syncPriorityOrder...), syncExemptCategories...) {
		if !known[c] {
			t.Errorf("categorie %q inconnue de AllCategories()", c)
		}
		if seen[c] {
			t.Errorf("categorie %q presente deux fois dans les regles de plafond", c)
		}
		seen[c] = true
	}
}

// TestOrdreDImportance : l'ordre annonce par la regle validee est tenu en tete de table.
func TestOrdreDImportance(t *testing.T) {
	want := []Category{
		CategoryPrestigeLevelGained, CategoryArcCompleted, CategoryLevelUpObjectiveSucceeded,
		CategoryCareerRank, CategorySkillTier, CategoryPersonalRecord,
	}
	for i, c := range want {
		if got, ok := SyncPriority(c); !ok || got != i {
			t.Errorf("priorite de %q = %d (ok=%v), attendu %d", c, got, ok, i)
		}
	}
	// match_synced : plomberie, derniere des categories emises.
	ms, _ := SyncPriority(CategoryMatchSynced)
	rv, _ := SyncPriority(CategoryRivalEncounter)
	if ms <= rv {
		t.Errorf("match_synced (%d) doit passer apres rival_encounter (%d)", ms, rv)
	}
}

func staged(cats ...Category) []StagedEmit {
	out := make([]StagedEmit, len(cats))
	for i, c := range cats {
		out[i] = StagedEmit{Input: EmitInput{Category: c, TitleKey: "k", Source: "t"}}
	}
	return out
}

func TestSelectForSync_SousLePlafondToutPasse(t *testing.T) {
	shown, absorbed := SelectForSync(staged(CategoryMatchSynced, CategoryPersonalRecord), 3)
	if len(shown) != 2 || len(absorbed) != 0 {
		t.Fatalf("shown=%d absorbed=%d, attendu 2 et 0", len(shown), len(absorbed))
	}
	if shown[0].Input.Category != CategoryPersonalRecord {
		t.Errorf("le record doit passer avant match_synced, obtenu %q", shown[0].Input.Category)
	}
}

func TestSelectForSync_AuDessusDuPlafondLesPlusImportantsGagnent(t *testing.T) {
	in := staged(
		CategoryMatchSynced, CategoryComebackWelcome, CategoryPersonalRecord, CategoryCitationTier,
		CategoryPrestigeLevelGained, CategoryRivalEncounter, CategoryArcCompleted,
	)
	shown, absorbed := SelectForSync(in, 3)
	want := []Category{CategoryPrestigeLevelGained, CategoryArcCompleted, CategoryPersonalRecord}
	for i, c := range want {
		if shown[i].Input.Category != c {
			t.Errorf("shown[%d] = %q, attendu %q", i, shown[i].Input.Category, c)
		}
	}
	if len(absorbed) != 4 {
		t.Fatalf("absorbed=%d, attendu 4", len(absorbed))
	}
}

func TestSelectForSync_MemeCategorieGardeLOrdreDArrivee(t *testing.T) {
	in := staged(CategoryPersonalRecord, CategoryPersonalRecord, CategoryPersonalRecord, CategoryPersonalRecord)
	for i := range in {
		in[i].Input.TitleKey = string(rune('a' + i))
	}
	shown, absorbed := SelectForSync(in, 3)
	if shown[0].Input.TitleKey != "a" || shown[2].Input.TitleKey != "c" || absorbed[0].Input.TitleKey != "d" {
		t.Errorf("tri non stable : %v / %v", shown, absorbed)
	}
}

func TestSelectForSync_NeModifiePasLEntree(t *testing.T) {
	in := staged(CategoryMatchSynced, CategoryPrestigeLevelGained)
	_, _ = SelectForSync(in, 1)
	if in[0].Input.Category != CategoryMatchSynced {
		t.Error("l'entree a ete reordonnee en place")
	}
}
