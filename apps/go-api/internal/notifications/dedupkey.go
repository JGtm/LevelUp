package notifications

import (
	"encoding/json"
	"fmt"
)

// ParamDedupKey est le nom du paramètre qui porte la clé de dédoublonnage d'une notification : le coach et
// Prestige l'y rangent à l'émission, leurs lectures de dédup le retrouvent dans l'historique, et le lot d'une
// synchronisation s'en sert pour ne pas écrire deux fois la même alerte (voir DedupStaged).
const ParamDedupKey = "dedup_key"

// DedupKeyFromJSON lit le paramètre `dedup_key` d'un payload JSON de notification. Rend "" s'il est absent
// ou si le JSON est illisible (cas dégradé : pas de dédup).
func DedupKeyFromJSON(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		return ""
	}
	return DedupKeyFromParams(m)
}

// DedupKeyFromParams lit le paramètre `dedup_key` d'une table de paramètres ; "" s'il est absent ou n'est
// pas une chaîne.
func DedupKeyFromParams(params map[string]any) string {
	v, _ := params[ParamDedupKey].(string)
	return v
}

// stagedIdentity est l'identité d'une émission retenue :
//   - avec un `dedup_key` : la catégorie et cette clé, comme la dédup du coach et de Prestige ;
//   - sans : la catégorie, la source, les clés de titre et de corps, la route et la recherche cibles et les
//     paramètres sous forme canonique (clés triées). Deux émissions qui montrent exactement la même chose
//     au joueur sont la même nouveauté.
func stagedIdentity(in EmitInput) string {
	if k := DedupKeyFromParams(in.Params); k != "" {
		return string(in.Category) + "|dedup|" + k
	}
	return fmt.Sprintf("%s|full|%s|%s|%s|%s|%s|%s", in.Category, in.Source, in.TitleKey, in.BodyKey,
		in.TargetRoute, canonicalJSON(in.TargetSearch), canonicalJSON(in.Params))
}

// canonicalJSON encode une table de paramètres en JSON (json.Marshal trie les clés des tables) ; une valeur
// non encodable se replie sur sa représentation texte.
func canonicalJSON(m map[string]any) string {
	b, err := json.Marshal(m)
	if err != nil {
		return fmt.Sprintf("%v", m)
	}
	return string(b)
}

// DedupStaged retire d'un lot les émissions qui en répètent une autre (même identité, voir stagedIdentity) ;
// la première, la plus ancienne, est gardée. Un lot retenu après un échec d'écriture rejoint le lot suivant,
// dont les émetteurs ont recalculé les mêmes alertes sans les voir en base : sans ce filtre elles seraient
// écrites deux fois. items n'est pas modifié.
func DedupStaged(items []StagedEmit) []StagedEmit {
	seen := make(map[string]struct{}, len(items))
	out := make([]StagedEmit, 0, len(items))
	for _, it := range items {
		id := stagedIdentity(it.Input)
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, it)
	}
	return out
}
