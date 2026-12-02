import { describe, expect, it } from 'vitest'

import { migrateRelationsPrefs, useRelationsPrefsStore } from './relationsPrefsStore'

describe('migrateRelationsPrefs', () => {
  it('v1 → v2 : réinitialise includeNeverFaced à false, préserve filter', () => {
    const v1 = { filter: 'rivals', includeFriends: true, heatmapMode: 'day' }
    const out = migrateRelationsPrefs(v1, 1)
    expect(out.includeNeverFaced).toBe(false)
    expect(out.filter).toBe('rivals')
    // L'ancienne clé de sémantique trompeuse est supprimée.
    expect((out as unknown as Record<string, unknown>).includeFriends).toBeUndefined()
  })

  it("v0 → v3 : includeNeverFaced défaut false, l'ancien daypart finit sur la vue par défaut", () => {
    const v0 = { filter: 'all', heatmapMode: 'daypart', includeFriends: false }
    const out = migrateRelationsPrefs(v0, 0)
    expect(out.heatmapMode).toBe('daymoment')
    expect(out.includeNeverFaced).toBe(false)
    expect((out as unknown as Record<string, unknown>).includeFriends).toBeUndefined()
  })

  it('state persisté vide / indéfini → défauts sûrs', () => {
    const out = migrateRelationsPrefs(undefined, 1)
    expect(out.includeNeverFaced).toBe(false)
  })

  // v2 → v3 : la décision est « vue par défaut » — le choix mémorisé ne survit pas, UNE fois.
  it('v2 → v3 : un découpage mémorisé (heure ou jour) passe à « par jour et moment »', () => {
    for (const mode of ['hour', 'day']) {
      const out = migrateRelationsPrefs({ filter: 'core', includeNeverFaced: true, heatmapMode: mode }, 2)
      expect(out.heatmapMode).toBe('daymoment')
      // Le reste des préférences est conservé.
      expect(out.filter).toBe('core')
      expect(out.includeNeverFaced).toBe(true)
    }
  })

  it("v3 : un état déjà migré garde le choix de l'utilisateur", () => {
    expect(migrateRelationsPrefs({ heatmapMode: 'hour' }, 3).heatmapMode).toBe('hour')
    expect(migrateRelationsPrefs({ heatmapMode: 'day' }, 3).heatmapMode).toBe('day')
  })
})

describe('useRelationsPrefsStore', () => {
  it('ouvre par défaut sur « par jour et moment »', () => {
    expect(useRelationsPrefsStore.getInitialState().heatmapMode).toBe('daymoment')
  })

  it('mémorise la version 3 du schéma', () => {
    expect(useRelationsPrefsStore.persist.getOptions().version).toBe(3)
  })
})
