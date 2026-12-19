/**
 * Route /admin/coach — Coach : suivi des propositions du coach. La période d'analyse (`period`) vit dans l'adresse,
 * donc survit au rechargement et se partage ; absente ou inconnue, la période par défaut s'applique.
 */
import { createFileRoute } from '@tanstack/react-router'
import { z } from 'zod'

import { AdminCoachPage } from '@/features/admin/coach/AdminCoachPage'
import { COACH_PERIODS } from '@/features/admin/coach/coach_logic'

export const Route = createFileRoute('/admin/coach')({
  validateSearch: z.object({
    period: z.enum(COACH_PERIODS).optional().catch(undefined),
  }),
  component: AdminCoachPage,
})
