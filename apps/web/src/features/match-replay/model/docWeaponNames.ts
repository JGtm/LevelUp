/**
 * docWeaponNames.ts — LE NOM D'UNE ARME DANS LA LANGUE DU LECTEUR, lu dans le document.
 *
 * Le serveur sert, sur chaque frag, le nom propre de l'arme (`weapon_label`, anglais : « Skewer »). Le document nomme la
 * même arme dans chaque langue, par FAMILLE (`weaponLabels[famille]`, celle que « Tirs et dégâts » lit) et porte sur
 * chaque famille la clé du registre d'armes (`.key`) que le frag porte aussi. Ce module joint les deux : une seule
 * lecture du nom, pour le fil des éliminations et la fiche du joueur.
 *
 * Pur : ni React ni DOM.
 */
import type { KillEvent } from '@/features/match-view/_momentum'

import { catalogText } from '../i18n/catalogLabel'
import type { ReplayLocale } from '../i18n/i18n'
import type { ReplayDocumentReady } from '../../../lib/replay/replayNormalize'

/**
 * Les noms d'arme du document dans la langue du lecteur, par clé du registre. Une famille sans clé ou sans nom n'y figure
 * pas ; plusieurs familles de même clé ne comptent qu'une fois (la première).
 */
export function docWeaponNamesByKey(
  doc: Pick<ReplayDocumentReady, 'weaponLabels'>,
  locale: ReplayLocale,
): ReadonlyMap<string, string> {
  const names = new Map<string, string>()
  for (const label of Object.values(doc.weaponLabels ?? {})) {
    const name = label.key ? catalogText(label, locale) : undefined
    if (label.key && name && !names.has(label.key)) names.set(label.key, name)
  }
  return names
}

/**
 * localizeKillWeapons remplace, sur chaque frag dont la clé d'arme est nommée par le document, le nom propre du serveur
 * par le nom de la langue du lecteur. Un frag sans clé, ou que le document ne nomme pas, garde son nom (et sa copie).
 */
export function localizeKillWeapons(kills: readonly KillEvent[], names: ReadonlyMap<string, string>): KillEvent[] {
  return kills.map((k) => {
    const name = k.weaponKey ? names.get(k.weaponKey) : undefined
    return name && name !== k.weaponLabel ? { ...k, weaponLabel: name } : k
  })
}
