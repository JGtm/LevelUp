/**
 * ClipActionBar — LA BARRE D'ACTION DES CLIPS, sous la liste des temps forts (onglet « Temps forts » de Médias, section
 * de la page du match) : « N moments cochés · environ X s de vidéo », « Voir la file », « Tout décocher » et « Générer les
 * clips », et sur la ligne d'en-dessous l'état de la file (rendu en cours et son pourcentage, clips en attente, motif de
 * pause).
 *
 * TROIS VUES. Sans la capacité `can_render_clips` : aucune barre (la page dit que la génération demande l'application de
 * bureau). Capacité sans le droit de générer (un invité) : l'état de la file et la mention « Lecture seule », rien d'autre.
 * Administrateur : la barre entière ; « Voir la file » mène à l'onglet Tâches de l'administration. Sans moment coché,
 * la barre garde sa place et dit quoi faire : jamais une action impossible.
 */
import { Link } from '@tanstack/react-router'

import { Button } from '@/components/ui/button'
import { tokenCssVar } from '@/lib/accessibility/semantic-tokens'

import { diskWarning, queueLine, type QueueLine } from './clipStateLogic'
import { useClipPicking, useClipStates, useClipsAvailability, useClipsText } from './useClips'

const BAR_CLASS =
  'flex flex-wrap items-center justify-between gap-x-4 gap-y-2 rounded-lg border border-border bg-card px-3 py-2.5'
const STICKY_SHADOW = '0 -8px 16px color-mix(in srgb, var(--background) 70%, transparent)'

/** La ligne d'état de la file : rendu en cours (avec sa fine barre), clips en attente, motif de pause. */
function QueueStatusLine({ line }: { line: QueueLine }) {
  const t = useClipsText()
  const parts = [
    line.runningPercent !== null ? t.bar.running(line.runningPercent) : '',
    line.waiting > 0 ? t.bar.waiting(line.waiting) : '',
    line.blockMessage,
  ].filter(Boolean)
  return (
    <span className="flex items-center gap-2" data-testid="clip-queue-line">
      <span className="text-xs text-muted-foreground">{parts.join(' · ')}</span>
      {line.runningPercent !== null && (
        <span
          role="progressbar"
          aria-label={t.bar.running(line.runningPercent)}
          aria-valuemin={0}
          aria-valuemax={100}
          aria-valuenow={line.runningPercent}
          className="h-1 w-24 flex-none overflow-hidden rounded-sm bg-muted"
        >
          <span className="block h-full bg-primary transition-[width]" style={{ width: `${line.runningPercent}%` }} />
        </span>
      )}
    </span>
  )
}

/** L'avertissement de place, en couleur d'alerte : le disque des clips dépasse le seuil réglé. */
function DiskWarning({ message }: { message: string }) {
  return (
    <span className="text-xs" style={{ color: tokenCssVar('warning') }} data-testid="clip-disk-warning">
      {message}
    </span>
  )
}

export interface ClipActionBarProps {
  playerSlug: string
  /** Section d'un seul match : seuls les moments cochés de ce match comptent et partent. */
  scopeMatchId?: string
  /** Collée au bas de la zone de défilement (onglet « Temps forts ») ; sinon dans le flux (page du match). */
  sticky?: boolean
}

export function ClipActionBar({ playerSlug, scopeMatchId, sticky }: ClipActionBarProps) {
  const { available, canGenerate, isAdmin } = useClipsAvailability()
  const t = useClipsText()
  const { queue } = useClipStates()
  const picking = useClipPicking(playerSlug, scopeMatchId)
  if (!available) return null

  const line = queueLine(queue)
  const warning = diskWarning(queue)
  const status = line || warning ? (
    <>
      {line && <QueueStatusLine line={line} />}
      {warning && <DiskWarning message={warning} />}
    </>
  ) : null
  const style = sticky ? { position: 'sticky' as const, bottom: 0, zIndex: 5, boxShadow: STICKY_SHADOW } : undefined

  if (!canGenerate) {
    if (!status) return null
    return (
      <div className={BAR_CLASS} style={style} role="region" aria-label={t.bar.ariaLabel} aria-live="polite">
        {status}
        <span className="text-xs text-muted-foreground">{t.bar.readOnly}</span>
      </div>
    )
  }

  const count = picking.picks.length
  return (
    <div className={BAR_CLASS} style={style} role="region" aria-label={t.bar.ariaLabel} aria-live="polite">
      <span className="flex flex-col gap-0.5">
        {count > 0 ? (
          <span className="text-sm">
            <b>{count}</b> {t.bar.pickedNoun(count)} · {t.bar.seconds(picking.seconds)}
          </span>
        ) : (
          <span className="text-sm text-muted-foreground">{t.bar.hint}</span>
        )}
        {status}
      </span>
      <span className="flex flex-wrap items-center gap-3">
        {isAdmin && (
          <Link to="/admin/tasks" className="text-xs text-primary hover:underline">
            {t.bar.viewQueue}
          </Link>
        )}
        {count > 0 && (
          <>
            <button type="button" onClick={picking.clear} className="text-xs text-muted-foreground hover:text-foreground hover:underline">
              {t.bar.clear}
            </button>
            <Button type="button" onClick={picking.generate} disabled={picking.generating}>
              {picking.generating ? t.bar.generating : t.bar.generate}
            </Button>
          </>
        )}
      </span>
    </div>
  )
}
