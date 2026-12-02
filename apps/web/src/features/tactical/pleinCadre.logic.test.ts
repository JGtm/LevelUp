/**
 * pleinCadre.logic — LE TEST DE NON-CHEVAUCHEMENT du plein cadre : aux trois largeurs de fenêtre que la page vise (1280, 1440 et 1920 px),
 * colonne ouverte comme repliée, le bouton de repli de la colonne ne touche ni la légende de la chaleur, ni le pavé de zoom, ni le bouton des
 * réglages, ni le plan, ni la colonne ; et le plan reste assez large pour se lire.
 *
 * Ce test lit des BOÎTES calculées (`boitesDuPleinCadre`), pas un rendu : jsdom n'a pas de mise en page. Les composants posent leurs largeurs
 * avec les mêmes constantes ; `TacticalFullFrame.test.tsx` vérifie que le rail est bien un frère du plan, hors de lui.
 */
import { describe, expect, it } from 'vitest'

import {
  boitesDuPleinCadre,
  HAUTEUR_POIGNEE_PX,
  LARGEUR_COLONNE_PX,
  LARGEUR_RAIL_PX,
  type Boite,
} from './pleinCadre.logic'

/** Deux boîtes se recouvrent-elles ? Un contact par le bord n'est pas un recouvrement. */
function seRecouvrent(a: Boite, b: Boite): boolean {
  return a.left < b.left + b.width && b.left < a.left + a.width && a.top < b.top + b.height && b.top < a.top + a.height
}

const dedans = (petite: Boite, grande: Boite): boolean =>
  petite.left >= grande.left &&
  petite.top >= grande.top &&
  petite.left + petite.width <= grande.left + grande.width &&
  petite.top + petite.height <= grande.top + grande.height

const FENETRES = [
  { largeur: 1280, hauteur: 720 },
  { largeur: 1440, hauteur: 900 },
  { largeur: 1920, hauteur: 1080 },
] as const

describe.each(FENETRES)('plein cadre à $largeur x $hauteur px', (fenetre) => {
  describe.each([true, false])('colonne ouverte : %s', (ouverte) => {
    const d = boitesDuPleinCadre(fenetre, ouverte)

    it('le bouton de repli ne se superpose à rien de ce que porte le plan', () => {
      expect(seRecouvrent(d.poignee, d.surimpressions.legende)).toBe(false)
      expect(seRecouvrent(d.poignee, d.surimpressions.zoom)).toBe(false)
      expect(seRecouvrent(d.poignee, d.surimpressions.reglages)).toBe(false)
      expect(seRecouvrent(d.poignee, d.plan)).toBe(false)
    })

    it('le bouton de repli ne touche pas la colonne, et tient dans son rail réservé', () => {
      if (d.colonne) expect(seRecouvrent(d.poignee, d.colonne)).toBe(false)
      expect(dedans(d.poignee, d.rail)).toBe(true)
      expect(d.rail.width).toBe(LARGEUR_RAIL_PX)
      expect(d.poignee.height).toBe(HAUTEUR_POIGNEE_PX)
    })

    it('le rail n’appartient ni au plan ni à la colonne : trois bandes qui se suivent sans se couvrir', () => {
      expect(seRecouvrent(d.plan, d.rail)).toBe(false)
      if (d.colonne) {
        expect(seRecouvrent(d.rail, d.colonne)).toBe(false)
        expect(d.plan.left + d.plan.width).toBe(d.rail.left)
        expect(d.rail.left + d.rail.width).toBe(d.colonne.left)
      }
    })

    it('les surimpressions du plan tiennent dans le plan et ne se couvrent pas entre elles', () => {
      const { legende, zoom, reglages } = d.surimpressions
      for (const boite of [legende, zoom, reglages]) expect(dedans(boite, d.plan)).toBe(true)
      expect(seRecouvrent(legende, zoom)).toBe(false)
      expect(seRecouvrent(legende, reglages)).toBe(false)
      expect(seRecouvrent(zoom, reglages)).toBe(false)
    })

    it('le plan reste assez large pour se lire, même colonne ouverte', () => {
      expect(d.plan.width).toBeGreaterThanOrEqual(fenetre.largeur - 2 * 12 - LARGEUR_RAIL_PX - LARGEUR_COLONNE_PX)
      expect(d.plan.width).toBeGreaterThan(700)
    })
  })

  it('ouvrir la colonne pousse le plan : il perd exactement la largeur de la colonne, le rail ne bouge qu’avec lui', () => {
    const fermee = boitesDuPleinCadre(fenetre, false)
    const ouverte = boitesDuPleinCadre(fenetre, true)
    expect(fermee.plan.width - ouverte.plan.width).toBe(LARGEUR_COLONNE_PX)
    expect(ouverte.rail.left).toBe(fermee.rail.left - LARGEUR_COLONNE_PX)
    // Replié, le rail reste réservé au bord droit : le bouton ne disparaît pas.
    expect(fermee.rail.left + fermee.rail.width).toBe(fenetre.largeur - 12)
    expect(fermee.colonne).toBeNull()
  })
})
