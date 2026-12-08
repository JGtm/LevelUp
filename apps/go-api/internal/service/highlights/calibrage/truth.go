package calibrage

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
)

// Negative est un moment que le joueur a écarté : le détecteur ne doit pas le proposer. Match et joueur sont des clés
// anonymes ; la fenêtre est sur l'horloge du match (`m:ss`, comme les votes), absente quand le rejet n'en portait pas.
type Negative struct {
	Cle    string `json:"cle"`
	Match  string `json:"match"`
	Joueur string `json:"joueur"`
	Debut  string `json:"debut,omitempty"`
	Fin    string `json:"fin,omitempty"`
}

// Truth est le fichier de vérité terrain. Seuls les négatifs sont écrits ici ; les autres parties sont rendues telles
// quelles, dans l'ordre et la mise en forme du fichier versionné.
type Truth struct {
	Note          json.RawMessage `json:"note,omitempty"`
	MatchsChoisis json.RawMessage `json:"matchs_choisis,omitempty"`
	Votes         json.RawMessage `json:"votes,omitempty"`
	Clutch        json.RawMessage `json:"clutch,omitempty"`
	Negatifs      []Negative      `json:"negatifs,omitempty"`
}

// LoadTruth lit le fichier. Une clé de premier niveau inconnue est refusée : la réécriture la perdrait.
func LoadTruth(path string) (*Truth, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var t Truth
	if err := dec.Decode(&t); err != nil {
		return nil, fmt.Errorf("vérité terrain illisible (%s): %w", path, err)
	}
	return &t, nil
}

// Save réécrit le fichier (mise en forme du fichier versionné : un espace par niveau, retour à la ligne final).
func (t *Truth) Save(path string) error {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", " ")
	if err := enc.Encode(t); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, buf.Bytes(), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// MatchKeys rend les clés de match déjà utilisées par les votes, les fins serrées et les négatifs.
func (t *Truth) MatchKeys() []string {
	var out []string
	for _, raw := range []json.RawMessage{t.Votes, t.Clutch} {
		var items []struct {
			Match string `json:"match"`
		}
		if len(raw) > 0 && json.Unmarshal(raw, &items) == nil {
			for _, it := range items {
				out = append(out, it.Match)
			}
		}
	}
	for _, n := range t.Negatifs {
		out = append(out, n.Match)
	}
	return out
}

func (t *Truth) hasNegative(cle string) bool {
	for _, n := range t.Negatifs {
		if n.Cle == cle {
			return true
		}
	}
	return false
}
