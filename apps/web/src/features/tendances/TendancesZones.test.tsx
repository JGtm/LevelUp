/**
 * Tests de la carte « Zones touchées » de Tendances : huit lignes, colonnes, liste « Arme », cases vides,
 * message « zones inconnues », légende, absence (Escouade, titre sans zones), largeur étroite, et le clic sur
 * la ligne d'une arme de « Précision par arme ». ECharts est simulé : le double expose l'option reçue et
 * les événements posés, que le test déclenche comme le ferait un clic sur l'étiquette d'un axe.
 */
import { describe, expect, it, vi } from 'vitest'
import { fireEvent, screen, within } from '@testing-library/react'

import { renderWithProviders } from '@/test/render-utils'

import { getTendancesText } from './i18n'
import { response } from './tendances.fixture'
import { TendancesBody } from './TendancesBody'
import { TendancesWeaponPrecision } from './TendancesWeaponPrecision'
import { TendancesZones } from './TendancesZones'
import { weaponRows } from './tendancesWeaponPrecision.fixture'
import { weaponZones, zoneRows } from './tendancesZones.fixture'

type Events = Record<string, (p: unknown) => void>
let lastEvents: Events | undefined

vi.mock('echarts-for-react', () => ({
  default: ({ option, onEvents }: { option: unknown; onEvents?: Events }) => {
    lastEvents = onEvents
    return <div data-testid="echarts-stub">{JSON.stringify(option)}</div>
  },
}))

type Option = {
  yAxis: { data: string[]; axisLabel?: { formatter: string }; triggerEvent?: boolean }
  xAxis: { data: string[] }
  series: { data: { value?: unknown[] }[] }[]
}

function optionIn(testId: string): Option {
  const stub = within(screen.getByTestId(testId)).getByTestId('echarts-stub')
  return JSON.parse(stub.textContent ?? '{}') as Option
}

function renderZones(
  locale: 'fr' | 'en' = 'fr',
  zones = weaponZones(),
  weaponId = '',
  onWeaponChange: (id: string) => void = () => {},
) {
  const data = response({ weapon_zones: zones })
  return renderWithProviders(
    <TendancesZones locale={locale} data={data} weaponId={weaponId} onWeaponChange={onWeaponChange} />,
  )
}

describe('Z24 : carte « Zones touchées »', () => {
  it('titre, contexte « 12 derniers mois » et aide, en français puis en anglais', () => {
    const { unmount } = renderZones('fr')
    expect(screen.getByRole('heading', { name: /Zones touchées/ })).toBeInTheDocument()
    expect(screen.getByText('12 derniers mois')).toBeInTheDocument()
    unmount()
    renderZones('en')
    expect(screen.getByRole('heading', { name: /Hit zones/ })).toBeInTheDocument()
    expect(screen.getByText('Last 12 months')).toBeInTheDocument()
  })

  it('huit lignes, douze mois, un espace, quatre horizons', () => {
    renderZones()
    const opt = optionIn('tendances-zones')
    expect(opt.yAxis.data).toEqual([
      'Tête', 'Torse', 'Bassin', 'Bras gauche', 'Bras droit', 'Jambe gauche', 'Jambe droite', 'Sans zone',
    ])
    expect(opt.xAxis.data).toHaveLength(17)
    expect(opt.xAxis.data.slice(12)).toEqual([' ', '365 j', '90 j', '30 j', '7 j'])
  })

  it('liste « Arme » : Toutes armes en tête, puis les armes ; elle porte l arme choisie', () => {
    renderZones('fr', weaponZones(), 'br75')
    const liste = screen.getByLabelText('Arme') as HTMLSelectElement
    expect([...liste.options].map((o) => o.textContent)).toEqual(['Toutes armes', 'BR75', 'Disrupteur'])
    expect(liste.value).toBe('br75')
  })

  it('choisir une arme dans la liste la signale à la page', () => {
    const onChange = vi.fn()
    renderZones('fr', weaponZones(), '', onChange)
    fireEvent.change(screen.getByLabelText('Arme'), { target: { value: 'disrupteur' } })
    expect(onChange).toHaveBeenCalledExactlyOnceWith('disrupteur')
  })

  it('une arme absente de la liste retombe sur celle que le serveur a servie', () => {
    renderZones('fr', weaponZones({ selected_weapon_id: '' }), 'disparue')
    expect((screen.getByLabelText('Arme') as HTMLSelectElement).value).toBe('')
  })
})

describe('aide de la carte', () => {
  it('ne nomme aucune couleur : elle change avec la palette d accessibilité', () => {
    for (const locale of ['fr', 'en'] as const) {
      expect(getTendancesText(locale).zonesInfo).not.toMatch(/\b(orang\w*|bleu\w*|blue|vert\w*|green|rouge\w*|red)\b/i)
    }
  })
})

describe('Z25 : cases vides, message, légende', () => {
  it('légende : au-dessus, en dessous, case vide', () => {
    renderZones()
    const l = screen.getByRole('list', { name: 'Légende des zones touchées' })
    expect(within(l).getAllByRole('listitem').map((li) => li.textContent)).toEqual([
      "Au-dessus de l'habitude",
      'En dessous',
      'Case vide : pas de donnée',
    ])
  })

  it('légende en anglais', () => {
    renderZones('en')
    const l = screen.getByRole('list', { name: 'Hit zones legend' })
    expect(within(l).getAllByRole('listitem').map((li) => li.textContent)).toEqual([
      'Above your usual',
      'Below',
      'Empty cell: no data',
    ])
  })

  it('zones connues : pas de message « zones inconnues »', () => {
    renderZones()
    expect(screen.queryByTestId('tendances-zones-unknown')).toBeNull()
  })

  it('aucune case renseignée faute de zones : le message sous la grille, cases vides', () => {
    renderZones('fr', weaponZones({ state: 'unknown', rows: zoneRows(false) }))
    expect(screen.getByTestId('tendances-zones-unknown')).toHaveTextContent(
      'Zones inconnues pour ces matchs : film sans zone',
    )
    const opt = optionIn('tendances-zones')
    expect(opt.series[0].data.filter((d) => d.value?.[0] !== 12).every((d) => d.value?.[2] === '-')).toBe(true)
  })
})

describe('Z23 et Z26 : absente quand elle ne doit pas être là', () => {
  it('titre sans zones, réponse sans weapon_zones, ou sans ligne : aucune carte', () => {
    for (const zones of [weaponZones({ state: 'unavailable', rows: [] }), undefined, weaponZones({ rows: [] })]) {
      const data = response({ weapon_precision: { rows: weaponRows() }, weapon_zones: zones })
      const { unmount } = renderWithProviders(
        <TendancesZones locale="fr" data={data} weaponId="" onWeaponChange={() => {}} />,
      )
      expect(screen.queryByTestId('tendances-zones')).toBeNull()
      unmount()
    }
  })

  const corps = (view: 'solo' | 'squad') =>
    renderWithProviders(
      <TendancesBody
        locale="fr"
        view={view}
        squadWithoutTeammate={false}
        data={response({ weapon_precision: { rows: weaponRows() }, weapon_zones: weaponZones() })}
        isLoading={false}
        isError={false}
        onRetry={() => {}}
        horizon={90}
        step="week"
        onHorizonChange={() => {}}
        onStepChange={() => {}}
        zonesWeapon=""
        onZonesWeaponChange={() => {}}
      />,
    )

  it('vue Escouade : ni « Précision par arme » ni « Zones touchées », même si la réponse porte les zones', () => {
    corps('squad')
    expect(screen.queryByTestId('tendances-zones')).toBeNull()
    expect(screen.queryByTestId('tendances-weapons')).toBeNull()
  })

  it('vue Solo : « Zones touchées » juste sous « Précision par arme »', () => {
    corps('solo')
    const precision = screen.getByTestId('tendances-weapons')
    const zones = screen.getByTestId('tendances-zones')
    expect(precision.compareDocumentPosition(zones) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
  })
})

describe('Z28 : largeur étroite', () => {
  it('la grille garde sa largeur de lecture et défile dans la carte', () => {
    renderZones()
    const defile = screen.getByTestId('tendances-zones-scroll')
    expect(defile).toHaveClass('overflow-x-auto')
    expect(defile.firstElementChild).toHaveClass('min-w-[40rem]')
  })
})

describe('Z24 : clic sur une ligne de « Précision par arme »', () => {
  function precision(zonesWeaponId: string, onChange: (id: string) => void, withZones = true, view: 'solo' | 'squad' = 'solo') {
    const data = response({
      weapon_precision: { rows: weaponRows() },
      ...(withZones ? { weapon_zones: weaponZones() } : {}),
    })
    return renderWithProviders(
      <TendancesWeaponPrecision
        locale="fr"
        data={data}
        view={view}
        zonesWeaponId={zonesWeaponId}
        onZonesWeaponChange={onChange}
      />,
    )
  }
  const clic = (value: string) =>
    lastEvents?.click?.({ componentType: 'yAxis', targetType: 'axisLabel', value })

  it('cliquer le nom d une arme la choisit ; « Toutes armes » rend l identifiant vide', () => {
    const onChange = vi.fn()
    precision('', onChange)
    clic('BR75')
    clic('Toutes armes')
    expect(onChange.mock.calls).toEqual([['br75'], ['']])
    expect(optionIn('tendances-weapons-accuracy').yAxis.triggerEvent).toBe(true)
  })

  it('la ligne de l arme choisie est marquée d un fond teinté, dans les deux grilles', () => {
    precision('br75', () => {})
    for (const id of ['tendances-weapons-accuracy', 'tendances-weapons-heads']) {
      const json = within(screen.getByTestId(id)).getByTestId('echarts-stub').textContent ?? ''
      expect(json).toContain('choisie')
    }
  })

  it('sans carte « Zones touchées » (Escouade, titre sans zones) : lignes inertes et sans marque', () => {
    const onChange = vi.fn()
    precision('br75', onChange, false)
    expect(optionIn('tendances-weapons-accuracy').yAxis.triggerEvent).toBeUndefined()
    expect(JSON.stringify(optionIn('tendances-weapons-accuracy'))).not.toContain('choisie')
    clic('BR75')
    expect(onChange).not.toHaveBeenCalled()
  })

  it('un clic sur une étiquette inconnue ne change rien', () => {
    const onChange = vi.fn()
    precision('', onChange)
    clic('Arme fantôme')
    expect(onChange).not.toHaveBeenCalled()
  })
})
