/**
 * TacticalAnalysisView — la carte du plan et la zone choisie (plan Tactique v2, L5).
 *
 * Ce que ces tests cadenassent, `useTacticalRaster` MOQUÉ (les TRANSITIONS de clé, avec la vraie
 * lecture, sont dans `TacticalAnalysisView.fond.test.tsx`) :
 *   - la carte du plan est TOUJOURS rendue : premier chargement → l'indicateur sur le cadre ;
 *     échec (lecture, périmètre) et composition impossible → le message SUR le fond ; relecture →
 *     l'ancien calque et la légende estompés sous « Mise à jour… » ; carte hors du filtre → la
 *     dire, sans lecture ; sans carte encore → cadre au rapport par défaut, sans titre ;
 *   - le bandeau (nom de la carte, aide ⓘ, résumé) et le panneau des réglages : la liste « Lecture » (ordre des lectures),
 *     « Joueurs » (« Escouade » cliquable sans composition : il demande le sélecteur de la barre), « Réapparition » (l'orientation, les calques et la remise à zéro :
 *     `TacticalSettingsPanel.test.tsx`) ;
 *   - le bandeau d'état des lectures d'artefact ; les trois états vides en titre seul ;
 *   - la rampe verticale : une unité par lecture, divergente pour les lectures signées.
 *
 * PAS DE TEST CANVAS (jsdom n'implémente pas le contexte 2D) : le calque garde son
 * `if (!ctx) return`, ces tests ne vérifient que le rendu React autour.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, screen, within } from '@testing-library/react'
import type { UseQueryResult } from '@tanstack/react-query'

import type { TacticalRaster } from '@/lib/api/types'
import { CHILD_CLASS } from '@/components/settings-panel/settingRowStyle'
import { fitCanvasHeight, VIEWPORT_BOTTOM_MARGIN } from '@/features/match-replay/hooks/useReplayViewport'
import { renderWithProviders } from '@/test/render-utils'

import type { CarteEffective } from './cockpit.logic'
import { getTacticalText } from './i18n'
import { MORT_COMPLETE } from './mort.fixtures'
import { groupe, ouvrirLePanneau } from './test/panneau'
import { TacticalAnalysisView } from './TacticalAnalysisView'
import { PLAN_ASPECT_DEFAUT } from './tacticalView.logic'
import { CADRE_STANDARD } from './test/cadre'

/** La hauteur que la fenêtre de test laisse au plan : la règle du rejeu (jsdom : aucune mise en page, le cadre en haut). */
const HAUTEUR = fitCanvasHeight(window.innerHeight - VIEWPORT_BOTTOM_MARGIN)

const getBlob = vi.fn()
vi.mock('@/lib/api/client', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@/lib/api/client')>()
  return {
    ...actual,
    api: { ...actual.api, getBlob: (path: string) => getBlob(path) },
  }
})

const useTacticalRaster = vi.fn()
// Le détail de la zone choisie : par défaut, aucune réponse encore.
const useTacticalCellule = vi.fn<(...args: unknown[]) => { data?: unknown; isPending: boolean; isError?: boolean }>(() => ({
  data: undefined,
  isPending: true,
}))
vi.mock('./queries', async (importOriginal) => {
  const actual = await importOriginal<typeof import('./queries')>()
  return {
    ...actual,
    useTacticalRaster: (...args: unknown[]) => useTacticalRaster(...args),
    useTacticalCellule: (...args: unknown[]) => useTacticalCellule(...args),
    // Le préchargement des lectures voisines a ses propres tests : ici il partirait sur le réseau et journaliserait
    // son échec après la fin du test.
    usePrechargementDesLectures: () => () => {},
  }
})

vi.mock('@tanstack/react-router', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@tanstack/react-router')>()
  return { ...actual, Link: ({ children }: { children?: React.ReactNode }) => <a href="/rejeu">{children}</a> }
})

const t = getTacticalText('fr')
const BORNES = { min_x: 0, max_x: 100, min_y: 0, max_y: 50, valide: true }

const RASTER_NOMINAL: TacticalRaster = {
  map_id: 'streets',
  question: 'morts',
  qui: 'moi',
  bornes: BORNES,
  pas_m: 10,
  echelle: { p50: 1, p95: 5, borne: 5, n_cellules: 2, symetrique: false },
  cellules: [
    { col: 2, lig: 1, valeur: 3, brut: 3, matchs: 4, matchs_victoire: 2, matchs_defaite: 2, centre_x: 25, centre_y: 15 },
    { col: 5, lig: 2, valeur: 5, brut: 5, matchs: 6, matchs_victoire: 3, matchs_defaite: 3, centre_x: 55, centre_y: 25 },
  ],
  grappes: [{ id: 'g1', nom: 'Base Rouge', matchs: 10, x: 10, y: 10 }],
  matchs_filtres: 50,
  matchs_retenus: 45,
  matchs_victoire: 20,
  matchs_defaite: 25,
  matchs_en_attente: 0,
  points_ignores: 0,
}

const RASTER_VIDE: TacticalRaster = {
  ...RASTER_NOMINAL,
  cellules: [],
  echelle: { p50: 0, p95: 0, borne: 0, n_cellules: 0, symetrique: false },
  matchs_retenus: 2,
}

const LUE: CarteEffective = { mapId: 'streets', origine: 'url' }

function mockRaster(partial: Partial<UseQueryResult<TacticalRaster>>) {
  useTacticalRaster.mockReturnValue({
    data: undefined,
    isPending: false,
    isError: false,
    ...partial,
  } as UseQueryResult<TacticalRaster>)
}

function renderVue(
  options: {
    carte?: CarteEffective
    mapName?: string
    perimetreEnEchec?: boolean
    coequipiersInconnus?: string[] | null
    coequipiers?: string[]
    onDemandeComposition?: (enCours: boolean) => void
  } = {},
) {
  const { carte = LUE, mapName = 'Ruelles', coequipiers = [], ...reste } = options
  return renderWithProviders(
    <TacticalAnalysisView
      cadre={CADRE_STANDARD}
      cartes={[]}
      onCarte={() => {}}
      playerSlug="JGtm"
      carte={carte}
      mapName={mapName}
      locale="fr"
      t={t}
      matchIds={['m1', 'm2']}
      coequipiers={coequipiers}
      {...reste}
    />,
  )
}

const cadre = () => screen.getByTestId('tactical-plan-frame')

// Ces tests posent des tailles d'élément factices (`clientWidth` de TOUS les éléments) : l'Auto du rejeu jugerait la zone
// du plan sur ces cotes. Le choix retenu pour la carte (droite) prime et garde la géométrie que les clics supposent.
beforeEach(() => {
  window.localStorage.setItem('replay-orientation.streets', '0')
})

afterEach(() => {
  window.localStorage.removeItem('replay-orientation.streets')
  vi.clearAllMocks()
  // Une valeur de retour posée par un test ne doit pas passer au suivant.
  useTacticalCellule.mockReset()
  useTacticalCellule.mockImplementation(() => ({ data: undefined, isPending: true }))
})

describe('TacticalAnalysisView — la carte du plan, toujours rendue', () => {
  it('PREMIER CHARGEMENT : le cadre est posé, l’indicateur par-dessus, aucun calque', () => {
    mockRaster({ isPending: true })
    renderVue()
    expect(within(cadre()).getByTestId('tactical-analysis-pending')).toBeInTheDocument()
    expect(screen.queryByTestId('tactical-plan-canvas')).toBeNull()
    expect(screen.getByTestId('tactical-analysis-body')).toHaveAttribute('aria-busy', 'true')
    expect(screen.getByRole('region', { name: 'Ruelles' })).toBeInTheDocument()
  })

  it('EN ÉCHEC : le message SUR le fond, aucun calque, le cadre reste', () => {
    mockRaster({ isError: true })
    renderVue()
    expect(within(cadre()).getByText(t.analysisErrorTitle)).toBeInTheDocument()
    expect(screen.queryByTestId('tactical-plan-canvas')).toBeNull()
  })

  it('EN ÉCHEC avec une réponse gardée : ni calque, ni légende chiffrée, aucune zone choisie', () => {
    mockRaster({ isError: true, data: RASTER_NOMINAL })
    renderVue()
    expect(screen.queryByTestId('tactical-plan-canvas')).toBeNull()
    expect(screen.queryByRole('img', { name: /Échelle de la lecture/ })).toBeNull()
    expect(screen.getByText(t.zoneNone)).toBeInTheDocument()
  })

  it('PÉRIMÈTRE EN ÉCHEC : le message sur le fond, jamais « Mise à jour… »', () => {
    mockRaster({ data: RASTER_NOMINAL, isPlaceholderData: true })
    renderVue({ perimetreEnEchec: true })
    expect(within(cadre()).getByText(t.analysisErrorTitle)).toBeInTheDocument()
    expect(screen.queryByTestId('tactical-analysis-updating')).toBeNull()
  })

  it('COMPOSITION IMPOSSIBLE : « Coéquipier introuvable » sur le fond, jamais la panne générique', () => {
    mockRaster({ data: RASTER_NOMINAL, isPlaceholderData: true })
    renderVue({ coequipiersInconnus: ['Inconnu'] })
    expect(within(cadre()).getByText(t.unknownTeammateTitle)).toBeInTheDocument()
    expect(screen.queryByText(t.analysisErrorTitle)).toBeNull()
  })

  it('RELECTURE : calque et légende de SA lecture estompés sous « Mise à jour… »', () => {
    mockRaster({ data: { ...RASTER_NOMINAL, question: 'kills' }, isPlaceholderData: true })
    renderVue()
    expect(screen.getByTestId('tactical-analysis-updating')).toHaveTextContent(t.analysisUpdating)
    expect(screen.getByTestId('tactical-plan-canvas').className).toContain('opacity-50')
    const legende = screen.getByTestId('tactical-plan-legend')
    expect(legende.className).toContain('opacity-50')
    // L'unité est celle de la lecture À LAQUELLE la réponse affichée répond (« kills »).
    expect(legende).toHaveTextContent(t.units.kills)
  })

  it('RÉPONSE COURANTE : ni mention, ni estompage, corps non occupé', () => {
    mockRaster({ data: RASTER_NOMINAL })
    renderVue()
    expect(screen.queryByTestId('tactical-analysis-updating')).toBeNull()
    expect(screen.getByTestId('tactical-plan-canvas').className).not.toContain('opacity-50')
    expect(screen.getByTestId('tactical-analysis-body')).toHaveAttribute('aria-busy', 'false')
  })

  it('CARTE HORS DU FILTRE : « Aucun match sur cette carte dans le filtre », sans lecture', () => {
    mockRaster({})
    renderVue({ carte: { mapId: 'aquarius', origine: 'hors_filtre' }, mapName: 'Aquarius' })
    expect(within(cadre()).getByTestId('tactical-carte-hors-filtre')).toHaveTextContent(t.planEmptyNoMatchTitle)
    expect(screen.queryByTestId('tactical-analysis-pending')).toBeNull()
    const params = useTacticalRaster.mock.calls[0][2] as { match_ids: string[] | null }
    expect(params.match_ids).toBeNull()
  })

  it('SANS CARTE ENCORE : le cadre au rapport par défaut sous l’indicateur, aucun titre', () => {
    mockRaster({})
    renderVue({ carte: { mapId: '', origine: 'attente' }, mapName: '' })
    expect(within(cadre()).getByTestId('tactical-analysis-pending')).toBeInTheDocument()
    expect(cadre().style.maxWidth).toBe(`${Math.round(PLAN_ASPECT_DEFAUT * HAUTEUR)}px`)
    expect(screen.queryByRole('region', { name: 'Ruelles' })).toBeNull()
  })

  it('AUCUNE CARTE OUVRABLE : rien sur le fond (la colonne le dit)', () => {
    mockRaster({})
    renderVue({ carte: { mapId: '', origine: 'aucune' }, mapName: '' })
    expect(screen.queryByTestId('tactical-analysis-pending')).toBeNull()
    expect(screen.queryByTestId('tactical-plan-avis')).toBeNull()
  })
})

describe('TacticalAnalysisView — états vides en titre seul', () => {
  it('matchs mesurés dispersés : « densité insuffisante », sans conseil', () => {
    mockRaster({ data: RASTER_VIDE })
    renderVue()
    expect(within(cadre()).getByTestId('tactical-plan-vide')).toHaveTextContent(t.planEmptyDensityTitle)
    expect(screen.queryByText(/Élargis/)).toBeNull()
  })

  it('aucun match mesuré : le titre de l’absence de mesure', () => {
    mockRaster({ data: { ...RASTER_VIDE, matchs_retenus: 0 } })
    renderVue()
    expect(screen.getByTestId('tactical-plan-vide')).toHaveTextContent(t.planEmptyTitle)
  })

  it('aucun match dans le filtre : le titre du périmètre vide', () => {
    mockRaster({ data: { ...RASTER_VIDE, matchs_retenus: 0, matchs_filtres: 0 } })
    renderVue()
    expect(screen.getByTestId('tactical-plan-vide')).toHaveTextContent(t.planEmptyNoMatchTitle)
  })
})

describe('TacticalAnalysisView — le cadre du fond', () => {
  it('au rapport des bornes, jamais plus haut que ce que la fenêtre laisse', () => {
    mockRaster({ data: RASTER_VIDE })
    renderVue()
    expect(cadre().style.maxWidth).toBe(`${2 * HAUTEUR}px`)
  })

  it('des bornes très allongées ne rendent pas un cadre démesuré', () => {
    mockRaster({ data: { ...RASTER_VIDE, bornes: { min_x: 0, max_x: 4, min_y: 0, max_y: 50, valide: true } } })
    renderVue()
    expect(cadre().style.maxWidth).toBe(`${Math.round(0.08 * HAUTEUR)}px`)
  })
})

describe('TacticalAnalysisView — le bandeau et le panneau des réglages', () => {
  it('le bandeau porte le nom de la carte, l’aide ⓘ, le résumé de ce qui est dessiné et un bouton en icône seule', () => {
    mockRaster({ data: RASTER_NOMINAL })
    renderVue()
    const titre = screen.getByTestId('tactical-plan-title')
    expect(titre).toHaveTextContent('Ruelles')
    expect(within(titre).getByRole('button')).toBeInTheDocument()
    expect(screen.getByTestId('tactical-plan-resume')).toHaveTextContent('Morts · Moi')
    // Le nom accessible du bouton dit aussi quand les réglages du plan diffèrent de ceux d'origine ; ici, rien ne diffère.
    const bouton = screen.getByRole('button', { name: /^Réglages du plan/ })
    expect(bouton.textContent).toBe('')
    // Plus de pilule éparpillée dans le bandeau : tout se règle dans le panneau.
    expect(screen.queryByTestId('tactical-plan-pills')).toBeNull()
    expect(screen.queryByRole('combobox', { name: t.pillReading })).toBeNull()
  })

  it('le panneau a trois rubriques, ouvertes par le bouton, fermées par Échap, et le bouton reprend le focus', () => {
    mockRaster({ data: RASTER_NOMINAL })
    renderVue()
    const panneau = ouvrirLePanneau()
    for (const rubrique of ['Lecture', 'Carte', 'Calques']) expect(panneau.getByRole('region', { name: rubrique })).toBeInTheDocument()
    fireEvent.keyDown(window, { key: 'Escape' })
    expect(screen.queryByRole('dialog', { name: t.settings.panelTitle })).toBeNull()
    expect(screen.getByRole('button', { name: /^Réglages du plan/ })).toHaveFocus()
  })

  it('la liste « Lecture » suit l’ordre des lectures, « Réapparitions adverses » la ferme', () => {
    mockRaster({ data: RASTER_NOMINAL })
    renderVue()
    const lecture = ouvrirLePanneau().getByRole('combobox', { name: t.pillReading })
    const options = within(lecture).getAllByRole('option').map((o) => o.getAttribute('value'))
    // Le titre déclare `spawn_forecast` (permissif tant que le bootstrap manque).
    expect(options).toEqual(['morts', 'kills', 'solde', 'gagne', 'temps', 'routes', 'isole', 'reapparitions_adverses'])
  })

  /** Le `qui` de la dernière lecture demandée. */
  const dernierQui = () => (useTacticalRaster.mock.calls.at(-1)?.[2] as { qui: string }).qui

  it('« Joueurs » : Moi choisi, « Escouade » CLIQUABLE sans composition (son infobulle dit pourquoi), aucun texte d’attente', () => {
    mockRaster({ data: RASTER_NOMINAL })
    renderVue()
    const joueurs = groupe(t.pillPlayers)
    expect(joueurs.getByRole('radio', { name: t.whoMe })).toHaveAttribute('aria-checked', 'true')
    const escouade = joueurs.getByRole('radio', { name: t.whoSquad })
    expect(escouade).not.toBeDisabled()
    expect(escouade).not.toHaveAttribute('aria-disabled')
    expect(escouade.title).toBe(t.settings.reasons.noSquad)
    expect(screen.queryByText(t.planSquadPending)).toBeNull()
  })

  it('clic sur « Escouade » SANS composition : demande le sélecteur, texte visible, lecture sur « Moi »', () => {
    mockRaster({ data: RASTER_NOMINAL })
    const demande = vi.fn()
    renderVue({ onDemandeComposition: demande })
    fireEvent.click(groupe(t.pillPlayers).getByRole('radio', { name: t.whoSquad }))
    expect(demande).toHaveBeenLastCalledWith(true)
    expect(ouvrirLePanneau().getByText(t.planSquadPending)).toBeInTheDocument()
    expect(groupe(t.pillPlayers).getByRole('radio', { name: t.whoSquad })).toHaveAttribute('aria-checked', 'false')
    expect(dernierQui()).toBe('moi')
    // Quitter l'angle lève la demande et le texte.
    fireEvent.click(groupe(t.pillPlayers).getByRole('radio', { name: t.whoOpponents }))
    expect(demande).toHaveBeenLastCalledWith(false)
    expect(screen.queryByText(t.planSquadPending)).toBeNull()
  })

  it('clic sur « Escouade » AVEC une composition : l’angle s’applique, aucune demande', () => {
    mockRaster({ data: RASTER_NOMINAL })
    const demande = vi.fn()
    renderVue({ coequipiers: ['xuid(42)'], onDemandeComposition: demande })
    fireEvent.click(groupe(t.pillPlayers).getByRole('radio', { name: t.whoSquad }))
    expect(groupe(t.pillPlayers).getByRole('radio', { name: t.whoSquad })).toHaveAttribute('aria-checked', 'true')
    expect(groupe(t.pillPlayers).getByRole('radio', { name: t.whoSquad }).title).toBe(t.settings.whoHints.escouade)
    expect(dernierQui()).toBe('escouade')
    expect(demande).toHaveBeenLastCalledWith(false)
    expect(screen.queryByText(t.planSquadPending)).toBeNull()
  })

  it('« Escouade » demandé PUIS composition choisie : l’angle s’applique sans second clic', () => {
    mockRaster({ data: RASTER_NOMINAL })
    const monter = (coequipiers: string[]) => (
      <TacticalAnalysisView cadre={CADRE_STANDARD} cartes={[]} onCarte={() => {}} playerSlug="JGtm" carte={LUE} mapName="Ruelles" locale="fr" t={t} matchIds={['m1', 'm2']} coequipiers={coequipiers} />
    )
    const vue = renderVue()
    fireEvent.click(groupe(t.pillPlayers).getByRole('radio', { name: t.whoSquad }))
    expect(dernierQui()).toBe('moi')
    vue.rerender(monter(['xuid(42)']))
    expect(dernierQui()).toBe('escouade')
    expect(groupe(t.pillPlayers).getByRole('radio', { name: t.whoSquad })).toHaveAttribute('aria-checked', 'true')
    // Composition vidée dans la barre : la lecture revient sur « Moi », l'angle retenu revient avec la composition.
    vue.rerender(monter([]))
    expect(dernierQui()).toBe('moi')
    vue.rerender(monter(['xuid(42)']))
    expect(dernierQui()).toBe('escouade')
  })

  it('« Réapparition » : « Toutes » puis les grappes de la lecture, enfant de « Vies »', () => {
    mockRaster({ data: RASTER_NOMINAL })
    renderVue()
    const reapparition = ouvrirLePanneau().getByRole('combobox', { name: t.pillRespawn })
    expect(within(reapparition).getAllByRole('option').map((o) => o.textContent)).toEqual([t.pillRespawnAll, 'Base Rouge'])
    expect(reapparition.closest('[data-setting]')?.className).toContain(CHILD_CLASS)
    expect(ouvrirLePanneau().getByRole('radiogroup', { name: t.pillLives }).closest('[data-setting]')?.className).not.toContain(CHILD_CLASS)
  })

  it('« Réapparition » : sans amas, la ligne reste à sa place avec « Toutes » seul ; un filtre posé reste réglable', () => {
    mockRaster({ data: { ...RASTER_NOMINAL, grappes: [] } })
    const { unmount } = renderVue()
    const sans = ouvrirLePanneau().getByRole('combobox', { name: t.pillRespawn })
    expect(within(sans).getAllByRole('option').map((o) => o.textContent)).toEqual([t.pillRespawnAll])
    unmount()

    // Filtre posé : la lecture filtrée peut ne plus montrer d'amas, la ligne reste pour l'ôter.
    useTacticalRaster.mockImplementation(((_slug: string, _map: string, params: { spawn?: string }) => ({
      data: { ...RASTER_NOMINAL, grappes: params.spawn ? [] : RASTER_NOMINAL.grappes },
      isPending: false,
      isError: false,
    })) as never)
    renderVue()
    fireEvent.change(ouvrirLePanneau().getByRole('combobox', { name: t.pillRespawn }), { target: { value: 'g1' } })
    expect(ouvrirLePanneau().getByRole('combobox', { name: t.pillRespawn })).toBeInTheDocument()
  })

  it('bandeau d’état des lectures d’artefact : les matchs en attente se disent', () => {
    mockRaster({ data: { ...RASTER_NOMINAL, question: 'temps', matchs_en_attente: 2 } })
    renderVue()
    expect(screen.getByTestId('tactical-plan-status')).toHaveTextContent(t.statusPending(2))
  })
})

describe('TacticalAnalysisView — la rampe verticale, une unité par lecture', () => {
  const SIGNEE = { p50: 0, p95: 0, borne: 2, n_cellules: 2, symetrique: true }
  it.each([
    ['morts', false],
    ['kills', false],
    ['solde', true],
    ['gagne', true],
    ['temps', false],
    ['routes', false],
    ['isole', false],
  ] as const)('%s : son unité, rampe %s', (question, signee) => {
    mockRaster({ data: { ...RASTER_NOMINAL, question, echelle: signee ? SIGNEE : RASTER_NOMINAL.echelle } })
    renderVue()
    const legende = screen.getByTestId('tactical-plan-legend')
    expect(legende).toHaveTextContent(t.units[question])
    const rampe = within(legende).getByRole('img', { name: /Échelle de la lecture/ })
    expect(rampe).toHaveAttribute('data-mode', signee ? 'divergent' : 'intensity')
  })
})

describe('TacticalAnalysisView — la zone choisie', () => {
  /** L'adresse demandée au détail de la zone au dernier rendu. */
  const derniereZone = () => {
    const appels = useTacticalCellule.mock.calls
    return appels[appels.length - 1]?.[2] as { col: number; lig: number; pas_m: number } | null
  }

  it('la zone la plus chaude est présélectionnée, son détail demandé', () => {
    mockRaster({ data: RASTER_NOMINAL })
    renderVue()
    expect(derniereZone()).toEqual({ col: 5, lig: 2, pas_m: 10 })
    expect(screen.getByTestId('tactical-zone-value')).toHaveTextContent('5')
  })

  it('le clic sur le plan choisit une autre zone ; changer de lecture revient à la plus chaude', () => {
    mockRaster({ data: RASTER_NOMINAL })
    const largeur = vi.spyOn(Element.prototype, 'clientWidth', 'get').mockReturnValue(100)
    const hauteur = vi.spyOn(Element.prototype, 'clientHeight', 'get').mockReturnValue(50)
    try {
      renderVue()
      // (25 ; 35) px sur un plan de 100 x 50 m : x = 25 m, y = 50 − 35 = 15 m → cellule (2, 1).
      fireEvent.click(screen.getByTestId('tactical-plan-canvas'), { clientX: 25, clientY: 35 })
      expect(derniereZone()).toEqual({ col: 2, lig: 1, pas_m: 10 })
      fireEvent.change(ouvrirLePanneau().getByRole('combobox', { name: t.pillReading }), { target: { value: 'kills' } })
      expect(derniereZone()).toEqual({ col: 5, lig: 2, pas_m: 10 })
    } finally {
      largeur.mockRestore()
      hauteur.mockRestore()
    }
  })

  describe('écarter la zone', () => {
    /** Rend la vue sur un plan de 100 x 50 m, la zone la plus chaude (5, 2) présélectionnée. */
    function avecPlan(corps: () => void) {
      mockRaster({ data: RASTER_NOMINAL })
      const largeur = vi.spyOn(Element.prototype, 'clientWidth', 'get').mockReturnValue(100)
      const hauteur = vi.spyOn(Element.prototype, 'clientHeight', 'get').mockReturnValue(50)
      try {
        renderVue()
        corps()
      } finally {
        largeur.mockRestore()
        hauteur.mockRestore()
      }
    }
    const surLeCanvas = (clientX: number, clientY: number) =>
      fireEvent.click(screen.getByTestId('tactical-plan-canvas'), { clientX, clientY })

    it('un clic HORS de toute cellule servie écarte la zone : plus de détail demandé', () => {
      avecPlan(() => {
        // (95 ; 5) px : x = 95 m, y = 45 m → cellule (9, 4), absente de la lecture.
        surLeCanvas(95, 5)
        expect(derniereZone()).toBeNull()
        expect(screen.getByText(t.zoneNone)).toBeInTheDocument()
        expect(screen.queryByTestId('tactical-zone-value')).toBeNull()
      })
    })

    it('un re-clic sur la zone affichée, même présélectionnée, l’écarte', () => {
      avecPlan(() => {
        // (55 ; 25) px : x = 55 m, y = 25 m → cellule (5, 2), la plus chaude.
        surLeCanvas(55, 25)
        expect(derniereZone()).toBeNull()
        expect(screen.getByText(t.zoneNone)).toBeInTheDocument()
      })
    })

    it('Échap écarte la zone ; la zone écartée ne revient pas d’elle-même, un clic en choisit une', () => {
      avecPlan(() => {
        fireEvent.keyDown(window, { key: 'Escape' })
        expect(derniereZone()).toBeNull()
        expect(screen.getByText(t.zoneNone)).toBeInTheDocument()
        surLeCanvas(25, 35)
        expect(derniereZone()).toEqual({ col: 2, lig: 1, pas_m: 10 })
      })
    })

    it('Échap dans un champ de saisie n’écarte pas la zone', () => {
      avecPlan(() => {
        const champ = ouvrirLePanneau().getByRole('combobox', { name: t.pillReading })
        champ.focus()
        // Échap ferme d'abord le panneau (la couche du dessus) ; la zone reste, et une seconde frappe, hors du champ, l'écarte.
        fireEvent.keyDown(champ, { key: 'Escape' })
        expect(screen.queryByRole('dialog', { name: t.settings.panelTitle })).toBeNull()
        expect(derniereZone()).toEqual({ col: 5, lig: 2, pas_m: 10 })
        fireEvent.keyDown(window, { key: 'Escape' })
        expect(derniereZone()).toBeNull()
      })
    })

    it('changer de lecture ramène la présélection de la zone la plus chaude', () => {
      avecPlan(() => {
        fireEvent.keyDown(window, { key: 'Escape' })
        fireEvent.change(ouvrirLePanneau().getByRole('combobox', { name: t.pillReading }), { target: { value: 'kills' } })
        expect(derniereZone()).toEqual({ col: 5, lig: 2, pas_m: 10 })
      })
    })
  })

  it.each([
    ['« Joueurs »', () => fireEvent.click(groupe(t.pillPlayers).getByRole('radio', { name: t.whoOpponents }))],
    ['« Réapparition »', () => fireEvent.change(ouvrirLePanneau().getByRole('combobox', { name: t.pillRespawn }), { target: { value: 'g1' } })],
    ['« Vies »', () => fireEvent.click(groupe(t.pillLives).getByRole('radio', { name: t.livesAll }))],
  ])('changer %s revient à la zone la plus chaude', (_reglage, changer) => {
    mockRaster({ data: RASTER_NOMINAL })
    const largeur = vi.spyOn(Element.prototype, 'clientWidth', 'get').mockReturnValue(100)
    const hauteur = vi.spyOn(Element.prototype, 'clientHeight', 'get').mockReturnValue(50)
    try {
      renderVue()
      fireEvent.click(screen.getByTestId('tactical-plan-canvas'), { clientX: 25, clientY: 35 })
      expect(derniereZone()).toEqual({ col: 2, lig: 1, pas_m: 10 })
      changer()
      expect(derniereZone()).toEqual({ col: 5, lig: 2, pas_m: 10 })
    } finally {
      largeur.mockRestore()
      hauteur.mockRestore()
    }
  })

  it('détail de la zone en ÉCHEC : l’échec se dit, jamais « aucun match ouvrable »', () => {
    mockRaster({ data: RASTER_NOMINAL })
    useTacticalCellule.mockReturnValue({ data: undefined, isPending: false, isError: true })
    renderVue()
    expect(screen.getByTestId('tactical-zone-erreur')).toHaveTextContent(t.zoneError)
    expect(screen.queryByText(t.zoneContributionsEmpty)).toBeNull()
    expect(screen.getByTestId('tactical-zone-value')).toHaveTextContent('5')
  })

  it('le nom de la zone se pose sur le plan, à côté de sa cellule', () => {
    mockRaster({ data: RASTER_NOMINAL })
    useTacticalCellule.mockReturnValue({
      data: { contributions: [], zone: { nom: 'Nid blindé' } },
      isPending: false,
    })
    renderVue()
    expect(within(cadre()).getByTestId('tactical-zone-label')).toHaveTextContent('Nid blindé')
    expect(screen.getByTestId('tactical-zone-title')).toHaveTextContent('Nid blindé')
  })

  it('une mort choisie retire le nom de la zone du plan, la désélection le ramène', () => {
    mockRaster({ data: RASTER_NOMINAL })
    useTacticalCellule.mockReturnValue({
      data: { contributions: [MORT_COMPLETE], zone: { nom: 'Nid blindé' } },
      isPending: false,
    })
    renderVue()
    expect(within(cadre()).getByTestId('tactical-zone-label')).toBeInTheDocument()
    fireEvent.click(screen.getAllByTestId('tactical-rejeu-tile')[0])
    expect(within(cadre()).queryByTestId('tactical-zone-label')).toBeNull()
    fireEvent.click(screen.getAllByTestId('tactical-rejeu-tile')[0])
    expect(within(cadre()).getByTestId('tactical-zone-label')).toBeInTheDocument()
  })

  it('aucune zone ne la nomme : « Zone sans nom » sur le plan', () => {
    mockRaster({ data: RASTER_NOMINAL })
    useTacticalCellule.mockReturnValue({ data: { contributions: [] }, isPending: false })
    renderVue()
    expect(within(cadre()).getByTestId('tactical-zone-label')).toHaveTextContent(t.zoneUnnamed)
  })

  it('une lecture sans cellule : « Aucune zone sélectionnée »', () => {
    mockRaster({ data: RASTER_VIDE })
    renderVue()
    expect(screen.getByText(t.zoneNone)).toBeInTheDocument()
    expect(screen.queryByTestId('tactical-zone-label')).toBeNull()
  })
})
