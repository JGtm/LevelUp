/**
 * TacticalSettings — LE BOUTON DES RÉGLAGES DU PLAN et le panneau qu'il ouvre (`TacticalSettingsPanel`). Le bouton est une ICÔNE seule,
 * avec un point quand les réglages diffèrent de ceux d'origine ; il se pose à droite du bandeau du plan.
 * Fermer le panneau rend le focus au bouton.
 */
import { useRef, useState } from 'react'

import { SettingsButton } from '@/components/settings-panel/SettingsButton'

import { reglagesModifies, type TacticalSettingsProps } from './tacticalSettingsModel'
import { TacticalSettingsPanel } from './TacticalSettingsPanel'

export function TacticalSettings(props: TacticalSettingsProps) {
  const [open, setOpen] = useState(false)
  const buttonRef = useRef<HTMLButtonElement>(null)
  const s = props.t.settings
  const modified = reglagesModifies(props)
  const label = modified ? `${s.button} (${s.buttonDiffers})` : s.button
  return (
    <>
      <SettingsButton buttonRef={buttonRef} open={open} onToggle={() => setOpen((v) => !v)} label={label} modified={modified} />
      {open && (
        <TacticalSettingsPanel
          props={props}
          triggerRef={buttonRef}
          onClose={() => {
            setOpen(false)
            buttonRef.current?.focus()
          }}
        />
      )}
    </>
  )
}
