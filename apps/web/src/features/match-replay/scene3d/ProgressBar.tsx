/**
 * ProgressBar — la barre de progression de la vue 3D : remplie à `progress` (0 à 1), ou indéterminée (`null`) tant
 * que la construction prépare encore ses données et n'a pas de pourcentage à dire.
 */
import { percentOf } from './scene3dStageLogic'

export function ProgressBar({ progress, label }: { progress: number | null; label: string }) {
  return (
    <div
      role="progressbar"
      aria-label={label}
      aria-valuemin={0}
      aria-valuemax={100}
      aria-valuenow={progress === null ? undefined : percentOf(progress)}
      className="h-1.5 w-full overflow-hidden rounded-full bg-muted"
    >
      <div
        className={`h-full rounded-full bg-primary ${progress === null ? 'w-1/3 animate-pulse' : ''}`}
        style={progress === null ? undefined : { width: `${percentOf(progress)}%` }}
      />
    </div>
  )
}
