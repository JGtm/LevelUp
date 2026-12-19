/**
 * Route /players/$playerSlug/ascension/objectifs — ancienne adresse de l'onglet « Objectifs »,
 * fusionné dans « Progresser ». Les paramètres de recherche sont conservés ; l'historique
 * n'empile pas l'ancienne adresse.
 */
import { createFileRoute, redirect } from '@tanstack/react-router'

export const Route = createFileRoute('/{-$lang}/t/$titleSlug/players/$playerSlug/ascension/objectifs')({
  beforeLoad: ({ params }) => {
    throw redirect({
      to: '/{-$lang}/t/$titleSlug/players/$playerSlug/ascension/progresser',
      params,
      search: true,
      replace: true,
    })
  },
})
