package replay

// document_ground_weapon_items.go — LES ARMES AU SOL, une par une, affichables du lâcher à la
// disparition OBSERVÉE.
//
// CE QUE C'EST, ET CE QUE ÇA REMPLACE. Le schéma 25 publiait le lâcher avec une borne
// d'affichage `until` tirée d'une TABLE DE DURÉES — une convention, pas une mesure, et
// l'utilisateur l'a refusée (« je veux juste voir quand elle est au sol et quand elle
// disparaît »). Ce calque publie à la place l'OBJET lui-même : sa position, son instant
// d'apparition, et sa fin telle que le film la MONTRE. La table de durées est supprimée.
//
// D'OÙ VIENNENT LES FINS, ET POURQUOI ELLES SONT SÛRES :
//
//   - `pickup`  une prise du flux delta (schéma 25, datée à la milliseconde) tombe dans la
//     fenêtre de vie de l'objet, à moins de 1,5 m de lui. MESURE FONDATRICE (2026-08-30,
//     ground_link_research_test.go) : à l'instant exact d'une prise, l'objet le plus proche
//     est à 0,61 m en médiane (Catalyst, 74,8 % sous 1 m ; Behemoth 0,75 m), contre 4 à 7 m
//     pour un autre bipède au même instant. C'est la condition de reprise écrite au
//     REGISTRE_REPORTS (« un oracle plus rapproché que 20 s ») — levée par le schéma 25.
//   - `seen`    l'objet cesse d'être recensé par les images-clés : sa fin d'affichage est la
//     DERNIÈRE image-clé qui le voit. Il a disparu entre elle et la suivante (~20 s plus
//     tard) — l'affichage s'arrête à la dernière preuve de présence, il ne prolonge rien.
//   - `open`    rien ne prouve sa disparition (encore recensé à la dernière image-clé, ou né
//     après elle) : il reste affiché jusqu'à la fin du document.
//
// CE QUE LE CALQUE NE PUBLIE PAS : les objets APPARUS AU REPOS sans jamais bouger — les armes
// de socle. Elles appartiennent au calque des socles (`weaponPads`), qui les publie par
// grappes récurrentes ; les publier ici en double ferait deux vérités pour un même objet.
// Ici ne sortent que les objets qui ont BOUGÉ : une arme lâchée tombe, une arme de socle non.

import (
	"cmp"
	"context"
	"fmt"
	"log/slog"
	"slices"
	"sort"

	"github.com/JGtm/halo-infinite-film-decoder/internal/facts/fallback"
	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar"
	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// Fins d'affichage publiées. Identifiants STABLES du document (même règle que Family/Origin).
const (
	// GroundWeaponEndPickup : un joueur l'a prise — fin datée à la milliseconde.
	GroundWeaponEndPickup = "pickup"
	// GroundWeaponEndSeen : disparue entre deux images-clés — fin à la dernière preuve.
	GroundWeaponEndSeen = "seen"
	// GroundWeaponEndOpen : disparition non observée — affichée jusqu'à la fin.
	GroundWeaponEndOpen = "open"
)

// gwItemLinkMaxDist est la distance maximale entre l'acteur d'un événement delta (lâcheur,
// ramasseur) et l'objet pour que le lien tienne. C'est `originDropMaxDist` : la constante de
// production de la règle du lâcher, dont ce lien est le miroir (même argument que
// gwPickupNearestPass — les deux bougent ensemble ou pas du tout).
const gwItemLinkMaxDist = originDropMaxDist

// GroundWeapon est UN objet arme au sol, borné par l'observation.
type GroundWeapon struct {
	// T0 / T1 / T1Max bornent l'affichage, sur le même axe que Point.T.
	//
	// POUR End == "seen", LA DISPARITION EST UN INTERVALLE, PAS UN INSTANT : T1 est la
	// DERNIÈRE PREUVE de présence (image-clé qui recense l'objet, à défaut sa naissance) et
	// T1Max la PREMIÈRE PREUVE d'absence (image-clé qui ne le recense plus). L'objet a
	// disparu quelque part entre les deux — le film ne dit pas où. Publier T1 seul
	// effaçait à tort les armes jamais recensées (vie plus courte qu'un intervalle
	// d'image-clé : T1 == T0, affichées zéro frame) ; publier T1Max seul les prolongerait
	// au-delà du prouvé. Le client choisit son rendu dans l'intervalle — plein jusqu'à T1,
	// dégradé jusqu'à T1Max, ou coupe franche — mais il choisit dans du MESURÉ.
	//
	// Pour End == "pickup" et "open", T1Max == T1 : la fin est exacte, ou l'objet reste.
	T0    int `json:"t0"`
	T1    int `json:"t1"`
	T1Max int `json:"t1max"`
	// X / Y / Z : la position de RÉFÉRENCE de l'objet — là où il s'est arrêté (dernier point
	// de sa piste), c'est-à-dire là où il gît. Mêmes axes que Point.X/Y.
	X float32 `json:"x"`
	Y float32 `json:"y"`
	Z float32 `json:"z,omitempty"`
	// W est la famille d'arme en hexadécimal 8 chiffres, écrite `%08x` : MINUSCULES ET SANS
	// PRÉFIXE `0x`.
	//
	// CE N'EST PAS LA MÊME ÉCRITURE QUE Loadout.W / WeaponChange.W, et ce commentaire a
	// longtemps affirmé le contraire (« MÊME convention et MÊME espace d'identifiants ») —
	// rectifié le 2026-09-13 (rapport 6.6, découverte 1). Les deux désignent bien la MÊME
	// famille d'arme, mais `Loadout.W` s'écrit `0x%08X` (majuscules, préfixé). Mesuré sur
	// `0891225f` : les deux ensembles portent les mêmes 8 familles et leur intersection
	// BRUTE est VIDE. Joindre l'un sur l'autre sans normaliser ne rend donc rien — et
	// silencieusement, puisqu'une jointure vide ressemble à une absence de données.
	//
	// Le web normalise avant de joindre (`weaponLabelKeyOf`,
	// `features/match-replay/layers/useReplayGroundWeapons.ts`, lot 6.5). Tout nouveau
	// consommateur doit faire de même. Le format de CE champ ne change pas : le parc cuit
	// l'écrit ainsi, et le rectifier imposerait une recuisson complète pour une casse.
	W string `json:"w"`
	// Origin est l'origine MESURÉE de l'apparition : `dropped` (une vie de bipède s'achève à
	// moins de 2 frames et 1,5 m — l'arme d'un mort) ou `spawned` (le reste : l'arme de départ
	// abandonnée en ramassant autre chose, l'arme éjectée d'un râtelier).
	//
	// MÊME VOCABULAIRE QUE LES POSES D'ÉQUIPEMENT, PLUS LA MÊME RÈGLE (2026-09-13, item F.1) :
	// l'équipement a perdu sa clause de DISTANCE — son `dropped` ne pose plus qu'une question
	// temporelle. L'ARME AU SOL garde les deux, et c'est délibéré : sa question n'est pas « cet
	// objet a-t-il été déployé ou lâché ? » mais « d'où cette arme vient-elle ? », pour laquelle
	// le LIEU de la fin de vie est le fait même. Les deux origines ne se comparent donc plus
	// terme à terme.
	Origin string `json:"origin"`
	// Dropper est le slot de la VIE DE BIPÈDE QUI S'ACHÈVE à moins de `originDropWindowUS`
	// (2 frames) et `originDropMaxDist` (1,5 m) de la naissance de l'objet (`gwPadsClass`,
	// ground_weapon_rules.go) — la RÈGLE MÊME qui classe l'apparition `Origin == "dropped"`,
	// et rien d'autre. -1 sinon (`Origin == "spawned"`).
	//
	// CE N'EST PAS UN LIEN AVEC LE FLUX DELTA DE PRISES/LÂCHERS (corrigé le 2026-09-10 : le commentaire précédent
	// promettait un tel lien — « un lâcher du flux delta coïncide » — qui n'existe nulle part
	// dans le code, `DropperSlot` n'ayant qu'une seule affectation, ici même). Mesuré sur le
	// parc : `Dropper` renseigné équivaut EXACTEMENT à `Origin == "dropped"` (9 794 = 9 794
	// sur 61 films d'arène) — aucun objet `spawned` ne porte de lâcheur. Le lâcher VOLONTAIRE
	// (arme de départ abandonnée, arme éjectée d'un râtelier) tombe dans `spawned` et y reste
	// ANONYME : le nommer exigerait de joindre `weaponChanges`, mesuré et écarté (rendement
	// 12,7 %, rapport §5 option E).
	Dropper int `json:"dropper"`
	// End dit comment l'affichage se termine (GroundWeaponEnd*).
	End string `json:"end"`
	// Picker est le slot de la VIE qui l'a prise, pour End == "pickup". -1 sinon.
	Picker int `json:"picker"`
	// Ammo porte les MUNITIONS EXACTES de l'arme au moment où elle a touché le sol, quand le
	// film les transmet et que la lecture est prouvée bit-exacte. Absent sinon — et l'absence
	// est le cas MAJORITAIRE (lot 6.10, 2026-09-11 : 15,8 % des créations `ti=42` du parc).
	//
	// EXACT, PAS DATÉ, et c'est toute la différence avec le repli de l'infobulle
	// (`apps/web/.../model/groundWeaponAmmo.ts`, qui montre la dernière lecture d'inventaire du
	// lâcheur avec son âge) : cette valeur-ci est lue dans le record de CRÉATION de l'objet,
	// c'est-à-dire à l'instant du lâcher. Les deux coexistent : `ammo` quand il est là, le
	// repli daté sinon.
	Ammo *GroundWeaponAmmo `json:"ammo,omitempty"`
	// Flight est le mouvement enregistré de l'objet, de son premier déplacement à son repos : sa piste de
	// vie delta dans l'encodage des projectiles (`t0` / `p` / `z` / `fullRate` de `Projectile`, bâtis par le
	// même `volPublie` : un point de grille par frame plus chaque échantillon au rythme du film jusqu'au
	// premier pas impossible de la règle des projectiles). X/Y/Z restent le lieu de repos. Absent quand
	// l'objet n'a jamais bougé ou que sa piste a moins de deux points de grille.
	Flight *GroundWeaponFlight `json:"flight,omitempty"`
}

// GroundWeaponFlight est la piste d'une arme au sol en mouvement, dans la forme des champs de vol de
// `Projectile` : un seul lecteur sert les deux.
type GroundWeaponFlight struct {
	T0       int             `json:"t0"`
	P        [][3]float32    `json:"p"`
	Z        []float32       `json:"z,omitempty"`
	FullRate *FullRateFlight `json:"fullRate,omitempty"`
}

// gwFlightOf rend le vol publié d'un objet déplacé, ou nil.
func gwFlightOf(life types.ProjectileTrack, clock replayClock) *GroundWeaponFlight {
	v, lu := volPublie(life, clock.origin, clock.step, true)
	if !lu || !v.publie() {
		return nil
	}
	return &GroundWeaponFlight{T0: v.t0, P: v.pts, Z: v.z, FullRate: v.plein.rendre()}
}

// GroundWeaponAmmo est ce qu'il restait dans l'arme quand elle a touché le sol.
//
// DEUX CHAMPS, ET PAS TROIS. Le composant du film en porte un troisième (R(12)) dont la
// sémantique n'est PAS établie : le publier sous un nom inventé reviendrait à écrire une
// conclusion avant la mesure. La preuve des deux qui sortent ici — le gradient d'égalité avec
// l'inventaire du lâcheur selon l'âge de la référence — est en tête de
// `filmdec/ground_weapon_ammo.go`.
type GroundWeaponAmmo struct {
	// Mag est le CHARGEUR.
	Mag int `json:"mag"`
	// Res est la RÉSERVE.
	Res int `json:"res"`
}

// GroundWeaponItemsCoverage dit ce que le calque a vu, lié, et refusé de dire.
type GroundWeaponItemsCoverage struct {
	// Objects est le nombre d'objets de la chaîne (identité résolue) ; Published ceux qui ont
	// bougé et sortent ici ; AtRest ceux laissés au calque des socles.
	Objects   int `json:"objects"`
	Published int `json:"published"`
	AtRest    int `json:"atRest"`
	// DropperNamed : objets publiés dont le LÂCHEUR est nommé — la vie de bipède qui s'achève
	// à leur naissance, celle-là même qui a classé l'apparition `dropped` (gwPadsClass).
	DropperNamed int `json:"dropperNamed"`
	// TakesTotal / PickupLinked : les prises du flux delta reçues, et celles qui ont trouvé
	// LEUR objet — MÊME FAMILLE, à moins de 1,5 m, dans la fenêtre de vie. La famille est un
	// CRITÈRE du lien, pas un contrôle après coup : sans elle, une prise de drapeau volait le
	// lien de l'arme voisine (mesuré : 27 désaccords sur 33 liens de la première version).
	// L'écart entre les deux compteurs n'est pas une anomalie : une prise de drapeau, une
	// prise au socle (objet jamais mobile, publié par `weaponPads`) ou une prise d'objet sans
	// piste ne se lient pas ici.
	TakesTotal   int `json:"takesTotal"`
	PickupLinked int `json:"pickupLinked"`
	// EndPickup / EndSeen / EndOpen ventilent les fins. Somme == Published.
	EndPickup int `json:"endPickup"`
	EndSeen   int `json:"endSeen"`
	EndOpen   int `json:"endOpen"`
	// AmmoRead : objets publiés dont les MUNITIONS EXACTES sortent (`Ammo` non nul). L'écart
	// avec `Published` n'est pas une anomalie : il MESURE la réserve de lecture du décodeur
	// (`filmdec/ground_weapon_ammo.go`), et c'est lui qui doit tomber le jour où le portage du
	// composant i9 sera corrigé. Sans ce compteur, une couverture basse serait indiscernable
	// d'un câblage cassé.
	//
	// `omitempty`, COMME TOUS LES CHAMPS NEUFS DE LA VAGUE 6 : un champ ajouté ne doit pas faire
	// bouger la forme du document des artefacts qui ne le peuplent pas. Sans lui, un artefact
	// cuit AVANT le lot 6.10 — qui n'écrit pas la clé — serait indiscernable d'un film où le
	// décodeur n'a rien lu, qui l'écrit à zéro (revue 6.R, C5). Il est optionnel au contrat pour
	// la même raison : la clé absente et la clé à zéro disent la même chose.
	AmmoRead int `json:"ammoRead,omitempty"`
}

// buildGroundWeaponItems projette les objets de la chaîne des socles sur l'axe du document et
// les LIE aux événements du flux delta. PUR.
//
// `objs` vient de `buildWeaponPads` (même chaîne que les socles) ; `changes` du balayage du
// schéma 25 ; `positions` est le nuage NON décimé trié par instant — la position d'un acteur à
// l'instant d'un événement se lit dedans.
func buildGroundWeaponItems(
	objs []gwPickupObject, changes []types.HeldWeaponChange,
	positions []grammar.BipedPosition, clock replayClock,
) ([]GroundWeapon, GroundWeaponItemsCoverage) {
	var cov GroundWeaponItemsCoverage
	cov.Objects = len(objs)
	if clock.step == 0 || len(objs) == 0 {
		return nil, cov
	}
	moving := make([]gwPickupObject, 0, len(objs))
	for _, o := range objs {
		if !o.Appar.HasDelta {
			cov.AtRest++
			continue
		}
		moving = append(moving, o)
	}
	bySlot := gwItemPositionsBySlot(positions)
	pickers := gwItemLinkPickups(moving, changes, bySlot, &cov, clock.fb)

	out := make([]GroundWeapon, 0, len(moving))
	for i, o := range moving {
		// Un objet qui s'est d'abord reposé sur son socle (gwRestUntil) commence ici, à son premier mouvement ;
		// avant, c'est l'occupation du socle.
		t0US := o.Appar.TUS
		if o.RestUntilUS > 0 {
			t0US = o.RestUntilUS
		}
		g := GroundWeapon{
			T0: clock.frame(t0US), X: o.Pos[0], Y: o.Pos[1], Z: o.Pos[2],
			W: fmt.Sprintf("%08x", o.FamilyID), Origin: o.Appar.Class,
			Dropper: o.DropperSlot, Picker: -1,
		}
		if g.Dropper >= 0 {
			cov.DropperNamed++
		}
		g.Flight = gwFlightOf(o.Life, clock)
		if o.HasAmmo {
			g.Ammo = &GroundWeaponAmmo{Mag: int(o.Ammo.Mag), Res: int(o.Ammo.Res)}
			cov.AmmoRead++
		}
		switch {
		case pickers[i].found:
			g.T1, g.End, g.Picker = clock.frame(pickers[i].tUS), GroundWeaponEndPickup,
				pickers[i].slot
			g.T1Max = g.T1
			cov.EndPickup++
		case o.Bounds.NeverPicked || o.Bounds.NoLaterKF:
			g.T1, g.End = clock.frames-1, GroundWeaponEndOpen
			g.T1Max = g.T1
			cov.EndOpen++
		default:
			g.T1, g.End = clock.frame(o.Bounds.LowUS), GroundWeaponEndSeen
			g.T1Max = clock.frame(o.Bounds.HighUS)
			cov.EndSeen++
		}
		if g.T1 < g.T0 {
			g.T1 = g.T0
		}
		if g.T1Max < g.T1 {
			g.T1Max = g.T1
		}
		out = append(out, g)
		cov.Published++
	}
	trierArmesAuSol(out)
	if len(out) == 0 {
		return nil, cov
	}
	return out, cov
}

// frame projette un instant du film sur l'axe de frames, borné au document.
func (c replayClock) frame(tUS uint64) int {
	if tUS < c.origin {
		return 0
	}
	return clampFrame(int((tUS-c.origin)/c.step), c.frames)
}

// gwItemPositionsBySlot indexe le nuage par slot ; chaque liste hérite du tri par instant.
func gwItemPositionsBySlot(positions []grammar.BipedPosition) map[uint32][]grammar.BipedPosition {
	out := map[uint32][]grammar.BipedPosition{}
	for _, p := range positions {
		if !p.HasWorld {
			continue
		}
		out[p.Slot] = append(out[p.Slot], p)
	}
	return out
}

// gwItemActorAt rend la position du slot à l'instant demandé (échantillon le plus proche, à
// equipOwnerWindowUS près — la fenêtre du poseur d'équipement, même mesure).
func gwItemActorAt(
	bySlot map[uint32][]grammar.BipedPosition, slot uint32, at uint64,
) ([3]float32, bool) {
	list := bySlot[slot]
	i := sort.Search(len(list), func(i int) bool { return list[i].TimestampUS >= at })
	best, bestGap, found := [3]float32{}, uint64(equipOwnerWindowUS)+1, false
	for _, j := range []int{i - 1, i} {
		if j < 0 || j >= len(list) {
			continue
		}
		p := list[j]
		gap := at - p.TimestampUS
		if p.TimestampUS > at {
			gap = p.TimestampUS - at
		}
		if gap < bestGap {
			best, bestGap, found = [3]float32{p.X, p.Y, p.Z}, gap, true
		}
	}
	return best, found && bestGap <= equipOwnerWindowUS
}

// gwItemPick est le résultat d'un appariement de prise.
type gwItemPick struct {
	found bool
	slot  int
	tUS   uint64
}

// gwItemLinkPickups apparie chaque prise delta à l'objet qu'elle consomme : MÊME FAMILLE, la
// prise dans la fenêtre de vie de l'objet, le ramasseur à moins de 1,5 m de sa position de
// REPOS. Les prises se traitent par instant croissant et un objet ne se prend qu'une fois.
//
// LA FAMILLE EST UN CRITÈRE, PAS UN CONTRÔLE : la première version liait « l'objet le plus
// proche » et une prise de DRAPEAU (qui occupe un emplacement d'arme mais n'a pas d'objet
// ti=42) volait le lien de l'arme voisine — 27 mauvaises familles sur 33 liens. On ne lie que
// l'arme que la prise NOMME.
//
// LA FENETRE PART DE `Bounds.LowUS`, PAS DE L APPARITION (J10.4, RB2-7 de l audit du 2026-09-24) :
// voir [gwItemTakeInWindow].
func gwItemLinkPickups(
	objs []gwPickupObject, changes []types.HeldWeaponChange,
	bySlot map[uint32][]grammar.BipedPosition, cov *GroundWeaponItemsCoverage, fb *fallback.Compteur,
) []gwItemPick {
	out := make([]gwItemPick, len(objs))
	takes := make([]types.HeldWeaponChange, 0, len(changes))
	for _, ch := range changes {
		if ch.Kind == types.HeldWeaponTaken || ch.Kind == types.HeldWeaponSwapped {
			takes = append(takes, ch)
		}
	}
	slices.SortStableFunc(takes, func(a, b types.HeldWeaponChange) int { return cmp.Compare(a.TimestampUS, b.TimestampUS) })
	cov.TakesTotal = len(takes)
	for _, ch := range takes {
		if ch.Family == grammar.NoWeaponVariant {
			fb.Declenche(fallback.NomLienPriseArmeAbandonne)
			continue
		}
		actor, ok := gwItemActorAt(bySlot, ch.Slot, ch.TimestampUS)
		if !ok {
			fb.Declenche(fallback.NomLienPriseArmeAbandonne)
			continue
		}
		best, bestD := -1, float64(gwItemLinkMaxDist)
		for i, o := range objs {
			if out[i].found || o.FamilyID != ch.Family ||
				!gwItemTakeInWindow(o.Bounds, o.Appar.TUS, ch.TimestampUS) {
				continue
			}
			d := dist3(actor, o.Pos)
			if d < bestD {
				best, bestD = i, d
			}
		}
		if best < 0 {
			continue
		}
		out[best] = gwItemPick{found: true, slot: int(ch.Slot), tUS: ch.TimestampUS}
		cov.PickupLinked++
	}
	return out
}

// gwItemTakeInWindow dit si une prise a l instant `tUS` peut avoir consomme l objet : APRES sa
// naissance, PAS AVANT le dernier instant ou une image-cle le prouve encore au sol (`LowUS`), et
// pas apres le premier instant ou son absence est prouvee (`HighUS`). Une prise anterieure a
// `LowUS` a pris une autre arme : l objet etait encore la.
func gwItemTakeInWindow(b gwPickupBounds, apparUS, tUS uint64) bool {
	return tUS >= apparUS && tUS >= b.LowUS && tUS <= b.HighUS
}

// logGroundWeaponItems journalise le calque avec ses dénominateurs.
func logGroundWeaponItems(ctx context.Context, cov GroundWeaponItemsCoverage) {
	slog.InfoContext(ctx, "replay: individual ground weapons",
		"objets", cov.Objects, "publiees", cov.Published, "auRepos", cov.AtRest,
		"lacheurNomme", cov.DropperNamed, "prisesRecues", cov.TakesTotal,
		"ramasseurNomme", cov.PickupLinked,
		"finPickup", cov.EndPickup, "finVue", cov.EndSeen, "finOuverte", cov.EndOpen)
}
