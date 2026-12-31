package duckdb

import (
	"regexp"
	"strings"
)

// Q34 : structure des citations (les noms et descriptions viennent des tables par langue, citation_texts.go).
// L'ordre final (catégorie, puis nom dans la langue par défaut) est posé en Go après la lecture des textes.
const Q34CitationMappings = `
SELECT
    citation_name_norm,
    mapping_type,
    COALESCE(category, 'misc')    AS category,
    image_path,
    tier_targets,
    composite_children
FROM citation_mappings
WHERE enabled IS NOT FALSE
ORDER BY category, citation_name_norm`

// Q35 : Citations — totaux agrégés depuis match_citations (player stats.duckdb).
// Paramètre : aucun ; le %s reçoit la clause des matchs exclus (PlayerDB.SQLWithoutExcluded) ou rien.
const Q35CitationTotalsTpl = `
SELECT
    citation_name_norm,
    SUM(value) AS total
FROM match_citations_latest
WHERE citation_name_norm NOT LIKE '\_%%' ESCAPE '\'%s
GROUP BY citation_name_norm
ORDER BY total DESC`

// Q36a : Commendations — total de médailles gagnées par medal_name_id (xuid du joueur).
// Paramètre : ?1 = xuid du joueur.
// Exécutée sur SharedReader (ADR 0016) — pas de préfixe `shared.`. Porte le jeton d'exclusion
// de la Campagne : le lecteur le résout par resolveCampaignExclusionByMatchID(q, titre, "match_id").
const Q36aMedalTotals = `
SELECT
    medal_name_id,
    SUM(count) AS total_count
FROM v_medals_earned
WHERE xuid = ?` + campaignExclusionToken + `
GROUP BY medal_name_id
ORDER BY total_count DESC`

// Q36b : Commendations — mappings médaille→citation depuis metadata.duckdb.
// Paramètre : aucun. Requête sur pdb.Metadata.
const Q36bMedalCitationMappings = `
SELECT
    medal_id,
    citation_name_norm,
    COALESCE(category, 'misc')  AS category,
    image_path
FROM citation_mappings
WHERE mapping_type = 'medal'
  AND enabled IS NOT FALSE
  AND medal_id IS NOT NULL`

// Q38 : Match view — top citations gagnées dans un match.
//
// IMPORTANT — ADR 0016 (post 2026-05-26) : citation_mappings est dans
// metadata.duckdb, pas attachée aux conn player. Q38 a été splitée en :
//   - Q38MatchViewCitationsPlayer : top N citations brutes sur player DB
//   - Q26jCitationMappingsForNormsTemplate (existant) : lookup display côté
//     metadata.duckdb pour la liste de norms
//   - merge en Go (cf. CitationsRepo.LoadMatchCitationsForView)
//
// L'ancienne version Q38MatchViewCitations (LEFT JOIN cross-DB) levait
// "Catalog Error: Table with name citation_mappings does not exist" sur les
// conn player depuis ADR 0016. Le caller capturait nil silencieusement →
// page Match detail affichait des citations vides (incident 2026-05-26).
//
// Q38MatchViewCitationsPlayer — paramètre : ?1 = match_id.
// Retourne 2 colonnes : citation_name_norm, value.
// LIMIT 4 sur player DB → garantit les top 4 par value (même si certains
// norms n'ont pas de mapping côté metadata, ils restent dans le top et
// auront display=norm via COALESCE en Go).
const Q38MatchViewCitationsPlayer = `
SELECT
    citation_name_norm,
    value
FROM match_citations_latest
WHERE match_id = ?
  AND citation_name_norm IS NOT NULL
  AND value > 0
ORDER BY value DESC
LIMIT 4`

// Q40 (Moteur citations complet - tous les champs de citation_mappings) a ete
// supprimee le 2026-08-03 : la constante n'avait aucun consommateur. La requete
// reellement executee vit dans sync.loadFullCitationMappings
// (internal/sync/citations.go), qui interroge metadata.duckdb directement.

// Q39 : Moteur citations — mappings citation→medal depuis metadata.duckdb.
// Paramètre : aucun. Requête sur pdb.Metadata.
// Retourne 3 colonnes : citation_name_norm, medal_id, mapping_type.
const Q39CitationMedalMappings = `
SELECT
    citation_name_norm,
    medal_id,
    COALESCE(mapping_type, 'medal') AS mapping_type
FROM citation_mappings
WHERE enabled IS NOT FALSE
  AND medal_id IS NOT NULL
ORDER BY citation_name_norm`

// Médias — les anciens builders SQL Q37 (BuildQ37MediaQuery/Count/Options)
// ont été supprimés en P1 (refactor pipeline Go via SharedReader, ADR 0016).
// Les expressions SQL `q37*LabelExpr` et leurs régressions cross-DB
// (`shared.match_registry`) sont remplacées par les helpers Go équivalents
// dans media_repo_q37_pipeline.go (computedMapLabel, computedModeLabel,
// computedPlaylistLabel) — chargés via loadMediaMatchRegistry sur SharedReader.

type mediaWhereConfig struct {
	includeMapFilter      bool
	includeModeFilter     bool
	includePlaylistFilter bool
}

// mediaKindEquivalents retourne les valeurs DB qui doivent matcher un filtre
// de type donné, en couvrant à la fois la convention legacy ("clip"/"screenshot")
// et la nouvelle ("video"/"image"). Les médias indexés par les anciennes
// versions ont l'une, les nouveaux uploads ont l'autre — sans cette translation
// le filtre type ne retourne 0 résultat.
func mediaKindEquivalents(kind string) []string {
	switch kind {
	case "clip", "video":
		return []string{"clip", "video"}
	case "screenshot", "image":
		return []string{"screenshot", "image"}
	default:
		return []string{kind}
	}
}

// Strips appliqués côté Go pour normaliser une valeur de filtre map.
// Pattern conservateur : ne touche pas " Annex", `:`, etc.
var (
	mediaMapForgeSuffixRe   = regexp.MustCompile(`(?i)\s*-\s*Forge.*$`)
	mediaMapRankedSuffixRe  = regexp.MustCompile(`(?i)\s*-\s*Ranked.*$`)
	mediaMapVersionSuffixRe = regexp.MustCompile(`(?i)\s+v\d+$`)
)

// normalizeMediaMapName strippe les suffixes de variante pour grouper
// "Recharge v3" / "Recharge - Forge" / "Recharge" sous le même nom canonique.
func normalizeMediaMapName(s string) string {
	s = mediaMapForgeSuffixRe.ReplaceAllString(s, "")
	s = mediaMapRankedSuffixRe.ReplaceAllString(s, "")
	s = mediaMapVersionSuffixRe.ReplaceAllString(s, "")
	return strings.TrimSpace(s)
}

// mediaQueryConfig porte les paramètres de scoping du pipeline Q37. Utilisé par
// media_repo_q37_pipeline.go.
//
//   - playerSlug : PROPRIÉTAIRE de la galerie consultée (sections mine/teammate) ;
//   - viewerSlug : joueur qui REGARDE (session). Détermine l'état du cœur `liked`
//     et le filtre « favoris », lus par liker dans media_likes_latest. Les deux
//     diffèrent dès qu'on consulte les médias d'un coéquipier — ne jamais les
//     confondre.
type mediaQueryConfig struct {
	playerSlug string
	viewerSlug string
}

// baseWhereClause renvoie les contraintes de base + le filtre de section (ownership).
//
//	"" (vide)   → sources visibles : mine + teammate (pas de contrainte player_slug)
//	"mine"      → uniquement player_slug courant
//	"teammate"  → uniquement les autres (player_slug != courant)
//
// La branche « schéma legacy » (playerSlug vide) a été supprimée le 2026-08-03
// avec le reste du chemin legacy du pipeline Q37 : elle était inatteignable
// (cf. mediaCandidatesSharedSocialFromClause).
func (cfg mediaQueryConfig) baseWhereClause(sectionFilter string) ([]string, []any) {
	switch sectionFilter {
	case "mine":
		return []string{"mf.player_slug = ?"}, []any{cfg.playerSlug}
	case "teammate":
		return []string{"mf.player_slug <> ?"}, []any{cfg.playerSlug}
	default:
		// Tous auteurs — pas de contrainte sur player_slug
		return nil, nil
	}
}

// Q41 : MatchView Summary — match_citations d'un seul match (player DB).
// Le cumul arrêté à ce match est chargé à part (loadCitationCumulAfterMatch). Les
// métadonnées (display, image_path, tier_targets, description) sont chargées
// séparément via Q26j sur la metadata DB et mergées en Go (citation_mappings n'est
// pas attachée au player DB — voir pool.go).
const Q41SummaryTabCitations = `
SELECT
    mc.citation_name_norm,
    mc.value                AS match_delta
FROM match_citations_latest mc
WHERE mc.match_id = ?
  AND mc.value > 0
ORDER BY mc.value DESC`

// Q41b : historique d'un joueur pour un ensemble de citations (player DB) — chaque match où la
// citation a une ligne, avec sa valeur. Sert au cumul arrêté à un match : les valeurs ne se
// somment pas sans l'ordre des matchs, dont l'heure de début vit dans la base partagée.
// Les norms sont injectées via IN (%s). La fenêtre `_latest` se lit en entier : un cumul est un
// préfixe de TOUTE la série de la citation, aucun périmètre de matchs ne le borne.
const Q41bCitationHistoryTemplate = `
SELECT
    mc.match_id,
    mc.citation_name_norm,
    mc.value
FROM match_citations_latest mc
WHERE mc.citation_name_norm IN (%s)`

// Q41c : heure de début canonique d'un ensemble de matchs (base partagée, lecteur partagé).
// Le prédicat `WHERE` (liste des match_id liée en un paramètre, clauseListeParJointure) est
// ajouté par l'appelant ; match_registry est une table, pas une vue `_latest`.
var Q41cCitationHistoryStartTimes = `
SELECT
    match_id,
    ` + StartTimeCanonicalSQL("") + ` AS start_time
FROM match_registry
WHERE `
