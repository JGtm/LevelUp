/**
 * SettingsPanelFooter — LE PIED D'UN PANNEAU DE RÉGLAGES : « Réinitialiser » seul, et sa confirmation. La confirmation est une
 * couche d'Échap (la pile de `useDismissable` la ferme SEULE, le panneau à la frappe suivante) ; aucun clic dehors ne la ferme.
 * Les attributs en trop (`data-*`) vont sur la racine de la confirmation : le rejeu y pose celui que lit son plein écran.
 */
import { useState, type HTMLAttributes } from 'react'

import { useDismissable } from '@/lib/hooks/useDismissable'

/** Les mots du pied, dans la langue de la page. */
export interface FooterText {
  reset: string
  resetHint: string
  resetAsk: string
  resetConfirm: string
  cancel: string
}

const SMALL_BUTTON =
  'inline-flex h-6 cursor-pointer items-center rounded-md border border-border px-2 text-[11.5px] hover:bg-accent hover:text-accent-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/40'

function ResetConfirm({
  text, onConfirm, onCancel, ...rest
}: HTMLAttributes<HTMLDivElement> & { text: FooterText; onConfirm: () => void; onCancel: () => void }) {
  const ref = useDismissable<HTMLDivElement>(true, onCancel, { outside: null })
  return (
    <div {...rest} ref={ref} className="flex flex-1 items-center gap-2">
      <span>{text.resetAsk}</span>
      <span className="flex-1" />
      <button
        type="button"
        autoFocus
        onClick={onConfirm}
        className={`${SMALL_BUTTON} border-primary bg-primary text-primary-foreground hover:bg-primary/90 hover:text-primary-foreground`}
      >
        {text.resetConfirm}
      </button>
      <button type="button" onClick={onCancel} className={`${SMALL_BUTTON} border-transparent text-muted-foreground`}>
        {text.cancel}
      </button>
    </div>
  )
}

export function SettingsPanelFooter({
  text, onReset, onDone, ...rest
}: Omit<HTMLAttributes<HTMLDivElement>, 'children' | 'className'> & {
  text: FooterText
  /** La remise à zéro, une fois confirmée. */
  onReset: () => void
  /** Après la remise à zéro : le panneau dit qu'elle a eu lieu. */
  onDone: () => void
}) {
  const [confirming, setConfirming] = useState(false)
  return (
    <div className="flex min-h-[30px] shrink-0 items-center gap-2 border-t border-border px-3 pb-2 pt-1 text-xs">
      {confirming ? (
        <ResetConfirm
          {...rest}
          text={text}
          onConfirm={() => {
            onReset()
            setConfirming(false)
            onDone()
          }}
          onCancel={() => setConfirming(false)}
        />
      ) : (
        <button type="button" title={text.resetHint} onClick={() => setConfirming(true)} className={SMALL_BUTTON}>
          {text.reset}
        </button>
      )}
    </div>
  )
}
