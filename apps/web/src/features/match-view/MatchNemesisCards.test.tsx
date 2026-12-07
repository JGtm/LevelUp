/**
 * Tests — MatchNemesisCards : les deux cartes lisent les éliminations du fil (`highlight_events`)
 * par la fonction commune des antagonistes ; dessin, textes et état vide inchangés.
 */
import type { RenderResult } from '@testing-library/react'
import type { ReactElement } from 'react'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import { testReplayDoc } from '@/features/match-replay/test/testDoc'
import type { MatchHighlightEvent, MatchScoreboardRow, MatchViewHeader } from '@/lib/api/types'
import { renderWithProviders } from '@/test/render-utils'
import { MATCH_VIEW_TEXT } from './i18n'
import { MatchNemesisCards } from './MatchNemesisCards'

// Le rejeu du match : absent par défaut (repli sur le fil de la base), posé par les cas qui lisent le film.
const replayMock = vi.hoisted(() => ({ doc: null as unknown }))
vi.mock('@/lib/replay/queries', () => ({ useMatchReplay: () => ({ data: replayMock.doc }) }))
beforeEach(() => {
  replayMock.doc = null
})

const HEADER = { replay_available: false, t0_ms: 20_000, gameplay_duration_seconds: 200 } as unknown as MatchViewHeader
const COMMON = { playerSlug: 'joueur', matchId: 'm1', header: HEADER, locale: 'fr' as const }

function renderCards(ui: ReactElement): RenderResult {
  return renderWithProviders(ui)
}

const t = MATCH_VIEW_TEXT.fr

function row(xuid: string, teamSide: string, gamertag: string): MatchScoreboardRow {
  return { xuid, gamertag, is_me: xuid === 'me', outcome: 'win', team_side: teamSide }
}

const SCOREBOARD = [row('me', 'eagle', 'Moi'), row('e1', 'cobra', 'Rival Un'), row('e2', 'cobra', 'Rival Deux')]

function kill(actor: string, victim: string, tMs: number): MatchHighlightEvent {
  return { event_type: 'kill', actor_xuid: actor, victim_xuid: victim, event_time_ms: tMs }
}

describe('MatchNemesisCards', () => {
  it('nomme la némésis et le souffre-douleur avec leurs comptes', () => {
    const events = [kill('e1', 'me', 1000), kill('e1', 'me', 2000), kill('me', 'e2', 3000)]
    const { container } = renderCards(<MatchNemesisCards events={events} scoreboard={SCOREBOARD} meXUID="me" {...COMMON} t={t} />)
    const text = container.textContent ?? ''
    expect(text).toContain(t.combatNemesisTitle)
    expect(text).toContain('Rival Un')
    expect(text).toContain(t.combatKilledMeFmt(2))
    expect(text).toContain(t.combatBullyTitle)
    expect(text).toContain('Rival Deux')
    expect(text).toContain(t.combatIKilledFmt(1))
  })

  it('garde les deux cartes titrées et leur état vide quand rien ne se compte', () => {
    const { container } = renderCards(<MatchNemesisCards events={[]} scoreboard={SCOREBOARD} meXUID="me" {...COMMON} t={t} />)
    const text = container.textContent ?? ''
    expect(text).toContain(t.combatNemesisTitle)
    expect(text).toContain(t.combatBullyTitle)
    expect(text.split(t.combatNoNemesis).length - 1).toBe(2)
    expect(text).not.toContain(t.combatKilledMeFmt(0))
    expect(text).not.toContain(t.combatIKilledFmt(0))
  })

  it('sur une égalité finale, la carte porte le tenant du titre', () => {
    const events = [kill('e1', 'me', 1000), kill('e2', 'me', 2000), kill('e2', 'me', 3000), kill('e1', 'me', 4000)]
    const { container } = renderCards(<MatchNemesisCards events={events} scoreboard={SCOREBOARD} meXUID="me" {...COMMON} t={t} />)
    expect(container.textContent).toContain('Rival Deux')
    expect(container.textContent).not.toContain('Rival Un')
  })
})

describe('MatchNemesisCards — fond sombre dans les deux thèmes (D-24)', () => {
  it('le texte est clair sur un fond qui ne suit pas le thème', () => {
    const events = [kill('e1', 'me', 1000)]
    const { container } = renderCards(<MatchNemesisCards events={events} scoreboard={SCOREBOARD} meXUID="me" {...COMMON} t={t} />)
    const html = container.innerHTML
    expect(html).toContain('text-on-scrim')
    expect(html).not.toMatch(/(?<![-\w])bg-card(?![-\w])/)
    expect(html).toContain('bg-card-dark')
  })
})

describe('MatchNemesisCards — pas de barre de couleur sur le bord gauche (D-11)', () => {
  it('aucune barre posée sur le bord gauche des cartes', () => {
    const { container } = renderCards(<MatchNemesisCards events={[kill('e1', 'me', 1000)]} scoreboard={SCOREBOARD} meXUID="me" {...COMMON} t={t} />)
    expect(container.querySelector('.absolute')).toBeNull()
  })
})

describe('MatchNemesisCards — le rejeu du match, quand il existe (les bots comptent comme sur le rejeu)', () => {
  it('un bot qui élimine le joueur est sa némésis ; sans rejeu, la carte garde la lecture de la base', () => {
    const events = [kill('e1', 'me', 1000)]
    const doc = testReplayDoc({
      frameCount: 3_000,
      frameIntervalMs: 100,
      originMs: 5_000,
      roster: [
        { xuid: 'me', name: 'Moi', filmIndex: 0, team: 0 },
        { xuid: 'e1', name: 'Rival Un', filmIndex: 1, team: 1 },
        { xuid: '', bot: true, name: '343 Mickey [bot]', filmIndex: 2, team: 1 },
      ],
      tracks: [],
      eliminations: [
        { t: 100, xuid: 'bot:343 Mickey [bot]', victim: 'me' },
        { t: 200, xuid: 'bot:343 Mickey [bot]', victim: 'me' },
      ],
    } as never)

    const sansFilm = renderCards(<MatchNemesisCards events={events} scoreboard={SCOREBOARD} meXUID="me" {...COMMON} t={t} />)
    expect(sansFilm.container.textContent).toContain('Rival Un')
    expect(sansFilm.container.textContent).not.toContain('343 Mickey')
    sansFilm.unmount()

    replayMock.doc = doc
    const avecFilm = renderCards(
      <MatchNemesisCards events={events} scoreboard={SCOREBOARD} meXUID="me" {...COMMON} header={{ ...HEADER, replay_available: true }} t={t} />,
    )
    expect(avecFilm.container.textContent).toContain('343 Mickey')
    expect(avecFilm.container.textContent).toContain(t.combatKilledMeFmt(2))
  })
})
