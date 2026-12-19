/**
 * ParcoursRating : l'infobulle d'un point de la courbe écrit la note dans la langue de la page
 * (séparateur de milliers et virgule décimale en français, point décimal en anglais).
 */
import { afterEach, describe, expect, it, vi } from 'vitest'
import { render } from '@testing-library/react'

import type { LineMarksPoint } from '@/components/charts/lineMarksOption'
import { useAppShellStore } from '@/stores/appShellStore'

let captured: readonly LineMarksPoint[] = []
vi.mock('@/components/charts/LineMarksChart', () => ({
  LineMarksChart: ({ points }: { points: readonly LineMarksPoint[] }) => {
    captured = points
    return null
  },
}))

import type { AscensionJourney } from '../types'
import { ParcoursRating } from './ParcoursRating'

const journey = {
  rating_year: [{ date: '2026-12-01', value: 1594.1764112060168 }],
  rating_marks: [],
} as unknown as AscensionJourney

afterEach(() => useAppShellStore.setState({ locale: 'fr' }))

describe('ParcoursRating', () => {
  it("écrit la note de l'infobulle dans la langue", () => {
    useAppShellStore.setState({ locale: 'fr' })
    const { unmount } = render(<ParcoursRating journey={journey} />)
    expect(captured[0].tooltip[0]).toContain('1 594,18')
    unmount()
    useAppShellStore.setState({ locale: 'en' })
    render(<ParcoursRating journey={journey} />)
    expect(captured[0].tooltip[0]).toContain('1,594.18')
  })
})
