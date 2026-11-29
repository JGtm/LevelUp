/**
 * Tests — LA SCÈNE DE LA TOILE NE CHANGE PAS TANT QUE RIEN NE CHANGE (`ReplayCanvas`).
 *
 * `scene` est ce que le moteur de la toile lit pour peindre une image ; `draw` en dépend, et l'effet qui repeint la
 * toile dépend de `draw`. Une scène reconstruite à chaque rendu repeint donc la toile à chaque rendu, y compris à
 * l'arrêt. Le test force des rendus du parent SANS changer aucune propriété et compte, par chemin de la scène, les
 * changements d'identité : l'attendu est zéro. Un chemin fautif est nommé dans le message d'échec.
 */
import { act, cleanup } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { renderWithProviders } from '../../../test/render-utils'
import * as renderer from '../layers/replayRenderer'
import { baseProps, installCanvasDoubles, smallDoc } from '../test/canvasTestKit'
import { ReplayCanvas } from './ReplayCanvas'

const RENDERS = 10
const transport = () => null

const scenes: object[] = []

vi.mock('../layers/replayRenderer', async (importOriginal) => {
  const original = await importOriginal<typeof renderer>()
  return {
    ...original,
    paintReplayFrame: (...args: Parameters<typeof renderer.paintReplayFrame>) => {
      scenes.push(args[2])
      return original.paintReplayFrame(...args)
    },
  }
})

beforeEach(() => {
  scenes.length = 0
  installCanvasDoubles()
})

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
})

/**
 * Les entrées de la scène que les hooks de la toile lui fournissent, par chemin. Les conteneurs de premier niveau
 * (`layers`, `ink`, `fx`...) sont des littéraux que la scène reconstruit avec elle : seuls leurs enfants, qui
 * viennent des hooks, disent si un hook rend un objet neuf.
 */
const CONTAINERS = new Set(['size', 'cooked', 'show', 'ink', 'identity', 'focus', 'fx', 'placements', 'layers'])

function pathsOf(scene: object): Map<string, unknown> {
  const out = new Map<string, unknown>()
  for (const [k, v] of Object.entries(scene)) {
    if (CONTAINERS.has(k) && v !== null && typeof v === 'object') {
      for (const [k2, v2] of Object.entries(v)) out.set(`${k}.${k2}`, v2)
    } else {
      out.set(k, v)
    }
  }
  return out
}

describe('ReplayCanvas : la scène ne se reconstruit pas à vide', () => {
  it(`${RENDERS} rendus du parent sans changer une propriété : aucune nouvelle scène, aucun chemin de scène qui change`, async () => {
    const props = baseProps(smallDoc())
    const view = renderWithProviders(<ReplayCanvas {...props} transport={transport} />)
    // Le montage se pose d'abord (effets, chargements) : la mesure part de la scène posée.
    await act(async () => {})
    expect(scenes.length).toBeGreaterThan(0)
    const settledScene = scenes[scenes.length - 1]
    const settledCount = scenes.length
    const before = pathsOf(settledScene)

    for (let i = 0; i < RENDERS; i++) view.rerender(<ReplayCanvas {...props} transport={transport} />)

    const last = scenes[scenes.length - 1]
    const changedPaths = [...pathsOf(last)]
      .filter(([path, value]) => before.has(path) && !Object.is(before.get(path), value))
      .map(([path]) => path)
    const nouvelles = new Set(scenes.slice(settledCount).filter((sc) => sc !== settledScene)).size
    expect(
      { nouvellesScenes: nouvelles, chemins: changedPaths },
      `scènes nouvelles après la scène posée : ${nouvelles} ; chemins qui ont changé : ${changedPaths.join(', ')}`,
    ).toEqual({ nouvellesScenes: 0, chemins: [] })
  })
})
