/**
 * fiche.vides.test.tsx — UNE SECTION SANS DONNÉE S'ÉCRIT QUAND MÊME : son titre, puis un texte court dans un cadre à
 * bord pointillé, dans chaque langue. Aucun zéro n'est inventé : une ligne dont la mesure manque reste absente.
 */
import { cleanup, render, screen, within } from '@testing-library/react'
import type { ReactElement } from 'react'
import { afterEach, describe, expect, it } from 'vitest'

import { REPLAY_TEXT, type ReplayLocale } from '../../i18n/i18n'
import { FicheDepuisDebut } from './FicheDepuisDebut'
import { FicheEliminations } from './FicheEliminations'
import { FicheEquipement } from './FicheEquipement'
import { FicheGestes, FicheTotaux } from './FicheGroupes'
import { FicheGrenades, FicheRamassages } from './FicheLancers'
import { FicheMedailles } from './FicheMedailles'
import { FicheTirs } from './FicheTirs'

afterEach(cleanup)

const LOCALES: readonly ReplayLocale[] = ['fr', 'en']

/** Le cadre pointillé de la section nommée : le seul élément de texte, hors titre. */
function cadre(titre: string): HTMLElement {
  const cadres = [...screen.getByRole('region', { name: titre }).querySelectorAll('p')]
  expect(cadres).toHaveLength(1)
  return cadres[0]
}

describe('fiche — une section sans donnée garde son titre et un cadre pointillé', () => {
  it.each(LOCALES)('%s : neuf sections, chacune avec son texte', (locale) => {
    const t = REPLAY_TEXT[locale].playerInstant
    const cas: [string, string, ReactElement][] = [
      [t.sinceStart, t.empty.since, <FicheDepuisDebut since={null} locale={locale} />],
      [t.killsByWeapon, t.empty.eliminations, <FicheEliminations kills={null} locale={locale} />],
      [t.shotsAndDamage, t.empty.shots, <FicheTirs shots={null} locale={locale} />],
      [t.grenadesThrown, t.empty.grenades, <FicheGrenades throws={[]} locale={locale} />],
      [t.pickups, t.empty.pickups, <FicheRamassages pickups={null} locale={locale} />],
      [t.equipment, t.empty.equipment, <FicheEquipement families={[]} locale={locale} />],
      [t.medals, t.empty.medals, <FicheMedailles medals={[]} locale={locale} />],
      [t.matchTotals, t.empty.totals, <FicheTotaux totals={null} locale={locale} />],
      [t.gestures, t.empty.gestures, <FicheGestes gestures={null} clock="3:51" locale={locale} />],
    ]
    for (const [titre, texte, element] of cas) {
      const { unmount } = render(element)
      const bloc = cadre(titre)
      expect(bloc.textContent).toBe(texte)
      expect(texte.length).toBeGreaterThan(0)
      expect(bloc.className).toContain('border-dashed')
      expect(within(screen.getByRole('region', { name: titre })).queryByRole('table')).toBeNull()
      unmount()
    }
  })

  it('les textes de chaque langue diffèrent et ne parlent jamais de mesure manquante', () => {
    const fr = Object.values(REPLAY_TEXT.fr.playerInstant.empty)
    const en = Object.values(REPLAY_TEXT.en.playerInstant.empty)
    expect(fr.some((texte, i) => texte === en[i])).toBe(false)
    expect([...fr, ...en].join(' ')).not.toMatch(/non mesur|not measured|unmeasured/i)
  })
})
