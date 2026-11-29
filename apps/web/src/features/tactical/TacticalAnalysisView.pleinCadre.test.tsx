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
import { useState } from 'react'
import { fireEvent, screen, within } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import type { TacticalCelluleReponse, TacticalMapCard, TacticalRaster } from '@/lib/api/types'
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

function carte(map_id: string, nom: string, matchs: number, sous_plancher = false): TacticalMapCard {
  return { map_id, map_name: nom, map_label: nom, map_filter_key: nom, matchs, victoires: Math.floor(matchs / 2) + 2, defaites: Math.floor(matchs / 2) - 3, sous_plancher }
}
/** Les cartes servies à la page, dans le désordre : le menu les range comme la colonne des cartes. */
const CARTES = [carte('aquarius', 'Aquarius', 9, true), carte('lock', 'Écluse', 18), carte('streets', 'Ruelles', 24), carte('behemoth', 'Béhémoth', 4)]

/** La page minimale : l'état du plein cadre vit au-dessus de la vue, comme dans `TacticalPage`, et changer de carte recrée la vue. */
function Banc() {
  const cadre = useCadreDeLaPage()
  const [mapId, setMapId] = useState('streets')
  return (
    <TacticalAnalysisView
      key={mapId}
      cadre={cadre}
      cartes={CARTES}
      onCarte={setMapId}
      playerSlug="JGtm"
      carte={{ mapId, origine: 'url' }}
      mapName={CARTES.find((c) => c.map_id === mapId)?.map_label ?? ''}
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

describe('le menu de changement de carte, au plein cadre', () => {
  const menu = () => screen.getByTestId('tactical-menu-cartes')
  const nom = () => within(menu()).getByRole('button', { name: /Ruelles|Écluse|Béhémoth/ })

  it('hors plein cadre, le nom de la carte est un simple titre : la colonne des cartes est là', () => {
    renderWithProviders(<Banc />)
    expect(screen.queryByTestId('tactical-menu-cartes')).toBeNull()
  })

  it('le nom de la carte ouvre les cartes ouvrables, de la plus jouée à la moins jouée, avec leur résumé, la carte affichée choisie', () => {
    renderWithProviders(<Banc />)
    entrer()
    expect(nom()).toHaveAttribute('aria-expanded', 'false')
    fireEvent.click(nom())
    const options = within(screen.getByRole('listbox', { name: t.mapsTitle })).getAllByRole('option')
    // Les mêmes données et le même tri que la colonne des cartes : les cartes sous le plancher n'y sont pas.
    expect(options.map((o) => o.textContent)).toEqual([
      `Ruelles${t.tileSummary(24, 14, 9)}`,
      `Écluse${t.tileSummary(18, 11, 6)}`,
      `Béhémoth${t.tileSummary(4, 4, -1)}`,
    ])
    expect(options[0]).toHaveAttribute('aria-selected', 'true')
    expect(options[0]).toHaveFocus()
  })

  it('choisir une carte change de carte SANS quitter le plein cadre', () => {
    renderWithProviders(<Banc />)
    entrer()
    fireEvent.click(nom())
    fireEvent.click(screen.getByRole('option', { name: /Écluse/ }))
    expect(screen.getByTestId('tactical-menu-cartes')).toHaveTextContent('Écluse')
    expect(pleinCadre()).toBe(true)
    expect(screen.queryByRole('listbox', { name: t.mapsTitle })).toBeNull()
  })

  it('au clavier : la flèche du bas ouvre, les flèches parcourent en boucle, Fin et Début sautent, Entrée choisit', () => {
    renderWithProviders(<Banc />)
    entrer()
    fireEvent.keyDown(nom(), { key: 'ArrowDown' })
    const liste = screen.getByRole('listbox', { name: t.mapsTitle })
    const options = within(liste).getAllByRole('option')
    fireEvent.keyDown(liste, { key: 'ArrowDown' })
    expect(options[1]).toHaveFocus()
    fireEvent.keyDown(liste, { key: 'End' })
    expect(options[2]).toHaveFocus()
    fireEvent.keyDown(liste, { key: 'ArrowDown' })
    expect(options[0]).toHaveFocus()
    fireEvent.keyDown(liste, { key: 'ArrowUp' })
    expect(options[2]).toHaveFocus()
    fireEvent.keyDown(liste, { key: 'Home' })
    expect(options[0]).toHaveFocus()
    fireEvent.click(options[2])
    expect(screen.getByTestId('tactical-menu-cartes')).toHaveTextContent('Béhémoth')
  })

  it('Échap ferme la liste d’abord (une couche), le focus revient au nom ; la frappe suivante quitte le plein cadre', () => {
    renderWithProviders(<Banc />)
    entrer()
    fireEvent.click(nom())
    echap()
    expect(screen.queryByRole('listbox', { name: t.mapsTitle })).toBeNull()
    expect(pleinCadre()).toBe(true)
    expect(nom()).toHaveFocus()
    echap()
    expect(pleinCadre()).toBe(false)
  })

  it('un clic hors de la liste la ferme', () => {
    renderWithProviders(<Banc />)
    entrer()
    fireEvent.click(nom())
    fireEvent.mouseDown(document.body)
    expect(screen.queryByRole('listbox', { name: t.mapsTitle })).toBeNull()
    expect(pleinCadre()).toBe(true)
  })
})

describe('le focus suit le cadre', () => {
  it('à l’entrée il va au bouton « Quitter le plein cadre » ; à la sortie par le bouton, il revient au bouton « Plein cadre »', () => {
    renderWithProviders(<Banc />)
    entrer()
    expect(screen.getByRole('button', { name: new RegExp(t.frame.exit) })).toHaveFocus()
    fireEvent.click(screen.getByRole('button', { name: new RegExp(t.frame.exit) }))
    expect(screen.getByRole('button', { name: t.frame.enter })).toHaveFocus()
  })

  it('à la sortie par Échap, le focus revient aussi au bouton « Plein cadre »', () => {
    renderWithProviders(<Banc />)
    entrer()
    echap()
    expect(pleinCadre()).toBe(false)
    expect(screen.getByRole('button', { name: t.frame.enter })).toHaveFocus()
  })

  it('le focus n’est pas pris au chargement de la page', () => {
    renderWithProviders(<Banc />)
    expect(screen.getByRole('button', { name: t.frame.enter })).not.toHaveFocus()
  })

  it('changer de lecture au plein cadre ne déplace pas le focus vers un bouton du cadre', () => {
    renderWithProviders(<Banc />)
    entrer()
    fireEvent.change(ouvrirLePanneau().getByRole('combobox', { name: t.pillReading }), { target: { value: 'reapparitions_adverses' } })
    expect(screen.getByRole('button', { name: new RegExp(t.frame.exit) })).not.toHaveFocus()
  })
})

describe('le verrou de défilement', () => {
  /** Monte la vue DANS un `main` : c'est lui, dans l'application, qui défile. */
  function monterDansUnMain(main: HTMLElement) {
    document.body.appendChild(main)
    return renderWithProviders(<Banc />, { container: main.appendChild(document.createElement('div')) })
  }

  it('la page derrière ne défile pas tant que le plein cadre est ouvert, et le verrou est rendu à la sortie', () => {
    const main = document.createElement('main')
    main.style.overflow = 'auto'
    document.body.style.overflow = ''
    const { unmount } = monterDansUnMain(main)
    expect(main.style.overflow).toBe('auto')
    entrer()
    expect(main.style.overflow).toBe('hidden')
    expect(document.body.style.overflow).toBe('hidden')
    fireEvent.click(screen.getByRole('button', { name: new RegExp(t.frame.exit) }))
    expect(main.style.overflow).toBe('auto')
    expect(document.body.style.overflow).toBe('')
    unmount()
    main.remove()
  })

  it('le démontage en plein cadre (changement d’onglet ou de route) ne laisse aucun état global', () => {
    const main = document.createElement('main')
    main.style.overflow = 'scroll'
    document.body.style.overflow = 'visible'
    const { unmount } = monterDansUnMain(main)
    entrer()
    expect(main.style.overflow).toBe('hidden')
    unmount()
    expect(main.style.overflow).toBe('scroll')
    expect(document.body.style.overflow).toBe('visible')
    main.remove()
    document.body.style.overflow = ''
  })
})

describe('ce que porte le plan, et que le bouton de repli ne touche jamais', () => {
  it('la légende, le pavé de zoom, le bouton des réglages et le menu des cartes sont DANS le plan ; le bouton de repli est hors du plan, dans le rail', () => {
    renderWithProviders(<Banc />)
    entrer()
    const plan = corps().firstElementChild as HTMLElement
    const poignee = screen.getByTestId('tactical-colonne-poignee')
    for (const el of [
      screen.getByTestId('tactical-plan-legend'),
      screen.getByRole('group', { name: 'Cadrage de la carte' }),
      screen.getByRole('button', { name: /^Réglages du plan/ }),
      screen.getByTestId('tactical-menu-cartes'),
    ]) {
      expect(plan.contains(el)).toBe(true)
      expect(el.contains(poignee)).toBe(false)
    }
    expect(plan.contains(poignee)).toBe(false)
    expect(screen.getByTestId('tactical-rail').contains(poignee)).toBe(true)
  })
})
