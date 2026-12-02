package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"

	"levelup/go-api/internal/api/humacore"
)

// decodeRawBody décode le corps brut (champ `RawBody []byte` d'une entrée Huma) d'une route de lecture à
// filtres : un JSON invalide rend 400 `invalid_body`, jamais le 422 qu'un champ `Body` typé produit.
//
// Pourquoi pas un `Body` typé : Huma valide le corps contre le schéma déduit du type Go, où tout champ sans
// `omitempty` est requis. Le web n'envoie pas l'objet de filtres complet (libellés de session, contexte de
// match absents) ; la route doit l'accepter, comme l'Explorer, et ne refuser que ce que `Validate` du type
// refuse. Le schéma publié se décrit alors dans `api/openapi_manual_fragment.yaml`.
func decodeRawBody[T any](ctx context.Context, raw []byte) (T, error) {
	var req T
	if err := json.NewDecoder(bytes.NewReader(raw)).Decode(&req); err != nil {
		return req, humacore.NewErrorFrom(ctx, http.StatusBadRequest, "invalid_body", err)
	}
	return req, nil
}
