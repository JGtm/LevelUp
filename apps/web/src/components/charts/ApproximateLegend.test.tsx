import { act, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'

import { useAppShellStore } from '@/stores/appShellStore'

import { ApproximateLegend } from './ApproximateLegend'

afterEach(() => useAppShellStore.setState({ locale: 'fr' }))

describe('légende « approximatif »', () => {
  it('absente quand aucune valeur marquée n’est affichée', () => {
    const { container } = render(<ApproximateLegend show={false} />)
    expect(container.textContent).toBe('')
  })

  it('présente en français quand une valeur est marquée', () => {
    render(<ApproximateLegend show />)
    expect(screen.getByText('≈ : valeur approximative')).toBeTruthy()
  })

  it('présente en anglais quand la langue de l’application est l’anglais', () => {
    act(() => useAppShellStore.setState({ locale: 'en' }))
    render(<ApproximateLegend show />)
    expect(screen.getByText('≈ : approximate value')).toBeTruthy()
  })
})
