//go:build integration

package main

// cmd_import_matches_schema_integration_test.go — la garde de schéma d'import-matches sur une vraie base
// partagée en fichier : en retard = refus sans écriture, à jour = passage, --migrer = montée par le runner
// du serveur (après copie de sécurité).

import (
	"context"
	"database/sql"
	"errors"
	halomigrations "levelup/go-api/internal/games/halo_infinite/migrations"
	"os"
	"path/filepath"
	"testing"

	"levelup/go-api/internal/config"
	"levelup/go-api/internal/migration"
	"levelup/go-api/internal/platform/duckdb"
)

// baseMigree crée une base partagée migrée ; enRetard retire la ligne d'une étape du registre de migrations.
func baseMigree(t *testing.T, enRetard bool) string {
	t.Helper()
	migration.SetTitleStepsProvider(halomigrations.StepsFor)
	path := filepath.Join(t.TempDir(), "shared_matches_v2.duckdb")
	db, err := sql.Open("duckdb", path)
	if err != nil {
		t.Fatal(err)
	}
	if err := migration.RunForDB(db, migration.TargetShared); err != nil {
		t.Fatalf("migrations: %v", err)
	}
	if enRetard {
		if _, err := db.Exec(`DELETE FROM schema_migrations WHERE name IN
			(SELECT name FROM schema_migrations ORDER BY applied_at DESC, name DESC LIMIT 1)`); err != nil {
			t.Fatalf("retrait d'une étape: %v", err)
		}
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	return path
}

func enAttente(t *testing.T, path string) int {
	t.Helper()
	st, err := etatSchemaPartage(context.Background(), path, duckdb.OpenReadForQuery)
	if err != nil {
		t.Fatalf("etatSchemaPartage: %v", err)
	}
	return st.Pending
}

func TestSchemaPartage_EnRetardRefuseSansEcrire(t *testing.T) {
	path := baseMigree(t, true)
	cfg := &config.AppConfig{RepoRoot: t.TempDir()}
	if enAttente(t, path) == 0 {
		t.Fatal("la base de test n'est pas en retard")
	}

	err := assurerSchemaPartage(context.Background(), cfg, path, false, duckdb.OpenReadForQuery)
	if !errors.Is(err, errSchemaEnRetard) {
		t.Fatalf("erreur = %v, attendu errSchemaEnRetard", err)
	}
	if enAttente(t, path) == 0 {
		t.Fatal("le refus a modifié la base")
	}
}

func TestSchemaPartage_ADJourPasse(t *testing.T) {
	path := baseMigree(t, false)
	cfg := &config.AppConfig{RepoRoot: t.TempDir()}
	if err := assurerSchemaPartage(context.Background(), cfg, path, false, duckdb.OpenReadForQuery); err != nil {
		t.Fatalf("base à jour refusée: %v", err)
	}
}

func TestSchemaPartage_MigrerMonteLeSchemaApresCopie(t *testing.T) {
	path := baseMigree(t, true)
	cfg := &config.AppConfig{RepoRoot: t.TempDir()}

	if err := assurerSchemaPartage(context.Background(), cfg, path, true, duckdb.OpenReadForQuery); err != nil {
		t.Fatalf("--migrer: %v", err)
	}
	if n := enAttente(t, path); n != 0 {
		t.Fatalf("%d étape(s) encore en attente après --migrer", n)
	}
	copies, err := os.ReadDir(cfg.PathResolver().MigrationBackupsDir())
	if err != nil || len(copies) == 0 {
		t.Fatalf("aucune copie de sécurité avant la montée (err %v)", err)
	}
}
