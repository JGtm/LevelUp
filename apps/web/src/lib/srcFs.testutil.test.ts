/// <reference types="node" />
// @vitest-environment node
/**
 * srcFs.testutil — la lecture partagée de `src/` : mêmes octets que le disque, un seul balayage par exécution.
 */
import { readFileSync as readDisk, existsSync } from 'node:fs'
import { join } from 'node:path'
import { afterEach, describe, expect, it } from 'vitest'
import { buildSnapshot, collectSrcFiles, loadSnapshot, removeSnapshot, snapshotPath, srcRoot } from '@/test/srcSnapshot'
import { readFileSync, srcSnapshotReads } from './srcFs.testutil'

const RUN = `test-${process.pid}`

afterEach(() => removeSnapshot(RUN))

describe('srcSnapshot', () => {
  it('le balayage voit les .ts et .tsx de src/, jamais node_modules', () => {
    const files = collectSrcFiles(srcRoot())
    expect(files.length).toBeGreaterThan(1000)
    expect(files.some((f) => f.endsWith('srcFs.testutil.ts'))).toBe(true)
    expect(files.some((f) => f.includes('node_modules'))).toBe(false)
    expect(files.every((f) => /\.tsx?$/.test(f))).toBe(true)
  })

  it('le fichier rangé redonne le même texte que le disque, et un second chargement le relit sans balayer', () => {
    const own = join(srcRoot(), 'lib', 'srcFs.testutil.ts')
    const first = loadSnapshot(RUN, join(srcRoot(), 'lib'))
    expect(existsSync(snapshotPath(RUN))).toBe(true)
    expect(first[own]).toBe(readDisk(own, 'utf8'))
    const second = loadSnapshot(RUN, join(srcRoot(), 'inexistant'))
    expect(second[own]).toBe(first[own])
  })

  it('buildSnapshot lit chaque fichier une fois, au texte exact', () => {
    const snapshot = buildSnapshot(join(srcRoot(), 'test'))
    const path = join(srcRoot(), 'test', 'srcSnapshot.ts')
    expect(snapshot[path]).toBe(readDisk(path, 'utf8'))
  })
})

describe('readFileSync partagé', () => {
  it('rend le texte du disque pour un fichier de src/ comme pour un fichier hors src/', () => {
    const inside = join(srcRoot(), 'lib', 'srcFs.testutil.ts')
    const outside = join(srcRoot(), '..', 'package.json')
    expect(readFileSync(inside, 'utf8')).toBe(readDisk(inside, 'utf8'))
    expect(readFileSync(outside, 'utf8')).toBe(readDisk(outside, 'utf8'))
  })

  it('relit la mémoire du processus : une seconde lecture ne rouvre pas le fichier', () => {
    const path = join(srcRoot(), 'lib', 'srcFs.testutil.ts')
    readFileSync(path, 'utf8')
    const before = srcSnapshotReads().disk
    readFileSync(path, 'utf8')
    expect(srcSnapshotReads().disk).toBe(before)
  })
})
