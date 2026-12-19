/// <reference types="node" />
/**
 * srcSnapshot — UN SEUL BALAYAGE DE `src/` pour tous les garde-rails d'une exécution de vitest.
 *
 * Pourquoi : vitest isole chaque fichier de test dans son propre processus, et une quarantaine de
 * garde-rails lisaient chacun les ~3 900 fichiers `.ts` / `.tsx` de `src/` (de 1 à 5 s de lecture
 * par garde sur le poste de développement, davantage sous charge : le délai de 5 s de vitest sautait).
 * Le premier processus qui a besoin du balayage lit l'arbre une fois et le range dans UN fichier
 * (`levelup-src-<exécution>.json`, dans le dossier temporaire) ; les suivants relisent ce fichier
 * (un seul `JSON.parse`, ~150 ms) au lieu des fichiers.
 *
 * Le fichier ne vit que le temps d'une exécution : `srcSnapshotRun.globalSetup.ts` donne l'identifiant
 * d'exécution et le supprime à la fin. Sans identifiant (vitest en veille, outil lancé hors config),
 * aucun fichier n'est rangé : la lecture se fait sur le disque, comme avant.
 *
 * Ce module ne dépend pas de vitest : il sert aussi au `globalSetup`, qui tourne hors des tests.
 */
import { mkdirSync, readdirSync, readFileSync, renameSync, rmSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join, resolve } from 'node:path'

/** Instantané : chemin absolu (séparateur du système) -> texte UTF-8, pour chaque `.ts` / `.tsx` de `src/`. */
export type SrcSnapshot = Record<string, string>

/** Attente maximale, en ms, du balayage d'un autre processus avant de balayer soi-même. */
const LOCK_WAIT_MS = 90_000

export function snapshotPath(runId: string): string {
  return join(tmpdir(), `levelup-src-${runId}.json`)
}

function lockPath(runId: string): string {
  return `${snapshotPath(runId)}.lock`
}

/** Tous les `.ts` / `.tsx` sous `root` (hors `node_modules`), chemins absolus : le balayage de référence. */
export function collectSrcFiles(root: string): string[] {
  const out: string[] = []
  const walk = (dir: string): void => {
    for (const entry of readdirSync(dir, { withFileTypes: true })) {
      const full = join(dir, entry.name)
      if (entry.isDirectory()) {
        if (entry.name !== 'node_modules') walk(full)
      } else if (/\.tsx?$/.test(entry.name)) {
        out.push(full)
      }
    }
  }
  walk(root)
  return out
}

/** Lit l'arbre : le seul endroit où les fichiers sont ouverts un par un. */
export function buildSnapshot(root: string): SrcSnapshot {
  const snapshot: SrcSnapshot = {}
  for (const file of collectSrcFiles(root)) snapshot[file] = readFileSync(file, 'utf8')
  return snapshot
}

function sleepMs(ms: number): void {
  Atomics.wait(new Int32Array(new SharedArrayBuffer(4)), 0, 0, ms)
}

function readStored(path: string): SrcSnapshot | null {
  try {
    return JSON.parse(readFileSync(path, 'utf8')) as SrcSnapshot
  } catch {
    // Absent ou en cours d'écriture : l'appelant balaie lui-même ou attend.
    return null
  }
}

/**
 * Rend l'instantané de l'exécution `runId` : relu s'il existe, sinon balayé par CE processus (le premier
 * à le demander, tenu par un verrou) et rangé pour les suivants. Les autres attendent le fichier.
 */
export function loadSnapshot(runId: string, root: string): SrcSnapshot {
  const path = snapshotPath(runId)
  const stored = readStored(path)
  if (stored !== null) return stored

  let owner = false
  try {
    mkdirSync(lockPath(runId))
    owner = true
  } catch {
    // Un autre processus balaie : on attend son fichier.
  }
  if (!owner) {
    const deadline = Date.now() + LOCK_WAIT_MS
    while (Date.now() < deadline) {
      const waited = readStored(path)
      if (waited !== null) return waited
      sleepMs(50)
    }
    return buildSnapshot(root)
  }
  try {
    const snapshot = buildSnapshot(root)
    const tmp = `${path}.${process.pid}.tmp`
    writeFileSync(tmp, JSON.stringify(snapshot))
    renameSync(tmp, path)
    return snapshot
  } finally {
    rmSync(lockPath(runId), { recursive: true, force: true })
  }
}

/** Supprime le fichier d'une exécution (fin de l'exécution, ou test). */
export function removeSnapshot(runId: string): void {
  rmSync(snapshotPath(runId), { force: true })
  rmSync(lockPath(runId), { recursive: true, force: true })
}

/** La racine de `src/` de l'application web, depuis le dossier de travail de vitest (`apps/web`). */
export function srcRoot(): string {
  return resolve(process.cwd(), 'src')
}
