/**
 * ClipAvailabilityNotice — LA PHRASE DES VUES SANS GÉNÉRATION de clips : hors application de bureau, la génération demande
 * le poste (le rendu s'y fait, avec le rejeu 3D) et les temps forts restent consultables ; sur le bureau sans le droit de
 * générer (un invité), l'état de la file se consulte en lecture seule. Avec le droit de générer, rien : la barre d'action
 * suffit. `includeReadOnly` faux (section de la page du match) : la phrase de lecture seule n'est pas dite.
 */
import { Notice } from '@/components/ui/notice'

import { useClipsAvailability, useClipsText } from './useClips'

export function ClipAvailabilityNotice({ includeReadOnly = true }: { includeReadOnly?: boolean }) {
  const { available, isAdmin } = useClipsAvailability()
  const t = useClipsText()
  if (!available) return <Notice tone="info" title={t.notices.desktopOnly} testId="clip-notice-desktop-only" />
  if (includeReadOnly && !isAdmin) return <Notice tone="info" title={t.notices.readOnly} testId="clip-notice-read-only" />
  return null
}
