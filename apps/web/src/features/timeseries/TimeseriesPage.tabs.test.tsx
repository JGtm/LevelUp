/**
 * TimeseriesPage — la ligne d'onglets est collante, sous le bandeau des filtres (trois lignes collantes
 * empilées : onglets de section, filtres, onglets de la page), et change d'onglet par l'URL de la page.
 */
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, render, screen } from '@testing-library/react'

import { useAppShellStore } from '@/stores/appShellStore'
import { TimeseriesPage } from './TimeseriesPage'

const navigate = vi.fn(() => Promise.resolve())
let searchTab: string | undefined

vi.mock('@tanstack/react-router', () => ({
  useParams: () => ({ playerSlug: 'p' }),
  useSearch: () => ({ tab: searchTab }),
  useNavigate: () => navigate,
}))
vi.mock('./queries', () => ({
  useTimeseriesPage: () => ({
    data: { briefing_kpis: { marqueur: true } },
    isLoading: false,
    isError: false,
    refetch: vi.fn(),
  }),
}))
vi.mock('@/features/explorer/queries', () => ({ useExplorerMatches: () => ({ data: undefined }) }))
vi.mock('@/features/explorer/explorerTableRows', () => ({ normalizeExplorerTableRows: () => [] }))
vi.mock('@/lib/i18n/fieldMappings', () => ({ useFieldMappings: () => ({ data: undefined }) }))
vi.mock('@/features/_shared/SessionBriefing', () => ({
  SessionBriefing: () => <div data-testid="briefing" />,
}))
vi.mock('./TimeseriesPage.summary', () => ({ TimeseriesSummaryTab: () => <div data-testid="onglet-summary" /> }))
vi.mock('./TimeseriesPage.distributions', () => ({
  TimeseriesDistributionsTabView: () => <div data-testid="onglet-distributions" />,
}))
vi.mock('./TimeseriesPage.progression', () => ({
  TimeseriesProgressionTab: () => <div data-testid="onglet-progression" />,
}))
vi.mock('./TimeseriesPage.usages', () => ({ TimeseriesUsagesTab: () => <div data-testid="onglet-usages" /> }))

beforeEach(() => {
  navigate.mockClear()
  searchTab = undefined
  useAppShellStore.setState({ locale: 'fr' })
})

describe('TimeseriesPage — onglets collants', () => {
  it('rend les quatre onglets de la page dans une liste nommée, « Synthèse » sélectionné par défaut', () => {
    render(<TimeseriesPage />)
    const liste = screen.getByRole('tablist', { name: 'Onglets des séries temporelles' })
    const onglets = screen.getAllByRole('tab')
    expect(onglets.map((o) => o.textContent)).toEqual(['Synthèse', 'Distributions', 'Progression', 'Usages'])
    expect(onglets.every((o) => liste.contains(o))).toBe(true)
    expect(screen.getByRole('tab', { name: 'Synthèse' })).toHaveAttribute('aria-selected', 'true')
    expect(screen.getByTestId('onglet-summary')).toBeInTheDocument()
  })

  it('la ligne d’onglets colle SOUS le briefing (qui défile) : collante, après lui dans le flux', () => {
    render(<TimeseriesPage />)
    const rangee = screen.getByRole('tablist').parentElement as HTMLElement
    expect(rangee).toHaveClass('sticky')
    const briefing = screen.getByTestId('briefing')
    expect(briefing.closest('.sticky')).toBeNull()
    expect(briefing.compareDocumentPosition(rangee) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
  })

  it('sans bandeau de filtres frère, le décalage est celui de la ligne d’onglets de section seule', () => {
    render(<TimeseriesPage />)
    const rangee = screen.getByRole('tablist').parentElement as HTMLElement
    expect(rangee.style.top).toContain('2.75rem')
  })

  it('avec le bandeau des filtres en frère précédent, le décalage ajoute sa hauteur mesurée', () => {
    const lecture = vi
      .spyOn(HTMLElement.prototype, 'offsetHeight', 'get')
      .mockImplementation(function (this: HTMLElement) {
        return this.getAttribute('role') === 'navigation' ? 60 : 0
      })
    render(
      <>
        <div role="navigation" aria-label="Filtres" />
        <TimeseriesPage />
      </>,
    )
    const rangee = screen.getByRole('tablist').parentElement as HTMLElement
    expect(rangee.style.top).toContain('2.75rem')
    expect(rangee.style.top).toContain('60px')
    lecture.mockRestore()
  })

  it('l’onglet de l’URL est sélectionné et son contenu affiché', () => {
    searchTab = 'progression'
    render(<TimeseriesPage />)
    expect(screen.getByRole('tab', { name: 'Progression' })).toHaveAttribute('aria-selected', 'true')
    expect(screen.getByTestId('onglet-progression')).toBeInTheDocument()
    expect(screen.queryByTestId('onglet-summary')).toBeNull()
  })

  it('un clic sur un onglet change l’onglet dans l’URL de la page', () => {
    render(<TimeseriesPage />)
    fireEvent.click(screen.getByRole('tab', { name: 'Usages' }))
    expect(navigate).toHaveBeenCalledTimes(1)
    const [arg] = navigate.mock.calls[0] as unknown as [{ search: (prev: object) => object; replace: boolean }]
    expect(arg.replace).toBe(true)
    expect(arg.search({ x: 1 })).toEqual({ x: 1, tab: 'usages' })
  })
})
