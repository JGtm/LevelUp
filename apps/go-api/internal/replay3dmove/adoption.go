package replay3dmove

// adoption.go — [Adopter] : un second serveur rejoint un dossier des fichiers 3D qui existe déjà. Rien n'est copié ni
// retiré : seul le réglage est posé.

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"

	titlePkg "levelup/go-api/internal/domain/title"
)

// ErrDossierInconnu : le dossier à adopter n'est pas reconnu comme un dossier de fichiers 3D.
var ErrDossierInconnu = errors.New("replay3dmove: ce dossier n'est pas un dossier de fichiers 3D reconnu")

// sousDossiersDeScene sont les dossiers que la scène range à la racine de son dossier de données. Un dossier qui en
// porte un, ou le tampon de format, est reconnu comme un dossier de fichiers 3D.
var sousDossiersDeScene = []string{"maps", "matches", "weapons", "first-person", "spartan-pieces", "ekur", "variant-cache"}

// Adopter pose le réglage sur le dossier des fichiers 3D cible, qui doit exister et être reconnu (un tampon de
// format lisible, ou l'un des dossiers de la scène). La scène de l'origine (le dossier que ce serveur quitte) doit
// être fermée. Celle de la cible n'est PAS contrôlée : le dossier commun est fait pour être ouvert par l'autre
// serveur pendant qu'on l'adopte, et l'adoption n'y écrit rien (les verrous de construction et l'éviction partagée
// protègent ce cas). Rend ce qui a fait reconnaître le dossier. L'origine n'est pas touchée.
func Adopter(ctx context.Context, origine, cible string, dep Dependances) (string, error) {
	origine, cible = filepath.Clean(origine), filepath.Clean(cible)
	if err := ControlerDossier(cible, dep.DossierEtat, dep.RacineDonnees); err != nil {
		return "", err
	}
	if titlePkg.SameRoot(origine, cible) {
		return "", fmt.Errorf("%w : %s", ErrDejaIci, cible)
	}
	info, err := os.Lstat(cible)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return "", fmt.Errorf("%w : %s n'existe pas", ErrDossierInconnu, cible)
	case err != nil:
		return "", fmt.Errorf("replay3dmove: dossier à adopter illisible (%s): %w", cible, err)
	case !info.IsDir():
		return "", fmt.Errorf("%w : %s", ErrLien, cible)
	}
	raison, err := reconnaitre(ctx, cible, dep)
	if err != nil {
		return "", err
	}
	if err := refuserSceneSur(dep.Presence, "l'origine", origine); err != nil {
		return "", err
	}
	if err := dep.Enregistrer(cible); err != nil {
		return "", fmt.Errorf("%w : %w", ErrReglage, err)
	}
	return raison, nil
}

// reconnaitre dit pourquoi cible est un dossier de fichiers 3D : son tampon de format, ou un dossier de la scène.
// Un tampon illisible ne compte pas.
func reconnaitre(ctx context.Context, cible string, dep Dependances) (string, error) {
	if dep.LireFormat != nil {
		f, trouve, err := dep.LireFormat(cible)
		switch {
		case err != nil:
			slog.WarnContext(ctx, "replay3dmove: tampon de format illisible, dossier jugé sur son contenu", "dossier", cible, "err", err)
		case trouve:
			return fmt.Sprintf("tampon de format %d/%d", f.Build, f.Variant), nil
		}
	}
	for _, nom := range sousDossiersDeScene {
		if info, err := os.Lstat(filepath.Join(cible, nom)); err == nil && info.IsDir() {
			return fmt.Sprintf("dossier « %s »", nom), nil
		}
	}
	return "", fmt.Errorf("%w : %s (ni tampon de format, ni dossier de la scène)", ErrDossierInconnu, cible)
}
