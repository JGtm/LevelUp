/**
 * Les images de fond de l'Accueil passent par ImageDeFondCadree : bandeau d'en-tête à fondu enchaîné,
 * widget Ascension, section Prestige, panneau du passe de combat.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { act, render, screen } from '@testing-library/react'
import type { ReactNode } from 'react'
import { renderWithProviders } from '@/test/render-utils'
import { useAppShellStore } from '@/stores/appShellStore'
import type { SeasonPassPageResponse } from '@/lib/api/types'
import { HomeHeroBanner } from './HomeHeroBanner'
import { HomeAscensionWidget } from './HomeAscensionWidget'
import { HomePrestigeSection } from './HomePrestigeSection'
import { HomeBattlePassPanel } from './HomeBattlePassPanel'

vi.mock('@tanstack/react-router', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@tanstack/react-router')>()
  return { ...actual, Link: ({ children }: { children?: ReactNode }) => <a>{children}</a> }
})
vi.mock('@/lib/title-routing', () => ({ useTitleSlug: () => 'halo_infinite' }))
vi.mock('@/features/ascension/queries', () => ({
  useStreaks: () => ({ data: undefined, isLoading: true, isError: false }),
}))
vi.mock('@/features/prestige/hooks/usePrestige', () => ({
  useMyPrestige: () => ({
    data: { current_level: 3, total_pp: 120, level: { name: 'Niveau 3', next_threshold_pp: 200, progress_ratio: 0.6 } },
    isLoading: false,
    isError: false,
  }),
}))
vi.mock('@/features/prestige/hooks/useArcs', () => ({
  useArcs: () => ({ data: { arcs: [] }, isLoading: false, isError: false }),
}))
vi.mock('@/features/prestige/hooks/useChallenges', () => ({
  useChallenges: () => ({ data: { challenges: [] }, isLoading: false, isError: false }),
}))

function calques(container: HTMLElement): HTMLElement[] {
  return Array.from(container.querySelectorAll('[data-testid="home-hero-banner"] .h-36 > div'))
}

function racineDeImage(container: HTMLElement, src: string): HTMLElement {
  return container.querySelector(`img[src="${src}"]`)?.closest('[data-disposition]') as HTMLElement
}

describe('HomeHeroBanner — fondu enchaîné entre deux calques', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    vi.stubGlobal('requestAnimationFrame', (cb: FrameRequestCallback) => {
      cb(0)
      return 0
    })
    act(() => useAppShellStore.setState({ currentTitleSlug: 'halo_infinite' }))
  })
  afterEach(() => {
    vi.useRealTimers()
    vi.unstubAllGlobals()
  })

  it('un calque porte l’image visible, l’autre attend, sans image', () => {
    const { container } = render(<HomeHeroBanner />)
    const [a, b] = calques(container)
    expect(a.querySelector('img')).not.toBeNull()
    expect(a).toHaveClass('opacity-100')
    expect(b.querySelector('img')).toBeNull()
    expect(b).toHaveClass('opacity-0')
  })

  it('la transition d’opacité s’arrête quand l’utilisateur réduit les animations', () => {
    const { container } = render(<HomeHeroBanner />)
    for (const calque of calques(container)) {
      expect(calque).toHaveClass('transition-opacity', 'motion-reduce:transition-none')
    }
  })

  it('à la rotation, l’autre calque reçoit une image différente puis devient le calque visible', () => {
    const { container } = render(<HomeHeroBanner />)
    const avant = calques(container)[0].querySelector('img')?.getAttribute('src')
    act(() => {
      vi.advanceTimersByTime(45_000)
    })
    const [a, b] = calques(container)
    const suivante = b.querySelector('img')?.getAttribute('src')
    expect(suivante).toBeTruthy()
    expect(suivante).not.toBe(avant)
    expect(a).toHaveClass('opacity-0')
    expect(b).toHaveClass('opacity-100')
  })

  it('un titre à image unique : pas de rotation', () => {
    act(() => useAppShellStore.setState({ currentTitleSlug: 'halo_5' }))
    const { container } = render(<HomeHeroBanner />)
    act(() => {
      vi.advanceTimersByTime(90_000)
    })
    const [a, b] = calques(container)
    expect(a).toHaveClass('opacity-100')
    expect(b.querySelector('img')).toBeNull()
  })
})

describe('fonds décoratifs des cartes Ascension et Prestige', () => {
  it('Ascension : image à 30 % d’opacité derrière le contenu', () => {
    const { container } = renderWithProviders(<HomeAscensionWidget playerSlug="p" locale="fr" />)
    const racine = racineDeImage(container, '/auntie-dot.webp')
    expect(racine).toHaveClass('-z-10', 'opacity-30')
    expect(racine.querySelector('img')).toHaveAttribute('aria-hidden', 'true')
  })

  it('Prestige : image à 60 % d’opacité derrière le contenu', () => {
    const { container } = renderWithProviders(<HomePrestigeSection playerSlug="p" titleSlug="halo_infinite" locale="fr" />)
    const racine = racineDeImage(container, '/static/prestige-assets/prestige-bg.webp')
    expect(racine).toHaveClass('-z-10', 'opacity-60')
  })
})

describe('HomeBattlePassPanel — image du passe à proportions fixes', () => {
  it('l’image garde ses proportions, son texte alternatif et son identifiant de test', () => {
    const data = {
      available: true,
      passes: [
        {
          reward_track_path: 'RewardTracks/A',
          name: 'Opération Alpha',
          is_active: true,
          status: 'active',
          background_image_url: '/bg-passe.png',
          tiers: [],
        },
      ],
    } as unknown as SeasonPassPageResponse
    renderWithProviders(<HomeBattlePassPanel loading={false} data={data} />)
    const image = screen.getByTestId('home-battle-pass-image')
    expect(image).toHaveAttribute('src', '/bg-passe.png')
    expect(image).toHaveAttribute('alt')
    expect(image.getAttribute('alt')).not.toBe('')
    const cadre = image.closest('[data-disposition]') as HTMLElement
    expect(cadre.style.aspectRatio).not.toBe('')
    // La taille d'origine du bandeau est connue d'avance : la hauteur est juste avant le chargement de l'image.
    expect(cadre.style.maxHeight).toBe('248px')
    expect(cadre.className).toContain('w-full')
  })
})
