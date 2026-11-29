/**
 * tuileBTB.tsx — LE ROSTER DES TESTS DE LA TUILE : un 12v12 et un 7v7 montés dans la rangée des équipes, et les deux accesseurs
 * (la fiche d'un siège, une cellule d'équipement). Le document est riche à dessein : chaque siège nommé porte UN cas (mort avec
 * retour, mort hors film, écran occultant, champ de réparation, capacité hors table, compteur manquant, porteur de drapeau, vie
 * sans mesure, nom long), et les sièges de remplissage sont vivants et équipés.
 */
import { render } from '@testing-library/react'

import type { ReplayDocument, ReplayInventory } from '@/lib/api/types'
import { DEFAULT_LOCALE } from '@/lib/i18n/locale'
import { NO_ALLEGIANCE } from '@/lib/replay/filmAllegiance'

import type { ReplayLocale } from '../i18n/i18n'

import { ReplayRowFromBoard } from './replayRowFromBoard'
import { scoreboardRow } from './scoreboardRow'
import { testReplayDoc } from './testDoc'

/** L'image lue : Echo et Foxtrot sont morts (vies closes à 5), tout le reste est en vie. */
export const FRAME = 100

const CAMP_A = [
  'Alpha', 'Bravo', 'Charlie', 'Delta', 'Echo', 'Foxtrot', 'Golf', 'Hotel', 'India', 'Juliett',
  'Kilo', 'Longgamertagname1234',
] as const
const CAMP_B = [
  'Mike', 'November', 'Oscar', 'Papa', 'Quebec', 'Romeo', 'Sierra', 'Tango', 'Uniform', 'Victor',
  'Whiskey', 'Xray',
] as const

const ICONE_FUSIL = '/static/weapons-assets/halo_infinite/jeu/contour-01.png'
const ICONE_PISTOLET = '/static/weapons-assets/halo_infinite/jeu/contour-02.png'
const ICONE_FRAG = '/static/weapons-assets/halo_infinite/hud/Frag.png'
const ICONE_GRAPPIN = '/static/weapons-assets/halo_infinite/hud/Grapple.png'

type Point = NonNullable<NonNullable<ReplayDocument['tracks']>[number]['points']>[number]

/** Une vie du slot donné, sur [start, end], rattachée au joueur `xuid`. */
export function vie(slot: number, xuid: string, points: Point[], start = 0, end = 300) {
  return { slot, team: -1, xuid, startFrame: start, endFrame: end, points }
}

/** Le loadout d'un siège de remplissage : Juliett tient une ÉPÉE (arme à charge), Quebec est lu À VENIR. */
function loadoutDe(nom: string, slot: number) {
  if (nom === 'Juliett') return { t: 0, slot, w: ['0xCCCC', '0xAAAA'] }
  if (nom === 'Quebec') return { t: 150, slot, w: ['0xAAAA', '0xBBBB'] }
  return { t: 0, slot, w: ['0xAAAA', '0xBBBB'] }
}

/**
 * L'inventaire d'un siège de remplissage — un cas de report par siège (gate 3) :
 *  - Juliett : charge consommée à 25 % → « Charge restante : 75 % » ;
 *  - Hotel : emplacement de la main jamais écrit → « Munitions pleines » ;
 *  - India : armes RANGÉES (D=2) → aucune munition ;
 *  - Charlie : sélecteur NON LU, deux types de grenade → « dégainée ? » et « grenade en main : inconnue » ;
 *  - Oscar : lecture pleine, puis lecture VIDE corroborée « mort » à l'image 50 ;
 *  - Papa : sélecteur non lu, un seul type → « dégainée ? », sélection DÉDUITE ;
 *  - Quebec : première lecture À VENIR (image 150) → âges négatifs, « dans X s ».
 */
function inventaireDe(nom: string, slot: number): ReplayInventory[] {
  switch (nom) {
    case 'Juliett':
      return [{ t: 0, slot, d: 0, am: [{ gauge: 0.25 }, { mag: 7 }], g: [1, 0] }]
    case 'Hotel':
      return [{ t: 0, slot, d: 0, am: [{}, { mag: 3 }], g: [1, 0] }]
    case 'India':
      return [{ t: 0, slot, d: 2, am: [{ mag: 8 }, { mag: 2 }], g: [1, 0] }]
    case 'Charlie':
      return [{ t: 0, slot, am: [{ mag: 4 }, { mag: 1 }], g: [1, 1] }]
    case 'Oscar':
      return [{ t: 0, slot, d: 0, am: [{ mag: 8 }, { mag: 2 }], g: [1, 0] }, { t: 50, slot, empty: 'dead' }]
    case 'Papa':
      return [{ t: 0, slot, am: [{ mag: 8 }, { mag: 2 }], g: [1, 0] }]
    case 'Quebec':
      return [{ t: 150, slot, d: 0, am: [{ mag: 8 }, { mag: 2 }], g: [1, 0] }]
    default:
      return [{ t: 0, slot, d: 0, am: [{ mag: 8 }, { mag: 2 }], g: [1, 0] }]
  }
}

/** Le document de la Grande équipe : `parCamp` sièges par camp (les premiers de chaque liste). */
export function documentBTB(parCamp: 12 | 7) {
  const a = CAMP_A.slice(0, parCamp)
  const b = CAMP_B.slice(0, parCamp)
  const noms: string[] = [...a, ...b]
  // Slot d'un siège de remplissage : 600 + son index dans la liste.
  const slotDe = (nom: string) => 600 + noms.indexOf(nom)
  const remplissage = noms.filter(
    (n) => !['Alpha', 'Bravo', 'Echo', 'Foxtrot', 'Golf', 'Kilo'].includes(n),
  )
  // Une trace dont le joueur n'est ni au roster ni au tableau fabriquerait un siège de plus :
  // les sièges nommés ne sont posés que s'ils font partie de l'effectif demandé.
  const present = (nom: string) => noms.includes(nom)
  // Kilo : aucune mesure de vitalité sur SA vie (le document en porte) — plein d'apparition.
  const kilo = present('Kilo') ? [vie(523, 'Kilo', [{ t: 0, x: 0, y: 9 }])] : []
  const equipeKilo = present('Kilo') ? [523] : []
  return testReplayDoc({
    // L'ÉQUIPE DU FILM : le camp A au 0, le camp B au 1 — le découpage de la feuille (`tableauBTB`).
    roster: noms.map((nom, i) => ({ xuid: nom, filmIndex: i, name: nom, team: (CAMP_A as readonly string[]).includes(nom) ? 0 : 1 })),
    tracks: [
      // Alpha : bouclier entamé lu à l'image 80.
      vie(512, 'Alpha', [{ t: 0, x: 1, y: 1, sh: 1, hp: 1 }, { t: 80, x: 2, y: 2, sh: 0.6, hp: 1 }]),
      // Bravo : vivant, AUCUNE donnée d'équipement.
      vie(513, 'Bravo', [{ t: 0, x: 4, y: 4, sh: 1, hp: 1 }]),
      // Echo : mort à l'image 5, retour lu à 180 — sa dernière position est sous l'écran.
      vie(516, 'Echo', [{ t: 0, x: 5, y: 0, sh: 1, hp: 1 }], 0, 5),
      vie(517, 'Echo', [{ t: 180, x: 9, y: 1 }], 180, 300),
      // Foxtrot : mort à l'image 5, aucune vie suivante — hors film.
      vie(518, 'Foxtrot', [{ t: 0, x: 9, y: 9, sh: 1, hp: 1 }], 0, 5),
      // Golf : capacité de rang hors table.
      vie(519, 'Golf', [{ t: 0, x: 6, y: 6, sh: 0.5, hp: 0.5 }]),
      ...kilo,
      // Charlie sous l'écran occultant (5,0), Delta dans le champ de réparation (8,8) ; les
      // autres sièges de remplissage loin de toute pose.
      ...remplissage.map((nom) =>
        vie(slotDe(nom), nom, [
          nom === 'Charlie'
            ? { t: 0, x: 5, y: 0, sh: 0.2, hp: 0.5 }
            : nom === 'Delta'
              ? { t: 0, x: 8, y: 8, sh: 1, hp: 1 }
              : { t: 0, x: 2, y: 5, sh: 0.7, hp: 1 },
        ]),
      ),
    ],
    weaponLabels: {
      '0xAAAA': { fr: 'Fusil', en: 'Rifle', img: ICONE_FUSIL, tinted: true },
      '0xBBBB': { fr: 'Pistolet', en: 'Pistol', img: ICONE_PISTOLET, tinted: true },
      '0xCCCC': { fr: 'Épée', en: 'Sword', fx: 'melee' },
    },
    loadouts: [
      { t: 0, slot: 512, w: ['0xAAAA', '0xBBBB'] },
      { t: 0, slot: 519, w: ['0xAAAA', '0xBBBB'] },
      ...equipeKilo.map((slot) => ({ t: 0, slot, w: ['0xAAAA', '0xBBBB'] })),
      ...remplissage.map((nom) => loadoutDe(nom, slotDe(nom))),
    ],
    grenadeLabels: [
      { fr: 'Fragmentation', en: 'Frag', img: ICONE_FRAG, tinted: true },
      { fr: 'Plasma', en: 'Plasma' },
    ],
    inventory: [
      // Alpha : main lue, sélection de grenade LUE (la Fragmentation, qui a une vignette).
      { t: 0, slot: 512, d: 0, am: [{ mag: 10, res: 20 }, { mag: 5, res: 6 }], g: [1, 2], gs: 0 },
      { t: 0, slot: 519, d: 0, am: [{ mag: 8 }, { mag: 2 }], g: [1, 0] },
      ...equipeKilo.map((slot) => ({ t: 0, slot, d: 0, am: [{ mag: 8 }, { mag: 2 }], g: [1, 0] })),
      ...remplissage.flatMap((nom) => inventaireDe(nom, slotDe(nom))),
    ],
    abilityLabels: { '20': { fr: 'Grappin', en: 'Grappleshot', img: ICONE_GRAPPIN, tinted: true } },
    abilities: [
      { t: 0, slot: 512, r: 20, src: 'i48' },
      // Golf : rang hors table — glyphe neutre, rang dans l'infobulle.
      { t: 0, slot: 519, r: 9, src: 'i48' },
      // Delta : un grappin sans lecture de charges depuis le ramassage — « plein ».
      ...(present('Delta') ? [{ t: 0, slot: slotDe('Delta'), r: 20, src: 'i48' }] : []),
    ],
    // Le canal des charges a parlé pour Alpha (2 restantes à l'image 30) ; Delta n'a rien reçu.
    abilityCharges: [{ t: 30, slot: 512, family: 'grapple', charges: 2 }],
    // Le score de l'infobulle est celui de la fiche : la somme des points par action, gardée par la feuille.
    coverage: { scoreActions: { complete: true } } as never,
    scoreActions: [
      { t: 5, xuid: 'Alpha', name: 'killPersonalScore', points: 120 },
      { t: 40, xuid: 'Alpha', name: 'killPersonalScore', points: 230 },
    ],
    scoreTimeline: {
      teams: null,
      players: [
        {
          xuid: 'Alpha',
          // Le calque date le dernier point une image après l'action : l'infobulle ne le lit pas.
          score: { rounds: null, total: [{ t: 5, v: 120 }, { t: 41, v: 350 }] },
          kills: { rounds: null, total: [{ t: 5, v: 1 }, { t: 40, v: 3 }] },
          deaths: { rounds: null, total: [{ t: 20, v: 2 }] },
          assists: { rounds: null, total: [{ t: 40, v: 4 }] },
        },
      ],
    },
    equipmentPlacements: [
      { family: 'shroud_screen', id: '0x5eeb1a13', owner: 999, origin: 'deployed', t0: 10, t1: 200, x: 5, y: 0 },
      { family: 'repair_field', id: '0x32d97758', owner: 998, origin: 'deployed', t0: 0, t1: 150, x: 8, y: 8 },
    ],
    flagCarries: [{ team: 0, spans: [{ state: 'carried', xuid: 'India', t0: 60, t1: 140, x: 3, y: 7 }] }],
  })
}

export function tableauBTB(parCamp: 12 | 7) {
  const lignes = [
    ...CAMP_A.slice(0, parCamp).map((nom) =>
      // Hotel : une assistance NON LUE dans la base — le triplet dit « ? ».
      scoreboardRow(nom, nom, 't0', nom === 'Hotel' ? { assists: undefined } : nom === 'Alpha' ? { score: 350 } : {}),
    ),
    ...CAMP_B.slice(0, parCamp).map((nom) =>
      // Mike : déficitaire (0 / 3 / 0) — le palier `destructive` du fond FDA.
      scoreboardRow(nom, nom, 't1', nom === 'Mike' ? { kills: 0, deaths: 3, assists: 0 } : {}),
    ),
  ]
  return lignes
}

export function renderBTB(parCamp: 12 | 7, locale: ReplayLocale = DEFAULT_LOCALE) {
  const doc = documentBTB(parCamp)
  const vue = render(
    <ReplayRowFromBoard allegiance={NO_ALLEGIANCE} doc={doc} scoreboard={tableauBTB(parCamp)} frame={FRAME} locale={locale} />,
  )
  return { vue, doc }
}

/** La tuile d'un siège : la fiche qui porte son nom. */
export function tuile(vue: ReturnType<typeof render>, nom: string): HTMLElement {
  return vue.getByText(nom).closest('[data-replay-card]') as HTMLElement
}

/** Une cellule d'équipement de la tuile, par sa classe (`rc-k--w1`, `rc-k--gr`...). */
export function cellule(t: HTMLElement, cls: string): HTMLElement {
  return t.querySelector(`.rc-k.${cls}`) as HTMLElement
}
