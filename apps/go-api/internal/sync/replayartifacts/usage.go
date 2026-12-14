package replayartifacts

// usage.go — LE RÉSUMÉ D'USAGE ÉQUIPEMENT/SOCLES, PERSISTÉ AU FIL DE L'EAU.
//
// # CE QUE CE FICHIER FAIT
//
// Chaque artefact QUI VIENT D'ÊTRE RANGÉ est projeté en résumé d'usage
// (replay.BuildUsageSummary — tractions de grappin, épisodes camo/surbouclier, poses,
// prises de socle) puis persisté dans `shared.match_usage_players` +
// `shared.match_usage_films` (chantier session-usage, décision utilisateur 2026-09-04 :
// « il faut les sauvegarder en BDD lors du sync »). Jamais un second décodage de film,
// jamais une autre passe — le document vient d'être rangé, on le projette.
//
// LE DÉCLENCHEUR EST LE RANGEMENT, PAS LA CUISSON (constat A1, corrigé le 2026-09-06) :
// l'appelant est [Deriver] (derivations.go), qui est lui-même appelé par les DEUX
// rangeurs (cuisson locale et dépôt d'ouvrier) et par le rattrapage. Ce fichier ne lit
// plus le disque : il reçoit le document déjà lu et désérialisé UNE fois pour toutes les
// dérivations.
//
// # LA FORME, CALQUÉE SUR LE REPORT DU COUP D'ENVOI (coupdenvoi.go)
//
//	SUR DISQUE, PAS LE BLOB   le document vient de l'artefact TEL QU'IL EST RANGÉ (lu par
//	                          [Deriver]). `StoreArtifact` peut REFUSER les octets candidats
//	                          (garde anti-régression) et conserver l'artefact précédent :
//	                          projeter le candidat écrirait en base un résumé que le
//	                          disque ne porte pas.
//	PROJETER PUIS ÉCRIRE      toutes les projections se font AVANT d'acquérir le writer :
//	                          jamais un handle partagé tenu pendant un travail évitable.
//	SEGMENT WRITER COURT      acquis APRÈS toute cuisson, relâché aussitôt — même burst
//	                          borné (au plus maxPerCycle matchs) que le report du T0.
//	VIA `internal/persist`    l'écriture vit dans persist.UsageSummaryPersister,
//	                          INSERT-only (ADR 0019/0026/0030) ; ce fichier garde la
//	                          LECTURE et la DÉCISION.
//
// # LE GATE : UNE CAPABILITY, JAMAIS UN SLUG
//
// `film.usage_summary` (games.CapFilmUsageSummary, capabilities.toml du titre) gouverne
// la production. Un titre sans la clé — Halo 5 n'a pas de décodeur de film, donc pas
// d'artefact — ne produit RIEN, silence propre en DEBUG (ratchet
// no_slug_comparison_test.go). Le TOML est relu à chaque cycle QUI A CUIT quelque chose :
// c'est au plus une petite lecture par cycle, et elle suit les règles vivantes sans
// redémarrage (même esprit que Hook.Placement).
//
// # CE QUI N'EST PAS RÉSUMÉ ICI
//
// Les artefacts que personne ne range et que le rattrapage n'a pas encore atteints. Depuis
// le 2026-09-06 le rattrapage des dérivés existe (derivations_backlog.go) : le corpus
// déjà sur disque converge de lui-même, cinq artefacts par cycle. Le backfill CLI
// (`levelup backfill-usage-summary`) reste le moyen de le forcer d'un coup.

import (
	"context"
	"log/slog"

	"levelup/go-api/internal/ctxkeys"
	"levelup/go-api/internal/games"
	"levelup/go-api/internal/observability"
	"levelup/go-api/internal/persist"

	"github.com/JGtm/halo-infinite-film-decoder/decfilm"
	"github.com/JGtm/halo-infinite-film-decoder/replay"
)

// resumeUsagePret : une projection prête à persister.
type resumeUsagePret struct {
	matchID string
	summary replay.UsageSummary
	// levelUp : les mesures de LevelUp (bouclier, vengeances) rangees a cote du resume.
	levelUp persist.UsageLevelUp
}

// capabilityUsageArmee dit si le titre déclare `film.usage_summary`, et DIT POURQUOI
// quand la réponse est non : un TOML illisible est un INCIDENT (WARN, et `incident`
// vrai — le lot du cycle compte alors en échecs, c'est le contrat écrit de
// CompteurUsageEchecs, revue adversariale 2026-09-04) ; une clé absente est une
// configuration de titre (DEBUG, aucun compteur) — les deux se distinguent de
// « l'étape n'a jamais tourné ».
func capabilityUsageArmee(ctx context.Context, d Deps) (armee, incident bool) {
	return porteCapability(ctx, d, games.CapFilmUsageSummary, "résumé d'usage", nil)
}

// persisterResumesUsage projette puis écrit les résumés des artefacts rangés du lot.
// Best-effort de bout en bout, comme toute l'étape : aucun échec ne remonte au cycle,
// mais aucun ne se tait non plus.
func persisterResumesUsage(ctx context.Context, d Deps, b *bilanDerivations, lus []artefactLu) {
	if len(lus) == 0 {
		return
	}
	titre := ctxkeys.TitleSlug(ctx)
	if armee, incident := capabilityUsageArmee(ctx, d); !armee {
		if incident {
			// Capabilities illisibles : le lot entier du cycle est écarté — un DÉFAUT,
			// compté comme tel (le WARN seul ne nourrit aucun monitoring), et AUCUN de ces
			// matchs n'est marqué dérivé (constat C1).
			observability.AddIntT(titre, CompteurUsageEchecs, int64(len(lus)))
			b.echecLot(lus)
		}
		return
	}
	prets := projeterResumesUsage(lus)
	echecs := 0
	if len(prets) == 0 {
		return
	}
	journaliserCouvertureUsage(ctx, d, prets)
	journaliserReplisUsage(ctx, d, prets)
	if d.AcquireWriter == nil {
		// DÉGRADATION VOULUE, PAS UN SILENCE : même cas que le report du T0 — un chemin
		// de sync sans writer câblé cuit ses artefacts mais ne résume rien.
		slog.WarnContext(ctx, "post-sync: résumé d'usage NON persisté (aucun writer shared câblé sur ce chemin)",
			"gamertag", d.Gamertag, "matchs", len(prets))
		observability.AddIntT(titre, CompteurUsageEchecs, int64(echecs+len(prets)))
		echecUsage(b, prets)
		return
	}
	db, release, err := d.AcquireWriter(ctx)
	if err != nil {
		slog.WarnContext(ctx, "post-sync: writer shared indisponible, résumé d'usage non persisté",
			"gamertag", d.Gamertag, "matchs", len(prets), "err", err)
		observability.AddIntT(titre, CompteurUsageEchecs, int64(echecs+len(prets)))
		echecUsage(b, prets)
		return
	}
	defer release()
	p := persist.NewUsageSummaryPersister(db)
	ecrits := 0
	for i := range prets {
		if err := p.PersistPass(ctx, prets[i].matchID, &prets[i].summary, prets[i].levelUp); err != nil {
			slog.WarnContext(ctx, "post-sync: écriture du résumé d'usage échouée",
				"match_id", prets[i].matchID, "err", err)
			echecs++
			b.echec(prets[i].matchID)
			continue
		}
		ecrits++
	}
	observability.AddIntT(titre, CompteurUsageEcrits, int64(ecrits))
	observability.AddIntT(titre, CompteurUsageEchecs, int64(echecs))
	slog.InfoContext(ctx, "post-sync: résumé d'usage persisté",
		"gamertag", d.Gamertag, "ecrits", ecrits, "echecs", echecs)
}

// echecUsage enregistre au bilan que ces résumés n'ont pas été persistés faute de writer :
// sans cette trace, la marque de dérivation se poserait sur un match dont RIEN n'a été écrit
// (constat C1 de la revue A-R1).
func echecUsage(b *bilanDerivations, prets []resumeUsagePret) {
	b.writerIndisponible()
	for i := range prets {
		b.echec(prets[i].matchID)
	}
}

// journaliserCouvertureUsage dit CE QUE LE CANAL DES RAMASSAGES N'A PAS SU RATTACHER sur le
// lot (étape E3.8) : prises dont le rang de palette n'a aucun libellé dans le film, changements
// dont le slot n'ouvre aucune ligne de joueur, consommations dont la chaîne du compteur est
// trouée. Ce sont des DÉGRADATIONS de mesure, pas des erreurs : les grandeurs restent justes,
// elles sont seulement incomplètes — et sans ce journal elles le seraient EN SILENCE.
//
// UN SEUL WARN POUR LE LOT, AVEC LES COMPTES : une ligne par match noierait le cycle (au parc,
// un quart des rangs lus ne sont pas nommés — mesure E0.2). Rien à zéro ne se dit : un lot
// entièrement rattaché ne produit aucune ligne.
func journaliserCouvertureUsage(ctx context.Context, d Deps, prets []resumeUsagePret) {
	var cov replay.UsageChangeCoverage
	films := 0
	for i := range prets {
		c := prets[i].summary.Match.EquipmentChanges
		if c.Total() > 0 {
			films++
		}
		cov.UnnamedRankTaken += c.UnnamedRankTaken
		cov.UnattributedSlot += c.UnattributedSlot
		cov.SpentUnreliableFrom += c.SpentUnreliableFrom
	}
	if cov.Total() == 0 {
		return
	}
	slog.WarnContext(ctx, "post-sync: résumé d'usage — ramassages non rattachés (mesure incomplète, pas fausse)",
		"gamertag", d.Gamertag, "titleSlug", d.TitleSlug, "matchs", len(prets),
		"matchsConcernes", films,
		"prisesSansFamille", cov.UnnamedRankTaken,
		"slotsNonRattaches", cov.UnattributedSlot,
		"consommationsChaineTrouee", cov.SpentUnreliableFrom)
}

// journaliserReplisUsage dit QUELS REPLIS LA PROJECTION A DÉCLENCHÉS sur ce lot, et combien
// de fois (D14 c ; câblage du 2026-09-16, revue de jalon M1 ronde 2, constat F2).
//
// # IL EXISTE PARCE QUE LE CORPUS GATE NE PEUT PAS MESURER CES REPLIS-LÀ
//
// Les replis de `BuildUsageSummary` se déclenchent APRÈS la cuisson, sur un document déjà cuit :
// ils n'entrent donc JAMAIS dans `coverage.fallbacks[]` de l'artefact, et `replay-corpus-gate`,
// qui lit les artefacts, ne les voit pas. Trois entrées du registre portaient pourtant une
// cible de retrait nommant ce gate — un instrument qui ne peut pas produire la mesure qu'on lui
// demande. Le journal des passes EST cet instrument : il tourne sur le parc réel, à chaque
// cycle, et son compte vaut pour D14 (d).
//
// # DEUX GRAINS, ET POURQUOI LES DEUX
//
//	PAR MATCH    seulement quand quelque chose s'est déclenché. C'est ce qui permet de RETROUVER
//	             le film — un compte de lot ne dit pas lequel. Un lot entièrement lu n'écrit
//	             aucune de ces lignes, donc rien à noyer.
//	PAR LOT      TOUJOURS, même à zéro, et c'est délibéré : « aucun » est l'information qui
//	             distingue « jamais déclenché » de « jamais instrumenté ». Sans elle, un retrait
//	             sec au titre de D14 (d) reposerait sur une absence de trace.
//
// INFO et non WARN : un repli nommé qui se déclenche est le régime PRÉVU (D14), pas une
// dégradation — contrairement aux ramassages non rattachés de [journaliserCouvertureUsage].
func journaliserReplisUsage(ctx context.Context, d Deps, prets []resumeUsagePret) {
	cumul := decfilm.NouveauCompteur()
	films := 0
	for i := range prets {
		r := prets[i].summary.Match.Fallbacks
		if len(r) == 0 {
			continue
		}
		films++
		cumul.Cumuler(r)
		slog.InfoContext(ctx, "post-sync: résumé d'usage — replis déclenchés par la projection",
			"match_id", prets[i].matchID, "replis", decfilm.Texte(r))
	}
	slog.InfoContext(ctx, "post-sync: résumé d'usage — replis de la passe",
		"gamertag", d.Gamertag, "titleSlug", d.TitleSlug, "matchs", len(prets),
		"matchsConcernes", films, "replis", decfilm.Texte(cumul.Rapport()))
}

// projeterResumesUsage projette tous les documents du lot, AVANT tout writer.
//
// AUCUN ÉCHEC POSSIBLE ICI depuis que [Deriver] lit et désérialise (2026-09-06) : un document
// illisible est écarté À LA LECTURE, avec son journal, et n'arrive jamais jusqu'ici.
// `BuildUsageSummary` est une fonction pure sur un document déjà en mémoire.
func projeterResumesUsage(lus []artefactLu) []resumeUsagePret {
	prets := make([]resumeUsagePret, 0, len(lus))
	for _, a := range lus {
		s := replay.BuildUsageSummary(a.doc)
		replay.AttachShieldlessKills(&s, a.doc, a.frags)
		lu := AttacherMesuresLevelUp(&s, a.doc, EntreesMesuresUsage{Frags: a.frags, Equipes: a.equipes, RayonRadarM: a.rayonM, RayonLu: a.rayonLu})
		prets = append(prets, resumeUsagePret{matchID: a.matchID, summary: s, levelUp: lu})
	}
	return prets
}
