package mappings

// loader_replay_labels_vehicles.go — LES FAMILLES DE CHASSIS DE VEHICULE ET LEUR NOM.
//
// UN VEHICULE DE LA PARTIE (`kind` absent, `sprite = true`) : la cle de famille est un identifiant
// (`banshee`, `warthog_gauss`), pas un nom a afficher. Son libelle porte le nom du jeu dans chaque
// langue, la plupart en anglais, quelques-uns traduits (Apparition, Pelican) ; sans entree, le
// client retombe sur la cle.
//
// UNE FAMILLE QUI N EST PAS UN VEHICULE porte en plus sa nature. La TOURELLE AUTOMATIQUE BANNIE
// (`tourelle_auto_bannie`, chassis `0x038df01a`) est un ELEMENT DE CARTE — decision utilisateur
// du 2026-09-14, « ce sont des elements de la map » : un objet qui interdit la sortie de la zone
// de jeu, immobile, que personne ne conduit. Son nom n est pas un nom propre repris du jeu mais
// une DESCRIPTION, donc il se traduit ; et sa NATURE doit traverser jusqu au client, qui la
// dessine par un pictogramme dedie au lieu du marqueur neutre des chassis non resolus.
//
// DEPUIS LE 2026-09-24 (retours du rejeu, lot M6.2), UNE SECONDE EXCEPTION : la TOURELLE FIXE
// (`tourelle_fixe`, chassis `0x3a8060e2`, Takamanohara), un poste de tir pose par la carte et
// OCCUPE par les joueurs. Son nom est aussi une description, et sa nature (`fixed_turret`) dit au
// client de la dessiner par le pictogramme de tourelle tout en laissant son occupant embarquer.
//
// LES DEUX CHAMPS SONT DONC INDISSOCIABLES : le libelle bilingue (jamais en dur cote Go, regle 1
// du depot) et le `kind`, qui est ce que le document publie pour que le web sache de quoi il
// s agit sans connaitre la famille.
//
// `sprite` DIT SI UN ASSET EST SERVI POUR CETTE FAMILLE, et c est le POINT D EXTENSION du jour ou
// l utilisateur en fournira un : passer `sprite` a `true` et deposer le PNG dans
// `static/vehicles-assets/{slug}/replay/` avec sa ligne d `index.json` suffit — aucune ligne de
// Go ne change. A `false`, le service ne compose AUCUNE URL (cf. `replay_vehicle_labels.go`) :
// une URL morte ferait un 404 par match, et le client ne saurait pas distinguer « pas encore
// charge » de « aucun asset ».

import (
	"fmt"
	"sort"
	"strings"

	"levelup/go-api/internal/i18n"
)

// vehicleFamilyEntry — une ligne de [[vehicle_families]].
type vehicleFamilyEntry struct {
	Family string    `toml:"family"`
	Label  i18n.Text `toml:"label"`
	Kind   string    `toml:"kind"`
	Sprite bool      `toml:"sprite"`
}

// VehicleFamilyKindMapElement — la NATURE d un ELEMENT DE CARTE : un objet de la carte, pas un
// vehicule de la partie, qui ne porte JAMAIS d occupant.
//
// C EST UNE VALEUR PUBLIEE (elle traverse le document jusqu au client), donc ANGLAISE comme
// toutes les enumerations du contrat de rejeu (`unknown`, `deployed`, `event`/`mixed`/`gap`) —
// meme raison qu au 2026-09-02 : une valeur francaise couterait un changement de contrat apres
// backfill.
const VehicleFamilyKindMapElement = "map_element"

// VehicleFamilyKindFixedTurret — la NATURE d une TOURELLE FIXE posee par la carte et qu un joueur
// OCCUPE (retours du rejeu, lot M6.2, 2026-09-24 : les tourelles gatling / mortier de
// Takamanohara, information de l utilisateur). Elle se dessine comme un element de carte faute
// d asset (le pictogramme de tourelle), mais c est un poste de tir de la partie : ses occupants
// sont publies et leur pion embarque, a l inverse de `map_element`.
const VehicleFamilyKindFixedTurret = "fixed_turret"

// vehicleFamilyKinds — liste FERMEE, meme doctrine que `equipmentKinds` et `shotTintKinds` : une
// valeur libre ferait tomber le client sur son rendu neutre EN SILENCE, ce qui est
// indistinguable d une famille volontairement non qualifiee.
var vehicleFamilyKinds = map[string]bool{
	VehicleFamilyKindMapElement:  true,
	VehicleFamilyKindFixedTurret: true,
}

// VehicleFamily — ce que le titre DIT d une famille de chassis : son nom dans chaque langue,
// sa nature, et si un asset est servi pour elle.
type VehicleFamily struct {
	// Family est la cle stable publiee par le document (`VehicleTrack.family`).
	Family string
	// Label : le libelle affichable. Chaque langue `required` est obligatoire (meme regle que
	// `ReplayLabel` : quand aucun nom officiel n existe dans une langue, le fichier y met le
	// EN — jamais de traduction inventee).
	Label i18n.Text
	// Kind est la NATURE publiee, dans `vehicleFamilyKinds` ; vide pour un vehicule de la partie.
	Kind string
	// Sprite dit qu un asset est servi pour cette famille sous
	// `static/vehicles-assets/{slug}/replay/{family}.png`.
	Sprite bool
}

// VehicleFamilies retourne les familles declarees par le titre, keyees par famille (copie).
// nil-safe. Vide = le titre n en declare aucune : le client affiche alors la cle de famille.
func (s *ReplayLabelSet) VehicleFamilies() map[string]VehicleFamily {
	if s == nil || len(s.vehicleFamilies) == 0 {
		return nil
	}
	out := make(map[string]VehicleFamily, len(s.vehicleFamilies))
	for k, v := range s.vehicleFamilies {
		out[k] = v
	}
	return out
}

// parseVehicleFamilies valide la table [[vehicle_families]].
//
// STRICTE ET TOUT-OU-RIEN, comme le reste du fichier : une famille a moitie declaree (libelle
// vide, nature inventee) produirait un rendu neutre qu on ne saurait pas distinguer d une
// famille non declaree.
func parseVehicleFamilies(path string, entries []vehicleFamilyEntry) (map[string]VehicleFamily, error) {
	if len(entries) == 0 {
		return nil, nil
	}
	out := make(map[string]VehicleFamily, len(entries))
	for i, e := range entries {
		fam := strings.TrimSpace(e.Family)
		if fam == "" {
			return nil, fmt.Errorf("%s: [[vehicle_families]] #%d sans `family`", path, i)
		}
		if _, dup := out[fam]; dup {
			return nil, fmt.Errorf("%s: [[vehicle_families]] famille %q declaree deux fois", path, fam)
		}
		label := e.Label.Trimmed()
		if err := label.Validate(); err != nil {
			return nil, fmt.Errorf("%s: [[vehicle_families]] %q — `label` : %w", path, fam, err)
		}
		kind := strings.TrimSpace(e.Kind)
		if kind == "" && !e.Sprite {
			// Un vehicule de la partie se dessine par son sprite : le service en compose l URL
			// sans nature declaree, `sprite = false` mentirait.
			return nil, fmt.Errorf("%s: [[vehicle_families]] %q — sans `kind`, `sprite` doit valoir true",
				path, fam)
		}
		if kind != "" && !vehicleFamilyKinds[kind] {
			return nil, fmt.Errorf("%s: [[vehicle_families]] %q — `kind` %q hors de la liste fermee %v",
				path, fam, e.Kind, vehicleFamilyKindsTriees())
		}
		out[fam] = VehicleFamily{Family: fam, Label: label, Kind: kind, Sprite: e.Sprite}
	}
	return out, nil
}

// vehicleFamilyKindsTriees rend les natures admises, triees — un message d erreur dont l ordre
// change d une execution a l autre ne se compare pas en test.
func vehicleFamilyKindsTriees() []string {
	out := make([]string, 0, len(vehicleFamilyKinds))
	for k := range vehicleFamilyKinds {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
