package mappings

import (
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"
)

const weaponHeadsDoc = `
[meta]
title_slug     = "halo_infinite"
schema_version = 1

[weapons]
hinf_br75   = { en = "BR75", fr = "BR75" }
hinf_needler = { en = "Needler", fr = "Needler" }

[weapons_without_head]
keys = ["hinf_needler", "0xF5C335DFE7232C0B"]
`

func TestLoadWeaponNames_ListeDesArmesSansTete(t *testing.T) {
	set, err := LoadWeaponNamesFromBytes("weapon_names.toml", []byte(weaponHeadsDoc))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if !set.WithoutHeadDeclared() {
		t.Fatal("liste déclarée attendue")
	}
	got := set.WithoutHead()
	if len(got) != 2 || !got["hinf_needler"] || !got["0xF5C335DFE7232C0B"] || got["hinf_br75"] {
		t.Errorf("liste = %v", got)
	}
	got["hinf_br75"] = true // la liste rendue est une copie
	if set.WithoutHead()["hinf_br75"] {
		t.Error("WithoutHead doit rendre une copie")
	}
}

func TestLoadWeaponNames_ListeNonDeclareeOuVide(t *testing.T) {
	base := strings.Split(weaponHeadsDoc, "[weapons_without_head]")[0]
	set, err := LoadWeaponNamesFromBytes("weapon_names.toml", []byte(base))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if set.WithoutHeadDeclared() || set.WithoutHead() != nil {
		t.Error("table absente : liste non déclarée et nil attendus")
	}
	empty, err := LoadWeaponNamesFromBytes("weapon_names.toml", []byte(base+"[weapons_without_head]\nkeys = []\n"))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if !empty.WithoutHeadDeclared() || len(empty.WithoutHead()) != 0 {
		t.Error("table vide : liste déclarée et vide attendues (toutes les armes sont à tête)")
	}
	var nilSet *WeaponNameSet
	if nilSet.WithoutHeadDeclared() || nilSet.WithoutHead() != nil {
		t.Error("un set nil ne déclare rien")
	}
}

func TestLoadWeaponNames_ListeDesArmesSansTeteInvalide(t *testing.T) {
	base := strings.Split(weaponHeadsDoc, "[weapons_without_head]")[0]
	for name, keys := range map[string]string{
		"clé absente de [weapons]":    `["hinf_inconnue"]`,
		"doublon":                     `["hinf_needler", "hinf_needler"]`,
		"clé vide":                    `[""]`,
		"identifiant en minuscules":   `["0xf5c335dfe7232c0b"]`,
		"identifiant trop court":      `["0xF5C3"]`,
		"clé avec des espaces autour": `[" hinf_needler"]`,
	} {
		if _, err := LoadWeaponNamesFromBytes("weapon_names.toml", []byte(base+"[weapons_without_head]\nkeys = "+keys+"\n")); err == nil {
			t.Errorf("%s : erreur attendue", name)
		}
	}
}

func repoRootForWeaponHeads() string {
	_, thisFile, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(thisFile), "..", "..", "..", "..", "..")
}

// La liste figée de Halo Infinite est celle de la mesure sur le parc : les 11 armes à tête n'y sont pas, et
// les armes sans tête y sont.
func TestWeaponHeads_HaloInfiniteListeFigee(t *testing.T) {
	set, err := LoadWeaponNamesInDir(filepath.Join(repoRootForWeaponHeads(), "config", "titles", "halo_infinite", "mappings"))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if !set.WithoutHeadDeclared() {
		t.Fatal("halo_infinite sert la part des têtes : la liste des armes sans tête doit être déclarée")
	}
	got := set.WithoutHead()
	for _, k := range []string{
		"hinf_br75", "hinf_sidekick", "hinf_s7_sniper", "hinf_bandit", "hinf_vestige_carbine", "hinf_vk78_commando",
		"hinf_shock_rifle", "hinf_mangler", "hinf_ma40_ar", "hinf_stalker_rifle", "hinf_skewer",
		"hinf_ma5k_avenger", "0xF5C335DFE7232C0B",
	} {
		if got[k] {
			t.Errorf("%s est à tête : il ne figure pas dans la liste des armes sans tête", k)
		}
	}
	want := []string{
		"hinf_cindershot", "hinf_cqs48_bulldog", "hinf_disruptor", "hinf_fuel_rod_spnkr",
		"hinf_gravity_hammer", "hinf_heatwave", "hinf_hydra", "hinf_m41_spnkr", "hinf_mutilator",
		"hinf_needler", "hinf_plasma_pistol", "hinf_pulse_carbine", "hinf_ravager", "hinf_sentinel_beam",
	}
	var have []string
	for k := range got {
		have = append(have, k)
	}
	sort.Strings(have)
	if strings.Join(have, ",") != strings.Join(want, ",") {
		t.Errorf("liste figée = %v, attendu %v", have, want)
	}
}

// Un titre qui sert la part des têtes (capability fine film.weapon_head_hits) déclare la liste de ses armes
// sans tête : sans elle, toutes ses armes seraient à tête sans que personne l'ait décidé.
func TestWeaponHeads_TitreAvecTetesDeclareSaListe(t *testing.T) {
	root := repoRootForWeaponHeads()
	dirs, err := os.ReadDir(filepath.Join(root, "config", "titles"))
	if err != nil {
		t.Fatalf("config/titles: %v", err)
	}
	for _, d := range dirs {
		if !d.IsDir() {
			continue
		}
		mdir := filepath.Join(root, "config", "titles", d.Name(), "mappings")
		caps, err := LoadCapabilitiesFromFile(filepath.Join(mdir, "capabilities.toml"))
		if err != nil {
			continue // titre sans capabilities.toml : rien ne s'y déclare
		}
		status, _ := caps.Status("film.weapon_head_hits")
		if status != "supported" && status != "degraded" {
			continue
		}
		set, err := LoadWeaponNamesInDir(mdir)
		if err != nil {
			t.Errorf("%s : sert les têtes mais son fichier des noms d'armes ne se charge pas : %v", d.Name(), err)
			continue
		}
		if !set.WithoutHeadDeclared() {
			t.Errorf("%s : sert les têtes sans déclarer [weapons_without_head] dans weapon_names.toml", d.Name())
		}
	}
}

// Le registre charge la liste de chaque titre : Halo Infinite la déclare, Halo 5 (sans têtes) non, et un titre
// sans weapon_names.toml n'a aucun set.
func TestRegistry_ListeDesArmesSansTeteParTitre(t *testing.T) {
	reg := NewRegistry()
	if errs := reg.LoadFromConfigDir(repoRootForWeaponHeads(), []string{"halo_infinite", "halo_5", "synthetic_title_b"}, nil); len(errs) > 0 {
		t.Fatalf("chargement : %v", errs)
	}
	hi, ok := reg.GetWeaponNames("halo_infinite")
	if !ok || !hi.WithoutHeadDeclared() || !hi.WithoutHead()["hinf_needler"] {
		t.Errorf("halo_infinite : ok=%v, liste=%v", ok, hi.WithoutHead())
	}
	if h5, ok := reg.GetWeaponNames("halo_5"); ok && h5.WithoutHeadDeclared() {
		t.Error("halo_5 n'a pas de têtes : aucune liste attendue")
	}
	if _, ok := reg.GetWeaponNames("synthetic_title_b"); ok {
		t.Error("synthetic_title_b n'a pas de weapon_names.toml : aucun set attendu")
	}
}
