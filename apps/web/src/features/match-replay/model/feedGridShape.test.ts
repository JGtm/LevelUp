/**
 * Tests — la forme de grille des lignes d'élimination : ce que le fil entier demande décide des colonnes, jamais une
 * ligne seule ; un nom n'est tronqué que si la place manque (les noms se partagent le reste au prorata de leur longueur).
 */
import { describe, expect, it } from 'vitest'

import { COTES_LIGNE_FIL } from './cotesFeedLine'
import { feedGridShapeOf, feedLineColumns, type FeedGridOptions } from './feedGridShape'
import type { MedalEvent, ReplayFeedEntry, ReplayKill } from './killFeedLogic'

const medal = (name: string): MedalEvent => ({ tMs: 0, xuid: 'a', gamertag: 'A', name, label: name, description: '', imageUrl: '' })

function entry(key: string, kill: Partial<ReplayKill>): ReplayFeedEntry {
  const full = {
    xuid: 'k', victimXuid: 'v', victimGamertag: 'Victime', replayMs: 0, medals: [], ...kill,
  } as ReplayKill
  return { key, replayMs: 0, kill: full, medal: null, death: null }
}

const OPTIONS: FeedGridOptions = {
  lieu: false,
  avecMarques: true,
  avecMedailles: true,
  gamertagOf: (xuid) => (xuid === 'k' ? 'Tueur' : xuid),
}

describe('feedGridShapeOf', () => {
  it('un fil sans marque ni médaille : ni colonne de médailles, ni place pour les marques', () => {
    const shape = feedGridShapeOf([entry('a', {})], OPTIONS)
    expect(shape.marques).toBe(0)
    expect(shape.medailles).toBe(0)
    expect(feedLineColumns(shape)).toBe('30px minmax(0, 6fr) 18px minmax(0, 7fr)')
  })

  it('le plus grand nombre de marques et de médailles du fil décide, pas la ligne', () => {
    const shape = feedGridShapeOf(
      [
        entry('a', {}),
        entry('b', { fragMarks: { headshot: true, perfect: true }, medals: [medal('x'), medal('y'), medal('z')] }),
      ],
      OPTIONS,
    )
    expect(shape.marques).toBe(2)
    expect(shape.medailles).toBe(3)
    const { arme, medailles } = COTES_LIGNE_FIL
    // Ces médailles n'ont ni image ni planche : chaque emplacement loge la pastille de texte.
    expect(shape.medaillesSansVisuel).toBe(true)
    const emplacement = medailles.texteMaxPx + medailles.textePastillePx
    expect(feedLineColumns(shape)).toBe(
      `30px minmax(0, 6fr) ${arme.largeurPx + 2 * (arme.marquesEcartPx + medailles.pictoPx)}px minmax(0, 7fr) ` +
        `${2 * emplacement + 2 * medailles.ecartPx + medailles.resteLargeurPx}px`,
    )
  })

  it('des médailles toutes à image gardent la colonne étroite des pictogrammes', () => {
    const avecImage = { ...medal('x'), imageUrl: 'm.png' }
    const shape = feedGridShapeOf([entry('a', { medals: [avecImage, avecImage] })], OPTIONS)
    expect(shape.medaillesSansVisuel).toBe(false)
    const { medailles } = COTES_LIGNE_FIL
    expect(feedLineColumns(shape).endsWith(` ${2 * medailles.pictoPx + medailles.ecartPx}px`)).toBe(true)
  })

  it('la médaille « Parfait » dit déjà le frag parfait : la marque n’est pas comptée', () => {
    const shape = feedGridShapeOf([entry('a', { fragMarks: { perfect: true }, medals: [medal('Perfect')] })], OPTIONS)
    expect(shape.marques).toBe(0)
  })

  it('le poids d’un nom est son plus long exemplaire du fil, borné ; la place est rendue au prorata', () => {
    const long = entry('a', { xuid: 'long', victimGamertag: 'x'.repeat(40) })
    const shape = feedGridShapeOf([entry('b', {}), long], { ...OPTIONS, gamertagOf: () => 'Dix0Dix0Dix' })
    expect(shape.tueurCar).toBe(11)
    expect(shape.victimeCar).toBe(COTES_LIGNE_FIL.noms.caracteresMax)
  })

  it('la colonne du lieu n’existe que sur une carte à zones, juste après l’instant', () => {
    const shape = feedGridShapeOf([entry('a', {})], { ...OPTIONS, lieu: true })
    expect(feedLineColumns(shape).startsWith(`30px ${COTES_LIGNE_FIL.colonnes.lieuPx}px `)).toBe(true)
  })

  it('le fil posé sur le plan n’a ni colonne de médailles ni place pour les marques', () => {
    const shape = feedGridShapeOf(
      [entry('a', { fragMarks: { headshot: true }, medals: [medal('x')] })],
      { ...OPTIONS, avecMarques: false, avecMedailles: false },
    )
    expect(shape.marques).toBe(0)
    expect(shape.medailles).toBeNull()
    expect(feedLineColumns(shape)).toBe('30px minmax(0, 6fr) 18px minmax(0, 7fr)')
  })
})
