/**
 * useRowState — CE QU'UNE LIGNE DU PANNEAU DU REJEU LIT DE SON RÉGLAGE : texte, disponibilité et ce que dit son infobulle (la
 * raison quand elle est grisée). Le retrait des réglages enfants et l'allure d'une ligne grisée sont communs aux panneaux
 * (`components/settings-panel/settingRowStyle`).
 */
import { availability } from './settingsAvailability'
import type { SettingDef } from './settingsTable'
import { reasonText, settingText } from './settingsText'
import type { ReplayViewPanelModel } from './viewPanelModel'

/** Ce qu'une ligne lit de son réglage : texte, disponibilité, et ce que dit son infobulle (la raison quand elle est grisée). */
export function useRowState(def: SettingDef, model: ReplayViewPanelModel) {
  const { label, hint } = settingText(model.locale, def.id)
  const a = availability(def.id, model.ctx, model.values)
  const reason = a.reason ? reasonText(model.locale, a.reason, model.ctx) : null
  return { label, hint, active: a.active, tip: reason ?? hint }
}
