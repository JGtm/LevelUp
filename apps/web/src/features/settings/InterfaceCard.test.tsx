/**
 * Tests composant — InterfaceCard (réglages) : où se range le choix « Langue » (D-16).
 * Instance à comptes : sur le compte du joueur, jamais sur l'instance ; sans comptes et en
 * démo : comportement inchangé (réglage d'instance, via `handleChange`).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { act, fireEvent, screen, waitFor } from '@testing-library/react'
import { http, HttpResponse } from 'msw'
import { renderWithProviders } from '@/test/render-utils'
import { server } from '@/test/setup'
import { accountsCapabilities, demoCapabilities, testCapabilities } from '@/test/capabilities'
import { useAppShellStore } from '@/stores/appShellStore'
import type { SettingsResponse } from '@/lib/api/types'
import { getSettingsText } from './i18n'
import { InterfaceCard } from './_settingsCards'

vi.mock('@tanstack/react-router', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@tanstack/react-router')>()
  return { ...actual, useNavigate: () => vi.fn() }
})

function setCapabilities(overrides: Parameters<typeof testCapabilities>[0]) {
  act(() => {
    useAppShellStore.setState({ capabilities: testCapabilities(overrides) })
  })
}

function renderCard(merged: Partial<SettingsResponse> = { lang: 'fr' }) {
  const handleChange = vi.fn()
  const t = getSettingsText('fr')
  renderWithProviders(
    <InterfaceCard merged={merged} handleChange={handleChange} t={t} frozen={false} />,
  )
  const select = screen.getAllByRole('combobox')[0] as HTMLSelectElement
  return { handleChange, select }
}

function recordSessionContext(): unknown[] {
  const posted: unknown[] = []
  server.use(
    http.post('/api/v1/session/context', async ({ request }) => {
      posted.push(await request.json())
      return HttpResponse.json({ locale: 'en' })
    }),
  )
  return posted
}

describe('InterfaceCard : langue', () => {
  beforeEach(() => {
    useAppShellStore.setState({ locale: 'fr' })
  })

  afterEach(() => {
    act(() => {
      useAppShellStore.setState({ capabilities: null, locale: 'fr' })
    })
  })

  it('instance à comptes : range la langue sur le compte, sans toucher au réglage d’instance', async () => {
    setCapabilities(accountsCapabilities('password'))
    const posted = recordSessionContext()
    const { handleChange, select } = renderCard({ lang: 'fr' })

    fireEvent.change(select, { target: { value: 'en' } })

    await waitFor(() => expect(useAppShellStore.getState().locale).toBe('en'))
    expect(posted).toEqual([{ locale: 'en' }])
    expect(handleChange).not.toHaveBeenCalled()
  })

  it('instance à comptes : affiche la langue courante de l’écran, pas la langue de l’instance', () => {
    setCapabilities(accountsCapabilities('password'))
    useAppShellStore.setState({ locale: 'en' })
    const { select } = renderCard({ lang: 'fr' })
    expect(select.value).toBe('en')
  })

  it('sans comptes : range la langue dans le réglage d’instance (inchangé)', () => {
    setCapabilities({})
    const posted = recordSessionContext()
    const { handleChange, select } = renderCard({ lang: 'fr' })

    fireEvent.change(select, { target: { value: 'en' } })

    expect(handleChange).toHaveBeenCalledWith('lang', 'en')
    expect(posted).toEqual([])
  })

  it('démo : passe par le réglage (langue seulement à l’écran), jamais par le compte (inchangé)', () => {
    setCapabilities({ ...accountsCapabilities('password'), ...demoCapabilities() })
    const posted = recordSessionContext()
    const { handleChange, select } = renderCard({ lang: 'fr' })

    fireEvent.change(select, { target: { value: 'en' } })

    expect(handleChange).toHaveBeenCalledWith('lang', 'en')
    expect(posted).toEqual([])
  })
})
