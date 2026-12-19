package service

// replay_dead_reads.go — LES IMAGES OU LE FILM LIT LA MORT D'UN JOUEUR, POSEES A LA REQUETE.
//
// Le film ecrit, pour chaque vie, la sante et le bouclier du joueur (`vitals[]`) ; la premiere ligne de la
// vie dont la sante est a zero porte `dead: true` : le film dit lui-meme que cette vie finit par une mort. Le
// canal entier est lourd et n'a pas d'autre lecteur ; le document servi n'en porte que ces images, par joueur,
// pour que le fil du rejeu reconnaisse une mort que ni le lacher de commande ni le compte a rebours ne datent
// (`features/match-replay/model/lifeEndProof.ts`, preuve S3).
//
// UNE LIGNE `dead` EST RATTACHEE A LA VIE QUI LA PORTE : la piste du meme slot dont le debut est le plus
// recent sans depasser l'image de la ligne. Le decodeur publie les santes PAR SLOT, pas par vie : la ligne
// d'une vie non publiee retombe sinon sur la vie publiee precedente du slot. Elle ne prouve donc la vie que si
// aucune sante vivante (> 0) du meme slot n'est lue entre la fin de la vie et la ligne — sinon une autre vie
// joue, et c'est la sienne qui meurt. Aucune fenetre de temps : seule la lecture du film decide.
//
// Seuls les joueurs a xuid sont servis : un bot n'a pas de xuid, et aucun lecteur ne lit sa cle. Une ligne sans
// piste, ou dont la piste n'a pas de xuid, n'est pas servie.

import (
	"sort"

	"github.com/JGtm/halo-infinite-film-decoder/replay"
)

// trackEndFrame rend la fin de la vie : `endFrame` publie, sinon l'image de son dernier point.
func trackEndFrame(tr *replay.Track) int {
	if tr.EndFrame > 0 || len(tr.Points) == 0 {
		return tr.EndFrame
	}
	return tr.Points[len(tr.Points)-1].T
}

// deadReadsOf rend, par xuid, les images triees ou le film lit une mort ; nil sans aucune.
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
	// Les images ou une sante vivante est lue, par slot, triees : elles disent qu'une vie joue.
	alive := map[uint32][]int{}
	for _, v := range doc.Vitals {
		if v.Hp > 0 {
			alive[v.Slot] = append(alive[v.Slot], v.T)
		}
	}
	for _, frames := range alive {
		sort.Ints(frames)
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
		if owner == nil || owner.XUID == "" || aliveBetween(alive[v.Slot], trackEndFrame(owner), v.T) {
			continue
		}
		out[owner.XUID] = append(out[owner.XUID], v.T)
	}
	if len(out) == 0 {
		return nil
	}
	for _, frames := range out {
		sort.Ints(frames)
	}
	return out
}

// aliveBetween dit si une des images triees `frames` tombe strictement entre `from` et `to`.
func aliveBetween(frames []int, from, to int) bool {
	i := sort.SearchInts(frames, from+1)
	return i < len(frames) && frames[i] < to
}
