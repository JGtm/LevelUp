import { describe, expect, it } from 'vitest'

import { gabaritDeLaRoute, piedDePageAffiche } from './piedDePage'

describe('piedDePageAffiche', () => {
  it('par défaut, la coquille pose le pied de page', () => {
    expect(piedDePageAffiche([{}, { staticData: {} }])).toBe(true)
  })

  it('une route de la chaîne qui le refuse suffit à le retirer (vue cockpit)', () => {
    expect(piedDePageAffiche([{ staticData: {} }, { staticData: { piedDePage: false } }])).toBe(false)
  })

  it('piedDePage: true ne force rien de plus que le défaut', () => {
    expect(piedDePageAffiche([{ staticData: { piedDePage: true } }])).toBe(true)
  })
})

describe('gabaritDeLaRoute', () => {
  it('sans route ni déclaration, le gabarit est « tableau »', () => {
    expect(gabaritDeLaRoute([])).toBe('tableau')
    expect(gabaritDeLaRoute([{}, { staticData: {} }])).toBe('tableau')
  })

  it('retourne le gabarit déclaré par la route', () => {
    expect(gabaritDeLaRoute([{ staticData: { gabarit: 'lecture' } }])).toBe('lecture')
    expect(gabaritDeLaRoute([{ staticData: { gabarit: 'pleine' } }])).toBe('pleine')
    expect(gabaritDeLaRoute([{ staticData: { gabarit: 'tableau' } }])).toBe('tableau')
  })

  it('la route la plus profonde qui en déclare un l’emporte', () => {
    expect(
      gabaritDeLaRoute([
        { staticData: { gabarit: 'lecture' } },
        { staticData: {} },
        { staticData: { gabarit: 'pleine' } },
      ]),
    ).toBe('pleine')
    expect(
      gabaritDeLaRoute([{ staticData: { gabarit: 'pleine' } }, { staticData: { gabarit: 'tableau' } }]),
    ).toBe('tableau')
  })

  it('une route sans déclaration ne retire pas le gabarit d’un parent', () => {
    expect(gabaritDeLaRoute([{ staticData: { gabarit: 'lecture' } }, { staticData: {} }, {}])).toBe('lecture')
  })
})
