package replay3d

// folder.go — ce que le service fait pour qu'un dossier des fichiers 3D se partage entre deux serveurs (l'application
// installée et `make desktop-dev`) : la file et l'index vivent dans un dossier d'état propre à chaque serveur, et un
// serveur dont le format des fichiers est plus ancien que celui du dossier ne l'ouvre pas.
//
// Dossier d'état. La file de préparation porte les jetons (xuid) du serveur qui l'a reçue et l'index ses matchs : un
// second serveur qui les reprendrait construirait les demandes du premier. Ils se rangent sous la racine de données
// du serveur (`title.Roots.Replay3DStateDir`) ; un ancien emplacement, à la racine du dossier des fichiers 3D, est
// adopté UNE fois, par le premier serveur qui ouvre le dossier quand aucun autre hôte n'y est présent.
//
// Garde de format. Le dossier porte un tampon du format le plus récent qu'un serveur y ait posé. Un serveur dont le
// format est plus ancien ouvre la scène sur son dossier par défaut, le dit dans le journal et dans l'état d'ensemble ;
// à format égal ou plus récent, il ouvre le dossier choisi et porte le tampon à son format.

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/platform/atomicfile"
	"levelup/go-api/internal/platform/readbudget"
	"levelup/go-api/internal/port"
)

// FolderConfig est ce que le service demande au serveur pour partager le dossier des fichiers 3D. Chaque champ vide
// désarme la partie qu'il sert (dit à chaque champ).
type FolderConfig struct {
	// StateDir rend le dossier d'état de ce serveur (file et index). Nil : ni file ni index ne se rangent sur disque,
	// la reprise après arrêt est désarmée.
	StateDir func() string
	// DefaultDir rend le dossier par défaut des fichiers 3D, privé à ce serveur : celui d'avant tout dossier choisi.
	// Nil : la garde de format n'a nulle part où se replier, elle est désarmée.
	DefaultDir func() string
	// Presence dit si un autre hôte est ouvert sur un dossier. Nil : l'ancienne file n'est jamais adoptée.
	Presence port.Scene3DPresence
	// PeerPresence dit si un hôte AUTRE que celui de ce serveur est ouvert sur le dossier (ce serveur compte sa propre
	// présence). Elle décide de la fenêtre de protection des cartes ouvertes, qui ne vaut que face à un autre serveur.
	// Nil : aucun autre serveur n'est connu, aucune fenêtre.
	PeerPresence port.Scene3DPeerPresence
	// Format est le format des fichiers que ce serveur construit. Le zéro (inconnu) désarme la garde de format.
	Format domain.Replay3DFormat
	// Shared tient les dates d'ouverture communes des cartes et le ménage des verrous de construction du dossier
	// des fichiers 3D. Nil : l'éviction ne lit que l'index de ce serveur et aucun verrou n'est purgé.
	Shared port.Scene3DShared
	// ReadFormat et RaiseFormat lisent et portent le tampon de format du dossier. Nils : la garde est désarmée.
	ReadFormat  port.Scene3DFormatRead
	RaiseFormat port.Scene3DFormatRaise
}

// formatFallback est la raison pour laquelle la scène est ouverte sur le dossier par défaut et non sur le dossier choisi.
type formatFallback struct {
	chosen string
	used   string
}

func (s *Service) stateDir() string {
	if s.cfg.Folder.StateDir == nil {
		return ""
	}
	return s.cfg.Folder.StateDir()
}

// legacyLedgerNames sont les fichiers que l'ancien emplacement porte : la file et l'index.
var legacyLedgerNames = []string{QueueFileName, IndexFileName}

// adoptLegacyLedger range dans le dossier d'état la file et l'index que l'ancien emplacement (la racine du dossier
// des fichiers 3D dataDir) porte encore. Il adopte seulement quand le dossier d'état n'a ni file ni index et qu'aucun
// autre hôte n'est ouvert sur dataDir : sinon ces fichiers sont ceux d'un autre serveur, et celui-ci part vide. À
// appeler avant d'ouvrir l'hôte de ce serveur, dont la présence se verrait elle-même. L'échec d'une copie n'adopte
// rien : les fichiers restent où ils sont et l'adoption se retente à la prochaine ouverture.
func (s *Service) adoptLegacyLedger(ctx context.Context, stateDir, dataDir string) {
	if stateDir == "" || dataDir == "" || ledgerExists(stateDir) {
		return
	}
	var present []string
	for _, name := range legacyLedgerNames {
		if _, err := os.Stat(filepath.Join(dataDir, name)); err == nil {
			present = append(present, name)
		}
	}
	if len(present) == 0 {
		return
	}
	if s.cfg.Folder.Presence == nil {
		slog.InfoContext(ctx, "replay3d: présence des autres hôtes non consultable, file et index partent vides", "data_dir", dataDir)
		return
	}
	held, err := s.cfg.Folder.Presence(dataDir)
	if err != nil {
		slog.WarnContext(ctx, "replay3d: présence des autres hôtes illisible, file et index partent vides", "data_dir", dataDir, "err", err)
		return
	}
	if held {
		slog.InfoContext(ctx, "replay3d: un autre hôte tient le dossier des fichiers 3D, file et index partent vides", "data_dir", dataDir)
		return
	}
	if err := moveLedger(ctx, dataDir, stateDir, present); err != nil {
		slog.WarnContext(ctx, "replay3d: adoption de l'ancienne file et de l'ancien index impossible, ils partent vides",
			"data_dir", dataDir, "state_dir", stateDir, "err", err)
		return
	}
	slog.InfoContext(ctx, "replay3d: ancienne file et ancien index adoptés", "data_dir", dataDir, "state_dir", stateDir, "files", present)
}

// ledgerExists dit si le dossier d'état porte déjà la file ou l'index.
func ledgerExists(stateDir string) bool {
	for _, name := range legacyLedgerNames {
		if _, err := os.Stat(filepath.Join(stateDir, name)); err == nil {
			return true
		}
	}
	return false
}

// moveLedger copie les fichiers names de from vers to, puis retire les originaux. Les dossiers peuvent être sur deux
// volumes : un renommage ne suffit pas. Une copie qui échoue défait les précédentes ; les originaux ne sont retirés
// qu'une fois tout copié, et un original qui ne se retire pas se journalise (le dossier d'état fait foi dès lors).
func moveLedger(ctx context.Context, from, to string, names []string) error {
	if err := os.MkdirAll(to, 0o755); err != nil { //nolint:gosec // dossier de données, lisible par l'utilisateur
		return err
	}
	var copied []string
	for _, name := range names {
		raw, err := os.ReadFile(filepath.Join(from, name)) //nolint:gosec // chemin du dossier des fichiers 3D, composé ici
		if err == nil {
			err = atomicfile.WriteFile(ctx, filepath.Join(to, name), raw, 0o644) //nolint:gosec // lisible par l'utilisateur
		}
		if err != nil {
			for _, done := range copied {
				if rmErr := os.Remove(filepath.Join(to, done)); rmErr != nil && !errors.Is(rmErr, fs.ErrNotExist) {
					slog.WarnContext(ctx, "replay3d: copie partielle non retirée", "file", done, "err", rmErr)
				}
			}
			return err
		}
		copied = append(copied, name)
	}
	for _, name := range names {
		if err := os.Remove(filepath.Join(from, name)); err != nil && !errors.Is(err, fs.ErrNotExist) {
			slog.WarnContext(ctx, "replay3d: ancien fichier de préparation non retiré", "file", name, "err", err)
		}
	}
	return nil
}

// guardFormat décide du dossier de la scène : le dossier choisi at.DataDir, ou le dossier par défaut quand le tampon
// du dossier choisi annonce un format plus récent que celui de ce serveur. Il pose (ou retire) la raison que l'état
// d'ensemble sert. Un tampon illisible compte pour absent ; une garde désarmée laisse le dossier choisi.
func (s *Service) guardFormat(ctx context.Context, at port.Scene3DPlacement) port.Scene3DPlacement {
	f := s.cfg.Folder
	stamp, newer, err := s.newerStamp(at.DataDir)
	if err != nil {
		slog.WarnContext(ctx, "replay3d: tampon de format du dossier des fichiers 3D illisible, tenu pour absent", "data_dir", at.DataDir, "err", err)
	}
	if !newer {
		s.fallback.Store(nil)
		return at
	}
	def := f.DefaultDir()
	slog.WarnContext(ctx, "replay3d: le dossier des fichiers 3D porte un format plus récent que celui de ce serveur, dossier par défaut utilisé",
		"chosen_dir", at.DataDir, "used_dir", def,
		"dossier_build_format", stamp.Build, "dossier_variant_revision", stamp.Variant,
		"serveur_build_format", f.Format.Build, "serveur_variant_revision", f.Format.Variant)
	s.fallback.Store(&formatFallback{chosen: at.DataDir, used: def})
	at.DataDir = def
	return at
}

// newerStamp lit le tampon du dossier dir et dit s'il annonce un format plus récent que celui de ce serveur. Faux, sans
// lire, quand la garde est désarmée ou que dir est le dossier par défaut (privé : sans tampon). Un tampon illisible
// vaut absent : faux, avec l'erreur, que l'appelant journalise.
func (s *Service) newerStamp(dir string) (stamp domain.Replay3DFormat, newer bool, err error) {
	f := s.cfg.Folder
	if !f.Format.Known() || f.ReadFormat == nil || f.DefaultDir == nil || sameDir(dir, f.DefaultDir()) {
		return domain.Replay3DFormat{}, false, nil
	}
	stamp, found, err := f.ReadFormat(dir)
	if err != nil || !found {
		return domain.Replay3DFormat{}, false, err
	}
	return stamp, stamp.Newer(f.Format), nil
}

// formatSuperseded relit le tampon du dossier où l'hôte h est ouvert : vrai quand un autre serveur y a posé un format
// plus récent que celui de ce serveur depuis l'ouverture. Appelé par la boucle de préparation avant chaque
// construction qu'elle lance : une construction dans un dossier de format plus récent reconstruirait, sur place, les
// cartes de l'autre serveur. Une lecture en échec se journalise une fois par série (le tampon vaut alors absent).
func (s *Service) formatSuperseded(ctx context.Context, h *hosted) bool {
	_, newer, err := s.newerStamp(h.at.DataDir)
	switch {
	case err == nil:
		h.formatReadFailing.Store(false)
	case h.formatReadFailing.CompareAndSwap(false, true):
		slog.WarnContext(ctx, "replay3d: tampon de format du dossier des fichiers 3D illisible, tenu pour absent", "data_dir", h.at.DataDir, "err", err)
	}
	return newer
}

// refold rejoue la garde de format hors de la boucle de préparation, qui ne peut pas fermer son propre hôte : le
// changement d'état attend l'arrêt de cette boucle. Un seul repli à la fois par hôte ; sans effet quand l'hôte n'est
// plus le courant (réglage changé entre-temps) ou que le service est fermé.
func (s *Service) refold(ctx context.Context, h *hosted) {
	if !h.refolding.CompareAndSwap(false, true) {
		return
	}
	ctx = readbudget.Detach(ctx)
	go func() {
		defer h.refolding.Store(false)
		s.op.Lock()
		defer s.op.Unlock()
		if s.closed || s.current() != h {
			return
		}
		st, err := s.cfg.Settings()
		if err != nil {
			slog.ErrorContext(ctx, "replay3d: réglage illisible, repli sur le dossier par défaut abandonné", "err", err)
			return
		}
		s.openedNow(ctx, s.reconcile(ctx, st), false)
	}()
}

// stampFormat porte le tampon du dossier dir au format de ce serveur, une fois la scène ouverte. Le dossier par défaut
// n'a pas de tampon : il n'est partagé avec aucun autre serveur.
func (s *Service) stampFormat(ctx context.Context, dir string) {
	f := s.cfg.Folder
	if !f.Format.Known() || f.RaiseFormat == nil || f.DefaultDir == nil || sameDir(dir, f.DefaultDir()) {
		return
	}
	wrote, err := f.RaiseFormat(ctx, dir, f.Format)
	if err != nil {
		slog.WarnContext(ctx, "replay3d: tampon de format non écrit", "data_dir", dir, "err", err)
		return
	}
	if wrote {
		slog.InfoContext(ctx, "replay3d: tampon de format du dossier des fichiers 3D porté au format de ce serveur",
			"data_dir", dir, "build_format", f.Format.Build, "variant_revision", f.Format.Variant)
	}
}

// formatNotice rend le texte de la raison du repli, dans la langue de la requête ; vide quand la scène est ouverte sur
// le dossier choisi.
func (s *Service) formatNotice(loc i18n.Locale) string {
	fb := s.fallback.Load()
	if fb == nil {
		return ""
	}
	return i18n.Msg(loc, "replay3d.format_fallback", i18n.Params{"chosen": fb.chosen, "dir": fb.used})
}

// effectiveDir rend le dossier des fichiers 3D que ce serveur sert : celui du repli quand il y en a un.
func (s *Service) effectiveDir() string {
	if fb := s.fallback.Load(); fb != nil {
		return fb.used
	}
	return s.cfg.DataDir()
}

// sameDir dit si deux chemins désignent le même dossier (sans suivre de lien ; insensible à la casse sous Windows).
func sameDir(a, b string) bool {
	a, b = filepath.Clean(a), filepath.Clean(b)
	if runtime.GOOS == "windows" {
		return strings.EqualFold(a, b)
	}
	return a == b
}
