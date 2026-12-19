/// <reference types="node" />
// @vitest-environment node
/**
 * Garde-rail : une requête qui pose son propre `refetchInterval` remplace celui du `queryClient`
 * (nouvel essai de 5 s sur base occupée). Dans les requêtes de l'accueil, de la tactique et des
 * réglages de données et de synchronisation, chaque `refetchInterval` passe donc par
 * `withDbBusyRefetch` ou par `dbBusyRefetchInterval`, sans quoi la page ne réessaierait pas.
 */
import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { describe, expect, it } from 'vitest'

const FILES = [
  'features/home/queries.ts',
  'features/tactical/queries.ts',
  'features/settings/dataQueries.ts',
  'features/settings/syncNowQueries.ts',
]

/** Les expressions qui suivent chaque `refetchInterval:` jusqu'à la fin de l'instruction (deux lignes). */
function intervals(source: string): string[] {
  const lines = source.split('\n')
  const out: string[] = []
  lines.forEach((line, i) => {
    if (/\brefetchInterval:/.test(line)) out.push(lines.slice(i, i + 3).join('\n'))
  })
  return out
}

describe('refetchInterval composé avec la base occupée', () => {
  for (const file of FILES) {
    it(file, () => {
      const source = readFileSync(resolve(__dirname, '..', '..', file), 'utf8')
      const found = intervals(source)
      expect(found.length).toBeGreaterThan(0)
      for (const block of found) {
        expect(block, `refetchInterval sans composition base occupée dans ${file}`).toMatch(
          /withDbBusyRefetch|dbBusyRefetchInterval/,
        )
      }
    })
  }
})
