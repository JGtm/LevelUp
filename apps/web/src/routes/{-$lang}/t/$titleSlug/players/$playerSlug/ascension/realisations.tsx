/**
 * Route /players/$playerSlug/ascension/realisations — ancienne adresse de l'onglet « Réalisations »,
 * devenu « Parcours ». Les paramètres de recherche sont conservés ; l'historique n'empile pas
 * l'ancienne adresse.
 */
import { createFileRoute, redirect } from '@tanstack/react-router'

export const Route = createFileRoute('/{-$lang}/t/$titleSlug/players/$playerSlug/ascension/realisations')({
  beforeLoad: ({ params }) => {
    throw redirect({
      to: '/{-$lang}/t/$titleSlug/players/$playerSlug/ascension/parcours',
      params,
      search: true,
      replace: true,
    })
  },
})
