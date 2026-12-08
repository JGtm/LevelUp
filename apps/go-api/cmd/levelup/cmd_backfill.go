// cmd_backfill.go : sous-commande CLI pour les backfills locaux.
//
// Le backfill est principalement expose via HTTP (POST /backfill/start).
// Cette sous-commande offre une voie locale pour les backfills purement Go
// (pas d'appel API Halo requis), utile pour bootstrap ou re-run en masse.
//
// Backfills supportes :
//   - --engagement-scores          [--force]
//   - --citations                  [--force]
//   - --citations-recompute-all              (recompute total + checks V1-V4)
//   - --lusr                       [--force]  (rejoue le LUSR v2 complet + les 8 composantes)
//   - --perf                       [--force]  (recalcule performance score relatif v5)
//   - --assists-model              [--force]  (modele OLS des assistances attendues)
//
// `--title` (defaut : le titre par defaut) choisit le titre de toutes les passes locales ci-dessus
// et de --compare-formulas ; --csr et --shared-csr (appel API, base du titre par defaut) le refusent
// pour un autre titre. Une passe dont le titre ne declare pas la capability (citations sur Halo 5)
// repond « non supporte » sans rien executer. Les passes selectionnees tournent toutes, dans l'ordre
// de la table de cmd_backfill_titled.go.
//
// Usage :
//
//	levelup backfill --gamertag X --lusr  [--force]
//	levelup backfill --all          --perf  [--force]
//	levelup backfill --all          --lusr --perf --force
//	levelup backfill --all --title halo_5 --perf --assists-model --lusr --force
//	levelup backfill --gamertag X --citations-recompute-all
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"

	"levelup/go-api/internal/config"
	"levelup/go-api/internal/domain"
	titlePkg "levelup/go-api/internal/domain/title"
	go_sync "levelup/go-api/internal/sync"
)

// backfillOptions regroupe les options de `levelup backfill`.
type backfillOptions struct {
	gamertag              string
	allPlayers            bool
	engagementScores      bool
	titleSlug             string
	citations             bool
	lusr                  bool
	csr                   bool
	sharedCSR             bool
	perf                  bool
	assistsModel          bool
	compositeOnly         bool
	citationsRecomputeAll bool
	force                 bool
	dryRun                bool
	compareFormulas       bool
	lastN                 int
}

// parseBackfillOptions lit les options de `levelup backfill` ; le gamertag est rendu
// sans espaces de bord.
func parseBackfillOptions(args []string) (backfillOptions, error) {
	var o backfillOptions
	fs := flag.NewFlagSet("backfill", flag.ExitOnError)
	fs.StringVar(&o.gamertag, "gamertag", "", "Gamertag du joueur (mutuellement exclusif avec --all)")
	fs.BoolVar(&o.allPlayers, "all", false, "Applique le backfill a tous les joueurs configures")
	fs.BoolVar(&o.engagementScores, "engagement-scores", false, "Backfill du score d'engagement (Phase 6 plan engagement)")
	fs.StringVar(&o.titleSlug, "title", titlePkg.DefaultSlug, "Slug du titre des passes locales (halo_infinite | halo_5)")
	fs.BoolVar(&o.citations, "citations", false, "Backfill des citations (match_citations) depuis citation_mappings + medals + stats + awards")
	fs.BoolVar(&o.lusr, "lusr", false, "Rejoue le LUSR v2 complet du joueur (note + 8 composantes de performance)")
	fs.BoolVar(&o.csr, "csr", false, "Backfill CSR par-match via GetMatchSkill (RankRecap). Idempotent ; --force re-fetche tous les matchs ranked")
	fs.BoolVar(&o.sharedCSR, "shared-csr", false, "Backfill shared.match_csrs (CSR de TOUS les participants des matchs ranked). --dry-run pour compter sans écrire.")
	fs.BoolVar(&o.perf, "perf", false, "Backfill performance score relatif v5 (off_conv + def_res + medal_exploit)")
	fs.BoolVar(&o.assistsModel, "assists-model", false, "Calcule le modèle OLS expected_assists par mode (player_assists_model dans stats.duckdb)")
	fs.BoolVar(&o.compositeOnly, "composite-only", false, "Backfill citations composites uniquement (additive, sans recalcul depuis shared_matches)")
	fs.BoolVar(&o.citationsRecomputeAll, "citations-recompute-all", false, "Recompute total des citations (force=true) + vérifications invariants V1-V4")
	fs.BoolVar(&o.force, "force", false, "Force le recalcul meme si deja persiste")
	fs.BoolVar(&o.dryRun, "dry-run", false, "Mode dry-run (--shared-csr) : compte les matchs sans appel API ni écriture")
	fs.BoolVar(&o.compareFormulas, "compare-formulas", false, "Simulation des 5 variantes de formule LUSR (baseline/piste-A/B/C/A+C) sur --last-n matchs")
	fs.IntVar(&o.lastN, "last-n", 20, "Nombre de derniers matchs pour --compare-formulas (0 = tous)")
	if err := fs.Parse(args); err != nil {
		return o, err
	}
	o.gamertag = strings.TrimSpace(o.gamertag)
	return o, nil
}

// anyPassSelected dit si au moins une passe est demandée.
func (o backfillOptions) anyPassSelected() bool {
	return o.engagementScores || o.citations || o.citationsRecomputeAll || o.lusr || o.csr ||
		o.sharedCSR || o.perf || o.assistsModel || o.compositeOnly || o.compareFormulas
}

// validate refuse les combinaisons d'options incohérentes (avant tout accès aux bases).
func (o backfillOptions) validate() error {
	if o.allPlayers && o.gamertag != "" {
		return fmt.Errorf("--gamertag et --all sont mutuellement exclusifs")
	}
	if !o.allPlayers && o.gamertag == "" {
		return fmt.Errorf("--gamertag est obligatoire sauf avec --all")
	}
	if !o.anyPassSelected() {
		return fmt.Errorf("aucun backfill selectionne (utiliser --engagement-scores, --citations, --citations-recompute-all, --lusr, --csr, --shared-csr, --perf, --assists-model, --composite-only ou --compare-formulas)")
	}
	if o.dryRun && !o.sharedCSR {
		return fmt.Errorf("--dry-run n'est supporté qu'avec --shared-csr")
	}
	return nil
}

// passesAvantCSR : passes titrées jouées avant les passes CSR, dans l'ordre.
func (o backfillOptions) passesAvantCSR() []titledPass {
	return selectPasses(
		passChoice{o.engagementScores, passEngagement},
		passChoice{o.citations, passCitations},
		passChoice{o.lusr, passLUSR},
	)
}

// passesApresCSR : passes titrées jouées après les passes CSR, dans l'ordre.
func (o backfillOptions) passesApresCSR() []titledPass {
	return selectPasses(
		passChoice{o.perf, passPerf},
		passChoice{o.assistsModel, passAssistsModel},
		passChoice{o.compositeOnly, passCompositeOnly},
		passChoice{o.citationsRecomputeAll, passCitationsRecomputeAll},
	)
}

// passChoice associe une passe titrée à son interrupteur.
type passChoice struct {
	on   bool
	pass titledPass
}

// selectPasses garde, dans l'ordre, les passes dont l'interrupteur est levé.
func selectPasses(choices ...passChoice) []titledPass {
	var out []titledPass
	for _, c := range choices {
		if c.on {
			out = append(out, c.pass)
		}
	}
	return out
}

func runBackfill(cfg *config.AppConfig, args []string) error {
	o, err := parseBackfillOptions(args)
	if err != nil {
		return err
	}
	if err := o.validate(); err != nil {
		return err
	}
	if o.csr || o.sharedCSR {
		if err := requireCSRCapability(cfg, o.titleSlug); err != nil {
			return err
		}
	}

	ctx := context.Background()
	target := backfillTarget{titleSlug: o.titleSlug, all: o.allPlayers, gamertag: o.gamertag}
	for _, pass := range o.passesAvantCSR() {
		if err := runTitledPass(ctx, cfg, target, o.force, pass); err != nil {
			return err
		}
	}
	if err := runBackfillCSRPasses(ctx, cfg, target, o.csr, o.sharedCSR, o.force, o.dryRun); err != nil {
		return err
	}
	for _, pass := range o.passesApresCSR() {
		if err := runTitledPass(ctx, cfg, target, o.force, pass); err != nil {
			return err
		}
	}
	if o.compareFormulas {
		return runFormulaSims(ctx, cfg, target, o.lastN)
	}
	return nil
}

// runBackfillCSRPasses : --csr puis --shared-csr (titre par defaut, appel API).
func runBackfillCSRPasses(ctx context.Context, cfg *config.AppConfig, t backfillTarget, csr, sharedCSR, force, dryRun bool) error {
	if !csr && !sharedCSR {
		return nil
	}
	var player *domain.PlayerSummary
	if !t.all {
		p, err := loadPlayerSummary(cfg, t.gamertag)
		if err != nil {
			return err
		}
		player = p
	}
	if csr {
		if t.all {
			if err := runBackfillAllCSR(ctx, cfg, force); err != nil {
				return err
			}
		} else if err := runBackfillCSRForPlayer(ctx, cfg, player, force); err != nil {
			return err
		}
	}
	if sharedCSR {
		if t.all {
			return runBackfillAllSharedCSR(ctx, cfg, force, dryRun)
		}
		return runBackfillSharedCSRForPlayer(ctx, cfg, player, force, dryRun)
	}
	return nil
}

// runFormulaSims : --compare-formulas sur les joueurs du titre.
func runFormulaSims(ctx context.Context, cfg *config.AppConfig, t backfillTarget, lastN int) error {
	players, err := backfillPlayers(cfg, t)
	if err != nil {
		return err
	}
	resolver := cfg.PathResolver()
	for _, player := range players {
		if _, statErr := os.Stat(resolver.PlayerDBPath(t.titleSlug, player.Gamertag)); os.IsNotExist(statErr) {
			fmt.Printf("sim-formula SKIP: title=%s gamertag=%s reason=no_player_db\n", t.titleSlug, player.Gamertag)
			continue
		}
		if err := runFormulaSimForPlayer(ctx, cfg, t.titleSlug, &player, lastN); err != nil {
			if !t.all {
				return err
			}
			fmt.Printf("sim-formula FAIL: gamertag=%s err=%v\n", player.Gamertag, err)
		}
	}
	return nil
}

// ── Simulation de formules LUSR ──────────────────────────────────────────────
//
// Compare 5 variantes (baseline / piste-A / B / C / A+C) sur les N derniers
// matchs, partant de InitialMU=1500. Aide à choisir la formule optimale.

func runFormulaSimForPlayer(ctx context.Context, cfg *config.AppConfig, titleSlug string, player *domain.PlayerSummary, lastN int) error {
	engine := go_sync.NewSyncEngineForTitle(cfg.RepoRoot, titleSlug, player.Gamertag, player.XUID, nil, nil).
		WithSessionOptionsFromConfig(cfg)
	report, err := engine.RunFormulaSim(ctx, lastN)
	if err != nil {
		return err
	}
	labelN := "tous"
	if lastN > 0 {
		labelN = fmt.Sprintf("%d", lastN)
	}
	fmt.Printf("\n══ sim-formula %s (last %s matchs, depuis μ=1500) ══\n", player.Gamertag, labelN)
	if len(report.Results) == 0 {
		fmt.Printf("  (aucun match éligible LUSR)\n")
		return nil
	}
	// En-tête
	fmt.Printf("  %-20s %6s", "chain", "matchs")
	for _, v := range go_sync.SimulationVariants {
		fmt.Printf("  %-18s", v.Name)
	}
	fmt.Println()
	fmt.Printf("  %s\n", strings.Repeat("─", 20+7+len(go_sync.SimulationVariants)*20))

	for _, r := range report.Results {
		fmt.Printf("  %-20s %6d", r.Chain, r.MatchCount)
		for _, v := range go_sync.SimulationVariants {
			mu := r.MUByVariant[v.Name]
			tier := go_sync.FormatTierLabel(mu)
			fmt.Printf("  %6.0f %-11s", mu, tier)
		}
		fmt.Println()
	}
	// Sigma baseline par chaîne — mesure la convergence TrueSkill.
	fmt.Printf("  sigma (baseline):")
	for _, r := range report.Results {
		fmt.Printf("  %s=%.1f", r.Chain, r.SigmaByVariant["baseline"])
	}
	fmt.Println()
	return nil
}
