/**
 * Logique de la carte « Précision » des Séries temporelles (plan de l'affichage de la précision, 4.6 et
 * 4.8) : l'API sert des points compacts (tirs, touches, têtes, touches d'armes à tête), la précision et la
 * part des têtes se calculent ici. Les composants n'en font que le rendu.
 */
import type { PrecisionSeriesChartPoint } from '@/components/charts/precisionSeriesOption'
import { matchesLabel, precisionTooltipLines } from '@/components/precision/precisionBlock.logic'
import type { PrecisionLine, PrecisionSeries, PrecisionSeriesPoint, PrecisionSeriesWeapon } from '@/lib/api/types'
import { intlLocale } from '@/lib/formatters/intlLocale'
import type { Locale } from '@/lib/i18n/locale'

import { PRECISION_SERIES_TEXT } from './precisionSeries.text'

/** `chart` : une courbe ; `unused` : l'arme n'a aucun tir sur la période ; `none` : pas de série servie. */
export type PrecisionSeriesViewKind = 'chart' | 'unused' | 'none'

export interface PrecisionSeriesView {
  kind: PrecisionSeriesViewKind
  points: PrecisionSeriesChartPoint[]
  /** Axe et courbe de la part des têtes. */
  headAxis: boolean
  /** Texte à la place du graphique (`unused`). */
  message: string | null
  /** Texte sous le graphique (arme sans tête) ; jamais pour Halo 5. */
  note: string | null
  /** Contexte de l'en-tête : « 40 matchs ». */
  context: string
}

type HeadState = PrecisionSeriesWeapon['head_state']

/** L'arme choisie quand la liste du périmètre la propose, sinon « Toutes armes » (identifiant vide). */
export function effectivePrecisionWeapon(
  selected: string,
  weapons: readonly PrecisionSeriesWeapon[] | null | undefined,
): string {
  return (weapons ?? []).some((w) => w.weapon_id === selected) ? selected : ''
}

export function buildPrecisionSeriesView(series: PrecisionSeries | undefined, locale: Locale): PrecisionSeriesView {
  const text = PRECISION_SERIES_TEXT[locale]
  const raw = series?.points ?? []
  const weaponId = series?.selected_weapon_id ?? ''
  const headState: HeadState =
    (series?.weapons ?? []).find((w) => w.weapon_id === weaponId)?.head_state ?? 'unknown'
  const points = raw.map((p) => chartPoint(p, weaponId, headState, locale))
  const context = matchesLabel(raw.length, locale)
  if (!series) return { kind: 'none', points: [], headAxis: false, message: null, note: null, context }
  if (points.length === 0) {
    return { kind: 'unused', points: [], headAxis: false, message: text.weaponUnused, note: null, context }
  }
  const noHead = headState === 'no_head'
  return {
    kind: 'chart',
    points,
    headAxis: !noHead && headState !== 'unavailable' && points.some((p) => p.headShare != null),
    message: null,
    note: noHead ? text.noHeadShare : null,
    context,
  }
}

/** État de la tête d'un point : base nulle = rien à mesurer (comme une arme sans tête), tête absente = film incomplet. */
function headOf(
  p: PrecisionSeriesPoint,
  headState: HeadState,
  noBaseWeapon: boolean,
  known: boolean,
  headShare: number | null,
): PrecisionLine['head'] {
  if (headState === 'unavailable' || headState === 'no_head') return { state: headState }
  if (noBaseWeapon) return { state: 'no_head' }
  if (!known) return { state: 'unknown' }
  return { state: 'known', head_hits: p.head_hits ?? 0, share: headShare ?? undefined }
}

function chartPoint(
  p: PrecisionSeriesPoint,
  weaponId: string,
  headState: HeadState,
  locale: Locale,
): PrecisionSeriesChartPoint {
  const accuracy = p.shots > 0 ? p.hits / p.shots : null
  const noBaseWeapon = p.base_hits === 0
  const known = p.head_hits != null && p.base_hits != null && p.base_hits > 0
  const headShare = known ? (p.head_hits as number) / (p.base_hits as number) : null
  const date = new Intl.DateTimeFormat(intlLocale(locale), { day: 'numeric', month: 'short' }).format(
    new Date(p.start_time),
  )
  const label = [date, p.map_label].filter(Boolean).join(' · ')
  const tooltip = precisionTooltipLines(
    {
      key: p.match_id,
      sub: '',
      label,
      line: {
        weapon_id: weaponId,
        label,
        shots: p.shots,
        hits: p.hits,
        accuracy: accuracy ?? 0,
        head: headOf(p, headState, noBaseWeapon, known, headShare),
        zones: { state: headState === 'unavailable' ? 'unavailable' : 'unknown' },
      },
    },
    locale,
  )
  return { label: date, accuracy, headShare, tooltip }
}
