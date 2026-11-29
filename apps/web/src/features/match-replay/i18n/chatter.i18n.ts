/**
 * chatter.i18n.ts — LES TEXTES DES RÉPLIQUES DES SPARTANS : les réglages du panneau (bulles, icône de voix, lignes du fil,
 * voix), la ligne du fil et son nom accessible. Le contrat (`ChatterText`) et ses deux langues, comme
 * `lives.i18n.ts` : un sous-dictionnaire à part parce que `fr.ts` et `en.ts` sont au plafond de taille du dépôt.
 *
 * LES RÉPLIQUES ELLES-MÊMES ne sont pas ici : leur texte est celui du jeu, versé avec leur voix
 * (`static/sounds/halo_infinite/repliques/repliques.json`). Servi par `REPLAY_TEXT[locale].chatter` ; la parité FR/EN est tenue
 * par le typage (`satisfies ChatterText` dans chaque langue).
 */
import type { ChatterFamily } from '../model/chatterLines'

export interface ChatterText {
  /** « Répliques en bulles » : une bulle de texte sur le joueur qui parle. */
  layerBubbles: string
  layerBubblesHint: string
  /** « Icône de voix » : un haut-parleur sur le joueur qui parle. */
  layerIcon: string
  layerIconHint: string
  /** « Répliques dans le fil » : les répliques rejoignent le fil du match. */
  layerFeed: string
  layerFeedHint: string
  /** Les cinq familles : leur nom, qui sert à nommer une ligne du fil pour un lecteur d'écran. */
  family: Record<ChatterFamily, string>
  /** « Voix des répliques » : la voix se joue quand le son du rejeu est activé. */
  layerVoice: string
  layerVoiceHint: string
  /** Une réplique entre guillemets, comme la langue les écrit. */
  quote: (text: string) => string
  /** Le nom accessible d'une ligne du fil : le joueur, sa famille, ce qu'il dit. */
  feedLineAriaFmt: (player: string, family: string, text: string) => string
  /** La réplique a une voix dans la langue de l'interface (infobulle du pictogramme du fil). */
  hasVoice: string
}

export const FR_CHATTER = {
  layerBubbles: 'Répliques en bulles',
  layerBubblesHint: 'Une bulle de texte sur le joueur qui parle.',
  layerIcon: 'Icône de voix',
  layerIconHint: 'Un haut-parleur sur le joueur qui parle.',
  layerFeed: 'Répliques dans le fil',
  layerFeedHint: 'Les répliques s’ajoutent au fil ; même case que dans son filtre.',
  family: {
    enemy: 'Ennemi repéré',
    shields: 'Boucliers',
    squadDown: 'Équipier tombé',
    praise: 'Félicitations',
    other: 'Autres',
  },
  layerVoice: 'Voix des répliques',
  layerVoiceHint: 'Joue la réplique à voix haute quand le son est activé.',
  quote: (text) => `«\u00a0${text}\u00a0»`,
  feedLineAriaFmt: (player, family, text) => `${player}, ${family} : ${text}`,
  hasVoice: 'Cette réplique a une voix',
} satisfies ChatterText

export const EN_CHATTER = {
  layerBubbles: 'Spoken lines in bubbles',
  layerBubblesHint: 'A text bubble on the player who speaks.',
  layerIcon: 'Voice icon',
  layerIconHint: 'A speaker on the player who speaks.',
  layerFeed: 'Spoken lines in the feed',
  layerFeedHint: 'The lines join the feed; same box as in its filter.',
  family: {
    enemy: 'Enemy spotted',
    shields: 'Shields',
    squadDown: 'Squadmate down',
    praise: 'Praise',
    other: 'Others',
  },
  layerVoice: 'Voice of the lines',
  layerVoiceHint: 'Plays the line aloud when sound is on.',
  quote: (text) => `“${text}”`,
  feedLineAriaFmt: (player, family, text) => `${player}, ${family}: ${text}`,
  hasVoice: 'This line has a voice',
} satisfies ChatterText
