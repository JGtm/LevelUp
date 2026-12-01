import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, render, screen } from '@testing-library/react'

import type { HeatmapCellPoint } from '@/components/charts/Heatmap2DChart'
import type { FilterContextInput, RelationsMomentsResponse } from '@/lib/api/types'
import { useRelationsPrefsStore } from '@/stores/relationsPrefsStore'

import { getPalmaresText } from './i18n'
import { RelationsMomentsSection } from './RelationsMomentsSection'

// La grille canonique est remplacée par un témoin qui garde ses propriétés : on éprouve ce que
// la section lui PASSE (points, axes, marges), pas le rendu ECharts.
interface ChartProps {
  series: { datapoints: HeatmapCellPoint[] }[]
  axisNames?: { x?: string; y?: string }
  axisTuning?: { xLabelInterval?: number; xLabelFormatter?: (c: string, i: number) => string }
  gridOverride?: { left?: number; right?: number }
  formatTooltip?: (p: HeatmapCellPoint) => string
}
let derniereGrille: ChartProps | null = null
vi.mock('@/components/charts/Heatmap2DChart', () => ({
  Heatmap2DChart: (props: ChartProps) => {
    derniereGrille = props
    return <div data-testid="grille-stub" />
  },
}))

vi.mock('@/components/charts/_utils', () => ({
  escapeHtml: (s: string) => s,
  getEChartsThemeColors: () => ({ text: 'x' }),
}))

vi.mock('@tanstack/react-router', () => ({ useNavigate: () => vi.fn() }))
vi.mock('@/lib/title-routing', () => ({ useTitleSlug: () => 'halo_infinite' }))
vi.mock('./RelationsRivalryCards', () => ({ RelationsRivalryCards: () => null }))

const DONNEES: RelationsMomentsResponse = {
  top_relations: 12,
  heatmap: [{ xuid: 'x1', gamertag: 'Foe', hour: 19, count: 7 }],
  heatmap_dow: [{ xuid: 'x1', gamertag: 'Foe', day_of_week: 1, count: 7 }],
  heatmap_day_moment: [
    { xuid: 'x1', gamertag: 'Foe', day_of_week: 0, moment: 3, count: 3 },
    { xuid: 'x1', gamertag: 'Foe', day_of_week: 1, moment: 0, count: 4 },
  ],
  rivalries: [],
}

vi.mock('./queries', () => ({
  useRelationsMoments: () => ({ data: DONNEES, isLoading: false, isError: false }),
}))

const TEXT = getPalmaresText('fr').relations.moments

function monter() {
  return render(
    <RelationsMomentsSection playerSlug="p" filterContext={{} as FilterContextInput} filterHash="h" text={TEXT} />,
  )
}

describe('RelationsMomentsSection : découpages de la grille', () => {
  beforeEach(() => {
    derniereGrille = null
    useRelationsPrefsStore.setState(useRelationsPrefsStore.getInitialState(), true)
  })
  afterEach(() => {
    useRelationsPrefsStore.setState(useRelationsPrefsStore.getInitialState(), true)
  })

  it('propose les trois boutons, dans l’ordre de la maquette', () => {
    monter()
    const boutons = screen.getByTestId('palmares-heatmap-mode').querySelectorAll('button')
    expect([...boutons].map((b) => b.textContent)).toEqual(['Par heure', 'Par jour', 'Par jour et moment'])
  })

  it('ouvre par défaut sur « Par jour et moment »', () => {
    monter()
    expect(screen.getByRole('button', { name: 'Par jour et moment' })).toHaveAttribute('aria-pressed', 'true')
    expect(screen.getByRole('button', { name: 'Par heure' })).toHaveAttribute('aria-pressed', 'false')
    expect(derniereGrille?.axisNames?.x).toBe('Jour et moment')
  })

  it('par défaut : 34 colonnes, en-têtes de jours et légende des moments', () => {
    monter()
    const colonnes = new Set(derniereGrille?.series[0].datapoints.map((p) => p.x))
    expect(colonnes.size).toBe(34)
    // Marges fixes du tracé : l’en-tête de jours (DOM) se cale dessus.
    expect(derniereGrille?.gridOverride).toEqual({ left: 116, right: 24 })
    expect(derniereGrille?.axisTuning?.xLabelInterval).toBe(0)
    expect(derniereGrille?.axisTuning?.xLabelFormatter?.('Lun matin', 1)).toBe('Ap.-m.')

    const entetes = screen.getByTestId('palmares-heatmap-day-headers')
    expect(entetes.textContent).toBe('LunMarMerJeuVenSamDim')
    const legende = screen.getByTestId('palmares-heatmap-moments-legend')
    expect(legende.textContent).toContain('de 6 h à 12 h')
    expect(legende.textContent).toContain('compte dans la nuit du vendredi')
  })

  it('la nuit du lundi à 2 h tombe dans « Dim nuit », lundi d’abord', () => {
    monter()
    const points = derniereGrille?.series[0].datapoints ?? []
    expect(points.find((p) => p.x === 'Dim nuit')?.value).toBe(3)
    expect(points.find((p) => p.x === 'Lun matin')?.value).toBe(4)
    expect(points[0].x).toBe('Lun matin')
  })

  it('l infobulle nomme le jour et le moment, pas seulement un créneau', () => {
    monter()
    const point = (derniereGrille?.series[0].datapoints ?? []).find((p) => p.x === 'Lun matin')
    const html = derniereGrille?.formatTooltip?.(point as HeatmapCellPoint) ?? ''
    expect(html).toContain('Joueur : Foe')
    expect(html).toContain('Jour et moment : Lun matin')
    expect(html).toContain('Matchs communs : 4')
  })

  it('bascule sur « Par heure » : 24 colonnes simples, plus d’en-têtes ni de légende', () => {
    monter()
    fireEvent.click(screen.getByRole('button', { name: 'Par heure' }))
    expect(useRelationsPrefsStore.getState().heatmapMode).toBe('hour')
    expect(new Set(derniereGrille?.series[0].datapoints.map((p) => p.x)).size).toBe(24)
    expect(derniereGrille?.gridOverride).toBeUndefined()
    expect(derniereGrille?.axisTuning).toBeUndefined()
    expect(screen.queryByTestId('palmares-heatmap-day-headers')).toBeNull()
    expect(screen.queryByTestId('palmares-heatmap-moments-legend')).toBeNull()
  })

  it('bascule sur « Par jour » : sept colonnes, lundi d’abord', () => {
    monter()
    fireEvent.click(screen.getByRole('button', { name: 'Par jour' }))
    const colonnes = [...new Set(derniereGrille?.series[0].datapoints.map((p) => p.x))]
    expect(colonnes).toEqual(['Lun', 'Mar', 'Mer', 'Jeu', 'Ven', 'Sam', 'Dim'])
    expect(derniereGrille?.axisNames?.x).toBe('Jour')
  })
})
