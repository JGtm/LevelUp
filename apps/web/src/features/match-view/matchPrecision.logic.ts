/**
 * Logique du bloc « Précision » de l'onglet Arsenal du match (plan de l'affichage de la précision, 4.2 et
 * D-19) : contexte d'en-tête, lignes et cadre d'état. Le composant `MatchPrecisionCard` n'en fait que le rendu.
 */
import {
  DEFAULT_PRECISION_SORT,
  precisionNoticeText,
  precisionRowsFromBlock,
  type PrecisionLineRow,
} from '@/components/precision/precisionBlock.logic'
import { showsZonesCard } from '@/components/precision/precisionZoneLink.logic'
import type { MatchScoreboardRow, PrecisionBlock } from '@/lib/api/types'
import { normalizeModeLabel } from '@/lib/halo/modeLabel'
import type { Locale } from '@/lib/i18n/locale'

/** Séparateur du contexte d'en-tête, celui de la maquette. */
const CONTEXT_SEPARATOR = ' · '

/** Contexte d'en-tête : « <carte> · <mode> », le mode sans la carte que le libellé brut lui colle. */
export function matchPrecisionContext(mapUI: string | null | undefined, modeUI: string | null | undefined): string {
  const map = mapUI?.trim() ?? ''
  const mode = normalizeModeLabel(modeUI, map) ?? ''
  return [map, mode].filter((part) => part !== '').join(CONTEXT_SEPARATOR)
}

export interface MatchPrecisionView {
  total: PrecisionLineRow
  rows: PrecisionLineRow[]
  /** Cadre pointillé sous « Toutes armes » quand le film n'a pas donné le détail par arme. */
  notice: string | null
}

/**
 * Les lignes du match : « Toutes armes » puis les armes par tirs décroissants (pas de tri sur le match). Un film
 * incomplet ou non lu n'a que « Toutes armes », avec son texte d'état (C13) : jamais d'arme à côté du cadre.
 */
export function matchPrecisionView(block: PrecisionBlock, locale: Locale): MatchPrecisionView {
  const { total, rows } = precisionRowsFromBlock(block, DEFAULT_PRECISION_SORT, locale)
  const notice = precisionNoticeText(block.detail, locale)
  return { total, rows: notice ? [] : rows, notice }
}

/** Nom du joueur de la page pour le contexte de la carte compacte : sa ligne du tableau des scores, sinon son identifiant de page. */
export function matchPrecisionPlayerName(scoreboard: readonly MatchScoreboardRow[], playerSlug: string): string {
  return scoreboard.find((r) => r.is_me)?.gamertag || playerSlug
}

/** Carte compacte « Zones touchées » : le titre a les zones et le film a donné le détail (pas de cadre d'état). */
export function matchShowsZonesCard(block: PrecisionBlock, view: MatchPrecisionView): boolean {
  return showsZonesCard(block) && view.notice === null
}
