// Package scheduler — replay_purge_cron.go : purge récurrente des artefacts de rejeu 2D
// hors fenêtre de rétention (lot 6 v7.5).
//
// CE CRON SUPPRIME DES ARTEFACTS, JAMAIS DES FILMS. Les artefacts
// (data/cache/replays/{title}/{short8}.json.gz) se re-cuisent en une commande depuis le
// cache film (levelup backfill-replay) ; les films, eux, sont IRREMPLAÇABLES une fois
// expirés côté serveur Halo — le cron ne touche ni film_chunks/ ni film_manifests/.
//
// NI LES FAITS PERSISTÉS PAR FILM (film_facts/, lot 4.1.1-c du 2026-09-17). M4-D1 (décision
// V17) tranche « on conserve TOUT » : aucun plafond, aucune purge par âge. Ce dossier est FRÈRE
// de replays/ et non dedans, donc hors du parcours de ce cron par CONSTRUCTION ; ce qui remplace
// la purge est la PUBLICATION de la taille occupée (section Ressources de /admin/system).
//
// La fenêtre `replay_retention_months` est relue à CHAQUE tick (patron scheduler,
// settings live) : 0 = illimité → tick no-op, rapporté en succès (0 purgé). L'âge d'un
// artefact est celui de SON MATCH (start_time canonique du registre), jamais le mtime du
// fichier — re-cuire un vieux match ne le rajeunit pas. Un artefact sans ligne de
// registre n'est PAS supprimé (on ne détruit pas ce qu'on ne sait pas dater).
//
// Visible sur /admin/monitoring/crons via observability.ReportCronRun (patron
// world_leaderboard_cron).
package scheduler

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"levelup/go-api/internal/analysis"
	titlePkg "levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/observability"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/replayartifact"
	"levelup/go-api/internal/replaybuild"
)

// DefaultReplayPurgeInterval : 1×/jour suffit — la fenêtre est en MOIS.
const DefaultReplayPurgeInterval = 24 * time.Hour

// replayPurgeCronName : nom du cron sur /admin/monitoring/crons.
const replayPurgeCronName = "replay_purge"

// ReplayPurgeCron purge périodiquement les artefacts de rejeu hors fenêtre.
type ReplayPurgeCron struct {
	repoRoot string
	// retention relit replay_retention_months à chaque tick (0 = illimité, no-op).
	retention func() int
	registry  *titlePkg.Registry
	interval  time.Duration
	// dates lit l'âge des matchs (début canonique du registre partagé).
	dates port.MatchDatesReader
	// now rend l'instant de référence du cycle. NIL EN PRODUCTION (= time.Now) ;
	// injecté par les tests — sans cette couture, la FRONTIÈRE de la fenêtre de
	// rétention n'est pas testable : un test ne peut que fabriquer des matchs très
	// loin de part et d'autre du seuil, ce qui laisse passer une inversion du signe
	// ou un décalage d'un mois. Avec elle, l'attendu s'écrit à la journée près.
	now func() time.Time
}

// NewReplayPurgeCron construit le cron. retention requis (nil → noop) ; dates lit les dates des matchs.
func NewReplayPurgeCron(repoRoot string, retention func() int, interval time.Duration, dates port.MatchDatesReader) *ReplayPurgeCron {
	if interval <= 0 {
		interval = DefaultReplayPurgeInterval
	}
	return &ReplayPurgeCron{
		repoRoot:  repoRoot,
		retention: retention,
		registry:  titlePkg.DefaultRegistry(),
		interval:  interval,
		dates:     dates,
	}
}

// Run lance le cron : premier tick immédiat, puis toutes les `interval`. Bloque
// jusqu'à ctx.Done().
func (c *ReplayPurgeCron) Run(ctx context.Context) {
	if c == nil || c.retention == nil {
		slog.WarnContext(ctx, "replay_purge_cron: noop (retention nil)")
		return
	}
	slog.InfoContext(ctx, "replay_purge_cron: started", "interval", c.interval)
	c.RunOnce(ctx)
	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			slog.InfoContext(ctx, "replay_purge_cron: stopped (ctx done)")
			return
		case <-ticker.C:
			c.RunOnce(ctx)
		}
	}
}

// RunOnce exécute un cycle complet (exporté pour les tests). Best-effort par titre ; le
// cycle rapporte l'erreur agrégée réelle à ReportCronRun.
func (c *ReplayPurgeCron) RunOnce(ctx context.Context) {
	if c == nil || c.retention == nil {
		return
	}
	start := time.Now()
	months := c.retention()
	if months <= 0 {
		// Fenêtre illimitée : no-op NOMINAL (pas un skip d'erreur), rapporté en succès.
		observability.ReportCronRun(replayPurgeCronName, start, nil, time.Since(start).Milliseconds())
		return
	}
	cutoff, _ := analysis.BorneRetentionDepuis(c.nowUTC(), months)

	var errs []error
	totalPurged := 0
	reg := c.registry
	if reg == nil {
		reg = titlePkg.DefaultRegistry()
	}
	pr := titlePkg.NewPathResolver(c.repoRoot)
	for _, desc := range reg.Active() {
		if desc == nil {
			continue
		}
		purged, kept, unknown, err := purgeReplayArtifactsForTitle(ctx, c.dates,
			pr.SharedDBPath(desc.Slug), pr.ReplayArtifactsDir(desc.Slug), cutoff)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", desc.Slug, err))
			continue
		}
		totalPurged += purged
		if purged > 0 || unknown > 0 {
			slog.InfoContext(ctx, "replay_purge_cron: titre purgé",
				"titleSlug", desc.Slug, "purged", purged, "kept", kept,
				"unknown", unknown, "cutoff", cutoff.Format(time.RFC3339))
		}
	}
	if totalPurged > 0 {
		observability.AddInt("replay_purge_artifacts_deleted_total", int64(totalPurged))
	}
	observability.ReportCronRun(replayPurgeCronName, start, errors.Join(errs...), time.Since(start).Milliseconds())
}

// nowUTC rend l'instant de référence du cycle, en UTC. `c.now` nil = temps réel.
func (c *ReplayPurgeCron) nowUTC() time.Time {
	if c.now == nil {
		return time.Now().UTC()
	}
	return c.now().UTC()
}

// purgeReplayArtifactsForTitle purge les artefacts d'UN titre. Rend
// (purgés, conservés, sans-registre). Un dossier d'artefacts absent est nominal (aucun
// artefact construit pour ce titre) : (0, 0, 0, nil).
func purgeReplayArtifactsForTitle(
	ctx context.Context, dates port.MatchDatesReader, sharedPath, artifactsDir string, cutoff time.Time,
) (purged, kept, unknown int, err error) {
	entries, rerr := os.ReadDir(artifactsDir)
	if os.IsNotExist(rerr) {
		return 0, 0, 0, nil
	}
	if rerr != nil {
		return 0, 0, 0, fmt.Errorf("lecture du dossier d'artefacts %s: %w", artifactsDir, rerr)
	}
	// LE COURT-CIRCUIT COMPTE LES ARTEFACTS, PAS LES ENTREES (correction C12, 2026-09-06).
	// Depuis que les sidecars de raster tactique vivent dans un SOUS-DOSSIER `rasters/`, un
	// titre sans le moindre artefact rendait tout de meme une entree — le repertoire —, et
	// chaque tick du cron ouvrait alors la shared pour n'y trouver rien a purger.
	if !contientUnArtefact(entries) {
		return 0, 0, 0, nil
	}
	matchDates, derr := dates.MatchDatesByShortID(ctx, sharedPath)
	if derr != nil {
		return 0, 0, 0, derr
	}
	// LA MARQUE DE DÉRIVATION N'EST PAS UN ARTEFACT (constat C6 de la revue A-R1).
	// `<short8>.derived.json` vit dans le MÊME dossier : le prédicat de nom des artefacts
	// (title.IsReplayArtifactFile) l'écarte, donc elle n'entre dans AUCUNE des trois catégories du
	// bilan ; celle d'un artefact vivant se traite avec lui, plus bas. Seules les orphelines se
	// retirent ici.
	for _, e := range entries {
		if !e.IsDir() && replaybuild.EstMarqueDerivations(e.Name()) {
			supprimerMarqueOrpheline(ctx, artifactsDir, e.Name())
		}
	}
	artefacts, lerr := replayartifact.List(artifactsDir)
	if lerr != nil {
		return 0, 0, 0, fmt.Errorf("listage des artefacts %s: %w", artifactsDir, lerr)
	}
	for _, a := range artefacts {
		name, short := a.Name, a.Short
		at, ok := matchDates[short]
		if !ok || at.IsZero() {
			unknown++ // indatable : on ne détruit pas ce qu'on ne sait pas dater
			continue
		}
		if !at.Before(cutoff) {
			kept++
			continue
		}
		chemin := filepath.Join(artifactsDir, name)
		if rmErr := replayartifact.Remove(chemin); rmErr != nil {
			slog.WarnContext(ctx, "replay_purge_cron: suppression échouée",
				"artifact", name, "err", rmErr)
			continue
		}
		// UN ARTEFACT PURGE EMPORTE SON SIDECAR (décision produit, 2026-09-06). Le raster
		// tactique est un DÉRIVÉ de l'artefact : sans lui il ne peut plus être ni relu
		// utilement (le match sort de la fenêtre de rétention, donc du périmètre) ni
		// refait. Le laisser en place accumulerait des orphelins que rien ne collecterait
		// jamais.
		supprimerSidecarRaster(ctx, artifactsDir, short)
		// SES TEMPS FORTS AUSSI : même dérivé, même raison (un fichier sans artefact ne serait jamais relu).
		supprimerTempsForts(ctx, artifactsDir, short)
		// LA MARQUE SUIT SON ARTEFACT : sans cette ligne elle resterait indéfiniment, à
		// décrire des dérivations d'un fichier qui n'existe plus.
		if rmErr := replaybuild.RemoveDerivationsMark(chemin); rmErr != nil {
			slog.WarnContext(ctx, "replay_purge_cron: marque de dérivation non supprimée",
				"artifact", name, "err", rmErr)
		}
		// SON EN-TETE AUSSI (artifact_meta.go) : un .meta sans artefact ne serait jamais relu ni collecte.
		if rmErr := replaybuild.RemoveMeta(chemin); rmErr != nil {
			slog.WarnContext(ctx, "replay_purge_cron: en-tete d'artefact non supprime",
				"artifact", name, "err", rmErr)
		}
		purged++
	}
	return purged, kept, unknown, nil
}

// contientUnArtefact dit si le dossier porte au moins un artefact de PREMIER NIVEAU
// (title.IsReplayArtifactFile). Les répertoires — dont `rasters/` — n'en sont pas.
func contientUnArtefact(entries []os.DirEntry) bool {
	for _, e := range entries {
		if !e.IsDir() && titlePkg.IsReplayArtifactFile(e.Name()) {
			return true
		}
	}
	return false
}

// supprimerSidecarRaster efface les fichiers voisins d un match purgé : le sidecar d occupation, sous son extension
// courante et sous celle d une version ancienne (JSON brut, jamais lu), et le fichier des causes des frags.
//
// BEST-EFFORT ET JAMAIS BLOQUANT : l'absence est le cas NOMINAL (la grande majorité des
// artefacts n'ont pas encore été projetés), et toute autre erreur est un WARN — la purge
// de l'artefact, elle, a déjà réussi, et la rejouer n'est pas possible.
func supprimerSidecarRaster(ctx context.Context, artifactsDir, short string) {
	for _, path := range []string{
		titlePkg.TacticalRasterFileIn(artifactsDir, short),
		titlePkg.TacticalRasterLegacyFileIn(artifactsDir, short),
		// Les causes des frags sont un dérivé du même ordre : un artefact purgé emporte son fichier.
		titlePkg.KillCausesFileIn(artifactsDir, short),
	} {
		if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			slog.WarnContext(ctx, "replay_purge_cron: sidecar de raster non supprimé",
				"sidecar", path, "err", err)
		}
	}
}

// supprimerTempsForts efface le fichier de temps forts d'un match purgé. Même régime que le sidecar de
// raster : l'absence est le cas nominal, toute autre erreur est un WARN (la purge de l'artefact a réussi).
func supprimerTempsForts(ctx context.Context, artifactsDir, short string) {
	path := titlePkg.HighlightsFileIn(artifactsDir, short)
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		slog.WarnContext(ctx, "replay_purge_cron: fichier de temps forts non supprimé", "fichier", path, "err", err)
	}
}

// supprimerMarqueOrpheline efface une marque de dérivation dont l'ARTEFACT n'existe plus.
//
// LE CAS EST RÉEL, PAS THÉORIQUE (constat N4 de la revue A-R2) : toute instance dont le cron a
// purgé des artefacts AVANT que la suppression des marques n'existe en porte, et une
// suppression manuelle d'artefact par un opérateur en produit une de plus. Depuis que le cron
// ignore les marques, plus rien ne les examinait POUR ELLES-MÊMES : elles étaient devenues
// invisibles pour leurs deux consommateurs, et aucune reprise ne les aurait enlevées.
//
// Aucun effet fonctionnel — `replaybuild.DerivationsUpToDate` fait un `os.Stat` de l'artefact
// d'abord et rend `false` — mais quelques centaines d'octets par artefact disparu, à demeure.
//
// Elle ne compte dans AUCUNE catégorie du bilan : le bilan compte des ARTEFACTS, et sa propriété
// vérifiable (« chacun tombe dans exactement une catégorie ») ne doit pas être diluée. Le
// journal, lui, la nomme — un fichier supprimé ne part jamais en silence.
func supprimerMarqueOrpheline(ctx context.Context, artifactsDir, name string) {
	if replayartifact.Exists(filepath.Join(artifactsDir, replaybuild.ArtefactDeLaMarque(name))) {
		return // l'artefact est là : la marque le décrit toujours, elle partira avec lui
	}
	if err := os.Remove(filepath.Join(artifactsDir, name)); err != nil {
		slog.WarnContext(ctx, "replay_purge_cron: marque de dérivation orpheline non supprimée",
			"marque", name, "err", err)
		return
	}
	slog.InfoContext(ctx, "replay_purge_cron: marque de dérivation orpheline supprimée",
		"marque", name, "raison", "son artefact n'existe plus")
}
