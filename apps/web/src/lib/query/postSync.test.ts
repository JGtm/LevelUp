import { describe, expect, it } from 'vitest'
import { QueryClient } from '@tanstack/react-query'
import { queryKeys } from './keys'
import { invalidateAfterSync } from './postSync'

describe('invalidateAfterSync', () => {
  it('invalide le parcours, la progression, le profil, les objectifs et l orientation d escouade', async () => {
    const qc = new QueryClient()
    const seeds = [
      queryKeys.ascensionJourney('jg', 'halo_infinite', 'fr', '', 50),
      queryKeys.ascensionProgress('jg', 'halo_infinite', 'fr'),
      queryKeys.ascensionProfile('jg', 'halo_infinite', '90d', 'all', 'fr'),
      queryKeys.squad.challenges('sq-1', 'halo_infinite', 'fr'),
      queryKeys.squad.orientation('sq-1', 'jg', 'halo_infinite', 'fr'),
      queryKeys.filtersResolveAll('jg'),
    ]
    const untouched = queryKeys.ascensionJourney('autre', 'halo_infinite', 'fr', '', 50)
    for (const key of [...seeds, untouched]) qc.setQueryData(key, { ok: true })

    invalidateAfterSync(qc, 'jg', 'halo_infinite')

    for (const key of seeds) expect(qc.getQueryState(key)?.isInvalidated, JSON.stringify(key)).toBe(true)
    expect(qc.getQueryState(untouched)?.isInvalidated).toBe(false)
  })
})
