/**
 * Route /players/$playerSlug/objectifs — redirection vers l'onglet « Progresser »
 * (/players/$playerSlug/ascension/progresser).
 *
 * Conservée pour préserver les liens externes (notifications, deep links, anciens favoris).
 */
import { createFileRoute, redirect } from '@tanstack/react-router'

export const Route = createFileRoute('/{-$lang}/t/$titleSlug/players/$playerSlug/objectifs/')({
  beforeLoad: ({ params }) => {
    throw redirect({
      to: '/{-$lang}/t/$titleSlug/players/$playerSlug/ascension/progresser',
      params,
      replace: true,
    })
  },
})
