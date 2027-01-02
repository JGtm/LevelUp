package ops

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"levelup/go-api/internal/migration"
	"levelup/go-api/internal/platform/duckdb"
)

// Une base sociale neuve, migrée mais jamais indexée (aucun dossier de captures), porte toutes les colonnes de l'indexeur :
// la vue d'un match lit ses médias sans erreur, et l'indexeur n'a plus rien à ajouter.
func TestMigrationsPosentToutesLesColonnesDeLIndexeur(t *testing.T) {
	for _, slug := range []string{"halo_infinite", "halo_5"} {
		t.Run(slug, func(t *testing.T) {
			ctx := context.Background()
			db, err := sql.Open("duckdb", filepath.Join(t.TempDir(), "shared_social.duckdb"))
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			if err := migration.RunForTitleDB(db, slug, migration.TargetSharedSocial); err != nil {
				t.Fatalf("migrations: %v", err)
			}
			cols, err := mediaFilesColumnSet(ctx, db)
			if err != nil {
				t.Fatal(err)
			}
			for _, c := range mediaFilesAddedColumns {
				if !cols[c.name] {
					t.Errorf("colonne %s absente d'une base neuve : seul l'indexeur la poserait", c.name)
				}
			}
			rows, err := db.QueryContext(ctx, duckdb.Q24MatchMedia, "joueur", "match")
			if err != nil {
				t.Fatalf("médias d'un match sur une base neuve: %v", err)
			}
			defer rows.Close()
			if rows.Next() {
				t.Error("une base neuve ne doit rendre aucun média")
			}
			if err := rows.Err(); err != nil {
				t.Fatal(err)
			}
		})
	}
}
