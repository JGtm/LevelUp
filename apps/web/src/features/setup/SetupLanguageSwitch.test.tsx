/**
 * Tests SetupLanguageSwitch — la langue choisie dans l'assistant se range selon l'audience :
 * réglage d'instance, compte, ou nulle part (démo).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, screen, waitFor } from '@testing-library/react'
import { http, HttpResponse } from 'msw'
import { renderWithProviders } from '@/test/render-utils'
import { server } from '@/test/setup'
import { KNOWN_LOCALES } from '@/lib/i18n/locale'
import { useAppShellStore } from '@/stores/appShellStore'
import { SetupLanguageSwitch } from './SetupLanguageSwitch'

vi.mock('@tanstack/react-router', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@tanstack/react-router')>()
  return { ...actual, useNavigate: () => vi.fn() }
})

interface Recorded {
  patched: unknown[]
  posted: unknown[]
}

function recordWrites(): Recorded {
  const rec: Recorded = { patched: [], posted: [] }
  server.use(
    http.patch('/api/v1/settings', async ({ request }) => {
      const body = (await request.json()) as Record<string, unknown>
      rec.patched.push(body)
      return HttpResponse.json({ lang: body.lang })
    }),
    http.post('/api/v1/session/context', async ({ request }) => {
      rec.posted.push(await request.json())
      return HttpResponse.json({ locale: 'en' })
    }),
  )
  return rec
}

describe('SetupLanguageSwitch', () => {
  beforeEach(() => {
    useAppShellStore.setState({ locale: 'fr' })
  })

  afterEach(() => {
    useAppShellStore.setState({ locale: 'fr' })
  })

  it('propose une bascule par langue connue, avec son code en majuscules, la langue courante pressée', () => {
    renderWithProviders(<SetupLanguageSwitch storage="none" />)
    const group = screen.getByRole('group', { name: 'Langue' })
    const buttons = Array.from(group.querySelectorAll('button'))
    expect(buttons.map((b) => b.textContent)).toEqual(KNOWN_LOCALES.map((l) => l.toUpperCase()))
    expect(screen.getByRole('button', { name: 'FR' })).toHaveAttribute('aria-pressed', 'true')
    expect(screen.getByRole('button', { name: 'EN' })).toHaveAttribute('aria-pressed', 'false')
  })

  it('range la langue dans le réglage de l’instance quand il n’y a pas de comptes', async () => {
    const rec = recordWrites()
    renderWithProviders(<SetupLanguageSwitch storage="instance_setting" />)

    fireEvent.click(screen.getByRole('button', { name: 'EN' }))

    await waitFor(() => expect(useAppShellStore.getState().locale).toBe('en'))
    expect(rec.patched).toEqual([{ lang: 'en' }])
    expect(rec.posted).toEqual([])
  })

  it('range la langue sur le compte, jamais sur l’instance, quand les comptes sont actifs', async () => {
    const rec = recordWrites()
    renderWithProviders(<SetupLanguageSwitch storage="account" />)

    fireEvent.click(screen.getByRole('button', { name: 'EN' }))

    await waitFor(() => expect(useAppShellStore.getState().locale).toBe('en'))
    expect(rec.posted).toEqual([{ locale: 'en' }])
    expect(rec.patched).toEqual([])
  })

  it('journalise l’échec de l’enregistrement dans le réglage d’instance, comme pour le compte', async () => {
    const warn = vi.spyOn(console, 'warn').mockImplementation(() => {})
    server.use(
      http.patch('/api/v1/settings', () =>
        HttpResponse.json({ code: 'settings_failed', message: 'refusé', retryable: false }, { status: 500 }),
      ),
    )
    renderWithProviders(<SetupLanguageSwitch storage="instance_setting" />)

    fireEvent.click(screen.getByRole('button', { name: 'EN' }))

    await waitFor(() => expect(warn).toHaveBeenCalled())
    expect(String(warn.mock.calls[0][0])).toContain('[setup]')
    expect(useAppShellStore.getState().locale).toBe('fr')
    warn.mockRestore()
  })

  const FAILED = "La langue n'a pas pu être enregistrée."

  it.each([
    ['instance_setting', 'patch'],
    ['account', 'post'],
  ] as const)('dit l’échec de l’enregistrement sous le sélecteur (voie %s), effacé au choix suivant', async (storage, verb) => {
    vi.spyOn(console, 'warn').mockImplementation(() => {})
    const path = verb === 'patch' ? '/api/v1/settings' : '/api/v1/session/context'
    let failing = true
    server.use(
      http[verb](path, () =>
        failing
          ? HttpResponse.json({ code: 'save_failed', message: 'refusé', retryable: false }, { status: 500 })
          : HttpResponse.json(verb === 'patch' ? { lang: 'en' } : { locale: 'en' }),
      ),
    )
    renderWithProviders(<SetupLanguageSwitch storage={storage} />)
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()

    fireEvent.click(screen.getByRole('button', { name: 'EN' }))
    expect(await screen.findByRole('alert')).toHaveTextContent(FAILED)

    failing = false
    fireEvent.click(screen.getByRole('button', { name: 'EN' }))
    await waitFor(() => expect(screen.queryByRole('alert')).not.toBeInTheDocument())
    await waitFor(() => expect(useAppShellStore.getState().locale).toBe('en'))
  })

  it('n’affiche aucun message quand l’enregistrement réussit', async () => {
    recordWrites()
    renderWithProviders(<SetupLanguageSwitch storage="account" />)

    fireEvent.click(screen.getByRole('button', { name: 'EN' }))

    await waitFor(() => expect(useAppShellStore.getState().locale).toBe('en'))
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })

  it('ne change la langue qu’à l’écran, sans rien envoyer, quand rien ne peut la ranger (démo)', async () => {
    const rec = recordWrites()
    renderWithProviders(<SetupLanguageSwitch storage="none" />)

    fireEvent.click(screen.getByRole('button', { name: 'EN' }))

    await waitFor(() => expect(useAppShellStore.getState().locale).toBe('en'))
    expect(rec.patched).toEqual([])
    expect(rec.posted).toEqual([])
  })

  it('désactive les bascules quand l’appelant le demande (configuration pas encore chargée)', () => {
    renderWithProviders(<SetupLanguageSwitch storage="none" disabled />)
    expect(screen.getByRole('button', { name: 'FR' })).toBeDisabled()
    expect(screen.getByRole('button', { name: 'EN' })).toBeDisabled()
  })
})
