/**
 * ReplayCountersBadge — LES COMPTEURS D'UNE FICHE : frags, morts, assistances, chacun à la couleur de sa statistique,
 * en une colonne F / M / A sans pastille de fond.
 *
 * DEUX SOURCES, ET ELLES NE DISENT PAS LA MÊME CHOSE. Le film publie des compteurs À L'INSTANT LU (schéma 12) : ils
 * tiquent avec la lecture, et c'est ce qu'un rejeu doit montrer. La base, elle, ne connaît que les totaux de FIN DE
 * MATCH. Tant que le film n'apparie pas ce joueur, la fiche garde les totaux de la base. UN JOUEUR NON PUBLIÉ
 * N'AFFICHE DONC PAS DE ZÉRO : `live` vaut `null`, et le bloc retombe sur la base. Un joueur sans ligne de base NI
 * compteurs n'affiche rien. Un compteur non lu s'écrit « ? », jamais zéro.
 *
 * L'INFOBULLE DIT LA SOURCE, le FDA et le score. Le FDA suit la source affichée et ne la mélange jamais (le net
 * canonique `frags + assistances/3 − morts`, cf. `lib/fda.ts`) ; un compteur non lu ne donne aucun FDA. LE SCORE
 * PERSONNEL vit dans l'infobulle, sur un joueur publié seulement : la base ne le porte pas à cet endroit, et un
 * score de match posé à côté de frags à l'instant lu mélangerait deux horloges. Garde refusée : aucune ligne.
 */
import { Fragment } from 'react'

import { tokenCssVar } from '@/lib/accessibility/semantic-tokens'
import type { MatchScoreboardRow } from '@/lib/api/types'
import { matchFda } from '@/lib/fda'
import { formatKDA } from '@/lib/formatters/number'
import type { PlayerCounters } from '@/lib/replay/scoreTimeline'

import { countersShown } from '../model/playerCardReadings'
import { REPLAY_TEXT, type ReplayLocale } from '../i18n/i18n'

export function ReplayCountersBadge({
  board,
  live,
  score,
  locale,
}: {
  board?: MatchScoreboardRow
  live: PlayerCounters | null
  /** Le score personnel à l'instant lu, tel que la fiche l'écrit ; `null` = garde refusée, rien n'est écrit. */
  score: number | null
  locale: ReplayLocale
}) {
  const t = REPLAY_TEXT[locale]
  const counters = countersShown(live, board)
  if (!counters) return <span className="rc-kda" aria-hidden />
  const parts: [number | null | undefined, 'stat-kills' | 'stat-deaths' | 'stat-assists'][] = [
    [counters.kills, 'stat-kills'],
    [counters.deaths, 'stat-deaths'],
    [counters.assists, 'stat-assists'],
  ]
  const fda = matchFda(counters)
  const label = live ? t.countersLive : t.countersMatch
  const tripletTitle = fda === null ? label : t.fdaTooltipFmt(label, formatKDA(fda, locale))
  const title = live && score !== null ? `${tripletTitle} · ${t.playerScoreLiveFmt(score)}` : tripletTitle
  return (
    <span className="rc-kda" title={title}>
      {parts.map(([v, token], i) => (
        <Fragment key={token}>
          {i > 0 && <i>/</i>}
          <b style={{ color: tokenCssVar(token) }}>{v ?? '?'}</b>
        </Fragment>
      ))}
    </span>
  )
}
