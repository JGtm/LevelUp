/**
 * ficheTone.ts — LE TON D'UNE VALEUR D'UNE PAIRE OPPOSÉE de la fiche (infligés / subis, boucliers brisés / recharges et leur
 * différentiel, némésis / souffre-douleur), sans React : favorable (vert), défavorable (rouge), égalité (bleu), par les jetons
 * `divergent-*` que la palette choisie suit. La couleur ne sert QUE ces paires : tout le reste de la fiche est neutre.
 */
import { tokenCssVar, type SemanticToken } from '@/lib/accessibility/semantic-tokens'

/** Le ton d'une valeur d'une paire opposée : favorable, défavorable, ou égalité. */
export type Tone = 'positive' | 'negative' | 'neutral'

const TONE_TOKEN: Record<Tone, SemanticToken> = {
  positive: 'divergent-pos',
  negative: 'divergent-neg',
  neutral: 'divergent-neutral',
}

/** L'encre d'un ton, en jeton sémantique (la palette choisie la suit). */
export function toneInk(tone: Tone): string {
  return tokenCssVar(TONE_TOKEN[tone])
}

/** Le ton d'un nombre signé : positif vert, négatif rouge, zéro bleu. */
export function signTone(n: number): Tone {
  return n > 0 ? 'positive' : n < 0 ? 'negative' : 'neutral'
}

/** Les tons d'une paire infligé / subi : vert et rouge, ou bleu des deux côtés quand les deux se valent. */
export function pairTones(favorable: number, unfavorable: number): [Tone, Tone] {
  return favorable === unfavorable ? ['neutral', 'neutral'] : ['positive', 'negative']
}
