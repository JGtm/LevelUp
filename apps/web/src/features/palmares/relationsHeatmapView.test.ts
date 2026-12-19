import { describe, expect, it } from 'vitest'

import type { RelationsMomentsResponse } from '@/lib/api/types'

import { getPalmaresText } from './i18n'
import {
  buildDayMomentLayout,
  buildRelationsHeatmapView,
  dayMomentColumn,
  mondayFirstDay,
  MOMENTS_PER_DAY,
} from './relationsHeatmapView'
import { buildBucketPoints } from './RelationsMomentsHeatmap'

const FR = getPalmaresText('fr').relations.moments
const EN = getPalmaresText('en').relations.moments

// Jours du serveur : 0=dimanche … 6=samedi.
const DIMANCHE = 0
const LUNDI = 1
const SAMEDI = 6
// Moments du serveur.
const MATIN = 0
const NUIT = 3

function reponse(partial: Partial<RelationsMomentsResponse>): RelationsMomentsResponse {
  return {
    heatmap: [],
    heatmap_dow: [],
    heatmap_day_moment: [],
    rivalries: [],
    top_relations: 12,
    ...partial,
  }
}

describe('mondayFirstDay', () => {
  it('range le lundi en premier et le dimanche en dernier', () => {
    expect(mondayFirstDay(LUNDI)).toBe(0)
    expect(mondayFirstDay(SAMEDI)).toBe(5)
    expect(mondayFirstDay(DIMANCHE)).toBe(6)
  })
})

describe('buildDayMomentLayout', () => {
  it('sept jours de quatre moments, un séparateur entre deux jours, lundi d’abord', () => {
    const { labels, layout } = buildDayMomentLayout(FR)
    // 28 colonnes de moment + 6 séparateurs.
    expect(labels).toHaveLength(7 * MOMENTS_PER_DAY + 6)
    expect(layout.columnLabels).toHaveLength(labels.length)
    expect(layout.groups.filter((g) => g.label !== '')).toHaveLength(7)
    expect(layout.groups.map((g) => g.label).filter(Boolean)).toEqual([
      'Lun', 'Mar', 'Mer', 'Jeu', 'Ven', 'Sam', 'Dim',
    ])
    // Les spans couvrent exactement les colonnes.
    expect(layout.groups.reduce((n, g) => n + g.span, 0)).toBe(labels.length)
    expect(labels[0]).toBe('Lun matin')
    expect(labels[3]).toBe('Lun nuit')
    expect(labels.at(-1)).toBe('Dim nuit')
  })

  it('identités de colonnes uniques (le wrapper de grille déduit ses axes de leur ordre)', () => {
    for (const text of [FR, EN]) {
      const { labels } = buildDayMomentLayout(text)
      expect(new Set(labels).size).toBe(labels.length)
    }
  })

  it('étiquette courte sous chaque moment, vide sous un séparateur', () => {
    const { layout } = buildDayMomentLayout(FR)
    expect(layout.columnLabels.slice(0, 5)).toEqual(['Matin', 'Ap.-m.', 'Soir', 'Nuit', ''])
  })

  it('suit la langue : libellés anglais', () => {
    const { labels, layout } = buildDayMomentLayout(EN)
    expect(labels[0]).toBe('Mon morning')
    expect(layout.columnLabels.slice(0, 4)).toEqual(['Morn.', 'Aft.', 'Eve.', 'Night'])
  })
})

describe('dayMomentColumn', () => {
  it('place le lundi matin en première colonne et le dimanche nuit en dernière', () => {
    expect(dayMomentColumn(LUNDI, MATIN)).toBe(0)
    expect(dayMomentColumn(DIMANCHE, NUIT)).toBe(7 * MOMENTS_PER_DAY + 6 - 1)
  })

  it('saute la colonne de séparation entre deux jours', () => {
    // Lundi nuit = 3, séparateur = 4, mardi matin = 5.
    expect(dayMomentColumn(LUNDI, NUIT)).toBe(3)
    expect(dayMomentColumn(2, MATIN)).toBe(5)
  })
})

describe('buildRelationsHeatmapView', () => {
  it('découpage par jour et moment : cellules rangées lundi d’abord, nuit comprise', () => {
    const data = reponse({
      heatmap_day_moment: [
        // Match du lundi à 2 h : le serveur l’a déjà rattaché à « dimanche, nuit ».
        { xuid: 'x1', gamertag: 'Foe', day_of_week: DIMANCHE, moment: NUIT, count: 3 },
        { xuid: 'x1', gamertag: 'Foe', day_of_week: LUNDI, moment: MATIN, count: 4 },
      ],
    })
    const view = buildRelationsHeatmapView('daymoment', data, FR)
    expect(view.dayMoment).toBeDefined()
    expect(view.bucketTypeLabel).toBe('Jour et moment')

    const points = buildBucketPoints(view.cells, view.bucketLabels)
    expect(points).toHaveLength(view.bucketLabels.length)
    const valeurs = (x: string) => points.find((p) => p.x === x)?.value
    expect(valeurs('Lun matin')).toBe(4)
    expect(valeurs('Dim nuit')).toBe(3)
    // Une colonne sans rencontre est émise vide, un séparateur aussi.
    expect(valeurs('Lun nuit')).toBeNull()
    expect(points.filter((p) => p.value != null)).toHaveLength(2)
  })

  it('même plafond de 12 relations que les autres découpages', () => {
    const cells = Array.from({ length: 20 }, (_, i) => ({
      xuid: `x${i}`,
      gamertag: `P${i}`,
      day_of_week: LUNDI,
      moment: MATIN,
      count: i + 1,
    }))
    const view = buildRelationsHeatmapView('daymoment', reponse({ heatmap_day_moment: cells }), FR)
    const points = buildBucketPoints(view.cells, view.bucketLabels)
    expect(new Set(points.map((p) => p.y)).size).toBe(12)
  })

  it('un serveur sans heatmap_day_moment (null) rend une grille vide, sans erreur', () => {
    const data = reponse({ heatmap_day_moment: null as unknown as [] })
    const view = buildRelationsHeatmapView('daymoment', data, FR)
    expect(view.cells).toEqual([])
  })

  it('découpage par jour : lundi d’abord, pas de mise en page par groupes', () => {
    const data = reponse({
      heatmap_dow: [
        { xuid: 'x1', gamertag: 'Foe', day_of_week: DIMANCHE, count: 2 },
        { xuid: 'x1', gamertag: 'Foe', day_of_week: LUNDI, count: 5 },
      ],
    })
    const view = buildRelationsHeatmapView('day', data, FR)
    expect(view.dayMoment).toBeUndefined()
    expect(view.bucketLabels).toEqual(['Lun', 'Mar', 'Mer', 'Jeu', 'Ven', 'Sam', 'Dim'])
    expect(view.cells.map((c) => c.bucket).sort()).toEqual([0, 6])
    expect(view.bucketTypeLabel).toBe('Jour')
  })

  it('découpage par heure : 24 créneaux', () => {
    const data = reponse({ heatmap: [{ xuid: 'x1', gamertag: 'Foe', hour: 19, count: 7 }] })
    const view = buildRelationsHeatmapView('hour', data, FR)
    expect(view.bucketLabels).toHaveLength(24)
    expect(view.bucketLabels[19]).toBe('19h')
    expect(view.cells[0].bucket).toBe(19)
    expect(view.bucketTypeLabel).toBe('Créneau')
  })
})
