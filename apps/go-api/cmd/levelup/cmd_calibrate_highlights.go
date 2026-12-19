package main

// cmd_calibrate_highlights.go — sous-commande `levelup calibrate-highlights` : verse les moments que les joueurs ont écartés
// (supprimer un clip range un rejet, ADR 0052 D-12) dans la vérité terrain du détecteur de temps forts, comme NÉGATIFS
// anonymisés (ADR 0052, D-21).
//
// La vérité terrain (`internal/service/highlights/testdata/verite_terrain.json`) est versionnée et publique : elle ne porte que
// des clés anonymes (`M31` pour un match, `J02` pour un joueur). La table de correspondance clé -> identifiant réel vit sous
// `data/` (PathResolver.HighlightsCalibrationTablePath), jamais versionnée ; la sortie de la commande ne montre aucun
// identifiant réel. Les tests de vérité terrain lisent les négatifs : un moment que le détecteur propose sur une fenêtre
// écartée est une erreur.
//
// Usage :
//
//	levelup calibrate-highlights --dry-run                  # simulation : le bilan, rien d'écrit (ni table ni vérité terrain)
//	levelup calibrate-highlights                            # verse les nouveaux rejets (table, puis vérité terrain)
//
// Idempotente : un rejet déjà versé n'est pas dupliqué. Lecture de la base sociale par `OpenReadForQuery` (cohabite avec un
// serveur en marche). La fenêtre d'un rejet est sur l'axe du rejeu ; elle est mise sur l'horloge du match avec l'artefact de
// rejeu du match : sans artefact, le rejet reste pour une prochaine exécution.

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"

	"levelup/go-api/internal/config"
	"levelup/go-api/internal/domain"
	titlePkg "levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/platform/duckdb"
	"levelup/go-api/internal/replayartifact"
	"levelup/go-api/internal/service/highlights/calibrage"
)

// calibrateOptions : les réglages de la commande.
type calibrateOptions struct {
	titleSlug     string
	dryRun        bool
	dbPath        string
	replaysDir    string
	truthPath     string
	tablePath     string
	idsLocauxPath string
}

func runCalibrateHighlights(cfg *config.AppConfig, args []string) error {
	fs := flag.NewFlagSet("calibrate-highlights", flag.ExitOnError)
	o := calibrateOptions{}
	fs.StringVar(&o.titleSlug, "title", titlePkg.DefaultSlug, "slug du titre")
	fs.BoolVar(&o.dryRun, "dry-run", false, "simulation : le bilan seul, ni la table de correspondance ni la verite terrain ne sont ecrites")
	fs.StringVar(&o.dbPath, "db", "", "base sociale a lire (defaut : celle du titre)")
	fs.StringVar(&o.replaysDir, "replays-dir", "", "dossier des artefacts de rejeu (defaut : celui du titre)")
	fs.StringVar(&o.truthPath, "truth", "", "fichier de verite terrain (defaut : celui du depot)")
	fs.StringVar(&o.tablePath, "table", "", "table de correspondance locale (defaut : celle du titre sous data/)")
	fs.StringVar(&o.idsLocauxPath, "ids-locaux", "", "ids.local.json des tests a reprendre dans la table (defaut : celui du depot, s'il existe)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	pr := cfg.PathResolver()
	if o.dbPath == "" {
		o.dbPath = pr.SharedSocialDBPath(o.titleSlug)
	}
	if o.tablePath == "" {
		o.tablePath = pr.HighlightsCalibrationTablePath(o.titleSlug)
	}
	testdata := filepath.Join(cfg.Roots().Resources, "apps", "go-api", "internal", "service", "highlights", "testdata")
	if o.truthPath == "" {
		o.truthPath = filepath.Join(testdata, "verite_terrain.json")
	}
	if o.idsLocauxPath == "" {
		o.idsLocauxPath = filepath.Join(testdata, "ids.local.json")
	}
	if o.replaysDir == "" {
		o.replaysDir = pr.ReplayArtifactsDir(o.titleSlug)
	}
	if _, err := os.Stat(o.truthPath); err != nil {
		return fmt.Errorf("verite terrain introuvable (%s, voir --truth): %w", o.truthPath, err)
	}
	repo := duckdb.NewMomentVoteRepoAt(o.dbPath)
	return verserRejets(context.Background(), o, repo.Rejections, clockOffsetFromArtifacts(o.replaysDir), os.Stdout)
}

// verserRejets : lit les rejets, les verse dans la table puis la vérité terrain (dans cet ordre : une clé donnée n'est jamais
// perdue) et écrit le bilan, sans identifiant réel.
func verserRejets(ctx context.Context, o calibrateOptions, lire func(context.Context) ([]domain.MomentVote, error),
	offset calibrage.ClockOffset, out io.Writer) error {
	votes, err := lire(ctx)
	if err != nil {
		return err
	}
	truth, err := calibrage.LoadTruth(o.truthPath)
	if err != nil {
		return err
	}
	table, err := calibrage.LoadTable(o.tablePath)
	if err != nil {
		return err
	}
	if err := importerIDsLocaux(table, o.idsLocauxPath); err != nil {
		return err
	}
	rejs := make([]calibrage.Rejection, 0, len(votes))
	for _, v := range votes {
		rejs = append(rejs, calibrage.Rejection{MatchID: v.MatchID, MomentID: v.MomentID, XUID: v.XUID,
			HasWindow: v.HasWindow, StartMs: v.WindowStartMs, EndMs: v.WindowEndMs})
	}
	rep := calibrage.Pour(truth, table, rejs, offset)
	mode := "APPLICATION"
	if o.dryRun {
		mode = "SIMULATION (rien d'ecrit)"
	} else {
		if err := table.Save(o.tablePath); err != nil {
			return fmt.Errorf("table de correspondance: %w", err)
		}
		if err := truth.Save(o.truthPath); err != nil {
			return fmt.Errorf("verite terrain: %w", err)
		}
	}
	_, err = fmt.Fprintf(out, "=== Calibrage des temps forts — %s — %s ===\n"+
		"rejets courants lus : %d\n"+
		"versement : %d negatif(s), dont %d sans fenetre (non jugeables par le detecteur)\n"+
		"deja verses : %d\n"+
		"laisses pour plus tard (rejeu du match absent) : %d\n",
		o.titleSlug, mode, rep.Read, rep.Added, rep.Windowless, rep.Already, rep.NoArtifact)
	return err
}

// importerIDsLocaux reprend dans la table les correspondances du fichier `ids.local.json` des tests (clés des matchs déjà
// versés à la main), pour que les nouvelles clés ne les recoupent jamais. Un fichier absent n'est pas une erreur.
func importerIDsLocaux(table *calibrage.Table, path string) error {
	if path == "" {
		return nil
	}
	raw, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var known map[string]string
	if err := json.Unmarshal(raw, &known); err != nil {
		return fmt.Errorf("ids locaux illisibles (%s): %w", path, err)
	}
	table.ImportMatchs(known)
	return nil
}

// clockOffsetFromArtifacts rend l'écart entre l'axe du rejeu et l'horloge du match d'après l'artefact de rejeu du match : le
// même calcul que le détecteur (`originMs - t0FilmMs`, zéro quand l'un manque).
func clockOffsetFromArtifacts(dir string) calibrage.ClockOffset {
	cache := map[string]int64{}
	return func(matchID string) (int64, error) {
		file := titlePkg.ReplayArtifactFileName(matchID)
		if off, ok := cache[file]; ok {
			return off, nil
		}
		raw, err := replayartifact.ReadBytes(filepath.Join(dir, file))
		if err != nil {
			if !errors.Is(err, fs.ErrNotExist) {
				slog.Warn("calibrate-highlights: artefact de rejeu illisible", "file", file, "err", err)
			}
			return 0, calibrage.ErrNoArtifact
		}
		var head struct {
			OriginMs *int64 `json:"originMs"`
			T0FilmMs *int64 `json:"t0FilmMs"`
		}
		if err := json.Unmarshal(raw, &head); err != nil {
			slog.Warn("calibrate-highlights: artefact de rejeu illisible", "file", file, "err", err)
			return 0, calibrage.ErrNoArtifact
		}
		var off int64
		if head.OriginMs != nil && head.T0FilmMs != nil {
			off = *head.OriginMs - *head.T0FilmMs
		}
		cache[file] = off
		return off, nil
	}
}
