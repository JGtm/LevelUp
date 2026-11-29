/**
 * roster.i18n.ts — LES TEXTES DES JOUEURS DANS LA COLONNE ET LA RANGÉE (fiches, sélecteur de
 * la fiche détaillée) : le contrat (`RosterText`) et ses deux langues.
 *
 * UN SOUS-DICTIONNAIRE À PART, comme `playerPanel.i18n.ts` : `fr.ts` et `en.ts` sont au plafond de
 * taille du dépôt. Servi par `REPLAY_TEXT[locale].roster` ; la parité FR/EN reste tenue par le typage
 * (`satisfies RosterText` dans chaque langue, `satisfies ReplayText` au-dessus).
 */

export interface RosterText {
  /** Le sélecteur de la fiche ouverte : passer à la fiche d'un autre joueur sans revenir au fil. */
  changePlayer: string
  /** Le bouton de caméra d'un joueur : la carte se cadre sur lui à chaque image. */
  cameraFollowFmt: (name: string) => string
  /** Le menu de la caméra de la barre compacte : son nom (aucun joueur suivi), l'entrée « personne », et le rappel de où se prend le côté de lecture. */
  camera: string
  cameraNone: string
  cameraViewpointNote: string
  /** Les deux phrases d'infobulle de la fiche : le joueur que la caméra suit, et le joueur dont on prend le point de vue (le match se lit de son côté). */
  cameraFollowed: string
  viewpointOf: string
  /** L'en-tête de la colonne F / M / A des lignes de la colonne : texte court et nom entier (infobulle). */
  colKda: string
  colKdaTitle: string
  /** Le début abrégé du compte à rebours d'une tuile ou d'une mini : « Réapp. 4,2 s ». */
  respawnShort: string
  /** La pastille d'un joueur contrôlé par l'ordinateur, et son infobulle. */
  bot: string
  botHint: string
}

export const FR_ROSTER = {
  changePlayer: 'Changer de joueur',
  cameraFollowFmt: (name) => `Caméra : suivre ${name}`,
  camera: 'Caméra',
  cameraNone: 'Aucun',
  cameraViewpointNote: "Le côté de lecture se prend depuis la fiche d'un joueur.",
  cameraFollowed: 'La caméra suit ce joueur.',
  viewpointOf: 'Le match est lu du côté de ce joueur.',
  colKda: 'F / M / A',
  colKdaTitle: 'Frags / Morts / Assistances',
  respawnShort: 'Réapp.',
  bot: 'bot',
  botHint: "Joueur contrôlé par l'ordinateur",
} satisfies RosterText

export const EN_ROSTER = {
  changePlayer: 'Change player',
  cameraFollowFmt: (name) => `Camera: follow ${name}`,
  camera: 'Camera',
  cameraNone: 'None',
  cameraViewpointNote: "The reading side is set from a player's card.",
  cameraFollowed: 'The camera follows this player.',
  viewpointOf: 'The match is read from this player’s side.',
  colKda: 'K / D / A',
  colKdaTitle: 'Kills / Deaths / Assists',
  respawnShort: 'Resp.',
  bot: 'bot',
  botHint: 'Player controlled by the computer',
} satisfies RosterText
