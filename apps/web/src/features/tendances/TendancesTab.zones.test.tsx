/**
 * La carte « Zones touchées » dans la page : l'arme choisie (liste « Arme ») part dans le corps de la
 * requête (`zones_weapon`), la page reste affichée pendant la relecture, et la clé de requête porte l'arme.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, screen, waitFor } from '@testing-library/react'

import { queryKeys } from '@/lib/query/keys'
import { useAppShellStore } from '@/stores/appShellStore'
import { renderWithProviders } from '@/test/render-utils'

import { response } from './tendances.fixture'
import { TendancesTab } from './TendancesTab'
import { weaponRows } from './tendancesWeaponPrecision.fixture'
import { weaponZones } from './tendancesZones.fixture'

vi.mock('echarts-for-react', () => ({
  default: ({ option }: { option: unknown }) => (
    <div data-testid="echarts-stub">{JSON.stringify(option)}</div>
  ),
}))

vi.mock('@tanstack/react-router', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@tanstack/react-router')>()
  return { ...actual, useParams: () => ({ playerSlug: 'jgtm' }) }
})

const post = vi.fn()
const get = vi.fn()
vi.mock('@/lib/api/client', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@/lib/api/client')>()
  return {
    ...actual,
    api: {
      ...actual.api,
      post: (...args: unknown[]) => post(...args),
      get: (...args: unknown[]) => get(...args),
    },
  }
})

const page = (selected: string) =>
  response({
    weapon_precision: { rows: weaponRows() },
    weapon_zones: weaponZones({ selected_weapon_id: selected }),
  })

beforeEach(() => {
  post.mockReset()
  get.mockReset()
  get.mockResolvedValue({ title_slug: 'halo_infinite', schema_version: 1, locale: 'fr', fields: {} })
  post.mockImplementation(async (_path: string, body: { zones_weapon?: string }) => page(body.zones_weapon ?? ''))
  useAppShellStore.setState({ locale: 'fr', currentTitleSlug: 'halo_infinite', isBootstrapped: true })
})
afterEach(() => useAppShellStore.setState({ locale: 'fr' }))

describe('TendancesTab : arme de la carte « Zones touchées »', () => {
  it('premier chargement : pas de zones_weapon (Toutes armes)', async () => {
    renderWithProviders(<TendancesTab />)
    await screen.findByTestId('tendances-zones')
    expect(post.mock.calls[0][1]).toEqual({ view: 'solo', game_type: '', locale: 'fr' })
  })

  it('choisir une arme refait la requête avec zones_weapon ; la page reste affichée', async () => {
    renderWithProviders(<TendancesTab />)
    await screen.findByTestId('tendances-zones')
    fireEvent.change(screen.getByLabelText('Arme'), { target: { value: 'br75' } })
    await waitFor(() => expect(post).toHaveBeenCalledTimes(2))
    expect(post.mock.calls[1][1]).toEqual({ view: 'solo', game_type: '', locale: 'fr', zones_weapon: 'br75' })
    expect(screen.getByTestId('tendances-zones')).toBeInTheDocument()
    expect(screen.queryByTestId('tendances-loading')).toBeNull()
    await waitFor(() => expect((screen.getByLabelText('Arme') as HTMLSelectElement).value).toBe('br75'))
  })

  it('pendant la relecture, la liste et la grille restent sur l ancienne arme jusqu à la réponse', async () => {
    renderWithProviders(<TendancesTab />)
    await screen.findByTestId('tendances-zones')
    let answer: (value: unknown) => void = () => {}
    post.mockImplementationOnce(() => new Promise((resolve) => (answer = resolve)))
    fireEvent.change(screen.getByLabelText('Arme'), { target: { value: 'br75' } })
    await waitFor(() => expect(post).toHaveBeenCalledTimes(2))
    // La grille affichée est celle de « Toutes armes » : la liste ne doit pas nommer la nouvelle arme.
    expect((screen.getByLabelText('Arme') as HTMLSelectElement).value).toBe('')
    answer(page('br75'))
    await waitFor(() => expect((screen.getByLabelText('Arme') as HTMLSelectElement).value).toBe('br75'))
  })

  it('revenir à « Toutes armes » retire zones_weapon du corps', async () => {
    renderWithProviders(<TendancesTab />)
    await screen.findByTestId('tendances-zones')
    fireEvent.change(screen.getByLabelText('Arme'), { target: { value: 'br75' } })
    await waitFor(() => expect(post).toHaveBeenCalledTimes(2))
    fireEvent.change(screen.getByLabelText('Arme'), { target: { value: '' } })
    await waitFor(() => expect(post).toHaveBeenCalledTimes(3))
    expect(post.mock.calls[2][1]).toEqual({ view: 'solo', game_type: '', locale: 'fr' })
  })
})

describe('TendancesTab : arme périmée', () => {
  it('une arme absente de la liste servie : une requête de plus sans zones_weapon, puis plus rien', async () => {
    // Le serveur recopie l'arme demandée et ne la liste pas (huit lignes vides).
    post.mockImplementation(async (_p: string, body: { zones_weapon?: string }) =>
      body.zones_weapon === 'br75'
        ? response({
            weapon_precision: { rows: weaponRows() },
            weapon_zones: weaponZones({
              selected_weapon_id: 'br75',
              weapons: [{ weapon_id: '', label: 'Toutes armes' }],
            }),
          })
        : page(''),
    )
    renderWithProviders(<TendancesTab />)
    await screen.findByTestId('tendances-zones')
    fireEvent.change(screen.getByLabelText('Arme'), { target: { value: 'br75' } })
    await waitFor(() => expect(post).toHaveBeenCalledTimes(3))
    expect(post.mock.calls[2][1]).toEqual({ view: 'solo', game_type: '', locale: 'fr' })
    await waitFor(() => expect((screen.getByLabelText('Arme') as HTMLSelectElement).value).toBe(''))
    await new Promise((r) => setTimeout(r, 50))
    expect(post).toHaveBeenCalledTimes(3)
  })

  it('changer le type de partie remet « Toutes armes »', async () => {
    renderWithProviders(<TendancesTab />)
    await screen.findByTestId('tendances-zones')
    fireEvent.change(screen.getByLabelText('Arme'), { target: { value: 'br75' } })
    await waitFor(() => expect(post).toHaveBeenCalledTimes(2))
    const select = screen.getAllByRole('combobox').find((el) => el !== screen.getByLabelText('Arme'))
    expect(select).toBeDefined()
    const option = Array.from((select as HTMLSelectElement).options).find((o) => o.value !== '')
    if (!option) throw new Error('aucun type de partie proposé')
    fireEvent.change(select as HTMLSelectElement, { target: { value: option.value } })
    await waitFor(() => expect(post).toHaveBeenCalledTimes(3))
    expect(post.mock.calls[2][1]).toEqual(expect.objectContaining({ game_type: option.value }))
    expect(post.mock.calls[2][1]).not.toHaveProperty('zones_weapon')
  })
})

describe('clé de requête : segment de l arme', () => {
  const cle = (arme: string, vue = 'solo') =>
    queryKeys.trends('jgtm', 'halo_infinite', vue, '', 'fr', '', false, arme)

  it('une autre arme est une autre clé ; Toutes armes est le segment vide, en dernier', () => {
    expect(cle('br75')).not.toEqual(cle(''))
    expect(cle('br75')).toEqual(cle('br75'))
    expect(cle('br75').at(-1)).toBe('br75')
    expect(cle('')[2]).toBe('halo_infinite')
  })
})
