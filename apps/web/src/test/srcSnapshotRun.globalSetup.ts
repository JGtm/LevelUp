/// <reference types="node" />
/**
 * Identifiant d'exécution du balayage partagé de `src/` (voir `srcSnapshot.ts`) : donné aux tests par
 * `provide`, effacé à la fin. En veille (`vitest` sans `run`) le fichier serait périmé dès la première
 * édition : aucun identifiant n'est donné, les tests lisent le disque.
 */
import { randomUUID } from 'node:crypto'
import type { TestProject } from 'vitest/node'
import { removeSnapshot } from './srcSnapshot'

declare module 'vitest' {
  export interface ProvidedContext {
    /** Identifiant d'exécution du fichier d'instantané de `src/` ; vide en veille. */
    srcSnapshotRun: string
  }
}

export default function setup(project: TestProject): () => void {
  const watching = project.vitest.config.watch
  const runId = watching ? '' : randomUUID()
  project.provide('srcSnapshotRun', runId)
  return () => {
    if (runId !== '') removeSnapshot(runId)
  }
}
