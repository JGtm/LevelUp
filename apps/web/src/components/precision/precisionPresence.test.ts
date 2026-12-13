import { describe, expect, it } from 'vitest'

import type { PrecisionBlock } from '@/lib/api/types'

import { hasPrecisionBlock } from './precisionPresence'

const block = (shots: number, weapons: PrecisionBlock['weapons']): PrecisionBlock => ({
  total: { label: 'Toutes armes', shots, hits: 0, accuracy: 0, zones: { state: 'unknown' }, head: { state: 'unknown' } },
  weapons,
  zones_capable: true,
  detail: 'available',
  match_count: 1,
})

describe('hasPrecisionBlock', () => {
  it('absent, ou sans tir ni arme : rien à montrer', () => {
    expect(hasPrecisionBlock(undefined)).toBe(false)
    expect(hasPrecisionBlock(null)).toBe(false)
    expect(hasPrecisionBlock(block(0, []))).toBe(false)
    expect(hasPrecisionBlock(block(0, null))).toBe(false)
  })

  it('un total avec des tirs suffit (film incomplet ou non lu) ; une arme suffit aussi', () => {
    expect(hasPrecisionBlock(block(12, null))).toBe(true)
    const weapon = { label: 'BR75', shots: 5, hits: 2, accuracy: 0.4, zones: { state: 'unknown' }, head: { state: 'known' } }
    expect(hasPrecisionBlock(block(0, [weapon]))).toBe(true)
  })
})
