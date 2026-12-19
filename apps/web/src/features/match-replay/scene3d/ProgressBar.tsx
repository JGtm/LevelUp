/**
 * ProgressBar — la barre de progression de la vue 3D : remplie à `progress` (0 à 1), ou indéterminée (`null`) tant
 * que la construction prépare encore ses données et n'a pas de pourcentage à dire. La barre elle-même est
 * `components/ui/progress-bar`.
 */
import { ProgressBar as Bar } from '@/components/ui/progress-bar'
import { percentOf } from './scene3dStageLogic'

export function ProgressBar({ progress, label }: { progress: number | null; label: string }) {
  return (
    <Bar
      label={label}
      value={progress === null ? null : percentOf(progress)}
      className="h-1.5 w-full rounded-full"
      fillClassName="h-full rounded-full"
      indeterminateClassName="h-full w-1/3 rounded-full animate-pulse"
    />
  )
}
