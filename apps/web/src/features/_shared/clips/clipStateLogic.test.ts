import { describe, expect, it } from 'vitest'

import {
  cellStateOf,
  isInQueue,
  isSelectable,
  diskWarning,
  jobPercent,
  jobsByMoment,
  momentKey,
  queueCount,
  queueLine,
  totalSeconds,
} from './clipStateLogic'
import { clipStateLabel, clipStateToneClass } from './clipStateText'
import { CLIPS_TEXT } from './i18n'
import { job, queue, TEST_TITLE } from './clips.testutil'

describe('jobsByMoment', () => {
  it('retrouve le clip d’un moment par son match et son identité, pour le titre demandé', () => {
    const map = jobsByMoment(
      [job(), job({ id: 'j2', title_slug: 'halo_5', moment_id: 'x1' }), job({ id: 'j3', match_id: 'm2', moment_id: 'x9' })],
      TEST_TITLE,
    )
    expect(map.get(momentKey('m1', 'x1'))?.id).toBe('j1')
    expect(map.get(momentKey('m2', 'x9'))?.id).toBe('j3')
    expect(map.size).toBe(2)
  })

  it('garde le premier clip vu d’un moment : la file range le plus actuel d’abord', () => {
    const map = jobsByMoment([job({ id: 'actuel', state: 'running' }), job({ id: 'ancien', state: 'ready' })], TEST_TITLE)
    expect(map.get(momentKey('m1', 'x1'))?.id).toBe('actuel')
  })

  it('accepte une file absente', () => {
    expect(jobsByMoment(null, TEST_TITLE).size).toBe(0)
    expect(jobsByMoment(undefined, TEST_TITLE).size).toBe(0)
  })
})

describe('ce qui se coche', () => {
  it('se coche sans clip, après un échec ou une annulation : la case relance', () => {
    expect(isSelectable('none')).toBe(true)
    expect(isSelectable('failed')).toBe(true)
    expect(isSelectable('cancelled')).toBe(true)
  })

  it('ne se coche pas quand le clip attend, est en pause, en cours ou prêt', () => {
    for (const s of ['queued', 'paused', 'running', 'ready'] as const) expect(isSelectable(s)).toBe(false)
  })

  it('occupe la file : en attente, en pause ou en cours', () => {
    expect(['queued', 'paused', 'running', 'ready', 'failed', 'cancelled'].filter((s) => isInQueue(s as never))).toEqual(['queued', 'paused', 'running'])
  })

  it('lit l’état d’un moment : sans clip, ou celui de son clip', () => {
    expect(cellStateOf(undefined)).toBe('none')
    expect(cellStateOf(job({ state: 'failed' }))).toBe('failed')
  })
})

describe('la file', () => {
  it('compte les clips que la file tient, pour la pastille de « Galerie »', () => {
    const q = queue([job({ state: 'running' }), job({ id: 'b', state: 'queued' }), job({ id: 'c', state: 'paused' }), job({ id: 'd', state: 'ready' }), job({ id: 'e', state: 'failed' })])
    expect(queueCount(q)).toBe(3)
    expect(queueCount(undefined)).toBe(0)
  })

  it('dit le rendu en cours, les clips qui attendent et le motif de pause', () => {
    const q = queue(
      [job({ state: 'running', progress: 0.384 }), job({ id: 'b', state: 'queued' }), job({ id: 'c', state: 'paused' })],
      { reason: 'game', message: 'Partie en cours.' },
    )
    expect(queueLine(q)).toEqual({ runningPercent: 38, waiting: 2, blockMessage: 'Partie en cours.' })
  })

  it('ne dit rien d’une file vide ou sans clip actif, et tait un motif de pause vide', () => {
    expect(queueLine(queue([]))).toBeNull()
    expect(queueLine(queue([job({ state: 'ready' })]))).toBeNull()
    expect(queueLine(undefined)).toBeNull()
    expect(queueLine(queue([job({ state: 'queued' })], { reason: '', message: 'ignoré' }))?.blockMessage).toBe('')
  })

  it('borne le pourcentage de 0 à 100', () => {
    expect(jobPercent(job({ progress: 1.7 }))).toBe(100)
    expect(jobPercent(job({ progress: -1 }))).toBe(0)
  })

  it('additionne les durées proposées', () => {
    expect(totalSeconds([8, 14, 20])).toBe(42)
    expect(totalSeconds([])).toBe(0)
  })
})

describe('le libellé et le ton d’un état', () => {
  const fr = CLIPS_TEXT.fr

  it('dit chaque état dans la langue', () => {
    expect(clipStateLabel(fr, undefined)).toBe('Pas de clip')
    expect(clipStateLabel(fr, job({ state: 'queued', position: 3 }))).toBe('Clip en file d\'attente : position 3.')
    expect(clipStateLabel(fr, job({ state: 'running', progress: 0.38 }))).toBe('Génération du clip : 38 %')
    expect(clipStateLabel(fr, job({ state: 'ready' }))).toBe('Le clip est prêt.')
    expect(clipStateLabel(fr, job({ state: 'cancelled' }))).toBe('Annulé')
    expect(clipStateLabel(CLIPS_TEXT.en, job({ state: 'running', progress: 0.38 }))).toBe('Generating the clip: 38%')
  })

  it('préfère le texte du serveur pour une pause, et le complète pour un échec', () => {
    expect(clipStateLabel(fr, job({ state: 'paused', message: 'En attente de la fin de la partie.' }))).toBe('En attente de la fin de la partie.')
    expect(clipStateLabel(fr, job({ state: 'paused' }))).toBe(fr.state.paused)
    expect(clipStateLabel(fr, job({ state: 'failed', message: 'Le rendu a échoué.' }))).toBe('La génération du clip a échoué. Le rendu a échoué.')
  })

  it('colore comme les badges d’état de l’administration', () => {
    expect(clipStateToneClass('queued')).toBe('text-info')
    expect(clipStateToneClass('running')).toBe('text-info')
    expect(clipStateToneClass('ready')).toBe('text-success')
    expect(clipStateToneClass('failed')).toBe('text-destructive')
    expect(clipStateToneClass('paused')).toBe('text-warning')
    expect(clipStateToneClass('cancelled')).toBe('text-muted-foreground')
    expect(clipStateToneClass('none')).toBe('text-muted-foreground')
  })
})

describe('diskWarning', () => {
  it('rend le message du serveur quand le seuil est dépassé', () => {
    expect(diskWarning({ ...queue([]), over_warn: true, warn_message: 'Disque presque plein' })).toBe('Disque presque plein')
  })

  it('rend vide sous le seuil, sans message ou sans file lue', () => {
    expect(diskWarning({ ...queue([]), over_warn: false, warn_message: 'x' })).toBe('')
    expect(diskWarning({ ...queue([]), over_warn: true, warn_message: '' })).toBe('')
    expect(diskWarning(undefined)).toBe('')
  })
})
