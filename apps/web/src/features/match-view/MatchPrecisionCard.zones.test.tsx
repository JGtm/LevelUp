/**
 * Tests de rendu — l'onglet Arsenal du match avec la silhouette (plan des zones, 4.3) : Z21 (carte compacte à droite
 * du bloc, absente si le film est incomplet ou non lu), Z23 (titre sans zones : bloc seul), Z28 (conteneur étroit :
 * carte sous le bloc, liste des zones à quatre colonnes). Le bloc et la carte sont RÉELS.
 */
import { cleanup, fireEvent, render, screen, within } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'

import { NO_ZONES_BLOCK, ZONED_BLOCK } from '@/components/precision/precisionZones.testutil'
import type { MatchScoreboardRow, PrecisionBlock } from '@/lib/api/types'
import { useAppShellStore } from '@/stores/appShellStore'

import { MatchPrecisionCard } from './MatchPrecisionCard'
import { matchPrecisionPlayerName } from './matchPrecision.logic'

afterEach(() => {
  cleanup()
  useAppShellStore.setState({ locale: 'fr' })
})

const show = (block: PrecisionBlock) => {
  useAppShellStore.setState({ locale: 'fr' })
  return render(<MatchPrecisionCard block={block} mapUI="Houseki" modeUI="Assassin" playerName="JGtm" locale="fr" />)
}
const context = () => screen.getByTestId('hit-zones-context').textContent

describe('Z21 — carte compacte à droite du bloc', () => {
  it('le bloc puis la carte compacte, dans une rangée à deux colonnes (200 à 240 px à droite)', () => {
    show(ZONED_BLOCK)
    const row = screen.getByTestId('match-precision-row')
    expect(row.children).toHaveLength(2)
    expect(within(row.children[0] as HTMLElement).getByTestId('precision-row-total')).toBeInTheDocument()
    expect(within(row.children[1] as HTMLElement).getByTestId('hit-zones-card').hasAttribute('data-compact')).toBe(true)
    expect(row.className).toContain('grid-cols-[minmax(0,1fr)_minmax(200px,240px)]')
  })

  it('le contexte nomme le joueur et l’arme ; cliquer une ligne du bloc change l’arme, sans liste « Arme »', () => {
    show(ZONED_BLOCK)
    expect(context()).toBe('JGtm · Toutes armes')
    expect(screen.queryByRole('combobox', { name: 'Arme' })).toBeNull()
    fireEvent.click(screen.getByTestId('precision-row-needler'))
    expect(context()).toBe('JGtm · Needler')
    expect(screen.getByTestId('precision-row-needler').getAttribute('aria-pressed')).toBe('true')
  })

  it('compacte : sans légende, sept zones listées', () => {
    show(ZONED_BLOCK)
    expect(screen.queryByTestId('hit-zones-legend')).toBeNull()
    expect(within(screen.getByTestId('hit-zones-list')).getAllByRole('listitem')).toHaveLength(7)
  })

  it.each(['incomplete', 'unread'])('film %s : pas de carte compacte, le bloc garde son message', (detail) => {
    show({ ...ZONED_BLOCK, detail, weapons: [], total: { ...ZONED_BLOCK.total, zones: { state: 'unknown' } } })
    expect(screen.queryByTestId('hit-zones-card')).toBeNull()
    expect(screen.queryByTestId('match-precision-row')).toBeNull()
    expect(screen.getByTestId('precision-notice')).toBeInTheDocument()
  })
})

describe('Z23 — titre sans zones', () => {
  it('pas de carte, bloc seul sans sélection, barre bleue', () => {
    show(NO_ZONES_BLOCK)
    expect(screen.queryByTestId('hit-zones-card')).toBeNull()
    expect(screen.queryByTestId('match-precision-row')).toBeNull()
    expect(document.querySelectorAll('[aria-pressed]')).toHaveLength(0)
    expect(document.querySelector('[data-segment="hit"]')).not.toBeNull()
  })
})

describe('Z28 — conteneur étroit', () => {
  it('le conteneur `page` replie la rangée sous 560 px : carte sous le bloc, liste des zones à quatre colonnes', () => {
    show(ZONED_BLOCK)
    expect(screen.getByTestId('match-precision').className).toContain('@container/page')
    const row = screen.getByTestId('match-precision-row')
    expect(row.className).toContain('grid-cols-1')
    expect(row.className).toContain('@min-[35rem]/page:grid-cols-')
    expect(screen.getByTestId('hit-zones-list').className).toContain('@max-[35rem]/page:grid-cols-4')
  })
})

describe('nom du joueur de la page', () => {
  const sb = [{ gamertag: 'Autre' }, { gamertag: 'JGtm', is_me: true }] as unknown as MatchScoreboardRow[]
  it('son gamertag du tableau des scores, sinon l’identifiant de la page', () => {
    expect(matchPrecisionPlayerName(sb, 'jgtm')).toBe('JGtm')
    expect(matchPrecisionPlayerName([], 'jgtm')).toBe('jgtm')
  })
})
