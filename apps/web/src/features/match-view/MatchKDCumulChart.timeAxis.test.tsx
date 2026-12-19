/**
 * MatchKDCumulChart — « Frags cumulés » partage l'axe du temps de l'onglet Chronologie : même grille, même
 * échelle de 0 à la fin du match que « Score dans le temps », « Écart de score » et « Supériorité numérique ».
 */
import { describe, expect, it, vi } from 'vitest'
import { render, waitFor } from '@testing-library/react'

import { MATCH_VIEW_TEXT } from './i18n'
import { MatchKDCumulChart } from './MatchKDCumulChart'

import type { MatchHighlightEvent, MatchScoreboardRow } from '@/lib/api/types'

vi.mock('@/lib/accessibility', () => ({
  resolveToken: (token: string) => `var(--ac-${token})`,
  tokenCssVar: (token: string) => `var(--ac-${token})`,
}))

vi.mock('echarts-for-react', () => ({
  default: ({ option }: { option: unknown }) => <div data-testid="echarts-stub">{JSON.stringify(option)}</div>,
}))

const t = MATCH_VIEW_TEXT.fr

const SCOREBOARD = [
  { xuid: 'me', gamertag: 'Moi', team_side: 't0', is_me: true },
  { xuid: 'ennemi', gamertag: 'Autre', team_side: 't1', is_me: false },
] as unknown as MatchScoreboardRow[]

const EVENTS = [
  { event_type: 'kill', event_time_ms: 30_000, actor_xuid: 'me' },
  { event_type: 'kill', event_time_ms: 90_000, actor_xuid: 'ennemi' },
] as unknown as MatchHighlightEvent[]

async function option(endMs?: number) {
  const view = render(
    <MatchKDCumulChart events={EVENTS} badges={[]} scoreboard={SCOREBOARD} meXUID="me" endMs={endMs} t={t} />,
  )
  await waitFor(() => expect(view.getByTestId('echarts-stub')).toBeTruthy())
  return JSON.parse(view.getByTestId('echarts-stub').textContent ?? '{}')
}

describe('MatchKDCumulChart — axe du temps partagé', () => {
  it('court de 0 à la fin du match, sur la grille commune de l’onglet', async () => {
    const opt = await option(612_000)
    expect(opt.xAxis).toMatchObject({ type: 'value', min: 0, max: 612_000, containShape: false })
    expect(opt.grid).toMatchObject({ left: 56, right: 16, containLabel: false })
  })

  it('sans film, l’axe s’arrête à la dernière donnée (au moins une minute)', async () => {
    const opt = await option(undefined)
    expect(opt.xAxis).toMatchObject({ type: 'value', min: 0, max: 90_000 })
  })
})
