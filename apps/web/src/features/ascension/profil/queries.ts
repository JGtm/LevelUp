/**
 * Lecture du profil par dimensions d'Ascension : une réponse par fenêtre d'analyse et par périmètre de matchs, libellés
 * résolus par le serveur dans la langue de la requête (la langue est dans la clé).
 */
import { useQuery } from '@tanstack/react-query'
import { api } from '@/lib/api/client'
import { queryKeys } from '@/lib/query/keys'
import { useAppShellStore } from '@/stores/appShellStore'
import type { AscensionProfile } from '../types'
import type { WindowKey } from './profil_logic'
import type { ScopeKey } from './scope_logic'

/** `enabled: false` retarde la lecture (fenêtre fermée) ; la clé et le cache restent ceux du Profil. */
export function useAscensionProfile(playerSlug: string, window: WindowKey, scope: ScopeKey, options: { enabled?: boolean } = {}) {
  const titleSlug = useAppShellStore((s) => s.currentTitleSlug)
  const locale = useAppShellStore((s) => s.locale)
  return useQuery<AscensionProfile>({
    queryKey: queryKeys.ascensionProfile(playerSlug, titleSlug, window, scope, locale),
    queryFn: () =>
      api.get<AscensionProfile>(`/players/${playerSlug}/ascension/profile?window=${window}&scope=${scope}`),
    enabled: !!playerSlug && (options.enabled ?? true),
    staleTime: 60_000,
    retry: false,
  })
}
