/**
 * Tests — À QUI REVIENT UNE POSE D'ÉQUIPEMENT : la même règle que le décodeur.
 *
 * Le décodeur (`usageOwners.atOrJustBefore`, brique du film) crédite une pose déployée à la vie qui couvre son
 * image, À DÉFAUT à la vie qui vient de s'achever sur ce slot, à défaut encore à la première vie du slot. Le total
 * que le site recalcule (page du match, lecture à l'instant) doit donner le même « utilisé » que celui que le
 * décodeur écrit pour les Sessions : un mur posé juste après la mort de son poseur est à son poseur, jamais à
 * personne ni au joueur qui reprend le slot.
 */
import { describe, expect, it } from 'vitest'

import type { ReplayDocument } from '@/lib/api/types'

import { buildEquipmentUsage } from './equipmentUsageLogic'
import { SB, temoin, vie } from '../test/equipmentUsageFixtures'

/** Le panneau du mur : la seule pose que le bilan compte pour un mur déployé. */
const PANNEAU_DU_MUR = '0x528fce46'

function murPoseA(owner: number, t0: number) {
  return { family: 'wall', origin: 'deployed', owner, id: PANNEAU_DU_MUR, t0, t1: t0 + 10, x: 0, y: 0 }
}

/** Les murs déployés comptés pour chaque joueur du témoin. */
function mursParJoueur(doc: ReturnType<typeof temoin>): Map<string, number> {
  const u = buildEquipmentUsage(doc, SB)
  return new Map(u.byPlayer.map((r) => [r.name, r.deployed.wall ?? 0]))
}

describe('une pose déployée est à la vie qui couvre l’image, ou qui vient de s’achever', () => {
  it('posée dans la vie du poseur : à lui', () => {
    const doc = temoin({
      tracks: [vie(1, 'a1', 0, 50), vie(2, 'a2', 0, 150)],
      equipmentPlacements: [murPoseA(1, 30)],
    } as Partial<ReplayDocument>)
    expect(mursParJoueur(doc).get('Alpha')).toBe(1)
  })

  it('posée après la fin de la vie du poseur : à lui, pas à personne', () => {
    const doc = temoin({
      tracks: [vie(1, 'a1', 0, 50), vie(2, 'a2', 0, 150)],
      equipmentPlacements: [murPoseA(1, 52)],
    } as Partial<ReplayDocument>)
    const murs = mursParJoueur(doc)
    expect(murs.get('Alpha')).toBe(1)
    expect(murs.get('Bravo')).toBe(0)
  })

  it('posée entre deux vies d’un slot repris : à la vie qui vient de s’achever, pas à celle qui commence', () => {
    const doc = temoin({
      tracks: [vie(1, 'a1', 0, 50), vie(1, 'a2', 80, 150)],
      equipmentPlacements: [murPoseA(1, 60)],
    } as Partial<ReplayDocument>)
    const murs = mursParJoueur(doc)
    expect(murs.get('Alpha')).toBe(1)
    expect(murs.get('Bravo')).toBe(0)
  })

  it('posée avant la première vie du slot : à la première vie, comme le décodeur', () => {
    const doc = temoin({
      tracks: [vie(1, 'a1', 20, 50), vie(1, 'a2', 80, 150)],
      equipmentPlacements: [murPoseA(1, 10)],
    } as Partial<ReplayDocument>)
    const murs = mursParJoueur(doc)
    expect(murs.get('Alpha')).toBe(1)
    expect(murs.get('Bravo')).toBe(0)
  })

  it('posée pendant la vie du joueur qui a repris le slot : à lui, pas au précédent', () => {
    const doc = temoin({
      tracks: [vie(1, 'a1', 0, 50), vie(1, 'a2', 80, 150)],
      equipmentPlacements: [murPoseA(1, 100)],
    } as Partial<ReplayDocument>)
    const murs = mursParJoueur(doc)
    expect(murs.get('Alpha')).toBe(0)
    expect(murs.get('Bravo')).toBe(1)
  })
})
