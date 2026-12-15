/** Lignes par rôle alignées entre N blocs : ordre du premier bloc, lignes grisées, dépliage, groupe « Autres ». */
import { describe, expect, it } from 'vitest'

import { DEFAULT_PRECISION_SORT, type PrecisionLineRow, type PrecisionRow } from './precisionBlock.logic'
import { precisionRoleKey, precisionRoleRows, toggleExpanded, type PrecisionRoleOptions } from './precisionRoles.logic'
import { blockOf, classedLine } from './precisionZones.testutil'

const L = classedLine
const none: ReadonlySet<string> = new Set()
const opts = (over: Partial<PrecisionRoleOptions> = {}): PrecisionRoleOptions => ({
  sort: DEFAULT_PRECISION_SORT,
  expanded: none,
  locale: 'fr',
  absent: 'not_in_session',
  ...over,
})
const keys = (rows: readonly PrecisionRow[]) => rows.map((r) => r.key)
const childKeys = (row: PrecisionRow) => (row.off ? [] : keys(row.group?.children ?? []))
const line = (row: PrecisionRow) => row as PrecisionLineRow

const A = blockOf([
  L('br75', 'BR75', 'shoulder', 'precision', 200, 90),
  L('mk50', 'MK50', 'shoulder', 'precision', 50, 20),
  L('ar', 'AR', 'shoulder', 'automatic', 300, 100),
  L('sidekick', 'Sidekick', 'sidearm', 'sidearm', 100, 50),
  L('vague', 'Vague', undefined, undefined, 40, 10),
])
const B = blockOf([
  L('ar', 'AR', 'shoulder', 'automatic', 100, 40),
  L('sniper', 'S7', 'heavy', 'sniper', 500, 200),
  L('br75', 'BR75', 'shoulder', 'precision', 10, 5),
])

describe('un seul bloc', () => {
  const [rows] = precisionRoleRows([A], opts())

  it('une ligne par rôle, rangées par tirs décroissants, « Autres » en dernier', () => {
    expect(keys(rows)).toEqual(['role:automatic', 'role:precision', 'role:sidearm', 'role:__other'])
    expect(line(rows[3]).label).toBe('Autres')
  })

  it('la ligne d’un rôle est la somme de ses armes, avec « N armes · X tirs » dessous', () => {
    const precision = line(rows[1])
    expect(precision).toMatchObject({ label: expect.any(String), line: { shots: 250, hits: 110 } })
    expect(precision.sub).toMatch(/^2 armes · 250\s+tirs$/)
  })

  it('les armes d’un rôle sont rangées par le tri, repliées par défaut', () => {
    expect(line(rows[1]).group?.expanded).toBe(false)
    expect(childKeys(rows[1])).toEqual(['br75', 'mk50'])
    const [asc] = precisionRoleRows([A], opts({ sort: { key: 'shots', dir: 'asc' } }))
    expect(childKeys(asc.find((r) => r.key === 'role:precision')!)).toEqual(['mk50', 'br75'])
    expect(keys(asc)).toEqual(['role:sidearm', 'role:precision', 'role:automatic', 'role:__other'])
  })

  it('le tri par précision range les rôles sur leur précision réunie', () => {
    const [byAcc] = precisionRoleRows([A], opts({ sort: { key: 'accuracy', dir: 'desc' } }))
    expect(keys(byAcc.slice(0, 3))).toEqual(['role:sidearm', 'role:precision', 'role:automatic'])
  })

  it('un rôle déplié l’est dans son état', () => {
    const [open] = precisionRoleRows([A], opts({ expanded: new Set([precisionRoleKey('precision')]) }))
    expect(line(open.find((r) => r.key === 'role:precision')!).group?.expanded).toBe(true)
    expect(line(open.find((r) => r.key === 'role:automatic')!).group?.expanded).toBe(false)
  })

  it('les armes portent leur classe, en retrait', () => {
    const child = line(line(rows[1]).group!.children[0])
    expect(child.weaponClass).toBe('shoulder')
    expect(child.indent).toBe(true)
  })
})

describe('deux blocs alignés', () => {
  const [left, right] = precisionRoleRows([A, B], opts())

  it('mêmes lignes dans le même ordre, celui du premier bloc puis ce qu’il n’a pas', () => {
    expect(keys(left)).toEqual(['role:automatic', 'role:precision', 'role:sidearm', 'role:sniper', 'role:__other'])
    expect(keys(right)).toEqual(keys(left))
  })

  it('un rôle absent d’un bloc est une ligne grisée', () => {
    expect(right.find((r) => r.key === 'role:sidearm')?.off).toBe('not_in_session')
    expect(left.find((r) => r.key === 'role:sniper')?.off).toBe('not_in_session')
  })

  it('dans un rôle déplié : mêmes armes dans le même ordre, l’arme absente grisée en retrait', () => {
    const open = { expanded: new Set([precisionRoleKey('precision')]) }
    const [l, r] = precisionRoleRows([A, B], opts(open))
    const lp = line(l.find((x) => x.key === 'role:precision')!).group!.children
    const rp = line(r.find((x) => x.key === 'role:precision')!).group!.children
    expect(keys(lp)).toEqual(['br75', 'mk50'])
    expect(keys(rp)).toEqual(['br75', 'mk50'])
    expect(rp[1]).toMatchObject({ off: 'not_in_session', indent: true })
  })

  it('le premier bloc fait référence : inverser les blocs inverse l’ordre', () => {
    const [b0] = precisionRoleRows([B, A], opts())
    expect(keys(b0)[0]).toBe('role:sniper')
  })
})

describe('trois blocs', () => {
  it('un troisième bloc sans arme : tout grisé ; son rôle inconnu des deux premiers s’ajoute avant « Autres »', () => {
    const C = blockOf([L('plasma', 'Plasma', 'sidearm', 'power', 20, 10)])
    const rows = precisionRoleRows([A, B, C], opts({ absent: 'weapon_unused' }))
    expect(rows).toHaveLength(3)
    expect(keys(rows[2])).toEqual(keys(rows[0]))
    expect(keys(rows[0]).slice(-2)).toEqual(['role:power', 'role:__other'])
    expect(rows[2].find((r) => r.key === 'role:automatic')?.off).toBe('weapon_unused')
  })
})

describe('détail non lu', () => {
  it('un bloc sans détail par arme grise « film incomplet », pas « non utilisée »', () => {
    const partial = blockOf([], { detail: 'incomplete' })
    const [, right] = precisionRoleRows([A, partial], opts())
    expect(right.every((r) => r.off === 'film_incomplete')).toBe(true)
  })
})

describe('toggleExpanded', () => {
  it('bascule une clé sans modifier l’ensemble reçu', () => {
    const open = toggleExpanded(none, 'role:a')
    expect(open.has('role:a')).toBe(true)
    expect(none.size).toBe(0)
    expect(toggleExpanded(open, 'role:a').has('role:a')).toBe(false)
  })
})
