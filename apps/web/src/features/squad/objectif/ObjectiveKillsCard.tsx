/**
 * ObjectiveKillsCard — « Éliminations liées à l'objectif, par match à objectif » (Escouade › Emprise, section
 * Objectif ; Sessions, sous-groupe Objectif). Même grandeur et même cumul que les Séries temporelles, lus dans
 * `block.objective_kills` (calcul serveur, jamais refait ici).
 *
 * Pleine page : une barre par joueur et par match à objectif, légende en pied de carte (un joueur seul : la
 * légende se tait), puis les tuiles de cumul de chaque joueur (six totaux, aides sur le VIP à part).
 * Vue compacte (tiroir de comparaison de Sessions) : la valeur NORMALISÉE seule, la moyenne par match à
 * objectif de chaque joueur et son dénominateur, sans graphe ni totaux.
 * Sans match mesuré, la carte garde son titre et le dit dans un bloc en pointillé.
 */
import { useCallback, useMemo } from 'react'

import { ChartCard, type ChartSeries } from '@/components/charts/ChartCard'
import { ObjectiveTotalsTiles } from '@/features/_shared/objectiveTotals/ObjectiveTotalsTiles'
import { InfoTooltip } from '@/components/ui/info-tooltip'
import { tokenCssVar } from '@/lib/accessibility'
import type { SquadFormesBlock } from '@/lib/api/types'
import { intlLocale } from '@/lib/formatters/intlLocale'
import type { Locale } from '@/lib/i18n/locale'

import { formatMatchTime } from '../formes/format'
import { buildObjectiveKillsOption, killsPlayerToken } from './objectiveKillsChart'
import { buildObjectiveKillsModel, type KillsMatch, type KillsPlayer, type ObjectiveKillsModel } from './objectiveKills.logic'
import { OBJECTIVE_KILLS_TEXT, type ObjectiveKillsText } from './objectiveKillsText'
import { ObjectifFrame, ObjectifLegend, ObjectifPlaceholder } from './ObjectifFrame'

const CHART_HEIGHT = 220

interface Props {
  block: SquadFormesBlock | null | undefined
  /** Le nom d'un joueur du bloc (gamertag) ; vide : un repli est choisi. */
  playerName: (xuid: string) => string
  locale: Locale
  /** Vue compacte normalisée du tiroir de comparaison de Sessions. */
  compact?: boolean
}

export function ObjectiveKillsCard({ block, playerName, locale, compact = false }: Props) {
  const t = OBJECTIVE_KILLS_TEXT[locale]
  const model = useMemo(() => buildObjectiveKillsModel(block), [block])
  const nameOf = useCallback((xuid: string) => playerName(xuid) || xuid, [playerName])
  const num = useMemo(() => new Intl.NumberFormat(intlLocale(locale), { maximumFractionDigits: 2 }), [locale])

  const series = useMemo<ChartSeries<KillsPlayer>[]>(
    () => (model ? [{ key: 'objective-kills', datapoints: model.players }] : []),
    [model],
  )
  const buildOption = useCallback(() => {
    if (!model) return {}
    return buildObjectiveKillsOption(model, {
      matchLabel: (i: number, m: KillsMatch) => formatMatchTime(m.startTime, locale) || `#${i + 1}`,
      playerName: nameOf,
      barTip: t.barTip,
      axisName: t.axisName,
    })
  }, [model, locale, nameOf, t])

  if (!model) {
    return (
      <ObjectifFrame title={t.title} info={t.info} testId="objective-kills">
        <ObjectifPlaceholder notice={t.empty} testId="objective-kills-empty" />
      </ObjectifFrame>
    )
  }

  if (compact) {
    return (
      <ObjectifFrame title={t.title} info={t.info} testId="objective-kills">
        <KillsCompact model={model} nameOf={nameOf} num={num} t={t} />
      </ObjectifFrame>
    )
  }

  const legend =
    model.players.length > 1 ? (
      <ObjectifLegend
        ariaLabel={t.ariaLabel}
        items={model.players.map((p, i) => ({
          kind: 'square' as const,
          label: nameOf(p.xuid),
          color: tokenCssVar(killsPlayerToken(i)),
        }))}
      />
    ) : undefined

  return (
    <div className="space-y-3" data-testid="objective-kills">
      <ChartCard
        title={
          <span className="flex items-center gap-1.5">
            {t.title}
            <InfoTooltip content={t.info} />
          </span>
        }
        series={series}
        height={CHART_HEIGHT}
        renderer="svg"
        buildOption={buildOption}
        legend={legend}
      />
      <KillsTotals model={model} nameOf={nameOf} num={num} t={t} locale={locale} />
    </div>
  )
}

interface PartsProps {
  model: ObjectiveKillsModel
  nameOf: (xuid: string) => string
  num: Intl.NumberFormat
  t: ObjectiveKillsText
}

/** Vue compacte : la valeur normalisée de chaque joueur (moyenne par match à objectif) et son dénominateur. */
function KillsCompact({ model, nameOf, num, t }: PartsProps) {
  return (
    <dl className="space-y-2" data-testid="objective-kills-compact">
      {model.players.map((p) => (
        <div key={p.xuid} className="flex items-baseline justify-between gap-3">
          <dt className="min-w-0 truncate text-xs text-muted-foreground">
            {model.players.length > 1 ? nameOf(p.xuid) : t.perMatch}
          </dt>
          <dd className="text-right">
            <span className="text-lg font-semibold tabular-nums text-foreground">
              {p.entry.per_match != null ? num.format(p.entry.per_match) : '—'}
            </span>
            <span className="block text-xs text-muted-foreground">{t.matchesFmt(p.entry.measured_matches)}</span>
          </dd>
        </div>
      ))}
    </dl>
  )
}

/** Sous le graphe : par joueur, la moyenne par match à objectif et ses tuiles de cumul. */
function KillsTotals({ model, nameOf, num, t, locale }: PartsProps & { locale: Locale }) {
  return (
    <div className="space-y-2" data-testid="objective-kills-totals">
      {model.players.map((p) => (
        <div key={p.xuid} className="space-y-1">
          {model.players.length > 1 && <p className="text-xs font-medium text-muted-foreground">{nameOf(p.xuid)}</p>}
          <div className="flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
            <span>{t.perMatch}</span>
            <span className="text-sm font-semibold tabular-nums text-foreground">
              {p.entry.per_match != null ? num.format(p.entry.per_match) : '—'}
            </span>
            <span>({t.matchesFmt(p.entry.measured_matches)})</span>
          </div>
          <ObjectiveTotalsTiles stats={p.entry.totals} locale={locale} />
        </div>
      ))}
    </div>
  )
}
