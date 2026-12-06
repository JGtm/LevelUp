package replay3dmove

// arbre.go — l'arbre du dossier des fichiers 3D : son inventaire (sans suivre de lien), la copie fichier par
// fichier, la vérification et le retrait de l'origine.

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const (
	// dossierVerrous est le sous-dossier des verrous de la scène, à la racine du dossier des fichiers 3D : il ne
	// voyage pas, la scène le recrée à l'ouverture.
	dossierVerrous = ".verrous"
	// suffixePartiel est le suffixe du nom temporaire d'un fichier en cours de copie.
	suffixePartiel = ".deplacement-part"
)

// Points d'injection des tests (renommage refusé comme entre deux volumes, échec d'écriture au milieu de la copie,
// fichier d'origine qui ne se laisse pas retirer). Jamais réassignés en production.
var (
	renommer  = os.Rename
	copier    = copierFichier
	supprimer = os.Remove
)

// ErrLien : l'arbre contient un lien ou un fichier qui n'est ni un fichier ni un dossier. Un déplacement ne suit
// aucun lien : il est refusé avant toute écriture.
var ErrLien = errors.New("replay3dmove: lien ou fichier irrégulier dans le dossier des fichiers 3D")

// ErrCopieIncomplete : la vérification n'a pas retrouvé tous les fichiers de l'origine, à la même taille, à la cible.
var ErrCopieIncomplete = errors.New("replay3dmove: la copie ne correspond pas à l'origine")

// fichier est un fichier de l'inventaire.
type fichier struct {
	rel     string
	taille  int64
	mode    fs.FileMode
	modTime time.Time
}

// inventaire est ce que l'origine porte : ses fichiers et ses dossiers (chemins relatifs, parents avant enfants),
// les entrées de sa racine, et les anciens fichiers de file et d'index qui ne voyagent pas.
type inventaire struct {
	fichiers []fichier
	dossiers []string
	racines  []string
	anciens  []string
	octets   int64
}

// inventorier lit l'arbre de origine sans suivre de lien. Une origine absente donne un inventaire vide. anciens
// nomme les fichiers de la racine qui ne se copient pas ; ils sont rendus dans l'inventaire.
func inventorier(origine string, anciens []string) (inventaire, error) {
	var inv inventaire
	info, err := os.Lstat(origine)
	if errors.Is(err, fs.ErrNotExist) {
		return inv, nil
	}
	if err != nil {
		return inv, fmt.Errorf("replay3dmove: origine illisible %s: %w", origine, err)
	}
	if !info.IsDir() {
		return inv, fmt.Errorf("%w : %s n'est pas un dossier", ErrLien, origine)
	}
	err = filepath.WalkDir(origine, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(origine, path)
		if err != nil || rel == "." {
			return err
		}
		if !strings.ContainsRune(rel, filepath.Separator) {
			switch {
			case d.IsDir() && rel == dossierVerrous:
				return filepath.SkipDir
			case !d.IsDir() && slices.Contains(anciens, rel):
				inv.anciens = append(inv.anciens, rel)
				return nil
			}
			inv.racines = append(inv.racines, rel)
		}
		return inv.ajouter(path, rel, d)
	})
	return inv, err
}

// ajouter range une entrée de l'arbre dans l'inventaire ; un lien ou un fichier irrégulier est refusé.
func (inv *inventaire) ajouter(path, rel string, d fs.DirEntry) error {
	switch {
	case d.IsDir():
		inv.dossiers = append(inv.dossiers, rel)
		return nil
	case d.Type().IsRegular():
		info, err := d.Info()
		if err != nil {
			return fmt.Errorf("replay3dmove: %s: %w", path, err)
		}
		inv.fichiers = append(inv.fichiers, fichier{rel: rel, taille: info.Size(), mode: info.Mode().Perm(), modTime: info.ModTime()})
		inv.octets += info.Size()
		return nil
	}
	return fmt.Errorf("%w : %s", ErrLien, path)
}

// racineDe rend la première entrée du chemin relatif rel.
func racineDe(rel string) string {
	if i := strings.IndexRune(rel, filepath.Separator); i >= 0 {
		return rel[:i]
	}
	return rel
}

// bilanTransfert est ce qu'un passage de [transferer] a fait.
type bilanTransfert struct {
	// renommes : entrées de la racine déplacées d'un seul renommage.
	renommes int
	// copies : fichiers copiés ; deja : fichiers déjà à la cible à la même taille (reprise).
	copies, deja int
}

// transferer range l'inventaire dans cible : chaque entrée de la racine d'abord par un renommage (même volume),
// sinon par la copie, fichier par fichier. Un fichier déjà à la cible à la même taille est sauté (reprise).
func transferer(ctx context.Context, origine, cible string, inv inventaire) (bilanTransfert, error) {
	var b bilanTransfert
	renomme := renommerLesRacines(ctx, origine, cible, inv)
	b.renommes = len(renomme)
	for _, d := range inv.dossiers {
		if renomme[racineDe(d)] {
			continue
		}
		if err := os.MkdirAll(filepath.Join(cible, d), 0o755); err != nil { //nolint:gosec // dossier de données, lisible par l'utilisateur
			return b, fmt.Errorf("replay3dmove: dossier %s: %w", d, err)
		}
	}
	for _, f := range inv.fichiers {
		if renomme[racineDe(f.rel)] {
			continue
		}
		if err := ctx.Err(); err != nil {
			return b, err
		}
		copie, err := copierSiBesoin(origine, cible, f)
		if err != nil {
			return b, fmt.Errorf("replay3dmove: %s: %w", f.rel, err)
		}
		if copie {
			b.copies++
		} else {
			b.deja++
		}
	}
	return b, nil
}

// renommerLesRacines tente de renommer chaque entrée de la racine de l'origine vers la cible, et rend celles qui l'ont
// été. Une entrée déjà (en partie) à la cible, ou dont le renommage échoue (autre volume), est laissée à la copie.
func renommerLesRacines(ctx context.Context, origine, cible string, inv inventaire) map[string]bool {
	renomme := map[string]bool{}
	for _, nom := range inv.racines {
		if _, err := os.Lstat(filepath.Join(cible, nom)); err == nil {
			continue
		}
		if err := renommer(filepath.Join(origine, nom), filepath.Join(cible, nom)); err != nil {
			slog.InfoContext(ctx, "replay3dmove: renommage impossible, copie", "entree", nom, "err", err)
			continue
		}
		renomme[nom] = true
	}
	return renomme
}

// copierSiBesoin copie f de l'origine vers la cible, sauf s'il y est déjà à la même taille. Rend vrai s'il a copié.
func copierSiBesoin(origine, cible string, f fichier) (bool, error) {
	dest := filepath.Join(cible, f.rel)
	if info, err := os.Lstat(dest); err == nil && info.Mode().IsRegular() && info.Size() == f.taille {
		return false, nil
	}
	if err := copier(filepath.Join(origine, f.rel), dest, f); err != nil {
		return false, err
	}
	return true, nil
}

// copierFichier copie de vers vers sous un nom temporaire (fsync, relecture de la taille), puis le renomme et lui
// rend la date de modification de la source.
func copierFichier(de, vers string, f fichier) (err error) {
	in, err := os.Open(de) //nolint:gosec // chemin du dossier des fichiers 3D, composé ici
	if err != nil {
		return err
	}
	defer func() { _ = in.Close() }()
	part := vers + suffixePartiel
	out, err := os.OpenFile(part, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, f.mode|0o600) //nolint:gosec // idem
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = os.Remove(part)
		}
	}()
	n, err := io.Copy(out, in)
	if err != nil {
		_ = out.Close()
		return err
	}
	if err = out.Sync(); err != nil {
		_ = out.Close()
		return err
	}
	if err = out.Close(); err != nil {
		return err
	}
	if n != f.taille {
		return fmt.Errorf("%d octets recopiés, %d attendus : la source a changé pendant la copie", n, f.taille)
	}
	if err = os.Chtimes(part, f.modTime, f.modTime); err != nil {
		return err
	}
	return os.Rename(part, vers)
}

// verifier contrôle que chaque fichier de l'inventaire est à la cible à la même taille. Avec exact, la cible ne
// porte aussi aucun autre fichier (le marqueur et le dossier des verrous exceptés) : le nombre de fichiers est celui
// de l'origine. Sans exact (reprise : des entrées renommées par un passage précédent ne sont plus dans l'inventaire),
// seule l'inclusion est contrôlée.
func verifier(cible string, inv inventaire, exact bool) error {
	for _, f := range inv.fichiers {
		info, err := os.Lstat(filepath.Join(cible, f.rel))
		if err != nil || !info.Mode().IsRegular() || info.Size() != f.taille {
			return fmt.Errorf("%w : %s absent ou de taille différente à la cible", ErrCopieIncomplete, f.rel)
		}
	}
	if !exact {
		return nil
	}
	n, err := compterFichiers(cible)
	if err != nil {
		return err
	}
	if n != len(inv.fichiers) {
		return fmt.Errorf("%w : %d fichiers à la cible, %d à l'origine", ErrCopieIncomplete, n, len(inv.fichiers))
	}
	return nil
}

// compterFichiers compte les fichiers de la cible, hors marqueur et hors dossier des verrous.
func compterFichiers(cible string) (int, error) {
	n := 0
	err := filepath.WalkDir(cible, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(cible, path)
		if err != nil || rel == "." {
			return err
		}
		if d.IsDir() && rel == dossierVerrous {
			return filepath.SkipDir
		}
		if !d.IsDir() && rel != marqueurDeplacement {
			n++
		}
		return nil
	})
	if err != nil {
		return 0, fmt.Errorf("replay3dmove: lecture de la cible %s: %w", cible, err)
	}
	return n, nil
}

// retirerOrigine retire de l'origine les fichiers de l'inventaire (tous vérifiés à la cible), puis ses dossiers
// devenus vides et celui des verrous. Un fichier arrivé depuis l'inventaire, ou un ancien fichier de file ou d'index,
// reste : il n'a pas été copié, il n'est pas supprimé. La racine elle-même disparaît si elle est alors vide.
func retirerOrigine(ctx context.Context, origine string, inv inventaire) error {
	var errs []error
	for _, f := range inv.fichiers {
		if err := supprimer(filepath.Join(origine, f.rel)); err != nil && !errors.Is(err, fs.ErrNotExist) {
			errs = append(errs, err)
		}
	}
	for _, d := range slices.Backward(inv.dossiers) {
		if err := os.Remove(filepath.Join(origine, d)); err != nil && !errors.Is(err, fs.ErrNotExist) {
			slog.InfoContext(ctx, "replay3dmove: dossier d'origine conservé", "dossier", d, "err", err)
		}
	}
	if err := os.RemoveAll(filepath.Join(origine, dossierVerrous)); err != nil {
		slog.WarnContext(ctx, "replay3dmove: dossier des verrous d'origine non retiré", "err", err)
	}
	if err := os.Remove(origine); err != nil && !errors.Is(err, fs.ErrNotExist) {
		slog.InfoContext(ctx, "replay3dmove: dossier d'origine conservé", "dossier", origine, "err", err)
	}
	return errors.Join(errs...)
}
