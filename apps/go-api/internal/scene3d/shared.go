package scene3d

// shared.go — ce que deux serveurs qui partagent un dossier des fichiers 3D se disent par des fichiers du dossier,
// sans document commun donc sans écriture perdue : la dernière ouverture de chaque carte (un fichier vide par carte
// sous [openedDirName], dont la date de modification est la date d'ouverture) et le ménage des fichiers de verrou
// de construction que plus rien n'utilise. Aucune étiquette de compilation : un serveur sans la scène les lit aussi.
//
// [Shared] n'a pas d'état : chaque méthode prend le dossier qu'elle sert, comme [HostPresent] et [ReadFormat].

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/platform/filelock"
)

const (
	// openedDirName est le sous-dossier du dossier des fichiers 3D qui range un fichier vide par carte ouverte.
	openedDirName = "levelup-opened"
	// Clés de verrou des variantes de la scène (voir `theater.BuildGate`) : le calque d'objets d'un match et le
	// réencodage de son rejeu, et le suffixe de la haute définition.
	variantKeyPrefix = "variant:"
	recodeKeyPrefix  = "recode:"
	highKeySuffix    = ".high"
)

// libraryGateKeys sont les clés de verrou qui ne désignent ni une carte ni un match : les bibliothèques communes,
// l'export des peintures et le dépôt de textures des calques. Leurs fichiers de verrou ne sont jamais des orphelins.
var libraryGateKeys = []string{
	"weapons", "first-person", "spartan-pieces", "weapon-icons", "hud-icons", "ranks", "backdrop", "announcer",
	"ekur", "variant-textures",
}

// Shared est le dossier commun vu par le service : dernières ouvertures et ménage des verrous.
type Shared struct{}

// openedFileName rend le nom du fichier de dernière ouverture de la carte mapKey.
func openedFileName(mapKey string) string { return encodeKey(mapKey) }

// TouchOpened date l'ouverture de la carte mapKey à at, dans le dossier dataDir : le fichier de la carte est créé
// au besoin, sa date de modification posée à at.
func (Shared) TouchOpened(dataDir, mapKey string, at time.Time) error {
	dir := filepath.Join(dataDir, openedDirName)
	if err := os.MkdirAll(dir, 0o755); err != nil { //nolint:gosec // dossier de données, lisible par l'utilisateur
		return fmt.Errorf("scene3d: dossier des ouvertures %s: %w", dir, err)
	}
	path := filepath.Join(dir, openedFileName(mapKey))
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE, 0o644) //nolint:gosec // chemin du dossier des fichiers 3D, composé ici
	if err != nil {
		return fmt.Errorf("scene3d: fichier d'ouverture de %q: %w", mapKey, err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("scene3d: fichier d'ouverture de %q: %w", mapKey, err)
	}
	if err := os.Chtimes(path, at, at); err != nil {
		return fmt.Errorf("scene3d: date d'ouverture de %q: %w", mapKey, err)
	}
	return nil
}

// OpenedAt rend la date de dernière ouverture, lue au fichier commun, de chacune des cartes mapKeys du dossier
// dataDir. Une carte sans fichier n'est pas dans le résultat ; un dossier sans fichiers rend une table vide.
func (Shared) OpenedAt(dataDir string, mapKeys []string) (map[string]time.Time, error) {
	dir := filepath.Join(dataDir, openedDirName)
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return map[string]time.Time{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("scene3d: lecture des ouvertures %s: %w", dir, err)
	}
	byName := make(map[string]time.Time, len(entries))
	var errs []error
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		info, err := e.Info()
		if err != nil {
			if !errors.Is(err, fs.ErrNotExist) { // retiré entre la liste et la lecture : pas une panne
				errs = append(errs, err)
			}
			continue
		}
		byName[e.Name()] = info.ModTime()
	}
	out := make(map[string]time.Time, len(mapKeys))
	for _, key := range mapKeys {
		if at, ok := byName[openedFileName(key)]; ok {
			out[key] = at
		}
	}
	return out, errors.Join(errs...)
}

// ForgetOpened retire le fichier de dernière ouverture de la carte mapKey : la carte n'existe plus. Un fichier
// absent n'est pas une erreur.
func (Shared) ForgetOpened(dataDir, mapKey string) error {
	err := os.Remove(filepath.Join(dataDir, openedDirName, openedFileName(mapKey)))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("scene3d: fichier d'ouverture de %q: %w", mapKey, err)
	}
	return nil
}

// PurgeBuildLocks supprime, dans le dossier dataDir, les fichiers de verrou de construction (`build-*.lock`) que
// plus rien n'utilise : ceux dont la clé ne désigne ni une des cartes maps (ni ses matchs), ni une bibliothèque, et
// que personne ne tient. Un fichier qu'un autre processus (ou ce processus) tient est laissé. Les fichiers de
// présence et du tampon de format ne sont jamais touchés. Rend le nombre de fichiers supprimés ; une panne sur un
// fichier n'arrête pas les autres et se rend avec leur verdict.
//
// Le verrou est pris à l'essai, puis rendu, puis le fichier supprimé : sous Windows, seule cible de la scène, un
// fichier qu'un autre processus vient d'ouvrir ne se supprime pas, la suppression échoue et le fichier reste. Sur un
// autre système, ce créneau permettrait de supprimer le fichier d'un verrou qu'un autre processus prend à cet
// instant ; la scène n'y est pas compilée.
func (Shared) PurgeBuildLocks(dataDir string, maps []domain.Replay3DMapUsage) (int, error) {
	dir := filepath.Join(dataDir, lockDirName)
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("scene3d: lecture des verrous %s: %w", dir, err)
	}
	live := liveLockNames(maps)
	var (
		removed int
		errs    []error
	)
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasPrefix(name, gateFilePrefix) || !strings.HasSuffix(name, lockFileSuffix) || live[name] {
			continue
		}
		ok, err := purgeBuildLock(filepath.Join(dir, name))
		if err != nil {
			errs = append(errs, err)
		}
		if ok {
			removed++
		}
	}
	return removed, errors.Join(errs...)
}

// purgeBuildLock supprime le fichier de verrou path si personne ne le tient. Rend vrai quand le fichier a été
// supprimé ; faux sans erreur quand un autre l'a pris ou qu'il avait déjà disparu.
func purgeBuildLock(path string) (bool, error) {
	lock, err := filelock.TryLock(path)
	if errors.Is(err, filelock.ErrLocked) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if err := lock.Unlock(); err != nil {
		return false, err
	}
	switch err := os.Remove(path); {
	case err == nil:
		return true, nil
	case !errors.Is(err, fs.ErrNotExist):
		return false, fmt.Errorf("scene3d: verrou orphelin %s: %w", path, err)
	}
	return false, nil
}

// liveLockNames rend les noms des fichiers de verrou de construction que la scène peut demander : ceux des
// bibliothèques, et pour chaque carte et chaque match de maps, dans les deux qualités, la carte, le calque du match
// et le réencodage de son rejeu.
func liveLockNames(maps []domain.Replay3DMapUsage) map[string]bool {
	live := map[string]bool{}
	add := func(key string) {
		live[gateFileName(key)] = true
		live[gateFileName(key+highKeySuffix)] = true
	}
	for _, key := range libraryGateKeys {
		live[gateFileName(key)] = true
	}
	for _, m := range maps {
		add(m.MapKey)
		for _, id := range m.MatchIDs {
			add(variantKeyPrefix + id)
			add(recodeKeyPrefix + id)
		}
	}
	return live
}
