package main

// LE GARDE-RAIL DE LICENCE — le serveur HÉBERGÉ (build sans l'étiquette `scene3d`) ne doit JAMAIS
// linker `libs/gamefiles/ooz`.
//
// `libs/gamefiles/ooz` vendorise un décodeur Oodle clean-room dérivé de powzix/ooz, **GPLv3**
// (cf. libs/gamefiles/ooz/NOTICE.md). Il sert à l'outillage HORS LIGNE (extraction de géométrie de
// cartes, production d'assets : cmd/mapstruct-build, cmd/mapfond-build, cmd/mapquant-build) et au
// serveur de BUREAU compilé avec l'étiquette `scene3d`, par `internal/scene3d` seul (ADR 0051 :
// LevelUp est AGPL-3.0, que la GPLv3 §13 permet de combiner). Le serveur hébergé LIT les assets figés,
// il ne les fabrique pas — la géométrie extraite est une DONNÉE, pas du code.
//
// Deux parcours, une règle chacun : sans l'étiquette, aucun paquet interdit n'est atteint
// (`TestServeurNeLinkePasDeCodeGPL`) ; avec elle, `ooz` n'est atteint que par `internal/scene3d`
// (`TestLeServeurDeBureauAtteintOozParLaSceneSeulement`). Un fichier se compte selon sa contrainte
// `//go:build` : seule `scene3d` varie d'un parcours à l'autre, toute autre étiquette est comptée vraie.
//
// POURQUOI UN TEST ET PAS UNE NOTE. La contrainte est invisible à la compilation : il suffit
// d'un `import` ajouté trois paquets plus bas pour que le binaire distribué devienne dérivé
// d'une œuvre GPLv3, sans qu'aucun outil ne le signale. Une note dans un NOTICE ne garde rien.
//
// La vérification est PUREMENT SOURCE (pas d'appel à `go list`) : elle parcourt le graphe des
// imports du module `levelup/go-api` ET de TOUS les modules de `libs/` (ADR 0041) depuis cmd/server.
// Sans cela, le déplacement de `ooz` hors de `internal/` aurait rendu le garde-rail aveugle : un
// import hors du module n'est pas suivi, et `TestLeParcoursFranchitLeModuleGamefiles` l'empêche.
// La chaîne `himap -> himodule -> ooz` passe, elle, par DEUX modules de `libs/` :
// `TestLaChaineDeHimapAtteintOoz` prouve que le parcours la voit, le jour où le serveur importerait
// `himap`. Le garde-rail tourne donc partout, sans toolchain ni cgo.
//
// MUTATION JOUÉE (2026-08-10) : déclarer interdit `internal/domain/title`, que le serveur
// utilise réellement, fait rougir le test avec la chaîne `cmd/server -> internal/domain/title`.
// Mesure au vert : voir le journal du test (paquets atteints depuis cmd/server, aucun interdit).

import (
	"fmt"
	"go/ast"
	"go/build/constraint"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"levelup/go-api/internal/briques"
)

// modulePath est le chemin du module Go de l'API. Le chemin d'import d'une brique et son dossier
// viennent du résolveur des briques (`internal/briques`), jamais d'un préfixe écrit ici.
const modulePath = "levelup/go-api"

// moduleDeBrique rend le chemin du module d'une brique de la table du résolveur.
func moduleDeBrique(nom string) string {
	m, ok := briques.Module(nom)
	if !ok {
		panic("brique inconnue : " + nom)
	}
	return m
}

var gamefilesModule = moduleDeBrique("gamefiles")

// paquetsInterdits : les paquets dont la licence contamine le binaire distribué.
var paquetsInterdits = map[string]string{
	gamefilesModule + "/ooz": "GPLv3 (powzix/ooz, cf. libs/gamefiles/ooz/NOTICE.md)",
}

const departServeur = modulePath + "/cmd/server"

func TestServeurNeLinkePasDeCodeGPL(t *testing.T) {
	racine, err := racineModule()
	if err != nil {
		t.Fatal(err)
	}
	chaines, err := chainesDepuis(racine, departServeur)
	if err != nil {
		t.Fatal(err)
	}
	for p, chaine := range chaines {
		if raison, interdit := paquetsInterdits[p]; interdit {
			t.Fatalf("cmd/server dépend de %s — %s\nchaîne : %s", p, raison, chaine)
		}
	}
	t.Logf("%d paquets internes atteints depuis cmd/server, aucun paquet interdit", len(chaines))
}

// chainesDepuis rend, pour chaque paquet atteignable depuis `depart` par les imports (modules
// `levelup/go-api` et `libs/*`, tests exclus), la chaîne d'imports qui y mène. Un seul parcours en
// largeur pour le garde-rail et pour ses témoins.
func chainesDepuis(racineModule, depart string) (map[string]string, error) {
	return chainesDepuisAvec(racineModule, depart, false, "")
}

// chainesDepuisAvec est [chainesDepuis] pour un build précis : avec scene = vrai, les fichiers étiquetés
// `scene3d` comptent et ceux étiquetés `!scene3d` non (le build de bureau) ; sinon l'inverse (le build
// hébergé). Un paquet `borne` est atteint mais ses imports ne sont pas suivis.
func chainesDepuisAvec(racineModule, depart string, scene bool, borne string) (map[string]string, error) {
	chaines := map[string]string{depart: strings.TrimPrefix(depart, modulePath+"/")}
	file := []string{depart}
	for len(file) > 0 {
		p := file[0]
		file = file[1:]
		if p == borne {
			continue
		}
		imports, err := importsDuPaquet(racineModule, p, scene)
		if err != nil {
			return nil, fmt.Errorf("%s : %w", p, err)
		}
		for _, imp := range imports {
			if _, vu := chaines[imp]; vu {
				continue
			}
			chaines[imp] = chaines[p] + " -> " + strings.TrimPrefix(imp, modulePath+"/")
			file = append(file, imp)
		}
	}
	return chaines, nil
}

// TestGardeRailDeLicenceDetecteUneViolation joue la MUTATION du garde-rail ci-dessus : si l'on
// déclare interdit un paquet que le serveur utilise réellement, la recherche doit le trouver.
//
// Sans ce témoin, un parcours qui n'explorerait rien (mauvaise racine, extraction d'imports
// cassée) passerait au vert en ne trouvant jamais rien — le piège le plus cher de ce chantier.
func TestGardeRailDeLicenceDetecteUneViolation(t *testing.T) {
	racine, err := racineModule()
	if err != nil {
		t.Fatal(err)
	}
	// `internal/domain/title` est atteint par le serveur (PathResolver, registre des titres).
	cible := modulePath + "/internal/domain/title"
	chaines, err := chainesDepuis(racine, departServeur)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := chaines[cible]; !ok {
		t.Fatalf("le parcours n'atteint pas %s : il n'explore pas le graphe, et son verdict ne vaut rien", cible)
	}
}

// dossierDuPaquet rend le dossier d'un paquet des modules suivis : `levelup/go-api/…` sous la
// racine du module, `…/libs/<brique>/…` dans le dossier que le résolveur des briques tire de l'outil Go
// pour la brique (espace de travail ou cache de modules).
func dossierDuPaquet(racineModule, paquet string) (string, error) {
	if rel, ok := briques.GardeRailDeImport(paquet); ok {
		dir, _, err := briques.SurDisque(rel)
		return dir, err
	}
	return filepath.Join(racineModule, filepath.FromSlash(strings.TrimPrefix(paquet, modulePath+"/"))), nil
}

// estSuivi dit si un import vise un paquet d'un des modules dont on parcourt le graphe : le module
// de l'application ou une brique de `libs/`.
func estSuivi(chemin string) bool {
	return strings.HasPrefix(chemin, modulePath+"/") || briques.EstImportDeBrique(chemin)
}

// importsDuPaquet rend les imports d'un paquet qui visent l'un des modules suivis, tests exclus
// (un test n'est pas linké dans le binaire distribué).
func importsDuPaquet(racineModule, paquet string, scene bool) ([]string, error) {
	dir, err := dossierDuPaquet(racineModule, paquet)
	if err != nil {
		return nil, err
	}
	entrees, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	fset := token.NewFileSet()
	vus := map[string]bool{}
	var out []string
	for _, e := range entrees {
		nom := e.Name()
		if e.IsDir() || !strings.HasSuffix(nom, ".go") || strings.HasSuffix(nom, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, filepath.Join(dir, nom), nil, parser.ImportsOnly|parser.ParseComments)
		if err != nil {
			return nil, err
		}
		if exclutSelonEtiquette(f, scene) {
			continue
		}
		for _, imp := range f.Imports {
			chemin, err := strconv.Unquote(imp.Path.Value)
			if err != nil || !estSuivi(chemin) || vus[chemin] {
				continue
			}
			vus[chemin] = true
			out = append(out, chemin)
		}
	}
	return out, nil
}

// racineModule remonte jusqu'au dossier qui porte go.mod.
func racineModule() (string, error) {
	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for d := wd; ; {
		if _, err := os.Stat(filepath.Join(d, "go.mod")); err == nil {
			return d, nil
		}
		parent := filepath.Dir(d)
		if parent == d {
			return "", os.ErrNotExist
		}
		d = parent
	}
}

// TestLeParcoursFranchitLeModuleGamefiles : le parcours entre bien dans le module `libs/gamefiles`.
// Le serveur importe `mapvar` (via le décodeur de film) : si le parcours ne suit plus les imports
// vers ce module, `ooz` n'est plus jamais atteint ni cherché, et le garde-rail ci-dessus passerait
// au vert en ne regardant rien — le même piège que la mutation sur `internal/domain/title`.
func TestLeParcoursFranchitLeModuleGamefiles(t *testing.T) {
	racine, err := racineModule()
	if err != nil {
		t.Fatal(err)
	}
	cible := gamefilesModule + "/mapvar"
	chaines, err := chainesDepuis(racine, departServeur)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := chaines[cible]; !ok {
		t.Fatalf("le parcours n'atteint pas %s : il ne franchit pas la frontière du module gamefiles", cible)
	}
}

// TestLaChaineDeHimapAtteintOoz : la chaîne GPL de la brique `himap` (`himap -> himodule -> ooz`,
// deux modules de `libs/`) est visible du parcours. Le serveur n'importe pas `himap` aujourd'hui ;
// le jour où un de ses paquets l'importe, `TestServeurNeLinkePasDeCodeGPL` ne rougit QUE si le
// parcours suit un import de `libs/himap` puis de `libs/gamefiles`. Ce témoin le prouve en
// partant de `himap` lui-même, sans qu'il faille muter le serveur.
func TestLaChaineDeHimapAtteintOoz(t *testing.T) {
	racine, err := racineModule()
	if err != nil {
		t.Fatal(err)
	}
	chaines, err := chainesDepuis(racine, moduleDeBrique("himap")+"/himap")
	if err != nil {
		t.Fatal(err)
	}
	ooz := gamefilesModule + "/ooz"
	chaine, ok := chaines[ooz]
	if !ok {
		t.Fatalf("depuis libs/himap/himap, le parcours n'atteint pas %s : un serveur qui importerait himap "+
			"linkerait du GPLv3 sans que le garde-rail le voie", ooz)
	}
	if _, interdit := paquetsInterdits[ooz]; !interdit {
		t.Fatalf("%s atteint par %s mais absent de paquetsInterdits", ooz, chaine)
	}
}

// etiquetteBureau est l'étiquette de build du serveur de l'application de bureau (scène 3D, ADR 0051).
const etiquetteBureau = "scene3d"

// exclutSelonEtiquette dit si le fichier est hors du build où l'étiquette `scene3d` vaut `scene` : sa
// contrainte `//go:build` est alors fausse. Toute autre étiquette est comptée vraie, pour ne jamais
// exclure un fichier que le serveur compilerait.
func exclutSelonEtiquette(f *ast.File, scene bool) bool {
	for _, groupe := range f.Comments {
		if groupe.End() >= f.Package {
			break
		}
		for _, c := range groupe.List {
			if !constraint.IsGoBuild(c.Text) {
				continue
			}
			expr, err := constraint.Parse(c.Text)
			if err != nil {
				return false
			}
			return !expr.Eval(func(tag string) bool { return tag != etiquetteBureau || scene })
		}
	}
	return false
}

// TestLeParcoursSuitLEtiquetteScene : le parcours choisit les fichiers d'un build par l'étiquette `scene3d`
// (hébergé : sans ; bureau : avec), toute autre étiquette restant comptée vraie.
func TestLeParcoursSuitLEtiquetteScene(t *testing.T) {
	cas := []struct {
		contrainte             string
		exclusSans, exclusAvec bool
	}{
		{"//go:build scene3d", true, false},
		{"//go:build scene3d && windows", true, false},
		{"//go:build !scene3d", false, true},
		{"//go:build windows", false, false},
		{"//go:build gamefiles", false, false},
		{"", false, false},
	}
	for _, c := range cas {
		src := c.contrainte + "\n\npackage p\n"
		f, err := parser.ParseFile(token.NewFileSet(), "x.go", src, parser.ImportsOnly|parser.ParseComments)
		if err != nil {
			t.Fatal(err)
		}
		if got := exclutSelonEtiquette(f, false); got != c.exclusSans {
			t.Errorf("%q sans étiquette : exclu = %v, attendu %v", c.contrainte, got, c.exclusSans)
		}
		if got := exclutSelonEtiquette(f, true); got != c.exclusAvec {
			t.Errorf("%q avec étiquette : exclu = %v, attendu %v", c.contrainte, got, c.exclusAvec)
		}
	}
}

// TestLeServeurHebergeNeVoitPasHimap : sans l'étiquette, le serveur n'atteint pas `himap` (ni donc `ooz`) ;
// le paquet de la scène, lui, est atteint, ce qui prouve que l'exclusion des fichiers étiquetés ne masque
// pas un parcours qui n'explorerait rien.
func TestLeServeurHebergeNeVoitPasHimap(t *testing.T) {
	racine, err := racineModule()
	if err != nil {
		t.Fatal(err)
	}
	chaines, err := chainesDepuis(racine, departServeur)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := chaines[paquetScene]; !ok {
		t.Fatalf("le parcours n'atteint pas %s : le test ne prouve rien", paquetScene)
	}
	himap := moduleDeBrique("himap") + "/himap"
	if c, ok := chaines[himap]; ok {
		t.Errorf("le serveur hébergé atteint %s : %s", himap, c)
	}
}

// paquetScene est le seul paquet de LevelUp par lequel le serveur de bureau atteint `ooz`.
const paquetScene = modulePath + "/internal/scene3d"

// TestLeServeurDeBureauAtteintOozParLaSceneSeulement : avec l'étiquette `scene3d`, le serveur de bureau
// peut lier `ooz` (GPLv3, LevelUp étant AGPL-3.0), mais seulement par `internal/scene3d`, qui porte la
// scène et la lecture de l'installation du jeu. Le parcours ne suit pas les imports de ce paquet : si un
// autre paquet du serveur atteint `ooz`, il est trouvé ; le paquet de la scène, lui, doit atteindre `himap`
// (donc `ooz`), sinon l'exception n'existe plus et le test se retire avec elle.
func TestLeServeurDeBureauAtteintOozParLaSceneSeulement(t *testing.T) {
	racine, err := racineModule()
	if err != nil {
		t.Fatal(err)
	}
	ooz := gamefilesModule + "/ooz"
	chaines, err := chainesDepuisAvec(racine, departServeur, true, paquetScene)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := chaines[paquetScene]; !ok {
		t.Fatalf("le parcours du build de bureau n'atteint pas %s : le test ne prouve rien", paquetScene)
	}
	if c, ok := chaines[ooz]; ok {
		t.Errorf("le serveur de bureau atteint %s hors de %s : %s", ooz, paquetScene, c)
	}
	depuisScene, err := chainesDepuisAvec(racine, paquetScene, true, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := depuisScene[ooz]; !ok {
		t.Errorf("%s n'atteint plus %s : retirer cette exception et ce test", paquetScene, ooz)
	}
}
