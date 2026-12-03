/**
 * Tests — LE BLOC DE LA TOILE (`ReplayCanvasBlock`) selon la place de la barre de lecture : dans le bloc (Standard,
 * sans cadre propre) ou posée sur le plan (cadre arrondi, barre hors du flux, dans le cadre). L'arbre est le même
 * dans les deux cas, et la colonne que mesure la page contient le plan ET la barre.
 */
import { render } from '@testing-library/react'
import { createRef } from 'react'
import { describe, expect, it } from 'vitest'

import { CANVAS_MARGIN_PX } from '../model/canvasMargin'
import type { BarPlacement } from '../model/transportBarLogic'
import { ReplayCanvasBlock } from './ReplayCanvasBlock'

function monter(placement: BarPlacement) {
  const containerRef = createRef<HTMLDivElement>()
  const view = render(
    <ReplayCanvasBlock containerRef={containerRef} placement={placement} transport={<div data-testid="barre" />}>
      <div data-testid="plan" />
    </ReplayCanvasBlock>,
  )
  const bloc = view.container.querySelector<HTMLElement>('[data-replay-plan-block]') as HTMLElement
  const barre = view.getByTestId('barre')
  return { ...view, bloc, containerRef, barre, plan: view.getByTestId('plan'), emplacement: barre.parentElement as HTMLElement }
}

describe('sur le plan (Cinéma)', () => {
  it('le bloc est arrondi ; la barre est hors du flux, collée au bas du cadre, dans son liseré, sans marge ni écart', () => {
    const { bloc, emplacement } = monter('overlay')
    expect(bloc.className).toContain('rounded-lg')
    expect(emplacement.className).toContain('absolute')
    expect(emplacement.className).toContain('bottom-px')
    expect(emplacement.className).toContain('inset-x-px')
    expect(emplacement.style.marginTop).toBe('')
  })

  it("le haut de l'emplacement reste libre : les menus et la fenêtre d'export s'ouvrent au-dessus de la barre sans être rognés", () => {
    const { emplacement } = monter('overlay')
    expect(emplacement.className).not.toContain('overflow-hidden')
    expect(emplacement.className).toContain('[clip-path:inset(-100vh_0_0_0_round_0_0_7px_7px)]')
  })
})

describe('la zone du plan', () => {
  it('ses marges sont celles que la largeur de la toile retranche à la colonne mesurée', () => {
    const { bloc } = monter('overlay')
    const zone = bloc.querySelector<HTMLElement>('[data-replay-plan-zone]') as HTMLElement
    expect(zone.style.padding).toBe(`${CANVAS_MARGIN_PX}px ${CANVAS_MARGIN_PX}px 0px`)
  })
})

describe('dans le bloc (Standard)', () => {
  it('aucun cadre propre : le cadre pose UN bloc autour de la carte et de sa colonne ; la barre est dans le flux', () => {
    const { bloc, emplacement } = monter('in-block')
    expect(bloc.className).not.toContain('rounded')
    expect(bloc.className).not.toContain('border')
    expect(emplacement.className).not.toContain('absolute')
    expect(emplacement.style.marginTop).toBe('')
  })
})

describe("l'arbre est le même d'une place à l'autre", () => {
  it("la colonne mesurée porte toujours le bloc, puis l'emplacement de la barre, qui porte la barre", () => {
    for (const placement of ['in-block', 'overlay'] as const) {
      const { containerRef, bloc, plan, barre, emplacement, unmount } = monter(placement)
      expect([...(containerRef.current as HTMLElement).children]).toEqual([bloc, emplacement])
      expect(bloc.contains(plan)).toBe(true)
      expect(emplacement.contains(barre)).toBe(true)
      expect(emplacement.getAttribute('data-replay-bar-slot')).toBe(placement)
      unmount()
    }
  })
})
