import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, render, screen } from '@testing-library/react'
import { ImageDeFondCadree } from './ImageDeFondCadree'

const SRC = '/titles/halo_infinite/Infinite.png'
const NETTE = 'img:not([data-image-de-fond="flou"] img)'

/** jsdom ne fait aucune mise en page : le cadre mesuré est fixé ici. */
function cadre(largeur: number, hauteur: number) {
  vi.spyOn(Element.prototype, 'clientWidth', 'get').mockReturnValue(largeur)
  vi.spyOn(Element.prototype, 'clientHeight', 'get').mockReturnValue(hauteur)
}

/** Simule la fin du chargement de l'image, à sa taille d'origine. */
function charger(img: HTMLElement, largeur: number, hauteur: number) {
  Object.defineProperty(img, 'naturalWidth', { value: largeur, configurable: true })
  Object.defineProperty(img, 'naturalHeight', { value: hauteur, configurable: true })
  fireEvent.load(img)
}

function racine(container: HTMLElement): HTMLElement {
  return container.firstElementChild as HTMLElement
}

function nette(container: HTMLElement): HTMLElement {
  return container.querySelector(NETTE) as HTMLElement
}

function flou(container: HTMLElement): HTMLElement | null {
  return container.querySelector('[data-image-de-fond="flou"]')
}

function boite(img: HTMLElement) {
  const s = (img.parentElement as HTMLElement).style
  return { largeur: parseFloat(s.width), hauteur: parseFloat(s.height) }
}

describe('ImageDeFondCadree', () => {
  beforeEach(() => cadre(0, 0))
  afterEach(() => {
    vi.restoreAllMocks()
    vi.unstubAllGlobals()
  })

  it('image non chargée : elle remplit le cadre, sans copie floutée', () => {
    cadre(1400, 196)
    const { container } = render(<ImageDeFondCadree src={SRC} />)
    expect(racine(container)).toHaveAttribute('data-disposition', 'repli')
    expect(nette(container)).toHaveAttribute('src', SRC)
    expect(flou(container)).toBeNull()
  })

  it('cadre non mesurable : repli même après le chargement', () => {
    const { container } = render(<ImageDeFondCadree src={SRC} />)
    charger(nette(container), 1048, 196)
    expect(racine(container)).toHaveAttribute('data-disposition', 'repli')
    expect(flou(container)).toBeNull()
  })

  it('cadre plus large que l’image : taille d’origine et copie floutée de chaque côté', () => {
    cadre(1400, 196)
    const { container } = render(<ImageDeFondCadree src={SRC} />)
    charger(nette(container), 1048, 196)
    expect(racine(container)).toHaveAttribute('data-disposition', 'net')
    expect(boite(nette(container))).toEqual({ largeur: 1048, hauteur: 196 })
    const copie = flou(container)
    expect(copie).not.toBeNull()
    expect(copie).toHaveAttribute('aria-hidden', 'true')
    expect(copie?.querySelector('img')).toHaveAttribute('src', SRC)
  })

  it('cadre plus étroit que l’image : rognée sur les côtés, jamais agrandie, sans copie floutée', () => {
    cadre(600, 196)
    const { container } = render(<ImageDeFondCadree src={SRC} />)
    charger(nette(container), 1048, 196)
    expect(boite(nette(container))).toEqual({ largeur: 1048, hauteur: 196 })
    expect(flou(container)).toBeNull()
  })

  it('cadre plus haut que l’image : agrandie pour remplir la hauteur, au plus 115 %', () => {
    cadre(1400, 218)
    const { container } = render(<ImageDeFondCadree src={SRC} />)
    charger(nette(container), 1048, 196)
    expect(boite(nette(container)).hauteur).toBeCloseTo(218)
  })

  it('cadre bien plus haut que l’image : l’agrandissement s’arrête à 115 %', () => {
    cadre(1400, 400)
    const { container } = render(<ImageDeFondCadree src={SRC} />)
    charger(nette(container), 1048, 196)
    expect(boite(nette(container)).hauteur).toBeCloseTo(196 * 1.15)
  })

  it('source plus étroite que la moitié du cadre : couche floue seule', () => {
    cadre(1200, 300)
    const { container } = render(<ImageDeFondCadree src={SRC} />)
    charger(nette(container), 400, 225)
    expect(racine(container)).toHaveAttribute('data-disposition', 'flou-seul')
    expect((nette(container).parentElement as HTMLElement).hidden).toBe(true)
    expect(flou(container)).not.toBeNull()
  })

  it('nouvelle adresse : la taille lue de l’ancienne n’est pas réutilisée', () => {
    cadre(1400, 196)
    const { container, rerender } = render(<ImageDeFondCadree src={SRC} />)
    charger(nette(container), 1048, 196)
    expect(racine(container)).toHaveAttribute('data-disposition', 'net')
    rerender(<ImageDeFondCadree src="/autre.png" />)
    expect(racine(container)).toHaveAttribute('data-disposition', 'repli')
    expect(flou(container)).toBeNull()
  })

  it('canevas : taille d’origine en propriété, l’enfant est rendu net puis flou', () => {
    cadre(1500, 272)
    const { container } = render(
      <ImageDeFondCadree tailleOrigine={{ largeur: 1296, hauteur: 272 }}>
        <canvas data-mask-src="/n.webp" />
      </ImageDeFondCadree>,
    )
    expect(racine(container)).toHaveAttribute('data-disposition', 'net')
    expect(container.querySelectorAll('canvas')).toHaveLength(2)
    expect(flou(container)?.querySelector('canvas')).not.toBeNull()
    const net = container.querySelector('canvas:not([data-image-de-fond="flou"] canvas)') as HTMLElement
    expect(boite(net)).toEqual({ largeur: 1296, hauteur: 272 })
  })

  it('canevas dans un cadre plus étroit : un seul rendu, rogné', () => {
    cadre(900, 272)
    const { container } = render(
      <ImageDeFondCadree tailleOrigine={{ largeur: 1296, hauteur: 272 }}>
        <canvas />
      </ImageDeFondCadree>,
    )
    expect(container.querySelectorAll('canvas')).toHaveLength(1)
  })

  it('cadre à proportions fixes : en flux, à ces proportions, puis à la hauteur d’origine', () => {
    cadre(986, 248)
    const { container } = render(<ImageDeFondCadree src={SRC} proportions={986 / 248} />)
    const cadreRacine = racine(container)
    expect(cadreRacine.className).toContain('relative')
    expect(parseFloat(cadreRacine.style.aspectRatio)).toBeCloseTo(986 / 248)
    expect(cadreRacine.style.maxHeight).toBe('')
    charger(nette(container), 986, 248)
    expect(cadreRacine.style.maxHeight).toBe('248px')
    expect(flou(container)).toBeNull()
  })

  it('taille d’origine connue d’avance pour une adresse : la hauteur est juste dès le premier rendu, sans saut au chargement', () => {
    cadre(986, 248)
    const { container } = render(<ImageDeFondCadree src={SRC} proportions={986 / 248} tailleOrigine={{ largeur: 986, hauteur: 248 }} />)
    const cadreRacine = racine(container)
    expect(cadreRacine.style.maxHeight).toBe('248px')
    charger(nette(container), 986, 248)
    expect(cadreRacine.style.maxHeight).toBe('248px')
  })

  it('cadre à proportions fixes plus large que l’image : hauteur d’origine, côtés flous', () => {
    cadre(1400, 248)
    const { container } = render(<ImageDeFondCadree src={SRC} proportions={986 / 248} />)
    charger(nette(container), 986, 248)
    expect(boite(nette(container))).toEqual({ largeur: 986, hauteur: 248 })
    expect(flou(container)).not.toBeNull()
  })

  it('fond décoratif : alt vide, masqué aux lecteurs d’écran', () => {
    render(<ImageDeFondCadree src={SRC} testId="fond" />)
    expect(screen.getByTestId('fond')).toHaveAttribute('alt', '')
    expect(screen.getByTestId('fond')).toHaveAttribute('aria-hidden', 'true')
  })

  it('image à texte alternatif : lisible, non masquée', () => {
    render(<ImageDeFondCadree src={SRC} alt="Passe de combat" />)
    expect(screen.getByAltText('Passe de combat')).not.toHaveAttribute('aria-hidden')
  })

  it('position verticale : le point choisi de l’image reste aligné sur le même point du cadre', () => {
    cadre(1400, 100)
    const { container } = render(<ImageDeFondCadree src={SRC} positionVerticale={45} />)
    charger(nette(container), 1048, 196)
    const s = (nette(container).parentElement as HTMLElement).style
    expect(s.top).toBe('45%')
    expect(s.transform).toContain('-45%')
  })

  it('échec de chargement signalé à l’appelant', () => {
    const onError = vi.fn()
    const { container } = render(<ImageDeFondCadree src={SRC} onError={onError} />)
    fireEvent.error(nette(container))
    expect(onError).toHaveBeenCalledTimes(1)
  })

  it('sans source : la couche existe (fondu enchaîné) mais ne porte aucune image', () => {
    const { container } = render(<ImageDeFondCadree src="" className="opacity-0" />)
    expect(racine(container)).toHaveClass('opacity-0')
    expect(container.querySelector('img')).toBeNull()
  })

  it('observe les changements de taille du cadre et cesse au démontage', () => {
    const observateur = { observe: vi.fn(), disconnect: vi.fn() }
    vi.stubGlobal('ResizeObserver', vi.fn(function () { return observateur }))
    cadre(1400, 196)
    const { unmount } = render(<ImageDeFondCadree src={SRC} />)
    expect(observateur.observe).toHaveBeenCalledTimes(1)
    unmount()
    expect(observateur.disconnect).toHaveBeenCalledTimes(1)
  })
})
