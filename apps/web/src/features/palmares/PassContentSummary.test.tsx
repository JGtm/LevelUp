/**
 * Tests — PassContentSummary : posé sur une image sous voile sombre (`onImage`), le résumé écrit en texte clair
 * et en filets clairs, jamais en couleurs du thème (illisibles en thème clair) ; hors image il garde celles du thème.
 */
import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'

import type { SeasonPassContentSummary } from '@/lib/api/types'
import { PassContentSummary, type ContentLabels } from './PassContentSummary'

const LABELS: ContentLabels = {
  creditsLabel: 'cR',
  spartanPointsLabel: 'Pts Spartan',
  xpBoostsLabel: 'Boosts',
  challengeSwapsLabel: 'Relances',
  cosmeticsLabel: 'Cosmétiques',
  armorLabel: 'Armure',
  cosmeticsSplitLabel: 'Autres',
  tiersLabel: 'paliers',
  rarityTitle: 'Raretés',
  typeTitle: 'Types',
}

const CONTENT: SeasonPassContentSummary = {
  total_tiers: 100,
  credits: 5000,
  xp_boosts: 3,
  cosmetics_total: 40,
  rarity_breakdown: { legendary: 4, epic: 10, common: 26 },
}

const THEME_INK = /\b(text-foreground|text-muted-foreground|bg-border)\b/

describe('PassContentSummary', () => {
  it('sur image : aucune couleur de texte ni de filet du thème', () => {
    const { container } = render(<PassContentSummary content={CONTENT} labels={LABELS} locale="fr" compact onImage />)
    expect(container.innerHTML).not.toMatch(THEME_INK)
    expect(container.innerHTML).toContain('text-on-scrim')
  })

  it('hors image : les couleurs du thème restent', () => {
    const { container } = render(<PassContentSummary content={CONTENT} labels={LABELS} locale="fr" compact />)
    expect(container.innerHTML).toMatch(THEME_INK)
    expect(container.innerHTML).not.toContain('text-on-scrim')
  })
})
