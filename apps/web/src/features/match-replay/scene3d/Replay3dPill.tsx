/**
 * Replay3dPill — LA PASTILLE D'AVANCEMENT du bandeau de génération réduit : posée en haut à gauche de la boîte de la
 * vue, sans voile, elle laisse la vue 2D lisible. Un anneau (indéterminé pendant la préparation, rempli ensuite) et un
 * texte court ; au survol ou au focus elle montre le titre du bandeau. Un clic la rouvre. En fin de génération,
 * la version « prête » ne se clique pas et disparaît d'elle-même.
 */
import { ProgressBar } from '@/components/ui/progress-bar'

import type { PillContent } from './replay3dBandContent'

const RADIUS = 8
const CIRCUMFERENCE = 2 * Math.PI * RADIUS
const BASE =
  'group absolute left-3 top-3 z-30 inline-flex h-8 items-center rounded-full border bg-card/90 pl-2 pr-2.5 text-xs font-medium text-card-foreground shadow-sm backdrop-blur-sm'

function Ring({ progress }: { progress: number | null }) {
  return (
    <svg viewBox="0 0 20 20" aria-hidden="true" className="mr-1.5 size-5 flex-none">
      <circle cx="10" cy="10" r={RADIUS} fill="none" strokeWidth="3" className="stroke-muted" />
      <circle
        cx="10" cy="10" r={RADIUS} fill="none" strokeWidth="3" strokeLinecap="round"
        className={`origin-center -rotate-90 stroke-primary ${progress === null ? 'animate-pulse' : 'transition-[stroke-dashoffset] duration-300 ease-linear motion-reduce:transition-none'}`}
        strokeDasharray={progress === null ? '14 38' : CIRCUMFERENCE.toFixed(2)}
        strokeDashoffset={progress === null ? 0 : (CIRCUMFERENCE * (1 - progress)).toFixed(2)}
      />
    </svg>
  )
}

export function Replay3dPill({
  pill, hint, ariaLabel, onExpand,
}: { pill: PillContent; hint: string; ariaLabel: string; onExpand: () => void }) {
  const percent = pill.progress === null ? null : Math.round(pill.progress * 100)
  return (
    <div data-testid="replay3d-pill">
      <button
        type="button"
        aria-label={ariaLabel}
        onClick={onExpand}
        className={`${BASE} cursor-pointer border-border transition-opacity hover:border-ring focus-visible:border-ring focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring motion-reduce:transition-none`}
      >
        <Ring progress={pill.progress} />
        <span className="tabular-nums">{pill.short}</span>
        <span className="ml-0 max-w-0 overflow-hidden whitespace-nowrap font-normal text-muted-foreground opacity-0 transition-[max-width,opacity,margin] duration-200 group-hover:ml-2 group-hover:max-w-80 group-hover:opacity-100 group-focus-visible:ml-2 group-focus-visible:max-w-80 group-focus-visible:opacity-100 motion-reduce:transition-none">
          {pill.title} &middot; {hint}
        </span>
      </button>
      <ProgressBar label={pill.title} value={percent} className="sr-only" />
    </div>
  )
}

/** La pastille de fin de génération : coche, texte, jeton de succès. */
export function Replay3dReadyPill({ label }: { label: string }) {
  return (
    <div role="status" data-testid="replay3d-ready-pill" className={`${BASE} pointer-events-none border-success`}>
      <svg aria-hidden="true" viewBox="0 0 16 16" className="mr-1.5 size-3.5 text-success" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
        <path d="M3 8.5l3.2 3.2L13 5" />
      </svg>
      <span>{label}</span>
    </div>
  )
}
