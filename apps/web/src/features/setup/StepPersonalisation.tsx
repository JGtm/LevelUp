/**
 * StepPersonalisation — dernier écran de l'assistant, une fois le profil créé : la synchronisation
 * avance en haut pendant que le joueur règle l'affichage (thème, palette, couleurs d'équipe) et, sur le
 * site, répond à la question du partage du jeton. Les choix s'appliquent tout de suite ; l'assistant ne
 * se quitte qu'au clic sur « Ouvrir l'application », jamais par une relecture du bootstrap.
 */
import { useNavigate } from '@tanstack/react-router'
import { Button } from '@/components/ui/button'
import { PoolSharingChoice } from '@/features/settings/PoolSharingChoice'
import { formatMessage } from '@/lib/i18n/format'
import { commonManifest, type CommonManifestKey } from '@/lib/i18n/generated/common'
import { useAppShellStore } from '@/stores/appShellStore'
import { useSetupFlowStore } from '@/stores/setupFlowStore'
import { useDeploymentCapability } from '@/stores/useDeploymentCapability'
import { PersonalisationDisplay } from './PersonalisationDisplay'
import { SetupSyncProgress } from './SetupSyncProgress'

export function StepPersonalisation() {
  const navigate = useNavigate()
  const locale = useAppShellStore((s) => s.locale)
  const currentPlayer = useAppShellStore((s) => s.currentPlayer)
  const poolSharing = useAppShellStore((s) => s.poolSharing)
  const canPoolTokens = useDeploymentCapability('can_pool_tokens')
  const resetFlow = useSetupFlowStore((s) => s.reset)
  const t = (key: CommonManifestKey) => formatMessage(commonManifest, key, locale)

  function openApp() {
    resetFlow()
    void navigate({ to: '/{-$lang}' })
  }

  return (
    <div className="space-y-6">
      <div className="space-y-1">
        <h2 className="text-lg font-semibold">{t('common.setup.personalisation_title')}</h2>
        <p className="text-sm text-muted-foreground">{t('common.setup.personalisation_intro')}</p>
      </div>

      {currentPlayer && <SetupSyncProgress playerSlug={currentPlayer.player_slug} />}

      <PersonalisationDisplay />

      {canPoolTokens && poolSharing !== 'unavailable' && (
        <div className="rounded-lg border border-border p-3 text-sm">
          <PoolSharingChoice showState />
        </div>
      )}

      <Button onClick={openApp}>{t('common.setup.open_app')}</Button>
    </div>
  )
}
