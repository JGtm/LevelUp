package persist

import (
	"errors"
	"fmt"
)

// ValidateRoleTimelineBatch : ce que le persister REFUSE. EXPOSÉE pour que le projecteur prouve sa
// sortie sans ouvrir de base. La validation passe AVANT la transaction.
//
//	(1) un match sans identifiant, une révision ou une largeur de tranche non positive ;
//	(2) une passe « non mesurée » sans raison, avec des lignes, une durée ou une estimation ;
//	    une passe mesurée avec une raison ;
//	(3) une passe mesurée sans durée, sans joueur ou sans tranche ;
//	(4) des tranches qui ne pavent pas la partie jouée : index hors rang, bornes autres que
//	    [k x largeur, min((k+1) x largeur, durée)], même joueur MVP et LVP, titulaire inconnu ;
//	(5) un joueur sans xuid, en doublon, aux temps négatifs ou hors de
//	    mvp + lvp <= classé <= durée, ou dont les temps de rôle ne sont pas la somme de ses tranches.
func ValidateRoleTimelineBatch(in RoleTimelineBatch) error {
	switch {
	case in.MatchID == "":
		return errors.New("persist: RoleTimelineBatch.MatchID vide")
	case in.CalcRev <= 0:
		return fmt.Errorf("persist: %s: révision du calcul %d", in.MatchID, in.CalcRev)
	case in.SliceMS <= 0:
		return fmt.Errorf("persist: %s: largeur de tranche %d", in.MatchID, in.SliceMS)
	}
	if !in.Measured {
		return validateRoleTimelineUnmeasured(in)
	}
	switch {
	case in.Reason != "":
		return fmt.Errorf("persist: %s: passe mesurée avec une raison de non mesure %q", in.MatchID, in.Reason)
	case in.MeasuredMS <= 0:
		return fmt.Errorf("persist: %s: durée mesurée %d ms", in.MatchID, in.MeasuredMS)
	case len(in.Players) == 0 || len(in.Slices) == 0:
		return fmt.Errorf("persist: %s: passe mesurée sans joueur ou sans tranche", in.MatchID)
	}
	roles, err := validateRoleTimelineSlices(in)
	if err != nil {
		return err
	}
	return validateRoleTimelinePlayers(in, roles)
}

// validateRoleTimelineUnmeasured : le contrôle (2) d'une passe non mesurée.
func validateRoleTimelineUnmeasured(in RoleTimelineBatch) error {
	switch {
	case in.Reason == "":
		return fmt.Errorf("persist: %s: passe non mesurée sans raison — dire pourquoi est le contrat", in.MatchID)
	case len(in.Players) > 0 || len(in.Slices) > 0:
		return fmt.Errorf("persist: %s: passe non mesurée avec des lignes", in.MatchID)
	case in.MeasuredMS != 0 || in.Estimated:
		return fmt.Errorf("persist: %s: passe non mesurée avec une durée ou une estimation", in.MatchID)
	}
	return nil
}

// roleSums : temps de rôle par xuid, sommé sur les tranches.
type roleSums struct{ mvp, lvp map[string]int64 }

// validateRoleTimelineSlices : le contrôle (4). Rend les temps de rôle sommés par xuid.
func validateRoleTimelineSlices(in RoleTimelineBatch) (roleSums, error) {
	sums := roleSums{mvp: map[string]int64{}, lvp: map[string]int64{}}
	known := make(map[string]bool, len(in.Players))
	for _, p := range in.Players {
		known[p.XUID] = true
	}
	for k, s := range in.Slices {
		if err := validateRoleTimelineSlice(in, k, s, known); err != nil {
			return sums, err
		}
		sums.mvp[s.MVPXUID] += s.EndMS - s.StartMS
		sums.lvp[s.LVPXUID] += s.EndMS - s.StartMS
	}
	if last := in.Slices[len(in.Slices)-1]; last.EndMS != in.MeasuredMS {
		return sums, fmt.Errorf("persist: %s : la dernière tranche finit à %d ms, la partie à %d ms",
			in.MatchID, last.EndMS, in.MeasuredMS)
	}
	return sums, nil
}

// validateRoleTimelineSlice : le contrôle (4) d'UNE tranche, la k-ième.
func validateRoleTimelineSlice(in RoleTimelineBatch, k int, s RoleTimelineSlice, known map[string]bool) error {
	width := int64(in.SliceMS)
	wantStart, wantEnd := int64(k)*width, min(int64(k+1)*width, in.MeasuredMS)
	switch {
	case s.Index != k || s.StartMS != wantStart || s.EndMS != wantEnd || s.EndMS <= s.StartMS:
		return fmt.Errorf("persist: %s tranche #%d : [%d, %d] index %d, attendu [%d, %d]",
			in.MatchID, k, s.StartMS, s.EndMS, s.Index, wantStart, wantEnd)
	case s.MVPXUID != "" && s.MVPXUID == s.LVPXUID:
		return fmt.Errorf("persist: %s tranche #%d : %s à la fois MVP et LVP", in.MatchID, k, s.MVPXUID)
	case (s.MVPXUID != "" && !known[s.MVPXUID]) || (s.LVPXUID != "" && !known[s.LVPXUID]):
		return fmt.Errorf("persist: %s tranche #%d : titulaire absent des joueurs", in.MatchID, k)
	}
	return nil
}

// validateRoleTimelinePlayers : le contrôle (5).
func validateRoleTimelinePlayers(in RoleTimelineBatch, sums roleSums) error {
	seen := make(map[string]bool, len(in.Players))
	for i, p := range in.Players {
		switch {
		case p.XUID == "":
			return fmt.Errorf("persist: %s joueur #%d sans xuid", in.MatchID, i)
		case seen[p.XUID]:
			return fmt.Errorf("persist: %s: doublon du joueur %s", in.MatchID, p.XUID)
		case p.MVPMS < 0 || p.LVPMS < 0 || p.JoinedMS < 0:
			return fmt.Errorf("persist: %s joueur %s : temps négatif", in.MatchID, p.XUID)
		case p.MVPMS+p.LVPMS > p.RankedMS || p.RankedMS > in.MeasuredMS:
			return fmt.Errorf("persist: %s joueur %s : mvp %d + lvp %d, classé %d, durée %d",
				in.MatchID, p.XUID, p.MVPMS, p.LVPMS, p.RankedMS, in.MeasuredMS)
		case p.MVPMS != sums.mvp[p.XUID] || p.LVPMS != sums.lvp[p.XUID]:
			return fmt.Errorf("persist: %s joueur %s : temps de rôle %d/%d, tranches %d/%d",
				in.MatchID, p.XUID, p.MVPMS, p.LVPMS, sums.mvp[p.XUID], sums.lvp[p.XUID])
		}
		seen[p.XUID] = true
	}
	return nil
}
