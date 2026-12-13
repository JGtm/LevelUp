/**
 * Tests de rendu du bloc « Précision » (jsdom) : chaque ligne C1 à C12 du tableau de conformité du plan de
 * l'affichage de la précision (4.9) et les lignes Z13 à Z19 du plan des zones (4.8) sont affirmées ici sur le
 * DOM, en complément des tests de la logique.
 */
import { act, fireEvent, render, screen, within } from '@testing-library/react'
import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { zoneRampColor } from '@/lib/accessibility/zoneRamp'
import { useAppShellStore } from '@/stores/appShellStore'
import { useSettingsDraftStore } from '@/stores/settingsDraftStore'

import { PrecisionBlock } from './PrecisionBlock'
import { precisionLineRow, precisionOffRow, type PrecisionRow } from './precisionBlock.logic'
import type { PrecisionLine } from '@/lib/api/types'

afterEach(() => useAppShellStore.setState({ locale: 'fr' }))

const PS = '\u00a0'
const NB = '\u202f'

/** BR75 du match classique de la maquette : 212 tirs, 91 touches, 26 à la tête, 8 sans zone. */
const BR75: PrecisionLine = {
  weapon_id: 'br75',
  label: 'BR75',
  shots: 212,
  hits: 91,
  accuracy: 91 / 212,
  head: { state: 'known', head_hits: 26, share: 26 / 91 },
  zones: { state: 'known', hits: 91, head: 26, chest: 30, pelvis: 5, left_arm: 6, right_arm: 6, left_leg: 5, right_leg: 5, none: 8 },
}
const TOTAL: PrecisionLine = {
  label: '',
  shots: 1840,
  hits: 758,
  accuracy: 758 / 1840,
  head: { state: 'known', head_hits: 129, share: 129 / 758 },
  zones: { state: 'known', hits: 758, head: 129, chest: 300, pelvis: 60, left_arm: 50, right_arm: 50, left_leg: 50, right_leg: 50, none: 69 },
}
/** Arme dont toutes les touches sont « sans zone » (D-13). */
const M41: PrecisionLine = {
  weapon_id: 'm41',
  label: 'M41',
  shots: 100,
  hits: 40,
  accuracy: 0.4,
  approximate: true,
  head: { state: 'known', head_hits: 0, share: 0 },
  zones: { state: 'known', hits: 40, none: 40 },
}
const UNKNOWN_TOTAL: PrecisionLine = {
  label: '',
  shots: 540,
  hits: 228,
  accuracy: 228 / 540,
  head: { state: 'unknown' },
  zones: { state: 'unknown' },
}
const H5_TOTAL: PrecisionLine = {
  label: '',
  shots: 1840,
  hits: 758,
  accuracy: 758 / 1840,
  head: { state: 'unavailable' },
  zones: { state: 'unavailable' },
}
const H5_BR: PrecisionLine = { ...BR75, weapon_id: 'h5-br', label: 'BR', head: { state: 'unavailable' }, zones: { state: 'unavailable' } }

const totalRow = (line: PrecisionLine, locale: 'fr' | 'en' = 'fr') =>
  precisionLineRow(line, locale, { key: 'total', label: locale === 'fr' ? 'Toutes armes' : 'All weapons' })
const row = (line: PrecisionLine) => precisionLineRow(line, 'fr')

function renderBlock(opts: {
  rows?: PrecisionRow[]
  total?: PrecisionLine | null
  zonesCapable?: boolean
  layout?: 'full' | 'compare'
  notice?: string
  selectedKey?: string
  onSelect?: (key: string) => void
}) {
  const total = opts.total === null ? null : totalRow(opts.total ?? TOTAL)
  return render(
    <PrecisionBlock
      zonesCapable={opts.zonesCapable ?? true}
      total={total}
      rows={opts.rows ?? [row(BR75), row(M41)]}
      layout={opts.layout}
      context="Houseki · Assassin"
      notice={opts.notice}
      selectedKey={opts.selectedKey}
      onSelect={opts.onSelect}
    />,
  )
}

const segments = (key: string) =>
  Array.from(screen.getByTestId(`precision-bar-${key}`).children) as HTMLElement[]

/** Couleur telle que jsdom la normalise (`rgb(...)`). */
const asCssColor = (color: string) => {
  const probe = document.createElement('div')
  probe.style.backgroundColor = color
  return probe.style.backgroundColor
}

/** Teinte d'un palier pour la palette et le thème que les composants lisent dans les réglages. */
const rampColor = (step: 0 | 1 | 2 | 3 | 4) => {
  const { colorPalette, theme } = useSettingsDraftStore.getState().localUiPrefs
  return zoneRampColor(colorPalette, theme, step)
}

const tipLines = () => Array.from(document.body.querySelectorAll('[data-precision-tip-line]')).map((n) => n.textContent)

describe('C1 — grille de la ligne', () => {
  it('pleine largeur : 10em / 1fr / 9.5em, et 6.5em / 1fr / 8.6em sous 35rem de bloc (conteneur nommé)', () => {
    const { container } = renderBlock({})
    const r = screen.getByTestId('precision-row-br75')
    expect(r.className).toContain('grid-cols-[minmax(0,10em)_minmax(0,1fr)_9.5em]')
    expect(r.className).toContain('gap-3')
    expect(r.className).toContain('@max-[35rem]/precision:grid-cols-[minmax(0,6.5em)_minmax(0,1fr)_8.6em]')
    expect(r.className).toContain('@max-[35rem]/precision:gap-2')
    expect(r.className).toContain('py-1.5')
    expect(container.querySelector('.\\@container\\/precision')).not.toBeNull()
  })

  it('comparaison : 7.5em / 1fr / 8.8em, écart 8 px', () => {
    renderBlock({ layout: 'compare' })
    const r = screen.getByTestId('precision-row-br75')
    expect(r.className).toContain('grid-cols-[minmax(0,7.5em)_minmax(0,1fr)_8.8em]')
    expect(r.className).toContain('gap-2')
    expect(r.className).not.toContain('@max-')
  })
})

describe('C2 — ligne « Toutes armes »', () => {
  it('en tête, barre de 20 px (16 px pour une arme), valeur en 20 px, libellé gras, filet et 12 px d’air dessous', () => {
    renderBlock({})
    const rows = screen.getAllByTestId(/^precision-row-/)
    expect(rows[0]).toBe(screen.getByTestId('precision-row-total'))
    const total = rows[0]
    expect(total.className).toContain('border-b')
    expect(total.className).toContain('pb-3')
    expect(screen.getByTestId('precision-bar-total').className).toContain('h-5')
    expect(screen.getByTestId('precision-bar-br75').className).toContain('h-4')
    expect(screen.getByTestId('precision-value-total').className).toContain('text-xl')
    expect(screen.getByTestId('precision-value-br75').className).toContain('text-base')
    expect(within(total).getByText('Toutes armes').className).toContain('font-bold')
    expect(within(screen.getByTestId('precision-row-br75')).getByText('BR75').className).toContain('font-medium')
  })

  it('absente quand la page n’en a pas (Escouade)', () => {
    renderBlock({ total: null })
    expect(screen.queryByTestId('precision-row-total')).toBeNull()
  })

  it('libellé coupé par « … » avec le nom entier au survol, petit texte gris dessous', () => {
    renderBlock({})
    const name = within(screen.getByTestId('precision-row-br75')).getByText('BR75')
    expect(name.className).toContain('truncate')
    expect(name.getAttribute('title')).toBe('BR75')
    expect(within(screen.getByTestId('precision-row-br75')).getByText('212 tirs').className).toContain(
      'text-muted-foreground',
    )
  })
})

describe('Z13 — huit segments dans l’ordre, largeurs sur les tirs', () => {
  it('212 tirs, 91 touches : tête, torse, bassin, bras, jambes, sans zone ; piste bg-muted', () => {
    renderBlock({})
    const bar = screen.getByTestId('precision-bar-br75')
    expect(bar.className).toContain('bg-muted')
    expect(bar.className).toContain('rounded')
    const segs = segments('br75')
    expect(segs.map((s) => s.dataset.segment)).toEqual([
      'head',
      'chest',
      'pelvis',
      'left_arm',
      'right_arm',
      'left_leg',
      'right_leg',
      'none',
    ])
    const accuracyPct = (91 / 212) * 100
    expect(parseFloat(segs[0].style.width)).toBeCloseTo((accuracyPct * 26) / 91, 4)
    expect(parseFloat(segs[1].style.width)).toBeCloseTo((accuracyPct * 30) / 91, 4)
    expect(segs.reduce((n, s) => n + parseFloat(s.style.width), 0)).toBeCloseTo(accuracyPct, 4)
  })
})

describe('Z14 — couleurs par palier, hachures à droite, trait de 2 px, hauteurs', () => {
  it('tête au jeton de tête, sans zone au jeton gris, les autres sur la rampe de la palette', () => {
    renderBlock({})
    const segs = segments('br75')
    const by = (kind: string) => segs.find((s) => s.dataset.segment === kind) as HTMLElement
    expect(by('head').style.backgroundColor).toBe('var(--ac-precision-head)')
    expect(by('none').style.backgroundColor).toBe('var(--ac-precision-unknown)')
    expect(by('chest').style.backgroundColor).toBe(asCssColor(rampColor(4)))
    expect(by('pelvis').style.backgroundColor).toBe(asCssColor(rampColor(2)))
    expect(by('left_arm').style.backgroundColor).toBe(asCssColor(rampColor(0)))
    expect(by('left_leg').style.backgroundColor).toBe(asCssColor(rampColor(3)))
  })

  it('le trait net de 2 px de la couleur de la carte sépare deux segments, pas avant le premier', () => {
    renderBlock({})
    const segs = segments('br75')
    expect(segs[0].style.boxShadow).toBe('')
    for (const seg of segs.slice(1)) expect(seg.style.boxShadow).toBe('inset 2px 0 0 var(--card)')
  })

  it('le côté droit d’un membre est hachuré à 135°, le gauche est plein', () => {
    renderBlock({})
    const segs = segments('br75')
    const by = (kind: string) => segs.find((s) => s.dataset.segment === kind) as HTMLElement
    expect(by('right_arm').style.backgroundColor).toBe('')
    expect(by('right_arm').getAttribute('style')).toContain('repeating-linear-gradient(135deg')
    expect(by('right_leg').getAttribute('style')).toContain('repeating-linear-gradient(135deg')
    expect(by('left_arm').getAttribute('style')).not.toContain('repeating-linear-gradient')
    expect(by('left_leg').getAttribute('style')).not.toContain('repeating-linear-gradient')
  })

  it('16 px pour une arme, 20 px pour « Toutes armes »', () => {
    renderBlock({})
    expect(screen.getByTestId('precision-bar-br75').className).toContain('h-4')
    expect(screen.getByTestId('precision-bar-total').className).toContain('h-5')
  })
})

describe('Z15 — barre grise (inconnu), bleue (titre sans zones), grise « sans zone »', () => {
  it('zones inconnues : un seul segment gris, de la largeur de la précision', () => {
    renderBlock({ total: UNKNOWN_TOTAL, rows: [] })
    const segs = segments('total')
    expect(segs).toHaveLength(1)
    expect(segs[0].dataset.segment).toBe('unknown')
    expect(segs[0].style.backgroundColor).toBe('var(--ac-precision-unknown)')
    expect(parseFloat(segs[0].style.width)).toBeCloseTo((228 / 540) * 100, 4)
  })

  it('titre sans zones (Halo 5) : un seul segment bleu', () => {
    renderBlock({ total: H5_TOTAL, rows: [row(H5_BR)], zonesCapable: false })
    for (const key of ['total', 'h5-br']) {
      const segs = segments(key)
      expect(segs).toHaveLength(1)
      expect(segs[0].dataset.segment).toBe('hit')
      expect(segs[0].style.backgroundColor).toBe('var(--ac-precision-body)')
    }
  })

  it('arme sans aucune zone : un seul segment gris', () => {
    renderBlock({})
    const segs = segments('m41')
    expect(segs).toHaveLength(1)
    expect(segs[0].style.backgroundColor).toBe('var(--ac-precision-unknown)')
    expect(parseFloat(segs[0].style.width)).toBeCloseTo(40, 4)
  })
})

describe('Z16 — petit texte sous la valeur', () => {
  it('une décimale en gras 16 px ; « ≈ » si approximative', () => {
    renderBlock({})
    expect(screen.getByTestId('precision-value-br75').textContent).toBe(`42,9${PS}%`)
    expect(screen.getByTestId('precision-value-br75').className).toContain('font-semibold')
    expect(screen.getByTestId('precision-value-m41').textContent).toBe(`≈ 40,0${PS}%`)
  })

  it('têtes connues avec carré de tête de 8 px, « sans zone », « têtes — »', () => {
    renderBlock({ total: UNKNOWN_TOTAL })
    const known = screen.getByTestId('precision-caption-br75')
    expect(known.textContent).toBe(`têtes 29${PS}% des touches`)
    const dot = known.querySelector('[data-precision-dot]') as HTMLElement
    expect(dot.className).toContain('size-2')
    expect(dot.style.backgroundColor).toBe('var(--ac-precision-head)')
    expect(screen.getByTestId('precision-caption-m41').textContent).toBe('sans zone')
    expect(screen.getByTestId('precision-caption-m41').querySelector('[data-precision-dot]')).toBeNull()
    expect(screen.getByTestId('precision-caption-total').textContent).toBe('têtes —')
  })

  it('Halo 5 : rien sous la valeur', () => {
    renderBlock({ total: H5_TOTAL, rows: [row(H5_BR)], zonesCapable: false })
    expect(screen.queryByTestId('precision-caption-total')).toBeNull()
    expect(screen.queryByTestId('precision-caption-h5-br')).toBeNull()
  })
})

describe('Z17 — légende', () => {
  const legend = () =>
    Array.from(screen.getByTestId('precision-legend').querySelectorAll('[data-legend-key]')).map((n) => n.textContent)

  it('neuf entrées, centrée sous un filet ; « ≈ estimé » seulement si une ligne est approximative', () => {
    renderBlock({ rows: [row(BR75)] })
    expect(legend()).toEqual([
      'Tête',
      'Torse',
      'Bassin',
      'Bras gauche',
      'Bras droit',
      'Jambe gauche',
      'Jambe droite',
      'Sans zone',
      'Manqué',
    ])
    const el = screen.getByTestId('precision-legend')
    expect(el.className).toContain('justify-center')
    expect(el.className).toContain('border-t')
  })

  it('plus « ≈ estimé » quand une ligne est approximative', () => {
    renderBlock({})
    expect(legend()).toHaveLength(10)
    expect(legend().at(-1)).toBe('≈ estimé')
  })

  it('les pastilles reprennent la couleur du segment, hachures comprises', () => {
    renderBlock({ rows: [row(BR75)] })
    const swatch = (key: string) =>
      screen.getByTestId('precision-legend').querySelector(`[data-legend-key="${key}"] span`) as HTMLElement
    expect(swatch('head').style.backgroundColor).toBe('var(--ac-precision-head)')
    expect(swatch('chest').style.backgroundColor).toBe(asCssColor(rampColor(4)))
    expect(swatch('right_leg').getAttribute('style')).toContain('repeating-linear-gradient(135deg')
  })

  it('titre sans zones : « Touché », « Manqué »', () => {
    renderBlock({ total: H5_TOTAL, rows: [row(H5_BR)], zonesCapable: false })
    expect(legend()).toEqual(['Touché', 'Manqué'])
  })

  it('en anglais', () => {
    act(() => useAppShellStore.setState({ locale: 'en' }))
    renderBlock({ rows: [row(M41)] })
    expect(legend()).toEqual([
      'Head',
      'Torso',
      'Pelvis',
      'Left arm',
      'Right arm',
      'Left leg',
      'Right leg',
      'No zone',
      'Missed',
      '≈ estimated',
    ])
  })
})

describe('C8 — aide (i)', () => {
  const openInfo = () => {
    fireEvent.click(screen.getByRole('button', { name: /information|info/i }))
    return screen.getByRole('tooltip').textContent
  }

  it('Infinite, texte exact', () => {
    renderBlock({})
    expect(openInfo()).toBe(
      'Précision : touches sur tirs, toutes armes d’après le compteur du jeu. Zones : part des touches par zone du corps de la cible, d’après le film, sur les matchs dont le film donne les zones.',
    )
  })

  it('Halo 5, texte exact', () => {
    renderBlock({ total: H5_TOTAL, rows: [row(H5_BR)], zonesCapable: false })
    expect(openInfo()).toBe('Précision : touches sur tirs, d’après le compteur du jeu.')
  })

  it('en-tête : titre « Précision », contexte gris à droite', () => {
    renderBlock({})
    expect(screen.getByRole('region', { name: 'Précision' })).toBeTruthy()
    const ctx = screen.getByText('Houseki · Assassin')
    expect(ctx.className).toContain('ms-auto')
    expect(ctx.className).toContain('text-muted-foreground')
  })
})

describe('C10 et Z18 — infobulles', () => {
  it('libellé et valeur : les lignes de la ligne, têtes comprises', () => {
    renderBlock({})
    fireEvent.mouseEnter(within(screen.getByTestId('precision-row-br75')).getByText('BR75'))
    expect(tipLines()).toEqual(['BR75 · 212 tirs', `Précision 42,9${PS}% (91 touches)`, `Têtes 29${PS}% des touches (26)`])
  })

  it('« Toutes armes » en anglais : la ligne des têtes ne parle plus d’armes à tête', () => {
    act(() => useAppShellStore.setState({ locale: 'en' }))
    render(<PrecisionBlock zonesCapable total={totalRow(TOTAL, 'en')} rows={[]} />)
    fireEvent.mouseEnter(screen.getByTestId('precision-value-total'))
    expect(tipLines()).toEqual(['All weapons · 1,840 shots', 'Accuracy 41.2% (758 hits)', 'Heads 17% of hits (129)'])
  })

  it('un segment : sa zone et son détail', () => {
    renderBlock({})
    fireEvent.mouseEnter(screen.getByTestId('precision-bar-br75'))
    fireEvent.mouseEnter(segments('br75')[0])
    expect(tipLines()).toEqual(['BR75 · Tête', `26 touches : 29${PS}% des touches, 12,3${PS}% des tirs`])
  })

  it('la piste : le manqué', () => {
    renderBlock({})
    fireEvent.mouseEnter(screen.getByTestId('precision-bar-br75'))
    expect(tipLines()).toEqual(['BR75', `121 tirs manqués : 57,1${PS}% des tirs`])
    fireEvent.mouseEnter(segments('br75')[1])
    expect(tipLines()[0]).toBe('BR75 · Torse')
    fireEvent.mouseOver(screen.getByTestId('precision-bar-br75'))
    expect(tipLines()[0]).toBe('BR75')
  })

  it('un segment gris unique dit la ligne', () => {
    renderBlock({})
    fireEvent.mouseEnter(screen.getByTestId('precision-bar-m41'))
    fireEvent.mouseEnter(segments('m41')[0])
    expect(tipLines()[0]).toBe('M41 · 100 tirs')
  })

  it('la barre porte les mêmes lignes en nom accessible, puis chaque zone touchée avec sa part', () => {
    renderBlock({})
    expect(screen.getByTestId('precision-bar-br75').getAttribute('aria-label')).toBe(
      `BR75 · 212 tirs. Précision 42,9${PS}% (91 touches). Têtes 29${PS}% des touches (26). Zones touchées : Tête 29${PS}%, Torse 33${PS}%, Bassin 5${PS}%, Bras gauche 7${PS}%, Bras droit 7${PS}%, Jambe gauche 5${PS}%, Jambe droite 5${PS}%, Sans zone 9${PS}%`,
    )
  })

  it('ligne sans zone : « Têtes : sans zone », jamais 0 %, en infobulle comme en nom accessible', () => {
    renderBlock({})
    expect(screen.getByTestId('precision-bar-m41').getAttribute('aria-label')).toBe(
      `M41 · 100 tirs. Précision ≈ 40,0${PS}% (40 touches). Têtes : sans zone`,
    )
    fireEvent.mouseEnter(screen.getByTestId('precision-bar-m41'))
    fireEvent.mouseEnter(segments('m41')[0])
    expect(tipLines().join(' ')).not.toMatch(/0\s?% des touches/)
  })

  it('milliers en français avec l’espace fine insécable', () => {
    renderBlock({})
    // `getByText` ramène toute espace à une espace simple : le texte brut se lit sur le nœud.
    const sub = within(screen.getByTestId('precision-row-total')).getByText(/840 tirs$/)
    expect(sub.textContent).toBe(`1${NB}840 tirs`)
  })
})

describe('Z19 — sélection de ligne', () => {
  it('sans onSelect : des lignes, pas des boutons', () => {
    renderBlock({})
    expect(screen.queryAllByRole('button', { pressed: false })).toHaveLength(0)
    expect(screen.getByTestId('precision-row-br75').tagName).toBe('DIV')
  })

  it('chaque ligne est un bouton ; « Toutes armes » est choisie par défaut, fond teinté et libellé en gras', () => {
    renderBlock({ onSelect: vi.fn() })
    const total = screen.getByTestId('precision-row-total')
    const br75 = screen.getByTestId('precision-row-br75')
    expect(total.tagName).toBe('BUTTON')
    expect(total.getAttribute('aria-pressed')).toBe('true')
    expect(total.className).toContain('bg-accent')
    expect(br75.getAttribute('aria-pressed')).toBe('false')
    expect(br75.className).not.toContain('bg-accent')
    expect(within(br75).getByText('BR75').className).toContain('font-medium')
  })

  it('la ligne choisie par la page est teintée et en gras', () => {
    renderBlock({ onSelect: vi.fn(), selectedKey: 'br75' })
    const br75 = screen.getByTestId('precision-row-br75')
    expect(br75.getAttribute('aria-pressed')).toBe('true')
    expect(br75.className).toContain('bg-accent')
    expect(within(br75).getByText('BR75').className).toContain('font-bold')
    expect(screen.getByTestId('precision-row-total').getAttribute('aria-pressed')).toBe('false')
  })

  it('un clic donne la clé de la ligne', () => {
    const onSelect = vi.fn()
    renderBlock({ onSelect })
    fireEvent.click(screen.getByTestId('precision-row-br75'))
    fireEvent.click(screen.getByTestId('precision-row-total'))
    expect(onSelect.mock.calls).toEqual([['br75'], ['total']])
  })

  it('une ligne grisée n’est jamais un bouton', () => {
    renderBlock({ onSelect: vi.fn(), rows: [row(BR75), precisionOffRow('needler', 'Needler', 'weapon_unused')] })
    expect(screen.getByTestId('precision-row-needler').tagName).toBe('DIV')
  })
})

describe('C11 — animation d’apparition', () => {
  it('la barre porte l’animation, retirée sous prefers-reduced-motion', () => {
    renderBlock({})
    const bar = screen.getByTestId('precision-bar-br75')
    expect(bar.className).toContain('animate-precision-reveal')
    expect(bar.className).toContain('motion-reduce:animate-none')
  })

  it('l’animation dure 0,7 s et découvre la barre de gauche à droite', () => {
    const css = readFileSync(resolve(__dirname, '../../styles/globals.css'), 'utf8')
    expect(css).toContain('--animate-precision-reveal: precision-reveal 0.7s ease-out both;')
    expect(css).toMatch(/@keyframes precision-reveal \{\s*from \{ clip-path: inset\(-12px 100% -12px -12px\); \}/)
  })
})

describe('C12 — ligne grisée', () => {
  const rows = [
    row(BR75),
    precisionOffRow('needler', 'Needler', 'not_in_session'),
    precisionOffRow('spartan-b', 'Spartan B', 'weapon_unused', '14 matchs'),
    precisionOffRow('spartan-c', 'Spartan C', 'film_incomplete', '14 matchs'),
  ]

  it('« non utilisée dans cette session » : libellé et cadre pointillé à 45 %, petit texte « — », pas de barre ni de valeur', () => {
    renderBlock({ rows, layout: 'compare' })
    const off = screen.getByTestId('precision-row-needler')
    expect(off.dataset.off).toBe('not_in_session')
    const frame = within(off).getByText('non utilisée dans cette session')
    expect(frame.className).toContain('border-dashed')
    expect(frame.className).toContain('opacity-[.45]')
    expect(within(off).getByText('—')).toBeTruthy()
    expect((within(off).getByText('Needler').parentElement as HTMLElement).className).toContain('opacity-[.45]')
    expect(screen.queryByTestId('precision-bar-needler')).toBeNull()
    expect(screen.queryByTestId('precision-value-needler')).toBeNull()
  })

  it('« arme non utilisée » et « film incomplet » (Escouade), petit texte du joueur gardé', () => {
    renderBlock({ rows, total: null })
    expect(within(screen.getByTestId('precision-row-spartan-b')).getByText('arme non utilisée')).toBeTruthy()
    expect(within(screen.getByTestId('precision-row-spartan-c')).getByText('film incomplet')).toBeTruthy()
    expect(within(screen.getByTestId('precision-row-spartan-c')).getByText('14 matchs')).toBeTruthy()
  })

  it('aucune infobulle au survol, aucun nom accessible de barre', () => {
    renderBlock({ rows })
    const off = screen.getByTestId('precision-row-needler')
    fireEvent.mouseEnter(off)
    if (off.parentElement) fireEvent.mouseEnter(off.parentElement)
    expect(document.body.querySelector('[data-precision-tip-line]')).toBeNull()
    expect(off.querySelector('[role="img"]')).toBeNull()
  })

  it('en anglais', () => {
    act(() => useAppShellStore.setState({ locale: 'en' }))
    renderBlock({ rows })
    expect(within(screen.getByTestId('precision-row-needler')).getByText('not used in this session')).toBeTruthy()
    expect(within(screen.getByTestId('precision-row-spartan-b')).getByText('weapon not used')).toBeTruthy()
    expect(within(screen.getByTestId('precision-row-spartan-c')).getByText('incomplete film')).toBeTruthy()
  })
})

describe('cadre pointillé et pied', () => {
  it('le cadre du match sans détail suit « Toutes armes »', () => {
    renderBlock({ total: UNKNOWN_TOTAL, rows: [], notice: 'Le film de ce match est incomplet.' })
    const notice = screen.getByTestId('precision-notice')
    expect(notice.textContent).toBe('Le film de ce match est incomplet.')
    expect(notice.className).toContain('border-dashed')
  })

  it('le pied (note des films incomplets d’une session) se pose sous les lignes', () => {
    render(<PrecisionBlock zonesCapable total={totalRow(TOTAL)} rows={[]} footnote="Streets : film incomplet." />)
    expect(screen.getByTestId('precision-footnote').textContent).toBe('Streets : film incomplet.')
  })
})
