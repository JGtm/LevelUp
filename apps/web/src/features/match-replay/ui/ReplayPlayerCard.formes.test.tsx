/**
 * Tests — la fiche de joueur (`ReplayPlayerCard`) dans ses TROIS formes : la ligne du Standard, la tuile du Cinéma, la mini des
 * grandes équipes.
 *
 * Ce qu'ils protègent : UNE seule fiche, un seul langage — le même squelette (nom, barres, colonne des actions) aux cotes de
 * sa forme ; la mini n'a pas de cellules d'équipement, et ses compteurs seulement quand la colonne les pose ; la mort écrit son retour à la place des barres, sous sa
 * forme courte hors de la ligne ; le joueur suivi se lit à son nom souligné ; aucune pilule ni étiquette d'état ; la place
 * en attente a la même boîte ; Suivre et Masquer ont une place réservée, dans la rangée comme dans la colonne.
 */
import { useMemo } from 'react'
import type { ComponentProps } from 'react'
import { describe, expect, it, vi } from 'vitest'
import { cleanup, fireEvent, render, screen, within } from '@testing-library/react'

import type { MatchScoreboardRow } from '@/lib/api/types'
import { filmAllegianceOf, NO_ALLEGIANCE } from '@/lib/replay/filmAllegiance'
import { buildPlayers } from '@/lib/replay/rosterLogic'

import { ReplayPlayerCard, ReplaySeatWaiting } from './ReplayPlayerCard'
import { ReplayRosterColumn } from './ReplayRosterColumn'
import { ReplayTeamsRow } from './ReplayTeamsRow'
import { useCardScene } from '../hooks/useCardScene'
import { GABARIT_FICHE, type FicheForme } from '../model/cardGabarit'
import { readInstantScoreSeries } from '../model/playerInstantScore'
import type { PlayerTileActions } from '../model/playerTileActions'
import { REPLAY_TEXT } from '../i18n/i18n'
import { scoreboardRow } from '../test/scoreboardRow'
import { testReplayDoc } from '../test/testDoc'

const T = REPLAY_TEXT.fr

interface Vie { startFrame: number; endFrame: number; slot?: number; sh?: number; hp?: number }

/** Un document à deux joueurs : Alpha (les vies données) et Marc, un bot. */
function document2(alpha: Vie[], extra: Parameters<typeof testReplayDoc>[0] = {}) {
  return testReplayDoc({
    frameCount: 300,
    frameIntervalMs: 100,
    originMs: 0,
    roster: [
      { xuid: 'A', filmIndex: 0, seat: 0, name: 'Alpha', team: 0 },
      { xuid: '', bot: true, filmIndex: 1, seat: 1, name: 'Marc', team: 1 },
    ],
    tracks: [
      ...alpha.map((v, k) => ({
        slot: v.slot ?? 512 + k, team: 0, xuid: 'A', startFrame: v.startFrame, endFrame: v.endFrame,
        points: [{ t: v.startFrame, x: 0, y: 0, sh: v.sh, hp: v.hp }],
      })),
      { slot: 600, team: 1, xuid: '', bot: 'Marc', startFrame: 0, endFrame: 290, points: [{ t: 0, x: 1, y: 1, sh: 1, hp: 1 }] },
    ] as never,
    ...extra,
  })
}

type Props = Omit<ComponentProps<typeof ReplayPlayerCard>, 'player' | 'scene' | 'scores' | 'ally' | 'doc'> & {
  doc: ReturnType<typeof testReplayDoc>
  who?: string
  /** L'allégeance du camp, vue du joueur regardé : alliée par défaut. */
  ally?: boolean | null
}

/** La fiche d'un joueur du document, montée comme la colonne : jointure, puis scène de lecture et scores une fois. */
function Fiche({ doc, who = 'A', ally = true, ...rest }: Props) {
  const players = useMemo(() => buildPlayers(doc, []), [doc])
  const scene = useCardScene(doc, players)
  const scores = useMemo(() => readInstantScoreSeries(doc, players), [doc, players])
  const player = players.find((p) => p.xuid === who)
  if (!player) throw new Error(`joueur absent : ${who}`)
  return <ReplayPlayerCard {...rest} doc={doc} player={player} scene={scene} scores={scores} ally={ally} />
}

const FORMES: FicheForme[] = ['ligne', 'tuile', 'mini']
const PLEIN: Vie[] = [{ startFrame: 0, endFrame: 290, sh: 1, hp: 1 }]
const MORT: Vie[] = [{ startFrame: 0, endFrame: 100, sh: 1, hp: 1 }, { startFrame: 180, endFrame: 290, sh: 1, hp: 1, slot: 700 }]

function fiche(name: string) {
  return screen.getByTitle(name).closest('[data-replay-player-card]') as HTMLElement
}

describe.each(FORMES)('ReplayPlayerCard — forme %s', (forme) => {
  const g = GABARIT_FICHE[forme]
  const rendre = (doc: ReturnType<typeof testReplayDoc>, frame = 10, extra: Partial<Props> = {}) =>
    render(<Fiche doc={doc} frame={frame} locale="fr" forme={forme} onCard={vi.fn()} {...extra} />)

  it('plein : le nom, la pastille de camp, deux barres pleines, aux cotes de la forme', () => {
    rendre(document2(PLEIN))
    const f = fiche('Alpha')
    expect(f.getAttribute('data-replay-card')).toBe(forme)
    expect(f.style.getPropertyValue('--rc-h')).toBe(`${g.heightPx}px`)
    expect(f.style.getPropertyValue('--rc-minw')).toBe(`${g.minW}px`)
    expect(f.style.getPropertyValue('--rc-camp')).toBe('var(--ac-team-ally)')
    expect(within(f).getByText('Alpha')).toBeTruthy()
    expect(f.querySelector('.rc-dot')).toBeTruthy()
    expect(within(f).getByLabelText('Bouclier').style.getPropertyValue('--v')).toBe('1')
    expect(within(f).getByLabelText('Santé').style.getPropertyValue('--v')).toBe('1')
    expect(f.style.getPropertyValue('--rc-shh')).toBe(`${g.shieldPx}px`)
    expect(f.style.getPropertyValue('--rc-hph')).toBe(`${g.healthPx}px`)
  })

  it('jamais de bordure colorée à gauche ; les cellules et les compteurs seulement sur la ligne et la tuile', () => {
    const doc = document2(PLEIN, {
      weaponLabels: { '0xAAAA': { fr: 'Fusil', en: 'Rifle' } },
      loadouts: [{ t: 0, slot: 512, w: ['0xAAAA'] }],
      grenadeLabels: [{ en: 'Frag', fr: 'Fragmentation' }],
      inventory: [{ t: 0, slot: 512, d: 0, am: [{ mag: 1, res: 2 }], g: [2] }],
    })
    rendre(doc)
    const f = fiche('Alpha')
    expect(f.style.borderLeft).toBe('')
    expect(f.style.borderLeftColor).toBe('')
    if (forme === 'mini') {
      expect(f.querySelector('.rc-kit, .rc-kda')).toBeNull()
      expect(f.textContent).toBe('Alpha')
      cleanup()
      // La mini de la colonne porte ses compteurs, jamais ses cellules d'équipement.
      rendre(doc, 10, { compteurs: true })
      const c = fiche('Alpha')
      expect(c.classList.contains('rc--kda')).toBe(true)
      expect(c.querySelector('.rc-kda')).toBeTruthy()
      expect(c.querySelector('.rc-kit')).toBeNull()
      expect(within(c).queryByText('Fusil')).toBeNull()
    } else {
      expect(f.querySelectorAll('.rc-kit > .rc-k')).toHaveLength(5)
      expect(f.querySelector('.rc-kda')).toBeTruthy()
      expect(within(f).getByText('Fusil')).toBeTruthy()
    }
  })

  it('aucune pilule ni étiquette d’état ou d’équipement : seul le nom et ce que la forme porte est écrit', () => {
    const doc = document2(PLEIN, { equipmentEpisodes: [{ slot: 512, fam: 'overshield', t0: 0, t1: 50, endRead: true }] })
    rendre(doc, 10, { tracked: true })
    const f = fiche('Alpha')
    for (const mot of [T.equipmentActive.overshield, T.equipmentActive.camo, T.roster.viewpointOf, T.roster.cameraFollowed, T.eliminatedLabel, T.presenceLeft]) {
      expect(within(f).queryByText(mot), mot).toBeNull()
    }
    // Le nom de l'état est en infobulle de la fiche, rien de plus.
    expect(f.title).toContain(T.equipmentActive.overshield)
  })

  it('bouclier entamé : la barre raccourcie ; santé sans bouclier : barre de bouclier vide, santé raccourcie', () => {
    const entame = rendre(document2([{ startFrame: 0, endFrame: 290, sh: 0.46, hp: 1 }]))
    expect(screen.getByLabelText('Bouclier').style.getPropertyValue('--v')).toBe('0.46')
    expect(screen.getByLabelText('Santé').style.getPropertyValue('--v')).toBe('1')
    entame.unmount()
    rendre(document2([{ startFrame: 0, endFrame: 290, sh: 0, hp: 0.38 }]))
    expect(screen.getByLabelText('Bouclier').style.getPropertyValue('--v')).toBe('0')
    expect(screen.getByLabelText('Santé').style.getPropertyValue('--v')).toBe('0.38')
  })

  it('éliminé : le retour à la place des barres — « Réapparition dans » sur la ligne, « Réapp. » ailleurs —, même hauteur', () => {
    rendre(document2(MORT), 140)
    const f = fiche('Alpha')
    const texte = within(f).getByText(forme === 'ligne' ? /^Réapparition dans \d/ : /^Réapp\. \d/)
    expect(texte.parentElement?.className).toBe('rc-rsp')
    expect(within(f).queryByLabelText('Bouclier')).toBeNull()
    expect(f.className).toContain('rc--dead')
    expect(f.style.getPropertyValue('--rc-h')).toBe(`${g.heightPx}px`)
    if (forme !== 'ligne') expect(texte.getAttribute('title')).toMatch(/^Réapparition dans \d/)
  })

  it('point de vue : la pastille de camp en anneau, sans bordure de suivi ni place ajoutée devant le nom', () => {
    const vue = rendre(document2(PLEIN), 10, { tracked: true })
    const f = fiche('Alpha')
    expect(f.className).toContain('rc--pov')
    expect(f.className).not.toContain('rc--fol')
    expect(f.title).toBe(T.roster.viewpointOf)
    // Rien n'est ajouté devant le nom : la pastille de camp, puis le nom, dans tous les cas.
    const ordre = (el: HTMLElement) => [...(el.querySelector('.rc-nm') as HTMLElement).children].map((e) => e.tagName.toLowerCase() + '.' + e.className.split(' ')[0])
    expect(ordre(f)).toEqual(['span.rc-dot', 'b.'])
    vue.unmount()
    rendre(document2(PLEIN), 10)
    const autre = fiche('Alpha')
    expect(ordre(autre)).toEqual(['span.rc-dot', 'b.'])
    expect(autre.className).not.toContain('rc--pov')
  })

  it('suivi par la caméra : la bordure de suivi, sans anneau ni soulignement ; les deux à la fois : bordure et anneau', () => {
    const suivi = { followed: true, hidden: false, onToggleFollow: vi.fn(), onToggleHidden: vi.fn() }
    const vue = rendre(document2(PLEIN), 10, { actions: suivi })
    expect(fiche('Alpha').className).toContain('rc--fol')
    expect(fiche('Alpha').className).not.toContain('rc--pov')
    expect(fiche('Alpha').title).toBe(T.roster.cameraFollowed)
    expect(screen.getByRole('button', { name: /Ne plus suivre/ }).getAttribute('aria-pressed')).toBe('true')
    vue.unmount()
    rendre(document2(PLEIN), 10, { actions: suivi, tracked: true })
    const les2 = fiche('Alpha')
    expect(les2.className).toContain('rc--fol')
    expect(les2.className).toContain('rc--pov')
    expect(les2.title).toBe(`${T.roster.cameraFollowed} · ${T.roster.viewpointOf}`)
  })

  it('porteur d’objectif : son infobulle ; l’icône dans sa cellule sur la ligne et la tuile, aucun filigrane', () => {
    const doc = document2(PLEIN, { flagCarries: [{ team: 1, spans: [{ state: 'carried', xuid: 'A', t0: 0, t1: 100, x: 0, y: 0 }] }] })
    rendre(doc)
    const f = fiche('Alpha')
    expect(f.title).toContain(T.objectiveCarry.flag)
    if (forme === 'mini') expect(f.querySelector('svg')).toBeNull()
    else expect((f.querySelector('.rc-k--ob svg') as SVGElement).getAttribute('width')).toBe('10')
    expect(f.querySelector('svg[width="34"]')).toBeNull()
  })

  it('nom long : le nom entier en infobulle, tronqué par la feuille de style', () => {
    const doc = document2(PLEIN, {
      roster: [
        { xuid: 'A', filmIndex: 0, seat: 0, name: 'Sentinelle de garde Alpha', team: 0 },
        { xuid: '', bot: true, filmIndex: 1, seat: 1, name: 'Marc', team: 1 },
      ],
    })
    rendre(doc)
    expect(within(fiche('Sentinelle de garde Alpha')).getByText('Sentinelle de garde Alpha').title).toBe('Sentinelle de garde Alpha')
  })

  it('la marge à droite des boutons d’action est celle de la marge à gauche, la largeur extérieure ne change pas', () => {
    rendre(document2(PLEIN))
    const f = fiche('Alpha')
    expect(f.style.getPropertyValue('--rc-abm')).toBe(`${g.padLeft}px`)
    expect(f.style.getPropertyValue('--rc-pl')).toBe(`${g.padLeft}px`)
    expect(f.style.getPropertyValue('--rc-actw')).toBe(`${g.actionBtnPx + g.padLeft}px`)
    expect(f.style.getPropertyValue('--rc-minw')).toBe(`${g.minW}px`)
  })

  it('un clic rend la page avec la clé du joueur ; sans onCard, la fiche est inerte', () => {
    const onCard = vi.fn()
    const vue = rendre(document2(PLEIN), 10, { onCard })
    fireEvent.click(screen.getByRole('button', { name: 'Ouvrir la fiche de Alpha' }))
    expect(onCard).toHaveBeenCalledWith('A')
    vue.unmount()
    rendre(document2(PLEIN), 10, { onCard: undefined })
    expect(screen.queryAllByRole('button')).toEqual([])
  })

  it('place libre et occupant pas encore apparu : la même boîte, tiretée, sans cellules ni compteurs ni actions', () => {
    const libre = render(<ReplaySeatWaiting forme={forme} occupant={null} locale="fr" />)
    const boite = screen.getByTitle(T.seatVacantHint) as HTMLElement
    expect(boite.style.getPropertyValue('--rc-h')).toBe(`${g.heightPx}px`)
    expect(boite.style.getPropertyValue('--rc-minw')).toBe(`${g.minW}px`)
    expect(boite.className).toContain('rc--seat')
    expect(boite.className).toContain('rc--vacant')
    expect(screen.getByText(T.seatVacant)).toBeTruthy()
    expect(boite.querySelector('.rc-kit, .rc-kda, .rc-bars, button')).toBeNull()
    libre.unmount()
    const occupant = buildPlayers(document2(PLEIN), [])[0]
    render(<ReplaySeatWaiting forme={forme} occupant={occupant} locale="fr" />)
    expect(screen.getByText('Alpha')).toBeTruthy()
    expect(screen.getByText(T.seatNotSpawned)).toBeTruthy()
  })

  it('la pastille « bot » est celle du prédicat du roster ; un humain ne la porte pas', () => {
    const vue = render(<Fiche doc={document2(PLEIN)} who="bot:Marc" frame={10} locale="fr" forme={forme} onCard={vi.fn()} />)
    expect(screen.getByText(T.roster.bot).getAttribute('title')).toBe(T.roster.botHint)
    vue.unmount()
    render(<Fiche doc={document2(PLEIN)} frame={10} locale="fr" forme={forme} onCard={vi.fn()} />)
    expect(screen.queryByText(T.roster.bot)).toBeNull()
  })

  it('anglais : la forme abrégée « Resp. » hors de la ligne, le texte entier sur la ligne', () => {
    render(<Fiche doc={document2(MORT)} frame={140} locale="en" forme={forme} onCard={vi.fn()} />)
    expect(screen.getByText(forme === 'ligne' ? /^Respawn in \d/ : /^Resp\. \d/)).toBeTruthy()
  })
})

describe('ReplayPlayerCard — la couleur du camp suit le point de vue et la palette', () => {
  it.each([
    [true, 'var(--ac-team-ally)'],
    [false, 'var(--ac-team-enemy)'],
    [null, 'var(--border)'],
  ] as const)('camp %s : la pastille lit %s, jamais une couleur écrite', (ally, attendu) => {
    render(<Fiche doc={document2(PLEIN)} frame={10} locale="fr" forme="ligne" ally={ally} />)
    expect(screen.getByTitle('Alpha').closest('[data-replay-card]')?.getAttribute('style')).toContain(`--rc-camp: ${attendu}`)
  })
})

describe('ReplayPlayerCard — une seule fiche : les trois formes partagent leur squelette', () => {
  it('largeurs et hauteurs de la maquette : 274 × 47, 128 × 65, 84 × 39', () => {
    expect(FORMES.map((f) => [GABARIT_FICHE[f].minW, GABARIT_FICHE[f].heightPx])).toEqual([[274, 47], [128, 65], [84, 39]])
  })

  it('le même squelette : un nom, une zone de barres, une colonne des actions réservée, quelle que soit la forme', () => {
    for (const forme of FORMES) {
      const vue = render(<Fiche doc={document2(PLEIN)} frame={10} locale="fr" forme={forme} onCard={vi.fn()} />)
      const f = fiche('Alpha')
      expect(f.querySelector('.rc-in > .rc-nm')).toBeTruthy()
      expect(f.querySelector('.rc-in > .rc-bars')).toBeTruthy()
      expect(f.querySelector(':scope > .rc-act')).toBeTruthy()
      expect(f.style.getPropertyValue('--rc-actw')).toBe(`${GABARIT_FICHE[forme].actionsColW}px`)
      vue.unmount()
    }
  })

  it('ni la mort, ni la sélection, ni le suivi, ni le masquage ne changent les cotes posées', () => {
    const cotes = (f: HTMLElement) => [...f.style.cssText.split(';')].filter((c) => c.includes('--rc-') && !c.includes('--rc-camp')).sort()
    const base = render(<Fiche doc={document2(PLEIN)} frame={10} locale="fr" forme="tuile" onCard={vi.fn()} />)
    const reference = cotes(fiche('Alpha'))
    base.unmount()
    const mort = render(<Fiche doc={document2(MORT)} frame={140} locale="fr" forme="tuile" onCard={vi.fn()} selected tracked />)
    expect(cotes(fiche('Alpha'))).toEqual(reference)
    mort.unmount()
  })
})

/** Six places par camp : au-delà de `PLACES_PAR_CAMP_MAX_RANGEE`, les fiches sont des minis. */
const NOMS = ['Alpha', 'Bravo', 'Charlie', 'Delta', 'Echo', 'Foxtrot', 'Golf', 'Hotel', 'India', 'Juliett', 'Kilo', 'Lima']
const XUIDS = NOMS.map((_, i) => `X${i}`)
const DOC = testReplayDoc({
  frameCount: 200,
  roster: NOMS.map((name, i) => ({ xuid: XUIDS[i], filmIndex: i, seat: i, name, team: i < 6 ? 0 : 1 })),
  tracks: NOMS.map((_, i) => ({
    slot: 512 + i, team: i < 6 ? 0 : 1, xuid: XUIDS[i], startFrame: 0, endFrame: 100, points: [{ t: 0, x: i, y: i, sh: 0.4, hp: 0.7 }],
  })) as never,
})
const SCOREBOARD: MatchScoreboardRow[] = NOMS.map((n, i) => scoreboardRow(XUIDS[i], n, i < 6 ? 'a' : 'b'))

function actions(over: Partial<PlayerTileActions> = {}): PlayerTileActions {
  return {
    followedXuid: null, hidden: new Set(), onFollow: vi.fn(), onToggleHidden: vi.fn(), onShowAll: vi.fn(), ...over,
  }
}

function Rangee({ tileActions, onCard, locale }: { tileActions?: PlayerTileActions; onCard: (x: string) => void; locale: 'fr' | 'en' }) {
  const players = useMemo(() => buildPlayers(DOC, SCOREBOARD), [])
  return (
    <ReplayTeamsRow
      doc={DOC} players={players} frame={10} locale={locale} allegiance={filmAllegianceOf(DOC, SCOREBOARD, XUIDS[0])}
      tracked={null} onCard={onCard} tileActions={tileActions} score={null} grandeEquipe
    />
  )
}

function Colonne({ tileActions, onCard, locale }: { tileActions?: PlayerTileActions; onCard: (x: string) => void; locale: 'fr' | 'en' }) {
  const players = useMemo(() => buildPlayers(DOC, SCOREBOARD), [])
  return (
    <ReplayRosterColumn
      doc={DOC} players={players} frame={10} locale={locale} allegiance={NO_ALLEGIANCE}
      tracked={null} onCard={onCard} tileActions={tileActions}
    />
  )
}

describe.each([
  ['la rangée (minis empilées)', Rangee],
  ['la colonne (minis par paires)', Colonne],
] as const)('minis — %s', (_nom, Monter) => {
  function setup(tileActions?: PlayerTileActions, locale: 'fr' | 'en' = 'fr') {
    const onCard = vi.fn()
    const vue = render(<Monter tileActions={tileActions} onCard={onCard} locale={locale} />)
    return { ...vue, onCard }
  }
  const mini = (nom: string) => screen.getByRole('button', { name: `Ouvrir la fiche de ${nom}` })

  it('sans `tileActions`, aucune action de plus', () => {
    setup()
    expect(screen.queryByRole('button', { name: /Suivre/ })).toBeNull()
    expect(screen.queryByRole('button', { name: /Masquer/ })).toBeNull()
  })

  it('chaque mini porte ses deux boutons, dans sa colonne des actions (13 px, icônes de 9 px)', () => {
    setup(actions())
    for (const nom of ['Alpha', 'Lima']) {
      const colonne = mini(nom).querySelector('.rc-act') as HTMLElement
      expect(within(colonne).getByRole('button', { name: `Suivre ${nom} (caméra)` })).toBeTruthy()
      expect(within(colonne).getByRole('button', { name: `Masquer ${nom}` })).toBeTruthy()
    }
    expect(mini('Alpha').style.getPropertyValue('--rc-abs')).toBe('13px')
    expect(mini('Alpha').style.getPropertyValue('--rc-abi')).toBe('9px')
  })

  it('un clic sur un bouton agit sans ouvrir la fiche ; un clic ailleurs l’ouvre', () => {
    const tile = actions()
    const { onCard } = setup(tile)
    fireEvent.click(screen.getByRole('button', { name: 'Suivre Bravo (caméra)' }))
    fireEvent.click(screen.getByRole('button', { name: 'Masquer Bravo' }))
    expect(tile.onFollow).toHaveBeenCalledWith('X1')
    expect(tile.onToggleHidden).toHaveBeenCalledWith('X1')
    expect(onCard).not.toHaveBeenCalled()
    fireEvent.click(mini('Bravo'))
    expect(onCard).toHaveBeenCalledWith('X1')
  })

  it('états actifs : suivi « Ne plus suivre », masqué « Afficher », enfoncés ; la mini est le groupe qui commande l’apparition', () => {
    const tile = actions({ followedXuid: 'X0', hidden: new Set(['X1']) })
    setup(tile)
    const suivi = screen.getByRole('button', { name: 'Ne plus suivre Alpha (caméra)' })
    expect(suivi.getAttribute('aria-pressed')).toBe('true')
    expect(screen.getByRole('button', { name: 'Afficher Bravo' }).getAttribute('aria-pressed')).toBe('true')
    expect(screen.getByRole('button', { name: 'Masquer Charlie' }).className).toContain('group-hover:opacity-100')
    expect(mini('Alpha').className).toMatch(/(^|\s)group(\s|$)/)
    fireEvent.click(suivi)
    expect(tile.onFollow).toHaveBeenCalledWith(null)
    // Un joueur masqué s'efface (classe) ; son nom n'est qu'en infobulle.
    expect(mini('Bravo').className).toContain('rc--hid')
    expect(mini('Alpha').className).not.toContain('rc--hid')
  })

  it.each([
    ['fr', 'Suivre Alpha (caméra)', 'Caméra : suivre\nLa caméra cadre la carte sur Alpha.'],
    ['en', 'Follow Alpha (camera)', 'Camera: follow\nThe camera frames the map on Alpha.'],
  ] as const)('%s : infobulle titre puis phrase', (locale, nomSuivre, titreSuivre) => {
    setup(actions(), locale)
    expect(screen.getByRole('button', { name: nomSuivre }).getAttribute('title')).toBe(titreSuivre)
  })
})
