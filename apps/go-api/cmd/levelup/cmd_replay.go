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
//	levelup replay prune            # simulation : liste les anciennes empreintes et la place rendue
//	levelup replay prune --apply    # supprime les anciennes empreintes

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"levelup/go-api/internal/config"
	"levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/replayshare"
)

const subcmdReplayPrune = "prune"

const usageReplay = "usage: levelup replay prune [--apply]"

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
	var apply bool
	fs := flag.NewFlagSet("replay prune", flag.ContinueOnError)
	fs.SetOutput(out)
	fs.BoolVar(&apply, "apply", false, "supprime reellement les anciennes empreintes (defaut : simulation, rien n'est supprime)")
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
	s.printf("replay prune : dossier %s, empreinte courante %s — %s\n", root, current, mode)
	var total int64
	for _, e := range entries {
		total += e.Bytes
		s.printf("  %s/%s : %d fichiers, %s\n", e.Title, e.Fingerprint, e.Files, formaterOctets(e.Bytes))
	}
	if len(entries) == 0 {
		s.printf("aucune ancienne empreinte.\n")
		return s.err
	}
	if !apply {
		s.printf("%d dossiers partiraient, %s rendus.\n", len(entries), formaterOctets(total))
		return s.err
	}
	done, err := replayshare.Remove(ctx, root, current, entries)
	s.printf("%d dossiers supprimes sur %d, %s rendus au plus.\n", done, len(entries), formaterOctets(total))
	if err != nil {
		return err
	}
	return s.err
}
