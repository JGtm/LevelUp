/**
 * SessionColumnBody.test.tsx — LES TITRES DE LA PAGE SESSION et les cartes « Frags et usages » qu'ils
 * coiffent (plan PLAN_SESSIONS_EMPRISE_2026-10-06, S4.8), et la seule chose qui doit les faire bouger :
 * la donnée.
 *
 * CE QUE CE FICHIER FIXE :
 *   1. QUATRE titres de groupe, dans l'ORDRE — « Bilan », « Match par match », « Frags et usages »,
 *      « Détail des matchs » ; sous « Frags et usages », les intertitres des sous-groupes dans l'ordre
 *      de la maquette, sans mention de couverture.
 *   2. Les cartes A à L dans l'ordre de la maquette, chacune se retirant seule sans donnée ; un
 *      sous-groupe sans carte n'a pas d'intertitre ; sans aucune carte, « Frags et usages » disparaît.
 *   3. Halo 5 (sans film) : A, B, B' et G seulement, aucun intertitre de ressources.
 *   4. IDENTITÉ compact / non compact des titres de groupe (le tiroir monte le MÊME composant).
 *   5. L'anglais.
 */
import { afterEach, describe, expect, it, vi } from 'vitest'
import { screen } from '@testing-library/react'

import { renderWithProviders } from '@/test/render-utils'
import { soloEmpriseSansFilm } from '@/features/timeseries/usages/usages.fixtures'
import type { SessionCompareEntry } from '@/lib/api/types'
import { useAppShellStore } from '@/stores/appShellStore'

import { SessionColumnBody } from './SessionColumnBody'
import { session0709, session2209, sessionSolo } from './sessionEmprise.fixtures'
import type { SessionColumnBlocks } from './sessionEmprise.logic'

// ECharts (canvas) ne peint pas dans jsdom : ce fichier lit des titres et des cadres de cartes.
vi.mock('echarts-for-react', () => ({ default: () => null }))

// Le tableau des matchs monte des liens de route ; on n'en teste rien ici.
vi.mock('@tanstack/react-router', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@tanstack/react-router')>()
  return {
    ...actual,
    useParams: () => ({ playerSlug: 'moi' }),
    useSearch: () => ({}),
    useNavigate: () => vi.fn(),
  }
})

afterEach(() => useAppShellStore.setState({ locale: 'fr' }))

const SECTIONS = ['Bilan', 'Match par match', 'Frags et usages', 'Détail des matchs'] as const

/** Les cadres des cartes A à L, par leur repère de test (B et B' : le titre de leur carte de graphe). */
const CARD_IDS: [string, string][] = [
  ['frag_donut', '[data-testid="session-frag-donut"]'],
  ['control', '[data-testid="emprise-control"]'],
  ['fil', '[data-testid="emprise-fil"]'],
  ['grid', '[data-testid="emprise-grid"]'],
  ['mine', '[data-testid="usages-mine"]'],
  ['production', '[data-testid="emprise-production"]'],
  ['yield', '[data-testid="emprise-yield"]'],
  ['lives', '[data-testid="usages-lives"]'],
  ['objective_balance', '[data-testid="objective-balance"]'],
  ['objective_empty', '[data-testid="session-objective-empty"]'],
  ['objective_sheet', '[data-testid="objective-solo-sheet"]'],
  ['objective_kills', '[data-testid="objective-kills"]'],
  ['equipment', '[data-testid="usages-equipment"]'],
]

/** Les cartes rendues, dans l'ordre du document ; B repérée par son titre. */
function cartes(container: HTMLElement): string[] {
  const sel = CARD_IDS.map(([, s]) => s).join(', ')
  const nodes = Array.from(container.querySelectorAll(`${sel}, [data-testid="chart-card"]`))
  return nodes
    .map((n) => {
      const hit = CARD_IDS.find(([, s]) => n.matches(s))
      if (hit) return hit[0]
      return n.textContent?.includes('Outils de destruction') || n.textContent?.includes('Tools of destruction') ? 'tools' : ''
    })
    .filter((k, i, all) => k !== '' && all.indexOf(k) === i)
}

function titresRendus(): string[] {
  return screen
    .getAllByRole('heading', { level: 3 })
    .map((h) => h.textContent ?? '')
    .filter((label) => (SECTIONS as readonly string[]).includes(label))
}

function intertitres(container: HTMLElement): string[] {
  return Array.from(container.querySelectorAll('[data-session-subgroup]')).map((h) => h.textContent ?? '')
}

function monter(blocks: SessionColumnBlocks, compact = false) {
  return renderWithProviders(<SessionColumnBody blocks={blocks} playerSlug="moi" compact={compact} />)
}

describe('SessionColumnBody — titres de groupe et intertitres', () => {
  it('soirée du 22/09 : quatre titres de groupe, intertitres dans l’ordre, sans mention de couverture', () => {
    const { container } = monter(session2209())
    expect(titresRendus()).toEqual([...SECTIONS])
    expect(intertitres(container)).toEqual([
      'Ressources',
      'Rendement des ressources',
      'Isolement',
      'Objectif',
    ])
  })

  it('les cartes A à L, dans l’ordre de la maquette ; l’équipement non servi n’a ni carte ni intertitre', () => {
    const { container } = monter(session2209())
    expect(cartes(container)).toEqual([
      'frag_donut',
      'tools',
      'control',
      'fil',
      'grid',
      'mine',
      'production',
      'yield',
      'lives',
      'objective_balance',
      'objective_sheet',
      'objective_kills',
    ])
    expect(screen.queryByText('Équipement')).not.toBeInTheDocument()
  })

  it('les paires A|B, C|D, G|H partagent une rangée en pleine page', () => {
    const { container } = monter(session2209())
    const pairs = Array.from(container.querySelectorAll('[data-session-pair]')).map((n) => n.getAttribute('data-session-pair'))
    expect(pairs).toEqual(['frag_donut|tools', 'control|fil', 'production|yield'])
  })
})

describe('SessionColumnBody — chaque carte se retire seule', () => {
  it('session solo sans match à objectif : ni rapport de force ni fiche, mais l’intertitre « Objectif » et son constat', () => {
    const { container } = monter(sessionSolo())
    expect(cartes(container)).not.toContain('objective_balance')
    expect(cartes(container)).not.toContain('objective_sheet')
    expect(cartes(container)).toContain('objective_empty')
    expect(intertitres(container)).toContain('Objectif')
    const bloc = container.querySelector('[data-testid="session-objective-empty"]')!
    expect(bloc).toHaveTextContent('Aucun match à objectif sur ce périmètre')
    expect(bloc.querySelector('.border-dashed')).not.toBeNull()
    // Aucune prise de ressource : ni contrôle, ni fil, ni « Contribution aux prises ».
    expect(cartes(container)).not.toContain('control')
    expect(cartes(container)).not.toContain('mine')
  })

  it('titre sans objectif (capability absente) : ni carte ni intertitre « Objectif »', () => {
    const { container } = monter({ ...sessionSolo(), formes: { available: false, unavailable_reason: 'unsupported', matches_measured: 0, matches_total: 6 } })
    expect(cartes(container)).not.toContain('objective_empty')
    expect(intertitres(container)).not.toContain('Objectif')
  })

  it('lecture de l’objectif en échec : l’intertitre « Objectif » reste et le dit', () => {
    const { container } = monter({ ...sessionSolo(), formes: { available: false, unavailable_reason: 'load_failed', matches_measured: 0, matches_total: 6 } })
    expect(cartes(container)).toContain('objective_empty')
    expect(intertitres(container)).toContain('Objectif')
    const bloc = container.querySelector('[data-testid="session-objective-empty"]')!
    expect(bloc).toHaveTextContent('Objectif indisponible pour ce périmètre')
    expect(bloc).not.toHaveTextContent('Aucun match à objectif')
  })

  it('aucun frag : la répartition des frags reste, son titre gardé, avec le constat', () => {
    const { container } = monter({ entry: { ...session2209().entry, frag_distribution: undefined, weapon_tools: undefined } as unknown as SessionCompareEntry, matches: [] })
    expect(titresRendus()).toEqual([...SECTIONS])
    const donut = container.querySelector('[data-testid="session-frag-donut"]')!
    expect(donut).toHaveTextContent('Répartition des frags')
    expect(donut).toHaveTextContent('Aucun frag sur ce périmètre')
    expect(donut.querySelector('.border-dashed')).not.toBeNull()
    // « Outils de destruction » n'a rien non plus : sa carte reste avec son titre et l'état vide de son graphe.
    expect(screen.getByText('Outils de destruction')).toBeInTheDocument()
  })

  it('aucune session : « Frags et usages » disparaît ENTIÈREMENT, titre compris', () => {
    monter({ entry: null, matches: [] })
    expect(titresRendus()).toEqual(['Bilan', 'Match par match', 'Détail des matchs'])
  })

  it('Halo 5 (sans film) : A, B, B’ et G seulement, sans intertitre de ressources', () => {
    const base = session2209()
    const { container } = monter({
      entry: { ...base.entry, weapon_accuracy: [{ weapon_name: 'BR', shots_fired: 10, shots_hit: 5, accuracy: 50 }] } as unknown as SessionCompareEntry,
      matches: base.matches,
      emprise: soloEmpriseSansFilm(),
    })
    expect(cartes(container)).toEqual(['frag_donut', 'tools', 'production'])
    expect(screen.getByText('Précision par arme')).toBeInTheDocument()
    expect(intertitres(container)).toEqual(['Rendement des ressources'])
  })
})

describe('SessionColumnBody — le tiroir monte les mêmes groupes', () => {
  it('compact et non compact : mêmes titres de groupe, même ordre', () => {
    const plein = monter(session2209())
    const titresPlein = titresRendus()
    plein.unmount()
    monter(session2209(), true)
    expect(titresRendus()).toEqual(titresPlein)
  })

  it('compact : la bande d’indicateurs garde le libellé de la pleine page', () => {
    monter(session2209(), true)
    expect(screen.getByText('Rendement / Résistance')).toBeInTheDocument()
    expect(screen.queryByText('Rend. / Résist.')).not.toBeInTheDocument()
  })

  it('compact : les cartes de « Frags et usages » écrivent les mêmes valeurs que la pleine page', () => {
    const plein = monter(session2209())
    const textes = (id: string) => screen.getByTestId(id).textContent
    const attendus = ['emprise-control', 'emprise-production', 'usages-mine', 'usages-lives'].map((id) => [id, textes(id)])
    plein.unmount()
    monter(session2209(), true)
    for (const [id, texte] of attendus) expect(textes(id as string), id as string).toBe(texte)
  })

  it('compact : mêmes valeurs, aides et légendes que la pleine page (A : le même anneau, sans gamertag)', () => {
    monter(session2209(), true)
    const donut = screen.getByTestId('session-frag-donut')
    expect(donut.querySelector('[data-testid="frag-sunburst"]')).not.toBeNull()
    expect(donut.textContent).toContain('65')
    expect(donut.textContent).not.toContain('JGtm')
    // La légende de la grille est celle de la pleine page.
    expect(screen.getByText('Plus que l’adversaire')).toBeInTheDocument()
    expect(screen.queryByText('Plus de 50 %')).not.toBeInTheDocument()
  })

  it('07/09, pleine page et compact : les actions, jamais une barre par rôle', () => {
    for (const compact of [false, true]) {
      const { unmount } = monter(session0709(), compact)
      expect(screen.queryByTestId('objective-balance-row-zones_strongholds-take')).not.toBeInTheDocument()
      expect(screen.getByTestId('objective-balance')).toBeInTheDocument()
      unmount()
    }
  })
})

describe('SessionColumnBody — anglais', () => {
  it('titres et intertitres en anglais', () => {
    useAppShellStore.setState({ locale: 'en' })
    const { container } = monter(session2209())
    expect(intertitres(container)).toEqual([
      'Resources',
      'Resource efficiency',
      'Isolation',
      'Objective',
    ])
    // L'intertitre et le titre de la carte portent le même nom (Séries temporelles).
    expect(screen.getAllByText('Isolation')).toHaveLength(2)
  })
})
