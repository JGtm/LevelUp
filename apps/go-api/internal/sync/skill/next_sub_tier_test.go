package skill

import "testing"

func TestNextSubTier(t *testing.T) {
	bronze := &SkillTiers[0]
	for _, c := range []struct {
		name     string
		mu       float64
		ok       bool
		wantTier string
		wantSub  int
	}{
		{"hors de l'échelle", bronze.MinRating - 1, false, "", 0},
		{"au sommet", 5000, false, "", 0},
		{"dans le palier", bronze.MinRating + 1, true, bronze.Name, 2},
	} {
		cur, next, ok := NextSubTier(c.mu)
		if ok != c.ok {
			t.Fatalf("%s : ok = %v", c.name, ok)
		}
		if ok && (next.Tier.Name != c.wantTier || next.Sub != c.wantSub || next.Lower <= c.mu || cur.Tier == nil) {
			t.Errorf("%s : cur %+v, next %+v", c.name, cur, next)
		}
	}
	// Dernier sous-palier d'un palier : premier sous-palier du palier suivant, à son entrée.
	last := &SkillTiers[0]
	_, next, ok := NextSubTier(last.MaxRating - 0.001)
	if !ok || next.Tier.Name != SkillTiers[1].Name || next.Sub != 1 || next.Lower != SkillTiers[1].MinRating {
		t.Errorf("fin de palier : %+v (%v)", next, ok)
	}
}
