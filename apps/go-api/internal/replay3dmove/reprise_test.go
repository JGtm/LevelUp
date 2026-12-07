package replay3dmove

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// retraitRate simule un retrait de l'origine qui échoue sur les fichiers de `bloques` (fichier tenu ouvert par un
// autre programme, par exemple) et rend la restauration du retrait normal.
func retraitRate(t *testing.T, bloques ...string) {
	t.Helper()
	avant := supprimer
	supprimer = func(chemin string) error {
		for _, rel := range bloques {
			if strings.HasSuffix(filepath.ToSlash(chemin), "/"+rel) {
				return errors.New("fichier utilisé par un autre processus")
			}
		}
		return avant(chemin)
	}
	t.Cleanup(func() { supprimer = avant })
}

// Un retrait de l'origine raté, puis l'application tourne sur la cible (elle retire une carte, en reconstruit une
// autre) : la reprise finit le retrait. Le réglage est posé depuis la fin de la copie vérifiée ; ce que l'application
// a changé depuis dans la cible n'est pas une copie incomplète.
func TestDeplacer_RepriseDuRetraitApresUnRetraitRateEtUneCibleModifiee(t *testing.T) {
	sansRenommage(t)
	origine, cible := dossier3D(t), filepath.Join(t.TempDir(), "commun")
	e := nouvelEssai(t)

	retraitRate(t, "maps/a.glb", "weapons/w.bin")
	_, err := Deplacer(t.Context(), origine, cible, e.dep, false)
	if err == nil || !strings.Contains(err.Error(), "--resume") {
		t.Fatalf("retrait raté : %v, attendu une erreur qui conseille --resume", err)
	}
	if len(e.reglage) != 1 || e.reglage[0] != cible {
		t.Fatalf("le réglage doit être posé sur la cible avant le retrait : %v", e.reglage)
	}
	if !existe(filepath.Join(origine, "maps", "a.glb")) || !existe(filepath.Join(origine, "weapons", "w.bin")) {
		t.Fatal("les fichiers bloqués devraient rester à l'origine")
	}
	supprimer = os.Remove // le blocage est levé avant la reprise

	// L'application a tourné sur la cible : une carte retirée, une autre reconstruite à une autre taille.
	if err := os.Remove(filepath.Join(cible, "maps", "a.glb")); err != nil {
		t.Fatal(err)
	}
	poser(t, cible, "weapons/w.bin", "reconstruit, plus court")

	rap, err := Deplacer(t.Context(), cible, cible, e.dep, true)
	if err != nil {
		t.Fatalf("reprise : %v", err)
	}
	if !rap.RetraitSeul {
		t.Error("le rapport devrait dire que seul le retrait a été fini")
	}
	for _, rel := range []string{"maps/a.glb", "weapons/w.bin"} {
		if existe(filepath.Join(origine, filepath.FromSlash(rel))) {
			t.Errorf("%s est resté à l'origine", rel)
		}
	}
	verifierSansMarqueur(t, cible)
	// Ce que l'application a fait de la cible n'est pas défait.
	if existe(filepath.Join(cible, "maps", "a.glb")) || contenu(t, filepath.Join(cible, "weapons", "w.bin")) != "reconstruit, plus court" {
		t.Error("la reprise ne doit pas toucher à la cible")
	}
}
