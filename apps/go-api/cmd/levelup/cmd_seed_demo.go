// cmd_seed_demo.go — sous-commande `levelup seed-demo` : génère le jeu de données démo
// (data/demo/) depuis un joueur source anonymisé, ou une fixture synthétique.
package main

import (
	"context"
	"flag"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"levelup/go-api/internal/config"
	halomigrations "levelup/go-api/internal/games/halo_infinite/migrations"
	"levelup/go-api/internal/ops"
)

// seedDemoOptions regroupe les options de `levelup seed-demo`.
type seedDemoOptions struct {
	gamertag        string
	maxMatches      int
	outDir          string
	serviceTag      string
	maxMedia        int
	noMedia         bool
	titles          string
	emitManifest    bool
	ignoreManifest  bool
	emitReplayPicks bool
	cacheRepoRoot   string
	synthetic       bool
}

// parseSeedDemoOptions lit les options de `levelup seed-demo`.
func parseSeedDemoOptions(args []string) (seedDemoOptions, error) {
	var o seedDemoOptions
	fs := flag.NewFlagSet("seed-demo", flag.ExitOnError)
	fs.StringVar(&o.gamertag, "gamertag", "JGtm", "Gamertag source (lu depuis db_profiles.json)")
	fs.IntVar(&o.maxMatches, "max-matches", ops.DefaultMaxMatches, "Nombre de matchs à extraire par titre")
	fs.StringVar(&o.outDir, "out", "data/demo", "Répertoire de sortie (relatif au repo root)")
	fs.StringVar(&o.serviceTag, "service-tag", "SPTA", "Spartan ID affiché sous le gamertag DEMO")
	fs.IntVar(&o.maxMedia, "max-media", ops.DefaultMaxMedia, "Nombre max de fichiers média à extraire (titre par défaut)")
	fs.BoolVar(&o.noMedia, "no-media", false, "Désactiver l'extraction média")
	fs.StringVar(&o.titles, "titles", "", "Titres à seeder (CSV de slugs ; vide = tous les titres où le gamertag a des données)")
	fs.BoolVar(&o.emitManifest, "emit-manifest", false, "Émettre les manifestes figés (config/demo/<gamertag>/<slug>.json) depuis la sélection dynamique, sans seeder — à curer puis committer")
	fs.BoolVar(&o.ignoreManifest, "ignore-manifest", false, "Forcer la sélection dynamique même si un manifeste figé existe")
	fs.BoolVar(&o.emitReplayPicks, "emit-replay-picks", false,
		"Choisir les rejeux figés de la démo (un par famille de mode, plus un 4v4 à plusieurs véhicules, parmi les films du cache) "+
			"et les AJOUTER aux manifestes existants (une famille déjà figée garde son match ; un retrait se fait à la main), sans seeder — à relire puis committer")
	fs.StringVar(&o.cacheRepoRoot, "cache-repo-root", "", "Racine du dépôt dont data/cache fournit les films et artefacts de rejeu sources (vide = racine du dépôt)")
	fs.BoolVar(&o.synthetic, "synthetic", false, "Générer une fixture SYNTHÉTIQUE déterministe (aucune donnée réelle, aucune DB de prod) — voie CI ; le défaut reste l'extraction d'un joueur réel anonymisé")
	if err := fs.Parse(args); err != nil {
		return o, err
	}
	return o, nil
}

// runSeedDemo génère le jeu de données démo (data/demo/) depuis un joueur source.
func runSeedDemo(cfg *config.AppConfig, args []string) error {
	o, err := parseSeedDemoOptions(args)
	if err != nil {
		return err
	}
	// Voie synthétique (CI) : DuckDB vierges migrées + INSERT déterministes. Ne lit
	// aucun db_profiles/DB source ; ignore --gamertag/--titles/--max-matches/--media.
	if o.synthetic {
		return runSeedDemoSynthetic(cfg, o)
	}

	profilesPath := cfg.DBProfilesPath
	if profilesPath == "" {
		profilesPath = cfg.PathResolver().DBProfilesPath()
	}
	slugs, err := seedDemoSlugs(o, profilesPath)
	if err != nil {
		return err
	}
	res, err := ops.SeedDemoMulti(context.Background(), ops.SeedDemoMultiOptions{
		RepoRoot:        cfg.RepoRoot,
		OutDir:          filepath.Join(cfg.RepoRoot, o.outDir),
		ProfilesPath:    profilesPath,
		ServiceTag:      o.serviceTag,
		Titles:          seedDemoTitleSpecs(o, slugs),
		EmitManifest:    o.emitManifest,
		IgnoreManifest:  o.ignoreManifest,
		EmitReplayPicks: o.emitReplayPicks,
		CacheRepoRoot:   o.cacheRepoRoot,
	})
	if err != nil {
		return err
	}
	printSeedDemoResult(o, res)
	return nil
}

// runSeedDemoSynthetic génère la fixture synthétique déterministe.
func runSeedDemoSynthetic(cfg *config.AppConfig, o seedDemoOptions) error {
	// --out relatif → sous RepoRoot (CI : data/demo) ; absolu → tel quel (tests).
	outPath := o.outDir
	if !filepath.IsAbs(outPath) {
		outPath = filepath.Join(cfg.RepoRoot, o.outDir)
	}
	// Le catalogue des jalons se seme depuis config/titles par une migration que le serveur enregistre au
	// boot : sans elle le parcours de la démo n'a aucun jalon à venir.
	halomigrations.RegisterMilestonesSeedMigration(filepath.Join(cfg.Roots().Resources, "config", "titles"))
	res, err := ops.SeedDemoSynthetic(context.Background(), ops.SyntheticDemoOptions{
		OutDir:     outPath,
		ServiceTag: o.serviceTag,
	})
	if err != nil {
		return err
	}
	fmt.Printf("Fixture démo SYNTHÉTIQUE générée dans %s\n", res.OutDir)
	fmt.Printf("   %d matchs, %d sessions, %d joueurs (déterministe, ancre %s)\n",
		res.Matches, res.Sessions, res.Players, ops.SyntheticAnchor().Format("2006-01-02"))
	fmt.Printf("   Durée: %s\n", res.Duration.Round(time.Millisecond))
	return nil
}

// seedDemoSlugs donne les titres à seeder : le CSV explicite de --titles, sinon les titres
// de db_profiles où le gamertag source a un profil (le titre par défaut en tête, par
// TitlesForGamertag).
func seedDemoSlugs(o seedDemoOptions, profilesPath string) ([]string, error) {
	if strings.TrimSpace(o.titles) == "" {
		slugs, err := ops.TitlesForGamertag(profilesPath, o.gamertag)
		if err != nil {
			return nil, fmt.Errorf("seed-demo: titres pour %q: %w", o.gamertag, err)
		}
		return slugs, nil
	}
	var slugs []string
	for _, s := range strings.Split(o.titles, ",") {
		if s = strings.TrimSpace(s); s != "" {
			slugs = append(slugs, s)
		}
	}
	return slugs, nil
}

// seedDemoTitleSpecs construit la spécification de chaque titre. Le média est extrait pour
// CHAQUE titre : Infinite via flux HLS (captures "Halo Infinite …"), Halo 5 via clips mp4
// servis direct (captures "Halo_5_Guardians-…" indexées par index-media --title halo_5).
// Chaque titre lit les associations de SON shared_social ; absence de clips → 0 média.
func seedDemoTitleSpecs(o seedDemoOptions, slugs []string) []ops.TitleSeedSpec {
	specs := make([]ops.TitleSeedSpec, 0, len(slugs))
	for _, slug := range slugs {
		specs = append(specs, ops.TitleSeedSpec{
			Slug:         slug,
			Gamertag:     o.gamertag,
			MaxMatches:   o.maxMatches,
			MaxMedia:     o.maxMedia,
			IncludeMedia: !o.noMedia,
		})
	}
	return specs
}

// printSeedDemoResult imprime le bilan selon le mode : rejeux figés émis, manifestes émis,
// ou données démo générées.
func printSeedDemoResult(o seedDemoOptions, res ops.SeedDemoMultiResult) {
	if o.emitReplayPicks {
		fmt.Printf("Rejeux figés émis dans %d manifeste(s) :\n", len(res.EmittedManifests))
		for _, p := range res.EmittedManifests {
			fmt.Printf("   - %s\n", p)
		}
		return
	}
	if o.emitManifest {
		fmt.Printf("✅ Manifestes démo émis (%d) :\n", len(res.EmittedManifests))
		for _, p := range res.EmittedManifests {
			fmt.Printf("   - %s\n", p)
		}
		if len(res.Skipped) > 0 {
			fmt.Printf("   ⚠️  titres ignorés: %s\n", strings.Join(res.Skipped, ", "))
		}
		fmt.Printf("   → Curez les listes de match_ids (solo/squad/ranked/media), puis committez sous config/demo/.\n")
		fmt.Printf("   Durée: %s\n", res.Duration.Round(time.Millisecond))
		return
	}

	fmt.Printf("✅ Données démo générées dans %s\n", res.OutDir)
	for slug, tr := range res.PerTitle {
		fmt.Printf("   [%s] %d matchs, %d player DB, %d médias\n",
			slug, len(tr.MatchIDs), len(tr.SeededPlayers), tr.MediaCopied)
		printDemoReplays(tr.Replays)
	}
	if len(res.Skipped) > 0 {
		fmt.Printf("   ⚠️  titres ignorés (gamertag non configuré): %s\n", strings.Join(res.Skipped, ", "))
	}
	fmt.Printf("   - db_profiles.json (v3) + app_settings.json: écrits\n")
	fmt.Printf("   Durée: %s\n", res.Duration.Round(time.Millisecond))
}

// printDemoReplays affiche le bilan des rejeux figés d'un titre (issue par match).
func printDemoReplays(r ops.DemoReplaysReport) {
	if len(r.Outcomes) == 0 {
		return
	}
	ids := make([]string, 0, len(r.Outcomes))
	for id := range r.Outcomes {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	fmt.Printf("        rejeux figés : %d film(s) embarqué(s)\n", r.Films)
	for _, id := range ids {
		fmt.Printf("          %s  %s\n", id, r.Outcomes[id])
	}
}
