/**
 * useStickyTopBelowFilters — le décalage `top` d'un bloc collant posé SOUS le bandeau des filtres, lui-même
 * collant dans le même conteneur de défilement (`main`).
 *
 * Deux collants se chevauchent à `top: 0` : le bloc de la page disparaîtrait derrière le bandeau au
 * défilement. Le hook mesure la hauteur réelle du bandeau (elle varie : rail période et session, pastilles
 * qui passent à la ligne) et la suit par un `ResizeObserver`. Le bandeau est :
 *   - par défaut, le frère PRÉCÉDENT de la racine de la page, repéré par son rôle `navigation` (le
 *     `SoloFiltersBar` des pages Stats) ; un frère d'un autre rôle (l'en-tête de page) est ignoré ;
 *   - avec `barSelector`, le premier élément qui correspond dans le parent de la racine (la barre de
 *     filtres de l'Escouade, qui n'est pas frère immédiat de son contenu).
 *
 * Sous la ligne d'onglets collante de l'en-tête de page (`belowTabsRow`, défaut), le décalage ajoute sa
 * hauteur ; une section qui pose elle-même sa barre de filtres sous un en-tête sans ligne d'onglets
 * collante (l'Escouade) le coupe.
 *
 * La racine peut n'exister qu'après un chargement : la mesure se refait à chaque rendu, et ne rebranche
 * l'observateur que si le bandeau a changé.
 */
import { useCallback, useEffect, useRef, useState, type RefObject } from 'react'
import { PAGE_HEADER_TABS_HEIGHT_REM } from '@/components/foundations/pageHeaderLogic'

export interface StickyTopOptions {
  /** Sélecteur CSS du bandeau, cherché dans le parent de la racine, à la place du frère précédent. */
  barSelector?: string
  /** Ajoute la hauteur de la ligne d'onglets collante de l'en-tête de page (vrai par défaut). */
  belowTabsRow?: boolean
}

/** La valeur CSS de `top` pour un bandeau de `barHeight` pixels. Pure. */
export function stickyTopValue(barHeight: number, belowTabsRow = true): string {
  return belowTabsRow ? `calc(${PAGE_HEADER_TABS_HEIGHT_REM}rem + ${barHeight}px)` : `${barHeight}px`
}

function findFilterBar(root: HTMLElement | null, barSelector: string | undefined): HTMLElement | null {
  if (!root) return null
  if (barSelector) return root.parentElement?.querySelector<HTMLElement>(barSelector) ?? null
  const previous = root.previousElementSibling as HTMLElement | null
  return previous?.getAttribute('role') === 'navigation' ? previous : null
}

export function useStickyTopBelowFilters(
  rootRef: RefObject<HTMLElement | null>,
  { barSelector, belowTabsRow = true }: StickyTopOptions = {},
): string {
  const [barHeight, setBarHeight] = useState(0)
  const watched = useRef<{ bar: HTMLElement; observer: ResizeObserver } | null>(null)

  // Rebranche l'observateur quand le bandeau a changé (la racine peut n'exister qu'après un chargement).
  const follow = useCallback(() => {
    const bar = findFilterBar(rootRef.current, barSelector)
    if (bar === (watched.current?.bar ?? null)) return
    watched.current?.observer.disconnect()
    watched.current = null
    const update = () => setBarHeight(bar?.offsetHeight ?? 0)
    update()
    if (!bar || typeof ResizeObserver === 'undefined') return
    const observer = new ResizeObserver(update)
    observer.observe(bar)
    watched.current = { bar, observer }
  }, [rootRef, barSelector])

  // Sans liste de dépendances : la racine posée par un rendu ultérieur doit être vue.
  useEffect(() => {
    follow()
  })

  useEffect(
    () => () => {
      watched.current?.observer.disconnect()
      watched.current = null
    },
    [],
  )

  return stickyTopValue(barHeight, belowTabsRow)
}
