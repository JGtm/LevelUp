package scene3d

// shared.go — ce que deux serveurs qui partagent un dossier des fichiers 3D se disent par des fichiers du dossier,
// sans document commun donc sans écriture perdue : la dernière ouverture de chaque carte (un fichier vide par carte
// sous [openedDirName], dont la date de modification est la date d'ouverture). Aucune étiquette de compilation : un serveur sans la scène les lit aussi.
//
// [Shared] n'a pas d'état : chaque méthode prend le dossier qu'elle sert, comme [HostPresent] et [ReadFormat].

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

const (
	// openedDirName est le sous-dossier du dossier des fichiers 3D qui range un fichier vide par carte ouverte.
	openedDirName = "levelup-opened"
	// readableKeyMax borne la part lisible du nom d'un fichier de clé ; l'empreinte garantit l'unicité.
	readableKeyMax = 48
)

// Shared est le dossier commun vu par le service : dernières ouvertures.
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

// encodeKey code une clé de carte en nom de fichier sûr sous Windows : une part lisible (lettres, chiffres et
// tiret, le reste devenu « _ », car les clés portent « : » et « . ») et l'empreinte de la clé exacte, qui seule la
// distingue d'une autre (le système de fichiers de Windows ignore la casse, l'empreinte non).
func encodeKey(key string) string {
	readable := make([]rune, 0, readableKeyMax)
	for _, r := range key {
		if len(readable) == readableKeyMax {
			break
		}
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-':
			readable = append(readable, r)
		default:
			readable = append(readable, '_')
		}
	}
	sum := sha256.Sum256([]byte(key))
	return string(readable) + "-" + hex.EncodeToString(sum[:8])
}
