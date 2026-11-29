/**
 * ReplayViewMenu — LE BOUTON DES RÉGLAGES en haut à droite de la carte, et le panneau qu'il ouvre.
 *
 * Le bouton est une ICÔNE seule : ni mot, ni nom de vue. Un point s'y pose quand les réglages diffèrent de la vue
 * enregistrée ; son nom accessible le dit aussi. `aria-expanded` dit si le panneau est ouvert. Le panneau lui-même est rendu
 * en portail (cf. `ReplayViewPanel`).
 *
 * À côté du bouton, à sa GAUCHE, vivent l'accès rapide (`ReplayQuickAccess`) puis l'emplacement du commutateur 2D / 3D
 * (`ReplayDimensionSwitch`), rendu seulement si le serveur offre la vue 3D. Ils partagent un même conteneur.
 *
 * À poser DANS le cadre de la toile : son `absolute right-2 top-2` se résout sur le premier ancêtre positionné, qui est
 * le conteneur de la toile.
 */
import { SettingsButton } from '@/components/settings-panel/SettingsButton'

import { REPLAY_TEXT } from '../i18n/i18n'
import { ReplayDimensionSwitch } from '../ui/ReplayDimensionSwitch'
import { ReplayQuickAccess } from './ReplayQuickAccess'
import { ReplayViewPanel } from './ReplayViewPanel'
import type { ReplayViewMenuState } from './useReplayViewMenu'

export function ReplayViewMenu({ open, toggle, close, buttonRef, label, model, dimension }: ReplayViewMenuState) {
  const t = REPLAY_TEXT[model.locale].settings
  const name = label.modified ? `${t.buttonLabel} (${t.buttonDiffers})` : t.buttonLabel
  return (
    <>
      <div className="absolute right-2 top-2 z-20 flex items-center gap-2">
        <ReplayDimensionSwitch {...dimension} locale={model.locale} />
        <ReplayQuickAccess model={model} />
        <SettingsButton buttonRef={buttonRef} open={open} onToggle={toggle} label={name} modified={label.modified} />
      </div>
      {open && <ReplayViewPanel model={model} onClose={close} triggerRef={buttonRef} />}
    </>
  )
}
