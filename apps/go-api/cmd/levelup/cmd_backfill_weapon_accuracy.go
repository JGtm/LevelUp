package main

// cmd_backfill_weapon_accuracy.go — sous-commande `levelup backfill-weapon-accuracy`.
//
// ELLE REMPLIT `shared.match_weapon_accuracy` POUR LES MATCHS DEJA SYNCHRONISES. Le fil de l eau ne
// couvre que les artefacts construits par les cycles a venir (derivation post-sync, cf.
// internal/sync/replayartifacts/weaponaccuracy.go) : le parc existant passe par cette commande.
//
// # ELLE NE DECODE AUCUN FILM, ET ELLE N EN RE-CUIT AUCUN
//
// La source est l ARTEFACT de rejeu deja range, dont le bilan de tir `shotStats[].weapons[]` existe
// depuis le schema 130 (decodeur v1.9.1). Un artefact d un schema anterieur n a pas de bilan : le match
// est compte « sans bilan par arme », jamais ecrit a zero. Cette passe ne fait que LIRE et ECRIRE, un
// artefact a la fois ; cuire des artefacts en lot est INTERDIT (bombe RAM).
//
// # ELLE EST REPRENABLE
//
// La cle de reprise est la presence du match dans la vue `match_weapon_accuracy_latest` ; `--force`
// re-ecrit (nouvelle passe, la vue ne retient que la derniere). Apres une regeneration du parc de
// rejeux, `--force` est le bon geste.
//
// Usage (SERVEUR ARRETE : DuckDB n autorise qu un processus par fichier ; --dry-run joue les
// migrations, comme backfill-flag-grabs-net, mais n ecrit aucune ligne de precision) :
//
//	levelup backfill-weapon-accuracy --dry-run        # une ligne par match, aucune ecriture
//	levelup backfill-weapon-accuracy --match <uuid>   # un seul match
//	levelup backfill-weapon-accuracy                  # tout le parc, reprenable
//	levelup backfill-weapon-accuracy --force          # re-ecrit meme ce qui est deja en base

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"os"
	"time"

	"levelup/go-api/internal/config"
	titlePkg "levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/games"
	"levelup/go-api/internal/persist"
	"levelup/go-api/internal/platform/duckdb"
	"levelup/go-api/internal/sync/replayartifacts"
)

// weaponAccuracyOptions : les reglages de la passe.
type weaponAccuracyOptions struct {
	titleSlug string
	limit     int
	force     bool
	dryRun    bool
	match     string
}

// bilanWeaponAccuracyBackfill : ce que la passe a fait, et pourquoi elle a saute ce qu elle a saute.
// `sansBilan` n est pas un echec : artefact d un schema anterieur au bilan par arme, ou film sans tir lu.
type bilanWeaponAccuracyBackfill struct {
	ecrits, dejaEnBase, sansArtefact, sansBilan, echecs int
	joueurs, joueursSuffisants, lignes, lignesApprox    int
}

func runBackfillWeaponAccuracy(cfg *config.AppConfig, args []string) error {
	fs := flag.NewFlagSet("backfill-weapon-accuracy", flag.ExitOnError)
	o := weaponAccuracyOptions{}
	fs.StringVar(&o.titleSlug, "title", titlePkg.DefaultSlug, "slug du titre")
	fs.IntVar(&o.limit, "limit", 0, "borne le nombre de matchs projetes (0 = tous)")
	fs.BoolVar(&o.force, "force", false, "re-ecrire meme les matchs deja presents en base")
	fs.BoolVar(&o.dryRun, "dry-run", false, "projeter et imprimer les compteurs sans rien ecrire")
	fs.StringVar(&o.match, "match", "", "ne traiter que ce match (identifiant complet du registre)")
	if err := fs.Parse(args); err != nil {
		return err
	}

	// LE GATE EST UNE CAPABILITY, JAMAIS UN SLUG (ratchet no_slug_comparison_test.go).
	caps, err := capabilitesDuTitre(cfg, o.titleSlug)
	if err != nil {
		return err
	}
	if !caps.Has(games.CapFilmWeaponAccuracy) {
		fmt.Printf("le titre %s ne declare pas %s : rien a projeter (passe vide)\n",
			o.titleSlug, string(games.CapFilmWeaponAccuracy))
		return nil
	}

	pr := cfg.PathResolver()
	sharedPath := pr.SharedDBPath(o.titleSlug)
	if _, err := os.Stat(sharedPath); err != nil {
		return fmt.Errorf("shared_matches introuvable (%s): %w", sharedPath, err)
	}
	handle, err := duckdb.OpenReadWrite(sharedPath)
	if err != nil {
		return fmt.Errorf("open shared RW (%s): %w (serveur arrete ?)", sharedPath, err)
	}
	defer handle.Close()
	db := handle.SQLDb()
	// La table et sa vue doivent exister AVANT de lire ou d ecrire : la commande tourne serveur arrete.
	if err := migrerSchemaPartage(db, o.titleSlug); err != nil {
		return err
	}
	return passeWeaponAccuracy(context.Background(), db, pr, o)
}

// passeWeaponAccuracy : le coeur de la commande, sur une base deja migree (testable sur une base
// temporaire).
func passeWeaponAccuracy(ctx context.Context, db *sql.DB, pr *titlePkg.PathResolver, o weaponAccuracyOptions) error {
	candidats := []string{o.match}
	if o.match == "" {
		var err error
		if candidats, err = matchsDuRegistre(ctx, db, 0); err != nil {
			return err
		}
	}
	dejaEcrits := map[string]bool{}
	if !o.force {
		var err error
		if dejaEcrits, err = matchsDejaProjetesWeaponAccuracy(ctx, db); err != nil {
			return err
		}
	}
	debut := time.Now()
	b := projeterCorpusWeaponAccuracy(ctx, db, pr, o, candidats, dejaEcrits)
	fmt.Printf("precision par arme : %d ecrits, %d deja en base, %d sans artefact, "+
		"%d sans bilan par arme, %d echecs — %s\n",
		b.ecrits, b.dejaEnBase, b.sansArtefact, b.sansBilan, b.echecs,
		time.Since(debut).Round(time.Second))
	if b.lignes > 0 {
		fmt.Printf("totaux du corpus projete : %d joueurs (%d avec donnees suffisantes), %d lignes joueur-arme dont %d approximatives (%.1f %%)\n",
			b.joueurs, b.joueursSuffisants, b.lignes, b.lignesApprox,
			100*float64(b.lignesApprox)/float64(b.lignes))
	}
	if b.echecs > 0 {
		return fmt.Errorf("precision par arme : %d echec(s), voir les lignes ECHEC ci-dessus", b.echecs)
	}
	return nil
}

// matchsDejaProjetesWeaponAccuracy : la cle de reprise, lue sur la VUE `_latest` (ADR 0026).
func matchsDejaProjetesWeaponAccuracy(ctx context.Context, db *sql.DB) (map[string]bool, error) {
	rows, err := db.QueryContext(ctx, `SELECT DISTINCT match_id FROM match_weapon_accuracy_latest`)
	if err != nil {
		return nil, fmt.Errorf("matchs deja projetes (precision par arme): %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := map[string]bool{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("matchs deja projetes (precision par arme, scan): %w", err)
		}
		out[id] = true
	}
	return out, rows.Err()
}

// projeterCorpusWeaponAccuracy lit (et ecrit, hors --dry-run) les matchs du lot, UN ARTEFACT A LA FOIS.
// La projection est celle du fil de l eau (`ProjeterPrecisionParArme`), pas une seconde.
func projeterCorpusWeaponAccuracy(
	ctx context.Context, db *sql.DB, pr *titlePkg.PathResolver, o weaponAccuracyOptions,
	candidats []string, dejaEcrits map[string]bool,
) bilanWeaponAccuracyBackfill {
	var b bilanWeaponAccuracyBackfill
	p := persist.NewWeaponAccuracyPersister(db)
	projetes := 0
	for _, id := range candidats {
		if o.limit > 0 && projetes >= o.limit {
			break
		}
		if !o.force && dejaEcrits[id] {
			b.dejaEnBase++
			continue
		}
		doc, err := replayartifacts.LireArtefactRange(pr.ReplayArtifactPath(o.titleSlug, id))
		if errors.Is(err, os.ErrNotExist) {
			b.sansArtefact++
			continue
		}
		if err != nil {
			fmt.Printf("  ECHEC %s : %v\n", id, err)
			b.echecs++
			continue
		}
		batch := replayartifacts.ProjeterPrecisionParArme(id, doc)
		if batch.MatchID == "" {
			b.sansBilan++
			continue
		}
		projetes++
		joueurs, suffisants, lignes, approx := compterPasseWeaponAccuracy(batch)
		b.joueurs += joueurs
		b.joueursSuffisants += suffisants
		b.lignes += lignes
		b.lignesApprox += approx
		if o.dryRun {
			fmt.Printf("  %-40s schema=%3d joueurs=%2d suffisants=%2d lignes=%3d approximatives=%3d\n",
				id, batch.DocSchema, joueurs, suffisants, lignes, approx)
			continue
		}
		if err := p.PersistPass(ctx, batch); err != nil {
			// Jamais avale : l echec d UN match n arrete pas la passe, mais il se voit.
			fmt.Printf("  ECHEC %s : %v\n", id, err)
			b.echecs++
			continue
		}
		b.ecrits++
	}
	return b
}

// compterPasseWeaponAccuracy : les compteurs d UNE passe, pour le bilan et la ligne de --dry-run.
func compterPasseWeaponAccuracy(batch persist.WeaponAccuracyBatch) (joueurs, suffisants, lignes, approx int) {
	joueurs = len(batch.Players)
	for _, pl := range batch.Players {
		if pl.Sufficient {
			suffisants++
		}
		for _, w := range pl.Weapons {
			lignes++
			if w.ShotsApprox > 0 || w.HitsApprox > 0 {
				approx++
			}
		}
	}
	return joueurs, suffisants, lignes, approx
}
