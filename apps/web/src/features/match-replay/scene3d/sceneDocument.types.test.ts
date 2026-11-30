/**
 * Test de typage (L4.2) : LE DOCUMENT DE REJEU QUE LEVELUP SERT, AFFECTÉ AU DOCUMENT QUE LA SCÈNE LIT.
 *
 * `ServedDoc` est le document servi une fois normalisé par la frontière de LevelUp
 * (`normalizeReplayDocument`) ; `SceneDoc` est le `ReplayDocumentReady` du paquet de la scène, transcrit
 * dans `sceneModule.d.ts` (le paquet ne livre aucun type). L'affectation complète ne compile pas : la
 * scène lit des champs que le document de LevelUp ne porte pas, ou sans la précision qu'elle attend.
 *
 * LE TEST FIGE L'ÉCART PAR CLÉ. `KnownGaps` liste les clés de premier niveau incompatibles ; un champ
 * ajouté au document servi (écart refermé) ou un champ neuf demandé par la scène (écart ouvert) change
 * cette liste et fait rougir le typage de `make check-types`. Le détail champ par champ, et ce qu'il faut
 * changer pour chaque écart, est dans `.ai/annexes_rejeu_3d/ecart_document.md`.
 */
import type { ReplayDocumentReady as SceneDoc } from '@jgtm/infinite-theater-3d-scene'
import { describe, expect, expectTypeOf, it } from 'vitest'

import type { ReplayDocumentReady as ServedDoc } from '@/lib/replay/replayReadyTypes'

/** Les clés de `Scene` que `Served` ne porte pas (et qui ne sont pas optionnelles) ou porte d'un type incompatible. */
type IncompatibleKeys<Served, Scene> = {
  [K in keyof Scene]-?: K extends keyof Served
    ? Served[K] extends Scene[K]
      ? never
      : K
    : object extends Pick<Scene, K>
      ? never
      : K
}[keyof Scene]

/**
 * Écarts connus (2026-11-30), par raison :
 * - absents du document servi, que le décodeur écrit : `ammoReads`, `drawnWeapons` ;
 * - clé racine que LevelUp ajoute au document pour le bureau (D-31) : `killCauses` ;
 * - lignes de dégâts sans la victime (`slot`) ni l'auteur (`by`), que la scène exige : `damages` ;
 * - champs de pose absents des lignes servies : `shots` (`o`), `gestures` et `reloads` (`ms`) ;
 * - dérivée des gestes et rechargements en ms, donc vide tant qu'ils n'ont pas `ms` : `actions`.
 */
type KnownGaps = 'ammoReads' | 'drawnWeapons' | 'killCauses' | 'damages' | 'shots' | 'gestures' | 'reloads' | 'actions'

describe('document servi et document de la scène', () => {
  it('les clés incompatibles sont exactement les écarts connus', () => {
    expectTypeOf<IncompatibleKeys<ServedDoc, SceneDoc>>().toEqualTypeOf<KnownGaps>()
    expect(true).toBe(true)
  })

  it('l’affectation complète est refusée tant qu’un écart reste ouvert', () => {
    // @ts-expect-error les huit écarts de KnownGaps ; retirer cette ligne quand `KnownGaps` est vide.
    const scene: SceneDoc = {} as ServedDoc
    expect(scene).toBeDefined()
  })

  it('auto-preuve : le calcul des clés voit un champ absent, un champ trop faible et laisse passer un optionnel', () => {
    type Served = { a: number; b: { x?: number }; c: string }
    type Scene = { a: number; b: { x: number }; d: string; e?: string }
    expectTypeOf<IncompatibleKeys<Served, Scene>>().toEqualTypeOf<'b' | 'd'>()
  })
})
