/**
 * Tests — les deux décisions pures de la barre de lecture d'une ligne : sur combien de lignes elle se range (seuil
 * et marge de bascule), et sous quelle forme elle se montre (surimpression, lecture, survol, focus, geste).
 */
import { describe, expect, it } from 'vitest'

import { COTES_BARRE_COMPACTE as C } from './cotesBarreCompacte'
import type { ReplayFrame } from './replayFrame'
import { MARGE_BASCULE_PX } from './rowLayout'
import {
  barForm,
  barLines,
  barPlacement,
  barReservePx,
  overlaysTransportBar,
  requiredWidthOneLine,
  type BarFormInput,
} from './transportBarLogic'

/** Quatorze groupes de 40 px : de quoi poser un seuil lisible. */
const GROUPS = Array.from({ length: 14 }, () => 40)
const REQUIRED = requiredWidthOneLine(GROUPS)

describe('requiredWidthOneLine — la frise garde sa largeur minimale', () => {
  it('somme les groupes, un écart par élément, les deux marges, et la frise à son minimum avec ses marges', () => {
    expect(REQUIRED).toBe(
      14 * 40 + 14 * C.ecartPx + 2 * C.margeXPx + C.friseLargeurMinPx + 2 * C.friseMargePx,
    )
  })

  it('sans aucun groupe, il reste la frise et les marges de la barre', () => {
    expect(requiredWidthOneLine([])).toBe(2 * C.margeXPx + C.friseLargeurMinPx + 2 * C.friseMargePx)
  })
})

describe('barLines — une ligne tant que la frise tient, sinon deux', () => {
  it('juste à la largeur requise : une ligne', () => {
    expect(barLines({ availableWidth: REQUIRED, groupWidths: GROUPS }, null)).toBe(1)
  })

  it('un pixel sous la largeur requise : deux lignes', () => {
    expect(barLines({ availableWidth: REQUIRED - 1, groupWidths: GROUPS }, null)).toBe(2)
  })

  it('une ligne mémorisée la quitte dès que la largeur requise manque : aucune marge de ce côté', () => {
    expect(barLines({ availableWidth: REQUIRED - 1, groupWidths: GROUPS }, 1)).toBe(2)
    expect(barLines({ availableWidth: REQUIRED, groupWidths: GROUPS }, 1)).toBe(1)
  })

  it('deux lignes mémorisées ne reviennent à une ligne qu\'avec la marge de bascule en plus', () => {
    expect(barLines({ availableWidth: REQUIRED, groupWidths: GROUPS }, 2)).toBe(2)
    expect(barLines({ availableWidth: REQUIRED + MARGE_BASCULE_PX - 1, groupWidths: GROUPS }, 2)).toBe(2)
    expect(barLines({ availableWidth: REQUIRED + MARGE_BASCULE_PX, groupWidths: GROUPS }, 2)).toBe(1)
  })

  it('une largeur qui oscille autour du seuil ne fait pas battre la barre', () => {
    let lines = barLines({ availableWidth: REQUIRED - 1, groupWidths: GROUPS }, null)
    for (const delta of [0, 5, -1, 10, -3, 20, 0]) {
      lines = barLines({ availableWidth: REQUIRED + delta, groupWidths: GROUPS }, lines)
      expect(lines).toBe(2)
    }
  })

  it('une largeur très étroite : deux lignes, avec ou sans mémoire', () => {
    expect(barLines({ availableWidth: 120, groupWidths: GROUPS }, null)).toBe(2)
    expect(barLines({ availableWidth: 120, groupWidths: GROUPS }, 1)).toBe(2)
    expect(barLines({ availableWidth: 120, groupWidths: GROUPS }, 2)).toBe(2)
  })

  it('une largeur ou des groupes pas encore mesurés : une ligne', () => {
    expect(barLines({ availableWidth: 0, groupWidths: GROUPS }, null)).toBe(1)
    expect(barLines({ availableWidth: 0, groupWidths: GROUPS }, 2)).toBe(1)
    expect(barLines({ availableWidth: 900, groupWidths: [] }, null)).toBe(1)
  })

  it('un groupe de plus relève le seuil', () => {
    const plusUn = [...GROUPS, 118]
    expect(requiredWidthOneLine(plusUn)).toBeGreaterThan(REQUIRED)
    expect(barLines({ availableWidth: REQUIRED, groupWidths: plusUn }, null)).toBe(2)
  })
})

const FRAMES: readonly ReplayFrame[] = ['standard', 'cinema']

function input(over: Partial<BarFormInput> = {}): BarFormInput {
  return { frame: 'cinema', playing: true, hovered: false, focused: false, recentGesture: false, ...over }
}

describe('overlaysTransportBar — la barre est posée sur le plan au Cinéma seulement', () => {
  it.each(FRAMES)('%s', (frame) => {
    expect(overlaysTransportBar(frame)).toBe(frame === 'cinema')
  })
})

describe('barForm — fine seulement en lecture, au repos, au Cinéma', () => {
  it('lecture, ni survol, ni focus, ni geste : fine', () => {
    expect(barForm(input())).toBe('fine')
  })

  it('pause : pleine', () => {
    expect(barForm(input({ playing: false }))).toBe('pleine')
  })

  it('survol : pleine', () => {
    expect(barForm(input({ hovered: true }))).toBe('pleine')
  })

  it('focus du clavier dans la barre : pleine, un élément focalisé n\'est jamais dans la forme réduite', () => {
    expect(barForm(input({ focused: true }))).toBe('pleine')
  })

  it('touche récente (ou survol tout juste quitté) : pleine', () => {
    expect(barForm(input({ recentGesture: true }))).toBe('pleine')
  })

  it('le Standard : toujours pleine, la barre y est fixe', () => {
    expect(barForm(input({ frame: 'standard' }))).toBe('pleine')
  })
})

describe('barPlacement — où la barre se pose par rapport au bloc du plan', () => {
  it('la barre complète du Standard est dans le bloc', () => {
    expect(barPlacement('standard')).toBe('in-block')
  })

  it('le Cinéma pose sa barre sur le plan, sans réglage', () => {
    expect(barPlacement('cinema')).toBe('overlay')
  })

  it('la surimpression est exactement la place « overlay »', () => {
    for (const frame of FRAMES) expect(overlaysTransportBar(frame)).toBe(barPlacement(frame) === 'overlay')
  })
})

describe('barReservePx — la hauteur du plan que la barre posée dessus peut cacher', () => {
  it('dans le bloc (Standard), la barre est sous le plan : rien n est réservé', () => {
    expect(barReservePx('in-block', 1, 56)).toBe(0)
    expect(barReservePx('in-block', 2, 76)).toBe(0)
  })

  it('en surimpression sur une ligne : la barre pleine et le liseré d un pixel du cadre', () => {
    expect(barReservePx('overlay', 1, 0)).toBe(C.barreHauteurPx + 1)
  })

  it('en surimpression sur deux lignes : la hauteur mesurée de la rangée, plus le liseré', () => {
    expect(barReservePx('overlay', 2, 76)).toBe(77)
  })

  it('sur deux lignes sans mesure encore (0), elle ne réserve jamais moins que la barre d une ligne', () => {
    expect(barReservePx('overlay', 2, 0)).toBe(C.barreHauteurPx + 1)
  })

  it('ne dépend pas de la forme (fine ou pleine) : la place est celle de la forme pleine, sans saut au survol', () => {
    expect(barReservePx('overlay', 1, 40)).toBe(barReservePx('overlay', 1, 56))
  })
})
