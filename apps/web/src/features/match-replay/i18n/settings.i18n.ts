/**
 * settings.i18n.ts — LES TEXTES DU PANNEAU DES RÉGLAGES (rubriques, recherche, menu des vues, accès rapide, pied du panneau,
 * phrases des réglages grisés) : le contrat (`SettingsText`) et ses deux langues. Les libellés et infobulles des réglages
 * eux-mêmes restent dans leurs dictionnaires d'origine (`layerAim`, `lives`, `relief`…) : `settingsText.ts` les range sous
 * les identifiants de la table des réglages. Servi par `REPLAY_TEXT[locale].settings` ; la parité FR/EN est tenue
 * par le typage (`satisfies SettingsText` dans chaque langue).
 */
import type { MatchModeKey } from '../settings/settingsAvailability'
import type { ReasonCode } from '../settings/settingsAvailability'
import type { PresetId } from '../settings/viewPresets'
import type { RubricId, SubGroupId } from '../settings/settingsTable'

/** Une phrase par cause de réglage grisé, plus la phrase d'une mère à allumer d'abord. */
export type ReasonsText = Record<Exclude<ReasonCode, 'parent'>, string> & { parentFmt: (parent: string) => string }

export interface SettingsText {
  /** Le bouton qui ouvre le panneau (icône seule), son point « différent de la vue », et le titre du panneau. */
  buttonLabel: string
  buttonDiffers: string
  panelTitle: string
  /** Les rubriques : leur nom (onglet, titre) et la phrase qui dit ce qu'elles contiennent. */
  rubrics: Record<RubricId, { label: string; hint: string }>
  rubricsAria: string
  /** Les sous-titres d'une rubrique. */
  subs: Record<SubGroupId, string>
  /** « N sur M » d'une rubrique : combien de ses interrupteurs utilisables sont allumés. */
  countFmt: (on: number, total: number) => string
  /** Le nom accessible de l'interrupteur maître d'une rubrique. */
  masterAriaFmt: (rubric: string) => string
  /** La recherche : son champ, le compte des résultats, l'absence de résultat, le chemin d'un réglage (rubrique · sous-titre). */
  searchLabel: string
  resultsFmt: (n: number) => string
  noResult: string
  /** Les phrases des réglages grisés. */
  reasons: ReasonsText
  /** Le menu des vues : son bouton, ses deux sections, la mise à jour d'une vue et l'ouverture d'un rejeu. */
  viewsMenuAria: string
  presetsTitle: string
  presets: Record<PresetId, { label: string; hint: string }>
  myViewsTitle: string
  noViews: string
  revertPreset: string
  revertView: string
  matchesOfFmt: (mode: string) => string
  /** L'enregistrement d'une vue : l'icône de sauvegarde, le champ de nom, les gestes, et la limite. */
  saveAria: string
  saveDisabledHint: string
  saveUpdateFmt: (name: string) => string
  saveAsHint: string
  saveNew: string
  viewNameLabel: string
  save: string
  cancel: string
  done: string
  viewLimit: string
  /** Renommer, rattacher à un mode, supprimer, vue d'ouverture. */
  renameHint: string
  renameAriaFmt: (name: string) => string
  modeLabel: string
  modeNone: string
  modes: Record<MatchModeKey, string>
  modeAriaFmt: (name: string) => string
  deleteHint: string
  deleteAriaFmt: (name: string) => string
  openingOnHint: string
  openingOffHint: string
  defaultViewAriaFmt: (name: string) => string
  openingNote: string
  /** L'accès rapide : épingler, retirer, le groupe, la raison d'un réglage grisé. */
  pinAddFmt: (label: string) => string
  pinRemoveFmt: (label: string) => string
  pinAddHint: string
  pinRemoveHint: string
  quickAria: string
  quickOnFmt: (label: string) => string
  quickOffFmt: (label: string) => string
  quickNoMatch: string
  quickNoFrame: string
  /** L'infobulle d'un réglage épinglé grisé : son nom, puis la raison. */
  quickDisabledFmt: (label: string, reason: string) => string
  /** Les libellés que les dictionnaires d'origine ne portaient pas. */
  colorsHint: string
  backgroundHint: string
  /** Le résultat d'un geste, dit sous le panneau (région d'état). */
  statusSavedFmt: (name: string) => string
  statusUpdatedFmt: (name: string) => string
  statusDeletedFmt: (name: string) => string
  statusRevertedFmt: (name: string) => string
  statusPinFull: string
  statusReset: string
  /** Le pied du panneau. */
  reset: string
  resetHint: string
  resetAsk: string
  resetConfirm: string
}

export const FR_SETTINGS = {
  buttonLabel: 'Réglages',
  buttonDiffers: 'différents de la vue',
  panelTitle: 'Réglages du rejeu',
  rubrics: {
    joueurs: { label: 'Joueurs', hint: 'Regard, trajets, effets et traces des vies.' },
    carte: { label: 'Carte', hint: 'Fond, étage, orientation, zones, chaleur et fil sur le plan.' },
    objets: { label: 'Objets', hint: 'Armes, véhicules, équipements posés et objectifs du mode.' },
    repliques: { label: 'Répliques', hint: 'Bulles, lignes du fil et voix des Spartans.' },
    son: { label: 'Son', hint: 'Les sons du match, par catégorie.' },
  },
  rubricsAria: 'Rubriques',
  subs: { vies: 'Vies', categories: 'Catégories' },
  countFmt: (on, total) => `${on} sur ${total}`,
  masterAriaFmt: (rubric) => `Tout activer ou désactiver : ${rubric}`,
  searchLabel: 'Chercher un réglage',
  resultsFmt: (n) => (n === 1 ? '1 réglage' : `${n} réglages`),
  noResult: 'Aucun réglage ne porte ce nom.',
  reasons: {
    lives: 'Ce match ne porte pas les vies des joueurs.',
    forecast: 'Pas de probabilité de réapparition pour ce match.',
    background: 'Cette carte n’offre pas de fond à choisir.',
    mesh: 'Cette carte n’a pas de maillage de navigation.',
    orientation: 'Cette carte ne se tourne pas.',
    zones: 'Cette carte n’a pas de zones nommées.',
    heatKills: 'Aucune mort localisée dans ce match.',
    pads: 'Ce match n’a pas d’emplacement d’arme.',
    groundWeapons: 'Ce match n’a pas d’arme au sol.',
    vehicles: 'Ce match n’a pas de véhicule.',
    placements: 'Ce match n’a pas d’équipement posé.',
    dropped: 'Ce match n’a pas d’objet lâché.',
    objectives: 'Ce mode n’a pas d’objectif.',
    flags: 'Ce mode n’a pas de drapeau.',
    vip: 'Ce match n’a pas de VIP.',
    skull: 'Ce match n’a pas de porteur de crâne.',
    bomb: 'Ce match n’a pas de bombe.',
    chatter: 'Ce match n’a pas de répliques.',
    voice: 'Aucune réplique n’a de voix dans cette langue.',
    sound: 'Ce rejeu n’a pas de son.',
    feedObjectives: 'Ce match n’a pas de ligne d’objectif.',
    frame: 'Disponible au Cinéma seulement.',
    scene3d: 'Disponible dans la vue 3D seulement.',
    livesTrace: 'Allumez les apparitions, les morts ou les tueurs d’abord.',
    sheet: 'Ouvrez d’abord la fiche d’un joueur.',
    parentFmt: (parent) => `Allumez « ${parent} » d’abord.`,
  },
  viewsMenuAria: 'Mes vues',
  presetsTitle: 'Préréglages',
  presets: {
    complet: { label: 'Complet', hint: 'Tout ce qui se dessine ou se dit, sauf les traces de vies et la chaleur.' },
    combat: { label: 'Combat', hint: 'Regard, tirs, véhicules, objectifs, morts et tueurs.' },
    deplacements: { label: 'Déplacements', hint: 'Trajets, apparitions, zones et chaleur.' },
    objectif: { label: 'Objectif', hint: 'Trajets, zones, objectifs et leurs répliques.' },
  },
  myViewsTitle: 'Mes vues',
  noViews: 'Aucune vue enregistrée.',
  revertPreset: 'Revenir à ce préréglage',
  revertView: 'Revenir à cette vue',
  matchesOfFmt: (mode) => `Matchs ${mode}`,
  saveAria: 'Enregistrer',
  saveDisabledHint: 'Rien à enregistrer : les réglages sont ceux de la vue.',
  saveUpdateFmt: (name) => `Enregistrer dans « ${name} »`,
  saveAsHint: 'Enregistrer sous un nouveau nom',
  saveNew: 'Enregistrer sous un nouveau nom…',
  viewNameLabel: 'Nom de la vue',
  save: 'Enregistrer',
  cancel: 'Annuler',
  done: 'OK',
  viewLimit: 'Trois vues au plus : supprimez-en une d’abord.',
  renameHint: 'Renommer',
  renameAriaFmt: (name) => `Renommer la vue ${name}`,
  modeLabel: 'Utiliser pour les matchs',
  modeNone: 'Aucun',
  modes: { flag: 'à drapeau', skull: 'à crâne', vip: 'à VIP', bomb: 'à bombe', zones: 'à zones', open: 'sans objectif' },
  modeAriaFmt: (name) => `Rattacher « ${name} » à un mode de jeu`,
  deleteHint: 'Supprimer',
  deleteAriaFmt: (name) => `Supprimer la vue ${name}`,
  openingOnHint: 'Vue appliquée à l’ouverture : cliquer pour retirer',
  openingOffHint: 'Appliquer à l’ouverture d’un rejeu',
  defaultViewAriaFmt: (name) => `Vue d’ouverture : ${name}`,
  openingNote: 'L’étoile marque la vue appliquée à l’ouverture d’un rejeu. Sans étoile, le rejeu s’ouvre avec vos derniers réglages.',
  pinAddFmt: (label) => `Épingler « ${label} » à l’accès rapide`,
  pinRemoveFmt: (label) => `Retirer « ${label} » de l’accès rapide`,
  pinAddHint: 'Épingler à l’accès rapide (5 au plus)',
  pinRemoveHint: 'Retirer de l’accès rapide',
  quickAria: 'Accès rapide aux réglages',
  quickOnFmt: (label) => `${label} : activé`,
  quickOffFmt: (label) => `${label} : désactivé`,
  quickNoMatch: 'Sans objet sur ce match',
  quickNoFrame: 'Disponible au Cinéma',
  quickDisabledFmt: (label, reason) => `${label} : ${reason}`,
  colorsHint: 'Couleur du camp, ou couleur stable par joueur.',
  backgroundHint: 'L’image sous les joueurs, retenue pour toutes les cartes.',
  statusSavedFmt: (name) => `Vue « ${name} » enregistrée.`,
  statusUpdatedFmt: (name) => `Vue « ${name} » mise à jour.`,
  statusDeletedFmt: (name) => `Vue « ${name} » supprimée.`,
  statusRevertedFmt: (name) => `Vue rétablie : ${name}`,
  statusPinFull: '5 réglages au plus dans l’accès rapide : retirez-en un d’abord.',
  statusReset: 'Réglages d’usine rétablis. Vos vues et vos épingles sont conservées.',
  reset: 'Réinitialiser',
  resetHint: 'Rétablit les réglages d’usine ; vos vues et vos épingles sont gardées.',
  resetAsk: 'Remettre les réglages d’usine ?',
  resetConfirm: 'Confirmer',
} satisfies SettingsText

export const EN_SETTINGS = {
  buttonLabel: 'Settings',
  buttonDiffers: 'differ from the view',
  panelTitle: 'Replay settings',
  rubrics: {
    joueurs: { label: 'Players', hint: 'Gaze, paths, effects and life traces.' },
    carte: { label: 'Map', hint: 'Background, floor, orientation, zones, heat and the feed over the map.' },
    objets: { label: 'Objects', hint: 'Weapons, vehicles, placed equipment and mode objectives.' },
    repliques: { label: 'Voice lines', hint: 'Bubbles, feed lines and voice of the Spartans.' },
    son: { label: 'Sound', hint: 'The match sounds, by category.' },
  },
  rubricsAria: 'Sections',
  subs: { vies: 'Lives', categories: 'Categories' },
  countFmt: (on, total) => `${on} of ${total}`,
  masterAriaFmt: (rubric) => `Turn all on or off: ${rubric}`,
  searchLabel: 'Search a setting',
  resultsFmt: (n) => (n === 1 ? '1 setting' : `${n} settings`),
  noResult: 'No setting has this name.',
  reasons: {
    lives: 'This match does not carry the players’ lives.',
    forecast: 'No respawn probability for this match.',
    background: 'This map offers no background to choose.',
    mesh: 'This map has no navigation mesh.',
    orientation: 'This map does not turn.',
    zones: 'This map has no named zones.',
    heatKills: 'No death could be located in this match.',
    pads: 'This match has no weapon pad.',
    groundWeapons: 'This match has no weapon on the ground.',
    vehicles: 'This match has no vehicle.',
    placements: 'This match has no placed equipment.',
    dropped: 'This match has no dropped object.',
    objectives: 'This mode has no objective.',
    flags: 'This mode has no flag.',
    vip: 'This match has no VIP.',
    skull: 'This match has no skull carrier.',
    bomb: 'This match has no bomb.',
    chatter: 'This match has no voice lines.',
    voice: 'No voice line has a voice in this language.',
    sound: 'This replay has no sound.',
    feedObjectives: 'This match has no objective line.',
    frame: 'Available in Cinema only.',
    scene3d: 'Available in the 3D view only.',
    livesTrace: 'Turn on spawns, deaths or killers first.',
    sheet: 'Open a player’s card first.',
    parentFmt: (parent) => `Turn on “${parent}” first.`,
  },
  viewsMenuAria: 'My views',
  presetsTitle: 'Presets',
  presets: {
    complet: { label: 'Full', hint: 'Everything that is drawn or said, except life traces and heat.' },
    combat: { label: 'Combat', hint: 'Aim, shots, vehicles, objectives, deaths and killers.' },
    deplacements: { label: 'Movement', hint: 'Paths, spawns, zones and heat.' },
    objectif: { label: 'Objective', hint: 'Paths, zones, objectives and their voice lines.' },
  },
  myViewsTitle: 'My views',
  noViews: 'No saved view.',
  revertPreset: 'Back to this preset',
  revertView: 'Back to this view',
  matchesOfFmt: (mode) => `Matches ${mode}`,
  saveAria: 'Save',
  saveDisabledHint: 'Nothing to save: the settings are those of the view.',
  saveUpdateFmt: (name) => `Save into “${name}”`,
  saveAsHint: 'Save under a new name',
  saveNew: 'Save under a new name…',
  viewNameLabel: 'View name',
  save: 'Save',
  cancel: 'Cancel',
  done: 'OK',
  viewLimit: 'Three views at most: delete one first.',
  renameHint: 'Rename',
  renameAriaFmt: (name) => `Rename the view ${name}`,
  modeLabel: 'Use for matches',
  modeNone: 'None',
  modes: { flag: 'with flags', skull: 'with a skull', vip: 'with a VIP', bomb: 'with a bomb', zones: 'with zones', open: 'without objectives' },
  modeAriaFmt: (name) => `Attach “${name}” to a game mode`,
  deleteHint: 'Delete',
  deleteAriaFmt: (name) => `Delete the view ${name}`,
  openingOnHint: 'View applied when a replay opens: click to remove',
  openingOffHint: 'Apply when a replay opens',
  defaultViewAriaFmt: (name) => `Opening view: ${name}`,
  openingNote: 'The star marks the view applied when a replay opens. With no star, the replay opens with your last settings.',
  pinAddFmt: (label) => `Pin “${label}” to quick access`,
  pinRemoveFmt: (label) => `Remove “${label}” from quick access`,
  pinAddHint: 'Pin to quick access (5 at most)',
  pinRemoveHint: 'Remove from quick access',
  quickAria: 'Quick access to settings',
  quickOnFmt: (label) => `${label}: on`,
  quickOffFmt: (label) => `${label}: off`,
  quickNoMatch: 'Not applicable to this match',
  quickNoFrame: 'Available in Cinema',
  quickDisabledFmt: (label, reason) => `${label}: ${reason}`,
  colorsHint: 'The team’s colour, or a steady colour per player.',
  backgroundHint: 'The image under the players, kept for every map.',
  statusSavedFmt: (name) => `View “${name}” saved.`,
  statusUpdatedFmt: (name) => `View “${name}” updated.`,
  statusDeletedFmt: (name) => `View “${name}” deleted.`,
  statusRevertedFmt: (name) => `View restored: ${name}`,
  statusPinFull: '5 settings at most in quick access: remove one first.',
  statusReset: 'Factory settings restored. Your views and pins are kept.',
  reset: 'Reset',
  resetHint: 'Restores the factory settings; your views and pins are kept.',
  resetAsk: 'Restore the factory settings?',
  resetConfirm: 'Confirm',
} satisfies SettingsText
