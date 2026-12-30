import { intlLocale } from '@/lib/formatters/intlLocale'
import type { Locale } from '@/lib/i18n/locale'

type Axis = { type?: string; axisLabel?: { formatter?: unknown } & Record<string, unknown> }

/**
 * ECharts écrit les graduations d'un axe de valeurs à l'américaine (« 2,000 », « 0.5 »), quelle que soit la langue
 * de l'interface. Un axe de valeurs sans `formatter` reçoit donc le format de nombre de la langue ; un axe qui en
 * fournit un le garde.
 */
export function axesDansLaLangue<T extends object | undefined>(option: T, locale: Locale): T {
  if (!option) return option
  const nf = new Intl.NumberFormat(intlLocale(locale), { maximumFractionDigits: 6 })
  const formatter = (value: number) => nf.format(value)
  const un = (axis: Axis): Axis =>
    axis?.type === 'value' && !axis.axisLabel?.formatter
      ? { ...axis, axisLabel: { ...axis.axisLabel, formatter } }
      : axis
  const { xAxis, yAxis } = option as { xAxis?: Axis | Axis[]; yAxis?: Axis | Axis[] }
  const tous = (axes: Axis | Axis[]) => (Array.isArray(axes) ? axes.map(un) : un(axes))
  return {
    ...option,
    ...(xAxis ? { xAxis: tous(xAxis) } : {}),
    ...(yAxis ? { yAxis: tous(yAxis) } : {}),
  } as T
}
