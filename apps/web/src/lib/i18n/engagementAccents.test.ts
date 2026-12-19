/**
 * Les textes français du manifeste Engagement s'écrivent avec leurs accents : aucun mot de la liste
 * ci-dessous ne doit y apparaître sans accent.
 */
import { describe, expect, it } from 'vitest'

import { engagementManifest } from './generated/engagement'

const UNACCENTED =
  /\b(equipes?|reel|reelle|reels|reponse|intensites?|ecart|metrique|selecteur|momentanement|reessayez|recents|observe|normalise|engage|qualite|quantite|regularite|etat|independants|necessite|deja|synchronises|ancre|base sur)\b/i

describe('manifeste Engagement — accents français', () => {
  it('aucun texte français sans ses accents', () => {
    const bad = Object.entries(engagementManifest)
      .filter(([, v]) => UNACCENTED.test(v.fr))
      .map(([k, v]) => `${k} : ${v.fr}`)
    expect(bad).toEqual([])
  })
})
