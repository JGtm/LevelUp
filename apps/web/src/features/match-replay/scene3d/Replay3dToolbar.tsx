/**
 * Replay3dToolbar — LES COMMANDES POSÉES SUR LA SCÈNE, en haut à gauche, sur une ligne (maquette validée le
 * 2026-12-01) : la caméra (première personne, troisième personne, libre), la vue de dessus, puis le segment SD / HD.
 * Chaque bouton de caméra porte un pictogramme et un mot court ; la vue de dessus est un pictogramme seul, dans le même segment et au même gabarit. Le nom complet est le nom accessible et l'infobulle de chacun. Le coin
 * haut droit reste au segment 2D / 3D et au bouton « Vue » de la page, le coin bas gauche à la mini-carte.
 *
 * LE SEGMENT SD / HD a le gabarit du segment 2D / 3D. Un clic sur HD demande la haute définition, l'annule pendant
 * l'attente ou la génération (l'avancement s'écrit dans le segment), la montre une fois prête, réessaie après un échec
 * qui le permet, ou ouvre le détail d'un échec définitif ou d'une place insuffisante (avec « Libérer l'espace »).
 * Aucune logique ici : `qualitySegmentOf` a lu l'état.
 */
import { useState } from 'react'

import type { CameraMode3d } from '@jgtm/infinite-theater-3d-scene'

import { Button } from '@/components/ui/button'
import { ProgressRing, Scene3dIcon, type Scene3dIconName } from '@/features/_shared/replay3d/scene3dIcons'

import { REPLAY_TEXT, type ReplayLocale } from '../i18n/i18n'
import type { Scene3dText } from '../i18n/scene3d.i18n'
import { percentOf, qualitySegmentOf, type HighBar, type QualitySegment } from './scene3dStageLogic'
import type { Replay3dStageProps } from './useReplay3dLayer'

const PANEL = 'rounded-md border border-border bg-card/85 backdrop-blur-sm'
const CAMERAS: readonly { mode: CameraMode3d; icon: Scene3dIconName; name: (t: Scene3dText) => string; short: (t: Scene3dText) => string }[] = [
  { mode: 'fp', icon: 'fp', name: (t) => t.cameraFirst, short: (t) => t.cameraFirstShort },
  { mode: 'tp', icon: 'tp', name: (t) => t.cameraThird, short: (t) => t.cameraThirdShort },
  { mode: 'free', icon: 'free', name: (t) => t.cameraFree, short: (t) => t.cameraFreeShort },
]

function segmentClass(active: boolean): string {
  return `inline-flex h-full cursor-pointer items-center gap-1.5 rounded px-2 text-xs font-medium whitespace-nowrap transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring ${
    active ? 'bg-primary text-primary-foreground' : 'text-muted-foreground hover:bg-accent hover:text-accent-foreground'
  }`
}

function CameraGroup({ camera, t }: { camera: Replay3dStageProps['camera']; t: Scene3dText }) {
  return (
    <div className={`inline-flex h-8 items-center gap-0.5 p-0.5 ${PANEL}`}>
      <div role="radiogroup" aria-label={t.cameraGroup} className="inline-flex h-full items-center gap-0.5">
        {CAMERAS.map((c) => (
          <button
            key={c.mode}
            type="button"
            role="radio"
            aria-checked={camera.active === c.mode}
            aria-label={c.name(t)}
            title={c.name(t)}
            onClick={() => camera.setMode(c.mode)}
            className={segmentClass(camera.active === c.mode)}
          >
            <Scene3dIcon name={c.icon} />
            {c.short(t)}
          </button>
        ))}
      </div>
      <button
        type="button"
        aria-pressed={camera.top}
        aria-label={t.topView}
        title={t.topView}
        onClick={camera.toggleTop}
        className={segmentClass(camera.top)}
      >
        <Scene3dIcon name="top" />
      </button>
    </div>
  )
}

/** L'infobulle et le nom accessible du bouton HD, selon l'état. */
function highName(high: HighBar, t: Scene3dText): string {
  switch (high.kind) {
    case 'active':
      return t.highTitle
    case 'queued':
      return high.download || t.highQueued(high.position)
    case 'building':
      return high.preparing ? t.highPreparing : t.highBuilding(percentOf(high.progress))
    case 'failed':
      return high.retryable ? `${high.message || t.failedFallback} ${t.clickToRetry}` : high.message || t.failedFallback
    case 'no_space':
      return high.message || t.noSpaceFallback
    case 'offer':
      return t.highOffer
  }
}

/** Ce que le bouton HD montre avant son mot : sablier, cercle d'avancement, triangle ou croix. */
function HighMarkIcon({ high, seg }: { high: HighBar; seg: QualitySegment }) {
  switch (seg.mark) {
    case 'queued':
      return <Scene3dIcon name="queued" />
    case 'preparing':
      return <ProgressRing progress={null} />
    case 'building':
      return <ProgressRing progress={high.kind === 'building' ? high.progress : 0} />
    case 'warning':
      return <Scene3dIcon name="warning" className="text-warning" />
    case 'failed':
      return <Scene3dIcon name="failed" className="text-destructive" />
    default:
      return null
  }
}

interface QualityProps {
  high: HighBar
  quality: Replay3dStageProps['quality']
  commands: Replay3dStageProps['commands']
  t: Scene3dText
}

function QualityGroup({ high, quality, commands, t }: QualityProps) {
  const [detail, setDetail] = useState(false)
  const seg = qualitySegmentOf(high, quality.chosen, quality.standardReady)
  const onHigh = () => {
    if (seg.click === 'detail') return setDetail((v) => !v)
    setDetail(false)
    if (seg.click === 'cancel') return commands.cancel('high')
    quality.choose('high')
    if (seg.click === 'prepare') commands.prepare('high')
  }
  const message = high.kind === 'no_space' || high.kind === 'failed' ? high.message : ''
  return (
    <div className="flex flex-col items-start gap-1.5">
      <div role="radiogroup" aria-label={t.qualityGroup} className={`inline-flex h-8 items-center gap-0.5 p-0.5 ${PANEL}`}>
        {seg.standardOffered && (
          <button
            type="button"
            role="radio"
            aria-checked={seg.shown === 'standard'}
            aria-label={t.standardTitle}
            title={t.standardTitle}
            onClick={() => quality.choose('standard')}
            className={segmentClass(seg.shown === 'standard')}
          >
            {t.standardShort}
          </button>
        )}
        <button
          type="button"
          role="radio"
          aria-checked={seg.shown === 'high'}
          aria-expanded={seg.click === 'detail' ? detail : undefined}
          aria-label={highName(high, t)}
          title={highName(high, t)}
          onClick={onHigh}
          className={segmentClass(seg.shown === 'high')}
        >
          <HighMarkIcon high={high} seg={seg} />
          {t.highShort}
          {high.kind === 'building' && !high.preparing && (
            <span className="text-[11px] tabular-nums opacity-90">{t.percent(percentOf(high.progress))}</span>
          )}
        </button>
      </div>
      {detail && seg.click === 'detail' && (
        <div role="status" className={`flex max-w-xs flex-col items-start gap-1.5 px-2.5 py-2 ${PANEL}`}>
          <span className="text-xs text-foreground">
            {message || (high.kind === 'no_space' ? t.noSpaceFallback : t.failedFallback)}
          </span>
          {high.kind === 'no_space' && (
            <Button size="sm" onClick={() => commands.freeSpace()}>
              {t.freeSpace}
            </Button>
          )}
        </div>
      )}
    </div>
  )
}

export function Replay3dToolbar({
  camera, high, quality, commands, locale,
}: Pick<Replay3dStageProps, 'camera' | 'high' | 'quality' | 'commands'> & { locale: ReplayLocale }) {
  const t = REPLAY_TEXT[locale].scene3d
  return (
    <div className="absolute left-2 top-2 z-20 flex max-w-[60%] flex-wrap items-start gap-1.5">
      <CameraGroup camera={camera} t={t} />
      {high && <QualityGroup high={high} quality={quality} commands={commands} t={t} />}
    </div>
  )
}
