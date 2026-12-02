/**
 * Tests PoolSharingChoice — la question de consentement partagée par le bandeau et l'assistant :
 * deux boutons de même poids, aucun présélectionné, état dit en ligne.
 */
import { afterEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, screen, waitFor } from '@testing-library/react'
import { renderWithProviders } from '@/test/render-utils'
import { useAppShellStore } from '@/stores/appShellStore'
import { api } from '@/lib/api/client'
import { PoolSharingChoice } from './PoolSharingChoice'

vi.mock('@tanstack/react-router', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@tanstack/react-router')>()
  return {
    ...actual,
    Link: ({ children, to }: { children: React.ReactNode; to: string }) => <a href={to}>{children}</a>,
  }
})

const ACCEPT = /Mettre mon jeton à disposition/i
const DECLINE = /Garder mon jeton pour moi/i

describe('PoolSharingChoice', () => {
  afterEach(() => {
    useAppShellStore.setState({ poolSharing: 'unavailable', locale: 'fr' })
    vi.restoreAllMocks()
  })

  it('pose la question : titre, corps, lien vers la confidentialité, deux boutons', () => {
    useAppShellStore.setState({ poolSharing: 'undecided' })
    renderWithProviders(<PoolSharingChoice />)
    expect(screen.getByText('Mise en commun des jetons')).toBeInTheDocument()
    expect(screen.getByText(/jetons des joueurs qui l'acceptent sont mis en commun/i)).toBeInTheDocument()
    expect(screen.getByRole('link', { name: /En savoir plus/i })).toHaveAttribute('href', '/privacy')
    expect(screen.getByRole('button', { name: ACCEPT })).toBeEnabled()
    expect(screen.getByRole('button', { name: DECLINE })).toBeEnabled()
  })

  it('ne présélectionne aucun des deux boutons tant que rien n’est décidé', () => {
    useAppShellStore.setState({ poolSharing: 'undecided' })
    renderWithProviders(<PoolSharingChoice />)
    expect(screen.getByRole('button', { name: ACCEPT })).not.toHaveAttribute('aria-pressed')
    expect(screen.getByRole('button', { name: DECLINE })).not.toHaveAttribute('aria-pressed')
  })

  it('dit l’état en ligne quand on le demande, sans toast', () => {
    useAppShellStore.setState({ poolSharing: 'undecided' })
    renderWithProviders(<PoolSharingChoice showState />)
    expect(screen.getByText(/Tu n'as pas encore choisi/i)).toBeInTheDocument()
  })

  it('n’affiche pas l’état par défaut (le bandeau n’en a pas)', () => {
    useAppShellStore.setState({ poolSharing: 'undecided' })
    renderWithProviders(<PoolSharingChoice />)
    expect(screen.queryByText(/Tu n'as pas encore choisi/i)).not.toBeInTheDocument()
  })

  it('appelle la mutation existante, puis dit l’accord en ligne et marque le bouton choisi', async () => {
    const put = vi.spyOn(api, 'put').mockResolvedValue({ pool_sharing: 'granted' })
    const onResult = vi.fn()
    useAppShellStore.setState({ poolSharing: 'undecided' })
    renderWithProviders(<PoolSharingChoice showState onResult={onResult} />)

    fireEvent.click(screen.getByRole('button', { name: ACCEPT }))

    await waitFor(() => expect(useAppShellStore.getState().poolSharing).toBe('granted'))
    expect(put).toHaveBeenCalledWith('/me/pool-sharing', { granted: true })
    expect(onResult).toHaveBeenCalledWith('granted')
    expect(await screen.findByText(/Ton jeton sert à synchroniser les parties des autres joueurs/i)).toBeInTheDocument()
    expect(screen.getByRole('button', { name: ACCEPT })).toHaveAttribute('aria-pressed', 'true')
    expect(screen.getByRole('button', { name: DECLINE })).toHaveAttribute('aria-pressed', 'false')
  })

  it('enregistre un refus et le dit en ligne', async () => {
    const put = vi.spyOn(api, 'put').mockResolvedValue({ pool_sharing: 'declined' })
    const onResult = vi.fn()
    useAppShellStore.setState({ poolSharing: 'undecided' })
    renderWithProviders(<PoolSharingChoice showState onResult={onResult} />)

    fireEvent.click(screen.getByRole('button', { name: DECLINE }))

    await waitFor(() => expect(useAppShellStore.getState().poolSharing).toBe('declined'))
    expect(put).toHaveBeenCalledWith('/me/pool-sharing', { granted: false })
    expect(onResult).toHaveBeenCalledWith('declined')
    expect(await screen.findByText(/Ton jeton ne sert qu'à ta propre synchro/i)).toBeInTheDocument()
  })

  it('dit l’échec en ligne et reste sans décision quand l’enregistrement échoue', async () => {
    vi.spyOn(api, 'put').mockRejectedValue(new Error('boom'))
    const onResult = vi.fn()
    useAppShellStore.setState({ poolSharing: 'undecided' })
    renderWithProviders(<PoolSharingChoice showState onResult={onResult} />)

    fireEvent.click(screen.getByRole('button', { name: ACCEPT }))

    expect(await screen.findByRole('alert')).toHaveTextContent(/Le choix n'a pas pu être enregistré/i)
    expect(onResult).toHaveBeenCalledWith('failed')
    expect(useAppShellStore.getState().poolSharing).toBe('undecided')
  })

  it('rend le texte en anglais quand locale=en', () => {
    useAppShellStore.setState({ poolSharing: 'undecided', locale: 'en' })
    renderWithProviders(<PoolSharingChoice />)
    expect(screen.getByRole('button', { name: /Make my token available/i })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: /Keep my token to myself/i })).toBeInTheDocument()
  })
})
