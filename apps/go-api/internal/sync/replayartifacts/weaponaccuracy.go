package replayartifacts

// weaponaccuracy.go — LA PRECISION PAR ARME LUE DU FILM, PERSISTEE AU FIL DE L'EAU.
//
// # CE QUE CE FICHIER FAIT
//
// Il LIT le bilan `shotStats[].weapons[]` du document RANGE (tirs, touches au centieme, part de chacun
// qui est approximative) et le transporte vers `persist.WeaponAccuracyPersister`. Il ne calcule rien :
// la regle de comptage, les coefficients ajustes et le verdict de suffisance sont ceux du decodeur
// (decisions D-9, D-11 et D-15 du plan de precision de la Fiesta). La precision d une arme est
// `hits / shots`, calculee a la lecture.
//
// # LES ZONES
//
// Elle lit aussi, dans le meme bilan (`shotStats[].weapons[].zones` et `zoneUnknown`), les touches de chaque arme par
// zone du corps de la cible, et les range dans les huit colonnes `zone_*` (cf. weaponaccuracy_zones.go). Le bilan est
// le denominateur de la precision ; `hits[]` est un autre compte et n'est plus lu. La tete est la zone tete : elle
// compte la tete sur bouclier actif, que la categorie `Headshot` ne marquait pas. Les zones ne sont connues que pour
// un document au schema `SchemaZonesMin` ou plus dont une arme au moins porte une zone nommee ; sinon NULL pour tout
// le match, jamais 0, et jamais de repli sur l'ancienne colonne `head_hits`. Chaque passe porte
// `weaponprecision.ProjectionRev`.
//
// # LA FORME, CALQUEE SUR flaggrabsnet.go
//
//	SUR DISQUE, PAS LE BLOB   le document est deja lu et deserialise par [Deriver].
//	PROJETER PUIS ECRIRE      toutes les projections se font AVANT d'acquerir le writer.
//	SEGMENT WRITER COURT      partage par la passe (writerUnique).
//	VIA `internal/persist`    INSERT-only (ADR 0019/0026/0030).
//
// # LE GATE : UNE CAPABILITY, JAMAIS UN SLUG
//
// `film.weapon_accuracy` (games.CapFilmWeaponAccuracy). Un titre sans elle ne produit rien (DEBUG).
//
// # CE QUI N'EST PAS RANGE, ET POURQUOI
//
//	les bots                 la table est cle par xuid ; un bot n'a que son `bid(N.0)` ;
//	les touches sans arme    l'entree de `weapons[]` sans `w` ne se rattache a aucune arme ;
//	les armes a zero         ni tir ni touche : pas une mesure.
//
// Un joueur INSUFFISANT est range avec `sufficient = FALSE` : c'est le lecteur qui le filtre.

import (
	"context"
	"log/slog"
	"math"
	"strconv"
	"strings"

	"levelup/go-api/internal/analysis"
	"levelup/go-api/internal/analysis/weaponprecision"
	"levelup/go-api/internal/ctxkeys"
	"levelup/go-api/internal/games"
	"levelup/go-api/internal/observability"
	"levelup/go-api/internal/persist"

	"github.com/JGtm/halo-infinite-film-decoder/replay"
)

// weaponIDMin : sous cette valeur un identifiant n'est pas celui d'une arme filmshell (0, 1 et 2 sont
// les sentinelles grenade, melee et vehicule d'`analysis`).
const weaponIDMin = 3

// passePrecisionPrete : une projection reussie, prete a persister.
type passePrecisionPrete struct {
	matchID string
	batch   persist.WeaponAccuracyBatch
}

// SchemaZonesMin est le premier schema de document de rejeu qui porte les zones par arme du bilan de tirs. Un
// document d'un schema inferieur n'a aucune zone : ses lignes restent « zones inconnues ».
const SchemaZonesMin = 156

// DocumentPrecision est la part d'un document de rejeu que la projection de la precision par arme lit : sa
// version de schema et le bilan de tirs. Le rattrapage ne decode que ces deux champs.
type DocumentPrecision struct {
	SchemaVersion int               `json:"schemaVersion"`
	ShotStats     []replay.ShotStat `json:"shotStats"`
}

// ProjeterPrecisionParArme tire d'UN document range la passe a ecrire. Rend une passe VIDE (MatchID
// vide) quand il n'y a rien a ecrire : document sans bilan par arme (schema anterieur a 130, film sans
// tir lu) ; ce n'est pas un defaut.
//
// EXPORTEE : le rattrapage CLI rejoue EXACTEMENT cette projection sur les artefacts deja ranges. `zones` dit si
// le titre porte `film.weapon_hit_zones` (voir ProjeterPrecision).
func ProjeterPrecisionParArme(ctx context.Context, matchID string, doc *replay.ReplayDocument, zones bool) persist.WeaponAccuracyBatch {
	return ProjeterPrecision(ctx, matchID, DocumentPrecision{SchemaVersion: doc.SchemaVersion, ShotStats: doc.ShotStats}, zones)
}

// ProjeterPrecision est la projection sur les deux champs que le rattrapage lit.
//
// ZONES : les touches de chaque arme par zone du corps, lues dans le bilan du joueur (cf. weaponaccuracy_zones.go
// pour la regle de leur connaissance). `zones` est la capability `film.weapon_hit_zones` du titre
// (games.CapFilmWeaponHitZones), lue par l'appelant : un titre qui ne l'a pas n'ecrit aucune zone (colonnes NULL).
func ProjeterPrecision(ctx context.Context, matchID string, doc DocumentPrecision, zones bool) persist.WeaponAccuracyBatch {
	out := persist.WeaponAccuracyBatch{MatchID: matchID, DocSchema: doc.SchemaVersion, ProjectionRev: weaponprecision.ProjectionRev}
	lecture := lectureDesZones{}
	vus := map[string]bool{}
	for i := range doc.ShotStats {
		s := &doc.ShotStats[i]
		if s.Bot || s.XUID == "" || analysis.IsBot(s.XUID) || vus[s.XUID] {
			continue
		}
		armes := armesDuBilan(s.Weapons, &lecture)
		if len(armes) == 0 {
			continue
		}
		vus[s.XUID] = true
		out.Players = append(out.Players, persist.WeaponAccuracyPlayer{XUID: s.XUID, Sufficient: s.Sufficient, Weapons: armes})
	}
	if len(out.Players) == 0 {
		return persist.WeaponAccuracyBatch{}
	}
	appliquerLesZones(ctx, &out, &lecture, zones)
	return out
}

// armesDuBilan convertit le bilan d'un joueur. Les entrees sans `w` (touches sans arme), a identifiant
// illisible ou sentinelle, et celles sans tir ni touche, sont ecartees ; deux entrees de meme arme se
// somment, zones comprises. La part approximative est bornee par son compte (un arrondi au centieme ne doit
// pas la faire depasser). Les zones de chaque ligne sont posees telles que lues ; `lecture` retient ce que le
// match en dit (appliquerLesZones decide ensuite si elles sont connues).
func armesDuBilan(ws []replay.WeaponStat, lecture *lectureDesZones) []persist.WeaponAccuracyWeapon {
	par := map[uint64]*persist.WeaponAccuracyWeapon{}
	cumul := map[uint64]*cumulEntrees{}
	var ordre []uint64
	for _, w := range ws {
		id, ok := identifiantDArme(w.Weapon)
		if !ok || (w.Shots <= 0 && w.Hits <= 0) {
			continue
		}
		a, vu := par[id]
		if !vu {
			a = &persist.WeaponAccuracyWeapon{WeaponID: id, Zones: &persist.WeaponZones{}}
			par[id] = a
			cumul[id] = &cumulEntrees{}
			ordre = append(ordre, id)
		}
		cumul[id].ajouter(&w)
		lecture.ajouter(a.Zones, &w)
		a.Shots += w.Shots
		a.Hits += w.Hits
		a.ShotsApprox += w.ShotsApprox
		a.HitsApprox += w.HitsApprox
	}
	out := make([]persist.WeaponAccuracyWeapon, 0, len(ordre))
	for _, id := range ordre {
		a := *par[id]
		cumul[id].absorberLesArrondis(&a)
		a.ShotsApprox = min(max(a.ShotsApprox, 0), a.Shots)
		a.HitsApprox = min(max(a.HitsApprox, 0), a.Hits)
		out = append(out, a)
	}
	return out
}

// cumulEntrees suit les entrees sommees d'une meme arme : leur nombre et si l'une d'elles est incoherente seule.
type cumulEntrees struct {
	n       int
	incoher bool
}

// ajouter compte l'entree `w` ; elle est incoherente quand la somme de ses zones (sans zone comprise) s'ecarte
// de ses touches de plus de [persist.WeaponZonesTolerance] : le controle se fait ENTREE par entree, car
// l'arrondi au centieme de chaque terme s'additionne sur les entrees sommees.
func (c *cumulEntrees) ajouter(w *replay.WeaponStat) {
	c.n++
	somme := w.ZoneUnknown
	for _, v := range w.Zones {
		somme += v
	}
	if math.Abs(somme-w.Hits) > persist.WeaponZonesTolerance {
		c.incoher = true
	}
}

// absorberLesArrondis ramene la somme des zones d'une ligne sommee sur ses touches, au prorata, quand chaque
// entree etait coherente et que l'ecart cumule ne tient qu'aux arrondis (au plus la tolerance d'UNE entree par
// entree). Une entree incoherente ou un ecart plus grand laisse la ligne telle quelle : le contrôle de
// [appliquerLesZones] l écarte.
func (c *cumulEntrees) absorberLesArrondis(a *persist.WeaponAccuracyWeapon) {
	if c.n < 2 || c.incoher || a.Zones == nil {
		return
	}
	somme := a.Zones.Sum()
	ecart := math.Abs(somme - a.Hits)
	if somme <= 0 || ecart == 0 || ecart > float64(c.n)*persist.WeaponZonesTolerance {
		return
	}
	f := a.Hits / somme
	z := a.Zones
	z.Head, z.Chest, z.Pelvis, z.LeftArm = z.Head*f, z.Chest*f, z.Pelvis*f, z.LeftArm*f
	z.RightArm, z.LeftLeg, z.RightLeg, z.Unknown = z.RightArm*f, z.LeftLeg*f, z.RightLeg*f, z.Unknown*f
}

// identifiantDArme lit la cle `0x...` d'une arme du document (cle de metadata.weapon_labels.weapon_id).
func identifiantDArme(w string) (uint64, bool) {
	if len(w) < 3 || !strings.HasPrefix(w, "0x") {
		return 0, false
	}
	id, err := strconv.ParseUint(w[2:], 16, 64)
	if err != nil || id < weaponIDMin {
		return 0, false
	}
	return id, true
}

// persisterPrecisionParArme projette puis ecrit la precision par arme des artefacts ranges du lot.
// Best-effort de bout en bout : aucun echec ne remonte au cycle, aucun ne se tait.
func persisterPrecisionParArme(ctx context.Context, d Deps, b *bilanDerivations, lus []artefactLu) {
	if len(lus) == 0 {
		return
	}
	titre := ctxkeys.TitleSlug(ctx)
	armee, incident := porteCapability(ctx, d, games.CapFilmWeaponAccuracy, "precision par arme", nil)
	if !armee {
		if incident {
			observability.AddIntT(titre, CompteurPrecisionArmeEchecs, int64(len(lus)))
			b.echecLot(lus)
		}
		return
	}
	zones, _ := porteCapability(ctx, d, games.CapFilmWeaponHitZones, "precision par arme (zones)", nil)
	prets := make([]passePrecisionPrete, 0, len(lus))
	for _, a := range lus {
		batch := ProjeterPrecisionParArme(ctx, a.matchID, a.doc, zones)
		if batch.MatchID == "" {
			slog.DebugContext(ctx, "post-sync: precision par arme — artefact sans bilan par arme", "match_id", a.matchID,
				"schema", a.doc.SchemaVersion)
			continue
		}
		prets = append(prets, passePrecisionPrete{matchID: a.matchID, batch: batch})
	}
	if len(prets) == 0 {
		return
	}
	ecrirePrecisionParArme(ctx, d, b, titre, prets)
}

// ecrirePrecisionParArme acquiert le writer, ecrit les passes et journalise le bilan.
func ecrirePrecisionParArme(ctx context.Context, d Deps, b *bilanDerivations, titre string, prets []passePrecisionPrete) {
	ids := make([]string, 0, len(prets))
	for i := range prets {
		ids = append(ids, prets[i].matchID)
	}
	if d.AcquireWriter == nil {
		slog.WarnContext(ctx, "post-sync: precision par arme NON persistee (aucun writer shared cable sur ce chemin)",
			"gamertag", d.Gamertag, "matchs", len(prets))
		observability.AddIntT(titre, CompteurPrecisionArmeEchecs, int64(len(prets)))
		echecFauteDeWriter(b, ids)
		return
	}
	db, release, err := d.AcquireWriter(ctx)
	if err != nil {
		slog.WarnContext(ctx, "post-sync: writer shared indisponible, precision par arme non persistee",
			"gamertag", d.Gamertag, "matchs", len(prets), "err", err)
		observability.AddIntT(titre, CompteurPrecisionArmeEchecs, int64(len(prets)))
		echecFauteDeWriter(b, ids)
		return
	}
	defer release()
	p := persist.NewWeaponAccuracyPersister(db)
	ecrits, echecs := 0, 0
	for i := range prets {
		if err := p.PersistPass(ctx, prets[i].batch); err != nil {
			slog.ErrorContext(ctx, "post-sync: ecriture de la precision par arme echouee",
				"match_id", prets[i].matchID, "err", err)
			echecs++
			b.echec(prets[i].matchID)
			continue
		}
		ecrits++
	}
	observability.AddIntT(titre, CompteurPrecisionArmeEcrits, int64(ecrits))
	observability.AddIntT(titre, CompteurPrecisionArmeEchecs, int64(echecs))
	slog.InfoContext(ctx, "post-sync: precision par arme persistee", "gamertag", d.Gamertag, "ecrits", ecrits, "echecs", echecs)
}
