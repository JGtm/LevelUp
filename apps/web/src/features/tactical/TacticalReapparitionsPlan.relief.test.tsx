/**
 * TacticalReapparitionsPlan — le fond Relief et la coupe par étage sur le plan de la lecture « Réapparitions
 * adverses » (item D.4 du plan du fond Relief) : les MÊMES commandes que le plan de placement, et les zones nommées
 * (teinte et étiquettes) sont le second calque qui porte une hauteur — la coupe les filtre.
 *
 * La couche des zones est remplacée par un double qui expose la liste qu'elle reçoit ; les fichiers du relief et le
 * calculateur le sont aussi (la décision se teste, pas le calcul).
 */
import { fireEvent, screen, within } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import type { TacticalRaster } from '@/lib/api/types'
import { normalizeCalloutZones } from '@/lib/replay/calloutsPaint'
import { renderWithProviders } from '@/test/render-utils'

import { getTacticalText } from './i18n'
import { canvasDuRelief, donneesDuRelief, rendreLaDemande, sidecarDuRelief, ZONES_A_HAUTEUR } from './test/reliefPlan'
import { TacticalReapparitionsPlan } from './TacticalReapparitionsPlan'
import { AvecReglages } from './test/AvecReglages'
import { groupe, ouvrirLePanneau } from './test/panneau'
import { CADRE_STANDARD, MENU_CARTES_VIDE } from './test/cadre'

const FOND = { originX: 0, originY: 1, widthM: 4, heightM: 1 }
const mocks = vi.hoisted(() => ({
  sidecar: { value: undefined as unknown },
  files: vi.fn(),
  render: vi.fn(),
}))

vi.mock('./useHauteurDuPlan', () => ({ useHauteurDuPlan: () => 500 }))
vi.mock('./queries', async (importOriginal) => {
  const actual = await importOriginal<typeof import('./queries')>()
  return {
    ...actual,
    useTacticalMapBackgroundFrame: () => FOND,
    useTacticalMapBackgroundImage: () => ({ url: 'blob:fond-plan', variante: 'plan' as const, pending: false }),
    useTacticalMapPlanImage: () => ({ planImage: 'plan.webp', pending: false }),
    useTacticalMapBackgroundSidecarQuery: () => ({ data: mocks.sidecar.value, isPending: false }),
  }
})
vi.mock('./queriesRelief', async (importOriginal) => ({
  ...(await importOriginal<typeof import('./queriesRelief')>()),
  useTacticalBackgroundElement: () => ({ element: 'image-du-fond', failed: false }),
}))
vi.mock('./TacticalReapparitionsZones', () => ({
  TacticalReapparitionsZones: ({ zones }: { zones: readonly { volumeIndex: number }[] }) => (
    <div data-testid="zones-recues">{zones.map((z) => z.volumeIndex).join(',')}</div>
  ),
}))
vi.mock('@/lib/replay/reliefQueries', () => ({ useReliefFiles: mocks.files }))
vi.mock('@/lib/replay/useReliefRender', () => ({ useReliefRender: mocks.render }))
vi.mock('@/lib/replay/useReliefInks', () => ({ useReliefInks: () => ({ base: '#6b7078', outline: '#ffffff' }) }))
vi.mock('@/lib/replay/relief/reliefBackground', () => ({
  ReliefCanvases: class {
    reliefImage = () => canvasDuRelief()
    maskedImage = () => canvasDuRelief()
  },
}))

const t = getTacticalText('fr')

const LECTURE: TacticalRaster = {
  map_id: 'streets',
  question: 'morts',
  qui: 'moi',
  bornes: { min_x: 0, max_x: 4, min_y: 0, max_y: 1, valide: true },
  pas_m: 1,
  echelle: { p50: 1, p95: 5, borne: 5, n_cellules: 1, symetrique: false },
  cellules: [],
  grappes: [],
  matchs_filtres: 50,
  matchs_retenus: 45,
  matchs_victoire: 20,
  matchs_defaite: 25,
  matchs_en_attente: 0,
  points_ignores: 0,
}

const ZONES = normalizeCalloutZones(ZONES_A_HAUTEUR)

function carte(relief: boolean) {
  mocks.sidecar.value = sidecarDuRelief(relief)
  mocks.files.mockReturnValue({ data: relief ? donneesDuRelief() : null, blob: relief ? new Blob() : null, loading: false, error: null })
}

const PROPOSEES = [
  { volumeIndex: 1, nom: 'Base' },
  { volumeIndex: 2, nom: 'Pont' },
]

function rendre(choisie: number | null = null) {
  return renderWithProviders(
    <AvecReglages>
      {(r) => (
    <TacticalReapparitionsPlan
      cadrePage={CADRE_STANDARD}
      menuCartes={MENU_CARTES_VIDE}
      t={t}
      locale="fr"
      playerSlug="JGtm"
      mapId="streets"
      titre="Ruelles"
      lecture={LECTURE}
      etat="pret"
      inconnus={null}
      modele={null}
      zones={ZONES}
      reglages={r}
      zonesProposees={PROPOSEES}
      choisie={choisie}
      onChoisir={() => {}}
      plan={{ href: null, decide: true }}
    />
      )}
    </AvecReglages>,
  )
}

const zonesRecues = () => screen.getByTestId('zones-recues').textContent

beforeEach(() => {
  window.localStorage.clear()
  mocks.files.mockReset()
  mocks.render.mockReset().mockImplementation((_data, _blob, request) => rendreLaDemande(request))
  carte(true)
  vi.spyOn(HTMLCanvasElement.prototype, 'getContext').mockReturnValue({ clearRect: vi.fn(), drawImage: vi.fn() } as never)
})

afterEach(() => vi.restoreAllMocks())

describe('TacticalReapparitionsPlan — le fond Relief et la coupe par étage', () => {
  it('le panneau pose les deux commandes du fond : Plan, Rendu, Relief, et étage', () => {
    rendre()
    expect(within(ouvrirLePanneau().getByRole('radiogroup', { name: 'Fond' })).getAllByRole('radio').map((b) => b.textContent)).toEqual(['Plan', 'Rendu', 'Relief'])
    expect(screen.queryByTestId('tactical-plan-traits')).toBeNull()
    expect(ouvrirLePanneau().getByRole('radiogroup', { name: 'Étage' })).toBeInTheDocument()
  })

  it('« Tout » : toutes les zones nommées sont à la couche', () => {
    rendre()
    expect(zonesRecues()).toBe('1,2')
  })

  it('un étage ne laisse à la couche que les zones dont la tranche de hauteur croise sa bande', () => {
    rendre()
    fireEvent.click(groupe('Étage').getByRole('radio', { name: 'Bas' }))
    expect(zonesRecues()).toBe('1')
    fireEvent.click(groupe('Étage').getByRole('radio', { name: 'Étage 2' }))
    expect(zonesRecues()).toBe('2')
  })

  it('une coupe active se voit panneau fermé : la pastille de l’étage est sur le plan', () => {
    rendre()
    expect(screen.queryByTestId('tactical-plan-etage-actif')).toBeNull()
    fireEvent.click(groupe('Étage').getByRole('radio', { name: 'Étage 2' }))
    expect(screen.getByTestId('tactical-plan-etage-actif')).toHaveTextContent('Étage : Étage 2')
  })

  it('la coupe module le fond : la toile du relief remplace l’image', () => {
    rendre()
    fireEvent.click(groupe('Étage').getByRole('radio', { name: 'Étage 1' }))
    expect(screen.getByTestId('tactical-plan-surface')).toBeInTheDocument()
  })

  describe('la zone tenue choisie que la coupe retire du plan', () => {
    const liste = () => ouvrirLePanneau().getByLabelText('Zone tenue') as HTMLSelectElement
    const optionsDeLaListe = () => within(liste()).getAllByRole('option').map((o) => o.textContent)
    const ligne = () => liste().closest('[data-setting]') as HTMLElement

    it('sans coupe, aucune zone n’est dite hors de l’étage', () => {
      rendre(1)
      expect(optionsDeLaListe()).toEqual(['Aucune', 'Base', 'Pont'])
      expect(liste().value).toBe('1')
      expect(ligne()).toHaveAttribute('title', t.settings.hints.held)
    })

    it('la coupe retire la zone choisie : la liste la dit hors de l’étage, avec son explication, sans défaire le choix', () => {
      rendre(1)
      fireEvent.click(groupe('Étage').getByRole('radio', { name: 'Étage 2' }))
      expect(zonesRecues()).toBe('2')
      expect(optionsDeLaListe()).toEqual(['Aucune', t.reappHeldOffFloor('Base'), 'Pont'])
      expect(liste().value).toBe('1')
      expect(ligne()).toHaveAttribute('title', t.reappHeldOffFloorHint)
    })

    it('une zone choisie qui reste sur l’étage n’est pas annoncée hors de l’étage', () => {
      rendre(2)
      fireEvent.click(groupe('Étage').getByRole('radio', { name: 'Étage 2' }))
      expect(ligne()).toHaveAttribute('title', t.settings.hints.held)
    })

    it('lever la coupe rend la zone : la mention disparaît', () => {
      rendre(1)
      fireEvent.click(groupe('Étage').getByRole('radio', { name: 'Étage 2' }))
      fireEvent.click(groupe('Étage').getByRole('radio', { name: 'Tout' }))
      expect(optionsDeLaListe()).toEqual(['Aucune', 'Base', 'Pont'])
      expect(ligne()).toHaveAttribute('title', t.settings.hints.held)
    })
  })

  it('carte sans relief : le fond Relief est proposé grisé, l’étage est grisé avec sa raison, les zones restent entières', () => {
    carte(false)
    rendre()
    expect(screen.queryByTestId('tactical-plan-traits')).toBeNull()
    expect(groupe('Fond').getByRole('radio', { name: 'Relief' })).toHaveAttribute('aria-disabled', 'true')
    const etage = ouvrirLePanneau().getByRole('radiogroup', { name: 'Étage' }).closest('[data-setting]') as HTMLElement
    expect(etage).toHaveAttribute('aria-disabled', 'true')
    expect(etage).toHaveAttribute('title', t.settings.reasons.noMesh)
    expect(zonesRecues()).toBe('1,2')
  })
})
