package replayartifact

// kill_causes.go — LE FICHIER DES CAUSES DES FRAGS D'UN MATCH (`killcauses/{short8}.json.gz`), rangé à côté de
// l'artefact de rejeu et jamais dedans. Même porte d'octets que l'artefact : JSON gzip, écriture atomique.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"levelup/go-api/internal/domain/replaydoc"
	"levelup/go-api/internal/domain/title"
)

// WriteKillCauses écrit les causes des frags d'un match au chemin `path` (cf. `title.PathResolver.KillCausesPath`),
// atomiquement. Une liste vide ne s'écrit pas : voir [RemoveKillCauses].
func WriteKillCauses(ctx context.Context, path string, causes []replaydoc.KillCause) error {
	raw, err := json.Marshal(causes)
	if err != nil {
		return fmt.Errorf("sérialisation des causes des frags : %w", err)
	}
	if _, _, err := Write(ctx, path, raw); err != nil {
		return fmt.Errorf("écriture des causes des frags : %w", err)
	}
	return nil
}

// ReadKillCauses lit les causes des frags du fichier `path`. Un fichier absent rend (nil, nil) : c'est le cas
// nominal d'un rejeu qui n'a jamais reçu ses causes. Un fichier présent mais illisible est une erreur, journalisée
// et comptée ([CounterKillCausesUnreadable]).
func ReadKillCauses(path string) ([]replaydoc.KillCause, error) {
	raw, err := ReadBytes(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var causes []replaydoc.KillCause
	if err := json.Unmarshal(raw, &causes); err != nil {
		return nil, reportUnreadable(path, err)
	}
	return causes, nil
}

// RemoveKillCauses retire le fichier des causes d'un match ; son absence n'est pas une erreur. Une cuisson qui ne
// publie plus de cause retire celles que la précédente avait rangées.
func RemoveKillCauses(path string) error {
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

// isKillCausesFile dit si `path` est un fichier du sous-dossier des causes des frags.
func isKillCausesFile(path string) bool {
	return filepath.Base(filepath.Dir(path)) == title.SousDossierCausesDesFrags
}
