package replay3dmove

// deplacement.go — [Deplacer] : copie vérifiée du dossier des fichiers 3D vers une cible vide, réglage posé à la fin,
// origine retirée après lui. Un marqueur dans la cible dit « un déplacement depuis <origine> est en cours » depuis
// la première écriture jusqu'au retrait de l'origine : c'est lui qui rend une reprise possible, y compris quand
// l'arrêt tombe après la pose du réglage.

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	titlePkg "levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/port"
)

// marqueurDeplacement est le fichier, à la racine de la cible, qui porte l'origine d'un déplacement en cours. Sa
// première ligne est l'origine ; une seconde ligne [marqueReglagePose] dit que la copie a été vérifiée et le réglage
// posé : à partir de là, la cible est le dossier en service, que l'application a pu modifier avant une reprise.
const marqueurDeplacement = ".deplacement-3d-en-cours"

// marqueReglagePose est la seconde ligne du marqueur, écrite quand le réglage est posé sur une copie vérifiée.
const marqueReglagePose = "reglage-pose"

// Erreurs d'un déplacement ou d'une adoption que la commande dit à l'utilisateur.
var (
	// ErrSceneOuverte : une scène est ouverte sur l'origine ou sur la cible, dans ce serveur ou dans un autre.
	ErrSceneOuverte = errors.New("replay3dmove: une scène 3D est ouverte")
	// ErrCibleNonVide : la cible contient déjà quelque chose ; la déplacer dessus mélangerait deux dossiers.
	ErrCibleNonVide = errors.New("replay3dmove: le dossier cible n'est pas vide")
	// ErrDejaIci : le dossier des fichiers 3D est déjà à l'emplacement demandé.
	ErrDejaIci = errors.New("replay3dmove: le dossier des fichiers 3D est déjà à cet emplacement")
	// ErrDossierProtege : le dossier englobe, est, ou est dans une donnée que le serveur ne partage pas avec les
	// fichiers 3D (racine de données, dossier d'état).
	ErrDossierProtege = errors.New("replay3dmove: le dossier touche aux données du serveur")
	// ErrReglage : la copie est faite et vérifiée mais le réglage n'a pas pu être posé ; l'origine est intacte.
	ErrReglage = errors.New("replay3dmove: réglage non enregistré")
)

// Dependances est ce que la commande donne au déplacement : ce que le serveur sait, et la pose du réglage.
type Dependances struct {
	// Presence dit si une scène est ouverte sur un dossier (obligatoire).
	Presence port.Scene3DPresence
	// LireFormat lit le tampon de format d'un dossier (obligatoire pour [Adopter]).
	LireFormat port.Scene3DFormatRead
	// DossierEtat est le dossier d'état du serveur (file et index) : ni l'origine ni la cible ne le contiennent ni ne
	// sont dedans. Vide : pas de contrôle.
	DossierEtat string
	// RacineDonnees est la racine de données du serveur : aucun dossier 3D, origine ou cible, ne la contient ni ne
	// la désigne. Vide : pas de contrôle.
	RacineDonnees string
	// Anciens nomme les fichiers de file et d'index qu'une ancienne version rangeait à la racine du dossier 3D : ils
	// ne voyagent pas.
	Anciens []string
	// Enregistrer pose le réglage du dossier (obligatoire). Appelé UNE fois, la copie vérifiée, avant le retrait de
	// l'origine.
	Enregistrer func(dossier string) error
}

// Rapport est ce que [Deplacer] a fait.
type Rapport struct {
	// Fichiers et Octets : le dossier déplacé (ce que l'origine portait au début de ce passage).
	Fichiers int
	Octets   int64
	// Renommes : entrées de la racine déplacées d'un seul renommage ; Copies : fichiers copiés ; Deja : fichiers
	// déjà à la cible (reprise).
	Renommes, Copies, Deja int
	// Anciens : fichiers de file et d'index laissés à l'origine, non copiés.
	Anciens []string
	// Reprise : ce passage a repris un déplacement interrompu ; RetraitSeul : il n'a eu que le retrait de l'origine à
	// finir, le réglage étant déjà posé.
	Reprise, RetraitSeul bool
}

// controlerDossiers applique [ControlerDossier] à l'origine ET à la cible : le contrat de DossierEtat et de
// RacineDonnees couvre les deux.
func (d Dependances) controlerDossiers(origine, cible string) error {
	if err := ControlerDossier(cible, d.DossierEtat, d.RacineDonnees); err != nil {
		return err
	}
	if err := ControlerDossier(origine, d.DossierEtat, d.RacineDonnees); err != nil {
		return fmt.Errorf("origine : %w", err)
	}
	return nil
}

// Deplacer range le dossier des fichiers 3D origine dans cible (cf. l'en-tête du paquet). reprise poursuit un
// déplacement interrompu ; elle n'a d'effet que si la cible porte le marqueur d'un déplacement depuis cette origine,
// sinon la cible est contrôlée comme pour un premier déplacement.
func Deplacer(ctx context.Context, origine, cible string, dep Dependances, reprise bool) (Rapport, error) {
	origine, cible = filepath.Clean(origine), filepath.Clean(cible)
	if err := dep.controlerDossiers(origine, cible); err != nil {
		return Rapport{}, err
	}
	if titlePkg.SameRoot(origine, cible) {
		return reprendreRetrait(ctx, cible, dep, reprise)
	}
	rap, inv, err := preparer(origine, cible, dep, reprise)
	if err != nil {
		return rap, err
	}
	return executer(ctx, origine, cible, dep, inv, rap)
}

// preparer fait tous les contrôles d'un déplacement, avant la première écriture : chemins, scènes fermées, cible
// vide (sauf reprise), inventaire de l'origine sans lien.
func preparer(origine, cible string, dep Dependances, reprise bool) (Rapport, inventaire, error) {
	var rap Rapport
	if err := controlerParente(origine, cible); err != nil {
		return rap, inventaire{}, err
	}
	rap.Reprise = reprise && deplacementEnCours(cible, origine)
	if err := refuserSiSceneOuverte(dep.Presence, origine, cible); err != nil {
		return rap, inventaire{}, err
	}
	if !rap.Reprise {
		if err := validerCibleVide(cible); err != nil {
			return rap, inventaire{}, err
		}
	}
	inv, err := inventorier(origine, dep.Anciens)
	if err != nil {
		return rap, inv, err
	}
	rap.Fichiers, rap.Octets, rap.Anciens = len(inv.fichiers), inv.octets, inv.anciens
	return rap, inv, nil
}

// executer fait le déplacement : marqueur, transfert, vérification, réglage, retrait de l'origine.
func executer(ctx context.Context, origine, cible string, dep Dependances, inv inventaire, rap Rapport) (Rapport, error) {
	if err := poserMarqueur(cible, origine); err != nil {
		return rap, err
	}
	b, err := transferer(ctx, origine, cible, inv)
	rap.Renommes, rap.Copies, rap.Deja = b.renommes, b.copies, b.deja
	if err != nil {
		return rap, err
	}
	if err := verifier(cible, inv, !rap.Reprise); err != nil {
		return rap, err
	}
	// Une scène a pu s'ouvrir pendant la copie : on le revoit avant de changer de dossier.
	if err := refuserSiSceneOuverte(dep.Presence, origine, cible); err != nil {
		return rap, err
	}
	if err := dep.Enregistrer(cible); err != nil {
		return rap, fmt.Errorf("%w : %w", ErrReglage, err)
	}
	if err := ecrireMarqueur(cible, origine, true); err != nil {
		// Sans cette ligne, une reprise contrôle la cible comme avant le réglage (plus stricte) : elle ne perd rien.
		slog.WarnContext(ctx, "replay3dmove: réglage posé, marqueur non mis à jour", "cible", cible, "err", err)
	}
	return rap, finirRetrait(ctx, origine, cible, inv)
}

// reprendreRetrait finit un déplacement dont le réglage est déjà posé sur cible : l'origine, lue dans le marqueur,
// n'a pas été retirée. Sans reprise demandée ou sans marqueur, le dossier est simplement déjà là.
func reprendreRetrait(ctx context.Context, cible string, dep Dependances, reprise bool) (Rapport, error) {
	rap := Rapport{Reprise: true, RetraitSeul: true}
	marque, reglagePose, err := lireMarqueur(cible)
	if err != nil || !reprise {
		if err == nil {
			return rap, fmt.Errorf("%w : %s attend la fin d'un déplacement (retrait de l'origine %s) : relancer avec --resume",
				ErrDejaIci, cible, marque)
		}
		return rap, fmt.Errorf("%w : %s", ErrDejaIci, cible)
	}
	origine := filepath.Clean(marque)
	if err := dep.controlerDossiers(origine, cible); err != nil {
		return rap, err
	}
	if err := controlerParente(origine, cible); err != nil {
		return rap, err
	}
	if err := refuserSiSceneOuverte(dep.Presence, origine, cible); err != nil {
		return rap, err
	}
	inv, err := inventorier(origine, dep.Anciens)
	if err != nil {
		return rap, err
	}
	rap.Fichiers, rap.Octets, rap.Anciens = len(inv.fichiers), inv.octets, inv.anciens
	// Réglage posé : la copie a été vérifiée avant, et la cible est en service depuis (l'application a pu retirer ou
	// reconstruire des fichiers) ; l'inclusion de l'origine ne se rejoue pas. Sans cette marque (arrêt avant le
	// réglage, marqueur d'une ancienne version), la cible doit encore contenir tout ce que l'origine va perdre.
	if !reglagePose {
		if err := verifier(cible, inv, false); err != nil {
			return rap, err
		}
	}
	return rap, finirRetrait(ctx, origine, cible, inv)
}

// finirRetrait retire l'origine puis le marqueur. Le marqueur reste tant que l'origine n'est pas retirée : il permet
// de relancer le retrait.
func finirRetrait(ctx context.Context, origine, cible string, inv inventaire) error {
	if err := retirerOrigine(ctx, origine, inv); err != nil {
		return fmt.Errorf("replay3dmove: réglage posé, origine %s non retirée (relancer avec --resume): %w", origine, err)
	}
	if err := os.Remove(filepath.Join(cible, marqueurDeplacement)); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("replay3dmove: marqueur de déplacement: %w", err)
	}
	return nil
}

// poserMarqueur crée la cible au besoin et y écrit le marqueur du déplacement depuis origine.
func poserMarqueur(cible, origine string) error {
	if err := os.MkdirAll(cible, 0o755); err != nil { //nolint:gosec // dossier de données, lisible par l'utilisateur
		return fmt.Errorf("replay3dmove: dossier cible %s: %w", cible, err)
	}
	return ecrireMarqueur(cible, origine, false)
}

// ecrireMarqueur écrit le marqueur : l'origine, et [marqueReglagePose] une fois le réglage posé.
func ecrireMarqueur(cible, origine string, reglagePose bool) error {
	contenu := filepath.Clean(origine)
	if reglagePose {
		contenu += "\n" + marqueReglagePose
	}
	if err := os.WriteFile(filepath.Join(cible, marqueurDeplacement), []byte(contenu), 0o644); err != nil { //nolint:gosec // lisible par l'utilisateur
		return fmt.Errorf("replay3dmove: marqueur de déplacement: %w", err)
	}
	return nil
}

// lireMarqueur rend l'origine inscrite au marqueur de cible et si le réglage était posé ; une erreur quand il n'y a
// pas de marqueur.
func lireMarqueur(cible string) (origine string, reglagePose bool, err error) {
	brut, err := os.ReadFile(filepath.Join(cible, marqueurDeplacement)) //nolint:gosec // chemin composé ici
	if err != nil {
		return "", false, err
	}
	premiere, reste, _ := strings.Cut(string(brut), "\n")
	return strings.TrimSpace(premiere), strings.TrimSpace(reste) == marqueReglagePose, nil
}

// deplacementEnCours dit si cible porte le marqueur d'un déplacement depuis origine.
func deplacementEnCours(cible, origine string) bool {
	marque, _, err := lireMarqueur(cible)
	return err == nil && titlePkg.SameRoot(marque, origine)
}

// refuserSiSceneOuverte rend [ErrSceneOuverte] si une scène tient l'origine ou la cible, dans ce serveur ou dans un
// autre. Une présence qui ne se lit pas refuse aussi : sans elle, rien ne dit que la scène est fermée.
func refuserSiSceneOuverte(presence port.Scene3DPresence, origine, cible string) error {
	if err := refuserSceneSur(presence, "l'origine", origine); err != nil {
		return err
	}
	return refuserSceneSur(presence, "la cible", cible)
}

// refuserSceneSur rend [ErrSceneOuverte] si une scène tient le dossier dir (role le nomme dans le message).
func refuserSceneSur(presence port.Scene3DPresence, role, dir string) error {
	tenue, err := presence(dir)
	if err != nil {
		return fmt.Errorf("replay3dmove: présence des scènes sur %s (%s) illisible: %w", role, dir, err)
	}
	if tenue {
		return fmt.Errorf("%w sur %s (%s) : fermer l'application ou le serveur qui l'utilise", ErrSceneOuverte, role, dir)
	}
	return nil
}
