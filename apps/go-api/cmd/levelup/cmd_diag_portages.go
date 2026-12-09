package main

// cmd_diag_portages.go — `levelup diag-portages` : COMPARE, FILM PAR FILM, LES PORTAGES DU SYNC ET
// CEUX DU DOCUMENT DE REJEU.
//
// Pour chaque match nommé, la commande décode le film du cache par la chaîne de la production
// (`killcollector.PortagesPourDiagnostic` : `replay.PortagesAuSync`, placement des vies), lit les
// intervalles `carried` du document rangé, et rend par joueur les totaux, les morceaux présents d'un
// seul côté et leur cause (`internal/diagportages`). Rien n'est écrit : ni base, ni document.
//
// ELLE LIT UNE COPIE DE LA BASE : `--base` (et `--metadata` pour la résolution des cartes) désignent des
// copies de travail, ouvertes en lecture seule. Ne jamais lui donner la base d'un serveur vivant.
// Elle décode des films : elle prend le verrou solo de décodage comme `backfill-killsource`.
//
// Usage :
//
//	levelup diag-portages --base <shared copie> [--metadata <metadata copie>] --rejeux <dossier>
//	    --films <racine du cache> --matchs <id[,id...]> | --fichier <liste> [--seuil-ms 1000] [--title slug]

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"levelup/go-api/internal/config"
	"levelup/go-api/internal/diagportages"
	titlePkg "levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/platform/duckdb"
	"levelup/go-api/internal/replayartifact"
	"levelup/go-api/internal/sync/filmfetch"
	"levelup/go-api/internal/sync/killcollector"

	"github.com/JGtm/halo-infinite-film-decoder/replay"
)

const outilDiagPortages = "diag-portages"

type optionsDiagPortages struct {
	base, metadata, rejeux, films, matchs, fichier, titre string
	seuilMS                                               int64
}

func runDiagPortages(cfg *config.AppConfig, args []string) error {
	var o optionsDiagPortages
	fs := flag.NewFlagSet(outilDiagPortages, flag.ContinueOnError)
	fs.StringVar(&o.base, "base", "", "COPIE de la base partagée (lecture seule)")
	fs.StringVar(&o.metadata, "metadata", "", "COPIE de la base metadata (résolution des cartes) ; absente : cartes sans traduction d'asset")
	fs.StringVar(&o.rejeux, "rejeux", "", "dossier des documents de rejeu ({short8}.json.gz)")
	fs.StringVar(&o.films, "films", "", "racine du cache des films (porte film_chunks/)")
	fs.StringVar(&o.matchs, "matchs", "", "matchs à comparer, séparés par des virgules (préfixe d'au moins 8 caractères)")
	fs.StringVar(&o.fichier, "fichier", "", "fichier listant les matchs, un par ligne")
	fs.StringVar(&o.titre, "title", titlePkg.DefaultSlug, "slug du titre")
	fs.Int64Var(&o.seuilMS, "seuil-ms", 1000, "durée minimale d'un morceau d'un seul côté pour compter comme un écart")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if o.base == "" || o.rejeux == "" || o.films == "" || (o.matchs == "" && o.fichier == "") {
		return errors.New("usage : levelup diag-portages --base <copie> --rejeux <dossier> --films <racine> " +
			"--matchs <id[,id]> | --fichier <liste> [--metadata <copie>] [--seuil-ms N] [--title slug]")
	}
	ctx, arreter := contexteDArret()
	defer arreter()
	relacher, err := prendreLeVerrouDeDecodage(cfg, outilDiagPortages)
	if err != nil {
		return err
	}
	defer relacher()
	return diagnostiquerPortages(ctx, cfg, o)
}

func diagnostiquerPortages(ctx context.Context, cfg *config.AppConfig, o optionsDiagPortages) error {
	// OpenReadOnly : la base est une COPIE de travail, aucun process ne la tient en écriture.
	handle, err := duckdb.OpenReadOnly(o.base)
	if err != nil {
		return fmt.Errorf("ouverture de la copie %s : %w", o.base, err)
	}
	defer handle.Close()
	db := handle.SQLDb()

	brut, err := matchsDemandes(o)
	if err != nil {
		return err
	}
	ids, err := registreBorne(ctx, db, brut)
	if err != nil {
		return err
	}
	cache := filmfetch.NewLocalFilmCache(o.films)
	if cache == nil {
		return fmt.Errorf("cache de films introuvable sous %s", o.films)
	}
	caps, err := capabilitesDuTitre(cfg, o.titre)
	if err != nil {
		return err
	}
	porte := killcollector.NouvellePorteDeLaBase()
	capture, fermer := captureDeLaCopie(ctx, cfg, o, db, porte)
	defer fermer()
	collecteur := collecteurHorsLigne(cache, db, porte, caps, capture)
	for _, id := range ids {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		comparerUnFilm(ctx, collecteur, o, id)
	}
	return nil
}

// matchsDemandes rend la liste brute des matchs (virgules) de `--matchs` et `--fichier`.
func matchsDemandes(o optionsDiagPortages) (string, error) {
	liste := []string{o.matchs}
	if o.fichier != "" {
		raw, err := os.ReadFile(o.fichier) //nolint:gosec // chemin de l'opérateur
		if err != nil {
			return "", fmt.Errorf("liste des matchs : %w", err)
		}
		for _, l := range strings.Split(string(raw), "\n") {
			liste = append(liste, strings.TrimSpace(l))
		}
	}
	return strings.Join(liste, ","), nil
}

// captureDeLaCopie câble la capture des positions (résolution de carte, catalogue de bornes, portée du
// radar) sur la COPIE de metadata, jamais sur celle du serveur : sans `--metadata`, les cartes se
// résolvent sans traduction d'asset (une carte nommée par un UUID brut est alors écartée).
func captureDeLaCopie(
	ctx context.Context, cfg *config.AppConfig, o optionsDiagPortages, db *sql.DB, porte *killcollector.PorteDeLaBase,
) (killcollector.DepsCapture, func()) {
	fermer := func() {}
	var meta *duckdb.DB
	if o.metadata != "" {
		m, err := duckdb.OpenReadOnly(o.metadata)
		if err != nil {
			slog.WarnContext(ctx, "diag-portages : copie de metadata illisible, cartes sans traduction d'asset",
				"path", o.metadata, "err", err)
		} else {
			meta = m
			fermer = func() { _ = m.Close() }
		}
	}
	capture, err := killcollector.CaptureDepuisCatalogue(ctx, cfg.Roots().Resources, o.titre,
		porte.GarderLesCartes(duckdb.NewReplayMapRepo(staticSharedReader{db: db}, meta)))
	if err != nil {
		slog.WarnContext(ctx, "diag-portages : catalogue de bornes illisible, aucune carte ne se résout", "err", err)
		fmt.Printf("%v : aucune carte ne se résout, les films seront mis de côté\n", err)
		return killcollector.DepsCapture{}, fermer
	}
	return capture, fermer
}

// comparerUnFilm joue un film et imprime son rapport ; un film non comparable est dit, jamais tu.
func comparerUnFilm(ctx context.Context, col *killcollector.KillSourceCollector, o optionsDiagPortages, matchID string) {
	court := titlePkg.FilmShortMatchID(matchID)
	diag, issue, err := col.PortagesPourDiagnostic(ctx, matchID)
	if err != nil || issue != killcollector.OutcomeWritten {
		slog.WarnContext(ctx, "diag-portages : film non rejoué", "match_id", court, "issue", string(issue), "err", err)
		fmt.Printf("film %s : non comparé (issue %s, %v)\n", court, issue, err)
		return
	}
	content, err := replayartifact.Read(filepath.Join(o.rejeux, titlePkg.ReplayArtifactFileName(matchID)))
	if err != nil {
		slog.WarnContext(ctx, "diag-portages : document illisible", "match_id", court, "err", err)
		fmt.Printf("film %s : non comparé (document de rejeu : %v)\n", court, err)
		return
	}
	doc, illisibles, err := diagportages.PortagesDuDocument(content.JSON)
	if err != nil {
		slog.WarnContext(ctx, "diag-portages : document inexploitable", "match_id", court, "err", err)
		fmt.Printf("film %s : non comparé (%v)\n", court, err)
		return
	}
	if illisibles > 0 {
		slog.WarnContext(ctx, "diag-portages : portages du document sans xuid lisible", "match_id", court, "nombre", illisibles)
	}
	f := diagportages.Assembler(court, intervallesDuSync(diag.Portages), doc, viesDuPlacement(diag.Vies), o.seuilMS)
	f.Ecrire(os.Stdout)
}

func intervallesDuSync(p map[uint64][]replay.IntervalleDePort) map[uint64][]diagportages.Intervalle {
	out := make(map[uint64][]diagportages.Intervalle, len(p))
	for x, l := range p {
		for _, i := range l {
			out[x] = append(out[x], diagportages.Intervalle{DebutMS: i.DebutMS, FinMS: i.FinMS})
		}
	}
	return out
}

func viesDuPlacement(vies []replay.PlacementVie) map[uint64][]diagportages.Vie {
	out := map[uint64][]diagportages.Vie{}
	for _, v := range vies {
		out[v.XUID] = append(out[v.XUID], diagportages.Vie{
			DebutMS: v.DebutMS, FinMS: v.FinMS, NonSitueMS: v.NonSitueMS, PorteurMS: v.PorteurMS,
		})
	}
	return out
}
