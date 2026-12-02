// Package handlers — replay.go : endpoint
// GET /players/{player_slug}/matches/{match_id}/replay.
//
// Sert l'artefact de rejeu 2D pré-construit (trajectoires joueurs vue du dessus). Monté
// sous le groupe /players/{player_slug} (ownership transparent en mono-user) ; 404 propre
// quand aucun artefact n'existe pour le match — la feature s'allume par présence
// d'artefact, pas par flag global.
//
// En démo, la garde des routes de rejeu (ReplayGate, replay_demo_gate.go) est un
// middleware de TRANSPORT, pas une branche du handler : elle ne laisse passer que les
// matchs figés de la démo.
package handlers

import (
	"context"
	"errors"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"levelup/go-api/internal/api/humacore"
	"levelup/go-api/internal/domain/replaydoc"
	"levelup/go-api/internal/port"

	"github.com/JGtm/halo-infinite-film-decoder/replay"
)

// ReplayHandler sert le rejeu 2D d'un match via un ReplayService résolu par joueur.
type ReplayHandler struct {
	newSvc        ServiceFactory[port.ReplayService]
	encodeColumns ReplayColumnEncoder
}

// NewReplayHandler construit le handler avec sa factory de service et l'encodeur de la forme en
// colonnes. L'encodeur est un argument, pas une option : l'oublier au câblage ne compile pas ;
// `nil` (tests de routes qui ne servent pas `encoding=columns`) sert toujours la forme normale.
func NewReplayHandler(newSvc ServiceFactory[port.ReplayService], encodeColumns ReplayColumnEncoder) *ReplayHandler {
	return &ReplayHandler{newSvc: newSvc, encodeColumns: encodeColumns}
}

// Mount enregistre la route via Huma sur le sous-routeur chi (préfixe
// /players/{player_slug} + middlewares ownership/titre/garde de démo hérités).
//
// L'IMAGE DU FOND reste une route chi NUE, comme l'export CSV de l'historique : Huma décrit
// des charges utiles JSON typées, et forcer 700 Kio de PNG dans ce moule n'apporterait qu'un
// schéma qui ment. Elle hérite des mêmes middlewares (ownership, titre, garde de démo) puisque
// c'est le même sous-routeur.
func (h *ReplayHandler) Mount(r chi.Router, opts ...humacore.MountOption) {
	api := humacore.NewAPI(r, opts...)
	huma.Get(api, "/matches/{match_id}/replay", h.handleGetReplay,
		humacore.Op("getMatchReplay", "Rejeu 2D pré-construit d'un match", "match-view"),
		func(o *huma.Operation) {
			o.Description = replayColumnsDescription
			o.Middlewares = append(o.Middlewares, h.columnsMiddleware)
		})
	huma.Get(api, "/matches/{match_id}/replay/background", h.handleGetBackground,
		humacore.Op("getMatchReplayBackground",
			"Calage du fond de carte du rejeu 2D d'un match", "match-view"))
	huma.Get(api, "/matches/{match_id}/replay/callouts", h.handleGetCallouts,
		humacore.Op("getMatchReplayCallouts",
			"Zones nommées (callouts) de la carte du rejeu 2D d'un match", "match-view"))
	huma.Get(api, "/matches/{match_id}/replay/reapparitions", h.handleGetSpawnForecast,
		humacore.Op("getMatchReplaySpawnForecast",
			"Respawn forecast of each death in the 2D replay of a match", "match-view"))
	r.Get("/matches/{match_id}/replay/background.png", h.handleGetBackgroundImage)
	r.Get("/matches/{match_id}/replay/background.relief.json", h.handleGetBackgroundReliefData)
}

// replayInput : {player_slug} parent + {match_id}. match_id pris en STRING pour
// reproduire le contrat d'origine — un match_id vide renvoie 400 missing_match_id.
type replayInput struct {
	PlayerSlug string `path:"player_slug"`
	MatchID    string `path:"match_id"`
}

// replayDocumentInput : l'entrée de la SEULE route du document de rejeu. `encoding` est un encodage
// de TRANSPORT du corps : le document logique est le même, absent la réponse est la forme normale.
// Le paramètre est lu par le middleware d'opération (replay_columns.go) ; il n'est déclaré que sur
// cette route, pas sur le calage, les zones ni les images du fond. Ses deux premiers champs sont ceux
// de `replayInput` : Huma ne lit pas les champs d'une structure embarquée non exportée.
type replayDocumentInput struct {
	PlayerSlug string `path:"player_slug"`
	MatchID    string `path:"match_id"`
	Encoding   string `query:"encoding" enum:"columns" doc:"Body encoding: absent = normal form; columns = same document, lists of objects grouped into columns (root field $enc)"`
}

// replayColumnsDescription est la description OpenAPI de l'opération : elle dit ce que devient le
// corps avec `encoding=columns`.
const replayColumnsDescription = "With the `encoding=columns` parameter the body is the SAME document in its column form: " +
	"its root carries `$enc`, and every list of at least 16 objects (or numeric tuples) is replaced by an object that carries " +
	"`$c` (row count), `k` (field keys) and `c` (one column per field); the client undoes it before any use. Without the " +
	"parameter the body is the document described by the response schema."

// replayOutput : le corps est le document SERVI (`domain/replaydoc`), jamais le document
// STOCKE. C'est cette frontiere qui rend `openapi.yaml` independant du format de fichier de
// l'artefact — le service projette, le handler encode (cf. internal/service/replayview).
//
// LatestSchemaVersion voyage en EN-TÊTE, jamais dans le corps : c'est une méta HTTP (la
// version COURANTE du producteur, `games/halo_infinite/film/replay.SchemaVersion`), distincte du
// `schemaVersion` du corps (celle de l'ARTEFACT LU). `domain/replaydoc` est une feuille de
// `domain/` qui n'importe jamais `games/halo_infinite/film/replay` et ne porte AUCUN numéro de version — cf.
// `domain/replaydoc/doc.go` ("AUCUN IMPORT D'internal/games/halo_infinite/film/replay ICI, jamais" et "PAS DE
// NUMERO DE VERSION DANS CE PAQUET"), et `replayview/parity_test.go` qui verrouille le corps
// champ pour champ. Assembler LatestSchemaVersion ICI, à la frontière HTTP, respecte les deux
// : le document jumeau reste inchangé, et le badge admin (lot A, 2026-09-11) lit l'en-tête
// pour dire « à jour » ou « à recuire ».
type replayOutput struct {
	Body                replaydoc.ReplayDocument
	LatestSchemaVersion int `header:"X-Replay-Latest-Schema-Version"`
	// CadenceStale : le pas du document servi n'est pas le pas de cuisson courant. Le service décide
	// (`port.ServedReplay.CadenceStale`), le badge affiche : aucune seconde règle côté web.
	CadenceStale bool `header:"X-Replay-Cadence-Stale"`
}

// handleGetReplay retourne le document de rejeu 2D d'un match (404 si absent).
func (h *ReplayHandler) handleGetReplay(ctx context.Context, in *replayDocumentInput) (*replayOutput, error) {
	svc, err := h.newSvc(ctx, in.PlayerSlug)
	if err != nil {
		return nil, humacore.NewErrorFrom(ctx, http.StatusNotFound, "player_not_found", err)
	}
	if in.MatchID == "" {
		return nil, humacore.NewError(http.StatusBadRequest, "missing_match_id", "match_id est requis")
	}

	doc, err := svc.GetReplay(ctx, in.MatchID)
	if errors.Is(err, port.ErrReplayNotAvailable) {
		return nil, humacore.NewError(http.StatusNotFound, "replay_not_available",
			"aucun rejeu 2D pour ce match")
	}
	if err != nil {
		return nil, humacore.NewErrorFrom(ctx, http.StatusInternalServerError, "replay_error", err)
	}
	return &replayOutput{
		Body: doc.ReplayDocument, LatestSchemaVersion: replay.SchemaVersion, CadenceStale: doc.CadenceStale,
	}, nil
}

type backgroundOutput struct{ Body replaydoc.MapBackground }

// handleGetBackground retourne le CALAGE du fond de carte du match : mètres par pixel,
// origine monde, taille de l'image, plus les statistiques de cuisson et les dégradations
// déclarées. 404 quand la carte du match n'a pas d'image figée — une absence normale
// (21 cartes en ont), que le client traduit en repli sur le sol reconstruit.
func (h *ReplayHandler) handleGetBackground(ctx context.Context, in *replayInput) (*backgroundOutput, error) {
	svc, err := h.newSvc(ctx, in.PlayerSlug)
	if err != nil {
		return nil, humacore.NewErrorFrom(ctx, http.StatusNotFound, "player_not_found", err)
	}
	if in.MatchID == "" {
		return nil, humacore.NewError(http.StatusBadRequest, "missing_match_id", "match_id est requis")
	}
	bg, err := svc.MapBackground(ctx, in.MatchID)
	if errors.Is(err, port.ErrMapBackgroundNotAvailable) {
		return nil, humacore.NewError(http.StatusNotFound, "map_background_not_available",
			"aucun fond de carte pour ce match")
	}
	if err != nil {
		return nil, humacore.NewErrorFrom(ctx, http.StatusInternalServerError, "replay_error", err)
	}
	return &backgroundOutput{Body: *bg}, nil
}

type calloutsOutput struct{ Body replaydoc.MapCalloutsEntry }

// handleGetCallouts retourne les ZONES NOMMÉES officielles de la carte du match :
// polygones monde, tranche verticale, libellés FR/EN. 404 quand la carte n'en a pas au
// catalogue — absence NORMALE (carte Forge pas encore rattrapée, variante sans zone) : le
// client n'affiche simplement pas le calque zones.
func (h *ReplayHandler) handleGetCallouts(ctx context.Context, in *replayInput) (*calloutsOutput, error) {
	svc, err := h.newSvc(ctx, in.PlayerSlug)
	if err != nil {
		return nil, humacore.NewErrorFrom(ctx, http.StatusNotFound, "player_not_found", err)
	}
	if in.MatchID == "" {
		return nil, humacore.NewError(http.StatusBadRequest, "missing_match_id", "match_id est requis")
	}
	entry, err := svc.MapCallouts(ctx, in.MatchID)
	if errors.Is(err, port.ErrMapCalloutsNotAvailable) {
		return nil, humacore.NewError(http.StatusNotFound, "map_callouts_not_available",
			"aucune zone nommée pour ce match")
	}
	if err != nil {
		return nil, humacore.NewErrorFrom(ctx, http.StatusInternalServerError, "replay_error", err)
	}
	return &calloutsOutput{Body: *entry}, nil
}

type spawnForecastOutput struct{ Body replaydoc.SpawnForecast }

// handleGetSpawnForecast retourne la PRÉVISION DE RÉAPPARITION de chaque mort du match : par zone
// nommée, une fois par seconde du compte à rebours, puis le point réel. Une prévision qui n'a pas lieu
// d'être (carte trop pauvre, modèle absent) est une réponse 200 de statut
// `unavailable` avec sa raison ; 404 sans rejeu pour le match, 503 quand le titre ne sait pas prévoir.
func (h *ReplayHandler) handleGetSpawnForecast(ctx context.Context, in *replayInput) (*spawnForecastOutput, error) {
	svc, err := h.newSvc(ctx, in.PlayerSlug)
	if err != nil {
		return nil, humacore.NewErrorFrom(ctx, http.StatusNotFound, "player_not_found", err)
	}
	if in.MatchID == "" {
		return nil, humacore.NewError(http.StatusBadRequest, "missing_match_id", "match_id est requis")
	}
	forecast, err := svc.SpawnForecast(ctx, in.MatchID)
	if errors.Is(err, port.ErrReplayNotAvailable) {
		return nil, humacore.NewError(http.StatusNotFound, "replay_not_available",
			"aucun rejeu 2D pour ce match")
	}
	if mapped, ok := MapCapabilityError(ctx, err, "replay.spawn_forecast"); ok {
		return nil, mapped
	}
	if err != nil {
		return nil, humacore.NewErrorFrom(ctx, http.StatusInternalServerError, "replay_error", err)
	}
	return &spawnForecastOutput{Body: forecast}, nil
}

// handleGetBackgroundImage sert l'image du fond de carte, ou son image plan, son relief ou son image « Vue 3D » avec
// `?variante=plan` / `?variante=relief` / `?variante=vue3d`.
//
// Route chi nue (cf. Mount) : la charge utile est binaire. Elle rend les mêmes 404 que le
// calage, et pour les mêmes raisons — l'image et son calage vont toujours ensemble.
func (h *ReplayHandler) handleGetBackgroundImage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	slug := chi.URLParam(r, "player_slug")
	matchID := chi.URLParam(r, "match_id")
	svc, err := h.newSvc(ctx, slug)
	if err != nil {
		writeErrorFrom(ctx, w, http.StatusNotFound, "player_not_found", err)
		return
	}
	if matchID == "" {
		writeError(ctx, w, http.StatusBadRequest, "missing_match_id", "match_id est requis")
		return
	}
	variante, ok := varianteFondRejeu(ctx, w, r)
	if !ok {
		return
	}
	cache := cacheFondDeCarte
	var blob []byte
	var contentType string
	if variante == varianteVue3D {
		cache = cacheVue3D
		blob, contentType, err = svc.MapBackgroundVue3DImage(ctx, matchID)
	} else {
		blob, contentType, err = imageDeFond(variante,
			func() ([]byte, string, error) { return svc.MapBackgroundImage(ctx, matchID) },
			func() ([]byte, string, error) { return svc.MapBackgroundPlanImage(ctx, matchID) },
			func() ([]byte, string, error) { return svc.MapBackgroundReliefImage(ctx, matchID) })
	}
	if errors.Is(err, port.ErrMapBackgroundNotAvailable) {
		writeError(ctx, w, http.StatusNotFound, "map_background_not_available",
			"aucun fond de carte pour ce match")
		return
	}
	if err != nil {
		writeErrorFrom(ctx, w, http.StatusInternalServerError, "replay_error", err)
		return
	}
	// Donnée de RÉFÉRENCE versionnée (cacheFondDeCarte). ETag fort + 304 centralisés
	// (cache_http.go) : cf. plan étape 1, D7-D9. Le format (PNG ou WebP) est une propriété de
	// la donnée, pas de cette route (D4) : le nom de la route reste `background.png` quel que
	// soit le Content-Type réellement servi.
	servirBlobAvecETag(w, r, blob, contentType, cache)
}

// handleGetBackgroundReliefData sert les données du relief du fond de carte (JSON de la cuisson,
// tel quel) : le pendant de `background.png?variante=relief`, avec les mêmes 404 et le même cache.
// Route chi nue, comme l'image : le service rend des octets déjà écrits.
func (h *ReplayHandler) handleGetBackgroundReliefData(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	slug := chi.URLParam(r, "player_slug")
	matchID := chi.URLParam(r, "match_id")
	svc, err := h.newSvc(ctx, slug)
	if err != nil {
		writeErrorFrom(ctx, w, http.StatusNotFound, "player_not_found", err)
		return
	}
	if matchID == "" {
		writeError(ctx, w, http.StatusBadRequest, "missing_match_id", "match_id est requis")
		return
	}
	blob, err := svc.MapBackgroundReliefData(ctx, matchID)
	if errors.Is(err, port.ErrMapBackgroundNotAvailable) {
		writeError(ctx, w, http.StatusNotFound, "map_background_not_available",
			"aucun relief de fond de carte pour ce match")
		return
	}
	if err != nil {
		writeErrorFrom(ctx, w, http.StatusInternalServerError, "replay_error", err)
		return
	}
	servirBlobAvecETag(w, r, blob, typeDonneesRelief, cacheFondDeCarte)
}
