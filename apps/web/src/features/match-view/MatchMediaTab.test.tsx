import { describe, expect, it } from 'vitest'
import { screen } from '@testing-library/react'
import { renderWithProviders } from '@/test/render-utils'
import { MatchMediaTab } from './MatchMediaTab'
import { MATCH_VIEW_TEXT } from './i18n'
import { getMediaText } from '@/features/media/i18n'
import { useAppShellStore } from '@/stores/appShellStore'
import type { MatchAssociatedMedia } from '@/lib/api/types'

describe('MatchMediaTab - etat vide', () => {
  it.each(['fr', 'en'] as const)('liste vide (%s) : message d etat vide, pas de grille', (locale) => {
    const t = MATCH_VIEW_TEXT[locale]
    renderWithProviders(<MatchMediaTab items={[]} playerSlug="p" matchId="m" t={t} />)
    expect(screen.getByText(t.mediaNoCaptures)).toBeInTheDocument()
    expect(screen.getByText(t.mediaNoCapturesDesc)).toBeInTheDocument()
  })

  it('l état vide pointillé est DANS le bloc à titre, jamais nu sous le titre de section', () => {
    const t = MATCH_VIEW_TEXT.fr
    renderWithProviders(<MatchMediaTab items={[]} playerSlug="p" matchId="m" t={t} />)
    const bloc = screen.getByRole('heading', { name: t.sectionMedia }).closest('section') as HTMLElement
    const notice = bloc.querySelector('.border-dashed')
    expect(notice).not.toBeNull()
    expect(notice).not.toBe(bloc)
    expect(bloc.className).toContain('border')
    expect(bloc.contains(screen.getByTestId('match-media-empty'))).toBe(true)
  })
})

describe('MatchMediaTab - bloc à titre', () => {
  const item = (n: number): MatchAssociatedMedia => ({
    file_id: `f${n}`,
    file_name: `clip${n}.mp4`,
    file_path: `/media/p/clip${n}.mp4`,
    kind: 'video',
    liked: false,
  })

  it.each(['fr', 'en'] as const)('avec des médias (%s) : le titre ET toutes les vignettes sont dans le même bloc', (locale) => {
    const t = MATCH_VIEW_TEXT[locale]
    renderWithProviders(
      <MatchMediaTab items={[item(1), item(2), item(3)]} playerSlug="p" matchId="m" t={t} />,
    )
    const title = screen.getByRole('heading', { name: t.sectionMedia })
    const bloc = title.closest('section') as HTMLElement
    expect(bloc.className).toContain('rounded-lg')
    const grid = screen.getByTestId('match-media-grid')
    expect(bloc.contains(grid)).toBe(true)
    expect(grid.children).toHaveLength(3)
    expect(screen.queryByTestId('match-media-empty')).not.toBeInTheDocument()
  })

  it('la vignette du clip généré depuis le rejeu 3D porte la pellicule de la galerie, pas le fichier déposé', () => {
    const t = MATCH_VIEW_TEXT.fr
    renderWithProviders(
      <MatchMediaTab items={[{ ...item(1), origin: 'replay_3d_clip' }, item(2)]} playerSlug="p" matchId="m" t={t} />,
    )
    expect(screen.getAllByTestId('generated-clip-badge')).toHaveLength(1)
  })

  it.each(['fr', 'en'] as const)('sans média (%s) : le titre reste, dans le même bloc que le message', (locale) => {
    const t = MATCH_VIEW_TEXT[locale]
    renderWithProviders(<MatchMediaTab items={[]} playerSlug="p" matchId="m" t={t} />)
    const bloc = screen.getByRole('heading', { name: t.sectionMedia }).closest('section') as HTMLElement
    expect(bloc.contains(screen.getByText(t.mediaNoCaptures))).toBe(true)
    expect(screen.queryByTestId('match-media-grid')).not.toBeInTheDocument()
  })
})

describe("MatchMediaTab - profil d'un ami", () => {
  it('le coeur reste actif : le like est l action du visiteur, attribuee a son profil', () => {
    useAppShellStore.setState({ writablePlayerSlugs: ['MonCompte'] })
    try {
      const t = MATCH_VIEW_TEXT.fr
      const item: MatchAssociatedMedia = {
        file_id: 'f1',
        file_name: 'clip.mp4',
        file_path: '/media/Ami/clip.mp4',
        kind: 'video',
        liked: false,
      }
      renderWithProviders(<MatchMediaTab items={[item]} playerSlug="Ami" matchId="m" t={t} />)
      const like = screen.getByRole('button', { name: getMediaText('fr').like.ariaLike })
      expect(like).toBeEnabled()
    } finally {
      useAppShellStore.setState({ writablePlayerSlugs: null })
    }
  })
})
