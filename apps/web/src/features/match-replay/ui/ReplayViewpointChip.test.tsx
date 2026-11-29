/**
 * Tests — LA MENTION « LU DU CÔTÉ DE <JOUEUR> » posée sur la carte (`ReplayViewpointChip`) : elle dit le nom du joueur dont
 * on lit le côté, dans les deux langues, sans capter le pointeur ; sans joueur à nommer, rien n'est écrit.
 */
import { cleanup, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'

import { COTES_MENTION_COTE } from '../model/cotesMentionCote'
import { ReplayViewpointChip } from './ReplayViewpointChip'

afterEach(cleanup)

describe('ReplayViewpointChip', () => {
  it('« Lu du côté de <joueur> » en français', () => {
    render(<ReplayViewpointChip name="Joueur 3" locale="fr" />)
    expect(screen.getByText('Lu du côté de Joueur 3')).toBeTruthy()
  })

  it('« Read from <joueur>\'s side » en anglais', () => {
    render(<ReplayViewpointChip name="Joueur 3" locale="en" />)
    expect(screen.getByText("Read from Joueur 3's side")).toBeTruthy()
  })

  it('ne capte pas le pointeur et se pose au coin haut gauche, à la marge de la cote', () => {
    const { container } = render(<ReplayViewpointChip name="Joueur 3" locale="fr" />)
    const mention = container.querySelector('[data-replay-viewpoint-chip]') as HTMLElement
    expect(mention.className).toContain('pointer-events-none')
    expect(mention.style.left).toBe(`${COTES_MENTION_COTE.margePx}px`)
    expect(mention.style.top).toBe(`${COTES_MENTION_COTE.margePx}px`)
  })

  it('sans joueur à nommer : rien', () => {
    const { container } = render(<ReplayViewpointChip name={null} locale="fr" />)
    expect(container.firstChild).toBeNull()
  })
})
