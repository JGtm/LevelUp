package service

// replay_dead_reads.go — LES IMAGES OU LE FILM LIT LA MORT D'UN JOUEUR, POSEES A LA REQUETE.
//
// Le film ecrit, pour chaque vie, la sante et le bouclier du joueur (`vitals[]`) ; la premiere ligne de la
// vie dont la sante est a zero porte `dead: true` : le film dit lui-meme que cette vie finit par une mort. Le
// canal entier est lourd et n'a pas d'autre lecteur ; le document servi n'en porte que ces images, par joueur,
// pour que le fil du rejeu reconnaisse une mort que ni le lacher de commande ni le compte a rebours ne datent
// (`lib/replay/deadReads.ts`).
//
// UNE LIGNE `dead` EST RATTACHEE A LA VIE QUI LA PORTE : la piste du meme slot dont le debut est le plus
// recent sans depasser l'image de la ligne. Aucune fenetre de temps : la ligne appartient a la vie, pas a un
// voisinage. Un bot est servi sous `bot:<nom>`, comme `shieldCycles`. Une ligne sans piste, ou dont la piste
// n'a ni xuid ni bot, n'est pas servie.

import (
	"sort"

	"github.com/JGtm/halo-infinite-film-decoder/replay"
)

// deadReadsOf rend, par xuid (ou `bot:<nom>`), les images triees ou le film lit une mort ; nil sans aucune.
func deadReadsOf(doc *replay.ReplayDocument) map[string][]int {
	if doc == nil || len(doc.Vitals) == 0 {
		return nil
	}
	bySlot := map[uint32][]*replay.Track{}
	for i := range doc.Tracks {
		tr := &doc.Tracks[i]
		bySlot[tr.Slot] = append(bySlot[tr.Slot], tr)
	}
	for _, lives := range bySlot {
		sort.SliceStable(lives, func(a, b int) bool { return lives[a].StartFrame < lives[b].StartFrame })
	}
	out := map[string][]int{}
	for _, v := range doc.Vitals {
		if !v.Dead {
			continue
		}
		var owner *replay.Track
		for _, tr := range bySlot[v.Slot] {
			if tr.StartFrame > v.T {
				break
			}
			owner = tr
		}
		if owner == nil {
			continue
		}
		key := owner.XUID
		if key == "" && owner.Bot != "" {
			key = botKeyPrefix + owner.Bot
		}
		if key == "" {
			continue
		}
		out[key] = append(out[key], v.T)
	}
	if len(out) == 0 {
		return nil
	}
	for _, frames := range out {
		sort.Ints(frames)
	}
	return out
}
