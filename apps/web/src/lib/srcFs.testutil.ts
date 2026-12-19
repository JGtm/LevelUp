/// <reference types="node" />
/**
 * srcFs.testutil — `readFileSync` des garde-rails qui lisent `src/`, servi par le balayage partagé de
 * l'exécution (`test/srcSnapshot.ts`) : un seul passage sur les ~3 900 fichiers pour tous les garde-rails
 * au lieu d'un par garde. Même signature que `node:fs` pour l'usage `readFileSync(chemin, 'utf8')` :
 * un garde change son import et rien d'autre, ses filtres et ses motifs restent les siens.
 *
 * Ce qui n'est pas un `.ts` / `.tsx` de `src/` (manifestes TOML, feuille de style, `package.json`) se lit
 * sur le disque, puis reste en mémoire pour le processus. Hors exécution de vitest (pas d'identifiant) ou en
 * veille, tout se lit sur le disque.
 */
import { readFileSync as readDisk } from 'node:fs'
import { resolve } from 'node:path'
import { inject } from 'vitest'
import { loadSnapshot, srcRoot, type SrcSnapshot } from '@/test/srcSnapshot'

interface ProcessState {
  /** Instantané de l'exécution ; `null` : pas d'exécution partagée, lecture sur le disque. */
  snapshot: SrcSnapshot | null | undefined
  /** Fichiers lus sur le disque dans ce processus. */
  memo: Map<string, string>
  diskReads: number
}

// Sur `globalThis` : le registre de modules de vitest peut recharger ce fichier, pas le processus.
const STATE_KEY = Symbol.for('levelup.srcFs.testutil')

function state(): ProcessState {
  const holder = globalThis as unknown as Record<symbol, ProcessState | undefined>
  holder[STATE_KEY] ??= { snapshot: undefined, memo: new Map(), diskReads: 0 }
  return holder[STATE_KEY]
}

function runId(): string {
  // `inject` n'existe qu'au sein d'une exécution de vitest ; l'absence d'identifiant n'est pas une erreur.
  try {
    return inject('srcSnapshotRun') ?? ''
  } catch {
    return ''
  }
}

function snapshotOfRun(s: ProcessState): SrcSnapshot | null {
  if (s.snapshot === undefined) {
    const id = runId()
    s.snapshot = id === '' ? null : loadSnapshot(id, srcRoot())
  }
  return s.snapshot
}

/** Le texte UTF-8 d'un fichier : balayage de l'exécution s'il y est, sinon disque puis mémoire du processus. */
export function readFileSync(path: string, encoding: 'utf8' | 'utf-8'): string {
  void encoding
  const abs = resolve(path)
  const s = state()
  const shared = snapshotOfRun(s)?.[abs]
  if (shared !== undefined) return shared
  const kept = s.memo.get(abs)
  if (kept !== undefined) return kept
  const text = readDisk(abs, 'utf8')
  s.diskReads++
  s.memo.set(abs, text)
  return text
}

/** Compteur d'ouvertures réelles de fichiers de ce processus (pour le test du partage). */
export function srcSnapshotReads(): { disk: number } {
  return { disk: state().diskReads }
}
