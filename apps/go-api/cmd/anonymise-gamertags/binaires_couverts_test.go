package anonymisegamertags

// binaires_couverts_test.go — LES FICHIERS DE `libs/film` QUE LE BALAYAGE DE TEXTE NE LIT PAS.
//
// Le garde-rail du registre (`registre_test.go`) lit les fichiers TEXTE. Les autres (films, entrees
// du codec des faits, graines de fuzz) portent leurs identifiants sous une forme qu un balayage de
// texte ne voit pas : chacun est donc couvert par une autre preuve, NOMMEE ici. La liste est FERMEE :
// un fichier ni texte ni listé rougit, et un binaire neuf rejoint la liste avec la preuve qui le
// couvre ou une extension de texte. Une ligne qui ne couvre plus aucun fichier rougit aussi.

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// binaireCouvert : un motif de chemin (relatif a `libs/film`, separateurs `/`) et ce qui le couvre.
type binaireCouvert struct {
	motif      *regexp.Regexp
	couverture string
}

// binairesCouverts : liste fermee, etablie le 2026-11-08 (revue adversariale 4.7).
var binairesCouverts = []binaireCouvert{
	{regexp.MustCompile(`^replay/testdata/fuzz/FuzzDecodeFilmFactsFile/seed_[0-9]+$`),
		"libs/film/replay TestGrainesDeFaitsPortentDesXuidsFictifs (decodage par le codec, plage et registre)"},
	{regexp.MustCompile(`^replay/testdata/inputs_[0-9a-f]{8}\.bin\.gz$`),
		"libs/film/replay TestGoldenInputsPorteDesXuidsFictifs (decodage par le codec, registre)"},
	{regexp.MustCompile(`^replay/testdata/(entites|equipement)_[0-9a-f]{8}\.bin\.gz$`),
		"codec sans champ xuid (filmfacts_encode.go : morts, table des index et des sieges seuls) ; " +
			"mesure du 2026-11-08, 0 des 420 originaux"},
	{regexp.MustCompile(`^replay/testdata/equipement_origines_[0-9a-f]{8}.bin.gz$`),
		"encodeFaitsDeGarde sans champ xuid (slots, rangs, lectures de l equipement porte, projectiles) ; " +
			"inventaire cmd/anonymise-gamertags du 2026-11-09, 0 des 420 originaux"},
	{regexp.MustCompile(`^replay/testdata/medailles_[0-9a-f]{8}\.bin\.gz$`),
		"libs/film/replay TestGoldenMedaillesReecrireIdentites (xuids remplaces par la table fictive) et " +
			"TestGoldensDAssemblagePortentDesXuidsFictifs (les goldens qui publient les medailles sont juges au registre)"},
	{regexp.MustCompile(`^replay/testdata/presences_[0-9a-f]{8}\.bin\.gz$`),
		"libs/film/replay TestGoldenPresencesPorteDesXuidsFictifs (decodage par le codec, chaque xuid au registre fictif)"},
	{regexp.MustCompile(`^replay/testdata/commande_[0-9a-f]{8}\.bin\.gz$`),
		"lectures d unit-control et suppressions de bipede : index de joueur du film, slot et instant, aucun champ xuid " +
			"(golden_commande_test.go) ; codec encodeCommandeDesBipedes"},
	{regexp.MustCompile(`^replay/testdata/horloges_[0-9a-f]{8}\.bin\.gz$`),
		"horloge de manche et comptes a rebours : horodatages, quanta, etat, slot, index de joueur du film et " +
			"secondes, aucun champ xuid (encodeHorloges) ; golden_horloges_test.go " +
			"TestGoldenHorlogesNePorteAucunIdentifiant (domaines bornes, aucune suite de 16 chiffres ASCII)"},
	{regexp.MustCompile(`^replay/testdata/jeu_[0-9a-f]{8}\.bin\.gz$`),
		"messages de jeu et noms de script : index de joueur du film, aucun champ xuid (golden_jeu_test.go) ; " +
			"codec encodeJeu"},
	{regexp.MustCompile(`^replay/testdata/degats_[0-9a-f]{8}\.bin\.gz$`),
		"messages de degat : index de joueur du film et unite blessee, aucun champ xuid (golden_degats_test.go) ; " +
			"codec encodeDegats"},
	{regexp.MustCompile(`^(damageeffects|medalname|reponsesdejeu|internal/variantoption)/data/LICENSE-libfilmshell$|^internal/grammar/testdata/LICENSE-libfilmshell$`),
		"texte de la licence MIT de libfilmshell, livre avec les tables reprises (dont les noms d options de la variante, v1.7.0) : " +
			"aucun identifiant de joueur ; octets identiques a ceux de damageeffects/data/LICENSE-libfilmshell, deja couvert"},
	{regexp.MustCompile(`^replay/testdata/(repliques|gestes|vitalites|collages|apparence|commandes_tenues)_[0-9a-f]{8}\.bin\.gz$`),
		"six canaux figes du complement des entrees (cinq du decodeur v1.7.0, les commandes tenues du v1.8.0) : libs/film/replay TestGoldenCanauxPorteDesXuidsFictifs " +
			"(chaque fichier decompresse et decode par le codec de production : chaque xuid au registre fictif ; aucune suite de " +
			"seize chiffres ASCII dans le fichier decompresse)"},
	{regexp.MustCompile(`^internal/grammar/testdata/fuzz/FuzzFilmRecordReaders/seed_[0-9]+$`),
		"payloads de records de la mini-bobine fictive, sans table d identite ; mesure du 2026-11-08, " +
			"0 des 420 originaux apres decodage des graines"},
	{regexp.MustCompile(`\.bin$`),
		"octets de film : cmd/anonymise-gamertags (xuids en 64 bits aux huit decalages de bit), item 4.0"},
}

// binairesCouvertsApps : la liste fermee des fichiers suivis sous `apps/` que le balayage de texte ne lit pas.
// Etablie le 2026-11-10 (inventaire de l outil sur tout `apps/`, huit decalages de bit).
var binairesCouvertsApps = []binaireCouvert{
	{regexp.MustCompile(`\.(webp|png|wav|woff2|ico)$`),
		"images, sons, polices et icones : aucun identifiant ; inventaire cmd/anonymise-gamertags du 2026-11-10, " +
			"0 occurrence des xuids et des noms d origine"},
	{regexp.MustCompile(`^go-api/internal/api/wire/testdata/film_e2e/[0-9a-f]{8}/chunks/chunk_[0-9]+\.bin$`),
		"chunks de film zlib : xuids reecrits par cmd/anonymise-gamertags (64 bits, huit decalages) ; la table " +
			"des joueurs du film est comparee au fixture.json voisin, texte balaye par TestLesXuidsDesFixturesSontFictifs"},
	{regexp.MustCompile(`^go-api/internal/platform/duckdb/testdata/wal_orphan_fixture/shared_social\.duckdb(\.gz|\.wal)$`),
		"base DuckDB de production capturee, LAISSEE EN L ETAT : ses blocs portent une somme de controle, la " +
			"reecriture des octets la corrompt (mesure du 2026-11-10 : checksum mismatch a la lecture) ; elle porte " +
			"des identifiants reels, que le NOTICE enonce"},
	{regexp.MustCompile(`^go-api/internal/resourcepack/testdata/signed_payload\.bin(\.sig)?$`),
		"charge utile et signature de test de l updater : octets sans identifiant de joueur"},
}

// couvertureDuBinaire rend la ligne de `liste` qui couvre `rel`, ou -1.
func couvertureDuBinaire(rel string, liste []binaireCouvert) int {
	for i, b := range liste {
		if b.motif.MatchString(rel) {
			return i
		}
	}
	return -1
}

// binairesSansCouverture parcourt `racine` et rend les fichiers ni texte (`extensions`, un `.gz` etant jauge
// sur son extension interne) ni couverts par `liste`, et le nombre de fichiers couverts par ligne de la liste.
// `suivis` (chemins relatifs a `racine`, separateurs `/`) limite le balayage aux fichiers que git suit : une
// sortie de build ou un journal local, que git ignore, ne se publie pas ; nil balaye tout le dossier.
func binairesSansCouverture(racine string, extensions map[string]bool, liste []binaireCouvert, suivis map[string]bool) (sans []string, couverts []int, err error) {
	couverts = make([]int, len(liste))
	err = filepath.WalkDir(racine, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if dossiersNonSuivis[d.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		rel, err := filepath.Rel(racine, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		// `.git` a la racine d une brique clonee en worktree (espace de travail local) est un FICHIER de lien, jamais un
		// fichier du depot publie.
		if rel == ".git" {
			return nil
		}
		if suivis != nil && !suivis[rel] {
			return nil
		}
		if i := couvertureDuBinaire(rel, liste); i >= 0 {
			couverts[i]++
			return nil
		}
		if !extensions[extensionDuTexte(p)] {
			sans = append(sans, rel)
		}
		return nil
	})
	sort.Strings(sans)
	return sans, couverts, err
}

// TestLesBinairesDeLaBriqueSontCouverts : aucun fichier de `libs/film` n echappe a la fois au
// balayage de texte et a la liste fermee des binaires couverts.
func TestLesBinairesDeLaBriqueSontCouverts(t *testing.T) {
	sans, couverts, err := binairesSansCouverture(dossierDeLaBrique(t), extensionsTexte, binairesCouverts, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(sans) > 0 {
		t.Errorf("%d fichier(s) ni texte (%s) ni couverts par binairesCouverts : un identifiant reel "+
			"pourrait s y cacher ; ajouter la preuve qui le couvre :\n  %s",
			len(sans), extensionsTexteListe(), strings.Join(sans, "\n  "))
	}
	for i, n := range couverts {
		if n == 0 {
			t.Errorf("binairesCouverts[%d] (%s) ne couvre plus aucun fichier : la retirer", i, binairesCouverts[i].motif)
		}
	}
}

// TestLesBinairesDeAppsSontCouverts : aucun fichier suivi sous `apps/` n echappe a la fois au balayage de
// texte (`.gz` lus decompresses) et a la liste fermee `binairesCouvertsApps`.
func TestLesBinairesDeAppsSontCouverts(t *testing.T) {
	sans, couverts, err := binairesSansCouverture(filepath.Join(racineDuDepot, "apps"), extensionsTexteApps, binairesCouvertsApps, fichiersSuivis(t, "apps"))
	if err != nil {
		t.Fatal(err)
	}
	if len(sans) > 0 {
		t.Errorf("%d fichier(s) ni texte ni couverts par binairesCouvertsApps : un identifiant reel pourrait "+
			"s y cacher ; ajouter la preuve qui le couvre :\n  %s", len(sans), strings.Join(sans, "\n  "))
	}
	for i, n := range couverts {
		if n == 0 {
			t.Errorf("binairesCouvertsApps[%d] (%s) ne couvre plus aucun fichier : la retirer", i, binairesCouvertsApps[i].motif)
		}
	}
}

// TestLaListeDesBinairesVoitUnBinaireNeuf : sur un dossier synthetique, un binaire neuf et un
// fichier sans extension hors liste sont signales, un fichier texte et un film liste ne le sont pas.
func TestLaListeDesBinairesVoitUnBinaireNeuf(t *testing.T) {
	dossier := t.TempDir()
	for _, f := range []string{"a.go", "film/chunk_00.bin", "neuf.dat", "sans_extension", "replay/testdata/fuzz/FuzzDecodeFilmFactsFile/seed_00"} {
		ecrire(t, filepath.Join(dossier, filepath.FromSlash(f)), "x")
	}
	sans, couverts, err := binairesSansCouverture(dossier, extensionsTexte, binairesCouverts, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprint(sans); got != "[neuf.dat sans_extension]" {
		t.Fatalf("attendu [neuf.dat sans_extension], lu %s", got)
	}
	if couverts[0] != 1 || couverts[len(couverts)-1] != 1 {
		t.Fatalf("couverture par ligne inattendue : %v", couverts)
	}
}

// TestLeBalayageDesBinairesIgnoreCeQueGitNeSuitPas : sur un dossier synthetique, un fichier hors de `suivis`
// (sortie de build, journal local) n'est pas signale, un fichier suivi qui n'est ni texte ni couvert l'est, et
// sans liste de fichiers suivis tout le dossier est jauge.
func TestLeBalayageDesBinairesIgnoreCeQueGitNeSuitPas(t *testing.T) {
	dossier := t.TempDir()
	suivis := map[string]bool{"suivi.dat": true, "a.go": true}
	for _, f := range []string{"suivi.dat", "a.go", "local.exe", "go-api/coverage.local.raw"} {
		ecrire(t, filepath.Join(dossier, filepath.FromSlash(f)), "x")
	}
	sans, _, err := binairesSansCouverture(dossier, extensionsTexteApps, binairesCouvertsApps, suivis)
	if err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprint(sans); got != "[suivi.dat]" {
		t.Fatalf("avec la liste des fichiers suivis : attendu [suivi.dat], lu %s", got)
	}
	sans, _, err = binairesSansCouverture(dossier, extensionsTexteApps, binairesCouvertsApps, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprint(sans); got != "[go-api/coverage.local.raw local.exe suivi.dat]" {
		t.Fatalf("sans liste : attendu les trois fichiers hors texte, lu %s", got)
	}
}

// TestFichiersSuivisListeLesFichiersDeGitSeuls : la liste vient de `git ls-files` : un fichier du depot y est,
// le serveur de la coquille de bureau, que `.gitignore` exclut, n'y est pas.
func TestFichiersSuivisListeLesFichiersDeGitSeuls(t *testing.T) {
	suivis := fichiersSuivis(t, "apps")
	if !suivis["go-api/go.mod"] {
		t.Errorf("go-api/go.mod devrait etre suivi (%d fichiers listes)", len(suivis))
	}
	for f := range suivis {
		if strings.HasSuffix(f, ".exe") && strings.HasPrefix(f, "desktop/src-tauri/binaries/") {
			t.Errorf("%s : git ignore ce fichier, il ne devrait pas etre liste", f)
		}
	}
}

func extensionsTexteListe() string {
	var l []string
	for e := range extensionsTexte {
		l = append(l, e)
	}
	sort.Strings(l)
	return strings.Join(l, " ")
}

func ecrire(t *testing.T, chemin, contenu string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(chemin), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(chemin, []byte(contenu), 0o600); err != nil {
		t.Fatal(err)
	}
}
