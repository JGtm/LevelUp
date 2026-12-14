/**
 * Route /players/$playerSlug/ascension/parcours — onglet « Parcours ».
 *
 * `validateSearch` déclare les paramètres que l'onglet lit : un paramètre non déclaré serait
 * effacé par le routeur au premier `navigate`. `evenement` désigne un type d'événement ou une ligne
 * du journal ; `selectedObjectiveId` et `selectedChallengeId` ancrent la carte d'un objectif ou d'un
 * défi terminé (liens des notifications). Un identifiant tapé à la main dans l'adresse peut être lu
 * comme un nombre : il est ramené à une chaîne.
 */
import { createFileRoute } from '@tanstack/react-router'
import { z } from 'zod'

import { AscensionParcoursTab } from '@/features/ascension/AscensionParcoursTab'

const chaineOuNombre = z
  .union([z.string(), z.number()])
  .transform((v) => String(v))
  .optional()

export const Route = createFileRoute('/{-$lang}/t/$titleSlug/players/$playerSlug/ascension/parcours')({
  validateSearch: z.object({
    evenement: chaineOuNombre,
    selectedObjectiveId: chaineOuNombre,
    selectedChallengeId: chaineOuNombre,
  }),
  component: AscensionParcoursTab,
})
