package main

// cmd_backfill_weapon_accuracy.go — sous-commande `levelup backfill-weapon-accuracy`.
//
// ELLE REMPLIT `shared.match_weapon_accuracy` (TIRS, TOUCHES ET TOUCHES PAR ZONE DU CORPS) POUR LES MATCHS DEJA SYNCHRONISES. Le fil de l eau ne
// couvre que les artefacts construits par les cycles a venir (derivation post-sync, cf.
// internal/sync/replayartifacts/weaponaccuracy.go) : le parc existant passe par cette commande.
//
// # ELLE NE DECODE AUCUN FILM, ET ELLE N EN RE-CUIT AUCUN
//
// La source est l ARTEFACT de rejeu deja range, dont le bilan de tir `shotStats[].weapons[]` existe
// depuis le schema 130 (decodeur v1.9.1) et ses zones par arme depuis le schema 156. Un artefact d un schema
// anterieur n a pas de bilan : le match est compte « sans bilan par arme », jamais ecrit a zero. Un artefact
// du schema 130 a 155 a un bilan mais aucune zone : il est compte « de schema sans zone » et n ecrit rien (ses
// lignes en place se lisent « zones inconnues ») ; sa regeneration ecrit ses zones. Cette passe ne fait que LIRE et ECRIRE, un
// artefact a la fois ; cuire des artefacts en lot est INTERDIT (bombe RAM).
//
// # ELLE EST REPRENABLE
//
// La cle de reprise est la revision de la projection (`projection_rev`) de la derniere passe du match,
// dans la vue `match_weapon_accuracy_latest` ; `--force` re-ecrit (nouvelle passe, la vue ne retient que la
// derniere). Apres une regeneration du parc de rejeux, `--force` est le bon geste. La lecture, la projection et
// l ecriture par rafales sont celles du rattrapage du demarrage du serveur (`sync/weaponprecision.Backfill`) :
// une seule fonction.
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
	"flag"
	"fmt"
	"os"
	"time"

	"levelup/go-api/internal/config"
	titlePkg "levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/games"
	"levelup/go-api/internal/persist"
	"levelup/go-api/internal/platform/duckdb"
	"levelup/go-api/internal/sync/weaponprecision"
)

// weaponAccuracyOptions : les reglages de la passe.
type weaponAccuracyOptions struct {
	titleSlug string
	limit     int
	force     bool
	dryRun    bool
	match     string
	// zones : le titre porte film.weapon_hit_zones ; faux, aucune zone n'est ecrite.
	zones bool
}

// bilanWeaponAccuracyBackfill : ce que la passe a fait, et pourquoi elle a saute ce qu elle a saute.
// `SansBilan` n est pas un echec : artefact d un schema anterieur au bilan par arme, ou film sans tir lu.
type bilanWeaponAccuracyBackfill struct {
	weaponprecision.Report
	joueurs, joueursSuffisants, lignes, lignesApprox, lignesAvecZones int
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

	o.zones = caps.Has(games.CapFilmWeaponHitZones)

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
	debut := time.Now()
	b, err := executerWeaponAccuracy(ctx, db, pr, o)
	fmt.Printf("precision par arme : %d ecrits, %d deja a la revision courante, %d sans artefact, "+
		"%d sans bilan par arme, %d de schema sans zone, %d illisibles, %d echecs — %s\n",
		b.Written, b.Current, b.NoArtifact, b.NoBreakdown, b.OldSchema, b.Unreadable, b.Failed,
		time.Since(debut).Round(time.Second))
	if b.lignes > 0 {
		fmt.Printf("totaux du corpus projete : %d joueurs (%d avec donnees suffisantes), %d lignes joueur-arme dont %d approximatives (%.1f %%), %d avec zones connues\n",
			b.joueurs, b.joueursSuffisants, b.lignes, b.lignesApprox,
			100*float64(b.lignesApprox)/float64(b.lignes), b.lignesAvecZones)
	}
	if err != nil {
		return fmt.Errorf("precision par arme : %w", err)
	}
	return nil
}

// executerWeaponAccuracy lance le rattrapage commun sur la base ouverte en ecriture par la commande (serveur
// arrete) et cumule les compteurs de corpus de chaque passe projetee.
func executerWeaponAccuracy(ctx context.Context, db *sql.DB, pr *titlePkg.PathResolver, o weaponAccuracyOptions) (bilanWeaponAccuracyBackfill, error) {
	var b bilanWeaponAccuracyBackfill
	segment := func(context.Context) (*sql.DB, func(), error) { return db, func() {}, nil }
	opts := weaponprecision.Options{
		TitleSlug:    o.titleSlug,
		Zones:        o.zones,
		ArtifactPath: func(id string) string { return pr.ReplayArtifactPath(o.titleSlug, id) },
		Force:        o.force,
		DryRun:       o.dryRun,
		Match:        o.match,
		Limit:        o.limit,
		Observe: func(id string, batch persist.WeaponAccuracyBatch) {
			joueurs, suffisants, lignes, approx, zones := compterPasseWeaponAccuracy(batch)
			b.joueurs += joueurs
			b.joueursSuffisants += suffisants
			b.lignes += lignes
			b.lignesApprox += approx
			b.lignesAvecZones += zones
			if o.dryRun {
				fmt.Printf("  %-40s schema=%3d joueurs=%2d suffisants=%2d lignes=%3d approximatives=%3d zones connues=%3d\n",
					id, batch.DocSchema, joueurs, suffisants, lignes, approx, zones)
			}
		},
	}
	rep, err := weaponprecision.Backfill(ctx, weaponprecision.Access{Read: segment, Write: segment}, opts)
	b.Report = rep
	return b, err
}

// compterPasseWeaponAccuracy : les compteurs d UNE passe, pour le bilan et la ligne de --dry-run.
func compterPasseWeaponAccuracy(batch persist.WeaponAccuracyBatch) (joueurs, suffisants, lignes, approx, zones int) {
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
			if w.Zones != nil {
				zones++
			}
		}
	}
	return joueurs, suffisants, lignes, approx, zones
}
