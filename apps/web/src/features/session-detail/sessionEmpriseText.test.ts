/**
 * sessionEmpriseText.test.ts — les textes des cartes « Frags et usages » de Sessions : les cartes de
 * l'Escouade et des Séries temporelles gardent leurs titres et leurs aides ; seules les aides propres à
 * la page (cartes de frags, « Contribution aux prises » portée sur la soirée)
 * sont écrites ici. Aucune portée « du périmètre » (V6). L'absence de personne est tenue par
 * `timeseries/usages/textesSansPersonne.test.ts`.
 */
import { describe, expect, it } from 'vitest'

import { EMPRISE_TEXT } from '@/features/squad/emprise/empriseStrings'
import { OBJECTIF_TEXT } from '@/features/squad/objectif/objectifStrings'
import { USAGES_TEXT } from '@/features/timeseries/usages/usagesText'

import { SESSION_CARD_TEXT } from './sessionEmpriseText'

const fr = SESSION_CARD_TEXT.fr

/** Toutes les chaînes d'un objet de textes (fonctions appelées avec des valeurs témoins). */
function strings(o: unknown, out: string[] = [], depth = 0): string[] {
  if (depth > 6 || o == null) return out
  if (typeof o === 'string') out.push(o)
  else if (typeof o === 'function') {
    try {
      const r = (o as (...a: unknown[]) => unknown)(3, 7, 'x', 'y', 'z', 'w')
      if (typeof r === 'string') out.push(r)
    } catch {
      // un formateur qui attend un objet : ignoré
    }
  } else if (typeof o === 'object') for (const v of Object.values(o)) strings(v, out, depth + 1)
  return out
}

describe('SESSION_CARD_TEXT — pleine page', () => {
  it('A et B : titres de l’Escouade, aides propres à la page', () => {
    expect(fr.squad.performanceCharts.fragBreakdownTitle).toBe('Répartition des frags')
    expect(fr.squad.performanceCharts.fragBreakdownInfo).toBe(
      'Frags du joueur sur la soirée : anneau intérieur par classe d’arme, anneau extérieur par rôle ; total au centre, part de chaque classe en légende.',
    )
    expect(fr.squad.weaponKills.title).toBe('Outils de destruction')
    expect(fr.squad.weaponKills.info).toBe(
      'Frags du joueur sur la soirée, arme par arme ; couleur de la barre : classe de l’arme, celle de la Répartition des frags.',
    )
  })

  it('C à H : l’Emprise de l’Escouade, sans variante', () => {
    for (const locale of ['fr', 'en'] as const) {
      expect(SESSION_CARD_TEXT[locale].emprise).toBe(EMPRISE_TEXT[locale])
    }
    const e = fr.emprise
    expect([e.control.title, e.fil.title, e.grid.title]).toEqual([
      'Contrôle des ressources',
      'Contrôle des ressources, cumul par match',
      'Contrôle des ressources, par match',
    ])
    expect([e.production.title, e.yield.title]).toEqual(['Frags par ressource', 'Rendement par ressource'])
    expect([e.ourSide, e.opponent]).toEqual(['Équipe', 'Adversaire'])
  })

  it('F, I, K, L : les cartes des Séries temporelles ; F porte sur la soirée', () => {
    for (const locale of ['fr', 'en'] as const) {
      const v = SESSION_CARD_TEXT[locale]
      const u = USAGES_TEXT[locale]
      expect(v.cards.lives).toBe(u.cards.lives)
      expect(v.cards.equipment).toBe(u.cards.equipment)
      expect(v.sheet).toBe(u.sheet)
      expect({ ...v.cards.mine, info: '' }).toEqual({ ...u.cards.mine, info: '' })
    }
    expect([fr.cards.mine.title, fr.cards.lives.title, fr.sheet.title, fr.cards.equipment.title]).toEqual([
      'Contribution aux prises',
      'Isolement',
      'Part du joueur à l’objectif',
      'Usage d’équipements',
    ])
    expect(fr.cards.mine.info).toBe(
      'Objets pris par l’équipe sur les matchs filmés de la soirée : part du joueur et du reste de l’équipe, en comptes, par volume décroissant.',
    )
  })

  it('J : l’Objectif de l’Escouade, sans variante', () => {
    expect(fr.objectif).toBe(OBJECTIF_TEXT.fr)
    expect(fr.objectif.balance.title).toBe('Rapport de force')
  })
})

describe('SESSION_CARD_TEXT — comparaison', () => {
  it('chaque moitié de la comparaison lit les textes de la pleine page : une seule vue par langue', () => {
    for (const locale of ['fr', 'en'] as const) {
      expect(Object.keys(SESSION_CARD_TEXT[locale]).sort()).toEqual(['cards', 'emprise', 'objectif', 'sheet', 'squad'])
    }
  })
})

describe('SESSION_CARD_TEXT — portée de la page (V6)', () => {
  it('aucune portée « du périmètre » ; ni « in scope » ni « over the scope » en anglais', () => {
    // Les dictionnaires de l'Escouade portent toute leur page (fiches de prises, habitude…) : on lit ce
    // que les cartes de Sessions écrivent.
    const ours = (v: typeof fr) => {
      const e = v.emprise
      return [e.control, e.fil, e.production, e.yield, e.grid, v.objectif.balance, v.cards, v.sheet, v.squad.performanceCharts.fragBreakdownInfo, v.squad.weaponKills.info]
    }
    const frStrings = strings(ours(fr)).join('\n')
    expect(frStrings).not.toMatch(/(du|sur le) périmètre/i)
    const en = SESSION_CARD_TEXT.en
    const enStrings = strings(ours(en)).join('\n')
    expect(enStrings).not.toMatch(/(in|over the) scope|scope total/i)
  })
})
