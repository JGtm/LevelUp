/**
 * MatchCell — le match d'une ligne de la page Tâches : la carte et le mode, la date du match, et le lien qui ouvre
 * son rejeu en 3D (`?view=3d`). Sans joueur à désigner (match noté avant le suivi du joueur, aucun joueur courant), le
 * match s'écrit sans lien.
 */
import { Link } from '@tanstack/react-router'

import type { Replay3DJobMatch } from '@/features/_shared/replay3d/desktop'
import { useAppShellStore } from '@/stores/appShellStore'

import { adminAbsoluteTime, adminRelativeTime } from '../format'
import { useAdminLocale, useAdminT } from '../useAdminText'
import { matchLabelOf, replayLinkOf } from './replay3dJobsLogic'

interface MatchCellProps {
  match: Replay3DJobMatch
  /** Le joueur dont le rejeu s'ouvre, quand la ligne le sait (clip) ; sinon il se déduit du xuid du match. */
  playerSlug?: string
  /** L'étiquette d'un match que le registre n'a pas nommé, à la place de son identifiant (clip). */
  neutral?: string
}

export function MatchCell({ match, playerSlug, neutral }: MatchCellProps) {
  const tA = useAdminT()
  const locale = useAdminLocale()
  const players = useAppShellStore((s) => s.availablePlayers)
  const currentPlayerSlug = useAppShellStore((s) => s.currentPlayer?.player_slug)
  const label = matchLabelOf(match, neutral)
  const link = replayLinkOf(match, players, currentPlayerSlug, playerSlug)
  const text = (
    <>
      <span className={label.fallback ? 'font-mono text-xs' : 'font-medium'}>{label.primary}</span>
      {label.secondary && <span className="text-muted-foreground"> · {label.secondary}</span>}
    </>
  )
  return (
    <div>
      {link ? (
        <Link
          to="/{-$lang}/t/$titleSlug/players/$playerSlug/matches/$matchId/replay"
          params={link}
          search={{ view: '3d' as const }}
          title={tA('admin.tasks.r3d.open_3d')}
          className="text-foreground hover:underline"
        >
          {text}
        </Link>
      ) : (
        <span className="text-foreground">{text}</span>
      )}
      {match.played_at && (
        <div className="text-xs text-muted-foreground" title={adminAbsoluteTime(match.played_at, locale)}>
          {adminRelativeTime(match.played_at, locale)}
        </div>
      )}
    </div>
  )
}
