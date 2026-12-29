/**
 * objectiveSound.test.ts — les règles des sons d'objectif : la STATISTIQUE désigne le geste,
 * le CAMP désigne le fichier, et un camp inconnu se TAIT plutôt que d'en choisir un.
 *
 * Ce que ces tests protègent, et qui ne s'entend pas à l'écoute : qu'une capture adverse ne
 * joue jamais le jingle de la sienne (l'erreur serait invisible sur un match qu'on regarde
 * seul), et qu'une statistique inconnue reste muette au lieu de retomber sur une voisine.
 */
import { describe, expect, it } from 'vitest'

import { buildFilmAllegiance } from '@/lib/replay/filmAllegiance'
import type { ReplayPlayer } from '@/lib/replay/rosterLogic'

import {
  objectiveSideResolver,
  objectiveSoundEvents as sonsAvecProprietaires,
  objectiveSoundStem,
} from './objectiveSound'
import { buildSoundTimeline, SOUND_CATEGORIES_DEFAULT } from './replaySound'
import { testReplayDoc } from '../test/testDoc'
import { sansProprietaires } from '../test/soundFixtures'

const objectiveSoundEvents = (...args: Parameters<typeof sonsAvecProprietaires>) => sansProprietaires(sonsAvecProprietaires(...args))

/**
 * Le résolveur de camp d'un lobby : chaque joueur avec l'équipe que le FILM lui écrit
 * (`undefined` = le film la tait), vu de `reference` (le joueur regardé).
 */
function cote(equipes: Array<[string, number | undefined]>, reference: string | null = 'MOI') {
  const joueurs = equipes.map(([xuid, team]) => ({ xuid, team, lives: [] }) as ReplayPlayer)
  return objectiveSideResolver(buildFilmAllegiance(joueurs, reference))
}

describe('objectiveSoundStem — la statistique désigne le geste, le camp désigne le fichier', () => {
  it('une capture joue DEUX fichiers différents selon le camp', () => {
    const ally = objectiveSoundStem('flag_captures', 'ally')
    const enemy = objectiveSoundStem('flag_captures', 'enemy')
    expect(ally).toBe('objective_flag_scored_team')
    expect(enemy).toBe('objective_flag_scored_enemy')
    expect(ally).not.toBe(enemy)
  })

  it('camp inconnu = silence sur les gestes à deux variantes (jamais un camp supposé)', () => {
    expect(objectiveSoundStem('flag_captures', 'unknown')).toBeUndefined()
    expect(objectiveSoundStem('flag_grabs', 'unknown')).toBeUndefined()
    expect(objectiveSoundStem('flag_steals', 'unknown')).toBeUndefined()
  })

  it('le retour de drapeau n a PAS de variante d équipe dans le jeu : il sonne pour tous', () => {
    for (const side of ['ally', 'enemy', 'unknown'] as const) {
      expect(objectiveSoundStem('flag_returns', side)).toBe('objective_flag_returned')
    }
  })

  it('une statistique hors table est MUETTE, jamais le son d une voisine', () => {
    expect(objectiveSoundStem('zone_secures', 'ally')).toBeUndefined()
    expect(objectiveSoundStem('flag_capture_assists', 'ally')).toBeUndefined()
    expect(objectiveSoundStem('kills', 'ally')).toBeUndefined()
  })

  it('la capture de zone a ses DEUX camps depuis le 2026-08-27', () => {
    // La paire était à moitié vide : seul le côté allié était désigné à l oreille. Le côté
    // adverse l a été le 2026-08-27 (événements `4ebe99d6` / `8594aef7` / `9fad450d`).
    expect(objectiveSoundStem('zone_captures', 'ally')).toBe('objective_zone_captured_team')
    expect(objectiveSoundStem('zone_captures', 'enemy')).toBe('objective_zone_captured_enemy')
  })

  it('un camp INCONNU se tait sur une action à deux variantes, même paire complète', () => {
    // C est la règle qui survit à la complétion des paires, et c est elle qu il faut épingler :
    // sans allégeance connue, choisir un camp serait l affirmer. Le rejeu se tait — annoncer
    // un gain quand on perd une base est la pire erreur possible ici.
    expect(objectiveSoundStem('zone_captures', 'unknown')).toBeUndefined()
    expect(objectiveSoundStem('flag_captures', 'unknown')).toBeUndefined()
  })
})

describe('objectiveSideResolver — le camp vient de l’allégeance du film, comme les calques', () => {
  const lobby: Array<[string, number | undefined]> = [
    ['MOI', 0],
    ['MATE', 0],
    ['FOE', 1],
    ['MUET', undefined],
  ]

  it('l’équipe du film du joueur regardé est l’alliée ; les autres se comparent à elle', () => {
    const side = cote(lobby)
    expect(side('MOI')).toBe('ally')
    expect(side('MATE')).toBe('ally')
    expect(side('FOE')).toBe('enemy')
  })

  it('joueur regardé sans équipe du film (ou absent) : TOUT est inconnu — aucun camp par défaut', () => {
    expect(cote(lobby, 'MUET')('MOI')).toBe('unknown')
    expect(cote(lobby, null)('MOI')).toBe('unknown')
  })

  it('un auteur absent du film, ou dont le film tait l’équipe, est inconnu', () => {
    expect(cote(lobby)('AUTRE')).toBe('unknown')
    expect(cote(lobby)('MUET')).toBe('unknown')
  })
})

describe('objectiveSoundEvents — les actions posées sur l horloge du rejeu', () => {
  const doc = testReplayDoc({
    frameIntervalMs: 100,
    objectives: [
      { t: 10, xuid: 'MOI', stat: 'flag_captures', timeMs: 1000 },
      { t: 20, xuid: 'FOE', stat: 'flag_captures', timeMs: 2000 },
      { t: 30, xuid: 'FOE', stat: 'flag_returns', timeMs: 3000 },
      { t: 40, xuid: 'MOI', stat: 'zone_captures', timeMs: 4000 },
    ],
  })
  const side = cote([
    ['MOI', 0],
    ['FOE', 1],
  ])

  it('chaque action sonne à SA frame, dans le camp de son auteur', () => {
    expect(objectiveSoundEvents(doc, side)).toEqual([
      { ms: 1000, stem: 'objective_flag_scored_team' },
      { ms: 2000, stem: 'objective_flag_scored_enemy' },
      { ms: 3000, stem: 'objective_flag_returned' },
      { ms: 4000, stem: 'objective_zone_captured_team' },
    ])
  })

  it('sans résolveur de camp, seules les actions sans variante d équipe sonnent', () => {
    expect(objectiveSoundEvents(doc)).toEqual([{ ms: 3000, stem: 'objective_flag_returned' }])
  })

  /**
   * DÉDUPLICATION (2026-09-20) — `zone_captures` est une statistique PAR JOUEUR : tous les
   * joueurs présents dans la zone à la bascule produisent une entrée au MÊME instant. Trois à
   * quatre exemplaires du même fichier à la milliseconde près, c'est un battement de phase qui
   * dénature le geste et consomme 3 à 4 des 8 voix du lecteur.
   */
  it('une capture de zone à trois joueurs ne sonne QU UNE fois', () => {
    const d = testReplayDoc({
      frameIntervalMs: 100,
      objectives: [
        { t: 40, xuid: 'MOI', stat: 'zone_captures', timeMs: 4000 },
        { t: 40, xuid: 'MATE', stat: 'zone_captures', timeMs: 4000 },
        { t: 40, xuid: 'MATE2', stat: 'zone_captures', timeMs: 4000 },
      ],
    })
    const s = cote([
      ['MOI', 0],
      ['MATE', 0],
      ['MATE2', 0],
    ])
    expect(objectiveSoundEvents(d, s)).toEqual([
      { ms: 4000, stem: 'objective_zone_captured_team' },
    ])
  })

  it('deux CAMPS au même instant restent deux sons : un gain et une perte', () => {
    const d = testReplayDoc({
      frameIntervalMs: 100,
      objectives: [
        { t: 40, xuid: 'MOI', stat: 'zone_captures', timeMs: 4000 },
        { t: 40, xuid: 'FOE', stat: 'zone_captures', timeMs: 4000 },
      ],
    })
    const s = cote([
      ['MOI', 0],
      ['FOE', 1],
    ])
    expect(objectiveSoundEvents(d, s)).toEqual([
      { ms: 4000, stem: 'objective_zone_captured_team' },
      { ms: 4000, stem: 'objective_zone_captured_enemy' },
    ])
  })

  it('deux STATISTIQUES au même instant restent deux sons : ce sont deux gestes', () => {
    const d = testReplayDoc({
      frameIntervalMs: 100,
      objectives: [
        { t: 40, xuid: 'MOI', stat: 'zone_captures', timeMs: 4000 },
        { t: 40, xuid: 'MOI', stat: 'flag_captures', timeMs: 4000 },
      ],
    })
    const s = cote([['MOI', 0]])
    expect(objectiveSoundEvents(d, s)).toHaveLength(2)
  })

  /**
   * L'INSTANT EXACT (2026-09-20) — l'action porte `timeMs` sur l'horloge du FILM ; la frame
   * n'en est que l'arrondi inférieur, ce qui avançait le son de 7 à 98 ms sur `396cfc92`.
   * La conversion passe par l'horloge de la page (`replayClock`), foyer unique de l'origine.
   */
  it('le son suit `timeMs` à la milliseconde, pas la grille de frames', () => {
    const d = testReplayDoc({
      frameIntervalMs: 100,
      originMs: 28_006,
      objectives: [{ t: 145, xuid: 'MOI', stat: 'zone_captures', timeMs: 42_538 }],
    })
    const s = cote([['MOI', 0]])
    // 42 538 − 28 006 = 14 532 ms, là où la grille donnait 14 500 (32 ms d avance).
    expect(objectiveSoundEvents(d, s)).toEqual([
      { ms: 14_532, stem: 'objective_zone_captured_team' },
    ])
  })

  it('sans `originMs` (artefact ancien), la grille de frames reste la seule datation', () => {
    const d = testReplayDoc({
      frameIntervalMs: 100,
      objectives: [{ t: 145, xuid: 'MOI', stat: 'zone_captures', timeMs: 42_538 }],
    })
    const s = cote([['MOI', 0]])
    expect(objectiveSoundEvents(d, s)).toEqual([
      { ms: 14_500, stem: 'objective_zone_captured_team' },
    ])
  })

  it('la catégorie « objectifs » du tiroir les coupe À LA CONSTRUCTION', () => {
    const sansObjectifs = buildSoundTimeline(
      doc,
      [],
      { ...SOUND_CATEGORIES_DEFAULT, objective: false },
      side,
    )
    expect(sansObjectifs).toEqual([])
    expect(buildSoundTimeline(doc, [], SOUND_CATEGORIES_DEFAULT, side)).toHaveLength(4)
  })
})
