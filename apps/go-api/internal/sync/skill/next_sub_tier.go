package skill

// SubTierStep est un sous-palier de l'échelle de note : son palier, son rang (à partir de 1 ; 0 pour un palier
// sans sous-palier) et la note qui y fait entrer.
type SubTierStep struct {
	Tier  *SkillTier
	Sub   int
	Lower float64
}

// SubTierLower rend la note d'entrée du sous-palier `sub` (à partir de 1) d'un palier ; sub <= 0 ou palier
// sans sous-palier : l'entrée du palier.
func SubTierLower(t *SkillTier, sub int) float64 {
	if sub <= 0 || t.SubTiers <= 1 {
		return t.MinRating
	}
	return t.MinRating + (t.MaxRating-t.MinRating)/float64(t.SubTiers)*float64(sub-1)
}

// NextSubTier rend le sous-palier de la note `mu` et le suivant : le sous-palier d'après dans le palier, sinon
// le premier sous-palier du palier suivant. ok est faux hors de l'échelle et au sommet. Source unique de la
// règle du « prochain palier » de la note : la page Ascension et la lecture du coach la partagent.
func NextSubTier(mu float64) (cur, next SubTierStep, ok bool) {
	t, sub := GetTierForRating(mu)
	if t == nil {
		return cur, next, false
	}
	cur = SubTierStep{Tier: t, Sub: sub, Lower: SubTierLower(t, sub)}
	if sub > 0 && sub < t.SubTiers {
		return cur, SubTierStep{Tier: t, Sub: sub + 1, Lower: SubTierLower(t, sub+1)}, true
	}
	for i := range SkillTiers {
		if SkillTiers[i].Name != t.Name {
			continue
		}
		if i+1 >= len(SkillTiers) {
			return cur, next, false
		}
		nt := &SkillTiers[i+1]
		return cur, SubTierStep{Tier: nt, Sub: 1, Lower: SubTierLower(nt, 1)}, true
	}
	return cur, next, false
}
