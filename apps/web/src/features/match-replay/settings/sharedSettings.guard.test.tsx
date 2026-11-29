/**
 * sharedSettings.guard.test.tsx — GARDE-RAIL : un préréglage ou une vue enregistrée n'écrit JAMAIS un réglage partagé avec une
 * autre page (la Tactique, « Occupation du terrain »). Appliquer « Combat » ne change pas ce qu'elles montrent.
 *
 * La liste des réglages partagés vit à UN endroit (`SHARED_SETTING_IDS`, `settingsTable.ts`) ; ce test la lit, vérifie que
 * chacun est hors de la couverture des préréglages, hors de l'état « modifié », et qu'aucun geste d'application
 * (quatre préréglages, une vue enregistrée qui en porte les valeurs) ne touche ni leur clé ni leur geste.
 */
import { fireEvent, screen, within } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import { makeReplayRelief } from '../test/reliefFixtures'
import { makeSettingsContext } from '../test/settingsContextFixtures'
import { renderOpenPanel } from './replayViewPanelHarness'
import { defOf, factoryValues, PRESET_COVERED, SHARED_SETTING_IDS, type SettingId } from './settingsTable'
import { changedFrom, PRESET_IDS, presetValues } from './viewPresets'

/** La clé de stockage (ou son préfixe) de chaque réglage partagé : le test exige qu'aucun ne manque. */
const STORAGE_PREFIX: Readonly<Partial<Record<SettingId, string>>> = {
  bg: 'replay-background-style',
  orientation: 'replay-orientation.',
}

const LABEL = { complet: 'Complet', combat: 'Combat', deplacements: 'Déplacements', objectif: 'Objectif' } as const

/** Ouvre le menu des vues du panneau et choisit une ligne (son nom commence par celui de la vue). */
function pickView(label: string) {
  fireEvent.click(screen.getByRole('button', { name: /^Mes vues :/ }))
  fireEvent.click(within(screen.getByRole('group', { name: 'Mes vues' })).getByRole('button', { name: new RegExp('^' + label) }))
}

const shared = () =>
  Object.entries(window.localStorage as unknown as Record<string, string>)
    .filter(([k]) => Object.values(STORAGE_PREFIX).some((p) => k.startsWith(p as string)))
    .sort(([a], [b]) => a.localeCompare(b))

beforeEach(() => window.localStorage.clear())

describe('les réglages partagés avec une autre page', () => {
  it('sont listés à un endroit, et chacun a sa clé dans ce test', () => {
    expect([...SHARED_SETTING_IDS].sort()).toEqual(['bg', 'orientation'])
    for (const id of SHARED_SETTING_IDS) expect(STORAGE_PREFIX[id]).toBeTruthy()
  })

  it('ne sont couverts par aucun préréglage, et la table le dit', () => {
    for (const id of SHARED_SETTING_IDS) {
      expect(defOf(id).preset).toBe(false)
      expect(PRESET_COVERED).not.toContain(id)
      for (const p of PRESET_IDS) expect(presetValues(p)).not.toHaveProperty(id)
    }
    expect(PRESET_COVERED).toHaveLength(37)
  })

  it('ne comptent pas dans l’état « modifié »', () => {
    const values = { ...factoryValues(), bg: 'relief', orientation: '2' }
    expect(changedFrom(presetValues('complet'), values, makeSettingsContext())).toEqual([])
  })
})

describe('appliquer une vue ne touche à aucun réglage partagé', () => {
  function seed() {
    window.localStorage.setItem('replay-background-style', 'rendu')
    window.localStorage.setItem('replay-orientation.carte-a', '2')
  }

  it.each(PRESET_IDS)('le préréglage %s : ni clé partagée écrite, ni geste de l’orientation', (id) => {
    seed()
    const before = shared()
    const setTurns = vi.fn()
    const relief = makeReplayRelief({ options: ['plan', 'rendu', 'relief'], selected: 'rendu' })
    renderOpenPanel({ relief, orientation: { retained: 2, setTurns, available: true } })
    pickView(LABEL[id])
    expect(shared()).toEqual(before)
    expect(setTurns).not.toHaveBeenCalled()
  })

  it('une vue enregistrée, même si son contenu porte des valeurs partagées ou retirées, ne les écrit pas', () => {
    seed()
    const before = shared()
    window.localStorage.setItem(
      'replay-views',
      JSON.stringify([{ id: 'v1', name: 'Ma vue', mode: null, values: { aim: false, bg: 'plan', reliefLines: true, wallPlan: true, orientation: '0' } }]),
    )
    const setTurns = vi.fn()
    const relief = makeReplayRelief({ options: ['plan', 'rendu', 'relief'], selected: 'rendu' })
    renderOpenPanel({ relief, orientation: { retained: 2, setTurns, available: true } })
    pickView('Ma vue')
    expect(screen.getByRole('switch', { name: 'Visée' })).toHaveAttribute('aria-checked', 'false')
    expect(shared()).toEqual(before)
    expect(setTurns).not.toHaveBeenCalled()
  })

  it('« Enregistrer sous un nouveau nom… » ne retient aucun réglage partagé', () => {
    renderOpenPanel()
    fireEvent.click(screen.getByRole('button', { name: /^Mes vues :/ }))
    fireEvent.click(screen.getByRole('button', { name: 'Enregistrer sous un nouveau nom…' }))
    const nom = screen.getByRole('textbox', { name: 'Nom de la vue' })
    fireEvent.change(nom, { target: { value: 'Ma vue' } })
    fireEvent.click(within(nom.closest('form') as HTMLElement).getByRole('button', { name: 'Enregistrer' }))
    const [view] = JSON.parse(window.localStorage.getItem('replay-views') ?? '[]')
    for (const id of SHARED_SETTING_IDS) expect(view.values).not.toHaveProperty(id)
  })
})
