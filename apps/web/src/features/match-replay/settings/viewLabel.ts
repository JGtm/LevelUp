/**
 * viewLabel — LE NOM de la vue active, dans la langue de la page, et si les réglages en diffèrent : celui d'un préréglage
 * vient du dictionnaire, celui d'une vue enregistrée est le nom que le lecteur lui a donné. Partagé par le menu des vues
 * du panneau et le point du bouton des réglages de la carte.
 */
import type { SettingsText } from '../i18n/settings.i18n'
import { isPresetId } from './viewPresets'
import type { ViewsController } from './useViewsController'

export interface ActiveViewLabel {
  name: string
  /** Les réglages diffèrent de ceux de la vue : le bouton de sauvegarde s'active, le bouton des réglages porte un point. */
  modified: boolean
}

export function activeViewLabel(t: SettingsText, views: Pick<ViewsController, 'state' | 'activeUser' | 'changed'>): ActiveViewLabel {
  const modified = views.changed.length > 0
  if (views.activeUser) return { name: views.activeUser.name, modified }
  const id = views.state.activeId
  return { name: isPresetId(id) ? t.presets[id].label : '', modified }
}
