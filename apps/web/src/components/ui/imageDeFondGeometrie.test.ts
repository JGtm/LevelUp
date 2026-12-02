import { describe, expect, it } from 'vitest'
import { copieFloutee, disposerFond, ECHELLE_MAX_HAUTEUR, masqueDeFondu } from './imageDeFondGeometrie'

const BANNIERE = { largeur: 1048, hauteur: 196 }

function net(d: ReturnType<typeof disposerFond>) {
  if (d.genre !== 'net') throw new Error(`disposition ${d.genre}`)
  return d
}

describe('disposerFond', () => {
  it('taille du cadre ou de l’image inconnue : repli sans copie floutée', () => {
    expect(disposerFond(null, BANNIERE)).toEqual({ genre: 'repli' })
    expect(disposerFond({ largeur: 800, hauteur: 200 }, null)).toEqual({ genre: 'repli' })
    expect(disposerFond({ largeur: 0, hauteur: 200 }, BANNIERE)).toEqual({ genre: 'repli' })
    expect(copieFloutee({ genre: 'repli' })).toBe(false)
  })

  it('cadre de la hauteur de l’image, plus large : taille d’origine, côtés flous', () => {
    const d = net(disposerFond({ largeur: 1400, hauteur: 196 }, BANNIERE))
    expect(d.taille).toEqual(BANNIERE)
    expect(d.fondu.lateral).toBeGreaterThan(0)
    expect(d.fondu.vertical).toBe(0)
    expect(copieFloutee(d)).toBe(true)
  })

  it('cadre plus étroit que l’image : rognée sur les côtés, jamais agrandie, aucun fondu', () => {
    const d = net(disposerFond({ largeur: 600, hauteur: 196 }, BANNIERE))
    expect(d.taille).toEqual(BANNIERE)
    expect(d.fondu).toEqual({ lateral: 0, vertical: 0 })
    expect(copieFloutee(d)).toBe(false)
  })

  it('cadre plus bas que l’image : taille d’origine, rognée en hauteur', () => {
    const d = net(disposerFond({ largeur: 1400, hauteur: 100 }, BANNIERE))
    expect(d.taille).toEqual(BANNIERE)
    expect(d.fondu.vertical).toBe(0)
  })

  it('cadre plus haut que l’image : agrandie juste assez pour remplir la hauteur', () => {
    const d = net(disposerFond({ largeur: 1400, hauteur: 218 }, BANNIERE))
    expect(d.taille.hauteur).toBeCloseTo(218)
    expect(d.taille.largeur).toBeCloseTo((1048 * 218) / 196)
    expect(d.fondu.vertical).toBe(0)
  })

  it('cadre bien plus haut : l’agrandissement s’arrête à 115 %, le haut et le bas se fondent', () => {
    const d = net(disposerFond({ largeur: 1400, hauteur: 400 }, BANNIERE))
    expect(d.taille.hauteur).toBeCloseTo(196 * ECHELLE_MAX_HAUTEUR)
    expect(d.fondu.vertical).toBeGreaterThan(0)
  })

  it('source plus étroite que la moitié du cadre : couche floue seule', () => {
    const d = disposerFond({ largeur: 1200, hauteur: 300 }, { largeur: 400, hauteur: 225 })
    expect(d).toEqual({ genre: 'flou-seul' })
    expect(copieFloutee(d)).toBe(true)
  })

  it('source exactement à la moitié du cadre : centre net conservé', () => {
    expect(disposerFond({ largeur: 800, hauteur: 225 }, { largeur: 400, hauteur: 225 }).genre).toBe('net')
  })

  describe('cadre à proportions fixes', () => {
    const widget = { largeur: 986, hauteur: 248 }

    it('plus étroit que l’image : l’image suit le cadre à la baisse, sans rognage ni flou', () => {
      const d = net(disposerFond({ largeur: 700, hauteur: (700 * 248) / 986 }, widget, true))
      expect(d.taille.largeur).toBeCloseTo(700)
      expect(copieFloutee(d)).toBe(false)
    })

    it('à la largeur d’origine : taille d’origine', () => {
      const d = net(disposerFond({ largeur: 986, hauteur: 248 }, widget, true))
      expect(d.taille).toEqual(widget)
      expect(copieFloutee(d)).toBe(false)
    })

    it('au-delà de la largeur d’origine : hauteur d’origine, jamais agrandie, côtés flous', () => {
      const d = net(disposerFond({ largeur: 1400, hauteur: 248 }, widget, true))
      expect(d.taille).toEqual(widget)
      expect(d.fondu.lateral).toBeGreaterThan(0)
    })
  })
})

describe('masqueDeFondu', () => {
  it('aucun fondu : pas de masque', () => {
    expect(masqueDeFondu({ lateral: 0, vertical: 0 })).toBeNull()
  })

  it('fondu latéral seul : un dégradé horizontal transparent aux deux bords', () => {
    const m = masqueDeFondu({ lateral: 80, vertical: 0 })
    expect(m?.image).toContain('to right')
    expect(m?.image).not.toContain('to bottom')
    expect(m?.image).toContain('currentcolor 80px')
    expect(m?.image).toContain('calc(100% - 80px)')
  })

  it('fondu latéral et vertical : deux dégradés combinés par intersection', () => {
    const m = masqueDeFondu({ lateral: 80, vertical: 20 })
    expect(m?.image).toContain('to right')
    expect(m?.image).toContain('to bottom')
    expect(m?.composite).toBe('intersect')
  })
})
