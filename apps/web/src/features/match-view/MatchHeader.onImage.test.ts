import { describe, expect, it } from 'vitest'

import { ON_IMAGE_PENDING_CHIP_CLASS } from './MatchHeader.onImage'

describe('MatchHeader.onImage', () => {
  it('la pastille d’attente du bandeau sombre n’utilise aucune couleur du thème', () => {
    expect(ON_IMAGE_PENDING_CHIP_CLASS).not.toMatch(/(?<![-\w])(text-muted-foreground|text-foreground|bg-muted\S*|border-border|border-info\S*)/)
    expect(ON_IMAGE_PENDING_CHIP_CLASS).toContain('text-on-scrim')
    expect(ON_IMAGE_PENDING_CHIP_CLASS).toContain('bg-scrim')
  })
})
