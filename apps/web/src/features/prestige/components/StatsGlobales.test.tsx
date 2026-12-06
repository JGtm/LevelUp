/**
 * Tests de StatsGlobales : les mentions « complétés » et « créés » viennent du manifeste,
 * dans la langue de l'interface (jamais de français en dur sous une interface anglaise).
 */
import { afterEach, describe, expect, it, vi } from 'vitest'
import { cleanup, render } from '@testing-library/react'

import type { Challenge } from '@/lib/prestige'
import { useAppShellStore } from '@/stores/appShellStore'

vi.mock('@/lib/i18n/fieldMappings', () => ({ useAssetLabel: (_kind: string, id: string) => id }))
vi.mock('@/lib/i18n/metricLabel', () => ({ useMetricLabel: (key: string) => key }))

import { StatsGlobales } from './StatsGlobales'

function challenge(id: string, status: string, tier: string): Challenge {
  return { id, status, tier, mode: 'auto', metric: 'kills' } as unknown as Challenge
}

const CHALLENGES = [challenge('a', 'completed', 'normal'), challenge('b', 'active', 'normal'), challenge('c', 'completed', 'heroic')]

describe('StatsGlobales', () => {
  afterEach(cleanup)

  it('en anglais, aucune mention française de complétés ni de créés', () => {
    useAppShellStore.setState({ locale: 'en' })
    const { container } = render(<StatsGlobales challenges={CHALLENGES} />)
    expect(container.textContent).not.toMatch(/créés|complétés/)
    expect(container.textContent).toContain('2 completed / 3 created')
    expect(container.textContent).toContain('/ 2 created')
  })

  it('en anglais, titre et filtres sont anglais, sans français en dur', () => {
    useAppShellStore.setState({ locale: 'en' })
    const { container } = render(<StatsGlobales challenges={CHALLENGES} />)
    expect(container.textContent).toContain('Global stats')
    expect(container.textContent).toContain('All')
    expect(container.textContent).toContain('Piloted')
    expect(container.textContent).not.toMatch(/Stats globales|Tous|Pilote\b/)
  })

  it('en français, le titre et les filtres sont en français', () => {
    useAppShellStore.setState({ locale: 'fr' })
    const { container } = render(<StatsGlobales challenges={CHALLENGES} />)
    expect(container.textContent).toContain('Stats globales')
    expect(container.textContent).toContain('Tous')
    expect(container.textContent).toContain('Pilote')
  })

  it('en anglais, le libellé de palier de repli (libellés pas encore chargés) est anglais', () => {
    useAppShellStore.setState({ locale: 'en' })
    const { container } = render(<StatsGlobales challenges={CHALLENGES} />)
    expect(container.textContent).toContain('Heroic')
    expect(container.textContent).not.toMatch(/Héroïque|Légendaire|Mythique/)
  })

  it('en français, les mentions restent celles d’avant', () => {
    useAppShellStore.setState({ locale: 'fr' })
    const { container } = render(<StatsGlobales challenges={CHALLENGES} />)
    expect(container.textContent).toContain('2 complétés / 3 créés')
    expect(container.textContent).toContain('/ 2 créés')
  })
})
