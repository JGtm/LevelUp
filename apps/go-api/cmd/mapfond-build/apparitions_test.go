package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"levelup/go-api/internal/mapfondsidecar"

	"github.com/JGtm/halo-infinite-film-decoder/replay"

	"github.com/JGtm/halo-infinite-map-images/himap"

	"github.com/JGtm/halo-infinite-files-reader/mapvar"
)

// objetEssai : un objet de variante au type donné, posé en (x, y, z) et tourné vers (fx, fy).
func objetEssai(flags uint8, x, y, z, fx, fy float64) mapvar.Object {
	return mapvar.Object{Flags: flags, Pos: mapvar.Vec3{X: x, Y: y, Z: z}, Forward: mapvar.Vec3{X: fx, Y: fy}}
}

// Seuls les objets de type « point d'apparition de joueur » deviennent des points, dans l'ordre de la
// variante ; le cap est celui de atan2(Y, X) en degrés, ramené dans [0, 360[ (0 = +X, 90 = +Y).
func TestApparitionsDeVarianteGardeLesPointsDeJoueur(t *testing.T) {
	objets := []mapvar.Object{
		objetEssai(3, 9, 9, 9, 1, 0), // pas un point d'apparition
		objetEssai(typeObjetApparitionJoueur, 1, 2, 3, 0, 1),
		objetEssai(typeObjetApparitionJoueur, -4.5, 0.25, 1.5, -1, 0),
		objetEssai(typeObjetApparitionJoueur, 0, 0, 0, 0, -1),
		objetEssai(typeObjetApparitionJoueur, 5, 5, 5, 1, 0),
		objetEssai(0, 7, 7, 7, 0, 1), // pas un point d'apparition
	}
	attendu := []mapfondsidecar.MapBackgroundSpawn{
		{X: 1, Y: 2, Z: 3, H: 90},
		{X: -4.5, Y: 0.25, Z: 1.5, H: 180},
		{X: 0, Y: 0, Z: 0, H: 270},
		{X: 5, Y: 5, Z: 5, H: 0},
	}
	got := apparitionsDeVariante(objets)
	if len(got) != len(attendu) {
		t.Fatalf("%d points, attendu %d : %+v", len(got), len(attendu), got)
	}
	for i := range attendu {
		if got[i] != attendu[i] {
			t.Errorf("point %d = %+v, attendu %+v", i, got[i], attendu[i])
		}
	}
}

// Le cap qui s'arrondit à 360 est rendu 0 (même angle) : l'intervalle est semi-ouvert. Positions au
// millimètre, cap au centième de degré : la précision qu'un sidecar relu à la main garde lisible.
func TestApparitionsDeVarianteArrondit(t *testing.T) {
	// atan2(-1e-6, 1) = -5,7e-5 degrés : 360 - 5,7e-5 s'arrondit à 360,00.
	got := apparitionsDeVariante([]mapvar.Object{objetEssai(typeObjetApparitionJoueur, 1.23456, -2.34567, 0.0004, 1, -1e-6)})
	if len(got) != 1 {
		t.Fatalf("points = %+v", got)
	}
	if got[0].H != 0 {
		t.Errorf("cap = %v, attendu 0 (jamais 360)", got[0].H)
	}
	if got[0].X != 1.235 || got[0].Y != -2.346 || got[0].Z != 0 {
		t.Errorf("position = %+v, attendu 1.235, -2.346, 0 (millimètre)", got[0])
	}
}

// Une variante sans point d'apparition ne donne aucun point (jamais une liste vide qui s'écrirait).
func TestApparitionsDeVarianteSansPoint(t *testing.T) {
	if got := apparitionsDeVariante([]mapvar.Object{objetEssai(3, 1, 1, 1, 1, 0)}); got != nil {
		t.Errorf("points = %+v, attendu nil", got)
	}
	if got := apparitionsDeVariante(nil); got != nil {
		t.Errorf("points = %+v, attendu nil", got)
	}
}

func apparitionsEssai() []mapfondsidecar.MapBackgroundSpawn {
	return []mapfondsidecar.MapBackgroundSpawn{{X: 1, Y: 2, Z: 3, H: 90}, {X: -4, Y: 5, Z: 0, H: 225.5}}
}

// -apparitions-seul n'ajoute au sidecar que son champ `spawns` : tout le reste (fond, calage, plan, image
// plan, statistiques, date) reste identique à l'octet, et l'image du fond n'est pas réécrite.
func TestRefaitLesApparitionsNeChangeQueLeChamp(t *testing.T) {
	dir := t.TempDir()
	avant := publieUnFondEssai(t, dir)
	fondAvant, err := os.ReadFile(filepath.Join(dir, "carte.png"))
	if err != nil {
		t.Fatal(err)
	}
	e := &environnement{sortieDir: dir}
	var b bilanSeul
	c := cible{cle: "carte", noms: []string{"Carte"}, apparitions: apparitionsEssai()}
	if err := e.refaitLesApparitions(context.Background(), c, &b); err != nil {
		t.Fatalf("refaitLesApparitions : %v", err)
	}
	chemin := filepath.Join(dir, "carte.json")
	apres, err := mapfondsidecar.Load(chemin)
	if err != nil {
		t.Fatal(err)
	}
	if len(apres.Spawns) != 2 || apres.Spawns[1].H != 225.5 {
		t.Errorf("points = %+v", apres.Spawns)
	}
	if !bytes.Equal(sansLesApparitions(t, chemin), avant) {
		t.Error("un autre champ du sidecar a changé")
	}
	if fondApres, _ := os.ReadFile(filepath.Join(dir, "carte.png")); !bytes.Equal(fondApres, fondAvant) {
		t.Error("l'image du fond a changé")
	}
	if len(b.Bilans) != 1 || b.Bilans[0].Suivi.Action != actionApparitionsSeul {
		t.Errorf("bilans = %+v", b.Bilans)
	}
}

// sansLesApparitions rend le sidecar `chemin` réécrit sans son champ `spawns`.
func sansLesApparitions(t *testing.T, chemin string) []byte {
	t.Helper()
	s, err := mapfondsidecar.Load(chemin)
	if err != nil {
		t.Fatal(err)
	}
	s.Spawns = nil
	copie := filepath.Join(t.TempDir(), "copie.json")
	if err := mapfondsidecar.Write(copie, *s); err != nil {
		t.Fatal(err)
	}
	octets, err := os.ReadFile(copie)
	if err != nil {
		t.Fatal(err)
	}
	return octets
}

// Une variante sans point retire ceux d'un sidecar précédent : le sidecar redevient celui d'avant le champ.
func TestRefaitLesApparitionsSansPointRetireLeChamp(t *testing.T) {
	dir := t.TempDir()
	avant := publieUnFondEssai(t, dir)
	e := &environnement{sortieDir: dir}
	var b bilanSeul
	ctx := context.Background()
	if err := e.refaitLesApparitions(ctx, cible{cle: "carte", apparitions: apparitionsEssai()}, &b); err != nil {
		t.Fatal(err)
	}
	if err := e.refaitLesApparitions(ctx, cible{cle: "carte"}, &b); err != nil {
		t.Fatal(err)
	}
	apres, err := os.ReadFile(filepath.Join(dir, "carte.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(apres, avant) {
		t.Errorf("le sidecar n'est pas revenu à celui d'avant :\n%s", apres)
	}
}

// Une carte sans sidecar est laissée intacte : l'erreur satisfait os.ErrNotExist, rien n'est écrit.
func TestRefaitLesApparitionsSansSidecarLaisseLaCarteIntacte(t *testing.T) {
	dir := t.TempDir()
	e := &environnement{sortieDir: dir}
	var b bilanSeul
	err := e.refaitLesApparitions(context.Background(), cible{cle: "carte", apparitions: apparitionsEssai()}, &b)
	if !errors.Is(err, os.ErrNotExist) {
		t.Errorf("erreur = %v, attendu os.ErrNotExist", err)
	}
	if entrees, _ := os.ReadDir(dir); len(entrees) != 0 {
		t.Errorf("%d fichier(s) écrit(s) pour une carte sans sidecar", len(entrees))
	}
}

// Une carte Forge dont la variante est absente de l'outillage est laissée intacte : son sidecar n'est pas
// réécrit (une carte native sans variante lisible l'est aussi : apparitions_natives_test.go).
func TestAjouteLesApparitionsLaisseIntacteUneCarteSansVariante(t *testing.T) {
	if len(himap.CartesForge) == 0 {
		t.Skip("aucune carte Forge declaree")
	}
	carte := himap.CartesForge[0]
	sortie := t.TempDir()
	contenu := []byte(`{"schemaVersion":1,"module":"x","image":"x.webp","source":"t","generatedAt":"2026-08-12T23:00:51.9204482Z","style":"encre","calibration":{"metersPerPixel":1,"originX":0,"originY":0,"widthPx":1,"heightPx":1,"convention":"c"},"stats":{}}`)
	chemin := filepath.Join(sortie, carte.MapID+".json")
	if err := os.WriteFile(chemin, contenu, 0o644); err != nil {
		t.Fatal(err)
	}
	catalogue := &replay.MapObjectivesCatalog{Maps: map[string]replay.MapObjectivesEntry{carte.MapID: {MapID: carte.MapID, Module: "m"}}}
	e := &environnement{repoRoot: t.TempDir(), sortieDir: sortie, catalogue: catalogue, filtre: map[string]bool{carte.MapID: true}, sansNatives: true}

	b := e.ajouteApparitions(context.Background())
	if b.Ajoutes != 0 || b.Echecs != 0 || len(b.SansBlob) != 1 {
		t.Fatalf("bilan = %+v, attendu une carte laissée intacte et rien d'autre", b)
	}
	apres, err := os.ReadFile(chemin)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(apres, contenu) {
		t.Errorf("le sidecar d'une carte sans variante a été réécrit :\n%s", apres)
	}
}

// Une cuisson complète écrit les points de sa carte dans le même geste que le fond : une recuisson ne
// les perd pas.
func TestEcritSidecarPorteLesApparitions(t *testing.T) {
	dir := t.TempDir()
	e := &environnement{sortieDir: dir, style: himap.StyleFondParDefaut, reglages: &reglagesFond{Cartes: map[string]reglageCarte{}}}
	cal := himap.CalageFond{MetresParPixel: 0.1, Largeur: 3, Hauteur: 3}
	c := cible{cle: "carte", apparitions: apparitionsEssai()}
	if err := e.ecritSidecar(context.Background(), c, himap.BilanCuisson{}, cal, annexesFond{}); err != nil {
		t.Fatal(err)
	}
	s, err := mapfondsidecar.Load(filepath.Join(dir, "carte.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Spawns) != 2 || s.Spawns[0].H != 90 {
		t.Errorf("points = %+v", s.Spawns)
	}
}
