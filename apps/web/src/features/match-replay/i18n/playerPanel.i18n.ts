/**
 * playerPanel.i18n.ts — LES TEXTES DU PANNEAU DE JOUEUR (lot 4 du plan « maquettes du rejeu »)
 * et ceux des actions des tuiles : le contrat (`PlayerPanelText`) et ses deux langues. Un clic sur une fiche ouvre
 * la fiche du joueur : une fenêtre au Cinéma, la colonne entière au Standard. Suivre et l'œil
 * (Masquer / Afficher) sont sur les tuiles et les lignes ; « Seul » est dans la fiche.
 *
 * UN SOUS-DICTIONNAIRE À PART : `fr.ts` et `en.ts` sont au plafond de taille du dépôt, et ces textes
 * forment un tout (le panneau). Ils sont servis par `ReplayText.playerPanel`, donc par
 * `REPLAY_TEXT[locale].playerPanel` : la parité FR/EN reste tenue par le typage (`satisfies
 * PlayerPanelText` dans chaque langue, `satisfies ReplayText` au-dessus).
 */

/** Les actions d'une tuile ou d'une ligne : Suivre, l'œil, et « Tout afficher » en tête de la colonne. */
interface PlayerTileText {
  /** Le titre de l'infobulle de chaque geste ; il sert aussi d'intitulé de la liste « Caméra : suivre » du menu de caméra. */
  follow: string
  unfollow: string
  hide: string
  show: string
  /** Le nom accessible de chaque bouton, avec le nom du joueur. */
  followLabelFmt: (name: string) => string
  unfollowLabelFmt: (name: string) => string
  hideLabelFmt: (name: string) => string
  showLabelFmt: (name: string) => string
  /** La phrase de l'infobulle, sous son titre. */
  followHintFmt: (name: string) => string
  unfollowHint: string
  hideHintFmt: (name: string) => string
  showHintFmt: (name: string) => string
  /** La mention écrite sur la tuile ou la ligne d'un joueur masqué. */
  hiddenMention: string
  /** « Tout afficher », en tête de la colonne et de la rangée des équipes quand un joueur est masqué. */
  showAll: string
}

/** « Seul » de la fiche : son libellé et son infobulle, au repos et actif. */
interface PlayerSoloText {
  label: string
  labelActive: string
  hint: string
  hintActive: string
}

export interface PlayerPanelText {
  /** La croix de la fiche en fenêtre (Cinéma) : son nom accessible et son infobulle. */
  close: string
  /** Le nom accessible du panneau d'un joueur. */
  labelFmt: (name: string) => string
  /** Le nom accessible d'une fiche devenue bouton : ce que le clic ouvre. */
  cardOpenFmt: (name: string) => string
  /** Les actions des tuiles et des lignes. */
  tile: PlayerTileText
  /** « Seul », dans la fiche. */
  solo: PlayerSoloText
  /**
   * « Lire de son côté », dans la fiche : la commande du point de vue. La barre de caméra ne propose que « Suivre » ;
   * le côté de lecture se prend d'ici (ou depuis la frise). Chaque infobulle est UNE phrase : `hint` dit la différence
   * avec « Suivre », `hintCurrent` dit pourquoi la commande est grisée sur le joueur déjà lu, `readFromFmt` est la mention posée sur la carte.
   */
  viewpoint: { label: string; hint: string; hintCurrent: string; readFromFmt: (name: string) => string }
  /** Le sélecteur de joueurs de la rangée d'identité : les deux flèches et le nom de la liste des deux équipes. */
  picker: { previous: string; next: string; list: string }
  /** La fiche du cadre Standard : le retour à la colonne des équipes (et du fil), le titre de l'extrait du fil et son lien. */
  backToTeams: string
  extractTitle: string
  fullFeed: string
}

export const FR_PLAYER_PANEL = {
  close: 'Fermer',
  labelFmt: (name) => `Fiche de ${name}`,
  cardOpenFmt: (name) => `Ouvrir la fiche de ${name}`,
  tile: {
    follow: 'Caméra : suivre',
    unfollow: 'Ne plus suivre',
    hide: 'Masquer',
    show: 'Afficher',
    followLabelFmt: (name) => `Suivre ${name} (caméra)`,
    unfollowLabelFmt: (name) => `Ne plus suivre ${name} (caméra)`,
    hideLabelFmt: (name) => `Masquer ${name}`,
    showLabelFmt: (name) => `Afficher ${name}`,
    followHintFmt: (name) => `La caméra cadre la carte sur ${name}.`,
    unfollowHint: 'La carte revient en vue entière.',
    hideHintFmt: (name) => `Retire ${name} de la carte : pion, traînée, nom.`,
    showHintFmt: (name) => `${name} réapparaît sur la carte.`,
    hiddenMention: 'masqué',
    showAll: 'Tout afficher',
  },
  solo: {
    label: 'Seul',
    labelActive: 'Tout réafficher',
    hint: "Masque tous les autres joueurs. L'œil d'une tuile en réaffiche un.",
    hintActive: 'Réaffiche tous les joueurs.',
  },
  viewpoint: {
    label: 'Lire de son côté',
    hint: 'Lit le match de son côté (couleurs, frise, statistiques) ; Suivre ne fait que cadrer la caméra.',
    hintCurrent: 'Le match se lit déjà de son côté.',
    readFromFmt: (name) => `Lu du côté de ${name}`,
  },
  picker: { previous: 'Joueur précédent', next: 'Joueur suivant', list: 'Joueurs' },
  backToTeams: 'Équipes',
  extractTitle: 'Éliminations',
  fullFeed: 'Fil complet',
} satisfies PlayerPanelText

export const EN_PLAYER_PANEL = {
  close: 'Close',
  labelFmt: (name) => `${name}'s card`,
  cardOpenFmt: (name) => `Open ${name}'s card`,
  tile: {
    follow: 'Camera: follow',
    unfollow: 'Stop following',
    hide: 'Hide',
    show: 'Show',
    followLabelFmt: (name) => `Follow ${name} (camera)`,
    unfollowLabelFmt: (name) => `Stop following ${name} (camera)`,
    hideLabelFmt: (name) => `Hide ${name}`,
    showLabelFmt: (name) => `Show ${name}`,
    followHintFmt: (name) => `The camera frames the map on ${name}.`,
    unfollowHint: 'The map goes back to the full view.',
    hideHintFmt: (name) => `Removes ${name} from the map: marker, trail, name.`,
    showHintFmt: (name) => `${name} reappears on the map.`,
    hiddenMention: 'hidden',
    showAll: 'Show all',
  },
  solo: {
    label: 'Solo',
    labelActive: 'Show all',
    hint: "Hides every other player. A tile's eye shows one again.",
    hintActive: 'Shows every player again.',
  },
  viewpoint: {
    label: 'Read from their side',
    hint: 'Reads the match from their side (colours, timeline, stats); Follow only frames the camera.',
    hintCurrent: 'The match is already read from their side.',
    readFromFmt: (name) => `Read from ${name}'s side`,
  },
  picker: { previous: 'Previous player', next: 'Next player', list: 'Players' },
  backToTeams: 'Teams',
  extractTitle: 'Kills',
  fullFeed: 'Full feed',
} satisfies PlayerPanelText
