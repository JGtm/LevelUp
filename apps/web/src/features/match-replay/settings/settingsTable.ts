/**
 * settingsTable — LA TABLE DES RÉGLAGES D'AFFICHAGE du rejeu : une ligne par réglage, et rien d'autre que des
 * données. Le panneau des réglages, l'accès rapide, la recherche, le compte « N sur M » des rubriques, l'interrupteur
 * maître et la comparaison aux préréglages se déduisent tous de cette table ; ajouter un réglage, c'est ajouter une
 * ligne ici (et son libellé dans `settingsText`), sans retoucher un composant.
 *
 * LOGIQUE PURE : aucun React, aucun stockage. Les clés de stockage ne sont pas ici : les réglages gardent leurs
 * préférences d'avant (`replayPreferences`, les hooks de calques), la table ne dit que ce qu'un réglage EST.
 *
 * LE VOCABULAIRE DE LA TABLE
 *  - `rubric` : la rubrique du panneau qui le porte, ou `null` pour un réglage que le panneau ne montre pas et que
 *    commande un autre endroit (les cases du fil, dans le menu du titre du fil) ; les préréglages le couvrent quand même ;
 *  - `sub` : un sous-titre de rubrique (« Vies », « Catégories ») ; les réglages qui le partagent se suivent ;
 *  - `parent` : la mère, dont la fille se lit dessous, en retrait ; une fille dont la mère est éteinte reste à sa place,
 *    grisée (`settingsAvailability`) ;
 *  - `preset` : un préréglage la couvre (le panneau compare la vue à sa table) ;
 *  - `pinnable` : elle peut se poser au bord de la carte (accès rapide) ;
 *  - `master` : elle compte dans l'interrupteur maître de sa rubrique et dans son « N sur M ».
 */
import type { MapBackgroundVariant } from '@/lib/replay/mapBackgroundVariant'

/** Les cinq rubriques du panneau, dans l'ordre où il les propose. */
export const RUBRIC_IDS = ['joueurs', 'carte', 'objets', 'repliques', 'son'] as const
export type RubricId = (typeof RUBRIC_IDS)[number]

/** Les sous-titres de rubrique (une pile de réglages qui parlent d'une même chose). */
export type SubGroupId = 'vies' | 'categories'

/** Tous les réglages de la table, dans l'ordre de leur rubrique. */
export const SETTING_IDS = [
  'aim', 'trail', 'colors', 'shotFx', 'killFx',
  'spawns', 'deaths', 'killers', 'livesWho', 'livesWhen', 'forecast', 'forecastDraw',
  'bg', 'floor', 'floorFollow', 'orientation', 'zones', 'planFeed', 'scoreBar',
  'heatmap', 'heatMode', 'heatSpan',
  'weaponPads', 'groundWeapons', 'groundSpecial', 'groundStarting', 'vehicles',
  'placements', 'placeDropped', 'objectives', 'flags', 'vip', 'skull', 'bomb',
  'chatterBubbles', 'chatterIcon', 'chatterFeed', 'chatterVoice',
  'sound', 'catWeapon', 'catGrenade', 'catMelee', 'catEquip',
  'feedKills', 'feedObjectives', 'feedPickups', 'feedVehicles', 'feedMedals', 'feedAssists',
] as const
export type SettingId = (typeof SETTING_IDS)[number]

/** La valeur d'un réglage : un oui/non, un choix (chaîne), un niveau (nombre) ou la coupe d'étage (`null` = Tout). */
export type SettingValue = boolean | string | number | null

/** L'état courant de tous les réglages. */
export type SettingValues = Readonly<Record<SettingId, SettingValue>>

/** La forme de la commande : un interrupteur, un segmenté ou la coupe d'étage. */
export type ControlKind = 'toggle' | 'choice' | 'floor'

export interface SettingDef {
  readonly id: SettingId
  readonly rubric: RubricId | null
  readonly control: ControlKind
  readonly sub?: SubGroupId
  readonly parent?: SettingId
  /** Les valeurs d'un choix, dans l'ordre où le segmenté les propose. */
  readonly options?: readonly string[]
  readonly default: SettingValue
  readonly preset: boolean
  readonly pinnable: boolean
  readonly master: boolean
}

const BACKGROUNDS: readonly MapBackgroundVariant[] = ['plan', 'rendu', 'relief', 'vue3d']

/**
 * LES RÉGLAGES PARTAGÉS AVEC UNE AUTRE PAGE : le fond et l'orientation de la carte sont
 * lus (et pour le fond, écrits) par la Tactique et « Occupation du terrain », qui n'ont aucun réglage propre. Un préréglage ou
 * une vue enregistrée n'en écrit JAMAIS aucun : appliquer « Combat » ne change pas ce que ces pages montrent. Ils sont donc
 * hors de la couverture des préréglages (`preset: false`) et de l'état « modifié ». Liste unique, lue par le garde-rail
 * `sharedSettings.guard.test.tsx` ; un réglage qui devient partagé s'y ajoute.
 */
export const SHARED_SETTING_IDS: readonly SettingId[] = ['bg', 'orientation']

/** Un interrupteur de rubrique : couvert par les préréglages, épinglable, compté par le maître. */
function toggle(
  id: SettingId, rubric: RubricId | null, def: boolean,
  more: Partial<Omit<SettingDef, 'id' | 'rubric' | 'control' | 'default'>> = {},
): SettingDef {
  return { id, rubric, control: 'toggle', default: def, preset: true, pinnable: true, master: true, ...more }
}

/** Un interrupteur qui reste hors du préréglage, de l'accès rapide ou du maître. */
const APART = { preset: false, pinnable: false, master: false } as const
const CHILD = { pinnable: false } as const
/** Une case du fil : couverte par les préréglages, que le panneau ne montre pas et que ni le maître ni l'accès rapide ne prennent. */
const FEED_CASE = { pinnable: false, master: false } as const

function choice(
  id: SettingId, rubric: RubricId, options: readonly string[], def: string,
  more: Partial<Omit<SettingDef, 'id' | 'rubric' | 'control' | 'default' | 'options'>> = {},
): SettingDef {
  return { id, rubric, control: 'choice', options, default: def, preset: false, pinnable: false, master: false, ...more }
}

/** LA TABLE. L'ordre des lignes est l'ordre d'affichage dans la rubrique. */
export const SETTING_DEFS: readonly SettingDef[] = [
  // JOUEURS : ce que montre chaque joueur.
  toggle('aim', 'joueurs', true),
  toggle('trail', 'joueurs', true),
  choice('colors', 'joueurs', ['team', 'player'], 'team'),
  toggle('shotFx', 'joueurs', true),
  toggle('killFx', 'joueurs', true),
  toggle('spawns', 'joueurs', false, { sub: 'vies' }),
  toggle('deaths', 'joueurs', false, { sub: 'vies' }),
  toggle('killers', 'joueurs', false, { sub: 'vies' }),
  choice('livesWho', 'joueurs', ['all', 'team', 'followed'], 'all', { sub: 'vies' }),
  choice('livesWhen', 'joueurs', ['all', 'sofar'], 'all', { sub: 'vies' }),
  toggle('forecast', 'joueurs', true, { sub: 'vies' }),
  choice('forecastDraw', 'joueurs', ['both', 'zones', 'points'], 'both', { sub: 'vies', parent: 'forecast' }),

  // CARTE : le terrain.
  choice('bg', 'carte', BACKGROUNDS, 'plan'),
  // Partagés avec la Tactique et « Occupation du terrain » (`SHARED_SETTING_IDS`) : hors des préréglages.
  { id: 'floor', rubric: 'carte', control: 'floor', default: null, preset: false, pinnable: false, master: false },
  toggle('floorFollow', 'carte', false, { ...APART, parent: 'floor' }),
  choice('orientation', 'carte', ['auto', '0', '1', '2', '3'], 'auto'),
  toggle('zones', 'carte', true),
  toggle('planFeed', 'carte', true),
  // La barre de score de la scène 3D : un réglage d'affichage, hors des préréglages, de l'accès rapide et de l'interrupteur maître.
  toggle('scoreBar', 'carte', true, { preset: false, pinnable: false, master: false }),
  toggle('heatmap', 'carte', false),
  choice('heatMode', 'carte', ['presence', 'kills'], 'presence', { parent: 'heatmap' }),
  choice('heatSpan', 'carte', ['match', 'live'], 'match', { parent: 'heatmap' }),

  // OBJETS : armes, véhicules, équipements posés, objectifs du mode.
  toggle('weaponPads', 'objets', true),
  toggle('groundWeapons', 'objets', true),
  toggle('groundSpecial', 'objets', false, { ...CHILD, parent: 'groundWeapons' }),
  toggle('groundStarting', 'objets', false, { ...CHILD, parent: 'groundWeapons' }),
  toggle('vehicles', 'objets', true),
  toggle('placements', 'objets', true),
  toggle('placeDropped', 'objets', true, { ...CHILD, parent: 'placements' }),
  toggle('objectives', 'objets', true),
  toggle('flags', 'objets', true, { parent: 'objectives' }),
  toggle('vip', 'objets', true, { ...CHILD, parent: 'objectives' }),
  toggle('skull', 'objets', true, { ...CHILD, parent: 'objectives' }),
  toggle('bomb', 'objets', true, { ...CHILD, parent: 'objectives' }),

  // RÉPLIQUES des Spartans : la bulle de texte et l'icône de voix sur le joueur qui parle, les lignes du fil (la même case
  // que « Répliques » dans le menu du fil), la voix (une catégorie du son : elle ne joue que si le son est activé).
  toggle('chatterBubbles', 'repliques', true),
  toggle('chatterIcon', 'repliques', true),
  toggle('chatterFeed', 'repliques', true),
  toggle('chatterVoice', 'repliques', true),

  // SON : un seul endroit de réglage ; la barre garde l'interrupteur et le volume, sur le même état.
  toggle('sound', 'son', false, { preset: false }),
  toggle('catWeapon', 'son', true, { ...CHILD, sub: 'categories' }),
  toggle('catGrenade', 'son', true, { ...CHILD, sub: 'categories' }),
  toggle('catMelee', 'son', true, { ...CHILD, sub: 'categories' }),
  toggle('catEquip', 'son', true, { ...CHILD, sub: 'categories' }),

  // LES CASES DU FIL : se commandent dans le menu du titre du fil, pas dans le panneau ; les préréglages les couvrent.
  toggle('feedKills', null, true, FEED_CASE),
  toggle('feedObjectives', null, true, FEED_CASE),
  toggle('feedPickups', null, true, FEED_CASE),
  toggle('feedVehicles', null, true, FEED_CASE),
  toggle('feedMedals', null, true, FEED_CASE),
  toggle('feedAssists', null, true, FEED_CASE),
]

const BY_ID = new Map<SettingId, SettingDef>(SETTING_DEFS.map((d) => [d.id, d]))

/** La ligne d'un réglage. Un identifiant hors table n'existe pas : le typage l'interdit, la table le garantit. */
export function defOf(id: SettingId): SettingDef {
  const def = BY_ID.get(id)
  if (!def) throw new Error(`réglage inconnu : ${id}`)
  return def
}

/** Les réglages d'une rubrique, dans l'ordre de la table. */
export function defsOfRubric(rubric: RubricId): readonly SettingDef[] {
  return SETTING_DEFS.filter((d) => d.rubric === rubric)
}

/** Les valeurs d'usine : la valeur par défaut de chaque ligne de la table. */
export function factoryValues(): SettingValues {
  return Object.fromEntries(SETTING_DEFS.map((d) => [d.id, d.default])) as SettingValues
}

/** Les réglages que les préréglages couvrent, dans l'ordre de la table. */
export const PRESET_COVERED: readonly SettingId[] = SETTING_DEFS.filter((d) => d.preset).map((d) => d.id)
