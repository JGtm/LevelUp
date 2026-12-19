/**
 * Route /players/$playerSlug/ascension/progresser — onglet « Progresser ».
 *
 * Cap du moment, objectifs en cours, suggestions du coach et arc en cours.
 * `selectedObjectiveId` : objectif ciblé par une notification, mis en avant dans la liste.
 */
import { createFileRoute } from '@tanstack/react-router'
import { z } from 'zod'
import { AscensionProgresserTab } from '@/features/ascension/AscensionProgresserTab'

const chaineOuNombre = z
  .union([z.string(), z.number()])
  .transform((v) => String(v))
  .optional()

export const Route = createFileRoute('/{-$lang}/t/$titleSlug/players/$playerSlug/ascension/progresser')({
  validateSearch: z.object({
    selectedObjectiveId: chaineOuNombre,
  }),
  component: AscensionProgresserTab,
})
