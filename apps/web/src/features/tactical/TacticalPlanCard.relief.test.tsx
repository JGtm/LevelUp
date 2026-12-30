/**
 * TacticalPlanCard — le fond Relief, ses traits et la coupe par étage (item D.4 du plan du fond Relief).
 *
 * Ce que ces tests cadenassent : le fond du panneau des réglages à trois valeurs (Plan, Rendu, Relief) qui écrit la préférence du
 * rejeu ; les traits du relief retenus PAR FOND ; l'étage (rangs, sans unité) ; la coupe appliquée au fond (la toile du relief
 * remplace l'`<img>`) et aux zones nommées SEULES (liste fermée) ; l'infobulle des calques entiers ; la carte sans maillage (la
 * ligne d'étage grisée, avec sa raison) ; le repli sur le plan, journalisé.
 *
 * Les fichiers du relief et le calculateur sont remplacés par des doubles (les décisions se testent, pas le calcul) ;
 * `peindreLePlan` est moqué pour lire ce que le plan donne au peintre (zones filtrées, traits).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, screen, within } from '@testing-library/react'

import type { TacticalRaster } from '@/lib/api/types'
import { RELIEF_VIEW_TEXT } from '@/components/map-relief/text'
import { renderWithProviders } from '@/test/render-utils'

import { getTacticalText } from './i18n'
import { peindreLePlan } from './planPaint'
import { canvasDuRelief, donneesDuRelief, rendreLaDemande, sidecarDuRelief, ZONES_A_HAUTEUR } from './test/reliefPlan'
import { TacticalPlanCard, type ReglagesDuPlan } from './TacticalPlanCard'
import { groupe, ouvrirLePanneau } from './test/panneau'
import { AvecReglages } from './test/AvecReglages'
import { REGLAGES } from './test/reglages'
import { CADRE_STANDARD, MENU_CARTES_VIDE } from './test/cadre'

const mocks = vi.hoisted(() => ({
  sidecar: { value: undefined as unknown },
  files: vi.fn(),
  render: vi.fn(),
  /** Le fond de base posé (l'image qui se télécharge) et son décodage : par défaut, là et décodé. */
  image: vi.fn(),
  base: vi.fn(),
}))

vi.mock('./planPaint', () => ({ peindreLePlan: vi.fn() }))
// Le rognage des zones a son propre test (`planPaint`, `useRognageDesZones`) : ici, une carte sans vue plan à appliquer.
vi.mock('./useRognageDesZones', () => {
  const sansRognage = { pret: true, rognage: null }
  return { useRognageDesZones: () => sansRognage }
})
vi.mock('./queries', async (importOriginal) => {
  const actual = await importOriginal<typeof import('./queries')>()
  return {
    ...actual,
    useTacticalMapBackgroundFrame: () => null,
    useTacticalMapBackgroundImage: () => mocks.image(),
    useTacticalMapPlanImage: () => ({ planImage: 'plan.webp', pending: false }),
    useTacticalMapBackgroundSidecarQuery: () => ({ data: mocks.sidecar.value, isPending: false }),
  }
})
vi.mock('./queriesRelief', async (importOriginal) => ({
  ...(await importOriginal<typeof import('./queriesRelief')>()),
  useTacticalBackgroundElement: () => mocks.base(),
}))
vi.mock('@/lib/replay/reliefQueries', () => ({ useReliefFiles: mocks.files }))
vi.mock('@/lib/replay/useReliefRender', () => ({ useReliefRender: mocks.render }))
// Les jetons ne se résolvent pas sans feuille de style : des encres fixes suffisent à ce que les traits se composent.
vi.mock('@/lib/replay/useReliefInks', () => ({ useReliefInks: () => ({ base: '#6b7078', outline: '#ffffff' }) }))
vi.mock('@/lib/replay/relief/reliefBackground', () => ({
  ReliefCanvases: class {
    reliefImage = () => canvasDuRelief()
    maskedImage = () => canvasDuRelief()
  },
}))

const t = getTacticalText('fr')
const T = RELIEF_VIEW_TEXT.fr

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


/** La carte porte un relief (`relief`) et ses données (`donnees`), ou aucun. */
function carte({ relief = true, donnees = donneesDuRelief() as ReturnType<typeof donneesDuRelief> | null, error = null as unknown } = {}) {
  mocks.sidecar.value = sidecarDuRelief(relief)
  mocks.files.mockReturnValue({ data: relief ? donnees : null, blob: relief && donnees ? new Blob() : null, loading: false, error })
}

function rendre(reglages: ReglagesDuPlan = REGLAGES) {
  return renderWithProviders(
    <AvecReglages base={reglages}>
      {(r) => (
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
      reglages={r}
      selected={null}
      onPointSelect={() => {}}
      contributions={[]}
      survol={null}
      onSurvol={() => {}}
      choisie={null}
      onChoisir={() => {}}
    />
      )}
    </AvecReglages>,
  )
}

const contexteFactice = { clearRect: vi.fn(), drawImage: vi.fn(), strokeRect: vi.fn() } as unknown as CanvasRenderingContext2D

/** Ce que le plan a donné au peintre à son dernier tracé. */
function dernierePeinture() {
  const peinture = vi.mocked(peindreLePlan).mock.calls.at(-1)?.[3]
  if (!peinture) throw new Error('le plan n’a rien peint')
  return peinture
}
/** La ligne d'étage du panneau ouvert : grisée, avec sa raison, quand la carte n'a pas de maillage. */
const ligneDEtage = () => ouvrirLePanneau().getByRole('radiogroup', { name: 'Étage' }).closest('[data-setting]') as HTMLElement
const volumesPeints = () => dernierePeinture().zones.map((z) => z.volumeIndex)

beforeEach(() => {
  window.localStorage.clear()
  mocks.files.mockReset()
  mocks.image.mockReset().mockReturnValue({ url: 'blob:fond-plan', variante: 'plan', pending: false })
  mocks.base.mockReset().mockReturnValue({ element: 'image-du-fond', failed: false })
  mocks.render.mockReset().mockImplementation((_data, _blob, request) => rendreLaDemande(request))
  carte()
  vi.spyOn(HTMLCanvasElement.prototype, 'clientWidth', 'get').mockReturnValue(200)
  vi.spyOn(HTMLCanvasElement.prototype, 'clientHeight', 'get').mockReturnValue(100)
  vi.spyOn(HTMLCanvasElement.prototype, 'getContext').mockReturnValue(contexteFactice as never)
})

afterEach(() => {
  vi.restoreAllMocks()
  vi.mocked(peindreLePlan).mockClear()
})

describe('le fond du panneau des réglages', () => {
  const radios = () => groupe('Fond').getAllByRole('radio')

  it('propose Plan, Rendu, Relief, avec le plan retenu par défaut', () => {
    rendre()
    expect(radios().map((b) => b.textContent)).toEqual(['Plan', 'Rendu', 'Relief'])
    expect(groupe('Fond').getByRole('radio', { name: 'Plan' })).toHaveAttribute('aria-checked', 'true')
  })

  it('choisir le Relief l’écrit dans la préférence du rejeu et pose la toile du relief à la place de l’image', () => {
    rendre()
    expect(screen.queryByTestId('tactical-plan-surface')).toBeNull()
    fireEvent.click(groupe('Fond').getByRole('radio', { name: 'Relief' }))
    expect(window.localStorage.getItem('replay-background-style')).toBe('relief')
    expect(screen.getByTestId('tactical-plan-surface')).toBeInTheDocument()
    // L'image reste montée (pas de clignotement) mais invisible : le relief la remplace, il ne s'y superpose pas.
    expect(screen.getByTestId('tactical-plan-frame').querySelector('img')).toHaveStyle({ visibility: 'hidden' })
  })

  it('l’infobulle de « Relief » dit la part tirée du maillage (D-16)', () => {
    rendre()
    expect(groupe('Fond').getByRole('radio', { name: 'Relief' }).title).toContain('46 % de la carte')
  })

  it('carte sans relief : « Relief » reste proposé, grisé, avec sa raison, et l’étage est grisé aussi', () => {
    carte({ relief: false })
    rendre()
    const relief = groupe('Fond').getByRole('radio', { name: 'Relief' })
    expect(relief).toHaveAttribute('aria-disabled', 'true')
    expect(relief.title).toBe(t.settings.reasons.noRelief)
    expect(screen.queryByTestId('tactical-plan-traits')).toBeNull()
    expect(ligneDEtage()).toHaveAttribute('aria-disabled', 'true')
    expect(ligneDEtage()).toHaveAttribute('title', t.settings.reasons.noMesh)
  })
})

describe('le fond du panneau des réglages — Satellite à la place du Rendu', () => {
  const radios = () => groupe('Fond').getAllByRole('radio')
  /** La carte annonce l'image satellite dans son calage servi : aucune lecture de capacité n'y entre. */
  const carteAvecSatellite = () => {
    carte()
    mocks.sidecar.value = { ...(mocks.sidecar.value as object), vue3dImage: 'streets.vue3d.webp' }
  }

  it('annoncé : Plan, Satellite, Relief, jamais Rendu', () => {
    carteAvecSatellite()
    rendre()
    expect(radios().map((b) => b.textContent)).toEqual(['Plan', 'Satellite', 'Relief'])
    expect(screen.queryByRole('radio', { name: 'Rendu' })).toBeNull()
  })

  it('non annoncé : Plan, Rendu, Relief, jamais Satellite', () => {
    rendre()
    expect(radios().map((b) => b.textContent)).toEqual(['Plan', 'Rendu', 'Relief'])
    expect(screen.queryByRole('radio', { name: 'Satellite' })).toBeNull()
  })

  it.each(['rendu', 'vue3d'])('préférence « %s » et Satellite annoncé : Satellite est le fond retenu', (pref) => {
    window.localStorage.setItem('replay-background-style', pref)
    carteAvecSatellite()
    rendre()
    expect(groupe('Fond').getByRole('radio', { name: 'Satellite' })).toHaveAttribute('aria-checked', 'true')
  })

  it.each(['rendu', 'vue3d'])('préférence « %s » et Satellite non annoncé : Rendu est le fond retenu', (pref) => {
    window.localStorage.setItem('replay-background-style', pref)
    rendre()
    expect(groupe('Fond').getByRole('radio', { name: 'Rendu' })).toHaveAttribute('aria-checked', 'true')
  })

  it('choisir Satellite l’écrit dans la préférence partagée avec le rejeu', () => {
    carteAvecSatellite()
    rendre()
    fireEvent.click(groupe('Fond').getByRole('radio', { name: 'Satellite' }))
    expect(window.localStorage.getItem('replay-background-style')).toBe('vue3d')
  })
})

describe('les traits du relief', () => {
  it('absents sur le Plan : aucun trait au peintre, et aucun bouton pour les allumer', () => {
    rendre()
    expect(screen.queryByTestId('tactical-plan-traits')).toBeNull()
    expect(dernierePeinture().reliefLines ?? null).toBeNull()
  })

  it('toujours actifs sur le Relief : le peintre les reçoit avec le calage du relief, sans bouton', () => {
    window.localStorage.setItem('replay-background-style', 'relief')
    rendre()
    expect(screen.queryByTestId('tactical-plan-traits')).toBeNull()
    expect(dernierePeinture().reliefLines?.calibration.widthPx).toBe(40)
  })

  it('une ancienne préférence « traits éteints sur le Relief » est ignorée', () => {
    window.localStorage.setItem('replay-background-style', 'relief')
    window.localStorage.setItem('replay-relief-lines.relief', 'false')
    rendre()
    expect(dernierePeinture().reliefLines?.calibration.widthPx).toBe(40)
  })

  it('aucun interrupteur « Traits du relief » ni « Plan des murs » dans le panneau', () => {
    rendre()
    expect(ouvrirLePanneau().queryByRole('switch', { name: /Traits du relief|Plan des murs/ })).toBeNull()
  })
})

describe('l’étage et la coupe', () => {
  const etage = () => groupe('Étage')

  it('propose Tout puis un rang par étage, sans unité', () => {
    rendre()
    expect(etage().getAllByRole('radio').map((b) => b.textContent)).toEqual(['Tout', 'Bas', 'Étage 1', 'Étage 2'])
    expect(etage().getByRole('radio', { name: 'Tout' })).toHaveAttribute('aria-checked', 'true')
  })

  it('« Tout » : toutes les zones nommées sont peintes, et la légende ne dit rien', () => {
    rendre()
    expect(volumesPeints()).toEqual([1, 2])
    expect(screen.queryByTestId('tactical-plan-sans-hauteur')).toBeNull()
  })

  it('un étage ne garde que les zones dont la tranche de hauteur croise sa bande', () => {
    rendre()
    fireEvent.click(etage().getByRole('radio', { name: 'Bas' }))
    expect(volumesPeints()).toEqual([1])
    fireEvent.click(etage().getByRole('radio', { name: 'Étage 2' }))
    expect(volumesPeints()).toEqual([2])
  })

  it('« Tout » rend toutes les zones', () => {
    rendre()
    fireEvent.click(etage().getByRole('radio', { name: 'Étage 2' }))
    fireEvent.click(etage().getByRole('radio', { name: 'Tout' }))
    expect(volumesPeints()).toEqual([1, 2])
  })

  it('sous coupe, UNE infobulle près du mot « Étage » nomme la chaleur (sans hauteur), et plus aucune mention au pied du plan', () => {
    rendre()
    fireEvent.click(etage().getByRole('radio', { name: 'Étage 1' }))
    const notes = screen.getAllByTestId('tactical-plan-sans-hauteur')
    expect(notes).toHaveLength(1)
    expect(notes[0].closest('[data-setting="floor"]')).not.toBeNull()
    fireEvent.mouseEnter(within(notes[0]).getByRole('button'))
    expect(screen.getByRole('tooltip')).toHaveTextContent(
      'Ces calques ne portent pas la hauteur et restent affichés sur tous les étages : Chaleur.',
    )
    expect(screen.queryByText(/ce calque ne porte pas la hauteur/)).toBeNull()
  })

  it('chaleur éteinte : un calque absent de l’écran n’est pas nommé par l’infobulle', () => {
    rendre({ ...REGLAGES, chaleurVisible: false })
    fireEvent.click(etage().getByRole('radio', { name: 'Étage 1' }))
    expect(screen.queryByTestId('tactical-plan-sans-hauteur')).toBeNull()
  })

  it('la coupe module le fond : la toile du relief remplace l’image, sur un fond Plan comme sur un fond Rendu', () => {
    rendre()
    fireEvent.click(etage().getByRole('radio', { name: 'Étage 1' }))
    expect(screen.getByTestId('tactical-plan-surface')).toBeInTheDocument()
    expect(screen.getByTestId('tactical-plan-frame').querySelector('img')).toHaveStyle({ visibility: 'hidden' })
  })

  it('une coupe active se voit panneau fermé : la pastille « Étage : Étage 1 » sur le plan, sans infobulle, rien sous « Tout »', () => {
    rendre()
    expect(screen.queryByTestId('tactical-plan-etage-actif')).toBeNull()
    fireEvent.click(etage().getByRole('radio', { name: 'Étage 1' }))
    const pastille = screen.getByTestId('tactical-plan-etage-actif')
    expect(pastille).toHaveTextContent('Étage : Étage 1')
    expect(pastille).not.toHaveAttribute('title')
    expect(screen.getByTestId('tactical-plan-frame').contains(pastille)).toBe(true)
    fireEvent.click(etage().getByRole('radio', { name: 'Bas' }))
    expect(screen.getByTestId('tactical-plan-etage-actif')).toHaveTextContent('Étage : Bas')
    fireEvent.click(etage().getByRole('radio', { name: 'Tout' }))
    expect(screen.queryByTestId('tactical-plan-etage-actif')).toBeNull()
  })

  it('une autre carte repart de « Tout » (la coupe n’est jamais persistée)', () => {
    const { unmount } = rendre()
    fireEvent.click(etage().getByRole('radio', { name: 'Étage 1' }))
    unmount()
    rendre()
    expect(etage().getByRole('radio', { name: 'Tout' })).toHaveAttribute('aria-checked', 'true')
    expect(volumesPeints()).toEqual([1, 2])
  })
})

describe('carte sans maillage de navigation', () => {
  beforeEach(() => carte({ donnees: donneesDuRelief(true) }))

  it('la ligne d’étage reste à sa place, grisée, avec sa raison : jamais une commande qui ne commanderait rien', () => {
    rendre()
    expect(ligneDEtage()).toHaveAttribute('aria-disabled', 'true')
    expect(ligneDEtage()).toHaveAttribute('title', t.settings.reasons.noMesh)
    expect(groupe('Étage').getByRole('radio', { name: 'Tout' })).toBeDisabled()
  })

  it('le fond Relief reste proposé', () => {
    rendre()
    expect(groupe('Fond').getByRole('radio', { name: 'Relief' })).not.toHaveAttribute('aria-disabled')
  })

  it('l’infobulle de « Relief » ne cite pas de part de maillage', () => {
    rendre()
    expect(groupe('Fond').getByRole('radio', { name: 'Relief' }).title).not.toContain('%')
  })

  it('aucune zone n’est filtrée', () => {
    rendre()
    expect(volumesPeints()).toEqual([1, 2])
  })
})

describe('repli sur le plan, journalisé', () => {
  it('un relief illisible : « Relief » n’est plus choisissable, le plan reste retenu, le journal le dit', () => {
    const warn = vi.spyOn(console, 'warn').mockImplementation(() => {})
    window.localStorage.setItem('replay-background-style', 'relief')
    carte({ donnees: null, error: new Error('version de schéma inconnue') })
    rendre()
    expect(groupe('Fond').getByRole('radio', { name: 'Relief' })).toHaveAttribute('aria-disabled', 'true')
    expect(groupe('Fond').getByRole('radio', { name: 'Plan' })).toHaveAttribute('aria-checked', 'true')
    expect(screen.queryByTestId('tactical-plan-surface')).toBeNull()
    expect(warn).toHaveBeenCalledWith(expect.stringContaining('[relief-view]'))
  })

  it('une panne du calculateur : même repli', () => {
    vi.spyOn(console, 'warn').mockImplementation(() => {})
    mocks.render.mockReset().mockReturnValue({ status: 'failed', info: null, frame: null, error: new Error('worker') })
    window.localStorage.setItem('replay-background-style', 'relief')
    rendre()
    expect(groupe('Fond').getByRole('radio', { name: 'Plan' })).toHaveAttribute('aria-checked', 'true')
    expect(screen.queryByTestId('tactical-plan-surface')).toBeNull()
  })
})

describe('le texte des commandes', () => {
  it('sont dites avec le dictionnaire partagé des vues 2D', () => {
    rendre()
    expect(ouvrirLePanneau().getByRole('radiogroup', { name: T.backgroundLabel })).toBeInTheDocument()
    expect(ouvrirLePanneau().getByRole('radiogroup', { name: T.floorLabel })).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /Traits du relief/ })).toBeNull()
  })
})

describe('l’attente d’un étage : le plan précédent reste posé, atténué', () => {
  const etage = () => groupe('Étage')
  /** Le calculateur répond encore pour « Tout » : la coupe demandée n'a pas sa frame. */
  const calculateurEnRetard = () => mocks.render.mockReturnValue(rendreLaDemande(null))
  const calculateurALHeure = () => mocks.render.mockImplementation((_data, _blob, request) => rendreLaDemande(request))
  const carteOccupee = () => screen.getByTestId('tactical-plan-frame').closest('[aria-busy]')

  it('hors attente : ni mention, ni atténuation, la carte n’est pas occupée', () => {
    rendre()
    expect(screen.queryByTestId('tactical-analysis-updating')).toBeNull()
    expect(carteOccupee()).toHaveAttribute('aria-busy', 'false')
    expect(screen.getByTestId('tactical-plan-frame').querySelector('img')?.className).not.toContain('opacity-50')
  })

  it('la frame de la coupe tarde : « Mise à jour… » discret, le fond de base reste visible mais atténué, la carte est occupée', () => {
    rendre()
    calculateurEnRetard()
    fireEvent.click(etage().getByRole('radio', { name: 'Étage 1' }))
    expect(screen.getByTestId('tactical-analysis-updating')).toHaveTextContent(t.analysisUpdating)
    // Rien ne se vide ni ne se déplace : la mention est posée sur le fond, sans place propre.
    expect(screen.getByTestId('tactical-analysis-updating').className).toContain('absolute')
    const image = screen.getByTestId('tactical-plan-frame').querySelector('img')
    expect(image?.className).toContain('opacity-50')
    expect(image).not.toHaveStyle({ visibility: 'hidden' })
    expect(screen.getByTestId('tactical-plan-canvas').className).toContain('opacity-50')
    expect(carteOccupee()).toHaveAttribute('aria-busy', 'true')
  })

  it('la frame arrive : la surface est posée, la mention et l’atténuation disparaissent', () => {
    rendre()
    calculateurEnRetard()
    fireEvent.click(etage().getByRole('radio', { name: 'Étage 1' }))
    calculateurALHeure()
    fireEvent.click(etage().getByRole('radio', { name: 'Étage 2' }))
    expect(screen.queryByTestId('tactical-analysis-updating')).toBeNull()
    expect(screen.getByTestId('tactical-plan-surface').className).not.toContain('opacity-50')
    expect(carteOccupee()).toHaveAttribute('aria-busy', 'false')
  })

  it('un autre étage pendant qu’un premier est posé : la surface précédente reste, atténuée, jamais le fond non modulé', () => {
    rendre()
    fireEvent.click(etage().getByRole('radio', { name: 'Étage 1' }))
    expect(screen.getByTestId('tactical-plan-surface')).toBeInTheDocument()
    calculateurEnRetard()
    fireEvent.click(etage().getByRole('radio', { name: 'Étage 2' }))
    expect(screen.getByTestId('tactical-analysis-updating')).toBeInTheDocument()
    const surface = screen.getByTestId('tactical-plan-surface')
    expect(surface.className).toContain('opacity-50')
    expect(screen.getByTestId('tactical-plan-frame').querySelector('img')).toHaveStyle({ visibility: 'hidden' })
  })

  it('la mention est celle de la relecture : une seule, discrète, avec ses animations coupées si l’on demande moins de mouvement', () => {
    rendre()
    calculateurEnRetard()
    fireEvent.click(etage().getByRole('radio', { name: 'Étage 1' }))
    expect(screen.getAllByTestId('tactical-analysis-updating')).toHaveLength(1)
    for (const el of screen.getByTestId('tactical-plan-frame').querySelectorAll('.animate-pulse')) {
      expect(el.className).toContain('motion-reduce:animate-none')
    }
  })
})

describe('l’attente ne reste jamais bloquée : le fond de base perdu', () => {
  const etage = () => groupe('Étage')
  const occupee = () => screen.getByTestId('tactical-plan-frame').closest('[aria-busy]')

  it('le fond de base ne se décode pas : la coupe ne le module plus, plus d’attente, la carte n’est plus occupée', () => {
    mocks.base.mockReturnValue({ element: null, failed: true })
    rendre()
    fireEvent.click(etage().getByRole('radio', { name: 'Étage 1' }))
    expect(screen.queryByTestId('tactical-analysis-updating')).toBeNull()
    expect(occupee()).toHaveAttribute('aria-busy', 'false')
    // Le fond de base reste posé tel quel : ni toile modulée, ni image cachée.
    expect(screen.queryByTestId('tactical-plan-surface')).toBeNull()
    expect(screen.getByTestId('tactical-plan-frame').querySelector('img')).not.toHaveStyle({ visibility: 'hidden' })
  })

  it('le fond de base n’a pas pu être téléchargé : même repli, journalisé UNE fois', () => {
    const warn = vi.spyOn(console, 'warn').mockImplementation(() => {})
    mocks.base.mockReturnValue({ element: null, failed: false })
    mocks.image.mockReturnValue({ url: null, variante: 'plan', pending: false })
    rendre()
    fireEvent.click(etage().getByRole('radio', { name: 'Étage 1' }))
    fireEvent.click(etage().getByRole('radio', { name: 'Étage 2' }))
    expect(screen.queryByTestId('tactical-analysis-updating')).toBeNull()
    expect(occupee()).toHaveAttribute('aria-busy', 'false')
    expect(warn.mock.calls.filter(([m]) => String(m).includes('fond de base indisponible'))).toHaveLength(1)
  })

  it('le fond de base se télécharge encore : l’attente est annoncée, sans rien journaliser', () => {
    const warn = vi.spyOn(console, 'warn').mockImplementation(() => {})
    mocks.base.mockReturnValue({ element: null, failed: false })
    mocks.image.mockReturnValue({ url: null, variante: 'plan', pending: true })
    rendre()
    fireEvent.click(etage().getByRole('radio', { name: 'Étage 1' }))
    expect(screen.getByTestId('tactical-analysis-updating')).toBeInTheDocument()
    expect(warn).not.toHaveBeenCalled()
  })

  it('le relief lui-même illisible : le plan est posé, plus d’attente', () => {
    vi.spyOn(console, 'warn').mockImplementation(() => {})
    mocks.render.mockReset().mockReturnValue({ status: 'failed', info: null, frame: null, error: new Error('worker') })
    rendre()
    fireEvent.click(groupe('Fond').getByRole('radio', { name: 'Relief' }))
    expect(screen.queryByTestId('tactical-analysis-updating')).toBeNull()
    expect(occupee()).toHaveAttribute('aria-busy', 'false')
  })
})
