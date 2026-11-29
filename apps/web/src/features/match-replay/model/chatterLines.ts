/**
 * chatterLines.ts — LES RÉPLIQUES DES SPARTANS d'un match : lesquelles s'affichent et à quelle famille elles appartiennent. Logique pure ; les libellés
 * vivent dans `i18n/chatter.i18n.ts`.
 *
 * CE QUI S'AFFICHE. Une ligne du document (`chatter[]`) devient une réplique affichable quand le décodeur la NOMME (`name`
 * absent = build dont la disposition n'est pas mesurée : ni affichée ni comptée comme manquante), qu'elle a un joueur qui parle
 * (un bot, ou une unité sans piste, n'a pas de pion où la poser ni de ligne à son nom), et que son son est dans la table des
 * répliques PARLÉES (les cris de bouclier percé, d'atterrissage ou de recul n'y sont pas : décision du 2026-11-24).
 * La clé du texte est l'identifiant du son, jamais l'indice de réplique : il change de sens d'un build à l'autre.
 *
 * LA FAMILLE se lit sur le NOM que le film donne à CETTE réplique, pas sur son son : un son sort parfois sous un autre nom
 * (9 % des répliques du parc). Cinq familles, premier critère qui correspond : elles nomment la ligne (nom accessible).
 */
import type { Locale } from '@/lib/i18n/locale'
import { pickText } from '@/lib/i18n/pickText'

import { chatterLanguage, chatterVoiceStem, type ChatterTable } from './chatterTable'
import { ownershipShown, partyOf, type HiddenPlayers } from './playerPanelLogic'

/** Les familles d'une réplique : ennemi repéré, bouclier, équipier tombé, félicitation, le reste. */
export type ChatterFamily = 'enemy' | 'shields' | 'squadDown' | 'praise' | 'other'

/**
 * La famille d'un nom court de réplique (`seeingenemynearby`, `shieldsdepleted`…), premier critère qui correspond :
 * un ennemi repéré (`seeingenemy…`), un bouclier (le nom dit `shields`), un équipier tombé (`lamentsquaddeath…`), une
 * félicitation (`praise…`), tout le reste.
 */
export function chatterFamilyOf(name: string): ChatterFamily {
  if (name.startsWith('seeingenemy')) return 'enemy'
  if (name.includes('shields')) return 'shields'
  if (name.startsWith('lamentsquaddeath')) return 'squadDown'
  if (name.startsWith('praise')) return 'praise'
  return 'other'
}

/** Une réplique affichable. */
export interface ChatterLine {
  /** Clé stable de rendu : le rang de la ligne dans le document. */
  key: string
  /** L'image du film (axe de `Point.T`) où le message est écrit. */
  frame: number
  /** Le joueur qui parle (xuid du document). */
  xuid: string
  /** L'identifiant du son : la clé de la table. */
  sound: string
  family: ChatterFamily
  /** Le texte, dans la langue des répliques (celle de l'interface, à défaut l'anglais). */
  text: string
  /** Le stem du fichier de voix dans cette même langue, ou `null` quand elle n'est pas versée. */
  voice: string | null
}

/** Une ligne du document, réduite à ce que la lecture a besoin d'y voir. */
export interface ChatterSource {
  t: number
  player?: string
  sound?: string
  name?: string
}

/** Les répliques affichables d'un match, dans l'ordre du film. */
export function buildChatterLines(
  chatter: readonly ChatterSource[],
  table: ChatterTable,
  locale: Locale,
): ChatterLine[] {
  const lines: ChatterLine[] = []
  chatter.forEach((c, index) => {
    if (!c.name || !c.player || !c.sound) return
    const entry = table.get(c.sound)
    if (!entry) return
    const language = chatterLanguage(entry, locale)
    if (language === null) return
    lines.push({
      key: `chatter-${index}`,
      frame: c.t,
      xuid: c.player,
      sound: c.sound,
      family: chatterFamilyOf(c.name),
      text: pickText(entry.texte, locale),
      voice: entry.audio.includes(language) ? chatterVoiceStem(c.sound, language) : null,
    })
  })
  return lines
}

/**
 * Le prédicat qui dit si la réplique d'un joueur se montre : une réplique est à son joueur, elle suit les joueurs masqués
 * (« Seul » masque tous les autres) comme tout ce qui appartient à quelqu'un. `null` sans joueur masqué : tout se montre.
 */
export function chatterShownFor(hidden: HiddenPlayers | null): ((line: Pick<ChatterLine, 'xuid'>) => boolean) | null {
  const shown = ownershipShown(hidden)
  if (!shown) return null
  return (line) => {
    const party = partyOf(undefined, line.xuid)
    return party === null || shown([party])
  }
}
