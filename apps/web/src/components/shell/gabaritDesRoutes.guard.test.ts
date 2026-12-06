/// <reference types="node" />
// @vitest-environment node
/**
 * Garde-rail : le gabarit de largeur d'une page est déclaré par la donnée statique de sa route
 * (`staticData: { gabarit: 'lecture' | 'pleine' }`), et la liste des pages qui s'écartent du gabarit
 * par défaut (`tableau`) est celle-ci, ni plus ni moins. Retirer ou ajouter la déclaration d'une route fait
 * rougir ce test : sans lui, la page reprenait en silence le plafond de 1 920 px (ou perdait son plafond de
 * lecture de 1 040 px) et rien ne le disait.
 *
 * Une route qui change de gabarit s'inscrit ici avec la raison de la page, dans le même commit que la route.
 */
import { readdirSync } from 'node:fs'
import { join, relative, resolve, sep } from 'node:path'
import { describe, expect, it } from 'vitest'
import { readFileSync } from '@/lib/srcFs.testutil'

const ROUTES_DIR = resolve(process.cwd(), 'src', 'routes')

/** Gabarits déclarables, ceux de `Gabarit` (`piedDePage.ts`) ; `tableau` est le défaut et ne se déclare pas. */
const DECLARES = ['lecture', 'pleine'] as const

/** Les pages qui s'écartent du gabarit par défaut : chemin de la route sous `src/routes/`, gabarit déclaré. */
const GABARITS_ATTENDUS: Readonly<Record<string, (typeof DECLARES)[number]>> = {
  'changelog.tsx': 'lecture',
  'help.tsx': 'lecture',
  'join.tsx': 'lecture',
  'login.tsx': 'lecture',
  'onboarding.openspartan.tsx': 'lecture',
  'privacy.tsx': 'lecture',
  'register.tsx': 'lecture',
  'settings.tsx': 'lecture',
  'setup.tsx': 'lecture',
  'telecharger.tsx': 'lecture',
  'terms.tsx': 'lecture',
  '{-$lang}/t/$titleSlug/players/$playerSlug/notifications.tsx': 'lecture',
  '{-$lang}/t/$titleSlug/players/$playerSlug/ascension/tactique.tsx': 'pleine',
  '{-$lang}/t/$titleSlug/players/$playerSlug/matches/$matchId/replay.tsx': 'pleine',
}

/** `staticData: { …, gabarit: 'x' }` : le gabarit déclaré par le texte d'une route, ou `null`. */
const GABARIT_DECLARE = /staticData:\s*\{[^}]*\bgabarit:\s*'([a-z]+)'/

function gabaritDeclare(texte: string): string | null {
  return GABARIT_DECLARE.exec(texte)?.[1] ?? null
}

function fichiersDeRoute(dir: string): string[] {
  const out: string[] = []
  for (const entry of readdirSync(dir, { withFileTypes: true })) {
    const full = join(dir, entry.name)
    if (entry.isDirectory()) out.push(...fichiersDeRoute(full))
    else if (/\.tsx?$/.test(entry.name) && !/\.test\./.test(entry.name)) out.push(full)
  }
  return out
}

function gabaritsDeclares(): Record<string, string> {
  const trouves: Record<string, string> = {}
  for (const full of fichiersDeRoute(ROUTES_DIR)) {
    const gabarit = gabaritDeclare(readFileSync(full, 'utf8'))
    if (gabarit !== null) trouves[relative(ROUTES_DIR, full).split(sep).join('/')] = gabarit
  }
  return trouves
}

describe('garde-rail : le gabarit des routes', () => {
  it('les routes qui déclarent un gabarit sont exactement celles de la liste, au gabarit attendu', () => {
    expect(gabaritsDeclares()).toEqual(GABARITS_ATTENDUS)
  })

  it('la liste compte douze pages en lecture et deux en pleine largeur', () => {
    const valeurs = Object.values(GABARITS_ATTENDUS)
    expect(valeurs.filter((g) => g === 'lecture')).toHaveLength(12)
    expect(valeurs.filter((g) => g === 'pleine')).toHaveLength(2)
  })

  it('auto-preuve : le détecteur lit la déclaration, pas une route sans gabarit ni un commentaire', () => {
    expect(gabaritDeclare("export const Route = createFileRoute('/x')({ staticData: { gabarit: 'lecture' } })")).toBe('lecture')
    expect(gabaritDeclare("({ staticData: { piedDePage: false, gabarit: 'pleine' }, component: X })")).toBe('pleine')
    expect(gabaritDeclare("export const Route = createFileRoute('/x')({ component: X })")).toBeNull()
    expect(gabaritDeclare("// gabarit: 'lecture'\nexport const Route = createFileRoute('/x')({})")).toBeNull()
  })
})
