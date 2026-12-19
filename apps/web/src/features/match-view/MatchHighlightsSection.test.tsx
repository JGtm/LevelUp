/**
 * MatchHighlightsSection — la section « Temps forts » de l'onglet Général : repliée par défaut, un titre qui porte
 * le nombre de moments, un tableau allégé une fois dépliée, un bloc pointillé quand le match n'en a aucun, RIEN quand
 * le titre n'en a pas. Le lien de chaque ligne ouvre le rejeu au début du moment, avec son joueur suivi.
 */
import { fireEvent, screen, waitFor, within } from '@testing-library/react'
import { http, HttpResponse } from 'msw'
import { beforeEach, describe, expect, it, vi } from 'vitest'

vi.mock('@/lib/highlights/useInstantLabels', async () => (await import('@/test/instantLabelsMock')).instantLabelsMock)

vi.mock('@tanstack/react-router', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@tanstack/react-router')>()
  type LinkStubProps = {
    children?: React.ReactNode
    to: string
    params?: Record<string, string>
    search?: Record<string, string>
  } & React.AnchorHTMLAttributes<HTMLAnchorElement>
  return {
    ...actual,
    Link: ({ children, to, params, search, ...rest }: LinkStubProps) => {
      let href = to
      for (const [key, value] of Object.entries(params ?? {})) href = href.replace(`$${key}`, value)
      if (search) href += `?${new URLSearchParams(search).toString()}`
      return (
        <a href={href} {...rest}>
          {children}
        </a>
      )
    },
  }
})

import { API_BASE_URL } from '@/lib/api/client'
import type { HighlightMoment } from '@/lib/api/types'
import { useAppShellStore } from '@/stores/appShellStore'
import { renderWithProviders } from '@/test/render-utils'
import { server } from '@/test/setup'

import { MatchHighlightsSection } from './MatchHighlightsSection'

const INSTANT_EN = ['Score', 'Margin', 'Dominance', 'Alive', 'Time left', 'K', 'D', 'A', 'KDA', 'Streak'].map((n) => `${n} at the time`)

const URL_HIGHLIGHTS = `${API_BASE_URL}/players/jgtm/matches/m1/highlights`

function moment(over: Partial<HighlightMoment>): HighlightMoment {
  return {
    id: 'a',
    rank: 1,
    kind: 'series',
    kind_label: 'Série',
    score: 3,
    xuid: '2533274800000001',
    gamertag: 'Alice',
    start_replay_ms: 40_000,
    end_replay_ms: 48_000,
    start_match_ms: 32_000,
    ...over,
  }
}

const MOMENTS = [
  moment({ id: 'tard', kind_label: 'Précision', gamertag: 'Bob', xuid: '2533274800000002', start_replay_ms: 130_000, start_match_ms: 122_000, end_replay_ms: 142_000 }),
  moment({ id: 'tot' }),
]

function serve(moments: HighlightMoment[] | null, status = 200, code = 'highlights_not_available') {
  server.use(
    http.get(URL_HIGHLIGHTS, () =>
      moments
        ? HttpResponse.json({ match_id: 'm1', clock_known: true, moments })
        : HttpResponse.json({ code, message: 'x' }, { status }),
    ),
  )
}

function poserTitre(capabilities: string[], locale: 'fr' | 'en' = 'fr') {
  useAppShellStore.setState({
    currentTitleSlug: 'halo_infinite',
    locale,
    availableTitles: [{ slug: 'halo_infinite', capabilities }] as never,
  })
}

function monter(over: { replayAvailable?: boolean; replay3d?: boolean; locale?: 'fr' | 'en' } = {}) {
  return renderWithProviders(
    <MatchHighlightsSection
      playerSlug="jgtm"
      matchId="m1"
      replayAvailable={over.replayAvailable ?? true}
      replay3d={over.replay3d ?? false}
      locale={over.locale ?? 'fr'}
    />,
  )
}

beforeEach(() => poserTitre(['highlights', 'replay']))

describe('MatchHighlightsSection — repliée par défaut', () => {
  it('le titre porte le nombre de moments, la section est repliée et aucun tableau n’est monté', async () => {
    serve(MOMENTS)
    monter()
    const bouton = await screen.findByRole('button', { name: 'Temps forts · 2' })
    expect(bouton).toHaveAttribute('aria-expanded', 'false')
    expect(screen.queryByRole('table')).not.toBeInTheDocument()
  })

  it('repliée, la carte est réduite à son bandeau : pas de filet sous le titre', async () => {
    serve(MOMENTS)
    monter()
    const bouton = await screen.findByRole('button', { name: 'Temps forts · 2' })
    expect(bouton.closest('h3')?.className).not.toContain('border-b')
  })

  it('un clic déplie, un second replie', async () => {
    serve(MOMENTS)
    monter()
    const bouton = await screen.findByRole('button', { name: 'Temps forts · 2' })
    fireEvent.click(bouton)
    expect(bouton).toHaveAttribute('aria-expanded', 'true')
    expect(screen.getByRole('table', { name: 'Temps forts du match' })).toBeInTheDocument()
    expect(bouton.closest('h3')?.className).toContain('border-b')
    fireEvent.click(bouton)
    expect(screen.queryByRole('table')).not.toBeInTheDocument()
  })
})

describe('MatchHighlightsSection — le tableau déplié', () => {
  async function deplier() {
    serve(MOMENTS)
    monter()
    fireEvent.click(await screen.findByRole('button', { name: 'Temps forts · 2' }))
    return screen.getByRole('table', { name: 'Temps forts du match' })
  }

  it('les colonnes d’un seul match : Rejeu, Moment, Type, Joueur, Clip — ni case, ni état, ni bouton de génération', async () => {
    const table = await deplier()
    const entetes = within(table).getAllByRole('columnheader').map((h) => h.textContent?.replace(/[▲▼]/g, '').trim())
    expect(entetes.slice(0, 5)).toEqual(['Rejeu', 'Moment', 'Type', 'Joueur', 'Clip'])
    expect(entetes.slice(5).every((h) => h?.endsWith('à l’instant'))).toBe(true)
    expect(within(table).queryByRole('checkbox')).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /Générer/ })).not.toBeInTheDocument()
  })

  it('une ligne par moment, dans l’ordre du rejeu : chrono du match, nature, joueur, durée du clip', async () => {
    const table = await deplier()
    const lignes = within(table).getAllByRole('row').slice(1)
    expect(lignes).toHaveLength(2)
    const premiere = within(lignes[0]).getAllByRole('cell').map((c) => c.textContent)
    expect(premiere.slice(0, 5)).toEqual(['', '0:32', 'Série', 'Alice', '8 s'])
    const seconde = within(lignes[1]).getAllByRole('cell').map((c) => c.textContent)
    expect(seconde.slice(0, 5)).toEqual(['', '2:02', 'Précision', 'Bob', '12 s'])
  })

  it('« Voir dans le rejeu » : début exact du moment, sur l’axe du film, avec son joueur suivi', async () => {
    const table = await deplier()
    const lien = within(table).getByRole('link', { name: 'Voir dans le rejeu : Précision à 2:02' })
    const query = new URLSearchParams((lien.getAttribute('href') as string).split('?')[1])
    expect(query.get('t')).toBe('130000')
    expect(query.get('clock')).toBe('moment')
    expect(query.get('follow')).toBe('2533274800000002')
  })

  it('un clic sur « Clip » trie par durée décroissante', async () => {
    const table = await deplier()
    fireEvent.click(within(table).getByRole('button', { name: /Clip/ }))
    const lignes = within(table).getAllByRole('row').slice(1)
    expect(within(lignes[0]).getAllByRole('cell')[4].textContent).toBe('12 s')
  })

  it('sans rejeu pour ce match : pas de lien', async () => {
    serve(MOMENTS)
    monter({ replayAvailable: false })
    fireEvent.click(await screen.findByRole('button', { name: 'Temps forts · 2' }))
    expect(screen.queryByRole('link')).not.toBeInTheDocument()
  })

  it('anglais : titre et en-têtes suivent la langue', async () => {
    poserTitre(['highlights', 'replay'], 'en')
    serve(MOMENTS)
    monter({ locale: 'en' })
    fireEvent.click(await screen.findByRole('button', { name: 'Highlights · 2' }))
    const entetes = within(screen.getByRole('table', { name: 'Match highlights' })).getAllByRole('columnheader')
    expect(entetes.map((h) => h.textContent?.replace(/[▲▼]/g, '').trim())).toEqual(['Replay', 'Moment', 'Type', 'Player', 'Clip', ...INSTANT_EN])
  })
})

describe('MatchHighlightsSection — les états sans tableau', () => {
  it('404 : la carte existe, dépliée elle dit que les temps forts ne sont pas encore calculés, en bloc pointillé, sans compte ni action', async () => {
    serve(null, 404)
    monter()
    const bouton = await screen.findByRole('button', { name: 'Temps forts' })
    expect(screen.queryByRole('button', { name: 'Temps forts · 0' })).not.toBeInTheDocument()
    fireEvent.click(bouton)
    expect(screen.getByText('Temps forts pas encore calculés pour ce match')).toBeInTheDocument()
    expect(screen.queryByText('Aucun moment marquant détecté')).not.toBeInTheDocument()
    expect(screen.queryByRole('table')).not.toBeInTheDocument()
    expect(within(screen.getByTestId('match-highlights-body')).queryByRole('button')).not.toBeInTheDocument()
  })

  it('fichier lu sans moment : « Aucun moment marquant détecté », avec son compte', async () => {
    serve([])
    monter()
    const bouton = await screen.findByRole('button', { name: 'Temps forts · 0' })
    fireEvent.click(bouton)
    expect(screen.getByText('Aucun moment marquant détecté')).toBeInTheDocument()
    expect(screen.queryByText('Temps forts pas encore calculés pour ce match')).not.toBeInTheDocument()
  })

  it('503 : rien du tout, pas même la carte', async () => {
    const appel = vi.fn()
    server.use(
      http.get(URL_HIGHLIGHTS, () => {
        appel()
        return HttpResponse.json({ code: 'capability_not_supported', message: 'x' }, { status: 503 })
      }),
    )
    const { container } = monter()
    await waitFor(() => expect(appel).toHaveBeenCalled())
    await waitFor(() => expect(container).toBeEmptyDOMElement())
  })

  it('titre sans la capacité : rien, et la route n’est jamais appelée', () => {
    poserTitre(['media'])
    const appel = vi.fn()
    server.use(
      http.get(URL_HIGHLIGHTS, () => {
        appel()
        return HttpResponse.json({})
      }),
    )
    const { container } = monter()
    expect(container).toBeEmptyDOMElement()
    expect(appel).not.toHaveBeenCalled()
  })

  it('un incident de lecture : la carte le dit, sans le déguiser en état vide', async () => {
    serve(null, 500, 'internal')
    monter()
    const bouton = await screen.findByRole('button', { name: 'Temps forts' })
    fireEvent.click(bouton)
    expect(screen.getByText(/n.ont pas pu être chargés/)).toBeInTheDocument()
    expect(screen.queryByText('Aucun moment marquant détecté')).not.toBeInTheDocument()
  })
})
