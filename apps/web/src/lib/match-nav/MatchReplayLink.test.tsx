/**
 * MatchReplayLink.test.tsx — LA PORTE DE TITRE DU COMPOSANT PARTAGÉ, testée pour elle-même.
 *
 * Ce composant est le point unique de l'icône « Rejeu » : Explorer, Synergies escouade et
 * carte de match. Il porte DEUX portes — la capability `replay` du titre, et `available`
 * (`has_replay`) de la ligne. Jusqu'au 2026-09-06, aucune n'était couverte ici : les tests
 * des deux tableaux assertaient l'absence du LIEN, que ce composant masque déjà tout seul,
 * si bien que les portes se couvraient mutuellement (revue C-R1, constat C2 : la mutation
 * qui retirait `!titreARejeu` laissait 388 tests verts).
 *
 * La carte de match n'a, elle, AUCUNE colonne à masquer : sans cette porte-ci, elle
 * afficherait un lien vers une page de rejeu que le titre ne sert pas (503).
 */
import { describe, expect, it, vi } from 'vitest'
import { screen } from '@testing-library/react'

// TanStack Router : <Link> exige un RouterProvider. Même stub que les tests de tableaux —
// on veut la route ciblée, pas le rendu du routeur.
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
      for (const [key, value] of Object.entries(params ?? {})) {
        href = href.replace(`$${key}`, value)
      }
      if (search) href += `?${new URLSearchParams(search).toString()}`
      return (
        <a href={href} {...rest}>
          {children}
        </a>
      )
    },
  }
})

import { renderWithProviders } from '@/test/render-utils'
import { useAppShellStore } from '@/stores/appShellStore'

import { MatchReplayLink } from './MatchReplayLink'

const LABEL = 'Ouvrir le rejeu 2D du match'

function setTitleCaps(caps: string[]) {
  useAppShellStore.setState({
    currentTitleSlug: 'titre_test',
    availableTitles: [
      {
        slug: 'titre_test', name: 'Test', status: 'active', capabilities: caps, is_default: true,
        effective_hp_to_kill: 225, provides_damage_taken: true, provides_team_mmr: true,
        provides_max_killing_spree: true, offensive_conversion_p80: 0.9,
        defensive_resistance_p80: 1.65,
      },
    ],
  })
}

function rendre(available: boolean) {
  renderWithProviders(
    <MatchReplayLink available={available} matchId="match-1" playerSlug="me" label={LABEL} />,
  )
}

describe('MatchReplayLink — les deux portes, chacune pour elle-même', () => {
  it('titre AVEC `replay` et ligne avec artefact : le lien est rendu', () => {
    setTitleCaps(['replay'])
    rendre(true)
    expect(screen.getByRole('link', { name: LABEL }).getAttribute('href')).toContain(
      '/matches/match-1/replay',
    )
  })

  // PORTE DE TITRE seule : l'artefact existe pour CE match, mais le titre n'a pas de page de
  // rejeu (ses routes /replay* rendent 503). Un lien y mènerait à une panne.
  it('titre SANS `replay` : rien, même avec un artefact sur la ligne', () => {
    setTitleCaps(['ranked', 'waypoint_match_url'])
    rendre(true)
    expect(screen.queryByRole('link', { name: LABEL })).not.toBeInTheDocument()
  })

  // PORTE DE LIGNE seule : le titre sert le rejeu, mais pas pour ce match-là (404).
  it('titre AVEC `replay` mais ligne sans artefact : rien', () => {
    setTitleCaps(['replay'])
    rendre(false)
    expect(screen.queryByRole('link', { name: LABEL })).not.toBeInTheDocument()
  })
})

// La variante sans bordure de 32 px de la tuile « Rejeu » de l'onglet Tactique : le lien porte l'instant et son
// horloge (`?t=&clock=`), et garde les DEUX portes.
describe('MatchReplayLink — variante `large` avec instant', () => {
  function rendreLarge(available: boolean) {
    renderWithProviders(
      <MatchReplayLink
        available={available}
        matchId="match-1"
        playerSlug="me"
        label={LABEL}
        variant="large"
        search={{ t: '4200', clock: 'match' }}
      />,
    )
  }

  it('le lien porte ?t=&clock=, une zone cliquable de 32 px et aucune bordure', () => {
    setTitleCaps(['replay'])
    rendreLarge(true)
    const lien = screen.getByRole('link', { name: LABEL })
    expect(lien.getAttribute('href')).toBe('/{-$lang}/t/titre_test/players/me/matches/match-1/replay?t=4200&clock=match')
    expect(lien.className).toContain('h-8 w-8')
    expect(lien.className).not.toContain('border')
  })

  it('sans artefact : rien', () => {
    setTitleCaps(['replay'])
    rendreLarge(false)
    expect(screen.queryByRole('link', { name: LABEL })).not.toBeInTheDocument()
  })

  it('titre sans `replay` : rien', () => {
    setTitleCaps(['ranked'])
    rendreLarge(true)
    expect(screen.queryByRole('link', { name: LABEL })).not.toBeInTheDocument()
  })
})

// Repère « rejeu 3D » : une petite pastille ambre dans la MÊME cellule que l'icône, et le lien ouvre le rejeu en
// vue 3D. Les deux portes (titre, ligne) restent celles de la 2D : la 3D s'ajoute à un rejeu 2D, jamais seule.
describe('MatchReplayLink — repère « rejeu 3D »', () => {
  const NOM_3D = /3D/

  function rendre3D(props: { available?: boolean; available3D?: boolean; variant?: 'icon' | 'button' | 'large' }) {
    return renderWithProviders(
      <MatchReplayLink
        available={props.available ?? true}
        available3D={props.available3D ?? true}
        matchId="match-1"
        playerSlug="me"
        label={LABEL}
        variant={props.variant}
        search={{ t: '4200', clock: 'film' }}
      />,
    )
  }

  it.each(['icon', 'button', 'large'] as const)('variante %s : pastille 3D dans le lien, tokens sémantiques', (variant) => {
    setTitleCaps(['replay'])
    const { container } = rendre3D({ variant })
    const lien = screen.getByRole('link', { name: NOM_3D })
    const pastille = container.querySelector('[data-replay-3d-badge]') as HTMLElement
    expect(pastille).not.toBeNull()
    expect(lien.contains(pastille)).toBe(true)
    expect(pastille.textContent).toBe('3D')
    expect(pastille.style.backgroundColor).toBe('var(--ac-replay-3d)')
    expect(pastille.style.color).toBe('var(--ac-replay-3d-text)')
    // Une seule cellule, un seul lien : pas de second repère à côté de l'icône.
    expect(container.querySelectorAll('a')).toHaveLength(1)
  })

  it('le lien ouvre le rejeu en 3D et garde l’instant demandé', () => {
    setTitleCaps(['replay'])
    rendre3D({ variant: 'icon' })
    const href = screen.getByRole('link', { name: NOM_3D }).getAttribute('href') as string
    expect(href).toContain('/matches/match-1/replay?')
    const query = new URLSearchParams(href.split('?')[1])
    expect(query.get('view')).toBe('3d')
    expect(query.get('t')).toBe('4200')
    expect(query.get('clock')).toBe('film')
  })

  it('le nom du lien dit la 3D (texte commun, pas celui de la 2D)', () => {
    setTitleCaps(['replay'])
    rendre3D({})
    expect(screen.queryByRole('link', { name: LABEL })).not.toBeInTheDocument()
  })

  it('sans repère 3D : l’icône 2D seule, aucun paramètre de vue', () => {
    setTitleCaps(['replay'])
    const { container } = rendre3D({ available3D: false })
    expect(container.querySelector('[data-replay-3d-badge]')).toBeNull()
    expect(screen.getByRole('link', { name: LABEL }).getAttribute('href')).not.toContain('view=')
  })

  it('un repère 3D sans rejeu 2D ou sur un titre sans rejeu : rien', () => {
    setTitleCaps(['replay'])
    rendre3D({ available: false })
    expect(screen.queryByRole('link')).not.toBeInTheDocument()
  })

  it('titre sans `replay` : rien, même avec le repère 3D', () => {
    setTitleCaps(['ranked'])
    rendre3D({})
    expect(screen.queryByRole('link')).not.toBeInTheDocument()
  })
})

// Lien d'un temps fort : l'instant sur l'axe du film sans recul (`clock=moment`) et le joueur que la caméra suit.
describe('MatchReplayLink — lien d’un temps fort', () => {
  it('le lien porte ?t=&clock=moment&follow=', () => {
    setTitleCaps(['replay'])
    renderWithProviders(
      <MatchReplayLink
        available
        matchId="match-1"
        playerSlug="me"
        label={LABEL}
        search={{ t: '3300', clock: 'moment', follow: '2533274800000001' }}
      />,
    )
    const href = screen.getByRole('link', { name: LABEL }).getAttribute('href') as string
    const query = new URLSearchParams(href.split('?')[1])
    expect(query.get('t')).toBe('3300')
    expect(query.get('clock')).toBe('moment')
    expect(query.get('follow')).toBe('2533274800000001')
  })
})
