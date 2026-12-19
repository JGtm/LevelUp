package main

// cmd_backfill_usage_summary.go — sous-commande `levelup backfill-usage-summary`.
//
// ELLE REMPLIT `shared.match_usage_players` + `shared.match_usage_films` (resume d usage
// equipement/socles, chantier session-usage 2026-09-04) POUR LES ARTEFACTS DEJA CUITS. Le fil
// de l eau ne couvre que les artefacts construits par les cycles a venir (etape post-sync
// replaybuild, cf. internal/sync/replayartifacts/usage.go) : le corpus existant (~114
// artefacts) passe par cette commande.
//
// # ELLE NE DECODE AUCUN FILM
//
// La source est l ARTEFACT de rejeu (`data/cache/replays/{slug}/{short8}.json`), projete par
// `replay.BuildUsageSummary` — la meme projection que le fil de l eau, a l octet pres. Un
// match sans artefact est saute (il releve de `backfill-replay`, qui CUIT ; cette passe-ci
// RESUME). Lecture UN ARTEFACT A LA FOIS, jamais de map globale vivante (lecon du chantier
// backfill-replay, qui a sature la machine le 2026-08-20).
//
// # ELLE EST REPRENABLE, ET LA CLE EST (summary_rev, levelup_rev, artifact_schema, frame_interval_ms)
//
// Un match dont la passe COURANTE (vue `match_usage_films_latest`, ADR 0026) porte la
// revision de projection courante (`replay.UsageSummaryRev`), la revision du calcul de LevelUp
// (`replayartifacts.UsageLevelUpRev` : bris et recharges de bouclier, vengeances) le schema de
// l artefact sur disque ET sa cadence d images (`frame_interval_ms`) est saute. Interrompre puis relancer reprend donc ou elle en etait ; un
// artefact RE-CUIT a un schema plus recent est re-resume tout seul. `--force` re-resume
// tout — c est ce qu il faut le jour ou une regle de projection change sans changer la
// revision (ne devrait jamais arriver : changer une regle DOIT incrementer UsageSummaryRev).
//
// # `--dry-run` EST L INSTRUMENT DES CONTROLES CROISES DU PILOTE
//
// Il projette et IMPRIME les compteurs par match — prises de socle nommees, anonymes,
// occupations de socle de bonus par famille — sans rien ecrire. C est ce qui permet de
// verifier les attendus du handoff (696a9d7c = 26 nommees / 8 anonymes, 10 powerup_camo
// en bonus et ZERO en pad_pickups ; b8a44fe8 = 51 / 11 ; session 2026-07-31 = 193 / 102).
//
// Usage (SERVEUR ARRETE — `OpenReadWrite` echoue si le lock est tenu ; meme precondition
// que backfill-killsource, y compris pour --dry-run qui joue les migrations) :
//
//	levelup backfill-usage-summary --dry-run                    # compteurs par match, aucune ecriture
//	levelup backfill-usage-summary --match 696a9d7c-...         # un seul match
//	levelup backfill-usage-summary                              # tout le corpus, reprenable
//	levelup backfill-usage-summary --force                      # re-resume meme ce qui est a jour

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"sort"
	"strings"
	"time"

	"levelup/go-api/internal/config"
	titlePkg "levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/games"
	"levelup/go-api/internal/persist"
	"levelup/go-api/internal/platform/duckdb"
	"levelup/go-api/internal/replaybuild"
	"levelup/go-api/internal/sync/replayartifacts"

	"github.com/JGtm/halo-infinite-film-decoder/decfilm"
	"github.com/JGtm/halo-infinite-film-decoder/replay"
)

// usageSummaryOptions : les reglages de la passe.
type usageSummaryOptions struct {
	titleSlug string
	limit     int
	force     bool
	dryRun    bool
	match     string
	// base, artifactsDir, months : travail sur une copie (cmd_backfill_usage_summary_copie.go).
	base         string
	artifactsDir string
	months       int
	// entreesDe : le fil des morts et les equipes d'un match, pour les frags sans bouclier et les
	// vengeances (memes lectures que le fil de l'eau, `replayartifacts.LireFragsDuFilDesMorts` et
	// `LireEquipesDesMatchs`). Nil = non mesures.
	entreesDe func(ctx context.Context, matchID string) replayartifacts.EntreesMesuresUsage
}

// passeCouranteUsage : ce que la vue `_latest` dit d un match deja resume.
type passeCouranteUsage struct {
	rev    string
	schema int
	// levelUpRev : la revision du calcul de LevelUp (bouclier, vengeances) de la passe ; vide = NULL
	// (passe ecrite avant ce calcul).
	levelUpRev string
	// frameIntervalMs : le pas de l'artefact tel que le résumé l'a lu (`frame_interval_ms` de la ligne film).
	frameIntervalMs int
}

// bilanUsageBackfill : ce que la passe a fait — et pourquoi elle a saute ce qu elle a saute.
type bilanUsageBackfill struct {
	ecrits, dejaAJour, sansArtefact, echecs, schemaPerime int
	// Totaux du corpus projete, pour les controles croises de session (--dry-run).
	totalNommees, totalAnonymes int
	totalPowerups               map[string]int
	// couverture : ce que le canal des ramassages n a PAS su rattacher sur le corpus
	// (etape E3.8). Ni une erreur ni une metrique — un temoin d incompletude.
	couverture replay.UsageChangeCoverage
	// replis : LES REPLIS QUE LA PROJECTION A DECLENCHES sur le corpus, cumules (D14 c).
	// Cf. [journaliserReplisUsageCorpus] pour la raison — c est le seul instrument qui
	// mesure ces replis-la sur le parc, le corpus gate ne pouvant pas les voir.
	replis         *decfilm.Compteur
	replisConcerne int
	// projetes : les matchs REELLEMENT projetes (ni sautes, ni en echec). C est le
	// denominateur du compte de replis — `ecrits` vaut zero sous `--dry-run`.
	projetes int
}

func runBackfillUsageSummary(cfg *config.AppConfig, args []string) error {
	fs := flag.NewFlagSet("backfill-usage-summary", flag.ExitOnError)
	o := usageSummaryOptions{}
	fs.StringVar(&o.titleSlug, "title", titlePkg.DefaultSlug, "slug du titre")
	fs.IntVar(&o.limit, "limit", 0, "borne le nombre de matchs projetes (0 = tous)")
	fs.BoolVar(&o.force, "force", false, "re-resumer meme les matchs deja a jour pour (revision, schema) courants")
	fs.BoolVar(&o.dryRun, "dry-run", false, "projeter et imprimer les compteurs par match sans rien ecrire")
	fs.StringVar(&o.match, "match", "", "ne traiter que ce match (identifiant complet du registre)")
	fs.StringVar(&o.base, "base", "", "copie de la base partagee a migrer et ecrire a la place de la vraie (refusee si c'est la vraie)")
	fs.StringVar(&o.artifactsDir, "artifacts-dir", "", "avec --base : dossier des artefacts de rejeu a lire (lecture seule)")
	fs.IntVar(&o.months, "months", 0, "avec --base : ne traiter que les matchs des N derniers mois (0 = tous)")
	if err := fs.Parse(args); err != nil {
		return err
	}

	ctx := context.Background()
	pr := cfg.PathResolver()
	sharedPath, cheminArtefact, err := cheminsDeLaPasse(cfg, o)
	if err != nil {
		return err
	}
	if _, err := os.Stat(sharedPath); err != nil {
		return fmt.Errorf("shared_matches introuvable (%s): %w", sharedPath, err)
	}
	handle, err := duckdb.OpenReadWrite(sharedPath)
	if err != nil {
		return fmt.Errorf("open shared RW (%s): %w (serveur arrete ?)", sharedPath, err)
	}
	defer handle.Close()
	db := handle.SQLDb()

	// Les tables et la vue de reprise doivent exister AVANT de lire ou d ecrire — cette
	// commande tourne SERVEUR ARRETE, donc rien n a joue les migrations pour elle.
	if err := migrerSchemaPartage(db, o.titleSlug); err != nil {
		return err
	}

	// LE GATE EST UNE CAPABILITY, JAMAIS UN SLUG (ratchet no_slug_comparison_test.go) : un
	// titre qui ne declare pas `film.usage_summary` fait une passe VIDE, proprement.
	caps, err := capabilitesDuTitre(cfg, o.titleSlug)
	if err != nil {
		return err
	}
	if !caps.Has(games.CapFilmUsageSummary) {
		fmt.Printf("le titre %s ne declare pas %s : rien a resumer (passe vide)\n",
			o.titleSlug, string(games.CapFilmUsageSummary))
		return nil
	}

	candidats, err := candidatsUsage(ctx, db, o)
	if err != nil {
		return err
	}
	o.entreesDe = entreesDuResume(db, pr.TitleMappingsDir(o.titleSlug), o.titleSlug)
	dejaResumes := map[string]passeCouranteUsage{}
	if !o.force {
		if dejaResumes, err = passesCourantesUsage(ctx, db); err != nil {
			return err
		}
	}
	debut := time.Now()
	b := resumerCorpus(ctx, db, cheminArtefact, o, candidats, dejaResumes)
	fmt.Printf("resume usage : %d ecrits, %d deja a jour, %d sans artefact, %d echecs, "+
		"%d schema perime — %s\n",
		b.ecrits, b.dejaAJour, b.sansArtefact, b.echecs, b.schemaPerime,
		time.Since(debut).Round(time.Second))
	if o.dryRun {
		fmt.Printf("totaux du corpus projete : %d prises nommees, %d anonymes, powerups %s\n",
			b.totalNommees, b.totalAnonymes, usagePowerupsTexte(b.totalPowerups))
	}
	journaliserCouvertureUsageCorpus(ctx, b.couverture)
	journaliserReplisUsageCorpus(ctx, b)
	return nil
}

// journaliserReplisUsageCorpus dit QUELS REPLIS la projection a declenches sur le corpus, et
// combien de fois (D14 c ; cablage du 2026-09-16, revue de jalon M1 ronde 2, constat F2).
//
// POURQUOI CE JOURNAL EST L INSTRUMENT, ET PAS LE CORPUS GATE. Les replis de
// `BuildUsageSummary` se declenchent APRES la cuisson, sur un document deja cuit : ils
// n entrent jamais dans `coverage.fallbacks[]`, et `replay-corpus-gate`, qui lit les artefacts,
// ne peut pas les voir. Trois entrees du registre nommaient pourtant ce gate comme critere de
// retrait. C est CETTE passe qui les mesure sur le parc — un par un a l echelle du corpus.
//
// LA LIGNE DE PASSE S ECRIT TOUJOURS, MEME A ZERO (cf. `decfilm.Texte`, qui rend « aucun ») :
// un silence rendrait « jamais declenche » indiscernable de « jamais instrumente », et D14 (d)
// ferait alors supprimer un repli actif.
func journaliserReplisUsageCorpus(ctx context.Context, b bilanUsageBackfill) {
	rapport := b.replis.Rapport()
	slog.InfoContext(ctx, "backfill usage : replis declenches par la projection (corpus)",
		"matchs", b.projetes, "matchsConcernes", b.replisConcerne,
		"replis", decfilm.Texte(rapport))
	fmt.Printf("replis de la projection : %s (%d match(s) concerne(s))\n",
		decfilm.Texte(rapport), b.replisConcerne)
}

// journaliserCouvertureUsageCorpus dit ce que le canal des ramassages n a pas su rattacher
// sur TOUT le corpus projete (etape E3.8) : prises dont le rang de palette n a aucun libelle
// dans le film, changements dont le slot n ouvre aucune ligne de joueur, consommations dont la
// chaine du compteur de rotation est trouee. Ce sont des DEGRADATIONS de mesure, pas des
// erreurs — les grandeurs restent justes, elles sont seulement incompletes. Un corpus
// entierement rattache ne produit aucune ligne : rien a zero ne se dit.
func journaliserCouvertureUsageCorpus(ctx context.Context, cov replay.UsageChangeCoverage) {
	if cov.Total() == 0 {
		return
	}
	slog.WarnContext(ctx, "backfill usage : ramassages non rattaches (mesure incomplete, pas fausse)",
		"prisesSansFamille", cov.UnnamedRankTaken,
		"slotsNonRattaches", cov.UnattributedSlot,
		"consommationsChaineTrouee", cov.SpentUnreliableFrom)
	fmt.Printf("couverture des ramassages : %d prises sans famille connue, %d slots non rattaches, "+
		"%d consommations a chaine trouee\n",
		cov.UnnamedRankTaken, cov.UnattributedSlot, cov.SpentUnreliableFrom)
}

// candidatsUsage : les matchs a examiner, dans un ordre stable — `--match` seul, sinon tout
// le registre (c est l artefact qui filtre ensuite : pas d artefact, pas de resume).
func candidatsUsage(ctx context.Context, db *sql.DB, o usageSummaryOptions) ([]string, error) {
	if o.match != "" {
		return []string{o.match}, nil
	}
	if o.months > 0 {
		return matchsDeLaFenetre(ctx, db, o.titleSlug, o.months, time.Now().UTC())
	}
	return matchsDuRegistre(ctx, db, 0)
}

// passesCourantesUsage : la cle de reprise, lue sur la VUE `_latest` (ADR 0026 — une passe
// ancienne, deja supplantee, ne doit pas faire sauter un match).
func passesCourantesUsage(ctx context.Context, db *sql.DB) (map[string]passeCouranteUsage, error) {
	rows, err := db.QueryContext(ctx,
		`SELECT DISTINCT match_id, summary_rev, COALESCE(levelup_rev, ''), artifact_schema, frame_interval_ms
		 FROM match_usage_films_latest`)
	if err != nil {
		return nil, fmt.Errorf("matchs deja resumes: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := map[string]passeCouranteUsage{}
	for rows.Next() {
		var id string
		var p passeCouranteUsage
		if err := rows.Scan(&id, &p.rev, &p.levelUpRev, &p.schema, &p.frameIntervalMs); err != nil {
			return nil, fmt.Errorf("matchs deja resumes (scan): %w", err)
		}
		out[id] = p
	}
	return out, rows.Err()
}

// resumerCorpus projette (et ecrit, hors --dry-run) les matchs du lot, UN ARTEFACT A LA
// FOIS : rien ne survit d un match a l autre que les compteurs du bilan.
func resumerCorpus(
	ctx context.Context, db *sql.DB, cheminArtefact func(string) string, o usageSummaryOptions,
	candidats []string, dejaResumes map[string]passeCouranteUsage,
) bilanUsageBackfill {
	b := bilanUsageBackfill{totalPowerups: map[string]int{}, replis: decfilm.NouveauCompteur()}
	p := persist.NewUsageSummaryPersister(db)
	projetes := 0
	for _, id := range candidats {
		if o.limit > 0 && projetes >= o.limit {
			break
		}
		s, etat := projeterUnArtefact(ctx, cheminArtefact(id), id, o, dejaResumes)
		switch etat {
		case usageSansArtefact:
			b.sansArtefact++
			continue
		case usageDejaAJour:
			b.dejaAJour++
			continue
		case usageEchec:
			b.echecs++
			continue
		case usageSchemaPerime:
			b.schemaPerime++
			continue
		}
		projetes++
		b.projetes = projetes
		// LES REPLIS DE LA PROJECTION, PAR MATCH PUIS CUMULES. La ligne par match n est ecrite
		// que s il s est declenche quelque chose : c est ce qui permet de RETROUVER l artefact,
		// et un corpus entierement lu n en produit aucune. Le cumul, lui, se dit toujours.
		sum := &s.summary
		if r := sum.Match.Fallbacks; len(r) > 0 {
			b.replisConcerne++
			b.replis.Cumuler(r)
			slog.InfoContext(ctx, "backfill usage : replis declenches par la projection",
				"match_id", id, "replis", decfilm.Texte(r))
		}
		b.totalNommees += sum.Match.PadNamed
		b.totalAnonymes += sum.Match.PadUnnamed
		b.couverture.UnnamedRankTaken += sum.Match.EquipmentChanges.UnnamedRankTaken
		b.couverture.UnattributedSlot += sum.Match.EquipmentChanges.UnattributedSlot
		b.couverture.SpentUnreliableFrom += sum.Match.EquipmentChanges.SpentUnreliableFrom
		for fam, n := range sum.Match.PowerupPadPickups {
			b.totalPowerups[fam] += n
		}
		if o.dryRun {
			fmt.Printf("  %-40s nommees=%3d anonymes=%3d joueurs=%2d powerups=%s\n",
				id, sum.Match.PadNamed, sum.Match.PadUnnamed, len(sum.Players),
				usagePowerupsTexte(sum.Match.PowerupPadPickups))
			continue
		}
		if err := p.PersistPass(ctx, id, &s.summary, s.levelUp); err != nil {
			// Jamais avale : l echec d UN match n arrete pas la passe, mais il se voit.
			fmt.Printf("  ECHEC %s : %v\n", id, err)
			b.echecs++
			continue
		}
		b.ecrits++
	}
	return b
}

// Etats d un match examine par la passe.
type etatUsageMatch int

const (
	usageAProjeter etatUsageMatch = iota
	usageSansArtefact
	usageDejaAJour
	usageEchec
	// usageSchemaPerime : l artefact sur disque porte un schema PLUS ANCIEN que
	// `replay.SchemaVersion` courant — cf. le refus dans [projeterUnArtefact].
	usageSchemaPerime
)

// projeterUnArtefact lit UN artefact et le projette, ou dit pourquoi il ne le fait pas.
// L artefact entier est relache a la sortie — seule la projection (quelques centaines
// d octets par joueur) survit.
func projeterUnArtefact(
	ctx context.Context, path, matchID string, o usageSummaryOptions,
	dejaResumes map[string]passeCouranteUsage,
) (*projectionUsage, etatUsageMatch) {
	doc, err := replayartifacts.LireArtefactRange(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, usageSansArtefact
	}
	if err != nil {
		fmt.Printf("  ECHEC %s : %v\n", matchID, err)
		return nil, usageEchec
	}
	// UN ARTEFACT ENCORE A UN SCHEMA ANTERIEUR AU COURANT NE PEUT PAS ETRE RESUME : ses champs
	// n existent simplement pas encore, et `BuildUsageSummary` rendrait un bilan VIDE — pas une
	// erreur, donc rien qui arrete la passe, mais un resume FAUX qui s ecrirait quand meme sous
	// la cle (rev courante, schema de l artefact), et qu une prochaine passe verrait « a jour »
	// pour toujours (revue de vague 4, 2026-09-10, constat P2 : deux comparaisons distinctes —
	// `(rev, schema)` face a la reprise, `SchemaVersion` face au COURANT — que l ancien calcul
	// confondait). Seule une recuisson (`backfill-replay`) porte l artefact au schema courant ;
	// cette passe-ci REFUSE et se compte, elle ne marque jamais un tel match a jour, meme sous
	// `--force` (forcer ne fabrique aucun champ manquant).
	if doc.SchemaVersion < replay.SchemaVersion {
		slog.WarnContext(ctx, "backfill usage : artefact a un schema perime, resume refuse — "+
			"recuisson requise (backfill-replay)",
			"match_id", matchID, "schema_artefact", doc.SchemaVersion,
			"schema_courant", replay.SchemaVersion)
		return nil, usageSchemaPerime
	}
	// La reprise se decide sur le schema de l artefact SUR DISQUE : un artefact re-cuit a
	// un schema plus recent que la passe courante doit etre re-resume.
	if !o.force {
		if rec, ok := dejaResumes[matchID]; ok &&
			rec.rev == replay.UsageSummaryRev && rec.levelUpRev == replayartifacts.UsageLevelUpRev &&
			rec.schema == doc.SchemaVersion &&
			replaybuild.SameCadence(rec.frameIntervalMs, doc.FrameIntervalMS) {
			return nil, usageDejaAJour
		}
	}
	s := replay.BuildUsageSummary(doc)
	var in replayartifacts.EntreesMesuresUsage
	if o.entreesDe != nil {
		in = o.entreesDe(ctx, matchID)
	}
	replay.AttachShieldlessKills(&s, doc, in.Frags)
	return &projectionUsage{summary: s, levelUp: replayartifacts.AttacherMesuresLevelUp(&s, doc, in)}, usageAProjeter
}

// projectionUsage : ce que la passe ecrit pour UN match, le resume du decodeur et les mesures de
// LevelUp, calcules comme le fil de l'eau (`replayartifacts.AttacherMesuresLevelUp`).
type projectionUsage struct {
	summary replay.UsageSummary
	levelUp persist.UsageLevelUp
}

// usagePowerupsTexte : la ventilation des bonus, cles triees — une sortie de passe doit
// etre reproductible, y compris dans son ordre.
func usagePowerupsTexte(m map[string]int) string {
	if len(m) == 0 {
		return "{}"
	}
	fams := make([]string, 0, len(m))
	for fam := range m {
		fams = append(fams, fam)
	}
	sort.Strings(fams)
	parts := make([]string, 0, len(fams))
	for _, fam := range fams {
		parts = append(parts, fmt.Sprintf("%s:%d", fam, m[fam]))
	}
	return "{" + strings.Join(parts, " ") + "}"
}

// entreesDuResume lit le fil des morts, les equipes et la portee du radar d'un match sur la base partagee ouverte par la
// passe. Une lecture en echec laisse les frags sans bouclier et les vengeances non mesures (colonnes
// NULL) et se dit.
func entreesDuResume(db *sql.DB, mappingsDir, titleSlug string) func(ctx context.Context, matchID string) replayartifacts.EntreesMesuresUsage {
	return func(ctx context.Context, matchID string) replayartifacts.EntreesMesuresUsage {
		frags, err := replayartifacts.LireFragsDuFilDesMorts(ctx, db, []string{matchID})
		if err != nil {
			slog.ErrorContext(ctx, "backfill usage : fil des morts illisible, frags sans bouclier et vengeances non mesures",
				"match_id", matchID, "err", err)
			return replayartifacts.EntreesMesuresUsage{}
		}
		equipes, err := replayartifacts.LireEquipesDesMatchs(ctx, db, []string{matchID})
		if err != nil {
			slog.ErrorContext(ctx, "backfill usage : equipes illisibles, vengeances non mesurees",
				"match_id", matchID, "err", err)
			return replayartifacts.EntreesMesuresUsage{Frags: frags[matchID]}
		}
		rayons, err := replayartifacts.LireRayonsDesMatchs(ctx, db, mappingsDir, titleSlug, []string{matchID})
		if err != nil {
			slog.ErrorContext(ctx, "backfill usage : portee du radar illisible, part des frags isoles non mesuree",
				"match_id", matchID, "err", err)
		}
		return replayartifacts.EntreesMesuresUsage{
			Frags: frags[matchID], Equipes: equipes[matchID], RayonRadarM: rayons[matchID], RayonLu: err == nil,
		}
	}
}
