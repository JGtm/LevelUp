//go:build scene3d

package scene3d

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"path/filepath"
	"time"

	"levelup/go-api/internal/domain"

	"github.com/llampwall/infinite-theater-3d/theater"
)

// Compiled dit si la scène est compilée dans ce serveur : vrai avec l'étiquette `scene3d`.
const Compiled = true

// Host est l'hôte de la scène, ouvert sur le dossier des fichiers 3D.
type Host struct {
	h        *theater.Host
	presence *presenceHold
}

// Open ouvre l'hôte de la scène sur cfg.DataDir et démarre sa file de constructions. Un seul hôte
// existe par processus : un second [Open] rend [ErrAlreadyOpen] tant que le premier n'est pas fermé.
// La scène tient ses propres verrous de construction entre processus ; l'hôte tient sa présence
// ([HostPresent]) jusqu'à sa fermeture. Le réseau que la scène emprunte est le client de [NewHTTPClient] et les
// jetons du joueur de l'appel de [Host.Register].
func Open(ctx context.Context, cfg Config) (*Host, error) {
	presence, err := takePresence(cfg.DataDir)
	if err != nil {
		return nil, err
	}
	tokens := cfg.Tokens
	tc := theater.Config{
		DataDir:          cfg.DataDir,
		GameRoot:         cfg.GameRoot,
		AllowOrigin:      cfg.AllowOrigin,
		DressesRealArmor: cfg.DressesRealArmor,
		HTTPClient:       NewHTTPClient(cfg.HTTP),
		Credentials: func(ctx context.Context) (theater.Credentials, error) {
			jetons, err := jetonsDuJoueur(ctx, tokens)
			if err != nil {
				return theater.Credentials{}, err
			}
			return theater.Credentials{Spartan: jetons.SpartanToken, Clearance: jetons.ClearanceToken}, nil
		},
	}
	h, err := theater.Open(tc)
	if errors.Is(err, theater.ErrAlreadyOpen) {
		presence.release()
		return nil, ErrAlreadyOpen
	}
	if err != nil {
		presence.release()
		return nil, fmt.Errorf("scene3d: ouverture de l'hôte: %w", err)
	}
	slog.InfoContext(ctx, "scene3d: hôte ouvert", "data_dir", cfg.DataDir, "jeu_present", cfg.GameRoot != "")
	return &Host{h: h, presence: presence}, nil
}

// Handler rend les routes que la page de la scène lit ; l'hôte les monte sous son préfixe, derrière sa
// propre session. Toute autre route répond 404 : la scène n'a ni connexion, ni liste de matchs.
func (h *Host) Handler() http.Handler { return h.h.Handler() }

// PrepareLibraries met en file les bibliothèques communes de la scène (armes, bras, armures,
// peintures) qui ne sont pas déjà construites, et rend aussitôt. Sans jeu, ne fait rien.
func (h *Host) PrepareLibraries() { h.h.PrepareLibraries() }

// PresenceFile rend le nom du fichier de présence de cet hôte, que [OtherHostPresent] ne compte pas.
func (h *Host) PresenceFile() string {
	if h.presence == nil {
		return ""
	}
	return filepath.Base(h.presence.path)
}

// Close arrête la file de constructions, en laissant grace à une construction en cours pour
// s'arrêter, rend la présence de l'hôte, puis permet d'ouvrir un autre hôte. Sans effet sur un hôte nil.
func (h *Host) Close(grace time.Duration) {
	if h == nil {
		return
	}
	h.h.Close(grace)
	h.presence.release()
}

// Register enregistre un match auprès de la scène, avec le jeton du joueur xuid pour ses lectures de l'API
// Halo ([WithPlayer]). m.Chunk0 est le premier morceau du film, décompressé.
func (h *Host) Register(ctx context.Context, xuid string, m domain.Replay3DMatch) error {
	match := theater.Match{ID: m.ID, MapName: m.MapName, ModeName: m.ModeName, Chunk0: m.Chunk0}
	return registerError(avecFiletAuth(WithPlayer(ctx, xuid), estRefusAuth, func(ctx context.Context) error {
		return h.h.Register(ctx, match)
	}))
}

// registerError range le refus d'une carte inconnue (theater.ErrMapUnknown) sous l'erreur de domaine, qui garde
// le message de la scène pour le journal ; tout autre échec passe tel quel.
func registerError(err error) error {
	if errors.Is(err, theater.ErrMapUnknown) {
		return fmt.Errorf("%w: %w", domain.ErrReplay3DMapUnknown, err)
	}
	return err
}

// StartBuild met en file les constructions du match à la qualité et rend l'état aussitôt.
func (h *Host) StartBuild(matchID, quality string) domain.Replay3DBuildStatus {
	return buildStatus(h.h.Prepare(matchID, theater.Quality(quality)))
}

// Status rend l'état des constructions du match à la qualité.
func (h *Host) Status(matchID, quality string) domain.Replay3DBuildStatus {
	return buildStatus(h.h.Status(matchID, theater.Quality(quality)))
}

// Cancel retire de la file ou arrête les constructions du match à la qualité.
func (h *Host) Cancel(matchID, quality string) domain.Replay3DBuildStatus {
	return buildStatus(h.h.Cancel(matchID, theater.Quality(quality)))
}

// LibrariesStatus rend l'état de la première construction des bibliothèques communes.
func (h *Host) LibrariesStatus() domain.Replay3DBuildStatus {
	return buildStatus(h.h.LibrariesStatus())
}

// Usage mesure la place occupée par le dossier des fichiers 3D.
func (h *Host) Usage() (domain.Replay3DUsage, error) {
	u, err := h.h.Usage()
	if err != nil {
		return domain.Replay3DUsage{}, fmt.Errorf("scene3d: mesure du dossier: %w", err)
	}
	out := domain.Replay3DUsage{Libraries: u.Libraries, Other: u.Other}
	for _, m := range u.Maps {
		out.Maps = append(out.Maps, domain.Replay3DMapUsage{
			MapKey: m.MapKey, Bytes: m.Bytes, MapBytes: m.MapBytes, LayerBytes: m.LayerBytes, MatchIDs: m.MatchIDs,
		})
	}
	return out, nil
}

// RemoveMatch retire les fichiers construits d'un match ; sa carte reste.
func (h *Host) RemoveMatch(matchID string) (int64, error) {
	freed, err := h.h.RemoveMatch(matchID)
	return freed, removalError(err)
}

// RemoveMap retire une carte et les calques de ses matchs.
func (h *Host) RemoveMap(mapKey string) (int64, error) {
	freed, err := h.h.RemoveMap(mapKey)
	return freed, removalError(err)
}

func buildStatus(s theater.Status) domain.Replay3DBuildStatus {
	st := domain.Replay3DBuildStatus{State: s.State, Progress: s.Progress, Error: s.Error}
	switch {
	case errors.Is(s.Err, theater.ErrGameNotFound):
		st.Err = domain.ErrReplay3DGameNotFound
	case errors.Is(s.Err, theater.ErrGameDownloading):
		st.Err = domain.ErrReplay3DGameDownloading
	}
	return st
}

// removalError traduit le refus de la scène pendant une construction en erreur de domaine.
func removalError(err error) error {
	if errors.Is(err, theater.ErrBuilding) {
		return domain.ErrReplay3DBuilding
	}
	return err
}

// estRefusAuth dit si l'erreur de la scène est un refus d'authentification d'un appel qui porte les jetons du joueur
// (401 ou 403) : la scène le type par [theater.ErrAuthRejected], son message est inchangé.
func estRefusAuth(err error) bool { return errors.Is(err, theater.ErrAuthRejected) }
