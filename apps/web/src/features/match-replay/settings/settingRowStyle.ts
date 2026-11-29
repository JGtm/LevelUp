/**
 * settingRowStyle — CE QUE PARTAGENT TOUTES LES LIGNES DU PANNEAU : le retrait d'un réglage enfant, l'allure d'une ligne grisée
 * et ce qu'une ligne lit de son réglage (texte, disponibilité, infobulle). Une seule définition : la règle des réglages enfants
 * (même retrait, même bord droit, même hauteur de ligne) ne se recopie dans aucune forme de ligne.
 */
import { availability } from './settingsAvailability'
import type { SettingDef } from './settingsTable'
import { reasonText, settingText } from './settingsText'
import type { ReplayViewPanelModel } from './viewPanelModel'

/** LE RETRAIT D'UN RÉGLAGE ENFANT : une seule valeur, pour toutes les lignes et toutes les formes. */
export const CHILD_CLASS = 'ml-4'

/** Une ligne grisée reste atteignable au clavier : son focus dit pourquoi. */
export const DISABLED_ROW =
  'cursor-not-allowed opacity-50 hover:bg-transparent focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/40'

/** Ce qu'une ligne lit de son réglage : texte, disponibilité, et ce que dit son infobulle (la raison quand elle est grisée). */
export function useRowState(def: SettingDef, model: ReplayViewPanelModel) {
  const { label, hint } = settingText(model.locale, def.id)
  const a = availability(def.id, model.ctx, model.values)
  const reason = a.reason ? reasonText(model.locale, a.reason, model.ctx) : null
  return { label, hint, active: a.active, tip: reason ?? hint }
}

/** Les attributs d'une ligne grisée : atteignable au clavier, annoncée désactivée. */
export function inertProps(active: boolean) {
  return active ? {} : ({ tabIndex: 0, 'aria-disabled': true } as const)
}
