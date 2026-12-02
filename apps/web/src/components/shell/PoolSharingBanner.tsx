/**
 * PoolSharingBanner — question de consentement « mise en commun du jeton ».
 *
 * Affichée en tête de l'AppShell tant que le user connecté n'a pas décidé
 * (bootstrap.pool_sharing === 'undecided'), donc à la première connexion Xbox. La question et ses deux
 * boutons de même poids sont ceux de `PoolSharingChoice`, que l'assistant de premier lancement
 * réutilise ; le bandeau y ajoute le toast de confirmation. Absente en démo : l'instance publique
 * ne détient aucun vrai jeton.
 */
import { toast } from 'sonner'
import { useAppShellStore } from '@/stores/appShellStore'
import { useDeploymentCapability } from '@/stores/useDeploymentCapability'
import { PoolSharingChoice, type PoolSharingResult } from '@/features/settings/PoolSharingChoice'
import { getPoolSharingText } from '@/features/settings/poolSharingText'

export function PoolSharingBanner() {
  const poolSharing = useAppShellStore((s) => s.poolSharing)
  const canPoolTokens = useDeploymentCapability('can_pool_tokens')
  const locale = useAppShellStore((s) => s.locale)
  const t = getPoolSharingText(locale)

  if (!canPoolTokens || poolSharing !== 'undecided') return null

  function confirm(result: PoolSharingResult) {
    if (result === 'granted') toast.success(t.toastGranted)
    else if (result === 'declined') toast.success(t.toastDeclined)
    else toast.error(t.toastFailed)
  }

  return (
    <div
      role="region"
      aria-label={t.bannerTitle}
      className="border-b border-border bg-muted/40 px-4 py-3 text-sm"
    >
      <PoolSharingChoice onResult={confirm} />
    </div>
  )
}
