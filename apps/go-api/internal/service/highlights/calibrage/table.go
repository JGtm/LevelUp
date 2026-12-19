// Package calibrage verse les moments écartés par les joueurs dans la vérité terrain du détecteur de temps forts
// (ADR 0052, D-21).
//
// La vérité terrain est versionnée et publique : elle ne porte que des matchs et des joueurs ANONYMISÉS (`M08`, `J01`).
// La [Table] fait le lien avec les vrais identifiants ; elle vit sous `data/` (jamais versionnée) et c'est le seul
// endroit où un identifiant réel est écrit par ce paquet.
package calibrage

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/domain/title"
)

// TableVersion est la version du format de la table locale.
const TableVersion = 1

const (
	matchPrefix  = "M"
	playerPrefix = "J"
)

// Table relie les identifiants anonymes de la vérité terrain aux identifiants réels. Les clés se donnent dans l'ordre et ne
// changent jamais : un même match, ou joueur, garde sa clé d'une exécution à l'autre.
type Table struct {
	Version int `json:"version"`
	// Matchs : clé anonyme (`M08`) -> identifiant du match réel.
	Matchs map[string]string `json:"matchs"`
	// Joueurs : clé anonyme (`J01`) -> xuid du joueur dont le moment a été écarté.
	Joueurs map[string]string `json:"joueurs"`
	// Rejets : identité d'un rejet réel (match court, moment, xuid) -> clé du négatif versé. Elle rend le versement
	// reproductible : un fichier de vérité terrain remis à zéro retrouve les mêmes clés.
	Rejets map[string]string `json:"rejets"`

	reserved map[string]bool
}

// NewTable rend une table vide.
func NewTable() *Table {
	return &Table{Version: TableVersion, Matchs: map[string]string{}, Joueurs: map[string]string{}, Rejets: map[string]string{},
		reserved: map[string]bool{}}
}

// LoadTable lit la table locale ; un fichier absent rend une table vide (premier versement).
func LoadTable(path string) (*Table, error) {
	raw, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return NewTable(), nil
	}
	if err != nil {
		return nil, fmt.Errorf("table de correspondance: %w", err)
	}
	t := NewTable()
	if err := json.Unmarshal(raw, t); err != nil {
		return nil, fmt.Errorf("table de correspondance illisible (%s): %w", path, err)
	}
	if t.Version != TableVersion {
		return nil, fmt.Errorf("table de correspondance (%s): version %d, attendue %d", path, t.Version, TableVersion)
	}
	if t.Matchs == nil {
		t.Matchs = map[string]string{}
	}
	if t.Joueurs == nil {
		t.Joueurs = map[string]string{}
	}
	if t.Rejets == nil {
		t.Rejets = map[string]string{}
	}
	return t, nil
}

// Save écrit la table (fichier voisin puis renommage : jamais une table à moitié écrite, que la perte des clés rendrait
// irréparable).
func (t *Table) Save(path string) error {
	raw, err := json.MarshalIndent(t, "", " ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(raw, '\n'), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// ImportMatchs reprend des correspondances existantes (le fichier `ids.local.json` des tests) sans écraser une clé déjà
// connue.
func (t *Table) ImportMatchs(known map[string]string) {
	for key, id := range known {
		if _, ok := t.Matchs[key]; !ok {
			t.Matchs[key] = id
		}
	}
}

// ReserveMatchKeys déclare des clés de match déjà prises ailleurs (le fichier de vérité terrain) : une nouvelle clé ne les
// reprend jamais.
func (t *Table) ReserveMatchKeys(keys ...string) {
	for _, k := range keys {
		t.reserved[k] = true
	}
}

// MatchKey rend la clé anonyme d'un match, en la créant au besoin. Le match se reconnaît par sa forme courte.
func (t *Table) MatchKey(matchID string) string {
	short := shortOf(matchID)
	for key, id := range t.Matchs {
		if shortOf(id) == short {
			return key
		}
	}
	key := t.next(matchPrefix, t.Matchs, t.reserved)
	t.Matchs[key] = matchID
	return key
}

// PlayerKey rend la clé anonyme d'un joueur, en la créant au besoin.
func (t *Table) PlayerKey(xuid string) string {
	for key, x := range t.Joueurs {
		if x == xuid {
			return key
		}
	}
	key := t.next(playerPrefix, t.Joueurs, nil)
	t.Joueurs[key] = xuid
	return key
}

// MatchID rend le match réel d'une clé anonyme.
func (t *Table) MatchID(key string) (string, bool) { id, ok := t.Matchs[key]; return id, ok }

// PlayerXUID rend le joueur réel d'une clé anonyme.
func (t *Table) PlayerXUID(key string) (string, bool) { x, ok := t.Joueurs[key]; return x, ok }

// next rend la clé suivante du préfixe : un cran après le plus grand numéro connu (table et clés réservées).
func (t *Table) next(prefix string, known map[string]string, reserved map[string]bool) string {
	highest := 0
	for key := range known {
		highest = max(highest, numberOf(prefix, key))
	}
	for key := range reserved {
		highest = max(highest, numberOf(prefix, key))
	}
	return fmt.Sprintf("%s%02d", prefix, highest+1)
}

// numberOf rend le numéro d'une clé `<préfixe><nombre>` ; 0 pour toute autre forme.
func numberOf(prefix, key string) int {
	rest, ok := strings.CutPrefix(key, prefix)
	if !ok {
		return 0
	}
	n, err := strconv.Atoi(rest)
	if err != nil {
		return 0
	}
	return n
}

func shortOf(matchID string) string { return strings.ToLower(title.FilmShortMatchID(matchID)) }

// rejectKey est l'identité d'un rejet réel dans [Table.Rejets].
func rejectKey(matchID, momentID, xuid string) string {
	return domain.MomentVoteKey(shortOf(matchID), momentID, xuid)
}
