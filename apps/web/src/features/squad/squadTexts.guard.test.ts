/**
 * Garde des textes de la page Escouade : aucun texte « non chargé » (le détail d'une panne ne
 * s'écrit plus par code) et le mot « suivre » / « suivi » absent, en français comme en anglais.
 */
import { describe, expect, it } from 'vitest'
import { getBriefingTexts } from '@/features/_shared/SessionBriefing/i18n'
import { EN_TEXT, FR_TEXT } from './i18n'

/** Toutes les chaînes d'un dictionnaire, les fonctions appelées avec des arguments d'exemple. */
function allStrings(node: unknown): string[] {
  if (typeof node === 'string') return [node]
  if (typeof node === 'function') {
    // Une fonction aux arguments d'une autre forme (ex. pluriel : compte puis mot) n'est pas un texte.
    try {
      const out = (node as (...args: unknown[]) => unknown)('Alpha', 2)
      return typeof out === 'string' ? [out] : []
    } catch {
      return []
    }
  }
  if (node === null || typeof node !== 'object') return []
  return Object.values(node as Record<string, unknown>).flatMap(allStrings)
}

const DICTIONARIES = {
  'escouade fr': FR_TEXT,
  'escouade en': EN_TEXT,
  'bandeau fr': getBriefingTexts('fr'),
  'bandeau en': getBriefingTexts('en'),
}

describe('textes de la page Escouade', () => {
  it.each(Object.entries(DICTIONARIES))('%s : aucun « non chargé »', (_nom, dico) => {
    expect(allStrings(dico).filter((s) => /non charg|could not load|could not be loaded/i.test(s))).toEqual([])
  })

  it.each(Object.entries(DICTIONARIES))('%s : ni « suivre » ni « track »', (_nom, dico) => {
    expect(allStrings(dico).filter((s) => /\bsuiv(re|i|is|ie|ies)\b|\btrack(ed|ing)?\b/i.test(s))).toEqual([])
  })
})
