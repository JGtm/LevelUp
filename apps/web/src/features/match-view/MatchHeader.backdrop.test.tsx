/**
 * MatchHeaderBackdrop — la cascade de l'image de fond (D-6) : grande image, puis miniature, puis fond uni.
 */
import { afterEach, describe, it, expect, vi } from 'vitest'
import { fireEvent, render, screen } from '@testing-library/react'
import { MatchHeaderBackdrop } from './MatchHeader.backdrop'

const HERO = '/api/v1/assets/maps/halo_infinite/m/hero?v=1'
const THUMB = '/static/maps/halo_infinite/Streets.png'

function image(): HTMLElement | null {
  return screen.queryByTestId('match-header-backdrop-image')
}

describe('MatchHeaderBackdrop', () => {
  it('grande image servie : elle est le fond', () => {
    render(<MatchHeaderBackdrop heroUrl={HERO} thumbUrl={THUMB}>contenu</MatchHeaderBackdrop>)
    expect(image()).toHaveAttribute('src', HERO)
    expect(screen.getByText('contenu')).toBeInTheDocument()
  })

  it('grande image en échec : repli sur la miniature, puis sur le fond uni', () => {
    const { container } = render(<MatchHeaderBackdrop heroUrl={HERO} thumbUrl={THUMB}>contenu</MatchHeaderBackdrop>)
    fireEvent.error(image() as HTMLElement)
    expect(image()).toHaveAttribute('src', THUMB)
    fireEvent.error(image() as HTMLElement)
    expect(image()).toBeNull()
    // Le voile disparaît avec l'image : le fond uni sombre reste, le contenu aussi.
    expect(container.querySelector('.bg-scrim\\/60')).toBeNull()
    expect(screen.getByText('contenu')).toBeInTheDocument()
  })

  it('pas de grande image (Halo 5, carte sans image publiée) : la miniature sous le même voile', () => {
    const { container } = render(<MatchHeaderBackdrop thumbUrl={THUMB}>contenu</MatchHeaderBackdrop>)
    expect(image()).toHaveAttribute('src', THUMB)
    expect(container.querySelector('.bg-scrim\\/60')).not.toBeNull()
  })

  it('aucune image : fond uni, aucune balise img', () => {
    const { container } = render(<MatchHeaderBackdrop>contenu</MatchHeaderBackdrop>)
    expect(image()).toBeNull()
    expect(container.querySelector('img')).toBeNull()
    expect(container.firstElementChild?.className).toContain('bg-scrim')
  })

  it('un autre match (nouvelle adresse) repart d’un état propre après un échec', () => {
    const { rerender } = render(<MatchHeaderBackdrop heroUrl={HERO}>contenu</MatchHeaderBackdrop>)
    fireEvent.error(image() as HTMLElement)
    expect(image()).toBeNull()
    rerender(<MatchHeaderBackdrop heroUrl="/api/v1/assets/maps/halo_infinite/autre/hero?v=2">contenu</MatchHeaderBackdrop>)
    expect(image()).toHaveAttribute('src', '/api/v1/assets/maps/halo_infinite/autre/hero?v=2')
  })

  describe('cadrage de l’image', () => {
    afterEach(() => vi.restoreAllMocks())

    function cadre(largeur: number, hauteur: number) {
      vi.spyOn(Element.prototype, 'clientWidth', 'get').mockReturnValue(largeur)
      vi.spyOn(Element.prototype, 'clientHeight', 'get').mockReturnValue(hauteur)
    }

    function charger(largeur: number, hauteur: number) {
      const img = image() as HTMLElement
      Object.defineProperty(img, 'naturalWidth', { value: largeur, configurable: true })
      Object.defineProperty(img, 'naturalHeight', { value: hauteur, configurable: true })
      fireEvent.load(img)
    }

    it('bandeau plus large que la grande image : taille d’origine, copie floutée de chaque côté, une seule image nette', () => {
      cadre(1900, 260)
      const { container } = render(<MatchHeaderBackdrop heroUrl={HERO}>contenu</MatchHeaderBackdrop>)
      charger(1516, 852)
      expect(container.querySelector('[data-disposition]')).toHaveAttribute('data-disposition', 'net')
      expect(container.querySelector('[data-image-de-fond="flou"] img')).toHaveAttribute('src', HERO)
      expect(screen.getAllByTestId('match-header-backdrop-image')).toHaveLength(1)
    })

    it('miniature plus étroite que la moitié du bandeau : couche floue seule', () => {
      cadre(1200, 260)
      const { container } = render(<MatchHeaderBackdrop thumbUrl={THUMB}>contenu</MatchHeaderBackdrop>)
      charger(400, 225)
      expect(container.querySelector('[data-disposition]')).toHaveAttribute('data-disposition', 'flou-seul')
    })
  })
})
