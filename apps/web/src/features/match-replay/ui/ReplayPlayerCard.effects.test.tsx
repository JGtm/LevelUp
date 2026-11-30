/**
 * Tests — ReplayPlayerCard (la tuile de la rangée) : les EFFETS de la fiche.
 *
 * Un état d'équipement se dit par une classe d'état de la fiche (le dessin est dans `styles/replay-card.css`), jamais en
 * faisant fondre la fiche entière : camouflage (verre), surbouclier (cadre doré), les deux se composent. Les effets de
 * ZONE disent quand le joueur se tient dans le disque d'un objet posé — champ de réparation, écran occultant, capteur
 * adverse — par les MÊMES portes que le calque de la carte (`equipmentZones.ts`) ; l'éclat de TRANSLOCATION vient des
 * passages mesurés (`translocations[]`). Une fiche morte ne porte jamais un effet d'équipement ni de zone.
 *
 * AUCUN EFFET NE RECOUVRE UN TEXTE NI UNE ICÔNE : les anneaux sont des éléments hors du contenu (`.rc-ring`, `.rc-fx`),
 * le fond est sous lui (`.rc-bg`), les croix dans la colonne des actions (`.rc-act`) ; le nuage noir et les éclairs sur
 * le texte n'existent plus.
 *
 * Le montage est la rangée des équipes, qui exige deux camps : Alpha est inspecté (en (0,0)), Bravo tient le
 * camp d'en face, loin de toute pose.
 */
import { describe, expect, it } from 'vitest'
import { render } from '@testing-library/react'

import type { ReplayDocument, ReplayEquipmentPlacement } from '@/lib/api/types'
import { NO_ALLEGIANCE } from '@/lib/replay/filmAllegiance'

import { REPLAY_TEXT } from '../i18n/i18n'
import { ReplayRowFromBoard } from '../test/replayRowFromBoard'
import { scoreboardRow } from '../test/scoreboardRow'
import { testReplayDoc } from '../test/testDoc'

/** Une vie vivante sur [0,100] pour le slot 512, rattachée au joueur A, en (0,0). */
const TRACK = { slot: 512, team: -1, xuid: 'A', startFrame: 0, endFrame: 100, points: [{ t: 0, x: 0, y: 0 }] }
const TRACK_B = { slot: 513, team: -1, xuid: 'B', startFrame: 0, endFrame: 100, points: [{ t: 0, x: 90, y: 90 }] }

function renderCard(over: Partial<ReplayDocument>, frame = 10) {
  const doc = testReplayDoc({
    roster: [
      { xuid: 'A', filmIndex: 0, seat: 0, name: 'Alpha', team: 0 },
      { xuid: 'B', filmIndex: 1, seat: 1, name: 'Bravo', team: 1 },
    ],
    tracks: [TRACK, TRACK_B],
    ...over,
  })
  return render(<ReplayRowFromBoard allegiance={NO_ALLEGIANCE} doc={doc} scoreboard={[]} frame={frame} locale="fr" />)
}

const cardOf = (view: ReturnType<typeof render>, name = 'Alpha') =>
  view.getByText(name).closest('[data-replay-card]') as HTMLElement

describe('ReplayPlayerCard — état actif équipement (camouflage, surbouclier)', () => {
  it('camouflage actif : le VERRE est une classe, son contour pointillé un anneau hors du bord, JAMAIS une opacité réduite', () => {
    const view = renderCard({ equipmentEpisodes: [{ slot: 512, fam: 'camo', t0: 0, t1: 50, endRead: true }] })
    const card = cardOf(view)
    expect(card.className).toContain('rc--camo')
    expect(card.querySelector('.rc-camo-ring')).toBeTruthy()
    expect(card.style.opacity).toBe('')
  })

  it('camouflage : l’icône de l’équipement est celle du camouflage, son nom en infobulle — rien d’écrit', () => {
    const view = renderCard({ equipmentEpisodes: [{ slot: 512, fam: 'camo', t0: 0, t1: 50, endRead: true }] })
    const cellule = cardOf(view).querySelector('.rc-k--eq') as HTMLElement
    expect(cellule.className).toContain('rc-k--camo')
    expect(cellule.title).toBe(REPLAY_TEXT.fr.equipmentActive.camo)
    expect(cellule.textContent).toBe('')
  })

  it('surbouclier actif : cadre doré (classe), couche dorée sur la barre de bouclier, icône dorée à la place de l’équipement', () => {
    const view = renderCard({
      tracks: [{ ...TRACK, points: [{ t: 0, x: 0, y: 0, sh: 1, hp: 1 }] }, TRACK_B],
      equipmentEpisodes: [{ slot: 512, fam: 'overshield', t0: 0, t1: 50, endRead: true }],
    })
    const card = cardOf(view)
    expect(card.className).toContain('rc--os')
    expect(card.querySelector('.rc-bsh .ov')).toBeTruthy()
    expect(card.querySelector('.rc-bhp .ov')).toBeNull()
    const cellule = card.querySelector('.rc-k--eq') as HTMLElement
    expect(cellule.className).toContain('rc-k--on')
    expect(cellule.title).toBe('Surbouclier actif')
  })

  it('les deux effets se COMPOSENT : les deux classes, l’icône du surbouclier', () => {
    const view = renderCard({
      equipmentEpisodes: [
        { slot: 512, fam: 'camo', t0: 0, t1: 50, endRead: true },
        { slot: 512, fam: 'overshield', t0: 0, t1: 50, endRead: true },
      ],
    })
    const card = cardOf(view)
    expect(card.className).toContain('rc--camo')
    expect(card.className).toContain('rc--os')
    expect((card.querySelector('.rc-k--eq') as HTMLElement).title).toBe('Surbouclier actif')
  })

  it('hors de la fenêtre [t0,t1] mesurée : AUCUN effet — la fiche reste normale', () => {
    const view = renderCard({ equipmentEpisodes: [{ slot: 512, fam: 'camo', t0: 60, t1: 90, endRead: true }] }, 10)
    const card = cardOf(view)
    expect(card.className).not.toContain('rc--camo')
    expect(card.querySelector('.rc-bg, .rc-fx, .rc-ring')).toBeNull()
  })

  it('une fiche MORTE ne porte jamais un effet d’équipement (un épisode se ferme à la mort au plus tard)', () => {
    const view = renderCard({ equipmentEpisodes: [{ slot: 512, fam: 'camo', t0: 0, t1: 99, endRead: false }] }, 140)
    // Seul l'ÉCLAT du coup fatal (encore dans sa fenêtre à l'image 140) : aucun verre ni contour — la mort vit sur la
    // fiche, et un épisode qui n'est plus mesuré n'a pas à survivre à la vie.
    const card = cardOf(view)
    expect((card.querySelector('.rc-bg') as HTMLElement).className).toContain('replay-flash-death')
    expect(card.className).not.toContain('rc--camo')
    expect(card.querySelector('.rc-camo-ring')).toBeNull()
  })
})

describe('ReplayPlayerCard — zones d’équipement et translocation', () => {
  const field = (over: Partial<ReplayEquipmentPlacement> = {}) => ({
    family: 'repair_field',
    id: '0x32d97758',
    owner: 9,
    origin: 'deployed',
    t0: 0,
    t1: 50,
    x: 1,
    y: 0,
    ...over,
  })

  it('champ de réparation sous le joueur : cadre vert (classe), croix dans la colonne des actions, et la phrase', () => {
    const view = renderCard({ equipmentPlacements: [field()] })
    const card = cardOf(view)
    expect(card.className).toContain('rc--rep')
    expect(card.title).toContain('champ de réparation')
    const croix = card.querySelectorAll('.rc-crx i')
    expect(croix).toHaveLength(3)
    // Les croix montent dans la colonne des actions, jamais sur le contenu.
    expect(card.querySelector('.rc-act .rc-crx')).toBeTruthy()
    expect(card.querySelector('.rc-in .rc-crx')).toBeNull()
  })

  it('objet LÂCHÉ : aucune zone — la porte est celle du calque, un lâcher n’agit pas', () => {
    const view = renderCard({ equipmentPlacements: [field({ origin: 'dropped' })] })
    const card = cardOf(view)
    expect(card.className).not.toContain('rc--rep')
    expect(card.querySelector('.rc-crx')).toBeNull()
  })

  it('écran occultant : voile et cadre sombre (classe), TROIS éclairs bleus sur l’ourlet, plus de nuage sur le texte', () => {
    const view = renderCard({ equipmentPlacements: [field({ family: 'shroud_screen', id: '0x5eeb1a13', x: 4 })] })
    const card = cardOf(view)
    expect(card.className).toContain('rc--shroud')
    expect(card.title).toContain('écran occultant')
    const eclairs = [...card.querySelectorAll('.replay-zone-bolt')] as HTMLElement[]
    expect(eclairs).toHaveLength(3)
    // Hors du contenu, et à délai négatif : ils reprennent à leur avancement réel.
    for (const e of eclairs) {
      expect(e.className).toContain('rc-ring')
      expect(e.style.animationDelay.startsWith('-')).toBe(true)
    }
    expect(card.querySelector('.replay-zone-cloud')).toBeNull()
  })

  it('capteur ADVERSE : le contour « détecté » pulse dans l’ourlet ; même camp : rien', () => {
    const deuxCamps = (side: string) => {
      const doc = testReplayDoc({
        roster: [
          { xuid: 'A', filmIndex: 0, name: 'Alpha', team: 0 },
          { xuid: 'B', filmIndex: 1, name: 'Bravo', team: side === 't1' ? 1 : 0 },
          { xuid: 'C', filmIndex: 2, name: 'Charlie', team: 1 },
        ],
        tracks: [
          TRACK,
          { ...TRACK, slot: 513, xuid: 'B', points: [{ t: 0, x: 9, y: 9 }] },
          { ...TRACK, slot: 514, xuid: 'C', points: [{ t: 0, x: 90, y: 90 }] },
        ],
        equipmentPlacements: [field({ family: 'sensor', id: '0x72b63d69', owner: 513, x: 0, y: 0 })],
      })
      const board = [
        scoreboardRow('A', 'Alpha', 't0'),
        scoreboardRow('B', 'Bravo', side),
        scoreboardRow('C', 'Charlie', 't1'),
      ]
      return render(<ReplayRowFromBoard allegiance={NO_ALLEGIANCE} doc={doc} scoreboard={board} frame={10} locale="fr" />)
    }
    const adverse = deuxCamps('t1')
    const card = cardOf(adverse)
    expect(card.querySelector('.rc-ring.replay-zone-sensor')).toBeTruthy()
    expect(card.className).toContain('rc--sens')
    expect(card.title).toContain('capteur de menaces adverse')
    // Bravo est HORS de portée (12,7 m > 4,25 m) : sa fiche ne porte rien.
    expect(cardOf(adverse, 'Bravo').querySelector('.replay-zone-sensor')).toBeNull()
    adverse.unmount()
    expect(cardOf(deuxCamps('t0')).querySelector('.replay-zone-sensor')).toBeNull()
  })

  it('translocation : l’ANNEAU de l’ourlet à l’instant de l’ÉVÉNEMENT, à délai négatif', () => {
    // L'ÉCLAT VIENT DE `translocations[]` : l'événement 117 du film date l'usage lui-même. La piste ne porte
    // aucune discontinuité ici — c'est le point : le saut de 3,24 m mesuré sur le corpus n'en produirait aucune
    // de lisible non plus.
    const view = renderCard({ translocations: [{ slot: 512, t: 21 }] }, 22)
    const card = cardOf(view)
    const anneau = card.querySelector('.rc-ring.replay-flash-translocation') as HTMLElement
    expect(anneau).toBeTruthy()
    expect(anneau.style.animationDelay.startsWith('-')).toBe(true)
    expect(card.title).toContain('translocateur')
  })

  it('une fiche MORTE ne porte ni zone ni croix — même posée en plein champ', () => {
    const view = renderCard({ equipmentPlacements: [field({ x: 0 })] }, 140)
    const card = cardOf(view)
    // Seul l'éclat du coup fatal — jamais un cadre de zone — et aucun contour : ni croix, ni éclair, ni capteur.
    expect(card.className).not.toContain('rc--rep')
    expect(card.querySelector('.rc-crx')).toBeNull()
    expect(card.querySelector('.replay-zone-bolt, .replay-zone-sensor')).toBeNull()
  })
})

describe('ReplayPlayerCard — le coup fatal, la réapparition, les coups reçus', () => {
  it('coup fatal : l’éclat de fond ET un anneau hors du bord, au même délai négatif', () => {
    const view = renderCard({}, 105)
    const card = cardOf(view)
    const fond = card.querySelector('.rc-bg') as HTMLElement
    const anneau = card.querySelector('.rc-fx-death') as HTMLElement
    expect(fond.className).toContain('replay-flash-death')
    expect(anneau).toBeTruthy()
    expect(anneau.style.animationDelay).toBe(fond.style.animationDelay)
  })

  it('un coup reçu : un anneau rouge de 0,45 s, daté de la mesure ; une fiche calme n’en porte pas', () => {
    const touche = renderCard({ tracks: [{ ...TRACK, points: [{ t: 0, x: 0, y: 0, sh: 1, hp: 1 }, { t: 8, x: 0, y: 0, sh: 0.5, hp: 1 }] }, TRACK_B] }, 10)
    const anneau = cardOf(touche).querySelector('.rc-fx-hit') as HTMLElement
    expect(anneau).toBeTruthy()
    expect(anneau.style.animationDelay.startsWith('-')).toBe(true)
    touche.unmount()
    expect(cardOf(renderCard({}, 10)).querySelector('.rc-fx-hit')).toBeNull()
  })
})
