/**
 * Route /players/$playerSlug/media — page Médias : galerie et, avec la capacité `highlights`, onglet
 * « Temps forts ». L'onglet est le paramètre de recherche `onglet` ; toute autre valeur, ou son absence, donne
 * la galerie (jamais une page en erreur pour un lien mal formé).
 */
import { createFileRoute } from '@tanstack/react-router'
import { z } from 'zod'

import { MEDIA_TAB_HIGHLIGHTS, MediaSection } from '@/features/media/MediaSection'
import { RouteCapabilityGate } from '@/lib/capabilities/RouteCapabilityGate'

export const Route = createFileRoute('/{-$lang}/t/$titleSlug/players/$playerSlug/media')({
  validateSearch: z.object({
    onglet: z.literal(MEDIA_TAB_HIGHLIGHTS).optional().catch(undefined),
  }),
  component: MediaRoute,
})

function MediaRoute() {
  const { onglet } = Route.useSearch()
  return (
    <RouteCapabilityGate capability="media">
      <MediaSection tab={onglet} />
    </RouteCapabilityGate>
  )
}
