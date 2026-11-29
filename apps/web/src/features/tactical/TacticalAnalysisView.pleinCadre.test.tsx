/**
 * TacticalAnalysisView — le plein cadre, avec la vraie vue et le vrai état de la page (`useCadreDeLaPage`) :
 *
 *   - entrer au plein cadre ne remonte pas le plan (même toile, même zone choisie) ;
 *   - Échap ferme UNE COUCHE PAR FRAPPE : le panneau des réglages, puis la mort choisie (qu'elle l'ait été avant ou après l'entrée), puis
 *     le plein cadre ; hors plein cadre, la dernière frappe écarte la zone ; au plein cadre elle ne l'écarte pas ;
 *   - la vue de réapparitions adverses a les mêmes boutons et la même sortie.
 *
 * Les lectures sont MOQUÉES ; la mise en page n'existe pas sous jsdom (`pleinCadre.logic.test.ts` et `TacticalFullFrame.test.tsx` la couvrent).
 */
import { fireEvent, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import type { TacticalCelluleReponse, TacticalRaster } from '@/lib/api/types'
import { useAppShellStore } from '@/stores/appShellStore'
import { renderWithProviders } from '@/test/render-utils'

import { getTacticalText } from './i18n'
import { BILAN, FRAG, MORT_COMPLETE } from './mort.fixtures'
import { ouvrirLePanneau } from './test/panneau'
import { TacticalAnalysisView } from './TacticalAnalysisView'
import { useCadreDeLaPage } from './useCadreDeLaPage'

vi.mock('@/lib/api/client', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@/lib/api/client')>()
  return { ...actual, api: { ...actual.api, getBlob: () => Promise.reject(new Error('pas de fond')) } }
})
const useTacticalRaster = vi.fn()
const useTacticalCellule = vi.fn()
vi.mock('./queries', async (importOriginal) => {
  const actual = await importOriginal<typeof import('./queries')>()
  return {
    ...actual,
    useTacticalRaster: (...a: unknown[]) => useTacticalRaster(...a),
    useTacticalCellule: (...a: unknown[]) => useTacticalCellule(...a),
    useTacticalSequence: () => ({ data: undefined, isPending: false, isError: true, error: { code: 'replay_not_available', message: 'x', retryable: false, status: 404 } }),
    usePrechargementDesLectures: () => () => {},
  }
})
vi.mock('./queriesReapparitions', () => ({
  useReapparitionsAdverses: () => ({ data: undefined, isPending: true, isError: false }),
  usePlanDuRognage: () => ({ href: null, decide: true }),
}))
vi.mock('@tanstack/react-router', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@tanstack/react-router')>()
  return { ...actual, Link: ({ children }: { children?: React.ReactNode }) => <a href="/rejeu">{children}</a> }
})
vi.mock('@/lib/i18n/fieldMappings', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@/lib/i18n/fieldMappings')>()
  return { ...actual, useOutcomeMapping: () => undefined }
})
vi.mock('@/lib/title-routing', () => ({ useTitleSlug: () => 'halo_infinite' }))

const t = getTacticalText('fr')

const RASTER: TacticalRaster = {
  map_id: 'streets', question: 'morts', qui: 'moi',
  bornes: { min_x: 0, max_x: 100, min_y: 0, max_y: 50, valide: true },
  pas_m: 10, echelle: { p50: 1, p95: 5, borne: 5, n_cellules: 1, symetrique: false },
  cellules: [{ col: 2, lig: 1, valeur: 14, brut: 14, matchs: 9, matchs_victoire: 5, matchs_defaite: 4, centre_x: 25, centre_y: 15 }],
  grappes: [], matchs_filtres: 50, matchs_retenus: 45, matchs_victoire: 20, matchs_defaite: 25, matchs_en_attente: 0, points_ignores: 0,
}
const DETAIL: TacticalCelluleReponse = { contributions: [MORT_COMPLETE, FRAG], zone: { nom: 'Place centrale' }, bilan: BILAN }

/** La page minimale : l'état du plein cadre vit au-dessus de la vue, comme dans `TacticalPage`. */
function Banc() {
  const cadre = useCadreDeLaPage()
  return (
    <TacticalAnalysisView
      cadre={cadre}
      playerSlug="JGtm"
      carte={{ mapId: 'streets', origine: 'url' }}
      mapName="Ruelles"
      locale="fr"
      t={t}
      matchIds={['m1']}
      coequipiers={[]}
    />
  )
}

const corps = () => screen.getByTestId('tactical-analysis-body')
const pleinCadre = () => corps().hasAttribute('data-plein-cadre')
const echap = () => fireEvent.keyDown(window, { key: 'Escape' })
const entrer = () => fireEvent.click(screen.getByRole('button', { name: t.frame.enter }))
const choisirUneMort = () => fireEvent.click(screen.getAllByTestId('tactical-rejeu-tile')[0])
const zoneAffichee = () => screen.queryByTestId('tactical-zone-label') !== null

beforeEach(() => {
  window.localStorage.setItem('replay-orientation.streets', '0')
  useAppShellStore.setState({
    locale: 'fr', userTimezone: 'UTC', currentTitleSlug: 'halo_infinite',
    availableTitles: [{ slug: 'halo_infinite', name: 'Halo Infinite', capabilities: ['replay', 'spawn_forecast'] }] as never,
  })
  useTacticalRaster.mockReturnValue({ data: RASTER, isPending: false, isError: false, isPlaceholderData: false })
  useTacticalCellule.mockReturnValue({ data: DETAIL, isPending: false, isError: false })
})

afterEach(() => {
  window.localStorage.clear()
  vi.clearAllMocks()
})

describe('entrer au plein cadre', () => {
  it('ne remonte pas le plan : la même toile, la même zone choisie', () => {
    renderWithProviders(<Banc />)
    const toile = screen.getByTestId('tactical-plan-canvas')
    expect(zoneAffichee()).toBe(true)
    entrer()
    expect(pleinCadre()).toBe(true)
    expect(screen.getByTestId('tactical-plan-canvas')).toBe(toile)
    expect(zoneAffichee()).toBe(true)
  })

  it('le bandeau du plan offre « Analyse » et « Quitter le plein cadre » ; la colonne d’analyse reste dans la page, repliée', () => {
    renderWithProviders(<Banc />)
    entrer()
    expect(screen.getByRole('button', { name: t.frame.analysis })).toHaveAttribute('aria-expanded', 'false')
    expect(screen.getByRole('button', { name: new RegExp(t.frame.exit) })).toBeInTheDocument()
    expect(screen.getByTestId('tactical-colonne-poignee')).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: t.frame.analysis }))
    expect(document.getElementById('tactical-colonne-analyse')?.style.width).toBe('360px')
    expect(screen.getByTestId('tactical-zone-title')).toBeInTheDocument()
  })

  it('le bouton « Quitter le plein cadre » rend la page', () => {
    renderWithProviders(<Banc />)
    entrer()
    fireEvent.click(screen.getByRole('button', { name: new RegExp(t.frame.exit) }))
    expect(pleinCadre()).toBe(false)
  })
})

describe('Échap : une couche par frappe', () => {
  it('le panneau des réglages d’abord, puis le plein cadre', () => {
    renderWithProviders(<Banc />)
    entrer()
    ouvrirLePanneau()
    echap()
    expect(screen.queryByRole('dialog', { name: t.settings.panelTitle })).toBeNull()
    expect(pleinCadre()).toBe(true)
    echap()
    expect(pleinCadre()).toBe(false)
  })

  it('la mort choisie APRÈS l’entrée se referme avant le plein cadre', () => {
    renderWithProviders(<Banc />)
    entrer()
    choisirUneMort()
    expect(zoneAffichee()).toBe(false)
    echap()
    expect(pleinCadre()).toBe(true)
    expect(zoneAffichee()).toBe(true)
    echap()
    expect(pleinCadre()).toBe(false)
  })

  it('la mort choisie AVANT l’entrée se referme aussi avant le plein cadre', () => {
    renderWithProviders(<Banc />)
    choisirUneMort()
    entrer()
    echap()
    expect(pleinCadre()).toBe(true)
    expect(zoneAffichee()).toBe(true)
    echap()
    expect(pleinCadre()).toBe(false)
  })

  it('la zone affichée n’est PAS écartée par la frappe qui quitte le plein cadre ; hors plein cadre, la frappe suivante l’écarte', () => {
    renderWithProviders(<Banc />)
    entrer()
    echap()
    expect(pleinCadre()).toBe(false)
    expect(zoneAffichee()).toBe(true)
    echap()
    expect(zoneAffichee()).toBe(false)
  })

  it('un panneau, une mort et le plein cadre ouverts ensemble : trois frappes, trois couches, dans l’ordre', () => {
    renderWithProviders(<Banc />)
    entrer()
    choisirUneMort()
    ouvrirLePanneau()
    echap()
    expect(screen.queryByRole('dialog', { name: t.settings.panelTitle })).toBeNull()
    expect(zoneAffichee()).toBe(false)
    expect(pleinCadre()).toBe(true)
    echap()
    expect(zoneAffichee()).toBe(true)
    expect(pleinCadre()).toBe(true)
    echap()
    expect(pleinCadre()).toBe(false)
  })
})

describe('la lecture « Réapparitions adverses »', () => {
  it('a les mêmes boutons, et Échap la quitte du plein cadre', () => {
    renderWithProviders(<Banc />)
    fireEvent.change(ouvrirLePanneau().getByRole('combobox', { name: t.pillReading }), { target: { value: 'reapparitions_adverses' } })
    expect(screen.getByTestId('tactical-reapp-plan')).toBeInTheDocument()
    entrer()
    expect(pleinCadre()).toBe(true)
    expect(screen.getByRole('button', { name: t.frame.analysis })).toBeInTheDocument()
    echap()
    expect(pleinCadre()).toBe(false)
  })
})
