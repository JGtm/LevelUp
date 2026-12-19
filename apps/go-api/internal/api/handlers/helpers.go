// Package handlers contient les handlers HTTP des endpoints P0.
package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"levelup/go-api/internal/api/humacore"
	"levelup/go-api/internal/platform/dbfault"
	"levelup/go-api/internal/platform/dblease"
)

// Clés JSON partagées entre handlers (params actor logs, response error envelopes).
// Externalisées pour éviter les doublons goconst dans les helpers et middlewares.
const (
	jsonKeyStatus    = "status"
	jsonKeyCount     = "count"
	jsonKeyCode      = "code"
	jsonKeyMessage   = "message"
	jsonKeyRetryable = "retryable"

	// Valeurs courantes
	jsonBoolTrueStr = "true"

	// Codes d'erreur partagés (device-code flow SISU).
	errCodeDeviceFlowAcquire = "device_flow_acquire_error"

	// errCodeHaloExchange : l'échange Halo est refusé pour le compte (pas de profil Xbox, mauvais
	// compte). errCodeHaloUnreachable : les services Halo ne répondent pas (délai, réseau, 5xx),
	// réessayer plus tard.
	errCodeHaloExchange    = "halo_exchange_error"
	errCodeHaloUnreachable = "halo_unreachable"

	// Modes auth.
	authModeXbox = "xbox"

	// headerRetryAfter : nom de l'en-tête HTTP « réessayer dans N s », émis en 503 par
	// tous les handlers qui rencontrent une base occupée (dblease.ErrDBLocked), et en
	// 429 par le limiteur d'échecs de connexion (user_auth.go).
	// Posée au passage du ratchet goconst (10e occurrence du littéral), puis
	// GÉNÉRALISÉE à l'ensemble du paquet le 2026-08-03 : plus aucun littéral
	// "Retry-After" ne subsiste dans le code de production de handlers, et
	// TestNoRetryAfterLiteralInHandlers (no_retry_after_literal_test.go) interdit
	// sa réapparition.
	// Les tests gardent le littéral : ils lisent l'en-tête par son NOM HTTP réel,
	// ce qui est précisément ce qu'on veut vérifier côté client.
	headerRetryAfter = "Retry-After"
)

// codeDBBusy : code machine d'une base occupée (errDBBusy ; échec de sync par contention de
// bail). Seul littéral "db_busy" du paquet (garde-rail ci-dessous).
const codeDBBusy = "db_busy"

// errDBBusy construit la réponse canonique « base occupée » : 503 `db_busy` +
// en-tête `Retry-After: 5`, via huma.ErrorWithHeaders.
//
// Source unique du triplet (statut, code, message) : l'enveloppe était recopiée
// à l'identique dans 7 handlers write (notifications, media_likes, media_delete,
// match_favorite, match_exclusion, engagement, prestige_squads) — un client qui
// distingue les 503 sur le `code` dépend de leur stricte égalité. À appeler dès
// qu'une erreur wrappe dblease.ErrDBLocked.
//
// Garde-rail (CLAUDE.md règle 6) : TestNoDBBusyLiteralInHandlers
// (no_db_busy_envelope_test.go) interdit la réapparition du littéral "db_busy".
// N'englobe PAS le code distinct "home_page_db_busy" (home.go), qui porte une
// sémantique de dégradation de page, pas un refus d'écriture.
func errDBBusy() error {
	return huma.ErrorWithHeaders(
		humacore.NewError(http.StatusServiceUnavailable, codeDBBusy,
			"database is currently busy, please retry"),
		http.Header{headerRetryAfter: []string{"5"}},
	)
}

// Réponse « client parti » des handlers de pages (plan perf du 2026-09-23, D3.2).
const (
	// statusClientClosed : 499, convention nginx « Client Closed Request », que Huma
	// emploie lui-même quand l'écriture d'une réponse échoue sur un client déconnecté.
	// Personne ne lit cette réponse : le statut sert au journal d'accès et aux compteurs
	// du middleware, où il compte en 4xx — jamais en 5xx, ce n'est pas une panne serveur.
	statusClientClosed = 499
	codeClientClosed   = "client_closed"
)

// mapServiceError traduit l'erreur d'un service de page en réponse HTTP (plan perf du
// 2026-09-23, D3.2). Trois issues, testées dans cet ordre :
//
//  1. le client est parti (contexte de la requête annulé : onglet fermé, requête
//     remplacée — le front transmet l'AbortSignal de TanStack Query à fetch) : 499
//     `client_closed`, journalisé en DEBUG. Testé EN PREMIER : une attente de verrou
//     interrompue par l'annulation remonte en dblease.ErrDBLocked, et un 503 à un
//     client disparu ne servirait qu'à gonfler les compteurs 5xx ;
//  2. base momentanément indisponible (isDBBusy) : errDBBusy(), 503 + Retry-After,
//     journalisé en WARN — transitoire, le front rejoue ;
//  3. sinon : 500 avec le code propre à la page, journalisé en ERROR (le client ne
//     reçoit que le message générique, cf. humacore.NewError).
func mapServiceError(ctx context.Context, err error, code string) error {
	switch {
	case isClientClosed(ctx):
		slog.DebugContext(ctx, "page: requête abandonnée par le client", jsonKeyCode, code, "err", err)
		return humacore.NewError(statusClientClosed, codeClientClosed, "client closed request")
	case isDBBusy(err):
		slog.WarnContext(ctx, "page: base occupée", jsonKeyCode, code, "err", err)
		return errDBBusy()
	default:
		slog.ErrorContext(ctx, "page: erreur service", jsonKeyCode, code, "err", err)
		return humacore.NewErrorFrom(ctx, http.StatusInternalServerError, code, err)
	}
}

// isClientClosed : la requête a été annulée par le client. Seul le contexte DE LA
// REQUÊTE fait foi : un context.Canceled né d'une annulation interne (un errgroup qui
// arrête ses goroutines sœurs après une erreur) alors que le client attend toujours
// reste une erreur serveur, pas un départ du client.
func isClientClosed(ctx context.Context) bool {
	return errors.Is(ctx.Err(), context.Canceled)
}

// isDBBusy : l'erreur signale une base momentanément indisponible — verrou d'écriture
// non obtenu (dblease.ErrDBLocked) ou bascule RO/RW du provider partagé pendant une
// synchronisation (dbfault.IsSharedSwapContention : un seul prédicat pour le paquet).
func isDBBusy(err error) bool {
	return errors.Is(err, dblease.ErrDBLocked) || dbfault.IsSharedSwapContention(err)
}

// writeJSON sérialise v en JSON et l'écrit dans w avec le code HTTP donné.
// Utilise json.Marshal (buffer complet) avant d'écrire les headers : si la
// sérialisation échoue (ex. float64 NaN/Inf), renvoie 500 avec un corps JSON
// valide au lieu d'un 200 avec corps vide (ancien comportement silencieux).
// Passe humacore.SanitizeFloatsForJSON en amont pour neutraliser les NaN/Inf
// (logique partagée avec le format Huma byte-identique) ; chaque neutralisation
// est loggée avec son path de struct pour identifier la source.
func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	sanitized, nanPaths := humacore.SanitizeFloatsForJSON(v)
	if len(nanPaths) > 0 {
		slog.Warn("writeJSON: NaN/Inf neutralized", "paths", nanPaths, "count", len(nanPaths))
	}
	body, err := json.Marshal(sanitized)
	if err != nil {
		slog.Error("writeJSON: marshal failed", "err", err)
		// Réponse d'erreur inline — pas via writeError pour éviter la récursion.
		w.Header().Set("Content-Type", contentTypeJSON)
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"code":"encode_error","message":"erreur de sérialisation","retryable":true}` + "\n"))
		return
	}
	w.Header().Set("Content-Type", contentTypeJSON)
	w.WriteHeader(status)
	_, _ = w.Write(body)
	_, _ = w.Write([]byte("\n"))
}

// writeJSONCached sérialise v et délègue à servirBlobAvecETag (cache_http.go) la
// pose de l'ETag fort et la négociation 304 — seul appelant JSON du helper : les
// endpoints Huma (capabilities, feature_matrix, field_mappings, home) posent leur
// ETag via un champ de sortie déclaratif et ne peuvent pas appeler un writer
// direct, donc n'utilisent pas cette fonction (cf. § Découvertes du plan).
// À utiliser sur les endpoints GET dont les données changent peu entre deux syncs.
//
// tous les callers passent 200/OK mais la signature reste configurable.
//
//nolint:unparam // status paramétré pour cohérence avec writeJSON ; aujourd'hui
func writeJSONCached(w http.ResponseWriter, r *http.Request, status int, v interface{}) {
	sanitized, nanPaths := humacore.SanitizeFloatsForJSON(v)
	if len(nanPaths) > 0 {
		slog.WarnContext(r.Context(), "writeJSONCached: NaN/Inf neutralized", "paths", nanPaths, "count", len(nanPaths))
	}
	body, err := json.Marshal(sanitized)
	if err != nil {
		writeError(r.Context(), w, http.StatusInternalServerError, "encode_error", "erreur de sérialisation")
		return
	}
	servirBlobAvecETag(w, r, body, contentTypeJSON, "")
}

// writeError écrit une réponse d'erreur JSON standardisée avec un message écrit à la main et
// **logge la réponse côté serveur** (niveau selon le statut : humacore.LogErrorResponse).
//
// Sur une 5xx le message part masqué : message générique stable, le `code` (non sensible)
// porte la sémantique (revue 2026-06-02 — fuite d'info interne sur les réponses 500). Quand
// le refus vient d'une erreur, writeErrorFrom : le texte d'une erreur ne part jamais au client.
func writeError(ctx context.Context, w http.ResponseWriter, status int, code, message string) {
	humacore.LogErrorResponse(ctx, status, code, message, nil)
	clientMessage := message
	if status >= 500 {
		clientMessage = "internal error"
	}
	writeJSON(w, status, map[string]interface{}{
		jsonKeyCode:      code,
		jsonKeyMessage:   clientMessage,
		jsonKeyRetryable: status >= 500,
	})
}

// writeErrorFrom écrit la réponse d'erreur d'un refus dont la cause est err : la cause est
// journalisée, le client reçoit le message fixe du code (humacore.FixedMessage).
func writeErrorFrom(ctx context.Context, w http.ResponseWriter, status int, code string, err error) {
	msg := humacore.FixedMessage(status, code)
	humacore.LogErrorResponse(ctx, status, code, msg, err)
	writeJSON(w, status, map[string]interface{}{
		"code":      code,
		"message":   msg,
		"retryable": status >= 500,
	})
}

// httpError est un wrapper de net/http.Error qui logge l'erreur côté serveur
// (mêmes règles de niveau que writeError) avant de répondre en text/plain.
//
// À utiliser pour les endpoints qui servent du contenu non-JSON (assets, fichiers
// statiques, redirects) — sinon préférer writeError qui renvoie un body JSON
// standardisé.
func httpError(ctx context.Context, w http.ResponseWriter, message string, status int) {
	humacore.LogErrorResponse(ctx, status, "", message, nil)
	clientMessage := message
	if status >= 500 {
		// Idem writeError : pas de détail interne au client sur une 5xx.
		clientMessage = "internal error"
	}
	http.Error(w, clientMessage, status)
}
