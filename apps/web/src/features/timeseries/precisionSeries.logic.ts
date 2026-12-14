/**
 * Logique de la carte « Précision » des Séries temporelles (plan de l'affichage de la précision, 4.6 et
 * 4.8) : l'API sert des points compacts (tirs, touches, têtes, touches aux zones connues), la précision et la
 * part des têtes se calculent ici. Les composants n'en font que le rendu.
 */
import type { SegmentedOption } from '@/components/ui/segmented'
import type { PrecisionSeriesChartPoint } from '@/components/charts/precisionSeriesOption'
import { matchesLabel, precisionTooltipLines } from '@/components/precision/precisionBlock.logic'
import type { PrecisionLine, PrecisionSeries, PrecisionSeriesPoint, PrecisionSeriesWeapon } from '@/lib/api/types'
import { intlLocale } from '@/lib/formatters/intlLocale'
import { fragsManifest } from '@/lib/i18n/generated/frags'
import { formatMessage } from '@/lib/i18n/format'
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
  /** Contexte de l'en-tête : « 40 matchs ». */
  context: string
}

type HeadState = PrecisionSeriesWeapon['head_state']

/**
 * Ligne de la carte : une arme, un rôle, ou « Toutes armes » (les deux vides). Les puces et la liste d'armes
 * sont exclusives : une arme choisie laisse le rôle vide, et inversement.
 */
export interface PrecisionChoice {
  weaponId: string
  role: string
}

export const ALL_WEAPONS_CHOICE: PrecisionChoice = { weaponId: '', role: '' }

/** Valeur de la rangée de puces quand une arme est choisie : aucune puce n'est pressée. */
const NO_CHIP = '#weapon'

/**
 * La ligne choisie si la liste du périmètre la propose (l'arme d'abord, puis le rôle), sinon « Toutes
 * armes » : les filtres ont pu retirer l'arme ou le rôle.
 */
export function effectivePrecisionChoice(
  chosen: PrecisionChoice,
  weapons: readonly PrecisionSeriesWeapon[] | null | undefined,
  roles: readonly string[] | null | undefined,
): PrecisionChoice {
  const weaponId = effectivePrecisionWeapon(chosen.weaponId, weapons)
  if (weaponId !== '') return { weaponId, role: '' }
  return { weaponId: '', role: (roles ?? []).includes(chosen.role) ? chosen.role : '' }
}

/** Libellé d'un rôle ; une clé hors manifeste s'écrit telle quelle, jamais `frags.role.<clé>`. */
export function precisionRoleLabel(role: string, locale: Locale): string {
  const label = formatMessage(fragsManifest, `frags.role.${role}` as never, locale)
  return label === `frags.role.${role}` ? role : label
}

/** Puces de la rangée : « Toutes armes » (valeur vide) puis un rôle par puce, dans l'ordre servi. */
export function precisionChipOptions(
  allLabel: string,
  roles: readonly string[] | null | undefined,
  locale: Locale,
): SegmentedOption<string>[] {
  return [
    { value: '', label: allLabel },
    ...(roles ?? []).map((r) => ({ value: r, label: precisionRoleLabel(r, locale) })),
  ]
}

/** Puce pressée : celle du rôle, « Toutes armes » sans arme ni rôle, aucune quand une arme est choisie. */
export function pressedChip(choice: PrecisionChoice): string {
  return choice.weaponId !== '' ? NO_CHIP : choice.role
}

/** La liste d'armes sans « Toutes armes », qui est la première puce. */
export function pickableWeapons(weapons: readonly PrecisionSeriesWeapon[] | null | undefined): PrecisionSeriesWeapon[] {
  return (weapons ?? []).filter((w) => w.weapon_id !== '')
}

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
  const roleChosen = (series?.selected_role ?? '') !== ''
  const headState: HeadState =
    (series?.weapons ?? []).find((w) => w.weapon_id === weaponId)?.head_state ?? 'unknown'
  const points = raw.map((p) => chartPoint(p, weaponId, headState, locale))
  const context = matchesLabel(raw.length, locale)
  if (!series) return { kind: 'none', points: [], headAxis: false, message: null, context }
  if (points.length === 0) {
    return { kind: 'unused', points: [], headAxis: false, message: roleChosen ? text.roleUnused : text.weaponUnused, context }
  }
  return {
    kind: 'chart',
    points,
    headAxis: headState !== 'unavailable' && points.some((p) => p.headShare != null),
    message: null,
    context,
  }
}

/**
 * État de la tête d'un point. Titre sans zones : `unavailable`, aucune ligne de tête dans l'infobulle ;
 * titre à zones, base nulle ou tête absente : `unknown` (« Têtes inconnues »).
 */
function headOf(
  p: PrecisionSeriesPoint,
  headState: HeadState,
  known: boolean,
  headShare: number | null,
): PrecisionLine['head'] {
  if (headState === 'unavailable') return { state: 'unavailable' }
  if (!known) return { state: 'unknown' }
  return { state: 'known', head_hits: p.head_hits ?? 0, share: headShare ?? undefined }
}

/**
 * Toutes les touches du match sont « sans zone » : le serveur sert une base positive SANS valeur de tête
 * (D-13). La tête n'est pas mesurable, ce n'est ni « inconnue » ni 0 %.
 */
function allUnzoned(p: PrecisionSeriesPoint): boolean {
  return p.head_hits == null && p.base_hits != null && p.base_hits > 0
}

/** Zones lues pour l'infobulle : seule la situation « tout sans zone » en porte (la précision de la ligne la relit). */
function pointZones(p: PrecisionSeriesPoint, headState: HeadState, unzoned: boolean): PrecisionLine['zones'] {
  if (headState === 'unavailable') return { state: 'unavailable' }
  if (unzoned) return { state: 'known', hits: p.base_hits ?? 0, none: p.base_hits ?? 0 }
  return { state: 'unknown' }
}

function chartPoint(
  p: PrecisionSeriesPoint,
  weaponId: string,
  headState: HeadState,
  locale: Locale,
): PrecisionSeriesChartPoint {
  const accuracy = p.shots > 0 ? p.hits / p.shots : null
  const known = p.head_hits != null && p.base_hits != null && p.base_hits > 0
  const headShare = known ? (p.head_hits as number) / (p.base_hits as number) : null
  const date = new Intl.DateTimeFormat(intlLocale(locale), { day: 'numeric', month: 'short' }).format(
    new Date(p.start_time),
  )
  const label = [date, p.map_label].filter(Boolean).join(' · ')
  const unzoned = headState !== 'unavailable' && allUnzoned(p)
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
        head: unzoned ? { state: 'known', head_hits: 0 } : headOf(p, headState, known, headShare),
        zones: pointZones(p, headState, unzoned),
      },
    },
    locale,
  )
  return { label: date, accuracy, headShare, tooltip }
}
