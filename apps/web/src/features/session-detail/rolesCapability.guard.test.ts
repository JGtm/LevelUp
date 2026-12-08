/**
 * Garde-rail — LA CLÉ `roles` DE LA PAGE DE DÉTAIL D'UNE SESSION SUIT LA CAPACITÉ `replay`.
 *
 * Les rôles MVP et LVP n'existent que sur un titre qui décode le film (capacité `replay` côté web,
 * `film.role_timeline` côté serveur). La page lit cette capacité une fois (`hasFilmDecoder`) et la donne
 * aux deux endroits qui posent la clé : les rangées du tiroir de comparaison (`sessionRowKeys`) et la
 * carte de chaque colonne (`_chartSections`). Un des deux qui s'en détache, et la carte apparaît sur un
 * titre sans film, ou disparaît sur un titre avec.
 */
import { describe, expect, it } from 'vitest'

import type { SessionPageResponse } from '@/lib/api/types'

import { sessionRowKeys, sessionSectionKeys } from './_sections'

const sources = import.meta.glob(['/src/features/session-detail/SessionDetailPage.tsx', '/src/features/session-detail/_chartSections.tsx'], {
  query: '?raw',
  import: 'default',
  eager: true,
}) as Record<string, string>

const source = (name: string): string => {
  const hit = Object.entries(sources).find(([path]) => path.endsWith(`/${name}`))
  if (!hit) throw new Error(`source introuvable : ${name}`)
  return hit[1]
}

const FILM_GATE = /const hasFilmDecoder = useCapability\('replay'\)/

describe('garde-rail — la clé des rôles suit la capacité de rejeu', () => {
  it('la page lit la capacité `replay` et la passe aux rangées du tiroir', () => {
    const page = source('SessionDetailPage.tsx')
    expect(page).toMatch(FILM_GATE)
    expect(page).toMatch(/sessionRowKeys\(data, hasFilmDecoder\)/)
  })

  it('les cartes de colonne posent `roles` sous la même capacité, et nulle part ailleurs', () => {
    const charts = source('_chartSections.tsx')
    expect(charts).toMatch(FILM_GATE)
    const poses = charts.match(/roles:\s*</g) ?? []
    expect(poses).toHaveLength(1)
    expect(charts).toMatch(/\.\.\.\(hasFilmDecoder \? \{ roles: </)
  })

  it('sans capacité, la clé est absente ; avec, elle est présente (colonne et rangées du tiroir)', () => {
    const presence = { coordination: false, range: false } as Parameters<typeof sessionSectionKeys>[0]
    expect(sessionSectionKeys(presence)).not.toContain('roles')
    expect(sessionSectionKeys({ ...presence, roles: true })).toContain('roles')
    const data = { matches: [], compare_matches: [] } as unknown as SessionPageResponse
    expect(sessionRowKeys(data, false)).not.toContain('roles')
    expect(sessionRowKeys(data, true)).toContain('roles')
  })
})
