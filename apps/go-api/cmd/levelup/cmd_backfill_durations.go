package main

// cmd_backfill_durations.go — sous-commande `levelup backfill-durations` : la reprise des durées
// écrêtées (ADR 0050). Un match dont la durée du registre est plus courte que le jeu (le dernier temps
// fort, ou la longueur du rejeu, la dépasse) est relu auprès de l'API Halo ; sa durée, son heure de fin et
// le temps de jeu de ses joueurs sont réécrits par le persisteur unique du coup d'envoi.
//
// La liste des matchs touchés et la règle de cohérence sont celles de `kickoff.Repair`. Un match dont la
// durée relue reste plus courte que le jeu n'est PAS écrit.
//
// Usage :
//
//	levelup backfill-durations --liste                          # la liste mesurée, AUCUN appel à l'API
//	levelup backfill-durations --gamertag X --dry-run           # relit l'API, n'écrit rien
//	levelup backfill-durations --gamertag X                     # relit l'API et écrit (SERVEUR ARRÊTÉ)
//	levelup backfill-durations --gamertag X --match ID1,ID2     # ces matchs seulement (identifiants complets)
//
// `--gamertag` désigne le joueur dont les jetons servent à relire l'API (magasin de jetons, ADR 0023, aucune
// re-capture). `--liste` et `--dry-run` ouvrent la base en LECTURE SEULE ; l'application l'ouvre en écriture
// après les migrations : un seul processus écrivain par base. Après l'écriture, la Mainmise des matchs
// corrigés se rejoue (`levelup backfill-lead-share --force --match …`) et les scores d'engagement se recalculent
// (`levelup backfill --all --engagement-scores --force`) : commandes rendues en fin de bilan.

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"levelup/go-api/internal/config"
	titlePkg "levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/games"
	auth_platform "levelup/go-api/internal/platform/auth"
	go_sync "levelup/go-api/internal/sync"
	"levelup/go-api/internal/sync/kickoff"
)

// durationsOptions : les réglages de la commande.
type durationsOptions struct {
	titleSlug  string
	liste      bool
	dryRun     bool
	dbPath     string
	replaysDir string
	gamertag   string
	match      string
	rps        int
}

func runBackfillDurations(cfg *config.AppConfig, args []string) error {
	fs := flag.NewFlagSet("backfill-durations", flag.ExitOnError)
	o := durationsOptions{}
	fs.StringVar(&o.titleSlug, "title", titlePkg.DefaultSlug, "slug du titre")
	fs.BoolVar(&o.liste, "liste", false, "affiche la liste mesuree des matchs touches et s'arrete : aucun appel a l'API, base en lecture seule")
	fs.BoolVar(&o.dryRun, "dry-run", false, "relit l'API et resout, sans rien ecrire (base en lecture seule)")
	fs.StringVar(&o.dbPath, "db", "", "base partagee a traiter (defaut : celle du titre)")
	fs.StringVar(&o.replaysDir, "replays-dir", "", "dossier des artefacts de rejeu (defaut : celui du titre)")
	fs.StringVar(&o.gamertag, "gamertag", "", "joueur dont les jetons servent a relire l'API (obligatoire sauf avec --liste)")
	fs.StringVar(&o.match, "match", "", "seulement ces matchs : identifiants complets separes par des virgules")
	fs.IntVar(&o.rps, "rps", 4, "requetes API par seconde")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if !o.liste && strings.TrimSpace(o.gamertag) == "" {
		return fmt.Errorf("--gamertag est obligatoire (sauf avec --liste)")
	}
	pr := cfg.PathResolver()
	if o.dbPath == "" {
		o.dbPath = pr.SharedDBPath(o.titleSlug)
	}
	if _, err := os.Stat(o.dbPath); err != nil {
		return fmt.Errorf("base partagee introuvable (%s): %w", o.dbPath, err)
	}
	ropts, err := durationsRepairOptions(cfg, pr, o)
	if err != nil {
		return err
	}
	readOnly := o.liste || o.dryRun
	db, fermer, err := ouvrirSharedCoupDEnvoi(o.dbPath, o.titleSlug, readOnly)
	if err != nil {
		return err
	}
	defer fermer()
	tenu := func(context.Context) (*sql.DB, func(), error) { return db, func() {}, nil }
	acc := kickoff.Access{Read: tenu, Write: tenu}
	ctx := context.Background()

	if o.liste {
		suspects, err := kickoff.ListSuspects(ctx, acc, ropts)
		if err != nil {
			return err
		}
		fmt.Print(syntheseDurationsListe(suspects, o))
		return nil
	}
	fetch, err := durationsFetcher(ctx, cfg, pr, o)
	if err != nil {
		return err
	}
	debut := time.Now()
	rep, err := kickoff.Repair(ctx, acc, ropts, fetch)
	fmt.Print(syntheseDurations(rep, o, time.Since(debut).Round(time.Millisecond)))
	return err
}

// durationsRepairOptions : le chemin des rejeux n'existe que pour un titre qui déclare le rejeu.
func durationsRepairOptions(cfg *config.AppConfig, pr *titlePkg.PathResolver, o durationsOptions) (kickoff.RepairOptions, error) {
	ropts := kickoff.RepairOptions{TitleSlug: o.titleSlug, DryRun: o.dryRun, Suivi: joueursSuivis(cfg, o.titleSlug)}
	for _, id := range strings.Split(o.match, ",") {
		if id = strings.TrimSpace(id); id != "" {
			ropts.MatchIDs = append(ropts.MatchIDs, id)
		}
	}
	caps, err := capabilitesDuTitre(cfg, o.titleSlug)
	if err != nil {
		return ropts, err
	}
	if !caps.Has(games.CapFilmReplayArtifact) {
		return ropts, nil
	}
	dir := o.replaysDir
	if dir == "" {
		dir = pr.ReplayArtifactsDir(o.titleSlug)
	}
	ropts.ArtifactPath = func(matchID string) string {
		return filepath.Join(dir, titlePkg.ReplayArtifactFileName(matchID))
	}
	return ropts, nil
}

// durationsFetcher construit la relecture de l'API : jetons du joueur par le magasin (ADR 0023), puis un
// client à débit borné. Aucune re-capture : un jeton mort se diagnostique.
func durationsFetcher(ctx context.Context, cfg *config.AppConfig, pr *titlePkg.PathResolver, o durationsOptions) (kickoff.FetchFunc, error) {
	player, err := loadPlayerSummary(cfg, o.gamertag)
	if err != nil {
		return nil, err
	}
	store := auth_platform.NewMultiUserTokenStore(pr.WatcherTokensDir())
	exch, err := auth_platform.RefreshHaloTokensViaStoreFirst(ctx, store, auth_platform.NewSISUProvider(), player.XUID, player.Gamertag)
	if err != nil || exch == nil || exch.Tokens == nil {
		return nil, fmt.Errorf("auth %s : %w (diagnostiquer, ne pas re-capturer)", o.gamertag, err)
	}
	client := go_sync.NewHaloAPIClient(exch.Tokens.SpartanToken, exch.Tokens.ClearanceToken, o.rps)
	return func(ctx context.Context, matchID string) (kickoff.Reread, error) {
		payload, err := client.GetMatchStats(ctx, matchID)
		if err != nil {
			return kickoff.Reread{}, err
		}
		return rereadFromPayload(payload)
	}, nil
}

// rereadFromPayload lit d'un payload `GetMatchStats` ce que la reprise range : la durée et l'heure de fin du
// match, le temps de jeu de chaque joueur. Les mêmes extracteurs que la synchronisation.
func rereadFromPayload(payload map[string]any) (kickoff.Reread, error) {
	reg, err := go_sync.ExtractRegistry(payload, "")
	if err != nil {
		return kickoff.Reread{}, err
	}
	r := kickoff.Reread{DurationSeconds: reg.DurationSeconds, EndTime: reg.EndTime, TimePlayed: map[string]int{}}
	for _, p := range go_sync.ExtractParticipants(payload) {
		if p.TimePlayedSeconds != nil {
			r.TimePlayed[p.XUID] = *p.TimePlayedSeconds
		}
	}
	return r, nil
}

// syntheseDurationsListe met la liste mesurée en texte.
func syntheseDurationsListe(s []kickoff.Suspect, o durationsOptions) string {
	out := fmt.Sprintf("=== Durees ecretees — %s — LISTE (aucun appel a l'API) — %s ===\n", o.titleSlug, o.dbPath)
	out += fmt.Sprintf("criteres : dernier temps fort > duree + %d s ; longueur du rejeu > duree + %d s (union)\n",
		kickoff.EventMarginSeconds, kickoff.FilmMarginSeconds)
	for _, m := range s {
		out += fmt.Sprintf("  %s  duree rangee %4d s  dernier temps fort %s  rejeu %s  [%s]\n",
			m.MatchID, m.DurationSeconds, mesure(m.LastEventSeconds), mesure(m.FilmSeconds), criteres(m))
	}
	out += fmt.Sprintf("%d match(s)\n", len(s))
	return out
}

func mesure(v *float64) string {
	if v == nil {
		return "     -"
	}
	return fmt.Sprintf("%5.0f s", *v)
}

func criteres(m kickoff.Suspect) string {
	switch {
	case m.ByEvent && m.ByFilm:
		return "temps fort + rejeu"
	case m.ByEvent:
		return "temps fort"
	case m.ByFilm:
		return "rejeu"
	}
	return "demande"
}

// syntheseDurations met le bilan en texte, avec les commandes qui suivent.
func syntheseDurations(r kickoff.RepairReport, o durationsOptions, duree time.Duration) string {
	mode := "APPLICATION"
	if o.dryRun {
		mode = "SIMULATION (rien d'ecrit)"
	}
	out := fmt.Sprintf("=== Durees ecretees — %s — %s — %s ===\n", o.titleSlug, mode, o.dbPath)
	var corriges []string
	for _, l := range r.Lines {
		apres := "-"
		if l.DurationAfter != nil {
			apres = fmt.Sprintf("%d s", *l.DurationAfter)
		}
		out += fmt.Sprintf("  %s  duree %4d s -> %-7s  joueurs dont le temps de jeu change : %2d  %s\n",
			l.MatchID, l.DurationSeconds, apres, l.PlayersChanged, l.Issue)
		if l.Issue == kickoff.IssueWritten || l.Issue == kickoff.IssueWouldWrite {
			corriges = append(corriges, l.MatchID)
		}
	}
	out += fmt.Sprintf("ecrits : %d   a ecrire : %d   deja justes : %d   incoherents : %d   API en echec : %d   API sans duree : %d   echecs d'ecriture : %d   duree : %s\n",
		r.Written, r.Count(kickoff.IssueWouldWrite), r.Count(kickoff.IssueUnchanged), r.Count(kickoff.IssueIncoherent),
		r.Count(kickoff.IssueFetchFailed), r.Count(kickoff.IssueAPINoDuration), r.Count(kickoff.IssueWriteFailed), duree)
	if len(corriges) > 0 && !o.dryRun {
		out += "suite : levelup backfill-lead-share --force --match " + strings.Join(corriges, ",") + "\n"
		// La fenêtre d'engagement se borne sur la durée du match (sqlfrag.SQLMatchEndMs) : elle a changé avec elle.
		out += "suite : levelup backfill --all --engagement-scores --force   (recalcule les scores d'engagement des joueurs " +
			"suivis ; ceux des matchs réparés ont une fenêtre nouvelle)\n"
	}
	return out
}
