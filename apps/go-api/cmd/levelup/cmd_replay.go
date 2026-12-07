package main

// cmd_replay.go : `levelup replay prune`, le nettoyage du dossier partage des rejeux 2D
// (reglage `replay_artifacts_dir`). Les rejeux s'y rangent par titre puis par empreinte des
// couches du decodeur ; une montee du decodeur laisse l'ancien dossier d'empreinte en place.
//
// GESTE DE L'UTILISATEUR, JAMAIS DU PROGRAMME : simulation par defaut (liste ce qui partirait et la place
// rendue), suppression seulement avec --apply, jamais l'empreinte courante (garde-rail
// `archlint/no_auto_replay_prune_test.go`). Un serveur resté sur une ancienne version regenere ses
// rejeux dans un dossier d'empreinte neuf : ne supprimer que les versions que plus aucun serveur n'utilise.
//
// Usage :
//
//	levelup replay prune                          # simulation : liste les autres empreintes (date, fichiers) et la place rendue
//	levelup replay prune --apply                  # supprime les empreintes plus anciennes que celle de ce serveur
//	levelup replay prune --apply --include-newer  # supprime aussi les plus recentes (un autre serveur les utilise peut-etre)

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"levelup/go-api/internal/config"
	"levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/replayshare"
)

const subcmdReplayPrune = "prune"

const usageReplay = "usage: levelup replay prune [--apply [--include-newer]]"

// runReplay route `replay <sous-commande>`.
func runReplay(cfg *config.AppConfig, args []string) error {
	return runReplayTo(cfg, args, os.Stdout)
}

func runReplayTo(cfg *config.AppConfig, args []string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New(usageReplay)
	}
	if args[0] != subcmdReplayPrune {
		return fmt.Errorf("sous-commande replay inconnue: %q (prune)", args[0])
	}
	return replayPrune(context.Background(), cfg.PathResolver(), args[1:], out)
}

func replayPrune(ctx context.Context, pr *title.PathResolver, args []string, out io.Writer) error {
	var apply, includeNewer bool
	fs := flag.NewFlagSet("replay prune", flag.ContinueOnError)
	fs.SetOutput(out)
	fs.BoolVar(&apply, "apply", false, "supprime reellement les empreintes listees (defaut : simulation, rien n'est supprime)")
	fs.BoolVar(&includeNewer, "include-newer", false,
		"avec --apply, supprime aussi les empreintes ecrites plus recemment que celle de ce serveur (un autre serveur les utilise peut-etre)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	root := pr.ReplayArtifactsSharedRoot()
	s := &sortie{w: out}
	if root == "" {
		s.printf("replay prune : aucun dossier partage (replay_artifacts_dir est vide), rien a nettoyer.\n")
		return s.err
	}
	current := pr.ReplayLayersDir()
	entries, err := replayshare.Scan(ctx, root, current)
	if err != nil {
		return err
	}
	mode := "simulation (rien n'est supprime ; --apply supprime)"
	if apply {
		mode = "suppression"
	}
	s.printf("replay prune : dossier %s, empreinte de ce serveur %s — %s\n", root, current, mode)
	s.printf("empreintes autres que celle de ce serveur, de la plus ancienne a la plus recente :\n")
	var total, protected int64
	nProtected := 0
	for _, e := range entries {
		note := ""
		if e.Newer {
			note = "  PLUS RECENTE que celle de ce serveur : un autre serveur l'utilise peut-etre"
			if !includeNewer {
				protected += e.Bytes
				nProtected++
			}
		}
		total += e.Bytes
		s.printf("  %s/%s : derniere ecriture %s, %d fichiers, %s%s\n", e.Title, e.Fingerprint,
			formaterDate(e.Latest), e.Files, formaterOctets(e.Bytes), note)
	}
	if len(entries) == 0 {
		s.printf("aucune autre empreinte.\n")
		return s.err
	}
	if !apply {
		s.printf("%d dossiers partiraient, %s rendus ; les empreintes plus recentes sont gardees sauf --include-newer.\n",
			len(entries)-nProtected, formaterOctets(total-protected))
		return s.err
	}
	done, kept, err := replayshare.Remove(ctx, root, current, entries, includeNewer)
	s.printf("%d dossiers supprimes, %d plus recents gardes (--include-newer les supprime), %s rendus au plus.\n",
		done, kept, formaterOctets(total-protected))
	if err != nil {
		return err
	}
	return s.err
}

// formaterDate ecrit une date de derniere ecriture, "-" quand le dossier est vide.
func formaterDate(t time.Time) string {
	if t.IsZero() {
		return "-"
	}
	return t.Local().Format("2006-01-02 15:04")
}
