/**
 * Replay3dToolbar — LES COMMANDES POSÉES SUR LA SCÈNE, en haut à gauche : la caméra (première personne, troisième
 * personne, libre), la vue de dessus, et la barre de la haute définition (« Passer en haute définition », son
 * avancement, « Annuler »). Le coin haut droit reste au bouton « Vue » de la page, le coin bas gauche à la mini-carte.
 *
 * Rien n'est inactif : un état sans action n'a pas de bouton (une haute définition qui échoue sans nouvel essai
 * possible dit seulement pourquoi). Aucune logique : `highBarOf` a lu l'état.
 */
import type { CameraMode3d } from '@jgtm/infinite-theater-3d-scene'

import { Button } from '@/components/ui/button'

import { REPLAY_TEXT, type ReplayLocale } from '../i18n/i18n'
import type { Scene3dText } from '../i18n/scene3d.i18n'
import { ProgressBar } from './ProgressBar'
import { percentOf, type HighBar } from './scene3dStageLogic'
import type { Replay3dStageProps } from './useReplay3dLayer'

const PANEL = 'rounded-md border border-border bg-card/85 backdrop-blur-sm'
const CAMERAS: readonly { mode: CameraMode3d; label: (t: Scene3dText) => string }[] = [
  { mode: 'fp', label: (t) => t.cameraFirst },
  { mode: 'tp', label: (t) => t.cameraThird },
  { mode: 'free', label: (t) => t.cameraFree },
]

function segmentClass(active: boolean): string {
  return `h-full cursor-pointer rounded px-2.5 text-xs font-medium transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring ${
    active ? 'bg-primary text-primary-foreground' : 'text-muted-foreground hover:bg-accent hover:text-accent-foreground'
  }`
}

function CameraGroup({ camera, t }: { camera: Replay3dStageProps['camera']; t: Scene3dText }) {
  return (
    <div className="flex items-center gap-1.5">
      <div role="radiogroup" aria-label={t.cameraGroup} className={`inline-flex h-8 items-center gap-0.5 p-0.5 ${PANEL}`}>
        {CAMERAS.map((c) => (
          <button
            key={c.mode}
            type="button"
            role="radio"
            aria-checked={camera.mode === c.mode}
            onClick={() => camera.setMode(c.mode)}
            className={segmentClass(camera.mode === c.mode)}
          >
            {c.label(t)}
          </button>
        ))}
      </div>
      <button
        type="button"
        aria-pressed={camera.top}
        onClick={camera.toggleTop}
        className={`h-8 ${PANEL} ${segmentClass(camera.top)}`}
      >
        {t.topView}
      </button>
    </div>
  )
}

/** Le libellé de la barre de la haute définition. */
function highLabel(high: HighBar, t: Scene3dText): string {
  switch (high.kind) {
    case 'active':
      return t.highActive
    case 'building':
      return high.preparing ? t.highPreparing : t.highBuilding(percentOf(high.progress))
    case 'queued':
      return t.highQueued(high.position)
    case 'failed':
      return high.message || t.failedFallback
    case 'no_space':
      return high.message || t.noSpaceFallback
    case 'offer':
      return t.standardNote
  }
}

/** Le bouton de la barre : demander, réessayer, ou annuler ; aucun quand rien n'est possible. */
function highAction(
  high: HighBar,
  commands: Replay3dStageProps['commands'],
  t: Scene3dText,
): { text: string; run: () => void; primary: boolean } | null {
  if (high.kind === 'offer') return { text: t.highOffer, run: () => commands.prepare('high'), primary: true }
  if (high.kind === 'failed' && high.retryable) return { text: t.retry, run: () => commands.prepare('high'), primary: true }
  if (high.kind === 'building' || high.kind === 'queued') {
    return { text: t.highCancel, run: () => commands.cancel('high'), primary: false }
  }
  return null
}

function HighDefinition({ high, commands, t }: { high: HighBar; commands: Replay3dStageProps['commands']; t: Scene3dText }) {
  const label = highLabel(high, t)
  const action = highAction(high, commands, t)
  return (
    <div role="status" className={`flex max-w-xs flex-col gap-1 px-2.5 py-1.5 ${PANEL}`}>
      <span className="text-xs text-foreground">{label}</span>
      {high.kind === 'building' && <ProgressBar progress={high.preparing ? null : high.progress} label={label} />}
      {action && (
        <Button size="sm" variant={action.primary ? 'default' : 'outline'} onClick={action.run}>
          {action.text}
        </Button>
      )}
    </div>
  )
}

export function Replay3dToolbar({
  camera, high, commands, locale,
}: Pick<Replay3dStageProps, 'camera' | 'high' | 'commands'> & { locale: ReplayLocale }) {
  const t = REPLAY_TEXT[locale].scene3d
  return (
    <div className="absolute left-2 top-2 z-20 flex max-w-[55%] flex-col items-start gap-1.5">
      <CameraGroup camera={camera} t={t} />
      {high && <HighDefinition high={high} commands={commands} t={t} />}
    </div>
  )
}
