package main

// cmd_import_matches_schema.go — la garde de schéma de `import-matches`.
//
// La commande écrit des lignes de match dans la base partagée. Lancée par une version plus récente que celle
// qui a créé la base (application installée en retard sur ce binaire), elle écrirait dans un schéma qu'elle ne
// connaît pas à jour. Le marqueur est celui du serveur : `title_schema_version` (version atteinte) et
// `schema_migrations` (étapes appliquées), lus par `migration.InspectSchema` en lecture seule. Une base en
// retard (étapes en attente) ou plus récente que le binaire est refusée avant toute écriture.
//
// `--migrer` monte le schéma par le chemin du serveur au démarrage (boot_shared_migrations.go) : lecture de
// l'état, copie de sécurité de la base fermée (`migration.BackupBeforeUpgrade`), puis le runner
// (`RunForTitleDB`, target shared). Rien n'est migré sans cette option. Seule la base partagée est vérifiée : les
// autres bases n'y reçoivent aucune ligne de match (metadata ne reçoit que des noms d'assets, au mieux).

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"levelup/go-api/internal/config"
	titlePkg "levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/migration"
	"levelup/go-api/internal/platform/diskfree"
)

// errSchemaEnRetard : la base partagée a des étapes de schéma en attente.
var errSchemaEnRetard = errors.New("schéma de la base partagée en retard sur ce binaire")

// ouvrirEnLecture ouvre une base en lecture (duckdb.OpenReadForQuery en production) et rend sa fermeture.
type ouvrirEnLecture func(path string, timezone ...string) (*sql.DB, func(), error)

// etatSchemaPartage lit, sans écrire, l'état de schéma de la base partagée du titre par défaut.
func etatSchemaPartage(ctx context.Context, path string, ouvrir ouvrirEnLecture) (migration.SchemaState, error) {
	db, release, err := ouvrir(path)
	if err != nil {
		return migration.SchemaState{}, erreurOuverture("open shared lecture", path, err)
	}
	defer release()
	return migration.InspectSchema(ctx, db, titlePkg.DefaultSlug, migration.TargetShared)
}

// verifierSchemaPartage refuse une base plus récente que le binaire ou en retard sur lui.
func verifierSchemaPartage(st migration.SchemaState) error {
	if err := st.CheckNotNewer(); err != nil {
		return err
	}
	if st.Pending > 0 {
		return fmt.Errorf("%w : %d étape(s) de schéma en attente (base v%d, ce binaire v%d) ; "+
			"relancer avec --migrer pour monter le schéma (une copie de sécurité est faite avant)",
			errSchemaEnRetard, st.Pending, st.Version, st.BinaryVersion)
	}
	return nil
}

// assurerSchemaPartage vérifie le schéma avant toute écriture ; avec migrer, monte d'abord un schéma en retard.
func assurerSchemaPartage(ctx context.Context, cfg *config.AppConfig, path string, migrer bool, ouvrir ouvrirEnLecture) error {
	preparerEtapesDeMigration()
	st, err := etatSchemaPartage(ctx, path, ouvrir)
	if err != nil {
		return err
	}
	if migrer && st.Pending > 0 && st.CheckNotNewer() == nil {
		if err := monterSchemaPartage(ctx, cfg, path, st); err != nil {
			return err
		}
		if st, err = etatSchemaPartage(ctx, path, ouvrir); err != nil {
			return err
		}
	}
	return verifierSchemaPartage(st)
}

// migrerSchemaPartage copie la base fermée puis applique les migrations shared, comme le serveur au démarrage.
func monterSchemaPartage(ctx context.Context, cfg *config.AppConfig, path string, st migration.SchemaState) error {
	res, err := migration.BackupBeforeUpgrade(ctx, migration.BackupParams{
		DBPath:  path,
		DestDir: cfg.PathResolver().MigrationBackupsDir(),
		Version: st.Version,
		Now:     time.Now(),
		FreeBytes: func(p string) (uint64, error) {
			free, _, err := diskfree.Free(p)
			return free, err
		},
	})
	if err != nil {
		return fmt.Errorf("copie de sécurité avant la montée du schéma: %w", err)
	}
	fmt.Printf("copie de sécurité avant la montée : %v\n", res.Copied)
	return applyTitleMigrationsOnDB(path, titlePkg.DefaultSlug, migration.TargetShared)
}

// preparerEtapesDeMigration charge le registre des étapes de migration (les étapes title-owned sont posées par
// main avant toute commande ; idempotent).
func preparerEtapesDeMigration() {
	_ = migration.All()
}
