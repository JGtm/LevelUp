package main

// cmd_replay3d.go — sous-commande `levelup replay3d move` : le dossier des fichiers 3D vu de l'exploitant (plan du
// dossier 3D commun, ADR 0051).
//
// UN GESTE QUE L'UTILISATEUR LANCE LUI-MEME, JAMAIS LE PROGRAMME. Changer le réglage `replay_3d.dossier` ne déplace
// rien ; cette commande déplace le dossier, ou rejoint un dossier existant. Aucun démarrage ni aucune tâche de fond
// ne l'appelle (garde-rail `archlint/no_auto_replay3d_move_test.go`). Scène fermée dans TOUS les serveurs, serveur
// arrêté. Ne jamais la lancer sur un dossier de données que l'on ne veut pas déplacer.
//
// Usage :
//
//	levelup replay3d move --to D:\LevelUp\replay3d      # copie vérifiée vers un dossier absent ou vide, puis réglage, puis retrait de l'origine
//	levelup replay3d move --default                     # ramène le dossier sous <données>/cache/replay3d
//	levelup replay3d move --adopt D:\LevelUp\replay3d   # rejoint un dossier 3D existant sans rien copier (second serveur)
//	levelup replay3d move --to D:\LevelUp\replay3d --resume   # reprend un déplacement interrompu

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"
	"time"

	"levelup/go-api/internal/config"
	"levelup/go-api/internal/domain"
	settings_platform "levelup/go-api/internal/platform/settings"
	"levelup/go-api/internal/replay3dmove"
	"levelup/go-api/internal/scene3d"
	"levelup/go-api/internal/service/replay3d"
)

// subcmdReplay3DMove est la seule sous-commande de `levelup replay3d`.
const subcmdReplay3DMove = "move"

const usageReplay3D = "usage: levelup replay3d move (--to DIR | --default | --adopt DIR) [--resume]"

// runReplay3D route `replay3d <sous-commande>`.
func runReplay3D(cfg *config.AppConfig, args []string) error {
	return runReplay3DTo(cfg, args, os.Stdout)
}

func runReplay3DTo(cfg *config.AppConfig, args []string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New(usageReplay3D)
	}
	if args[0] != subcmdReplay3DMove {
		return fmt.Errorf("sous-commande replay3d inconnue: %q (move)", args[0])
	}
	return replay3DMove(cfg, args[1:], out)
}

type replay3DMoveOptions struct {
	to     string
	toDef  bool
	adopt  string
	resume bool
}

// choix rend la cible demandée et si c'est l'emplacement par défaut ; une erreur quand les drapeaux ne désignent pas
// exactement une cible.
func (o replay3DMoveOptions) choix(defaut string) (cible string, parDefaut bool, err error) {
	nb := 0
	for _, pose := range []bool{strings.TrimSpace(o.to) != "", o.toDef, strings.TrimSpace(o.adopt) != ""} {
		if pose {
			nb++
		}
	}
	switch {
	case nb == 0:
		return "", false, errors.New("replay3d move exige --to DIR, --default ou --adopt DIR")
	case nb > 1:
		return "", false, errors.New("replay3d move: --to, --default et --adopt s'excluent")
	case o.adopt != "" && o.resume:
		return "", false, errors.New("replay3d move: --resume ne s'applique pas à --adopt (rien n'est copié)")
	case o.toDef:
		return defaut, true, nil
	case o.adopt != "":
		return strings.TrimSpace(o.adopt), false, nil
	}
	return strings.TrimSpace(o.to), false, nil
}

func replay3DMove(cfg *config.AppConfig, args []string, out io.Writer) error {
	var o replay3DMoveOptions
	fs := flag.NewFlagSet("replay3d move", flag.ContinueOnError)
	fs.SetOutput(out)
	fs.StringVar(&o.to, "to", "", "nouveau dossier des fichiers 3D (chemin absolu, absent ou vide)")
	fs.BoolVar(&o.toDef, "default", false, "ramener les fichiers 3D à l'emplacement par défaut (<données>/cache/replay3d)")
	fs.StringVar(&o.adopt, "adopt", "", "rejoindre un dossier 3D existant sans rien copier (second serveur) ; ne pose que le réglage")
	fs.BoolVar(&o.resume, "resume", false, "reprendre un déplacement interrompu (reconnu à son marqueur dans la cible ; sinon la cible est contrôlée comme d'habitude)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	pr := cfg.PathResolver()
	cible, parDefaut, err := o.choix(pr.Roots().DefaultReplay3DRoot())
	if err != nil {
		return err
	}
	origine := pr.Replay3DRoot()
	dep := replay3dmove.Dependances{
		Presence:      scene3d.HostPresent,
		LireFormat:    scene3d.ReadFormat,
		DossierEtat:   pr.Replay3DStateDir(),
		RacineDonnees: pr.Roots().Data,
		Anciens:       []string{replay3d.QueueFileName, replay3d.IndexFileName},
		Enregistrer:   func(dossier string) error { return enregistrerDossier3D(cfg, dossier, parDefaut) },
	}
	ctx, stop := contexteDArret()
	defer stop()
	s := &sortie{w: out}
	if o.adopt != "" {
		return replay3DAdopter(ctx, s, origine, cible, dep)
	}
	return replay3DDeplacer(ctx, s, origine, cible, dep, o.resume)
}

// replay3DAdopter pose le réglage sur un dossier 3D existant.
func replay3DAdopter(ctx context.Context, s *sortie, origine, cible string, dep replay3dmove.Dependances) error {
	s.printf("replay3d move --adopt : %s -> %s (aucune scène ouverte sur l'origine, rien n'est copié)\n", origine, cible)
	raison, err := replay3dmove.Adopter(ctx, origine, cible, dep)
	if err != nil {
		slog.ErrorContext(ctx, "replay3d move: adoption refusée", "origine", origine, "cible", cible, "err", err)
		return err
	}
	s.printf("dossier reconnu (%s) ; replay_3d.dossier enregistré (pris en compte au prochain démarrage). "+
		"L'origine %s n'a pas été touchée.\n", raison, origine)
	return s.err
}

// replay3DDeplacer déplace le dossier et dit le bilan.
func replay3DDeplacer(ctx context.Context, s *sortie, origine, cible string, dep replay3dmove.Dependances, reprise bool) error {
	s.printf("replay3d move : %s -> %s (serveur arrêté, aucune scène ouverte)\n", origine, cible)
	debut := time.Now()
	rap, err := replay3dmove.Deplacer(ctx, origine, cible, dep, reprise)
	if err != nil {
		slog.ErrorContext(ctx, "replay3d move: déplacement interrompu", "origine", origine, "cible", cible,
			"copies", rap.Copies, "renommes", rap.Renommes, "err", err)
		return fmt.Errorf("déplacement non terminé (relancer la même commande avec --resume reprend où il s'est arrêté): %w", err)
	}
	s.printf("%d fichiers (%s) en %s : %d renommés par entrée, %d copiés, %d déjà à la cible ; "+
		"replay_3d.dossier enregistré (pris en compte au prochain démarrage)\n",
		rap.Fichiers, formaterOctets(rap.Octets), time.Since(debut).Round(time.Second), rap.Renommes, rap.Copies, rap.Deja)
	if len(rap.Anciens) > 0 {
		s.printf("Laissés à l'origine, non copiés (la file et l'index vivent dans le dossier d'état du serveur) : %s\n",
			strings.Join(rap.Anciens, ", "))
	}
	s.printf("Un autre serveur qui utilisait %s doit rejoindre le nouveau dossier : levelup replay3d move --adopt %s\n", origine, cible)
	return s.err
}

// enregistrerDossier3D pose replay_3d.dossier (vide pour l'emplacement par défaut) par le chemin du PATCH des
// réglages : un écrivain sous le verrou du fichier, la clé appliquée par `Apply`.
func enregistrerDossier3D(cfg *config.AppConfig, dossier string, parDefaut bool) error {
	if parDefaut {
		dossier = ""
	}
	_, err := reglagesCLI(cfg).Update(func(cur *settings_platform.AppSettings) error {
		settings_platform.Apply(cur, &domain.UpdateSettingsRequest{Replay3D: &domain.Replay3DUpdate{Dir: &dossier}})
		return nil
	})
	return err
}
