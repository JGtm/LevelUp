/**
 * TabBadgePill — la pastille de compteur d'un onglet : fond discret, nombre coloré par un jeton sémantique, et un point
 * qui pulse quand la tâche qu'elle compte travaille. Même gabarit que le badge d'état de l'administration
 * (`StatusBadge`) ; posée sur les onglets de l'administration et sur l'onglet « Galerie » de Médias.
 */
import { tokenCssVar, type SemanticToken } from '@/lib/accessibility/semantic-tokens'

export interface TabBadgePillProps {
  count: number
  /** Jeton de couleur du nombre et du point. */
  token: SemanticToken
  /** Point animé : la tâche comptée travaille. */
  pulse?: boolean
  /** Nom accessible, quand le nombre seul ne se comprend pas. */
  label?: string
}

export function TabBadgePill({ count, token, pulse, label }: TabBadgePillProps) {
  const color = tokenCssVar(token)
  return (
    <span
      className="inline-flex min-w-[1.125rem] items-center justify-center gap-1 rounded-sm bg-muted px-1 py-0.5 text-[10px] font-semibold leading-none tabular-nums"
      style={{ color }}
      {...(label ? { role: 'img', 'aria-label': label } : {})}
    >
      {pulse && <span aria-hidden className="h-1.5 w-1.5 flex-none animate-pulse" style={{ backgroundColor: color }} />}
      {count}
    </span>
  )
}
