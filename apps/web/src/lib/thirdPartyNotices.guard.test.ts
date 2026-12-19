/**
 * Garde des mentions livrées : l'installateur du bureau embarque `apps/desktop/THIRD_PARTY_NOTICES.md`. La scène du
 * rejeu 3D y figure avec la ligne de copyright de son auteur et le terme additionnel de la clause 7(b) de l'AGPL (à
 * reprendre dans toute copie), puis ses composants tiers dont la licence demande que l'avis soit repris.
 */
import { readFileSync } from '@/lib/srcFs.testutil'
import { resolve } from 'node:path'
import { describe, expect, it } from 'vitest'

const NOTICES = readFileSync(resolve(__dirname, '../../../desktop/THIRD_PARTY_NOTICES.md'), 'utf-8')

describe('THIRD_PARTY_NOTICES.md : la scène 3D', () => {
  it.each([
    ['la ligne de copyright de l’auteur de la scène', 'Copyright (C) 2026 Jordan Hewitt (https://github.com/llampwall)'],
    ['le terme additionnel de la clause 7(b)', 'Additional term under section 7(b) of the GNU AGPL v3'],
    ['la préservation de l’attribution dans les mentions légales', 'must include that author attribution'],
    ['Ekur et sa licence', 'Copyright (c) 2026 The Halo Archive, GPL-3.0-or-later'],
    ['Basis Universal et sa licence Apache-2.0', 'Copyright (c) 2016-2026 Binomial LLC'],
    ['meshoptimizer et sa licence MIT', 'Copyright (c) 2016-2026 Arseny Kapoulkine'],
    ['l’AGPL-3.0 de la scène', 'GNU Affero General Public License'],
  ])('porte %s', (_what, text) => {
    expect(NOTICES).toContain(text)
  })
})
