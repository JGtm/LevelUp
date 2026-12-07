/// <reference types="node" />
// @vitest-environment node
/**
 * Garde-rail — LA FEUILLE DE LA FICHE (`styles/replay-card.css`) NE FAIT QUE CE QUE LA FICHE PROMET.
 *
 * Trois choses que jsdom ne voit pas, et qu'un test de rendu laisserait passer :
 *  1. AUCUNE VALEUR DE COULEUR : la feuille ne lit que des jetons (`--ac-*`) et des variables du thème. Un hex ou une fonction de
 *     couleur y casserait la palette d'accessibilité choisie par l'utilisateur sans qu'aucun test de composant ne le dise ;
 *  2. LE MOUVEMENT RÉDUIT : un bloc `prefers-reduced-motion` coupe les animations et les transitions de toute la fiche, et
 *     pose un anneau fixe pour les deux éclats qui n'ont plus d'animation (coup reçu, coup fatal) ;
 *  3. CHAQUE ANIMATION A SES IMAGES CLÉS : un `animation: nom` sans `@keyframes nom` ne joue rien, en silence.
 */
import { readFileSync } from '@/lib/srcFs.testutil'
import { resolve } from 'node:path'

import { describe, expect, it } from 'vitest'

import { racineWeb } from '../test/featureFiles'

const CSS = readFileSync(resolve(racineWeb(), 'src/styles/replay-card.css'), 'utf8')
/** Le CSS sans ses commentaires : les phrases d'un commentaire ne sont pas des règles. */
const REGLES = CSS.replace(/\/\*[\s\S]*?\*\//g, '')

describe('garde-rail : la feuille de la fiche', () => {
  it('n’écrit aucune valeur de couleur : ni hex, ni rgb(), hsl(), oklch()', () => {
    expect(REGLES).not.toMatch(/#[0-9a-fA-F]{3,8}\b/)
    expect(REGLES).not.toMatch(/\b(rgb|rgba|hsl|hsla|oklch|oklab|lab|lch)\(/)
  })

  it('respecte le mouvement réduit : plus d’animation ni de transition sur la fiche, des anneaux fixes pour les éclats', () => {
    const bloc = /@media \(prefers-reduced-motion: reduce\) \{([\s\S]*?)\n\}/.exec(REGLES)?.[1] ?? ''
    expect(bloc).toContain('.rc, .rc *, .rc::before { animation: none !important; transition: none !important; }')
    expect(bloc).toMatch(/\.rc-fx-hit, \.rc-fx-death \{ box-shadow:/)
    expect(bloc).toContain('.rc--rep .rc-crx i { opacity: 0.7; }')
  })

  it('chaque animation nommée a ses images clés', () => {
    const utilisees = new Set([...REGLES.matchAll(/animation(?:-name)?:\s*([a-z][\w-]*)/g)].map((m) => m[1]))
    const definies = new Set([...REGLES.matchAll(/@keyframes ([\w-]+)/g)].map((m) => m[1]))
    // Les mots-clés de l'écriture abrégée ne sont pas des noms d'animation.
    for (const motCle of ['none', 'infinite', 'linear', 'ease', 'ease-in', 'ease-out', 'ease-in-out']) utilisees.delete(motCle)
    for (const nom of utilisees) expect(definies.has(nom), nom).toBe(true)
    expect(definies.size).toBeGreaterThan(10)
  })

  it('les croix du champ de réparation passent sous les boutons d’action : aucun effet ne recouvre un bouton', () => {
    const boutons = /\.rc-act button\s*\{([^}]*)\}/.exec(REGLES)?.[1] ?? ''
    expect(boutons).toMatch(/position:\s*relative/)
    expect(boutons).toMatch(/z-index:\s*1\b/)
    const croix = /\.rc-crx\s*\{([^}]*)\}/.exec(REGLES)?.[1] ?? ''
    expect(croix).not.toMatch(/z-index/)
  })

  it('la couleur du camp ne vient que de la variable que la fiche pose, jamais d’un jeton de camp écrit ici', () => {
    expect(REGLES).not.toMatch(/--ac-team-(ally|enemy)/)
    expect(REGLES).toContain('background: var(--rc-camp)')
  })
})
