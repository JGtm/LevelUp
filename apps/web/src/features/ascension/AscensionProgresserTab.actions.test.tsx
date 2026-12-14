/**
 * Onglet « Progresser », actions d'écriture : changer de cap, mode pilote, choisir ou créer un arc. Chaque
 * action appelle la bonne mutation avec le bon corps, et l'état affiché suit la réponse du serveur.
 */
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { act, render, screen, cleanup, fireEvent, within } from '@testing-library/react'
import type { AscensionProgress } from './types'

const mockShellState = {
  currentPlayer: { player_slug: 'demo-player', gamertag: 'DemoPlayer' } as { player_slug: string; gamertag: string } | null,
  currentTitleSlug: 'halo_infinite',
  locale: 'fr' as 'fr' | 'en',
}
vi.mock('@/stores/appShellStore', () => ({
  useAppShellStore: <T,>(selector: (s: typeof mockShellState) => T) => selector(mockShellState),
}))

const writable = { value: true }
vi.mock('@/lib/players/playerWriteAccess', () => ({ useCanWritePlayer: () => writable.value }))

const query: { data: AscensionProgress | undefined; isLoading: boolean; isError: boolean } = {
  data: undefined,
  isLoading: false,
  isError: false,
}
vi.mock('./progresser/queries', () => ({ useAscensionProgress: () => query }))
vi.mock('./profil/queries', () => ({
  useAscensionProfile: () => ({
    data: {
      dimensions: [
        { key: 'shooting', label: 'Tir', measures: null, position: 60 },
        { key: 'survival', label: 'Survie', measures: null, position: 40 },
      ],
    },
  }),
}))

vi.mock('@/features/coach/queries', () => ({
  useAcceptCoachProposal: () => ({ mutate: vi.fn(), isPending: false, variables: undefined }),
  useDismissCoachProposal: () => ({ mutate: vi.fn(), isPending: false, variables: undefined }),
}))
vi.mock('@/features/prestige/hooks', () => ({ useAbandonChallenge: () => ({ mutate: vi.fn(), isPending: false }) }))
const formProps = vi.hoisted(() => ({ last: undefined as Record<string, unknown> | undefined }))
vi.mock('@/features/prestige/components/CreateChallengeForm', () => ({
  CreateChallengeForm: (props: Record<string, unknown>) => {
    formProps.last = props
    return <div data-testid="create-challenge-form" />
  },
}))
vi.mock('@/components/charts/LineMarksChart', () => ({ LineMarksChart: () => null }))
const toastInfo = vi.hoisted(() => vi.fn())
const search: { value: Record<string, string> } = { value: {} }
vi.mock('@tanstack/react-router', () => ({ useSearch: () => search.value }))
vi.mock('sonner', () => ({ toast: { success: vi.fn(), error: vi.fn(), info: toastInfo } }))

const changeFocus = vi.fn()
const pauseMutate = vi.fn()
const closeMutate = vi.fn()
const resumeMutate = vi.fn()
vi.mock('./profile/queries', () => ({
  useCampaignMutations: () => ({
    close: { mutate: closeMutate, isPending: false },
    pause: { mutate: pauseMutate, isPending: false },
    resume: { mutate: resumeMutate, isPending: false },
  }),
  useChangeFocus: () => ({ mutate: changeFocus, isPending: false }),
}))

const adopt = vi.fn()
const adoptState: { error: unknown } = { error: null }
const createArc = vi.fn()
const deleteArc = vi.fn()
const presets = {
  value: [
    { id: 'p1', title: 'Survivant', description: 'Tenir debout', steps: [{}, {}] },
    { id: 'p2', title: 'Tireur', steps: [{}] },
  ] as unknown[],
}
vi.mock('@/features/prestige/hooks/useArcs', () => ({
  useArcPresets: () => ({ data: { presets: presets.value, count: presets.value.length }, isLoading: false, isError: false }),
  useAdoptArcPreset: () => ({ mutate: adopt, isPending: false, error: adoptState.error, reset: vi.fn() }),
  useCreateArc: () => ({ mutate: createArc, isPending: false }),
  useDeleteArc: () => ({ mutate: deleteArc, isPending: false }),
}))

const enablePilot = vi.fn()
const disablePilot = vi.fn()
vi.mock('@/features/prestige/hooks/useChallenges', () => ({
  usePilotMode: () => ({ enable: { mutate: enablePilot, isPending: false }, disable: { mutate: disablePilot, isPending: false } }),
}))

import { AscensionProgresserTab } from './AscensionProgresserTab'

const objective = (source: string) => ({
  id: 'o1',
  label: 'Objectif',
  source,
  tier: 'normal',
  points: 60,
  value: 1,
  target: 2,
  direction: 'at_least' as const,
  pace: { state: 'open' as const, label: 'Sans échéance' },
})

const data = (over: Partial<AscensionProgress> = {}): AscensionProgress => ({
  focus: {
    id: 'camp-1',
    status: 'active',
    axis: { key: 'combat', label: 'Combat' },
    started_at: '2026-12-02T00:00:00Z',
    series: [0.6, 0.9, 1.1],
    start: 0.6,
    current: 1.1,
    target: { label: '1,4 arme lourde par match', value: 1.1, target: 1.4, direction: 'at_least' as const },
  },
  objectives: [objective('coach')],
  proposals: [],
  arc: undefined,
  ...over,
})

beforeEach(() => {
  cleanup()
  for (const fn of [changeFocus, closeMutate, pauseMutate, resumeMutate, adopt, createArc, deleteArc, enablePilot, disablePilot]) fn.mockClear()
  mockShellState.currentPlayer = { player_slug: 'demo-player', gamertag: 'DemoPlayer' }
  mockShellState.locale = 'fr'
  writable.value = true
  query.data = data()
  query.isLoading = false
  query.isError = false
})

describe('Changer de cap', () => {
  it('démarre l axe et la sélection choisis en un seul appel', () => {
    render(<AscensionProgresserTab />)
    fireEvent.click(screen.getByRole('button', { name: 'Changer de cap' }))
    const dialog = screen.getByRole('alertdialog')
    expect(within(dialog).getByText('Changer de cap')).toBeInTheDocument()
    fireEvent.change(within(dialog).getByLabelText('Dimension'), { target: { value: 'survival' } })
    fireEvent.change(within(dialog).getByLabelText('Périmètre des matchs'), { target: { value: 'ranked' } })
    fireEvent.click(within(dialog).getByRole('button', { name: 'Démarrer' }))
    expect(changeFocus).toHaveBeenCalledWith(
      { axis: 'survival', playlist_group: 'ranked' },
      expect.anything(),
    )
  })

  it('sans cap : « Choisir un cap » démarre sans rien abandonner', () => {
    query.data = data({ focus: undefined })
    render(<AscensionProgresserTab />)
    fireEvent.click(screen.getByRole('button', { name: 'Choisir un cap' }))
    const dialog = screen.getByRole('alertdialog')
    expect(within(dialog).getByText('Choisir un cap')).toBeInTheDocument()
    expect(within(dialog).queryByText('Changer de cap')).not.toBeInTheDocument()
    fireEvent.click(within(dialog).getByRole('button', { name: 'Démarrer' }))
    expect(changeFocus).toHaveBeenCalledWith(
      { axis: 'shooting', playlist_group: 'all' },
      expect.anything(),
    )
  })
})

describe('Pause du cap', () => {
  it('cap actif : « Mettre en pause » appelle la pause avec l identifiant du cap', () => {
    render(<AscensionProgresserTab />)
    expect(screen.queryByTestId('focus-paused')).not.toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Mettre en pause' }))
    expect(pauseMutate).toHaveBeenCalledWith('camp-1', expect.anything())
    expect(resumeMutate).not.toHaveBeenCalled()
  })

  it('cap en pause : mention « En pause » et bouton « Reprendre »', () => {
    query.data = data({ focus: { ...data().focus!, status: 'paused' } })
    render(<AscensionProgresserTab />)
    expect(screen.getByTestId('focus-paused')).toHaveTextContent('En pause')
    expect(screen.queryByRole('button', { name: 'Mettre en pause' })).not.toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Reprendre' }))
    expect(resumeMutate).toHaveBeenCalledWith('camp-1', expect.anything())
  })

  it('cap en pause : « Clore » reste disponible même quand la route du cap actif ne le rend plus', () => {
    query.data = data({ focus: { ...data().focus!, status: 'paused' } })
    render(<AscensionProgresserTab />)
    fireEvent.click(screen.getByRole('button', { name: 'Clore' }))
    fireEvent.click(within(screen.getByRole('alertdialog')).getByRole('button', { name: 'Clore' }))
    expect(closeMutate).toHaveBeenCalledWith('camp-1', expect.anything())
  })

  it('profil d un ami : ni pause ni reprise', () => {
    writable.value = false
    render(<AscensionProgresserTab />)
    expect(screen.queryByRole('button', { name: 'Mettre en pause' })).not.toBeInTheDocument()
  })
})

describe('Mode pilote', () => {
  it('éteint : l interrupteur active le mode', () => {
    render(<AscensionProgresserTab />)
    const toggle = screen.getByRole('switch', { name: 'Mode pilote' })
    expect(toggle).toHaveAttribute('aria-checked', 'false')
    fireEvent.click(toggle)
    expect(enablePilot).toHaveBeenCalledTimes(1)
    expect(disablePilot).not.toHaveBeenCalled()
  })

  it('allumé quand un objectif en cours vient du mode pilote : l interrupteur le désactive', () => {
    query.data = data({ objectives: [objective('pilot_mode')] })
    render(<AscensionProgresserTab />)
    const toggle = screen.getByRole('switch', { name: 'Mode pilote' })
    expect(toggle).toHaveAttribute('aria-checked', 'true')
    fireEvent.click(toggle)
    expect(disablePilot).not.toHaveBeenCalled()
    const dialog = screen.getByRole('alertdialog')
    expect(within(dialog).getByText('Désactiver le mode pilote ?')).toBeInTheDocument()
    fireEvent.click(within(dialog).getByRole('button', { name: 'Désactiver' }))
    expect(disablePilot).toHaveBeenCalledTimes(1)
    expect(enablePilot).not.toHaveBeenCalled()
  })

  it('la désactivation se refuse d un clic sur Annuler : rien n est archivé', () => {
    query.data = data({ objectives: [objective('pilot_mode')] })
    render(<AscensionProgresserTab />)
    fireEvent.click(screen.getByRole('switch', { name: 'Mode pilote' }))
    fireEvent.click(within(screen.getByRole('alertdialog')).getByRole('button', { name: 'Annuler' }))
    expect(disablePilot).not.toHaveBeenCalled()
  })

  it('activer sans rien créer dit pourquoi', () => {
    render(<AscensionProgresserTab />)
    fireEvent.click(screen.getByRole('switch', { name: 'Mode pilote' }))
    const options = enablePilot.mock.calls[0][1] as { onSuccess: (a: unknown) => void }
    options.onSuccess({ weekly_choices: [] })
    expect(toastInfo).toHaveBeenCalledWith(expect.stringContaining('objectif piloté quotidien et un objectif piloté hebdomadaire sont déjà en cours'))
    toastInfo.mockClear()
    options.onSuccess({ daily: { id: 'c1' }, weekly_choices: [] })
    expect(toastInfo).not.toHaveBeenCalled()
  })
})

describe('Arc', () => {
  it('sans arc : adopter un arc prédéfini choisi dans le catalogue', () => {
    render(<AscensionProgresserTab />)
    fireEvent.click(screen.getByRole('button', { name: 'Choisir un arc' }))
    const dialog = screen.getByRole('alertdialog')
    expect(within(dialog).getByText('Survivant')).toBeInTheDocument()
    expect(within(dialog).getByText('2 objectifs')).toBeInTheDocument()
    fireEvent.click(within(dialog).getByRole('radio', { name: /Tireur/ }))
    fireEvent.click(within(dialog).getByRole('button', { name: 'Adopter' }))
    expect(adopt).toHaveBeenCalledWith('p2', expect.anything())
  })

  it('sans arc : un refus d\'adoption (400) s\'écrit dans la fenêtre des arcs prédéfinis', () => {
    adoptState.error = Object.assign(new Error('refus'), { status: 400, code: 'invalid_input' })
    try {
      render(<AscensionProgresserTab />)
      fireEvent.click(screen.getByRole('button', { name: 'Choisir un arc' }))
      const dialog = screen.getByRole('alertdialog')
      expect(within(dialog).getByTestId('arc-adopt-error')).toHaveTextContent(/ne peut pas être adopté/)
    } finally {
      adoptState.error = null
    }
  })

  it('sans arc : créer un arc libre avec son titre et sa description', () => {
    render(<AscensionProgresserTab />)
    fireEvent.click(screen.getByRole('button', { name: 'Créer un arc' }))
    const dialog = screen.getByRole('alertdialog')
    fireEvent.click(within(dialog).getByRole('button', { name: "Créer l'arc" }))
    expect(createArc).not.toHaveBeenCalled()
    fireEvent.change(within(dialog).getByLabelText('Titre'), { target: { value: '  Mon arc ' } })
    fireEvent.change(within(dialog).getByLabelText('Description (optionnelle)'), { target: { value: 'Pour progresser' } })
    fireEvent.click(within(dialog).getByRole('button', { name: "Créer l'arc" }))
    expect(createArc).toHaveBeenCalledWith(
      { user_id: 'demo-player', title_slug: 'halo_infinite', title: 'Mon arc', description: 'Pour progresser' },
      expect.anything(),
    )
  })

  it('avec un arc en cours : ni choix ni création, mais l abandon', () => {
    query.data = data({ arc: { id: 'arc-9', label: 'Survivant', steps: [{ label: 'Étape', position: 1, status: 'current', progress: 0.5 }] } })
    render(<AscensionProgresserTab />)
    expect(screen.queryByRole('button', { name: 'Choisir un arc' })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Créer un arc' })).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: "Abandonner l'arc" })).toBeInTheDocument()
  })

  it('arc en cours : l abandon demande confirmation puis supprime l arc en abandonnant ses objectifs', () => {
    query.data = data({ arc: { id: 'arc-9', label: 'Survivant', steps: [{ label: 'Étape', position: 1, status: 'current', progress: 0.5 }] } })
    render(<AscensionProgresserTab />)
    fireEvent.click(screen.getByRole('button', { name: "Abandonner l'arc" }))
    const dialog = screen.getByRole('alertdialog')
    expect(deleteArc).not.toHaveBeenCalled()
    fireEvent.click(within(dialog).getByRole('button', { name: 'Annuler' }))
    expect(deleteArc).not.toHaveBeenCalled()
    fireEvent.click(screen.getByRole('button', { name: "Abandonner l'arc" }))
    fireEvent.click(within(screen.getByRole('alertdialog')).getByRole('button', { name: 'Abandonner' }))
    expect(deleteArc).toHaveBeenCalledWith({ id: 'arc-9', cascade: true }, expect.anything())
  })

  it('arc avec un objectif en cours : « garder les objectifs » détache au lieu d abandonner', () => {
    query.data = data({ arc: { id: 'arc-9', label: 'Survivant', steps: [{ label: 'Étape', position: 1, status: 'current', progress: 0.5 }] } })
    render(<AscensionProgresserTab />)
    fireEvent.click(screen.getByRole('button', { name: "Abandonner l'arc" }))
    const dialog = screen.getByRole('alertdialog')
    expect(within(dialog).getByRole('radio', { name: /Abandonner les objectifs de l'arc/ })).toBeChecked()
    fireEvent.click(within(dialog).getByRole('radio', { name: /Garder les objectifs/ }))
    fireEvent.click(within(dialog).getByRole('button', { name: 'Abandonner' }))
    expect(deleteArc).toHaveBeenCalledWith({ id: 'arc-9', cascade: false }, expect.anything())
  })

  it('arc libre sans étape : confirmation simple, pas de choix', () => {
    query.data = data({ arc: { id: 'arc-libre', label: 'Mon arc', steps: [] } })
    render(<AscensionProgresserTab />)
    fireEvent.click(screen.getByRole('button', { name: "Abandonner l'arc" }))
    expect(within(screen.getByRole('alertdialog')).queryByRole('radio')).not.toBeInTheDocument()
  })

  it('en anglais : le choix des objectifs est traduit', () => {
    mockShellState.locale = 'en'
    query.data = data({ arc: { id: 'arc-9', label: 'Survivor', steps: [{ label: 'Step', position: 1, status: 'current', progress: 0.5 }] } })
    render(<AscensionProgresserTab />)
    fireEvent.click(screen.getByRole('button', { name: 'Abandon the arc' }))
    expect(within(screen.getByRole('alertdialog')).getByRole('radio', { name: /Keep the objectives/ })).toBeInTheDocument()
  })

  it('arc libre sans étape : il s affiche, avec l abandon, et pas de choix ni de création', () => {
    query.data = data({ arc: { id: 'arc-libre', label: 'Mon arc', steps: [] } })
    render(<AscensionProgresserTab />)
    const card = screen.getByTestId('progresser-arc')
    expect(within(card).getByText('Mon arc')).toBeInTheDocument()
    expect(within(card).getByText('Arc sans étape')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Créer un arc' })).not.toBeInTheDocument()
    fireEvent.click(within(card).getByRole('button', { name: "Abandonner l'arc" }))
    fireEvent.click(within(screen.getByRole('alertdialog')).getByRole('button', { name: 'Abandonner' }))
    expect(deleteArc).toHaveBeenCalledWith({ id: 'arc-libre', cascade: true }, expect.anything())
  })

  it('profil d un ami : l arc en cours ne s abandonne pas', () => {
    writable.value = false
    query.data = data({ arc: { id: 'arc-9', label: 'Survivant', steps: [{ label: 'Étape', position: 1, status: 'current', progress: 0.5 }] } })
    render(<AscensionProgresserTab />)
    expect(screen.queryByRole('button', { name: "Abandonner l'arc" })).not.toBeInTheDocument()
  })

  it('en anglais : libellés de l abandon', () => {
    mockShellState.locale = 'en'
    query.data = data({ arc: { id: 'arc-9', label: 'Survivor', steps: [] } })
    render(<AscensionProgresserTab />)
    fireEvent.click(screen.getByRole('button', { name: 'Abandon the arc' }))
    expect(within(screen.getByRole('alertdialog')).getByRole('button', { name: 'Abandon' })).toBeInTheDocument()
    expect(screen.getByText('Arc with no step')).toBeInTheDocument()
  })
})

describe('Lecture seule et langue', () => {
  it('profil d un ami : aucune de ces actions', () => {
    writable.value = false
    render(<AscensionProgresserTab />)
    for (const name of ['Changer de cap', 'Choisir un arc', 'Créer un arc']) {
      expect(screen.queryByRole('button', { name })).not.toBeInTheDocument()
    }
    expect(screen.queryByRole('switch')).not.toBeInTheDocument()
  })

  it('en anglais : libellés des actions', () => {
    mockShellState.locale = 'en'
    render(<AscensionProgresserTab />)
    expect(screen.getByRole('button', { name: 'Change focus' })).toBeInTheDocument()
    expect(screen.getByRole('switch', { name: 'Pilot mode' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Choose an arc' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Create an arc' })).toBeInTheDocument()
  })
})

describe('Ajouter un objectif à l arc', () => {
  it('arc libre sans étape : l action devient l action principale et ouvre le formulaire rattaché à l arc', () => {
    query.data = data({ arc: { id: 'arc-libre', label: 'Mon arc', steps: [] } })
    render(<AscensionProgresserTab />)
    const card = screen.getByTestId('progresser-arc')
    expect(within(card).queryByTestId('create-challenge-form')).not.toBeInTheDocument()
    fireEvent.click(within(card).getByRole('button', { name: "Ajouter un objectif à l'arc" }))
    expect(within(card).getByTestId('create-challenge-form')).toBeInTheDocument()
    expect(formProps.last).toMatchObject({ userId: 'demo-player', titleSlug: 'halo_infinite', arcId: 'arc-libre', position: 1 })
    expect(within(card).queryByText('Arc sans étape')).not.toBeInTheDocument()
  })

  it('arc avec étapes : la nouvelle étape se place après les existantes', () => {
    query.data = data({
      arc: { id: 'arc-9', label: 'Survivant', steps: [{ label: 'A', position: 1, status: 'done', progress: 1 }, { label: 'B', position: 1, status: 'current', progress: 0.5 }] },
    })
    render(<AscensionProgresserTab />)
    fireEvent.click(screen.getByRole('button', { name: "Ajouter un objectif à l'arc" }))
    expect(formProps.last).toMatchObject({ arcId: 'arc-9', position: 2 })
  })

  it('la fin de la création et l annulation referment le formulaire', () => {
    query.data = data({ arc: { id: 'arc-libre', label: 'Mon arc', steps: [] } })
    render(<AscensionProgresserTab />)
    fireEvent.click(screen.getByRole('button', { name: "Ajouter un objectif à l'arc" }))
    act(() => (formProps.last!.onSuccess as () => void)())
    expect(screen.queryByTestId('create-challenge-form')).not.toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: "Ajouter un objectif à l'arc" }))
    act(() => (formProps.last!.onCancel as () => void)())
    expect(screen.queryByTestId('create-challenge-form')).not.toBeInTheDocument()
  })

  it('profil d un ami : pas d action', () => {
    writable.value = false
    query.data = data({ arc: { id: 'arc-libre', label: 'Mon arc', steps: [] } })
    render(<AscensionProgresserTab />)
    expect(screen.queryByRole('button', { name: "Ajouter un objectif à l'arc" })).not.toBeInTheDocument()
  })

  it('anglais : libellé du bouton', () => {
    mockShellState.locale = 'en'
    query.data = data({ arc: { id: 'arc-libre', label: 'My arc', steps: [] } })
    render(<AscensionProgresserTab />)
    expect(screen.getByRole('button', { name: 'Add an objective to the arc' })).toBeInTheDocument()
  })
})
