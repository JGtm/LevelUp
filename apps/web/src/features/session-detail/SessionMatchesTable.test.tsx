/**
 * Tests SessionMatchesTable — réutilisation du tableau Explorer via l'adapter
 * `toExplorerRow` + rendu (pastille Solo/Escouade, mapping des champs).
 *
 * Locale par défaut = fr (cf. ExplorerMatchesTable.test.tsx) → libellés français.
 */
import { describe, expect, it } from 'vitest'
import { screen } from '@testing-library/react'

import { renderWithProviders } from '@/test/render-utils'
import type { SessionDetailMatchRow } from '@/lib/api/types'

import { SessionMatchesTable, toExplorerRow } from './SessionMatchesTable'

function makeRow(): SessionDetailMatchRow {
  return {
    match_id: 'm1',
    start_time: '2026-05-26T20:00:00Z',
    outcome: 2,
    playlist_name: 'Ranked Arena',
    pair_name: 'Oddball',
    is_ranked: true,
    kills: 13,
    deaths: 5,
    assists: 6,
    kda: 2.6,
    accuracy: 55,
    personal_score: 2400,
    performance_score: 72,
    session_label: 'S1',
    dominant_category: 'Ranked',
    offensive_conversion: undefined,
    defensive_resistance: undefined,
    map_name: 'Tir réel',
    mode_ui: 'Oddball',
    duration_seconds: 540,
    team_mmr: 1500,
    enemy_mmr: 1400,
    delta_mmr: 100,
    perf_tier: 2,
    skill_rating_type: 'csr',
    skill_rating_value: 1450,
    skill_rating_delta: 25,
    skill_tier_label: 'Or III',
  }
}

describe('toExplorerRow — adapter session → Explorer', () => {
  it('la colonne Durée lit la durée de JEU du match, pas le temps joué du joueur (cadences)', () => {
    const r = toExplorerRow({ ...makeRow(), duration_seconds: 445, gameplay_duration_seconds: 464 }, false)
    expect(r.duration_seconds).toBe(464)
    expect(toExplorerRow({ ...makeRow(), duration_seconds: 445, gameplay_duration_seconds: undefined }, false).duration_seconds).toBeNull()
  })

  it('mappe les champs clés (escouade, map/mode/playlist, MMR, rating)', () => {
    const r = toExplorerRow(makeRow(), true)
    expect(r.match_id).toBe('m1')
    expect(r.outcome_code).toBe(2)
    expect(r.map_ui).toBe('Tir réel')
    expect(r.mode_ui).toBe('Oddball')
    expect(r.playlist_label).toBe('Ranked Arena')
    expect(r.is_with_friends).toBe(true) // escouade
    expect(r.kills).toBe(13)
    expect(r.kda).toBe(2.6)
    expect(r.team_mmr).toBe(1500)
    expect(r.delta_mmr).toBe(100)
    // Colonne Rang = libellé du PALIER (comme l'Explorer), pas la valeur brute.
    expect(r.rating_type).toBe('CSR')
    expect(r.skill_tier_label).toBe('Or III')
    expect(r.skill_rating_delta).toBe(25) // porteur pour la colonne Δ rang injectée
  })

  it('palier passthrough ; outcome null → DNF(4) ; solo', () => {
    const row = { ...makeRow(), skill_rating_type: 'lusr', skill_tier_label: 'Diamant V', outcome: undefined }
    const r = toExplorerRow(row, false)
    expect(r.rating_type).toBe('LUSR')
    expect(r.skill_tier_label).toBe('Diamant V') // libellé fourni par le backend, tel quel
    expect(r.outcome_code).toBe(4)
    expect(r.is_with_friends).toBe(false) // solo
  })

  // V73-L2 2.5 : le score personnel avait été injecté dans `score_label` (colonne
  // « Score », qui porte le score d'ÉQUIPE sur l'Explorer) — même en-tête, deux
  // sens selon la page. Il a maintenant son propre champ ; `score_label` reste
  // vide côté session, faute de score d'équipe dans le contrat.
  it('score personnel dans personal_score, PAS dans le score d’équipe', () => {
    const r = toExplorerRow(makeRow(), true)
    expect(r.personal_score).toBe(2400)
    expect(r.score_label).toBe('')
  })

  it('score personnel absent → null (pas de 0 trompeur)', () => {
    const r = toExplorerRow({ ...makeRow(), personal_score: undefined }, true)
    expect(r.personal_score).toBeNull()
  })

  it('vignette de la carte : map_thumb_url recopié, absent reste absent', () => {
    const url = '/api/v1/assets/maps/halo_infinite/m/thumb'
    expect(toExplorerRow({ ...makeRow(), map_thumb_url: url }, false).map_thumb_url).toBe(url)
    expect(toExplorerRow(makeRow(), false).map_thumb_url).toBeUndefined()
  })

  it('placement (placement_done/total) mappé', () => {
    const r = toExplorerRow({ ...makeRow(), placement_done: 3, placement_total: 5 }, false)
    expect(r.placement_done).toBe(3)
    expect(r.placement_total).toBe(5)
  })

  it('placement de chaîne perf (perf_placement_done/total) mappé indépendamment (V72-34)', () => {
    const r = toExplorerRow(
      // placement_* absents (schéma généré : number | undefined) = pas de placement
      // de classement ; seul le signal perf est posé — c'est le cas JGtm.
      { ...makeRow(), placement_done: undefined, placement_total: undefined, perf_placement_done: 8, perf_placement_total: 10 },
      false,
    )
    expect(r.perf_placement_done).toBe(8)
    expect(r.perf_placement_total).toBe(10)
    expect(r.placement_done).toBeNull()
  })
})

describe('toExplorerRow — place au tableau des scores', () => {
  it('reprend la place et la taille du lobby de la ligne de session, sans titre de fin de match', () => {
    const r = toExplorerRow({ ...makeRow(), placement: 2, lobby_size: 8 }, false)
    expect(r.lobby_rank).toBe(2)
    expect(r.lobby_size).toBe(8)
    expect(r.final_role).toBeUndefined()
  })

  it('une ligne sans place n’en invente pas', () => {
    const r = toExplorerRow(makeRow(), false)
    expect(r.lobby_rank).toBeNull()
    expect(r.lobby_size).toBeNull()
  })
})

describe('SessionMatchesTable — colonne Placement', () => {
  it('affiche « 2/8 » quand la ligne de session porte une place', () => {
    renderWithProviders(<SessionMatchesTable matches={[{ ...makeRow(), placement: 2, lobby_size: 8 }]} playerSlug="me" />)
    expect(screen.getByTestId('place-cell-rank').textContent).toBe('2/8')
  })

  it('masque la colonne quand aucune ligne de session n’a de place', () => {
    renderWithProviders(<SessionMatchesTable matches={[makeRow()]} playerSlug="me" />)
    expect(screen.queryByRole('columnheader', { name: 'Placement' })).toBeNull()
  })
})

describe('SessionMatchesTable — rendu (réutilise ExplorerMatchesTable)', () => {
  it('rend le tableau Explorer + symbole Escouade + carte mappée', () => {
    renderWithProviders(
      <SessionMatchesTable matches={[makeRow()]} playerSlug="me" variant="full" withFriends />,
    )
    expect(screen.getByTestId('explorer-matches-table')).toBeInTheDocument()
    expect(screen.getByRole('img', { name: 'Escouade' })).toBeInTheDocument() // colonne Solo/Escouade
    expect(screen.getByText('Tir réel')).toBeInTheDocument() // map_name → map_ui
  })

  it('colonne Carte : vignette décorative en fond de cellule quand la ligne en porte une, rien sinon', () => {
    const avec = renderWithProviders(
      <SessionMatchesTable matches={[{ ...makeRow(), map_thumb_url: '/thumb/m1' }]} playerSlug="me" variant="full" />,
    )
    const img = avec.container.querySelector('td img[src="/thumb/m1"]') as HTMLImageElement
    expect(img).not.toBeNull()
    expect(img).toHaveAttribute('alt', '')
    expect(img.closest('td')).toHaveClass('relative')
    expect(img.closest('td')).toHaveTextContent('Tir réel')
    avec.unmount()

    const sans = renderWithProviders(<SessionMatchesTable matches={[makeRow()]} playerSlug="me" variant="full" />)
    expect(sans.container.querySelector('td img[src*="/thumb"]')).toBeNull()
    expect(screen.getByText('Tir réel')).toBeInTheDocument()
  })

  it('solo → symbole Solo', () => {
    renderWithProviders(<SessionMatchesTable matches={[makeRow()]} playerSlug="me" />)
    expect(screen.getByRole('img', { name: 'Solo' })).toBeInTheDocument()
  })

  it('liste vide → pas de tableau (état vide Explorer)', () => {
    renderWithProviders(<SessionMatchesTable matches={[]} playerSlug="me" />)
    expect(screen.queryByTestId('explorer-matches-table')).not.toBeInTheDocument()
  })

  it('variant="compact" (drawer 50%) → mêmes colonnes qu\'en pleine page', () => {
    renderWithProviders(
      <SessionMatchesTable matches={[makeRow()]} playerSlug="me" variant="compact" withFriends />,
    )
    expect(screen.getByTestId('explorer-matches-table')).toBeInTheDocument()
    // Colonnes qui étaient retirées en compact et restent affichées : Solo/Escouade, carte, playlist.
    expect(screen.getByRole('img', { name: 'Escouade' })).toBeInTheDocument() // is_with_friends
    expect(screen.getByText('Tir réel')).toBeInTheDocument() // map_ui
    expect(screen.getByText('Ranked Arena')).toBeInTheDocument() // playlist_label
    // Mode, palier et Δ rang : toujours là.
    expect(screen.getByText('Oddball')).toBeInTheDocument() // mode_ui
    expect(screen.getByText('Or III')).toBeInTheDocument() // skill_tier_label = palier (comme l'Explorer)
    expect(screen.getByText('+25')).toBeInTheDocument() // Δ rang injecté (CSR entier signé)
  })

  it('variant="compact" : l\'enveloppe du tableau défile sur le côté', () => {
    renderWithProviders(
      <SessionMatchesTable matches={[makeRow()]} playerSlug="me" variant="compact" withFriends />,
    )
    const table = screen.getByRole('table')
    expect(table.parentElement).toHaveClass('overflow-x-auto')
  })

  it('variant="full" → toutes les colonnes (carte + playlist visibles)', () => {
    renderWithProviders(
      <SessionMatchesTable matches={[makeRow()]} playerSlug="me" variant="full" withFriends />,
    )
    // Contrôle : en full, les colonnes masquées en compact sont bien présentes.
    expect(screen.getByText('Tir réel')).toBeInTheDocument()
    expect(screen.getByText('Ranked Arena')).toBeInTheDocument()
    expect(screen.getByRole('img', { name: 'Escouade' })).toBeInTheDocument()
    // Δ rang injecté : présent aussi en vue session pleine (comme l'ancien preset).
    expect(screen.getByText('+25')).toBeInTheDocument()
  })

  it('match en placement → colonne Rang affiche le badge unranked_N (prime sur le palier, cohérence Explorer)', () => {
    const row = { ...makeRow(), placement_done: 3, placement_total: 5 }
    renderWithProviders(<SessionMatchesTable matches={[row]} playerSlug="me" variant="full" />)
    // skill_rating_type='csr' → rating_type non-nul → la colonne Note affiche son
    // rang normalement (pas de placement dessus) ; seule la colonne Rang (qui lit
    // placement_done/total indépendamment du rating_type) bascule sur le badge
    // unranked_N = floor(3*10/5) = 6 (même mapping proportionnel que l'Explorer).
    const img = screen.getByAltText('En placement')
    expect(img).toHaveAttribute('src', expect.stringContaining('unranked_6.png'))
    expect(screen.queryByText('Or III')).not.toBeInTheDocument() // placement prime sur le palier
  })

})

// V72-09b : la colonne « Ouvrir sur Halo Waypoint » (I19) est un simple passage
// à travers ExplorerMatchesTable (aucune duplication) — mais AUCUN test existant
// ne couvrait ce consommateur précis (seuls ExplorerMatchesTable.test.tsx et
// SquadSynergyHistoryTable.test.tsx l'assertaient). Couverture manquante = seul
// filet qui aurait détecté une régression de gating sur cette page spécifique.
describe('SessionMatchesTable — colonne « Ouvrir sur Halo Waypoint » (I19, V72-09b)', () => {
  const WAYPOINT_LABEL = 'Ouvrir sur Halo Waypoint'

  it('vue full : lien Waypoint présent avec un href valide (capability fail-open + pref ON par défaut)', () => {
    renderWithProviders(
      <SessionMatchesTable matches={[makeRow()]} playerSlug="Joueur90001" variant="full" />,
    )
    const link = screen.getByRole('link', { name: WAYPOINT_LABEL })
    expect(link).toHaveAttribute(
      'href',
      'https://www.halowaypoint.com/halo-infinite/players/Joueur90001/matches/m1',
    )
  })

  it('vue compact (drawer) : colonne Waypoint présente, comme en pleine page', () => {
    renderWithProviders(
      <SessionMatchesTable matches={[makeRow()]} playerSlug="Joueur90001" variant="compact" />,
    )
    expect(screen.getByRole('link', { name: WAYPOINT_LABEL })).toBeInTheDocument()
  })
})

// ─── Le score d'ÉQUIPE est absent des DEUX vues ────────────────────────────
//
// La page Session a deux rendus : étendu (`full`) et compacté (`compact`, le drawer de
// comparaison). Aucun des deux n'affiche de score d'équipe, et ce n'est pas un réglage
// esthétique : `SessionDetailMatchRow` ne PORTE aucun score d'équipe (elle a le score
// personnel et le score de performance), si bien que la colonne afficherait du vide.
//
// Ce test épingle l'invariant parce qu'il est la raison pour laquelle la page Session est
// restée hors du chantier « afficher les manches » (ADR 0032) : on ne rend pas cohérent un
// nombre qui n'existe pas. Le jour où la session portera un score d'équipe, ce test tombera
// et rappellera qu'il faut alors le faire passer par analysis.ReadTeamScore comme les cinq
// autres surfaces.
describe('SessionMatchesTable — aucun score d’équipe, dans aucune des deux vues', () => {
  it('vue étendue : la colonne Score d’équipe est masquée', () => {
    renderWithProviders(
      <SessionMatchesTable matches={[makeRow()]} playerSlug="me" variant="full" withFriends />,
    )
    expect(screen.getByTestId('explorer-matches-table')).toBeInTheDocument()
    // L'en-tête « Score » de l'Explorer désigne le score d'ÉQUIPE ; il ne doit pas paraître.
    // (« Score personnel » est un en-tête distinct, sur deux lignes, et reste affiché.)
    expect(screen.queryByRole('columnheader', { name: /^Score$/ })).not.toBeInTheDocument()
  })

  it('vue compactée : la colonne Score d’équipe est masquée aussi', () => {
    renderWithProviders(
      <SessionMatchesTable matches={[makeRow()]} playerSlug="me" variant="compact" withFriends />,
    )
    expect(screen.getByTestId('explorer-matches-table')).toBeInTheDocument()
    expect(screen.queryByRole('columnheader', { name: /^Score$/ })).not.toBeInTheDocument()
  })

  it('la ligne adaptée ne transporte AUCUN score d’équipe', () => {
    // Ceinture et bretelles : même si la colonne était ré-affichée par erreur, il n'y
    // aurait rien à montrer — c'est la donnée qui manque, pas seulement l'affichage.
    expect(toExplorerRow(makeRow(), true).score_label).toBe('')
  })
})
