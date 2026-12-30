/**
 * Tests de la logique du bloc « Précision » : largeurs de la barre, formats, tri, légende, aide (i) et
 * infobulles (plan de l'affichage de la précision, 4.1, 4.8 et tableau de conformité 4.9).
 *
 * Les nombres formatés par `Intl` portent en français une espace insécable devant « % » et une espace
 * fine insécable entre les milliers : les chaînes attendues les écrivent explicitement (`PS`, `NB`).
 */
import { describe, expect, it } from 'vitest'

import type { PrecisionBlock, PrecisionLine } from '@/lib/api/types'
import {
  DEFAULT_PRECISION_SORT,
  formatPrecisionValue,
  matchesLabel,
  matchesShotsLabel,
  PRECISION_BAR_CELL,
  PRECISION_VALUE_CELL,
  precisionGridClass,
  precisionInfoText,
  precisionLineKey,
  precisionLineRow,
  precisionNoticeText,
  precisionOffRow,
  precisionOffText,
  precisionRowsFromBlock,
  precisionTooltipLines,
  shotsLabel,
  sortPrecisionLines,
  toggleSortDir,
} from './precisionBlock.logic'

/** Espace insécable devant « % » (U+00A0). */
const PS = '\u00a0'
/** Espace fine insécable des milliers (U+202F). */
const NB = '\u202f'

/** BR75 du match classique de la maquette : 212 tirs, 91 touches, 26 têtes. */
const BR75: PrecisionLine = {
  weapon_id: 'br75',
  label: 'BR75',
  shots: 212,
  hits: 91,
  accuracy: 91 / 212,
  zones: { state: 'unknown' }, head: { state: 'known', head_hits: 26, share: 26 / 91 },
}
const TOTAL: PrecisionLine = {
  label: 'Toutes armes',
  shots: 1840,
  hits: 758,
  accuracy: 758 / 1840,
  zones: { state: 'unknown' }, head: { state: 'known', head_hits: 98, share: 0.17 },
}
const SENTINEL: PrecisionLine = {
  weapon_id: 'sentinel',
  label: 'Rayon de Sentinelle',
  shots: 840,
  hits: 390,
  accuracy: 0.464,
  approximate: true,
  zones: { state: 'unknown' }, head: { state: 'unavailable' },
}
const NEEDLER: PrecisionLine = {
  weapon_id: 'needler',
  label: 'Needler',
  shots: 46,
  hits: 19,
  accuracy: 19 / 46,
  zones: { state: 'unknown' }, head: { state: 'unavailable' },
}
const UNKNOWN_TOTAL: PrecisionLine = {
  label: '',
  shots: 540,
  hits: 228,
  accuracy: 228 / 540,
  zones: { state: 'unknown' }, head: { state: 'unknown' },
}
const H5_LINE: PrecisionLine = {
  weapon_id: 'h5-br',
  label: 'BR',
  shots: 212,
  hits: 91,
  accuracy: 91 / 212,
  zones: { state: 'unavailable' }, head: { state: 'unavailable' },
}

const block = (weapons: PrecisionLine[], total = TOTAL): PrecisionBlock => ({
  total,
  weapons,
  zones_capable: true,
  detail: 'available',
  match_count: 6,
})

describe('C1 — largeurs de la grille', () => {
  it('sous 560 px (35rem) de liste : libellé et valeur sur une ligne, la barre dessous sur toute la largeur', () => {
    for (const layout of ['full', 'compare'] as const) {
      expect(precisionGridClass(layout).split(' ')).toContain('@min-[22rem]/precision-rows:grid-cols-[minmax(0,1fr)_auto]')
    }
    expect(PRECISION_BAR_CELL).toContain('order-3 @min-[22rem]/precision-rows:col-span-2')
    expect(PRECISION_VALUE_CELL).toContain('order-2')
  })

  it('au-delà : trois colonnes, 12em / 1fr / 9.5em en page, 11em / 1fr / 8.8em en comparaison', () => {
    expect(precisionGridClass('full')).toContain('@min-[35rem]/precision-rows:grid-cols-[minmax(0,12em)_minmax(0,1fr)_9.5em]')
    expect(precisionGridClass('compare')).toContain('@min-[35rem]/precision-rows:grid-cols-[minmax(0,11em)_minmax(0,1fr)_8.8em]')
  })
})

describe('C6 — valeur et petit texte', () => {
  it('une décimale, « ≈ » si approximative', () => {
    expect(formatPrecisionValue(BR75, 'fr')).toBe(`42,9${PS}%`)
    expect(formatPrecisionValue(SENTINEL, 'fr')).toBe(`≈ 46,4${PS}%`)
    expect(formatPrecisionValue(BR75, 'en')).toBe('42.9%')
    expect(formatPrecisionValue(SENTINEL, 'en')).toBe('≈ 46.4%')
  })
})

describe('C8 — aide (i)', () => {
  it('Infinite, texte exact', () => {
    expect(precisionInfoText(true, 'fr')).toBe(
      'Précision : touches sur tirs, toutes armes d’après le compteur du jeu. Zones : part des touches par zone du corps de la cible, d’après le film, sur les matchs dont le film donne les zones.',
    )
    expect(precisionInfoText(true, 'en')).toBe(
      'Accuracy: hits over shots, all weapons from the game’s counter. Zones: share of hits per body zone of the target, from the film, over the matches whose film gives the zones.',
    )
  })

  it('Halo 5, texte exact', () => {
    expect(precisionInfoText(false, 'fr')).toBe('Précision : touches sur tirs, d’après le compteur du jeu.')
    expect(precisionInfoText(false, 'en')).toBe('Accuracy: hits over shots, from the game’s counter.')
  })
})

describe('C9 — tri', () => {
  const lines = [NEEDLER, BR75, SENTINEL]

  it('défaut : nombre de tirs, décroissant', () => {
    expect(DEFAULT_PRECISION_SORT).toEqual({ key: 'shots', dir: 'desc' })
    expect(sortPrecisionLines(lines, DEFAULT_PRECISION_SORT).map((l) => l.label)).toEqual([
      'Rayon de Sentinelle',
      'BR75',
      'Needler',
    ])
  })

  it('tirs croissants, précision décroissante et croissante', () => {
    expect(sortPrecisionLines(lines, { key: 'shots', dir: 'asc' }).map((l) => l.label)).toEqual([
      'Needler',
      'BR75',
      'Rayon de Sentinelle',
    ])
    expect(sortPrecisionLines(lines, { key: 'accuracy', dir: 'desc' }).map((l) => l.label)).toEqual([
      'Rayon de Sentinelle',
      'BR75',
      'Needler',
    ])
    expect(sortPrecisionLines(lines, { key: 'accuracy', dir: 'asc' }).map((l) => l.label)).toEqual([
      'Needler',
      'BR75',
      'Rayon de Sentinelle',
    ])
  })

  it('ne modifie pas la liste reçue', () => {
    const copy = [...lines]
    sortPrecisionLines(lines, { key: 'shots', dir: 'asc' })
    expect(lines).toEqual(copy)
  })

  it('le sens bascule', () => {
    expect(toggleSortDir('desc')).toBe('asc')
    expect(toggleSortDir('asc')).toBe('desc')
  })

  it('« Toutes armes » reste en tête : le tri ne range que les armes', () => {
    const { total, rows } = precisionRowsFromBlock(block(lines), { key: 'shots', dir: 'asc' }, 'fr')
    expect(total.label).toBe('Toutes armes')
    expect(total.line).toBe(TOTAL)
    expect(rows.map((r) => r.label)).toEqual(['Needler', 'BR75', 'Rayon de Sentinelle'])
  })

  it('« Toutes armes » porte le libellé résolu par le serveur, dans la langue de la requête', () => {
    const served = { ...block(lines), total: { ...TOTAL, label: 'All weapons (served)' } }
    expect(precisionRowsFromBlock(served, { key: 'shots', dir: 'desc' }, 'fr').total.label).toBe('All weapons (served)')
  })
})

describe('C10 — infobulles exactes (4.8)', () => {
  const tip = (line: PrecisionLine, locale: 'fr' | 'en', label?: string) =>
    precisionTooltipLines(precisionLineRow(line, locale, label ? { label } : {}), locale)

  it('arme, têtes connues', () => {
    expect(tip(BR75, 'fr')).toEqual(['BR75 · 212 tirs', `Précision 42,9${PS}% (91 touches)`, `Têtes 29${PS}% des touches (26)`])
    expect(tip(BR75, 'en')).toEqual(['BR75 · 212 shots', 'Accuracy 42.9% (91 hits)', 'Heads 29% of hits (26)'])
  })

  it('arme dont toutes les touches sont sans zone : mention « sans zone », pas 0 %', () => {
    const m41: PrecisionLine = {
      weapon_id: 'm41',
      label: 'M41',
      shots: 100,
      hits: 40,
      accuracy: 0.4,
      zones: { state: 'known', hits: 40, none: 40 },
      head: { state: 'known', head_hits: 0, share: 0 },
    }
    expect(tip(m41, 'fr')).toEqual(['M41 · 100 tirs', `Précision 40,0${PS}% (40 touches)`, 'Têtes : sans zone'])
    expect(tip(m41, 'en')).toEqual(['M41 · 100 shots', 'Accuracy 40.0% (40 hits)', 'Heads: no zone'])
  })

  it('« Toutes armes »', () => {
    const fr = precisionTooltipLines(precisionRowsFromBlock(block([]), DEFAULT_PRECISION_SORT, 'fr').total, 'fr')
    expect(fr).toEqual([
      `Toutes armes · 1${NB}840 tirs`,
      `Précision 41,2${PS}% (758 touches)`,
      `Têtes 17${PS}% des touches (98)`,
    ])
    const en = precisionTooltipLines(precisionRowsFromBlock({ ...block([]), total: { ...TOTAL, label: 'All weapons' } }, DEFAULT_PRECISION_SORT, 'en').total, 'en')
    expect(en).toEqual([
      'All weapons · 1,840 shots',
      'Accuracy 41.2% (758 hits)',
      'Heads 17% of hits (98)',
    ])
  })

  it('approximative : deuxième ligne avec « ≈ »', () => {
    expect(tip(SENTINEL, 'fr')).toEqual(['Rayon de Sentinelle · 840 tirs', `Précision ≈ 46,4${PS}% (390 touches)`])
    expect(tip(SENTINEL, 'en')).toEqual(['Rayon de Sentinelle · 840 shots', 'Accuracy ≈ 46.4% (390 hits)'])
  })

  it('têtes inconnues', () => {
    expect(tip(UNKNOWN_TOTAL, 'fr', 'Toutes armes')[2]).toBe('Têtes inconnues : film incomplet')
    expect(tip(UNKNOWN_TOTAL, 'en', 'All weapons')[2]).toBe('Heads unknown: incomplete film')
  })

  it('Halo 5 : les deux premières lignes seulement', () => {
    expect(tip(H5_LINE, 'fr')).toEqual(['BR · 212 tirs', `Précision 42,9${PS}% (91 touches)`])
    expect(tip(H5_LINE, 'en')).toEqual(['BR · 212 shots', 'Accuracy 42.9% (91 hits)'])
  })

  it('touches fractionnaires : arrondies à l’entier', () => {
    expect(tip({ ...SENTINEL, hits: 390.4 }, 'fr')[1]).toBe(`Précision ≈ 46,4${PS}% (390 touches)`)
  })
})

describe('C12 — textes des lignes grisées', () => {
  it('trois raisons, en français et en anglais', () => {
    expect(precisionOffText('not_in_session', 'fr')).toBe('non utilisée dans cette session')
    expect(precisionOffText('weapon_unused', 'fr')).toBe('arme non utilisée')
    expect(precisionOffText('film_incomplete', 'fr')).toBe('film incomplet')
    expect(precisionOffText('not_in_session', 'en')).toBe('not used in this session')
    expect(precisionOffText('weapon_unused', 'en')).toBe('weapon not used')
    expect(precisionOffText('film_incomplete', 'en')).toBe('incomplete film')
  })

  it('petit texte « — » par défaut', () => {
    expect(precisionOffRow('k', 'Needler', 'not_in_session')).toEqual({
      key: 'k',
      label: 'Needler',
      sub: '—',
      off: 'not_in_session',
    })
  })
})

describe('libellés sous le nom', () => {
  it('tirs, matchs, matchs et tirs', () => {
    expect(shotsLabel(212, 'fr')).toBe('212 tirs')
    expect(shotsLabel(1, 'fr')).toBe('1 tir')
    expect(shotsLabel(3720, 'en')).toBe('3,720 shots')
    expect(matchesLabel(14, 'fr')).toBe('14 matchs')
    expect(matchesLabel(1, 'en')).toBe('1 match')
    expect(matchesShotsLabel(6, 3720, 'fr')).toBe(`6 matchs · 3${NB}720 tirs`)
    expect(matchesShotsLabel(6, 3720, 'en')).toBe('6 matches · 3,720 shots')
  })

  it('« Toutes armes » d’une session : « 6 matchs · 3 720 tirs » sur demande', () => {
    const b = { ...block([BR75]), total: { ...TOTAL, shots: 3720 } }
    const { total, rows } = precisionRowsFromBlock(b, DEFAULT_PRECISION_SORT, 'fr', { totalWithMatches: true })
    expect(total.sub).toBe(`6 matchs · 3${NB}720 tirs`)
    expect(rows[0].sub).toBe('212 tirs')
    expect(rows[0].key).toBe('br75')
  })
})

describe('cadre pointillé du match (4.2)', () => {
  it('incomplet, absent, rien quand le détail est lu', () => {
    expect(precisionNoticeText('incomplete', 'fr')).toBe(
      'Le film de ce match est incomplet : ni détail par arme, ni part des têtes. La précision vient du compteur du jeu.',
    )
    expect(precisionNoticeText('unread', 'fr')).toBe(
      'Le film de ce match n’est pas lu : ni détail par arme, ni part des têtes. La précision vient du compteur du jeu.',
    )
    expect(precisionNoticeText('incomplete', 'en')).toMatch(/^This match’s film is incomplete/)
    expect(precisionNoticeText('unread', 'en')).toMatch(/^This match’s film has not been read/)
    expect(precisionNoticeText('available', 'fr')).toBeNull()
  })
})

describe('precisionLineKey', () => {
  it('identifiant de l’arme, à défaut (absent ou vide) le libellé', () => {
    const base = { label: 'Arme', shots: 1 } as PrecisionLine
    expect(precisionLineKey({ ...base, weapon_id: 'br75' })).toBe('br75')
    expect(precisionLineKey({ ...base, weapon_id: '' })).toBe('Arme')
    expect(precisionLineKey({ ...base, weapon_id: undefined })).toBe('Arme')
    expect(precisionLineRow({ ...base, weapon_id: '' }, 'fr').key).toBe('Arme')
  })
})
