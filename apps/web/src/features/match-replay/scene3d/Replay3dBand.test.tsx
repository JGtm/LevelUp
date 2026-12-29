/**
 * Replay3dBand.test.tsx — le bandeau de la vue 3D n'a que ses actions, sans croix (le segment 2D / 3D de la page, posé
 * au-dessus, rend la vue 2D), et renvoie la file d'attente vers l'onglet Tâches pour un administrateur.
 */
import { render, screen } from '@testing-library/react'
import { act } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { useAppShellStore } from '@/stores/appShellStore'

import { Replay3dBand } from './Replay3dBand'
import type { BandView } from './scene3dStageLogic'

vi.mock('@tanstack/react-router', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@tanstack/react-router')>()),
  Link: ({ children, to, className }: { children?: React.ReactNode; to: string; className?: string }) => (
    <a href={to} className={className}>
      {children}
    </a>
  ),
}))

const COMMANDS = { prepare: vi.fn(), cancel: vi.fn(), freeSpace: vi.fn() }

describe('Replay3dBand', () => {
  afterEach(() => {
    act(() => useAppShellStore.setState({ isAdmin: false }))
  })

  it('aucune croix : le seul bouton est l’action du bandeau', () => {
    render(<Replay3dBand band={{ kind: 'failed', retryable: true, message: 'Film absent de l’archive.' }} commands={COMMANDS} locale="fr" />)
    expect(screen.getAllByRole('button').map((b) => b.textContent)).toEqual(['Réessayer'])
  })

  it('la file d’attente à un rang renvoie vers l’onglet Tâches, pour un administrateur', () => {
    act(() => useAppShellStore.setState({ isAdmin: true }))
    render(<Replay3dBand band={{ kind: 'queued', waiting: false, position: 3 }} commands={COMMANDS} locale="fr" />)
    expect(screen.getByRole('link', { name: 'Voir toutes les tâches' })).toHaveAttribute('href', '/admin/tasks')
  })

  it('sans rang (attente de la fin de la partie), ou hors administration, aucun lien', () => {
    act(() => useAppShellStore.setState({ isAdmin: true }))
    const { unmount } = render(
      <Replay3dBand band={{ kind: 'queued', waiting: true, position: 1 }} commands={COMMANDS} locale="fr" />,
    )
    expect(screen.queryByRole('link')).not.toBeInTheDocument()
    unmount()
    act(() => useAppShellStore.setState({ isAdmin: false }))
    render(<Replay3dBand band={{ kind: 'queued', waiting: false, position: 3 }} commands={COMMANDS} locale="fr" />)
    expect(screen.queryByRole('link')).not.toBeInTheDocument()
  })

  it('retenue par le téléchargement du jeu : le texte du serveur, et le seul retrait de la file', () => {
    act(() => useAppShellStore.setState({ isAdmin: true }))
    const download = 'Halo Infinite est encore en cours de téléchargement. La préparation reprendra seule.'
    render(<Replay3dBand band={{ kind: 'queued', waiting: false, position: 3, download }} commands={COMMANDS} locale="fr" />)
    expect(screen.getByText(download)).toBeInTheDocument()
    expect(screen.getAllByRole('button').map((b) => b.textContent)).toEqual(['Retirer de la file'])
    expect(screen.queryByRole('link')).not.toBeInTheDocument()
  })

  it('« Réduire » accompagne « Annuler » en préparation et en génération, nulle part ailleurs', () => {
    const onReduce = vi.fn()
    const names = (band: BandView) => {
      const { unmount } = render(<Replay3dBand band={band} commands={COMMANDS} locale="fr" onReduce={onReduce} />)
      const out = screen.queryAllByRole('button').map((b) => b.textContent)
      unmount()
      return out
    }
    expect(names({ kind: 'building', preparing: true, progress: 0 })).toEqual(['Réduire', 'Annuler'])
    expect(names({ kind: 'building', preparing: false, progress: 0.4 })).toEqual(['Réduire', 'Annuler'])
    expect(names({ kind: 'queued', waiting: false, position: 3 })).not.toContain('Réduire')
    expect(names({ kind: 'absent' })).not.toContain('Réduire')
    expect(names({ kind: 'failed', retryable: true, message: 'x' })).not.toContain('Réduire')
  })
})
