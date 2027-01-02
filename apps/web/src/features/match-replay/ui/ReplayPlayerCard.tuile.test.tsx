/**
 * ReplayPlayerCard.tuile.test.tsx — LA TUILE, celle de la rangée des équipes (`ReplayTeamsRow`, forme « fiches »), sur le roster
 * de `test/tuileBTB.tsx` : les cas (a) à (l) pour la mise en page et les effets. Les reports en infobulle sont dans
 * `ReplayPlayerCard.reports.test.tsx`.
 */
import { describe, expect, it } from 'vitest'
import { render, within } from '@testing-library/react'

import { NO_ALLEGIANCE } from '@/lib/replay/filmAllegiance'

import { cellule, FRAME, renderBTB, tuile, vie } from '../test/tuileBTB'
import { ReplayRowFromBoard } from '../test/replayRowFromBoard'
import { scoreboardRow } from '../test/scoreboardRow'
import { testReplayDoc } from '../test/testDoc'
import { formatSeconds, frameToMs } from '../../../lib/replay/replayLogic'

describe('ReplayPlayerCard — la tuile : mise en page et effets', () => {
  it('(a) même boîte, mêmes zones vivant/mort — 24 tuiles 12v12, 14 tuiles 7v7', () => {
    const { vue } = renderBTB(12)
    expect(vue.container.querySelectorAll('[data-replay-card="tuile"]')).toHaveLength(24)
    const zones = (t: HTMLElement) =>
      [...(t.querySelector('.rc-in') as HTMLElement).children].map((e) => e.className.split(' ')[0].replace('rc-rsp', 'rc-bars'))
    const vivante = tuile(vue, 'Alpha')
    const morte = tuile(vue, 'Echo')
    // Les mêmes zones dans le même ordre : nom, cellules, compteurs, et la zone des barres (ou son texte).
    expect(zones(vivante)).toEqual(zones(morte))
    expect(zones(vivante)).toEqual(['rc-nm', 'rc-kit', 'rc-kda', 'rc-bars'])
    // Les cotes sont celles de la forme, jamais celles de l'état.
    for (const nom of ['Alpha', 'Echo', 'Foxtrot', 'Charlie']) {
      expect(tuile(vue, nom).style.getPropertyValue('--rc-h'), nom).toBe('65px')
      expect(tuile(vue, nom).style.getPropertyValue('--rc-minw'), nom).toBe('128px')
    }
    // La mort ne change que ses classes d'état.
    expect(morte.className.replace(' rc--dead', '')).toBe(vivante.className.replace(/ rc--(os|camo|sens|shroud|rep|rech)/g, ''))
    vue.unmount()
    expect(renderBTB(7).vue.container.querySelectorAll('[data-replay-card="tuile"]')).toHaveLength(14)
  })

  it('(b) le nom a un `title` = nom complet ; la ligne du nom ne masque pas l’infobulle de la tuile (D6)', () => {
    const { vue } = renderBTB(12)
    const nom = vue.getByText('Longgamertagname1234')
    expect(nom.title).toBe('Longgamertagname1234')
    // Charlie est sous l'écran occultant : la tuile porte la phrase, et la ligne du nom ne la masque pas — le plus
    // proche ancêtre titré de la ligne est la tuile elle-même.
    const charlie = tuile(vue, 'Charlie')
    expect(charlie.title).toContain('écran occultant')
    const ligneCharlie = vue.getByText('Charlie').parentElement as HTMLElement
    expect(ligneCharlie.className).toBe('rc-nm')
    expect(ligneCharlie.hasAttribute('title')).toBe(false)
    expect(ligneCharlie.closest('[title]')).toBe(charlie)
  })

  it('(c) triplet présent en vie ET en mort, « ? » quand un compteur manque, aucune pastille de fond', () => {
    const { vue } = renderBTB(12)
    // Vivant, publié : le triplet est dans la fiche, sur la ligne du nom.
    const alpha = tuile(vue, 'Alpha')
    const tripletAlpha = within(alpha).getByTitle(/FDA 2,33/)
    expect(tripletAlpha.className).toBe('rc-kda')
    expect(tripletAlpha.textContent).toBe('3/2/4')
    expect(tripletAlpha.style.background).toBe('')
    // Mort : le triplet des totaux de la base reste visible.
    const echo = tuile(vue, 'Echo')
    expect(within(echo).getByTitle(/FDA 0,00/).className).toBe('rc-kda')
    // Un compteur non lu : « ? ».
    const hotel = within(tuile(vue, 'Hotel')).getByTitle('Frags / morts / assistances du match')
    expect(hotel.textContent).toBe('1/1/?')
    // Déficitaire : le FDA est dans l'infobulle, jamais en couleur de fond.
    const mike = within(tuile(vue, 'Mike')).getByTitle(/FDA/)
    expect(mike.style.background).toBe('')
    expect(mike.title).toMatch(/FDA .3,00/)
  })

  it('(d) cellules rendues VIDES quand la donnée manque — aucun `role=img`, aucune lacune écrite', () => {
    const { vue } = renderBTB(12)
    const bravo = tuile(vue, 'Bravo')
    // Une vie sans lecture de capacité ne rend RIEN dans sa cellule (règle du 2026-10-09 : aucune lacune écrite),
    // jamais la capacité d'une vie précédente du slot (correctif P0-2).
    expect(bravo.querySelectorAll('[role="img"]')).toHaveLength(0)
    // Les cinq cellules existent, vides : la grille des tuiles ne bouge pas.
    const cellules = [...bravo.querySelectorAll('.rc-k')] as HTMLElement[]
    expect(cellules).toHaveLength(5)
    for (const c of cellules) expect(c.textContent).toBe('')
    expect(within(bravo).queryByTitle(/non lue/)).toBeNull()
  })

  it('(e) grenades non lues → rien : ni compte, ni vignette, ni infobulle de stock', () => {
    const { vue } = renderBTB(12)
    const bravo = tuile(vue, 'Bravo')
    expect(within(bravo).queryByText(/×/)).toBeNull()
    expect(within(bravo).queryByTitle(/Grenades lues/)).toBeNull()
    expect(within(bravo).queryByText(/Grenade en main/)).toBeNull()
    expect(cellule(bravo, 'rc-k--gr').textContent).toBe('')
  })

  it('(f) capacité hors table → glyphe neutre de 11 px, rang dans le `title` ; la capacité connue : sa vignette de 11 px et ses charges', () => {
    const { vue } = renderBTB(12)
    const golf = tuile(vue, 'Golf')
    const glyphe = within(golf).getByRole('img', { name: 'capacité non identifiée (rang 9)' })
    expect(glyphe.title).toContain('rang 9')
    expect(glyphe.querySelector('svg')?.getAttribute('width')).toBe('11')
    const grappin = within(tuile(vue, 'Alpha')).getByRole('img', { name: 'Grappin' }) as HTMLElement
    expect(grappin.style.width).toBe('11px')
    // Le compte de charges lu est écrit à côté de l'icône, sans mot.
    expect(cellule(tuile(vue, 'Alpha'), 'rc-k--eq').textContent).toBe('2')
  })

  it('(g) aucune barre sans `sh`/`hp` dans le document ; 100 % sans mesure sur la vie ; bouclier 4 px au-dessus de la santé 3 px, sur toute la largeur', () => {
    // Un titre sans décodage film : le document ne porte ni bouclier ni santé — aucune jauge.
    const sansVitalite = testReplayDoc({
      roster: [
        { xuid: 'Alpha', filmIndex: 0, name: 'Alpha', team: 0 },
        { xuid: 'Mike', filmIndex: 1, name: 'Mike', team: 1 },
      ],
      tracks: [vie(512, 'Alpha', [{ t: 0, x: 0, y: 0 }]), vie(513, 'Mike', [{ t: 0, x: 1, y: 1 }])],
    })
    const nue = render(
      <ReplayRowFromBoard
        allegiance={NO_ALLEGIANCE}
        doc={sansVitalite}
        scoreboard={[scoreboardRow('Alpha', 'Alpha', 't0'), scoreboardRow('Mike', 'Mike', 't1')]}
        frame={FRAME}
        locale="fr"
      />,
    )
    expect(nue.queryByLabelText('Bouclier')).toBeNull()
    expect(nue.queryByLabelText('Santé')).toBeNull()
    expect(nue.container.querySelectorAll('[data-replay-card="tuile"]')).toHaveLength(2)
    nue.unmount()
    // Le document porte la vitalité mais la vie de Kilo n'a aucune mesure : barres PLEINES.
    const { vue } = renderBTB(12)
    const kilo = tuile(vue, 'Kilo')
    const bouclier = within(kilo).getByLabelText('Bouclier')
    const sante = within(kilo).getByLabelText('Santé')
    expect(bouclier.style.getPropertyValue('--v')).toBe('1')
    expect(sante.style.getPropertyValue('--v')).toBe('1')
    expect(kilo.style.getPropertyValue('--rc-shh')).toBe('4px')
    expect(kilo.style.getPropertyValue('--rc-hph')).toBe('3px')
    // Les barres sont une zone de la grille de la fiche, pleine largeur : le bouclier avant la santé.
    expect((bouclier.parentElement as HTMLElement).className).toBe('rc-bars')
    expect((bouclier.parentElement as HTMLElement).parentElement?.className).toBe('rc-in')
    expect(bouclier.compareDocumentPosition(sante) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
    // Et une mesure reste une mesure : le bouclier d'Alpha à 60 %.
    expect(within(tuile(vue, 'Alpha')).getByLabelText('Bouclier').style.getPropertyValue('--v')).toBe('0.6')
  })

  it('(h) « hors film » : le repère à la place des barres, la phrase entière en infobulle ; le retour lu garde son décompte', () => {
    const { vue, doc } = renderBTB(12)
    const foxtrot = tuile(vue, 'Foxtrot')
    const repere = within(foxtrot).getByText('Hors film')
    expect(repere.parentElement?.className).toBe('rc-rsp')
    expect(repere.title).toBe('Hors film · ne revient plus')
    expect(within(foxtrot).queryByText('ne revient plus')).toBeNull()
    expect(within(foxtrot).queryByLabelText('Bouclier')).toBeNull()
    expect(within(foxtrot).getByTitle(/FDA/)).toBeTruthy()
    // Echo revient à 180 : le décompte lu, « Réapp. N s » à la place des barres, la phrase entière en infobulle.
    const echo = tuile(vue, 'Echo')
    const delai = formatSeconds(frameToMs(180 - FRAME, doc), 'fr')
    const decompte = within(echo).getByText(`Réapp. ${delai}`)
    expect(decompte.title).toBe(`Réapparition dans ${delai}`)
    expect(within(echo).queryByText('Éliminé')).toBeNull()
    expect(vue.queryByRole('progressbar')).toBeNull()
  })

  it('(i) TROIS éclairs bleus sur l’ourlet pour l’écran occultant, TROIS croix dans la colonne des actions pour le champ de réparation', () => {
    const { vue } = renderBTB(12)
    const eclairs = [...tuile(vue, 'Charlie').querySelectorAll('.replay-zone-bolt')] as HTMLElement[]
    expect(eclairs).toHaveLength(3)
    for (const e of eclairs) expect(e.style.animationDelay.startsWith('-')).toBe(true)
    expect(tuile(vue, 'Delta').querySelectorAll('.rc-act .rc-crx i')).toHaveLength(3)
  })

  it('(j) la fiche morte ne porte ni anneau, ni zone, ni éclat — même morte sous l’écran', () => {
    const { vue } = renderBTB(12)
    const echo = tuile(vue, 'Echo')
    expect(echo.querySelector('.rc-bg, .rc-fx, .rc-ring')).toBeNull()
    expect(echo.querySelector('.rc-crx')).toBeNull()
    expect(echo.querySelector('svg')).toBeNull()
    expect(echo.className).toContain('rc--dead')
    expect(echo.className).not.toMatch(/rc--(os|camo|sens|shroud|rep)/)
    expect(echo.hasAttribute('title')).toBe(false)
  })

  it('(k) le porteur de drapeau : l’icône dans sa cellule, de 10 px, sans filigrane', () => {
    const { vue } = renderBTB(12)
    const india = tuile(vue, 'India')
    const cell = cellule(india, 'rc-k--ob')
    expect(cell.querySelector('svg')?.getAttribute('width')).toBe('10')
    expect(cell.title).toBe('Porte le drapeau')
    // Plus de filigrane de 34 px, ni sur cette fiche ni ailleurs.
    expect(vue.container.querySelector('svg[width="34"]')).toBeNull()
    // Les autres fiches ont la cellule, vide.
    expect(cellule(tuile(vue, 'Bravo'), 'rc-k--ob').textContent).toBe('')
    expect(cellule(tuile(vue, 'Bravo'), 'rc-k--ob').querySelector('svg')).toBeNull()
  })

  it('(l) les effets sont HORS du contenu : anneaux enfants de la fiche, jamais de la grille du texte ; aucune couche en `rounded-lg`', () => {
    const { vue } = renderBTB(12)
    const charlie = tuile(vue, 'Charlie')
    const contenu = charlie.querySelector('.rc-in') as HTMLElement
    for (const anneau of charlie.querySelectorAll('.rc-ring')) {
      expect(anneau.parentElement).toBe(charlie)
      expect(contenu.contains(anneau)).toBe(false)
    }
    expect(vue.container.innerHTML).not.toContain('rounded-lg')
    // Rien d'un effet n'écrit de texte : les anneaux et le fond sont vides.
    for (const e of charlie.querySelectorAll('.rc-ring, .rc-fx, .rc-bg')) expect(e.textContent).toBe('')
  })
})
