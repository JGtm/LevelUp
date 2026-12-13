/**
 * Tests — le bloc « Précision » de l'onglet Arsenal du match (plan de l'affichage de la précision, 4.2) :
 * place dans « Frags et armes » juste après la carte des frags, contexte « carte · mode » (C22), film
 * incomplet et film absent (C13), Halo 5 sans tête (C20). Le bloc est RÉEL ; seules les feuilles qui lisent
 * l'artefact de rejeu ou ECharts sont mockées.
 */
import { render, screen, within } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import type { PrecisionBlock, PrecisionLine } from '@/lib/api/types'
import { useAppShellStore } from '@/stores/appShellStore'

import { MATCH_VIEW_TEXT } from './i18n'
import { STARBOARD_SCOREBOARD } from './matchEmprise.fixtures'
import { MatchViewTabArsenal } from './MatchViewTabArsenal'

vi.mock('@/lib/replay/queries', () => ({ useMatchReplay: () => ({ data: undefined }) }))
vi.mock('@/features/match-replay/MatchEquipmentUsageSection', () => ({ MatchEquipmentUsageSection: () => null }))
vi.mock('./MatchFragCard', () => ({ MatchFragCard: () => <div data-testid="frag-card" /> }))
vi.mock('./MatchKillDistanceSection', () => ({ MatchKillDistanceSection: () => <div data-testid="kill-distance" /> }))
vi.mock('./MatchPositionsHeatmap', () => ({ MatchPositionsHeatmap: () => null }))
vi.mock('./blockPredicates', async (importOriginal) => ({
  ...(await importOriginal<typeof import('./blockPredicates')>()),
  useHasKillDistanceSection: () => false,
}))

afterEach(() => useAppShellStore.setState({ locale: 'fr' }))

const known = (hits: number, heads: number, base = hits) => ({
  state: 'known',
  head_hits: heads,
  share: heads / base,
  bar_share: heads / hits,
})
const BR75: PrecisionLine = { weapon_id: 'br75', label: 'BR75', shots: 212, hits: 91, accuracy: 91 / 212, zones: { state: 'unknown' }, head: known(91, 26) }
const SIDEKICK: PrecisionLine = {
  weapon_id: 'sidekick',
  label: 'Sidekick',
  shots: 150,
  hits: 60,
  accuracy: 0.4,
  zones: { state: 'unknown' }, head: known(60, 9),
}
const MK50: PrecisionLine = { weapon_id: 'mk50', label: 'MK50', shots: 40, hits: 10, accuracy: 0.25, zones: { state: 'unknown' }, head: known(10, 1) }
const TOTAL: PrecisionLine = { label: 'Toutes armes', shots: 402, hits: 161, accuracy: 161 / 402, zones: { state: 'unknown' }, head: known(161, 36, 161) }

const READ: PrecisionBlock = {
  total: TOTAL,
  weapons: [MK50, BR75, SIDEKICK],
  zones_capable: true,
  detail: 'available',
  match_count: 1,
}

function afficher(precision: PrecisionBlock | null | undefined, locale: 'fr' | 'en' = 'fr') {
  useAppShellStore.setState({ locale })
  return render(
    <MatchViewTabArsenal
      playerSlug="jgtm"
      matchId="ab526724"
      replayAvailable={false}
      scoreboard={STARBOARD_SCOREBOARD}
      roster={[]}
      fragDistribution={null}
      weaponTools={null}
      precision={precision}
      mapUI="Houseki"
      modeUI="Assassin sur Houseki"
      killDistance={null}
      emprise={null}
      livesNearTeammate={null}
      meXUID="x-jgtm"
      friendGamertags={[]}
      matchPositions={[]}
      locale={locale}
      t={MATCH_VIEW_TEXT[locale]}
    />,
  )
}

describe('F2.1 — le bloc dans « Frags et armes »', () => {
  it('juste après la carte des frags et avant la distance des frags', () => {
    const { container } = afficher(READ)
    const ids = [...container.querySelectorAll<HTMLElement>('[data-testid]')]
      .map((n) => n.dataset.testid)
      .filter((id) => ['frag-card', 'match-precision', 'kill-distance'].includes(id!))
    expect(ids).toEqual(['frag-card', 'match-precision', 'kill-distance'])
  })

  it('film lu : « Toutes armes » puis les armes par tirs décroissants, sans commande de tri', () => {
    afficher(READ)
    const card = screen.getByTestId('match-precision')
    const rows = [...card.querySelectorAll<HTMLElement>('[data-testid^="precision-row-"]')].map((r) => r.dataset.testid)
    expect(rows).toEqual(['precision-row-total', 'precision-row-br75', 'precision-row-sidekick', 'precision-row-mk50'])
    expect(within(card).queryByLabelText('Trier par')).toBeNull()
    expect(within(card).queryByTestId('precision-notice')).toBeNull()
  })

  it('C22 : contexte « carte · mode » à droite du titre', () => {
    afficher(READ)
    expect(within(screen.getByTestId('match-precision')).getByText('Houseki · Assassin')).toBeInTheDocument()
  })

  it('un titre sans bloc : aucune carte, et la section ne s’ouvre pas pour rien', () => {
    afficher(undefined)
    expect(screen.queryByTestId('match-precision')).toBeNull()
    expect(screen.getByTestId('match-arsenal-empty')).toBeInTheDocument()
  })
})

describe('C13 — film incomplet, film absent', () => {
  const total: PrecisionLine = { ...TOTAL, head: { state: 'unknown' } }

  it('incomplet : « Toutes armes » seule, barre grise, cadre « incomplet »', () => {
    afficher({ ...READ, detail: 'incomplete', weapons: [], total })
    const card = screen.getByTestId('match-precision')
    expect(card.querySelectorAll('[data-testid^="precision-row-"]')).toHaveLength(1)
    expect(card.querySelector('[data-segment="unknown"]')).not.toBeNull()
    expect(within(card).getByTestId('precision-notice').textContent).toBe(
      'Le film de ce match est incomplet : ni détail par arme, ni part des têtes. La précision vient du compteur du jeu.',
    )
  })

  it('absent : même forme, texte « pas lu »', () => {
    afficher({ ...READ, detail: 'unread', weapons: null, total })
    expect(within(screen.getByTestId('match-precision')).getByTestId('precision-notice').textContent).toBe(
      'Le film de ce match n’est pas lu : ni détail par arme, ni part des têtes. La précision vient du compteur du jeu.',
    )
  })

  it('anglais : les deux cadres existent et diffèrent', () => {
    afficher({ ...READ, detail: 'unread', weapons: [], total }, 'en')
    expect(within(screen.getByTestId('match-precision')).getByTestId('precision-notice').textContent).toContain(
      'has not been read',
    )
  })
})

describe('C20 — Halo 5 : même bloc, sans tête', () => {
  it('pas de part des têtes, légende Touché / Manqué', () => {
    const h5 = (l: PrecisionLine): PrecisionLine => ({ ...l, zones: { state: 'unavailable' }, head: { state: 'unavailable' } })
    afficher({
      ...READ,
      zones_capable: false,
      total: h5(TOTAL),
      weapons: [h5(BR75)],
    })
    const card = screen.getByTestId('match-precision')
    expect(card.querySelector('[data-segment="head"]')).toBeNull()
    expect(within(card).queryByTestId('precision-caption-br75')).toBeNull()
    const legend = [...within(card).getByTestId('precision-legend').querySelectorAll('[data-legend-key]')].map(
      (n) => (n as HTMLElement).dataset.legendKey,
    )
    expect(legend).toEqual(['hit', 'miss'])
  })
})
