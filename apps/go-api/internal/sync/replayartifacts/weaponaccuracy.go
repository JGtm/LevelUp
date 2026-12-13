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
// # LES TETES
//
// Elle compte aussi, dans `hits[]`, les touches de categorie `Headshot` dont le joueur est l'auteur, par arme
// (`killscope.IsHeadshotCategory`), et les range dans `head_hits`. Elles ne sont connues que si le document porte au moins une
// touche categorisee ; sinon NULL, jamais 0. Elles sont bornees par les touches du bilan, et c'est le bilan, non le
// nombre de `hits[]`, qui sert de denominateur a la lecture. Chaque passe porte `weaponprecision.ProjectionRev`.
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
	"levelup/go-api/internal/domain/killscope"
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

// DocumentPrecision est la part d'un document de rejeu que la projection de la precision par arme lit : sa
// version de schema, ses touches et le bilan de tirs. Le rattrapage ne decode que ces trois champs.
type DocumentPrecision struct {
	SchemaVersion int               `json:"schemaVersion"`
	Hits          []replay.Hit      `json:"hits"`
	ShotStats     []replay.ShotStat `json:"shotStats"`
}

// ProjeterPrecisionParArme tire d'UN document range la passe a ecrire. Rend une passe VIDE (MatchID
// vide) quand il n'y a rien a ecrire : document sans bilan par arme (schema anterieur a 130, film sans
// tir lu) ; ce n'est pas un defaut.
//
// EXPORTEE : le rattrapage CLI rejoue EXACTEMENT cette projection sur les artefacts deja ranges. `tetes` dit si
// le titre porte `film.weapon_head_hits` (voir ProjeterPrecision).
func ProjeterPrecisionParArme(matchID string, doc *replay.ReplayDocument, tetes bool) persist.WeaponAccuracyBatch {
	return ProjeterPrecision(matchID, DocumentPrecision{SchemaVersion: doc.SchemaVersion, Hits: doc.Hits, ShotStats: doc.ShotStats}, tetes)
}

// ProjeterPrecision est la projection sur les trois champs que le rattrapage lit.
//
// TETES : le nombre de touches `Headshot` dont le joueur est l'auteur, par arme. Il n'est connu que si le document
// porte au moins une touche categorisee (n'importe quelle categorie : le document n'a aucun indicateur de lecture
// des categories, et un build sans categorie n'en porte aucune) ; sinon les tetes sont inconnues (nil), jamais 0.
// Connues, une arme sans tete vaut 0. Les tetes d'une arme sont bornees par ses touches du bilan.
//
// `tetes` est la capability `film.weapon_head_hits` du titre (games.CapFilmWeaponHeadHits), lue par l'appelant : un
// titre qui ne l'a pas n'ecrit aucune tete (colonne NULL), comme un document sans categorie.
func ProjeterPrecision(matchID string, doc DocumentPrecision, tetes bool) persist.WeaponAccuracyBatch {
	out := persist.WeaponAccuracyBatch{MatchID: matchID, DocSchema: doc.SchemaVersion, ProjectionRev: weaponprecision.ProjectionRev}
	var parAuteur map[string]map[uint64]int64
	connues := false
	if tetes {
		parAuteur, connues = compterTetes(doc.Hits)
	}
	vus := map[string]bool{}
	for i := range doc.ShotStats {
		s := &doc.ShotStats[i]
		if s.Bot || s.XUID == "" || analysis.IsBot(s.XUID) || vus[s.XUID] {
			continue
		}
		armes := armesDuBilan(s.Weapons)
		if len(armes) == 0 {
			continue
		}
		vus[s.XUID] = true
		if connues {
			attribuerTetes(armes, parAuteur[s.XUID])
		}
		out.Players = append(out.Players, persist.WeaponAccuracyPlayer{XUID: s.XUID, Sufficient: s.Sufficient, Weapons: armes})
	}
	if len(out.Players) == 0 {
		return persist.WeaponAccuracyBatch{}
	}
	return out
}

// compterTetes rend, par auteur puis par arme, les touches `Headshot`, et si le document porte une categorie.
// Une touche sans arme lisible n'est rattachee a aucune ligne du bilan.
func compterTetes(hits []replay.Hit) (map[string]map[uint64]int64, bool) {
	out := map[string]map[uint64]int64{}
	connues := false
	for i := range hits {
		h := &hits[i]
		if h.Category == "" {
			continue
		}
		connues = true
		if !killscope.IsHeadshotCategory(h.Category) || h.Shooter == "" {
			continue
		}
		id, ok := identifiantDArme(h.Weapon)
		if !ok {
			continue
		}
		if out[h.Shooter] == nil {
			out[h.Shooter] = map[uint64]int64{}
		}
		out[h.Shooter][id]++
	}
	return out, connues
}

// attribuerTetes pose sur chaque arme du bilan ses tetes (0 quand le joueur n'en a pas), plafonnees par les
// touches du bilan (arrondi superieur) et par les tirs.
func attribuerTetes(armes []persist.WeaponAccuracyWeapon, parArme map[uint64]int64) {
	for i := range armes {
		a := &armes[i]
		n := min(parArme[a.WeaponID], int64(math.Ceil(a.Hits-1e-9)))
		if a.Shots > 0 {
			n = min(n, int64(a.Shots))
		}
		n = max(n, 0)
		a.HeadHits = &n
	}
}

// armesDuBilan convertit le bilan d'un joueur. Les entrees sans `w` (touches sans arme), a identifiant
// illisible ou sentinelle, et celles sans tir ni touche, sont ecartees ; deux entrees de meme arme se
// somment. La part approximative est bornee par son compte (un arrondi au centieme ne doit pas la
// faire depasser).
func armesDuBilan(ws []replay.WeaponStat) []persist.WeaponAccuracyWeapon {
	par := map[uint64]*persist.WeaponAccuracyWeapon{}
	var ordre []uint64
	for _, w := range ws {
		id, ok := identifiantDArme(w.Weapon)
		if !ok || (w.Shots <= 0 && w.Hits <= 0) {
			continue
		}
		a, vu := par[id]
		if !vu {
			a = &persist.WeaponAccuracyWeapon{WeaponID: id}
			par[id] = a
			ordre = append(ordre, id)
		}
		a.Shots += w.Shots
		a.Hits += w.Hits
		a.ShotsApprox += w.ShotsApprox
		a.HitsApprox += w.HitsApprox
	}
	out := make([]persist.WeaponAccuracyWeapon, 0, len(ordre))
	for _, id := range ordre {
		a := *par[id]
		a.ShotsApprox = min(max(a.ShotsApprox, 0), a.Shots)
		a.HitsApprox = min(max(a.HitsApprox, 0), a.Hits)
		out = append(out, a)
	}
	return out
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
	tetes, _ := porteCapability(ctx, d, games.CapFilmWeaponHeadHits, "precision par arme (tetes)", nil)
	prets := make([]passePrecisionPrete, 0, len(lus))
	for _, a := range lus {
		batch := ProjeterPrecisionParArme(a.matchID, a.doc, tetes)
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
