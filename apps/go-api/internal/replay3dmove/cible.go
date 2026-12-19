package replay3dmove

// cible.go — les contrôles de chemins d'un déplacement ou d'une adoption : chemin absolu, aucun dossier dans
// l'autre, rien du dossier d'état du serveur, cible absente ou vide.

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// ControlerDossier refuse un dossier de fichiers 3D (origine ou cible, ou valeur du réglage) qui n'est pas un chemin
// absolu, qui contient le dossier d'état du serveur ou la racine de données, est l'un d'eux, ou est dans le dossier
// d'état : la file, l'index et les bases ne vont jamais dans un dossier de fichiers 3D, et déplacer un dossier qui les
// englobe les emporterait. Un dossier SOUS la racine de données (le défaut) reste permis. Un dossier d'état ou une
// racine vide n'est pas contrôlé. Le refus enveloppe [ErrDossierProtege].
func ControlerDossier(dossier, dossierEtat, racineDonnees string) error {
	if strings.TrimSpace(dossier) == "" || !filepath.IsAbs(dossier) {
		return fmt.Errorf("replay3dmove: le dossier doit être un chemin absolu (%q)", dossier)
	}
	if dossierEtat != "" && (contient(dossierEtat, dossier) || contient(dossier, dossierEtat)) {
		return fmt.Errorf("%w : %s ne peut pas contenir, ni être dans, le dossier d'état du serveur (%s) : "+
			"la file et l'index ne se rangent pas avec les fichiers 3D", ErrDossierProtege, dossier, dossierEtat)
	}
	if racineDonnees != "" && contient(dossier, racineDonnees) {
		return fmt.Errorf("%w : %s ne peut pas contenir la racine de données du serveur (%s) : "+
			"les bases ne se rangent pas avec les fichiers 3D", ErrDossierProtege, dossier, racineDonnees)
	}
	return nil
}

// controlerParente refuse deux dossiers dont l'un est dans l'autre : copier un dossier dans lui-même ne finit pas, et
// retirer l'origine retirerait la cible.
func controlerParente(origine, cible string) error {
	if contient(origine, cible) || contient(cible, origine) {
		return fmt.Errorf("replay3dmove: %s et %s sont emboîtés : choisir un dossier à côté de l'autre", origine, cible)
	}
	return nil
}

// contient dit si enfant est parent ou dans parent (comparaison lexicale ; insensible à la casse sous Windows).
func contient(parent, enfant string) bool {
	rel, err := filepath.Rel(filepath.Clean(parent), filepath.Clean(enfant))
	if err != nil {
		return false
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)))
}

// validerCibleVide refuse une cible qui existe et contient autre chose que le dossier des verrous (restes d'un hôte
// fermé : la scène les recrée). Une cible absente est acceptée ; un lien ou un fichier est refusé.
func validerCibleVide(cible string) error {
	info, err := os.Lstat(cible)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("replay3dmove: dossier cible illisible (%s): %w", cible, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("%w : %s n'est pas un dossier", ErrLien, cible)
	}
	entrees, err := os.ReadDir(cible)
	if err != nil {
		return fmt.Errorf("replay3dmove: dossier cible illisible (%s): %w", cible, err)
	}
	for _, e := range entrees {
		if e.IsDir() && e.Name() == dossierVerrous {
			continue
		}
		return fmt.Errorf("%w : %s", ErrCibleNonVide, cible)
	}
	return nil
}
