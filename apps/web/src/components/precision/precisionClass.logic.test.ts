/** Classes et rôles des armes : libellés, ordre fixe des rôles, classes des lignes affichées. */
import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { describe, expect, it } from 'vitest'

import { precisionLineRow, type PrecisionRow } from './precisionBlock.logic'
import {
  comparePrecisionRoles,
  precisionClassKeys,
  precisionClassLabel,
  precisionRoleLabel,
  PRECISION_ROLE_ORDER,
  precisionRolesPresent,
} from './precisionClass.logic'
import { classedLine } from './precisionZones.testutil'

describe('libellés', () => {
  it('classe et rôle, dans les deux langues', () => {
    expect(precisionClassLabel('shoulder', 'fr')).toBe('Arme d\'épaule')
    expect(precisionClassLabel('shoulder', 'en')).toBe('Shoulder')
    expect(precisionRoleLabel('precision', 'en')).not.toContain('frags.')
  })

  it('un rôle hors manifeste se rend nu, jamais en clé de manifeste', () => {
    expect(precisionRoleLabel('inconnu', 'fr')).toBe('inconnu')
  })
})

describe('ordre des rôles', () => {
  it('ordre fixe puis le reste par clé ; seulement les rôles présents', () => {
    const lines = ['special', 'zzz', 'precision', 'aaa', 'sniper'].map((r) => classedLine(r, r, 'shoulder', r, 10, 5))
    expect(precisionRolesPresent([...lines, classedLine('x', 'x', 'shoulder', undefined, 1, 1)])).toEqual([
      'precision',
      'sniper',
      'special',
      'aaa',
      'zzz',
    ])
    expect(comparePrecisionRoles('automatic', 'precision')).toBeGreaterThan(0)
  })
})

describe('classes des lignes affichées', () => {
  const row = (cls: string | undefined, id: string): PrecisionRow =>
    precisionLineRow(classedLine(id, id, cls, 'precision', 10, 5), 'fr')

  it('dans l’ordre de FRAG_CLASS_ORDER, une fois chacune, classe absente ou inconnue ignorée', () => {
    const rows = [row('heavy', 'a'), row('shoulder', 'b'), row('heavy', 'c'), row(undefined, 'd'), row('inconnue', 'e')]
    expect(precisionClassKeys(rows)).toEqual(['shoulder', 'heavy'])
  })

  it('les armes d’une ligne repliée ne comptent pas, celles d’une ligne dépliée oui', () => {
    const child = row('melee', 'm')
    const group = (expanded: boolean): PrecisionRow => ({ ...precisionLineRow(classedLine('g', 'g', undefined, 'precision', 10, 5), 'fr'), group: { expanded, children: [child] } })
    expect(precisionClassKeys([group(false)])).toEqual([])
    expect(precisionClassKeys([group(true)])).toEqual(['melee'])
  })
})

describe('ordre fixe des rôles', () => {
  it('les sept rôles d\'arme du manifeste frags, dans l\'ordre où il les déclare', () => {
    const toml = readFileSync(resolve(process.cwd(), 'src/lib/i18n/manifests/frags.toml'), 'utf8')
    const declared = [...toml.matchAll(/^\[frags\.role\.(\w+)\]/gm)].map((m) => m[1])
    expect(declared.slice(0, PRECISION_ROLE_ORDER.length)).toEqual([...PRECISION_ROLE_ORDER])
  })
})
