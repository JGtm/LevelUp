/**
 * Tests — LE LISSAGE ET L'OMBRAGE S'ARRÊTENT AUX RUPTURES DE HAUTEUR (`shadeRelief`).
 *
 * Un mur ou une marche sépare deux surfaces : lisser les hauteurs à travers lui, puis ombrer la pente, fait d'un
 * saut de hauteur une bande de plusieurs pixels floue. Les structures sont des aplats et leur bord un trait net d'un
 * pixel, tracé au pied de la rupture (côté bas). Ces tests fixent ce contrat sur des scènes synthétiques ; la
 * clarté de rampe et la lumière restent celles de `shading.test.ts`.
 */
import { describe, expect, it } from 'vitest'

import { heightGrey, shadeRelief } from './shading'
import { reliefImage } from './reliefScene.testutil'

const RAMP = { low: 0, high: 10 }
const MPP = 0.1
const W = 40
const H = 20
const ROW = 10

/** La clarté d'un sol plat à la hauteur `z` : celle de la rampe, sans ombrage. */
const flat = (z: number): number => Math.round(heightGrey(z, RAMP) * 255)

const at = (grey: Uint8Array, i: number, j = ROW): number => grey[j * W + i]

describe('shadeRelief : une rupture de hauteur reste nette', () => {
  const wall = () => reliefImage(W, H, (i) => ({ z: i < 20 ? 0 : 5 }))

  it('le bas et le haut d’un mur gardent la clarté plate de leur hauteur, sans bande floue', () => {
    const grey = shadeRelief(wall(), RAMP, MPP, 0)
    for (const i of [2, 10, 16, 17, 18]) expect(at(grey, i), `colonne ${i}`).toBe(flat(0))
    for (const i of [20, 21, 22, 30, 38]) expect(at(grey, i), `colonne ${i}`).toBe(flat(5))
  })

  it('le bord est un trait d’UN pixel, au pied du mur, plus sombre que le sol', () => {
    const grey = shadeRelief(wall(), RAMP, MPP, 0)
    expect(at(grey, 19)).toBeLessThan(flat(0))
    expect(at(grey, 19)).toBeGreaterThan(0)
    // Un seul pixel de large : ni son voisin bas, ni le sommet du mur ne sont sombres.
    expect(at(grey, 18)).toBe(flat(0))
    expect(at(grey, 20)).toBe(flat(5))
  })

  it('le trait suit le pied du mur sur toute sa longueur, et un coin porte un trait des deux côtés', () => {
    const block = reliefImage(W, H, (i, j) => ({ z: i >= 15 && i < 25 && j >= 5 && j < 15 ? 5 : 0 }))
    const grey = shadeRelief(block, RAMP, MPP, 0)
    for (const [i, j] of [[14, 10], [25, 10], [20, 4], [20, 15]] as const) {
      expect(grey[j * W + i], `pied en (${i}, ${j})`).toBeLessThan(flat(0))
    }
    expect(grey[10 * W + 20], 'le dessus du bloc').toBe(flat(5))
    expect(grey[10 * W + 12], 'le sol à deux pixels du pied').toBe(flat(0))
  })
})

describe('shadeRelief : le lissage ne traverse pas une rupture', () => {
  it('un pilier d’un pixel ne soulève pas ses voisins : seul le pixel du pied s’assombrit', () => {
    const pillar = reliefImage(W, H, (i, j) => ({ z: i === 20 && j === ROW ? 5 : 0 }))
    const grey = shadeRelief(pillar, RAMP, MPP, 0)
    for (const i of [15, 16, 17, 18]) expect(at(grey, i), `colonne ${i}`).toBe(flat(0))
    for (const i of [22, 23, 24]) expect(at(grey, i), `colonne ${i}`).toBe(flat(0))
    expect(at(grey, 19)).toBeLessThan(flat(0))
    expect(at(grey, 20)).toBe(flat(5))
  })

  it('un sol sans rupture garde le lissage de toujours : une pente douce est une surface continue', () => {
    const ramp = reliefImage(W, H, (i) => ({ z: i * 0.05 }))
    const grey = shadeRelief(ramp, RAMP, MPP, 0)
    for (let i = 4; i < 34; i++) {
      expect(at(grey, i + 1), `colonne ${i}`).toBeGreaterThanOrEqual(at(grey, i))
    }
  })

  it('un pixel de hauteur inconnue n’est ni une rupture ni une source de lissage', () => {
    const hole = reliefImage(W, H, (i, j) => (i === 20 && j === ROW ? null : { z: 5 }))
    const grey = shadeRelief(hole, RAMP, MPP, 0)
    expect(at(grey, 20)).toBe(0)
    expect(at(grey, 19)).toBe(flat(5))
    expect(at(grey, 21)).toBe(flat(5))
  })
})
