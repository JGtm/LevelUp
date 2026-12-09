package main

// cmd_import_matches_test.go — ce qui se teste sans base ni réseau : la lecture et la validation des
// identifiants, la porte d'entrée de la commande, et le compte d'un film absent chez Halo (résultat,
// pas erreur).

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"levelup/go-api/internal/config"
	go_sync "levelup/go-api/internal/sync"
)

const (
	idImportA = "aabbccdd-0000-4000-8000-0000000000a1"
	idImportB = "aabbccdd-0000-4000-8000-0000000000b2"
)

func TestIdentifiantsAImporter_RassembleNormaliseDedoublonne(t *testing.T) {
	fichier := filepath.Join(t.TempDir(), "ids.txt")
	contenu := "# commentaire\n" + strings.ToUpper(idImportB) + "\n\n  " + idImportA + "  \n"
	if err := os.WriteFile(fichier, []byte(contenu), 0o644); err != nil {
		t.Fatal(err)
	}
	var m listeIdentifiants
	if err := m.Set(idImportA + "," + idImportB); err != nil {
		t.Fatal(err)
	}
	ids, err := identifiantsAImporter(m, fichier)
	if err != nil {
		t.Fatalf("identifiantsAImporter: %v", err)
	}
	if len(ids) != 2 || ids[0] != idImportA || ids[1] != idImportB {
		t.Fatalf("ids = %v, attendu [%s %s] (minuscules, sans doublon, ordre de saisie)", ids, idImportA, idImportB)
	}
}

func TestIdentifiantsAImporter_RefuseUnIdentifiantInvalide(t *testing.T) {
	for _, mauvais := range []string{"pas un id", "../../etc/passwd", idImportA + "'; DROP TABLE x;--", "zz-zz"} {
		_, err := identifiantsAImporter([]string{idImportA, mauvais}, "")
		if err == nil || !strings.Contains(err.Error(), "invalide") {
			t.Errorf("%q : erreur = %v, attendu un refus pour identifiant invalide", mauvais, err)
		}
	}
}

func TestIdentifiantsAImporter_AucunMatch(t *testing.T) {
	if _, err := identifiantsAImporter(nil, ""); err == nil {
		t.Fatal("aucune erreur sans identifiant")
	}
	if _, err := identifiantsAImporter(nil, filepath.Join(t.TempDir(), "absent.txt")); err == nil {
		t.Fatal("aucune erreur pour un fichier absent")
	}
}

func TestImportMatches_PlayerObligatoireHorsDryRun(t *testing.T) {
	cfg := &config.AppConfig{RepoRoot: t.TempDir()}
	err := runImportMatches(cfg, []string{"--match", idImportA})
	if err == nil || !strings.Contains(err.Error(), "--player") {
		t.Fatalf("erreur = %v, attendu un message sur --player", err)
	}
}

func TestImportMatches_IdentifiantInvalideRefuseAvantToutAcces(t *testing.T) {
	cfg := &config.AppConfig{RepoRoot: t.TempDir()}
	err := runImportMatches(cfg, []string{"--dry-run", "--match", "pas un id"})
	if err == nil || !strings.Contains(err.Error(), "invalide") {
		t.Fatalf("erreur = %v, attendu le refus de l'identifiant (et non l'absence de base)", err)
	}
}

// Un film que Halo ne sert plus est compté « absent », sans erreur ; le bilan n'est en échec que pour
// un match ou un film réellement en erreur.
func TestBilanImport_FilmAbsentEstUnResultatPasUneErreur(t *testing.T) {
	rep := go_sync.ImportReport{Imported: []string{idImportA}, NotFound: []string{idImportB}}
	if err := bilanImport(context.Background(), rep, bilanArchive{sauves: 1, expires: 2}); err != nil {
		t.Fatalf("films absents et match introuvable ne sont pas des erreurs : %v", err)
	}
	if err := bilanImport(context.Background(), rep, bilanArchive{erreurs: 1}); err == nil {
		t.Fatal("un film en erreur doit rendre le bilan en échec")
	}
	rep.Failed = []go_sync.ImportFailure{{MatchID: idImportA, Err: context.Canceled}}
	if err := bilanImport(context.Background(), rep, bilanArchive{}); err == nil {
		t.Fatal("un match en échec doit rendre le bilan en échec")
	}
}

type telechargeurSansFilm struct{}

func (telechargeurSansFilm) GetFilmChunks(context.Context, string) ([]go_sync.FilmChunk, bool, error) {
	return nil, false, nil
}

func TestImportMatches_FilmAbsentChezHaloCompte(t *testing.T) {
	racine := t.TempDir()
	b := archiverLesFilms(context.Background(), context.Background(), telechargeurSansFilm{}, racine, []string{idImportA})
	if b.expires != 1 || b.sauves != 0 || b.erreurs != 0 {
		t.Fatalf("bilan = %+v, attendu 1 film absent compté, aucune erreur", b)
	}
}
