package replayartifacts

// roles.go — LES RÔLES MVP ET LVP DANS LE TEMPS D'UN MATCH, PERSISTÉS AU FIL DE L'EAU.
//
// # CE QUE CE FICHIER FAIT
//
// Il LIT les cumuls de chaque joueur dans l'artefact rangé (`scoreTimeline.players[]` : frags, morts,
// assistances, score, tirs à la tête, plus longue série ; médailles d'élimination parfaite ; dégâts,
// tirs et touches pour l'estimation), les joint au TABLEAU FINAL du match lu en base (la ligne que lit
// le badge de fin de match), passe le tout au calcul pur `analysis/roletimeline` avec la fenêtre de la
// partie jouée, et transporte le résultat vers `persist.RoleTimelinePersister`. Aucune règle de
// classement n'est écrite ici : elle vit dans `analysis.ComputeMVPLVP`.
// Les éliminations parfaites du tableau final sont celles du film quand il les rend lisibles
// ([PerfectKillsDuFilm], perfect_film.go), comme le badge lui-même.
//
// # LA FENÊTRE
//
// La même que la Mainmise (leadshare.go) : coup d'envoi mesuré dans le film, fin à la durée du match
// au registre bornée par la dernière image. Elle se lit par [IdentitesMainmise].
//
// # LES REFUS
//
// TOUT REFUS S'ÉCRIT : une ligne `match` non mesurée avec sa raison (`roletimeline.Reason*`), jamais
// « aucun rôle » qui se lirait comme une mesure. Un match sans artefact n'a aucune ligne.
//
// # LE MÊME SCHÉMA DE LECTURE QUE LA MAINMISE
//
// L'identité du match et son tableau final se lisent dans un segment de LECTURE court, AVANT la
// première famille qui écrit. Un match dont ces lectures échouent n'est ni projeté ni marqué : le
// rattrapage le rejouera.

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"sort"

	"levelup/go-api/internal/analysis/leadshare"
	"levelup/go-api/internal/analysis/roletimeline"
	"levelup/go-api/internal/ctxkeys"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/games"
	"levelup/go-api/internal/observability"
	"levelup/go-api/internal/persist"
	duckdbpkg "levelup/go-api/internal/platform/duckdb"

	"github.com/JGtm/halo-infinite-film-decoder/replay"
)

// Les clés des compteurs du film (`scoreTimeline.players[].stats`) et le nom de la médaille
// d'élimination parfaite, tels que le décodeur les publie : des valeurs de donnée, jamais des libellés.
const (
	statTirsALaTete     = "headshots"
	statPlusLongueSerie = "maxSpree"
	medailleParfaite    = "Perfect"
)

// MatchRoles : ce que la projection lit en base pour UN match : sa fenêtre et son tableau final.
type MatchRoles struct {
	Ident   IdentiteMainmise
	Tableau []domain.ScoreboardRaw
}

// LireMatchsRoles lit, pour un lot de matchs, la fenêtre (registre) et le tableau final. Un match
// absent du registre ou sans ligne au tableau est absent du résultat. EXPORTÉE pour le rattrapage.
func LireMatchsRoles(ctx context.Context, db *sql.DB, titleSlug string, ids []string) (map[string]MatchRoles, error) {
	idents, err := IdentitesMainmise(ctx, db, ids)
	if err != nil {
		return nil, err
	}
	out := make(map[string]MatchRoles, len(idents))
	for id, ident := range idents {
		tableau, err := duckdbpkg.LireTableauFinal(ctx, db, titleSlug, id)
		if err != nil {
			return nil, fmt.Errorf("rôles: tableau final de %s: %w", id, err)
		}
		if len(tableau) > 0 {
			out[id] = MatchRoles{Ident: ident, Tableau: tableau}
		}
	}
	return out, nil
}

// ProjeterRoles tire d'UN document rangé et du tableau final la passe à écrire. Rend TOUJOURS une
// passe (MatchID non vide) : « non mesuré » s'écrit avec sa raison. EXPORTÉE : le rattrapage rejoue
// EXACTEMENT cette projection.
func ProjeterRoles(matchID string, doc *replay.ReplayDocument, m MatchRoles) persist.RoleTimelineBatch {
	out := persist.RoleTimelineBatch{MatchID: matchID, CalcRev: roletimeline.Rev, SliceMS: roletimeline.SliceMS}
	if doc != nil {
		out.DocSchema = doc.SchemaVersion
	}
	if r := refusDesCourbes(doc); r != roletimeline.ReasonNone {
		out.Reason = string(r)
		return out
	}
	res, r := roletimeline.Compute(EntreeDesRoles(doc, m))
	if r != roletimeline.ReasonNone {
		out.Reason = string(r)
		return out
	}
	out.Measured, out.MeasuredMS, out.Estimated = true, res.MeasuredMS, res.Estimated
	for _, p := range res.Players {
		out.Players = append(out.Players, persist.RoleTimelinePlayer{XUID: p.XUID,
			MVPMS: p.MVPMS, LVPMS: p.LVPMS, RankedMS: p.RankedMS, JoinedMS: p.JoinedMS})
	}
	for _, s := range res.Slices {
		out.Slices = append(out.Slices, persist.RoleTimelineSlice{Index: s.Index, StartMS: s.StartMS,
			EndMS: s.EndMS, MVPXUID: s.MVPXUID, LVPXUID: s.LVPXUID})
	}
	return out
}

// refusDesCourbes dit pourquoi les courbes des joueurs ne se lisent pas, ou ReasonNone.
func refusDesCourbes(doc *replay.ReplayDocument) roletimeline.Reason {
	if doc == nil || doc.ScoreTimeline == nil || len(doc.ScoreTimeline.Players) == 0 {
		return roletimeline.ReasonScoreMissing
	}
	if cov := scoreCoverage(doc); cov != nil && cov.Truncated {
		return roletimeline.ReasonScoreTruncated
	}
	return roletimeline.ReasonNone
}

// EntreeDesRoles convertit le document et le tableau final en entrée du calcul pur. Une ligne du
// tableau sans courbe dans le film garde Named faux (le calcul refuse si c'est un humain). EXPORTÉE
// pour les mesures sur le parc.
func EntreeDesRoles(doc *replay.ReplayDocument, m MatchRoles) roletimeline.Input {
	courbes := make(map[string]replay.PlayerScore, len(doc.ScoreTimeline.Players))
	for _, p := range doc.ScoreTimeline.Players {
		courbes[p.XUID] = p
	}
	retenus := false
	if cov := scoreCoverage(doc); cov != nil {
		retenus = cov.StatsWithheld > 0
	}
	arrivees, parfaites, late := arriveesDuRoster(doc.Roster), parfaitesParJoueur(doc.Medals), sourcesEstimees(doc)
	in := roletimeline.Input{Clock: leadshare.Clock{
		OriginMS: doc.OriginMs, T0FilmMS: coupDEnvoiRetenu(doc.T0FilmMs, m.Ident.DurationSeconds),
		DurationSeconds: m.Ident.DurationSeconds, FrameIntervalMS: doc.FrameIntervalMS, FrameCount: doc.FrameCount,
	}}
	for _, row := range appliquerParfaitesDuFilm(m.Tableau, doc) {
		p := roletimeline.Player{Final: row, JoinFrame: arrivees[row.XUID], PerfectKills: parfaites[row.XUID],
			Late: late[row.XUID]}
		if c, ok := courbes[row.XUID]; ok {
			connus := c.Stats != nil || !retenus
			p.Named = true
			p.Kills, p.Deaths, p.Assists, p.Score = paliers(c.Kills.Total), paliers(c.Deaths.Total),
				paliers(c.Assists.Total), paliers(c.Score.Total)
			p.Headshots, p.HeadshotsKnown = paliers(c.Stats[statTirsALaTete].Total), connus
			p.MaxSpree, p.SpreeKnown = paliersDesManches(c.Stats[statPlusLongueSerie]), connus
		}
		in.Players = append(in.Players, p)
	}
	return in
}

func paliers(ticks []replay.ScoreTick) []roletimeline.Tick {
	out := make([]roletimeline.Tick, 0, len(ticks))
	for _, t := range ticks {
		out = append(out, roletimeline.Tick{Frame: t.T, Value: t.V})
	}
	return out
}

// paliersDesManches rend les valeurs de toutes les manches d'un compteur (et son total s'il en a
// un) : le calcul en prend le maximum courant.
func paliersDesManches(s replay.ScoreSeries) []roletimeline.Tick {
	out := paliers(s.Total)
	for _, r := range s.Rounds {
		out = append(out, paliers(r.Points)...)
	}
	return out
}

// arriveesDuRoster rend la première image de présence de chaque joueur du roster.
func arriveesDuRoster(roster []replay.RosterEntry) map[string]int {
	out := make(map[string]int, len(roster))
	for _, r := range roster {
		for _, pr := range r.Presence {
			if cur, ok := out[r.XUID]; !ok || pr.From < cur {
				out[r.XUID] = pr.From
			}
		}
	}
	return out
}

// parfaitesParJoueur rend les images des médailles d'élimination parfaite de chaque joueur.
func parfaitesParJoueur(medals []replay.Medal) map[string][]int {
	out := map[string][]int{}
	for _, m := range medals {
		if m.Name == medailleParfaite {
			out[m.XUID] = append(out[m.XUID], m.T)
		}
	}
	return out
}

// sourcesEstimees rend, par joueur, les événements du film qui estiment ses dégâts et sa précision :
// dégâts infligés et subis (points de bouclier et de corps), tirs (rattachés à un slot, rendu au
// joueur dont la vie tient ce slot à cet instant) et touches.
func sourcesEstimees(doc *replay.ReplayDocument) map[string]roletimeline.LateSource {
	out := map[string]roletimeline.LateSource{}
	ajouter := func(xuid string, f func(*roletimeline.LateSource)) {
		if xuid == "" {
			return
		}
		s := out[xuid]
		f(&s)
		out[xuid] = s
	}
	for _, d := range doc.Damage {
		ev := roletimeline.Event{Frame: d.T, Amount: d.Shield + d.Body}
		ajouter(d.Attacker, func(s *roletimeline.LateSource) { s.DamageDealt = append(s.DamageDealt, ev) })
		ajouter(d.Victim, func(s *roletimeline.LateSource) { s.DamageTaken = append(s.DamageTaken, ev) })
	}
	for _, h := range doc.Hits {
		ajouter(h.Shooter, func(s *roletimeline.LateSource) {
			s.ShotsHit = append(s.ShotsHit, roletimeline.Event{Frame: h.T, Amount: 1})
		})
	}
	porteur := porteursDesSlots(doc.Tracks)
	for _, sh := range doc.Shots {
		ajouter(porteur(sh.Slot, sh.T), func(s *roletimeline.LateSource) {
			s.ShotsFired = append(s.ShotsFired, roletimeline.Event{Frame: sh.T, Amount: 1})
		})
	}
	return out
}

// porteursDesSlots rend la fonction (slot, image) -> xuid de la dernière vie ouverte sur ce slot au
// plus tard à cette image ; "" quand aucune vie nommée ne la tient.
func porteursDesSlots(tracks []replay.Track) func(slot uint32, frame int) string {
	type vie struct {
		debut int
		xuid  string
	}
	parSlot := map[uint32][]vie{}
	for _, t := range tracks {
		parSlot[t.Slot] = append(parSlot[t.Slot], vie{debut: t.StartFrame, xuid: t.XUID})
	}
	for _, v := range parSlot {
		sort.SliceStable(v, func(i, j int) bool { return v[i].debut < v[j].debut })
	}
	return func(slot uint32, frame int) string {
		vies := parSlot[slot]
		i := sort.Search(len(vies), func(i int) bool { return vies[i].debut > frame })
		if i == 0 {
			return ""
		}
		return vies[i-1].xuid
	}
}

// passeRolesPrete : une projection prête à persister.
type passeRolesPrete struct {
	matchID string
	batch   persist.RoleTimelineBatch
}

// preparerRoles fait tout ce qui précède l'écriture : porte de capability, identité et tableau final
// des matchs (segment de LECTURE court), projection. Best-effort : aucun échec ne remonte, aucun ne
// se tait. Une référence illisible (registre, tableau) inscrit le match en échec, sans passe écrite :
// le rattrapage le rejouera. Un match sans courbes de joueurs est un refus MESURÉ, écrit sans lecture.
func preparerRoles(ctx context.Context, d Deps, b *bilanDerivations, lus []artefactLu) []passeRolesPrete {
	if len(lus) == 0 {
		return nil
	}
	titre := ctxkeys.TitleSlug(ctx)
	armee, incident := porteCapability(ctx, d, games.CapFilmRoleTimeline, "roles", nil)
	if !armee {
		if incident {
			observability.AddIntT(titre, CompteurRolesEchecs, int64(len(lus)))
			b.echecLot(lus)
		}
		return nil
	}
	var prets []passeRolesPrete
	var lisibles []artefactLu
	for _, a := range lus {
		if refusDesCourbes(a.doc) != roletimeline.ReasonNone {
			prets = append(prets, passeRolesPrete{a.matchID, ProjeterRoles(a.matchID, a.doc, MatchRoles{})})
			continue
		}
		lisibles = append(lisibles, a)
	}
	if len(lisibles) == 0 {
		return prets
	}
	lus2, ok := lireMatchsRoles(ctx, d, b, titre, lisibles)
	if !ok {
		return prets
	}
	for _, a := range lisibles {
		m, connu := lus2[a.matchID]
		if !connu {
			slog.ErrorContext(ctx, "post-sync: rôles — match absent du registre ou sans tableau final : NON projeté, NON marqué",
				"titleSlug", d.TitleSlug, "match_id", a.matchID)
			observability.AddIntT(titre, CompteurRolesEchecs, 1)
			b.echec(a.matchID)
			continue
		}
		prets = append(prets, passeRolesPrete{a.matchID, ProjeterRoles(a.matchID, a.doc, m)})
	}
	return prets
}

// lireMatchsRoles lit identités et tableaux du lot par un SEGMENT DE LECTURE court. ok faux = la
// lecture a échoué : le lot est inscrit en échec au bilan et compté.
func lireMatchsRoles(
	ctx context.Context, d Deps, b *bilanDerivations, titre string, lus []artefactLu,
) (map[string]MatchRoles, bool) {
	echec := func(motif string, err error) (map[string]MatchRoles, bool) {
		slog.ErrorContext(ctx, "post-sync: rôles — registre ou tableau final illisible : lot NON projeté, "+
			"NON marqué (le rattrapage le rejouera)",
			"titleSlug", d.TitleSlug, "matchs", len(lus), "motif", motif, "err", err)
		observability.AddIntT(titre, CompteurRolesEchecs, int64(len(lus)))
		b.echecLot(lus)
		return nil, false
	}
	if d.WithRead == nil {
		return echec("aucun segment de lecture câblé", nil)
	}
	var out map[string]MatchRoles
	var lecture error
	ouvert := false
	d.WithRead(ctx, "roles", func(sharedDB *sql.DB) {
		ouvert = true
		out, lecture = LireMatchsRoles(ctx, sharedDB, d.TitleSlug, matchIDsDuLot(lus))
	})
	if !ouvert || lecture != nil {
		return echec(fmt.Sprintf("segment_ouvert=%v", ouvert), lecture)
	}
	return out, true
}

// ecrireRoles acquiert le writer et écrit les passes DÉJÀ projetées, une transaction par match.
func ecrireRoles(ctx context.Context, d Deps, b *bilanDerivations, prets []passeRolesPrete) {
	if len(prets) == 0 {
		return
	}
	titre := ctxkeys.TitleSlug(ctx)
	ids := make([]string, 0, len(prets))
	for _, p := range prets {
		ids = append(ids, p.matchID)
	}
	if d.AcquireWriter == nil {
		slog.WarnContext(ctx, "post-sync: rôles NON persistés (aucun writer shared câblé sur ce chemin)",
			"gamertag", d.Gamertag, "matchs", len(prets))
		observability.AddIntT(titre, CompteurRolesEchecs, int64(len(prets)))
		echecFauteDeWriter(b, ids)
		return
	}
	db, release, err := d.AcquireWriter(ctx)
	if err != nil {
		slog.WarnContext(ctx, "post-sync: writer shared indisponible, rôles non persistés",
			"gamertag", d.Gamertag, "matchs", len(prets), "err", err)
		observability.AddIntT(titre, CompteurRolesEchecs, int64(len(prets)))
		echecFauteDeWriter(b, ids)
		return
	}
	defer release()
	p := persist.NewRoleTimelinePersister(db)
	ecrits, echecs, nonMesures := 0, 0, 0
	for _, pr := range prets {
		if err := p.PersistPass(ctx, pr.batch); err != nil {
			slog.ErrorContext(ctx, "post-sync: écriture des rôles échouée", "match_id", pr.matchID, "err", err)
			echecs++
			b.echec(pr.matchID)
			continue
		}
		ecrits++
		if !pr.batch.Measured {
			nonMesures++
		}
	}
	observability.AddIntT(titre, CompteurRolesEcrits, int64(ecrits))
	observability.AddIntT(titre, CompteurRolesNonMesures, int64(nonMesures))
	observability.AddIntT(titre, CompteurRolesEchecs, int64(echecs))
	slog.InfoContext(ctx, "post-sync: rôles persistés", "gamertag", d.Gamertag, "ecrits", ecrits,
		"non_mesures", nonMesures, "echecs", echecs)
}
