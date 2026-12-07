package replay3dmove

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestDeplacer_CompletParRenommage(t *testing.T) {
	origine, cible := dossier3D(t), filepath.Join(t.TempDir(), "commun")
	e := nouvelEssai(t)
	rap, err := Deplacer(t.Context(), origine, cible, e.dep, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(e.reglage) != 1 || e.reglage[0] != cible {
		t.Fatalf("réglage = %v, attendu une pose sur %s", e.reglage, cible)
	}
	verifierCible(t, cible)
	verifierSansMarqueur(t, cible)
	verifierOrigineRetiree(t, origine)
	if rap.Fichiers != len(fichiersCopiables) || rap.Renommes == 0 || rap.Copies != 0 {
		t.Errorf("rapport = %+v", rap)
	}
	if got := strings.Join(rap.Anciens, ","); got != "levelup-index.json,levelup-queue.json" && got != "levelup-queue.json,levelup-index.json" {
		t.Errorf("anciens signalés = %q", got)
	}
}

func TestDeplacer_UneOrigineVideeDisparait(t *testing.T) {
	origine := filepath.Join(t.TempDir(), "replay3d")
	poser(t, origine, "maps/a.glb", "x")
	cible := filepath.Join(t.TempDir(), "commun")
	if _, err := Deplacer(t.Context(), origine, cible, nouvelEssai(t).dep, false); err != nil {
		t.Fatal(err)
	}
	if existe(origine) {
		t.Error("l'origine, vidée, devrait disparaître")
	}
}

func TestDeplacer_VolumesDistinctsParCopie(t *testing.T) {
	sansRenommage(t)
	origine, cible := dossier3D(t), filepath.Join(t.TempDir(), "commun")
	ancien := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	if err := os.Chtimes(filepath.Join(origine, "maps", "a.glb"), ancien, ancien); err != nil {
		t.Fatal(err)
	}
	e := nouvelEssai(t)
	// Le réglage se pose APRÈS la copie complète et AVANT le retrait de l'origine.
	e.dep.Enregistrer = func(dossier string) error {
		verifierCible(t, dossier)
		verifierOrigineIntacte(t, origine)
		e.reglage = append(e.reglage, dossier)
		return nil
	}
	rap, err := Deplacer(t.Context(), origine, cible, e.dep, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(e.reglage) != 1 {
		t.Fatalf("réglage posé %d fois", len(e.reglage))
	}
	if rap.Renommes != 0 || rap.Copies != len(fichiersCopiables) {
		t.Errorf("renommés = %d, copiés = %d, attendu 0 et %d", rap.Renommes, rap.Copies, len(fichiersCopiables))
	}
	verifierCible(t, cible)
	verifierSansMarqueur(t, cible)
	verifierOrigineRetiree(t, origine)
	if got := contenu(t, filepath.Join(cible, "maps", "a.glb")); got != strings.Repeat("carte", 100) {
		t.Error("contenu copié différent")
	}
	info, err := os.Stat(filepath.Join(cible, "maps", "a.glb"))
	if err != nil || !info.ModTime().Equal(ancien) {
		t.Errorf("date de modification non conservée : %v %v", info, err)
	}
}

func TestDeplacer_InterruptionPuisReprise(t *testing.T) {
	sansRenommage(t)
	origine, cible := dossier3D(t), filepath.Join(t.TempDir(), "commun")
	e := nouvelEssai(t)

	copierAvant := copier
	var n atomic.Int32
	copier = func(de, vers string, f fichier) error {
		if n.Add(1) == 3 {
			return errors.New("disque plein")
		}
		return copierAvant(de, vers, f)
	}
	_, err := Deplacer(t.Context(), origine, cible, e.dep, false)
	copier = copierAvant
	if err == nil || !strings.Contains(err.Error(), "disque plein") {
		t.Fatalf("erreur = %v, attendu l'échec de copie", err)
	}
	if len(e.reglage) != 0 {
		t.Fatal("le réglage ne doit pas être posé sur une copie interrompue")
	}
	if !existe(filepath.Join(cible, marqueurDeplacement)) {
		t.Fatal("le marqueur de reprise manque")
	}
	verifierOrigineIntacte(t, origine)
	// Sans reprise, la cible portant le marqueur est refusée comme non vide.
	if _, err := Deplacer(t.Context(), origine, cible, e.dep, false); !errors.Is(err, ErrCibleNonVide) {
		t.Fatalf("sans --resume : %v, attendu ErrCibleNonVide", err)
	}
	rap, err := Deplacer(t.Context(), origine, cible, e.dep, true)
	if err != nil {
		t.Fatalf("reprise : %v", err)
	}
	if !rap.Reprise || rap.Deja != 2 || rap.Copies != len(fichiersCopiables)-2 {
		t.Errorf("reprise : %+v, attendu 2 fichiers déjà là et %d copiés", rap, len(fichiersCopiables)-2)
	}
	verifierCible(t, cible)
	verifierSansMarqueur(t, cible)
	verifierOrigineRetiree(t, origine)
	if len(e.reglage) != 1 {
		t.Fatalf("réglage posé %d fois, attendu une", len(e.reglage))
	}
}

func TestDeplacer_RepriseApresUnRenommagePartiel(t *testing.T) {
	// Un passage précédent a déjà renommé `maps` vers la cible : la reprise range le reste et vérifie l'inclusion.
	origine, cible := dossier3D(t), filepath.Join(t.TempDir(), "commun")
	if err := os.MkdirAll(cible, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(filepath.Join(origine, "maps"), filepath.Join(cible, "maps")); err != nil {
		t.Fatal(err)
	}
	poser(t, cible, marqueurDeplacement, origine)
	e := nouvelEssai(t)
	if _, err := Deplacer(t.Context(), origine, cible, e.dep, true); err != nil {
		t.Fatal(err)
	}
	verifierCible(t, cible)
}

func TestDeplacer_RepriseDuRetraitQuandLeReglageEstDejaPose(t *testing.T) {
	// État laissé par un arrêt après le réglage : le dossier courant est la cible, l'origine n'est pas retirée.
	sansRenommage(t)
	origine, cible := dossier3D(t), filepath.Join(t.TempDir(), "commun")
	e := nouvelEssai(t)
	inv, err := inventorier(origine, e.dep.Anciens)
	if err != nil {
		t.Fatal(err)
	}
	if err := poserMarqueur(cible, origine); err != nil {
		t.Fatal(err)
	}
	if _, err := transferer(t.Context(), origine, cible, inv); err != nil {
		t.Fatal(err)
	}
	verifierOrigineIntacte(t, origine)

	if _, err := Deplacer(t.Context(), cible, cible, e.dep, false); !errors.Is(err, ErrDejaIci) || !strings.Contains(err.Error(), "--resume") {
		t.Fatalf("sans --resume : %v, attendu ErrDejaIci qui conseille --resume", err)
	}
	rap, err := Deplacer(t.Context(), cible, cible, e.dep, true)
	if err != nil {
		t.Fatal(err)
	}
	if !rap.RetraitSeul {
		t.Error("le rapport devrait dire que seul le retrait a été fini")
	}
	verifierOrigineRetiree(t, origine)
	verifierCible(t, cible)
	verifierSansMarqueur(t, cible) // le marqueur disparaît avec le retrait de l'origine
	if len(e.reglage) != 0 {
		t.Error("la reprise du seul retrait ne repose pas le réglage")
	}
	// Plus de marqueur : la même cible est simplement « déjà là ».
	if _, err := Deplacer(t.Context(), cible, cible, e.dep, true); !errors.Is(err, ErrDejaIci) {
		t.Fatalf("après la fin : %v, attendu ErrDejaIci", err)
	}
}

func TestDeplacer_RetraitRefuseSiLaCibleEstIncomplete(t *testing.T) {
	origine, cible := dossier3D(t), filepath.Join(t.TempDir(), "commun")
	poser(t, cible, marqueurDeplacement, origine)
	if _, err := Deplacer(t.Context(), cible, cible, nouvelEssai(t).dep, true); !errors.Is(err, ErrCopieIncomplete) {
		t.Fatalf("erreur = %v, attendu ErrCopieIncomplete", err)
	}
	verifierOrigineIntacte(t, origine)
}

func TestDeplacer_RefuseUneSceneOuverte(t *testing.T) {
	for _, ouverte := range []string{"origine", "cible"} {
		t.Run(ouverte, func(t *testing.T) {
			origine, cible := dossier3D(t), filepath.Join(t.TempDir(), "commun")
			if err := os.MkdirAll(cible, 0o755); err != nil {
				t.Fatal(err)
			}
			e := nouvelEssai(t)
			e.presenceFor = func(dir string) bool {
				return (ouverte == "origine" && dir == origine) || (ouverte == "cible" && dir == cible)
			}
			if _, err := Deplacer(t.Context(), origine, cible, e.dep, false); !errors.Is(err, ErrSceneOuverte) {
				t.Fatalf("erreur = %v, attendu ErrSceneOuverte", err)
			}
			if entrees, _ := os.ReadDir(cible); len(entrees) != 0 {
				t.Errorf("un déplacement refusé a écrit dans la cible : %v", entrees)
			}
			if len(e.reglage) != 0 {
				t.Error("un déplacement refusé a posé le réglage")
			}
			verifierOrigineIntacte(t, origine)
		})
	}
}

func TestDeplacer_RefuseSiLaPresenceNeSeLitPas(t *testing.T) {
	origine, cible := dossier3D(t), filepath.Join(t.TempDir(), "commun")
	e := nouvelEssai(t)
	e.dep.Presence = func(string) (bool, error) { return false, errors.New("illisible") }
	if _, err := Deplacer(t.Context(), origine, cible, e.dep, false); err == nil || !strings.Contains(err.Error(), "illisible") {
		t.Fatalf("erreur = %v, attendu le refus d'une présence illisible", err)
	}
	if existe(cible) {
		t.Error("la cible a été créée")
	}
}

func TestDeplacer_UneSceneQuiSOuvrePendantLaCopieArreteAvantLeReglage(t *testing.T) {
	origine, cible := dossier3D(t), filepath.Join(t.TempDir(), "commun")
	e := nouvelEssai(t)
	var appels atomic.Int32
	e.dep.Presence = func(string) (bool, error) { return appels.Add(1) > 2, nil } // fermée aux deux premiers contrôles
	if _, err := Deplacer(t.Context(), origine, cible, e.dep, false); !errors.Is(err, ErrSceneOuverte) {
		t.Fatalf("erreur = %v, attendu ErrSceneOuverte", err)
	}
	if len(e.reglage) != 0 {
		t.Error("le réglage a été posé malgré la scène ouverte")
	}
	if !existe(filepath.Join(cible, marqueurDeplacement)) {
		t.Error("le marqueur doit rester : le déplacement se reprend scène fermée")
	}
}

func TestDeplacer_RefuseUneCibleNonVideEtNeToucheRien(t *testing.T) {
	origine, cible := dossier3D(t), t.TempDir()
	poser(t, cible, "autre.txt", "x")
	e := nouvelEssai(t)
	if _, err := Deplacer(t.Context(), origine, cible, e.dep, false); !errors.Is(err, ErrCibleNonVide) {
		t.Fatalf("erreur = %v, attendu ErrCibleNonVide", err)
	}
	// --resume sans marqueur n'est pas une dérogation.
	if _, err := Deplacer(t.Context(), origine, cible, e.dep, true); !errors.Is(err, ErrCibleNonVide) {
		t.Fatalf("avec --resume : %v, attendu ErrCibleNonVide", err)
	}
	if len(e.reglage) != 0 || existe(filepath.Join(cible, marqueurDeplacement)) {
		t.Error("un déplacement refusé a écrit")
	}
	verifierOrigineIntacte(t, origine)
}

func TestDeplacer_AccepteUneCibleQuiNePorteQueLeDossierDesVerrous(t *testing.T) {
	origine, cible := dossier3D(t), t.TempDir()
	poser(t, cible, ".verrous/presence-bb.lock", "")
	if _, err := Deplacer(t.Context(), origine, cible, nouvelEssai(t).dep, false); err != nil {
		t.Fatal(err)
	}
	verifierCible(t, cible)
}

func TestDeplacer_RefuseUnLienSansRienEcrire(t *testing.T) {
	origine, cible := dossier3D(t), filepath.Join(t.TempDir(), "commun")
	if err := os.Symlink(filepath.Join(origine, "maps", "a.glb"), filepath.Join(origine, "lien.glb")); err != nil {
		t.Skipf("liens symboliques indisponibles : %v", err)
	}
	if _, err := Deplacer(t.Context(), origine, cible, nouvelEssai(t).dep, false); !errors.Is(err, ErrLien) {
		t.Fatalf("erreur = %v, attendu ErrLien", err)
	}
	if existe(cible) {
		t.Error("un lien refuse le déplacement avant toute écriture : la cible ne doit pas exister")
	}
}

func TestDeplacer_RefuseLesCheminsInvalides(t *testing.T) {
	origine := dossier3D(t)
	etat := filepath.Join(t.TempDir(), "replay3d-state")
	for _, tc := range []struct{ nom, cible string }{
		{"relatif", "commun"},
		{"vide", ""},
		{"dans l'origine", filepath.Join(origine, "sous")},
		{"contenant l'origine", filepath.Dir(origine)},
		{"dossier d'état", etat},
		{"dans le dossier d'état", filepath.Join(etat, "3d")},
	} {
		t.Run(tc.nom, func(t *testing.T) {
			e := nouvelEssai(t)
			e.dep.DossierEtat = etat
			if _, err := Deplacer(t.Context(), origine, tc.cible, e.dep, false); err == nil {
				t.Fatalf("la cible %q devrait être refusée", tc.cible)
			}
			if len(e.reglage) != 0 {
				t.Error("réglage posé")
			}
			verifierOrigineIntacte(t, origine)
		})
	}
}

func TestDeplacer_UneCopieQuiNEstPasCelleDeLOrigineEstRefusee(t *testing.T) {
	sansRenommage(t)
	copierAvant := copier
	copier = func(string, string, fichier) error { return nil } // « réussit » sans rien écrire
	t.Cleanup(func() { copier = copierAvant })
	origine, cible := dossier3D(t), filepath.Join(t.TempDir(), "commun")
	e := nouvelEssai(t)
	if _, err := Deplacer(t.Context(), origine, cible, e.dep, false); !errors.Is(err, ErrCopieIncomplete) {
		t.Fatalf("erreur = %v, attendu ErrCopieIncomplete", err)
	}
	if len(e.reglage) != 0 {
		t.Error("réglage posé sur une copie non conforme")
	}
	verifierOrigineIntacte(t, origine)
}

func TestDeplacer_UnFichierEnTropALaCibleEstRefuse(t *testing.T) {
	// Un fichier arrivé dans la cible pendant la copie fausse le compte : refus avant le réglage.
	sansRenommage(t)
	copierAvant := copier
	copier = func(de, vers string, f fichier) error {
		poser(t, filepath.Dir(vers), "intrus.bin", "x")
		return copierAvant(de, vers, f)
	}
	t.Cleanup(func() { copier = copierAvant })
	origine, cible := dossier3D(t), filepath.Join(t.TempDir(), "commun")
	e := nouvelEssai(t)
	if _, err := Deplacer(t.Context(), origine, cible, e.dep, false); !errors.Is(err, ErrCopieIncomplete) {
		t.Fatalf("erreur = %v, attendu ErrCopieIncomplete (compte des fichiers)", err)
	}
	if len(e.reglage) != 0 {
		t.Error("réglage posé")
	}
}

func TestDeplacer_UneOrigineAbsenteNeDeplaceRienEtPoseLeReglage(t *testing.T) {
	origine, cible := filepath.Join(t.TempDir(), "absent"), filepath.Join(t.TempDir(), "commun")
	e := nouvelEssai(t)
	rap, err := Deplacer(t.Context(), origine, cible, e.dep, false)
	if err != nil {
		t.Fatal(err)
	}
	if rap.Fichiers != 0 || len(e.reglage) != 1 {
		t.Errorf("rapport = %+v, réglage = %v", rap, e.reglage)
	}
	if existe(filepath.Join(cible, marqueurDeplacement)) {
		t.Error("marqueur resté")
	}
}

func TestDeplacer_ReglageEnEchecLaisseLOrigineEtLeMarqueur(t *testing.T) {
	sansRenommage(t)
	origine, cible := dossier3D(t), filepath.Join(t.TempDir(), "commun")
	e := nouvelEssai(t)
	e.dep.Enregistrer = func(string) error { return errors.New("disque en lecture seule") }
	if _, err := Deplacer(t.Context(), origine, cible, e.dep, false); !errors.Is(err, ErrReglage) {
		t.Fatalf("erreur = %v, attendu ErrReglage", err)
	}
	verifierOrigineIntacte(t, origine)
	if !existe(filepath.Join(cible, marqueurDeplacement)) {
		t.Error("le marqueur doit rester tant que l'origine n'est pas retirée")
	}
}

func TestDeplacer_ContexteAnnuleArreteLaCopie(t *testing.T) {
	sansRenommage(t)
	ctx, annuler := context.WithCancel(t.Context())
	annuler()
	origine, cible := dossier3D(t), filepath.Join(t.TempDir(), "commun")
	e := nouvelEssai(t)
	if _, err := Deplacer(ctx, origine, cible, e.dep, false); !errors.Is(err, context.Canceled) {
		t.Fatalf("erreur = %v, attendu context.Canceled", err)
	}
	if len(e.reglage) != 0 {
		t.Error("réglage posé")
	}
	verifierOrigineIntacte(t, origine)
}

// Une origine qui contient autre chose que des fichiers 3D (ici les données du serveur et son dossier d'état) ne se
// déplace jamais : aucune écriture, aucun réglage, les données restent où elles sont.
func TestDeplacer_RefuseUneOrigineQuiContientLesDonnees(t *testing.T) {
	for _, tc := range []struct {
		nom             string
		etatDansDonnees bool
		donneesConnues  bool
		etatConnu       bool
	}{
		{"racine de données", true, true, false},
		{"dossier d'état seul", true, false, true},
	} {
		t.Run(tc.nom, func(t *testing.T) {
			origine := dossier3D(t)
			donnees := filepath.Join(origine, "donnees")
			etat := filepath.Join(donnees, "replay3d-state")
			base := poser(t, donnees, "titles/halo_infinite/warehouse/shared_matches_v2.duckdb", "base")
			poser(t, etat, "levelup-queue.json", "{}")
			cible := filepath.Join(t.TempDir(), "commun")
			e := nouvelEssai(t)
			if tc.donneesConnues {
				e.dep.RacineDonnees = donnees
			}
			if tc.etatConnu {
				e.dep.DossierEtat = etat
			}
			_, err := Deplacer(t.Context(), origine, cible, e.dep, false)
			if !errors.Is(err, ErrDossierProtege) {
				t.Fatalf("erreur = %v, attendu ErrDossierProtege", err)
			}
			if len(e.reglage) != 0 {
				t.Error("réglage posé")
			}
			if existe(cible) {
				t.Error("la cible ne doit pas être créée")
			}
			if !existe(base) {
				t.Error("la base des données a bougé")
			}
			verifierOrigineIntacte(t, origine)
		})
	}
}

func TestControlerDossier_RefuseCeQuiEnglobeLesDonnees(t *testing.T) {
	racine := t.TempDir()
	donnees := filepath.Join(racine, "data")
	etat := filepath.Join(donnees, "replay3d-state")
	for _, tc := range []struct {
		nom, dossier string
		refus        bool
	}{
		{"le parent des données", racine, true},
		{"la racine de données", donnees, true},
		{"le dossier d'état", etat, true},
		{"dans le dossier d'état", filepath.Join(etat, "3d"), true},
		{"le dossier par défaut, sous les données", filepath.Join(donnees, "cache", "replay3d"), false},
		{"un dossier à côté", filepath.Join(racine, "fichiers3d"), false},
	} {
		t.Run(tc.nom, func(t *testing.T) {
			err := ControlerDossier(tc.dossier, etat, donnees)
			if tc.refus != errors.Is(err, ErrDossierProtege) {
				t.Fatalf("ControlerDossier(%q) = %v, refus attendu : %v", tc.dossier, err, tc.refus)
			}
		})
	}
}
