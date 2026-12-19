/**
 * Tests TeamColorPreview — l'aperçu des couleurs d'équipe : une mini-carte, quatre marqueurs par
 * équipe, puis les pastilles d'issue et d'escouade, toutes tirées des jetons sémantiques.
 */
import { afterEach, describe, expect, it } from 'vitest'
import { render, screen } from '@testing-library/react'
import { useAppShellStore } from '@/stores/appShellStore'
import { TeamColorPreview } from './TeamColorPreview'

describe('TeamColorPreview', () => {
  afterEach(() => {
    useAppShellStore.setState({ locale: 'fr' })
  })

  it('décrit la mini-carte pour un lecteur d’écran', () => {
    render(<TeamColorPreview />)
    expect(screen.getByRole('img', { name: "Aperçu des couleurs d'équipe sur une carte" })).toBeInTheDocument()
  })

  it('dessine quatre marqueurs par équipe, colorés par les jetons d’équipe', () => {
    const { container } = render(<TeamColorPreview />)
    const allies = container.querySelectorAll('[data-team="ally"]')
    const enemies = container.querySelectorAll('[data-team="enemy"]')
    expect(allies).toHaveLength(4)
    expect(enemies).toHaveLength(4)
    for (const marker of allies) expect(marker.getAttribute('style')).toContain('var(--ac-team-ally)')
    for (const marker of enemies) expect(marker.getAttribute('style')).toContain('var(--ac-team-enemy)')
  })

  it('montre les pastilles de victoire et de défaite, puis les quatre pastilles d’escouade', () => {
    render(<TeamColorPreview />)
    expect(screen.getByLabelText('victoire')).toHaveStyle({ backgroundColor: 'var(--ac-outcome-win)' })
    expect(screen.getByLabelText('défaite')).toHaveStyle({ backgroundColor: 'var(--ac-outcome-loss)' })
    for (const n of [1, 2, 3, 4]) {
      expect(screen.getByLabelText(new RegExp(`${n}$`))).toHaveStyle({
        backgroundColor: `var(--ac-squad-player-${n})`,
      })
    }
  })

  it('suit la langue de l’écran', () => {
    useAppShellStore.setState({ locale: 'en' })
    render(<TeamColorPreview />)
    expect(screen.getByRole('img', { name: 'Team colours preview on a map' })).toBeInTheDocument()
    expect(screen.getByLabelText('win')).toBeInTheDocument()
  })
})
