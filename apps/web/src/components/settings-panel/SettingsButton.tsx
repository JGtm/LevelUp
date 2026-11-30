/**
 * SettingsButton — LE BOUTON QUI OUVRE UN PANNEAU DE RÉGLAGES : une ICÔNE seule (ni mot, ni nom de vue). Un point s'y pose quand les
 * réglages diffèrent de ceux d'origine ; le nom accessible (`label`, qui dit déjà « différent ») le dit aussi. `aria-expanded` dit
 * si le panneau est ouvert. Le bouton se pose où l'appelant le veut (au coin d'une carte : `absolute right-2 top-2` sur son cadre).
 */
import type { RefObject } from 'react'

import { SlidersIcon } from './icons'

export function SettingsButton({
  buttonRef, open, onToggle, label, modified,
}: {
  buttonRef?: RefObject<HTMLButtonElement | null>
  open: boolean
  onToggle: () => void
  /** Le nom accessible et l'infobulle. */
  label: string
  /** Les réglages diffèrent de ceux d'origine : le point. */
  modified: boolean
}) {
  return (
    <button
      ref={buttonRef}
      type="button"
      onClick={onToggle}
      aria-expanded={open}
      aria-haspopup="dialog"
      aria-label={label}
      title={label}
      className={`relative inline-flex h-8 w-8 cursor-pointer items-center justify-center rounded-md border border-border backdrop-blur-sm transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/40 ${
        open
          ? 'bg-accent text-accent-foreground'
          : 'bg-card/85 text-muted-foreground hover:bg-accent hover:text-accent-foreground'
      }`}
    >
      <SlidersIcon />
      {modified && (
        <span aria-hidden data-settings-dot="" className="absolute -right-1 -top-1 h-2.5 w-2.5 rounded-full border-2 border-card bg-primary" />
      )}
    </button>
  )
}
