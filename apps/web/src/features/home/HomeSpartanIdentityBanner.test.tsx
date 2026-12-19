/**
 * Tests — HomeSpartanIdentityBanner : bannière SYNTHÉTISÉE (emblème + nameplate
 * recolorisés) pour les titres déclarant la capability `spartan_customizer`.
 *
 * Gating par CAPABILITY (pas par slug) : un titre qui déclare `spartan_customizer`
 * n'a pas de vraie bannière (Halo 5 = render full-body), on synthétise donc via le
 * nameplate recolorisé. Sinon : bannière image en fond (ou backdrop dégradé sans image).
 */
import { describe, it, expect, afterEach } from 'vitest'
import { act, fireEvent, screen } from '@testing-library/react'
import type { RenderResult } from '@testing-library/react'
import { renderWithProviders } from '@/test/render-utils'
import { useAppShellStore } from '@/stores/appShellStore'
import type { HomeSpartanIdentity, TitleSummary } from '@/lib/api/types'
import { HomeSpartanIdentityBanner } from './HomeSpartanIdentityBanner'

const identity: HomeSpartanIdentity = {
  spartan_id: 'OKLM',
  banner_image_url: 'https://cdn.test/render.png',
  emblem_image_url: 'https://cdn.test/emblem.png',
}

const title = (slug: string, caps: string[]): TitleSummary =>
  ({
    slug,
    name: slug,
    status: 'active',
    capabilities: caps,
    is_default: false,
    effective_hp_to_kill: 225,
  }) as unknown as TitleSummary

function setTitle(currentTitleSlug: string, availableTitles: TitleSummary[]) {
  act(() => {
    useAppShellStore.setState({ currentTitleSlug, availableTitles })
  })
}

function renderBanner(): RenderResult {
  return renderWithProviders(
    <HomeSpartanIdentityBanner
      spartanIdentity={identity}
      playerName="JGtm"
      playerSlug="jgtm"
      highestCSR={null}
      highestLUSR={null}
      hasRankedHistory={false}
      hasUnrankedHistory={false}
      hasPrivacyWarning={false}
      identityUnavailableLabel="—"
    />,
  )
}

/** Toute src d'asset title-scopé (nameplate/emblème recolorisé) présente dans le DOM. */
function maskSrcs(container: HTMLElement): string[] {
  return Array.from(container.querySelectorAll('[data-mask-src]')).map(
    (el) => el.getAttribute('data-mask-src') ?? '',
  )
}

describe('HomeSpartanIdentityBanner — bannière synthétisée (capability spartan_customizer)', () => {
  afterEach(() => {
    act(() => {
      useAppShellStore.setState({ currentTitleSlug: 'halo_infinite', availableTitles: [] })
    })
  })

  it('capability présente : bannière synthétisée (nameplate recolorisé, pas le render full-body)', () => {
    act(() => {
      useAppShellStore.setState({
        currentTitleSlug: 'halo_5',
        availableTitles: [title('halo_5', ['spartan_customizer'])],
      })
    })
    renderBanner()
    // Le nameplate recolorisé sert de fond (+ scrim) → pas le backdrop dégradé.
    expect(screen.getByTestId('home-spartan-nameplate-scrim')).toBeInTheDocument()
    expect(screen.queryByTestId('home-spartan-synthesized-backdrop')).not.toBeInTheDocument()
    // L'emblème est recolorisé (canvas), pas le render <img> brut.
    expect(screen.queryByTestId('home-spartan-emblem-image')).not.toBeInTheDocument()
    expect(screen.getByTestId('home-spartan-gamertag')).toHaveTextContent('JGtm')
  })

  it('nameplate Halo 5 : nom et tag suivent le thème, comme le voile qui les porte', () => {
    act(() => {
      useAppShellStore.setState({
        currentTitleSlug: 'halo_5',
        availableTitles: [title('halo_5', ['spartan_customizer'])],
      })
    })
    renderBanner()
    for (const id of ['home-spartan-gamertag', 'home-spartan-id-value']) {
      const texte = screen.getByTestId(id)
      expect(texte).toHaveClass('text-foreground')
      expect(texte).not.toHaveClass('text-on-scrim')
    }
  })

  it('capability absente + bannière image : fond image, ni nameplate ni backdrop synthétisés', () => {
    act(() => {
      useAppShellStore.setState({
        currentTitleSlug: 'halo_infinite',
        availableTitles: [title('halo_infinite', [])],
      })
    })
    renderBanner()
    expect(screen.queryByTestId('home-spartan-nameplate-scrim')).not.toBeInTheDocument()
    expect(screen.queryByTestId('home-spartan-synthesized-backdrop')).not.toBeInTheDocument()
    // Emblème rond classique (render <img>).
    expect(screen.getByTestId('home-spartan-emblem-image')).toBeInTheDocument()
  })

  it('bannière image : une couche d’image de fond décorative, aucun fond CSS par url', () => {
    act(() => {
      useAppShellStore.setState({
        currentTitleSlug: 'halo_infinite',
        availableTitles: [title('halo_infinite', [])],
      })
    })
    renderBanner()
    const surface = screen.getByTestId('home-spartan-banner-surface')
    const fond = surface.querySelector(':scope > [data-disposition]')
    expect(fond?.querySelector('img')).toHaveAttribute('src', identity.banner_image_url)
    expect(fond?.querySelector('img')).toHaveAttribute('aria-hidden', 'true')
    expect(surface.style.backgroundImage).toBe('')
    expect(surface).toHaveClass('relative')
  })

  it('bannière image : nom et tag en texte clair sur l’image, quel que soit le thème', () => {
    act(() => {
      useAppShellStore.setState({
        currentTitleSlug: 'halo_infinite',
        availableTitles: [title('halo_infinite', [])],
      })
    })
    renderBanner()
    for (const id of ['home-spartan-gamertag', 'home-spartan-id-value']) {
      const texte = screen.getByTestId(id)
      expect(texte).toHaveClass('text-on-scrim')
      expect(texte).not.toHaveClass('text-foreground')
    }
  })
})

describe('HomeSpartanIdentityBanner — rangée de progression du rang', () => {
  it('avec une image de bandeau, la rangée de progression est positionnée sur fond uni : l’image ne passe pas dessus', () => {
    renderWithProviders(
      <HomeSpartanIdentityBanner
        spartanIdentity={{
          ...identity,
          career_rank: {
            current_xp: 1200,
            is_max_rank: false,
            next_rank_title: 'Capitaine',
            progress_pct: 40,
            rank_number: 12,
            rank_title: 'Lieutenant',
            total_xp: 5000,
            xp_for_next_rank: 3000,
          },
        }}
        playerName="JGtm"
        playerSlug="jgtm"
        highestCSR={null}
        highestLUSR={null}
        hasRankedHistory={false}
        hasUnrankedHistory={false}
        hasPrivacyWarning={false}
        identityUnavailableLabel="—"
      />,
    )
    const rangee = screen.getByTestId('home-career-rank-progress-row')
    // L'image de fond est absolue : sans « relative » elle se peint par-dessus le texte de la rangée.
    expect(rangee).toHaveClass('relative')
    expect(rangee).toHaveClass('bg-card')
  })
})

describe('HomeSpartanIdentityBanner — portes transitoires fail-closed (anti-fuite V72-29)', () => {
  afterEach(() => {
    setTitle('halo_infinite', [])
  })

  it('availableTitles vide (re-bootstrap) : AUCUNE synthèse même si currentTitleSlug=halo_5', () => {
    // Fenêtre transitoire au switch : le store pointe encore halo_5 mais availableTitles
    // n'est pas (encore) résolu → useCapabilityStrict = false → pas de visuel Halo 5.
    setTitle('halo_5', [])
    const { container } = renderBanner()
    expect(screen.queryByTestId('home-spartan-nameplate-scrim')).not.toBeInTheDocument()
    expect(screen.getByTestId('home-spartan-emblem-image')).toBeInTheDocument()
    // Aucun asset title-scopé (nameplate/emblème recolorisés) rendu.
    expect(maskSrcs(container)).toHaveLength(0)
  })

  it('currentTitleSlug absent de availableTitles (désync) : fail-closed, aucun asset halo_5', () => {
    setTitle('halo_5', [title('halo_infinite', ['spartan_customizer'])])
    const { container } = renderBanner()
    expect(screen.queryByTestId('home-spartan-nameplate-scrim')).not.toBeInTheDocument()
    expect(screen.getByTestId('home-spartan-emblem-image')).toBeInTheDocument()
    expect(maskSrcs(container).some((s) => s.includes('halo_5'))).toBe(false)
  })

  it('titre résolu SANS spartan_customizer (Infinite) : bannière image, pas de synthèse', () => {
    setTitle('halo_infinite', [title('halo_infinite', [])])
    const { container } = renderBanner()
    expect(screen.queryByTestId('home-spartan-nameplate-scrim')).not.toBeInTheDocument()
    expect(screen.getByTestId('home-spartan-emblem-image')).toBeInTheDocument()
    expect(maskSrcs(container)).toHaveLength(0)
  })

  it('titre résolu AVEC spartan_customizer (H5) : synthèse via assets /titles/halo_5/', () => {
    setTitle('halo_5', [title('halo_5', ['spartan_customizer'])])
    const { container } = renderBanner()
    expect(screen.getByTestId('home-spartan-nameplate-scrim')).toBeInTheDocument()
    expect(screen.queryByTestId('home-spartan-emblem-image')).not.toBeInTheDocument()
    const srcs = maskSrcs(container)
    // Nameplate + emblème recolorisés, TOUS sous /titles/halo_5/ (jamais un autre titre).
    expect(srcs.length).toBeGreaterThan(0)
    expect(srcs.every((s) => s.startsWith('/titles/halo_5/'))).toBe(true)
  })

  it('switch à chaud H5 -> Infinite : aucun asset /titles/halo_5/ ne reste dans le DOM', () => {
    setTitle('halo_5', [title('halo_5', ['spartan_customizer'])])
    const { container } = renderBanner()
    // État initial H5 : synthèse active, assets halo_5 présents.
    expect(maskSrcs(container).some((s) => s.includes('/titles/halo_5/'))).toBe(true)

    // Bascule Infinite (re-render via subscription store).
    setTitle('halo_infinite', [title('halo_infinite', [])])
    expect(screen.queryByTestId('home-spartan-nameplate-scrim')).not.toBeInTheDocument()
    expect(screen.getByTestId('home-spartan-emblem-image')).toBeInTheDocument()
    expect(maskSrcs(container).some((s) => s.includes('halo_5'))).toBe(false)
  })
})

describe('HomeSpartanIdentityBanner — plaque absente ou en échec (thème clair)', () => {
  afterEach(() => {
    setTitle('halo_infinite', [])
  })

  it('image de plaque en échec : fond synthétisé et nom, tag en texte du thème', () => {
    setTitle('halo_infinite', [title('halo_infinite', [])])
    const { container } = renderBanner()
    const surface = screen.getByTestId('home-spartan-banner-surface')
    const img = surface.querySelector(':scope > [data-disposition] img') as HTMLImageElement
    expect(screen.getByTestId('home-spartan-gamertag')).toHaveClass('text-on-scrim')
    act(() => {
      fireEvent.error(img)
    })
    expect(container.querySelector(`img[src="${identity.banner_image_url}"]`)).toBeNull()
    expect(screen.getByTestId('home-spartan-synthesized-backdrop')).toBeInTheDocument()
    for (const id of ['home-spartan-gamertag', 'home-spartan-id-value']) {
      expect(screen.getByTestId(id)).toHaveClass('text-foreground')
      expect(screen.getByTestId(id)).not.toHaveClass('text-on-scrim')
    }
  })

  it('aucune adresse de plaque : fond synthétisé clair et nom, tag en texte du thème', () => {
    setTitle('halo_infinite', [title('halo_infinite', [])])
    renderWithProviders(
      <HomeSpartanIdentityBanner
        spartanIdentity={{ ...identity, banner_image_url: undefined }}
        playerName="JGtm"
        playerSlug="jgtm"
        highestCSR={null}
        highestLUSR={null}
        hasRankedHistory={false}
        hasUnrankedHistory={false}
        hasPrivacyWarning={false}
        identityUnavailableLabel="—"
      />,
    )
    expect(screen.getByTestId('home-spartan-synthesized-backdrop')).toBeInTheDocument()
    for (const id of ['home-spartan-gamertag', 'home-spartan-id-value']) {
      expect(screen.getByTestId(id)).toHaveClass('text-foreground')
    }
  })
})
