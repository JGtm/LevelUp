/**
 * Tests — playerCardFx (la composition des effets d'une fiche joueur).
 *
 * CE QU'ILS PROTÈGENT : la grammaire des effets — un état se porte par une classe d'état de la fiche, un événement par
 * un éclat à délai négatif, l'infobulle dit le nom de chaque état actif (jamais la fiche) — et la règle « une fiche
 * morte ne porte que la mort ». Aucune valeur de couleur ici : le dessin est dans la feuille de la fiche.
 */
import { describe, expect, it } from 'vitest'

import { NO_ZONES, type ZonePresence } from './equipmentZones'
import { REPLAY_TEXT } from '../i18n/i18n'
import { playerCardFx, type CardFxInput } from './playerCardFx'

function input(over: Partial<CardFxInput> = {}): CardFxInput {
  return {
    alive: true,
    deathAge: -1,
    lifeAge: -1,
    teleportAge: -1,
    flashFrames: 14,
    frameMs: 100,
    equipment: null,
    zones: NO_ZONES,
    objective: null,
    text: REPLAY_TEXT.fr,
    ...over,
  }
}

const zones = (over: Partial<ZonePresence>): ZonePresence => ({ ...NO_ZONES, ...over })

describe('playerCardFx — la mort', () => {
  it('hors de la fenêtre du coup fatal, une fiche morte ne porte AUCUN effet', () => {
    // La mort continue est dite par la classe `rc--dead` de la fiche, pas par cette composition.
    const fx = playerCardFx(input({ alive: false, deathAge: 100 }))
    expect(fx.flashClass).toBe('')
    expect(fx.ringClass).toBe('')
    expect(fx.stateClasses).toBe('')
    expect(fx.title).toBeUndefined()
    expect(fx.translocationDelay).toBeNull()
  })

  it('dans la fenêtre du coup fatal : l’éclat de fond et son anneau, au même délai négatif proportionnel à l’âge', () => {
    const fx = playerCardFx(input({ alive: false, deathAge: 7 }))
    expect(fx.flashClass).toBe('replay-flash-death')
    expect(fx.ringClass).toBe('rc-fx-death')
    expect(fx.flashDelay).toBe('-0.930s')
  })

  it('une fiche morte ne porte ni état d’équipement ni zone, même posée en plein champ', () => {
    const fx = playerCardFx(input({
      alive: false,
      deathAge: 100,
      equipment: { camo: true, overshield: true },
      zones: zones({ repair: true, shroudSinceMs: 0, sensorSincePingMs: 0 }),
    }))
    expect(fx.stateClasses).toBe('')
    expect(fx.states.repair).toBe(false)
    expect(fx.states.shroud).toBe(false)
  })
})

describe('playerCardFx — les éclats d’une fiche vivante', () => {
  it('réapparition : l’éclat de fond et son anneau, à délai négatif', () => {
    const fx = playerCardFx(input({ lifeAge: 7 }))
    expect(fx.flashClass).toBe('replay-flash-respawn')
    expect(fx.ringClass).toBe('rc-fx-resp')
    expect(fx.flashDelay).toBe('-0.600s')
  })

  it('translocation : l’anneau de l’ourlet porte son délai — dans la fenêtre seulement', () => {
    const fx = playerCardFx(input({ teleportAge: 7 }))
    expect(fx.translocationDelay).toBe('-0.600s')
    expect(fx.flashClass).toBe('')
    expect(fx.title).toBe(REPLAY_TEXT.fr.translocationFlash)
    expect(playerCardFx(input({ teleportAge: 15 })).translocationDelay).toBeNull()
  })

  it('POSE de la faille : le même anneau, avec sa propre phrase (pas « passage »)', () => {
    const fx = playerCardFx(input({ teleportAge: 7, teleportPose: true }))
    expect(fx.translocationDelay).toBe('-0.600s')
    expect(fx.title).toBe(REPLAY_TEXT.fr.translocationPose)
    expect(REPLAY_TEXT.fr.translocationPose).not.toBe(REPLAY_TEXT.fr.translocationFlash)
    expect(REPLAY_TEXT.en.translocationPose).not.toBe(REPLAY_TEXT.en.translocationFlash)
  })

  it('réapparition et translocation COEXISTENT : deux éclats, deux animations', () => {
    const fx = playerCardFx(input({ lifeAge: 5, teleportAge: 2 }))
    expect(fx.flashClass).toBe('replay-flash-respawn')
    expect(fx.translocationDelay).toBe('-0.171s')
  })

  it('coup reçu et bris : le délai est l’âge réel de l’événement, en secondes négatives', () => {
    const fx = playerCardFx(input({ vitality: { hitAge: 3, breakAge: 4, recharging: false } }))
    expect(fx.hitDelay).toBe('-0.300s')
    expect(fx.breakDelay).toBe('-0.400s')
    const calme = playerCardFx(input())
    expect(calme.hitDelay).toBeNull()
    expect(calme.breakDelay).toBeNull()
  })

  it('un coup reçu n’est jamais rejoué sur une fiche morte', () => {
    const fx = playerCardFx(input({ alive: false, deathAge: 100, vitality: { hitAge: 1, breakAge: 1, recharging: true } }))
    expect(fx.hitDelay).toBeNull()
    expect(fx.breakDelay).toBeNull()
    expect(fx.states.recharging).toBe(false)
  })
})

describe('playerCardFx — les états continus sont des classes d’état', () => {
  it('camouflage : le verre est une classe, jamais un style posé par la composition', () => {
    const fx = playerCardFx(input({ equipment: { camo: true, overshield: false } }))
    expect(fx.stateClasses).toBe('rc--camo')
    expect(fx.states.camo).toBe(true)
  })

  it('surbouclier et champ de réparation : un cadre chacun, qui se composent', () => {
    const fx = playerCardFx(input({
      equipment: { camo: false, overshield: true },
      zones: zones({ repair: true }),
    }))
    expect(fx.stateClasses).toBe('rc--os rc--rep')
    expect(fx.title).toBe([REPLAY_TEXT.fr.equipmentActive.overshield, REPLAY_TEXT.fr.zonePresence.field].join(' · '))
  })

  it('écran occultant, recharge : leurs classes', () => {
    const fx = playerCardFx(input({
      zones: zones({ shroudSinceMs: 0 }),
      vitality: { hitAge: -1, breakAge: -1, recharging: true },
    }))
    expect(fx.stateClasses).toBe('rc--shroud rc--rech')
  })

  it('capteur adverse : son contour et sa phrase ; un joueur camouflé n’a pas ce contour (le verre a le sien)', () => {
    const seul = playerCardFx(input({ zones: zones({ sensorSincePingMs: 200 }) }))
    expect(seul.stateClasses).toBe('rc--sens')
    expect(seul.states.sensor).toBe(true)
    expect(seul.title).toBe(REPLAY_TEXT.fr.zonePresence.sensor)
    const camoufle = playerCardFx(input({
      equipment: { camo: true, overshield: false },
      zones: zones({ sensorSincePingMs: 200 }),
    }))
    expect(camoufle.states.sensor).toBe(false)
    expect(camoufle.title).toContain(REPLAY_TEXT.fr.zonePresence.sensor)
  })

  it('plusieurs états : l’infobulle les enchaîne dans un ordre stable ; aucun état : rien', () => {
    const fx = playerCardFx(input({
      equipment: { camo: true, overshield: false },
      zones: zones({ repair: true, sensorSincePingMs: 10 }),
    }))
    expect(fx.title).toBe(
      [
        REPLAY_TEXT.fr.equipmentActive.camo,
        REPLAY_TEXT.fr.zonePresence.field,
        REPLAY_TEXT.fr.zonePresence.sensor,
      ].join(' · '),
    )
    const rien = playerCardFx(input())
    expect(rien.title).toBeUndefined()
    expect(rien.stateClasses).toBe('')
  })

  it('l’objectif porté se dit en tête de l’infobulle, en français et en anglais', () => {
    for (const locale of ['fr', 'en'] as const) {
      const text = REPLAY_TEXT[locale]
      const fx = playerCardFx(input({ text, objective: 'flag', equipment: { camo: false, overshield: true } }))
      expect(fx.title).toBe([text.objectiveCarry.flag, text.equipmentActive.overshield].join(' · '))
    }
  })
})
