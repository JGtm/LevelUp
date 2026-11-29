/**
 * ReplayPlayerCard.reports.test.tsx — LES REPORTS EN INFOBULLE de la tuile : ce qui n'a pas la place d'être écrit sur la fiche
 * passe dans un `title`, avec sa valeur et l'âge de sa lecture (armes, munitions, grenades, score, marques de la lecture
 * d'inventaire, estompage par cellule, anglais). Roster : `test/tuileBTB.tsx`.
 */
import { describe, expect, it } from 'vitest'
import { render, within } from '@testing-library/react'

import { NO_ALLEGIANCE } from '@/lib/replay/filmAllegiance'

import { cellule, documentBTB, FRAME, renderBTB, tableauBTB, tuile } from '../test/tuileBTB'
import { ReplayRowFromBoard } from '../test/replayRowFromBoard'

/** La cellule de l'arme en main d'une tuile : celle qui porte l'âge de la lecture des armes. */
function rangeeArmes(t: HTMLElement): HTMLElement {
  return within(t).getByTitle(/Armes (lues il y a|de la première image-clé)|Weapons (read|from the first keyframe)/)
}

describe('ReplayPlayerCard — la tuile : reports (ce qui quitte la tuile est dans un `title`, avec sa valeur)', () => {
  it('une cellule d’arme en main et une seconde arme discrète ; l’arme rangée est aussi NOMMÉE dans le `title` (weaponStowedFmt) ; loadout non lu → cellules vides', () => {
    const { vue } = renderBTB(12)
    const alpha = tuile(vue, 'Alpha')
    const main = rangeeArmes(alpha)
    expect(main.title).toMatch(/^Arme rangée : Pistolet · /)
    expect(main.title).toContain('Armes lues il y a')
    expect(main.className).toContain('rc-k--w1')
    expect(within(main).getByRole('img', { name: 'Fusil' }).style.width).toBe('26px')
    // La seconde arme est une vignette sans infobulle propre : celle de la main la nomme.
    const seconde = cellule(alpha, 'rc-k--w2')
    expect(seconde.hasAttribute('title')).toBe(false)
    expect(within(seconde).getByRole('img', { name: 'Pistolet' }).style.width).toBe('12px')
    // Le loadout sans lecture : les deux cellules existent, vides, sans texte de lacune.
    const bravo = tuile(vue, 'Bravo')
    expect(cellule(bravo, 'rc-k--w1').textContent).toBe('')
    expect(cellule(bravo, 'rc-k--w2').textContent).toBe('')
    expect(within(bravo).queryByTitle(/non lue/)).toBeNull()
  })

  it('munitions de la main dans le `title` de l’arme : compte, charge restante, pleines — et RIEN en D=2', () => {
    const { vue } = renderBTB(12)
    expect(rangeeArmes(tuile(vue, 'Alpha')).title).toContain('Munitions : 10 / 20')
    expect(rangeeArmes(tuile(vue, 'Juliett')).title).toContain('Charge restante : 75 %')
    expect(rangeeArmes(tuile(vue, 'Hotel')).title).toContain('Munitions pleines')
    // Armes rangées (D=2) : aucune arme en main, aucune munition à décrire — ni lacune.
    const india = rangeeArmes(tuile(vue, 'India')).title
    expect(india).not.toContain('Munitions')
    expect(india).not.toContain('Charge')
    expect(india).not.toContain('dégainée')
    // Et aucune munition en TEXTE sur aucune tuile.
    expect(vue.queryByText('10')).toBeNull()
    expect(vue.queryByText('75%')).toBeNull()
    expect(vue.queryByLabelText('Munitions pleines')).toBeNull()
  })

  it('stock des grenades dans le `title` de la cellule (grenadeBoxHint), sélection LUE / DÉDUITE / inconnue ; le compte du type désigné à côté de l’icône', () => {
    const { vue } = renderBTB(12)
    const alpha = tuile(vue, 'Alpha')
    const cell = within(alpha).getByTitle(/Fragmentation ×1 · Plasma ×2 · Grenades lues il y a/)
    expect(cell.title).toContain('Fragmentation — Type équipé, LU dans le film')
    expect(cell.className).toContain('rc-k--gr')
    expect(within(cell).getByRole('img', { name: 'Fragmentation' })).toBeTruthy()
    expect(cell.textContent, 'le stock du type désigné, sans le mot').toBe('1')
    // Un seul type porté, sans sélecteur : DÉDUITE, et dite déduite.
    const golf = within(tuile(vue, 'Golf')).getByTitle(/Grenades lues il y a/)
    expect(golf.title).toContain('Type équipé : le seul porté')
    // Deux types sans sélecteur : le total porté, SANS vignette (on ne devine pas lequel partira), « grenade en main : inconnue » en infobulle.
    const charlie = within(tuile(vue, 'Charlie')).getByTitle(/Grenades lues il y a/)
    expect(charlie.title).toContain('Grenade en main : inconnue')
    expect(charlie.textContent).toBe('2')
    expect(charlie.querySelector('[role="img"]')).toBeNull()
    expect(vue.queryByText(/Grenade en main/)).toBeNull()
  })

  it('score personnel dans le `title` du triplet (playerScoreLiveFmt), aucune cellule de score', () => {
    const { vue } = renderBTB(12)
    const alpha = within(tuile(vue, 'Alpha')).getByTitle(/FDA 2,33/)
    expect(alpha.title).toBe("Frags / morts / assistances à l'instant lu — FDA 2,33 · Score personnel à l'instant lu : 350")
    expect(vue.queryByText('350')).toBeNull()
    expect(vue.queryByTitle("Score personnel à l'instant lu")).toBeNull()
    // Non publié : le triplet des totaux, sans score — la base ne le porte pas à cet endroit.
    expect(within(tuile(vue, 'Hotel')).getByTitle('Frags / morts / assistances du match').title).not.toContain('Score')
  })

  it('garde du score refusée (somme des points différente de la feuille) : aucune ligne de score dans l’infobulle, ni zéro ni tiret', () => {
    const feuille = tableauBTB(12).map((r) => (r.xuid === 'Alpha' ? { ...r, score: 999 } : r))
    const vue = render(<ReplayRowFromBoard allegiance={NO_ALLEGIANCE} doc={documentBTB(12)} scoreboard={feuille} frame={FRAME} locale="fr" />)
    const alpha = within(tuile(vue, 'Alpha')).getByTitle(/FDA 2,33/)
    expect(alpha.title).toBe("Frags / morts / assistances à l'instant lu — FDA 2,33")
  })

  it('marques de D5 dans les `title`, avec leurs âges : « Mort » (deux âges), « dégainée ? », « plein » ; les charges lues à côté de l’icône', () => {
    const { vue } = renderBTB(12)
    // Lecture vide corroborée : le libellé, l'âge de la lecture VIDE, celui de l'équipement.
    const oscar = rangeeArmes(tuile(vue, 'Oscar')).title
    expect(oscar).toMatch(
      /Mort — Lecture vide, et le fil des éliminations donne le joueur pour mort — lue il y a 0\.8 s · l.équipement affiché est la dernière lecture pleine, lue il y a 1\.7 s/,
    )
    expect(vue.queryByText('Mort')).toBeNull()
    // Sélecteur non lu sur une lecture pleine : la lacune est dite.
    expect(rangeeArmes(tuile(vue, 'Papa')).title).toContain('dégainée ?')
    expect(vue.queryByText('dégainée ?')).toBeNull()
    // Charges lues (Alpha) et « plein » (Delta) : dans l'infobulle de la capacité.
    const grappinAlpha = within(tuile(vue, 'Alpha')).getByRole('img', { name: 'Grappin' }).parentElement as HTMLElement
    expect(grappinAlpha.title).toContain("Capacité d'armure équipée — Grappin")
    expect(grappinAlpha.title).toContain('Charges restantes : 2 · Charges lues il y a 1.2 s')
    expect(within(tuile(vue, 'Alpha')).queryByText('×2')).toBeNull()
    const grappinDelta = within(tuile(vue, 'Delta')).getByRole('img', { name: 'Grappin' }).parentElement as HTMLElement
    expect(grappinDelta.title).toContain('Charges pleines')
    expect(grappinDelta.textContent).toBe('')
    expect(within(tuile(vue, 'Delta')).queryByText('plein')).toBeNull()
  })

  it('`fx.title` reste atteignable sur la ligne du nom, même quand chaque cellule porte sa propre infobulle', () => {
    const { vue } = renderBTB(12)
    const charlie = tuile(vue, 'Charlie')
    expect(charlie.title).toContain('écran occultant')
    // Les cellules masquent la tuile là où elles sont…
    expect(rangeeArmes(charlie).closest('[title]')).toBe(rangeeArmes(charlie))
    expect(within(charlie).getByTitle(/Grenades lues/).closest('[title]')).not.toBe(charlie)
    // … et la ligne du nom, elle, remonte à la tuile.
    expect((vue.getByText('Charlie').parentElement as HTMLElement).closest('[title]')).toBe(charlie)
  })

  it('estompage par CELLULE (opacité sur la cellule, jamais sur le bloc) ; âge négatif dit « dans X s »', () => {
    const { vue } = renderBTB(12)
    const quebec = tuile(vue, 'Quebec')
    // Première lecture à l'image 150, lue à l'image 100 : 50 images à venir.
    expect(rangeeArmes(quebec).title).toContain('Armes de la première image-clé de cette vie, lue dans 0.8 s')
    const grenade = within(quebec).getByTitle(/Grenades lues dans 0\.8 s/)
    expect(Number(grenade.style.opacity)).toBeLessThan(1)
    expect((grenade.parentElement as HTMLElement).className).toBe('rc-kit')
    expect((grenade.parentElement as HTMLElement).style.opacity).toBe('')
    // La cellule d'arme s'estompe sur SA lecture ; la cellule de capacité sur la sienne.
    expect(Number(rangeeArmes(quebec).style.opacity)).toBeLessThan(1)
    const grappin = within(tuile(vue, 'Alpha')).getByRole('img', { name: 'Grappin' }).parentElement as HTMLElement
    expect(grappin.style.opacity).not.toBe('')
  })

  it('EN : les mêmes reports portent les libellés anglais', () => {
    const { vue } = renderBTB(12, 'en')
    const alpha = tuile(vue, 'Alpha')
    expect(rangeeArmes(alpha).title).toContain('Stowed weapon: Pistol')
    expect(rangeeArmes(alpha).title).toContain('Ammo: 10 / 20')
    expect(within(alpha).getByTitle(/KDA 2\.33/).title).toContain('Personal score at the moment being played: 350')
    expect(rangeeArmes(tuile(vue, 'Hotel')).title).toContain('Ammo full')
    expect(rangeeArmes(tuile(vue, 'Juliett')).title).toContain('Charge left: 75 %')
  })
})
