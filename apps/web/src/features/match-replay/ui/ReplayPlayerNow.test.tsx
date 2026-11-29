/**
 * ReplayPlayerNow.test.tsx — LE BLOC « À L'INSTANT » DE LA FICHE DU JOUEUR, en cases nommées.
 *
 * Ce qu'ils protègent :
 *  1. un joueur VIVANT et complet : titre et instant, bouclier et santé (piste et valeur en pour-cent du plein, aux jetons
 *     des petites fiches), l'arme en main désignée et l'arme en réserve éteinte, chacune avec ses munitions, les grenades
 *     et l'équipement avec ses charges en pastilles ;
 *  2. LA FORME NE CHANGE JAMAIS : deux cases d'arme, au moins deux de grenade et une d'équipement, de hauteur fixe, que
 *     le joueur porte ou non l'objet (une case vide tient la place) ; la zone des jauges a sa hauteur fixe ;
 *  3. un joueur ÉLIMINÉ : les cases s'éteignent (estompées, en gris) mais RESTENT et montrent ce qu'il portait à sa mort ;
 *     « Réapparition dans N s » prend la place des barres ; la boîte garde ses cotes ;
 *  4. rien d'inventé : un joueur sans inventaire, sans vitalité publiée ou sans vie n'a ni case ni zéro ;
 *  5. un BOT : la même fiche, par la clé de roster synthétique ;
 *  6. LE BLOC SUIT L'IMAGE LUE : deux images, deux rendus.
 */
import { describe, expect, it } from 'vitest'
import { render, screen, within } from '@testing-library/react'

import { buildPlayers, type ReplayPlayer } from '@/lib/replay/rosterLogic'
import { vitalityPresence } from '@/lib/replay/playerState'

import { testReplayDoc } from '../test/testDoc'
import type { ReadingAges } from '../hooks/useCardScene'
import { COTES_BLOC_INSTANT as C } from '../model/cotesBlocInstant'
import { ReplayPlayerNow } from './ReplayPlayerNow'

const ICONE_FUSIL = '/static/weapons-assets/halo_infinite/jeu/contour-01.png'
const ICONE_FRAG = '/static/weapons-assets/halo_infinite/hud/Frag.png'
const ICONE_GRAPPIN = '/static/weapons-assets/halo_infinite/hud/Grapple.png'

/** Alpha vit sur [0, 100] : bouclier entamé à l'image 40, santé à 70 %. Echo meurt à 30 et revient à 130. */
function documentComplet() {
  return testReplayDoc({
    frameIntervalMs: 100,
    roster: [
      { xuid: 'A', filmIndex: 0, name: 'Alpha', team: 0 },
      { xuid: 'E', filmIndex: 1, name: 'Echo', team: 1 },
      { xuid: '', filmIndex: 2, name: 'Marc [bot]', bot: true, team: 1 },
    ],
    tracks: [
      {
        slot: 512, team: -1, xuid: 'A', startFrame: 0, endFrame: 100,
        points: [{ t: 0, x: 1, y: 1, sh: 1, hp: 1 }, { t: 40, x: 2, y: 2, sh: 0.6, hp: 0.7 }],
      },
      { slot: 513, team: -1, xuid: 'E', startFrame: 0, endFrame: 30, points: [{ t: 0, x: 3, y: 3, sh: 1, hp: 1 }] },
      { slot: 514, team: -1, xuid: 'E', startFrame: 130, endFrame: 200, points: [{ t: 130, x: 3, y: 3, sh: 1, hp: 1 }] },
      { slot: 515, team: -1, xuid: 'bot:Marc', startFrame: 0, endFrame: 100, points: [{ t: 0, x: 4, y: 4, sh: 0.5, hp: 1 }] },
    ],
    weaponLabels: {
      '0xAAAA': { fr: "Fusil d'assaut", en: 'Assault rifle', img: ICONE_FUSIL, tinted: true },
      '0xBBBB': { fr: 'SPNKr', en: 'SPNKr' },
    },
    loadouts: [
      { t: 0, slot: 512, w: ['0xAAAA', '0xBBBB'] },
      { t: 0, slot: 513, w: ['0xAAAA', '0xBBBB'] },
      { t: 0, slot: 515, w: ['0xAAAA', '0xBBBB'] },
    ],
    grenadeLabels: [
      { fr: 'Fragmentation', en: 'Frag', img: ICONE_FRAG, tinted: true },
      { fr: 'Plasma', en: 'Plasma' },
    ],
    inventory: [
      { t: 0, slot: 512, d: 0, am: [{ mag: 36, res: 198 }, { mag: 2, res: 4 }], g: [2, 0] },
      // Alpha, plus tard : la main change et le chargeur se vide.
      { t: 60, slot: 512, d: 1, am: [{ mag: 10, res: 90 }, { mag: 1, res: 3 }], g: [1, 1], gs: 1 },
      // Echo, avant sa mort : ce qu'il porte à l'image 30.
      { t: 0, slot: 513, d: 0, am: [{ mag: 20, res: 100 }, { mag: 1, res: 2 }], g: [1, 0] },
      { t: 0, slot: 515, d: 0, am: [{ mag: 8, res: 24 }, { mag: 3, res: 6 }], g: [0, 0] },
    ],
    abilityLabels: { '20': { fr: 'Grappin', en: 'Grappleshot', img: ICONE_GRAPPIN, tinted: true } },
    abilities: [{ t: 0, slot: 512, r: 20, src: 'i48' }],
    abilityCharges: [{ t: 30, slot: 512, family: 'grapple', charges: 1 }],
  })
}

const AGES = (doc: ReturnType<typeof documentComplet>): ReadingAges => ({
  presence: vitalityPresence(doc),
  vitalityFade: 60,
  readingFull: 200,
})

function joueur(doc: ReturnType<typeof documentComplet>, xuid: string): ReplayPlayer {
  const p = buildPlayers(doc, []).find((x) => x.xuid === xuid)
  if (!p) throw new Error(`joueur ${xuid} absent du document de test`)
  return p
}

function monter(xuid: string, frame: number, locale: 'fr' | 'en' = 'fr', doc = documentComplet()) {
  return render(
    <ReplayPlayerNow player={joueur(doc, xuid)} players={buildPlayers(doc, [])} doc={doc} frame={frame} clock="3:51" ages={AGES(doc)} locale={locale} />,
  )
}

const bloc = () => screen.getByRole('region', { name: "À l'instant" })
const boite = () => bloc().querySelector('[data-replay-player-now]') as HTMLElement
const cases = (kind: string) => [...bloc().querySelectorAll<HTMLElement>(`[data-now-case="${kind}"]`)]
const pleines = (kind: string) => cases(kind).filter((c) => !c.hasAttribute('data-now-case-empty'))

describe('ReplayPlayerNow — joueur vivant et complet', () => {
  it('le titre porte l’instant lu', () => {
    monter('A', 50)
    expect(within(bloc()).getByText('3:51')).toBeTruthy()
    expect(bloc().textContent).toContain("À l'instant")
  })

  it('le bouclier puis la santé : piste et valeur en pour-cent du plein', () => {
    monter('A', 50)
    const jauges = within(bloc()).getAllByRole('meter')
    expect(jauges.map((j) => j.getAttribute('aria-label'))).toEqual(['Bouclier', 'Santé'])
    expect(jauges.map((j) => j.getAttribute('aria-valuenow'))).toEqual(['60', '70'])
    expect(jauges.map((j) => j.parentElement?.textContent)).toEqual(['Bouclier60', 'Santé70'])
  })

  it('les jauges sont les barres des fiches (`rc-bsh` au-dessus de `rc-bhp`, jetons de la feuille de la fiche) aux épaisseurs de la maquette (8 et 6)', () => {
    monter('A', 50)
    const zone = bloc().querySelector('[data-now-gauges]') as HTMLElement
    expect([...zone.querySelectorAll('.rc-bar')].map((b) => b.className)).toEqual(['rc-bar rc-bsh', 'rc-bar rc-bhp'])
    expect(zone.style.getPropertyValue('--rc-shh')).toBe(`${C.jauges.boucliersPx}px`)
    expect(zone.style.getPropertyValue('--rc-hph')).toBe(`${C.jauges.santePx}px`)
    expect([C.jauges.boucliersPx, C.jauges.santePx, C.jauges.zonePx]).toEqual([8, 6, 34])
    // Chaque barre porte la trace des dégâts, la valeur lue (en fraction du plein) et sa couche d'écoulement.
    expect([...zone.querySelectorAll<HTMLElement>('.rc-bar')].map((b) => b.style.getPropertyValue('--v'))).toEqual(['0.6', '0.7'])
    expect(zone.querySelectorAll('.rc-bar .gh')).toHaveLength(2)
  })

  it('l’arme en main est désignée et nommée avec ses munitions, la réserve suit avec son compte', () => {
    monter('A', 10)
    const [main, reserve] = pleines('weapon')
    expect(main.getAttribute('data-now-place')).toBe('hand')
    expect(reserve.getAttribute('data-now-place')).toBe('stowed')
    expect(main.textContent).toContain("Fusil d'assaut")
    expect(main.textContent).toContain('36/198')
    expect(main.textContent).toContain('en main')
    expect(reserve.textContent).toContain('SPNKr')
    expect(reserve.textContent).toContain('2/4')
    expect(reserve.textContent).toContain('en réserve')
  })

  it('l’arme en main a le fond et le contour du premier plan ; l’arme en réserve s’éteint', () => {
    monter('A', 10)
    const [main, reserve] = pleines('weapon')
    expect(main.style.background).toContain(`${C.cases.designeeFondPct}%`)
    expect(main.style.borderColor).toContain(`${C.cases.designeeContourPct}%`)
    expect(reserve.style.background).not.toContain(`${C.cases.designeeFondPct}%`)
    const nomReserve = within(reserve).getByText('SPNKr')
    expect(Number(nomReserve.style.opacity)).toBeLessThanOrEqual(C.cases.reserveOpacite)
  })

  it('les cases ont leur hauteur fixe : arme 66, grenade et équipement 54', () => {
    monter('A', 10)
    expect(cases('weapon').map((c) => c.style.height)).toEqual(['66px', '66px'])
    expect([...cases('grenade'), ...cases('equipment')].map((c) => c.style.height)).toEqual(['54px', '54px', '54px'])
  })

  it('les grenades portées : stock et nom ; un type désigné éteint les autres', () => {
    const { unmount } = monter('A', 10)
    const [frag] = pleines('grenade')
    expect(frag.textContent).toBe('×2Fragmentation')
    expect(frag.getAttribute('data-now-ready')).toBe('true')
    expect(within(bloc()).queryByText('Plasma')).toBeNull()
    unmount()
    monter('A', 70)
    const [frag2, plasma] = pleines('grenade')
    // Le sélecteur lu désigne le plasma : la fragmentation s'éteint.
    expect(frag2.className).toContain('text-muted-foreground')
    expect(frag2.getAttribute('data-now-ready')).toBeNull()
    expect(plasma.className).not.toContain('text-muted-foreground')
    expect(plasma.getAttribute('data-now-ready')).toBe('true')
    expect(frag2.textContent).toBe('×1Fragmentation')
  })

  it('l’équipement : son nom et ses charges restantes en pastilles', () => {
    monter('A', 50)
    const [equipement] = pleines('equipment')
    expect(within(equipement).getByText('Grappin')).toBeTruthy()
    expect(equipement.querySelectorAll('[data-now-pips] i')).toHaveLength(1)
    expect(equipement.getAttribute('title')).toContain('1 charge')
  })

  it('en anglais, les mêmes cases avec leurs libellés', () => {
    monter('A', 10, 'en')
    const region = screen.getByRole('region', { name: 'Right now' })
    expect(within(region).getByText('Shield')).toBeTruthy()
    expect(within(region).getByText('Health')).toBeTruthy()
    expect(region.textContent).toContain('Assault rifle')
    expect(region.textContent).toContain('in hand')
    expect(region.textContent).toContain('in reserve')
  })

  it('une lecture d’inventaire ancienne pâlit et dit son âge', () => {
    monter('A', 50)
    const [main] = pleines('weapon')
    expect(main.getAttribute('title')).toMatch(/Armes lues il y a 5,0 s|Armes lues il y a 5\.0 s/)
    expect(Number(within(main).getByText("Fusil d'assaut").style.opacity)).toBeLessThan(1)
  })

  it('aucune opacité n’est emboîtée : le pâlissement est posé sur les éléments, jamais sur la case', () => {
    monter('A', 50)
    const [main] = pleines('weapon')
    expect(main.style.opacity).toBe('')
  })
})

describe('ReplayPlayerNow — la forme ne change jamais', () => {
  it('un bot sans grenade ni équipement : les cases restent, vides, à leur hauteur', () => {
    monter('bot:Marc', 10)
    expect(cases('weapon')).toHaveLength(2)
    expect(cases('grenade')).toHaveLength(2)
    expect(cases('equipment')).toHaveLength(1)
    expect(pleines('grenade')).toHaveLength(0)
    expect(pleines('equipment')).toHaveLength(0)
    for (const c of [...cases('grenade'), ...cases('equipment')]) {
      expect(c.hasAttribute('data-now-case-empty')).toBe(true)
      expect(c.style.height).toBe(`${C.objet.hauteurPx}px`)
    }
  })

  it('les rangées d’armes et d’objets gardent la même grille d’une image à l’autre', () => {
    const { rerender } = monter('A', 10)
    const forme = () => [
      (bloc().querySelector('[data-now-weapons]') as HTMLElement).className,
      (bloc().querySelector('[data-now-objects]') as HTMLElement).style.gridTemplateColumns,
      (bloc().querySelector('[data-now-gauges]') as HTMLElement).style.height,
    ]
    const avant = forme()
    const doc = documentComplet()
    rerender(
      <ReplayPlayerNow player={joueur(doc, 'A')} players={buildPlayers(doc, [])} doc={doc} frame={70} clock="0:07" ages={AGES(doc)} locale="fr" />,
    )
    expect(forme()).toEqual(avant)
    expect(avant[1]).toBe('repeat(3, minmax(0, 1fr))')
  })
})

describe('ReplayPlayerNow — joueur éliminé à l’instant lu', () => {
  it('le titre, le décompte de réapparition à la place des barres ; les barres masquées', () => {
    monter('E', 50)
    expect(bloc().textContent).toContain("À l'instant")
    // Retour à l'image 130, lu à 50 : 8,0 s (pas de 100 ms).
    expect(within(bloc()).getByText('Réapparition dans 8.0 s')).toBeTruthy()
    expect(within(bloc()).queryAllByRole('meter')).toHaveLength(0)
    expect(boite().getAttribute('data-eliminated')).toBe('true')
    expect((bloc().querySelector('[data-now-gauges]') as HTMLElement).style.height).toBe(`${C.jauges.zonePx}px`)
  })

  it('les cases RESTENT, éteintes (estompées et en gris), et montrent ce qu’il portait à sa mort', () => {
    monter('E', 50)
    const armes = bloc().querySelector('[data-now-weapons]') as HTMLElement
    const objets = bloc().querySelector('[data-now-objects]') as HTMLElement
    for (const groupe of [armes, objets]) {
      expect(groupe.style.opacity).toBe(String(C.cases.eteinteOpacite))
      expect(groupe.style.filter).toBe('grayscale(1)')
    }
    const [main, reserve] = pleines('weapon')
    expect(main.textContent).toContain("Fusil d'assaut")
    expect(main.textContent).toContain('20/100')
    expect(reserve.textContent).toContain('SPNKr')
    expect(pleines('grenade')[0].textContent).toBe('×1Fragmentation')
  })

  it('les cases ont les mêmes cotes mort et vif : la boîte ne change pas de taille', () => {
    const vif = monter('E', 10)
    const cotes = () => [...cases('weapon'), ...cases('grenade'), ...cases('equipment')].map((c) => c.style.height)
    const avant = cotes()
    vif.unmount()
    monter('E', 50)
    expect(cotes()).toEqual(avant)
  })

  it('un joueur éliminé ne pâlit pas en plus : aucune opacité d’âge sur ses cases', () => {
    monter('E', 50)
    const [main] = pleines('weapon')
    expect(within(main).getByText("Fusil d'assaut").style.opacity).toBe('1')
  })

  it('la boîte porte la classe de la fiche et son état : fiche morte pour un joueur éliminé, aucune pour un joueur vivant', () => {
    monter('E', 50)
    expect(boite().className).toContain('rc')
    expect(boite().className).toContain('rc--dead')
    monter('A', 50)
    const vivante = [...document.querySelectorAll<HTMLElement>('[data-replay-player-now]')].at(-1) as HTMLElement
    expect(vivante.className).not.toContain('rc--dead')
  })

  it('la boîte retire à la classe de la fiche sa grille et sa hauteur : elle ne change pas de taille et se dimensionne seule', () => {
    monter('A', 50)
    expect(boite().style.display).toBe('flex')
    expect(boite().style.height).toBe('auto')
    expect(boite().style.minWidth).toBe('0px')
  })
})

describe('ReplayPlayerNow — rien d’inventé', () => {
  it('un document sans inventaire ni capacité : seules les jauges lues sont rendues, aucune case', () => {
    const doc = testReplayDoc({
      frameIntervalMs: 100,
      roster: [{ xuid: 'A', filmIndex: 0, name: 'Alpha', team: 0 }],
      tracks: [{ slot: 512, team: -1, xuid: 'A', startFrame: 0, endFrame: 100, points: [{ t: 0, x: 1, y: 1, sh: 0.4, hp: 1 }] }],
    })
    monter('A', 10, 'fr', doc)
    expect(within(bloc()).getAllByRole('meter')).toHaveLength(2)
    expect(cases('weapon')).toHaveLength(0)
    const texte = bloc().textContent ?? ''
    expect(texte).not.toMatch(/en main|en réserve|charge|×/)
    expect(texte).not.toMatch(/inconnu|non lu|indisponible|non mesur/i)
  })

  it('un document sans vitalité publiée : ni piste ni valeur, jamais un plein inventé', () => {
    const doc = testReplayDoc({
      frameIntervalMs: 100,
      roster: [{ xuid: 'A', filmIndex: 0, name: 'Alpha', team: 0 }],
      tracks: [{ slot: 512, team: -1, xuid: 'A', startFrame: 0, endFrame: 100, points: [{ t: 0, x: 1, y: 1 }] }],
    })
    monter('A', 10, 'fr', doc)
    expect(within(bloc()).queryAllByRole('meter')).toHaveLength(0)
    expect(bloc().textContent).toBe("À l'instant3:51")
  })

  it('un joueur sans aucune vie : le titre et la zone des jauges (« Hors film », comme sa ligne), aucune case', () => {
    const doc = documentComplet()
    const absent: ReplayPlayer = { xuid: 'Z', filmName: 'Zulu', team: 1, lives: [] }
    render(<ReplayPlayerNow player={absent} players={buildPlayers(doc, [])} doc={doc} frame={50} clock="3:51" ages={AGES(doc)} locale="fr" />)
    expect(bloc().textContent).toBe("À l'instant3:51Hors film · ne revient plus")
    expect(cases('weapon')).toHaveLength(0)
    expect(within(bloc()).queryAllByRole('meter')).toHaveLength(0)
  })

  it('une arme sans nom au catalogue garde son identifiant, jamais le nom d’une autre', () => {
    const doc = testReplayDoc({
      frameIntervalMs: 100,
      roster: [{ xuid: 'A', filmIndex: 0, name: 'Alpha', team: 0 }],
      tracks: [{ slot: 512, team: -1, xuid: 'A', startFrame: 0, endFrame: 100, points: [{ t: 0, x: 1, y: 1 }] }],
      loadouts: [{ t: 0, slot: 512, w: ['0xCCCC'] }],
    })
    monter('A', 10, 'fr', doc)
    expect(within(bloc()).getByText('0xCCCC')).toBeTruthy()
    // Le sélecteur n'est pas lu : l'arme n'est dite ni en main ni en réserve.
    expect(bloc().textContent).not.toMatch(/en main|en réserve/)
    // La seconde case d'arme reste en place, vide.
    expect(cases('weapon')).toHaveLength(2)
    expect(pleines('weapon')).toHaveLength(1)
  })
})

describe('ReplayPlayerNow — un bot', () => {
  it('la même fiche, par la clé de roster synthétique', () => {
    monter('bot:Marc', 10)
    expect(within(bloc()).getAllByRole('meter').map((j) => j.getAttribute('aria-valuenow'))).toEqual(['50', '100'])
    expect(bloc().textContent).toContain('8/24')
    expect(bloc().textContent).toContain('en main')
    // Aucun type de grenade porté (compteurs à zéro) : aucune case de grenade pleine.
    expect(bloc().textContent).not.toContain('×')
  })
})

describe('ReplayPlayerNow — le bloc suit l’image lue', () => {
  it('deux images, deux rendus : la main, le chargeur, les grenades et le bouclier changent', () => {
    const doc = documentComplet()
    const joueurA = joueur(doc, 'A')
    const players = buildPlayers(doc, [])
    const ages = AGES(doc)
    const { rerender } = render(<ReplayPlayerNow player={joueurA} players={players} doc={doc} frame={10} clock="0:01" ages={ages} locale="fr" />)
    const avant = bloc().textContent
    expect(avant).toContain('36/198')
    expect(avant).toContain('×2')
    expect(within(bloc()).getAllByRole('meter')[0].getAttribute('aria-valuenow')).toBe('100')

    rerender(<ReplayPlayerNow player={joueurA} players={players} doc={doc} frame={70} clock="0:07" ages={ages} locale="fr" />)
    const apres = bloc().textContent
    expect(apres).not.toBe(avant)
    // L'instant écrit suit celui qu'on donne.
    expect(apres).toContain('0:07')
    // La main est désormais le SPNKr (sélecteur D = 1) et son chargeur est celui de l'emplacement 1.
    expect(apres).toContain('1/3')
    expect(apres).toContain('10/90')
    expect(within(bloc()).getAllByRole('meter')[0].getAttribute('aria-valuenow')).toBe('60')
    const [main] = pleines('weapon')
    expect(main.getAttribute('data-now-place')).toBe('hand')
    expect(main.textContent).toContain('SPNKr')
  })
})
