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
  precisionBarSegments,
  precisionCaption,
  precisionGridClass,
  precisionInfoText,
  precisionLegendKeys,
  precisionLegendLabel,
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
  head: { state: 'known', head_hits: 26, share: 26 / 91, bar_share: 26 / 91 },
}
const TOTAL: PrecisionLine = {
  label: 'Toutes armes',
  shots: 1840,
  hits: 758,
  accuracy: 758 / 1840,
  head: { state: 'known', head_hits: 98, share: 0.17, bar_share: 98 / 758 },
}
const SENTINEL: PrecisionLine = {
  weapon_id: 'sentinel',
  label: 'Rayon de Sentinelle',
  shots: 840,
  hits: 390,
  accuracy: 0.464,
  approximate: true,
  head: { state: 'no_head' },
}
const NEEDLER: PrecisionLine = {
  weapon_id: 'needler',
  label: 'Needler',
  shots: 46,
  hits: 19,
  accuracy: 19 / 46,
  head: { state: 'no_head' },
}
const UNKNOWN_TOTAL: PrecisionLine = {
  label: '',
  shots: 540,
  hits: 228,
  accuracy: 228 / 540,
  head: { state: 'unknown' },
}
const H5_LINE: PrecisionLine = {
  weapon_id: 'h5-br',
  label: 'BR',
  shots: 212,
  hits: 91,
  accuracy: 91 / 212,
  head: { state: 'unavailable' },
}

const block = (weapons: PrecisionLine[], total = TOTAL): PrecisionBlock => ({
  total,
  weapons,
  head_capable: true,
  detail: 'available',
  match_count: 6,
})

describe('C1 — largeurs de la grille', () => {
  it('pleine largeur : 10em / 1fr / 9.5em, écart 12 px, et 6.5em / 1fr / 8.6em, écart 8 px, sous 560 px (35rem) de conteneur', () => {
    const cls = precisionGridClass('full')
    expect(cls).toContain('grid-cols-[minmax(0,10em)_minmax(0,1fr)_9.5em]')
    expect(cls).toContain('gap-3')
    expect(cls).toContain('@max-[35rem]/precision:grid-cols-[minmax(0,6.5em)_minmax(0,1fr)_8.6em]')
    expect(cls).toContain('@max-[35rem]/precision:gap-2')
  })

  it('comparaison : 7.5em / 1fr / 8.8em, écart 8 px, sans variante étroite', () => {
    const cls = precisionGridClass('compare')
    expect(cls).toContain('grid-cols-[minmax(0,7.5em)_minmax(0,1fr)_8.8em]')
    expect(cls).toContain('gap-2')
    expect(cls).not.toContain('@max-')
  })
})

describe('C3 — barre tête puis corps, largeurs rapportées aux tirs', () => {
  it('212 tirs, 91 touches, 26 têtes : tête = 42,92 % × (26 / 91, affiché 29 %), corps = le reste de la précision', () => {
    const segs = precisionBarSegments(BR75)
    expect(segs.map((s) => s.kind)).toEqual(['head', 'body'])
    const accuracyPct = (91 / 212) * 100
    expect(accuracyPct).toBeCloseTo(42.92, 2)
    expect(segs[0].widthPct).toBeCloseTo(accuracyPct * (26 / 91), 6)
    expect(segs[0].widthPct).toBeCloseTo(12.264, 3)
    expect(segs[1].widthPct).toBeCloseTo(accuracyPct - segs[0].widthPct, 6)
    expect(segs[1].widthPct).toBeCloseTo(30.66, 2)
    // Le manqué est le fond de la piste : rien n'est dessiné au-delà de la précision.
    expect(segs[0].widthPct + segs[1].widthPct).toBeCloseTo(accuracyPct, 6)
  })

  it('« Toutes armes » : la part rose vient de bar_share (têtes / touches de toutes les armes), pas de share', () => {
    const segs = precisionBarSegments(TOTAL)
    expect(segs[0].widthPct).toBeCloseTo((758 / 1840) * (98 / 758) * 100, 6)
  })

  it('bornée : une précision hors de 0..1 ne déborde pas de la piste', () => {
    const segs = precisionBarSegments({ ...NEEDLER, accuracy: 1.4 })
    expect(segs[0].widthPct).toBe(100)
  })
})

describe('C4 — têtes inconnues : un seul segment gris', () => {
  it('largeur = précision', () => {
    const segs = precisionBarSegments(UNKNOWN_TOTAL)
    expect(segs).toHaveLength(1)
    expect(segs[0].kind).toBe('unknown')
    expect(segs[0].widthPct).toBeCloseTo((228 / 540) * 100, 6)
  })
})

describe('C5 — arme sans tête et Halo 5 : un seul segment bleu', () => {
  it.each([
    ['arme sans tête', NEEDLER],
    ['Halo 5', H5_LINE],
  ])('%s', (_cas, line) => {
    const segs = precisionBarSegments(line)
    expect(segs).toHaveLength(1)
    expect(segs[0].kind).toBe('body')
    expect(segs[0].widthPct).toBeCloseTo(line.accuracy * 100, 6)
  })
})

describe('C6 — valeur et petit texte', () => {
  it('une décimale, « ≈ » si approximative', () => {
    expect(formatPrecisionValue(BR75, 'fr')).toBe(`42,9${PS}%`)
    expect(formatPrecisionValue(SENTINEL, 'fr')).toBe(`≈ 46,4${PS}%`)
    expect(formatPrecisionValue(BR75, 'en')).toBe('42.9%')
    expect(formatPrecisionValue(SENTINEL, 'en')).toBe('≈ 46.4%')
  })

  it('têtes connues : « têtes 29 % des touches » (entier), avec le carré rose', () => {
    expect(precisionCaption(BR75, 'fr')).toEqual({ dot: true, text: `têtes 29${PS}% des touches` })
    expect(precisionCaption(BR75, 'en')).toEqual({ dot: true, text: 'heads 29% of hits' })
  })

  it('arme sans tête : « sans tête » ; inconnues : « têtes — » ; Halo 5 : rien', () => {
    expect(precisionCaption(NEEDLER, 'fr')).toEqual({ dot: false, text: 'sans tête' })
    expect(precisionCaption(UNKNOWN_TOTAL, 'fr')).toEqual({ dot: false, text: 'têtes —' })
    expect(precisionCaption(H5_LINE, 'fr')).toBeNull()
    expect(precisionCaption(NEEDLER, 'en')).toEqual({ dot: false, text: 'no headshots' })
    expect(precisionCaption(UNKNOWN_TOTAL, 'en')).toEqual({ dot: false, text: 'heads —' })
  })
})

describe('C7 — choix de la légende', () => {
  const r = (line: PrecisionLine) => precisionLineRow(line, 'fr')

  it('Infinite : trois entrées quand rien n’est inconnu ni estimé', () => {
    expect(precisionLegendKeys([r(TOTAL), r(BR75), r(NEEDLER)], true)).toEqual(['head', 'body', 'miss'])
  })

  it('« Tête ou corps inconnu » seulement si une ligne a des têtes inconnues', () => {
    expect(precisionLegendKeys([r(UNKNOWN_TOTAL)], true)).toEqual(['head', 'body', 'miss', 'unknown'])
  })

  it('« ≈ estimé » seulement si une ligne est approximative', () => {
    expect(precisionLegendKeys([r(TOTAL), r(SENTINEL)], true)).toEqual(['head', 'body', 'miss', 'approx'])
  })

  it('une ligne grisée ne compte pas', () => {
    expect(precisionLegendKeys([r(BR75), precisionOffRow('x', 'X', 'film_incomplete')], true)).toEqual([
      'head',
      'body',
      'miss',
    ])
  })

  it('Halo 5 : deux entrées, « Touché » et « Manqué »', () => {
    const keys = precisionLegendKeys([r(H5_LINE)], false)
    expect(keys).toEqual(['hit', 'miss'])
    expect(keys.map((k) => precisionLegendLabel(k, 'fr'))).toEqual(['Touché', 'Manqué'])
    expect(keys.map((k) => precisionLegendLabel(k, 'en'))).toEqual(['Hit', 'Missed'])
  })

  it('libellés des entrées Infinite, en français et en anglais', () => {
    const keys = ['head', 'body', 'miss', 'unknown', 'approx'] as const
    expect(keys.map((k) => precisionLegendLabel(k, 'fr'))).toEqual([
      'Tête',
      'Corps',
      'Manqué',
      'Tête ou corps inconnu',
      '≈ estimé',
    ])
    expect(keys.map((k) => precisionLegendLabel(k, 'en'))).toEqual([
      'Head',
      'Body',
      'Missed',
      'Head or body unknown',
      '≈ estimated',
    ])
  })
})

describe('C8 — aide (i)', () => {
  it('Infinite, texte exact', () => {
    expect(precisionInfoText(true, 'fr')).toBe(
      'Précision : touches sur tirs, toutes armes d’après le compteur du jeu. Part des têtes : touches à la tête sur touches des armes qui peuvent toucher la tête ; un peu sous-estimée (environ 7 % des têtes ne sont pas vues), jamais gonflée.',
    )
    expect(precisionInfoText(true, 'en')).toBe(
      'Accuracy: hits over shots, all weapons from the game’s counter. Head share: headshot hits over hits from weapons that can headshot; slightly underestimated (about 7% of headshots are not seen), never inflated.',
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

  it('« Toutes armes »', () => {
    const fr = precisionTooltipLines(precisionRowsFromBlock(block([]), DEFAULT_PRECISION_SORT, 'fr').total, 'fr')
    expect(fr).toEqual([
      `Toutes armes · 1${NB}840 tirs`,
      `Précision 41,2${PS}% (758 touches)`,
      `Têtes 17${PS}% des touches d’armes à tête (98)`,
    ])
    const en = precisionTooltipLines(precisionRowsFromBlock({ ...block([]), total: { ...TOTAL, label: 'All weapons' } }, DEFAULT_PRECISION_SORT, 'en').total, 'en')
    expect(en).toEqual([
      'All weapons · 1,840 shots',
      'Accuracy 41.2% (758 hits)',
      'Heads 17% of hits from headshot weapons (98)',
    ])
  })

  it('approximative : deuxième ligne avec « ≈ » ; arme sans tête : troisième ligne', () => {
    expect(tip(SENTINEL, 'fr')).toEqual([
      'Rayon de Sentinelle · 840 tirs',
      `Précision ≈ 46,4${PS}% (390 touches)`,
      'Arme sans tir à la tête',
    ])
    expect(tip(SENTINEL, 'en')).toEqual([
      'Rayon de Sentinelle · 840 shots',
      'Accuracy ≈ 46.4% (390 hits)',
      'Weapon cannot headshot',
    ])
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
