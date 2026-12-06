/**
 * clipWindow.test.ts — les règles de durée d'un clip (C.0, tranché le 2026-12-02), sur un document
 * inventé : un pas de 100 ms (10 images par seconde) rend les instants lisibles, une image = 0,1 s.
 */
import { describe, expect, it } from 'vitest'

import { CLIP_MAX_MS, CLIP_MIN_MS, clipSecondsOf } from '@/lib/highlights/clipDuration'

import { CLIP_DEATH_TAIL_MS, clipWindow, type ClipMoment, type ClipWindowDoc } from './clipWindow'

const POV = '1000000000000001'
const OTHER = '1000000000000002'

/** Un document de 120 s (1200 images) ; `deaths` : les instants (s) où le joueur POV est éliminé. */
function doc(deaths: number[] = [], extra: ClipWindowDoc['eliminations'] = []): ClipWindowDoc {
  return {
    frameIntervalMs: 100,
    frameCount: 1200,
    eliminations: [...deaths.map((s) => ({ t: s * 10, victim: POV })), ...extra],
  }
}

/** Un moment dont les bornes et les actes sont donnés en secondes. */
function moment(startS: number, endS: number, actsS: number[] = []): ClipMoment {
  return { startFrame: startS * 10, endFrame: endS * 10, acts: actsS.map((s) => ({ frame: s * 10 })) }
}

describe('constantes tranchées en C.0', () => {
  it('de 8 à 20 s, arrêt 1,5 s après la mort', () => {
    expect(CLIP_MIN_MS).toBe(8000)
    expect(CLIP_MAX_MS).toBe(20000)
    expect(CLIP_DEATH_TAIL_MS).toBe(1500)
  })
})

describe('clipWindow — bornes de 8 à 20 s', () => {
  it('laisse intact un moment de 10 s', () => {
    const w = clipWindow(moment(30, 40, [35]), doc(), POV)
    expect([w.startMs, w.endMs, w.durationMs]).toEqual([30000, 40000, 10000])
    expect([w.windowed, w.extended, w.cutByDeath]).toEqual([false, false, false])
  })

  it('allonge un moment court à 8 s, à parts égales avant et après', () => {
    const w = clipWindow(moment(30, 33, [31]), doc(), POV)
    expect([w.startMs, w.endMs, w.durationMs]).toEqual([27500, 35500, 8000])
    expect(w.extended).toBe(true)
  })

  it('reporte sur l’autre côté ce que le début du match refuse', () => {
    const w = clipWindow(moment(1, 4, [2]), doc(), POV)
    expect([w.startMs, w.endMs, w.durationMs]).toEqual([0, 8000, 8000])
  })

  it('reporte sur le début ce que la fin du document refuse', () => {
    const w = clipWindow(moment(116, 119, [117]), doc(), POV)
    expect(w.endMs).toBe(119900)
    expect(w.startMs).toBe(111900)
    expect(w.durationMs).toBe(8000)
  })

  it('rend la fenêtre telle quelle quand le document ne permet pas 8 s', () => {
    const court: ClipWindowDoc = { frameIntervalMs: 100, frameCount: 50, eliminations: [] }
    const w = clipWindow(moment(1, 3), court, POV)
    expect([w.startMs, w.endMs]).toEqual([0, 4900])
    expect(w.durationMs).toBeLessThan(CLIP_MIN_MS)
  })

  it('range des bornes croisées dans l’ordre', () => {
    const w = clipWindow(moment(40, 30, [35]), doc(), POV)
    expect([w.startMs, w.endMs]).toEqual([30000, 40000])
  })

  it('porte aussi les bornes en images du document', () => {
    const w = clipWindow(moment(30, 40, [35]), doc(), POV)
    expect([w.startFrame, w.endFrame]).toEqual([300, 400])
  })
})

describe('clipWindow — un moment de plus de 20 s garde ses 20 s les mieux notées', () => {
  it('prend la fenêtre qui contient le plus d’actes, pas le début', () => {
    // Moment de 10 à 40 s ; trois actes serrés vers 32 s, un seul au début.
    const w = clipWindow(moment(10, 40, [12, 30, 32, 34]), doc(), POV)
    expect(w.durationMs).toBe(CLIP_MAX_MS)
    expect(w.windowed).toBe(true)
    expect(w.startMs).toBeGreaterThanOrEqual(14000)
    expect(w.startMs + CLIP_MAX_MS).toBeLessThanOrEqual(40000)
    expect(w.startMs).toBeLessThanOrEqual(30000)
  })

  it('à égalité, garde la plus précoce', () => {
    const w = clipWindow(moment(10, 40, [20, 30]), doc(), POV)
    expect(w.startMs).toBeLessThanOrEqual(20000)
    expect(w.startMs).toBeGreaterThanOrEqual(10000)
    expect(w.windowed).toBe(true)
  })

  it('sans acte, garde le début du moment', () => {
    const w = clipWindow(moment(10, 40), doc(), POV)
    expect([w.startMs, w.endMs]).toEqual([10000, 30000])
  })
})

describe('clipWindow — arrêt 1,5 s après la mort du joueur suivi', () => {
  it('coupe la fin 1,5 s après la mort qui suit le dernier acte', () => {
    const w = clipWindow(moment(5, 15, [8, 12]), doc([13]), POV)
    expect(w.endMs).toBe(14500)
    expect(w.cutByDeath).toBe(true)
    expect(w.durationMs).toBe(9500)
  })

  it('ne coupe pas quand la mort est plus loin que la fin du moment', () => {
    const w = clipWindow(moment(5, 15, [8, 12]), doc([40]), POV)
    expect(w.endMs).toBe(15000)
    expect(w.cutByDeath).toBe(false)
  })

  it('ignore une mort au milieu de la série : le clip la montre et continue', () => {
    const w = clipWindow(moment(5, 17, [6, 10, 12]), doc([8]), POV)
    expect(w.endMs).toBe(17000)
    expect(w.cutByDeath).toBe(false)
  })

  it('ne tient pas compte de la mort d’un autre joueur', () => {
    const autre = [{ t: 130, victim: OTHER }]
    const w = clipWindow(moment(5, 15, [8, 12]), doc([], autre), POV)
    expect(w.endMs).toBe(15000)
  })

  it('sans joueur suivi, ne coupe rien', () => {
    const w = clipWindow(moment(5, 15, [8, 12]), doc([13]), null)
    expect(w.endMs).toBe(15000)
  })

  it('remonte le début plutôt que de montrer au-delà de la mort quand la coupe raccourcit trop', () => {
    // Acte à 10 s, mort à 10,5 s, moment de 6 s : fin plafonnée à 12 s, 8 s exigées.
    const w = clipWindow(moment(8, 14, [10]), doc([10.5]), POV)
    expect(w.endMs).toBe(12000)
    expect(w.startMs).toBe(4000)
    expect(w.durationMs).toBe(8000)
    expect(w.cutByDeath).toBe(true)
  })

  it('l’allongement d’un moment court ne dépasse pas la mort plus 1,5 s', () => {
    const w = clipWindow(moment(30, 33, [32]), doc([33]), POV)
    expect(w.endMs).toBe(34500)
    expect(w.durationMs).toBe(8000)
    expect(w.startMs).toBe(26500)
  })
})

describe('clipWindow et la durée affichée', () => {
  it('la page de rendu produit la durée que les colonnes « Clip » affichent (sans mort, au milieu du film)', () => {
    for (const lengthS of [0.5, 3, 5, 8, 12, 20, 25, 30, 60]) {
      const w = clipWindow(moment(40, 40 + lengthS, [41]), doc(), POV)
      const shown = clipSecondsOf({ start_replay_ms: 40_000, end_replay_ms: 40_000 + lengthS * 1000 })
      expect(w.durationMs, `moment de ${lengthS} s`).toBe(shown * 1000)
    }
  })
})

describe('clipWindow — marge d’avant d’un clutch ou d’un objectif (D-9)', () => {
  const avec = (kind: string, startS: number, endS: number, acts: number[]): ClipMoment => ({ ...moment(startS, endS, acts), kind })

  it('commence 3 s plus tôt pour un clutch', () => {
    const w = clipWindow(avec('clutch', 30, 42, [40]), doc(), POV)
    expect([w.startMs, w.endMs, w.durationMs]).toEqual([27000, 42000, 15000])
    expect(w.extended).toBe(true)
  })

  it('commence 3 s plus tôt pour un objectif', () => {
    const w = clipWindow(avec('objective', 30, 42, [40]), doc(), POV)
    expect(w.startMs).toBe(27000)
  })

  it('ne touche pas une série', () => {
    const w = clipWindow(avec('series', 30, 42, [40]), doc(), POV)
    expect([w.startMs, w.endMs]).toEqual([30000, 42000])
  })

  it('reste à 20 s au plus : la marge se réduit à la place restante', () => {
    const w = clipWindow(avec('clutch', 30, 48, [46]), doc(), POV)
    expect([w.startMs, w.endMs, w.durationMs]).toEqual([28000, 48000, 20000])
  })

  it('ne dépasse pas le début du film', () => {
    const w = clipWindow(avec('clutch', 1, 13, [12]), doc(), POV)
    expect(w.startMs).toBe(0)
  })

  it('complète un moment court en prenant l’avant d’abord, jusqu’à 8 s', () => {
    const w = clipWindow(avec('clutch', 30, 33, [32]), doc(), POV)
    expect(w.durationMs).toBe(8000)
    expect(w.startMs).toBeLessThan(27000)
    expect(w.endMs).toBeGreaterThanOrEqual(33000)
  })

  it('la mort du joueur suivi coupe toujours la fin', () => {
    const w = clipWindow(avec('clutch', 30, 42, [40]), doc([40.5]), POV)
    expect(w.endMs).toBe(42000)
    expect(w.startMs).toBe(27000)
  })

  it('la durée rendue égale la durée affichée pour un clutch', () => {
    for (const lengthS of [3, 8, 12, 17, 25]) {
      const w = clipWindow(avec('clutch', 60, 60 + lengthS, [61]), doc(), POV)
      const shown = clipSecondsOf({ start_replay_ms: 60_000, end_replay_ms: 60_000 + lengthS * 1000, kind: 'clutch' })
      expect(w.durationMs, `moment de ${lengthS} s`).toBe(shown * 1000)
    }
  })
})
