/**
 * Replay3dBand.test.tsx — le bandeau de la vue 3D se ferme par sa croix (`onClose`, qui rend la vue 2D) : sans elle, un
 * match dont la 3D attend (film absent, file) laissait le bandeau sur la toile 2D sans autre sortie que le menu « Vue ».
 */
import { fireEvent, render, screen } from '@testing-library/react'
import { act } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { useAppShellStore } from '@/stores/appShellStore'

import { Replay3dBand } from './Replay3dBand'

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

  it('la croix ferme le bandeau', () => {
    const onClose = vi.fn()
    render(
      <Replay3dBand
        band={{ kind: 'failed', retryable: true, message: 'Film absent de l’archive.' }}
        commands={{ prepare: vi.fn(), cancel: vi.fn(), freeSpace: vi.fn() }}
        locale="fr"
        onClose={onClose}
      />,
    )
    fireEvent.click(screen.getByRole('button', { name: 'Revenir à la vue 2D' }))
    expect(onClose).toHaveBeenCalledTimes(1)
  })

  it('la file d’attente à un rang renvoie vers l’onglet Tâches, pour un administrateur', () => {
    act(() => useAppShellStore.setState({ isAdmin: true }))
    render(<Replay3dBand band={{ kind: 'queued', waiting: false, position: 3 }} commands={COMMANDS} locale="fr" onClose={vi.fn()} />)
    expect(screen.getByRole('link', { name: 'Voir toutes les tâches' })).toHaveAttribute('href', '/admin/tasks')
  })

  it('sans rang (attente de la fin de la partie), ou hors administration, aucun lien', () => {
    act(() => useAppShellStore.setState({ isAdmin: true }))
    const { unmount } = render(
      <Replay3dBand band={{ kind: 'queued', waiting: true, position: 1 }} commands={COMMANDS} locale="fr" onClose={vi.fn()} />,
    )
    expect(screen.queryByRole('link')).not.toBeInTheDocument()
    unmount()
    act(() => useAppShellStore.setState({ isAdmin: false }))
    render(<Replay3dBand band={{ kind: 'queued', waiting: false, position: 3 }} commands={COMMANDS} locale="fr" onClose={vi.fn()} />)
    expect(screen.queryByRole('link')).not.toBeInTheDocument()
  })
})
