/**
 * Tests — LES TEMPS FORTS DANS LA VRAIE PAGE DU REJEU : un repère par moment sur la frise des deux barres (Standard et
 * Cinéma), un clic qui fait suivre son joueur par la caméra, un match sans temps forts sans aucun repère, et le lien
 * « Voir dans le rejeu » (`?follow=`) qui ouvre le rejeu avec ce joueur suivi.
 */
import { act, fireEvent, screen, waitFor } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { REPLAY_TEXT } from './i18n/i18n'
import { goToFrame, mountReplayPage, serveHighlights, smallDoc, stubReplayPage, unstubReplayPage } from './test/replayPageHarness'
import { ROUTE } from './test/replayPageRouter'

vi.mock('@tanstack/react-router', async (importOriginal) =>
  (await import('./test/replayPageRouter')).routerMock(await importOriginal<typeof import('@tanstack/react-router')>()),
)

const DOC = smallDoc()
const [JOUEUR] = DOC.roster ?? []
const XUID = JOUEUR.xuid
const NOM = JOUEUR.name as string
const PAS_MS = DOC.frameIntervalMs ?? 100

function moment(id: string, frame: number) {
  return {
    id,
    rank: 1,
    kind: 'series',
    kind_label: 'Série',
    score: 3,
    xuid: XUID,
    gamertag: NOM,
    start_replay_ms: frame * PAS_MS,
    end_replay_ms: (frame + 80) * PAS_MS,
    start_match_ms: frame * PAS_MS,
    end_match_ms: (frame + 80) * PAS_MS,
    clip_duration_s: 8,
  }
}

const REPERES = /^Temps fort : Série/

beforeEach(() => {
  stubReplayPage()
  vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockImplementation(
    () => ({ width: 1000, height: 600, top: 0, left: 0, right: 1000, bottom: 600, x: 0, y: 0, toJSON: () => ({}) }),
  )
})

afterEach(() => {
  unstubReplayPage()
})

describe('ReplayPage : les temps forts sur la frise', () => {
  it('Standard : un repère par moment, nommé, sur la rangée « Temps forts »', async () => {
    serveHighlights([moment('a', 100), moment('b', 300)])
    await mountReplayPage(DOC)
    await waitFor(() => expect(screen.getAllByRole('button', { name: REPERES })).toHaveLength(2))
    expect(screen.getByText('Temps forts')).toBeInTheDocument()
  })

  it('un match sans temps forts : aucun repère, aucune rangée', async () => {
    serveHighlights(null)
    await mountReplayPage(DOC)
    await waitFor(() => expect(screen.getAllByRole('slider').length).toBeGreaterThan(0))
    expect(screen.queryByRole('button', { name: REPERES })).not.toBeInTheDocument()
    expect(screen.queryByText('Temps forts')).not.toBeInTheDocument()
  })

  it('Cinéma : les repères sont sur la frise compacte, et un clic fait suivre le joueur du moment par la caméra', async () => {
    serveHighlights([moment('a', 100)])
    await mountReplayPage(DOC)
    await waitFor(() => expect(screen.getAllByRole('button', { name: REPERES })).toHaveLength(1))
    goToFrame('cinema')
    const repere = await screen.findByRole('button', { name: REPERES })
    expect(screen.getByRole('button', { name: REPLAY_TEXT.fr.roster.camera })).toBeInTheDocument()

    fireEvent.click(repere)

    await waitFor(() =>
      expect(screen.getByRole('button', { name: REPLAY_TEXT.fr.roster.cameraFollowFmt(NOM) })).toBeInTheDocument(),
    )
  })
})

describe('ReplayPage : le lien « Voir dans le rejeu » d’un temps fort', () => {
  it('`?follow=<xuid>` : la caméra suit ce joueur dès l’ouverture', async () => {
    ROUTE.search = { t: String(100 * PAS_MS), clock: 'moment', follow: XUID }
    serveHighlights([moment('a', 100)])
    await mountReplayPage(DOC)
    act(() => goToFrame('cinema'))
    await waitFor(() =>
      expect(screen.getByRole('button', { name: REPLAY_TEXT.fr.roster.cameraFollowFmt(NOM) })).toBeInTheDocument(),
    )
  })

  it('sans `follow` : personne n’est suivi', async () => {
    ROUTE.search = { t: String(100 * PAS_MS), clock: 'moment' }
    serveHighlights([moment('a', 100)])
    await mountReplayPage(DOC)
    act(() => goToFrame('cinema'))
    expect(await screen.findByRole('button', { name: REPLAY_TEXT.fr.roster.camera })).toBeInTheDocument()
  })
})
