/* eslint-disable max-lines -- 2026-09-06 (lot v2 D.11, decision utilisateur 4) : hors perimetre du lot D (modele web du rejeu) : l'exemption DATE la dette, elle ne l'absout pas — le decoupage revient au lot qui touchera ce fichier. */
/**
 * MatchCard — tuile de match (Sprint 56).
 *
 * Affiche :
 *  - Image de la map (h-48, object-cover)
 *  - Titre centré `mode sur carte`
 *  - Playlist en sous-titre (+ lien vers le rejeu 2D quand l'artefact existe
 *    ET que `playerSlug` est fourni — la route de rejeu est par joueur)
 *  - Section score colorée selon le résultat avec badges narratifs
 */
import type { RecentMatchItem } from '@/lib/api/types'
import { MatchReplayLink } from '@/lib/match-nav/MatchReplayLink'
import { getPerfColor } from '@/lib/perf-color'
import { analysisPendingPartKeys, getMatchCardOutcomeStyle, getMatchNarrativeBadgeMeta } from './match-card-presentation'
import { CitationProgressRing } from './citation-progress-ring'
import { citationMastery } from '@/lib/citations/mastery'
import { CombatYieldDisplay } from './combat-yield-display'
import { MatchCardAssistedFrags } from './match-card-assisted-frags'
import { ANALYSIS_PART, hasPendingPart, isAnalysisInProgress } from '@/lib/analysis-pending/analysisPending.logic'
import { AnalysisPendingBadge } from './analysis-pending-badge'
import { MatchCardCitationsPending, MatchCardReplayPending } from './match-card-analysis-pending'
import { MedalIcon } from './MedalIcon'
import { skillDeltaScale, kdaDivergentScale, mmrDeltaScale } from '@/lib/accessibility/scales'
import { tokenCssVar } from '@/lib/accessibility'
import { dropShadowForDifficulty } from '@/lib/medalDifficulty'
import { formatMessage } from '@/lib/i18n/format'
import { effectiveDmgPerFrag, intlLocale, formatNumber } from '@/lib/formatters'
import { commonManifest, type CommonManifestKey } from '@/lib/i18n/generated/common'
import { normalizeModeLabel } from '@/lib/halo/modeLabel'
import { DEFAULT_LOCALE, type Locale } from '@/lib/i18n/locale'

export interface MatchCardProps {
  match: RecentMatchItem
  locale?: Locale
  timezone?: string
  /** Slug du joueur de la page : requis pour construire le lien vers le rejeu 2D
   *  (route par joueur). Absent → aucun lien, même si l'artefact existe. */
  playerSlug?: string
  onClick?: () => void
  onToggleFavorite?: () => void
  favoriteDisabled?: boolean
}

function formatMatchDuration(secs: number): string {
  const m = Math.floor(secs / 60)
  const s = secs % 60
  return `${m}m ${s.toString().padStart(2, '0')}s`
}

function formatMatchDateTime(isoDate: string, timezone: string, locale: Locale): string {
  const date = new Date(isoDate)
  if (isNaN(date.getTime())) return ''
  return new Intl.DateTimeFormat(intlLocale(locale), {
    timeZone: timezone,
    day: 'numeric',
    month: 'short',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  }).format(date)
}

function buildMatchHeading(match: RecentMatchItem, locale: Locale): string {
  const normalizedMode = normalizeModeLabel(match.mode_ui, match.map_ui)
  const connector = formatMessage(commonManifest, 'common.match_card.heading_connector', locale)

  if (normalizedMode && match.map_ui) {
    return `${normalizedMode} ${connector} ${match.map_ui}`
  }

  // Dernier repli (mode ET carte absents) : plus de composite pré-assemblé côté
  // Go (`title` supprimé le 2026-09-07, lot M5 L2 — D5, jamais de texte composé
  // côté backend) — même texte-clé que le placeholder d'image ci-dessous.
  return normalizedMode ?? match.map_ui ?? formatMessage(commonManifest, 'common.match_card.map_unknown', locale)
}

export function MatchCard({ match: m, locale = DEFAULT_LOCALE, timezone = 'UTC', playerSlug, onClick, onToggleFavorite, favoriteDisabled }: MatchCardProps) {
  const heading = buildMatchHeading(m, locale)
  // Analyse du film en cours (serveur : analysis_pending) : pastille + emplacements en attente
  // à la place des trous. Jamais sur une tuile dont l'analyse est finie.
  const analysisPending = m.analysis_pending === true
  // « En cours » seulement si un décodage porte sur CE match, sinon « en attente ».
  const analysisInProgress = isAnalysisInProgress(m)
  // Chaque emplacement regarde SA cause : le rejeu ne s'annonce pas quand seules les citations
  // manquent (film absent : aucun rejeu ne viendra).
  const killSourcePending = hasPendingPart(m, ANALYSIS_PART.killSource)
  const citationsPending = hasPendingPart(m, ANALYSIS_PART.citations)
  const replayPending = hasPendingPart(m, ANALYSIS_PART.replay)
  const t = (key: CommonManifestKey) => formatMessage(commonManifest, key, locale)
  // KDA NET ((k+a/3)−d) pour les 2 titres (API Infinite / FDA Halo 5), possiblement
  // negatif -> echelle divergente autour de 0 (jamais kdScale).
  const outcomeStyle = getMatchCardOutcomeStyle(m.outcome_tone)
  const scoreLabel = m.score_label?.trim() ?? ''
  const narrativeBadges = m.narrative_badges ?? []

  const perfScore = m.performance_score_relative
  const skillValue = m.skill_rating_value
  const skillType = m.skill_rating_type ?? 'LUSR'
  const skillTierLabel = m.skill_tier_label
  const skillDelta = m.skill_rating_delta
  const skillBadgeURL = m.skill_rank_image_url
  // Perf absente PARCE QUE la chaîne de performance du match est encore en
  // calibration (< 10 matchs éligibles) : on affiche « En placement (X/Y) » à la
  // place du grand nombre, JAMAIS un 0 (un 0 se lirait comme la pire perf possible
  // alors qu'aucune perf n'existe). Signal back perf_placement_* — même source que
  // le badge des colonnes Perf/ΔPerf de l'Explorer. Absent (chaîne calibrée) → le
  // bloc perf reste simplement masqué, comme avant.
  const perfPlacementDone = m.perf_placement_done
  const perfPlacementTotal = m.perf_placement_total
  const showPerfPlacement =
    perfScore == null && perfPlacementDone != null && perfPlacementTotal != null
  const hasPerfOrSkill = perfScore != null || skillValue != null || showPerfPlacement

  const kills = m.kills ?? 0
  const assists = m.assists ?? 0
  const deaths = m.deaths ?? 0
  const hasKDA = m.kills != null || m.assists != null || m.deaths != null
  const kdaTotal = kills + assists + deaths
  // Segments non vides de la barre composite, dans l'ordre frags / assistances / morts.
  const kdaSegments = (
    [
      { token: 'stat-kills', count: kills },
      { token: 'stat-assists', count: assists },
      { token: 'stat-deaths', count: deaths },
    ] as const
  ).filter((seg) => seg.count > 0)

  const hasDamageBar = m.offensive_conversion != null || m.defensive_resistance != null
  // Dégâts par frag-équivalent (frags + assists/3) : aligné sur offensive_conversion
  // (% = effective_hp_to_kill / dmgPerKill, baseline title-aware côté back). Dégâts/mort
  // restent bruts (pas d'assists en défense).
  const dmgPerKill = effectiveDmgPerFrag(m.damage_dealt, kills, assists)
  const dmgPerDeath = m.damage_taken != null && deaths > 0 ? m.damage_taken / deaths : null

  const hasAccuracyLine = m.accuracy != null || m.avg_life_secs != null

  const isWithFriends = m.is_with_friends
  const rankInTeam = m.rank_in_team
  const hasMatchMeta = isWithFriends != null || rankInTeam != null

  return (
    <div
      className="rounded-xl overflow-hidden border border-border bg-card flex flex-col h-full transition-colors"
    >
      {/* Image de la map — ratio 16/9, rogné sans déformation */}
      <div className="relative aspect-video bg-muted overflow-hidden flex-shrink-0">
        {m.map_image_url ? (
          <img
            src={m.map_image_url}
            alt={m.map_ui ?? t('common.match_card.map_unknown')}
            className="w-full h-full object-cover"
            loading="lazy"
            onError={(e) => {
              e.currentTarget.style.display = 'none'
              e.currentTarget.nextElementSibling?.removeAttribute('style')
            }}
          />
        ) : null}
        <div
          className="w-full h-full flex items-center justify-center text-muted-foreground text-xs"
          style={m.map_image_url ? { display: 'none' } : undefined}
        >
          {m.map_ui ?? t('common.match_card.map_unknown')}
        </div>

        {/* Pastille « Analyse en cours » en overlay coin supérieur droit (+ infobulle) */}
        {analysisPending && (
          <AnalysisPendingBadge locale={locale} inProgress={analysisInProgress} parts={analysisPendingPartKeys(m)} />
        )}

        {/* Bouton favori en overlay coin supérieur gauche */}
        {onToggleFavorite && (
          <button
            type="button"
            aria-label={m.is_favorite ? t('common.match_card.favorite_remove') : t('common.match_card.favorite_add')}
            disabled={favoriteDisabled}
            onClick={(e) => {
              e.stopPropagation()
              onToggleFavorite()
            }}
            className="absolute top-2 left-2 rounded-full p-1 bg-scrim/40 hover:bg-scrim/60 transition-colors disabled:opacity-40"
          >
            {m.is_favorite ? (
              <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20" fill="#f59e0b" className="h-4 w-4" aria-hidden="true"> {/* color-allow(hex): amber gold pour étoile favori — CLAUDE.md règle 12 (warning/amber UI générique) */}
                <path d="M9.049 2.927c.3-.921 1.603-.921 1.902 0l1.07 3.292a1 1 0 00.95.69h3.462c.969 0 1.371 1.24.588 1.81l-2.8 2.034a1 1 0 00-.364 1.118l1.07 3.292c.3.921-.755 1.688-1.54 1.118l-2.8-2.034a1 1 0 00-1.175 0l-2.8 2.034c-.784.57-1.838-.197-1.539-1.118l1.07-3.292a1 1 0 00-.364-1.118L2.98 8.72c-.783-.57-.38-1.81.588-1.81h3.461a1 1 0 00.951-.69l1.07-3.292z" />
              </svg>
            ) : (
              <svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" strokeWidth={1.5} stroke="#f59e0b" className="h-4 w-4" aria-hidden="true"> {/* color-allow(hex): amber gold pour étoile favori (outline) — CLAUDE.md règle 12 */}
                <path strokeLinecap="round" strokeLinejoin="round" d="M11.48 3.499a.562.562 0 011.04 0l2.125 5.111a.563.563 0 00.475.345l5.518.442c.499.04.701.663.321.988l-4.204 3.602a.563.563 0 00-.182.557l1.285 5.385a.562.562 0 01-.84.61l-4.725-2.885a.563.563 0 00-.586 0L6.982 20.54a.562.562 0 01-.84-.61l1.285-5.386a.562.562 0 00-.182-.557l-4.204-3.602a.562.562 0 01.321-.988l5.518-.442a.563.563 0 00.475-.345L11.48 3.5z" />
              </svg>
            )}
          </button>
        )}
      </div>

      {/* Corps */}
      <div className="flex flex-1 flex-col gap-3 px-3 py-3">
        <div className="min-h-[3.5rem] flex flex-col justify-center space-y-1 text-center">
          {onClick ? (
            <button
              type="button"
              onClick={onClick}
              className="group mx-auto inline-flex items-center gap-1 text-sm font-semibold text-foreground leading-tight hover:underline cursor-pointer bg-transparent border-none p-0"
            >
              {m.is_ranked && <MatchCardRankedIcon />}
              {heading}
              <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="currentColor" className="h-3 w-3 shrink-0 opacity-40 group-hover:opacity-90 transition-opacity" aria-hidden="true">
                <path d="M6.22 8.72a.75.75 0 0 0 1.06 1.06l5.22-5.22v1.69a.75.75 0 0 0 1.5 0v-3.5a.75.75 0 0 0-.75-.75h-3.5a.75.75 0 0 0 0 1.5h1.69L6.22 8.72Z" />
                <path d="M3.5 6.75c0-.69.56-1.25 1.25-1.25H7A.75.75 0 0 0 7 4H4.75A2.75 2.75 0 0 0 2 6.75v4.5A2.75 2.75 0 0 0 4.75 14h4.5A2.75 2.75 0 0 0 12 11.25V9a.75.75 0 0 0-1.5 0v2.25c0 .69-.56 1.25-1.25 1.25h-4.5c-.69 0-1.25-.56-1.25-1.25v-4.5Z" />
              </svg>
            </button>
          ) : (
            <p className="inline-flex items-center gap-1 text-sm font-semibold text-foreground leading-tight">
              {m.is_ranked && <MatchCardRankedIcon />}
              {heading}
            </p>
          )}
          {m.playlist_ui && (
            <p className="text-xs text-muted-foreground leading-tight">{m.playlist_ui}</p>
          )}
          <div
            data-testid="match-card-badges-row"
            className="min-h-[1.625rem] flex flex-wrap items-center justify-center gap-1.5 pt-1"
          >
            {narrativeBadges.map((badgeType) => {
              const badgeMeta = getMatchNarrativeBadgeMeta(badgeType, locale)
              if (!badgeMeta) return null
              return (
                <span
                  key={badgeType}
                  className="rounded px-2 py-1 text-2xs font-black uppercase tracking-label-xs"
                  style={{
                    backgroundColor: badgeMeta.color,
                    color: badgeMeta.textColor,
                  }}
                >
                  {badgeMeta.label}
                </span>
              )
            })}
          </div>
        </div>

        <div
          data-testid="match-card-stats-panel"
          className="-mx-3 flex flex-col items-center justify-center border-y px-3 py-2 text-center"
          style={{
            backgroundColor: outcomeStyle.panelBackground,
            borderColor: outcomeStyle.panelBorder,
          }}
        >
          <p
            data-testid="match-card-score"
            className="text-2xl font-bold leading-none tracking-tight"
            style={{ color: outcomeStyle.scoreColor }}
          >
            {scoreLabel}
          </p>
        </div>

        {/* Badge solo/escouade + placement + rejeu — zone réservée h fixe pour alignement */}
        <div className="min-h-[2rem] flex items-center justify-center gap-3">
          {hasMatchMeta && (
            <>
            {isWithFriends != null && (
              <span
                className="rounded-full px-2.5 py-0.5 text-2xs font-bold uppercase tracking-wider leading-none"
                style={isWithFriends
                  ? { backgroundColor: 'rgba(56,189,248,0.15)', color: '#38bdf8' } // color-allow(hex, fonction-couleur): bleu sky pour pill "Escouade"
                  : { backgroundColor: 'rgba(168,85,247,0.15)', color: '#a855f7' } // color-allow(hex, fonction-couleur): violet pour pill "Solo"
                }
              >
                {isWithFriends ? t('common.match_card.squad') : t('common.match_card.solo')}
              </span>
            )}
            {rankInTeam != null && (
              <span className="text-2xs font-medium text-muted-foreground leading-none">
                {t('common.match_card.placement_prefix')}{rankInTeam}
              </span>
            )}
            </>
          )}
          {/* Bouton rejeu 2D, à DROITE du placement (retour utilisateur 2026-09-09) :
              il vivait collé au nom de playlist, en icône nue de 20x16 px à 60 %
              d'opacité — invisible en pratique sur une tuile. Rendu UNIQUEMENT si
              l'artefact existe (has_replay) : jamais de lien vers un 404. Hors du
              `hasMatchMeta` : un match sans placement ni badge garde son bouton. */}
          {playerSlug && (
            <MatchReplayLink
              available={m.has_replay === true}
              available3D={m.has_replay_3d === true}
              matchId={m.match_id}
              playerSlug={playerSlug}
              label={t('common.match_card.replay_aria')}
              variant="button"
            />
          )}
          {/* Rejeu pas encore là mais en route : puce en pointillés à la place du bouton absent. */}
          {playerSlug && replayPending && m.has_replay !== true && <MatchCardReplayPending locale={locale} inProgress={analysisInProgress} />}
        </div>

        {/* Bloc perf + skill rating + barre KDA */}
        {(hasPerfOrSkill || hasKDA || hasDamageBar) && (
          <div className="-mx-3 mb-2 bg-muted/40 overflow-hidden">
            {/* Ligne du haut : Performance + Skill — centrée */}
            {hasPerfOrSkill && (
              <div className="flex items-center justify-center gap-0 pt-3 pb-1.5">
                {/* Colonne gauche : Performance */}
                {perfScore != null && (
                  <div className="flex flex-col items-center justify-center shrink-0 px-3 gap-0.5">
                    <span
                      className="text-[36px] font-black leading-none"
                      style={{ color: getPerfColor(perfScore) }}
                    >
                      {perfScore}
                    </span>
                    <span className="text-2xs font-medium leading-none text-muted-foreground">{t('common.match_card.performance')}</span>
                  </div>
                )}
                {/* Perf en cours de calibration : mention compacte à la place du
                    grand nombre (jamais un 0 fabriqué pour une perf inexistante). */}
                {showPerfPlacement && (
                  <div className="flex flex-col items-center justify-center shrink-0 px-3 gap-0.5">
                    <span className="text-2xs italic text-muted-foreground text-center">
                      {formatMessage(commonManifest, 'common.home.rank_placement_progress', locale, {
                        completed: perfPlacementDone ?? 0,
                        total: perfPlacementTotal ?? 0,
                      })}
                    </span>
                    <span className="text-2xs font-medium leading-none text-muted-foreground">
                      {t('common.match_card.performance')}
                    </span>
                  </div>
                )}
                {/* Séparateur vertical fin */}
                {(perfScore != null || showPerfPlacement) && skillValue != null && (
                  <div className="w-px self-stretch bg-border shrink-0 my-1" />
                )}
                {/* Colonne droite : Skill rating */}
                {skillValue != null && (
                  <div className="flex items-center gap-2 px-3">
                    {/* Badge de rang */}
                    {skillBadgeURL && (
                      <img
                        src={skillBadgeURL}
                        alt={skillTierLabel ?? skillType}
                        className="h-[44px] w-[44px] shrink-0 object-contain"
                        loading="lazy"
                      />
                    )}
                    {/* Infos texte */}
                    <div className="flex flex-col gap-1">
                      {/* Titre du rang */}
                      {skillTierLabel && (
                        <span className="text-sm font-bold text-foreground leading-none">
                          {skillTierLabel}
                        </span>
                      )}
                      {/* Delta sur sa propre ligne */}
                      {skillDelta != null && (
                        <span
                          className="text-xs font-semibold leading-none"
                          style={{ color: tokenCssVar(skillDeltaScale(skillDelta)) }}
                        >
                          {skillDelta >= 0 ? '+' : ''}{formatNumber(skillDelta, locale, 1)} {t('common.units.points_short')}
                        </span>
                      )}
                    </div>
                  </div>
                )}
              </div>
            )}

            {/* Barre composite frags / assistances / décès */}
            {hasKDA && (
              <div data-testid="match-card-kda-bar" className="px-3 pt-2.5 pb-1">
                {/* Les bouts arrondis sont portés par les SEGMENTS (premier / dernier), comme
                    combat-yield-bar : un conteneur `rounded-full overflow-hidden` rognait ses
                    enfants sans anti-crénelage aux coins — le dernier segment (morts) débordait
                    de la pilule et se lisait plus épais / décalé (constaté 2026-09-19). */}
                <div className="h-2 w-full flex">
                  {kdaSegments.map((seg, i) => (
                    <div
                      key={seg.token}
                      className={`h-full ${i === 0 ? 'rounded-l-full' : ''} ${i === kdaSegments.length - 1 ? 'rounded-r-full' : ''}`}
                      style={{ width: `${(seg.count / kdaTotal) * 100}%`, backgroundColor: tokenCssVar(seg.token) }}
                    />
                  ))}
                </div>
                <div className="flex justify-center gap-5 mt-2">
                  <div className="flex flex-col items-center gap-0.5">
                    <span className="text-sm font-bold text-foreground leading-none">{kills}</span>
                    <span className="text-2xs font-medium leading-none" style={{ color: tokenCssVar('stat-kills') }}>{t('common.match_card.frags')}</span>
                  </div>
                  <div className="flex flex-col items-center gap-0.5">
                    <span className="text-sm font-bold text-foreground leading-none">{assists}</span>
                    <span className="text-2xs font-medium leading-none" style={{ color: tokenCssVar('stat-assists') }}>{t('common.match_card.assists')}</span>
                  </div>
                  <div className="flex flex-col items-center gap-0.5">
                    <span className="text-sm font-bold text-foreground leading-none">{deaths}</span>
                    <span className="text-2xs font-medium leading-none" style={{ color: tokenCssVar('stat-deaths') }}>{t('common.match_card.deaths')}</span>
                  </div>
                </div>
                {/* Part des frags assistés par un coéquipier (film analysé). L'emplacement est
                    RÉSERVÉ (même hauteur sans mesure) : sur la grille de l'accueil, les tuiles
                    voisines gardent leurs stats alignées, qu'elles aient une mesure ou non. */}
                <MatchCardAssistedFrags assisted={m.assisted_frags} locale={locale} analysisPending={killSourcePending} analysisInProgress={analysisInProgress} />
              </div>
            )}

            {/* Barre composite rendement offensif / résistance défensive */}
            {hasDamageBar && (
              <>
                {m.kda != null && (
                  <div className="flex items-center justify-center gap-0 pt-2.5 pb-2">
                    {/* Colonne gauche : Tirs à la tête — espace réservé même si absent */}
                    <div className="w-16 flex flex-col items-center gap-0.5">
                      {m.headshot_kills != null && m.headshot_kills > 0 ? (
                        <>
                          <span className="text-lg font-black text-foreground leading-none">{m.headshot_kills}</span>
                          <span className="text-2xs font-medium leading-none text-muted-foreground">{t('common.match_card.headshots')}</span>
                        </>
                      ) : null}
                    </div>
                    {/* Centre : KDA */}
                    <div className="flex flex-col items-center gap-0.5 px-3">
                      <span
                        className="text-2xl font-black leading-none"
                        style={{ color: tokenCssVar(kdaDivergentScale(m.kda)) }}
                      >
                        {formatNumber(m.kda, locale, 2)}
                      </span>
                      <span className="text-2xs font-medium leading-none text-muted-foreground">{t('common.match_card.kda')}</span>
                    </div>
                    {/* Colonne droite : Frags parfaits — espace réservé même si absent */}
                    <div className="w-16 flex flex-col items-center gap-0.5">
                      {m.perfect_kills != null && m.perfect_kills > 0 ? (
                        <>
                          <span className="text-lg font-black leading-none" style={{ color: tokenCssVar('perf-tier-3') }}>{m.perfect_kills}</span>
                          <span className="text-2xs font-medium leading-none" style={{ color: tokenCssVar('perf-tier-3') }}>{t('common.match_card.perfect_kills')}</span>
                        </>
                      ) : null}
                    </div>
                  </div>
                )}
              <div data-testid="match-card-damage-bar" className="px-3 pt-2.5 pb-2">
                <CombatYieldDisplay
                  className="w-full"
                  offensiveConversion={m.offensive_conversion}
                  defensiveResistance={m.defensive_resistance}
                  dmgPerKill={dmgPerKill}
                  dmgPerDeath={dmgPerDeath}
                  align="center"
                />
              </div>
            </>)}

            {/* Précision et vie moyenne */}
            {hasAccuracyLine && (
              <div data-testid="match-card-accuracy-line" className="px-3 pt-2.5 pb-2 flex justify-center gap-5">
                {m.accuracy != null && (
                  <div className="flex flex-col items-center gap-0.5">
                    <span className="text-sm font-bold text-foreground leading-none">{m.accuracy.toFixed(0)} %</span>
                    <span className="text-2xs font-medium leading-none text-muted-foreground">{t('common.match_card.accuracy')}</span>
                  </div>
                )}
                {m.avg_life_secs != null && (
                  <div className="flex flex-col items-center gap-0.5">
                    <span className="text-sm font-bold text-foreground leading-none">{formatNumber(m.avg_life_secs, locale, 1)} s</span>
                    <span className="text-2xs font-medium leading-none text-muted-foreground">{t('common.match_card.avg_life')}</span>
                  </div>
                )}
              </div>
            )}

            {/* MMR face-off : Équipe vs Adversaires */}
            {m.team_mmr != null && m.enemy_mmr != null && (
              <div data-testid="match-card-mmr" className="px-3 pt-2.5 pb-2 flex flex-col items-center gap-1">
                <div className="flex w-full items-center">
                  <div className="flex flex-1 flex-col items-center gap-0.5">
                    <span className="text-sm font-bold text-foreground leading-none">{Math.round(m.team_mmr)}</span>
                    <span className="text-2xs font-medium leading-none text-muted-foreground">{t('common.match_card.team')}</span>
                  </div>
                  <div className="w-8 flex justify-center">
                    <span className="text-muted-foreground/50 text-[13px] leading-none">⟷</span>
                  </div>
                  <div className="flex flex-1 flex-col items-center gap-0.5">
                    <span className="text-sm font-bold text-foreground leading-none">{Math.round(m.enemy_mmr)}</span>
                    <span className="text-2xs font-medium leading-none text-muted-foreground">{t('common.match_card.enemies')}</span>
                  </div>
                </div>
                {m.delta_mmr != null && (
                  <span
                    className="rounded px-1.5 py-0.5 text-[9px] font-bold leading-none"
                    style={(() => {
                      const t = mmrDeltaScale(m.delta_mmr)
                      const c = tokenCssVar(t)
                      return {
                        backgroundColor: `color-mix(in srgb, ${c} 15%, transparent)`,
                        color: c,
                      }
                    })()}
                  >
                    {m.delta_mmr > 0 ? `+${Math.round(m.delta_mmr)}` : Math.round(m.delta_mmr)}
                  </span>
                )}
              </div>
            )}

            {/* Médailles — max 4, triées par count DESC */}
            {m.top_medals && m.top_medals.length > 0 && (
              <div
                data-testid="match-card-medals"
                className="px-3 pb-2.5 pt-2 flex justify-center gap-3 border-t border-border/40 mt-2"
              >
                {m.top_medals.slice(0, 4).map((medal) => (
                  <div
                    key={medal.medal_id}
                    title={medal.description ?? medal.name ?? undefined}
                    className="flex flex-col items-center gap-0.5 cursor-default"
                  >
                    {(() => {
                      const glow = dropShadowForDifficulty(medal.difficulty ?? undefined)
                      return (
                        <MedalIcon
                          imageUrl={medal.image_url}
                          spriteSheet={medal.sprite_sheet}
                          spriteLeft={medal.sprite_left}
                          spriteTop={medal.sprite_top}
                          spriteWidth={medal.sprite_width}
                          spriteHeight={medal.sprite_height}
                          label={medal.name ?? String(medal.medal_id)}
                          size={32}
                          className="object-contain"
                          style={glow ? { filter: glow } : undefined}
                        />
                      )
                    })()}
                    {medal.name && medal.name.trim() !== '' && (
                      <span className="text-[9px] text-muted-foreground/80 leading-tight text-center max-w-[40px] truncate">
                        {medal.name}
                      </span>
                    )}
                    <span className="text-[9px] font-semibold text-foreground/70 leading-none">
                      ×{medal.count}
                    </span>
                  </div>
                ))}
              </div>
            )}

            {/* Citations pas encore calculées : trois cercles en pointillés à la place du vide */}
            {citationsPending && !(m.top_citations && m.top_citations.length > 0) && (
              <MatchCardCitationsPending locale={locale} inProgress={analysisInProgress} />
            )}

            {/* Citations — max 3, filtrées et triées par delta DESC */}
            {m.top_citations && m.top_citations.length > 0 && (
              <div
                data-testid="match-card-citations"
                className="px-3 pb-2.5 pt-2 flex justify-center gap-3 border-t border-border/40 mt-2"
              >
                {m.top_citations.map((cit) => {
                  // Maîtrisée = palier final franchi (cette partie OU avant), sinon
                  // anneau plein 100 %. Doit s'afficher en doré/✓ et non « en cours »
                  // même pour une maîtrise antérieure (cas commendations natives H5).
                  // Décision via le chokepoint partagé (titre-agnostic).
                  const isMastered = citationMastery(cit)
                  return (
                    <div
                      key={cit.key}
                      title={cit.description ?? cit.name}
                      className="flex flex-col items-center gap-0.5 cursor-default"
                    >
                      <CitationProgressRing
                        pct={cit.progress_pct}
                        imageUrl={cit.image_url ?? undefined}
                        isMastered={isMastered}
                        isNewlyMastered={cit.is_newly_mastered}
                      />
                      {cit.name && (
                        <span className="text-[9px] text-muted-foreground/80 leading-tight text-center max-w-[40px] truncate">
                          {cit.name}
                        </span>
                      )}
                      <span className="text-[9px] font-semibold text-info leading-none">
                        +{cit.delta}
                      </span>
                      {isMastered && (
                        <span className="text-[8px] font-bold text-warning leading-none">
                          {t('common.match_card.mastered')}
                        </span>
                      )}
                    </div>
                  )
                })}
              </div>
            )}
          </div>
        )}
      </div>

      {/* Footer : durée et date/heure du match — ancré en bas de la tuile */}
      {(m.duration_secs != null && m.duration_secs > 0 || m.started_at) && (
        <div
          data-testid="match-card-footer"
          className="border-t border-border px-3 py-2 text-center bg-muted/30"
        >
          {m.duration_secs != null && m.duration_secs > 0 && (
            <p className="text-3xs text-muted-foreground leading-tight">
              <span className="font-semibold text-muted-foreground/90">{t('common.match_card.duration_label')}</span>{' '}
              {formatMatchDuration(m.duration_secs)}
            </p>
          )}
          {m.started_at && (
            <p className="text-3xs text-muted-foreground/70 leading-tight">
              <span className="font-semibold text-muted-foreground/90">{t('common.match_card.date_label')}</span>{' '}
              {formatMatchDateTime(m.started_at, timezone, locale)}
            </p>
          )}
        </div>
      )}
    </div>
  )
}

// ── MatchCardRankedIcon ────────────────────────────────────────────────────
// Bouclier compact (h-3 w-3) pour les tuiles de match classé.

function MatchCardRankedIcon() {
  return (
    <svg
      xmlns="http://www.w3.org/2000/svg"
      viewBox="0 0 24 24"
      fill="currentColor"
      className="h-3 w-3 shrink-0"
      aria-hidden="true"
    >
      {/* currentColor uniquement — couleur hérité du contexte */}
      <path
        fillRule="evenodd"
        d="M12 1.5a.75.75 0 0 1 .493.186l7.5 6.75A.75.75 0 0 1 20.25 9v6a6.75 6.75 0 0 1-13.5 0V9a.75.75 0 0 1 .257-.564l7.5-6.75A.75.75 0 0 1 12 1.5Zm0 1.652L5.25 9.283V15a5.25 5.25 0 0 0 10.5 0V9.283L12 3.152Z"
        clipRule="evenodd"
      />
      <path d="m11.47 10.22-1.5 1.5a.75.75 0 0 0 1.06 1.06l.97-.97.97.97a.75.75 0 1 0 1.06-1.06l-1.5-1.5a.75.75 0 0 0-1.06 0Z" />
    </svg>
  )
}
