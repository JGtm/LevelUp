import { describe, expect, it } from 'vitest'

import { engagementYAxisName } from './engagementAxisName'

describe('engagementYAxisName', () => {
  it('en français, titre traduit et plage du zoom automatique', () => {
    expect(engagementYAxisName(2, 9, 'fr')).toBe('événements / min (zoom auto 2..9)')
  })

  it('en anglais, titre anglais et plage du zoom automatique', () => {
    expect(engagementYAxisName(2, 9, 'en')).toBe('events / min (auto-zoom 2..9)')
  })
})
