import { afterEach, describe, expect, it, vi } from 'vitest'
import { render } from '@testing-library/react'
import { NameplateFond } from './NameplateFond'

const COULEURS = { primary: '#000000', secondary: '#000000', tertiary: '#000000' } as never

describe('NameplateFond', () => {
  afterEach(() => vi.restoreAllMocks())

  it('la plaque du titre et de l’identifiant demandés', () => {
    const { container } = render(<NameplateFond titleSlug="halo_5" nameplateId="160" colors={COULEURS} />)
    expect(container.querySelector('canvas')).toHaveAttribute('data-mask-src', '/titles/halo_5/spartan/nameplates/160.webp')
  })

  it('bandeau plus large que la plaque : la plaque garde sa taille, côtés flous', () => {
    vi.spyOn(Element.prototype, 'clientWidth', 'get').mockReturnValue(1600)
    vi.spyOn(Element.prototype, 'clientHeight', 'get').mockReturnValue(272)
    const { container } = render(<NameplateFond titleSlug="halo_5" nameplateId="160" colors={COULEURS} />)
    expect(container.firstElementChild).toHaveAttribute('data-disposition', 'net')
    expect(container.querySelectorAll('canvas')).toHaveLength(2)
    expect(container.querySelector('[data-image-de-fond="flou"] canvas')).not.toBeNull()
  })

  it('bandeau plus étroit que la plaque : un seul rendu, rogné', () => {
    vi.spyOn(Element.prototype, 'clientWidth', 'get').mockReturnValue(900)
    vi.spyOn(Element.prototype, 'clientHeight', 'get').mockReturnValue(218)
    const { container } = render(<NameplateFond titleSlug="halo_5" nameplateId="160" colors={COULEURS} />)
    expect(container.querySelectorAll('canvas')).toHaveLength(1)
  })
})
