// Package service — builders pour le header + rank de la Match View.
//
// Extrait de match_view_service.go (audit #1 god files).
package service

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"strings"

	"levelup/go-api/internal/analysis"
	"levelup/go-api/internal/analysis/modelabel"
	"levelup/go-api/internal/analysis/narrative"
	skillv2 "levelup/go-api/internal/analysis/skill_v2"
	"levelup/go-api/internal/ctxkeys"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/games"
	"levelup/go-api/internal/games/canonical"
	"levelup/go-api/internal/games/mappings"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/port"
)

// ---------------------------------------------------------------------------
// Header
// ---------------------------------------------------------------------------

// buildMatchHeader assemble la section header de la Match View depuis meta, stats,
// enrich, scoreboard et assetURL.
//
// l'en-tête (cf. roadmap Q3 2026). Aujourd'hui non lu, signature stable.
//
//nolint:unparam // scoreboard maintenu pour future intégration MVP/LVP badges dans
func buildMatchHeader(
	ctx context.Context,
	matchID string,
	meta *domain.MatchMetaRaw,
	stats *domain.PlayerMatchStatsRaw,
	enrich *domain.MatchEnrichmentRaw,
	scoreboard []domain.ScoreboardRaw,
	assetURL games.TitleAssetURLAdapter,
	isFavorite bool,
) domain.MatchViewHeader {
	h := domain.MatchViewHeader{
		MatchID:      matchID,
		OutcomeColor: mvHexOutcomeUnknown,
		PerfDisplay:  "-",
		IsFavorite:   isFavorite,
	}

	if meta == nil {
		return h
	}

	applyMatchHeaderMetaLabels(&h, meta, ctxkeys.Locale(ctx))
	applyMatchHeaderMapImage(ctx, &h, matchID, meta, assetURL)
	// Durée de jeu et coup d'envoi : la même chronologie que la Dominance et les événements
	// (matchViewTimeline). Le coup d'envoi voyage tel quel : les events de cette page sont recalés
	// sur le gameplay, le film ne l'est pas. Cf. MatchViewHeader.T0Ms pour la mesure.
	tl, hasDuration := matchViewTimeline(meta)
	if hasDuration {
		gp := tl.GameplayDurationSeconds()
		h.GameplayDurationSeconds = &gp
	}
	h.T0Ms = tl.T0Ms
	h.IsRanked = meta.IsRanked
	// Lien vers la page publique du match (Waypoint pour Infinite). Via l'adapter
	// du titre (F3) : un titre sans page publique (H5) → "" → pas de lien mort.
	if meta.MapAssetID != nil && assetURL != nil {
		h.WaypointURL = assetURL.MatchWebURL(matchID)
	}

	applyMatchHeaderOutcome(&h, stats)
	applyMatchHeaderEnrichment(&h, stats, enrich)

	return h
}

// applyMatchHeaderMetaLabels renseigne StartTime, MapUI, MapID, ModeUI, PlaylistLabel,
// LOCALE-AWARE (locale de la requête). Sous UI EN, le header servait des libellés FR
// (map/mode/playlist) composés avec un joint « on » côté front → « Assassin en équipe
// on Bazaar » (GH-9). EN = noms canoniques API (MapNames[en], pair_name EN, PlaylistName
// brut) ; FR = traductions (comportement historique préservé à l'octet).
func applyMatchHeaderMetaLabels(h *domain.MatchViewHeader, meta *domain.MatchMetaRaw, locale string) {
	loc := i18n.Parse(locale)
	h.StartTime = meta.StartTime
	if meta.StartTime != nil {
		h.StartTimeLabel = formatDateLong(*meta.StartTime, locale)
	}
	// Map : nom canonique dans la langue de la requête quand la donnée le porte
	// (asset_translations), à défaut dans la langue de repli, sinon nom brut du registre.
	if name := meta.MapNames.PickOptional(loc); name != "" {
		h.MapUI = name
	} else if meta.MapName != nil {
		h.MapUI = *meta.MapName
	}
	if meta.MapAssetID != nil {
		h.MapID = *meta.MapAssetID
	}
	// Mode : ModeNames[loc] pré-résolu par le repo ; sinon dérivé du pair_name brut (EN canonique) et,
	// hors langue de repli, du pair_name traduit (fallback ResolveModeUIIn). Sous UI EN aucune
	// traduction étrangère n'est injectée.
	modeUI := meta.ModeNames.Ptr(loc)
	if modeUI == nil {
		pair := i18n.FromColumns(strDeref(meta.PairName), "")
		if loc != i18n.Fallback && meta.PairNames.Has(loc) {
			pair[loc] = meta.PairNames[loc]
		}
		modeUI = analysis.ResolveModeUIIn(loc, pair)
	}
	if modeUI != nil {
		// Re-normalise SYSTÉMATIQUEMENT : le libellé peut arriver brut avec un nom de
		// map collé (pair_name = "Slayer on Forest"). NormalizeModeLabel strippe le
		// suffixe " on/sur <map>" — sinon le front recompose "Slayer on Forest sur Forêt".
		h.ModeUI = analysis.NormalizeModeLabel(*modeUI, h.MapUI)
	}
	// Playlist : nom traduit dans la langue de la requête quand la donnée le porte (hors langue de
	// repli), sinon nom brut (PlaylistName, EN canonique).
	if loc != i18n.Fallback && meta.PlaylistNames.Has(loc) {
		h.PlaylistLabel = meta.PlaylistNames[loc]
	} else if meta.PlaylistName != nil {
		h.PlaylistLabel = *meta.PlaylistName
	}
}

// applyMatchHeaderMapImage applique la cascade MapImageURL :
//  1. map_images_registry (meta.MapImageURL).
//  2. AssetURLAdapter avec nom EN résolu (asset_translations en-US).
//  3. AssetURLAdapter avec map_name brut (legacy).
func applyMatchHeaderMapImage(
	ctx context.Context, h *domain.MatchViewHeader, matchID string,
	meta *domain.MatchMetaRaw, assetURL games.TitleAssetURLAdapter,
) {
	// Grande image de présentation : indépendante de la miniature, la cascade ci-dessous ne change pas.
	h.MapHeroURL = meta.MapHeroURL
	if meta.MapImageURL != nil && *meta.MapImageURL != "" {
		h.MapImageURL = meta.MapImageURL
		return
	}
	if assetURL == nil {
		return
	}
	nameForAdapter := ""
	if meta.MapNames.Has(i18n.Fallback) {
		nameForAdapter = meta.MapNames[i18n.Fallback]
	} else if meta.MapName != nil && *meta.MapName != "" {
		nameForAdapter = *meta.MapName
	}
	if nameForAdapter == "" {
		return
	}
	if url := assetURL.MapImageURL(nameForAdapter); url != "" {
		h.MapImageURL = &url
		return
	}
	slog.WarnContext(ctx, "match_header: map image missing",
		"match_id", matchID,
		"map_name_used", nameForAdapter,
		"map_name_raw", strDeref(meta.MapName),
		"map_name_en", meta.MapNames[i18n.Fallback])
}

// applyMatchHeaderOutcome remplit OutcomeCode/Color. La CLÉ canonique (Outcome), elle, est
// posée par applyMatchHeaderOutcomeKey — elle a besoin du jeu d'outcomes du titre, porté par
// le service, pas par le builder (même raison que le score : cf. applyMatchHeaderScore).
func applyMatchHeaderOutcome(h *domain.MatchViewHeader, stats *domain.PlayerMatchStatsRaw) {
	if stats == nil || stats.OutcomeCode == 0 {
		return
	}
	code := stats.OutcomeCode
	h.OutcomeCode = &code
	h.OutcomeColor = outcomeColor(code)
	h.OutcomeColorToken = outcomeColorToken(code)
}

// applyMatchHeaderOutcomeKey pose la CLÉ CANONIQUE de l'issue (win|loss|tie|dnf, MT-06),
// traduite depuis le raw_code du titre (2026-09-07, décision D5 : le Go sert la clé, le web
// localise via useOutcomeLabel — plus de texte FR/EN fabriqué côté serveur).
//
// Sans jeu d'outcomes (adapter non câblé, titre sans TOML) ou code non mappé : "" — ce n'est
// pas un repli, il n'y a rien à traduire (omitempty côté JSON).
func applyMatchHeaderOutcomeKey(h *domain.MatchViewHeader, outcomes *mappings.OutcomeMappingSet) {
	if h.OutcomeCode == nil {
		return
	}
	h.Outcome = outcomeKey(outcomes, *h.OutcomeCode)
}

// applyMatchHeaderEnrichment renseigne PerfDisplay/Color, IsExcluded, DominanceFlag/Badge.
func applyMatchHeaderEnrichment(
	h *domain.MatchViewHeader, stats *domain.PlayerMatchStatsRaw, enrich *domain.MatchEnrichmentRaw,
) {
	if enrich == nil {
		return
	}
	isDNF := stats != nil && stats.OutcomeCode == 4
	if enrich.PerformanceScore != nil && !isDNF {
		perf := *enrich.PerformanceScore
		display := fmt.Sprintf("%.0f", perf)
		h.PerfDisplay = display
		color := perfColor(perf)
		h.PerfColor = &color
		h.PerfColorToken = perfColorToken(perf)
	}
	h.IsExcluded = enrich.IsExcluded

	flag := canonical.DominanceFlag(enrich.DominanceFlag)
	if badge := narrative.ResolveDominanceBadge(flag); badge != nil {
		h.DominanceFlag = true
		h.DominanceBadge = &domain.MatchViewDominanceBadge{
			Flag:       int(badge.Flag),
			LabelKey:   badge.LabelKey,
			ColorToken: badge.ColorToken,
		}
	}
}

// applyMatchHeaderReplay renseigne ReplayAvailable — la présence de l'artefact de rejeu
// 2D du match. Appliqué APRÈS le header, comme le flag « Prolongation » : le service
// porte le service de rejeu, pas le builder (buildMatchHeader est déjà à la limite de
// paramètres du dépôt).
//
// svc nil (titre sans rejeu, registry non câblée) → false, jamais d'erreur : le front
// n'affiche simplement pas de lien.
func applyMatchHeaderReplay(
	ctx context.Context, h *domain.MatchViewHeader, matchID string, svc port.ReplayService,
) {
	if h == nil || svc == nil || matchID == "" {
		return
	}
	h.ReplayAvailable = svc.IsAvailable(ctx, matchID)
}

// applyMatchHeaderReplay3D renseigne HasReplay3D : le match s'ouvre en 3D (rejeu 2D posé par applyMatchHeaderReplay
// et rejeu 3D prêt dans la scène). Lecture en mémoire ; src nil → aucun repère.
func applyMatchHeaderReplay3D(h *domain.MatchViewHeader, matchID string, src port.Replay3DAvailabilitySource) {
	if h == nil || src == nil {
		return
	}
	h.HasReplay3D = src().OpensIn3D(matchID, h.ReplayAvailable)
}

// applyMatchHeaderOvertime renseigne IsOvertime / OvertimeSeconds — deuxième
// marqueur narratif du header, à côté du badge dominance (les deux coexistent).
//
// regulation = table `game_variant_name → temps réglementaire` du titre courant
// (regulation.toml, injectée au boot). Nil/vide, variante inconnue ou durée non
// estimable → aucun flag, PAS d'erreur : un titre sans table (Halo 5) n'affiche
// simplement jamais ce badge.
func applyMatchHeaderOvertime(h *domain.MatchViewHeader, meta *domain.MatchMetaRaw, regulation map[string]int) {
	if h == nil || meta == nil {
		return
	}
	var gameplay *int
	if tl, ok := matchViewTimeline(meta); ok && tl.GameplayDurationSeconds() > 0 {
		secs := int(tl.GameplayDurationSeconds())
		gameplay = &secs
	}
	isOvertime, seconds := analysis.ResolveOvertime(strDeref(meta.GameVariantName), gameplay, regulation)
	h.IsOvertime = isOvertime
	h.OvertimeSeconds = seconds
}

// WithModeTaxonomy injecte la taxonomie de classification des modes (pair_name →
// catégorie custom), pour peupler MatchViewHeader.ModeCategory. Même taxonomie que
// MediaRepo (wire.haloInfiniteModeTaxonomy) — une seule résolution par titre.
// Zéro-value (non injectée) : ModeCategory reste vide (dégradation gracieuse).
func (s *MatchViewService) WithModeTaxonomy(t analysis.ModeTaxonomy) *MatchViewService {
	s.modeTaxonomy = t
	return s
}

// applyMatchHeaderModeCategory renseigne ModeCategory, résolu APRÈS le header pour
// la même raison que la Prolongation et le rejeu 2D juste au-dessus : la taxonomie
// est portée par le service (WithModeTaxonomy), pas par le builder — buildMatchHeader
// est déjà à la limite de paramètres du dépôt.
//
// CONTRAIREMENT à ModeUI (applyMatchHeaderMetaLabels → NormalizeModeLabel, qui
// extrait le SOUS-mode et peut perdre l'identité playlist : "Fiesta:Slayer on X" →
// "Assassin"), la taxonomie CONSERVE cette identité ("Fiesta:Slayer on X" →
// "Fiesta") : c'est la résolution de mode que matchFiestaGuard (web,
// apps/web/src/features/match-replay/replayFiesta.ts) corrèle, pas un libellé
// deviné. meta.PairName nil (donnée absente) → ModeCategory reste vide, le
// consommateur se replie sur ModeUI/PlaylistLabel.
func applyMatchHeaderModeCategory(h *domain.MatchViewHeader, meta *domain.MatchMetaRaw, taxonomy analysis.ModeTaxonomy) {
	if h == nil || meta == nil || meta.PairName == nil {
		return
	}
	h.ModeCategory = taxonomy.Classify(*meta.PairName)
}

// applyMatchHeaderScoreTimeline renseigne ScoreTimelineKind — COMMENT le bloc « Score dans
// le temps » de la vue match doit se montrer sur le mode joué (rien / barres d'instants /
// courbe).
//
// ICI ET PAS DANS LE BUILDER, pour la même raison que la Prolongation et le score : la
// table est portée par le service (buildMatchHeader est déjà à la limite de paramètres).
//
// LA SOURCE EST LE `pair_name` BRUT, dont on ne retire que le suffixe de CARTE. Deux
// libellés étaient possibles et le mauvais coûtait cher :
//
//	h.ModeUI                      LOCALE-AWARE — sous UI FR, « Slayer » y est déjà devenu
//	                              « Assassin » : aucun jeton de la table ne matcherait.
//	NormalizeModeLabel(pairName)  MANGE le jeton sur toute une famille de pair_name
//	                              (« Super Fiesta:Slayer » -> « Super Fiesta »,
//	                              « Team Slayer:Arena » -> « Arena ») : 460 matchs du
//	                              registre local au mauvais verdict, dont les 429 du mode
//	                              le plus joué du corpus (mesure du 2026-09-03).
//
// D'où `modelabel.StripMapSuffix` SEUL : le retrait du nom de carte protège des collisions
// entre un jeton de mode et un nom de carte, et rien d'autre n'est touché.
//
// LE REPLI SE DIT PAR L'ABSENCE : `curve` est le comportement par défaut du client, donc le
// servir explicitement serait redire le défaut sur chaque match. Le champ ne porte que ce
// qui CHANGE quelque chose.
//
// TITLE-AGNOSTIC : `resolve` est la règle du TITRE COURANT, injectée au boot depuis
// regulation.toml. Nil (titre sans table) → champ vide → le client garde la courbe.
// Aucune comparaison de slug.
func applyMatchHeaderScoreTimeline(
	h *domain.MatchViewHeader, meta *domain.MatchMetaRaw, resolve func(string) string,
) {
	if h == nil || meta == nil || resolve == nil || meta.PairName == nil {
		return
	}
	label := modelabel.StripMapSuffix(*meta.PairName)
	if label == "" {
		return
	}
	if kind := resolve(label); kind != mappings.ScoreTimelineCurve {
		h.ScoreTimelineKind = kind
	}
}

// applyMatchHeaderScore pose le score de l'en-tête : le libellé, ce qu'il porte (points ou
// MANCHES), et — en lecture manches — le score de l'API en information secondaire.
//
// L'ÉQUIPE DU JOUEUR EST TOUJOURS À GAUCHE (stats.TeamID), comme partout ailleurs.
//
// `roundsDecide` est la table `game_variant_name → le résultat se lit en manches`
// (regulation.toml). Table absente ou variante non déclarée → lecture en points, c'est-à-dire
// le comportement d'avant le 2026-08-29. La règle elle-même n'est PAS réécrite ici : elle vit
// dans analysis.ReadTeamScore, source unique partagée avec l'historique.
func applyMatchHeaderScore(
	h *domain.MatchViewHeader, meta *domain.MatchMetaRaw,
	stats *domain.PlayerMatchStatsRaw, roundsDecide map[string]bool,
) {
	if meta == nil {
		return
	}
	mine, theirs := int16PtrPair(meta.Team0Score, meta.Team1Score)
	myRounds, theirRounds := int16PtrPair(meta.Team0RoundsWon, meta.Team1RoundsWon)
	if stats != nil && stats.TeamID != nil && *stats.TeamID == 1 {
		mine, theirs = theirs, mine
		myRounds, theirRounds = theirRounds, myRounds
	}
	d, ok := analysis.ReadTeamScore(analysis.TeamScoreInput{
		MyPoints: mine, EnemyPoints: theirs,
		MyRoundsWon: myRounds, EnemyRoundsWon: theirRounds,
		RoundsTotal:  int16Ptr(meta.RoundsTotal),
		RoundsDecide: roundsDecide[strings.TrimSpace(strDeref(meta.GameVariantName))],
	})
	if !ok {
		return
	}
	h.ScoreLabel = analysis.FormatTeamScoreLabel(d)
	h.ScoreKind = string(d.Kind)
	mineVal, theirsVal := d.Mine, d.Theirs
	h.ScoreMine, h.ScoreTheirs = &mineVal, &theirsVal
	// Le score de l'API n'accompagne le compte de manches QUE s'il dit autre chose : en
	// lecture points, ce serait le même libellé deux fois.
	if d.Kind == analysis.ScoreKindRounds && d.Points != nil {
		h.ScorePointsLabel = analysis.FormatTeamScoreLabel(analysis.TeamScoreDisplay{
			Mine: d.Points[0], Theirs: d.Points[1],
		})
	}
}

// int16Ptr convertit un *int16 de colonne SMALLINT en *int, en préservant le nil (« colonne
// NULL » n'est pas « zéro »).
func int16Ptr(v *int16) *int {
	if v == nil {
		return nil
	}
	out := int(*v)
	return &out
}

// int16PtrPair convertit deux colonnes d'un coup — la paire est toujours lue ensemble.
func int16PtrPair(a, b *int16) (*int, *int) { return int16Ptr(a), int16Ptr(b) }

// resolveSkillIconURL retourne l'URL du badge CSR/LUSR depuis tier + sub_tier.
// Extrait de buildRankBlock pour être réutilisé par le scoreboard (tous joueurs).
func resolveSkillIconURL(tier *string, subTier *int, assetURL games.TitleAssetURLAdapter) string {
	if assetURL == nil || tier == nil || *tier == "" {
		return ""
	}
	t := *tier
	st := 0
	if subTier != nil {
		st = *subTier
	}
	if strings.EqualFold(t, "Onyx") {
		return assetURL.CSRRankImageURLOnyx()
	}
	if st >= 1 && st <= 6 {
		return assetURL.CSRRankImageURL(t, st)
	}
	return ""
}

// buildRankBlock construit le bloc rank depuis SkillRankRaw.
//
// IconURL est résolu via TitleAssetURLAdapter (CSRRankImageURL ou
// CSRRankImageURLOnyx selon le tier). Dégradation gracieuse :
//   - assetURL nil → IconURL = "" (front affiche fallback texte)
//   - rating_type CSR mais tier inconnu → IconURL = ""
//   - rating_type LUSR (custom games) → pas de badge officiel, IconURL = ""
func buildRankBlock(sr *domain.SkillRankRaw, assetURL games.TitleAssetURLAdapter) domain.MatchViewRank {
	if sr == nil {
		return domain.MatchViewRank{RatingType: "none"}
	}
	rank := domain.MatchViewRank{RatingType: sr.RatingType}
	if sr.TierLabel != nil {
		rank.TierLabel = sr.TierLabel
	}
	rank.DeltaValue = sr.RatingDelta

	// Placement : valeur numérique stockée à 0 (contrainte NOT NULL player DB)
	// mais sans signification — on n'envoie ni NumericVal ni ProgressPct pour
	// éviter "CSR 0" et la barre à 0% dans le header match view.
	isPlacement := sr.Tier != nil && strings.EqualFold(*sr.Tier, "Placement")
	if !isPlacement {
		rank.NumericVal = sr.RatingValue
	}

	// ProgressPct : position dans le sous-tier (0.0–1.0).
	// CSR : sous-paliers de 50 pts (échelle CSR propre). LUSR : rating_value continu
	// → position via la grille legacy (sous-paliers à largeurs variables ; l'ancien
	// mod-50 était faux pour LUSR). Onyx et Placement : nil.
	if !isPlacement && sr.RatingValue != nil && sr.Tier != nil && !strings.EqualFold(*sr.Tier, "Onyx") {
		if strings.EqualFold(sr.RatingType, "CSR") {
			const tierSize = 50.0
			pts := math.Mod(*sr.RatingValue, tierSize)
			if pts < 0 {
				pts += tierSize
			}
			pct := pts / tierSize
			rank.ProgressPct = &pct
		} else if pct, ok := skillv2.LegacyContinuousSubTierProgress(*sr.RatingValue); ok {
			rank.ProgressPct = &pct
		}
	}

	// Badge image — délégué au helper partagé avec le scoreboard.
	rank.IconURL = resolveSkillIconURL(sr.Tier, sr.SubTier, assetURL)
	return rank
}

// matchRadarKey est la clé du match unique que l'on passe à la résolution par match de la portée.
const matchRadarKey = "match"

// applyMatchHeaderRadarRange renseigne RadarRangeM : la portée du radar de la variante jouée, en
// mètres. La table `variante -> mètres` est celle du titre (`regulation.toml [radar_range_m]`,
// injectée par `WithRadarRange`, la même que l'onglet Tactique) ; la résolution (clé nettoyée,
// portée nulle refusée) est celle du dépôt, `mappings.PorteesDuRadarParMatch`.
//
// UNE VARIANTE SANS PORTÉE LAISSE LE CHAMP ABSENT : table nulle (titre sans radar), variante absente
// de la table ou inconnue du match. Le lecteur y lit « portée inconnue » et ne devine rien.
func applyMatchHeaderRadarRange(h *domain.MatchViewHeader, meta *domain.MatchMetaRaw, table map[string]int) {
	if h == nil || meta == nil || meta.GameVariantName == nil {
		return
	}
	portees, _ := mappings.PorteesDuRadarParMatch(table, map[string]string{matchRadarKey: *meta.GameVariantName})
	if metres, ok := portees[matchRadarKey]; ok {
		h.RadarRangeM = &metres
	}
}
