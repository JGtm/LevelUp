/**
 * TacticalPlanCard — LES REPEINTURES DU CALQUE : le calage du fond est lu UNE fois (même objet d'un rendu à
 * l'autre), donc la chaleur, les zones et les traits ne se repeignent que pour un changement réel.
 *
 * Le calage n'est pas remplacé par un double : c'est le vrai `useTacticalMapBackgroundFrame`, nourri par un
 * faux serveur. C'est ce qui compte — un double qui rend toujours le même objet cacherait le défaut (un cadre
 * neuf à chaque rendu repeignait le calque à chaque rendu React). `peindreLePlan` est moqué pour compter les peintures.
 *
 * Le banc tient l'état qui change (fond, zone choisie, zones nommées) : le rendu se fait UNE fois, un nouveau rendu
 * par le même fournisseur recréerait le cache des requêtes.
 */
import { useState } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { act, fireEvent, screen } from '@testing-library/react'

import { useMapViewPreferences } from '@/features/match-replay/settings/useMapViewPreferences'
import type { TacticalRaster } from '@/lib/api/types'
import { renderWithProviders } from '@/test/render-utils'

import { getTacticalText } from './i18n'
import { peindreLePlan } from './planPaint'
import { ZONES_A_HAUTEUR } from './test/reliefPlan'
import { TacticalPlanCard } from './TacticalPlanCard'
import { REGLAGES } from './test/reglages'
import { CADRE_STANDARD, MENU_CARTES_VIDE } from './test/cadre'

const get = vi.hoisted(() => vi.fn())
vi.mock('@/lib/api/client', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@/lib/api/client')>()
  return { ...actual, api: { ...actual.api, get: (path: string) => get(path) } }
})
vi.mock('./planPaint', () => ({ peindreLePlan: vi.fn() }))
// Le rognage des zones a son propre test (`planPaint`, `useRognageDesZones`) : ici, une carte sans vue plan à appliquer.
vi.mock('./useRognageDesZones', () => {
  const sansRognage = { pret: true, rognage: null }
  return { useRognageDesZones: () => sansRognage }
})
vi.mock('./queries', async (importOriginal) => ({
  ...(await importOriginal<typeof import('./queries')>()),
  useTacticalMapBackgroundImage: () => ({ url: 'blob:fond', variante: 'plan', pending: false }),
}))

const t = getTacticalText('fr')

/** Le calage du fond : 100 x 50 m, le rectangle que couvrent les bornes de la lecture. */
const SIDECAR = {
  calibration: { metersPerPixel: 1, originX: 0, originY: 50, widthPx: 100, heightPx: 50, convention: 'test' },
  planImage: 'plan.webp',
}

const LECTURE: TacticalRaster = {
  map_id: 'streets',
  question: 'morts',
  qui: 'moi',
  bornes: { min_x: 0, max_x: 100, min_y: 0, max_y: 50, valide: true },
  pas_m: 10,
  echelle: { p50: 1, p95: 5, borne: 5, n_cellules: 1, symetrique: false },
  cellules: [{ col: 2, lig: 1, valeur: 3, brut: 3, matchs: 4, matchs_victoire: 2, matchs_defaite: 2, centre_x: 25, centre_y: 15 }],
  grappes: [],
  matchs_filtres: 50,
  matchs_retenus: 45,
  matchs_victoire: 20,
  matchs_defaite: 25,
  matchs_en_attente: 0,
  points_ignores: 0,
  zones: ZONES_A_HAUTEUR,
}


/** Le plan et de quoi faire changer, un par un, le fond, la zone choisie et les zones nommées. */
function Banc() {
  const { setBackgroundStyle } = useMapViewPreferences('streets')
  const [selected, setSelected] = useState<{ col: number; row: number } | null>(null)
  const [zonesVisibles, setZonesVisibles] = useState(true)
  return (
    <>
      <button onClick={() => setBackgroundStyle('rendu')}>fond-rendu</button>
      <button onClick={() => setBackgroundStyle('plan')}>fond-plan</button>
      <button onClick={() => setSelected({ col: 2, row: 1 })}>zone</button>
      <button onClick={() => setZonesVisibles(false)}>zones-off</button>
      <TacticalPlanCard
        cadre={CADRE_STANDARD}
        menuCartes={MENU_CARTES_VIDE}
        t={t}
        locale="fr"
        playerSlug="JGtm"
        mapId="streets"
        titre="Ruelles"
        question="morts"
        lecture={LECTURE}
        etat="pret"
        inconnus={null}
        etiquette={null}
        reglages={{ ...REGLAGES, zonesVisibles }}
        selected={selected}
        onPointSelect={() => {}}
        contributions={[]}
        survol={null}
        onSurvol={() => {}}
        choisie={null}
        onChoisir={() => {}}
      />
    </>
  )
}

const contexteFactice = { clearRect: vi.fn(), drawImage: vi.fn(), strokeRect: vi.fn(), beginPath: vi.fn(), arc: vi.fn(), stroke: vi.fn() } as unknown as CanvasRenderingContext2D

const peintures = () => vi.mocked(peindreLePlan).mock.calls.length

/** Laisse les requêtes et les rendus qui en découlent se poser : le compteur ne bouge plus. */
async function poser() {
  let avant = -1
  for (let tour = 0; tour < 20 && avant !== peintures(); tour++) {
    avant = peintures()
    await act(async () => {
      await new Promise((resolve) => setTimeout(resolve, 15))
    })
  }
}

beforeEach(() => {
  window.localStorage.clear()
  get.mockReset().mockResolvedValue(SIDECAR)
  vi.spyOn(HTMLCanvasElement.prototype, 'clientWidth', 'get').mockReturnValue(200)
  vi.spyOn(HTMLCanvasElement.prototype, 'clientHeight', 'get').mockReturnValue(100)
  vi.spyOn(HTMLCanvasElement.prototype, 'getContext').mockReturnValue(contexteFactice as never)
})

afterEach(() => {
  vi.restoreAllMocks()
  vi.mocked(peindreLePlan).mockClear()
})

describe('TacticalPlanCard — repeintures du calque', () => {
  it('passer du Rendu au Plan, et inversement, ne repeint rien', async () => {
    renderWithProviders(<Banc />)
    await poser()
    // Le plan est bien peint (un plan vide ne repeindrait rien : le test ne prouverait rien).
    expect(screen.getByTestId('tactical-plan-canvas')).toBeInTheDocument()
    expect(peintures()).toBeGreaterThan(0)
    const avant = peintures()
    fireEvent.click(screen.getByText('fond-rendu'))
    await poser()
    fireEvent.click(screen.getByText('fond-plan'))
    await poser()
    expect(peintures() - avant).toBe(0)
  })

  it('un changement réel repeint UNE fois : la zone choisie, puis les zones nommées', async () => {
    renderWithProviders(<Banc />)
    await poser()
    // Le plan est bien peint (un plan vide ne repeindrait rien : le test ne prouverait rien).
    expect(screen.getByTestId('tactical-plan-canvas')).toBeInTheDocument()
    let avant = peintures()
    fireEvent.click(screen.getByText('zone'))
    await poser()
    expect(peintures() - avant).toBe(1)
    avant = peintures()
    fireEvent.click(screen.getByText('zones-off'))
    await poser()
    expect(peintures() - avant).toBe(1)
  })

  it('le calage est lu en une seule requête, quel que soit le nombre de rendus', async () => {
    renderWithProviders(<Banc />)
    await poser()
    // Le plan est bien peint (un plan vide ne repeindrait rien : le test ne prouverait rien).
    expect(screen.getByTestId('tactical-plan-canvas')).toBeInTheDocument()
    fireEvent.click(screen.getByText('fond-rendu'))
    await poser()
    const lectures = get.mock.calls.filter(([chemin]) => String(chemin).includes('/background'))
    expect(lectures).toHaveLength(1)
  })

  it('le zoom n’est pas remis à zéro par un changement de fond', async () => {
    renderWithProviders(<Banc />)
    await poser()
    // Le plan est bien peint (un plan vide ne repeindrait rien : le test ne prouverait rien).
    expect(screen.getByTestId('tactical-plan-canvas')).toBeInTheDocument()
    const cadrage = screen.getByRole('group', { name: 'Cadrage de la carte' })
    fireEvent.click(screen.getByRole('button', { name: /^Grossir/ }))
    await poser()
    const niveau = cadrage.textContent
    expect(niveau).toContain('1,5x')
    fireEvent.click(screen.getByText('fond-rendu'))
    await poser()
    fireEvent.click(screen.getByText('fond-plan'))
    await poser()
    expect(cadrage.textContent).toBe(niveau)
  })
})
