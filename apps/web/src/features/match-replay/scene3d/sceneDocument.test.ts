/**
 * sceneDocument.test.ts — le document complet du bureau, fabriqué pour la scène : les champs que le document public ne
 * publie pas traversent, `damage` devient `damages` (sans les lignes sans victime), `actions` est dérivée, `shots[].o`
 * vaut 0 quand il manque.
 */
import { describe, expect, it } from 'vitest'

import { testReplayDoc } from '../test/testDoc'
import { sceneDocumentOf, type FullReplayJson } from './sceneDocument'

function raw(extra: Record<string, unknown>): FullReplayJson {
  return { ...testReplayDoc(), ...extra } as unknown as FullReplayJson
}

describe('sceneDocumentOf', () => {
  it('les champs du schéma 127 et les causes traversent tels quels', () => {
    const ammoReads = [{ slot: 1, t: 2, ms: 3, w: 4, src: 'k', mag: 5 }]
    const drawnWeapons = [{ slot: 1, t: 2, d: 3 }]
    const killCauses = [{ feedMs: 10, killer: 'x-a', class: 'melee' }]
    const doc = sceneDocumentOf(raw({ ammoReads, drawnWeapons, killCauses }))
    expect(doc.ammoReads).toEqual(ammoReads)
    expect(doc.drawnWeapons).toEqual(drawnWeapons)
    expect(doc.killCauses).toEqual(killCauses)
  })

  it('`damage` devient `damages` et écarte les lignes sans victime', () => {
    const doc = sceneDocumentOf(raw({ damage: [{ t: 1, body: 1, shield: 0, effect: 'a', slot: 4, by: 2 }, { t: 2, body: 1, shield: 0, effect: 'a' }] }))
    expect(doc.damages).toHaveLength(1)
    expect(doc.damages[0]).toMatchObject({ slot: 4, by: 2 })
  })

  it('`shots[].o` vaut 0 quand il manque et se garde quand il est là', () => {
    const doc = sceneDocumentOf(raw({ shots: [{ t: 1, x: 0, y: 0, slot: 1 }, { t: 2, x: 0, y: 0, slot: 1, o: 7 }] }))
    expect(doc.shots.map((s) => s.o)).toEqual([0, 7])
  })

  it('sans les champs complets : des listes vides, jamais undefined', () => {
    const doc = sceneDocumentOf(raw({}))
    expect(doc.ammoReads).toEqual([])
    expect(doc.drawnWeapons).toEqual([])
    expect(doc.killCauses).toEqual([])
    expect(doc.actions).toEqual([])
    expect(doc.damages).toEqual([])
  })
})
