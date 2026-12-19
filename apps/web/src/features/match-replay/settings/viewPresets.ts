/**
 * viewPresets — LES PRÉRÉGLAGES DE VUE : un point de départ, pas un mode fermé. Une vue (préréglage ou vue
 * enregistrée) est une table de valeurs pour les réglages que la table des réglages dit « couverts »
 * (`SettingDef.preset`) ; on l'applique d'un geste, puis on ajuste librement.
 *
 * UN ÉTAT « MODIFIÉ » SE DÉDUIT, il ne s'écrit pas : la vue active est « modifiée » quand au moins un réglage qu'elle
 * couvre diffère de sa table, sur les SEULS réglages que le match propose (`isProposed`). Un réglage sans objet
 * sur ce match ne rend donc jamais la vue « modifiée », et appliquer une vue ne le touche pas : sa préférence vaut
 * pour le prochain match qui le porte.
 *
 * UNE VUE ENREGISTRÉE PEUT IGNORER UN RÉGLAGE : une table qui ne dit rien d'un réglage (ajouté depuis par la table
 * des réglages) ne le compare pas et ne l'écrit pas.
 *
 * LOGIQUE PURE : aucun React, aucun stockage.
 */
import { isProposed, type SettingsContext } from './settingsAvailability'
import { PRESET_COVERED, type SettingId, type SettingValue, type SettingValues } from './settingsTable'

/** Les préréglages, dans l'ordre où le panneau les propose. */
export const PRESET_IDS = ['complet', 'combat', 'deplacements', 'objectif'] as const
export type PresetId = (typeof PRESET_IDS)[number]

/** Une table de valeurs : le préréglage ou la vue enregistrée. Un réglage absent n'est ni comparé ni écrit. */
export type ViewValues = Readonly<Partial<Record<SettingId, SettingValue>>>

export function isPresetId(raw: unknown): raw is PresetId {
  return typeof raw === 'string' && (PRESET_IDS as readonly string[]).includes(raw)
}

/** Les trois couches portées de l'enjeu (VIP, crâne, bombe) suivent les drapeaux : elles s'allument ensemble. */
const WITH_CARRIED: readonly SettingId[] = ['flags', 'vip', 'skull', 'bomb']

/** Les cases du fil (hors Répliques, qui est le réglage « Lignes dans le fil ») : toutes cochées, sauf là où un préréglage en choisit. */
const FEED_ALL: readonly SettingId[] = ['feedKills', 'feedObjectives', 'feedPickups', 'feedVehicles', 'feedMedals', 'feedAssists']

/** Une table de préréglage : les interrupteurs allumés, tous les autres éteints. */
function table(on: readonly SettingId[]): ViewValues {
  const out: Partial<Record<SettingId, SettingValue>> = {}
  for (const id of PRESET_COVERED) out[id] = on.includes(id)
  return out
}

/**
 * LES TABLES.
 *  - Complet : tout ce qui se dessine ou se dit, sauf les traces de vies et la chaleur ; c'est l'état d'ouverture ;
 *  - Combat : regard, tirs, véhicules, objectifs, morts et tueurs ; le fil ne montre que les éliminations ; ni réplique, ni voix ;
 *  - Déplacements : trajets, apparitions, zones et chaleur ; le fil entier, sans réplique ;
 *  - Objectif : trajets, zones et objectifs ; le fil ne montre que les objectifs ; bulles, icône, lignes du fil et voix des répliques.
 */
const PRESETS: Readonly<Record<PresetId, ViewValues>> = {
  complet: table([
    'aim', 'trail', 'shotFx', 'killFx', 'forecast', 'zones', 'weaponPads', 'groundWeapons',
    'vehicles', 'placements', 'placeDropped', 'objectives', ...WITH_CARRIED, 'planFeed',
    'catWeapon', 'catGrenade', 'catMelee', 'catEquip', 'chatterBubbles', 'chatterIcon', 'chatterFeed', 'chatterVoice', ...FEED_ALL,
  ]),
  combat: table([
    'aim', 'trail', 'shotFx', 'killFx', 'deaths', 'killers', 'weaponPads', 'groundWeapons', 'vehicles',
    'objectives', ...WITH_CARRIED, 'planFeed', 'catWeapon', 'catGrenade', 'catMelee', 'feedKills',
  ]),
  deplacements: table(['trail', 'spawns', 'forecast', 'zones', 'heatmap', 'vehicles', 'planFeed', ...FEED_ALL]),
  objectif: table([
    'trail', 'zones', 'objectives', ...WITH_CARRIED, 'vehicles', 'weaponPads', 'planFeed', 'catWeapon',
    'chatterBubbles', 'chatterIcon', 'chatterFeed', 'chatterVoice', 'feedObjectives',
  ]),
}

/** La table d'un préréglage. */
export function presetValues(id: PresetId): ViewValues {
  return PRESETS[id]
}

/** La photographie des réglages couverts : ce que « Enregistrer comme ma vue » retient. */
export function snapshotValues(values: SettingValues): ViewValues {
  return Object.fromEntries(PRESET_COVERED.map((id) => [id, values[id]])) as ViewValues
}

/** Les écritures qui amènent l'état à la vue : les réglages couverts, proposés, dont la valeur diffère. */
export function writesToReach(target: ViewValues, values: SettingValues, c: SettingsContext): ReadonlyArray<readonly [SettingId, SettingValue]> {
  const out: Array<readonly [SettingId, SettingValue]> = []
  for (const id of PRESET_COVERED) {
    if (!isProposed(id, c)) continue
    const want = target[id]
    if (want !== undefined && values[id] !== want) out.push([id, want])
  }
  return out
}

/** Les réglages qui diffèrent de la vue : sa « modification ». Vide = la vue est telle quelle. */
export function changedFrom(target: ViewValues, values: SettingValues, c: SettingsContext): readonly SettingId[] {
  return writesToReach(target, values, c).map(([id]) => id)
}
