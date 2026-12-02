/**
 * Tests StepPlayer — l'écran du profil ne crée plus rien : « Continuer » range les saisies dans
 * l'assistant et ouvre l'écran de profondeur de l'historique.
 */
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { fireEvent, screen } from '@testing-library/react'
import { http, HttpResponse } from 'msw'
import { renderWithProviders } from '@/test/render-utils'
import { server } from '@/test/setup'
import { useAppShellStore } from '@/stores/appShellStore'
import { useSetupFlowStore } from '@/stores/setupFlowStore'
import { StepPlayer } from './StepPlayer'

const TITLES = [
  { slug: 'halo_infinite', name: 'Halo Infinite', status: 'active', is_default: true },
  { slug: 'halo_5', name: 'Halo 5', status: 'active', is_default: false },
] as never[]

function serveCreate() {
  const calls = { count: 0 }
  server.use(
    http.post('/api/v1/setup/players', () => {
      calls.count += 1
      return HttpResponse.json({ player: { player_slug: 'gt' }, db_created: true, warnings: [] })
    }),
  )
  return calls
}

describe('StepPlayer', () => {
  beforeEach(() => {
    useSetupFlowStore.getState().reset()
    useAppShellStore.setState({ locale: 'fr', availableTitles: TITLES, linkedHaloIdentity: null })
  })

  afterEach(() => {
    useSetupFlowStore.getState().reset()
    useAppShellStore.setState({ availableTitles: [], linkedHaloIdentity: null })
  })

  it('« Continuer » est inactif sans gamertag', () => {
    renderWithProviders(<StepPlayer />)
    expect(screen.getByRole('button', { name: 'Continuer' })).toBeDisabled()
  })

  it('range gamertag, titres et nombres dans l’assistant, ouvre la profondeur et ne crée rien', () => {
    const calls = serveCreate()
    renderWithProviders(<StepPlayer />)

    fireEvent.change(screen.getByPlaceholderText(/Gamertag/i), { target: { value: ' MonGT ' } })
    fireEvent.click(screen.getByRole('checkbox', { name: /Halo 5/ }))
    const [first] = screen.getAllByRole('spinbutton')
    fireEvent.change(first!, { target: { value: '300' } })
    fireEvent.click(screen.getByRole('button', { name: 'Continuer' }))

    const state = useSetupFlowStore.getState()
    expect(state.historyDepthOpen).toBe(true)
    expect(state.profileDraft.gamertag).toBe(' MonGT ')
    expect(state.selectedTitleSlugs).toEqual(['halo_infinite', 'halo_5'])
    expect(state.maxMatchesByTitle).toMatchObject({ halo_infinite: 300 })
    expect(state.personalisationPending).toBe(false)
    expect(calls.count).toBe(0)
  })

  it('reprend les saisies rangées quand on revient de l’écran de profondeur', () => {
    useSetupFlowStore.setState({
      profileDraft: { gamertag: 'MonGT', checked: { halo_5: true, halo_infinite: false }, maxMatches: { halo_5: 40 } },
    })
    renderWithProviders(<StepPlayer />)

    expect(screen.getByPlaceholderText(/Gamertag/i)).toHaveValue('MonGT')
    expect(screen.getByRole('checkbox', { name: /Halo 5/ })).toBeChecked()
    expect(screen.getByRole('checkbox', { name: /Halo Infinite/ })).not.toBeChecked()
    expect(screen.getAllByRole('spinbutton')[1]).toHaveValue(40)
  })

  it('avec un compte Xbox lié, le gamertag vient du compte', () => {
    useAppShellStore.setState({ linkedHaloIdentity: { gamertag: 'Lie', xuid: '9' } as never })
    renderWithProviders(<StepPlayer />)

    fireEvent.click(screen.getByRole('button', { name: 'Continuer' }))

    expect(useSetupFlowStore.getState().historyDepthOpen).toBe(true)
    expect(screen.queryByPlaceholderText(/Gamertag/i)).not.toBeInTheDocument()
  })
})
