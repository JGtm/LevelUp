/**
 * Témoin de rendu d'ExplorerMatchesTable : le DOM complet du tableau sur des jeux de données figés (vide, solo,
 * escouade, liste tenue par le serveur). Sert à prouver qu'une extraction de code ne change rien à l'écran : la
 * sortie normalisée est écrite dans le dossier `TEMOIN_DIR` quand la variable est posée, puis comparée hors test.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { mkdirSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import type { ColumnDef } from '@tanstack/react-table'

vi.mock('@tanstack/react-router', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@tanstack/react-router')>()
  type LinkStubProps = {
    children?: React.ReactNode
    to: string
    params?: Record<string, string>
  } & React.AnchorHTMLAttributes<HTMLAnchorElement>
  return {
    ...actual,
    Link: ({ children, to, params, ...rest }: LinkStubProps) => {
      let href = to
      for (const [key, value] of Object.entries(params ?? {})) {
        href = href.replace(`$${key}`, value)
      }
      return (
        <a href={href} {...rest}>
          {children}
        </a>
      )
    },
  }
})

import { renderWithProviders } from '@/test/render-utils'
import type { ExplorerMatchRow } from '@/lib/api/types'

import { ExplorerMatchesTable } from './ExplorerMatchesTable'
import { makeRow, resetTitleAndWaypointPref } from './ExplorerMatchesTable.fixtures'

beforeEach(resetTitleAndWaypointPref)
afterEach(resetTitleAndWaypointPref)

/** Sérialisation stable : une balise par ligne, identifiants de React renumérotés dans l'ordre d'apparition. */
function normalize(html: string): string {
  const ids = new Map<string, string>()
  const renamed = html.replace(/«r[0-9a-z]+»|:r[0-9a-z]+:/g, (id) => {
    if (!ids.has(id)) ids.set(id, `ID${ids.size + 1}`)
    return ids.get(id) as string
  })
  return renamed.replace(/></g, '>\n<') + '\n'
}

function emit(name: string, html: string) {
  const out = normalize(html)
  const dir = process.env.TEMOIN_DIR
  if (dir) {
    mkdirSync(dir, { recursive: true })
    writeFileSync(join(dir, `${name}.html`), out)
  }
  return out
}

const soloRows: ExplorerMatchRow[] = [
  makeRow(1, {
    start_time: '2026-05-26T20:15:00Z',
    map_ui: 'Aquarius',
    mode_ui: 'Slayer',
    playlist_label: 'Quick Play',
    has_replay: true,
    personal_score: 1520,
    duration_seconds: 612,
    perf_score: 72,
    perf_tier: 2,
    delta_perf: 4,
    team_mmr: 1480.4,
    enemy_mmr: 1510.6,
    delta_mmr: -30.2,
  }),
  makeRow(2, {
    start_time: '2026-05-25T18:00:00Z',
    map_ui: 'Live Fire Extended Name',
    mode_ui: 'Capture the Flag',
    playlist_label: 'Ranked Arena Very Long',
    outcome: 'loss',
    outcome_code: 3,
    score_label: '1-3',
    kills: 4,
    deaths: 12,
    assists: 1,
    kda: -7.67,
    dominance_flag: 2,
    perf_placement_done: 6,
    perf_placement_total: 10,
  }),
  makeRow(3, {
    start_time: '2026-05-24T09:30:00Z',
    outcome: 'tie',
    outcome_code: 1,
    kills: null,
    deaths: null,
    assists: null,
    kda: null,
    score_label: '',
    is_overtime: true,
    overtime_seconds: 45,
  }),
]

function squadRows(): ExplorerMatchRow[] {
  const modes = ['Slayer', 'Oddball', 'Strongholds', 'King of the Hill']
  return Array.from({ length: 12 }, (_, i) =>
    makeRow(i + 1, {
      start_time: `2026-06-${String(10 + i).padStart(2, '0')}T21:0${i % 10}:00Z`,
      map_ui: `Carte${i}`,
      mode_ui: modes[i % modes.length],
      is_with_friends: true,
      had_bot_teammate: i === 4,
      kills: 5 + i * 2,
      deaths: 15 - i,
      assists: i % 5,
      kda: (i - 5) * 0.7,
      outcome_code: i % 3 === 0 ? 3 : 2,
      outcome: i % 3 === 0 ? 'loss' : 'win',
      dominance_flag: i % 6,
      is_overtime: i === 7,
      overtime_seconds: i === 7 ? 90 : undefined,
      personal_score: 800 + i * 150,
      duration_seconds: 480 + i * 20,
      perf_score: 40 + i * 4,
      perf_tier: (i % 5) + 1,
      delta_perf: i - 6,
      team_mmr: 1200 + i * 40,
      enemy_mmr: 1250 + i * 30,
      delta_mmr: i * 10 - 50,
      has_replay: i % 2 === 0,
      has_replay_3d: i === 2,
      ...(i === 0
        ? {
            rating_type: 'CSR',
            skill_tier_label: 'Diamant IV',
            skill_rank_image_url: '/static/ranks/test/diamond4.png',
          }
        : {}),
      ...(i === 1 ? { rating_type: 'LUSR_V2', skill_tier_label: 'Or II' } : {}),
      ...(i === 3 ? { rating_type: null, placement_done: 3, placement_total: 10 } : {}),
    }),
  )
}

const extraColumns: ColumnDef<ExplorerMatchRow>[] = [
  { id: 'extra_delta', header: 'Extra', enableSorting: false, cell: (ctx) => `x${ctx.row.original.match_id}` },
]
const leadingColumns: ColumnDef<ExplorerMatchRow>[] = [
  { id: 'pick', header: 'Pick', cell: (ctx) => `p${ctx.row.index}` },
]

describe('ExplorerMatchesTable — témoin de rendu', () => {
  it('jeu vide', () => {
    const { container } = renderWithProviders(<ExplorerMatchesTable rows={[]} playerSlug="me" sortable />)
    expect(emit('vide', container.innerHTML)).toContain('div')
  })

  it('jeu solo (mode Matchs : tri client, pied avec compteur)', () => {
    const { container } = renderWithProviders(
      <ExplorerMatchesTable rows={soloRows} playerSlug="me" sortable footerLeadingSlot={<span>CSV</span>} />,
    )
    expect(emit('solo', container.innerHTML)).toContain('table')
  })

  it('jeu escouade (bannière, page de 10, colonnes injectées, classe de ligne, déciles)', () => {
    const { container } = renderWithProviders(
      <ExplorerMatchesTable
        rows={squadRows()}
        playerSlug="me"
        sortable
        teamBanner={{ variant: 'ally', label: 'Alliés' }}
        defaultPageSize={10}
        alwaysShowPagination
        extraColumns={extraColumns}
        extraColumnsAfterId="kda"
        leadingColumns={leadingColumns}
        rowClassName={(r) => (r.match_id === 'match-2' ? 'row-picked' : undefined)}
        defaultSort={[{ id: 'kills', desc: false }]}
        columnVisibility={{ duration_seconds: false }}
        replayLink={{ label: 'Moment', search: (r) => (r.has_replay ? { t: '1:05', clock: 'match' } : undefined) }}
      />,
    )
    expect(emit('escouade', container.innerHTML)).toContain('table')
  })

  it('liste tenue par le serveur (page 2, tri serveur, colonnes triables restreintes)', () => {
    const { container } = renderWithProviders(
      <ExplorerMatchesTable
        rows={squadRows().slice(0, 5)}
        playerSlug="me"
        sortable
        server={{
          page: 2,
          pageSize: 5,
          total: 23,
          onPageChange: () => {},
          sorting: [{ id: 'start_time', desc: true }],
          onSortingChange: () => {},
          sortableColumnIds: ['start_time', 'kills'],
        }}
      />,
    )
    expect(emit('serveur', container.innerHTML)).toContain('table')
  })
})
