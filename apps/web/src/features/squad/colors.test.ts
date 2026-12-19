/**
 * colors.test.ts — helper de couleurs squad partagées.
 */
import { describe, it, expect, vi } from 'vitest'

vi.mock('@/lib/accessibility', () => ({
  getSeriesColors: (n: number, tokens: string[]) =>
    Array.from({ length: n }, (_, i) => `hex(${tokens[i % tokens.length]})`),
  tokenCssVar: (token: string) => `var(--${token})`,
}))

import {
  SQUAD_MAIN_PLAYER_TOKEN,
  SQUAD_TEAMMATE_COLOR_TOKENS,
  getSquadPlayerColors,
  getSquadTeammateInks,
  squadPlayerPalette,
} from './colors'

describe('SQUAD_MAIN_PLAYER_TOKEN / SQUAD_TEAMMATE_COLOR_TOKENS', () => {
  it('expose le token squad-player-1 pour le main', () => {
    expect(SQUAD_MAIN_PLAYER_TOKEN).toBe('squad-player-1')
  })

  it('expose 3 tokens teammates dans l\'ordre attendu (= ordre du combobox)', () => {
    expect(SQUAD_TEAMMATE_COLOR_TOKENS).toEqual(['squad-player-2', 'squad-player-3', 'squad-player-4'])
  })
})

describe('getSquadTeammateInks', () => {
  it("retourne 3 variables CSS par défaut, dans l'ordre des slots", () => {
    expect(getSquadTeammateInks()).toEqual([
      'var(--squad-player-2)',
      'var(--squad-player-3)',
      'var(--squad-player-4)',
    ])
  })

  it('se limite au nombre de slots demandé', () => {
    expect(getSquadTeammateInks(2)).toEqual(['var(--squad-player-2)', 'var(--squad-player-3)'])
  })
})

describe('getSquadPlayerColors', () => {
  it('mappe main → squad-player-1 et teammates dans l\'ordre', () => {
    const map = getSquadPlayerColors('Me', ['F1', 'F2'])
    expect(map.Me).toBe('hex(squad-player-1)')
    expect(map.F1).toBe('hex(squad-player-2)')
    expect(map.F2).toBe('hex(squad-player-3)')
  })

  it('aucun teammate → seul le main', () => {
    expect(getSquadPlayerColors('Me', [])).toEqual({ Me: 'hex(squad-player-1)' })
  })

  it('main vide → ne pose pas de clé vide', () => {
    expect(getSquadPlayerColors('', ['F1'])).toEqual({ F1: 'hex(squad-player-2)' })
  })

  it('cycle si plus de teammates que de tokens (modulo)', () => {
    const map = getSquadPlayerColors('Me', ['F1', 'F2', 'F3', 'F4'])
    expect(map.F4).toBe('hex(squad-player-2)') // wrap-around
  })
})

describe('squadPlayerPalette — ordre de la SÉLECTION, la seule attribution', () => {
  it('attribue main puis coéquipiers dans l’ordre donné, quel que soit l’ordre d’un bloc', () => {
    const p = squadPlayerPalette('JGtm', ['Joueur90001', 'Joueur90002'])
    expect(p.tokenOf('JGtm')).toBe('squad-player-1')
    expect(p.tokenOf('Joueur90001')).toBe('squad-player-2')
    expect(p.tokenOf('Joueur90002')).toBe('squad-player-3')
    expect(p.colorByPlayer).toEqual(getSquadPlayerColors('JGtm', ['Joueur90001', 'Joueur90002']))
  })

  it('clé insensible à la casse (URL en minuscules, backend en casse mixte)', () => {
    const p = squadPlayerPalette('JGtm', ['Joueur90002'])
    expect(p.tokenOf('joueur90002')).toBe('squad-player-2')
    expect(p.inkOf('JGTM')).toBe('var(--squad-player-1)')
  })

  it('hors sélection : aucun jeton, encre neutre', () => {
    const p = squadPlayerPalette('JGtm', ['Joueur90002'])
    expect(p.tokenOf('Inconnu')).toBeNull()
    expect(p.inkOf('Inconnu')).toBe('var(--muted-foreground)')
  })

  it('un coéquipier qui répète le joueur principal ne lui reprend pas sa couleur', () => {
    const p = squadPlayerPalette('JGtm', ['jgtm', 'Kaya'])
    expect(p.tokenOf('JGtm')).toBe('squad-player-1')
    expect(p.tokenOf('Kaya')).toBe('squad-player-3')
  })
})
