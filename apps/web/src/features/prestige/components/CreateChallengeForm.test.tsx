/**
 * Tests du retour UI cooldown dans CreateChallengeForm (Lot D, 2026-06-08).
 *
 * Vérifient :
 *   1. Mode hybride : un modèle dont la métrique est en cooldown affiche un
 *      badge « Disponible dans … » et n'est pas sélectionnable (aria-disabled).
 *   2. Le refus 429 (code cooldown_active) affiche un message lisible.
 */
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen, cleanup, fireEvent } from '@testing-library/react'
import type { Template } from '@/lib/prestige'

const mockShellState = { locale: 'fr' as 'fr' | 'en' }
vi.mock('@/stores/appShellStore', () => ({
  useAppShellStore: <T,>(selector: (s: typeof mockShellState) => T) => selector(mockShellState),
}))

vi.mock('@/lib/i18n/fieldMappings', () => ({
  useAssetLabel: (_kind: string, id: string) => id,
}))

const mutate = vi.fn()
const mockCreate = { mutate, isPending: false, error: null as unknown }
const mockSuggested = {
  data: { templates: [] as Template[] },
  isLoading: false,
}
vi.mock('../hooks', () => ({
  useCreateChallenge: () => mockCreate,
  useSuggestedTemplates: () => mockSuggested,
}))

import { CreateChallengeForm } from './CreateChallengeForm'

function makeTemplate(over: Partial<Template>): Template {
  return {
    id: 'tpl-1',
    title_slug: 'halo_infinite',
    metric: 'FieldKDA',
    window_type: 'session',
    cadence: 'free',
    eval_type: 'threshold',
    mode_filter: 'universal',
    label: 'Défi KDA', // servi dans la langue de la requête
    normal_target: 1,
    heroic_target: 1.5,
    legendary_target: 2,
    mythic_target: 3,
    is_long_term: false,
    schema_version: 1,
    updated_at: '2026-01-01T00:00:00Z',
    ...over,
  }
}

describe('CreateChallengeForm — cooldown UI', () => {
  beforeEach(() => {
    cleanup()
    mockShellState.locale = 'fr'
    mockCreate.error = null
    mockSuggested.data = { templates: [] }
  })

  it('affiche un badge cooldown et désactive la sélection d\'un modèle en repos', () => {
    const future = new Date(Date.now() + 3 * 3_600_000).toISOString() // +3h
    mockSuggested.data = {
      templates: [makeTemplate({ id: 'cd', cooldown_ends_at: future })],
    }
    render(<CreateChallengeForm userId="u1" titleSlug="halo_infinite" />)

    expect(screen.getByText(/Disponible dans/i)).toBeInTheDocument()
    const item = screen.getByText('Défi KDA').closest('li')
    expect(item).toHaveAttribute('aria-disabled', 'true')

    // Clic sur un modèle en cooldown → pas de cible ajustée affichée (non sélectionné).
    fireEvent.click(item as HTMLElement)
    expect(screen.queryByText(/Cible ajustée/i)).not.toBeInTheDocument()
  })

  it('rend sélectionnable un modèle sans cooldown', () => {
    mockSuggested.data = { templates: [makeTemplate({ id: 'ok' })] }
    render(<CreateChallengeForm userId="u1" titleSlug="halo_infinite" />)

    expect(screen.queryByText(/Disponible dans/i)).not.toBeInTheDocument()
    const item = screen.getByText('Défi KDA').closest('li')
    fireEvent.click(item as HTMLElement)
    expect(screen.getByText(/Cible ajustée/i)).toBeInTheDocument()
  })

  it('affiche un message lisible sur refus cooldown (429)', () => {
    mockSuggested.data = { templates: [makeTemplate({ id: 'ok' })] }
    mockCreate.error = { code: 'cooldown_active', message: 'prestige: cooldown actif sur cette métrique' }
    render(<CreateChallengeForm userId="u1" titleSlug="halo_infinite" />)

    expect(screen.getByText(/Métrique en période de repos/i)).toBeInTheDocument()
  })

  // L9-5 : le serveur ne renvoie qu'un code et un message fixe en anglais ; l'écran écrit le texte.
  it('refus « objectif trop facile » : message traduit, texte du serveur jamais affiché', () => {
    mockSuggested.data = { templates: [makeTemplate({ id: 'ok' })] }
    mockCreate.error = { code: 'challenge_too_easy', message: 'challenge too easy' }
    render(<CreateChallengeForm userId="u1" titleSlug="halo_infinite" />)

    expect(screen.getByText(/trop facile/i)).toBeInTheDocument()
    expect(screen.queryByText('challenge too easy')).not.toBeInTheDocument()
  })

  it('code inconnu : message générique traduit, jamais le texte du serveur', () => {
    mockSuggested.data = { templates: [makeTemplate({ id: 'ok' })] }
    mockCreate.error = { code: 'code_inconnu', message: 'SELECT secret FROM x' }
    render(<CreateChallengeForm userId="u1" titleSlug="halo_infinite" />)

    expect(screen.getByText(/création impossible/i)).toBeInTheDocument()
    expect(screen.queryByText(/SELECT/)).not.toBeInTheDocument()
  })

  it('messages en anglais quand la langue est EN', () => {
    mockShellState.locale = 'en'
    try {
      mockSuggested.data = { templates: [makeTemplate({ id: 'ok' })] }
      mockCreate.error = { code: 'invalid_input', message: 'invalid input' }
      render(<CreateChallengeForm userId="u1" titleSlug="halo_infinite" />)

      expect(screen.getByText(/check the values/i)).toBeInTheDocument()
    } finally {
      mockShellState.locale = 'fr'
    }
  })
})

describe('CreateChallengeForm — rattachement à un arc', () => {
  beforeEach(() => {
    cleanup()
    mutate.mockClear()
    mockShellState.locale = 'fr'
    mockCreate.error = null
    mockSuggested.data = { templates: [makeTemplate({ id: 'ok' })] }
  })

  it('envoie arc_id et position avec le modèle choisi', () => {
    render(<CreateChallengeForm userId="u1" titleSlug="halo_infinite" arcId="arc-1" position={2} />)
    fireEvent.click(screen.getByText('Défi KDA').closest('li') as HTMLElement)
    fireEvent.click(screen.getByRole('button', { name: /Créer/ }))
    expect(mutate.mock.calls[0][0]).toMatchObject({ arc_id: 'arc-1', position: 2, template_id: 'ok' })
  })

  it('sans arc : ni arc_id ni position', () => {
    render(<CreateChallengeForm userId="u1" titleSlug="halo_infinite" />)
    fireEvent.click(screen.getByText('Défi KDA').closest('li') as HTMLElement)
    fireEvent.click(screen.getByRole('button', { name: /Créer/ }))
    const body = mutate.mock.calls[0][0]
    expect(body.arc_id).toBeUndefined()
    expect(body.position).toBeUndefined()
  })
})

describe('CreateChallengeForm — seuils et vocabulaire', () => {
  beforeEach(() => {
    cleanup()
    mockShellState.locale = 'fr'
    mockCreate.error = null
    mockSuggested.data = { templates: [] }
  })

  it('seuils d\'un modèle : décimales dans la langue (virgule en français, point en anglais)', () => {
    mockSuggested.data = {
      templates: [makeTemplate({ normal_target: 1.05, heroic_target: 1.3, legendary_target: 1.55, mythic_target: 2 })],
    }
    const { unmount } = render(<CreateChallengeForm userId="u1" titleSlug="halo_infinite" />)
    expect(screen.getByText('N: 1,05 · H: 1,3 · L: 1,55 · M: 2')).toBeInTheDocument()
    unmount()
    mockShellState.locale = 'en'
    render(<CreateChallengeForm userId="u1" titleSlug="halo_infinite" />)
    expect(screen.getByText('N: 1.05 · H: 1.3 · L: 1.55 · M: 2')).toBeInTheDocument()
  })

  it('le formulaire parle d\'objectif, plus de défi', () => {
    render(<CreateChallengeForm userId="u1" titleSlug="halo_infinite" />)
    expect(screen.getByText('Nouvel objectif')).toBeInTheDocument()
    expect(screen.queryByText(/défi/i)).not.toBeInTheDocument()
  })

  it('sélecteur de mode : libellés traduits, aucune clé brute (mappings du serveur non chargés)', () => {
    const { unmount } = render(<CreateChallengeForm userId="u1" titleSlug="halo_infinite" />)
    const modes = () => screen.getAllByRole('button', { name: /Hybri|Libre|Free|Autom|Automatic/ }).map((b) => b.textContent)
    expect(modes()).toEqual(['Hybride', 'Libre', 'Automatique'])
    expect(screen.queryByText('free')).not.toBeInTheDocument()
    unmount()
    mockShellState.locale = 'en'
    render(<CreateChallengeForm userId="u1" titleSlug="halo_infinite" />)
    expect(modes()).toEqual(['Hybrid', 'Free', 'Automatic'])
  })

  it('modèle en période de repos : nom et mention séparés, mention complète', () => {
    const future = new Date(Date.now() + 2 * 24 * 3_600_000 - 60_000).toISOString()
    mockSuggested.data = { templates: [makeTemplate({ id: 'cd', label: 'Cuisson parfaite', cooldown_ends_at: future })] }
    const { unmount } = render(<CreateChallengeForm userId="u1" titleSlug="halo_infinite" />)
    const heading = screen.getByRole('heading', { level: 3 })
    expect(heading.textContent).toBe('Cuisson parfaite Disponible dans 2 j')
    unmount()
    mockShellState.locale = 'en'
    render(<CreateChallengeForm userId="u1" titleSlug="halo_infinite" />)
    expect(screen.getByRole('heading', { level: 3 }).textContent).toBe('Cuisson parfaite Available in 2 d')
  })
})
