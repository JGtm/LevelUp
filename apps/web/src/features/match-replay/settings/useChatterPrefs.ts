/**
 * useChatterPrefs — LES RÉGLAGES DES RÉPLIQUES des Spartans : trois interrupteurs d'affichage (bulle de texte, icône de voix,
 * répliques dans le fil). Chacun est une préférence persistée (`replayPreferences.ts`) lue au montage ; `useReplaySettings` en
 * reprend l'objet tel quel, et les lecteurs hors du panneau (le fil, ses cases) rappellent ce hook : les abonnés d'une clé font
 * bouger toutes ses copies ensemble (`usePersistedFlag`).
 *
 * TOUT EST ALLUMÉ PAR DÉFAUT, et toutes les répliques s'affichent : ni choix de familles ni fréquence (retirés le
 * 2026-11-29). Les affichages sont complets et leurs interrupteurs sont des réglages offerts au lecteur (CLAUDE.md n°11). La
 * voix est une catégorie du son (`useReplaySound`) : elle ne joue que si le son du rejeu est activé, et le son reste coupé par
 * défaut.
 *
 * AUCUN RÉGLAGE DE LANGUE : texte et voix suivent la langue de l'interface (`model/chatterTable.ts`).
 */
import { usePersistedFlag } from './usePersistedFlag'

const SHOW_BUBBLES_KEY = 'replay-show-chatter-bubbles'
const SHOW_ICON_KEY = 'replay-show-chatter-icon'
const SHOW_FEED_KEY = 'replay-show-chatter-feed'

export interface ChatterPrefs {
  /** Une bulle de texte sur le joueur qui parle. */
  showBubbles: boolean
  toggleBubbles: () => void
  /** Une icône de voix sur le joueur qui parle (quand sa réplique a une voix dans la langue). */
  showIcon: boolean
  toggleIcon: () => void
  /** Les répliques rejoignent le fil du match. */
  showFeed: boolean
  toggleFeed: () => void
}

export function useChatterPrefs(): ChatterPrefs {
  const [showBubbles, toggleBubbles] = usePersistedFlag(SHOW_BUBBLES_KEY, true)
  const [showIcon, toggleIcon] = usePersistedFlag(SHOW_ICON_KEY, true)
  const [showFeed, toggleFeed] = usePersistedFlag(SHOW_FEED_KEY, true)
  return { showBubbles, toggleBubbles, showIcon, toggleIcon, showFeed, toggleFeed }
}
