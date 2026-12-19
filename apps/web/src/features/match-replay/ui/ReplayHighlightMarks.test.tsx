/**
 * Tests — les repères des temps forts sur les deux frises (à pistes du Standard, compacte du Cinéma) : un bouton
 * par moment, nommé par sa nature, son chrono et son joueur, qui saute au début du moment ; rien quand il n'y en
 * a pas ; la géométrie est celle des marques ; la couleur passe par un jeton.
 */
import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'

import { tokenCssVar } from '@/lib/accessibility/semantic-tokens'

import { trackLeft } from '../model/replayTimelineTracksLogic'
import type { PlacedHighlight } from '../model/highlightMarks'
import { makeTimeline } from '../test/transportStubs'
import { ReplayHighlightMarks } from './ReplayHighlightMarks'
import { ReplayTimelineCompact } from './ReplayTimelineCompact'
import { ReplayTimelineTracks } from './ReplayTimelineTracks'

/** La position telle que le moteur la lit : jsdom range un `calc()` dans sa forme normalisée, la comparaison passe par lui. */
function leftAsParsed(ratio: number): string {
  const probe = document.createElement('i')
  probe.style.left = trackLeft(ratio)
  return probe.style.left
}

const MARK_A: PlacedHighlight = { id: 'a', xuid: 'x-a', ratio: 0.25, frame: 25, label: 'Temps fort : Série à 0:12, Alice' }
const MARK_B: PlacedHighlight = { id: 'b', xuid: 'x-b', ratio: 0.75, frame: 75, label: 'Temps fort : Précision à 1:02, Bob' }

describe('ReplayHighlightMarks', () => {
  it.each(['track', 'compact'] as const)('variante %s : un bouton par moment, nommé, posé à son ratio', (variant) => {
    render(<ReplayHighlightMarks highlights={[MARK_A, MARK_B]} onSelect={vi.fn()} variant={variant} />)
    const a = screen.getByRole('button', { name: MARK_A.label })
    const b = screen.getByRole('button', { name: MARK_B.label })
    expect(a.style.left).toBe(leftAsParsed(0.25))
    expect(b.style.left).toBe(leftAsParsed(0.75))
  })

  it('un clic donne l’identité du moment, sans autre geste', () => {
    const onSelect = vi.fn()
    render(<ReplayHighlightMarks highlights={[MARK_A, MARK_B]} onSelect={onSelect} variant="track" />)
    fireEvent.click(screen.getByRole('button', { name: MARK_B.label }))
    expect(onSelect).toHaveBeenCalledTimes(1)
    expect(onSelect).toHaveBeenCalledWith('b')
  })

  it('la couleur du repère est un jeton, pas une valeur', () => {
    render(<ReplayHighlightMarks highlights={[MARK_A]} onSelect={vi.fn()} variant="track" />)
    const button = screen.getByRole('button', { name: MARK_A.label })
    const glyph = button.firstElementChild as HTMLElement
    expect(glyph.style.background).toBe(tokenCssVar('info'))
  })

  it('l’infobulle est le nom du repère', () => {
    render(<ReplayHighlightMarks highlights={[MARK_A]} onSelect={vi.fn()} variant="compact" />)
    expect(screen.getByRole('button', { name: MARK_A.label })).toHaveAttribute('title', MARK_A.label)
  })
})

describe('frise à pistes (Standard) — rangée « Temps forts »', () => {
  it('avec des repères : la rangée existe, nommée, et un clic appelle le geste de la frise', () => {
    const onSelectHighlight = vi.fn()
    render(<ReplayTimelineTracks {...makeTimeline({ highlights: [MARK_A], onSelectHighlight })} clockRef={{ current: null }} />)
    expect(screen.getByText('Temps forts')).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: MARK_A.label }))
    expect(onSelectHighlight).toHaveBeenCalledWith('a')
  })

  it('sans repère : aucune rangée, aucun libellé', () => {
    render(<ReplayTimelineTracks {...makeTimeline()} clockRef={{ current: null }} />)
    expect(screen.queryByText('Temps forts')).not.toBeInTheDocument()
  })

  it('frise repliée : les repères restent (ils sont sur la rangée du curseur, pas dans les pistes repliables)', () => {
    render(
      <ReplayTimelineTracks
        {...makeTimeline({ highlights: [MARK_A], onSelectHighlight: vi.fn(), tracksExpanded: false })}
        clockRef={{ current: null }}
      />,
    )
    expect(screen.getByRole('button', { name: MARK_A.label })).toBeInTheDocument()
  })
})

describe('frise compacte (Cinéma)', () => {
  it('avec des repères : un bouton par moment, et un clic appelle le geste de la frise', () => {
    const onSelectHighlight = vi.fn()
    render(<ReplayTimelineCompact timeline={makeTimeline({ highlights: [MARK_A, MARK_B], onSelectHighlight })} />)
    fireEvent.click(screen.getByRole('button', { name: MARK_B.label }))
    expect(onSelectHighlight).toHaveBeenCalledWith('b')
    expect(screen.getByRole('button', { name: MARK_A.label })).toBeInTheDocument()
  })

  it('sans repère : aucun bouton de temps fort', () => {
    render(<ReplayTimelineCompact timeline={makeTimeline()} />)
    expect(screen.queryByRole('button', { name: /Temps fort/ })).not.toBeInTheDocument()
  })
})
