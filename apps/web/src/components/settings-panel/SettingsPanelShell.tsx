/**
 * SettingsPanelShell — LA COQUILLE D'UN PANNEAU DE RÉGLAGES (le rejeu, le plan de la Tactique) : l'en-tête avec sa croix, le
 * corps qui défile, la ligne d'état et le pied. Elle ne sait rien des réglages : l'appelant en pose les lignes et fournit
 * la position.
 *
 * PANNEAU EN SURIMPRESSION, PAS UNE MODALE. Il se pose SUR la page : la carte ne se retaille pas à l'ouverture et reste visible
 * et utilisable pendant qu'on règle. L'appelant le ferme par Échap ou par la croix, PAS par un clic dehors, au moyen de
 * `useDismissable(true, onClose, { ref: panelRef, outside: null })` : c'est lui qui tient la pile d'Échap (la couche la plus
 * intérieure d'abord), la coquille n'écoute aucune touche. Le focus entre au panneau à l'ouverture ; ni fond assombri, ni piège de
 * focus.
 *
 * IL SORT DU CADRE : la carte porte `overflow-hidden`, que ne franchit aucun `z-index`. Il se rend en PORTAIL sur `body`, en
 * position fixe. Son corps défile EN INTERNE quand l'écran est bas ; son pied est une rangée à part, jamais posée sur le contenu.
 *
 * Les attributs en trop (`data-*`) vont sur la racine du panneau : le rejeu y pose celui que lit son plein écran.
 */
import { useEffect, type HTMLAttributes, type ReactNode, type RefObject } from 'react'
import { createPortal } from 'react-dom'

import { CloseIcon } from './icons'

/** Où se pose le panneau : le coin haut gauche en px de la fenêtre, et ce qu'il peut prendre de hauteur. */
export interface PanelPosition {
  left: number
  top: number
  maxHeight: number
}

export function SettingsPanelShell({
  panelRef, ariaLabel, position, width, header, toolbar, closeLabel, onClose, status, footer, children, ...rest
}: Omit<HTMLAttributes<HTMLDivElement>, 'children' | 'role' | 'style' | 'className' | 'tabIndex'> & {
  panelRef: RefObject<HTMLDivElement | null>
  ariaLabel: string
  position: PanelPosition
  /** La largeur du panneau, en px : la position en a besoin pour le tenir dans la fenêtre. */
  width: number
  /** Ce qui occupe l'en-tête, à gauche de la croix. */
  header: ReactNode
  /** Une rangée sous l'en-tête (la recherche du rejeu) ; absente, rien. */
  toolbar?: ReactNode
  closeLabel: string
  onClose: () => void
  /** La phrase d'état (annoncée poliment) ; vide, elle n'est lue que des lecteurs d'écran. */
  status: string
  footer: ReactNode
  children: ReactNode
}) {
  // LE FOCUS ENTRE À L'OUVERTURE : le panneau se pose SUR la page ; sans cela un lecteur au clavier resterait derrière lui.
  useEffect(() => {
    panelRef.current?.focus({ preventScroll: true })
  }, [panelRef])

  // LE PORTAIL EST LA CONDITION, PAS UN DÉTAIL D'IMPLÉMENTATION : aucun `z-index` ne fait sortir un enfant d'un ancêtre qui découpe.
  return createPortal(
    <div
      {...rest}
      ref={panelRef}
      tabIndex={-1}
      role="dialog"
      aria-label={ariaLabel}
      style={{ left: position.left, top: position.top, width, maxHeight: position.maxHeight }}
      className="fixed z-50 flex max-w-[calc(100vw-1rem)] flex-col rounded-lg border border-border bg-card text-sm shadow-xl outline-none"
    >
      <div className="relative flex shrink-0 items-center gap-1.5 px-3 pb-1.5 pt-2.5">
        {header}
        <span className="flex-1" />
        <button
          type="button"
          onClick={onClose}
          title={closeLabel}
          aria-label={closeLabel}
          className="flex h-6 w-6 cursor-pointer items-center justify-center rounded text-muted-foreground transition-colors hover:bg-accent hover:text-accent-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/40"
        >
          <CloseIcon />
        </button>
      </div>
      {toolbar}
      <div className="min-h-0 flex-1 overflow-y-auto px-3 pb-2">{children}</div>
      <p role="status" aria-live="polite" className={status ? 'shrink-0 px-3 pb-1 text-[11px] text-muted-foreground' : 'sr-only'}>{status}</p>
      {footer}
    </div>,
    document.body,
  )
}
