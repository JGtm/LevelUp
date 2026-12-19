package diagportages

import (
	"fmt"
	"io"
	"sort"
)

// Film regroupe la comparaison d'un match : un [Resultat] par xuid.
type Film struct {
	MatchID string
	Joueurs map[uint64]Resultat
}

// Ecrire rend le rapport texte d'un film. Les joueurs y sont des libellés neutres (« joueur N », dans
// l'ordre croissant des xuid) suivis des quatre derniers chiffres du xuid : jamais de gamertag. Les
// durées sont en ms sur l'horloge du match. Les joueurs sans portage ni écart ne sont pas listés.
func (f Film) Ecrire(w io.Writer) {
	xuids := make([]uint64, 0, len(f.Joueurs))
	for x := range f.Joueurs {
		xuids = append(xuids, x)
	}
	sort.Slice(xuids, func(a, b int) bool { return xuids[a] < xuids[b] })
	avecEcart := 0
	for _, x := range xuids {
		if f.Joueurs[x].Cause != CauseAccord {
			avecEcart++
		}
	}
	_, _ = fmt.Fprintf(w, "film %s : %d joueur(s), %d avec écart\n", f.MatchID, len(xuids), avecEcart)
	for i, x := range xuids {
		r := f.Joueurs[x]
		if r.TotalSyncMS == 0 && r.TotalDocumentMS == 0 && r.PorteurPlacementMS == 0 {
			continue
		}
		_, _ = fmt.Fprintf(w, "  joueur %d (xuid ...%s) cause=%s sync=%d document=%d ecart=%d "+
			"carrier_placement=%d sync_hors_vie=%d non_situe_total=%d\n",
			i+1, finDuXUID(x), r.Cause, r.TotalSyncMS, r.TotalDocumentMS,
			r.TotalSyncMS-r.TotalDocumentMS, r.PorteurPlacementMS, r.SyncHorsVieMS, r.NonSitueMS)
		for _, e := range append(append([]Ecart{}, r.SeulSync...), r.SeulDocument...) {
			_, _ = fmt.Fprintf(w, "    seul %s : debut=%d fin=%d duree=%d dans_vie=%d hors_vie=%d non_situe_max=%d\n",
				e.Cote, e.DebutMS, e.FinMS, e.DureeMS(), e.DansVieMS, e.HorsVieMS, e.NonSitueMaxMS)
		}
	}
}

func finDuXUID(x uint64) string {
	s := fmt.Sprintf("%d", x)
	if len(s) > 4 {
		return s[len(s)-4:]
	}
	return s
}

// Assembler compare tous les joueurs d'un film. `portages` et `document` sont les intervalles par xuid
// (sync et document) ; `vies` les vies nommées par xuid.
func Assembler(matchID string, portages, document map[uint64][]Intervalle, vies map[uint64][]Vie, seuilMS int64) Film {
	tous := map[uint64]bool{}
	for x := range portages {
		tous[x] = true
	}
	for x := range document {
		tous[x] = true
	}
	for x := range vies {
		tous[x] = true
	}
	f := Film{MatchID: matchID, Joueurs: map[uint64]Resultat{}}
	for x := range tous {
		f.Joueurs[x] = Comparer(Joueur{Sync: portages[x], Document: document[x], Vies: vies[x]}, seuilMS)
	}
	return f
}
