/**
 * useReplayPanelPlacement — LA POSITION DU PANNEAU DES RÉGLAGES, lue dans la page : le cadre (Standard ou Cinéma) que porte
 * la grille du rejeu (`data-replay-grid`, le bloc de la page), la colonne de cette grille (`data-replay-column`), le bloc du
 * plan (`data-replay-plan-block`) qui contient le bouton, et l'emplacement de la barre de lecture
 * (`data-replay-bar-slot`). La règle est dans `panelPlacement` ; ce hook la rejoue à l'ouverture, au redimensionnement, au
 * défilement (en capture : le bouton vit dans un conteneur qui défile) et quand la barre change de taille (forme fine ou
 * pleine : son haut borne la hauteur du panneau).
 *
 * L'ÉTAT DÉMARRE CENTRÉ, JAMAIS NUL : un premier rendu nul ferait naître le panneau après le montage, et le focus qui doit y
 * entrer au montage s'exécuterait sur un panneau absent. Le `useLayoutEffect` corrige la position avant la peinture.
 */
import { useLayoutEffect, useState, type RefObject } from 'react'

import { panelPlacement, type PanelFrame, type PanelPlacement } from './panelPlacement'

const FRAME_ATTR = 'data-replay-grid'
const COLUMN_SELECTOR = '[data-replay-column]'
const BLOCK_SELECTOR = '[data-replay-plan-block]'
const BAR_SELECTOR = '[data-replay-bar-slot]'

/** Le repli : centré dans la fenêtre, pour un premier rendu ou un bouton qui ne se mesure pas. */
function centered(width: number): PanelPlacement {
  const w = typeof window === 'undefined' ? 0 : window.innerWidth
  const h = typeof window === 'undefined' ? 0 : window.innerHeight
  return { left: Math.max((w - width) / 2, 8), top: 8, maxHeight: Math.max(h - 16, 240) }
}

function frameOf(trigger: HTMLElement): { frame: PanelFrame; grid: Element | null; column: Element | null; bar: Element | null } {
  const grid = trigger.closest(`[${FRAME_ATTR}]`)
  const frame = grid?.getAttribute(FRAME_ATTR) === 'standard' ? 'standard' : 'cinema'
  return { frame, grid, column: grid?.querySelector(COLUMN_SELECTOR) ?? null, bar: grid?.querySelector(BAR_SELECTOR) ?? null }
}

export function useReplayPanelPlacement(triggerRef: RefObject<HTMLElement | null> | undefined, width: number): PanelPlacement {
  const [pos, setPos] = useState<PanelPlacement>(() => centered(width))

  useLayoutEffect(() => {
    const watched: { bar: Element | null } = { bar: null }
    function place() {
      const trigger = triggerRef?.current
      if (!trigger) {
        setPos(centered(width))
        return
      }
      const { frame, grid, column, bar } = frameOf(trigger)
      watched.bar = bar
      const next = panelPlacement(
        frame,
        {
          trigger: trigger.getBoundingClientRect(),
          column: column?.getBoundingClientRect() ?? null,
          block: trigger.closest(BLOCK_SELECTOR)?.getBoundingClientRect() ?? null,
          grid: grid?.getBoundingClientRect() ?? null,
          bar: bar?.getBoundingClientRect() ?? null,
        },
        { width: window.innerWidth, height: window.innerHeight },
        width,
      )
      setPos((prev) => (prev.left === next.left && prev.top === next.top && prev.maxHeight === next.maxHeight ? prev : next))
    }
    place()
    const observer = typeof ResizeObserver === 'undefined' ? null : new ResizeObserver(place)
    if (watched.bar) observer?.observe(watched.bar)
    window.addEventListener('resize', place)
    window.addEventListener('scroll', place, true)
    return () => {
      observer?.disconnect()
      window.removeEventListener('resize', place)
      window.removeEventListener('scroll', place, true)
    }
  }, [triggerRef, width])

  return pos
}
