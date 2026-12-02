/**
 * Le sélecteur de composition ne lit AUCUNE couleur de la palette à l'évaluation de son module.
 *
 * LE DÉFAUT QU'IL FERME : le sélecteur résolvait les couleurs de ses coéquipiers (`squad-player-2..4`) en
 * valeurs concrètes dans une constante de module. Tant que seules les pages de l'Escouade l'importaient
 * (chargées après le démarrage), la palette était déjà posée. Depuis que les pages du rejeu et des médias
 * l'importent aussi (temps forts), le module est évalué AVANT `applyPalette()` : trois `console.error`
 * « Token … non résolu » à l'ouverture d'un rejeu.
 *
 * LA SITUATION REPRODUITE : une racine sans aucune variable `--ac-*` (la palette n'est pas encore appliquée), un
 * module importé à neuf. Aucune erreur ne doit sortir, et les pastilles prennent la variable CSS, que le
 * navigateur résout au rendu.
 */
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { render, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { log } from '@/lib/accessibility/_logger'

vi.mock('./useSquadPresets', () => ({
  useSquadPresets: () => ({ presetGroups: [], footer: null, onClose: () => {} }),
}))

let erreurs: ReturnType<typeof vi.spyOn>

beforeEach(() => {
  vi.resetModules()
  log._resetForTests()
  document.documentElement.removeAttribute('style')
  erreurs = vi.spyOn(console, 'error').mockImplementation(() => {})
})

afterEach(() => {
  erreurs.mockRestore()
})

describe('SquadCompositionPicker avant l\'application de la palette', () => {
  it('s\'évalue sans résoudre de jeton : aucune erreur de console', async () => {
    expect(getComputedStyle(document.documentElement).getPropertyValue('--ac-squad-player-2')).toBe('')

    await import('./SquadCompositionPicker')

    expect(erreurs).not.toHaveBeenCalled()
  })

  it('rend les coéquipiers choisis en variables CSS, sans erreur', async () => {
    const { SquadCompositionPicker } = await import('./SquadCompositionPicker')

    render(
      <QueryClientProvider client={new QueryClient()}>
        <SquadCompositionPicker
          playerSlug="Moi"
          locale="fr"
          selected={['Ami1', 'Ami2', 'Ami3']}
          onChange={() => {}}
          options={[]}
          selectedRows={[]}
          currentPlayerXuid="1"
        />
      </QueryClientProvider>,
    )

    const fond = (gamertag: string) => screen.getByTitle(gamertag).style.backgroundColor
    expect(fond('Moi')).toBe('var(--ac-squad-player-1)')
    expect(fond('Ami1')).toBe('var(--ac-squad-player-2)')
    expect(fond('Ami2')).toBe('var(--ac-squad-player-3)')
    expect(fond('Ami3')).toBe('var(--ac-squad-player-4)')
    expect(erreurs).not.toHaveBeenCalled()
  })
})
