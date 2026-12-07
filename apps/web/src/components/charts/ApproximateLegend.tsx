/**
 * ApproximateLegend — pied de carte « ≈ : valeur approximative » des graphes de précision par arme.
 *
 * Affiché seulement quand au moins une valeur marquée « ≈ » est visible : la marque se comprend
 * sans survol (écran tactile). Une valeur exacte n'a jamais de marque.
 */
import { formatMessage } from '@/lib/i18n/format'
import { synthesisManifest } from '@/lib/i18n/generated/synthesis'
import { useAppShellStore } from '@/stores/appShellStore'

export function ApproximateLegend({ show }: { show: boolean }) {
  const locale = useAppShellStore((s) => s.locale)
  if (!show) return null
  return (
    <p className="flex-none px-3 pb-3 text-xs text-muted-foreground" data-testid="approximate-legend">
      {formatMessage(synthesisManifest, 'synthesis.charts.approximate_legend', locale)}
    </p>
  )
}
