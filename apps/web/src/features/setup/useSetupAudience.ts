/**
 * useSetupAudience — ce que l'assistant sait de l'utilisateur courant (capacités du déploiement,
 * compte, profils accessibles), lu dans le shell. Les décisions pures qui en dépendent vivent dans
 * `setupRouting.ts`.
 */
import { useAppShellStore } from '@/stores/appShellStore'
import { useDeploymentCapability } from '@/stores/useDeploymentCapability'
import type { SetupAudience } from './setupRouting'

export function useSetupAudience(): SetupAudience {
  const canUseAccounts = useDeploymentCapability('can_use_accounts')
  const canEditSettings = useDeploymentCapability('can_edit_settings')
  const currentUsername = useAppShellStore((s) => s.currentUsername)
  const isAdmin = useAppShellStore((s) => s.isAdmin)
  const availablePlayerCount = useAppShellStore((s) => s.availablePlayers.length)
  return { canUseAccounts, canEditSettings, currentUsername, isAdmin, availablePlayerCount }
}
