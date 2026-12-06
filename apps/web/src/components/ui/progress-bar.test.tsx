/**
 * ProgressBar — la barre de progression unique : accessibilité, arrondi et couleur écrits une seule fois.
 */
import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'

import { ProgressBar } from './progress-bar'

describe('ProgressBar', () => {
  it('dit sa mesure au lecteur d’écran : nom, bornes et valeur', () => {
    render(<ProgressBar label="Préparation" value={42} />)
    const bar = screen.getByRole('progressbar', { name: 'Préparation' })
    expect(bar).toHaveAttribute('aria-valuemin', '0')
    expect(bar).toHaveAttribute('aria-valuemax', '100')
    expect(bar).toHaveAttribute('aria-valuenow', '42')
  })

  it('remplit à la proportion de la borne, sans jamais déborder de la piste', () => {
    const { container, rerender } = render(<ProgressBar label="x" value={25} />)
    const fill = () => container.querySelector<HTMLElement>('[role="progressbar"] > *')
    expect(fill()?.style.width).toBe('25%')
    rerender(<ProgressBar label="x" value={140} />)
    expect(fill()?.style.width).toBe('100%')
    rerender(<ProgressBar label="x" value={-5} />)
    expect(fill()?.style.width).toBe('0%')
  })

  it('une borne propre : la valeur se lit contre elle (plancher d’un effectif)', () => {
    const { container } = render(<ProgressBar label="Matchs" value={2} max={3} />)
    const bar = screen.getByRole('progressbar')
    expect(bar).toHaveAttribute('aria-valuemax', '3')
    expect(bar).toHaveAttribute('aria-valuenow', '2')
    expect(container.querySelector<HTMLElement>('[role="progressbar"] > *')?.style.width).toBe('66.66666666666666%')
  })

  it('indéterminée (valeur nulle) : aucune valeur annoncée, remplissage qui pulse', () => {
    const { container } = render(<ProgressBar label="Préparation" value={null} />)
    const bar = screen.getByRole('progressbar')
    expect(bar).not.toHaveAttribute('aria-valuenow')
    const fill = container.querySelector<HTMLElement>('[role="progressbar"] > *')
    expect(fill?.className).toContain('animate-pulse')
    expect(fill?.style.width).toBe('')
  })

  it('la mesure dite au lecteur peut différer du pourcentage (valuetext)', () => {
    render(<ProgressBar label="Score" value={70} valueText="30" />)
    expect(screen.getByRole('progressbar')).toHaveAttribute('aria-valuetext', '30')
  })

  it('la couleur du remplissage vient d’un jeton passé par l’appelant, jamais d’une valeur écrite ici', () => {
    const { container } = render(<ProgressBar label="x" value={10} fillColor="var(--ac-info)" />)
    expect(container.querySelector<HTMLElement>('[role="progressbar"] > *')?.style.backgroundColor).toBe('var(--ac-info)')
  })

  it('sans couleur donnée, le remplissage prend la couleur primaire du thème', () => {
    const { container } = render(<ProgressBar label="x" value={10} />)
    expect(container.querySelector('[role="progressbar"] > *')?.className).toContain('bg-primary')
  })

  it('en ligne (span) : la barre se pose dans un texte sans casser le HTML', () => {
    const { container } = render(
      <p>
        <ProgressBar label="x" value={10} as="span" />
      </p>,
    )
    expect(container.querySelector('p > span[role="progressbar"]')).not.toBeNull()
    expect(container.querySelector('p div')).toBeNull()
  })

  it('porte du contenu dans la piste, au-dessus du remplissage', () => {
    render(
      <ProgressBar label="Score" value={50}>
        <span>43</span>
      </ProgressBar>,
    )
    expect(screen.getByRole('progressbar')).toHaveTextContent('43')
  })
})
