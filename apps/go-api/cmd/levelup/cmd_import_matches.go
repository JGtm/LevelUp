package main

// cmd_import_matches.go — sous-commande `levelup import-matches`.
//
// Elle fait entrer dans la base PARTAGÉE des matchs NOMMÉS par identifiant, puis archive leur film. Usage
// type : donner à la scène 3D une carte que le poste n'a jamais jouée, à partir d'un match joué par un
// autre joueur. Le registre partagé et le premier morceau du film suffisent à la préparation 3D.
//
// Un match importé n'appartient à personne : il est écrit par la chaîne de la synchronisation (lot INSERT
// seul, ADR 0019/0030) dans la base partagée SEULEMENT. Aucune base de joueur n'est ouverte ni écrite, donc
// aucun match importé n'entre dans l'historique ni les statistiques d'un joueur qui n'y figure pas parmi
// les participants (`sync.ImportMatches`).
//
// La racine de données est celle du processus : `LEVELUP_DATA_DIR` vise l'application de bureau installée,
// sinon `data/` du dépôt. SERVEUR ARRÊTÉ (un seul writer, ADR 0013), y compris pour `--dry-run` qui lit la
// base partagée. Les jetons sont ceux de la synchronisation (magasin multi-joueurs, mise en commun ADR 0038) :
// `--player` nomme le joueur dont le jeton ou la mise en commun sert, comme `--gamertag` d'`archive-films`.
//
// Déjà au registre = sauté et compté (rejouer la commande n'écrit rien). Film absent chez Halo (404/410) =
// compté, la commande continue. Les films d'un match déjà connu mais sans film complet en cache sont
// archivés aussi.
//
// Usage (SERVEUR ARRÊTÉ) :
//
//	levelup import-matches --match ID[,ID...] --dry-run          # ce qui entrerait, aucune requête
//	levelup import-matches --from-file ids.txt --player GAMERTAG # un identifiant par ligne
//	levelup import-matches --match ID --match ID --player GAMERTAG
//	levelup import-matches --bureau --from-file ids.txt --player GAMERTAG   # application de bureau FERMÉE
//
// `--bureau` charge la configuration sous le profil de bureau (config.LoadDesktopTool) : racine de données
// de l'application (`LEVELUP_DATA_DIR`, sinon le dossier LevelUp de `%LOCALAPPDATA%`) et jetons scellés par son coffre.

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"strings"

	"levelup/go-api/internal/config"
	titlePkg "levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/filmarchive"
	"levelup/go-api/internal/migration"
	"levelup/go-api/internal/platform/duckdb"
	go_sync "levelup/go-api/internal/sync"
	"levelup/go-api/internal/sync/knownset"
)

// errImportIncomplet : des matchs n'ont pu entrer ou des films n'ont pu être archivés (hors absence chez Halo).
var errImportIncomplet = errors.New("import incomplet : des matchs ou des films sont en échec")

// listeIdentifiants : valeur répétable de `--match`, chaque occurrence pouvant porter plusieurs identifiants
// séparés par des virgules.
type listeIdentifiants []string

func (l *listeIdentifiants) String() string { return strings.Join(*l, ",") }

func (l *listeIdentifiants) Set(v string) error {
	*l = append(*l, strings.Split(v, ",")...)
	return nil
}

type importOptions struct {
	matchs   listeIdentifiants
	fromFile string
	player   string
	cacheDir string
	dryRun   bool
	bureau   bool
	migrer   bool
}

// chargerConfigBureau charge la configuration du profil de bureau ; variable pour que les tests n'ouvrent pas
// le coffre du système.
var chargerConfigBureau = config.LoadDesktopTool

// configurationDeLImport rend la configuration de la commande : celle du processus, ou, avec --bureau, celle de
// l'application de bureau installée (racine de données et coffre de jetons du bureau).
func configurationDeLImport(cfg *config.AppConfig, bureau bool) (*config.AppConfig, error) {
	if !bureau {
		return cfg, nil
	}
	return chargerConfigBureau()
}

// identifiantsAImporter rassemble `--match` et `--from-file`, en minuscules, sans doublon, dans l'ordre de
// saisie. Un identifiant invalide (`title.IsValidMatchID`) refuse la commande entière, avant tout accès à
// une base ou au réseau. Une ligne vide ou commençant par `#` du fichier est ignorée.
func identifiantsAImporter(matchs []string, fromFile string) ([]string, error) {
	brut := append([]string(nil), matchs...)
	if fromFile != "" {
		contenu, err := os.ReadFile(fromFile)
		if err != nil {
			return nil, fmt.Errorf("--from-file : %w", err)
		}
		brut = append(brut, strings.Split(string(contenu), "\n")...)
	}
	var ids, invalides []string
	vus := map[string]bool{}
	for _, b := range brut {
		id := strings.ToLower(strings.TrimSpace(b))
		if id == "" || strings.HasPrefix(id, "#") {
			continue
		}
		if !titlePkg.IsValidMatchID(id) {
			invalides = append(invalides, b)
			continue
		}
		if !vus[id] {
			vus[id] = true
			ids = append(ids, id)
		}
	}
	if len(invalides) > 0 {
		return nil, fmt.Errorf("identifiant(s) de match invalide(s) : %q", invalides)
	}
	if len(ids) == 0 {
		return nil, fmt.Errorf("aucun match : donner --match ID[,ID...] ou --from-file CHEMIN")
	}
	return ids, nil
}

func runImportMatches(cfg *config.AppConfig, args []string) error {
	fs := flag.NewFlagSet("import-matches", flag.ExitOnError)
	o := importOptions{}
	fs.Var(&o.matchs, "match", "identifiant de match à importer (répétable, ou plusieurs séparés par des virgules)")
	fs.StringVar(&o.fromFile, "from-file", "", "fichier d'identifiants, un par ligne")
	fs.StringVar(&o.player, "player", "", "joueur dont le jeton ou la mise en commun sert (obligatoire hors --dry-run)")
	fs.StringVar(&o.cacheDir, "cache", "", "racine du cache de films (défaut : celle d'archive-films)")
	fs.BoolVar(&o.dryRun, "dry-run", false, "dire ce qui serait importé, sans requête ni écriture")
	fs.BoolVar(&o.bureau, "bureau", false, "opérer sur l'application de bureau installée (profil bureau : sa racine de données et son coffre de jetons) ; l'application doit être fermée")
	fs.BoolVar(&o.migrer, "migrer", false, "monter d'abord le schéma de la base partagée si elle est en retard (copie de sécurité avant) ; sans cette option, une base en retard est refusée")
	if err := fs.Parse(args); err != nil {
		return err
	}
	ids, err := identifiantsAImporter(o.matchs, o.fromFile)
	if err != nil {
		return err
	}
	cfg, err = configurationDeLImport(cfg, o.bureau)
	if err != nil {
		return fmt.Errorf("--bureau : %w", err)
	}
	if o.dryRun && o.migrer {
		return fmt.Errorf("--migrer écrit dans la base : incompatible avec --dry-run")
	}
	if !o.dryRun && o.player == "" {
		return fmt.Errorf("import-matches exige --player hors --dry-run : le joueur dont le jeton ou la mise en commun sert")
	}
	sharedPath := cfg.PathResolver().SharedDBPath(titlePkg.DefaultSlug)
	if _, err := os.Stat(sharedPath); err != nil {
		return fmt.Errorf("base partagée introuvable (%s) : %w", sharedPath, err)
	}
	annoncerContexte(cfg, o)
	if o.dryRun {
		return simulerImport(sharedPath, ids, resoudreCacheFilms(cfg, o.cacheDir))
	}
	if err := assurerSchemaPartage(context.Background(), cfg, sharedPath, o.migrer, duckdb.OpenReadForQuery); err != nil {
		return err
	}
	return importerEtArchiver(cfg, o, ids)
}

// simulerImport dit, sans requête ni écriture, quels matchs entreraient et quels films manquent au cache.
func simulerImport(sharedPath string, ids []string, cacheRoot string) error {
	ctx := context.Background()
	db, release, err := duckdb.OpenReadForQuery(sharedPath)
	if err != nil {
		return erreurOuverture("open shared lecture", sharedPath, err)
	}
	defer release()
	connus, err := knownset.InRegistry(ctx, db, ids)
	if err != nil {
		return err
	}
	preparerEtapesDeMigration()
	if st, serr := migration.InspectSchema(ctx, db, titlePkg.DefaultSlug, migration.TargetShared); serr != nil {
		fmt.Printf("schéma de la base partagée : illisible (%v)\n", serr)
	} else if verr := verifierSchemaPartage(st); verr != nil {
		fmt.Printf("schéma de la base partagée : %v\n", verr)
	} else {
		fmt.Println("schéma de la base partagée : à jour")
	}
	aImporter, sansFilm := 0, 0
	for _, id := range ids {
		etat := "à importer"
		if connus[id] {
			etat = "déjà connu"
		} else {
			aImporter++
		}
		film := "film en cache"
		if !filmDejaEnCache(ctx, cacheRoot, id) {
			film = "film à archiver"
			sansFilm++
		}
		fmt.Printf("  %s  %s, %s\n", id, etat, film)
	}
	fmt.Printf("simulation (aucun match ni film écrit) : %d match(s) à importer, %d déjà connu(s), %d film(s) à archiver (cache %s)\n",
		aImporter, len(ids)-aImporter, sansFilm, cacheRoot)
	return nil
}

// importerEtArchiver importe les matchs puis archive les films de ceux qui sont au registre.
func importerEtArchiver(cfg *config.AppConfig, o importOptions, ids []string) error {
	ctx, stop := contexteDArret()
	defer stop()
	travail := context.WithoutCancel(ctx)

	cacheRoot := resoudreCacheFilms(cfg, o.cacheDir)
	if err := filmarchive.EnsureDirs(cacheRoot); err != nil {
		return err
	}
	client, pool, closePool, err := newPooledClientAndPool(travail, cfg, 0)
	if err != nil {
		return fmt.Errorf("import-matches (%s): %w", o.player, err)
	}
	defer closePool()
	client.WithOwner(o.player)

	engine := go_sync.NewImportEngine(cfg, titlePkg.DefaultSlug, client, pool)
	rep, err := engine.ImportMatches(ctx, ids)
	if err != nil {
		if errors.Is(err, duckdb.ErrBaseTenueEnEcriture) {
			return fmt.Errorf("%w : %w", errServeurLance, err)
		}
		return fmt.Errorf("import-matches: %w", err)
	}

	enRegistre := append(append([]string(nil), rep.Imported...), rep.AlreadyKnown...)
	var manquants []string
	for _, id := range enRegistre {
		if !filmDejaEnCache(ctx, cacheRoot, id) {
			manquants = append(manquants, id)
		}
	}
	films := archiverLesFilms(ctx, travail, client, cacheRoot, manquants)
	return bilanImport(travail, rep, films)
}

// bilanImport journalise et imprime le bilan ; il rend une erreur si des matchs ou des films sont en échec
// (hors absence chez Halo, qui est un résultat, pas une erreur).
func bilanImport(ctx context.Context, rep go_sync.ImportReport, films bilanArchive) error {
	slog.InfoContext(ctx, "import-matches: bilan",
		"importes", len(rep.Imported), "deja_connus", len(rep.AlreadyKnown),
		"introuvables", len(rep.NotFound), "films_archives", films.sauves,
		"films_absents", films.expires, "echecs", len(rep.Failed)+films.erreurs, "a_retenter", len(rep.ARetenter))
	fmt.Printf("import-matches : %d importé(s), %d déjà connu(s), %d introuvable(s) chez Halo\n",
		len(rep.Imported), len(rep.AlreadyKnown), len(rep.NotFound))
	fmt.Printf("  films : %d archivé(s) (%d morceaux), %d absent(s) chez Halo, %d erreur(s)\n",
		films.sauves, films.chunks, films.expires, films.erreurs)
	for _, id := range rep.NotFound {
		fmt.Printf("  introuvable : %s\n", id)
	}
	for _, f := range rep.Failed {
		fmt.Printf("  échec : %s : %v\n", f.MatchID, f.Err)
	}
	for _, f := range rep.ARetenter {
		fmt.Printf("  à retenter (film en échec passager, match non écrit) : %s : %v\n", f.MatchID, f.Err)
	}
	if len(rep.Failed) > 0 || len(rep.ARetenter) > 0 || films.erreurs > 0 {
		return fmt.Errorf("%w : %d match(s) en échec, %d à retenter par une nouvelle passe, %d film(s)",
			errImportIncomplet, len(rep.Failed), len(rep.ARetenter), films.erreurs)
	}
	return nil
}

// annoncerContexte imprime, avant tout travail, la racine de données réellement utilisée et le profil.
func annoncerContexte(cfg *config.AppConfig, o importOptions) {
	profil := "profil par défaut"
	if o.bureau {
		profil = "profil de bureau"
	}
	fmt.Printf("racine de données : %s (%s)\n", cfg.Roots().Data, profil)
	if o.bureau {
		fmt.Println("  --bureau peut créer le fichier du secret de session de cette racine s'il manque.")
	}
}
