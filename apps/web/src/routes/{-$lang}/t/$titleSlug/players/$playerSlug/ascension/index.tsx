/**
 * Route /players/$playerSlug/ascension — index (onglet « Profil »).
 *
 * `validateSearch` déclare la période d'analyse (`fenetre`) et le périmètre de matchs (`perimetre`) :
 * ils vivent dans l'adresse, donc survivent au rechargement et se partagent. Absents ou inconnus, les
 * valeurs par défaut s'appliquent.
 */
import { createFileRoute } from '@tanstack/react-router'
import { z } from 'zod'

import { AscensionProfilTab } from '@/features/ascension/AscensionProfilTab'
import { WINDOW_KEYS } from '@/features/ascension/profil/profil_logic'
import { SCOPE_KEYS } from '@/features/ascension/profil/scope_logic'

export const Route = createFileRoute('/{-$lang}/t/$titleSlug/players/$playerSlug/ascension/')({
  validateSearch: z.object({
    fenetre: z.enum(WINDOW_KEYS).optional().catch(undefined),
    perimetre: z.enum(SCOPE_KEYS).optional().catch(undefined),
  }),
  component: AscensionProfilTab,
})
