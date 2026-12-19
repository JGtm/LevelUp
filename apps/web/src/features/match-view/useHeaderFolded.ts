/**
 * useHeaderFolded — la carte d'en-tête du match est-elle sortie de l'écran par le haut ? Alors la barre repliée
 * (`MatchHeader.foldedBar.tsx`) s'affiche et les onglets se collent sous elle.
 *
 * Un `IntersectionObserver` observe la carte (aucun écouteur de défilement). Sa racine est le conteneur de
 * défilement de l'application (le `main` de la coquille), pas la fenêtre : la page peut commencer sous d'autres
 * éléments de la coquille. La marge haute de la racine vaut la hauteur de la barre : la carte compte comme sortie
 * dès que son bord bas passe SOUS le haut de la barre, au moment exact où les onglets, qui défilaient à leur
 * place naturelle, se collent contre elle : ils ne sautent pas.
 *
 * Sans `IntersectionObserver` (jsdom, vieux navigateur) : jamais replié, la page garde sa seule carte.
 */
import { useEffect, useState, type RefObject } from 'react'

/** Hauteur de la barre repliée et décalage de collage des onglets, en pixels. */
export const FOLDED_BAR_HEIGHT_PX = 56

/** Le plus proche ancêtre qui défile à la verticale, `null` (la fenêtre) à défaut. */
function scrollParent(element: HTMLElement): HTMLElement | null {
  for (let node = element.parentElement; node; node = node.parentElement) {
    const overflowY = getComputedStyle(node).overflowY
    if (overflowY === 'auto' || overflowY === 'scroll' || overflowY === 'overlay') return node
  }
  return null
}

export function useHeaderFolded(ref: RefObject<HTMLElement | null>): boolean {
  const [folded, setFolded] = useState(false)

  useEffect(() => {
    const element = ref.current
    if (!element || typeof IntersectionObserver === 'undefined') return
    const observer = new IntersectionObserver(
      (entries) => {
        const entry = entries[entries.length - 1]
        if (!entry) return
        // La racine est rétrécie de la hauteur de la barre : `rootBounds.top` est le bas de la barre.
        const barBottom = entry.rootBounds?.top ?? FOLDED_BAR_HEIGHT_PX
        setFolded(!entry.isIntersecting && entry.boundingClientRect.bottom <= barBottom)
      },
      { root: scrollParent(element), rootMargin: `-${FOLDED_BAR_HEIGHT_PX}px 0px 0px 0px`, threshold: 0 },
    )
    observer.observe(element)
    return () => observer.disconnect()
  }, [ref])

  return folded
}
