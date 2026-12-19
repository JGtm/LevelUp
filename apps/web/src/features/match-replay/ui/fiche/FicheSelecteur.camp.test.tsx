/**
 * Tests — LE DÉCLENCHEUR DU SÉLECTEUR : le nom du joueur passe avant le nom du camp. Le camp cède sa place le premier (facteur de
 * rétrécissement plus fort) et, s'il ne tient pas en entier, il se retire au lieu de se montrer coupé : le nom garde alors toute
 * la largeur que la rangée lui laisse.
 */
import { cleanup, render } from '@testing-library/react'
import { createRef } from 'react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { SelecteurDeclencheur } from './FicheSelecteur'

afterEach(() => {
  cleanup()
  vi.restoreAllMocks()
})

function monter() {
  return render(
    <SelecteurDeclencheur
      name="WDW Eclipse" camp="Équipe Cobra" ink="var(--ac-team-enemy)" open={false} onToggle={() => {}} locale="fr" innerRef={createRef()}
    />,
  )
}

/** Fait mesurer le nom (`b`) et le camp (`small`) : texte de `scroll` px dans une boîte de `client` px. */
function mesurer(nom: { scroll: number; client: number }, camp: { scroll: number; client: number }) {
  const of = (el: HTMLElement) => (el.tagName === 'B' ? nom : el.tagName === 'SMALL' ? camp : { scroll: 0, client: 0 })
  vi.spyOn(HTMLElement.prototype, 'scrollWidth', 'get').mockImplementation(function (this: HTMLElement) { return of(this).scroll })
  vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockImplementation(function (this: HTMLElement) { return of(this).client })
}

describe('le camp dans le déclencheur', () => {
  it('rétrécit avant le nom et ne passe jamais à la ligne', () => {
    const camp = monter().container.querySelector('small') as HTMLElement
    expect(Number(camp.style.flexShrink)).toBeGreaterThan(1)
    expect(camp.className).toContain('min-w-0')
    expect(camp.className).toContain('overflow-hidden')
    expect(camp.className).toContain('whitespace-nowrap')
  })

  it('le nom et le camp tiennent : les deux s’affichent', () => {
    mesurer({ scroll: 91, client: 91 }, { scroll: 71, client: 71 })
    const { container } = monter()
    expect(container.querySelector('small')).toHaveTextContent('Équipe Cobra')
    expect(container.querySelector('b')).toHaveTextContent('WDW Eclipse')
  })

  it('le nom est coupé (91 px de texte pour 87) : le camp est retiré pour lui rendre sa place', () => {
    mesurer({ scroll: 91, client: 87 }, { scroll: 71, client: 16 })
    const { container } = monter()
    expect(container.querySelector('small')).toBeNull()
    expect(container.querySelector('b')).toHaveTextContent('WDW Eclipse')
  })

  it('le camp est coupé alors que le nom tient : il est retiré plutôt que montré en partie', () => {
    mesurer({ scroll: 91, client: 91 }, { scroll: 71, client: 16 })
    expect(monter().container.querySelector('small')).toBeNull()
  })
})
