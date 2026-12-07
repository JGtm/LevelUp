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
	"strconv"
	"strings"

	"levelup/go-api/internal/analysis"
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

// ProjeterPrecisionParArme tire d'UN document range la passe a ecrire. Rend une passe VIDE (MatchID
// vide) quand il n'y a rien a ecrire : document sans bilan par arme (schema anterieur a 130, film sans
// tir lu) ; ce n'est pas un defaut.
//
// EXPORTEE : le rattrapage CLI rejoue EXACTEMENT cette projection sur les artefacts deja ranges.
func ProjeterPrecisionParArme(matchID string, doc *replay.ReplayDocument) persist.WeaponAccuracyBatch {
	out := persist.WeaponAccuracyBatch{MatchID: matchID, DocSchema: doc.SchemaVersion}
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
		out.Players = append(out.Players, persist.WeaponAccuracyPlayer{XUID: s.XUID, Sufficient: s.Sufficient, Weapons: armes})
	}
	if len(out.Players) == 0 {
		return persist.WeaponAccuracyBatch{}
	}
	return out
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
	prets := make([]passePrecisionPrete, 0, len(lus))
	for _, a := range lus {
		batch := ProjeterPrecisionParArme(a.matchID, a.doc)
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
