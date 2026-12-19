/**
 * Tests ExplorerMatchesTable — colonne « Contexte » : un symbole (une silhouette pour Solo, trois pour Escouade)
 * dans un rond teinté, dont le texte passe en nom accessible et en infobulle ; la pastille « bot » reste.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { screen, within } from '@testing-library/react'

vi.mock('@tanstack/react-router', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@tanstack/react-router')>()
  return {
    ...actual,
    Link: ({ children, to, ...rest }: { children?: React.ReactNode; to: string } & React.AnchorHTMLAttributes<HTMLAnchorElement>) => (
      <a href={to} {...rest}>
        {children}
      </a>
    ),
  }
})

import { renderWithProviders } from '@/test/render-utils'
import { useAppShellStore } from '@/stores/appShellStore'

import { ExplorerMatchesTable } from './ExplorerMatchesTable'
import { makeRow, resetTitleAndWaypointPref } from './ExplorerMatchesTable.fixtures'

beforeEach(() => {
  resetTitleAndWaypointPref()
  useAppShellStore.setState({ locale: 'fr' })
})
afterEach(resetTitleAndWaypointPref)

describe('ExplorerMatchesTable — colonne « Contexte » en symbole', () => {
  it('garde l’en-tête court « Contexte »', () => {
    renderWithProviders(<ExplorerMatchesTable rows={[makeRow(1)]} playerSlug="me" />)
    expect(screen.getByRole('columnheader', { name: 'Contexte' })).toBeInTheDocument()
  })

  it('Escouade : un symbole nommé « Escouade », avec le même texte en infobulle, sans pastille de texte', () => {
    renderWithProviders(<ExplorerMatchesTable rows={[makeRow(1, { is_with_friends: true })]} playerSlug="me" />)
    const symbole = screen.getByRole('img', { name: 'Escouade' })
    expect(symbole).toHaveAttribute('title', 'Escouade')
    expect(symbole.textContent).toBe('')
    expect(screen.queryByText('Escouade')).toBeNull()
  })

  it('Solo : un symbole nommé « Solo »', () => {
    renderWithProviders(<ExplorerMatchesTable rows={[makeRow(1, { is_with_friends: false })]} playerSlug="me" />)
    const symbole = screen.getByRole('img', { name: 'Solo' })
    expect(symbole).toHaveAttribute('title', 'Solo')
    expect(screen.queryByText('Solo')).toBeNull()
  })

  it('suit la langue : « Squad » en anglais', () => {
    useAppShellStore.setState({ locale: 'en' })
    renderWithProviders(<ExplorerMatchesTable rows={[makeRow(1, { is_with_friends: true })]} playerSlug="me" />)
    expect(screen.getByRole('img', { name: 'Squad' })).toBeInTheDocument()
  })

  it('une silhouette pour Solo, trois pour Escouade', () => {
    renderWithProviders(
      <ExplorerMatchesTable
        rows={[makeRow(1, { is_with_friends: false }), makeRow(2, { is_with_friends: true })]}
        playerSlug="me"
      />,
    )
    expect(screen.getByRole('img', { name: 'Solo' }).querySelectorAll('circle')).toHaveLength(1)
    expect(screen.getByRole('img', { name: 'Escouade' }).querySelectorAll('circle')).toHaveLength(3)
  })

  it('couleurs par jeton : Escouade au jeton « info », Solo au texte atténué, aucune valeur codée', () => {
    renderWithProviders(
      <ExplorerMatchesTable
        rows={[makeRow(1, { is_with_friends: false }), makeRow(2, { is_with_friends: true })]}
        playerSlug="me"
      />,
    )
    const escouade = screen.getByRole('img', { name: 'Escouade' })
    const solo = screen.getByRole('img', { name: 'Solo' })
    expect(escouade.style.color).toBe('var(--ac-info)')
    expect(escouade.getAttribute('style')).not.toMatch(/#|rgb|hsl/)
    expect(solo.className).toContain('text-muted-foreground')
    expect(solo.getAttribute('style') ?? '').not.toMatch(/#|rgb|hsl/)
  })

  it('le symbole a la même taille pour Solo et Escouade (colonne étroite)', () => {
    renderWithProviders(
      <ExplorerMatchesTable
        rows={[makeRow(1, { is_with_friends: false }), makeRow(2, { is_with_friends: true })]}
        playerSlug="me"
      />,
    )
    for (const name of ['Solo', 'Escouade']) {
      const classes = screen.getByRole('img', { name }).className
      expect(classes).toContain('h-[22px]')
      expect(classes).toContain('w-[22px]')
    }
  })

  it('la pastille « bot » reste à côté du symbole', () => {
    renderWithProviders(<ExplorerMatchesTable rows={[makeRow(1, { had_bot_teammate: true })]} playerSlug="me" />)
    const cell = screen.getByRole('img', { name: 'Solo' }).closest('td')!
    expect(within(cell).getByText('bot')).toBeInTheDocument()
  })
})
