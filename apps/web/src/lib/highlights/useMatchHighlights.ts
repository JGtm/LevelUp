/**
 * useMatchHighlights — LES TEMPS FORTS D'UN MATCH, lus une fois et servis à qui les affiche : la section de la
 * page du match (`features/match-view`) et les repères de la barre de lecture (`features/match-replay`). Les
 * deux montent ce hook sur la MÊME clé de requête : une seule lecture par match et par langue.
 *
 * LA PORTE DE TITRE EST ICI, dans `enabled` : un titre qui ne déclare pas `highlights` ne lit rien (la route
 * rendrait un 503 à coup sûr). Le 404 et le 503 restent gérés (`retry: false`) : la capacité peut être connue
 * trop tard, et un match sans fichier de temps forts répond 404 — c'est un état à dire, pas une erreur à
 * rejouer. `highlightsAvailability` en tire l'état à afficher.
 */
import { useQuery } from '@tanstack/react-query'

import { api } from '@/lib/api/client'
import type { MatchHighlightsPage } from '@/lib/api/types'
import { useCapability } from '@/lib/capabilities/capabilities'
import { queryKeys } from '@/lib/query/keys'
import { useAppShellStore } from '@/stores/appShellStore'

import { highlightsAvailability, type HighlightsAvailability } from './highlightsLogic'

/** Une minute : un match sans fichier répond 404 jusqu'au calcul des temps forts, qui suit la génération du rejeu. */
const STALE_MS = 60 * 1000

export function useMatchHighlights(playerSlug: string, matchId: string): HighlightsAvailability {
  const titleSlug = useAppShellStore((s) => s.currentTitleSlug)
  // La langue scope la clé : le libellé de nature est résolu par le serveur dans la langue de la requête.
  const locale = useAppShellStore((s) => s.locale)
  const capability = useCapability('highlights')
  const query = useQuery({
    queryKey: queryKeys.matchHighlights(playerSlug, titleSlug, matchId, locale),
    queryFn: () => api.get<MatchHighlightsPage>(`/players/${playerSlug}/matches/${matchId}/highlights`),
    enabled: capability && !!playerSlug && !!matchId,
    staleTime: STALE_MS,
    retry: false,
  })
  return highlightsAvailability({
    capability,
    // Requête désactivée (pas encore autorisée) : `isPending` reste vrai, et c'est « en chargement ».
    isPending: query.isPending,
    error: query.error,
    data: query.data,
  })
}
