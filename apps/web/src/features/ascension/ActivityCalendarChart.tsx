/**
 * ActivityCalendarChart — calendrier d'activité de l'onglet Parcours.
 *
 * Une grille de 13 semaines (colonnes) × 7 jours (lignes, lundi en haut), SANS ECharts : c'est un
 * problème de mise en page (cellules carrées, jours vides visibles), que CSS grid résout en une
 * déclaration, alors qu'un axe catégoriel ECharts étire les cases à la taille du conteneur et ne
 * dessine que les jours qui portent une valeur. Les 91 cases existent toujours ; un jour sans match
 * est une case vide discrète, un jour joué prend une teinte de la rampe NEUTRE de fréquence
 * (jetons sémantiques, CVD-safe). La dernière colonne est la semaine qui contient `until` ; les
 * jours à venir de cette semaine sont des cases vides.
 */
import type { CSSProperties } from 'react'

import { ChartCard } from '@/components/charts/ChartCard'
import { heatmapRampTokens } from '@/components/charts/heatmapColors'
import { tipNumberAuto } from '@/components/charts/tipNumber'
import { tokenCssVar } from '@/lib/accessibility'
import { calendarChartText, dowLabels, formatDate, intlLocale } from '@/lib/formatters'
import { useAppShellStore } from '@/stores/appShellStore'
import type { ManifestLocale } from '@/lib/i18n/format'
import { getAscensionText } from './i18n'
import type { ActivityDay } from './types'

const DAY_MS = 86_400_000
/** Nombre de semaines affichées (colonnes). */
export const CALENDAR_WEEKS = 13
/** Teintes de la rampe, du plus faible au plus fort (mélange entre les deux jetons de fréquence). */
const LEVEL_PERCENTS = [25, 50, 75, 100] as const

interface ActivityCalendarChartProps {
  /** Dernier jour de la fenêtre (« YYYY-MM-DD », UTC) ; la dernière colonne est sa semaine. */
  until: string
  days: ActivityDay[]
  /** Rendu nu : ni titre ni cadre, pour une carte dont le bandeau porte déjà le titre. */
  bare?: boolean
}

/** Parse un jour UTC "YYYY-MM-DD" en Date UTC minuit (pas de dérive TZ locale). */
function toUTCDate(s: string): Date {
  const [y, m, d] = s.split('-').map(Number)
  return new Date(Date.UTC(y, (m || 1) - 1, d || 1))
}

/** Index du jour de semaine, lundi = 0 … dimanche = 6 (aligné backend `dow`). */
function mondayIndex(date: Date): number {
  return (date.getUTCDay() + 6) % 7
}

export interface CalendarCell {
  week: number
  weekday: number
  count: number
  date: string
}

export interface CalendarGrid {
  /** Toujours `CALENDAR_WEEKS` × 7 cases, par semaine puis par jour. */
  cells: CalendarCell[]
  weeks: number
  maxCount: number
}

/** Projette les jours joués sur la grille complète 13 semaines × 7 jours (jours vides inclus). */
// eslint-disable-next-line react-refresh/only-export-components
export function buildCalendarGrid(until: string, days: ActivityDay[]): CalendarGrid {
  const end = toUTCDate(until)
  const lastMonday = end.getTime() - mondayIndex(end) * DAY_MS
  const originMonday = lastMonday - (CALENDAR_WEEKS - 1) * 7 * DAY_MS

  const counts = new Map<string, number>()
  for (const d of days) {
    if (d.count > 0) counts.set(d.date, (counts.get(d.date) ?? 0) + d.count)
  }

  let maxCount = 0
  const cells: CalendarCell[] = []
  for (let i = 0; i < CALENDAR_WEEKS * 7; i++) {
    const date = new Date(originMonday + i * DAY_MS).toISOString().slice(0, 10)
    const count = counts.get(date) ?? 0
    if (count > maxCount) maxCount = count
    cells.push({ week: Math.floor(i / 7), weekday: i % 7, count, date })
  }
  return { cells, weeks: CALENDAR_WEEKS, maxCount }
}

/** Niveau d'intensité 1..4 d'un jour joué (0 = jour sans match). */
// eslint-disable-next-line react-refresh/only-export-components
export function intensityLevel(count: number, maxCount: number): number {
  if (count <= 0 || maxCount <= 0) return 0
  return Math.min(LEVEL_PERCENTS.length, Math.max(1, Math.ceil((count / maxCount) * LEVEL_PERCENTS.length)))
}

const [RAMP_LOW, RAMP_HIGH] = heatmapRampTokens('frequency')

function levelColor(level: number): string {
  const pct = LEVEL_PERCENTS[level - 1]
  return `color-mix(in srgb, ${tokenCssVar(RAMP_HIGH)} ${pct}%, ${tokenCssVar(RAMP_LOW)})`
}

const CELL_STYLE: CSSProperties = { aspectRatio: '1 / 1' }

function CalendarLegend({ less, more }: { less: string; more: string }) {
  return (
    <div className="mt-2 flex items-center justify-center gap-1 text-[10px] text-muted-foreground">
      <span>{less}</span>
      <span className="inline-block size-2.5 rounded-[2px] bg-muted" aria-hidden />
      {LEVEL_PERCENTS.map((_, i) => (
        <span key={i} className="inline-block size-2.5 rounded-[2px]" style={{ backgroundColor: levelColor(i + 1) }} aria-hidden />
      ))}
      <span>{more}</span>
    </div>
  )
}

function CalendarGridView({ until, days }: { until: string; days: ActivityDay[] }) {
  const locale = useAppShellStore((s) => s.locale) as ManifestLocale
  const t = getAscensionText(locale)
  const grid = buildCalendarGrid(until, days)
  const labels = dowLabels(locale)
  const matchesLabel = calendarChartText(locale).matches
  return (
    <div data-testid="activity-calendar-grid" className="mx-auto w-full" style={{ maxWidth: '28rem' }}>
      <div
        className="grid gap-[3px]"
        style={{ gridTemplateColumns: `auto repeat(${grid.weeks}, minmax(0, 1fr))` }}
        role="img"
        aria-label={t.activityCalendarAria}
      >
        {labels.map((label, row) => (
          <span
            key={label}
            className="flex items-center pr-1.5 text-[10px] leading-none text-muted-foreground"
            style={{ gridColumn: 1, gridRow: row + 1 }}
          >
            {label}
          </span>
        ))}
        {grid.cells.map((c) => {
          const level = intensityLevel(c.count, grid.maxCount)
          const day = formatDate(c.date, intlLocale(locale), { dateStyle: 'long', timeZone: 'UTC' })
          return (
            <span
              key={c.date}
              data-testid={`activity-cell-${c.date}`}
              data-count={c.count}
              title={c.count > 0 ? `${day} : ${tipNumberAuto(c.count)} ${matchesLabel}` : day}
              className={level === 0 ? 'rounded-[2px] bg-muted' : 'rounded-[2px]'}
              style={{
                ...CELL_STYLE,
                gridColumn: c.week + 2,
                gridRow: c.weekday + 1,
                ...(level > 0 ? { backgroundColor: levelColor(level) } : {}),
              }}
            />
          )
        })}
      </div>
      <CalendarLegend less={t.activityCalendarLegendLess} more={t.activityCalendarLegendMore} />
    </div>
  )
}

/**
 * Le calendrier quand sa lecture a échoué : le bloc garde son titre et le dit (constat traduit), au lieu de
 * disparaître de l'onglet — une absence silencieuse laissait croire que la fonction n'existe pas.
 */
export function ActivityCalendarUnavailable({ height }: { height?: number }) {
  const locale = useAppShellStore((s) => s.locale) as ManifestLocale
  const t = getAscensionText(locale)
  return (
    <section aria-label={t.activityCalendarAria} data-testid="activity-calendar-unavailable">
      <ChartCard
        title={t.activityCalendarTitle}
        series={[]}
        error={new Error(t.activityCalendarUnavailable)}
        buildOption={() => ({})}
        height={height ?? 180}
      />
    </section>
  )
}

export function ActivityCalendarChart({ until, days, bare = false }: ActivityCalendarChartProps) {
  const locale = useAppShellStore((s) => s.locale) as ManifestLocale
  const t = getAscensionText(locale)
  const hasPlayed = days.some((d) => d.count > 0)

  return (
    <section aria-label={t.activityCalendarAria}>
      {hasPlayed ? (
        <>
          {bare ? null : <h3 className="mb-2 text-sm font-medium">{t.activityCalendarTitle}</h3>}
          <CalendarGridView until={until} days={days} />
        </>
      ) : (
        // Aucun jour joué : la grille n'a rien à dire, l'état vide en pointillé la remplace.
        <ChartCard
          {...(bare ? { frameless: true } : { title: t.activityCalendarTitle })}
          series={[]}
          emptyMessage={t.activityCalendarEmpty}
          buildOption={() => ({})}
          height={180}
        />
      )}
    </section>
  )
}
