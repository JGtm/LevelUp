/**
 * Tests — la forme de quelques lignes du fil : le pictogramme d'une ligne d'objectif vient APRÈS le pseudo du joueur ;
 * une réplique n'a plus de pictogramme de bulle (le haut-parleur reste) ; les infobulles du fil tiennent en une phrase
 * courte, dans les deux langues.
 */
import { cleanup, render } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import type { ReplayTeamCascades } from '../hooks/useTeamCascades'
import { REPLAY_TEXT } from '../i18n/i18n'
import type { FeedEventLine } from '../model/feedEventLines'
import type { FeedGridShape } from '../model/feedGridShape'
import type { ReplayFeedEntry } from '../model/killFeedLogic'
import { FeedLine } from './ReplayFeedLines'

vi.mock('@/lib/accessibility', () => ({
  resolveToken: (token: string) => `var(${token})`,
  tokenCssVar: (token: string) => `var(--ac-${token})`,
}))

afterEach(cleanup)

const META = new Map([['me', { gamertag: 'Alpha' }]])
const TEAMS: ReplayTeamCascades = { allyOf: () => null, labelOf: (id) => `Camp ${id}` }
const SHAPE: FeedGridShape = { lieu: false, marques: 0, medailles: 0, tueurCar: 8, victimeCar: 8 }
const BASE = { key: 'e', replayMs: 5_000, kill: null, medal: null, death: null } as const

function ligne(entry: ReplayFeedEntry, locale: 'fr' | 'en' = 'fr') {
  const { container } = render(
    <ul>
      <FeedLine
        entry={entry}
        inkOf={() => 'var(--ac-neutral)'}
        xuidMeta={META}
        marks={new Map()}
        locale={locale}
        teams={TEAMS}
        gridShape={SHAPE}
      />
    </ul>,
  )
  return container.querySelector('li') as HTMLElement
}

const evenement = (line: unknown): ReplayFeedEntry => ({ ...BASE, event: line as FeedEventLine })

/** Le rôle de chaque enfant d'une ligne, dans l'ordre : l'instant, un pictogramme, ou du texte. */
const roles = (li: HTMLElement) =>
  [...li.children].map((c) => (c.getAttribute('data-feed-col') ?? (c.matches('svg') || c.querySelector('svg') ? 'pictogramme' : 'texte')))

describe('ligne d’objectif — le pictogramme suit le pseudo', () => {
  it('capture : horloge, pseudo, pictogramme, puis l’action', () => {
    const li = ligne(evenement({ family: 'objectives', xuid: 'me', stat: 'flag_captures' }))
    expect(roles(li)).toEqual(['instant', 'texte', 'pictogramme', 'texte'])
    expect(li.children[1].textContent).toBe('Alpha')
  })

  it('crâne : horloge, pseudo, pictogramme, puis l’action', () => {
    const li = ligne(evenement({ family: 'objectives', kind: 'skull', xuid: 'me', change: 'taken' }))
    expect(roles(li)).toEqual(['instant', 'texte', 'pictogramme', 'texte'])
    expect(li.children[1].textContent).toBe('Alpha')
  })
})

describe('ligne de réplique — pas de bulle, le haut-parleur reste', () => {
  const replique = (voice: boolean) =>
    evenement({ family: 'replies', xuid: 'me', text: 'Ennemi aperçu !', voice, chatterFamily: 'enemy' })

  it('sans voix : aucun pictogramme', () => {
    expect(ligne(replique(false)).querySelectorAll('svg')).toHaveLength(0)
  })

  it('avec voix : le seul pictogramme est le haut-parleur, après le pseudo', () => {
    const li = ligne(replique(true))
    expect(li.querySelectorAll('svg')).toHaveLength(1)
    expect(roles(li)).toEqual(['instant', 'texte', 'pictogramme', 'texte'])
  })
})

describe('infobulles : une phrase courte, dans les deux langues', () => {
  const MAX = 60

  it.each(['fr', 'en'] as const)('mort sans tueur (%s) : l’infobulle est la phrase courte', (locale) => {
    const t = REPLAY_TEXT[locale]
    const li = ligne({ ...BASE, death: { replayMs: 5_000, xuid: 'me', kind: '', img: '', tinted: false, proven: true } }, locale)
    expect(li.getAttribute('title')).toBe(t.killFeedDeathHint)
  })

  it.each(['fr', 'en'] as const)('les textes d’infobulle du fil tiennent en une phrase courte (%s)', (locale) => {
    const t = REPLAY_TEXT[locale]
    for (const texte of [
      t.killFeedFocusHint,
      t.killFeedNoAssistHint,
      t.killFeedDeathHint,
      t.presenceJoinedHint,
      t.presenceLeftHint,
      t.presenceJoinedDerivedHint,
      t.presenceLeftDerivedHint,
    ]) {
      expect(texte.length, texte).toBeLessThanOrEqual(MAX)
      expect(texte.split(/[.!?] /), texte).toHaveLength(1)
    }
  })
})
