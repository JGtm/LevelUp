package replayartifacts

// weaponaccuracy_zones.go — LES ZONES DU CORPS DE LA PRECISION PAR ARME.
//
// # LA SOURCE
//
// Le bilan d'une arme (`replay.WeaponStat`) porte `Zones` (touches par zone nommee) et `ZoneUnknown` (touches sans
// zone) ; leur somme vaut `Hits` au centieme pres de chaque terme. Les zones ont donc le meme denominateur que la
// precision. La correspondance entre les noms du decodeur et les colonnes `zone_*` est ecrite ICI, une seule fois
// ([zoneVers]).
//
// # QUAND LES ZONES SONT CONNUES
//
// Pour tout le match ou pour aucune ligne : le document est au schema [SchemaZonesMin] ou plus, ET au moins une
// arme d'un joueur range porte une zone nommee. Un film ancien sans touche lue, ou un build dont le champ ne se
// lit pas, n'est ainsi jamais lu « 100 % sans zone ». Un match aux zones inconnues a ses huit colonnes NULL, meme
// si l'ancienne colonne `head_hits` porte une valeur : les deux comptes ne se melent pas.
//
// # LES LIGNES INCOHERENTES
//
// Une ligne dont la somme des zones s'ecarte des touches de plus de [persist.WeaponZonesTolerance] a ses zones
// mises a NULL, avec un avertissement et le compteur [CompteurPrecisionArmeZonesIncoherentes] : le persister
// refuserait sinon la passe entiere du match.

import (
	"context"
	"log/slog"
	"math"
	"sort"

	"levelup/go-api/internal/ctxkeys"
	"levelup/go-api/internal/observability"
	"levelup/go-api/internal/persist"

	"github.com/JGtm/halo-infinite-film-decoder/replay"
)

// Noms de zone du bilan du decodeur (`replay.WeaponStat.Zones`).
const (
	zoneTete        = "head"
	zoneTorse       = "chest"
	zoneBassin      = "pelvis"
	zoneBrasGauche  = "leftArm"
	zoneBrasDroit   = "rightArm"
	zoneJambeGauche = "leftLeg"
	zoneJambeDroite = "rightLeg"
)

// zoneVers rend la destination, dans la ligne persistee, du nom de zone du decodeur ; nil pour un nom inconnu.
func zoneVers(z *persist.WeaponZones, nom string) *float64 {
	switch nom {
	case zoneTete:
		return &z.Head
	case zoneTorse:
		return &z.Chest
	case zoneBassin:
		return &z.Pelvis
	case zoneBrasGauche:
		return &z.LeftArm
	case zoneBrasDroit:
		return &z.RightArm
	case zoneJambeGauche:
		return &z.LeftLeg
	case zoneJambeDroite:
		return &z.RightLeg
	}
	return nil
}

// lectureDesZones retient, pour un match, ce que ses bilans disent des zones.
type lectureDesZones struct {
	// nommee : au moins une arme porte une zone nommee de valeur positive.
	nommee bool
	// inconnues : noms de zone que le decodeur publie et que cette projection ne connait pas (ajoutes a « sans zone »).
	inconnues map[string]bool
}

// ajouter somme le bilan `w` dans les zones `z` d'une ligne.
func (l *lectureDesZones) ajouter(z *persist.WeaponZones, w *replay.WeaponStat) {
	for nom, v := range w.Zones {
		dest := zoneVers(z, nom)
		if dest == nil {
			if l.inconnues == nil {
				l.inconnues = map[string]bool{}
			}
			l.inconnues[nom] = true
			z.Unknown += v
			continue
		}
		*dest += v
		if v > 0 {
			l.nommee = true
		}
	}
	z.Unknown += w.ZoneUnknown
}

// appliquerLesZones decide si les zones du match sont connues et nettoie les lignes. `capable` : la capability
// `film.weapon_hit_zones` du titre.
func appliquerLesZones(ctx context.Context, b *persist.WeaponAccuracyBatch, l *lectureDesZones, capable bool) {
	connues := capable && b.DocSchema >= SchemaZonesMin && l.nommee
	if connues && len(l.inconnues) > 0 {
		noms := make([]string, 0, len(l.inconnues))
		for n := range l.inconnues {
			noms = append(noms, n)
		}
		sort.Strings(noms)
		slog.WarnContext(ctx, "precision par arme : zone inconnue du decodeur, comptee dans « sans zone »",
			"match_id", b.MatchID, "zones", noms)
	}
	incoherentes := 0
	for i := range b.Players {
		ws := b.Players[i].Weapons
		for j := range ws {
			if !connues {
				ws[j].Zones = nil
				continue
			}
			if math.Abs(ws[j].Zones.Sum()-ws[j].Hits) > persist.WeaponZonesTolerance {
				slog.WarnContext(ctx, "precision par arme : somme des zones differente des touches, zones ignorees pour la ligne",
					"match_id", b.MatchID, "xuid", b.Players[i].XUID, "weapon_id", ws[j].WeaponID,
					"touches", ws[j].Hits, "somme_zones", ws[j].Zones.Sum())
				ws[j].Zones = nil
				incoherentes++
			}
		}
	}
	if incoherentes > 0 {
		observability.AddIntT(ctxkeys.TitleSlug(ctx), CompteurPrecisionArmeZonesIncoherentes, int64(incoherentes))
	}
}
