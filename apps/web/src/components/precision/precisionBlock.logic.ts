/**
 * Logique du bloc « Précision » : largeurs de la grille et de la barre, formats, tri des armes, choix
 * de la légende, aide (i) et infobulles (plan de l'affichage de la précision, 4.1 et 4.8). Les
 * composants n'en font que le rendu.
 *
 * La barre décomposée par zone (segments, couleurs, légende, infobulles de segment) vit dans
 * `precisionBar.logic.ts`.
 */
import { fragClassOfServed, type FragClassKey } from '@/lib/accessibility/scales/fragClass'
import type { PrecisionBlock, PrecisionLine } from '@/lib/api/types'
import { intlLocale } from '@/lib/formatters/intlLocale'
import type { Locale } from '@/lib/i18n/locale'

import { precisionZoneView } from './precisionBar.logic'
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
  /** Classe de l'arme (pastille devant le nom) ; absente pour « Toutes armes », un groupe ou une classe inconnue. */
  weaponClass?: FragClassKey
  /** Ligne en retrait : une arme sous la ligne de son rôle dépliée. */
  indent?: boolean
  /** Ligne dépliable : les lignes qu'elle montre quand elle est dépliée. */
  group?: PrecisionRowGroup
  off?: undefined
}

/** Une ligne qui se déplie (bouton avec chevron) sur d'autres lignes, affichées en retrait. */
interface PrecisionRowGroup {
  expanded: boolean
  children: readonly PrecisionRow[]
}

export interface PrecisionOffRow {
  key: string
  label: string
  sub: string
  off: PrecisionOffReason
  indent?: boolean
  line?: undefined
}

export function formatCount(n: number, locale: Locale): string {
  return new Intl.NumberFormat(intlLocale(locale), { maximumFractionDigits: 0 }).format(Math.round(n))
}

export function formatPct(ratio: number, decimals: 0 | 1, locale: Locale): string {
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

export function weaponsLabel(weapons: number, locale: Locale): string {
  return PRECISION_TEXT[locale].weapons(formatCount(weapons, locale), weapons)
}

export function matchesShotsLabel(matches: number, shots: number, locale: Locale): string {
  return `${matchesLabel(matches, locale)} · ${shotsLabel(shots, locale)}`
}

/** Clé d'une ligne d'arme : l'identifiant de l'arme, à défaut (absent ou vide) son libellé. */
export function precisionLineKey(line: PrecisionLine): string {
  return line.weapon_id || line.label
}

/** Ligne à barre ; défauts : clé = arme, libellé = celui de l'API, petit texte = nombre de tirs. */
export function precisionLineRow(
  line: PrecisionLine,
  locale: Locale,
  opts: { key?: string; label?: string; sub?: string; indent?: boolean; withClass?: boolean } = {},
): PrecisionLineRow {
  const weaponClass = opts.withClass === false ? undefined : fragClassOfServed(line.weapon_class)
  return {
    key: opts.key ?? precisionLineKey(line),
    label: opts.label ?? line.label,
    sub: opts.sub ?? shotsLabel(line.shots, locale),
    line,
    ...(weaponClass ? { weaponClass } : {}),
    ...(opts.indent ? { indent: true } : {}),
  }
}

/** Ligne grisée ; petit texte « — » par défaut (arme absente d'une session comparée). */
export function precisionOffRow(
  key: string,
  label: string,
  off: PrecisionOffReason,
  sub = '—',
  indent = false,
): PrecisionOffRow {
  return { key, label, sub, off, ...(indent ? { indent: true } : {}) }
}

/**
 * Les lignes d'un bloc : « Toutes armes » (libellé résolu par le serveur, `total.label`) puis les armes triées. Le tri ne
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
    total: precisionLineRow(block.total, locale, { key: 'total', sub: totalSub }),
    rows: sortPrecisionLines(block.weapons ?? [], sort).map((w) => precisionLineRow(w, locale)),
  }
}

// ── Grille et barre ─────────────────────────────────────────────────────────

/** `full` : page ; `compare` : une colonne de la comparaison de deux sessions. */
export type PrecisionGridLayout = 'full' | 'compare'

/**
 * Sous 35rem (560 px) de liste : libellé et valeur sur une ligne, la barre dessous sur toute la largeur. Sous 22rem
 * (une colonne de joueur de l'Escouade) : libellé, valeur et barre l'un sous l'autre, le nom n'est jamais coupé en
 * plein mot.
 */
const STACKED_GRID =
  'grid grid-cols-1 gap-x-3 gap-y-1 items-center @min-[22rem]/precision-rows:grid-cols-[minmax(0,1fr)_auto]'

/**
 * Colonnes d'une ligne : libellé, barre, valeur. L'empilement se décide sur la largeur de la LISTE (conteneur
 * `precision-rows`, posé par `PrecisionRowList`), pas sur celle de la fenêtre ni du bloc : la liste se pose aussi
 * dans une moitié de page ou à côté d'une silhouette.
 */
const GRID_CLASS: Record<PrecisionGridLayout, string> = {
  full: `${STACKED_GRID} @min-[35rem]/precision-rows:grid-cols-[minmax(0,12em)_minmax(0,1fr)_9.5em]`,
  compare: `${STACKED_GRID} @min-[35rem]/precision-rows:grid-cols-[minmax(0,11em)_minmax(0,1fr)_8.8em]`,
}

/** Place de la barre (ou du cadre « arme non utilisée ») : sous le libellé et la valeur, puis entre les deux. */
export const PRECISION_BAR_CELL =
  'order-3 @min-[22rem]/precision-rows:col-span-2 @min-[35rem]/precision-rows:order-2 @min-[35rem]/precision-rows:col-span-1'

/** Place de la valeur : sous le libellé, puis à sa droite, puis en dernière colonne. */
export const PRECISION_VALUE_CELL =
  'order-2 @min-[22rem]/precision-rows:text-end @min-[35rem]/precision-rows:order-3 @min-[35rem]/precision-rows:text-start'

/** Contenu de la valeur : pourcentage et têtes sur une même ligne quand elle est seule, l'un sous l'autre sinon. */
export const PRECISION_VALUE_CONTENT =
  'flex w-full min-w-0 flex-wrap items-baseline justify-between gap-x-2 @min-[22rem]/precision-rows:block'

export function precisionGridClass(layout: PrecisionGridLayout): string {
  return GRID_CLASS[layout]
}

export const clamp01 = (v: number) => Math.min(1, Math.max(0, Number.isFinite(v) ? v : 0))

/** « 42,9 % », précédé de « ≈ » si la valeur est approximative. */
export function formatPrecisionValue(line: PrecisionLine, locale: Locale): string {
  const pct = formatPct(clamp01(line.accuracy), 1, locale)
  return line.approximate ? `≈ ${pct}` : pct
}

// ── Aide ────────────────────────────────────────────────────────────────────

/** Aide (i) du bloc : titre qui fournit les zones (Halo Infinite) ou précision seule (Halo 5). */
export function precisionInfoText(zonesCapable: boolean, locale: Locale): string {
  return zonesCapable ? PRECISION_TEXT[locale].infoZones : PRECISION_TEXT[locale].infoNoZones
}

// ── Infobulle de ligne et textes d'état ─────────────────────────────────────

/**
 * Lignes de l'infobulle d'une ligne à barre (libellé et valeur) : nom et tirs, précision et touches, puis
 * les têtes, pour toute arme et pour « Toutes armes ». Têtes inconnues : « Têtes inconnues » ; titre sans
 * zones : deux lignes.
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
    case 'known':
      // D-13 : toutes les touches sans zone = tête non mesurable, jamais « 0 % ».
      if (precisionZoneView(line).state === 'nozone') return t.tipHeadNoZone
      return t.tipHead(formatPct(clamp01(line.head.share ?? 0), 0, locale), formatCount(line.head.head_hits ?? 0, locale))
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
