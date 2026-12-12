/**
 * Logique du bloc « Précision » : largeurs de la grille et de la barre, formats, tri des armes, choix
 * de la légende, aide (i) et infobulles (plan de l'affichage de la précision, 4.1 et 4.8). Les
 * composants n'en font que le rendu.
 *
 * La barre se lit sur les TIRS : le fond de la piste est le manqué, puis de gauche à droite la tête
 * (précision × part rose) et le corps (précision − tête). Têtes inconnues : un seul segment gris de la
 * largeur de la précision. Arme sans tête et titre sans tête : un seul segment bleu.
 */
import type { SemanticToken } from '@/lib/accessibility'
import type { PrecisionBlock, PrecisionLine } from '@/lib/api/types'
import { intlLocale } from '@/lib/formatters/intlLocale'
import type { Locale } from '@/lib/i18n/locale'

import { PRECISION_TEXT } from './precisionBlock.text'

// ── Tri ─────────────────────────────────────────────────────────────────────

export type PrecisionSortKey = 'shots' | 'accuracy'
export type PrecisionSortDir = 'desc' | 'asc'
export interface PrecisionSort {
  key: PrecisionSortKey
  dir: PrecisionSortDir
}

/** Défaut du tri : nombre de tirs, décroissant. */
export const DEFAULT_PRECISION_SORT: PrecisionSort = { key: 'shots', dir: 'desc' }

export function toggleSortDir(dir: PrecisionSortDir): PrecisionSortDir {
  return dir === 'desc' ? 'asc' : 'desc'
}

type Sortable = Pick<PrecisionLine, 'shots' | 'accuracy'>

/** Comparateur d'un tri, réutilisable pour un ordre calculé sur plusieurs blocs (comparaison de sessions). */
export function precisionComparator(sort: PrecisionSort): (a: Sortable, b: Sortable) => number {
  const sign = sort.dir === 'desc' ? -1 : 1
  return sort.key === 'accuracy' ? (a, b) => sign * (a.accuracy - b.accuracy) : (a, b) => sign * (a.shots - b.shots)
}

/** Copie triée (tri stable : deux armes à égalité gardent l'ordre reçu). */
export function sortPrecisionLines<T extends Sortable>(lines: readonly T[], sort: PrecisionSort): T[] {
  return [...lines].sort(precisionComparator(sort))
}

// ── Lignes du bloc ──────────────────────────────────────────────────────────

/** Raison d'une ligne grisée : arme absente d'une session comparée, arme non utilisée, film incomplet. */
export type PrecisionOffReason = 'not_in_session' | 'weapon_unused' | 'film_incomplete'

/** Une ligne affichée : une barre (avec infobulle) ou une ligne grisée (sans infobulle). */
export type PrecisionRow = PrecisionLineRow | PrecisionOffRow

export interface PrecisionLineRow {
  key: string
  label: string
  /** Petit texte gris sous le nom (« 212 tirs », « 6 matchs · 3 720 tirs », « 14 matchs »). */
  sub: string
  line: PrecisionLine
  off?: undefined
}

export interface PrecisionOffRow {
  key: string
  label: string
  sub: string
  off: PrecisionOffReason
  line?: undefined
}

function formatCount(n: number, locale: Locale): string {
  return new Intl.NumberFormat(intlLocale(locale), { maximumFractionDigits: 0 }).format(Math.round(n))
}

function formatPct(ratio: number, decimals: 0 | 1, locale: Locale): string {
  return new Intl.NumberFormat(intlLocale(locale), {
    style: 'percent',
    minimumFractionDigits: decimals,
    maximumFractionDigits: decimals,
  }).format(ratio)
}

export function shotsLabel(shots: number, locale: Locale): string {
  return PRECISION_TEXT[locale].shots(formatCount(shots, locale), Math.round(shots))
}

export function matchesLabel(matches: number, locale: Locale): string {
  return PRECISION_TEXT[locale].matches(formatCount(matches, locale), matches)
}

export function matchesShotsLabel(matches: number, shots: number, locale: Locale): string {
  return `${matchesLabel(matches, locale)} · ${shotsLabel(shots, locale)}`
}

/** Ligne à barre ; défauts : clé = arme, libellé = celui de l'API, petit texte = nombre de tirs. */
export function precisionLineRow(
  line: PrecisionLine,
  locale: Locale,
  opts: { key?: string; label?: string; sub?: string } = {},
): PrecisionLineRow {
  return {
    key: opts.key ?? line.weapon_id ?? line.label,
    label: opts.label ?? line.label,
    sub: opts.sub ?? shotsLabel(line.shots, locale),
    line,
  }
}

/** Ligne grisée ; petit texte « — » par défaut (arme absente d'une session comparée). */
export function precisionOffRow(key: string, label: string, off: PrecisionOffReason, sub = '—'): PrecisionOffRow {
  return { key, label, sub, off }
}

/**
 * Les lignes d'un bloc : « Toutes armes » (libellé du dictionnaire) puis les armes triées. Le tri ne
 * range que les armes. `totalWithMatches` : petit texte « 6 matchs · 3 720 tirs » (session, Escouade).
 */
export function precisionRowsFromBlock(
  block: PrecisionBlock,
  sort: PrecisionSort,
  locale: Locale,
  opts: { totalWithMatches?: boolean } = {},
): { total: PrecisionLineRow; rows: PrecisionLineRow[] } {
  const totalSub = opts.totalWithMatches
    ? matchesShotsLabel(block.match_count, block.total.shots, locale)
    : shotsLabel(block.total.shots, locale)
  return {
    total: precisionLineRow(block.total, locale, { key: 'total', label: PRECISION_TEXT[locale].allWeapons, sub: totalSub }),
    rows: sortPrecisionLines(block.weapons ?? [], sort).map((w) => precisionLineRow(w, locale)),
  }
}

// ── Grille et barre ─────────────────────────────────────────────────────────

/** `full` : page ; `compare` : une colonne de la comparaison de deux sessions. */
export type PrecisionGridLayout = 'full' | 'compare'

/**
 * Colonnes d'une ligne : libellé, barre, valeur. La variante étroite se décide sur la largeur du bloc
 * (conteneur `precision`, 35rem = 560 px), pas sur celle de la fenêtre : le bloc se pose aussi dans une
 * moitié de page.
 */
const GRID_CLASS: Record<PrecisionGridLayout, string> = {
  full:
    'grid grid-cols-[minmax(0,10em)_minmax(0,1fr)_9.5em] gap-3 items-center ' +
    '@max-[35rem]/precision:grid-cols-[minmax(0,6.5em)_minmax(0,1fr)_8.6em] @max-[35rem]/precision:gap-2',
  compare: 'grid grid-cols-[minmax(0,7.5em)_minmax(0,1fr)_8.8em] gap-2 items-center',
}

export function precisionGridClass(layout: PrecisionGridLayout): string {
  return GRID_CLASS[layout]
}

export type PrecisionSegmentKind = 'head' | 'body' | 'unknown'
export interface PrecisionBarSegment {
  kind: PrecisionSegmentKind
  /** Largeur en % de la piste (= des tirs). */
  widthPct: number
}

/** Jeton de couleur de chaque segment (skill `color-tokens`) ; le manqué est la piste `bg-muted`. */
export const PRECISION_SEGMENT_TOKEN: Record<PrecisionSegmentKind, SemanticToken> = {
  head: 'precision-head',
  body: 'precision-body',
  unknown: 'precision-unknown',
}

const clamp01 =(v: number) => Math.min(1, Math.max(0, Number.isFinite(v) ? v : 0))

/** Segments de la barre, de gauche à droite ; le reste de la piste est le manqué. */
export function precisionBarSegments(line: PrecisionLine): PrecisionBarSegment[] {
  const accuracyPct = clamp01(line.accuracy) * 100
  switch (line.head.state) {
    case 'known': {
      const pink = clamp01(line.head.bar_share ?? line.head.share ?? 0)
      const head = accuracyPct * pink
      return [
        { kind: 'head', widthPct: head },
        { kind: 'body', widthPct: accuracyPct - head },
      ]
    }
    case 'unknown':
      return [{ kind: 'unknown', widthPct: accuracyPct }]
    default:
      return [{ kind: 'body', widthPct: accuracyPct }]
  }
}

// ── Valeur ──────────────────────────────────────────────────────────────────

/** « 42,9 % », précédé de « ≈ » si la valeur est approximative. */
export function formatPrecisionValue(line: PrecisionLine, locale: Locale): string {
  const pct = formatPct(clamp01(line.accuracy), 1, locale)
  return line.approximate ? `≈ ${pct}` : pct
}

/** Petit texte sous la valeur ; `dot` : carré rose devant. Titre sans tête : rien. */
export function precisionCaption(line: PrecisionLine, locale: Locale): { dot: boolean; text: string } | null {
  const t = PRECISION_TEXT[locale]
  switch (line.head.state) {
    case 'known':
      return { dot: true, text: t.captionHeadShare(formatPct(clamp01(line.head.share ?? 0), 0, locale)) }
    case 'no_head':
      return { dot: false, text: t.captionNoHead }
    case 'unknown':
      return { dot: false, text: t.captionHeadUnknown }
    default:
      return null
  }
}

// ── Légende et aide ─────────────────────────────────────────────────────────

export type PrecisionLegendKey = 'head' | 'body' | 'miss' | 'unknown' | 'approx' | 'hit'

/**
 * Entrées de la légende : tête, corps, manqué ; plus « inconnu » si une ligne a des têtes inconnues,
 * plus « estimé » si une ligne est approximative. Titre sans tête : touché, manqué.
 */
export function precisionLegendKeys(rows: readonly PrecisionRow[], headCapable: boolean): PrecisionLegendKey[] {
  const lines = rows.flatMap((r) => (r.line ? [r.line] : []))
  const keys: PrecisionLegendKey[] = headCapable ? ['head', 'body', 'miss'] : ['hit', 'miss']
  if (headCapable && lines.some((l) => l.head.state === 'unknown')) keys.push('unknown')
  if (lines.some((l) => l.approximate)) keys.push('approx')
  return keys
}

/** Pastille de couleur de chaque entrée ; le manqué a la pastille de la piste, « estimé » n'en a pas. */
export const PRECISION_LEGEND_TOKEN: Partial<Record<PrecisionLegendKey, SemanticToken>> = {
  head: 'precision-head',
  body: 'precision-body',
  hit: 'precision-body',
  unknown: 'precision-unknown',
}

export function precisionLegendLabel(key: PrecisionLegendKey, locale: Locale): string {
  const t = PRECISION_TEXT[locale]
  const labels: Record<PrecisionLegendKey, string> = {
    head: t.legendHead,
    body: t.legendBody,
    miss: t.legendMiss,
    unknown: t.legendUnknown,
    approx: t.legendApprox,
    hit: t.legendHit,
  }
  return labels[key]
}

export function precisionInfoText(headCapable: boolean, locale: Locale): string {
  return headCapable ? PRECISION_TEXT[locale].infoHeadCapable : PRECISION_TEXT[locale].infoNoHead
}

// ── Infobulles et textes d'état ─────────────────────────────────────────────

/**
 * Lignes de l'infobulle d'une ligne à barre : nom et tirs, précision et touches, puis la tête selon son
 * état. Une ligne sans arme (« Toutes armes », ou le total d'un joueur) dit « des touches d'armes à
 * tête ». Titre sans tête : deux lignes.
 */
export function precisionTooltipLines(row: PrecisionLineRow, locale: Locale): string[] {
  const t = PRECISION_TEXT[locale]
  const { line } = row
  const lines = [
    `${row.label} · ${shotsLabel(line.shots, locale)}`,
    t.tipAccuracy(
      formatPct(clamp01(line.accuracy), 1, locale),
      t.hits(formatCount(line.hits, locale), Math.round(line.hits)),
      line.approximate === true,
    ),
  ]
  const head = precisionTooltipHeadLine(line, locale)
  if (head) lines.push(head)
  return lines
}

function precisionTooltipHeadLine(line: PrecisionLine, locale: Locale): string | null {
  const t = PRECISION_TEXT[locale]
  switch (line.head.state) {
    case 'known': {
      const pct = formatPct(clamp01(line.head.share ?? 0), 0, locale)
      const n = formatCount(line.head.head_hits ?? 0, locale)
      return line.weapon_id ? t.tipHeadWeapon(pct, n) : t.tipHeadTotal(pct, n)
    }
    case 'no_head':
      return t.tipNoHead
    case 'unknown':
      return t.tipHeadUnknown
    default:
      return null
  }
}

export function precisionOffText(reason: PrecisionOffReason, locale: Locale): string {
  const t = PRECISION_TEXT[locale]
  const texts: Record<PrecisionOffReason, string> = {
    not_in_session: t.offNotInSession,
    weapon_unused: t.offWeaponUnused,
    film_incomplete: t.offFilmIncomplete,
  }
  return texts[reason]
}

/**
 * Lecture du détail par arme, telle que le serveur la sert (`PrecisionBlock.detail`) : `available`,
 * `incomplete` (film insuffisant) ou `unread` (film non lu).
 */
export const PRECISION_DETAIL = { available: 'available', incomplete: 'incomplete', unread: 'unread' } as const

/** Texte du cadre pointillé d'un match sans détail par arme ; `null` quand le détail est lu. */
export function precisionNoticeText(detail: string, locale: Locale): string | null {
  if (detail === PRECISION_DETAIL.incomplete) return PRECISION_TEXT[locale].noticeIncomplete
  if (detail === PRECISION_DETAIL.unread) return PRECISION_TEXT[locale].noticeUnread
  return null
}
