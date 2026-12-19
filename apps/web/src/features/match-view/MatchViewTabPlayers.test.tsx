/**
 * Tests — MatchViewTabPlayers, la RANGÉE « Antagonistes | Assistances ».
 *
 * CE QU'ILS PROTÈGENT. Les deux graphes sont des miroirs (qui m'a tué / qui a aidé à tuer)
 * et se lisent côte à côte depuis le 2026-09-03. Mais « Assistances » ne rend RIEN quand le
 * match n'a aucune ligne de film — le cas de la quasi-totalité des matchs. Une grille à deux
 * colonnes laisserait alors les antagonistes sur une demi-largeur avec un vide à droite :
 * une CELLULE FANTÔME, qui se lit « il manque quelque chose ». Ces tests vérifient les deux
 * états de la rangée, pas seulement le nominal.
 *
 * Les feuilles lourdes (charts ECharts, tables) sont mockées : seule la MISE EN PAGE est
 * testée ici — même parti pris que MatchViewTabs.test.tsx.
 */
import { describe, expect, it, vi } from 'vitest'
import { render, within } from '@testing-library/react'

import { MATCH_VIEW_TEXT } from './i18n'
import { MatchViewTabPlayers } from './MatchViewTabPlayers'

import type {
  MatchAssistPairs,
  MatchRoleTimeline,
  MatchScoreboardRow,
  MatchViewHeader,
  MatchViewRank,
} from '@/lib/api/types'
import { useAppShellStore } from '@/stores/appShellStore'

vi.mock('./MatchNemesisCards', () => ({
  MatchNemesisCards: () => <div data-testid="nemesis" />,
}))
vi.mock('@/lib/replay/queries', () => ({ useMatchReplay: () => ({ data: undefined }) }))
vi.mock('./MatchAntagonistChart', () => ({
  MatchAntagonistChart: () => <div data-testid="antagonistes" />,
}))
vi.mock('./MatchFragDiffChart', () => ({ MatchFragDiffChart: () => <div /> }))
vi.mock('./MatchScoreboard', () => ({ MatchScoreboard: () => <div data-testid="scoreboard" /> }))
vi.mock('./MatchEncountersTable', () => ({ MatchEncountersTable: () => <div data-testid="encounters" /> }))
// `MatchAssistChart` n'est PAS mocké : c'est sa porte 1 (bloc absent -> rien) que la rangée
// doit accompagner, et la mocker reviendrait à tester la mise en page contre une fiction.
vi.mock('@/features/_shared/assists/AssistFlowChart', () => ({
  AssistFlowChart: ({ frame, headers }: { frame?: { title: string }; headers: { assistant: string; finisher: string } }) => (
    <div data-testid="assistances" data-assistant={headers.assistant} data-finisseur={headers.finisher}>
      {frame?.title}
    </div>
  ),
}))

const BLOC_ASSISTANCES = { pairs: [] } as unknown as MatchAssistPairs

function afficher(
  assistPairs: MatchAssistPairs | undefined,
  locale: 'fr' | 'en' = 'fr',
  roleTimeline?: MatchRoleTimeline,
  scoreboard: MatchScoreboardRow[] = [],
) {
  return render(
    <MatchViewTabPlayers
      playerSlug="joueur"
      matchId="m1"
      header={{} as MatchViewHeader}
      rank={{} as MatchViewRank}
      scoreboard={scoreboard}
      roleTimeline={roleTimeline}
      roster={[]}
      killerVictim={[]}
      assistPairs={assistPairs}
      highlightEvents={[]}
      citations={[]}
      encounters={[]}
      meXUID="me"
      friendGamertags={[]}
      locale={locale}
      t={MATCH_VIEW_TEXT[locale]}
    />,
  )
}

/** La rangée est le PARENT commun des deux graphes — ou l'absence de parent commun. */
function rangeeDe(vue: ReturnType<typeof afficher>): HTMLElement | null {
  return vue.getByTestId('antagonistes').parentElement
}

describe('MatchViewTabPlayers — Antagonistes et Assistances sur une rangée', () => {
  it('pose les deux graphes CÔTE À CÔTE quand le bloc d’assistances existe', () => {
    const vue = afficher(BLOC_ASSISTANCES)
    expect(vue.getByTestId('assistances')).toBeTruthy()
    const rangee = rangeeDe(vue)
    expect(rangee?.className).toContain('grid-cols-1')
    expect(rangee?.className).toContain('@grille-lg/page:grid-cols-2')
    // Les deux occupent bien la MÊME rangée.
    expect(rangee?.contains(vue.getByTestId('assistances'))).toBe(true)
  })

  it('SANS bloc d’assistances : aucune grille, donc aucune cellule fantôme à droite', () => {
    const vue = afficher(undefined)
    expect(vue.queryByTestId('assistances')).toBeNull()
    // Le parent des antagonistes est la colonne de la section, pas une grille à 2 colonnes.
    expect(rangeeDe(vue)?.className).not.toContain('@grille-lg/page:grid-cols-2')
  })

  it('« Némésis » reste AU-DESSUS, hors de la rangée, sur toute la largeur', () => {
    const vue = afficher(BLOC_ASSISTANCES)
    const nemesis = vue.getByTestId('nemesis')
    expect(rangeeDe(vue)?.contains(nemesis)).toBe(false)
  })
})

describe('MatchViewTabPlayers — les colonnes du flux des assistances', () => {
  it('nomme les deux colonnes « Assistant » / « Finisseur », sans mention du frag', () => {
    const carte = afficher(BLOC_ASSISTANCES).getByTestId('assistances')
    expect(carte.getAttribute('data-assistant')).toBe('Assistant')
    expect(carte.getAttribute('data-finisseur')).toBe('Finisseur')
  })

  it('EN : « Assister » / « Finisher »', () => {
    const carte = afficher(BLOC_ASSISTANCES, 'en').getByTestId('assistances')
    expect(carte.getAttribute('data-assistant')).toBe('Assister')
    expect(carte.getAttribute('data-finisseur')).toBe('Finisher')
  })
})
describe('MatchViewTabPlayers — cartes grises du tableau des scores et de l’historique', () => {
  it('« Historique des rencontres » est une carte de section qui porte le tableau, sans titre hors carte', () => {
    const vue = afficher(undefined)
    const carte = vue.getByRole('region', { name: MATCH_VIEW_TEXT.fr.sectionEncounters })
    expect(within(carte).getByRole('heading', { name: MATCH_VIEW_TEXT.fr.sectionEncounters })).toBeInTheDocument()
    // Le titre n'existe qu'une fois : celui du bandeau de la carte.
    expect(vue.getAllByText(MATCH_VIEW_TEXT.fr.sectionEncounters)).toHaveLength(1)
  })

  it('« Tableau des scores » garde son titre de section au-dessus des cartes d’équipe', () => {
    const vue = afficher(undefined)
    expect(vue.getByRole('heading', { name: MATCH_VIEW_TEXT.fr.scoreboardTitle })).toBeInTheDocument()
  })
})

describe('MatchViewTabPlayers — carte « MVP / LVP au fil du match »', () => {
  const LIGNES: MatchScoreboardRow[] = [{ xuid: 'a', gamertag: 'Alpha', is_me: true }]
  const BLOC: MatchRoleTimeline = {
    status: 'measured',
    slice_ms: 30_000,
    estimated: false,
    slices: [{ start_ms: 0, end_ms: 30_000, mvp_xuid: 'a' }],
    players: [{ xuid: 'a', mvp_ms: 30_000, lvp_ms: 0, ranked_ms: 30_000, joined_ms: 0 }],
  }

  it('est absente quand le serveur ne sert pas le bloc', () => {
    useAppShellStore.setState({ locale: 'fr' })
    const vue = afficher(undefined, 'fr', undefined, LIGNES)
    expect(vue.queryByRole('region', { name: 'MVP / LVP au fil du match' })).toBeNull()
  })

  it('se pose sous le tableau des scores, avant l’historique des rencontres', () => {
    useAppShellStore.setState({ locale: 'fr' })
    const vue = afficher(undefined, 'fr', BLOC, LIGNES)
    const carte = vue.getByRole('region', { name: 'MVP / LVP au fil du match' })
    const apres = (a: Node, b: Node) => Boolean(a.compareDocumentPosition(b) & Node.DOCUMENT_POSITION_FOLLOWING)
    expect(apres(vue.getByTestId('scoreboard'), carte)).toBe(true)
    expect(apres(carte, vue.getByTestId('encounters'))).toBe(true)
  })

  it('montre un bloc en pointillé quand le match n’a pas de film', () => {
    useAppShellStore.setState({ locale: 'fr' })
    const vue = afficher(undefined, 'fr', { status: 'no_film' }, LIGNES)
    expect(vue.getByTestId('match-role-timeline-empty')).toBeInTheDocument()
  })
})
