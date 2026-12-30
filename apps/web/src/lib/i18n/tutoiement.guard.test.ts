/// <reference types="node" />
// @vitest-environment node
/**
 * Garde-rail de ton : l'application s'adresse au joueur au tutoiement, partout. Un écran au vouvoiement à côté
 * d'un écran au tutoiement se voit tout de suite.
 *
 * Hors périmètre : les textes juridiques (`features/legal`) et la page publique de téléchargement
 * (`features/download`), adressés à un visiteur ; l'aide, qui cite des réglages Xbox mot pour mot.
 */
import { readdirSync } from 'node:fs'
import { join } from 'node:path'

import { parse as parseTOML } from '@iarna/toml'
import { describe, expect, it } from 'vitest'

import { readFileSync } from '@/lib/srcFs.testutil'

import { scanLines, TREE_SCAN_TIMEOUT_MS } from './localeScan.testutil'

const MANIFESTS_DIR = join(process.cwd(), 'src', 'lib', 'i18n', 'manifests')
const VOUVOIEMENT = /(?<![\p{L}-])(vous|votre|vos)(?!\p{L})/iu
/** Le même, après un guillemet d'une ligne de code (une ligne de commentaire est écartée). */
const VOUVOIEMENT_EN_CHAINE = /^(?!\s*(?:\/\/|\/?\*|\{\/\*)).*['"`].*(?<![\p{L}-])(vous|votre|vos)(?!\p{L})/iu
const HORS_PERIMETRE = /features[\\/](legal|download|help)[\\/]|\.testutil\.|[\\/]test[\\/]/

/** Chemin et texte de chaque feuille `fr` d'un manifeste. */
function frLeaves(node: unknown, path: string): [string, string][] {
  if (node === null || typeof node !== 'object') return []
  return Object.entries(node as Record<string, unknown>).flatMap(([key, value]): [string, string][] =>
    key === 'fr' && typeof value === 'string' ? [[path, value]] : frLeaves(value, path === '' ? key : `${path}.${key}`),
  )
}

describe('garde-rail de ton — tutoiement', () => {
  it('aucun manifeste français au vouvoiement', () => {
    const hits = readdirSync(MANIFESTS_DIR)
      .filter((f) => f.endsWith('.toml'))
      .flatMap((f) => frLeaves(parseTOML(readFileSync(join(MANIFESTS_DIR, f), 'utf8')), f))
      .filter(([, text]) => VOUVOIEMENT.test(text))
    expect(hits).toEqual([])
  })

  it('aucun texte de composant ou de dictionnaire au vouvoiement', () => {
    const hits = scanLines(VOUVOIEMENT_EN_CHAINE).filter((h) => !HORS_PERIMETRE.test(h.file))
    expect(hits).toEqual([])
  }, TREE_SCAN_TIMEOUT_MS)

  it('le motif voit le vouvoiement et laisse passer « rendez-vous »', () => {
    expect(VOUVOIEMENT.test('Vérifie votre connexion')).toBe(true)
    expect(VOUVOIEMENT.test('Prochain rendez-vous')).toBe(false)
  })
})
