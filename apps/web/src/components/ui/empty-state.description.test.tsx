import { describe, it, expect } from 'vitest'
import { render } from '@testing-library/react'
import { EmptyStateCard, EmptyStateNotice } from './empty-state'

describe('description facultative', () => {
  it('sans description, aucun paragraphe de description n est rendu', () => {
    const { container } = render(<EmptyStateNotice title="Vide" size="compact" />)
    expect(container.querySelectorAll('p')).toHaveLength(1)
    const card = render(<EmptyStateCard title="Vide" />)
    expect(card.container.querySelectorAll('p')).toHaveLength(1)
  })

  it('avec description, elle est rendue', () => {
    const { container } = render(<EmptyStateNotice title="Vide" description="Détail" />)
    expect(container.querySelectorAll('p')).toHaveLength(2)
  })
})
