/**
 * ProgressBar — la barre d'avancement de la préparation en cours : remplie à `progress` (0 à 1), ou indéterminée
 * (`null`) tant que la préparation n'a pas de pourcentage à dire. Couleur par jeton sémantique ; la barre elle-même
 * est `components/ui/progress-bar`.
 */
import { ProgressBar as Bar } from '@/components/ui/progress-bar'
import { tokenCssVar } from '@/lib/accessibility/semantic-tokens'

export function ProgressBar({ progress, label }: { progress: number | null; label: string }) {
  const percent = progress === null ? null : Math.round(Math.min(Math.max(progress, 0), 1) * 100)
  return (
    <Bar
      label={label}
      value={percent}
      className="h-1.5 w-full min-w-24 rounded-full"
      fillColor={tokenCssVar('info')}
      fillClassName="h-full rounded-full transition-all"
      indeterminateClassName="h-full w-1/3 rounded-full animate-pulse"
    />
  )
}
