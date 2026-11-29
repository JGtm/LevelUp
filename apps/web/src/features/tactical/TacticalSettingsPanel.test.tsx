/**
 * TacticalSettingsPanel — le panneau des réglages du plan monté dans la vue d'analyse : l'orientation partagée avec le rejeu, les
 * calques sous leur maître à trois états, la raison d'un réglage grisé, la remise à zéro après confirmation.
 *
 * `useTacticalRaster` est MOQUÉ (la lecture n'est pas l'objet) ; l'état des réglages est celui de la vue, la vraie.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, screen, within } from '@testing-library/react'

import type { TacticalRaster } from '@/lib/api/types'
import { renderWithProviders } from '@/test/render-utils'

import type { CarteEffective } from './cockpit.logic'
import { getTacticalText } from './i18n'
import { groupe, ouvrirLePanneau } from './test/panneau'
import { TacticalAnalysisView } from './TacticalAnalysisView'
import { CADRE_STANDARD } from './test/cadre'

const useTacticalRaster = vi.fn()
vi.mock('./queries', async (importOriginal) => {
  const actual = await importOriginal<typeof import('./queries')>()
  return {
    ...actual,
    useTacticalRaster: (...args: unknown[]) => useTacticalRaster(...args),
    useTacticalCellule: () => ({ data: undefined, isPending: true }),
    // Ouvrir le panneau précharge les autres lectures : aucune requête n'est l'objet de ces tests.
    usePrechargementDesLectures: () => () => {},
  }
})
vi.mock('@/lib/api/client', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@/lib/api/client')>()
  return { ...actual, api: { ...actual.api, getBlob: () => Promise.reject(new Error('aucun fond dans ces tests')) } }
})
vi.mock('@tanstack/react-router', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@tanstack/react-router')>()
  return { ...actual, Link: ({ children }: { children?: React.ReactNode }) => <a href="/rejeu">{children}</a> }
})

const t = getTacticalText('fr')
const LUE: CarteEffective = { mapId: 'streets', origine: 'url' }

const RASTER: TacticalRaster = {
  map_id: 'streets',
  question: 'morts',
  qui: 'moi',
  bornes: { min_x: 0, max_x: 100, min_y: 0, max_y: 50, valide: true },
  pas_m: 10,
  echelle: { p50: 1, p95: 5, borne: 5, n_cellules: 2, symetrique: false },
  cellules: [
    { col: 2, lig: 1, valeur: 3, brut: 3, matchs: 4, matchs_victoire: 2, matchs_defaite: 2, centre_x: 25, centre_y: 15 },
    { col: 5, lig: 2, valeur: 5, brut: 5, matchs: 6, matchs_victoire: 3, matchs_defaite: 3, centre_x: 55, centre_y: 25 },
  ],
  grappes: [],
  matchs_filtres: 50,
  matchs_retenus: 45,
  matchs_victoire: 20,
  matchs_defaite: 25,
  matchs_en_attente: 0,
  points_ignores: 0,
}

function monter() {
  useTacticalRaster.mockReturnValue({ data: RASTER, isPending: false, isError: false })
  return renderWithProviders(
    <TacticalAnalysisView cadre={CADRE_STANDARD} cartes={[]} onCarte={() => {}} playerSlug="JGtm" carte={LUE} mapName="Ruelles" locale="fr" t={t} matchIds={['m1']} coequipiers={[]} />,
  )
}

beforeEach(() => window.localStorage.clear())
afterEach(() => vi.clearAllMocks())

describe('l’orientation, depuis la page', () => {
  it('Auto, 0°, 90°, 180°, 270° : la MÊME préférence par carte que le rejeu, écrite et effacée', () => {
    monter()
    const orientation = groupe(t.settings.labels.orient)
    expect(orientation.getAllByRole('radio').map((b) => b.textContent)).toEqual(['Auto', '0°', '90°', '180°', '270°'])
    expect(orientation.getByRole('radio', { name: 'Auto' })).toHaveAttribute('aria-checked', 'true')
    fireEvent.click(orientation.getByRole('radio', { name: '180°' }))
    expect(window.localStorage.getItem('replay-orientation.streets')).toBe('2')
    expect(orientation.getByRole('radio', { name: '180°' })).toHaveAttribute('aria-checked', 'true')
    fireEvent.click(orientation.getByRole('radio', { name: 'Auto' }))
    expect(window.localStorage.getItem('replay-orientation.streets')).toBeNull()
  })

  it('une orientation déjà retenue au rejeu est reprise', () => {
    window.localStorage.setItem('replay-orientation.streets', '3')
    monter()
    expect(groupe(t.settings.labels.orient).getByRole('radio', { name: '270°' })).toHaveAttribute('aria-checked', 'true')
  })
})

describe('les calques et leur maître', () => {
  it('trois calques disponibles sous un maître à trois états ; les zones nommées, sans zone sur la carte, sont grisées et ne comptent pas', () => {
    monter()
    const calques = within(ouvrirLePanneau().getByRole('region', { name: 'Calques' }))
    const maitre = calques.getByRole('switch', { name: t.settings.master('Calques') })
    expect(calques.getByText(t.settings.count(3, 3))).toBeInTheDocument()
    expect(maitre).toHaveAttribute('aria-checked', 'true')
    expect(calques.getByRole('switch', { name: t.pillZones })).toBeDisabled()
    fireEvent.click(calques.getByRole('switch', { name: t.settings.labels.heat }))
    expect(maitre).toHaveAttribute('aria-checked', 'mixed')
    fireEvent.click(maitre)
    expect(maitre).toHaveAttribute('aria-checked', 'true')
    fireEvent.click(maitre)
    expect(maitre).toHaveAttribute('aria-checked', 'false')
    expect(calques.getByRole('switch', { name: t.settings.labels.killers })).toHaveAttribute('aria-checked', 'false')
  })

  it('un calque éteint disparaît du plan : sans chaleur, la légende de la rampe n’est plus chiffrée', () => {
    monter()
    expect(screen.getByTestId('tactical-plan-legend').querySelector('[role="img"]')).not.toBeNull()
    fireEvent.click(ouvrirLePanneau().getByRole('switch', { name: t.settings.labels.heat }))
    expect(screen.getByTestId('tactical-plan-legend').querySelector('[role="img"]')).toBeNull()
  })
})

describe('un réglage sans objet reste à sa place', () => {
  it('la zone tenue, hors de la lecture des réapparitions : grisée, avec UNE phrase', () => {
    monter()
    const ligne = ouvrirLePanneau().getByLabelText(t.reappPillHeld).closest('[data-setting]') as HTMLElement
    expect(ligne).toHaveAttribute('aria-disabled', 'true')
    expect([t.settings.reasons.noZones, t.settings.reasons.needsReappReading]).toContain(ligne.getAttribute('title'))
  })

  it('« Tueurs et victimes » sans zone choisie sur le plan : grisé, avec sa raison', () => {
    useTacticalRaster.mockReturnValue({ data: { ...RASTER, cellules: [] }, isPending: false, isError: false })
    renderWithProviders(
      <TacticalAnalysisView cadre={CADRE_STANDARD} cartes={[]} onCarte={() => {}} playerSlug="JGtm" carte={LUE} mapName="Ruelles" locale="fr" t={t} matchIds={['m1']} coequipiers={[]} />,
    )
    const ligne = ouvrirLePanneau().getByRole('switch', { name: t.settings.labels.killers }).closest('[data-setting]')
    expect(ligne).toHaveAttribute('aria-disabled', 'true')
    expect(ligne).toHaveAttribute('title', t.settings.reasons.noZoneChosen)
  })
})

describe('« Réinitialiser »', () => {
  function reglerPuisReinitialiser() {
    fireEvent.change(ouvrirLePanneau().getByRole('combobox', { name: t.pillReading }), { target: { value: 'kills' } })
    fireEvent.click(ouvrirLePanneau().getByRole('switch', { name: t.settings.labels.heat }))
    // Une confirmation d'abord : annuler ne change rien.
    fireEvent.click(ouvrirLePanneau().getByRole('button', { name: t.settings.footer.reset }))
    fireEvent.click(ouvrirLePanneau().getByRole('button', { name: t.settings.footer.cancel }))
    expect((ouvrirLePanneau().getByRole('combobox', { name: t.pillReading }) as HTMLSelectElement).value).toBe('kills')
    fireEvent.click(ouvrirLePanneau().getByRole('button', { name: t.settings.footer.reset }))
    fireEvent.click(ouvrirLePanneau().getByRole('button', { name: t.settings.footer.resetConfirm }))
  }

  it('remet la lecture et les calques à leur état d’origine, après confirmation', () => {
    monter()
    fireEvent.change(ouvrirLePanneau().getByRole('combobox', { name: t.pillReading }), { target: { value: 'kills' } })
    fireEvent.click(ouvrirLePanneau().getByRole('switch', { name: t.settings.labels.heat }))
    expect(screen.getByRole('button', { name: `${t.settings.button} (${t.settings.buttonDiffers})` })).toBeInTheDocument()
    reglerPuisReinitialiser()
    expect((ouvrirLePanneau().getByRole('combobox', { name: t.pillReading }) as HTMLSelectElement).value).toBe('morts')
    expect(ouvrirLePanneau().getByRole('switch', { name: t.settings.labels.heat })).toHaveAttribute('aria-checked', 'true')
    expect(screen.getByRole('button', { name: t.settings.button })).toBeInTheDocument()
    expect(ouvrirLePanneau().getByText(t.settings.statusReset)).toBeInTheDocument()
  })

  it('ne touche PAS aux réglages partagés avec le rejeu et « Occupation du terrain » : ni le fond, ni l’orientation de la carte', () => {
    window.localStorage.setItem('replay-orientation.streets', '1')
    window.localStorage.setItem('replay-background-style', 'rendu')
    const avant = Object.entries(window.localStorage as unknown as Record<string, string>).sort(([a], [b]) => a.localeCompare(b))
    monter()
    reglerPuisReinitialiser()
    const apres = Object.entries(window.localStorage as unknown as Record<string, string>).sort(([a], [b]) => a.localeCompare(b))
    expect(apres).toEqual(avant)
    expect(window.localStorage.getItem('replay-orientation.streets')).toBe('1')
    expect(window.localStorage.getItem('replay-background-style')).toBe('rendu')
    expect(groupe(t.settings.labels.orient).getByRole('radio', { name: '90°' })).toHaveAttribute('aria-checked', 'true')
  })

  it('le point « différent de l’origine » ignore ces réglages : un fond ou une orientation retenus ne l’allument pas', () => {
    window.localStorage.setItem('replay-orientation.streets', '1')
    window.localStorage.setItem('replay-background-style', 'rendu')
    monter()
    expect(screen.getByRole('button', { name: t.settings.button })).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: new RegExp(t.settings.buttonDiffers) })).toBeNull()
  })

  it('un réglage du plan, lui, allume le point : un calque éteint', () => {
    monter()
    expect(screen.queryByRole('button', { name: new RegExp(t.settings.buttonDiffers) })).toBeNull()
    fireEvent.click(ouvrirLePanneau().getByRole('switch', { name: t.settings.labels.mates }))
    expect(screen.getByRole('button', { name: new RegExp(t.settings.buttonDiffers) })).toBeInTheDocument()
  })
})
