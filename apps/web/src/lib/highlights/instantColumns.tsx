/**
 * instantColumns — LES COLONNES « À L'INSTANT » DES TABLEAUX DE TEMPS FORTS : ce que le match en était au début du
 * moment (score, écart de score, dominance, joueurs en vie, temps restant, F, D, A, FDA, série d'éliminations). Un seul module les définit, pour l'onglet Médias (tableau de l'Explorer)
 * et pour la page du match : mêmes colonnes, même ordre, mêmes formats que les colonnes du tableau de l'Explorer
 * (chiffres en police à chasse fixe, FDA signé teinté par l'échelle divergente, score « 30-25 »).
 *
 * Les valeurs sont servies par le serveur (`moment.instant`) : rien n'est recalculé ici. Une valeur que le serveur
 * ne sert pas (pas de calque de score, mode sans équipes) s'écrit « - ».
 *
 * Les colonnes ne se trient pas : le tri des temps forts est celui du serveur, qui n'a pas de tri par état.
 */
import type { ReactNode } from 'react'

import { tokenCssVar, type SemanticToken } from '@/lib/accessibility'
import { kdaDivergentScale } from '@/lib/accessibility/scales'
import type { HighlightInstant, HighlightMoment } from '@/lib/api/types'
import { formatFda } from '@/lib/fda'
import { formatClock } from '@/lib/replay/replayLogic'
import type { Locale } from '@/lib/i18n/locale'

import { INSTANT_TEXT, type InstantText } from './instantText'
import type { InstantLabels } from './useInstantLabels'

/** Les colonnes « à l'instant », dans l'ordre du tableau. */
export const INSTANT_COLUMN_IDS = [
  'instant_score',
  'instant_gap',
  'instant_dominance',
  'instant_alive',
  'instant_clock',
  'instant_kills',
  'instant_deaths',
  'instant_assists',
  'instant_fda',
  'instant_streak',
] as const
type InstantColumnId = (typeof INSTANT_COLUMN_IDS)[number]

/** Une colonne « à l'instant », prête pour l'un ou l'autre des tableaux. */
export interface InstantColumn {
  id: InstantColumnId
  /** En-tête sur deux lignes : le nom de la colonne, puis « à l'instant ». */
  header: ReactNode
  /** Le texte d'aide de l'en-tête. */
  help: string
  /** Colonne de chiffres : alignée à droite comme celles de l'Explorer. */
  numeric: boolean
  /** La valeur sous-jacente, ou `null` quand elle n'est pas lue (accès du tableau). */
  value: (moment: HighlightMoment) => number | string | null
  cell: (moment: HighlightMoment) => ReactNode
}

const DASH = '-'

/** La teinte du camp qui domine : celles des issues du match, comme la bande de résultats. */
const DOMINANCE_TOKEN: Record<NonNullable<HighlightInstant['dominance']>, SemanticToken> = {
  own: 'outcome-win',
  opponent: 'outcome-loss',
  tie: 'outcome-draw',
}

function scoreOf(i: HighlightInstant | undefined): string | null {
  if (!i || i.score_own == null || i.score_opponent == null) return null
  return `${i.score_own}-${i.score_opponent}`
}

/** L'écart de score signé du point de vue de l'équipe du joueur : « +4 », « -2 », « 0 ». */
function gapOf(i: HighlightInstant | undefined): number | null {
  if (!i || i.score_own == null || i.score_opponent == null) return null
  return i.score_own - i.score_opponent
}

/** Les joueurs en vie de chaque côté, l'équipe du joueur en premier : « 4 v 3 ». */
function aliveOf(i: HighlightInstant | undefined): string | null {
  if (!i || i.alive_own == null || i.alive_opponent == null) return null
  return `${i.alive_own} v ${i.alive_opponent}`
}

function countCell(n: number | null | undefined): ReactNode {
  return <span className="font-mono tabular-nums">{n ?? DASH}</span>
}

function header(name: string, t: InstantText): ReactNode {
  return (
    <span className="leading-tight">
      {name} <br />
      {t.atMoment}
    </span>
  )
}

/** Ce qui définit une colonne : son identifiant, son texte, sa valeur et sa cellule. */
interface ColumnSpec {
  id: InstantColumnId
  label: { name: string; help: string }
  numeric: boolean
  value: InstantColumn['value']
  cell: InstantColumn['cell']
}

/** Une colonne : l'en-tête sur deux lignes et l'aide viennent du dictionnaire, la valeur et la cellule de l'état du moment. */
function column(t: InstantText, spec: ColumnSpec): InstantColumn {
  const { id, label, numeric, value, cell } = spec
  return { id, header: header(label.name, t), help: label.help, numeric, value, cell }
}

const instantOf = (m: HighlightMoment) => m.instant

/** Une colonne de compteur entier : valeur lue sur l'état du moment, écrite en police à chasse fixe. */
function countColumn(
  t: InstantText,
  id: InstantColumnId,
  label: { name: string; help: string },
  read: (i: HighlightInstant | undefined) => number | null | undefined,
): InstantColumn {
  return column(t, {
    id, label, numeric: true,
    value: (m) => read(instantOf(m)) ?? null,
    cell: (m) => countCell(read(instantOf(m))),
  })
}

/** Les colonnes du match : score et dominance. */
function matchColumns(t: InstantText, labels: InstantLabels): InstantColumn[] {
  return [
    column(t, {
      id: 'instant_score', label: t.score, numeric: true,
      value: (m) => scoreOf(instantOf(m)),
      cell: (m) => <span className="text-muted-foreground font-mono">{scoreOf(instantOf(m)) ?? DASH}</span>,
    }),
    column(t, {
      id: 'instant_gap', label: t.gap, numeric: true,
      value: (m) => gapOf(instantOf(m)),
      cell: (m) => {
        const gap = gapOf(instantOf(m))
        if (gap === null) return DASH
        // Les teintes des issues du match : l'équipe du joueur mène, est menée, ou à égalité (zéro : encre neutre).
        const style = gap === 0 ? undefined : { color: tokenCssVar(gap > 0 ? 'outcome-win' : 'outcome-loss') }
        return <span className="font-mono tabular-nums" style={style}>{gap > 0 ? `+${gap}` : gap}</span>
      },
    }),
    column(t, {
      id: 'instant_dominance', label: t.dominance, numeric: false,
      value: (m) => instantOf(m)?.dominance ?? null,
      cell: (m) => {
        const d = instantOf(m)?.dominance
        if (!d) return <span className="text-muted-foreground">{DASH}</span>
        return <span style={{ color: tokenCssVar(DOMINANCE_TOKEN[d]), fontWeight: 600 }}>{d === 'tie' ? labels.tie : t.dominance[d]}</span>
      },
    }),
  ]
}

/** Les joueurs en vie de chaque côté. */
function aliveColumn(t: InstantText): InstantColumn {
  return column(t, {
    id: 'instant_alive', label: t.alive, numeric: true,
    value: (m) => aliveOf(instantOf(m)),
    cell: (m) => <span className="font-mono tabular-nums">{aliveOf(instantOf(m)) ?? DASH}</span>,
  })
}

/** Le temps restant au chrono de la manche, M:SS ; « - » quand le mode n'a pas de limite de temps. */
function clockColumn(t: InstantText): InstantColumn {
  const left = (m: HighlightMoment) => instantOf(m)?.time_left_s
  return column(t, {
    id: 'instant_clock', label: t.clock, numeric: true,
    value: (m) => left(m) ?? null,
    cell: (m) => {
      const s = left(m)
      return <span className="font-mono tabular-nums">{s == null ? DASH : formatClock(s * 1000)}</span>
    },
  })
}

/** Les colonnes du joueur : F, D, A, FDA et la série d'éliminations en cours. */
function playerColumns(t: InstantText, labels: InstantLabels, locale: Locale): InstantColumn[] {
  return [
    countColumn(t, 'instant_kills', t.kills, (i) => i?.kills),
    countColumn(t, 'instant_deaths', t.deaths, (i) => i?.deaths),
    countColumn(t, 'instant_assists', t.assists, (i) => i?.assists),
    column(t, {
      id: 'instant_fda', label: { name: labels.fda, help: t.fda.help }, numeric: true,
      value: (m) => instantOf(m)?.fda ?? null,
      cell: (m) => {
        const v = instantOf(m)?.fda
        if (v == null) return DASH
        return (
          <span className="font-mono tabular-nums font-semibold" style={{ color: tokenCssVar(kdaDivergentScale(v)) }}>
            {formatFda(v, locale)}
          </span>
        )
      },
    }),
    countColumn(t, 'instant_streak', t.streak, (i) => i?.streak),
  ]
}

/**
 * buildInstantColumns rend les colonnes « à l'instant », dans l'ordre de [INSTANT_COLUMN_IDS], dans la langue `locale`.
 * `labels` porte les libellés lus dans les mappings du titre (`useInstantLabels`).
 */
export function buildInstantColumns(locale: Locale, labels: InstantLabels): InstantColumn[] {
  const t = INSTANT_TEXT[locale]
  return [...matchColumns(t, labels), aliveColumn(t), clockColumn(t), ...playerColumns(t, labels, locale)]
}
