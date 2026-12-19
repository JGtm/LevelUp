/**
 * sessionEmprise.logic.test.ts — l'index des matchs de la page Sessions et LE prédicat de présence
 * des cartes A à L (plan PLAN_SESSIONS_EMPRISE_2026-10-06, S4.2), sur les sessions témoins des
 * relevés (`sessionEmprise.fixtures.ts`).
 */
import { describe, expect, it } from 'vitest'

import { soloEmpriseSansFilm } from '@/features/timeseries/usages/usages.fixtures'
import type { SessionCompareEntry, SessionPageResponse } from '@/lib/api/types'

import { block2209 } from '@/features/squad/objectif/objectif.fixtures'

import { sessionRowKeys } from './_sections'
import { MATCHES_2209, ME_GAMERTAG, session2209, sessionSolo } from './sessionEmprise.fixtures'
import {
  buildSessionEmpriseModels,
  drawnCards,
  sessionCardsPresence,
  sessionColumnBlocks,
  sessionColumnPresence,
  sessionMatchIndex,
  sessionPlayerName,
  sessionScopeEmpties,
  type SessionColumnBlocks,
} from './sessionEmprise.logic'

const byKey = (o: { key?: string }) => o.key ?? ''

describe('sessionMatchIndex — ce que la page sait de chaque match', () => {
  it('carte, mode, résultat, score et drapeau de dominance des lignes de match', () => {
    const index = sessionMatchIndex(MATCHES_2209)
    const withDom = MATCHES_2209.find((m) => (m.dominance_flag ?? 0) > 0)
    expect(withDom).toBeDefined()
    const info = index.get(withDom!.match_id)
    expect(info?.map).toBe(withDom!.map_name)
    expect(info?.mode).toBe(withDom!.mode_ui)
    expect(info?.score).toBe(withDom!.score_label)
    expect(info?.dominance).toBe(withDom!.dominance_flag)
    expect(info?.outcome).not.toBeNull()
  })

  it('sans score ni drapeau : null et indéfini, jamais une valeur inventée', () => {
    const index = sessionMatchIndex([{ match_id: 'x', start_time: '' } as never])
    expect(index.get('x')?.score).toBeNull()
    expect(index.get('x')?.dominance).toBeUndefined()
  })
})

describe('sessionColumnBlocks — la colonne affichée et la colonne comparée', () => {
  it('chaque côté lit SES blocs ; l’emblème et la référence de portée sont communs', () => {
    const data = {
      current_session: { session_label: 'a' },
      compare_session: { session_label: 'b' },
      emprise: { matches_total: 1 },
      compare_emprise: { matches_total: 2 },
      lives_near_teammate: { near: { lives: 1 } },
      compare_lives_near_teammate: { near: { lives: 2 } },
      formes_retenues: { matches_total: 1 },
      compare_formes_retenues: { matches_total: 2 },
      player_emblem_url: 'e.png',
      range_reference: { matches: [] },
    } as unknown as SessionPageResponse
    const cur = sessionColumnBlocks(data, 'current')
    const cmp = sessionColumnBlocks(data, 'compare')
    expect(cur.entry?.session_label).toBe('a')
    expect(cmp.entry?.session_label).toBe('b')
    expect(cur.emprise?.matches_total).toBe(1)
    expect(cmp.emprise?.matches_total).toBe(2)
    expect(cmp.lives?.near.lives).toBe(2)
    expect(cmp.formes?.matches_total).toBe(2)
    expect(cmp.emblemUrl).toBe('e.png')
    expect(cmp.rangeReference).toBe(cur.rangeReference)
  })
})

describe('sessionCardsPresence — une carte n’existe que si elle dessine quelque chose', () => {
  it('soirée d’escouade du 22/09 : tout sauf le bloc « Précision » (non servi dans ce témoin) et l’équipement (non servi)', () => {
    expect(sessionColumnPresence(session2209())).toEqual({
      frag_donut: true,
      tools: true,
      precision: false,
      control: true,
      fil: true,
      grid: true,
      mine: true,
      production: true,
      yield: true,
      lives: true,
      objective_balance: true,
      objective_sheet: true,
      objective_kills: true,
      equipment: false,
    })
  })

  it('le bloc « Précision » existe dès que le serveur le sert avec un tir ou une arme ; un bloc vide ne fait pas la carte', () => {
    const col = session2209()
    const withBlock = (shots: number) => ({
      ...col,
      entry: {
        ...col.entry!,
        precision: {
          total: { label: 'Toutes armes', shots, hits: 0, accuracy: 0, zones: { state: 'unknown' }, head: { state: 'unknown' } },
          weapons: [],
          zones_capable: true,
          detail: 'incomplete',
          match_count: 1,
        },
      },
    })
    expect(sessionColumnPresence(withBlock(120)).precision).toBe(true)
    expect(sessionColumnPresence(withBlock(0)).precision).toBe(false)
    expect(sessionColumnPresence(col).precision).toBe(false)
  })

  it('session solo sans match à objectif : la carte d’objectif reste (constat), sans fiche ; aucune prise : ni C, ni D, ni F', () => {
    const p = sessionColumnPresence(sessionSolo())
    expect(p.objective_balance).toBe(true)
    expect(p.objective_sheet).toBe(false)
    expect(p.objective_kills).toBe(false)
    expect(p.control).toBe(false)
    expect(p.fil).toBe(false)
    expect(p.mine).toBe(false)
    expect(p.production).toBe(true)
    expect(p.lives).toBe(true)
  })

  it('objectif : le constat s’ancre sur objective_balance seulement quand le titre mesure l’objectif', () => {
    const solo = sessionSolo()
    const models = (formes: SessionColumnBlocks['formes']) => buildSessionEmpriseModels({ ...solo, formes }, () => '')
    expect(models(solo.formes).objectiveGap).toBe('objective')
    expect(models(null).objectiveGap).toBeNull()
    expect(models({ available: false, unavailable_reason: 'unsupported', matches_measured: 0, matches_total: 6 }).objectiveGap).toBeNull()
    expect(models({ available: false, unavailable_reason: 'load_failed', matches_measured: 0, matches_total: 6 }).objectiveGap).toBe('objectiveUnavailable')
    expect(models(block2209()).objectiveGap).toBeNull()
  })

  it('éliminations d’objectif mesurées à zéro : la carte existe (« 0 par match à objectif »), le constat « aucun match à objectif » se tait', () => {
    const solo = sessionSolo()
    const formes = {
      ...solo.formes!,
      matches: [], // aucune feuille d'objectif publiée : toutes les valeurs sont nulles
      objective_kills: [
        { xuid: 'xj', totals: {}, measured_matches: 2, kills: 0, per_match: 0, matches: [{ match_id: 'a', kills: 0 }, { match_id: 'b', kills: 0 }] },
      ],
    } as SessionColumnBlocks['formes']
    const col = { ...solo, formes }
    const models = buildSessionEmpriseModels(col, () => '')
    expect(models.objective).toBeNull()
    expect(sessionColumnPresence(col).objective_kills).toBe(true)
    expect(sessionScopeEmpties(col, models, drawnCards(col, models)).objective_balance).toBeUndefined()
    // Sans éliminations mesurées, le constat reste.
    expect(sessionScopeEmpties(solo, buildSessionEmpriseModels(solo, () => ''), drawnCards(solo, buildSessionEmpriseModels(solo, () => ''))).objective_balance).toBe('objective')
  })

  it('une session sans frag garde sa carte de répartition (constat) ; sans session, rien', () => {
    const solo = sessionSolo()
    const noFrags = { ...solo, entry: { ...solo.entry, frag_distribution: undefined } as unknown as SessionCompareEntry }
    expect(sessionColumnPresence(noFrags).frag_donut).toBe(true)
    expect(sessionColumnPresence({ ...noFrags, entry: { ...noFrags.entry, weapon_tools: undefined } as unknown as SessionCompareEntry }).tools).toBe(true)
    expect(sessionColumnPresence({ ...solo, entry: null }).frag_donut).toBe(false)
  })

  it('Halo 5 (sans film) : A, B et la barre des armes spéciales de G, rien d’autre', () => {
    const col: SessionColumnBlocks = {
      ...session2209(),
      emprise: soloEmpriseSansFilm(),
      lives: null,
      formes: null,
    }
    const p = sessionColumnPresence(col)
    expect(Object.entries(p).filter(([, v]) => v).map(([k]) => k)).toEqual([
      'frag_donut',
      'tools',
      'production',
    ])
  })

  it('« Non attribué » seul ne fait pas une carte d’outils ; un outil attribué la fait', () => {
    const col = session2209()
    col.entry = {
      ...col.entry,
      weapon_tools: { players: [ME_GAMERTAG], lines: [{ kind: 'unattributed', class: 'unattributed', kills_by_player: { [ME_GAMERTAG]: 4 }, total_squad: 4 }] },
    } as unknown as SessionCompareEntry
    expect(sessionColumnPresence(col).tools).toBe(false)
    col.entry = {
      ...col.entry,
      weapon_tools: {
        players: [ME_GAMERTAG],
        lines: [
          { kind: 'melee', class: 'melee', kills_by_player: { [ME_GAMERTAG]: 2 }, total_squad: 2 },
          { kind: 'unattributed', class: 'unattributed', kills_by_player: { [ME_GAMERTAG]: 4 }, total_squad: 4 },
        ],
      },
    } as unknown as SessionCompareEntry
    expect(sessionColumnPresence(col).tools).toBe(true)
  })

  it('les modèles bâtis par la page donnent la même présence (un seul prédicat)', () => {
    const col = session2209()
    expect(sessionCardsPresence(col, buildSessionEmpriseModels(col, byKey))).toEqual(sessionColumnPresence(col))
  })
})

describe('sessionPlayerName', () => {
  it('le nom que portent les outils, sinon l’Emprise, sinon la repli', () => {
    expect(sessionPlayerName(session2209(), 'slug')).toBe(ME_GAMERTAG)
    expect(sessionPlayerName({ entry: null, matches: [] }, 'slug')).toBe('slug')
  })
})

describe('sessionRowKeys — les rangées partagées de la comparaison', () => {
  it('soirée à objectif face à une session solo : l’union garde les cartes d’objectif', () => {
    const a = session2209()
    const b = sessionSolo()
    const data = {
      current_session: a.entry,
      matches: a.matches,
      emprise: a.emprise,
      lives_near_teammate: a.lives,
      formes_retenues: a.formes,
      compare_session: b.entry,
      compare_matches: b.matches,
      compare_emprise: b.emprise,
      compare_lives_near_teammate: b.lives,
      compare_formes_retenues: b.formes,
    } as unknown as SessionPageResponse
    const keys = sessionRowKeys(data)
    expect(keys).toContain('objective_balance')
    expect(keys).toContain('objective_sheet')
    expect(keys).toContain('control')
    expect(keys).not.toContain('precision')
    expect(keys).not.toContain('coordination')
    // Sans décodeur de film, pas de Mainmise ; avec, une rangée partagée des deux côtés.
    expect(keys).not.toContain('lead_share')
    expect(sessionRowKeys(data, true)).toContain('lead_share')
  })
})
