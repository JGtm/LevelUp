package main

// cmd_import_matches_test.go — ce qui se teste sans base ni réseau : la lecture et la validation des
// identifiants, la porte d'entrée de la commande, et le compte d'un film absent chez Halo (résultat,
// pas erreur).

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"levelup/go-api/internal/config"
	"levelup/go-api/internal/platform/auth/tokencipher"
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

// Sans --bureau la configuration du processus est gardée telle quelle ; avec --bureau, c'est celle du
// chargeur du profil de bureau (racine de données et coffre de jetons de l'application).
func TestConfigurationDeLImport_BureauChoisitLeProfilBureau(t *testing.T) {
	courante := &config.AppConfig{RepoRoot: t.TempDir()}
	bureau := &config.AppConfig{RepoRoot: t.TempDir()}
	appels := 0
	avant := chargerConfigBureau
	chargerConfigBureau = func() (*config.AppConfig, error) { appels++; return bureau, nil }
	t.Cleanup(func() { chargerConfigBureau = avant })

	got, err := configurationDeLImport(courante, false)
	if err != nil || got != courante || appels != 0 {
		t.Fatalf("sans --bureau : cfg=%p err=%v appels=%d, attendu la configuration du processus, aucun chargement", got, err, appels)
	}
	got, err = configurationDeLImport(courante, true)
	if err != nil || got != bureau || appels != 1 {
		t.Fatalf("avec --bureau : cfg=%p err=%v appels=%d, attendu la configuration du profil de bureau", got, err, appels)
	}
}

// Le chargeur réel de --bureau est celui du profil de bureau, qui porte le coffre de jetons.
func TestImportMatches_BureauUtiliseLeChargeurDuProfilBureau(t *testing.T) {
	t.Setenv(config.EnvDataDir, t.TempDir())
	t.Setenv("LEVELUP_DEMO_MODE", "")
	t.Cleanup(func() { tokencipher.InstallProcess(tokencipher.Plain()) })
	cfg, err := chargerConfigBureau()
	if err != nil {
		t.Fatalf("chargerConfigBureau: %v", err)
	}
	if cfg.Deployment != config.DeploymentDesktop || !cfg.Capabilities.TokenVault {
		t.Fatalf("profil = %q, TokenVault = %v : attendu le profil de bureau avec son coffre", cfg.Deployment, cfg.Capabilities.TokenVault)
	}
}

// Un match laissé de côté pour un échec passager du film (rien n'est écrit pour lui) rend le bilan en échec et
// est nommé, pour qu'une nouvelle passe le reprenne.
func TestBilanImport_MatchARetenterRendLeBilanEnEchec(t *testing.T) {
	rep := go_sync.ImportReport{ARetenter: []go_sync.ImportFailure{{MatchID: idImportA, Err: context.Canceled}}}
	err := bilanImport(context.Background(), rep, bilanArchive{})
	if !errors.Is(err, errImportIncomplet) {
		t.Fatalf("erreur = %v, attendu errImportIncomplet", err)
	}
	if !strings.Contains(err.Error(), "à retenter") {
		t.Fatalf("l'erreur doit annoncer les matchs à retenter : %v", err)
	}
}
