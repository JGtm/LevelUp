/**
 * SquadVerdict — bande verdict squad du SessionBriefing.
 *
 * 3 zones séparées visuellement :
 *   - LEFT   : team card (Score d'équipe + palier + Δ vs base)
 *   - CENTER : N+1 player cards cliquables (drill-down click)
 *   - RIGHT  : Results bar (4 segments + libellés Victoire/Défaite/...) +
 *              2 mini-cards "Matchs joués" + "Durée totale" en colonne à droite.
 *
 * Le team card, la Results bar et les mini-cards sont des "résumés" de la
 * session collective ; ils encadrent la zone clickable des player cards.
 * Bande pas affichée en mode solo (les cards Matchs/Durée restent alors dans
 * KpiGrid).
 *
 * Libellés outcomes : tirés de outcomes.toml via useOutcomeLabel() (multi-titres).
 */
import { InfoTooltip } from '@/components/ui/info-tooltip'
import type { KPIStats } from '@/lib/api/types'
import type { PlayerScoreCard, SquadScoreCard } from '@/lib/api/types'
import { tokenCssVar, type SemanticToken } from '@/lib/accessibility'
import { useOutcomeLabel } from '@/lib/i18n/fieldMappings'

import { formatDurationDhm, formatMinSec } from './format'
import { getScoreTier, type TierKey } from './tier'
import { trendSymbol, type TrendState } from './trends'
import type { BriefingTexts } from './i18n'

interface SquadVerdictProps {
  /** Absent en mode solo : team card et player cards masquées. */
  squadScore?: SquadScoreCard
  players?: PlayerScoreCard[]
  /** xuid du joueur principal (main) — affichage badge "(moi)" sur sa card. */
  activeXuid?: string
  /** xuid actuellement affiché dans la KpiGrid (drill-down). */
  viewedXuid?: string
  onSelectXuid?: (xuid: string) => void
  /** KPIs du joueur viewé — utilisé pour la Results bar à droite. */
  kpis: KPIStats
  texts: BriefingTexts
}

/** `label` est une chaîne libre du contrat : seul un palier connu sert de clé de libellé. */
function isTierKey(label: string, tiers: Record<TierKey, string>): label is TierKey {
  return Object.hasOwn(tiers, label)
}

function tierLabelOf(card: PlayerScoreCard, tiers: Record<TierKey, string>): string {
  if (isTierKey(card.label, tiers)) return tiers[card.label]
  if (card.score === undefined) return ''
  return tiers[getScoreTier(card.score).key]
}

interface OutcomeSeg {
  count: number
  token: 'outcome-win' | 'outcome-loss' | 'outcome-draw' | 'outcome-dnf'
  outcomeKey: string
  fallbackLabel: string
}

export function SquadVerdict({
  squadScore,
  players,
  activeXuid = '',
  viewedXuid = '',
  onSelectXuid,
  kpis,
  texts,
}: SquadVerdictProps) {
  const hasTeamCard = squadScore != null && players != null
  const hasPlayerCards = players != null && players.length > 0

  const teamTier = hasTeamCard ? getScoreTier(squadScore!.score) : null
  const teamLabel = teamTier ? texts.verdict.tiers[teamTier.key] : null

  const delta = hasTeamCard ? Math.round(squadScore!.score - squadScore!.base_avg) : 0
  const deltaText = hasTeamCard
    ? delta > 0
      ? texts.verdict.deltaBonusPositive(delta)
      : delta < 0
        ? texts.verdict.deltaBonusNegative(delta)
        : null
    : null
  const deltaToken: SemanticToken =
    delta > 0 ? 'divergent-pos' : delta < 0 ? 'divergent-neg' : 'divergent-neutral'

  // Results bar (right section)
  const winLabel = useOutcomeLabel('win')
  const lossLabel = useOutcomeLabel('loss')
  const tieLabel = useOutcomeLabel('tie')
  const dnfLabel = useOutcomeLabel('dnf')
  const segs: OutcomeSeg[] = [
    { count: kpis.outcomes.wins, token: 'outcome-win', outcomeKey: 'win', fallbackLabel: winLabel },
    { count: kpis.outcomes.losses, token: 'outcome-loss', outcomeKey: 'loss', fallbackLabel: lossLabel },
    { count: kpis.outcomes.ties, token: 'outcome-draw', outcomeKey: 'tie', fallbackLabel: tieLabel },
    { count: kpis.outcomes.dnf, token: 'outcome-dnf', outcomeKey: 'dnf', fallbackLabel: dnfLabel },
  ]
  const total = segs.reduce((acc, s) => acc + s.count, 0)
  const hasResults = total > 0

  return (
    <div className="flex flex-wrap items-stretch gap-4 rounded border border-border bg-background px-4 py-3">
      {/* LEFT : team card — squad mode only */}
      {hasTeamCard && teamTier && (
        <div className="min-w-[180px] rounded border border-border bg-card px-3 py-2">
          <p className="text-3xs uppercase tracking-wide text-muted-foreground">
            {texts.verdict.teamScore}
          </p>
          <div className="mt-1 flex items-baseline gap-2">
            <span
              className="text-2xl font-bold"
              style={{ color: tokenCssVar(teamTier.token) }}
            >
              {Math.round(squadScore!.score)}
            </span>
            <span className="text-xs text-muted-foreground">{teamLabel}</span>
          </div>
          {deltaText !== null && (
            <p
              className="mt-0.5 text-2xs"
              style={{ color: tokenCssVar(deltaToken) }}
            >
              {deltaText}
            </p>
          )}
        </div>
      )}

      {/* CENTER : player cards — squad mode ou solo avec performance_score */}
      {hasPlayerCards && (
      <div className="flex flex-wrap items-stretch gap-2">
        {players!.map((p) => {
          const tier = p.score === undefined ? null : getScoreTier(p.score)
          const isActive = p.xuid === activeXuid
          const isViewed = p.xuid === viewedXuid
          const trendState: TrendState =
            p.comparison === 'above' || p.comparison === 'below' || p.comparison === 'near'
              ? p.comparison
              : 'none'
          return (
            <button
              key={p.xuid || p.gamertag}
              type="button"
              onClick={() => p.xuid ? onSelectXuid?.(p.xuid) : undefined}
              className={[
                'rounded border px-3 py-2 text-left transition',
                p.xuid ? 'cursor-pointer hover:border-foreground/40' : 'cursor-default',
                isViewed
                  ? 'border-foreground/60 bg-secondary'
                  : 'border-border bg-card',
              ].join(' ')}
            >
              <div className="flex items-center justify-between gap-2">
                <p className="text-3xs uppercase tracking-wide text-muted-foreground">
                  {p.gamertag}
                  {isActive && (
                    <span className="ml-1 text-2xs opacity-60">{texts.verdict.you}</span>
                  )}
                </p>
                {trendState !== 'none' && (
                  <span
                    className="text-xs font-bold"
                    style={{
                      color: tokenCssVar(
                        trendState === 'above'
                          ? 'divergent-pos'
                          : trendState === 'below'
                            ? 'divergent-neg'
                            : 'divergent-neutral',
                      ),
                    }}
                  >
                    {trendSymbol(trendState)}
                  </span>
                )}
              </div>
              <div className="mt-1 flex items-baseline gap-2">
                <span
                  className="text-2xl font-bold"
                  style={tier ? { color: tokenCssVar(tier.token) } : undefined}
                >
                  {p.score === undefined ? (
                    <InfoTooltip content={texts.verdict.noScoreHelp} trigger={<span>—</span>} />
                  ) : (
                    Math.round(p.score)
                  )}
                </span>
                <span className="text-xs text-muted-foreground">{tierLabelOf(p, texts.verdict.tiers)}</span>
              </div>
            </button>
          )
        })}
      </div>
      )}

      {/* RIGHT : Results bar + mini-cards Matchs/Durée. La section remplit l'espace
          restant (flex-1) et centre son contenu verticalement (items-center) →
          le bloc Résultats est centré en hauteur et sa barre d'outcome s'étale
          sur la place libre à gauche des mini-cards. */}
      <div className="flex flex-1 items-center gap-3">
        {hasResults && (
          <div className="flex min-w-[200px] flex-1 flex-col justify-center gap-1.5">
            <span className="text-3xs font-semibold uppercase tracking-wider text-muted-foreground">
              {texts.rail.resultsLabel}
            </span>
            <div className="flex h-3.5 overflow-hidden rounded-sm">
              {segs.map((s) =>
                s.count > 0 ? (
                  <div
                    key={s.outcomeKey}
                    style={{ flex: s.count, backgroundColor: tokenCssVar(s.token) }}
                    title={`${s.count} ${texts.pluralize(s.count, s.fallbackLabel)}`}
                  />
                ) : null,
              )}
            </div>
            <div className="flex flex-wrap gap-3 text-3xs">
              {segs.map((s) =>
                s.count > 0 ? (
                  <span key={s.outcomeKey} className="inline-flex items-center gap-1.5">
                    <span
                      className="inline-block h-2 w-2 rounded-sm"
                      style={{ backgroundColor: tokenCssVar(s.token) }}
                    />
                    <strong>{s.count}</strong>{' '}
                    {texts.pluralize(s.count, s.fallbackLabel)}
                  </span>
                ) : null,
              )}
            </div>
          </div>
        )}
        {/* Mini-cards : Matchs joués (avec durée moy/match en inline-sub) +
            Durée totale. Affichées côte à côte à droite de la Results bar pour
            libérer 2 colonnes du KpiGrid en mode squad. Pas de fond ni de
            bordure : ces cards sont des résumés contextuels intégrés au
            bandeau verdict, le bandeau lui-même portant déjà le cadre. */}
        <div className="flex items-center gap-6 px-2">
          <div>
            <p className="text-3xs uppercase tracking-wide text-muted-foreground">
              {texts.grid.matchesPlayed}
            </p>
            <div className="mt-0.5 flex items-baseline">
              <span className="text-lg font-bold">{kpis.matches_count}</span>
              <span className="ml-1.5 text-3xs text-muted-foreground">
                {formatMinSec(kpis.avg_match_seconds)}{texts.grid.perMatch}
              </span>
            </div>
          </div>
          <div>
            <p className="text-3xs uppercase tracking-wide text-muted-foreground">
              {texts.grid.totalDuration}
            </p>
            <div className="mt-0.5">
              <span className="text-lg font-bold">
                {formatDurationDhm(kpis.total_play_seconds)}
              </span>
            </div>
          </div>
        </div>
      </div>
    </div>
  )
}
