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
import { REPLAY_TEXT } from '../i18n/i18n'
import { ReplayDimensionSwitch } from '../ui/ReplayDimensionSwitch'
import { ReplayQuickAccess } from './ReplayQuickAccess'
import { ReplayViewPanel } from './ReplayViewPanel'
import { SlidersIcon } from './SlidersIcon'
import type { ReplayViewMenuState } from './useReplayViewMenu'

export function ReplayViewMenu({ open, toggle, close, buttonRef, label, model, dimension }: ReplayViewMenuState) {
  const t = REPLAY_TEXT[model.locale].settings
  const name = label.modified ? `${t.buttonLabel} (${t.buttonDiffers})` : t.buttonLabel
  return (
    <>
      <div className="absolute right-2 top-2 z-20 flex items-center gap-2">
        <ReplayDimensionSwitch {...dimension} locale={model.locale} />
        <ReplayQuickAccess model={model} />
        <button
          ref={buttonRef}
          type="button"
          onClick={toggle}
          aria-expanded={open}
          aria-haspopup="dialog"
          aria-label={name}
          title={name}
          className={`relative inline-flex h-8 w-8 cursor-pointer items-center justify-center rounded-md border border-border backdrop-blur-sm transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/40 ${
            open
              ? 'bg-accent text-accent-foreground'
              : 'bg-card/85 text-muted-foreground hover:bg-accent hover:text-accent-foreground'
          }`}
        >
          <SlidersIcon />
          {label.modified && (
            <span aria-hidden data-replay-settings-dot="" className="absolute -right-1 -top-1 h-2.5 w-2.5 rounded-full border-2 border-card bg-primary" />
          )}
        </button>
      </div>
      {open && <ReplayViewPanel model={model} onClose={close} triggerRef={buttonRef} />}
    </>
  )
}
