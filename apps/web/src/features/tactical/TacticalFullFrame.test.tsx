/**
 * TacticalFullFrame — le corps de la vue au plein cadre : les MÊMES nœuds dans les deux modes, un rail réservé au bouton de repli (frère du
 * plan, jamais posé dessus), une colonne repliée au départ et qui pousse le plan quand elle s'ouvre, les largeurs prises aux constantes de
 * `pleinCadre.logic` (celles du test de non-chevauchement).
 */
import { act, fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'

import { getTacticalText } from './i18n'
import { boitesDuPleinCadre, LARGEUR_COLONNE_PX, LARGEUR_RAIL_PX } from './pleinCadre.logic'
import { BoutonsDuCadre, CorpsDeLaVue } from './TacticalFullFrame'
import { useCadreDeLaPage } from './useCadreDeLaPage'

const t = getTacticalText('fr')

/** La page minimale : un bandeau qui porte les boutons du cadre, un plan et une colonne. */
function Banc() {
  const cadre = useCadreDeLaPage()
  return (
    <CorpsDeLaVue
      t={t}
      cadre={cadre}
      occupe={false}
      classeColonne="colonne-standard"
      estompe=""
      plan={
        <div data-testid="plan">
          <BoutonsDuCadre t={t} cadre={cadre} />
        </div>
      }
      colonne={<p data-testid="contenu-colonne">zone et rejeux</p>}
    />
  )
}

const corps = () => screen.getByTestId('tactical-analysis-body')
const colonne = () => document.getElementById('tactical-colonne-analyse') as HTMLElement

describe('une bascule de cadre annonce un redimensionnement', () => {
  it('entrer, ouvrir la colonne, la replier, sortir : le panneau ancré et les mesures du plan se refont', () => {
    render(<Banc />)
    let annonces = 0
    const compter = () => {
      annonces += 1
    }
    window.addEventListener('resize', compter)
    try {
      fireEvent.click(screen.getByRole('button', { name: t.frame.enter }))
      expect(annonces).toBe(1)
      fireEvent.click(screen.getByRole('button', { name: t.frame.analysis }))
      expect(annonces).toBe(2)
      fireEvent.click(screen.getByTestId('tactical-colonne-poignee'))
      expect(annonces).toBe(3)
      fireEvent.click(screen.getByRole('button', { name: new RegExp(t.frame.exit) }))
      expect(annonces).toBe(4)
    } finally {
      window.removeEventListener('resize', compter)
    }
  })
})

describe('hors plein cadre', () => {
  it('la grille de la page : ni rail ni bouton de repli, la colonne garde sa classe', () => {
    render(<Banc />)
    expect(corps()).not.toHaveAttribute('data-plein-cadre')
    expect(corps().className).toContain('grid')
    expect(screen.queryByTestId('tactical-rail')).toBeNull()
    expect(colonne().className).toContain('colonne-standard')
    expect(screen.getByRole('button', { name: t.frame.enter })).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: t.frame.exit })).toBeNull()
  })
})

describe('au plein cadre', () => {
  it('entrer ne remonte ni le plan ni la colonne : ce sont les mêmes nœuds', () => {
    render(<Banc />)
    const plan = screen.getByTestId('plan')
    const contenu = screen.getByTestId('contenu-colonne')
    fireEvent.click(screen.getByRole('button', { name: t.frame.enter }))
    expect(screen.getByTestId('plan')).toBe(plan)
    expect(screen.getByTestId('contenu-colonne')).toBe(contenu)
    expect(corps()).toHaveAttribute('data-plein-cadre')
    expect(corps().className).toContain('fixed')
  })

  it('la colonne est repliée à l’entrée ; le bandeau offre « Analyse » et « Quitter le plein cadre »', () => {
    render(<Banc />)
    fireEvent.click(screen.getByRole('button', { name: t.frame.enter }))
    expect(colonne().className).toContain('hidden')
    expect(screen.getByRole('button', { name: t.frame.analysis })).toHaveAttribute('aria-expanded', 'false')
    expect(screen.getByRole('button', { name: new RegExp(t.frame.exit) })).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: t.frame.enter })).toBeNull()
  })

  it('le bouton de repli est dans le rail : un frère du plan, de la largeur réservée, jamais un enfant du plan', () => {
    render(<Banc />)
    fireEvent.click(screen.getByRole('button', { name: t.frame.enter }))
    const rail = screen.getByTestId('tactical-rail')
    const poignee = screen.getByTestId('tactical-colonne-poignee')
    expect(rail.style.width).toBe(`${LARGEUR_RAIL_PX}px`)
    expect(rail.contains(poignee)).toBe(true)
    expect(screen.getByTestId('plan').contains(poignee)).toBe(false)
    expect(rail.parentElement).toBe(corps())
    expect(screen.getByTestId('plan').parentElement).toBe(corps())
    // Le rail se place entre le plan et la colonne.
    const ordre = Array.from(corps().children)
    expect(ordre.indexOf(screen.getByTestId('plan'))).toBeLessThan(ordre.indexOf(rail))
    expect(ordre.indexOf(rail)).toBeLessThan(ordre.indexOf(colonne()))
  })

  it('le rail reste en place colonne repliée comme ouverte, et le bouton dit ce qu’il fait', () => {
    render(<Banc />)
    fireEvent.click(screen.getByRole('button', { name: t.frame.enter }))
    expect(screen.getByRole('button', { name: t.frame.analysisOpen })).toBeInTheDocument()
    fireEvent.click(screen.getByTestId('tactical-colonne-poignee'))
    expect(screen.getByTestId('tactical-rail')).toBeInTheDocument()
    expect(screen.getByTestId('tactical-colonne-poignee')).toHaveAttribute('aria-expanded', 'true')
    expect(screen.getByTestId('tactical-colonne-poignee')).toHaveAttribute('aria-label', t.frame.analysisClose)
    fireEvent.click(screen.getByTestId('tactical-colonne-poignee'))
    expect(screen.getByTestId('tactical-rail')).toBeInTheDocument()
    expect(screen.getByTestId('tactical-colonne-poignee')).toHaveAttribute('aria-expanded', 'false')
  })

  it('ouverte, la colonne a la largeur réservée et est reliée à ses deux boutons ; « Analyse » fait de même', () => {
    render(<Banc />)
    fireEvent.click(screen.getByRole('button', { name: t.frame.enter }))
    fireEvent.click(screen.getByRole('button', { name: t.frame.analysis }))
    expect(colonne().style.width).toBe(`${LARGEUR_COLONNE_PX}px`)
    expect(colonne().className).not.toContain('hidden')
    for (const bouton of [screen.getByRole('button', { name: t.frame.analysis }), screen.getByTestId('tactical-colonne-poignee')]) {
      expect(bouton).toHaveAttribute('aria-controls', 'tactical-colonne-analyse')
      expect(bouton).toHaveAttribute('aria-expanded', 'true')
    }
  })

  it('« Quitter le plein cadre » rend la page : plus de rail, la colonne retrouve sa classe', () => {
    render(<Banc />)
    fireEvent.click(screen.getByRole('button', { name: t.frame.enter }))
    fireEvent.click(screen.getByRole('button', { name: new RegExp(t.frame.exit) }))
    expect(corps()).not.toHaveAttribute('data-plein-cadre')
    expect(screen.queryByTestId('tactical-rail')).toBeNull()
    expect(colonne().className).toContain('colonne-standard')
  })

  it('rouvrir le plein cadre après l’avoir quitté ramène la colonne repliée', () => {
    render(<Banc />)
    fireEvent.click(screen.getByRole('button', { name: t.frame.enter }))
    fireEvent.click(screen.getByRole('button', { name: t.frame.analysis }))
    fireEvent.click(screen.getByRole('button', { name: new RegExp(t.frame.exit) }))
    act(() => screen.getByRole('button', { name: t.frame.enter }).click())
    expect(colonne().className).toContain('hidden')
  })
})

/**
 * Des boîtes RENDUES, pas seulement les constantes : jsdom n'a pas de mise en page, on y simule celle du cadre à partir de ce que le
 * composant a réellement écrit (la largeur en ligne du rail et de la colonne, la classe `hidden` d'une colonne repliée), la fenêtre
 * faisant le reste (le plan prend ce qui reste, `flex-1`). Les boîtes lues sont ensuite comparées à celles que `pleinCadre.logic` calcule.
 */
describe.each([1280, 1440, 1920])('les boîtes rendues à %i px', (largeur) => {
  const HAUTEUR = 900
  const MARGE = 12

  type Boite = { left: number; top: number; width: number; height: number }
  const recouvrent = (a: Boite, b: Boite) => a.left < b.left + b.width && b.left < a.left + a.width && a.top < b.top + b.height && b.top < a.top + a.height

  /** La mise en page du corps : ses enfants en ligne, dans la marge du cadre, les largeurs prises à leur style rendu. */
  function simuler(): { plan: Boite; rail: Boite; poignee: Boite; colonne: Boite | null } {
    const enfants = Array.from(corps().children) as HTMLElement[]
    const [plan, rail, laColonne] = enfants
    const largeurDe = (el: HTMLElement) => (el.className.includes('hidden') ? 0 : parseFloat(el.style.width || '0'))
    const interieur = largeur - 2 * MARGE
    const wRail = largeurDe(rail)
    const wColonne = largeurDe(laColonne)
    const wPlan = interieur - wRail - wColonne
    const haut = { top: MARGE, height: HAUTEUR - 2 * MARGE }
    const boites = new Map<Element, Boite>([
      [plan, { left: MARGE, width: wPlan, ...haut }],
      [rail, { left: MARGE + wPlan, width: wRail, ...haut }],
      [laColonne, { left: MARGE + wPlan + wRail, width: wColonne, ...haut }],
    ])
    for (const [el, b] of boites) {
      vi.spyOn(el, 'getBoundingClientRect').mockReturnValue({ ...b, x: b.left, y: b.top, right: b.left + b.width, bottom: b.top + b.height, toJSON: () => ({}) })
    }
    const poignee = screen.getByTestId('tactical-colonne-poignee')
    const r = (el: Element) => el.getBoundingClientRect()
    return {
      plan: r(plan),
      rail: r(rail),
      poignee: { left: r(rail).left, top: r(rail).top + 8, width: r(rail).width, height: parseFloat(poignee.style.height) },
      colonne: wColonne > 0 ? r(laColonne) : null,
    }
  }

  it.each([true, false])('colonne ouverte : %s — le plan, le rail et la colonne se suivent sans se couvrir, comme le calcule la logique', (ouverte) => {
    render(<Banc />)
    fireEvent.click(screen.getByRole('button', { name: t.frame.enter }))
    if (ouverte) fireEvent.click(screen.getByRole('button', { name: t.frame.analysis }))
    const vu = simuler()
    const attendu = boitesDuPleinCadre({ largeur, hauteur: HAUTEUR }, ouverte)
    expect(vu.plan).toMatchObject({ left: attendu.plan.left, width: attendu.plan.width })
    expect(vu.rail).toMatchObject({ left: attendu.rail.left, width: attendu.rail.width })
    expect(vu.colonne === null ? null : { left: vu.colonne.left, width: vu.colonne.width }).toEqual(
      attendu.colonne ? { left: attendu.colonne.left, width: attendu.colonne.width } : null,
    )
    expect(recouvrent(vu.plan, vu.rail)).toBe(false)
    if (vu.colonne) expect(recouvrent(vu.rail, vu.colonne)).toBe(false)
    // Le bouton de repli : dans le rail, jamais sur le plan, qui porte la légende, le pavé de zoom et le bouton des réglages.
    expect(recouvrent(vu.poignee, vu.plan)).toBe(false)
    expect(vu.poignee.left).toBeGreaterThanOrEqual(vu.rail.left)
    expect(vu.poignee.left + vu.poignee.width).toBeLessThanOrEqual(vu.rail.left + vu.rail.width)
  })
})
