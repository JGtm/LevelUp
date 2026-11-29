import { describe, expect, it } from 'vitest'

import {
  CHATTER_FADE_IN_MS,
  CHATTER_FADE_OUT_MS,
  CHATTER_LIFE_MS,
  CHATTER_MIN_SCREEN_MS,
  chatterAlpha,
  chatterLifeMs,
  liveChatter,
} from './chatterBubbles'
import type { ChatterLine } from './chatterLines'

describe('chatterAlpha', () => {
  it('fond en 0,15 s, tient, puis sort en 0,5 s ; rien avant ni après sa vie de 2,6 s', () => {
    const L = CHATTER_LIFE_MS
    expect(chatterAlpha(-1, L, false)).toBe(0)
    expect(chatterAlpha(0, L, false)).toBe(0)
    expect(chatterAlpha(CHATTER_FADE_IN_MS / 2, L, false)).toBeCloseTo(0.5)
    expect(chatterAlpha(1000, L, false)).toBe(1)
    expect(chatterAlpha(L - CHATTER_FADE_OUT_MS / 2, L, false)).toBeCloseTo(0.5)
    expect(chatterAlpha(L, L, false)).toBe(0)
    expect(chatterAlpha(L + 1, L, false)).toBe(0)
  })

  it('la sortie se cale sur la fin de la vie donnée', () => {
    expect(chatterAlpha(4000 - CHATTER_FADE_OUT_MS / 2, 4000, false)).toBeCloseTo(0.5)
    expect(chatterAlpha(3000, 4000, false)).toBe(1)
  })

  it('sans fondu en mouvement réduit : pleine pendant toute sa vie', () => {
    expect(chatterAlpha(0, CHATTER_LIFE_MS, true)).toBe(1)
    expect(chatterAlpha(CHATTER_LIFE_MS - 10, CHATTER_LIFE_MS, true)).toBe(1)
    expect(chatterAlpha(CHATTER_LIFE_MS + 1, CHATTER_LIFE_MS, true)).toBe(0)
  })
})

function line(frame: number, xuid: string, key = `k${frame}${xuid}`): ChatterLine {
  return { key, frame, xuid, sound: 's', family: 'enemy', text: key, voice: null, count: 1 }
}

describe('liveChatter', () => {
  const FRAME_MS = 100 // 26 images = 2,6 s
  const lines = [line(10, 'a'), line(20, 'a'), line(25, 'b'), line(90, 'a')]

  it('ne montre que ce qui est dit, encore dans sa vie, une bulle par joueur (la plus récente)', () => {
    const live = liveChatter(lines, 30, FRAME_MS, false)
    expect(live.map((l) => l.line.key).sort()).toEqual(['k20a', 'k25b'])
  })

  it("n'a rien avant la première réplique ni longtemps après", () => {
    expect(liveChatter(lines, 5, FRAME_MS, false)).toEqual([])
    expect(liveChatter(lines, 60, FRAME_MS, false)).toEqual([])
  })

  it("compte l'âge en temps de FILM : à vitesse 1 (par défaut), la durée d'une image est la seule horloge", () => {
    // Réplique à l'image 10, image de 100 ms : à l'image 35 elle a 2 500 ms de film (encore dans sa vie de 2 600 ms), à 37 elle n'est plus.
    expect(liveChatter(lines, 35, FRAME_MS, false).map((l) => l.line.key)).toContain('k25b')
    expect(liveChatter([line(10, 'a')], 35, FRAME_MS, false)).toHaveLength(1)
    expect(liveChatter([line(10, 'a')], 37, FRAME_MS, false)).toHaveLength(0)
    expect(liveChatter([line(10, 'a')], 37, FRAME_MS, false, 1)).toHaveLength(0)
  })

  it('de 0,5× à 2× la bulle suit le film : sa vie reste de 2,6 s de film, donc 5,2 s, 2,6 s et 1,3 s à l’écran', () => {
    for (const speed of [0.5, 1, 2]) {
      expect(chatterLifeMs(speed)).toBe(CHATTER_LIFE_MS)
      // 26 images de 100 ms : encore vivante à l'image 35 (2,5 s de film), éteinte à l'image 37 (2,7 s), quelle que soit la vitesse.
      expect(liveChatter([line(10, 'a')], 35, FRAME_MS, false, speed)).toHaveLength(1)
      expect(liveChatter([line(10, 'a')], 37, FRAME_MS, false, speed)).toHaveLength(0)
    }
  })

  it('jamais moins d’une seconde à l’écran, à aucune vitesse où la bulle s’affiche', () => {
    for (const speed of [0.25, 0.5, 1, 1.5, 2]) {
      expect(chatterLifeMs(speed) / speed).toBeGreaterThanOrEqual(CHATTER_MIN_SCREEN_MS)
    }
    // Le plancher protège aussi une vitesse intermédiaire que la liste des réglages n'offre pas : 1 s d'écran = 1 s x vitesse de film.
    expect(chatterLifeMs(4)).toBe(4000)
  })

  it('au-delà de 2× (à 4×) AUCUNE bulle sur la carte, comme les voix : les répliques restent dans le fil', () => {
    for (const speed of [2.01, 4, 8]) {
      expect(liveChatter(lines, 30, FRAME_MS, false, speed)).toEqual([])
      expect(liveChatter([line(10, 'a')], 12, FRAME_MS, false, speed)).toEqual([])
    }
    expect(liveChatter([line(10, 'a')], 12, FRAME_MS, false, 2)).toHaveLength(1)
  })

  it('une vitesse illisible vaut 1×', () => {
    for (const speed of [0, NaN, -1]) {
      expect(liveChatter(lines, 30, FRAME_MS, false, speed)).toEqual(liveChatter(lines, 30, FRAME_MS, false))
    }
  })

  it('une seule bulle par joueur : la nouvelle réplique remplace l’ancienne', () => {
    const live = liveChatter([line(10, 'a', 'vieille'), line(20, 'a', 'neuve')], 30, FRAME_MS, false, 2)
    expect(live.map((l) => l.line.key)).toEqual(['neuve'])
  })

  it('porte le fondu de chaque bulle', () => {
    const [b] = liveChatter([line(10, 'a')], 10, FRAME_MS, false)
    expect(b).toBeUndefined() // âge 0 : opacité 0, pas encore visible
    const [c] = liveChatter([line(10, 'a')], 11, FRAME_MS, false)
    expect(c.alpha).toBe(0.6666666666666666)
  })
})
