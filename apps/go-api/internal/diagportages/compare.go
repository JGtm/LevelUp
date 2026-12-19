// Package diagportages compare, joueur par joueur, les intervalles de portage d'objectif calculés
// au sync (ce que la production lit pour placer les vies) et ceux du document de rejeu rangé.
//
// Le paquet est PUR : il ne lit ni base, ni film, ni fichier (la lecture du document vit dans
// document.go, l'obtention des portages du sync dans le collecteur). Il sert la commande de
// diagnostic `levelup diag-portages`, qui ne publie ni n'écrit rien.
//
// # CE QUE LA COMPARAISON DISTINGUE
//
// Deux lectures du décodeur dessinent les portages : celle du sync (`replay.PortagesAuSync`) et celle de
// la cuisson du document (calques `flagCarries`, `skullCarries`, `bombCarries`, `vipCrown`). Le
// placement des vies de LevelUp ne lit QUE la première : `carrier_ms` de chaque vie est la part des
// portages du sync qui tombe dans cette vie.
//
//   - Les intervalles du sync et du document diffèrent : l'écart est côté décodeur (cause
//     [CauseDecodeur]).
//   - Ils concordent, mais `carrier_ms` ne vaut pas la part des portages qui tombe dans une vie
//     nommée : l'écart est côté placement des vies de LevelUp ([CausePlacement]).
//   - Tout concorde : [CauseAccord].
//
// Le temps « non situé » du placement ne peut PAS cacher un portage : le décodeur classe un instant
// « porteur » avant de regarder s'il est situé (`mesureDesVies.classer`, décodeur v1.9.4). Il est
// tout de même rapporté pour chaque écart, en BORNE HAUTE (le placement ne publie qu'un total par
// vie, pas ses intervalles).
package diagportages

import "sort"

// Cause dit de quel côté vient l'écart d'un joueur.
type Cause string

const (
	// CauseAccord : les intervalles concordent et `carrier_ms` retombe sur la part des portages
	// située dans une vie nommée.
	CauseAccord Cause = "accord"
	// CauseDecodeur : les intervalles du sync et du document diffèrent.
	CauseDecodeur Cause = "decodeur"
	// CausePlacement : les intervalles concordent, `carrier_ms` s'en écarte.
	CausePlacement Cause = "placement"
)

// Intervalle est une période sur l'horloge du match, en ms, bornes incluses.
type Intervalle struct{ DebutMS, FinMS int64 }

// DureeMS rend la longueur de l'intervalle.
func (i Intervalle) DureeMS() int64 { return i.FinMS - i.DebutMS }

// Vie est une vie nommée du joueur, avec ce que le placement en a retenu.
type Vie struct {
	DebutMS, FinMS int64
	// NonSitueMS et PorteurMS : les cumuls du placement (`unplaced_ms`, `carrier_ms`).
	NonSitueMS, PorteurMS int64
}

// Joueur porte les trois sources d'un joueur sur un match.
type Joueur struct {
	Sync     []Intervalle
	Document []Intervalle
	Vies     []Vie
}

// Ecart est un morceau de portage présent d'un seul côté.
type Ecart struct {
	Intervalle
	// Cote vaut [CoteSync] ou [CoteDocument] : le côté qui porte le morceau.
	Cote string
	// DansVieMS et HorsVieMS : la part du morceau qui tombe dans une vie nommée du joueur, et celle
	// qui tombe hors de toute vie nommée (somme = durée du morceau).
	DansVieMS, HorsVieMS int64
	// NonSitueMaxMS : borne haute du temps « non situé » sous le morceau, somme sur les vies
	// recouvertes de min(recouvrement, `unplaced_ms` de la vie).
	NonSitueMaxMS int64
}

// Les deux côtés d'un [Ecart].
const (
	CoteSync     = "sync"
	CoteDocument = "document"
)

// Resultat est la comparaison d'un joueur.
type Resultat struct {
	Cause Cause
	// TotalSyncMS et TotalDocumentMS : durée de l'union des intervalles de chaque côté.
	TotalSyncMS, TotalDocumentMS int64
	// SyncDansViesMS : part des portages du sync qui tombe dans une vie nommée ; SyncHorsVieMS : le reste.
	SyncDansViesMS, SyncHorsVieMS int64
	// PorteurPlacementMS : somme des `carrier_ms` des vies. NonSitueMS : somme des `unplaced_ms`.
	PorteurPlacementMS, NonSitueMS int64
	// SeulSync et SeulDocument : les morceaux présents d'un seul côté, d'au moins `seuil` ms.
	SeulSync, SeulDocument []Ecart
}

// pasDeLaGrilleMS : le pas de la grille du placement des vies (constante `PasDeLaGrilleDesViesMs` du décodeur) ; une vie
// compte ses instants un par un, bornes incluses.
const pasDeLaGrilleMS = 100

// Comparer compare un joueur. `seuilMS` est la durée minimale d'un morceau présent d'un seul côté
// pour compter comme un écart : il absorbe l'incertitude de calage entre le document (horloge
// publiée à la milliseconde, origine à une centaine de ms près) et le sync.
func Comparer(j Joueur, seuilMS int64) Resultat {
	sync, doc := union(j.Sync), union(j.Document)
	vies := unionDesVies(j.Vies)
	r := Resultat{TotalSyncMS: mesure(sync), TotalDocumentMS: mesure(doc)}
	for _, v := range j.Vies {
		r.PorteurPlacementMS += v.PorteurMS
		r.NonSitueMS += v.NonSitueMS
	}
	r.SyncDansViesMS = mesure(intersection(sync, vies))
	r.SyncHorsVieMS = r.TotalSyncMS - r.SyncDansViesMS
	r.SeulSync = ecartsDe(CoteSync, soustraire(sync, doc), seuilMS, vies, j.Vies)
	r.SeulDocument = ecartsDe(CoteDocument, soustraire(doc, sync), seuilMS, vies, j.Vies)
	r.Cause = cause(r, len(j.Sync), seuilMS)
	return r
}

// cause décide du côté de l'écart. Le placement compte, par vie, les instants de grille bornes
// incluses : sa tolérance est d'un pas de grille par morceau de portage, en plus du seuil.
func cause(r Resultat, nbSync int, seuilMS int64) Cause {
	if len(r.SeulSync)+len(r.SeulDocument) > 0 {
		return CauseDecodeur
	}
	tolerance := seuilMS + int64(nbSync+1)*pasDeLaGrilleMS
	if abs(r.PorteurPlacementMS-r.SyncDansViesMS) > tolerance {
		return CausePlacement
	}
	return CauseAccord
}

func ecartsDe(cote string, morceaux []Intervalle, seuilMS int64, vies []Intervalle, brut []Vie) []Ecart {
	var out []Ecart
	for _, m := range morceaux {
		if m.DureeMS() < seuilMS {
			continue
		}
		dans := mesure(intersection([]Intervalle{m}, vies))
		e := Ecart{Intervalle: m, Cote: cote, DansVieMS: dans, HorsVieMS: m.DureeMS() - dans}
		for _, v := range brut {
			rec := mesure(intersection([]Intervalle{m}, []Intervalle{{v.DebutMS, v.FinMS}}))
			e.NonSitueMaxMS += min(rec, v.NonSitueMS)
		}
		out = append(out, e)
	}
	return out
}

func unionDesVies(vies []Vie) []Intervalle {
	ivs := make([]Intervalle, 0, len(vies))
	for _, v := range vies {
		ivs = append(ivs, Intervalle{v.DebutMS, v.FinMS})
	}
	return union(ivs)
}

// union rend les intervalles triés et fusionnés (ceux qui se touchent ou se recouvrent). Les entrées
// vides ou inversées sont ignorées.
func union(in []Intervalle) []Intervalle {
	ivs := make([]Intervalle, 0, len(in))
	for _, i := range in {
		if i.FinMS > i.DebutMS {
			ivs = append(ivs, i)
		}
	}
	sort.Slice(ivs, func(a, b int) bool {
		if ivs[a].DebutMS != ivs[b].DebutMS {
			return ivs[a].DebutMS < ivs[b].DebutMS
		}
		return ivs[a].FinMS < ivs[b].FinMS
	})
	var out []Intervalle
	for _, i := range ivs {
		if n := len(out); n > 0 && i.DebutMS <= out[n-1].FinMS {
			out[n-1].FinMS = max(out[n-1].FinMS, i.FinMS)
			continue
		}
		out = append(out, i)
	}
	return out
}

// soustraire rend a privé de b ; les deux entrées sont des unions triées.
func soustraire(a, b []Intervalle) []Intervalle {
	var out []Intervalle
	for _, i := range a {
		debut := i.DebutMS
		for _, c := range b {
			if c.FinMS <= debut || c.DebutMS >= i.FinMS {
				continue
			}
			if c.DebutMS > debut {
				out = append(out, Intervalle{debut, c.DebutMS})
			}
			debut = max(debut, c.FinMS)
		}
		if debut < i.FinMS {
			out = append(out, Intervalle{debut, i.FinMS})
		}
	}
	return out
}

// intersection rend a ∩ b ; les deux entrées sont des unions triées.
func intersection(a, b []Intervalle) []Intervalle {
	var out []Intervalle
	for _, i := range a {
		for _, c := range b {
			d, f := max(i.DebutMS, c.DebutMS), min(i.FinMS, c.FinMS)
			if f > d {
				out = append(out, Intervalle{d, f})
			}
		}
	}
	return out
}

func mesure(ivs []Intervalle) int64 {
	var t int64
	for _, i := range ivs {
		t += i.DureeMS()
	}
	return t
}

func abs(x int64) int64 {
	if x < 0 {
		return -x
	}
	return x
}
