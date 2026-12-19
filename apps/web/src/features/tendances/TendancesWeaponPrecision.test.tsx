/**
 * Tests de la carte « Précision par arme » : deux grilles, « Toutes armes » en gras, cases vides,
 * légende, contexte d'en-tête, absence en vue Escouade et sous Halo 5. ECharts est simulé (jsdom
 * n'a pas de canvas) : le double expose l'option reçue.
 */
import { describe, expect, it, vi } from 'vitest'
import { screen, within } from '@testing-library/react'

import { renderWithProviders } from '@/test/render-utils'

import { response } from './tendances.fixture'
import { TendancesWeaponPrecision } from './TendancesWeaponPrecision'
import { weaponRows, weaponRowsNoHeads } from './tendancesWeaponPrecision.fixture'

vi.mock('echarts-for-react', () => ({
  default: ({ option }: { option: unknown }) => (
    <div data-testid="echarts-stub">{JSON.stringify(option)}</div>
  ),
}))

type Option = {
  yAxis: { data: string[]; axisLabel?: { formatter: string } }
  xAxis: { data: string[] }
  series: { data: { value?: unknown[] }[] }[]
}

function optionOf(testId: string): Option {
  const stub = within(screen.getByTestId(testId)).getByTestId('echarts-stub')
  return JSON.parse(stub.textContent ?? '{}') as Option
}

function render(
  locale: 'fr' | 'en' = 'fr',
  rows = weaponRows(),
  view: 'solo' | 'squad' = 'solo',
) {
  const data = response({ weapon_precision: { rows } })
  return renderWithProviders(<TendancesWeaponPrecision locale={locale} data={data} view={view} />)
}

describe('C19 : carte Précision par arme', () => {
  it('deux grilles sous leurs intertitres, dans une carte titrée', () => {
    render()
    expect(screen.getByRole('heading', { name: /Précision par arme/ })).toBeInTheDocument()
    expect(screen.getByText('Têtes, en part des touches')).toBeInTheDocument()
    expect(within(screen.getByTestId('tendances-weapons-accuracy')).getByText('Précision')).toBeInTheDocument()
    expect(screen.getByTestId('tendances-weapons-heads')).toBeInTheDocument()
  })

  it('les lignes sont celles de l API, Toutes armes en premier et en gras', () => {
    render()
    const opt = optionOf('tendances-weapons-accuracy')
    expect(opt.yAxis.data).toEqual(['Toutes armes', 'BR75', 'Disrupteur', 'Sentinelle'])
    expect(opt.yAxis.axisLabel).toBeDefined()
    expect(JSON.stringify(opt)).toContain('gras')
  })

  it('douze mois, un espace, puis quatre horizons', () => {
    render()
    const { xAxis } = optionOf('tendances-weapons-accuracy')
    expect(xAxis.data).toHaveLength(17)
    expect(xAxis.data.slice(12)).toEqual([' ', '365 j', '90 j', '30 j', '7 j'])
  })

  it('une arme jamais tirée est une ligne de cases hachurées avec un tiret', () => {
    render()
    const opt = optionOf('tendances-weapons-accuracy')
    const ligne = opt.series[0].data.filter((d) => d.value?.[1] === 3 && d.value?.[0] !== 12)
    expect(ligne).toHaveLength(16)
    expect(ligne.every((d) => d.value?.[2] === '-' && JSON.stringify(d).includes('decal'))).toBe(true)
  })

  it('légende : au-dessus de l habitude, en dessous, arme non utilisée', () => {
    render()
    const legende = screen.getByRole('list', { name: 'Légende de la précision par arme' })
    expect(within(legende).getAllByRole('listitem').map((li) => li.textContent)).toEqual([
      "Au-dessus de l'habitude",
      'En dessous',
      'Arme non utilisée',
    ])
  })

  it('légende en anglais', () => {
    render('en')
    expect(
      within(screen.getByRole('list', { name: 'Accuracy by weapon legend' }))
        .getAllByRole('listitem')
        .map((li) => li.textContent),
    ).toEqual(['Above your usual', 'Below', 'Weapon not used'])
  })

  it('absente en vue Escouade', () => {
    render('fr', weaponRows(), 'squad')
    expect(screen.queryByTestId('tendances-weapons')).toBeNull()
  })

  it('absente sans ligne', () => {
    renderWithProviders(
      <TendancesWeaponPrecision locale="fr" data={response({ weapon_precision: { rows: [] } })} view="solo" />,
    )
    expect(screen.queryByTestId('tendances-weapons')).toBeNull()
    renderWithProviders(<TendancesWeaponPrecision locale="fr" data={response()} view="solo" />)
    expect(screen.queryByTestId('tendances-weapons')).toBeNull()
  })
})

describe('C20 : Halo 5', () => {
  it('une seule grille, pas de têtes', () => {
    render('fr', weaponRowsNoHeads())
    expect(screen.getByTestId('tendances-weapons-accuracy')).toBeInTheDocument()
    expect(screen.queryByTestId('tendances-weapons-heads')).toBeNull()
    expect(screen.queryByText('Têtes, en part des touches')).toBeNull()
  })
})

describe('C22 : contexte d en-tête', () => {
  it('« 12 derniers mois » en français, « Last 12 months » en anglais', () => {
    const { unmount } = render('fr')
    expect(screen.getByText('12 derniers mois')).toBeInTheDocument()
    unmount()
    render('en')
    expect(screen.getByText('Last 12 months')).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: /Accuracy by weapon/ })).toBeInTheDocument()
  })
})
