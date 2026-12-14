/**
 * Les anciennes adresses de la section Ascension redirigent vers les nouveaux onglets : `objectifs`
 * et `coaching` vers `progresser`, `realisations` vers `parcours`. Les paramètres de chemin (langue
 * comprise) et de recherche sont conservés, et l'historique n'empile pas l'ancienne adresse.
 * L'onglet `parcours` déclare les paramètres que l'onglet lit. Vrai routeur, sans rendu.
 */
import { describe, expect, it } from 'vitest'
import { createMemoryHistory, createRouter } from '@tanstack/react-router'

import { queryClient } from '@/app/queryClient'
import { routeTree } from '@/routeTree.gen'

const PLAYER = '/t/halo_infinite/players/jgtm'

async function atteindre(url: string) {
  const history = createMemoryHistory({ initialEntries: [url] })
  const router = createRouter({ routeTree, context: { queryClient }, history })
  await router.load()
  return { router, history }
}

/** Recherche telle que l'onglet la reçoit, après `validateSearch`. */
function rechercheValidee(router: Awaited<ReturnType<typeof atteindre>>['router']) {
  return router.state.matches[router.state.matches.length - 1]?.search
}

describe('anciennes adresses d’Ascension', () => {
  it.each([
    ['objectifs', 'progresser'],
    ['coaching', 'progresser'],
    ['realisations', 'parcours'],
  ])('%s mène à %s, avec la langue et les paramètres de recherche', async (ancien, nouveau) => {
    const { router } = await atteindre(`/en${PLAYER}/ascension/${ancien}?selectedObjectiveId=%2242%22&evenement=defi`)
    const loc = router.state.location
    expect(loc.pathname).toBe(`/en${PLAYER}/ascension/${nouveau}`)
    expect(loc.search).toMatchObject({ selectedObjectiveId: '42', evenement: 'defi' })
  })

  it('la redirection ne laisse pas l’ancienne adresse dans l’historique', async () => {
    const { history } = await atteindre(`${PLAYER}/ascension/coaching`)
    expect(history.location.pathname).toBe(`${PLAYER}/ascension/progresser`)
    expect(history.length).toBe(1)
  })

  it('l’ancienne route /objectifs/ du joueur mène à Progresser', async () => {
    const { router } = await atteindre(`${PLAYER}/objectifs`)
    expect(router.state.location.pathname).toBe(`${PLAYER}/ascension/progresser`)
  })
})

describe('onglet Parcours : paramètres de recherche', () => {
  it('garde evenement et les identifiants d’ancrage', async () => {
    const { router } = await atteindre(
      `${PLAYER}/ascension/parcours?evenement=defi&selectedObjectiveId=%227%22&selectedChallengeId=%229%22`,
    )
    expect(rechercheValidee(router)).toEqual({
      evenement: 'defi',
      selectedObjectiveId: '7',
      selectedChallengeId: '9',
    })
  })

  it('un identifiant lu comme un nombre dans l’adresse est ramené à une chaîne', async () => {
    const { router } = await atteindre(`${PLAYER}/ascension/parcours?selectedObjectiveId=42`)
    expect(rechercheValidee(router)).toEqual({ selectedObjectiveId: '42' })
  })
})
