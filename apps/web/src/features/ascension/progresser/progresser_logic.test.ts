/**
 * Logique de l'onglet Progresser : valeurs du cap, lignes d'objectifs (rapport, échéance, rythme), portée
 * d'une suggestion, avancement de l'arc.
 */
import { describe, expect, it } from 'vitest'
import type { AscensionArc, AscensionFocus, AscensionObjective, AscensionProposal } from '../types'
import {
  abandonArcArgs,
  arcHasOpenObjective,
  arcStepNumber,
  arcView,
  buildArcBody,
  buildFocusChange,
  buildFocusTarget,
  focusChangeState,
  focusDimensions,
  focusStartErrorKey,
  newArcStepTarget,
  pilotAssignedNothing,
  buildFocusModel,
  buildObjectiveRows,
  isPilotActive,
  paceToken,
  reachOf,
  sourceManifestKey,
  tierManifestKey,
} from './progresser_logic'

const labels = { start: 'Départ', point: (n: number) => `Point ${n}` }

const focus = (over: Partial<AscensionFocus> = {}): AscensionFocus => ({
  id: 'f1',
  status: 'active',
  axis: { key: 'heavy', label: 'Armes lourdes' },
  started_at: '2026-12-02T00:00:00Z',
  series: [0.6, 0.8, 1.1],
  start: 0.6,
  current: 1.1,
  target: { label: '1,4 arme lourde par match', value: 1.1, target: 1.4, direction: 'at_least' as const },
  ...over,
})

const objective = (over: Partial<AscensionObjective> = {}): AscensionObjective => ({
  id: 'o1',
  label: '1,4 arme lourde par match',
  source: 'coach',
  tier: 'heroic',
  points: 150,
  value: 1.1,
  target: 1.4,
  direction: 'at_least',
  pace: { state: 'on_track', label: 'Dans les temps' },
  expires_at: '2026-12-20T00:00:00Z',
  ...over,
})

describe('buildFocusModel', () => {
  it('trace la série avec le départ en repère, la cible se lisant à part', () => {
    const m = buildFocusModel(focus(), 'fr-FR', labels)
    expect(m.points).toHaveLength(3)
    expect(m.points[2]).toMatchObject({ label: '3', value: 1.1, tooltip: ['Point 3 : 1,1'] })
    expect(m.references.map((r) => r.name)).toEqual(['Départ'])
    expect(m.references[0].dashed).toBe(true)
    expect([m.startText, m.currentText]).toEqual(['0,6', '1,1'])
    expect(m.target).toEqual({ label: '1,4 arme lourde par match', valueText: '1,1', targetText: '1,4', ratio: 1.1 / 1.4 })
  })

  it('omet le départ et la cible non mesurés, sans les remplacer par zéro', () => {
    const m = buildFocusModel(focus({ start: undefined, target: undefined, current: undefined }), 'fr-FR', labels)
    expect(m.references).toEqual([])
    expect([m.startText, m.currentText, m.target]).toEqual([null, null, null])
  })

  it('tolère une série absente', () => {
    expect(buildFocusModel(focus({ series: null }), 'fr-FR', labels).points).toEqual([])
  })
})

describe('buildObjectiveRows', () => {
  const now = new Date('2026-12-15T12:00:00Z')

  it('calcule le rapport à la cible et les jours restants', () => {
    const [r] = buildObjectiveRows([objective()], now, 'fr-FR')
    expect(r.ratio).toBeCloseTo(1.1 / 1.4)
    expect(r.daysLeft).toBe(4)
    expect(r.expired).toBe(false)
    expect(r.valueText).toBe('1,1')
    expect(r.targetText).toBe('1,4')
    expect(r.abandonable).toBe(true)
  })

  it('plafonne le rapport à 1 et marque l objectif atteint', () => {
    const [r] = buildObjectiveRows([objective({ value: 2, pace: { state: 'reached', label: 'Atteint' } })], now, 'fr-FR')
    expect(r.ratio).toBe(1)
    expect(r.reached).toBe(true)
  })

  it('une cible au plus : avancement cible / valeur, 1 sous la cible, 0 sans mesure', () => {
    const rows = buildObjectiveRows(
      [
        objective({ id: 'a', direction: 'at_most', value: 20, target: 10, pace: { state: 'behind', label: 'En retard' } }),
        objective({ id: 'b', direction: 'at_most', value: 8, target: 10, pace: { state: 'reached', label: 'Atteint' } }),
        objective({ id: 'c', direction: 'at_most', value: 0, target: 10, pace: { state: 'not_started', label: 'Pas commencé' } }),
      ],
      now,
      'fr-FR',
    )
    expect(rows.map((r) => r.ratio)).toEqual([0.5, 1, 0])
    expect(rows.map((r) => r.reached)).toEqual([false, true, false])
    expect(rows[0].direction).toBe('at_most')
  })

  it('une cible nulle ne divise pas par zéro', () => {
    const [r] = buildObjectiveRows([objective({ target: 0 })], now, 'fr-FR')
    expect(r.ratio).toBe(0)
  })

  it('sans échéance, aucun décompte ; échéance dépassée, marquée', () => {
    const [open] = buildObjectiveRows([objective({ expires_at: undefined })], now, 'fr-FR')
    expect(open.daysLeft).toBeNull()
    expect(open.expired).toBe(false)
    const [late] = buildObjectiveRows([objective({ expires_at: '2026-12-01T00:00:00Z' })], now, 'fr-FR')
    expect(late.expired).toBe(true)
    expect(late.daysLeft).toBe(0)
  })

  it('un objectif d arc ne se retire pas seul', () => {
    const [r] = buildObjectiveRows([objective({ source: 'arc' })], now, 'fr-FR')
    expect(r.abandonable).toBe(false)
  })
})

describe('paceToken', () => {
  it('vert dans les temps, alerte en retard, neutre sinon', () => {
    expect(paceToken('reached')).toBe('success')
    expect(paceToken('on_track')).toBe('success')
    expect(paceToken('behind')).toBe('warning')
    expect(paceToken('not_started')).toBe('chart-series-1')
    expect(paceToken('open')).toBe('chart-series-1')
  })
})

describe('libellés de manifest', () => {
  it('connaît les paliers et les sources, replie les inconnus', () => {
    expect(tierManifestKey('heroic')).toBe('profile.tier.heroic')
    expect(tierManifestKey('inconnu')).toBeNull()
    expect(tierManifestKey('hasOwnProperty')).toBeNull()
    expect(sourceManifestKey('arc')).toBe('ascension_progresser.objectives.source_arc')
    expect(sourceManifestKey('autre')).toBe('ascension_progresser.objectives.source_user')
  })
})

describe('reachOf', () => {
  const proposal = (reach: AscensionProposal['reach']): AscensionProposal => ({
    id: 'p',
    label: 'x',
    why: 'y',
    tier: 'normal',
    points: 60,
    reach,
  })
  it('rend la portée servie', () => {
    expect(reachOf(proposal({ hits: 9, of: 20 }))).toEqual({ hits: 9, of: 20 })
  })
  it('absente ou vide : aucune portée affichée', () => {
    expect(reachOf(proposal(undefined))).toBeNull()
    expect(reachOf(proposal({ hits: 0, of: 0 }))).toBeNull()
  })
})

describe('arcStepNumber', () => {
  const arc = (statuses: AscensionArc['steps'] extends infer S ? S : never): AscensionArc => ({ id: 'arc-1', label: 'Survivant', steps: statuses })
  const step = (status: 'done' | 'current' | 'upcoming' | 'missed') => ({ label: status, position: 1, status, progress: 0 })
  it('rang de l étape en cours', () => {
    expect(arcStepNumber(arc([step('done'), step('done'), step('current'), step('upcoming')]))).toEqual({ n: 3, total: 4 })
  })
  it('sans étape en cours, le nombre d étapes terminées', () => {
    expect(arcStepNumber(arc([step('done'), step('missed')]))).toEqual({ n: 1, total: 2 })
  })
})

describe('arcView et abandon', () => {
  const base: AscensionArc = { id: 'arc-1', label: 'Libre', steps: [] }
  it('sans arc, arc libre sans étape, arc avec étapes', () => {
    expect(arcView(undefined)).toBe('none')
    expect(arcView(base)).toBe('free')
    expect(arcView({ ...base, steps: null as unknown as AscensionArc['steps'] })).toBe('free')
    expect(arcView({ ...base, steps: [{ label: 'E', position: 1, status: 'current', progress: 0 }] })).toBe('running')
  })
  it('abandonner un arc supprime l arc et abandonne ses objectifs en cours', () => {
    expect(abandonArcArgs(base)).toEqual({ id: 'arc-1', cascade: true })
  })
  it('garder les objectifs détache au lieu d abandonner', () => {
    expect(abandonArcArgs(base, true)).toEqual({ id: 'arc-1', cascade: false })
  })
  it('le choix n est offert que s il reste un objectif en cours ou à venir', () => {
    expect(arcHasOpenObjective(base)).toBe(false)
    expect(arcHasOpenObjective({ steps: [{ label: 'E', position: 1, status: 'done', progress: 1 }, { label: 'F', position: 1, status: 'missed', progress: 0 }] })).toBe(false)
    expect(arcHasOpenObjective({ steps: [{ label: 'E', position: 1, status: 'upcoming', progress: 0 }] })).toBe(true)
    expect(arcHasOpenObjective({ steps: [{ label: 'E', position: 1, status: 'current', progress: 0.2 }] })).toBe(true)
  })
})

describe('changer de cap, mode pilote, création d un arc', () => {
  it('offre les dimensions du profil qui ont une position mesurée, avec les libellés du serveur', () => {
    const dims = [
      { key: 'shooting', label: 'Tir', measures: null, position: 62 },
      { key: 'survival', label: 'Survie', measures: null, position: 0 },
      { key: 'duels', label: 'Duels', measures: null },
    ]
    expect(focusDimensions({ dimensions: dims })).toEqual([{ key: 'shooting', label: 'Tir' }, { key: 'survival', label: 'Survie' }])
    expect(focusDimensions(undefined)).toEqual([])
  })

  it('fenêtre de choix : lecture, échec, profil sans dimension mesurée, ou choix possible', () => {
    const some = [{ key: 'shooting', label: 'Tir' }]
    expect(focusChangeState({ isPending: true, isError: false }, [])).toBe('loading')
    expect(focusChangeState({ isPending: false, isError: true }, [])).toBe('error')
    expect(focusChangeState({ isPending: false, isError: false }, [])).toBe('none')
    expect(focusChangeState({ isPending: false, isError: false }, some)).toBe('ready')
  })

  it('refus du démarrage : un message par code connu, le message générique sinon', () => {
    expect(focusStartErrorKey('dimension_without_measure')).toBe('ascension_progresser.focus.change_no_measure')
    expect(focusStartErrorKey('db_busy')).toBe('ascension_progresser.focus.change_busy')
    expect(focusStartErrorKey('start_campaign_error')).toBe('ascension_progresser.focus.change_error')
    expect(focusStartErrorKey(undefined)).toBe('ascension_progresser.focus.change_error')
  })

  it('cible du cap : absente sans objectif accepté, au sens de l objectif sinon', () => {
    expect(buildFocusTarget({ target: undefined }, 'fr-FR')).toBeNull()
    const atMost = buildFocusTarget({ target: { label: 'Morts', value: 8, target: 6, direction: 'at_most' } }, 'fr-FR')
    expect(atMost).toMatchObject({ valueText: '8', targetText: '6', ratio: 0.75 })
  })

  it('mode pilote : rien d attribué sans objectif quotidien ni hebdomadaire créé', () => {
    expect(pilotAssignedNothing({})).toBe(true)
    expect(pilotAssignedNothing(undefined)).toBe(true)
    expect(pilotAssignedNothing({ daily: { id: 'c' } as never })).toBe(false)
    expect(pilotAssignedNothing({ weekly_forced: { id: 'c' } as never })).toBe(false)
  })

  const offered = [{ key: 'shooting' }, { key: 'survival' }]

  it('changement de cap : le corps du démarrage porte l axe et la sélection, sans identifiant de cap', () => {
    expect(buildFocusChange('survival', 'ranked', offered)).toEqual({ axis: 'survival', playlist_group: 'ranked' })
    expect(buildFocusChange('combat', 'all', offered)).toBeNull()
  })

  it('mode pilote : actif quand un objectif en cours en vient', () => {
    expect(isPilotActive([{ source: 'coach' }, { source: 'pilot_mode' }])).toBe(true)
    expect(isPilotActive([{ source: 'coach' }, { source: 'arc' }])).toBe(false)
    expect(isPilotActive([])).toBe(false)
  })

  it('arc libre : titre requis, textes rognés, description vide absente', () => {
    expect(buildArcBody('p', 'halo_infinite', '   ', 'x')).toBeNull()
    expect(buildArcBody('p', 'halo_infinite', ' Mon arc ', '  ')).toEqual({
      user_id: 'p',
      title_slug: 'halo_infinite',
      title: 'Mon arc',
      description: undefined,
    })
  })
})

describe('rang d une étape ajoutée à un arc', () => {
  const step = (position: number) => ({ label: 'E', status: 'upcoming' as const, progress: 0, position })
  it('arc sans étape : premier rang', () => {
    expect(newArcStepTarget({ id: 'a', steps: [] })).toEqual({ arcId: 'a', position: 1 })
    expect(newArcStepTarget({ id: 'a', steps: null })).toEqual({ arcId: 'a', position: 1 })
  })
  it('le plus grand rang existant plus un, jamais le nombre d étapes', () => {
    expect(newArcStepTarget({ id: 'a', steps: [step(1), step(2), step(3)] })).toEqual({ arcId: 'a', position: 4 })
    // Une étape retirée laisse un trou : deux étapes, rangs 1 et 3 -> 4, pas 2 (qui doublerait le rang de l'étape 2 à venir).
    expect(newArcStepTarget({ id: 'a', steps: [step(1), step(3)] })).toEqual({ arcId: 'a', position: 4 })
    // Étapes écrites avec l'ancien calcul (rangs à partir de 0).
    expect(newArcStepTarget({ id: 'a', steps: [step(0), step(1)] })).toEqual({ arcId: 'a', position: 2 })
  })
})
