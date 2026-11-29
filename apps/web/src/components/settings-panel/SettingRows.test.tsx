/**
 * SettingRows — les lignes communes aux panneaux de réglages : la règle unique des réglages enfants, la ligne grisée qui dit
 * pourquoi, l'option indisponible d'un choix, l'interrupteur maître à trois états et la coupe par étage.
 */
import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'

import { FloorRow, type FloorControls, type FloorRowText } from './FloorRow'
import { CHILD_CLASS } from './settingRowStyle'
import { ListRow, RubricHeader, SegmentedRow, SwitchRow, type ChoiceOption } from './SettingRows'

const OPTIONS: ChoiceOption[] = [
  { value: 'a', label: 'Alpha', hint: 'Premier.' },
  { value: 'b', label: 'Bravo', unavailable: 'Pas pour cette carte.' },
]

const row = (id: string) => document.querySelector(`[data-setting="${id}"]`) as HTMLElement

describe('la règle des réglages enfants : une seule valeur, quelle que soit la forme', () => {
  it('interrupteur, segmenté et liste portent le même retrait, et seuls les enfants', () => {
    render(
      <>
        <SwitchRow id="s-enfant" active child label="Interrupteur" ariaLabel="Interrupteur" on={false} onChange={() => {}} />
        <SegmentedRow id="g-enfant" active child label="Segmenté" ariaLabel="Segmenté" options={OPTIONS} value="a" onChange={() => {}} />
        <ListRow id="l-enfant" active child label="Liste" options={OPTIONS} value="a" onChange={() => {}} />
        <SwitchRow id="s-seul" active label="Autre" ariaLabel="Autre" on={false} onChange={() => {}} />
        <SegmentedRow id="g-seul" active label="Autre segmenté" ariaLabel="Autre segmenté" options={OPTIONS} value="a" onChange={() => {}} />
        <ListRow id="l-seul" active label="Autre liste" options={OPTIONS} value="a" onChange={() => {}} />
      </>,
    )
    for (const id of ['s-enfant', 'g-enfant', 'l-enfant']) expect(row(id).className).toContain(CHILD_CLASS)
    for (const id of ['s-seul', 'g-seul', 'l-seul']) expect(row(id).className).not.toContain(CHILD_CLASS)
  })
})

describe('une ligne indisponible reste à sa place et dit pourquoi', () => {
  it('grisée : atteignable au clavier, annoncée désactivée, la raison en infobulle, ses commandes inertes', () => {
    const onChange = vi.fn()
    render(<SwitchRow id="calque" active={false} tip="Choisissez d’abord une zone." label="Tueurs" ariaLabel="Tueurs" on={false} onChange={onChange} />)
    expect(row('calque')).toHaveAttribute('title', 'Choisissez d’abord une zone.')
    expect(row('calque')).toHaveAttribute('aria-disabled', 'true')
    expect(row('calque')).toHaveAttribute('tabindex', '0')
    expect(screen.getByRole('switch', { name: 'Tueurs' })).toBeDisabled()
    fireEvent.click(screen.getByText('Tueurs'))
    expect(onChange).not.toHaveBeenCalled()
  })

  it('une option indisponible d’un segmenté reste proposée, dit sa raison et ne se choisit pas', () => {
    const onChange = vi.fn()
    render(<SegmentedRow id="fond" active label="Fond" ariaLabel="Fond" options={OPTIONS} value="a" onChange={onChange} />)
    const bravo = screen.getByRole('radio', { name: 'Bravo' })
    expect(bravo).toHaveAttribute('aria-disabled', 'true')
    expect(bravo).toHaveAttribute('title', 'Pas pour cette carte.')
    fireEvent.click(bravo)
    expect(onChange).not.toHaveBeenCalled()
    fireEvent.click(screen.getByRole('radio', { name: 'Alpha' }))
    expect(onChange).toHaveBeenCalledWith('a')
  })

  it('une option indisponible d’une liste reste proposée, désactivée', () => {
    render(<ListRow id="lecture" active label="Lecture" options={OPTIONS} value="a" onChange={() => {}} />)
    expect(screen.getByRole('option', { name: 'Bravo' })).toBeDisabled()
    expect(screen.getByRole('option', { name: 'Alpha' })).not.toBeDisabled()
  })
})

describe('l’en-tête d’une rubrique', () => {
  const master = (state: 'all' | 'some' | 'none', onChange = () => {}) => ({ state, countText: '1 sur 2', label: 'Tout : Calques', onChange })

  it.each([
    ['all', 'true'],
    ['some', 'mixed'],
    ['none', 'false'],
  ] as const)('le maître à l’état %s est annoncé « %s »', (state, checked) => {
    render(<RubricHeader title="Calques" hint="Ce qui se dessine." master={master(state)} />)
    expect(screen.getByRole('switch', { name: 'Tout : Calques' })).toHaveAttribute('aria-checked', checked)
    expect(screen.getByText('1 sur 2')).toBeInTheDocument()
  })

  it('sans maître, ni compte ni interrupteur', () => {
    render(<RubricHeader title="Lecture" hint="Ce que le plan mesure." />)
    expect(screen.queryByRole('switch')).toBeNull()
    expect(screen.getByRole('heading', { name: 'Lecture' })).toBeInTheDocument()
  })

  it('le geste du maître est celui de l’appelant', () => {
    const onChange = vi.fn()
    render(<RubricHeader title="Calques" hint="" master={master('some', onChange)} />)
    fireEvent.click(screen.getByRole('switch', { name: 'Tout : Calques' }))
    expect(onChange).toHaveBeenCalledTimes(1)
  })
})

describe('la coupe par étage', () => {
  const TEXT: FloorRowText = {
    title: 'Étage',
    all: 'Tout',
    allHint: 'Aucune coupe.',
    rankFmt: (rank) => (rank === 0 ? 'Bas' : `Étage ${rank}`),
    height: 'Hauteur',
    heightAria: 'Hauteur de la coupe',
    heightNeedsCut: 'Choisissez un étage pour régler la hauteur.',
  }
  const READY: FloorControls['state'] = { state: 'ready', chips: [{ rank: 0, z: 0 }, { rank: 1, z: 2.2 }], min: 0, max: 4.4 }

  function floor(over: Partial<FloorControls> = {}): FloorControls {
    return { state: READY, cut: null, selectAll: vi.fn(), selectRank: vi.fn(), setHeight: vi.fn(), ...over }
  }

  it('le curseur est toujours visible : grisé, avec sa raison, tant qu’aucune coupe n’est choisie', () => {
    render(<FloorRow id="floor" label="Étage" floor={floor()} text={TEXT} active />)
    const curseur = screen.getByRole('slider', { name: 'Hauteur de la coupe' })
    expect(curseur).toBeDisabled()
    expect(curseur.closest('label')).toHaveAttribute('title', 'Choisissez un étage pour régler la hauteur.')
  })

  it('sous une coupe, le curseur bouge, sauf si l’appelant le verrouille (un suivi règle la coupe)', () => {
    const { rerender } = render(<FloorRow id="floor" label="Étage" floor={floor({ cut: 2.2 })} text={TEXT} active />)
    expect(screen.getByRole('slider')).not.toBeDisabled()
    rerender(<FloorRow id="floor" label="Étage" floor={floor({ cut: 2.2 })} text={TEXT} active sliderLock="Le suivi règle la coupe." />)
    expect(screen.getByRole('slider')).toBeDisabled()
    expect(screen.getByRole('slider').closest('label')).toHaveAttribute('title', 'Le suivi règle la coupe.')
  })

  it('une carte sans maillage : toute la ligne est grisée avec sa raison, jamais masquée', () => {
    render(<FloorRow id="floor" label="Étage" floor={floor({ state: { state: 'noMesh' } })} text={TEXT} active={false} tip="Cette carte n’a pas de maillage." />)
    expect(row('floor')).toHaveAttribute('aria-disabled', 'true')
    expect(row('floor')).toHaveAttribute('title', 'Cette carte n’a pas de maillage.')
    expect(screen.getByRole('radio', { name: 'Tout' })).toBeDisabled()
  })

  it('un étage se choisit par sa hauteur exacte, « Tout » lève la coupe', () => {
    const f = floor({ cut: 2.2 })
    render(<FloorRow id="floor" label="Étage" floor={f} text={TEXT} active />)
    expect(screen.getByRole('radio', { name: 'Étage 1' })).toHaveAttribute('aria-checked', 'true')
    fireEvent.click(screen.getByRole('radio', { name: 'Bas' }))
    expect(f.selectRank).toHaveBeenCalledWith(0)
    fireEvent.click(screen.getByRole('radio', { name: 'Tout' }))
    expect(f.selectAll).toHaveBeenCalled()
  })
})
