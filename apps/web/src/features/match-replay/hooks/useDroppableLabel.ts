/**
 * useDroppableLabel — UN LIBELLÉ SECONDAIRE QUI SE RETIRE QUAND LA PLACE MANQUE, pour que le libellé principal garde la sienne
 * (le camp à côté du nom dans le déclencheur du sélecteur). Le principal et le secondaire sont mesurés avant la peinture : dès que
 * l'un est coupé (`scrollWidth` plus grand que `clientWidth`), le secondaire est retiré de l'arbre, ce qui rend sa place (et son
 * écart) au principal. La décision est rejouée quand la largeur de la rangée qui porte le déclencheur (le parent du bouton qui
 * contient le principal) change (`ResizeObserver`, optionnel : jsdom ne le fournit pas) ou quand `texts` change.
 *
 * Rend, dans l'ordre : la ref du principal, celle du secondaire, et « retiré ». Un tuple : ces refs ne se lisent pas au rendu.
 */
import { useLayoutEffect, useRef, useState, type RefObject } from 'react'

export function useDroppableLabel<P extends HTMLElement, S extends HTMLElement>(
  texts: string,
): readonly [RefObject<P | null>, RefObject<S | null>, boolean] {
  const mainRef = useRef<P>(null)
  const extraRef = useRef<S>(null)
  const [dropped, setDropped] = useState(false)
  const [width, setWidth] = useState(0)

  useLayoutEffect(() => {
    const container = mainRef.current?.parentElement?.parentElement
    if (!container) return
    const read = () => setWidth(container.clientWidth)
    read()
    if (typeof ResizeObserver === 'undefined') return
    const observer = new ResizeObserver(read)
    observer.observe(container)
    return () => observer.disconnect()
  }, [])

  // La place a changé, ou les textes : le secondaire revient (état dérivé, réglé au rendu), la mesure ci-dessous décide de nouveau.
  const situation = `${width}|${texts}`
  const [measured, setMeasured] = useState(situation)
  if (measured !== situation) {
    setMeasured(situation)
    setDropped(false)
  }

  // Une fois par situation, secondaire monté : coupé, lui ou le principal, il se retire.
  useLayoutEffect(() => {
    const main = mainRef.current
    const extra = extraRef.current
    if (!main || !extra) return
    if (main.scrollWidth > main.clientWidth || extra.scrollWidth > extra.clientWidth) setDropped(true)
  }, [measured])

  return [mainRef, extraRef, dropped]
}
