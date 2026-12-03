/**
 * AdminManagementPage.test.tsx — l'onglet Gestion ne montre que ce que l'instance offre :
 * Utilisateurs sous `can_use_accounts`, Invitations sous `can_use_invitations` (ADR 0044).
 * Les sections sont remplacées par des marqueurs : seul le branchement est testé ici.
 */
import { act, render, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import type { CapabilityMap } from '@/lib/api/types'
import { useAppShellStore } from '@/stores/appShellStore'
import { accountsCapabilities, desktopCapabilities, testCapabilities } from '@/test/capabilities'
import { AdminManagementPage } from './AdminManagementPage'

vi.mock('../sections/IdentitiesSection', () => ({
  IdentitiesSection: () => <div data-testid="identites" />,
}))
vi.mock('../sections/UsersSection', () => ({
  UsersSection: () => <div data-testid="utilisateurs" />,
}))
vi.mock('../sections/InvitesSection', () => ({
  InvitesSection: () => <div data-testid="invitations" />,
}))
vi.mock('../titles/AdminTitlesPage', () => ({
  AdminTitlesPage: () => <div data-testid="titres" />,
}))

function setCapabilities(overrides: Partial<CapabilityMap>) {
  act(() => useAppShellStore.setState({ locale: 'fr', capabilities: testCapabilities(overrides) }))
}

describe('AdminManagementPage', () => {
  beforeEach(() => act(() => useAppShellStore.setState({ locale: 'fr' })))
  afterEach(() => act(() => useAppShellStore.setState({ capabilities: null })))

  it('sans comptes ni invitations (bureau) : ni Utilisateurs ni Inviter, le reste demeure', () => {
    setCapabilities(desktopCapabilities())
    render(<AdminManagementPage />)
    expect(screen.queryByText('Utilisateurs')).toBeNull()
    expect(screen.queryByTestId('utilisateurs')).toBeNull()
    expect(screen.queryByText('Inviter un joueur')).toBeNull()
    expect(screen.queryByTestId('invitations')).toBeNull()
    expect(screen.getByText('Identités')).toBeTruthy()
    expect(screen.getByTestId('identites')).toBeTruthy()
    expect(screen.getByText('Titres')).toBeTruthy()
    expect(screen.getByTestId('titres')).toBeTruthy()
  })

  it('avec comptes et invitations (site hébergé) : tout est présent', () => {
    setCapabilities(accountsCapabilities('xbox'))
    render(<AdminManagementPage />)
    expect(screen.getByText('Utilisateurs')).toBeTruthy()
    expect(screen.getByTestId('utilisateurs')).toBeTruthy()
    expect(screen.getByText('Inviter un joueur')).toBeTruthy()
    expect(screen.getByTestId('invitations')).toBeTruthy()
    expect(screen.getByTestId('identites')).toBeTruthy()
    expect(screen.getByTestId('titres')).toBeTruthy()
  })

  it('les deux capacités sont indépendantes : comptes sans invitations', () => {
    setCapabilities({ can_use_accounts: true, can_use_invitations: false })
    render(<AdminManagementPage />)
    expect(screen.getByTestId('utilisateurs')).toBeTruthy()
    expect(screen.queryByTestId('invitations')).toBeNull()
    expect(screen.queryByText('Inviter un joueur')).toBeNull()
  })
})
