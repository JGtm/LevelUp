/**
 * useFeedFilterMenuKeys — LE CLAVIER du menu des catégories du fil (`ReplayFeedFilterMenu`) : entrée du
 * focus à l'ouverture, navigation aux flèches, touches retenues. Le composant garde l'état
 * d'ouverture, la fermeture (`useDismissable`) et le rendu.
 *
 * Flèche bas ouvre depuis le déclencheur ; à l'ouverture le focus va à la première case ; flèches haut
 * et bas, Début et Fin déplacent le focus (en boucle) ; Tab ferme. Menu ouvert, AUCUNE touche ne
 * traverse vers le clavier du lecteur (`useReplayShortcuts`), sauf Échap, qui remonte jusqu'à la
 * fermeture de la couche. Entrée et Espace cochent la case focalisée (le bouton natif) ; le menu reste ouvert.
 */
import { useEffect, type KeyboardEvent, type RefObject } from 'react'

import { isEscapeKey } from '@/lib/hooks/useDismissable'

export type MenuFocusMove = 'next' | 'prev' | 'first' | 'last'

const ITEM_SELECTOR = '[role="menuitemcheckbox"], [role="menuitem"]'
const FIRST_CASE_SELECTOR = '[role="menuitemcheckbox"]'

const MOVE_OF_KEY: Readonly<Record<string, MenuFocusMove>> = {
  ArrowDown: 'next',
  ArrowUp: 'prev',
  Home: 'first',
  End: 'last',
}

/** L'indice d'entrée qui reçoit le focus : `at` est l'entrée focalisée (-1 : aucune), en boucle. */
export function nextMenuIndex(move: MenuFocusMove, at: number, count: number): number {
  if (move === 'first') return 0
  if (move === 'last') return count - 1
  return move === 'next' ? (at + 1) % count : (at - 1 + count) % count
}

function menuItems(root: HTMLElement | null): HTMLElement[] {
  return Array.from(root?.querySelectorAll<HTMLElement>(ITEM_SELECTOR) ?? [])
}

function moveFocus(root: HTMLElement | null, move: MenuFocusMove): void {
  const items = menuItems(root)
  if (items.length === 0) return
  const at = items.indexOf(document.activeElement as HTMLElement)
  items[nextMenuIndex(move, at, items.length)]?.focus()
}

export interface FeedFilterMenuKeysArgs {
  open: boolean
  setOpen: (open: boolean) => void
  /** La liste du menu : ses entrées (`menuitemradio`) sont lues dans cet élément, où qu'il soit rendu (portail compris). */
  menuRef: RefObject<HTMLElement | null>
  /** Le bouton qui ouvre le menu : Tab lui rend le focus avant de fermer, pour que la tabulation reparte de lui. */
  triggerRef: RefObject<HTMLElement | null>
}

export interface FeedFilterMenuKeys {
  onMenuKeyDown: (e: KeyboardEvent<HTMLElement>) => void
  onTriggerKeyDown: (e: KeyboardEvent<HTMLElement>) => void
}

export function useFeedFilterMenuKeys({ open, setOpen, menuRef, triggerRef }: FeedFilterMenuKeysArgs): FeedFilterMenuKeys {
  // À l'ouverture, le focus va à la première case : le clavier part de la liste des catégories.
  useEffect(() => {
    if (!open) return
    const first = menuRef.current?.querySelector<HTMLElement>(FIRST_CASE_SELECTOR)
    ;(first ?? menuItems(menuRef.current)[0])?.focus()
  }, [open, menuRef])

  function onMenuKeyDown(e: KeyboardEvent<HTMLElement>) {
    const move = MOVE_OF_KEY[e.key]
    if (move) {
      e.preventDefault()
      moveFocus(menuRef.current, move)
    } else if (e.key === 'Tab') {
      // La liste est rendue hors du fil : sans ce retour, la tabulation repartirait de la fin du document.
      triggerRef.current?.focus()
      setOpen(false)
    } else if (!isEscapeKey(e)) {
      // MENU OUVERT, LE CLAVIER EST AU MENU : Espace choisit l'entrée, et aucune autre touche
      // (flèches gauche et droite, J, L, F, M, R...) ne doit atteindre le clavier du lecteur.
      e.stopPropagation()
    }
  }

  function onTriggerKeyDown(e: KeyboardEvent<HTMLElement>) {
    if (e.key === 'ArrowDown' && !open) {
      e.preventDefault()
      setOpen(true)
    } else if (open || e.key === ' ') {
      // Menu ouvert (focus resté sur le déclencheur) : rien ne traverse vers le clavier du lecteur.
      // Menu fermé, seul Espace est retenu (il active le bouton).
      e.stopPropagation()
    }
  }

  return { onMenuKeyDown, onTriggerKeyDown }
}
