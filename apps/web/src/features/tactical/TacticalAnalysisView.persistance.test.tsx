/**
 * TacticalAnalysisView — ce que changer de lecture ne perd pas. « Réapparitions adverses » REMPLACE la carte du plan : le panneau des
 * réglages reste ouvert, la coupe par étage et le zoom du plan sont retrouvés au retour, et le focus reste dans le panneau.
 *
 * Les lectures sont MOQUÉES. Le relief l'est aussi, à la frontière de `useTacticalRelief` : la coupe qu'il reçoit (tenue par la vue) est
 * celle qu'il rend, c'est ce qui se vérifie ici ; le calcul du relief a ses propres tests.
 */
import { fireEvent, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import type { TacticalRaster } from '@/lib/api/types'
import { useAppShellStore } from '@/stores/appShellStore'
import { renderWithProviders } from '@/test/render-utils'

import { getTacticalText } from './i18n'
import { groupe, ouvrirLePanneau } from './test/panneau'
import { TacticalAnalysisView } from './TacticalAnalysisView'
import { CADRE_STANDARD } from './test/cadre'

vi.mock('@/lib/api/client', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@/lib/api/client')>()
  return { ...actual, api: { ...actual.api, getBlob: () => Promise.reject(new Error('pas de fond')) } }
})
const useTacticalRaster = vi.fn()
vi.mock('./queries', async (importOriginal) => {
  const actual = await importOriginal<typeof import('./queries')>()
  return {
    ...actual,
    useTacticalRaster: (...a: unknown[]) => useTacticalRaster(...a),
    useTacticalCellule: () => ({ data: undefined, isPending: true }),
    usePrechargementDesLectures: () => () => {},
  }
})
vi.mock('./queriesReapparitions', () => ({
  useReapparitionsAdverses: () => ({ data: undefined, isPending: true, isError: false }),
  usePlanDuRognage: () => ({ href: null, decide: true }),
}))
/** Ce que le relief moqué dit en plus ou en moins d'une carte complète (une carte sans plan, un relief illisible). */
const relief = vi.hoisted(() => ({ surcharge: {} as Record<string, unknown>, setStyle: vi.fn() }))
vi.mock('./useTacticalRelief', () => ({
  useTacticalRelief: (_joueur: string, _carte: string, _tours: number, cut: number | null, onCut: (z: number | null) => void) => ({
    selected: 'plan',
    options: ['plan', 'rendu'],
    meshPercent: null,
    data: null,
    mesh: null,
    floor: {
      state: { state: 'ready', chips: [{ rank: 0, z: 0 }, { rank: 1, z: 2.2 }], min: 0, max: 4.4 },
      cut,
      selectAll: () => onCut(null),
      selectRank: (z: number) => onCut(z),
      setHeight: (z: number) => onCut(z),
    },
    surface: null,
    reliefShown: false,
    linesLayer: null,
    reliefFailed: false,
    pending: false,
    setStyle: relief.setStyle,
    ...relief.surcharge,
  }),
}))
vi.mock('@tanstack/react-router', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@tanstack/react-router')>()
  return { ...actual, Link: ({ children }: { children?: React.ReactNode }) => <a href="/rejeu">{children}</a> }
})

const t = getTacticalText('fr')
const RASTER: TacticalRaster = {
  map_id: 'streets', question: 'morts', qui: 'moi',
  bornes: { min_x: 0, max_x: 100, min_y: 0, max_y: 50, valide: true },
  pas_m: 10, echelle: { p50: 1, p95: 5, borne: 5, n_cellules: 1, symetrique: false },
  cellules: [{ col: 2, lig: 1, valeur: 14, brut: 14, matchs: 9, matchs_victoire: 5, matchs_defaite: 4, centre_x: 25, centre_y: 15 }],
  grappes: [], matchs_filtres: 50, matchs_retenus: 45, matchs_victoire: 20, matchs_defaite: 25, matchs_en_attente: 0, points_ignores: 0,
}

function monter() {
  return renderWithProviders(
    <TacticalAnalysisView
      cadre={CADRE_STANDARD}
      cartes={[]}
      onCarte={() => {}}
      playerSlug="JGtm"
      carte={{ mapId: 'streets', origine: 'url' }}
      mapName="Ruelles"
      locale="fr"
      t={t}
      matchIds={['m1']}
      coequipiers={[]}
    />,
  )
}

/** Choisit une lecture dans le panneau (déjà ouvert ou non). */
const lire = (valeur: string) => fireEvent.change(ouvrirLePanneau().getByRole('combobox', { name: t.pillReading }), { target: { value: valeur } })
const niveauDuZoom = () => screen.getByRole('group', { name: 'Cadrage de la carte' }).textContent

beforeEach(() => {
  window.localStorage.setItem('replay-orientation.streets', '0')
  useAppShellStore.setState({
    locale: 'fr', userTimezone: 'UTC', currentTitleSlug: 'halo_infinite',
    availableTitles: [{ slug: 'halo_infinite', name: 'Halo Infinite', capabilities: ['replay', 'spawn_forecast'] }] as never,
  })
  useTacticalRaster.mockReturnValue({ data: RASTER, isPending: false, isError: false, isPlaceholderData: false })
})
afterEach(() => {
  relief.surcharge = {}
  relief.setStyle.mockClear()
  window.localStorage.clear()
  vi.clearAllMocks()
})

describe('changer de lecture : « Réapparitions adverses » et retour', () => {
  it('le panneau reste ouvert dans les deux sens, et le focus reste dans le panneau', () => {
    monter()
    ouvrirLePanneau()
    lire('reapparitions_adverses')
    expect(screen.getByTestId('tactical-reapp-plan')).toBeInTheDocument()
    expect(screen.queryByRole('dialog', { name: t.settings.panelTitle })).not.toBeNull()
    expect(screen.getByRole('dialog', { name: t.settings.panelTitle }).contains(document.activeElement)).toBe(true)
    lire('kills')
    expect(screen.queryByTestId('tactical-reapp-plan')).toBeNull()
    expect(screen.queryByRole('dialog', { name: t.settings.panelTitle })).not.toBeNull()
    expect(screen.getByRole('dialog', { name: t.settings.panelTitle }).contains(document.activeElement)).toBe(true)
  })

  it('après le changement de lecture, Échap ferme le panneau et le focus revient au bouton de la nouvelle carte', () => {
    monter()
    lire('reapparitions_adverses')
    fireEvent.keyDown(window, { key: 'Escape' })
    expect(screen.queryByRole('dialog')).toBeNull()
    expect(screen.getByRole('button', { name: /^Réglages du plan/ })).toHaveFocus()
  })

  it('l’étage choisi est retrouvé dans les deux lectures', () => {
    monter()
    fireEvent.click(groupe('Étage').getByRole('radio', { name: 'Étage 1' }))
    expect(groupe('Étage').getByRole('radio', { name: 'Étage 1' })).toHaveAttribute('aria-checked', 'true')
    lire('reapparitions_adverses')
    expect(groupe('Étage').getByRole('radio', { name: 'Étage 1' })).toHaveAttribute('aria-checked', 'true')
    expect(screen.getByTestId('tactical-plan-etage-actif')).toHaveTextContent('Étage : Étage 1')
    lire('kills')
    expect(groupe('Étage').getByRole('radio', { name: 'Étage 1' })).toHaveAttribute('aria-checked', 'true')
  })

  it('le zoom du plan est retrouvé au retour', () => {
    monter()
    fireEvent.click(screen.getByRole('button', { name: /^Grossir/ }))
    expect(niveauDuZoom()).toContain('1,5x')
    lire('reapparitions_adverses')
    expect(screen.queryByRole('group', { name: 'Cadrage de la carte' })).toBeNull()
    lire('kills')
    expect(niveauDuZoom()).toContain('1,5x')
  })

  it('sans zoom au départ, le retour ne zoome pas', () => {
    monter()
    lire('reapparitions_adverses')
    lire('kills')
    expect(niveauDuZoom()).toContain('1x')
  })

  it('« Réinitialiser » remet la coupe à « Tout » sans fermer le panneau', () => {
    monter()
    fireEvent.click(groupe('Étage').getByRole('radio', { name: 'Étage 1' }))
    fireEvent.click(ouvrirLePanneau().getByRole('button', { name: t.settings.footer.reset }))
    fireEvent.click(ouvrirLePanneau().getByRole('button', { name: t.settings.footer.resetConfirm }))
    expect(groupe('Étage').getByRole('radio', { name: 'Tout' })).toHaveAttribute('aria-checked', 'true')
  })
})

describe('les raisons des fonds indisponibles', () => {
  it('un relief offert mais illisible dit sa vraie raison, pas « cette carte n’a pas de relief »', () => {
    relief.surcharge = { reliefFailed: true }
    monter()
    const segment = groupe('Fond').getByRole('radio', { name: 'Relief' })
    expect(segment).toHaveAttribute('aria-disabled', 'true')
    expect(segment.title).toBe(t.settings.reasons.reliefFailed)
    expect(segment.title).not.toBe(t.settings.reasons.noRelief)
  })

  it('une carte sans relief du tout garde sa raison', () => {
    monter()
    expect(groupe('Fond').getByRole('radio', { name: 'Relief' }).title).toBe(t.settings.reasons.noRelief)
  })

  it('une carte sans image de plan : « Plan » est grisé avec sa raison, et ne s’écrit pas dans la préférence', () => {
    relief.surcharge = { options: ['rendu', 'relief'], selected: 'rendu' }
    monter()
    const plan = groupe('Fond').getByRole('radio', { name: 'Plan' })
    expect(plan).toHaveAttribute('aria-disabled', 'true')
    expect(plan.title).toBe(t.settings.reasons.noPlan)
    fireEvent.click(plan)
    expect(relief.setStyle).not.toHaveBeenCalled()
  })
})
