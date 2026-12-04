import { describe, expect, it } from 'vitest'

import type { WatcherPlayerStatus } from '@/lib/api/types'
import { watcherRowKeys } from './watcherRowKeys'

const p = (gamertag: string, xuid: string): WatcherPlayerStatus => ({ gamertag, xuid, state: 'Watching', in_game: false, state_since: '', state_duration: '' })

describe('watcherRowKeys', () => {
  it('donne une clé distincte à chaque entrée, même pour un joueur listé deux fois', () => {
    const a1 = p('alpha', '1')
    const a2 = p('alpha', '1')
    const b = p('bravo', '')
    const keys = watcherRowKeys([a1, b, a2])
    expect(new Set(keys.values()).size).toBe(3)
    expect(keys.get(a1)).toBe('1#0')
    expect(keys.get(a2)).toBe('1#1')
    expect(keys.get(b)).toBe('bravo#0')
  })
})
