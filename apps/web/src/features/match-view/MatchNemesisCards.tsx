/**
 * MatchNemesisCards — match_view.12 (Némésis et Souffre-douleur).
 *
 * Deux cartes côte à côte sur fond bg-card (aligné sur les autres blocs) :
 *   - Némésis : adversaire qui m'a le plus éliminé.
 *   - Souffre-douleur : adversaire que j'ai le plus éliminé.
 *
 * Source : le rejeu du match quand il existe (`readFilmAntagonists`, le même modèle, le même fil et la même fonction
 * que la page de rejeu : les bots comptent) ; sinon, repli nommé sur les éliminations de
 * `combat_tab.highlight_events` (`readMatchAntagonists`), où le fil de la base ne nomme aucun bot. La fonction commune
 * des antagonistes (`lib/antagonists`) lit au dernier instant : le tenant du titre garde la carte sur une égalité.
 * Seuls les adversaires comptent (camp du film, ou camp du tableau de score en repli).
 */
import { useMemo } from 'react'

import { readFilmAntagonists } from '@/features/match-replay/matchPageAntagonists'
import { tokenCssVar, type SemanticToken } from '@/lib/accessibility'
import type { MatchHighlightEvent, MatchScoreboardRow, MatchViewHeader } from '@/lib/api/types'
import type { Locale } from '@/lib/i18n/locale'
import { useMatchReplay } from '@/lib/replay/queries'
import type { ReplayMatchContext } from '@/lib/replay/replayMatchContext'
import { themedIconSrc } from '@/lib/themedIcon'
import { useSettingsDraftStore } from '@/stores/settingsDraftStore'
import type { MatchViewText } from './i18n'
import { readMatchAntagonists, type MatchAntagonist } from './MatchNemesisCards.logic'

interface Props {
  events: readonly MatchHighlightEvent[]
  scoreboard: MatchScoreboardRow[] | null | undefined
  meXUID: string | null
  /** Le triplet qui alimente `useMatchReplay` (même contrat que les autres surfaces du film de la page). */
  playerSlug: string
  matchId: string
  header: MatchViewHeader
  locale: Locale
  t: MatchViewText
}

export function MatchNemesisCards({ events, scoreboard, meXUID, playerSlug, matchId, header, locale, t }: Props) {
  const theme = useSettingsDraftStore((state) => state.localUiPrefs.theme)
  const { data: replayDoc } = useMatchReplay(playerSlug, matchId, header.replay_available === true)

  // Pas de `return null` quand il n'y a aucun duel : on garde les deux cartes
  // titrées (Némésis / Souffre-douleur) qui affichent leur état vide
  // (`combatNoNemesis`) au lieu de faire disparaître la section.
  const { nemesis: nemesisRow, bully: bullyRow } = useMemo(() => {
    const board = scoreboard ?? []
    if (replayDoc) {
      const context: ReplayMatchContext = {
        header,
        scoreboard: board,
        highlight_events: [...events],
        media: { media_items: [] },
        source_unavailable: false,
      }
      const fromFilm = readFilmAntagonists(replayDoc, context, meXUID, locale)
      if (fromFilm) return fromFilm
    }
    return readMatchAntagonists(events, board, meXUID)
  }, [replayDoc, header, events, scoreboard, meXUID, locale])

  return (
    <div className="grid grid-cols-2 gap-4">
      <NemesisCard
        title={t.combatNemesisTitle}
        accentToken="outcome-loss"
        row={nemesisRow}
        statLine={nemesisRow ? t.combatKilledMeFmt(nemesisRow.count) : null}
        logoSrc={themedIconSrc('nemesis', theme)}
        t={t}
      />
      <NemesisCard
        title={t.combatBullyTitle}
        accentToken="outcome-win"
        row={bullyRow}
        statLine={bullyRow ? t.combatIKilledFmt(bullyRow.count) : null}
        logoSrc={themedIconSrc('victim', theme)}
        t={t}
      />
    </div>
  )
}

interface CardProps {
  title: string
  accentToken: SemanticToken
  row: MatchAntagonist | null
  /** null = etat vide (aucun duel) : la ligne de stat est masquee plutot que d afficher un 0 absurde. */
  statLine: string | null
  logoSrc: string
  t: MatchViewText
}

function NemesisCard({ title, accentToken, row, statLine, logoSrc, t }: CardProps) {
  const accent = tokenCssVar(accentToken)
  return (
    <div
      className="overflow-hidden rounded-lg border border-on-scrim/10 bg-card-dark p-5"
      style={{
        boxShadow: `inset 0 0 0 1px ${accent}33`,
      }}
    >
      <div className="flex items-center gap-3">
        <img
          src={logoSrc}
          alt=""
          aria-hidden
          className="h-12 w-12 shrink-0 object-contain opacity-75"
        />
        <div className="min-w-0 flex-1">
          <div
            className="text-xs font-semibold uppercase tracking-wider"
            style={{ color: accent }}
          >
            {title}
          </div>
          <div className="mt-1 truncate text-2xl font-bold text-on-scrim">
            {row?.gamertag ?? t.combatNoNemesis}
          </div>
          {statLine !== null && (
            <div className="mt-3 text-sm text-on-scrim/80">
              <div className="tabular-nums">{statLine}</div>
            </div>
          )}
        </div>
      </div>
    </div>
  )
}
