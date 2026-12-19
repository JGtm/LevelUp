/**
 * settingsSearch — LA RECHERCHE D'UN RÉGLAGE PAR SON NOM, à travers toutes les rubriques du panneau. Un réglage répond quand
 * la requête est dans son libellé, celui de sa mère (« chaleur » trouve la mesure et la durée de la carte de chaleur), son
 * sous-titre (« vies ») ou sa rubrique ; chaque réponse porte son CHEMIN (« Joueurs · Vies »), pour que le lecteur sache où
 * le réglage vit. Les accents et la casse ne comptent pas.
 *
 * LOGIQUE PURE : aucun React, aucun stockage.
 */
import { sansAccents } from '@/lib/text/sansAccents'

import type { ReplayLocale } from '../i18n/i18n'
import { REPLAY_TEXT } from '../i18n/i18n'
import { settingText } from './settingsText'
import { RUBRIC_IDS, SETTING_DEFS, defsOfRubric, type RubricId, type SettingDef } from './settingsTable'

/** Un réglage trouvé, avec son chemin dans le panneau. */
export interface SettingHit {
  def: SettingDef
  rubric: RubricId
  /** « Joueurs · Vies » : la rubrique, puis le sous-titre quand le réglage en porte un. */
  path: string
}

/** La forme comparée : sans accent, sans casse, sans espace en bout. */
export function normalizeQuery(raw: string): string {
  return sansAccents(raw).toLowerCase().trim()
}

/** Les réglages qui répondent à la requête, rubrique après rubrique, dans l'ordre de la table. Requête vide : aucun. */
export function searchSettings(query: string, locale: ReplayLocale): readonly SettingHit[] {
  const needle = normalizeQuery(query)
  if (needle === '') return []
  const t = REPLAY_TEXT[locale].settings
  const hits: SettingHit[] = []
  for (const rubric of RUBRIC_IDS) {
    const rubricLabel = t.rubrics[rubric].label
    for (const def of defsOfRubric(rubric)) {
      const parent = def.parent ? SETTING_DEFS.find((d) => d.id === def.parent) : undefined
      const sub = def.sub ? t.subs[def.sub] : ''
      const haystack = [
        settingText(locale, def.id).label,
        parent ? settingText(locale, parent.id).label : '',
        sub,
        rubricLabel,
      ]
      if (haystack.some((h) => normalizeQuery(h).includes(needle))) {
        hits.push({ def, rubric, path: sub ? `${rubricLabel} · ${sub}` : rubricLabel })
      }
    }
  }
  return hits
}

/** Un libellé coupé autour de ce que la requête y trouve : de quoi surligner sans rien recopier. */
export interface Highlighted {
  before: string
  match: string
  after: string
}

/** Où la requête tombe dans un libellé ; `null` quand elle n'y est pas (le réglage répond alors par sa mère ou sa rubrique). */
export function highlightQuery(label: string, query: string): Highlighted | null {
  const needle = normalizeQuery(query)
  if (needle === '') return null
  const at = normalizeQuery(label).indexOf(needle)
  if (at < 0) return null
  return { before: label.slice(0, at), match: label.slice(at, at + needle.length), after: label.slice(at + needle.length) }
}
