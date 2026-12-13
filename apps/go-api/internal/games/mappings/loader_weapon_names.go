package mappings

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/pelletier/go-toml/v2"

	"levelup/go-api/internal/i18n"
)

// WeaponNameSet porte la SOURCE UNIQUE des noms d'armes affiches d'un titre,
// data-driven (config/titles/{slug}/mappings/weapon_names.toml), keyee par
// weapon_key (identifiant canonique stable du registre weapons/weapon_ids), PAS par
// le nom EN brut. La resolution d'un kill fait weapon_id -> weapon_ids -> weapon_key
// -> i18n.Text depuis ce fichier (cf. internal/platform/duckdb/weapon_resolver.go +
// games/weapons.ReconcileNameLabels qui le seede en metadata).
//
// Motivation (V72-06) : avant, 3 sources de noms se marchaient dessus (weapon_labels
// keye par nom EN, name_fr invente du registre, priorite du resolver), keyees par le
// nom EN brut — fragile (mismatch "FRAG GRENADE" vs "Frag Grenade" cote H5). Ce
// fichier unifie tout par weapon_key.
type WeaponNameSet struct {
	titleSlug     string
	schemaVersion int
	names         map[string]i18n.Text // weapon_key -> nom par langue
	// withoutHead : armes SANS tête (clé de l'arme -> vrai). nil = le fichier ne déclare pas la liste ;
	// une arme absente d'une liste déclarée est À TÊTE.
	withoutHead map[string]bool
}

// weaponNamesTOML — projection brute de weapon_names.toml.
type weaponNamesTOML struct {
	Meta metaSection `toml:"meta"`
	// Weapons : weapon_key -> nom par langue (table `{ en = "...", fr = "..." }`). Chaque
	// langue `required` de config/locales.toml est obligatoire ; quand aucun nom officiel
	// n'existe dans une langue, le fichier y met le nom EN (jamais de traduction inventee,
	// decision V72-06).
	Weapons map[string]i18n.Text `toml:"weapons"`
	// WithoutHead : la liste figée des armes sans tête (table [weapons_without_head]). Pointeur : une table
	// absente se distingue d'une table à liste vide.
	WithoutHead *weaponsWithoutHeadTOML `toml:"weapons_without_head"`
}

// weaponsWithoutHeadTOML : projection brute de la table [weapons_without_head].
type weaponsWithoutHeadTOML struct {
	Keys []string `toml:"keys"`
}

// Names retourne une copie de la table weapon_key -> nom par langue. nil-safe (map vide).
func (s *WeaponNameSet) Names() map[string]i18n.Text {
	out := make(map[string]i18n.Text)
	if s == nil {
		return out
	}
	for k, v := range s.names {
		out[k] = v.Clone()
	}
	return out
}

// WithoutHeadDeclared dit si le fichier déclare la liste des armes sans tête (table [weapons_without_head]).
// Un titre qui sert la part des têtes la déclare ; une liste déclarée vide veut dire « toutes à tête ».
func (s *WeaponNameSet) WithoutHeadDeclared() bool { return s != nil && s.withoutHead != nil }

// WithoutHead retourne une copie de la liste figée des armes sans tête (clé de l'arme -> vrai). Toute arme
// absente est à tête. nil-safe : nil si la liste n'est pas déclarée.
func (s *WeaponNameSet) WithoutHead() map[string]bool {
	if s == nil || s.withoutHead == nil {
		return nil
	}
	out := make(map[string]bool, len(s.withoutHead))
	for k := range s.withoutHead {
		out[k] = true
	}
	return out
}

// TitleSlug retourne le slug declare.
func (s *WeaponNameSet) TitleSlug() string {
	if s == nil {
		return ""
	}
	return s.titleSlug
}

// SchemaVersion retourne la version de schema declaree.
func (s *WeaponNameSet) SchemaVersion() int {
	if s == nil {
		return 0
	}
	return s.schemaVersion
}

// weaponNamesFile est le nom du fichier des noms d'armes dans le dossier de mappings d'un titre.
// Le litteral n'existe qu'ici : tout appelant passe par [WeaponNamesPath] ou [LoadWeaponNamesInDir]
// (garde-rail archlint TestLeFichierDesNomsDArmesNEstNommeQueParSonHelper).
const weaponNamesFile = "weapon_names.toml"

// WeaponNamesPath rend le chemin du fichier des noms d'armes dans `mappingsDir`, le dossier de
// mappings d'un titre (`title.PathResolver.TitleMappingsDir`).
func WeaponNamesPath(mappingsDir string) string {
	return filepath.Join(mappingsDir, weaponNamesFile)
}

// LoadWeaponNamesInDir lit et valide le fichier des noms d'armes du dossier de mappings d'un titre.
func LoadWeaponNamesInDir(mappingsDir string) (*WeaponNameSet, error) {
	return LoadWeaponNamesFromFile(WeaponNamesPath(mappingsDir))
}

// LoadWeaponNamesFromFile lit et valide un weapon_names.toml a un chemin donne.
func LoadWeaponNamesFromFile(path string) (*WeaponNameSet, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	return LoadWeaponNamesFromBytes(path, raw)
}

// LoadWeaponNamesFromBytes parse et valide un payload TOML deja en memoire. Validation
// stricte (tout-ou-rien) : title_slug + schema_version obligatoires ; chaque entree a
// une cle non vide et un nom non vide dans chaque langue `required` (regle "EN dans les
// deux" quand aucun nom officiel n'est connu dans la langue).
func LoadWeaponNamesFromBytes(path string, raw []byte) (*WeaponNameSet, error) {
	var doc weaponNamesTOML
	if err := toml.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	if doc.Meta.TitleSlug == "" {
		return nil, fmt.Errorf("%s: [meta].title_slug manquant", path)
	}
	if doc.Meta.SchemaVersion <= 0 {
		return nil, fmt.Errorf("%s: [meta].schema_version doit être > 0 (reçu %d)", path, doc.Meta.SchemaVersion)
	}
	names := make(map[string]i18n.Text, len(doc.Weapons))
	for rawKey, entry := range doc.Weapons {
		key := strings.TrimSpace(rawKey)
		if key == "" {
			return nil, fmt.Errorf("%s: weapon_key vide", path)
		}
		text := entry.Trimmed()
		if err := text.Validate(); err != nil {
			return nil, fmt.Errorf("%s: weapon_key %q : %w (mettre le nom EN si aucun nom officiel)", path, key, err)
		}
		names[key] = text
	}
	if len(names) == 0 {
		return nil, fmt.Errorf("%s: aucune arme dans [weapons]", path)
	}
	withoutHead, err := validateWithoutHead(path, doc.WithoutHead, names)
	if err != nil {
		return nil, err
	}
	return &WeaponNameSet{
		titleSlug:     doc.Meta.TitleSlug,
		schemaVersion: doc.Meta.SchemaVersion,
		names:         names,
		withoutHead:   withoutHead,
	}, nil
}

// validateWithoutHead valide la liste des armes sans tête : une clé par arme, sans doublon, qui est une clé de
// [weapons] ou, pour une arme que le registre ne résout pas, l'identifiant du film en 0x + 16 chiffres
// hexadécimaux majuscules (la clé que le calcul de précision donne à une telle arme).
func validateWithoutHead(path string, raw *weaponsWithoutHeadTOML, names map[string]i18n.Text) (map[string]bool, error) {
	if raw == nil {
		return nil, nil
	}
	out := make(map[string]bool, len(raw.Keys))
	for _, k := range raw.Keys {
		switch {
		case strings.TrimSpace(k) != k || k == "":
			return nil, fmt.Errorf("%s: [weapons_without_head] clé %q vide ou avec des espaces", path, k)
		case out[k]:
			return nil, fmt.Errorf("%s: [weapons_without_head] clé %q déclarée deux fois", path, k)
		case !isFilmWeaponKey(k):
			if _, ok := names[k]; !ok {
				return nil, fmt.Errorf("%s: [weapons_without_head] clé %q absente de [weapons]", path, k)
			}
		}
		out[k] = true
	}
	return out, nil
}

// isFilmWeaponKey : l'écriture 0x + 16 chiffres hexadécimaux majuscules d'un identifiant de film.
func isFilmWeaponKey(k string) bool {
	const hexDigits = 16
	if len(k) != 2+hexDigits || !strings.HasPrefix(k, "0x") {
		return false
	}
	for _, c := range k[2:] {
		if (c < '0' || c > '9') && (c < 'A' || c > 'F') {
			return false
		}
	}
	return true
}
