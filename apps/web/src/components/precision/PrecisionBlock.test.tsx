/**
 * Tests de rendu du bloc « Précision » (jsdom) : chaque ligne C1 à C12 du tableau de conformité (plan de
 * l'affichage de la précision, 4.9) est affirmée ici sur le DOM, en complément des tests de la logique.
 */
import { act, fireEvent, render, screen, within } from '@testing-library/react'
import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { afterEach, describe, expect, it } from 'vitest'

import { useAppShellStore } from '@/stores/appShellStore'

import type { PrecisionLine } from './precision.types'
import { PrecisionBlock } from './PrecisionBlock'
import { precisionLineRow, precisionOffRow, type PrecisionRow } from './precisionBlock.logic'

afterEach(() => useAppShellStore.setState({ locale: 'fr' }))

const PS = ' '
const NB = ' '

const BR75: PrecisionLine = {
  weapon_id: 'br75',
  label: 'BR75',
  shots: 212,
  hits: 91,
  accuracy: 91 / 212,
  head: { state: 'known', head_hits: 26, base_hits: 91, share: 26 / 91, bar_share: 26 / 91 },
}
const TOTAL: PrecisionLine = {
  label: '',
  shots: 1840,
  hits: 758,
  accuracy: 758 / 1840,
  head: { state: 'known', head_hits: 98, base_hits: 576, share: 0.17, bar_share: 98 / 758 },
}
const NEEDLER: PrecisionLine = {
  weapon_id: 'needler',
  label: 'Needler',
  shots: 46,
  hits: 19,
  accuracy: 19 / 46,
  head: { state: 'no_head' },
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
const UNKNOWN_TOTAL: PrecisionLine = { label: '', shots: 540, hits: 228, accuracy: 228 / 540, head: { state: 'unknown' } }
const H5_TOTAL: PrecisionLine = { label: '', shots: 1840, hits: 758, accuracy: 758 / 1840, head: { state: 'unavailable' } }
const H5_BR: PrecisionLine = { ...BR75, weapon_id: 'h5-br', label: 'BR', head: { state: 'unavailable' } }

const totalRow = (line: PrecisionLine, locale: 'fr' | 'en' = 'fr') =>
  precisionLineRow(line, locale, { key: 'total', label: locale === 'fr' ? 'Toutes armes' : 'All weapons' })
const row = (line: PrecisionLine) => precisionLineRow(line, 'fr')

function renderBlock(opts: {
  rows?: PrecisionRow[]
  total?: PrecisionLine | null
  headCapable?: boolean
  layout?: 'full' | 'compare'
  notice?: string
}) {
  const total = opts.total === null ? null : totalRow(opts.total ?? TOTAL)
  return render(
    <PrecisionBlock
      headCapable={opts.headCapable ?? true}
      total={total}
      rows={opts.rows ?? [row(BR75), row(NEEDLER)]}
      layout={opts.layout}
      context="Houseki · Assassin"
      notice={opts.notice}
    />,
  )
}

const segments = (key: string) =>
  Array.from(screen.getByTestId(`precision-bar-${key}`).children) as HTMLElement[]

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
  it('en tête, barre de 20 px, valeur en 20 px, libellé gras, filet et 12 px d’air dessous', () => {
    renderBlock({})
    const rows = screen.getAllByTestId(/^precision-row-/)
    expect(rows[0]).toBe(screen.getByTestId('precision-row-total'))
    const total = rows[0]
    expect(total.className).toContain('border-b')
    expect(total.className).toContain('pb-3')
    expect(screen.getByTestId('precision-bar-total').className).toContain('h-5')
    expect(screen.getByTestId('precision-bar-br75').className).toContain('h-3.5')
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

describe('C3 — barre tête puis corps, sur les tirs, fond = manqué', () => {
  it('212 tirs, 91 touches, 26 têtes : tête rose 12,26 %, corps bleu 30,66 %, piste bg-muted', () => {
    renderBlock({})
    const bar = screen.getByTestId('precision-bar-br75')
    expect(bar.className).toContain('bg-muted')
    expect(bar.className).toContain('h-3.5')
    expect(bar.className).toContain('rounded')
    const [head, body] = segments('br75')
    expect(head.dataset.segment).toBe('head')
    expect(body.dataset.segment).toBe('body')
    expect(parseFloat(head.style.width)).toBeCloseTo((91 / 212) * (26 / 91) * 100, 4)
    expect(parseFloat(body.style.width)).toBeCloseTo((91 / 212) * 100 - (26 / 212) * 100, 4)
    expect(head.style.backgroundColor).toBe('var(--ac-precision-head)')
    expect(body.style.backgroundColor).toBe('var(--ac-precision-body)')
  })
})

describe('C4 — têtes inconnues', () => {
  it('un seul segment gris, de la largeur de la précision', () => {
    renderBlock({ total: UNKNOWN_TOTAL, rows: [] })
    const segs = segments('total')
    expect(segs).toHaveLength(1)
    expect(segs[0].dataset.segment).toBe('unknown')
    expect(segs[0].style.backgroundColor).toBe('var(--ac-precision-unknown)')
    expect(parseFloat(segs[0].style.width)).toBeCloseTo((228 / 540) * 100, 4)
  })
})

describe('C5 — segment bleu unique', () => {
  it('arme sans tête', () => {
    renderBlock({})
    const segs = segments('needler')
    expect(segs).toHaveLength(1)
    expect(segs[0].style.backgroundColor).toBe('var(--ac-precision-body)')
  })

  it('Halo 5', () => {
    renderBlock({ total: H5_TOTAL, rows: [row(H5_BR)], headCapable: false })
    for (const key of ['total', 'h5-br']) {
      const segs = segments(key)
      expect(segs).toHaveLength(1)
      expect(segs[0].style.backgroundColor).toBe('var(--ac-precision-body)')
    }
  })
})

describe('C6 — valeur et petit texte', () => {
  it('une décimale en gras 16 px ; « ≈ » si approximative', () => {
    renderBlock({ rows: [row(BR75), row(SENTINEL)] })
    expect(screen.getByTestId('precision-value-br75').textContent).toBe(`42,9${PS}%`)
    expect(screen.getByTestId('precision-value-br75').className).toContain('font-semibold')
    expect(screen.getByTestId('precision-value-sentinel').textContent).toBe(`≈ 46,4${PS}%`)
  })

  it('têtes connues avec carré rose de 8 px, « sans tête », « têtes — »', () => {
    renderBlock({ total: UNKNOWN_TOTAL, rows: [row(BR75), row(NEEDLER)] })
    const known = screen.getByTestId('precision-caption-br75')
    expect(known.textContent).toBe(`têtes 29${PS}% des touches`)
    const dot = known.querySelector('[data-precision-dot]') as HTMLElement
    expect(dot.className).toContain('size-2')
    expect(dot.style.backgroundColor).toBe('var(--ac-precision-head)')
    expect(screen.getByTestId('precision-caption-needler').textContent).toBe('sans tête')
    expect(screen.getByTestId('precision-caption-needler').querySelector('[data-precision-dot]')).toBeNull()
    expect(screen.getByTestId('precision-caption-total').textContent).toBe('têtes —')
  })

  it('Halo 5 : rien sous la valeur', () => {
    renderBlock({ total: H5_TOTAL, rows: [row(H5_BR)], headCapable: false })
    expect(screen.queryByTestId('precision-caption-total')).toBeNull()
    expect(screen.queryByTestId('precision-caption-h5-br')).toBeNull()
  })
})

describe('C7 — légende', () => {
  const legend = () =>
    Array.from(screen.getByTestId('precision-legend').querySelectorAll('[data-legend-key]')).map((n) => n.textContent)

  it('trois entrées, centrée sous un filet', () => {
    renderBlock({})
    expect(legend()).toEqual(['Tête', 'Corps', 'Manqué'])
    const el = screen.getByTestId('precision-legend')
    expect(el.className).toContain('justify-center')
    expect(el.className).toContain('border-t')
  })

  it('plus « Tête ou corps inconnu » et « ≈ estimé » seulement si besoin', () => {
    renderBlock({ total: UNKNOWN_TOTAL, rows: [row(SENTINEL)] })
    expect(legend()).toEqual(['Tête', 'Corps', 'Manqué', 'Tête ou corps inconnu', '≈ estimé'])
  })

  it('Halo 5 : « Touché », « Manqué »', () => {
    renderBlock({ total: H5_TOTAL, rows: [row(H5_BR)], headCapable: false })
    expect(legend()).toEqual(['Touché', 'Manqué'])
  })

  it('en anglais', () => {
    act(() => useAppShellStore.setState({ locale: 'en' }))
    renderBlock({ total: UNKNOWN_TOTAL, rows: [row(SENTINEL)] })
    expect(legend()).toEqual(['Head', 'Body', 'Missed', 'Head or body unknown', '≈ estimated'])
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
      'Précision : touches sur tirs, toutes armes d’après le compteur du jeu. Part des têtes : touches à la tête sur touches des armes qui peuvent toucher la tête ; un peu sous-estimée (environ 7 % des têtes ne sont pas vues), jamais gonflée.',
    )
  })

  it('Halo 5, texte exact', () => {
    renderBlock({ total: H5_TOTAL, rows: [row(H5_BR)], headCapable: false })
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

describe('C10 — infobulle d’une ligne', () => {
  it('au survol : les trois lignes de 4.8', () => {
    renderBlock({})
    fireEvent.mouseEnter(screen.getByTestId('precision-row-br75').parentElement as HTMLElement)
    const lines = Array.from(document.body.querySelectorAll('[data-precision-tip-line]')).map((n) => n.textContent)
    expect(lines).toEqual(['BR75 · 212 tirs', `Précision 42,9${PS}% (91 touches)`, `Têtes 29${PS}% des touches (26)`])
  })

  it('« Toutes armes » en anglais', () => {
    act(() => useAppShellStore.setState({ locale: 'en' }))
    render(<PrecisionBlock headCapable total={totalRow(TOTAL, 'en')} rows={[]} />)
    fireEvent.mouseEnter(screen.getByTestId('precision-row-total').parentElement as HTMLElement)
    const lines = Array.from(document.body.querySelectorAll('[data-precision-tip-line]')).map((n) => n.textContent)
    expect(lines).toEqual([
      'All weapons · 1,840 shots',
      'Accuracy 41.2% (758 hits)',
      'Heads 17% of hits from headshot weapons (98)',
    ])
  })

  it('la barre porte les mêmes lignes en nom accessible', () => {
    renderBlock({})
    expect(screen.getByTestId('precision-bar-br75').getAttribute('aria-label')).toBe(
      `BR75 · 212 tirs. Précision 42,9${PS}% (91 touches). Têtes 29${PS}% des touches (26)`,
    )
  })

  it('milliers en français avec l’espace fine insécable', () => {
    renderBlock({})
    // `getByText` ramène toute espace à une espace simple : le texte brut se lit sur le nœud.
    const sub = within(screen.getByTestId('precision-row-total')).getByText(/840 tirs$/)
    expect(sub.textContent).toBe(`1${NB}840 tirs`)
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
    render(<PrecisionBlock headCapable total={totalRow(TOTAL)} rows={[]} footnote="Streets : film incomplet." />)
    expect(screen.getByTestId('precision-footnote').textContent).toBe('Streets : film incomplet.')
  })
})
