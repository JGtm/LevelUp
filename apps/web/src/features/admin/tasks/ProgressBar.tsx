/**
 * ProgressBar — la barre d'avancement de la préparation en cours : remplie à `progress` (0 à 1), ou indéterminée
 * (`null`) tant que la préparation n'a pas de pourcentage à dire. Couleur par jeton sémantique.
 */
import { tokenCssVar } from '@/lib/accessibility/semantic-tokens'

export function ProgressBar({ progress, label }: { progress: number | null; label: string }) {
  const percent = progress === null ? undefined : Math.round(Math.min(Math.max(progress, 0), 1) * 100)
  return (
    <div
      role="progressbar"
      aria-label={label}
      aria-valuemin={0}
      aria-valuemax={100}
      aria-valuenow={percent}
      className="h-1.5 w-full min-w-24 overflow-hidden rounded-full bg-muted"
    >
      <div
        className={`h-full rounded-full ${percent === undefined ? 'w-1/3 animate-pulse' : 'transition-all'}`}
        style={{ backgroundColor: tokenCssVar('info'), width: percent === undefined ? undefined : `${percent}%` }}
      />
    </div>
  )
}
