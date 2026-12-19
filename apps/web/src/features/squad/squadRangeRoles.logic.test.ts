/**
 * Les décisions PURES de la carte « Rôles de portée ».
 *
 * Ce que ces tests cadenassent : l'ordre des matchs et le gabarit des étiquettes « #N ·
 * carte » (le même que les autres graphes par match de la page) ; les seuils de rôle comme
 * TIERS de la période, jamais des mètres en dur ; le point CREUX sous le plancher, exclu de
 * la tendance et sans rôle ; et la fenêtre glissante — les quatre premiers matchs d'un
 * joueur n'ont pas de rôle, et un match atypique ne fait pas basculer l'étiquette.
 */
import { describe, expect, it } from 'vitest'

import type { MatchRangeProfile } from '@/lib/api/types'
import { metersToGameUnits } from '@/lib/formatters/distance'

import {
  categoriesMatchs,
  aDesRoles,
  FENETRE_ROLE,
  lignesRuban,
  moyenneGlissante,
  ordonnerProfils,
  PLANCHER_MESURE,
  quantileLineaire,
  roleDeEcart,
  rolesFenetre,
  seriesPortee,
  seuilsRoles,
  taillePoint,
  type PointPortee,
} from './squadRangeRoles.logic'

function profil(
  i: number,
  joueurs: { xuid: string; gamertag: string; delta: number; measured?: number }[],
  map?: string,
): MatchRangeProfile {
  return {
    match_id: `m${i}`,
    played_at: `2026-09-${String(10 + i).padStart(2, '0')}T20:00:00Z`,
    map_name: map,
    // Le contrat sert des UNITÉS DU JEU ; les écarts et médianes de ce fichier s'écrivent en mètres
    // (ce que lisent les points du nuage) : le jeu d'essai les ramène en unités avant le contrat.
    lobby_median_m: metersToGameUnits(20),
    lobby_measured: 60,
    players: joueurs.map((j) => ({
      xuid: j.xuid,
      gamertag: j.gamertag,
      median_m: metersToGameUnits(20 + j.delta),
      lobby_delta_m: metersToGameUnits(j.delta),
      measured: j.measured ?? 10,
    })),
  }
}

/** Une suite de N matchs pour un joueur unique, écarts donnés. */
function serieDe(deltas: number[], mesures?: number[]) {
  const profils = deltas.map((d, i) =>
    profil(i, [{ xuid: 'x1', gamertag: 'Kaya', delta: d, measured: mesures?.[i] }]),
  )
  return seriesPortee(ordonnerProfils(profils), ['Kaya'])[0]
}

describe('ordonnerProfils / categoriesMatchs', () => {
  it('range les matchs du PLUS ANCIEN au PLUS RÉCENT, quel que soit l’ordre servi', () => {
    const servis = [profil(2, []), profil(0, []), profil(1, [])]
    expect(ordonnerProfils(servis).map((p) => p.match_id)).toEqual(['m0', 'm1', 'm2'])
  })

  it('étiquette « #N · carte » — même gabarit et même troncature que les autres graphes', () => {
    const profils = ordonnerProfils([
      profil(0, [], 'Streets'),
      profil(1, [], 'Fragmentation'),
      profil(2, []),
    ])
    expect(categoriesMatchs(profils)).toEqual(['#1 · Streets', '#2 · Fragment…', '#3'])
  })
})

describe('seriesPortee', () => {
  it('suit l’ordre du roster (joueur principal en tête), casse indifférente', () => {
    const profils = ordonnerProfils([
      profil(0, [
        { xuid: 'x2', gamertag: 'Wisp', delta: -4 },
        { xuid: 'x1', gamertag: 'JGtm', delta: 2 },
      ]),
    ])
    expect(seriesPortee(profils, ['jgtm', 'Wisp']).map((s) => s.gamertag)).toEqual([
      'JGtm',
      'Wisp',
    ])
  })

  it('marque CREUX un point sous le plancher de frags mesurés', () => {
    const serie = serieDe([3, 3], [PLANCHER_MESURE, PLANCHER_MESURE - 1])
    expect(serie.points.map((p) => p.plein)).toEqual([true, false])
  })
})

describe('seuilsRoles / roleDeEcart', () => {
  it('rend les TIERS des points pleins, pas des mètres en dur', () => {
    const serie = serieDe([0, 3, 6, 9])
    const seuils = seuilsRoles([serie])
    expect(seuils!.bas).toBeCloseTo(quantileLineaire([0, 3, 6, 9], 1 / 3), 9)
    expect(seuils!.haut).toBeCloseTo(quantileLineaire([0, 3, 6, 9], 2 / 3), 9)
    // Une escouade entièrement « longue » garde TROIS rôles internes.
    const longue = serieDe([20, 24, 28, 32])
    const s2 = seuilsRoles([longue])!
    expect(roleDeEcart(20, s2)).toBe('front')
    expect(roleDeEcart(32, s2)).toBe('sniper')
  })

  it('ignore les points creux dans le calcul des seuils', () => {
    const serie = serieDe([0, 3, 6, 9, 999], [10, 10, 10, 10, 1])
    expect(seuilsRoles([serie])!.haut).toBeLessThan(10)
  })

  it('rend `null` quand rien n’est mesuré — pas de bandes fabriquées', () => {
    expect(seuilsRoles([serieDe([5, 5], [1, 2])])).toBeNull()
    expect(seuilsRoles([])).toBeNull()
  })
})

describe('moyenneGlissante', () => {
  it('se tait sur les premiers matchs : la fenêtre n’est pas pleine', () => {
    const serie = serieDe([1, 2, 3, 4, 5, 6])
    const m = moyenneGlissante(serie.points)
    expect(m.slice(0, FENETRE_ROLE - 1)).toEqual([null, null, null, null])
    expect(m[4]).toBeCloseTo(3, 6)
    expect(m[5]).toBeCloseTo(4, 6)
  })

  it('exclut les points creux du numérateur ET du dénominateur', () => {
    const serie = serieDe([2, 2, 2, 2, 100], [10, 10, 10, 10, PLANCHER_MESURE - 1])
    expect(moyenneGlissante(serie.points)[4]).toBeCloseTo(2, 6)
  })
})

describe('rolesFenetre', () => {
  const seuils = { bas: -2, haut: 2 }

  it('rend un rôle dès le premier match plein, sur une fenêtre plus courte au début', () => {
    const serie = serieDe([6, 6, 6, 6, 6])
    expect(rolesFenetre(serie.points, seuils)).toEqual(Array(5).fill('sniper'))
  })

  it('au début, la fenêtre ne compte que les matchs déjà joués', () => {
    const serie = serieDe([-6, 6, 6])
    // Fenêtres : [-6] puis [-6, 6] (moyenne 0) puis [-6, 6, 6] (moyenne 2).
    expect(rolesFenetre(serie.points, seuils)).toEqual(['front', 'polyvalent', 'sniper'])
  })

  it('un match ATYPIQUE ne fait pas basculer l’étiquette (fenêtre de 5)', () => {
    const serie = serieDe([6, 6, 6, 6, -6])
    // Moyenne de la fenêtre = (6+6+6+6-6)/5 = 3,6 → toujours au-dessus du tiers haut.
    expect(rolesFenetre(serie.points, seuils)[4]).toBe('sniper')
  })

  it('ne rend pas de rôle sur un match CREUX, même fenêtre pleine', () => {
    const serie = serieDe([6, 6, 6, 6, 6], [10, 10, 10, 10, PLANCHER_MESURE - 1])
    expect(rolesFenetre(serie.points, seuils)[4]).toBeNull()
  })

  it('ne rend aucun rôle sans seuils (rien de mesuré sur la période)', () => {
    const serie = serieDe([6, 6, 6, 6, 6])
    expect(rolesFenetre(serie.points, null)).toEqual(Array(5).fill(null))
  })
})

describe('taillePoint', () => {
  it('projette les frags mesurés sur la plage réelle, milieu si elle est plate', () => {
    expect(taillePoint(5, 5, 25)).toBeLessThan(taillePoint(25, 5, 25))
    expect(taillePoint(7, 7, 7)).toBe(taillePoint(99, 7, 7))
  })
})

describe('quantileLineaire', () => {
  it('interpole entre les deux rangs encadrants', () => {
    expect(quantileLineaire([0, 10], 0.5)).toBeCloseTo(5, 6)
    expect(quantileLineaire([4], 0.9)).toBe(4)
    expect(quantileLineaire([], 0.5)).toBe(0)
  })
})

describe('typage', () => {
  it('un point porte sa médiane BRUTE à côté de son écart — l’infobulle dit les deux', () => {
    const p: PointPortee = serieDe([3])!.points[0]
    expect(p.medianeM).toBeCloseTo(23, 9)
    expect(p.ecartM).toBeCloseTo(3, 9)
  })
})

describe('lignesRuban', () => {
  const seuils = { bas: -2, haut: 2 }

  it('une ligne par joueur, une case par match joué, le rôle lu sur la fenêtre glissante', () => {
    const serie = serieDe([6, 6, 6, 6, 6, -6])
    const [ligne] = lignesRuban([serie], seuils)
    expect(ligne.gamertag).toBe('Kaya')
    expect(ligne.cellules.map((c) => c.ordre)).toEqual([0, 1, 2, 3, 4, 5])
    // Un rôle dès le premier match ; le match atypique de la fin ne fait pas basculer la fenêtre.
    expect(ligne.cellules.map((c) => c.role)).toEqual(Array(6).fill('sniper'))
  })

  it('la case porte écart, frags mesurés et plein : le petit échantillon se dit dans l’infobulle', () => {
    const serie = serieDe([6, 6, 6, 6, 6], [10, 10, 10, 10, PLANCHER_MESURE - 1])
    const dernier = lignesRuban([serie], seuils)[0].cellules[4]
    expect(dernier).toMatchObject({ ordre: 4, plein: false, role: null, mesures: PLANCHER_MESURE - 1 })
    expect(dernier.ecartM).toBeCloseTo(6, 9)
  })

  it('sans seuils : aucun rôle, toutes les cases vides ; sans série : aucune ligne', () => {
    expect(lignesRuban([serieDe([6, 6, 6, 6, 6])], null)[0].cellules.every((c) => c.role === null)).toBe(true)
    expect(lignesRuban([], seuils)).toEqual([])
  })

  it('un match non joué n’a pas de case (la colonne reste, vide)', () => {
    const profils = [
      profil(0, [{ xuid: 'x1', gamertag: 'A', delta: 1 }, { xuid: 'x2', gamertag: 'B', delta: 2 }]),
      profil(1, [{ xuid: 'x1', gamertag: 'A', delta: 1 }]),
    ]
    const lignes = lignesRuban(seriesPortee(ordonnerProfils(profils), ['A', 'B']), seuils)
    expect(lignes.map((l) => l.cellules.map((c) => c.ordre))).toEqual([[0, 1], [0]])
  })
})

describe('aDesRoles', () => {
  const seuils = { bas: -2, haut: 2 }

  it('vrai dès un premier match plein, faux tant que tous les matchs sont sous le plancher', () => {
    expect(aDesRoles(lignesRuban([serieDe([6])], seuils))).toBe(true)
    expect(aDesRoles(lignesRuban([serieDe([6, 6], [PLANCHER_MESURE - 1, PLANCHER_MESURE - 1])], seuils))).toBe(false)
  })

  it('faux sans ligne, faux sans seuils', () => {
    expect(aDesRoles([])).toBe(false)
    expect(aDesRoles(lignesRuban([serieDe([6, 6, 6, 6, 6])], null))).toBe(false)
  })
})
